package mappers

import (
	"fmt"
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"
	"strconv"
)

func ToFlagValue(val string, dt models.FlagDataType) (v1.FlagValue, error) {
	var fv v1.FlagValue
	switch dt {
	case models.FlagDataTypeString:
		if err := fv.FromFlagValue0(val); err != nil {
			return fv, err
		}
	case models.FlagDataTypeNumber:
		v, err := strconv.ParseFloat(val, 32)
		if err != nil {
			return fv, err
		}
		if err := fv.FromFlagValue1(float32(v)); err != nil {
			return fv, err
		}
	case models.FlagDataTypeBool:
		v, err := strconv.ParseBool(val)
		if err != nil {
			return fv, err
		}
		if err := fv.FromFlagValue2(v); err != nil {
			return fv, err
		}
	default:
		// Default to string for safety
		if err := fv.FromFlagValue0(val); err != nil {
			return fv, err
		}
	}
	return fv, nil
}

func ToV1Flag(f *models.Flag) *v1.FeatureFlag {
	fv, _ := ToFlagValue(f.DefaultValue, f.Datatype)

	return &v1.FeatureFlag{
		Key:          f.ID,
		ValueType:    ToV1ValueType(f.Datatype),
		DefaultValue: fv,
	}
}

func ToV1ValueType(dt models.FlagDataType) v1.ValueType {
	switch dt {
	case models.FlagDataTypeString:
		return v1.String
	case models.FlagDataTypeNumber:
		return v1.Number
	case models.FlagDataTypeBool:
		return v1.Boolean
	default:
		return v1.String
	}
}

func FromV1ValueType(vt v1.ValueType) models.FlagDataType {
	switch vt {
	case v1.String:
		return models.FlagDataTypeString
	case v1.Number:
		return models.FlagDataTypeNumber
	case v1.Boolean:
		return models.FlagDataTypeBool
	default:
		return models.FlagDataTypeString
	}
}

func ExtractFlagValueToString(fv v1.FlagValue, vt v1.ValueType) (string, error) {
	switch vt {
	case v1.String:
		val, err := fv.AsFlagValue0()
		return val, err
	case v1.Number:
		val, err := fv.AsFlagValue1()
		return fmt.Sprintf("%g", val), err
	case v1.Boolean:
		val, err := fv.AsFlagValue2()
		return strconv.FormatBool(val), err
	default:
		return "", fmt.Errorf("unknown value type")
	}
}
