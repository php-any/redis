package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type LCSCmdValMethod struct {
	source *v9src.LCSCmd
}

func (h *LCSCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewClassValue(NewLCSMatchClassFrom(ret0), ctx), nil
}

func (h *LCSCmdValMethod) GetName() string               { return "val" }
func (h *LCSCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *LCSCmdValMethod) GetIsStatic() bool             { return true }
func (h *LCSCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *LCSCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *LCSCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
