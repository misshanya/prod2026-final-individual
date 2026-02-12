package models

type FlagDataType string

const (
	FlagDataTypeString FlagDataType = "string"
	FlagDataTypeNumber FlagDataType = "number"
	FlagDataTypeBool   FlagDataType = "bool"
)

type Flag struct {
	ID           string
	DefaultValue string
	Datatype     FlagDataType
}
