package spine

import (
	"testing"

	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
)

// a supportedFunction entry without function must be skipped instead of panicking
func TestFeatureRemote_SetOperations_MissingFunction(t *testing.T) {
	localDevice := NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	remoteDevice := NewDeviceRemote(localDevice, "ski", nil)
	entity := NewEntityRemote(remoteDevice, model.EntityTypeTypeEVSE, []model.AddressEntityType{1})
	feature := NewFeatureRemote(1, entity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)

	assert.NotPanics(t, func() {
		feature.SetOperations([]model.FunctionPropertyType{
			{PossibleOperations: &model.PossibleOperationsType{Read: &model.PossibleOperationsReadType{}}},
			{
				Function:           util.Ptr(model.FunctionTypeMeasurementListData),
				PossibleOperations: &model.PossibleOperationsType{Read: &model.PossibleOperationsReadType{}},
			},
		})
	})

	ops := feature.Operations()
	assert.Len(t, ops, 1)
	assert.True(t, ops[model.FunctionTypeMeasurementListData].Read())
}
