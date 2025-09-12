package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdStringMethod struct {
	source *v9src.Cmd
}

func (h *CmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *CmdStringMethod) GetName() string               { return "string" }
func (h *CmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdStringMethod) GetIsStatic() bool             { return true }
func (h *CmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
