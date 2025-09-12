package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValuesCmdErrMethod struct {
	source *v9src.KeyValuesCmd
}

func (h *KeyValuesCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValuesCmdErrMethod) GetName() string               { return "err" }
func (h *KeyValuesCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValuesCmdErrMethod) GetIsStatic() bool             { return true }
func (h *KeyValuesCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValuesCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValuesCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
