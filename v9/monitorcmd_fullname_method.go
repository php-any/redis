package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MonitorCmdFullNameMethod struct {
	source *v9src.MonitorCmd
}

func (h *MonitorCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *MonitorCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *MonitorCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MonitorCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *MonitorCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MonitorCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MonitorCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
