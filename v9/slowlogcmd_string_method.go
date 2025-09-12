package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SlowLogCmdStringMethod struct {
	source *v9src.SlowLogCmd
}

func (h *SlowLogCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *SlowLogCmdStringMethod) GetName() string               { return "string" }
func (h *SlowLogCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SlowLogCmdStringMethod) GetIsStatic() bool             { return true }
func (h *SlowLogCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SlowLogCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SlowLogCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
