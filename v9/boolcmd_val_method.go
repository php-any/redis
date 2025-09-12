package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolCmdValMethod struct {
	source *v9src.BoolCmd
}

func (h *BoolCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolCmdValMethod) GetName() string               { return "val" }
func (h *BoolCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolCmdValMethod) GetIsStatic() bool             { return true }
func (h *BoolCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
