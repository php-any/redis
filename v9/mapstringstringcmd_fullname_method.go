package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringStringCmdFullNameMethod struct {
	source *v9src.MapStringStringCmd
}

func (h *MapStringStringCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringStringCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *MapStringStringCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringStringCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *MapStringStringCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringStringCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringStringCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
