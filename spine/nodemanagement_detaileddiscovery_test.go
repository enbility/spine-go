package spine

import (
	"encoding/json"
	"testing"

	"github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

const (
	nm_detaileddiscoverydata_send_read_file_prefix     = "./testdata/nm_detaileddiscoverydata_send_read"
	nm_detaileddiscoverydata_recv_read_file_path       = "./testdata/nm_detaileddiscoverydata_recv_read.json"
	nm_detaileddiscoverydata_send_reply_file_prefix    = "./testdata/nm_detaileddiscoverydata_send_reply"
	nm_detaileddiscoverydata_recv_read_ack_file_path   = "./testdata/nm_detaileddiscoverydata_recv_read_ack.json"
	nm_subscriptionRequestCall_recv_call_file_path     = "./testdata/nm_subscriptionRequestCall_recv_call.json"
	nm_subscriptionRequestCall_send_result_file_prefix = "./testdata/nm_subscriptionRequestCall_send_result"
	nm_destinationListData_recv_read_file_path         = "./testdata/nm_destinationListData_recv_read.json"
	nm_destinationListData_send_reply_file_prefix      = "./testdata/nm_destinationListData_send_reply"
)

func TestNodeManagementSuite(t *testing.T) {
	suite.Run(t, new(NodeManagementSuite))
}

type NodeManagementSuite struct {
	suite.Suite
	sut api.DeviceLocalInterface

	remoteSki string

	writeHandler *WriteMessageHandler
	remoteDevice api.DeviceRemoteInterface
}

func (s *NodeManagementSuite) BeforeTest(suiteName, testName string) {
	s.sut = NewDeviceLocal("TestBrandName", "TestDeviceModel", "TestSerialNumber", "TestDeviceCode",
		"TestDeviceAddress", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	s.remoteSki = "TestRemoteSki"

	s.writeHandler = &WriteMessageHandler{}
	_ = s.sut.SetupRemoteDevice(s.remoteSki, s.writeHandler)
	s.remoteDevice = s.sut.RemoteDeviceForSki(s.remoteSki)
}

func (s *NodeManagementSuite) TestDetailedDiscovery_SendRead() {
	// Act (see BeforeTest)

	// Assert
	sendBytes := s.writeHandler.LastMessage()
	checkSentData(s.T(), sendBytes, nm_detaileddiscoverydata_send_read_file_prefix)
}

func (s *NodeManagementSuite) TestDetailedDiscovery_SendReply() {
	// Act
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), nm_detaileddiscoverydata_recv_read_file_path))

	// Assert
	sendBytes := s.writeHandler.MessageWithReference(msgCounter)
	checkSentData(s.T(), sendBytes, nm_detaileddiscoverydata_send_reply_file_prefix)
}

func (s *NodeManagementSuite) TestDetailedDiscovery_RecvReply() {
	// Act
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_reply_file_path))

	// Assert
	remoteDevice := s.sut.RemoteDeviceForSki(s.remoteSki)
	assert.NotNil(s.T(), remoteDevice)
	assert.Equal(s.T(), model.DeviceTypeTypeChargingStation, *remoteDevice.DeviceType())
	assert.Equal(s.T(), model.NetworkManagementFeatureSetTypeSmart, *remoteDevice.FeatureSet())

	rEntities := remoteDevice.Entities()
	assert.Equal(s.T(), 2, len(rEntities))
	di := rEntities[DeviceInformationEntityId]
	assert.NotNil(s.T(), di)
	assert.Equal(s.T(), model.EntityTypeTypeDeviceInformation, di.EntityType())

	diFeatures := di.Features()
	assert.Equal(s.T(), 2, len(diFeatures))

	nm := diFeatures[0]
	assert.Equal(s.T(), NodeManagementFeatureId, uint(*nm.Address().Feature))
	assert.Equal(s.T(), model.FeatureTypeTypeNodeManagement, nm.Type())
	assert.Equal(s.T(), model.RoleTypeSpecial, nm.Role())
	assert.Equal(s.T(), 8, len(nm.Operations()))

	dc := diFeatures[1]
	assert.Equal(s.T(), 1, int(*dc.Address().Feature))
	assert.Equal(s.T(), model.FeatureTypeTypeDeviceClassification, dc.Type())
	assert.Equal(s.T(), model.RoleTypeServer, dc.Role())
	assert.Equal(s.T(), 1, len(dc.Operations()))

	evse := rEntities[1]
	assert.NotNil(s.T(), evse)
	assert.Equal(s.T(), model.EntityTypeTypeEVSE, evse.EntityType())

	evseFeatures := evse.Features()
	assert.Equal(s.T(), 3, len(evseFeatures))

	evsedc := evseFeatures[0]
	assert.Equal(s.T(), 1, int(*evsedc.Address().Feature))
	assert.Equal(s.T(), model.FeatureTypeTypeDeviceClassification, evsedc.Type())
	assert.Equal(s.T(), model.RoleTypeClient, evsedc.Role())
	assert.Equal(s.T(), 0, len(evsedc.Operations()))

	evsedd := evseFeatures[1]
	assert.Equal(s.T(), 2, int(*evsedd.Address().Feature))
	assert.Equal(s.T(), model.FeatureTypeTypeDeviceDiagnosis, evsedd.Type())
	assert.Equal(s.T(), model.RoleTypeClient, evsedd.Role())
	assert.Equal(s.T(), 0, len(evsedd.Operations()))

	evseec := evseFeatures[2]
	assert.Equal(s.T(), 3, int(*evseec.Address().Feature))
	assert.Equal(s.T(), model.FeatureTypeTypeElectricalConnection, evseec.Type())
	assert.Equal(s.T(), model.RoleTypeServer, evseec.Role())
	assert.Equal(s.T(), 0, len(evseec.Operations()))
}

