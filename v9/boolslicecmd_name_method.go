package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolSliceCmdNameMethod struct {
	source *v9src.BoolSliceCmd
}

func (h *BoolSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolSliceCmdNameMethod) GetName() string               { return "name" }
func (h *BoolSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *BoolSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
