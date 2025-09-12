package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type StringSliceCmdScanSliceMethod struct {
	source *v9src.StringSliceCmd
}

func (h *StringSliceCmdScanSliceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[interface{}](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ScanSlice(param0)
	return data.NewAnyValue(ret0), nil
}

func (h *StringSliceCmdScanSliceMethod) GetName() string            { return "scanSlice" }
func (h *StringSliceCmdScanSliceMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *StringSliceCmdScanSliceMethod) GetIsStatic() bool          { return true }
func (h *StringSliceCmdScanSliceMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *StringSliceCmdScanSliceMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *StringSliceCmdScanSliceMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
