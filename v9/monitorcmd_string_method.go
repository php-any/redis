package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MonitorCmdStringMethod struct {
	source *v9src.MonitorCmd
}

func (h *MonitorCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *MonitorCmdStringMethod) GetName() string               { return "string" }
func (h *MonitorCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MonitorCmdStringMethod) GetIsStatic() bool             { return true }
func (h *MonitorCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MonitorCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MonitorCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
