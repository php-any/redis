package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnStringMethod struct {
	source *v9src.Conn
}

func (h *ConnStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ConnStringMethod) GetName() string               { return "string" }
func (h *ConnStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ConnStringMethod) GetIsStatic() bool             { return true }
func (h *ConnStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ConnStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ConnStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
