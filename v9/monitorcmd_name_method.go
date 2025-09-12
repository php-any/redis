package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MonitorCmdNameMethod struct {
	source *v9src.MonitorCmd
}

func (h *MonitorCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *MonitorCmdNameMethod) GetName() string               { return "name" }
func (h *MonitorCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MonitorCmdNameMethod) GetIsStatic() bool             { return true }
func (h *MonitorCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MonitorCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MonitorCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
