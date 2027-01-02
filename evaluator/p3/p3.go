package p3

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p2"
)

var _consts = [16]uintptr{1136472, 1136464, 1136456, 1102672, 1102680, 1136440, 1082688, 1082696, 1089117, 1089119, 1136660, 1136340, 1136484, 1136576, 1136584, 1136592}

func InitElemSeg_3_0(m *base.Module) {
	m.T0[31] = Fn169
}
