package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdValMethod struct {
	source *v9src.Cmd
}

func (h *CmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *CmdValMethod) GetName() string               { return "val" }
func (h *CmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdValMethod) GetIsStatic() bool             { return true }
func (h *CmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
