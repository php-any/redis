package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SliceCmdScanMethod struct {
	source *v9src.SliceCmd
}

func (h *SliceCmdScanMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[interface{}](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Scan(param0)
	return data.NewAnyValue(ret0), nil
}

func (h *SliceCmdScanMethod) GetName() string            { return "scan" }
func (h *SliceCmdScanMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SliceCmdScanMethod) GetIsStatic() bool          { return true }
func (h *SliceCmdScanMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SliceCmdScanMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SliceCmdScanMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
