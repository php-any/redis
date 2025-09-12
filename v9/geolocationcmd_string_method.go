package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoLocationCmdStringMethod struct {
	source *v9src.GeoLocationCmd
}

func (h *GeoLocationCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoLocationCmdStringMethod) GetName() string               { return "string" }
func (h *GeoLocationCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoLocationCmdStringMethod) GetIsStatic() bool             { return true }
func (h *GeoLocationCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoLocationCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoLocationCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
