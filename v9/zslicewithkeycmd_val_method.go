package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceWithKeyCmdValMethod struct {
	source *v9src.ZSliceWithKeyCmd
}

func (h *ZSliceWithKeyCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Val()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ZSliceWithKeyCmdValMethod) GetName() string               { return "val" }
func (h *ZSliceWithKeyCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceWithKeyCmdValMethod) GetIsStatic() bool             { return true }
func (h *ZSliceWithKeyCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceWithKeyCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceWithKeyCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
