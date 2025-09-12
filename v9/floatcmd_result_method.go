package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatCmdResultMethod struct {
	source *v9src.FloatCmd
}

func (h *FloatCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FloatCmdResultMethod) GetName() string               { return "result" }
func (h *FloatCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatCmdResultMethod) GetIsStatic() bool             { return true }
func (h *FloatCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
