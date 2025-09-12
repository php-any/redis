package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatCmdValMethod struct {
	source *v9src.FloatCmd
}

func (h *FloatCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatCmdValMethod) GetName() string               { return "val" }
func (h *FloatCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatCmdValMethod) GetIsStatic() bool             { return true }
func (h *FloatCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
