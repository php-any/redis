package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdFullNameMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSearchCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *FTSearchCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSearchCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *FTSearchCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSearchCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSearchCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
