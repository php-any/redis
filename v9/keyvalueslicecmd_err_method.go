package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValueSliceCmdErrMethod struct {
	source *v9src.KeyValueSliceCmd
}

func (h *KeyValueSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValueSliceCmdErrMethod) GetName() string               { return "err" }
func (h *KeyValueSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValueSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *KeyValueSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValueSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValueSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
