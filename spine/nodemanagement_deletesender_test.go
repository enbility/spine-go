package spine

import (
	"testing"

	"github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/mocks"
	"github.com/enbility/spine-go/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNodemanagement_SubscriptionDeleteOtherDevice(t *testing.T) {
	localDevice, localEntity := createLocalDeviceAndEntity(1)
	_, serverFeature := createLocalFeatures(localEntity, model.FeatureTypeTypeDeviceClassification, "")

	remoteDevice := createRemoteDevice(localDevice, "ski", mocks.NewSenderInterface(t))
	clientFeature, _ := createRemoteEntityAndFeature(remoteDevice, 1, model.FeatureTypeTypeGeneric, "")
	localDevice.AddRemoteDeviceForSki(remoteDevice.ski, remoteDevice)

	remoteDevice2 := createRemoteDevice(localDevice, "ski2", mocks.NewSenderInterface(t))
	clientFeature2, _ := createRemoteEntityAndFeature(remoteDevice2, 1, model.FeatureTypeTypeGeneric, "")
	localDevice.AddRemoteDeviceForSki(remoteDevice2.ski, remoteDevice2)

	sut := NewNodeManagement(0, serverFeature.Entity())
	subscriptionMgr := sut.Device().SubscriptionManager()

	require.Nil(t, subscriptionMgr.AddSubscription(remoteDevice, model.SubscriptionManagementRequestCallType{
		ClientAddress: clientFeature.Address(),
		ServerAddress: serverFeature.Address(),
	}))

	// SPINE 7.4.4 rule 2: the sender's device must be one of the two parties
	serverAddress := *serverFeature.Address()
	for _, server := range []*model.FeatureAddressType{serverFeature.Address(), &serverAddress} {
		serverAddress.Device = nil

		msg := api.Message{
			Cmd: model.CmdType{
				NodeManagementSubscriptionDeleteCall: NewNodeManagementSubscriptionDeleteCallType(clientFeature.Address(), server),
			},
			CmdClassifier: model.CmdClassifierTypeCall,
			DeviceRemote:  remoteDevice2,
			FeatureRemote: clientFeature2,
		}
		assert.NotNil(t, sut.HandleMessage(&msg))
		assert.True(t, subscriptionMgr.HasSubscription(clientFeature.Address(), serverFeature.Address()))
	}
}

func TestNodemanagement_BindingDeleteOtherDevice(t *testing.T) {
	localDevice, localEntity := createLocalDeviceAndEntity(1)
	_, serverFeature := createLocalFeatures(localEntity, model.FeatureTypeTypeLoadControl, "")

	remoteDevice := createRemoteDevice(localDevice, "ski", mocks.NewSenderInterface(t))
	clientFeature, _ := createRemoteEntityAndFeature(remoteDevice, 1, model.FeatureTypeTypeLoadControl, "")
	localDevice.AddRemoteDeviceForSki(remoteDevice.ski, remoteDevice)

	remoteDevice2 := createRemoteDevice(localDevice, "ski2", mocks.NewSenderInterface(t))
	clientFeature2, _ := createRemoteEntityAndFeature(remoteDevice2, 1, model.FeatureTypeTypeLoadControl, "")
	localDevice.AddRemoteDeviceForSki(remoteDevice2.ski, remoteDevice2)

	sut := NewNodeManagement(0, serverFeature.Entity())
	bindingMgr := sut.Device().BindingManager()

	require.Nil(t, bindingMgr.AddBinding(remoteDevice, model.BindingManagementRequestCallType{
		ClientAddress: clientFeature.Address(),
		ServerAddress: serverFeature.Address(),
	}))

	// SPINE 7.3.4 rule 2: the sender's device must be one of the two parties
	serverAddress := *serverFeature.Address()
	for _, server := range []*model.FeatureAddressType{serverFeature.Address(), &serverAddress} {
		serverAddress.Device = nil

		msg := api.Message{
			Cmd: model.CmdType{
				NodeManagementBindingDeleteCall: NewNodeManagementBindingDeleteCallType(clientFeature.Address(), server),
			},
			CmdClassifier: model.CmdClassifierTypeCall,
			DeviceRemote:  remoteDevice2,
			FeatureRemote: clientFeature2,
		}
		assert.NotNil(t, sut.HandleMessage(&msg))
		assert.True(t, bindingMgr.HasBinding(clientFeature.Address(), serverFeature.Address()))
	}
}
