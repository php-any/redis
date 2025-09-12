package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZWithKeyCmdFullNameMethod struct {
	source *v9src.ZWithKeyCmd
}

func (h *ZWithKeyCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ZWithKeyCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ZWithKeyCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZWithKeyCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ZWithKeyCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZWithKeyCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZWithKeyCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
