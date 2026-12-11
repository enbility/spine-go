package model

import (
	"testing"

	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func TestSetpointListDataType_Update(t *testing.T) {
	sut := SetpointListDataType{
		SetpointData: []SetpointDataType{
			{
				SetpointId: util.Ptr(SetpointIdType(0)),
				Value:      NewScaledNumberType(1),
			},
			{
				SetpointId: util.Ptr(SetpointIdType(1)),
				Value:      NewScaledNumberType(1),
			},
		},
	}

	newData := SetpointListDataType{
		SetpointData: []SetpointDataType{
			{
				SetpointId: util.Ptr(SetpointIdType(1)),
				Value:      NewScaledNumberType(10),
			},
		},
	}

	// Act
	_, success := sut.UpdateList(false, true, &newData, NewFilterTypePartial(), nil, nil)
	assert.True(t, success)

	data := sut.SetpointData
	// check the non changing items
	assert.Equal(t, 2, len(data))
	item1 := data[0]
	assert.Equal(t, 0, int(*item1.SetpointId))
	assert.Equal(t, 1.0, item1.Value.GetValue())
	// check properties of updated item
	item2 := data[1]
	assert.Equal(t, 1, int(*item2.SetpointId))
	assert.Equal(t, 10.0, item2.Value.GetValue())
}

func TestSetpointDescriptionListDataType_Update(t *testing.T) {
	sut := SetpointDescriptionListDataType{
		SetpointDescriptionData: []SetpointDescriptionDataType{
			{
				SetpointId:    util.Ptr(SetpointIdType(0)),
				MeasurementId: util.Ptr(MeasurementIdType(0)),
				TimeTableId:   util.Ptr(TimeTableIdType(0)),
				Description:   util.Ptr(DescriptionType("old")),
			},
			{
				SetpointId:    util.Ptr(SetpointIdType(1)),
				MeasurementId: util.Ptr(MeasurementIdType(1)),
				TimeTableId:   util.Ptr(TimeTableIdType(1)),
				Description:   util.Ptr(DescriptionType("old")),
			},
		},
	}

	newData := SetpointDescriptionListDataType{
		SetpointDescriptionData: []SetpointDescriptionDataType{
			{
				SetpointId:    util.Ptr(SetpointIdType(1)),
				MeasurementId: util.Ptr(MeasurementIdType(1)),
				TimeTableId:   util.Ptr(TimeTableIdType(1)),
				Description:   util.Ptr(DescriptionType("new")),
			},
		},
	}

	// Act
	_, success := sut.UpdateList(false, true, &newData, NewFilterTypePartial(), nil, nil)
	assert.True(t, success)

	data := sut.SetpointDescriptionData
	// check the non changing items
	assert.Equal(t, 2, len(data))
	item1 := data[0]
	assert.Equal(t, 0, int(*item1.SetpointId))
	assert.Equal(t, "old", string(*item1.Description))
	// check properties of updated item
	item2 := data[1]
	assert.Equal(t, 1, int(*item2.SetpointId))
	assert.Equal(t, "new", string(*item2.Description))
}

func TestSetpointConstraintsListDataType_Update(t *testing.T) {
	sut := SetpointConstraintsListDataType{
		SetpointConstraintsData: []SetpointConstraintsDataType{
			{
				SetpointId:       util.Ptr(SetpointIdType(0)),
				SetpointRangeMin: NewScaledNumberType(10),
				SetpointRangeMax: NewScaledNumberType(30),
			},
			{
				SetpointId:       util.Ptr(SetpointIdType(1)),
				SetpointRangeMin: NewScaledNumberType(10),
				SetpointRangeMax: NewScaledNumberType(30),
			},
		},
	}

	newData := SetpointConstraintsListDataType{
		SetpointConstraintsData: []SetpointConstraintsDataType{
			{
				SetpointId:       util.Ptr(SetpointIdType(1)),
				SetpointRangeMax: NewScaledNumberType(25),
			},
		},
	}

	// Act
	_, success := sut.UpdateList(false, true, &newData, NewFilterTypePartial(), nil, nil)
	assert.True(t, success)

	data := sut.SetpointConstraintsData
	// check the non changing items
	assert.Equal(t, 2, len(data))
	item1 := data[0]
	assert.Equal(t, 0, int(*item1.SetpointId))
	assert.Equal(t, 30.0, item1.SetpointRangeMax.GetValue())
	// check properties of updated item, untouched fields are kept
	item2 := data[1]
	assert.Equal(t, 1, int(*item2.SetpointId))
	assert.Equal(t, 10.0, item2.SetpointRangeMin.GetValue())
	assert.Equal(t, 25.0, item2.SetpointRangeMax.GetValue())
}
