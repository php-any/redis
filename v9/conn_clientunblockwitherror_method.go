package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClientUnblockWithErrorMethod struct {
	source *v9src.Conn
}

func (h *ConnClientUnblockWithErrorMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ClientUnblockWithError(ctx.GoContext(), param1)
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClientUnblockWithErrorMethod) GetName() string            { return "clientUnblockWithError" }
func (h *ConnClientUnblockWithErrorMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClientUnblockWithErrorMethod) GetIsStatic() bool          { return true }
func (h *ConnClientUnblockWithErrorMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnClientUnblockWithErrorMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnClientUnblockWithErrorMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
