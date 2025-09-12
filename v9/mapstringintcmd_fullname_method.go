package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringIntCmdFullNameMethod struct {
	source *v9src.MapStringIntCmd
}

func (h *MapStringIntCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringIntCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *MapStringIntCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringIntCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *MapStringIntCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringIntCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringIntCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
