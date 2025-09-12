package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSpellCheckCmdStringMethod struct {
	source *v9src.FTSpellCheckCmd
}

func (h *FTSpellCheckCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSpellCheckCmdStringMethod) GetName() string               { return "string" }
func (h *FTSpellCheckCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSpellCheckCmdStringMethod) GetIsStatic() bool             { return true }
func (h *FTSpellCheckCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSpellCheckCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSpellCheckCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
