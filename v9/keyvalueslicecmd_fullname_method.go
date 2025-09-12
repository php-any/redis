package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValueSliceCmdFullNameMethod struct {
	source *v9src.KeyValueSliceCmd
}

func (h *KeyValueSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValueSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *KeyValueSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValueSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *KeyValueSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValueSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValueSliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
