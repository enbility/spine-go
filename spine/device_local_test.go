package spine

import (
	"sync"
	"testing"
	"time"

	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

func TestDeviceLocalSuite(t *testing.T) {
	suite.Run(t, new(DeviceLocalTestSuite))
}

type DeviceLocalTestSuite struct {
	suite.Suite

	lastMessage string
}

var _ shipapi.ShipConnectionDataWriterInterface = (*DeviceLocalTestSuite)(nil)

func (d *DeviceLocalTestSuite) WriteShipMessageWithPayload(msg []byte) {
	d.lastMessage = string(msg)
}

func (d *DeviceLocalTestSuite) Test_remoteNodeManagementFeature() {
	sut := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	feature := sut.remoteNodeManagementFeature(nil)
	assert.Nil(d.T(), feature)

	ski := "test"
	_ = sut.SetupRemoteDevice(ski, d)
	remoteDevice := sut.RemoteDeviceForSki(ski)

	feature = sut.remoteNodeManagementFeature(remoteDevice)
	assert.NotNil(d.T(), feature)

	remoteDevice.RemoveEntityByAddress([]model.AddressEntityType{0})
	feature = sut.remoteNodeManagementFeature(remoteDevice)
	assert.Nil(d.T(), feature)
}

func (d *DeviceLocalTestSuite) Test_RemoveRemoteDevice() {
	sut := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)

	ski := "test"
	_ = sut.SetupRemoteDevice(ski, d)
	rDevice := sut.RemoteDeviceForSki(ski)
	assert.NotNil(d.T(), rDevice)

	sut.RemoveRemoteDeviceConnection(ski)

	rDevice = sut.RemoteDeviceForSki(ski)
	assert.Nil(d.T(), rDevice)

	// removing twice should not trigger anything
	sut.RemoveRemoteDeviceConnection(ski)
	rDevice = sut.RemoteDeviceForSki(ski)
	assert.Nil(d.T(), rDevice)
}

