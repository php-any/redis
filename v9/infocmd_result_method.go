package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type InfoCmdResultMethod struct {
	source *v9src.InfoCmd
}

func (h *InfoCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *InfoCmdResultMethod) GetName() string               { return "result" }
func (h *InfoCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *InfoCmdResultMethod) GetIsStatic() bool             { return true }
func (h *InfoCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *InfoCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *InfoCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
