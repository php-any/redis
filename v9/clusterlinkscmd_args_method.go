package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterLinksCmdArgsMethod struct {
	source *v9src.ClusterLinksCmd
}

func (h *ClusterLinksCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterLinksCmdArgsMethod) GetName() string               { return "args" }
func (h *ClusterLinksCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterLinksCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *ClusterLinksCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterLinksCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterLinksCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
