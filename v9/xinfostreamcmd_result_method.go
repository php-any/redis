package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamCmdResultMethod struct {
	source *v9src.XInfoStreamCmd
}

func (h *XInfoStreamCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XInfoStreamCmdResultMethod) GetName() string               { return "result" }
func (h *XInfoStreamCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
