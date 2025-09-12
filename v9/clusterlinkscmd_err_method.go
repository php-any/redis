package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterLinksCmdErrMethod struct {
	source *v9src.ClusterLinksCmd
}

func (h *ClusterLinksCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterLinksCmdErrMethod) GetName() string               { return "err" }
func (h *ClusterLinksCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterLinksCmdErrMethod) GetIsStatic() bool             { return true }
func (h *ClusterLinksCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterLinksCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterLinksCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
