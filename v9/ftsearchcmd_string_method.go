package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdStringMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSearchCmdStringMethod) GetName() string               { return "string" }
func (h *FTSearchCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSearchCmdStringMethod) GetIsStatic() bool             { return true }
func (h *FTSearchCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSearchCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSearchCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
