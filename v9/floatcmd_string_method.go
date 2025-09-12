package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatCmdStringMethod struct {
	source *v9src.FloatCmd
}

func (h *FloatCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatCmdStringMethod) GetName() string               { return "string" }
func (h *FloatCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatCmdStringMethod) GetIsStatic() bool             { return true }
func (h *FloatCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
