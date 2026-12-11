package spine

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

const (
	nm_detaileddiscoverydata_send_read_file_prefix   = "./testdata/nm_detaileddiscoverydata_send_read"
	nm_detaileddiscoverydata_recv_read_file_path     = "./testdata/nm_detaileddiscoverydata_recv_read.json"
	nm_detaileddiscoverydata_send_reply_file_prefix  = "./testdata/nm_detaileddiscoverydata_send_reply"
	nm_detaileddiscoverydata_recv_read_ack_file_path = "./testdata/nm_detaileddiscoverydata_recv_read_ack.json"
	nm_subscriptionRequestCall_recv_call_file_path   = "./testdata/nm_subscriptionRequestCall_recv_call.json"
	nm_subscriptionRequestCall_recv_call_early_path  = "./testdata/nm_subscriptionRequestCall_recv_call_early.json"
	nm_bindingRequestCall_recv_call_early_path       = "./testdata/nm_bindingRequestCall_recv_call_early.json"
	nm_destinationListData_recv_read_file_path       = "./testdata/nm_destinationListData_recv_read.json"
	nm_destinationListData_send_reply_file_prefix    = "./testdata/nm_destinationListData_send_reply"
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

// TC_SPINE_DDISC_001: a client-capable DUT actively sends an initial nodeManagementDetailedDiscoveryData read on a new connection.
func (s *NodeManagementSuite) TestDetailedDiscovery_SendRead() {
	// Act (see BeforeTest)

	// Assert
	sendBytes := s.writeHandler.LastMessage()
	checkSentData(s.T(), sendBytes, nm_detaileddiscoverydata_send_read_file_prefix)
}

// TC_SPINE_DATA_004: a reply carries msgCounterReference matching the originating request's msgCounter (fetched here via MessageWithReference).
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

// TC_SPINE_DATA_005: acknowledge a received notify datagram (ackRequest set) with a resultData message (errorNumber = 0).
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

// add a local DeviceDiagnosis server at entity [1] feature 1, the target of the
// early subscription and binding request test data
func (s *NodeManagementSuite) addDeviceDiagnosisServer() api.FeatureLocalInterface {
	entity := NewEntityLocal(s.sut, model.EntityTypeTypeCEM, []model.AddressEntityType{1}, time.Second*4)
	feature := NewFeatureLocal(entity.NextFeatureId(), entity, model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer)
	entity.AddFeature(feature)
	s.sut.AddEntity(entity)

	return feature
}

// a subscription request arriving before the detailed discovery reply is deferred
// and processed once the remote device address and features are known
func (s *NodeManagementSuite) TestSubscriptionRequestCall_BeforeDetailedDiscovery() {
	server := s.addDeviceDiagnosisServer()

	// Act
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), nm_subscriptionRequestCall_recv_call_early_path))

	// Assert: neither answered nor rejected yet
	assert.Nil(s.T(), s.writeHandler.ResultWithReference(msgCounter))

	remoteDevice := s.sut.RemoteDeviceForSki(s.remoteSki)
	assert.Equal(s.T(), 0, len(s.sut.SubscriptionManager().SubscriptionsForRemoteDevice(remoteDevice)))

	// Act
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_reply_file_path))

	// Assert: processed and acknowledged with the delayed result
	waitForAck(s.T(), msgCounter, s.writeHandler)

	subscriptionsForDevice := s.sut.SubscriptionManager().SubscriptionsForRemoteDevice(remoteDevice)
	assert.Equal(s.T(), 1, len(subscriptionsForDevice))
	subscriptionsOnFeature := s.sut.SubscriptionManager().SubscriptionsForFeatureAddress(*server.Address())
	assert.Equal(s.T(), 1, len(subscriptionsOnFeature))
}

// a binding request arriving before the detailed discovery reply is deferred alike
func (s *NodeManagementSuite) TestBindingRequestCall_BeforeDetailedDiscovery() {
	server := s.addDeviceDiagnosisServer()

	// Act
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), nm_bindingRequestCall_recv_call_early_path))

	// Assert: neither answered nor rejected yet
	assert.Nil(s.T(), s.writeHandler.ResultWithReference(msgCounter))

	remoteDevice := s.sut.RemoteDeviceForSki(s.remoteSki)
	assert.Equal(s.T(), 0, len(s.sut.BindingManager().BindingsForRemoteDevice(remoteDevice)))

	// Act
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_reply_file_path))

	// Assert: processed and acknowledged with the delayed result
	waitForAck(s.T(), msgCounter, s.writeHandler)

	bindingsForDevice := s.sut.BindingManager().BindingsForRemoteDevice(remoteDevice)
	assert.Equal(s.T(), 1, len(bindingsForDevice))
	bindingsOnFeature := s.sut.BindingManager().BindingsForFeatureAddress(*server.Address())
	assert.Equal(s.T(), 1, len(bindingsOnFeature))
}

// a deferred subscription request is answered with a timeout error if the detailed
// discovery does not complete within the maximum response delay
func (s *NodeManagementSuite) TestSubscriptionRequestCall_DiscoveryTimeout() {
	timeout := deferredRequestTimeout
	deferredRequestTimeout = 10 * time.Millisecond
	defer func() { deferredRequestTimeout = timeout }()

	// Act
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), nm_subscriptionRequestCall_recv_call_early_path))

	assert.Eventually(s.T(), func() bool {
		return s.writeHandler.ResultWithReference(msgCounter) != nil
	}, time.Second, 10*time.Millisecond)

	// Assert
	assert.Equal(s.T(), model.ErrorNumberTypeTimeout, resultErrorNumber(s.T(), msgCounter, s.writeHandler))

	// the late discovery reply does not process the request anymore
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_reply_file_path))

	remoteDevice := s.sut.RemoteDeviceForSki(s.remoteSki)
	assert.Equal(s.T(), 0, len(s.sut.SubscriptionManager().SubscriptionsForRemoteDevice(remoteDevice)))
}

// requests beyond the deferred limit are processed and rejected right away
func (s *NodeManagementSuite) TestSubscriptionRequestCall_DeferredLimit() {
	nodeManagement := s.sut.NodeManagement().(*NodeManagement)
	defer nodeManagement.removeDeferredRequests(s.remoteSki)

	subscriptionRequest := func() *api.Message {
		return &api.Message{
			RequestHeader: &model.HeaderType{},
			CmdClassifier: model.CmdClassifierTypeCall,
			Cmd: model.CmdType{
				NodeManagementSubscriptionRequestCall: &model.NodeManagementSubscriptionRequestCallType{},
			},
			DeviceRemote: s.remoteDevice,
		}
	}

	for range maxDeferredRequests {
		assert.True(s.T(), nodeManagement.deferRequest(subscriptionRequest()))
	}

	assert.False(s.T(), nodeManagement.deferRequest(subscriptionRequest()))
}

// a subscription request naming a client device address which is not the sending
// device is still rejected
func (s *NodeManagementSuite) TestSubscriptionRequestCall_InvalidAddress() {
	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), wallbox_detaileddiscoverydata_recv_reply_file_path))

	// Act
	msgCounter, _ := s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), nm_subscriptionRequestCall_recv_call_file_path))

	// Assert
	assert.Equal(s.T(), model.ErrorNumberTypeGeneralError, resultErrorNumber(s.T(), msgCounter, s.writeHandler))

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
