package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BFInfoCmdFullNameMethod struct {
	source *v9src.BFInfoCmd
}

func (h *BFInfoCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *BFInfoCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *BFInfoCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BFInfoCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *BFInfoCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BFInfoCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BFInfoCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
