package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatCmdNameMethod struct {
	source *v9src.FloatCmd
}

func (h *FloatCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatCmdNameMethod) GetName() string               { return "name" }
func (h *FloatCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatCmdNameMethod) GetIsStatic() bool             { return true }
func (h *FloatCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
