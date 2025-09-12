package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoPosCmdStringMethod struct {
	source *v9src.GeoPosCmd
}

func (h *GeoPosCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoPosCmdStringMethod) GetName() string               { return "string" }
func (h *GeoPosCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoPosCmdStringMethod) GetIsStatic() bool             { return true }
func (h *GeoPosCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoPosCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoPosCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
