package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientACLLogMethod struct {
	source *v9src.Client
}

func (h *ClientACLLogMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ACLLog(ctx.GoContext(), param1)
	return data.NewClassValue(NewACLLogCmdClassFrom(ret0), ctx), nil
}

func (h *ClientACLLogMethod) GetName() string            { return "aCLLog" }
func (h *ClientACLLogMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientACLLogMethod) GetIsStatic() bool          { return true }
func (h *ClientACLLogMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientACLLogMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientACLLogMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
