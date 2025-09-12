package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnSMembersMethod struct {
	source *v9src.Conn
}

func (h *ConnSMembersMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.SMembers(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnSMembersMethod) GetName() string            { return "sMembers" }
func (h *ConnSMembersMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnSMembersMethod) GetIsStatic() bool          { return true }
func (h *ConnSMembersMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnSMembersMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnSMembersMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
