package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MonitorCmdStopMethod struct {
	source *v9src.MonitorCmd
}

func (h *MonitorCmdStopMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	h.source.Stop()
	return nil, nil
}

func (h *MonitorCmdStopMethod) GetName() string               { return "stop" }
func (h *MonitorCmdStopMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MonitorCmdStopMethod) GetIsStatic() bool             { return true }
func (h *MonitorCmdStopMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MonitorCmdStopMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MonitorCmdStopMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
