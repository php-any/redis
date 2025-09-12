package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdNameMethod struct {
	source *v9src.Cmd
}

func (h *CmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *CmdNameMethod) GetName() string               { return "name" }
func (h *CmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdNameMethod) GetIsStatic() bool             { return true }
func (h *CmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
