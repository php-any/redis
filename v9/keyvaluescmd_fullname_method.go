package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValuesCmdFullNameMethod struct {
	source *v9src.KeyValuesCmd
}

func (h *KeyValuesCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValuesCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *KeyValuesCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValuesCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *KeyValuesCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValuesCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValuesCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
