package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CFInfoCmdResultMethod struct {
	source *v9src.CFInfoCmd
}

func (h *CFInfoCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CFInfoCmdResultMethod) GetName() string               { return "result" }
func (h *CFInfoCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CFInfoCmdResultMethod) GetIsStatic() bool             { return true }
func (h *CFInfoCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CFInfoCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CFInfoCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
