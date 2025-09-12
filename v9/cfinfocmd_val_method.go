package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CFInfoCmdValMethod struct {
	source *v9src.CFInfoCmd
}

func (h *CFInfoCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *CFInfoCmdValMethod) GetName() string               { return "val" }
func (h *CFInfoCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CFInfoCmdValMethod) GetIsStatic() bool             { return true }
func (h *CFInfoCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CFInfoCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CFInfoCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
