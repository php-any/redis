package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnCloseMethod struct {
	source *v9src.Conn
}

func (h *ConnCloseMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Close()
	return data.NewAnyValue(ret0), nil
}

func (h *ConnCloseMethod) GetName() string               { return "close" }
func (h *ConnCloseMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ConnCloseMethod) GetIsStatic() bool             { return true }
func (h *ConnCloseMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ConnCloseMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ConnCloseMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
