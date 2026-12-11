package spine

import (
	"testing"

	"github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/mocks"
	"github.com/enbility/spine-go/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNodemanagement_SubscriptionDeleteWithoutDevices(t *testing.T) {
	localDevice, localEntity := createLocalDeviceAndEntity(1)
	_, serverFeature := createLocalFeatures(localEntity, model.FeatureTypeTypeDeviceClassification, "")

	remoteDevice := createRemoteDevice(localDevice, "ski", mocks.NewSenderInterface(t))
	clientFeature, _ := createRemoteEntityAndFeature(remoteDevice, 1, model.FeatureTypeTypeGeneric, "")
	localDevice.AddRemoteDeviceForSki(remoteDevice.ski, remoteDevice)

	sut := NewNodeManagement(0, serverFeature.Entity())
	subscriptionMgr := sut.Device().SubscriptionManager()

	require.Nil(t, subscriptionMgr.AddSubscription(remoteDevice, model.SubscriptionManagementRequestCallType{
		ClientAddress: clientFeature.Address(),
		ServerAddress: serverFeature.Address(),
	}))

	// SPINE 7.4.4 rule 1: missing client device is the sender, missing server device the recipient
	clientAddress, serverAddress := *clientFeature.Address(), *serverFeature.Address()
	clientAddress.Device, serverAddress.Device = nil, nil

	msg := api.Message{
		Cmd: model.CmdType{
			NodeManagementSubscriptionDeleteCall: NewNodeManagementSubscriptionDeleteCallType(&clientAddress, &serverAddress),
		},
		CmdClassifier: model.CmdClassifierTypeCall,
		DeviceRemote:  remoteDevice,
		FeatureRemote: clientFeature,
	}
	assert.Nil(t, sut.HandleMessage(&msg))
	assert.False(t, subscriptionMgr.HasSubscription(clientFeature.Address(), serverFeature.Address()))
}

func TestNodemanagement_BindingDeleteWithoutDevices(t *testing.T) {
	localDevice, localEntity := createLocalDeviceAndEntity(1)
	_, serverFeature := createLocalFeatures(localEntity, model.FeatureTypeTypeLoadControl, "")

	remoteDevice := createRemoteDevice(localDevice, "ski", mocks.NewSenderInterface(t))
	clientFeature, _ := createRemoteEntityAndFeature(remoteDevice, 1, model.FeatureTypeTypeLoadControl, "")
	localDevice.AddRemoteDeviceForSki(remoteDevice.ski, remoteDevice)

	sut := NewNodeManagement(0, serverFeature.Entity())
	bindingMgr := sut.Device().BindingManager()

	require.Nil(t, bindingMgr.AddBinding(remoteDevice, model.BindingManagementRequestCallType{
		ClientAddress: clientFeature.Address(),
		ServerAddress: serverFeature.Address(),
	}))

	// SPINE 7.3.4 rule 1: missing client device is the sender, missing server device the recipient
	clientAddress, serverAddress := *clientFeature.Address(), *serverFeature.Address()
	clientAddress.Device, serverAddress.Device = nil, nil

	msg := api.Message{
		Cmd: model.CmdType{
			NodeManagementBindingDeleteCall: NewNodeManagementBindingDeleteCallType(&clientAddress, &serverAddress),
		},
		CmdClassifier: model.CmdClassifierTypeCall,
		DeviceRemote:  remoteDevice,
		FeatureRemote: clientFeature,
	}
	assert.Nil(t, sut.HandleMessage(&msg))
	assert.False(t, bindingMgr.HasBinding(clientFeature.Address(), serverFeature.Address()))
}
