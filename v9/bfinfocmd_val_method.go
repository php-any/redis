package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BFInfoCmdValMethod struct {
	source *v9src.BFInfoCmd
}

func (h *BFInfoCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *BFInfoCmdValMethod) GetName() string               { return "val" }
func (h *BFInfoCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BFInfoCmdValMethod) GetIsStatic() bool             { return true }
func (h *BFInfoCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BFInfoCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BFInfoCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
