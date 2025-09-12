package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdNameMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSearchCmdNameMethod) GetName() string               { return "name" }
func (h *FTSearchCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSearchCmdNameMethod) GetIsStatic() bool             { return true }
func (h *FTSearchCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSearchCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSearchCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
