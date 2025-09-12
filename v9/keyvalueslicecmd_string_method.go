package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValueSliceCmdStringMethod struct {
	source *v9src.KeyValueSliceCmd
}

func (h *KeyValueSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValueSliceCmdStringMethod) GetName() string               { return "string" }
func (h *KeyValueSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValueSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *KeyValueSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValueSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValueSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
