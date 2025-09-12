package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoGroupsCmdResultMethod struct {
	source *v9src.XInfoGroupsCmd
}

func (h *XInfoGroupsCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XInfoGroupsCmdResultMethod) GetName() string               { return "result" }
func (h *XInfoGroupsCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoGroupsCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XInfoGroupsCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoGroupsCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoGroupsCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
