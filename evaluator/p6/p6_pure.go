package p6

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p5"
	"unsafe"
)

func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var gD, b, ag, cc, a1, cd, ce, W, gE, gF, gG, gH, cf, E, a2, a3 int32
	var cg, a4, a5, gI, f, S, ch, ci, cj, ck, cl, a6, cm, gJ, cn, F int32
	var a7, a8, co, a9, ba, gK, g, T, cp, cq, cr, cs, ct, gL, bb, G int32
	var r, cu, cv, X, ah, cw, cx, cy, gM, bc, cz, cA, cB, cC, gN, bd int32
	var cD, be, cE, bf, cF, cG, cH, cI, cJ, gO, bg, cK, cL, cM, Y, B int32
	var C, ai, cN, cO, cP, cQ, cR, cS, cT, cU, cV, O, cW, cX, cY, cZ int32
	var c0, c1, c2, aj, c3, c4, bh, z, ak, al, am, gP, u, c5, bi, bj int32
	var c6, c7, c8, c9, da, db, dc, dd, de, y, A, df, bk, gQ, dg, v int32
	var an, dh, di, dj, dk, dl, Z, ao, dm, dn, do, gR, dp, bl, dq, dr int32
	var ds, dt, gS, bm, du, bn, dv, bo, dw, dx, dy, dz, dA, gT, bp, dB int32
	var dC, ap, bq, w, aq, dD, dE, dF, dG, dH, aa, ar, dI, dJ, dK, gU int32
	var dL, br, dM, dN, dO, dP, gV, bs, dQ, bt, dR, bu, dS, dT, dU, dV int32
	var dW, gW, bv, dX, dY, bw, as, s, at, dZ, d0, d1, d2, d3, ab, au int32
	var d4, d5, d6, gX, d7, bx, d8, d9, ea, eb, gY, by, ec, bz, ed, bA int32
	var ee, ef, eg, eh, ei, gZ, bB, ej, ek, av, bC, t, aw, el, em, en int32
	var eo, ep, ac, ax, eq, er, es, g0, et, bD, eu, ev, ew, ex, g1, bE int32
	var ey, bF, ez, bG, eA, eB, eC, eD, eE, g2, bH, eF, eG, U, eH, g3 int32
	var eI, eJ, eK, eL, eM, P, eN, eO, eP, eQ, eR, eS, eT, ay, eU, eV int32
	var ad, g4, H, eW, eX, bI, bJ, g5, h, eY, g6, I, eZ, bK, bL, g7 int32
	var i, e0, g8, J, e1, bM, bN, g9, j, e2, bO, bP, ha, k, e3, bQ int32
	var bR, hb, l, e4, bS, bT, hc, n, e5, bU, bV, hd, o, e6, he, K int32
	var az, hf, c, bW, bX, q, e7, e8, e9, fa, fb, Q, fc, fd, fe, ff int32
	var fg, fh, fi, aA, fj, fk, ae, D, aB, bY, bZ, fl, b0, hg, fm, aC int32
	var b1, hh, fn, fo, hi, hj, fp, fq, hk, fr, fs, b2, b3, ft, hl, L int32
	var fu, b4, b5, hm, p, hn, N, aD, aE, ho, d, R, x, fv, fw, aF int32
	var aG, hp, e int32
	var V, fx, fy, aH, fz, fA, fB, hq, fC, aI, fD, hr, fE, fF, fG, fH int64
	var hs, ht, af, aJ, fI, fJ, fK, hu, fL, fM, hv, fN, fO, fP, fQ, hw int64
	var hx, fR, hy, aK, fS, hz, aL, fT, hA, fU, hB, fV, b6, fW, fX, hC int64
	var fY, fZ, b7, f0, hD, aM, f1, hE, aN, f2, hF, f3, hG, f4, b8, f5 int64
	var f6, hH, f7, f8, b9, f9, aO, ga, gb, aP, gc, gd, aQ, ge, aR, gf int64
	var aS, gg, aT, gh, aU, gi, gj, aV, gk, gl, gm, hI, aW, gn, hJ, aX int64
	var gp, hK, gq, hL, gr, ca, gs, gt, hM, gu, gv, cb, gw, aY, gx, gy int64
	var aZ, gz, gA, a0, gB, gC int64
	_, _, _, _, _ = gE, gF, gG, gH, gP
	gD = m.G0
	b = gD - 832
	m.G0 = b
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	if V == 0 {
		goto A
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fx == 0 {
		goto B
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if fy == 0 {
		goto C
	}
	if uint64(V^-1) < uint64(fy) {
		goto D
	}
	if uint64(V) < uint64(fx) {
		goto E
	}
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l1)+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	if uint64(V) < 4294967296 {
		goto F
	}
	cc = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	a1 = 0
	base.MemoryFill(m, b+16, a1, int32(152))
	base.MemoryFill(m, b+180, a1, int32(156))
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cd
	ce = base.I32_wrap_i64(int64(uint64((base.I64_extend_i32_s(ag)-base.I64_clz(V+-1))*1292913986+82746495104) >> 32))
	W = base.I32_extend16_s(ce)
	if ag < a1 {
		goto H
	}
	gE = Fn106(m, b+8, ag)
	a = m.M
I:
	if -1 < W {
		goto J
	}
	gG = Fn139(m, b+8, (0-W)&65535)
	a = m.M
K:
	base.MemoryCopy(m, b+668, b+176, int32(164))
	if uint32(l3) < 10 {
		cm = l3
		goto L
	}
	cf = l3
M:
	E = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if 40 < uint32(E) {
		goto N
	}
	if E == 0 {
		goto g
	}
	a2 = E << 2
	a3 = a2 + -4
	if a3 != 0 {
		goto O
	}
	ck = b + 668 + a2
	fH = 0
P:
	cl = ck + -4
	hs = int64(*(*uint32)(unsafe.Add(a, uint32(cl))))
	ht = base.I64_div_u_s(fH<<32|hs, int64(1000000000))
	*(*uint32)(unsafe.Add(a, uint32(cl))) = uint32(ht)
g:
	a6 = cf + -9
	if 9 < uint32(a6) {
		cf = a6
		goto M
	}
	cm = a6
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(cm<<2)+uint32(_consts[0])))
	cn = gJ << 1
	if cn == 0 {
		goto Q
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if 40 < uint32(F) {
		goto R
	}
	if F != 0 {
		goto S
	}
	bb = 0
T:
	G = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(G) < uint32(bb) {
		goto U
	}
	r = G
V:
	if 40 < uint32(r) {
		goto W
	}
	if r != 0 {
		goto X
	}
	Y = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = Y
	B = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if uint32(B) < uint32(Y) {
		goto Y
	}
	C = B
Z:
	if 41 <= uint32(C) {
		goto aa
	}
	if C == 0 {
		goto b
	}
	ai = C << 2
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(b+664+ai)))
	cO = *(*int32)(unsafe.Add(a, uint32(b+172+ai)))
	if cN != cO {
		goto ac
	}
	cP = ai + -4
	if cP == 0 {
		goto b
	}
	ai = cP
	goto ab
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	m.G0 = b + 832
	return
j:
	if B == 0 {
		ae = 0
		goto k
	}
	e7 = 2
	e8 = B << (uint(e7) % 32)
	e9 = e8 + -4
	fa = int32(uint32(e9)>>(uint(e7)%32)) + 1
	fb = fa & 3
	if 12 <= uint32(e9) {
		goto ad
	}
	fi = b + 176
	gs = 0
ae:
	aA = fi
	gt = gs
	fj = fb << 2
af:
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(aA))))
	gu = hM*5 + gt
	*(*uint32)(unsafe.Add(a, uint32(aA))) = uint32(gu)
	gv = int64(uint64(gu) >> 32)
	fk = fj + -4
	if fk != 0 {
		aA = aA + 4
		gt = gv
		fj = fk
		goto af
	}
	cb = gv
ag:
	if base.B2i32(cb == 0) == 0 {
		goto ah
	}
	ae = B
k:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ae
	if uint32(ae) < uint32(bX) {
		goto ai
	}
	D = ae
aj:
	if 41 <= uint32(D) {
		goto ak
	}
	if D == 0 {
		goto c
	}
	aB = D << 2
al:
	bY = *(*int32)(unsafe.Add(a, uint32(b+4+aB)))
	bZ = *(*int32)(unsafe.Add(a, uint32(b+172+aB)))
	if bY != bZ {
		goto am
	}
	fl = aB + -4
	if fl == 0 {
		goto c
	}
	aB = fl
	goto al
an:
	az = 1073692
	hf = m.G0
	c = hf - 32
	m.G0 = c
	if uint32(l3) < uint32(A) {
		goto ao
	}
	if uint32(l3) < uint32(u) {
		goto ap
	}
	aV = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(A) <= uint32(u) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aV | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	e6 = 40
	he = m.G0
	K = he - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = e6
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = e6
	gj = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = gj | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = gj | base.I64_extend_i32_u(K+12)
	Fn92(m, 1048832, K+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn92(m, 1069347, 53, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	e5 = 0
	bU = 40
	bV = 1069376
	hd = m.G0
	o = hd - 32
	m.G0 = o
	if uint32(bU) < uint32(t) {
		goto au
	}
	aU = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e5) <= uint32(t) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aU | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aU | base.I64_extend_i32_u(o+8)
	Fn92(m, 1048753, o+16, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn92(m, 1069347, 53, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	e4 = 0
	bS = 40
	bT = 1069376
	hc = m.G0
	n = hc - 32
	m.G0 = n
	if uint32(bS) < uint32(s) {
		goto ay
	}
	aT = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e4) <= uint32(s) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aT | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aT | base.I64_extend_i32_u(n+8)
	Fn92(m, 1048753, n+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn92(m, 1069347, 53, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	e3 = 0
	bQ = 40
	bR = 1069376
	hb = m.G0
	l = hb - 32
	m.G0 = l
	if uint32(bQ) < uint32(w) {
		goto aC
	}
	aS = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e3) <= uint32(w) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aS | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aS | base.I64_extend_i32_u(l+8)
	Fn92(m, 1048753, l+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn92(m, 1069347, 53, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	e2 = 0
	bO = 40
	bP = 1069376
	ha = m.G0
	k = ha - 32
	m.G0 = k
	if uint32(bO) < uint32(v) {
		goto aG
	}
	aR = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e2) <= uint32(v) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aR | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aR | base.I64_extend_i32_u(k+8)
	Fn92(m, 1048753, k+16, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	e1 = 0
	bM = 40
	bN = 1069376
	g9 = m.G0
	j = g9 - 32
	m.G0 = j
	if uint32(bM) < uint32(y) {
		goto aJ
	}
	aQ = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e1) <= uint32(y) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aQ | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aQ | base.I64_extend_i32_u(j+8)
	Fn92(m, 1048753, j+16, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	e0 = 40
	g8 = m.G0
	J = g8 - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = e0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = e0
	gd = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = gd | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = gd | base.I64_extend_i32_u(J+12)
	Fn92(m, 1048832, J+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	eZ = 0
	bK = 40
	bL = 1069376
	g7 = m.G0
	i = g7 - 32
	m.G0 = i
	if uint32(bK) < uint32(C) {
		goto aM
	}
	aP = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(eZ) <= uint32(C) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aP | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aP | base.I64_extend_i32_u(i+8)
	Fn92(m, 1048753, i+16, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	eY = 40
	g6 = m.G0
	I = g6 - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = eY
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = eY
	gb = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = gb | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = gb | base.I64_extend_i32_u(I+12)
	Fn92(m, 1048832, I+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eX = 0
	bI = 40
	bJ = 1069376
	g5 = m.G0
	h = g5 - 32
	m.G0 = h
	if uint32(bI) < uint32(r) {
		goto aP
	}
	aO = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(eX) <= uint32(r) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aO | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aO | base.I64_extend_i32_u(h+8)
	Fn92(m, 1048753, h+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn92(m, 1069320, 55, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn92(m, 1073436, 111, 1073708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn92(m, 1073508, 109, 1073724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn92(m, 1073264, 57, 1073612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn92(m, 1073216, 59, 1073596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn92(m, 1073024, 57, 1073580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cc = 1
	goto G
H:
	gF = Fn106(m, b+176, base.I32_extend16_s(0-ag))
	a = m.M
	goto I
J:
	gH = Fn139(m, b+176, ce&32767)
	a = m.M
	goto K
O:
	S = b + 660 + a2
	fA = 0
	ch = (int32(uint32(a3)>>2) + 1) & 2147483646
aR:
	ci = S + 4
	fB = 32
	hq = int64(*(*uint32)(unsafe.Add(a, uint32(ci))))
	fC = fA<<(uint(fB)%64) | hq
	aI = 1000000000
	fD = base.I64_div_u_s(fC, aI)
	*(*uint32)(unsafe.Add(a, uint32(ci))) = uint32(fD)
	hr = int64(*(*uint32)(unsafe.Add(a, uint32(S))))
	fE = (fC-fD*aI)<<(uint(fB)%64) | hr
	fF = base.I64_div_u_s(fE, aI)
	*(*uint32)(unsafe.Add(a, uint32(S))) = uint32(fF)
	fG = fE - fF*aI
	cj = ch + -2
	if cj != 0 {
		S = S + -8
		fA = fG
		ch = cj
		goto aR
	}
	if a3&4 != 0 {
		goto g
	}
	ck = S + 0
	fH = fG
	goto P
N:
	cg = 0
	a4 = 40
	a5 = 1069376
	gI = m.G0
	f = gI - 32
	m.G0 = f
	if uint32(a4) < uint32(E) {
		goto aS
	}
	aH = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cg) <= uint32(E) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aH | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aH | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aH | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aH | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4
	fz = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fz | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fz | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+828))
	bb = gL
	goto T
m:
	ct = cs + -4
	hw = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	hx = base.I64_div_u_s(fQ<<32|hw, af)
	*(*uint32)(unsafe.Add(a, uint32(ct))) = uint32(hx)
	goto l
aU:
	T = a7 + (b + 668) + -8
	fJ = 0
	cp = (int32(uint32(a8)>>2) + 1) & 2147483646
aV:
	cq = T + 4
	fK = 32
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(cq))))
	fL = fJ<<(uint(fK)%64) | hu
	fM = base.I64_div_u_s(fL, af)
	*(*uint32)(unsafe.Add(a, uint32(cq))) = uint32(fM)
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	fN = (fL-fM*af)<<(uint(fK)%64) | hv
	fO = base.I64_div_u_s(fN, af)
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(fO)
	fP = fN - fO*af
	cr = cp + -2
	if cr != 0 {
		T = T + -8
		fJ = fP
		cp = cr
		goto aV
	}
	if a8&4 != 0 {
		goto l
	}
	cs = T + 0
	fQ = fP
	goto m
R:
	co = 0
	a9 = 40
	ba = 1069376
	gK = m.G0
	g = gK - 32
	m.G0 = g
	if uint32(a9) < uint32(F) {
		goto aW
	}
	aJ = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(co) <= uint32(F) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aJ | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aJ | base.I64_extend_i32_u(g+8)
	Fn92(m, 1048753, g+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	af = base.I64_extend_i32_u(cn)
	a7 = F << 2
	a8 = a7 + -4
	if a8 != 0 {
		goto aU
	}
	cs = b + 668 + a7
	fQ = 0
	goto m
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a9
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aJ | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aJ | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a9
	fI = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fI | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fI | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	r = bb
	goto V
X:
	cu = 0
	if r == 1 {
		cF = cu
		cG = cu
		goto aY
	}
	cv = 0
	X = b + 668
	ah = b + 8
	cw = cv
	cx = cv
aZ:
	cy = *(*int32)(unsafe.Add(a, uint32(ah)))
	gM = *(*int32)(unsafe.Add(a, uint32(X)))
	bc = cy + gM
	cz = bc + cw&1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	cA = 4
	cB = X + cA
	cC = *(*int32)(unsafe.Add(a, uint32(ah+cA)))
	gN = *(*int32)(unsafe.Add(a, uint32(cB)))
	bd = cC + gN
	cD = bd + (base.B2i32(uint32(bc) < uint32(cy)) | base.B2i32(uint32(cz) < uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD
	be = base.B2i32(uint32(bd) < uint32(cC)) | base.B2i32(uint32(cD) < uint32(bd))
	cE = 8
	bf = cx + 2
	if r&62 != bf {
		X = X + cE
		ah = ah + cE
		cw = be
		cx = bf
		goto aZ
	}
	if r&1 == 0 {
		cL = be
		goto a0
	}
	cF = be
	cG = bf
aY:
	cH = cG << 2
	cI = b + 668 + cH
	cJ = *(*int32)(unsafe.Add(a, uint32(b+8+cH)))
	gO = *(*int32)(unsafe.Add(a, uint32(cI)))
	bg = cJ + gO
	cK = bg + cF
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK
	cL = base.B2i32(uint32(bg) < uint32(cJ)) | base.B2i32(uint32(cK) < uint32(bg))
a0:
	if cL == 0 {
		Y = r
		goto h
	}
	if r == 40 {
		goto aO
	}
	cM = 1
	*(*int32)(unsafe.Add(a, uint32(b+668+r<<2))) = cM
	Y = r + cM
	goto h
Y:
	C = Y
	goto Z
d:
	al = base.I32_extend16_s(z)
	am = base.I32_extend16_s(l4)
	gP = base.B2i32(al < am)
	if al < am {
		goto a1
	}
	if uint32(al-am) < uint32(l3) {
		goto a2
	}
	u = l3
a3:
	if u != 0 {
		goto a4
	}
a1:
	bW = 1
	bX = ak
	q = 0
	goto j
b:
	z = W + 1
	ak = G
	goto d
ac:
	if uint32(cO) <= uint32(cN) {
		goto b
	}
	if G == 0 {
		cQ = 0
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
		z = W
		ak = cQ
		goto d
	}
	cR = 2
	cS = G << (uint(cR) % 32)
	cT = cS + -4
	cU = int32(uint32(cT)>>(uint(cR)%32)) + 1
	cV = cU & 3
	if 12 <= uint32(cT) {
		goto a5
	}
	c2 = b + 8
	fW = 0
a6:
	aj = c2
	fX = fW
	c3 = cV << 2
a7:
	hC = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	fY = hC*10 + fX
	*(*uint32)(unsafe.Add(a, uint32(aj))) = uint32(fY)
	fZ = int64(uint64(fY) >> 32)
	c4 = c3 + -4
	if c4 != 0 {
		aj = aj + 4
		fX = fZ
		c3 = c4
		goto a7
	}
	b7 = fZ
a8:
	if b7 == 0 {
		bh = G
		goto a9
	}
	if G == 40 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+cS))) = base.I32_wrap_i64(b7)
	bh = G + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bh
	z = W
	ak = bh
	goto d
a5:
	O = b + 8
	fR = 0
	cW = cU & 2147483644
ba:
	hy = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	aK = 10
	fS = hy*aK + fR
	*(*uint32)(unsafe.Add(a, uint32(O))) = uint32(fS)
	cX = O + 4
	hz = int64(*(*uint32)(unsafe.Add(a, uint32(cX))))
	aL = 32
	fT = hz*aK + int64(uint64(fS)>>(uint(aL)%64))
	*(*uint32)(unsafe.Add(a, uint32(cX))) = uint32(fT)
	cY = O + 8
	hA = int64(*(*uint32)(unsafe.Add(a, uint32(cY))))
	fU = hA*aK + int64(uint64(fT)>>(uint(aL)%64))
	*(*uint32)(unsafe.Add(a, uint32(cY))) = uint32(fU)
	cZ = O + 12
	hB = int64(*(*uint32)(unsafe.Add(a, uint32(cZ))))
	fV = hB*aK + int64(uint64(fU)>>(uint(aL)%64))
	*(*uint32)(unsafe.Add(a, uint32(cZ))) = uint32(fV)
	b6 = int64(uint64(fV) >> (uint(aL) % 64))
	c0 = O + 16
	c1 = cW + -4
	if c1 != 0 {
		O = c0
		fR = b6
		cW = c1
		goto ba
	}
	if cV == 0 {
		b7 = b6
		goto a8
	}
	c2 = c0
	fW = b6
	goto a6
a4:
	c5 = b + 340
	bi = b + 176
	bj = 164
	base.MemoryCopy(m, c5, bi, bj)
	c6 = Fn106(m, c5, 1)
	a = m.M
	c7 = b + 504
	base.MemoryCopy(m, c7, bi, bj)
	c8 = Fn106(m, c7, 2)
	a = m.M
	c9 = b + 668
	base.MemoryCopy(m, c9, bi, bj)
	da = b + 4
	db = Fn106(m, c9, 3)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(c6)+160))
	dd = *(*int32)(unsafe.Add(a, uint32(c8)+160))
	de = *(*int32)(unsafe.Add(a, uint32(db)+160))
	y = ak
	A = 0
bb:
	if 41 <= uint32(y) {
		goto aI
	}
	if y == 0 {
		goto n
	}
	df = A + 1
	bk = 0
bc:
	gQ = *(*int32)(unsafe.Add(a, uint32(b+8+bk)))
	if gQ != 0 {
		goto bd
	}
	dg = bk + 4
	if y<<2 == dg {
		goto n
	}
	bk = dg
	goto bc
a2:
	u = base.I32_extend16_s(z - l4)
	goto a3
n:
	if uint32(l3) < uint32(u) {
		goto an
	}
	if u == A {
		goto o
	}
	eW = u - A
	if eW == 0 {
		goto o
	}
	base.MemoryFill(m, l2+A, int32(48), eW)
o:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto i
be:
	g4 = m.G0
	H = g4 - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l3
	f9 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = f9 | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = f9 | base.I64_extend_i32_u(H+12)
	Fn92(m, 1048832, H+16, 1073676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bW = 0
	bX = ad
	q = u
	goto j
bd:
	if uint32(de) < uint32(y) {
		goto bg
	}
	v = de
bh:
	if 41 <= uint32(v) {
		goto aF
	}
	an = v << 2
bi:
	dh = *(*int32)(unsafe.Add(a, uint32(b+8+an+-4)))
	di = *(*int32)(unsafe.Add(a, uint32(b+664+an)))
	if dh != di {
		goto bj
	}
	dj = an + -4
	if dj == 0 {
		goto p
	}
	an = dj
	goto bi
bg:
	v = y
	goto bh
q:
	if uint32(dd) < uint32(ap) {
		goto bk
	}
	w = dd
bl:
	if 41 <= uint32(w) {
		goto aB
	}
	aq = w << 2
bm:
	dD = *(*int32)(unsafe.Add(a, uint32(b+8+aq+-4)))
	dE = *(*int32)(unsafe.Add(a, uint32(b+500+aq)))
	if dD != dE {
		goto bn
	}
	dF = aq + -4
	if dF == 0 {
		goto r
	}
	aq = dF
	goto bm
p:
	dk = 1
	if v == dk {
		dw = dk
		dx = 0
		goto bo
	}
	dl = 1
	Z = b + 8
	ao = b + 668
	dm = dl
	dn = 0
bp:
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	gR = *(*int32)(unsafe.Add(a, uint32(ao)))
	dp = -1
	bl = do + (gR ^ dp)
	dq = bl + dm&1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dq
	dr = 4
	ds = Z + dr
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	gS = *(*int32)(unsafe.Add(a, uint32(ao+dr)))
	bm = dt + (gS ^ dp)
	du = bm + (base.B2i32(uint32(bl) < uint32(do)) | base.B2i32(uint32(dq) < uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du
	bn = base.B2i32(uint32(bm) < uint32(dt)) | base.B2i32(uint32(du) < uint32(bm))
	dv = 8
	bo = dn + 2
	if v&62 != bo {
		Z = Z + dv
		ao = ao + dv
		dm = bn
		dn = bo
		goto bp
	}
	if v&dl == 0 {
		dC = bn
		goto bq
	}
	dw = bn
	dx = bo
bo:
	dy = dx << 2
	dz = b + 8 + dy
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	gT = *(*int32)(unsafe.Add(a, uint32(db+dy)))
	bp = dA + (gT ^ -1)
	dB = bp + dw
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB
	dC = base.B2i32(uint32(bp) < uint32(dA)) | base.B2i32(uint32(dB) < uint32(bp))
bq:
	if dC == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	ap = v
	bq = 8
	goto q
bj:
	if uint32(dh) < uint32(di) {
		ap = y
		bq = 0
		goto q
	}
	goto p
bk:
	w = ap
	goto bl
s:
	if uint32(dc) < uint32(as) {
		goto br
	}
	s = dc
bs:
	if 41 <= uint32(s) {
		goto ax
	}
	if s == 0 {
		goto e
	}
	at = s << 2
bt:
	dZ = *(*int32)(unsafe.Add(a, uint32(da+at)))
	d0 = *(*int32)(unsafe.Add(a, uint32(b+336+at)))
	if dZ != d0 {
		goto bu
	}
	d1 = at + -4
	if d1 == 0 {
		goto e
	}
	at = d1
	goto bt
r:
	dG = 1
	if w == dG {
		dS = dG
		dT = 0
		goto bv
	}
	dH = 1
	aa = b + 8
	ar = b + 504
	dI = dH
	dJ = 0
bw:
	dK = *(*int32)(unsafe.Add(a, uint32(aa)))
	gU = *(*int32)(unsafe.Add(a, uint32(ar)))
	dL = -1
	br = dK + (gU ^ dL)
	dM = br + dI&1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM
	dN = 4
	dO = aa + dN
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	gV = *(*int32)(unsafe.Add(a, uint32(ar+dN)))
	bs = dP + (gV ^ dL)
	dQ = bs + (base.B2i32(uint32(br) < uint32(dK)) | base.B2i32(uint32(dM) < uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ
	bt = base.B2i32(uint32(bs) < uint32(dP)) | base.B2i32(uint32(dQ) < uint32(bs))
	dR = 8
	bu = dJ + 2
	if w&62 != bu {
		aa = aa + dR
		ar = ar + dR
		dI = bt
		dJ = bu
		goto bw
	}
	if w&dH == 0 {
		dY = bt
		goto bx
	}
	dS = bt
	dT = bu
bv:
	dU = dT << 2
	dV = b + 8 + dU
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	gW = *(*int32)(unsafe.Add(a, uint32(c8+dU)))
	bv = dW + (gW ^ -1)
	dX = bv + dS
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX
	dY = base.B2i32(uint32(bv) < uint32(dW)) | base.B2i32(uint32(dX) < uint32(bv))
bx:
	if dY == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	bw = bq | 4
	as = w
	goto s
bn:
	if uint32(dE) <= uint32(dD) {
		goto r
	}
	bw = bq
	as = ap
	goto s
br:
	s = as
	goto bs
t:
	if uint32(B) < uint32(av) {
		goto by
	}
	t = B
bz:
	if 41 <= uint32(t) {
		goto at
	}
	if t == 0 {
		goto f
	}
	aw = t << 2
bA:
	el = *(*int32)(unsafe.Add(a, uint32(da+aw)))
	em = *(*int32)(unsafe.Add(a, uint32(b+172+aw)))
	if el != em {
		goto bB
	}
	en = aw + -4
	if en == 0 {
		goto f
	}
	aw = en
	goto bA
e:
	if s == 0 {
		goto bC
	}
	d2 = 1
	if s == d2 {
		ee = d2
		ef = 0
		goto bD
	}
	d3 = 1
	ab = b + 8
	au = b + 340
	d4 = d3
	d5 = 0
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	gX = *(*int32)(unsafe.Add(a, uint32(au)))
	d7 = -1
	bx = d6 + (gX ^ d7)
	d8 = bx + d4&1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d8
	d9 = 4
	ea = ab + d9
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	gY = *(*int32)(unsafe.Add(a, uint32(au+d9)))
	by = eb + (gY ^ d7)
	ec = by + (base.B2i32(uint32(bx) < uint32(d6)) | base.B2i32(uint32(d8) < uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec
	bz = base.B2i32(uint32(by) < uint32(eb)) | base.B2i32(uint32(ec) < uint32(by))
	ed = 8
	bA = d5 + 2
	if s&62 != bA {
		ab = ab + ed
		au = au + ed
		d4 = bz
		d5 = bA
		goto bE
	}
	if s&d3 == 0 {
		ek = bz
		goto bF
	}
	ee = bz
	ef = bA
bD:
	eg = ef << 2
	eh = b + 8 + eg
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	gZ = *(*int32)(unsafe.Add(a, uint32(c6+eg)))
	bB = ei + (gZ ^ -1)
	ej = bB + ee
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej
	ek = base.B2i32(uint32(bB) < uint32(ei)) | base.B2i32(uint32(ej) < uint32(bB))
bF:
	if ek == 0 {
		goto aw
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	av = s
	bC = bw + 2
	goto t
bu:
	if uint32(d0) <= uint32(dZ) {
		goto e
	}
	av = as
	bC = bw
	goto t
by:
	t = av
	goto bz
u:
	if A == l3 {
		goto be
	}
	g3 = eH + 48
	*(*uint8)(unsafe.Add(a, uint32(l2+A))) = uint8(g3)
	if U != 0 {
		goto bG
	}
	ad = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	if df != u {
		y = ad
		A = df
		goto bb
	}
	goto bf
f:
	if t == 0 {
		goto bH
	}
	eo = 1
	if t == eo {
		eA = eo
		eB = 0
		goto bI
	}
	ep = 1
	ac = b + 8
	ax = b + 176
	eq = ep
	er = 0
bJ:
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	g0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	et = -1
	bD = es + (g0 ^ et)
	eu = bD + eq&1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	ev = 4
	ew = ac + ev
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	g1 = *(*int32)(unsafe.Add(a, uint32(ax+ev)))
	bE = ex + (g1 ^ et)
	ey = bE + (base.B2i32(uint32(bD) < uint32(es)) | base.B2i32(uint32(eu) < uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey
	bF = base.B2i32(uint32(bE) < uint32(ex)) | base.B2i32(uint32(ey) < uint32(bE))
	ez = 8
	bG = er + 2
	if t&62 != bG {
		ac = ac + ez
		ax = ax + ez
		eq = bF
		er = bG
		goto bJ
	}
	if t&ep == 0 {
		eG = bF
		goto bK
	}
	eA = bF
	eB = bG
bI:
	eC = eB << 2
	eD = b + 8 + eC
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	g2 = *(*int32)(unsafe.Add(a, uint32(b+176+eC)))
	bH = eE + (g2 ^ -1)
	eF = bH + eA
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF
	eG = base.B2i32(uint32(bH) < uint32(eE)) | base.B2i32(uint32(eF) < uint32(bH))
bK:
	if eG == 0 {
		goto as
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	U = t
	eH = bC + 1
	goto u
bB:
	if uint32(em) <= uint32(el) {
		goto f
	}
	U = av
	eH = bC
	goto u
bG:
	eI = 2
	eJ = U << (uint(eI) % 32)
	eK = eJ + -4
	eL = int32(uint32(eK)>>(uint(eI)%32)) + 1
	eM = eL & 3
	if 12 <= uint32(eK) {
		goto bL
	}
	eT = b + 8
	f5 = 0
bM:
	ay = eT
	f6 = f5
	eU = eM << 2
bN:
	hH = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	f7 = hH*10 + f6
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(f7)
	f8 = int64(uint64(f7) >> 32)
	eV = eU + -4
	if eV != 0 {
		ay = ay + 4
		f6 = f8
		eU = eV
		goto bN
	}
	b9 = f8
bO:
	if b9 == 0 {
		ad = U
		goto v
	}
	if U == 40 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+eJ))) = base.I32_wrap_i64(b9)
	ad = U + 1
	goto v
bL:
	P = b + 8
	f0 = 0
	eN = eL & 2147483644
bP:
	hD = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	aM = 10
	f1 = hD*aM + f0
	*(*uint32)(unsafe.Add(a, uint32(P))) = uint32(f1)
	eO = P + 4
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(eO))))
	aN = 32
	f2 = hE*aM + int64(uint64(f1)>>(uint(aN)%64))
	*(*uint32)(unsafe.Add(a, uint32(eO))) = uint32(f2)
	eP = P + 8
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(eP))))
	f3 = hF*aM + int64(uint64(f2)>>(uint(aN)%64))
	*(*uint32)(unsafe.Add(a, uint32(eP))) = uint32(f3)
	eQ = P + 12
	hG = int64(*(*uint32)(unsafe.Add(a, uint32(eQ))))
	f4 = hG*aM + int64(uint64(f3)>>(uint(aN)%64))
	*(*uint32)(unsafe.Add(a, uint32(eQ))) = uint32(f4)
	b8 = int64(uint64(f4) >> (uint(aN) % 64))
	eR = P + 16
	eS = eN + -4
	if eS != 0 {
		P = eR
		f0 = b8
		eN = eS
		goto bP
	}
	if eM == 0 {
		b9 = b8
		goto bO
	}
	eT = eR
	f5 = b8
	goto bM
aQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bI
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aO | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aO | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bI
	ga = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ga | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ga | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bK
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aP | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aP | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bK
	gc = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = gc | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = gc | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bM
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aQ | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aQ | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049228, j+16, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bM
	ge = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ge | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ge | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049228, j+16, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aR | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aR | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049228, k+16, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bO
	gf = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gf | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gf | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049228, k+16, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aS | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aS | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049228, l+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bQ
	gg = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gg | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gg | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049228, l+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bS
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aT | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aT | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049228, n+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bS
	gh = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gh | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gh | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049228, n+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bU
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aU | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aU | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049228, o+16, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bU
	gi = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gi | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gi | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049228, o+16, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aV | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	gl = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gl | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gl | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	gk = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gk | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gk | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	aF = 0
	aG = 1073660
	hp = m.G0
	e = hp - 32
	m.G0 = e
	if uint32(l3) < uint32(aF) {
		goto bR
	}
	if uint32(l3) < uint32(x) {
		goto bS
	}
	a0 = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aF) <= uint32(x) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a0 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a0 | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fv
	goto i
a:
	if uint32(l3) < uint32(x) {
		goto bQ
	}
	fv = x
	fw = R
	goto w
bU:
	aD = 0
	aE = 1073644
	ho = m.G0
	d = ho - 32
	m.G0 = d
	if uint32(l3) < uint32(aD) {
		goto bV
	}
	if uint32(l3) < uint32(q) {
		goto bW
	}
	aZ = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aD) <= uint32(q) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aZ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aZ | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	hn = m.G0
	N = hn - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b0
	gy = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = gy | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gy | base.I64_extend_i32_u(N+12)
	Fn92(m, 1048832, N+16, 1073628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fu = 0
	b4 = 40
	b5 = 1069376
	hm = m.G0
	p = hm - 32
	m.G0 = p
	if uint32(b4) < uint32(D) {
		goto bZ
	}
	aY = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(fu) <= uint32(D) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fu
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aY | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aY | base.I64_extend_i32_u(p+8)
	Fn92(m, 1048753, p+16, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	ft = 40
	hl = m.G0
	L = hl - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ft
	gw = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = gw | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = gw | base.I64_extend_i32_u(L+12)
	Fn92(m, 1048832, L+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Q = b + 176
	gm = 0
	fc = fa & 2147483644
b2:
	hI = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	aW = 5
	gn = hI*aW + gm
	*(*uint32)(unsafe.Add(a, uint32(Q))) = uint32(gn)
	fd = Q + 4
	hJ = int64(*(*uint32)(unsafe.Add(a, uint32(fd))))
	aX = 32
	gp = hJ*aW + int64(uint64(gn)>>(uint(aX)%64))
	*(*uint32)(unsafe.Add(a, uint32(fd))) = uint32(gp)
	fe = Q + 8
	hK = int64(*(*uint32)(unsafe.Add(a, uint32(fe))))
	gq = hK*aW + int64(uint64(gp)>>(uint(aX)%64))
	*(*uint32)(unsafe.Add(a, uint32(fe))) = uint32(gq)
	ff = Q + 12
	hL = int64(*(*uint32)(unsafe.Add(a, uint32(ff))))
	gr = hL*aW + int64(uint64(gq)>>(uint(aX)%64))
	*(*uint32)(unsafe.Add(a, uint32(ff))) = uint32(gr)
	ca = int64(uint64(gr) >> (uint(aX) % 64))
	fg = Q + 16
	fh = fc + -4
	if fh != 0 {
		Q = fg
		gm = ca
		fc = fh
		goto b2
	}
	if fb == 0 {
		cb = ca
		goto ag
	}
	fi = fg
	gs = ca
	goto ae
ah:
	if B == 40 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b+176+e8))) = base.I32_wrap_i64(cb)
	ae = B + 1
	goto k
ai:
	D = bX
	goto aj
x:
	if uint32(l3) < uint32(q) {
		goto bU
	}
	fm = l2 + q
	if q == 0 {
		goto y
	}
	aC = 0
b3:
	b1 = fm + aC
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(b1+-1))))
	if hh != 57 {
		goto b4
	}
	fn = aC + -1
	if q+fn == 0 {
		goto y
	}
	aC = fn
	goto b3
c:
	if bW != 0 {
		fv = 0
		fw = z
		goto w
	}
	b0 = q + -1
	if uint32(l3) <= uint32(b0) {
		goto bY
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l2+b0))))
	if hg&1 == 0 {
		R = z
		x = q
		goto a
	}
	goto x
am:
	switch (base.B2i32(uint32(bZ) < uint32(bY)) - base.B2i32(uint32(bY) < uint32(bZ))) & 255 {
	case 0:
		goto c
	case 1:
		goto x
	default:
		R = z
		x = q
		goto a
	}
y:
	if bW != 0 {
		b2 = 49
		goto z
	}
	hk = 49
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(hk)
	fr = 48
	fs = q + -1
	if fs == 0 {
		b2 = fr
		goto z
	}
	base.MemoryFill(m, l2+1, int32(48), fs)
	b2 = fr
z:
	b3 = z + 1
	if al < am {
		R = b3
		x = q
		goto a
	}
	if uint32(l3) <= uint32(q) {
		R = b3
		x = q
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(fm))) = uint8(b2)
	R = b3
	x = q + 1
	goto a
b4:
	fo = b1 + -1
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	hj = hi + 1
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(hj)
	fp = 0
	fq = fp - aC
	if fq == fp {
		R = z
		x = q
		goto a
	}
	base.MemoryFill(m, b1, int32(48), fq)
	R = z
	x = q
	goto a
b0:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b4
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aY | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aY | base.I64_extend_i32_u(p+8)
	Fn92(m, 1049228, p+16, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b4
	gx = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gx | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gx | base.I64_extend_i32_u(p+8)
	Fn92(m, 1049228, p+16, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aZ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aZ | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	gA = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gA | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	gz = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gz | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gz | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a0 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a0 | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	gC = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gC | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gC | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	gB = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gB | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049171, e+16, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dJ, b, g, dK, dL, o, dM, dN, bn, as, bo, at, p, dO, q, dP int32
	var bp, dQ, dR, bq, dS, br, au, h, ad, ae, bs, bt, dT, av, aw, dU int32
	var bu, bv, bw, j, k, bx, dV, by, bz, dW, bA, bB, dX, bC, bD, dY int32
	var bE, bF, dZ, bG, bH, ax, bI, bJ, ay, d0, bK, bL, bM, d1, bN, d2 int32
	var af, t, bO, az, aA, bP, bQ, aB, d3, bR, bS, d4, bT, aC, d5, bU int32
	var d6, bV, ag, d7, bW, bX, bY, c, d8, L, d9, bZ, ea, N, aD, b0 int32
	var b1, b2, aE, b3, eb, b4, aF, b5, b6, aG, aH, ec, ed, b7, ee, ef int32
	var b8, b9, ca, aI, cb, cc, eg, aJ, cd, d, eh, O, ei, ce, ej, P int32
	var aK, cf, cg, ch, aL, ci, ek, cj, aM, ck, cl, aN, aO, el, em, cm int32
	var en, eo, cn, co, cp, aP, cq, cr, ep, Q, aQ, cs, eq, ct, er, cu int32
	var es, et, aR, eu, R, cv, cw, cx, ev, x, aS, ew, ex, u, ey, ez int32
	var eA, eB, eC, eD, ah, aT, eE, y, eF, aU, aV, ai, z, cy, cz, aW int32
	var eG, eH, n, cA, cB, aX, cC, aY, cD, aZ, S, a0, a1, aj, eI, cE int32
	var cF, eJ, cG, A, a2, cH, eK, eL, cI, ak, eM, cJ, eN, cK, eO, al int32
	var B, a3, cL, a4, cM, T, eP, cN, eQ, cO, cP, a5, eR, cQ, cR, eS int32
	var cS, cT, eT, cU, cV, eU, am, a6, v, cW, U, cX, eV, eW, eX, eY int32
	var r, eZ, a7, e0, V, cY, e1, cZ, C, a8, e2, W, c0, e3, c1, D int32
	var e4, c2, E, e5, c3, F, e6, c4, G, X, e7, a9, e8, c5, e9, c6 int32
	var fa, c7, an, c8, fb, c9, fc, da, fd, db, dc, H, fe, dd, de, df int32
	var dg, ff, dh, I, fg, fh, ao, di, ba, fi, dj, dk, fj, ap, dl, bb int32
	var fk, dm, l, dn, J, fl, Y, bc, fm, bd, be, fn, Z, bf, aa, ab int32
	var w, fo, bg, do, fp, fq, dp, aq, fr, dq, fs, dr, ft, ar, K, bh int32
	var ds, bi, dt, ac, fu, du, fv, dv, dw, bj, fw, dx, dy, fx, dz, dA int32
	var fy, dB, i, e, f, fz, s, fA int32
	var fB, fC, fD, fE, dC, dD, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, dE, dF, bk, fT, fU, dG, fV, fW, bl, bm, dH, fX int64
	var fY, fZ, f0, f1, f2, dI int64
	dJ = m.G0
	b = dJ - 144
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch g & 7 {
	default:
	case 1, 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	switch dK {
	default:
	case 3:
		goto W
	case 10:
		goto X
	case 11:
		goto Y
	case 12:
		goto Z
	case 13:
		goto aa
	}
T:
	dL = m.G0
	o = dL - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1082292
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(dM)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1082304
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn34(m, 4, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fz = m.G0
	s = fz - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1094940
	fA = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(fA)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1094976
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn1631(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 144
	return
b:
	e = i
	f = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn248(m, b+104, cw)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fo == 0 {
		goto ad
	}
	if ab == 0 {
		i = w
		goto b
	}
	Fn1868(m, aa)
	a = m.M
	i = w
	goto b
ae:
	J = l << 2
	fl = m.G0
	Y = fl - 16
	m.G0 = Y
	if 4 <= uint32(J) {
		goto af
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bc
	fm = Fn1872(m, Y+12, 4, J)
	a = m.M
	if fm != 0 {
		Z = bc
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bd == 0 {
		Z = bc
		goto h
	}
	if uint32(z) < uint32(J) {
		goto ag
	}
	be = J
ah:
	if be == 0 {
		goto ai
	}
	base.MemoryCopy(m, bd, n, be)
ai:
	Fn1867(m, n)
	a = m.M
	Z = bd
h:
	m.G0 = Y + 16
	if Z == 0 {
		goto ab
	}
	bf = l
	aa = Z
	ab = l
	goto g
o:
	dn = 0
	bf = dn
	aa = 4
	ab = dn
	goto g
e:
	if uint32(int32(uint32(ai)>>5)) <= uint32(l) {
		bf = l
		aa = n
		ab = cA
		goto g
	}
	if uint32(cA) < uint32(l) {
		goto ac
	}
	if l != 0 {
		goto ae
	}
	Fn1868(m, n)
	a = m.M
	goto o
p:
	Fn254(m, b+64, cV)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	de = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if de == -1 {
		dk = dd
		goto q
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 48
	Fn255(m, b+16, b+104)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dg == 0 {
		dk = df
		goto q
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dh = b + 52
	I = Fn1864(m, 56)
	a = m.M
	if I != 0 {
		goto aj
	}
	Fn34(m, 8, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if X&7 != 0 {
		c7 = X
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if e7 != 13 {
		goto ak
	}
	Fn248(m, b+104, U)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e8 != 0 {
		i = a9
		goto b
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if a9 == 0 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
am:
	dc = b + 64
	H = Fn1864(m, 56)
	a = m.M
	if H != 0 {
		goto an
	}
	Fn34(m, 8, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn1632(m, 56, 8)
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
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn34(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn92(m, 1082144, 73, 1082180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	e6 = m.G0
	c4 = 16
	G = e6 - c4
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(G))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(c4)<<32 | base.I64_extend_i32_u(G)
	Fn92(m, 1050220, G+8, 1082128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	e5 = m.G0
	c3 = 16
	F = e5 - c3
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 49
	*(*int32)(unsafe.Add(a, uint32(F))) = 1082060
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(c3)<<32 | base.I64_extend_i32_u(F)
	Fn92(m, 1050220, F+8, 1082112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	e4 = m.G0
	c2 = 16
	E = e4 - c2
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(E))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(c2)<<32 | base.I64_extend_i32_u(E)
	Fn92(m, 1050220, E+8, 1082044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if a8 == e2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a8 + 8
	bm = *(*int64)(unsafe.Add(a, uint32(a8)))
	if uint64(bm+268435456) < 536870912 {
		goto aA
	}
	W = Fn1865(m, 56)
	a = m.M
	if W == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = bm
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(W))) = 4294967297
	e = W + 8
	f = c0
	goto a
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if a7 == e0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a7 + 8
	bl = *(*int64)(unsafe.Add(a, uint32(a7)))
	if uint64(bl+-9223372036586340352) < 536870912 {
		goto aC
	}
	V = Fn1865(m, 56)
	a = m.M
	if V == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = bl ^ int64(-9223372036854775807-1)
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(V))) = 4294967297
	e = V + 8
	f = cY
	goto a
aa:
	cV = g + 4
	Fn252(m, b+104, cV)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eU != 0 {
		goto v
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if fV != 0 {
		goto aD
	}
	am = Fn1865(m, 524)
	a = m.M
	if am == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = 4294967297
	a6 = Fn1865(m, 8)
	a = m.M
	if a6 == 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(a6))) = 4294967297
	v = Fn1865(m, 56)
	a = m.M
	if v == 0 {
		goto aq
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	e = v + 8
	f = cW
	goto a
Z:
	cw = g + 4
	cx = 0
	ev = m.G0
	x = ev - 16
	m.G0 = x
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aS&7 != 0 {
		ah = cx
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ew != 12 {
		ah = cx
		goto i
	}
	Fn252(m, x, aS+4)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if ex != 1 {
		goto aE
	}
	u = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(u)))
	if ey == 0 {
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn1867(m, ez)
	a = m.M
aF:
	eA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if eA == 0 {
		goto aG
	}
	eB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Fn1867(m, eB)
	a = m.M
aG:
	eC = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if eC == 0 {
		goto aH
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Fn1867(m, eD)
	a = m.M
aH:
	Fn1867(m, u)
	a = m.M
	ah = 0
i:
	m.G0 = x + 16
	if ah != 0 {
		goto aI
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aT == eE {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aT + 8
	fU = *(*int64)(unsafe.Add(a, uint32(aT)))
	Fn248(m, b+104, cw)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eF == 0 {
		goto aK
	}
	e = y
	f = 1
	goto a
X:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aR == eu {
		goto aw
	}
	fS = *(*int64)(unsafe.Add(a, uint32(g)+16))
	dE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aR + 8
	dF = *(*int64)(unsafe.Add(a, uint32(aR)))
	if fS-dE < dF {
		goto av
	}
	bk = dF + dE
	if uint64(bk+268435456) < 536870912 {
		goto aL
	}
	R = Fn1865(m, 56)
	a = m.M
	if R == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = bk
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(R))) = 4294967297
	e = R + 8
	f = cv
	goto a
W:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aC == d5 {
		goto ax
	}
	bU = 8
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aC + bU
	fR = *(*int64)(unsafe.Add(a, uint32(aC)))
	d6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bV = *(*int32)(unsafe.Add(a, uint32(g+bU)))
	ag = Fn1865(m, 56)
	a = m.M
	if ag == 0 {
		goto ay
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bV)+392))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV + 8
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 7
	bX = base.I32_wrap_i64(fR)
	if bX == bW {
		goto aM
	}
	bY = bX
aN:
	c = b + 104
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = d8
aO:
	if L == 0 {
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L == d9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L + 4
	cc = L
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eg + -1
	aJ = cc
x:
	if aJ == 0 {
		goto u
	}
	cd = bY + -1
	if cd != 0 {
		bY = cd
		goto aN
	}
aM:
	d = b + 104
	eh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = eh
aR:
	if O == 0 {
		goto y
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if O == ei {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O + 4
	cr = O
aT:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ep + -1
	Q = cr
z:
	if Q == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aQ&7 != 0 {
		cu = aQ
		goto aU
	}
	cs = aQ + -8
	eq = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = eq + 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct == 0 {
		goto f
	}
	er = *(*int32)(unsafe.Add(a, uint32(Q)))
	cu = er
aU:
	es = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if es != 0 {
		et = *(*int32)(unsafe.Add(a, uint32(b)+108))
		Fn1868(m, et)
		a = m.M
	}
	e = cu
	f = 0
	goto a
Y:
	dN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	if bn == as {
		goto A
	}
	bo = bn << 2
	at = dN
aV:
	Fn241(m, b+8, at, l2)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dO != 1 {
		goto aW
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fE
	dC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dC
	switch base.I32_wrap_i64(dC) {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	k = b + 64 | 4
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	dV = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if by != 0 {
		goto aZ
	}
	Fn245(m, k)
	a = m.M
aZ:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	if bA != 0 {
		goto a0
	}
	Fn245(m, k+4)
	a = m.M
a0:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	if bC != 0 {
		goto a1
	}
	Fn338(m, k+8)
	a = m.M
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		goto a2
	}
	Fn245(m, k+12)
	a = m.M
a2:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG != 0 {
		goto a3
	}
	Fn245(m, k+16)
	a = m.M
a3:
	i = p
	goto b
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		i = p
		goto b
	}
	d2 = m.G0
	af = d2 - 16
	m.G0 = af
	t = *(*int32)(unsafe.Add(a, uint32(b+64|4)))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+268))
	az = *(*int32)(unsafe.Add(a, uint32(t)+264))
	if bO == az {
		goto a4
	}
	aA = t + az<<2 + 8
	bP = bO - az
a5:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bQ&7 != 0 {
		goto B
	}
	aB = bQ + -8
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	bR = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aB
	if bR != 0 {
		goto B
	}
	Fn244(m, af+12)
	a = m.M
B:
	bS = bP + -1
	if bS != 0 {
		aA = aA + 4
		bP = bS
		goto a5
	}
a4:
	if t == -1 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bT = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bT
	if bT != 0 {
		goto C
	}
	Fn1867(m, t)
	a = m.M
C:
	m.G0 = af + 16
	i = p
	goto b
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH == 0 {
		i = p
		goto b
	}
	ax = b + 76
	bI = bH
a6:
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bJ&7 != 0 {
		goto D
	}
	ay = bJ + -8
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	bK = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if bK != 0 {
		goto D
	}
	Fn244(m, b+104)
	a = m.M
D:
	bL = bI + -1
	if bL != 0 {
		ax = ax + 4
		bI = bL
		goto a6
	}
	i = p
	goto b
A:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	fF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fI
	bv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bw = base.I32_wrap_i64(dD)
	if bw == -1 {
		i = bv
		goto b
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fM
	j = Fn1865(m, 56)
	a = m.M
	if j == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	fN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = fQ
	e = j + 8
	f = 0
	goto a
aW:
	q = b + 104
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	switch dP {
	default:
	case 1:
		goto a7
	case 2:
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bq) <= 5 {
		au = bq
		goto F
	}
a8:
	Fn748(m, q)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	switch dS {
	default:
	case 1:
		goto j
	case 2:
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(br) < 6 {
		au = br
		goto F
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bu = bo + -4
	if bu != 0 {
		bo = bu
		at = at + 4
		goto aV
	}
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(h+aw<<2))) = p
	dU = *(*int32)(unsafe.Add(a, uint32(h)+260))
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = dU + 1
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = av
	aw = av
	goto l
a9:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn749(m, b+108, p)
	a = m.M
	goto k
j:
	h = Fn746(m, b+108)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(h)+260))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+256))
	if ae != 0 {
		goto ba
	}
	if ad == 64 {
		goto a9
	}
ba:
	if ae == ad {
		goto bb
	}
	if ad != 64 {
		aw = ad
		goto l
	}
	if ae == 64 {
		av = 0
		goto G
	}
	bs = ae << 2
	bt = 256 - bs
	if bt == 0 {
		goto bc
	}
	base.MemoryCopy(m, h, h+bs, bt)
bc:
	dT = *(*int32)(unsafe.Add(a, uint32(h)+256))
	av = 64 - dT
	goto G
F:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = au + 1
	*(*int32)(unsafe.Add(a, uint32(q+au<<2)+12)) = p
	goto k
a7:
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bp)+264))
	if dQ != 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bp)+268))
	if dR != 64 {
		goto j
	}
	goto a8
bb:
	*(*int64)(unsafe.Add(a, uint32(h)+256)) = 0
	aw = 0
	goto l
bd:
	aJ = 0
	goto x
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 0 {
		goto be
	}
	aJ = 0
	goto x
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto w
be:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = bZ
	aD = ea
bf:
	b0 = N << 3
	b1 = aD + b0
	b2 = b1 + -4
	aE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if aE == 0 {
		goto bg
	}
	b3 = base.I32_ctz(aE)
	*(*int32)(unsafe.Add(a, uint32(b2))) = aE & base.I32_rotl(int32(-2), b3)
	eb = *(*int32)(unsafe.Add(a, uint32(b1+-8)))
	b4 = eb + b3*12
	aF = b4 + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 == 2 {
		goto bh
	}
	switch b5 {
	default:
		cc = aF
		goto aQ
	case 1:
		goto bi
	}
bj:
	goto bd
H:
	if aI != 0 {
		N = aI
		aD = cb
		goto bf
	}
	goto bj
bh:
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ee = *(*int32)(unsafe.Add(a, uint32(b7)+392))
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != ef {
		goto bk
	}
	Fn404(m, c)
	a = m.M
bk:
	b8 = N + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = b9 + b0
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(ca))) = b7 + 8
	aI = b8
	cb = b9
	goto H
bi:
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	ec = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aH + ed<<2
	L = aH
	goto aO
bg:
	b6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b6
	aI = b6
	cb = aD
	goto H
bl:
	Q = 0
	goto z
y:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce != 0 {
		goto bm
	}
	Q = 0
	goto z
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto y
bm:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = ce
	aK = ej
bn:
	cf = P << 3
	cg = aK + cf
	ch = cg + -4
	aL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if aL == 0 {
		goto bo
	}
	ci = base.I32_ctz(aL)
	*(*int32)(unsafe.Add(a, uint32(ch))) = aL & base.I32_rotl(int32(-2), ci)
	ek = *(*int32)(unsafe.Add(a, uint32(cg+-8)))
	cj = ek + ci*12
	aM = cj + 4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 2 {
		goto bp
	}
	switch ck {
	default:
		cr = aM
		goto aT
	case 1:
		goto bq
	}
br:
	goto bl
I:
	if aP != 0 {
		P = aP
		aK = cq
		goto bn
	}
	goto br
bp:
	cm = *(*int32)(unsafe.Add(a, uint32(aM)))
	en = *(*int32)(unsafe.Add(a, uint32(cm)+392))
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != eo {
		goto bs
	}
	Fn404(m, d)
	a = m.M
bs:
	cn = P + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = co + cf
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(cp))) = cm + 8
	aP = cn
	cq = co
	goto I
bq:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	el = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = el
	em = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aO + em<<2
	O = aO
	goto aR
bo:
	cl = P + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cl
	aP = cl
	cq = aK
	goto I
aL:
	e = base.I32_wrap_i64(bk)<<3 | 1
	f = 0
	goto a
aK:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	a2 = base.I32_wrap_i64(dG)
	if y != 0 {
		goto bt
	}
	cH = a2
bu:
	eK = Fn249(m, cH, fU)
	a = m.M
	if y == 0 {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	cI = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cI
	if cI != 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if ak == -1 {
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cJ = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cJ
	if cJ != 0 {
		goto m
	}
	Fn1867(m, ak)
	a = m.M
m:
	eN = *(*int32)(unsafe.Add(a, uint32(a2)))
	cK = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cK
	if cK != 0 {
		goto J
	}
	eO = m.G0
	al = eO - 16
	m.G0 = al
	B = *(*int32)(unsafe.Add(a, uint32(b+68)))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+392))
	if a3 == 0 {
		goto K
	}
	cL = a3
bv:
	a4 = base.I32_ctz(cL)
	cM = B + 8 + a4*12
	T = cM + 4
	eP = *(*int32)(unsafe.Add(a, uint32(cM)))
	switch eP {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	if cO != 0 {
		goto c
	}
	Fn251(m, T)
	a = m.M
c:
	if a4 == 31 {
		goto K
	}
	cT = int32(-2) << (uint(a4) % 32) & a3
	if cT != 0 {
		cL = cT
		goto bv
	}
K:
	if B == -1 {
		goto L
	}
	eT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cU
	if cU != 0 {
		goto L
	}
	Fn1867(m, B)
	a = m.M
L:
	m.G0 = al + 16
J:
	e = eK
	f = 0
	goto a
aJ:
	eJ = m.G0
	cG = 16
	A = eJ - cG
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(A))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(cG)<<32 | base.I64_extend_i32_u(A)
	Fn92(m, 1050220, A+8, 1082196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aU == aV {
		goto o
	}
	ai = aU - aV
	z = int32(uint32(ai) >> 1)
	if 6 < uint32(ai) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		cz = 28
		goto M
	}
	if uint32(z) <= 4294967228 {
		goto bz
	}
	aW = 48
N:
	if aW != 0 {
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = eG
bA:
	if n == 0 {
		goto t
	}
	cA = int32(uint32(ai) >> 3)
	cB = 0
	aX = cB
	cC = cB
	aY = aV
bB:
	cD = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(n+aX))) = cD
	aZ = aX + 4
	S = cC + 1
	a0 = aY + 8
	if a0 != aU {
		aX = aZ
		cC = S
		aY = a0
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a0
	if cD != 0 {
		l = S
		goto e
	}
	if aZ != 0 {
		goto bC
	}
	l = 0
	goto e
aE:
	fT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ah = base.B2i32(63 < uint64(fT))
	goto i
by:
	eH = Fn1865(m, z)
	a = m.M
	n = eH
	goto bA
M:
	aW = cz
	goto N
bD:
	if cy != 0 {
		goto bE
	}
	aW = 48
	goto N
bz:
	cy = Fn1873(m, 16, z)
	a = m.M
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(b+104))) = cy
	cz = 0
	goto M
bC:
	a1 = aZ
	aj = S
bF:
	eI = *(*int32)(unsafe.Add(a, uint32(n+-4+a1)))
	if eI != 0 {
		goto bG
	}
	cE = a1 + -4
	if cE != 0 {
		a1 = cE
		aj = aj + -1
		goto bF
	}
	l = 0
	goto e
bG:
	if uint32(aj) < uint32(S) {
		goto bH
	}
	cF = S
bI:
	l = cF
	goto e
bH:
	cF = aj
	goto bI
bt:
	cH = b + 64
	goto bu
bx:
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	eS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = eS + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	if cS != 0 {
		goto c
	}
	Fn294(m, T)
	a = m.M
	goto c
bw:
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if cP&7 != 0 {
		goto c
	}
	a5 = cP + -8
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	cQ = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a5
	if cQ != 0 {
		goto c
	}
	Fn244(m, al+12)
	a = m.M
	goto c
bJ:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if fW == 0 {
		goto bK
	}
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	X = eX
	goto r
v:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = eW
	goto b
aD:
	U = g + 8
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 2 < uint32(cX&7) {
		X = cX
		goto r
	}
	Fn252(m, b+104, U)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eV == 0 {
		goto bJ
	}
	goto v
bK:
	eY = m.G0
	r = eY - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 39
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1082224
	eZ = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(eZ)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1082244
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn1631(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	e1 = m.G0
	cZ = 16
	C = e1 - cZ
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(C))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(cZ)<<32 | base.I64_extend_i32_u(C)
	Fn92(m, 1050220, C+8, 1082260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	e = base.I32_wrap_i64(bl)<<3 | 1
	f = 0
	goto a
az:
	e3 = m.G0
	c1 = 16
	D = e3 - c1
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(D))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(c1)<<32 | base.I64_extend_i32_u(D)
	Fn92(m, 1050220, D+8, 1082276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	e = base.I32_wrap_i64(bm)<<3 | 1
	f = 0
	goto a
al:
	an = base.I32_wrap_i64(dH)
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	fb = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = fb + 1
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if c9 == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(an)))
	da = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(da)))
	db = fd + 1
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if db == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fc
	fX = *(*int64)(unsafe.Add(a, uint32(an)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = fX
	goto am
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	goto p
ak:
	c5 = X + -8
	e9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c6 == 0 {
		goto f
	}
	fa = *(*int32)(unsafe.Add(a, uint32(U)))
	c7 = fa
	goto s
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 8
	goto p
an:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967297
	fY = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = fY
	fe = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = fe
	goto bL
q:
	fj = m.G0
	ap = fj - 16
	m.G0 = ap
	dl = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if dl&7 != 0 {
		goto O
	}
	bb = dl + -8
	fk = *(*int32)(unsafe.Add(a, uint32(bb)))
	dm = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dm
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bb
	if dm != 0 {
		goto O
	}
	Fn244(m, ap+12)
	a = m.M
O:
	m.G0 = ap + 16
	i = dk
	goto b
bM:
	fh = m.G0
	ao = fh - 16
	m.G0 = ao
	di = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if di&7 != 0 {
		goto P
	}
	ba = di + -8
	fi = *(*int32)(unsafe.Add(a, uint32(ba)))
	dj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dj
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ba
	if dj != 0 {
		goto P
	}
	Fn244(m, ao+12)
	a = m.M
P:
	m.G0 = ao + 16
	e = I + 8
	f = 0
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967297
	f2 = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = f2
	fg = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = fg
	goto bM
af:
	fn = Fn1870(m, n, J)
	a = m.M
	Z = fn
	goto h
ag:
	be = z
	goto ah
ad:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bg = base.I32_wrap_i64(dI)
	if w != 0 {
		goto bN
	}
	do = bg
bO:
	fp = Fn258(m, do, b+16)
	a = m.M
	if w == 0 {
		goto Q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(w)))
	dp = fq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if aq == -1 {
		goto n
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dq = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dq
	if dq != 0 {
		goto n
	}
	Fn1867(m, aq)
	a = m.M
n:
	fs = *(*int32)(unsafe.Add(a, uint32(bg)))
	dr = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dr
	if dr != 0 {
		goto Q
	}
	ft = m.G0
	ar = ft - 16
	m.G0 = ar
	K = *(*int32)(unsafe.Add(a, uint32(b+68)))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+392))
	if bh == 0 {
		goto R
	}
	ds = bh
bP:
	bi = base.I32_ctz(ds)
	dt = K + 8 + bi*12
	ac = dt + 4
	fu = *(*int32)(unsafe.Add(a, uint32(dt)))
	switch fu {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
	}
	du = *(*int32)(unsafe.Add(a, uint32(ac)))
	fv = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = fv + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	if dv != 0 {
		goto d
	}
	Fn251(m, ac)
	a = m.M
d:
	if bi == 31 {
		goto R
	}
	dA = int32(-2) << (uint(bi) % 32) & bh
	if dA != 0 {
		ds = dA
		goto bP
	}
R:
	if K == -1 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dB = fy + -1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dB
	if dB != 0 {
		goto S
	}
	Fn1867(m, K)
	a = m.M
S:
	m.G0 = ar + 16
Q:
	if ab != 0 {
		Fn1868(m, aa)
		a = m.M
	}
	e = fp
	f = 0
	goto a
bN:
	do = b + 64
	goto bO
bR:
	dy = *(*int32)(unsafe.Add(a, uint32(ac)))
	fx = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = fx + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	if dz != 0 {
		goto d
	}
	Fn294(m, ac)
	a = m.M
	goto d
bQ:
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dw&7 != 0 {
		goto d
	}
	bj = dw + -8
	fw = *(*int32)(unsafe.Add(a, uint32(bj)))
	dx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dx
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bj
	if dx != 0 {
		goto d
	}
	Fn244(m, ar+12)
	a = m.M
	goto d
}
func Fn255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, b, o, u, L, i, N, aG, aH, aI, aJ, aK, v, aL, j, aM int32
	var k, aN, O, w, aO, l, p, P, Q, R, x, S, aP, T, y, U int32
	var z, A, aQ, aR, V, aS, aT, q, r, aU, f, W, aV, X, B, aW int32
	var aX, aY, aZ, a0, C, Y, n, Z, aa, ab, a1, s, ac, ad, a2, ae int32
	var c, d, a3, a4, af, a5, a6, ag, D, a7, ah, a8, a9, ai, ba, aj int32
	var bb, bc, bd, be, E, ak, bf, bg, al, F, bh, am, bi, bj, G, an int32
	var H, I, bk, ao, e, bl, bm, bn, bo, bp, bq, ap, br, bs, aq, ar int32
	var as, bt, at, bu, au, av, bv, aw, g, J, ax, K, ay, bw, az, aA int32
	var bx, aB, t, by, aC, bz int32
	var bA, bB, bC, bD, aD, h, bE, aE, bF, bG int64
	aF = m.G0
	b = aF - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	o = Fn1865(m, 524)
	a = m.M
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	u = Fn1865(m, 8)
	a = m.M
	if u == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 68
	L = base.I32_wrap_i64(aD)
	if L == 2 {
		goto q
	}
	i = L
	N = b + 68
r:
	if i != 2 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	m.T0[aI].(func(*base.Module, int32, int32))(m, b+56, aG)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = aJ
	d = aK
a:
	if d != 1 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn241(m, b+48, a3, a4)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a5 == 1 {
		G = c
		an = af
		H = N
		goto h
	}
	Fn405(m, b+40, b+84, c, af)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag&7 != 0 {
		goto d
	}
	D = ag + -8
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if ah != 0 {
		goto d
	}
	Fn244(m, b+72)
	a = m.M
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = a8
	N = a9
	goto r
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap == 2 {
		goto t
	}
	if ap != 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if br == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = bs
u:
	Fn1868(m, at)
	a = m.M
e:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+72)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+520))
	if J == 0 {
		goto i
	}
	ax = J
w:
	K = base.I32_ctz(ax)
	Fn351(m, g+8+K<<4)
	a = m.M
	if K == 31 {
		goto i
	}
	ay = int32(-2) << (uint(K) % 32) & J
	if ay != 0 {
		ax = ay
		goto w
	}
i:
	if g == -1 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	if az != 0 {
		goto f
	}
	Fn1867(m, g)
	a = m.M
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+72|4)))
	if t == -1 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aC = by + -1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aC
	if aC != 0 {
		goto c
	}
	Fn1867(m, t)
	a = m.M
c:
	m.G0 = b + 144
	return
h:
	if G&7 != 0 {
		goto j
	}
	I = G + -8
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	ao = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	if ao != 0 {
		goto j
	}
	Fn244(m, b+72)
	a = m.M
j:
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	if e == 0 {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl != 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
		Fn1868(m, bm)
		a = m.M
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bn != 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
		Fn1868(m, bo)
		a = m.M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bp != 0 {
		bq = *(*int32)(unsafe.Add(a, uint32(e)+28))
		Fn1868(m, bq)
		a = m.M
	}
	Fn1868(m, e)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	goto b
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	m.T0[aj].(func(*base.Module, int32, int32))(m, b+32, ai)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bb != 1 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	be = *(*int32)(unsafe.Add(a, uint32(b)+128))
	E = bc
y:
	Fn241(m, b+24, be, bd)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bf&1 == 0 {
		goto z
	}
	G = E
	an = ak
	H = b + 68
	goto h
o:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if i != 1 {
		goto A
	}
	v = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if aL == v {
		goto B
	}
	c = i
	d = v
	goto a
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1 + -1
	s = *(*int32)(unsafe.Add(a, uint32(ab)))
	if s&7 != 0 {
		c = s
		d = 1
		goto a
	}
	ac = 1
	ad = s + -8
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = a2 + ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		c = s
		d = ac
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = 1
	c = base.I32_wrap_i64(h)<<3 | aa
	d = aa
	goto a
D:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k = aM
E:
	if k == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k == aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k + 4
	ab = k
	goto k
B:
	h = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if bE < h {
		c = i
		d = v
		goto a
	}
	aE = h + 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(base.B2i32(aE < h))
	if uint64(h+268435456) < 536870912 {
		goto C
	}
	j = Fn1865(m, 56)
	a = m.M
	if j == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	c = j + 8
	d = 1
	goto a
G:
	c = n
	d = O
	goto a
l:
	O = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w != 0 {
		goto H
	}
	c = w
	d = O
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto l
H:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = w
	p = aO
I:
	P = l << 3
	Q = p + P
	R = Q + -4
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	if x == 0 {
		goto J
	}
	S = base.I32_ctz(x)
	*(*int32)(unsafe.Add(a, uint32(R))) = x & base.I32_rotl(int32(-2), S)
	aP = *(*int32)(unsafe.Add(a, uint32(Q+-8)))
	T = aP + S*12
	y = T + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 2 {
		goto K
	}
	switch U {
	default:
		ab = y
		goto k
	case 1:
		goto L
	}
M:
	goto G
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n != 0 {
		l = n
		p = Z
		goto I
	}
	goto M
K:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	aS = *(*int32)(unsafe.Add(a, uint32(V)+392))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l != aT {
		C = p
		goto n
	}
	q = 4
	r = b + 96 | q
	aU = m.G0
	f = aU - 16
	m.G0 = f
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	X = W << 1
	if uint32(q) < uint32(X) {
		goto N
	}
	B = q
O:
	Fn433(m, f+q, W, aV, B, 4, 8)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aW != 1 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A + aR<<2
	k = A
	goto E
J:
	n = l + -1
	Z = p
	goto m
n:
	Y = C + P
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(Y))) = V + 8
	n = l + 1
	Z = C
	goto m
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = a0
	goto n
N:
	B = X
	goto O
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aZ
	m.G0 = f + 16
	goto Q
z:
	Fn405(m, b+16, b+84, E, ak)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bg == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if al&7 != 0 {
		goto g
	}
	F = al + -8
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	am = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if am != 0 {
		goto g
	}
	Fn244(m, b+72)
	a = m.M
g:
	m.T0[aj].(func(*base.Module, int32, int32))(m, b+8, ai)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bj&1 != 0 {
		E = bi
		goto y
	}
	goto b
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		goto R
	}
	m.T0[as].(func(*base.Module, int32))(m, aq)
	a = m.M
R:
	bt = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bt == 0 {
		goto e
	}
	at = aq
	goto u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bz
	bG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto c
}
func Fn259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dJ, b, g, dK, dL, o, dM, dN, bn, as, bo, at, p, dO, q, dP int32
	var bp, dQ, dR, bq, dS, br, au, h, ad, ae, bs, bt, dT, av, aw, dU int32
	var bu, bv, bw, j, k, bx, dV, by, bz, dW, bA, bB, dX, bC, bD, dY int32
	var bE, bF, dZ, bG, bH, ax, bI, bJ, ay, d0, bK, bL, bM, d1, bN, d2 int32
	var af, t, bO, az, aA, bP, bQ, aB, d3, bR, bS, d4, bT, aC, d5, bU int32
	var d6, bV, ag, d7, bW, bX, bY, c, d8, L, d9, bZ, ea, N, aD, b0 int32
	var b1, b2, aE, b3, eb, b4, aF, b5, b6, aG, aH, ec, ed, b7, ee, ef int32
	var b8, b9, ca, aI, cb, cc, eg, aJ, cd, d, eh, O, ei, ce, ej, P int32
	var aK, cf, cg, ch, aL, ci, ek, cj, aM, ck, cl, aN, aO, el, em, cm int32
	var en, eo, cn, co, cp, aP, cq, cr, ep, Q, aQ, cs, eq, ct, er, cu int32
	var es, et, aR, eu, R, cv, cw, cx, ev, x, aS, ew, ex, u, ey, ez int32
	var eA, eB, eC, eD, ah, aT, eE, y, eF, aU, aV, ai, z, cy, cz, aW int32
	var eG, eH, n, cA, cB, aX, cC, aY, cD, aZ, S, a0, a1, aj, eI, cE int32
	var cF, eJ, cG, A, a2, cH, eK, eL, cI, ak, eM, cJ, eN, cK, eO, al int32
	var B, a3, cL, a4, cM, T, eP, cN, eQ, cO, cP, a5, eR, cQ, cR, eS int32
	var cS, cT, eT, cU, cV, eU, am, a6, v, cW, U, cX, eV, eW, eX, eY int32
	var r, eZ, a7, e0, V, cY, e1, cZ, C, a8, e2, W, c0, e3, c1, D int32
	var e4, c2, E, e5, c3, F, e6, c4, G, X, e7, a9, e8, c5, e9, c6 int32
	var fa, c7, an, c8, fb, c9, fc, da, fd, db, dc, H, fe, dd, de, df int32
	var dg, ff, dh, I, fg, fh, ao, di, ba, fi, dj, dk, fj, ap, dl, bb int32
	var fk, dm, l, dn, J, fl, Y, bc, fm, bd, be, fn, Z, bf, aa, ab int32
	var w, fo, bg, do, fp, fq, dp, aq, fr, dq, fs, dr, ft, ar, K, bh int32
	var ds, bi, dt, ac, fu, du, fv, dv, dw, bj, fw, dx, dy, fx, dz, dA int32
	var fy, dB, i, e, f, fz, s, fA int32
	var fB, fC, fD, fE, dC, dD, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, dE, dF, bk, fT, fU, dG, fV, fW, bl, bm, dH, fX int64
	var fY, fZ, f0, f1, f2, dI int64
	dJ = m.G0
	b = dJ - 144
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch g & 7 {
	default:
	case 1, 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	switch dK {
	default:
	case 3:
		goto W
	case 10:
		goto X
	case 11:
		goto Y
	case 12:
		goto Z
	case 13:
		goto aa
	}
T:
	dL = m.G0
	o = dL - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1082292
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(dM)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1082304
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn34(m, 4, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fz = m.G0
	s = fz - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1094940
	fA = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(fA)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1094976
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn1631(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 144
	return
b:
	e = i
	f = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn248(m, b+104, cw)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fo == 0 {
		goto ad
	}
	if ab == 0 {
		i = w
		goto b
	}
	Fn1868(m, aa)
	a = m.M
	i = w
	goto b
ae:
	J = l << 2
	fl = m.G0
	Y = fl - 16
	m.G0 = Y
	if 4 <= uint32(J) {
		goto af
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bc
	fm = Fn1872(m, Y+12, 4, J)
	a = m.M
	if fm != 0 {
		Z = bc
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bd == 0 {
		Z = bc
		goto h
	}
	if uint32(z) < uint32(J) {
		goto ag
	}
	be = J
ah:
	if be == 0 {
		goto ai
	}
	base.MemoryCopy(m, bd, n, be)
ai:
	Fn1867(m, n)
	a = m.M
	Z = bd
h:
	m.G0 = Y + 16
	if Z == 0 {
		goto ab
	}
	bf = l
	aa = Z
	ab = l
	goto g
o:
	dn = 0
	bf = dn
	aa = 4
	ab = dn
	goto g
e:
	if uint32(int32(uint32(ai)>>5)) <= uint32(l) {
		bf = l
		aa = n
		ab = cA
		goto g
	}
	if uint32(cA) < uint32(l) {
		goto ac
	}
	if l != 0 {
		goto ae
	}
	Fn1868(m, n)
	a = m.M
	goto o
p:
	Fn254(m, b+64, cV)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	de = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if de == -1 {
		dk = dd
		goto q
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 48
	Fn260(m, b+16, b+104)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dg == 0 {
		dk = df
		goto q
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dh = b + 52
	I = Fn1864(m, 56)
	a = m.M
	if I != 0 {
		goto aj
	}
	Fn34(m, 8, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if X&7 != 0 {
		c7 = X
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if e7 != 13 {
		goto ak
	}
	Fn248(m, b+104, U)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e8 != 0 {
		i = a9
		goto b
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if a9 == 0 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
am:
	dc = b + 64
	H = Fn1864(m, 56)
	a = m.M
	if H != 0 {
		goto an
	}
	Fn34(m, 8, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn1632(m, 56, 8)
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
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn34(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn92(m, 1082144, 73, 1082180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	e6 = m.G0
	c4 = 16
	G = e6 - c4
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(G))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(c4)<<32 | base.I64_extend_i32_u(G)
	Fn92(m, 1050220, G+8, 1082128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	e5 = m.G0
	c3 = 16
	F = e5 - c3
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 49
	*(*int32)(unsafe.Add(a, uint32(F))) = 1082060
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(c3)<<32 | base.I64_extend_i32_u(F)
	Fn92(m, 1050220, F+8, 1082112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	e4 = m.G0
	c2 = 16
	E = e4 - c2
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(E))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(c2)<<32 | base.I64_extend_i32_u(E)
	Fn92(m, 1050220, E+8, 1082044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if a8 == e2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a8 + 8
	bm = *(*int64)(unsafe.Add(a, uint32(a8)))
	if uint64(bm+268435456) < 536870912 {
		goto aA
	}
	W = Fn1865(m, 56)
	a = m.M
	if W == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = bm
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(W))) = 4294967297
	e = W + 8
	f = c0
	goto a
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if a7 == e0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a7 + 8
	bl = *(*int64)(unsafe.Add(a, uint32(a7)))
	if uint64(bl+-9223372036586340352) < 536870912 {
		goto aC
	}
	V = Fn1865(m, 56)
	a = m.M
	if V == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = bl ^ int64(-9223372036854775807-1)
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(V))) = 4294967297
	e = V + 8
	f = cY
	goto a
aa:
	cV = g + 4
	Fn252(m, b+104, cV)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eU != 0 {
		goto v
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if fV != 0 {
		goto aD
	}
	am = Fn1865(m, 524)
	a = m.M
	if am == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = 4294967297
	a6 = Fn1865(m, 8)
	a = m.M
	if a6 == 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(a6))) = 4294967297
	v = Fn1865(m, 56)
	a = m.M
	if v == 0 {
		goto aq
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	e = v + 8
	f = cW
	goto a
Z:
	cw = g + 4
	cx = 0
	ev = m.G0
	x = ev - 16
	m.G0 = x
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aS&7 != 0 {
		ah = cx
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ew != 12 {
		ah = cx
		goto i
	}
	Fn252(m, x, aS+4)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if ex != 1 {
		goto aE
	}
	u = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(u)))
	if ey == 0 {
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn1867(m, ez)
	a = m.M
aF:
	eA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if eA == 0 {
		goto aG
	}
	eB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Fn1867(m, eB)
	a = m.M
aG:
	eC = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if eC == 0 {
		goto aH
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Fn1867(m, eD)
	a = m.M
aH:
	Fn1867(m, u)
	a = m.M
	ah = 0
i:
	m.G0 = x + 16
	if ah != 0 {
		goto aI
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aT == eE {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT + 8
	fU = *(*int64)(unsafe.Add(a, uint32(aT)))
	Fn248(m, b+104, cw)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eF == 0 {
		goto aK
	}
	e = y
	f = 1
	goto a
X:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aR == eu {
		goto aw
	}
	fS = *(*int64)(unsafe.Add(a, uint32(g)+16))
	dE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aR + 8
	dF = *(*int64)(unsafe.Add(a, uint32(aR)))
	if fS-dE < dF {
		goto av
	}
	bk = dF + dE
	if uint64(bk+268435456) < 536870912 {
		goto aL
	}
	R = Fn1865(m, 56)
	a = m.M
	if R == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = bk
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(R))) = 4294967297
	e = R + 8
	f = cv
	goto a
W:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aC == d5 {
		goto ax
	}
	bU = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = aC + bU
	fR = *(*int64)(unsafe.Add(a, uint32(aC)))
	d6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bV = *(*int32)(unsafe.Add(a, uint32(g+bU)))
	ag = Fn1865(m, 56)
	a = m.M
	if ag == 0 {
		goto ay
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bV)+392))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV + 8
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 7
	bX = base.I32_wrap_i64(fR)
	if bX == bW {
		goto aM
	}
	bY = bX
aN:
	c = b + 104
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = d8
aO:
	if L == 0 {
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L == d9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L + 4
	cc = L
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eg + -1
	aJ = cc
x:
	if aJ == 0 {
		goto u
	}
	cd = bY + -1
	if cd != 0 {
		bY = cd
		goto aN
	}
aM:
	d = b + 104
	eh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = eh
aR:
	if O == 0 {
		goto y
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if O == ei {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O + 4
	cr = O
aT:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ep + -1
	Q = cr
z:
	if Q == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aQ&7 != 0 {
		cu = aQ
		goto aU
	}
	cs = aQ + -8
	eq = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = eq + 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct == 0 {
		goto f
	}
	er = *(*int32)(unsafe.Add(a, uint32(Q)))
	cu = er
aU:
	es = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if es != 0 {
		et = *(*int32)(unsafe.Add(a, uint32(b)+108))
		Fn1868(m, et)
		a = m.M
	}
	e = cu
	f = 0
	goto a
Y:
	dN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	if bn == as {
		goto A
	}
	bo = bn << 2
	at = dN
aV:
	Fn259(m, b+8, at, l2)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dO != 1 {
		goto aW
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fE
	dC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dC
	switch base.I32_wrap_i64(dC) {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	k = b + 64 | 4
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	dV = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if by != 0 {
		goto aZ
	}
	Fn245(m, k)
	a = m.M
aZ:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	if bA != 0 {
		goto a0
	}
	Fn245(m, k+4)
	a = m.M
a0:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	if bC != 0 {
		goto a1
	}
	Fn338(m, k+8)
	a = m.M
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		goto a2
	}
	Fn245(m, k+12)
	a = m.M
a2:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG != 0 {
		goto a3
	}
	Fn245(m, k+16)
	a = m.M
a3:
	i = p
	goto b
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		i = p
		goto b
	}
	d2 = m.G0
	af = d2 - 16
	m.G0 = af
	t = *(*int32)(unsafe.Add(a, uint32(b+64|4)))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+268))
	az = *(*int32)(unsafe.Add(a, uint32(t)+264))
	if bO == az {
		goto a4
	}
	aA = t + az<<2 + 8
	bP = bO - az
a5:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bQ&7 != 0 {
		goto B
	}
	aB = bQ + -8
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	bR = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aB
	if bR != 0 {
		goto B
	}
	Fn244(m, af+12)
	a = m.M
B:
	bS = bP + -1
	if bS != 0 {
		aA = aA + 4
		bP = bS
		goto a5
	}
a4:
	if t == -1 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bT = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bT
	if bT != 0 {
		goto C
	}
	Fn1867(m, t)
	a = m.M
C:
	m.G0 = af + 16
	i = p
	goto b
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH == 0 {
		i = p
		goto b
	}
	ax = b + 76
	bI = bH
a6:
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bJ&7 != 0 {
		goto D
	}
	ay = bJ + -8
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	bK = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if bK != 0 {
		goto D
	}
	Fn244(m, b+104)
	a = m.M
D:
	bL = bI + -1
	if bL != 0 {
		ax = ax + 4
		bI = bL
		goto a6
	}
	i = p
	goto b
A:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	fF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fI
	bv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bw = base.I32_wrap_i64(dD)
	if bw == -1 {
		i = bv
		goto b
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fM
	j = Fn1865(m, 56)
	a = m.M
	if j == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	fN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = fQ
	e = j + 8
	f = 0
	goto a
aW:
	q = b + 104
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	switch dP {
	default:
	case 1:
		goto a7
	case 2:
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bq) <= 5 {
		au = bq
		goto F
	}
a8:
	Fn748(m, q)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	switch dS {
	default:
	case 1:
		goto j
	case 2:
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(br) < 6 {
		au = br
		goto F
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bu = bo + -4
	if bu != 0 {
		bo = bu
		at = at + 4
		goto aV
	}
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(h+aw<<2))) = p
	dU = *(*int32)(unsafe.Add(a, uint32(h)+260))
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = dU + 1
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = av
	aw = av
	goto l
a9:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn749(m, b+108, p)
	a = m.M
	goto k
j:
	h = Fn746(m, b+108)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(h)+260))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+256))
	if ae != 0 {
		goto ba
	}
	if ad == 64 {
		goto a9
	}
ba:
	if ae == ad {
		goto bb
	}
	if ad != 64 {
		aw = ad
		goto l
	}
	if ae == 64 {
		av = 0
		goto G
	}
	bs = ae << 2
	bt = 256 - bs
	if bt == 0 {
		goto bc
	}
	base.MemoryCopy(m, h, h+bs, bt)
bc:
	dT = *(*int32)(unsafe.Add(a, uint32(h)+256))
	av = 64 - dT
	goto G
F:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = au + 1
	*(*int32)(unsafe.Add(a, uint32(q+au<<2)+12)) = p
	goto k
a7:
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bp)+264))
	if dQ != 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bp)+268))
	if dR != 64 {
		goto j
	}
	goto a8
bb:
	*(*int64)(unsafe.Add(a, uint32(h)+256)) = 0
	aw = 0
	goto l
bd:
	aJ = 0
	goto x
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 0 {
		goto be
	}
	aJ = 0
	goto x
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto w
be:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = bZ
	aD = ea
bf:
	b0 = N << 3
	b1 = aD + b0
	b2 = b1 + -4
	aE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if aE == 0 {
		goto bg
	}
	b3 = base.I32_ctz(aE)
	*(*int32)(unsafe.Add(a, uint32(b2))) = aE & base.I32_rotl(int32(-2), b3)
	eb = *(*int32)(unsafe.Add(a, uint32(b1+-8)))
	b4 = eb + b3*12
	aF = b4 + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 == 2 {
		goto bh
	}
	switch b5 {
	default:
		cc = aF
		goto aQ
	case 1:
		goto bi
	}
bj:
	goto bd
H:
	if aI != 0 {
		N = aI
		aD = cb
		goto bf
	}
	goto bj
bh:
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ee = *(*int32)(unsafe.Add(a, uint32(b7)+392))
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != ef {
		goto bk
	}
	Fn404(m, c)
	a = m.M
bk:
	b8 = N + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = b9 + b0
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(ca))) = b7 + 8
	aI = b8
	cb = b9
	goto H
bi:
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	ec = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aH + ed<<2
	L = aH
	goto aO
bg:
	b6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b6
	aI = b6
	cb = aD
	goto H
bl:
	Q = 0
	goto z
y:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce != 0 {
		goto bm
	}
	Q = 0
	goto z
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto y
bm:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = ce
	aK = ej
bn:
	cf = P << 3
	cg = aK + cf
	ch = cg + -4
	aL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if aL == 0 {
		goto bo
	}
	ci = base.I32_ctz(aL)
	*(*int32)(unsafe.Add(a, uint32(ch))) = aL & base.I32_rotl(int32(-2), ci)
	ek = *(*int32)(unsafe.Add(a, uint32(cg+-8)))
	cj = ek + ci*12
	aM = cj + 4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 2 {
		goto bp
	}
	switch ck {
	default:
		cr = aM
		goto aT
	case 1:
		goto bq
	}
br:
	goto bl
I:
	if aP != 0 {
		P = aP
		aK = cq
		goto bn
	}
	goto br
bp:
	cm = *(*int32)(unsafe.Add(a, uint32(aM)))
	en = *(*int32)(unsafe.Add(a, uint32(cm)+392))
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != eo {
		goto bs
	}
	Fn404(m, d)
	a = m.M
bs:
	cn = P + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = co + cf
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(cp))) = cm + 8
	aP = cn
	cq = co
	goto I
bq:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	el = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = el
	em = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aO + em<<2
	O = aO
	goto aR
bo:
	cl = P + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cl
	aP = cl
	cq = aK
	goto I
aL:
	e = base.I32_wrap_i64(bk)<<3 | 1
	f = 0
	goto a
aK:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	a2 = base.I32_wrap_i64(dG)
	if y != 0 {
		goto bt
	}
	cH = a2
bu:
	eK = Fn249(m, cH, fU)
	a = m.M
	if y == 0 {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	cI = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cI
	if cI != 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if ak == -1 {
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cJ = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cJ
	if cJ != 0 {
		goto m
	}
	Fn1867(m, ak)
	a = m.M
m:
	eN = *(*int32)(unsafe.Add(a, uint32(a2)))
	cK = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cK
	if cK != 0 {
		goto J
	}
	eO = m.G0
	al = eO - 16
	m.G0 = al
	B = *(*int32)(unsafe.Add(a, uint32(b+68)))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+392))
	if a3 == 0 {
		goto K
	}
	cL = a3
bv:
	a4 = base.I32_ctz(cL)
	cM = B + 8 + a4*12
	T = cM + 4
	eP = *(*int32)(unsafe.Add(a, uint32(cM)))
	switch eP {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	if cO != 0 {
		goto c
	}
	Fn251(m, T)
	a = m.M
c:
	if a4 == 31 {
		goto K
	}
	cT = int32(-2) << (uint(a4) % 32) & a3
	if cT != 0 {
		cL = cT
		goto bv
	}
K:
	if B == -1 {
		goto L
	}
	eT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cU
	if cU != 0 {
		goto L
	}
	Fn1867(m, B)
	a = m.M
L:
	m.G0 = al + 16
J:
	e = eK
	f = 0
	goto a
aJ:
	eJ = m.G0
	cG = 16
	A = eJ - cG
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(A))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(cG)<<32 | base.I64_extend_i32_u(A)
	Fn92(m, 1050220, A+8, 1082196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU == aV {
		goto o
	}
	ai = aU - aV
	z = int32(uint32(ai) >> 1)
	if 6 < uint32(ai) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		cz = 28
		goto M
	}
	if uint32(z) <= 4294967228 {
		goto bz
	}
	aW = 48
N:
	if aW != 0 {
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = eG
bA:
	if n == 0 {
		goto t
	}
	cA = int32(uint32(ai) >> 3)
	cB = 0
	aX = cB
	cC = cB
	aY = aV
bB:
	cD = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(n+aX))) = cD
	aZ = aX + 4
	S = cC + 1
	a0 = aY + 8
	if a0 != aU {
		aX = aZ
		cC = S
		aY = a0
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0
	if cD != 0 {
		l = S
		goto e
	}
	if aZ != 0 {
		goto bC
	}
	l = 0
	goto e
aE:
	fT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ah = base.B2i32(63 < uint64(fT))
	goto i
by:
	eH = Fn1865(m, z)
	a = m.M
	n = eH
	goto bA
M:
	aW = cz
	goto N
bD:
	if cy != 0 {
		goto bE
	}
	aW = 48
	goto N
bz:
	cy = Fn1873(m, 16, z)
	a = m.M
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(b+104))) = cy
	cz = 0
	goto M
bC:
	a1 = aZ
	aj = S
bF:
	eI = *(*int32)(unsafe.Add(a, uint32(n+-4+a1)))
	if eI != 0 {
		goto bG
	}
	cE = a1 + -4
	if cE != 0 {
		a1 = cE
		aj = aj + -1
		goto bF
	}
	l = 0
	goto e
bG:
	if uint32(aj) < uint32(S) {
		goto bH
	}
	cF = S
bI:
	l = cF
	goto e
bH:
	cF = aj
	goto bI
bt:
	cH = b + 64
	goto bu
bx:
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	eS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = eS + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	if cS != 0 {
		goto c
	}
	Fn294(m, T)
	a = m.M
	goto c
bw:
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if cP&7 != 0 {
		goto c
	}
	a5 = cP + -8
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	cQ = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a5
	if cQ != 0 {
		goto c
	}
	Fn244(m, al+12)
	a = m.M
	goto c
bJ:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if fW == 0 {
		goto bK
	}
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	X = eX
	goto r
v:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = eW
	goto b
aD:
	U = g + 8
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 2 < uint32(cX&7) {
		X = cX
		goto r
	}
	Fn252(m, b+104, U)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eV == 0 {
		goto bJ
	}
	goto v
bK:
	eY = m.G0
	r = eY - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 39
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1082224
	eZ = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(eZ)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1082244
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn1631(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	e1 = m.G0
	cZ = 16
	C = e1 - cZ
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(C))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(cZ)<<32 | base.I64_extend_i32_u(C)
	Fn92(m, 1050220, C+8, 1082260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	e = base.I32_wrap_i64(bl)<<3 | 1
	f = 0
	goto a
az:
	e3 = m.G0
	c1 = 16
	D = e3 - c1
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(D))) = 1081996
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(c1)<<32 | base.I64_extend_i32_u(D)
	Fn92(m, 1050220, D+8, 1082276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	e = base.I32_wrap_i64(bm)<<3 | 1
	f = 0
	goto a
al:
	an = base.I32_wrap_i64(dH)
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	fb = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = fb + 1
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if c9 == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(an)))
	da = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(da)))
	db = fd + 1
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if db == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fc
	fX = *(*int64)(unsafe.Add(a, uint32(an)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = fX
	goto am
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	goto p
ak:
	c5 = X + -8
	e9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c6 == 0 {
		goto f
	}
	fa = *(*int32)(unsafe.Add(a, uint32(U)))
	c7 = fa
	goto s
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 8
	goto p
an:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967297
	fY = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = fY
	fe = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = fe
	goto bL
q:
	fj = m.G0
	ap = fj - 16
	m.G0 = ap
	dl = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if dl&7 != 0 {
		goto O
	}
	bb = dl + -8
	fk = *(*int32)(unsafe.Add(a, uint32(bb)))
	dm = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dm
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bb
	if dm != 0 {
		goto O
	}
	Fn244(m, ap+12)
	a = m.M
O:
	m.G0 = ap + 16
	i = dk
	goto b
bM:
	fh = m.G0
	ao = fh - 16
	m.G0 = ao
	di = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if di&7 != 0 {
		goto P
	}
	ba = di + -8
	fi = *(*int32)(unsafe.Add(a, uint32(ba)))
	dj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dj
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ba
	if dj != 0 {
		goto P
	}
	Fn244(m, ao+12)
	a = m.M
P:
	m.G0 = ao + 16
	e = I + 8
	f = 0
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967297
	f2 = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = f2
	fg = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = fg
	goto bM
af:
	fn = Fn1870(m, n, J)
	a = m.M
	Z = fn
	goto h
ag:
	be = z
	goto ah
ad:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bg = base.I32_wrap_i64(dI)
	if w != 0 {
		goto bN
	}
	do = bg
bO:
	fp = Fn258(m, do, b+16)
	a = m.M
	if w == 0 {
		goto Q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(w)))
	dp = fq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if aq == -1 {
		goto n
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dq = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dq
	if dq != 0 {
		goto n
	}
	Fn1867(m, aq)
	a = m.M
n:
	fs = *(*int32)(unsafe.Add(a, uint32(bg)))
	dr = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dr
	if dr != 0 {
		goto Q
	}
	ft = m.G0
	ar = ft - 16
	m.G0 = ar
	K = *(*int32)(unsafe.Add(a, uint32(b+68)))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+392))
	if bh == 0 {
		goto R
	}
	ds = bh
bP:
	bi = base.I32_ctz(ds)
	dt = K + 8 + bi*12
	ac = dt + 4
	fu = *(*int32)(unsafe.Add(a, uint32(dt)))
	switch fu {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
	}
	du = *(*int32)(unsafe.Add(a, uint32(ac)))
	fv = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = fv + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	if dv != 0 {
		goto d
	}
	Fn251(m, ac)
	a = m.M
d:
	if bi == 31 {
		goto R
	}
	dA = int32(-2) << (uint(bi) % 32) & bh
	if dA != 0 {
		ds = dA
		goto bP
	}
R:
	if K == -1 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dB = fy + -1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dB
	if dB != 0 {
		goto S
	}
	Fn1867(m, K)
	a = m.M
S:
	m.G0 = ar + 16
Q:
	if ab != 0 {
		Fn1868(m, aa)
		a = m.M
	}
	e = fp
	f = 0
	goto a
bN:
	do = b + 64
	goto bO
bR:
	dy = *(*int32)(unsafe.Add(a, uint32(ac)))
	fx = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = fx + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	if dz != 0 {
		goto d
	}
	Fn294(m, ac)
	a = m.M
	goto d
bQ:
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dw&7 != 0 {
		goto d
	}
	bj = dw + -8
	fw = *(*int32)(unsafe.Add(a, uint32(bj)))
	dx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dx
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bj
	if dx != 0 {
		goto d
	}
	Fn244(m, ar+12)
	a = m.M
	goto d
}
func Fn260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, b, o, u, L, i, N, aG, aH, aI, aJ, aK, v, aL, j, aM int32
	var k, aN, O, w, aO, l, p, P, Q, R, x, S, aP, T, y, U int32
	var z, A, aQ, aR, V, aS, aT, q, r, aU, f, W, aV, X, B, aW int32
	var aX, aY, aZ, a0, C, Y, n, Z, aa, ab, a1, s, ac, ad, a2, ae int32
	var c, d, a3, a4, af, a5, a6, ag, D, a7, ah, a8, a9, ai, ba, aj int32
	var bb, bc, bd, be, E, ak, bf, bg, al, F, bh, am, bi, bj, G, an int32
	var H, I, bk, ao, e, bl, bm, bn, bo, bp, bq, ap, br, bs, aq, ar int32
	var as, bt, at, bu, au, av, bv, aw, g, J, ax, K, ay, bw, az, aA int32
	var bx, aB, t, by, aC, bz int32
	var bA, bB, bC, bD, aD, h, bE, aE, bF, bG int64
	aF = m.G0
	b = aF - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	o = Fn1865(m, 524)
	a = m.M
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	u = Fn1865(m, 8)
	a = m.M
	if u == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 68
	L = base.I32_wrap_i64(aD)
	if L == 2 {
		goto q
	}
	i = L
	N = b + 68
r:
	if i != 2 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	m.T0[aI].(func(*base.Module, int32, int32))(m, b+56, aG)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = aJ
	d = aK
a:
	if d != 1 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn259(m, b+48, a3, a4)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a5 == 1 {
		G = c
		an = af
		H = N
		goto h
	}
	Fn405(m, b+40, b+84, c, af)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag&7 != 0 {
		goto d
	}
	D = ag + -8
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if ah != 0 {
		goto d
	}
	Fn244(m, b+72)
	a = m.M
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = a8
	N = a9
	goto r
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap == 2 {
		goto t
	}
	if ap != 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if br == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = bs
u:
	Fn1868(m, at)
	a = m.M
e:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+72)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+520))
	if J == 0 {
		goto i
	}
	ax = J
w:
	K = base.I32_ctz(ax)
	Fn351(m, g+8+K<<4)
	a = m.M
	if K == 31 {
		goto i
	}
	ay = int32(-2) << (uint(K) % 32) & J
	if ay != 0 {
		ax = ay
		goto w
	}
i:
	if g == -1 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	if az != 0 {
		goto f
	}
	Fn1867(m, g)
	a = m.M
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+72|4)))
	if t == -1 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aC = by + -1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aC
	if aC != 0 {
		goto c
	}
	Fn1867(m, t)
	a = m.M
c:
	m.G0 = b + 144
	return
h:
	if G&7 != 0 {
		goto j
	}
	I = G + -8
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	ao = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	if ao != 0 {
		goto j
	}
	Fn244(m, b+72)
	a = m.M
j:
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	if e == 0 {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl != 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
		Fn1868(m, bm)
		a = m.M
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bn != 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
		Fn1868(m, bo)
		a = m.M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bp != 0 {
		bq = *(*int32)(unsafe.Add(a, uint32(e)+28))
		Fn1868(m, bq)
		a = m.M
	}
	Fn1868(m, e)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	goto b
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	m.T0[aj].(func(*base.Module, int32, int32))(m, b+32, ai)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bb != 1 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	be = *(*int32)(unsafe.Add(a, uint32(b)+128))
	E = bc
y:
	Fn259(m, b+24, be, bd)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bf&1 == 0 {
		goto z
	}
	G = E
	an = ak
	H = b + 68
	goto h
o:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if i != 1 {
		goto A
	}
	v = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if aL == v {
		goto B
	}
	c = i
	d = v
	goto a
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1 + -1
	s = *(*int32)(unsafe.Add(a, uint32(ab)))
	if s&7 != 0 {
		c = s
		d = 1
		goto a
	}
	ac = 1
	ad = s + -8
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = a2 + ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		c = s
		d = ac
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = 1
	c = base.I32_wrap_i64(h)<<3 | aa
	d = aa
	goto a
D:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k = aM
E:
	if k == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k == aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k + 4
	ab = k
	goto k
B:
	h = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if bE < h {
		c = i
		d = v
		goto a
	}
	aE = h + 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(base.B2i32(aE < h))
	if uint64(h+268435456) < 536870912 {
		goto C
	}
	j = Fn1865(m, 56)
	a = m.M
	if j == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	c = j + 8
	d = 1
	goto a
G:
	c = n
	d = O
	goto a
l:
	O = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w != 0 {
		goto H
	}
	c = w
	d = O
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto l
H:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = w
	p = aO
I:
	P = l << 3
	Q = p + P
	R = Q + -4
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	if x == 0 {
		goto J
	}
	S = base.I32_ctz(x)
	*(*int32)(unsafe.Add(a, uint32(R))) = x & base.I32_rotl(int32(-2), S)
	aP = *(*int32)(unsafe.Add(a, uint32(Q+-8)))
	T = aP + S*12
	y = T + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 2 {
		goto K
	}
	switch U {
	default:
		ab = y
		goto k
	case 1:
		goto L
	}
M:
	goto G
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n != 0 {
		l = n
		p = Z
		goto I
	}
	goto M
K:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	aS = *(*int32)(unsafe.Add(a, uint32(V)+392))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l != aT {
		C = p
		goto n
	}
	q = 4
	r = b + 96 | q
	aU = m.G0
	f = aU - 16
	m.G0 = f
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	X = W << 1
	if uint32(q) < uint32(X) {
		goto N
	}
	B = q
O:
	Fn433(m, f+q, W, aV, B, 4, 8)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aW != 1 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A + aR<<2
	k = A
	goto E
J:
	n = l + -1
	Z = p
	goto m
n:
	Y = C + P
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(Y))) = V + 8
	n = l + 1
	Z = C
	goto m
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = a0
	goto n
N:
	B = X
	goto O
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aZ
	m.G0 = f + 16
	goto Q
z:
	Fn405(m, b+16, b+84, E, ak)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bg == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if al&7 != 0 {
		goto g
	}
	F = al + -8
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	am = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if am != 0 {
		goto g
	}
	Fn244(m, b+72)
	a = m.M
g:
	m.T0[aj].(func(*base.Module, int32, int32))(m, b+8, ai)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bj&1 != 0 {
		E = bi
		goto y
	}
	goto b
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		goto R
	}
	m.T0[as].(func(*base.Module, int32))(m, aq)
	a = m.M
R:
	bt = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bt == 0 {
		goto e
	}
	at = aq
	goto u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bz
	bG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto c
}
func Fn317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eC, ir, b, eD, eE, d, is, it, bn, eF, eG, iu, I, bo, eH, eI int32
	var iv, eJ, eK, bp, bq, iw, ix, iy, iz, iA, br, iB, eL, iC, iD, iE int32
	var iF, bs, eM, eN, iG, J, bt, eO, eP, iH, eQ, eR, bu, bv, iI, iJ int32
	var iK, iL, iM, bw, iN, j, bx, eS, eT, eU, eV, eW, eX, eY, iO, iP int32
	var eZ, by, e0, e1, e2, e3, e4, iQ, bz, e5, iR, e6, iS, bA, e7, iT int32
	var aF, at, iU, aG, e8, iV, K, bB, e9, fa, iW, fb, fc, bC, bD, iX int32
	var iY, iZ, i0, i1, aH, i2, bE, i3, i4, i5, k, i6, bF, aI, i7, L int32
	var bG, fd, fe, i8, ff, fg, bH, bI, i9, ja, jb, jc, jd, bJ, je, jf int32
	var jg, jh, ji, aJ, fh, jj, jk, aK, N, jl, jm, bK, bL, jn, bM, jo int32
	var jp, jq, fi, jr, au, js, bN, bO, jt, bP, ju, jv, jw, fj, jx, l int32
	var jy, bQ, aL, jz, O, bR, fk, fl, jA, fm, fn, bS, bT, jB, jC, jD int32
	var jE, jF, bU, jG, jH, bV, fo, e, jI, bW, aM, jJ, P, bX, fp, fq int32
	var jK, fr, fs, bY, bZ, jL, jM, jN, jO, jP, aN, b0, jQ, jR, jS, b1 int32
	var jT, Q, b2, ft, fu, jU, fv, fw, b3, b4, jV, jW, jX, jY, jZ, b5 int32
	var j0, j1, b6, fx, n, j2, b7, aO, j3, R, b8, fy, fz, j4, fA, fB int32
	var b9, ca, j5, j6, j7, j8, j9, cb, ka, kb, fC, o, kc, cc, aP, kd int32
	var S, cd, fD, fE, ke, fF, fG, ce, cf, kf, kg, kh, ki, kj, cg, kk int32
	var kl, ax, fH, fI, ay, fJ, fK, fL, ch, g, ci, H, fM, aQ, fN, cj int32
	var ck, fO, cl, fP, aR, cm, p, km, cn, aS, kn, T, co, fQ, fR, ko int32
	var fS, fT, cp, cq, kp, kq, kr, ks, kt, cr, fU, ku, kv, kw, fV, kx int32
	var q, ky, cs, aT, kz, U, ct, fW, fX, kA, fY, fZ, cu, cv, kB, kC int32
	var kD, kE, kF, cw, kG, kH, cx, aU, kI, f0, f1, f2, r, kJ, cy, aV int32
	var kK, V, cz, f3, f4, kL, f5, f6, cA, cB, kM, kN, kO, kP, kQ, cC int32
	var f7, kR, kS, kT, f8, kU, s, kV, cD, aW, kW, W, cE, f9, ga, kX int32
	var gb, gc, cF, cG, kY, kZ, k0, k1, k2, cH, k3, k4, k5, k6, gd, cI int32
	var ge, gf, k7, cJ, gg, t, k8, cK, aX, k9, X, cL, gh, gi, la, gj int32
	var gk, cM, cN, lb, lc, ld, le, lf, cO, lg, lh, li, u, lj, cP, aY int32
	var lk, Y, cQ, gl, gm, ll, gn, gp, cR, cS, lm, ln, lo, lp, lq, cT int32
	var lr, ls, cU, az, c, lt, cV, aZ, lu, Z, cW, gq, gr, lv, gs, gt int32
	var cX, cY, lw, lx, ly, lz, lA, aA, aB, lB, lC, lD, cZ, lE, aa, c0 int32
	var gu, gv, lF, gw, gx, c1, c2, lG, lH, lI, lJ, lK, c3, lL, lM, lN int32
	var v, lO, c4, a0, lP, ab, c5, gy, gz, lQ, gA, gB, c6, c7, lR, lS int32
	var lT, lU, lV, c8, lW, lX, lY, w, lZ, c9, a1, l2, ac, da, gC, gD int32
	var l3, gE, gF, db, dc, l4, l5, l6, l7, l8, dd, gG, l9, ma, a2, x int32
	var mb, de, a3, mc, ad, df, gH, gI, md, gJ, gK, dg, dh, me, mf, mg int32
	var mh, mi, di, mj, mk, y, ml, dj, a4, mm, ae, dk, gL, gM, mn, gN int32
	var gO, dl, dm, mo, mp, mq, mr, ms, dn, mt, mu, mv, z, mw, do, a5 int32
	var mx, af, dp, gP, gQ, my, gR, gS, dq, dr, mz, mA, mB, mC, mD, ds int32
	var mE, mF, mG, A, mH, dt, a6, mI, ag, du, gT, gU, mJ, gV, gW, dv int32
	var dw, mK, mL, mM, mN, mO, dx, mP, mQ, gX, B, mR, dy, a7, mS, ah int32
	var dz, gY, gZ, mT, g0, g1, dA, dB, mU, mV, mW, mX, mY, dC, mZ, m0 int32
	var m1, dD, m2, ai, dE, g2, g3, m3, g4, g5, dF, dG, m4, m5, m6, m7 int32
	var m8, dH, m9, na, C, nb, dI, a8, nc, aj, dJ, g6, g7, nd, g8, g9 int32
	var dK, dL, ne, nf, ng, nh, ni, dM, nj, nk, nl, ha, f, nm, dN, a9 int32
	var nn, ak, dO, hb, hc, no, hd, he, dP, dQ, np, nq, nr, ns, nt, ba int32
	var dR, nu, nv, nw, dS, nx, al, dT, hf, hg, ny, hh, hi, dU, dV, nz int32
	var nA, nB, nC, nD, dW, nE, nF, hj, nG, aC, bb, am, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, hu, hv, dX, hw, hx, nH, nI, nJ, nK, nL int32
	var nM, nN, hy, hz, dY, bc, dZ, d0, nO, d1, hA, bd, hB, hC, nP, aD int32
	var aE, av, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, nQ, nR, nS, nT, nU, nV, nW, hT, hU, d2, d3, hV, nX, nY int32
	var h, nZ, d4, be, n0, an, d5, hW, hX, n1, hY, hZ, d6, d7, n2, n3 int32
	var n4, n5, n6, d8, n7, n8, n9, h0, D, oa, d9, bf, ob, ao, ea, h1 int32
	var h2, oc, h3, h4, eb, ec, od, oe, of, og, oh, ed, oi, oj, h5, h6 int32
	var ok, ol, E, om, ee, bg, on, ap, ef, h7, h8, oo, h9, ia, eg, eh int32
	var op, oq, or, os, ot, ei, ib, ou, ov, ow, ox, bh, aq, oy, oz, ej int32
	var ek, oA, el, oB, oC, oD, ic, oE, aw, oF, em, en, oG, eo, oH, oI int32
	var oJ, id, oK, F, oL, ep, bi, oM, ar, eq, ie, ig, oN, ih, ii, er int32
	var es, oO, oP, oQ, oR, oS, et, oT, oU, oV, i, ij, G, oW, eu, bj int32
	var oX, as, ev, ik, il, oY, im, in, ew, ex, oZ, o0, o1, o2, o3, ey int32
	var o4, o5 int32
	var ez, io, eA, bk, ip, eB, bl, bm, iq int64
	_ = iC
	eC = 0
	ir = m.G0
	b = ir - 64
	m.G0 = b
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eD < eC {
		goto T
	}
	eE = 3
U:
	switch eE {
	default:
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 8:
		goto ac
	case 9:
		goto ad
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if is != 0 {
		goto ae
	}
	it = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 4 < uint32(it-bn) {
		br = bn
		goto c
	}
	eF = 5
	eG = 1
	iu = m.G0
	I = iu - 16
	m.G0 = I
	bo = eF + bn
	if uint32(eF) <= uint32(bo) {
		goto af
	}
	eH = 0
	Fn27(m, eH, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	oW = *(*int32)(unsafe.Add(a, uint32(G)))
	eu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if oW != eu {
		ey = eu
		goto e
	}
	bj = 1
	oX = m.G0
	as = oX - 16
	m.G0 = as
	ev = bj + eu
	if uint32(bj) <= uint32(ev) {
		goto ag
	}
	ik = 0
	Fn27(m, ik, ik)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn92(m, 1083036, 81, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn92(m, 1083036, 81, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn92(m, 1083036, 81, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn34(m, 4, fI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	oV = m.G0
	i = oV - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 1098632
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 63
	iq = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(iq)%64) | base.I64_extend_i32_u(i+8)
	ij = 16
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(ij)<<(uint(iq)%64) | base.I64_extend_i32_u(i)
	Fn92(m, 1050157, i+ij, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	om = *(*int32)(unsafe.Add(a, uint32(E)))
	ee = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if om != ee {
		ei = ee
		goto f
	}
	bg = 1
	on = m.G0
	ap = on - 16
	m.G0 = ap
	ef = bg + ee
	if uint32(bg) <= uint32(ef) {
		goto an
	}
	h7 = 0
	Fn27(m, h7, h7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	nm = *(*int32)(unsafe.Add(a, uint32(f)))
	dN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if nm != dN {
		ba = dN
		goto g
	}
	a9 = 1
	nn = m.G0
	ak = nn - 16
	m.G0 = ak
	dO = a9 + dN
	if uint32(a9) <= uint32(dO) {
		goto ao
	}
	hb = 0
	Fn27(m, hb, hb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gd = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cI == gd {
		cJ = eC
		gg = gd
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cI
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gf
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cJ = 1
	gg = k7
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	Fn447(m, b+48, b)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	k8 = *(*int32)(unsafe.Add(a, uint32(t)))
	cK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if k8 != cK {
		cO = cK
		goto h
	}
	aX = 1
	k9 = m.G0
	X = k9 - 16
	m.G0 = X
	cL = aX + cK
	if uint32(aX) <= uint32(cL) {
		goto aq
	}
	gh = 0
	Fn27(m, gh, gh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aU != 0 {
		goto ar
	}
	f0 = cx
as:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f1
	f2 = base.B2i32(aU != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f1
	*(*int32)(unsafe.Add(a, uint32(b))) = f2
	Fn446(m, b+48, b)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	kJ = *(*int32)(unsafe.Add(a, uint32(r)))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if kJ != cy {
		cC = cy
		goto i
	}
	aV = 1
	kK = m.G0
	V = kK - 16
	m.G0 = V
	cz = aV + cy
	if uint32(aV) <= uint32(cz) {
		goto at
	}
	f3 = 0
	Fn27(m, f3, f3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax != 0 {
		goto au
	}
	aR = 4
	cm = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	km = *(*int32)(unsafe.Add(a, uint32(p)))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if km != cn {
		cr = cn
		goto k
	}
	aS = 1
	kn = m.G0
	T = kn - 16
	m.G0 = T
	co = aS + cn
	if uint32(aS) <= uint32(co) {
		goto av
	}
	fQ = 0
	Fn27(m, fQ, fQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	jI = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jI != bW {
		aN = bW
		goto l
	}
	aM = 1
	jJ = m.G0
	P = jJ - 16
	m.G0 = P
	bX = aM + bW
	if uint32(aM) <= uint32(bX) {
		goto aw
	}
	fp = 0
	Fn27(m, fp, fp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	i6 = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i6 != bF {
		bJ = bF
		goto m
	}
	aI = 1
	i7 = m.G0
	L = i7 - 16
	m.G0 = L
	bG = aI + bF
	if uint32(aI) <= uint32(bG) {
		goto ax
	}
	fd = 0
	Fn27(m, fd, fd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn316(m, i3, i4, i5)
	a = m.M
	goto a
V:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	io = ez >> 63
	eA = ez ^ io - io
	if uint64(eA) < 10000 {
		by = 20
		bl = eA
		goto ay
	}
	bx = 20
	bk = eA
az:
	eS = b + bx
	eT = -4
	ip = 10000
	eB = base.I64_div_u_s(bk, ip)
	eU = base.I32_wrap_i64(bk - eB*ip)
	eV = 65535
	eW = 100
	eX = base.I32_div_u_s(eU&eV, eW)
	eY = 1
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(eX<<(uint(eY)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(eS+eT))) = uint16(iO)
	iP = int32(*(*uint16)(unsafe.Add(a, uint32((eU-eX*eW)&eV<<(uint(eY)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(eS+-2))) = uint16(iP)
	eZ = bx + eT
	if 99999999 < uint64(bk) {
		bx = eZ
		bk = eB
		goto az
	}
	by = eZ
	bl = eB
ay:
	if uint64(bl) <= 99 {
		bz = by
		bm = bl
		goto aA
	}
	e0 = by + -2
	e1 = base.I32_wrap_i64(bl)
	e2 = 65535
	e3 = 100
	e4 = base.I32_div_u_s(e1&e2, e3)
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32((e1-e4*e3)&e2<<1)+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b+e0))) = uint16(iQ)
	bz = e0
	bm = base.I64_extend_i32_u(e4)
aA:
	if uint64(bm) < 10 {
		goto aB
	}
	e5 = bz + -2
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bm)<<1)+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b+e5))) = uint16(iR)
	bA = e5
aC:
	if -1 < ez {
		aF = bA
		goto aD
	}
	e7 = bA + -1
	iT = 45
	*(*uint8)(unsafe.Add(a, uint32(b+e7))) = uint8(iT)
	aF = e7
aD:
	at = 20 - aF
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(at) <= uint32(iU-aG) {
		goto aE
	}
	e8 = 1
	iV = m.G0
	K = iV - 16
	m.G0 = K
	bB = at + aG
	if uint32(at) <= uint32(bB) {
		goto aF
	}
	e9 = 0
	Fn27(m, e9, e9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	eE = eD ^ -2147483648
	goto U
ae:
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(iF-bs) {
		bw = bs
		goto n
	}
	eM = 4
	eN = 1
	iG = m.G0
	J = iG - 16
	m.G0 = J
	bt = eM + bs
	if uint32(eM) <= uint32(bt) {
		goto aG
	}
	eO = 0
	Fn27(m, eO, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eL = iB + br
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(eL))) = iD
	iE = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(eL)+4)) = uint8(iE)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = br + 5
	goto a
aH:
	iA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = iA
	goto c
af:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	iv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eJ = 8
	eK = eI << 1
	if uint32(bo) < uint32(eK) {
		goto aI
	}
	bp = bo
aJ:
	if uint32(bp) < uint32(eJ) {
		goto aK
	}
	bq = bp
aL:
	Fn433(m, I+4, eI, iv, bq, eG, eG)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if iw != 1 {
		goto aM
	}
	ix = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn27(m, ix, iy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bp = eK
	goto aJ
aK:
	bq = eJ
	goto aL
aM:
	iz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iz
	m.G0 = I + 16
	goto aH
n:
	iN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(iN+bw))) = 1702195828
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw + 4
	goto a
aN:
	iM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = iM
	goto n
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	iH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = 8
	eR = eP << 1
	if uint32(bt) < uint32(eR) {
		goto aO
	}
	bu = bt
aP:
	if uint32(bu) < uint32(eQ) {
		goto aQ
	}
	bv = bu
aR:
	Fn433(m, J+4, eP, iH, bv, eN, eN)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iI != 1 {
		goto aS
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn27(m, iJ, iK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bu = eR
	goto aP
aQ:
	bv = eQ
	goto aR
aS:
	iL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iL
	m.G0 = J + 16
	goto aN
aB:
	e6 = bz + -1
	iS = base.I32_wrap_i64(bm) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+e6))) = uint8(iS)
	bA = e6
	goto aC
b:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bE + at
	goto a
o:
	if at == 0 {
		bE = aH
		goto b
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	base.MemoryCopy(m, i2+aH, b+aF, at)
	bE = aH
	goto b
aE:
	if aF == 20 {
		bE = aG
		goto b
	}
	aH = aG
	goto o
aT:
	i1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = i1
	goto o
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	iW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = 8
	fc = fa << 1
	if uint32(bB) < uint32(fc) {
		goto aU
	}
	bC = bB
aV:
	if uint32(bC) < uint32(fb) {
		goto aW
	}
	bD = bC
aX:
	Fn433(m, K+4, fa, iW, bD, e8, e8)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if iX != 1 {
		goto aY
	}
	iY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn27(m, iY, iZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bC = fc
	goto aV
aW:
	bD = fb
	goto aX
aY:
	i0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i0
	m.G0 = K + 16
	goto aT
m:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bJ + 1
	je = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jf = 123
	*(*uint8)(unsafe.Add(a, uint32(je+bJ))) = uint8(jf)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	jg = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(jg)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	jh = Fn237(m, l0, b)
	a = m.M
	if jh != 0 {
		goto am
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aJ = b + 40
	fh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if jk == 1 {
		goto aZ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aK)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if jl == 1 {
		fi = N
		goto a0
	}
	jm = *(*int32)(unsafe.Add(a, uint32(N)))
	bK = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if jm != bK {
		bM = bK
		goto a1
	}
	bL = 1
	Fn311(m, N, bK, bL, bL, bL)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bM = jn
a1:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bM + 1
	jo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jp = 44
	*(*uint8)(unsafe.Add(a, uint32(jo+bM))) = uint8(jp)
	jq = *(*int32)(unsafe.Add(a, uint32(aK)))
	fi = jq
a0:
	jr = 2
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(jr)
	Fn316(m, fi, 1086094, 7)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(aK)))
	js = *(*int32)(unsafe.Add(a, uint32(au)))
	bN = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if js != bN {
		bP = bN
		goto a2
	}
	bO = 1
	Fn311(m, au, bN, bO, bO, bO)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(au)+8))
	bP = jt
a2:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bP + 1
	ju = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jv = 58
	*(*uint8)(unsafe.Add(a, uint32(ju+bP))) = uint8(jv)
	jw = *(*int32)(unsafe.Add(a, uint32(aK)))
	Fn316(m, jw, fh, jj)
	a = m.M
	if ji != 0 {
		Fn1868(m, fh)
		a = m.M
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fj&65280 == 0 {
		goto a
	}
	if fj&1 != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jy != bQ {
		bU = bQ
		goto p
	}
	aL = 1
	jz = m.G0
	O = jz - 16
	m.G0 = O
	bR = aL + bQ
	if uint32(aL) <= uint32(bR) {
		goto a3
	}
	fk = 0
	Fn27(m, fk, fk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bJ = jd
	goto m
ax:
	fe = *(*int32)(unsafe.Add(a, uint32(k)))
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ff = 8
	fg = fe << 1
	if uint32(bG) < uint32(fg) {
		goto a5
	}
	bH = bG
a6:
	if uint32(bH) < uint32(ff) {
		goto a7
	}
	bI = bH
a8:
	Fn433(m, L+4, fe, i8, bI, aI, aI)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if i9 != 1 {
		goto a9
	}
	ja = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn27(m, ja, jb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	bH = fg
	goto a6
a7:
	bI = ff
	goto a8
a9:
	jc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = jc
	m.G0 = L + 16
	goto a4
aZ:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bU + 1
	jG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jH = 125
	*(*uint8)(unsafe.Add(a, uint32(jG+bU))) = uint8(jH)
	goto a
ba:
	jF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bU = jF
	goto p
a3:
	fl = *(*int32)(unsafe.Add(a, uint32(l)))
	jA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fm = 8
	fn = fl << 1
	if uint32(bR) < uint32(fn) {
		goto bb
	}
	bS = bR
bc:
	if uint32(bS) < uint32(fm) {
		goto bd
	}
	bT = bS
be:
	Fn433(m, O+4, fl, jA, bT, aL, aL)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if jB != 1 {
		goto bf
	}
	jC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn27(m, jC, jD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bS = fn
	goto bc
bd:
	bT = fm
	goto be
bf:
	jE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = jE
	m.G0 = O + 16
	goto ba
l:
	b0 = aN + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b0
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jR = 91
	*(*uint8)(unsafe.Add(a, uint32(jQ+aN))) = uint8(jR)
	if bV != 0 {
		goto bg
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)))
	if jS != b0 {
		b5 = b0
		goto q
	}
	b1 = 1
	jT = m.G0
	Q = jT - 16
	m.G0 = Q
	b2 = aN + 2
	if uint32(b1) <= uint32(b2) {
		goto bh
	}
	ft = 0
	Fn27(m, ft, ft)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	jP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = jP
	goto l
aw:
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	jK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fr = 8
	fs = fq << 1
	if uint32(bX) < uint32(fs) {
		goto bj
	}
	bY = bX
bk:
	if uint32(bY) < uint32(fr) {
		goto bl
	}
	bZ = bY
bm:
	Fn433(m, P+4, fq, jK, bZ, aM, aM)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if jL != 1 {
		goto bn
	}
	jM = *(*int32)(unsafe.Add(a, uint32(P)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn27(m, jM, jN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	bY = fs
	goto bk
bl:
	bZ = fr
	goto bm
bn:
	jO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = jO
	m.G0 = P + 16
	goto bi
bg:
	Fn317(m, fo, l1)
	a = m.M
	if bV == 1 {
		goto r
	}
	b6 = fo + 16
	fx = bV<<4 + -16
bo:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(n)))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if j2 != b7 {
		cb = b7
		goto s
	}
	aO = 1
	j3 = m.G0
	R = j3 - 16
	m.G0 = R
	b8 = aO + b7
	if uint32(aO) <= uint32(b8) {
		goto bp
	}
	fy = 0
	Fn27(m, fy, fy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b5 + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j1 = 93
	*(*uint8)(unsafe.Add(a, uint32(j0+b5))) = uint8(j1)
	goto a
bq:
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b5 = jZ
	goto q
bh:
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	jU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fv = 8
	fw = fu << 1
	if uint32(b2) < uint32(fw) {
		goto br
	}
	b3 = b2
bs:
	if uint32(b3) < uint32(fv) {
		goto bt
	}
	b4 = b3
bu:
	Fn433(m, Q+4, fu, jU, b4, b1, b1)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if jV != 1 {
		goto bv
	}
	jW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn27(m, jW, jX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	b3 = fw
	goto bs
bt:
	b4 = fv
	goto bu
bv:
	jY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = jY
	m.G0 = Q + 16
	goto bq
r:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	kc = *(*int32)(unsafe.Add(a, uint32(o)))
	cc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if kc != cc {
		cg = cc
		goto t
	}
	aP = 1
	kd = m.G0
	S = kd - 16
	m.G0 = S
	cd = aP + cc
	if uint32(aP) <= uint32(cd) {
		goto bw
	}
	fD = 0
	Fn27(m, fD, fD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cb + 1
	ka = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kb = 44
	*(*uint8)(unsafe.Add(a, uint32(ka+cb))) = uint8(kb)
	Fn317(m, b6, l1)
	a = m.M
	fC = fx + -16
	if fC != 0 {
		b6 = b6 + 16
		fx = fC
		goto bo
	}
	goto bx
by:
	j9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = j9
	goto s
bp:
	fz = *(*int32)(unsafe.Add(a, uint32(n)))
	j4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fA = 8
	fB = fz << 1
	if uint32(b8) < uint32(fB) {
		goto bz
	}
	b9 = b8
bA:
	if uint32(b9) < uint32(fA) {
		goto bB
	}
	ca = b9
bC:
	Fn433(m, R+4, fz, j4, ca, aO, aO)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if j5 != 1 {
		goto bD
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn27(m, j6, j7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	b9 = fB
	goto bA
bB:
	ca = fA
	goto bC
bD:
	j8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j8
	m.G0 = R + 16
	goto by
t:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cg + 1
	kk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kl = 93
	*(*uint8)(unsafe.Add(a, uint32(kk+cg))) = uint8(kl)
	goto a
bE:
	kj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cg = kj
	goto t
bw:
	fE = *(*int32)(unsafe.Add(a, uint32(o)))
	ke = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fF = 8
	fG = fE << 1
	if uint32(cd) < uint32(fG) {
		goto bF
	}
	ce = cd
bG:
	if uint32(ce) < uint32(fF) {
		goto bH
	}
	cf = ce
bI:
	Fn433(m, S+4, fE, ke, cf, aP, aP)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if kf != 1 {
		goto bJ
	}
	kg = *(*int32)(unsafe.Add(a, uint32(S)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn27(m, kg, kh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	ce = fG
	goto bG
bH:
	cf = fF
	goto bI
bJ:
	ki = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ki
	m.G0 = S + 16
	goto bE
au:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fI = ax << 2
	ay = Fn1865(m, fI)
	a = m.M
	if ay == 0 {
		goto al
	}
	fJ = (ax + -1) & 268435455
	fK = fJ + 1
	fL = 7
	ch = fK & fL
	if uint32(fJ) < uint32(fL) {
		fN = fH
		cj = 0
		goto bK
	}
	g = fH
	ci = 0
bL:
	H = ay + ci<<2
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = g + 112
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g + 96
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = g + 80
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = g + 64
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g + 48
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g + 32
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	fM = g + 128
	aQ = ci + 8
	if aQ != fK&536870904 {
		g = fM
		ci = aQ
		goto bL
	}
	if ch == 0 {
		aR = ay
		cm = aQ
		goto j
	}
	fN = fM
	cj = aQ
bK:
	ck = ay + cj<<2
	fO = ch
	cl = fN
bM:
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	fP = fO + -1
	if fP != 0 {
		ck = ck + 4
		fO = fP
		cl = cl + 16
		goto bM
	}
	aR = ay
	cm = cj + ch
	goto j
k:
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cr + fU
	ku = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kv = 123
	*(*uint8)(unsafe.Add(a, uint32(ku+cr))) = uint8(kv)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	kw = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(kw)
	Fn445(m, b+48, 1086405, b)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if fV&fU != 0 {
		goto ak
	}
	if fV&65280 == 0 {
		goto u
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(q)))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ky != cs {
		cw = cs
		goto v
	}
	aT = 1
	kz = m.G0
	U = kz - 16
	m.G0 = U
	ct = aT + cs
	if uint32(aT) <= uint32(ct) {
		goto bN
	}
	fW = 0
	Fn27(m, fW, fW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	kt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cr = kt
	goto k
av:
	fR = *(*int32)(unsafe.Add(a, uint32(p)))
	ko = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fS = 8
	fT = fR << 1
	if uint32(co) < uint32(fT) {
		goto bP
	}
	cp = co
bQ:
	if uint32(cp) < uint32(fS) {
		goto bR
	}
	cq = cp
bS:
	Fn433(m, T+4, fR, ko, cq, aS, aS)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if kp != 1 {
		goto bT
	}
	kq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn27(m, kq, kr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	cp = fT
	goto bQ
bR:
	cq = fS
	goto bS
bT:
	ks = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ks
	m.G0 = T + 16
	goto bO
u:
	if ax == 0 {
		goto a
	}
	Fn1868(m, aR)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cw + 1
	kG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kH = 125
	*(*uint8)(unsafe.Add(a, uint32(kG+cw))) = uint8(kH)
	goto u
bU:
	kF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cw = kF
	goto v
bN:
	fX = *(*int32)(unsafe.Add(a, uint32(q)))
	kA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fY = 8
	fZ = fX << 1
	if uint32(ct) < uint32(fZ) {
		goto bV
	}
	cu = ct
bW:
	if uint32(cu) < uint32(fY) {
		goto bX
	}
	cv = cu
bY:
	Fn433(m, U+4, fX, kA, cv, aT, aT)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if kB != 1 {
		goto bZ
	}
	kC = *(*int32)(unsafe.Add(a, uint32(U)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn27(m, kC, kD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	cu = fZ
	goto bW
bX:
	cv = fY
	goto bY
bZ:
	kE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = kE
	m.G0 = U + 16
	goto bU
ar:
	f0 = kI
	goto as
i:
	f7 = 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cC + f7
	kR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kS = 123
	*(*uint8)(unsafe.Add(a, uint32(kR+cC))) = uint8(kS)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	kT = 256
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(kT)
	Fn445(m, b, 1086401, b+48)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if f8&f7 != 0 {
		goto aj
	}
	if f8&65280 == 0 {
		goto w
	}
	kU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(s)))
	cD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if kV != cD {
		cH = cD
		goto x
	}
	aW = 1
	kW = m.G0
	W = kW - 16
	m.G0 = W
	cE = aW + cD
	if uint32(aW) <= uint32(cE) {
		goto b0
	}
	f9 = 0
	Fn27(m, f9, f9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	kQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cC = kQ
	goto i
at:
	f4 = *(*int32)(unsafe.Add(a, uint32(r)))
	kL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f5 = 8
	f6 = f4 << 1
	if uint32(cz) < uint32(f6) {
		goto b2
	}
	cA = cz
b3:
	if uint32(cA) < uint32(f5) {
		goto b4
	}
	cB = cA
b5:
	Fn433(m, V+4, f4, kL, cB, aV, aV)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if kM != 1 {
		goto b6
	}
	kN = *(*int32)(unsafe.Add(a, uint32(V)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn27(m, kN, kO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	cA = f6
	goto b3
b4:
	cB = f5
	goto b5
b6:
	kP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = kP
	m.G0 = V + 16
	goto b1
w:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if k5 == 0 {
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1868(m, k6)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cH + 1
	k3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k4 = 125
	*(*uint8)(unsafe.Add(a, uint32(k3+cH))) = uint8(k4)
	goto w
b7:
	k2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cH = k2
	goto x
b0:
	ga = *(*int32)(unsafe.Add(a, uint32(s)))
	kX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gb = 8
	gc = ga << 1
	if uint32(cE) < uint32(gc) {
		goto b8
	}
	cF = cE
b9:
	if uint32(cF) < uint32(gb) {
		goto ca
	}
	cG = cF
cb:
	Fn433(m, W+4, ga, kX, cG, aW, aW)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if kY != 1 {
		goto cc
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn27(m, kZ, k0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	cF = gc
	goto b9
ca:
	cG = gb
	goto cb
cc:
	k1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = cG
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k1
	m.G0 = W + 16
	goto b7
h:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cO + 1
	lg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lh = 123
	*(*uint8)(unsafe.Add(a, uint32(lg+cO))) = uint8(lh)
	li = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn316(m, li, 1086397, 4)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	lj = *(*int32)(unsafe.Add(a, uint32(u)))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if lj != cP {
		cT = cP
		goto y
	}
	aY = 1
	lk = m.G0
	Y = lk - 16
	m.G0 = Y
	cQ = aY + cP
	if uint32(aY) <= uint32(cQ) {
		goto cd
	}
	gl = 0
	Fn27(m, gl, gl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	lf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cO = lf
	goto h
aq:
	gi = *(*int32)(unsafe.Add(a, uint32(t)))
	la = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gj = 8
	gk = gi << 1
	if uint32(cL) < uint32(gk) {
		goto cf
	}
	cM = cL
cg:
	if uint32(cM) < uint32(gj) {
		goto ch
	}
	cN = cM
ci:
	Fn433(m, X+4, gi, la, cN, aX, aX)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if lb != 1 {
		goto cj
	}
	lc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn27(m, lc, ld)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	cM = gk
	goto cg
ch:
	cN = gj
	goto ci
cj:
	le = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = le
	m.G0 = X + 16
	goto ce
y:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cT + 1
	lr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ls = 58
	*(*uint8)(unsafe.Add(a, uint32(lr+cT))) = uint8(ls)
	cU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	lt = *(*int32)(unsafe.Add(a, uint32(c)))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lt != cV {
		aA = cV
		goto z
	}
	aZ = 1
	lu = m.G0
	Z = lu - 16
	m.G0 = Z
	cW = aZ + cV
	if uint32(aZ) <= uint32(cW) {
		goto ck
	}
	gq = 0
	Fn27(m, gq, gq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	lq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cT = lq
	goto y
cd:
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	ll = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gn = 8
	gp = gm << 1
	if uint32(cQ) < uint32(gp) {
		goto cm
	}
	cR = cQ
cn:
	if uint32(cR) < uint32(gn) {
		goto co
	}
	cS = cR
cp:
	Fn433(m, Y+4, gm, ll, cS, aY, aY)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if lm != 1 {
		goto cq
	}
	ln = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn27(m, ln, lo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	cR = gp
	goto cn
co:
	cS = gn
	goto cp
cq:
	lp = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = lp
	m.G0 = Y + 16
	goto cl
z:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	lB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lC = 91
	*(*uint8)(unsafe.Add(a, uint32(lB+aA))) = uint8(lC)
	if cU == 0 {
		goto cr
	}
	lD = *(*int32)(unsafe.Add(a, uint32(c)))
	if lD != aB {
		c3 = aB
		goto A
	}
	cZ = 1
	lE = m.G0
	aa = lE - 16
	m.G0 = aa
	c0 = aA + 2
	if uint32(cZ) <= uint32(c0) {
		goto cs
	}
	gu = 0
	Fn27(m, gu, gu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	lA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = lA
	goto z
ck:
	gr = *(*int32)(unsafe.Add(a, uint32(c)))
	lv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = 8
	gt = gr << 1
	if uint32(cW) < uint32(gt) {
		goto cu
	}
	cX = cW
cv:
	if uint32(cX) < uint32(gs) {
		goto cw
	}
	cY = cX
cx:
	Fn433(m, Z+4, gr, lv, cY, aZ, aZ)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if lw != 1 {
		goto cy
	}
	lx = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn27(m, lx, ly)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	cX = gt
	goto cv
cw:
	cY = gs
	goto cx
cy:
	lz = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lz
	m.G0 = Z + 16
	goto ct
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	nb = *(*int32)(unsafe.Add(a, uint32(C)))
	dI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if nb != dI {
		dM = dI
		goto C
	}
	a8 = 1
	nc = m.G0
	aj = nc - 16
	m.G0 = aj
	dJ = a8 + dI
	if uint32(a8) <= uint32(dJ) {
		goto cz
	}
	g6 = 0
	Fn27(m, g6, g6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if m1 != aB {
		dH = aB
		goto D
	}
	dD = 1
	m2 = m.G0
	ai = m2 - 16
	m.G0 = ai
	dE = aA + 2
	if uint32(dD) <= uint32(dE) {
		goto cA
	}
	g2 = 0
	Fn27(m, g2, g2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c3 + 1
	lL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lM = 91
	*(*uint8)(unsafe.Add(a, uint32(lL+c3))) = uint8(lM)
	lN = *(*int32)(unsafe.Add(a, uint32(az)))
	Fn317(m, lN, l1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	lO = *(*int32)(unsafe.Add(a, uint32(v)))
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lO != c4 {
		c8 = c4
		goto E
	}
	a0 = 1
	lP = m.G0
	ab = lP - 16
	m.G0 = ab
	c5 = a0 + c4
	if uint32(a0) <= uint32(c5) {
		goto cB
	}
	gy = 0
	Fn27(m, gy, gy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	lK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c3 = lK
	goto A
cs:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = 8
	gx = gv << 1
	if uint32(c0) < uint32(gx) {
		goto cD
	}
	c1 = c0
cE:
	if uint32(c1) < uint32(gw) {
		goto cF
	}
	c2 = c1
cG:
	Fn433(m, aa+4, gv, lF, c2, cZ, cZ)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if lG != 1 {
		goto cH
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn27(m, lH, lI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	c1 = gx
	goto cE
cF:
	c2 = gw
	goto cG
cH:
	lJ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lJ
	m.G0 = aa + 16
	goto cC
E:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c8 + 1
	lW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lX = 44
	*(*uint8)(unsafe.Add(a, uint32(lW+c8))) = uint8(lX)
	lY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Fn317(m, lY, l1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	lZ = *(*int32)(unsafe.Add(a, uint32(w)))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if lZ != c9 {
		dd = c9
		goto F
	}
	a1 = 1
	l2 = m.G0
	ac = l2 - 16
	m.G0 = ac
	da = a1 + c9
	if uint32(a1) <= uint32(da) {
		goto cI
	}
	gC = 0
	Fn27(m, gC, gC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	lV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c8 = lV
	goto E
cB:
	gz = *(*int32)(unsafe.Add(a, uint32(v)))
	lQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gA = 8
	gB = gz << 1
	if uint32(c5) < uint32(gB) {
		goto cK
	}
	c6 = c5
cL:
	if uint32(c6) < uint32(gA) {
		goto cM
	}
	c7 = c6
cN:
	Fn433(m, ab+4, gz, lQ, c7, a0, a0)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if lR != 1 {
		goto cO
	}
	lS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn27(m, lS, lT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	c6 = gB
	goto cL
cM:
	c7 = gA
	goto cN
cO:
	lU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = lU
	m.G0 = ab + 16
	goto cJ
F:
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dd + gG
	l9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ma = 93
	*(*uint8)(unsafe.Add(a, uint32(l9+dd))) = uint8(ma)
	if cU == gG {
		goto G
	}
	a2 = az + 8
cP:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	mb = *(*int32)(unsafe.Add(a, uint32(x)))
	de = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if mb != de {
		di = de
		goto H
	}
	a3 = 1
	mc = m.G0
	ad = mc - 16
	m.G0 = ad
	df = a3 + de
	if uint32(a3) <= uint32(df) {
		goto cQ
	}
	gH = 0
	Fn27(m, gH, gH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	l8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dd = l8
	goto F
cI:
	gD = *(*int32)(unsafe.Add(a, uint32(w)))
	l3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gE = 8
	gF = gD << 1
	if uint32(da) < uint32(gF) {
		goto cS
	}
	db = da
cT:
	if uint32(db) < uint32(gE) {
		goto cU
	}
	dc = db
cV:
	Fn433(m, ac+4, gD, l3, dc, a1, a1)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if l4 != 1 {
		goto cW
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	l6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn27(m, l5, l6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	db = gF
	goto cT
cU:
	dc = gE
	goto cV
cW:
	l7 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l7
	m.G0 = ac + 16
	goto cR
G:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	mR = *(*int32)(unsafe.Add(a, uint32(B)))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if mR != dy {
		dC = dy
		goto I
	}
	a7 = 1
	mS = m.G0
	ah = mS - 16
	m.G0 = ah
	dz = a7 + dy
	if uint32(a7) <= uint32(dz) {
		goto cX
	}
	gY = 0
	Fn27(m, gY, gY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = di + 1
	mj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mk = 44
	*(*uint8)(unsafe.Add(a, uint32(mj+di))) = uint8(mk)
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ml = *(*int32)(unsafe.Add(a, uint32(y)))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ml != dj {
		dn = dj
		goto J
	}
	a4 = 1
	mm = m.G0
	ae = mm - 16
	m.G0 = ae
	dk = a4 + dj
	if uint32(a4) <= uint32(dk) {
		goto cZ
	}
	gL = 0
	Fn27(m, gL, gL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	mi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	di = mi
	goto H
cQ:
	gI = *(*int32)(unsafe.Add(a, uint32(x)))
	md = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gJ = 8
	gK = gI << 1
	if uint32(df) < uint32(gK) {
		goto c1
	}
	dg = df
c2:
	if uint32(dg) < uint32(gJ) {
		goto c3
	}
	dh = dg
c4:
	Fn433(m, ad+4, gI, md, dh, a3, a3)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if me != 1 {
		goto c5
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mg = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Fn27(m, mf, mg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	dg = gK
	goto c2
c3:
	dh = gJ
	goto c4
c5:
	mh = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = mh
	m.G0 = ad + 16
	goto c0
J:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dn + 1
	mt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mu = 91
	*(*uint8)(unsafe.Add(a, uint32(mt+dn))) = uint8(mu)
	mv = *(*int32)(unsafe.Add(a, uint32(a2)))
	Fn317(m, mv, l1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	mw = *(*int32)(unsafe.Add(a, uint32(z)))
	do = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if mw != do {
		ds = do
		goto K
	}
	a5 = 1
	mx = m.G0
	af = mx - 16
	m.G0 = af
	dp = a5 + do
	if uint32(a5) <= uint32(dp) {
		goto c6
	}
	gP = 0
	Fn27(m, gP, gP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	ms = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dn = ms
	goto J
cZ:
	gM = *(*int32)(unsafe.Add(a, uint32(y)))
	mn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gN = 8
	gO = gM << 1
	if uint32(dk) < uint32(gO) {
		goto c8
	}
	dl = dk
c9:
	if uint32(dl) < uint32(gN) {
		goto da
	}
	dm = dl
db:
	Fn433(m, ae+4, gM, mn, dm, a4, a4)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if mo != 1 {
		goto dc
	}
	mp = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn27(m, mp, mq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	dl = gO
	goto c9
da:
	dm = gN
	goto db
dc:
	mr = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = mr
	m.G0 = ae + 16
	goto c7
K:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ds + 1
	mE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mF = 44
	*(*uint8)(unsafe.Add(a, uint32(mE+ds))) = uint8(mF)
	mG = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	Fn317(m, mG, l1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	mH = *(*int32)(unsafe.Add(a, uint32(A)))
	dt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if mH != dt {
		dx = dt
		goto L
	}
	a6 = 1
	mI = m.G0
	ag = mI - 16
	m.G0 = ag
	du = a6 + dt
	if uint32(a6) <= uint32(du) {
		goto dd
	}
	gT = 0
	Fn27(m, gT, gT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	mD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ds = mD
	goto K
c6:
	gQ = *(*int32)(unsafe.Add(a, uint32(z)))
	my = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gR = 8
	gS = gQ << 1
	if uint32(dp) < uint32(gS) {
		goto df
	}
	dq = dp
dg:
	if uint32(dq) < uint32(gR) {
		goto dh
	}
	dr = dq
di:
	Fn433(m, af+4, gQ, my, dr, a5, a5)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if mz != 1 {
		goto dj
	}
	mA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn27(m, mA, mB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	dq = gS
	goto dg
dh:
	dr = gR
	goto di
dj:
	mC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = dr
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = mC
	m.G0 = af + 16
	goto de
L:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dx + 1
	mP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mQ = 93
	*(*uint8)(unsafe.Add(a, uint32(mP+dx))) = uint8(mQ)
	gX = a2 + 8
	if gX != az+cU<<3 {
		a2 = gX
		goto cP
	}
	goto cY
dk:
	mO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dx = mO
	goto L
dd:
	gU = *(*int32)(unsafe.Add(a, uint32(A)))
	mJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gV = 8
	gW = gU << 1
	if uint32(du) < uint32(gW) {
		goto dl
	}
	dv = du
dm:
	if uint32(dv) < uint32(gV) {
		goto dn
	}
	dw = dv
do:
	Fn433(m, ag+4, gU, mJ, dw, a6, a6)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if mK != 1 {
		goto dp
	}
	mL = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn27(m, mL, mM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	dv = gW
	goto dm
dn:
	dw = gV
	goto do
dp:
	mN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = dw
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = mN
	m.G0 = ag + 16
	goto dk
I:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dC + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m0 = 93
	*(*uint8)(unsafe.Add(a, uint32(mZ+dC))) = uint8(m0)
	goto B
dq:
	mY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dC = mY
	goto I
cX:
	gZ = *(*int32)(unsafe.Add(a, uint32(B)))
	mT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g0 = 8
	g1 = gZ << 1
	if uint32(dz) < uint32(g1) {
		goto dr
	}
	dA = dz
ds:
	if uint32(dA) < uint32(g0) {
		goto dt
	}
	dB = dA
du:
	Fn433(m, ah+4, gZ, mT, dB, a7, a7)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if mU != 1 {
		goto dv
	}
	mV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	Fn27(m, mV, mW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	dA = g1
	goto ds
dt:
	dB = g0
	goto du
dv:
	mX = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = dB
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = mX
	m.G0 = ah + 16
	goto dq
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dH + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = 93
	*(*uint8)(unsafe.Add(a, uint32(m9+dH))) = uint8(na)
	goto B
dw:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dH = m8
	goto D
cA:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = 8
	g5 = g3 << 1
	if uint32(dE) < uint32(g5) {
		goto dx
	}
	dF = dE
dy:
	if uint32(dF) < uint32(g4) {
		goto dz
	}
	dG = dF
dA:
	Fn433(m, ai+4, g3, m3, dG, dD, dD)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if m4 != 1 {
		goto dB
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	Fn27(m, m5, m6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	dF = g5
	goto dy
dz:
	dG = g4
	goto dA
dB:
	m7 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = m7
	m.G0 = ai + 16
	goto dw
C:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dM + 1
	nj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nk = 125
	*(*uint8)(unsafe.Add(a, uint32(nj+dM))) = uint8(nk)
	nl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if nl == 0 {
		goto a
	}
	Fn1868(m, az)
	a = m.M
	goto a
dC:
	ni = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dM = ni
	goto C
cz:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)))
	nd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g8 = 8
	g9 = g7 << 1
	if uint32(dJ) < uint32(g9) {
		goto dD
	}
	dK = dJ
dE:
	if uint32(dK) < uint32(g8) {
		goto dF
	}
	dL = dK
dG:
	Fn433(m, aj+4, g7, nd, dL, a8, a8)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ne != 1 {
		goto dH
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	Fn27(m, nf, ng)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	dK = g9
	goto dE
dF:
	dL = g8
	goto dG
dH:
	nh = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = dL
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = nh
	m.G0 = aj + 16
	goto dC
g:
	dR = ba + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dR
	nu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nv = 123
	*(*uint8)(unsafe.Add(a, uint32(nu+ba))) = uint8(nv)
	if ha != 0 {
		goto dI
	}
	nw = *(*int32)(unsafe.Add(a, uint32(f)))
	if nw != dR {
		dW = dR
		goto M
	}
	dS = 1
	nx = m.G0
	al = nx - 16
	m.G0 = al
	dT = ba + 2
	if uint32(dS) <= uint32(dT) {
		goto dJ
	}
	hf = 0
	Fn27(m, hf, hf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	nt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ba = nt
	goto g
ao:
	hc = *(*int32)(unsafe.Add(a, uint32(f)))
	no = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hd = 8
	he = hc << 1
	if uint32(dO) < uint32(he) {
		goto dL
	}
	dP = dO
dM:
	if uint32(dP) < uint32(hd) {
		goto dN
	}
	dQ = dP
dO:
	Fn433(m, ak+4, hc, no, dQ, a9, a9)
	a = m.M
	np = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if np != 1 {
		goto dP
	}
	nq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	Fn27(m, nq, nr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	dP = he
	goto dM
dN:
	dQ = hd
	goto dO
dP:
	ns = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ns
	m.G0 = ak + 16
	goto dK
dI:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if hj == 0 {
		goto d
	}
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = hj
	bb = 0
	am = nG
	hk = ha
	hl = 1
dQ:
	if bb == 0 {
		goto dR
	}
	bc = bb
	dZ = aC
	d0 = am
dS:
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+314)))
	if uint32(nO) <= uint32(d0) {
		goto dT
	}
	aD = bc
	aE = d0
	av = dZ
dU:
	if av != 0 {
		goto dV
	}
	d2 = aD
	d3 = aE + 1
N:
	hV = aD + aE*12
	nX = *(*int32)(unsafe.Add(a, uint32(hV+188)))
	nY = *(*int32)(unsafe.Add(a, uint32(hV+184)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hl&1 != 0 {
		h0 = h
		goto O
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(h)))
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if nZ != d4 {
		d8 = d4
		goto P
	}
	be = 1
	n0 = m.G0
	an = n0 - 16
	m.G0 = an
	d5 = be + d4
	if uint32(be) <= uint32(d5) {
		goto dW
	}
	hW = 0
	Fn27(m, hW, hW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dW + 1
	nE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nF = 125
	*(*uint8)(unsafe.Add(a, uint32(nE+dW))) = uint8(nF)
	goto a
dX:
	nD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dW = nD
	goto M
dJ:
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	ny = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hh = 8
	hi = hg << 1
	if uint32(dT) < uint32(hi) {
		goto dY
	}
	dU = dT
dZ:
	if uint32(dU) < uint32(hh) {
		goto d0
	}
	dV = dU
d1:
	Fn433(m, al+4, hg, ny, dV, dS, dS)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if nz != 1 {
		goto d2
	}
	nA = *(*int32)(unsafe.Add(a, uint32(al)+8))
	nB = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Fn27(m, nA, nB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	dU = hi
	goto dZ
d0:
	dV = hh
	goto d1
d2:
	nC = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = dV
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = nC
	m.G0 = al + 16
	goto dX
dR:
	hm = 0
	if am == hm {
		dY = aC
		goto Q
	}
	hn = am & 7
	if hn == 0 {
		hv = am
		dX = aC
		goto d3
	}
	ho = am
	hp = hn
	hq = aC
d4:
	hr = -1
	hs = ho + hr
	ht = *(*int32)(unsafe.Add(a, uint32(hq)+320))
	hu = hp + hr
	if hu != 0 {
		ho = hs
		hp = hu
		hq = ht
		goto d4
	}
	hv = hs
	dX = ht
d3:
	if uint32(am) < 8 {
		dY = dX
		goto Q
	}
	hw = hv
	hx = dX
d5:
	nH = *(*int32)(unsafe.Add(a, uint32(hx)+320))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+320))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+320))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+320))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+320))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+320))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+320))
	hy = *(*int32)(unsafe.Add(a, uint32(nN)+320))
	hz = hw + -8
	if hz != 0 {
		hw = hz
		hx = hy
		goto d5
	}
	dY = hy
Q:
	bc = dY
	dZ = hm
	d0 = 0
	goto dS
dT:
	d1 = bc
	hA = dZ
d6:
	bd = *(*int32)(unsafe.Add(a, uint32(d1)+176))
	if bd == 0 {
		goto ai
	}
	hB = hA + 1
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(d1)+312)))
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+314)))
	if uint32(nP) <= uint32(hC) {
		d1 = bd
		hA = hB
		goto d6
	}
	aD = bd
	aE = hC
	av = hB
	goto dU
dV:
	hD = aD + aE<<2 + 324
	hE = av & 7
	if hE != 0 {
		goto d7
	}
	hN = av
	hO = hD
	hP = bb
d8:
	hQ = 0
	if uint32(av) < 8 {
		d2 = hP
		d3 = hQ
		goto N
	}
	hR = hN
	hS = hO
d9:
	nQ = *(*int32)(unsafe.Add(a, uint32(hS)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+320))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+320))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+320))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+320))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+320))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+320))
	hT = *(*int32)(unsafe.Add(a, uint32(nW)+320))
	hU = hR + -8
	if hU != 0 {
		hR = hU
		hS = hT + 320
		goto d9
	}
	d2 = hT
	d3 = hQ
	goto N
d7:
	hF = av
	hG = hD
	hH = hE
ea:
	hI = -1
	hJ = hF + hI
	hK = *(*int32)(unsafe.Add(a, uint32(hG)))
	hL = hK + 320
	hM = hH + hI
	if hM != 0 {
		hF = hJ
		hG = hL
		hH = hM
		goto ea
	}
	hN = hJ
	hO = hL
	hP = hK
	goto d8
O:
	Fn316(m, h0, nY, nX)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	oa = *(*int32)(unsafe.Add(a, uint32(D)))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if oa != d9 {
		ed = d9
		goto R
	}
	bf = 1
	ob = m.G0
	ao = ob - 16
	m.G0 = ao
	ea = bf + d9
	if uint32(bf) <= uint32(ea) {
		goto eb
	}
	h1 = 0
	Fn27(m, h1, h1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d8 + 1
	n7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n8 = 44
	*(*uint8)(unsafe.Add(a, uint32(n7+d8))) = uint8(n8)
	n9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h0 = n9
	goto O
ec:
	n6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d8 = n6
	goto P
dW:
	hX = *(*int32)(unsafe.Add(a, uint32(h)))
	n1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hY = 8
	hZ = hX << 1
	if uint32(d5) < uint32(hZ) {
		goto ed
	}
	d6 = d5
ee:
	if uint32(d6) < uint32(hY) {
		goto ef
	}
	d7 = d6
eg:
	Fn433(m, an+4, hX, n1, d7, be, be)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if n2 != 1 {
		goto eh
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	n4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	Fn27(m, n3, n4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	d6 = hZ
	goto ee
ef:
	d7 = hY
	goto eg
eh:
	n5 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n5
	m.G0 = an + 16
	goto ec
R:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ed + 1
	oi = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oj = 58
	*(*uint8)(unsafe.Add(a, uint32(oi+ed))) = uint8(oj)
	Fn317(m, aD+aE<<4, l1)
	a = m.M
	h5 = 0
	h6 = hk + -1
	if h6 != 0 {
		aC = h5
		bb = d2
		am = d3
		hk = h6
		hl = h5
		goto dQ
	}
	goto d
ei:
	oh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ed = oh
	goto R
eb:
	h2 = *(*int32)(unsafe.Add(a, uint32(D)))
	oc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h3 = 8
	h4 = h2 << 1
	if uint32(ea) < uint32(h4) {
		goto ej
	}
	eb = ea
ek:
	if uint32(eb) < uint32(h3) {
		goto el
	}
	ec = eb
em:
	Fn433(m, ao+4, h2, oc, ec, bf, bf)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if od != 1 {
		goto en
	}
	oe = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	of = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	Fn27(m, oe, of)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	eb = h4
	goto ek
el:
	ec = h3
	goto em
en:
	og = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = og
	m.G0 = ao + 16
	goto ei
f:
	ib = 1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ei + ib
	ou = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ov = 123
	*(*uint8)(unsafe.Add(a, uint32(ou+ei))) = uint8(ov)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	ow = 256
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ow)
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ox == ib {
		goto eo
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if oy == 1 {
		ic = aq
		goto ep
	}
	oz = *(*int32)(unsafe.Add(a, uint32(aq)))
	ej = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if oz != ej {
		el = ej
		goto eq
	}
	ek = 1
	Fn311(m, aq, ej, ek, ek, ek)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	el = oA
eq:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = el + 1
	oB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	oC = 44
	*(*uint8)(unsafe.Add(a, uint32(oB+el))) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(bh)))
	ic = oD
ep:
	oE = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(oE)
	Fn316(m, ic, 1084426, 15)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(bh)))
	oF = *(*int32)(unsafe.Add(a, uint32(aw)))
	em = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if oF != em {
		eo = em
		goto er
	}
	en = 1
	Fn311(m, aw, em, en, en, en)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eo = oG
er:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = eo + 1
	oH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	oI = 58
	*(*uint8)(unsafe.Add(a, uint32(oH+eo))) = uint8(oI)
	oJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	Fn316(m, oJ, ol, ok)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)))
	if id&1 != 0 {
		goto ah
	}
	if id&65280 == 0 {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(F)))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if oL != ep {
		et = ep
		goto S
	}
	bi = 1
	oM = m.G0
	ar = oM - 16
	m.G0 = ar
	eq = bi + ep
	if uint32(bi) <= uint32(eq) {
		goto es
	}
	ie = 0
	Fn27(m, ie, ie)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	ot = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ei = ot
	goto f
an:
	h8 = *(*int32)(unsafe.Add(a, uint32(E)))
	oo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h9 = 8
	ia = h8 << 1
	if uint32(ef) < uint32(ia) {
		goto eu
	}
	eg = ef
ev:
	if uint32(eg) < uint32(h9) {
		goto ew
	}
	eh = eg
ex:
	Fn433(m, ap+4, h8, oo, eh, bg, bg)
	a = m.M
	op = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if op != 1 {
		goto ey
	}
	oq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	or = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	Fn27(m, oq, or)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	eg = ia
	goto ev
ew:
	eh = h9
	goto ex
ey:
	os = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = eh
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = os
	m.G0 = ap + 16
	goto et
eo:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = et + 1
	oT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	oU = 125
	*(*uint8)(unsafe.Add(a, uint32(oT+et))) = uint8(oU)
	goto a
ez:
	oS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	et = oS
	goto S
es:
	ig = *(*int32)(unsafe.Add(a, uint32(F)))
	oN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ih = 8
	ii = ig << 1
	if uint32(eq) < uint32(ii) {
		goto eA
	}
	er = eq
eB:
	if uint32(er) < uint32(ih) {
		goto eC
	}
	es = er
eD:
	Fn433(m, ar+4, ig, oN, es, bi, bi)
	a = m.M
	oO = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if oO != 1 {
		goto eE
	}
	oP = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Fn27(m, oP, oQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	er = ii
	goto eB
eC:
	es = ih
	goto eD
eE:
	oR = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = es
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = oR
	m.G0 = ar + 16
	goto ez
e:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ey + 1
	o4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o5 = 125
	*(*uint8)(unsafe.Add(a, uint32(o4+ey))) = uint8(o5)
	goto a
eF:
	o3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ey = o3
	goto e
ag:
	il = *(*int32)(unsafe.Add(a, uint32(G)))
	oY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	im = 8
	in = il << 1
	if uint32(ev) < uint32(in) {
		goto eG
	}
	ew = ev
eH:
	if uint32(ew) < uint32(im) {
		goto eI
	}
	ex = ew
eJ:
	Fn433(m, as+4, il, oY, ex, bj, bj)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if oZ != 1 {
		goto eK
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	o1 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Fn27(m, o0, o1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	ew = in
	goto eH
eI:
	ex = im
	goto eJ
eK:
	o2 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o2
	m.G0 = as + 16
	goto eF
}
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a5, g, o, af, ag, ah, ai, aj, i, ak, al, am, p, d, q, an int32
	var ao, r, s, b, ap, a6, aq, E, F, ar, a7, as, at, G, H, au int32
	var a8, av, f, aw, I, ax, j, k, ay, az, aA, aB, aC, l, aD, aE int32
	var aF, J, aG, aH, t, aI, K, L, aJ, n, N, u, a9, O, aK, c int32
	var e, v, h, aL, aM, P, ba, aN, Q, R, aO, w, x, y, z, S int32
	var bb, T, U, A, aP, aQ, B, aR, aS, V, W, X, bc, Y, Z, aa int32
	var ab, C, ac, aT, aU, ad, aV, aW, aX, ae, D, aY, aZ int32
	var a0, a1, a2, a3, bd, be, bf, bg, a4, bh, bi, bj, bk int64
	_ = ba
	a5 = m.G0
	g = a5 - 336
	m.G0 = g
	if uint32(l1) < 2 {
		goto c
	}
	a0 = 4611686018427387904
	a1 = base.I64_extend_i32_u(l1)
	a2 = base.I64_div_u_s(a0, a1)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	af = base.I32_clz(l1|o) ^ 31
	ag = af - int32(uint32(af)>>(uint(o)%32))
	i = int32(uint32(int32(int64(o<<(uint(ag)%32))+int64(int32(uint32(l1)>>(uint(ag)%32))))) >> (uint(o) % 32))
k:
	a3 = a2 + base.I64_extend_i32_u(base.B2i32(a2*a1 != a0))
	ak = l0 + -16
	al = l0 + 16
	am = 0
	p = 1
	d = am
	q = am
l:
	an = 0
	ao = base.B2i32(uint32(d) < uint32(l1))
	if ao == an {
		K = an
		L = 1
		goto m
	}
	r = d << 4
	s = l0 + r
	b = l1 - d
	if uint32(b) < uint32(i) {
		goto d
	}
	if 2 <= uint32(b) {
		goto n
	}
	l = b
a:
	aD = 1
	t = l<<(uint(aD)%32) | aD
e:
	aI = 1
	a4 = base.I64_extend_i32_u(d)
	K = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(t)>>(uint(aI)%32))+d)+a4)*a3 ^ (base.I64_extend_i32_u(d-int32(uint32(p)>>(uint(aI)%32)))+a4)*a3))
	L = t
m:
	if uint32(q) < 2 {
		aW = p
		aX = q
		goto f
	}
	aJ = d << 4
	n = p
	N = q
o:
	u = N + -1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+u))))
	if uint32(a9) < uint32(K) {
		aW = n
		aX = N
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g+4+u<<2)))
	aK = 1
	c = int32(uint32(O) >> (uint(aK) % 32))
	e = int32(uint32(n) >> (uint(aK) % 32))
	v = c + e
	if uint32(l3) < uint32(v) {
		goto p
	}
	if (O|n)&1 == 0 {
		goto q
	}
p:
	h = l0 + (d-v)<<4
	if O&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aM = 1
	Fn430(m, h+c<<4, e, l2, l3, base.I32_clz(e|aM)<<(uint(aM)%32)^62, 0, l5)
	a = m.M
t:
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(e) {
		goto u
	}
	P = e
v:
	if uint32(l3) < uint32(P) {
		goto b
	}
	ba = base.B2i32(uint32(e) < uint32(c))
	aN = 4
	Q = h + c<<(uint(aN)%32)
	R = P << (uint(aN) % 32)
	if R == 0 {
		goto w
	}
	if uint32(e) < uint32(c) {
		goto x
	}
	aO = h
y:
	base.MemoryCopy(m, l2, aO, R)
w:
	w = l2 + R
	if uint32(e) < uint32(c) {
		goto z
	}
	x = Q
	y = h
	z = l2
A:
	S = Fn421(m, x, z)
	a = m.M
	bb = base.B2i32(-1 < S<<24)
	if -1 < S<<24 {
		goto B
	}
	T = x
C:
	bh = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bi
	U = y + 16
	A = z + bb<<4
	if A == w {
		ab = U
		C = A
		ac = w
		goto g
	}
	aP = x + int32(uint32(S&128)>>3)
	if aP != l0+aJ {
		x = aP
		y = U
		z = A
		goto A
	}
	ab = U
	C = A
	ac = w
g:
	aT = ac - C
	if aT == 0 {
		goto b
	}
	base.MemoryCopy(m, ab, C, aT)
b:
	aU = 1
	ad = v<<(uint(aU)%32) | aU
D:
	aV = 1
	if uint32(aV) < uint32(u) {
		n = ad
		N = u
		goto o
	}
	ae = ad
	D = aV
E:
	*(*uint8)(unsafe.Add(a, uint32(g+270+D))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(g+4+D<<2))) = ae
	if ao == 0 {
		goto h
	}
	aY = 1
	p = L
	d = int32(uint32(L)>>(uint(aY)%32)) + d
	q = D + aY
	goto l
c:
	m.G0 = g + 336
	return
j:
	ah = l1 - int32(uint32(l1)>>1)
	ai = 64
	if uint32(ah) < uint32(ai) {
		goto F
	}
	aj = ai
G:
	i = aj
	goto k
F:
	aj = ah
	goto G
h:
	if ae&1 != 0 {
		goto c
	}
	aZ = 1
	Fn430(m, l0, l1, l2, l3, base.I32_clz(l1|aZ)<<(uint(aZ)%32)^62, 0, l5)
	a = m.M
	goto c
d:
	if l4 != 0 {
		goto H
	}
	if uint32(i) < uint32(b) {
		goto I
	}
	aE = b
J:
	t = aE << 1
	goto e
n:
	ap = Fn421(m, s+16, s)
	a = m.M
	a6 = base.B2i32(base.I32_extend8_s(ap) < 0)
	if base.I32_extend8_s(ap) < 0 {
		goto K
	}
	aq = 2
	if b == aq {
		l = aq
		goto a
	}
	E = 2
	F = al + r
L:
	ar = F + 16
	a7 = Fn421(m, ar, F)
	a = m.M
	if base.I32_extend8_s(a7) < 0 {
		f = E
		goto i
	}
	as = E + 1
	if b != as {
		E = as
		F = ar
		goto L
	}
M:
	f = b
i:
	if uint32(f) < uint32(i) {
		goto d
	}
	if a6 == 0 {
		l = f
		goto a
	}
	aw = int32(uint32(f) >> 1)
	if aw == 0 {
		l = f
		goto a
	}
	I = f
	ax = aw
N:
	j = s
	k = ak + (I<<4 + r)
	ay = ax
O:
	bd = *(*int64)(unsafe.Add(a, uint32(j)))
	be = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = be
	*(*int64)(unsafe.Add(a, uint32(k))) = bd
	az = 8
	aA = j + az
	bf = *(*int64)(unsafe.Add(a, uint32(aA)))
	aB = k + az
	bg = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = bg
	*(*int64)(unsafe.Add(a, uint32(aB))) = bf
	aC = ay + -1
	if aC != 0 {
		j = j + 16
		k = k + -16
		ay = aC
		goto O
	}
	l = I
	goto a
K:
	at = 2
	if b == at {
		I = at
		ax = 1
		goto N
	}
	G = 2
	H = al + r
P:
	au = H + 16
	a8 = Fn421(m, au, H)
	a = m.M
	if -1 < base.I32_extend8_s(a8) {
		f = G
		goto i
	}
	av = G + 1
	if b != av {
		G = av
		H = au
		goto P
	}
	goto M
H:
	aF = 32
	if uint32(b) < uint32(aF) {
		goto Q
	}
	J = aF
R:
	aG = 0
	Fn430(m, s, J, l2, l3, aG, aG, l5)
	a = m.M
	aH = 1
	t = J<<(uint(aH)%32) | aH
	goto e
I:
	aE = i
	goto J
Q:
	J = b
	goto R
f:
	ae = aW
	D = aX
	goto E
r:
	aL = 1
	Fn430(m, h, c, l2, l3, base.I32_clz(c|aL)<<(uint(aL)%32)^62, 0, l5)
	a = m.M
	goto s
q:
	ad = v << 1
	goto D
u:
	P = c
	goto v
x:
	aO = Q
	goto y
z:
	aQ = Q
	B = ak + aJ
	aR = w
S:
	aS = -16
	V = aQ + aS
	W = aR + aS
	X = Fn421(m, W, V)
	a = m.M
	bc = base.B2i32(-1 < X<<24)
	if -1 < X<<24 {
		goto T
	}
	Y = V
U:
	bj = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(B))) = bk
	Z = W + int32(uint32(X&128)>>3)
	aa = V + bc<<4
	if aa == h {
		goto V
	}
	if Z != l2 {
		aQ = aa
		B = B + -16
		aR = Z
		goto S
	}
V:
	ab = aa
	C = l2
	ac = Z
	goto g
B:
	T = z
	goto C
T:
	Y = W
	goto U
	goto h
}
func Fn415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bn, i, t, ak, al, am, an, ao, n, ap, aq, ar, u, v, d, as int32
	var at, o, G, b, au, w, bo, av, H, I, aw, bp, ax, ay, az, J int32
	var K, aA, bq, aB, aC, f, aD, L, aE, N, O, aF, g, aG, aH, h int32
	var aI, aJ, br, aK, aL, bs, aM, aN, aO, bt, aP, bu, aQ, aR, bv, aS int32
	var bw, aT, p, aU, aV, aW, P, aX, aY, x, aZ, Q, R, a0, S, q int32
	var y, bx, T, a1, c, e, z, j, a2, a3, U, by, a4, V, W, a5 int32
	var A, k, B, C, bz, X, Y, bA, r, Z, D, a6, a7, l, a8, a9 int32
	var aa, ab, bB, ac, ad, bC, s, ba, ae, af, ag, E, ah, bb, bc, ai int32
	var bd, be, bf, aj, F, bg, bh int32
	var bi, bj, bk, bl, bD, bE, bF, bG, bH, bm, bI, bJ, bK, bL, bM, bN int64
	var bO, bP int64
	_ = by
	bn = m.G0
	i = bn - 336
	m.G0 = i
	if uint32(l1) < 2 {
		goto c
	}
	bi = 4611686018427387904
	bj = base.I64_extend_i32_u(l1)
	bk = base.I64_div_u_s(bi, bj)
	if uint32(l1) < 4097 {
		goto j
	}
	t = 1
	ak = base.I32_clz(l1|t) ^ 31
	al = ak - int32(uint32(ak)>>(uint(t)%32))
	n = int32(uint32(int32(int64(t<<(uint(al)%32))+int64(int32(uint32(l1)>>(uint(al)%32))))) >> (uint(t) % 32))
k:
	bl = bk + base.I64_extend_i32_u(base.B2i32(bk*bj != bi))
	ap = l0 + -32
	aq = l0 + 32
	ar = 0
	u = ar
	v = 1
	d = ar
l:
	as = 0
	at = base.B2i32(uint32(d) < uint32(l1))
	if at == as {
		Q = as
		R = 1
		goto m
	}
	o = d << 5
	G = l0 + o
	b = l1 - d
	if uint32(b) < uint32(n) {
		goto d
	}
	if 2 <= uint32(b) {
		goto n
	}
	p = b
a:
	aU = 1
	x = p<<(uint(aU)%32) | aU
e:
	aZ = 1
	bm = base.I64_extend_i32_u(d)
	Q = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(x)>>(uint(aZ)%32))+d)+bm)*bl ^ (base.I64_extend_i32_u(d-int32(uint32(v)>>(uint(aZ)%32)))+bm)*bl))
	R = x
m:
	if uint32(u) < 2 {
		be = u
		bf = v
		goto f
	}
	a0 = d << 5
	S = u
	q = v
o:
	y = S + -1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(i+270+y))))
	if uint32(bx) < uint32(Q) {
		be = S
		bf = q
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(i+4+y<<2)))
	a1 = 1
	c = int32(uint32(T) >> (uint(a1) % 32))
	e = int32(uint32(q) >> (uint(a1) % 32))
	z = c + e
	if uint32(l3) < uint32(z) {
		goto p
	}
	if (T|q)&1 == 0 {
		goto q
	}
p:
	j = l0 + (d-z)<<5
	if T&1 == 0 {
		goto r
	}
s:
	if q&1 != 0 {
		goto t
	}
	a3 = 1
	Fn431(m, j+c<<5, e, l2, l3, base.I32_clz(e|a3)<<(uint(a3)%32)^62, 0, l5)
	a = m.M
t:
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(e) {
		goto u
	}
	U = e
v:
	if uint32(l3) < uint32(U) {
		goto b
	}
	by = base.B2i32(uint32(e) < uint32(c))
	a4 = 5
	V = j + c<<(uint(a4)%32)
	W = U << (uint(a4) % 32)
	if W == 0 {
		goto w
	}
	if uint32(e) < uint32(c) {
		goto x
	}
	a5 = j
y:
	base.MemoryCopy(m, l2, a5, W)
w:
	A = l2 + W
	if uint32(e) < uint32(c) {
		goto z
	}
	k = j
	B = V
	C = l2
A:
	bz = Fn421(m, B, C)
	a = m.M
	X = 255
	Y = bz & X
	bA = base.B2i32(Y == X)
	if Y == X {
		goto B
	}
	r = C
C:
	bI = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bL
	Z = k + 32
	D = C + base.B2i32(Y != 255)<<5
	if D == A {
		ag = Z
		E = D
		ah = A
		goto g
	}
	a6 = B + bA<<5
	if a6 != l0+a0 {
		k = Z
		B = a6
		C = D
		goto A
	}
	ag = Z
	E = D
	ah = A
g:
	bb = ah - E
	if bb == 0 {
		goto b
	}
	base.MemoryCopy(m, ag, E, bb)
b:
	bc = 1
	ai = z<<(uint(bc)%32) | bc
D:
	bd = 1
	if uint32(bd) < uint32(y) {
		S = y
		q = ai
		goto o
	}
	aj = ai
	F = bd
E:
	*(*uint8)(unsafe.Add(a, uint32(i+270+F))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(i+4+F<<2))) = aj
	if at == 0 {
		goto h
	}
	bg = 1
	u = F + bg
	v = R
	d = int32(uint32(R)>>(uint(bg)%32)) + d
	goto l
c:
	m.G0 = i + 336
	return
j:
	am = l1 - int32(uint32(l1)>>1)
	an = 64
	if uint32(am) < uint32(an) {
		goto F
	}
	ao = an
G:
	n = ao
	goto k
F:
	ao = am
	goto G
h:
	if aj&1 != 0 {
		goto c
	}
	bh = 1
	Fn431(m, l0, l1, l2, l3, base.I32_clz(l1|bh)<<(uint(bh)%32)^62, 0, l5)
	a = m.M
	goto c
d:
	if l4 != 0 {
		goto H
	}
	if uint32(n) < uint32(b) {
		goto I
	}
	aV = b
J:
	x = aV << 1
	goto e
n:
	au = Fn421(m, G+32, G)
	a = m.M
	w = 255
	bo = base.B2i32(au&w == w)
	if au&w == w {
		goto K
	}
	av = 2
	if b == av {
		p = av
		goto a
	}
	H = 2
	I = aq + o
L:
	aw = I + 32
	bp = Fn421(m, aw, I)
	a = m.M
	ax = 255
	if bp&ax == ax {
		f = H
		goto i
	}
	ay = H + 1
	if b != ay {
		H = ay
		I = aw
		goto L
	}
M:
	f = b
i:
	if uint32(f) < uint32(n) {
		goto d
	}
	if bo == 0 {
		p = f
		goto a
	}
	aD = int32(uint32(f) >> 1)
	if aD == 0 {
		p = f
		goto a
	}
	L = f
	aE = aD
N:
	N = l0
	O = ap + L<<5
	aF = aE
O:
	g = N + o
	aG = 8
	aH = g + aG
	bD = *(*int64)(unsafe.Add(a, uint32(aH)))
	h = O + o
	aI = h + aG
	bE = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = bE
	*(*int64)(unsafe.Add(a, uint32(aI))) = bD
	aJ = 20
	br = *(*int32)(unsafe.Add(a, uint32(h+aJ)))
	aK = 16
	aL = h + aK
	bs = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = g + aK
	bF = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(g)))
	bH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bH
	*(*int64)(unsafe.Add(a, uint32(h))) = bG
	*(*int32)(unsafe.Add(a, uint32(aM))) = bs
	*(*int32)(unsafe.Add(a, uint32(g+aJ))) = br
	aN = 24
	aO = h + aN
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = g + aN
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt
	aQ = 28
	aR = h + aQ
	bv = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = g + aQ
	bw = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bw
	*(*int32)(unsafe.Add(a, uint32(aS))) = bv
	aT = aF + -1
	if aT != 0 {
		N = N + 32
		O = O + -32
		aF = aT
		goto O
	}
	p = L
	goto a
K:
	az = 2
	if b == az {
		L = az
		aE = 1
		goto N
	}
	J = 2
	K = aq + o
P:
	aA = K + 32
	bq = Fn421(m, aA, K)
	a = m.M
	aB = 255
	if bq&aB != aB {
		f = J
		goto i
	}
	aC = J + 1
	if b != aC {
		J = aC
		K = aA
		goto P
	}
	goto M
H:
	aW = 32
	if uint32(b) < uint32(aW) {
		goto Q
	}
	P = aW
R:
	aX = 0
	Fn431(m, G, P, l2, l3, aX, aX, l5)
	a = m.M
	aY = 1
	x = P<<(uint(aY)%32) | aY
	goto e
I:
	aV = n
	goto J
Q:
	P = b
	goto R
f:
	aj = bf
	F = be
	goto E
r:
	a2 = 1
	Fn431(m, j, c, l2, l3, base.I32_clz(c|a2)<<(uint(a2)%32)^62, 0, l5)
	a = m.M
	goto s
q:
	ai = z << 1
	goto D
u:
	U = c
	goto v
x:
	a5 = V
	goto y
z:
	a7 = V
	l = ap + a0
	a8 = A
S:
	a9 = -32
	aa = a7 + a9
	ab = a8 + a9
	bB = Fn421(m, ab, aa)
	a = m.M
	ac = 255
	ad = bB & ac
	bC = base.B2i32(ad == ac)
	if ad == ac {
		goto T
	}
	s = ab
U:
	bM = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bP
	ba = 5
	ae = ab + bC<<(uint(ba)%32)
	af = aa + base.B2i32(ad != 255)<<(uint(ba)%32)
	if af == j {
		goto V
	}
	if ae != l2 {
		a7 = af
		l = l + -32
		a8 = ae
		goto S
	}
V:
	ag = af
	E = l2
	ah = ae
	goto g
B:
	r = B
	goto C
T:
	s = aa
	goto U
	goto h
}
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var co, i, x, aS, aT, aU, aV, aW, n, aX, aY, aZ, y, d, z, a0 int32
	var a1, o, p, b, X, cp, q, Y, Z, aa, ab, ac, a2, a3, a4, a5 int32
	var a6, A, ad, cq, a7, ae, a8, B, C, a9, D, af, ag, ah, ai, ba int32
	var bb, bc, bd, be, E, bf, bg, bh, aj, bi, F, G, bj, H, ak, al int32
	var am, an, bk, bl, bm, bn, bo, I, bp, bq, f, br, ao, bs, ap, aq int32
	var bt, g, bu, bv, h, bw, bx, cr, by, bz, cs, bA, bB, bC, ct, bD int32
	var cu, bE, bF, cv, bG, cw, bH, r, bI, bJ, bK, ar, bL, bM, J, bN int32
	var as, at, bO, s, au, K, cx, av, bP, c, e, L, j, bQ, bR, aw int32
	var cy, bS, ax, ay, bT, N, t, k, u, bU, cz, cA, bV, az, aA, aB int32
	var aC, aD, aE, bW, bX, bY, bZ, b0, O, P, cB, v, aF, Q, b1, R int32
	var l, S, b2, b3, b4, b5, cC, cD, b6, aG, aH, aI, aJ, aK, aL, b7 int32
	var b8, b9, ca, cb, T, U, cE, w, aM, aN, aO, V, aP, cc, cd, aQ int32
	var ce, cf, cg, aR, W, ch, ci int32
	var cj, ck, cl, cm, cF, cG, cH, cI, cJ, cn, cK, cL, cM, cN, cO, cP int64
	var cQ, cR int64
	_ = cy
	co = m.G0
	i = co - 336
	m.G0 = i
	if uint32(l1) < 2 {
		goto c
	}
	cj = 4611686018427387904
	ck = base.I64_extend_i32_u(l1)
	cl = base.I64_div_u_s(cj, ck)
	if uint32(l1) < 4097 {
		goto o
	}
	x = 1
	aS = base.I32_clz(l1|x) ^ 31
	aT = aS - int32(uint32(aS)>>(uint(x)%32))
	n = int32(uint32(int32(int64(x<<(uint(aT)%32))+int64(int32(uint32(l1)>>(uint(aT)%32))))) >> (uint(x) % 32))
p:
	cm = cl + base.I64_extend_i32_u(base.B2i32(cl*ck != cj))
	aX = l0 + -32
	aY = l0 + 72
	aZ = 0
	y = 1
	d = aZ
	z = aZ
q:
	a0 = 0
	a1 = base.B2i32(uint32(d) < uint32(l1))
	if a1 == a0 {
		as = a0
		at = 1
		goto r
	}
	o = d << 5
	p = l0 + o
	b = l1 - d
	if uint32(b) < uint32(n) {
		goto d
	}
	if 2 <= uint32(b) {
		goto s
	}
	r = b
a:
	bI = 1
	J = r<<(uint(bI)%32) | bI
e:
	bN = 1
	cn = base.I64_extend_i32_u(d)
	as = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(J)>>(uint(bN)%32))+d)+cn)*cm ^ (base.I64_extend_i32_u(d-int32(uint32(y)>>(uint(bN)%32)))+cn)*cm))
	at = J
r:
	if uint32(z) < 2 {
		cf = y
		cg = z
		goto f
	}
	bO = d << 5
	s = y
	au = z
t:
	K = au + -1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i+270+K))))
	if uint32(cx) < uint32(as) {
		cf = s
		cg = au
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(i+4+K<<2)))
	bP = 1
	c = int32(uint32(av) >> (uint(bP) % 32))
	e = int32(uint32(s) >> (uint(bP) % 32))
	L = c + e
	if uint32(l3) < uint32(L) {
		goto u
	}
	if (av|s)&1 == 0 {
		goto v
	}
u:
	j = l0 + (d-L)<<5
	if av&1 == 0 {
		goto w
	}
x:
	if s&1 != 0 {
		goto y
	}
	bR = 1
	Fn432(m, j+c<<5, e, l2, l3, base.I32_clz(e|bR)<<(uint(bR)%32)^62, 0, l5)
	a = m.M
y:
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(e) {
		goto z
	}
	aw = e
A:
	if uint32(l3) < uint32(aw) {
		goto b
	}
	cy = base.B2i32(uint32(e) < uint32(c))
	bS = 5
	ax = j + c<<(uint(bS)%32)
	ay = aw << (uint(bS) % 32)
	if ay == 0 {
		goto B
	}
	if uint32(e) < uint32(c) {
		goto C
	}
	bT = j
D:
	base.MemoryCopy(m, l2, bT, ay)
B:
	N = l2 + ay
	if uint32(e) < uint32(c) {
		goto E
	}
	t = ax
	k = j
	u = l2
F:
	bU = 4
	cz = *(*int32)(unsafe.Add(a, uint32(t+bU)))
	cA = *(*int32)(unsafe.Add(a, uint32(u+bU)))
	bV = 8
	az = *(*int32)(unsafe.Add(a, uint32(t+bV)))
	aA = *(*int32)(unsafe.Add(a, uint32(u+bV)))
	if uint32(az) < uint32(aA) {
		goto G
	}
	aB = aA
H:
	aC = 0
	if aB == aC {
		O = aC
		goto g
	}
	aD = cz
	aE = cA
	bW = aB
I:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bX != bY {
		goto J
	}
	bZ = 1
	b0 = bW + -1
	if b0 != 0 {
		aD = aD + bZ
		aE = aE + bZ
		bW = b0
		goto I
	}
	O = aC
g:
	if O != 0 {
		goto K
	}
	P = az - aA
L:
	cB = base.B2i32(-1 < P)
	if -1 < P {
		goto M
	}
	v = t
N:
	cK = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cN
	aF = k + 32
	Q = u + cB<<5
	if Q == N {
		aO = aF
		V = Q
		aP = N
		goto h
	}
	b1 = t + int32(uint32(P)>>26)&32
	if b1 != l0+bO {
		t = b1
		k = aF
		u = Q
		goto F
	}
	aO = aF
	V = Q
	aP = N
h:
	cc = aP - V
	if cc == 0 {
		goto b
	}
	base.MemoryCopy(m, aO, V, cc)
b:
	cd = 1
	aQ = L<<(uint(cd)%32) | cd
O:
	ce = 1
	if uint32(ce) < uint32(K) {
		s = aQ
		au = K
		goto t
	}
	aR = aQ
	W = ce
P:
	*(*uint8)(unsafe.Add(a, uint32(i+270+W))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(i+4+W<<2))) = aR
	if a1 == 0 {
		goto i
	}
	ch = 1
	y = at
	d = int32(uint32(at)>>(uint(ch)%32)) + d
	z = W + ch
	goto q
c:
	m.G0 = i + 336
	return
o:
	aU = l1 - int32(uint32(l1)>>1)
	aV = 64
	if uint32(aU) < uint32(aV) {
		goto Q
	}
	aW = aV
R:
	n = aW
	goto p
Q:
	aW = aU
	goto R
i:
	if aR&1 != 0 {
		goto c
	}
	ci = 1
	Fn432(m, l0, l1, l2, l3, base.I32_clz(l1|ci)<<(uint(ci)%32)^62, 0, l5)
	a = m.M
	goto c
d:
	if l4 != 0 {
		goto S
	}
	if uint32(n) < uint32(b) {
		goto T
	}
	bJ = b
U:
	J = bJ << 1
	goto e
s:
	X = *(*int32)(unsafe.Add(a, uint32(p+36)))
	cp = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p+40)))
	Y = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if uint32(q) < uint32(Y) {
		goto V
	}
	Z = Y
W:
	aa = 0
	if Z == aa {
		A = aa
		goto j
	}
	ab = X
	ac = cp
	a2 = Z
X:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a3 != a4 {
		goto Y
	}
	a5 = 1
	a6 = a2 + -1
	if a6 != 0 {
		ab = ab + a5
		ac = ac + a5
		a2 = a6
		goto X
	}
	A = aa
j:
	if A != 0 {
		goto Z
	}
	ad = q - Y
aa:
	cq = base.B2i32(ad < 0)
	if ad < 0 {
		goto ab
	}
	a7 = 2
	if b == a7 {
		r = a7
		goto a
	}
	ae = 2
	a8 = X
	B = q
	C = aY + o
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(D) < uint32(B) {
		goto ad
	}
	af = B
ae:
	ag = 0
	if af == ag {
		E = ag
		goto k
	}
	ah = a9
	ai = a8
	ba = af
af:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bb != bc {
		goto ag
	}
	bd = 1
	be = ba + -1
	if be != 0 {
		ah = ah + bd
		ai = ai + bd
		ba = be
		goto af
	}
	E = ag
k:
	if E != 0 {
		goto ah
	}
	bf = D - B
ai:
	if bf < 0 {
		f = ae
		goto l
	}
	bg = ae + 1
	if b != bg {
		ae = bg
		a8 = a9
		B = D
		C = C + 32
		goto ac
	}
aj:
	f = b
l:
	if uint32(f) < uint32(n) {
		goto d
	}
	if cq == 0 {
		r = f
		goto a
	}
	br = int32(uint32(f) >> 1)
	if br == 0 {
		r = f
		goto a
	}
	ao = f
	bs = br
ak:
	ap = aX + ao<<5
	aq = l0
	bt = bs
al:
	g = aq + o
	bu = 8
	bv = g + bu
	cF = *(*int64)(unsafe.Add(a, uint32(bv)))
	h = ap + o
	bw = h + bu
	cG = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = cG
	*(*int64)(unsafe.Add(a, uint32(bw))) = cF
	bx = 20
	cr = *(*int32)(unsafe.Add(a, uint32(h+bx)))
	by = 16
	bz = h + by
	cs = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = g + by
	cH = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(g)))
	cJ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cJ
	*(*int64)(unsafe.Add(a, uint32(h))) = cI
	*(*int32)(unsafe.Add(a, uint32(bA))) = cs
	*(*int32)(unsafe.Add(a, uint32(g+bx))) = cr
	bB = 24
	bC = h + bB
	ct = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = g + bB
	cu = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cu
	*(*int32)(unsafe.Add(a, uint32(bD))) = ct
	bE = 28
	bF = h + bE
	cv = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = g + bE
	cw = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cw
	*(*int32)(unsafe.Add(a, uint32(bG))) = cv
	bH = bt + -1
	if bH != 0 {
		ap = ap + -32
		aq = aq + 32
		bt = bH
		goto al
	}
	r = ao
	goto a
ab:
	bh = 2
	if b == bh {
		ao = bh
		bs = 1
		goto ak
	}
	aj = 2
	bi = X
	F = q
	G = aY + o
am:
	bj = *(*int32)(unsafe.Add(a, uint32(G+-4)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(H) < uint32(F) {
		goto an
	}
	ak = F
ao:
	al = 0
	if ak == al {
		I = al
		goto m
	}
	am = bj
	an = bi
	bk = ak
ap:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bl != bm {
		goto aq
	}
	bn = 1
	bo = bk + -1
	if bo != 0 {
		am = am + bn
		an = an + bn
		bk = bo
		goto ap
	}
	I = al
m:
	if I != 0 {
		goto ar
	}
	bp = H - F
as:
	if -1 < bp {
		f = aj
		goto l
	}
	bq = aj + 1
	if b != bq {
		aj = bq
		bi = bj
		F = H
		G = G + 32
		goto am
	}
	goto aj
V:
	Z = q
	goto W
Y:
	A = a3 - a4
	goto j
Z:
	ad = A
	goto aa
ad:
	af = D
	goto ae
ag:
	E = bb - bc
	goto k
ah:
	bf = E
	goto ai
an:
	ak = H
	goto ao
aq:
	I = bl - bm
	goto m
ar:
	bp = I
	goto as
S:
	bK = 32
	if uint32(b) < uint32(bK) {
		goto at
	}
	ar = bK
au:
	bL = 0
	Fn432(m, p, ar, l2, l3, bL, bL, l5)
	a = m.M
	bM = 1
	J = ar<<(uint(bM)%32) | bM
	goto e
T:
	bJ = n
	goto U
at:
	ar = b
	goto au
f:
	aR = cf
	W = cg
	goto P
w:
	bQ = 1
	Fn432(m, j, c, l2, l3, base.I32_clz(c|bQ)<<(uint(bQ)%32)^62, 0, l5)
	a = m.M
	goto x
v:
	aQ = L << 1
	goto O
z:
	aw = c
	goto A
C:
	bT = ax
	goto D
E:
	R = ax
	l = aX + bO
	S = N
av:
	b2 = -32
	b3 = S + b2
	b4 = R + b2
	b5 = -28
	cC = *(*int32)(unsafe.Add(a, uint32(S+b5)))
	cD = *(*int32)(unsafe.Add(a, uint32(R+b5)))
	b6 = -24
	aG = *(*int32)(unsafe.Add(a, uint32(S+b6)))
	aH = *(*int32)(unsafe.Add(a, uint32(R+b6)))
	if uint32(aG) < uint32(aH) {
		goto aw
	}
	aI = aH
ax:
	aJ = 0
	if aI == aJ {
		T = aJ
		goto n
	}
	aK = cC
	aL = cD
	b7 = aI
ay:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if b8 != b9 {
		goto az
	}
	ca = 1
	cb = b7 + -1
	if cb != 0 {
		aK = aK + ca
		aL = aL + ca
		b7 = cb
		goto ay
	}
	T = aJ
n:
	if T != 0 {
		goto aA
	}
	U = aG - aH
aB:
	cE = base.B2i32(-1 < U)
	if -1 < U {
		goto aC
	}
	w = b4
aD:
	cO = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cR
	aM = b3 + int32(uint32(U)>>26)&32
	aN = b4 + cE<<5
	if aN == j {
		goto aE
	}
	if aM != l2 {
		R = aN
		l = l + -32
		S = aM
		goto av
	}
aE:
	aO = aN
	V = l2
	aP = aM
	goto h
G:
	aB = az
	goto H
J:
	O = bX - bY
	goto g
K:
	P = O
	goto L
M:
	v = u
	goto N
aw:
	aI = aG
	goto ax
az:
	T = b8 - b9
	goto n
aA:
	U = T
	goto aB
aC:
	w = b3
	goto aD
	goto i
}
func Fn421(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn80(m, 1070412, 43, 1089120)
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
	cI = Fn421(m, a6, a7)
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
	cE = Fn421(m, a3, a4)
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
	d1 = Fn421(m, Z+aa<<(uint(d0)%32), ad+ae<<(uint(d0)%32))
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
	fl = Fn421(m, e1, fk)
	a = m.M
	if fl&255 != 0 {
		bD = fl
		goto bX
	}
	fm = 176
	ja = Fn421(m, e1+fm, fk+fm)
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
	jM = Fn421(m, F+G<<(uint(gQ)%32), H+I<<(uint(gQ)%32))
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
	Fn80(m, 1070412, 43, 1096476)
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
	Fn80(m, 1070412, 43, 1089120)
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
	Fn80(m, 1070412, 43, 1096476)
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
	Fn80(m, 1070412, 43, 1089120)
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
	Fn80(m, 1070412, 43, 1096476)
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
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	hK = -1
	goto cN
}
func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, ai, aj, s, aI, ak, c, al, t, d, u, e, aJ, am, f, aK int32
	var g, an, h, v, w, aL, x, y, i, z, b, ao, A, aM, ap, j int32
	var aq, B, k, C, l, aN, ar, n, aO, o, as, p, D, E, q, aP int32
	var F, G, r, H, I, aQ, J, aR, at, K, L, N, O, aS, P, au int32
	var av, Q, aw, R, aT, ax, S, T, U, V, aU, W, ay, az, X, aA int32
	var Y, aV, aB, Z, aa, ab, ac, aW, ad, aC, aD, ae, aE, af, aX, aF int32
	var ag, aG, aH int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	_, _, _, _, _, _, _, _ = aI, aJ, aK, aL, aM, aN, aO, aP
	ah = Fn421(m, l0+16, l0)
	a = m.M
	ai = 48
	aj = 32
	s = Fn421(m, l0+ai, l0+aj)
	a = m.M
	aI = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto a
	}
	ak = aj
b:
	c = l0 + ak
	if base.I32_extend8_s(s) < 0 {
		goto c
	}
	al = 48
d:
	t = l0 + al
	d = l0 + base.B2i32(-1 < ah<<24)<<4
	u = l0 + int32(uint32(ah&128)>>3)
	e = Fn421(m, c, u)
	a = m.M
	aJ = base.B2i32(base.I32_extend8_s(e) < 0)
	if base.I32_extend8_s(e) < 0 {
		goto e
	}
	am = c
f:
	f = Fn421(m, t, d)
	a = m.M
	aK = base.B2i32(base.I32_extend8_s(f) < 0)
	if base.I32_extend8_s(f) < 0 {
		goto g
	}
	g = am
h:
	if base.I32_extend8_s(f) < 0 {
		goto i
	}
	an = d
j:
	if base.I32_extend8_s(e) < 0 {
		goto k
	}
	h = an
l:
	v = Fn421(m, g, h)
	a = m.M
	if base.I32_extend8_s(e) < 0 {
		goto m
	}
	w = u
n:
	aY = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aZ
	aL = base.B2i32(base.I32_extend8_s(v) < 0)
	if base.I32_extend8_s(v) < 0 {
		goto o
	}
	x = h
p:
	a0 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = a1
	if base.I32_extend8_s(v) < 0 {
		goto q
	}
	y = g
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = a3
	i = l2 + 48
	if base.I32_extend8_s(f) < 0 {
		goto s
	}
	z = t
t:
	a4 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(z+8)))
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = a5
	b = l0 + 64
	ao = Fn421(m, l0+80, b)
	a = m.M
	A = Fn421(m, l0+112, l0+96)
	a = m.M
	aM = base.B2i32(base.I32_extend8_s(A) < 0)
	if base.I32_extend8_s(A) < 0 {
		goto u
	}
	ap = 32
v:
	j = b + ap
	if base.I32_extend8_s(A) < 0 {
		goto w
	}
	aq = 48
x:
	B = b + aq
	k = b + base.B2i32(-1 < ao<<24)<<4
	C = b + int32(uint32(ao&128)>>3)
	l = Fn421(m, j, C)
	a = m.M
	aN = base.B2i32(base.I32_extend8_s(l) < 0)
	if base.I32_extend8_s(l) < 0 {
		goto y
	}
	ar = j
z:
	n = Fn421(m, B, k)
	a = m.M
	aO = base.B2i32(base.I32_extend8_s(n) < 0)
	if base.I32_extend8_s(n) < 0 {
		goto A
	}
	o = ar
B:
	if base.I32_extend8_s(n) < 0 {
		goto C
	}
	as = k
D:
	if base.I32_extend8_s(l) < 0 {
		goto E
	}
	p = as
F:
	D = Fn421(m, o, p)
	a = m.M
	if base.I32_extend8_s(l) < 0 {
		goto G
	}
	E = C
H:
	a6 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = a6
	q = l2 + 64
	a7 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(q))) = a7
	aP = base.B2i32(base.I32_extend8_s(D) < 0)
	if base.I32_extend8_s(D) < 0 {
		goto I
	}
	F = p
J:
	a8 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l2+88))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = a9
	if base.I32_extend8_s(D) < 0 {
		goto K
	}
	G = o
L:
	ba = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l2+104))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l2+96))) = bb
	r = l2 + 112
	if base.I32_extend8_s(n) < 0 {
		goto M
	}
	H = B
N:
	bc = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(H+8)))
	*(*int64)(unsafe.Add(a, uint32(l2+120))) = bd
	I = Fn421(m, q, l2)
	a = m.M
	aQ = base.B2i32(-1 < I<<24)
	if -1 < I<<24 {
		goto O
	}
	J = q
P:
	be = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bf
	aR = Fn421(m, r, i)
	a = m.M
	at = base.I32_extend8_s(aR)
	if -1 < at {
		goto Q
	}
	K = i
R:
	bg = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l1)+112)) = bh
	L = q + int32(uint32(I&128)>>3)
	N = l2 + aQ<<4
	O = Fn421(m, L, N)
	a = m.M
	aS = base.B2i32(-1 < O<<24)
	if -1 < O<<24 {
		goto S
	}
	P = L
T:
	bi = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = bj
	au = at >> 7
	av = 4
	Q = i + au<<(uint(av)%32)
	aw = -1
	R = r + (au^aw)<<(uint(av)%32)
	aT = Fn421(m, R, Q)
	a = m.M
	ax = base.I32_extend8_s(aT)
	if aw < ax {
		goto U
	}
	S = Q
V:
	bk = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bl
	T = L + int32(uint32(O&128)>>3)
	U = N + aS<<4
	V = Fn421(m, T, U)
	a = m.M
	aU = base.B2i32(-1 < V<<24)
	if -1 < V<<24 {
		goto W
	}
	W = T
X:
	bm = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = bn
	ay = ax >> 7
	az = 4
	X = Q + ay<<(uint(az)%32)
	aA = -1
	Y = R + (ay^aA)<<(uint(az)%32)
	aV = Fn421(m, Y, X)
	a = m.M
	aB = base.I32_extend8_s(aV)
	if aA < aB {
		goto Y
	}
	Z = X
Z:
	bo = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = bp
	aa = T + int32(uint32(V&128)>>3)
	ab = U + aU<<4
	ac = Fn421(m, aa, ab)
	a = m.M
	aW = base.B2i32(-1 < ac<<24)
	if -1 < ac<<24 {
		goto aa
	}
	ad = aa
ab:
	bq = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = br
	aC = aB >> 7
	aD = 4
	ae = X + aC<<(uint(aD)%32)
	aE = -1
	af = Y + (aC^aE)<<(uint(aD)%32)
	aX = Fn421(m, af, ae)
	a = m.M
	aF = base.I32_extend8_s(aX)
	if aE < aF {
		goto ac
	}
	ag = ae
ad:
	bs = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bt
	aG = 4
	aH = aF >> 7
	if ab+aW<<(uint(aG)%32) != ae+aH<<(uint(aG)%32)+16 {
		goto ae
	}
	if aa+int32(uint32(ac&128)>>3) == af+(aH^-1)<<4+16 {
		goto af
	}
ae:
	Fn92(m, 1071636, 153, 1071712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ak = ai
	goto b
c:
	al = 32
	goto d
e:
	am = d
	goto f
g:
	g = t
	goto h
i:
	an = c
	goto j
k:
	h = u
	goto l
m:
	w = c
	goto n
o:
	x = g
	goto p
q:
	y = h
	goto r
s:
	z = d
	goto t
u:
	ap = 48
	goto v
w:
	aq = 32
	goto x
y:
	ar = k
	goto z
A:
	o = B
	goto B
C:
	as = j
	goto D
E:
	p = C
	goto F
G:
	E = j
	goto H
I:
	F = o
	goto J
K:
	G = p
	goto L
M:
	H = k
	goto N
O:
	J = l2
	goto P
Q:
	K = r
	goto R
S:
	P = N
	goto T
U:
	S = R
	goto V
W:
	W = U
	goto X
Y:
	Z = Y
	goto Z
aa:
	ad = ab
	goto ab
ac:
	ag = af
	goto ad
af:
	return
}
func Fn430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var dN, g, bF, d, ay, az, aA, b, bG, I, u, v, A, aB, aC, dO int32
	var dP, dQ, J, K, L, bH, dR, dS, bI, bJ, bK, dT, dU, bL, f, N int32
	var bM, dV, bN, aD, aE, O, aF, B, bO, bP, bQ, aG, j, C, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aH, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, aI, aJ, P, aK, cc, aL, D, cd, aM, ce, cf, cg int32
	var ch, aN, h, Q, ci, cj, ck, R, aO, cl, x, S, aP, cm, aQ, aR int32
	var cn, co, cp, cq, aS, T, aT, E, aU, cr, cs, ct, k, F, aV, cu int32
	var dW, cv, cw, cx, cy, dX, cz, cA, cB, aW, cC, cD, dY, cE, cF, cG int32
	var aX, cH, cI, dZ, cJ, cK, cL, cM, aY, U, aZ, a0, cN, G, cO, a1 int32
	var a2, cP, d0, cQ, cR, cS, a3, V, cT, i, cU, a4, H, W, y, X int32
	var a5, cV, a6, a7, cW, cX, cY, Y, d1, c, d2, n, d3, cZ, e, l int32
	var o, c0, c1, c2, a8, d4, c3, Z, c4, a9, aa, ba, ab, d5, c5, ac int32
	var d6, ad, c6, ae, bb, bc, d7, bd, be, bf, c7, p, c8, c9, da, bg int32
	var d8, db, af, dc, bh, ag, bi, ah, d9, dd, ai, ea, aj, de, ak, bj int32
	var q, bk, eb, bl, bm, bn, df, dg, dh, di, dj, dk, r, dl, al, bo int32
	var dm, s, dn, bp, ec, bq, do, br, bs, ed, dp, am, dq, dr, z, ds int32
	var bt, bu, an, dt, t, du, bv, ee, bw, dv, dw, bx, by, ef, dx, ao int32
	var dy, dz, dA, ap, aq, ar, as, at, au, dB, bz, eg, bA, eh, dC, bB int32
	var bC, av, bD, w, dD, dE, dF, dG, dH, aw, ei, bE, dI, dJ, dK int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, ax, dL, dM, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, fE int64
	_, _, _, _, _, _, _, _ = d4, d5, d6, d7, d8, d9, ea, eb
	dN = m.G0
	g = dN - 16
	m.G0 = g
	if 33 <= uint32(l1) {
		goto k
	}
	e = l0
	l = l1
c:
	if uint32(l) < 2 {
		goto a
	}
	if uint32(l3) < uint32(l+16) {
		goto b
	}
	o = int32(uint32(l) >> 1)
	if 15 < uint32(l) {
		goto l
	}
	if uint32(l) <= 7 {
		goto m
	}
	c0 = Fn421(m, e+16, e)
	a = m.M
	c1 = 48
	c2 = 32
	a8 = Fn421(m, e+c1, e+c2)
	a = m.M
	d4 = base.B2i32(base.I32_extend8_s(a8) < 0)
	if base.I32_extend8_s(a8) < 0 {
		goto n
	}
	c3 = c2
o:
	Z = e + c3
	if base.I32_extend8_s(a8) < 0 {
		goto p
	}
	c4 = 48
q:
	a9 = e + c4
	aa = e + base.B2i32(-1 < c0<<24)<<4
	ba = e + int32(uint32(c0&128)>>3)
	ab = Fn421(m, Z, ba)
	a = m.M
	d5 = base.B2i32(base.I32_extend8_s(ab) < 0)
	if base.I32_extend8_s(ab) < 0 {
		goto r
	}
	c5 = Z
s:
	ac = Fn421(m, a9, aa)
	a = m.M
	d6 = base.B2i32(base.I32_extend8_s(ac) < 0)
	if base.I32_extend8_s(ac) < 0 {
		goto t
	}
	ad = c5
u:
	if base.I32_extend8_s(ac) < 0 {
		goto v
	}
	c6 = aa
w:
	if base.I32_extend8_s(ab) < 0 {
		goto x
	}
	ae = c6
y:
	bb = Fn421(m, ad, ae)
	a = m.M
	if base.I32_extend8_s(ab) < 0 {
		goto z
	}
	bc = ba
A:
	eV = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eW
	d7 = base.B2i32(base.I32_extend8_s(bb) < 0)
	if base.I32_extend8_s(bb) < 0 {
		goto B
	}
	bd = ae
C:
	eX = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eY
	if base.I32_extend8_s(bb) < 0 {
		goto D
	}
	be = ad
E:
	eZ = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = e0
	if base.I32_extend8_s(ac) < 0 {
		goto F
	}
	bf = a9
G:
	e1 = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(bf+8)))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = e2
	c7 = o << 4
	p = e + c7
	c8 = Fn421(m, p+16, p)
	a = m.M
	c9 = 48
	da = 32
	bg = Fn421(m, p+c9, p+da)
	a = m.M
	d8 = base.B2i32(base.I32_extend8_s(bg) < 0)
	if base.I32_extend8_s(bg) < 0 {
		goto H
	}
	db = da
I:
	af = p + db
	if base.I32_extend8_s(bg) < 0 {
		goto J
	}
	dc = 48
K:
	bh = p + dc
	ag = p + base.B2i32(-1 < c8<<24)<<4
	bi = p + int32(uint32(c8&128)>>3)
	ah = Fn421(m, af, bi)
	a = m.M
	d9 = base.B2i32(base.I32_extend8_s(ah) < 0)
	if base.I32_extend8_s(ah) < 0 {
		goto L
	}
	dd = af
M:
	ai = Fn421(m, bh, ag)
	a = m.M
	ea = base.B2i32(base.I32_extend8_s(ai) < 0)
	if base.I32_extend8_s(ai) < 0 {
		goto N
	}
	aj = dd
O:
	if base.I32_extend8_s(ai) < 0 {
		goto P
	}
	de = ag
Q:
	if base.I32_extend8_s(ah) < 0 {
		goto R
	}
	ak = de
S:
	bj = Fn421(m, aj, ak)
	a = m.M
	q = l2 + c7
	if base.I32_extend8_s(ah) < 0 {
		goto T
	}
	bk = bi
U:
	e3 = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(q))) = e4
	eb = base.B2i32(base.I32_extend8_s(bj) < 0)
	if base.I32_extend8_s(bj) < 0 {
		goto V
	}
	bl = ak
W:
	e5 = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = e6
	if base.I32_extend8_s(bj) < 0 {
		goto X
	}
	bm = aj
Y:
	e7 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = e8
	if base.I32_extend8_s(ai) < 0 {
		goto Z
	}
	bn = bh
aa:
	e9 = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(bn+8)))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = fa
	r = 4
d:
	dl = l - o
	if uint32(o) <= uint32(r) {
		goto ab
	}
	al = r
	bo = r << 4
ac:
	dm = al << 4
	s = l2 + dm
	dn = e + dm
	ff = *(*int64)(unsafe.Add(a, uint32(dn)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fg
	bp = s + -16
	ec = Fn421(m, s, bp)
	a = m.M
	if -1 < base.I32_extend8_s(ec) {
		goto ad
	}
	fh = *(*int64)(unsafe.Add(a, uint32(s)))
	fi = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(s)+8))
	fk = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(g))) = fh
	if al == 1 {
		am = l2
		goto e
	}
	bq = bo
ae:
	do = l2 + bq
	br = do + -16
	bs = do + -32
	ed = Fn421(m, g, bs)
	a = m.M
	if 0 <= base.I32_extend8_s(ed) {
		am = br
		goto e
	}
	fl = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(br))) = fm
	dp = bq + -16
	if dp != 16 {
		bq = dp
		goto ae
	}
	am = l2
e:
	fn = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(am))) = fo
ad:
	dq = al + 1
	if dq != o {
		al = dq
		bo = bo + 16
		goto ac
	}
ab:
	dr = o << 4
	z = l2 + dr
	if uint32(dl) <= uint32(r) {
		goto af
	}
	ds = r << 4
	bt = 16
	bu = z
	an = r
ag:
	dt = an << 4
	t = z + dt
	du = e + dr + dt
	fp = *(*int64)(unsafe.Add(a, uint32(du)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(t))) = fq
	bv = t + -16
	ee = Fn421(m, t, bv)
	a = m.M
	if -1 < base.I32_extend8_s(ee) {
		goto ah
	}
	fr = *(*int64)(unsafe.Add(a, uint32(t)))
	fs = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(t))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(t)+8))
	fu = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fu
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ft
	*(*int64)(unsafe.Add(a, uint32(g))) = fr
	if an == 1 {
		ao = z
		goto f
	}
	bw = bu
	dv = bt
ai:
	dw = bw + ds
	bx = dw + -16
	by = dw + -32
	ef = Fn421(m, g, by)
	a = m.M
	if 0 <= base.I32_extend8_s(ef) {
		ao = bx
		goto f
	}
	fv = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = fw
	dx = dv + 16
	if ds != dx {
		bw = bw + -16
		dv = dx
		goto ai
	}
	ao = z
f:
	fx = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = fy
ah:
	dy = an + 1
	if dy != dl {
		bt = bt + -16
		bu = bu + 16
		an = dy
		goto ag
	}
af:
	dz = -16
	dA = l<<4 + dz
	ap = e
	aq = l2
	ar = z + dz
	as = z
	at = l2 + dA
	au = e + dA
	dB = o
aj:
	bz = Fn421(m, as, aq)
	a = m.M
	eg = base.B2i32(-1 < bz<<24)
	if -1 < bz<<24 {
		goto ak
	}
	bA = as
al:
	fz = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = fA
	eh = Fn421(m, at, ar)
	a = m.M
	dC = base.I32_extend8_s(eh)
	if -1 < dC {
		goto am
	}
	bB = ar
an:
	fB = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(au))) = fC
	bC = ap + 16
	av = as + int32(uint32(bz&128)>>3)
	bD = 4
	w = aq + eg<<(uint(bD)%32)
	dD = dC >> 7
	dE = ar + dD<<(uint(bD)%32)
	dF = -1
	dG = at + (dD^dF)<<(uint(bD)%32)
	dH = dB + dF
	if dH != 0 {
		ap = bC
		aq = w
		ar = dE
		as = av
		at = dG
		au = au + -16
		dB = dH
		goto aj
	}
	aw = dE + 16
	if l&1 == 0 {
		dJ = w
		dK = av
		goto ao
	}
	ei = base.B2i32(uint32(w) < uint32(aw))
	if uint32(w) < uint32(aw) {
		goto ap
	}
	bE = av
aq:
	fD = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = fE
	dI = 4
	dJ = w + ei<<(uint(dI)%32)
	dK = av + base.B2i32(uint32(aw) <= uint32(w))<<(uint(dI)%32)
ao:
	if dJ != aw {
		goto ar
	}
	if dK == dG+16 {
		goto a
	}
ar:
	Fn92(m, 1071636, 153, 1071712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = g + 16
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bF = l2 + -16
	d = l0
	ay = l1
	az = l4
	aA = l5
as:
	if az == 0 {
		cZ = ay
		goto g
	}
	b = ay
	bG = az
at:
	I = int32(uint32(b) >> 3)
	u = d + I*112
	v = d + I<<6
	if uint32(b) < 64 {
		goto au
	}
	if uint32(I) < 8 {
		J = d
		K = v
		L = u
		goto av
	}
	A = int32(uint32(I) >> 3)
	aB = A << 6
	aC = A * 112
	dO = Fn420(m, d, d+aB, d+aC, A)
	a = m.M
	dP = Fn420(m, v, v+aB, v+aC, A)
	a = m.M
	dQ = Fn420(m, u, u+aB, u+aC, A)
	a = m.M
	J = dO
	K = dP
	L = dQ
av:
	bH = Fn421(m, J, K)
	a = m.M
	dR = Fn421(m, J, L)
	a = m.M
	if base.I32_extend8_s(bH^dR) < 0 {
		bJ = J
		goto aw
	}
	dS = Fn421(m, K, L)
	a = m.M
	if base.I32_extend8_s(dS^bH) < 0 {
		goto ax
	}
	bI = K
ay:
	bJ = bI
aw:
	f = bJ
h:
	N = bG + -1
	ej = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ek
	bM = int32(uint32(f-d) >> 4)
	if aA == 0 {
		goto az
	}
	dV = Fn421(m, aA, f)
	a = m.M
	if -1 < base.I32_extend8_s(dV) {
		goto i
	}
az:
	if uint32(l3) < uint32(b) {
		goto b
	}
	bN = b << 4
	aD = l2 + bN
	aE = 0
	O = d
	aF = aD
	B = bM
aA:
	bO = B + -3
	if uint32(B) < uint32(bO) {
		goto aB
	}
	bP = bO
aC:
	bQ = d + bP<<4
	if uint32(bQ) <= uint32(O) {
		aJ = aE
		P = O
		aK = aF
		goto aD
	}
	aG = aE
	j = O
	C = aF
aE:
	bR = Fn421(m, j, f)
	a = m.M
	if base.I32_extend8_s(bR) < 0 {
		goto aF
	}
	bS = C + -16
aG:
	bT = bS + aG<<4
	el = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = em
	bU = j + 16
	bV = Fn421(m, bU, f)
	a = m.M
	if base.I32_extend8_s(bV) < 0 {
		goto aH
	}
	bW = C + -32
aI:
	bX = aG + int32(uint32(bR&128)>>7)
	bY = bW + bX<<4
	en = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(bY))) = eo
	bZ = j + 32
	b0 = Fn421(m, bZ, f)
	a = m.M
	if base.I32_extend8_s(b0) < 0 {
		goto aJ
	}
	b1 = C + -48
aK:
	b2 = bX + int32(uint32(bV&128)>>7)
	b3 = b1 + b2<<4
	ep = *(*int64)(unsafe.Add(a, uint32(j+40)))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(b3))) = eq
	aH = C + -64
	b4 = j + 48
	b5 = Fn421(m, b4, f)
	a = m.M
	if base.I32_extend8_s(b5) < 0 {
		goto aL
	}
	b6 = aH
aM:
	b7 = 128
	b8 = 7
	b9 = b2 + int32(uint32(b0&b7)>>(uint(b8)%32))
	ca = b6 + b9<<4
	er = *(*int64)(unsafe.Add(a, uint32(j+56)))
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(ca))) = es
	cb = b9 + int32(uint32(b5&b7)>>(uint(b8)%32))
	aI = j + 64
	if uint32(aI) < uint32(bQ) {
		aG = cb
		j = aI
		C = aH
		goto aE
	}
	aJ = cb
	P = aI
	aK = aH
aD:
	cc = d + B<<4
	if uint32(cc) <= uint32(P) {
		h = aJ
		Q = P
		ci = aK
		goto aN
	}
	aL = aJ
	D = P
	cd = aK
aO:
	aM = cd + -16
	ce = Fn421(m, D, f)
	a = m.M
	if base.I32_extend8_s(ce) < 0 {
		goto aP
	}
	cf = aM
aQ:
	cg = cf + aL<<4
	et = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(cg))) = eu
	ch = aL + int32(uint32(ce&128)>>7)
	aN = D + 16
	if uint32(aN) < uint32(cc) {
		aL = ch
		D = aN
		cd = aM
		goto aO
	}
	h = ch
	Q = aN
	ci = aM
aN:
	if B == b {
		goto aR
	}
	cj = ci + -16
	ck = cj + h<<4
	ev = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(ck))) = ew
	aE = h
	O = Q + 16
	aF = cj
	B = b
	goto aA
g:
	Fn413(m, d, cZ, l2, l3, 1, l6)
	a = m.M
	goto a
aS:
	d2 = m.G0
	n = d2 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1092140
	d3 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1084368
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Y = 1084384
	d1 = m.G0
	c = d1 - 32
	m.G0 = c
	if uint32(b) < uint32(i) {
		goto aU
	}
	if uint32(b) < uint32(b) {
		goto aV
	}
	ax = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(i) <= uint32(b) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ax | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if uint32(l3) < uint32(b) {
		goto b
	}
	cq = b << 4
	aS = l2 + cq
	T = d
	aT = aS
	E = bM
	aU = 0
aY:
	cr = E + -3
	if uint32(E) < uint32(cr) {
		goto aZ
	}
	cs = cr
a0:
	ct = d + cs<<4
	if uint32(ct) <= uint32(T) {
		U = T
		aZ = aT
		a0 = aU
		goto a1
	}
	k = T
	F = aT
	aV = aU
a2:
	cu = Fn421(m, f, k)
	a = m.M
	dW = base.B2i32(-1 < cu<<24)
	if -1 < cu<<24 {
		goto a3
	}
	cv = F + -16
a4:
	cw = cv + aV<<4
	eD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = eE
	cx = k + 16
	cy = Fn421(m, f, cx)
	a = m.M
	dX = base.B2i32(-1 < cy<<24)
	if -1 < cy<<24 {
		goto a5
	}
	cz = F + -32
a6:
	cA = aV + dW
	cB = cz + cA<<4
	aW = 24
	eF = *(*int64)(unsafe.Add(a, uint32(k+aW)))
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(cB))) = eG
	cC = k + 32
	cD = Fn421(m, f, cC)
	a = m.M
	dY = base.B2i32(-1 < cD<<(uint(aW)%32))
	if -1 < cD<<(uint(aW)%32) {
		goto a7
	}
	cE = F + -48
a8:
	cF = cA + dX
	cG = cE + cF<<4
	eH = *(*int64)(unsafe.Add(a, uint32(k+40)))
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = eI
	aX = F + -64
	cH = k + 48
	cI = Fn421(m, f, cH)
	a = m.M
	dZ = base.B2i32(-1 < cI<<24)
	if -1 < cI<<24 {
		goto a9
	}
	cJ = aX
ba:
	cK = cF + dY
	cL = cJ + cK<<4
	eJ = *(*int64)(unsafe.Add(a, uint32(k+56)))
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cL))) = eK
	cM = cK + dZ
	aY = k + 64
	if uint32(aY) < uint32(ct) {
		k = aY
		F = aX
		aV = cM
		goto a2
	}
	U = aY
	aZ = aX
	a0 = cM
a1:
	cN = d + E<<4
	if uint32(cN) <= uint32(U) {
		V = U
		cT = aZ
		i = a0
		goto bb
	}
	G = U
	cO = aZ
	a1 = a0
bc:
	a2 = cO + -16
	cP = Fn421(m, f, G)
	a = m.M
	d0 = base.B2i32(-1 < cP<<24)
	if -1 < cP<<24 {
		goto bd
	}
	cQ = a2
be:
	cR = cQ + a1<<4
	eL = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(cR)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = eM
	cS = a1 + d0
	a3 = G + 16
	if uint32(a3) < uint32(cN) {
		G = a3
		cO = a2
		a1 = cS
		goto bc
	}
	V = a3
	cT = a2
	i = cS
bb:
	if E == b {
		goto bf
	}
	cU = l2 + i<<4
	eN = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = eO
	T = V + 16
	aT = cT + -16
	E = b
	aU = i + 1
	goto aY
au:
	bK = Fn421(m, d, v)
	a = m.M
	dT = Fn421(m, d, u)
	a = m.M
	if base.I32_extend8_s(bK^dT) < 0 {
		f = d
		goto h
	}
	dU = Fn421(m, v, u)
	a = m.M
	if base.I32_extend8_s(dU^bK) < 0 {
		goto bg
	}
	bL = v
bh:
	f = bL
	goto h
ax:
	bI = L
	goto ay
bg:
	bL = u
	goto bh
i:
	goto aX
aR:
	R = h << 4
	if R == 0 {
		goto bi
	}
	base.MemoryCopy(m, d, l2, R)
bi:
	aO = b - h
	if b == h {
		goto j
	}
	cl = d + R
	if b == h+1 {
		aR = 0
		goto bj
	}
	x = cl
	S = bF + bN
	aP = 0
bk:
	ex = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ey
	cm = aD + (aP^268435454)<<4
	ez = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(cm+8)))
	*(*int64)(unsafe.Add(a, uint32(x+24))) = eA
	aQ = aP + 2
	if aO&-2 != aQ {
		x = x + 32
		S = S + -32
		aP = aQ
		goto bk
	}
	if aO&1 == 0 {
		goto j
	}
	aR = aQ
bj:
	cn = 4
	co = cl + aR<<(uint(cn)%32)
	cp = aD + (aR^-1)<<(uint(cn)%32)
	eB = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(co))) = eC
j:
	if h == 0 {
		goto i
	}
	if uint32(b) < uint32(h) {
		goto aS
	}
	Fn430(m, d+R, aO, l2, l3, N, g, l6)
	a = m.M
	if uint32(h) < 33 {
		e = d
		l = h
		goto c
	}
	if N == 0 {
		cZ = h
		goto g
	}
	b = h
	bG = N
	goto at
aB:
	bP = 0
	goto aC
aF:
	bS = l2
	goto aG
aH:
	bW = l2
	goto aI
aJ:
	b1 = l2
	goto aK
aL:
	b6 = l2
	goto aM
aP:
	cf = l2
	goto aQ
bf:
	a4 = i << 4
	if a4 == 0 {
		goto bl
	}
	base.MemoryCopy(m, d, l2, a4)
bl:
	if b == i {
		goto a
	}
	H = b - i
	W = d + a4
	if b == i+1 {
		a7 = 0
		goto bm
	}
	y = W
	X = bF + cq
	a5 = 0
bn:
	eP = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(y))) = eQ
	cV = aS + (a5^268435454)<<4
	eR = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(cV+8)))
	*(*int64)(unsafe.Add(a, uint32(y+24))) = eS
	a6 = a5 + 2
	if H&-2 != a6 {
		y = y + 32
		X = X + -32
		a5 = a6
		goto bn
	}
	if H&1 == 0 {
		goto bo
	}
	a7 = a6
bm:
	cW = 4
	cX = W + a7<<(uint(cW)%32)
	cY = aS + (a7^-1)<<(uint(cW)%32)
	eT = *(*int64)(unsafe.Add(a, uint32(cY)+8))
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(cY)))
	*(*int64)(unsafe.Add(a, uint32(cX))) = eU
bo:
	if uint32(b) < uint32(i) {
		goto aT
	}
	if uint32(H) < 33 {
		e = W
		l = H
		goto c
	}
	d = W
	ay = H
	az = N
	aA = 0
	goto as
aZ:
	cs = 0
	goto a0
a3:
	cv = l2
	goto a4
a5:
	cz = l2
	goto a6
a7:
	cE = l2
	goto a8
a9:
	cJ = l2
	goto ba
bd:
	cQ = l2
	goto be
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ax | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dM = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dM | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dL = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dL | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fb = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fc
	di = o << 4
	dj = l2 + di
	dk = e + di
	fd = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = fe
	r = 1
	goto d
l:
	df = 4
	dg = l2 + l<<(uint(df)%32)
	Fn425(m, e, l2, dg)
	a = m.M
	dh = o << (uint(df) % 32)
	Fn425(m, e+dh, l2+dh, dg+128)
	a = m.M
	r = 8
	goto d
n:
	c3 = c1
	goto o
p:
	c4 = 32
	goto q
r:
	c5 = aa
	goto s
t:
	ad = a9
	goto u
v:
	c6 = Z
	goto w
x:
	ae = ba
	goto y
z:
	bc = Z
	goto A
B:
	bd = ad
	goto C
D:
	be = ae
	goto E
F:
	bf = aa
	goto G
H:
	db = c9
	goto I
J:
	dc = 32
	goto K
L:
	dd = ag
	goto M
N:
	aj = bh
	goto O
P:
	de = af
	goto Q
R:
	ak = bi
	goto S
T:
	bk = af
	goto U
V:
	bl = aj
	goto W
X:
	bm = ak
	goto Y
Z:
	bn = ag
	goto aa
ak:
	bA = aq
	goto al
am:
	bB = at
	goto an
ap:
	bE = w
	goto aq
}
func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c8, d, bQ, e, ba, bb, bc, b, bR, an, y, z, T, bd, be, c9 int32
	var da, db, ao, ap, aq, dc, ar, bS, dd, de, bT, bU, bV, df, as, bW int32
	var dg, dh, bX, bY, l, at, bZ, di, b0, b1, bf, bg, au, bh, bi, b2 int32
	var bj, A, b3, bk, b4, av, dj, b5, aw, b6, bl, h, F, b7, b8, ax int32
	var ay, bm, b9, n, G, bn, az, bo, bp, ca, aA, aB, cb, bq, br, aC int32
	var bs, bt, cc, cd, B, bu, bv, ce, aD, dk, cf, aE, cg, bw, ch, H int32
	var i, aF, bx, U, aG, o, I, by, aH, bz, bA, ci, aI, aJ, aK, dl int32
	var c, dm, s, dn, cj, f, r, ck, C, do, cl, cm, bB, J, dp, cn int32
	var aL, co, bC, j, cp, cq, aM, bD, aN, dq, cr, aO, t, dr, aP, cs int32
	var aQ, bE, V, K, ds, W, X, Y, ct, u, dt, cu, cv, bF, L, du int32
	var cw, aR, cx, bG, k, cy, cz, aS, bH, aT, dv, cA, aU, v, dw, aV int32
	var cB, aW, bI, g, Z, N, dx, aa, ab, ac, cC, aX, aY, D, cD, bJ int32
	var aZ, cE, p, w, ad, dy, cF, bK, cG, ae, af, dz, cH, cI, O, cJ int32
	var cK, P, cL, a0, bL, bM, cM, q, x, ag, dA, cN, cO, bN, cP, ah int32
	var ai, dB, cQ, cR, Q, cS, cT, cU, R, a1, S, a2, a3, cV, a4, dC int32
	var bO, bP, dD, aj, dE, a5, a6, dF, ak, cW, al, cX, E, a7, cY, cZ int32
	var c0, c1, c2, a8, dG, am, c3, c4, c5 int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, a9, c6, c7, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	_, _, _, _, _, _, _, _, _ = dp, dq, dr, ds, du, dv, dw, dx, dF
	c8 = m.G0
	d = c8 - 32
	m.G0 = d
	if 33 <= uint32(l1) {
		goto j
	}
	f = l0
	r = l1
c:
	if uint32(r) < 2 {
		goto a
	}
	if uint32(l3) < uint32(r+16) {
		goto b
	}
	ck = 1
	C = int32(uint32(r) >> (uint(ck) % 32))
	if uint32(r) <= 7 {
		goto k
	}
	do = Fn421(m, f+32, f)
	a = m.M
	cl = 96
	cm = 64
	bB = Fn421(m, f+cl, f+cm)
	a = m.M
	J = 255
	dp = base.B2i32(bB&J == J)
	if bB&J == J {
		goto l
	}
	cn = cm
m:
	aL = f + cn
	if bB&J == J {
		goto n
	}
	co = 96
o:
	bC = f + co
	j = 255
	cp = do & j
	cq = 5
	aM = f + base.B2i32(cp != j)<<(uint(cq)%32)
	bD = f + base.B2i32(cp == j)<<(uint(cq)%32)
	aN = Fn421(m, aL, bD)
	a = m.M
	dq = base.B2i32(aN&j == j)
	if aN&j == j {
		goto p
	}
	cr = aL
q:
	aO = Fn421(m, bC, aM)
	a = m.M
	t = 255
	dr = base.B2i32(aO&t == t)
	if aO&t == t {
		goto r
	}
	aP = cr
s:
	if aO&t == t {
		goto t
	}
	cs = aM
u:
	if aN&j == j {
		goto v
	}
	aQ = cs
w:
	bE = Fn421(m, aP, aQ)
	a = m.M
	if aN&j == j {
		goto x
	}
	V = bD
y:
	ep = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = es
	K = 255
	ds = base.B2i32(bE&K == K)
	if bE&K == K {
		goto z
	}
	W = aQ
A:
	et = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = ew
	if bE&K == K {
		goto B
	}
	X = aP
C:
	ex = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = eA
	if aO&t == t {
		goto D
	}
	Y = bC
E:
	eB = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = eE
	ct = C << 5
	u = f + ct
	dt = Fn421(m, u+32, u)
	a = m.M
	cu = 96
	cv = 64
	bF = Fn421(m, u+cu, u+cv)
	a = m.M
	L = 255
	du = base.B2i32(bF&L == L)
	if bF&L == L {
		goto F
	}
	cw = cv
G:
	aR = u + cw
	if bF&L == L {
		goto H
	}
	cx = 96
I:
	bG = u + cx
	k = 255
	cy = dt & k
	cz = 5
	aS = u + base.B2i32(cy != k)<<(uint(cz)%32)
	bH = u + base.B2i32(cy == k)<<(uint(cz)%32)
	aT = Fn421(m, aR, bH)
	a = m.M
	dv = base.B2i32(aT&k == k)
	if aT&k == k {
		goto J
	}
	cA = aR
K:
	aU = Fn421(m, bG, aS)
	a = m.M
	v = 255
	dw = base.B2i32(aU&v == v)
	if aU&v == v {
		goto L
	}
	aV = cA
M:
	if aU&v == v {
		goto N
	}
	cB = aS
O:
	if aT&k == k {
		goto P
	}
	aW = cB
Q:
	bI = Fn421(m, aV, aW)
	a = m.M
	g = l2 + ct
	if aT&k == k {
		goto R
	}
	Z = bH
S:
	eF = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eI
	N = 255
	dx = base.B2i32(bI&N == N)
	if bI&N == N {
		goto T
	}
	aa = aW
U:
	eJ = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = eM
	if bI&N == N {
		goto V
	}
	ab = aV
W:
	eN = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = eQ
	if aU&v == v {
		goto X
	}
	ac = bG
Y:
	eR = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = eU
	D = 4
Z:
	cD = r - C
	if uint32(C) <= uint32(D) {
		goto aa
	}
	bJ = D << 5
	aZ = D
ab:
	cE = aZ << 5
	p = l2 + cE
	w = f + cE
	e3 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(p))) = e6
	ad = p + -32
	dy = Fn421(m, p, ad)
	a = m.M
	cF = 255
	if dy&cF != cF {
		goto ac
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(p))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fe
	if aZ == 1 {
		O = l2
		goto d
	}
	bK = bJ
ad:
	cG = l2 + bK
	ae = cG + -32
	af = cG + -64
	dz = Fn421(m, d, af)
	a = m.M
	cH = 255
	if dz&cH != cH {
		O = ae
		goto d
	}
	ff = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = fi
	cI = bK + -32
	if cI != 32 {
		bK = cI
		goto ad
	}
	O = l2
d:
	fj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(O))) = fm
ac:
	cJ = aZ + 1
	if cJ != C {
		bJ = bJ + 32
		aZ = cJ
		goto ab
	}
aa:
	cK = C << 5
	P = l2 + cK
	if uint32(cD) <= uint32(D) {
		goto ae
	}
	cL = D << 5
	a0 = D
	bL = P
	bM = 32
af:
	cM = a0 << 5
	q = P + cM
	x = f + cK + cM
	fn = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fq
	ag = q + -32
	dA = Fn421(m, q, ag)
	a = m.M
	cN = 255
	if dA&cN != cN {
		goto ag
	}
	fr = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fy
	if a0 == 1 {
		Q = P
		goto e
	}
	cO = bM
	bN = bL
ah:
	cP = bN + cL
	ah = cP + -32
	ai = cP + -64
	dB = Fn421(m, d, ai)
	a = m.M
	cQ = 255
	if dB&cQ != cQ {
		Q = ah
		goto e
	}
	fz = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fC
	cR = cO + 32
	if cL != cR {
		cO = cR
		bN = bN + -32
		goto ah
	}
	Q = P
e:
	fD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = fG
ag:
	cS = a0 + 1
	if cS != cD {
		a0 = cS
		bL = bL + 32
		bM = bM + -32
		goto af
	}
ae:
	cT = -32
	cU = r<<5 + cT
	R = f
	a1 = l2
	S = f + cU
	a2 = P + cT
	a3 = P
	cV = C
	a4 = l2 + cU
ai:
	dC = Fn421(m, a3, a1)
	a = m.M
	bO = 255
	bP = dC & bO
	dD = base.B2i32(bP == bO)
	if bP == bO {
		goto aj
	}
	aj = a1
ak:
	fH = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(R))) = fK
	dE = Fn421(m, a4, a2)
	a = m.M
	a5 = 255
	a6 = dE & a5
	dF = base.B2i32(a6 == a5)
	if a6 == a5 {
		goto al
	}
	ak = a4
am:
	fL = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(S))) = fO
	cW = -32
	al = R + 32
	cX = 5
	E = a1 + base.B2i32(bP != 255)<<(uint(cX)%32)
	a7 = a3 + dD<<(uint(cX)%32)
	if a6 == a5 {
		goto an
	}
	cY = 0
ao:
	cZ = a2 + cY
	if a6 != 255 {
		goto ap
	}
	c0 = 0
aq:
	c1 = a4 + c0
	c2 = cV + -1
	if c2 != 0 {
		R = al
		a1 = E
		S = S + cW
		a2 = cZ
		a3 = a7
		cV = c2
		a4 = c1
		goto ai
	}
	a8 = cZ + 32
	if r&1 == 0 {
		c4 = E
		c5 = a7
		goto ar
	}
	dG = base.B2i32(uint32(E) < uint32(a8))
	if uint32(E) < uint32(a8) {
		goto as
	}
	am = a7
at:
	fP = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(al))) = fS
	c3 = 5
	c4 = E + dG<<(uint(c3)%32)
	c5 = a7 + base.B2i32(uint32(a8) <= uint32(E))<<(uint(c3)%32)
ar:
	if c4 != a8 {
		goto au
	}
	if c5 == c1+32 {
		goto a
	}
au:
	Fn92(m, 1071636, 153, 1071712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = l2 + -32
	e = l0
	ba = l1
	bb = l4
	bc = l5
av:
	if bb == 0 {
		cj = ba
		goto f
	}
	b = ba
	bR = bb
aw:
	an = int32(uint32(b) >> 3)
	y = e + an*224
	z = e + an<<7
	if uint32(b) < 64 {
		goto ax
	}
	if uint32(an) < 8 {
		ao = e
		ap = z
		aq = y
		goto ay
	}
	T = int32(uint32(an) >> 3)
	bd = T << 7
	be = T * 224
	c9 = Fn422(m, e, e+bd, e+be, T)
	a = m.M
	da = Fn422(m, z, z+bd, z+be, T)
	a = m.M
	db = Fn422(m, y, y+bd, y+be, T)
	a = m.M
	ao = c9
	ap = da
	aq = db
ay:
	dc = Fn421(m, ao, ap)
	a = m.M
	ar = 255
	bS = base.B2i32(dc&ar == ar)
	dd = Fn421(m, ao, aq)
	a = m.M
	if bS^base.B2i32(dd&ar == ar) != 0 {
		bV = ao
		goto az
	}
	de = Fn421(m, ap, aq)
	a = m.M
	bT = 255
	if bS^base.B2i32(de&bT == bT) != 0 {
		goto aA
	}
	bU = ap
aB:
	bV = bU
az:
	l = bV
g:
	at = bR + -1
	dH = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d))) = dK
	bZ = int32(uint32(l-e) >> 5)
	if bc == 0 {
		goto aC
	}
	di = Fn421(m, bc, l)
	a = m.M
	b0 = 255
	if di&b0 != b0 {
		goto h
	}
aC:
	if uint32(l3) < uint32(b) {
		goto b
	}
	b1 = b << 5
	bf = l2 + b1
	bg = 0
	au = e
	bh = bf
	bi = bZ
aD:
	b2 = e + bi<<5
	if uint32(b2) <= uint32(au) {
		h = bg
		F = au
		b7 = bh
		goto aE
	}
	bj = bg
	A = au
	b3 = bh
aF:
	bk = b3 + -32
	b4 = Fn421(m, A, l)
	a = m.M
	av = 255
	dj = base.B2i32(b4&av == av)
	if b4&av == av {
		goto aG
	}
	b5 = bk
aH:
	aw = b5 + bj<<5
	dL = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = dO
	b6 = bj + dj
	bl = A + 32
	if uint32(bl) < uint32(b2) {
		bj = b6
		A = bl
		b3 = bk
		goto aF
	}
	h = b6
	F = bl
	b7 = bk
aE:
	if bi == b {
		goto aI
	}
	b8 = b7 + -32
	ax = b8 + h<<5
	dP = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = dS
	bg = h
	au = F + 32
	bh = b8
	bi = b
	goto aD
f:
	Fn415(m, e, cj, l2, l3, 1, l6)
	a = m.M
	goto a
aJ:
	dm = m.G0
	s = dm - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1092140
	dn = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(dn)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1084368
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn1631(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aK = 1084384
	dl = m.G0
	c = dl - 32
	m.G0 = c
	if uint32(b) < uint32(i) {
		goto aL
	}
	if uint32(b) < uint32(b) {
		goto aM
	}
	a9 = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(i) <= uint32(b) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if uint32(l3) < uint32(b) {
		goto b
	}
	cb = b << 5
	bq = l2 + cb
	br = bq
	aC = e
	bs = bZ
	bt = 0
aP:
	cc = e + bs<<5
	if uint32(cc) <= uint32(aC) {
		ch = br
		H = aC
		i = bt
		goto aQ
	}
	cd = br
	B = aC
	bu = bt
aR:
	bv = cd + -32
	ce = Fn421(m, l, B)
	a = m.M
	aD = 255
	dk = base.B2i32(ce&aD != aD)
	if ce&aD != aD {
		goto aS
	}
	cf = bv
aT:
	aE = cf + bu<<5
	d5 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = d8
	cg = bu + dk
	bw = B + 32
	if uint32(bw) < uint32(cc) {
		cd = bv
		B = bw
		bu = cg
		goto aR
	}
	ch = bv
	H = bw
	i = cg
aQ:
	if bs == b {
		goto aU
	}
	aF = l2 + i<<5
	d9 = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = ec
	br = ch + -32
	aC = H + 32
	bs = b
	bt = i + 1
	goto aP
ax:
	df = Fn421(m, e, z)
	a = m.M
	as = 255
	bW = base.B2i32(df&as == as)
	dg = Fn421(m, e, y)
	a = m.M
	if bW^base.B2i32(dg&as == as) != 0 {
		l = e
		goto g
	}
	dh = Fn421(m, z, y)
	a = m.M
	bX = 255
	if bW^base.B2i32(dh&bX == bX) != 0 {
		goto aV
	}
	bY = z
aW:
	l = bY
	goto g
aA:
	bU = aq
	goto aB
aV:
	bY = y
	goto aW
h:
	goto aO
aI:
	ay = h << 5
	if ay == 0 {
		goto aX
	}
	base.MemoryCopy(m, e, l2, ay)
aX:
	bm = b - h
	if b == h {
		goto i
	}
	b9 = e + ay
	if b == h+1 {
		bp = 0
		goto aY
	}
	n = b9
	G = bQ + b1
	bn = 0
aZ:
	dT = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dW
	az = bf + (bn^134217726)<<5
	dX = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(n+32))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(n+40))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(n+48))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(az+24)))
	*(*int64)(unsafe.Add(a, uint32(n+56))) = d0
	bo = bn + 2
	if bm&-2 != bo {
		n = n + 64
		G = G + -64
		bn = bo
		goto aZ
	}
	if bm&1 == 0 {
		goto i
	}
	bp = bo
aY:
	ca = 5
	aA = b9 + bp<<(uint(ca)%32)
	aB = bf + (bp^-1)<<(uint(ca)%32)
	d1 = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = d4
i:
	if h == 0 {
		goto h
	}
	if uint32(b) < uint32(h) {
		goto aJ
	}
	Fn431(m, e+ay, bm, l2, l3, at, d, l6)
	a = m.M
	if uint32(h) < 33 {
		f = e
		r = h
		goto c
	}
	if at == 0 {
		cj = h
		goto f
	}
	b = h
	bR = at
	goto aw
aG:
	b5 = l2
	goto aH
aU:
	bx = i << 5
	if bx == 0 {
		goto a0
	}
	base.MemoryCopy(m, e, l2, bx)
a0:
	if b == i {
		goto a
	}
	U = b - i
	aG = e + bx
	if b == i+1 {
		bA = 0
		goto a1
	}
	o = aG
	I = bQ + cb
	by = 0
a2:
	ed = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(o))) = eg
	aH = bq + (by^134217726)<<5
	eh = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(o+32))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(o+40))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(o+48))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(aH+24)))
	*(*int64)(unsafe.Add(a, uint32(o+56))) = ek
	bz = by + 2
	if U&-2 != bz {
		o = o + 64
		I = I + -64
		by = bz
		goto a2
	}
	if U&1 == 0 {
		goto a3
	}
	bA = bz
a1:
	ci = 5
	aI = aG + bA<<(uint(ci)%32)
	aJ = bq + (bA^-1)<<(uint(ci)%32)
	el = *(*int64)(unsafe.Add(a, uint32(aJ)+24))
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = eo
a3:
	if uint32(b) < uint32(i) {
		goto aK
	}
	if uint32(U) < 33 {
		f = aG
		r = U
		goto c
	}
	e = aG
	ba = U
	bb = at
	bc = 0
	goto av
aS:
	cf = l2
	goto aT
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	c7 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c7 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c7 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	c6 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c6 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c6 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eV = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eY
	cC = C << 5
	aX = l2 + cC
	aY = f + cC
	eZ = *(*int64)(unsafe.Add(a, uint32(aY)+24))
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = e2
	D = ck
	goto Z
l:
	cn = cl
	goto m
n:
	co = 64
	goto o
p:
	cr = aM
	goto q
r:
	aP = bC
	goto s
t:
	cs = aL
	goto u
v:
	aQ = bD
	goto w
x:
	V = aL
	goto y
z:
	W = aP
	goto A
B:
	X = aQ
	goto C
D:
	Y = aM
	goto E
F:
	cw = cu
	goto G
H:
	cx = 64
	goto I
J:
	cA = aS
	goto K
L:
	aV = bG
	goto M
N:
	cB = aR
	goto O
P:
	aW = bH
	goto Q
R:
	Z = aR
	goto S
T:
	aa = aV
	goto U
V:
	ab = aW
	goto W
X:
	ac = aS
	goto Y
aj:
	aj = a3
	goto ak
al:
	ak = a2
	goto am
an:
	cY = cW
	goto ao
ap:
	c0 = -32
	goto aq
as:
	am = E
	goto at
}
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e4, q, cI, d, a0, a1, ae, b, cJ, af, r, s, N, a2, a3, e5 int32
	var e6, e7, ag, ah, ai, cK, cL, cM, cN, z, A, cO, cP, cQ, B, cR int32
	var cS, cT, a4, cU, cV, cW, cX, cY, cZ, c0, c1, c2, C, D, a5, a6 int32
	var a7, a8, c3, c4, c5, c6, c7, aj, c8, E, a9, ba, bb, bc, c9, da int32
	var db, dc, dd, ak, de, bd, be, bf, bg, bh, df, dg, dh, di, dj, al int32
	var dk, dl, g, am, dm, dn, e8, e9, do, bi, bj, bk, bl, bm, bn, dp int32
	var dq, dr, ds, dt, an, du, dv, bo, bp, ao, bq, br, dw, bs, t, dx int32
	var bt, dy, fa, fb, dz, dA, bu, bv, bw, bx, by, bz, dB, dC, dD, dE int32
	var dF, ap, bA, dG, aq, dH, bB, h, F, dI, dJ, ar, as, bC, dK, l int32
	var G, bD, at, bE, bF, dL, au, av, dM, bG, aw, bH, bI, bJ, dN, u int32
	var bK, dO, bL, dP, fc, fd, dQ, bM, dR, bN, bO, bP, bQ, bR, dS, dT int32
	var dU, dV, dW, ax, bS, fe, dX, ay, dY, bT, H, i, dZ, az, bU, O int32
	var aA, n, I, bV, aB, bW, bX, d0, aC, aD, aE, ff, c, fg, p, fh int32
	var d1, j, o, d2, P, d3, k, J, v, d4, aF, bY, d5, e, Q, bZ int32
	var fi, w, b0, b1, b2, b3, b4, d6, d7, d8, d9, ea, aG, eb, aH, fj int32
	var b5, aI, aJ, R, fk, b6, b7, b8, b9, ca, ec, ed, ee, ef, eg, aK int32
	var eh, aL, cb, S, cc, cd, fl, ei, aM, ce, cf, aN, ej, f, T, cg int32
	var fm, x, ch, ci, cj, ck, cl, ek, el, em, en, eo, aO, ep, aP, fn int32
	var cm, eq, aQ, aR, U, fo, cn, co, cp, cq, cr, er, es, et, eu, ev int32
	var aS, ew, aT, ex, ey, V, cs, ct, fp, ez, eA, eB, K, eC, W, L int32
	var X, Y, Z, eD, fq, fr, eE, cu, cv, cw, cx, cy, cz, eF, eG, eH int32
	var eI, eJ, aU, aV, fs, aa, eK, ft, fu, eL, cA, cB, cC, cD, cE, cF int32
	var eM, eN, eO, eP, eQ, aW, cG, ab, cH, y, eR, aX, eS, eT, eU, eV int32
	var ac, eW, aY, fv, ad, eX, eY, eZ int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, aZ, e0, e1, ge int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, e2, gq, gr, gs, gt, gu int64
	var gv, gw, gx, gy, gz, gA, gB, gC, e3, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	e4 = m.G0
	q = e4 - 32
	m.G0 = q
	if 33 <= uint32(l1) {
		goto v
	}
	j = l0
	o = l1
c:
	if uint32(o) < 2 {
		goto a
	}
	if uint32(l3) < uint32(o+16) {
		goto b
	}
	d2 = 1
	P = int32(uint32(o) >> (uint(d2) % 32))
	d3 = P << 5
	k = l2 + d3
	J = j + d3
	if uint32(o) <= 7 {
		goto w
	}
	Fn424(m, j, l2)
	a = m.M
	Fn424(m, J, k)
	a = m.M
	v = 4
x:
	d4 = o - P
	if uint32(P) <= uint32(v) {
		goto y
	}
	aF = v
	bY = v << 5
z:
	d5 = aF << 5
	e = l2 + d5
	Q = j + d5
	gm = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gp
	e2 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = e2
	bZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	fi = *(*int32)(unsafe.Add(a, uint32(e+-28)))
	w = base.I32_wrap_i64(e2)
	b0 = *(*int32)(unsafe.Add(a, uint32(e+-24)))
	if uint32(w) < uint32(b0) {
		goto A
	}
	b1 = b0
B:
	b2 = 0
	if b1 == b2 {
		aG = b2
		goto d
	}
	b3 = bZ
	b4 = fi
	d6 = b1
C:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if d7 != d8 {
		goto D
	}
	d9 = 1
	ea = d6 + -1
	if ea != 0 {
		b3 = b3 + d9
		b4 = b4 + d9
		d6 = ea
		goto C
	}
	aG = b2
d:
	if aG != 0 {
		goto E
	}
	eb = w - b0
F:
	if -1 < eb {
		goto G
	}
	aH = e + -32
	gq = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gs
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	gt = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gt
	b5 = Q + 12
	if aF == 1 {
		S = e
		cc = l2
		goto e
	}
	aI = bY
H:
	aJ = l2 + aI
	R = aJ + -32
	fk = *(*int32)(unsafe.Add(a, uint32(aJ+-60)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ+-56)))
	if uint32(w) < uint32(b6) {
		goto I
	}
	b7 = b6
J:
	b8 = 0
	if b7 == b8 {
		aK = b8
		goto f
	}
	b9 = bZ
	ca = fk
	ec = b7
K:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if ed != ee {
		goto L
	}
	ef = 1
	eg = ec + -1
	if eg != 0 {
		b9 = b9 + ef
		ca = ca + ef
		ec = eg
		goto K
	}
	aK = b8
f:
	if aK != 0 {
		goto M
	}
	eh = w - b6
N:
	if 0 <= eh {
		S = aJ
		cc = R
		goto e
	}
	aL = l2 + aI + -64
	gu = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(R))) = gx
	cb = aI + -32
	if cb != 32 {
		aI = cb
		goto H
	}
	S = l2 + cb
	cc = l2
e:
	*(*int32)(unsafe.Add(a, uint32(cc))) = fj
	*(*int32)(unsafe.Add(a, uint32(S+-24))) = w
	*(*int32)(unsafe.Add(a, uint32(S+-28))) = bZ
	cd = S + -20
	gy = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(cd))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = gz
	fl = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = fl
G:
	ei = aF + 1
	if ei != P {
		aF = ei
		bY = bY + 32
		goto z
	}
y:
	if uint32(d4) <= uint32(v) {
		goto O
	}
	aM = v << 5
	ce = 32
	cf = k
	aN = v
P:
	ej = aN << 5
	f = k + ej
	T = J + ej
	gA = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(f))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gC
	e3 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = e3
	cg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fm = *(*int32)(unsafe.Add(a, uint32(f+-28)))
	x = base.I32_wrap_i64(e3)
	ch = *(*int32)(unsafe.Add(a, uint32(f+-24)))
	if uint32(x) < uint32(ch) {
		goto Q
	}
	ci = ch
R:
	cj = 0
	if ci == cj {
		aO = cj
		goto g
	}
	ck = cg
	cl = fm
	ek = ci
S:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if el != em {
		goto T
	}
	en = 1
	eo = ek + -1
	if eo != 0 {
		ck = ck + en
		cl = cl + en
		ek = eo
		goto S
	}
	aO = cj
g:
	if aO != 0 {
		goto U
	}
	ep = x - ch
V:
	if -1 < ep {
		goto W
	}
	aP = f + -32
	gD = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gF
	fn = *(*int32)(unsafe.Add(a, uint32(f)))
	gG = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(f))) = gG
	cm = T + 12
	if aN == 1 {
		V = f
		cs = k
		goto h
	}
	eq = ce
	aQ = cf
X:
	aR = aQ + aM
	U = aR + -32
	fo = *(*int32)(unsafe.Add(a, uint32(aR+-60)))
	cn = *(*int32)(unsafe.Add(a, uint32(aR+-56)))
	if uint32(x) < uint32(cn) {
		goto Y
	}
	co = cn
Z:
	cp = 0
	if co == cp {
		aS = cp
		goto i
	}
	cq = cg
	cr = fo
	er = co
aa:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if es != et {
		goto ab
	}
	eu = 1
	ev = er + -1
	if ev != 0 {
		cq = cq + eu
		cr = cr + eu
		er = ev
		goto aa
	}
	aS = cp
i:
	if aS != 0 {
		goto ac
	}
	ew = x - cn
ad:
	if 0 <= ew {
		V = aR
		cs = U
		goto h
	}
	aT = aQ + aM + -64
	gH = *(*int64)(unsafe.Add(a, uint32(aT)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(U))) = gK
	ex = aQ + -32
	ey = eq + 32
	if aM != ey {
		eq = ey
		aQ = ex
		goto X
	}
	V = ex + aM
	cs = k
h:
	*(*int32)(unsafe.Add(a, uint32(cs))) = fn
	*(*int32)(unsafe.Add(a, uint32(V+-24))) = x
	*(*int32)(unsafe.Add(a, uint32(V+-28))) = cg
	ct = V + -20
	gL = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	*(*int64)(unsafe.Add(a, uint32(ct)+8)) = gM
	fp = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = fp
W:
	ez = aN + 1
	if ez != d4 {
		ce = ce + -32
		cf = cf + 32
		aN = ez
		goto P
	}
O:
	eA = -32
	eB = o<<5 + eA
	K = j
	eC = P
	W = l2
	L = j + eB
	X = k + eA
	Y = k
	Z = l2 + eB
ae:
	eD = 4
	fq = *(*int32)(unsafe.Add(a, uint32(Y+eD)))
	fr = *(*int32)(unsafe.Add(a, uint32(W+eD)))
	eE = 8
	cu = *(*int32)(unsafe.Add(a, uint32(Y+eE)))
	cv = *(*int32)(unsafe.Add(a, uint32(W+eE)))
	if uint32(cu) < uint32(cv) {
		goto af
	}
	cw = cv
ag:
	cx = 0
	if cw == cx {
		aU = cx
		goto j
	}
	cy = fq
	cz = fr
	eF = cw
ah:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if eG != eH {
		goto ai
	}
	eI = 1
	eJ = eF + -1
	if eJ != 0 {
		cy = cy + eI
		cz = cz + eI
		eF = eJ
		goto ah
	}
	aU = cx
j:
	if aU != 0 {
		goto aj
	}
	aV = cu - cv
ak:
	fs = base.B2i32(-1 < aV)
	if -1 < aV {
		goto al
	}
	aa = Y
am:
	gN = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(K))) = gQ
	eK = 4
	ft = *(*int32)(unsafe.Add(a, uint32(Z+eK)))
	fu = *(*int32)(unsafe.Add(a, uint32(X+eK)))
	eL = 8
	cA = *(*int32)(unsafe.Add(a, uint32(Z+eL)))
	cB = *(*int32)(unsafe.Add(a, uint32(X+eL)))
	if uint32(cA) < uint32(cB) {
		goto an
	}
	cC = cB
ao:
	cD = 0
	if cC == cD {
		aW = cD
		goto k
	}
	cE = ft
	cF = fu
	eM = cC
ap:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if eN != eO {
		goto aq
	}
	eP = 1
	eQ = eM + -1
	if eQ != 0 {
		cE = cE + eP
		cF = cF + eP
		eM = eQ
		goto ap
	}
	aW = cD
k:
	if aW != 0 {
		goto ar
	}
	cG = cA - cB
as:
	if -1 < cG {
		goto at
	}
	ab = X
au:
	gR = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(L))) = gU
	cH = 5
	y = W + fs<<(uint(cH)%32)
	eR = 32
	aX = Y + int32(uint32(aV)>>26)&eR
	eS = cG >> 31
	eT = X + eS<<(uint(cH)%32)
	eU = -1
	eV = Z + (eS^eU)<<(uint(cH)%32)
	ac = K + eR
	eW = eC + eU
	if eW != 0 {
		K = ac
		eC = eW
		W = y
		L = L + -32
		X = eT
		Y = aX
		Z = eV
		goto ae
	}
	aY = eT + 32
	if o&1 == 0 {
		eY = y
		eZ = aX
		goto av
	}
	fv = base.B2i32(uint32(y) < uint32(aY))
	if uint32(y) < uint32(aY) {
		goto aw
	}
	ad = aX
ax:
	gV = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = gY
	eX = 5
	eY = y + fv<<(uint(eX)%32)
	eZ = aX + base.B2i32(uint32(aY) <= uint32(y))<<(uint(eX)%32)
av:
	if eY != aY {
		goto ay
	}
	if eZ == eV+32 {
		goto a
	}
ay:
	Fn92(m, 1071636, 153, 1071712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = q + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cI = l2 + -32
	d = l0
	a0 = l1
	a1 = l4
	ae = l5
az:
	if a1 == 0 {
		d1 = a0
		goto l
	}
	b = a0
	cJ = a1
aA:
	af = int32(uint32(b) >> 3)
	r = d + af*224
	s = d + af<<7
	if uint32(b) < 64 {
		goto aB
	}
	if uint32(af) < 8 {
		ag = d
		ah = s
		ai = r
		goto aC
	}
	N = int32(uint32(af) >> 3)
	a2 = N << 7
	a3 = N * 224
	e5 = Fn423(m, d, d+a2, d+a3, N)
	a = m.M
	e6 = Fn423(m, s, s+a2, s+a3, N)
	a = m.M
	e7 = Fn423(m, r, r+a2, r+a3, N)
	a = m.M
	ag = e5
	ah = e6
	ai = e7
aC:
	cK = 4
	cL = *(*int32)(unsafe.Add(a, uint32(ag+cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(ah+cK)))
	cN = 8
	z = *(*int32)(unsafe.Add(a, uint32(ag+cN)))
	A = *(*int32)(unsafe.Add(a, uint32(ah+cN)))
	if uint32(z) < uint32(A) {
		goto aD
	}
	cO = A
aE:
	cP = Fn1848(m, cL, cM, cO)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if uint32(z) < uint32(B) {
		goto aF
	}
	cR = B
aG:
	cS = Fn1848(m, cL, cQ, cR)
	a = m.M
	if cS != 0 {
		goto aH
	}
	cT = z - B
aI:
	if cP != 0 {
		goto aJ
	}
	a4 = z - A
aK:
	if cT^a4 < 0 {
		cY = ag
		goto aL
	}
	if uint32(A) < uint32(B) {
		goto aM
	}
	cU = B
aN:
	cV = Fn1848(m, cM, cQ, cU)
	a = m.M
	if cV != 0 {
		goto aO
	}
	cW = A - B
aP:
	if cW^a4 < 0 {
		goto aQ
	}
	cX = ah
aR:
	cY = cX
aL:
	g = cY
m:
	am = cJ + -1
	fw = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fz
	dm = int32(uint32(g-d) >> 5)
	if ae == 0 {
		goto aS
	}
	dn = 4
	e8 = *(*int32)(unsafe.Add(a, uint32(ae+dn)))
	e9 = *(*int32)(unsafe.Add(a, uint32(g+dn)))
	do = 8
	bi = *(*int32)(unsafe.Add(a, uint32(ae+do)))
	bj = *(*int32)(unsafe.Add(a, uint32(g+do)))
	if uint32(bi) < uint32(bj) {
		goto aT
	}
	bk = bj
aU:
	bl = 0
	if bk == bl {
		an = bl
		goto n
	}
	bm = e8
	bn = e9
	dp = bk
aV:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if dq != dr {
		goto aW
	}
	ds = 1
	dt = dp + -1
	if dt != 0 {
		bm = bm + ds
		bn = bn + ds
		dp = dt
		goto aV
	}
	an = bl
n:
	if an != 0 {
		goto aX
	}
	du = bi - bj
aY:
	if -1 < du {
		goto o
	}
aS:
	if uint32(l3) < uint32(b) {
		goto b
	}
	dv = b << 5
	bo = l2 + dv
	bp = 0
	ao = d
	bq = dm
	br = bo
aZ:
	dw = d + bq<<5
	if uint32(dw) <= uint32(ao) {
		h = bp
		F = ao
		dI = br
		goto a0
	}
	bs = bp
	t = ao
	dx = br
a1:
	bt = dx + -32
	dy = 4
	fa = *(*int32)(unsafe.Add(a, uint32(t+dy)))
	fb = *(*int32)(unsafe.Add(a, uint32(g+dy)))
	dz = 8
	dA = t + dz
	bu = *(*int32)(unsafe.Add(a, uint32(dA)))
	bv = *(*int32)(unsafe.Add(a, uint32(g+dz)))
	if uint32(bu) < uint32(bv) {
		goto a2
	}
	bw = bv
a3:
	bx = 0
	if bw == bx {
		ap = bx
		goto p
	}
	by = fa
	bz = fb
	dB = bw
a4:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dC != dD {
		goto a5
	}
	dE = 1
	dF = dB + -1
	if dF != 0 {
		by = by + dE
		bz = bz + dE
		dB = dF
		goto a4
	}
	ap = bx
p:
	if ap != 0 {
		goto a6
	}
	bA = bu - bv
a7:
	if bA < 0 {
		goto a8
	}
	dG = bt
a9:
	aq = dG + bs<<5
	fA = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(dA)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = fD
	dH = int32(uint32(bA)>>31) + bs
	bB = t + 32
	if uint32(bB) < uint32(dw) {
		bs = dH
		t = bB
		dx = bt
		goto a1
	}
	h = dH
	F = bB
	dI = bt
a0:
	if bq == b {
		goto ba
	}
	dJ = dI + -32
	ar = dJ + h<<5
	fE = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = fH
	bp = h
	ao = F + 32
	bq = b
	br = dJ
	goto aZ
l:
	Fn417(m, d, d1, l2, l3, 1, l6)
	a = m.M
	goto a
bb:
	fg = m.G0
	p = fg - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1092140
	fh = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(fh)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1084368
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn1631(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	aE = 1084384
	ff = m.G0
	c = ff - 32
	m.G0 = c
	if uint32(b) < uint32(i) {
		goto bd
	}
	if uint32(b) < uint32(b) {
		goto be
	}
	aZ = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(i) <= uint32(b) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if uint32(l3) < uint32(b) {
		goto b
	}
	dM = b << 5
	bG = l2 + dM
	aw = d
	bH = 0
	bI = bG
	bJ = dm
bh:
	dN = d + bJ<<5
	if uint32(dN) <= uint32(aw) {
		H = aw
		i = bH
		dZ = bI
		goto bi
	}
	u = aw
	bK = bH
	dO = bI
bj:
	bL = dO + -32
	dP = 4
	fc = *(*int32)(unsafe.Add(a, uint32(g+dP)))
	fd = *(*int32)(unsafe.Add(a, uint32(u+dP)))
	dQ = 8
	bM = *(*int32)(unsafe.Add(a, uint32(g+dQ)))
	dR = u + dQ
	bN = *(*int32)(unsafe.Add(a, uint32(dR)))
	if uint32(bM) < uint32(bN) {
		goto bk
	}
	bO = bN
bl:
	bP = 0
	if bO == bP {
		ax = bP
		goto q
	}
	bQ = fc
	bR = fd
	dS = bO
bm:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if dT != dU {
		goto bn
	}
	dV = 1
	dW = dS + -1
	if dW != 0 {
		bQ = bQ + dV
		bR = bR + dV
		dS = dW
		goto bm
	}
	ax = bP
q:
	if ax != 0 {
		goto bo
	}
	bS = bM - bN
bp:
	fe = base.B2i32(-1 < bS)
	if -1 < bS {
		goto bq
	}
	dX = bL
br:
	ay = dX + bK<<5
	fU = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = fX
	dY = bK + fe
	bT = u + 32
	if uint32(bT) < uint32(dN) {
		u = bT
		bK = dY
		dO = bL
		goto bj
	}
	H = bT
	i = dY
	dZ = bL
bi:
	if bJ == b {
		goto bs
	}
	az = l2 + i<<5
	fY = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(az))) = f1
	aw = H + 32
	bH = i + 1
	bI = dZ + -32
	bJ = b
	goto bh
aB:
	cZ = 4
	c0 = *(*int32)(unsafe.Add(a, uint32(d+cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(s+cZ)))
	c2 = 8
	C = *(*int32)(unsafe.Add(a, uint32(d+c2)))
	D = *(*int32)(unsafe.Add(a, uint32(s+c2)))
	if uint32(C) < uint32(D) {
		goto bt
	}
	a5 = D
bu:
	a6 = 0
	if a5 == a6 {
		aj = a6
		goto r
	}
	a7 = c0
	a8 = c1
	c3 = a5
bv:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if c4 != c5 {
		goto bw
	}
	c6 = 1
	c7 = c3 + -1
	if c7 != 0 {
		a7 = a7 + c6
		a8 = a8 + c6
		c3 = c7
		goto bv
	}
	aj = a6
r:
	c8 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	E = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if uint32(C) < uint32(E) {
		goto bx
	}
	a9 = E
by:
	ba = 0
	if a9 == ba {
		ak = ba
		goto s
	}
	bb = c0
	bc = c8
	c9 = a9
bz:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if da != db {
		goto bA
	}
	dc = 1
	dd = c9 + -1
	if dd != 0 {
		bb = bb + dc
		bc = bc + dc
		c9 = dd
		goto bz
	}
	ak = ba
s:
	if ak != 0 {
		goto bB
	}
	de = C - E
bC:
	if aj != 0 {
		goto bD
	}
	bd = C - D
bE:
	if de^bd < 0 {
		g = d
		goto m
	}
	if uint32(D) < uint32(E) {
		goto bF
	}
	be = E
bG:
	bf = 0
	if be == bf {
		al = bf
		goto t
	}
	bg = c1
	bh = c8
	df = be
bH:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if dg != dh {
		goto bI
	}
	di = 1
	dj = df + -1
	if dj != 0 {
		bg = bg + di
		bh = bh + di
		df = dj
		goto bH
	}
	al = bf
t:
	if al != 0 {
		goto bJ
	}
	dk = D - E
bK:
	if dk^bd < 0 {
		goto bL
	}
	dl = s
bM:
	g = dl
	goto m
aD:
	cO = z
	goto aE
aF:
	cR = z
	goto aG
aH:
	cT = cS
	goto aI
aJ:
	a4 = cP
	goto aK
aM:
	cU = A
	goto aN
aO:
	cW = cV
	goto aP
aQ:
	cX = ai
	goto aR
bt:
	a5 = C
	goto bu
bw:
	aj = c4 - c5
	goto r
bx:
	a9 = C
	goto by
bA:
	ak = da - db
	goto s
bB:
	de = ak
	goto bC
bD:
	bd = aj
	goto bE
bF:
	be = D
	goto bG
bI:
	al = dg - dh
	goto t
bJ:
	dk = al
	goto bK
bL:
	dl = r
	goto bM
o:
	goto bg
aT:
	bk = bi
	goto aU
aW:
	an = dq - dr
	goto n
aX:
	du = an
	goto aY
ba:
	as = h << 5
	if as == 0 {
		goto bN
	}
	base.MemoryCopy(m, d, l2, as)
bN:
	bC = b - h
	if b == h {
		goto u
	}
	dK = d + as
	if b == h+1 {
		bF = 0
		goto bO
	}
	l = dK
	G = cI + dv
	bD = 0
bP:
	fI = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l))) = fL
	at = bo + (bD^134217726)<<5
	fM = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(l+32))) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(l+40))) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(l+48))) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(at+24)))
	*(*int64)(unsafe.Add(a, uint32(l+56))) = fP
	bE = bD + 2
	if bC&-2 != bE {
		l = l + 64
		G = G + -64
		bD = bE
		goto bP
	}
	if bC&1 == 0 {
		goto u
	}
	bF = bE
bO:
	dL = 5
	au = dK + bF<<(uint(dL)%32)
	av = bo + (bF^-1)<<(uint(dL)%32)
	fQ = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(au))) = fT
u:
	if h == 0 {
		goto o
	}
	if uint32(b) < uint32(h) {
		goto bb
	}
	Fn432(m, d+as, bC, l2, l3, am, q, l6)
	a = m.M
	if uint32(h) < 33 {
		j = d
		o = h
		goto c
	}
	if am == 0 {
		d1 = h
		goto l
	}
	b = h
	cJ = am
	goto aA
a2:
	bw = bu
	goto a3
a5:
	ap = dC - dD
	goto p
a6:
	bA = ap
	goto a7
a8:
	dG = l2
	goto a9
bs:
	bU = i << 5
	if bU == 0 {
		goto bQ
	}
	base.MemoryCopy(m, d, l2, bU)
bQ:
	if b == i {
		goto a
	}
	O = b - i
	aA = d + bU
	if b == i+1 {
		bX = 0
		goto bR
	}
	n = aA
	I = cI + dM
	bV = 0
bS:
	f2 = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(n))) = f5
	aB = bG + (bV^134217726)<<5
	f6 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(n+32))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(n+40))) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(n+48))) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(aB+24)))
	*(*int64)(unsafe.Add(a, uint32(n+56))) = f9
	bW = bV + 2
	if O&-2 != bW {
		n = n + 64
		I = I + -64
		bV = bW
		goto bS
	}
	if O&1 == 0 {
		goto bT
	}
	bX = bW
bR:
	d0 = 5
	aC = aA + bX<<(uint(d0)%32)
	aD = bG + (bX^-1)<<(uint(d0)%32)
	ga = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = gd
bT:
	if uint32(b) < uint32(i) {
		goto bc
	}
	if uint32(O) < 33 {
		j = aA
		o = O
		goto c
	}
	d = aA
	a0 = O
	a1 = am
	ae = 0
	goto az
bk:
	bO = bM
	goto bl
bn:
	ax = dT - dU
	goto q
bo:
	bS = ax
	goto bp
bq:
	dX = l2
	goto br
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	e1 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e1 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e1 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	e0 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e0 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e0 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ge = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(k))) = gl
	v = d2
	goto x
A:
	b1 = w
	goto B
D:
	aG = d7 - d8
	goto d
E:
	eb = aG
	goto F
I:
	b7 = w
	goto J
L:
	aK = ed - ee
	goto f
M:
	eh = aK
	goto N
Q:
	ci = x
	goto R
T:
	aO = el - em
	goto g
U:
	ep = aO
	goto V
Y:
	co = x
	goto Z
ab:
	aS = es - et
	goto i
ac:
	ew = aS
	goto ad
af:
	cw = cu
	goto ag
ai:
	aU = eG - eH
	goto j
aj:
	aV = aU
	goto ak
al:
	aa = W
	goto am
an:
	cC = cA
	goto ao
aq:
	aW = eN - eO
	goto k
ar:
	cG = aW
	goto as
at:
	ab = Z
	goto au
aw:
	ad = y
	goto ax
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, g, c, aE, aF, u, o, aG, h, v, ab, ac, aH, ad, ae, w int32
	var x, aI, aJ, aK, aL, aM, y, aN, aO, aP, af, aQ, d, aR, z, p int32
	var aS, i, A, ag, ah, aT, ai, aj, B, C, aU, aV, aW, aX, aY, D int32
	var aZ, a0, E, ak, b, a1, F, q, a2, j, G, al, am, a3, an, ao int32
	var H, I, a4, a5, a6, a7, a8, r, J, a9, ba, bb, ap, K, e, bc int32
	var L, s, bd, k, N, aq, ar, be, as, at, O, P, bf, bg, bh, bi int32
	var bj, Q, bk, bl, bm, au, f, bn, R, t, bo, l, S, av, aw, bp int32
	var ax, ay, T, U, bq, br, bs, bt, bu, V, bv, bw, bx, W, by, n int32
	var X, az, aA, bz, aB, aC, Y, Z, bA, bB, bC, bD, bE, aa, bF, bG int32
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aD == 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aE == 1 {
		af = c
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF != u {
		y = u
		goto b
	}
	o = 1
	aG = m.G0
	h = aG - 16
	m.G0 = h
	v = o + u
	if uint32(o) <= uint32(v) {
		goto j
	}
	ab = 0
	Fn27(m, ab, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aQ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aQ)
	Fn316(m, af, l1, 4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != z {
		D = z
		goto c
	}
	p = 1
	aS = m.G0
	i = aS - 16
	m.G0 = i
	A = p + z
	if uint32(p) <= uint32(A) {
		goto k
	}
	ag = 0
	Fn27(m, ag, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = 44
	*(*uint8)(unsafe.Add(a, uint32(aN+y))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	af = aP
	goto a
l:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aM
	goto b
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = 8
	ae = ac << 1
	if uint32(v) < uint32(ae) {
		goto m
	}
	w = v
n:
	if uint32(w) < uint32(ad) {
		goto o
	}
	x = w
p:
	Fn433(m, h+4, ac, aH, x, o, o)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aI != 1 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	w = ae
	goto n
o:
	x = ad
	goto p
q:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	m.G0 = h + 16
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = 58
	*(*uint8)(unsafe.Add(a, uint32(aZ+D))) = uint8(a0)
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a1 != F {
		r = F
		goto d
	}
	q = 1
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	G = q + F
	if uint32(q) <= uint32(G) {
		goto r
	}
	al = 0
	Fn27(m, al, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aY
	goto c
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = 8
	aj = ah << 1
	if uint32(A) < uint32(aj) {
		goto t
	}
	B = A
u:
	if uint32(B) < uint32(ai) {
		goto v
	}
	C = B
w:
	Fn433(m, i+4, ah, aT, C, p, p)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aU != 1 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	B = aj
	goto u
v:
	C = ai
	goto w
x:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aX
	m.G0 = i + 16
	goto s
d:
	J = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = 91
	*(*uint8)(unsafe.Add(a, uint32(a9+r))) = uint8(ba)
	if E == 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	Fn317(m, bb, g)
	a = m.M
	if E == 1 {
		goto e
	}
	ap = E<<2 + -4
	K = ak + 4
z:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bc != L {
		Q = L
		goto f
	}
	s = 1
	bd = m.G0
	k = bd - 16
	m.G0 = k
	N = s + L
	if uint32(s) <= uint32(N) {
		goto A
	}
	aq = 0
	Fn27(m, aq, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = a8
	goto d
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = 8
	ao = am << 1
	if uint32(G) < uint32(ao) {
		goto C
	}
	H = G
D:
	if uint32(H) < uint32(an) {
		goto E
	}
	I = H
F:
	Fn433(m, j+4, am, a3, I, q, q)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a4 != 1 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	H = ao
	goto D
E:
	I = an
	goto F
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	m.G0 = j + 16
	goto B
y:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if bx != J {
		aa = J
		goto g
	}
	W = 1
	by = m.G0
	n = by - 16
	m.G0 = n
	X = r + 2
	if uint32(W) <= uint32(X) {
		goto H
	}
	az = 0
	Fn27(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bn != R {
		V = R
		goto h
	}
	t = 1
	bo = m.G0
	l = bo - 16
	m.G0 = l
	S = t + R
	if uint32(t) <= uint32(S) {
		goto I
	}
	av = 0
	Fn27(m, av, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q + 1
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = 44
	*(*uint8)(unsafe.Add(a, uint32(bk+Q))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn317(m, bm, g)
	a = m.M
	au = ap + -4
	if au != 0 {
		ap = au
		K = K + 4
		goto z
	}
	goto J
K:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = bj
	goto f
A:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = 8
	at = ar << 1
	if uint32(N) < uint32(at) {
		goto L
	}
	O = N
M:
	if uint32(O) < uint32(as) {
		goto N
	}
	P = O
O:
	Fn433(m, k+4, ar, be, P, s, s)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bf != 1 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, bg, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	O = at
	goto M
N:
	P = as
	goto O
P:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bi
	m.G0 = k + 16
	goto K
h:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V + 1
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = 93
	*(*uint8)(unsafe.Add(a, uint32(bv+V))) = uint8(bw)
	return
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = bu
	goto h
I:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = 8
	ay = aw << 1
	if uint32(S) < uint32(ay) {
		goto R
	}
	T = S
S:
	if uint32(T) < uint32(ax) {
		goto T
	}
	U = T
U:
	Fn433(m, l+4, aw, bp, U, t, t)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bq != 1 {
		goto V
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, br, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	T = ay
	goto S
T:
	U = ax
	goto U
V:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bt
	m.G0 = l + 16
	goto Q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = 93
	*(*uint8)(unsafe.Add(a, uint32(bF+aa))) = uint8(bG)
	return
W:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = bE
	goto g
H:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = 8
	aC = aA << 1
	if uint32(X) < uint32(aC) {
		goto X
	}
	Y = X
Y:
	if uint32(Y) < uint32(aB) {
		goto Z
	}
	Z = Y
aa:
	Fn433(m, n+4, aA, bz, Z, W, W)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bA != 1 {
		goto ab
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, bB, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Y = aC
	goto Y
Z:
	Z = aB
	goto aa
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	m.G0 = n + 16
	goto W
}
func Fn448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dz, hJ, b, dA, dB, bj, hK, hL, R, h, hM, hN, dC, hO, dD, hP int32
	var dE, hQ, hR, S, i, hS, hT, dF, hU, dG, hV, dH, hW, hX, hY, b5 int32
	var dI, dJ, dK, dL, dM, dN, dO, hZ, h0, dP, b6, dQ, dR, dS, dT, dU int32
	var h1, b7, dV, h2, dW, h3, b8, dX, h4, b9, h5, T, h6, j, h7, h8 int32
	var dY, h9, dZ, ia, d0, ib, ic, id, ie, ig, ih, d1, ii, U, k, ij int32
	var ik, d2, il, d3, im, d4, in, io, ip, iq, d5, bk, ca, ir, is, e int32
	var it, bl, iu, iv, iw, ix, iy, iz, d6, iA, iB, iC, iD, iE, V, cb int32
	var d7, iF, d8, iG, W, l, iH, iI, d9, iJ, ea, iK, eb, iL, iM, ec int32
	var iN, c, ed, cc, ee, iO, iP, ef, cd, eg, iQ, iR, iS, eh, ei, iT int32
	var iU, iV, iW, iX, O, X, ej, ek, aw, el, em, en, ce, K, cf, P int32
	var eo, bm, ep, cg, ch, eq, ci, er, ax, cj, iY, iZ, Y, i0, n, i1 int32
	var i2, es, i3, et, i4, eu, i5, i6, ay, i7, ev, ew, i8, i9, ja, Z int32
	var jb, o, jc, jd, ex, je, ey, jf, ez, jg, jh, az, bn, ck, bo, ji int32
	var eA, eB, jj, eC, eD, jk, aa, p, jl, jm, eE, jn, eF, jo, eG, jp int32
	var jq, aA, jr, eH, eI, js, eJ, jt, ab, q, ju, jv, eK, jw, eL, jx int32
	var eM, jy, jz, aB, bp, jA, jB, eN, cl, eO, eP, jC, cm, eQ, jD, jE int32
	var ac, jF, r, jG, jH, eR, jI, eS, jJ, eT, jK, jL, aC, jM, eU, jN int32
	var jO, ad, jP, s, jQ, jR, eV, jS, eW, jT, eX, jU, jV, aD, aE, cn int32
	var co, jW, ae, jX, t, jY, jZ, eY, j0, eZ, j1, e0, j2, j3, aF, j4 int32
	var af, j5, u, j6, j7, e1, j8, e2, j9, e3, ka, kb, kc, e4, kd, ke int32
	var ag, kf, v, kg, kh, e5, ki, e6, kj, e7, kk, kl, km, e8, kn, ko int32
	var ah, kp, w, kq, kr, e9, ks, fa, kt, fb, ku, kv, bq, kw, kx, ai int32
	var ky, x, kz, kA, fc, kB, fd, kC, fe, kD, kE, aG, kF, kG, aj, kH int32
	var y, kI, kJ, ff, kK, fg, kL, fh, kM, kN, kO, fi, kP, kQ, ak, kR int32
	var z, kS, kT, fj, kU, fk, kV, fl, kW, kX, kY, fm, kZ, k0, al, k1 int32
	var A, k2, k3, fn, k4, fo, k5, fp, k6, k7, fq, k8, k9, am, la, B int32
	var lb, lc, fr, ld, fs, le, ft, lf, lg, aH, aI, cp, br, lh, an, C int32
	var li, lj, fu, lk, fv, ll, fw, lm, ln, lo, ao, D, lp, lq, fx, lr int32
	var fy, ls, fz, lt, lu, bs, cq, fA, lv, fB, aJ, bt, Q, fC, cr, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, cs, fN, fO, lw, lx, ly, lz int32
	var lA, lB, lC, fP, fQ, ct, bu, cu, cv, lD, cw, fR, bv, fS, fT, lE int32
	var aK, aL, ap, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, lF, lG, lH, lI, lJ, lK, lL, ga, gb, cx, cy, gc, lM int32
	var lN, gd, lO, aq, E, lP, lQ, ge, lR, gf, lS, gg, lT, lU, lV, gh int32
	var gi, lW, ar, F, lX, lY, gj, lZ, gk, l2, gl, l3, l4, gm, gn, gp int32
	var bw, gq, l5, as, G, l6, l7, gr, l8, gs, l9, gt, ma, mb, mc, L int32
	var gu, md, me, gv, mf, at, H, mg, mh, gw, mi, gx, mj, gy, mk, ml int32
	var mm, bx, mn, f, mo, by, mp, mq, mr, ms, mt, mu, gz, mv, mw, mx int32
	var my, mz, aM, gA, mA, gB, mB, au, I, mC, mD, gC, mE, gD, mF, gE int32
	var mG, mH, aN, aO, aP, mI, av, mJ, J, mK, mL, gF, mM, gG, mN, gH int32
	var mO, mP, aQ, cz, mQ, N, mR, mS, mT, mU, mV, mW, bz, mX, g, mY int32
	var mZ, gI, gJ, cA, m0, m1, cB, d int32
	var gK, m2, aR, cC, bA, gL, cD, m3, gM, m4, aS, cE, bB, gN, cF, m5 int64
	var m6, cG, gO, cH, bC, gP, cI, bD, bE, gQ, m7, aT, cJ, bF, gR, cK int64
	var m8, m9, gS, na, aU, cL, bG, gT, cM, nb, nc, nd, ne, gU, nf, aV int64
	var cN, bH, gV, cO, ng, nh, ni, nj, nk, nl, gW, nm, aW, cP, bI, gX int64
	var cQ, nn, no, np, gY, nq, aX, cR, bJ, gZ, cS, nr, ns, nt, g0, nu int64
	var aY, cT, bK, g1, cU, nv, g2, g3, nw, aZ, cV, bL, g4, cW, nx, g5 int64
	var g6, ny, a0, cX, bM, g7, cY, nz, nA, nB, g8, nC, a1, cZ, bN, g9 int64
	var c0, nD, nE, nF, ha, nG, a2, c1, bO, hb, c2, nH, nI, nJ, hc, nK int64
	var a3, c3, bP, hd, c4, nL, he, nM, a4, c5, bQ, hf, c6, nN, hg, nO int64
	var a5, c7, bR, hh, c8, nP, hi, nQ, a6, c9, bS, hj, da, nR, nS, nT int64
	var hk, nU, a7, db, bT, hl, dc, nV, hm, nW, a8, dd, bU, hn, de, nX int64
	var ho, nY, a9, df, bV, hp, dg, nZ, hq, n0, ba, dh, bW, hr, di, n1 int64
	var n2, n3, n4, n5, hs, n6, bb, dj, bX, ht, dk, n7, n8, hu, n9, bc int64
	var dl, bY, hv, dm, oa, ob, hw, oc, bd, dn, bZ, hx, do, od, oe, hy int64
	var of, be, dp, b0, hz, dq, og, oh, hA, oi, bf, dr, b1, hB, ds, oj int64
	var ok, hC, hD, ol, bg, dt, b2, hE, du, om, on, oo, op, hF, oq, bh int64
	var dv, b3, hG, dw, or, os, ot, ou, ov, ow, ox, hH, oy, bi, dx, b4 int64
	var hI, dy, oz, oA, oB, oC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hM, hS, h7, ij, iH, i1, jc, jl, ju, jG, jQ, jY, j6, kg, kq, kz
	_, _, _, _, _, _, _, _, _, _, _, _ = kI, kS, k2, lb, li, lp, lP, lX, l6, mg, mC, mK
	dz = 0
	hJ = m.G0
	b = hJ - 80
	m.G0 = b
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dA < dz {
		goto A
	}
	dB = 3
B:
	switch dB {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if hK != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	hL = m.G0
	R = hL - 16
	m.G0 = R
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	gK = *(*int64)(unsafe.Add(a, _consts[4]))
	if gK != 0 {
		cD = gK
		goto M
	}
	m2 = *(*int64)(unsafe.Add(a, _consts[5]))
	aR = m2
N:
	if aR == -1 {
		goto O
	}
	hM = 0
	cC = aR + 1
	bA = *(*int64)(unsafe.Add(a, _consts[5]))
	hN = base.B2i32(bA == aR)
	if bA == aR {
		goto P
	}
	gL = bA
Q:
	*(*int64)(unsafe.Add(a, _consts[5])) = gL
	if hN == 0 {
		aR = bA
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cC
	cD = cC
M:
	m3 = *(*int64)(unsafe.Add(a, uint32(h)))
	if cD == m3 {
		goto R
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	hO = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(hO)
	*(*uint8)(unsafe.Add(a, uint32(R)+15)) = uint8(dC)
	if dC != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = cD
T:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = h
	Fn1703(m, b+40, R+8, 1088066, 5)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dE = hP + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dE
	if dE != 0 {
		goto U
	}
	hQ = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(hQ)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
U:
	m.G0 = R + 16
V:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if hX == 255 {
		d = 0
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = m6
c:
	ot = *(*int64)(unsafe.Add(a, uint32(b)))
	aN = Fn1864(m, 20)
	a = m.M
	if aN != 0 {
		goto W
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return d
h:
	if X == 0 {
		d = cB
		goto a
	}
	Fn1868(m, ax)
	a = m.M
	d = cB
	goto a
i:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if m0 == 0 {
		d = cA
		goto a
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1868(m, m1)
	a = m.M
	d = cA
	goto a
j:
	Fn1868(m, gI)
	a = m.M
	d = gJ
	goto a
b:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if mY == 0 {
		d = g
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gI = mZ
	gJ = g
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 512
	cz = b + 64
	mQ = m.G0
	N = mQ - 16
	m.G0 = N
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if mR == 1 {
		goto X
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+1)))
	if mS != 0 {
		goto Y
	}
	bz = 0
l:
	m.G0 = N + 16
	mX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if mX != 0 {
		gI = aE
		gJ = bz
		goto j
	}
	d = bz
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	mI = m.G0
	av = mI - 16
	m.G0 = av
	mJ = *(*int32)(unsafe.Add(a, uint32(b+64)))
	J = *(*int32)(unsafe.Add(a, uint32(mJ)))
	hH = *(*int64)(unsafe.Add(a, _consts[4]))
	if hH != 0 {
		dy = hH
		goto aa
	}
	oy = *(*int64)(unsafe.Add(a, _consts[5]))
	bi = oy
ab:
	if bi == -1 {
		goto ac
	}
	mK = 0
	dx = bi + 1
	b4 = *(*int64)(unsafe.Add(a, _consts[5]))
	mL = base.B2i32(b4 == bi)
	if b4 == bi {
		goto ad
	}
	hI = b4
ae:
	*(*int64)(unsafe.Add(a, _consts[5])) = hI
	if mL == 0 {
		bi = b4
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dx
	dy = dx
aa:
	oz = *(*int64)(unsafe.Add(a, uint32(J)))
	if dy == oz {
		goto af
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	mM = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+12)) = uint8(mM)
	*(*uint8)(unsafe.Add(a, uint32(av)+15)) = uint8(gF)
	if gF != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(J))) = dy
ah:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = J
	Fn1703(m, b+56, av+8, 1088097, 1)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gH = mN + -1
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gH
	if gH != 0 {
		goto ai
	}
	mO = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+12)) = uint8(mO)
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
ai:
	m.G0 = av + 16
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if mP == 255 {
		goto k
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b+64)))
	aQ = Fn1864(m, 20)
	a = m.M
	if aQ != 0 {
		goto aj
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ow = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b+64)))
	aP = Fn1864(m, 20)
	a = m.M
	if aP != 0 {
		goto ak
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ou = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b+64)))
	aO = Fn1864(m, 20)
	a = m.M
	if aO != 0 {
		goto al
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn92(m, 1083036, 81, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	md = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	me = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gv
	mf = m.G0
	at = mf - 16
	m.G0 = at
	H = *(*int32)(unsafe.Add(a, uint32(gv)))
	hD = *(*int64)(unsafe.Add(a, _consts[4]))
	if hD != 0 {
		du = hD
		goto an
	}
	ol = *(*int64)(unsafe.Add(a, _consts[5]))
	bg = ol
ao:
	if bg == -1 {
		goto ap
	}
	mg = 0
	dt = bg + 1
	b2 = *(*int64)(unsafe.Add(a, _consts[5]))
	mh = base.B2i32(b2 == bg)
	if b2 == bg {
		goto aq
	}
	hE = b2
ar:
	*(*int64)(unsafe.Add(a, _consts[5])) = hE
	if mh == 0 {
		bg = b2
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dt
	du = dt
an:
	om = *(*int64)(unsafe.Add(a, uint32(H)))
	if du == om {
		goto as
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+12)))
	mi = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(mi)
	*(*uint8)(unsafe.Add(a, uint32(at)+15)) = uint8(gw)
	if gw != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(H))) = du
au:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = H
	Fn1703(m, b+40, at+8, 1088080, 1)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gy = mj + -1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = gy
	if gy != 0 {
		goto av
	}
	mk = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(mk)
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
av:
	m.G0 = at + 16
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ml == 255 {
		goto aw
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = on
	goto c
ax:
	mc = m.G0
	L = mc - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(L))) = 1098632
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + 79
	hC = 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(hC)%64) | base.I64_extend_i32_u(L+8)
	gu = 16
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = base.I64_extend_i32_u(gu)<<(uint(hC)%64) | base.I64_extend_i32_u(L)
	Fn92(m, 1050157, L+gu, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn34(m, 4, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn92(m, 1083036, 81, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn92(m, 1083036, 81, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	lh = m.G0
	an = lh - 16
	m.G0 = an
	C = *(*int32)(unsafe.Add(a, uint32(br)))
	hs = *(*int64)(unsafe.Add(a, _consts[4]))
	if hs != 0 {
		dk = hs
		goto aB
	}
	n6 = *(*int64)(unsafe.Add(a, _consts[5]))
	bb = n6
aC:
	if bb == -1 {
		goto aD
	}
	li = 0
	dj = bb + 1
	bX = *(*int64)(unsafe.Add(a, _consts[5]))
	lj = base.B2i32(bX == bb)
	if bX == bb {
		goto aE
	}
	ht = bX
aF:
	*(*int64)(unsafe.Add(a, _consts[5])) = ht
	if lj == 0 {
		bb = bX
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dj
	dk = dj
aB:
	n7 = *(*int64)(unsafe.Add(a, uint32(C)))
	if dk == n7 {
		goto aG
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(lk)
	*(*uint8)(unsafe.Add(a, uint32(an)+15)) = uint8(fu)
	if fu != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(C))) = dk
aI:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = C
	Fn1703(m, b+40, an+8, 1088080, 1)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fw = ll + -1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fw
	if fw != 0 {
		goto aJ
	}
	lm = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(lm)
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
aJ:
	m.G0 = an + 16
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ln == 255 {
		goto aK
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = n8
	goto c
I:
	eN = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cl == eN {
		cm = dz
		eQ = eN
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eP
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = 1
	eQ = jC
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	Fn447(m, b+40, b)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jD
	jE = m.G0
	ac = jE - 16
	m.G0 = ac
	jF = *(*int32)(unsafe.Add(a, uint32(b+64)))
	r = *(*int32)(unsafe.Add(a, uint32(jF)))
	g6 = *(*int64)(unsafe.Add(a, _consts[4]))
	if g6 != 0 {
		cY = g6
		goto aM
	}
	ny = *(*int64)(unsafe.Add(a, _consts[5]))
	a0 = ny
aN:
	if a0 == -1 {
		goto aO
	}
	jG = 0
	cX = a0 + 1
	bM = *(*int64)(unsafe.Add(a, _consts[5]))
	jH = base.B2i32(bM == a0)
	if bM == a0 {
		goto aP
	}
	g7 = bM
aQ:
	*(*int64)(unsafe.Add(a, _consts[5])) = g7
	if jH == 0 {
		a0 = bM
		goto aN
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cX
	cY = cX
aM:
	nz = *(*int64)(unsafe.Add(a, uint32(r)))
	if cY == nz {
		goto aR
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	jI = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(ac)+15)) = uint8(eR)
	if eR != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(r))) = cY
aT:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = r
	Fn1703(m, b+56, ac+8, 1088080, 1)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eT = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eT
	if eT != 0 {
		goto aU
	}
	jK = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(jK)
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
aU:
	m.G0 = ac + 16
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if jL == 255 {
		goto aV
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b+64)))
	aC = Fn1864(m, 20)
	a = m.M
	if aC != 0 {
		goto aW
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bo != 0 {
		goto aX
	}
	eA = ck
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eB
	jj = 0
	eC = base.B2i32(bo != jj)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(b))) = eC
	Fn446(m, b+40, b)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	jk = m.G0
	aa = jk - 16
	m.G0 = aa
	p = *(*int32)(unsafe.Add(a, uint32(eD)))
	g0 = *(*int64)(unsafe.Add(a, _consts[4]))
	if g0 != 0 {
		cU = g0
		goto aZ
	}
	nu = *(*int64)(unsafe.Add(a, _consts[5]))
	aY = nu
a0:
	if aY == -1 {
		goto a1
	}
	jl = 0
	cT = aY + 1
	bK = *(*int64)(unsafe.Add(a, _consts[5]))
	jm = base.B2i32(bK == aY)
	if bK == aY {
		goto a2
	}
	g1 = bK
a3:
	*(*int64)(unsafe.Add(a, _consts[5])) = g1
	if jm == 0 {
		aY = bK
		goto a0
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cT
	cU = cT
aZ:
	nv = *(*int64)(unsafe.Add(a, uint32(p)))
	if cU == nv {
		goto a4
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	jn = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(jn)
	*(*uint8)(unsafe.Add(a, uint32(aa)+15)) = uint8(eE)
	if eE != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(p))) = cU
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = p
	Fn1703(m, b+64, aa+8, 1088080, 1)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eG = jo + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = eG
	if eG != 0 {
		goto a7
	}
	jp = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(jp)
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
a7:
	m.G0 = aa + 16
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if jq == 255 {
		goto a8
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = g2
	aA = Fn1864(m, 20)
	a = m.M
	if aA != 0 {
		goto a9
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if X != 0 {
		goto ba
	}
	ax = 4
	cj = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	iY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iY
	iZ = m.G0
	Y = iZ - 16
	m.G0 = Y
	i0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	n = *(*int32)(unsafe.Add(a, uint32(i0)))
	gW = *(*int64)(unsafe.Add(a, _consts[4]))
	if gW != 0 {
		cQ = gW
		goto bb
	}
	nm = *(*int64)(unsafe.Add(a, _consts[5]))
	aW = nm
bc:
	if aW == -1 {
		goto bd
	}
	i1 = 0
	cP = aW + 1
	bI = *(*int64)(unsafe.Add(a, _consts[5]))
	i2 = base.B2i32(bI == aW)
	if bI == aW {
		goto be
	}
	gX = bI
bf:
	*(*int64)(unsafe.Add(a, _consts[5])) = gX
	if i2 == 0 {
		aW = bI
		goto bc
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cP
	cQ = cP
bb:
	nn = *(*int64)(unsafe.Add(a, uint32(n)))
	if cQ == nn {
		goto bg
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	i3 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(i3)
	*(*uint8)(unsafe.Add(a, uint32(Y)+15)) = uint8(es)
	if es != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = cQ
bi:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = n
	Fn1703(m, b+64, Y+8, 1088080, 1)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eu = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = eu
	if eu != 0 {
		goto bj
	}
	i5 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(i5)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
bj:
	m.G0 = Y + 16
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if i6 == 255 {
		goto bk
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b+40)))
	ay = Fn1864(m, 20)
	a = m.M
	if ay != 0 {
		goto bl
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ec = l0 + 4
	iN = m.G0
	c = iN - 16
	m.G0 = c
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ee
	Fn1734(m, c, c+8, 1088079, 1)
	a = m.M
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iO == 255 {
		goto bm
	}
	ni = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ni
	iP = Fn1550(m, c+8)
	a = m.M
	O = iP
d:
	m.G0 = c + 16
	d = O
	goto a
E:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	ii = m.G0
	U = ii - 16
	m.G0 = U
	k = *(*int32)(unsafe.Add(a, uint32(d1)))
	gS = *(*int64)(unsafe.Add(a, _consts[4]))
	if gS != 0 {
		cM = gS
		goto bn
	}
	na = *(*int64)(unsafe.Add(a, _consts[5]))
	aU = na
bo:
	if aU == -1 {
		goto bp
	}
	ij = 0
	cL = aU + 1
	bG = *(*int64)(unsafe.Add(a, _consts[5]))
	ik = base.B2i32(bG == aU)
	if bG == aU {
		goto bq
	}
	gT = bG
br:
	*(*int64)(unsafe.Add(a, _consts[5])) = gT
	if ik == 0 {
		aU = bG
		goto bo
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cL
	cM = cL
bn:
	nb = *(*int64)(unsafe.Add(a, uint32(k)))
	if cM == nb {
		goto bs
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(il)
	*(*uint8)(unsafe.Add(a, uint32(U)+15)) = uint8(d2)
	if d2 != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = cM
bu:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = k
	Fn1703(m, b+40, U+8, 1088080, 1)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d4 = im + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d4
	if d4 != 0 {
		goto bv
	}
	in = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(in)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
bv:
	m.G0 = U + 16
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if io == 255 {
		goto bw
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = nc
	goto c
D:
	id = *(*int32)(unsafe.Add(a, uint32(l1)))
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ih = Fn449(m, id, ie, ig)
	a = m.M
	d = ih
	goto a
C:
	hY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	gO = cG >> 63
	cH = cG ^ gO - gO
	if uint64(cH) < 10000 {
		b6 = 20
		bD = cH
		goto bx
	}
	b5 = 20
	bC = cH
by:
	dI = b + b5
	dJ = -4
	gP = 10000
	cI = base.I64_div_u_s(bC, gP)
	dK = base.I32_wrap_i64(bC - cI*gP)
	dL = 65535
	dM = 100
	dN = base.I32_div_u_s(dK&dL, dM)
	dO = 1
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<(uint(dO)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(dI+dJ))) = uint16(hZ)
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32((dK-dN*dM)&dL<<(uint(dO)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(dI+-2))) = uint16(h0)
	dP = b5 + dJ
	if 99999999 < uint64(bC) {
		b5 = dP
		bC = cI
		goto by
	}
	b6 = dP
	bD = cI
bx:
	if uint64(bD) <= 99 {
		b7 = b6
		bE = bD
		goto bz
	}
	dQ = b6 + -2
	dR = base.I32_wrap_i64(bD)
	dS = 65535
	dT = 100
	dU = base.I32_div_u_s(dR&dS, dT)
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32((dR-dU*dT)&dS<<1)+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b+dQ))) = uint16(h1)
	b7 = dQ
	bE = base.I64_extend_i32_u(dU)
bz:
	if uint64(bE) < 10 {
		goto bA
	}
	dV = b7 + -2
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bE)<<1)+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b+dV))) = uint16(h2)
	b8 = dV
bB:
	if -1 < cG {
		b9 = b8
		goto bC
	}
	dX = b8 + -1
	h4 = 45
	*(*uint8)(unsafe.Add(a, uint32(b+dX))) = uint8(h4)
	b9 = dX
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hY
	h5 = m.G0
	T = h5 - 16
	m.G0 = T
	h6 = *(*int32)(unsafe.Add(a, uint32(b+64)))
	j = *(*int32)(unsafe.Add(a, uint32(h6)))
	gQ = *(*int64)(unsafe.Add(a, _consts[4]))
	if gQ != 0 {
		cK = gQ
		goto bD
	}
	m7 = *(*int64)(unsafe.Add(a, _consts[5]))
	aT = m7
bE:
	if aT == -1 {
		goto bF
	}
	h7 = 0
	cJ = aT + 1
	bF = *(*int64)(unsafe.Add(a, _consts[5]))
	h8 = base.B2i32(bF == aT)
	if bF == aT {
		goto bG
	}
	gR = bF
bH:
	*(*int64)(unsafe.Add(a, _consts[5])) = gR
	if h8 == 0 {
		aT = bF
		goto bE
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cJ
	cK = cJ
bD:
	m8 = *(*int64)(unsafe.Add(a, uint32(j)))
	if cK == m8 {
		goto bI
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(h9)
	*(*uint8)(unsafe.Add(a, uint32(T)+15)) = uint8(dY)
	if dY != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = cK
bK:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	Fn1703(m, b+40, T+8, b+b9, 20-b9)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d0 = ia + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d0
	if d0 != 0 {
		goto bL
	}
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(ib)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
bL:
	m.G0 = T + 16
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ic == 255 {
		d = 0
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = m9
	goto c
A:
	dB = dA ^ -2147483648
	goto B
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	hR = m.G0
	S = hR - 16
	m.G0 = S
	i = *(*int32)(unsafe.Add(a, uint32(bj)))
	gM = *(*int64)(unsafe.Add(a, _consts[4]))
	if gM != 0 {
		cF = gM
		goto bM
	}
	m4 = *(*int64)(unsafe.Add(a, _consts[5]))
	aS = m4
bN:
	if aS == -1 {
		goto bO
	}
	hS = 0
	cE = aS + 1
	bB = *(*int64)(unsafe.Add(a, _consts[5]))
	hT = base.B2i32(bB == aS)
	if bB == aS {
		goto bP
	}
	gN = bB
bQ:
	*(*int64)(unsafe.Add(a, _consts[5])) = gN
	if hT == 0 {
		aS = bB
		goto bN
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cE
	cF = cE
bM:
	m5 = *(*int64)(unsafe.Add(a, uint32(i)))
	if cF == m5 {
		goto bR
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(hU)
	*(*uint8)(unsafe.Add(a, uint32(S)+15)) = uint8(dF)
	if dF != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = cF
bT:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = i
	Fn1703(m, b+40, S+8, 1088071, 4)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dH = hV + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dH
	if dH != 0 {
		goto bU
	}
	hW = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(hW)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
bU:
	m.G0 = S + 16
	goto V
bV:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn1598(m, 0, R+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gL = cC
	goto Q
R:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dD == -1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dD + 1
	goto T
bW:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn1598(m, 0, S+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	gN = cE
	goto bQ
bR:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dG == -1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dG + 1
	goto bT
bA:
	dW = b7 + -1
	h3 = base.I32_wrap_i64(bE) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+dW))) = uint8(h3)
	b8 = dW
	goto bB
bX:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn1598(m, 0, T+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	gR = cJ
	goto bH
bI:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dZ == -1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dZ + 1
	goto bK
bY:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn1598(m, 0, U+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	gT = cL
	goto br
bs:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d3 == -1 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d3 + 1
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	ip = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(ip)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	iq = Fn237(m, l0, b)
	a = m.M
	if iq != 0 {
		goto ax
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk = b + 64
	ca = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+48))
	is = m.G0
	e = is - 16
	m.G0 = e
	it = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if it == 1 {
		goto bZ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	if iu == 1 {
		goto p
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = iv
	Fn1734(m, e, e+8, 1088081, 1)
	a = m.M
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iw == 255 {
		goto p
	}
	nd = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = nd
	ix = Fn1550(m, e+8)
	a = m.M
	V = ix
e:
	m.G0 = e + 16
	if V == 0 {
		goto b0
	}
	if d5 == 0 {
		d = V
		goto a
	}
	Fn1868(m, ca)
	a = m.M
	d = V
	goto a
b0:
	if d5 != 0 {
		Fn1868(m, ca)
		a = m.M
	}
	cb = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d7&65280 == cb {
		d = cb
		goto a
	}
	if d7&1 != 0 {
		d = cb
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d8 = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d8
	iG = m.G0
	W = iG - 16
	m.G0 = W
	l = *(*int32)(unsafe.Add(a, uint32(d8)))
	gU = *(*int64)(unsafe.Add(a, _consts[4]))
	if gU != 0 {
		cO = gU
		goto b1
	}
	nf = *(*int64)(unsafe.Add(a, _consts[5]))
	aV = nf
b2:
	if aV == -1 {
		goto b3
	}
	iH = 0
	cN = aV + 1
	bH = *(*int64)(unsafe.Add(a, _consts[5]))
	iI = base.B2i32(bH == aV)
	if bH == aV {
		goto b4
	}
	gV = bH
b5:
	*(*int64)(unsafe.Add(a, _consts[5])) = gV
	if iI == 0 {
		aV = bH
		goto b2
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cN
	cO = cN
b1:
	ng = *(*int64)(unsafe.Add(a, uint32(l)))
	if cO == ng {
		goto b6
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	iJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(iJ)
	*(*uint8)(unsafe.Add(a, uint32(W)+15)) = uint8(d9)
	if d9 != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l))) = cO
b8:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l
	Fn1703(m, b+40, W+8, 1088064, 1)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eb = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eb
	if eb != 0 {
		goto b9
	}
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(iL)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
b9:
	m.G0 = W + 16
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if iM == 255 {
		d = 0
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = nh
	goto c
bZ:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iy = 2
	*(*uint8)(unsafe.Add(a, uint32(bk)+1)) = uint8(iy)
	iz = *(*int32)(unsafe.Add(a, uint32(bl)))
	d6 = Fn449(m, iz, 1086094, 7)
	a = m.M
	if d6 != 0 {
		V = d6
		goto e
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = iA
	Fn1734(m, e, e+8, 1088096, 1)
	a = m.M
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iB != 255 {
		ne = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ne
		iC = Fn1550(m, e+8)
		a = m.M
		V = iC
		goto e
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bl)))
	iE = Fn449(m, iD, ca, ir)
	a = m.M
	V = iE
	goto e
ca:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn1598(m, 0, W+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	gV = cN
	goto b5
b6:
	ea = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ea == -1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ea + 1
	goto b8
bm:
	if cc == 0 {
		goto cb
	}
	ef = Fn448(m, ed, l1)
	a = m.M
	if ef != 0 {
		O = ef
		goto d
	}
	if cc == 1 {
		goto q
	}
	cd = ed + 16
	eg = cc<<4 + -16
cc:
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iQ
	Fn1734(m, c, c+8, 1088081, 1)
	a = m.M
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iR == 255 {
		goto cd
	}
	nj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = nj
	iS = Fn1550(m, c+8)
	a = m.M
	O = iS
	goto d
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ee
	Fn1734(m, c, c+8, 1088097, 1)
	a = m.M
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iW == 255 {
		goto ce
	}
	nl = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = nl
	iX = Fn1550(m, c+8)
	a = m.M
	O = iX
	goto d
q:
	iT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iT
	Fn1734(m, c, c+8, 1088097, 1)
	a = m.M
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iU == 255 {
		O = 0
		goto d
	}
	nk = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = nk
	iV = Fn1550(m, c+8)
	a = m.M
	O = iV
	goto d
cd:
	eh = Fn448(m, cd, l1)
	a = m.M
	if eh != 0 {
		O = eh
		goto d
	}
	ei = eg + -16
	if ei != 0 {
		cd = cd + 16
		eg = ei
		goto cc
	}
	goto q
ce:
	O = 0
	goto d
ba:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ek = X << 2
	aw = Fn1865(m, ek)
	a = m.M
	if aw == 0 {
		goto ay
	}
	el = (X + -1) & 268435455
	em = el + 1
	en = 7
	ce = em & en
	if uint32(el) < uint32(en) {
		ep = ej
		cg = 0
		goto cf
	}
	K = ej
	cf = 0
cg:
	P = aw + cf<<2
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = K + 112
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = K + 96
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = K + 80
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = K + 64
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = K + 48
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = K + 32
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	eo = K + 128
	bm = cf + 8
	if bm != em&536870904 {
		K = eo
		cf = bm
		goto cg
	}
	if ce == 0 {
		ax = aw
		cj = bm
		goto o
	}
	ep = eo
	cg = bm
cf:
	ch = aw + cg<<2
	eq = ce
	ci = ep
ch:
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	er = eq + -1
	if er != 0 {
		ch = ch + 4
		eq = er
		ci = ci + 16
		goto ch
	}
	ax = aw
	cj = cg + ce
	goto o
ci:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn1598(m, 0, Y+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	gX = cP
	goto bf
bg:
	et = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if et == -1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = et + 1
	goto bi
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	i7 = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(i7)
	ev = Fn452(m, b+56, 1086405, b)
	a = m.M
	if ev != 0 {
		cB = ev
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ew&1 != 0 {
		goto az
	}
	if ew&65280 != 0 {
		goto cj
	}
	bn = 0
r:
	if X == 0 {
		d = bn
		goto a
	}
	Fn1868(m, ax)
	a = m.M
	d = bn
	goto a
ck:
	cB = ay
	goto h
bl:
	*(*int64)(unsafe.Add(a, uint32(ay)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = np
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	goto ck
cj:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i9
	ja = m.G0
	Z = ja - 16
	m.G0 = Z
	jb = *(*int32)(unsafe.Add(a, uint32(b+40)))
	o = *(*int32)(unsafe.Add(a, uint32(jb)))
	gY = *(*int64)(unsafe.Add(a, _consts[4]))
	if gY != 0 {
		cS = gY
		goto cl
	}
	nq = *(*int64)(unsafe.Add(a, _consts[5]))
	aX = nq
cm:
	if aX == -1 {
		goto cn
	}
	jc = 0
	cR = aX + 1
	bJ = *(*int64)(unsafe.Add(a, _consts[5]))
	jd = base.B2i32(bJ == aX)
	if bJ == aX {
		goto co
	}
	gZ = bJ
cp:
	*(*int64)(unsafe.Add(a, _consts[5])) = gZ
	if jd == 0 {
		aX = bJ
		goto cm
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cR
	cS = cR
cl:
	nr = *(*int64)(unsafe.Add(a, uint32(o)))
	if cS == nr {
		goto cq
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	je = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(je)
	*(*uint8)(unsafe.Add(a, uint32(Z)+15)) = uint8(ex)
	if ex != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = cS
cs:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = o
	Fn1703(m, b+64, Z+8, 1088064, 1)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ez = jf + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ez
	if ez != 0 {
		goto ct
	}
	jg = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(jg)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
ct:
	m.G0 = Z + 16
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if jh == 255 {
		bn = 0
		goto r
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b+40)))
	az = Fn1864(m, 20)
	a = m.M
	if az != 0 {
		goto cu
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn1598(m, 0, Z+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	gZ = cR
	goto cp
cq:
	ey = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ey == -1 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ey + 1
	goto cs
cw:
	bn = az
	goto r
cu:
	*(*int64)(unsafe.Add(a, uint32(az)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = nt
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	goto cw
aX:
	eA = ji
	goto aY
cx:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn1598(m, 0, aa+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	g1 = cT
	goto a3
a4:
	eF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eF == -1 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = eF + 1
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	jr = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(jr)
	eH = Fn452(m, b+56, 1086401, b+40)
	a = m.M
	if eH != 0 {
		cA = eH
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eI&1 != 0 {
		goto aA
	}
	if eI&65280 != 0 {
		goto cy
	}
	bp = 0
s:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jA == 0 {
		d = bp
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1868(m, jB)
	a = m.M
	d = bp
	goto a
cz:
	cA = aA
	goto i
a9:
	*(*int64)(unsafe.Add(a, uint32(aA)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1
	goto cz
cy:
	js = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eJ = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	jt = m.G0
	ab = jt - 16
	m.G0 = ab
	q = *(*int32)(unsafe.Add(a, uint32(eJ)))
	g3 = *(*int64)(unsafe.Add(a, _consts[4]))
	if g3 != 0 {
		cW = g3
		goto cA
	}
	nw = *(*int64)(unsafe.Add(a, _consts[5]))
	aZ = nw
cB:
	if aZ == -1 {
		goto cC
	}
	ju = 0
	cV = aZ + 1
	bL = *(*int64)(unsafe.Add(a, _consts[5]))
	jv = base.B2i32(bL == aZ)
	if bL == aZ {
		goto cD
	}
	g4 = bL
cE:
	*(*int64)(unsafe.Add(a, _consts[5])) = g4
	if jv == 0 {
		aZ = bL
		goto cB
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cV
	cW = cV
cA:
	nx = *(*int64)(unsafe.Add(a, uint32(q)))
	if cW == nx {
		goto cF
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	jw = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(jw)
	*(*uint8)(unsafe.Add(a, uint32(ab)+15)) = uint8(eK)
	if eK != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(q))) = cW
cH:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = q
	Fn1703(m, b+64, ab+8, 1088064, 1)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eM = jx + -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eM
	if eM != 0 {
		goto cI
	}
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(jy)
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
cI:
	m.G0 = ab + 16
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if jz == 255 {
		bp = 0
		goto s
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = g5
	aB = Fn1864(m, 20)
	a = m.M
	if aB != 0 {
		goto cJ
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	Fn1598(m, 0, ab+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	g4 = cV
	goto cE
cF:
	eL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eL == -1 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eL + 1
	goto cH
cL:
	bp = aB
	goto s
cJ:
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	goto cL
cM:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn1598(m, 0, ac+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	g7 = cX
	goto aQ
aR:
	eS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if eS == -1 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eS + 1
	goto aT
aV:
	jM = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = Fn449(m, jM, 1086397, 4)
	a = m.M
	if eU != 0 {
		g = eU
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jN
	jO = m.G0
	ad = jO - 16
	m.G0 = ad
	jP = *(*int32)(unsafe.Add(a, uint32(b+64)))
	s = *(*int32)(unsafe.Add(a, uint32(jP)))
	g8 = *(*int64)(unsafe.Add(a, _consts[4]))
	if g8 != 0 {
		c0 = g8
		goto cN
	}
	nC = *(*int64)(unsafe.Add(a, _consts[5]))
	a1 = nC
cO:
	if a1 == -1 {
		goto cP
	}
	jQ = 0
	cZ = a1 + 1
	bN = *(*int64)(unsafe.Add(a, _consts[5]))
	jR = base.B2i32(bN == a1)
	if bN == a1 {
		goto cQ
	}
	g9 = bN
cR:
	*(*int64)(unsafe.Add(a, _consts[5])) = g9
	if jR == 0 {
		a1 = bN
		goto cO
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = cZ
	c0 = cZ
cN:
	nD = *(*int64)(unsafe.Add(a, uint32(s)))
	if c0 == nD {
		goto cS
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	jS = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(jS)
	*(*uint8)(unsafe.Add(a, uint32(ad)+15)) = uint8(eV)
	if eV != 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(s))) = c0
cU:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = s
	Fn1703(m, b+56, ad+8, 1088096, 1)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eX = jT + -1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eX
	if eX != 0 {
		goto cV
	}
	jU = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(jU)
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
cV:
	m.G0 = ad + 16
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if jV == 255 {
		goto cW
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b+64)))
	aD = Fn1864(m, 20)
	a = m.M
	if aD != 0 {
		goto cX
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	g = aC
	goto b
aW:
	*(*int64)(unsafe.Add(a, uint32(aC)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = nB
	*(*int32)(unsafe.Add(a, uint32(aC))) = 1
	goto cY
cZ:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	Fn1598(m, 0, ad+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	g9 = cZ
	goto cR
cS:
	eW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eW == -1 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eW + 1
	goto cU
cW:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	jW = m.G0
	ae = jW - 16
	m.G0 = ae
	jX = *(*int32)(unsafe.Add(a, uint32(b+64)))
	t = *(*int32)(unsafe.Add(a, uint32(jX)))
	ha = *(*int64)(unsafe.Add(a, _consts[4]))
	if ha != 0 {
		c2 = ha
		goto c0
	}
	nG = *(*int64)(unsafe.Add(a, _consts[5]))
	a2 = nG
c1:
	if a2 == -1 {
		goto c2
	}
	jY = 0
	c1 = a2 + 1
	bO = *(*int64)(unsafe.Add(a, _consts[5]))
	jZ = base.B2i32(bO == a2)
	if bO == a2 {
		goto c3
	}
	hb = bO
c4:
	*(*int64)(unsafe.Add(a, _consts[5])) = hb
	if jZ == 0 {
		a2 = bO
		goto c1
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = c1
	c2 = c1
c0:
	nH = *(*int64)(unsafe.Add(a, uint32(t)))
	if c2 == nH {
		goto c5
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	j0 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(j0)
	*(*uint8)(unsafe.Add(a, uint32(ae)+15)) = uint8(eY)
	if eY != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(t))) = c2
c7:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	Fn1703(m, b+56, ae+8, 1088079, 1)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e0 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e0
	if e0 != 0 {
		goto c8
	}
	j2 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(j2)
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
c8:
	m.G0 = ae + 16
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if j3 == 255 {
		goto c9
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b+64)))
	aF = Fn1864(m, 20)
	a = m.M
	if aF != 0 {
		goto da
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	g = aD
	goto b
cX:
	*(*int64)(unsafe.Add(a, uint32(aD)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = nF
	*(*int32)(unsafe.Add(a, uint32(aD))) = 1
	goto db
dc:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	Fn1598(m, 0, ae+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	hb = c1
	goto c4
c5:
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eZ == -1 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eZ + 1
	goto c7
c9:
	if cn == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	j4 = m.G0
	af = j4 - 16
	m.G0 = af
	j5 = *(*int32)(unsafe.Add(a, uint32(b+64)))
	u = *(*int32)(unsafe.Add(a, uint32(j5)))
	hc = *(*int64)(unsafe.Add(a, _consts[4]))
	if hc != 0 {
		c4 = hc
		goto dd
	}
	nK = *(*int64)(unsafe.Add(a, _consts[5]))
	a3 = nK
de:
	if a3 == -1 {
		goto df
	}
	j6 = 0
	c3 = a3 + 1
	bP = *(*int64)(unsafe.Add(a, _consts[5]))
	j7 = base.B2i32(bP == a3)
	if bP == a3 {
		goto dg
	}
	hd = bP
dh:
	*(*int64)(unsafe.Add(a, _consts[5])) = hd
	if j7 == 0 {
		a3 = bP
		goto de
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = c3
	c4 = c3
dd:
	nL = *(*int64)(unsafe.Add(a, uint32(u)))
	if c4 == nL {
		goto di
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	j8 = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(j8)
	*(*uint8)(unsafe.Add(a, uint32(af)+15)) = uint8(e1)
	if e1 != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(u))) = c4
dk:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = u
	Fn1703(m, b+56, af+8, 1088079, 1)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e3 = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e3
	if e3 != 0 {
		goto dl
	}
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(ka)
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
dl:
	m.G0 = af + 16
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if kb != 255 {
		goto m
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aE)))
	e4 = Fn448(m, kc, l1)
	a = m.M
	if e4 != 0 {
		g = e4
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kd
	ke = m.G0
	ag = ke - 16
	m.G0 = ag
	kf = *(*int32)(unsafe.Add(a, uint32(b+64)))
	v = *(*int32)(unsafe.Add(a, uint32(kf)))
	he = *(*int64)(unsafe.Add(a, _consts[4]))
	if he != 0 {
		c6 = he
		goto dm
	}
	nM = *(*int64)(unsafe.Add(a, _consts[5]))
	a4 = nM
dn:
	if a4 == -1 {
		goto do
	}
	kg = 0
	c5 = a4 + 1
	bQ = *(*int64)(unsafe.Add(a, _consts[5]))
	kh = base.B2i32(bQ == a4)
	if bQ == a4 {
		goto dp
	}
	hf = bQ
dq:
	*(*int64)(unsafe.Add(a, _consts[5])) = hf
	if kh == 0 {
		a4 = bQ
		goto dn
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = c5
	c6 = c5
dm:
	nN = *(*int64)(unsafe.Add(a, uint32(v)))
	if c6 == nN {
		goto dr
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	ki = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(ki)
	*(*uint8)(unsafe.Add(a, uint32(ag)+15)) = uint8(e5)
	if e5 != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(v))) = c6
dt:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = v
	Fn1703(m, b+56, ag+8, 1088081, 1)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e7 = kj + -1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e7
	if e7 != 0 {
		goto du
	}
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(kk)
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
du:
	m.G0 = ag + 16
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if kl != 255 {
		goto n
	}
	km = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	e8 = Fn448(m, km, l1)
	a = m.M
	if e8 != 0 {
		g = e8
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kn
	ko = m.G0
	ah = ko - 16
	m.G0 = ah
	kp = *(*int32)(unsafe.Add(a, uint32(b+64)))
	w = *(*int32)(unsafe.Add(a, uint32(kp)))
	hg = *(*int64)(unsafe.Add(a, _consts[4]))
	if hg != 0 {
		c8 = hg
		goto dv
	}
	nO = *(*int64)(unsafe.Add(a, _consts[5]))
	a5 = nO
dw:
	if a5 == -1 {
		goto dx
	}
	kq = 0
	c7 = a5 + 1
	bR = *(*int64)(unsafe.Add(a, _consts[5]))
	kr = base.B2i32(bR == a5)
	if bR == a5 {
		goto dy
	}
	hh = bR
dz:
	*(*int64)(unsafe.Add(a, _consts[5])) = hh
	if kr == 0 {
		a5 = bR
		goto dw
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = c7
	c8 = c7
dv:
	nP = *(*int64)(unsafe.Add(a, uint32(w)))
	if c8 == nP {
		goto dA
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	ks = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(ks)
	*(*uint8)(unsafe.Add(a, uint32(ah)+15)) = uint8(e9)
	if e9 != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(w))) = c8
dC:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = w
	Fn1703(m, b+56, ah+8, 1088097, 1)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fb = kt + -1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fb
	if fb != 0 {
		goto dD
	}
	ku = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(ku)
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
dD:
	m.G0 = ah + 16
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if kv != 255 {
		goto t
	}
	if cn == 1 {
		goto u
	}
	bq = aE + 8
dE:
	kw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kw
	kx = m.G0
	ai = kx - 16
	m.G0 = ai
	ky = *(*int32)(unsafe.Add(a, uint32(b+64)))
	x = *(*int32)(unsafe.Add(a, uint32(ky)))
	hi = *(*int64)(unsafe.Add(a, _consts[4]))
	if hi != 0 {
		da = hi
		goto dF
	}
	nQ = *(*int64)(unsafe.Add(a, _consts[5]))
	a6 = nQ
dG:
	if a6 == -1 {
		goto dH
	}
	kz = 0
	c9 = a6 + 1
	bS = *(*int64)(unsafe.Add(a, _consts[5]))
	kA = base.B2i32(bS == a6)
	if bS == a6 {
		goto dI
	}
	hj = bS
dJ:
	*(*int64)(unsafe.Add(a, _consts[5])) = hj
	if kA == 0 {
		a6 = bS
		goto dG
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = c9
	da = c9
dF:
	nR = *(*int64)(unsafe.Add(a, uint32(x)))
	if da == nR {
		goto dK
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	kB = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(kB)
	*(*uint8)(unsafe.Add(a, uint32(ai)+15)) = uint8(fc)
	if fc != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(x))) = da
dM:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = x
	Fn1703(m, b+56, ai+8, 1088081, 1)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fe = kC + -1
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fe
	if fe != 0 {
		goto dN
	}
	kD = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(kD)
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
dN:
	m.G0 = ai + 16
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if kE == 255 {
		goto dO
	}
	nS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b+64)))
	aG = Fn1864(m, 20)
	a = m.M
	if aG != 0 {
		goto dP
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	g = aF
	goto b
da:
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = nJ
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
	goto dQ
dR:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	Fn1598(m, 0, af+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	hd = c3
	goto dh
di:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if e2 == -1 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e2 + 1
	goto dk
dS:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	Fn1598(m, 0, ag+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	hf = c5
	goto dq
dr:
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if e6 == -1 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e6 + 1
	goto dt
dT:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	Fn1598(m, 0, ah+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	hh = c7
	goto dz
dA:
	fa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if fa == -1 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fa + 1
	goto dC
t:
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b+64)))
	aI = Fn1864(m, 20)
	a = m.M
	if aI != 0 {
		goto dU
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k8
	k9 = m.G0
	am = k9 - 16
	m.G0 = am
	la = *(*int32)(unsafe.Add(a, uint32(b+64)))
	B = *(*int32)(unsafe.Add(a, uint32(la)))
	hq = *(*int64)(unsafe.Add(a, _consts[4]))
	if hq != 0 {
		di = hq
		goto dV
	}
	n0 = *(*int64)(unsafe.Add(a, _consts[5]))
	ba = n0
dW:
	if ba == -1 {
		goto dX
	}
	lb = 0
	dh = ba + 1
	bW = *(*int64)(unsafe.Add(a, _consts[5]))
	lc = base.B2i32(bW == ba)
	if bW == ba {
		goto dY
	}
	hr = bW
dZ:
	*(*int64)(unsafe.Add(a, _consts[5])) = hr
	if lc == 0 {
		ba = bW
		goto dW
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dh
	di = dh
dV:
	n1 = *(*int64)(unsafe.Add(a, uint32(B)))
	if di == n1 {
		goto d0
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	ld = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(ld)
	*(*uint8)(unsafe.Add(a, uint32(am)+15)) = uint8(fr)
	if fr != 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(B))) = di
d2:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = B
	Fn1703(m, b+56, am+8, 1088097, 1)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ft = le + -1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ft
	if ft != 0 {
		goto d3
	}
	lf = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(lf)
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
d3:
	m.G0 = am + 16
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if lg == 255 {
		goto k
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b+64)))
	aH = Fn1864(m, 20)
	a = m.M
	if aH != 0 {
		goto d4
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	goto u
d6:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	Fn1598(m, 0, ai+15, 1063164, 1126710, 65, 1126744)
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
	hj = c9
	goto dJ
dK:
	fd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if fd == -1 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fd + 1
	goto dM
dO:
	kF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kF
	kG = m.G0
	aj = kG - 16
	m.G0 = aj
	kH = *(*int32)(unsafe.Add(a, uint32(b+64)))
	y = *(*int32)(unsafe.Add(a, uint32(kH)))
	hk = *(*int64)(unsafe.Add(a, _consts[4]))
	if hk != 0 {
		dc = hk
		goto d7
	}
	nU = *(*int64)(unsafe.Add(a, _consts[5]))
	a7 = nU
d8:
	if a7 == -1 {
		goto d9
	}
	kI = 0
	db = a7 + 1
	bT = *(*int64)(unsafe.Add(a, _consts[5]))
	kJ = base.B2i32(bT == a7)
	if bT == a7 {
		goto ea
	}
	hl = bT
eb:
	*(*int64)(unsafe.Add(a, _consts[5])) = hl
	if kJ == 0 {
		a7 = bT
		goto d8
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = db
	dc = db
d7:
	nV = *(*int64)(unsafe.Add(a, uint32(y)))
	if dc == nV {
		goto ec
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	kK = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(kK)
	*(*uint8)(unsafe.Add(a, uint32(aj)+15)) = uint8(ff)
	if ff != 0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(y))) = dc
ee:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = y
	Fn1703(m, b+56, aj+8, 1088079, 1)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fh = kL + -1
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fh
	if fh != 0 {
		goto ef
	}
	kM = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(kM)
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
ef:
	m.G0 = aj + 16
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if kN != 255 {
		goto m
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bq)))
	fi = Fn448(m, kO, l1)
	a = m.M
	if fi != 0 {
		g = fi
		goto b
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kP
	kQ = m.G0
	ak = kQ - 16
	m.G0 = ak
	kR = *(*int32)(unsafe.Add(a, uint32(b+64)))
	z = *(*int32)(unsafe.Add(a, uint32(kR)))
	hm = *(*int64)(unsafe.Add(a, _consts[4]))
	if hm != 0 {
		de = hm
		goto eg
	}
	nW = *(*int64)(unsafe.Add(a, _consts[5]))
	a8 = nW
eh:
	if a8 == -1 {
		goto ei
	}
	kS = 0
	dd = a8 + 1
	bU = *(*int64)(unsafe.Add(a, _consts[5]))
	kT = base.B2i32(bU == a8)
	if bU == a8 {
		goto ej
	}
	hn = bU
ek:
	*(*int64)(unsafe.Add(a, _consts[5])) = hn
	if kT == 0 {
		a8 = bU
		goto eh
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dd
	de = dd
eg:
	nX = *(*int64)(unsafe.Add(a, uint32(z)))
	if de == nX {
		goto el
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	kU = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(kU)
	*(*uint8)(unsafe.Add(a, uint32(ak)+15)) = uint8(fj)
	if fj != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(z))) = de
en:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = z
	Fn1703(m, b+56, ak+8, 1088081, 1)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fl = kV + -1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fl
	if fl != 0 {
		goto eo
	}
	kW = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(kW)
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
eo:
	m.G0 = ak + 16
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if kX != 255 {
		goto n
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	fm = Fn448(m, kY, l1)
	a = m.M
	if fm != 0 {
		g = fm
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kZ
	k0 = m.G0
	al = k0 - 16
	m.G0 = al
	k1 = *(*int32)(unsafe.Add(a, uint32(b+64)))
	A = *(*int32)(unsafe.Add(a, uint32(k1)))
	ho = *(*int64)(unsafe.Add(a, _consts[4]))
	if ho != 0 {
		dg = ho
		goto ep
	}
	nY = *(*int64)(unsafe.Add(a, _consts[5]))
	a9 = nY
eq:
	if a9 == -1 {
		goto er
	}
	k2 = 0
	df = a9 + 1
	bV = *(*int64)(unsafe.Add(a, _consts[5]))
	k3 = base.B2i32(bV == a9)
	if bV == a9 {
		goto es
	}
	hp = bV
et:
	*(*int64)(unsafe.Add(a, _consts[5])) = hp
	if k3 == 0 {
		a9 = bV
		goto eq
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = df
	dg = df
ep:
	nZ = *(*int64)(unsafe.Add(a, uint32(A)))
	if dg == nZ {
		goto eu
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	k4 = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(k4)
	*(*uint8)(unsafe.Add(a, uint32(al)+15)) = uint8(fn)
	if fn != 0 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(A))) = dg
ew:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = A
	Fn1703(m, b+56, al+8, 1088097, 1)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fp = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fp
	if fp != 0 {
		goto ex
	}
	k6 = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(k6)
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
ex:
	m.G0 = al + 16
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if k7 != 255 {
		goto t
	}
	fq = bq + 8
	if fq != aE+cn<<3 {
		bq = fq
		goto dE
	}
	goto d5
ey:
	g = aG
	goto b
dP:
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = nT
	*(*int32)(unsafe.Add(a, uint32(aG))) = 1
	goto ey
ez:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	Fn1598(m, 0, aj+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	hl = db
	goto eb
ec:
	fg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if fg == -1 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fg + 1
	goto ee
eA:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
em:
	Fn1598(m, 0, ak+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	hn = dd
	goto ek
el:
	fk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if fk == -1 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fk + 1
	goto en
eB:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	Fn1598(m, 0, al+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	hp = df
	goto et
eu:
	fo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if fo == -1 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fo + 1
	goto ew
eC:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Fn1598(m, 0, am+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	hr = dh
	goto dZ
d0:
	fs = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if fs == -1 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fs + 1
	goto d2
eD:
	g = aH
	goto b
d4:
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+4)) = n3
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	goto eD
eE:
	g = aI
	goto b
dU:
	*(*int64)(unsafe.Add(a, uint32(aI)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+4)) = n5
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	goto eE
eF:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn1598(m, 0, an+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ht = dj
	goto aF
aG:
	fv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if fv == -1 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fv + 1
	goto aI
aK:
	if cp != 0 {
		bs = 256
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	lo = m.G0
	ao = lo - 16
	m.G0 = ao
	D = *(*int32)(unsafe.Add(a, uint32(br)))
	hu = *(*int64)(unsafe.Add(a, _consts[4]))
	if hu != 0 {
		dm = hu
		goto eG
	}
	n9 = *(*int64)(unsafe.Add(a, _consts[5]))
	bc = n9
eH:
	if bc == -1 {
		goto eI
	}
	lp = 0
	dl = bc + 1
	bY = *(*int64)(unsafe.Add(a, _consts[5]))
	lq = base.B2i32(bY == bc)
	if bY == bc {
		goto eJ
	}
	hv = bY
eK:
	*(*int64)(unsafe.Add(a, _consts[5])) = hv
	if lq == 0 {
		bc = bY
		goto eH
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dl
	dm = dl
eG:
	oa = *(*int64)(unsafe.Add(a, uint32(D)))
	if dm == oa {
		goto eL
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	lr = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(lr)
	*(*uint8)(unsafe.Add(a, uint32(ao)+15)) = uint8(fx)
	if fx != 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(D))) = dm
eN:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = D
	Fn1703(m, b+40, ao+8, 1088064, 1)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fz = ls + -1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fz
	if fz != 0 {
		goto eO
	}
	lt = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(lt)
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
eO:
	m.G0 = ao + 16
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if lu == 255 {
		goto eP
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = ob
	goto c
v:
	if cp == 0 {
		bw = bs
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cq == 0 {
		bw = bs
		goto f
	}
	fA = 0
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fB = base.B2i32(cq != fA)
	aJ = cq
	bt = fA
	Q = lv
	fC = cp
	cr = bs
eQ:
	if fB&1 == 0 {
		goto eR
	}
	if bt == 0 {
		goto eS
	}
	bu = bt
	cu = aJ
	cv = Q
eT:
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+314)))
	if uint32(lD) <= uint32(cv) {
		goto eU
	}
	aK = bu
	aL = cv
	ap = cu
eV:
	if ap != 0 {
		goto eW
	}
	cx = aK
	cy = aL + 1
w:
	if cr&1 != 0 {
		goto eX
	}
	gc = aK + aL*12
	lM = *(*int32)(unsafe.Add(a, uint32(gc+188)))
	lN = *(*int32)(unsafe.Add(a, uint32(gc+184)))
	if cr&65280 == 256 {
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	lO = m.G0
	aq = lO - 16
	m.G0 = aq
	E = *(*int32)(unsafe.Add(a, uint32(gd)))
	hw = *(*int64)(unsafe.Add(a, _consts[4]))
	if hw != 0 {
		do = hw
		goto eY
	}
	oc = *(*int64)(unsafe.Add(a, _consts[5]))
	bd = oc
eZ:
	if bd == -1 {
		goto e0
	}
	lP = 0
	dn = bd + 1
	bZ = *(*int64)(unsafe.Add(a, _consts[5]))
	lQ = base.B2i32(bZ == bd)
	if bZ == bd {
		goto e1
	}
	hx = bZ
e2:
	*(*int64)(unsafe.Add(a, _consts[5])) = hx
	if lQ == 0 {
		bd = bZ
		goto eZ
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dn
	do = dn
eY:
	od = *(*int64)(unsafe.Add(a, uint32(E)))
	if do == od {
		goto e3
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	lR = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(lR)
	*(*uint8)(unsafe.Add(a, uint32(aq)+15)) = uint8(ge)
	if ge != 0 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(E))) = do
e5:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = E
	Fn1703(m, b+40, aq+8, 1088081, 1)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gg = lS + -1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = gg
	if gg != 0 {
		goto e6
	}
	lT = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(lT)
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
e6:
	m.G0 = aq + 16
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if lU == 255 {
		goto x
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = oe
	goto c
e7:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	Fn1598(m, 0, ao+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	hv = dl
	goto eK
eL:
	fy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if fy == -1 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fy + 1
	goto eN
eP:
	bs = 0
	goto v
f:
	if bw&1 != 0 {
		goto e8
	}
	if bw&768 != 0 {
		goto e9
	}
	d = 0
	goto a
fa:
	bw = gn
	goto f
fb:
	gm = Fn448(m, aK+aL<<4, l1)
	a = m.M
	if gm != 0 {
		d = gm
		goto a
	}
	gn = 512
	gp = fC + -1
	if gp != 0 {
		fB = 1
		aJ = 0
		bt = cx
		Q = cy
		fC = gp
		cr = gn
		goto eQ
	}
	goto fa
eX:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	fD = 0
	if Q == fD {
		ct = aJ
		goto y
	}
	fE = Q & 7
	if fE == 0 {
		fM = Q
		cs = aJ
		goto fc
	}
	fF = Q
	fG = fE
	fH = aJ
fd:
	fI = -1
	fJ = fF + fI
	fK = *(*int32)(unsafe.Add(a, uint32(fH)+320))
	fL = fG + fI
	if fL != 0 {
		fF = fJ
		fG = fL
		fH = fK
		goto fd
	}
	fM = fJ
	cs = fK
fc:
	if uint32(Q) < 8 {
		ct = cs
		goto y
	}
	fN = fM
	fO = cs
fe:
	lw = *(*int32)(unsafe.Add(a, uint32(fO)+320))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+320))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+320))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+320))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+320))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+320))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+320))
	fP = *(*int32)(unsafe.Add(a, uint32(lC)+320))
	fQ = fN + -8
	if fQ != 0 {
		fN = fQ
		fO = fP
		goto fe
	}
	ct = fP
y:
	bu = ct
	cu = fD
	cv = 0
	goto eT
ff:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	cw = bu
	fR = cu
fg:
	bv = *(*int32)(unsafe.Add(a, uint32(cw)+176))
	if bv == 0 {
		goto ff
	}
	fS = fR + 1
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+312)))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+314)))
	if uint32(lE) <= uint32(fT) {
		cw = bv
		fR = fS
		goto fg
	}
	aK = bv
	aL = fT
	ap = fS
	goto eV
eW:
	fU = aK + aL<<2 + 324
	fV = ap & 7
	if fV != 0 {
		goto fh
	}
	f4 = ap
	f5 = fU
	f6 = bt
fi:
	f7 = 0
	if uint32(ap) < 8 {
		cx = f6
		cy = f7
		goto w
	}
	f8 = f4
	f9 = f5
fj:
	lF = *(*int32)(unsafe.Add(a, uint32(f9)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+320))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+320))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+320))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+320))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+320))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+320))
	ga = *(*int32)(unsafe.Add(a, uint32(lL)+320))
	gb = f8 + -8
	if gb != 0 {
		f8 = gb
		f9 = ga + 320
		goto fj
	}
	cx = ga
	cy = f7
	goto w
fh:
	fW = ap
	fX = fU
	fY = fV
fk:
	fZ = -1
	f0 = fW + fZ
	f1 = *(*int32)(unsafe.Add(a, uint32(fX)))
	f2 = f1 + 320
	f3 = fY + fZ
	if f3 != 0 {
		fW = f0
		fX = f2
		fY = f3
		goto fk
	}
	f4 = f0
	f5 = f2
	f6 = f1
	goto fi
x:
	lV = *(*int32)(unsafe.Add(a, uint32(l1)))
	gh = Fn449(m, lV, lN, lM)
	a = m.M
	if gh != 0 {
		d = gh
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gi
	lW = m.G0
	ar = lW - 16
	m.G0 = ar
	F = *(*int32)(unsafe.Add(a, uint32(gi)))
	hy = *(*int64)(unsafe.Add(a, _consts[4]))
	if hy != 0 {
		dq = hy
		goto fl
	}
	of = *(*int64)(unsafe.Add(a, _consts[5]))
	be = of
fm:
	if be == -1 {
		goto fn
	}
	lX = 0
	dp = be + 1
	b0 = *(*int64)(unsafe.Add(a, _consts[5]))
	lY = base.B2i32(b0 == be)
	if b0 == be {
		goto fo
	}
	hz = b0
fp:
	*(*int64)(unsafe.Add(a, _consts[5])) = hz
	if lY == 0 {
		be = b0
		goto fm
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dp
	dq = dp
fl:
	og = *(*int64)(unsafe.Add(a, uint32(F)))
	if dq == og {
		goto fq
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	lZ = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(lZ)
	*(*uint8)(unsafe.Add(a, uint32(ar)+15)) = uint8(gj)
	if gj != 0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(F))) = dq
fs:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = F
	Fn1703(m, b+40, ar+8, 1088096, 1)
	a = m.M
	l2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gl = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = gl
	if gl != 0 {
		goto ft
	}
	l3 = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(l3)
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
ft:
	m.G0 = ar + 16
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if l4 == 255 {
		goto fb
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = oh
	goto c
fu:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	Fn1598(m, 0, aq+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	hx = dn
	goto e2
e3:
	gf = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if gf == -1 {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = gf + 1
	goto e5
fv:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	Fn1598(m, 0, ar+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	hz = dp
	goto fp
fq:
	gk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if gk == -1 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = gk + 1
	goto fs
e8:
	Fn92(m, 1083036, 81, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gq
	l5 = m.G0
	as = l5 - 16
	m.G0 = as
	G = *(*int32)(unsafe.Add(a, uint32(gq)))
	hA = *(*int64)(unsafe.Add(a, _consts[4]))
	if hA != 0 {
		ds = hA
		goto fw
	}
	oi = *(*int64)(unsafe.Add(a, _consts[5]))
	bf = oi
fx:
	if bf == -1 {
		goto fy
	}
	l6 = 0
	dr = bf + 1
	b1 = *(*int64)(unsafe.Add(a, _consts[5]))
	l7 = base.B2i32(b1 == bf)
	if b1 == bf {
		goto fz
	}
	hB = b1
fA:
	*(*int64)(unsafe.Add(a, _consts[5])) = hB
	if l7 == 0 {
		bf = b1
		goto fx
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dr
	ds = dr
fw:
	oj = *(*int64)(unsafe.Add(a, uint32(G)))
	if ds == oj {
		goto fB
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	l8 = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(l8)
	*(*uint8)(unsafe.Add(a, uint32(as)+15)) = uint8(gr)
	if gr != 0 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(G))) = ds
fD:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = G
	Fn1703(m, b+40, as+8, 1088064, 1)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gt = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = gt
	if gt != 0 {
		goto fE
	}
	ma = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(ma)
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
fE:
	m.G0 = as + 16
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if mb == 255 {
		d = 0
		goto a
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = ok
	goto c
fF:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	Fn1598(m, 0, as+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	hB = dr
	goto fA
fB:
	gs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if gs == -1 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = gs + 1
	goto fD
fG:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1598(m, 0, at+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hE = dt
	goto ar
as:
	gx = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if gx == -1 {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = gx + 1
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	mm = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(mm)
	bx = b + 64
	mn = m.G0
	f = mn - 16
	m.G0 = f
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if mo == 1 {
		goto fH
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+1)))
	if mp == 1 {
		goto z
	}
	mq = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mq
	Fn1734(m, f, f+8, 1088081, 1)
	a = m.M
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if mr == 255 {
		goto z
	}
	oo = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = oo
	ms = Fn1550(m, f+8)
	a = m.M
	aM = ms
g:
	m.G0 = f + 16
	if aM != 0 {
		d = aM
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if gA&1 != 0 {
		goto am
	}
	if gA&65280 != 0 {
		goto fI
	}
	d = 0
	goto a
fH:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mt = 2
	*(*uint8)(unsafe.Add(a, uint32(bx)+1)) = uint8(mt)
	mu = *(*int32)(unsafe.Add(a, uint32(by)))
	gz = Fn449(m, mu, 1084426, 15)
	a = m.M
	if gz != 0 {
		aM = gz
		goto g
	}
	mv = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mv
	Fn1734(m, f, f+8, 1088096, 1)
	a = m.M
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if mw != 255 {
		op = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = op
		mx = Fn1550(m, f+8)
		a = m.M
		aM = mx
		goto g
	}
	my = *(*int32)(unsafe.Add(a, uint32(by)))
	mz = Fn449(m, my, me, md)
	a = m.M
	aM = mz
	goto g
fI:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gB
	mB = m.G0
	au = mB - 16
	m.G0 = au
	I = *(*int32)(unsafe.Add(a, uint32(gB)))
	hF = *(*int64)(unsafe.Add(a, _consts[4]))
	if hF != 0 {
		dw = hF
		goto fJ
	}
	oq = *(*int64)(unsafe.Add(a, _consts[5]))
	bh = oq
fK:
	if bh == -1 {
		goto fL
	}
	mC = 0
	dv = bh + 1
	b3 = *(*int64)(unsafe.Add(a, _consts[5]))
	mD = base.B2i32(b3 == bh)
	if b3 == bh {
		goto fM
	}
	hG = b3
fN:
	*(*int64)(unsafe.Add(a, _consts[5])) = hG
	if mD == 0 {
		bh = b3
		goto fK
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = dv
	dw = dv
fJ:
	or = *(*int64)(unsafe.Add(a, uint32(I)))
	if dw == or {
		goto fO
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	mE = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(mE)
	*(*uint8)(unsafe.Add(a, uint32(au)+15)) = uint8(gC)
	if gC != 0 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = dw
fQ:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = I
	Fn1703(m, b+40, au+8, 1088064, 1)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gE = mF + -1
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gE
	if gE != 0 {
		goto fR
	}
	mG = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(mG)
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
fR:
	m.G0 = au + 16
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if mH == 255 {
		d = 0
		goto a
	}
	os = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = os
	goto c
fS:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fP:
	Fn1598(m, 0, au+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	hG = dv
	goto fN
fO:
	gD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if gD == -1 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gD + 1
	goto fQ
fT:
	d = aN
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(aN)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+4)) = ot
	*(*int32)(unsafe.Add(a, uint32(aN))) = 1
	goto fT
fU:
	g = aO
	goto b
al:
	*(*int64)(unsafe.Add(a, uint32(aO)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = ov
	*(*int32)(unsafe.Add(a, uint32(aO))) = 1
	goto fU
fV:
	g = aP
	goto b
ak:
	*(*int64)(unsafe.Add(a, uint32(aP)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = ox
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	goto fV
fW:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn1598(m, 0, av+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	hI = dx
	goto ae
af:
	gG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if gG == -1 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gG + 1
	goto ah
fX:
	g = aQ
	goto b
aj:
	*(*int64)(unsafe.Add(a, uint32(aQ)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = oB
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 1
	goto fX
X:
	Fn80(m, 1083036, 40, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	mT = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = mU
	Fn1734(m, N, N+8, 1088064, 1)
	a = m.M
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if mV == 255 {
		bz = 0
		goto l
	}
	oC = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = oC
	mW = Fn1550(m, N+8)
	a = m.M
	bz = mW
	goto l
}
func Fn451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, I, b, J, y, K, al, h, am, c, an, ao, L, ap, N, aq int32
	var O, ar, as, l, P, z, Q, at, au, i, av, d, aw, ax, R, ay int32
	var S, az, T, aA, aB, n, U, V, aC, aD, j, aE, e, aF, aG, W int32
	var aH, X, aI, Y, aJ, aK, o, aL, k, aM, f, aN, aO, Z, aP, aa int32
	var aQ, ab, aR, aS, p, g int32
	var ac, aT, q, A, u, ad, B, aU, aV, aW, ae, aX, r, C, v, af int64
	var D, aY, aZ, a0, ag, a1, s, E, w, ah, F, a2, a3, a4, ai, a5 int64
	var t, G, x, aj, H, a6, a7, a8 int64
	_, _, _, _ = an, aw, aF, aN
	ak = m.G0
	I = 16
	b = ak - I
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G0
	h = al - I
	m.G0 = h
	am = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(am)))
	ac = *(*int64)(unsafe.Add(a, _consts[4]))
	if ac != 0 {
		B = ac
		goto c
	}
	aT = *(*int64)(unsafe.Add(a, _consts[5]))
	q = aT
d:
	if q == -1 {
		goto e
	}
	an = 0
	A = q + 1
	u = *(*int64)(unsafe.Add(a, _consts[5]))
	ao = base.B2i32(u == q)
	if u == q {
		goto f
	}
	ad = u
g:
	*(*int64)(unsafe.Add(a, _consts[5])) = ad
	if ao == 0 {
		q = u
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = A
	B = A
c:
	aU = *(*int64)(unsafe.Add(a, uint32(c)))
	if B == aU {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(L)
	if L != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = B
j:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	Fn1703(m, b, h+8, 1088079, 1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	if O != 0 {
		goto k
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
k:
	m.G0 = h + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as == 255 {
		goto l
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b+8)))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1598(m, 0, h+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = A
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto j
a:
	m.G0 = b + 16
	return g
l:
	if y == 0 {
		goto o
	}
	P = Fn448(m, J, l0)
	a = m.M
	if P != 0 {
		g = P
		goto a
	}
	if y == 1 {
		goto b
	}
	z = J + 16
	Q = y<<4 + -16
p:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	au = m.G0
	i = au - 16
	m.G0 = i
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	ae = *(*int64)(unsafe.Add(a, _consts[4]))
	if ae != 0 {
		D = ae
		goto q
	}
	aX = *(*int64)(unsafe.Add(a, _consts[5]))
	r = aX
r:
	if r == -1 {
		goto s
	}
	aw = 0
	C = r + 1
	v = *(*int64)(unsafe.Add(a, _consts[5]))
	ax = base.B2i32(v == r)
	if v == r {
		goto t
	}
	af = v
u:
	*(*int64)(unsafe.Add(a, _consts[5])) = af
	if ax == 0 {
		r = v
		goto r
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = C
	D = C
q:
	aY = *(*int64)(unsafe.Add(a, uint32(d)))
	if D == aY {
		goto v
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(R)
	if R != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = D
x:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Fn1703(m, b, i+8, 1088081, 1)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = az + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	if T != 0 {
		goto y
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
y:
	m.G0 = i + 16
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aB == 255 {
		goto z
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto A
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	g = l
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto B
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	aL = m.G0
	k = aL - 16
	m.G0 = k
	aM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	ai = *(*int64)(unsafe.Add(a, _consts[4]))
	if ai != 0 {
		H = ai
		goto C
	}
	a5 = *(*int64)(unsafe.Add(a, _consts[5]))
	t = a5
D:
	if t == -1 {
		goto E
	}
	aN = 0
	G = t + 1
	x = *(*int64)(unsafe.Add(a, _consts[5]))
	aO = base.B2i32(x == t)
	if x == t {
		goto F
	}
	aj = x
G:
	*(*int64)(unsafe.Add(a, _consts[5])) = aj
	if aO == 0 {
		t = x
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = G
	H = G
C:
	a6 = *(*int64)(unsafe.Add(a, uint32(f)))
	if H == a6 {
		goto H
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(Z)
	if Z != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = H
J:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	Fn1703(m, b, k+8, 1088097, 1)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	if ab != 0 {
		goto K
	}
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
K:
	m.G0 = k + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aS == 255 {
		goto L
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	p = Fn1864(m, 20)
	a = m.M
	if p != 0 {
		goto M
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = m.G0
	j = aD - 16
	m.G0 = j
	aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	ag = *(*int64)(unsafe.Add(a, _consts[4]))
	if ag != 0 {
		F = ag
		goto N
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[5]))
	s = a1
O:
	if s == -1 {
		goto P
	}
	aF = 0
	E = s + 1
	w = *(*int64)(unsafe.Add(a, _consts[5]))
	aG = base.B2i32(w == s)
	if w == s {
		goto Q
	}
	ah = w
R:
	*(*int64)(unsafe.Add(a, _consts[5])) = ah
	if aG == 0 {
		s = w
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = E
	F = E
N:
	a2 = *(*int64)(unsafe.Add(a, uint32(e)))
	if F == a2 {
		goto S
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(W)
	if W != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = F
U:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	Fn1703(m, b, j+8, 1088097, 1)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	if Y != 0 {
		goto V
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
V:
	m.G0 = j + 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aK == 255 {
		g = 0
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	o = Fn1864(m, 20)
	a = m.M
	if o != 0 {
		goto W
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	goto b
Y:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1598(m, 0, i+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	af = C
	goto u
v:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == -1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S + 1
	goto x
z:
	U = Fn448(m, z, l0)
	a = m.M
	if U != 0 {
		g = U
		goto a
	}
	V = Q + -16
	if V != 0 {
		z = z + 16
		Q = V
		goto p
	}
	goto X
Z:
	g = n
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto Z
aa:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1598(m, 0, j+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ah = E
	goto R
S:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == -1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = X + 1
	goto U
ab:
	g = o
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto ab
ac:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1598(m, 0, k+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aj = G
	goto G
H:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aa == -1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa + 1
	goto J
L:
	g = 0
	goto a
ad:
	g = p
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto ad
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, aK, j, aL, aM, aN, k, aO, c, aP, aQ, Y, aR, Z, aS int32
	var aa, aT, aU, r, aV, aW, ab, aX, aY, l, aZ, d, a0, a1, ac, a2 int32
	var ad, a3, ae, a4, a5, s, af, J, ag, a6, n, a7, e, a8, a9, ah int32
	var ba, ai, bb, aj, bc, bd, t, be, ak, K, al, bf, bg, o, bh, f int32
	var bi, bj, am, bk, an, bl, ao, bm, bn, u, bo, ap, aq, bp, bq, p int32
	var br, g, bs, bt, ar, bu, as, bv, at, bw, bx, v, by, q, bz, h int32
	var bA, bB, au, bC, av, bD, aw, bE, bF, w, i int32
	var ax, bG, x, L, D, ay, N, bH, bI, bJ, az, bK, y, O, E, aA int64
	var P, bL, bM, bN, aB, bO, z, Q, F, aC, R, bP, bQ, bR, aD, bS int64
	var A, S, G, aE, T, bT, bU, bV, aF, bW, B, U, H, aG, V, bX int64
	var bY, bZ, aH, b0, C, W, I, aI, X, b1, b2, b3 int64
	_, _, _, _, _, _ = aP, a0, a8, bi, bs, bA
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aK == 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aL == 1 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = m.G0
	k = aN - 16
	m.G0 = k
	aO = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(aO)))
	ax = *(*int64)(unsafe.Add(a, _consts[4]))
	if ax != 0 {
		N = ax
		goto e
	}
	bG = *(*int64)(unsafe.Add(a, _consts[5]))
	x = bG
f:
	if x == -1 {
		goto g
	}
	aP = 0
	L = x + 1
	D = *(*int64)(unsafe.Add(a, _consts[5]))
	aQ = base.B2i32(D == x)
	if D == x {
		goto h
	}
	ay = D
i:
	*(*int64)(unsafe.Add(a, _consts[5])) = ay
	if aQ == 0 {
		x = D
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = L
	N = L
e:
	bH = *(*int64)(unsafe.Add(a, uint32(c)))
	if N == bH {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(Y)
	if Y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = N
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	Fn1703(m, b, k+8, 1088081, 1)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	if aa != 0 {
		goto m
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
m:
	m.G0 = k + 16
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aU == 255 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b+8)))
	r = Fn1864(m, 20)
	a = m.M
	if r != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return i
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	by = m.G0
	q = by - 16
	m.G0 = q
	bz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	aH = *(*int64)(unsafe.Add(a, _consts[4]))
	if aH != 0 {
		X = aH
		goto p
	}
	b0 = *(*int64)(unsafe.Add(a, _consts[5]))
	C = b0
q:
	if C == -1 {
		goto r
	}
	bA = 0
	W = C + 1
	I = *(*int64)(unsafe.Add(a, _consts[5]))
	bB = base.B2i32(I == C)
	if I == C {
		goto s
	}
	aI = I
t:
	*(*int64)(unsafe.Add(a, _consts[5])) = aI
	if bB == 0 {
		C = I
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = W
	X = W
p:
	b1 = *(*int64)(unsafe.Add(a, uint32(h)))
	if X == b1 {
		goto u
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(au)
	if au != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = X
w:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	Fn1703(m, b, q+8, 1088097, 1)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	if aw != 0 {
		goto x
	}
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
x:
	m.G0 = q + 16
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bF == 255 {
		goto y
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	w = Fn1864(m, 20)
	a = m.M
	if w != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = Fn449(m, aW, l1, 4)
	a = m.M
	if ab != 0 {
		i = ab
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = m.G0
	l = aY - 16
	m.G0 = l
	aZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	az = *(*int64)(unsafe.Add(a, _consts[4]))
	if az != 0 {
		P = az
		goto A
	}
	bK = *(*int64)(unsafe.Add(a, _consts[5]))
	y = bK
B:
	if y == -1 {
		goto C
	}
	a0 = 0
	O = y + 1
	E = *(*int64)(unsafe.Add(a, _consts[5]))
	a1 = base.B2i32(E == y)
	if E == y {
		goto D
	}
	aA = E
E:
	*(*int64)(unsafe.Add(a, _consts[5])) = aA
	if a1 == 0 {
		y = E
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = O
	P = O
A:
	bL = *(*int64)(unsafe.Add(a, uint32(d)))
	if P == bL {
		goto F
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(ac)
	if ac != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = P
H:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	Fn1703(m, b, l+8, 1088096, 1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	if ae != 0 {
		goto I
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
I:
	m.G0 = l + 16
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a5 == 255 {
		goto J
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b+8)))
	s = Fn1864(m, 20)
	a = m.M
	if s != 0 {
		goto K
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1598(m, 0, k+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = L
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == -1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z + 1
	goto l
M:
	i = r
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto M
N:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1598(m, 0, l+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aA = O
	goto E
F:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad == -1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad + 1
	goto H
J:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	a6 = m.G0
	n = a6 - 16
	m.G0 = n
	a7 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = *(*int32)(unsafe.Add(a, uint32(a7)))
	aB = *(*int64)(unsafe.Add(a, _consts[4]))
	if aB != 0 {
		R = aB
		goto O
	}
	bO = *(*int64)(unsafe.Add(a, _consts[5]))
	z = bO
P:
	if z == -1 {
		goto Q
	}
	a8 = 0
	Q = z + 1
	F = *(*int64)(unsafe.Add(a, _consts[5]))
	a9 = base.B2i32(F == z)
	if F == z {
		goto R
	}
	aC = F
S:
	*(*int64)(unsafe.Add(a, _consts[5])) = aC
	if a9 == 0 {
		z = F
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = Q
	R = Q
O:
	bP = *(*int64)(unsafe.Add(a, uint32(e)))
	if R == bP {
		goto T
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(ah)
	if ah != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = R
V:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b, n+8, 1088079, 1)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	if aj != 0 {
		goto W
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
W:
	m.G0 = n + 16
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bd == 255 {
		goto X
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b+8)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto Y
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	i = s
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto Z
aa:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aC = Q
	goto S
T:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai == -1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai + 1
	goto V
X:
	if J == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	ak = Fn448(m, be, j)
	a = m.M
	if ak != 0 {
		i = ak
		goto a
	}
	if J == 1 {
		goto c
	}
	K = af + 4
	al = J<<2 + -4
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = m.G0
	o = bg - 16
	m.G0 = o
	bh = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	aD = *(*int64)(unsafe.Add(a, _consts[4]))
	if aD != 0 {
		T = aD
		goto ac
	}
	bS = *(*int64)(unsafe.Add(a, _consts[5]))
	A = bS
ad:
	if A == -1 {
		goto ae
	}
	bi = 0
	S = A + 1
	G = *(*int64)(unsafe.Add(a, _consts[5]))
	bj = base.B2i32(G == A)
	if G == A {
		goto af
	}
	aE = G
ag:
	*(*int64)(unsafe.Add(a, _consts[5])) = aE
	if bj == 0 {
		A = G
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = S
	T = S
ac:
	bT = *(*int64)(unsafe.Add(a, uint32(f)))
	if T == bT {
		goto ah
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(am)
	if am != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = T
aj:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b, o+8, 1088081, 1)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ao
	if ao != 0 {
		goto ak
	}
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
ak:
	m.G0 = o + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bn == 255 {
		goto al
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b+8)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto am
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	i = t
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto an
c:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = m.G0
	p = bq - 16
	m.G0 = p
	br = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	aF = *(*int64)(unsafe.Add(a, _consts[4]))
	if aF != 0 {
		V = aF
		goto ao
	}
	bW = *(*int64)(unsafe.Add(a, _consts[5]))
	B = bW
ap:
	if B == -1 {
		goto aq
	}
	bs = 0
	U = B + 1
	H = *(*int64)(unsafe.Add(a, _consts[5]))
	bt = base.B2i32(H == B)
	if H == B {
		goto ar
	}
	aG = H
as:
	*(*int64)(unsafe.Add(a, _consts[5])) = aG
	if bt == 0 {
		B = H
		goto ap
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = U
	V = U
ao:
	bX = *(*int64)(unsafe.Add(a, uint32(g)))
	if V == bX {
		goto at
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(ar)
	if ar != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = V
av:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b, p+8, 1088097, 1)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	if at != 0 {
		goto aw
	}
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bw)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
aw:
	m.G0 = p + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bx != 255 {
		goto ax
	}
	i = 0
	goto a
ay:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aE = S
	goto ag
ah:
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if an == -1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an + 1
	goto aj
al:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	ap = Fn448(m, bo, j)
	a = m.M
	if ap != 0 {
		i = ap
		goto a
	}
	aq = al + -4
	if aq != 0 {
		K = K + 4
		al = aq
		goto ab
	}
	goto c
az:
	i = u
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto az
aA:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aG = U
	goto as
at:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if as == -1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as + 1
	goto av
ax:
	bY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b+8)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto aB
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	i = v
	goto a
aB:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto aC
aD:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aI = W
	goto t
u:
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if av == -1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = av + 1
	goto w
y:
	i = 0
	goto a
aE:
	i = w
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto aE
}
func Fn908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, hB, b, am, ds, C, p, hC, bn, dt, du, bo, hD, dv, dw, dx int32
	var N, hE, hF, q, hG, hH, dy, an, dz, dA, dB, e, dC, bp, hI, r int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, hJ, dM, dN, O, hK, dO, dP int32
	var bq, hL, D, ao, E, ap, P, br, bs, bt, bu, bv, hM, dQ, hN, F int32
	var w, dR, Q, dS, dT, bw, R, hO, dU, bx, dV, by, bz, hP, hQ, dW int32
	var hR, hS, aq, hT, x, bA, dX, hU, dY, bB, hV, hW, hX, hY, hZ, bC int32
	var dZ, h0, h1, d0, S, bD, d1, d2, d3, h2, h3, h4, h5, ar, T, d4 int32
	var h6, bE, h7, bF, bG, bH, bI, as, bJ, bK, at, G, au, U, d5, bL int32
	var d6, d7, bM, d8, f, d9, V, ea, bN, eb, av, aw, ec, bO, ed, h8 int32
	var ee, bP, ef, h9, eg, eh, ei, bQ, ej, ek, bR, bS, el, ia, em, en int32
	var eo, ib, ic, id, ie, ig, ep, eq, er, es, et, eu, ev, bT, ih, ew int32
	var bU, ii, ex, ij, ik, bV, il, ey, bW, im, ez, bX, in, eA, bY, io int32
	var eB, ax, ay, az, aA, aB, bZ, aC, aD, eC, eD, eE, eF, eG, eH, W int32
	var eI, b0, b1, b2, aE, b3, b4, aF, aG, aH, aI, eJ, b5, eK, eL, b6 int32
	var eM, g, b7, X, eN, eO, aJ, aK, eP, b8, eQ, ip, eR, b9, eS, iq int32
	var eT, eU, eV, ca, eW, cb, cc, eX, ir, eY, eZ, is, it, iu, iv, iw int32
	var e0, e1, e2, e3, e4, e5, cd, ix, e6, ce, iy, e7, iz, iA, cf, iB int32
	var e8, cg, iC, e9, ch, iD, fa, ci, iE, fb, y, Y, z, aL, aM, aN int32
	var aO, iF, fc, iG, iH, h, aP, iI, H, iJ, fd, fe, cj, aQ, s, iK int32
	var ff, iL, iM, Z, aa, ab, ac, fg, fh, iN, fi, fj, ck, cl, cm, cn int32
	var co, cp, cq, iO, fk, iP, t, iQ, aR, iR, n, d, iS, iT, ad, ae int32
	var fl, fm, fn, cr, cs, ct, fo, iU, fp, fq, cu, cv, iV, fr, aS, fs int32
	var iW, ft, iX, aT, fu, i, aU, A, fv, cw, iY, cx, iZ, i0, aV, i1 int32
	var i2, aW, fw, j, aX, aY, fx, fy, i3, cy, cz, i4, i5, u, i6, cA int32
	var fz, aZ, cB, i7, cC, cD, cE, a0, i8, a1, cF, fA, cG, fB, cH, cI int32
	var fC, cJ, fD, fE, cK, fF, af, i9, fG, cL, fH, fI, cM, ja, fJ, fK int32
	var fL, fM, jb, fN, fO, fP, jc, fQ, jd, v, cN, c, cO, fR, a2, cP int32
	var fS, fT, fU, fV, a3, cQ, fW, a4, a5, cR, fX, cS, fY, fZ, ag, a6 int32
	var f0, I, f1, f2, ah, je, k, jf, f3, f4, jg, jh, ji, jj, f5, cT int32
	var jk, f6, cU, cV, f7, f8, cW, f9, ga, cX, gb, o, jl, J, gc, jm int32
	var gd, ge, jn, gf, gg, jo, gh, gi, jp, gj, gk, jq, gl, gm, cY, gn int32
	var gp, cZ, jr, gq, gr, gs, gt, js, gu, jt, a7, B, gv, c0, c1, gw int32
	var gx, c2, ju, gy, gz, jv, gA, gB, jw, K, jx, a8, jy, a9, c3, gC int32
	var c4, gD, c5, c6, gE, c7, gF, gG, c8, gH, ai, jz, gI, c9, gJ, gK int32
	var da, jA, gL, gM, gN, gO, jB, gP, gQ, gR, jC, jD, gS, ba, jE, gT int32
	var gU, jF, gV, jG, bb, L, db, gW, dc, gX, aj, jH, gY, jI, gZ, g0 int32
	var dd, jJ, g1, g2, jK, g3, g4, jL, g5, g6, de, g7, g8, df, jM, g9 int32
	var ha, dg, hb, hc, hd, he, hf, bc, dh, di, dj int32
	var jN, jO, hg, bd, hh, dk, hi, hj, hk, hl, jP, jQ, dl, jR, dm, ak int64
	var jS, hm, hn, be, jT, ho, bf, jU, dn, al, jV, hp, hq, bg, jW, hr int64
	var bh, jX, jY, jZ, j0, j1, j2, do, j3, hs, ht, bi, hu, j4, bj, j5 int64
	var hv, hw, bk, dp, j6, j7, j8, j9, ka, kb, kc, kd, dq, ke, hx, hy int64
	var bl, kf, kg, kh, dr, ki, hz, hA, bm int64
	l = 0
	hB = m.G0
	b = hB - 192
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == l {
		goto U
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn248(m, b+152, C)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hC == 0 {
		goto V
	}
	bn = C
	dt = am
W:
	du = *(*int32)(unsafe.Add(a, uint32(bn)))
	if du&7 != 0 {
		goto n
	}
	bo = du + -8
	hD = *(*int32)(unsafe.Add(a, uint32(bo)))
	dv = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	if dv != 0 {
		goto n
	}
	Fn244(m, b+152)
	a = m.M
n:
	dw = dt + -1
	if dw != 0 {
		bn = bn + 4
		dt = dw
		goto W
	}
	dx = 1
	if ds != 0 {
		hb = l0
		hc = dx
		hd = b
		he = C
		hf = p
		goto o
	}
	bc = l0
	dh = dx
	di = b
	dj = p
p:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh
	m.G0 = di + 192
	return
X:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1868(m, he)
	a = m.M
	bc = hb
	dh = hc
	di = hd
	dj = hf
	goto p
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cP != 0 {
		goto ab
	}
	fT = 1
	fU = fR
ac:
	j4 = *(*int64)(unsafe.Add(a, uint32(a2)))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a3 = Fn1865(m, 396)
	a = m.M
	if a3 == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = 4294967297
	cQ = Fn1865(m, 8)
	a = m.M
	if cQ == 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(cQ))) = 4294967297
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = fW
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cQ
	if fV == fW {
		goto d
	}
	a4 = a2
	a5 = a2 + 8
	bj = (j4 ^ -1) & -9187201950435737472
	cR = fV
r:
	if bj != 0 {
		ag = a4
		a6 = a5
		bk = bj
		goto ad
	}
	fX = a4
	cS = a5
ae:
	fY = cS + 8
	fZ = fX + -320
	j5 = *(*int64)(unsafe.Add(a, uint32(cS)))
	hv = -9187201950435737472
	hw = j5 & hv
	if hw == hv {
		fX = fZ
		cS = fY
		goto ae
	}
	ag = fZ
	a6 = fY
	bk = hw ^ -9187201950435737472
ad:
	f0 = -1
	I = cR + f0
	dp = (bk + -1) & bk
	f1 = ag + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bk)))>>3))*40
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+-40)))
	if f2 == f0 {
		goto af
	}
	ah = f1 + -36
	je = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = je
	j6 = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = j9
	k = Fn1865(m, 56)
	a = m.M
	if k == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	ka = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(k)+44)) = kd
	jf = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = jf
	f3 = k + 8
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f3
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = f4
	Fn268(m, c+84, c+152)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(c)+152))
	jh = Fn291(m, c+116)
	a = m.M
	Fn664(m, c, jh, jg, f4, f3)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(c)))
	if ji&1 != 0 {
		goto ag
	}
	jj = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = jj + 1
	if I != 0 {
		a4 = ag
		a5 = a6
		bj = dp
		cR = I
		goto r
	}
d:
	if fT == 0 {
		Fn1868(m, fU)
		a = m.M
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = jw
	kf = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = kf
	K = Fn1865(m, 56)
	a = m.M
	if K == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(K))) = 4294967297
	kg = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = kg
	jx = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = jx
	a8 = c + 48
	jy = m.G0
	a9 = jy - 16
	m.G0 = a9
	c3 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if c3 == 0 {
		goto s
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if gC == 0 {
		goto ah
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	kh = *(*int64)(unsafe.Add(a, uint32(c4)))
	gD = gC
	c5 = c4
	c6 = c4 + 8
	dr = (kh ^ -1) & -9187201950435737472
ai:
	if dr != 0 {
		c8 = c5
		gH = c6
		bm = dr
		goto aj
	}
	gE = c5
	c7 = c6
ak:
	gF = c7 + 8
	gG = gE + -320
	ki = *(*int64)(unsafe.Add(a, uint32(c7)))
	hz = -9187201950435737472
	hA = ki & hz
	if hA == hz {
		gE = gG
		c7 = gF
		goto ak
	}
	c8 = gG
	gH = gF
	bm = hA ^ -9187201950435737472
aj:
	ai = c8 + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bm)))>>3))*40
	jz = *(*int32)(unsafe.Add(a, uint32(ai+-40)))
	switch jz {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	Fn243(m, ai+-36)
	a = m.M
e:
	gQ = gD + -1
	if gQ != 0 {
		gD = gQ
		c5 = c8
		c6 = gH
		dr = (bm + -1) & bm
		goto ai
	}
ah:
	gR = c3 * 40
	if gR+c3 == -49 {
		goto s
	}
	jC = *(*int32)(unsafe.Add(a, uint32(a8)))
	Fn1867(m, jC-gR+-40)
	a = m.M
s:
	m.G0 = a9 + 16
	if p == 0 {
		goto t
	}
	jD = *(*int32)(unsafe.Add(a, uint32(p)))
	gS = jD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gS
	if gS != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ba == -1 {
		goto g
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gT = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = gT
	if gT != 0 {
		goto g
	}
	Fn1867(m, ba)
	a = m.M
g:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jF = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = jF + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV
	if gV != 0 {
		goto t
	}
	jG = m.G0
	bb = jG - 16
	m.G0 = bb
	L = *(*int32)(unsafe.Add(a, uint32(dy)))
	db = *(*int32)(unsafe.Add(a, uint32(L)+392))
	if db == 0 {
		goto u
	}
	gW = db
an:
	dc = base.I32_ctz(gW)
	gX = L + 8 + dc*12
	aj = gX + 4
	jH = *(*int32)(unsafe.Add(a, uint32(gX)))
	switch jH {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aj)))
	jI = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ
	if gZ != 0 {
		goto b
	}
	Fn251(m, aj)
	a = m.M
b:
	if dc == 31 {
		goto u
	}
	g4 = int32(-2) << (uint(dc) % 32) & db
	if g4 != 0 {
		gW = g4
		goto an
	}
u:
	if L == -1 {
		goto v
	}
	jL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g5 = jL + -1
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g5
	if g5 != 0 {
		goto v
	}
	Fn1867(m, L)
	a = m.M
v:
	m.G0 = bb + 16
t:
	g6 = K + 8
	de = cO
	g7 = am
aq:
	g8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if g8&7 != 0 {
		goto w
	}
	df = g8 + -8
	jM = *(*int32)(unsafe.Add(a, uint32(df)))
	g9 = jM + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = g9
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = df
	if g9 != 0 {
		goto w
	}
	Fn244(m, c+152)
	a = m.M
w:
	ha = g7 + -1
	if ha != 0 {
		de = de + 4
		g7 = ha
		goto aq
	}
	dg = 0
	if ds == dg {
		bc = cN
		dh = dg
		di = c
		dj = g6
		goto p
	}
	hb = cN
	hc = dg
	hd = c
	he = cO
	hf = g6
	goto o
U:
	fQ = 0
	jd = m.G0
	v = jd - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fQ
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fQ
	hu = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = hu | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = hu | base.I64_extend_i32_u(v+12)
	Fn92(m, 1048832, v+16, 1090008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if am == 1 {
		goto ar
	}
	N = *(*int32)(unsafe.Add(a, uint32(C)+4))
	switch N & 7 {
	default:
	case 1:
		goto as
	case 2, 3, 4:
		goto x
	}
	hE = *(*int32)(unsafe.Add(a, uint32(N)))
	switch hE {
	default:
	case 1:
		goto at
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto x
	}
	jO = *(*int64)(unsafe.Add(a, uint32(N)+8))
	bd = jO
y:
	dy = b + 24
	an = 0
	hh = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hh
	dk = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	dz = b + 152
	Fn770(m, b+32, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	Fn770(m, b+48, dz)
	a = m.M
	if bd < 1 {
		cN = l0
		c = b
		cO = C
		fR = l
		goto q
	}
	dA = b + 160
	dB = 4
	e = b + 112 | dB
	dC = b + 152 | dB
	hj = dk
	hk = 0
	dD = l
	dE = l
	dF = l
	dG = l
	dH = l
	dI = l
	dJ = l
au:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto av
	}
	dL = dK
aw:
	hJ = *(*int32)(unsafe.Add(a, uint32(dL+8)))
	if p != 0 {
		goto ax
	}
	dM = dK + 4
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	O = Fn1865(m, 56)
	a = m.M
	if O == 0 {
		goto az
	}
	hl = hk + 1
	hK = *(*int32)(unsafe.Add(a, uint32(dN)+392))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = hK
	dO = 8
	*(*int32)(unsafe.Add(a, uint32(O))) = dN + dO
	dP = 0
	jP = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jP
	jQ = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(O) | 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 7
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = dP
	dl = hj
	ao = O
	E = 1
	ap = dD
	P = dE
	br = dF
	bs = dG
	bt = dH
	bu = dI
	bv = dJ
z:
	if D == 0 {
		goto A
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == hM {
		goto aA
	}
	dQ = D + 4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dQ
	hN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hN + -1
	eC = D
	eD = ao
	eE = E
	eF = dQ
	eG = ap
	eH = P
aB:
	W = *(*int32)(unsafe.Add(a, uint32(eC)))
	eI = W + -8
	jU = *(*int64)(unsafe.Add(a, uint32(bq)))
	b0 = bq
	b1 = bq + dO
	dn = (jU ^ -1) & -9187201950435737472
	al = dl
	b2 = eG
	aE = eH
	b3 = hL
	b4 = br
	aF = bs
	aG = bt
	aH = bu
	aI = bv
aC:
	if dn != 0 {
		b6 = b0
		eM = b1
		bg = dn
		goto B
	}
	if b3 != 0 {
		goto aD
	}
	D = eF
	dl = al
	ao = eD
	E = eE
	ap = b2
	P = aE
	br = b4
	bs = aF
	bt = aG
	bu = aH
	bv = aI
	goto z
ar:
	bp = 1
	hI = m.G0
	r = hI - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bp
	hi = base.I64_extend_i32_u(bp) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = hi | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = hi | base.I64_extend_i32_u(r+12)
	Fn92(m, 1048832, r+16, 1090024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if hH != 0 {
		goto aE
	}
	hg = int64(-9223372036854775807 - 1)
aF:
	bd = hg
	goto y
x:
	hF = m.G0
	q = hF - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1095456
	hG = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(hG)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn1631(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	bd = base.I64_extend_i32_s(N >> 3)
	goto y
aE:
	hg = 9223372036854775807
	goto aF
av:
	dL = b + 20
	goto aw
ax:
	dM = dy
	goto ay
aG:
	a0 = b + 48
	i8 = m.G0
	a1 = i8 - 16
	m.G0 = a1
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cF == 0 {
		goto C
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if fA == 0 {
		goto aH
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a0)))
	j2 = *(*int64)(unsafe.Add(a, uint32(cG)))
	fB = fA
	cH = cG
	cI = cG + 8
	do = (j2 ^ -1) & -9187201950435737472
aI:
	if do != 0 {
		cK = cH
		fF = cI
		bi = do
		goto aJ
	}
	fC = cH
	cJ = cI
aK:
	fD = cJ + 8
	fE = fC + -320
	j3 = *(*int64)(unsafe.Add(a, uint32(cJ)))
	hs = -9187201950435737472
	ht = j3 & hs
	if ht == hs {
		fC = fE
		cJ = fD
		goto aK
	}
	cK = fE
	fF = fD
	bi = ht ^ -9187201950435737472
aJ:
	af = cK + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bi)))>>3))*40
	i9 = *(*int32)(unsafe.Add(a, uint32(af+-40)))
	switch i9 {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	Fn243(m, af+-36)
	a = m.M
f:
	fO = fB + -1
	if fO != 0 {
		fB = fO
		cH = cK
		cI = fF
		do = (bi + -1) & bi
		goto aI
	}
aH:
	fP = cF * 40
	if fP+cF == -49 {
		goto C
	}
	jc = *(*int32)(unsafe.Add(a, uint32(a0)))
	Fn1867(m, jc-fP+-40)
	a = m.M
C:
	m.G0 = a1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	if hl == bd {
		cN = l0
		c = b
		cO = C
		fR = U
		goto q
	}
	hj = ak
	hk = hl
	dD = bI
	dE = as
	dF = bK
	dG = at
	dH = G
	dI = au
	dJ = U
	goto au
a:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if E == 0 {
		d1 = E
		d2 = ap
		d3 = P
		goto D
	}
	F = ao
	w = E
	dR = P
aN:
	Q = w << 3
	dS = F + Q
	dT = dS + -4
	bw = *(*int32)(unsafe.Add(a, uint32(dT)))
	if bw == 0 {
		goto aO
	}
	R = base.I32_ctz(bw)
	*(*int32)(unsafe.Add(a, uint32(dT))) = bw & base.I32_rotl(int32(-2), R)
	hO = *(*int32)(unsafe.Add(a, uint32(dS+-8)))
	dU = hO + R*12
	bx = dU + 4
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if dV == 2 {
		goto aP
	}
	switch dV {
	default:
	case 1:
		goto aQ
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h0 + -1
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eC = bx
	eD = F
	eE = w
	eF = h1
	eG = Q
	eH = R
	goto aB
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto A
D:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h2 != 0 {
		h3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
		Fn1868(m, h3)
		a = m.M
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jR = *(*int64)(unsafe.Add(a, uint32(ar)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d4 = 1
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h6 != 0 {
		goto aR
	}
	bE = T
aS:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(bE) <= uint32(h7) {
		goto aT
	}
	Fn296(m, b+8, b+32, bE, b, 1)
	a = m.M
aT:
	bF = ar
	bG = ar + 8
	dm = (jR ^ -1) & -9187201950435737472
	ak = dl
	bH = d1
	bI = d2
	as = d3
	bJ = T
	bK = br
	at = bs
	G = bt
	au = bu
	U = bv
aU:
	if dm != 0 {
		bM = bF
		d8 = bG
		be = dm
		goto aV
	}
	if bJ == 0 {
		goto aG
	}
	d5 = bF
	bL = bG
aW:
	d6 = bL + 8
	d7 = d5 + -320
	jS = *(*int64)(unsafe.Add(a, uint32(bL)))
	hm = -9187201950435737472
	hn = jS & hm
	if hn == hm {
		d5 = d7
		bL = d6
		goto aW
	}
	bM = d7
	d8 = d6
	be = hn ^ -9187201950435737472
aV:
	f = bM + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(be)))>>3))*40
	d9 = *(*int32)(unsafe.Add(a, uint32(f+-40)))
	switch d9 {
	default:
	case 1:
		goto aX
	case 2:
		goto aY
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+-32)))
	if V == 0 {
		ho = ak
		ep = bH
		eq = bI
		er = as
		es = at
		et = G
		eu = au
		ev = U
		goto aZ
	}
	ea = f + -28
	if V == 1 {
		ej = 0
		ek = G
		goto a0
	}
	bN = V & 1
	eb = 0
	av = ea
	aw = dA
	ec = eb
a1:
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	if bO&7 != 0 {
		goto a2
	}
	ed = bO + -8
	h8 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	if ee == 0 {
		goto a
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(aw+-4))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if bP&7 != 0 {
		goto a3
	}
	ef = bP + -8
	h9 = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = h9 + 1
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	if eg == 0 {
		goto a
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP
	eh = 8
	ei = aw + eh
	bQ = ec + -2
	if eb-V&-2 != bQ {
		av = av + eh
		aw = ei
		ec = bQ
		goto a1
	}
	if bN == 0 {
		en = ei
		eo = bN
		goto a4
	}
	ej = 0 - bQ
	ek = bN
a0:
	bR = ej << 2
	bS = *(*int32)(unsafe.Add(a, uint32(ea+bR)))
	if bS&7 != 0 {
		goto a5
	}
	el = bS + -8
	ia = *(*int32)(unsafe.Add(a, uint32(el)))
	em = ia + 1
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	if em == 0 {
		goto a
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(dC+bR))) = bS
	en = bR
	eo = ek
a4:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+168))
	id = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ho = jT
	ep = id
	eq = en
	er = ig
	es = ic
	et = eo
	eu = ie
	ev = ib
aZ:
	bf = ho
	ax = ep
	ay = eq
	az = er
	aA = V
	aB = es
	bZ = et
	aC = eu
	aD = ev
E:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d9
	Fn770(m, b+32, b+152)
	a = m.M
	bF = bM
	bG = d8
	dm = (be + -1) & be
	ak = bf
	bH = ax
	bI = ay
	as = az
	bJ = bJ + -1
	bK = aA
	at = aB
	G = bZ
	au = aC
	U = aD
	goto aU
a6:
	d1 = S
	d2 = Q
	d3 = bD
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	if S != 0 {
		F = d0
		w = S
		dR = bD
		goto aN
	}
	goto a6
aP:
	dW = *(*int32)(unsafe.Add(a, uint32(bx)))
	hR = *(*int32)(unsafe.Add(a, uint32(dW)+392))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w != hS {
		bC = F
		goto G
	}
	aq = b + 84
	hT = m.G0
	x = hT - 16
	m.G0 = x
	bA = 4
	dX = *(*int32)(unsafe.Add(a, uint32(aq)))
	hU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dY = dX << 1
	if uint32(bA) < uint32(dY) {
		goto a7
	}
	bB = bA
a8:
	Fn433(m, x+bA, dX, hU, bB, 4, 8)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if hV != 1 {
		goto a9
	}
	hW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn27(m, hW, hX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	hP = *(*int32)(unsafe.Add(a, uint32(by)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(by)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz + hQ<<2
	D = bz
	ao = F
	E = w
	ap = Q
	P = R
	goto z
aO:
	d0 = F
	S = w + -1
	bD = dR
	goto F
G:
	dZ = bC + Q
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = hR
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dW + 8
	d0 = bC
	S = w + 1
	bD = R
	goto F
ba:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bC = hZ
	goto G
a7:
	bB = dY
	goto a8
a9:
	hY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = hY
	m.G0 = x + 16
	goto ba
aR:
	bE = int32(uint32(T)>>(uint(d4)%32)) + T&d4
	goto aS
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(f+-36)))
	ii = *(*int32)(unsafe.Add(a, uint32(bU)))
	ex = ii + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ex
	if ex == 0 {
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	ik = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	bV = *(*int32)(unsafe.Add(a, uint32(f+-32)))
	il = *(*int32)(unsafe.Add(a, uint32(bV)))
	ey = il + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ey
	if ey == 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f+-28)))
	im = *(*int32)(unsafe.Add(a, uint32(bW)))
	ez = im + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ez
	if ez == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f+-24)))
	in = *(*int32)(unsafe.Add(a, uint32(bX)))
	eA = in + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eA
	if eA == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f+-20)))
	io = *(*int32)(unsafe.Add(a, uint32(bY)))
	eB = io + 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = eB
	if eB == 0 {
		goto a
	}
	bf = ak
	ax = bY
	ay = bU
	az = bW
	aA = bV
	aB = ik
	bZ = G
	aC = bX
	aD = ij
	goto E
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(f+-36)))
	ih = *(*int32)(unsafe.Add(a, uint32(bT)))
	ew = ih + 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ew
	if ew == 0 {
		goto a
	}
	bf = ak
	ax = bH
	ay = bT
	az = as
	aA = bK
	aB = at
	bZ = G
	aC = au
	aD = U
	goto E
B:
	g = b6 + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bg)))>>3))*40
	b7 = *(*int32)(unsafe.Add(a, uint32(g+-40)))
	switch b7 {
	default:
	case 1:
		goto bb
	case 2:
		goto bc
	}
	X = *(*int32)(unsafe.Add(a, uint32(g+-32)))
	if X == 0 {
		hr = al
		e0 = b2
		e1 = aE
		e2 = aF
		e3 = aG
		e4 = aH
		e5 = aI
		goto bd
	}
	eN = g + -28
	if X == 1 {
		eW = 0
		goto be
	}
	eO = 0
	aJ = eN
	aK = dA
	eP = eO
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b8&7 != 0 {
		goto bg
	}
	eQ = b8 + -8
	ip = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = ip + 1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	if eR == 0 {
		goto a
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(aK+-4))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if b9&7 != 0 {
		goto bh
	}
	eS = b9 + -8
	iq = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = iq + 1
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	if eT == 0 {
		goto a
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9
	eU = 8
	eV = aK + eU
	ca = eP + -2
	if eO-X&-2 != ca {
		aJ = aJ + eU
		aK = eV
		eP = ca
		goto bf
	}
	if X&1 == 0 {
		eZ = eV
		goto bi
	}
	eW = 0 - ca
be:
	cb = eW << 2
	cc = *(*int32)(unsafe.Add(a, uint32(eN+cb)))
	if cc&7 != 0 {
		goto bj
	}
	eX = cc + -8
	ir = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = ir + 1
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	if eY == 0 {
		goto a
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(dC+cb))) = cc
	eZ = cb
bi:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	is = *(*int32)(unsafe.Add(a, uint32(b)+172))
	it = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hr = jW
	e0 = eZ
	e1 = iw
	e2 = is
	e3 = it
	e4 = iv
	e5 = iu
bd:
	bh = hr
	y = e0
	Y = e1
	z = X
	aL = e2
	aM = e3
	aN = e4
	aO = e5
H:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	if W&7 != 0 {
		goto bk
	}
	iF = *(*int32)(unsafe.Add(a, uint32(eI)))
	fc = iF + 1
	*(*int32)(unsafe.Add(a, uint32(eI))) = fc
	if fc == 0 {
		goto a
	}
bk:
	switch b7 {
	default:
	case 1:
		goto bl
	case 2:
		goto I
	}
	if uint32(z) <= 5 {
		aR = z
		goto J
	}
bm:
	h = b + 112
	aP = 0
	iI = m.G0
	H = iI - 272
	m.G0 = H
	iJ = *(*int32)(unsafe.Add(a, uint32(h)))
	switch iJ {
	default:
	case 1:
		goto bn
	case 2:
		goto K
	}
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(H)+264)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+268)) = fe
	cj = fe << 2
	if cj == fd {
		goto bo
	}
	base.MemoryCopy(m, H+8, b+124, cj)
bo:
	aQ = Fn1864(m, 272)
	a = m.M
	if aQ != 0 {
		goto bp
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	eJ = b0
	b5 = b1
bq:
	eK = b5 + 8
	eL = eJ + -320
	jV = *(*int64)(unsafe.Add(a, uint32(b5)))
	hp = -9187201950435737472
	hq = jV & hp
	if hq == hp {
		eJ = eL
		b5 = eK
		goto bq
	}
	b6 = eL
	eM = eK
	bg = hq ^ -9187201950435737472
	goto B
bc:
	ce = *(*int32)(unsafe.Add(a, uint32(g+-36)))
	iy = *(*int32)(unsafe.Add(a, uint32(ce)))
	e7 = iy + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = e7
	if e7 == 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	iA = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	cf = *(*int32)(unsafe.Add(a, uint32(g+-32)))
	iB = *(*int32)(unsafe.Add(a, uint32(cf)))
	e8 = iB + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = e8
	if e8 == 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g+-28)))
	iC = *(*int32)(unsafe.Add(a, uint32(cg)))
	e9 = iC + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = e9
	if e9 == 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g+-24)))
	iD = *(*int32)(unsafe.Add(a, uint32(ch)))
	fa = iD + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fa
	if fa == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g+-20)))
	iE = *(*int32)(unsafe.Add(a, uint32(ci)))
	fb = iE + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = fb
	if fb == 0 {
		goto a
	}
	bh = al
	y = ce
	Y = cg
	z = cf
	aL = iz
	aM = iA
	aN = ch
	aO = ci
	goto H
bb:
	cd = *(*int32)(unsafe.Add(a, uint32(g+-36)))
	ix = *(*int32)(unsafe.Add(a, uint32(cd)))
	e6 = ix + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = e6
	if e6 != 0 {
		bh = al
		y = cd
		Y = aE
		z = b4
		aL = aF
		aM = aG
		aN = aH
		aO = aI
		goto H
	}
	goto a
h:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j1
	Fn770(m, b+64, b+152)
	a = m.M
	b0 = b6
	b1 = eM
	dn = (bg + -1) & bg
	al = bh
	b2 = cC
	aE = cD
	b3 = b3 + -1
	b4 = cE
	aF = aL
	aG = aM
	aH = aN
	aI = aO
	goto aC
i:
	*(*int32)(unsafe.Add(a, uint32(i+aZ<<2))) = W
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+260))
	*(*int32)(unsafe.Add(a, uint32(i)+260)) = i7 + 1
	cC = aZ
	cD = cB
	cE = z
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(i)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+260)) = cA
	aZ = cA
	cB = fz
	goto i
br:
	i5 = m.G0
	u = i5 - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1092716
	i6 = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(i6)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn1631(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(cx)+264))
	if iZ != 0 {
		goto j
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cx)+268))
	if i0 != 64 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cx
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)+264))
	i2 = *(*int32)(unsafe.Add(a, uint32(aV)+268))
	if i1 == i2 {
		goto j
	}
	aW = Fn1864(m, 272)
	a = m.M
	if aW == 0 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(aW)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aW
	Fn750(m, e, 1, aV)
	a = m.M
j:
	fw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fw == -1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fw + 1
	j = Fn746(m, e+16)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(j)+260))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+256))
	if aY != 0 {
		goto bu
	}
	if aX == 64 {
		goto bv
	}
bu:
	if aY == aX {
		goto bw
	}
	if aX != 64 {
		cz = aX
		goto M
	}
	if aY != 64 {
		goto bx
	}
	cy = 0
by:
	*(*int32)(unsafe.Add(a, uint32(j)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+260)) = cy
	cz = cy
M:
	*(*int32)(unsafe.Add(a, uint32(j+cz<<2))) = W
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+260))
	*(*int32)(unsafe.Add(a, uint32(j)+260)) = i4 + 1
	cC = y
	cD = Y
	cE = z
	goto h
k:
	iR = m.G0
	n = iR - 528
	m.G0 = n
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	iS = *(*int32)(unsafe.Add(a, uint32(d)))
	if iS != 1 {
		goto bz
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iT != 1 {
		goto bA
	}
	fu = d
bB:
	m.G0 = n + 528
	i = fu + 8
	aU = *(*int32)(unsafe.Add(a, uint32(i)+260))
	A = *(*int32)(unsafe.Add(a, uint32(i)+256))
	if A != 0 {
		goto bC
	}
	if aU == 64 {
		goto br
	}
bC:
	if A == aU {
		goto bD
	}
	if aU != 64 {
		aZ = aU
		cB = A
		goto i
	}
	if A == 64 {
		cA = 0
		fz = A
		goto L
	}
	fv = A << 2
	cw = 256 - fv
	if cw == 0 {
		goto bE
	}
	base.MemoryCopy(m, i, i+fv, cw)
bE:
	iY = *(*int32)(unsafe.Add(a, uint32(i)+256))
	cA = 64 - iY
	fz = cw
	goto L
J:
	*(*int32)(unsafe.Add(a, uint32(b+124+aR<<2))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR + 1
	cC = y
	cD = Y
	cE = aR
	goto h
bl:
	iG = *(*int32)(unsafe.Add(a, uint32(y)+264))
	if iG != 0 {
		goto k
	}
	iH = *(*int32)(unsafe.Add(a, uint32(y)+268))
	if iH != 64 {
		goto k
	}
	goto bm
bF:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch iO {
	default:
	case 1:
		goto k
	case 2:
		goto I
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(fk) < 6 {
		aR = fk
		goto J
	}
	iP = m.G0
	t = iP - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 77
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1092156
	iQ = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(iQ)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 1092196
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 12
	Fn1631(m, t+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = H + 272
	goto bF
l:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cq
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	goto K
bK:
	fh = iM - iL
	*(*int64)(unsafe.Add(a, uint32(ac)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = 4294967297
	iN = *(*int32)(unsafe.Add(a, uint32(s)))
	fi = iN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	fj = 2
	if fi != 0 {
		ck = s
		cl = Z
		cm = fj
		cn = fh
		co = aa
		cp = ab
		cq = ac
		goto l
	}
	Fn245(m, b+116)
	a = m.M
	ck = s
	cl = Z
	cm = fj
	cn = fh
	co = aa
	cp = ab
	cq = ac
	goto l
bp:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 4294967297
	fg = 8
	base.MemoryCopy(m, aQ+fg, H+fg, int32(264))
	ck = cj
	cl = aQ
	cm = 1
	cn = aP
	co = aP
	cp = aP
	cq = aP
	goto l
bn:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(s)))
	ff = iK + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ff
	if ff == 0 {
		goto bJ
	}
	iL = *(*int32)(unsafe.Add(a, uint32(s)+264))
	iM = *(*int32)(unsafe.Add(a, uint32(s)+268))
	Z = Fn1864(m, 272)
	a = m.M
	if Z == 0 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(Z)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967297
	aa = Fn1864(m, 20)
	a = m.M
	if aa == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4294967297
	ab = Fn1864(m, 272)
	a = m.M
	if ab == 0 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(ab)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = 4294967297
	ac = Fn1864(m, 272)
	a = m.M
	if ac != 0 {
		goto bK
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn34(m, 4, 272)
	a = m.M
	goto N
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	fu = aT
	goto bB
bA:
	aS = Fn1864(m, 272)
	a = m.M
	if aS == 0 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(aS))) = 4294967297
	fs = 8
	base.MemoryCopy(m, aS+fs, d+fs, int32(264))
	iW = *(*int32)(unsafe.Add(a, uint32(d)))
	ft = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iW + ft
	iX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iX + ft
	aT = aS
	goto m
bz:
	ad = Fn1864(m, 272)
	a = m.M
	if ad == 0 {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(ad))) = 4294967297
	ae = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(n)+524)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+520)) = ae
	fl = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if uint32(fl) <= uint32(ae) {
		goto bN
	}
	fm = ae << 2
	fn = ae
	cr = n + 264 + fm
	cs = fm + d + 8
bO:
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct&7 != 0 {
		goto bP
	}
	fo = ct + -8
	iU = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = iU + 1
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	if fp == 0 {
		goto N
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct
	fq = 4
	cu = fn + 1
	*(*int32)(unsafe.Add(a, uint32(n)+524)) = cu
	if fl != cu {
		fn = cu
		cr = cr + fq
		cs = cs + fq
		goto bO
	}
bN:
	cv = 264
	base.MemoryCopy(m, n, n+cv, cv)
	base.MemoryCopy(m, ad+8, n, cv)
	iV = *(*int32)(unsafe.Add(a, uint32(d)))
	fr = iV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fr
	if fr != 0 {
		aT = ad
		goto m
	}
	Fn245(m, e)
	a = m.M
	aT = ad
	goto m
bD:
	*(*int64)(unsafe.Add(a, uint32(i)+256)) = 0
	aZ = 0
	cB = A
	goto i
bs:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn130(m, 1093012, 22, 1094044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	*(*int64)(unsafe.Add(a, uint32(j)+256)) = 0
	cz = 0
	goto M
bx:
	fx = aY << 2
	fy = 256 - fx
	if fy == 0 {
		goto bQ
	}
	base.MemoryCopy(m, j, j+fx, fy)
bQ:
	i3 = *(*int32)(unsafe.Add(a, uint32(j)+256))
	cy = 64 - i3
	goto by
bv:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	fL = af + -36
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	jb = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = jb + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	if fN != 0 {
		goto f
	}
	Fn245(m, fL)
	a = m.M
	goto f
aL:
	fG = *(*int32)(unsafe.Add(a, uint32(af+-32)))
	if fG == 0 {
		goto f
	}
	cL = af + -28
	fH = fG
bR:
	fI = *(*int32)(unsafe.Add(a, uint32(cL)))
	if fI&7 != 0 {
		goto O
	}
	cM = fI + -8
	ja = *(*int32)(unsafe.Add(a, uint32(cM)))
	fJ = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = fJ
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cM
	if fJ != 0 {
		goto O
	}
	Fn244(m, a1+12)
	a = m.M
O:
	fK = fH + -1
	if fK != 0 {
		cL = cL + 4
		fH = fK
		goto bR
	}
	goto f
ab:
	fS = cP * 40
	fT = base.B2i32(fS+cP == -49)
	fU = a2 - fS + -40
	goto ac
af:
	if I == 0 {
		goto d
	}
	cU = ag
	cV = a6
	dq = dp
	f7 = I
bS:
	if dq != 0 {
		cX = cU
		gb = cV
		bl = dq
		goto bT
	}
	f8 = cU
	cW = cV
bU:
	f9 = cW + 8
	ga = f8 + -320
	ke = *(*int64)(unsafe.Add(a, uint32(cW)))
	hx = -9187201950435737472
	hy = ke & hx
	if hy == hx {
		f8 = ga
		cW = f9
		goto bU
	}
	cX = ga
	gb = f9
	bl = hy ^ -9187201950435737472
bT:
	o = cX + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bl)))>>3))*40
	jl = *(*int32)(unsafe.Add(a, uint32(o+-40)))
	switch jl {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
	J = o + -36
	gc = *(*int32)(unsafe.Add(a, uint32(J)))
	jm = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = jm + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	if gd != 0 {
		goto bX
	}
	Fn245(m, J)
	a = m.M
bX:
	ge = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = jn + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	if gf != 0 {
		goto bY
	}
	Fn245(m, o+-32)
	a = m.M
bY:
	gg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = jo + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	if gh != 0 {
		goto bZ
	}
	Fn338(m, o+-28)
	a = m.M
bZ:
	gi = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = jp + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	if gj != 0 {
		goto b0
	}
	Fn245(m, o+-24)
	a = m.M
b0:
	gk = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = jq + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	if gl != 0 {
		goto c
	}
	Fn245(m, o+-20)
	a = m.M
c:
	gB = f7 + -1
	if gB != 0 {
		cU = cX
		cV = gb
		dq = (bl + -1) & bl
		f7 = gB
		goto bS
	}
	goto d
ag:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f5&7 != 0 {
		goto P
	}
	cT = f5 + -8
	jk = *(*int32)(unsafe.Add(a, uint32(cT)))
	f6 = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = f6
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cT
	if f6 != 0 {
		goto P
	}
	Fn244(m, c+152)
	a = m.M
P:
	if I != 0 {
		a4 = ag
		a5 = a6
		bj = dp
		cR = I
		goto r
	}
	goto d
bW:
	gs = o + -36
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	js = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = js + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	if gu != 0 {
		goto c
	}
	jt = m.G0
	a7 = jt - 16
	m.G0 = a7
	B = *(*int32)(unsafe.Add(a, uint32(gs)))
	gv = *(*int32)(unsafe.Add(a, uint32(B)+268))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+264))
	if gv == c0 {
		goto b1
	}
	c1 = B + c0<<2 + 8
	gw = gv - c0
b2:
	gx = *(*int32)(unsafe.Add(a, uint32(c1)))
	if gx&7 != 0 {
		goto Q
	}
	c2 = gx + -8
	ju = *(*int32)(unsafe.Add(a, uint32(c2)))
	gy = ju + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = gy
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = c2
	if gy != 0 {
		goto Q
	}
	Fn244(m, a7+12)
	a = m.M
Q:
	gz = gw + -1
	if gz != 0 {
		c1 = c1 + 4
		gw = gz
		goto b2
	}
b1:
	if B == -1 {
		goto R
	}
	jv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gA = jv + -1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = gA
	if gA != 0 {
		goto R
	}
	Fn1867(m, B)
	a = m.M
R:
	m.G0 = a7 + 16
	goto c
bV:
	gm = *(*int32)(unsafe.Add(a, uint32(o+-32)))
	if gm == 0 {
		goto c
	}
	cY = o + -28
	gn = gm
b3:
	gp = *(*int32)(unsafe.Add(a, uint32(cY)))
	if gp&7 != 0 {
		goto S
	}
	cZ = gp + -8
	jr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	gq = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gq
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cZ
	if gq != 0 {
		goto S
	}
	Fn244(m, c+152)
	a = m.M
S:
	gr = gn + -1
	if gr != 0 {
		cY = cY + 4
		gn = gr
		goto b3
	}
	goto c
am:
	gN = ai + -36
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	jB = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = jB + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	if gP != 0 {
		goto e
	}
	Fn245(m, gN)
	a = m.M
	goto e
al:
	gI = *(*int32)(unsafe.Add(a, uint32(ai+-32)))
	if gI == 0 {
		goto e
	}
	c9 = ai + -28
	gJ = gI
b4:
	gK = *(*int32)(unsafe.Add(a, uint32(c9)))
	if gK&7 != 0 {
		goto T
	}
	da = gK + -8
	jA = *(*int32)(unsafe.Add(a, uint32(da)))
	gL = jA + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = gL
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = da
	if gL != 0 {
		goto T
	}
	Fn244(m, a9+12)
	a = m.M
T:
	gM = gJ + -1
	if gM != 0 {
		c9 = c9 + 4
		gJ = gM
		goto b4
	}
	goto e
ap:
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	jK = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = jK + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = g3
	if g3 != 0 {
		goto b
	}
	Fn294(m, aj)
	a = m.M
	goto b
ao:
	g0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if g0&7 != 0 {
		goto b
	}
	dd = g0 + -8
	jJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	g1 = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = g1
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dd
	if g1 != 0 {
		goto b
	}
	Fn244(m, bb+12)
	a = m.M
	goto b
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bm, i, t, al, am, an, ao, ap, n, aq, ar, as, u, v, d, at int32
	var au, o, G, b, av, w, bn, aw, H, I, ax, bo, ay, az, aA, J int32
	var K, aB, bp, aC, aD, f, aE, L, aF, N, O, aG, g, aH, aI, h int32
	var aJ, aK, bq, aL, aM, br, aN, aO, aP, bs, aQ, bt, aR, aS, bu, aT int32
	var bv, aU, p, aV, aW, aX, P, aY, aZ, x, Q, R, S, a0, T, q int32
	var y, bw, U, a1, c, e, z, j, a2, a3, V, bx, a4, W, X, a5 int32
	var A, k, B, C, by, Y, Z, bz, r, aa, D, a6, a7, l, a8, a9 int32
	var ab, ac, bA, ad, ae, bB, s, ba, af, ag, ah, E, ai, bb, bc, aj int32
	var bd, be, bf, ak, F, bg, bh int32
	var bi, bj, bk, bl, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO int64
	_ = bx
	bm = m.G0
	i = bm - 336
	m.G0 = i
	bi = 4611686018427387904
	bj = base.I64_extend_i32_u(l1)
	bk = base.I64_div_u_s(bi, bj)
	if uint32(l1) < 4097 {
		goto i
	}
	t = 1
	al = base.I32_clz(l1|t) ^ 31
	am = al - int32(uint32(al)>>(uint(t)%32))
	n = int32(uint32(int32(int64(t<<(uint(am)%32))+int64(int32(uint32(l1)>>(uint(am)%32))))) >> (uint(t) % 32))
j:
	bl = bk + base.I64_extend_i32_u(base.B2i32(bk*bj != bi))
	aq = l0 + -32
	ar = l0 + 32
	as = 0
	u = as
	v = 1
	d = as
k:
	at = 0
	au = base.B2i32(uint32(d) < uint32(l1))
	if au == at {
		R = at
		S = 1
		goto l
	}
	o = d << 5
	G = l0 + o
	b = l1 - d
	if uint32(b) < uint32(n) {
		goto c
	}
	if 2 <= uint32(b) {
		goto m
	}
	p = b
a:
	aV = 1
	x = p<<(uint(aV)%32) | aV
d:
	Q = 1
	R = base.I32_wrap_i64(base.I64_clz(bl*base.I64_extend_i32_u(int32(uint32(x)>>(uint(Q)%32))+d<<(uint(Q)%32)) ^ (base.I64_extend_i32_u(d-int32(uint32(v)>>(uint(Q)%32)))+base.I64_extend_i32_u(d))*bl))
	S = x
l:
	if uint32(u) < 2 {
		be = u
		bf = v
		goto e
	}
	a0 = d << 5
	T = u
	q = v
n:
	y = T + -1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i+270+y))))
	if uint32(bw) < uint32(R) {
		be = T
		bf = q
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(i+4+y<<2)))
	a1 = 1
	c = int32(uint32(U) >> (uint(a1) % 32))
	e = int32(uint32(q) >> (uint(a1) % 32))
	z = c + e
	if uint32(l3) < uint32(z) {
		goto o
	}
	if (U|q)&1 == 0 {
		goto p
	}
o:
	j = l0 + (d-z)<<5
	if U&1 == 0 {
		goto q
	}
r:
	if q&1 != 0 {
		goto s
	}
	a3 = 1
	Fn1144(m, j+c<<5, e, l2, l3, base.I32_clz(e|a3)<<(uint(a3)%32)^62, 0)
	a = m.M
s:
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(e) {
		goto t
	}
	V = e
u:
	if uint32(l3) < uint32(V) {
		goto b
	}
	bx = base.B2i32(uint32(e) < uint32(c))
	a4 = 5
	W = j + c<<(uint(a4)%32)
	X = V << (uint(a4) % 32)
	if X == 0 {
		goto v
	}
	if uint32(e) < uint32(c) {
		goto w
	}
	a5 = j
x:
	base.MemoryCopy(m, l2, a5, X)
v:
	A = l2 + X
	if uint32(e) < uint32(c) {
		goto y
	}
	k = j
	B = W
	C = l2
z:
	by = Fn1142(m, B, C)
	a = m.M
	Y = 255
	Z = by & Y
	bz = base.B2i32(Z == Y)
	if Z == Y {
		goto A
	}
	r = C
B:
	bH = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bK
	aa = k + 32
	D = C + base.B2i32(Z != 255)<<5
	if D == A {
		ah = aa
		E = D
		ai = A
		goto f
	}
	a6 = B + bz<<5
	if a6 != l0+a0 {
		k = aa
		B = a6
		C = D
		goto z
	}
	ah = aa
	E = D
	ai = A
f:
	bb = ai - E
	if bb == 0 {
		goto b
	}
	base.MemoryCopy(m, ah, E, bb)
b:
	bc = 1
	aj = z<<(uint(bc)%32) | bc
C:
	bd = 1
	if uint32(bd) < uint32(y) {
		T = y
		q = aj
		goto n
	}
	ak = aj
	F = bd
D:
	*(*uint8)(unsafe.Add(a, uint32(i+270+F))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i+4+F<<2))) = ak
	if au == 0 {
		goto g
	}
	bg = 1
	u = F + bg
	v = S
	d = int32(uint32(S)>>(uint(bg)%32)) + d
	goto k
i:
	an = l1 - int32(uint32(l1)>>1)
	ao = 64
	if uint32(an) < uint32(ao) {
		goto E
	}
	ap = ao
F:
	n = ap
	goto j
E:
	ap = an
	goto F
g:
	if ak&1 != 0 {
		goto G
	}
	bh = 1
	Fn1144(m, l0, l1, l2, l3, base.I32_clz(l1|bh)<<(uint(bh)%32)^62, 0)
	a = m.M
G:
	m.G0 = i + 336
	return
c:
	if l4 != 0 {
		goto H
	}
	if uint32(n) < uint32(b) {
		goto I
	}
	aW = b
J:
	x = aW << 1
	goto d
m:
	av = Fn1142(m, G+32, G)
	a = m.M
	w = 255
	bn = base.B2i32(av&w == w)
	if av&w == w {
		goto K
	}
	aw = 2
	if b == aw {
		p = aw
		goto a
	}
	H = 2
	I = ar + o
L:
	ax = I + 32
	bo = Fn1142(m, ax, I)
	a = m.M
	ay = 255
	if bo&ay == ay {
		f = H
		goto h
	}
	az = H + 1
	if b != az {
		H = az
		I = ax
		goto L
	}
M:
	f = b
h:
	if uint32(f) < uint32(n) {
		goto c
	}
	if bn == 0 {
		p = f
		goto a
	}
	aE = int32(uint32(f) >> 1)
	if aE == 0 {
		p = f
		goto a
	}
	L = f
	aF = aE
N:
	N = l0
	O = aq + L<<5
	aG = aF
O:
	g = N + o
	aH = 8
	aI = g + aH
	bC = *(*int64)(unsafe.Add(a, uint32(aI)))
	h = O + o
	aJ = h + aH
	bD = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = bD
	*(*int64)(unsafe.Add(a, uint32(aJ))) = bC
	aK = 20
	bq = *(*int32)(unsafe.Add(a, uint32(h+aK)))
	aL = 16
	aM = h + aL
	br = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = g + aL
	bE = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(g)))
	bG = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bG
	*(*int64)(unsafe.Add(a, uint32(h))) = bF
	*(*int32)(unsafe.Add(a, uint32(aN))) = br
	*(*int32)(unsafe.Add(a, uint32(g+aK))) = bq
	aO = 24
	aP = h + aO
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = g + aO
	bt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bs
	aR = 28
	aS = h + aR
	bu = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = g + aR
	bv = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bv
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu
	aU = aG + -1
	if aU != 0 {
		N = N + 32
		O = O + -32
		aG = aU
		goto O
	}
	p = L
	goto a
K:
	aA = 2
	if b == aA {
		L = aA
		aF = 1
		goto N
	}
	J = 2
	K = ar + o
P:
	aB = K + 32
	bp = Fn1142(m, aB, K)
	a = m.M
	aC = 255
	if bp&aC != aC {
		f = J
		goto h
	}
	aD = J + 1
	if b != aD {
		J = aD
		K = aB
		goto P
	}
	goto M
H:
	aX = 32
	if uint32(b) < uint32(aX) {
		goto Q
	}
	P = aX
R:
	aY = 0
	Fn1144(m, G, P, l2, l3, aY, aY)
	a = m.M
	aZ = 1
	x = P<<(uint(aZ)%32) | aZ
	goto d
I:
	aW = n
	goto J
Q:
	P = b
	goto R
e:
	ak = bf
	F = be
	goto D
q:
	a2 = 1
	Fn1144(m, j, c, l2, l3, base.I32_clz(c|a2)<<(uint(a2)%32)^62, 0)
	a = m.M
	goto r
p:
	aj = z << 1
	goto C
t:
	V = c
	goto u
w:
	a5 = W
	goto x
y:
	a7 = W
	l = aq + a0
	a8 = A
S:
	a9 = -32
	ab = a7 + a9
	ac = a8 + a9
	bA = Fn1142(m, ac, ab)
	a = m.M
	ad = 255
	ae = bA & ad
	bB = base.B2i32(ae == ad)
	if ae == ad {
		goto T
	}
	s = ac
U:
	bL = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bO
	ba = 5
	af = ac + bB<<(uint(ba)%32)
	ag = ab + base.B2i32(ae != 255)<<(uint(ba)%32)
	if ag == j {
		goto V
	}
	if af != l2 {
		a7 = ag
		l = l + -32
		a8 = af
		goto S
	}
V:
	ah = ag
	E = l2
	ai = af
	goto f
A:
	r = B
	goto B
T:
	s = ab
	goto U
	goto g
}
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c8, d, bQ, e, ba, bb, bc, b, bR, an, y, z, T, bd, be, c9 int32
	var da, db, ao, ap, aq, dc, ar, bS, dd, de, bT, bU, bV, df, as, bW int32
	var dg, dh, bX, bY, l, at, bZ, di, b0, b1, bf, bg, au, bh, bi, b2 int32
	var bj, A, b3, bk, b4, av, dj, b5, aw, b6, bl, h, F, b7, b8, ax int32
	var ay, bm, b9, n, G, bn, az, bo, bp, ca, aA, aB, cb, bq, br, aC int32
	var bs, bt, cc, cd, B, bu, bv, ce, aD, dk, cf, aE, cg, bw, ch, H int32
	var i, aF, bx, U, aG, o, I, by, aH, bz, bA, ci, aI, aJ, aK, dl int32
	var c, dm, r, dn, cj, f, s, ck, C, do, cl, cm, bB, J, dp, cn int32
	var aL, co, bC, j, cp, cq, aM, bD, aN, dq, cr, aO, t, dr, aP, cs int32
	var aQ, bE, V, K, ds, W, X, Y, ct, u, dt, cu, cv, bF, L, du int32
	var cw, aR, cx, bG, k, cy, cz, aS, bH, aT, dv, cA, aU, v, dw, aV int32
	var cB, aW, bI, g, Z, N, dx, aa, ab, ac, cC, aX, aY, D, cD, bJ int32
	var aZ, cE, p, w, ad, dy, cF, bK, cG, ae, af, dz, cH, cI, O, cJ int32
	var cK, P, cL, a0, bL, bM, cM, q, x, ag, dA, cN, cO, bN, cP, ah int32
	var ai, dB, cQ, cR, Q, cS, cT, cU, R, a1, S, a2, a3, cV, a4, dC int32
	var bO, bP, dD, aj, dE, a5, a6, dF, ak, cW, al, cX, E, a7, cY, cZ int32
	var c0, c1, c2, a8, dG, am, c3, c4, c5 int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, a9, c6, c7, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	_, _, _, _, _, _, _, _, _ = dp, dq, dr, ds, du, dv, dw, dx, dF
	c8 = m.G0
	d = c8 - 32
	m.G0 = d
	if 33 <= uint32(l1) {
		goto j
	}
	f = l0
	s = l1
b:
	if uint32(s) < 2 {
		goto a
	}
	ck = 1
	C = int32(uint32(s) >> (uint(ck) % 32))
	if uint32(s) < 8 {
		goto k
	}
	do = Fn1142(m, f+32, f)
	a = m.M
	cl = 96
	cm = 64
	bB = Fn1142(m, f+cl, f+cm)
	a = m.M
	J = 255
	dp = base.B2i32(bB&J == J)
	if bB&J == J {
		goto l
	}
	cn = cm
m:
	aL = f + cn
	if bB&J == J {
		goto n
	}
	co = 96
o:
	bC = f + co
	j = 255
	cp = do & j
	cq = 5
	aM = f + base.B2i32(cp != j)<<(uint(cq)%32)
	bD = f + base.B2i32(cp == j)<<(uint(cq)%32)
	aN = Fn1142(m, aL, bD)
	a = m.M
	dq = base.B2i32(aN&j == j)
	if aN&j == j {
		goto p
	}
	cr = aL
q:
	aO = Fn1142(m, bC, aM)
	a = m.M
	t = 255
	dr = base.B2i32(aO&t == t)
	if aO&t == t {
		goto r
	}
	aP = cr
s:
	if aO&t == t {
		goto t
	}
	cs = aM
u:
	if aN&j == j {
		goto v
	}
	aQ = cs
w:
	bE = Fn1142(m, aP, aQ)
	a = m.M
	if aN&j == j {
		goto x
	}
	V = bD
y:
	ep = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = es
	K = 255
	ds = base.B2i32(bE&K == K)
	if bE&K == K {
		goto z
	}
	W = aQ
A:
	et = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = ew
	if bE&K == K {
		goto B
	}
	X = aP
C:
	ex = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = eA
	if aO&t == t {
		goto D
	}
	Y = bC
E:
	eB = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = eE
	ct = C << 5
	u = f + ct
	dt = Fn1142(m, u+32, u)
	a = m.M
	cu = 96
	cv = 64
	bF = Fn1142(m, u+cu, u+cv)
	a = m.M
	L = 255
	du = base.B2i32(bF&L == L)
	if bF&L == L {
		goto F
	}
	cw = cv
G:
	aR = u + cw
	if bF&L == L {
		goto H
	}
	cx = 96
I:
	bG = u + cx
	k = 255
	cy = dt & k
	cz = 5
	aS = u + base.B2i32(cy != k)<<(uint(cz)%32)
	bH = u + base.B2i32(cy == k)<<(uint(cz)%32)
	aT = Fn1142(m, aR, bH)
	a = m.M
	dv = base.B2i32(aT&k == k)
	if aT&k == k {
		goto J
	}
	cA = aR
K:
	aU = Fn1142(m, bG, aS)
	a = m.M
	v = 255
	dw = base.B2i32(aU&v == v)
	if aU&v == v {
		goto L
	}
	aV = cA
M:
	if aU&v == v {
		goto N
	}
	cB = aS
O:
	if aT&k == k {
		goto P
	}
	aW = cB
Q:
	bI = Fn1142(m, aV, aW)
	a = m.M
	g = l2 + ct
	if aT&k == k {
		goto R
	}
	Z = bH
S:
	eF = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eI
	N = 255
	dx = base.B2i32(bI&N == N)
	if bI&N == N {
		goto T
	}
	aa = aW
U:
	eJ = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = eM
	if bI&N == N {
		goto V
	}
	ab = aV
W:
	eN = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = eQ
	if aU&v == v {
		goto X
	}
	ac = bG
Y:
	eR = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = eU
	D = 4
Z:
	cD = s - C
	if uint32(C) <= uint32(D) {
		goto aa
	}
	bJ = D << 5
	aZ = D
ab:
	cE = aZ << 5
	p = l2 + cE
	w = f + cE
	e3 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(p))) = e6
	ad = p + -32
	dy = Fn1142(m, p, ad)
	a = m.M
	cF = 255
	if dy&cF != cF {
		goto ac
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(p))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fe
	if aZ == 1 {
		O = l2
		goto c
	}
	bK = bJ
ad:
	cG = l2 + bK
	ae = cG + -32
	af = cG + -64
	dz = Fn1142(m, d, af)
	a = m.M
	cH = 255
	if dz&cH != cH {
		O = ae
		goto c
	}
	ff = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = fi
	cI = bK + -32
	if cI != 32 {
		bK = cI
		goto ad
	}
	O = l2
c:
	fj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(O))) = fm
ac:
	cJ = aZ + 1
	if cJ != C {
		bJ = bJ + 32
		aZ = cJ
		goto ab
	}
aa:
	cK = C << 5
	P = l2 + cK
	if uint32(cD) <= uint32(D) {
		goto ae
	}
	cL = D << 5
	a0 = D
	bL = P
	bM = 32
af:
	cM = a0 << 5
	q = P + cM
	x = f + cK + cM
	fn = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fq
	ag = q + -32
	dA = Fn1142(m, q, ag)
	a = m.M
	cN = 255
	if dA&cN != cN {
		goto ag
	}
	fr = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fy
	if a0 == 1 {
		Q = P
		goto d
	}
	cO = bM
	bN = bL
ah:
	cP = bN + cL
	ah = cP + -32
	ai = cP + -64
	dB = Fn1142(m, d, ai)
	a = m.M
	cQ = 255
	if dB&cQ != cQ {
		Q = ah
		goto d
	}
	fz = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fC
	cR = cO + 32
	if cL != cR {
		cO = cR
		bN = bN + -32
		goto ah
	}
	Q = P
d:
	fD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = fG
ag:
	cS = a0 + 1
	if cS != cD {
		a0 = cS
		bL = bL + 32
		bM = bM + -32
		goto af
	}
ae:
	cT = -32
	cU = s<<5 + cT
	R = f
	a1 = l2
	S = f + cU
	a2 = P + cT
	a3 = P
	cV = C
	a4 = l2 + cU
ai:
	dC = Fn1142(m, a3, a1)
	a = m.M
	bO = 255
	bP = dC & bO
	dD = base.B2i32(bP == bO)
	if bP == bO {
		goto aj
	}
	aj = a1
ak:
	fH = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(R))) = fK
	dE = Fn1142(m, a4, a2)
	a = m.M
	a5 = 255
	a6 = dE & a5
	dF = base.B2i32(a6 == a5)
	if a6 == a5 {
		goto al
	}
	ak = a4
am:
	fL = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(S))) = fO
	cW = -32
	al = R + 32
	cX = 5
	E = a1 + base.B2i32(bP != 255)<<(uint(cX)%32)
	a7 = a3 + dD<<(uint(cX)%32)
	if a6 == a5 {
		goto an
	}
	cY = 0
ao:
	cZ = a2 + cY
	if a6 != 255 {
		goto ap
	}
	c0 = 0
aq:
	c1 = a4 + c0
	c2 = cV + -1
	if c2 != 0 {
		R = al
		a1 = E
		S = S + cW
		a2 = cZ
		a3 = a7
		cV = c2
		a4 = c1
		goto ai
	}
	a8 = cZ + 32
	if s&1 == 0 {
		c4 = E
		c5 = a7
		goto ar
	}
	dG = base.B2i32(uint32(E) < uint32(a8))
	if uint32(E) < uint32(a8) {
		goto as
	}
	am = a7
at:
	fP = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(al))) = fS
	c3 = 5
	c4 = E + dG<<(uint(c3)%32)
	c5 = a7 + base.B2i32(uint32(a8) <= uint32(E))<<(uint(c3)%32)
ar:
	if c4 != a8 {
		goto au
	}
	if c5 == c1+32 {
		goto a
	}
au:
	Fn92(m, 1071636, 153, 1071712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	return
j:
	bQ = l2 + -32
	e = l0
	ba = l1
	bb = l4
	bc = l5
av:
	if bb == 0 {
		cj = ba
		goto e
	}
	b = ba
	bR = bb
aw:
	an = int32(uint32(b) >> 3)
	y = e + an*224
	z = e + an<<7
	if uint32(b) < 64 {
		goto ax
	}
	if uint32(an) < 8 {
		ao = e
		ap = z
		aq = y
		goto ay
	}
	T = int32(uint32(an) >> 3)
	bd = T << 7
	be = T * 224
	c9 = Fn1141(m, e, e+bd, e+be, T)
	a = m.M
	da = Fn1141(m, z, z+bd, z+be, T)
	a = m.M
	db = Fn1141(m, y, y+bd, y+be, T)
	a = m.M
	ao = c9
	ap = da
	aq = db
ay:
	dc = Fn1142(m, ao, ap)
	a = m.M
	ar = 255
	bS = base.B2i32(dc&ar == ar)
	dd = Fn1142(m, ao, aq)
	a = m.M
	if bS^base.B2i32(dd&ar == ar) != 0 {
		bV = ao
		goto az
	}
	de = Fn1142(m, ap, aq)
	a = m.M
	bT = 255
	if bS^base.B2i32(de&bT == bT) != 0 {
		goto aA
	}
	bU = ap
aB:
	bV = bU
az:
	l = bV
f:
	at = bR + -1
	dH = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d))) = dK
	bZ = int32(uint32(l-e) >> 5)
	if bc == 0 {
		goto aC
	}
	di = Fn1142(m, bc, l)
	a = m.M
	b0 = 255
	if di&b0 != b0 {
		goto g
	}
aC:
	if uint32(l3) < uint32(b) {
		goto h
	}
	b1 = b << 5
	bf = l2 + b1
	bg = 0
	au = e
	bh = bf
	bi = bZ
aD:
	b2 = e + bi<<5
	if uint32(b2) <= uint32(au) {
		h = bg
		F = au
		b7 = bh
		goto aE
	}
	bj = bg
	A = au
	b3 = bh
aF:
	bk = b3 + -32
	b4 = Fn1142(m, A, l)
	a = m.M
	av = 255
	dj = base.B2i32(b4&av == av)
	if b4&av == av {
		goto aG
	}
	b5 = bk
aH:
	aw = b5 + bj<<5
	dL = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = dO
	b6 = bj + dj
	bl = A + 32
	if uint32(bl) < uint32(b2) {
		bj = b6
		A = bl
		b3 = bk
		goto aF
	}
	h = b6
	F = bl
	b7 = bk
aE:
	if bi == b {
		goto aI
	}
	b8 = b7 + -32
	ax = b8 + h<<5
	dP = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = dS
	bg = h
	au = F + 32
	bh = b8
	bi = b
	goto aD
e:
	Fn1138(m, e, cj, l2, l3, 1)
	a = m.M
	goto a
h:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dm = m.G0
	r = dm - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1106408
	dn = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(dn)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1101324
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn1631(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aK = 1101340
	dl = m.G0
	c = dl - 32
	m.G0 = c
	if uint32(b) < uint32(i) {
		goto aL
	}
	if uint32(b) < uint32(b) {
		goto aM
	}
	a9 = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(i) <= uint32(b) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if uint32(l3) < uint32(b) {
		goto h
	}
	cb = b << 5
	bq = l2 + cb
	br = bq
	aC = e
	bs = bZ
	bt = 0
aP:
	cc = e + bs<<5
	if uint32(cc) <= uint32(aC) {
		ch = br
		H = aC
		i = bt
		goto aQ
	}
	cd = br
	B = aC
	bu = bt
aR:
	bv = cd + -32
	ce = Fn1142(m, l, B)
	a = m.M
	aD = 255
	dk = base.B2i32(ce&aD != aD)
	if ce&aD != aD {
		goto aS
	}
	cf = bv
aT:
	aE = cf + bu<<5
	d5 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = d8
	cg = bu + dk
	bw = B + 32
	if uint32(bw) < uint32(cc) {
		cd = bv
		B = bw
		bu = cg
		goto aR
	}
	ch = bv
	H = bw
	i = cg
aQ:
	if bs == b {
		goto aU
	}
	aF = l2 + i<<5
	d9 = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = ec
	br = ch + -32
	aC = H + 32
	bs = b
	bt = i + 1
	goto aP
ax:
	df = Fn1142(m, e, z)
	a = m.M
	as = 255
	bW = base.B2i32(df&as == as)
	dg = Fn1142(m, e, y)
	a = m.M
	if bW^base.B2i32(dg&as == as) != 0 {
		l = e
		goto f
	}
	dh = Fn1142(m, z, y)
	a = m.M
	bX = 255
	if bW^base.B2i32(dh&bX == bX) != 0 {
		goto aV
	}
	bY = z
aW:
	l = bY
	goto f
aA:
	bU = aq
	goto aB
aV:
	bY = y
	goto aW
g:
	goto aO
aI:
	ay = h << 5
	if ay == 0 {
		goto aX
	}
	base.MemoryCopy(m, e, l2, ay)
aX:
	bm = b - h
	if b == h {
		goto i
	}
	b9 = e + ay
	if b == h+1 {
		bp = 0
		goto aY
	}
	n = b9
	G = bQ + b1
	bn = 0
aZ:
	dT = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dW
	az = bf + (bn^134217726)<<5
	dX = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(n+32))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(n+40))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(n+48))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(az+24)))
	*(*int64)(unsafe.Add(a, uint32(n+56))) = d0
	bo = bn + 2
	if bm&-2 != bo {
		n = n + 64
		G = G + -64
		bn = bo
		goto aZ
	}
	if bm&1 == 0 {
		goto i
	}
	bp = bo
aY:
	ca = 5
	aA = b9 + bp<<(uint(ca)%32)
	aB = bf + (bp^-1)<<(uint(ca)%32)
	d1 = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = d4
i:
	if h == 0 {
		goto g
	}
	if uint32(b) < uint32(h) {
		goto aJ
	}
	Fn1144(m, e+ay, bm, l2, l3, at, d)
	a = m.M
	if uint32(h) < 33 {
		f = e
		s = h
		goto b
	}
	if at == 0 {
		cj = h
		goto e
	}
	b = h
	bR = at
	goto aw
aG:
	b5 = l2
	goto aH
aU:
	bx = i << 5
	if bx == 0 {
		goto a0
	}
	base.MemoryCopy(m, e, l2, bx)
a0:
	if b == i {
		goto a
	}
	U = b - i
	aG = e + bx
	if b == i+1 {
		bA = 0
		goto a1
	}
	o = aG
	I = bQ + cb
	by = 0
a2:
	ed = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(o))) = eg
	aH = bq + (by^134217726)<<5
	eh = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(o+32))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(o+40))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(o+48))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(aH+24)))
	*(*int64)(unsafe.Add(a, uint32(o+56))) = ek
	bz = by + 2
	if U&-2 != bz {
		o = o + 64
		I = I + -64
		by = bz
		goto a2
	}
	if U&1 == 0 {
		goto a3
	}
	bA = bz
a1:
	ci = 5
	aI = aG + bA<<(uint(ci)%32)
	aJ = bq + (bA^-1)<<(uint(ci)%32)
	el = *(*int64)(unsafe.Add(a, uint32(aJ)+24))
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = eo
a3:
	if uint32(b) < uint32(i) {
		goto aK
	}
	if uint32(U) < 33 {
		f = aG
		s = U
		goto b
	}
	e = aG
	ba = U
	bb = at
	bc = 0
	goto av
aS:
	cf = l2
	goto aT
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	c7 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c7 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c7 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	c6 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c6 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c6 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eV = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eY
	cC = C << 5
	aX = l2 + cC
	aY = f + cC
	eZ = *(*int64)(unsafe.Add(a, uint32(aY)+24))
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = e2
	D = ck
	goto Z
l:
	cn = cl
	goto m
n:
	co = 64
	goto o
p:
	cr = aM
	goto q
r:
	aP = bC
	goto s
t:
	cs = aL
	goto u
v:
	aQ = bD
	goto w
x:
	V = aL
	goto y
z:
	W = aP
	goto A
B:
	X = aQ
	goto C
D:
	Y = aM
	goto E
F:
	cw = cu
	goto G
H:
	cx = 64
	goto I
J:
	cA = aS
	goto K
L:
	aV = bG
	goto M
N:
	cB = aR
	goto O
P:
	aW = bH
	goto Q
R:
	Z = aR
	goto S
T:
	aa = aV
	goto U
V:
	ab = aW
	goto W
X:
	ac = aS
	goto Y
aj:
	aj = a3
	goto ak
al:
	ak = a2
	goto am
an:
	cY = cW
	goto ao
ap:
	c0 = -32
	goto aq
as:
	am = E
	goto at
}
func Fn1270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, hb, b, hc, hd, he, dE, bj, hf, hg, hh, hi, dF, dG, hj, hk int32
	var aT, hl, dH, hm, dI, cL, hn, a1, dJ, ho, bk, hp, X, dK, hq, dL int32
	var dM, cM, hr, hs, ht, hu, hv, bl, dN, hw, hx, hy, a2, hz, hA, hB int32
	var hC, hD, hE, hF, aU, hG, hH, dO, L, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, bm, a3, bn, hQ, hR, hS, hT, bo, cN, bp, hU, hV, hW, hX, dP int32
	var cO, hY, a4, hZ, h0, dQ, h1, dR, N, h2, bq, cP, cQ, dS, cR, dT int32
	var dU, h3, h4, aV, h5, h6, dV, h7, h8, a5, br, dW, cS, h9, Y, dX int32
	var ia, dY, dZ, cT, ib, ic, id, ie, ig, bs, bt, ih, d0, ii, cU, d1 int32
	var bu, a6, V, bv, cV, d2, bw, d3, cW, d4, n, o, f, p, g, q int32
	var r, h, j, i, k, l, s, t, u, ij, c, ik, il, aW, d5, im int32
	var cX, in, Z, d6, io, d7, d8, cY, ip, iq, ir, is, it, T, iu, iv int32
	var iw, ix, d9, iy, ea, aa, iz, iA, eb, ab, iB, iC, iD, iE, ec, ac int32
	var iF, cZ, ed, ee, iG, ef, ad, iH, iI, G, iJ, iK, iL, iM, iN, bx int32
	var eg, eh, iO, c0, iP, iQ, iR, iS, iT, iU, iV, ae, iW, ei, iX, iY int32
	var iZ, i0, ej, af, i1, i2, H, i3, i4, i5, i6, i7, by, ek, el, i8 int32
	var c1, i9, ja, jb, jc, jd, je, jf, ag, em, jg, jh, ji, I, jj, jk int32
	var jl, jm, jn, bz, en, eo, jo, c2, jp, jq, jr, js, jt, ju, jv, ah int32
	var c3, jw, jx, jy, jz, bA, ep, eq, er, jA, es, ai, jB, jC, jD, jE int32
	var et, aj, jF, c4, eu, ev, ew, c5, ex, jG, jH, ey, ak, jI, jJ, ez int32
	var al, jK, eA, c6, eB, eC, eD, c7, eE, jL, jM, eF, am, jN, eG, jO int32
	var jP, jQ, eH, eI, eJ, eK, eL, jR, eM, eN, bB, jS, eO, jT, J, jU int32
	var jV, jW, jX, jY, bC, eP, eQ, jZ, c8, j0, j1, j2, j3, j4, j5, j6 int32
	var an, eR, j7, j8, j9, eS, ka, kb, K, kc, kd, ke, kf, kg, bD, eT int32
	var eU, kh, c9, ki, kj, kk, kl, km, kn, ko, ao, kp, eV, kq, kr, ks int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, kt int32
	var ku, eW, O, kv, kw, eX, P, kx, eY, ky, eZ, Q, kz, kA, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, kB, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, da int32
	var bQ, bR, bS, bT, bU, bV, a7, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var db, b5, dc, dd, de, df, b6, a8, a9, dg, dh, di, dj, dk, b7, dl int32
	var U, fD, fE, kC, fF, dm, kD, ba, fG, kE, kF, dn, do, b8, b9, W int32
	var ca, cb, bb, cc, bc, bd, cd, ce, cf, cg, ch, be, ci, bf, cj, bg int32
	var dp, fH, fI, dq, fJ, fK, kG, kH, aX, v, e, aY, fL, ck, fM, fN int32
	var fO, fP, kI, fQ, kJ, kK, A, kL, kM, kN, fR, kO, kP, kQ, kR, cl int32
	var fS, fT, kS, dr, kT, kU, kV, kW, kX, kY, kZ, y, fU, k0, cm, fV int32
	var k1, k2, D, fW, fX, fY, ds, fZ, k3, f0, f1, f2, dt, f3, k4, f4 int32
	var k5, f5, f6, f7, du, f8, k6, k7, k8, k9, f9, la, ga, lb, lc, aZ int32
	var ld, gb, bh, cn, co, cp, gc, dv, dw, gd, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, ge, le, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, bi, cE, gw, gx, gy, gz int32
	var gA, gB, lf, gC, lg, lh, x, li, lj, lk, gD, ll, lm, ln, lo, cF int32
	var gE, gF, lp, dx, lq, gG, gH, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, gI, lC, z, gJ, lD, dy, lE, gK, lF, E, gL, gM, gN, dz int32
	var gO, lG, gP, gQ, gR, dA, gS, lH, gT, lI, gU, gV, gW, dB, gX, lJ int32
	var lK, lL, lM, gY, lN, B, R, F, S, C, lO, lP, lQ, lR, gZ, lS int32
	var g0, cG int32
	var a0, lT, lU, lV, lW, lX, g1, lY, lZ, l2, l3, l4, l5, l6, l7, l8 int64
	var l9, ma, mb, mc, md, me, g2, mf, w, mg, mh, mi, mj, mk, ml, mm int64
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int64
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, aR, g3, g4, g5, g6 int64
	var g7, g8, cH, aS, cI, dC, dD, cJ, cK, g9, ha, mO, mP, mQ, mR, mS int64
	var mT, mU int64
	d = 0
	a0 = 0
	hb = m.G0
	b = hb - 528
	m.G0 = b
	Fn1147(m, b+20, l1)
	a = m.M
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if hc != 1 {
		goto T
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = hd
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dH
	cG = b
t:
	m.G0 = cG + 528
	return
a:
	if S != -1 {
		goto V
	}
	lO = *(*int32)(unsafe.Add(a, uint32(R)+28))
	lP = *(*int32)(unsafe.Add(a, uint32(R)+32))
	lQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if lQ == 0 {
		goto W
	}
	gZ = C
X:
	g0 = gZ
Y:
	*(*int32)(unsafe.Add(a, uint32(B)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(B))) = g0
	cG = F
	goto t
z:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	gC = 1
	lg = lf + gC
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(lg)
	lh = m.G0
	x = lh - 32
	m.G0 = x
	Fn1147(m, x+4, l1)
	a = m.M
	li = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if li != gC {
		goto Z
	}
	lj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = lj
d:
	m.G0 = x + 32
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
	gJ = b + 152 | 4
	base.MemoryCopy(m, gJ, b+448, int32(76))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gw
	mR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mS
	lD = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cE
	dy = -1
	if cE != dy {
		goto aa
	}
	if z == 0 {
		B = l0
		R = l1
		F = b
		S = dy
		C = bi
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(z)))
	switch lE {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
l:
	Fn1868(m, z)
	a = m.M
	B = l0
	R = l1
	F = b
	S = dy
	C = bi
	goto a
A:
	gv = gm
	bi = gn
	cE = gp
	gw = gq
	gx = gr
	gy = gs
	gz = gt
	gA = gu
	gB = d
	goto z
B:
	gm = gf
	gn = gg
	gp = -1
	gq = gh
	gr = gi
	gs = gj
	gt = gk
	gu = gl
	goto A
C:
	le = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gf = ge
	gg = le
	gh = d
	gi = d
	gj = d
	gk = d
	gl = d
	goto B
m:
	Fn1077(m, b+344)
	a = m.M
	gf = cx
	gg = cy
	gh = cz
	gi = cA
	gj = cB
	gk = cC
	gl = cD
	goto B
n:
	Fn1077(m, b+384)
	a = m.M
	cx = cq
	cy = cr
	cz = cs
	cA = ct
	cB = cu
	cC = cv
	cD = cw
	goto m
o:
	if bn == 0 {
		gd = bn
		goto ad
	}
	gc = bn
	dv = bm
ae:
	Fn1077(m, dv)
	a = m.M
	dw = gc + -1
	if dw != 0 {
		gc = dw
		dv = dv + 40
		goto ae
	}
	gd = dw
ad:
	if a3 != 0 {
		Fn1868(m, bm)
		a = m.M
	}
	cq = gd
	cr = bh
	cs = a3
	ct = bh
	cu = cn
	cv = co
	cw = cp
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gb
	cG = b
	goto t
af:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 24
	ga = b + 152
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	lc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aZ = Fn1864(m, 20)
	a = m.M
	if aZ != 0 {
		goto ag
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+44)))
	fQ = 1
	kJ = kI + fQ
	*(*uint8)(unsafe.Add(a, uint32(v)+44)) = uint8(kJ)
	kK = m.G0
	A = kK - 32
	m.G0 = A
	Fn1147(m, A+12, v)
	a = m.M
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if kL != fQ {
		goto ah
	}
	kM = *(*int32)(unsafe.Add(a, uint32(A)+16))
	y = kM
e:
	m.G0 = A + 32
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = aY
	fU = e + 152 | 4
	base.MemoryCopy(m, fU, e+448, int32(76))
	*(*int64)(unsafe.Add(a, uint32(e)+252)) = g9
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = fN
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = fP
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = fL
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = fO
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = fM
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+276)) = ha
	mO = *(*int64)(unsafe.Add(a, uint32(e)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+260)) = mO
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = k0
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = ck
	cm = -1
	if ck == cm {
		goto ai
	}
	if y != 0 {
		goto aj
	}
	base.MemoryCopy(m, e+20, fU, int32(116))
	fV = e + 276
	k1 = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k1
	mP = *(*int64)(unsafe.Add(a, uint32(fV)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = mP
	B = aX
	R = v
	F = e
	S = ck
	C = aY
	goto a
p:
	if bc == -1 {
		goto F
	}
	if ch == 0 {
		goto F
	}
	if bd == 0 {
		goto ak
	}
	dp = bf
	fH = bd
al:
	Fn1077(m, dp)
	a = m.M
	fI = fH + -1
	if fI != 0 {
		dp = dp + 40
		fH = fI
		goto al
	}
ak:
	if bc != 0 {
		Fn1868(m, bf)
		a = m.M
	}
F:
	if base.B2i32(be != -1)&cc == 0 {
		goto am
	}
	if bb == 0 {
		goto an
	}
	dq = bg
	fJ = bb
ao:
	Fn1077(m, dq)
	a = m.M
	fK = fJ + -1
	if fK != 0 {
		dq = dq + 40
		fJ = fK
		goto ao
	}
an:
	if be != 0 {
		Fn1868(m, bg)
		a = m.M
	}
am:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+344)))
	if cg&base.B2i32(kG != 255) == 0 {
		goto ap
	}
	Fn1077(m, W+344)
	a = m.M
ap:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(W)+304)))
	if ci&base.B2i32(kH != 255) == 0 {
		goto aq
	}
	Fn1077(m, W+304)
	a = m.M
aq:
	aX = b8
	v = b9
	e = W
	aY = ca
	fL = cb
	ck = -1
	fM = cd
	fN = ce
	fO = cf
	g9 = cJ
	fP = cj
	ha = cK
	goto E
G:
	if a8 != 0 {
		Fn1868(m, b7+(a8^-1)<<2&-8)
		a = m.M
	}
	if b5 == 0 {
		do = b5
		goto ar
	}
	U = a9
	fD = b5
as:
	dD = *(*int64)(unsafe.Add(a, uint32(U)))
	if dD == -1 {
		goto at
	}
	if 1 < uint64(dD) {
		goto au
	}
	fE = 0
av:
	switch fE {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
	case 4:
		goto az
	}
b:
	dn = fD + -1
	if dn != 0 {
		U = U + 136
		fD = dn
		goto as
	}
	do = dn
ar:
	if b6 == 0 {
		b8 = l0
		b9 = l1
		W = b
		ca = db
		cb = do
		bb = dc
		cc = dd
		bc = de
		bd = df
		cd = b6
		ce = a8
		cf = a9
		cg = dg
		ch = dh
		be = di
		ci = dj
		bf = dk
		cJ = dC
		cj = b7
		bg = dl
		cK = a0
		goto p
	}
	Fn1868(m, a9)
	a = m.M
	b8 = l0
	b9 = l1
	W = b
	ca = db
	cb = do
	bb = dc
	cc = dd
	bc = de
	bd = df
	cd = b6
	ce = a8
	cf = a9
	cg = dg
	ch = dh
	be = di
	ci = dj
	bf = dk
	cJ = dC
	cj = b7
	bg = dl
	cK = a0
	goto p
u:
	if a7 == -1 {
		b8 = l0
		b9 = l1
		W = b
		ca = bQ
		cb = bR
		bb = bS
		cc = bT
		bc = bU
		bd = bV
		cd = a7
		ce = bW
		cf = bX
		cg = bY
		ch = bZ
		be = b0
		ci = b1
		bf = b2
		cJ = cI
		cj = b3
		bg = b4
		cK = a0
		goto p
	}
	db = bQ
	b5 = bR
	dc = bS
	dd = bT
	de = bU
	df = bV
	b6 = a7
	a8 = bW
	a9 = bX
	dg = bY
	dh = bZ
	di = b0
	dj = b1
	dk = b2
	dC = cI
	b7 = b3
	dl = b4
	goto G
c:
	da = 1
	bQ = aE
	bR = aF
	bS = aG
	bT = da
	bU = aH
	bV = aI
	a7 = aJ
	bW = aK
	bX = aL
	bY = da
	bZ = aM
	b0 = aN
	b1 = da
	b2 = aO
	cI = aS
	b3 = aP
	b4 = aQ
	goto u
q:
	aE = bE
	aF = bF
	aG = bG
	aH = bH
	aI = bI
	aJ = bJ
	aK = bK
	aL = bL
	aM = 1
	aN = bM
	aO = bN
	aS = cH
	aP = bO
	aQ = bP
	goto c
H:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bE = kB
	bF = fs
	bG = ft
	bH = fu
	bI = fv
	bJ = fw
	bK = fx
	bL = fy
	bM = fz
	bN = fA
	cH = g8
	bO = fB
	bP = fC
	goto q
I:
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(fn)
	fs = fg
	ft = fh
	fu = fi
	fv = fj
	fw = fk
	fx = fl
	fy = fm
	fz = fo
	fA = fp
	g8 = g7
	fB = fq
	fC = fr
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fc
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(e9)
	fg = e1
	fh = e2
	fi = e3
	fj = e4
	fk = e5
	fl = e6
	fm = e7
	fn = e8
	fo = fa
	fp = fd
	g7 = g6
	fq = fe
	fr = ff
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	bE = e0
	bF = n
	bG = o
	bH = f
	bI = p
	bJ = g
	bK = q
	bL = r
	bM = i
	bN = s
	cH = w
	bO = t
	bP = u
	goto q
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	kA = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(kA)
	fs = n
	ft = o
	fu = f
	fv = p
	fw = g
	fx = q
	fy = r
	fz = i
	fA = s
	g8 = w
	fB = t
	fC = u
	goto H
aB:
	eY = 1
	ky = m.G0
	eZ = 32
	Q = ky - eZ
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 1103124
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = eY
	g5 = 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(g5)%64) | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(eY)<<(uint(g5)%64) | base.I64_extend_i32_u(Q+4)
	kz = Fn1273(m, 1049375, Q+16)
	a = m.M
	m.G0 = Q + eZ
	cx = a2
	cy = kz
	cz = d
	cA = d
	cB = d
	cC = d
	cD = d
	goto m
aC:
	kw = m.G0
	eX = 32
	P = kw - eX
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 1103124
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 2
	g4 = 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(g4)%64) | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(g4)%64) | base.I64_extend_i32_u(P+4)
	kx = Fn1273(m, 1049375, P+16)
	a = m.M
	m.G0 = P + eX
	cq = aU
	cr = kx
	cs = d
	ct = d
	cu = d
	cv = d
	cw = d
	goto n
aD:
	ku = m.G0
	eW = 32
	O = ku - eW
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 1103124
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 3
	g3 = 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(g3)%64) | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(g3)%64) | base.I64_extend_i32_u(O+4)
	kv = Fn1273(m, 1049375, O+16)
	a = m.M
	m.G0 = O + eW
	bh = kv
	cn = d
	co = d
	cp = d
	goto o
aE:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	dV = h6 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(dV)
	if dV&255 == 0 {
		goto af
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(h8)
	if h7 != 1 {
		bs = d
		bt = d
		goto v
	}
	a5 = l1 + 12
	br = *(*int32)(unsafe.Add(a, uint32(a5)))
	if br == -1 {
		bs = br
		bt = d
		goto v
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cS != br {
		goto L
	}
	h9 = m.G0
	Y = h9 - 16
	m.G0 = Y
	dX = *(*int32)(unsafe.Add(a, uint32(a5)))
	ia = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dY = dX << 1
	dZ = 8
	if uint32(dZ) < uint32(dY) {
		goto aF
	}
	cT = dZ
aG:
	Fn28(m, Y+4, dX, ia, cT)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ib != 1 {
		goto aH
	}
	ic = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	id = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn27(m, ic, id)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	dI = hm + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(dI)
	if dI&255 == 0 {
		goto aJ
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(hn)
	if cL != 1 {
		bl = cL
		goto w
	}
	a1 = l1 + 12
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dJ == -1 {
		bl = cL
		goto w
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bk != dJ {
		goto M
	}
	hp = m.G0
	X = hp - 16
	m.G0 = X
	dK = *(*int32)(unsafe.Add(a, uint32(a1)))
	hq = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	dL = dK << 1
	dM = 8
	if uint32(dM) < uint32(dL) {
		goto aK
	}
	cM = dM
aL:
	Fn28(m, X+4, dK, hq, cM)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if hr != 1 {
		goto aM
	}
	hs = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn27(m, hs, ht)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if he != 1 {
		goto aN
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if dE == 91 {
		goto aI
	}
	if dE == 123 {
		goto aE
	}
	bj = Fn1245(m, l1, b+527, 1103704)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	hh = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if hh == 0 {
		goto aO
	}
	dF = bj
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dF
	cG = b
	goto t
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 5
	dG = b + 152
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aT = Fn1864(m, 20)
	a = m.M
	if aT != 0 {
		goto aQ
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	hi = Fn1544(m, bj, hf, hg)
	a = m.M
	Fn1867(m, bj)
	a = m.M
	dF = hi
	goto aP
aR:
	dH = aT
	goto U
aQ:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = hk
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = hj
	hl = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = hl
	lT = *(*int64)(unsafe.Add(a, uint32(dG)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = lT
	goto aR
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 24
	dU = b + 152
	h3 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aV = Fn1864(m, 20)
	a = m.M
	if aV != 0 {
		goto aS
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = l1
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+440)) = uint8(dN)
	Fn1146(m, b+152, b+436)
	a = m.M
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hw == dN {
		ge = bl
		goto C
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if hx != 1 {
		goto aT
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Fn1256(m, b+152, hy)
	a = m.M
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if a2 == 255 {
		ge = a2
		goto C
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(hz)
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+153)))
	*(*uint16)(unsafe.Add(a, uint32(b)+345)) = uint16(hA)
	lU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lX
	hB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hB
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(a2)
	Fn1146(m, b+152, b+436)
	a = m.M
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hC != 1 {
		goto aU
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cx = a2
	cy = hD
	cz = d
	cA = d
	cB = d
	cC = d
	cD = d
	goto m
M:
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(hv+bk))) = uint8(ho)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bk + 1
	bl = bk
	goto w
aK:
	cM = dL
	goto aL
aM:
	hu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cM
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = hu
	m.G0 = X + 16
	goto M
aV:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	*(*uint8)(unsafe.Add(a, uint32(b)+387)) = uint8(hJ)
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+153)))
	*(*uint16)(unsafe.Add(a, uint32(b)+385)) = uint16(hK)
	lY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lZ
	l2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l2
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l3
	hL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hL
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(aU)
	Fn1146(m, b+152, b+436)
	a = m.M
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hM != 1 {
		goto aW
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cq = aU
	cr = hN
	cs = d
	ct = d
	cu = d
	cv = d
	cw = d
	goto n
aT:
	hH = m.G0
	dO = 32
	L = hH - dO
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 1103124
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	g1 = 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(g1)%64) | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(g1)%64) | base.I64_extend_i32_u(L+4)
	hI = Fn1273(m, 1049375, L+16)
	a = m.M
	m.G0 = L + dO
	gm = bl
	gn = hI
	gp = -1
	gq = d
	gr = d
	gs = d
	gt = d
	gu = d
	goto A
aU:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if hE != 1 {
		goto aB
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Fn1256(m, b+152, hF)
	a = m.M
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if aU != 255 {
		goto aV
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cx = aU
	cy = hG
	cz = d
	cA = d
	cB = d
	cC = d
	cD = d
	goto m
aW:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if hO != 1 {
		goto aC
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Fn1255(m, b+152, hP)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a3 == -1 {
		cq = aU
		cr = bm
		cs = a3
		ct = d
		cu = d
		cv = d
		cw = d
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn1146(m, b+152, b+436)
	a = m.M
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hQ == 1 {
		hR = *(*int32)(unsafe.Add(a, uint32(b)+156))
		bh = hR
		cn = d
		co = d
		cp = d
		goto o
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if hS != 1 {
		goto aD
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Fn1255(m, b+152, hT)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cN == -1 {
		bh = bo
		cn = d
		co = d
		cp = d
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn1146(m, b+152, b+436)
	a = m.M
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hU != 1 {
		goto aX
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bq = hV
	cP = d
N:
	if bp == 0 {
		dT = bp
		goto aY
	}
	cQ = bo
	dS = bp
aZ:
	Fn1077(m, cQ)
	a = m.M
	cR = dS + -1
	if cR != 0 {
		cQ = cQ + 40
		dS = cR
		goto aZ
	}
	dT = cR
aY:
	if cN != 0 {
		Fn1868(m, bo)
		a = m.M
	}
	bh = bq
	cn = dT
	co = bq
	cp = cP
	goto o
aX:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if hW != 1 {
		goto a0
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Fn1263(m, b+152, hX)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cO == -1 {
		bq = dP
		cP = cO
		goto N
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hY
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l5
	a4 = b + 344 | 4
	l6 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(a4)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l9
	hZ = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	ma = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = me
	gv = bn
	bi = h0
	cE = cN
	gw = a3
	gx = bo
	gy = bp
	gz = dP
	gA = cO
	gB = bm
	goto z
a0:
	dQ = 4
	h1 = m.G0
	dR = 32
	N = h1 - dR
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1103124
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dQ
	g2 = 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(g2)%64) | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(g2)%64) | base.I64_extend_i32_u(N+dQ)
	h2 = Fn1273(m, 1049375, N+16)
	a = m.M
	m.G0 = N + dR
	bq = h2
	cP = d
	goto N
a1:
	gb = aV
	goto D
aS:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = h4
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = h3
	h5 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = h5
	mf = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = mf
	goto a1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l1
	ih = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(ih)
	d0 = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(d0)
	Fn1148(m, b+152, b+296)
	a = m.M
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ii == 0 {
		goto a2
	}
	cU = -1
	e1 = bs
	e2 = bt
	e3 = cU
	e4 = d
	e5 = cU
	e6 = d
	e7 = d
	e8 = d0
	e9 = 255
	fa = cU
	fb = d
	fc = d
	fd = d
	g6 = a0
	fe = d
	ff = d
	goto J
L:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(ig+cS))) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cS + 1
	bs = br
	bt = dW
	goto v
aF:
	cT = dY
	goto aG
aH:
	ie = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cT
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ie
	m.G0 = Y + 16
	goto L
a2:
	d1 = b + 304
	bu = b + 312
	a6 = d1 | 4
	V = b + 160
	bv = b + 352
	cV = 1
	d2 = d1 | cV
	bw = b + 152 | cV
	d3 = b + 344 | cV
	cW = -1
	d4 = 255
	n = bs
	o = bt
	f = cW
	p = d
	g = cW
	q = d
	r = d
	h = d4
	j = d4
	i = cW
	k = d
	l = d
	s = d
	w = a0
	t = d
	u = d
a3:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if ij != 1 {
		goto a4
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	il = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(il)
	aW = c + 12
	if ik != 1 {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if d5 == -1 {
		goto x
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cX != d5 {
		goto O
	}
	in = m.G0
	Z = in - 16
	m.G0 = Z
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	io = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	d7 = d6 << 1
	d8 = 8
	if uint32(d8) < uint32(d7) {
		goto a5
	}
	cY = d8
a6:
	Fn28(m, Z+4, d6, io, cY)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ip != 1 {
		goto a7
	}
	iq = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn27(m, iq, ir)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1148(m, b+152, b+296)
	a = m.M
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if kt != 0 {
		e1 = ap
		e2 = aq
		e3 = ar
		e4 = as
		e5 = at
		e6 = au
		e7 = av
		e8 = aw
		e9 = ax
		fa = ay
		fb = az
		fc = aA
		fd = aB
		g6 = aR
		fe = aC
		ff = aD
		goto J
	}
	n = ap
	o = aq
	f = ar
	p = as
	g = at
	q = au
	r = av
	h = aw
	j = ax
	i = ay
	k = az
	l = aA
	s = aB
	w = aR
	t = aC
	u = aD
	goto a3
a8:
	kb = m.G0
	K = kb - 32
	m.G0 = K
	Fn1147(m, K+12, c)
	a = m.M
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if kc != 1 {
		goto a9
	}
	kd = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ao = kd
g:
	m.G0 = K + 32
	if ao == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	kp = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(kp)
	bE = ao
	bF = n
	bG = o
	bH = f
	bI = p
	bJ = g
	bK = q
	bL = r
	bM = i
	bN = s
	cH = w
	bO = t
	bP = u
	goto q
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	ka = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(ka)
	fg = n
	fh = o
	fi = f
	fj = p
	fk = g
	fl = q
	fm = r
	fn = h
	fo = i
	fp = s
	g7 = w
	fq = t
	fr = u
	goto I
bc:
	jT = m.G0
	J = jT - 32
	m.G0 = J
	Fn1147(m, J+12, c)
	a = m.M
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if jU != 1 {
		goto bd
	}
	jV = *(*int32)(unsafe.Add(a, uint32(J)+16))
	an = jV
h:
	m.G0 = J + 32
	if an == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	eS = an
bf:
	aE = eS
	aF = n
	aG = o
	aH = f
	aI = p
	aJ = g
	aK = q
	aL = r
	aM = 1
	aN = -1
	aO = s
	aS = w
	aP = t
	aQ = u
	goto c
P:
	aE = eO
	aF = n
	aG = o
	aH = -1
	aI = p
	aJ = g
	aK = q
	aL = r
	aM = 1
	aN = i
	aO = s
	aS = w
	aP = t
	aQ = u
	goto c
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	jS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eO = jS
	goto P
Q:
	bB = 1
	b8 = l0
	b9 = l1
	W = b
	ca = eM
	cb = n
	bb = o
	cc = bB
	bc = f
	bd = p
	cd = eN
	ce = q
	cf = r
	cg = bB
	ch = bB
	be = i
	ci = bB
	bf = s
	cJ = w
	cj = t
	bg = u
	cK = a0
	goto p
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	jR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eM = jR
	eN = c3
	goto Q
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	bA = 255
	ep = base.B2i32(h&bA == bA)
	if h&bA == bA {
		goto bi
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mt
	eq = 255
	er = base.B2i32(j&eq == eq)
	if er == 0 {
		goto bj
	}
	jA = m.G0
	es = 16
	ai = jA - es
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1102224
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ai)
	jB = Fn1273(m, 1060390, ai+8)
	a = m.M
	m.G0 = ai + es
	eJ = jB
	eK = 1
	eL = 1
bk:
	Fn1077(m, b+384)
	a = m.M
	bQ = eJ
	bR = n
	bS = o
	bT = eK
	bU = f
	bV = p
	a7 = g
	bW = q
	bX = r
	bY = er
	bZ = eL
	b0 = i
	b1 = ep
	b2 = s
	cI = w
	b3 = t
	b4 = u
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn1248(m, b+152, aW, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if iu == 2 {
		e0 = T
		goto K
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	switch iv + -4 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	case 6:
		goto bn
	case 8:
		goto bo
	}
r:
	ed = Fn1271(m, c)
	a = m.M
	if ed != 0 {
		e0 = ed
		goto K
	}
	ap = n
	aq = o
	ar = f
	as = p
	at = g
	au = q
	av = r
	aw = h
	ax = j
	ay = i
	az = k
	aA = l
	aB = s
	aR = w
	aC = t
	aD = u
	goto f
O:
	it = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(it+cX))) = uint8(im)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cX + 1
	goto x
a5:
	cY = d7
	goto a6
a7:
	is = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cY
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = is
	m.G0 = Z + 16
	goto O
bp:
	ji = m.G0
	I = ji - 32
	m.G0 = I
	Fn1147(m, I+12, c)
	a = m.M
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if jj != 1 {
		goto bq
	}
	jk = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ah = jk
i:
	m.G0 = I + 32
	if ah == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	eM = ah
	eN = g
	goto Q
bs:
	i2 = m.G0
	H = i2 - 32
	m.G0 = H
	Fn1147(m, H+12, c)
	a = m.M
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+12)))
	if i3 != 1 {
		goto bt
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ag = i4
j:
	m.G0 = H + 32
	if ag == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	eO = ag
	goto P
bv:
	if i == -1 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	i0 = m.G0
	ej = 16
	af = i0 - ej
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(af))) = 1102228
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(af)
	i1 = Fn1273(m, 1060410, af+8)
	a = m.M
	m.G0 = af + ej
	aE = i1
	aF = n
	aG = o
	aH = f
	aI = p
	aJ = g
	aK = q
	aL = r
	aM = 1
	aN = i
	aO = s
	aS = w
	aP = t
	aQ = u
	goto c
bw:
	iI = m.G0
	G = iI - 32
	m.G0 = G
	Fn1147(m, G+12, c)
	a = m.M
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if iJ != 1 {
		goto bx
	}
	iK = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ae = iK
k:
	m.G0 = G + 32
	if ae == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	iW = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(iW)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	bE = ae
	bF = n
	bG = o
	bH = f
	bI = p
	bJ = g
	bK = q
	bL = r
	bM = i
	bN = s
	cH = w
	bO = t
	bP = u
	goto q
bz:
	ee = 255
	if h&ee == ee {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	iG = m.G0
	ef = 16
	ad = iG - ef
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1102220
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ad)
	iH = Fn1273(m, 1060410, ad+8)
	a = m.M
	m.G0 = ad + ef
	aE = iH
	aF = n
	aG = o
	aH = f
	aI = p
	aJ = g
	aK = q
	aL = r
	aM = 1
	aN = i
	aO = s
	aS = w
	aP = t
	aQ = u
	goto c
bn:
	mi = *(*int64)(unsafe.Add(a, uint32(T)))
	mj = int64(*(*uint16)(unsafe.Add(a, uint32(T+8))))
	if mi^7953754356895346281|(mj^29556) == 0 {
		goto bv
	}
	goto r
bm:
	iC = *(*int32)(unsafe.Add(a, uint32(T)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(T+4))))
	if iC^1818386804|(iD^101) != 0 {
		goto r
	}
	if g == -1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	iE = m.G0
	ec = 16
	ac = iE - ec
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1101568
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ac)
	iF = Fn1273(m, 1060410, ac+8)
	a = m.M
	m.G0 = ac + ec
	cZ = 1
	db = iF
	b5 = n
	dc = o
	dd = cZ
	de = f
	df = p
	b6 = g
	a8 = q
	a9 = r
	dg = cZ
	dh = cZ
	di = i
	dj = 1
	dk = s
	dC = w
	b7 = t
	dl = u
	goto G
bo:
	mg = *(*int64)(unsafe.Add(a, uint32(T)))
	mh = int64(*(*uint32)(unsafe.Add(a, uint32(T+8))))
	if base.B2i32(mg^8386114214840984175|(mh^1936617321) == 0) == 0 {
		goto r
	}
	if f == -1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	iA = m.G0
	eb = 16
	ab = iA - eb
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1102238
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ab)
	iB = Fn1273(m, 1060410, ab+8)
	a = m.M
	m.G0 = ab + eb
	aE = iB
	aF = n
	aG = o
	aH = f
	aI = p
	aJ = g
	aK = q
	aL = r
	aM = 1
	aN = i
	aO = s
	aS = w
	aP = t
	aQ = u
	goto c
bl:
	iw = *(*int32)(unsafe.Add(a, uint32(T)))
	if iw == 1953066601 {
		goto bz
	}
	ix = *(*int32)(unsafe.Add(a, uint32(T)))
	if ix != 1885697139 {
		goto r
	}
	d9 = 255
	if j&d9 == d9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	iy = m.G0
	ea = 16
	aa = iy - ea
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1102224
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aa)
	iz = Fn1273(m, 1060410, aa+8)
	a = m.M
	m.G0 = aa + ea
	aE = iz
	aF = n
	aG = o
	aH = f
	aI = p
	aJ = g
	aK = q
	aL = r
	aM = 1
	aN = i
	aO = s
	aS = w
	aP = t
	aQ = u
	goto c
by:
	Fn1256(m, b+152, c)
	a = m.M
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ei == 255 {
		goto bb
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d3)+2)) = uint8(iX)
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(iY)
	mk = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = mn
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ap = n
	aq = o
	ar = f
	as = p
	at = g
	au = q
	av = r
	aw = h
	ax = ei
	ay = i
	az = k
	aA = iZ
	aB = s
	aR = w
	aC = t
	aD = u
	goto f
bx:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(G)+13)))
	if iL != 1 {
		goto bA
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+14)))
	if iM != 58 {
		goto bB
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bx)
	if iN != 1 {
		ae = bx
		goto k
	}
	eg = c + 12
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if eh == -1 {
		ae = bx
		goto k
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c0 != eh {
		goto bC
	}
	Fn32(m, eg)
	a = m.M
bC:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(iP+c0))) = uint8(iO)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c0 + 1
	ae = bx
	goto k
bA:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 3
	iT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iV = Fn1544(m, G+20, iT, iU)
	a = m.M
	ae = iV
	goto k
bB:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 6
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iS = Fn1544(m, G+20, iQ, iR)
	a = m.M
	ae = iS
	goto k
bu:
	Fn1255(m, b+152, c)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if em == -1 {
		goto bg
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ap = n
	aq = o
	ar = em
	as = jg
	at = g
	au = q
	av = r
	aw = h
	ax = j
	ay = i
	az = k
	aA = l
	aB = jh
	aR = w
	aC = t
	aD = u
	goto f
bt:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+13)))
	if i5 != 1 {
		goto bD
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+14)))
	if i6 != 58 {
		goto bE
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(by)
	if i7 != 1 {
		ag = by
		goto j
	}
	ek = c + 12
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if el == -1 {
		ag = by
		goto j
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c1 != el {
		goto bF
	}
	Fn32(m, ek)
	a = m.M
bF:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(i9+c1))) = uint8(i8)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c1 + 1
	ag = by
	goto j
bD:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 3
	jd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	je = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jf = Fn1544(m, H+20, jd, je)
	a = m.M
	ag = jf
	goto j
bE:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 6
	ja = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jc = Fn1544(m, H+20, ja, jb)
	a = m.M
	ag = jc
	goto j
br:
	Fn1263(m, b+152, c)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c3 == -1 {
		goto bh
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+172))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ap = jy
	aq = o
	ar = f
	as = p
	at = c3
	au = jw
	av = jz
	aw = h
	ax = j
	ay = i
	az = k
	aA = l
	aB = s
	aR = mo
	aC = jx
	aD = u
	goto f
bq:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+13)))
	if jl != 1 {
		goto bG
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(I)+14)))
	if jm != 58 {
		goto bH
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bz)
	if jn != 1 {
		ah = bz
		goto i
	}
	en = c + 12
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if eo == -1 {
		ah = bz
		goto i
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c2 != eo {
		goto bI
	}
	Fn32(m, en)
	a = m.M
bI:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(jp+c2))) = uint8(jo)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c2 + 1
	ah = bz
	goto i
bG:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 3
	jt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jv = Fn1544(m, I+20, jt, ju)
	a = m.M
	ah = jv
	goto i
bH:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 6
	jq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	js = Fn1544(m, I+20, jq, jr)
	a = m.M
	ah = js
	goto i
R:
	Fn1077(m, b+152)
	a = m.M
	eJ = eH
	eK = jC
	eL = eI
	goto bk
bJ:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(a6)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mH
	jO = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jQ
	mI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	aX = l0
	v = l1
	e = b
	aY = jP
	fL = n
	ck = f
	fM = g
	fN = q
	fO = r
	g9 = w
	fP = t
	ha = mJ
	goto E
bi:
	jM = m.G0
	eF = 16
	am = jM - eF
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = 1102220
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(am)
	jN = Fn1273(m, 1060390, am+8)
	a = m.M
	m.G0 = am + eF
	eG = 1
	bQ = jN
	bR = n
	bS = o
	bT = eG
	bU = f
	bV = p
	a7 = g
	bW = q
	bX = r
	bY = eG
	bZ = 1
	b0 = i
	b1 = ep
	b2 = s
	cI = w
	b3 = t
	b4 = u
	goto u
bj:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = my
	jC = base.B2i32(i == -1)
	if i == -1 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = i
	jD = base.B2i32(f == -1)
	if f == -1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = f
	if g != -1 {
		goto bJ
	}
	jE = m.G0
	et = 16
	aj = jE - et
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1101568
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aj)
	jF = Fn1273(m, 1060390, aj+8)
	a = m.M
	m.G0 = aj + et
	c4 = b + 436
	eu = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if ev == 0 {
		goto bM
	}
	ew = ev
	c5 = eu
bN:
	Fn1077(m, c5)
	a = m.M
	ex = ew + -1
	if ex != 0 {
		ew = ex
		c5 = c5 + 40
		goto bN
	}
bM:
	jG = *(*int32)(unsafe.Add(a, uint32(c4)))
	if jG == 0 {
		goto bO
	}
	Fn1867(m, eu)
	a = m.M
bO:
	eA = jF
bP:
	c6 = b + 424
	eB = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if eC == 0 {
		goto bQ
	}
	eD = eC
	c7 = eB
bR:
	Fn1077(m, c7)
	a = m.M
	eE = eD + -1
	if eE != 0 {
		eD = eE
		c7 = c7 + 40
		goto bR
	}
bQ:
	jL = *(*int32)(unsafe.Add(a, uint32(c6)))
	if jL == 0 {
		goto bS
	}
	Fn1867(m, eB)
	a = m.M
bS:
	eH = eA
	eI = jD
	goto R
bL:
	jJ = m.G0
	ez = 16
	al = jJ - ez
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(al))) = 1102238
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(al)
	jK = Fn1273(m, 1060390, al+8)
	a = m.M
	m.G0 = al + ez
	eA = jK
	goto bP
bK:
	jH = m.G0
	ey = 16
	ak = jH - ey
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1102228
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ak)
	jI = Fn1273(m, 1060390, ak+8)
	a = m.M
	m.G0 = ak + ey
	eH = jI
	eI = 1
	goto R
be:
	Fn1255(m, b+152, c)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eR == -1 {
		goto bT
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ap = n
	aq = j7
	ar = f
	as = p
	at = g
	au = q
	av = r
	aw = h
	ax = j
	ay = eR
	az = k
	aA = l
	aB = s
	aR = w
	aC = t
	aD = j8
	goto f
bd:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(J)+13)))
	if jW != 1 {
		goto bU
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+14)))
	if jX != 58 {
		goto bV
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bC)
	if jY != 1 {
		an = bC
		goto h
	}
	eP = c + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if eQ == -1 {
		an = bC
		goto h
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c8 != eQ {
		goto bW
	}
	Fn32(m, eP)
	a = m.M
bW:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(j0+c8))) = uint8(jZ)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c8 + 1
	an = bC
	goto h
bU:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 3
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j6 = Fn1544(m, J+20, j4, j5)
	a = m.M
	an = j6
	goto h
bV:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 6
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j3 = Fn1544(m, J+20, j1, j2)
	a = m.M
	an = j3
	goto h
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(h)
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eS = j9
	goto bf
ba:
	Fn1256(m, b+152, c)
	a = m.M
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if eV == 255 {
		goto aA
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d2)+2)) = uint8(kq)
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	*(*uint16)(unsafe.Add(a, uint32(d2))) = uint16(kr)
	mK = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = mN
	ks = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ap = n
	aq = o
	ar = f
	as = p
	at = g
	au = q
	av = r
	aw = eV
	ax = j
	ay = i
	az = ks
	aA = l
	aB = s
	aR = w
	aC = t
	aD = u
	goto f
a9:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(K)+13)))
	if ke != 1 {
		goto bX
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+14)))
	if kf != 58 {
		goto bY
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bD)
	if kg != 1 {
		ao = bD
		goto g
	}
	eT = c + 12
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if eU == -1 {
		ao = bD
		goto g
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c9 != eU {
		goto bZ
	}
	Fn32(m, eT)
	a = m.M
bZ:
	ki = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(ki+c9))) = uint8(kh)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c9 + 1
	ao = bD
	goto g
bX:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 3
	km = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ko = Fn1544(m, K+20, km, kn)
	a = m.M
	ao = ko
	goto g
bY:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 6
	kj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kl = Fn1544(m, K+20, kj, kk)
	a = m.M
	ao = kl
	goto g
at:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	fF = 3
	if kC&fF != fF {
		goto b
	}
	dm = U + 16
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = 16843009
	kD = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = 72340172838076673
	ba = kD ^ 3
	fG = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = fG + -1
	if fG != 0 {
		goto b
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if kE == 0 {
		goto b0
	}
	kF = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	Fn1867(m, kF)
	a = m.M
b0:
	Fn1867(m, ba)
	a = m.M
	goto b
az:
	Fn1101(m, U+8)
	a = m.M
	goto b
ay:
	Fn1104(m, U+8)
	a = m.M
	goto b
ax:
	Fn1101(m, U+8)
	a = m.M
	goto b
aw:
	Fn1105(m, U)
	a = m.M
	goto b
au:
	fE = base.I32_wrap_i64(dD) + -1
	goto av
ah:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+13)))
	if kN != 1 {
		goto b1
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(A)+14)))
	if fR == 125 {
		goto b2
	}
	if fR == 44 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 22
	kO = *(*int32)(unsafe.Add(a, uint32(v)+28))
	kP = *(*int32)(unsafe.Add(a, uint32(v)+32))
	kQ = Fn1544(m, A+20, kO, kP)
	a = m.M
	y = kQ
	goto e
b1:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 3
	kX = *(*int32)(unsafe.Add(a, uint32(v)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(v)+32))
	kZ = Fn1544(m, A+20, kX, kY)
	a = m.M
	y = kZ
	goto e
b3:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 21
	kU = *(*int32)(unsafe.Add(a, uint32(v)+28))
	kV = *(*int32)(unsafe.Add(a, uint32(v)+32))
	kW = Fn1544(m, A+20, kU, kV)
	a = m.M
	y = kW
	goto e
b2:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+40)))
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+40)) = uint8(cl)
	if kR != 1 {
		y = cl
		goto e
	}
	fS = v + 12
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fT == -1 {
		y = cl
		goto e
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+41)))
	dr = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if dr != fT {
		goto b4
	}
	Fn32(m, fS)
	a = m.M
b4:
	kT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*uint8)(unsafe.Add(a, uint32(kT+dr))) = uint8(kS)
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = dr + 1
	y = cl
	goto e
s:
	Fn1868(m, y)
	a = m.M
	B = aX
	R = v
	F = e
	S = cm
	C = aY
	goto a
b5:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if k9 != 3 {
		goto s
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	la = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	m.T0[la].(func(*base.Module, int32))(m, f9)
	a = m.M
	goto s
b6:
	k7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if k7 == 0 {
		goto s
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn1868(m, k8)
	a = m.M
	Fn1868(m, y)
	a = m.M
	B = aX
	R = v
	F = e
	S = cm
	C = aY
	goto a
aj:
	D = e + 152
	Fn1077(m, D)
	a = m.M
	Fn1077(m, e+192)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(D)+112))
	fX = *(*int32)(unsafe.Add(a, uint32(D)+116))
	if fX == 0 {
		goto b7
	}
	fY = fX
	ds = fW
b8:
	Fn1077(m, ds)
	a = m.M
	fZ = fY + -1
	if fZ != 0 {
		fY = fZ
		ds = ds + 40
		goto b8
	}
b7:
	k3 = *(*int32)(unsafe.Add(a, uint32(D)+108))
	if k3 == 0 {
		goto b9
	}
	Fn1867(m, fW)
	a = m.M
b9:
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+124))
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if f1 == 0 {
		goto ca
	}
	f2 = f1
	dt = f0
cb:
	Fn1077(m, dt)
	a = m.M
	f3 = f2 + -1
	if f3 != 0 {
		f2 = f3
		dt = dt + 40
		goto cb
	}
ca:
	k4 = *(*int32)(unsafe.Add(a, uint32(D)+120))
	if k4 == 0 {
		goto cc
	}
	Fn1867(m, f0)
	a = m.M
cc:
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+96))
	if f4 == 0 {
		goto cd
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Fn1867(m, k5+(f4^-1)<<2&-8)
	a = m.M
cd:
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+84))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if f6 == 0 {
		goto ce
	}
	f7 = f6
	du = f5
cf:
	Fn1066(m, du)
	a = m.M
	f8 = f7 + -1
	if f8 != 0 {
		f7 = f8
		du = du + 136
		goto cf
	}
ce:
	k6 = *(*int32)(unsafe.Add(a, uint32(D)+80))
	if k6 == 0 {
		goto cg
	}
	Fn1867(m, f5)
	a = m.M
cg:
	B = aX
	R = v
	F = e
	S = -1
	C = y
	goto a
ai:
	if y == 0 {
		B = aX
		R = v
		F = e
		S = cm
		C = aY
		goto a
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(y)))
	switch k2 {
	case 0:
		goto b6
	case 1:
		goto b5
	default:
		goto s
	}
ch:
	gb = aZ
	goto D
ag:
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = lc
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = lb
	ld = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ld
	mQ = *(*int64)(unsafe.Add(a, uint32(ga)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = mQ
	goto ch
Z:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if lk != 1 {
		goto ci
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	if gD == 93 {
		goto cj
	}
	if gD == 44 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 22
	ll = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ln = Fn1544(m, x+20, ll, lm)
	a = m.M
	z = ln
	goto d
S:
	lC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Fn1062(m, gH, lC)
	a = m.M
	z = gI
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 22
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	lA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	lB = Fn1544(m, x+20, lz, lA)
	a = m.M
	gI = lB
	goto S
ci:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 2
	lw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	lx = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ly = Fn1544(m, x+20, lw, lx)
	a = m.M
	z = ly
	goto d
ck:
	gG = 12
	Fn1056(m, l1+gG)
	a = m.M
	Fn1147(m, x+gG, l1)
	a = m.M
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	if gH == 1 {
		goto y
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+13)))
	if lr != 1 {
		goto y
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(x)+14)))
	if ls&255 != 93 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 21
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	lu = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	lv = Fn1544(m, x+20, lt, lu)
	a = m.M
	gI = lv
	goto S
cj:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(cF)
	if lo != 1 {
		z = cF
		goto d
	}
	gE = l1 + 12
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF == -1 {
		z = cF
		goto d
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if dx != gF {
		goto cl
	}
	Fn32(m, gE)
	a = m.M
cl:
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(lq+dx))) = uint8(lp)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dx + 1
	z = cF
	goto d
ac:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if lM != 3 {
		goto l
	}
	gY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	m.T0[lN].(func(*base.Module, int32))(m, gY)
	a = m.M
	goto l
ab:
	lK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if lK == 0 {
		goto l
	}
	lL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn1868(m, lL)
	a = m.M
	goto l
aa:
	if z == 0 {
		base.MemoryCopy(m, b+20, gJ, int32(116))
		gK = b + 276
		lF = *(*int32)(unsafe.Add(a, uint32(gK)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = lF
		mT = *(*int64)(unsafe.Add(a, uint32(gK)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = mT
		B = l0
		R = l1
		F = b
		S = cE
		C = bi
		goto a
	}
	E = b + 152
	Fn1077(m, E)
	a = m.M
	Fn1077(m, b+192)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(E)+112))
	gM = *(*int32)(unsafe.Add(a, uint32(E)+116))
	if gM == 0 {
		goto cm
	}
	gN = gM
	dz = gL
cn:
	Fn1077(m, dz)
	a = m.M
	gO = gN + -1
	if gO != 0 {
		gN = gO
		dz = dz + 40
		goto cn
	}
cm:
	lG = *(*int32)(unsafe.Add(a, uint32(E)+108))
	if lG == 0 {
		goto co
	}
	Fn1867(m, gL)
	a = m.M
co:
	gP = *(*int32)(unsafe.Add(a, uint32(E)+124))
	gQ = *(*int32)(unsafe.Add(a, uint32(E)+128))
	if gQ == 0 {
		goto cp
	}
	gR = gQ
	dA = gP
cq:
	Fn1077(m, dA)
	a = m.M
	gS = gR + -1
	if gS != 0 {
		gR = gS
		dA = dA + 40
		goto cq
	}
cp:
	lH = *(*int32)(unsafe.Add(a, uint32(E)+120))
	if lH == 0 {
		goto cr
	}
	Fn1867(m, gP)
	a = m.M
cr:
	gT = *(*int32)(unsafe.Add(a, uint32(E)+96))
	if gT == 0 {
		goto cs
	}
	lI = *(*int32)(unsafe.Add(a, uint32(E)+92))
	Fn1867(m, lI+(gT^-1)<<2&-8)
	a = m.M
cs:
	gU = *(*int32)(unsafe.Add(a, uint32(E)+84))
	gV = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if gV == 0 {
		goto ct
	}
	gW = gV
	dB = gU
cu:
	Fn1066(m, dB)
	a = m.M
	gX = gW + -1
	if gX != 0 {
		gW = gX
		dB = dB + 136
		goto cu
	}
ct:
	lJ = *(*int32)(unsafe.Add(a, uint32(E)+80))
	if lJ == 0 {
		goto cv
	}
	Fn1867(m, gU)
	a = m.M
cv:
	B = l0
	R = l1
	F = b
	S = -1
	C = z
	goto a
V:
	base.MemoryCopy(m, B+4, F+20, int32(116))
	lS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+132)) = lS
	mU = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+124)) = mU
	g0 = C
	goto Y
W:
	lR = Fn1544(m, C, lO, lP)
	a = m.M
	Fn1867(m, C)
	a = m.M
	gZ = lR
	goto X
}
func Fn1508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bh, g, p, ap, aq, ar, as, at, i, au, av, aw, q, d, r, ax int32
	var ay, s, t, b, az, aA, J, K, aB, aC, L, N, aD, f, aE, O int32
	var aF, j, k, aG, bi, bj, aH, aI, aJ, aK, l, aL, aM, aN, P, aO int32
	var aP, u, aQ, Q, R, aR, n, S, v, bk, T, aS, c, e, w, h int32
	var aT, aU, U, bl, aV, V, W, aW, x, y, z, A, aX, X, Y, bm int32
	var aY, Z, B, aZ, aa, ab, C, a0, a1, a2, a3, ac, ad, bn, a4, ae int32
	var af, ag, ah, D, a5, a6, ai, a7, a8, a9, aj, E, ba, bb int32
	var bc, bd, be, bf, bo, bp, bg, bq, br int64
	var ak, o, F, G, H, I, al, am, an, ao float32
	_ = bl
	bh = m.G0
	g = bh - 336
	m.G0 = g
	if uint32(l1) < 2 {
		goto c
	}
	bc = 4611686018427387904
	bd = base.I64_extend_i32_u(l1)
	be = base.I64_div_u_s(bc, bd)
	if uint32(l1) < 4097 {
		goto k
	}
	p = 1
	ap = base.I32_clz(l1|p) ^ 31
	aq = ap - int32(uint32(ap)>>(uint(p)%32))
	i = int32(uint32(int32(int64(p<<(uint(aq)%32))+int64(int32(uint32(l1)>>(uint(aq)%32))))) >> (uint(p) % 32))
l:
	bf = be + base.I64_extend_i32_u(base.B2i32(be*bd != bc))
	au = l0 + -12
	av = l0 + 32
	aw = 0
	q = 1
	d = aw
	r = aw
m:
	ax = 0
	ay = base.B2i32(uint32(d) < uint32(l1))
	if ay == ax {
		Q = ax
		R = 1
		goto n
	}
	s = d * 12
	t = l0 + s
	b = l1 - d
	if uint32(b) < uint32(i) {
		goto d
	}
	if 2 <= uint32(b) {
		goto o
	}
	l = b
a:
	aL = 1
	u = l<<(uint(aL)%32) | aL
e:
	aQ = 1
	bg = base.I64_extend_i32_u(d)
	Q = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(u)>>(uint(aQ)%32))+d)+bg)*bf ^ (base.I64_extend_i32_u(d-int32(uint32(q)>>(uint(aQ)%32)))+bg)*bf))
	R = u
n:
	if uint32(r) < 2 {
		a8 = q
		a9 = r
		goto f
	}
	aR = d * 12
	n = q
	S = r
p:
	v = S + -1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+v))))
	if uint32(bk) < uint32(Q) {
		a8 = n
		a9 = S
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(g+4+v<<2)))
	aS = 1
	c = int32(uint32(T) >> (uint(aS) % 32))
	e = int32(uint32(n) >> (uint(aS) % 32))
	w = c + e
	if uint32(l3) < uint32(w) {
		goto q
	}
	if (T|n)&1 == 0 {
		goto r
	}
q:
	h = l0 + (d-w)*12
	if T&1 == 0 {
		goto s
	}
t:
	if n&1 != 0 {
		goto u
	}
	aU = 1
	Fn1513(m, h+c*12, e, l2, l3, base.I32_clz(e|aU)<<(uint(aU)%32)^62, 0, l5)
	a = m.M
u:
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(e) {
		goto v
	}
	U = e
w:
	if uint32(l3) < uint32(U) {
		goto b
	}
	bl = base.B2i32(uint32(e) < uint32(c))
	aV = 12
	V = h + c*aV
	W = U * aV
	if W == 0 {
		goto x
	}
	if uint32(e) < uint32(c) {
		goto y
	}
	aW = h
z:
	base.MemoryCopy(m, l2, aW, W)
x:
	x = l2 + W
	if uint32(e) < uint32(c) {
		goto A
	}
	y = V
	z = h
	A = l2
B:
	aX = 8
	al = *(*float32)(unsafe.Add(a, uint32(A+aX)))
	am = *(*float32)(unsafe.Add(a, uint32(y+aX)))
	if base.F32_eq(al, al)&base.F32_eq(am, am) == 0 {
		goto C
	}
	X = base.F32_lt(al, am)
	if X != 0 {
		goto D
	}
	Y = A
E:
	bm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bm
	bq = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(z))) = bq
	aY = 12
	Z = z + aY
	B = A + (X^1)*aY
	if B == x {
		ag = Z
		ah = x
		D = B
		goto g
	}
	aZ = y + X*12
	if aZ != l0+aR {
		y = aZ
		z = Z
		A = B
		goto B
	}
	ag = Z
	ah = x
	D = B
g:
	a5 = ah - D
	if a5 == 0 {
		goto b
	}
	base.MemoryCopy(m, ag, D, a5)
b:
	a6 = 1
	ai = w<<(uint(a6)%32) | a6
F:
	a7 = 1
	if uint32(a7) < uint32(v) {
		n = ai
		S = v
		goto p
	}
	aj = ai
	E = a7
G:
	*(*uint8)(unsafe.Add(a, uint32(g+270+E))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(g+4+E<<2))) = aj
	if ay == 0 {
		goto h
	}
	ba = 1
	q = R
	d = int32(uint32(R)>>(uint(ba)%32)) + d
	r = E + ba
	goto m
c:
	m.G0 = g + 336
	return
k:
	ar = l1 - int32(uint32(l1)>>1)
	as = 64
	if uint32(ar) < uint32(as) {
		goto H
	}
	at = as
I:
	i = at
	goto l
H:
	at = ar
	goto I
h:
	if aj&1 != 0 {
		goto c
	}
	bb = 1
	Fn1513(m, l0, l1, l2, l3, base.I32_clz(l1|bb)<<(uint(bb)%32)^62, 0, l5)
	a = m.M
	goto c
d:
	if l4 != 0 {
		goto J
	}
	if uint32(i) < uint32(b) {
		goto K
	}
	aM = b
L:
	u = aM << 1
	goto e
o:
	ak = *(*float32)(unsafe.Add(a, uint32(t+8)))
	o = *(*float32)(unsafe.Add(a, uint32(t+20)))
	if base.F32_eq(ak, ak)&base.F32_eq(o, o) == 0 {
		goto M
	}
	az = base.F32_lt(ak, o)
	if az != 0 {
		goto N
	}
	aA = 2
	if b == aA {
		l = aA
		goto a
	}
	J = 2
	F = o
	K = av + s
O:
	G = *(*float32)(unsafe.Add(a, uint32(K)))
	if base.F32_eq(F, F)&base.F32_eq(G, G) == 0 {
		goto P
	}
	if base.F32_lt(F, G) != 0 {
		f = J
		goto i
	}
	aB = J + 1
	if b != aB {
		J = aB
		F = G
		K = K + 12
		goto O
	}
Q:
	f = b
i:
	if uint32(f) < uint32(i) {
		goto d
	}
	if az == 0 {
		l = f
		goto a
	}
	aE = int32(uint32(f) >> 1)
	if aE == 0 {
		l = f
		goto a
	}
	O = f
	aF = aE
R:
	j = t
	k = au + (O*12 + s)
	aG = aF
S:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	aH = 4
	aI = j + aH
	bo = *(*int64)(unsafe.Add(a, uint32(aI)))
	aJ = k + aH
	bp = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = bp
	*(*int64)(unsafe.Add(a, uint32(aJ))) = bo
	aK = aG + -1
	if aK != 0 {
		j = j + 12
		k = k + -12
		aG = aK
		goto S
	}
	l = O
	goto a
T:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aC = 2
	if b == aC {
		O = aC
		aF = 1
		goto R
	}
	L = 2
	H = o
	N = av + s
U:
	I = *(*float32)(unsafe.Add(a, uint32(N)))
	if base.F32_eq(H, H)&base.F32_eq(I, I) == 0 {
		goto T
	}
	if base.F32_lt(H, I) == 0 {
		f = L
		goto i
	}
	aD = L + 1
	if b != aD {
		L = aD
		H = I
		N = N + 12
		goto U
	}
	goto Q
J:
	aN = 32
	if uint32(b) < uint32(aN) {
		goto V
	}
	P = aN
W:
	aO = 0
	Fn1513(m, t, P, l2, l3, aO, aO, l5)
	a = m.M
	aP = 1
	u = P<<(uint(aP)%32) | aP
	goto e
K:
	aM = i
	goto L
V:
	P = b
	goto W
f:
	aj = a8
	E = a9
	goto G
s:
	aT = 1
	Fn1513(m, h, c, l2, l3, base.I32_clz(c|aT)<<(uint(aT)%32)^62, 0, l5)
	a = m.M
	goto t
r:
	ai = w << 1
	goto F
v:
	U = c
	goto w
y:
	aW = V
	goto z
j:
	ag = af
	ah = ae
	D = l2
	goto g
C:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aa = V
	ab = x
	C = au + aR
X:
	a0 = -4
	an = *(*float32)(unsafe.Add(a, uint32(aa+a0)))
	ao = *(*float32)(unsafe.Add(a, uint32(ab+a0)))
	if base.F32_eq(an, an)&base.F32_eq(ao, ao) == 0 {
		goto Y
	}
	a1 = -12
	a2 = aa + a1
	a3 = ab + a1
	ac = base.F32_lt(an, ao)
	if ac != 0 {
		goto Z
	}
	ad = a3
aa:
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bn
	br = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(C))) = br
	a4 = 12
	ae = a3 + ac*a4
	af = a2 + (ac^1)*a4
	if af == h {
		goto j
	}
	if ae != l2 {
		aa = af
		ab = ae
		C = C + -12
		goto X
	}
	goto j
D:
	Y = y
	goto E
Y:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ad = a2
	goto aa
	goto h
}
func Fn1513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var fa, B, cw, d, aE, aF, aG, b, cx, P, u, v, C, aH, aI, fb int32
	var fc, fd, aJ, aK, aL, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, i, Q, fe, cL, cM, cN, aM, aN, D, E, F, cO, cP, cQ int32
	var cR, aO, aP, aQ, cS, R, l, aR, cT, cU, cV, ff, cW, cX, cY, cZ int32
	var c0, c1, fg, c2, c3, c4, c5, c6, fh, c7, c8, c9, da, db, dc, fi int32
	var dd, aS, de, aT, S, aU, df, aV, G, dg, dh, aW, di, dj, dk, dl int32
	var fj, dm, aX, f, T, dn, do, dp, dq, fk, U, aY, dr, w, V, aZ int32
	var fl, ds, dt, fm, a0, a1, du, dv, dw, fn, dx, a2, H, a3, I, J int32
	var dy, dz, dA, dB, a4, a5, a6, n, dC, W, a7, dD, dE, dF, fo, dG int32
	var dH, dI, dJ, dK, dL, fp, dM, dN, dO, dP, dQ, fq, dR, dS, dT, dU int32
	var dV, dW, dX, fr, dY, a8, dZ, a9, X, ba, d0, d1, K, bb, d2, bc int32
	var d3, d4, d5, d6, fs, d7, bd, d8, Y, g, d9, ea, ft, be, L, Z int32
	var x, aa, bf, fu, eb, ec, fv, bg, bh, ed, ee, ef, fw, ab, fx, c int32
	var fy, o, fz, eg, e, h, s, eh, j, k, ei, bi, ej, ek, ac, ad int32
	var el, bj, bk, em, bl, ae, en, af, bm, fA, eo, bn, fB, bo, fC, bp int32
	var fD, ep, bq, eq, er, ag, ah, es, br, bs, et, bt, ai, eu, aj, bu int32
	var fE, ev, bv, fF, bw, fG, bx, fH, ew, ex, ey, fI, fJ, p, ak, by int32
	var ez, q, eA, eB, eC, eD, fK, al, bz, bA, eE, fL, bB, bC, bD, eF int32
	var eG, y, eH, eI, am, bE, an, bF, eJ, r, eK, eL, eM, eN, fM, ao int32
	var eO, bG, bH, eP, fN, eQ, eR, bI, bJ, eS, eT, eU, ap, aq, ar, as int32
	var at, eV, au, eW, bK, bL, fO, eX, bM, bN, fP, eY, bO, eZ, e0, e1 int32
	var e2, e3, av, t, e4, aw, fQ, bP, fR, e5, e6, e7 int32
	var ax, ay, az, aA, aB, aC, bQ, bR, z, bS, bT, bU, bV, bW, bX, bY float32
	var A, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd float32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, N, cp, cq, O, cr float32
	var cs, ct, cu, cv float32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var f8, f9, ga, aD, e8, e9, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	fa = m.G0
	B = fa - 16
	m.G0 = B
	if 33 <= uint32(l1) {
		goto o
	}
	e = l0
	h = l1
c:
	if uint32(h) < 2 {
		goto a
	}
	if uint32(l3) < uint32(h+16) {
		goto b
	}
	s = int32(uint32(h) >> 1)
	if 15 < uint32(h) {
		goto p
	}
	eh = s * 12
	j = l2 + eh
	k = e + eh
	if uint32(h) <= 7 {
		goto q
	}
	b4 = *(*float32)(unsafe.Add(a, uint32(e+8)))
	b5 = *(*float32)(unsafe.Add(a, uint32(e+20)))
	if base.F32_eq(b4, b4)&base.F32_eq(b5, b5) == 0 {
		goto r
	}
	b6 = *(*float32)(unsafe.Add(a, uint32(e+32)))
	b7 = *(*float32)(unsafe.Add(a, uint32(e+44)))
	if base.F32_eq(b6, b6)&base.F32_eq(b7, b7) == 0 {
		goto s
	}
	ei = base.F32_lt(b4, b5)
	bi = e + ei*12
	b8 = *(*float32)(unsafe.Add(a, uint32(bi+8)))
	ej = base.F32_lt(b6, b7)
	if ej != 0 {
		goto t
	}
	ek = 24
u:
	ac = e + ek
	b9 = *(*float32)(unsafe.Add(a, uint32(ac+8)))
	if base.F32_eq(b8, b8)&base.F32_eq(b9, b9) == 0 {
		goto v
	}
	ad = e + (ei^1)*12
	ca = *(*float32)(unsafe.Add(a, uint32(ad+8)))
	if ej != 0 {
		goto w
	}
	el = 36
x:
	bj = e + el
	cb = *(*float32)(unsafe.Add(a, uint32(bj+8)))
	if base.F32_eq(ca, ca)&base.F32_eq(cb, cb) == 0 {
		goto y
	}
	bk = base.F32_lt(ca, cb)
	if bk != 0 {
		goto z
	}
	em = ad
A:
	bl = base.F32_lt(b8, b9)
	if bl != 0 {
		goto B
	}
	ae = em
C:
	cc = *(*float32)(unsafe.Add(a, uint32(ae+8)))
	if bl != 0 {
		goto D
	}
	en = ac
E:
	if bk != 0 {
		goto F
	}
	af = en
G:
	cd = *(*float32)(unsafe.Add(a, uint32(af+8)))
	if base.F32_eq(cc, cc)&base.F32_eq(cd, cd) == 0 {
		goto H
	}
	if bl != 0 {
		goto I
	}
	bm = bi
J:
	fA = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = fA
	gb = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gb
	eo = base.F32_lt(cc, cd)
	if eo != 0 {
		goto K
	}
	bn = ae
L:
	fB = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = fB
	gc = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = gc
	if eo != 0 {
		goto M
	}
	bo = af
N:
	fC = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = fC
	gd = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = gd
	if bk != 0 {
		goto O
	}
	bp = bj
P:
	ge = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(l2)+36)) = ge
	fD = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = fD
	ce = *(*float32)(unsafe.Add(a, uint32(k+8)))
	cf = *(*float32)(unsafe.Add(a, uint32(k+20)))
	if base.F32_eq(ce, ce)&base.F32_eq(cf, cf) == 0 {
		goto Q
	}
	cg = *(*float32)(unsafe.Add(a, uint32(k+32)))
	ch = *(*float32)(unsafe.Add(a, uint32(k+44)))
	if base.F32_eq(cg, cg)&base.F32_eq(ch, ch) == 0 {
		goto R
	}
	ep = base.F32_lt(ce, cf)
	bq = k + ep*12
	ci = *(*float32)(unsafe.Add(a, uint32(bq+8)))
	eq = base.F32_lt(cg, ch)
	if eq != 0 {
		goto S
	}
	er = 24
T:
	ag = k + er
	cj = *(*float32)(unsafe.Add(a, uint32(ag+8)))
	if base.F32_eq(ci, ci)&base.F32_eq(cj, cj) == 0 {
		goto U
	}
	ah = k + (ep^1)*12
	ck = *(*float32)(unsafe.Add(a, uint32(ah+8)))
	if eq != 0 {
		goto V
	}
	es = 36
W:
	br = k + es
	cl = *(*float32)(unsafe.Add(a, uint32(br+8)))
	if base.F32_eq(ck, ck)&base.F32_eq(cl, cl) == 0 {
		goto X
	}
	bs = base.F32_lt(ck, cl)
	if bs != 0 {
		goto Y
	}
	et = ah
Z:
	bt = base.F32_lt(ci, cj)
	if bt != 0 {
		goto aa
	}
	ai = et
ab:
	cm = *(*float32)(unsafe.Add(a, uint32(ai+8)))
	if bt != 0 {
		goto ac
	}
	eu = ag
ad:
	if bs != 0 {
		goto ae
	}
	aj = eu
af:
	cn = *(*float32)(unsafe.Add(a, uint32(aj+8)))
	if base.F32_eq(cm, cm)&base.F32_eq(cn, cn) == 0 {
		goto ag
	}
	if bt != 0 {
		goto ah
	}
	bu = bq
ai:
	fE = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = fE
	gf = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(j))) = gf
	ev = base.F32_lt(cm, cn)
	if ev != 0 {
		goto aj
	}
	bv = ai
ak:
	fF = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = fF
	gg = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = gg
	if ev != 0 {
		goto al
	}
	bw = aj
am:
	fG = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = fG
	gh = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gh
	if bs != 0 {
		goto an
	}
	bx = br
ao:
	gi = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = gi
	fH = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = fH
	p = 4
d:
	if uint32(s) <= uint32(p) {
		goto ap
	}
	ak = p
	by = p * 12
aq:
	ez = ak * 12
	q = l2 + ez
	eA = e + ez
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = eB
	gl = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(q))) = gl
	co = *(*float32)(unsafe.Add(a, uint32(q+-4)))
	N = base.F32_reinterpret_i32(eB)
	eC = base.F32_eq(N, N)
	if base.F32_eq(co, co)&eC == 0 {
		goto e
	}
	if base.F32_lt(co, N) == 0 {
		goto ar
	}
	eD = q + -12
	fK = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = fK
	gm = *(*int64)(unsafe.Add(a, uint32(q)))
	gn = *(*int64)(unsafe.Add(a, uint32(eD)))
	*(*int64)(unsafe.Add(a, uint32(q))) = gn
	if ak == 1 {
		bC = q
		bD = l2
		goto f
	}
	al = by
as:
	bz = l2 + al
	cp = *(*float32)(unsafe.Add(a, uint32(bz+-16)))
	if base.F32_eq(cp, cp)&eC == 0 {
		goto g
	}
	bA = bz + -12
	if base.F32_lt(cp, N) == 0 {
		bC = bz
		bD = bA
		goto f
	}
	eE = l2 + al + -24
	fL = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = fL
	gp = *(*int64)(unsafe.Add(a, uint32(eE)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = gp
	bB = al + -12
	if bB != 12 {
		al = bB
		goto as
	}
	bC = l2 + bB
	bD = l2
f:
	*(*int64)(unsafe.Add(a, uint32(bD))) = gm
	*(*float32)(unsafe.Add(a, uint32(bC+-4))) = N
ar:
	eF = ak + 1
	if eF != s {
		ak = eF
		by = by + 12
		goto aq
	}
ap:
	eG = s * 12
	y = l2 + eG
	eH = h - s
	if uint32(eH) <= uint32(p) {
		goto at
	}
	eI = 12
	am = p * eI
	bE = eI
	an = p
	bF = y
au:
	eJ = an * 12
	r = y + eJ
	eK = e + eG + eJ
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	*(*int32)(unsafe.Add(a, uint32(r+8))) = eL
	gq = *(*int64)(unsafe.Add(a, uint32(eK)))
	*(*int64)(unsafe.Add(a, uint32(r))) = gq
	cq = *(*float32)(unsafe.Add(a, uint32(r+-4)))
	O = base.F32_reinterpret_i32(eL)
	eM = base.F32_ne(O, O)
	if base.F32_ne(cq, cq)|eM != 0 {
		goto e
	}
	if base.F32_lt(cq, O) == 0 {
		goto av
	}
	eN = r + -12
	fM = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = fM
	gr = *(*int64)(unsafe.Add(a, uint32(r)))
	gs = *(*int64)(unsafe.Add(a, uint32(eN)))
	*(*int64)(unsafe.Add(a, uint32(r))) = gs
	if an == 1 {
		bI = r
		bJ = y
		goto h
	}
	ao = bF
	eO = bE
aw:
	bG = ao + am
	cr = *(*float32)(unsafe.Add(a, uint32(bG+-16)))
	if base.F32_ne(cr, cr)|eM != 0 {
		goto g
	}
	bH = bG + -12
	if base.F32_lt(cr, O) == 0 {
		bI = bG
		bJ = bH
		goto h
	}
	eP = ao + am + -24
	fN = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = fN
	gt = *(*int64)(unsafe.Add(a, uint32(eP)))
	*(*int64)(unsafe.Add(a, uint32(bH))) = gt
	eQ = ao + -12
	eR = eO + 12
	if am != eR {
		ao = eQ
		eO = eR
		goto aw
	}
	bI = eQ + am
	bJ = y
h:
	*(*int64)(unsafe.Add(a, uint32(bJ))) = gr
	*(*float32)(unsafe.Add(a, uint32(bI+-4))) = O
av:
	eS = an + 1
	if eS != eH {
		bE = bE + -12
		an = eS
		bF = bF + 12
		goto au
	}
at:
	eT = -12
	eU = h*12 + eT
	ap = e
	aq = l2
	ar = y + eT
	as = l2 + eU
	at = e + eU
	eV = s
	au = y
ax:
	eW = 8
	cs = *(*float32)(unsafe.Add(a, uint32(aq+eW)))
	ct = *(*float32)(unsafe.Add(a, uint32(au+eW)))
	if base.F32_eq(cs, cs)&base.F32_eq(ct, ct) == 0 {
		goto ay
	}
	bK = base.F32_lt(cs, ct)
	if bK != 0 {
		goto az
	}
	bL = aq
aA:
	fO = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = fO
	gu = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = gu
	eX = 8
	cu = *(*float32)(unsafe.Add(a, uint32(ar+eX)))
	cv = *(*float32)(unsafe.Add(a, uint32(as+eX)))
	if base.F32_eq(cu, cu)&base.F32_eq(cv, cv) == 0 {
		goto aB
	}
	bM = base.F32_lt(cu, cv)
	if bM != 0 {
		goto aC
	}
	bN = as
aD:
	fP = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = fP
	gv = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(at))) = gv
	eY = -12
	bO = ap + 12
	if bM != 0 {
		goto aE
	}
	eZ = 0
aF:
	e0 = ar + eZ
	if bM != 0 {
		goto aG
	}
	e1 = -12
aH:
	e2 = as + e1
	e3 = 12
	av = au + bK*e3
	t = aq + (bK^1)*e3
	e4 = eV + -1
	if e4 != 0 {
		ap = bO
		aq = t
		ar = e0
		as = e2
		at = at + eY
		eV = e4
		au = av
		goto ax
	}
	aw = e0 + 12
	if h&1 == 0 {
		e6 = t
		e7 = av
		goto aI
	}
	fQ = base.B2i32(uint32(t) < uint32(aw))
	if uint32(t) < uint32(aw) {
		goto aJ
	}
	bP = av
aK:
	fR = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = fR
	gw = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = gw
	e5 = 12
	e6 = t + fQ*e5
	e7 = av + base.B2i32(uint32(aw) <= uint32(t))*e5
aI:
	if e6 != aw {
		goto aL
	}
	if e7 == e2+12 {
		goto a
	}
aL:
	Fn92(m, 1071636, 153, 1071712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = B + 16
	return
e:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = l2 + -12
	d = l0
	aE = l1
	aF = l4
	aG = l5
aM:
	if aF == 0 {
		eg = aE
		goto i
	}
	b = aE
	cx = aF
aN:
	P = int32(uint32(b) >> 3)
	u = d + P*84
	v = d + P*48
	if uint32(b) < 64 {
		goto aO
	}
	if uint32(P) < 8 {
		aJ = d
		aK = v
		aL = u
		goto aP
	}
	C = int32(uint32(P) >> 3)
	aH = C * 48
	aI = C * 84
	fb = Fn1509(m, d, d+aH, d+aI, C)
	a = m.M
	fc = Fn1509(m, v, v+aH, v+aI, C)
	a = m.M
	fd = Fn1509(m, u, u+aH, u+aI, C)
	a = m.M
	aJ = fb
	aK = fc
	aL = fd
aP:
	cy = 8
	ax = *(*float32)(unsafe.Add(a, uint32(aK+cy)))
	cz = base.F32_eq(ax, ax)
	ay = *(*float32)(unsafe.Add(a, uint32(aJ+cy)))
	cA = base.F32_eq(ay, ay)
	if cz&cA == 0 {
		goto aQ
	}
	az = *(*float32)(unsafe.Add(a, uint32(aL+8)))
	cB = base.F32_eq(az, az)
	if cB&cA == 0 {
		goto aR
	}
	cC = base.F32_lt(ax, ay)
	if cC^base.F32_lt(az, ay) != 0 {
		cE = aJ
		goto aS
	}
	if cB&cz == 0 {
		goto aT
	}
	if cC^base.F32_lt(az, ax) != 0 {
		goto aU
	}
	cD = aK
aV:
	cE = cD
aS:
	i = cE
j:
	Q = cx + -1
	fe = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fe
	fS = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(B))) = fS
	cL = base.I32_div_u_s(i-d, int32(12))
	if aG == 0 {
		goto aW
	}
	cM = 8
	bQ = *(*float32)(unsafe.Add(a, uint32(i+cM)))
	bR = *(*float32)(unsafe.Add(a, uint32(aG+cM)))
	if base.F32_eq(bQ, bQ)&base.F32_eq(bR, bR) == 0 {
		goto aX
	}
	if base.F32_lt(bQ, bR) == 0 {
		goto k
	}
aW:
	if uint32(l3) < uint32(b) {
		goto b
	}
	cN = b * 12
	aM = l2 + cN
	aN = 0
	D = aM
	E = d
	F = cL
aY:
	cO = F + -3
	if uint32(F) < uint32(cO) {
		goto aZ
	}
	cP = cO
a0:
	cQ = d + cP*12
	if uint32(E) < uint32(cQ) {
		goto a1
	}
	aT = aN
	S = E
	aU = D
a2:
	df = d + F*12
	if uint32(df) <= uint32(S) {
		f = aT
		T = S
		dn = aU
		goto l
	}
	aV = aT
	G = S
	dg = aU
a3:
	dh = 8
	bW = *(*float32)(unsafe.Add(a, uint32(i+dh)))
	bX = *(*float32)(unsafe.Add(a, uint32(G+dh)))
	if base.F32_eq(bW, bW)&base.F32_eq(bX, bX) == 0 {
		goto a4
	}
	aW = dg + -12
	di = base.F32_lt(bW, bX)
	if di != 0 {
		goto a5
	}
	dj = aW
a6:
	dk = 12
	dl = dj + aV*dk
	fj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = fj
	fX = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(dl))) = fX
	dm = aV + di
	aX = G + dk
	if uint32(df) <= uint32(aX) {
		f = dm
		T = aX
		dn = aW
		goto l
	}
	aV = dm
	G = aX
	dg = aW
	goto a3
i:
	Fn1508(m, d, eg, l2, l3, 1, l6)
	a = m.M
	goto a
a7:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	fy = m.G0
	o = fy - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1108552
	fz = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(fz)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1108504
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ab = 1108520
	fx = m.G0
	c = fx - 32
	m.G0 = c
	if uint32(b) < uint32(g) {
		goto bc
	}
	if uint32(b) < uint32(b) {
		goto bd
	}
	aD = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(g) <= uint32(b) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	if uint32(l3) < uint32(b) {
		goto b
	}
	dx = b * 12
	a2 = l2 + dx
	H = a2
	a3 = 0
	I = cL
	J = d
bg:
	dy = I + -3
	if uint32(I) < uint32(dy) {
		goto bh
	}
	dz = dy
bi:
	dA = d + dz*12
	if uint32(J) < uint32(dA) {
		goto bj
	}
	a9 = H
	X = J
	ba = a3
bk:
	d0 = d + I*12
	if uint32(d0) <= uint32(X) {
		d8 = a9
		Y = X
		g = ba
		goto m
	}
	d1 = a9
	K = X
	bb = ba
bl:
	d2 = 8
	b2 = *(*float32)(unsafe.Add(a, uint32(K+d2)))
	b3 = *(*float32)(unsafe.Add(a, uint32(i+d2)))
	if base.F32_eq(b2, b2)&base.F32_eq(b3, b3) == 0 {
		goto bm
	}
	bc = d1 + -12
	d3 = base.F32_lt(b2, b3)
	if d3 != 0 {
		goto bn
	}
	d4 = l2
bo:
	d5 = 12
	d6 = d4 + bb*d5
	fs = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(d6)+8)) = fs
	f6 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(d6))) = f6
	d7 = bb + (d3 ^ 1)
	bd = K + d5
	if uint32(d0) <= uint32(bd) {
		d8 = bc
		Y = bd
		g = d7
		goto m
	}
	d1 = bc
	K = bd
	bb = d7
	goto bl
aO:
	cF = 8
	aA = *(*float32)(unsafe.Add(a, uint32(v+cF)))
	cG = base.F32_eq(aA, aA)
	aB = *(*float32)(unsafe.Add(a, uint32(d+cF)))
	cH = base.F32_eq(aB, aB)
	if cG&cH == 0 {
		goto a7
	}
	aC = *(*float32)(unsafe.Add(a, uint32(u+8)))
	cI = base.F32_eq(aC, aC)
	if cI&cH == 0 {
		goto a8
	}
	cJ = base.F32_lt(aA, aB)
	if cJ^base.F32_lt(aC, aB) != 0 {
		i = d
		goto j
	}
	if cI&cG == 0 {
		goto a9
	}
	if cJ^base.F32_lt(aC, aA) != 0 {
		goto bp
	}
	cK = v
bq:
	i = cK
	goto j
aT:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cD = aL
	goto aV
bp:
	cK = u
	goto bq
k:
	goto bf
br:
	U = f * 12
	if U == 0 {
		goto bs
	}
	base.MemoryCopy(m, d, l2, U)
bs:
	aY = b - f
	if b == f {
		goto n
	}
	dr = d + U
	if b == f+1 {
		a1 = 0
		goto bt
	}
	w = dr
	V = cw + cN
	aZ = 0
bu:
	fl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fl
	fZ = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(w))) = fZ
	ds = 12
	dt = aM + (aZ^1073741822)*ds
	f0 = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(w+ds))) = f0
	fm = *(*int32)(unsafe.Add(a, uint32(dt+8)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = fm
	a0 = aZ + 2
	if aY&-2 != a0 {
		w = w + 24
		V = V + -24
		aZ = a0
		goto bu
	}
	if aY&1 == 0 {
		goto n
	}
	a1 = a0
bt:
	du = 12
	dv = dr + a1*du
	dw = aM + (a1^-1)*du
	fn = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = fn
	f1 = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(dv))) = f1
n:
	if f == 0 {
		goto k
	}
	if uint32(b) < uint32(f) {
		goto ba
	}
	Fn1513(m, d+U, aY, l2, l3, Q, B, l6)
	a = m.M
	if uint32(f) < 33 {
		e = d
		h = f
		goto c
	}
	if Q == 0 {
		eg = f
		goto i
	}
	b = f
	cx = Q
	goto aN
l:
	if F == b {
		goto br
	}
	do = dn + -12
	dp = 12
	dq = do + f*dp
	fk = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = fk
	fY = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(dq))) = fY
	aN = f
	D = do
	E = T + dp
	F = b
	goto aY
a4:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	cR = 0
	aO = aN
	aP = cR
	aQ = cR
bz:
	cS = 8
	z = *(*float32)(unsafe.Add(a, uint32(i+cS)))
	R = base.F32_eq(z, z)
	l = E + aP
	bS = *(*float32)(unsafe.Add(a, uint32(l+cS)))
	if R&base.F32_eq(bS, bS) == 0 {
		goto by
	}
	aR = D + aQ
	cT = base.F32_lt(z, bS)
	if cT != 0 {
		goto bA
	}
	cU = aR + -12
bB:
	cV = cU + aO*12
	ff = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = ff
	fT = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = fT
	cW = l + 20
	bT = *(*float32)(unsafe.Add(a, uint32(cW)))
	if R&base.F32_eq(bT, bT) == 0 {
		goto bx
	}
	cX = base.F32_lt(z, bT)
	if cX != 0 {
		goto bC
	}
	cY = aR + -24
bD:
	cZ = aO + cT
	c0 = 12
	c1 = cY + cZ*c0
	fg = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = fg
	fU = *(*int64)(unsafe.Add(a, uint32(l+c0)))
	*(*int64)(unsafe.Add(a, uint32(c1))) = fU
	c2 = l + 32
	bU = *(*float32)(unsafe.Add(a, uint32(c2)))
	if R&base.F32_eq(bU, bU) == 0 {
		goto bw
	}
	c3 = base.F32_lt(z, bU)
	if c3 != 0 {
		goto bE
	}
	c4 = aR + -36
bF:
	c5 = cZ + cX
	c6 = c4 + c5*12
	fh = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = fh
	fV = *(*int64)(unsafe.Add(a, uint32(l+24)))
	*(*int64)(unsafe.Add(a, uint32(c6))) = fV
	c7 = l + 44
	bV = *(*float32)(unsafe.Add(a, uint32(c7)))
	if R&base.F32_eq(bV, bV) == 0 {
		goto bv
	}
	c8 = aQ + -48
	c9 = base.F32_lt(z, bV)
	if c9 != 0 {
		goto bG
	}
	da = c8 + D
bH:
	db = c5 + c3
	dc = da + db*12
	fi = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = fi
	fW = *(*int64)(unsafe.Add(a, uint32(l+36)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = fW
	dd = db + c9
	aS = aP + 48
	de = E + aS
	if uint32(de) < uint32(cQ) {
		aO = dd
		aP = aS
		aQ = c8
		goto bz
	}
	aT = dd
	S = de
	aU = D - aS
	goto a2
aZ:
	cP = 0
	goto a0
bA:
	cU = l2
	goto bB
bC:
	cY = l2
	goto bD
bE:
	c4 = l2
	goto bF
bG:
	da = l2
	goto bH
a5:
	dj = l2
	goto a6
bI:
	be = g * 12
	if be == 0 {
		goto bJ
	}
	base.MemoryCopy(m, d, l2, be)
bJ:
	if b == g {
		goto a
	}
	L = b - g
	Z = d + be
	if b == g+1 {
		bh = 0
		goto bK
	}
	x = Z
	aa = cw + dx
	bf = 0
bL:
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fu
	f8 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(x))) = f8
	eb = 12
	ec = a2 + (bf^1073741822)*eb
	f9 = *(*int64)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(x+eb))) = f9
	fv = *(*int32)(unsafe.Add(a, uint32(ec+8)))
	*(*int32)(unsafe.Add(a, uint32(x+20))) = fv
	bg = bf + 2
	if L&-2 != bg {
		x = x + 24
		aa = aa + -24
		bf = bg
		goto bL
	}
	if L&1 == 0 {
		goto bM
	}
	bh = bg
bK:
	ed = 12
	ee = Z + bh*ed
	ef = a2 + (bh^-1)*ed
	fw = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	*(*int32)(unsafe.Add(a, uint32(ee)+8)) = fw
	ga = *(*int64)(unsafe.Add(a, uint32(ef)))
	*(*int64)(unsafe.Add(a, uint32(ee))) = ga
bM:
	if uint32(b) < uint32(g) {
		goto bb
	}
	if uint32(L) < 33 {
		e = Z
		h = L
		goto c
	}
	d = Z
	aE = L
	aF = Q
	aG = 0
	goto aM
m:
	if I == b {
		goto bI
	}
	d9 = 12
	ea = l2 + g*d9
	ft = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = ft
	f7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(ea))) = f7
	H = d8 + -12
	a3 = g + 1
	I = b
	J = Y + d9
	goto bg
bm:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	dB = 0
	a4 = a3
	a5 = dB
	a6 = dB
bR:
	n = J + a5
	dC = 8
	bY = *(*float32)(unsafe.Add(a, uint32(n+dC)))
	A = *(*float32)(unsafe.Add(a, uint32(i+dC)))
	W = base.F32_eq(A, A)
	if base.F32_eq(bY, bY)&W == 0 {
		goto bQ
	}
	a7 = H + a6
	dD = base.F32_lt(bY, A)
	if dD != 0 {
		goto bS
	}
	dE = l2
bT:
	dF = dE + a4*12
	fo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = fo
	f2 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(dF))) = f2
	dG = n + 20
	bZ = *(*float32)(unsafe.Add(a, uint32(dG)))
	if base.F32_eq(bZ, bZ)&W == 0 {
		goto bP
	}
	dH = base.F32_lt(bZ, A)
	if dH != 0 {
		goto bU
	}
	dI = l2
bV:
	dJ = a4 + (dD ^ 1)
	dK = 12
	dL = dI + dJ*dK
	fp = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = fp
	f3 = *(*int64)(unsafe.Add(a, uint32(n+dK)))
	*(*int64)(unsafe.Add(a, uint32(dL))) = f3
	dM = n + 32
	b0 = *(*float32)(unsafe.Add(a, uint32(dM)))
	if base.F32_eq(b0, b0)&W == 0 {
		goto bO
	}
	dN = base.F32_lt(b0, A)
	if dN != 0 {
		goto bW
	}
	dO = l2
bX:
	dP = dJ + (dH ^ 1)
	dQ = dO + dP*12
	fq = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = fq
	f4 = *(*int64)(unsafe.Add(a, uint32(n+24)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = f4
	dR = n + 44
	b1 = *(*float32)(unsafe.Add(a, uint32(dR)))
	if base.F32_eq(b1, b1)&W == 0 {
		goto bN
	}
	dS = a6 + -48
	dT = base.F32_lt(b1, A)
	if dT != 0 {
		goto bY
	}
	dU = l2
bZ:
	dV = 1
	dW = dP + (dN ^ dV)
	dX = dU + dW*12
	fr = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = fr
	f5 = *(*int64)(unsafe.Add(a, uint32(n+36)))
	*(*int64)(unsafe.Add(a, uint32(dX))) = f5
	dY = dW + (dT ^ dV)
	a8 = a5 + 48
	dZ = J + a8
	if uint32(dZ) < uint32(dA) {
		a4 = dY
		a5 = a8
		a6 = dS
		goto bR
	}
	a9 = H - a8
	X = dZ
	ba = dY
	goto bk
bh:
	dz = 0
	goto bi
bS:
	dE = a7 + -12
	goto bT
bU:
	dI = a7 + -24
	goto bV
bW:
	dO = a7 + -36
	goto bX
bY:
	dU = dS + H
	goto bZ
bn:
	d4 = bc
	goto bo
be:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	e9 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e9 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e9 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	e8 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e8 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e8 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = fI
	gj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gj
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = fJ
	gk = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = gk
	p = 1
	goto d
p:
	ew = 12
	ex = l2 + h*ew
	Fn1511(m, e, l2, ex)
	a = m.M
	ey = s * ew
	Fn1511(m, e+ey, l2+ey, ex+96)
	a = m.M
	p = 8
	goto d
H:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ek = 36
	goto u
w:
	el = 24
	goto x
z:
	em = ac
	goto A
B:
	ae = bi
	goto C
D:
	en = ad
	goto E
F:
	af = bj
	goto G
I:
	bm = ac
	goto J
K:
	bn = af
	goto L
M:
	bo = ae
	goto N
O:
	bp = ad
	goto P
ag:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	er = 36
	goto T
V:
	es = 24
	goto W
Y:
	et = ag
	goto Z
aa:
	ai = bq
	goto ab
ac:
	eu = ah
	goto ad
ae:
	aj = br
	goto af
ah:
	bu = ag
	goto ai
aj:
	bv = aj
	goto ak
al:
	bw = ai
	goto am
an:
	bx = ah
	goto ao
aB:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	bL = au
	goto aA
aC:
	bN = ar
	goto aD
aE:
	eZ = eY
	goto aF
aG:
	e1 = 0
	goto aH
aJ:
	bP = t
	goto aK
}
func Fn1763(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
