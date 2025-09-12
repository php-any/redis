package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoSearchLocationCmdErrMethod struct {
	source *v9src.GeoSearchLocationCmd
}

func (h *GeoSearchLocationCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoSearchLocationCmdErrMethod) GetName() string               { return "err" }
func (h *GeoSearchLocationCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoSearchLocationCmdErrMethod) GetIsStatic() bool             { return true }
func (h *GeoSearchLocationCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoSearchLocationCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoSearchLocationCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
