package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientConnMethod struct {
	source *v9src.Client
}

func (h *ClientConnMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Conn()
	return data.NewClassValue(NewConnClassFrom(ret0), ctx), nil
}

func (h *ClientConnMethod) GetName() string               { return "conn" }
func (h *ClientConnMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientConnMethod) GetIsStatic() bool             { return true }
func (h *ClientConnMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientConnMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientConnMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
