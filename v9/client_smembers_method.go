package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientSMembersMethod struct {
	source *v9src.Client
}

func (h *ClientSMembersMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.SMembers(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientSMembersMethod) GetName() string            { return "sMembers" }
func (h *ClientSMembersMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientSMembersMethod) GetIsStatic() bool          { return true }
func (h *ClientSMembersMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientSMembersMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientSMembersMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