func (s *NodeManagementSuite) TestDetailedDiscovery_RecvNotifyAdded() {
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_reply_file_path))

	// Act
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_notify_file_path))
	waitForAck(s.T(), msgCounter, s.writeHandler)

	// Assert
	remoteDevice := s.sut.RemoteDeviceForSki(s.remoteSki)
	assert.NotNil(s.T(), remoteDevice)
	assert.Equal(s.T(), model.DeviceTypeTypeChargingStation, *remoteDevice.DeviceType())
	assert.Equal(s.T(), model.NetworkManagementFeatureSetTypeSmart, *remoteDevice.FeatureSet())

	rEntities := remoteDevice.Entities()
	if assert.Equal(s.T(), 3, len(rEntities)) {
		{
			di := rEntities[DeviceInformationEntityId]
			assert.NotNil(s.T(), di)
			assert.Equal(s.T(), model.EntityTypeTypeDeviceInformation, di.EntityType())
			assert.Equal(s.T(), 2, len(di.Features()))
		}
		{
			evse := rEntities[1]
			assert.NotNil(s.T(), evse)
			assert.Equal(s.T(), model.EntityTypeTypeEVSE, evse.EntityType())
			assert.Equal(s.T(), 3, len(evse.Features()))
		}
		{
			ev := rEntities[2]
			assert.NotNil(s.T(), ev)
			assert.Equal(s.T(), model.EntityTypeTypeEV, ev.EntityType())
			assert.Equal(s.T(), 10, len(ev.Features()))
		}
	}

	// Act
	msgCounter, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_notify_remove_file_path))
	waitForAck(s.T(), msgCounter, s.writeHandler)

	// Assert
	rEntities = remoteDevice.Entities()
	if assert.Equal(s.T(), 2, len(rEntities)) {
		{
			di := rEntities[DeviceInformationEntityId]
			assert.NotNil(s.T(), di)
			assert.Equal(s.T(), model.EntityTypeTypeDeviceInformation, di.EntityType())
			assert.Equal(s.T(), 2, len(di.Features()))
		}
		{
			evse := rEntities[1]
			assert.NotNil(s.T(), evse)
			assert.Equal(s.T(), model.EntityTypeTypeEVSE, evse.EntityType())
			assert.Equal(s.T(), 3, len(evse.Features()))
		}
	}
}

