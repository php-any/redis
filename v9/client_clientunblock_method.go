package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClientUnblockMethod struct {
	source *v9src.Client
}

func (h *ClientClientUnblockMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ClientUnblock(ctx.GoContext(), param1)
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClientUnblockMethod) GetName() string            { return "clientUnblock" }
func (h *ClientClientUnblockMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClientUnblockMethod) GetIsStatic() bool          { return true }
func (h *ClientClientUnblockMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientClientUnblockMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientClientUnblockMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
