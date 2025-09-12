package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolCmdFullNameMethod struct {
	source *v9src.BoolCmd
}

func (h *BoolCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *BoolCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *BoolCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