func (s *NodeManagementSuite) TestDetailedDiscovery_RecvNotifyFullAdded() {
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_reply_full_file_path))

	// Act
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_notify_full_file_path))

	// Assert
	remoteDevice := s.sut.RemoteDeviceForSki(s.remoteSki)
	assert.NotNil(s.T(), remoteDevice)
	assert.Equal(s.T(), model.DeviceTypeTypeChargingStation, *remoteDevice.DeviceType())
	assert.Equal(s.T(), model.NetworkManagementFeatureSetTypeSmart, *remoteDevice.FeatureSet())

	rEntities := remoteDevice.Entities()
	if assert.Equal(s.T(), 3, len(rEntities)) {
		{
			di := rEntities[DeviceInformationEntityId]
			assert.NotNil(s.T(), di)
			assert.Equal(s.T(), model.EntityTypeTypeDeviceInformation, di.EntityType())
			assert.Equal(s.T(), 1, len(di.Features()))
		}
		{
			evse := rEntities[1]
			assert.NotNil(s.T(), evse)
			assert.Equal(s.T(), model.EntityTypeTypeEVSE, evse.EntityType())
			assert.Equal(s.T(), 3, len(evse.Features()))
		}
		{
			ev := rEntities[2]
			assert.NotNil(s.T(), ev)
			assert.Equal(s.T(), model.EntityTypeTypeEV, ev.EntityType())
			assert.Equal(s.T(), 6, len(ev.Features()))
		}
	}

	// Act
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_notify_remove_full_file_path))

	// Assert
	rEntities = remoteDevice.Entities()
	if assert.Equal(s.T(), 2, len(rEntities)) {
		{
			di := rEntities[DeviceInformationEntityId]
			assert.NotNil(s.T(), di)
			assert.Equal(s.T(), model.EntityTypeTypeDeviceInformation, di.EntityType())
			assert.Equal(s.T(), 1, len(di.Features()))
		}
		{
			evse := rEntities[1]
			assert.NotNil(s.T(), evse)
			assert.Equal(s.T(), model.EntityTypeTypeEVSE, evse.EntityType())
			assert.Equal(s.T(), 3, len(evse.Features()))
		}
	}
}

func (s *NodeManagementSuite) TestDetailedDiscovery_SendReplyWithAcknowledge() {
	// Act
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), nm_detaileddiscoverydata_recv_read_ack_file_path))

	// Assert
	sentReply := s.writeHandler.MessageWithReference(msgCounter)
	checkSentData(s.T(), sentReply, nm_detaileddiscoverydata_send_reply_file_prefix)
	// on successful reply, no result should be sent
}

func (s *NodeManagementSuite) TestSubscriptionRequestCall_BeforeDetailedDiscovery() {
	// Act
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), nm_subscriptionRequestCall_recv_call_file_path))

	// Assert
	sentResult := s.writeHandler.ResultWithReference(msgCounter)
	checkSentData(s.T(), sentResult, nm_subscriptionRequestCall_send_result_file_prefix)

	remoteDevice := s.sut.RemoteDeviceForSki(s.remoteSki)
	subscriptionsForDevice := s.sut.SubscriptionManager().SubscriptionsForRemoteDevice(remoteDevice)
	assert.Equal(s.T(), 0, len(subscriptionsForDevice))
	subscriptionsOnFeature := s.sut.SubscriptionManager().SubscriptionsForFeatureAddress(*NodeManagementAddress(s.sut.Address()))
	assert.Equal(s.T(), 0, len(subscriptionsOnFeature))
}

func (s *NodeManagementSuite) TestDestinationList_SendReply() {
	// Act
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), nm_destinationListData_recv_read_file_path))

	// Assert
	sendBytes := s.writeHandler.MessageWithReference(msgCounter)
	checkSentData(s.T(), sendBytes, nm_destinationListData_send_reply_file_prefix)
}

// TC_SPINE_DATA_005: a full notify that matches the known state produces an empty diff. Nothing
// to apply is not an application error.
func (s *NodeManagementSuite) TestDetailedDiscovery_RecvFullNotifyWithoutChange() {
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(
		loadFileData(s.T(), "./testdata/nm_detaileddiscoverydata_recv_notify_full_unchanged.json"))

	assertNotifyAcknowledged(s.T(), s.writeHandler, msgCounter)
}