func (d *DeviceLocalTestSuite) Test_RemoteDevice() {
	sut := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	localEntity := NewEntityLocal(sut, model.EntityTypeTypeCEM, NewAddressEntityType([]uint{1}), time.Second*4)
	sut.AddEntity(localEntity)

	f := NewFeatureLocal(1, localEntity, model.FeatureTypeTypeElectricalConnection, model.RoleTypeClient)
	localEntity.AddFeature(f)
	f = NewFeatureLocal(2, localEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeClient)
	localEntity.AddFeature(f)
	f = NewFeatureLocal(3, localEntity, model.FeatureTypeTypeLoadControl, model.RoleTypeClient)
	localEntity.AddFeature(f)

	ski := "test"
	remoteI := sut.RemoteDeviceForSki(ski)
	assert.Nil(d.T(), remoteI)

	devices := sut.RemoteDevices()
	assert.Equal(d.T(), 0, len(devices))

	_ = sut.SetupRemoteDevice(ski, d)
	remoteI = sut.RemoteDeviceForSki(ski)
	assert.NotNil(d.T(), remoteI)
	remote := remoteI.(*DeviceRemote)
	remote.address = util.Ptr(model.AddressDeviceType("remoteDevice"))

	re := NewEntityRemote(remote, model.EntityTypeTypeCEM, []model.AddressEntityType{1})
	rf := NewFeatureRemote(1, re, model.FeatureTypeTypeGeneric, model.RoleTypeClient)
	re.AddFeature(rf)
	remote.AddEntity(re)

	devices = sut.RemoteDevices()
	assert.Equal(d.T(), 1, len(devices))

	entities := sut.Entities()
	assert.Equal(d.T(), 2, len(entities))

	entity1 := sut.Entity([]model.AddressEntityType{1})
	assert.NotNil(d.T(), entity1)

	entity1 = sut.EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(d.T(), entity1)

	entity2 := sut.Entity([]model.AddressEntityType{2})
	assert.Nil(d.T(), entity2)

	entity2 = sut.EntityForType(model.EntityTypeTypeGridGuard)
	assert.Nil(d.T(), entity2)

	featureAddress := &model.FeatureAddressType{
		Entity:  []model.AddressEntityType{1},
		Feature: util.Ptr(model.AddressFeatureType(1)),
	}
	feature1 := sut.FeatureByAddress(featureAddress)
	assert.NotNil(d.T(), feature1)

	feature2 := localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeMeasurement, model.RoleTypeClient)
	assert.NotNil(d.T(), feature2)

	featureAddress = &model.FeatureAddressType{
		Device:  remote.Address(),
		Entity:  []model.AddressEntityType{0},
		Feature: util.Ptr(model.AddressFeatureType(0)),
	}

	subscription := model.SubscriptionManagementRequestCallType{
		ClientAddress:     featureAddress,
		ServerAddress:     sut.NodeManagement().Address(),
		ServerFeatureType: util.Ptr(model.FeatureTypeTypeNodeManagement),
	}
	err := sut.SubscriptionManager().AddSubscription(remote, subscription)
	assert.Nil(d.T(), err)

	newSubEntity := NewEntityLocal(sut, model.EntityTypeTypeEV, NewAddressEntityType([]uint{1, 1}), time.Second*4)
	f = NewFeatureLocal(1, newSubEntity, model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	f.AddFunctionType(model.FunctionTypeLoadControlLimitListData, true, true)
	newSubEntity.AddFeature(f)

	sut.AddEntity(newSubEntity)

	// A notification should have been sent
	expectedNotifyMsg := `{"datagram":{"header":{"specificationVersion":"1.3.0","addressSource":{"device":"address","entity":[0],"feature":0},"addressDestination":{"device":"remoteDevice","entity":[0],"feature":0},"msgCounter":2,"cmdClassifier":"notify"},"payload":{"cmd":[{"function":"nodeManagementDetailedDiscoveryData","filter":[{"cmdControl":{"partial":{}}}],"nodeManagementDetailedDiscoveryData":{"specificationVersionList":{"specificationVersion":["1.3.0"]},"deviceInformation":{"description":{"deviceAddress":{"device":"address"},"deviceType":"EnergyManagementSystem","networkFeatureSet":"smart"}},"entityInformation":[{"description":{"entityAddress":{"entity":[1,1]},"entityType":"EV","lastStateChange":"added"}}],"featureInformation":[{"description":{"featureAddress":{"entity":[1,1],"feature":1},"featureType":"LoadControl","role":"server","supportedFunction":[{"function":"loadControlLimitListData","possibleOperations":{"read":{},"write":{"partial":{}}}}]}}]}}]}}}`
	assert.Equal(d.T(), expectedNotifyMsg, d.lastMessage)

	entities = sut.Entities()
	assert.Equal(d.T(), 3, len(entities))

	binding := model.BindingManagementRequestCallType{
		ClientAddress:     rf.Address(),
		ServerAddress:     f.Address(),
		ServerFeatureType: util.Ptr(model.FeatureTypeTypeLoadControl),
	}
	err = sut.BindingManager().AddBinding(remote, binding)
	assert.Nil(d.T(), err)

	sut.RemoveEntity(newSubEntity)
	// A notification should have been sent
	expectedNotifyMsg = `{"datagram":{"header":{"specificationVersion":"1.3.0","addressSource":{"device":"address","entity":[0],"feature":0},"addressDestination":{"device":"remoteDevice","entity":[0],"feature":0},"msgCounter":3,"cmdClassifier":"notify"},"payload":{"cmd":[{"function":"nodeManagementDetailedDiscoveryData","filter":[{"cmdControl":{"partial":{}}}],"nodeManagementDetailedDiscoveryData":{"specificationVersionList":{"specificationVersion":["1.3.0"]},"deviceInformation":{"description":{"deviceAddress":{"device":"address"},"deviceType":"EnergyManagementSystem","networkFeatureSet":"smart"}},"entityInformation":[{"description":{"entityAddress":{"entity":[1,1]},"entityType":"EV","lastStateChange":"removed"}}]}}]}}}`
	assert.Equal(d.T(), expectedNotifyMsg, d.lastMessage)

	entities = sut.Entities()
	assert.Equal(d.T(), 2, len(entities))

	sut.RemoveEntity(entity1)
	// A notification should have been sent
	expectedNotifyMsg = `{"datagram":{"header":{"specificationVersion":"1.3.0","addressSource":{"device":"address","entity":[0],"feature":0},"addressDestination":{"device":"remoteDevice","entity":[0],"feature":0},"msgCounter":4,"cmdClassifier":"notify"},"payload":{"cmd":[{"function":"nodeManagementDetailedDiscoveryData","filter":[{"cmdControl":{"partial":{}}}],"nodeManagementDetailedDiscoveryData":{"specificationVersionList":{"specificationVersion":["1.3.0"]},"deviceInformation":{"description":{"deviceAddress":{"device":"address"},"deviceType":"EnergyManagementSystem","networkFeatureSet":"smart"}},"entityInformation":[{"description":{"entityAddress":{"entity":[1]},"entityType":"CEM","lastStateChange":"removed"}}]}}]}}}`
	assert.Equal(d.T(), expectedNotifyMsg, d.lastMessage)

	entities = sut.Entities()
	assert.Equal(d.T(), 1, len(entities))

	sut.RemoveRemoteDevice(ski)
	remoteI = sut.RemoteDeviceForSki(ski)
	assert.Nil(d.T(), remoteI)
}

