package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceCmdSetValMethod struct {
	source *v9src.ZSliceCmd
}

func (h *ZSliceCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[[]v9src.Z](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *ZSliceCmdSetValMethod) GetName() string            { return "setVal" }
func (h *ZSliceCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ZSliceCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *ZSliceCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ZSliceCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ZSliceCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
