package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type XStreamSliceCmdSetValMethod struct {
	source *v9src.XStreamSliceCmd
}

func (h *XStreamSliceCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[[]v9src.XStream](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *XStreamSliceCmdSetValMethod) GetName() string            { return "setVal" }
func (h *XStreamSliceCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *XStreamSliceCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *XStreamSliceCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *XStreamSliceCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *XStreamSliceCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
