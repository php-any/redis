package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnACLCatArgsMethod struct {
	source *v9src.Conn
}

func (h *ConnACLCatArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.ACLCatArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ACLCatArgs(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnACLCatArgsMethod) GetName() string            { return "aCLCatArgs" }
func (h *ConnACLCatArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnACLCatArgsMethod) GetIsStatic() bool          { return true }
func (h *ConnACLCatArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnACLCatArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnACLCatArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
