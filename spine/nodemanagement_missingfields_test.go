package spine

import (
	"testing"

	"github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/mocks"
	"github.com/enbility/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func TestNodemanagement_SubscriptionCallsMissingFields(t *testing.T) {
	localDevice, localEntity := createLocalDeviceAndEntity(1)
	_, serverFeature := createLocalFeatures(localEntity, model.FeatureTypeTypeDeviceClassification, "")

	remoteDevice := createRemoteDevice(localDevice, "ski", mocks.NewSenderInterface(t))
	clientFeature, _ := createRemoteEntityAndFeature(remoteDevice, 1, model.FeatureTypeTypeGeneric, "")

	sut := NewNodeManagement(0, serverFeature.Entity())

	for _, cmd := range []model.CmdType{
		{NodeManagementSubscriptionRequestCall: &model.NodeManagementSubscriptionRequestCallType{}},
		{NodeManagementSubscriptionRequestCall: &model.NodeManagementSubscriptionRequestCallType{
			SubscriptionRequest: &model.SubscriptionManagementRequestCallType{},
		}},
		{NodeManagementSubscriptionRequestCall: &model.NodeManagementSubscriptionRequestCallType{
			SubscriptionRequest: &model.SubscriptionManagementRequestCallType{ClientAddress: clientFeature.Address()},
		}},
		{NodeManagementSubscriptionDeleteCall: &model.NodeManagementSubscriptionDeleteCallType{}},
		{NodeManagementSubscriptionDeleteCall: &model.NodeManagementSubscriptionDeleteCallType{
			SubscriptionDelete: &model.SubscriptionManagementDeleteCallType{},
		}},
		{NodeManagementSubscriptionDeleteCall: &model.NodeManagementSubscriptionDeleteCallType{
			SubscriptionDelete: &model.SubscriptionManagementDeleteCallType{ServerAddress: serverFeature.Address()},
		}},
	} {
		msg := api.Message{
			Cmd:           cmd,
			CmdClassifier: model.CmdClassifierTypeCall,
			DeviceRemote:  remoteDevice,
			FeatureRemote: clientFeature,
		}
		assert.NotNil(t, sut.HandleMessage(&msg))
	}
}

func TestNodemanagement_BindingCallsMissingFields(t *testing.T) {
	localDevice, localEntity := createLocalDeviceAndEntity(1)
	_, serverFeature := createLocalFeatures(localEntity, model.FeatureTypeTypeLoadControl, "")

	remoteDevice := createRemoteDevice(localDevice, "ski", mocks.NewSenderInterface(t))
	clientFeature, _ := createRemoteEntityAndFeature(remoteDevice, 1, model.FeatureTypeTypeLoadControl, "")

	sut := NewNodeManagement(0, serverFeature.Entity())

	for _, cmd := range []model.CmdType{
		{NodeManagementBindingRequestCall: &model.NodeManagementBindingRequestCallType{}},
		{NodeManagementBindingRequestCall: &model.NodeManagementBindingRequestCallType{
			BindingRequest: &model.BindingManagementRequestCallType{},
		}},
		{NodeManagementBindingRequestCall: &model.NodeManagementBindingRequestCallType{
			BindingRequest: &model.BindingManagementRequestCallType{ClientAddress: clientFeature.Address()},
		}},
		{NodeManagementBindingDeleteCall: &model.NodeManagementBindingDeleteCallType{}},
		{NodeManagementBindingDeleteCall: &model.NodeManagementBindingDeleteCallType{
			BindingDelete: &model.BindingManagementDeleteCallType{},
		}},
		{NodeManagementBindingDeleteCall: &model.NodeManagementBindingDeleteCallType{
			BindingDelete: &model.BindingManagementDeleteCallType{ServerAddress: serverFeature.Address()},
		}},
	} {
		msg := api.Message{
			Cmd:           cmd,
			CmdClassifier: model.CmdClassifierTypeCall,
			DeviceRemote:  remoteDevice,
			FeatureRemote: clientFeature,
		}
		assert.NotNil(t, sut.HandleMessage(&msg))
	}
}