func (d *DeviceLocalTestSuite) Test_RemoveRemoteDeviceConnection_Concurrent() {
	sut := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)

	handler := newTestEventHandler("local")
	_ = sut.events.subscribe(api.EventHandlerLevelCore, handler)

	ski := "test"
	for i := 0; i < 200; i++ {
		_ = sut.SetupRemoteDevice(ski, d)
		rDevice := sut.RemoteDeviceForSki(ski)

		var start, wg sync.WaitGroup
		start.Add(1)
		for j := 0; j < 2; j++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				start.Wait()
				sut.RemoveRemoteDeviceConnection(ski)
			}()
		}
		start.Done()
		wg.Wait()

		removed := 0
		for _, event := range handler.receivedEvents() {
			if event.EventType == api.EventTypeDeviceChange &&
				event.ChangeType == api.ElementChangeRemove &&
				event.Device == rDevice {
				removed++
			}
		}
		if !assert.Equal(d.T(), 1, removed, "round %d", i) {
			return
		}
	}
}

type hookSubscriptionManager struct {
	api.SubscriptionManagerInterface
	hook  func()
	calls int
}

func (h *hookSubscriptionManager) RemoveSubscriptionsForRemoteDevice(remoteDevice api.DeviceRemoteInterface) {
	h.calls++
	if hook := h.hook; hook != nil {
		h.hook = nil
		hook()
	}
	h.SubscriptionManagerInterface.RemoveSubscriptionsForRemoteDevice(remoteDevice)
}

// only the caller that removed the device may clean up its subscriptions and bindings,
// a losing caller would otherwise clear those of a new device for the same SKI
func (d *DeviceLocalTestSuite) Test_RemoveRemoteDeviceConnection_LoserDoesNotCleanUp() {
	sut := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)

	ski := "test"
	_ = sut.SetupRemoteDevice(ski, d)

	mgr := &hookSubscriptionManager{SubscriptionManagerInterface: sut.subscriptionManager}
	sut.subscriptionManager = mgr

	// a second remove runs while the first one is cleaning up
	mgr.hook = func() { sut.RemoveRemoteDeviceConnection(ski) }
	sut.RemoveRemoteDeviceConnection(ski)

	assert.Nil(d.T(), sut.RemoteDeviceForSki(ski))
	assert.Equal(d.T(), 1, mgr.calls)
}

