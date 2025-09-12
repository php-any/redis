package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdFullNameMethod struct {
	source *v9src.Cmd
}

func (h *CmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *CmdFullNameMethod) GetName() string               { return "fullName" }
func (h *CmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *CmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
