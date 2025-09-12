package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdTextMethod struct {
	source *v9src.Cmd
}

func (h *CmdTextMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Text()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdTextMethod) GetName() string               { return "text" }
func (h *CmdTextMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdTextMethod) GetIsStatic() bool             { return true }
func (h *CmdTextMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdTextMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdTextMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
