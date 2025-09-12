package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MonitorCmdErrMethod struct {
	source *v9src.MonitorCmd
}

func (h *MonitorCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *MonitorCmdErrMethod) GetName() string               { return "err" }
func (h *MonitorCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MonitorCmdErrMethod) GetIsStatic() bool             { return true }
func (h *MonitorCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MonitorCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MonitorCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
