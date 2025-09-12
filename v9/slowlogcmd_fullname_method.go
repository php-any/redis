package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SlowLogCmdFullNameMethod struct {
	source *v9src.SlowLogCmd
}

func (h *SlowLogCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *SlowLogCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *SlowLogCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SlowLogCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *SlowLogCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SlowLogCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SlowLogCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
