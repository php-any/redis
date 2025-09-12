package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MonitorCmdStartMethod struct {
	source *v9src.MonitorCmd
}

func (h *MonitorCmdStartMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	h.source.Start()
	return nil, nil
}

func (h *MonitorCmdStartMethod) GetName() string               { return "start" }
func (h *MonitorCmdStartMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MonitorCmdStartMethod) GetIsStatic() bool             { return true }
func (h *MonitorCmdStartMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MonitorCmdStartMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MonitorCmdStartMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
