package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MonitorCmdArgsMethod struct {
	source *v9src.MonitorCmd
}

func (h *MonitorCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *MonitorCmdArgsMethod) GetName() string               { return "args" }
func (h *MonitorCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MonitorCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *MonitorCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MonitorCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MonitorCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
