package domain

import "errors"

// Is 检查错误链中是否包含目标错误。
// 这里为了方便外部调用，直接使用标准库 errors.Is，但保留文件用于可能的扩展。
var Is = errors.Is
