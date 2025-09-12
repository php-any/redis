package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdValMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSearchCmdValMethod) GetName() string               { return "val" }
func (h *FTSearchCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSearchCmdValMethod) GetIsStatic() bool             { return true }
func (h *FTSearchCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSearchCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSearchCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
