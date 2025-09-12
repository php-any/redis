package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTInfoCmdFullNameMethod struct {
	source *v9src.FTInfoCmd
}

func (h *FTInfoCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *FTInfoCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *FTInfoCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTInfoCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *FTInfoCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTInfoCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTInfoCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
