package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientInfoCmdStringMethod struct {
	source *v9src.ClientInfoCmd
}

func (h *ClientInfoCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ClientInfoCmdStringMethod) GetName() string               { return "string" }
func (h *ClientInfoCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientInfoCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ClientInfoCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientInfoCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientInfoCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