// assertNotifyAcknowledged checks that the notify was answered with a resultData carrying
// errorNumber = 0, and reports the description on failure so the rejecting check is visible.
func assertNotifyAcknowledged(t *testing.T, writeHandler *WriteMessageHandler, msgCounter *model.MsgCounterType) {
	t.Helper()

	raw := writeHandler.ResultWithReference(msgCounter)
	if !assert.NotNil(t, raw, "TC_SPINE_DATA_005: a resultData must be sent") {
		return
	}

	var result model.Datagram
	assert.Nil(t, json.Unmarshal(raw, &result))
	resultData := result.Datagram.Payload.Cmd[0].ResultData
	if !assert.NotNil(t, resultData) || !assert.NotNil(t, resultData.ErrorNumber) {
		return
	}

	description := ""
	if resultData.Description != nil {
		description = string(*resultData.Description)
	}
	assert.Equal(t, uint(0), uint(*resultData.ErrorNumber),
		"TC_SPINE_DATA_005: the notify must be acknowledged with errorNumber = 0 (description: %q)", description)
}

// TC_SPINE_DATA_005: datagram taken from EEBUS living lab certification test run. It is a partial notify whose three
// entityInformation entries carry entityAddress and entityType but no lastStateChange, which the
// device answered with errorNumber 1 and
// "nodemanagement.notifyDetailedDiscoveryData: invalid EntityInformation.Description".
func (s *NodeManagementSuite) TestDetailedDiscovery_RecvNotifyFromCertificationRun() {
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(
		loadFileData(s.T(), "./testdata/nm_detaileddiscoverydata_recv_notify_cert_data005.json"))

	assertNotifyAcknowledged(s.T(), s.writeHandler, msgCounter)
}

func detailedDiscoveryNotify(t *testing.T, partial bool, entities []model.NodeManagementDetailedDiscoveryEntityInformationType, features []model.NodeManagementDetailedDiscoveryFeatureInformationType) []byte {
	cmd := model.CmdType{
		Function: util.Ptr(model.FunctionTypeNodeManagementDetailedDiscoveryData),
		NodeManagementDetailedDiscoveryData: &model.NodeManagementDetailedDiscoveryDataType{
			EntityInformation:  entities,
			FeatureInformation: features,
		},
	}
	if partial {
		cmd.Filter = []model.FilterType{{CmdControl: &model.CmdControlType{Partial: &model.ElementTagType{}}}}
	}

	msg, err := json.Marshal(model.Datagram{Datagram: model.DatagramType{
		Header: model.HeaderType{
			SpecificationVersion: util.Ptr(model.SpecificationVersionType("1.3.0")),
			AddressSource:        &model.FeatureAddressType{Device: util.Ptr(model.AddressDeviceType("Wallbox")), Entity: []model.AddressEntityType{0}, Feature: util.Ptr(model.AddressFeatureType(0))},
			AddressDestination:   &model.FeatureAddressType{Device: util.Ptr(model.AddressDeviceType("HEMS")), Entity: []model.AddressEntityType{0}, Feature: util.Ptr(model.AddressFeatureType(0))},
			MsgCounter:           util.Ptr(model.MsgCounterType(10)),
			CmdClassifier:        util.Ptr(model.CmdClassifierTypeNotify),
			AckRequest:           util.Ptr(true),
		},
		Payload: model.PayloadType{Cmd: []model.CmdType{cmd}},
	}})
	assert.NoError(t, err)

	return msg
}

func discoveryEntity(entity []model.AddressEntityType, eType model.EntityTypeType, change *model.NetworkManagementStateChangeType) model.NodeManagementDetailedDiscoveryEntityInformationType {
	return model.NodeManagementDetailedDiscoveryEntityInformationType{
		Description: &model.NetworkManagementEntityDescriptionDataType{
			EntityAddress:   &model.EntityAddressType{Device: util.Ptr(model.AddressDeviceType("Wallbox")), Entity: entity},
			EntityType:      util.Ptr(eType),
			LastStateChange: change,
		},
	}
}

func discoveryFeature(entity []model.AddressEntityType, id uint, fType model.FeatureTypeType, role model.RoleType, change *model.NetworkManagementStateChangeType) model.NodeManagementDetailedDiscoveryFeatureInformationType {
	return model.NodeManagementDetailedDiscoveryFeatureInformationType{
		Description: &model.NetworkManagementFeatureDescriptionDataType{
			FeatureAddress:  &model.FeatureAddressType{Device: util.Ptr(model.AddressDeviceType("Wallbox")), Entity: entity, Feature: util.Ptr(model.AddressFeatureType(id))},
			FeatureType:     util.Ptr(fType),
			Role:            util.Ptr(role),
			LastStateChange: change,
		},
	}
}

