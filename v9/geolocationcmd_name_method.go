package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoLocationCmdNameMethod struct {
	source *v9src.GeoLocationCmd
}

func (h *GeoLocationCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoLocationCmdNameMethod) GetName() string               { return "name" }
func (h *GeoLocationCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoLocationCmdNameMethod) GetIsStatic() bool             { return true }
func (h *GeoLocationCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoLocationCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoLocationCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
