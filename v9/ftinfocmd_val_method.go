package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTInfoCmdValMethod struct {
	source *v9src.FTInfoCmd
}

func (h *FTInfoCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *FTInfoCmdValMethod) GetName() string               { return "val" }
func (h *FTInfoCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTInfoCmdValMethod) GetIsStatic() bool             { return true }
func (h *FTInfoCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTInfoCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTInfoCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
