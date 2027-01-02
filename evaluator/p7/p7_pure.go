package p7

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p6"
	"unsafe"
)

func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eY, b, c, ba, ch, V, eZ, bb, ci, e0, cj, v, ck, e1, W, e2 int32
	var e3, cl, e4, bc, aj, ak, bd, e5, e6, al, e7, w, be, cm, e8, cn int32
	var bf, e9, fa, fb, fc, fd, x, X, fe, bg, Y, ff, bh, bi, bj, Q int32
	var fg, co, am, cp, cq, cr, fh, fi, bk, cs, bl, ct, Z, fj, cu, y int32
	var cv, fk, aa, fl, fm, cw, fn, bm, an, ao, bn, cx, ap, f, fo, cy int32
	var aq, fp, z, bo, cz, fq, cA, bp, fr, fs, ft, fu, fv, ar, A, ab int32
	var fw, bq, ac, fx, br, cB, g, fy, bs, fz, bt, as, bu, cC, bv, cD int32
	var cE, cF, bw, cG, cH, bx, by, cI, ad, bz, at, fA, au, fB, B, cJ int32
	var fC, cK, cL, bA, fD, fE, fF, fG, fH, fI, R, av, aw, cM, fJ, ax int32
	var fK, C, cN, fL, cO, cP, bB, fM, fN, fO, fP, fQ, cQ, bC, fR, ay int32
	var fS, cR, cS, fT, fU, h, bD, bE, cT, bF, bG, S, fV, cU, az, bH int32
	var cV, cW, cX, fW, fX, bI, cY, cZ, bJ, i, aA, c0, c1, c2, aB, c3 int32
	var c4, c5, aC, fY, fZ, f0, c6, c7, f1, f2, f3, j, k, ae, c8, bK int32
	var c9, da, db, bL, dc, dd, aD, de, df, dg, dh, af, di, f4, bM, aE int32
	var bN, f5, dj, dk, ag, d, dl, dm, dn, f6, l, f7, aF, aG, f8, aH int32
	var bO, do, dp, f9, ga, aI, gb, D, dq, gc, dr, ds, bP, gd, ge, gf int32
	var gg, gh, dt, du, dv, dw, dx, gi, gj, gk, n, gl, aJ, gm, gn, gp int32
	var bQ, aK, dy, dz, gq, gr, aL, gs, E, dA, gt, dB, dC, bR, gu, gv int32
	var gw, gx, gy, dD, dE, bS, dF, gz, dG, gA, aM, aN, dH, gB, gC, aO int32
	var gD, F, dI, gE, dJ, dK, bT, gF, gG, gH, gI, gJ, dL, gK, gL, gM int32
	var dM, gN, o, dN, bU, aP, p, dO, dP, dQ, aQ, dR, dS, dT, aR, gO int32
	var gP, gQ, dU, dV, gR, gS, gT, q, r, dW, ah, bV, dX, dY, dZ, bW int32
	var d0, d1, aS, d2, aT, d3, d4, d5, ai, d6, gU, bX, aU, bY, gV, d7 int32
	var d8, e, s, d9, ea, eb, gW, t, gX, aV, aW, ec, ed, gY, T, gZ int32
	var aX, g0, G, ee, g1, ef, eg, bZ, g2, g3, g4, g5, g6, b0, g7, g8 int32
	var aY, g9, H, eh, ha, ei, ej, b1, hb, hc, hd, he, hf, b2, hg, hh int32
	var hi, aZ, hj, I, ek, hk, el, em, b3, hl, hm, hn, ho, hp, b4, hq int32
	var hr, hs, a0, ht, J, en, hu, eo, ep, b5, hv, hw, hx, hy, hz, eq int32
	var er, es, hA, hB, a1, hC, a2, et, eu, hD, U, hE, a3, hF, K, ev int32
	var hG, ew, ex, b6, hH, hI, hJ, hK, hL, b7, hM, hN, a4, hO, L, ey int32
	var hP, ez, eA, b8, hQ, hR, hS, hT, hU, b9, hV, hW, hX, a5, hY, N int32
	var eB, hZ, eC, eD, ca, h0, h1, h2, h3, h4, cb, h5, h6, h7, a6, h8 int32
	var O, eE, h9, eF, eG, cc, ia, ib, ic, id, ie, cd, eH, ig, eI, ih int32
	var a7, a8, eJ, eK, ii, ij, a9, ik, P, eL, il, eM, eN, ce, im, in int32
	var io, ip, iq, eO, ir, is, it, eP, iu, u int32
	var cf, iv, cg float64
	var iw, ix, iy, eQ, iz, eR, eS, eT, eU, iA, eV, iB, iC, iD, iE, iF int64
	var iG, eW, iH, iI, iJ, iK, iL, eX int64
	_, _ = e5, fo
	eY = m.G0
	b = eY - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto S
	}
	if base.I32_popcnt(l2) == 1 {
		goto T
	}
	if l2 != 10 {
		goto U
	}
	ba = 1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = c << 2
	eZ = *(*int32)(unsafe.Add(a, uint32(ch+V+-4)))
	cf = base.F64_ceil(base.F64_div(base.F64_convert_i64_u(base.I64_extend_i32_u(c)<<5-base.I64_extend_i32_u(base.I32_clz(eZ))), float64(3.321928094887362)))
	if base.F64_le(cf, float64(-1)) == 0 {
		goto V
	}
	aj = 0
	ak = ba
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bd = Fn1865(m, V)
	a = m.M
	if bd == 0 {
		goto W
	}
	if V == 0 {
		goto X
	}
	base.MemoryCopy(m, bd, ch, V)
X:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if uint32(c) <= 63 {
		a1 = c
		goto g
	}
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e6
	iw = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iw
	al = b + 56
	e7 = m.G0
	w = e7 - 16
	m.G0 = w
	be = 4
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	e8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cn = cm << 1
	if uint32(be) < uint32(cn) {
		goto Y
	}
	bf = be
Z:
	Fn202(m, w+be, cm, e8, bf)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if e9 != 1 {
		goto aa
	}
	fa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn27(m, fa, fb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
g:
	if uint32(a1) < 2 {
		eH = a1
		goto k
	}
ab:
	Fn221(m, b+56, b+24, 10000)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hC
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iJ
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	et = 10
	eu = base.I32_div_u_s(a2, et)
	hD = a2 - eu*et
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U != hE {
		goto l
	}
	a3 = b + 12
	hF = m.G0
	K = hF - 16
	m.G0 = K
	ev = *(*int32)(unsafe.Add(a, uint32(a3)))
	hG = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ew = ev << 1
	ex = 8
	if uint32(ex) < uint32(ew) {
		goto ac
	}
	b6 = ex
ad:
	Fn28(m, K+4, ev, hG, b6)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if hH != 1 {
		goto ae
	}
	hI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn27(m, hI, hJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aP = x
	p = dN
af:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP != p {
		goto ag
	}
	if p == 0 {
		aR = p
		goto b
	}
	dQ = -4
	aQ = p << 2
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(dP+dQ+aQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dO+dQ+aQ)))
	if dR != dS {
		goto ai
	}
	dT = aQ + -4
	if dT == 0 {
		aR = p
		goto b
	}
	aQ = dT
	goto ah
h:
	if uint32(aJ) < 2 {
		dF = aJ
		goto n
	}
aj:
	Fn221(m, b+56, b+24, f)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gm
	iE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iE
	if ap == 0 {
		goto o
	}
	if l2 == 0 {
		goto ak
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bQ = gn
	aK = gp
	dy = ap
al:
	dz = base.I32_div_u_s(bQ, l2)
	gq = bQ - dz*l2
	gr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aK != gr {
		goto p
	}
	aL = b + 12
	gs = m.G0
	E = gs - 16
	m.G0 = E
	dA = *(*int32)(unsafe.Add(a, uint32(aL)))
	gt = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dB = dA << 1
	dC = 8
	if uint32(dC) < uint32(dB) {
		goto am
	}
	bR = dC
an:
	Fn28(m, E+4, dA, gt, bR)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if gu != 1 {
		goto ao
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn27(m, gv, gw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	gk = m.G0
	n = gk - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1077532
	gl = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(gl)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1077656
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn92(m, 1070960, 51, 1081900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(az) <= uint32(cV) {
		cZ = cV
		bJ = 1
		goto ar
	}
	cW = 1
as:
	cX = b + 40
	Fn215(m, b+56, cX, cX)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fW != 0 {
		fX = *(*int32)(unsafe.Add(a, uint32(b)+44))
		Fn1868(m, fX)
		a = m.M
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	iB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iB
	cY = cW << 1
	if uint32(bI) < uint32(az) {
		cW = cY
		goto as
	}
	cZ = bI
	bJ = cY
ar:
	i = cZ
	aA = bH
at:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aA != i {
		goto au
	}
	if i == 0 {
		aC = i
		goto c
	}
	c2 = -4
	aB = i << 2
av:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1+c2+aB)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c0+c2+aB)))
	if c3 != c4 {
		goto aw
	}
	c5 = aB + -4
	if c5 == 0 {
		aC = i
		goto c
	}
	aB = c5
	goto av
q:
	if uint32(bG) < uint32(bF) {
		goto ax
	}
	az = bF
	bH = A
	goto i
ay:
	cT = 1
	Fn1632(m, cT, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if bE == 0 {
		goto az
	}
	Fn34(m, bE, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn34(m, 4, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if bD == 0 {
		goto aA
	}
	Fn34(m, bD, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn34(m, 4, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	fU = m.G0
	h = fU - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 257
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	eV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eV | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eV | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1077280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn92(m, 1070960, 51, 1081900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cB = base.I32_clz(l2)
	if cB == 31 {
		goto aE
	}
	g = cB ^ 31
	fy = base.I32_rem_u_s(int32(32), g)
	if fy != 0 {
		goto aF
	}
	Fn229(m, l0, l1, g)
	a = m.M
	goto a
U:
	bl = 1
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = c << 2
	fj = *(*int32)(unsafe.Add(a, uint32(ct+Z+-4)))
	iv = Fn1845(m, base.F64_convert_i32_u(l2))
	a = m.M
	cg = base.F64_ceil(base.F64_div(base.F64_convert_i64_u(base.I64_extend_i32_u(c)<<5-base.I64_extend_i32_u(base.I32_clz(fj))), iv))
	if base.F64_gt(cg, float64(-1)) != 0 {
		goto aG
	}
	an = 0
	ao = bl
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bn = Fn1865(m, Z)
	a = m.M
	if bn == 0 {
		goto aB
	}
	if Z == 0 {
		goto aH
	}
	base.MemoryCopy(m, bn, ct, Z)
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if 256 < uint32(l2) {
		goto aC
	}
	cx = l2 << 3
	ap = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[2])))
	f = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3])))
	if uint32(c) <= 63 {
		aJ = c
		goto h
	}
	fo = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	eQ = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eQ
	if f != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eQ
	A = c
aJ:
	ab = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(A)))
	if ab == 0 {
		goto aD
	}
	fw = base.I32_div_u_s(A, ab)
	bq = int32(uint32(fw+ab) >> 1)
	if uint32(ab) < uint32(bq) {
		goto aK
	}
	bF = ab
	bG = bq
	goto q
V:
	if base.F64_ge(cf, float64(4.294967296e+09)) == 0 {
		goto aL
	}
	aj = 0
	ak = ba
	goto f
S:
	bb = Fn1865(m, 1)
	a = m.M
	if bb == 0 {
		goto ay
	}
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(e0)
	goto a
aL:
	cj = 0
	v = base.I32_trunc_f64_u(cf)
	if v < cj {
		bE = cj
		goto r
	}
	if v == 0 {
		aj = 0
		ak = ba
		goto f
	}
	ck = 1
	e1 = m.G0
	W = e1 - 16
	m.G0 = W
	if uint32(ck) <= uint32(v) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	e2 = Fn1872(m, W+12, 4, v)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if e2 != 0 {
		goto aN
	}
	cl = e3
aO:
	bc = cl
aP:
	m.G0 = W + 16
	if bc == 0 {
		bE = ck
		goto r
	}
	aj = v
	ak = bc
	goto f
aM:
	e4 = Fn1864(m, v)
	a = m.M
	bc = e4
	goto aP
aN:
	cl = 0
	goto aO
aQ:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 10000
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	ix = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ix
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(x) < 4 {
		goto aR
	}
	X = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(x)))
	if X == 0 {
		goto aS
	}
	fe = base.I32_div_u_s(x, X)
	bg = int32(uint32(fe+X) >> 1)
	if uint32(X) < uint32(bg) {
		goto aT
	}
	bi = X
	bj = bg
aU:
	if uint32(bi) <= uint32(bj) {
		am = bi
		goto t
	}
	Q = bj
aV:
	if Q == 0 {
		goto aW
	}
	fg = base.I32_div_u_s(x, Q)
	co = int32(uint32(fg+Q) >> 1)
	if uint32(co) < uint32(Q) {
		Q = co
		goto aV
	}
	am = Q
t:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(am) <= uint32(cp) {
		dN = cp
		bU = 1
		goto m
	}
	cq = 1
aX:
	cr = b + 40
	Fn215(m, b+56, cr, cr)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fh != 0 {
		fi = *(*int32)(unsafe.Add(a, uint32(b)+44))
		Fn1868(m, fi)
		a = m.M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	iy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iy
	cs = cq << 1
	if uint32(am) <= uint32(bk) {
		dN = bk
		bU = cs
		goto m
	}
	cq = cs
	goto aX
Y:
	bf = cn
	goto Z
aa:
	fc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = bf
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = fc
	m.G0 = w + 16
	goto aQ
aW:
	Fn135(m, 1081900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Y = bg
aY:
	ff = base.I32_div_u_s(x, Y)
	bh = int32(uint32(ff+Y) >> 1)
	if uint32(Y) < uint32(bh) {
		Y = bh
		goto aY
	}
	bi = Y
	bj = bh
	goto aU
aS:
	Fn135(m, 1081900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	am = base.B2i32(x != 0)
	goto t
aG:
	if base.F64_lt(cg, float64(4.294967296e+09)) == 0 {
		an = 0
		ao = bl
		goto j
	}
	cu = 0
	y = base.I32_trunc_f64_u(cg)
	if y < cu {
		bD = cu
		goto s
	}
	if y == 0 {
		an = 0
		ao = bl
		goto j
	}
	cv = 1
	fk = m.G0
	aa = fk - 16
	m.G0 = aa
	if uint32(cv) <= uint32(y) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 0
	fl = Fn1872(m, aa+12, 4, y)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if fl != 0 {
		goto a0
	}
	cw = fm
a1:
	bm = cw
a2:
	m.G0 = aa + 16
	if bm == 0 {
		bD = cv
		goto s
	}
	an = y
	ao = bm
	goto j
aZ:
	fn = Fn1864(m, y)
	a = m.M
	bm = fn
	goto a2
a0:
	cw = 0
	goto a1
a3:
	az = base.B2i32(ar != 0)
	bH = ar
	goto i
aI:
	aq = b + 56
	fp = m.G0
	z = fp - 16
	m.G0 = z
	bo = 4
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	fq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cA = cz << 1
	if uint32(bo) < uint32(cA) {
		goto a4
	}
	bp = bo
a5:
	Fn202(m, z+bo, cz, fq, bp)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if fr != 1 {
		goto a6
	}
	fs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn27(m, fs, ft)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(fv))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	iz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iz
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(ar) < 4 {
		goto a3
	}
	A = ar
	goto aJ
a4:
	bp = cA
	goto a5
a6:
	fu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bp
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fu
	m.G0 = z + 16
	goto a7
aK:
	ac = bq
a8:
	fx = base.I32_div_u_s(A, ac)
	br = int32(uint32(fx+ac) >> 1)
	if uint32(ac) < uint32(br) {
		ac = br
		goto a8
	}
	bF = ac
	bG = br
	goto q
aE:
	Fn92(m, 1070985, 115, 1077264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(bs+c<<2+-4)))
	eR = base.I64_extend_i32_u(c)<<5 - base.I64_extend_i32_u(base.I32_clz(fz))
	eS = base.I64_extend_i32_u(g)
	eT = base.I64_div_u_s(eR, eS)
	eU = eT + base.I64_extend_i32_u(base.B2i32(eR-eT*eS != 0))
	bt = base.I32_wrap_i64(eU)
	if uint64(eU) < 4294967296 {
		goto a9
	}
	as = -1
ba:
	if as < 0 {
		bv = 0
		goto bb
	}
	bu = 0
	if as == bu {
		cD = bu
		cE = 1
		goto u
	}
	cC = Fn1865(m, as)
	a = m.M
	if cC != 0 {
		goto bc
	}
	bv = 1
bb:
	if bv == 0 {
		goto bd
	}
	Fn34(m, bv, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cF = -1
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	cG = bu
	cH = bw
	bx = bw
	by = bs
be:
	cI = *(*int32)(unsafe.Add(a, uint32(by)))
	ad = cG
	bz = int32(int64(cI<<(uint(bx&255)%32)) | int64(cH))
	at = bx + 32
bf:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad != fA {
		goto v
	}
	au = b + 56
	fB = m.G0
	B = fB - 16
	m.G0 = B
	cJ = *(*int32)(unsafe.Add(a, uint32(au)))
	fC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cK = cJ << 1
	cL = 8
	if uint32(cL) < uint32(cK) {
		goto bg
	}
	bA = cL
bh:
	Fn28(m, B+4, cJ, fC, bA)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if fD != 1 {
		goto bi
	}
	fE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn27(m, fE, fF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	cD = bt
	cE = cC
	goto u
a9:
	as = bt
	goto ba
bd:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if aw&255 == 0 {
		bC = R
		goto w
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fJ != R {
		goto x
	}
	ax = b + 56
	fK = m.G0
	C = fK - 16
	m.G0 = C
	cN = *(*int32)(unsafe.Add(a, uint32(ax)))
	fL = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cO = cN << 1
	cP = 8
	if uint32(cP) < uint32(cO) {
		goto bk
	}
	bB = cP
bl:
	Fn28(m, C+4, cN, fL, bB)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fM != 1 {
		goto bm
	}
	fN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn27(m, fN, fO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	cM = by + 4
	if cM != bs+c<<2 {
		cG = R
		cH = av
		bx = aw
		by = cM
		goto be
	}
	goto bj
v:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fI = bz & int32(int64(cF<<(uint(g)%32))^int64(cF))
	*(*uint8)(unsafe.Add(a, uint32(fH+ad))) = uint8(fI)
	R = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	if 32 < uint32(at&255) {
		goto bo
	}
	av = int32(uint32(bz) >> (uint(g) % 32))
bp:
	aw = at - g
	if uint32(g) <= uint32(aw&255) {
		ad = R
		bz = av
		at = aw
		goto bf
	}
	goto bn
bg:
	bA = cK
	goto bh
bi:
	fG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = bA
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = fG
	m.G0 = B + 16
	goto v
bo:
	av = int32(uint32(cI) >> (uint(g-at) % 32))
	goto bp
w:
	if bC == 0 {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = bC + -1
bq:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+ay))))
	if fS != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	cR = -1
	cS = ay + cR
	if cS != cR {
		ay = cS
		goto bq
	}
y:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fT
	iA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iA
	goto a
x:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*uint8)(unsafe.Add(a, uint32(fQ+R))) = uint8(av)
	cQ = ad + 2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cQ
	bC = cQ
	goto w
bk:
	bB = cO
	goto bl
bm:
	fP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = fP
	m.G0 = C + 16
	goto x
aA:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	S = bG
br:
	if S == 0 {
		goto aq
	}
	fV = base.I32_div_u_s(A, S)
	cU = int32(uint32(fV+S) >> 1)
	if uint32(cU) < uint32(S) {
		S = cU
		goto br
	}
	az = S
	bH = A
	goto i
z:
	Fn230(m, b+56, b+24, b+40)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f0
	iC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iC
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f2 != 0 {
		Fn1868(m, c1)
		a = m.M
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f3
	iD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iD
	if bJ == 0 {
		dw = c7
		dx = c6
		goto A
	}
	if f == 0 {
		goto ap
	}
	j = c7
	k = f1
	ae = c6
	c8 = 0
bs:
	bK = 0
	if k == bK {
		ag = bK
		d = bK
		goto d
	}
	c9 = k << 2
	da = c9
	db = 0
bt:
	bL = da + -4
	dc = bL + j
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aD = 16
	de = int32(uint32(dd) >> (uint(aD) % 32))
	df = base.I32_div_u_s(de|db<<(uint(aD)%32), f)
	dg = (de-df*f)<<(uint(aD)%32) | dd&65535
	dh = base.I32_div_u_s(dg, f)
	*(*int32)(unsafe.Add(a, uint32(dc))) = dh | df<<(uint(aD)%32)
	af = dg - dh*f
	if bL != 0 {
		da = bL
		db = af
		goto bt
	}
	di = k << 2
	f4 = *(*int32)(unsafe.Add(a, uint32(j+di+-4)))
	if f4 == 0 {
		goto bu
	}
	ag = af
	d = k
d:
	if uint32(int32(uint32(ae)>>2)) <= uint32(d) {
		aF = j
		aG = ae
		goto B
	}
	if uint32(ae) < uint32(d) {
		goto bv
	}
	if ae == 0 {
		dl = j
		goto bw
	}
	if d != 0 {
		goto bx
	}
	Fn1868(m, j)
	a = m.M
	dl = 4
bw:
	aF = dl
	aG = 0
B:
	if ap == 0 {
		goto C
	}
	if l2 == 0 {
		goto by
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = f8
	bO = ag
	do = ap
bz:
	dp = base.I32_div_u_s(bO, l2)
	f9 = bO - dp*l2
	ga = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aH != ga {
		goto D
	}
	aI = b + 12
	gb = m.G0
	D = gb - 16
	m.G0 = D
	dq = *(*int32)(unsafe.Add(a, uint32(aI)))
	gc = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dr = dq << 1
	ds = 8
	if uint32(ds) < uint32(dr) {
		goto bA
	}
	bP = ds
bB:
	Fn28(m, D+4, dq, gc, bP)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if gd != 1 {
		goto bC
	}
	ge = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn27(m, ge, gf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fY == 0 {
		aJ = aC
		goto h
	}
	Fn1868(m, c0)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = fZ
	goto h
au:
	if uint32(i) < uint32(aA) {
		goto z
	}
	aC = aA
	goto c
aw:
	if uint32(c3) <= uint32(c4) {
		aC = i
		goto c
	}
	goto z
A:
	if dx != 0 {
		Fn1868(m, dw)
		a = m.M
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = gi
	aA = gj
	goto at
bD:
	dw = aF
	dx = aG
	goto A
bu:
	bM = 0
	if di == bM {
		ag = af
		d = bM
		goto d
	}
	aE = k & 1073741823
	bN = c9
bE:
	f5 = *(*int32)(unsafe.Add(a, uint32(j+-4+bN)))
	if f5 != 0 {
		goto bF
	}
	dj = bN + -4
	if dj == 0 {
		ag = af
		d = bM
		goto d
	}
	aE = aE + -1
	bN = dj
	goto bE
bF:
	if uint32(aE) < uint32(k) {
		goto bG
	}
	dk = k
bH:
	ag = af
	d = dk
	goto d
bG:
	dk = aE
	goto bH
bv:
	f6 = m.G0
	l = f6 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1076713
	f7 = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(f7)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	dm = d << 2
	dn = Fn1870(m, j, dm)
	a = m.M
	if dn != 0 {
		aF = dn
		aG = d
		goto B
	}
	Fn34(m, 4, dm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dv = c8 + 1
	if dv != bJ {
		j = aF
		k = d
		ae = aG
		c8 = dv
		goto bs
	}
	goto bD
by:
	Fn92(m, 1070985, 115, 1077344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(gh+aH))) = uint8(f9)
	dt = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dt
	du = do + -1
	if du == 0 {
		goto C
	}
	aH = dt
	bO = dp
	do = du
	goto bz
bA:
	bP = dr
	goto bB
bC:
	gg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bP
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = gg
	m.G0 = D + 16
	goto D
n:
	if dF == 0 {
		goto bI
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(gz)))
	if dG == 0 {
		goto E
	}
	if l2 == 0 {
		goto bJ
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = dG
	aN = gA
bK:
	dH = base.I32_div_u_s(aM, l2)
	gB = aM - dH*l2
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN != gC {
		goto F
	}
	aO = b + 12
	gD = m.G0
	F = gD - 16
	m.G0 = F
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	gE = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dJ = dI << 1
	dK = 8
	if uint32(dK) < uint32(dJ) {
		goto bL
	}
	bT = dK
bM:
	Fn28(m, F+4, dI, gE, bT)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if gF != 1 {
		goto bN
	}
	gG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn27(m, gG, gH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	dF = bS
	goto n
o:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS
	iF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iF
	if 1 < uint32(bS) {
		goto aj
	}
	goto bO
ak:
	Fn92(m, 1070985, 115, 1077328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(gy+aK))) = uint8(gq)
	dD = aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dD
	dE = dy + -1
	if dE == 0 {
		goto o
	}
	bQ = dz
	aK = dD
	dy = dE
	goto al
am:
	bR = dB
	goto an
ao:
	gx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bR
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = gx
	m.G0 = E + 16
	goto p
bJ:
	Fn92(m, 1070985, 115, 1077312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	dM = 0
	gN = m.G0
	o = gN - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dM
	eW = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = eW | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = eW | base.I64_extend_i32_u(o+12)
	Fn92(m, 1048832, o+16, 1077296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gK
	iG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
	gL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gL == 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1868(m, gM)
	a = m.M
	goto a
F:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(gJ+aN))) = uint8(gB)
	dL = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dL
	if base.B2i32(uint32(aM) < uint32(l2)) == 0 {
		aM = dH
		aN = dL
		goto bK
	}
	goto E
bL:
	bT = dJ
	goto bM
bN:
	gI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bT
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = gI
	m.G0 = F + 16
	goto F
G:
	Fn230(m, b+56, b+24, b+40)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	iH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iH
	dU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gS != 0 {
		Fn1868(m, dP)
		a = m.M
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gT
	iI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iI
	if bU == 0 {
		er = dV
		es = dU
		goto H
	}
	q = dV
	r = gR
	dW = 0
	ah = dU
bP:
	bV = 0
	if r == bV {
		e = bV
		s = bV
		goto e
	}
	dX = r << 2
	dY = dX
	dZ = 0
bQ:
	bW = dY + -4
	d0 = bW + q
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aS = 16
	d2 = int32(uint32(d1) >> (uint(aS) % 32))
	aT = 10000
	d3 = base.I32_div_u_s(d2|dZ<<(uint(aS)%32), aT)
	d4 = (d2-d3*aT)<<(uint(aS)%32) | d1&65535
	d5 = base.I32_div_u_s(d4, aT)
	*(*int32)(unsafe.Add(a, uint32(d0))) = d5 | d3<<(uint(aS)%32)
	ai = d4 - d5*aT
	if bW != 0 {
		dY = bW
		dZ = ai
		goto bQ
	}
	d6 = r << 2
	gU = *(*int32)(unsafe.Add(a, uint32(q+d6+-4)))
	if gU == 0 {
		goto bR
	}
	e = r
	s = ai
e:
	if uint32(int32(uint32(ah)>>2)) <= uint32(e) {
		aV = q
		aW = ah
		goto I
	}
	if uint32(ah) < uint32(e) {
		goto bS
	}
	if ah == 0 {
		d9 = q
		goto bT
	}
	if e != 0 {
		goto bU
	}
	Fn1868(m, q)
	a = m.M
	d9 = 4
bT:
	aV = d9
	aW = 0
I:
	ec = 10
	ed = base.I32_div_u_s(s, ec)
	gY = s - ed*ec
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != gZ {
		goto J
	}
	aX = b + 12
	g0 = m.G0
	G = g0 - 16
	m.G0 = G
	ee = *(*int32)(unsafe.Add(a, uint32(aX)))
	g1 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ef = ee << 1
	eg = 8
	if uint32(eg) < uint32(ef) {
		goto bV
	}
	bZ = eg
bW:
	Fn28(m, G+4, ee, g1, bZ)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if g2 != 1 {
		goto bX
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn27(m, g3, g4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gO == 0 {
		a1 = aR
		goto g
	}
	Fn1868(m, dO)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a1 = gP
	goto g
ag:
	if uint32(p) < uint32(aP) {
		goto G
	}
	aR = aP
	goto b
ai:
	if uint32(dR) <= uint32(dS) {
		aR = p
		goto b
	}
	goto G
H:
	if es != 0 {
		Fn1868(m, er)
		a = m.M
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aP = hB
	p = hA
	goto af
bY:
	er = aV
	es = aW
	goto H
bR:
	bX = 0
	if d6 == bX {
		e = bX
		s = ai
		goto e
	}
	aU = r & 1073741823
	bY = dX
bZ:
	gV = *(*int32)(unsafe.Add(a, uint32(q+-4+bY)))
	if gV != 0 {
		goto b0
	}
	d7 = bY + -4
	if d7 == 0 {
		e = bX
		s = ai
		goto e
	}
	aU = aU + -1
	bY = d7
	goto bZ
b0:
	if uint32(aU) < uint32(r) {
		goto b1
	}
	d8 = r
b2:
	e = d8
	s = ai
	goto e
b1:
	d8 = aU
	goto b2
bS:
	gW = m.G0
	t = gW - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1076713
	gX = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(gX)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 12
	Fn1631(m, t+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	ea = e << 2
	eb = Fn1870(m, q, ea)
	a = m.M
	if eb != 0 {
		aV = eb
		aW = e
		goto I
	}
	Fn34(m, 4, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(g6+T))) = uint8(gY)
	b0 = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b0
	g7 = base.I32_rem_u_s(ed, int32(10))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b0 != g8 {
		goto K
	}
	aY = b + 12
	g9 = m.G0
	H = g9 - 16
	m.G0 = H
	eh = *(*int32)(unsafe.Add(a, uint32(aY)))
	ha = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ei = eh << 1
	ej = 8
	if uint32(ej) < uint32(ei) {
		goto b3
	}
	b1 = ej
b4:
	Fn28(m, H+4, eh, ha, b1)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if hb != 1 {
		goto b5
	}
	hc = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn27(m, hc, hd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	goto J
bV:
	bZ = ef
	goto bW
bX:
	g5 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = g5
	m.G0 = G + 16
	goto b6
K:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(hf+b0))) = uint8(g7)
	b2 = T + 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	hg = base.I32_div_u_s(s, int32(100))
	hh = base.I32_rem_u_s(hg, int32(10))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b2 != hi {
		goto L
	}
	aZ = b + 12
	hj = m.G0
	I = hj - 16
	m.G0 = I
	ek = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hk = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	el = ek << 1
	em = 8
	if uint32(em) < uint32(el) {
		goto b7
	}
	b3 = em
b8:
	Fn28(m, I+4, ek, hk, b3)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if hl != 1 {
		goto b9
	}
	hm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn27(m, hm, hn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	goto K
b3:
	b1 = ei
	goto b4
b5:
	he = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = b1
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = he
	m.G0 = H + 16
	goto ca
L:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(hp+b2))) = uint8(hh)
	b4 = T + 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	hq = base.I32_div_u_s(s, int32(1000))
	hr = base.I32_rem_u_s(hq, int32(10))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b4 != hs {
		goto M
	}
	a0 = b + 12
	ht = m.G0
	J = ht - 16
	m.G0 = J
	en = *(*int32)(unsafe.Add(a, uint32(a0)))
	hu = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	eo = en << 1
	ep = 8
	if uint32(ep) < uint32(eo) {
		goto cb
	}
	b5 = ep
cc:
	Fn28(m, J+4, en, hu, b5)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if hv != 1 {
		goto cd
	}
	hw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn27(m, hw, hx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	goto L
b7:
	b3 = el
	goto b8
b9:
	ho = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b3
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ho
	m.G0 = I + 16
	goto ce
M:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(hz+b4))) = uint8(hr)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 4
	eq = dW + 1
	if eq != bU {
		q = aV
		r = e
		dW = eq
		ah = aW
		goto bP
	}
	goto bY
cb:
	b5 = eo
	goto cc
cd:
	hy = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(a0))) = b5
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = hy
	m.G0 = J + 16
	goto M
k:
	if eH == 0 {
		goto cf
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(ig)))
	if eI == 0 {
		goto N
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = eI
	a8 = ih
cg:
	eJ = 10
	eK = base.I32_div_u_s(a7, eJ)
	ii = a7 - eK*eJ
	ij = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a8 != ij {
		goto O
	}
	a9 = b + 12
	ik = m.G0
	P = ik - 16
	m.G0 = P
	eL = *(*int32)(unsafe.Add(a, uint32(a9)))
	il = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	eM = eL << 1
	eN = 8
	if uint32(eN) < uint32(eM) {
		goto ch
	}
	ce = eN
ci:
	Fn28(m, P+4, eL, il, ce)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if im != 1 {
		goto cj
	}
	in = *(*int32)(unsafe.Add(a, uint32(P)+8))
	io = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn27(m, in, io)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	eH = cd
	goto k
l:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(hL+U))) = uint8(hD)
	b7 = U + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7
	hM = base.I32_rem_u_s(eu, int32(10))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b7 != hN {
		goto P
	}
	a4 = b + 12
	hO = m.G0
	L = hO - 16
	m.G0 = L
	ey = *(*int32)(unsafe.Add(a, uint32(a4)))
	hP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ez = ey << 1
	eA = 8
	if uint32(eA) < uint32(ez) {
		goto cl
	}
	b8 = eA
cm:
	Fn28(m, L+4, ey, hP, b8)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if hQ != 1 {
		goto cn
	}
	hR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn27(m, hR, hS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	goto l
ac:
	b6 = ew
	goto ad
ae:
	hK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = b6
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = hK
	m.G0 = K + 16
	goto co
P:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(hU+b7))) = uint8(hM)
	b9 = U + 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9
	hV = base.I32_div_u_s(a2, int32(100))
	hW = base.I32_rem_u_s(hV, int32(10))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b9 != hX {
		goto Q
	}
	a5 = b + 12
	hY = m.G0
	N = hY - 16
	m.G0 = N
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	hZ = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	eC = eB << 1
	eD = 8
	if uint32(eD) < uint32(eC) {
		goto cp
	}
	ca = eD
cq:
	Fn28(m, N+4, eB, hZ, ca)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if h0 != 1 {
		goto cr
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn27(m, h1, h2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	goto P
cl:
	b8 = ez
	goto cm
cn:
	hT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = hT
	m.G0 = L + 16
	goto cs
Q:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(h4+b9))) = uint8(hW)
	cb = U + 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	h5 = base.I32_div_u_s(a2, int32(1000))
	h6 = base.I32_rem_u_s(h5, int32(10))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cb != h7 {
		goto R
	}
	a6 = b + 12
	h8 = m.G0
	O = h8 - 16
	m.G0 = O
	eE = *(*int32)(unsafe.Add(a, uint32(a6)))
	h9 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	eF = eE << 1
	eG = 8
	if uint32(eG) < uint32(eF) {
		goto ct
	}
	cc = eG
cu:
	Fn28(m, O+4, eE, h9, cc)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ia != 1 {
		goto cv
	}
	ib = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn27(m, ib, ic)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	goto Q
cp:
	ca = eC
	goto cq
cr:
	h3 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ca
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = h3
	m.G0 = N + 16
	goto cw
R:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(ie+cb))) = uint8(h6)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U + 4
	iK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iK
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	if 1 < uint32(cd) {
		goto ab
	}
	goto ck
ct:
	cc = eF
	goto cu
cv:
	id = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cc
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = id
	m.G0 = O + 16
	goto R
cf:
	eP = 0
	iu = m.G0
	u = iu - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eP
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eP
	eX = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = eX | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = eX | base.I64_extend_i32_u(u+12)
	Fn92(m, 1048832, u+16, 1077296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ir
	iL = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iL
	is = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if is == 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1868(m, it)
	a = m.M
	goto a
O:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(iq+a8))) = uint8(ii)
	eO = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eO
	if base.B2i32(uint32(a7) < 10) == 0 {
		a7 = eK
		a8 = eO
		goto cg
	}
	goto N
ch:
	ce = eM
	goto ci
cj:
	ip = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ce
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ip
	m.G0 = P + 16
	goto O
}
func Fn243(m *base.Module, l0 int32) {
	a := m.M
	var y, ap, z, aq, g, c, A, k, l, B, C, n, ar, D, E, as int32
	var F, G, at, H, au, h, d, I, o, p, J, K, q, av, L, N int32
	var aw, O, P, ax, Q, b, r, R, ay, S, T, az, U, V, aA, W int32
	var aB, X, Y, aC, Z, aD, i, e, aa, s, t, ab, ac, u, aE, ad int32
	var ae, aF, af, ag, aG, ah, ai, aH, j, f, aj, v, w, ak, al, x int32
	var aI, am, an, aJ, ao int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ap + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
	} else {
		aq = m.G0
		g = aq - 16
		m.G0 = g
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		A = *(*int32)(unsafe.Add(a, uint32(c)+268))
		k = *(*int32)(unsafe.Add(a, uint32(c)+264))
		if A == k {
		} else {
			l = c + k<<2 + 8
			B = A - k
			for {
				C = *(*int32)(unsafe.Add(a, uint32(l)))
				if C&7 != 0 {
				} else {
					n = C + -8
					ar = *(*int32)(unsafe.Add(a, uint32(n)))
					D = ar + -1
					*(*int32)(unsafe.Add(a, uint32(n))) = D
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
					if D != 0 {
					} else {
						Fn244(m, g+12)
						a = m.M
					}
				}
				E = B + -1
				if E != 0 {
					l = l + 4
					B = E
					continue
				}
				break
				break
			}
		}
		if c == -1 {
		} else {
			as = *(*int32)(unsafe.Add(a, uint32(c)+4))
			F = as + -1
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
			if F != 0 {
			} else {
				Fn1867(m, c)
				a = m.M
			}
		}
		m.G0 = g + 16
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	H = at + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
	} else {
		au = m.G0
		h = au - 16
		m.G0 = h
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		I = *(*int32)(unsafe.Add(a, uint32(d)+268))
		o = *(*int32)(unsafe.Add(a, uint32(d)+264))
		if I == o {
		} else {
			p = d + o<<2 + 8
			J = I - o
			for {
				K = *(*int32)(unsafe.Add(a, uint32(p)))
				if K&7 != 0 {
				} else {
					q = K + -8
					av = *(*int32)(unsafe.Add(a, uint32(q)))
					L = av + -1
					*(*int32)(unsafe.Add(a, uint32(q))) = L
					*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
					if L != 0 {
					} else {
						Fn244(m, h+12)
						a = m.M
					}
				}
				N = J + -1
				if N != 0 {
					p = p + 4
					J = N
					continue
				}
				break
				break
			}
		}
		if d == -1 {
		} else {
			aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
			O = aw + -1
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
			if O != 0 {
			} else {
				Fn1867(m, d)
				a = m.M
			}
		}
		m.G0 = h + 16
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ax + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		switch r - base.B2i32(r != 0) {
		case 0:
			if r == 0 {
			} else {
				R = *(*int32)(unsafe.Add(a, uint32(b)+12))
				ay = *(*int32)(unsafe.Add(a, uint32(R)))
				S = ay + -1
				*(*int32)(unsafe.Add(a, uint32(R))) = S
				if S != 0 {
				} else {
					Fn250(m, b+12)
					a = m.M
				}
			}
			T = *(*int32)(unsafe.Add(a, uint32(b)+16))
			az = *(*int32)(unsafe.Add(a, uint32(T)))
			U = az + -1
			*(*int32)(unsafe.Add(a, uint32(T))) = U
			if U != 0 {
			} else {
				Fn327(m, b+16)
				a = m.M
			}
		case 1:
			V = *(*int32)(unsafe.Add(a, uint32(b)+12))
			aA = *(*int32)(unsafe.Add(a, uint32(V)))
			W = aA + -1
			*(*int32)(unsafe.Add(a, uint32(V))) = W
			if W != 0 {
			} else {
				Fn245(m, b+12)
				a = m.M
			}
		default:
		}
		if b == -1 {
		} else {
			aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
			X = aB + -1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
			if X != 0 {
			} else {
				Fn1867(m, b)
				a = m.M
			}
		}
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
	} else {
		aD = m.G0
		i = aD - 16
		m.G0 = i
		e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		aa = *(*int32)(unsafe.Add(a, uint32(e)+268))
		s = *(*int32)(unsafe.Add(a, uint32(e)+264))
		if aa == s {
		} else {
			t = e + s<<2 + 8
			ab = aa - s
			for {
				ac = *(*int32)(unsafe.Add(a, uint32(t)))
				if ac&7 != 0 {
				} else {
					u = ac + -8
					aE = *(*int32)(unsafe.Add(a, uint32(u)))
					ad = aE + -1
					*(*int32)(unsafe.Add(a, uint32(u))) = ad
					*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
					if ad != 0 {
					} else {
						Fn244(m, i+12)
						a = m.M
					}
				}
				ae = ab + -1
				if ae != 0 {
					t = t + 4
					ab = ae
					continue
				}
				break
				break
			}
		}
		if e == -1 {
		} else {
			aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
			af = aF + -1
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
			if af != 0 {
			} else {
				Fn1867(m, e)
				a = m.M
			}
		}
		m.G0 = i + 16
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
	} else {
		ai = 16
		aH = m.G0
		j = aH - ai
		m.G0 = j
		f = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
		aj = *(*int32)(unsafe.Add(a, uint32(f)+268))
		v = *(*int32)(unsafe.Add(a, uint32(f)+264))
		if aj == v {
		} else {
			w = f + v<<2 + 8
			ak = aj - v
			for {
				al = *(*int32)(unsafe.Add(a, uint32(w)))
				if al&7 != 0 {
				} else {
					x = al + -8
					aI = *(*int32)(unsafe.Add(a, uint32(x)))
					am = aI + -1
					*(*int32)(unsafe.Add(a, uint32(x))) = am
					*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
					if am != 0 {
					} else {
						Fn244(m, j+12)
						a = m.M
					}
				}
				an = ak + -1
				if an != 0 {
					w = w + 4
					ak = an
					continue
				}
				break
				break
			}
		}
		if f == -1 {
		} else {
			aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
			ao = aJ + -1
			*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao
			if ao != 0 {
			} else {
				Fn1867(m, f)
				a = m.M
			}
		}
		m.G0 = j + 16
	}
	return
}
func Fn244(m *base.Module, l0 int32) {
	a := m.M
	var bT, c, b, bU, Z, y, bV, aa, ab, z, bW, ac, bX, bY, bZ, ad int32
	var A, b0, n, ae, b1, b2, af, b3, ag, q, b4, ah, ai, b5, aj, ak int32
	var b6, r, h, B, al, C, am, o, b7, an, b8, ao, ap, D, b9, aq int32
	var ar, ca, as, at, cb, au, cc, i, av, cd, aw, ax, ce, ay, az, cf int32
	var aA, aB, cg, aC, aD, ch, aE, aF, E, aG, aH, F, ci, aI, aJ, aK int32
	var cj, aL, ck, s, d, aM, G, H, aN, aO, I, cl, aP, aQ, cm, aR int32
	var aS, cn, aT, j, J, aU, K, aV, co, aW, aX, cp, aY, t, cq, aZ int32
	var a0, cr, a1, k, L, a2, N, a3, cs, a4, a5, ct, a6, u, cu, a7 int32
	var cv, l, a8, cw, a9, ba, cx, bb, bc, cy, bd, be, cz, bf, bg, cA int32
	var bh, bi, O, bj, bk, P, cB, bl, bm, bn, cC, bo, cD, v, e, bp int32
	var Q, R, bq, br, S, cE, bs, bt, cF, bu, bv, bw, w, bx, by, cG int32
	var bz, cH, x, f, cI, bA, T, cJ, bB, g, cK, cL, cM, cN, cO, cP int32
	var cQ, bC, bD, cR, bE, cS, bF, cT, bG, U, cU, p, bH, cV, cW, bI int32
	var V, cX, bJ, bK, bL, W, bM, bN, X, cY, bO, bP, cZ, bQ, Y, c0 int32
	var bR, c1, bS int32
	bT = m.G0
	c = bT - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch bU {
	case 0, 10:
		goto a
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z&7 != 0 {
		goto g
	}
	y = Z + -8
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	if aa != 0 {
		goto g
	}
	Fn244(m, c+12)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab&7 != 0 {
		goto a
	}
	z = ab + -8
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if ac != 0 {
		goto a
	}
	Fn244(m, c+12)
	a = m.M
a:
	if b == -1 {
		goto H
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if bS == 0 {
		Fn1868(m, b)
		a = m.M
	}
H:
	m.G0 = c + 16
	return
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bQ&7 != 0 {
		goto a
	}
	Y = bQ + -8
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	bR = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	if bR != 0 {
		goto a
	}
	Fn244(m, c+12)
	a = m.M
	goto a
F:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bL == 0 {
		goto I
	}
	W = bK
	bM = bL
J:
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	if bN&7 != 0 {
		goto h
	}
	X = bN + -8
	cY = *(*int32)(unsafe.Add(a, uint32(X)))
	bO = cY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	if bO != 0 {
		goto h
	}
	Fn244(m, c+12)
	a = m.M
h:
	bP = bM + -1
	if bP != 0 {
		W = W + 4
		bM = bP
		goto J
	}
I:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cZ == 0 {
		goto a
	}
	Fn1868(m, bK)
	a = m.M
	goto a
E:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	bG = 3
	if cT&bG != bG {
		goto i
	}
	U = b + 16
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 16843009
	cU = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = 72340172838076673
	p = cU ^ 3
	bH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bH + -1
	if bH != 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if cV != 0 {
		cW = *(*int32)(unsafe.Add(a, uint32(p+4)))
		Fn1868(m, cW)
		a = m.M
	}
	Fn1868(m, p)
	a = m.M
i:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bI&7 != 0 {
		goto a
	}
	V = bI + -8
	cX = *(*int32)(unsafe.Add(a, uint32(V)))
	bJ = cX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	if bJ != 0 {
		goto a
	}
	Fn244(m, c+12)
	a = m.M
	goto a
D:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bw == 0 {
		goto K
	}
	w = bv
	bx = bw
L:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = cG + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto M
	}
	cH = m.G0
	x = cH - 16
	m.G0 = x
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cI != 0 {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bA&7 != 0 {
		goto c
	}
	T = bA + -8
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	bB = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = T
	if bB != 0 {
		goto c
	}
	Fn244(m, x+12)
	a = m.M
c:
	if f == -1 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bC
	if bC != 0 {
		goto j
	}
	Fn1867(m, f)
	a = m.M
j:
	m.G0 = x + 16
M:
	bD = bx + -1
	if bD != 0 {
		w = w + 4
		bx = bD
		goto L
	}
K:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cR != 0 {
		Fn1868(m, bv)
		a = m.M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = cS + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if bF != 0 {
		goto a
	}
	Fn367(m, b+12)
	a = m.M
	goto a
C:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cv {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	l = b + 20
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	cw = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if a9 != 0 {
		goto Q
	}
	Fn245(m, l)
	a = m.M
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb != 0 {
		goto R
	}
	Fn245(m, b+24)
	a = m.M
R:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto S
	}
	Fn338(m, b+28)
	a = m.M
S:
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cz + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		goto T
	}
	Fn245(m, b+32)
	a = m.M
T:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = cA + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bh != 0 {
		goto U
	}
	Fn245(m, b+36)
	a = m.M
U:
	goto a
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+520))
	if L == 0 {
		goto k
	}
	a2 = L
V:
	N = base.I32_ctz(a2)
	Fn351(m, k+8+N<<4)
	a = m.M
	if N == 31 {
		goto k
	}
	a3 = int32(-2) << (uint(N) % 32) & L
	if a3 != 0 {
		a2 = a3
		goto V
	}
k:
	if k == -1 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a4
	if a4 != 0 {
		goto d
	}
	Fn1867(m, k)
	a = m.M
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = ct + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if u == -1 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a7 = cu + -1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a7
	if a7 != 0 {
		goto l
	}
	Fn1867(m, u)
	a = m.M
l:
	goto a
A:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = *(*int32)(unsafe.Add(a, uint32(j)+776))
	if J == 0 {
		goto m
	}
	aU = J
W:
	K = base.I32_ctz(aU)
	Fn348(m, j+8+K*24)
	a = m.M
	if K == 31 {
		goto m
	}
	aV = int32(-2) << (uint(K) % 32) & J
	if aV != 0 {
		aU = aV
		goto W
	}
m:
	if j == -1 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = co + -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aW
	if aW != 0 {
		goto e
	}
	Fn1867(m, j)
	a = m.M
e:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if t == -1 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aZ
	if aZ != 0 {
		goto n
	}
	Fn1867(m, t)
	a = m.M
n:
	goto a
z:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cc {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	i = b + 20
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = cd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto Z
	}
	Fn245(m, i)
	a = m.M
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto aa
	}
	Fn245(m, b+24)
	a = m.M
aa:
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = cf + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto ab
	}
	Fn338(m, b+28)
	a = m.M
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto ac
	}
	Fn245(m, b+32)
	a = m.M
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto ad
	}
	Fn245(m, b+36)
	a = m.M
ad:
	goto a
y:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if q == -1 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ah = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ah
	if ah != 0 {
		goto f
	}
	Fn1867(m, q)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto a
	}
	ak = 16
	b6 = m.G0
	r = b6 - ak
	m.G0 = r
	h = *(*int32)(unsafe.Add(a, uint32(b+ak)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+392))
	if B == 0 {
		goto o
	}
	al = B
ae:
	C = base.I32_ctz(al)
	am = h + 8 + C*12
	o = am + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	switch b7 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	b8 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto b
	}
	Fn251(m, o)
	a = m.M
b:
	if C == 31 {
		goto o
	}
	at = int32(-2) << (uint(C) % 32) & B
	if at != 0 {
		al = at
		goto ae
	}
o:
	if h == -1 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = au
	if au != 0 {
		goto p
	}
	Fn1867(m, h)
	a = m.M
p:
	m.G0 = r + 16
	goto a
x:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ad = 3
	if bZ&ad != ad {
		goto a
	}
	A = b + 12
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 16843009
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(A))) = 72340172838076673
	n = b0 ^ 3
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae + -1
	if ae != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b1 != 0 {
		b2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
		Fn1868(m, b2)
		a = m.M
	}
	Fn1868(m, n)
	a = m.M
	goto a
w:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bX == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Fn1868(m, bY)
	a = m.M
	goto a
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto b
	}
	Fn294(m, o)
	a = m.M
	goto b
af:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if ap&7 != 0 {
		goto b
	}
	D = ap + -8
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	aq = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	if aq != 0 {
		goto b
	}
	Fn244(m, r+12)
	a = m.M
	goto b
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto a
	}
	ck = m.G0
	s = ck - 16
	m.G0 = s
	d = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+268))
	G = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if aM == G {
		goto ah
	}
	H = d + G<<2 + 8
	aN = aM - G
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if aO&7 != 0 {
		goto q
	}
	I = aO + -8
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	aP = cl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aP
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = I
	if aP != 0 {
		goto q
	}
	Fn244(m, s+12)
	a = m.M
q:
	aQ = aN + -1
	if aQ != 0 {
		H = H + 4
		aN = aQ
		goto ai
	}
ah:
	if d == -1 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	if aR != 0 {
		goto r
	}
	Fn1867(m, d)
	a = m.M
r:
	m.G0 = s + 16
	goto a
X:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aF == 0 {
		goto a
	}
	E = b + 28
	aG = aF
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if aH&7 != 0 {
		goto s
	}
	F = aH + -8
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	aI = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	if aI != 0 {
		goto s
	}
	Fn244(m, c+12)
	a = m.M
s:
	aJ = aG + -1
	if aJ != 0 {
		E = E + 4
		aG = aJ
		goto aj
	}
	goto a
P:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = cC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	if bo != 0 {
		goto a
	}
	cD = m.G0
	v = cD - 16
	m.G0 = v
	e = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+268))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+264))
	if bp == Q {
		goto ak
	}
	R = e + Q<<2 + 8
	bq = bp - Q
al:
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if br&7 != 0 {
		goto t
	}
	S = br + -8
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	bs = cE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = S
	if bs != 0 {
		goto t
	}
	Fn244(m, v+12)
	a = m.M
t:
	bt = bq + -1
	if bt != 0 {
		R = R + 4
		bq = bt
		goto al
	}
ak:
	if e == -1 {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bu
	if bu != 0 {
		goto u
	}
	Fn1867(m, e)
	a = m.M
u:
	m.G0 = v + 16
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bi == 0 {
		goto a
	}
	O = b + 28
	bj = bi
am:
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if bk&7 != 0 {
		goto v
	}
	P = bk + -8
	cB = *(*int32)(unsafe.Add(a, uint32(P)))
	bl = cB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if bl != 0 {
		goto v
	}
	Fn244(m, c+12)
	a = m.M
v:
	bm = bj + -1
	if bm != 0 {
		O = O + 4
		bj = bm
		goto am
	}
	goto a
N:
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if cK == 0 {
		goto an
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1867(m, cL)
	a = m.M
an:
	cM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cM == 0 {
		goto ao
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn1867(m, cN)
	a = m.M
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if cO == 0 {
		goto ap
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	Fn1867(m, cP)
	a = m.M
ap:
	Fn1867(m, g)
	a = m.M
	goto c
}
func Fn245(m *base.Module, l0 int32) {
	a := m.M
	var n, c, b, g, d, e, h, i, f, o, j, k, p, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+268))
	d = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if g == d {
	} else {
		e = b + d<<2 + 8
		h = g - d
		for {
			i = *(*int32)(unsafe.Add(a, uint32(e)))
			if i&7 != 0 {
			} else {
				f = i + -8
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				j = o + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = j
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
				if j != 0 {
				} else {
					Fn244(m, c+12)
					a = m.M
				}
			}
			k = h + -1
			if k != 0 {
				e = e + 4
				h = k
				continue
			}
			break
			break
		}
	}
	if b == -1 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = p + -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		if l != 0 {
		} else {
			Fn1868(m, b)
			a = m.M
		}
	}
	m.G0 = c + 16
	return
}
func Fn251(m *base.Module, l0 int32) {
	a := m.M
	var U, g, c, j, s, k, t, e, V, u, W, v, X, h, d, l int32
	var w, n, x, f, Y, y, Z, z, A, o, aa, B, C, ab, D, E int32
	var ac, F, G, p, ad, H, I, ae, J, af, i, b, K, L, q, N int32
	var O, r, ag, P, Q, ah, ai, R, S, aj, T int32
	U = m.G0
	g = U - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if j == 0 {
		goto c
	}
	s = j
h:
	k = base.I32_ctz(s)
	t = c + 8 + k*12
	e = t + 4
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	switch V {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	v = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	X = m.G0
	h = X - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+392))
	if l == 0 {
		goto d
	}
	w = l
k:
	n = base.I32_ctz(w)
	x = d + 8 + n*12
	f = x + 4
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	switch Y {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Z + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto b
	}
	Fn251(m, f)
	a = m.M
b:
	if n == 31 {
		goto d
	}
	E = int32(-2) << (uint(n) % 32) & l
	if E != 0 {
		w = E
		goto k
	}
d:
	if d == -1 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	if F != 0 {
		goto e
	}
	Fn1867(m, d)
	a = m.M
e:
	m.G0 = h + 16
a:
	if k == 31 {
		goto c
	}
	S = int32(-2) << (uint(k) % 32) & j
	if S != 0 {
		s = S
		goto h
	}
c:
	if c == -1 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if T == 0 {
		Fn1868(m, c)
		a = m.M
	}
n:
	m.G0 = g + 16
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ae + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto a
	}
	af = m.G0
	i = af - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == 0 {
		goto o
	}
	q = K
	N = L
p:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if O&7 != 0 {
		goto f
	}
	r = O + -8
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	P = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	if P != 0 {
		goto f
	}
	Fn244(m, i+12)
	a = m.M
f:
	Q = N + -1
	if Q != 0 {
		q = q + 4
		N = Q
		goto p
	}
o:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah == 0 {
		goto q
	}
	Fn1867(m, K)
	a = m.M
q:
	if b == -1 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if R != 0 {
		goto g
	}
	Fn1867(m, b)
	a = m.M
g:
	m.G0 = i + 16
	goto a
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G&7 != 0 {
		goto a
	}
	p = G + -8
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	H = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	if H != 0 {
		goto a
	}
	Fn244(m, g+12)
	a = m.M
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ab + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	Fn294(m, f)
	a = m.M
	goto b
l:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A&7 != 0 {
		goto b
	}
	o = A + -8
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	if B != 0 {
		goto b
	}
	Fn244(m, h+12)
	a = m.M
	goto b
}
func Fn294(m *base.Module, l0 int32) {
	a := m.M
	var n, c, b, f, g, d, h, i, e, o, j, k, p, q, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
	} else {
		d = f
		h = g
		for {
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if i&7 != 0 {
			} else {
				e = i + -8
				o = *(*int32)(unsafe.Add(a, uint32(e)))
				j = o + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = j
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
				if j != 0 {
				} else {
					Fn244(m, c+12)
					a = m.M
				}
			}
			k = h + -1
			if k != 0 {
				d = d + 4
				h = k
				continue
			}
			break
			break
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
	} else {
		Fn1868(m, f)
		a = m.M
	}
	if b == -1 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = q + -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		if l != 0 {
		} else {
			Fn1868(m, b)
			a = m.M
		}
	}
	m.G0 = c + 16
	return
}
func Fn327(m *base.Module, l0 int32) {
	a := m.M
	var b, q, i, c, r, j, s, t, W, u, g, X, v, w, Y, x int32
	var d, y, k, e, z, l, A, B, Z, C, D, aa, E, F, G, ab int32
	var H, I, ac, J, K, L, ad, N, ae, h, f, O, n, o, P, Q int32
	var p, af, R, S, ag, T, U, ah, V int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+780))
	i = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if q == i {
	} else {
		c = i*12 + b + 16
		r = q - i
		for {
			j = *(*int32)(unsafe.Add(a, uint32(c+-8)))
			switch j - base.B2i32(j != 0) {
			case 0:
				if j == 0 {
				} else {
					s = c + -4
					t = *(*int32)(unsafe.Add(a, uint32(s)))
					W = *(*int32)(unsafe.Add(a, uint32(t)))
					u = W + -1
					*(*int32)(unsafe.Add(a, uint32(t))) = u
					if u != 0 {
					} else {
						g = *(*int32)(unsafe.Add(a, uint32(s)))
						if g == -1 {
						} else {
							X = *(*int32)(unsafe.Add(a, uint32(g)+4))
							v = X + -1
							*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
							if v != 0 {
							} else {
								Fn1867(m, g)
								a = m.M
							}
						}
					}
				}
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				Y = *(*int32)(unsafe.Add(a, uint32(w)))
				x = Y + -1
				*(*int32)(unsafe.Add(a, uint32(w))) = x
				if x != 0 {
				} else {
					d = *(*int32)(unsafe.Add(a, uint32(c)))
					y = *(*int32)(unsafe.Add(a, uint32(d)+780))
					k = *(*int32)(unsafe.Add(a, uint32(d)+776))
					if y == k {
					} else {
						e = k*12 + d + 16
						z = y - k
						for {
							l = *(*int32)(unsafe.Add(a, uint32(e+-8)))
							switch l - base.B2i32(l != 0) {
							case 0:
								if l == 0 {
								} else {
									A = e + -4
									B = *(*int32)(unsafe.Add(a, uint32(A)))
									Z = *(*int32)(unsafe.Add(a, uint32(B)))
									C = Z + -1
									*(*int32)(unsafe.Add(a, uint32(B))) = C
									if C != 0 {
									} else {
										Fn250(m, A)
										a = m.M
									}
								}
								D = *(*int32)(unsafe.Add(a, uint32(e)))
								aa = *(*int32)(unsafe.Add(a, uint32(D)))
								E = aa + -1
								*(*int32)(unsafe.Add(a, uint32(D))) = E
								if E != 0 {
								} else {
									Fn327(m, e)
									a = m.M
								}
							case 1:
								F = e + -4
								G = *(*int32)(unsafe.Add(a, uint32(F)))
								ab = *(*int32)(unsafe.Add(a, uint32(G)))
								H = ab + -1
								*(*int32)(unsafe.Add(a, uint32(G))) = H
								if H != 0 {
								} else {
									Fn245(m, F)
									a = m.M
								}
							default:
							}
							I = z + -1
							if I != 0 {
								e = e + 12
								z = I
								continue
							}
							break
							break
						}
					}
					if d == -1 {
					} else {
						ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
						J = ac + -1
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
						if J != 0 {
						} else {
							Fn1867(m, d)
							a = m.M
						}
					}
				}
			case 1:
				K = c + -4
				L = *(*int32)(unsafe.Add(a, uint32(K)))
				ad = *(*int32)(unsafe.Add(a, uint32(L)))
				N = ad + -1
				*(*int32)(unsafe.Add(a, uint32(L))) = N
				if N != 0 {
				} else {
					ae = m.G0
					h = ae - 16
					m.G0 = h
					f = *(*int32)(unsafe.Add(a, uint32(K)))
					O = *(*int32)(unsafe.Add(a, uint32(f)+268))
					n = *(*int32)(unsafe.Add(a, uint32(f)+264))
					if O == n {
					} else {
						o = f + n<<2 + 8
						P = O - n
						for {
							Q = *(*int32)(unsafe.Add(a, uint32(o)))
							if Q&7 != 0 {
							} else {
								p = Q + -8
								af = *(*int32)(unsafe.Add(a, uint32(p)))
								R = af + -1
								*(*int32)(unsafe.Add(a, uint32(p))) = R
								*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
								if R != 0 {
								} else {
									Fn244(m, h+12)
									a = m.M
								}
							}
							S = P + -1
							if S != 0 {
								o = o + 4
								P = S
								continue
							}
							break
							break
						}
					}
					if f == -1 {
					} else {
						ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
						T = ag + -1
						*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
						if T != 0 {
						} else {
							Fn1867(m, f)
							a = m.M
						}
					}
					m.G0 = h + 16
				}
			default:
			}
			U = r + -1
			if U != 0 {
				c = c + 12
				r = U
				continue
			}
			break
			break
		}
	}
	if b == -1 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
		V = ah + -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
		if V != 0 {
		} else {
			Fn1868(m, b)
			a = m.M
		}
	}
	return
}
func Fn338(m *base.Module, l0 int32) {
	a := m.M
	var b, h, o, P, p, f, Q, q, r, R, s, c, t, i, d, u int32
	var j, v, w, S, x, y, T, z, A, B, U, C, D, V, E, F int32
	var W, G, X, g, e, H, k, l, I, J, n, Y, K, L, Z, N int32
	var aa, O int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch h - base.B2i32(h != 0) {
	case 0:
		if h == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(b)+12))
			P = *(*int32)(unsafe.Add(a, uint32(o)))
			p = P + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = p
			if p != 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(b+12)))
				if f == -1 {
				} else {
					Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
					q = Q + -1
					*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
					if q != 0 {
					} else {
						Fn1867(m, f)
						a = m.M
					}
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+16))
		R = *(*int32)(unsafe.Add(a, uint32(r)))
		s = R + -1
		*(*int32)(unsafe.Add(a, uint32(r))) = s
		if s != 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b+16)))
			t = *(*int32)(unsafe.Add(a, uint32(c)+780))
			i = *(*int32)(unsafe.Add(a, uint32(c)+776))
			if t == i {
			} else {
				d = i*12 + c + 16
				u = t - i
				for {
					j = *(*int32)(unsafe.Add(a, uint32(d+-8)))
					switch j - base.B2i32(j != 0) {
					case 0:
						if j == 0 {
						} else {
							v = d + -4
							w = *(*int32)(unsafe.Add(a, uint32(v)))
							S = *(*int32)(unsafe.Add(a, uint32(w)))
							x = S + -1
							*(*int32)(unsafe.Add(a, uint32(w))) = x
							if x != 0 {
							} else {
								Fn250(m, v)
								a = m.M
							}
						}
						y = *(*int32)(unsafe.Add(a, uint32(d)))
						T = *(*int32)(unsafe.Add(a, uint32(y)))
						z = T + -1
						*(*int32)(unsafe.Add(a, uint32(y))) = z
						if z != 0 {
						} else {
							Fn327(m, d)
							a = m.M
						}
					case 1:
						A = d + -4
						B = *(*int32)(unsafe.Add(a, uint32(A)))
						U = *(*int32)(unsafe.Add(a, uint32(B)))
						C = U + -1
						*(*int32)(unsafe.Add(a, uint32(B))) = C
						if C != 0 {
						} else {
							Fn245(m, A)
							a = m.M
						}
					default:
					}
					D = u + -1
					if D != 0 {
						d = d + 12
						u = D
						continue
					}
					break
					break
				}
			}
			if c == -1 {
			} else {
				V = *(*int32)(unsafe.Add(a, uint32(c)+4))
				E = V + -1
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
				if E != 0 {
				} else {
					Fn1867(m, c)
					a = m.M
				}
			}
		}
	case 1:
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		W = *(*int32)(unsafe.Add(a, uint32(F)))
		G = W + -1
		*(*int32)(unsafe.Add(a, uint32(F))) = G
		if G != 0 {
		} else {
			X = m.G0
			g = X - 16
			m.G0 = g
			e = *(*int32)(unsafe.Add(a, uint32(b+12)))
			H = *(*int32)(unsafe.Add(a, uint32(e)+268))
			k = *(*int32)(unsafe.Add(a, uint32(e)+264))
			if H == k {
			} else {
				l = e + k<<2 + 8
				I = H - k
				for {
					J = *(*int32)(unsafe.Add(a, uint32(l)))
					if J&7 != 0 {
					} else {
						n = J + -8
						Y = *(*int32)(unsafe.Add(a, uint32(n)))
						K = Y + -1
						*(*int32)(unsafe.Add(a, uint32(n))) = K
						*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
						if K != 0 {
						} else {
							Fn244(m, g+12)
							a = m.M
						}
					}
					L = I + -1
					if L != 0 {
						l = l + 4
						I = L
						continue
					}
					break
					break
				}
			}
			if e == -1 {
			} else {
				Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
				N = Z + -1
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
				if N != 0 {
				} else {
					Fn1867(m, e)
					a = m.M
				}
			}
			m.G0 = g + 16
		}
	default:
	}
	if b == -1 {
	} else {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
		O = aa + -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
		if O != 0 {
		} else {
			Fn1868(m, b)
			a = m.M
		}
	}
	return
}
func Fn348(m *base.Module, l0 int32) {
	a := m.M
	var H, g, I, o, J, p, d, i, q, j, r, K, s, L, t, k int32
	var N, e, u, O, P, v, l, Q, w, x, R, y, S, h, b, z int32
	var T, c, A, U, B, V, f, C, W, X, D, n, Y, E, F, Z int32
	var aa, ab, G int32
	H = m.G0
	g = H - 16
	m.G0 = g
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch I {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	p = J + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+776))
	if i == 0 {
		goto b
	}
	q = i
i:
	j = base.I32_ctz(q)
	Fn348(m, d+8+j*24)
	a = m.M
	if j == 31 {
		goto b
	}
	r = int32(-2) << (uint(j) % 32) & i
	if r != 0 {
		q = r
		goto i
	}
b:
	if d == -1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = K + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	if s != 0 {
		goto a
	}
	Fn1867(m, d)
	a = m.M
a:
	m.G0 = g + 16
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	y = R + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto a
	}
	S = m.G0
	h = S - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = T
	A = z
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = 3
	if U&B != B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16843009
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = 72340172838076673
	f = V ^ 3
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C + -1
	if C != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if W == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn1867(m, X)
	a = m.M
l:
	Fn1867(m, f)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if D&7 != 0 {
		goto d
	}
	n = D + -8
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	E = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	if E != 0 {
		goto d
	}
	Fn244(m, h+12)
	a = m.M
d:
	F = A + -1
	if F != 0 {
		c = c + 16
		A = F
		goto k
	}
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1867(m, aa)
	a = m.M
m:
	if b == -1 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	if G != 0 {
		goto e
	}
	Fn1867(m, b)
	a = m.M
e:
	m.G0 = h + 16
	goto a
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	t = 3
	if L&t != t {
		goto f
	}
	k = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16843009
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = 72340172838076673
	e = N ^ 3
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u + -1
	if u != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(e+4)))
		Fn1868(m, P)
		a = m.M
	}
	Fn1868(m, e)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v&7 != 0 {
		goto a
	}
	l = v + -8
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	w = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	if w != 0 {
		goto a
	}
	Fn244(m, g+12)
	a = m.M
	goto a
}
func Fn349(m *base.Module, l0 int32) {
	a := m.M
	var c, f, j, g, b, v, e, w, k, x, l, y, n, h, z, d int32
	var o, A, B, p, i, C, q, r, D, s, t, E, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+776))
	if f == 0 {
		goto b
	}
	j = f
d:
	g = base.I32_ctz(j)
	b = c + 8 + g*24
	v = m.G0
	e = v - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	switch w {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto a
	}
	Fn349(m, b+4)
	a = m.M
a:
	m.G0 = e + 16
	if g == 31 {
		goto b
	}
	t = int32(-2) << (uint(g) % 32) & f
	if t != 0 {
		j = t
		goto d
	}
b:
	if c == -1 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = E + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	if u == 0 {
		Fn1868(m, c)
		a = m.M
	}
g:
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	s = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto a
	}
	Fn350(m, b+4)
	a = m.M
	goto a
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	n = 3
	if y&n != n {
		goto c
	}
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16843009
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = 72340172838076673
	d = z ^ 3
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o + -1
	if o != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn1867(m, B)
	a = m.M
h:
	Fn1867(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p&7 != 0 {
		goto a
	}
	i = p + -8
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	q = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	if q != 0 {
		goto a
	}
	Fn244(m, e+12)
	a = m.M
	goto a
}
func Fn350(m *base.Module, l0 int32) {
	a := m.M
	var p, e, b, g, q, c, h, r, i, s, d, j, t, u, k, f int32
	var v, l, n, w, x, y, o int32
	p = m.G0
	e = p - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = q
		h = g
		for {
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			i = 3
			if r&i != i {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16843009
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(c))) = 72340172838076673
				d = s ^ 3
				j = *(*int32)(unsafe.Add(a, uint32(d)+12))
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + -1
				if j != 0 {
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(d)))
					if t == 0 {
					} else {
						u = *(*int32)(unsafe.Add(a, uint32(d+4)))
						Fn1868(m, u)
						a = m.M
					}
					Fn1868(m, d)
					a = m.M
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(c+12)))
			if k&7 != 0 {
			} else {
				f = k + -8
				v = *(*int32)(unsafe.Add(a, uint32(f)))
				l = v + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
				if l != 0 {
				} else {
					Fn244(m, e+12)
					a = m.M
				}
			}
			n = h + -1
			if n != 0 {
				c = c + 16
				h = n
				continue
			}
			break
			break
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn1868(m, x)
		a = m.M
	}
	if b == -1 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		o = y + -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		if o != 0 {
		} else {
			Fn1868(m, b)
			a = m.M
		}
	}
	m.G0 = e + 16
	return
}
func Fn351(m *base.Module, l0 int32) {
	a := m.M
	var H, c, I, n, J, o, d, g, p, h, q, K, r, s, i, L int32
	var t, u, j, N, v, w, O, x, P, e, b, y, z, f, A, B int32
	var k, Q, C, D, l, R, E, F, S, T, G int32
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch I {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	o = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+520))
	if g == 0 {
		goto b
	}
	p = g
i:
	h = base.I32_ctz(p)
	Fn351(m, d+8+h<<4)
	a = m.M
	if h == 31 {
		goto b
	}
	q = int32(-2) << (uint(h) % 32) & g
	if q != 0 {
		p = q
		goto i
	}
b:
	if d == -1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = K + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	if r != 0 {
		goto a
	}
	Fn1867(m, d)
	a = m.M
a:
	m.G0 = c + 16
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto a
	}
	P = m.G0
	e = P - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z == 0 {
		goto j
	}
	f = y
	A = z
k:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B&7 != 0 {
		goto c
	}
	k = B + -8
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	C = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	if C != 0 {
		goto c
	}
	Fn244(m, e+8)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if D&7 != 0 {
		goto d
	}
	l = D + -8
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	E = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	if E != 0 {
		goto d
	}
	Fn244(m, e+12)
	a = m.M
d:
	F = A + -1
	if F != 0 {
		f = f + 8
		A = F
		goto k
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == 0 {
		goto l
	}
	Fn1867(m, y)
	a = m.M
l:
	if b == -1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = T + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	if G != 0 {
		goto e
	}
	Fn1867(m, b)
	a = m.M
e:
	m.G0 = e + 16
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s&7 != 0 {
		goto f
	}
	i = s + -8
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	t = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if t != 0 {
		goto f
	}
	Fn244(m, c+12)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u&7 != 0 {
		goto a
	}
	j = u + -8
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	v = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if v != 0 {
		goto a
	}
	Fn244(m, c+8)
	a = m.M
	goto a
}
func Fn352(m *base.Module, l0 int32) {
	a := m.M
	var c, e, i, f, b, u, d, v, j, w, k, l, g, x, n, o int32
	var h, y, p, q, z, r, s, A, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if e == 0 {
		goto b
	}
	i = e
d:
	f = base.I32_ctz(i)
	b = c + 8 + f<<4
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	switch v {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto a
	}
	Fn352(m, b+4)
	a = m.M
a:
	m.G0 = d + 16
	if f == 31 {
		goto b
	}
	s = int32(-2) << (uint(f) % 32) & e
	if s != 0 {
		i = s
		goto d
	}
b:
	if c == -1 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = A + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	if t == 0 {
		Fn1868(m, c)
		a = m.M
	}
g:
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	r = z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto a
	}
	Fn353(m, b+4)
	a = m.M
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l&7 != 0 {
		goto c
	}
	g = l + -8
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	n = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	if n != 0 {
		goto c
	}
	Fn244(m, d+12)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o&7 != 0 {
		goto a
	}
	h = o + -8
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	p = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if p != 0 {
		goto a
	}
	Fn244(m, d+8)
	a = m.M
	goto a
}
func Fn353(m *base.Module, l0 int32) {
	a := m.M
	var q, c, b, g, h, d, i, j, e, r, k, l, f, s, n, o int32
	var t, u, p int32
	q = m.G0
	c = q - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h == 0 {
	} else {
		d = g
		i = h
		for {
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			if j&7 != 0 {
			} else {
				e = j + -8
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				k = r + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = k
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
				if k != 0 {
				} else {
					Fn244(m, c+8)
					a = m.M
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(d+4)))
			if l&7 != 0 {
			} else {
				f = l + -8
				s = *(*int32)(unsafe.Add(a, uint32(f)))
				n = s + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
				if n != 0 {
				} else {
					Fn244(m, c+12)
					a = m.M
				}
			}
			o = i + -1
			if o != 0 {
				d = d + 8
				i = o
				continue
			}
			break
			break
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
	} else {
		Fn1868(m, g)
		a = m.M
	}
	if b == -1 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		p = u + -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
		if p != 0 {
		} else {
			Fn1868(m, b)
			a = m.M
		}
	}
	m.G0 = c + 16
	return
}
func Fn366(m *base.Module, l0 int32) {
	a := m.M
	var i, d, b, j, f, e, k, g, c, l, n, o, p, q, r, s int32
	var h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+16))
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if l == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			Fn1868(m, n)
			a = m.M
		}
		o = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if o == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(c)+16))
			Fn1868(m, p)
			a = m.M
		}
		q = *(*int32)(unsafe.Add(a, uint32(c)+24))
		if q == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(c)+28))
			Fn1868(m, r)
			a = m.M
		}
		Fn1868(m, c)
		a = m.M
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if f&7 != 0 {
		} else {
			e = f + -8
			k = *(*int32)(unsafe.Add(a, uint32(e)))
			g = k + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = g
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
			if g != 0 {
			} else {
				Fn244(m, d+12)
				a = m.M
			}
		}
	}
	if b == -1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		h = s + -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
		if h != 0 {
		} else {
			Fn1868(m, b)
			a = m.M
		}
	}
	m.G0 = d + 16
	return
}
func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, d, g, X, D, h, r, e, Y, i, s, j, E, Z, F int32
	var t, G, u, aa, H, ab, I, k, J, c, v, K, L, ac, ad, l int32
	var w, x, N, O, f, ae, n, y, af, ag, P, ah, o, z, p, Q int32
	var q, A, B, R, C, S, T, U, V, ai, aj int32
	var ak, al, am, an, ao int64
	W = m.G0
	b = W - 48
	m.G0 = b
	if l2 != 0 {
		goto d
	}
	d = Fn1865(m, 320)
	a = m.M
	if d == 0 {
		goto e
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+314)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = g
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+314)))
	if X == g {
		H = g
		goto f
	}
	D = 0
	h = l1 + 188
	r = l1
g:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		s = 1
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	i = Fn1865(m, e)
	a = m.M
	if i == 0 {
		goto h
	}
	if e == 0 {
		s = i
		goto a
	}
	base.MemoryCopy(m, i, Y, e)
	s = i
a:
	Fn435(m, b+16, r)
	a = m.M
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d)+314)))
	if 11 <= uint32(j) {
		goto i
	}
	E = 1
	Z = j + E
	*(*uint16)(unsafe.Add(a, uint32(d)+314)) = uint16(Z)
	F = 12
	t = d + 180 + j*F
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	G = d + j<<4
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = al
	u = D + E
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+314)))
	if uint32(u) < uint32(aa) {
		D = u
		h = h + F
		r = r + 16
		goto g
	}
	H = u
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
j:
	m.G0 = b + 48
	return
k:
	Fn80(m, 1070412, 43, 1084400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	goto b
m:
	Fn92(m, 1096578, 65, 1096692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn92(m, 1096628, 97, 1096676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1632(m, 320, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn34(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn80(m, 1070412, 43, 1082848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1632(m, 368, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn92(m, 1096578, 65, 1096612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn34(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1632(m, 320, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	I = l2 + -1
	Fn434(m, b+4, ab, I)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn1865(m, 368)
	a = m.M
	if c == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = k
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+314)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = v
	K = J + 1
	if K == v {
		goto q
	}
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+312)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+314)))
	if ac == L {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = l1 + 188
	w = l1
	x = l1 + 324
	N = 0
	O = ad
s:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		y = 1
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	n = Fn1865(m, f)
	a = m.M
	if n == 0 {
		goto p
	}
	if f == 0 {
		y = n
		goto c
	}
	base.MemoryCopy(m, n, ae, f)
	y = n
c:
	Fn435(m, b+16, w)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn434(m, b+36, af, I)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = P
	Q = ah
u:
	if Q != J {
		goto n
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+314)))
	if 11 <= uint32(q) {
		goto m
	}
	A = 1
	B = q + A
	*(*uint16)(unsafe.Add(a, uint32(c)+314)) = uint16(B)
	R = 12
	C = c + 180 + q*R
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	S = 4
	T = c + q<<(uint(S)%32)
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(T))) = an
	*(*int32)(unsafe.Add(a, uint32(c+320+B<<2))) = p
	*(*uint16)(unsafe.Add(a, uint32(p)+312)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = c
	U = O + ag + A
	V = N + A
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+314)))
	if uint32(ai) <= uint32(V) {
		goto l
	}
	l = l + R
	w = w + 16
	x = x + S
	N = V
	O = U
	goto s
t:
	o = Fn1865(m, 320)
	a = m.M
	if o == 0 {
		goto o
	}
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+314)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = z
	p = o
	Q = z
	goto u
}
func Fn435(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, Q, b, A, B, R, c, S, n, x, T, o, U, p, q, y int32
	var e, g, C, V, h, r, i, D, E, F, s, f, j, W, k, t int32
	var l, G, H, I, u, X, J, Y, K, Z, aa, L, ab, N, ac, ad int32
	var O, ae, P, af, d, ag, v, z int32
	var ah, ai, aj, ak, al, am, an, ao int64
	w = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A < w {
		goto i
	}
	B = 3
j:
	switch B {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(R)
a:
	m.G0 = b + 64
	return
t:
	Fn34(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn34(m, 4, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn34(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto w
	}
	z = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483639
	goto a
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn434(m, b+36, O, ae)
	a = m.M
z:
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	ao = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483640
	goto a
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa == 0 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn436(m, b+24, L, ab)
	a = m.M
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483641
	goto a
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J == 0 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn437(m, b+12, J, Y)
	a = m.M
F:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	am = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483642
	goto a
o:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = f << 4
	if 268435455 < uint32(f) {
		t = w
		goto b
	}
	if 2147483640 < uint32(j) {
		t = w
		goto b
	}
	if j != 0 {
		goto G
	}
	u = 8
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = e << 4
	C = 0
	if 268435455 < uint32(e) {
		r = C
		goto d
	}
	if 2147483640 < uint32(g) {
		r = C
		goto d
	}
	if g != 0 {
		goto H
	}
	s = 8
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483644
	goto a
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 0 {
		goto I
	}
	y = 4
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto a
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto J
	}
	x = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	goto a
i:
	B = A ^ -2147483648
	goto j
J:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = Fn1865(m, c)
	a = m.M
	if n == 0 {
		goto v
	}
	if c == 0 {
		x = n
		goto h
	}
	base.MemoryCopy(m, n, S, c)
	x = n
	goto h
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = o << 2
	q = Fn1865(m, p)
	a = m.M
	if q == 0 {
		goto u
	}
	if p == 0 {
		y = q
		goto g
	}
	base.MemoryCopy(m, q, U, p)
	y = q
	goto g
K:
	if e == 0 {
		s = h
		goto e
	}
	i = 0
	D = e
L:
	if g == i {
		s = h
		goto e
	}
	Fn435(m, b+48, V+i)
	a = m.M
	E = h + i
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(E))) = aj
	F = D + -1
	if F != 0 {
		i = i + 16
		D = F
		goto L
	}
	s = h
	goto e
d:
	if r == 0 {
		goto M
	}
	Fn34(m, r, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = Fn1865(m, g)
	a = m.M
	if h != 0 {
		goto K
	}
	r = 8
	goto d
M:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if f == 0 {
		u = k
		goto c
	}
	l = 0
	G = f
O:
	if j == l {
		u = k
		goto c
	}
	Fn435(m, b+48, W+l)
	a = m.M
	H = k + l
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(H))) = al
	I = G + -1
	if I != 0 {
		l = l + 16
		G = I
		goto O
	}
	u = k
	goto c
b:
	if t == 0 {
		goto P
	}
	Fn34(m, t, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = Fn1865(m, j)
	a = m.M
	if k != 0 {
		goto N
	}
	t = 8
	goto b
P:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	goto F
E:
	Fn80(m, 1070412, 43, 1097644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	goto C
B:
	Fn80(m, 1070412, 43, 1097644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	goto z
y:
	Fn80(m, 1070412, 43, 1097644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = Fn1865(m, d)
	a = m.M
	if v == 0 {
		goto t
	}
	if d == 0 {
		z = v
		goto f
	}
	base.MemoryCopy(m, v, ag, d)
	z = v
	goto f
}
func Fn436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, d, e, P, f, t, k, u, Q, v, w, x, l, R, y int32
	var S, z, g, A, c, n, B, C, T, U, o, h, D, E, V, W int32
	var F, X, i, p, j, G, q, r, s, H, I, J, K, L, N, Y int32
	var Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int64
	O = m.G0
	b = O - 64
	m.G0 = b
	if l2 != 0 {
		goto b
	}
	d = Fn1865(m, 360)
	a = m.M
	if d == 0 {
		goto c
	}
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+358)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = e
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+358)))
	if P == e {
		y = e
		goto d
	}
	f = l1
	t = 0
e:
	Fn435(m, b+16, f)
	a = m.M
	Fn435(m, b+32, f+176)
	a = m.M
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+358)))
	if 11 <= uint32(k) {
		goto f
	}
	u = 1
	Q = k + u
	*(*uint16)(unsafe.Add(a, uint32(d)+358)) = uint16(Q)
	v = k << 4
	w = d + v
	aa = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = ab
	x = d + 176 + v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(x))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ad
	l = t + u
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+358)))
	if uint32(l) < uint32(R) {
		f = f + 16
		t = l
		goto e
	}
	y = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
g:
	m.G0 = b + 64
	return
h:
	Fn80(m, 1070412, 43, 1084400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	ai = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	goto a
j:
	Fn92(m, 1096578, 65, 1096692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn92(m, 1096628, 97, 1096676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1632(m, 360, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn80(m, 1070412, 43, 1082848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1632(m, 408, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn92(m, 1096578, 65, 1096612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1632(m, 360, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	z = l2 + -1
	Fn436(m, b+4, S, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn1865(m, 408)
	a = m.M
	if c == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = g
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+358)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = n
	B = A + 1
	if B == n {
		goto m
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+356)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+358)))
	if T == C {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = l1 + 364
	h = l1
	D = 0
	E = U
o:
	Fn435(m, b+16, h)
	a = m.M
	Fn435(m, b+32, h+176)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn436(m, b+52, V, z)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = F
	G = X
q:
	if G != A {
		goto k
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+358)))
	if 11 <= uint32(q) {
		goto j
	}
	r = 1
	s = q + r
	*(*uint16)(unsafe.Add(a, uint32(c)+358)) = uint16(s)
	H = 4
	I = q << (uint(H) % 32)
	J = c + 176 + I
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(J))) = ae
	K = c + I
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c+360+s<<2))) = j
	*(*uint16)(unsafe.Add(a, uint32(j)+356)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(j)+352)) = c
	L = E + W + r
	N = D + r
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+358)))
	if uint32(Y) <= uint32(N) {
		goto i
	}
	o = o + H
	h = h + 16
	D = N
	E = L
	goto o
p:
	i = Fn1865(m, 360)
	a = m.M
	if i == 0 {
		goto l
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+358)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(i)+352)) = p
	j = i
	G = p
	goto q
}
func Fn437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, d, e, K, t, i, j, u, L, v, k, N, w, O, x int32
	var f, y, c, l, z, A, P, Q, n, o, B, C, R, S, D, T int32
	var g, p, h, E, q, r, s, F, G, H, I, U, V int32
	var W, X, Y, Z, aa int64
	J = m.G0
	b = J - 48
	m.G0 = b
	if l2 != 0 {
		goto b
	}
	d = Fn1865(m, 184)
	a = m.M
	if d == 0 {
		goto c
	}
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+182)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = e
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+182)))
	if K == e {
		w = e
		goto d
	}
	t = 0
	i = l1
e:
	Fn435(m, b+16, i)
	a = m.M
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d)+182)))
	if 11 <= uint32(j) {
		goto f
	}
	u = 1
	L = j + u
	*(*uint16)(unsafe.Add(a, uint32(d)+182)) = uint16(L)
	v = d + j<<4
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = X
	k = t + u
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+182)))
	if uint32(k) < uint32(N) {
		t = k
		i = i + 16
		goto e
	}
	w = k
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
g:
	m.G0 = b + 48
	return
h:
	Fn80(m, 1070412, 43, 1084400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	aa = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto a
j:
	Fn92(m, 1096578, 65, 1096692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn92(m, 1096628, 97, 1096676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1632(m, 184, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn80(m, 1070412, 43, 1082848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1632(m, 232, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn92(m, 1096578, 65, 1096612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1632(m, 184, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	x = l2 + -1
	Fn437(m, b+4, O, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn1865(m, 232)
	a = m.M
	if c == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = f
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+182)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l
	z = y + 1
	if z == l {
		goto m
	}
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+180)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+182)))
	if P == A {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = l1
	o = l1 + 188
	B = 0
	C = Q
o:
	Fn435(m, b+16, n)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn437(m, b+36, R, x)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = D
	E = T
q:
	if E != y {
		goto k
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+182)))
	if 11 <= uint32(q) {
		goto j
	}
	r = 1
	s = q + r
	*(*uint16)(unsafe.Add(a, uint32(c)+182)) = uint16(s)
	F = 4
	G = c + q<<(uint(F)%32)
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(c+184+s<<2))) = h
	*(*uint16)(unsafe.Add(a, uint32(h)+180)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = c
	H = C + S + r
	I = B + r
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+182)))
	if uint32(U) <= uint32(I) {
		goto i
	}
	n = n + 16
	o = o + F
	B = I
	C = H
	goto o
p:
	g = Fn1865(m, 184)
	a = m.M
	if g == 0 {
		goto l
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+182)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = p
	h = g
	E = p
	goto q
}
func Fn553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, hq, b, b4, dw, at, b5, aG, dx, dy, al, dz, aH, au, dA, dB int32
	var b6, dC, av, bh, dD, hr, dE, dF, ad, hs, bi, b7, dG, aI, u, v int32
	var dH, b8, A, bj, bk, bl, dI, ht, hu, b9, hv, ca, dJ, dK, hw, bm int32
	var cb, dL, hx, cc, hy, cd, hz, ce, aJ, bn, hA, dM, aK, hB, hC, dN int32
	var hD, dO, H, dP, aL, F, w, dQ, cf, B, bo, bp, bq, dR, hE, hF int32
	var cg, hG, ch, dS, dT, hH, br, ci, dU, hI, cj, hJ, ck, hK, cl, aM int32
	var bs, hL, dV, aN, hM, hN, dW, hO, dX, I, hP, dY, ae, hQ, bt, cm int32
	var aO, bu, dZ, hR, d0, bv, hS, hT, hU, hV, d1, cn, co, cp, J, cq int32
	var d2, d3, d4, d5, bw, d6, hW, hX, hY, hZ, d7, d8, d9, ea, cr, eb int32
	var h0, aP, bx, aQ, af, by, ec, h1, ed, ee, ef, bz, cs, eg, h2, eh int32
	var ei, ct, ej, ek, el, em, en, eo, aw, ep, h3, x, eq, h4, h5, h6 int32
	var h7, h8, bA, er, es, am, h9, ia, ib, ic, id, ie, ig, ih, et, ii int32
	var y, eu, C, aR, ij, s, ev, ew, ik, il, im, in, io, cu, ip, iq int32
	var ir, is, S, it, iu, ex, iv, ey, iw, ix, cv, ax, cw, ez, eA, iy int32
	var eB, T, iz, iA, eC, U, iB, iC, eD, eE, iD, eF, V, cx, eG, aS int32
	var eH, iE, iF, z, eI, l, n, c, d, K, eJ, eK, eL, eM, eN, eO int32
	var eP, iG, iH, iI, eQ, iJ, iK, iL, ay, iM, iN, iO, iP, iQ, iR, iS int32
	var az, iT, iU, iV, D, aT, iW, t, eR, eS, iX, iY, iZ, i0, i1, cy int32
	var i2, i3, i4, i5, W, i6, i7, i8, i9, ja, jb, jc, eT, an, jd, je int32
	var eU, bB, jf, eV, eW, jg, jh, eX, ao, eY, eZ, ji, jj, jk, jl, h int32
	var i, e, f, e0, jm, e1, aA, jn, e2, bC, jo, jp, e3, ap, jq, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, jr, fc, aq, js, aU, aV, bD, fd, cz int32
	var fe, ff, bE, fg, fh, jt, ju, p, jv, jw, jx, jy, fi, jz, aW, jA int32
	var aB, cA, jB, L, cB, fj, fk, fl, fm, bF, fn, jC, jD, jE, jF, fo int32
	var fp, fq, fr, cC, fs, jG, aX, cD, bG, bH, cE, cF, N, cG, ft, fu int32
	var fv, fw, bI, fx, jH, jI, jJ, jK, fy, fz, fA, fB, cH, fC, jL, aY int32
	var fD, bJ, jM, fE, aZ, cI, fF, ag, a0, fG, fH, a1, a2, fI, bK, cJ int32
	var X, cK, fJ, jN, fK, cL, jO, a3, fL, jP, jQ, cM, jR, ah, jS, ai int32
	var cN, a4, fM, fN, fO, jT, fP, a5, G, jU, fQ, fR, jV, fS, jW, cO int32
	var fT, a6, jX, a7, bL, aC, fU, jY, aj, cP, fV, Y, jZ, cQ, fW, j0 int32
	var j1, j2, j3, bM, cR, fX, cS, cT, cU, j4, j5, bN, j6, ar, cV, fY int32
	var j7, fZ, cW, j8, j9, ka, kb, a8, bO, bP, f0, aD, f1, kc, ak, f2 int32
	var Z, kd, cX, f3, ke, kf, kg, kh, bQ, cY, f4, cZ, c0, c1, ki, kj int32
	var f5, aa, f6, c2, c3, c4, c5, kk, f7, f8, kl, f9, ga, as, c6, km int32
	var bR, gb, kn, bS, a9, gc, ko, gd, bT, ge, gf, kp, bU, kq, ab, gg int32
	var gh, kr, gi, c7, ks, ba, gj, kt, ku, gk, gl, kv, kw, gm, bV, kx int32
	var gn, gp, ky, ac, gq, gr, kz, gs, c8, kA, bb, gt, kB, kC, gu, kD int32
	var bc, gv, E, c9, gw, gx, gy, gz, bW, gA, kE, kF, kG, kH, gB, gC int32
	var gD, gE, da, gF, kI, bd, O, db, gG, gH, gI, gJ, bX, gK, kJ, kK int32
	var kL, kM, gL, gM, gN, gO, dc, gP, kN, be, gQ, kO, P, dd, gR, gS int32
	var gT, gU, bY, gV, kP, kQ, kR, kS, gW, gX, gY, gZ, de, g0, kT, bf int32
	var kU, kV, df, kW, kX, kY, Q, q, kZ, k0, g1, R, r, k1, k2, g2 int64
	var g3, g4, g5, bZ, b0, g6, g7, g8, b1, g9, ha, dg, hb, k3, hc, dh int64
	var k4, aE, di, hd, dj, k5, k6, k7, k8, dk, dl, dm, k9, dn, he, hf int64
	var hg, j, o, hh, la, lb, lc, ld, do, dp, dq, le, k, g, dr, b2 int64
	var hi, bg, lf, hj, ds, b3, hk, hl, hm, dt, lg, hn, ho, lh, li, hp int64
	var du, dv int64
	_ = ko
	aF = 0
	hq = m.G0
	b = hq - 432
	m.G0 = b
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b4 < aF {
		goto aq
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	aG = at + dw<<5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 34359738368
	kU = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kU
	kV = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kV
	if dw == b5 {
		c5 = at
		goto K
	}
	dx = b + 104 | 4
	dy = 0
	al = at
	dz = dy
	aH = 8
	au = dy
	dA = aF
	dB = aF
	df = 0
	b6 = aF
	dC = aF
ar:
	av = al + 32
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if bh == -1 {
		c5 = av
		goto K
	}
	dD = dz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dD
	hr = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = hr
	kW = *(*int64)(unsafe.Add(a, uint32(al)+4))
	*(*int64)(unsafe.Add(a, uint32(dx))) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	if bh < 0 {
		goto as
	}
	dE = 21
at:
	switch dE + -12 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	default:
	}
	dZ = b + 104
	hR = m.G0
	d0 = 16
	bv = hR - d0
	m.G0 = bv
	Fn628(m, bv, dZ)
	a = m.M
	hS = Fn1556(m, bv, b+431, 1086056)
	a = m.M
	Fn324(m, dZ)
	a = m.M
	m.G0 = bv + d0
	by = hS
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by
X:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if gp != 0 {
		ky = *(*int32)(unsafe.Add(a, uint32(b)+88))
		Fn1868(m, ky+(gp^-1)<<2&-8)
		a = m.M
	}
	if au == 0 {
		goto ay
	}
	ac = aH
	gq = au
az:
	dv = *(*int64)(unsafe.Add(a, uint32(ac)))
	if dv == -1 {
		goto aA
	}
	if 1 < uint64(dv) {
		goto aB
	}
	gr = 0
aC:
	switch gr {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	case 4:
		goto aG
	}
h:
	gu = gq + -1
	if gu != 0 {
		ac = ac + 136
		gq = gu
		goto az
	}
ay:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if kD == 0 {
		bc = av
		goto Y
	}
	Fn1868(m, aH)
	a = m.M
	bc = av
Y:
	if aG == bc {
		goto aH
	}
	gv = int32(uint32(aG-bc) >> 5)
	E = bc
aI:
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c9 < 0 {
		goto aJ
	}
	gw = 21
aK:
	switch gw {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto aL
	case 14:
		goto aM
	case 17, 19:
		goto aN
	case 20:
		goto aO
	default:
	}
	gx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if gy == 0 {
		goto aP
	}
	gz = gy
	bW = gx
aQ:
	Fn324(m, bW)
	a = m.M
	Fn324(m, bW+16)
	a = m.M
	gA = gz + -1
	if gA != 0 {
		gz = gA
		bW = bW + 32
		goto aQ
	}
aP:
	if c9 == 0 {
		goto l
	}
	bd = gx
s:
	Fn1867(m, bd)
	a = m.M
l:
	O = E + 16
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	if db < 0 {
		goto aR
	}
	gG = 21
aS:
	switch gG {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
	case 12:
		goto aT
	case 14:
		goto aU
	case 17, 19:
		goto aV
	case 20:
		goto aW
	default:
	}
	gH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if gI == 0 {
		goto aX
	}
	gJ = gI
	bX = gH
aY:
	Fn324(m, bX)
	a = m.M
	Fn324(m, bX+16)
	a = m.M
	gK = gJ + -1
	if gK != 0 {
		gJ = gK
		bX = bX + 32
		goto aY
	}
aX:
	if db == 0 {
		goto m
	}
	be = gH
t:
	Fn1867(m, be)
	a = m.M
m:
	gQ = gv + -1
	if gQ != 0 {
		gv = gQ
		E = E + 32
		goto aI
	}
aH:
	if b4 != 0 {
		Fn1868(m, at)
		a = m.M
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if kO == -1 {
		goto e
	}
	P = b + 32
	dd = *(*int32)(unsafe.Add(a, uint32(P)))
	if dd < 0 {
		goto aZ
	}
	gR = 21
a0:
	switch gR {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto a1
	case 14:
		goto a2
	case 17, 19:
		goto a3
	case 20:
		goto a4
	default:
	}
	gS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if gT == 0 {
		goto a5
	}
	gU = gT
	bY = gS
a6:
	Fn324(m, bY)
	a = m.M
	Fn324(m, bY+16)
	a = m.M
	gV = gU + -1
	if gV != 0 {
		gU = gV
		bY = bY + 32
		goto a6
	}
a5:
	if dd == 0 {
		goto e
	}
	bf = gS
u:
	Fn1867(m, bf)
	a = m.M
e:
	m.G0 = b + 432
	return
Z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gn
	if aQ == 0 {
		goto X
	}
	Fn1868(m, af)
	a = m.M
	goto X
aq:
	kw = m.G0
	gm = 16
	bV = kw - gm
	m.G0 = bV
	Fn628(m, bV, l1)
	a = m.M
	kx = Fn1556(m, bV, b+431, 1086912)
	a = m.M
	Fn324(m, l1)
	a = m.M
	m.G0 = bV + gm
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kx
	goto e
a7:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gl == 0 {
		goto a8
	}
	Fn34(m, gl, kv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = kk
	lh = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = li
	hp = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hp
	f7 = base.I32_wrap_i64(hp)
	if f7 == -1 {
		bc = c5
		goto Y
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = b + 32
	c6 = 0
	km = m.G0
	bR = km - 16
	m.G0 = bR
	gb = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if gb == c6 {
		bU = c6
		goto aa
	}
	kn = *(*int32)(unsafe.Add(a, uint32(as)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(as)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(as)+20))
	gc = int32(uint32(bS-a9) >> 5)
	ko = base.B2i32(bS == a9)
	if bS == a9 {
		goto a9
	}
	gd = gc
	bT = a9
ba:
	Fn324(m, bT)
	a = m.M
	Fn324(m, bT+16)
	a = m.M
	ge = gd + -1
	if ge != 0 {
		gd = ge
		bT = bT + 32
		goto ba
	}
a9:
	if kn == 0 {
		goto bb
	}
	Fn1867(m, gb)
	a = m.M
bb:
	if bS == a9 {
		bU = c6
		goto aa
	}
	gf = *(*int32)(unsafe.Add(a, uint32(as)+32))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = gf
	kp = Fn460(m, gf+gc, bR+12, 1093576)
	a = m.M
	bU = kp
aa:
	kq = *(*int32)(unsafe.Add(a, uint32(as)))
	if kq == -1 {
		goto bc
	}
	Fn324(m, as)
	a = m.M
bc:
	m.G0 = bR + 16
	if bU == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU
	if f8 != 0 {
		Fn1868(m, kl+(f8^-1)<<2&-8)
		a = m.M
	}
	if f9 == 0 {
		goto bd
	}
	ab = ga
	gg = f9
be:
	du = *(*int64)(unsafe.Add(a, uint32(ab)))
	if du == -1 {
		goto bf
	}
	if 1 < uint64(du) {
		goto bg
	}
	gh = 0
bh:
	switch gh {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	default:
	case 4:
		goto bl
	}
i:
	gk = gg + -1
	if gk != 0 {
		ab = ab + 136
		gg = gk
		goto be
	}
bd:
	if f7 == 0 {
		goto e
	}
	Fn1868(m, ga)
	a = m.M
	goto e
bm:
	c5 = aG
	goto K
bn:
	switch bx {
	case 0:
		aw = 0
		goto n
	case 1:
		goto bo
	default:
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ed = h1
bp:
	ee = base.B2i32(ed&255 == 43)
	ef = af + ee
	bz = bx - ee
	if uint32(bz) < 17 {
		goto bq
	}
	ct = ef
	ej = bz
	bZ = 0
br:
	ek = b + 16
	b0 = 0
	g6 = 10
	g7 = bZ & 4294967295
	g8 = g6 * g7
	b1 = 32
	g9 = b0 * g7
	ha = int64(uint64(bZ) >> (uint(b1) % 64))
	dg = g9 + g6*ha
	hb = g8 + dg<<(uint(b1)%64)
	*(*int64)(unsafe.Add(a, uint32(ek))) = hb
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = b0*ha + (base.I64_extend_i32_u(base.B2i32(uint64(dg) < uint64(g9)))<<(uint(b1)%64) | int64(uint64(dg)>>(uint(b1)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(hb) < uint64(g8))) + (b0*bZ + b0)
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if k3 != 0 {
		goto bs
	}
	em = el + -48
	if uint32(em) < 10 {
		goto bt
	}
	aw = 1
n:
	ep = 0
	h3 = m.G0
	x = h3 - 48
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ep
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(x)+36)) = 1610612768
	eq = aw & 255
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[6]))))
	h5 = *(*int32)(unsafe.Add(a, uint32(eq<<2)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = x + 16
	h6 = Fn117(m, x+28, h5, h4)
	a = m.M
	if h6 == ep {
		goto bu
	}
	Fn131(m, 1098632, 55, x+47, 1091996, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if uint32(aQ) < 4294967294 {
		goto bn
	}
	by = af
	goto L
N:
	J = b + 104
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if cq < 0 {
		goto bv
	}
	d2 = 21
bw:
	switch d2 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
	case 12:
		goto bx
	case 14:
		goto by
	case 17, 19:
		goto bz
	case 20:
		goto bA
	default:
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if d4 == 0 {
		goto bB
	}
	d5 = d4
	bw = d3
bC:
	Fn324(m, bw)
	a = m.M
	Fn324(m, bw+16)
	a = m.M
	d6 = d5 + -1
	if d6 != 0 {
		d5 = d6
		bw = bw + 32
		goto bC
	}
bB:
	if cq == 0 {
		goto o
	}
	aP = d3
v:
	Fn1867(m, aP)
	a = m.M
o:
	bx = cn
	aQ = co
	af = cp
	goto M
ab:
	d1 = 0
	cn = d1
	co = d1
	cp = 1
	goto N
au:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = hT
	aQ = hV
	af = hU
	goto M
w:
	cn = aO
	co = aO
	cp = bu
	goto N
ax:
	aL = b + 288
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto ac
	}
	dQ = w + -7
	if uint32(w) < uint32(dQ) {
		goto bD
	}
	cf = dQ
bE:
	B = 0
bF:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(F+B))))
	bp = base.I32_extend8_s(bo)
	if bp < 0 {
		goto bG
	}
	if ((F+3)&-4-F-B)&3 != 0 {
		goto bH
	}
	if uint32(cf) <= uint32(B) {
		aM = B
		goto ad
	}
	bq = B
bI:
	dR = F + bq
	hE = *(*int32)(unsafe.Add(a, uint32(dR+4)))
	hF = *(*int32)(unsafe.Add(a, uint32(dR)))
	if (hE|hF)&-2139062144 != 0 {
		aM = bq
		goto ad
	}
	cg = bq + 8
	if uint32(cg) < uint32(cf) {
		bq = cg
		goto bI
	}
	aM = cg
ad:
	if uint32(w) <= uint32(aM) {
		aN = aM
		goto x
	}
	bs = aM
bJ:
	hL = int32(*(*int8)(unsafe.Add(a, uint32(F+bs))))
	if hL < 0 {
		aN = bs
		goto x
	}
	dV = bs + 1
	if w != dV {
		bs = dV
		goto bJ
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
bK:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hM != 1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = F
	hN = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(hN)
	dW = b + 304
	hO = m.G0
	dX = 48
	I = hO - dX
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 1086056
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b + 431
	k1 = *(*int64)(unsafe.Add(a, uint32(dW)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = k2
	g2 = 32
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(g2)%64) | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(g2)%64) | base.I64_extend_i32_u(I+16)
	hP = Fn1553(m, 1049406, I+32)
	a = m.M
	m.G0 = I + dX
	cn = w
	co = -1
	cp = hP
	goto N
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aI = b + 304
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto ae
	}
	dH = v + -7
	if uint32(v) < uint32(dH) {
		goto bM
	}
	b8 = dH
bN:
	A = 0
bO:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u+A))))
	bk = base.I32_extend8_s(bj)
	if bk < 0 {
		goto bP
	}
	if ((u+3)&-4-u-A)&3 != 0 {
		goto bQ
	}
	if uint32(b8) <= uint32(A) {
		aJ = A
		goto af
	}
	bl = A
bR:
	dI = u + bl
	ht = *(*int32)(unsafe.Add(a, uint32(dI+4)))
	hu = *(*int32)(unsafe.Add(a, uint32(dI)))
	if (ht|hu)&-2139062144 != 0 {
		aJ = bl
		goto af
	}
	b9 = bl + 8
	if uint32(b9) < uint32(b8) {
		bl = b9
		goto bR
	}
	aJ = b9
af:
	if uint32(v) <= uint32(aJ) {
		aK = aJ
		goto y
	}
	bn = aJ
bS:
	hA = int32(*(*int8)(unsafe.Add(a, uint32(u+bn))))
	if hA < 0 {
		aK = bn
		goto y
	}
	dM = bn + 1
	if v != dM {
		bn = dM
		goto bS
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
bT:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if hB != 1 {
		bx = v
		aQ = dG
		af = u
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = u
	hC = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(hC)
	dN = b + 304
	hD = m.G0
	dO = 48
	H = hD - dO
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 1086056
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b + 431
	kZ = *(*int64)(unsafe.Add(a, uint32(dN)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = k0
	g1 = 32
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(g1)%64) | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(g1)%64) | base.I64_extend_i32_u(H+16)
	dP = Fn1553(m, 1049406, H+32)
	a = m.M
	m.G0 = H + dO
	if dG == 0 {
		by = dP
		goto L
	}
	Fn1868(m, u)
	a = m.M
	by = dP
	goto L
av:
	dF = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad < dF {
		b7 = dF
		goto bU
	}
	if ad == 0 {
		goto ab
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bi = Fn1865(m, ad)
	a = m.M
	if bi != 0 {
		goto bV
	}
	b7 = 1
bU:
	if b7 == 0 {
		goto bW
	}
	Fn34(m, b7, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dE = bh ^ -2147483648
	goto at
bV:
	if ad == 0 {
		aO = ad
		bu = bi
		goto w
	}
	base.MemoryCopy(m, bi, hs, ad)
	aO = ad
	bu = bi
	goto w
bW:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	b8 = 0
	goto bN
y:
	if uint32(aK) < uint32(v) {
		A = aK
		goto bO
	}
	goto ae
bQ:
	aK = A + 1
	goto y
bP:
	Q = 1103806595072
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[8]))))
	switch hv + -2 {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2:
		goto bZ
	default:
		q = Q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(aI)+4)) = q | base.I64_extend_i32_u(A)
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	goto bT
O:
	aK = ce + 1
	goto y
z:
	cd = A + 2
	if uint32(v) <= uint32(cd) {
		q = 0
		goto b
	}
	hz = int32(*(*int8)(unsafe.Add(a, uint32(u+cd))))
	if hz <= -65 {
		ce = cd
		goto O
	}
	q = 2203318222848
	goto b
b0:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(u+dK))))
	switch bj + -240 {
	case 0:
		goto b1
	default:
	case 4:
		goto b2
	}
	if 2 < uint32((bk+15)&255) {
		q = Q
		goto b
	}
	if cb < -64 {
		goto P
	}
	q = Q
	goto b
b3:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(u+dJ))))
	switch bj + -224 {
	case 0:
		goto b4
	default:
	case 13:
		goto b5
	}
	if uint32((bk+31)&255) < 12 {
		goto b6
	}
	if bk&-2 != -18 {
		q = Q
		goto b
	}
	if bm < -64 {
		goto z
	}
	q = Q
	goto b
b7:
	hw = int32(*(*int8)(unsafe.Add(a, uint32(u+ca))))
	if -65 < hw {
		q = Q
		goto b
	}
	ce = ca
	goto O
bZ:
	dK = A + 1
	if uint32(dK) < uint32(v) {
		goto b0
	}
	q = 0
	goto b
bY:
	dJ = A + 1
	if uint32(dJ) < uint32(v) {
		goto b3
	}
	q = 0
	goto b
bX:
	ca = A + 1
	if uint32(ca) < uint32(v) {
		goto b7
	}
	q = 0
	goto b
b5:
	if -97 < bm {
		q = Q
		goto b
	}
	goto z
b4:
	if bm&-32 == -96 {
		goto z
	}
	q = Q
	goto b
b6:
	if bm < -64 {
		goto z
	}
	q = Q
	goto b
P:
	dL = A + 2
	if uint32(dL) < uint32(v) {
		goto b8
	}
	q = 0
	goto b
b2:
	if -113 < cb {
		q = Q
		goto b
	}
	goto P
b1:
	if uint32((cb+112)&255) < 48 {
		goto P
	}
	q = Q
	goto b
b8:
	hx = int32(*(*int8)(unsafe.Add(a, uint32(u+dL))))
	if !(hx <= -65) {
		q = 2203318222848
		goto b
	}
	cc = A + 3
	if uint32(v) <= uint32(cc) {
		q = 0
		goto b
	}
	hy = int32(*(*int8)(unsafe.Add(a, uint32(u+cc))))
	if hy < -64 {
		ce = cc
		goto O
	}
	q = 3302829850624
	goto b
bD:
	cf = 0
	goto bE
x:
	if uint32(aN) < uint32(w) {
		B = aN
		goto bF
	}
	goto ac
bH:
	aN = B + 1
	goto x
bG:
	R = 1103806595072
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[8]))))
	switch hG + -2 {
	case 0:
		goto b9
	case 1:
		goto ca
	case 2:
		goto cb
	default:
		r = R
	}
c:
	*(*int64)(unsafe.Add(a, uint32(aL)+4)) = r | base.I64_extend_i32_u(B)
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	goto bK
Q:
	aN = cl + 1
	goto x
A:
	ck = B + 2
	if uint32(w) <= uint32(ck) {
		r = 0
		goto c
	}
	hK = int32(*(*int8)(unsafe.Add(a, uint32(F+ck))))
	if hK <= -65 {
		cl = ck
		goto Q
	}
	r = 2203318222848
	goto c
cc:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(F+dT))))
	switch bo + -240 {
	case 0:
		goto cd
	default:
	case 4:
		goto ce
	}
	if 2 < uint32((bp+15)&255) {
		r = R
		goto c
	}
	if ci < -64 {
		goto R
	}
	r = R
	goto c
cf:
	br = int32(*(*int8)(unsafe.Add(a, uint32(F+dS))))
	switch bo + -224 {
	case 0:
		goto cg
	default:
	case 13:
		goto ch
	}
	if uint32((bp+31)&255) < 12 {
		goto ci
	}
	if bp&-2 != -18 {
		r = R
		goto c
	}
	if br < -64 {
		goto A
	}
	r = R
	goto c
cj:
	hH = int32(*(*int8)(unsafe.Add(a, uint32(F+ch))))
	if -65 < hH {
		r = R
		goto c
	}
	cl = ch
	goto Q
cb:
	dT = B + 1
	if uint32(dT) < uint32(w) {
		goto cc
	}
	r = 0
	goto c
ca:
	dS = B + 1
	if uint32(dS) < uint32(w) {
		goto cf
	}
	r = 0
	goto c
b9:
	ch = B + 1
	if uint32(ch) < uint32(w) {
		goto cj
	}
	r = 0
	goto c
ch:
	if -97 < br {
		r = R
		goto c
	}
	goto A
cg:
	if br&-32 == -96 {
		goto A
	}
	r = R
	goto c
ci:
	if br < -64 {
		goto A
	}
	r = R
	goto c
R:
	dU = B + 2
	if uint32(dU) < uint32(w) {
		goto ck
	}
	r = 0
	goto c
ce:
	if -113 < ci {
		r = R
		goto c
	}
	goto R
cd:
	if uint32((ci+112)&255) < 48 {
		goto R
	}
	r = R
	goto c
ck:
	hI = int32(*(*int8)(unsafe.Add(a, uint32(F+dU))))
	if !(hI <= -65) {
		r = 2203318222848
		goto c
	}
	cj = B + 3
	if uint32(w) <= uint32(cj) {
		r = 0
		goto c
	}
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(F+cj))))
	if hJ < -64 {
		cl = cj
		goto Q
	}
	r = 3302829850624
	goto c
bL:
	dY = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ae < dY {
		cm = dY
		goto cl
	}
	if ae == 0 {
		goto ab
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bt = Fn1865(m, ae)
	a = m.M
	if bt != 0 {
		goto cm
	}
	cm = 1
cl:
	if cm == 0 {
		goto cn
	}
	Fn34(m, cm, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	if ae == 0 {
		aO = ae
		bu = bt
		goto w
	}
	base.MemoryCopy(m, bt, hQ, ae)
	aO = ae
	bu = bt
	goto w
cn:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if d9 == 0 {
		goto co
	}
	ea = d9
	cr = d8
cp:
	Fn324(m, cr)
	a = m.M
	eb = ea + -1
	if eb != 0 {
		ea = eb
		cr = cr + 16
		goto cp
	}
co:
	h0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if h0 == 0 {
		goto o
	}
	aP = d8
	goto v
bz:
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn324(m, d7)
	a = m.M
	aP = d7
	goto v
by:
	hY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if hY == 0 {
		goto o
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aP = hZ
	goto v
bx:
	hW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if hW == 0 {
		goto o
	}
	hX = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aP = hX
	goto v
bv:
	d2 = cq ^ -2147483648
	goto bw
S:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	er = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = er
	if bA == er {
		goto cq
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+40))
	es = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = di
	Fn469(m, b+304, b+288)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+312))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+304))
	if hd == -1 {
		goto cr
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+316))
	base.MemoryCopy(m, b+104, b+332, int32(92))
	cD = am
	dr = hd
	bG = h9
	bH = ia
	cE = ib
	cF = ic
cs:
	N = b + 288
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if cG < 0 {
		goto ct
	}
	ft = 21
cu:
	switch ft {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto p
	case 12:
		goto cv
	case 14:
		goto cw
	case 17, 19:
		goto cx
	case 20:
		goto cy
	default:
	}
	fu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if fv == 0 {
		goto cz
	}
	fw = fv
	bI = fu
cA:
	Fn324(m, bI)
	a = m.M
	Fn324(m, bI+16)
	a = m.M
	fx = fw + -1
	if fx != 0 {
		fw = fx
		bI = bI + 32
		goto cA
	}
cz:
	if cG == 0 {
		goto p
	}
	aY = fu
B:
	Fn1867(m, aY)
	a = m.M
p:
	base.MemoryCopy(m, b+196, b+104, int32(92))
	fD = 656542357
	bJ = (base.I32_rotl(base.I32_wrap_i64(aE)*fD, int32(5)) ^ base.I32_wrap_i64(int64(uint64(aE)>>32))) * fD
	jM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jM != 0 {
		goto cB
	}
	fE = 1
	Fn295(m, b+8, b+88, fE, aH, au, fE)
	a = m.M
cB:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cI = int32(uint32(bJ) >> 25)
	fF = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a0 = aZ & bJ
	fG = fF
	fH = fF
	a1 = dC
cC:
	b2 = *(*int64)(unsafe.Add(a, uint32(ag+a0)))
	hi = b2 ^ base.I64_extend_i32_u(cI)*72340172838076673
	bg = (hi ^ -1) & (hi + -72340172838076673) & -9187201950435737472
cD:
	if bg == 0 {
		goto cE
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ag-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bg)))>>3)+a0)&aZ<<2+-4)))
	if uint32(au) <= uint32(a2) {
		goto cF
	}
	fI = a2 * 136
	lf = *(*int64)(unsafe.Add(a, uint32(aH+fI)+120))
	if aE != lf {
		bg = (bg + -1) & bg
		goto cD
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(bK) <= uint32(a2) {
		goto cG
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = cJ + fI
	hj = *(*int64)(unsafe.Add(a, uint32(X)))
	base.MemoryCopy(m, b+312, X+8, int32(112))
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = bG
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(X))) = dr
	base.MemoryCopy(m, X+28, b+196, int32(92))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hj
	if hj == -2 {
		c2 = cJ
		c3 = bK
		c4 = a1
		goto ag
	}
	cK = b + 304
	ds = *(*int64)(unsafe.Add(a, uint32(cK)))
	if ds == -1 {
		goto cH
	}
	if 1 < uint64(ds) {
		goto cI
	}
	fJ = 0
cJ:
	switch fJ {
	case 0:
		goto cK
	case 1:
		goto cL
	case 2:
		goto cM
	default:
	case 4:
		goto cN
	}
j:
	c2 = cJ
	c3 = bK
	c4 = a1
ag:
	if aQ != 0 {
		Fn1868(m, af)
		a = m.M
	}
	if av != aG {
		al = av
		dz = dD
		aH = c2
		au = c3
		dA = bG
		dB = bH
		df = b2
		b6 = bJ
		dC = c4
		goto ar
	}
	goto bm
bo:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	switch ec + -43 {
	case 0, 2:
		aw = 1
		goto n
	default:
		ed = ec
		goto bp
	}
bq:
	g3 = 0
	if bz == 0 {
		aE = g3
		goto S
	}
	cs = ef
	eg = bz
	g4 = g3
cO:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	eh = h2 + -48
	if !(uint32(eh) <= 9) {
		aw = 1
		goto n
	}
	g5 = g4*10 + base.I64_extend_i32_u(eh)
	ei = eg + -1
	if ei != 0 {
		cs = cs + 1
		eg = ei
		g4 = g5
		goto cO
	}
	aE = g5
	goto S
bs:
	if uint32((el+-48)&255) < 10 {
		goto cP
	}
	eo = 1
cQ:
	aw = eo
	goto n
cR:
	aw = 2
	goto n
bt:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dh = hc + base.I64_extend_i32_u(em)
	if uint64(dh) < uint64(hc) {
		goto cR
	}
	en = ej + -1
	if en == 0 {
		aE = dh
		goto S
	}
	ct = ct + 1
	ej = en
	bZ = dh
	goto br
cP:
	eo = 2
	goto cQ
cS:
	gn = h8
	goto Z
bu:
	h7 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h7
	k4 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = k4
	h8 = Fn1554(m, x)
	a = m.M
	m.G0 = x + 48
	goto cS
d:
	jv = *(*int32)(unsafe.Add(a, uint32(p)))
	switch jv {
	case 0:
		goto cT
	case 1:
		goto cU
	default:
	}
C:
	Fn1868(m, p)
	a = m.M
	aW = 64
	jA = m.G0
	aB = jA - 16
	m.G0 = aB
	cA = Fn1864(m, aW)
	a = m.M
	if cA == 0 {
		goto cV
	}
	base.MemoryCopy(m, cA, int32(1084441), aW)
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aW
	jB = Fn1554(m, aB+4)
	a = m.M
	m.G0 = aB + 16
	L = b + 288
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if cB < 0 {
		goto cW
	}
	fj = 21
cX:
	switch fj {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto q
	case 12:
		goto cY
	case 14:
		goto cZ
	case 17, 19:
		goto c0
	case 20:
		goto c1
	default:
	}
	fk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if fl == 0 {
		goto c2
	}
	fm = fl
	bF = fk
c3:
	Fn324(m, bF)
	a = m.M
	Fn324(m, bF+16)
	a = m.M
	fn = fm + -1
	if fn != 0 {
		fm = fn
		bF = bF + 32
		goto c3
	}
c2:
	if cB == 0 {
		goto q
	}
	aX = fk
D:
	Fn1867(m, aX)
	a = m.M
q:
	gn = jB
	goto Z
ah:
	bE = ff<<8 | fe&252
	fg = bE + 12
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh + -1
	if fh != 0 {
		p = cz
		goto d
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bE)))
	if jt != 0 {
		ju = *(*int32)(unsafe.Add(a, uint32(bE+4)))
		Fn1868(m, ju)
		a = m.M
	}
	Fn1868(m, bE)
	a = m.M
	p = cz
	goto d
E:
	fd = 3
	if aV&fd != fd {
		p = aU
		goto d
	}
	cz = aU
	fe = aV
	ff = bD
	goto ah
ai:
	jr = m.G0
	fc = 16
	aq = jr - fc
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1084510
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(aq)
	js = Fn629(m, 1060390, aq+8)
	a = m.M
	m.G0 = aq + fc
	aU = js
	aV = fa
	bD = fb
	goto E
aj:
	cD = e5
	dr = -1
	bG = e6
	bH = e7
	cE = e4<<8 | e9&255
	cF = e8
	goto cs
c4:
	if base.I32_wrap_i64(k)&1 == 0 {
		fa = e
		fb = f
		goto ai
	}
	if e&255 != 0 {
		goto c5
	}
	jp = m.G0
	e3 = 16
	ap = jp - e3
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1084512
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(ap)
	jq = Fn629(m, 1060390, ap+8)
	a = m.M
	m.G0 = ap + e3
	p = jq
	goto d
c6:
	if ez == 0 {
		p = ey
		goto d
	}
	e4 = int32(uint32(ax) >> 8)
	e5 = ey
	e6 = base.I32_wrap_i64(int64(uint64(dn) >> 32))
	e7 = base.I32_wrap_i64(dn)
	e8 = iv
	e9 = ax
	goto aj
c7:
	jn = m.G0
	e2 = 16
	bC = jn - e2
	m.G0 = bC
	Fn628(m, bC, b+288)
	a = m.M
	jo = Fn1556(m, bC, b+431, 1087160)
	a = m.M
	m.G0 = bC + e2
	p = jo
	goto d
cq:
	jm = m.G0
	e1 = 16
	aA = jm - e1
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1085996
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = base.I64_extend_i32_u(e1)<<32 | base.I64_extend_i32_u(aA)
	Fn92(m, 1050220, aA+8, 1086040)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	id = *(*int32)(unsafe.Add(a, uint32(am)))
	switch id {
	case 0:
		goto c8
	case 1:
		goto c9
	default:
	}
F:
	y = base.I32_wrap_i64(di)
	Fn1868(m, am)
	a = m.M
	if bA < 0 {
		goto da
	}
	eu = 21
db:
	switch eu + -20 {
	case 0:
		goto dc
	case 1:
		goto dd
	default:
		goto c7
	}
c9:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if ih != 3 {
		goto F
	}
	et = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(et)+12))
	m.T0[ii].(func(*base.Module, int32))(m, et)
	a = m.M
	goto F
c8:
	ie = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if ie == 0 {
		goto F
	}
	ig = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Fn1868(m, ig)
	a = m.M
	goto F
dd:
	if y != 0 {
		goto de
	}
	fa = 0
	fb = b6
	goto ai
dc:
	dj = int64(uint64(di) >> 32)
	if dj == 0 {
		goto df
	}
	C = b + 304
	aR = 0
	ij = m.G0
	s = ij - 32
	m.G0 = s
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if ev < aR {
		goto dg
	}
	ew = 21
dh:
	switch ew + -1 {
	case 0:
		goto di
	case 1:
		goto dj
	case 2:
		goto dk
	case 3:
		goto dl
	case 4:
		goto dm
	case 5:
		goto dn
	case 6:
		goto do
	case 7:
		goto dp
	default:
	}
	ik = Fn623(m, y, s+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ik
	S = 1
f:
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	m.G0 = s + 32
	it = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if it != 1 {
		goto dq
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+308))
	p = iu
	goto d
da:
	eu = bA ^ -2147483648
	goto db
dr:
	eD = y + base.I32_wrap_i64(dj)<<4
	if eD == cv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cw
	eE = 4
	iD = m.G0
	eF = 32
	V = iD - eF
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 1096492
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b + 304
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = int32(uint32(eD-cv)>>(uint(eE)%32)) + cw
	hg = 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(hg)%64) | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(hg)%64) | base.I64_extend_i32_u(V+eE)
	cx = Fn629(m, 1049375, V+16)
	a = m.M
	m.G0 = V + eF
	eG = 3
	if ax&eG != eG {
		p = cx
		goto d
	}
	aS = ax & -4
	eH = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = eH + -1
	if eH != 0 {
		p = cx
		goto d
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if iE != 0 {
		iF = *(*int32)(unsafe.Add(a, uint32(aS+4)))
		Fn1868(m, iF)
		a = m.M
	}
	Fn1868(m, aS)
	a = m.M
	p = cx
	goto d
ds:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	p = iC
	goto d
df:
	iA = m.G0
	eC = 32
	U = iA - eC
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 1085936
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	hf = 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(hf)%64) | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(hf)%64) | base.I64_extend_i32_u(U+4)
	iB = Fn629(m, 1049375, U+16)
	a = m.M
	m.G0 = U + eC
	p = iB
	goto d
G:
	S = 0
	goto f
dp:
	dm = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if -1 < dm {
		goto dt
	}
	ir = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(ir)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dm
	is = Fn1573(m, s+8, s+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = is
	S = 1
	goto f
do:
	cu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if -1 < cu {
		goto du
	}
	ip = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(ip)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_s(cu)
	iq = Fn1573(m, s+8, s+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = iq
	S = 1
	goto f
dn:
	dl = int64(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if -1 < dl {
		goto dv
	}
	in = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(in)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dl
	io = Fn1573(m, s+8, s+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = io
	S = 1
	goto f
dm:
	dk = int64(*(*int8)(unsafe.Add(a, uint32(y)+4)))
	if -1 < dk {
		goto dw
	}
	il = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(il)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dk
	im = Fn1573(m, s+8, s+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = im
	S = 1
	goto f
dl:
	k8 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = k8
	S = aR
	goto f
dk:
	k7 = int64(*(*uint32)(unsafe.Add(a, uint32(y)+4)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = k7
	S = aR
	goto f
dj:
	k6 = int64(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = k6
	S = aR
	goto f
di:
	k5 = int64(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = k5
	S = aR
	goto f
dg:
	ew = ev ^ -2147483648
	goto dh
dw:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = dk
	goto G
dv:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = dl
	goto G
du:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(cu)
	goto G
dt:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = dm
	goto G
dq:
	ex = y + 16
	iv = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dj != 1 {
		goto dx
	}
	cv = ex
	ax = 0
	cw = 1
	dn = df
dy:
	ez = ax & 255
	if ez != 0 {
		goto dr
	}
	eA = 1
	iy = m.G0
	eB = 32
	T = iy - eB
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 1085936
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = eA
	he = 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(he)%64) | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = base.I64_extend_i32_u(eA)<<(uint(he)%64) | base.I64_extend_i32_u(T+4)
	iz = Fn629(m, 1049375, T+16)
	a = m.M
	m.G0 = T + eB
	p = iz
	goto d
dx:
	Fn622(m, b+304, ex)
	a = m.M
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if iw == 0 {
		goto ds
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+308))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+304))
	cv = y + 32
	ax = ix
	cw = 2
	dn = k9
	goto dy
de:
	z = es
	eI = y << 5
	j = 0
	l = dA
	n = dB
	c = 0
	o = df
	d = b6
dz:
	K = z + 16
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if eJ < 0 {
		goto dA
	}
	eK = 21
dB:
	switch eK + -1 {
	case 0:
		goto dC
	default:
	case 3:
		goto dD
	case 11:
		goto dE
	case 12:
		goto dF
	case 13:
		goto dG
	case 14:
		goto dH
	}
	je = m.G0
	eU = 16
	bB = je - eU
	m.G0 = bB
	Fn628(m, bB, z)
	a = m.M
	jf = Fn1556(m, bB, b+431, 1087512)
	a = m.M
	m.G0 = bB + eU
	aU = jf
	aV = c
	bD = d
	goto E
a:
	e0 = eI + -32
	if e0 == 0 {
		goto c4
	}
	z = z + 32
	eI = e0
	j = k
	l = h
	n = i
	c = e
	o = g
	d = f
	goto dz
r:
	if c&255 != 0 {
		goto dI
	}
	Fn622(m, b+304, K)
	a = m.M
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if eW != 0 {
		goto dJ
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+308))
	p = jg
	goto d
ak:
	if eV == 2 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	goto r
dK:
	le = *(*int64)(unsafe.Add(a, uint32(b)+312))
	k = 1
	h = l
	i = n
	e = c
	g = le
	f = d
	goto a
dL:
	jc = m.G0
	eT = 16
	an = jc - eT
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(an))) = 1084510
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(an)
	jd = Fn629(m, 1060410, an+8)
	a = m.M
	m.G0 = an + eT
	aU = jd
	aV = c
	bD = d
	goto E
dM:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if i8 != 110 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if i9 != 97 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(az)+2)))
	if ja != 109 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(az)+3)))
	if jb != 101 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	goto r
k:
	if j == 1 {
		goto dL
	}
	D = b + 304
	aT = 0
	iW = m.G0
	t = iW - 32
	m.G0 = t
	eR = *(*int32)(unsafe.Add(a, uint32(K)))
	if eR < aT {
		goto dN
	}
	eS = 21
dO:
	switch eS + -1 {
	case 0:
		goto dP
	case 1:
		goto dQ
	case 2:
		goto dR
	case 3:
		goto dS
	case 4:
		goto dT
	case 5:
		goto dU
	case 6:
		goto dV
	case 7:
		goto dW
	default:
	}
	iX = Fn623(m, K, t+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = iX
	W = 1
g:
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	m.G0 = t + 32
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if i6 == 0 {
		goto dK
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aU = i7
	aV = c
	bD = d
	goto E
dH:
	az = *(*int32)(unsafe.Add(a, uint32(z+4)))
	iT = *(*int32)(unsafe.Add(a, uint32(z+8)))
	switch iT + -2 {
	case 0:
		goto dX
	default:
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	case 2:
		goto dM
	}
dG:
	ay = *(*int32)(unsafe.Add(a, uint32(z+8)))
	iM = *(*int32)(unsafe.Add(a, uint32(z+12)))
	switch iM + -2 {
	case 0:
		goto dY
	default:
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	case 2:
		goto dZ
	}
dF:
	eQ = *(*int32)(unsafe.Add(a, uint32(z+4)))
	iJ = *(*int32)(unsafe.Add(a, uint32(z+8)))
	switch iJ + -2 {
	case 0:
		goto d0
	default:
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	case 2:
		goto d1
	}
dE:
	eP = *(*int32)(unsafe.Add(a, uint32(z+8)))
	iG = *(*int32)(unsafe.Add(a, uint32(z+12)))
	switch iG + -2 {
	case 0:
		goto d2
	default:
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	case 2:
		goto d3
	}
dD:
	hh = *(*int64)(unsafe.Add(a, uint32(z+8)))
	if hh == 0 {
		goto k
	}
	if hh == 1 {
		goto d4
	}
	eO = 2
d5:
	eV = eO
	goto ak
dC:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(z+4))))
	if eL == 0 {
		goto k
	}
	eM = 1
	if eL == eM {
		goto d6
	}
	eN = 2
d7:
	eV = eN
	goto ak
dA:
	eK = eJ ^ -2147483648
	goto dB
d6:
	eN = eM
	goto d7
d4:
	eO = 1
	goto d5
d3:
	iI = *(*int32)(unsafe.Add(a, uint32(eP)))
	if iI == 1701667182 {
		goto r
	}
	k = j
	h = l
	i = n
	e = c
	g = o
	f = d
	goto a
d2:
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(eP))))
	if iH == 25705 {
		goto k
	}
	k = j
	h = l
	i = n
	e = c
	g = o
	f = d
	goto a
d1:
	iL = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if iL == 1701667182 {
		goto r
	}
	k = j
	h = l
	i = n
	e = c
	g = o
	f = d
	goto a
d0:
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	if iK == 25705 {
		goto k
	}
	k = j
	h = l
	i = n
	e = c
	g = o
	f = d
	goto a
dZ:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if iP != 110 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if iQ != 97 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if iR != 109 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	if iS == 101 {
		goto r
	}
	k = j
	h = l
	i = n
	e = c
	g = o
	f = d
	goto a
dY:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if iN != 105 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if iO == 100 {
		goto k
	}
	k = j
	h = l
	i = n
	e = c
	g = o
	f = d
	goto a
dX:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if iU != 105 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if iV != 100 {
		k = j
		h = l
		i = n
		e = c
		g = o
		f = d
		goto a
	}
	goto k
H:
	W = 0
	goto g
dW:
	dq = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if -1 < dq {
		goto d8
	}
	i4 = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(i4)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dq
	i5 = Fn1573(m, t+8, t+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i5
	W = 1
	goto g
dV:
	cy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if -1 < cy {
		goto d9
	}
	i2 = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(i2)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_s(cy)
	i3 = Fn1573(m, t+8, t+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i3
	W = 1
	goto g
dU:
	dp = int64(*(*int16)(unsafe.Add(a, uint32(K)+4)))
	if -1 < dp {
		goto ea
	}
	i0 = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(i0)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dp
	i1 = Fn1573(m, t+8, t+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i1
	W = 1
	goto g
dT:
	do = int64(*(*int8)(unsafe.Add(a, uint32(K)+4)))
	if -1 < do {
		goto eb
	}
	iY = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(iY)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = do
	iZ = Fn1573(m, t+8, t+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = iZ
	W = 1
	goto g
dS:
	ld = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ld
	W = aT
	goto g
dR:
	lc = int64(*(*uint32)(unsafe.Add(a, uint32(K)+4)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = lc
	W = aT
	goto g
dQ:
	lb = int64(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = lb
	W = aT
	goto g
dP:
	la = int64(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = la
	W = aT
	goto g
dN:
	eS = eR ^ -2147483648
	goto dO
eb:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = do
	goto H
ea:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dp
	goto H
d9:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(cy)
	goto H
d8:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dq
	goto H
dJ:
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(b)+305)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+312))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	k = j
	h = jk
	i = jl
	e = eW
	g = o
	f = ji | jj<<16
	goto a
dI:
	jh = m.G0
	eX = 16
	ao = jh - eX
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1084512
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(ao)
	eY = Fn629(m, 1060410, ao+8)
	a = m.M
	m.G0 = ao + eX
	eZ = 3
	if c&eZ == eZ {
		cz = eY
		fe = c
		ff = d
		goto ah
	}
	p = eY
	goto d
c5:
	e4 = f & 16777215
	e5 = base.I32_wrap_i64(g)
	e6 = h
	e7 = i
	e8 = base.I32_wrap_i64(int64(uint64(g) >> 32))
	e9 = e
	goto aj
cU:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if jy != 3 {
		goto C
	}
	fi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	m.T0[jz].(func(*base.Module, int32))(m, fi)
	a = m.M
	goto C
cT:
	jw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jw == 0 {
		goto C
	}
	jx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn1868(m, jx)
	a = m.M
	goto C
cV:
	Fn27(m, 1, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	fp = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if fq == 0 {
		goto ec
	}
	fr = fq
	cC = fp
ed:
	Fn324(m, cC)
	a = m.M
	fs = fr + -1
	if fs != 0 {
		fr = fs
		cC = cC + 16
		goto ed
	}
ec:
	jG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if jG == 0 {
		goto q
	}
	aX = fp
	goto D
c0:
	fo = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn324(m, fo)
	a = m.M
	aX = fo
	goto D
cZ:
	jE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if jE == 0 {
		goto q
	}
	jF = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aX = jF
	goto D
cY:
	jC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if jC == 0 {
		goto q
	}
	jD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aX = jD
	goto D
cW:
	fj = cB ^ -2147483648
	goto cX
cy:
	fz = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if fA == 0 {
		goto ee
	}
	fB = fA
	cH = fz
ef:
	Fn324(m, cH)
	a = m.M
	fC = fB + -1
	if fC != 0 {
		fB = fC
		cH = cH + 16
		goto ef
	}
ee:
	jL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if jL == 0 {
		goto p
	}
	aY = fz
	goto B
cx:
	fy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Fn324(m, fy)
	a = m.M
	aY = fy
	goto B
cw:
	jJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if jJ == 0 {
		goto p
	}
	jK = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aY = jK
	goto B
cv:
	jH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if jH == 0 {
		goto p
	}
	jI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aY = jI
	goto B
ct:
	ft = cG ^ -2147483648
	goto cu
eg:
	fN = int32(*(*int8)(unsafe.Add(a, uint32(ag+a4))))
	if fN < 0 {
		fP = fN
		a5 = a4
		goto eh
	}
	lg = *(*int64)(unsafe.Add(a, uint32(ag)))
	fO = int32(uint32(base.I32_wrap_i64(base.I64_ctz(lg&-9187201950435737472))) >> 3)
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ag+fO))))
	fP = jT
	a5 = fO
eh:
	*(*uint8)(unsafe.Add(a, uint32(ag+a5))) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(ag+(a5+-8)&aZ+8))) = uint8(cI)
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ag-a5<<2+-4))) = G
	jU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fQ = 1
	fR = jU + fQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fR
	jV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fS = jV - fP&fQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fS
	jW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != jW {
		goto T
	}
	cO = fR + fS
	fT = 15790320
	if uint32(cO) < uint32(fT) {
		goto ei
	}
	a6 = fT
ej:
	if 1 < uint32(a6-G) {
		goto ek
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a8 = jX
al:
	bO = b + 104
	bP = 1
	f0 = G + bP
	aD = 8
	f1 = 136
	kc = m.G0
	ak = kc - 16
	m.G0 = ak
	f2 = 4
	ho = base.I64_extend_i32_u(f1) * base.I64_extend_i32_u(f0)
	if base.I32_wrap_i64(int64(uint64(ho)>>32)) == 0 {
		goto el
	}
	cZ = 0
	c0 = bP
	c1 = f2
am:
	*(*int32)(unsafe.Add(a, uint32(bO+c1))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bO))) = c0
	m.G0 = ak + 16
	ki = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ki == 1 {
		goto a7
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f0
T:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = f5 + G*136
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = bG
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(aa))) = dr
	base.MemoryCopy(m, aa+28, b+196, int32(92))
	*(*int32)(unsafe.Add(a, uint32(aa)+128)) = bJ
	*(*int64)(unsafe.Add(a, uint32(aa)+120)) = aE
	f6 = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f6
	c2 = f5
	c3 = f6
	c4 = a5
	goto ag
U:
	if base.B2i32(dt&(b2<<1) == 0) == 0 {
		goto eg
	}
	fM = fH + 8
	a0 = (a0 + fM) & aZ
	fG = cN
	fH = fM
	a1 = a4
	goto cC
cG:
	jS = m.G0
	ai = jS - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = a2
	hm = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = hm | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = hm | base.I64_extend_i32_u(ai+12)
	Fn92(m, 1048832, ai+16, 1093444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
em:
	cN = cM
	dt = b3
	a4 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(b3)))>>3) + a0) & aZ
	goto U
cF:
	jR = m.G0
	ah = jR - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = a2
	hl = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = hl | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = hl | base.I64_extend_i32_u(ah+12)
	Fn92(m, 1048832, ah+16, 1088548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	b3 = b2 & -9187201950435737472
	cM = 1
	if fG != cM {
		goto en
	}
	cN = cM
	dt = b3
	a4 = a1
	goto U
cH:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+16)))
	fK = 3
	if jN&fK != fK {
		goto j
	}
	cL = b + 320
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = 16843009
	jO = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(cL))) = 72340172838076673
	a3 = jO ^ 3
	fL = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = fL + -1
	if fL != 0 {
		goto j
	}
	jP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if jP == 0 {
		goto eo
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	Fn1867(m, jQ)
	a = m.M
eo:
	Fn1867(m, a3)
	a = m.M
	goto j
cN:
	Fn392(m, b+312)
	a = m.M
	goto j
cM:
	Fn394(m, b+312)
	a = m.M
	goto j
cL:
	Fn392(m, b+312)
	a = m.M
	goto j
cK:
	Fn337(m, cK)
	a = m.M
	goto j
cI:
	fJ = base.I32_wrap_i64(ds) + -1
	goto cJ
en:
	hk = 0
	if b3 != hk {
		goto em
	}
	cN = 0
	dt = hk
	a4 = a1
	goto U
ek:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(cO) < uint32(G) {
		a8 = a7
		goto al
	}
	bL = b + 104
	aC = 8
	fU = 136
	jY = m.G0
	aj = jY - 16
	m.G0 = aj
	cP = 1
	fV = 4
	hn = base.I64_extend_i32_u(fU) * base.I64_extend_i32_u(a6)
	if base.I32_wrap_i64(int64(uint64(hn)>>32)) == 0 {
		goto ep
	}
	cS = 0
	cT = cP
	cU = fV
an:
	*(*int32)(unsafe.Add(a, uint32(bL+cU))) = cS
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT
	m.G0 = aj + 16
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j4 == 1 {
		a8 = a7
		goto al
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	if a6 != G {
		goto T
	}
	bN = b + 76
	j6 = m.G0
	ar = j6 - 16
	m.G0 = ar
	cV = 4
	fY = *(*int32)(unsafe.Add(a, uint32(bN)))
	j7 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	fZ = fY << 1
	if uint32(cV) < uint32(fZ) {
		goto eq
	}
	cW = cV
er:
	Fn433(m, ar+cV, fY, j7, cW, 8, 136)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if j8 != 1 {
		goto es
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Fn27(m, j9, ka)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	a6 = cO
	goto ej
ep:
	Y = base.I32_wrap_i64(hn)
	if !(uint32(Y) <= 2147483640) {
		cS = 0
		cT = cP
		cU = fV
		goto an
	}
	if G == 0 {
		goto et
	}
	if uint32(aC) <= uint32(Y) {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 0
	jZ = Fn1872(m, aj+8, aC, Y)
	a = m.M
	if jZ != 0 {
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if cQ == 0 {
		goto I
	}
	fW = fU * G
	if fW == 0 {
		goto ev
	}
	base.MemoryCopy(m, cQ, a7, fW)
ev:
	Fn1867(m, a7)
	a = m.M
	cR = cQ
ao:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = cR
	fX = 0
ew:
	cS = Y
	cT = fX
	cU = 8
	goto an
I:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aC
	fX = cP
	goto ew
V:
	if bM != 0 {
		cR = bM
		goto ao
	}
	goto I
et:
	if Y != 0 {
		goto ex
	}
	cR = aC
	goto ao
eu:
	j0 = Fn1870(m, a7, Y)
	a = m.M
	bM = j0
	goto V
ex:
	if uint32(aC) <= uint32(Y) {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 0
	j1 = Fn1872(m, aj+12, aC, Y)
	a = m.M
	if j1 != 0 {
		goto I
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bM = j2
	goto V
ey:
	j3 = Fn1864(m, Y)
	a = m.M
	bM = j3
	goto V
eq:
	cW = fZ
	goto er
es:
	kb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(bN))) = cW
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = kb
	m.G0 = ar + 16
	goto T
el:
	Z = base.I32_wrap_i64(ho)
	if !(uint32(Z) <= 2147483640) {
		cZ = 0
		c0 = bP
		c1 = f2
		goto am
	}
	if G == 0 {
		goto ez
	}
	if uint32(aD) <= uint32(Z) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	kd = Fn1872(m, ak+8, aD, Z)
	a = m.M
	if kd != 0 {
		goto J
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if cX == 0 {
		goto J
	}
	f3 = f1 * G
	if f3 == 0 {
		goto eB
	}
	base.MemoryCopy(m, cX, a8, f3)
eB:
	Fn1867(m, a8)
	a = m.M
	cY = cX
ap:
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = cY
	f4 = 0
eC:
	cZ = Z
	c0 = f4
	c1 = 8
	goto am
J:
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aD
	f4 = bP
	goto eC
W:
	if bQ != 0 {
		cY = bQ
		goto ap
	}
	goto J
ez:
	if Z != 0 {
		goto eD
	}
	cY = aD
	goto ap
eA:
	ke = Fn1870(m, a8, Z)
	a = m.M
	bQ = ke
	goto W
eD:
	if uint32(aD) <= uint32(Z) {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 0
	kf = Fn1872(m, ak+12, aD, Z)
	a = m.M
	if kf != 0 {
		goto J
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bQ = kg
	goto W
eE:
	kh = Fn1864(m, Z)
	a = m.M
	bQ = kh
	goto W
bf:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	gi = 3
	if kr&gi != gi {
		goto i
	}
	c7 = ab + 16
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = 16843009
	ks = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(c7))) = 72340172838076673
	ba = ks ^ 3
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = gj + -1
	if gj != 0 {
		goto i
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if kt == 0 {
		goto eF
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	Fn1867(m, ku)
	a = m.M
eF:
	Fn1867(m, ba)
	a = m.M
	goto i
bl:
	Fn392(m, ab+8)
	a = m.M
	goto i
bk:
	Fn394(m, ab+8)
	a = m.M
	goto i
bj:
	Fn392(m, ab+8)
	a = m.M
	goto i
bi:
	Fn337(m, ab)
	a = m.M
	goto i
bg:
	gh = base.I32_wrap_i64(du) + -1
	goto bh
a8:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	gs = 3
	if kz&gs != gs {
		goto h
	}
	c8 = ac + 16
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = 16843009
	kA = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(c8))) = 72340172838076673
	bb = kA ^ 3
	gt = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = gt + -1
	if gt != 0 {
		goto h
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if kB == 0 {
		goto eG
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	Fn1867(m, kC)
	a = m.M
eG:
	Fn1867(m, bb)
	a = m.M
	goto h
aG:
	Fn392(m, ac+8)
	a = m.M
	goto h
aF:
	Fn394(m, ac+8)
	a = m.M
	goto h
aE:
	Fn392(m, ac+8)
	a = m.M
	goto h
aD:
	Fn337(m, ac)
	a = m.M
	goto h
aB:
	gr = base.I32_wrap_i64(dv) + -1
	goto aC
aO:
	gC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if gD == 0 {
		goto eH
	}
	gE = gD
	da = gC
eI:
	Fn324(m, da)
	a = m.M
	gF = gE + -1
	if gF != 0 {
		gE = gF
		da = da + 16
		goto eI
	}
eH:
	kI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if kI == 0 {
		goto l
	}
	bd = gC
	goto s
aN:
	gB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn324(m, gB)
	a = m.M
	bd = gB
	goto s
aM:
	kG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if kG == 0 {
		goto l
	}
	kH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bd = kH
	goto s
aL:
	kE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if kE == 0 {
		goto l
	}
	kF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bd = kF
	goto s
aJ:
	gw = c9 ^ -2147483648
	goto aK
aW:
	gM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if gN == 0 {
		goto eJ
	}
	gO = gN
	dc = gM
eK:
	Fn324(m, dc)
	a = m.M
	gP = gO + -1
	if gP != 0 {
		gO = gP
		dc = dc + 16
		goto eK
	}
eJ:
	kN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kN == 0 {
		goto m
	}
	be = gM
	goto t
aV:
	gL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Fn324(m, gL)
	a = m.M
	be = gL
	goto t
aU:
	kL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kL == 0 {
		goto m
	}
	kM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	be = kM
	goto t
aT:
	kJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kJ == 0 {
		goto m
	}
	kK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	be = kK
	goto t
aR:
	gG = db ^ -2147483648
	goto aS
a4:
	gX = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if gY == 0 {
		goto eL
	}
	gZ = gY
	de = gX
eM:
	Fn324(m, de)
	a = m.M
	g0 = gZ + -1
	if g0 != 0 {
		gZ = g0
		de = de + 16
		goto eM
	}
eL:
	kT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if kT == 0 {
		goto e
	}
	bf = gX
	goto u
a3:
	gW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Fn324(m, gW)
	a = m.M
	bf = gW
	goto u
a2:
	kR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if kR == 0 {
		goto e
	}
	kS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bf = kS
	goto u
a1:
	kP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if kP == 0 {
		goto e
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bf = kQ
	goto u
aZ:
	gR = dd ^ -2147483648
	goto a0
}
func Fn596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var jE, b, fb, fc, jF, jG, av, jH, D, jI, jJ, fd, jK, fe, jL, ff int32
	var jM, jN, a5, jO, fg, cj, jP, j, jQ, ck, jR, jS, jT, jU, jV, jW int32
	var fh, jX, jY, jZ, j0, j1, a6, cl, j2, j3, e, j4, cm, j5, j6, j7 int32
	var j8, j9, ka, fi, kb, kc, kd, fj, ke, kf, fk, kg, as, dG, fl, kh int32
	var ag, ki, kj, kk, kl, km, kn, cn, ko, kp, aw, kq, E, kr, ks, fm int32
	var kt, fn, ku, fo, kv, kw, a7, kx, fp, co, ky, k, kz, cp, kA, kB int32
	var kC, kD, kE, kF, fq, kG, kH, kI, kJ, kK, a8, cq, kL, kM, f, kN int32
	var cr, kO, kP, kQ, kR, kS, kT, fr, kU, kV, kW, fs, kX, kY, ft, kZ int32
	var at, dH, fu, k0, ah, k1, k2, k3, k4, k5, k6, cs, k7, k8, ax, k9 int32
	var F, la, lb, fv, lc, fw, ld, fx, le, lf, a9, lg, fy, ct, fz, lh int32
	var l, li, cu, lj, lk, ll, lm, ln, lo, fA, lp, lq, lr, ls, lt, ba int32
	var lu, lv, ay, bb, lw, lx, ly, az, lz, G, lA, lB, fB, lC, fC, lD int32
	var fD, lE, lF, bc, lG, lH, fE, lI, lJ, aA, lK, H, lL, lM, fF, lN int32
	var fG, lO, fH, lP, lQ, bd, lR, lS, aB, lT, I, lU, lV, fI, lW, fJ int32
	var lX, fK, lY, lZ, be, l2, fL, cv, l3, l4, l5, n, l6, cw, l7, l8 int32
	var l9, ma, mb, mc, fM, md, me, mf, mg, mh, bf, mi, fN, fO, aC, mj int32
	var fP, cx, mk, ml, mm, o, mn, cy, mo, mp, mq, mr, ms, mt, fQ, mu int32
	var mv, mw, mx, my, bg, mz, dI, fR, bh, mA, mB, mC, aD, mD, J, mE int32
	var mF, fS, mG, fT, mH, fU, mI, mJ, bi, mK, mL, fV, mM, mN, aE, mO int32
	var K, mP, mQ, fW, mR, fX, mS, fY, mT, mU, bj, aF, mV, aG, mW, L int32
	var mX, mY, fZ, mZ, f0, m0, f1, m1, m2, bk, m3, aH, m4, N, m5, m6 int32
	var f2, m7, f3, m8, f4, m9, na, bl, nb, A, dJ, f5, f6, f7, f8, f9 int32
	var ga, gb, nc, nd, gc, dK, gd, ge, gf, gg, gh, ne, dL, gi, nf, gj int32
	var ng, dM, nh, ni, dN, dO, gk, nj, aI, nk, O, nl, nm, gl, nn, gm int32
	var no, gn, np, nq, nr, B, dP, gp, gq, gr, gs, gt, gu, gv, ns, nt int32
	var gw, dQ, gx, gy, gz, gA, gB, nu, dR, gC, nv, gD, nw, dS, nx, ny int32
	var dT, gE, bm, nz, aJ, nA, P, nB, nC, gF, nD, gG, nE, gH, nF, nG int32
	var bn, gI, gJ, aK, nH, gK, nI, nJ, aL, nK, Q, nL, nM, gL, nN, gM int32
	var nO, gN, nP, nQ, bo, cz, nR, p, nS, cA, nT, nU, nV, nW, nX, nY int32
	var gO, nZ, n0, n1, n2, bp, n3, n4, gP, dU, n5, ai, n6, n7, n8, n9 int32
	var oa, ob, dV, oc, od, aM, oe, R, of, og, gQ, oh, gR, oi, gS, oj int32
	var ok, bq, ol, gT, cB, om, q, on, cC, oo, op, oq, or, os, ot, gU int32
	var ou, ov, ow, ox, oy, br, cD, oz, oA, g, oB, cE, oC, oD, oE, oF int32
	var oG, oH, gV, oI, oJ, oK, gW, oL, oM, gX, oN, au, oO, oP, gY, cF int32
	var oQ, h, oR, bs, oS, oT, oU, oV, oW, oX, gZ, oY, oZ, o0, o1, o2 int32
	var o3, o4, o5, g0, o6, ap, g1, cG, g2, o7, i, o8, bt, o9, pa, pb int32
	var pc, pd, pe, g3, pf, pg, ph, pi, pj, pk, pl, pm, g4, pn, aq, dW int32
	var g5, po, aj, pp, pq, pr, ps, pt, pu, cH, pv, pw, aN, px, S, py int32
	var pz, g6, pA, g7, pB, g8, pC, pD, bu, pE, g9, cI, pF, r, pG, cJ int32
	var pH, pI, pJ, pK, pL, pM, ha, pN, pO, pP, pQ, pR, bv, pS, ar, pT int32
	var pU, pV, aO, pW, T, pX, pY, hb, pZ, hc, p0, hd, p1, p2, bw, p3 int32
	var p4, he, p5, p6, aP, p7, U, p8, p9, hf, qa, hg, qb, hh, qc, qd int32
	var bx, qe, d, hi, dX, hj, qf, qg, hk, dY, hl, qh, qi, qj, hm, hn int32
	var qk, ql, qm, qn, qo, ak, dZ, ho, qp, al, qq, qr, qs, qt, qu, qv int32
	var cK, hp, hq, aQ, qw, qx, qy, aR, qz, V, qA, qB, hr, qC, hs, qD int32
	var ht, qE, qF, by, qG, hu, cL, qH, s, qI, cM, qJ, qK, qL, qM, qN int32
	var qO, hv, qP, qQ, qR, qS, qT, bz, d0, hw, qU, qV, qW, aS, qX, W int32
	var qY, qZ, hx, q0, hy, q1, hz, q2, q3, bA, q4, q5, aT, q6, X, q7 int32
	var q8, hA, q9, hB, ra, hC, rb, rc, bB, rd, hD, cN, re, t, rf, cO int32
	var rg, rh, ri, rj, rk, rl, hE, rm, rn, ro, rp, rq, bC, rr, cP, rs int32
	var rt, ru, aU, rv, Y, rw, rx, hF, ry, hG, rz, hH, rA, rB, bD, rC int32
	var rD, hI, rE, rF, aV, rG, Z, rH, rI, hJ, rJ, hK, rK, hL, rL, rM int32
	var bE, rN, rO, C, d1, hM, hN, hO, hP, hQ, hR, hS, rP, rQ, hT, d2 int32
	var hU, hV, hW, hX, hY, rR, d3, hZ, rS, h0, rT, d4, rU, rV, d5, d6 int32
	var h1, rW, am, rX, rY, rZ, r0, r1, r2, cQ, h2, h3, aW, r3, r4, r5 int32
	var aX, r6, aa, r7, r8, h4, r9, h5, sa, h6, sb, sc, bF, sd, h7, cR int32
	var se, u, sf, cS, sg, sh, si, sj, sk, sl, h8, sm, sn, so, sp, sq int32
	var bG, d7, h9, sr, ss, st, aY, su, ab, sv, sw, ia, sx, ib, sy, ic int32
	var sz, sA, bH, sB, sC, aZ, sD, ac, sE, sF, id, sG, ie, sH, ig, sI int32
	var sJ, bI, sK, ih, cT, sL, v, sM, cU, sN, sO, sP, sQ, sR, sS, ii int32
	var sT, sU, sV, sW, sX, bJ, d8, ij, sY, sZ, s0, a0, s1, ad, s2, s3 int32
	var ik, s4, il, s5, im, s6, s7, bK, s8, s9, a1, ta, ae, tb, tc, in int32
	var td, io, te, ip, tf, tg, bL, th, iq, cV, ti, w, tj, cW, tk, tl int32
	var tm, tn, to, tp, ir, tq, tr, ts, tt, tu, bM, tv, is, it, a2, tw int32
	var iu, cX, tx, ty, tz, x, tA, cY, tB, tC, tD, tE, tF, tG, iv, tH int32
	var tI, tJ, tK, tL, bN, d9, iw, tM, an, tN, tO, tP, tQ, tR, tS, cZ int32
	var tT, tU, a3, tV, af, tW, tX, ix, tY, iy, tZ, iz, t0, t1, bO, t2 int32
	var iA, c0, t3, y, t4, c1, t5, t6, t7, t8, t9, ua, iB, ub, uc, ud int32
	var ue, uf, bP, ug, iC, iD, a4, uh, iE, c2, ui, uj, uk, z, ul, c3 int32
	var um, un, uo, up, uq, ur, iF, us, ut, uu, uv, uw, bQ, ea, iG, ux int32
	var ao, uy, uz, uA, uB, uC, uD, c4, c int32
	var iH, uE, bR, eb, c5, iI, ec, uF, uG, uH, uI, uJ, uK, uL, uM, uN int64
	var uO, iJ, uP, bS, ed, c6, iK, ee, uQ, uR, uS, uT, uU, uV, uW, uX int64
	var uY, uZ, iL, u0, bT, ef, c7, iM, eg, u1, u2, u3, u4, u5, iN, u6 int64
	var bU, eh, c8, iO, ei, u7, u8, u9, iP, va, bV, ej, c9, iQ, ek, vb int64
	var vc, vd, iR, ve, bW, el, da, iS, em, vf, vg, vh, vi, vj, vk, vl int64
	var vm, iT, vn, bX, en, db, iU, eo, vo, vp, vq, iV, vr, bY, ep, dc int64
	var iW, eq, vs, vt, vu, iX, vv, bZ, er, dd, iY, es, vw, vx, vy, iZ int64
	var vz, b0, et, de, i0, eu, vA, vB, vC, ev, df, i1, ew, dg, dh, vD int64
	var ex, i2, vE, b1, ey, di, i3, ez, vF, dj, i4, eA, dk, dl, vG, vH int64
	var vI, i5, vJ, b2, eB, dm, i6, eC, vK, vL, vM, vN, i7, vO, b3, eD int64
	var dn, i8, eE, vP, vQ, vR, vS, vT, vU, vV, i9, vW, b4, eF, do, ja int64
	var eG, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb int64
	var wc, jb, wd, b5, eH, dp, jc, eI, we, wf, wg, wh, wi, jd, wj, b6 int64
	var eJ, dq, je, eK, wk, wl, wm, jf, wn, b7, eL, dr, jg, eM, wo, wp int64
	var wq, wr, ws, wt, wu, wv, ww, wx, jh, wy, b8, eN, ds, ji, eO, wz int64
	var wA, wB, wC, wD, jj, wE, b9, eP, dt, jk, eQ, wF, wG, wH, jl, wI int64
	var ca, eR, du, jm, eS, wJ, wK, wL, wM, wN, eT, jn, wO, cb, eU, dv int64
	var jo, eV, wP, wQ, wR, jp, wS, cc, eW, dw, jq, eX, wT, wU, wV, dx int64
	var jr, eY, dy, dz, wW, wX, wY, wZ, js, w0, cd, eZ, dA, jt, e0, w1 int64
	var w2, w3, w4, w5, ju, w6, ce, e1, dB, jv, e2, w7, w8, w9, jw, xa int64
	var cf, e3, dC, jx, e4, xb, xc, xd, xe, xf, jy, xg, cg, e5, dD, jz int64
	var e6, xh, xi, xj, jA, xk, ch, e7, dE, jB, e8, xl, xm, xn, xo, xp int64
	var xq, xr, xs, xt, xu, jC, xv, ci, e9, dF, jD, fa, xw, xx, xy, xz int64
	var xA, xB, xC, xD, xE, xF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jI, kr, la, lA, lL, lU, mE, mP, mX, m5, nl, nB, nL, of, py, pX
	_, _, _, _, _, _, _, _, _, _, _, _ = p8, qA, qY, q7, rw, rH, r7, sv, sE, s2, tb, tW
	jE = m.G0
	b = jE - 48
	m.G0 = b
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fb < 0 {
		goto ai
	}
	fc = 3
aj:
	switch fc {
	default:
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	case 8:
		goto ar
	case 9:
		goto as
	case 10:
		goto at
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	jG = m.G0
	av = jG - 16
	m.G0 = av
	jH = *(*int32)(unsafe.Add(a, uint32(b+32)))
	D = *(*int32)(unsafe.Add(a, uint32(jH)))
	iH = *(*int64)(unsafe.Add(a, _consts[9]))
	if iH != 0 {
		ec = iH
		goto au
	}
	uE = *(*int64)(unsafe.Add(a, _consts[10]))
	bR = uE
av:
	if bR == -1 {
		goto aw
	}
	jI = 0
	eb = bR + 1
	c5 = *(*int64)(unsafe.Add(a, _consts[10]))
	jJ = base.B2i32(c5 == bR)
	if c5 == bR {
		goto ax
	}
	iI = c5
ay:
	*(*int64)(unsafe.Add(a, _consts[10])) = iI
	if jJ == 0 {
		bR = c5
		goto av
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eb
	ec = eb
au:
	uF = *(*int64)(unsafe.Add(a, uint32(D)))
	if ec == uF {
		goto az
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	jK = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(jK)
	*(*uint8)(unsafe.Add(a, uint32(av)+15)) = uint8(fd)
	if fd != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(D))) = ec
aB:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = D
	Fn1703(m, b+24, av+8, 1088080, 1)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ff = jL + -1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ff
	if ff != 0 {
		goto aC
	}
	jM = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(jM)
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
aC:
	m.G0 = av + 16
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if jN == 255 {
		goto aD
	}
	uG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b+32)))
	a5 = Fn1864(m, 20)
	a = m.M
	if a5 != 0 {
		goto aE
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return c
aF:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	tT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = tT
	tU = m.G0
	a3 = tU - 16
	m.G0 = a3
	tV = *(*int32)(unsafe.Add(a, uint32(b+32)))
	af = *(*int32)(unsafe.Add(a, uint32(tV)))
	jC = *(*int64)(unsafe.Add(a, _consts[9]))
	if jC != 0 {
		fa = jC
		goto aG
	}
	xv = *(*int64)(unsafe.Add(a, _consts[10]))
	ci = xv
aH:
	if ci == -1 {
		goto aI
	}
	tW = 0
	e9 = ci + 1
	dF = *(*int64)(unsafe.Add(a, _consts[10]))
	tX = base.B2i32(dF == ci)
	if dF == ci {
		goto aJ
	}
	jD = dF
aK:
	*(*int64)(unsafe.Add(a, _consts[10])) = jD
	if tX == 0 {
		ci = dF
		goto aH
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = e9
	fa = e9
aG:
	xw = *(*int64)(unsafe.Add(a, uint32(af)))
	if fa == xw {
		goto aL
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(af)+12)))
	tY = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(tY)
	*(*uint8)(unsafe.Add(a, uint32(a3)+15)) = uint8(ix)
	if ix != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(af))) = fa
aN:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = af
	Fn1703(m, b+24, a3+8, 1088080, 1)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	iz = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = iz
	if iz != 0 {
		goto aO
	}
	t0 = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(t0)
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
aO:
	m.G0 = a3 + 16
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if t1 == 255 {
		goto aP
	}
	xx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bO = Fn1864(m, 20)
	a = m.M
	if bO != 0 {
		goto aQ
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	s8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s8
	s9 = m.G0
	a1 = s9 - 16
	m.G0 = a1
	ta = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ae = *(*int32)(unsafe.Add(a, uint32(ta)))
	jA = *(*int64)(unsafe.Add(a, _consts[9]))
	if jA != 0 {
		e8 = jA
		goto aR
	}
	xk = *(*int64)(unsafe.Add(a, _consts[10]))
	ch = xk
aS:
	if ch == -1 {
		goto aT
	}
	tb = 0
	e7 = ch + 1
	dE = *(*int64)(unsafe.Add(a, _consts[10]))
	tc = base.B2i32(dE == ch)
	if dE == ch {
		goto aU
	}
	jB = dE
aV:
	*(*int64)(unsafe.Add(a, _consts[10])) = jB
	if tc == 0 {
		ch = dE
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = e7
	e8 = e7
aR:
	xl = *(*int64)(unsafe.Add(a, uint32(ae)))
	if e8 == xl {
		goto aW
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+12)))
	td = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+12)) = uint8(td)
	*(*uint8)(unsafe.Add(a, uint32(a1)+15)) = uint8(in)
	if in != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(ae))) = e8
aY:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = ae
	Fn1703(m, b+24, a1+8, 1088080, 1)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ip = te + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ip
	if ip != 0 {
		goto aZ
	}
	tf = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+12)) = uint8(tf)
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
aZ:
	m.G0 = a1 + 16
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if tg == 255 {
		goto a0
	}
	xm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bL = Fn1864(m, 20)
	a = m.M
	if bL != 0 {
		goto a1
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	sB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = sB
	sC = m.G0
	aZ = sC - 16
	m.G0 = aZ
	sD = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ac = *(*int32)(unsafe.Add(a, uint32(sD)))
	jw = *(*int64)(unsafe.Add(a, _consts[9]))
	if jw != 0 {
		e4 = jw
		goto a2
	}
	xa = *(*int64)(unsafe.Add(a, _consts[10]))
	cf = xa
a3:
	if cf == -1 {
		goto a4
	}
	sE = 0
	e3 = cf + 1
	dC = *(*int64)(unsafe.Add(a, _consts[10]))
	sF = base.B2i32(dC == cf)
	if dC == cf {
		goto a5
	}
	jx = dC
a6:
	*(*int64)(unsafe.Add(a, _consts[10])) = jx
	if sF == 0 {
		cf = dC
		goto a3
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = e3
	e4 = e3
a2:
	xb = *(*int64)(unsafe.Add(a, uint32(ac)))
	if e4 == xb {
		goto a7
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+12)))
	sG = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+12)) = uint8(sG)
	*(*uint8)(unsafe.Add(a, uint32(aZ)+15)) = uint8(id)
	if id != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(ac))) = e4
a9:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ac
	Fn1703(m, b+24, aZ+8, 1088080, 1)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ig = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ig
	if ig != 0 {
		goto ba
	}
	sI = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+12)) = uint8(sI)
	*(*int64)(unsafe.Add(a, uint32(ac))) = 0
ba:
	m.G0 = aZ + 16
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if sJ == 255 {
		goto bb
	}
	xc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bI = Fn1864(m, 20)
	a = m.M
	if bI != 0 {
		goto bc
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	r4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r4
	r5 = m.G0
	aX = r5 - 16
	m.G0 = aX
	r6 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aa = *(*int32)(unsafe.Add(a, uint32(r6)))
	js = *(*int64)(unsafe.Add(a, _consts[9]))
	if js != 0 {
		e0 = js
		goto bd
	}
	w0 = *(*int64)(unsafe.Add(a, _consts[10]))
	cd = w0
be:
	if cd == -1 {
		goto bf
	}
	r7 = 0
	eZ = cd + 1
	dA = *(*int64)(unsafe.Add(a, _consts[10]))
	r8 = base.B2i32(dA == cd)
	if dA == cd {
		goto bg
	}
	jt = dA
bh:
	*(*int64)(unsafe.Add(a, _consts[10])) = jt
	if r8 == 0 {
		cd = dA
		goto be
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eZ
	e0 = eZ
bd:
	w1 = *(*int64)(unsafe.Add(a, uint32(aa)))
	if e0 == w1 {
		goto bi
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+12)))
	r9 = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+12)) = uint8(r9)
	*(*uint8)(unsafe.Add(a, uint32(aX)+15)) = uint8(h4)
	if h4 != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(aa))) = e0
bk:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aa
	Fn1703(m, b+24, aX+8, 1088080, 1)
	a = m.M
	sa = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	h6 = sa + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = h6
	if h6 != 0 {
		goto bl
	}
	sb = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+12)) = uint8(sb)
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
bl:
	m.G0 = aX + 16
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if sc == 255 {
		goto bm
	}
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bF = Fn1864(m, 20)
	a = m.M
	if bF != 0 {
		goto bn
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	q4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q4
	q5 = m.G0
	aT = q5 - 16
	m.G0 = aT
	q6 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	X = *(*int32)(unsafe.Add(a, uint32(q6)))
	jl = *(*int64)(unsafe.Add(a, _consts[9]))
	if jl != 0 {
		eS = jl
		goto bo
	}
	wI = *(*int64)(unsafe.Add(a, _consts[10]))
	ca = wI
bp:
	if ca == -1 {
		goto bq
	}
	q7 = 0
	eR = ca + 1
	du = *(*int64)(unsafe.Add(a, _consts[10]))
	q8 = base.B2i32(du == ca)
	if du == ca {
		goto br
	}
	jm = du
bs:
	*(*int64)(unsafe.Add(a, _consts[10])) = jm
	if q8 == 0 {
		ca = du
		goto bp
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eR
	eS = eR
bo:
	wJ = *(*int64)(unsafe.Add(a, uint32(X)))
	if eS == wJ {
		goto bt
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(X)+12)))
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(q9)
	*(*uint8)(unsafe.Add(a, uint32(aT)+15)) = uint8(hA)
	if hA != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(X))) = eS
bv:
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = X
	Fn1703(m, b+24, aT+8, 1088080, 1)
	a = m.M
	ra = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hC = ra + -1
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = hC
	if hC != 0 {
		goto bw
	}
	rb = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(rb)
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
bw:
	m.G0 = aT + 16
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if rc == 255 {
		goto bx
	}
	wK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bB = Fn1864(m, 20)
	a = m.M
	if bB != 0 {
		goto by
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	qx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qx
	qy = m.G0
	aR = qy - 16
	m.G0 = aR
	qz = *(*int32)(unsafe.Add(a, uint32(b+32)))
	V = *(*int32)(unsafe.Add(a, uint32(qz)))
	jh = *(*int64)(unsafe.Add(a, _consts[9]))
	if jh != 0 {
		eO = jh
		goto bz
	}
	wy = *(*int64)(unsafe.Add(a, _consts[10]))
	b8 = wy
bA:
	if b8 == -1 {
		goto bB
	}
	qA = 0
	eN = b8 + 1
	ds = *(*int64)(unsafe.Add(a, _consts[10]))
	qB = base.B2i32(ds == b8)
	if ds == b8 {
		goto bC
	}
	ji = ds
bD:
	*(*int64)(unsafe.Add(a, _consts[10])) = ji
	if qB == 0 {
		b8 = ds
		goto bA
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eN
	eO = eN
bz:
	wz = *(*int64)(unsafe.Add(a, uint32(V)))
	if eO == wz {
		goto bE
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(V)+12)))
	qC = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+12)) = uint8(qC)
	*(*uint8)(unsafe.Add(a, uint32(aR)+15)) = uint8(hr)
	if hr != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(V))) = eO
bG:
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = V
	Fn1703(m, b+24, aR+8, 1088080, 1)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ht = qD + -1
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ht
	if ht != 0 {
		goto bH
	}
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+12)) = uint8(qE)
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
bH:
	m.G0 = aR + 16
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if qF == 255 {
		goto bI
	}
	wA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b+32)))
	by = Fn1864(m, 20)
	a = m.M
	if by != 0 {
		goto bJ
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	pv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pv
	pw = m.G0
	aN = pw - 16
	m.G0 = aN
	px = *(*int32)(unsafe.Add(a, uint32(b+32)))
	S = *(*int32)(unsafe.Add(a, uint32(px)))
	jb = *(*int64)(unsafe.Add(a, _consts[9]))
	if jb != 0 {
		eI = jb
		goto bK
	}
	wd = *(*int64)(unsafe.Add(a, _consts[10]))
	b5 = wd
bL:
	if b5 == -1 {
		goto bM
	}
	py = 0
	eH = b5 + 1
	dp = *(*int64)(unsafe.Add(a, _consts[10]))
	pz = base.B2i32(dp == b5)
	if dp == b5 {
		goto bN
	}
	jc = dp
bO:
	*(*int64)(unsafe.Add(a, _consts[10])) = jc
	if pz == 0 {
		b5 = dp
		goto bL
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eH
	eI = eH
bK:
	we = *(*int64)(unsafe.Add(a, uint32(S)))
	if eI == we {
		goto bP
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	pA = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+12)) = uint8(pA)
	*(*uint8)(unsafe.Add(a, uint32(aN)+15)) = uint8(g6)
	if g6 != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(S))) = eI
bR:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = S
	Fn1703(m, b+24, aN+8, 1088080, 1)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	g8 = pB + -1
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g8
	if g8 != 0 {
		goto bS
	}
	pC = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+12)) = uint8(pC)
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
bS:
	m.G0 = aN + 16
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if pD == 255 {
		goto bT
	}
	wf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bu = Fn1864(m, 20)
	a = m.M
	if bu != 0 {
		goto bU
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	oc = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oc
	od = m.G0
	aM = od - 16
	m.G0 = aM
	oe = *(*int32)(unsafe.Add(a, uint32(b+32)))
	R = *(*int32)(unsafe.Add(a, uint32(oe)))
	i9 = *(*int64)(unsafe.Add(a, _consts[9]))
	if i9 != 0 {
		eG = i9
		goto bV
	}
	vW = *(*int64)(unsafe.Add(a, _consts[10]))
	b4 = vW
bW:
	if b4 == -1 {
		goto bX
	}
	of = 0
	eF = b4 + 1
	do = *(*int64)(unsafe.Add(a, _consts[10]))
	og = base.B2i32(do == b4)
	if do == b4 {
		goto bY
	}
	ja = do
bZ:
	*(*int64)(unsafe.Add(a, _consts[10])) = ja
	if og == 0 {
		b4 = do
		goto bW
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eF
	eG = eF
bV:
	vX = *(*int64)(unsafe.Add(a, uint32(R)))
	if eG == vX {
		goto b0
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	oh = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+12)) = uint8(oh)
	*(*uint8)(unsafe.Add(a, uint32(aM)+15)) = uint8(gQ)
	if gQ != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(R))) = eG
b2:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = R
	Fn1703(m, b+24, aM+8, 1088080, 1)
	a = m.M
	oi = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gS = oi + -1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gS
	if gS != 0 {
		goto b3
	}
	oj = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+12)) = uint8(oj)
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
b3:
	m.G0 = aM + 16
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ok == 255 {
		goto b4
	}
	vY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bq = Fn1864(m, 20)
	a = m.M
	if bq != 0 {
		goto b5
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k7
	k8 = m.G0
	ax = k8 - 16
	m.G0 = ax
	k9 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	F = *(*int32)(unsafe.Add(a, uint32(k9)))
	iL = *(*int64)(unsafe.Add(a, _consts[9]))
	if iL != 0 {
		eg = iL
		goto b6
	}
	u0 = *(*int64)(unsafe.Add(a, _consts[10]))
	bT = u0
b7:
	if bT == -1 {
		goto b8
	}
	la = 0
	ef = bT + 1
	c7 = *(*int64)(unsafe.Add(a, _consts[10]))
	lb = base.B2i32(c7 == bT)
	if c7 == bT {
		goto b9
	}
	iM = c7
ca:
	*(*int64)(unsafe.Add(a, _consts[10])) = iM
	if lb == 0 {
		bT = c7
		goto b7
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = ef
	eg = ef
b6:
	u1 = *(*int64)(unsafe.Add(a, uint32(F)))
	if eg == u1 {
		goto cb
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	lc = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(lc)
	*(*uint8)(unsafe.Add(a, uint32(ax)+15)) = uint8(fv)
	if fv != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(F))) = eg
cd:
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = F
	Fn1703(m, b+24, ax+8, 1088080, 1)
	a = m.M
	ld = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fx = ld + -1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = fx
	if fx != 0 {
		goto ce
	}
	le = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(le)
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
ce:
	m.G0 = ax + 16
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if lf == 255 {
		goto cf
	}
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b+32)))
	a9 = Fn1864(m, 20)
	a = m.M
	if a9 != 0 {
		goto cg
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ko = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ko
	kp = m.G0
	aw = kp - 16
	m.G0 = aw
	kq = *(*int32)(unsafe.Add(a, uint32(b+32)))
	E = *(*int32)(unsafe.Add(a, uint32(kq)))
	iJ = *(*int64)(unsafe.Add(a, _consts[9]))
	if iJ != 0 {
		ee = iJ
		goto ch
	}
	uP = *(*int64)(unsafe.Add(a, _consts[10]))
	bS = uP
ci:
	if bS == -1 {
		goto cj
	}
	kr = 0
	ed = bS + 1
	c6 = *(*int64)(unsafe.Add(a, _consts[10]))
	ks = base.B2i32(c6 == bS)
	if c6 == bS {
		goto ck
	}
	iK = c6
cl:
	*(*int64)(unsafe.Add(a, _consts[10])) = iK
	if ks == 0 {
		bS = c6
		goto ci
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = ed
	ee = ed
ch:
	uQ = *(*int64)(unsafe.Add(a, uint32(E)))
	if ee == uQ {
		goto cm
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	kt = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(kt)
	*(*uint8)(unsafe.Add(a, uint32(aw)+15)) = uint8(fm)
	if fm != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(E))) = ee
co:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = E
	Fn1703(m, b+24, aw+8, 1088080, 1)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fo = ku + -1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fo
	if fo != 0 {
		goto cp
	}
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(kv)
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
cp:
	m.G0 = aw + 16
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if kw == 255 {
		goto cq
	}
	uR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b+32)))
	a7 = Fn1864(m, 20)
	a = m.M
	if a7 != 0 {
		goto cr
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fc = fb ^ -2147483648
	goto aj
cs:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn1598(m, 0, av+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	iI = eb
	goto ay
az:
	fe = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if fe == -1 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fe + 1
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	jO = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(jO)
	fg = 16
	cj = b + fg
	jP = m.G0
	j = jP - fg
	m.G0 = j
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if jQ == 1 {
		goto ct
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+1)))
	if jR == 1 {
		goto F
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jS
	Fn1734(m, j, j+8, 1088081, 1)
	a = m.M
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if jT == 255 {
		goto F
	}
	uI = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = uI
	jU = Fn1550(m, j+8)
	a = m.M
	a6 = jU
i:
	m.G0 = j + 16
	if a6 != 0 {
		c = a6
		goto a
	}
	cl = b + 16
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	j3 = m.G0
	e = j3 - 32
	m.G0 = e
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if j4 != 0 {
		goto cu
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	if j5 == 1 {
		goto G
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j6
	Fn1734(m, e+8, e+16, 1088081, 1)
	a = m.M
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j7 == 255 {
		goto G
	}
	uK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = uK
	j8 = Fn1550(m, e+16)
	a = m.M
	as = j8
e:
	m.G0 = e + 32
	if as != 0 {
		c = as
		goto a
	}
	uN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uN
	dG = b + 32
	fl = 0
	kh = m.G0
	ag = kh - 16
	m.G0 = ag
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if ki != 0 {
		cn = fl
		goto j
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+1)))
	if kj == 0 {
		cn = fl
		goto j
	}
	kk = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = kl
	Fn1734(m, ag, ag+8, 1088064, 1)
	a = m.M
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if km == 255 {
		cn = 0
		goto j
	}
	uO = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = uO
	kn = Fn1550(m, ag+8)
	a = m.M
	cn = kn
j:
	m.G0 = ag + 16
	c = cn
	goto a
cv:
	c = a5
	goto a
aE:
	*(*int64)(unsafe.Add(a, uint32(a5)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a5)+4)) = uH
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	goto cv
ct:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jV = 2
	*(*uint8)(unsafe.Add(a, uint32(cj)+1)) = uint8(jV)
	jW = *(*int32)(unsafe.Add(a, uint32(ck)))
	fh = Fn449(m, jW, 1084940, 8)
	a = m.M
	if fh != 0 {
		a6 = fh
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jX
	Fn1734(m, j, j+8, 1088096, 1)
	a = m.M
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if jY != 255 {
		uJ = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = uJ
		jZ = Fn1550(m, j+8)
		a = m.M
		a6 = jZ
		goto i
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	j1 = Fn449(m, j0, 1084948, 11)
	a = m.M
	a6 = j1
	goto i
cu:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 10
	fk = 0
	kg = Fn1544(m, e+16, fk, fk)
	a = m.M
	as = kg
	goto e
G:
	j9 = 2
	*(*uint8)(unsafe.Add(a, uint32(cl)+1)) = uint8(j9)
	ka = *(*int32)(unsafe.Add(a, uint32(cm)))
	fi = Fn449(m, ka, 1084959, 7)
	a = m.M
	if fi != 0 {
		as = fi
		goto e
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = kb
	Fn1734(m, e+8, e+16, 1088096, 1)
	a = m.M
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if kc != 255 {
		uL = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = uL
		kd = Fn1550(m, e+16)
		a = m.M
		as = kd
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(cm)))
	if j2&1 != 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fj
	Fn1734(m, e+8, e+16, 1088066, 5)
	a = m.M
cx:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ke == 255 {
		goto cy
	}
	uM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = uM
	kf = Fn1550(m, e+16)
	a = m.M
	as = kf
	goto e
cw:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fj
	Fn1734(m, e+8, e+16, 1088071, 4)
	a = m.M
	goto cx
cy:
	as = 0
	goto e
cz:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Fn1598(m, 0, aw+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	iK = ed
	goto cl
cm:
	fn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fn == -1 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fn + 1
	goto co
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	kx = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(kx)
	fp = 16
	co = b + fp
	ky = m.G0
	k = ky - fp
	m.G0 = k
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if kz == 1 {
		goto cA
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(co)+1)))
	if kA == 1 {
		goto H
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = kB
	Fn1734(m, k, k+8, 1088081, 1)
	a = m.M
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if kC == 255 {
		goto H
	}
	uT = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = uT
	kD = Fn1550(m, k+8)
	a = m.M
	a8 = kD
k:
	m.G0 = k + 16
	if a8 != 0 {
		c = a8
		goto a
	}
	cq = b + 16
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	kM = m.G0
	f = kM - 32
	m.G0 = f
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if kN != 0 {
		goto cB
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+1)))
	if kO == 1 {
		goto I
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = kP
	Fn1734(m, f+8, f+16, 1088081, 1)
	a = m.M
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if kQ == 255 {
		goto I
	}
	uV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = uV
	kR = Fn1550(m, f+16)
	a = m.M
	at = kR
f:
	m.G0 = f + 32
	if at != 0 {
		c = at
		goto a
	}
	uY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uY
	dH = b + 32
	fu = 0
	k0 = m.G0
	ah = k0 - 16
	m.G0 = ah
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if k1 != 0 {
		cs = fu
		goto l
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+1)))
	if k2 == 0 {
		cs = fu
		goto l
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = k4
	Fn1734(m, ah, ah+8, 1088064, 1)
	a = m.M
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if k5 == 255 {
		cs = 0
		goto l
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = uZ
	k6 = Fn1550(m, ah+8)
	a = m.M
	cs = k6
l:
	m.G0 = ah + 16
	c = cs
	goto a
cC:
	c = a7
	goto a
cr:
	*(*int64)(unsafe.Add(a, uint32(a7)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a7)+4)) = uS
	*(*int32)(unsafe.Add(a, uint32(a7))) = 1
	goto cC
cA:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	kE = 2
	*(*uint8)(unsafe.Add(a, uint32(co)+1)) = uint8(kE)
	kF = *(*int32)(unsafe.Add(a, uint32(cp)))
	fq = Fn449(m, kF, 1084940, 8)
	a = m.M
	if fq != 0 {
		a8 = fq
		goto k
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = kG
	Fn1734(m, k, k+8, 1088096, 1)
	a = m.M
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if kH != 255 {
		uU = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = uU
		kI = Fn1550(m, k+8)
		a = m.M
		a8 = kI
		goto k
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	kK = Fn449(m, kJ, 1084966, 12)
	a = m.M
	a8 = kK
	goto k
cB:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 10
	ft = 0
	kZ = Fn1544(m, f+16, ft, ft)
	a = m.M
	at = kZ
	goto f
I:
	kS = 2
	*(*uint8)(unsafe.Add(a, uint32(cq)+1)) = uint8(kS)
	kT = *(*int32)(unsafe.Add(a, uint32(cr)))
	fr = Fn449(m, kT, 1084959, 7)
	a = m.M
	if fr != 0 {
		at = fr
		goto f
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = kU
	Fn1734(m, f+8, f+16, 1088096, 1)
	a = m.M
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if kV != 255 {
		uW = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = uW
		kW = Fn1550(m, f+16)
		a = m.M
		at = kW
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if kL&1 != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fs
	Fn1734(m, f+8, f+16, 1088066, 5)
	a = m.M
cE:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if kX == 255 {
		goto cF
	}
	uX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = uX
	kY = Fn1550(m, f+16)
	a = m.M
	at = kY
	goto f
cD:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fs
	Fn1734(m, f+8, f+16, 1088071, 4)
	a = m.M
	goto cE
cF:
	at = 0
	goto f
cG:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	Fn1598(m, 0, ax+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	iM = ef
	goto ca
cb:
	fw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if fw == -1 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = fw + 1
	goto cd
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	lg = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(lg)
	fy = 8
	ct = b + fy
	fz = 16
	lh = m.G0
	l = lh - fz
	m.G0 = l
	li = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if li == 1 {
		goto cH
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+1)))
	if lj == 1 {
		goto J
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = lk
	Fn1734(m, l, l+8, 1088081, 1)
	a = m.M
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ll == 255 {
		goto J
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = u4
	lm = Fn1550(m, l+8)
	a = m.M
	ba = lm
m:
	m.G0 = l + 16
	if ba != 0 {
		c = ba
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lu != -1 {
		goto cI
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if lv == 1 {
		goto aF
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if lw == 1 {
		goto K
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lx
	ly = m.G0
	az = ly - 16
	m.G0 = az
	lz = *(*int32)(unsafe.Add(a, uint32(b+32)))
	G = *(*int32)(unsafe.Add(a, uint32(lz)))
	iN = *(*int64)(unsafe.Add(a, _consts[9]))
	if iN != 0 {
		ei = iN
		goto cJ
	}
	u6 = *(*int64)(unsafe.Add(a, _consts[10]))
	bU = u6
cK:
	if bU == -1 {
		goto cL
	}
	lA = 0
	eh = bU + 1
	c8 = *(*int64)(unsafe.Add(a, _consts[10]))
	lB = base.B2i32(c8 == bU)
	if c8 == bU {
		goto cM
	}
	iO = c8
cN:
	*(*int64)(unsafe.Add(a, _consts[10])) = iO
	if lB == 0 {
		bU = c8
		goto cK
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eh
	ei = eh
cJ:
	u7 = *(*int64)(unsafe.Add(a, uint32(G)))
	if ei == u7 {
		goto cO
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	lC = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(lC)
	*(*uint8)(unsafe.Add(a, uint32(az)+15)) = uint8(fB)
	if fB != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(G))) = ei
cQ:
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = G
	Fn1703(m, b+24, az+8, 1088081, 1)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fD = lD + -1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = fD
	if fD != 0 {
		goto cR
	}
	lE = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(lE)
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
cR:
	m.G0 = az + 16
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if lF == 255 {
		goto K
	}
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bc = Fn1864(m, 20)
	a = m.M
	if bc != 0 {
		goto cS
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	c = a9
	goto a
cg:
	*(*int64)(unsafe.Add(a, uint32(a9)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = u3
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	goto cT
cH:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ln = 2
	*(*uint8)(unsafe.Add(a, uint32(ct)+1)) = uint8(ln)
	lo = *(*int32)(unsafe.Add(a, uint32(cu)))
	fA = Fn449(m, lo, 1084940, fy)
	a = m.M
	if fA != 0 {
		ba = fA
		goto m
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = lp
	Fn1734(m, l, l+8, 1088096, 1)
	a = m.M
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if lq != 255 {
		u5 = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = u5
		lr = Fn1550(m, l+8)
		a = m.M
		ba = lr
		goto m
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cu)))
	lt = Fn449(m, ls, 1084978, fz)
	a = m.M
	ba = lt
	goto m
h:
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gP = Fn602(m, b+8, n3, n4)
	a = m.M
	if gP != 0 {
		c = gP
		goto a
	}
	vU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vU
	dU = b + 32
	n5 = m.G0
	ai = n5 - 16
	m.G0 = ai
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if n6 == 1 {
		goto cU
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+1)))
	if n7 != 0 {
		goto cV
	}
	dV = 0
L:
	m.G0 = ai + 16
	c = dV
	goto a
cI:
	cz = b + 8
	nR = m.G0
	p = nR - 16
	m.G0 = p
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if nS == 1 {
		goto cW
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+1)))
	if nT == 1 {
		goto M
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = nU
	Fn1734(m, p, p+8, 1088081, 1)
	a = m.M
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if nV == 255 {
		goto M
	}
	vS = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = vS
	nW = Fn1550(m, p+8)
	a = m.M
	bp = nW
n:
	m.G0 = p + 16
	if bp != 0 {
		c = bp
		goto a
	}
	goto h
K:
	lG = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(lG)
	lH = *(*int32)(unsafe.Add(a, uint32(bb)))
	fE = Fn449(m, lH, 1084937, 3)
	a = m.M
	if fE != 0 {
		c = fE
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lI
	lJ = m.G0
	aA = lJ - 16
	m.G0 = aA
	lK = *(*int32)(unsafe.Add(a, uint32(b+32)))
	H = *(*int32)(unsafe.Add(a, uint32(lK)))
	iP = *(*int64)(unsafe.Add(a, _consts[9]))
	if iP != 0 {
		ek = iP
		goto cX
	}
	va = *(*int64)(unsafe.Add(a, _consts[10]))
	bV = va
cY:
	if bV == -1 {
		goto cZ
	}
	lL = 0
	ej = bV + 1
	c9 = *(*int64)(unsafe.Add(a, _consts[10]))
	lM = base.B2i32(c9 == bV)
	if c9 == bV {
		goto c0
	}
	iQ = c9
c1:
	*(*int64)(unsafe.Add(a, _consts[10])) = iQ
	if lM == 0 {
		bV = c9
		goto cY
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = ej
	ek = ej
cX:
	vb = *(*int64)(unsafe.Add(a, uint32(H)))
	if ek == vb {
		goto c2
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(H)+12)))
	lN = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(lN)
	*(*uint8)(unsafe.Add(a, uint32(aA)+15)) = uint8(fF)
	if fF != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(H))) = ek
c4:
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = H
	Fn1703(m, b+24, aA+8, 1088096, 1)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fH = lO + -1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = fH
	if fH != 0 {
		goto c5
	}
	lP = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(lP)
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
c5:
	m.G0 = aA + 16
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if lQ == 255 {
		goto c6
	}
	vc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bd = Fn1864(m, 20)
	a = m.M
	if bd != 0 {
		goto c7
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn1598(m, 0, az+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	iO = eh
	goto cN
cO:
	fC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if fC == -1 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = fC + 1
	goto cQ
c9:
	c = bc
	goto a
cS:
	*(*int64)(unsafe.Add(a, uint32(bc)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bc)+4)) = u9
	*(*int32)(unsafe.Add(a, uint32(bc))) = 1
	goto c9
da:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn1598(m, 0, aA+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	iQ = ej
	goto c1
c2:
	fG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if fG == -1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = fG + 1
	goto c4
c6:
	lR = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lR
	lS = m.G0
	aB = lS - 16
	m.G0 = aB
	lT = *(*int32)(unsafe.Add(a, uint32(b+32)))
	I = *(*int32)(unsafe.Add(a, uint32(lT)))
	iR = *(*int64)(unsafe.Add(a, _consts[9]))
	if iR != 0 {
		em = iR
		goto db
	}
	ve = *(*int64)(unsafe.Add(a, _consts[10]))
	bW = ve
dc:
	if bW == -1 {
		goto dd
	}
	lU = 0
	el = bW + 1
	da = *(*int64)(unsafe.Add(a, _consts[10]))
	lV = base.B2i32(da == bW)
	if da == bW {
		goto de
	}
	iS = da
df:
	*(*int64)(unsafe.Add(a, _consts[10])) = iS
	if lV == 0 {
		bW = da
		goto dc
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = el
	em = el
db:
	vf = *(*int64)(unsafe.Add(a, uint32(I)))
	if em == vf {
		goto dg
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	lW = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(lW)
	*(*uint8)(unsafe.Add(a, uint32(aB)+15)) = uint8(fI)
	if fI != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = em
di:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = I
	Fn1703(m, b+24, aB+8, 1088080, 1)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fK = lX + -1
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = fK
	if fK != 0 {
		goto dj
	}
	lY = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(lY)
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
dj:
	m.G0 = aB + 16
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if lZ == 255 {
		goto dk
	}
	vg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b+32)))
	be = Fn1864(m, 20)
	a = m.M
	if be != 0 {
		goto dl
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	c = bd
	goto a
c7:
	*(*int64)(unsafe.Add(a, uint32(bd)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bd)+4)) = vd
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	goto dm
dn:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	Fn1598(m, 0, aB+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	iS = el
	goto df
dg:
	fJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if fJ == -1 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = fJ + 1
	goto di
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	l2 = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(l2)
	fL = 16
	cv = b + fL
	l3 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	l5 = m.G0
	n = l5 - fL
	m.G0 = n
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if l6 == 1 {
		goto do
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+1)))
	if l7 == 1 {
		goto N
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l8
	Fn1734(m, n, n+8, 1088081, 1)
	a = m.M
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if l9 == 255 {
		goto N
	}
	vi = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = vi
	ma = Fn1550(m, n+8)
	a = m.M
	bf = ma
o:
	m.G0 = n + 16
	if bf != 0 {
		c = bf
		goto a
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if mi != 1 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	fN = b + 32
	fO = 0
	aC = Fn1864(m, 20)
	a = m.M
	if aC != 0 {
		goto dq
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	c = be
	goto a
dl:
	*(*int64)(unsafe.Add(a, uint32(be)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(be)+4)) = vh
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	goto dr
do:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	mb = 2
	*(*uint8)(unsafe.Add(a, uint32(cv)+1)) = uint8(mb)
	mc = *(*int32)(unsafe.Add(a, uint32(cw)))
	fM = Fn449(m, mc, 1084556, 4)
	a = m.M
	if fM != 0 {
		bf = fM
		goto o
	}
	md = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = md
	Fn1734(m, n, n+8, 1088096, 1)
	a = m.M
	me = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if me != 255 {
		vj = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = vj
		mf = Fn1550(m, n+8)
		a = m.M
		bf = mf
		goto o
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cw)))
	mh = Fn449(m, mg, l3, l4)
	a = m.M
	bf = mh
	goto o
dp:
	fP = 16
	cx = b + fP
	mk = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ml = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	mm = m.G0
	o = mm - fP
	m.G0 = o
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if mn == 1 {
		goto ds
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+1)))
	if mo == 1 {
		goto O
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = mp
	Fn1734(m, o, o+8, 1088081, 1)
	a = m.M
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if mq == 255 {
		goto O
	}
	vl = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = vl
	mr = Fn1550(m, o+8)
	a = m.M
	bg = mr
p:
	m.G0 = o + 16
	if bg != 0 {
		c = bg
		goto a
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if mz != 0 {
		goto dt
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if mA == 1 {
		goto P
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mB
	mC = m.G0
	aD = mC - 16
	m.G0 = aD
	mD = *(*int32)(unsafe.Add(a, uint32(b+32)))
	J = *(*int32)(unsafe.Add(a, uint32(mD)))
	iT = *(*int64)(unsafe.Add(a, _consts[9]))
	if iT != 0 {
		eo = iT
		goto du
	}
	vn = *(*int64)(unsafe.Add(a, _consts[10]))
	bX = vn
dv:
	if bX == -1 {
		goto dw
	}
	mE = 0
	en = bX + 1
	db = *(*int64)(unsafe.Add(a, _consts[10]))
	mF = base.B2i32(db == bX)
	if db == bX {
		goto dx
	}
	iU = db
dy:
	*(*int64)(unsafe.Add(a, _consts[10])) = iU
	if mF == 0 {
		bX = db
		goto dv
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = en
	eo = en
du:
	vo = *(*int64)(unsafe.Add(a, uint32(J)))
	if eo == vo {
		goto dz
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	mG = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+12)) = uint8(mG)
	*(*uint8)(unsafe.Add(a, uint32(aD)+15)) = uint8(fS)
	if fS != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(J))) = eo
dB:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = J
	Fn1703(m, b+24, aD+8, 1088081, 1)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fU = mH + -1
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = fU
	if fU != 0 {
		goto dC
	}
	mI = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+12)) = uint8(mI)
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
dC:
	m.G0 = aD + 16
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if mJ == 255 {
		goto P
	}
	vp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bi = Fn1864(m, 20)
	a = m.M
	if bi != 0 {
		goto dD
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	c = aC
	goto a
dq:
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = fO
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fO
	mj = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = mj
	vk = *(*int64)(unsafe.Add(a, uint32(fN)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = vk
	goto dE
ds:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ms = 2
	*(*uint8)(unsafe.Add(a, uint32(cx)+1)) = uint8(ms)
	mt = *(*int32)(unsafe.Add(a, uint32(cy)))
	fQ = Fn449(m, mt, 1084560, 7)
	a = m.M
	if fQ != 0 {
		bg = fQ
		goto p
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = mu
	Fn1734(m, o, o+8, 1088096, 1)
	a = m.M
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if mv != 255 {
		vm = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = vm
		mw = Fn1550(m, o+8)
		a = m.M
		bg = mw
		goto p
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cy)))
	my = Fn449(m, mx, mk, ml)
	a = m.M
	bg = my
	goto p
Q:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gK&65280 == 0 {
		goto h
	}
	if gK&1 != 0 {
		goto h
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nI
	nJ = m.G0
	aL = nJ - 16
	m.G0 = aL
	nK = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Q = *(*int32)(unsafe.Add(a, uint32(nK)))
	i7 = *(*int64)(unsafe.Add(a, _consts[9]))
	if i7 != 0 {
		eE = i7
		goto dF
	}
	vO = *(*int64)(unsafe.Add(a, _consts[10]))
	b3 = vO
dG:
	if b3 == -1 {
		goto dH
	}
	nL = 0
	eD = b3 + 1
	dn = *(*int64)(unsafe.Add(a, _consts[10]))
	nM = base.B2i32(dn == b3)
	if dn == b3 {
		goto dI
	}
	i8 = dn
dJ:
	*(*int64)(unsafe.Add(a, _consts[10])) = i8
	if nM == 0 {
		b3 = dn
		goto dG
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eD
	eE = eD
dF:
	vP = *(*int64)(unsafe.Add(a, uint32(Q)))
	if eE == vP {
		goto dK
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+12)))
	nN = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+12)) = uint8(nN)
	*(*uint8)(unsafe.Add(a, uint32(aL)+15)) = uint8(gL)
	if gL != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(Q))) = eE
dM:
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = Q
	Fn1703(m, b+24, aL+8, 1088064, 1)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gN = nO + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gN
	if gN != 0 {
		goto dN
	}
	nP = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+12)) = uint8(nP)
	*(*int64)(unsafe.Add(a, uint32(Q))) = 0
dN:
	m.G0 = aL + 16
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nQ == 255 {
		goto h
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bo = Fn1864(m, 20)
	a = m.M
	if bo != 0 {
		goto dO
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	gI = b + 32
	gJ = 0
	aK = Fn1864(m, 20)
	a = m.M
	if aK != 0 {
		goto dP
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	mK = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(mK)
	mL = *(*int32)(unsafe.Add(a, uint32(bh)))
	fV = Fn449(m, mL, 1084567, 6)
	a = m.M
	if fV != 0 {
		c = fV
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mM
	mN = m.G0
	aE = mN - 16
	m.G0 = aE
	mO = *(*int32)(unsafe.Add(a, uint32(b+32)))
	K = *(*int32)(unsafe.Add(a, uint32(mO)))
	iV = *(*int64)(unsafe.Add(a, _consts[9]))
	if iV != 0 {
		eq = iV
		goto dQ
	}
	vr = *(*int64)(unsafe.Add(a, _consts[10]))
	bY = vr
dR:
	if bY == -1 {
		goto dS
	}
	mP = 0
	ep = bY + 1
	dc = *(*int64)(unsafe.Add(a, _consts[10]))
	mQ = base.B2i32(dc == bY)
	if dc == bY {
		goto dT
	}
	iW = dc
dU:
	*(*int64)(unsafe.Add(a, _consts[10])) = iW
	if mQ == 0 {
		bY = dc
		goto dR
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = ep
	eq = ep
dQ:
	vs = *(*int64)(unsafe.Add(a, uint32(K)))
	if eq == vs {
		goto dV
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+12)) = uint8(mR)
	*(*uint8)(unsafe.Add(a, uint32(aE)+15)) = uint8(fW)
	if fW != 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(K))) = eq
dX:
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = K
	Fn1703(m, b+24, aE+8, 1088096, 1)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fY = mS + -1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = fY
	if fY != 0 {
		goto dY
	}
	mT = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+12)) = uint8(mT)
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
dY:
	m.G0 = aE + 16
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if mU == 255 {
		goto dZ
	}
	vt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bj = Fn1864(m, 20)
	a = m.M
	if bj != 0 {
		goto d0
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	Fn1598(m, 0, aD+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	iU = en
	goto dy
dz:
	fT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if fT == -1 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = fT + 1
	goto dB
d2:
	c = bi
	goto a
dD:
	*(*int64)(unsafe.Add(a, uint32(bi)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = vq
	*(*int32)(unsafe.Add(a, uint32(bi))) = 1
	goto d2
d3:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Fn1598(m, 0, aE+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	iW = ep
	goto dU
dV:
	fX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if fX == -1 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = fX + 1
	goto dX
dZ:
	aF = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	mV = m.G0
	aG = mV - 16
	m.G0 = aG
	mW = *(*int32)(unsafe.Add(a, uint32(b+32)))
	L = *(*int32)(unsafe.Add(a, uint32(mW)))
	iX = *(*int64)(unsafe.Add(a, _consts[9]))
	if iX != 0 {
		es = iX
		goto d4
	}
	vv = *(*int64)(unsafe.Add(a, _consts[10]))
	bZ = vv
d5:
	if bZ == -1 {
		goto d6
	}
	mX = 0
	er = bZ + 1
	dd = *(*int64)(unsafe.Add(a, _consts[10]))
	mY = base.B2i32(dd == bZ)
	if dd == bZ {
		goto d7
	}
	iY = dd
d8:
	*(*int64)(unsafe.Add(a, _consts[10])) = iY
	if mY == 0 {
		bZ = dd
		goto d5
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = er
	es = er
d4:
	vw = *(*int64)(unsafe.Add(a, uint32(L)))
	if es == vw {
		goto d9
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	mZ = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+12)) = uint8(mZ)
	*(*uint8)(unsafe.Add(a, uint32(aG)+15)) = uint8(fZ)
	if fZ != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(L))) = es
eb:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = L
	Fn1703(m, b+24, aG+8, 1088079, 1)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	f1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f1
	if f1 != 0 {
		goto ec
	}
	m1 = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+12)) = uint8(m1)
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
ec:
	m.G0 = aG + 16
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if m2 == 255 {
		goto ed
	}
	vx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bk = Fn1864(m, 20)
	a = m.M
	if bk != 0 {
		goto ee
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	c = bj
	goto a
d0:
	*(*int64)(unsafe.Add(a, uint32(bj)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bj)+4)) = vu
	*(*int32)(unsafe.Add(a, uint32(bj))) = 1
	goto ef
eg:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	Fn1598(m, 0, aG+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	iY = er
	goto d8
d9:
	f0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if f0 == -1 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f0 + 1
	goto eb
ed:
	if dI != 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	m3 = m.G0
	aH = m3 - 16
	m.G0 = aH
	m4 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	N = *(*int32)(unsafe.Add(a, uint32(m4)))
	iZ = *(*int64)(unsafe.Add(a, _consts[9]))
	if iZ != 0 {
		eu = iZ
		goto ei
	}
	vz = *(*int64)(unsafe.Add(a, _consts[10]))
	b0 = vz
ej:
	if b0 == -1 {
		goto ek
	}
	m5 = 0
	et = b0 + 1
	de = *(*int64)(unsafe.Add(a, _consts[10]))
	m6 = base.B2i32(de == b0)
	if de == b0 {
		goto el
	}
	i0 = de
em:
	*(*int64)(unsafe.Add(a, _consts[10])) = i0
	if m6 == 0 {
		b0 = de
		goto ej
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = et
	eu = et
ei:
	vA = *(*int64)(unsafe.Add(a, uint32(N)))
	if eu == vA {
		goto en
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	m7 = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+12)) = uint8(m7)
	*(*uint8)(unsafe.Add(a, uint32(aH)+15)) = uint8(f2)
	if f2 != 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(N))) = eu
ep:
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = N
	Fn1703(m, b+24, aH+8, 1088097, 1)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f4 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f4
	if f4 != 0 {
		goto eq
	}
	m9 = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+12)) = uint8(m9)
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
eq:
	m.G0 = aH + 16
	na = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if na == 255 {
		goto Q
	}
	vB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bl = Fn1864(m, 20)
	a = m.M
	if bl != 0 {
		goto er
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	c = bk
	goto a
ee:
	*(*int64)(unsafe.Add(a, uint32(bk)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bk)+4)) = vy
	*(*int32)(unsafe.Add(a, uint32(bk))) = 1
	goto es
eh:
	ev = *(*int64)(unsafe.Add(a, uint32(fR)))
	nb = m.G0
	A = nb - 64
	m.G0 = A
	if uint64(ev) < 10000 {
		dg = ev
		dK = 20
		goto et
	}
	df = ev
	dJ = 20
eu:
	f5 = A + 16 + dJ
	f6 = -4
	i1 = 10000
	ew = base.I64_div_u_s(df, i1)
	f7 = base.I32_wrap_i64(df - ew*i1)
	f8 = 65535
	f9 = 100
	ga = base.I32_div_u_s(f7&f8, f9)
	gb = 1
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(ga<<(uint(gb)%32))+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(f5+f6))) = uint16(nc)
	nd = int32(*(*uint16)(unsafe.Add(a, uint32((f7-ga*f9)&f8<<(uint(gb)%32))+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(f5+-2))) = uint16(nd)
	gc = dJ + f6
	if 99999999 < uint64(df) {
		df = ew
		dJ = gc
		goto eu
	}
	dg = ew
	dK = gc
et:
	if uint64(dg) <= 99 {
		dh = dg
		dL = dK
		goto ev
	}
	gd = dK + -2
	ge = base.I32_wrap_i64(dg)
	gf = 65535
	gg = 100
	gh = base.I32_div_u_s(ge&gf, gg)
	ne = int32(*(*uint16)(unsafe.Add(a, uint32((ge-gh*gg)&gf<<1)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(A+16+gd))) = uint16(ne)
	dh = base.I64_extend_i32_u(gh)
	dL = gd
ev:
	if uint64(dh) < 10 {
		goto ew
	}
	gi = dL + -2
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(dh)<<1)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(A+16+gi))) = uint16(nf)
	dM = gi
ex:
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = aF
	Fn1734(m, A+8, A+60, A+16+dM, 20-dM)
	a = m.M
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if nh == 255 {
		dN = 0
		goto ey
	}
	vD = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = vD
	ni = Fn1550(m, A+16)
	a = m.M
	dN = ni
ey:
	m.G0 = A + 64
	if dN != 0 {
		c = dN
		goto a
	}
	if dI == 1 {
		goto R
	}
	dO = fR + 8
	gk = dI<<3 + -8
ez:
	ex = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	nj = m.G0
	aI = nj - 16
	m.G0 = aI
	nk = *(*int32)(unsafe.Add(a, uint32(b+32)))
	O = *(*int32)(unsafe.Add(a, uint32(nk)))
	i2 = *(*int64)(unsafe.Add(a, _consts[9]))
	if i2 != 0 {
		ez = i2
		goto eA
	}
	vE = *(*int64)(unsafe.Add(a, _consts[10]))
	b1 = vE
eB:
	if b1 == -1 {
		goto eC
	}
	nl = 0
	ey = b1 + 1
	di = *(*int64)(unsafe.Add(a, _consts[10]))
	nm = base.B2i32(di == b1)
	if di == b1 {
		goto eD
	}
	i3 = di
eE:
	*(*int64)(unsafe.Add(a, _consts[10])) = i3
	if nm == 0 {
		b1 = di
		goto eB
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = ey
	ez = ey
eA:
	vF = *(*int64)(unsafe.Add(a, uint32(O)))
	if ez == vF {
		goto eF
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(O)+12)))
	nn = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+12)) = uint8(nn)
	*(*uint8)(unsafe.Add(a, uint32(aI)+15)) = uint8(gl)
	if gl != 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(O))) = ez
eH:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = O
	Fn1703(m, b+24, aI+8, 1088081, 1)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gn = no + -1
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gn
	if gn != 0 {
		goto eI
	}
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+12)) = uint8(np)
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
eI:
	m.G0 = aI + 16
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nq != 255 {
		goto eJ
	}
	nr = m.G0
	B = nr - 64
	m.G0 = B
	if uint64(ex) < 10000 {
		dk = ex
		dQ = 20
		goto eK
	}
	dj = ex
	dP = 20
eL:
	gp = B + 16 + dP
	gq = -4
	i4 = 10000
	eA = base.I64_div_u_s(dj, i4)
	gr = base.I32_wrap_i64(dj - eA*i4)
	gs = 65535
	gt = 100
	gu = base.I32_div_u_s(gr&gs, gt)
	gv = 1
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(gu<<(uint(gv)%32))+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(gp+gq))) = uint16(ns)
	nt = int32(*(*uint16)(unsafe.Add(a, uint32((gr-gu*gt)&gs<<(uint(gv)%32))+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(gp+-2))) = uint16(nt)
	gw = dP + gq
	if 99999999 < uint64(dj) {
		dj = eA
		dP = gw
		goto eL
	}
	dk = eA
	dQ = gw
eK:
	if uint64(dk) <= 99 {
		dl = dk
		dR = dQ
		goto eM
	}
	gx = dQ + -2
	gy = base.I32_wrap_i64(dk)
	gz = 65535
	gA = 100
	gB = base.I32_div_u_s(gy&gz, gA)
	nu = int32(*(*uint16)(unsafe.Add(a, uint32((gy-gB*gA)&gz<<1)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(B+16+gx))) = uint16(nu)
	dl = base.I64_extend_i32_u(gB)
	dR = gx
eM:
	if uint64(dl) < 10 {
		goto eN
	}
	gC = dR + -2
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(dl)<<1)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(B+16+gC))) = uint16(nv)
	dS = gC
eO:
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = aF
	Fn1734(m, B+8, B+60, B+16+dS, 20-dS)
	a = m.M
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if nx == 255 {
		dT = 0
		goto eP
	}
	vG = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = vG
	ny = Fn1550(m, B+16)
	a = m.M
	dT = ny
eP:
	m.G0 = B + 64
	if dT != 0 {
		c = dT
		goto a
	}
	gE = gk + -8
	if gE == 0 {
		goto R
	}
	dO = dO + 8
	gk = gE
	goto ez
eQ:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn1598(m, 0, aH+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	i0 = et
	goto em
en:
	f3 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if f3 == -1 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f3 + 1
	goto ep
eR:
	c = bl
	goto a
er:
	*(*int64)(unsafe.Add(a, uint32(bl)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bl)+4)) = vC
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	goto eR
ew:
	gj = dL + -1
	ng = base.I32_wrap_i64(dh) | 48
	*(*uint8)(unsafe.Add(a, uint32(A+16+gj))) = uint8(ng)
	dM = gj
	goto ex
R:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	nz = m.G0
	aJ = nz - 16
	m.G0 = aJ
	nA = *(*int32)(unsafe.Add(a, uint32(b+32)))
	P = *(*int32)(unsafe.Add(a, uint32(nA)))
	i5 = *(*int64)(unsafe.Add(a, _consts[9]))
	if i5 != 0 {
		eC = i5
		goto eS
	}
	vJ = *(*int64)(unsafe.Add(a, _consts[10]))
	b2 = vJ
eT:
	if b2 == -1 {
		goto eU
	}
	nB = 0
	eB = b2 + 1
	dm = *(*int64)(unsafe.Add(a, _consts[10]))
	nC = base.B2i32(dm == b2)
	if dm == b2 {
		goto eV
	}
	i6 = dm
eW:
	*(*int64)(unsafe.Add(a, _consts[10])) = i6
	if nC == 0 {
		b2 = dm
		goto eT
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eB
	eC = eB
eS:
	vK = *(*int64)(unsafe.Add(a, uint32(P)))
	if eC == vK {
		goto eX
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	nD = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+12)) = uint8(nD)
	*(*uint8)(unsafe.Add(a, uint32(aJ)+15)) = uint8(gF)
	if gF != 0 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(P))) = eC
eZ:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = P
	Fn1703(m, b+24, aJ+8, 1088097, 1)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gH = nE + -1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = gH
	if gH != 0 {
		goto e0
	}
	nF = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+12)) = uint8(nF)
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
e0:
	m.G0 = aJ + 16
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nG == 255 {
		goto Q
	}
	vL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bn = Fn1864(m, 20)
	a = m.M
	if bn != 0 {
		goto e1
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	vH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bm = Fn1864(m, 20)
	a = m.M
	if bm != 0 {
		goto e2
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	Fn1598(m, 0, aI+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	i3 = ey
	goto eE
eF:
	gm = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if gm == -1 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gm + 1
	goto eH
eN:
	gD = dR + -1
	nw = base.I32_wrap_i64(dl) | 48
	*(*uint8)(unsafe.Add(a, uint32(B+16+gD))) = uint8(nw)
	dS = gD
	goto eO
e4:
	c = bm
	goto a
e2:
	*(*int64)(unsafe.Add(a, uint32(bm)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bm)+4)) = vI
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	goto e4
e5:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	Fn1598(m, 0, aJ+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	i6 = eB
	goto eW
eX:
	gG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if gG == -1 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = gG + 1
	goto eZ
e6:
	c = bn
	goto a
e1:
	*(*int64)(unsafe.Add(a, uint32(bn)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bn)+4)) = vM
	*(*int32)(unsafe.Add(a, uint32(bn))) = 1
	goto e6
e7:
	c = aK
	goto a
dP:
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = gJ
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = gJ
	nH = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = nH
	vN = *(*int64)(unsafe.Add(a, uint32(gI)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = vN
	goto e7
e8:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	Fn1598(m, 0, aL+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	i8 = eD
	goto dJ
dK:
	gM = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if gM == -1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gM + 1
	goto dM
e9:
	c = bo
	goto a
dO:
	*(*int64)(unsafe.Add(a, uint32(bo)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bo)+4)) = vR
	*(*int32)(unsafe.Add(a, uint32(bo))) = 1
	goto e9
cW:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	nX = 2
	*(*uint8)(unsafe.Add(a, uint32(cz)+1)) = uint8(nX)
	nY = *(*int32)(unsafe.Add(a, uint32(cA)))
	gO = Fn449(m, nY, 1084935, 2)
	a = m.M
	if gO != 0 {
		bp = gO
		goto n
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = nZ
	Fn1734(m, p, p+8, 1088096, 1)
	a = m.M
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if n0 != 255 {
		vT = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = vT
		n1 = Fn1550(m, p+8)
		a = m.M
		bp = n1
		goto n
	}
	n2 = Fn448(m, l0, cA)
	a = m.M
	bp = n2
	goto n
cU:
	Fn80(m, 1083036, 40, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	n8 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = n9
	Fn1734(m, ai, ai+8, 1088064, 1)
	a = m.M
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if oa == 255 {
		dV = 0
		goto L
	}
	vV = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = vV
	ob = Fn1550(m, ai+8)
	a = m.M
	dV = ob
	goto L
fa:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn1598(m, 0, aM+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	ja = eF
	goto bZ
b0:
	gR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if gR == -1 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gR + 1
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	ol = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ol)
	gT = 16
	cB = b + gT
	om = m.G0
	q = om - gT
	m.G0 = q
	on = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if on == 1 {
		goto fb
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+1)))
	if oo == 1 {
		goto S
	}
	op = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = op
	Fn1734(m, q, q+8, 1088081, 1)
	a = m.M
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if oq == 255 {
		goto S
	}
	v0 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = v0
	or = Fn1550(m, q+8)
	a = m.M
	br = or
q:
	m.G0 = q + 16
	if br != 0 {
		c = br
		goto a
	}
	cD = b + 16
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	oA = m.G0
	g = oA - 32
	m.G0 = g
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if oB != 0 {
		goto fc
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+1)))
	if oC == 1 {
		goto T
	}
	oD = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = oD
	Fn1734(m, g+8, g+16, 1088081, 1)
	a = m.M
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if oE == 255 {
		goto T
	}
	v2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = v2
	oF = Fn1550(m, g+16)
	a = m.M
	au = oF
g:
	m.G0 = g + 32
	if au != 0 {
		c = au
		goto a
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gY = Fn603(m, b+16, oO, oP)
	a = m.M
	if gY != 0 {
		c = gY
		goto a
	}
	cF = b + 16
	oQ = m.G0
	h = oQ - 32
	m.G0 = h
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if oR != 0 {
		goto fd
	}
	bs = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	if oS == 1 {
		goto U
	}
	oT = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = oT
	Fn1734(m, h+8, h+16, 1088081, 1)
	a = m.M
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if oU == 255 {
		goto U
	}
	v5 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = v5
	oV = Fn1550(m, h+16)
	a = m.M
	ap = oV
c:
	m.G0 = h + 32
	if ap != 0 {
		c = ap
		goto a
	}
	g1 = 16
	cG = b + g1
	g2 = l0 + g1
	o7 = m.G0
	i = o7 - 32
	m.G0 = i
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if o8 != 0 {
		goto fe
	}
	bt = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	if o9 == 1 {
		goto V
	}
	pa = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = pa
	Fn1734(m, i+8, i+16, 1088081, 1)
	a = m.M
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if pb == 255 {
		goto V
	}
	v8 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = v8
	pc = Fn1550(m, i+16)
	a = m.M
	aq = pc
d:
	m.G0 = i + 32
	if aq != 0 {
		c = aq
		goto a
	}
	wb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wb
	dW = b + 32
	g5 = 0
	po = m.G0
	aj = po - 16
	m.G0 = aj
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if pp != 0 {
		cH = g5
		goto r
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+1)))
	if pq == 0 {
		cH = g5
		goto r
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ps
	Fn1734(m, aj, aj+8, 1088064, 1)
	a = m.M
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if pt == 255 {
		cH = 0
		goto r
	}
	wc = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = wc
	pu = Fn1550(m, aj+8)
	a = m.M
	cH = pu
r:
	m.G0 = aj + 16
	c = cH
	goto a
ff:
	c = bq
	goto a
b5:
	*(*int64)(unsafe.Add(a, uint32(bq)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bq)+4)) = vZ
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	goto ff
fb:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	os = 2
	*(*uint8)(unsafe.Add(a, uint32(cB)+1)) = uint8(os)
	ot = *(*int32)(unsafe.Add(a, uint32(cC)))
	gU = Fn449(m, ot, 1084940, 8)
	a = m.M
	if gU != 0 {
		br = gU
		goto q
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ou
	Fn1734(m, q, q+8, 1088096, 1)
	a = m.M
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ov != 255 {
		v1 = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = v1
		ow = Fn1550(m, q+8)
		a = m.M
		br = ow
		goto q
	}
	ox = *(*int32)(unsafe.Add(a, uint32(cC)))
	oy = Fn449(m, ox, 1085005, 15)
	a = m.M
	br = oy
	goto q
fc:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 10
	gX = 0
	oN = Fn1544(m, g+16, gX, gX)
	a = m.M
	au = oN
	goto g
T:
	oG = 2
	*(*uint8)(unsafe.Add(a, uint32(cD)+1)) = uint8(oG)
	oH = *(*int32)(unsafe.Add(a, uint32(cE)))
	gV = Fn449(m, oH, 1085020, 7)
	a = m.M
	if gV != 0 {
		au = gV
		goto g
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = oI
	Fn1734(m, g+8, g+16, 1088096, 1)
	a = m.M
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if oJ != 255 {
		v3 = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = v3
		oK = Fn1550(m, g+16)
		a = m.M
		au = oK
		goto g
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if oz&1 != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gW
	Fn1734(m, g+8, g+16, 1088066, 5)
	a = m.M
fh:
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if oL == 255 {
		goto fi
	}
	v4 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = v4
	oM = Fn1550(m, g+16)
	a = m.M
	au = oM
	goto g
fg:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gW
	Fn1734(m, g+8, g+16, 1088071, 4)
	a = m.M
	goto fh
fi:
	au = 0
	goto g
fd:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 10
	g0 = 0
	o6 = Fn1544(m, h+16, g0, g0)
	a = m.M
	ap = o6
	goto c
U:
	oW = 2
	*(*uint8)(unsafe.Add(a, uint32(cF)+1)) = uint8(oW)
	oX = *(*int32)(unsafe.Add(a, uint32(bs)))
	gZ = Fn449(m, oX, 1085039, 9)
	a = m.M
	if gZ != 0 {
		ap = gZ
		goto c
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = oY
	Fn1734(m, h+8, h+16, 1088096, 1)
	a = m.M
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if oZ != 255 {
		v6 = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = v6
		o0 = Fn1550(m, h+16)
		a = m.M
		ap = o0
		goto c
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o1 != -1 {
		o2 = Fn448(m, l0, bs)
		a = m.M
		ap = o2
		goto c
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o3
	Fn1734(m, h+8, h+16, 1088075, 4)
	a = m.M
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o4 == 255 {
		ap = 0
		goto c
	}
	v7 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = v7
	o5 = Fn1550(m, h+16)
	a = m.M
	ap = o5
	goto c
fe:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 10
	g4 = 0
	pn = Fn1544(m, i+16, g4, g4)
	a = m.M
	aq = pn
	goto d
V:
	pd = 2
	*(*uint8)(unsafe.Add(a, uint32(cG)+1)) = uint8(pd)
	pe = *(*int32)(unsafe.Add(a, uint32(bt)))
	g3 = Fn449(m, pe, 1085048, 9)
	a = m.M
	if g3 != 0 {
		aq = g3
		goto d
	}
	pf = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = pf
	Fn1734(m, i+8, i+16, 1088096, 1)
	a = m.M
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if pg != 255 {
		v9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = v9
		ph = Fn1550(m, i+16)
		a = m.M
		aq = ph
		goto d
	}
	pi = *(*int32)(unsafe.Add(a, uint32(g2)))
	if pi != -1 {
		pj = Fn448(m, g2, bt)
		a = m.M
		aq = pj
		goto d
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = pk
	Fn1734(m, i+8, i+16, 1088075, 4)
	a = m.M
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if pl == 255 {
		aq = 0
		goto d
	}
	wa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = wa
	pm = Fn1550(m, i+16)
	a = m.M
	aq = pm
	goto d
fj:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn1598(m, 0, aN+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	jc = eH
	goto bO
bP:
	g7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if g7 == -1 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g7 + 1
	goto bR
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	pE = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(pE)
	g9 = 16
	cI = b + g9
	pF = m.G0
	r = pF - g9
	m.G0 = r
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if pG == 1 {
		goto fk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+1)))
	if pH == 1 {
		goto W
	}
	pI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = pI
	Fn1734(m, r, r+8, 1088081, 1)
	a = m.M
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if pJ == 255 {
		goto W
	}
	wh = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = wh
	pK = Fn1550(m, r+8)
	a = m.M
	bv = pK
s:
	m.G0 = r + 16
	if bv != 0 {
		c = bv
		goto a
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if pS != 0 {
		goto fl
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if pT == 1 {
		goto X
	}
	pU = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pU
	pV = m.G0
	aO = pV - 16
	m.G0 = aO
	pW = *(*int32)(unsafe.Add(a, uint32(b+32)))
	T = *(*int32)(unsafe.Add(a, uint32(pW)))
	jd = *(*int64)(unsafe.Add(a, _consts[9]))
	if jd != 0 {
		eK = jd
		goto fm
	}
	wj = *(*int64)(unsafe.Add(a, _consts[10]))
	b6 = wj
fn:
	if b6 == -1 {
		goto fo
	}
	pX = 0
	eJ = b6 + 1
	dq = *(*int64)(unsafe.Add(a, _consts[10]))
	pY = base.B2i32(dq == b6)
	if dq == b6 {
		goto fp
	}
	je = dq
fq:
	*(*int64)(unsafe.Add(a, _consts[10])) = je
	if pY == 0 {
		b6 = dq
		goto fn
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eJ
	eK = eJ
fm:
	wk = *(*int64)(unsafe.Add(a, uint32(T)))
	if eK == wk {
		goto fr
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	pZ = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+12)) = uint8(pZ)
	*(*uint8)(unsafe.Add(a, uint32(aO)+15)) = uint8(hb)
	if hb != 0 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(T))) = eK
ft:
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = T
	Fn1703(m, b+24, aO+8, 1088081, 1)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hd = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = hd
	if hd != 0 {
		goto fu
	}
	p1 = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+12)) = uint8(p1)
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
fu:
	m.G0 = aO + 16
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if p2 == 255 {
		goto X
	}
	wl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bw = Fn1864(m, 20)
	a = m.M
	if bw != 0 {
		goto fv
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	c = bu
	goto a
bU:
	*(*int64)(unsafe.Add(a, uint32(bu)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bu)+4)) = wg
	*(*int32)(unsafe.Add(a, uint32(bu))) = 1
	goto fw
fk:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	pL = 2
	*(*uint8)(unsafe.Add(a, uint32(cI)+1)) = uint8(pL)
	pM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ha = Fn449(m, pM, 1084940, 8)
	a = m.M
	if ha != 0 {
		bv = ha
		goto s
	}
	pN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = pN
	Fn1734(m, r, r+8, 1088096, 1)
	a = m.M
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if pO != 255 {
		wi = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = wi
		pP = Fn1550(m, r+8)
		a = m.M
		bv = pP
		goto s
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	pR = Fn449(m, pQ, 1085057, 11)
	a = m.M
	bv = pR
	goto s
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	hp = b + 32
	hq = 0
	aQ = Fn1864(m, 20)
	a = m.M
	if aQ != 0 {
		goto fx
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	p3 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(p3)
	p4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	he = Fn449(m, p4, 1085068, 6)
	a = m.M
	if he != 0 {
		c = he
		goto a
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p5
	p6 = m.G0
	aP = p6 - 16
	m.G0 = aP
	p7 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	U = *(*int32)(unsafe.Add(a, uint32(p7)))
	jf = *(*int64)(unsafe.Add(a, _consts[9]))
	if jf != 0 {
		eM = jf
		goto fy
	}
	wn = *(*int64)(unsafe.Add(a, _consts[10]))
	b7 = wn
fz:
	if b7 == -1 {
		goto fA
	}
	p8 = 0
	eL = b7 + 1
	dr = *(*int64)(unsafe.Add(a, _consts[10]))
	p9 = base.B2i32(dr == b7)
	if dr == b7 {
		goto fB
	}
	jg = dr
fC:
	*(*int64)(unsafe.Add(a, _consts[10])) = jg
	if p9 == 0 {
		b7 = dr
		goto fz
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eL
	eM = eL
fy:
	wo = *(*int64)(unsafe.Add(a, uint32(U)))
	if eM == wo {
		goto fD
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(U)+12)))
	qa = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+12)) = uint8(qa)
	*(*uint8)(unsafe.Add(a, uint32(aP)+15)) = uint8(hf)
	if hf != 0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(U))) = eM
fF:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = U
	Fn1703(m, b+24, aP+8, 1088096, 1)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hh = qb + -1
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = hh
	if hh != 0 {
		goto fG
	}
	qc = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+12)) = uint8(qc)
	*(*int64)(unsafe.Add(a, uint32(U))) = 0
fG:
	m.G0 = aP + 16
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if qd == 255 {
		goto fH
	}
	wp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bx = Fn1864(m, 20)
	a = m.M
	if bx != 0 {
		goto fI
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	Fn1598(m, 0, aO+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	je = eJ
	goto fq
fr:
	hc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if hc == -1 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = hc + 1
	goto ft
fK:
	c = bw
	goto a
fv:
	*(*int64)(unsafe.Add(a, uint32(bw)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bw)+4)) = wm
	*(*int32)(unsafe.Add(a, uint32(bw))) = 1
	goto fK
fL:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	Fn1598(m, 0, aP+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	jg = eL
	goto fC
fD:
	hg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if hg == -1 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = hg + 1
	goto fF
fH:
	qe = m.G0
	d = qe - 16
	m.G0 = d
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hj
	Fn1734(m, d, d+8, 1088079, 1)
	a = m.M
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if qf == 255 {
		goto fM
	}
	wr = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = wr
	qg = Fn1550(m, d+8)
	a = m.M
	ak = qg
b:
	m.G0 = d + 16
	if ak != 0 {
		c = ak
		goto a
	}
	wv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wv
	dZ = b + 32
	ho = 0
	qp = m.G0
	al = qp - 16
	m.G0 = al
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if qq != 0 {
		cK = ho
		goto t
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+1)))
	if qr == 0 {
		cK = ho
		goto t
	}
	qs = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = qt
	Fn1734(m, al, al+8, 1088064, 1)
	a = m.M
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if qu == 255 {
		cK = 0
		goto t
	}
	ww = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = ww
	qv = Fn1550(m, al+8)
	a = m.M
	cK = qv
t:
	m.G0 = al + 16
	c = cK
	goto a
fN:
	c = bx
	goto a
fI:
	*(*int64)(unsafe.Add(a, uint32(bx)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bx)+4)) = wq
	*(*int32)(unsafe.Add(a, uint32(bx))) = 1
	goto fN
fM:
	if dX == 0 {
		goto fO
	}
	hk = Fn448(m, hi, ar)
	a = m.M
	if hk != 0 {
		ak = hk
		goto b
	}
	if dX == 1 {
		goto Y
	}
	dY = hi + 16
	hl = dX<<4 + -16
fP:
	qh = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = qh
	Fn1734(m, d, d+8, 1088081, 1)
	a = m.M
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if qi == 255 {
		goto fQ
	}
	ws = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ws
	qj = Fn1550(m, d+8)
	a = m.M
	ak = qj
	goto b
fO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hj
	Fn1734(m, d, d+8, 1088097, 1)
	a = m.M
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if qn == 255 {
		goto fR
	}
	wu = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = wu
	qo = Fn1550(m, d+8)
	a = m.M
	ak = qo
	goto b
Y:
	qk = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = qk
	Fn1734(m, d, d+8, 1088097, 1)
	a = m.M
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ql == 255 {
		ak = 0
		goto b
	}
	wt = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = wt
	qm = Fn1550(m, d+8)
	a = m.M
	ak = qm
	goto b
fQ:
	hm = Fn448(m, dY, ar)
	a = m.M
	if hm != 0 {
		ak = hm
		goto b
	}
	hn = hl + -16
	if hn != 0 {
		dY = dY + 16
		hl = hn
		goto fP
	}
	goto Y
fR:
	ak = 0
	goto b
fS:
	c = aQ
	goto a
fx:
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = hq
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = hq
	qw = *(*int32)(unsafe.Add(a, uint32(hp)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = qw
	wx = *(*int64)(unsafe.Add(a, uint32(hp)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = wx
	goto fS
fT:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn1598(m, 0, aR+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	ji = eN
	goto bD
bE:
	hs = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if hs == -1 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = hs + 1
	goto bG
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	qG = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(qG)
	hu = 16
	cL = b + hu
	qH = m.G0
	s = qH - hu
	m.G0 = s
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if qI == 1 {
		goto fU
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+1)))
	if qJ == 1 {
		goto Z
	}
	qK = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = qK
	Fn1734(m, s, s+8, 1088081, 1)
	a = m.M
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if qL == 255 {
		goto Z
	}
	wC = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = wC
	qM = Fn1550(m, s+8)
	a = m.M
	bz = qM
u:
	m.G0 = s + 16
	if bz != 0 {
		c = bz
		goto a
	}
	d0 = 0
	hw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hw&65280 == d0 {
		c = d0
		goto a
	}
	if hw&1 != 0 {
		c = d0
		goto a
	}
	qU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qV
	qW = m.G0
	aS = qW - 16
	m.G0 = aS
	qX = *(*int32)(unsafe.Add(a, uint32(b+32)))
	W = *(*int32)(unsafe.Add(a, uint32(qX)))
	jj = *(*int64)(unsafe.Add(a, _consts[9]))
	if jj != 0 {
		eQ = jj
		goto fV
	}
	wE = *(*int64)(unsafe.Add(a, _consts[10]))
	b9 = wE
fW:
	if b9 == -1 {
		goto fX
	}
	qY = 0
	eP = b9 + 1
	dt = *(*int64)(unsafe.Add(a, _consts[10]))
	qZ = base.B2i32(dt == b9)
	if dt == b9 {
		goto fY
	}
	jk = dt
fZ:
	*(*int64)(unsafe.Add(a, _consts[10])) = jk
	if qZ == 0 {
		b9 = dt
		goto fW
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eP
	eQ = eP
fV:
	wF = *(*int64)(unsafe.Add(a, uint32(W)))
	if eQ == wF {
		goto f0
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(W)+12)))
	q0 = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+12)) = uint8(q0)
	*(*uint8)(unsafe.Add(a, uint32(aS)+15)) = uint8(hx)
	if hx != 0 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(W))) = eQ
f2:
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = W
	Fn1703(m, b+24, aS+8, 1088064, 1)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	hz = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = hz
	if hz != 0 {
		goto f3
	}
	q2 = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+12)) = uint8(q2)
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
f3:
	m.G0 = aS + 16
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if q3 == 255 {
		c = 0
		goto a
	}
	wG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bA = Fn1864(m, 20)
	a = m.M
	if bA != 0 {
		goto f4
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	c = by
	goto a
bJ:
	*(*int64)(unsafe.Add(a, uint32(by)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(by)+4)) = wB
	*(*int32)(unsafe.Add(a, uint32(by))) = 1
	goto f5
fU:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	qN = 2
	*(*uint8)(unsafe.Add(a, uint32(cL)+1)) = uint8(qN)
	qO = *(*int32)(unsafe.Add(a, uint32(cM)))
	hv = Fn449(m, qO, 1084940, 8)
	a = m.M
	if hv != 0 {
		bz = hv
		goto u
	}
	qP = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = qP
	Fn1734(m, s, s+8, 1088096, 1)
	a = m.M
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if qQ != 255 {
		wD = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = wD
		qR = Fn1550(m, s+8)
		a = m.M
		bz = qR
		goto u
	}
	qS = *(*int32)(unsafe.Add(a, uint32(cM)))
	qT = Fn449(m, qS, 1085074, 13)
	a = m.M
	bz = qT
	goto u
f6:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	Fn1598(m, 0, aS+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	jk = eP
	goto fZ
f0:
	hy = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if hy == -1 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = hy + 1
	goto f2
f7:
	c = bA
	goto a
f4:
	*(*int64)(unsafe.Add(a, uint32(bA)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bA)+4)) = wH
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	goto f7
f8:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn1598(m, 0, aT+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	jm = eR
	goto bs
bt:
	hB = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if hB == -1 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = hB + 1
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	rd = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(rd)
	hD = 16
	cN = b + hD
	re = m.G0
	t = re - hD
	m.G0 = t
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if rf == 1 {
		goto f9
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+1)))
	if rg == 1 {
		goto aa
	}
	rh = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = rh
	Fn1734(m, t, t+8, 1088081, 1)
	a = m.M
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ri == 255 {
		goto aa
	}
	wM = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = wM
	rj = Fn1550(m, t+8)
	a = m.M
	bC = rj
v:
	m.G0 = t + 16
	if bC != 0 {
		c = bC
		goto a
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if rr != 0 {
		goto ga
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if rs == 1 {
		goto ab
	}
	rt = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rt
	ru = m.G0
	aU = ru - 16
	m.G0 = aU
	rv = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Y = *(*int32)(unsafe.Add(a, uint32(rv)))
	jn = *(*int64)(unsafe.Add(a, _consts[9]))
	if jn != 0 {
		eV = jn
		goto gb
	}
	wO = *(*int64)(unsafe.Add(a, _consts[10]))
	cb = wO
gc:
	if cb == -1 {
		goto gd
	}
	rw = 0
	eU = cb + 1
	dv = *(*int64)(unsafe.Add(a, _consts[10]))
	rx = base.B2i32(dv == cb)
	if dv == cb {
		goto ge
	}
	jo = dv
gf:
	*(*int64)(unsafe.Add(a, _consts[10])) = jo
	if rx == 0 {
		cb = dv
		goto gc
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eU
	eV = eU
gb:
	wP = *(*int64)(unsafe.Add(a, uint32(Y)))
	if eV == wP {
		goto gg
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+12)))
	ry = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+12)) = uint8(ry)
	*(*uint8)(unsafe.Add(a, uint32(aU)+15)) = uint8(hF)
	if hF != 0 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(Y))) = eV
gi:
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = Y
	Fn1703(m, b+24, aU+8, 1088081, 1)
	a = m.M
	rz = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	hH = rz + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = hH
	if hH != 0 {
		goto gj
	}
	rA = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+12)) = uint8(rA)
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
gj:
	m.G0 = aU + 16
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if rB == 255 {
		goto ab
	}
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bD = Fn1864(m, 20)
	a = m.M
	if bD != 0 {
		goto gk
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	c = bB
	goto a
by:
	*(*int64)(unsafe.Add(a, uint32(bB)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bB)+4)) = wL
	*(*int32)(unsafe.Add(a, uint32(bB))) = 1
	goto gl
f9:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	rk = 2
	*(*uint8)(unsafe.Add(a, uint32(cN)+1)) = uint8(rk)
	rl = *(*int32)(unsafe.Add(a, uint32(cO)))
	hE = Fn449(m, rl, 1084940, 8)
	a = m.M
	if hE != 0 {
		bC = hE
		goto v
	}
	rm = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = rm
	Fn1734(m, t, t+8, 1088096, 1)
	a = m.M
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if rn != 255 {
		wN = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = wN
		ro = Fn1550(m, t+8)
		a = m.M
		bC = ro
		goto v
	}
	rp = *(*int32)(unsafe.Add(a, uint32(cO)))
	rq = Fn449(m, rp, 1085087, 10)
	a = m.M
	bC = rq
	goto v
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	h2 = b + 32
	h3 = 0
	aW = Fn1864(m, 20)
	a = m.M
	if aW != 0 {
		goto gm
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	rC = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(rC)
	rD = *(*int32)(unsafe.Add(a, uint32(cP)))
	hI = Fn449(m, rD, 1085097, 4)
	a = m.M
	if hI != 0 {
		c = hI
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rE
	rF = m.G0
	aV = rF - 16
	m.G0 = aV
	rG = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Z = *(*int32)(unsafe.Add(a, uint32(rG)))
	jp = *(*int64)(unsafe.Add(a, _consts[9]))
	if jp != 0 {
		eX = jp
		goto gn
	}
	wS = *(*int64)(unsafe.Add(a, _consts[10]))
	cc = wS
gp:
	if cc == -1 {
		goto gq
	}
	rH = 0
	eW = cc + 1
	dw = *(*int64)(unsafe.Add(a, _consts[10]))
	rI = base.B2i32(dw == cc)
	if dw == cc {
		goto gr
	}
	jq = dw
gs:
	*(*int64)(unsafe.Add(a, _consts[10])) = jq
	if rI == 0 {
		cc = dw
		goto gp
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = eW
	eX = eW
gn:
	wT = *(*int64)(unsafe.Add(a, uint32(Z)))
	if eX == wT {
		goto gt
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	rJ = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+12)) = uint8(rJ)
	*(*uint8)(unsafe.Add(a, uint32(aV)+15)) = uint8(hJ)
	if hJ != 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(Z))) = eX
gv:
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = Z
	Fn1703(m, b+24, aV+8, 1088096, 1)
	a = m.M
	rK = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = hL
	if hL != 0 {
		goto gw
	}
	rL = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+12)) = uint8(rL)
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
gw:
	m.G0 = aV + 16
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if rM == 255 {
		goto gx
	}
	wU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bE = Fn1864(m, 20)
	a = m.M
	if bE != 0 {
		goto gy
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	Fn1598(m, 0, aU+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	jo = eU
	goto gf
gg:
	hG = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if hG == -1 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = hG + 1
	goto gi
gA:
	c = bD
	goto a
gk:
	*(*int64)(unsafe.Add(a, uint32(bD)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bD)+4)) = wR
	*(*int32)(unsafe.Add(a, uint32(bD))) = 1
	goto gA
gB:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	Fn1598(m, 0, aV+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	jq = eW
	goto gs
gt:
	hK = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if hK == -1 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = hK + 1
	goto gv
gx:
	rN = *(*int32)(unsafe.Add(a, uint32(cP)))
	rO = m.G0
	C = rO - 64
	m.G0 = C
	if uint64(eT) < 10000 {
		dy = eT
		d2 = 20
		goto gC
	}
	dx = eT
	d1 = 20
gD:
	hM = C + 16 + d1
	hN = -4
	jr = 10000
	eY = base.I64_div_u_s(dx, jr)
	hO = base.I32_wrap_i64(dx - eY*jr)
	hP = 65535
	hQ = 100
	hR = base.I32_div_u_s(hO&hP, hQ)
	hS = 1
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(hR<<(uint(hS)%32))+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(hM+hN))) = uint16(rP)
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32((hO-hR*hQ)&hP<<(uint(hS)%32))+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(hM+-2))) = uint16(rQ)
	hT = d1 + hN
	if 99999999 < uint64(dx) {
		dx = eY
		d1 = hT
		goto gD
	}
	dy = eY
	d2 = hT
gC:
	if uint64(dy) <= 99 {
		dz = dy
		d3 = d2
		goto gE
	}
	hU = d2 + -2
	hV = base.I32_wrap_i64(dy)
	hW = 65535
	hX = 100
	hY = base.I32_div_u_s(hV&hW, hX)
	rR = int32(*(*uint16)(unsafe.Add(a, uint32((hV-hY*hX)&hW<<1)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(C+16+hU))) = uint16(rR)
	dz = base.I64_extend_i32_u(hY)
	d3 = hU
gE:
	if uint64(dz) < 10 {
		goto gF
	}
	hZ = d3 + -2
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(dz)<<1)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(C+16+hZ))) = uint16(rS)
	d4 = hZ
gG:
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = rN
	Fn1734(m, C+8, C+60, C+16+d4, 20-d4)
	a = m.M
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if rU == 255 {
		d5 = 0
		goto gH
	}
	wW = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = wW
	rV = Fn1550(m, C+16)
	a = m.M
	d5 = rV
gH:
	m.G0 = C + 64
	if d5 != 0 {
		c = d5
		goto a
	}
	wX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wX
	d6 = b + 32
	h1 = 0
	rW = m.G0
	am = rW - 16
	m.G0 = am
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if rX != 0 {
		cQ = h1
		goto w
	}
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+1)))
	if rY == 0 {
		cQ = h1
		goto w
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = r0
	Fn1734(m, am, am+8, 1088064, 1)
	a = m.M
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if r1 == 255 {
		cQ = 0
		goto w
	}
	wY = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = wY
	r2 = Fn1550(m, am+8)
	a = m.M
	cQ = r2
w:
	m.G0 = am + 16
	c = cQ
	goto a
gI:
	c = bE
	goto a
gy:
	*(*int64)(unsafe.Add(a, uint32(bE)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bE)+4)) = wV
	*(*int32)(unsafe.Add(a, uint32(bE))) = 1
	goto gI
gF:
	h0 = d3 + -1
	rT = base.I32_wrap_i64(dz) | 48
	*(*uint8)(unsafe.Add(a, uint32(C+16+h0))) = uint8(rT)
	d4 = h0
	goto gG
gJ:
	c = aW
	goto a
gm:
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = h3
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = h3
	r3 = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = r3
	wZ = *(*int64)(unsafe.Add(a, uint32(h2)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = wZ
	goto gJ
gK:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn1598(m, 0, aX+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	jt = eZ
	goto bh
bi:
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if h5 == -1 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = h5 + 1
	goto bk
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	sd = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(sd)
	h7 = 16
	cR = b + h7
	se = m.G0
	u = se - h7
	m.G0 = u
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if sf == 1 {
		goto gL
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+1)))
	if sg == 1 {
		goto ac
	}
	sh = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = sh
	Fn1734(m, u, u+8, 1088081, 1)
	a = m.M
	si = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if si == 255 {
		goto ac
	}
	w4 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = w4
	sj = Fn1550(m, u+8)
	a = m.M
	bG = sj
x:
	m.G0 = u + 16
	if bG != 0 {
		c = bG
		goto a
	}
	d7 = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h9&65280 == d7 {
		c = d7
		goto a
	}
	if h9&1 != 0 {
		c = d7
		goto a
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ss
	st = m.G0
	aY = st - 16
	m.G0 = aY
	su = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ab = *(*int32)(unsafe.Add(a, uint32(su)))
	ju = *(*int64)(unsafe.Add(a, _consts[9]))
	if ju != 0 {
		e2 = ju
		goto gM
	}
	w6 = *(*int64)(unsafe.Add(a, _consts[10]))
	ce = w6
gN:
	if ce == -1 {
		goto gO
	}
	sv = 0
	e1 = ce + 1
	dB = *(*int64)(unsafe.Add(a, _consts[10]))
	sw = base.B2i32(dB == ce)
	if dB == ce {
		goto gP
	}
	jv = dB
gQ:
	*(*int64)(unsafe.Add(a, _consts[10])) = jv
	if sw == 0 {
		ce = dB
		goto gN
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = e1
	e2 = e1
gM:
	w7 = *(*int64)(unsafe.Add(a, uint32(ab)))
	if e2 == w7 {
		goto gR
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+12)))
	sx = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+12)) = uint8(sx)
	*(*uint8)(unsafe.Add(a, uint32(aY)+15)) = uint8(ia)
	if ia != 0 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(ab))) = e2
gT:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ab
	Fn1703(m, b+24, aY+8, 1088064, 1)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ic = sy + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ic
	if ic != 0 {
		goto gU
	}
	sz = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+12)) = uint8(sz)
	*(*int64)(unsafe.Add(a, uint32(ab))) = 0
gU:
	m.G0 = aY + 16
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if sA == 255 {
		c = 0
		goto a
	}
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bH = Fn1864(m, 20)
	a = m.M
	if bH != 0 {
		goto gV
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gW:
	c = bF
	goto a
bn:
	*(*int64)(unsafe.Add(a, uint32(bF)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bF)+4)) = w3
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	goto gW
gL:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	sk = 2
	*(*uint8)(unsafe.Add(a, uint32(cR)+1)) = uint8(sk)
	sl = *(*int32)(unsafe.Add(a, uint32(cS)))
	h8 = Fn449(m, sl, 1084940, 8)
	a = m.M
	if h8 != 0 {
		bG = h8
		goto x
	}
	sm = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = sm
	Fn1734(m, u, u+8, 1088096, 1)
	a = m.M
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if sn != 255 {
		w5 = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = w5
		so = Fn1550(m, u+8)
		a = m.M
		bG = so
		goto x
	}
	sp = *(*int32)(unsafe.Add(a, uint32(cS)))
	sq = Fn449(m, sp, 1085101, 7)
	a = m.M
	bG = sq
	goto x
gX:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	Fn1598(m, 0, aY+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gP:
	jv = e1
	goto gQ
gR:
	ib = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ib == -1 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ib + 1
	goto gT
gY:
	c = bH
	goto a
gV:
	*(*int64)(unsafe.Add(a, uint32(bH)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bH)+4)) = w9
	*(*int32)(unsafe.Add(a, uint32(bH))) = 1
	goto gY
gZ:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn1598(m, 0, aZ+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	jx = e3
	goto a6
a7:
	ie = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ie == -1 {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ie + 1
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	sK = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(sK)
	ih = 16
	cT = b + ih
	sL = m.G0
	v = sL - ih
	m.G0 = v
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if sM == 1 {
		goto g0
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1)))
	if sN == 1 {
		goto ad
	}
	sO = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = sO
	Fn1734(m, v, v+8, 1088081, 1)
	a = m.M
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if sP == 255 {
		goto ad
	}
	xe = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = xe
	sQ = Fn1550(m, v+8)
	a = m.M
	bJ = sQ
y:
	m.G0 = v + 16
	if bJ != 0 {
		c = bJ
		goto a
	}
	d8 = 0
	ij = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ij&65280 == d8 {
		c = d8
		goto a
	}
	if ij&1 != 0 {
		c = d8
		goto a
	}
	sY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = sZ
	s0 = m.G0
	a0 = s0 - 16
	m.G0 = a0
	s1 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ad = *(*int32)(unsafe.Add(a, uint32(s1)))
	jy = *(*int64)(unsafe.Add(a, _consts[9]))
	if jy != 0 {
		e6 = jy
		goto g1
	}
	xg = *(*int64)(unsafe.Add(a, _consts[10]))
	cg = xg
g2:
	if cg == -1 {
		goto g3
	}
	s2 = 0
	e5 = cg + 1
	dD = *(*int64)(unsafe.Add(a, _consts[10]))
	s3 = base.B2i32(dD == cg)
	if dD == cg {
		goto g4
	}
	jz = dD
g5:
	*(*int64)(unsafe.Add(a, _consts[10])) = jz
	if s3 == 0 {
		cg = dD
		goto g2
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = e5
	e6 = e5
g1:
	xh = *(*int64)(unsafe.Add(a, uint32(ad)))
	if e6 == xh {
		goto g6
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+12)))
	s4 = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(s4)
	*(*uint8)(unsafe.Add(a, uint32(a0)+15)) = uint8(ik)
	if ik != 0 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(ad))) = e6
g8:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ad
	Fn1703(m, b+24, a0+8, 1088064, 1)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	im = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = im
	if im != 0 {
		goto g9
	}
	s6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(s6)
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
g9:
	m.G0 = a0 + 16
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if s7 == 255 {
		c = 0
		goto a
	}
	xi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b+32)))
	bK = Fn1864(m, 20)
	a = m.M
	if bK != 0 {
		goto ha
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hb:
	c = bI
	goto a
bc:
	*(*int64)(unsafe.Add(a, uint32(bI)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bI)+4)) = xd
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	goto hb
g0:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	sR = 2
	*(*uint8)(unsafe.Add(a, uint32(cT)+1)) = uint8(sR)
	sS = *(*int32)(unsafe.Add(a, uint32(cU)))
	ii = Fn449(m, sS, 1084940, 8)
	a = m.M
	if ii != 0 {
		bJ = ii
		goto y
	}
	sT = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = sT
	Fn1734(m, v, v+8, 1088096, 1)
	a = m.M
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if sU != 255 {
		xf = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = xf
		sV = Fn1550(m, v+8)
		a = m.M
		bJ = sV
		goto y
	}
	sW = *(*int32)(unsafe.Add(a, uint32(cU)))
	sX = Fn449(m, sW, 1085108, 12)
	a = m.M
	bJ = sX
	goto y
hc:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	Fn1598(m, 0, a0+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	jz = e5
	goto g5
g6:
	il = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if il == -1 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = il + 1
	goto g8
hd:
	c = bK
	goto a
ha:
	*(*int64)(unsafe.Add(a, uint32(bK)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bK)+4)) = xj
	*(*int32)(unsafe.Add(a, uint32(bK))) = 1
	goto hd
he:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn1598(m, 0, a1+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	jB = e7
	goto aV
aW:
	io = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if io == -1 {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = io + 1
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	th = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(th)
	iq = 16
	cV = b + iq
	ti = m.G0
	w = ti - iq
	m.G0 = w
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if tj == 1 {
		goto hf
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+1)))
	if tk == 1 {
		goto ae
	}
	tl = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = tl
	Fn1734(m, w, w+8, 1088081, 1)
	a = m.M
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if tm == 255 {
		goto ae
	}
	xo = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = xo
	tn = Fn1550(m, w+8)
	a = m.M
	bM = tn
z:
	m.G0 = w + 16
	if bM != 0 {
		c = bM
		goto a
	}
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if tv != 1 {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	is = b + 32
	it = 0
	a2 = Fn1864(m, 20)
	a = m.M
	if a2 != 0 {
		goto hh
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	c = bL
	goto a
a1:
	*(*int64)(unsafe.Add(a, uint32(bL)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bL)+4)) = xn
	*(*int32)(unsafe.Add(a, uint32(bL))) = 1
	goto hi
hf:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	to = 2
	*(*uint8)(unsafe.Add(a, uint32(cV)+1)) = uint8(to)
	tp = *(*int32)(unsafe.Add(a, uint32(cW)))
	ir = Fn449(m, tp, 1084940, 8)
	a = m.M
	if ir != 0 {
		bM = ir
		goto z
	}
	tq = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = tq
	Fn1734(m, w, w+8, 1088096, 1)
	a = m.M
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if tr != 255 {
		xp = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = xp
		ts = Fn1550(m, w+8)
		a = m.M
		bM = ts
		goto z
	}
	tt = *(*int32)(unsafe.Add(a, uint32(cW)))
	tu = Fn449(m, tt, 1085120, 5)
	a = m.M
	bM = tu
	goto z
hg:
	iu = 16
	cX = b + iu
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	tz = m.G0
	x = tz - iu
	m.G0 = x
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if tA == 1 {
		goto hj
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+1)))
	if tB == 1 {
		goto af
	}
	tC = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = tC
	Fn1734(m, x, x+8, 1088081, 1)
	a = m.M
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if tD == 255 {
		goto af
	}
	xr = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = xr
	tE = Fn1550(m, x+8)
	a = m.M
	bN = tE
A:
	m.G0 = x + 16
	if bN != 0 {
		c = bN
		goto a
	}
	xt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xt
	d9 = b + 32
	iw = 0
	tM = m.G0
	an = tM - 16
	m.G0 = an
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if tN != 0 {
		cZ = iw
		goto B
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+1)))
	if tO == 0 {
		cZ = iw
		goto B
	}
	tP = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = tQ
	Fn1734(m, an, an+8, 1088064, 1)
	a = m.M
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if tR == 255 {
		cZ = 0
		goto B
	}
	xu = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = xu
	tS = Fn1550(m, an+8)
	a = m.M
	cZ = tS
B:
	m.G0 = an + 16
	c = cZ
	goto a
hk:
	c = a2
	goto a
hh:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = it
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = it
	tw = *(*int32)(unsafe.Add(a, uint32(is)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = tw
	xq = *(*int64)(unsafe.Add(a, uint32(is)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = xq
	goto hk
hj:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	tF = 2
	*(*uint8)(unsafe.Add(a, uint32(cX)+1)) = uint8(tF)
	tG = *(*int32)(unsafe.Add(a, uint32(cY)))
	iv = Fn449(m, tG, 1084560, 7)
	a = m.M
	if iv != 0 {
		bN = iv
		goto A
	}
	tH = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = tH
	Fn1734(m, x, x+8, 1088096, 1)
	a = m.M
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if tI != 255 {
		xs = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = xs
		tJ = Fn1550(m, x+8)
		a = m.M
		bN = tJ
		goto A
	}
	tK = *(*int32)(unsafe.Add(a, uint32(cY)))
	tL = Fn449(m, tK, tx, ty)
	a = m.M
	bN = tL
	goto A
hl:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn1598(m, 0, a3+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	jD = e9
	goto aK
aL:
	iy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if iy == -1 {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = iy + 1
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	t2 = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(t2)
	iA = 16
	c0 = b + iA
	t3 = m.G0
	y = t3 - iA
	m.G0 = y
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if t4 == 1 {
		goto hm
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+1)))
	if t5 == 1 {
		goto ag
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = t6
	Fn1734(m, y, y+8, 1088081, 1)
	a = m.M
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if t7 == 255 {
		goto ag
	}
	xz = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = xz
	t8 = Fn1550(m, y+8)
	a = m.M
	bP = t8
C:
	m.G0 = y + 16
	if bP != 0 {
		c = bP
		goto a
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ug != 1 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	iC = b + 32
	iD = 0
	a4 = Fn1864(m, 20)
	a = m.M
	if a4 != 0 {
		goto ho
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hp:
	c = bO
	goto a
aQ:
	*(*int64)(unsafe.Add(a, uint32(bO)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bO)+4)) = xy
	*(*int32)(unsafe.Add(a, uint32(bO))) = 1
	goto hp
hm:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	t9 = 2
	*(*uint8)(unsafe.Add(a, uint32(c0)+1)) = uint8(t9)
	ua = *(*int32)(unsafe.Add(a, uint32(c1)))
	iB = Fn449(m, ua, 1084940, 8)
	a = m.M
	if iB != 0 {
		bP = iB
		goto C
	}
	ub = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ub
	Fn1734(m, y, y+8, 1088096, 1)
	a = m.M
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uc != 255 {
		xA = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = xA
		ud = Fn1550(m, y+8)
		a = m.M
		bP = ud
		goto C
	}
	ue = *(*int32)(unsafe.Add(a, uint32(c1)))
	uf = Fn449(m, ue, 1085125, 10)
	a = m.M
	bP = uf
	goto C
hn:
	iE = 16
	c2 = b + iE
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	uk = m.G0
	z = uk - iE
	m.G0 = z
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if ul == 1 {
		goto hq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+1)))
	if um == 1 {
		goto ah
	}
	un = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = un
	Fn1734(m, z, z+8, 1088081, 1)
	a = m.M
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uo == 255 {
		goto ah
	}
	xC = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = xC
	up = Fn1550(m, z+8)
	a = m.M
	bQ = up
D:
	m.G0 = z + 16
	if bQ != 0 {
		c = bQ
		goto a
	}
	xE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xE
	ea = b + 32
	iG = 0
	ux = m.G0
	ao = ux - 16
	m.G0 = ao
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if uy != 0 {
		c4 = iG
		goto E
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+1)))
	if uz == 0 {
		c4 = iG
		goto E
	}
	uA = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = uB
	Fn1734(m, ao, ao+8, 1088064, 1)
	a = m.M
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if uC == 255 {
		c4 = 0
		goto E
	}
	xF = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = xF
	uD = Fn1550(m, ao+8)
	a = m.M
	c4 = uD
E:
	m.G0 = ao + 16
	c = c4
	goto a
hr:
	c = a4
	goto a
ho:
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = iD
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = iD
	uh = *(*int32)(unsafe.Add(a, uint32(iC)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = uh
	xB = *(*int64)(unsafe.Add(a, uint32(iC)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = xB
	goto hr
hq:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	uq = 2
	*(*uint8)(unsafe.Add(a, uint32(c2)+1)) = uint8(uq)
	ur = *(*int32)(unsafe.Add(a, uint32(c3)))
	iF = Fn449(m, ur, 1084560, 7)
	a = m.M
	if iF != 0 {
		bQ = iF
		goto D
	}
	us = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = us
	Fn1734(m, z, z+8, 1088096, 1)
	a = m.M
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ut != 255 {
		xD = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = xD
		uu = Fn1550(m, z+8)
		a = m.M
		bQ = uu
		goto D
	}
	uv = *(*int32)(unsafe.Add(a, uint32(c3)))
	uw = Fn449(m, uv, ui, uj)
	a = m.M
	bQ = uw
	goto D
}
func Fn635(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, p, q, r, aR, aS, aT, aU, N, O, P, Q, R, S, T, U int64
	var a, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, s, a6, a7, a8 int64
	var a9, t, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, u, bm int64
	var bn, bo, bp, v, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var w, bC, bD, bE, bF, x, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, y, bS, bT, bU, bV, z, bW, g int64
	var A, B, C, D, l, n, bX, bY, bZ, b0, b1, b2, h, i, j, k int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, cA, cB, c, cC, cD, cE, cF, d, cG, cH, cI, cJ, e, cK, cL int32
	var cM, cN, f, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, al, db, am, an, ao, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, ap, dm, aq, ar, as, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, at, dZ, au, av, aw, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ax, ea, ay, az, aA, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, aB, eN int32
	var aC, aD, aE, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aF, eY, aG int32
	var aH, aI, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, aJ, fB, aK, aL, aM, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, aN, fM, aO, aP, aQ, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, E, F, G, H, I, J, fZ, f0 int32
	var K, L int32
	o = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	p = 32
	A = 1797285236
	B = 2036477234
	C = 857760878
	D = 1634760805
	q = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	r = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	aR = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	l = base.I32_wrap_i64(int64(uint64(aR) >> (uint(p) % 64)))
	n = base.I32_wrap_i64(aR)
	aS = o + 3
	bX = base.I32_wrap_i64(int64(uint64(aS) >> (uint(p) % 64)))
	bY = base.I32_wrap_i64(aS)
	aT = o + 2
	bZ = base.I32_wrap_i64(int64(uint64(aT) >> (uint(p) % 64)))
	b0 = base.I32_wrap_i64(aT)
	aU = o + 1
	b1 = base.I32_wrap_i64(int64(uint64(aU) >> (uint(p) % 64)))
	b2 = base.I32_wrap_i64(aU)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	b3 = base.I32_wrap_i64(int64(uint64(o) >> (uint(p) % 64)))
	b4 = base.I32_wrap_i64(o)
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = 6
	ca = D
	cb = C
	cc = B
	cd = A
	ce = D
	cf = C
	cg = B
	ch = A
	ci = D
	cj = C
	ck = B
	cl = A
	N = q
	O = q
	P = r
	Q = r
	R = q
	S = r
	T = q
	U = r
	cm = l
	cn = n
	co = bX
	cp = bY
	cq = l
	cr = n
	cs = bZ
	ct = b0
	cu = l
	cv = n
	cw = b1
	cx = b2
	cy = l
	cz = n
	V = h
	W = i
	X = j
	Y = k
	Z = h
	aa = i
	ab = j
	ac = k
	ad = h
	ae = i
	af = j
	ag = k
	ah = h
	ai = i
	aj = j
	ak = k
	for {
		cA = af + cj
		a = 32
		cB = ag + ci
		aV = base.I64_extend_i32_u(cA)<<(uint(a)%64) | base.I64_extend_i32_u(cB) ^ (base.I64_extend_i32_u(co)<<(uint(a)%64) | base.I64_extend_i32_u(cp))
		c = 16
		cC = base.I32_rotl(base.I32_wrap_i64(int64(uint64(aV)>>(uint(a)%64))), c)
		cD = cC + base.I32_wrap_i64(int64(uint64(U)>>(uint(a)%64)))
		cE = base.I32_rotl(base.I32_wrap_i64(aV), c)
		cF = cE + base.I32_wrap_i64(U)
		aW = base.I64_extend_i32_u(cD)<<(uint(a)%64) | base.I64_extend_i32_u(cF) ^ (base.I64_extend_i32_u(af)<<(uint(a)%64) | base.I64_extend_i32_u(ag))
		d = 12
		cG = base.I32_rotl(base.I32_wrap_i64(int64(uint64(aW)>>(uint(a)%64))), d)
		cH = cG + cA
		cI = base.I32_rotl(base.I32_wrap_i64(aW), d)
		cJ = cI + cB
		aX = base.I64_extend_i32_u(cH)<<(uint(a)%64) | base.I64_extend_i32_u(cJ) ^ (base.I64_extend_i32_u(cC)<<(uint(a)%64) | base.I64_extend_i32_u(cE))
		e = 8
		cK = base.I32_rotl(base.I32_wrap_i64(int64(uint64(aX)>>(uint(a)%64))), e)
		cL = cK + cD
		cM = base.I32_rotl(base.I32_wrap_i64(aX), e)
		cN = cM + cF
		aY = base.I64_extend_i32_u(cL)<<(uint(a)%64) | base.I64_extend_i32_u(cN) ^ (base.I64_extend_i32_u(cG)<<(uint(a)%64) | base.I64_extend_i32_u(cI))
		f = 7
		cO = base.I32_rotl(base.I32_wrap_i64(aY), f)
		cP = ad + cl
		cQ = ae + ck
		aZ = base.I64_extend_i32_u(cP)<<(uint(a)%64) | base.I64_extend_i32_u(cQ) ^ (base.I64_extend_i32_u(cm)<<(uint(a)%64) | base.I64_extend_i32_u(cn))
		cR = base.I32_rotl(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(a)%64))), c)
		cS = cR + base.I32_wrap_i64(int64(uint64(T)>>(uint(a)%64)))
		cT = base.I32_rotl(base.I32_wrap_i64(aZ), c)
		cU = cT + base.I32_wrap_i64(T)
		a0 = base.I64_extend_i32_u(cS)<<(uint(a)%64) | base.I64_extend_i32_u(cU) ^ (base.I64_extend_i32_u(ad)<<(uint(a)%64) | base.I64_extend_i32_u(ae))
		cV = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a0)>>(uint(a)%64))), d)
		cW = cV + cP
		cX = cO + cW
		cY = base.I32_rotl(base.I32_wrap_i64(a0), d)
		cZ = cY + cQ
		a1 = base.I64_extend_i32_u(cW)<<(uint(a)%64) | base.I64_extend_i32_u(cZ) ^ (base.I64_extend_i32_u(cR)<<(uint(a)%64) | base.I64_extend_i32_u(cT))
		c0 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a1)>>(uint(a)%64))), e)
		c1 = c0 + cS
		c2 = base.I32_rotl(base.I32_wrap_i64(a1), e)
		c3 = c2 + cU
		a2 = base.I64_extend_i32_u(c1)<<(uint(a)%64) | base.I64_extend_i32_u(c3) ^ (base.I64_extend_i32_u(cV)<<(uint(a)%64) | base.I64_extend_i32_u(cY))
		c4 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a2)>>(uint(a)%64))), f)
		c5 = c4 + cZ
		a3 = base.I64_extend_i32_u(cX)<<(uint(a)%64) | base.I64_extend_i32_u(c5) ^ (base.I64_extend_i32_u(c2)<<(uint(a)%64) | base.I64_extend_i32_u(cK))
		c6 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a3)>>(uint(a)%64))), c)
		c7 = c6 + cL
		c8 = base.I32_rotl(base.I32_wrap_i64(a3), c)
		c9 = c8 + cN
		a4 = base.I64_extend_i32_u(c7)<<(uint(a)%64) | base.I64_extend_i32_u(c9) ^ (base.I64_extend_i32_u(cO)<<(uint(a)%64) | base.I64_extend_i32_u(c4))
		da = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a4)>>(uint(a)%64))), d)
		al = da + cX
		db = base.I32_rotl(base.I32_wrap_i64(a4), d)
		am = db + c5
		a5 = base.I64_extend_i32_u(al)<<(uint(a)%64) | base.I64_extend_i32_u(am) ^ (base.I64_extend_i32_u(c6)<<(uint(a)%64) | base.I64_extend_i32_u(c8))
		an = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a5)>>(uint(a)%64))), e)
		ao = base.I32_rotl(base.I32_wrap_i64(a5), e)
		s = base.I64_extend_i32_u(an+c7)<<(uint(a)%64) | base.I64_extend_i32_u(ao+c9)
		a6 = s ^ (base.I64_extend_i32_u(da)<<(uint(a)%64) | base.I64_extend_i32_u(db))
		dc = base.I32_rotl(base.I32_wrap_i64(a6), f)
		dd = base.I32_rotl(base.I32_wrap_i64(a2), f)
		de = dd + cH
		df = base.I32_rotl(base.I32_wrap_i64(int64(uint64(aY)>>(uint(a)%64))), f)
		dg = df + cJ
		a7 = base.I64_extend_i32_u(de)<<(uint(a)%64) | base.I64_extend_i32_u(dg) ^ (base.I64_extend_i32_u(cM)<<(uint(a)%64) | base.I64_extend_i32_u(c0))
		dh = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a7)>>(uint(a)%64))), c)
		di = dh + c1
		dj = base.I32_rotl(base.I32_wrap_i64(a7), c)
		dk = dj + c3
		a8 = base.I64_extend_i32_u(di)<<(uint(a)%64) | base.I64_extend_i32_u(dk) ^ (base.I64_extend_i32_u(dd)<<(uint(a)%64) | base.I64_extend_i32_u(df))
		dl = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a8)>>(uint(a)%64))), d)
		ap = dl + de
		dm = base.I32_rotl(base.I32_wrap_i64(a8), d)
		aq = dm + dg
		a9 = base.I64_extend_i32_u(ap)<<(uint(a)%64) | base.I64_extend_i32_u(aq) ^ (base.I64_extend_i32_u(dh)<<(uint(a)%64) | base.I64_extend_i32_u(dj))
		ar = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a9)>>(uint(a)%64))), e)
		as = base.I32_rotl(base.I32_wrap_i64(a9), e)
		t = base.I64_extend_i32_u(ar+di)<<(uint(a)%64) | base.I64_extend_i32_u(as+dk)
		ba = t ^ (base.I64_extend_i32_u(dl)<<(uint(a)%64) | base.I64_extend_i32_u(dm))
		dn = base.I32_rotl(base.I32_wrap_i64(ba), f)
		do = ab + cf
		dp = ac + ce
		bb = base.I64_extend_i32_u(do)<<(uint(a)%64) | base.I64_extend_i32_u(dp) ^ (base.I64_extend_i32_u(cs)<<(uint(a)%64) | base.I64_extend_i32_u(ct))
		dq = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bb)>>(uint(a)%64))), c)
		dr = dq + base.I32_wrap_i64(int64(uint64(P)>>(uint(a)%64)))
		ds = base.I32_rotl(base.I32_wrap_i64(bb), c)
		dt = ds + base.I32_wrap_i64(P)
		bc = base.I64_extend_i32_u(dr)<<(uint(a)%64) | base.I64_extend_i32_u(dt) ^ (base.I64_extend_i32_u(ab)<<(uint(a)%64) | base.I64_extend_i32_u(ac))
		du = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bc)>>(uint(a)%64))), d)
		dv = du + do
		dw = base.I32_rotl(base.I32_wrap_i64(bc), d)
		dx = dw + dp
		bd = base.I64_extend_i32_u(dv)<<(uint(a)%64) | base.I64_extend_i32_u(dx) ^ (base.I64_extend_i32_u(dq)<<(uint(a)%64) | base.I64_extend_i32_u(ds))
		dy = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bd)>>(uint(a)%64))), e)
		dz = dy + dr
		dA = base.I32_rotl(base.I32_wrap_i64(bd), e)
		dB = dA + dt
		be = base.I64_extend_i32_u(dz)<<(uint(a)%64) | base.I64_extend_i32_u(dB) ^ (base.I64_extend_i32_u(du)<<(uint(a)%64) | base.I64_extend_i32_u(dw))
		dC = base.I32_rotl(base.I32_wrap_i64(be), f)
		dD = Z + ch
		dE = aa + cg
		bf = base.I64_extend_i32_u(dD)<<(uint(a)%64) | base.I64_extend_i32_u(dE) ^ (base.I64_extend_i32_u(cq)<<(uint(a)%64) | base.I64_extend_i32_u(cr))
		dF = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bf)>>(uint(a)%64))), c)
		dG = dF + base.I32_wrap_i64(int64(uint64(N)>>(uint(a)%64)))
		dH = base.I32_rotl(base.I32_wrap_i64(bf), c)
		dI = dH + base.I32_wrap_i64(N)
		bg = base.I64_extend_i32_u(dG)<<(uint(a)%64) | base.I64_extend_i32_u(dI) ^ (base.I64_extend_i32_u(Z)<<(uint(a)%64) | base.I64_extend_i32_u(aa))
		dJ = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bg)>>(uint(a)%64))), d)
		dK = dJ + dD
		dL = dC + dK
		dM = base.I32_rotl(base.I32_wrap_i64(bg), d)
		dN = dM + dE
		bh = base.I64_extend_i32_u(dK)<<(uint(a)%64) | base.I64_extend_i32_u(dN) ^ (base.I64_extend_i32_u(dF)<<(uint(a)%64) | base.I64_extend_i32_u(dH))
		dO = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bh)>>(uint(a)%64))), e)
		dP = dO + dG
		dQ = base.I32_rotl(base.I32_wrap_i64(bh), e)
		dR = dQ + dI
		bi = base.I64_extend_i32_u(dP)<<(uint(a)%64) | base.I64_extend_i32_u(dR) ^ (base.I64_extend_i32_u(dJ)<<(uint(a)%64) | base.I64_extend_i32_u(dM))
		dS = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bi)>>(uint(a)%64))), f)
		dT = dS + dN
		bj = base.I64_extend_i32_u(dL)<<(uint(a)%64) | base.I64_extend_i32_u(dT) ^ (base.I64_extend_i32_u(dQ)<<(uint(a)%64) | base.I64_extend_i32_u(dy))
		dU = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bj)>>(uint(a)%64))), c)
		dV = dU + dz
		dW = base.I32_rotl(base.I32_wrap_i64(bj), c)
		dX = dW + dB
		bk = base.I64_extend_i32_u(dV)<<(uint(a)%64) | base.I64_extend_i32_u(dX) ^ (base.I64_extend_i32_u(dC)<<(uint(a)%64) | base.I64_extend_i32_u(dS))
		dY = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bk)>>(uint(a)%64))), d)
		at = dY + dL
		dZ = base.I32_rotl(base.I32_wrap_i64(bk), d)
		au = dZ + dT
		bl = base.I64_extend_i32_u(at)<<(uint(a)%64) | base.I64_extend_i32_u(au) ^ (base.I64_extend_i32_u(dU)<<(uint(a)%64) | base.I64_extend_i32_u(dW))
		av = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bl)>>(uint(a)%64))), e)
		aw = base.I32_rotl(base.I32_wrap_i64(bl), e)
		u = base.I64_extend_i32_u(av+dV)<<(uint(a)%64) | base.I64_extend_i32_u(aw+dX)
		bm = u ^ (base.I64_extend_i32_u(dY)<<(uint(a)%64) | base.I64_extend_i32_u(dZ))
		d0 = base.I32_rotl(base.I32_wrap_i64(bm), f)
		d1 = base.I32_rotl(base.I32_wrap_i64(bi), f)
		d2 = d1 + dv
		d3 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(be)>>(uint(a)%64))), f)
		d4 = d3 + dx
		bn = base.I64_extend_i32_u(d2)<<(uint(a)%64) | base.I64_extend_i32_u(d4) ^ (base.I64_extend_i32_u(dA)<<(uint(a)%64) | base.I64_extend_i32_u(dO))
		d5 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bn)>>(uint(a)%64))), c)
		d6 = d5 + dP
		d7 = base.I32_rotl(base.I32_wrap_i64(bn), c)
		d8 = d7 + dR
		bo = base.I64_extend_i32_u(d6)<<(uint(a)%64) | base.I64_extend_i32_u(d8) ^ (base.I64_extend_i32_u(d1)<<(uint(a)%64) | base.I64_extend_i32_u(d3))
		d9 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bo)>>(uint(a)%64))), d)
		ax = d9 + d2
		ea = base.I32_rotl(base.I32_wrap_i64(bo), d)
		ay = ea + d4
		bp = base.I64_extend_i32_u(ax)<<(uint(a)%64) | base.I64_extend_i32_u(ay) ^ (base.I64_extend_i32_u(d5)<<(uint(a)%64) | base.I64_extend_i32_u(d7))
		az = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bp)>>(uint(a)%64))), e)
		aA = base.I32_rotl(base.I32_wrap_i64(bp), e)
		v = base.I64_extend_i32_u(az+d6)<<(uint(a)%64) | base.I64_extend_i32_u(aA+d8)
		bq = v ^ (base.I64_extend_i32_u(d9)<<(uint(a)%64) | base.I64_extend_i32_u(ea))
		eb = base.I32_rotl(base.I32_wrap_i64(bq), f)
		ec = X + cb
		ed = Y + ca
		br = base.I64_extend_i32_u(ec)<<(uint(a)%64) | base.I64_extend_i32_u(ed) ^ (base.I64_extend_i32_u(cw)<<(uint(a)%64) | base.I64_extend_i32_u(cx))
		ee = base.I32_rotl(base.I32_wrap_i64(int64(uint64(br)>>(uint(a)%64))), c)
		ef = ee + base.I32_wrap_i64(int64(uint64(Q)>>(uint(a)%64)))
		eg = base.I32_rotl(base.I32_wrap_i64(br), c)
		eh = eg + base.I32_wrap_i64(Q)
		bs = base.I64_extend_i32_u(ef)<<(uint(a)%64) | base.I64_extend_i32_u(eh) ^ (base.I64_extend_i32_u(X)<<(uint(a)%64) | base.I64_extend_i32_u(Y))
		ei = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bs)>>(uint(a)%64))), d)
		ej = ei + ec
		ek = base.I32_rotl(base.I32_wrap_i64(bs), d)
		el = ek + ed
		bt = base.I64_extend_i32_u(ej)<<(uint(a)%64) | base.I64_extend_i32_u(el) ^ (base.I64_extend_i32_u(ee)<<(uint(a)%64) | base.I64_extend_i32_u(eg))
		em = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bt)>>(uint(a)%64))), e)
		en = em + ef
		eo = base.I32_rotl(base.I32_wrap_i64(bt), e)
		ep = eo + eh
		bu = base.I64_extend_i32_u(en)<<(uint(a)%64) | base.I64_extend_i32_u(ep) ^ (base.I64_extend_i32_u(ei)<<(uint(a)%64) | base.I64_extend_i32_u(ek))
		eq = base.I32_rotl(base.I32_wrap_i64(bu), f)
		er = V + cd
		es = W + cc
		bv = base.I64_extend_i32_u(er)<<(uint(a)%64) | base.I64_extend_i32_u(es) ^ (base.I64_extend_i32_u(cu)<<(uint(a)%64) | base.I64_extend_i32_u(cv))
		et = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bv)>>(uint(a)%64))), c)
		eu = et + base.I32_wrap_i64(int64(uint64(O)>>(uint(a)%64)))
		ev = base.I32_rotl(base.I32_wrap_i64(bv), c)
		ew = ev + base.I32_wrap_i64(O)
		bw = base.I64_extend_i32_u(eu)<<(uint(a)%64) | base.I64_extend_i32_u(ew) ^ (base.I64_extend_i32_u(V)<<(uint(a)%64) | base.I64_extend_i32_u(W))
		ex = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bw)>>(uint(a)%64))), d)
		ey = ex + er
		ez = eq + ey
		eA = base.I32_rotl(base.I32_wrap_i64(bw), d)
		eB = eA + es
		bx = base.I64_extend_i32_u(ey)<<(uint(a)%64) | base.I64_extend_i32_u(eB) ^ (base.I64_extend_i32_u(et)<<(uint(a)%64) | base.I64_extend_i32_u(ev))
		eC = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bx)>>(uint(a)%64))), e)
		eD = eC + eu
		eE = base.I32_rotl(base.I32_wrap_i64(bx), e)
		eF = eE + ew
		by = base.I64_extend_i32_u(eD)<<(uint(a)%64) | base.I64_extend_i32_u(eF) ^ (base.I64_extend_i32_u(ex)<<(uint(a)%64) | base.I64_extend_i32_u(eA))
		eG = base.I32_rotl(base.I32_wrap_i64(int64(uint64(by)>>(uint(a)%64))), f)
		eH = eG + eB
		bz = base.I64_extend_i32_u(ez)<<(uint(a)%64) | base.I64_extend_i32_u(eH) ^ (base.I64_extend_i32_u(eE)<<(uint(a)%64) | base.I64_extend_i32_u(em))
		eI = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bz)>>(uint(a)%64))), c)
		eJ = eI + en
		eK = base.I32_rotl(base.I32_wrap_i64(bz), c)
		eL = eK + ep
		bA = base.I64_extend_i32_u(eJ)<<(uint(a)%64) | base.I64_extend_i32_u(eL) ^ (base.I64_extend_i32_u(eq)<<(uint(a)%64) | base.I64_extend_i32_u(eG))
		eM = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bA)>>(uint(a)%64))), d)
		aB = eM + ez
		eN = base.I32_rotl(base.I32_wrap_i64(bA), d)
		aC = eN + eH
		bB = base.I64_extend_i32_u(aB)<<(uint(a)%64) | base.I64_extend_i32_u(aC) ^ (base.I64_extend_i32_u(eI)<<(uint(a)%64) | base.I64_extend_i32_u(eK))
		aD = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bB)>>(uint(a)%64))), e)
		aE = base.I32_rotl(base.I32_wrap_i64(bB), e)
		w = base.I64_extend_i32_u(aD+eJ)<<(uint(a)%64) | base.I64_extend_i32_u(aE+eL)
		bC = w ^ (base.I64_extend_i32_u(eM)<<(uint(a)%64) | base.I64_extend_i32_u(eN))
		eO = base.I32_rotl(base.I32_wrap_i64(bC), f)
		eP = base.I32_rotl(base.I32_wrap_i64(by), f)
		eQ = eP + ej
		eR = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bu)>>(uint(a)%64))), f)
		eS = eR + el
		bD = base.I64_extend_i32_u(eQ)<<(uint(a)%64) | base.I64_extend_i32_u(eS) ^ (base.I64_extend_i32_u(eo)<<(uint(a)%64) | base.I64_extend_i32_u(eC))
		eT = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bD)>>(uint(a)%64))), c)
		eU = eT + eD
		eV = base.I32_rotl(base.I32_wrap_i64(bD), c)
		eW = eV + eF
		bE = base.I64_extend_i32_u(eU)<<(uint(a)%64) | base.I64_extend_i32_u(eW) ^ (base.I64_extend_i32_u(eP)<<(uint(a)%64) | base.I64_extend_i32_u(eR))
		eX = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bE)>>(uint(a)%64))), d)
		aF = eX + eQ
		eY = base.I32_rotl(base.I32_wrap_i64(bE), d)
		aG = eY + eS
		bF = base.I64_extend_i32_u(aF)<<(uint(a)%64) | base.I64_extend_i32_u(aG) ^ (base.I64_extend_i32_u(eT)<<(uint(a)%64) | base.I64_extend_i32_u(eV))
		aH = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bF)>>(uint(a)%64))), e)
		aI = base.I32_rotl(base.I32_wrap_i64(bF), e)
		x = base.I64_extend_i32_u(aH+eU)<<(uint(a)%64) | base.I64_extend_i32_u(aI+eW)
		bG = x ^ (base.I64_extend_i32_u(eX)<<(uint(a)%64) | base.I64_extend_i32_u(eY))
		eZ = base.I32_rotl(base.I32_wrap_i64(bG), f)
		e0 = aj + b7
		e1 = ak + b8
		bH = base.I64_extend_i32_u(e0)<<(uint(a)%64) | base.I64_extend_i32_u(e1) ^ (base.I64_extend_i32_u(b3)<<(uint(a)%64) | base.I64_extend_i32_u(b4))
		e2 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bH)>>(uint(a)%64))), c)
		e3 = e2 + base.I32_wrap_i64(int64(uint64(S)>>(uint(a)%64)))
		e4 = base.I32_rotl(base.I32_wrap_i64(bH), c)
		e5 = e4 + base.I32_wrap_i64(S)
		bI = base.I64_extend_i32_u(e3)<<(uint(a)%64) | base.I64_extend_i32_u(e5) ^ (base.I64_extend_i32_u(aj)<<(uint(a)%64) | base.I64_extend_i32_u(ak))
		e6 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bI)>>(uint(a)%64))), d)
		e7 = e6 + e0
		e8 = base.I32_rotl(base.I32_wrap_i64(bI), d)
		e9 = e8 + e1
		bJ = base.I64_extend_i32_u(e7)<<(uint(a)%64) | base.I64_extend_i32_u(e9) ^ (base.I64_extend_i32_u(e2)<<(uint(a)%64) | base.I64_extend_i32_u(e4))
		fa = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bJ)>>(uint(a)%64))), e)
		fb = fa + e3
		fc = base.I32_rotl(base.I32_wrap_i64(bJ), e)
		fd = fc + e5
		bK = base.I64_extend_i32_u(fb)<<(uint(a)%64) | base.I64_extend_i32_u(fd) ^ (base.I64_extend_i32_u(e6)<<(uint(a)%64) | base.I64_extend_i32_u(e8))
		fe = base.I32_rotl(base.I32_wrap_i64(bK), f)
		ff = ah + b5
		fg = ai + b6
		bL = base.I64_extend_i32_u(ff)<<(uint(a)%64) | base.I64_extend_i32_u(fg) ^ (base.I64_extend_i32_u(cy)<<(uint(a)%64) | base.I64_extend_i32_u(cz))
		fh = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bL)>>(uint(a)%64))), c)
		fi = fh + base.I32_wrap_i64(int64(uint64(R)>>(uint(a)%64)))
		fj = base.I32_rotl(base.I32_wrap_i64(bL), c)
		fk = fj + base.I32_wrap_i64(R)
		bM = base.I64_extend_i32_u(fi)<<(uint(a)%64) | base.I64_extend_i32_u(fk) ^ (base.I64_extend_i32_u(ah)<<(uint(a)%64) | base.I64_extend_i32_u(ai))
		fl = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bM)>>(uint(a)%64))), d)
		fm = fl + ff
		fn = fe + fm
		fo = base.I32_rotl(base.I32_wrap_i64(bM), d)
		fp = fo + fg
		bN = base.I64_extend_i32_u(fm)<<(uint(a)%64) | base.I64_extend_i32_u(fp) ^ (base.I64_extend_i32_u(fh)<<(uint(a)%64) | base.I64_extend_i32_u(fj))
		fq = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bN)>>(uint(a)%64))), e)
		fr = fq + fi
		fs = base.I32_rotl(base.I32_wrap_i64(bN), e)
		ft = fs + fk
		bO = base.I64_extend_i32_u(fr)<<(uint(a)%64) | base.I64_extend_i32_u(ft) ^ (base.I64_extend_i32_u(fl)<<(uint(a)%64) | base.I64_extend_i32_u(fo))
		fu = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bO)>>(uint(a)%64))), f)
		fv = fu + fp
		bP = base.I64_extend_i32_u(fn)<<(uint(a)%64) | base.I64_extend_i32_u(fv) ^ (base.I64_extend_i32_u(fs)<<(uint(a)%64) | base.I64_extend_i32_u(fa))
		fw = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bP)>>(uint(a)%64))), c)
		fx = fw + fb
		fy = base.I32_rotl(base.I32_wrap_i64(bP), c)
		fz = fy + fd
		bQ = base.I64_extend_i32_u(fx)<<(uint(a)%64) | base.I64_extend_i32_u(fz) ^ (base.I64_extend_i32_u(fe)<<(uint(a)%64) | base.I64_extend_i32_u(fu))
		fA = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bQ)>>(uint(a)%64))), d)
		aJ = fA + fn
		fB = base.I32_rotl(base.I32_wrap_i64(bQ), d)
		aK = fB + fv
		bR = base.I64_extend_i32_u(aJ)<<(uint(a)%64) | base.I64_extend_i32_u(aK) ^ (base.I64_extend_i32_u(fw)<<(uint(a)%64) | base.I64_extend_i32_u(fy))
		aL = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bR)>>(uint(a)%64))), e)
		aM = base.I32_rotl(base.I32_wrap_i64(bR), e)
		y = base.I64_extend_i32_u(aL+fx)<<(uint(a)%64) | base.I64_extend_i32_u(aM+fz)
		bS = y ^ (base.I64_extend_i32_u(fA)<<(uint(a)%64) | base.I64_extend_i32_u(fB))
		fC = base.I32_rotl(base.I32_wrap_i64(bS), f)
		fD = base.I32_rotl(base.I32_wrap_i64(bO), f)
		fE = fD + e7
		fF = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bK)>>(uint(a)%64))), f)
		fG = fF + e9
		bT = base.I64_extend_i32_u(fE)<<(uint(a)%64) | base.I64_extend_i32_u(fG) ^ (base.I64_extend_i32_u(fc)<<(uint(a)%64) | base.I64_extend_i32_u(fq))
		fH = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bT)>>(uint(a)%64))), c)
		fI = fH + fr
		fJ = base.I32_rotl(base.I32_wrap_i64(bT), c)
		fK = fJ + ft
		bU = base.I64_extend_i32_u(fI)<<(uint(a)%64) | base.I64_extend_i32_u(fK) ^ (base.I64_extend_i32_u(fD)<<(uint(a)%64) | base.I64_extend_i32_u(fF))
		fL = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bU)>>(uint(a)%64))), d)
		aN = fL + fE
		fM = base.I32_rotl(base.I32_wrap_i64(bU), d)
		aO = fM + fG
		bV = base.I64_extend_i32_u(aN)<<(uint(a)%64) | base.I64_extend_i32_u(aO) ^ (base.I64_extend_i32_u(fH)<<(uint(a)%64) | base.I64_extend_i32_u(fJ))
		aP = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bV)>>(uint(a)%64))), e)
		aQ = base.I32_rotl(base.I32_wrap_i64(bV), e)
		z = base.I64_extend_i32_u(aP+fI)<<(uint(a)%64) | base.I64_extend_i32_u(aQ+fK)
		bW = z ^ (base.I64_extend_i32_u(fL)<<(uint(a)%64) | base.I64_extend_i32_u(fM))
		fN = base.I32_rotl(base.I32_wrap_i64(bW), f)
		fO = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a6)>>(uint(a)%64))), f)
		fP = base.I32_rotl(base.I32_wrap_i64(int64(uint64(ba)>>(uint(a)%64))), f)
		fQ = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bm)>>(uint(a)%64))), f)
		fR = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bq)>>(uint(a)%64))), f)
		fS = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bC)>>(uint(a)%64))), f)
		fT = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bG)>>(uint(a)%64))), f)
		fU = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bS)>>(uint(a)%64))), f)
		fV = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bW)>>(uint(a)%64))), f)
		fW = b9 + -1
		if fW != 0 {
			b3 = aM
			b4 = aP
			b5 = aJ
			b6 = aK
			b7 = aN
			b8 = aO
			b9 = fW
			ca = aG
			cb = aF
			cc = aC
			cd = aB
			ce = ay
			cf = ax
			cg = au
			ch = at
			ci = aq
			cj = ap
			ck = am
			cl = al
			N = v
			O = x
			P = u
			Q = w
			R = z
			S = y
			T = t
			U = s
			cm = as
			cn = an
			co = ao
			cp = ar
			cq = aA
			cr = av
			cs = aw
			ct = az
			cu = aI
			cv = aD
			cw = aE
			cx = aH
			cy = aQ
			cz = aL
			V = eO
			W = fT
			X = eZ
			Y = fS
			Z = d0
			aa = fR
			ab = eb
			ac = fQ
			ad = dc
			ae = fP
			af = dn
			ag = fO
			ah = fC
			ai = fV
			aj = fN
			ak = fU
			continue
		}
		break
		break
	}
	fX = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	fY = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = o + 4
	*(*int32)(unsafe.Add(b, uint32(l1)+252)) = as + l
	*(*int32)(unsafe.Add(b, uint32(l1)+248)) = an + n
	*(*int32)(unsafe.Add(b, uint32(l1)+244)) = ao + bX
	*(*int32)(unsafe.Add(b, uint32(l1)+240)) = ar + bY
	*(*int32)(unsafe.Add(b, uint32(l1)+220)) = dc + h
	*(*int32)(unsafe.Add(b, uint32(l1)+216)) = fP + i
	*(*int32)(unsafe.Add(b, uint32(l1)+212)) = dn + j
	*(*int32)(unsafe.Add(b, uint32(l1)+208)) = fO + k
	E = 1797285236
	*(*int32)(unsafe.Add(b, uint32(l1)+204)) = al + E
	F = 2036477234
	*(*int32)(unsafe.Add(b, uint32(l1)+200)) = am + F
	G = 857760878
	*(*int32)(unsafe.Add(b, uint32(l1)+196)) = ap + G
	H = 1634760805
	*(*int32)(unsafe.Add(b, uint32(l1)+192)) = aq + H
	*(*int32)(unsafe.Add(b, uint32(l1)+188)) = aA + l
	*(*int32)(unsafe.Add(b, uint32(l1)+184)) = av + n
	*(*int32)(unsafe.Add(b, uint32(l1)+180)) = aw + bZ
	*(*int32)(unsafe.Add(b, uint32(l1)+176)) = az + b0
	*(*int32)(unsafe.Add(b, uint32(l1)+156)) = d0 + h
	*(*int32)(unsafe.Add(b, uint32(l1)+152)) = fR + i
	*(*int32)(unsafe.Add(b, uint32(l1)+148)) = eb + j
	*(*int32)(unsafe.Add(b, uint32(l1)+144)) = fQ + k
	*(*int32)(unsafe.Add(b, uint32(l1)+140)) = at + E
	*(*int32)(unsafe.Add(b, uint32(l1)+136)) = au + F
	*(*int32)(unsafe.Add(b, uint32(l1)+132)) = ax + G
	*(*int32)(unsafe.Add(b, uint32(l1)+128)) = ay + H
	*(*int32)(unsafe.Add(b, uint32(l1)+124)) = aI + l
	*(*int32)(unsafe.Add(b, uint32(l1)+120)) = aD + n
	*(*int32)(unsafe.Add(b, uint32(l1)+116)) = aE + b1
	*(*int32)(unsafe.Add(b, uint32(l1)+112)) = aH + b2
	*(*int32)(unsafe.Add(b, uint32(l1)+92)) = eO + h
	*(*int32)(unsafe.Add(b, uint32(l1)+88)) = fT + i
	*(*int32)(unsafe.Add(b, uint32(l1)+84)) = eZ + j
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = fS + k
	*(*int32)(unsafe.Add(b, uint32(l1)+76)) = aB + E
	*(*int32)(unsafe.Add(b, uint32(l1)+72)) = aC + F
	*(*int32)(unsafe.Add(b, uint32(l1)+68)) = aF + G
	*(*int32)(unsafe.Add(b, uint32(l1)+64)) = aG + H
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = fC + h
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = fV + i
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = fN + j
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = fU + k
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = aJ + E
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aK + F
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = aN + G
	*(*int32)(unsafe.Add(b, uint32(l1))) = aO + H
	I = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+232)) = I + base.I32_wrap_i64(t)
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+224)) = J + base.I32_wrap_i64(s)
	*(*int32)(unsafe.Add(b, uint32(l1)+168)) = I + base.I32_wrap_i64(v)
	*(*int32)(unsafe.Add(b, uint32(l1)+160)) = J + base.I32_wrap_i64(u)
	*(*int32)(unsafe.Add(b, uint32(l1)+104)) = I + base.I32_wrap_i64(x)
	*(*int32)(unsafe.Add(b, uint32(l1)+96)) = J + base.I32_wrap_i64(w)
	fZ = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l1)+60)) = fZ + aQ
	f0 = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = f0 + aL
	*(*int32)(unsafe.Add(b, uint32(l1)+52)) = fY + aM
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = fX + aP
	*(*int32)(unsafe.Add(b, uint32(l1)+40)) = I + base.I32_wrap_i64(z)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = J + base.I32_wrap_i64(y)
	K = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = 32
	*(*int32)(unsafe.Add(b, uint32(l1)+228)) = K + base.I32_wrap_i64(int64(uint64(s)>>(uint(g)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+164)) = K + base.I32_wrap_i64(int64(uint64(u)>>(uint(g)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+100)) = K + base.I32_wrap_i64(int64(uint64(w)>>(uint(g)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = K + base.I32_wrap_i64(int64(uint64(y)>>(uint(g)%64)))
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l1)+236)) = L + base.I32_wrap_i64(int64(uint64(t)>>(uint(g)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+172)) = L + base.I32_wrap_i64(int64(uint64(v)>>(uint(g)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+108)) = L + base.I32_wrap_i64(int64(uint64(x)>>(uint(g)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = L + base.I32_wrap_i64(int64(uint64(z)>>(uint(g)%64)))
	return
}
func Fn745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var iN, b, ay, iO, dU, iP, iQ, iR, bt, dV, iS, T, dW, iT, dX, dY int32
	var iU, dZ, d0, iV, d1, d2, iW, d3, d4, iX, d5, bu, az, iY, iZ, d6 int32
	var d7, aA, bv, d8, d9, ea, aB, eb, aC, ec, i0, i1, i2, ed, i3, aD int32
	var B, ee, bw, bx, ef, eg, by, i4, eh, ei, i5, ej, i6, ek, el, i7 int32
	var i8, i9, bz, U, bA, ja, q, c, jb, jc, af, ag, em, en, eo, bB int32
	var bC, bD, ep, jd, eq, er, bE, bF, je, es, aE, et, jf, eu, jg, aF int32
	var ev, g, bG, jh, r, d, ji, jj, ah, ai, ew, ex, ey, bH, bI, bJ int32
	var ez, jk, eA, eB, bK, bL, jl, eC, aG, eD, jm, eE, jn, aH, eF, aI int32
	var eG, bM, aJ, V, bN, eH, eI, bO, aj, aK, jo, eJ, jp, jq, jr, bP int32
	var eK, eL, eM, eN, js, s, e, jt, ju, ak, al, eO, eP, eQ, bQ, bR int32
	var bS, eR, jv, eS, eT, bT, bU, jw, eU, aL, eV, jx, eW, jy, aM, eX int32
	var aN, bV, jz, jA, jB, jC, aO, jD, t, f, jE, jF, am, an, eY, eZ int32
	var e0, bW, bX, bY, e1, jG, e2, e3, bZ, b0, jH, e4, aP, e5, jI, e6 int32
	var jJ, aQ, e7, h, aR, aS, e8, e9, jK, jL, b1, jM, w, jN, jO, x int32
	var jP, b2, b3, jQ, jR, jS, y, jT, jU, fa, W, aT, jV, X, jW, fb int32
	var fc, b4, aU, z, jX, fd, jY, jZ, ao, ap, aq, ar, fe, ff, j0, fg int32
	var fh, b5, b6, b7, b8, b9, ca, cb, C, j1, fi, j2, j3, aV, aW, aX int32
	var aY, j4, fj, j5, aZ, D, fk, cc, cd, fl, fm, ce, j6, fn, fo, j7 int32
	var fp, j8, E, a0, fq, fr, j9, ka, kb, cf, cg, ch, fs, ft, kc, ci int32
	var Y, cj, fu, kd, ke, kf, ck, cl, cm, fv, fw, kg, cn, a1, kh, ki int32
	var a2, kj, kk, a3, kl, km, a4, kn, ko, fx, kp, fy, kq, kr, a5, F int32
	var fz, co, cp, fA, fB, cq, ks, fC, fD, kt, fE, ku, fF, kv, kw, a6 int32
	var G, fG, cr, cs, fH, fI, ct, kx, fJ, fK, ky, fL, kz, fM, kA, a7 int32
	var H, fN, cu, cv, fO, fP, cw, kB, fQ, fR, kC, fS, kD, fT, kE, a8 int32
	var I, fU, cx, cy, fV, fW, cz, kF, fX, fY, kG, fZ, kH, f0, i, cA int32
	var f1, kI, f2, f3, kJ, f4, f5, kK, f6, kL, f7, j, kM, cB, cC, cD int32
	var f8, f9, kN, ga, kO, kP, gb, a9, cE, gc, kQ, kR, kS, cF, cG, cH int32
	var gd, ge, kT, ba, kU, kV, gf, cI, kW, kX, bb, kY, kZ, bc, gg, k int32
	var bd, be, gh, gi, k0, cJ, cK, k1, k2, k3, gj, k4, gk, k5, bf, J int32
	var gl, cL, cM, gm, gn, cN, k6, gp, gq, k7, gr, gs, k8, gt, k9, bg int32
	var K, gu, cO, cP, gv, gw, cQ, la, gx, gy, lb, gz, gA, lc, gB, l int32
	var cR, gC, ld, gD, gE, le, gF, gG, lf, gH, lg, gI, gJ, lh, gK, li int32
	var bh, L, gL, cS, cT, gM, gN, cU, lj, gO, gP, lk, gQ, gR, ll, gS int32
	var lm, bi, N, gT, cV, cW, gU, gV, cX, ln, gW, gX, lo, gY, cY, lp int32
	var gZ, g0, cZ, lq, g1, g2, c0, lr, g3, g4, c1, ls, g5, Z, o, aa int32
	var g6, lt, bj, lu, lv, c2, c3, lw, g7, u, g8, g9, c4, c5, lx, c6 int32
	var ha, ly, c7, lz, hb, hc, hd, c8, lA, he, c9, da, db, lB, hf, ab int32
	var p, hg, lC, bk, lD, lE, dc, dd, lF, hh, v, hi, hj, de, df, lG int32
	var dg, hk, lH, dh, lI, hl, hm, hn, di, lJ, ho, dj, dk, dl, lK, hp int32
	var ac, as, dm, dn, hq, lL, do, lM, hr, lN, dp, dq, hs, lO, dr, lP int32
	var ht, lQ, bl, at, lR, lS, hu, n, ds, hv, lT, hw, hx, lU, hy, hz int32
	var lV, hA, lW, hB, hC, hD, hE, lX, hF, lY, lZ, bm, O, hG, dt, du int32
	var hH, hI, dv, l2, hJ, hK, l3, hL, hM, l4, hN, l5, l6, bn, P, hO int32
	var dw, dx, hP, hQ, dy, l7, hR, hS, l8, hT, hU, l9, hV, ma, bo, Q int32
	var hW, dz, dA, hX, hY, dB, mb, hZ, h0, mc, h1, h2, md, h3, me, bp int32
	var R, h4, dC, dD, h5, h6, dE, mf, h7, h8, mg, h9, ia, mh, mi, bq int32
	var mj, ad, mk, ib, ic, dF, br, A, ml, id, mm, mn, au, av, aw, ax int32
	var ie, ig, mo, ih, ii, dG, dH, dI, dJ, dK, dL, dM, ij, ik, il, dN int32
	var im, in, mp, io, mq, dO, ae, ip, mr, iq, ir, ms, is, it, mt, iu int32
	var iv, mu, iw, ix, mv, iy, iz, iA, iB, dP, iC, dQ, mw, iD, iE, iF int32
	var mx, iG, my, bs, S, iH, dR, dS, iI, iJ, dT, mz, iK, iL, mA, iM int32
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int64
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6 int64
	var m7 int64
	iN = m.G0
	b = iN - 336
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ay {
	default:
	case 1:
		goto aK
	case 2:
		goto aL
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = iO
x:
	if bt == 0 {
		dO = ay
		goto y
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch dV {
	default:
	case 1:
		goto aM
	case 2:
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bu != 0 {
		goto aO
	}
	mG = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mK
i:
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mU
a:
	m.G0 = b + 336
	return
aL:
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bt = iR
	goto x
aK:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(dU)+268))
	iQ = *(*int32)(unsafe.Add(a, uint32(dU)+264))
	bt = iP - iQ
	goto x
z:
	if iz != 0 {
		goto aP
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if iA == 0 {
		goto a
	}
	iB = iA
	dP = l1 + 12
aQ:
	iC = *(*int32)(unsafe.Add(a, uint32(dP)))
	if iC&7 != 0 {
		goto A
	}
	dQ = iC + -8
	mw = *(*int32)(unsafe.Add(a, uint32(dQ)))
	iD = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dQ
	if iD != 0 {
		goto A
	}
	Fn244(m, b+72)
	a = m.M
A:
	iE = iB + -1
	if iE != 0 {
		iB = iE
		dP = dP + 4
		goto aQ
	}
	goto a
B:
	ae = l1 + 4
	ip = *(*int32)(unsafe.Add(a, uint32(ae)))
	mr = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = mr + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	if iq != 0 {
		goto aR
	}
	Fn245(m, ae)
	a = m.M
aR:
	ir = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = ms + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	if is != 0 {
		goto aS
	}
	Fn245(m, l1+8)
	a = m.M
aS:
	it = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	mt = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	if iu != 0 {
		goto aT
	}
	Fn338(m, l1+12)
	a = m.M
aT:
	iv = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	mu = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = mu + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = iw
	if iw != 0 {
		goto aU
	}
	Fn245(m, l1+16)
	a = m.M
aU:
	ix = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	mv = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = iy
	if iy != 0 {
		goto aV
	}
	Fn245(m, l1+20)
	a = m.M
aV:
	goto a
y:
	if dO != 2 {
		iz = dO
		goto z
	}
	goto B
C:
	if eG == bM {
		io = dN
		goto aW
	}
	im = aJ << 2
	if im == 0 {
		goto aX
	}
	in = 2
	base.MemoryCopy(m, g+dN<<(uint(in)%32), aI+bM<<(uint(in)%32), im)
aX:
	mp = *(*int32)(unsafe.Add(a, uint32(g)+260))
	io = mp
aW:
	*(*int64)(unsafe.Add(a, uint32(aI)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+260)) = io + aJ
	mq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dO = mq
	goto y
D:
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = 0
	il = ij - ik
	*(*int32)(unsafe.Add(a, uint32(g)+260)) = il
	dN = il
	goto C
E:
	m3 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m7
	Fn745(m, l0, b+72)
	a = m.M
	goto a
aY:
	bq = 0
	mj = m.G0
	ad = mj - 272
	m.G0 = ad
	mk = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch mk {
	default:
	case 1:
		goto aZ
	case 2:
		goto F
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+264)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+268)) = ic
	dF = ic << 2
	if dF == ib {
		goto a0
	}
	base.MemoryCopy(m, ad+8, l0+12, dF)
a0:
	br = Fn1864(m, 272)
	a = m.M
	if br != 0 {
		goto a1
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	ia = eH << 2
	if ia == 0 {
		goto a3
	}
	base.MemoryCopy(m, g, g+bN<<2, ia)
a3:
	mh = *(*int32)(unsafe.Add(a, uint32(g)+260))
	mi = *(*int32)(unsafe.Add(a, uint32(g)+256))
	ij = mh
	ik = mi
	goto D
a4:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = l0 + 4
	switch fq {
	default:
	case 1:
		goto a6
	case 2:
		goto d
	}
	if a0&1 != 0 {
		goto a7
	}
	kM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if kM == 0 {
		goto d
	}
e:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(cY)))
	gZ = lp + 1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gZ
	if gZ == 0 {
		goto c
	}
	g0 = 1
	Fn750(m, j, g0, cY)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g1 = lq + g0
	*(*int32)(unsafe.Add(a, uint32(cZ))) = g1
	if g1 == 0 {
		goto c
	}
	g2 = 1
	Fn750(m, j, g2, cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lr = *(*int32)(unsafe.Add(a, uint32(c0)))
	g3 = lr + g2
	*(*int32)(unsafe.Add(a, uint32(c0))) = g3
	if g3 == 0 {
		goto c
	}
	g4 = 0
	Fn750(m, b+72, g4, c0)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ls = *(*int32)(unsafe.Add(a, uint32(c1)))
	g5 = ls + 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = g5
	if g5 == g4 {
		goto c
	}
	Fn750(m, b+72, 0, c1)
	a = m.M
	Z = Fn1865(m, 20)
	a = m.M
	if Z == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967297
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	aa = b + 32
	g6 = 0
	lt = m.G0
	bj = lt - 16
	m.G0 = bj
	lu = *(*int32)(unsafe.Add(a, uint32(o)))
	if lu != 1 {
		u = o
		g8 = g6
		g9 = g6
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	lv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if o == -1 {
		goto G
	}
	lw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g7 = lw + -1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g7
	if g7 != 0 {
		goto G
	}
	Fn1867(m, o)
	a = m.M
G:
	if c3 != -1 {
		goto a9
	}
	u = c2
	g8 = c2
	g9 = c3
a8:
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = u
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	switch c4 - base.B2i32(c4 != 0) {
	default:
	case 1:
		goto ba
	case 2:
		c9 = 3
		da = g8
		db = g9
		goto H
	}
	ha = 1
	if c4&ha != 0 {
		goto bb
	}
	ly = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hc = 0
	hd = ly
bc:
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(c8)))
	he = lA + 1
	*(*int32)(unsafe.Add(a, uint32(c8))) = he
	if he == 0 {
		goto j
	}
	c9 = hc
	da = c8
	db = hd
H:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aa))) = c9
	lB = *(*int32)(unsafe.Add(a, uint32(u)))
	hf = lB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hf
	if hf != 0 {
		goto I
	}
	Fn338(m, bj+12)
	a = m.M
I:
	m.G0 = bj + 16
	ab = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hg = 0
	lC = m.G0
	bk = lC - 16
	m.G0 = bk
	lD = *(*int32)(unsafe.Add(a, uint32(p)))
	if lD != 1 {
		v = p
		hi = hg
		hj = hg
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	lE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if p == -1 {
		goto J
	}
	lF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hh = lF + -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hh
	if hh != 0 {
		goto J
	}
	Fn1867(m, p)
	a = m.M
J:
	if dd != -1 {
		goto be
	}
	v = dc
	hi = dc
	hj = dd
bd:
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = v
	de = *(*int32)(unsafe.Add(a, uint32(v)+8))
	switch de - base.B2i32(de != 0) {
	default:
	case 1:
		goto bf
	case 2:
		dj = 3
		dk = hi
		dl = hj
		goto K
	}
	hk = 1
	if de&hk != 0 {
		goto bg
	}
	lH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hm = 0
	hn = lH
bh:
	di = *(*int32)(unsafe.Add(a, uint32(v)+16))
	lJ = *(*int32)(unsafe.Add(a, uint32(di)))
	ho = lJ + 1
	*(*int32)(unsafe.Add(a, uint32(di))) = ho
	if ho == 0 {
		goto k
	}
	dj = hm
	dk = di
	dl = hn
K:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(ab))) = dj
	lK = *(*int32)(unsafe.Add(a, uint32(v)))
	hp = lK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hp
	if hp != 0 {
		goto L
	}
	Fn338(m, bk+12)
	a = m.M
L:
	m.G0 = bk + 16
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	switch (base.B2i32(uint32(as) < uint32(ac)) - base.B2i32(uint32(ac) < uint32(as))) & 255 {
	case 0:
		bl = ac
		goto M
	case 1:
		goto bi
	default:
	}
	dm = b + 60
	dn = b + 32
	hq = as - ac
	lL = m.G0
	do = lL - 16
	m.G0 = do
	if hq != 0 {
		goto bj
	}
	lM = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = lM
	mY = *(*int64)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = mY
bk:
	m.G0 = do + 16
	lN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lN
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mZ
	bl = as
M:
	Fn752(m, b+60, b+32, b+48, bl)
	a = m.M
	at = Fn1865(m, 20)
	a = m.M
	if at == 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(at))) = 4294967297
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = m2
	lR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(Z)))
	hu = lS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hu
	if hu != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch ds - base.B2i32(ds != 0) {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
f:
	if n == -1 {
		goto l
	}
	lW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hB = lW + -1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = hB
	if hB != 0 {
		goto l
	}
	Fn1867(m, n)
	a = m.M
l:
	hC = l0 + 16
	hD = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bl + 1
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lX = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = lX + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF
	lY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if hF != 0 {
		goto bn
	}
	lZ = m.G0
	bm = lZ - 16
	m.G0 = bm
	O = *(*int32)(unsafe.Add(a, uint32(hC)))
	hG = *(*int32)(unsafe.Add(a, uint32(O)+268))
	dt = *(*int32)(unsafe.Add(a, uint32(O)+264))
	if hG == dt {
		goto bo
	}
	du = O + dt<<2 + 8
	hH = hG - dt
bp:
	hI = *(*int32)(unsafe.Add(a, uint32(du)))
	if hI&7 != 0 {
		goto N
	}
	dv = hI + -8
	l2 = *(*int32)(unsafe.Add(a, uint32(dv)))
	hJ = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = hJ
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = dv
	if hJ != 0 {
		goto N
	}
	Fn244(m, bm+12)
	a = m.M
N:
	hK = hH + -1
	if hK != 0 {
		du = du + 4
		hH = hK
		goto bp
	}
bo:
	if O == -1 {
		goto O
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hL = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = hL
	if hL != 0 {
		goto O
	}
	Fn1867(m, O)
	a = m.M
O:
	m.G0 = bm + 16
bn:
	*(*int32)(unsafe.Add(a, uint32(hC))) = lY
	hM = *(*int32)(unsafe.Add(a, uint32(hD)))
	l4 = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = hN
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hN != 0 {
		goto bq
	}
	l6 = m.G0
	bn = l6 - 16
	m.G0 = bn
	P = *(*int32)(unsafe.Add(a, uint32(hD)))
	hO = *(*int32)(unsafe.Add(a, uint32(P)+268))
	dw = *(*int32)(unsafe.Add(a, uint32(P)+264))
	if hO == dw {
		goto br
	}
	dx = P + dw<<2 + 8
	hP = hO - dw
bs:
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if hQ&7 != 0 {
		goto P
	}
	dy = hQ + -8
	l7 = *(*int32)(unsafe.Add(a, uint32(dy)))
	hR = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hR
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = dy
	if hR != 0 {
		goto P
	}
	Fn244(m, bn+12)
	a = m.M
P:
	hS = hP + -1
	if hS != 0 {
		dx = dx + 4
		hP = hS
		goto bs
	}
br:
	if P == -1 {
		goto Q
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hT = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = hT
	if hT != 0 {
		goto Q
	}
	Fn1867(m, P)
	a = m.M
Q:
	m.G0 = bn + 16
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	Fn753(m, j)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l9 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV
	if hV != 0 {
		goto bt
	}
	ma = m.G0
	bo = ma - 16
	m.G0 = bo
	Q = *(*int32)(unsafe.Add(a, uint32(b+72)))
	hW = *(*int32)(unsafe.Add(a, uint32(Q)+268))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+264))
	if hW == dz {
		goto bu
	}
	dA = Q + dz<<2 + 8
	hX = hW - dz
bv:
	hY = *(*int32)(unsafe.Add(a, uint32(dA)))
	if hY&7 != 0 {
		goto R
	}
	dB = hY + -8
	mb = *(*int32)(unsafe.Add(a, uint32(dB)))
	hZ = mb + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = hZ
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = dB
	if hZ != 0 {
		goto R
	}
	Fn244(m, bo+12)
	a = m.M
R:
	h0 = hX + -1
	if h0 != 0 {
		dA = dA + 4
		hX = h0
		goto bv
	}
bu:
	if Q == -1 {
		goto S
	}
	mc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h1 = mc + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h1
	if h1 != 0 {
		goto S
	}
	Fn1867(m, Q)
	a = m.M
S:
	m.G0 = bo + 16
bt:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	md = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = md + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3
	if h3 != 0 {
		goto a
	}
	me = m.G0
	bp = me - 16
	m.G0 = bp
	R = *(*int32)(unsafe.Add(a, uint32(b+72|4)))
	h4 = *(*int32)(unsafe.Add(a, uint32(R)+268))
	dC = *(*int32)(unsafe.Add(a, uint32(R)+264))
	if h4 == dC {
		goto bw
	}
	dD = R + dC<<2 + 8
	h5 = h4 - dC
bx:
	h6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if h6&7 != 0 {
		goto T
	}
	dE = h6 + -8
	mf = *(*int32)(unsafe.Add(a, uint32(dE)))
	h7 = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = h7
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = dE
	if h7 != 0 {
		goto T
	}
	Fn244(m, bp+12)
	a = m.M
T:
	h8 = h5 + -1
	if h8 != 0 {
		dD = dD + 4
		h5 = h8
		goto bx
	}
bw:
	if R == -1 {
		goto U
	}
	mg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h9 = mg + -1
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h9
	if h9 != 0 {
		goto U
	}
	Fn1867(m, R)
	a = m.M
U:
	m.G0 = bp + 16
	goto a
V:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	switch cj - base.B2i32(cj != 0) {
	default:
	case 1:
		goto by
	case 2:
		goto bz
	}
	if cj&1 != 0 {
		goto bA
	}
	kf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cn = kf
W:
	if cn != 0 {
		goto b
	}
bz:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(a1)+264))
	ki = *(*int32)(unsafe.Add(a, uint32(a1)+268))
	if kh != ki {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kj = *(*int32)(unsafe.Add(a, uint32(a2)+264))
	kk = *(*int32)(unsafe.Add(a, uint32(a2)+268))
	if kj != kk {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kl = *(*int32)(unsafe.Add(a, uint32(a3)+264))
	km = *(*int32)(unsafe.Add(a, uint32(a3)+268))
	if kl != km {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kn = *(*int32)(unsafe.Add(a, uint32(a4)+264))
	ko = *(*int32)(unsafe.Add(a, uint32(a4)+268))
	if kn != ko {
		goto b
	}
	fx = l0 + 16
	kp = *(*int32)(unsafe.Add(a, uint32(a2)))
	fy = kp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fy
	kq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fy != 0 {
		goto bB
	}
	kr = m.G0
	a5 = kr - 16
	m.G0 = a5
	F = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(F)+268))
	co = *(*int32)(unsafe.Add(a, uint32(F)+264))
	if fz == co {
		goto bC
	}
	cp = F + co<<2 + 8
	fA = fz - co
bD:
	fB = *(*int32)(unsafe.Add(a, uint32(cp)))
	if fB&7 != 0 {
		goto X
	}
	cq = fB + -8
	ks = *(*int32)(unsafe.Add(a, uint32(cq)))
	fC = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fC
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cq
	if fC != 0 {
		goto X
	}
	Fn244(m, a5+12)
	a = m.M
X:
	fD = fA + -1
	if fD != 0 {
		cp = cp + 4
		fA = fD
		goto bD
	}
bC:
	if F == -1 {
		goto Y
	}
	kt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fE = kt + -1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = fE
	if fE != 0 {
		goto Y
	}
	Fn1867(m, F)
	a = m.M
Y:
	m.G0 = a5 + 16
bB:
	*(*int32)(unsafe.Add(a, uint32(fx))) = kq
	ku = *(*int32)(unsafe.Add(a, uint32(a1)))
	fF = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fF
	kv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fF != 0 {
		goto bE
	}
	kw = m.G0
	a6 = kw - 16
	m.G0 = a6
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	fG = *(*int32)(unsafe.Add(a, uint32(G)+268))
	cr = *(*int32)(unsafe.Add(a, uint32(G)+264))
	if fG == cr {
		goto bF
	}
	cs = G + cr<<2 + 8
	fH = fG - cr
bG:
	fI = *(*int32)(unsafe.Add(a, uint32(cs)))
	if fI&7 != 0 {
		goto Z
	}
	ct = fI + -8
	kx = *(*int32)(unsafe.Add(a, uint32(ct)))
	fJ = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = fJ
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ct
	if fJ != 0 {
		goto Z
	}
	Fn244(m, a6+12)
	a = m.M
Z:
	fK = fH + -1
	if fK != 0 {
		cs = cs + 4
		fH = fK
		goto bG
	}
bF:
	if G == -1 {
		goto aa
	}
	ky = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fL = ky + -1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = fL
	if fL != 0 {
		goto aa
	}
	Fn1867(m, G)
	a = m.M
aa:
	m.G0 = a6 + 16
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kv
	kz = *(*int32)(unsafe.Add(a, uint32(a3)))
	fM = kz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fM
	if fM != 0 {
		goto bH
	}
	kA = m.G0
	a7 = kA - 16
	m.G0 = a7
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fN = *(*int32)(unsafe.Add(a, uint32(H)+268))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+264))
	if fN == cu {
		goto bI
	}
	cv = H + cu<<2 + 8
	fO = fN - cu
bJ:
	fP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fP&7 != 0 {
		goto ab
	}
	cw = fP + -8
	kB = *(*int32)(unsafe.Add(a, uint32(cw)))
	fQ = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = fQ
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cw
	if fQ != 0 {
		goto ab
	}
	Fn244(m, a7+12)
	a = m.M
ab:
	fR = fO + -1
	if fR != 0 {
		cv = cv + 4
		fO = fR
		goto bJ
	}
bI:
	if H == -1 {
		goto ac
	}
	kC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fS = kC + -1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = fS
	if fS != 0 {
		goto ac
	}
	Fn1867(m, H)
	a = m.M
ac:
	m.G0 = a7 + 16
bH:
	kD = *(*int32)(unsafe.Add(a, uint32(a4)))
	fT = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fT
	if fT != 0 {
		goto bK
	}
	kE = m.G0
	a8 = kE - 16
	m.G0 = a8
	I = *(*int32)(unsafe.Add(a, uint32(b+72|4)))
	fU = *(*int32)(unsafe.Add(a, uint32(I)+268))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+264))
	if fU == cx {
		goto bL
	}
	cy = I + cx<<2 + 8
	fV = fU - cx
bM:
	fW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if fW&7 != 0 {
		goto ad
	}
	cz = fW + -8
	kF = *(*int32)(unsafe.Add(a, uint32(cz)))
	fX = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fX
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cz
	if fX != 0 {
		goto ad
	}
	Fn244(m, a8+12)
	a = m.M
ad:
	fY = fV + -1
	if fY != 0 {
		cy = cy + 4
		fV = fY
		goto bM
	}
bL:
	if I == -1 {
		goto ae
	}
	kG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fZ = kG + -1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = fZ
	if fZ != 0 {
		goto ae
	}
	Fn1867(m, I)
	a = m.M
ae:
	m.G0 = a8 + 16
bK:
	kH = *(*int32)(unsafe.Add(a, uint32(Y)))
	f0 = kH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f0
	if f0 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+80)))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	switch cA - base.B2i32(cA != 0) {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
	}
g:
	if i == -1 {
		goto af
	}
	kL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f7 = kL + -1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f7
	if f7 != 0 {
		goto af
	}
	Fn1867(m, i)
	a = m.M
af:
	goto a
m:
	if ci != 0 {
		goto b
	}
	goto V
bP:
	cf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+264))
	ch = 2
	fs = *(*int32)(unsafe.Add(a, uint32(cf)+268))
	if fs == cg {
		goto bQ
	}
	ft = cf + cg<<(uint(ch)%32) + fs<<(uint(ch)%32) + (cg^-1)<<(uint(ch)%32) + 8
bR:
	kc = *(*int32)(unsafe.Add(a, uint32(ft)))
	ci = kc
	goto m
bS:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j8
	mV = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mX
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fq = a0 - base.B2i32(a0 != 0)
	switch fq {
	default:
	case 1:
		goto bX
	case 2:
		goto V
	}
	if a0&1 != 0 {
		goto bP
	}
	kb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ci = kb
	goto m
ag:
	aT = 0
	jV = m.G0
	X = jV - 272
	m.G0 = X
	jW = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch jW {
	default:
	case 1:
		goto bY
	case 2:
		goto ah
	}
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(X)+264)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+268)) = fc
	b4 = fc << 2
	if b4 == fb {
		goto bZ
	}
	base.MemoryCopy(m, X+8, l0+12, b4)
bZ:
	aU = Fn1864(m, 272)
	a = m.M
	if aU != 0 {
		goto b0
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	if aC == 2 {
		goto bW
	}
	goto ag
b2:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if aC == 2 {
		goto b4
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(el)+268))
	i8 = *(*int32)(unsafe.Add(a, uint32(el)+264))
	bz = i7 - i8
b5:
	U = bz + ek
	if uint32(U) < uint32(bz) {
		goto b6
	}
	if bv != 0 {
		goto b1
	}
	if aC == 2 {
		goto b7
	}
	if 65 <= uint32(U) {
		goto ag
	}
	bA = l0 + 4
	ja = m.G0
	q = ja - 528
	m.G0 = q
	c = *(*int32)(unsafe.Add(a, uint32(bA)))
	jb = *(*int32)(unsafe.Add(a, uint32(c)))
	if jb != 1 {
		goto b8
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jc != 1 {
		goto b9
	}
	ev = c
ca:
	m.G0 = q + 528
	g = ev + 8
	bG = l1 + 4
	jh = m.G0
	r = jh - 528
	m.G0 = r
	d = *(*int32)(unsafe.Add(a, uint32(bG)))
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	if ji != 1 {
		goto cb
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jj != 1 {
		goto cc
	}
	eF = d
cd:
	m.G0 = r + 528
	aI = eF + 8
	eG = *(*int32)(unsafe.Add(a, uint32(aI)+260))
	bM = *(*int32)(unsafe.Add(a, uint32(aI)+256))
	aJ = eG - bM
	V = *(*int32)(unsafe.Add(a, uint32(g)+260))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+256))
	eH = V - bN
	if 64 < uint32(aJ+eH) {
		goto ce
	}
	if uint32(aJ+V) <= 64 {
		dN = V
		goto C
	}
	if V != bN {
		goto a2
	}
	ij = V
	ik = V
	goto D
cf:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ek = i6
	goto ai
cg:
	i2 = *(*int32)(unsafe.Add(a, uint32(az)))
	ed = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ed
	mL = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mP
	if ed != 0 {
		goto i
	}
	i3 = m.G0
	aD = i3 - 16
	m.G0 = aD
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ee = *(*int32)(unsafe.Add(a, uint32(B)+268))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+264))
	if ee == bw {
		goto ch
	}
	bx = B + bw<<2 + 8
	ef = ee - bw
ci:
	eg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eg&7 != 0 {
		goto aj
	}
	by = eg + -8
	i4 = *(*int32)(unsafe.Add(a, uint32(by)))
	eh = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eh
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = by
	if eh != 0 {
		goto aj
	}
	Fn244(m, aD+12)
	a = m.M
aj:
	ei = ef + -1
	if ei != 0 {
		bx = bx + 4
		ef = ei
		goto ci
	}
ch:
	if B == -1 {
		goto ak
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ej = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ej
	if ej != 0 {
		goto ak
	}
	Fn1867(m, B)
	a = m.M
ak:
	m.G0 = aD + 16
	goto i
al:
	if ay != 0 {
		aC = ay
		goto cj
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d9
	ea = d9 << 2
	if ea == d8 {
		goto ck
	}
	base.MemoryCopy(m, b+72, l1+12, ea)
ck:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	aB = Fn1865(m, 272)
	a = m.M
	if aB == 0 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(aB))) = 4294967297
	base.MemoryCopy(m, aB+8, b+72, int32(264))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB
	eb = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = eb
	aC = eb
cj:
	if bv != 0 {
		goto cf
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ec)+268))
	i1 = *(*int32)(unsafe.Add(a, uint32(ec)+264))
	ek = i0 - i1
	goto ai
aO:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bu
	d7 = bu << 2
	if d7 == d6 {
		goto cl
	}
	base.MemoryCopy(m, b+72, l0+12, d7)
cl:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	aA = Fn1865(m, 272)
	a = m.M
	if aA == 0 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(aA))) = 4294967297
	base.MemoryCopy(m, aA+8, b+72, int32(264))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bv = 0
	goto al
am:
	bv = base.B2i32(dV == 2)
	goto al
aM:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(az)+268))
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+264))
	if iY == iZ {
		goto cg
	}
	goto am
aN:
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if iS != 0 {
		goto am
	}
	mB = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mF
	T = l0 + 4
	dW = *(*int32)(unsafe.Add(a, uint32(T)))
	iT = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = iT + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	if dX != 0 {
		goto cm
	}
	Fn245(m, T)
	a = m.M
cm:
	dY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	if dZ != 0 {
		goto cn
	}
	Fn245(m, l0+8)
	a = m.M
cn:
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = iV + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	if d1 != 0 {
		goto co
	}
	Fn338(m, l0+12)
	a = m.M
co:
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = iW + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	if d3 != 0 {
		goto cp
	}
	Fn245(m, l0+16)
	a = m.M
cp:
	d4 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = iX + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if d5 != 0 {
		goto cq
	}
	Fn245(m, l0+20)
	a = m.M
cq:
	goto i
b4:
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bz = i9
	goto b5
b6:
	jU = m.G0
	fa = 16
	W = jU - fa
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(W))) = 1093012
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = base.I64_extend_i32_u(fa)<<32 | base.I64_extend_i32_u(W)
	Fn92(m, 1050220, W+8, 1093036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	jS = m.G0
	y = jS - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 69
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1092848
	jT = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(jT)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 1092884
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = y + 12
	Fn1631(m, y+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	if 64 < uint32(U) {
		goto aY
	}
	eI = 4
	bO = l0 + eI
	aj = l1 + eI
	aK = 2
cr:
	switch aK {
	default:
	case 1:
		goto cs
	case 2:
		goto ct
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = jo
an:
	if bP == 0 {
		b1 = aK
		goto ao
	}
	switch aK {
	default:
	case 1:
		goto cu
	case 2:
		goto cv
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eK == 0 {
		goto a
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eN = eL << 2
	if eN == 0 {
		aO = eM
		goto n
	}
	base.MemoryCopy(m, l1+12, l1+16, eN)
	aO = eM
n:
	jD = m.G0
	t = jD - 528
	m.G0 = t
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	jE = *(*int32)(unsafe.Add(a, uint32(f)))
	if jE != 1 {
		goto cw
	}
	jF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if jF != 1 {
		goto cx
	}
	e7 = f
cy:
	m.G0 = t + 528
	h = e7 + 8
	aR = *(*int32)(unsafe.Add(a, uint32(h)+260))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+256))
	if aS != 0 {
		goto cz
	}
	if aR == 64 {
		goto cA
	}
cz:
	if aS == aR {
		goto cB
	}
	if aR != 64 {
		b3 = aR
		goto ap
	}
	if aS == 64 {
		b2 = 0
		goto cC
	}
	e8 = aS << 2
	e9 = 256 - e8
	if e9 == 0 {
		goto cD
	}
	base.MemoryCopy(m, h, h+e8, e9)
cD:
	jK = *(*int32)(unsafe.Add(a, uint32(h)+256))
	b2 = 64 - jK
cC:
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = b2
	b3 = b2
ap:
	*(*int32)(unsafe.Add(a, uint32(h+b3<<2))) = aO
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+260))
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = jQ + 1
	jR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = jR
	goto cr
cE:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	Fn34(m, 4, 272)
	a = m.M
	goto aq
o:
	*(*int32)(unsafe.Add(a, uint32(bA))) = aF
	ev = aF
	goto ca
b9:
	aE = Fn1864(m, 272)
	a = m.M
	if aE == 0 {
		goto cE
	}
	*(*int64)(unsafe.Add(a, uint32(aE))) = 4294967297
	et = 8
	base.MemoryCopy(m, aE+et, c+et, int32(264))
	jf = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jf + eu
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jg + eu
	aF = aE
	goto o
b8:
	af = Fn1864(m, 272)
	a = m.M
	if af == 0 {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(af))) = 4294967297
	ag = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(q)+524)) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+520)) = ag
	em = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(em) <= uint32(ag) {
		goto cG
	}
	en = ag << 2
	eo = ag
	bB = q + 264 + en
	bC = en + c + 8
cH:
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD&7 != 0 {
		goto cI
	}
	ep = bD + -8
	jd = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = jd + 1
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	if eq == 0 {
		goto aq
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD
	er = 4
	bE = eo + 1
	*(*int32)(unsafe.Add(a, uint32(q)+524)) = bE
	if em != bE {
		eo = bE
		bB = bB + er
		bC = bC + er
		goto cH
	}
cG:
	bF = 264
	base.MemoryCopy(m, q, q+bF, bF)
	base.MemoryCopy(m, af+8, q, bF)
	je = *(*int32)(unsafe.Add(a, uint32(c)))
	es = je + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	if es != 0 {
		aF = af
		goto o
	}
	Fn245(m, bA)
	a = m.M
	aF = af
	goto o
cJ:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	Fn34(m, 4, 272)
	a = m.M
	goto ar
p:
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH
	eF = aH
	goto cd
cc:
	aG = Fn1864(m, 272)
	a = m.M
	if aG == 0 {
		goto cJ
	}
	*(*int64)(unsafe.Add(a, uint32(aG))) = 4294967297
	eD = 8
	base.MemoryCopy(m, aG+eD, d+eD, int32(264))
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	eE = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jm + eE
	jn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = jn + eE
	aH = aG
	goto p
cb:
	ah = Fn1864(m, 272)
	a = m.M
	if ah == 0 {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967297
	ai = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(r)+524)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+520)) = ai
	ew = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if uint32(ew) <= uint32(ai) {
		goto cL
	}
	ex = ai << 2
	ey = ai
	bH = r + 264 + ex
	bI = ex + d + 8
cM:
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ&7 != 0 {
		goto cN
	}
	ez = bJ + -8
	jk = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = jk + 1
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	if eA == 0 {
		goto ar
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ
	eB = 4
	bK = ey + 1
	*(*int32)(unsafe.Add(a, uint32(r)+524)) = bK
	if ew != bK {
		ey = bK
		bH = bH + eB
		bI = bI + eB
		goto cM
	}
cL:
	bL = 264
	base.MemoryCopy(m, r, r+bL, bL)
	base.MemoryCopy(m, ah+8, r, bL)
	jl = *(*int32)(unsafe.Add(a, uint32(d)))
	eC = jl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC != 0 {
		aH = ah
		goto p
	}
	Fn245(m, bG)
	a = m.M
	aH = ah
	goto p
ct:
	jr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bP = jr
	goto an
cs:
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	jp = *(*int32)(unsafe.Add(a, uint32(eJ)+268))
	jq = *(*int32)(unsafe.Add(a, uint32(eJ)+264))
	bP = jp - jq
	goto an
cA:
	jO = m.G0
	x = jO - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1092716
	jP = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(jP)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn1631(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	jM = m.G0
	w = jM - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 89
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1092656
	jN = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(jN)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 1092700
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn1631(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if b1 == 2 {
		goto B
	}
	iz = b1
	goto z
cP:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = jL
	goto ao
cv:
	Fn747(m, b+24, aj)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jB&1 == 0 {
		goto cP
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = jC
	goto n
cu:
	js = m.G0
	s = js - 528
	m.G0 = s
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	jt = *(*int32)(unsafe.Add(a, uint32(e)))
	if jt != 1 {
		goto cQ
	}
	ju = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ju != 1 {
		goto cR
	}
	eX = e
cS:
	m.G0 = s + 528
	aN = eX + 8
	bV = *(*int32)(unsafe.Add(a, uint32(aN)+256))
	jz = *(*int32)(unsafe.Add(a, uint32(aN)+260))
	if bV == jz {
		goto cO
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aN+bV<<2)))
	*(*int32)(unsafe.Add(a, uint32(aN)+256)) = bV + 1
	aO = jA
	goto n
cT:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	Fn34(m, 4, 272)
	a = m.M
	goto as
q:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM
	eX = aM
	goto cS
cR:
	aL = Fn1864(m, 272)
	a = m.M
	if aL == 0 {
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint32(aL))) = 4294967297
	eV = 8
	base.MemoryCopy(m, aL+eV, e+eV, int32(264))
	jx = *(*int32)(unsafe.Add(a, uint32(e)))
	eW = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jx + eW
	jy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = jy + eW
	aM = aL
	goto q
cQ:
	ak = Fn1864(m, 272)
	a = m.M
	if ak == 0 {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(ak))) = 4294967297
	al = *(*int32)(unsafe.Add(a, uint32(e)+264))
	*(*int32)(unsafe.Add(a, uint32(s)+524)) = al
	*(*int32)(unsafe.Add(a, uint32(s)+520)) = al
	eO = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if uint32(eO) <= uint32(al) {
		goto cV
	}
	eP = al << 2
	eQ = al
	bQ = s + 264 + eP
	bR = eP + e + 8
cW:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS&7 != 0 {
		goto cX
	}
	eR = bS + -8
	jv = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = jv + 1
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	if eS == 0 {
		goto as
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS
	eT = 4
	bT = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(s)+524)) = bT
	if eO != bT {
		eQ = bT
		bQ = bQ + eT
		bR = bR + eT
		goto cW
	}
cV:
	bU = 264
	base.MemoryCopy(m, s, s+bU, bU)
	base.MemoryCopy(m, ak+8, s, bU)
	jw = *(*int32)(unsafe.Add(a, uint32(e)))
	eU = jw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eU
	if eU != 0 {
		aM = ak
		goto q
	}
	Fn245(m, aj)
	a = m.M
	aM = ak
	goto q
cY:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	Fn34(m, 4, 272)
	a = m.M
	goto at
r:
	*(*int32)(unsafe.Add(a, uint32(bO))) = aQ
	e7 = aQ
	goto cy
cx:
	aP = Fn1864(m, 272)
	a = m.M
	if aP == 0 {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(aP))) = 4294967297
	e5 = 8
	base.MemoryCopy(m, aP+e5, f+e5, int32(264))
	jI = *(*int32)(unsafe.Add(a, uint32(f)))
	e6 = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jI + e6
	jJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jJ + e6
	aQ = aP
	goto r
cw:
	am = Fn1864(m, 272)
	a = m.M
	if am == 0 {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(am))) = 4294967297
	an = *(*int32)(unsafe.Add(a, uint32(f)+264))
	*(*int32)(unsafe.Add(a, uint32(t)+524)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+520)) = an
	eY = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if uint32(eY) <= uint32(an) {
		goto c0
	}
	eZ = an << 2
	e0 = an
	bW = t + 264 + eZ
	bX = eZ + f + 8
c1:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bY&7 != 0 {
		goto c2
	}
	e1 = bY + -8
	jG = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = jG + 1
	*(*int32)(unsafe.Add(a, uint32(e1))) = e2
	if e2 == 0 {
		goto at
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY
	e3 = 4
	bZ = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(t)+524)) = bZ
	if eY != bZ {
		e0 = bZ
		bW = bW + e3
		bX = bX + e3
		goto c1
	}
c0:
	b0 = 264
	base.MemoryCopy(m, t, t+b0, b0)
	base.MemoryCopy(m, am+8, t, b0)
	jH = *(*int32)(unsafe.Add(a, uint32(f)))
	e4 = jH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e4
	if e4 != 0 {
		aQ = am
		goto r
	}
	Fn245(m, bO)
	a = m.M
	aQ = am
	goto r
cB:
	*(*int64)(unsafe.Add(a, uint32(h)+256)) = 0
	b3 = 0
	goto ap
c3:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(C)))
	fi = j1 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = fi
	if fi == 0 {
		goto c
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(C)+264))
	j3 = *(*int32)(unsafe.Add(a, uint32(C)+268))
	aV = Fn1865(m, 272)
	a = m.M
	if aV == 0 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(aV)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aV))) = 4294967297
	aW = Fn1865(m, 272)
	a = m.M
	if aW == 0 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(aW)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 4294967297
	aX = Fn1865(m, 20)
	a = m.M
	if aX == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(aX))) = 4294967297
	aY = Fn1865(m, 272)
	a = m.M
	if aY == 0 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(aY)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aY))) = 4294967297
	j4 = *(*int32)(unsafe.Add(a, uint32(C)))
	fj = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fj
	if fj != 0 {
		goto c4
	}
	j5 = m.G0
	aZ = j5 - 16
	m.G0 = aZ
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fk = *(*int32)(unsafe.Add(a, uint32(D)+268))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+264))
	if fk == cc {
		goto c5
	}
	cd = D + cc<<2 + 8
	fl = fk - cc
c6:
	fm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fm&7 != 0 {
		goto au
	}
	ce = fm + -8
	j6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	fn = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fn
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ce
	if fn != 0 {
		goto au
	}
	Fn244(m, aZ+12)
	a = m.M
au:
	fo = fl + -1
	if fo != 0 {
		cd = cd + 4
		fl = fo
		goto c6
	}
c5:
	if D == -1 {
		goto av
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fp = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = fp
	if fp != 0 {
		goto av
	}
	Fn1867(m, D)
	a = m.M
av:
	m.G0 = aZ + 16
c4:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = j3 - j2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto E
c7:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.G0 = X + 272
	goto c3
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7
	goto ah
db:
	ff = jZ - jY
	*(*int64)(unsafe.Add(a, uint32(ar)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967297
	j0 = *(*int32)(unsafe.Add(a, uint32(z)))
	fg = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fg
	fh = 2
	if fg != 0 {
		b5 = z
		b6 = ao
		b7 = fh
		b8 = ff
		b9 = ap
		ca = aq
		cb = ar
		goto s
	}
	Fn245(m, l0+4)
	a = m.M
	b5 = z
	b6 = ao
	b7 = fh
	b8 = ff
	b9 = ap
	ca = aq
	cb = ar
	goto s
b0:
	*(*int64)(unsafe.Add(a, uint32(aU))) = 4294967297
	fe = 8
	base.MemoryCopy(m, aU+fe, X+fe, int32(264))
	b5 = b4
	b6 = aU
	b7 = 1
	b8 = aT
	b9 = aT
	ca = aT
	cb = aT
	goto s
bY:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(z)))
	fd = jX + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fd
	if fd == 0 {
		goto da
	}
	jY = *(*int32)(unsafe.Add(a, uint32(z)+264))
	jZ = *(*int32)(unsafe.Add(a, uint32(z)+268))
	ao = Fn1864(m, 272)
	a = m.M
	if ao == 0 {
		goto c9
	}
	*(*int64)(unsafe.Add(a, uint32(ao)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4294967297
	ap = Fn1864(m, 20)
	a = m.M
	if ap == 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(ap))) = 4294967297
	aq = Fn1864(m, 272)
	a = m.M
	if aq == 0 {
		goto c7
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4294967297
	ar = Fn1864(m, 272)
	a = m.M
	if ar != 0 {
		goto db
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	fr = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(fr)+268))
	ka = *(*int32)(unsafe.Add(a, uint32(fr)+264))
	ci = j9 - ka
	goto m
bQ:
	ft = 1092152
	goto bR
by:
	fu = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(fu)+268))
	ke = *(*int32)(unsafe.Add(a, uint32(fu)+264))
	cn = kd - ke
	goto W
bA:
	ck = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+264))
	cm = 2
	fv = *(*int32)(unsafe.Add(a, uint32(ck)+268))
	if fv == cl {
		goto dc
	}
	fw = ck + cl<<(uint(cm)%32) + fv<<(uint(cm)%32) + (cl^-1)<<(uint(cm)%32) + 8
dd:
	kg = *(*int32)(unsafe.Add(a, uint32(fw)))
	cn = kg
	goto W
dc:
	fw = 1092152
	goto dd
bO:
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = kK + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	if f6 != 0 {
		goto g
	}
	Fn245(m, i+12)
	a = m.M
	goto g
bN:
	if cA == 0 {
		goto aw
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = kI + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = f2
	if f2 != 0 {
		goto aw
	}
	Fn250(m, i+12)
	a = m.M
aw:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	kJ = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	if f4 != 0 {
		goto g
	}
	Fn327(m, i+16)
	a = m.M
	goto g
d:
	gb = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cE = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	switch cE - base.B2i32(cE != gb) {
	default:
	case 1:
		goto de
	case 2:
		ba = gb
		goto t
	}
	if cE&1 != 0 {
		goto df
	}
	kS = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = kS
t:
	if 256 < uint32(U) {
		goto e
	}
	if ba != 0 {
		goto e
	}
	Fn747(m, b+16, b+72)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kU != 1 {
		goto dg
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gf = kV
dh:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(cI)+264))
	if kW != 0 {
		goto u
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cI)+268))
	if kX != 64 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cI
	kY = *(*int32)(unsafe.Add(a, uint32(bb)+264))
	kZ = *(*int32)(unsafe.Add(a, uint32(bb)+268))
	if kY == kZ {
		goto u
	}
	bc = Fn1864(m, 272)
	a = m.M
	if bc == 0 {
		goto di
	}
	*(*int64)(unsafe.Add(a, uint32(bc)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(bc))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bc
	Fn750(m, j, 1, bb)
	a = m.M
u:
	gg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if gg == -1 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = gg + 1
	k = Fn746(m, l0+20)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(k)+260))
	be = *(*int32)(unsafe.Add(a, uint32(k)+256))
	if be != 0 {
		goto dk
	}
	if bd == 64 {
		goto dl
	}
dk:
	if be == bd {
		goto dm
	}
	if bd != 64 {
		cK = bd
		goto ax
	}
	if be != 64 {
		goto dn
	}
	cJ = 0
do:
	*(*int32)(unsafe.Add(a, uint32(k)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+260)) = cJ
	cK = cJ
ax:
	*(*int32)(unsafe.Add(a, uint32(k+cK<<2))) = gf
	k1 = *(*int32)(unsafe.Add(a, uint32(k)+260))
	*(*int32)(unsafe.Add(a, uint32(k)+260)) = k1 + 1
	Fn747(m, b+8, b+72)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k3&1 != 0 {
		gf = k2
		goto dh
	}
dg:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k4 = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	if gk != 0 {
		goto dp
	}
	k5 = m.G0
	bf = k5 - 16
	m.G0 = bf
	J = *(*int32)(unsafe.Add(a, uint32(b+72)))
	gl = *(*int32)(unsafe.Add(a, uint32(J)+268))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+264))
	if gl == cL {
		goto dq
	}
	cM = J + cL<<2 + 8
	gm = gl - cL
dr:
	gn = *(*int32)(unsafe.Add(a, uint32(cM)))
	if gn&7 != 0 {
		goto ay
	}
	cN = gn + -8
	k6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	gp = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gp
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cN
	if gp != 0 {
		goto ay
	}
	Fn244(m, bf+12)
	a = m.M
ay:
	gq = gm + -1
	if gq != 0 {
		cM = cM + 4
		gm = gq
		goto dr
	}
dq:
	if J == -1 {
		goto az
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gr = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = gr
	if gr != 0 {
		goto az
	}
	Fn1867(m, J)
	a = m.M
az:
	m.G0 = bf + 16
dp:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k8 = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = gt
	if gt != 0 {
		goto ds
	}
	k9 = m.G0
	bg = k9 - 16
	m.G0 = bg
	K = *(*int32)(unsafe.Add(a, uint32(b+72|4)))
	gu = *(*int32)(unsafe.Add(a, uint32(K)+268))
	cO = *(*int32)(unsafe.Add(a, uint32(K)+264))
	if gu == cO {
		goto dt
	}
	cP = K + cO<<2 + 8
	gv = gu - cO
du:
	gw = *(*int32)(unsafe.Add(a, uint32(cP)))
	if gw&7 != 0 {
		goto aA
	}
	cQ = gw + -8
	la = *(*int32)(unsafe.Add(a, uint32(cQ)))
	gx = la + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gx
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cQ
	if gx != 0 {
		goto aA
	}
	Fn244(m, bg+12)
	a = m.M
aA:
	gy = gv + -1
	if gy != 0 {
		cP = cP + 4
		gv = gy
		goto du
	}
dt:
	if K == -1 {
		goto aB
	}
	lb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gz = lb + -1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = gz
	if gz != 0 {
		goto aB
	}
	Fn1867(m, K)
	a = m.M
aB:
	m.G0 = bg + 16
ds:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	lc = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = lc + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = gB
	if gB != 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+80)))
	cR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	switch cR - base.B2i32(cR != 0) {
	case 0:
		goto dv
	case 1:
		goto dw
	default:
	}
h:
	if l == -1 {
		goto v
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gI = lg + -1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = gI
	if gI != 0 {
		goto v
	}
	Fn1867(m, l)
	a = m.M
v:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lh = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = lh + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK
	if gK != 0 {
		goto dx
	}
	li = m.G0
	bh = li - 16
	m.G0 = bh
	L = *(*int32)(unsafe.Add(a, uint32(b+84)))
	gL = *(*int32)(unsafe.Add(a, uint32(L)+268))
	cS = *(*int32)(unsafe.Add(a, uint32(L)+264))
	if gL == cS {
		goto dy
	}
	cT = L + cS<<2 + 8
	gM = gL - cS
dz:
	gN = *(*int32)(unsafe.Add(a, uint32(cT)))
	if gN&7 != 0 {
		goto aC
	}
	cU = gN + -8
	lj = *(*int32)(unsafe.Add(a, uint32(cU)))
	gO = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = gO
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cU
	if gO != 0 {
		goto aC
	}
	Fn244(m, bh+12)
	a = m.M
aC:
	gP = gM + -1
	if gP != 0 {
		cT = cT + 4
		gM = gP
		goto dz
	}
dy:
	if L == -1 {
		goto aD
	}
	lk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gQ = lk + -1
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = gQ
	if gQ != 0 {
		goto aD
	}
	Fn1867(m, L)
	a = m.M
aD:
	m.G0 = bh + 16
dx:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ll = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = ll + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	if gS != 0 {
		goto a
	}
	lm = m.G0
	bi = lm - 16
	m.G0 = bi
	N = *(*int32)(unsafe.Add(a, uint32(b+88)))
	gT = *(*int32)(unsafe.Add(a, uint32(N)+268))
	cV = *(*int32)(unsafe.Add(a, uint32(N)+264))
	if gT == cV {
		goto dA
	}
	cW = N + cV<<2 + 8
	gU = gT - cV
dB:
	gV = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gV&7 != 0 {
		goto aE
	}
	cX = gV + -8
	ln = *(*int32)(unsafe.Add(a, uint32(cX)))
	gW = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gW
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cX
	if gW != 0 {
		goto aE
	}
	Fn244(m, bi+12)
	a = m.M
aE:
	gX = gU + -1
	if gX != 0 {
		cW = cW + 4
		gU = gX
		goto dB
	}
dA:
	if N == -1 {
		goto aF
	}
	lo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gY = lo + -1
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = gY
	if gY != 0 {
		goto aF
	}
	Fn1867(m, N)
	a = m.M
aF:
	m.G0 = bi + 16
	goto a
a6:
	ga = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(ga)+268))
	kP = *(*int32)(unsafe.Add(a, uint32(ga)+264))
	if kO-kP != 0 {
		goto e
	}
	goto d
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+264))
	cD = 2
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)+268))
	if f8 == cC {
		goto dC
	}
	f9 = cB + cC<<(uint(cD)%32) + f8<<(uint(cD)%32) + (cC^-1)<<(uint(cD)%32) + 8
dD:
	kN = *(*int32)(unsafe.Add(a, uint32(f9)))
	if kN != 0 {
		goto e
	}
	goto d
dC:
	f9 = 1092152
	goto dD
de:
	gc = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(gc)+268))
	kR = *(*int32)(unsafe.Add(a, uint32(gc)+264))
	ba = kQ - kR
	goto t
df:
	cF = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+264))
	cH = 2
	gd = *(*int32)(unsafe.Add(a, uint32(cF)+268))
	if gd == cG {
		goto dE
	}
	ge = cF + cG<<(uint(cH)%32) + gd<<(uint(cH)%32) + (cG^-1)<<(uint(cH)%32) + 8
dF:
	kT = *(*int32)(unsafe.Add(a, uint32(ge)))
	ba = kT
	goto t
dE:
	ge = 1092152
	goto dF
di:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	Fn130(m, 1093012, 22, 1094044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	*(*int64)(unsafe.Add(a, uint32(k)+256)) = 0
	cK = 0
	goto ax
dn:
	gh = be << 2
	gi = 256 - gh
	if gi == 0 {
		goto dG
	}
	base.MemoryCopy(m, k, k+gh, gi)
dG:
	k0 = *(*int32)(unsafe.Add(a, uint32(k)+256))
	cJ = 64 - k0
	goto do
dl:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	gG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = lf + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH
	if gH != 0 {
		goto h
	}
	Fn245(m, l+12)
	a = m.M
	goto h
dv:
	if cR == 0 {
		goto aG
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = ld + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
	if gD != 0 {
		goto aG
	}
	Fn250(m, l+12)
	a = m.M
aG:
	gE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	le = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = le + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	if gF != 0 {
		goto h
	}
	Fn327(m, l+16)
	a = m.M
	goto h
j:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(c7)))
	hb = lz + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = hb
	if hb == 0 {
		goto j
	}
	hc = ha
	hd = c7
	goto bc
a9:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = lv
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(aa))) = c3
	goto I
ba:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	lx = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = lx + 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c6 == 0 {
		goto j
	}
	c9 = 2
	da = c6
	db = c5
	goto H
k:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(dh)))
	hl = lI + 1
	*(*int32)(unsafe.Add(a, uint32(dh))) = hl
	if hl == 0 {
		goto k
	}
	hm = hk
	hn = dh
	goto bh
be:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = lE
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(ab))) = dd
	goto L
bf:
	df = *(*int32)(unsafe.Add(a, uint32(v)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = lG + 1
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if dg == 0 {
		goto k
	}
	dj = 2
	dk = dg
	dl = df
	goto K
bi:
	dp = b + 60
	dq = b + 48
	hs = ac - as
	lO = m.G0
	dr = lO - 16
	m.G0 = dr
	if hs != 0 {
		goto dH
	}
	lP = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = lP
	m0 = *(*int64)(unsafe.Add(a, uint32(dq)))
	*(*int64)(unsafe.Add(a, uint32(dp))) = m0
dI:
	m.G0 = dr + 16
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lQ
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = m1
	bl = ac
	goto M
bj:
	hr = do + 4
	Fn751(m, hr, dn, hq+-1)
	a = m.M
	Fn814(m, dm, hr)
	a = m.M
	goto bk
dH:
	ht = dr + 4
	Fn751(m, ht, dq, hs+-1)
	a = m.M
	Fn814(m, dp, ht)
	a = m.M
	goto dI
bm:
	hz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = lV + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA
	if hA != 0 {
		goto f
	}
	Fn245(m, n+12)
	a = m.M
	goto f
bl:
	if ds == 0 {
		goto aH
	}
	hv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	lT = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = lT + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	if hw != 0 {
		goto aH
	}
	Fn250(m, n+12)
	a = m.M
aH:
	hx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	lU = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = lU + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	if hy != 0 {
		goto f
	}
	Fn327(m, n+16)
	a = m.M
	goto f
dJ:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = ad + 272
	goto E
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dJ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dM
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dL
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dK
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(l0))) = dI
	goto F
dN:
	ig = mn - mm
	*(*int64)(unsafe.Add(a, uint32(ax)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ax))) = 4294967297
	mo = *(*int32)(unsafe.Add(a, uint32(A)))
	ih = mo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ih
	ii = 2
	if ih != 0 {
		dG = A
		dH = au
		dI = ii
		dJ = ig
		dK = av
		dL = aw
		dM = ax
		goto w
	}
	Fn245(m, l0+4)
	a = m.M
	dG = A
	dH = au
	dI = ii
	dJ = ig
	dK = av
	dL = aw
	dM = ax
	goto w
a1:
	*(*int64)(unsafe.Add(a, uint32(br))) = 4294967297
	ie = 8
	base.MemoryCopy(m, br+ie, ad+ie, int32(264))
	dG = dF
	dH = br
	dI = 1
	dJ = bq
	dK = bq
	dL = bq
	dM = bq
	goto w
aZ:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(A)))
	id = ml + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = id
	if id == 0 {
		goto dM
	}
	mm = *(*int32)(unsafe.Add(a, uint32(A)+264))
	mn = *(*int32)(unsafe.Add(a, uint32(A)+268))
	au = Fn1864(m, 272)
	a = m.M
	if au == 0 {
		goto dL
	}
	*(*int64)(unsafe.Add(a, uint32(au)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = 4294967297
	av = Fn1864(m, 20)
	a = m.M
	if av == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(av))) = 4294967297
	aw = Fn1864(m, 272)
	a = m.M
	if aw == 0 {
		goto dJ
	}
	*(*int64)(unsafe.Add(a, uint32(aw)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aw))) = 4294967297
	ax = Fn1864(m, 272)
	a = m.M
	if ax != 0 {
		goto dN
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = mx + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG
	if iG != 0 {
		goto a
	}
	my = m.G0
	bs = my - 16
	m.G0 = bs
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	iH = *(*int32)(unsafe.Add(a, uint32(S)+268))
	dR = *(*int32)(unsafe.Add(a, uint32(S)+264))
	if iH == dR {
		goto dO
	}
	dS = S + dR<<2 + 8
	iI = iH - dR
dP:
	iJ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if iJ&7 != 0 {
		goto aI
	}
	dT = iJ + -8
	mz = *(*int32)(unsafe.Add(a, uint32(dT)))
	iK = mz + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = iK
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = dT
	if iK != 0 {
		goto aI
	}
	Fn244(m, bs+12)
	a = m.M
aI:
	iL = iI + -1
	if iL != 0 {
		dS = dS + 4
		iI = iL
		goto dP
	}
dO:
	if S == -1 {
		goto aJ
	}
	mA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iM = mA + -1
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = iM
	if iM != 0 {
		goto aJ
	}
	Fn1867(m, S)
	a = m.M
aJ:
	m.G0 = bs + 16
	goto a
	goto a
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dJ, h5, b, U, bm, am, h6, dK, h7, p, h8, h9, dL, an, ia, f int32
	var ib, aa, ic, ao, dM, id, V, dN, dO, dP, dQ, bn, dR, ie, ap, dS int32
	var bo, bp, bq, ig, ih, dT, ii, ij, br, dU, dV, dW, ik, ab, dX, ac int32
	var bs, aq, dY, dZ, il, im, d0, d1, in, d2, io, ar, ip, d3, bt, iq int32
	var t, bu, d4, bv, d5, ir, d6, bw, bx, is, it, iu, iv, iw, by, d7 int32
	var d8, g, ix, ad, iy, as, d9, iz, W, ea, eb, ec, ed, bz, ee, iA int32
	var at, ef, bA, bB, bC, iB, iC, eg, iD, iE, bD, eh, ei, ej, iF, ae int32
	var iG, iH, iI, h, ek, el, bE, iJ, em, X, au, bF, en, eo, iK, ep int32
	var av, iL, iM, eq, iN, iO, er, es, iP, iQ, iR, iS, iT, aw, iU, u int32
	var bG, et, iV, eu, bH, iW, iX, iY, iZ, i0, bI, af, ev, i1, ew, bJ int32
	var i2, ex, bK, i3, ax, ey, ez, eA, v, i4, eB, i5, ag, eC, i6, i7 int32
	var eD, bL, i8, eE, eF, i9, eG, bM, ja, i, ay, Y, eH, eI, bN, jb int32
	var eJ, jc, az, eK, eL, eM, w, jd, eN, je, ah, eO, jf, jg, eP, bO int32
	var jh, eQ, eR, ji, eS, eT, aA, jj, jk, jl, eU, jm, eV, bP, jn, eW int32
	var aB, jo, jp, eX, bQ, jq, jr, eY, ai, js, jt, eZ, ju, e0, e1, jv int32
	var jw, jx, aC, jy, jz, jA, l, jB, jC, bR, jD, d, jE, jF, jG, e2 int32
	var e3, e4, n, bS, bT, x, jH, jI, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, jJ, ff, fg, fh, fi, fj, fk, fl, jK, q, aD, bU, fm, fn int32
	var fo, fp, fq, jL, jM, jN, fr, aE, fs, aF, ft, fu, fv, jO, jP, jQ int32
	var c, aG, jR, bV, fw, jS, jT, jU, bW, bX, fx, jV, fy, aH, bY, jW int32
	var y, bZ, fz, fA, jX, fB, fC, b0, b1, jY, jZ, j0, j1, j2, aI, fD int32
	var b2, j3, aJ, aK, j4, z, b3, fE, fF, j5, fG, fH, b4, b5, j6, j7 int32
	var j8, j9, ka, kb, aL, b6, b7, fI, fJ, kc, aM, aN, kd, A, b8, fK int32
	var fL, ke, fM, fN, b9, ca, kf, kg, kh, ki, kj, kk, cb, cc, cd, kl int32
	var aO, aP, km, B, ce, fO, fP, kn, fQ, fR, cf, cg, ko, kp, kq, kr int32
	var ks, fS, ch, kt, aQ, ci, ku, C, cj, fT, fU, kv, fV, fW, ck, cl int32
	var kw, kx, ky, kz, fX, kA, cm, cn, fY, fZ, f0, f1, f2, f3, kB, f4 int32
	var aR, co, kC, D, cp, f5, f6, kD, f7, f8, cq, cr, kE, kF, kG, kH int32
	var kI, kJ, cs, ct, cu, kK, aS, aT, kL, E, cv, f9, ga, kM, gb, gc int32
	var cw, cx, kN, kO, kP, kQ, kR, gd, cy, ge, aU, cz, kS, F, cA, gf int32
	var gg, kT, gh, gi, cB, cC, kU, kV, kW, kX, kY, aV, gj, kZ, cD, gk int32
	var k0, aW, aX, k1, G, cE, gl, gm, k2, gn, gp, cF, cG, k3, k4, k5 int32
	var k6, k7, k8, cH, cI, cJ, k9, aY, aZ, la, H, cK, gq, gr, lb, gs int32
	var gt, cL, cM, lc, ld, le, lf, lg, gu, cN, gv, a0, cO, lh, gw, I int32
	var cP, gx, gy, li, gz, gA, cQ, cR, lj, lk, ll, lm, ln, a1, gB, lo int32
	var cS, lp, lq, gC, gD, lr, a2, a3, ls, J, cT, gE, gF, lt, gG, gH int32
	var cU, cV, lu, lv, lw, lx, ly, lz, cW, cX, cY, lA, a4, a5, lB, K int32
	var cZ, gI, gJ, lC, gK, gL, c0, c1, lD, lE, lF, lG, lH, gM, c2, lI int32
	var a6, c3, lJ, L, c4, gN, gO, lK, gP, gQ, c5, c6, lL, lM, lN, lO int32
	var lP, lQ, c7, gR, a7, c8, lR, N, c9, gS, gT, lS, gU, gV, da, db int32
	var lT, lU, lV, lW, lX, a8, gW, lY, dc, a9, ba, lZ, O, dd, gX, gY int32
	var l4, gZ, g0, de, df, l5, l6, l7, l8, l9, ma, dg, dh, mb, di, bb int32
	var bc, mc, P, dj, g1, g2, md, g3, g4, dk, dl, me, mf, mg, mh, mi int32
	var g5, mj, dm, g6, bd, dn, mk, Q, do, g7, g8, ml, g9, ha, dp, dq int32
	var mm, mn, mo, mp, mq, dr, hb, mr, ds, be, bf, ms, R, dt, hc, hd int32
	var mt, he, hf, du, dv, mu, mv, mw, mx, my, hg, mz, hh, hi, hj, dw int32
	var mA, o, hk, hl, S, aj, hm, bg, bh, hn, ho, dx, hp, ak, bi, bj int32
	var hq, hr, dy, Z, hs, ht, hu, hv, hw, hx, mB, mC, mD, mE, dz, mF int32
	var e, mG, mH, mI, hy, hz, hA, hB, dA, hC, hD, hE, mJ, hF, dB, hG int32
	var mK, mL, mM, mN, mO, bk, mP, hH, hI, mQ, mR, bl, hJ, hK, hL, T int32
	var mS, hM, mT, al, hN, mU, mV, hO, dC, mW, hP, hQ, mX, dD, mY, j int32
	var mZ, r, hR, m0, s, m1, k, hS int32
	var m2, hT, dE, m3, m4, m5, m6, m7, m8, hU, m9, na, nb, nc, nd, ne int64
	var nf, ng, nh, ni, nj, dF, nk, hV, hW, dG, hX, nl, nm, nn, no, np int64
	var dH, nq, hY, hZ, dI, h0, nr, ns, nt, nu, nv, nw, nx, h1, h2, h3 int64
	var h4 int64
	_, _, _, _, _, _, _, _ = iL, jj, jo, js, jy, jB, jF, mH
	dJ = 0
	h5 = m.G0
	b = h5 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bm == dJ {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if am&7 != 0 {
		goto T
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if h6 == 5 {
		goto U
	}
T:
	dK = 12
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(80))<<32 | base.I64_extend_i32_u(U+dK)
	h7 = m.G0
	p = h7 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1048703
	h8 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(h8)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1093404
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + dK
	Fn1631(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 34359738368
	bE = U + bm<<4
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bm == el {
		ay = U
		goto h
	}
	em = b + 112
	X = U
	au = 1
	bF = 32
	dE = 0
	en = 8
V:
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	if eo == -1 {
		goto W
	}
	iK = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = iK
	m3 = *(*int64)(unsafe.Add(a, uint32(X+4)))
	*(*int64)(unsafe.Add(a, uint32(em))) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eo
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ep
	av = Fn1865(m, 11)
	a = m.M
	if av != 0 {
		goto X
	}
	Fn34(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	h9 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = Fn1865(m, 56)
	a = m.M
	if an == 0 {
		goto Y
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dL)+776))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ia
	*(*int32)(unsafe.Add(a, uint32(an))) = dL + 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	f = b + 16
	ib = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aa = ib
Z:
	if aa == 0 {
		goto i
	}
	ic = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aa == ic {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aa + 16
	dW = aa
ab:
	ik = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ik + -1
	ab = dW
c:
	if ab == 0 {
		goto d
	}
	dX = 4
	ac = ab
	bs = dX
	aq = 0
	dY = dX
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1610612768
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 96
	switch dZ&3 + -1 {
	default:
	case 1, 2:
		goto ad
	}
	d0 = ac + 1
	d1 = int32(uint32(dZ) >> 2)
ae:
	in = Fn117(m, b+108, d0, d1)
	a = m.M
	if in != 0 {
		goto af
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d2 == -1 {
		goto d
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+100))
	io = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq != io {
		by = dY
		goto j
	}
	ar = b + 4
	ip = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d3 = ip + 1
	if d3 != 0 {
		goto ag
	}
	bt = -1
ah:
	iq = m.G0
	t = iq - 16
	m.G0 = t
	bu = bt + aq
	if uint32(bt) <= uint32(bu) {
		goto ai
	}
	d4 = 0
	Fn27(m, d4, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	iI = m.G0
	h = iI - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 1098632
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 143
	hT = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(hT)%64) | base.I64_extend_i32_u(h+8)
	ek = 16
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(ek)<<(uint(hT)%64) | base.I64_extend_i32_u(h)
	Fn92(m, 1050157, h+ek, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if iG == 0 {
		goto b
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1868(m, iH)
	a = m.M
	goto b
i:
	ao = 0
	dM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dM == ao {
		ab = ao
		goto c
	}
	id = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = dM
	dN = id
k:
	dO = V << 3
	dP = dN + dO
	dQ = dP + -4
	bn = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if bn == 0 {
		goto aj
	}
	dR = base.I32_ctz(bn)
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bn & base.I32_rotl(int32(-2), dR)
	ie = *(*int32)(unsafe.Add(a, uint32(dP+-8)))
	ap = ie + dR*24
	dS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dS == 2 {
		goto ak
	}
	switch dS {
	default:
	case 1:
		goto al
	}
	dW = ap + 8
	goto ab
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto i
ak:
	dT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(dT)+776))
	ij = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != ij {
		goto am
	}
	Fn404(m, f)
	a = m.M
am:
	br = V + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = br
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = dU + dO
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = ii
	*(*int32)(unsafe.Add(a, uint32(dV))) = dT + 8
	if br == 0 {
		ab = ao
		goto c
	}
	V = br
	dN = dU
	goto k
al:
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bq
	ig = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bq + ih<<4
	aa = bq
	goto Z
aj:
	bo = V + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bo
	if bo == 0 {
		ab = ao
		goto c
	}
	V = bo
	goto k
ad:
	il = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	im = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d0 = im
	d1 = il
	goto ae
j:
	d7 = by + bs
	*(*int64)(unsafe.Add(a, uint32(d7))) = m2
	*(*int32)(unsafe.Add(a, uint32(d7+-4))) = d2
	d8 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d8
	g = b + 16
	ix = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ad = ix
an:
	if ad == 0 {
		goto l
	}
	iy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ad == iy {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ad + 16
	ej = ad
ap:
	iF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = iF + -1
	ae = ej
e:
	if ae != 0 {
		ac = ae
		bs = bs + 12
		aq = d8
		dY = by
		goto ac
	}
	goto d
ag:
	bt = d3
	goto ah
aq:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = iw
	goto j
ai:
	bv = 4
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ir = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d6 = d5 << 1
	if uint32(bu) < uint32(d6) {
		goto ar
	}
	bw = bu
as:
	if uint32(bw) < uint32(bv) {
		goto at
	}
	bx = bw
au:
	Fn433(m, t+bv, d5, ir, bx, 4, 12)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if is != 1 {
		goto av
	}
	it = *(*int32)(unsafe.Add(a, uint32(t)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, it, iu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bw = d6
	goto as
at:
	bx = bv
	goto au
av:
	iv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bx
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = iv
	m.G0 = t + 16
	goto aq
l:
	as = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d9 == as {
		ae = as
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = d9
	ea = iz
m:
	eb = W << 3
	ec = ea + eb
	ed = ec + -4
	bz = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bz == 0 {
		goto aw
	}
	ee = base.I32_ctz(bz)
	*(*int32)(unsafe.Add(a, uint32(ed))) = bz & base.I32_rotl(int32(-2), ee)
	iA = *(*int32)(unsafe.Add(a, uint32(ec+-8)))
	at = iA + ee*24
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if ef == 2 {
		goto ax
	}
	switch ef {
	default:
	case 1:
		goto ay
	}
	ej = at + 8
	goto ap
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto l
ax:
	eg = *(*int32)(unsafe.Add(a, uint32(at)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(eg)+776))
	iE = *(*int32)(unsafe.Add(a, uint32(g)))
	if W != iE {
		goto az
	}
	Fn404(m, g)
	a = m.M
az:
	bD = W + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bD
	eh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ei = eh + eb
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = iD
	*(*int32)(unsafe.Add(a, uint32(ei))) = eg + 8
	if bD == 0 {
		ae = as
		goto e
	}
	W = bD
	ea = eh
	goto m
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bC
	iB = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bC + iC<<4
	ad = bC
	goto an
aw:
	bA = W + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bA
	if bA == 0 {
		ae = as
		goto e
	}
	W = bA
	goto m
f:
	if iJ != 0 {
		Fn1868(m, U)
		a = m.M
	}
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	aA = Fn1865(m, 6)
	a = m.M
	if aA == 0 {
		goto aA
	}
	jj = 0
	jk = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(aA)+4)) = uint16(jk)
	jl = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aA))) = jl
	eU = 6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eU
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if jm != 0 {
		goto aB
	}
	eV = 2
	bP = Fn1865(m, eV)
	a = m.M
	if bP == 0 {
		goto aC
	}
	jn = 27503
	*(*uint16)(unsafe.Add(a, uint32(bP))) = uint16(jn)
	eX = bP
	bQ = eV
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	Fn761(m, b+96, b+72, b+108, b+16)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if !(jq < 1) {
		jr = *(*int32)(unsafe.Add(a, uint32(b)+100))
		Fn1868(m, jr)
		a = m.M
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eY == 0 {
		goto g
	}
	ai = Fn1865(m, 19)
	a = m.M
	if ai != 0 {
		goto aE
	}
	Fn34(m, 1, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if bE == ay {
		goto f
	}
	Y = ay
	eH = int32(uint32(bE-ay) >> 4)
aF:
	eI = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if eI&7 != 0 {
		goto n
	}
	bN = eI + -8
	jb = *(*int32)(unsafe.Add(a, uint32(bN)))
	eJ = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bN
	if eJ != 0 {
		goto n
	}
	Fn244(m, b+16)
	a = m.M
n:
	jc = m.G0
	az = jc - 16
	m.G0 = az
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if eL == 0 {
		goto aG
	}
	eM = eL
	w = eK
aH:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	eN = 3
	if jd&eN != eN {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16843009
	je = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w))) = 72340172838076673
	ah = je ^ 3
	eO = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = eO + -1
	if eO != 0 {
		goto o
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if jf == 0 {
		goto aI
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	Fn1867(m, jg)
	a = m.M
aI:
	Fn1867(m, ah)
	a = m.M
o:
	eP = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if eP&7 != 0 {
		goto p
	}
	bO = eP + -8
	jh = *(*int32)(unsafe.Add(a, uint32(bO)))
	eQ = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = eQ
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bO
	if eQ != 0 {
		goto p
	}
	Fn244(m, az+12)
	a = m.M
p:
	eR = eM + -1
	if eR != 0 {
		eM = eR
		w = w + 16
		goto aH
	}
aG:
	ji = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ji == 0 {
		goto aJ
	}
	Fn1867(m, eK)
	a = m.M
aJ:
	m.G0 = az + 16
	eS = eH + -1
	if eS != 0 {
		Y = Y + 16
		eH = eS
		goto aF
	}
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = er
	bM = 16
	ja = m.G0
	i = ja - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(i))) = 1093357
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1093232
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + bM
	hU = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(hU)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(bM)<<(uint(hU)%64) | base.I64_extend_i32_u(i)
	Fn92(m, 1050157, i+bM, 1093388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(av)+7)) = iM
	m4 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(av))) = m4
	eq = 11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	iN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn315(m, b+16, iN, iO)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	es = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if es == -1 {
		goto aK
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = es
	Fn761(m, b+16, b+60, b+72, b+96)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if !(iQ < 1) {
		iR = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn1868(m, iR)
		a = m.M
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = m5
	iS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iS
	Fn310(m, b+16, b+120)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au+-1 != iT {
		bI = en
		goto q
	}
	aw = b + 48
	iU = m.G0
	u = iU - 16
	m.G0 = u
	bG = 4
	et = *(*int32)(unsafe.Add(a, uint32(aw)))
	iV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eu = et << 1
	if uint32(bG) < uint32(eu) {
		goto aL
	}
	bH = bG
aM:
	Fn433(m, u+bG, et, iV, bH, 8, 48)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if iW != 1 {
		goto aN
	}
	iX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, iX, iY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ay = X + 16
	goto h
q:
	af = bI + bF
	*(*int64)(unsafe.Add(a, uint32(af+-24))) = dE
	*(*int64)(unsafe.Add(a, uint32(af+-32))) = 1
	ev = af + -16
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = i1
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(ev))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(af))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = m8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	ew = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ew&7 != 0 {
		goto r
	}
	bJ = ew + -8
	i2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ex = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	if ex != 0 {
		goto r
	}
	Fn244(m, b+16)
	a = m.M
r:
	bK = b + 108
	i3 = m.G0
	ax = i3 - 16
	m.G0 = ax
	ey = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if ez == 0 {
		goto aO
	}
	eA = ez
	v = ey
aP:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	eB = 3
	if i4&eB != eB {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 16843009
	i5 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v))) = 72340172838076673
	ag = i5 ^ 3
	eC = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eC + -1
	if eC != 0 {
		goto s
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if i6 == 0 {
		goto aQ
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	Fn1867(m, i7)
	a = m.M
aQ:
	Fn1867(m, ag)
	a = m.M
s:
	eD = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if eD&7 != 0 {
		goto t
	}
	bL = eD + -8
	i8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	eE = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eE
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bL
	if eE != 0 {
		goto t
	}
	Fn244(m, ax+12)
	a = m.M
t:
	eF = eA + -1
	if eF != 0 {
		eA = eF
		v = v + 16
		goto aP
	}
aO:
	i9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if i9 == 0 {
		goto aR
	}
	Fn1867(m, ey)
	a = m.M
aR:
	m.G0 = ax + 16
	eG = X + 16
	if eG != bE {
		X = eG
		au = au + 1
		bF = bF + 48
		dE = dE + 1
		en = bI
		goto V
	}
	goto f
aS:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bI = i0
	goto q
aL:
	bH = eu
	goto aM
aN:
	iZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bH
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = iZ
	m.G0 = u + 16
	goto aS
aT:
	Fn34(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn34(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn34(m, 1, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	eW = 9
	aB = Fn1865(m, eW)
	a = m.M
	if aB == 0 {
		goto aT
	}
	jo = 0
	jp = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(aB)+8)) = uint8(jp)
	m9 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(aB))) = m9
	eX = aB
	bQ = eW
	goto aD
u:
	m1 = m.G0
	k = m1 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(k))) = 1092072
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 143
	h4 = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(h4)%64) | base.I64_extend_i32_u(k+8)
	hS = 16
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(hS)<<(uint(h4)%64) | base.I64_extend_i32_u(k)
	Fn92(m, 1050157, k+hS, 1092124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	hR = 12
	m0 = m.G0
	s = m0 - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = hR
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bV
	h3 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = h3 | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = h3 | base.I64_extend_i32_u(s+hR)
	Fn92(m, 1048832, s+16, 1084104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	mZ = m.G0
	r = mZ - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 733
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aE
	h2 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = h2 | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = h2 | base.I64_extend_i32_u(r+12)
	Fn92(m, 1048832, r+16, 1083956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn34(m, 1, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn34(m, 1, 50)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn34(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e0
	dD = 16
	mY = m.G0
	j = mY - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 39
	*(*int32)(unsafe.Add(a, uint32(j))) = 1093248
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1093232
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + dD
	h1 = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(h1)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(dD)<<(uint(h1)%64) | base.I64_extend_i32_u(j)
	Fn92(m, 1050157, j+dD, 1093288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = Fn1865(m, 3)
	a = m.M
	if aC == 0 {
		goto aY
	}
	jy = 0
	jz = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(aC)+2)) = uint8(jz)
	jA = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(jA)
	l = Fn1865(m, 50)
	a = m.M
	if l == 0 {
		goto aX
	}
	jB = 0
	jC = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(l)+48)) = uint16(jC)
	nc = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = nc
	nd = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = nd
	ne = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ne
	nf = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = nf
	ng = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ng
	nh = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l))) = nh
	bR = b + 124
	jD = m.G0
	d = jD - 64
	m.G0 = d
	jE = Fn1769(m, 1131880, d+40)
	a = m.M
	if jE != -1 {
		goto a0
	}
	jF = 0
	ni = int64(*(*uint32)(unsafe.Add(a, _consts[27])))
	jG = *(*int32)(unsafe.Add(a, _consts[28]))
	if jG == 1126152 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 1126152
a1:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ni << 32
	Fn131(m, 1126034, 43, d+24, 1126436, 1126468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	js = 0
	jt = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(ai)+15)) = jt
	na = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = na
	nb = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(ai))) = nb
	eZ = 19
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eZ
	ju = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn315(m, b+16, ju, eY)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e1 == -1 {
		goto aZ
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e1
	Fn761(m, b+16, b+72, b+96, b+108)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jw < 1 {
		goto g
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1868(m, jx)
	a = m.M
	goto g
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	n = Fn1865(m, 32)
	a = m.M
	if n == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 32
	bS = b + 16
	bT = b + 124
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	jH = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	e5 = jI + 0
	e6 = 86400
	e7 = base.I32_div_s(e5, e6)
	e8 = e5 - e7*e6
	e9 = e8 >> 31
	switch e9 + e7 + 1 {
	case 0:
		goto a3
	default:
		q = x
	case 2:
		goto a4
	}
a:
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = jH
	*(*int32)(unsafe.Add(a, uint32(bS))) = q
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = e9&86400 + e8
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bU = aD >> 13
	if 9999 < uint32(bU) {
		goto u
	}
	fm = 7
	fn = base.I32_rem_u_s(int32(uint32(aD)>>4)&511+aD&fm, fm)
	if uint32(fn) < 6 {
		goto a5
	}
	fo = 0
a6:
	fp = 3
	fq = *(*int32)(unsafe.Add(a, uint32(fo<<(uint(fp)%32))+uint32(_consts[32])))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+2)))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(jL)
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(fq))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(jM)
	jN = 8236
	*(*uint16)(unsafe.Add(a, uint32(n)+3)) = uint16(jN)
	fr = int32(uint32(aD) >> (uint(fp) % 32))
	aE = fr & 1023
	if 732 < uint32(aE) {
		goto aV
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[33]))))
	aF = int32(uint32(fr+fs)>>1) & 31
	if uint32(aF) < 10 {
		goto a7
	}
	ft = 10
	fu = base.I32_div_u_s(aF, ft)
	fv = 48
	jO = fu | fv
	*(*uint8)(unsafe.Add(a, uint32(n)+5)) = uint8(jO)
	jP = aF - fu*ft | fv
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(jP)
	c = 7
a8:
	aG = n + c
	jR = 32
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(jR)
	bV = int32(uint32(aE+fs)>>6) + -1
	if 11 < uint32(bV) {
		goto aU
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bV<<3)+uint32(_consts[34])))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+2)))
	*(*uint8)(unsafe.Add(a, uint32(aG)+3)) = uint8(jS)
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	*(*uint16)(unsafe.Add(a, uint32(aG)+1)) = uint16(jT)
	jU = 32
	*(*uint8)(unsafe.Add(a, uint32(aG)+4)) = uint8(jU)
	bW = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	bX = base.I32_div_u_s(bU&65535, int32(100))
	fx = base.I32_div_u_s(bX&255, int32(10))
	jV = fx | 48
	fy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fy != bW {
		aI = fy
		goto v
	}
	aH = b + 108
	bY = 1
	jW = m.G0
	y = jW - 16
	m.G0 = y
	bZ = c + 6
	if uint32(bY) <= uint32(bZ) {
		goto a9
	}
	fz = 0
	Fn27(m, fz, fz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if 1000000000 <= uint32(e2) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e2
	nj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = nj
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	Fn1636(m, d+40, d+8, d+24)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dF = *(*int64)(unsafe.Add(a, uint32(d)+48))
	nk = *(*int64)(unsafe.Add(a, uint32(d)+40))
	if nk == 1 {
		goto bb
	}
	hV = 86400
	hW = base.I64_div_s(dF, hV)
	dG = dF - hW*hV
	hX = dG>>63 + hW
	if uint64(hX+-2146764485) < 18446744069414584320 {
		goto bc
	}
	e4 = Fn58(m, base.I32_wrap_i64(hX)+719163)
	a = m.M
	if e4 != 0 {
		goto bd
	}
bc:
	Fn125(m, 1065496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(bR))) = e4
	nl = dG>>63&86400 + dG
	*(*uint32)(unsafe.Add(a, uint32(bR)+4)) = uint32(nl)
	m.G0 = d + 64
	goto a2
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e3
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dF
	Fn131(m, 1065528, 29, d+40, 1065512, 1065560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(1126344))<<32 | 2
	Fn131(m, 1126034, 43, d+24, 1126436, 1126452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	fh = x & 8184
	if uint32(fh) < 5841 {
		goto be
	}
	fi = x >> 13
	if uint32(fi+-262142) < 4294443010 {
		q = 2147475487
		goto a
	}
	fj = fi + 1
	fk = 400
	fl = base.I32_rem_s(fj, fk)
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(fl>>31&fk+fl)+uint32(_consts[35]))))
	q = fj<<13 | jK | 16
	goto a
a3:
	fa = x & 8176
	if 16 < uint32(fa) {
		goto bf
	}
	fb = x >> 13
	fc = fb + -1
	fd = base.I32_rem_s(fc, int32(400))
	fe = -2147477785
	if fb < -262142 {
		q = fe
		goto a
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(fd>>31&400+fd)+uint32(_consts[35]))))
	ff = jJ | 6640
	fg = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ff)>>3))+uint32(_consts[36]))))
	if fg == 0 {
		q = fe
		goto a
	}
	q = ff - fg<<3 | fc<<13
	goto a
bf:
	q = fa + -16 | x&-8177
	goto a
be:
	q = fh + 16 | x&-8185
	goto a
a5:
	fo = fn + 1
	goto a6
a7:
	jQ = aF | 48
	*(*uint8)(unsafe.Add(a, uint32(n)+5)) = uint8(jQ)
	c = 6
	goto a8
v:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*uint8)(unsafe.Add(a, uint32(fD+bW))) = uint8(jV)
	b2 = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	j3 = bX - fx*10 | 48
	if aI != b2 {
		aL = aI
		b6 = fD
		goto w
	}
	aJ = b + 108
	aK = 1
	j4 = m.G0
	z = j4 - 16
	m.G0 = z
	b3 = aK + aI
	if uint32(aK) <= uint32(b3) {
		goto bg
	}
	fE = 0
	Fn27(m, fE, fE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aI = j2
	goto v
a9:
	fA = *(*int32)(unsafe.Add(a, uint32(aH)))
	jX = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fB = 8
	fC = fA << 1
	if uint32(bZ) < uint32(fC) {
		goto bi
	}
	b0 = bZ
bj:
	if uint32(b0) < uint32(fB) {
		goto bk
	}
	b1 = b0
bl:
	Fn433(m, y+4, fA, jX, b1, bY, bY)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if jY != 1 {
		goto bm
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn27(m, jZ, j0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	b0 = fC
	goto bj
bk:
	b1 = fB
	goto bl
bm:
	j1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = b1
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = j1
	m.G0 = y + 16
	goto bh
w:
	*(*uint8)(unsafe.Add(a, uint32(b6+b2))) = uint8(j3)
	b7 = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	fI = bU - bX*100
	fJ = base.I32_div_u_s(fI&255, int32(10))
	kc = fJ | 48
	if aL != b7 {
		cb = aL
		cc = b6
		goto x
	}
	aM = b + 108
	aN = 1
	kd = m.G0
	A = kd - 16
	m.G0 = A
	b8 = aN + aL
	if uint32(aN) <= uint32(b8) {
		goto bn
	}
	fK = 0
	Fn27(m, fK, fK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aL = ka
	b6 = kb
	goto w
bg:
	fF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fG = 8
	fH = fF << 1
	if uint32(b3) < uint32(fH) {
		goto bp
	}
	b4 = b3
bq:
	if uint32(b4) < uint32(fG) {
		goto br
	}
	b5 = b4
bs:
	Fn433(m, z+4, fF, j5, b5, aK, aK)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if j6 != 1 {
		goto bt
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn27(m, j7, j8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	b4 = fH
	goto bq
br:
	b5 = fG
	goto bs
bt:
	j9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b5
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = j9
	m.G0 = z + 16
	goto bo
x:
	*(*uint8)(unsafe.Add(a, uint32(cc+b7))) = uint8(kc)
	cd = c | 8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	kl = fI - fJ*10 | 48
	if cb != cd {
		fS = cc
		goto y
	}
	aO = b + 108
	aP = 1
	km = m.G0
	B = km - 16
	m.G0 = B
	ce = aP + cb
	if uint32(aP) <= uint32(ce) {
		goto bu
	}
	fO = 0
	Fn27(m, fO, fO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = kk
	cc = kj
	goto x
bn:
	fL = *(*int32)(unsafe.Add(a, uint32(aM)))
	ke = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fM = 8
	fN = fL << 1
	if uint32(b8) < uint32(fN) {
		goto bw
	}
	b9 = b8
bx:
	if uint32(b9) < uint32(fM) {
		goto by
	}
	ca = b9
bz:
	Fn433(m, A+4, fL, ke, ca, aN, aN)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if kf != 1 {
		goto bA
	}
	kg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn27(m, kg, kh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	b9 = fN
	goto bx
by:
	ca = fM
	goto bz
bA:
	ki = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = ca
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ki
	m.G0 = A + 16
	goto bv
y:
	*(*uint8)(unsafe.Add(a, uint32(fS+cd))) = uint8(kl)
	ch = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	kt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if kt != ch {
		goto z
	}
	aQ = b + 108
	ci = 1
	ku = m.G0
	C = ku - 16
	m.G0 = C
	cj = c + 10
	if uint32(ci) <= uint32(cj) {
		goto bB
	}
	fT = 0
	Fn27(m, fT, fT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fS = ks
	goto y
bu:
	fP = *(*int32)(unsafe.Add(a, uint32(aO)))
	kn = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fQ = 8
	fR = fP << 1
	if uint32(ce) < uint32(fR) {
		goto bD
	}
	cf = ce
bE:
	if uint32(cf) < uint32(fQ) {
		goto bF
	}
	cg = cf
bG:
	Fn433(m, B+4, fP, kn, cg, aP, aP)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ko != 1 {
		goto bH
	}
	kp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn27(m, kp, kq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	cf = fR
	goto bE
bF:
	cg = fQ
	goto bG
bH:
	kr = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cg
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = kr
	m.G0 = B + 16
	goto bC
z:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kA = 32
	*(*uint8)(unsafe.Add(a, uint32(fX+ch))) = uint8(kA)
	cm = c + 10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fY = 60
	fZ = base.I32_div_u_s(cn, fY)
	f0 = base.I32_rem_u_s(fZ, fY)
	f1 = base.I32_div_u_s(cn, int32(3600))
	f2 = f1 & 255
	if 99 < uint32(f2) {
		goto u
	}
	f3 = base.I32_div_u_s(f2, int32(10))
	kB = f3 | 48
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if f4 != cm {
		cs = fX
		ct = f4
		goto A
	}
	aR = b + 108
	co = 1
	kC = m.G0
	D = kC - 16
	m.G0 = D
	cp = c + 11
	if uint32(co) <= uint32(cp) {
		goto bI
	}
	f5 = 0
	Fn27(m, f5, f5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	goto z
bB:
	fU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	kv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	fV = 8
	fW = fU << 1
	if uint32(cj) < uint32(fW) {
		goto bK
	}
	ck = cj
bL:
	if uint32(ck) < uint32(fV) {
		goto bM
	}
	cl = ck
bN:
	Fn433(m, C+4, fU, kv, cl, ci, ci)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if kw != 1 {
		goto bO
	}
	kx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn27(m, kx, ky)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ck = fW
	goto bL
bM:
	cl = fV
	goto bN
bO:
	kz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cl
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = kz
	m.G0 = C + 16
	goto bJ
A:
	*(*uint8)(unsafe.Add(a, uint32(cs+cm))) = uint8(kB)
	cu = c + 11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	kK = f1 - f3*10 | 48
	if ct != cu {
		gd = cs
		goto B
	}
	aS = b + 108
	aT = 1
	kL = m.G0
	E = kL - 16
	m.G0 = E
	cv = aT + ct
	if uint32(aT) <= uint32(cv) {
		goto bP
	}
	f9 = 0
	Fn27(m, f9, f9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cs = kI
	ct = kJ
	goto A
bI:
	f6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	kD = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	f7 = 8
	f8 = f6 << 1
	if uint32(cp) < uint32(f8) {
		goto bR
	}
	cq = cp
bS:
	if uint32(cq) < uint32(f7) {
		goto bT
	}
	cr = cq
bU:
	Fn433(m, D+4, f6, kD, cr, co, co)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if kE != 1 {
		goto bV
	}
	kF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn27(m, kF, kG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cq = f8
	goto bS
bT:
	cr = f7
	goto bU
bV:
	kH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cr
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = kH
	m.G0 = D + 16
	goto bQ
B:
	*(*uint8)(unsafe.Add(a, uint32(gd+cu))) = uint8(kK)
	cy = c + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	ge = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ge != cy {
		aV = ge
		goto C
	}
	aU = b + 108
	cz = 1
	kS = m.G0
	F = kS - 16
	m.G0 = F
	cA = c + 13
	if uint32(cz) <= uint32(cA) {
		goto bW
	}
	gf = 0
	Fn27(m, gf, gf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gd = kR
	goto B
bP:
	ga = *(*int32)(unsafe.Add(a, uint32(aS)))
	kM = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gb = 8
	gc = ga << 1
	if uint32(cv) < uint32(gc) {
		goto bY
	}
	cw = cv
bZ:
	if uint32(cw) < uint32(gb) {
		goto b0
	}
	cx = cw
b1:
	Fn433(m, E+4, ga, kM, cx, aT, aT)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if kN != 1 {
		goto b2
	}
	kO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn27(m, kO, kP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	cw = gc
	goto bZ
b0:
	cx = gb
	goto b1
b2:
	kQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cx
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = kQ
	m.G0 = E + 16
	goto bX
C:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kZ = 58
	*(*uint8)(unsafe.Add(a, uint32(gj+cy))) = uint8(kZ)
	cD = c + 13
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	gk = base.I32_div_u_s(f0, int32(10))
	k0 = gk | 48
	if aV != cD {
		cH = aV
		cI = gj
		goto D
	}
	aW = b + 108
	aX = 1
	k1 = m.G0
	G = k1 - 16
	m.G0 = G
	cE = aX + aV
	if uint32(aX) <= uint32(cE) {
		goto b3
	}
	gl = 0
	Fn27(m, gl, gl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aV = kY
	goto C
bW:
	gg = *(*int32)(unsafe.Add(a, uint32(aU)))
	kT = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gh = 8
	gi = gg << 1
	if uint32(cA) < uint32(gi) {
		goto b5
	}
	cB = cA
b6:
	if uint32(cB) < uint32(gh) {
		goto b7
	}
	cC = cB
b8:
	Fn433(m, F+4, gg, kT, cC, cz, cz)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if kU != 1 {
		goto b9
	}
	kV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn27(m, kV, kW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	cB = gi
	goto b6
b7:
	cC = gh
	goto b8
b9:
	kX = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cC
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = kX
	m.G0 = F + 16
	goto b4
D:
	*(*uint8)(unsafe.Add(a, uint32(cI+cD))) = uint8(k0)
	cJ = c + 14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cJ
	k9 = f0 - gk*10 | 48
	if cH != cJ {
		gu = cI
		goto E
	}
	aY = b + 108
	aZ = 1
	la = m.G0
	H = la - 16
	m.G0 = H
	cK = aZ + cH
	if uint32(aZ) <= uint32(cK) {
		goto ca
	}
	gq = 0
	Fn27(m, gq, gq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cH = k8
	cI = k7
	goto D
b3:
	gm = *(*int32)(unsafe.Add(a, uint32(aW)))
	k2 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	gn = 8
	gp = gm << 1
	if uint32(cE) < uint32(gp) {
		goto cc
	}
	cF = cE
cd:
	if uint32(cF) < uint32(gn) {
		goto ce
	}
	cG = cF
cf:
	Fn433(m, G+4, gm, k2, cG, aX, aX)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if k3 != 1 {
		goto cg
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	k5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn27(m, k4, k5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	cF = gp
	goto cd
ce:
	cG = gn
	goto cf
cg:
	k6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cG
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = k6
	m.G0 = G + 16
	goto cb
E:
	*(*uint8)(unsafe.Add(a, uint32(gu+cJ))) = uint8(k9)
	cN = c + 15
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	gv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gv != cN {
		a1 = gv
		goto F
	}
	a0 = b + 108
	cO = 1
	lh = m.G0
	gw = 16
	I = lh - gw
	m.G0 = I
	cP = c + gw
	if uint32(cO) <= uint32(cP) {
		goto ch
	}
	gx = 0
	Fn27(m, gx, gx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gu = lg
	goto E
ca:
	gr = *(*int32)(unsafe.Add(a, uint32(aY)))
	lb = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	gs = 8
	gt = gr << 1
	if uint32(cK) < uint32(gt) {
		goto cj
	}
	cL = cK
ck:
	if uint32(cL) < uint32(gs) {
		goto cl
	}
	cM = cL
cm:
	Fn433(m, H+4, gr, lb, cM, aZ, aZ)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if lc != 1 {
		goto cn
	}
	ld = *(*int32)(unsafe.Add(a, uint32(H)+8))
	le = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn27(m, ld, le)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	cL = gt
	goto ck
cl:
	cM = gs
	goto cm
cn:
	lf = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cM
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = lf
	m.G0 = H + 16
	goto ci
F:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lo = 58
	*(*uint8)(unsafe.Add(a, uint32(gB+cN))) = uint8(lo)
	cS = c | 16
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	lp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lq = base.I32_div_u_s(lp, int32(1000000000))
	gC = lq + (cn - fZ*60)
	gD = base.I32_div_u_s(gC&255, int32(10))
	lr = gD | 48
	if a1 != cS {
		cW = a1
		cX = gB
		goto G
	}
	a2 = b + 108
	a3 = 1
	ls = m.G0
	J = ls - 16
	m.G0 = J
	cT = a3 + a1
	if uint32(a3) <= uint32(cT) {
		goto co
	}
	gE = 0
	Fn27(m, gE, gE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a1 = ln
	goto F
ch:
	gy = *(*int32)(unsafe.Add(a, uint32(a0)))
	li = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gz = 8
	gA = gy << 1
	if uint32(cP) < uint32(gA) {
		goto cq
	}
	cQ = cP
cr:
	if uint32(cQ) < uint32(gz) {
		goto cs
	}
	cR = cQ
ct:
	Fn433(m, I+4, gy, li, cR, cO, cO)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if lj != 1 {
		goto cu
	}
	lk = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn27(m, lk, ll)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	cQ = gA
	goto cr
cs:
	cR = gz
	goto ct
cu:
	lm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cR
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = lm
	m.G0 = I + 16
	goto cp
G:
	*(*uint8)(unsafe.Add(a, uint32(cX+cS))) = uint8(lr)
	cY = c + 17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	lA = gC - gD*10 | 48
	if cW != cY {
		gM = cX
		goto H
	}
	a4 = b + 108
	a5 = 1
	lB = m.G0
	K = lB - 16
	m.G0 = K
	cZ = a5 + cW
	if uint32(a5) <= uint32(cZ) {
		goto cv
	}
	gI = 0
	Fn27(m, gI, gI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = lz
	cX = ly
	goto G
co:
	gF = *(*int32)(unsafe.Add(a, uint32(a2)))
	lt = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	gG = 8
	gH = gF << 1
	if uint32(cT) < uint32(gH) {
		goto cx
	}
	cU = cT
cy:
	if uint32(cU) < uint32(gG) {
		goto cz
	}
	cV = cU
cA:
	Fn433(m, J+4, gF, lt, cV, a3, a3)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if lu != 1 {
		goto cB
	}
	lv = *(*int32)(unsafe.Add(a, uint32(J)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn27(m, lv, lw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	cU = gH
	goto cy
cz:
	cV = gG
	goto cA
cB:
	lx = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cV
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = lx
	m.G0 = J + 16
	goto cw
H:
	*(*uint8)(unsafe.Add(a, uint32(gM+cY))) = uint8(lA)
	c2 = c + 18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
	lI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if lI != c2 {
		goto I
	}
	a6 = b + 108
	c3 = 1
	lJ = m.G0
	L = lJ - 16
	m.G0 = L
	c4 = c + 19
	if uint32(c3) <= uint32(c4) {
		goto cC
	}
	gN = 0
	Fn27(m, gN, gN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gM = lH
	goto H
cv:
	gJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	lC = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	gK = 8
	gL = gJ << 1
	if uint32(cZ) < uint32(gL) {
		goto cE
	}
	c0 = cZ
cF:
	if uint32(c0) < uint32(gK) {
		goto cG
	}
	c1 = c0
cH:
	Fn433(m, K+4, gJ, lC, c1, a5, a5)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if lD != 1 {
		goto cI
	}
	lE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn27(m, lE, lF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	c0 = gL
	goto cF
cG:
	c1 = gK
	goto cH
cI:
	lG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(a4))) = c1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = lG
	m.G0 = K + 16
	goto cD
I:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lQ = 32
	*(*uint8)(unsafe.Add(a, uint32(lP+c2))) = uint8(lQ)
	c7 = c + 19
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	gR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gR != c7 {
		a8 = gR
		goto J
	}
	a7 = b + 108
	c8 = 1
	lR = m.G0
	N = lR - 16
	m.G0 = N
	c9 = c + 20
	if uint32(c8) <= uint32(c9) {
		goto cJ
	}
	gS = 0
	Fn27(m, gS, gS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	goto I
cC:
	gO = *(*int32)(unsafe.Add(a, uint32(a6)))
	lK = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gP = 8
	gQ = gO << 1
	if uint32(c4) < uint32(gQ) {
		goto cL
	}
	c5 = c4
cM:
	if uint32(c5) < uint32(gP) {
		goto cN
	}
	c6 = c5
cO:
	Fn433(m, L+4, gO, lK, c6, c3, c3)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if lL != 1 {
		goto cP
	}
	lM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn27(m, lM, lN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	c5 = gQ
	goto cM
cN:
	c6 = gP
	goto cO
cP:
	lO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = lO
	m.G0 = L + 16
	goto cK
J:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lY = 43
	*(*uint8)(unsafe.Add(a, uint32(gW+c7))) = uint8(lY)
	dc = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	if a8 != dc {
		dg = a8
		dh = gW
		goto K
	}
	a9 = b + 108
	ba = 1
	lZ = m.G0
	O = lZ - 16
	m.G0 = O
	dd = ba + a8
	if uint32(ba) <= uint32(dd) {
		goto cQ
	}
	gX = 0
	Fn27(m, gX, gX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a8 = lX
	goto J
cJ:
	gT = *(*int32)(unsafe.Add(a, uint32(a7)))
	lS = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gU = 8
	gV = gT << 1
	if uint32(c9) < uint32(gV) {
		goto cS
	}
	da = c9
cT:
	if uint32(da) < uint32(gU) {
		goto cU
	}
	db = da
cV:
	Fn433(m, N+4, gT, lS, db, c8, c8)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if lT != 1 {
		goto cW
	}
	lU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn27(m, lU, lV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	da = gV
	goto cT
cU:
	db = gU
	goto cV
cW:
	lW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(a7))) = db
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = lW
	m.G0 = N + 16
	goto cR
K:
	mb = 48
	*(*uint8)(unsafe.Add(a, uint32(dh+dc))) = uint8(mb)
	di = c + 21
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = di
	if dg != di {
		g5 = dh
		goto L
	}
	bb = b + 108
	bc = 1
	mc = m.G0
	P = mc - 16
	m.G0 = P
	dj = bc + dg
	if uint32(bc) <= uint32(dj) {
		goto cX
	}
	g1 = 0
	Fn27(m, g1, g1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dg = l9
	dh = ma
	goto K
cQ:
	gY = *(*int32)(unsafe.Add(a, uint32(a9)))
	l4 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gZ = 8
	g0 = gY << 1
	if uint32(dd) < uint32(g0) {
		goto cZ
	}
	de = dd
c0:
	if uint32(de) < uint32(gZ) {
		goto c1
	}
	df = de
c2:
	Fn433(m, O+4, gY, l4, df, ba, ba)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if l5 != 1 {
		goto c3
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn27(m, l6, l7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	de = g0
	goto c0
c1:
	df = gZ
	goto c2
c3:
	l8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(a9))) = df
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = l8
	m.G0 = O + 16
	goto cY
L:
	mj = 48
	*(*uint8)(unsafe.Add(a, uint32(g5+di))) = uint8(mj)
	dm = c + 22
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dm
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g6 != dm {
		dr = g6
		goto M
	}
	bd = b + 108
	dn = 1
	mk = m.G0
	Q = mk - 16
	m.G0 = Q
	do = c + 23
	if uint32(dn) <= uint32(do) {
		goto c4
	}
	g7 = 0
	Fn27(m, g7, g7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g5 = mi
	goto L
cX:
	g2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	md = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	g3 = 8
	g4 = g2 << 1
	if uint32(dj) < uint32(g4) {
		goto c6
	}
	dk = dj
c7:
	if uint32(dk) < uint32(g3) {
		goto c8
	}
	dl = dk
c9:
	Fn433(m, P+4, g2, md, dl, bc, bc)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if me != 1 {
		goto da
	}
	mf = *(*int32)(unsafe.Add(a, uint32(P)+8))
	mg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn27(m, mf, mg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	dk = g4
	goto c7
c8:
	dl = g3
	goto c9
da:
	mh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bb))) = dl
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = mh
	m.G0 = P + 16
	goto c5
M:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mr = 48
	*(*uint8)(unsafe.Add(a, uint32(hb+dm))) = uint8(mr)
	ds = c + 23
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	if dr != ds {
		hg = hb
		goto N
	}
	be = b + 108
	bf = 1
	ms = m.G0
	R = ms - 16
	m.G0 = R
	dt = bf + dr
	if uint32(bf) <= uint32(dt) {
		goto db
	}
	hc = 0
	Fn27(m, hc, hc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dr = mq
	goto M
c4:
	g8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	ml = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	g9 = 8
	ha = g8 << 1
	if uint32(do) < uint32(ha) {
		goto dd
	}
	dp = do
de:
	if uint32(dp) < uint32(g9) {
		goto df
	}
	dq = dp
dg:
	Fn433(m, Q+4, g8, ml, dq, dn, dn)
	a = m.M
	mm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if mm != 1 {
		goto dh
	}
	mn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	mo = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn27(m, mn, mo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	dp = ha
	goto de
df:
	dq = g9
	goto dg
dh:
	mp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dq
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = mp
	m.G0 = Q + 16
	goto dc
N:
	mz = 48
	*(*uint8)(unsafe.Add(a, uint32(hg+ds))) = uint8(mz)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c | 24
	nm = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(79))<<32 | base.I64_extend_i32_u(b+96)
	hh = b + 84
	hi = 1048990
	hj = 16
	dw = b + hj
	mA = m.G0
	o = mA - hj
	m.G0 = o
	if dw&1 == 0 {
		goto di
	}
	Z = int32(uint32(dw) >> 1)
O:
	if Z != 0 {
		goto dj
	}
dk:
	hv = 0
	hw = 1
dl:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hx
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hw
	*(*int32)(unsafe.Add(a, uint32(o))) = hv
	mB = Fn91(m, o, 1063220, hi, dw)
	a = m.M
	if mB == hx {
		goto dm
	}
	Fn131(m, 1063260, 86, o+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	my = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hg = my
	goto N
db:
	hd = *(*int32)(unsafe.Add(a, uint32(be)))
	mt = *(*int32)(unsafe.Add(a, uint32(be)+4))
	he = 8
	hf = hd << 1
	if uint32(dt) < uint32(hf) {
		goto do
	}
	du = dt
dp:
	if uint32(du) < uint32(he) {
		goto dq
	}
	dv = du
dr:
	Fn433(m, R+4, hd, mt, dv, bf, bf)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if mu != 1 {
		goto ds
	}
	mv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn27(m, mv, mw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	du = hf
	goto dp
dq:
	dv = he
	goto dr
ds:
	mx = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = dv
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = mx
	m.G0 = R + 16
	goto dn
dt:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if mD != 0 {
		mE = *(*int32)(unsafe.Add(a, uint32(b)+100))
		Fn1868(m, mE)
		a = m.M
	}
	dz = b + 16
	mF = m.G0
	e = mF - 64
	m.G0 = e
	mG = Fn1769(m, 1131880, e+40)
	a = m.M
	if mG != -1 {
		goto du
	}
	mH = 0
	no = int64(*(*uint32)(unsafe.Add(a, _consts[27])))
	mI = *(*int32)(unsafe.Add(a, _consts[28]))
	if mI == 1126152 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 1126152
dv:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = no << 32
	Fn131(m, 1126034, 43, e+24, 1126436, 1126468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn27(m, hu, ht)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	hs = Fn1864(m, Z)
	a = m.M
	if hs != 0 {
		hv = Z
		hw = hs
		goto dl
	}
	ht = Z
	hu = 1
	goto P
di:
	hk = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if hk == 0 {
		goto dk
	}
	hl = 0
	S = hk
	aj = hl
	hm = hi
	bg = hl
dw:
	bh = hm + 1
	if -1 < base.I32_extend8_s(S) {
		goto dx
	}
	if S&255 != 128 {
		goto dy
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	ak = aj + hn
	bi = bh + hn + 2
	bj = bg
Q:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if hq != 0 {
		S = hq
		aj = ak
		hm = bi
		bg = bj
		goto dw
	}
	if bj&base.B2i32(uint32(ak) < 16) != 0 {
		Z = 0
		goto O
	}
	hr = 0
	dy = ak << 1
	if dy < hr {
		ht = dy
		hu = hr
		goto P
	}
	Z = dy
	goto O
dx:
	hp = S & 255
	ak = aj + hp
	bi = bh + hp
	bj = bg
	goto Q
dy:
	ho = base.I32_rotr(S&3, int32(8))
	dx = 2
	ak = aj
	bi = bh + int32(uint32(ho<<5&1073741824|ho<<7)>>29) + int32(uint32(S)>>1)&dx + int32(uint32(S)>>(uint(dx)%32))&dx
	bj = base.B2i32(aj == 0) | bg
	goto Q
dm:
	mC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(hh)+8)) = mC
	nn = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(hh))) = nn
	m.G0 = o + 16
	goto dt
dz:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dA = hB >> 13
	hC = dA + -1
	if dA <= 0 {
		goto dA
	}
	dB = hC
	hG = 0
dB:
	ns = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = ns
	mK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = mK
	nt = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = nt
	mL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = mL
	nu = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = nu
	mM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = mM
	nv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = nv
	mN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 50
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 214748364803
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 17179869184
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bk
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	mP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = mP
	nx = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = nx
	hH = base.I32_div_s(dB, int32(100))
	hI = 2
	mQ = base.I32_div_u_s(mO, int32(1000000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = (nw+base.I64_extend_i32_s(int32(uint32(hB)>>4)&511+hG-hH+dB*1461>>(uint(hI)%32)+hH>>(uint(hI)%32)+-719163)*86400)*1000 + base.I64_extend_i32_u(mQ)
	mR = m.G0
	bl = mR - 16
	m.G0 = bl
	hJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hK == bk {
		goto dC
	}
	hL = hK
	T = hJ
dD:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	hM = 3
	if mS&hM != hM {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 16843009
	mT = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(T))) = 72340172838076673
	al = mT ^ 3
	hN = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = hN + -1
	if hN != 0 {
		goto R
	}
	mU = *(*int32)(unsafe.Add(a, uint32(al)))
	if mU == 0 {
		goto dE
	}
	mV = *(*int32)(unsafe.Add(a, uint32(al+4)))
	Fn1867(m, mV)
	a = m.M
dE:
	Fn1867(m, al)
	a = m.M
R:
	hO = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if hO&7 != 0 {
		goto S
	}
	dC = hO + -8
	mW = *(*int32)(unsafe.Add(a, uint32(dC)))
	hP = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = hP
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dC
	if hP != 0 {
		goto S
	}
	Fn244(m, bl+12)
	a = m.M
S:
	hQ = hL + -1
	if hQ != 0 {
		hL = hQ
		T = T + 16
		goto dD
	}
dC:
	mX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if mX == 0 {
		goto dF
	}
	Fn1867(m, hJ)
	a = m.M
dF:
	m.G0 = bl + 16
	m.G0 = b + 144
	return
du:
	hy = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 1000000000 <= uint32(hy) {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = hy
	np = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = np
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	Fn1636(m, e+40, e+8, e+24)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dH = *(*int64)(unsafe.Add(a, uint32(e)+48))
	nq = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if nq == 1 {
		goto dH
	}
	hY = 86400
	hZ = base.I64_div_s(dH, hY)
	dI = dH - hZ*hY
	h0 = dI>>63 + hZ
	if uint64(h0+-2146764485) < 18446744069414584320 {
		goto dI
	}
	hA = Fn58(m, base.I32_wrap_i64(h0)+719163)
	a = m.M
	if hA != 0 {
		goto dJ
	}
dI:
	Fn125(m, 1065496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = hz
	*(*int32)(unsafe.Add(a, uint32(dz))) = hA
	nr = dI>>63&86400 + dI
	*(*uint32)(unsafe.Add(a, uint32(dz)+4)) = uint32(nr)
	m.G0 = e + 64
	goto dz
dH:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hz
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dH
	Fn131(m, 1065528, 29, e+40, 1065512, 1065560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(1126344))<<32 | 2
	Fn131(m, 1126034, 43, e+24, 1126436, 1126452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	hD = 1
	hE = 400
	mJ = base.I32_div_u_s(hD-dA, hE)
	hF = mJ + hD
	dB = hF*hE + hC
	hG = hF * -146097
	goto dB
}
func Fn765(m *base.Module, l0 int32) int32 {
	a := m.M
	var dv, b, bv, at, F, P, bw, s, t, dw, u, dx, au, Q, bx, av int32
	var dy, by, v, bz, dz, l, aw, dA, bA, dB, dC, bB, dD, bC, ax, g int32
	var R, S, bD, bE, dE, ay, az, dF, bF, T, aA, bG, bH, i, dG, aB int32
	var U, bI, aC, dH, bJ, w, bK, dI, n, aD, dJ, bL, dK, dL, bM, dM int32
	var bN, aE, h, V, W, bO, bP, dN, aF, aG, dO, bQ, X, aH, bR, bS int32
	var j, dP, Y, dQ, bT, Z, aI, bU, bV, aa, bW, bX, bY, bZ, dR, aJ int32
	var b0, dS, b1, b2, b3, dT, dU, dV, dW, b4, aK, dX, b5, b6, b7, b8 int32
	var dY, b9, x, dZ, ab, d0, ca, ac, aL, cb, cc, ad, cd, ce, cf, cg int32
	var ch, ci, d1, G, d2, d3, cj, d4, d5, d6, d7, ck, aM, d8, cl, cm int32
	var cn, co, d9, cp, cq, y, ea, H, d, cr, eb, o, ec, aN, I, ae int32
	var af, aO, aP, cs, ed, aQ, ct, aR, aS, aT, aU, cu, cv, cw, cx, cy int32
	var ag, aV, cz, cA, cB, aW, ah, J, aX, ai, aj, aY, aZ, cC, ee, a0 int32
	var cD, a1, a2, a3, a4, cE, cF, cG, cH, cI, ak, a5, cJ, cK, cL, a6 int32
	var ef, eg, a7, cM, p, eh, al, a8, am, K, z, cN, ei, A, cO, ej int32
	var ek, cP, cQ, el, q, em, en, eo, ep, a9, L, an, ao, ba, N, cR int32
	var eq, bb, cS, bc, bd, be, bf, cT, cU, cV, cW, cX, ap, bg, cY, cZ int32
	var c0, bh, er, es, et, eu, ev, c1, O, ew, e, k, ex, c2, bi, ey int32
	var c, bj, c3, c4, c5, ez, bk, c6, c7, bl, c8, c9, eA, eB, da, f int32
	var aq, bm, db, dc, ar, dd, de, df, dg, dh, bn, di, bo, dj, dk, eC int32
	var bp, bq, B, as, C, dl, dm, br, eD, eE, eF, dn, bs, eG, do, dp int32
	var dq, bt, dr, ds, eH, eI, dt, eJ, D, eK, E, du, r int32
	var bu, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, fx, fy, fz, fA, fB, fC int64
	dv = m.G0
	b = dv - 320
	m.G0 = b
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv < 0 {
		goto K
	}
	at = 3
L:
	switch at {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	case 8:
		goto T
	case 9:
		goto U
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	du = (eo<<3 | 2) & 10
V:
	Fn307(m, l0)
	a = m.M
	r = du
b:
	m.G0 = b + 320
	return r
W:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(at+-2) < 7 {
		r = E
		goto b
	}
	du = E
	goto V
a:
	aq = Fn1865(m, 780)
	a = m.M
	if aq == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+776)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4294967297
	bm = Fn1865(m, 8)
	a = m.M
	if bm == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(bm))) = 4294967297
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	if f != 0 {
		goto aa
	}
	dc = db
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	dd = base.B2i32(f != ar)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dd
	Fn390(m, b+280, b+120)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if de == ar {
		goto o
	}
	df = b + 300
	dg = 1
	dh = b + 204 | dg
	bn = b + 280 | dg
	di = b + 252
	bo = de
ac:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dk = bo + dj<<4
	fu = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(di))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fx
	eC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eC
	bp = bo + dj*12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+180))
	if bq == -1 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(bp)+188))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+184))
	fy = *(*int64)(unsafe.Add(a, uint32(df)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fz
	if uint32(B) < 12 {
		goto ad
	}
	C = Fn1865(m, 16)
	a = m.M
	if C == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = as
	dl = C | 3
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dl
	br = dl
p:
	eD = *(*int32)(unsafe.Add(a, uint32(bn)+7))
	*(*int32)(unsafe.Add(a, uint32(dh)+7)) = eD
	fA = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(dh))) = fA
	eE = Fn765(m, b+248)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(br)
	Fn742(m, b+16, b+192, b+204, eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eF == 0 {
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dn&7 != 0 {
		goto d
	}
	bs = dn + -8
	eG = *(*int32)(unsafe.Add(a, uint32(bs)))
	do = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = do
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bs
	if do != 0 {
		goto d
	}
	Fn244(m, b+248)
	a = m.M
d:
	Fn390(m, b+280, b+120)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dp != 0 {
		bo = dp
		goto ac
	}
o:
	Fn390(m, b+248, b+120)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dq == 0 {
		goto ae
	}
	bt = dq
af:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ds = bt + dr*12
	eH = *(*int32)(unsafe.Add(a, uint32(ds)+180))
	if eH != 0 {
		eI = *(*int32)(unsafe.Add(a, uint32(ds+180)+4))
		Fn1868(m, eI)
		a = m.M
	}
	Fn307(m, bt+dr<<4)
	a = m.M
	Fn390(m, b+248, b+120)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dt != 0 {
		bt = dt
		goto af
	}
ae:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fB
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eJ
	D = Fn1865(m, 56)
	a = m.M
	if D == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(D))) = 4294967297
	fC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = fC
	eK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = eK
	E = D + 8
	goto c
q:
	f = 0
	goto a
r:
	bi = l0 + 4
	ey = m.G0
	c = ey - 48
	m.G0 = c
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 0 {
		goto ag
	}
	c3 = 0
	bk = c3
	c6 = c3
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	Fn390(m, c+36, c)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c7 == 0 {
		goto ai
	}
	bl = c7
aj:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c9 = bl + c8*12
	eA = *(*int32)(unsafe.Add(a, uint32(c9)+180))
	if eA == 0 {
		goto ak
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c9+180)+4))
	Fn1867(m, eB)
	a = m.M
ak:
	Fn307(m, bl+c8<<4)
	a = m.M
	Fn390(m, c+36, c)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if da != 0 {
		bl = da
		goto aj
	}
ai:
	m.G0 = c + 48
	r = c2
	goto b
al:
	if d == 0 {
		goto q
	}
	a9 = H
	L = d
am:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(L)+314)))
	if an != 0 {
		goto an
	}
	bh = an
s:
	if a9 == 0 {
		f = d
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(L+bh<<2)+320))
	a9 = a9 + -1
	L = er
	goto am
O:
	ep = Fn768(m, l0)
	a = m.M
	r = ep
	goto b
ao:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if d == 0 {
		goto q
	}
	aN = H
	I = d
aA:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(I)+314)))
	if ae != 0 {
		goto aB
	}
	aW = ae
t:
	if aN != 0 {
		goto aC
	}
	ah = 0
aD:
	J = d
	aX = H
aE:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(J)+314)))
	if ai != 0 {
		goto aF
	}
	a6 = ai
u:
	if aX == 0 {
		f = d
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(J+a6<<2)+320))
	J = ef
	aX = aX + -1
	goto aE
U:
	eb = m.G0
	o = eb - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 97
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1093796
	ec = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(ec)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1093844
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch cr + -1 {
	case 0:
		goto al
	case 1:
		goto az
	default:
		f = d
		goto a
	}
S:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = Fn1865(m, 524)
	a = m.M
	if ac == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = 4294967297
	aL = Fn1865(m, 8)
	a = m.M
	if aL == 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(aL))) = 4294967297
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	if ab != 0 {
		goto aG
	}
	cc = cb
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	cd = base.B2i32(ab != ad)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
	Fn389(m, b+280, b+120)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ce == ad {
		goto v
	}
	cf = b + 228
	cg = b + 280 | 4
	ch = b + 260
	ci = ce
aI:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	G = ci + d1<<4
	fa = *(*int64)(unsafe.Add(a, uint32(G)+176))
	*(*int64)(unsafe.Add(a, uint32(ch))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(G)+184))
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = fb
	d2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d2
	fc = *(*int64)(unsafe.Add(a, uint32(G)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fe
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d3
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if cj == -1 {
		goto v
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(cg))) = ff
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cj
	fg = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fh
	d5 = Fn765(m, b+280)
	a = m.M
	d6 = Fn765(m, b+248)
	a = m.M
	Fn405(m, b+8, b+180, d5, d6)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d7 == 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ck&7 != 0 {
		goto e
	}
	aM = ck + -8
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	cl = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aM
	if cl != 0 {
		goto e
	}
	Fn244(m, b+248)
	a = m.M
e:
	Fn389(m, b+280, b+120)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cm != 0 {
		ci = cm
		goto aI
	}
v:
	Fn389(m, b+248, b+120)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cn == 0 {
		goto aJ
	}
	co = cn
aK:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cp = co + d9<<4
	Fn307(m, cp)
	a = m.M
	Fn307(m, cp+176)
	a = m.M
	Fn389(m, b+248, b+120)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cq != 0 {
		co = cq
		goto aK
	}
aJ:
	y = Fn1865(m, 56)
	a = m.M
	if y == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967297
	fi = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = fi
	ea = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ea
	E = y + 8
	goto c
R:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = Fn1865(m, 396)
	a = m.M
	if Z == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967297
	aI = Fn1865(m, 8)
	a = m.M
	if aI == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(aI))) = 4294967297
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aI
	if Y != 0 {
		goto aL
	}
	bV = bU
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	bW = base.B2i32(Y != aa)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	Fn388(m, b+248, b+120)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bX == aa {
		goto w
	}
	bY = b + 248 | 4
	bZ = bX
aN:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aJ = bZ + dR<<4
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b0 == -1 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = dS
	e8 = *(*int64)(unsafe.Add(a, uint32(aJ)+4))
	*(*int64)(unsafe.Add(a, uint32(bY))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b0
	b1 = b + 248
	b2 = Fn765(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b3
	Fn268(m, b+280, b1)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dU = Fn291(m, b+172)
	a = m.M
	Fn664(m, b, dU, dT, b3, b2)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(b)))
	if dV&1 != 0 {
		goto aO
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dW + 1
f:
	Fn388(m, b+248, b+120)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if b6 != 0 {
		bZ = b6
		goto aN
	}
w:
	Fn388(m, b+248, b+120)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if b7 == 0 {
		goto aP
	}
	b8 = b7
aQ:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn307(m, b8+dY<<4)
	a = m.M
	Fn388(m, b+248, b+120)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if b9 != 0 {
		b8 = b9
		goto aQ
	}
aP:
	x = Fn1865(m, 56)
	a = m.M
	if x == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(x))) = 4294967297
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = e9
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = dZ
	E = x + 8
	goto c
Q:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = U + bI<<4
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bI == aB {
		X = U
		goto x
	}
	bJ = b + 120 | 4
	w = U
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if bK == -1 {
		goto aS
	}
	dI = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = dI
	eX = *(*int64)(unsafe.Add(a, uint32(w+4)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	n = b + 80
	aD = Fn765(m, b+120)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	switch dJ {
	default:
	case 1:
		goto aT
	case 2:
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bM) <= 5 {
		aE = bM
		goto z
	}
aU:
	Fn748(m, n)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(n)))
	switch dM {
	default:
	case 1:
		goto g
	case 2:
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bN) < 6 {
		aE = bN
		goto z
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = Q + bx<<4
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bx == au {
		T = Q
		goto A
	}
	by = b + 120 | 4
	v = Q
aV:
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if bz == -1 {
		goto aW
	}
	dz = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = dz
	eM = *(*int64)(unsafe.Add(a, uint32(v+4)))
	*(*int64)(unsafe.Add(a, uint32(by))) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	l = b + 40
	aw = Fn765(m, b+120)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	switch dA {
	default:
	case 1:
		goto aX
	case 2:
		goto B
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bB) <= 5 {
		ax = bB
		goto C
	}
aY:
	Fn748(m, l)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(l)))
	switch dD {
	default:
	case 1:
		goto h
	case 2:
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bC) < 6 {
		ax = bC
		goto C
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(s) < 12 {
		goto aZ
	}
	t = Fn1865(m, 16)
	a = m.M
	if t == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t | 3
D:
	u = Fn1865(m, 56)
	a = m.M
	if u == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	eL = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = eL
	dx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dx
	r = u + 8
	goto b
M:
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(bu+268435456) < 536870912 {
		goto a0
	}
	F = Fn1865(m, 56)
	a = m.M
	if F == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 4294967297
	Fn307(m, l0)
	a = m.M
	r = F + 8
	goto b
K:
	at = bv ^ -2147483648
	goto L
a0:
	Fn307(m, l0)
	a = m.M
	r = base.I32_wrap_i64(bu)<<3 | 1
	goto b
aZ:
	if s == 0 {
		goto a1
	}
	base.MemoryCopy(m, b+28|1, P, s)
a1:
	dw = s<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(dw)
	if bw == 0 {
		goto D
	}
	Fn1868(m, P)
	a = m.M
	goto D
i:
	if dy != 0 {
		Fn1868(m, Q)
		a = m.M
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = eR
	i = Fn1865(m, 56)
	a = m.M
	if i == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	eS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = eW
	dG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = dG
	E = i + 8
	goto c
A:
	if av == T {
		goto i
	}
	aA = T
	bG = int32(uint32(av-T) >> 4)
a2:
	Fn307(m, aA)
	a = m.M
	bH = bG + -1
	if bH != 0 {
		aA = aA + 16
		bG = bH
		goto a2
	}
	goto i
aW:
	T = v + 16
	goto A
j:
	bF = v + 16
	if bF != av {
		v = bF
		goto aV
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(g+az<<2))) = aw
	dF = *(*int32)(unsafe.Add(a, uint32(g)+260))
	*(*int32)(unsafe.Add(a, uint32(g)+260)) = dF + 1
	goto j
E:
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+260)) = ay
	az = ay
	goto k
a3:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn749(m, b+44, aw)
	a = m.M
	goto j
h:
	g = Fn746(m, b+44)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)+260))
	S = *(*int32)(unsafe.Add(a, uint32(g)+256))
	if S != 0 {
		goto a4
	}
	if R == 64 {
		goto a3
	}
a4:
	if S == R {
		goto a5
	}
	if R != 64 {
		az = R
		goto k
	}
	if S == 64 {
		ay = 0
		goto E
	}
	bD = S << 2
	bE = 256 - bD
	if bE == 0 {
		goto a6
	}
	base.MemoryCopy(m, g, g+bD, bE)
a6:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+256))
	ay = 64 - dE
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(l+ax<<2)+12)) = aw
	goto j
aX:
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(bA)+264))
	if dB != 0 {
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bA)+268))
	if dC != 64 {
		goto h
	}
	goto aY
a5:
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = 0
	az = 0
	goto k
l:
	if dH != 0 {
		Fn1868(m, U)
		a = m.M
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = e2
	j = Fn1865(m, 56)
	a = m.M
	if j == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = e7
	dP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = dP
	E = j + 8
	goto c
x:
	if aC == X {
		goto l
	}
	aH = X
	bR = int32(uint32(aC-X) >> 4)
a7:
	Fn307(m, aH)
	a = m.M
	bS = bR + -1
	if bS != 0 {
		aH = aH + 16
		bR = bS
		goto a7
	}
	goto l
aS:
	X = w + 16
	goto x
m:
	bQ = w + 16
	if bQ != aC {
		w = bQ
		goto aR
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(h+aG<<2))) = aD
	dO = *(*int32)(unsafe.Add(a, uint32(h)+260))
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = dO + 1
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = aF
	aG = aF
	goto n
a8:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn749(m, b+84, aD)
	a = m.M
	goto m
g:
	h = Fn746(m, b+84)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(h)+260))
	W = *(*int32)(unsafe.Add(a, uint32(h)+256))
	if W != 0 {
		goto a9
	}
	if V == 64 {
		goto a8
	}
a9:
	if W == V {
		goto ba
	}
	if V != 64 {
		aG = V
		goto n
	}
	if W == 64 {
		aF = 0
		goto F
	}
	bO = W << 2
	bP = 256 - bO
	if bP == 0 {
		goto bb
	}
	base.MemoryCopy(m, h, h+bO, bP)
bb:
	dN = *(*int32)(unsafe.Add(a, uint32(h)+256))
	aF = 64 - dN
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aE + 1
	*(*int32)(unsafe.Add(a, uint32(n+aE<<2)+12)) = aD
	goto m
aT:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bL)+264))
	if dK != 0 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bL)+268))
	if dL != 64 {
		goto g
	}
	goto aU
ba:
	*(*int64)(unsafe.Add(a, uint32(h)+256)) = 0
	aG = 0
	goto n
aL:
	bV = dQ
	goto aM
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b4&7 != 0 {
		goto f
	}
	aK = b4 + -8
	dX = *(*int32)(unsafe.Add(a, uint32(aK)))
	b5 = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aK
	if b5 != 0 {
		goto f
	}
	Fn244(m, b+248)
	a = m.M
	goto f
aG:
	cc = d0
	goto aH
aC:
	en = *(*int32)(unsafe.Add(a, uint32(I+aW<<2)+320))
	aN = aN + -1
	I = en
	goto aA
aB:
	af = I + 188
	aO = 0
	aP = I
	cs = ae * 12
bc:
	ed = *(*int32)(unsafe.Add(a, uint32(af+-4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	ct = 3
	if uint32(aQ) < uint32(ct) {
		goto bd
	}
	aR = ct
be:
	aS = 0
	if aR == aS {
		ag = aS
		goto G
	}
	aT = 1093692
	aU = ed
	cu = aR
bf:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if cv != cw {
		goto bg
	}
	cx = 1
	cy = cu + -1
	if cy != 0 {
		aT = aT + cx
		aU = aU + cx
		cu = cy
		goto bf
	}
	ag = aS
G:
	if ag != 0 {
		goto bh
	}
	aV = 3 - aQ
bi:
	cz = 0
	cA = (base.B2i32(cz < aV) - base.B2i32(aV < cz)) & 255
	if cA != 1 {
		goto bj
	}
	cB = cs + -12
	if cB != 0 {
		af = af + 12
		aO = aO + 1
		aP = aP + 16
		cs = cB
		goto bc
	}
	aW = ae
	goto t
bj:
	if cA == 0 {
		ah = aP
		goto aD
	}
	aW = aO
	goto t
bd:
	aR = aQ
	goto be
bg:
	ag = cv - cw
	goto G
bh:
	aV = ag
	goto bi
bk:
	if ah == 0 {
		f = d
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eg != -2147483646 {
		f = d
		goto a
	}
	a7 = b + 120
	cM = ah + 4
	p = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if p != 0 {
		goto bl
	}
	a8 = 1
H:
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(a7))) = p
	am = b + 248
	K = b + 120
	z = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(z) < 12 {
		goto bm
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(K)))
	A = Fn1864(m, 16)
	a = m.M
	if A == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(am))) = A | 3
bo:
	cP = b + 120
	Fn435(m, cP, aZ)
	a = m.M
	cQ = b + 248
	el = Fn765(m, cP)
	a = m.M
	q = Fn1864(m, 56)
	a = m.M
	if q != 0 {
		goto bp
	}
	Fn34(m, 8, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aj = J + 188
	aY = 0
	aZ = J
	cC = ai * 12
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(aj+-4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	cD = 5
	if uint32(a0) < uint32(cD) {
		goto br
	}
	a1 = cD
bs:
	a2 = 0
	if a1 == a2 {
		ak = a2
		goto I
	}
	a3 = 1084421
	a4 = ee
	cE = a1
bt:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cF != cG {
		goto bu
	}
	cH = 1
	cI = cE + -1
	if cI != 0 {
		a3 = a3 + cH
		a4 = a4 + cH
		cE = cI
		goto bt
	}
	ak = a2
I:
	if ak != 0 {
		goto bv
	}
	a5 = 5 - a0
bw:
	cJ = 0
	cK = (base.B2i32(cJ < a5) - base.B2i32(a5 < cJ)) & 255
	if cK != 1 {
		goto bx
	}
	cL = cC + -12
	if cL != 0 {
		aj = aj + 12
		aY = aY + 1
		aZ = aZ + 16
		cC = cL
		goto bq
	}
	a6 = ai
	goto u
bx:
	if cK == 0 {
		goto bk
	}
	a6 = aY
	goto u
br:
	a1 = a0
	goto bs
bu:
	ak = cF - cG
	goto I
bv:
	a5 = ak
	goto bw
by:
	Fn27(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	eh = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	al = Fn1864(m, p)
	a = m.M
	if al == 0 {
		goto by
	}
	if p == 0 {
		a8 = al
		goto H
	}
	base.MemoryCopy(m, al, eh, p)
	a8 = al
	goto H
bn:
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	cO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if z == 0 {
		goto bz
	}
	base.MemoryCopy(m, b+249, cO, z)
bz:
	ej = z<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	if ek == 0 {
		goto bA
	}
	Fn1867(m, cO)
	a = m.M
bA:
	goto bo
bB:
	c2 = q + 8
	goto r
bp:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 9
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967297
	fj = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fj
	em = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = em
	goto bB
bC:
	es = *(*int32)(unsafe.Add(a, uint32(N)))
	if es != -2147483646 {
		f = d
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if et != 4 {
		f = d
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(N+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev != 1414090325 {
		f = d
		goto a
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	O = b + 120
	ew = m.G0
	e = ew - 48
	m.G0 = e
	fk = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fo
	k = Fn1864(m, 56)
	a = m.M
	if k != 0 {
		goto bD
	}
	Fn34(m, 8, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ao = L + 188
	ba = 0
	N = L
	cR = an * 12
bE:
	eq = *(*int32)(unsafe.Add(a, uint32(ao+-4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	cS = 3
	if uint32(bb) < uint32(cS) {
		goto bF
	}
	bc = cS
bG:
	bd = 0
	if bc == bd {
		ap = bd
		goto J
	}
	be = 1093692
	bf = eq
	cT = bc
bH:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cU != cV {
		goto bI
	}
	cW = 1
	cX = cT + -1
	if cX != 0 {
		be = be + cW
		bf = bf + cW
		cT = cX
		goto bH
	}
	ap = bd
J:
	if ap != 0 {
		goto bJ
	}
	bg = 3 - bb
bK:
	cY = 0
	cZ = (base.B2i32(cY < bg) - base.B2i32(bg < cY)) & 255
	if cZ != 1 {
		goto bL
	}
	c0 = cR + -12
	if c0 != 0 {
		ao = ao + 12
		ba = ba + 1
		N = N + 16
		cR = c0
		goto bE
	}
	bh = an
	goto s
bL:
	if cZ == 0 {
		goto bC
	}
	bh = ba
	goto s
bF:
	bc = bb
	goto bG
bI:
	ap = cU - cV
	goto J
bJ:
	bg = ap
	goto bK
bM:
	c2 = k + 8
	goto r
bD:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	fp = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+44)) = ft
	ex = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = ex
	m.G0 = e + 48
	goto bM
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bj
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c5
	ez = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bk = 1
	c6 = ez
	goto ah
aa:
	dc = cr
	goto ab
ad:
	if B == 0 {
		goto bN
	}
	base.MemoryCopy(m, bn, as, B)
bN:
	dm = B<<2 | 1
	if bq == 0 {
		br = dm
		goto p
	}
	Fn1868(m, as)
	a = m.M
	br = dm
	goto p
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c7, gB, b, bi, bj, aA, T, aB, c8, gC, gD, c9, gE, gF, C, gG int32
	var da, db, gH, aC, K, dc, bk, bl, dd, de, bm, gI, df, dg, gJ, dh int32
	var gK, Z, bn, gL, u, g, gM, gN, aa, ab, di, dj, dk, bo, bp, bq int32
	var dl, gO, dm, dn, br, bs, gP, do, aD, dp, gQ, dq, gR, aE, dr, c int32
	var gS, gT, gU, gV, bt, gW, v, h, gX, gY, ac, ad, ds, dt, du, bu int32
	var bv, bw, dv, gZ, dw, dx, bx, by, g0, dy, aF, dz, g1, dA, g2, aG int32
	var dB, f, dC, bz, aH, U, bA, dD, dE, g3, g4, dF, bB, aI, V, bC int32
	var dG, dH, g5, g6, dI, g7, dJ, aJ, g8, dK, dL, g9, aK, L, dM, bD int32
	var N, dN, bE, dO, dP, ha, dQ, dR, hb, dS, dT, dU, hc, dV, dW, hd int32
	var dX, dY, he, aL, hf, aM, O, dZ, bF, bG, d0, d1, bH, hg, d2, d3 int32
	var hh, d4, ae, bI, hi, d5, d6, W, bJ, d7, hj, hk, hl, bK, d8, bL int32
	var d9, bM, X, bN, ea, hm, hn, ho, eb, ec, ed, ee, hp, hq, o, bO int32
	var hr, ef, eg, eh, ei, bP, Y, s, af, aN, hs, ht, aO, ej, ek, el int32
	var em, en, eo, bQ, bR, hu, ep, eq, er, es, hv, hw, hx, bS, hy, et int32
	var eu, hz, bT, ev, aP, hA, ew, bU, bV, hB, bW, hC, ex, bX, bY, bZ int32
	var hD, hE, hF, hG, ey, hH, ez, hI, b0, b1, hJ, b2, hK, eA, hL, hM int32
	var hN, eB, aQ, hO, eC, hP, D, hQ, hR, E, hS, hT, ag, hU, F, hV int32
	var G, P, aR, t, eD, hW, hX, b3, b4, eE, eF, hY, aS, hZ, aT, h0 int32
	var d, aU, ah, eG, h1, ai, aV, eH, eI, eJ, h2, b5, eK, eL, eM, h3 int32
	var b6, b7, eN, h4, h5, b8, b9, ca, eO, eP, h6, aW, cb, h7, w, i int32
	var h8, h9, aj, ak, eQ, eR, eS, cc, cd, ce, eT, ia, eU, eV, cf, cg int32
	var ib, eW, aX, eX, ic, eY, id, aY, eZ, aZ, ie, ch, ig, x, j, ih int32
	var ii, al, am, e0, e1, e2, ci, cj, ck, e3, ij, e4, e5, cl, cm, ik int32
	var e6, a0, e7, il, e8, im, a1, e9, k, in, cn, fa, a2, Q, fb, y int32
	var fc, fd, io, ip, iq, an, fe, ff, fg, co, fh, fi, ir, fj, cp, is int32
	var it, cq, iu, fk, fl, iv, iw, cr, ix, iy, cs, fm, iz, iA, H, iB int32
	var ct, cu, cv, fn, fo, iC, a3, cw, iD, z, l, iE, iF, ao, ap, fp int32
	var fq, fr, cx, cy, cz, fs, iG, ft, fu, cA, cB, iH, fv, a4, fw, iI int32
	var fx, iJ, a5, fy, a6, iK, cC, iL, A, n, iM, iN, aq, ar, fz, fA int32
	var fB, cD, cE, cF, fC, iO, fD, fE, cG, cH, iP, fF, a7, fG, iQ, fH int32
	var iR, a8, fI, p, cI, iS, fJ, R, cJ, fK, B, cK, cL, fL, fM, iT int32
	var as, fN, fO, fP, fQ, iU, fR, fS, iV, fT, iW, iX, a9, cM, cN, cO int32
	var cP, fU, ba, iY, fV, iZ, i0, cQ, i1, i2, at, cR, cS, cT, cU, i3 int32
	var fW, i4, fX, i5, fY, bb, au, bc, fZ, i6, i7, f0, f1, f2, bd, i8 int32
	var e, be, av, f3, i9, aw, bf, f4, f5, f6, ja, cV, f7, f8, f9, jb int32
	var cW, cX, ga, jc, jd, gb, je, I, jf, gc, gd, ge, cY, gf, gg, jg int32
	var gh, bg, cZ, c0, c1, jh, gi, gj, ji, J, jj, gk, gl, gm, c2, gn int32
	var gp, jk, c3, ax, gq, jl, gr, gs, jm, bh, S, gt, c4, c5, gu, gv int32
	var c6, jn, gw, gx, jo, gy, ay, az, q, r int32
	var jp, jq, gz, gA, jr, js, jt, ju int64
	c7 = 0
	gB = m.G0
	b = gB - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	bi = *(*int32)(unsafe.Add(a, uint32(l4)+268))
	bj = *(*int32)(unsafe.Add(a, uint32(l4)+264))
	if bi == bj {
		goto Z
	}
	aA = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = T - base.B2i32(T != aA)
	switch aB {
	default:
	case 1:
		goto aa
	case 2:
		C = aA
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(c8)+776))
	if gC != 0 {
		C = aA
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c8)+780))
	C = base.B2i32(gD == 64)
c:
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	if l3 != 0 {
		goto ad
	}
	o = 0
s:
	if 2 <= uint32(T) {
		goto ae
	}
	bO = Fn818(m, l1+8)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(bO)+772))
	ef = *(*int32)(unsafe.Add(a, uint32(bO)+768))
	eg = hr - ef
	if uint32(eg) <= uint32(o) {
		goto af
	}
	eh = bi - bj
	ei = 12
	bP = l2 + -1
	Fn773(m, b+8, bO+ef*ei+o*ei, bP, l3, l4)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af != 0 {
		goto ag
	}
	aN = 0
	if 2 <= uint32(Y) {
		q = aN
		r = s
		goto a
	}
	if Y&1 != 0 {
		goto ah
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ht = Fn816(m, l2, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
ah:
	aO = Fn819(m, l1+4)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(aO)+260))
	ek = 2
	el = ej << (uint(ek) % 32)
	em = *(*int32)(unsafe.Add(a, uint32(aO)+256))
	en = em << (uint(ek) % 32)
	eo = aO + en
	if o == 0 {
		goto ai
	}
	if uint32(ej-em) <= uint32(o) {
		q = aN
		r = s
		goto a
	}
	eB = eo + o<<2
aj:
	aQ = eB
ak:
	hO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hO + eh
	eC = aQ + 4
	if eC != aO+el {
		aQ = eC
		goto ak
	}
	q = aN
	r = s
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 48
	return
b:
	q = ay
	r = az
	goto a
d:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jl = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = jl + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	gs = 0
	if gr != 0 {
		ay = gs
		az = ax
		goto b
	}
	jm = m.G0
	bh = jm - 16
	m.G0 = bh
	S = *(*int32)(unsafe.Add(a, uint32(b+20)))
	gt = *(*int32)(unsafe.Add(a, uint32(S)+268))
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+264))
	if gt == c4 {
		goto al
	}
	c5 = S + c4<<2 + 8
	gu = gt - c4
am:
	gv = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gv&7 != 0 {
		goto t
	}
	c6 = gv + -8
	jn = *(*int32)(unsafe.Add(a, uint32(c6)))
	gw = jn + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = gw
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = c6
	if gw != 0 {
		goto t
	}
	Fn244(m, bh+12)
	a = m.M
t:
	gx = gu + -1
	if gx != 0 {
		c5 = c5 + 4
		gu = gx
		goto am
	}
al:
	if S == -1 {
		goto u
	}
	jo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gy = jo + -1
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = gy
	if gy != 0 {
		goto u
	}
	Fn1867(m, S)
	a = m.M
u:
	m.G0 = bh + 16
	ay = gs
	az = ax
	goto b
v:
	if dC == bz {
		c3 = c2
		goto an
	}
	gn = aH << 2
	if gn == 0 {
		goto ao
	}
	gp = 2
	base.MemoryCopy(m, c+c2<<(uint(gp)%32), f+bz<<(uint(gp)%32), gn)
ao:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+260))
	c3 = jk
an:
	*(*int64)(unsafe.Add(a, uint32(f)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = c3 + aH
	ax = c3
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	gm = gl - gk
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gm
	c2 = gm
	goto v
x:
	if dF == bB {
		gh = cY
		goto ap
	}
	gf = aI << 2
	if gf == 0 {
		goto aq
	}
	gg = 2
	base.MemoryCopy(m, f+cY<<(uint(gg)%32), c+bB<<(uint(gg)%32), gf)
aq:
	jg = *(*int32)(unsafe.Add(a, uint32(f)+260))
	gh = jg
ap:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	bg = gh + aI
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = bg
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+256))
	c0 = bg - cZ
	if 65 <= uint32(c0) {
		goto ar
	}
	if bg == cZ {
		gi = 0
		gj = bg
		goto as
	}
	c1 = c0 << 2
	if c1 == 0 {
		goto at
	}
	base.MemoryCopy(m, c, f+cZ<<2, c1)
at:
	jh = *(*int32)(unsafe.Add(a, uint32(c)+260))
	gi = jh
	gj = c1
as:
	*(*int64)(unsafe.Add(a, uint32(f)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gi + c0
	ax = gj
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = 0
	ge = gd - gc
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = ge
	cY = ge
	goto x
au:
	je = m.G0
	I = je - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 89
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 1092656
	jf = 1
	*(*uint16)(unsafe.Add(a, uint32(I)+28)) = uint16(jf)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 1092700
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = I + 12
	Fn1631(m, I+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ay = 0
	az = gb
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f0
	f2 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f2
	bd = b + 36
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f2) <= uint32(i8) {
		goto av
	}
	e = Fn818(m, l1+8)
	a = m.M
	if l3 == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+772))
	av = *(*int32)(unsafe.Add(a, uint32(e)+768))
	if av != 0 {
		goto ax
	}
	if be == 64 {
		goto ay
	}
ax:
	if av == be {
		goto az
	}
	if be != 64 {
		cX = be
		goto B
	}
	if av == 64 {
		cW = 0
		goto aA
	}
	f3 = (64 - av) * 12
	if f3 == 0 {
		goto aB
	}
	base.MemoryCopy(m, e, e+av*12, f3)
aB:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+768))
	cW = 64 - i9
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+768)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+772)) = cW
	cX = cW
B:
	ga = e + cX*12
	jc = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = jc
	ju = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(ga))) = ju
	jd = *(*int32)(unsafe.Add(a, uint32(e)+772))
	*(*int32)(unsafe.Add(a, uint32(e)+772)) = jd + 1
aC:
	gb = f1
	goto z
C:
	i6 = *(*int32)(unsafe.Add(a, uint32(bc)+268))
	i7 = *(*int32)(unsafe.Add(a, uint32(bc)+264))
	Fn817(m, l1, l3, 1, i6-i7)
	a = m.M
	f0 = bc
	f1 = fZ
	goto A
j:
	if 2 <= uint32(au) {
		f0 = bb
		f1 = au
		goto A
	}
	bc = bb
	fZ = au
	goto C
D:
	if cR == cS {
		ax = cT
		goto d
	}
	if C != 0 {
		q = at
		r = cT
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 63 < uint32(cR-cS) {
		bb = at
		au = cU
		goto j
	}
	if cU != 0 {
		bb = at
		au = cU
		goto j
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fW = Fn816(m, 1, i3)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i4 == 0 {
		goto E
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY
	if fY != 0 {
		goto E
	}
	Fn250(m, l1+4)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	bc = at
	fZ = fW
	goto C
e:
	cw = b + 20
	iD = m.G0
	z = iD - 528
	m.G0 = z
	l = *(*int32)(unsafe.Add(a, uint32(cw)))
	iE = *(*int32)(unsafe.Add(a, uint32(l)))
	if iE != 1 {
		goto aD
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if iF != 1 {
		goto aE
	}
	fy = l
aF:
	m.G0 = z + 528
	a6 = fy + 8
	iK = *(*int32)(unsafe.Add(a, uint32(W)))
	if iK != 2 {
		goto aG
	}
	cC = W + 4
	iL = m.G0
	A = iL - 528
	m.G0 = A
	n = *(*int32)(unsafe.Add(a, uint32(cC)))
	iM = *(*int32)(unsafe.Add(a, uint32(n)))
	if iM != 1 {
		goto aH
	}
	iN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if iN != 1 {
		goto aI
	}
	fI = n
aJ:
	m.G0 = A + 528
	p = fI + 8
	cI = *(*int32)(unsafe.Add(a, uint32(a6)+260))
	iS = *(*int32)(unsafe.Add(a, uint32(a6)+256))
	fJ = cI - iS
	R = *(*int32)(unsafe.Add(a, uint32(p)+256))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+260))
	fK = R - cJ + 64
	if uint32(fJ) < uint32(fK) {
		goto aK
	}
	B = fK
aL:
	cK = cJ - R
	if 65 <= uint32(B+cK) {
		goto aM
	}
	if uint32(B) <= uint32(R) {
		goto aN
	}
	cL = 64 - cK
	if cJ != R {
		goto aO
	}
F:
	*(*int32)(unsafe.Add(a, uint32(p)+260)) = 64
	*(*int32)(unsafe.Add(a, uint32(p)+256)) = cL
	fN = cL
aP:
	fO = cI - B
	fP = B << 2
	if fP == 0 {
		goto aQ
	}
	fQ = 2
	base.MemoryCopy(m, p+(fN-B)<<(uint(fQ)%32), a6+fO<<(uint(fQ)%32), fP)
aQ:
	iU = *(*int32)(unsafe.Add(a, uint32(p)+256))
	fR = iU
	fS = fO
aR:
	*(*int32)(unsafe.Add(a, uint32(a6)+260)) = fS
	*(*int32)(unsafe.Add(a, uint32(p)+256)) = fR - B
	iV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if iV&1 != 0 {
		goto aS
	}
	fT = 1
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iX = Fn816(m, fT, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iX
	*(*int32)(unsafe.Add(a, uint32(l1))) = fT
aS:
	a9 = Fn819(m, l1+4)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(a9)+256))
	cN = *(*int32)(unsafe.Add(a, uint32(a9)+260))
	if cM == cN {
		goto au
	}
	cO = cM + 1
	*(*int32)(unsafe.Add(a, uint32(a9)+256)) = cO
	if cO == cN {
		goto aT
	}
	cP = 2
	fU = cN<<(uint(cP)%32) - cM<<(uint(cP)%32) + -4
	ba = a9 + cO<<(uint(cP)%32)
aU:
	iY = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = iY - a3
	fV = fU + -4
	if fV != 0 {
		fU = fV
		ba = ba + 4
		goto aU
	}
aT:
	iZ = *(*int32)(unsafe.Add(a, uint32(p)+260))
	i0 = *(*int32)(unsafe.Add(a, uint32(p)+256))
	Fn817(m, l1, 0, 1, iZ-i0)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i1 = *(*int32)(unsafe.Add(a, uint32(cQ)+268))
	i2 = *(*int32)(unsafe.Add(a, uint32(cQ)+264))
	at = cQ
	cR = i1
	cS = i2
	cT = B
	goto D
aV:
	ct = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+264))
	cv = 2
	fn = *(*int32)(unsafe.Add(a, uint32(ct)+268))
	if fn == cu {
		goto aW
	}
	fo = ct + cu<<(uint(cv)%32) + fn<<(uint(cv)%32) + (cu^-1)<<(uint(cv)%32) + 8
aX:
	iC = *(*int32)(unsafe.Add(a, uint32(fo)))
	a3 = iC
	goto e
aY:
	iA = m.G0
	H = iA - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 1092580
	iB = 1
	*(*uint16)(unsafe.Add(a, uint32(H)+28)) = uint16(iB)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 1092624
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = H + 12
	Fn1631(m, H+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if C != 0 {
		q = cs
		r = fm
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = cs
	au = iz
	goto j
f:
	cb = b + 20
	h7 = m.G0
	w = h7 - 528
	m.G0 = w
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	h8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if h8 != 1 {
		goto aZ
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h9 != 1 {
		goto a0
	}
	eZ = i
a1:
	m.G0 = w + 528
	aZ = eZ + 8
	ie = *(*int32)(unsafe.Add(a, uint32(X)))
	if ie != 2 {
		goto a2
	}
	ch = X + 4
	ig = m.G0
	x = ig - 528
	m.G0 = x
	j = *(*int32)(unsafe.Add(a, uint32(ch)))
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if ih != 1 {
		goto a3
	}
	ii = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ii != 1 {
		goto a4
	}
	e9 = j
a5:
	m.G0 = x + 528
	k = e9 + 8
	in = *(*int32)(unsafe.Add(a, uint32(aZ)+260))
	cn = *(*int32)(unsafe.Add(a, uint32(aZ)+256))
	fa = in - cn
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+256))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+260))
	fb = a2 - Q + 64
	if uint32(fa) < uint32(fb) {
		goto a6
	}
	y = fb
a7:
	fc = Q - a2
	if 65 <= uint32(y+fc) {
		goto a8
	}
	if uint32(y+Q) < 65 {
		co = Q
		goto a9
	}
	if Q == a2 {
		fe = Q
		ff = Q
		goto ba
	}
	fd = fc << 2
	if fd == 0 {
		goto bb
	}
	base.MemoryCopy(m, k, k+a2<<2, fd)
bb:
	io = *(*int32)(unsafe.Add(a, uint32(k)+260))
	ip = *(*int32)(unsafe.Add(a, uint32(k)+256))
	fe = io
	ff = ip
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+256)) = 0
	fg = fe - ff
	*(*int32)(unsafe.Add(a, uint32(k)+260)) = fg
	co = fg
a9:
	if y == 0 {
		fj = co
		goto bc
	}
	fh = y << 2
	if fh == 0 {
		goto bd
	}
	fi = 2
	base.MemoryCopy(m, k+co<<(uint(fi)%32), aZ+cn<<(uint(fi)%32), fh)
bd:
	ir = *(*int32)(unsafe.Add(a, uint32(k)+260))
	fj = ir
bc:
	*(*int32)(unsafe.Add(a, uint32(aZ)+256)) = y + cn
	*(*int32)(unsafe.Add(a, uint32(k)+260)) = fj + y
	cp = l1 + 4
	is = *(*int32)(unsafe.Add(a, uint32(l1)))
	if is&1 != 0 {
		goto be
	}
	it = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = it - aW
bf:
	fl = 1
	iv = *(*int32)(unsafe.Add(a, uint32(k)+260))
	iw = *(*int32)(unsafe.Add(a, uint32(k)+256))
	Fn817(m, l1, fl, fl, iv-iw)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ix = *(*int32)(unsafe.Add(a, uint32(cr)+264))
	iy = *(*int32)(unsafe.Add(a, uint32(cr)+268))
	if ix == iy {
		ax = y
		goto d
	}
	cs = cr
	fm = y
	goto G
bg:
	b8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+264))
	ca = 2
	eO = *(*int32)(unsafe.Add(a, uint32(b8)+268))
	if eO == b9 {
		goto bh
	}
	eP = b8 + b9<<(uint(ca)%32) + eO<<(uint(ca)%32) + (b9^-1)<<(uint(ca)%32) + 8
bi:
	h6 = *(*int32)(unsafe.Add(a, uint32(eP)))
	aW = h6
	goto f
g:
	eD = 0
	switch P - base.B2i32(P != eD) {
	default:
	case 1:
		goto bj
	case 2:
		aS = eD
		goto k
	}
	if P&1 == 0 {
		aS = t
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+264))
	b4 = 2
	eE = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if eE == b3 {
		goto bk
	}
	eF = t + b3<<(uint(b4)%32) + eE<<(uint(b4)%32) + (b3^-1)<<(uint(b4)%32) + 8
bl:
	hY = *(*int32)(unsafe.Add(a, uint32(eF)))
	aS = hY
k:
	hZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= uint32(hZ) {
		goto bm
	}
	Fn817(m, l1, l3, l2, aS)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	aT = b + 36
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= uint32(h0) {
		goto bn
	}
	d = Fn818(m, l1+8)
	a = m.M
	if l3 == 0 {
		goto bo
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+772))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+768))
	if ah != 0 {
		goto bp
	}
	if aU == 64 {
		goto bq
	}
bp:
	if ah == aU {
		goto br
	}
	if aU != 64 {
		b7 = aU
		goto H
	}
	if ah == 64 {
		b6 = 0
		goto bs
	}
	eG = (64 - ah) * 12
	if eG == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, d+ah*12, eG)
bt:
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+768))
	b6 = 64 - h1
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+768)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+772)) = b6
	b7 = b6
H:
	eN = d + b7*12
	h4 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = h4
	js = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(eN))) = js
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+772))
	*(*int32)(unsafe.Add(a, uint32(d)+772)) = h5 + 1
bu:
	q = 0
	r = s
	goto a
bv:
	hV = m.G0
	G = hV - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	gA = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = gA | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = gA | base.I64_extend_i32_u(G+12)
	Fn92(m, 1048832, G+16, 1095952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	hU = m.G0
	F = hU - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = o
	gz = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = gz | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = gz | base.I64_extend_i32_u(F+12)
	Fn92(m, 1048832, F+16, 1095936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	hT = m.G0
	ag = hT - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 1094168
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 58
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 1094108
	Fn1601(m, ag+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn80(m, 1070412, 43, 1095920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn80(m, 1070412, 43, 1095904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	hR = m.G0
	E = hR - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 69
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1092848
	hS = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+28)) = uint16(hS)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 1092884
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = E + 12
	Fn1631(m, E+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	hP = m.G0
	D = hP - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 69
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 1092848
	hQ = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(hQ)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 1092884
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn1631(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	switch aB {
	default:
		eb = 776
		ec = 780
		ed = 8
	case 1:
		goto bA
	case 2:
		o = -1
		goto s
	}
bB:
	ee = *(*int32)(unsafe.Add(a, uint32(l1+ed)))
	hp = *(*int32)(unsafe.Add(a, uint32(ee+ec)))
	hq = *(*int32)(unsafe.Add(a, uint32(ee+eb)))
	o = hp + (hq ^ -1)
	goto s
ac:
	if l3 != 0 {
		goto bC
	}
	if 1 < uint32(T) {
		at = l4
		cR = bi
		cS = bj
		cT = 0
		goto D
	}
	bI = Fn818(m, l1+8)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(bI)+772))
	d5 = *(*int32)(unsafe.Add(a, uint32(bI)+768))
	if hi == d5 {
		goto bx
	}
	d6 = 0
	W = bI + d5*12
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	switch bJ - base.B2i32(bJ != d6) {
	default:
	case 1:
		goto bD
	case 2:
		a3 = d6
		goto e
	}
	if bJ&1 != 0 {
		goto aV
	}
	hl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a3 = hl
	goto e
ab:
	switch T + -2 {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	gK = m.G0
	Z = gK - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 1094244
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 59
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 1094184
	Fn1601(m, Z+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	gG = *(*int32)(unsafe.Add(a, uint32(l4)))
	da = gG + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = da
	db = 0
	if da != 0 {
		ay = db
		az = c7
		goto b
	}
	gH = m.G0
	aC = gH - 16
	m.G0 = aC
	K = *(*int32)(unsafe.Add(a, uint32(b+20)))
	dc = *(*int32)(unsafe.Add(a, uint32(K)+268))
	bk = *(*int32)(unsafe.Add(a, uint32(K)+264))
	if dc == bk {
		goto bG
	}
	bl = K + bk<<2 + 8
	dd = dc - bk
bH:
	de = *(*int32)(unsafe.Add(a, uint32(bl)))
	if de&7 != 0 {
		goto I
	}
	bm = de + -8
	gI = *(*int32)(unsafe.Add(a, uint32(bm)))
	df = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = df
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bm
	if df != 0 {
		goto I
	}
	Fn244(m, aC+12)
	a = m.M
I:
	dg = dd + -1
	if dg != 0 {
		bl = bl + 4
		dd = dg
		goto bH
	}
bG:
	if K == -1 {
		goto J
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dh = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dh
	if dh != 0 {
		goto J
	}
	Fn1867(m, K)
	a = m.M
J:
	m.G0 = aC + 16
	ay = db
	az = c7
	goto b
aa:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(c9)+264))
	if gE != 0 {
		C = aA
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c9)+268))
	C = base.B2i32(gF == 64)
	goto c
bF:
	switch aB {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
		ae = aB
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	gb = ae
	goto z
bE:
	bn = l1 + 4
	gL = m.G0
	u = gL - 528
	m.G0 = u
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	gM = *(*int32)(unsafe.Add(a, uint32(g)))
	if gM != 1 {
		goto bK
	}
	gN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gN != 1 {
		goto bL
	}
	dr = g
bM:
	m.G0 = u + 528
	c = dr + 8
	gS = *(*int32)(unsafe.Add(a, uint32(c)+260))
	gT = *(*int32)(unsafe.Add(a, uint32(l4)+268))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+256))
	gV = *(*int32)(unsafe.Add(a, uint32(l4)+264))
	if 64 < uint32(gS+gT-(gU+gV)) {
		q = l4
		r = 0
		goto a
	}
	bt = b + 20
	gW = m.G0
	v = gW - 528
	m.G0 = v
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	if gX != 1 {
		goto bN
	}
	gY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gY != 1 {
		goto bO
	}
	dB = h
bP:
	m.G0 = v + 528
	f = dB + 8
	if l3 == 0 {
		goto bQ
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+260))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+256))
	aH = dC - bz
	U = *(*int32)(unsafe.Add(a, uint32(c)+260))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+256))
	dD = U - bA
	if 64 < uint32(aH+dD) {
		goto bz
	}
	if uint32(aH+U) <= 64 {
		c2 = U
		goto v
	}
	if U == bA {
		gk = U
		gl = U
		goto w
	}
	dE = dD << 2
	if dE == 0 {
		goto bR
	}
	base.MemoryCopy(m, c, c+bA<<2, dE)
bR:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	gk = g4
	gl = g3
	goto w
bS:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn34(m, 4, 272)
	a = m.M
	goto K
l:
	*(*int32)(unsafe.Add(a, uint32(bn))) = aE
	dr = aE
	goto bM
bL:
	aD = Fn1864(m, 272)
	a = m.M
	if aD == 0 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(aD))) = 4294967297
	dp = 8
	base.MemoryCopy(m, aD+dp, g+dp, int32(264))
	gQ = *(*int32)(unsafe.Add(a, uint32(g)))
	dq = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ + dq
	gR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gR + dq
	aE = aD
	goto l
bK:
	aa = Fn1864(m, 272)
	a = m.M
	if aa == 0 {
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4294967297
	ab = *(*int32)(unsafe.Add(a, uint32(g)+264))
	*(*int32)(unsafe.Add(a, uint32(u)+524)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+520)) = ab
	di = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if uint32(di) <= uint32(ab) {
		goto bU
	}
	dj = ab << 2
	dk = ab
	bo = u + 264 + dj
	bp = dj + g + 8
bV:
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq&7 != 0 {
		goto bW
	}
	dl = bq + -8
	gO = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = gO + 1
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	if dm == 0 {
		goto K
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq
	dn = 4
	br = dk + 1
	*(*int32)(unsafe.Add(a, uint32(u)+524)) = br
	if di != br {
		dk = br
		bo = bo + dn
		bp = bp + dn
		goto bV
	}
bU:
	bs = 264
	base.MemoryCopy(m, u, u+bs, bs)
	base.MemoryCopy(m, aa+8, u, bs)
	gP = *(*int32)(unsafe.Add(a, uint32(g)))
	do = gP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		aE = aa
		goto l
	}
	Fn245(m, bn)
	a = m.M
	aE = aa
	goto l
bX:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn34(m, 4, 272)
	a = m.M
	goto L
m:
	*(*int32)(unsafe.Add(a, uint32(bt))) = aG
	dB = aG
	goto bP
bO:
	aF = Fn1864(m, 272)
	a = m.M
	if aF == 0 {
		goto bX
	}
	*(*int64)(unsafe.Add(a, uint32(aF))) = 4294967297
	dz = 8
	base.MemoryCopy(m, aF+dz, h+dz, int32(264))
	g1 = *(*int32)(unsafe.Add(a, uint32(h)))
	dA = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g1 + dA
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g2 + dA
	aG = aF
	goto m
bN:
	ac = Fn1864(m, 272)
	a = m.M
	if ac == 0 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(ac))) = 4294967297
	ad = *(*int32)(unsafe.Add(a, uint32(h)+264))
	*(*int32)(unsafe.Add(a, uint32(v)+524)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+520)) = ad
	ds = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if uint32(ds) <= uint32(ad) {
		goto bZ
	}
	dt = ad << 2
	du = ad
	bu = v + 264 + dt
	bv = dt + h + 8
b0:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw&7 != 0 {
		goto b1
	}
	dv = bw + -8
	gZ = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = gZ + 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	if dw == 0 {
		goto L
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw
	dx = 4
	bx = du + 1
	*(*int32)(unsafe.Add(a, uint32(v)+524)) = bx
	if ds != bx {
		du = bx
		bu = bu + dx
		bv = bv + dx
		goto b0
	}
bZ:
	by = 264
	base.MemoryCopy(m, v, v+by, by)
	base.MemoryCopy(m, ac+8, v, by)
	g0 = *(*int32)(unsafe.Add(a, uint32(h)))
	dy = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	if dy != 0 {
		aG = ac
		goto m
	}
	Fn245(m, bt)
	a = m.M
	aG = ac
	goto m
bQ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+260))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+256))
	aI = dF - bB
	V = *(*int32)(unsafe.Add(a, uint32(f)+260))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+256))
	dG = V - bC
	if 64 < uint32(aI+dG) {
		goto by
	}
	if uint32(aI+V) <= 64 {
		cY = V
		goto x
	}
	if V == bC {
		gc = V
		gd = V
		goto y
	}
	dH = dG << 2
	if dH == 0 {
		goto b2
	}
	base.MemoryCopy(m, f, f+bC<<2, dH)
b2:
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+260))
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+256))
	gc = g6
	gd = g5
	goto y
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	he = *(*int32)(unsafe.Add(a, uint32(dY)))
	aL = he + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = aL
	if aL != 0 {
		ae = aL
		goto h
	}
	hf = m.G0
	aM = hf - 16
	m.G0 = aM
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(O)+268))
	bF = *(*int32)(unsafe.Add(a, uint32(O)+264))
	if dZ == bF {
		goto b3
	}
	bG = O + bF<<2 + 8
	d0 = dZ - bF
b4:
	d1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if d1&7 != 0 {
		goto M
	}
	bH = d1 + -8
	hg = *(*int32)(unsafe.Add(a, uint32(bH)))
	d2 = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = d2
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bH
	if d2 != 0 {
		goto M
	}
	Fn244(m, aM+12)
	a = m.M
M:
	d3 = d0 + -1
	if d3 != 0 {
		bG = bG + 4
		d0 = d3
		goto b4
	}
b3:
	if O == -1 {
		goto N
	}
	hh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d4 = hh + -1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = d4
	if d4 != 0 {
		goto N
	}
	Fn1867(m, O)
	a = m.M
N:
	m.G0 = aM + 16
	ae = aL
	goto h
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	if dJ != 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aJ == -1 {
		goto n
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dK = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = dK
	if dK != 0 {
		goto n
	}
	Fn1867(m, aJ)
	a = m.M
n:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(dL)))
	aK = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = aK
	if aK != 0 {
		ae = aK
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(L)+780))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+776))
	if dM == bD {
		goto b5
	}
	N = bD*12 + L + 16
	dN = dM - bD
b6:
	bE = *(*int32)(unsafe.Add(a, uint32(N+-8)))
	switch bE - base.B2i32(bE != 0) {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
i:
	dW = dN + -1
	if dW != 0 {
		N = N + 12
		dN = dW
		goto b6
	}
b5:
	if L == -1 {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dX = hd + -1
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = dX
	if dX != 0 {
		goto O
	}
	Fn1867(m, L)
	a = m.M
O:
	ae = aK
	goto h
b8:
	dT = N + -4
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	hc = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = hc + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	if dV != 0 {
		goto i
	}
	Fn245(m, dT)
	a = m.M
	goto i
b7:
	if bE == 0 {
		goto P
	}
	dO = N + -4
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ha = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = ha + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if dQ != 0 {
		goto P
	}
	Fn250(m, dO)
	a = m.M
P:
	dR = *(*int32)(unsafe.Add(a, uint32(N)))
	hb = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = hb + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	if dS != 0 {
		goto i
	}
	Fn327(m, N)
	a = m.M
	goto i
bC:
	if 2 <= uint32(T) {
		cs = l4
		fm = 0
		goto G
	}
	bK = Fn818(m, l1+8)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(bK)+772))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+768))
	if d8 == bL {
		goto bw
	}
	d9 = 0
	bM = 12
	X = bK + bL*bM + d8*bM + (bL^-1)*bM
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	switch bN - base.B2i32(bN != d9) {
	default:
	case 1:
		goto b9
	case 2:
		aW = d9
		goto f
	}
	if bN&1 != 0 {
		goto bg
	}
	ho = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aW = ho
	goto f
bD:
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(d7)+268))
	hk = *(*int32)(unsafe.Add(a, uint32(d7)+264))
	a3 = hj - hk
	goto e
b9:
	ea = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(ea)+268))
	hn = *(*int32)(unsafe.Add(a, uint32(ea)+264))
	aW = hm - hn
	goto f
bA:
	eb = 264
	ec = 268
	ed = 4
	goto bB
ai:
	if en == el {
		q = aN
		r = s
		goto a
	}
	eB = eo
	goto aj
ag:
	if l3 == 0 {
		goto ca
	}
	if 2 <= uint32(Y) {
		goto Q
	}
	bQ = l1 + 4
	if Y&1 == 0 {
		goto cb
	}
	bR = Fn819(m, bQ)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(bR)+260))
	ep = *(*int32)(unsafe.Add(a, uint32(bR)+256))
	eq = hu - ep
	if uint32(eq) <= uint32(o) {
		goto bv
	}
	er = 2
	es = bR + ep<<(uint(er)%32) + o<<(uint(er)%32)
	hv = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = hv + s
Q:
	if C != 0 {
		q = af
		r = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	b0 = b + 24
	b1 = b + 36
	hJ = m.G0
	b2 = hJ - 16
	m.G0 = b2
	if bP != 0 {
		goto cc
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = hK
	jq = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(b0))) = jq
cd:
	m.G0 = b2 + 16
	hL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = hL
	aR = hN
	t = hM
	goto g
cb:
	hI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hI + s
	goto Q
ca:
	if 1 < uint32(Y) {
		goto R
	}
	if Y&1 != 0 {
		goto ce
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hx = Fn816(m, l2, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
ce:
	bS = Fn819(m, l1+4)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(bS)+260))
	et = 2
	eu = hy << (uint(et) % 32)
	hz = *(*int32)(unsafe.Add(a, uint32(bS)+256))
	bT = hz << (uint(et) % 32)
	if eu == bT {
		goto R
	}
	ev = eu - bT
	aP = bS + bT
cf:
	hA = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = hA + s
	ew = ev + -4
	if ew != 0 {
		ev = ew
		aP = aP + 4
		goto cf
	}
R:
	if C != 0 {
		q = af
		r = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	bU = b + 24
	bV = b + 36
	hB = m.G0
	bW = hB - 16
	m.G0 = bW
	if bP != 0 {
		goto cg
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = hC
	jp = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = jp
ch:
	m.G0 = bW + 16
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 63 < uint32(eh) {
		P = bX
		aR = bZ
		t = bY
		goto g
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hD != 0 {
		P = bX
		aR = bZ
		t = bY
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hF = Fn816(m, l2, hE)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hG == 0 {
		goto S
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	if ez != 0 {
		goto S
	}
	Fn250(m, l1+4)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	P = bX
	aR = bZ
	t = bY
	goto g
cg:
	ex = bW + 4
	Fn751(m, ex, bV, l2+-2)
	a = m.M
	Fn814(m, bU, ex)
	a = m.M
	goto ch
cc:
	eA = b2 + 4
	Fn751(m, eA, b1, l2+-2)
	a = m.M
	Fn814(m, b0, eA)
	a = m.M
	goto cd
bj:
	hW = *(*int32)(unsafe.Add(a, uint32(t)+268))
	hX = *(*int32)(unsafe.Add(a, uint32(t)+264))
	aS = hW - hX
	goto k
bk:
	eF = 1092152
	goto bl
ci:
	Fn92(m, 1092520, 87, 1092564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn1600(m, 1094108, 58, 1094168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+772))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+768))
	if aV != 0 {
		goto cj
	}
	if ai == 64 {
		goto ci
	}
cj:
	if aV == ai {
		b5 = 64
		goto T
	}
	if aV != 0 {
		eK = aV
		goto ck
	}
	eH = 64
	eI = eH - ai
	*(*int32)(unsafe.Add(a, uint32(d)+768)) = eI
	if ai == 0 {
		b5 = eH
		goto T
	}
	eJ = ai * 12
	if eJ == 0 {
		goto cl
	}
	base.MemoryCopy(m, d+eI*12, d, eJ)
cl:
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+768))
	b5 = h2
T:
	*(*int32)(unsafe.Add(a, uint32(d)+772)) = 64
	eK = b5
ck:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d)+768)) = eL
	eM = d + eL*12
	h3 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = h3
	jr = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(eM))) = jr
	goto bu
br:
	*(*int64)(unsafe.Add(a, uint32(d)+768)) = 0
	b7 = 0
	goto H
bh:
	eP = 1092152
	goto bi
cm:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Fn34(m, 4, 272)
	a = m.M
	goto U
o:
	*(*int32)(unsafe.Add(a, uint32(cb))) = aY
	eZ = aY
	goto a1
a0:
	aX = Fn1864(m, 272)
	a = m.M
	if aX == 0 {
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(aX))) = 4294967297
	eX = 8
	base.MemoryCopy(m, aX+eX, i+eX, int32(264))
	ic = *(*int32)(unsafe.Add(a, uint32(i)))
	eY = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ic + eY
	id = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = id + eY
	aY = aX
	goto o
aZ:
	aj = Fn1864(m, 272)
	a = m.M
	if aj == 0 {
		goto cn
	}
	*(*int64)(unsafe.Add(a, uint32(aj))) = 4294967297
	ak = *(*int32)(unsafe.Add(a, uint32(i)+264))
	*(*int32)(unsafe.Add(a, uint32(w)+524)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+520)) = ak
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if uint32(eQ) <= uint32(ak) {
		goto co
	}
	eR = ak << 2
	eS = ak
	cc = w + 264 + eR
	cd = eR + i + 8
cp:
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce&7 != 0 {
		goto cq
	}
	eT = ce + -8
	ia = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = ia + 1
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	if eU == 0 {
		goto U
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce
	eV = 4
	cf = eS + 1
	*(*int32)(unsafe.Add(a, uint32(w)+524)) = cf
	if eQ != cf {
		eS = cf
		cc = cc + eV
		cd = cd + eV
		goto cp
	}
co:
	cg = 264
	base.MemoryCopy(m, w, w+cg, cg)
	base.MemoryCopy(m, aj+8, w, cg)
	ib = *(*int32)(unsafe.Add(a, uint32(i)))
	eW = ib + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		aY = aj
		goto o
	}
	Fn245(m, cb)
	a = m.M
	aY = aj
	goto o
a8:
	Fn92(m, 1092776, 79, 1092832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	iq = m.G0
	an = iq - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 1094244
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 59
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 1094184
	Fn1601(m, an+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn34(m, 4, 272)
	a = m.M
	goto V
p:
	*(*int32)(unsafe.Add(a, uint32(ch))) = a1
	e9 = a1
	goto a5
a4:
	a0 = Fn1864(m, 272)
	a = m.M
	if a0 == 0 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(a0))) = 4294967297
	e7 = 8
	base.MemoryCopy(m, a0+e7, j+e7, int32(264))
	il = *(*int32)(unsafe.Add(a, uint32(j)))
	e8 = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = il + e8
	im = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = im + e8
	a1 = a0
	goto p
a3:
	al = Fn1864(m, 272)
	a = m.M
	if al == 0 {
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(al))) = 4294967297
	am = *(*int32)(unsafe.Add(a, uint32(j)+264))
	*(*int32)(unsafe.Add(a, uint32(x)+524)) = am
	*(*int32)(unsafe.Add(a, uint32(x)+520)) = am
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if uint32(e0) <= uint32(am) {
		goto ct
	}
	e1 = am << 2
	e2 = am
	ci = x + 264 + e1
	cj = e1 + j + 8
cu:
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck&7 != 0 {
		goto cv
	}
	e3 = ck + -8
	ij = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = ij + 1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	if e4 == 0 {
		goto V
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck
	e5 = 4
	cl = e2 + 1
	*(*int32)(unsafe.Add(a, uint32(x)+524)) = cl
	if e0 != cl {
		e2 = cl
		ci = ci + e5
		cj = cj + e5
		goto cu
	}
ct:
	cm = 264
	base.MemoryCopy(m, x, x+cm, cm)
	base.MemoryCopy(m, al+8, x, cm)
	ik = *(*int32)(unsafe.Add(a, uint32(j)))
	e6 = ik + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e6
	if e6 != 0 {
		a1 = al
		goto p
	}
	Fn245(m, ch)
	a = m.M
	a1 = al
	goto p
a6:
	y = fa
	goto a7
be:
	cq = Fn819(m, cp)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(cq)+256))
	fk = *(*int32)(unsafe.Add(a, uint32(cq)+260))
	if iu == fk {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cq)+260)) = fk + -1
	goto bf
aW:
	fo = 1092152
	goto aX
cw:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn34(m, 4, 272)
	a = m.M
	goto W
q:
	*(*int32)(unsafe.Add(a, uint32(cw))) = a5
	fy = a5
	goto aF
aE:
	a4 = Fn1864(m, 272)
	a = m.M
	if a4 == 0 {
		goto cw
	}
	*(*int64)(unsafe.Add(a, uint32(a4))) = 4294967297
	fw = 8
	base.MemoryCopy(m, a4+fw, l+fw, int32(264))
	iI = *(*int32)(unsafe.Add(a, uint32(l)))
	fx = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iI + fx
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = iJ + fx
	a5 = a4
	goto q
aD:
	ao = Fn1864(m, 272)
	a = m.M
	if ao == 0 {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4294967297
	ap = *(*int32)(unsafe.Add(a, uint32(l)+264))
	*(*int32)(unsafe.Add(a, uint32(z)+524)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+520)) = ap
	fp = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if uint32(fp) <= uint32(ap) {
		goto cy
	}
	fq = ap << 2
	fr = ap
	cx = z + 264 + fq
	cy = fq + l + 8
cz:
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz&7 != 0 {
		goto cA
	}
	fs = cz + -8
	iG = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = iG + 1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft
	if ft == 0 {
		goto W
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz
	fu = 4
	cA = fr + 1
	*(*int32)(unsafe.Add(a, uint32(z)+524)) = cA
	if fp != cA {
		fr = cA
		cx = cx + fu
		cy = cy + fu
		goto cz
	}
cy:
	cB = 264
	base.MemoryCopy(m, z, z+cB, cB)
	base.MemoryCopy(m, ao+8, z, cB)
	iH = *(*int32)(unsafe.Add(a, uint32(l)))
	fv = iH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fv
	if fv != 0 {
		a5 = ao
		goto q
	}
	Fn245(m, cw)
	a = m.M
	a5 = ao
	goto q
aM:
	Fn92(m, 1092776, 79, 1092816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	iT = m.G0
	as = iT - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 1094244
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 59
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 1094184
	Fn1601(m, as+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Fn34(m, 4, 272)
	a = m.M
	goto X
r:
	*(*int32)(unsafe.Add(a, uint32(cC))) = a8
	fI = a8
	goto aJ
aI:
	a7 = Fn1864(m, 272)
	a = m.M
	if a7 == 0 {
		goto cB
	}
	*(*int64)(unsafe.Add(a, uint32(a7))) = 4294967297
	fG = 8
	base.MemoryCopy(m, a7+fG, n+fG, int32(264))
	iQ = *(*int32)(unsafe.Add(a, uint32(n)))
	fH = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iQ + fH
	iR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = iR + fH
	a8 = a7
	goto r
aH:
	aq = Fn1864(m, 272)
	a = m.M
	if aq == 0 {
		goto cC
	}
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4294967297
	ar = *(*int32)(unsafe.Add(a, uint32(n)+264))
	*(*int32)(unsafe.Add(a, uint32(A)+524)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+520)) = ar
	fz = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if uint32(fz) <= uint32(ar) {
		goto cD
	}
	fA = ar << 2
	fB = ar
	cD = A + 264 + fA
	cE = fA + n + 8
cE:
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF&7 != 0 {
		goto cF
	}
	fC = cF + -8
	iO = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = iO + 1
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	if fD == 0 {
		goto X
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF
	fE = 4
	cG = fB + 1
	*(*int32)(unsafe.Add(a, uint32(A)+524)) = cG
	if fz != cG {
		fB = cG
		cD = cD + fE
		cE = cE + fE
		goto cE
	}
cD:
	cH = 264
	base.MemoryCopy(m, A, A+cH, cH)
	base.MemoryCopy(m, aq+8, A, cH)
	iP = *(*int32)(unsafe.Add(a, uint32(n)))
	fF = iP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fF
	if fF != 0 {
		a8 = aq
		goto r
	}
	Fn245(m, cC)
	a = m.M
	a8 = aq
	goto r
aK:
	B = fJ
	goto aL
aO:
	fL = cK << 2
	if fL == 0 {
		goto F
	}
	fM = 2
	base.MemoryCopy(m, p+cL<<(uint(fM)%32), p+R<<(uint(fM)%32), fL)
	goto F
aN:
	if B == 0 {
		fR = R
		fS = cI
		goto aR
	}
	fN = R
	goto aP
cG:
	Fn92(m, 1092520, 87, 1092564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn1600(m, 1094108, 58, 1094168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+772))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+768))
	if bf != 0 {
		goto cH
	}
	if aw == 64 {
		goto cG
	}
cH:
	if bf == aw {
		cV = 64
		goto Y
	}
	if bf != 0 {
		f7 = bf
		goto cI
	}
	f4 = 64
	f5 = f4 - aw
	*(*int32)(unsafe.Add(a, uint32(e)+768)) = f5
	if aw == 0 {
		cV = f4
		goto Y
	}
	f6 = aw * 12
	if f6 == 0 {
		goto cJ
	}
	base.MemoryCopy(m, e+f5*12, e, f6)
cJ:
	ja = *(*int32)(unsafe.Add(a, uint32(e)+768))
	cV = ja
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+772)) = 64
	f7 = cV
cI:
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(e)+768)) = f8
	f9 = e + f8*12
	jb = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = jb
	jt = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(f9))) = jt
	goto aC
az:
	*(*int64)(unsafe.Add(a, uint32(e)+768)) = 0
	cX = 0
	goto B
ar:
	ji = m.G0
	J = ji - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 69
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 1092848
	jj = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+28)) = uint16(jj)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 1092884
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = J + 12
	Fn1631(m, J+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, cT, b, a0, d, H, cU, cV, cW, cX, cY, cZ, c0, c1, c2, ad int32
	var ae, af, j, n, g, h, v, e, c3, a1, c4, c5, c6, c7, c8, c9 int32
	var da, db, ag, ah, ai, a2, a3, a4, f, r, s, t, k, i, a5, a6 int32
	var dc, a7, V, dd, o, de, I, df, a8, dg, J, aj, a9, ba, bb, ak int32
	var bc, dh, bd, al, be, bf, am, an, di, dj, bg, dk, dl, bh, bi, bj int32
	var ao, bk, bl, dm, x, K, dn, L, do, ap, aq, ar, as, bm, dp, bn int32
	var bo, dq, at, au, av, bp, bq, dr, z, ds, dt, br, aw, bs, ax, bt int32
	var du, dv, ay, bu, bv, bw, dw, dx, dy, dz, dA, dB, dC, dD, dE, N int32
	var dF, dG, dH, dI, dJ, dK, bx, by, dL, bz, dM, dN, bA, A, bB, dO int32
	var dP, az, dQ, bC, dR, bD, dS, dT, dU, aA, aB, dV, bE, dW, dX, bF int32
	var bG, dY, dZ, bH, bI, bJ, d0, bK, bL, bM, d1, bN, w, d2, d3, B int32
	var aC, C, d4, d5, d6, bO, W, d7, bP, d8, bQ, d9, X, D, aD, bR int32
	var aE, bS, O, ea, bT, eb, bU, bV, aF, ec, bW, bX, ed, bY, bZ, ee int32
	var b0, b1, b2, b3, ef, b4, aG, b5, b6, Y, eg, p, eh, P, ei, b7 int32
	var ej, Q, aH, b8, b9, ca, aI, cb, ek, cc, aJ, cd, ce, aK, aL, el int32
	var em, cf, en, eo, cg, ch, ci, aM, cj, ck, ep, y, R, eq, S, er int32
	var aN, aO, aP, aQ, cl, es, cm, cn, et, aR, aS, aT, co, cp, eu, E int32
	var ev, ew, ex, cq, Z, ey, cr, ez, cs, eA, aa, F, aU, ct, aV, cu int32
	var T, eB, cv, eC, cw, cx, aW, eD, cy, cz, eE, cA, cB, eF, cC, eG int32
	var cD, ab, eH, cE, eI, cF, eJ, ac, G, aX, cG, aY, cH, U, eK, cI int32
	var eL, cJ, cK, aZ, eM, cL, cM, eN, cN, cO, eO, cP, l, eP int32
	var u, eQ, q, eR, cQ, eS, eT, eU, cR, cS int64
	c = 0
	u = 0
	cT = m.G0
	b = cT - 96
	m.G0 = b
	a0 = 14
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = d & 7
	switch H {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		j = a0
		n = c
		g = c
		h = c
		q = u
		goto b
	case 4:
		goto P
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	switch cU {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	case 8:
		goto X
	case 9:
		goto Y
	case 10:
		goto Z
	case 11:
		goto aa
	case 12:
		goto ab
	case 13:
		goto ac
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
	n = cV
	g = cW
	h = c
	q = u
b:
	v = 1
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch e & 7 {
	default:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		f = a0
		r = v
		s = v
		t = c
		k = c
		i = c
		goto c
	case 4:
		goto af
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch c3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8:
		goto an
	case 9:
		goto ao
	case 10:
		goto ap
	case 11:
		goto aq
	case 12:
		goto ar
	case 13:
		goto as
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a2 = c4
	a3 = c5
at:
	a4 = 0
	f = a4
	r = v
	s = a4
	t = a2
	k = a3
	i = c
c:
	switch j + -3 {
	case 0:
		goto au
	default:
	case 7:
		goto av
	case 8:
		goto aw
	case 9:
		goto ax
	case 10:
		goto ay
	case 11:
		l = s
		goto a
	case 12:
		goto az
	}
	switch f + -14 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
n:
	if j&30 != 14 {
		goto h
	}
	l = 0
a:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(eP)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(l)
d:
	m.G0 = b + 96
	return
p:
	j = ad
	n = c
	g = ae
	h = af
	q = u
	goto b
ac:
	ad = 13
	ae = d + 8
	af = d + 4
	goto p
ab:
	j = 12
	n = c
	g = c
	h = d + 4
	q = u
	goto b
aa:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = 11
	ae = c1
	af = c2
	goto p
Z:
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 10
	n = cZ
	g = c0
	h = c
	q = eQ
	goto b
Y:
	ad = 9
	ae = d + 4
	af = d + 8
	goto p
X:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = 8
	n = d + 4
	g = cX
	h = cY
	q = u
	goto b
W:
	j = 7
	n = c
	g = c
	h = d + 8
	q = u
	goto b
V:
	j = 6
	n = c
	g = c
	h = d + 4
	q = u
	goto b
U:
	j = 5
	n = c
	g = c
	h = d + 4
	q = u
	goto b
T:
	j = 4
	n = c
	g = c
	h = d + 8
	q = u
	goto b
S:
	j = 3
	n = c
	g = c
	h = d + 4
	q = u
	goto b
R:
	j = 2
	n = c
	g = c
	h = d + 4
	q = u
	goto b
Q:
	j = 16
	n = c
	g = c
	h = d + 4
	q = u
	goto b
P:
	j = 15
	n = c
	g = c
	h = c
	q = u
	goto b
O:
	j = 1
	n = c
	g = c
	h = c
	q = u
	goto b
N:
	j = 0
	n = d >> 31
	g = d >> 3
	h = c
	q = u
	goto b
q:
	f = ag
	r = v
	s = 0
	t = c
	k = ah
	i = ai
	goto c
as:
	ag = 13
	ah = e + 8
	ai = e + 4
	goto q
ar:
	f = 12
	r = v
	s = 0
	t = c
	k = c
	i = e + 4
	goto c
aq:
	da = *(*int32)(unsafe.Add(a, uint32(e)+12))
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = 11
	ah = da
	ai = db
	goto q
ap:
	eR = *(*int64)(unsafe.Add(a, uint32(e)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = 10
	r = base.B2i32(q <= eR)
	s = 0
	t = c8
	k = c9
	i = c
	goto c
ao:
	ag = 9
	ah = e + 4
	ai = e + 8
	goto q
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = 8
	r = v
	s = 0
	t = e + 4
	k = c6
	i = c7
	goto c
am:
	f = 7
	r = v
	s = 0
	t = c
	k = c
	i = e + 8
	goto c
al:
	f = 6
	r = v
	s = 0
	t = c
	k = c
	i = e + 4
	goto c
ak:
	f = 5
	r = v
	s = 0
	t = c
	k = c
	i = e + 4
	goto c
aj:
	f = 4
	r = v
	s = 0
	t = c
	k = c
	i = e + 8
	goto c
ai:
	f = 3
	r = v
	s = 0
	t = c
	k = c
	i = e + 4
	goto c
ah:
	f = 2
	r = v
	s = 0
	t = c
	k = c
	i = e + 4
	goto c
ag:
	f = 16
	r = v
	s = 0
	t = c
	k = c
	i = e + 4
	goto c
af:
	f = 15
	r = v
	s = 0
	t = c
	k = c
	i = c
	goto c
ae:
	a1 = 1
	f = a1
	r = a1
	s = 0
	t = c
	k = c
	i = c
	goto c
ad:
	a2 = e >> 31
	a3 = e >> 3
	goto at
h:
	Fn248(m, b+48, l1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d2 != 1 {
		goto aA
	}
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d3)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto d
e:
	Fn254(m, b+48, l1)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	by = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if by != -1 {
		goto aB
	}
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	goto d
aC:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(1)<<(uint(dK)%32)&1015 == 0 {
		goto e
	}
	goto n
aD:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dI
	goto d
g:
	switch H {
	default:
	case 1, 2:
		goto n
	case 3, 4:
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(1)<<(uint(dH)%32)&1015 != 0 {
		goto n
	}
	goto e
f:
	switch H {
	default:
		goto aC
	case 1, 2:
		goto n
	case 3, 4:
		goto e
	}
aF:
	N = 0
	switch f + -14 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		l = N
		goto a
	}
aI:
	dA = Fn269(m, h, i)
	a = m.M
	if dA != 0 {
		goto aJ
	}
	l = 0
	goto a
aK:
	Fn811(m, b+48, h, i)
	a = m.M
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if dw != 1 {
		goto aL
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dx
	goto d
aM:
	if g == k {
		goto aN
	}
	l = 0
	goto a
aO:
	cQ = 32
	l = r & base.B2i32(base.I64_extend_i32_u(t)<<(uint(cQ)%64)|base.I64_extend_i32_u(k) <= base.I64_extend_i32_u(n)<<(uint(cQ)%64)|base.I64_extend_i32_u(g))
	goto a
aP:
	a5 = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(i+a5)))
	dc = *(*int32)(unsafe.Add(a, uint32(h+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h+a5)))
	V = Fn1865(m, 56)
	a = m.M
	if V == 0 {
		goto aD
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a7)+392))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(V))) = a7 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 7
aQ:
	o = b + 48
	de = *(*int32)(unsafe.Add(a, uint32(o)+20))
	I = de
aR:
	if I == 0 {
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if I == df {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = I + 4
	bl = I
aT:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dm + -1
	x = bl
v:
	if x == 0 {
		goto aU
	}
	K = 0
	dn = m.G0
	L = dn - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = K
	Fn268(m, x, L+12)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(a6)+392))
	ap = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if int32(uint32(do)>>(uint(ap)%32))&1 == K {
		z = K
		goto l
	}
	aq = a6 + ap&31*12 + 8
	ar = 5
aV:
	as = aq + 4
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bm == 2 {
		goto aW
	}
	switch bm {
	default:
	case 1:
		goto aX
	}
	dp = Fn269(m, x, as)
	a = m.M
	z = dp
l:
	m.G0 = L + 16
	if z != 0 {
		goto aQ
	}
aU:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ds != 0 {
		dt = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn1868(m, dt)
		a = m.M
	}
	l = base.B2i32(x == 0)
	goto a
az:
	if f&30 != 14 {
		goto aF
	}
	l = 1
	goto a
ay:
	switch f + -13 {
	case 0:
		goto aI
	case 1:
		goto f
	case 2:
		goto g
	default:
		goto h
	}
ax:
	switch f + -12 {
	case 0:
		goto aK
	default:
		goto h
	case 2:
		goto f
	case 3:
		goto g
	}
aw:
	switch f + -11 {
	case 0:
		goto aM
	default:
		goto h
	case 3:
		goto f
	case 4:
		goto g
	}
av:
	switch f + -10 {
	case 0:
		goto aO
	default:
		goto h
	case 4:
		goto f
	case 5:
		goto g
	}
au:
	switch f + -3 {
	case 0:
		goto aP
	default:
		goto h
	case 11:
		goto f
	case 12:
		goto g
	}
aY:
	x = 0
	goto v
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if a8 != 0 {
		goto aZ
	}
	x = 0
	goto v
aS:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 0
	goto u
aZ:
	dg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	J = a8
	aj = dg
a0:
	a9 = J << 3
	ba = aj + a9
	bb = ba + -4
	ak = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ak == 0 {
		goto a1
	}
	bc = base.I32_ctz(ak)
	*(*int32)(unsafe.Add(a, uint32(bb))) = ak & base.I32_rotl(int32(-2), bc)
	dh = *(*int32)(unsafe.Add(a, uint32(ba+-8)))
	bd = dh + bc*12
	al = bd + 4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be == 2 {
		goto a2
	}
	switch be {
	default:
		bl = al
		goto aT
	case 1:
		goto a3
	}
a4:
	goto aY
w:
	if ao != 0 {
		J = ao
		aj = bk
		goto a0
	}
	goto a4
a2:
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	dk = *(*int32)(unsafe.Add(a, uint32(bg)+392))
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	if J != dl {
		goto a5
	}
	Fn404(m, o)
	a = m.M
a5:
	bh = J + 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bj = bi + a9
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg + 8
	ao = bh
	bk = bi
	goto w
a3:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = an
	di = *(*int32)(unsafe.Add(a, uint32(am)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(am)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = an + dj<<2
	I = an
	goto aR
a1:
	bf = J + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bf
	ao = bf
	bk = aj
	goto w
a6:
	z = K
	goto l
aW:
	bp = *(*int32)(unsafe.Add(a, uint32(as)))
	bq = int32(uint32(ap) >> (uint(ar) % 32))
	dr = *(*int32)(unsafe.Add(a, uint32(bp)+392))
	if int32(uint32(dr)>>(uint(bq)%32))&1 != 0 {
		aq = bp + bq&31*12 + 8
		ar = ar + 5
		goto aV
	}
	goto a6
aX:
	bn = *(*int32)(unsafe.Add(a, uint32(as)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if bo == 0 {
		z = K
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	at = dq
	au = bo<<2 + -4
a7:
	av = Fn269(m, x, at)
	a = m.M
	if av != 0 {
		z = av
		goto l
	}
	if au != 0 {
		at = at + 4
		au = au + -4
		goto a7
	}
	z = av
	goto l
aN:
	if g == 0 {
		bw = 1
		goto a8
	}
	br = g
	aw = h
	bs = 1
	ax = i
a9:
	bt = 0
	if bs&1 == bt {
		ay = bt
		goto ba
	}
	Fn811(m, b+48, aw, ax)
	a = m.M
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if du != 0 {
		goto aE
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	ay = dv
ba:
	bu = 4
	bv = br + -1
	if bv != 0 {
		br = bv
		aw = aw + bu
		bs = ay
		ax = ax + bu
		goto a9
	}
	bw = ay
a8:
	l = bw & 1
	goto a
aL:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	l = dz
	goto a
aJ:
	Fn811(m, b+48, g, k)
	a = m.M
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if dB == 1 {
		dC = *(*int32)(unsafe.Add(a, uint32(b)+52))
		dD = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dD)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dC
		goto d
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	l = dE
	goto a
aH:
	switch H {
	default:
	case 1, 2:
		l = N
		goto a
	case 3, 4:
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(1)<<(uint(dG)%32)&1015 != 0 {
		l = N
		goto a
	}
	goto e
aG:
	switch H {
	default:
	case 1, 2:
		l = N
		goto a
	case 3, 4:
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(1)<<(uint(dF)%32)&1015 != 0 {
		l = N
		goto a
	}
	goto e
aB:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	Fn616(m, b+8, b+16)
	a = m.M
	bz = 1
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dM != bz {
		bF = bz
		goto x
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = 1
	A = dN
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	bB = 0
	if bA&1 == bB {
		aA = bB
		goto y
	}
	Fn810(m, b+48, l2, b+84)
	a = m.M
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if dO == 0 {
		goto bc
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A&7 != 0 {
		goto z
	}
	az = A + -8
	dQ = *(*int32)(unsafe.Add(a, uint32(az)))
	bC = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	if bC != 0 {
		goto z
	}
	Fn244(m, b+48)
	a = m.M
z:
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dP
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bD == 2 {
		goto bd
	}
	if bD != 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dS == 0 {
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1868(m, dT)
	a = m.M
	goto d
o:
	l = bF & 1
	goto a
A:
	Fn1868(m, bN)
	a = m.M
	goto o
be:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bM == 0 {
		goto bf
	}
	m.T0[bM].(func(*base.Module, int32))(m, bK)
	a = m.M
bf:
	d1 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if d1 == 0 {
		goto o
	}
	bN = bK
	goto A
bd:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == 0 {
		goto bg
	}
	m.T0[bJ].(func(*base.Module, int32))(m, bH)
	a = m.M
bg:
	d0 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if d0 == 0 {
		goto d
	}
	Fn1868(m, bH)
	a = m.M
	goto d
x:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bG == 2 {
		goto be
	}
	if bG != 0 {
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dY == 0 {
		goto o
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bN = dZ
	goto A
bh:
	bF = aA
	goto x
y:
	if A&7 != 0 {
		goto B
	}
	aB = A + -8
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	bE = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	if bE != 0 {
		goto B
	}
	Fn244(m, b+48)
	a = m.M
B:
	Fn616(m, b, b+16)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(b)))
	if dX&1 != 0 {
		bA = aA
		A = dW
		goto bb
	}
	goto bh
bc:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	aA = dU
	goto y
aA:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	Fn248(m, b+48, l2)
	a = m.M
	B = base.I32_wrap_i64(cR)
	aC = b + 88
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d4 != 1 {
		goto bi
	}
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	if w == 0 {
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if W == -1 {
		goto r
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bP = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bP
	if bP != 0 {
		goto r
	}
	Fn1867(m, W)
	a = m.M
r:
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	bQ = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto d
	}
	d9 = m.G0
	X = d9 - 16
	m.G0 = X
	D = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(D)+392))
	if aD == 0 {
		goto C
	}
	bR = aD
bj:
	aE = base.I32_ctz(bR)
	bS = D + 8 + aE*12
	O = bS + 4
	ea = *(*int32)(unsafe.Add(a, uint32(bS)))
	switch ea {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	eb = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto i
	}
	Fn251(m, O)
	a = m.M
i:
	if aE == 31 {
		goto C
	}
	bZ = int32(-2) << (uint(aE) % 32) & aD
	if bZ != 0 {
		bR = bZ
		goto bj
	}
C:
	if D == -1 {
		goto D
	}
	ee = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b0 = ee + -1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b0
	if b0 != 0 {
		goto D
	}
	Fn1867(m, D)
	a = m.M
D:
	m.G0 = X + 16
	goto d
bi:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cS
	if w != 0 {
		goto bm
	}
	b1 = B + 4
bn:
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if w != 0 {
		goto bo
	}
	b3 = B
bp:
	ef = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	b4 = b + 20
	aG = base.I32_wrap_i64(cS)
	if C != 0 {
		goto bq
	}
	b5 = aG + 4
br:
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	Y = Fn1865(m, 56)
	a = m.M
	if Y == 0 {
		goto bs
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+392))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 7
bt:
	p = b + 48
	eh = *(*int32)(unsafe.Add(a, uint32(p)+20))
	P = eh
bu:
	if P == 0 {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if P == ei {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = P + 4
	ck = P
bw:
	ep = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ep + -1
	y = ck
F:
	if y == 0 {
		goto bx
	}
	R = 0
	eq = m.G0
	S = eq - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = R
	Fn268(m, y, S+12)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b6)+392))
	aN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if int32(uint32(er)>>(uint(aN)%32))&1 == R {
		E = R
		goto m
	}
	aO = b6 + aN&31*12 + 8
	aP = 5
by:
	aQ = aO + 4
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cl == 2 {
		goto bz
	}
	switch cl {
	default:
	case 1:
		goto bA
	}
	es = Fn269(m, y, aQ)
	a = m.M
	E = es
m:
	m.G0 = S + 16
	if E != 0 {
		goto bt
	}
bx:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ev != 0 {
		ew = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn1868(m, ew)
		a = m.M
	}
	if C == 0 {
		goto G
	}
	ex = *(*int32)(unsafe.Add(a, uint32(C)))
	cq = ex + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cq
	if cq != 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if Z == -1 {
		goto s
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cr = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cr
	if cr != 0 {
		goto s
	}
	Fn1867(m, Z)
	a = m.M
s:
	ez = *(*int32)(unsafe.Add(a, uint32(aG)))
	cs = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cs
	if cs != 0 {
		goto G
	}
	eA = m.G0
	aa = eA - 16
	m.G0 = aa
	F = *(*int32)(unsafe.Add(a, uint32(b4)))
	aU = *(*int32)(unsafe.Add(a, uint32(F)+392))
	if aU == 0 {
		goto H
	}
	ct = aU
bB:
	aV = base.I32_ctz(ct)
	cu = F + 8 + aV*12
	T = cu + 4
	eB = *(*int32)(unsafe.Add(a, uint32(cu)))
	switch eB {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	eC = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = eC + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if cw != 0 {
		goto j
	}
	Fn251(m, T)
	a = m.M
j:
	if aV == 31 {
		goto H
	}
	cB = int32(-2) << (uint(aV) % 32) & aU
	if cB != 0 {
		ct = cB
		goto bB
	}
H:
	if F == -1 {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cC = eF + -1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cC
	if cC != 0 {
		goto I
	}
	Fn1867(m, F)
	a = m.M
I:
	m.G0 = aa + 16
G:
	if w == 0 {
		goto J
	}
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	cD = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if ab == -1 {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cE = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cE
	if cE != 0 {
		goto t
	}
	Fn1867(m, ab)
	a = m.M
t:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	cF = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto J
	}
	eJ = m.G0
	ac = eJ - 16
	m.G0 = ac
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+392))
	if aX == 0 {
		goto K
	}
	cG = aX
bE:
	aY = base.I32_ctz(cG)
	cH = G + 8 + aY*12
	U = cH + 4
	eK = *(*int32)(unsafe.Add(a, uint32(cH)))
	switch eK {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	cI = *(*int32)(unsafe.Add(a, uint32(U)))
	eL = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = eL + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	if cJ != 0 {
		goto k
	}
	Fn251(m, U)
	a = m.M
k:
	if aY == 31 {
		goto K
	}
	cO = int32(-2) << (uint(aY) % 32) & aX
	if cO != 0 {
		cG = cO
		goto bE
	}
K:
	if G == -1 {
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cP
	if cP != 0 {
		goto L
	}
	Fn1867(m, G)
	a = m.M
L:
	m.G0 = ac + 16
J:
	l = base.B2i32(y == 0)
	goto a
bl:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	ed = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto i
	}
	Fn294(m, O)
	a = m.M
	goto i
bk:
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if bV&7 != 0 {
		goto i
	}
	aF = bV + -8
	ec = *(*int32)(unsafe.Add(a, uint32(aF)))
	bW = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bW
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aF
	if bW != 0 {
		goto i
	}
	Fn244(m, X+12)
	a = m.M
	goto i
bm:
	b1 = aC
	goto bn
bo:
	b3 = b + 84
	goto bp
bq:
	b5 = b4
	goto br
bs:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	y = 0
	goto F
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if b7 != 0 {
		goto bI
	}
	y = 0
	goto F
bv:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	goto E
bI:
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = b7
	aH = ej
bJ:
	b8 = Q << 3
	b9 = aH + b8
	ca = b9 + -4
	aI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if aI == 0 {
		goto bK
	}
	cb = base.I32_ctz(aI)
	*(*int32)(unsafe.Add(a, uint32(ca))) = aI & base.I32_rotl(int32(-2), cb)
	ek = *(*int32)(unsafe.Add(a, uint32(b9+-8)))
	cc = ek + cb*12
	aJ = cc + 4
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == 2 {
		goto bL
	}
	switch cd {
	default:
		ck = aJ
		goto bw
	case 1:
		goto bM
	}
bN:
	goto bH
M:
	if aM != 0 {
		Q = aM
		aH = cj
		goto bJ
	}
	goto bN
bL:
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	en = *(*int32)(unsafe.Add(a, uint32(cf)+392))
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q != eo {
		goto bO
	}
	Fn404(m, p)
	a = m.M
bO:
	cg = Q + 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ci = ch + b8
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(ci))) = cf + 8
	aM = cg
	cj = ch
	goto M
bM:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aL
	el = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = el
	em = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aL + em<<2
	P = aL
	goto bu
bK:
	ce = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ce
	aM = ce
	cj = aH
	goto M
bP:
	E = R
	goto m
bz:
	co = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cp = int32(uint32(aN) >> (uint(aP) % 32))
	eu = *(*int32)(unsafe.Add(a, uint32(co)+392))
	if int32(uint32(eu)>>(uint(cp)%32))&1 != 0 {
		aO = co + cp&31*12 + 8
		aP = aP + 5
		goto by
	}
	goto bP
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if cn == 0 {
		E = R
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aR = et
	aS = cn<<2 + -4
bQ:
	aT = Fn269(m, y, aR)
	a = m.M
	if aT != 0 {
		E = aT
		goto m
	}
	if aS != 0 {
		aR = aR + 4
		aS = aS + -4
		goto bQ
	}
	E = aT
	goto m
bD:
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	eE = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = eE + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cA != 0 {
		goto j
	}
	Fn294(m, T)
	a = m.M
	goto j
bC:
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	if cx&7 != 0 {
		goto j
	}
	aW = cx + -8
	eD = *(*int32)(unsafe.Add(a, uint32(aW)))
	cy = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cy
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aW
	if cy != 0 {
		goto j
	}
	Fn244(m, aa+12)
	a = m.M
	goto j
bG:
	cM = *(*int32)(unsafe.Add(a, uint32(U)))
	eN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = eN + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	if cN != 0 {
		goto k
	}
	Fn294(m, U)
	a = m.M
	goto k
bF:
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if cK&7 != 0 {
		goto k
	}
	aZ = cK + -8
	eM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cL = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cL
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aZ
	if cL != 0 {
		goto k
	}
	Fn244(m, ac+12)
	a = m.M
	goto k
}
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, e1, b, bW, bX, aM, O, aN, bY, aO, bZ, av, e2, e3, e4, e5 int32
	var b0, b1, aP, aw, ax, ay, az, aQ, e, f, ad, ae, aR, aS, g, k int32
	var l, d, s, h, i, b2, b3, b4, af, b5, b6, b7, aT, t, b8, aU int32
	var b9, e6, ca, cb, cc, e7, cd, ce, e8, cf, cg, aV, aW, ch, ci, ag int32
	var cj, ck, cl, aX, u, cm, aY, cn, e9, co, cp, cq, fa, cr, cs, fb int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aZ, v, cD, a0, cE, fc int32
	var cF, cG, cH, fd, cI, cJ, fe, cK, cL, aA, cM, cN, ff, fg, w, fh int32
	var a1, a2, cO, fi, cP, X, fj, cQ, ah, cR, cS, fk, fl, x, fm, a3 int32
	var a4, cT, fn, fo, cU, cV, fp, cW, ai, cX, cY, fq, cZ, a5, c0, a6 int32
	var y, c1, a7, c2, fr, c3, c4, c5, fs, c6, c7, ft, c8, c9, fu, z int32
	var fv, a8, a9, da, db, fw, fx, dc, ba, dd, bb, A, de, bc, df, fy int32
	var dg, dh, di, fz, dj, dk, fA, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var j, n, o, p, q, P, Q, c, fB, fC, bd, be, du, dv, fD, bf int32
	var bg, bh, dw, dx, fE, fF, fG, bi, dy, fH, fI, dz, dA, fJ, dB, aB int32
	var fK, dC, fL, dD, R, dE, bj, S, dF, bk, dG, dH, fM, dI, dJ, fN int32
	var dK, dL, dM, fO, dN, dO, fP, dP, fQ, dQ, fR, aC, T, dR, bl, bm int32
	var dS, dT, bn, fS, dU, dV, fT, dW, aj, dX, dY, fU, ak, dZ, aD, d0 int32
	var bo, d1, fV, d2, bp, fW, fX, bq, d3, d4, fY, aE, U, d5, br, bs int32
	var d6, d7, bt, fZ, d8, d9, f0, ea, bu, bv, eb, ec, bw, al, am, r int32
	var V, B, f1, bx, ed, ee, ef, f2, f3, C, f4, by, bz, f5, aF, bA int32
	var aG, eg, eh, f6, f7, D, f8, bB, bC, ei, f9, aH, ej, bD, ek, an int32
	var el, em, ga, gb, E, gc, bE, bF, en, gd, ge, eo, bG, Y, Z, aa int32
	var ab, ep, eq, er, es, et, gf, ao, gg, F, gh, bH, bI, eu, gi, gj int32
	var ev, bJ, ew, aI, ex, G, W, H, ap, ac, gk, bK, gl, I, gm, ey int32
	var ez, gn, bL, bM, eA, gp, gq, aJ, bN, eB, eC, eD, gr, gs, J, gt int32
	var bO, bP, eE, gu, gv, bQ, bR, eF, aq, eG, eH, gw, gx, K, gy, bS int32
	var bT, eI, gz, gA, eJ, eK, ar, as, at, au, eL, eM, eN, eO, eP, eQ int32
	var bU, L, eR, bV, eS, gB, eT, eU, eV, gC, eW, eX, gD, eY, eZ int32
	var aK, gE, gF, gG, gH, gI, e0, aL, gJ, gK, gL, gM, gN, gO int64
	N = 0
	aK = 0
	e1 = m.G0
	b = e1 - 8336
	m.G0 = b
	bW = b + 3108
	Fn784(m, bW, l2)
	a = m.M
	bX = b + 2332
	Fn784(m, bX, l3)
	a = m.M
	aM = b + 3888
	Fn784(m, aM, l4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+772)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1548)) = aK
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3884)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2324)) = aK
	aN = b + 4668
	bY = 776
	base.MemoryCopy(m, aN, bW, bY)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = O
	aO = b + 5448
	base.MemoryCopy(m, aO, bX, bY)
	bZ = l1 + -1
	av = l1 + O
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	aP = e2
	aw = e3
	ax = e4
	ay = N
	az = N
	aQ = N
	e = N
	f = N
	ad = N
	ae = N
	aR = O
	aS = O
n:
	g = aP
	k = aw
	l = ax
	d = aQ
	s = aR
	h = aw
	i = ax
a:
	if s != 2 {
		goto R
	}
	cv = i
	cw = k
	cx = l
	cy = h
S:
	if g == e5 {
		goto o
	}
	cz = aM + g*12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cB
	if cA == -1 {
		goto o
	}
	gE = *(*int64)(unsafe.Add(a, uint32(cz)+4))
	dn = cA
	do = cv
	dp = cB
	dq = cw
	dr = cx
	ds = 2
	dt = cy
	e0 = gE
T:
	j = dn
	n = dp
	o = dq
	p = dr
	q = ds
	P = dt
	Q = do
	aL = e0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aL
	c = base.I32_wrap_i64(aL)
	switch j - base.B2i32(j != 0) {
	default:
	case 1:
		goto V
	case 2:
		g = n
		k = o
		l = p
		s = q
		h = P
		i = Q
		goto a
	}
	if j&1 == 0 {
		bf = c
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+264))
	be = 2
	du = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if du == bd {
		goto W
	}
	dv = c + bd<<(uint(be)%32) + du<<(uint(be)%32) + (bd^-1)<<(uint(be)%32) + 8
X:
	fD = *(*int32)(unsafe.Add(a, uint32(dv)))
	bf = fD
p:
	if bf == 0 {
		goto Y
	}
	if 5 < uint32(av) {
		goto q
	}
	if 1 < uint32(j) {
		goto Z
	}
	if j != 1 {
		bi = c
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+264))
	bh = 2
	dw = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if dw == bg {
		goto aa
	}
	dx = c + bg<<(uint(bh)%32) + dw<<(uint(bh)%32) + (bg^-1)<<(uint(bh)%32) + 8
ab:
	fE = *(*int32)(unsafe.Add(a, uint32(dx)))
	bi = fE
r:
	if aS&base.B2i32(O<<(uint(av*6)%32) == bi) != 0 {
		goto ac
	}
	if l1 != 1 {
		goto q
	}
	if j != 2 {
		goto ad
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if dy != 1 {
		goto ae
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, b+7296, c+12, int32(260))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if c == -1 {
		goto af
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = fI + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dz
	if dz == 0 {
		Fn1868(m, c)
		a = m.M
	}
af:
	base.MemoryCopy(m, b+6224, b+7296, int32(260))
	bu = fH
s:
	base.MemoryCopy(m, b+6500, b+6224, int32(260))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if bv == eb {
		ep = ay
		eq = az
		er = d
		es = e
		et = f
		goto ag
	}
	ec = bv
	bw = b + 6496 + bv<<2
	al = ay
	am = az
	r = d
	V = e
	B = f
ah:
	f1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = ec + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bx
	if am != 0 {
		goto ai
	}
	if al == 64 {
		goto aj
	}
ai:
	if am == al {
		goto ak
	}
	if al != 64 {
		bz = al
		goto t
	}
	if am == 64 {
		by = 0
		goto al
	}
	ed = am << 2
	ee = 256 - ed
	if ee == 0 {
		goto am
	}
	ef = b + 8072
	base.MemoryCopy(m, ef, ef+ed, ee)
am:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	by = 64 - f2
al:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = by
	bz = by
t:
	*(*int32)(unsafe.Add(a, uint32(b+8072+bz<<2))) = f1
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	aF = f5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aF
	bA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if aF != 64 {
		Y = aF
		Z = r
		aa = V
		ab = B
		goto b
	}
	if bA != 0 {
		Y = aF
		Z = r
		aa = V
		ab = B
		goto b
	}
	aG = Fn1865(m, 272)
	a = m.M
	if aG == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(aG))) = 4294967297
	base.MemoryCopy(m, aG+8, b+8072, int32(264))
	if B != 0 {
		goto ao
	}
	if V == 64 {
		goto ap
	}
ao:
	if B == V {
		goto aq
	}
	if V != 64 {
		bC = V
		goto u
	}
	if B == 64 {
		bB = 0
		goto ar
	}
	eg = (64 - B) * 12
	if eg == 0 {
		goto as
	}
	eh = b + 780
	base.MemoryCopy(m, eh, eh+B*12, eg)
as:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	bB = 64 - f6
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = bB
	bC = bB
u:
	ei = b + 780 + bC*12
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ei))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+1552))
	aH = f9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = aH
	ej = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if aH != 64 {
		Y = ej
		Z = r
		aa = aH
		ab = bD
		goto b
	}
	if bD != 0 {
		Y = ej
		Z = r
		aa = aH
		ab = bD
		goto b
	}
	ek = b + 7296
	base.MemoryCopy(m, ek, b+780, int32(776))
	Fn815(m, b+6224, 1, ek)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+2324))
	if an != 0 {
		goto at
	}
	if r == 64 {
		goto au
	}
at:
	if an == r {
		goto av
	}
	if r != 64 {
		bF = r
		goto v
	}
	if an == 64 {
		bE = 0
		goto aw
	}
	el = (64 - an) * 12
	if el == 0 {
		goto ax
	}
	em = b + 1556
	base.MemoryCopy(m, em, em+an*12, el)
ax:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+2324))
	bE = 64 - ga
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = bE
	bF = bE
v:
	en = b + 1556 + bF*12
	gd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = gd
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(en))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1548)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	eo = ge + 1
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = eo
	bG = 0
	Y = bG
	Z = eo
	aa = bG
	ab = bG
b:
	if eb != bx {
		ec = bx
		bw = bw + 4
		al = Y
		am = bA
		r = Z
		V = aa
		B = ab
		goto ah
	}
	ep = Y
	eq = bA
	er = Z
	es = aa
	et = ab
ag:
	aP = n
	aw = o
	ax = p
	ay = ep
	az = eq
	aQ = er
	e = es
	f = et
	aR = q
	aS = 0
	goto n
ay:
	Fn784(m, b+6496, b+6484)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if bJ == ew {
		eL = d
		eM = e
		eN = f
		eO = ad
		eP = ae
		goto az
	}
	aI = b + 6496 + bJ*12
	ex = bJ
	G = d
	W = e
	H = f
	ap = ad
	ac = ae
aA:
	gk = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = gk
	gL = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = gL
	bK = ex + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = bK
	if ac != 0 {
		goto aB
	}
	if ap == 64 {
		goto aC
	}
aB:
	if ac == ap {
		goto aD
	}
	if ap != 64 {
		bM = ap
		goto w
	}
	if ac != 64 {
		goto aE
	}
	bL = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = bL
	bM = bL
w:
	eA = b + 4 + bM*12
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(eA)+8)) = gp
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(eA))) = gM
	gq = *(*int32)(unsafe.Add(a, uint32(b)+776))
	aJ = gq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = aJ
	bN = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if aJ != 64 {
		ar = G
		as = W
		at = H
		au = aJ
		goto k
	}
	if bN != 0 {
		ar = G
		as = W
		at = H
		au = aJ
		goto k
	}
	eB = b + 7296
	base.MemoryCopy(m, eB, b+4, int32(776))
	Fn815(m, b+7284, bZ, eB)
	a = m.M
	if H != 0 {
		goto aG
	}
	if W == 64 {
		goto aH
	}
aG:
	if H == W {
		goto aI
	}
	if W != 64 {
		bP = W
		goto x
	}
	if H == 64 {
		bO = 0
		goto aJ
	}
	eC = (64 - H) * 12
	if eC == 0 {
		goto aK
	}
	eD = b + 780
	base.MemoryCopy(m, eD, eD+H*12, eC)
aK:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	bO = 64 - gr
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = bO
	bP = bO
x:
	eE = b + 780 + bP*12
	gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = gu
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(eE))) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+772)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(b)+1552))
	bQ = gv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if bQ != 64 {
		goto aL
	}
	if bR == 0 {
		goto aM
	}
aL:
	ar = G
	as = bQ
	at = bR
	au = 0
k:
	if ew != bK {
		aI = aI + 12
		ex = bK
		G = ar
		W = as
		H = at
		ap = au
		ac = bN
		goto aA
	}
	eL = ar
	eM = as
	eN = at
	eO = au
	eP = bN
az:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if eQ == bU {
		goto aN
	}
	L = bU*12 + (b + 6496) + 4
	eR = eQ - bU
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	switch bV - base.B2i32(bV != 0) {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
c:
	eZ = eR + -1
	if eZ != 0 {
		L = L + 12
		eR = eZ
		goto aO
	}
aN:
	aP = n
	aw = o
	ax = p
	aQ = eL
	e = eM
	f = eN
	ad = eO
	ae = eP
	aR = q
	aS = 0
	goto n
y:
	fj = base.B2i32(ae == ad)
	if ae == ad {
		cV = X
		goto aR
	}
	cQ = b + 3884
	base.MemoryCopy(m, cQ, b+4, int32(776))
	Fn815(m, b+7296, bZ, cQ)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if ah != 0 {
		goto aS
	}
	if X == 64 {
		goto aT
	}
aS:
	if ah == X {
		goto aU
	}
	if X != 64 {
		a4 = X
		goto z
	}
	if ah == 64 {
		a3 = 0
		goto aV
	}
	cR = (64 - ah) * 12
	if cR == 0 {
		goto aW
	}
	cS = b + 780
	base.MemoryCopy(m, cS, cS+ah*12, cR)
aW:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	a3 = 64 - fk
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = a3
	a4 = a3
z:
	cT = b + 780 + a4*12
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = fn
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(cT))) = gH
	fo = *(*int32)(unsafe.Add(a, uint32(b)+1552))
	cU = fo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = cU
	cV = cU
aR:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if fp == cV {
		goto aX
	}
	cW = b + 3884
	base.MemoryCopy(m, cW, b+780, int32(776))
	Fn815(m, b+7296, l1, cW)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+2324))
	if ai != 0 {
		goto aY
	}
	if d == 64 {
		goto aZ
	}
aY:
	if ai == d {
		goto a0
	}
	if d != 64 {
		a9 = d
		goto A
	}
	if ai == 64 {
		a8 = 0
		goto a1
	}
	cX = (64 - ai) * 12
	if cX == 0 {
		goto a2
	}
	cY = b + 1556
	base.MemoryCopy(m, cY, cY+ai*12, cX)
a2:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+2324))
	a8 = 64 - fq
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = a8
	a9 = a8
A:
	da = b + 1556
	db = da + a9*12
	fw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = fw
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(db))) = gI
	fx = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = fx + 1
	dc = b + 3884
	base.MemoryCopy(m, dc, da, int32(776))
	Fn815(m, l0, av, dc)
	a = m.M
a3:
	if fj == 0 {
		goto B
	}
	ba = b + 4
	dd = *(*int32)(unsafe.Add(a, uint32(ba)+772))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+768))
	if dd == bb {
		goto B
	}
	A = bb*12 + ba + 4
	de = dd - bb
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(A+-4)))
	switch bc - base.B2i32(bc != 0) {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
d:
	dm = de + -1
	if dm != 0 {
		A = A + 12
		de = dm
		goto a4
	}
B:
	m.G0 = b + 8336
	return
l:
	cO = b + 780 + a2*12
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(cO))) = 2
	fi = *(*int32)(unsafe.Add(a, uint32(b)+1552))
	cP = fi + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = cP
	X = cP
	goto y
C:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = a1
	a2 = a1
	goto l
a7:
	fg = m.G0
	w = fg - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1092716
	fh = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(fh)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn1631(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	gG = *(*int64)(unsafe.Add(a, uint32(ch)+4))
	dn = ci
	do = aV
	dp = g
	dq = ag
	dr = aW
	ds = 0
	dt = ag
	e0 = gG
	goto T
ba:
	gF = *(*int64)(unsafe.Add(a, uint32(b2)+4))
	j = b3
	n = g
	o = k
	p = af
	q = b4
	P = h
	Q = af
	aL = gF
	goto U
R:
	if s == 1 {
		goto bb
	}
	aV = i
	aW = l
bc:
	if h == b0 {
		cj = k
		ck = b0
		goto bd
	}
	ch = aO + h*12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ag = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	if ci != -1 {
		goto a9
	}
	cj = ag
	ck = ag
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if cl == aX {
		goto be
	}
	u = aX*12 + aO + 4
	cm = cl - aX
bf:
	aY = *(*int32)(unsafe.Add(a, uint32(u+-4)))
	switch aY - base.B2i32(aY != 0) {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
e:
	cu = cm + -1
	if cu != 0 {
		u = u + 12
		cm = cu
		goto bf
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	cv = aV
	cw = cj
	cx = aW
	cy = ck
	goto S
bb:
	if i == b1 {
		b5 = b1
		b6 = l
		goto bi
	}
	b2 = aN + i*12
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = 1
	af = i + b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = af
	if b3 != -1 {
		goto ba
	}
	b5 = af
	b6 = af
bi:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if b7 == aT {
		goto bj
	}
	t = aT*12 + aN + 4
	b8 = b7 - aT
bk:
	aU = *(*int32)(unsafe.Add(a, uint32(t+-4)))
	switch aU - base.B2i32(aU != 0) {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
f:
	cg = b8 + -1
	if cg != 0 {
		t = t + 12
		b8 = cg
		goto bk
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 0
	aV = b5
	aW = b6
	goto bc
bm:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	if cf != 0 {
		goto f
	}
	Fn245(m, t)
	a = m.M
	goto f
bl:
	if aU == 0 {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	if ca != 0 {
		goto D
	}
	Fn250(m, t)
	a = m.M
D:
	cb = t + 4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if cd != 0 {
		goto f
	}
	Fn327(m, cb)
	a = m.M
	goto f
bh:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = fb + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct != 0 {
		goto e
	}
	Fn245(m, u)
	a = m.M
	goto e
bg:
	if aY == 0 {
		goto E
	}
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	if co != 0 {
		goto E
	}
	Fn250(m, u)
	a = m.M
E:
	cp = u + 4
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	fa = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = fa + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	if cr != 0 {
		goto e
	}
	Fn327(m, cp)
	a = m.M
	goto e
o:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if cC == aZ {
		goto bn
	}
	v = aZ*12 + aM + 4
	cD = cC - aZ
bo:
	a0 = *(*int32)(unsafe.Add(a, uint32(v+-4)))
	switch a0 - base.B2i32(a0 != 0) {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
g:
	cL = cD + -1
	if cL != 0 {
		v = v + 12
		cD = cL
		goto bo
	}
bn:
	if az == ay {
		X = e
		goto y
	}
	aA = Fn1865(m, 272)
	a = m.M
	if aA == 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(aA))) = 4294967297
	base.MemoryCopy(m, aA+8, b+8072, int32(264))
	if f != 0 {
		goto br
	}
	if e == 64 {
		goto a7
	}
br:
	if f == e {
		goto bs
	}
	if e != 64 {
		a2 = e
		goto l
	}
	if f == 64 {
		a1 = 0
		goto C
	}
	cM = (64 - f) * 12
	if cM == 0 {
		goto bt
	}
	cN = b + 780
	base.MemoryCopy(m, cN, cN+f*12, cM)
bt:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	a1 = 64 - ff
	goto C
bq:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	fe = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = fe + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	if cK != 0 {
		goto g
	}
	Fn245(m, v)
	a = m.M
	goto g
bp:
	if a0 == 0 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	fc = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = fc + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cF != 0 {
		goto F
	}
	Fn250(m, v)
	a = m.M
F:
	cG = v + 4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	fd = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	if cI != 0 {
		goto g
	}
	Fn327(m, cG)
	a = m.M
	goto g
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+1548)) = 0
	a2 = 0
	goto l
aT:
	fl = m.G0
	x = fl - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1092716
	fm = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(fm)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn1631(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+1548)) = 0
	a4 = 0
	goto z
aZ:
	fu = m.G0
	z = fu - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1092716
	fv = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+28)) = uint16(fv)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = z + 12
	Fn1631(m, z+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	cZ = b + 3884
	base.MemoryCopy(m, cZ, b+1556, int32(776))
	Fn815(m, l0, av, cZ)
	a = m.M
	a5 = b + 780
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)+772))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+768))
	if c0 == a6 {
		goto bu
	}
	y = a6*12 + a5 + 4
	c1 = c0 - a6
bv:
	a7 = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	switch a7 - base.B2i32(a7 != 0) {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
h:
	c9 = c1 + -1
	if c9 != 0 {
		y = y + 12
		c1 = c9
		goto bv
	}
bu:
	goto a3
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+2324)) = 0
	a9 = 0
	goto A
bx:
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	ft = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = ft + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c8 != 0 {
		goto h
	}
	Fn245(m, y)
	a = m.M
	goto h
bw:
	if a7 == 0 {
		goto G
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	fr = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = fr + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	if c3 != 0 {
		goto G
	}
	Fn250(m, y)
	a = m.M
G:
	c4 = y + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	fs = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = fs + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c6 != 0 {
		goto h
	}
	Fn327(m, c4)
	a = m.M
	goto h
a6:
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	fA = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = fA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	if dl != 0 {
		goto d
	}
	Fn245(m, A)
	a = m.M
	goto d
a5:
	if bc == 0 {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	fy = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = fy + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if dg != 0 {
		goto H
	}
	Fn250(m, A)
	a = m.M
H:
	dh = A + 4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	fz = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = fz + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	if dj != 0 {
		goto d
	}
	Fn327(m, dh)
	a = m.M
	goto d
V:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+268))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+264))
	bf = fB - fC
	goto p
W:
	dv = 1092152
	goto X
q:
	goto ay
m:
	eu = b + 1556 + bI*12
	gi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = gi
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(eu))) = gK
	gj = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	ev = gj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = ev
	g = n
	k = o
	l = p
	d = ev
	s = q
	h = P
	i = Q
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = bH
	bI = bH
	goto m
by:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	gg = m.G0
	F = gg - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 1092716
	gh = 1
	*(*uint16)(unsafe.Add(a, uint32(F)+28)) = uint16(gh)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = F + 12
	Fn1631(m, F+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gf = m.G0
	ao = gf - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 1094372
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 48
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 1094324
	Fn1601(m, ao+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
	ak = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ak
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(dZ) <= uint32(ak) {
		bq = j
		d3 = dy
		goto bA
	}
	aD = ak << 2
	d0 = ak
bB:
	bo = *(*int32)(unsafe.Add(a, uint32(c+aD+8)))
	if bo&7 != 0 {
		goto bC
	}
	d1 = bo + -8
	fV = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = fV + 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	if d2 == 0 {
		goto by
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b+7296+aD))) = bo
	bp = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bp
	if dZ != bp {
		aD = aD + 4
		d0 = bp
		goto bB
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	bq = fX
	d3 = fW
bA:
	base.MemoryCopy(m, b+6224, b+7300, int32(260))
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		bu = bq
		goto s
	}
	fY = m.G0
	aE = fY - 16
	m.G0 = aE
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+268))
	br = *(*int32)(unsafe.Add(a, uint32(U)+264))
	if d5 == br {
		goto bD
	}
	bs = U + br<<2 + 8
	d6 = d5 - br
bE:
	d7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if d7&7 != 0 {
		goto J
	}
	bt = d7 + -8
	fZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	d8 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = d8
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bt
	if d8 != 0 {
		goto J
	}
	Fn244(m, aE+12)
	a = m.M
J:
	d9 = d6 + -1
	if d9 != 0 {
		bs = bs + 4
		d6 = d9
		goto bE
	}
bD:
	if U == -1 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ea = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ea
	if ea != 0 {
		goto K
	}
	Fn1867(m, U)
	a = m.M
K:
	m.G0 = aE + 16
	bu = bq
	goto s
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+2324))
	if aj != 0 {
		goto bF
	}
	if d == 64 {
		goto bz
	}
bF:
	if aj == d {
		goto bG
	}
	if d != 64 {
		bI = d
		goto m
	}
	if aj == 64 {
		bH = 0
		goto I
	}
	dX = (64 - aj) * 12
	if dX == 0 {
		goto bH
	}
	dY = b + 1556
	base.MemoryCopy(m, dY, dY+aj*12, dX)
bH:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+2324))
	bH = 64 - fU
	goto I
Y:
	if 1 < uint32(j) {
		goto bI
	}
	dA = base.I32_wrap_i64(int64(uint64(aL) >> 32))
	if j == 0 {
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	dB = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if aB == -1 {
		goto i
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dC = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = dC
	if dC != 0 {
		goto i
	}
	Fn1867(m, aB)
	a = m.M
i:
	fL = *(*int32)(unsafe.Add(a, uint32(dA)))
	dD = fL + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = dD
	if dD != 0 {
		g = n
		k = o
		l = p
		s = q
		h = P
		i = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	dE = *(*int32)(unsafe.Add(a, uint32(R)+780))
	bj = *(*int32)(unsafe.Add(a, uint32(R)+776))
	if dE == bj {
		goto bJ
	}
	S = bj*12 + R + 16
	dF = dE - bj
bK:
	bk = *(*int32)(unsafe.Add(a, uint32(S+-8)))
	switch bk - base.B2i32(bk != 0) {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
j:
	dO = dF + -1
	if dO != 0 {
		S = S + 12
		dF = dO
		goto bK
	}
bJ:
	if R == -1 {
		goto L
	}
	fP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dP = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = dP
	if dP != 0 {
		goto L
	}
	Fn1867(m, R)
	a = m.M
L:
	g = n
	k = o
	l = p
	s = q
	h = P
	i = Q
	goto a
Z:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+268))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+264))
	bi = fF - fG
	goto r
aa:
	dx = 1092152
	goto ab
bI:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ != 0 {
		g = n
		k = o
		l = p
		s = q
		h = P
		i = Q
		goto a
	}
	fR = m.G0
	aC = fR - 16
	m.G0 = aC
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	dR = *(*int32)(unsafe.Add(a, uint32(T)+268))
	bl = *(*int32)(unsafe.Add(a, uint32(T)+264))
	if dR == bl {
		goto bN
	}
	bm = T + bl<<2 + 8
	dS = dR - bl
bO:
	dT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dT&7 != 0 {
		goto M
	}
	bn = dT + -8
	fS = *(*int32)(unsafe.Add(a, uint32(bn)))
	dU = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dU
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bn
	if dU != 0 {
		goto M
	}
	Fn244(m, aC+12)
	a = m.M
M:
	dV = dS + -1
	if dV != 0 {
		bm = bm + 4
		dS = dV
		goto bO
	}
bN:
	if T == -1 {
		goto N
	}
	fT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dW = fT + -1
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dW
	if dW != 0 {
		goto N
	}
	Fn1867(m, T)
	a = m.M
N:
	m.G0 = aC + 16
	g = n
	k = o
	l = p
	s = q
	h = P
	i = Q
	goto a
bM:
	dL = S + -4
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	fO = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = fO + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN != 0 {
		goto j
	}
	Fn245(m, dL)
	a = m.M
	goto j
bL:
	if bk == 0 {
		goto O
	}
	dG = S + -4
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	fM = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = fM + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	if dI != 0 {
		goto O
	}
	Fn250(m, dG)
	a = m.M
O:
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	fN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = fN + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dK != 0 {
		goto j
	}
	Fn327(m, S)
	a = m.M
	goto j
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+2324)) = 0
	bI = 0
	goto m
aj:
	f3 = m.G0
	C = f3 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1092716
	f4 = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+28)) = uint16(f4)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = C + 12
	Fn1631(m, C+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 0
	bz = 0
	goto t
ap:
	f7 = m.G0
	D = f7 - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 1092716
	f8 = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(f8)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn1631(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1548)) = 0
	bC = 0
	goto u
au:
	gb = m.G0
	E = gb - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1092716
	gc = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+28)) = uint16(gc)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = E + 12
	Fn1631(m, E+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2324)) = 0
	bF = 0
	goto v
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+772)) = 0
	bM = 0
	goto w
aE:
	ey = (64 - ac) * 12
	if ey == 0 {
		goto bP
	}
	ez = b + 4
	base.MemoryCopy(m, ez, ez+ac*12, ey)
bP:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+772))
	bL = 64 - gn
	goto aF
aC:
	gl = m.G0
	I = gl - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 1092716
	gm = 1
	*(*uint16)(unsafe.Add(a, uint32(I)+28)) = uint16(gm)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = I + 12
	Fn1631(m, I+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gs = m.G0
	J = gs - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 1092716
	gt = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+28)) = uint16(gt)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = J + 12
	Fn1631(m, J+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1548)) = 0
	bP = 0
	goto x
aM:
	eF = b + 7296
	base.MemoryCopy(m, eF, b+780, int32(776))
	Fn815(m, b+6224, l1, eF)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+2324))
	if aq != 0 {
		goto bQ
	}
	if G == 64 {
		goto bR
	}
bQ:
	if aq == G {
		goto bS
	}
	if G != 64 {
		bT = G
		goto P
	}
	if aq == 64 {
		bS = 0
		goto bT
	}
	eG = (64 - aq) * 12
	if eG == 0 {
		goto bU
	}
	eH = b + 1556
	base.MemoryCopy(m, eH, eH+aq*12, eG)
bU:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+2324))
	bS = 64 - gw
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = bS
	bT = bS
P:
	eI = b + 1556 + bT*12
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = gz
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(eI))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1548)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	eJ = gA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = eJ
	eK = 0
	ar = eJ
	as = eK
	at = bR
	au = eK
	goto k
bR:
	gx = m.G0
	K = gx - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 1092716
	gy = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+28)) = uint16(gy)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = K + 12
	Fn1631(m, K+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+2324)) = 0
	bT = 0
	goto P
aQ:
	eX = *(*int32)(unsafe.Add(a, uint32(L)))
	gD = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = gD + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	if eY != 0 {
		goto c
	}
	Fn245(m, L)
	a = m.M
	goto c
aP:
	if bV == 0 {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	gB = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = gB + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	if eT != 0 {
		goto Q
	}
	Fn250(m, L)
	a = m.M
Q:
	eU = L + 4
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	gC = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = gC + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	if eW != 0 {
		goto c
	}
	Fn327(m, eU)
	a = m.M
	goto c
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn1142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cr, s, cs, J, hN, hO, hP, hQ, aO, aP, aQ, aR, aS, aT, ct, cu int32
	var cv, cw, cx, K, aU, cy, L, aV, t, u, aW, hR, cz, hS, N, aX int32
	var aY, cA, v, aZ, hT, cB, hU, O, a0, a1, cC, P, Q, hV, a2, hW int32
	var hX, a3, a4, cD, cE, cF, cG, R, S, hY, a5, hZ, h0, a6, a7, cH int32
	var cI, cJ, cK, cL, h1, T, U, cM, cN, cO, h2, a8, w, a9, h3, cP int32
	var x, y, V, cQ, c, d, W, cR, ba, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, bb, c2, c3, h4, h5, h6, h7, h8, h9, ia, c4, c5, bc int32
	var X, bd, be, ib, bf, c6, Y, c7, c8, ic, Z, aa, l, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, id, ie, ig int32
	var ih, ii, ij, ik, dp, dq, bg, bh, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, bi, dB, dC, il, im, in, io, ip, iq, ir, dD, dE, bj, ab int32
	var bk, bl, is, bm, dF, ac, dG, dH, it, ad, ae, n, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, iu, iv, iw, ix int32
	var iy, iz, iA, dY, dZ, af, ag, d0, d1, d2, ah, bn, d3, d4, iB, ai int32
	var aj, d5, d6, d7, iC, bo, z, bp, iD, d8, A, B, ak, e, d9, bq int32
	var ea, al, f, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, br, el, em int32
	var iE, iF, iG, iH, iI, iJ, iK, en, eo, bs, am, bt, bu, iL, bv, ep int32
	var an, eq, er, iM, ao, ap, o, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, iN, iO, iP, iQ, iR, iS, iT, eI, eJ int32
	var bw, bx, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, by, eU, eV, iU int32
	var iV, iW, iX, iY, iZ, i0, eW, eX, bz, bA, aq, bB, i1, bC, eY, ar int32
	var eZ, e0, i2, as, at, p, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, i3, i4, i5, i6, i7, i8, i9, fi, fj int32
	var au, av, fk, fl, fm, ja, bD, fn, aw, bE, fo, fp, jb, ax, ay, fq int32
	var fr, fs, jc, bF, C, bG, jd, ft, D, E, az, fu, g, h, aA, fv int32
	var bH, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, bI, fG, fH, je, jf int32
	var jg, jh, ji, jj, jk, fI, fJ, bJ, aB, bK, bL, jl, bM, fK, aC, fL int32
	var fM, jm, F, G, q, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, jn, jo, jp, jq, jr, js, jt, f3, f4, bN, bO int32
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, bP, gf, gg, ju, jv, jw int32
	var jx, jy, jz, jA, gh, gi, bQ, aD, bR, bS, jB, bT, gj, aE, gk, gl int32
	var jC, H, I, r, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, gC, jD, jE, jF, jG, jH, jI, jJ, gD, gE, aF, aG, gF int32
	var gG, gH, jK, gI, jL, gJ, bU, bV, bW, bX, bY, bZ, gK, gL, gM, gN int32
	var gO, aH, aI, gP, gQ, jM, b0, gR, aJ, b1, gS, jN, jO, b2, b3, b4 int32
	var b5, b6, b7, gT, gU, gV, gW, gX, aK, b8, gY, b, gZ, aL, b9, i int32
	var g0, g1, g2, g3, g4, g5, g6, g7, ca, g8, g9, ha, jP, jQ, jR, jS int32
	var jT, jU, jV, hb, hc, cb, cc, hd, jW, cd, ce, jX, jY, he, hf, aM int32
	var cf, j, hg, hh, hi, hj, hk, hl, hm, hn, cg, ho, hp, hq, jZ, j0 int32
	var j1, j2, j3, j4, j5, hr, hs, ch, ci, ht, j6, cj, ck, j7, j8, hu int32
	var hv, aN, cl, k, hw, hx, hy, hz, hA, hB, hC, hD, cm, hE, hF, hG int32
	var j9, ka, kb, kc, kd, ke, kf, hH, hI, cn, co, hJ, kg, cp, cq, kh int32
	var ki, hK int32
	var hL, hM int64
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cr < 0 {
		goto z
	}
	s = 3
A:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cs < 0 {
		goto B
	}
	J = 3
C:
	if s != J {
		goto D
	}
	switch s {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 9:
		goto M
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	return hN - hO
e:
	if U == w {
		goto b
	}
	if hv == 0 {
		goto N
	}
	if cl != 0 {
		co = cl
		hJ = k
		goto O
	}
	if k == 0 {
		cn = aN
		goto f
	}
	hw = k & 7
	if hw != 0 {
		goto P
	}
	cm = aN
	hE = k
Q:
	if uint32(k) < 8 {
		cn = cm
		goto f
	}
	hF = cm
	hG = hE
R:
	j9 = *(*int32)(unsafe.Add(a, uint32(hF)+184))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+184))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+184))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+184))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+184))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+184))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+184))
	hH = *(*int32)(unsafe.Add(a, uint32(kf)+184))
	hI = hG + -8
	if hI != 0 {
		hF = hH
		hG = hI
		goto R
	}
	cn = hH
f:
	co = cn
	hJ = 0
O:
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(co)+182)))
	if uint32(hJ) < uint32(kg) {
		goto b
	}
	cp = co
S:
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+176))
	if cq == 0 {
		goto T
	}
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+180)))
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+182)))
	if uint32(kh) < uint32(ki) {
		goto b
	}
	cp = cq
	goto S
g:
	if aj == z {
		goto c
	}
	if hf == 0 {
		goto U
	}
	if cf != 0 {
		ci = cf
		ht = j
		goto V
	}
	if j == 0 {
		ch = aM
		goto h
	}
	hg = j & 7
	if hg != 0 {
		goto W
	}
	cg = aM
	ho = j
X:
	if uint32(j) < 8 {
		ch = cg
		goto h
	}
	hp = cg
	hq = ho
Y:
	jZ = *(*int32)(unsafe.Add(a, uint32(hp)+360))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+360))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+360))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+360))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+360))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+360))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+360))
	hr = *(*int32)(unsafe.Add(a, uint32(j5)+360))
	hs = hq + -8
	if hs != 0 {
		hp = hr
		hq = hs
		goto Y
	}
	ch = hr
h:
	ci = ch
	ht = 0
V:
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(ci)+358)))
	if uint32(ht) < uint32(j6) {
		goto c
	}
	cj = ci
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+352))
	if ck == 0 {
		goto aa
	}
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+356)))
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(ck)+358)))
	if uint32(j7) < uint32(j8) {
		goto c
	}
	cj = ck
	goto Z
i:
	if ay == C {
		goto d
	}
	if gZ == 0 {
		goto ab
	}
	if b9 != 0 {
		cc = b9
		hd = i
		goto ac
	}
	if i == 0 {
		cb = aL
		goto j
	}
	g0 = i & 7
	if g0 != 0 {
		goto ad
	}
	ca = aL
	g8 = i
ae:
	if uint32(i) < 8 {
		cb = ca
		goto j
	}
	g9 = ca
	ha = g8
af:
	jP = *(*int32)(unsafe.Add(a, uint32(g9)+320))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+320))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+320))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+320))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+320))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+320))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+320))
	hb = *(*int32)(unsafe.Add(a, uint32(jV)+320))
	hc = ha + -8
	if hc != 0 {
		g9 = hb
		ha = hc
		goto af
	}
	cb = hb
j:
	cc = cb
	hd = 0
ac:
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(cc)+314)))
	if uint32(hd) < uint32(jW) {
		goto d
	}
	cd = cc
ag:
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+176))
	if ce == 0 {
		goto ah
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+312)))
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+314)))
	if uint32(jX) < uint32(jY) {
		goto d
	}
	cd = ce
	goto ag
ai:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
M:
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(b2) < uint32(b3) {
		goto au
	}
	b4 = b3
av:
	b5 = 0
	if b4 == b5 {
		aK = b5
		goto k
	}
	b6 = jN
	b7 = jO
	gT = b4
aw:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if gU != gV {
		goto ax
	}
	gW = 1
	gX = gT + -1
	if gX != 0 {
		b6 = b6 + gW
		b7 = b7 + gW
		gT = gX
		goto aw
	}
	aK = b5
k:
	if aK != 0 {
		goto ay
	}
	b8 = b2 - b3
az:
	gY = 0
	b = base.B2i32(gY < b8) - base.B2i32(b8 < gY)
	goto a
L:
	fp = 0
	jb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax != 0 {
		goto aA
	}
	ay = fp
aB:
	fq = 0
	fr = base.B2i32(ax != fq)
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bF != 0 {
		goto aC
	}
	C = fq
aD:
	if C != 0 {
		goto aE
	}
	gZ = fr
	aL = ax
	b9 = fp
	i = fs
	goto i
K:
	d4 = 0
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ai != 0 {
		goto aF
	}
	aj = d4
aG:
	d5 = 0
	d6 = base.B2i32(ai != d5)
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bo != 0 {
		goto aH
	}
	z = d5
aI:
	if z != 0 {
		goto aJ
	}
	hf = d6
	aM = ai
	cf = d4
	j = d7
	goto g
J:
	cL = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if T != 0 {
		goto aK
	}
	U = cL
aL:
	cM = 0
	cN = base.B2i32(T != cM)
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a8 != 0 {
		goto aM
	}
	w = cM
aN:
	if w != 0 {
		goto aO
	}
	hv = cN
	aN = T
	cl = cL
	k = cO
	goto e
I:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hY = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto aP
	}
	a5 = S
aQ:
	if a5 == 0 {
		goto aR
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = h0
	a7 = hZ
	cH = a5
aS:
	cI = Fn1142(m, a6, a7)
	a = m.M
	if cI&255 != 0 {
		b = cI
		goto a
	}
	cJ = 16
	cK = cH + -1
	if cK != 0 {
		a6 = a6 + cJ
		a7 = a7 + cJ
		cH = cK
		goto aS
	}
aR:
	return base.B2i32(uint32(S) < uint32(R)) - hY
H:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hV = base.B2i32(uint32(P) < uint32(Q))
	if uint32(P) < uint32(Q) {
		goto aT
	}
	a2 = Q
aU:
	if a2 == 0 {
		goto aV
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a3 = hX
	a4 = hW
	cD = a2
aW:
	cE = Fn1142(m, a3, a4)
	a = m.M
	if cE&255 != 0 {
		b = cE
		goto a
	}
	cF = 16
	cG = cD + -1
	if cG != 0 {
		a3 = a3 + cF
		a4 = a4 + cF
		cD = cG
		goto aW
	}
aV:
	return base.B2i32(uint32(Q) < uint32(P)) - hV
G:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if L == aV {
		goto aX
	}
	return base.B2i32(aV < L) - base.B2i32(L < aV)
F:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(aO) < uint32(aP) {
		goto aY
	}
	aQ = aP
aZ:
	aR = 0
	if aQ == aR {
		K = aR
		goto l
	}
	aS = hP
	aT = hQ
	ct = aQ
a0:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cu != cv {
		goto a1
	}
	cw = 1
	cx = ct + -1
	if cx != 0 {
		aS = aS + cw
		aT = aT + cw
		ct = cx
		goto a0
	}
	K = aR
l:
	if K != 0 {
		goto a2
	}
	aU = aO - aP
a3:
	cy = 0
	return base.B2i32(cy < aU) - base.B2i32(aU < cy)
E:
	hL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	hM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	return base.B2i32(hM < hL) - base.B2i32(hL < hM)
D:
	return base.B2i32(J < s) - base.B2i32(s < J)
z:
	s = cr ^ -2147483648
	goto A
B:
	J = cs ^ -2147483648
	goto C
aY:
	aQ = aO
	goto aZ
a1:
	K = cu - cv
	goto l
a2:
	aU = K
	goto a3
aX:
	t = 0
	switch L {
	default:
	case 1:
		b = t
		goto a
	case 2:
		goto a4
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == aW {
		goto a5
	}
	return base.B2i32(uint32(aW) < uint32(u)) - base.B2i32(uint32(u) < uint32(aW))
a4:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == aZ {
		goto a6
	}
	return base.B2i32(uint32(aZ) < uint32(v)) - base.B2i32(uint32(v) < uint32(aZ))
a5:
	if u == 0 {
		b = t
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cz = -4
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = u << 2
a7:
	aX = *(*int32)(unsafe.Add(a, uint32(hS+cz+N)))
	aY = *(*int32)(unsafe.Add(a, uint32(hR+cz+N)))
	if aX != aY {
		goto a8
	}
	cA = N + -4
	if cA == 0 {
		b = t
		goto a
	}
	N = cA
	goto a7
a8:
	return base.B2i32(uint32(aY) < uint32(aX)) - base.B2i32(uint32(aX) < uint32(aY))
a6:
	if v == 0 {
		b = t
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = -4
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = v << 2
a9:
	a0 = *(*int32)(unsafe.Add(a, uint32(hU+cB+O)))
	a1 = *(*int32)(unsafe.Add(a, uint32(hT+cB+O)))
	if a0 != a1 {
		goto ba
	}
	cC = O + -4
	if cC == 0 {
		b = t
		goto a
	}
	O = cC
	goto a9
ba:
	return base.B2i32(uint32(a1) < uint32(a0)) - base.B2i32(uint32(a0) < uint32(a1))
aT:
	a2 = P
	goto aU
aP:
	a5 = R
	goto aQ
aK:
	U = h1
	goto aL
aO:
	a9 = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = base.B2i32(a8 != a9)
	x = a8
	y = T
	V = a9
	cQ = cN
	c = cO
	d = h3
	W = a9
	cR = w
	ba = U
bb:
	if cP&1 == 0 {
		goto as
	}
	if W == 0 {
		goto bc
	}
	X = W
	bd = d
	be = x
bd:
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(X)+182)))
	if uint32(ib) <= uint32(bd) {
		goto be
	}
	Z = X
	aa = bd
	l = be
bf:
	if l != 0 {
		goto bg
	}
	bg = aa + 1
	bh = Z
m:
	if ba != 0 {
		goto bh
	}
	return 1
aM:
	w = h2
	goto aN
bc:
	cS = 0
	if d == cS {
		bc = x
		goto n
	}
	cT = d & 7
	if cT == 0 {
		c1 = d
		bb = x
		goto bi
	}
	cU = cT
	cV = d
	cW = x
bj:
	cX = -1
	cY = cV + cX
	cZ = *(*int32)(unsafe.Add(a, uint32(cW)+184))
	c0 = cU + cX
	if c0 != 0 {
		cU = c0
		cV = cY
		cW = cZ
		goto bj
	}
	c1 = cY
	bb = cZ
bi:
	if uint32(d) < 8 {
		bc = bb
		goto n
	}
	c2 = c1
	c3 = bb
bk:
	h4 = *(*int32)(unsafe.Add(a, uint32(c3)+184))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+184))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+184))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+184))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+184))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+184))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+184))
	c4 = *(*int32)(unsafe.Add(a, uint32(ia)+184))
	c5 = c2 + -8
	if c5 != 0 {
		c2 = c5
		c3 = c4
		goto bk
	}
	bc = c4
n:
	X = bc
	bd = cS
	be = 0
	goto bd
be:
	bf = X
	c6 = be
bl:
	Y = *(*int32)(unsafe.Add(a, uint32(bf)+176))
	if Y == 0 {
		goto at
	}
	c7 = c6 + 1
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+180)))
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+182)))
	if uint32(ic) <= uint32(c8) {
		bf = Y
		c6 = c7
		goto bl
	}
	Z = Y
	aa = c8
	l = c7
	goto bf
bg:
	c9 = Z + aa<<2 + 188
	da = l & 7
	if da != 0 {
		goto bm
	}
	dj = l
	dk = c9
	dl = W
bn:
	dm = 0
	if uint32(l) < 8 {
		bg = dm
		bh = dl
		goto m
	}
	dn = dj
	do = dk
bo:
	id = *(*int32)(unsafe.Add(a, uint32(do)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+184))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+184))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+184))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+184))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+184))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+184))
	dp = *(*int32)(unsafe.Add(a, uint32(ik)+184))
	dq = dn + -8
	if dq != 0 {
		dn = dq
		do = dp + 184
		goto bo
	}
	bg = dm
	bh = dp
	goto m
bm:
	db = l
	dc = c9
	dd = da
bp:
	de = -1
	df = db + de
	dg = *(*int32)(unsafe.Add(a, uint32(dc)))
	dh = dg + 184
	di = dd + de
	if di != 0 {
		db = df
		dc = dh
		dd = di
		goto bp
	}
	dj = df
	dk = dh
	dl = dg
	goto bn
bh:
	if cQ&1 == 0 {
		goto aq
	}
	if V == 0 {
		goto bq
	}
	ab = V
	bk = c
	bl = y
br:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+182)))
	if uint32(is) <= uint32(bk) {
		goto bs
	}
	ad = ab
	ae = bk
	n = bl
bt:
	if n != 0 {
		goto bu
	}
	af = ad
	ag = ae + 1
o:
	d0 = 4
	d1 = Fn1142(m, Z+aa<<(uint(d0)%32), ad+ae<<(uint(d0)%32))
	a = m.M
	if d1&255 != 0 {
		b = d1
		goto a
	}
	d2 = -1
	ah = 0
	bn = 1
	d3 = cR + d2
	if d3 == ah {
		hv = bn
		aN = ah
		cl = af
		k = ag
		goto e
	}
	cP = bn
	x = ah
	y = ah
	V = af
	cQ = bn
	c = ag
	d = bg
	W = bh
	cR = d3
	ba = ba + d2
	goto bb
bq:
	dr = 0
	if c == dr {
		bj = y
		goto p
	}
	ds = c & 7
	if ds == 0 {
		dA = c
		bi = y
		goto bv
	}
	dt = ds
	du = c
	dv = y
bw:
	dw = -1
	dx = du + dw
	dy = *(*int32)(unsafe.Add(a, uint32(dv)+184))
	dz = dt + dw
	if dz != 0 {
		dt = dz
		du = dx
		dv = dy
		goto bw
	}
	dA = dx
	bi = dy
bv:
	if uint32(c) < 8 {
		bj = bi
		goto p
	}
	dB = dA
	dC = bi
bx:
	il = *(*int32)(unsafe.Add(a, uint32(dC)+184))
	im = *(*int32)(unsafe.Add(a, uint32(il)+184))
	in = *(*int32)(unsafe.Add(a, uint32(im)+184))
	io = *(*int32)(unsafe.Add(a, uint32(in)+184))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+184))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+184))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+184))
	dD = *(*int32)(unsafe.Add(a, uint32(ir)+184))
	dE = dB + -8
	if dE != 0 {
		dB = dE
		dC = dD
		goto bx
	}
	bj = dD
p:
	ab = bj
	bk = dr
	bl = 0
	goto br
bs:
	bm = ab
	dF = bl
by:
	ac = *(*int32)(unsafe.Add(a, uint32(bm)+176))
	if ac == 0 {
		goto ar
	}
	dG = dF + 1
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+180)))
	it = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+182)))
	if uint32(it) <= uint32(dH) {
		bm = ac
		dF = dG
		goto by
	}
	ad = ac
	ae = dH
	n = dG
	goto bt
bu:
	dI = ad + ae<<2 + 188
	dJ = n & 7
	if dJ != 0 {
		goto bz
	}
	dS = n
	dT = dI
	dU = V
bA:
	dV = 0
	if uint32(n) < 8 {
		af = dU
		ag = dV
		goto o
	}
	dW = dS
	dX = dT
bB:
	iu = *(*int32)(unsafe.Add(a, uint32(dX)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+184))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+184))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+184))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+184))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+184))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+184))
	dY = *(*int32)(unsafe.Add(a, uint32(iA)+184))
	dZ = dW + -8
	if dZ != 0 {
		dW = dZ
		dX = dY + 184
		goto bB
	}
	af = dY
	ag = dV
	goto o
bz:
	dK = n
	dL = dI
	dM = dJ
bC:
	dN = -1
	dO = dK + dN
	dP = *(*int32)(unsafe.Add(a, uint32(dL)))
	dQ = dP + 184
	dR = dM + dN
	if dR != 0 {
		dK = dO
		dL = dQ
		dM = dR
		goto bC
	}
	dS = dO
	dT = dQ
	dU = dP
	goto bA
aF:
	aj = iB
	goto aG
aJ:
	bp = 0
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d8 = base.B2i32(bo != bp)
	A = bo
	B = ai
	ak = bp
	e = iD
	d9 = z
	bq = aj
	ea = d6
	al = bp
	f = d7
bD:
	if d8&1 == 0 {
		goto ao
	}
	if al == 0 {
		goto bE
	}
	am = al
	bt = e
	bu = A
bF:
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(am)+358)))
	if uint32(iL) <= uint32(bt) {
		goto bG
	}
	ao = am
	ap = bt
	o = bu
bH:
	if o != 0 {
		goto bI
	}
	bw = ap + 1
	bx = ao
q:
	if bq != 0 {
		goto bJ
	}
	return 1
aH:
	z = iC
	goto aI
bE:
	eb = 0
	if e == eb {
		bs = A
		goto r
	}
	ec = e & 7
	if ec == 0 {
		ek = e
		br = A
		goto bK
	}
	ed = ec
	ee = e
	ef = A
bL:
	eg = -1
	eh = ee + eg
	ei = *(*int32)(unsafe.Add(a, uint32(ef)+360))
	ej = ed + eg
	if ej != 0 {
		ed = ej
		ee = eh
		ef = ei
		goto bL
	}
	ek = eh
	br = ei
bK:
	if uint32(e) < 8 {
		bs = br
		goto r
	}
	el = ek
	em = br
bM:
	iE = *(*int32)(unsafe.Add(a, uint32(em)+360))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+360))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+360))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+360))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+360))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+360))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+360))
	en = *(*int32)(unsafe.Add(a, uint32(iK)+360))
	eo = el + -8
	if eo != 0 {
		el = eo
		em = en
		goto bM
	}
	bs = en
r:
	am = bs
	bt = eb
	bu = 0
	goto bF
bG:
	bv = am
	ep = bu
bN:
	an = *(*int32)(unsafe.Add(a, uint32(bv)+352))
	if an == 0 {
		goto ap
	}
	eq = ep + 1
	er = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+356)))
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(an)+358)))
	if uint32(iM) <= uint32(er) {
		bv = an
		ep = eq
		goto bN
	}
	ao = an
	ap = er
	o = eq
	goto bH
bI:
	es = ao + ap<<2 + 364
	et = o & 7
	if et != 0 {
		goto bO
	}
	eC = o
	eD = es
	eE = al
bP:
	eF = 0
	if uint32(o) < 8 {
		bw = eF
		bx = eE
		goto q
	}
	eG = eC
	eH = eD
bQ:
	iN = *(*int32)(unsafe.Add(a, uint32(eH)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+360))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+360))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+360))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+360))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+360))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+360))
	eI = *(*int32)(unsafe.Add(a, uint32(iT)+360))
	eJ = eG + -8
	if eJ != 0 {
		eG = eJ
		eH = eI + 360
		goto bQ
	}
	bw = eF
	bx = eI
	goto q
bO:
	eu = o
	ev = es
	ew = et
bR:
	ex = -1
	ey = eu + ex
	ez = *(*int32)(unsafe.Add(a, uint32(ev)))
	eA = ez + 360
	eB = ew + ex
	if eB != 0 {
		eu = ey
		ev = eA
		ew = eB
		goto bR
	}
	eC = ey
	eD = eA
	eE = ez
	goto bP
bJ:
	if ea&1 == 0 {
		goto am
	}
	if ak == 0 {
		goto bS
	}
	bA = f
	aq = ak
	bB = B
bT:
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+358)))
	if uint32(i1) <= uint32(bA) {
		goto bU
	}
	as = bA
	at = aq
	p = bB
bV:
	e1 = ao + ap<<4
	if p != 0 {
		goto bW
	}
	au = at
	av = as + 1
s:
	fk = at + as<<4
	fl = Fn1142(m, e1, fk)
	a = m.M
	if fl&255 != 0 {
		bD = fl
		goto bX
	}
	fm = 176
	ja = Fn1142(m, e1+fm, fk+fm)
	a = m.M
	bD = ja
bX:
	if bD&255 != 0 {
		b = bD
		goto a
	}
	fn = -1
	aw = 0
	bE = 1
	fo = d9 + fn
	if fo == aw {
		hf = bE
		aM = aw
		cf = au
		j = av
		goto g
	}
	d8 = bE
	A = aw
	B = aw
	ak = au
	e = bw
	d9 = fo
	bq = bq + fn
	ea = bE
	al = bx
	f = av
	goto bD
bS:
	eK = 0
	if f == eK {
		bz = B
		goto t
	}
	eL = f & 7
	if eL == 0 {
		eT = f
		by = B
		goto bY
	}
	eM = f
	eN = B
	eO = eL
bZ:
	eP = -1
	eQ = eM + eP
	eR = *(*int32)(unsafe.Add(a, uint32(eN)+360))
	eS = eO + eP
	if eS != 0 {
		eM = eQ
		eN = eR
		eO = eS
		goto bZ
	}
	eT = eQ
	by = eR
bY:
	if uint32(f) < 8 {
		bz = by
		goto t
	}
	eU = eT
	eV = by
b0:
	iU = *(*int32)(unsafe.Add(a, uint32(eV)+360))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+360))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+360))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+360))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+360))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+360))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+360))
	eW = *(*int32)(unsafe.Add(a, uint32(i0)+360))
	eX = eU + -8
	if eX != 0 {
		eU = eX
		eV = eW
		goto b0
	}
	bz = eW
t:
	bA = eK
	aq = bz
	bB = 0
	goto bT
bU:
	bC = aq
	eY = bB
b1:
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+352))
	if ar == 0 {
		goto an
	}
	eZ = eY + 1
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+356)))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+358)))
	if uint32(i2) <= uint32(e0) {
		bC = ar
		eY = eZ
		goto b1
	}
	as = e0
	at = ar
	p = eZ
	goto bV
bW:
	e2 = at + as<<2 + 364
	e3 = p & 7
	if e3 != 0 {
		goto b2
	}
	fc = p
	fd = e2
	fe = ak
b3:
	ff = 0
	if uint32(p) < 8 {
		au = fe
		av = ff
		goto s
	}
	fg = fc
	fh = fd
b4:
	i3 = *(*int32)(unsafe.Add(a, uint32(fh)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+360))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+360))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+360))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+360))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+360))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+360))
	fi = *(*int32)(unsafe.Add(a, uint32(i9)+360))
	fj = fg + -8
	if fj != 0 {
		fg = fj
		fh = fi + 360
		goto b4
	}
	au = fi
	av = ff
	goto s
b2:
	e4 = p
	e5 = e2
	e6 = e3
b5:
	e7 = -1
	e8 = e4 + e7
	e9 = *(*int32)(unsafe.Add(a, uint32(e5)))
	fa = e9 + 360
	fb = e6 + e7
	if fb != 0 {
		e4 = e8
		e5 = fa
		e6 = fb
		goto b5
	}
	fc = e8
	fd = fa
	fe = e9
	goto b3
aA:
	ay = jb
	goto aB
aE:
	bG = 0
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ft = base.B2i32(bF != bG)
	D = bF
	E = ax
	az = bG
	fu = fr
	g = fs
	h = jd
	aA = bG
	fv = C
	bH = ay
b6:
	if ft&1 == 0 {
		goto ak
	}
	if aA == 0 {
		goto b7
	}
	aB = aA
	bK = h
	bL = D
b8:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+314)))
	if uint32(jl) <= uint32(bK) {
		goto b9
	}
	F = aB
	G = bK
	q = bL
ca:
	if q != 0 {
		goto cb
	}
	bN = G + 1
	bO = F
u:
	if bH != 0 {
		goto cc
	}
	return 1
aC:
	C = jc
	goto aD
b7:
	fw = 0
	if h == fw {
		bJ = D
		goto v
	}
	fx = h & 7
	if fx == 0 {
		fF = h
		bI = D
		goto cd
	}
	fy = fx
	fz = h
	fA = D
ce:
	fB = -1
	fC = fz + fB
	fD = *(*int32)(unsafe.Add(a, uint32(fA)+320))
	fE = fy + fB
	if fE != 0 {
		fy = fE
		fz = fC
		fA = fD
		goto ce
	}
	fF = fC
	bI = fD
cd:
	if uint32(h) < 8 {
		bJ = bI
		goto v
	}
	fG = fF
	fH = bI
cf:
	je = *(*int32)(unsafe.Add(a, uint32(fH)+320))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+320))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+320))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+320))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+320))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+320))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+320))
	fI = *(*int32)(unsafe.Add(a, uint32(jk)+320))
	fJ = fG + -8
	if fJ != 0 {
		fG = fJ
		fH = fI
		goto cf
	}
	bJ = fI
v:
	aB = bJ
	bK = fw
	bL = 0
	goto b8
b9:
	bM = aB
	fK = bL
cg:
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+176))
	if aC == 0 {
		goto al
	}
	fL = fK + 1
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(bM)+312)))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+314)))
	if uint32(jm) <= uint32(fM) {
		bM = aC
		fK = fL
		goto cg
	}
	F = aC
	G = fM
	q = fL
	goto ca
cb:
	fN = F + G<<2 + 324
	fO = q & 7
	if fO != 0 {
		goto ch
	}
	fX = q
	fY = fN
	fZ = aA
ci:
	f0 = 0
	if uint32(q) < 8 {
		bN = f0
		bO = fZ
		goto u
	}
	f1 = fX
	f2 = fY
cj:
	jn = *(*int32)(unsafe.Add(a, uint32(f2)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+320))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+320))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+320))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+320))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+320))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+320))
	f3 = *(*int32)(unsafe.Add(a, uint32(jt)+320))
	f4 = f1 + -8
	if f4 != 0 {
		f1 = f4
		f2 = f3 + 320
		goto cj
	}
	bN = f0
	bO = f3
	goto u
ch:
	fP = q
	fQ = fN
	fR = fO
ck:
	fS = -1
	fT = fP + fS
	fU = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fV = fU + 320
	fW = fR + fS
	if fW != 0 {
		fP = fT
		fQ = fV
		fR = fW
		goto ck
	}
	fX = fT
	fY = fV
	fZ = fU
	goto ci
cc:
	if fu&1 == 0 {
		goto ai
	}
	if az == 0 {
		goto cl
	}
	aD = az
	bR = g
	bS = E
cm:
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+314)))
	if uint32(jB) <= uint32(bR) {
		goto cn
	}
	H = aD
	I = bR
	r = bS
co:
	if r != 0 {
		goto cp
	}
	aF = H
	aG = I + 1
w:
	gF = 12
	gG = F + G*gF
	gH = 184
	jK = *(*int32)(unsafe.Add(a, uint32(gG+gH)))
	gI = H + I*gF
	jL = *(*int32)(unsafe.Add(a, uint32(gI+gH)))
	gJ = 188
	bU = *(*int32)(unsafe.Add(a, uint32(gG+gJ)))
	bV = *(*int32)(unsafe.Add(a, uint32(gI+gJ)))
	if uint32(bU) < uint32(bV) {
		goto cq
	}
	bW = bV
cr:
	bX = 0
	if bW == bX {
		aH = bX
		goto x
	}
	bY = jK
	bZ = jL
	gK = bW
cs:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if gL != gM {
		goto ct
	}
	gN = 1
	gO = gK + -1
	if gO != 0 {
		bY = bY + gN
		bZ = bZ + gN
		gK = gO
		goto cs
	}
	aH = bX
x:
	if aH != 0 {
		goto cu
	}
	aI = bU - bV
cv:
	if aI == 0 {
		goto cw
	}
	gP = 0
	b0 = base.B2i32(gP < aI) - base.B2i32(aI < gP)
cx:
	if b0&255 != 0 {
		b = b0
		goto a
	}
	gR = -1
	aJ = 0
	b1 = 1
	gS = fv + gR
	if gS == aJ {
		gZ = b1
		aL = aJ
		b9 = aF
		i = aG
		goto i
	}
	ft = b1
	D = aJ
	E = aJ
	az = aF
	fu = b1
	g = aG
	h = bN
	aA = bO
	fv = gS
	bH = bH + gR
	goto b6
cl:
	f5 = 0
	if g == f5 {
		bQ = E
		goto y
	}
	f6 = g & 7
	if f6 == 0 {
		ge = g
		bP = E
		goto cy
	}
	f7 = f6
	f8 = g
	f9 = E
cz:
	ga = -1
	gb = f8 + ga
	gc = *(*int32)(unsafe.Add(a, uint32(f9)+320))
	gd = f7 + ga
	if gd != 0 {
		f7 = gd
		f8 = gb
		f9 = gc
		goto cz
	}
	ge = gb
	bP = gc
cy:
	if uint32(g) < 8 {
		bQ = bP
		goto y
	}
	gf = ge
	gg = bP
cA:
	ju = *(*int32)(unsafe.Add(a, uint32(gg)+320))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+320))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+320))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+320))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+320))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+320))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+320))
	gh = *(*int32)(unsafe.Add(a, uint32(jA)+320))
	gi = gf + -8
	if gi != 0 {
		gf = gi
		gg = gh
		goto cA
	}
	bQ = gh
y:
	aD = bQ
	bR = f5
	bS = 0
	goto cm
cn:
	bT = aD
	gj = bS
cB:
	aE = *(*int32)(unsafe.Add(a, uint32(bT)+176))
	if aE == 0 {
		goto aj
	}
	gk = gj + 1
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+312)))
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+314)))
	if uint32(jC) <= uint32(gl) {
		bT = aE
		gj = gk
		goto cB
	}
	H = aE
	I = gl
	r = gk
	goto co
cp:
	gm = H + I<<2 + 324
	gn = r & 7
	if gn != 0 {
		goto cC
	}
	gx = r
	gy = gm
	gz = az
cD:
	gA = 0
	if uint32(r) < 8 {
		aF = gz
		aG = gA
		goto w
	}
	gB = gx
	gC = gy
cE:
	jD = *(*int32)(unsafe.Add(a, uint32(gC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+320))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+320))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+320))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+320))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+320))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+320))
	gD = *(*int32)(unsafe.Add(a, uint32(jJ)+320))
	gE = gB + -8
	if gE != 0 {
		gB = gE
		gC = gD + 320
		goto cE
	}
	aF = gD
	aG = gA
	goto w
cC:
	gp = r
	gq = gm
	gr = gn
cF:
	gs = -1
	gt = gp + gs
	gu = *(*int32)(unsafe.Add(a, uint32(gq)))
	gv = gu + 320
	gw = gr + gs
	if gw != 0 {
		gp = gt
		gq = gv
		gr = gw
		goto cF
	}
	gx = gt
	gy = gv
	gz = gu
	goto cD
cw:
	gQ = 4
	jM = Fn1142(m, F+G<<(uint(gQ)%32), H+I<<(uint(gQ)%32))
	a = m.M
	b0 = jM
	goto cx
cq:
	bW = bU
	goto cr
ct:
	aH = gL - gM
	goto x
cu:
	aI = aH
	goto cv
au:
	b4 = b2
	goto av
ax:
	aK = gU - gV
	goto k
ay:
	b8 = aK
	goto az
d:
	if ay != C {
		goto cG
	}
	he = 0
cH:
	return he
ab:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	g1 = g0
	g2 = aL
	g3 = i
cI:
	g4 = -1
	g5 = g3 + g4
	g6 = *(*int32)(unsafe.Add(a, uint32(g2)+320))
	g7 = g1 + g4
	if g7 != 0 {
		g1 = g7
		g2 = g6
		g3 = g5
		goto cI
	}
	ca = g6
	g8 = g5
	goto ae
ah:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	he = -1
	goto cH
c:
	if aj != z {
		goto cJ
	}
	hu = 0
cK:
	return hu
U:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	hh = hg
	hi = aM
	hj = j
cL:
	hk = -1
	hl = hj + hk
	hm = *(*int32)(unsafe.Add(a, uint32(hi)+360))
	hn = hh + hk
	if hn != 0 {
		hh = hn
		hi = hm
		hj = hl
		goto cL
	}
	cg = hm
	ho = hl
	goto X
aa:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	hu = -1
	goto cK
b:
	if U != w {
		goto cM
	}
	hK = 0
cN:
	return hK
N:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	hx = hw
	hy = aN
	hz = k
cO:
	hA = -1
	hB = hz + hA
	hC = *(*int32)(unsafe.Add(a, uint32(hy)+184))
	hD = hx + hA
	if hD != 0 {
		hx = hD
		hy = hC
		hz = hB
		goto cO
	}
	cm = hC
	hE = hB
	goto Q
T:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	hK = -1
	goto cN
}
func Fn1256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fl, b, fm, fn, fo, aZ, cg, fp, fq, ag, fr, fs, ft, an, ch, fu int32
	var a0, fv, R, ci, fw, cj, ck, a1, fx, fy, fz, fA, fB, fC, o, aD int32
	var a2, cl, fD, fE, a3, cm, a4, fF, fG, a5, cn, a6, fH, aE, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, co, ao, fQ, cp, a7, fR, t, fS, fT, fU int32
	var ap, cq, fV, a8, fW, S, cr, fX, cs, ct, a9, fY, fZ, f0, f1, f2 int32
	var f3, p, aF, ba, cu, f4, f5, bb, cv, bc, f6, f7, bd, cw, be, f8 int32
	var aG, f9, ga, gb, gc, gd, ge, gf, gg, cx, aq, gh, cy, bf, gi, u int32
	var gj, gk, gl, ar, cz, gm, bg, gn, T, cA, gp, cB, cC, bh, gq, gr int32
	var gs, gt, gu, gv, q, aH, bi, cD, gw, gx, bj, cE, bk, gy, gz, bl int32
	var cF, bm, gA, aI, gB, gC, gD, gE, gF, gG, gH, gI, cG, as, gJ, cH int32
	var bn, gK, v, gL, gM, gN, at, cI, gO, bo, gP, U, cJ, gQ, cK, cL int32
	var bp, gR, gS, gT, gU, gV, gW, gX, gY, ah, cM, gZ, bq, g0, V, cN int32
	var g1, cO, cP, br, g2, g3, g4, g5, g6, bs, cQ, cR, g7, cS, bt, g8 int32
	var w, g9, ha, cT, bu, hb, x, hc, hd, cU, bv, he, y, hf, hg, cV int32
	var bw, hh, z, hi, hj, cW, bx, hk, A, hl, hm, cX, hn, ho, au, cY int32
	var hp, by, hq, W, cZ, hr, c0, c1, bz, hs, ht, hu, hv, hw, c2, hx int32
	var hy, N, f, hz, g, hA, hB, hC, hD, hE, hF, bA, c3, hG, bB, hH int32
	var c4, hI, hJ, hK, hL, hM, c5, hN, hO, hP, hQ, hR, hS, hT, c6, hU int32
	var hV, hW, hX, hY, hZ, c7, h0, h1, av, h2, h3, d, h4, h5, h6, c8 int32
	var c9, bC, h7, h8, bD, h9, ia, ib, da, db, dc, dd, bE, de, ic, df int32
	var dg, id, dh, ie, ig, di, ih, ii, aw, dj, ij, bF, ik, X, dk, il int32
	var dl, dm, bG, im, in, io, ip, iq, ir, is, dn, aJ, it, c, iu, iv int32
	var ai, do, iw, bH, ix, Y, dp, iy, dq, dr, bI, iz, iA, iB, iC, iD int32
	var ax, ds, r, iE, dt, du, iF, dv, iG, B, iH, iI, iJ, iK, iL, aK int32
	var dw, dx, iM, bJ, iN, iO, iP, iQ, iR, iS, iT, Z, O, iU, h, iV int32
	var iW, iX, iY, iZ, i0, bK, dy, i1, bL, i2, dz, i3, i4, i5, i6, i7 int32
	var dA, i8, i9, ja, jb, jc, jd, je, dB, jf, jg, jh, ji, jj, jk, dC int32
	var jl, jm, jn, jo, dD, aa, jp, dE, dF, jq, jr, dG, ab, js, bM, dH int32
	var dI, dJ, aL, dK, jt, bN, bO, bP, bQ, bR, bS, ju, C, jv, jw, jx int32
	var jy, jz, aM, dL, dM, jA, bT, jB, jC, jD, jE, jF, jG, jH, ac, jI int32
	var jJ, dN, D, bU, dO, dP, dQ, dR, aN, dS, jK, jL, jM, jN, dT, dU int32
	var dV, dW, bV, dX, jO, ay, bW, jP, aO, jQ, ad, bX, dY, jR, dZ, bY int32
	var jS, jT, jU, jV, jW, aP, d0, jX, jY, ae, d1, d2, l, d3, bZ, d4 int32
	var d5, d6, d7, aQ, d8, jZ, j0, j1, j2, d9, ea, eb, ec, b0, ed, j3 int32
	var az, E, b1, ee, ef, eg, eh, aR, ei, j4, j5, j6, j7, ej, ek, el int32
	var em, b2, en, j8, aA, eo, ep, j9, b3, b4, aj, aS, ka, eq, kb, kc int32
	var n, kd, ke, kf, er, kg, kh, ki, kj, aT, es, et, kk, b5, kl, km int32
	var kn, ko, kp, kq, kr, i, aU, eu, ks, kt, F, b6, ev, ew, ex, ey int32
	var aV, ez, ku, kv, kw, kx, eA, eB, eC, eD, b7, eE, ky, aB, kz, kA int32
	var kB, eF, kC, kD, eG, af, kE, eH, kF, kG, P, kH, kI, kJ, kK, kL int32
	var eI, kM, kN, eJ, b8, kO, G, kP, kQ, eK, b9, kR, H, kS, kT, eL int32
	var ca, kU, I, kV, eM, kW, kX, ak, kY, kZ, Q, al, k0, eN, k1, k2 int32
	var e, k3, k4, k5, eO, k6, k7, k8, k9, aW, eP, eQ, la, cb, lb, eR int32
	var eS, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, eT, ln, j, lo int32
	var aX, lp, lq, lr, ls, lt, eU, lu, eV, lv, lw, am, lx, J, cc, eW int32
	var eX, eY, eZ, aY, e0, ly, lz, lA, lB, e1, e2, e3, e4, cd, e5, lC int32
	var aC, K, L, lD, k, lE, lF, lG, lH, e6, s, lI int32
	var lJ, lK, lL, lM, e7, lN, lO, lP, e8, lQ, lR, lS, e9, fa, lT, lU int64
	var fb, ce, lV, lW, fc, lX, lY, fd, lZ, l2, fe, l3, l4, ff, l5, l6 int64
	var l7, l8, l9, ma, mb, mc, md, me, mf, mg, fg, mh, mi, fh, cf, mj int64
	var mk, fi, ml, mm, fj, mn, mo, fk, mp, mq, mr, ms, mt int64
	fl = m.G0
	b = fl - 96
	m.G0 = b
	Fn1147(m, b+48, l1)
	a = m.M
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fm != 1 {
		goto aj
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = fn
b:
	lI = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lI)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
d:
	m.G0 = b + 96
	return
ak:
	Fn1231(m, l0, b+64)
	a = m.M
	goto d
al:
	Fn1230(m, l0, b+64)
	a = m.M
	goto d
am:
	Fn1229(m, l0, b+64)
	a = m.M
	goto d
an:
	Fn1228(m, l0, b+64)
	a = m.M
	goto d
ao:
	Fn1227(m, l0, b+64)
	a = m.M
	goto d
ap:
	Fn1226(m, l0, b+64)
	a = m.M
	goto d
aq:
	Fn1225(m, l0, b+64)
	a = m.M
	goto d
aj:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if fo != 1 {
		goto ar
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	switch aZ + -91 {
	case 0:
		goto as
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto at
	case 11:
		goto au
	case 19:
		goto av
	case 25:
		goto aw
	case 32:
		goto ax
	default:
	}
	switch aZ + -34 {
	case 0:
		goto ay
	default:
	case 11:
		goto az
	}
at:
	if uint32((aZ+-48)&255) < 10 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 10
	eH = b + 64
	kF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = Fn1864(m, 20)
	a = m.M
	if P != 0 {
		goto aB
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	lE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	lG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if lG == 0 {
		goto aC
	}
	e6 = k
aD:
	s = e6
	goto b
c:
	if K == -1 {
		k = L
		goto a
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lD
	mt = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	switch L & 255 {
	default:
		goto aq
	case 1:
		goto ap
	case 2:
		goto ao
	case 3:
		goto an
	case 4:
		goto am
	case 5:
		goto al
	case 6:
		goto ak
	}
aE:
	J = b + 72
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	if cc < 0 {
		goto aF
	}
	eW = 21
aG:
	switch eW {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto aH
	case 14:
		goto aI
	case 17, 19:
		goto aJ
	case 20:
		goto aK
	default:
	}
	eX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if eY == 0 {
		goto aL
	}
	eZ = eY
	aY = eX
aM:
	Fn1061(m, aY)
	a = m.M
	Fn1061(m, aY+16)
	a = m.M
	e0 = eZ + -1
	if e0 != 0 {
		eZ = e0
		aY = aY + 32
		goto aM
	}
aL:
	if cc == 0 {
		goto h
	}
	aC = eX
o:
	Fn1867(m, aC)
	a = m.M
h:
	K = -1
	L = j
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24
	eV = b + 64
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	lw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	am = Fn1864(m, 20)
	a = m.M
	if am != 0 {
		goto aO
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	eN = 1
	k1 = k0 + eN
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(k1)
	k2 = m.G0
	e = k2 - 32
	m.G0 = e
	Fn1147(m, e+4, l1)
	a = m.M
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if k3 != eN {
		goto aP
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = k4
e:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	mq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = mq
	lo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lo
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aX = -1
	if al == aX {
		goto aQ
	}
	if j != 0 {
		goto aE
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lp
	mr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = mr
	K = al
	L = Q
	goto c
P:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q = kZ
	al = -1
	goto p
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24
	eM = b + 64
	kW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ak = Fn1864(m, 20)
	a = m.M
	if ak != 0 {
		goto aS
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	kD = m.G0
	eG = 16
	af = kD - eG
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(af))) = 1101901
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(af)
	kE = Fn1273(m, 1060390, af+8)
	a = m.M
	m.G0 = af + eG
	Q = kE
	al = -1
	goto p
ax:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	di = ig + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(di)
	if di&255 == 0 {
		goto aR
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ii = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ii)
	if ih != 1 {
		goto v
	}
	aw = l1 + 12
	dj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dj == -1 {
		goto v
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bF != dj {
		goto Q
	}
	ik = m.G0
	X = ik - 16
	m.G0 = X
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	il = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dl = dk << 1
	dm = 8
	if uint32(dm) < uint32(dl) {
		goto aU
	}
	bG = dm
aV:
	Fn28(m, X+4, dk, il, bG)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if im != 1 {
		goto aW
	}
	in = *(*int32)(unsafe.Add(a, uint32(X)+8))
	io = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn27(m, in, io)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	cX = hm + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(cX)
	if cX&255 == 0 {
		goto aN
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ho)
	if hn != 1 {
		goto w
	}
	au = l1 + 12
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if cY == -1 {
		goto w
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if by != cY {
		goto R
	}
	hq = m.G0
	W = hq - 16
	m.G0 = W
	cZ = *(*int32)(unsafe.Add(a, uint32(au)))
	hr = *(*int32)(unsafe.Add(a, uint32(au)+4))
	c0 = cZ << 1
	c1 = 8
	if uint32(c1) < uint32(c0) {
		goto aX
	}
	bz = c1
aY:
	Fn28(m, W+4, cZ, hr, bz)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if hs != 1 {
		goto aZ
	}
	ht = *(*int32)(unsafe.Add(a, uint32(W)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn27(m, ht, hu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1102132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1101901
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	hj = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(hj)
	cW = b + 64
	bx = 48
	hk = m.G0
	A = hk - bx
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + bx
	l3 = *(*int64)(unsafe.Add(a, uint32(cW)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = l4
	ff = 32
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ff)%64) | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ff)%64) | base.I64_extend_i32_u(A+16)
	hl = Fn1553(m, 1049437, A+32)
	a = m.M
	m.G0 = A + bx
	k = hl
	goto a
a1:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1102132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1101901
	switch base.I32_wrap_i64(fa) {
	default:
	case 1:
		goto a2
	case 2:
		goto a3
	}
	ha = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(ha)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cT = b + 64
	bu = 48
	hb = m.G0
	x = hb - bu
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + bu
	lV = *(*int64)(unsafe.Add(a, uint32(cT)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = lW
	fc = 32
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fc)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fc)%64) | base.I64_extend_i32_u(x+16)
	hc = Fn1553(m, 1049437, x+32)
	a = m.M
	m.G0 = x + bu
	k = hc
	goto a
ay:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(gY)
	ah = l1 + 12
	if gX != 1 {
		goto x
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cM == -1 {
		goto x
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bq != cM {
		goto S
	}
	g0 = m.G0
	V = g0 - 16
	m.G0 = V
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	g1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cO = cN << 1
	cP = 8
	if uint32(cP) < uint32(cO) {
		goto a4
	}
	br = cP
a5:
	Fn28(m, V+4, cN, g1, br)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if g2 != 1 {
		goto a6
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn27(m, g3, g4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(gN)
	if gM != 1 {
		goto y
	}
	at = l1 + 12
	cI = *(*int32)(unsafe.Add(a, uint32(at)))
	if cI == -1 {
		goto y
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bo != cI {
		goto T
	}
	gP = m.G0
	U = gP - 16
	m.G0 = U
	cJ = *(*int32)(unsafe.Add(a, uint32(at)))
	gQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cK = cJ << 1
	cL = 8
	if uint32(cL) < uint32(cK) {
		goto a7
	}
	bp = cL
a8:
	Fn28(m, U+4, cJ, gQ, bp)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if gR != 1 {
		goto a9
	}
	gS = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn27(m, gS, gT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(gl)
	if gk != 1 {
		goto z
	}
	ar = l1 + 12
	cz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cz == -1 {
		goto z
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bg != cz {
		goto U
	}
	gn = m.G0
	T = gn - 16
	m.G0 = T
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	gp = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cB = cA << 1
	cC = 8
	if uint32(cC) < uint32(cB) {
		goto ba
	}
	bh = cC
bb:
	Fn28(m, T+4, cA, gp, bh)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if gq != 1 {
		goto bc
	}
	gr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn27(m, gr, gs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(fU)
	if fT != 1 {
		goto A
	}
	ap = l1 + 12
	cq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cq == -1 {
		goto A
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a8 != cq {
		goto V
	}
	fW = m.G0
	S = fW - 16
	m.G0 = S
	cr = *(*int32)(unsafe.Add(a, uint32(ap)))
	fX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cs = cr << 1
	ct = 8
	if uint32(ct) < uint32(cs) {
		goto bd
	}
	a9 = ct
be:
	Fn28(m, S+4, cr, fX, a9)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if fY != 1 {
		goto bf
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn27(m, fZ, f0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ft)
	if fs != 1 {
		goto B
	}
	an = l1 + 12
	ch = *(*int32)(unsafe.Add(a, uint32(an)))
	if ch == -1 {
		goto B
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a0 != ch {
		goto W
	}
	fv = m.G0
	R = fv - 16
	m.G0 = R
	ci = *(*int32)(unsafe.Add(a, uint32(an)))
	fw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cj = ci << 1
	ck = 8
	if uint32(ck) < uint32(cj) {
		goto bg
	}
	a1 = ck
bh:
	Fn28(m, R+4, ci, fw, a1)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if fx != 1 {
		goto bi
	}
	fy = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn27(m, fy, fz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	cg = b + 64
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ag = Fn1864(m, 20)
	a = m.M
	if ag != 0 {
		goto bj
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	s = ag
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = fq
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = fp
	fr = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = fr
	lJ = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = lJ
	goto bk
B:
	fC = m.G0
	o = fC - 32
	m.G0 = o
	aD = l1 + 12
	a2 = 1103532
	cl = 3
bl:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(fE)
	if fD != 1 {
		goto bm
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cm == -1 {
		aE = a3
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a4 != cm {
		goto bn
	}
	Fn32(m, aD)
	a = m.M
bn:
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(fF+a4))) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a4 + 1
	aE = a3
C:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if aE&255 == fI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 9
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fL = Fn1544(m, o+8, fJ, fK)
	a = m.M
	ao = fL
D:
	m.G0 = o + 32
	if ao != 0 {
		s = ao
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1102132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1101901
	fQ = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(fQ)
	cp = b + 64
	a7 = 48
	fR = m.G0
	t = fR - a7
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + a7
	lL = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = lM
	e7 = 32
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e7)%64) | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e7)%64) | base.I64_extend_i32_u(t+16)
	fS = Fn1553(m, 1049437, t+32)
	a = m.M
	m.G0 = t + a7
	k = fS
	goto a
W:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(fB+a0))) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a0 + 1
	goto B
bg:
	a1 = cj
	goto bh
bi:
	fA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = a1
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fA
	m.G0 = R + 16
	goto W
bp:
	ao = 0
	goto D
bo:
	co = cl + -1
	if co != 0 {
		a2 = a2 + 1
		cl = co
		goto bl
	}
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fP = Fn1544(m, o+8, fN, fO)
	a = m.M
	ao = fP
	goto D
br:
	lK = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = lK
	fM = Fn1550(m, o+8)
	a = m.M
	ao = fM
	goto D
bm:
	Fn1053(m, o+24, l1+24)
	a = m.M
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	switch fG + -254 {
	case 0:
		goto bq
	case 1:
	default:
		goto br
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+25)))
	cn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cn == -1 {
		aE = a5
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a6 != cn {
		goto bs
	}
	Fn32(m, aD)
	a = m.M
bs:
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(fH+a6))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6 + 1
	aE = a5
	goto C
A:
	f3 = m.G0
	p = f3 - 32
	m.G0 = p
	aF = l1 + 12
	ba = 1103535
	cu = 3
bt:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(f5)
	if f4 != 1 {
		goto bu
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cv == -1 {
		aG = bb
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bc != cv {
		goto bv
	}
	Fn32(m, aF)
	a = m.M
bv:
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(f6+bc))) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bc + 1
	aG = bb
E:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if aG&255 == f9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 9
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gc = Fn1544(m, p+8, ga, gb)
	a = m.M
	aq = gc
F:
	m.G0 = p + 32
	if aq != 0 {
		s = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1102132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1101901
	gh = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(gh)
	cy = b + 64
	bf = 48
	gi = m.G0
	u = gi - bf
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + bf
	lO = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = lP
	e8 = 32
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e8)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e8)%64) | base.I64_extend_i32_u(u+16)
	gj = Fn1553(m, 1049437, u+32)
	a = m.M
	m.G0 = u + bf
	k = gj
	goto a
V:
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(f2+a8))) = uint8(fV)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a8 + 1
	goto A
bd:
	a9 = cs
	goto be
bf:
	f1 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a9
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f1
	m.G0 = S + 16
	goto V
bx:
	aq = 0
	goto F
bw:
	cx = cu + -1
	if cx != 0 {
		ba = ba + 1
		cu = cx
		goto bt
	}
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 5
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gg = Fn1544(m, p+8, ge, gf)
	a = m.M
	aq = gg
	goto F
bz:
	lN = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = lN
	gd = Fn1550(m, p+8)
	a = m.M
	aq = gd
	goto F
bu:
	Fn1053(m, p+24, l1+24)
	a = m.M
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	switch f7 + -254 {
	case 0:
		goto by
	case 1:
	default:
		goto bz
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+25)))
	cw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cw == -1 {
		aG = bd
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if be != cw {
		goto bA
	}
	Fn32(m, aF)
	a = m.M
bA:
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(f8+be))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be + 1
	aG = bd
	goto E
z:
	gv = m.G0
	q = gv - 32
	m.G0 = q
	aH = l1 + 12
	bi = 1103538
	cD = 4
bB:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(gx)
	if gw != 1 {
		goto bC
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cE == -1 {
		aI = bj
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bk != cE {
		goto bD
	}
	Fn32(m, aH)
	a = m.M
bD:
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(gy+bk))) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bk + 1
	aI = bj
G:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if aI&255 == gB {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 9
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gE = Fn1544(m, q+8, gC, gD)
	a = m.M
	as = gE
H:
	m.G0 = q + 32
	if as != 0 {
		s = as
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1102132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1101901
	gJ = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(gJ)
	cH = b + 64
	bn = 48
	gK = m.G0
	v = gK - bn
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + bn
	lR = *(*int64)(unsafe.Add(a, uint32(cH)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = lS
	e9 = 32
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e9)%64) | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e9)%64) | base.I64_extend_i32_u(v+16)
	gL = Fn1553(m, 1049437, v+32)
	a = m.M
	m.G0 = v + bn
	k = gL
	goto a
U:
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(gu+bg))) = uint8(gm)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bg + 1
	goto z
ba:
	bh = cB
	goto bb
bc:
	gt = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bh
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = gt
	m.G0 = T + 16
	goto U
bF:
	as = 0
	goto H
bE:
	cG = cD + -1
	if cG != 0 {
		bi = bi + 1
		cD = cG
		goto bB
	}
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 5
	gG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gI = Fn1544(m, q+8, gG, gH)
	a = m.M
	as = gI
	goto H
bH:
	lQ = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = lQ
	gF = Fn1550(m, q+8)
	a = m.M
	as = gF
	goto H
bC:
	Fn1053(m, q+24, l1+24)
	a = m.M
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	switch gz + -254 {
	case 0:
		goto bG
	case 1:
	default:
		goto bH
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+25)))
	cF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cF == -1 {
		aI = bl
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bm != cF {
		goto bI
	}
	Fn32(m, aH)
	a = m.M
bI:
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(gA+bm))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bm + 1
	aI = bl
	goto G
y:
	Fn1244(m, b+32, l1, 0)
	a = m.M
	fa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if fa != -1 {
		goto a1
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = gW
	goto b
T:
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(gV+bo))) = uint8(gO)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bo + 1
	goto y
a7:
	bp = cK
	goto a8
a9:
	gU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(at))) = bp
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = gU
	m.G0 = U + 16
	goto T
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	Fn1248(m, b+32, ah, l1)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cQ == 2 {
		s = bs
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cQ != 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1102132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1101901
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	g7 = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(g7)
	cS = b + 64
	bt = 48
	g8 = m.G0
	w = g8 - bt
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + bt
	lT = *(*int64)(unsafe.Add(a, uint32(cS)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = lU
	fb = 32
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fb)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fb)%64) | base.I64_extend_i32_u(w+16)
	g9 = Fn1553(m, 1049437, w+32)
	a = m.M
	m.G0 = w + bt
	k = g9
	goto a
S:
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(g6+bq))) = uint8(gZ)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bq + 1
	goto x
a4:
	br = cO
	goto a5
a6:
	g5 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(ah))) = br
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = g5
	m.G0 = V + 16
	goto S
a3:
	hg = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(hg)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cV = b + 64
	bw = 48
	hh = m.G0
	z = hh - bw
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + bw
	lZ = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = lZ
	l2 = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = l2
	fe = 32
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fe)%64) | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fe)%64) | base.I64_extend_i32_u(z+16)
	hi = Fn1553(m, 1049437, z+32)
	a = m.M
	m.G0 = z + bw
	k = hi
	goto a
a2:
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(hd)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cU = b + 64
	bv = 48
	he = m.G0
	y = he - bv
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + bv
	lX = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = lY
	fd = 32
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fd)%64) | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fd)%64) | base.I64_extend_i32_u(y+16)
	hf = Fn1553(m, 1049437, y+32)
	a = m.M
	m.G0 = y + bv
	k = hf
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(c2)
	Fn1146(m, b+64, b+32)
	a = m.M
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if hx == c2 {
		goto P
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if hy != 1 {
		goto aT
	}
	N = b + 64
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hz = m.G0
	g = hz - 32
	m.G0 = g
	Fn1147(m, g+8, f)
	a = m.M
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if hA != 1 {
		goto bJ
	}
	hB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c5 = hB
bK:
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(hN)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c5
I:
	m.G0 = g + 32
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if h0 == 1 {
		goto P
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	av = b + 64
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	h3 = m.G0
	d = h3 - 48
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h2)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 34359738368
	Fn1146(m, d+32, d+12)
	a = m.M
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if h4 != 0 {
		goto bL
	}
bM:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if h5 != 1 {
		goto bN
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1250(m, d+32, h6)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if c9 == -1 {
		da = c8
		goto bO
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bC != h7 {
		goto bP
	}
	Fn632(m, d+20)
	a = m.M
bP:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bD = h8 + bC<<4
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(bD))) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bC + 1
	Fn1146(m, d+32, d+12)
	a = m.M
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if h9 == 0 {
		goto bM
	}
bL:
	ia = *(*int32)(unsafe.Add(a, uint32(d)+36))
	da = ia
bO:
	*(*int32)(unsafe.Add(a, uint32(av))) = -1
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dc == 0 {
		goto bQ
	}
	dd = dc
	bE = db
bR:
	Fn1061(m, bE)
	a = m.M
	de = dd + -1
	if de != 0 {
		dd = de
		bE = bE + 16
		goto bR
	}
bQ:
	ic = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ic == 0 {
		goto X
	}
	Fn1867(m, db)
	a = m.M
X:
	m.G0 = d + 48
	df = -1
	dg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dg != df {
		goto bS
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q = id
	al = df
	goto p
R:
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(hw+by))) = uint8(hp)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = by + 1
	goto w
aX:
	bz = c0
	goto aY
aZ:
	hv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = bz
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = hv
	m.G0 = W + 16
	goto R
bT:
	hT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn1239(m, g+8, c4, hT)
	a = m.M
	c6 = 1
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if hU != c6 {
		goto bU
	}
	hV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hX = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hY = Fn1047(m, hV, hW, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = hY
	c7 = c6
bV:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(c7)
	goto I
bW:
	hO = Fn1245(m, f, g+31, 1103624)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hR = Fn1047(m, hO, hP, hQ)
	a = m.M
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(hS)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = hR
	goto I
bJ:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if hC != 1 {
		goto bX
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if hD != 34 {
		goto bW
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(hF)
	bA = f + 12
	if hE != 1 {
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if c3 == -1 {
		goto Y
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bB != c3 {
		goto bY
	}
	Fn32(m, bA)
	a = m.M
bY:
	hH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(hH+bB))) = uint8(hG)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bB + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	Fn1248(m, g+16, bA, f)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if hI != 2 {
		goto bT
	}
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(hJ)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c4
	goto I
bX:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 5
	hK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hL = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hM = Fn1544(m, g+16, hK, hL)
	a = m.M
	c5 = hM
	goto bK
bU:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(hZ)
	c7 = 0
	goto bV
bN:
	ib = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ib
	l6 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(av)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(av))) = -2147483628
	goto X
bS:
	dh = b + 64 | 4
	ie = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	l7 = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l7
	Q = h1
	al = dg
	goto p
v:
	ir = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ir)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34359738368
	Fn1148(m, b+64, b+12)
	a = m.M
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if is != 0 {
		goto Z
	}
	dn = b + 80
	aJ = 255
bZ:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if it != 1 {
		goto b0
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	iv = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(iv)
	ai = c + 12
	if iu != 1 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(ai)))
	if do == -1 {
		goto J
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bH != do {
		goto aa
	}
	ix = m.G0
	Y = ix - 16
	m.G0 = Y
	dp = *(*int32)(unsafe.Add(a, uint32(ai)))
	iy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dq = dp << 1
	dr = 8
	if uint32(dr) < uint32(dq) {
		goto b1
	}
	bI = dr
b2:
	Fn28(m, Y+4, dp, iy, bI)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if iz != 1 {
		goto b3
	}
	iA = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn27(m, iA, iB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(iq+bF))) = uint8(ij)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bF + 1
	goto v
aU:
	bG = dl
	goto aV
aW:
	ip = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bG
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ip
	m.G0 = X + 16
	goto Q
ab:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	eq = 1
	kb = ka + eq
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(kb)
	kc = m.G0
	n = kc - 32
	m.G0 = n
	Fn1147(m, n+12, l1)
	a = m.M
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if kd != eq {
		goto b4
	}
	ke = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i = ke
f:
	m.G0 = n + 32
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aU = -1
	if aS == aU {
		goto b5
	}
	if i != 0 {
		goto b6
	}
	eu = b + 76
	ks = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ks
	mh = *(*int64)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mh
	K = aS
	L = aj
	goto c
K:
	aj = b3
	aS = b4
	fg = 0
	goto ab
g:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d2 == 0 {
		goto b7
	}
	l = d1
	d3 = d2
b8:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bZ < 0 {
		goto b9
	}
	d4 = 21
ca:
	switch d4 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto cb
	case 14:
		goto cc
	case 17, 19:
		goto cd
	case 20:
		goto ce
	default:
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if d6 == 0 {
		goto cf
	}
	d7 = d6
	aQ = d5
cg:
	Fn1061(m, aQ)
	a = m.M
	Fn1061(m, aQ+16)
	a = m.M
	d8 = d7 + -1
	if d8 != 0 {
		d7 = d8
		aQ = aQ + 32
		goto cg
	}
cf:
	if bZ == 0 {
		goto i
	}
	az = d5
q:
	Fn1867(m, az)
	a = m.M
i:
	E = l + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b1 < 0 {
		goto ch
	}
	ee = 21
ci:
	switch ee {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto cj
	case 14:
		goto ck
	case 17, 19:
		goto cl
	case 20:
		goto cm
	default:
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if eg == 0 {
		goto cn
	}
	eh = eg
	aR = ef
co:
	Fn1061(m, aR)
	a = m.M
	Fn1061(m, aR+16)
	a = m.M
	ei = eh + -1
	if ei != 0 {
		eh = ei
		aR = aR + 32
		goto co
	}
cn:
	if b1 == 0 {
		goto j
	}
	aA = ef
r:
	Fn1867(m, aA)
	a = m.M
j:
	eo = d3 + -1
	if eo != 0 {
		l = l + 32
		d3 = eo
		goto b8
	}
b7:
	ep = -1
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j9 == 0 {
		b3 = ae
		b4 = ep
		goto K
	}
	Fn1868(m, d1)
	a = m.M
	b3 = ae
	b4 = ep
	goto K
Z:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = jY
	goto g
ac:
	Fn1148(m, b+64, b+12)
	a = m.M
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if jX == 0 {
		aJ = d0
		goto bZ
	}
	goto Z
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS
	ju = m.G0
	C = ju - 32
	m.G0 = C
	Fn1147(m, C+12, c)
	a = m.M
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	if jv != 1 {
		goto cp
	}
	jw = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ac = jw
k:
	m.G0 = C + 32
	if ac != 0 {
		dN = ac
		goto cq
	}
	Fn1250(m, b+48, c)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if jI != -1 {
		goto cr
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dN = jJ
cq:
	D = b + 32
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if bU < 0 {
		goto cs
	}
	dO = 21
ct:
	switch dO {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto cu
	case 14:
		goto cv
	case 17, 19:
		goto cw
	case 20:
		goto cx
	default:
	}
	dP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if dQ == 0 {
		goto cy
	}
	dR = dQ
	aN = dP
cz:
	Fn1061(m, aN)
	a = m.M
	Fn1061(m, aN+16)
	a = m.M
	dS = dR + -1
	if dS != 0 {
		dR = dS
		aN = aN + 32
		goto cz
	}
cy:
	if bU == 0 {
		goto l
	}
	ay = dP
s:
	Fn1867(m, ay)
	a = m.M
l:
	ae = dN
	goto g
cA:
	if r == 0 {
		goto cB
	}
	base.MemoryCopy(m, bN, ax, r)
cB:
	bP = r
	bQ = r
	bR = bN
	bS = -2147483636
	goto L
ad:
	if bO == 0 {
		goto cC
	}
	Fn34(m, bO, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bN = Fn1865(m, r)
	a = m.M
	if bN != 0 {
		goto cA
	}
	bO = 1
	goto ad
b0:
	dE = 255
	dF = aJ & dE
	if dF == dE {
		goto cD
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = dF
	aS = jq
	fg = l8
	goto ab
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn1248(m, b+64, ai, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ds == 2 {
		ae = ax
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ds != 1 {
		goto cE
	}
	if r != 4 {
		goto cF
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if iE == 1684957547 {
		goto af
	}
	goto ae
aa:
	iD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(iD+bH))) = uint8(iw)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH + 1
	goto J
b1:
	bI = dq
	goto b2
b3:
	iC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bI
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = iC
	m.G0 = Y + 16
	goto aa
af:
	dv = 255
	if aJ&dv != dv {
		goto cG
	}
	iG = m.G0
	B = iG - 32
	m.G0 = B
	Fn1147(m, B+12, c)
	a = m.M
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if iH != 1 {
		goto cH
	}
	iI = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Z = iI
m:
	m.G0 = B + 32
	if Z != 0 {
		ae = Z
		goto g
	}
	O = b + 64
	iU = m.G0
	h = iU - 32
	m.G0 = h
	Fn1147(m, h+8, c)
	a = m.M
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if iV != 1 {
		goto cI
	}
	iW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dA = iW
cJ:
	i8 = 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(i8)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dA
M:
	m.G0 = h + 32
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if jl == 0 {
		goto cK
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = jm
	goto g
cE:
	if r != 4 {
		goto cL
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if iF == 1684957547 {
		goto af
	}
cL:
	bP = ax
	bQ = r
	bR = r
	bS = -2147483635
	goto L
cF:
	dt = 0
	if r < dt {
		bO = dt
		goto ad
	}
	if r != 0 {
		goto ae
	}
	du = 0
	bP = du
	bQ = du
	bR = 1
	bS = -2147483636
	goto L
cG:
	jo = m.G0
	dD = 16
	aa = jo - dD
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1101901
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aa)
	jp = Fn1273(m, 1060410, aa+8)
	a = m.M
	m.G0 = aa + dD
	ae = jp
	goto g
cH:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+13)))
	if iJ != 1 {
		goto cM
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(B)+14)))
	if iK != 58 {
		goto cN
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aK)
	if iL != 1 {
		Z = aK
		goto m
	}
	dw = c + 12
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == -1 {
		Z = aK
		goto m
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bJ != dx {
		goto cO
	}
	Fn32(m, dw)
	a = m.M
cO:
	iN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(iN+bJ))) = uint8(iM)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bJ + 1
	Z = aK
	goto m
cM:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 3
	iR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iT = Fn1544(m, B+20, iR, iS)
	a = m.M
	Z = iT
	goto m
cN:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 6
	iO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iQ = Fn1544(m, B+20, iO, iP)
	a = m.M
	Z = iQ
	goto m
cP:
	je = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn1239(m, h+8, dz, je)
	a = m.M
	dB = 1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if jf != dB {
		goto cQ
	}
	jg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jj = Fn1047(m, jg, jh, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = jj
	dC = dB
cR:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dC)
	goto M
cS:
	i9 = Fn1245(m, c, h+31, 1103624)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jc = Fn1047(m, i9, ja, jb)
	a = m.M
	jd = 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(jd)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = jc
	goto M
cI:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if iX != 1 {
		goto cT
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if iY != 34 {
		goto cS
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	i0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(i0)
	bK = c + 12
	if iZ != 1 {
		goto ag
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dy == -1 {
		goto ag
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bL != dy {
		goto cU
	}
	Fn32(m, bK)
	a = m.M
cU:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(i2+bL))) = uint8(i1)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bL + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn1248(m, h+16, bK, c)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if i3 != 2 {
		goto cP
	}
	i4 = 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(i4)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dz
	goto M
cT:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 5
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i7 = Fn1544(m, h+16, i5, i6)
	a = m.M
	dA = i7
	goto cJ
cQ:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	*(*uint8)(unsafe.Add(a, uint32(O)+1)) = uint8(jk)
	dC = 0
	goto cR
cK:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	d0 = jn
	goto ac
cD:
	jr = m.G0
	dG = 16
	ab = jr - dG
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1101901
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ab)
	js = Fn1273(m, 1060390, ab+8)
	a = m.M
	m.G0 = ab + dG
	bM = b + 20
	dH = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if dI == 0 {
		goto cV
	}
	dJ = dI
	aL = dH
cW:
	Fn1061(m, aL)
	a = m.M
	Fn1061(m, aL+16)
	a = m.M
	dK = dJ + -1
	if dK != 0 {
		dJ = dK
		aL = aL + 32
		goto cW
	}
cV:
	jt = *(*int32)(unsafe.Add(a, uint32(bM)))
	if jt == 0 {
		goto cX
	}
	Fn1867(m, dH)
	a = m.M
cX:
	b3 = js
	b4 = -1
	goto K
cC:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(dn))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mc
	bW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bW != jP {
		goto ah
	}
	aO = b + 20
	jQ = m.G0
	ad = jQ - 16
	m.G0 = ad
	bX = 4
	dY = *(*int32)(unsafe.Add(a, uint32(aO)))
	jR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dZ = dY << 1
	if uint32(bX) < uint32(dZ) {
		goto cY
	}
	bY = bX
cZ:
	Fn433(m, ad+bX, dY, jR, bY, 8, 32)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if jS != 1 {
		goto c0
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Fn27(m, jT, jU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+13)))
	if jx != 1 {
		goto c1
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(C)+14)))
	if jy != 58 {
		goto c2
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aM)
	if jz != 1 {
		ac = aM
		goto k
	}
	dL = c + 12
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if dM == -1 {
		ac = aM
		goto k
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bT != dM {
		goto c3
	}
	Fn32(m, dL)
	a = m.M
c3:
	jB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(jB+bT))) = uint8(jA)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bT + 1
	ac = aM
	goto k
c1:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 3
	jF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jH = Fn1544(m, C+20, jF, jG)
	a = m.M
	ac = jH
	goto k
c2:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 6
	jC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jE = Fn1544(m, C+20, jC, jD)
	a = m.M
	ac = jE
	goto k
cx:
	dU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if dV == 0 {
		goto c4
	}
	dW = dV
	bV = dU
c5:
	Fn1061(m, bV)
	a = m.M
	dX = dW + -1
	if dX != 0 {
		dW = dX
		bV = bV + 16
		goto c5
	}
c4:
	jO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if jO == 0 {
		goto l
	}
	ay = dU
	goto s
cw:
	dT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn1061(m, dT)
	a = m.M
	ay = dT
	goto s
cv:
	jM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if jM == 0 {
		goto l
	}
	jN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ay = jN
	goto s
cu:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if jK == 0 {
		goto l
	}
	jL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ay = jL
	goto s
cs:
	dO = bU ^ -2147483648
	goto ct
ah:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = jW + bW<<5
	md = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(aP))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = mg
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bW + 1
	d0 = aJ
	goto ac
cY:
	bY = dZ
	goto cZ
c0:
	jV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bY
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = jV
	m.G0 = ad + 16
	goto ah
ce:
	ea = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if eb == 0 {
		goto c6
	}
	ec = eb
	b0 = ea
c7:
	Fn1061(m, b0)
	a = m.M
	ed = ec + -1
	if ed != 0 {
		ec = ed
		b0 = b0 + 16
		goto c7
	}
c6:
	j3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j3 == 0 {
		goto i
	}
	az = ea
	goto q
cd:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn1061(m, d9)
	a = m.M
	az = d9
	goto q
cc:
	j1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j1 == 0 {
		goto i
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = j2
	goto q
cb:
	jZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if jZ == 0 {
		goto i
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = j0
	goto q
b9:
	d4 = bZ ^ -2147483648
	goto ca
cm:
	ek = *(*int32)(unsafe.Add(a, uint32(E)+8))
	el = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if el == 0 {
		goto c8
	}
	em = el
	b2 = ek
c9:
	Fn1061(m, b2)
	a = m.M
	en = em + -1
	if en != 0 {
		em = en
		b2 = b2 + 16
		goto c9
	}
c8:
	j8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if j8 == 0 {
		goto j
	}
	aA = ek
	goto r
cl:
	ej = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn1061(m, ej)
	a = m.M
	aA = ej
	goto r
ck:
	j6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if j6 == 0 {
		goto j
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aA = j7
	goto r
cj:
	j4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if j4 == 0 {
		goto j
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aA = j5
	goto r
ch:
	ee = b1 ^ -2147483648
	goto ci
b4:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	if kf != 1 {
		goto da
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	if er == 125 {
		goto db
	}
	if er == 44 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 22
	kg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ki = Fn1544(m, n+20, kg, kh)
	a = m.M
	i = ki
	goto f
da:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 3
	kp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	kr = Fn1544(m, n+20, kp, kq)
	a = m.M
	i = kr
	goto f
dc:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 21
	km = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ko = Fn1544(m, n+20, km, kn)
	a = m.M
	i = ko
	goto f
db:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aT)
	if kj != 1 {
		i = aT
		goto f
	}
	es = l1 + 12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if et == -1 {
		i = aT
		goto f
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b5 != et {
		goto dd
	}
	Fn32(m, es)
	a = m.M
dd:
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(kl+b5))) = uint8(kk)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5 + 1
	i = aT
	goto f
t:
	Fn1868(m, i)
	a = m.M
	K = aU
	L = aj
	goto c
de:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if kB != 3 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	m.T0[kC].(func(*base.Module, int32))(m, eF)
	a = m.M
	goto t
df:
	kz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kz == 0 {
		goto t
	}
	kA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1868(m, kA)
	a = m.M
	Fn1868(m, i)
	a = m.M
	K = aU
	L = aj
	goto c
b6:
	F = b + 72
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b6 < 0 {
		goto dg
	}
	ev = 21
dh:
	switch ev {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
	case 12:
		goto di
	case 14:
		goto dj
	case 17, 19:
		goto dk
	case 20:
		goto dl
	default:
	}
	ew = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ex == 0 {
		goto dm
	}
	ey = ex
	aV = ew
dn:
	Fn1061(m, aV)
	a = m.M
	Fn1061(m, aV+16)
	a = m.M
	ez = ey + -1
	if ez != 0 {
		ey = ez
		aV = aV + 32
		goto dn
	}
dm:
	if b6 == 0 {
		goto n
	}
	aB = ew
u:
	Fn1867(m, aB)
	a = m.M
n:
	K = -1
	L = i
	goto c
b5:
	if i == 0 {
		K = aU
		L = aj
		goto c
	}
	kt = *(*int32)(unsafe.Add(a, uint32(i)))
	switch kt {
	case 0:
		goto df
	case 1:
		goto de
	default:
		goto t
	}
dl:
	eB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if eC == 0 {
		goto do
	}
	eD = eC
	b7 = eB
dp:
	Fn1061(m, b7)
	a = m.M
	eE = eD + -1
	if eE != 0 {
		eD = eE
		b7 = b7 + 16
		goto dp
	}
do:
	ky = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ky == 0 {
		goto n
	}
	aB = eB
	goto u
dk:
	eA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn1061(m, eA)
	a = m.M
	aB = eA
	goto u
dj:
	kw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if kw == 0 {
		goto n
	}
	kx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aB = kx
	goto u
di:
	ku = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ku == 0 {
		goto n
	}
	kv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aB = kv
	goto u
dg:
	ev = b6 ^ -2147483648
	goto dh
aA:
	Fn1244(m, b+32, l1, 1)
	a = m.M
	fh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if fh != -1 {
		goto dq
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = kM
	goto b
dr:
	kI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	kK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if kK == 0 {
		goto ds
	}
	eI = P
dt:
	s = eI
	goto b
aB:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = kG
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = kF
	kH = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = kH
	mi = *(*int64)(unsafe.Add(a, uint32(eH)))
	*(*int64)(unsafe.Add(a, uint32(P))) = mi
	goto dr
ds:
	kL = Fn1544(m, P, kI, kJ)
	a = m.M
	Fn1867(m, P)
	a = m.M
	eI = kL
	goto dt
dq:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1102132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1101901
	switch base.I32_wrap_i64(fh) {
	default:
	case 1:
		goto du
	case 2:
		goto dv
	}
	kN = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(kN)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	eJ = b + 64
	b8 = 48
	kO = m.G0
	G = kO - b8
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b + b8
	mj = *(*int64)(unsafe.Add(a, uint32(eJ)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(eJ)))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = mk
	fi = 32
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fi)%64) | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fi)%64) | base.I64_extend_i32_u(G+16)
	kP = Fn1553(m, 1049437, G+32)
	a = m.M
	m.G0 = G + b8
	k = kP
	goto a
dv:
	kT = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(kT)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	eL = b + 64
	ca = 48
	kU = m.G0
	I = kU - ca
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b + ca
	mn = *(*int64)(unsafe.Add(a, uint32(eL)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(eL)))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = mo
	fk = 32
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fk)%64) | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fk)%64) | base.I64_extend_i32_u(I+16)
	kV = Fn1553(m, 1049437, I+32)
	a = m.M
	m.G0 = I + ca
	k = kV
	goto a
du:
	kQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(kQ)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	eK = b + 64
	b9 = 48
	kR = m.G0
	H = kR - b9
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b + b9
	ml = *(*int64)(unsafe.Add(a, uint32(eK)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(eK)))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = mm
	fj = 32
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fj)%64) | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fj)%64) | base.I64_extend_i32_u(H+16)
	kS = Fn1553(m, 1049437, H+32)
	a = m.M
	m.G0 = H + b9
	k = kS
	goto a
dw:
	s = ak
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = kX
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = kW
	kY = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = kY
	mp = *(*int64)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = mp
	goto dw
aP:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if k5 != 1 {
		goto dx
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if eO == 93 {
		goto dy
	}
	if eO == 44 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 22
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k8 = Fn1544(m, e+20, k6, k7)
	a = m.M
	j = k8
	goto e
ai:
	ln = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn1062(m, eS, ln)
	a = m.M
	j = eT
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 22
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ll = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	lm = Fn1544(m, e+20, lk, ll)
	a = m.M
	eT = lm
	goto ai
dx:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 2
	lh = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	li = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	lj = Fn1544(m, e+20, lh, li)
	a = m.M
	j = lj
	goto e
dz:
	eR = 12
	Fn1056(m, l1+eR)
	a = m.M
	Fn1147(m, e+eR, l1)
	a = m.M
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if eS == 1 {
		goto N
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if lc != 1 {
		goto N
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if ld&255 != 93 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 21
	le = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	lg = Fn1544(m, e+20, le, lf)
	a = m.M
	eT = lg
	goto ai
dy:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aW)
	if k9 != 1 {
		j = aW
		goto e
	}
	eP = l1 + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if eQ == -1 {
		j = aW
		goto e
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cb != eQ {
		goto dA
	}
	Fn32(m, eP)
	a = m.M
dA:
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(lb+cb))) = uint8(la)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cb + 1
	j = aW
	goto e
aQ:
	if j == 0 {
		K = aX
		L = Q
		goto c
	}
	lq = *(*int32)(unsafe.Add(a, uint32(j)))
	switch lq {
	case 0:
		goto dB
	case 1:
		goto dC
	default:
	}
O:
	Fn1868(m, j)
	a = m.M
	K = aX
	L = Q
	goto c
dC:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if lt != 3 {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	m.T0[lu].(func(*base.Module, int32))(m, eU)
	a = m.M
	goto O
dB:
	lr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lr == 0 {
		goto O
	}
	ls = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn1868(m, ls)
	a = m.M
	Fn1868(m, j)
	a = m.M
	K = aX
	L = Q
	goto c
dD:
	s = am
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = lw
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = lv
	lx = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = lx
	ms = *(*int64)(unsafe.Add(a, uint32(eV)))
	*(*int64)(unsafe.Add(a, uint32(am))) = ms
	goto dD
aK:
	e2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if e3 == 0 {
		goto dE
	}
	e4 = e3
	cd = e2
dF:
	Fn1061(m, cd)
	a = m.M
	e5 = e4 + -1
	if e5 != 0 {
		e4 = e5
		cd = cd + 16
		goto dF
	}
dE:
	lC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if lC == 0 {
		goto h
	}
	aC = e2
	goto o
aJ:
	e1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn1061(m, e1)
	a = m.M
	aC = e1
	goto o
aI:
	lA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if lA == 0 {
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aC = lB
	goto o
aH:
	ly = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ly == 0 {
		goto h
	}
	lz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aC = lz
	goto o
aF:
	eW = cc ^ -2147483648
	goto aG
aC:
	lH = Fn1544(m, k, lE, lF)
	a = m.M
	Fn1867(m, k)
	a = m.M
	e6 = lH
	goto aD
}
func Fn1378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, a1, b, k, a2, a3, Y, D, e, a4, Z, aa, a5, a6, a7, H int32
	var ab, ac, ad, E, ae, af, a8, a9, ba, I, ag, ah, bb, bc, bd, J int32
	var ai, aj, ak, al, am, an, ao, ap, be, bf, bg, K, aq, ar, as, bh int32
	var bi, p, l, L, h, f, N, F, at, bj, bk, bl, bm, bn, bo, n int32
	var G, bp, i, O, au, bq, av, P, br, bs, bt, bu, Q, bv, aw, ax int32
	var bw, bx, by, bz, bA, bB, bC, bD, ay, az, bE, bF, aA, R, aB, aC int32
	var aD, aE, bG, bH, aF, S, aG, aH, aI, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aJ, aK, aL, q, r, s int32
	var o, t, u, v, w, x, y, z, A, B, bZ, d, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, aM, aN, aO, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, g, j, aP, co int32
	var cp, cq, cr, cs, ct, cu, T, cv, aQ, cw, aR, cx, cy, U, cz, aS int64
	var cA, cB, cC, V, cD, aT, cE, aU, aV, cF, cG, cH, W, cI, aW, cJ int64
	var aX, cK, aY, cL, cM, cN, cO, X, cP, cQ, cR, C, cS, cT, cU, cV int64
	var cW, aZ, a0 int64
	_, _ = a2, bv
	c = 0
	a1 = m.G0
	b = a1 - 432
	m.G0 = b
	if l3 != 0 {
		goto h
	}
	k = Fn1865(m, 18)
	a = m.M
	if k == 0 {
		goto i
	}
	a2 = 0
	a3 = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(a3)
	cp = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(k))) = cq
	Y = 18
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	g = k
	j = 1
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	co = int32(uint32(g) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(co)
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(j)
j:
	m.G0 = b + 432
	return
d:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if !(ce < 1) {
		cf = *(*int32)(unsafe.Add(a, uint32(b)+144))
		Fn1868(m, cf)
		a = m.M
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if !(cg < 1) {
		ch = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn1868(m, ch)
		a = m.M
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if !(ci < 1) {
		cj = *(*int32)(unsafe.Add(a, uint32(b)+112))
		Fn1868(m, cj)
		a = m.M
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if !(ck < 1) {
		cl = *(*int32)(unsafe.Add(a, uint32(b)+96))
		Fn1868(m, cl)
		a = m.M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if !(cm < 1) {
		cn = *(*int32)(unsafe.Add(a, uint32(b)+80))
		Fn1868(m, cn)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	g = aN
	j = aO
	goto a
k:
	Fn34(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn34(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn80(m, 1070412, 43, 1107456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	cS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int64)(unsafe.Add(a, uint32(d)))
	if 1 < uint64(cT) {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if b0 == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn1867(m, b1)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b2 == 0 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1867(m, b3)
	a = m.M
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if b4 == 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn1867(m, b5)
	a = m.M
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if b6 < 1 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Fn1867(m, b7)
	a = m.M
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if b8 < 1 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	Fn1867(m, b9)
	a = m.M
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+21)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	cU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cU
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(A)
	cV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = cV
	cb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cb
	cc = int32(uint32(o) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d+23))) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = w
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cd
	cW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cW
	goto j
f:
	Fn53(m, b+408, b+268)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if bw == -1 {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+416))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	by = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if by != 0 {
		bz = *(*int32)(unsafe.Add(a, uint32(b)+272))
		Fn1868(m, bz)
		a = m.M
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if !(bA < 1) {
		bB = *(*int32)(unsafe.Add(a, uint32(b)+296))
		Fn1868(m, bB)
		a = m.M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bC != 0 {
		bD = *(*int32)(unsafe.Add(a, uint32(b)+284))
		Fn1868(m, bD)
		a = m.M
	}
	aM = bx
	aN = ax
	aO = 1
	aZ = cO
	goto d
s:
	bv = 0
	cL = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(n)+13)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(n))) = cN
	aw = 21
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	g = n
	j = 1
	goto a
t:
	G = b + 280
	bp = m.G0
	i = bp - 16
	m.G0 = i
	O = 4
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	av = au << 1
	if uint32(O) < uint32(av) {
		goto u
	}
	P = O
v:
	Fn49(m, i+O, au, bq, P, 4, 8)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if br != 1 {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, bs, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = Fn1865(m, 21)
	a = m.M
	if n != 0 {
		goto s
	}
	Fn34(m, 1, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if (bh^30066|(bi^110))&65535 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	p = 351
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	l = -1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	L = 352
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 353
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 1107368
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1107352
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	N = 1107336
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = f
	F = 1107320
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 223
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 1107396
	at = 9
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 1107212
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b + 268
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 1107412
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 1107428
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b + 388
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = b + 68
	Fn50(m, b+224, l2, l3, l4, l5, b+244, b+376, b+408, b+404, 1107432)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bj == l {
		goto y
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+237)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+239))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	aM = bn
	aN = bk | bl<<16
	aO = bm
	aZ = cK
	goto d
z:
	cF = *(*int64)(unsafe.Add(a, uint32(e)))
	cG = *(*int64)(unsafe.Add(a, uint32(e+8)))
	cH = *(*int64)(unsafe.Add(a, uint32(e+11)))
	if cF^7310575213583624563|(cG^8391100478765819437)|(cH^7956000668038032751) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1107396
	W = 4
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 388
	Fn50(m, b+244, l2, l3, l4, l5, b+408, b+192, b+268, b+224, 1107516)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ap == -1 {
		goto A
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b)+257)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+259))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	aq = ap
	ar = be | bf<<16
	as = bg
	aX = cI
B:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	g = ar
	j = as
	goto a
C:
	cx = *(*int64)(unsafe.Add(a, uint32(e)))
	E = e + 7
	cy = *(*int64)(unsafe.Add(a, uint32(E)))
	if cx^8030593430968296820|(cy^7956000668038032751) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1107396
	U = 4
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 388
	Fn50(m, b+244, l2, l3, l4, l5, b+408, b+192, b+268, b+224, 1107556)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if af == -1 {
		goto E
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+257)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+259))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	al = af
	am = a8 | a9<<16
	an = ba
	aV = cz
F:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	g = am
	j = an
	goto a
G:
	cr = *(*int64)(unsafe.Add(a, uint32(e)))
	cs = *(*int64)(unsafe.Add(a, uint32(e+8)))
	ct = *(*int64)(unsafe.Add(a, uint32(e+16)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(e+24))))
	if base.B2i32(cr^7310575252086552165|(cs^8386112019173237037)|(ct^8299410013741788517|(cu^1852400756)) == 0) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1107396
	T = 4
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 388
	Fn50(m, b+244, l2, l3, l4, l5, b+408, b+192, b+268, b+224, 1107796)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if aa == -1 {
		goto H
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+257)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+259))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+248))
	ab = aa
	ac = a5 | a6<<16
	ad = a7
	aR = cv
I:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	g = ac
	j = ad
	goto a
i:
	Fn34(m, 1, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = l2 + l3<<3
	e = *(*int32)(unsafe.Add(a, uint32(D+-8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	switch a4 + -3 {
	case 0:
		goto x
	default:
		goto c
	case 12:
		goto C
	case 16:
		goto z
	case 25:
		goto G
	}
J:
	q = H
	r = l4
	s = l5
	o = e
	t = D
	C = 5
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	aQ = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	Fn53(m, b+408, b+268)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if H == -1 {
		goto J
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+412))
	ab = H
	ac = l3
	ad = 1
	aR = cw
	goto I
g:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	g = aj
	j = ak
	goto a
K:
	q = I
	r = l4
	s = l5
	o = e
	t = E
	C = 3
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	goto b
D:
	cB = *(*int64)(unsafe.Add(a, uint32(e)))
	cC = *(*int64)(unsafe.Add(a, uint32(E)))
	if cB^8030593430833882482|(cC^7956000668038032751) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1107396
	V = 4
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 388
	Fn50(m, b+244, l2, l3, l4, l5, b+408, b+192, b+268, b+224, 1107580)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ah == -1 {
		goto L
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+257)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+259))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	ai = ah
	aj = bb | bc<<16
	ak = bd
	aU = cD
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	aS = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	Fn53(m, b+408, b+268)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if I == -1 {
		goto K
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+412))
	al = I
	am = l3
	an = 1
	aV = cA
	goto F
L:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	aT = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	Fn53(m, b+408, b+268)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if J != -1 {
		cE = *(*int64)(unsafe.Add(a, uint32(b)+412))
		ai = J
		aj = l3
		ak = 1
		aU = cE
		goto g
	}
	q = J
	r = l4
	s = l5
	o = e
	t = E
	C = 4
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	aW = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	Fn53(m, b+408, b+268)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if K != -1 {
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+412))
		aq = K
		ar = l3
		as = 1
		aX = cJ
		goto B
	}
	q = K
	r = l4
	s = l5
	o = e
	t = D
	C = 2
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	aY = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	bo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo == -1 {
		goto t
	}
	ax = l3
	goto f
M:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1107428
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	ax = Q
	goto f
u:
	P = av
	goto v
w:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = P
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bu
	m.G0 = i + 16
	goto M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == -1 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+80))
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == -1 {
		goto N
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aB = az
	aC = bF
	aD = bE
O:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == -1 {
		goto P
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aG = bH
	aH = aE
	aI = bG
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cP = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bT != 0 {
		bU = *(*int32)(unsafe.Add(a, uint32(b)+272))
		Fn1868(m, bU)
		a = m.M
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if !(bV < 1) {
		bW = *(*int32)(unsafe.Add(a, uint32(b)+296))
		Fn1868(m, bW)
		a = m.M
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bX != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(b)+284))
		Fn1868(m, bY)
		a = m.M
	}
	if bK != 0 {
		goto R
	}
	aJ = 1
S:
	if bM != 0 {
		goto T
	}
	aK = 10000
U:
	if bO != 0 {
		goto V
	}
	aL = 10
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	q = aB
	r = aG
	s = aH
	o = base.I32_wrap_i64(int64(uint64(X) >> 8))
	t = aC
	C = cR
	u = aD
	v = aI
	w = aJ
	x = aK
	y = aL
	z = base.I32_wrap_i64(int64(uint64(X) >> 32))
	A = base.I32_wrap_i64(X)
	B = bQ
	goto b
N:
	aA = 4
	R = Fn1865(m, aA)
	a = m.M
	if R == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 1953066601
	aB = 4
	aC = R
	aD = aA
	goto O
P:
	aF = 4
	S = Fn1865(m, aF)
	a = m.M
	if S == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 1885697139
	aG = S
	aH = aF
	aI = 4
	goto Q
R:
	aJ = bL
	goto S
T:
	aK = bN
	goto U
V:
	aL = bP
	goto W
}
func Fn1500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, P, f5, aU, aV, f6, q, f7, p, r, t, aW, aX, aY, aZ, Q int64
	var R, S, T, U, V, W, X, a, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, u, bb, bc, bd, be, v, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, w, br, bs, bt, bu, x, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, y, bH, bI, bJ, bK, z, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, A, bX, bY, bZ, b0, B, b1 int64
	var l int64
	var f8, b2, g, f9, b3, b4, ga, gb, gc, gd, h, i, j, k, C, D int32
	var E, F, n, o, b5, b6, b7, b8, b9, ca, Y, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, cI, cJ, c, cK, cL int32
	var cM, cN, d, cO, cP, cQ, cR, e, cS, cT, cU, cV, f, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, ao, dj, ap, aq, ar, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, as, du, at, au, av, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aw, d7 int32
	var ax, ay, az, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, aA, ei, aB int32
	var aC, aD, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, aE, eV, aF, aG, aH, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, aI, e6, aJ, aK, aL, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int32
	var fH, fI, aM, fJ, aN, aO, aP, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, aQ, fU, aR, aS, aT, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var ge, gf, G, H, I, J, K, L, gg, gh, N, O int32
	s = 0
	f8 = m.G0
	b2 = 32
	g = f8 - b2
	m.G0 = g
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = s
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = s
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(g))) = s
	f9 = m.Wasi_snapshot_preview1.Random_get(m, g, b2)
	b = m.M
	if f9 != 0 {
		f6 = *(*int64)(unsafe.Add(b, uint32(l0)+24))
		ga = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		gb = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		gc = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		gd = *(*int32)(unsafe.Add(b, uint32(l0)))
		h = gd
		i = gc
		q = f6
		j = ga
		k = gb
	} else {
		b3 = *(*int32)(unsafe.Add(b, uint32(g)))
		b4 = *(*int32)(unsafe.Add(b, uint32(g)+4))
		P = *(*int64)(unsafe.Add(b, uint32(g)+8))
		f5 = *(*int64)(unsafe.Add(b, uint32(g)+16))
		aU = *(*int64)(unsafe.Add(b, uint32(g)+24))
		aV = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+32)) = aV
		*(*int64)(unsafe.Add(b, uint32(l0)+24)) = aU
		*(*int64)(unsafe.Add(b, uint32(l0)+16)) = f5
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = P
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = b4
		*(*int32)(unsafe.Add(b, uint32(l0))) = b3
		*(*int64)(unsafe.Add(b, uint32(l0)+40)) = aV
		h = b3
		i = b4
		q = aU
		j = base.I32_wrap_i64(int64(uint64(P) >> 32))
		k = base.I32_wrap_i64(P)
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = l2
	f7 = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	*(*int64)(unsafe.Add(b, uint32(l0)+56)) = f7 + -256
	p = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	r = 32
	C = 1797285236
	D = 2036477234
	E = 857760878
	F = 1634760805
	t = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	aW = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	n = base.I32_wrap_i64(int64(uint64(aW) >> (uint(r) % 64)))
	o = base.I32_wrap_i64(aW)
	aX = p + 3
	b5 = base.I32_wrap_i64(int64(uint64(aX) >> (uint(r) % 64)))
	b6 = base.I32_wrap_i64(aX)
	aY = p + 2
	b7 = base.I32_wrap_i64(int64(uint64(aY) >> (uint(r) % 64)))
	b8 = base.I32_wrap_i64(aY)
	aZ = p + 1
	b9 = base.I32_wrap_i64(int64(uint64(aZ) >> (uint(r) % 64)))
	ca = base.I32_wrap_i64(aZ)
	Y = j
	Q = t
	R = q
	S = q
	cb = base.I32_wrap_i64(int64(uint64(p) >> (uint(r) % 64)))
	cc = base.I32_wrap_i64(p)
	cd = C
	ce = D
	cf = E
	cg = F
	ch = 6
	ci = F
	cj = E
	ck = D
	cl = C
	cm = F
	cn = E
	co = D
	cp = C
	cq = F
	cr = E
	cs = D
	ct = C
	T = t
	U = q
	V = t
	W = q
	X = t
	cu = n
	cv = o
	cw = b5
	cx = b6
	cy = n
	cz = o
	cA = b7
	cB = b8
	cC = n
	cD = o
	cE = b9
	cF = ca
	cG = n
	cH = o
	Z = k
	aa = i
	ab = h
	ac = j
	ad = k
	ae = i
	af = h
	ag = j
	ah = k
	ai = i
	aj = h
	ak = j
	al = k
	am = i
	an = h
	for {
		cI = ai + cr
		a = 32
		cJ = aj + cq
		a0 = base.I64_extend_i32_u(cI)<<(uint(a)%64) | base.I64_extend_i32_u(cJ) ^ (base.I64_extend_i32_u(cw)<<(uint(a)%64) | base.I64_extend_i32_u(cx))
		c = 16
		cK = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a0)>>(uint(a)%64))), c)
		cL = cK + base.I32_wrap_i64(int64(uint64(X)>>(uint(a)%64)))
		cM = base.I32_rotl(base.I32_wrap_i64(a0), c)
		cN = cM + base.I32_wrap_i64(X)
		a1 = base.I64_extend_i32_u(cL)<<(uint(a)%64) | base.I64_extend_i32_u(cN) ^ (base.I64_extend_i32_u(ai)<<(uint(a)%64) | base.I64_extend_i32_u(aj))
		d = 12
		cO = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a1)>>(uint(a)%64))), d)
		cP = cO + cI
		cQ = base.I32_rotl(base.I32_wrap_i64(a1), d)
		cR = cQ + cJ
		a2 = base.I64_extend_i32_u(cP)<<(uint(a)%64) | base.I64_extend_i32_u(cR) ^ (base.I64_extend_i32_u(cK)<<(uint(a)%64) | base.I64_extend_i32_u(cM))
		e = 8
		cS = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a2)>>(uint(a)%64))), e)
		cT = cS + cL
		cU = base.I32_rotl(base.I32_wrap_i64(a2), e)
		cV = cU + cN
		a3 = base.I64_extend_i32_u(cT)<<(uint(a)%64) | base.I64_extend_i32_u(cV) ^ (base.I64_extend_i32_u(cO)<<(uint(a)%64) | base.I64_extend_i32_u(cQ))
		f = 7
		cW = base.I32_rotl(base.I32_wrap_i64(a3), f)
		cX = ag + ct
		cY = ah + cs
		a4 = base.I64_extend_i32_u(cX)<<(uint(a)%64) | base.I64_extend_i32_u(cY) ^ (base.I64_extend_i32_u(cu)<<(uint(a)%64) | base.I64_extend_i32_u(cv))
		cZ = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a4)>>(uint(a)%64))), c)
		c0 = cZ + base.I32_wrap_i64(int64(uint64(W)>>(uint(a)%64)))
		c1 = base.I32_rotl(base.I32_wrap_i64(a4), c)
		c2 = c1 + base.I32_wrap_i64(W)
		a5 = base.I64_extend_i32_u(c0)<<(uint(a)%64) | base.I64_extend_i32_u(c2) ^ (base.I64_extend_i32_u(ag)<<(uint(a)%64) | base.I64_extend_i32_u(ah))
		c3 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a5)>>(uint(a)%64))), d)
		c4 = c3 + cX
		c5 = cW + c4
		c6 = base.I32_rotl(base.I32_wrap_i64(a5), d)
		c7 = c6 + cY
		a6 = base.I64_extend_i32_u(c4)<<(uint(a)%64) | base.I64_extend_i32_u(c7) ^ (base.I64_extend_i32_u(cZ)<<(uint(a)%64) | base.I64_extend_i32_u(c1))
		c8 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a6)>>(uint(a)%64))), e)
		c9 = c8 + c0
		da = base.I32_rotl(base.I32_wrap_i64(a6), e)
		db = da + c2
		a7 = base.I64_extend_i32_u(c9)<<(uint(a)%64) | base.I64_extend_i32_u(db) ^ (base.I64_extend_i32_u(c3)<<(uint(a)%64) | base.I64_extend_i32_u(c6))
		dc = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a7)>>(uint(a)%64))), f)
		dd = dc + c7
		a8 = base.I64_extend_i32_u(c5)<<(uint(a)%64) | base.I64_extend_i32_u(dd) ^ (base.I64_extend_i32_u(da)<<(uint(a)%64) | base.I64_extend_i32_u(cS))
		de = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a8)>>(uint(a)%64))), c)
		df = de + cT
		dg = base.I32_rotl(base.I32_wrap_i64(a8), c)
		dh = dg + cV
		a9 = base.I64_extend_i32_u(df)<<(uint(a)%64) | base.I64_extend_i32_u(dh) ^ (base.I64_extend_i32_u(cW)<<(uint(a)%64) | base.I64_extend_i32_u(dc))
		di = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a9)>>(uint(a)%64))), d)
		ao = di + c5
		dj = base.I32_rotl(base.I32_wrap_i64(a9), d)
		ap = dj + dd
		ba = base.I64_extend_i32_u(ao)<<(uint(a)%64) | base.I64_extend_i32_u(ap) ^ (base.I64_extend_i32_u(de)<<(uint(a)%64) | base.I64_extend_i32_u(dg))
		aq = base.I32_rotl(base.I32_wrap_i64(int64(uint64(ba)>>(uint(a)%64))), e)
		ar = base.I32_rotl(base.I32_wrap_i64(ba), e)
		u = base.I64_extend_i32_u(aq+df)<<(uint(a)%64) | base.I64_extend_i32_u(ar+dh)
		bb = u ^ (base.I64_extend_i32_u(di)<<(uint(a)%64) | base.I64_extend_i32_u(dj))
		dk = base.I32_rotl(base.I32_wrap_i64(bb), f)
		dl = base.I32_rotl(base.I32_wrap_i64(a7), f)
		dm = dl + cP
		dn = base.I32_rotl(base.I32_wrap_i64(int64(uint64(a3)>>(uint(a)%64))), f)
		do = dn + cR
		bc = base.I64_extend_i32_u(dm)<<(uint(a)%64) | base.I64_extend_i32_u(do) ^ (base.I64_extend_i32_u(cU)<<(uint(a)%64) | base.I64_extend_i32_u(c8))
		dp = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bc)>>(uint(a)%64))), c)
		dq = dp + c9
		dr = base.I32_rotl(base.I32_wrap_i64(bc), c)
		ds = dr + db
		bd = base.I64_extend_i32_u(dq)<<(uint(a)%64) | base.I64_extend_i32_u(ds) ^ (base.I64_extend_i32_u(dl)<<(uint(a)%64) | base.I64_extend_i32_u(dn))
		dt = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bd)>>(uint(a)%64))), d)
		as = dt + dm
		du = base.I32_rotl(base.I32_wrap_i64(bd), d)
		at = du + do
		be = base.I64_extend_i32_u(as)<<(uint(a)%64) | base.I64_extend_i32_u(at) ^ (base.I64_extend_i32_u(dp)<<(uint(a)%64) | base.I64_extend_i32_u(dr))
		au = base.I32_rotl(base.I32_wrap_i64(int64(uint64(be)>>(uint(a)%64))), e)
		av = base.I32_rotl(base.I32_wrap_i64(be), e)
		v = base.I64_extend_i32_u(au+dq)<<(uint(a)%64) | base.I64_extend_i32_u(av+ds)
		bf = v ^ (base.I64_extend_i32_u(dt)<<(uint(a)%64) | base.I64_extend_i32_u(du))
		dv = base.I32_rotl(base.I32_wrap_i64(bf), f)
		dw = ae + cn
		dx = af + cm
		bg = base.I64_extend_i32_u(dw)<<(uint(a)%64) | base.I64_extend_i32_u(dx) ^ (base.I64_extend_i32_u(cA)<<(uint(a)%64) | base.I64_extend_i32_u(cB))
		dy = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bg)>>(uint(a)%64))), c)
		dz = dy + base.I32_wrap_i64(int64(uint64(Q)>>(uint(a)%64)))
		dA = base.I32_rotl(base.I32_wrap_i64(bg), c)
		dB = dA + base.I32_wrap_i64(Q)
		bh = base.I64_extend_i32_u(dz)<<(uint(a)%64) | base.I64_extend_i32_u(dB) ^ (base.I64_extend_i32_u(ae)<<(uint(a)%64) | base.I64_extend_i32_u(af))
		dC = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bh)>>(uint(a)%64))), d)
		dD = dC + dw
		dE = base.I32_rotl(base.I32_wrap_i64(bh), d)
		dF = dE + dx
		bi = base.I64_extend_i32_u(dD)<<(uint(a)%64) | base.I64_extend_i32_u(dF) ^ (base.I64_extend_i32_u(dy)<<(uint(a)%64) | base.I64_extend_i32_u(dA))
		dG = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bi)>>(uint(a)%64))), e)
		dH = dG + dz
		dI = base.I32_rotl(base.I32_wrap_i64(bi), e)
		dJ = dI + dB
		bj = base.I64_extend_i32_u(dH)<<(uint(a)%64) | base.I64_extend_i32_u(dJ) ^ (base.I64_extend_i32_u(dC)<<(uint(a)%64) | base.I64_extend_i32_u(dE))
		dK = base.I32_rotl(base.I32_wrap_i64(bj), f)
		dL = ac + cp
		dM = ad + co
		bk = base.I64_extend_i32_u(dL)<<(uint(a)%64) | base.I64_extend_i32_u(dM) ^ (base.I64_extend_i32_u(cy)<<(uint(a)%64) | base.I64_extend_i32_u(cz))
		dN = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bk)>>(uint(a)%64))), c)
		dO = dN + base.I32_wrap_i64(int64(uint64(S)>>(uint(a)%64)))
		dP = base.I32_rotl(base.I32_wrap_i64(bk), c)
		dQ = dP + base.I32_wrap_i64(S)
		bl = base.I64_extend_i32_u(dO)<<(uint(a)%64) | base.I64_extend_i32_u(dQ) ^ (base.I64_extend_i32_u(ac)<<(uint(a)%64) | base.I64_extend_i32_u(ad))
		dR = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bl)>>(uint(a)%64))), d)
		dS = dR + dL
		dT = dK + dS
		dU = base.I32_rotl(base.I32_wrap_i64(bl), d)
		dV = dU + dM
		bm = base.I64_extend_i32_u(dS)<<(uint(a)%64) | base.I64_extend_i32_u(dV) ^ (base.I64_extend_i32_u(dN)<<(uint(a)%64) | base.I64_extend_i32_u(dP))
		dW = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bm)>>(uint(a)%64))), e)
		dX = dW + dO
		dY = base.I32_rotl(base.I32_wrap_i64(bm), e)
		dZ = dY + dQ
		bn = base.I64_extend_i32_u(dX)<<(uint(a)%64) | base.I64_extend_i32_u(dZ) ^ (base.I64_extend_i32_u(dR)<<(uint(a)%64) | base.I64_extend_i32_u(dU))
		d0 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bn)>>(uint(a)%64))), f)
		d1 = d0 + dV
		bo = base.I64_extend_i32_u(dT)<<(uint(a)%64) | base.I64_extend_i32_u(d1) ^ (base.I64_extend_i32_u(dY)<<(uint(a)%64) | base.I64_extend_i32_u(dG))
		d2 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bo)>>(uint(a)%64))), c)
		d3 = d2 + dH
		d4 = base.I32_rotl(base.I32_wrap_i64(bo), c)
		d5 = d4 + dJ
		bp = base.I64_extend_i32_u(d3)<<(uint(a)%64) | base.I64_extend_i32_u(d5) ^ (base.I64_extend_i32_u(dK)<<(uint(a)%64) | base.I64_extend_i32_u(d0))
		d6 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bp)>>(uint(a)%64))), d)
		aw = d6 + dT
		d7 = base.I32_rotl(base.I32_wrap_i64(bp), d)
		ax = d7 + d1
		bq = base.I64_extend_i32_u(aw)<<(uint(a)%64) | base.I64_extend_i32_u(ax) ^ (base.I64_extend_i32_u(d2)<<(uint(a)%64) | base.I64_extend_i32_u(d4))
		ay = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bq)>>(uint(a)%64))), e)
		az = base.I32_rotl(base.I32_wrap_i64(bq), e)
		w = base.I64_extend_i32_u(ay+d3)<<(uint(a)%64) | base.I64_extend_i32_u(az+d5)
		br = w ^ (base.I64_extend_i32_u(d6)<<(uint(a)%64) | base.I64_extend_i32_u(d7))
		d8 = base.I32_rotl(base.I32_wrap_i64(br), f)
		d9 = base.I32_rotl(base.I32_wrap_i64(bn), f)
		ea = d9 + dD
		eb = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bj)>>(uint(a)%64))), f)
		ec = eb + dF
		bs = base.I64_extend_i32_u(ea)<<(uint(a)%64) | base.I64_extend_i32_u(ec) ^ (base.I64_extend_i32_u(dI)<<(uint(a)%64) | base.I64_extend_i32_u(dW))
		ed = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bs)>>(uint(a)%64))), c)
		ee = ed + dX
		ef = base.I32_rotl(base.I32_wrap_i64(bs), c)
		eg = ef + dZ
		bt = base.I64_extend_i32_u(ee)<<(uint(a)%64) | base.I64_extend_i32_u(eg) ^ (base.I64_extend_i32_u(d9)<<(uint(a)%64) | base.I64_extend_i32_u(eb))
		eh = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bt)>>(uint(a)%64))), d)
		aA = eh + ea
		ei = base.I32_rotl(base.I32_wrap_i64(bt), d)
		aB = ei + ec
		bu = base.I64_extend_i32_u(aA)<<(uint(a)%64) | base.I64_extend_i32_u(aB) ^ (base.I64_extend_i32_u(ed)<<(uint(a)%64) | base.I64_extend_i32_u(ef))
		aC = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bu)>>(uint(a)%64))), e)
		aD = base.I32_rotl(base.I32_wrap_i64(bu), e)
		x = base.I64_extend_i32_u(aC+ee)<<(uint(a)%64) | base.I64_extend_i32_u(aD+eg)
		bv = x ^ (base.I64_extend_i32_u(eh)<<(uint(a)%64) | base.I64_extend_i32_u(ei))
		ej = base.I32_rotl(base.I32_wrap_i64(bv), f)
		ek = aa + cj
		el = ab + ci
		bw = base.I64_extend_i32_u(ek)<<(uint(a)%64) | base.I64_extend_i32_u(el) ^ (base.I64_extend_i32_u(cE)<<(uint(a)%64) | base.I64_extend_i32_u(cF))
		em = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bw)>>(uint(a)%64))), c)
		en = em + base.I32_wrap_i64(int64(uint64(T)>>(uint(a)%64)))
		eo = base.I32_rotl(base.I32_wrap_i64(bw), c)
		ep = eo + base.I32_wrap_i64(T)
		bx = base.I64_extend_i32_u(en)<<(uint(a)%64) | base.I64_extend_i32_u(ep) ^ (base.I64_extend_i32_u(aa)<<(uint(a)%64) | base.I64_extend_i32_u(ab))
		eq = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bx)>>(uint(a)%64))), d)
		er = eq + ek
		es = base.I32_rotl(base.I32_wrap_i64(bx), d)
		et = es + el
		by = base.I64_extend_i32_u(er)<<(uint(a)%64) | base.I64_extend_i32_u(et) ^ (base.I64_extend_i32_u(em)<<(uint(a)%64) | base.I64_extend_i32_u(eo))
		eu = base.I32_rotl(base.I32_wrap_i64(int64(uint64(by)>>(uint(a)%64))), e)
		ev = eu + en
		ew = base.I32_rotl(base.I32_wrap_i64(by), e)
		ex = ew + ep
		bz = base.I64_extend_i32_u(ev)<<(uint(a)%64) | base.I64_extend_i32_u(ex) ^ (base.I64_extend_i32_u(eq)<<(uint(a)%64) | base.I64_extend_i32_u(es))
		ey = base.I32_rotl(base.I32_wrap_i64(bz), f)
		ez = Y + cl
		eA = Z + ck
		bA = base.I64_extend_i32_u(ez)<<(uint(a)%64) | base.I64_extend_i32_u(eA) ^ (base.I64_extend_i32_u(cC)<<(uint(a)%64) | base.I64_extend_i32_u(cD))
		eB = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bA)>>(uint(a)%64))), c)
		eC = eB + base.I32_wrap_i64(int64(uint64(R)>>(uint(a)%64)))
		eD = base.I32_rotl(base.I32_wrap_i64(bA), c)
		eE = eD + base.I32_wrap_i64(R)
		bB = base.I64_extend_i32_u(eC)<<(uint(a)%64) | base.I64_extend_i32_u(eE) ^ (base.I64_extend_i32_u(Y)<<(uint(a)%64) | base.I64_extend_i32_u(Z))
		eF = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bB)>>(uint(a)%64))), d)
		eG = eF + ez
		eH = ey + eG
		eI = base.I32_rotl(base.I32_wrap_i64(bB), d)
		eJ = eI + eA
		bC = base.I64_extend_i32_u(eG)<<(uint(a)%64) | base.I64_extend_i32_u(eJ) ^ (base.I64_extend_i32_u(eB)<<(uint(a)%64) | base.I64_extend_i32_u(eD))
		eK = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bC)>>(uint(a)%64))), e)
		eL = eK + eC
		eM = base.I32_rotl(base.I32_wrap_i64(bC), e)
		eN = eM + eE
		bD = base.I64_extend_i32_u(eL)<<(uint(a)%64) | base.I64_extend_i32_u(eN) ^ (base.I64_extend_i32_u(eF)<<(uint(a)%64) | base.I64_extend_i32_u(eI))
		eO = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bD)>>(uint(a)%64))), f)
		eP = eO + eJ
		bE = base.I64_extend_i32_u(eH)<<(uint(a)%64) | base.I64_extend_i32_u(eP) ^ (base.I64_extend_i32_u(eM)<<(uint(a)%64) | base.I64_extend_i32_u(eu))
		eQ = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bE)>>(uint(a)%64))), c)
		eR = eQ + ev
		eS = base.I32_rotl(base.I32_wrap_i64(bE), c)
		eT = eS + ex
		bF = base.I64_extend_i32_u(eR)<<(uint(a)%64) | base.I64_extend_i32_u(eT) ^ (base.I64_extend_i32_u(ey)<<(uint(a)%64) | base.I64_extend_i32_u(eO))
		eU = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bF)>>(uint(a)%64))), d)
		aE = eU + eH
		eV = base.I32_rotl(base.I32_wrap_i64(bF), d)
		aF = eV + eP
		bG = base.I64_extend_i32_u(aE)<<(uint(a)%64) | base.I64_extend_i32_u(aF) ^ (base.I64_extend_i32_u(eQ)<<(uint(a)%64) | base.I64_extend_i32_u(eS))
		aG = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bG)>>(uint(a)%64))), e)
		aH = base.I32_rotl(base.I32_wrap_i64(bG), e)
		y = base.I64_extend_i32_u(aG+eR)<<(uint(a)%64) | base.I64_extend_i32_u(aH+eT)
		bH = y ^ (base.I64_extend_i32_u(eU)<<(uint(a)%64) | base.I64_extend_i32_u(eV))
		eW = base.I32_rotl(base.I32_wrap_i64(bH), f)
		eX = base.I32_rotl(base.I32_wrap_i64(bD), f)
		eY = eX + er
		eZ = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bz)>>(uint(a)%64))), f)
		e0 = eZ + et
		bI = base.I64_extend_i32_u(eY)<<(uint(a)%64) | base.I64_extend_i32_u(e0) ^ (base.I64_extend_i32_u(ew)<<(uint(a)%64) | base.I64_extend_i32_u(eK))
		e1 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bI)>>(uint(a)%64))), c)
		e2 = e1 + eL
		e3 = base.I32_rotl(base.I32_wrap_i64(bI), c)
		e4 = e3 + eN
		bJ = base.I64_extend_i32_u(e2)<<(uint(a)%64) | base.I64_extend_i32_u(e4) ^ (base.I64_extend_i32_u(eX)<<(uint(a)%64) | base.I64_extend_i32_u(eZ))
		e5 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bJ)>>(uint(a)%64))), d)
		aI = e5 + eY
		e6 = base.I32_rotl(base.I32_wrap_i64(bJ), d)
		aJ = e6 + e0
		bK = base.I64_extend_i32_u(aI)<<(uint(a)%64) | base.I64_extend_i32_u(aJ) ^ (base.I64_extend_i32_u(e1)<<(uint(a)%64) | base.I64_extend_i32_u(e3))
		aK = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bK)>>(uint(a)%64))), e)
		aL = base.I32_rotl(base.I32_wrap_i64(bK), e)
		z = base.I64_extend_i32_u(aK+e2)<<(uint(a)%64) | base.I64_extend_i32_u(aL+e4)
		bL = z ^ (base.I64_extend_i32_u(e5)<<(uint(a)%64) | base.I64_extend_i32_u(e6))
		e7 = base.I32_rotl(base.I32_wrap_i64(bL), f)
		e8 = am + cf
		e9 = an + cg
		bM = base.I64_extend_i32_u(e8)<<(uint(a)%64) | base.I64_extend_i32_u(e9) ^ (base.I64_extend_i32_u(cb)<<(uint(a)%64) | base.I64_extend_i32_u(cc))
		fa = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bM)>>(uint(a)%64))), c)
		fb = fa + base.I32_wrap_i64(int64(uint64(V)>>(uint(a)%64)))
		fc = base.I32_rotl(base.I32_wrap_i64(bM), c)
		fd = fc + base.I32_wrap_i64(V)
		bN = base.I64_extend_i32_u(fb)<<(uint(a)%64) | base.I64_extend_i32_u(fd) ^ (base.I64_extend_i32_u(am)<<(uint(a)%64) | base.I64_extend_i32_u(an))
		fe = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bN)>>(uint(a)%64))), d)
		ff = fe + e8
		fg = base.I32_rotl(base.I32_wrap_i64(bN), d)
		fh = fg + e9
		bO = base.I64_extend_i32_u(ff)<<(uint(a)%64) | base.I64_extend_i32_u(fh) ^ (base.I64_extend_i32_u(fa)<<(uint(a)%64) | base.I64_extend_i32_u(fc))
		fi = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bO)>>(uint(a)%64))), e)
		fj = fi + fb
		fk = base.I32_rotl(base.I32_wrap_i64(bO), e)
		fl = fk + fd
		bP = base.I64_extend_i32_u(fj)<<(uint(a)%64) | base.I64_extend_i32_u(fl) ^ (base.I64_extend_i32_u(fe)<<(uint(a)%64) | base.I64_extend_i32_u(fg))
		fm = base.I32_rotl(base.I32_wrap_i64(bP), f)
		fn = ak + cd
		fo = al + ce
		bQ = base.I64_extend_i32_u(fn)<<(uint(a)%64) | base.I64_extend_i32_u(fo) ^ (base.I64_extend_i32_u(cG)<<(uint(a)%64) | base.I64_extend_i32_u(cH))
		fp = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bQ)>>(uint(a)%64))), c)
		fq = fp + base.I32_wrap_i64(int64(uint64(U)>>(uint(a)%64)))
		fr = base.I32_rotl(base.I32_wrap_i64(bQ), c)
		fs = fr + base.I32_wrap_i64(U)
		bR = base.I64_extend_i32_u(fq)<<(uint(a)%64) | base.I64_extend_i32_u(fs) ^ (base.I64_extend_i32_u(ak)<<(uint(a)%64) | base.I64_extend_i32_u(al))
		ft = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bR)>>(uint(a)%64))), d)
		fu = ft + fn
		fv = fm + fu
		fw = base.I32_rotl(base.I32_wrap_i64(bR), d)
		fx = fw + fo
		bS = base.I64_extend_i32_u(fu)<<(uint(a)%64) | base.I64_extend_i32_u(fx) ^ (base.I64_extend_i32_u(fp)<<(uint(a)%64) | base.I64_extend_i32_u(fr))
		fy = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bS)>>(uint(a)%64))), e)
		fz = fy + fq
		fA = base.I32_rotl(base.I32_wrap_i64(bS), e)
		fB = fA + fs
		bT = base.I64_extend_i32_u(fz)<<(uint(a)%64) | base.I64_extend_i32_u(fB) ^ (base.I64_extend_i32_u(ft)<<(uint(a)%64) | base.I64_extend_i32_u(fw))
		fC = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bT)>>(uint(a)%64))), f)
		fD = fC + fx
		bU = base.I64_extend_i32_u(fv)<<(uint(a)%64) | base.I64_extend_i32_u(fD) ^ (base.I64_extend_i32_u(fA)<<(uint(a)%64) | base.I64_extend_i32_u(fi))
		fE = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bU)>>(uint(a)%64))), c)
		fF = fE + fj
		fG = base.I32_rotl(base.I32_wrap_i64(bU), c)
		fH = fG + fl
		bV = base.I64_extend_i32_u(fF)<<(uint(a)%64) | base.I64_extend_i32_u(fH) ^ (base.I64_extend_i32_u(fm)<<(uint(a)%64) | base.I64_extend_i32_u(fC))
		fI = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bV)>>(uint(a)%64))), d)
		aM = fI + fv
		fJ = base.I32_rotl(base.I32_wrap_i64(bV), d)
		aN = fJ + fD
		bW = base.I64_extend_i32_u(aM)<<(uint(a)%64) | base.I64_extend_i32_u(aN) ^ (base.I64_extend_i32_u(fE)<<(uint(a)%64) | base.I64_extend_i32_u(fG))
		aO = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bW)>>(uint(a)%64))), e)
		aP = base.I32_rotl(base.I32_wrap_i64(bW), e)
		A = base.I64_extend_i32_u(aO+fF)<<(uint(a)%64) | base.I64_extend_i32_u(aP+fH)
		bX = A ^ (base.I64_extend_i32_u(fI)<<(uint(a)%64) | base.I64_extend_i32_u(fJ))
		fK = base.I32_rotl(base.I32_wrap_i64(bX), f)
		fL = base.I32_rotl(base.I32_wrap_i64(bT), f)
		fM = fL + ff
		fN = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bP)>>(uint(a)%64))), f)
		fO = fN + fh
		bY = base.I64_extend_i32_u(fM)<<(uint(a)%64) | base.I64_extend_i32_u(fO) ^ (base.I64_extend_i32_u(fk)<<(uint(a)%64) | base.I64_extend_i32_u(fy))
		fP = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bY)>>(uint(a)%64))), c)
		fQ = fP + fz
		fR = base.I32_rotl(base.I32_wrap_i64(bY), c)
		fS = fR + fB
		bZ = base.I64_extend_i32_u(fQ)<<(uint(a)%64) | base.I64_extend_i32_u(fS) ^ (base.I64_extend_i32_u(fL)<<(uint(a)%64) | base.I64_extend_i32_u(fN))
		fT = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bZ)>>(uint(a)%64))), d)
		aQ = fT + fM
		fU = base.I32_rotl(base.I32_wrap_i64(bZ), d)
		aR = fU + fO
		b0 = base.I64_extend_i32_u(aQ)<<(uint(a)%64) | base.I64_extend_i32_u(aR) ^ (base.I64_extend_i32_u(fP)<<(uint(a)%64) | base.I64_extend_i32_u(fR))
		aS = base.I32_rotl(base.I32_wrap_i64(int64(uint64(b0)>>(uint(a)%64))), e)
		aT = base.I32_rotl(base.I32_wrap_i64(b0), e)
		B = base.I64_extend_i32_u(aS+fQ)<<(uint(a)%64) | base.I64_extend_i32_u(aT+fS)
		b1 = B ^ (base.I64_extend_i32_u(fT)<<(uint(a)%64) | base.I64_extend_i32_u(fU))
		fV = base.I32_rotl(base.I32_wrap_i64(b1), f)
		fW = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bb)>>(uint(a)%64))), f)
		fX = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bf)>>(uint(a)%64))), f)
		fY = base.I32_rotl(base.I32_wrap_i64(int64(uint64(br)>>(uint(a)%64))), f)
		fZ = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bv)>>(uint(a)%64))), f)
		f0 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bH)>>(uint(a)%64))), f)
		f1 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bL)>>(uint(a)%64))), f)
		f2 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(bX)>>(uint(a)%64))), f)
		f3 = base.I32_rotl(base.I32_wrap_i64(int64(uint64(b1)>>(uint(a)%64))), f)
		f4 = ch + -1
		if f4 != 0 {
			Y = eW
			Q = w
			R = z
			S = x
			cb = aP
			cc = aS
			cd = aM
			ce = aN
			cf = aQ
			cg = aR
			ch = f4
			ci = aJ
			cj = aI
			ck = aF
			cl = aE
			cm = aB
			cn = aA
			co = ax
			cp = aw
			cq = at
			cr = as
			cs = ap
			ct = ao
			T = y
			U = B
			V = A
			W = v
			X = u
			cu = av
			cv = aq
			cw = ar
			cx = au
			cy = aD
			cz = ay
			cA = az
			cB = aC
			cC = aL
			cD = aG
			cE = aH
			cF = aK
			cG = aT
			cH = aO
			Z = f1
			aa = e7
			ab = f0
			ac = d8
			ad = fZ
			ae = ej
			af = fY
			ag = dk
			ah = fX
			ai = dv
			aj = fW
			ak = fK
			al = f3
			am = fV
			an = f2
			continue
		}
		break
		break
	}
	ge = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	gf = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = p + 4
	*(*int32)(unsafe.Add(b, uint32(l1)+252)) = av + n
	*(*int32)(unsafe.Add(b, uint32(l1)+248)) = aq + o
	*(*int32)(unsafe.Add(b, uint32(l1)+244)) = ar + b5
	*(*int32)(unsafe.Add(b, uint32(l1)+240)) = au + b6
	*(*int32)(unsafe.Add(b, uint32(l1)+220)) = dk + j
	*(*int32)(unsafe.Add(b, uint32(l1)+216)) = fX + k
	*(*int32)(unsafe.Add(b, uint32(l1)+212)) = dv + i
	*(*int32)(unsafe.Add(b, uint32(l1)+208)) = fW + h
	G = 1797285236
	*(*int32)(unsafe.Add(b, uint32(l1)+204)) = ao + G
	H = 2036477234
	*(*int32)(unsafe.Add(b, uint32(l1)+200)) = ap + H
	I = 857760878
	*(*int32)(unsafe.Add(b, uint32(l1)+196)) = as + I
	J = 1634760805
	*(*int32)(unsafe.Add(b, uint32(l1)+192)) = at + J
	*(*int32)(unsafe.Add(b, uint32(l1)+188)) = aD + n
	*(*int32)(unsafe.Add(b, uint32(l1)+184)) = ay + o
	*(*int32)(unsafe.Add(b, uint32(l1)+180)) = az + b7
	*(*int32)(unsafe.Add(b, uint32(l1)+176)) = aC + b8
	*(*int32)(unsafe.Add(b, uint32(l1)+156)) = d8 + j
	*(*int32)(unsafe.Add(b, uint32(l1)+152)) = fZ + k
	*(*int32)(unsafe.Add(b, uint32(l1)+148)) = ej + i
	*(*int32)(unsafe.Add(b, uint32(l1)+144)) = fY + h
	*(*int32)(unsafe.Add(b, uint32(l1)+140)) = aw + G
	*(*int32)(unsafe.Add(b, uint32(l1)+136)) = ax + H
	*(*int32)(unsafe.Add(b, uint32(l1)+132)) = aA + I
	*(*int32)(unsafe.Add(b, uint32(l1)+128)) = aB + J
	*(*int32)(unsafe.Add(b, uint32(l1)+124)) = aL + n
	*(*int32)(unsafe.Add(b, uint32(l1)+120)) = aG + o
	*(*int32)(unsafe.Add(b, uint32(l1)+116)) = aH + b9
	*(*int32)(unsafe.Add(b, uint32(l1)+112)) = aK + ca
	*(*int32)(unsafe.Add(b, uint32(l1)+92)) = eW + j
	*(*int32)(unsafe.Add(b, uint32(l1)+88)) = f1 + k
	*(*int32)(unsafe.Add(b, uint32(l1)+84)) = e7 + i
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = f0 + h
	*(*int32)(unsafe.Add(b, uint32(l1)+76)) = aE + G
	*(*int32)(unsafe.Add(b, uint32(l1)+72)) = aF + H
	*(*int32)(unsafe.Add(b, uint32(l1)+68)) = aI + I
	*(*int32)(unsafe.Add(b, uint32(l1)+64)) = aJ + J
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = fK + j
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = f3 + k
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = fV + i
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = f2 + h
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = aM + G
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aN + H
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = aQ + I
	*(*int32)(unsafe.Add(b, uint32(l1))) = aR + J
	K = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+232)) = K + base.I32_wrap_i64(v)
	L = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+224)) = L + base.I32_wrap_i64(u)
	*(*int32)(unsafe.Add(b, uint32(l1)+168)) = K + base.I32_wrap_i64(x)
	*(*int32)(unsafe.Add(b, uint32(l1)+160)) = L + base.I32_wrap_i64(w)
	*(*int32)(unsafe.Add(b, uint32(l1)+104)) = K + base.I32_wrap_i64(z)
	*(*int32)(unsafe.Add(b, uint32(l1)+96)) = L + base.I32_wrap_i64(y)
	gg = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l1)+60)) = gg + aT
	gh = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = gh + aO
	*(*int32)(unsafe.Add(b, uint32(l1)+52)) = gf + aP
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = ge + aS
	*(*int32)(unsafe.Add(b, uint32(l1)+40)) = K + base.I32_wrap_i64(B)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = L + base.I32_wrap_i64(A)
	N = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = 32
	*(*int32)(unsafe.Add(b, uint32(l1)+228)) = N + base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+164)) = N + base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+100)) = N + base.I32_wrap_i64(int64(uint64(y)>>(uint(l)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = N + base.I32_wrap_i64(int64(uint64(A)>>(uint(l)%64)))
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l1)+236)) = O + base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+172)) = O + base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+108)) = O + base.I32_wrap_i64(int64(uint64(z)>>(uint(l)%64)))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = O + base.I32_wrap_i64(int64(uint64(B)>>(uint(l)%64)))
	m.G0 = g + 32
	return
}
func Fn1661(m *base.Module) {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	if d == 3 {
	} else {
		e = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(e)
		Fn1588(m, a+15)
		b = m.M
	}
	m.G0 = a + 16
	return
}