// a notify with an entity marked modified adds and removes the listed features,
// and keeps unchanged features with their data (Protocol Spec 7.1.5 rule 6)
func (s *NodeManagementSuite) TestDetailedDiscovery_RecvNotifyModified() {
	evse := []model.AddressEntityType{1}
	added := util.Ptr(model.NetworkManagementStateChangeTypeAdded)
	removed := util.Ptr(model.NetworkManagementStateChangeTypeRemoved)
	modified := util.Ptr(model.NetworkManagementStateChangeTypeModified)

	for name, msg := range map[string][]byte{
		"partial": detailedDiscoveryNotify(s.T(), true,
			[]model.NodeManagementDetailedDiscoveryEntityInformationType{discoveryEntity(evse, model.EntityTypeTypeEVSE, modified)},
			[]model.NodeManagementDetailedDiscoveryFeatureInformationType{
				discoveryFeature(evse, 2, model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeClient, removed),
				discoveryFeature(evse, 4, model.FeatureTypeTypeMeasurement, model.RoleTypeServer, added),
			}),
		"full": detailedDiscoveryNotify(s.T(), false,
			[]model.NodeManagementDetailedDiscoveryEntityInformationType{
				discoveryEntity([]model.AddressEntityType{0}, model.EntityTypeTypeDeviceInformation, nil),
				discoveryEntity(evse, model.EntityTypeTypeEVSE, nil),
			},
			[]model.NodeManagementDetailedDiscoveryFeatureInformationType{
				discoveryFeature([]model.AddressEntityType{0}, 0, model.FeatureTypeTypeNodeManagement, model.RoleTypeSpecial, nil),
				discoveryFeature([]model.AddressEntityType{0}, 1, model.FeatureTypeTypeDeviceClassification, model.RoleTypeServer, nil),
				discoveryFeature(evse, 1, model.FeatureTypeTypeDeviceClassification, model.RoleTypeClient, nil),
				discoveryFeature(evse, 3, model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer, nil),
				discoveryFeature(evse, 4, model.FeatureTypeTypeMeasurement, model.RoleTypeServer, nil),
			}),
	} {
		s.Run(name, func() {
			s.BeforeTest("", "")
			_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_reply_file_path))

			entity := s.remoteDevice.Entity(evse)
			ec := entity.FeatureOfAddress(util.Ptr(model.AddressFeatureType(3)))
			data := &model.ElectricalConnectionDescriptionListDataType{
				ElectricalConnectionDescriptionData: []model.ElectricalConnectionDescriptionDataType{{
					ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(1)),
				}},
			}
			_, errT := ec.UpdateData(true, model.FunctionTypeElectricalConnectionDescriptionListData, data, nil, nil)
			assert.Nil(s.T(), errT)

			msgCounter, _ := s.remoteDevice.HandleSpineMesssage(msg)
			waitForAck(s.T(), msgCounter, s.writeHandler)

			assert.Len(s.T(), entity.Features(), 3)
			assert.Nil(s.T(), entity.FeatureOfAddress(util.Ptr(model.AddressFeatureType(2))))
			if f := entity.FeatureOfAddress(util.Ptr(model.AddressFeatureType(4))); assert.NotNil(s.T(), f) {
				assert.Equal(s.T(), model.FeatureTypeTypeMeasurement, f.Type())
			}

			kept := entity.FeatureOfAddress(util.Ptr(model.AddressFeatureType(3)))
			assert.Same(s.T(), ec, kept)
			assert.Equal(s.T(), data, kept.DataCopy(model.FunctionTypeElectricalConnectionDescriptionListData))
		})
	}
}

// featureChanges must not modify the caller's feature descriptions
func (s *NodeManagementSuite) TestDetailedDiscovery_FeatureChangesKeepsInput() {
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_reply_file_path))

	evse := []model.AddressEntityType{1}
	in := []model.NodeManagementDetailedDiscoveryFeatureInformationType{
		discoveryFeature(evse, 4, model.FeatureTypeTypeMeasurement, model.RoleTypeServer, nil),
	}

	changes := featureChanges(s.remoteDevice.Entity(evse), in)

	if assert.NotEmpty(s.T(), changes) {
		assert.Equal(s.T(), model.NetworkManagementStateChangeTypeAdded, *changes[0].Description.LastStateChange)
	}
	assert.Nil(s.T(), in[0].Description.LastStateChange)
}
