package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolSliceCmdValMethod struct {
	source *v9src.BoolSliceCmd
}

func (h *BoolSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolSliceCmdValMethod) GetName() string               { return "val" }
func (h *BoolSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *BoolSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
