package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZWithKeyCmdValMethod struct {
	source *v9src.ZWithKeyCmd
}

func (h *ZWithKeyCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewClassValue(NewZWithKeyClassFrom(ret0), ctx), nil
}

func (h *ZWithKeyCmdValMethod) GetName() string               { return "val" }
func (h *ZWithKeyCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZWithKeyCmdValMethod) GetIsStatic() bool             { return true }
func (h *ZWithKeyCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZWithKeyCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZWithKeyCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
