package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTInfoCmdStringMethod struct {
	source *v9src.FTInfoCmd
}

func (h *FTInfoCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *FTInfoCmdStringMethod) GetName() string               { return "string" }
func (h *FTInfoCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTInfoCmdStringMethod) GetIsStatic() bool             { return true }
func (h *FTInfoCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTInfoCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTInfoCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
