package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoPosCmdFullNameMethod struct {
	source *v9src.GeoPosCmd
}

func (h *GeoPosCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoPosCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *GeoPosCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoPosCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *GeoPosCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoPosCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoPosCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
