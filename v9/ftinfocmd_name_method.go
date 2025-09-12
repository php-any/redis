package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTInfoCmdNameMethod struct {
	source *v9src.FTInfoCmd
}

func (h *FTInfoCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *FTInfoCmdNameMethod) GetName() string               { return "name" }
func (h *FTInfoCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTInfoCmdNameMethod) GetIsStatic() bool             { return true }
func (h *FTInfoCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTInfoCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTInfoCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
