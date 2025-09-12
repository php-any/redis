package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientInfoCmdFullNameMethod struct {
	source *v9src.ClientInfoCmd
}

func (h *ClientInfoCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ClientInfoCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ClientInfoCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientInfoCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ClientInfoCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientInfoCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientInfoCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