// a new connection for the same SKI (SHIP double connection) must not keep
// the bindings and subscriptions of the replaced device
func (d *DeviceLocalTestSuite) Test_SetupRemoteDevice_ReplacesExisting() {
	sut := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	localEntity := NewEntityLocal(sut, model.EntityTypeTypeCEM, NewAddressEntityType([]uint{1}), time.Second*4)
	sut.AddEntity(localEntity)
	lf := NewFeatureLocal(1, localEntity, model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	localEntity.AddFeature(lf)

	ski := "test"
	_ = sut.SetupRemoteDevice(ski, d)
	oldRemote := sut.RemoteDeviceForSki(ski).(*DeviceRemote)
	oldRemote.address = util.Ptr(model.AddressDeviceType("remoteDevice"))
	re := NewEntityRemote(oldRemote, model.EntityTypeTypeGridGuard, []model.AddressEntityType{1})
	rf := NewFeatureRemote(1, re, model.FeatureTypeTypeLoadControl, model.RoleTypeClient)
	re.AddFeature(rf)
	oldRemote.AddEntity(re)

	subscription := model.SubscriptionManagementRequestCallType{
		ClientAddress:     rf.Address(),
		ServerAddress:     lf.Address(),
		ServerFeatureType: util.Ptr(model.FeatureTypeTypeLoadControl),
	}
	assert.Nil(d.T(), sut.SubscriptionManager().AddSubscription(oldRemote, subscription))
	binding := model.BindingManagementRequestCallType{
		ClientAddress:     rf.Address(),
		ServerAddress:     lf.Address(),
		ServerFeatureType: util.Ptr(model.FeatureTypeTypeLoadControl),
	}
	assert.Nil(d.T(), sut.BindingManager().AddBinding(oldRemote, binding))

	handler := newTestEventHandler("local")
	_ = sut.events.subscribe(api.EventHandlerLevelCore, handler)

	_ = sut.SetupRemoteDevice(ski, d)

	newRemote := sut.RemoteDeviceForSki(ski)
	assert.NotNil(d.T(), newRemote)
	assert.NotSame(d.T(), oldRemote, newRemote)
	assert.Equal(d.T(), 1, len(sut.RemoteDevices()))
	assert.False(d.T(), sut.SubscriptionManager().HasSubscription(rf.Address(), lf.Address()))
	assert.False(d.T(), sut.BindingManager().HasBinding(rf.Address(), lf.Address()))

	removed := false
	for _, event := range handler.receivedEvents() {
		if event.EventType == api.EventTypeDeviceChange &&
			event.ChangeType == api.ElementChangeRemove &&
			event.Device == oldRemote {
			removed = true
		}
	}
	assert.True(d.T(), removed)
}

func (d *DeviceLocalTestSuite) Test_ProcessCmd_NotifyError() {
	sut := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	localEntity := NewEntityLocal(sut, model.EntityTypeTypeCEM, NewAddressEntityType([]uint{1}), time.Second*4)
	localFeature := NewFeatureLocal(50, localEntity, model.FeatureTypeTypeSensing, model.RoleTypeClient)
	localEntity.AddFeature(localFeature)
	sut.AddEntity(localEntity)

	ski := "test"
	_ = sut.SetupRemoteDevice(ski, d)
	remote := sut.RemoteDeviceForSki(ski)
	assert.NotNil(d.T(), remote)
	remoteEntity := NewEntityRemote(remote, model.EntityTypeTypeCEM, []model.AddressEntityType{1})
	remoteFeature := NewFeatureRemote(50, remoteEntity, model.FeatureTypeTypeSensing, model.RoleTypeServer)
	remoteEntity.AddFeature(remoteFeature)
	remote.AddEntity(remoteEntity)

	datagram := model.DatagramType{
		Header: model.HeaderType{
			AddressSource:      remoteFeature.Address(),
			AddressDestination: localFeature.Address(),
			MsgCounter:         util.Ptr(model.MsgCounterType(1)),
			CmdClassifier:      util.Ptr(model.CmdClassifierTypeNotify),
		},
		Payload: model.PayloadType{
			Cmd: []model.CmdType{
				{
					Function: util.Ptr(model.FunctionTypeSensingListData),
					Filter:   filterEmptyPartial(),
					SensingListData: &model.SensingListDataType{
						SensingData: []model.SensingDataType{
							{
								Timestamp: model.NewAbsoluteOrRelativeTimeTypeFromTime(time.Now()),
								Value:     model.NewScaledNumberType(99),
							},
						},
					},
				},
			},
		},
	}

	err := sut.ProcessCmd(datagram, remote)
	assert.NotNil(d.T(), err)
}

func (d *DeviceLocalTestSuite) Test_ProcessCmd_Errors() {
	sut := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	localEntity := NewEntityLocal(sut, model.EntityTypeTypeCEM, NewAddressEntityType([]uint{1}), time.Second*4)
	sut.AddEntity(localEntity)

	ski := "test"
	_ = sut.SetupRemoteDevice(ski, d)
	remote := sut.RemoteDeviceForSki(ski)
	assert.NotNil(d.T(), remote)

	datagram := model.DatagramType{
		Header: model.HeaderType{
			AddressSource: &model.FeatureAddressType{
				Device: util.Ptr(model.AddressDeviceType("localdevice")),
			},
			AddressDestination: &model.FeatureAddressType{
				Device: util.Ptr(model.AddressDeviceType("localdevice")),
			},
			MsgCounter:    util.Ptr(model.MsgCounterType(1)),
			CmdClassifier: util.Ptr(model.CmdClassifierTypeRead),
		},
		Payload: model.PayloadType{
			Cmd: []model.CmdType{},
		},
	}

	err := sut.ProcessCmd(datagram, remote)
	assert.NotNil(d.T(), err)

	datagram = model.DatagramType{
		Header: model.HeaderType{
			AddressSource: &model.FeatureAddressType{
				Device: util.Ptr(model.AddressDeviceType("localdevice")),
			},
			AddressDestination: &model.FeatureAddressType{
				Device: util.Ptr(model.AddressDeviceType("localdevice")),
			},
			MsgCounter:    util.Ptr(model.MsgCounterType(1)),
			CmdClassifier: util.Ptr(model.CmdClassifierTypeRead),
		},
		Payload: model.PayloadType{
			Cmd: []model.CmdType{
				{},
			},
		},
	}

	err = sut.ProcessCmd(datagram, remote)
	assert.NotNil(d.T(), err)
}

func (d *DeviceLocalTestSuite) Test_ProcessCmd() {
	sut := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	localEntity := NewEntityLocal(sut, model.EntityTypeTypeCEM, NewAddressEntityType([]uint{1}), time.Second*4)
	sut.AddEntity(localEntity)

	f1 := NewFeatureLocal(1, localEntity, model.FeatureTypeTypeElectricalConnection, model.RoleTypeClient)
	localEntity.AddFeature(f1)
	f2 := NewFeatureLocal(2, localEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeClient)
	localEntity.AddFeature(f2)
	f3 := NewFeatureLocal(3, localEntity, model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
	localEntity.AddFeature(f3)

	ski := "test"
	remoteDeviceName := "remote"
	_ = sut.SetupRemoteDevice(ski, d)
	remote := sut.RemoteDeviceForSki(ski)
	assert.NotNil(d.T(), remote)

	entityAddress1 := &model.EntityAddressType{
		Device: util.Ptr(model.AddressDeviceType(remoteDeviceName)),
		Entity: []model.AddressEntityType{1},
	}
	entityAddress2 := &model.EntityAddressType{
		Device: util.Ptr(model.AddressDeviceType(remoteDeviceName)),
		Entity: []model.AddressEntityType{2},
	}
	detailedData := &model.NodeManagementDetailedDiscoveryDataType{
		DeviceInformation: &model.NodeManagementDetailedDiscoveryDeviceInformationType{
			Description: &model.NetworkManagementDeviceDescriptionDataType{
				DeviceAddress: &model.DeviceAddressType{
					Device: util.Ptr(model.AddressDeviceType(remoteDeviceName)),
				},
			},
		},
		EntityInformation: []model.NodeManagementDetailedDiscoveryEntityInformationType{
			{
				Description: &model.NetworkManagementEntityDescriptionDataType{
					EntityAddress:   entityAddress1,
					EntityType:      util.Ptr(model.EntityTypeTypeEVSE),
					LastStateChange: util.Ptr(model.NetworkManagementStateChangeTypeAdded),
				},
			},
			{
				Description: &model.NetworkManagementEntityDescriptionDataType{
					EntityAddress:   entityAddress2,
					EntityType:      util.Ptr(model.EntityTypeTypeEVSE),
					LastStateChange: util.Ptr(model.NetworkManagementStateChangeTypeAdded),
				},
			},
		},
		FeatureInformation: []model.NodeManagementDetailedDiscoveryFeatureInformationType{
			{
				Description: &model.NetworkManagementFeatureDescriptionDataType{
					FeatureAddress: &model.FeatureAddressType{
						Device:  util.Ptr(model.AddressDeviceType(remoteDeviceName)),
						Entity:  []model.AddressEntityType{1},
						Feature: util.Ptr(model.AddressFeatureType(1)),
					},
					FeatureType: util.Ptr(model.FeatureTypeTypeElectricalConnection),
					Role:        util.Ptr(model.RoleTypeServer),
				},
			},
			{
				Description: &model.NetworkManagementFeatureDescriptionDataType{
					FeatureAddress: &model.FeatureAddressType{
						Device:  util.Ptr(model.AddressDeviceType(remoteDeviceName)),
						Entity:  []model.AddressEntityType{2},
						Feature: util.Ptr(model.AddressFeatureType(1)),
					},
					FeatureType: util.Ptr(model.FeatureTypeTypeElectricalConnection),
					Role:        util.Ptr(model.RoleTypeServer),
				},
			},
		},
	}
	_, err := remote.AddEntityAndFeatures(true, detailedData, entityAddress1)
	assert.Nil(d.T(), err)

	datagram := model.DatagramType{
		Header: model.HeaderType{
			AddressSource: &model.FeatureAddressType{
				Device:  util.Ptr(model.AddressDeviceType(remoteDeviceName)),
				Entity:  []model.AddressEntityType{1},
				Feature: util.Ptr(model.AddressFeatureType(1)),
			},
			AddressDestination: &model.FeatureAddressType{
				Device: util.Ptr(model.AddressDeviceType("localdevice")),
				Entity: []model.AddressEntityType{1},
			},
			MsgCounter:    util.Ptr(model.MsgCounterType(1)),
			CmdClassifier: util.Ptr(model.CmdClassifierTypeRead),
		},
		Payload: model.PayloadType{
			Cmd: []model.CmdType{},
		},
	}

	err = sut.ProcessCmd(datagram, remote)
	assert.NotNil(d.T(), err)

	cmd := model.CmdType{
		ElectricalConnectionParameterDescriptionListData: &model.ElectricalConnectionParameterDescriptionListDataType{},
	}

	datagram.Payload.Cmd = append(datagram.Payload.Cmd, cmd)

	err = sut.ProcessCmd(datagram, remote)
	assert.NotNil(d.T(), err)

	datagram.Header.AddressDestination.Feature = util.Ptr(model.AddressFeatureType(1))

	err = sut.ProcessCmd(datagram, remote)
	assert.NotNil(d.T(), err)

	datagram.Header.AddressDestination.Feature = util.Ptr(model.AddressFeatureType(3))

	err = sut.ProcessCmd(datagram, remote)
	assert.Nil(d.T(), err)

	datagram = model.DatagramType{
		Header: model.HeaderType{
			AddressSource: &model.FeatureAddressType{
				Device:  util.Ptr(model.AddressDeviceType(remoteDeviceName)),
				Entity:  []model.AddressEntityType{1},
				Feature: util.Ptr(model.AddressFeatureType(1)),
			},
			AddressDestination: &model.FeatureAddressType{
				Device:  util.Ptr(model.AddressDeviceType("localdevice")),
				Entity:  []model.AddressEntityType{1},
				Feature: util.Ptr(model.AddressFeatureType(3)),
			},
			MsgCounter: util.Ptr(model.MsgCounterType(1)),
		},
		Payload: model.PayloadType{
			Cmd: []model.CmdType{
				{ElectricalConnectionParameterDescriptionListData: util.Ptr(model.ElectricalConnectionParameterDescriptionListDataType{})},
			},
		},
	}

	err = sut.ProcessCmd(datagram, remote)
	assert.NotNil(d.T(), err)

	datagram.Header.CmdClassifier = util.Ptr(model.CmdClassifierTypeWrite)

	err = sut.ProcessCmd(datagram, remote)
	assert.NotNil(d.T(), err)

	// TC_SPINE_BIND_002: even with write enabled on the function, a write is rejected while no binding exists (errorNumber 9, BindingIsNecessary).
	f3.AddFunctionType(model.FunctionTypeElectricalConnectionParameterDescriptionListData, true, true)
	err = sut.ProcessCmd(datagram, remote)
	assert.ErrorContains(d.T(), err, "missing binding")
}
