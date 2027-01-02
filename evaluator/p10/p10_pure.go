package p10

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p9"
	"unsafe"
)

func Fn53(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dm, b, at, bN, A, au, G, bO, dn, c, bP, do, bQ, av, bR, aw int32
	var ax, dp, dq, dr, ds, bS, bT, w, dt, du, bU, bV, dv, dw, dx, ay int32
	var H, bW, I, J, bX, dy, d, az, bY, bZ, dz, b0, aA, b1, aB, aC int32
	var dA, dB, dC, dD, dE, dF, dG, K, aD, L, b2, B, dH, e, N, dI int32
	var f, aE, b3, b4, dJ, b5, aF, b6, aG, aH, dK, dL, dM, dN, dO, dP int32
	var dQ, O, aI, P, aJ, x, C, y, b7, Q, b8, dR, g, aK, b9, ca int32
	var dS, cb, aL, cc, aM, aN, dT, dU, dV, dW, dX, cd, dY, ce, dZ, aO int32
	var R, S, cf, d0, h, aP, cg, ch, d1, ci, aQ, cj, aR, aS, d2, d3 int32
	var d4, d5, d6, d7, ck, aT, cl, T, d8, cm, cn, d9, ea, aU, U, co int32
	var V, W, cp, eb, i, aV, cq, cr, ec, cs, aW, ct, aX, aY, ed, ee int32
	var ef, eg, eh, ei, ej, X, aZ, Y, cu, D, ek, j, Z, el, k, a0 int32
	var cv, cw, em, cx, a1, cy, a2, a3, en, eo, ep, eq, er, es, et, aa int32
	var a4, ab, a5, ac, ad, a6, cz, z, l, a7, ae, cA, eu, n, a8, cB int32
	var cC, ev, cD, a9, cE, ba, bb, ew, ex, ey, ez, eA, cF, eB, cG, eC int32
	var bc, af, ag, cH, eD, o, bd, cI, cJ, eE, cK, be, cL, bf, bg, eF int32
	var eG, eH, eI, eJ, eK, bh, ah, cM, p, eL, eM, bi, ai, eN, q, bj int32
	var cN, cO, eO, cP, bk, cQ, bl, bm, eP, eQ, eR, eS, eT, eU, eV, bn int32
	var cR, aj, cS, eW, eX, eY, bo, cT, ak, eZ, r, bp, cU, cV, e0, cW int32
	var bq, cX, br, bs, e1, e2, e3, e4, e5, e6, cY, bt, bu, cZ, c0, e7 int32
	var e8, e9, fa, bv, bw, al, c1, am, c2, fb, s, bx, c3, c4, fc, c5 int32
	var by, c6, bz, bA, fd, fe, ff, fg, fh, fi, an, bB, c7, c8, E, c9 int32
	var fj, t, ao, fk, u, bC, da, db, fl, dc, bD, dd, bE, bF, fm, fn int32
	var fo, fp, fq, fr, fs, bG, ap, de, aq, bH, bI, df, ar, F, as, dg int32
	var ft, v, bJ, dh, di, fu, dj, bK, dk, bL, bM, fv, fw, fx, fy, fz int32
	var fA, dl int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	_, _, _, _, _ = dt, d8, eL, eW, e8
	dm = m.G0
	b = dm - 16
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 0 {
		goto v
	}
	if bN == -1 {
		goto w
	}
v:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	if at != 0 {
		goto f
	}
	if A == 0 {
		goto x
	}
	aO = au
	R = 0
y:
	if 29 < uint32(aO-R) {
		ck = aO
		aT = R
		goto g
	}
	S = b + 4
	cf = 30
	d0 = m.G0
	h = d0 - 16
	m.G0 = h
	aP = cf + R
	if uint32(cf) <= uint32(aP) {
		goto z
	}
	cg = 0
	Fn27(m, cg, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 16
	return
a:
	if bN == -1 {
		ar = z
		F = l
		goto b
	}
	if A == 0 {
		bc = z
		af = l
		goto i
	}
	if z != l {
		cF = a7
		goto j
	}
	ae = b + 4
	cA = 1
	eu = m.G0
	n = eu - 16
	m.G0 = n
	a8 = cA + z
	if uint32(cA) <= uint32(a8) {
		goto A
	}
	cB = 0
	Fn27(m, cB, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if A == 0 {
		z = x
		l = y
		a7 = C
		goto a
	}
	if x != y {
		cd = C
		goto k
	}
	Q = b + 4
	b8 = 1
	dR = m.G0
	g = dR - 16
	m.G0 = g
	aK = b8 + x
	if uint32(b8) <= uint32(aK) {
		goto C
	}
	b9 = 0
	Fn27(m, b9, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
x:
	z = au
	l = 0
	a7 = 1
	goto a
f:
	G = b + 4
	bO = 43
	dn = m.G0
	c = dn - 16
	m.G0 = c
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	do = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bQ = bP << 1
	if uint32(bO) < uint32(bQ) {
		goto E
	}
	av = bO
F:
	bR = 8
	if uint32(bR) < uint32(av) {
		goto G
	}
	aw = bR
H:
	ax = 1
	Fn49(m, c+4, bP, do, aw, ax, ax)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dp != ax {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27(m, dq, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if at == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	goto f
J:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = bS + bT
	dt = 0
	fB = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(w))) = fB
	fC = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fD
	fE = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fE
	fF = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = fF
	du = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(w)+39)) = du
	bU = bT + 43
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	dx = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = dv
	H = bU
	bW = bS
	I = bV
K:
	if 4 < uint32(ay-H) {
		K = ay
		aD = H
		L = bW
		goto l
	}
	J = b + 4
	bX = 5
	dy = m.G0
	d = dy - 16
	m.G0 = d
	az = bX + H
	if uint32(bX) <= uint32(az) {
		goto L
	}
	bY = 0
	Fn27(m, bY, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	av = bQ
	goto F
G:
	aw = av
	goto H
I:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ds
	m.G0 = c + 16
	goto J
l:
	b2 = L + aD
	*(*uint8)(unsafe.Add(a, uint32(b2)+4)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(b2))) = dx
	B = aD + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	e = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(e) <= uint32(K-B) {
		goto M
	}
	N = b + 4
	dI = m.G0
	f = dI - 16
	m.G0 = f
	aE = e + B
	if uint32(e) <= uint32(aE) {
		goto N
	}
	b3 = 0
	Fn27(m, b3, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = dE
	aD = dG
	L = dF
	goto l
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	dz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b0 = bZ << 1
	if uint32(az) < uint32(b0) {
		goto P
	}
	aA = az
Q:
	b1 = 8
	if uint32(b1) < uint32(aA) {
		goto R
	}
	aB = b1
S:
	aC = 1
	Fn49(m, d+4, bZ, dz, aB, aC, aC)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dA != aC {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, dB, dC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aA = b0
	goto Q
R:
	aB = aA
	goto S
T:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = dD
	m.G0 = d + 16
	goto O
c:
	y = aJ + e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	b7 = I + 8
	if b7 == bV+at<<3 {
		goto B
	}
	ay = x
	H = y
	bW = C
	I = b7
	goto K
m:
	if e == 0 {
		aJ = O
		x = aI
		C = P
		goto c
	}
	base.MemoryCopy(m, P+O, dH, e)
	aJ = O
	x = aI
	C = P
	goto c
M:
	if e == 0 {
		aJ = B
		x = K
		C = L
		goto c
	}
	O = B
	aI = K
	P = L
	goto m
U:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = dQ
	aI = dP
	P = dO
	goto m
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b5 = b4 << 1
	if uint32(aE) < uint32(b5) {
		goto V
	}
	aF = aE
W:
	b6 = 8
	if uint32(b6) < uint32(aF) {
		goto X
	}
	aG = b6
Y:
	aH = 1
	Fn49(m, f+4, b4, dJ, aG, aH, aH)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dK != aH {
		goto Z
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, dL, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aF = b5
	goto W
X:
	aG = aF
	goto Y
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = aG
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dN
	m.G0 = f + 16
	goto U
k:
	dY = 10
	*(*uint8)(unsafe.Add(a, uint32(cd+y))) = uint8(dY)
	ce = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = dZ
	R = ce
	goto y
aa:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = dX
	goto k
C:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cb = ca << 1
	if uint32(aK) < uint32(cb) {
		goto ab
	}
	aL = aK
ac:
	cc = 8
	if uint32(cc) < uint32(aL) {
		goto ad
	}
	aM = cc
ae:
	aN = 1
	Fn49(m, g+4, ca, dS, aM, aN, aN)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dT != aN {
		goto af
	}
	dU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, dU, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aL = cb
	goto ac
ad:
	aM = aL
	goto ae
af:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dW
	m.G0 = g + 16
	goto aa
g:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = cl + aT
	d8 = 0
	fG = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(T))) = fG
	fH = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = fI
	fJ = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(T)+22)) = fJ
	cm = aT + 30
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	ea = *(*int32)(unsafe.Add(a, _consts[7]))
	aU = ck
	U = cm
	co = cl
	V = cn
ag:
	if 4 < uint32(aU-U) {
		X = aU
		aZ = U
		Y = co
		goto n
	}
	W = b + 4
	cp = 5
	eb = m.G0
	i = eb - 16
	m.G0 = i
	aV = cp + U
	if uint32(cp) <= uint32(aV) {
		goto ah
	}
	cq = 0
	Fn27(m, cq, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ck = d6
	aT = d7
	goto g
z:
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	d1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ci = ch << 1
	if uint32(aP) < uint32(ci) {
		goto aj
	}
	aQ = aP
ak:
	cj = 8
	if uint32(cj) < uint32(aQ) {
		goto al
	}
	aR = cj
am:
	aS = 1
	Fn49(m, h+4, ch, d1, aR, aS, aS)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d2 != aS {
		goto an
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, d3, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aQ = ci
	goto ak
al:
	aR = aQ
	goto am
an:
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = aR
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = d5
	m.G0 = h + 16
	goto ai
ao:
	z = ac
	l = a6
	a7 = ad
	goto a
n:
	cu = Y + aZ
	*(*uint8)(unsafe.Add(a, uint32(cu)+4)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(cu))) = ea
	D = aZ + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	ek = *(*int32)(unsafe.Add(a, uint32(V)))
	j = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if uint32(j) <= uint32(X-D) {
		goto ap
	}
	Z = b + 4
	el = m.G0
	k = el - 16
	m.G0 = k
	a0 = j + D
	if uint32(j) <= uint32(a0) {
		goto aq
	}
	cv = 0
	Fn27(m, cv, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = eh
	aZ = ej
	Y = ei
	goto n
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	ec = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cs = cr << 1
	if uint32(aV) < uint32(cs) {
		goto as
	}
	aW = aV
at:
	ct = 8
	if uint32(ct) < uint32(aW) {
		goto au
	}
	aX = ct
av:
	aY = 1
	Fn49(m, i+4, cr, ec, aX, aY, aY)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ed != aY {
		goto aw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, ee, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aW = cs
	goto at
au:
	aX = aW
	goto av
aw:
	eg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = aX
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eg
	m.G0 = i + 16
	goto ar
d:
	a6 = a5 + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	cz = V + 8
	if cz != cn+A<<3 {
		aU = ac
		U = a6
		co = ad
		V = cz
		goto ag
	}
	goto ao
o:
	if j == 0 {
		a5 = aa
		ac = a4
		ad = ab
		goto d
	}
	base.MemoryCopy(m, ab+aa, ek, j)
	a5 = aa
	ac = a4
	ad = ab
	goto d
ap:
	if j == 0 {
		a5 = D
		ac = X
		ad = Y
		goto d
	}
	aa = D
	a4 = X
	ab = Y
	goto o
ax:
	er = *(*int32)(unsafe.Add(a, uint32(b)+8))
	es = *(*int32)(unsafe.Add(a, uint32(b)+4))
	et = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = et
	a4 = es
	ab = er
	goto o
aq:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	em = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cx = cw << 1
	if uint32(a0) < uint32(cx) {
		goto ay
	}
	a1 = a0
az:
	cy = 8
	if uint32(cy) < uint32(a1) {
		goto aA
	}
	a2 = cy
aB:
	a3 = 1
	Fn49(m, k+4, cw, em, a2, a3, a3)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if en != a3 {
		goto aC
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, eo, ep)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	a1 = cx
	goto az
aA:
	a2 = a1
	goto aB
aC:
	eq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = eq
	m.G0 = k + 16
	goto ax
b:
	if ar != F {
		goto p
	}
	as = b + 4
	dg = 1
	ft = m.G0
	v = ft - 16
	m.G0 = v
	bJ = dg + ar
	if uint32(dg) <= uint32(bJ) {
		goto aD
	}
	dh = 0
	Fn27(m, dh, dh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 48 < uint32(bc-af) {
		bh = bc
		ah = af
		goto q
	}
	ag = b + 4
	cH = 49
	eD = m.G0
	o = eD - 16
	m.G0 = o
	bd = cH + af
	if uint32(cH) <= uint32(bd) {
		goto aE
	}
	cI = 0
	Fn27(m, cI, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eB = 10
	*(*uint8)(unsafe.Add(a, uint32(cF+l))) = uint8(eB)
	cG = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG
	eC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = eC
	af = cG
	goto i
aF:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cF = eA
	goto j
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	ev = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cD = cC << 1
	if uint32(a8) < uint32(cD) {
		goto aG
	}
	a9 = a8
aH:
	cE = 8
	if uint32(cE) < uint32(a9) {
		goto aI
	}
	ba = cE
aJ:
	bb = 1
	Fn49(m, n+4, cC, ev, ba, bb, bb)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ew != bb {
		goto aK
	}
	ex = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, ex, ey)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	a9 = cD
	goto aH
aI:
	ba = a9
	goto aJ
aK:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ez
	m.G0 = n + 16
	goto aF
q:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = cM + ah
	eL = 0
	fK = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(p))) = fK
	fL = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fN
	fO = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fO
	fP = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = fP
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(p)+48)) = uint8(eM)
	bi = ah + 49
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	if 4 < uint32(bh-bi) {
		bn = cM
		cR = bh
		aj = bi
		goto r
	}
	ai = b + 4
	eN = m.G0
	q = eN - 16
	m.G0 = q
	bj = ah + 54
	if 5 <= uint32(bj) {
		goto aL
	}
	cN = 0
	Fn27(m, cN, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = eJ
	ah = eK
	goto q
aE:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	eE = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cK = cJ << 1
	if uint32(bd) < uint32(cK) {
		goto aN
	}
	be = bd
aO:
	cL = 8
	if uint32(cL) < uint32(be) {
		goto aP
	}
	bf = cL
aQ:
	bg = 1
	Fn49(m, o+4, cJ, eE, bf, bg, bg)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if eF != bg {
		goto aR
	}
	eG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn27(m, eG, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	be = cK
	goto aO
aP:
	bf = be
	goto aQ
aR:
	eI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bf
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = eI
	m.G0 = o + 16
	goto aM
r:
	cS = bn + aj
	eW = 0
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(cS)+4)) = uint8(eX)
	eY = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cS))) = eY
	bo = aj + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	if 3 < uint32(cR-bo) {
		cY = bn
		bt = bo
		goto s
	}
	cT = 4
	ak = b + cT
	eZ = m.G0
	r = eZ - 16
	m.G0 = r
	bp = aj + 9
	if uint32(cT) <= uint32(bp) {
		goto aS
	}
	cU = 0
	Fn27(m, cU, cU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = eU
	cR = eT
	aj = eV
	goto r
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	eO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cP = cO << 1
	if uint32(bj) < uint32(cP) {
		goto aU
	}
	bk = bj
aV:
	cQ = 8
	if uint32(cQ) < uint32(bk) {
		goto aW
	}
	bl = cQ
aX:
	bm = 1
	Fn49(m, q+4, cO, eO, bl, bm, bm)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eP != bm {
		goto aY
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, eQ, eR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bk = cP
	goto aV
aW:
	bl = bk
	goto aX
aY:
	eS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = eS
	m.G0 = q + 16
	goto aT
s:
	*(*int32)(unsafe.Add(a, uint32(cY+bt))) = 1886152040
	bu = bt + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if c0 == 0 {
		ar = cZ
		F = bu
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e8 = 0
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	fa = *(*int32)(unsafe.Add(a, _consts[7]))
	bv = e7
	bw = cZ
	al = bu
	c1 = c0 << 2
aZ:
	if 4 < uint32(bw-al) {
		an = bw
		bB = al
		goto t
	}
	am = b + 4
	c2 = 5
	fb = m.G0
	s = fb - 16
	m.G0 = s
	bx = c2 + al
	if uint32(c2) <= uint32(bx) {
		goto a0
	}
	c3 = 0
	Fn27(m, c3, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cY = e5
	bt = e6
	goto s
aS:
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cW = cV << 1
	if uint32(bp) < uint32(cW) {
		goto a2
	}
	bq = bp
a3:
	cX = 8
	if uint32(cX) < uint32(bq) {
		goto a4
	}
	br = cX
a5:
	bs = 1
	Fn49(m, r+4, cV, e0, br, bs, bs)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e1 != bs {
		goto a6
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn27(m, e2, e3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	bq = cW
	goto a3
a4:
	br = bq
	goto a5
a6:
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = br
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = e4
	m.G0 = r + 16
	goto a1
a7:
	ar = aq
	F = bI
	goto b
t:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c8 = c7 + bB
	*(*uint8)(unsafe.Add(a, uint32(c8)+4)) = uint8(e9)
	*(*int32)(unsafe.Add(a, uint32(c8))) = fa
	E = bB + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	c9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	fj = *(*int32)(unsafe.Add(a, uint32(c9)))
	t = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if uint32(t) <= uint32(an-E) {
		goto a8
	}
	ao = b + 4
	fk = m.G0
	u = fk - 16
	m.G0 = u
	bC = t + E
	if uint32(t) <= uint32(bC) {
		goto a9
	}
	da = 0
	Fn27(m, da, da)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = fh
	bB = fi
	goto t
a0:
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	fc = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c5 = c4 << 1
	if uint32(bx) < uint32(c5) {
		goto bb
	}
	by = bx
bc:
	c6 = 8
	if uint32(c6) < uint32(by) {
		goto bd
	}
	bz = c6
be:
	bA = 1
	Fn49(m, s+4, c4, fc, bz, bA, bA)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fd != bA {
		goto bf
	}
	fe = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, fe, ff)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	by = c5
	goto bc
bd:
	bz = by
	goto be
bf:
	fg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = bz
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = fg
	m.G0 = s + 16
	goto ba
e:
	bI = bH + t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	df = c1 + -4
	if df != 0 {
		bv = bv + 4
		bw = aq
		al = bI
		c1 = df
		goto aZ
	}
	goto a7
u:
	if t == 0 {
		aq = bG
		bH = ap
		goto e
	}
	base.MemoryCopy(m, de+ap, fj, t)
	aq = bG
	bH = ap
	goto e
a8:
	if t == 0 {
		aq = an
		bH = E
		goto e
	}
	bG = an
	ap = E
	de = c7
	goto u
bg:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bG = fr
	ap = fs
	de = fq
	goto u
a9:
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	fl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dc = db << 1
	if uint32(bC) < uint32(dc) {
		goto bh
	}
	bD = bC
bi:
	dd = 8
	if uint32(dd) < uint32(bD) {
		goto bj
	}
	bE = dd
bk:
	bF = 1
	Fn49(m, u+4, db, fl, bE, bF, bF)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fm != bF {
		goto bl
	}
	fn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, fn, fo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bD = dc
	goto bi
bj:
	bE = bD
	goto bk
bl:
	fp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bE
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = fp
	m.G0 = u + 16
	goto bg
p:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fA = 10
	*(*uint8)(unsafe.Add(a, uint32(fz+F))) = uint8(fA)
	dl = F + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dl
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	goto h
aD:
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	fu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dj = di << 1
	if uint32(bJ) < uint32(dj) {
		goto bm
	}
	bK = bJ
bn:
	dk = 8
	if uint32(dk) < uint32(bK) {
		goto bo
	}
	bL = dk
bp:
	bM = 1
	Fn49(m, v+4, di, fu, bL, bM, bM)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fv != bM {
		goto bq
	}
	fw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn27(m, fw, fx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	bK = dj
	goto bn
bo:
	bL = bK
	goto bp
bq:
	fy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = bL
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fy
	m.G0 = v + 16
	goto p
}
func Fn72(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, bd, ao, be, d, u, v, g, bf, C, w, bg, ap, W, bh, aq int32
	var bi, r, ar, as, X, h, bj, bk, bl, Y, bm, at, Z, D, bn, i int32
	var E, s, F, bo, au, av, G, H, bp, aw, ax, b, ay, x, y, t int32
	var j, az, aa, aA, z, aB, A, n, aC, aD, o, aE, ab, I, aF, bq int32
	var br, aG, aH, p, bs, bt, aI, bu, k, aJ, ac, J, aK, ad, bv, K int32
	var ae, c, af, aL, L, aM, aN, ag, N, aO, bw, bx, aP, aQ, O, aR int32
	var by, aS, q, aT, ah, P, aU, bz, bA, aV, aW, Q, bB, bC, aX, ai int32
	var R, aY, S, bD, l, B, aZ, a0, a1, T, a2, a3, bE, a4, bF, a5 int32
	var a6, aj, U, V, bG, a7, ak, a8, a9, bH, e, f, al, am, bI int32
	var bJ, bK, ba, bb, bL, bM, bc int64
	an = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bd {
	default:
	case 1:
		goto r
	case 2:
		goto s
	}
	ao = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if be == ao {
		goto t
	}
	e = ao
	f = an
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
d:
	bI = al ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bI)
	Fn121(m, u, d, am, d, 1066212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	al = 1
	am = h
	goto d
u:
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(bH)
	e = 0
	f = d
	goto a
e:
	a8 = 1
	a9 = ak + D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a9 + a8
	e = a8
	f = a9
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z
	e = at
	f = i
	goto a
f:
	if s == U {
		goto c
	}
	V = U
v:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i+V))))
	if bG != E {
		goto w
	}
	ak = V
	goto e
k:
	a1 = E * 16843009
	T = aZ
x:
	a2 = 16843008
	a3 = i + T
	bE = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = bE ^ a1
	bF = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a5 = bF ^ a1
	a6 = -2139062144
	if (a2-a4|a4)&(a2-a5|a5)&a6 != a6 {
		U = T
		goto f
	}
	aj = T + 8
	if uint32(aj) <= uint32(a0) {
		T = aj
		goto x
	}
	U = aj
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = t
	e = 0
	f = B
	goto a
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = K + x
	if uint32(t) <= uint32(ae) {
		B = K
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b) < uint32(c) {
		goto z
	}
	af = b
A:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aL = c + -1
	if uint32(aL) < uint32(b) {
		goto B
	}
	L = K
	aM = ae
C:
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(j+aM))))
	if int64(uint64(bb)>>(uint(bL)%64))&1 == 0 {
		goto D
	}
	if uint32(c) < uint32(b) {
		goto E
	}
F:
	if c != 0 {
		goto G
	}
	S = L
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = S + b
	e = 1
	f = S
	goto a
H:
	ad = 1
	bv = v ^ ad
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bv)
	if v&ad == 0 {
		goto u
	}
	e = ad
	f = d
	goto a
I:
	aZ = 0
	a0 = s + -8
	goto k
s:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ay = -1
	x = b + ay
	y = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if az == ay {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aA = aa + x
	if uint32(t) <= uint32(aA) {
		B = aa
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = az
	n = aa
	aC = aA
J:
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(j+aC))))
	if base.I32_wrap_i64(int64(uint64(bJ)>>(uint(bK)%64)))&1 != 0 {
		goto K
	}
	aD = n + b
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aD
	aJ = aD
L:
	ac = 0
	J = aJ
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ac
	aK = J + x
	if uint32(aK) < uint32(t) {
		A = ac
		n = J
		aC = aK
		goto J
	}
	B = J
	goto b
r:
	at = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(D) < uint32(Z) {
		goto N
	}
	e = at
	f = an
	goto a
t:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto m
	}
	if uint32(g) < uint32(d) {
		goto O
	}
	if g != d {
		al = v
		am = g
		goto d
	}
m:
	if g == d {
		goto H
	}
	C = u + g
	w = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if -1 < w {
		goto P
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	ap = bg & 63
	W = w & 31
	if 4294967264 <= uint32(w) {
		goto Q
	}
	r = W<<6 | ap
g:
	ar = 1
	if v&ar != 0 {
		Y = g
		goto h
	}
	if uint32(r) < 128 {
		X = ar
		goto n
	}
	if uint32(r) < 2048 {
		X = 2
		goto n
	}
	if uint32(r) < 65536 {
		goto R
	}
	as = 4
S:
	X = as
n:
	h = X + g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	if h == 0 {
		goto i
	}
	if uint32(h) < uint32(d) {
		goto T
	}
	if h == d {
		goto i
	}
	goto j
O:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(u+g))))
	if bf < -64 {
		al = v
		am = g
		goto d
	}
	goto m
P:
	r = w & 255
	goto g
Q:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	aq = ap<<6 | bh&63
	if !(4294967280 <= uint32(w)) {
		r = aq | W<<12
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	r = aq<<6 | bi&63 | W<<18&1835008
	goto g
h:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bm)
	e = 1
	f = Y
	goto a
R:
	as = 3
	goto S
i:
	if h != d {
		goto U
	}
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bk)
	e = 1
	f = d
	goto a
T:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(u+h))))
	if bj < -64 {
		goto j
	}
	goto i
U:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(u+h))))
	if -1 < bl {
		Y = h
		goto h
	}
	Y = h
	goto h
N:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	i = bn + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	s = Z - D
	if 7 < uint32(s) {
		goto V
	}
	F = 0
W:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i+F))))
	if bo == E {
		ak = F
		goto e
	}
	au = F + 1
	if s != au {
		F = au
		goto W
	}
	goto c
V:
	av = (i + 3) & -4
	if av == i {
		goto I
	}
	G = av - i
	H = 0
X:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i+H))))
	if bp == E {
		ak = H
		goto e
	}
	aw = H + 1
	if G != aw {
		H = aw
		goto X
	}
	ax = s + -8
	if uint32(ax) < uint32(G) {
		U = G
		goto f
	}
	aZ = G
	a0 = ax
	goto k
K:
	if uint32(A) < uint32(z) {
		goto Y
	}
	o = A
Z:
	if uint32(b) <= uint32(o) {
		goto aa
	}
	if uint32(b) < uint32(o) {
		goto ab
	}
	aE = b
ac:
	ab = y + o
	I = n + o
	aF = aE - o
ad:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j+I))))
	if bq != br {
		goto ae
	}
	aG = 1
	aH = aF + -1
	if aH != 0 {
		ab = ab + aG
		I = I + aG
		aF = aH
		goto ad
	}
aa:
	if uint32(z) <= uint32(A) {
		goto af
	}
	p = z + -1
ag:
	if uint32(b) <= uint32(p) {
		goto ah
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(y+p))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(j+n+p))))
	if bs != bt {
		goto ai
	}
	if uint32(A) < uint32(p) {
		p = p + -1
		goto ag
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n + b
	e = 1
	f = n
	goto a
ah:
	bu = m.G0
	k = bu - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	ba = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ba | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ba | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1065664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aJ = 1 - z + I
	goto L
Y:
	o = z
	goto Z
ab:
	aE = o
	goto ac
ai:
	aI = n + aB
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aI
	ac = b - aB
	J = aI
	goto M
z:
	af = c
	goto A
G:
	bD = m.G0
	l = bD - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aL
	bc = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bc | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bc | base.I64_extend_i32_u(l+12)
	Fn92(m, 1048832, l+16, 1065664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = -1
	q = K
	aT = ae
aj:
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(j+aT))))
	if int64(uint64(bb)>>(uint(bM)%64))&1 == 0 {
		goto ak
	}
	if uint32(b) <= uint32(c) {
		goto al
	}
	ah = y
	P = q
	aU = af
am:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ah+c))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(j+c+P))))
	if bz != bA {
		goto an
	}
	aV = 1
	aW = aU + -1
	if c != aW {
		ah = ah + aV
		P = P + aV
		aU = aW
		goto am
	}
al:
	if c == 0 {
		S = q
		goto l
	}
	Q = c
ao:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(y+aS+Q))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j+aS+q+Q))))
	if bB != bC {
		goto ap
	}
	aX = Q + -1
	if aX == 0 {
		S = q
		goto l
	}
	Q = aX
	goto ao
o:
	aR = O + x
	if uint32(t) <= uint32(aR) {
		B = O
		goto b
	}
	L = O
	aM = aR
	goto C
E:
	ag = y
	N = L
	aO = af
aq:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ag+c))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j+c+N))))
	if bw != bx {
		goto ar
	}
	aP = 1
	aQ = aO + -1
	if c == aQ {
		goto F
	}
	ag = ag + aP
	N = N + aP
	aO = aQ
	goto aq
D:
	aN = L + b
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aN
	O = aN
	goto o
ar:
	O = N + 1
	goto o
p:
	aY = R + x
	if uint32(t) <= uint32(aY) {
		B = R
		goto b
	}
	q = R
	aT = aY
	goto aj
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ai
	R = ai
	goto p
ak:
	ai = q + b
	goto q
an:
	R = P + 1
	goto p
ap:
	ai = q + by
	goto q
w:
	a7 = V + 1
	if s != a7 {
		V = a7
		goto v
	}
	goto c
	goto c
}
func Fn74(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, b, aV, aW, aX, aY, aZ, a0, af, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, ag, r, e, bb, bc, n, z, bd, be, ah, A, ai, aj int32
	var B, s, t, ak, al, bf, g, C, am, D, an, bg, ao, E, F, bh int32
	var bi, bj, bk, bl, bm, G, ap, aq, H, bn, bo, bp, bq, I, u, ar int32
	var v, J, o, K, w, as, br, h, L, at, au, bs, av, aw, N, O int32
	var bt, bu, bv, bw, P, bx, by, Q, R, S, ax, ay, az, T, i, f int32
	var p, bz, aA, U, bA, aB, bB, c, q, l, aC, bC, bD, aD, j, bE int32
	var x, aE, bF, k, V, aF, aG, bG, aH, aI, W, X, bH, bI, bJ, bK int32
	var bL, aJ, d, aK, Y, aL, bM, aM, aN, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, Z, aa, ab, aO, ac, aP, ad, bW, bX, aQ, bY, aR, bZ, b0 int32
	var ae, aS, aT, b1, b2, b3, y int32
	var b4, b5, b6, b7, b8, b9, ca, cb int64
	aU = m.G0
	b = aU - 192
	m.G0 = b
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if aV == 3 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1136332
	Fn62(m, b+128)
	a = m.M
u:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if aW != 0 {
		goto v
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	switch aX {
	case 0:
		goto a
	default:
	case 2:
		goto w
	}
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if af != 255 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if a1 != 255 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if a2&255 == 0 {
		goto a
	}
h:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if a3 == 3 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1136332
	Fn62(m, b+128)
	a = m.M
x:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if a4 != 0 {
		goto y
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	switch a5 {
	case 0:
		goto b
	default:
	case 2:
		goto z
	}
i:
	if af != 255 {
		goto j
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if a9 != 255 {
		goto j
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ba&255 == 0 {
		goto b
	}
j:
	Fn65(m, b+36, l0)
	a = m.M
	ag = b + 48
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn119(m, ag, r, e, 1065824, 4)
	a = m.M
	Fn72(m, b+24, ag)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bb != 1 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = Fn1865(m, 16)
	a = m.M
	if n == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 4
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	Fn72(m, b+16, b+128)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bd == z {
		goto C
	}
	I = 1
	u = n
	ar = 0
D:
	if e == 0 {
		J = z
		goto k
	}
	v = Fn1865(m, e)
	a = m.M
	if v == 0 {
		goto E
	}
	if e == 0 {
		J = v
		goto k
	}
	base.MemoryCopy(m, v, r, e)
	J = v
k:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = o * I
	if K == 0 {
		goto l
	}
	w = b + 128
	as = 1
	br = m.G0
	h = br - 16
	m.G0 = h
	L = K + e
	if uint32(K) <= uint32(L) {
		goto F
	}
	at = 0
	Fn27(m, at, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 192
	return y
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b3 = Fn117(m, l1, b1, b2)
	a = m.M
	y = b3
	goto c
v:
	aZ = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if a0 == aZ {
		goto a
	}
	goto g
w:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if aY != 0 {
		goto g
	}
	goto a
m:
	Fn65(m, b+128, l0)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aP, ad, bW)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bY == 0 {
		goto G
	}
	if aR != 0 {
		Fn1868(m, ad)
		a = m.M
	}
n:
	aS = 1
	if ac == 0 {
		y = aS
		goto c
	}
	aT = aS
H:
	Fn1868(m, ab)
	a = m.M
	y = aT
	goto c
d:
	ab = Z
	aO = aa
	ac = 0
	goto m
b:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = bV
	aa = bU
	goto d
y:
	a7 = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if a8 == a7 {
		goto b
	}
	goto i
z:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if a6 != 0 {
		goto i
	}
	goto b
B:
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn34(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if ar == 0 {
		Fn1868(m, u)
		a = m.M
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bT != 0 {
		Fn1868(m, P)
		a = m.M
	}
	ab = bR
	aO = bQ
	ac = base.B2i32(uint32(bS+-1) < 4294967294)
	goto m
I:
	Q = 0
	R = -4
	S = u
J:
	ax = 4
	ay = S + ax
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	T = R - az
	i = Q*o + az + ax
	f = P
K:
	p = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if p <= -1 {
		goto L
	}
	c = p & 255
	q = f + 1
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if i == 0 {
		goto p
	}
	if uint32(i) < uint32(l) {
		goto M
	}
	if i != l {
		goto q
	}
p:
	bD = base.B2i32(uint32(c) < 128)
	if bD == 0 {
		goto N
	}
	j = 1
r:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if uint32(j) <= uint32(bE-l) {
		aJ = aC
		goto s
	}
	x = b + 128
	aE = 1
	bF = m.G0
	k = bF - 16
	m.G0 = k
	V = j + l
	if uint32(j) <= uint32(V) {
		goto O
	}
	aF = 0
	Fn27(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bx == 0 {
		Z = r
		aa = e
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1868(m, by)
	a = m.M
	Z = r
	aa = e
	goto d
C:
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = 4
	A = 1
	ai = n
	aj = be
	B = ah
	s = ah
P:
	if A != s {
		G = ai
		ap = s
		goto t
	}
	t = b + 116
	ak = 1
	al = 4
	bf = m.G0
	g = bf - 16
	m.G0 = g
	C = ak + s
	if uint32(ak) <= uint32(C) {
		goto Q
	}
	am = 0
	Fn27(m, am, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	I = H
	u = bq
	ar = base.B2i32(bp == 0)
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(G+B))) = aj
	aq = 1
	H = A + aq
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	Fn72(m, b+8, b+128)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bo&aq != 0 {
		A = H
		ai = G
		aj = bn
		B = B + 4
		s = ap
		goto P
	}
	goto R
S:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	G = bm
	ap = bl
	goto t
Q:
	D = 4
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ao = an << 1
	if uint32(C) < uint32(ao) {
		goto T
	}
	E = C
U:
	if uint32(E) < uint32(D) {
		goto V
	}
	F = E
W:
	Fn64(m, g+D, an, bg, F, al, al)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bh != 1 {
		goto X
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, bi, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	E = ao
	goto U
V:
	F = D
	goto W
X:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bk
	m.G0 = g + 16
	goto S
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		goto o
	}
	goto I
F:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	av = 8
	aw = au << 1
	if uint32(L) < uint32(aw) {
		goto Y
	}
	N = L
Z:
	if uint32(N) < uint32(av) {
		goto aa
	}
	O = N
ab:
	Fn64(m, h+4, au, bs, O, as, as)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt != 1 {
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, bu, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	N = aw
	goto Z
aa:
	O = av
	goto ab
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bw
	m.G0 = h + 16
	goto l
ad:
	if ay != u+I<<2 {
		Q = Q + 1
		R = R - o
		S = ay
		goto J
	}
	goto o
L:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aA = bz & 63
	U = p & 31
	if !(4294967263 < uint32(p)) {
		c = U<<6 | aA
		q = f + 2
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aB = aA<<6 | bA&63
	if !(4294967280 <= uint32(p)) {
		c = aB | U<<12
		q = f + 3
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	c = aB<<6 | bB&63 | U<<18&1835008
	q = f + 4
	goto e
q:
	Fn92(m, 1065941, 89, 1065828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aC+i))))
	if -65 < bC {
		goto p
	}
	goto q
N:
	if !(2048 <= uint32(c)) {
		j = 2
		goto r
	}
	if uint32(c) < 65536 {
		goto ae
	}
	aD = 4
af:
	j = aD
	goto r
ae:
	aD = 3
	goto af
s:
	d = aJ + i
	aK = T + l
	if aK == 0 {
		goto ag
	}
	base.MemoryCopy(m, d+j, d, aK)
ag:
	if uint32(c) < 128 {
		goto ah
	}
	Y = c&63 | -128
	aL = int32(uint32(c) >> 6)
	if 2048 <= uint32(c) {
		goto ai
	}
	bM = aL | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(Y)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j + l
	if q != P+o {
		T = T + -1
		i = i + 1
		f = q
		goto K
	}
	goto ad
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aJ = bL
	goto s
O:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aH = 8
	aI = aG << 1
	if uint32(V) < uint32(aI) {
		goto ak
	}
	W = V
al:
	if uint32(W) < uint32(aH) {
		goto am
	}
	X = W
an:
	Fn64(m, k+4, aG, bG, X, aE, aE)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bH != 1 {
		goto ao
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, bI, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	W = aI
	goto al
am:
	X = aH
	goto an
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bK
	m.G0 = k + 16
	goto aj
ah:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	goto f
ai:
	aM = int32(uint32(c) >> 12)
	aN = aL&63 | -128
	if !(65535 < uint32(c)) {
		bN = aM | 224
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bN)
		*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(Y)
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(aN)
		goto f
	}
	bO = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(aN)
	bP = aM&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(bP)
	goto f
G:
	if aR != 0 {
		Fn1868(m, ad)
		a = m.M
	}
	bZ = Fn117(m, l1, ab, aO)
	a = m.M
	if bZ != 0 {
		goto n
	}
	b0 = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aP, 1065824, 4)
	a = m.M
	if b0 != 0 {
		goto n
	}
	ae = 0
	if ac == ae {
		y = ae
		goto c
	}
	aT = ae
	goto H
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bY, b, t, aA, aB, V, aC, W, aD, bZ, aE, b0, c, b1, aF, aG int32
	var b2, aH, aI, b3, aJ, aK, b4, aL, b5, g, aM, b6, u, aN, aO, b7 int32
	var v, aP, b8, aQ, aR, o, p, b9, aS, w, X, q, Y, aT, Z, E int32
	var aa, aU, ca, aV, ab, aW, cb, aX, F, aY, aZ, ac, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, cc, h, a8, cd, i, ad, ae, af, ag int32
	var k, ah, ai, G, aj, r, H, a9, I, ba, e, bb, ak, bc, bd, be int64
	var bf, x, bg, bh, bi, al, bj, bk, bl, bm, bn, bo, y, bp, bq, br int64
	var am, bs, bt, bu, bv, bw, bx, z, by, bz, bA, an, bB, bC, bD, d int64
	var ao, ce, ap, bE, cf, bF, bG, bH, bI, cg, bJ, aq, A, bK, J, ar int64
	var as, K, L, s, bL, at, N, au, bM, O, P, j, bN, bO, Q, B int64
	var R, S, C, bP, bQ, f, bR, T, av, bS, U, aw, ax, D, bT, bU int64
	var bV, ay, l, bW, az, n, bX int64
	_, _, _, _ = b1, b2, b3, b8
	bY = m.G0
	b = bY - 80
	m.G0 = b
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto l
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if ai == 0 {
		goto n
	}
	G = ai + k
	if uint64(G) < uint64(ai) {
		goto o
	}
	if uint64(k) < uint64(ah) {
		goto p
	}
	if uint32(l3) <= 16 {
		goto q
	}
	if 2305843009213693952 <= uint64(G) {
		goto r
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(t)
	aj = k - ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	r = base.I64_clz(G)
	H = aj << (uint(r) % 64)
	a9 = int64(uint64(H) >> (uint(r) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	if a9 != aj {
		goto s
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	I = k << (uint(r) % 64)
	ba = int64(uint64(I) >> (uint(r) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	if ba != k {
		goto t
	}
	aA = t - base.I32_wrap_i64(r)
	aB = 80
	V = base.I32_div_s(base.I32_extend16_s(-96-aA)*aB+86960, int32(2126))
	if uint32(aB) < uint32(V) {
		goto u
	}
	aC = b + 32
	W = V << 4
	e = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[24])))
	bb = 0
	ak = G << (uint(r) % 64)
	bc = 4294967295
	bd = ak & bc
	be = e & bc
	bf = bd * be
	x = 32
	bg = int64(uint64(ak) >> (uint(x) % 64))
	bh = bg * be
	bi = int64(uint64(e) >> (uint(x) % 64))
	al = bh + bd*bi
	bj = bf + al<<(uint(x)%64)
	*(*int64)(unsafe.Add(a, uint32(aC))) = bj
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = bg*bi + (base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(bh)))<<(uint(x)%64) | int64(uint64(al)>>(uint(x)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(bj) < uint64(bf))) + (bb*e + ak*bb)
	aD = b + 16
	bk = 0
	bl = 4294967295
	bm = H & bl
	bn = e & bl
	bo = bm * bn
	y = 32
	bp = int64(uint64(H) >> (uint(y) % 64))
	bq = bp * bn
	br = int64(uint64(e) >> (uint(y) % 64))
	am = bq + bm*br
	bs = bo + am<<(uint(y)%64)
	*(*int64)(unsafe.Add(a, uint32(aD))) = bs
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = bp*br + (base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(bq)))<<(uint(y)%64) | int64(uint64(am)>>(uint(y)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(bs) < uint64(bo))) + (bk*e + H*bk)
	bt = 0
	bu = 4294967295
	bv = I & bu
	bw = e & bu
	bx = bv * bw
	z = 32
	by = int64(uint64(I) >> (uint(z) % 64))
	bz = by * bw
	bA = int64(uint64(e) >> (uint(z) % 64))
	an = bz + bv*bA
	bB = bx + an<<(uint(z)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by*bA + (base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(bz)))<<(uint(z)%64) | int64(uint64(an)>>(uint(z)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(bB) < uint64(bx))) + (bt*e + I*bt)
	bC = 1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[25]))))
	aE = 0 - (aA + bZ)
	bD = base.I64_extend_i32_u(aE)
	d = bC << (uint(bD) % 64)
	ao = d + -1
	ce = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ap = 63
	bE = ce >> (uint(ap) % 64)
	cf = *(*int64)(unsafe.Add(a, uint32(b)))
	bF = int64(uint64(cf) >> (uint(ap) % 64))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[26]))))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bJ = int64(uint64(cg) >> (uint(ap) % 64))
	aq = bI + bJ
	A = aq + bC
	c = base.I32_wrap_i64(int64(uint64(A) >> (uint(bD) % 64)))
	if uint32(c) < 10000 {
		goto v
	}
	if uint32(c) < 1000000 {
		goto w
	}
	if uint32(c) < 100000000 {
		goto x
	}
	b1 = base.B2i32(uint32(c) < 1000000000)
	if uint32(c) < 1000000000 {
		goto y
	}
	aF = 9
z:
	if uint32(c) < 1000000000 {
		goto A
	}
	aG = 1000000000
B:
	o = aG
	p = aF
b:
	J = A & ao
	ar = bF + bG
	as = base.I64_extend_i32_u(aE & 63)
	b9 = base.I32_rem_u_s(c, o)
	aS = p - b0 + 1
	K = bE - bH + A + 1
	X = o
	Y = 0
	Z = c
	aa = b9
	w = X
	q = Y
	aT = Z
	E = aa
C:
	aU = l2 + q
	ca = base.I32_div_u_s(aT, w)
	aV = ca + 48
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aV)
	L = base.I64_extend_i32_u(E) << (uint(as) % 64)
	s = L + J
	if uint64(s) < uint64(K) {
		goto D
	}
	if p != q {
		goto E
	}
	ab = q + 1
	if uint32(l3) <= uint32(ab) {
		a8 = ab
		goto i
	}
	F = ab
	bL = J
	at = K & ao
	N = 1
F:
	aY = l2 + F
	au = 10
	bM = bL * au
	aZ = base.I32_wrap_i64(int64(uint64(bM)>>(uint(as)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	O = N * au
	P = at * au
	j = bM & ao
	if uint64(j) < uint64(P) {
		goto G
	}
	ac = F + 1
	if uint32(l3) <= uint32(ac) {
		a8 = ac
		goto i
	}
	F = ac
	bL = j
	at = P
	N = O
	goto F
w:
	b8 = base.B2i32(uint32(c) < 100000)
	if uint32(c) < 100000 {
		goto H
	}
	aQ = 5
I:
	if uint32(c) < 100000 {
		goto J
	}
	aR = 100000
K:
	o = aR
	p = aQ
	goto b
t:
	aO = 0
	b7 = m.G0
	v = b7 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 72
	aP = 1068836
	Fn77(m, aO, v+8, aP, v+12, aP, aO, t, 1069304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aM = 0
	b6 = m.G0
	u = b6 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 72
	aN = 1068836
	Fn77(m, aM, u+8, aN, u+12, aN, aM, t, 1069304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn92(m, 1073324, 91, 1073372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn92(m, 1068886, 91, 1073308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn92(m, 1073436, 111, 1073492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn92(m, 1073508, 109, 1073564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn92(m, 1073264, 57, 1073292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn92(m, 1073216, 59, 1073248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn92(m, 1073024, 57, 1073200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b5 = m.G0
	g = b5 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 81
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	bK = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bK | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bK | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1073136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if uint32(c) < 100 {
		goto L
	}
	b3 = base.B2i32(uint32(c) < 1000)
	if uint32(c) < 1000 {
		goto M
	}
	aJ = 3
N:
	if uint32(c) < 1000 {
		goto O
	}
	aK = 1000
P:
	o = aK
	p = aJ
	goto b
x:
	b2 = base.B2i32(uint32(c) < 10000000)
	if uint32(c) < 10000000 {
		goto Q
	}
	aH = 7
R:
	if uint32(c) < 10000000 {
		goto S
	}
	aI = 10000000
T:
	o = aI
	p = aH
	goto b
y:
	aF = 8
	goto z
A:
	aG = 100000000
	goto B
Q:
	aH = 6
	goto R
S:
	aI = 1000000
	goto T
L:
	b4 = base.B2i32(9 < uint32(c))
	if 9 < uint32(c) {
		goto U
	}
	aL = 1
V:
	o = aL
	p = b4
	goto b
M:
	aJ = 2
	goto N
O:
	aK = 100
	goto P
U:
	aL = 10
	goto V
H:
	aQ = 4
	goto I
J:
	aR = 10000
	goto K
a:
	m.G0 = b + 80
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	goto a
c:
	if uint64(Q) <= uint64(n) {
		goto d
	}
	if ag != 0 {
		goto d
	}
	bX = n + d
	if uint64(bX) < uint64(Q) {
		goto W
	}
	if uint64(Q-n) < uint64(bX-Q) {
		goto d
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	ag = af
	n = az
	goto c
f:
	if uint64(T) <= uint64(l) {
		goto g
	}
	if ae != 0 {
		goto g
	}
	bW = l + f
	if uint64(bW) < uint64(T) {
		goto X
	}
	if uint64(T-l) < uint64(bW-T) {
		goto g
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	ae = ad
	l = ay
	goto f
i:
	cd = m.G0
	i = cd - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a8
	bV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bV | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bV | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1073420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cc = m.G0
	h = cc - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l3
	bU = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bU | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bU | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1073404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bQ = K - s
	f = base.I64_extend_i32_u(w) << (uint(as) % 64)
	a4 = base.B2i32(uint64(bQ) < uint64(f))
	bR = A - ar
	T = bR + 1
	av = bR + -1
	if uint64(av) <= uint64(s) {
		ad = a4
		ay = s
		goto h
	}
	if uint64(bQ) < uint64(f) {
		ad = a4
		ay = s
		goto h
	}
	bS = J + f
	U = 0
	aw = s
	ax = bS + bF + bG - bJ - bI + L
	a5 = aV
Z:
	D = aw + f
	if uint64(D) < uint64(av) {
		goto k
	}
	if uint64(ax) <= uint64(aq-ar-(L+J)+U) {
		goto k
	}
	ad = 0
	ay = aw
	goto h
aa:
	Fn92(m, 1070960, 51, 1073388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if uint32(w) < 10 {
		goto aa
	}
	aW = base.I32_div_u_s(w, int32(10))
	cb = base.I32_rem_u_s(E, aW)
	aX = q + 1
	if l3 == aX {
		goto Y
	}
	X = aW
	Y = aX
	Z = E
	aa = cb
	w = X
	q = Y
	aT = Z
	E = aa
	goto C
G:
	bN = P - j
	a0 = base.B2i32(uint64(bN) < uint64(d))
	bO = O * (A - ar)
	Q = bO + O
	B = bO - O
	if uint64(B) <= uint64(j) {
		af = a0
		az = j
		goto e
	}
	if uint64(bN) < uint64(d) {
		af = a0
		az = j
		goto e
	}
	R = j
	S = 0 - j
	a1 = aZ
ab:
	C = R + d
	if uint64(C) < uint64(B) {
		goto ac
	}
	if !(uint64(d-B+R) <= uint64(B+S)) {
		af = 0
		az = R
		goto e
	}
ac:
	a2 = a1 + -1
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(a2)
	bP = at*10 - d + S
	a3 = base.B2i32(uint64(bP) < uint64(d))
	if uint64(B) <= uint64(C) {
		ag = a3
		n = C
		goto c
	}
	if uint64(bP) < uint64(d) {
		ag = a3
		n = C
		goto c
	}
	R = C
	S = S - d
	a1 = a2
	goto ab
k:
	a6 = a5 + -1
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(a6)
	bT = aq + bE - bH - (bS + L) + 2 + U
	a7 = base.B2i32(uint64(bT) < uint64(f))
	if uint64(av) <= uint64(D) {
		ae = a7
		l = D
		goto f
	}
	if uint64(bT) < uint64(f) {
		ae = a7
		l = D
		goto f
	}
	U = U - f
	aw = D
	ax = ax + f
	a5 = a6
	goto Z
g:
	if uint64(l) < 2 {
		goto ad
	}
	if uint64(l) <= uint64(K+-4) {
		goto ae
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ae:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q + 1
	goto j
d:
	if uint64(n) < uint64(N*20) {
		goto af
	}
	if uint64(n) <= uint64(P+N*-40) {
		goto ag
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ag:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F + 1
	goto j
}
func Fn140(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bw, b, bx, s, by, af, c, d, k, ag, bz, I, u, ah, ai, bA int32
	var J, v, aj, ak, bB, K, w, al, am, bC, L, x, an, ao, bD, N int32
	var y, ap, aq, ar, bE, O, P, as, at, au, av, bF, Q, R, aw, ax int32
	var S, ay, bG, az, aA, aB, bH, aC, aD, aE, l, n, aF, bI, z, aG int32
	var A, aH, h, i, j, aI, T, U, V, aJ, aK, aL, W, bJ, aM, bK int32
	var aN, bL, X, aO, bM, Y, aP, B, Z, aQ, aR, aS, C, t, aT, aU int32
	var aV, aW, bN, aX, bO, aY, o, bP, e, aZ, a0, a1, a2, bQ, a3, a4 int32
	var a5, bR, aa, ab, bS, D, bT, bU, bV, bW, a6, a7, a8, bX, bY, E int32
	var a9, bZ, ba, ac, bb, p, b0, f, bc, bd, be, bf, b1, bg, bh, bi int32
	var b2, ad, ae, b3, F, b4, b5, b6, b7, bj, bk, bl, b8, b9, G, r int32
	var g, q, bm, ca, H, cb, bn, cc, cd, ce, bo, cf, bp, bq, br, cg int64
	var ch, ci, cj, bs, ck, bt, bu, bv, cl int64
	_ = bM
	bw = m.G0
	b = bw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l6
	bx = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bx)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3472328296227680304
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2 != 0 {
		goto n
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	g = l1
	h = s & 268435456
	i = by
	j = af
a:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = g
	aI = 1
	T = h
	U = i
	V = j
	bm = 1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	aJ = U & 65535
	aK = 9
	if uint32(aJ) < uint32(aK) {
		goto p
	}
	aL = aK
q:
	if T != 0 {
		goto r
	}
	W = V
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 32
	if s&134217728 == 0 {
		goto h
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(l6))))
	aM = base.B2i32(-65 < bJ)
	if l7 == 1 {
		X = aM
		goto i
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(l6)+1)))
	aN = aM + base.B2i32(-65 < bK)
	if l7 == 2 {
		X = aN
		goto i
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(l6)+2)))
	X = aN + base.B2i32(-65 < bL)
i:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if aI != 0 {
		goto t
	}
	Z = 20
j:
	if T != 0 {
		goto u
	}
	aQ = V
v:
	if W != 0 {
		goto w
	}
	aR = 0
x:
	aS = aR + l5 + X + Z
	if uint32(aO) <= uint32(aS) {
		goto h
	}
	C = aO - aS
	switch int32(uint32(s)>>29) & 3 {
	default:
		t = 0
	case 1:
		goto y
	case 2:
		goto z
	}
k:
	aT = s & 2097151
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = t & 65535
	if aW == 0 {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	aX = 0
B:
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, aV, aT)
	a = m.M
	if bO != 0 {
		r = 1
		goto d
	}
	aY = aX + 1
	if uint32(aY&65535) < uint32(aW) {
		aX = aY
		goto B
	}
A:
	o = b + 56
	bP = m.G0
	e = bP - 32
	m.G0 = e
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	cc = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if cc != 1 {
		goto C
	}
	cd = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cd
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(o)+4)))
	bo = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(17))<<(uint(bo)%64) | base.I64_extend_i32_u(e+8)
	a0 = 16
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ce | base.I64_extend_i32_u(a0)<<(uint(bo)%64)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = Fn91(m, a1, a2, 1048579, e+a0)
	a = m.M
	if bQ == 0 {
		aa = a1
		ab = a2
		goto l
	}
	E = 1
e:
	m.G0 = e + 32
	if E == 0 {
		goto D
	}
	r = 1
d:
	m.G0 = b + 80
	return r
n:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	d = s & 268435456
	if d != 0 {
		goto E
	}
	k = 9
F:
	if k == 0 {
		goto G
	}
	ag = base.I32_div_u_s(l2, l3)
	bz = ag + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bz)
	I = base.I32_div_u_s(l3, int32(10))
	u = l2 - ag*l3
	if u != 0 {
		goto H
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	g = l1
	h = d
	i = c
	j = ah
	goto a
f:
	if l1 != -1 {
		goto I
	}
	q = l1
	aI = 0
	T = d
	U = c
	V = c
	bm = 0
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	aF = n * 5
	if uint32(aF) <= uint32(l) {
		goto J
	}
	g = l1
	h = d
	i = c
	j = c
	goto a
G:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	aE = l3 * 5
	if uint32(l2) < uint32(aE) {
		g = l1
		h = d
		i = c
		j = aD
		goto a
	}
	if l2 != aE {
		goto f
	}
	if base.I32_wrap_i64(l1)&1 != 0 {
		goto f
	}
	g = l1
	h = d
	i = c
	j = c
	goto a
E:
	k = c
	goto F
H:
	if k == 1 {
		l = u
		n = I
		goto b
	}
	if uint32(l3) < 10 {
		goto c
	}
	ai = base.I32_div_u_s(u, I)
	bA = ai + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bA)
	J = base.I32_div_u_s(l3, int32(100))
	v = u - ai*I
	if v != 0 {
		goto K
	}
	aj = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	g = l1
	h = d
	i = c
	j = aj
	goto a
c:
	Fn92(m, 1070960, 51, 1074132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if k == 2 {
		l = v
		n = J
		goto b
	}
	if uint32(l3) < 100 {
		goto c
	}
	ak = base.I32_div_u_s(v, J)
	bB = ak + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bB)
	K = base.I32_div_u_s(l3, int32(1000))
	w = v - ak*J
	if w == 0 {
		al = 3
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
		g = l1
		h = d
		i = c
		j = al
		goto a
	}
	if k == 3 {
		l = w
		n = K
		goto b
	}
	if uint32(l3) < 1000 {
		goto c
	}
	am = base.I32_div_u_s(w, K)
	bC = am + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bC)
	L = base.I32_div_u_s(l3, int32(10000))
	x = w - am*K
	if x == 0 {
		an = 4
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
		g = l1
		h = d
		i = c
		j = an
		goto a
	}
	if k == 4 {
		l = x
		n = L
		goto b
	}
	if uint32(l3) < 10000 {
		goto c
	}
	ao = base.I32_div_u_s(x, L)
	bD = ao + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bD)
	N = base.I32_div_u_s(l3, int32(100000))
	y = x - ao*L
	if y == 0 {
		ap = 5
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
		g = l1
		h = d
		i = c
		j = ap
		goto a
	}
	if k == 5 {
		l = y
		n = N
		goto b
	}
	if uint32(l3) < 100000 {
		goto c
	}
	aq = 65535
	ar = base.I32_div_u_s(y&aq, N)
	bE = ar + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bE)
	O = base.I32_div_u_s(l3, int32(1000000))
	P = y - ar*N
	as = P & aq
	if as == 0 {
		at = 6
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
		g = l1
		h = d
		i = c
		j = at
		goto a
	}
	if k == 6 {
		l = as
		n = O
		goto b
	}
	if uint32(l3) < 1000000 {
		goto c
	}
	au = 65535
	av = base.I32_div_u_s(P&au, O)
	bF = av + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bF)
	Q = base.I32_div_u_s(l3, int32(10000000))
	R = P - av*O
	aw = R & au
	if aw == 0 {
		ax = 7
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
		g = l1
		h = d
		i = c
		j = ax
		goto a
	}
	if k == 7 {
		l = aw
		n = Q
		goto b
	}
	if uint32(l3) < 10000000 {
		goto c
	}
	S = 255
	ay = base.I32_div_u_s(R&S, Q&S)
	bG = ay + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bG)
	az = R - ay*Q
	aA = az & S
	if aA == 0 {
		aB = 8
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
		g = l1
		h = d
		i = c
		j = aB
		goto a
	}
	if k == 8 {
		l = aA
		n = base.B2i32(99999999 < uint32(l3))
		goto b
	}
	if uint32(l3) < 100000000 {
		goto c
	}
	bH = az | 48
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bH)
	aC = 9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	g = l1
	h = d
	i = c
	j = aC
	goto a
J:
	if l != aF {
		goto L
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+k+-1))))
	if bI&1 == 0 {
		g = l1
		h = d
		i = c
		j = c
		goto a
	}
L:
	z = c + -1
M:
	aG = b + 16 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if 56 < uint32(A) {
		goto N
	}
	aH = A + 1
O:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	if uint32(A) < 57 {
		goto P
	}
	if z != 0 {
		z = z + -1
		goto M
	}
P:
	if 57 <= uint32(A) {
		goto f
	}
	g = l1
	h = d
	i = c
	j = c
	goto a
N:
	aH = 48
	goto O
I:
	g = l1 + 1
	h = d
	i = c
	j = c
	goto a
p:
	aL = aJ
	goto q
r:
	W = aL
	goto s
h:
	p = b + 56
	b0 = m.G0
	f = b0 - 32
	m.G0 = f
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	ch = *(*int64)(unsafe.Add(a, uint32(bc)))
	if ch != 1 {
		goto Q
	}
	ci = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ci
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(p)+4)))
	bs = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(17))<<(uint(bs)%64) | base.I64_extend_i32_u(f+8)
	bd = 16
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cj | base.I64_extend_i32_u(bd)<<(uint(bs)%64)
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = Fn91(m, be, bf, 1048579, f+bd)
	a = m.M
	if b1 == 0 {
		ad = be
		ae = bf
		goto m
	}
	G = 1
g:
	m.G0 = f + 32
	r = G
	goto d
t:
	if base.B2i32(q == 0) != 0 {
		Z = 1
		goto j
	}
	bM = base.B2i32(9999999999 < uint64(q))
	if 9999999999 < uint64(q) {
		goto R
	}
	Y = 0
S:
	ca = base.I64_div_u_s(q, int64(10000000000))
	if 9999999999 < uint64(q) {
		goto T
	}
	H = q
U:
	if uint64(H) < 100000 {
		bn = H
		aP = Y
		goto V
	}
	cb = base.I64_div_u_s(H, int64(100000))
	bn = cb
	aP = Y | 5
V:
	B = base.I32_wrap_i64(bn)
	Z = int32(uint32((B+393206)&(B+524188)^(B+916504)&(B+514288))>>17) + aP + 1
	goto j
R:
	Y = 10
	goto S
T:
	H = ca
	goto U
u:
	aQ = U & 65535
	goto v
w:
	aR = aQ + 1
	goto x
z:
	t = int32(uint32(C&65534) >> 1)
	goto k
y:
	t = C
	goto k
D:
	a9 = 65535
	if C&a9 != t&a9 {
		goto W
	}
	r = 0
	goto d
l:
	bS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	D = *(*int32)(unsafe.Add(a, uint32(bS)))
	if D != 0 {
		goto X
	}
	br = base.I64_extend_i32_u(int32(16)) << 32
Y:
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(o)+20)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = br | cg
	bY = Fn91(m, aa, ab, 1050220, e+16)
	a = m.M
	E = bY
	goto e
C:
	a3 = 16
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(o)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(a3)<<32 | cf
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = Fn91(m, a4, a5, 1060438, e+a3)
	a = m.M
	if bR == 0 {
		aa = a4
		ab = a5
		goto l
	}
	E = 1
	goto e
X:
	if 10 <= uint32(D) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	bT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if bU&16 == 0 {
		goto aa
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	a7 = bV
ab:
	bp = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(a7) << (uint(bp) % 64)
	a8 = 16
	bq = base.I64_extend_i32_u(a8) << (uint(bp) % 64)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bq | base.I64_extend_i32_u(e+8)
	bX = Fn91(m, aa, ab, 1069228, e+a8)
	a = m.M
	if bX == 0 {
		br = bq
		goto Y
	}
	E = 1
	goto e
Z:
	Fn93(m, 0, D, 9, 1069288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn92(m, 1069238, 65, 1069272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 65535 < uint32(a6) {
		goto ac
	}
	a7 = a6
	goto ab
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	ba = 0
ad:
	ac = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, aV, aT)
	a = m.M
	if ac != 0 {
		r = ac
		goto d
	}
	bb = ba + 1
	if uint32(bb&65535) < uint32((C-t)&65535) {
		ba = bb
		goto ad
	}
	r = ac
	goto d
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	if F != 0 {
		goto ae
	}
	bv = base.I64_extend_i32_u(int32(16)) << 32
af:
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(p)+20)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bv | cl
	b9 = Fn91(m, ad, ae, 1050220, f+16)
	a = m.M
	G = b9
	goto g
Q:
	bg = 16
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(p)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(bg)<<32 | ck
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = Fn91(m, bh, bi, 1060438, f+bg)
	a = m.M
	if b2 == 0 {
		ad = bh
		ae = bi
		goto m
	}
	G = 1
	goto g
ae:
	if 10 <= uint32(F) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if b5&16 == 0 {
		goto ah
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	bk = b6
ai:
	bt = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(bk) << (uint(bt) % 64)
	bl = 16
	bu = base.I64_extend_i32_u(bl) << (uint(bt) % 64)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bu | base.I64_extend_i32_u(f+8)
	b8 = Fn91(m, ad, ae, 1069228, f+bl)
	a = m.M
	if b8 == 0 {
		bv = bu
		goto af
	}
	G = 1
	goto g
ag:
	Fn93(m, 0, F, 9, 1069288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn92(m, 1069238, 65, 1069272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 65535 < uint32(bj) {
		goto aj
	}
	bk = bj
	goto ai
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, e, c, k, Q, R, l, S, T, q, U, aY, x, V, W, X int32
	var Y, aZ, y, Z, aa, ab, ac, ad, z, ae, af, ag, ah, ai, a0, A int32
	var aj, ak, al, B, am, a1, an, ao, C, ap, aq, n, ar, as, r, at int32
	var a2, D, au, av, aw, ax, a3, E, ay, az, F, aA, G, aB, aC, aD int32
	var aE, aF, a4, H, aG, I, o, a5, a6, g, J, aH, aI, a7, aJ, K int32
	var aK, L, a8, a9, ba, bb, bc, bd, p, s, aL, aM, d, N, aN, aO int32
	var t, aP, be, aQ, aR, u, bf, b, bg, f, bh, i, v, bi, bj, h int32
	var O, aS, bk, aT, P, bl, bm, bn, bo, bp, aU, aV, bq int32
	var w, aW, aX, br int64
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(e) {
		goto f
	}
	if e == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = 0
	if e == 1 {
		ae = Q
		af = Q
		goto g
	}
	R = 0
	l = k
	S = R
	T = R
	q = j
h:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	x = U + aY
	V = x + S
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	W = 4
	X = l + W
	Y = *(*int32)(unsafe.Add(a, uint32(q+W)))
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	y = Y + aZ
	Z = 1
	aa = y + (base.B2i32(uint32(x) < uint32(U))|base.B2i32(uint32(V) < uint32(x)))&Z
	*(*int32)(unsafe.Add(a, uint32(X))) = aa
	ab = base.B2i32(uint32(y) < uint32(Y)) | base.B2i32(uint32(aa) < uint32(y))
	ac = ab & Z
	ad = 8
	z = T + 2
	if e&536870910 != z {
		l = l + ad
		S = ac
		T = z
		q = q + ad
		goto h
	}
	if e&1 == 0 {
		ak = ab
		goto i
	}
	ae = ac
	af = z
g:
	ag = af << 2
	ah = k + ag
	ai = *(*int32)(unsafe.Add(a, uint32(j+ag)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = ai + a0
	aj = A + ae
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj
	ak = base.B2i32(uint32(A) < uint32(ai)) | base.B2i32(uint32(aj) < uint32(A))
i:
	if ak == 0 {
		goto a
	}
	if e == c {
		i = e
		v = k
		goto b
	}
	al = 2
	B = e << (uint(al) % 32)
j:
	am = k + B
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	an = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto a
	}
	ao = B + 4
	if c<<(uint(al)%32) != ao {
		B = ao
		goto j
	}
	i = c
	v = k
b:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != bi {
		aU = v
		goto c
	}
	bj = m.G0
	h = bj - 16
	m.G0 = h
	O = 4
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = aS << 1
	if uint32(O) < uint32(aT) {
		goto k
	}
	P = O
l:
	Fn202(m, h+O, aS, bk, P)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bl != 1 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto n
	}
	I = 0
d:
	o = e - c
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(o) <= uint32(a5-c) {
		p = C
		s = c
		goto e
	}
	a6 = m.G0
	g = a6 - 16
	m.G0 = g
	J = o + c
	if uint32(o) <= uint32(J) {
		goto o
	}
	aH = 0
	Fn27(m, aH, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ap = 0
	if c == 1 {
		aB = ap
		aC = ap
		goto p
	}
	aq = 0
	n = C
	ar = aq
	as = aq
	r = j
q:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	D = at + a2
	au = D + ar
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	av = 4
	aw = n + av
	ax = *(*int32)(unsafe.Add(a, uint32(r+av)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	E = ax + a3
	ay = 1
	az = E + (base.B2i32(uint32(D) < uint32(at))|base.B2i32(uint32(au) < uint32(D)))&ay
	*(*int32)(unsafe.Add(a, uint32(aw))) = az
	F = (base.B2i32(uint32(E) < uint32(ax)) | base.B2i32(uint32(az) < uint32(E))) & ay
	aA = 8
	G = as + 2
	if c&536870910 != G {
		n = n + aA
		ar = F
		as = G
		r = r + aA
		goto q
	}
	if c&1 == 0 {
		I = F
		goto d
	}
	aB = F
	aC = G
p:
	aD = aC << 2
	aE = C + aD
	aF = *(*int32)(unsafe.Add(a, uint32(j+aD)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	H = aF + a4
	aG = H + aB
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG
	I = (base.B2i32(uint32(H) < uint32(aF)) | base.B2i32(uint32(aG) < uint32(H))) & 1
	goto d
e:
	aL = o << 2
	if aL == 0 {
		goto r
	}
	aM = 2
	base.MemoryCopy(m, p+s<<(uint(aM)%32), j+c<<(uint(aM)%32), aL)
r:
	d = s + o
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	if uint32(d) < uint32(c) {
		goto s
	}
	if d == c {
		goto t
	}
	N = p + c<<2
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	aO = aN + I
	*(*int32)(unsafe.Add(a, uint32(N))) = aO
	if uint32(aN) <= uint32(aO) {
		goto a
	}
	if d-c != 1 {
		goto u
	}
	i = d
	v = p
	goto b
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = bc
	s = bd
	goto e
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = aI << 1
	if uint32(J) < uint32(aJ) {
		goto w
	}
	K = J
x:
	aK = 4
	if uint32(aK) < uint32(K) {
		goto y
	}
	L = aK
z:
	Fn202(m, g+4, aI, a7, L)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a8 != 1 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	K = aJ
	goto x
y:
	L = K
	goto z
A:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bb
	m.G0 = g + 16
	goto v
t:
	bg = m.G0
	f = bg - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1076704
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1077516
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u = 1081884
	bf = m.G0
	b = bf - 32
	m.G0 = b
	if uint32(d) < uint32(c) {
		goto B
	}
	if uint32(d) < uint32(d) {
		goto C
	}
	w = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(c) <= uint32(d) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	t = N + 4
	aP = (s+e)<<2 - c<<3 + -4
E:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = be + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto a
	}
	aR = aP + -4
	if aR != 0 {
		t = t + 4
		aP = aR
		goto E
	}
	i = d
	v = p
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	aX = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	aW = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i + aV
	*(*int32)(unsafe.Add(a, uint32(aU+i<<2))) = aV
	goto a
F:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = bp
	goto c
k:
	P = aT
	goto l
m:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bo
	m.G0 = h + 16
	goto F
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, ak, bx, R, h, by, al, b, am, bz, S, i, bA, an, A, B int32
	var bB, c, C, D, bC, d, e, bD, ao, E, T, U, ap, aq, F, G int32
	var bE, bF, bG, H, I, f, j, ar, as, at, au, t, V, J, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, W, aE, X, aF, Y, aG, aH, aI, aJ int32
	var aK, aL, aM, K, aN, aO, aP, aQ, Z, aR, bH, aS, bI, k, bJ, aa int32
	var ab, bK, ac, o, bL, aT, u, aU, aV, p, q, r, bM, g, l, aW int32
	var aX, aY, aZ, v, ad, L, a0, a1, a2, a3, a4, a5, a6, a7, a8, ae int32
	var a9, af, ba, ag, bb, bc, bd, be, bf, bg, bh, N, bi, bj, bk, bl int32
	var ah, bm, bN, bn, bO, n, bP, ai, bQ, aj, s, bR, bo, w, bp, bq int32
	var br, bs, x, y, z, bS int32
	var O, bt, bu, P, bv, bw, bT int64
	_ = bF
	Q = 0
	if l2 == Q {
		b = Q
		goto c
	}
	ak = l2 << 2
	bx = *(*int32)(unsafe.Add(a, uint32(l1+ak+-4)))
	if bx == 0 {
		goto q
	}
	b = l2
c:
	am = l4 << 2
	bz = *(*int32)(unsafe.Add(a, uint32(l3+am+-4)))
	if bz != 0 {
		e = l4
		goto j
	}
	S = am
	i = l4
r:
	bA = *(*int32)(unsafe.Add(a, uint32(l3+-4+S)))
	if bA == 0 {
		goto s
	}
	if uint32(l4) < uint32(i) {
		goto t
	}
	e = i
j:
	bD = base.B2i32(uint32(b) < uint32(e))
	if b == e {
		goto u
	}
	aq = base.B2i32(uint32(e) < uint32(b)) - bD
v:
	switch aq & 255 {
	case 0:
		goto d
	case 1:
		goto w
	default:
	}
	if e != 0 {
		goto x
	}
	g = 4
k:
	if uint32(e) < uint32(b) {
		goto y
	}
	l = b
z:
	aW = l << 2
	if l == 0 {
		goto e
	}
	aX = 0
	if l == 1 {
		ba = aX
		ag = aX
		goto A
	}
	aY = 0
	aZ = aY
	v = g
	ad = aY
	L = l1
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	a2 = a0 - a1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2 - ad
	a3 = 4
	a4 = v + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L+a3)))
	a7 = a5 - a6
	a8 = base.B2i32(uint32(a0) < uint32(a1)) | base.B2i32(uint32(a2) < uint32(ad))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a7 - a8
	ae = base.B2i32(uint32(a5) < uint32(a6)) | base.B2i32(uint32(a7) < uint32(a8))
	a9 = 8
	af = aZ + 2
	if l&-2 != af {
		aZ = af
		v = v + a9
		ad = ae
		L = L + a9
		goto B
	}
	if l&1 == 0 {
		bg = ae
		goto C
	}
	ba = af
	ag = ae
A:
	bb = ba << 2
	bc = g + bb
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(l1+bb)))
	bf = bd - be
	*(*int32)(unsafe.Add(a, uint32(bc))) = bf - ag
	bg = base.B2i32(uint32(bd) < uint32(be)) | base.B2i32(uint32(bf) < uint32(ag))
C:
	if bg == 0 {
		goto e
	}
	if uint32(e) <= uint32(b) {
		goto f
	}
	bh = 2
	N = g + aW
	bi = e<<(uint(bh)%32) - l<<(uint(bh)%32)
D:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bj + -1
	if bj != 0 {
		goto e
	}
	bk = bi + -4
	if bk == 0 {
		goto f
	}
	N = N + 4
	bi = bk
	goto D
E:
	C = 0
	D = 1077140
	bC = m.G0
	d = bC - 32
	m.G0 = d
	if uint32(l2) < uint32(C) {
		goto F
	}
	if uint32(l2) < uint32(h) {
		goto G
	}
	P = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(C) <= uint32(h) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	R = ak
	h = l2
I:
	by = *(*int32)(unsafe.Add(a, uint32(l1+-4+R)))
	if by != 0 {
		goto J
	}
	al = R + -4
	if al != 0 {
		R = al
		h = h + -1
		goto I
	}
	b = Q
	goto c
J:
	if uint32(l2) < uint32(h) {
		goto E
	}
	b = h
	goto c
t:
	A = 0
	B = 1077156
	bB = m.G0
	c = bB - 32
	m.G0 = c
	if uint32(l4) < uint32(A) {
		goto K
	}
	if uint32(l4) < uint32(i) {
		goto L
	}
	O = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(A) <= uint32(i) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	e = 0
	goto j
s:
	an = S + -4
	if an != 0 {
		S = an
		i = i + -1
		goto r
	}
	goto N
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bu = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bu | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bu | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bt = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bt | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	bw = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bw | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bw | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	bv = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bv | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bv | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if uint32(b) < uint32(e) {
		goto O
	}
	j = e
P:
	ar = j << 2
	if j == 0 {
		goto h
	}
	as = 0
	if j == 1 {
		aF = as
		Y = as
		goto Q
	}
	at = 0
	au = at
	t = f
	V = at
	J = l3
R:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = av - aw
	*(*int32)(unsafe.Add(a, uint32(t))) = ax - V
	ay = 4
	az = t + ay
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(J+ay)))
	aC = aA - aB
	aD = base.B2i32(uint32(av) < uint32(aw)) | base.B2i32(uint32(ax) < uint32(V))
	*(*int32)(unsafe.Add(a, uint32(az))) = aC - aD
	W = base.B2i32(uint32(aA) < uint32(aB)) | base.B2i32(uint32(aC) < uint32(aD))
	aE = 8
	X = au + 2
	if j&-2 != X {
		au = X
		t = t + aE
		V = W
		J = J + aE
		goto R
	}
	if j&1 == 0 {
		aL = W
		goto S
	}
	aF = X
	Y = W
Q:
	aG = aF << 2
	aH = f + aG
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l3+aG)))
	aK = aI - aJ
	*(*int32)(unsafe.Add(a, uint32(aH))) = aK - Y
	aL = base.B2i32(uint32(aI) < uint32(aJ)) | base.B2i32(uint32(aK) < uint32(Y))
S:
	if aL == 0 {
		goto h
	}
	if uint32(b) <= uint32(e) {
		goto i
	}
	aM = 2
	K = f + ar
	aN = b<<(uint(aM)%32) - j<<(uint(aM)%32)
T:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aO + -1
	if aO != 0 {
		goto h
	}
	aP = aN + -4
	if aP == 0 {
		goto i
	}
	K = K + 4
	aN = aP
	goto T
U:
	Fn34(m, 4, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	H = b << 2
	I = Fn1865(m, H)
	a = m.M
	if I == 0 {
		goto W
	}
	if H == 0 {
		f = I
		goto g
	}
	base.MemoryCopy(m, I, l1, H)
	f = I
	goto g
d:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bE)
	bF = 0
	bT = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bT
	bG = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG
	return
u:
	if b == 0 {
		goto d
	}
	ao = -4
	E = b << 2
X:
	T = *(*int32)(unsafe.Add(a, uint32(l1+ao+E)))
	U = *(*int32)(unsafe.Add(a, uint32(l3+ao+E)))
	if T != U {
		goto Y
	}
	ap = E + -4
	if ap == 0 {
		goto d
	}
	E = ap
	goto X
Y:
	aq = base.B2i32(uint32(U) < uint32(T)) - base.B2i32(uint32(T) < uint32(U))
	goto v
x:
	F = e << 2
	G = Fn1865(m, F)
	a = m.M
	if G == 0 {
		goto U
	}
	if F == 0 {
		g = G
		goto k
	}
	base.MemoryCopy(m, G, l3, F)
	g = G
	goto k
w:
	if b != 0 {
		goto V
	}
	f = 4
	goto g
W:
	Fn34(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	j = b
	goto P
l:
	aa = 0
	if b != 0 {
		goto Z
	}
	p = aa
	q = 0
	r = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	bM = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bM)
	return
i:
	bI = m.G0
	k = bI - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1076812
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bJ)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1076864
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if uint32(e) <= uint32(b) {
		goto l
	}
	aQ = 2
	Z = l3 + ar
	aR = e<<(uint(aQ)%32) - j<<(uint(aQ)%32)
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bH != 0 {
		goto i
	}
	aS = aR + -4
	if aS == 0 {
		goto l
	}
	Z = Z + 4
	aR = aS
	goto aa
ab:
	Fn34(m, 4, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ab = b << 2
	bK = *(*int32)(unsafe.Add(a, uint32(f+ab+-4)))
	if bK != 0 {
		p = b
		q = b
		r = f
		goto a
	}
	if ab == 0 {
		goto ac
	}
	ac = ab
	o = b
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(f+-4+ac)))
	if bL != 0 {
		goto ae
	}
	aT = ac + -4
	if aT != 0 {
		ac = aT
		o = o + -1
		goto ad
	}
ac:
	if 4 <= uint32(b) {
		goto m
	}
	p = aa
	q = b
	r = f
	goto a
af:
	aU = u << 2
	aV = Fn1870(m, f, aU)
	a = m.M
	if aV == 0 {
		goto ab
	}
	p = u
	q = u
	r = aV
	goto a
m:
	Fn1868(m, f)
	a = m.M
	p = aa
	q = 0
	r = 4
	goto a
ae:
	if uint32(o) < uint32(b) {
		goto ag
	}
	u = b
ah:
	if uint32(o) < uint32(int32(uint32(b)>>2)) {
		goto ai
	}
	p = u
	q = b
	r = f
	goto a
ag:
	u = o
	goto ah
ai:
	if o != 0 {
		goto af
	}
	goto m
y:
	l = e
	goto z
n:
	if e == 0 {
		br = g
		goto o
	}
	ai = e << 2
	bQ = *(*int32)(unsafe.Add(a, uint32(g+ai+-4)))
	if bQ == 0 {
		goto aj
	}
	x = e
	y = e
	z = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bS)
	return
f:
	bO = m.G0
	n = bO - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1076812
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1076864
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(b) <= uint32(e) {
		goto n
	}
	bl = 2
	ah = l1 + aW
	bm = b<<(uint(bl)%32) - l<<(uint(bl)%32)
ak:
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bN != 0 {
		goto f
	}
	bn = bm + -4
	if bn == 0 {
		goto n
	}
	ah = ah + 4
	bm = bn
	goto ak
o:
	bs = 0
	x = bs
	y = bs
	z = br
	goto b
aj:
	if ai == 0 {
		goto al
	}
	aj = ai
	s = e
am:
	bR = *(*int32)(unsafe.Add(a, uint32(g+-4+aj)))
	if bR != 0 {
		goto an
	}
	bo = aj + -4
	if bo != 0 {
		aj = bo
		s = s + -1
		goto am
	}
al:
	if 4 <= uint32(e) {
		goto p
	}
	x = e
	y = 0
	z = g
	goto b
ao:
	bp = w << 2
	bq = Fn1870(m, g, bp)
	a = m.M
	if bq != 0 {
		x = w
		y = w
		z = bq
		goto b
	}
	Fn34(m, 4, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1868(m, g)
	a = m.M
	br = 4
	goto o
an:
	if uint32(s) < uint32(e) {
		goto ap
	}
	w = e
aq:
	if uint32(int32(uint32(e)>>2)) <= uint32(s) {
		x = e
		y = w
		z = g
		goto b
	}
	if s != 0 {
		goto ao
	}
	goto p
ap:
	w = s
	goto aq
}
func Fn233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, ak, t, d, u, al, bF, am, an, ao, ap, aq, v, n, bG, C int32
	var ar, bH, g, D, as, at, au, av, bI, w, c, E, aw, ax, ay, az int32
	var aA, bJ, h, aB, F, aC, o, e, aD, aE, x, G, aF, aG, aH, aI int32
	var R, aJ, aK, aL, aM, H, bK, b, S, I, aN, aO, T, aP, aQ, bL int32
	var U, aR, aS, aT, aU, bM, V, aV, aW, aX, W, aY, aZ, a0, a1, bN int32
	var bO, X, J, a2, bP, i, K, Y, f, L, bQ, k, Z, a3, bR, a4 int32
	var aa, bS, bT, bU, bV, a5, a6, y, N, z, a7, bW, ab, ac, ad, bX int32
	var a8, a9, ba, O, l, ae, bb, bc, bY, j, bZ, bd, af, b0, be, ag int32
	var p, b1, bf, bg, A, bh, bi, q, r, s, b2 int32
	var b3, bj, bk, P, bl, b4, bm, bn, bo, bp, ah, bq, br, bs, bt, ai int64
	var bu, b5, b6, bv, bw, bx, b7, b8, by, aj, bz, b9, ca, bA, bB, Q int64
	var bC, bD, bE, cb int64
	B = l3 + -1
	if l3 == 0 {
		goto l
	}
	ak = l3 + -2
	if l3 == 1 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = t - l3 + 1
	u = d << 2
	al = 0
	if 1073741823 < uint32(d) {
		C = al
		goto b
	}
	if 2147483644 < uint32(u) {
		C = al
		goto b
	}
	if d != 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = bF
	Y = 0
	f = 4
	L = t
o:
	if L != K {
		goto p
	}
	bQ = m.G0
	k = bQ - 16
	m.G0 = k
	Z = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = a3 << 1
	if uint32(Z) < uint32(a4) {
		goto q
	}
	aa = Z
r:
	Fn202(m, k+Z, a3, bR, aa)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bS != 1 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, bT, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bP = m.G0
	i = bP - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	bE = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bE | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bE | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1077576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = 2
	at = l3 & 1
	au = 0
	av = au - l3&-2
	P = base.I64_extend_i32_u(an)
	bl = P << 32
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = au
	c = t
	E = D + (t<<(uint(as)%32) - l3<<(uint(as)%32))
	aw = d
u:
	if c != 0 {
		goto v
	}
	Fn80(m, 1070412, 43, 1077608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ar = 1
	bH = m.G0
	g = bH - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	bk = base.I64_extend_i32_u(ar) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bk | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bk | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1077592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if C == 0 {
		goto w
	}
	Fn34(m, C, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	am = 2
	an = *(*int32)(unsafe.Add(a, uint32(l2+B<<(uint(am)%32))))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2+ak<<(uint(am)%32)))))
	ao = 1
	if u != 0 {
		goto x
	}
	v = 0
g:
	n = Fn1865(m, v)
	a = m.M
	if n == 0 {
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n+-4))))
	if bG&3 == 0 {
		goto c
	}
	if v == 0 {
		goto c
	}
	base.MemoryFill(m, n, int32(0), v)
c:
	if n != 0 {
		goto t
	}
	C = 4
	goto b
x:
	bj = base.I64_extend_i32_u(u) * base.I64_extend_i32_u(ao)
	ap = base.I32_wrap_i64(bj)
	if uint32(ao|u) < 65536 {
		v = ap
		goto g
	}
	if base.I32_wrap_i64(int64(uint64(bj)>>32)) != 0 {
		goto y
	}
	aq = ap
z:
	v = aq
	goto g
y:
	aq = -1
	goto z
w:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if c == 1 {
		goto A
	}
	ax = D + c<<2
	ay = *(*int32)(unsafe.Add(a, uint32(ax+-4)))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(ax+-8))))
	if uint32(w) < uint32(an) {
		goto B
	}
	az = -1
	bm = base.I64_extend_i32_u(ay) + base.I64_extend_i32_u(w)
	if 4294967295 < uint64(bm) {
		o = az
		goto h
	}
	aB = az
	ah = bm
C:
	F = aB
	bq = 0 - bl + ah<<32 + b4
	br = ah
D:
	bs = bq + bl
	if uint64(base.I64_extend_i32_u(F)*b3) <= uint64(bs) {
		o = F
		goto h
	}
	aC = F + -1
	bt = br + P
	if uint64(bt) < 4294967296 {
		F = aC
		bq = bs
		br = bt
		goto D
	}
	o = aC
h:
	e = aw + -1
	if uint32(c) < uint32(e) {
		goto E
	}
	aD = e << 2
	if c == e {
		X = o
		goto i
	}
	aE = D + aD
	ai = base.I64_extend_i32_u(o)
	if B != 0 {
		goto F
	}
	aJ = 0
	bz = 4294967295
G:
	aK = aJ << 2
	aL = aE + aK
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(aL))))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(l2+aK))))
	bA = bz + b9 - ai*ca + -8589934591
	*(*uint32)(unsafe.Add(a, uint32(aL))) = uint32(bA)
	bB = int64(uint64(bA) >> 32)
H:
	if uint32(base.I32_wrap_i64(bB)^-1) <= uint32(w) {
		X = o
		goto i
	}
	if B != 0 {
		goto I
	}
	aM = 0
	aY = aM
	aZ = aM
J:
	a0 = aY << 2
	a1 = aE + a0
	bN = *(*int32)(unsafe.Add(a, uint32(l2+a0)))
	bO = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bN + bO + aZ
K:
	X = o + -1
i:
	*(*int32)(unsafe.Add(a, uint32(n+aD))) = X
	J = c + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	a2 = *(*int32)(unsafe.Add(a, uint32(D+J<<2)))
	if e == 0 {
		K = bI
		Y = a2
		f = n
		L = J
		goto o
	}
	w = a2
	c = J
	E = E + -4
	aw = e
	goto u
B:
	bo = base.I64_extend_i32_u(w)<<32 | base.I64_extend_i32_u(ay)
	bp = base.I64_div_u_s(bo, P)
	aB = base.I32_wrap_i64(bp)
	ah = bo - bp*P
	goto C
A:
	aA = 1
	bJ = m.G0
	h = bJ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	bn = base.I64_extend_i32_u(aA) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bn | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bn | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1077624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	S = 0
	I = S
	aN = S
	aO = S
L:
	T = E + I
	aP = l2 + I
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aQ + bL
	aR = U + aO
	*(*int32)(unsafe.Add(a, uint32(T))) = aR
	aS = 4
	aT = T + aS
	aU = *(*int32)(unsafe.Add(a, uint32(aP+aS)))
	bM = *(*int32)(unsafe.Add(a, uint32(aT)))
	V = aU + bM
	aV = 1
	aW = V + (base.B2i32(uint32(U) < uint32(aQ))|base.B2i32(uint32(aR) < uint32(U)))&aV
	*(*int32)(unsafe.Add(a, uint32(aT))) = aW
	aX = (base.B2i32(uint32(V) < uint32(aU)) | base.B2i32(uint32(aW) < uint32(V))) & aV
	W = aN + -2
	if av != W {
		I = I + 8
		aN = W
		aO = aX
		goto L
	}
	if at == 0 {
		goto K
	}
	aY = 0 - W
	aZ = aX
	goto J
E:
	H = 1077640
	bK = m.G0
	b = bK - 32
	m.G0 = b
	if uint32(c) < uint32(e) {
		goto M
	}
	if uint32(c) < uint32(c) {
		goto N
	}
	Q = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e) <= uint32(c) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	x = E
	G = l2
	bu = 4294967295
	aF = 0
P:
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	bv = -8589934591
	bw = bu + b5 - ai*b6 + bv
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(bw)
	aG = 4
	aH = x + aG
	bx = 32
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(aH))))
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(G+aG))))
	by = int64(uint64(bw)>>(uint(bx)%64)) + b7 - ai*b8 + bv
	*(*uint32)(unsafe.Add(a, uint32(aH))) = uint32(by)
	aj = int64(uint64(by) >> (uint(bx) % 64))
	aI = 8
	R = aF + -2
	if av != R {
		x = x + aI
		G = G + aI
		bu = aj
		aF = R
		goto P
	}
	if at == 0 {
		bB = aj
		goto H
	}
	aJ = 0 - R
	bz = aj
	goto G
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	bD = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	bC = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = N + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	a7 = z << 2
	bW = *(*int32)(unsafe.Add(a, uint32(y+a7+-4)))
	if bW != 0 {
		l = z
		goto d
	}
	ab = 0
	if a7 == ab {
		O = ab
		goto e
	}
	ac = N << 2
	ad = N
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(y+ac)))
	if bX != 0 {
		goto R
	}
	a8 = -4
	a9 = ac + a8
	if a9 == a8 {
		O = ab
		goto e
	}
	ac = a9
	ad = ad + -1
	goto Q
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(a6+L<<2))) = Y
	y = a6
	N = L
	goto j
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(a5+K<<2))) = Y
	y = a5
	N = K
	goto j
q:
	aa = a4
	goto r
s:
	bV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bV
	m.G0 = k + 16
	goto S
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(int32(uint32(ae)>>2)) <= uint32(l) {
		goto k
	}
	if uint32(ae) < uint32(l) {
		goto T
	}
	if ae == 0 {
		goto k
	}
	if l != 0 {
		goto U
	}
	Fn1868(m, y)
	a = m.M
	bd = 4
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bd
k:
	af = 0
	if d != 0 {
		goto W
	}
	q = af
	r = 0
	s = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b2
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cb
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	l = O
	goto d
R:
	ba = ad + 1
	if uint32(z) < uint32(ba) {
		l = z
		goto d
	}
	O = ba
	goto e
T:
	bY = m.G0
	j = bY - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1076713
	bZ = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bb = l << 2
	bc = Fn1870(m, y, bb)
	a = m.M
	if bc != 0 {
		bd = bc
		goto V
	}
	Fn34(m, 4, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn34(m, 4, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(f+d<<2+-4)))
	if b0 != 0 {
		q = d
		r = d
		s = f
		goto a
	}
	be = 2
	ag = t<<(uint(be)%32) - l3<<(uint(be)%32)
	p = d
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(f+ag)))
	if b1 != 0 {
		goto Z
	}
	bf = -4
	bg = ag + bf
	if bg != bf {
		ag = bg
		p = p + -1
		goto Y
	}
	if 4 <= uint32(d) {
		goto f
	}
	q = af
	r = d
	s = f
	goto a
aa:
	bh = A << 2
	bi = Fn1870(m, f, bh)
	a = m.M
	if bi == 0 {
		goto X
	}
	q = A
	r = A
	s = bi
	goto a
f:
	Fn1868(m, f)
	a = m.M
	q = af
	r = 0
	s = 4
	goto a
Z:
	if uint32(p) < uint32(d) {
		goto ab
	}
	A = d
ac:
	if uint32(p) < uint32(int32(uint32(d)>>2)) {
		goto ad
	}
	q = A
	r = d
	s = f
	goto a
ab:
	A = p
	goto ac
ad:
	if p != 0 {
		goto aa
	}
	goto f
	goto f
}
func Fn277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, n, c, k, V, x, a7, g, a8, W, e, a9, ba, h, bb, b int32
	var X, E, F, Y, G, Z, aa, ab, ac, ad, d, H, bc, ae, o, af int32
	var I, u, ag, J, K, ah, ai, bd, v, aj, be, ak, p, al, am, an int32
	var ao, ap, aq, ar, q, y, as, i, at, f, z, r, au, w, L, N int32
	var av, aw, ax, ay, az, O, A, aA, aB, aC, aD, P, aE, Q, R, aF int32
	var aG, bf, B, aH, S, aI, aJ, aK, aL, aM, C, T, bg, j, bh, aN int32
	var s, t, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, bi, aX, bj, aY, bk, aZ, a0, bl, bm int64
	var bn, bo, bp, bq, br, bs, U, bt, a1, a2, D, a3, bu, a4, bv, a5 int64
	var a6, bw, bx, by int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l + l2
	if uint32(n) < uint32(l) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = c + 1
	V = int32(uint32(k) >> 3)
	if uint32(c) < 8 {
		goto h
	}
	x = V * 7
i:
	if uint32(int32(uint32(x)>>1)) < uint32(n) {
		goto j
	}
	if k != 0 {
		goto k
	}
	an = n
	ao = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao - l
	s = an
	t = -1
a:
	aO = s
	aP = t
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	return
d:
	s = aN
	t = 0
	goto a
n:
	if l4 != 0 {
		goto o
	}
	aO = i
	aP = 8
	goto m
b:
	if l4 != 0 {
		goto p
	}
	s = T
	t = 0
	goto a
e:
	y = q + 8
	as = q << 4
	i = y + as
	if uint32(i) < uint32(y) {
		T = i
		goto b
	}
	if 2147483640 < uint32(i) {
		T = i
		goto b
	}
	at = Fn1865(m, i)
	a = m.M
	if at == 0 {
		goto n
	}
	f = at + as
	if y == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(255), y)
q:
	z = -1
	r = q + z
	if uint32(q) < 9 {
		goto r
	}
	au = int32(uint32(q)>>3) * 7
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		aM = i
		goto t
	}
	bs = *(*int64)(unsafe.Add(a, uint32(w)))
	L = 0
	N = w
	U = (bs ^ -1) & -9187201950435737472
	av = l
u:
	if U != 0 {
		A = L
		aA = N
		D = U
		goto v
	}
	aw = L
	ax = N
w:
	ay = 8
	az = aw + ay
	O = ax + ay
	bt = *(*int64)(unsafe.Add(a, uint32(O)))
	a1 = -9187201950435737472
	a2 = bt & a1
	if a2 == a1 {
		aw = az
		ax = O
		goto w
	}
	A = az
	aA = O
	D = a2 ^ -9187201950435737472
v:
	aB = int32(uint32(base.I32_wrap_i64(base.I64_ctz(D)))>>3) + A
	a3 = *(*int64)(unsafe.Add(a, uint32(w-aB<<4+-16)))
	aC = 656542357
	aD = (base.I32_rotl(base.I32_wrap_i64(a3)*aC, int32(5)) ^ base.I32_wrap_i64(int64(uint64(a3)>>32))) * aC
	P = aD & r
	bu = *(*int64)(unsafe.Add(a, uint32(f+P)))
	a4 = bu & -9187201950435737472
	if a4 != 0 {
		aF = P
		a6 = a4
		goto x
	}
	aE = P
	Q = 8
y:
	R = (aE + Q) & r
	bv = *(*int64)(unsafe.Add(a, uint32(f+R)))
	a5 = bv & -9187201950435737472
	if a5 == 0 {
		aE = R
		Q = Q + 8
		goto y
	}
	aF = R
	a6 = a5
x:
	aG = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a6)))>>3) + aF) & r
	bf = int32(*(*int8)(unsafe.Add(a, uint32(f+aG))))
	if bf < 0 {
		B = aG
		goto z
	}
	bw = *(*int64)(unsafe.Add(a, uint32(f)))
	B = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw&-9187201950435737472))) >> 3)
z:
	aH = int32(uint32(aD) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f+(B+-8)&r+8))) = uint8(aH)
	S = -1
	aI = 4
	aJ = f + (B^S)<<(uint(aI)%32)
	aK = w + (aB^S)<<(uint(aI)%32)
	bx = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = by
	aL = av + S
	if aL != 0 {
		L = A
		N = aA
		U = (D + -1) & D
		av = aL
		goto u
	}
	aM = A
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au - l
	if c == 0 {
		s = aM
		t = z
		goto a
	}
	C = (c<<4 + 23) & -16
	if c+C == -9 {
		s = C
		t = z
		goto a
	}
	Fn1868(m, w-C)
	a = m.M
	s = C
	t = z
	goto a
A:
	ap = 4
	aq = 8
	if uint32(e) < uint32(ap) {
		goto B
	}
	ar = e&aq + aq
C:
	q = ar
	goto e
k:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = 0
	E = V + base.B2i32(k&7 != X)
	if E == 1 {
		ac = X
		goto D
	}
	F = 0
	Y = E & 1073741822
E:
	G = b + F
	aQ = *(*int64)(unsafe.Add(a, uint32(G)))
	aR = -1
	aS = 7
	aT = 72340172838076673
	aU = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(G))) = int64(uint64(aQ^aR)>>(uint(aS)%64))&aT + (aQ | aU)
	Z = G + 8
	aV = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = int64(uint64(aV^aR)>>(uint(aS)%64))&aT + (aV | aU)
	aa = F + 16
	ab = Y + -2
	if ab != 0 {
		F = aa
		Y = ab
		goto E
	}
	if E&1 == 0 {
		goto F
	}
	ac = aa
D:
	ad = b + ac
	aW = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = int64(uint64(aW^-1)>>7)&72340172838076673 + (aW | 9187201950435737471)
F:
	if uint32(k) < 8 {
		goto G
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+k))) = bi
f:
	d = 0
H:
	H = b + d
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bc != 128 {
		goto c
	}
	ae = 4
	o = b + (d^-1)<<(uint(ae)%32)
I:
	aX = *(*int64)(unsafe.Add(a, uint32(b-d<<(uint(ae)%32)+-16)))
	af = 656542357
	I = (base.I32_rotl(base.I32_wrap_i64(aX)*af, int32(5)) ^ base.I32_wrap_i64(int64(uint64(aX)>>32))) * af
	u = I & c
	bj = *(*int64)(unsafe.Add(a, uint32(b+u)))
	aY = bj & -9187201950435737472
	if aY != 0 {
		ah = u
		a0 = aY
		goto J
	}
	ag = u
	J = 8
K:
	K = (ag + J) & c
	bk = *(*int64)(unsafe.Add(a, uint32(b+K)))
	aZ = bk & -9187201950435737472
	if aZ == 0 {
		ag = K
		J = J + 8
		goto K
	}
	ah = K
	a0 = aZ
J:
	ai = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a0)))>>3) + ah) & c
	bd = int32(*(*int8)(unsafe.Add(a, uint32(b+ai))))
	if bd < 0 {
		v = ai
		goto L
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	v = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bl&-9187201950435737472))) >> 3)
L:
	if uint32((v-u^(d-u))&c) < 8 {
		goto M
	}
	aj = b + v
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = int32(uint32(I) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(b+(v+-8)&c+8))) = uint8(ak)
	p = b + (v^-1)<<4
	if be == 255 {
		goto N
	}
	bm = *(*int64)(unsafe.Add(a, uint32(o)))
	bn = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bn
	*(*int64)(unsafe.Add(a, uint32(p))) = bm
	bo = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bo
	goto I
j:
	W = x + 1
	if uint32(W) < uint32(n) {
		goto O
	}
	e = W
P:
	if uint32(e) < 15 {
		goto A
	}
	if 536870911 < uint32(e) {
		goto Q
	}
	a9 = base.I32_div_u_s(e<<3, int32(7))
	if 117440512 < uint32(e) {
		T = e
		goto b
	}
	q = int32(1) << (uint(32-base.I32_clz(a9+-1)) % 32)
	goto e
g:
	if l4 == 0 {
		aN = n
		goto d
	}
	a7 = m.G0
	g = a7 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1076484
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = c
	goto i
O:
	e = n
	goto P
Q:
	if l4 == 0 {
		aN = e
		goto d
	}
	ba = m.G0
	h = ba - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1076484
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, b+8, b, k)
	goto f
R:
	an = d
	ao = x
	goto l
c:
	if d != c {
		d = d + 1
		goto H
	}
	goto R
N:
	am = 255
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(b+(d+-8)&c+8))) = uint8(am)
	bq = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(p))) = br
	goto c
M:
	al = int32(uint32(I) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b+(d+-8)&c+8))) = uint8(al)
	goto c
B:
	ar = ap
	goto C
r:
	au = r
	goto s
p:
	bg = m.G0
	j = bg - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1076484
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1632(m, i, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aM, b, ag, aN, aO, B, aP, C, D, V, ah, k, c, aQ, aR, ai int32
	var W, aS, v, E, aj, aT, aU, g, aV, F, aW, G, p, ak, al, am int32
	var an, l, d, aX, aY, ao, X, aZ, w, H, ap, a0, a1, h, a2, I int32
	var a3, J, q, aq, ar, as, r, a4, at, K, au, x, y, av, Y, s int32
	var a5, aw, L, n, N, O, ax, e, a6, a7, ay, Z, a8, z, P, az int32
	var a9, ba, i, bb, Q, bc, R, t, aA, aB, aC, aa, aD, aE, ab, ac int32
	var aF, o, f, bd, be, aG, ad, bf, A, S, aH, bg, bh, j, bi, T int32
	var bj, U, u, aI, aJ, aK, bk, ae, bl, af, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, aL, bB int64
	var bC, bD, bE, bF, bG, bH, bI int64
	aM = m.G0
	b = aM - 48
	m.G0 = b
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ag {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aF = 4
	o = l0 + aF
	f = l1 + aF
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bd&3 + -1 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = be
	bG = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bG
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	m.G0 = b + 48
	return
y:
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1632(m, 120, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn34(m, 8, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn34(m, 8, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn34(m, 4, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ae = Fn1865(m, 120)
	a = m.M
	if ae == 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn969(m, ae, bl)
	a = m.M
	af = Fn1865(m, 40)
	a = m.M
	if af == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn279(m, af, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bI
	goto a
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn279(m, ac, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	goto a
u:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		goto E
	}
	ab = 8
g:
	ac = Fn1865(m, 40)
	a = m.M
	if ac != 0 {
		goto D
	}
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	an = 4
	l = l0 + an
	d = l1 + an
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aX&3 + -1 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aY
	bt = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bt
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if r != 0 {
		goto H
	}
	Y = 8
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	goto a
s:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ah = 4
	k = l0 + ah
	c = l1 + ah
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aQ&3 + -1 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aR
	bq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bq
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	goto a
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if B != 0 {
		goto K
	}
	V = 4
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	goto a
q:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aN)
	goto a
K:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	C = B << 2
	D = Fn1865(m, C)
	a = m.M
	if D == 0 {
		goto C
	}
	if C == 0 {
		V = D
		goto k
	}
	base.MemoryCopy(m, D, aP, C)
	V = D
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	goto j
b:
	p = Fn1864(m, 16)
	a = m.M
	if p != 0 {
		goto L
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aW
	br = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = br
	goto j
J:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	W = ai ^ 3
	aS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = aS
N:
	if 4294967293 < uint32(v) {
		goto O
	}
	E = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if E == v {
		goto P
	}
	aj = E
Q:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aj
	if E != v {
		v = E
		goto N
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = ai
	al = aU
	am = aT
	goto l
O:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 0 {
		goto R
	}
	G = 1
	goto b
P:
	aj = v + 1
	goto Q
R:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = Fn1864(m, g)
	a = m.M
	if F == 0 {
		goto M
	}
	if g == 0 {
		G = F
		goto b
	}
	base.MemoryCopy(m, F, aV, g)
	G = F
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	ak = p | 3
	al = G
	am = g
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	goto h
c:
	q = Fn1864(m, 16)
	a = m.M
	if q != 0 {
		goto S
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a3
	bu = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bu
	goto h
G:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	X = ao ^ 3
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = aZ
U:
	if 4294967293 < uint32(w) {
		goto V
	}
	H = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if H == w {
		goto W
	}
	ap = H
X:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ap
	if H != w {
		w = H
		goto U
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = ao
	ar = a1
	as = a0
	goto m
V:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto Y
	}
	J = 1
	goto c
W:
	ap = w + 1
	goto X
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = Fn1864(m, h)
	a = m.M
	if I == 0 {
		goto T
	}
	if h == 0 {
		J = I
		goto c
	}
	base.MemoryCopy(m, I, a2, h)
	J = I
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	aq = q | 3
	ar = J
	as = h
	goto m
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = r * 40
	K = Fn1865(m, at)
	a = m.M
	if K == 0 {
		goto B
	}
	au = r
	x = 0
Z:
	if r*40 == x {
		Y = K
		goto i
	}
	Fn279(m, b+8, a4+x)
	a = m.M
	y = K + x
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = bz
	av = au + -1
	if av != 0 {
		au = av
		x = x + 40
		goto Z
	}
	Y = K
	goto i
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = s * 24
	L = Fn1865(m, aw)
	a = m.M
	if L == 0 {
		goto A
	}
	n = b + 16
	N = 0
	O = a5
	ax = s
aa:
	if s*24 == N {
		ab = L
		goto g
	}
	aL = *(*int64)(unsafe.Add(a, uint32(O)))
	e = O + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch a6&3 + -1 {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a7
	bB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bB
n:
	aa = L + N
	*(*int64)(unsafe.Add(a, uint32(aa))) = aL
	bD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aD = 24
	aE = ax + -1
	if aE != 0 {
		N = N + aD
		O = O + aD
		ax = aE
		goto aa
	}
	ab = L
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	goto n
d:
	t = Fn1864(m, 16)
	a = m.M
	if t != 0 {
		goto ad
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn27(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bc
	bC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bC
	goto n
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = ay ^ 3
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = a8
af:
	if 4294967293 < uint32(z) {
		goto ag
	}
	P = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if P == z {
		goto ah
	}
	az = P
ai:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	if P != z {
		z = P
		goto af
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = ay
	aB = ba
	aC = a9
	goto o
ag:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		goto aj
	}
	R = 1
	goto d
ah:
	az = z + 1
	goto ai
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = Fn1864(m, i)
	a = m.M
	if Q == 0 {
		goto ae
	}
	if i == 0 {
		R = Q
		goto d
	}
	base.MemoryCopy(m, Q, bb, i)
	R = Q
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	aA = t | 3
	aB = R
	aC = i
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	goto f
e:
	u = Fn1864(m, 16)
	a = m.M
	if u != 0 {
		goto ak
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bj
	bH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bH
	goto f
x:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = aG ^ 3
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = bf
am:
	if 4294967293 < uint32(A) {
		goto an
	}
	S = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if S == A {
		goto ao
	}
	aH = S
ap:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aH
	if S != A {
		A = S
		goto am
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = aG
	aJ = bh
	aK = bg
	goto p
an:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j != 0 {
		goto aq
	}
	U = 1
	goto e
ao:
	aH = A + 1
	goto ap
aq:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = Fn1864(m, j)
	a = m.M
	if T == 0 {
		goto al
	}
	if j == 0 {
		U = T
		goto e
	}
	base.MemoryCopy(m, T, bi, j)
	U = T
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	aI = u | 3
	aJ = U
	aK = j
	goto p
}
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, p, c, f, aa, x, b, ab, A, B, ac, C, ad, ae, af, ag int32
	var ah, a5, g, a6, ai, h, a7, a8, i, a9, d, D, ba, aj, E, F int32
	var ak, G, s, H, al, I, am, an, bb, t, ao, bc, ap, J, bd, be int32
	var K, aq, bf, j, ar, as, bg, at, au, av, q, L, N, k, aw, e int32
	var O, r, y, P, Q, ax, ay, az, aA, aB, R, aC, S, aD, T, aE int32
	var U, V, aF, W, aG, aH, bh, u, aI, bi, aJ, X, aK, Y, bj, l int32
	var bk, bl, n, aL, v, w, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, bm, bn, aV, bo, aW, aX, bp, aY, bq int64
	var Z, br, aZ, a0, z, bs, a1, bt, a2, a3, bu, a4 int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = o + l2
	if uint32(p) < uint32(o) {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = c + 1
	aa = int32(uint32(f) >> 3)
	if uint32(c) < 8 {
		goto j
	}
	x = aa * 7
k:
	if uint32(int32(uint32(x)>>1)) < uint32(p) {
		goto l
	}
	if f == 0 {
		au = p
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = 0
	A = aa + base.B2i32(f&7 != ab)
	if A == 1 {
		ag = ab
		goto m
	}
	B = 0
	ac = A & 1073741822
n:
	C = b + B
	aO = *(*int64)(unsafe.Add(a, uint32(C)))
	aP = -1
	aQ = 7
	aR = 72340172838076673
	aS = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(C))) = int64(uint64(aO^aP)>>(uint(aQ)%64))&aR + (aO | aS)
	ad = C + 8
	aT = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = int64(uint64(aT^aP)>>(uint(aQ)%64))&aR + (aT | aS)
	ae = B + 16
	af = ac + -2
	if af != 0 {
		B = ae
		ac = af
		goto n
	}
	if A&1 == 0 {
		goto o
	}
	ag = ae
m:
	ah = b + ag
	aU = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = int64(uint64(aU^-1)>>7)&72340172838076673 + (aU | 9187201950435737471)
o:
	if uint32(f) < 8 {
		goto p
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+f))) = bm
e:
	d = 0
q:
	D = b + d
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ba != 128 {
		goto b
	}
	aj = b - d<<2 + -4
	E = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(l4) <= uint32(E) {
		aq = E
		goto r
	}
	F = b + (d^-1)<<2
	ak = E
s:
	G = *(*int32)(unsafe.Add(a, uint32(l3+ak*136)+128))
	s = G & c
	bn = *(*int64)(unsafe.Add(a, uint32(b+s)))
	aV = bn & -9187201950435737472
	if aV != 0 {
		am = s
		aX = aV
		goto t
	}
	H = 8
	al = s
u:
	I = (al + H) & c
	bo = *(*int64)(unsafe.Add(a, uint32(b+I)))
	aW = bo & -9187201950435737472
	if aW == 0 {
		H = H + 8
		al = I
		goto u
	}
	am = I
	aX = aW
t:
	an = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aX)))>>3) + am) & c
	bb = int32(*(*int8)(unsafe.Add(a, uint32(b+an))))
	if bb < 0 {
		t = an
		goto v
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	t = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp&-9187201950435737472))) >> 3)
v:
	if uint32((t-s^(d-s))&c) < 8 {
		goto w
	}
	ao = b + t
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = int32(uint32(G) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(b+(t+-8)&c+8))) = uint8(ap)
	J = b - t<<2 + -4
	if bc == 255 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	K = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(K) < uint32(l4) {
		ak = K
		goto s
	}
	aq = K
r:
	bf = m.G0
	j = bf - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	aY = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aY | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aY | base.I64_extend_i32_u(j+12)
	Fn92(m, 1048832, j+16, 1088564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	return
a:
	aM = v
	aN = w
	goto f
g:
	v = aL
	w = 0
	goto a
y:
	bl = m.G0
	n = bl - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	a4 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = a4 | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a4 | base.I64_extend_i32_u(n+12)
	Fn92(m, 1048832, n+16, 1088564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if l5 != 0 {
		goto A
	}
	aM = k
	aN = 8
	goto f
c:
	if l5 != 0 {
		goto B
	}
	v = Y
	w = 0
	goto a
h:
	L = (q<<2 + 4) & -8
	N = q + 8
	k = L + N
	if uint32(k) < uint32(L) {
		Y = k
		goto c
	}
	if 2147483640 < uint32(k) {
		Y = k
		goto c
	}
	aw = Fn1865(m, k)
	a = m.M
	if aw == 0 {
		goto z
	}
	e = aw + L
	if N == 0 {
		goto C
	}
	base.MemoryFill(m, e, int32(255), N)
C:
	O = -1
	r = q + O
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		X = k
		goto D
	}
	bq = *(*int64)(unsafe.Add(a, uint32(y)))
	P = y
	Q = 0
	ax = o
	Z = (bq ^ -1) & -9187201950435737472
E:
	if Z != 0 {
		aC = P
		S = Q
		z = Z
		goto F
	}
	ay = P
	az = Q
G:
	aA = 8
	aB = az + aA
	R = ay + aA
	br = *(*int64)(unsafe.Add(a, uint32(R)))
	aZ = -9187201950435737472
	a0 = br & aZ
	if a0 == aZ {
		ay = R
		az = aB
		goto G
	}
	aC = R
	S = aB
	z = a0 ^ -9187201950435737472
F:
	aD = y - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(z)))>>3)+S)<<2 + -4
	T = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(l4) <= uint32(T) {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3+T*136)+128))
	U = aE & r
	bs = *(*int64)(unsafe.Add(a, uint32(e+U)))
	a1 = bs & -9187201950435737472
	if a1 != 0 {
		aG = U
		a3 = a1
		goto H
	}
	V = 8
	aF = U
I:
	W = (aF + V) & r
	bt = *(*int64)(unsafe.Add(a, uint32(e+W)))
	a2 = bt & -9187201950435737472
	if a2 == 0 {
		V = V + 8
		aF = W
		goto I
	}
	aG = W
	a3 = a2
H:
	aH = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a3)))>>3) + aG) & r
	bh = int32(*(*int8)(unsafe.Add(a, uint32(e+aH))))
	if bh < 0 {
		u = aH
		goto J
	}
	bu = *(*int64)(unsafe.Add(a, uint32(e)))
	u = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bu&-9187201950435737472))) >> 3)
J:
	aI = int32(uint32(aE) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(e+(u+-8)&r+8))) = uint8(aI)
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(e-u<<2+-4))) = bi
	aJ = ax + -1
	if aJ != 0 {
		P = aC
		Q = S
		ax = aJ
		Z = (z + -1) & z
		goto E
	}
	X = u
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if uint32(q) < 9 {
		goto K
	}
	aK = int32(uint32(q)>>3) * 7
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK - o
	if c == 0 {
		v = X
		w = O
		goto a
	}
	Fn1868(m, y-(f<<2+4)&-8)
	a = m.M
	v = X
	w = O
	goto a
M:
	av = 4
	q = h&av + av
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x - o
	v = au
	w = -1
	goto a
p:
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, b, f)
	goto e
l:
	ai = x + 1
	if uint32(ai) < uint32(p) {
		goto N
	}
	h = ai
O:
	if uint32(h) < 8 {
		goto M
	}
	if 536870911 < uint32(h) {
		goto P
	}
	a7 = base.I32_div_u_s(h<<3, int32(7))
	if 469762048 < uint32(h) {
		Y = h
		goto c
	}
	q = int32(1) << (uint(32-base.I32_clz(a7+-1)) % 32)
	goto h
i:
	if l5 == 0 {
		aL = p
		goto g
	}
	a5 = m.G0
	g = a5 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1076528
	a6 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1076556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	x = c
	goto k
N:
	h = p
	goto O
P:
	if l5 == 0 {
		aL = h
		goto g
	}
	a8 = m.G0
	i = a8 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1076528
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1076556
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	au = at
	goto d
b:
	at = d + 1
	if d != c {
		d = at
		goto q
	}
	goto Q
x:
	as = 255
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(b+(d+-8)&c+8))) = uint8(as)
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	goto b
w:
	ar = int32(uint32(G) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b+(d+-8)&c+8))) = uint8(ar)
	goto b
K:
	aK = r
	goto L
B:
	bj = m.G0
	l = bj - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1076528
	bk = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1076556
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1632(m, k, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, r, g, p, aE, F, bT, j, bU, aF, k, bV, aG, aH, aI, s int32
	var Q, R, l, aJ, i, G, t, aK, A, S, aL, T, aM, aN, aO, aP int32
	var U, H, aQ, aR, aS, bW, b, I, u, V, v, W, aT, aU, bX, aV int32
	var bY, aW, bZ, aX, X, b0, Y, Z, aa, aY, aZ, a0, ab, b1, ac, ad int32
	var a1, ae, af, J, ag, a2, ah, ai, a3, a4, b2, K, a5, aj, a6, B int32
	var C, a7, a8, L, ak, b3, n, b4, b5, o, b6, f, a9, al, am, ba int32
	var an, bb, bc, bd, be, bf, h, ao, b7, bg, d, b8, c, N, w, ap int32
	var x, aq, bh, bi, b9, bj, ca, bk, cb, bl, ar, cc, as, at, au, bm int32
	var bn, bo, av, cd, aw, ax, bp, ay, az, O, D, bq, aA, aB, br, bs int32
	var ce, E, bt, cf, bu, e, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var bv, bw, bx, by, bz, y, z, bA, bB int32
	var bC, cq, aC, cr, bD, bE, P, bF, cs, bG, ct, bH, bI, cu, cv, cw int64
	var cx, cy, cz, bJ, bK, bL, bM, bN, bO, bP, cA, aD, cB, bQ, cC, bR int64
	var bS, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = q + l2
	if uint32(r) < uint32(q) {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = g + 1
	aE = int32(uint32(p) >> 3)
	if uint32(g) < 8 {
		goto n
	}
	F = aE * 7
o:
	if uint32(int32(uint32(F)>>1)) < uint32(r) {
		goto p
	}
	if p != 0 {
		goto q
	}
	bx = r
	by = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = by - q
	y = bx
	z = -1
a:
	bA = y
	bB = z
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB
	return
h:
	y = bz
	z = 0
	goto a
t:
	Fn1632(m, l, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = 0
	al = aE + base.B2i32(p&7 != a9)
	if al == 1 {
		be = a9
		goto u
	}
	am = 0
	ba = al & 1073741822
v:
	an = f + am
	bJ = *(*int64)(unsafe.Add(a, uint32(an)))
	bK = -1
	bL = 7
	bM = 72340172838076673
	bN = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(an))) = int64(uint64(bJ^bK)>>(uint(bL)%64))&bM + (bJ | bN)
	bb = an + 8
	bO = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = int64(uint64(bO^bK)>>(uint(bL)%64))&bM + (bO | bN)
	bc = am + 16
	bd = ba + -2
	if bd != 0 {
		am = bc
		ba = bd
		goto v
	}
	if al&1 == 0 {
		goto w
	}
	be = bc
u:
	bf = f + be
	bP = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = int64(uint64(bP^-1)>>7)&72340172838076673 + (bP | 9187201950435737471)
w:
	if uint32(p) < 8 {
		goto x
	}
	cA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f+p))) = cA
i:
	h = 0
y:
	ao = f + h
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if b7 != 128 {
		goto b
	}
	bg = 40
	d = f + (h^-1)*bg
z:
	b8 = m.G0
	c = b8 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn615(m, c+16, f+(0-h)*bg+-40)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(ap) <= uint32(w) {
		O = N
		goto c
	}
	if N == 0 {
		goto A
	}
	x = w
	aq = N
	bh = ap
	bi = N
B:
	if bi != 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(b9) <= uint32(x) {
		ay = x
		az = aq
		goto d
	}
	bj = x + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bj
	ca = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = bj
	at = aq
	au = bh
	bm = 0
	bn = ca + x<<2
D:
	Fn268(m, bn, c+12)
	a = m.M
	if uint32(as) < uint32(au) {
		x = as
		aq = at
		bh = au
		bi = bm
		goto B
	}
	O = at
c:
	if O == 0 {
		goto j
	}
	Fn243(m, c+16)
	a = m.M
j:
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	m.G0 = c + 80
	D = g & base.I32_wrap_i64(aD)
	cB = *(*int64)(unsafe.Add(a, uint32(f+D)))
	bQ = cB & -9187201950435737472
	if bQ != 0 {
		br = D
		bS = bQ
		goto E
	}
	bq = D
	aA = 8
F:
	aB = (bq + aA) & g
	cC = *(*int64)(unsafe.Add(a, uint32(f+aB)))
	bR = cC & -9187201950435737472
	if bR == 0 {
		bq = aB
		aA = aA + 8
		goto F
	}
	br = aB
	bS = bR
E:
	bs = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bS)))>>3) + br) & g
	ce = int32(*(*int8)(unsafe.Add(a, uint32(f+bs))))
	if ce < 0 {
		E = bs
		goto G
	}
	cD = *(*int64)(unsafe.Add(a, uint32(f)))
	E = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cD&-9187201950435737472))) >> 3)
G:
	if uint32((E-D^(h-D))&g) < 8 {
		goto k
	}
	bt = f + E
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = base.I32_wrap_i64(int64(uint64(aD) >> 25))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(f+(E+-8)&g+8))) = uint8(bu)
	e = f + (E^-1)*40
	if cf == 255 {
		goto H
	}
	cE = *(*int64)(unsafe.Add(a, uint32(d)))
	cF = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cF
	*(*int64)(unsafe.Add(a, uint32(e))) = cE
	cG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cG
	cI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ci
	ck = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ck
	cm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cm
	goto z
p:
	aF = F + 1
	if uint32(aF) < uint32(r) {
		goto I
	}
	k = aF
J:
	if uint32(k) < 15 {
		goto K
	}
	if 536870911 < uint32(k) {
		goto L
	}
	bV = base.I32_div_u_s(k<<3, int32(7))
	s = int32(1) << (uint(32-base.I32_clz(bV+-1)) % 32)
M:
	bC = base.I64_extend_i32_u(s) * 40
	if base.I32_wrap_i64(int64(uint64(bC)>>32)) != 0 {
		ak = k
		goto e
	}
	Q = base.I32_wrap_i64(bC)
	R = s + 8
	l = Q + R
	if uint32(l) < uint32(Q) {
		ak = l
		goto e
	}
	if 2147483640 < uint32(l) {
		ak = l
		goto e
	}
	aJ = Fn1865(m, l)
	a = m.M
	if aJ == 0 {
		goto N
	}
	i = aJ + Q
	if R == 0 {
		goto O
	}
	base.MemoryFill(m, i, int32(255), R)
O:
	G = -1
	t = s + G
	if uint32(s) < 9 {
		goto P
	}
	aK = int32(uint32(s)>>3) * 7
Q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		a8 = l
		goto R
	}
	cq = *(*int64)(unsafe.Add(a, uint32(A)))
	S = 0
	aL = q
	T = A
	aC = (cq ^ -1) & -9187201950435737472
S:
	if aC != 0 {
		H = S
		aQ = T
		P = aC
		goto T
	}
	aM = S
	aN = T
U:
	aO = 8
	aP = aM + aO
	U = aN + aO
	cr = *(*int64)(unsafe.Add(a, uint32(U)))
	bD = -9187201950435737472
	bE = cr & bD
	if bE == bD {
		aM = aP
		aN = U
		goto U
	}
	H = aP
	aQ = U
	P = bE ^ -9187201950435737472
T:
	aR = 0
	aS = int32(uint32(base.I32_wrap_i64(base.I64_ctz(P)))>>3) + H
	bW = m.G0
	b = bW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	Fn615(m, b+16, A+(aR-aS)*40+-40)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(V) <= uint32(u) {
		J = I
		goto f
	}
	if I == 0 {
		goto V
	}
	v = u
	W = I
	aT = V
	aU = I
W:
	if aU != 0 {
		goto X
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(bX) <= uint32(v) {
		ae = v
		af = W
		goto g
	}
	aV = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = aV
	Z = W
	aa = aT
	aY = 0
	aZ = bY + v<<2
Y:
	Fn268(m, aZ, b+12)
	a = m.M
	if uint32(Y) < uint32(aa) {
		v = Y
		W = Z
		aT = aa
		aU = aY
		goto W
	}
	J = Z
f:
	if J == 0 {
		goto l
	}
	Fn243(m, b+16)
	a = m.M
l:
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	m.G0 = b + 80
	ag = t & base.I32_wrap_i64(bF)
	cs = *(*int64)(unsafe.Add(a, uint32(i+ag)))
	bG = cs & -9187201950435737472
	if bG != 0 {
		a3 = ag
		bI = bG
		goto Z
	}
	a2 = ag
	ah = 8
aa:
	ai = (a2 + ah) & t
	ct = *(*int64)(unsafe.Add(a, uint32(i+ai)))
	bH = ct & -9187201950435737472
	if bH == 0 {
		a2 = ai
		ah = ah + 8
		goto aa
	}
	a3 = ai
	bI = bH
Z:
	a4 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bI)))>>3) + a3) & t
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(i+a4))))
	if b2 < 0 {
		K = a4
		goto ab
	}
	cu = *(*int64)(unsafe.Add(a, uint32(i)))
	K = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cu&-9187201950435737472))) >> 3)
ab:
	a5 = base.I32_wrap_i64(int64(uint64(bF) >> 25))
	*(*uint8)(unsafe.Add(a, uint32(i+K))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(i+(K+-8)&t+8))) = uint8(a5)
	aj = -1
	a6 = 40
	B = i + (K^aj)*a6
	C = A + (aS^aj)*a6
	cv = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(B))) = cz
	a7 = aL + aj
	if a7 != 0 {
		S = H
		aL = a7
		T = aQ
		aC = (P + -1) & P
		goto S
	}
	a8 = H
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK - q
	if g == 0 {
		y = a8
		z = G
		goto a
	}
	L = (g*40 + 47) & -8
	if g+L == -9 {
		y = L
		z = G
		goto a
	}
	Fn1868(m, A-L)
	a = m.M
	y = L
	z = G
	goto a
m:
	if l4 == 0 {
		bz = r
		goto h
	}
	bT = m.G0
	j = bT - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1076484
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = g
	goto o
L:
	if l4 == 0 {
		bz = k
		goto h
	}
	b5 = m.G0
	o = b5 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1076484
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aG = 4
	aH = 8
	if uint32(k) < uint32(aG) {
		goto ac
	}
	aI = k&aH + aH
ad:
	s = aI
	goto M
I:
	k = r
	goto J
ac:
	aI = aG
	goto ad
N:
	if l4 != 0 {
		goto t
	}
	bA = l
	bB = 8
	goto s
e:
	if l4 != 0 {
		goto ae
	}
	y = ak
	z = 0
	goto a
P:
	aK = t
	goto Q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae + 1
	J = af
	goto f
V:
	a0 = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ab) <= uint32(u) {
		ae = u
		af = a0
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = u
	ad = b1 + u<<2
af:
	Fn268(m, ad, b+12)
	a = m.M
	if V+-1 == ac {
		goto l
	}
	a1 = ac + 1
	if ab != a1 {
		ac = a1
		ad = ad + 4
		goto af
	}
	ae = ab
	af = a0
	goto g
X:
	aW = Fn411(m, b+16, v)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aW == 0 {
		J = X
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = aX
	Z = X
	aa = b0
	aY = X
	aZ = aW
	goto Y
ae:
	b3 = m.G0
	n = b3 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1076484
	b4 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if p == 0 {
		goto i
	}
	base.MemoryCopy(m, f+8, f, p)
	goto i
ag:
	bx = h
	by = F
	goto r
b:
	if h != g {
		h = h + 1
		goto y
	}
	goto ag
H:
	bw = 255
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(f+(h+-8)&g+8))) = uint8(bw)
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cN
	goto b
k:
	bv = base.I32_wrap_i64(int64(uint64(aD) >> 25))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(f+(h+-8)&g+8))) = uint8(bv)
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ay + 1
	O = az
	goto c
A:
	bo = 0
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(av) <= uint32(w) {
		ay = w
		az = bo
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = w
	ax = cd + w<<2
ah:
	Fn268(m, ax, c+12)
	a = m.M
	if ap+-1 == aw {
		goto j
	}
	bp = aw + 1
	if av != bp {
		aw = bp
		ax = ax + 4
		goto ah
	}
	ay = av
	az = bo
	goto d
C:
	bk = Fn411(m, c+16, x)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bl = cb + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bl
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bk == 0 {
		O = ar
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	as = bl
	at = ar
	au = cc
	bm = ar
	bn = bk
	goto D
	goto k
}
func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, p, c, n, Y, x, a4, h, a5, Z, i, a6, aa, ab, ac, q int32
	var D, E, j, ad, g, y, r, ae, u, F, G, af, ag, ah, ai, aj int32
	var H, z, ak, al, am, I, an, J, K, ao, ap, a7, A, aq, L, ar int32
	var N, O, a8, as, at, B, P, a9, k, ba, bb, l, bc, b, au, Q int32
	var R, av, S, aw, ax, ay, az, aA, f, T, bd, aB, d, U, v, aC int32
	var V, W, aD, aE, be, w, aF, bf, aG, e, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, aH, aI, bq, aJ, aK, aL, s, t, aM, aN int32
	var aO, br, bs, bt, X, bu, aP, aQ, C, bv, bw, aR, bx, aS, aT, by int64
	var bz, bA, aU, aV, aW, aX, aY, aZ, a0, bB, bC, bD, bE, bF, a1, bG int64
	var a2, a3, bH, bI, bJ int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = o + l2
	if uint32(p) < uint32(o) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = c + 1
	Y = int32(uint32(n) >> 3)
	if uint32(c) < 8 {
		goto h
	}
	x = Y * 7
i:
	if uint32(int32(uint32(x)>>1)) < uint32(p) {
		goto j
	}
	if n != 0 {
		goto k
	}
	aJ = p
	aK = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK - o
	s = aJ
	t = -1
a:
	aM = s
	aN = t
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	return
d:
	s = aL
	t = 0
	goto a
n:
	Fn1632(m, j, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = 0
	Q = Y + base.B2i32(n&7 != au)
	if Q == 1 {
		az = au
		goto o
	}
	R = 0
	av = Q & 1073741822
p:
	S = b + R
	aU = *(*int64)(unsafe.Add(a, uint32(S)))
	aV = -1
	aW = 7
	aX = 72340172838076673
	aY = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(S))) = int64(uint64(aU^aV)>>(uint(aW)%64))&aX + (aU | aY)
	aw = S + 8
	aZ = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = int64(uint64(aZ^aV)>>(uint(aW)%64))&aX + (aZ | aY)
	ax = R + 16
	ay = av + -2
	if ay != 0 {
		R = ax
		av = ay
		goto p
	}
	if Q&1 == 0 {
		goto q
	}
	az = ax
o:
	aA = b + az
	a0 = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = int64(uint64(a0^-1)>>7)&72340172838076673 + (a0 | 9187201950435737471)
q:
	if uint32(n) < 8 {
		goto r
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+n))) = bB
e:
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	f = 0
s:
	T = b + f
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bd != 128 {
		goto b
	}
	aB = 20
	d = b + (f^-1)*aB
t:
	bE = Fn299(m, bD, bC, b+(0-f)*aB+-20)
	a = m.M
	U = base.I32_wrap_i64(bE)
	v = c & U
	bF = *(*int64)(unsafe.Add(a, uint32(b+v)))
	a1 = bF & -9187201950435737472
	if a1 != 0 {
		aD = v
		a3 = a1
		goto u
	}
	aC = v
	V = 8
v:
	W = (aC + V) & c
	bG = *(*int64)(unsafe.Add(a, uint32(b+W)))
	a2 = bG & -9187201950435737472
	if a2 == 0 {
		aC = W
		V = V + 8
		goto v
	}
	aD = W
	a3 = a2
u:
	aE = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a3)))>>3) + aD) & c
	be = int32(*(*int8)(unsafe.Add(a, uint32(b+aE))))
	if be < 0 {
		w = aE
		goto w
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)))
	w = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bH&-9187201950435737472))) >> 3)
w:
	if uint32((w-v^(f-v))&c) < 8 {
		goto f
	}
	aF = b + w
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = int32(uint32(U) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(b+(w+-8)&c+8))) = uint8(aG)
	e = b + (w^-1)*20
	if bf == 255 {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bi
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bk
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bo
	goto t
j:
	Z = x + 1
	if uint32(Z) < uint32(p) {
		goto y
	}
	i = Z
z:
	if uint32(i) < 15 {
		goto A
	}
	if 536870911 < uint32(i) {
		goto B
	}
	a6 = base.I32_div_u_s(i<<3, int32(7))
	q = int32(1) << (uint(32-base.I32_clz(a6+-1)) % 32)
C:
	aO = base.I64_extend_i32_u(q) * 20
	if base.I32_wrap_i64(int64(uint64(aO)>>32)) != 0 {
		P = i
		goto c
	}
	D = (base.I32_wrap_i64(aO) + 4) & -8
	E = q + 8
	j = D + E
	if uint32(j) < uint32(D) {
		P = j
		goto c
	}
	if 2147483640 < uint32(j) {
		P = j
		goto c
	}
	ad = Fn1865(m, j)
	a = m.M
	if ad == 0 {
		goto D
	}
	g = ad + D
	if E == 0 {
		goto E
	}
	base.MemoryFill(m, g, int32(255), E)
E:
	y = -1
	r = q + y
	if uint32(q) < 9 {
		goto F
	}
	ae = int32(uint32(q)>>3) * 7
G:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		at = j
		goto H
	}
	br = *(*int64)(unsafe.Add(a, uint32(u)))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	F = 0
	G = u
	X = (br ^ -1) & -9187201950435737472
	af = o
I:
	if X != 0 {
		z = F
		ak = G
		C = X
		goto J
	}
	ag = F
	ah = G
K:
	ai = 8
	aj = ag + ai
	H = ah + ai
	bu = *(*int64)(unsafe.Add(a, uint32(H)))
	aP = -9187201950435737472
	aQ = bu & aP
	if aQ == aP {
		ag = aj
		ah = H
		goto K
	}
	z = aj
	ak = H
	C = aQ ^ -9187201950435737472
J:
	al = int32(uint32(base.I32_wrap_i64(base.I64_ctz(C)))>>3) + z
	bv = Fn299(m, bt, bs, u+(0-al)*20+-20)
	a = m.M
	am = base.I32_wrap_i64(bv)
	I = r & am
	bw = *(*int64)(unsafe.Add(a, uint32(g+I)))
	aR = bw & -9187201950435737472
	if aR != 0 {
		ao = I
		aT = aR
		goto L
	}
	an = I
	J = 8
M:
	K = (an + J) & r
	bx = *(*int64)(unsafe.Add(a, uint32(g+K)))
	aS = bx & -9187201950435737472
	if aS == 0 {
		an = K
		J = J + 8
		goto M
	}
	ao = K
	aT = aS
L:
	ap = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aT)))>>3) + ao) & r
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(g+ap))))
	if a7 < 0 {
		A = ap
		goto N
	}
	by = *(*int64)(unsafe.Add(a, uint32(g)))
	A = int32(uint32(base.I32_wrap_i64(base.I64_ctz(by&-9187201950435737472))) >> 3)
N:
	aq = int32(uint32(am) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+A))) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(g+(A+-8)&r+8))) = uint8(aq)
	L = -1
	ar = 20
	N = g + (A^L)*ar
	O = u + (al^L)*ar
	a8 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a8
	bz = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(N))) = bA
	as = af + L
	if as != 0 {
		F = z
		G = ak
		X = (C + -1) & C
		af = as
		goto I
	}
	at = z
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae - o
	if c == 0 {
		s = at
		t = y
		goto a
	}
	B = (c*20 + 27) & -8
	if c+B == -9 {
		s = B
		t = y
		goto a
	}
	Fn1868(m, u-B)
	a = m.M
	s = B
	t = y
	goto a
g:
	if l4 == 0 {
		aL = p
		goto d
	}
	a4 = m.G0
	h = a4 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1076484
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = c
	goto i
B:
	if l4 == 0 {
		aL = i
		goto d
	}
	bb = m.G0
	l = bb - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1076484
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aa = 4
	ab = 8
	if uint32(i) < uint32(aa) {
		goto O
	}
	ac = i&ab + ab
P:
	q = ac
	goto C
y:
	i = p
	goto z
O:
	ac = aa
	goto P
D:
	if l4 != 0 {
		goto n
	}
	aM = j
	aN = 8
	goto m
c:
	if l4 != 0 {
		goto Q
	}
	s = P
	t = 0
	goto a
F:
	ae = r
	goto G
Q:
	a9 = m.G0
	k = a9 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1076484
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if n == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, b, n)
	goto e
R:
	aJ = f
	aK = x
	goto l
b:
	if f != c {
		f = f + 1
		goto s
	}
	goto R
x:
	aI = 255
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(b+(f+-8)&c+8))) = uint8(aI)
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq
	bI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bJ
	goto b
f:
	aH = int32(uint32(U) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(b+(f+-8)&c+8))) = uint8(aH)
	goto b
	goto f
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, n, c, k, W, v, a1, g, a2, X, e, a3, a4, h, a5, b int32
	var Y, B, C, Z, D, aa, ab, ac, ad, ae, d, E, a6, af, F, a7 int32
	var G, s, ag, H, I, ah, ai, a8, t, aj, a9, ak, J, ba, bb, al int32
	var am, bc, an, ao, ap, aq, ar, o, K, L, i, as, f, w, p, at int32
	var u, N, au, O, av, aw, ax, ay, P, x, az, aA, bd, aB, Q, aC int32
	var R, S, aD, aE, be, y, aF, T, aG, bf, aH, aI, z, U, bg, j int32
	var bh, aJ, q, r, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, bi, bj, bk, bl, bm, aT, bn, aU, aV int64
	var bo, bp, bq, br, V, bs, aW, aX, A, bt, bu, aY, bv, aZ, a0, bw int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l + l2
	if uint32(n) < uint32(l) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = c + 1
	W = int32(uint32(k) >> 3)
	if uint32(c) < 8 {
		goto h
	}
	v = W * 7
i:
	if uint32(int32(uint32(v)>>1)) < uint32(n) {
		goto j
	}
	if k != 0 {
		goto k
	}
	an = n
	ao = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao - l
	q = an
	r = -1
a:
	aK = q
	aL = r
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	return
d:
	q = aJ
	r = 0
	goto a
n:
	if l4 != 0 {
		goto o
	}
	aK = i
	aL = 8
	goto m
b:
	if l4 != 0 {
		goto p
	}
	q = U
	r = 0
	goto a
e:
	K = (o<<2 + 4) & -8
	L = o + 8
	i = K + L
	if uint32(i) < uint32(K) {
		U = i
		goto b
	}
	if 2147483640 < uint32(i) {
		U = i
		goto b
	}
	as = Fn1865(m, i)
	a = m.M
	if as == 0 {
		goto n
	}
	f = as + K
	if L == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(255), L)
q:
	w = -1
	p = o + w
	if uint32(o) < 9 {
		goto r
	}
	at = int32(uint32(o)>>3) * 7
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		aI = i
		goto t
	}
	bp = *(*int64)(unsafe.Add(a, uint32(u)))
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	N = 0
	au = l
	O = u
	V = (bp ^ -1) & -9187201950435737472
u:
	if V != 0 {
		x = N
		az = O
		A = V
		goto v
	}
	av = N
	aw = O
w:
	ax = 8
	ay = av + ax
	P = aw + ax
	bs = *(*int64)(unsafe.Add(a, uint32(P)))
	aW = -9187201950435737472
	aX = bs & aW
	if aX == aW {
		av = ay
		aw = P
		goto w
	}
	x = ay
	az = P
	A = aX ^ -9187201950435737472
v:
	aA = int32(uint32(base.I32_wrap_i64(base.I64_ctz(A)))>>3) + x
	bd = *(*int32)(unsafe.Add(a, uint32(u-aA<<2+-4)))
	bt = Fn304(m, br, bq, bd)
	a = m.M
	aB = base.I32_wrap_i64(bt)
	Q = p & aB
	bu = *(*int64)(unsafe.Add(a, uint32(f+Q)))
	aY = bu & -9187201950435737472
	if aY != 0 {
		aD = Q
		a0 = aY
		goto x
	}
	aC = Q
	R = 8
y:
	S = (aC + R) & p
	bv = *(*int64)(unsafe.Add(a, uint32(f+S)))
	aZ = bv & -9187201950435737472
	if aZ == 0 {
		aC = S
		R = R + 8
		goto y
	}
	aD = S
	a0 = aZ
x:
	aE = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a0)))>>3) + aD) & p
	be = int32(*(*int8)(unsafe.Add(a, uint32(f+aE))))
	if be < 0 {
		y = aE
		goto z
	}
	bw = *(*int64)(unsafe.Add(a, uint32(f)))
	y = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw&-9187201950435737472))) >> 3)
z:
	aF = int32(uint32(aB) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(f+(y+-8)&p+8))) = uint8(aF)
	T = -1
	aG = 2
	bf = *(*int32)(unsafe.Add(a, uint32(u+(aA^T)<<(uint(aG)%32))))
	*(*int32)(unsafe.Add(a, uint32(f+(y^T)<<(uint(aG)%32)))) = bf
	aH = au + T
	if aH != 0 {
		N = x
		au = aH
		O = az
		V = (A + -1) & A
		goto u
	}
	aI = x
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at - l
	if c == 0 {
		q = aI
		r = w
		goto a
	}
	z = (c<<2 + 11) & -8
	if c+z == -9 {
		q = z
		r = w
		goto a
	}
	Fn1868(m, u-z)
	a = m.M
	q = z
	r = w
	goto a
A:
	ap = 4
	aq = 8
	if uint32(e) < uint32(ap) {
		goto B
	}
	ar = e&aq + aq
C:
	o = ar
	goto e
k:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = 0
	B = W + base.B2i32(k&7 != Y)
	if B == 1 {
		ad = Y
		goto D
	}
	C = 0
	Z = B & 1073741822
E:
	D = b + C
	aM = *(*int64)(unsafe.Add(a, uint32(D)))
	aN = -1
	aO = 7
	aP = 72340172838076673
	aQ = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(D))) = int64(uint64(aM^aN)>>(uint(aO)%64))&aP + (aM | aQ)
	aa = D + 8
	aR = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = int64(uint64(aR^aN)>>(uint(aO)%64))&aP + (aR | aQ)
	ab = C + 16
	ac = Z + -2
	if ac != 0 {
		C = ab
		Z = ac
		goto E
	}
	if B&1 == 0 {
		goto F
	}
	ad = ab
D:
	ae = b + ad
	aS = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = int64(uint64(aS^-1)>>7)&72340172838076673 + (aS | 9187201950435737471)
F:
	if uint32(k) < 8 {
		goto G
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+k))) = bi
f:
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	d = 0
H:
	E = b + d
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a6 != 128 {
		goto c
	}
	af = 2
	F = b + (d^-1)<<(uint(af)%32)
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(b-d<<(uint(af)%32)+-4)))
	bl = Fn304(m, bk, bj, a7)
	a = m.M
	G = base.I32_wrap_i64(bl)
	s = c & G
	bm = *(*int64)(unsafe.Add(a, uint32(b+s)))
	aT = bm & -9187201950435737472
	if aT != 0 {
		ah = s
		aV = aT
		goto J
	}
	ag = s
	H = 8
K:
	I = (ag + H) & c
	bn = *(*int64)(unsafe.Add(a, uint32(b+I)))
	aU = bn & -9187201950435737472
	if aU == 0 {
		ag = I
		H = H + 8
		goto K
	}
	ah = I
	aV = aU
J:
	ai = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aV)))>>3) + ah) & c
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(b+ai))))
	if a8 < 0 {
		t = ai
		goto L
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	t = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo&-9187201950435737472))) >> 3)
L:
	if uint32((t-s^(d-s))&c) < 8 {
		goto M
	}
	aj = b + t
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = int32(uint32(G) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(b+(t+-8)&c+8))) = uint8(ak)
	J = b + (t^-1)<<2
	if a9 == 255 {
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	goto I
j:
	X = v + 1
	if uint32(X) < uint32(n) {
		goto O
	}
	e = X
P:
	if uint32(e) < 15 {
		goto A
	}
	if 536870911 < uint32(e) {
		goto Q
	}
	a3 = base.I32_div_u_s(e<<3, int32(7))
	if 469762048 < uint32(e) {
		U = e
		goto b
	}
	o = int32(1) << (uint(32-base.I32_clz(a3+-1)) % 32)
	goto e
g:
	if l4 == 0 {
		aJ = n
		goto d
	}
	a1 = m.G0
	g = a1 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1076484
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = c
	goto i
O:
	e = n
	goto P
Q:
	if l4 == 0 {
		aJ = e
		goto d
	}
	a4 = m.G0
	h = a4 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1076484
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, b+8, b, k)
	goto f
R:
	an = d
	ao = v
	goto l
c:
	if d != c {
		d = d + 1
		goto H
	}
	goto R
N:
	am = 255
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(b+(d+-8)&c+8))) = uint8(am)
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	goto c
M:
	al = int32(uint32(G) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b+(d+-8)&c+8))) = uint8(al)
	goto c
B:
	ar = ap
	goto C
r:
	at = p
	goto s
p:
	bg = m.G0
	j = bg - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1076484
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1632(m, i, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn398(m *base.Module, l0 int32) {
	a := m.M
	var aF, cQ, aG, b, aH, cR, aI, aJ, cS, aK, aL, cT, aM, aN, cU, aO int32
	var aP, aQ, q, aR, aS, cV, aT, aU, cW, aV, aW, B, cX, l, aX, cY int32
	var cZ, c0, aY, aZ, c1, a0, a1, c, a2, a3, c2, a4, C, c3, n, a5 int32
	var c4, c5, a6, c6, D, a7, E, F, G, a8, a9, H, ba, bb, I, bc int32
	var bd, be, c7, bf, c8, r, f, c9, bg, J, da, bh, g, db, dc, dd int32
	var de, df, dg, dh, bi, bj, bk, di, K, bl, L, N, O, bm, bn, P int32
	var bo, bp, Q, bq, br, bs, dj, bt, dk, s, h, dl, bu, R, dm, bv int32
	var i, dn, do, dp, dq, dr, ds, dt, bw, bx, by, du, S, bz, T, U int32
	var V, bA, bB, W, bC, bD, X, bE, bF, bG, dv, bH, j, bI, dw, dx int32
	var bJ, bK, bL, dy, bM, dz, bN, d, Y, bO, Z, aa, bP, ab, bQ, ac int32
	var bR, bS, ad, bT, bU, bV, dA, bW, bX, bY, dB, dC, bZ, ae, b0, af int32
	var ag, ah, b1, b2, ai, b3, b4, aj, b5, b6, b7, dD, b8, e, ak, b9 int32
	var al, am, ca, an, cb, ao, cc, cd, ap, ce, cf, cg, dE, ch, ci, cj int32
	var dF, dG, ck, cl, cm, dH, cn, co, k, cp, dI, cq, dJ, o, cr, dK int32
	var dL, cs, dM, aq, ct, ar, as, at, cu, cv, au, cw, cx, av, cy, aw int32
	var t, dN, dO, p, cz, dP, dQ, cA, cB, dR int32
	var ax, dS, ay, dT, cC, cD, u, dU, az, dV, cE, cF, v, dW, aA, dX int64
	var cG, cH, w, dY, aB, dZ, cI, cJ, x, d0, aC, d1, cK, cL, y, d2 int64
	var aD, d3, cM, cN, z, d4, aE, d5, cO, cP, A int64
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cR = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto o
	}
	Fn345(m, b+60)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto p
	}
	Fn250(m, b+64)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cT = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto q
	}
	Fn345(m, b+72)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto r
	}
	Fn250(m, b+76)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aQ == 0 {
		goto s
	}
	q = aP
	aR = aQ
t:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	cV = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto u
	}
	Fn378(m, q)
	a = m.M
u:
	aU = aR + -1
	if aU != 0 {
		q = q + 4
		aR = aU
		goto t
	}
s:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW == 0 {
		goto v
	}
	Fn1867(m, aP)
	a = m.M
v:
	Fn361(m, b+16)
	a = m.M
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aV == 0 {
		goto c
	}
	aW = 3
	if aV&aW != aW {
		goto c
	}
	B = b + 48
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 16843009
	cX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B))) = 72340172838076673
	l = cX ^ 3
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aX + -1
	if aX != 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if cY == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Fn1867(m, cZ)
	a = m.M
w:
	Fn1867(m, l)
	a = m.M
c:
	if b == -1 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if aY != 0 {
		goto b
	}
	Fn1867(m, b)
	a = m.M
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ != 0 {
		c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Fn1868(m, c1+(aZ^-1)<<2&-8)
		a = m.M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a1 == 0 {
		goto x
	}
	c = a0
	a2 = a1
y:
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	if ax == -1 {
		goto z
	}
	if 1 < uint64(ax) {
		goto A
	}
	a3 = 0
B:
	switch a3 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	case 4:
		goto F
	}
a:
	a6 = a2 + -1
	if a6 != 0 {
		c = c + 136
		a2 = a6
		goto y
	}
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c6 != 0 {
		Fn1868(m, a0)
		a = m.M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D == 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a7 == 0 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dS = *(*int64)(unsafe.Add(a, uint32(E)))
	F = E
	G = E + 8
	a8 = a7
	ay = (dS ^ -1) & -9187201950435737472
I:
	if ay != 0 {
		I = F
		bc = G
		u = ay
		goto J
	}
	a9 = F
	H = G
K:
	ba = H + 8
	bb = a9 + -128
	dT = *(*int64)(unsafe.Add(a, uint32(H)))
	cC = -9187201950435737472
	cD = dT & cC
	if cD == cC {
		a9 = bb
		H = ba
		goto K
	}
	I = bb
	bc = ba
	u = cD ^ -9187201950435737472
J:
	bd = I - base.I32_wrap_i64(base.I64_ctz(u))<<1&240 + -8
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	c7 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		goto L
	}
	c8 = m.G0
	r = c8 - 16
	m.G0 = r
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c9 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bg&7 != 0 {
		goto d
	}
	J = bg + -8
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	bh = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	if bh != 0 {
		goto d
	}
	Fn244(m, r+12)
	a = m.M
d:
	if f == -1 {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bi
	if bi != 0 {
		goto i
	}
	Fn1867(m, f)
	a = m.M
i:
	m.G0 = r + 16
L:
	bj = a8 + -1
	if bj != 0 {
		F = I
		G = bc
		a8 = bj
		ay = (u + -1) & u
		goto I
	}
H:
	bk = D << 4
	if bk+D != -25 {
		di = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		Fn1868(m, di-bk+-16)
		a = m.M
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if K == 0 {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bl == 0 {
		goto O
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	dU = *(*int64)(unsafe.Add(a, uint32(L)))
	N = L
	O = L + 8
	bm = bl
	az = (dU ^ -1) & -9187201950435737472
P:
	if az != 0 {
		Q = N
		bq = O
		v = az
		goto Q
	}
	bn = N
	P = O
R:
	bo = P + 8
	bp = bn + -128
	dV = *(*int64)(unsafe.Add(a, uint32(P)))
	cE = -9187201950435737472
	cF = dV & cE
	if cF == cE {
		bn = bp
		P = bo
		goto R
	}
	Q = bp
	bq = bo
	v = cF ^ -9187201950435737472
Q:
	br = Q - base.I32_wrap_i64(base.I64_ctz(v))<<1&240 + -8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt != 0 {
		goto S
	}
	dk = m.G0
	s = dk - 16
	m.G0 = s
	h = *(*int32)(unsafe.Add(a, uint32(br)))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dl != 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bu&7 != 0 {
		goto e
	}
	R = bu + -8
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	bv = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	if bv != 0 {
		goto e
	}
	Fn244(m, s+12)
	a = m.M
e:
	if h == -1 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bw
	if bw != 0 {
		goto j
	}
	Fn1867(m, h)
	a = m.M
j:
	m.G0 = s + 16
S:
	bx = bm + -1
	if bx != 0 {
		N = Q
		O = bq
		bm = bx
		az = (v + -1) & v
		goto P
	}
O:
	by = K << 4
	if by+K != -25 {
		du = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		Fn1868(m, du-by+-16)
		a = m.M
	}
N:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if S == 0 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bz == 0 {
		goto V
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	dW = *(*int64)(unsafe.Add(a, uint32(T)))
	U = T
	V = T + 8
	bA = bz
	aA = (dW ^ -1) & -9187201950435737472
W:
	if aA != 0 {
		X = U
		bE = V
		w = aA
		goto X
	}
	bB = U
	W = V
Y:
	bC = W + 8
	bD = bB + -128
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	cG = -9187201950435737472
	cH = dX & cG
	if cH == cG {
		bB = bD
		W = bC
		goto Y
	}
	X = bD
	bE = bC
	w = cH ^ -9187201950435737472
X:
	bF = X - base.I32_wrap_i64(base.I64_ctz(w))<<1&240 + -8
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	dv = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	if bH != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	bI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bI == 2 {
		goto Z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Fn325(m, bI, dw)
	a = m.M
Z:
	if j == -1 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bJ
	if bJ != 0 {
		goto f
	}
	Fn1867(m, j)
	a = m.M
f:
	bK = bA + -1
	if bK != 0 {
		U = X
		V = bE
		bA = bK
		aA = (w + -1) & w
		goto W
	}
V:
	bL = S << 4
	if bL+S != -25 {
		dy = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		Fn1868(m, dy-bL+-16)
		a = m.M
	}
U:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dz = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Y == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bO == 0 {
		goto aa
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dY = *(*int64)(unsafe.Add(a, uint32(Z)))
	aa = Z
	bP = bO
	ab = Z + 8
	aB = (dY ^ -1) & -9187201950435737472
ab:
	if aB != 0 {
		ad = aa
		bT = ab
		x = aB
		goto ac
	}
	bQ = aa
	ac = ab
ad:
	bR = ac + 8
	bS = bQ + -128
	dZ = *(*int64)(unsafe.Add(a, uint32(ac)))
	cI = -9187201950435737472
	cJ = dZ & cI
	if cJ == cI {
		bQ = bS
		ac = bR
		goto ad
	}
	ad = bS
	bT = bR
	x = cJ ^ -9187201950435737472
ac:
	bU = ad - base.I32_wrap_i64(base.I64_ctz(x))<<1&240 + -8
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	dA = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	if bW != 0 {
		goto ae
	}
	Fn367(m, bU)
	a = m.M
ae:
	bX = bP + -1
	if bX != 0 {
		aa = ad
		bP = bX
		ab = bT
		aB = (x + -1) & x
		goto ab
	}
aa:
	bY = Y << 4
	if bY+Y == -25 {
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1867(m, dB-bY+-16)
	a = m.M
k:
	if d == -1 {
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = dC + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bZ
	if bZ != 0 {
		goto g
	}
	Fn1867(m, d)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ae == 0 {
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if b0 == 0 {
		goto ag
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	d0 = *(*int64)(unsafe.Add(a, uint32(af)))
	ag = af
	ah = af + 8
	b1 = b0
	aC = (d0 ^ -1) & -9187201950435737472
ah:
	if aC != 0 {
		aj = ag
		b5 = ah
		y = aC
		goto ai
	}
	b2 = ag
	ai = ah
aj:
	b3 = ai + 8
	b4 = b2 + -128
	d1 = *(*int64)(unsafe.Add(a, uint32(ai)))
	cK = -9187201950435737472
	cL = d1 & cK
	if cL == cK {
		b2 = b4
		ai = b3
		goto aj
	}
	aj = b4
	b5 = b3
	y = cL ^ -9187201950435737472
ai:
	b6 = aj - base.I32_wrap_i64(base.I64_ctz(y))<<1&240 + -8
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	dD = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = dD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b8 != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b6)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ak == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b9 == 0 {
		goto ak
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = *(*int64)(unsafe.Add(a, uint32(al)))
	am = al
	ca = b9
	an = al + 8
	aD = (d2 ^ -1) & -9187201950435737472
al:
	if aD != 0 {
		ap = am
		ce = an
		z = aD
		goto am
	}
	cb = am
	ao = an
an:
	cc = ao + 8
	cd = cb + -128
	d3 = *(*int64)(unsafe.Add(a, uint32(ao)))
	cM = -9187201950435737472
	cN = d3 & cM
	if cN == cM {
		cb = cd
		ao = cc
		goto an
	}
	ap = cd
	ce = cc
	z = cN ^ -9187201950435737472
am:
	cf = ap - base.I32_wrap_i64(base.I64_ctz(z))<<1&240 + -8
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	dE = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = dE + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto ao
	}
	Fn367(m, cf)
	a = m.M
ao:
	ci = ca + -1
	if ci != 0 {
		am = ap
		ca = ci
		an = ce
		aD = (z + -1) & z
		goto al
	}
ak:
	cj = ak << 4
	if cj+ak == -25 {
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1867(m, dF-cj+-16)
	a = m.M
l:
	if e == -1 {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = dG + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ck
	if ck != 0 {
		goto h
	}
	Fn1867(m, e)
	a = m.M
h:
	cl = b1 + -1
	if cl != 0 {
		ag = aj
		ah = b5
		b1 = cl
		aC = (y + -1) & y
		goto ah
	}
ag:
	cm = ae << 4
	if cm+ae != -25 {
		dH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		Fn1868(m, dH-cm+-16)
		a = m.M
	}
af:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if co == 0 {
		goto ap
	}
	k = cn
	cp = co
aq:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cq = 3
	if dI&cq != cq {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16843009
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = 72340172838076673
	o = dJ ^ 3
	cr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cr + -1
	if cr != 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if dK != 0 {
		dL = *(*int32)(unsafe.Add(a, uint32(o+4)))
		Fn1868(m, dL)
		a = m.M
	}
	Fn1868(m, o)
	a = m.M
m:
	cs = cp + -1
	if cs != 0 {
		k = k + 12
		cp = cs
		goto aq
	}
ap:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dM != 0 {
		Fn1868(m, cn)
		a = m.M
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aq == 0 {
		goto ar
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ct == 0 {
		goto as
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d4 = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = ar
	at = ar + 8
	cu = ct
	aE = (d4 ^ -1) & -9187201950435737472
at:
	if aE != 0 {
		av = as
		cy = at
		A = aE
		goto au
	}
	cv = as
	au = at
av:
	cw = au + 8
	cx = cv + -96
	d5 = *(*int64)(unsafe.Add(a, uint32(au)))
	cO = -9187201950435737472
	cP = d5 & cO
	if cP == cO {
		cv = cx
		au = cw
		goto av
	}
	av = cx
	cy = cw
	A = cP ^ -9187201950435737472
au:
	aw = 3
	t = av + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(A)))>>(uint(aw)%32)))*12 + -12
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dN&aw != aw {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16843009
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = 72340172838076673
	p = dO ^ 3
	cz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cz + -1
	if cz != 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if dP != 0 {
		dQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
		Fn1868(m, dQ)
		a = m.M
	}
	Fn1868(m, p)
	a = m.M
n:
	cA = cu + -1
	if cA != 0 {
		as = av
		at = cy
		cu = cA
		aE = (A + -1) & A
		goto at
	}
as:
	cB = aq * 12 & -8
	if cB+aq != -25 {
		dR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		Fn1868(m, dR-cB+-16)
		a = m.M
	}
ar:
	return
z:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a4 = 3
	if c2&a4 != a4 {
		goto a
	}
	C = c + 16
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 16843009
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C))) = 72340172838076673
	n = c3 ^ 3
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a5 + -1
	if a5 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c4 == 0 {
		goto aw
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn1867(m, c5)
	a = m.M
aw:
	Fn1867(m, n)
	a = m.M
	goto a
F:
	Fn392(m, c+8)
	a = m.M
	goto a
E:
	Fn394(m, c+8)
	a = m.M
	goto a
D:
	Fn392(m, c+8)
	a = m.M
	goto a
C:
	Fn337(m, c)
	a = m.M
	goto a
A:
	a3 = base.I32_wrap_i64(ax) + -1
	goto B
M:
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if db == 0 {
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1867(m, dc)
	a = m.M
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dd == 0 {
		goto ay
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn1867(m, de)
	a = m.M
ay:
	df = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if df == 0 {
		goto az
	}
	dg = *(*int32)(unsafe.Add(a, uint32(g)+28))
	Fn1867(m, dg)
	a = m.M
az:
	Fn1867(m, g)
	a = m.M
	goto d
T:
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if dn == 0 {
		goto aA
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1867(m, do)
	a = m.M
aA:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dp == 0 {
		goto aB
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn1867(m, dq)
	a = m.M
aB:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if dr == 0 {
		goto aC
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Fn1867(m, ds)
	a = m.M
aC:
	Fn1867(m, i)
	a = m.M
	goto e
}
func Fn613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cu, b, aY, g, o, S, cv, cw, aZ, cx, a0, y, a1, z, T, a2 int32
	var A, B, a3, cy, cz, U, V, C, a4, a5, D, cA, a6, W, a7, cB int32
	var k, X, a8, Y, a9, cC, ba, Z, aa, cD, cE, cF, cG, cH, cI, bb int32
	var ab, bc, bd, cJ, cK, be, cL, cM, bf, bg, cN, ac, cO, bh, bi, bj int32
	var ad, ae, cP, bk, E, F, bl, G, cQ, i, cR, cS, c, cT, p, cU int32
	var bm, cV, q, af, bn, bo, bp, ag, bq, cW, br, ah, bs, bt, ai, aj int32
	var cX, cY, bu, cZ, c0, bv, bw, bx, ak, by, bz, c1, H, al, bA, c2 int32
	var bB, c3, bC, I, bD, am, an, bE, J, K, c4, d, c5, r, c6, bF int32
	var c7, s, ao, bG, bH, bI, ap, bJ, c8, bK, aq, bL, bM, ar, as, c9 int32
	var da, bN, db, dc, bO, bP, bQ, at, bR, bS, dd, L, N, au, bT, bU int32
	var av, bV, de, bW, df, O, dg, bX, aw, bY, dh, l, ax, bZ, ay, b0 int32
	var di, b1, az, aA, dj, dk, dl, dm, dn, aB, b2, e, do, t, dp, b3 int32
	var dq, u, aC, b4, b5, b6, aD, b7, dr, b8, aE, b9, ca, aF, aG, ds int32
	var dt, cb, du, dv, cc, cd, ce, aH, cf, cg, dw, P, dx, dy, dz, ch int32
	var dA, dB, aI, aJ, ci, cj, aK, aL, dC, aM, ck, Q, cl, dD, n, aN int32
	var cm, aO, cn, dE, co, aP, aQ, dF, dG, dH, dI, dJ, dK, v, aR, aS int32
	var aT, cp, w, cq, cr, dL, j, dM, aU, x, cs, aV int32
	var dN, h, f, aW, dO, dP, dQ, dR, dS, dT, dU, aX, R, ct, dV int64
	cu = m.G0
	b = cu - 96
	m.G0 = b
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aY != 2 {
		goto z
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.T0[S].(func(*base.Module, int32, int32))(m, b+16, g)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cv != 1 {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.T0[aZ].(func(*base.Module, int32, int32))(m, b+64, g)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a0 = cx + 1
	if a0 != 0 {
		goto B
	}
	y = -1
C:
	a1 = 4
	if uint32(a1) < uint32(y) {
		goto D
	}
	z = a1
E:
	T = z << 2
	a2 = 0
	if 1073741823 < uint32(y) {
		B = a2
		goto d
	}
	if 2147483644 < uint32(T) {
		B = a2
		goto d
	}
	A = Fn1865(m, T)
	a = m.M
	if A != 0 {
		goto F
	}
	B = 4
d:
	if B == 0 {
		goto G
	}
	Fn34(m, B, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
z:
	if aY != 1 {
		goto I
	}
	ac = 0
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	bh = cO | base.B2i32(f < h)
	if bh&1 != 0 {
		E = ac
		goto J
	}
	bi = 0
	bj = b + 64
	aW = f - h
	if base.B2i32(f < h)^base.B2i32(aW < 0) != 0 {
		ad = bi
		ae = bj
		goto f
	}
	if 4294967295 < uint64(aW) {
		ad = bi
		ae = bj
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	ad = base.I32_wrap_i64(aW)
	ae = b + 24
f:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cP != 1 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bk == -1 {
		goto g
	}
	E = bk + 1
J:
	F = E << 2
	if 1073741823 < uint32(E) {
		G = ac
		goto b
	}
	if 2147483644 < uint32(F) {
		G = ac
		goto b
	}
	if F != 0 {
		goto K
	}
	aI = 0
	aJ = 4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	if bh&1 != 0 {
		aV = 0
		goto c
	}
	ci = 0
	cj = b + 24
	aX = f - h
	if base.B2i32(f < h)^base.B2i32(aX < 0) != 0 {
		aK = ci
		aL = cj
		goto h
	}
	if 4294967295 < uint64(aX) {
		aK = ci
		aL = cj
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aK = base.I32_wrap_i64(aX)
	aL = b + 52
h:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	dC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dC != 1 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM == -1 {
		goto i
	}
	ck = aM + 1
	if uint32(ck) <= uint32(aI) {
		v = 0
		aR = aJ
		goto j
	}
	Q = b + 64
	cl = 4
	dD = m.G0
	n = dD - 16
	m.G0 = n
	aN = aM + 1
	if uint32(ck) <= uint32(aN) {
		goto M
	}
	cm = 0
	Fn27(m, cm, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if bg == bf {
		goto N
	}
	m.T0[bg].(func(*base.Module, int32))(m, g)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cN == 0 {
		goto a
	}
	Fn1868(m, g)
	a = m.M
	goto a
B:
	y = a0
	goto C
D:
	z = y
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	m.T0[S].(func(*base.Module, int32, int32))(m, b+8, g)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cy != a3 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = 4
	V = 1
	C = z
	a4 = cz
	a5 = A
O:
	if V != C {
		bb = C
		ab = a5
		goto l
	}
	m.T0[aZ].(func(*base.Module, int32, int32))(m, b+64, g)
	a = m.M
	D = b + 24
	cA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = cA + 1
	if a6 != 0 {
		goto P
	}
	W = -1
Q:
	a7 = 4
	cB = m.G0
	k = cB - 16
	m.G0 = k
	X = W + C
	if uint32(W) <= uint32(X) {
		goto R
	}
	a8 = 0
	Fn27(m, a8, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if be == 0 {
		goto S
	}
	m.T0[be].(func(*base.Module, int32))(m, g)
	a = m.M
S:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cL != 0 {
		Fn1868(m, g)
		a = m.M
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dN
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(ab+U))) = a4
	bc = 1
	bd = V + bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd
	m.T0[S].(func(*base.Module, int32, int32))(m, b, g)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	if cK&bc != 0 {
		U = U + 4
		V = bd
		C = bb
		a4 = cJ
		a5 = ab
		goto O
	}
	goto k
P:
	W = a6
	goto Q
T:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = cI
	ab = cH
	goto l
R:
	Y = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ba = a9 << 1
	if uint32(X) < uint32(ba) {
		goto U
	}
	Z = X
V:
	if uint32(Z) < uint32(Y) {
		goto W
	}
	aa = Z
X:
	Fn433(m, k+Y, a9, cC, aa, a7, a7)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cD != 1 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, cE, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Z = ba
	goto V
W:
	aa = Y
	goto X
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cG
	m.G0 = k + 16
	goto T
I:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dQ
	c = b + 24
	cT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = cT
Z:
	if p == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p == cU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p + 4
	bz = p
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1 + -1
	H = bz
n:
	if H == 0 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if al&7 != 0 {
		goto ad
	}
	bA = al + -8
	c2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	if bB == 0 {
		goto e
	}
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bC = c3 + 1
	if bC != 0 {
		goto ae
	}
	I = -1
af:
	bD = 4
	if uint32(bD) < uint32(I) {
		goto ag
	}
	am = bD
ah:
	an = am << 2
	bE = 0
	if 1073741823 < uint32(I) {
		K = bE
		goto o
	}
	if 2147483644 < uint32(an) {
		K = bE
		goto o
	}
	J = Fn1865(m, an)
	a = m.M
	if J != 0 {
		goto ai
	}
	K = 4
o:
	if K == 0 {
		goto aj
	}
	Fn34(m, K, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cQ = m.G0
	i = cQ - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1082952
	cR = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1098996
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if G == 0 {
		goto ak
	}
	Fn34(m, G, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bl = Fn1865(m, F)
	a = m.M
	if bl != 0 {
		aI = E
		aJ = bl
		goto L
	}
	G = 4
	goto b
ak:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dA == ch {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1868(m, dB)
	a = m.M
	goto a
al:
	H = 0
	goto n
m:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bm != 0 {
		goto am
	}
	H = 0
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto m
am:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = bm
	af = cV
an:
	bn = q << 3
	bo = af + bn
	bp = bo + -4
	ag = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ag == 0 {
		goto ao
	}
	bq = base.I32_ctz(ag)
	*(*int32)(unsafe.Add(a, uint32(bp))) = ag & base.I32_rotl(int32(-2), bq)
	cW = *(*int32)(unsafe.Add(a, uint32(bo+-8)))
	br = cW + bq*12
	ah = br + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == 2 {
		goto ap
	}
	switch bs {
	default:
		bz = ah
		goto ab
	case 1:
		goto aq
	}
ar:
	goto al
p:
	if ak != 0 {
		q = ak
		af = by
		goto an
	}
	goto ar
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bu)+392))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != c0 {
		goto as
	}
	Fn404(m, c)
	a = m.M
as:
	bv = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = bw + bn
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bx))) = bu + 8
	ak = bv
	by = bw
	goto p
aq:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj + cY<<2
	p = aj
	goto Z
ao:
	bt = q + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	ak = bt
	by = af
	goto p
ae:
	I = bC
	goto af
ag:
	am = I
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	dR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	d = b + 64
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = c5
at:
	if r == 0 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r == c6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r + 4
	bS = r
av:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dd + -1
	L = bS
r:
	if L == 0 {
		goto s
	}
	N = 1
	au = 4
	bT = J
	bU = L
aw:
	av = *(*int32)(unsafe.Add(a, uint32(bU)))
	if av&7 != 0 {
		goto ax
	}
	bV = av + -8
	de = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = de + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	if bW == 0 {
		goto e
	}
ax:
	df = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N != df {
		aB = bT
		goto t
	}
	O = b + 52
	dg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bX = dg + 1
	if bX != 0 {
		goto ay
	}
	aw = -1
az:
	bY = 4
	dh = m.G0
	l = dh - 16
	m.G0 = l
	ax = aw + N
	if uint32(aw) <= uint32(ax) {
		goto aA
	}
	bZ = 0
	Fn27(m, bZ, bZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dx != 0 {
		dy = *(*int32)(unsafe.Add(a, uint32(b)+68))
		Fn1868(m, dy)
		a = m.M
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dz
	dU = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dU
	goto a
aB:
	L = 0
	goto r
q:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bF != 0 {
		goto aC
	}
	L = 0
	goto r
au:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto q
aC:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = bF
	ao = c7
aD:
	bG = s << 3
	bH = ao + bG
	bI = bH + -4
	ap = *(*int32)(unsafe.Add(a, uint32(bI)))
	if ap == 0 {
		goto aE
	}
	bJ = base.I32_ctz(ap)
	*(*int32)(unsafe.Add(a, uint32(bI))) = ap & base.I32_rotl(int32(-2), bJ)
	c8 = *(*int32)(unsafe.Add(a, uint32(bH+-8)))
	bK = c8 + bJ*12
	aq = bK + 4
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL == 2 {
		goto aF
	}
	switch bL {
	default:
		bS = aq
		goto av
	case 1:
		goto aG
	}
aH:
	goto aB
u:
	if at != 0 {
		s = at
		ao = bR
		goto aD
	}
	goto aH
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	db = *(*int32)(unsafe.Add(a, uint32(bN)+392))
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != dc {
		goto aI
	}
	Fn404(m, d)
	a = m.M
aI:
	bO = s + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = bP + bG
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bN + 8
	at = bO
	bR = bP
	goto u
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as + da<<2
	r = as
	goto at
aE:
	bM = s + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
	at = bM
	bR = ao
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(aB+au))) = av
	b2 = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	e = b + 64
	do = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = do
aJ:
	if t == 0 {
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if t == dp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t + 4
	cg = t
aL:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dw + -1
	P = cg
w:
	if P != 0 {
		N = b2
		au = au + 4
		bT = aB
		bU = P
		goto aw
	}
	goto s
ay:
	aw = bX
	goto az
aM:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aB = dn
	goto t
aA:
	ay = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	di = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b1 = b0 << 1
	if uint32(ax) < uint32(b1) {
		goto aN
	}
	az = ax
aO:
	if uint32(az) < uint32(ay) {
		goto aP
	}
	aA = az
aQ:
	Fn433(m, l+ay, b0, di, aA, bY, bY)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dj != 1 {
		goto aR
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, dk, dl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	az = b1
	goto aO
aP:
	aA = ay
	goto aQ
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = aA
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dm
	m.G0 = l + 16
	goto aM
aS:
	P = 0
	goto w
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b3 != 0 {
		goto aT
	}
	P = 0
	goto w
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto v
aT:
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = b3
	aC = dq
aU:
	b4 = u << 3
	b5 = aC + b4
	b6 = b5 + -4
	aD = *(*int32)(unsafe.Add(a, uint32(b6)))
	if aD == 0 {
		goto aV
	}
	b7 = base.I32_ctz(aD)
	*(*int32)(unsafe.Add(a, uint32(b6))) = aD & base.I32_rotl(int32(-2), b7)
	dr = *(*int32)(unsafe.Add(a, uint32(b5+-8)))
	b8 = dr + b7*12
	aE = b8 + 4
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 == 2 {
		goto aW
	}
	switch b9 {
	default:
		cg = aE
		goto aL
	case 1:
		goto aX
	}
aY:
	goto aS
x:
	if aH != 0 {
		u = aH
		aC = cf
		goto aU
	}
	goto aY
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(aE)))
	du = *(*int32)(unsafe.Add(a, uint32(cb)+392))
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != dv {
		goto aZ
	}
	Fn404(m, e)
	a = m.M
aZ:
	cc = u + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = cd + b4
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(ce))) = cb + 8
	aH = cc
	cf = cd
	goto x
aX:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aG
	ds = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aG + dt<<2
	t = aG
	goto aJ
aV:
	ca = u + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ca
	aH = ca
	cf = aC
	goto x
c:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dV
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	goto a
y:
	if uint64(f+268435456) < 536870912 {
		goto a0
	}
	x = Fn1865(m, 56)
	a = m.M
	if x == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 4294967297
	cs = x + 8
a1:
	*(*int32)(unsafe.Add(a, uint32(aR+aU<<2))) = cs
	aV = aU + 1
	goto c
a2:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if h == f {
		aU = v
		goto y
	}
	aV = v
	goto c
i:
	dL = m.G0
	j = dL - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1082952
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(dM)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1082972
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if f <= h {
		goto a3
	}
	aS = aR + v<<2
	aT = base.I32_wrap_i64(h)<<3 | 1
	cp = v
	R = h
a4:
	if uint64(R+268435456) < 536870912 {
		goto a5
	}
	w = Fn1865(m, 56)
	a = m.M
	if w == 0 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	cq = w + 8
a6:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cq
	cr = cp + 1
	ct = R + 1
	if f != ct {
		aS = aS + 4
		aT = aT + 8
		cp = cr
		R = ct
		goto a4
	}
	aU = cr
	goto y
a7:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = dK
	aR = dJ
	goto j
M:
	aO = 4
	cn = *(*int32)(unsafe.Add(a, uint32(Q)))
	dE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	co = cn << 1
	if uint32(aN) < uint32(co) {
		goto a8
	}
	aP = aN
a9:
	if uint32(aP) < uint32(aO) {
		goto ba
	}
	aQ = aP
bb:
	Fn433(m, n+aO, cn, dE, aQ, cl, cl)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dF != 1 {
		goto bc
	}
	dG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, dG, dH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aP = co
	goto a9
ba:
	aQ = aO
	goto bb
bc:
	dI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dI
	m.G0 = n + 16
	goto a7
a5:
	cq = aT
	goto a6
a0:
	cs = base.I32_wrap_i64(f)<<3 | 1
	goto a1
}
func Fn614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bk, b, X, Y, bl, Z, q, bm, bn, aa, bo, ab, bp, ac, i, bq int32
	var br, ad, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, ae, bL, af, j, bM, bN, ag, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, f int32
	var d, ah, b7, ai, b8, aj, b9, ca, cb, cc, ak, cd, ce, cf, cg, ch int32
	var ci, al, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var g, e, am, cx, an, cy, ao, cz, cA, cB, cC, ap, cD, cE, cF, cG int32
	var cH, cI, aq, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, ar, cY, cZ, c0, E, as, at, au, av, r, aw, c1, c2, c3 int32
	var c4, ax, ay, az, aA, F, aB, c5, n, c, c6, aC, k, G, aD, aE int32
	var aF, aG, s, aH, c7, c8, c9, da, aI, aJ, aK, aL, H, aM, db, o int32
	var dc, I, dd, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, de, J, aX int32
	var df, t, dg, dh, K, aY, di, u, dj, dk, L, aZ, dl, v, dm, dn int32
	var N, a0, do, w, dp, dq, O, a1, dr, x, ds, dt, P, a2, du, y int32
	var dv, dw, Q, a3, dx, z, dy, dz, R, a4, dA, A, dB, dC, S, a5 int32
	var dD, B, dE, dF, T, a6, dG, C, dH, h, l, U, a7, a8, a9, ba int32
	var D, bb, dI, dJ, dK, dL, bc, bd, be, bf, V, bg, dM, p, bh int32
	var dN, dO, dP, dQ, bi, W, dR, dS, bj, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4 int64
	bk = m.G0
	b = bk - 80
	m.G0 = b
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dO
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X < 0 {
		goto A
	}
	Y = 21
B:
	switch Y + -1 {
	case 0:
		goto C
	default:
	case 3:
		goto D
	case 11:
		goto E
	case 12:
		goto F
	case 13:
		goto G
	case 14:
		goto H
	}
	bl = m.G0
	Z = 16
	q = bl - Z
	m.G0 = q
	Fn628(m, q, l1)
	a = m.M
	bm = Fn1556(m, q, b+79, 1087368)
	a = m.M
	Fn324(m, l1)
	a = m.M
	m.G0 = q + Z
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if c6 != 1 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c == -1 {
		h = aC
		goto c
	}
	k = b + 40
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G < 0 {
		goto J
	}
	aD = 21
K:
	switch aD {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto L
	case 14:
		goto M
	case 17, 19:
		goto N
	case 20:
		goto O
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aF == 0 {
		goto P
	}
	aG = aF
	s = aE
Q:
	Fn324(m, s)
	a = m.M
	Fn324(m, s+16)
	a = m.M
	aH = aG + -1
	if aH != 0 {
		aG = aH
		s = s + 32
		goto Q
	}
P:
	if G == 0 {
		goto j
	}
	o = aE
m:
	Fn1867(m, o)
	a = m.M
j:
	h = aC
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	bh = 1
R:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bh)
	m.G0 = b + 80
	return
a:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E < 0 {
		goto S
	}
	as = 21
T:
	switch as {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto U
	case 14:
		goto V
	case 17, 19:
		goto W
	case 20:
		goto X
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au == 0 {
		goto Y
	}
	av = au
	r = at
Z:
	Fn324(m, r)
	a = m.M
	Fn324(m, r+16)
	a = m.M
	aw = av + -1
	if aw != 0 {
		av = aw
		r = r + 32
		goto Z
	}
Y:
	if E == 0 {
		goto k
	}
	n = at
n:
	Fn1867(m, n)
	a = m.M
k:
	goto i
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn609(m, b+32, cZ, c0)
	a = m.M
	goto a
G:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn609(m, b+32, ar, cY)
	a = m.M
	if cX == 0 {
		goto i
	}
	Fn1868(m, ar)
	a = m.M
	goto i
F:
	g = b + 32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch am + -3 {
	case 0:
		goto aa
	default:
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	case 8:
		goto af
	}
g:
	cT = Fn606(m, e, am, 1084768, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cT
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cU)
p:
	goto a
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = b + 32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch ah + -3 {
	case 0:
		goto ag
	default:
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	case 8:
		goto al
	}
h:
	ct = Fn606(m, d, ah, 1084768, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ct
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cu)
q:
	if b6 == 0 {
		goto i
	}
	Fn1868(m, d)
	a = m.M
	goto i
D:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 9 < uint64(W) {
		goto am
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	case 5:
		goto ar
	case 6:
		goto as
	case 7:
		goto at
	case 8:
		goto au
	case 9:
		goto av
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ag)
	goto a
C:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch aa {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto aD
	case 8:
		goto aE
	case 9:
		goto aF
	default:
	}
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(aa)
	ab = b + 56
	bp = m.G0
	ac = 48
	i = bp - ac
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1085360
	dP = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dQ
	bi = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(bi)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(bi)%64) | base.I64_extend_i32_u(i+16)
	bq = Fn1553(m, 1049406, i+32)
	a = m.M
	m.G0 = i + ac
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(br)
	goto a
A:
	Y = X ^ -2147483648
	goto B
aF:
	bI = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bI)
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bJ)
	goto a
aE:
	bG = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bG)
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bH)
	goto a
aD:
	bE = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bE)
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bF)
	goto a
aC:
	bC = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bC)
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bD)
	goto a
aB:
	bA = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bA)
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bB)
	goto a
aA:
	by = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(by)
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bz)
	goto a
az:
	bw = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bw)
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bx)
	goto a
ay:
	bu = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bu)
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bv)
	goto a
ax:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bs)
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bt)
	goto a
aw:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ad)
	goto a
av:
	b4 = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(b4)
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(b5)
	goto a
au:
	b2 = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(b2)
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(b3)
	goto a
at:
	b0 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(b0)
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(b1)
	goto a
as:
	bY = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bY)
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bZ)
	goto a
ar:
	bW = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bW)
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bX)
	goto a
aq:
	bU = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bU)
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bV)
	goto a
ap:
	bS = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bS)
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bT)
	goto a
ao:
	bQ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bQ)
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bR)
	goto a
an:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bO)
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bP)
	goto a
am:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	ae = b + 56
	bL = m.G0
	af = 48
	j = bL - af
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1085360
	dR = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dS
	bj = 32
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(bj)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(bj)%64) | base.I64_extend_i32_u(j+16)
	bM = Fn1553(m, 1049406, j+32)
	a = m.M
	m.G0 = j + af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bM
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bN)
	goto a
e:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cw)
	goto q
aG:
	cv = 9
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cv)
	goto e
al:
	dW = *(*int64)(unsafe.Add(a, uint32(d)))
	dX = *(*int64)(unsafe.Add(a, uint32(d+3)))
	if dW^8386114214840984175|(dX^7957695015159231077) == 0 {
		goto aG
	}
	goto h
ak:
	dU = *(*int64)(unsafe.Add(a, uint32(d)))
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if dU^7953754356895346281|(dV^116) != 0 {
		goto h
	}
	cs = 8
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cs)
	goto e
aj:
	dT = *(*int64)(unsafe.Add(a, uint32(d)))
	if dT != 7809649051790304628 {
		goto h
	}
	cr = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cr)
	goto e
aH:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if (co^30066|(cp^110))&65535 != 0 {
		goto h
	}
	cq = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cq)
	goto e
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	al = d + 4
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if ci^1684959086|(cj^29797) != 0 {
		goto aI
	}
	ck = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ck)
	goto e
ag:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ak = d + 2
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if (cc^25956|(cd^102))&65535 != 0 {
		goto aJ
	}
	ce = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ce)
	goto e
ai:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = d + 3
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b7^1701999984|(b8^1717920869) == 0 {
		aj = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aj)
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b9^1701999984|(ca^1818326629) != 0 {
		goto h
	}
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cb)
	goto e
aJ:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if (cf^24950|(cg^108))&65535 != 0 {
		goto aH
	}
	ch = 3
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ch)
	goto e
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if cl^1769235297|(cm^28271) != 0 {
		goto h
	}
	cn = 5
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cn)
	goto e
f:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cW)
	goto p
aK:
	cV = 9
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cV)
	goto f
af:
	d1 = *(*int64)(unsafe.Add(a, uint32(e)))
	d2 = *(*int64)(unsafe.Add(a, uint32(e+3)))
	if d1^8386114214840984175|(d2^7957695015159231077) == 0 {
		goto aK
	}
	goto g
ae:
	dZ = *(*int64)(unsafe.Add(a, uint32(e)))
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if dZ^7953754356895346281|(d0^116) != 0 {
		goto g
	}
	cS = 8
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cS)
	goto f
ad:
	dY = *(*int64)(unsafe.Add(a, uint32(e)))
	if dY != 7809649051790304628 {
		goto g
	}
	cR = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cR)
	goto f
aL:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if (cO^30066|(cP^110))&65535 != 0 {
		goto g
	}
	cQ = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cQ)
	goto f
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = e + 4
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cI^1684959086|(cJ^29797) != 0 {
		goto aM
	}
	cK = 4
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cK)
	goto f
aa:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	ap = e + 2
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if (cC^25956|(cD^102))&65535 != 0 {
		goto aN
	}
	cE = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cE)
	goto f
ac:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	an = e + 3
	cy = *(*int32)(unsafe.Add(a, uint32(an)))
	if cx^1701999984|(cy^1717920869) == 0 {
		ao = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ao)
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ao)
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if cz^1701999984|(cA^1818326629) != 0 {
		goto g
	}
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cB)
	goto f
aN:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if (cF^24950|(cG^108))&65535 != 0 {
		goto aL
	}
	cH = 3
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cH)
	goto f
aM:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cL^1769235297|(cM^28271) != 0 {
		goto g
	}
	cN = 5
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cN)
	goto f
X:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if az == 0 {
		goto aO
	}
	aA = az
	F = ay
aP:
	Fn324(m, F)
	a = m.M
	aB = aA + -1
	if aB != 0 {
		aA = aB
		F = F + 16
		goto aP
	}
aO:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c5 == 0 {
		goto k
	}
	n = ay
	goto n
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn324(m, ax)
	a = m.M
	n = ax
	goto n
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c3 == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = c4
	goto n
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c1 == 0 {
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = c2
	goto n
S:
	as = E ^ -2147483648
	goto T
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(I)
	bh = 0
	goto R
b:
	l = b + 16
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U < 0 {
		goto aQ
	}
	a7 = 21
aR:
	switch a7 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto aS
	case 14:
		goto aT
	case 17, 19:
		goto aU
	case 20:
		goto aV
	default:
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a9 == 0 {
		goto aW
	}
	ba = a9
	D = a8
aX:
	Fn324(m, D)
	a = m.M
	Fn324(m, D+16)
	a = m.M
	bb = ba + -1
	if bb != 0 {
		ba = bb
		D = D + 32
		goto aX
	}
aW:
	if U == 0 {
		goto l
	}
	p = a8
o:
	Fn1867(m, p)
	a = m.M
l:
	goto d
I:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	dc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if c == -2 {
		h = I
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dd
	d4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	switch I {
	default:
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	case 4:
		goto a1
	case 5:
		goto a2
	case 6:
		goto a3
	case 7:
		goto a4
	case 8:
		goto a5
	case 9:
		goto a6
	}
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto a7
	}
	aN = 21
a8:
	switch aN + -18 {
	case 0:
		goto b
	default:
	case 3:
		goto a9
	}
ba:
	J = 16
	aX = b + J
	df = m.G0
	t = df - J
	m.G0 = t
	Fn628(m, t, aX)
	a = m.M
	dg = Fn1556(m, t, b+79, 1087064)
	a = m.M
	Fn324(m, aX)
	a = m.M
	m.G0 = t + J
	h = dg
	goto c
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aK == 0 {
		goto bb
	}
	aL = aK
	H = aJ
bc:
	Fn324(m, H)
	a = m.M
	aM = aL + -1
	if aM != 0 {
		aL = aM
		H = H + 16
		goto bc
	}
bb:
	db = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if db == 0 {
		goto j
	}
	o = aJ
	goto m
N:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn324(m, aI)
	a = m.M
	o = aI
	goto m
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c9 == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = da
	goto m
L:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c7 == 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = c8
	goto m
J:
	aD = G ^ -2147483648
	goto K
r:
	T = 16
	a6 = b + T
	dG = m.G0
	C = dG - T
	m.G0 = C
	Fn628(m, C, a6)
	a = m.M
	dH = Fn1556(m, C, b+79, 1087064)
	a = m.M
	Fn324(m, a6)
	a = m.M
	m.G0 = C + T
	h = dH
	goto c
bd:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dF == 0 {
		goto b
	}
	goto r
s:
	S = 16
	a5 = b + S
	dD = m.G0
	B = dD - S
	m.G0 = B
	Fn628(m, B, a5)
	a = m.M
	dE = Fn1556(m, B, b+79, 1087064)
	a = m.M
	Fn324(m, a5)
	a = m.M
	m.G0 = B + S
	h = dE
	goto c
be:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dC == 0 {
		goto b
	}
	goto s
t:
	R = 16
	a4 = b + R
	dA = m.G0
	A = dA - R
	m.G0 = A
	Fn628(m, A, a4)
	a = m.M
	dB = Fn1556(m, A, b+79, 1087064)
	a = m.M
	Fn324(m, a4)
	a = m.M
	m.G0 = A + R
	h = dB
	goto c
bf:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dz == 0 {
		goto b
	}
	goto t
u:
	Q = 16
	a3 = b + Q
	dx = m.G0
	z = dx - Q
	m.G0 = z
	Fn628(m, z, a3)
	a = m.M
	dy = Fn1556(m, z, b+79, 1087064)
	a = m.M
	Fn324(m, a3)
	a = m.M
	m.G0 = z + Q
	h = dy
	goto c
bg:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dw == 0 {
		goto b
	}
	goto u
v:
	P = 16
	a2 = b + P
	du = m.G0
	y = du - P
	m.G0 = y
	Fn628(m, y, a2)
	a = m.M
	dv = Fn1556(m, y, b+79, 1087064)
	a = m.M
	Fn324(m, a2)
	a = m.M
	m.G0 = y + P
	h = dv
	goto c
bh:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dt == 0 {
		goto b
	}
	goto v
w:
	O = 16
	a1 = b + O
	dr = m.G0
	x = dr - O
	m.G0 = x
	Fn628(m, x, a1)
	a = m.M
	ds = Fn1556(m, x, b+79, 1087064)
	a = m.M
	Fn324(m, a1)
	a = m.M
	m.G0 = x + O
	h = ds
	goto c
bi:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dq == 0 {
		goto b
	}
	goto w
x:
	N = 16
	a0 = b + N
	do = m.G0
	w = do - N
	m.G0 = w
	Fn628(m, w, a0)
	a = m.M
	dp = Fn1556(m, w, b+79, 1087064)
	a = m.M
	Fn324(m, a0)
	a = m.M
	m.G0 = w + N
	h = dp
	goto c
bj:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dn == 0 {
		goto b
	}
	goto x
y:
	L = 16
	aZ = b + L
	dl = m.G0
	v = dl - L
	m.G0 = v
	Fn628(m, v, aZ)
	a = m.M
	dm = Fn1556(m, v, b+79, 1087064)
	a = m.M
	Fn324(m, aZ)
	a = m.M
	m.G0 = v + L
	h = dm
	goto c
bk:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dk == 0 {
		goto b
	}
	goto y
z:
	K = 16
	aY = b + K
	di = m.G0
	u = di - K
	m.G0 = u
	Fn628(m, u, aY)
	a = m.M
	dj = Fn1556(m, u, b+79, 1087064)
	a = m.M
	Fn324(m, aY)
	a = m.M
	m.G0 = u + K
	h = dj
	goto c
bl:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dh == 0 {
		goto b
	}
	goto z
a9:
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if de == 0 {
		goto b
	}
	goto ba
a6:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bm
	}
	aW = 21
bn:
	switch aW + -18 {
	case 0:
		goto b
	default:
		goto r
	case 3:
		goto bd
	}
a5:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bo
	}
	aV = 21
bp:
	switch aV + -18 {
	case 0:
		goto b
	default:
		goto s
	case 3:
		goto be
	}
a4:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bq
	}
	aU = 21
br:
	switch aU + -18 {
	case 0:
		goto b
	default:
		goto t
	case 3:
		goto bf
	}
a3:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bs
	}
	aT = 21
bt:
	switch aT + -18 {
	case 0:
		goto b
	default:
		goto u
	case 3:
		goto bg
	}
a2:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bu
	}
	aS = 21
bv:
	switch aS + -18 {
	case 0:
		goto b
	default:
		goto v
	case 3:
		goto bh
	}
a1:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bw
	}
	aR = 21
bx:
	switch aR + -18 {
	case 0:
		goto b
	default:
		goto w
	case 3:
		goto bi
	}
a0:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto by
	}
	aQ = 21
bz:
	switch aQ + -18 {
	case 0:
		goto b
	default:
		goto x
	case 3:
		goto bj
	}
aZ:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bA
	}
	aP = 21
bB:
	switch aP + -18 {
	case 0:
		goto b
	default:
		goto y
	case 3:
		goto bk
	}
aY:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bC
	}
	aO = 21
bD:
	switch aO + -18 {
	case 0:
		goto b
	default:
		goto z
	case 3:
		goto bl
	}
a7:
	aN = c ^ -2147483648
	goto a8
bC:
	aO = c ^ -2147483648
	goto bD
bA:
	aP = c ^ -2147483648
	goto bB
by:
	aQ = c ^ -2147483648
	goto bz
bw:
	aR = c ^ -2147483648
	goto bx
bu:
	aS = c ^ -2147483648
	goto bv
bs:
	aT = c ^ -2147483648
	goto bt
bq:
	aU = c ^ -2147483648
	goto br
bo:
	aV = c ^ -2147483648
	goto bp
bm:
	aW = c ^ -2147483648
	goto bn
aV:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if be == 0 {
		goto bE
	}
	bf = be
	V = bd
bF:
	Fn324(m, V)
	a = m.M
	bg = bf + -1
	if bg != 0 {
		bf = bg
		V = V + 16
		goto bF
	}
bE:
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dM == 0 {
		goto l
	}
	p = bd
	goto o
aU:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn324(m, bc)
	a = m.M
	p = bc
	goto o
aT:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dK == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	p = dL
	goto o
aS:
	dI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dI == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	p = dJ
	goto o
aQ:
	a7 = U ^ -2147483648
	goto aR
}
func Fn636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, cM, b, aW, cN, aX, Y, cO, Z, aY, aZ, s, P, am, cP, a0 int32
	var aa, cQ, cR, e, cS, an, a1, a2, a3, cT, ao, a4, cU, a5, cV, cW int32
	var cX, cY, cZ, ab, ac, a6, a7, c0, a8, c1, a9, p, c2, E, Q, ba int32
	var c3, n, bb, c4, f, c5, ap, bc, bd, be, c6, aq, bf, c7, bg, c8 int32
	var c9, da, db, dc, bh, bi, dd, bj, q, bk, ad, ae, o, bl, de, g int32
	var df, ar, bm, bn, bo, dg, as, bp, dh, bq, di, dj, dk, dl, dm, br int32
	var bs, bt, af, bu, at, bv, dn, F, bw, bx, G, H, I, au, t, ag int32
	var by, bz, bA, av, do, dp, h, dq, aw, bB, bC, bD, dr, ax, bE, ds int32
	var bF, dt, du, dv, dw, dx, ay, bG, bH, bI, w, dy, i, dz, az, bJ int32
	var bK, bL, dA, aA, bM, dB, bN, dC, dD, dE, dF, dG, aB, bO, dH, bP int32
	var ah, dI, x, dJ, j, dK, aC, bQ, bR, bS, dL, aD, bT, dM, bU, dN int32
	var dO, dP, dQ, dR, J, dS, K, aE, dT, bV, bW, dU, bX, A, bY, dV int32
	var aF, aG, aH, bZ, R, S, ai, dW, b0, B, dX, L, dY, N, aI, b1 int32
	var b2, y, z, b3, aJ, b4, b5, dZ, d0, d1, c, u, d2, aK, b6, b7 int32
	var b8, d3, aL, b9, ca, aM, cb, C, cc, d4, d5, d6, d7, d8, d9, ea int32
	var cd, eb, ec, ed, ee, ce, cf, ef, eg, cg, eh, ch, r, ci, aj, ak int32
	var cj, aN, ck, cl, ei, ej, ek, d, v, el, aO, cm, cn, co, em, aP int32
	var cp, cq, aQ, cr, D, cs, en, eo, ep, eq, er, es, et, ct, eu, ev int32
	var ew, ex, cu, ey, cv, cw, cx, ez, k, eA, aR, cy, cz, cA, eB, aS int32
	var cB, eC, cC, eD, eE, eF, eG, eH, T, U, V, eI, l, eJ, aT, cD int32
	var cE, cF, eK, aU, cG, eL, cH, eM, eN, eO, eP, eQ, W, X, al, aV int32
	var eR, eS, eT, cI, cJ, cK, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, cL int64
	O = 0
	cM = m.G0
	b = cM - 96
	m.G0 = b
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aW + -4 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	cN = m.G0
	aX = 16
	Y = cN - aX
	m.G0 = Y
	Fn1564(m, Y, l1)
	a = m.M
	cO = Fn1556(m, Y, b+95, 1086072)
	a = m.M
	m.G0 = Y + aX
	T = -1
	U = cO
	V = O
n:
	if aW&6 == 4 {
		W = T
		X = U
		al = V
		goto o
	}
	eI = m.G0
	l = eI - 48
	m.G0 = l
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch eJ {
	case 0, 1, 2:
		goto a
	case 3:
		goto z
	case 4:
		goto A
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aT != 0 {
		goto B
	}
	cD = 0
	aU = cD
	cG = cD
C:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cG
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	Fn359(m, l+36, l)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if eL == 0 {
		goto a
	}
D:
	cH = l + 36
	Fn387(m, cH)
	a = m.M
	Fn359(m, cH, l)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if eM != 0 {
		goto D
	}
a:
	m.G0 = l + 48
	W = T
	X = U
	al = V
o:
	if W != -1 {
		goto E
	}
	aV = X
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV
F:
	m.G0 = b + 96
	return
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	goto F
y:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af != 0 {
		goto G
	}
	bu = 0
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	bv = base.B2i32(af != at)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	dn = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dn)
	F = b + 24
	Fn359(m, b+64, F)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw != 0 {
		goto I
	}
	R = -1
	S = O
	ai = O
s:
	if R != -1 {
		goto J
	}
	dW = m.G0
	b0 = 16
	B = dW - b0
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(B))) = 1084426
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(B)
	dX = Fn629(m, 1060390, B+8)
	a = m.M
	m.G0 = B + b0
	y = dX
	z = S
b:
	Fn359(m, b+64, F)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b3 == 0 {
		goto K
	}
	aJ = b3
L:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ + b4*24
	b5 = aJ + b4*12
	dZ = *(*int32)(unsafe.Add(a, uint32(b5)+268))
	if dZ != 0 {
		d0 = *(*int32)(unsafe.Add(a, uint32(b5+268)+4))
		Fn1868(m, d0)
		a = m.M
	}
	d1 = m.G0
	c = d1 - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(b+88)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch d2 {
	case 0, 1, 2:
		goto c
	case 3:
		goto M
	case 4:
		goto N
	default:
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aK != 0 {
		goto O
	}
	b6 = 0
	aL = b6
	b9 = b6
P:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	Fn359(m, c+36, c)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ca == 0 {
		goto c
	}
	aM = ca
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = aM + cb*24
	cc = aM + cb*12
	d4 = *(*int32)(unsafe.Add(a, uint32(cc)+268))
	if d4 == 0 {
		goto R
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(cc+268)+4))
	Fn1867(m, d5)
	a = m.M
R:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch d6 {
	case 0, 1, 2:
		goto l
	case 3:
		goto S
	case 4:
		goto T
	default:
	}
	Fn358(m, C+4)
	a = m.M
l:
	Fn359(m, c+36, c)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cd != 0 {
		aM = cd
		goto Q
	}
c:
	m.G0 = c + 48
	Fn359(m, b+64, F)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ce != 0 {
		aJ = ce
		goto L
	}
K:
	cf = -1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ef != 255 {
		cv = cf
		cw = y
		cx = z
		goto t
	}
	T = cf
	U = y
	V = z
	goto n
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = Z * 24
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		a8 = s
		goto u
	}
	P = s + 24
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if am == 255 {
		a8 = P
		goto u
	}
	eR = *(*int64)(unsafe.Add(a, uint32(s)+1))
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(s)+9))
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eT
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
	if am == 3 {
		goto U
	}
	cP = m.G0
	a0 = 16
	aa = cP - a0
	m.G0 = aa
	Fn1564(m, aa, b)
	a = m.M
	cQ = Fn1556(m, aa, b+95, 1086056)
	a = m.M
	m.G0 = aa + a0
	cR = m.G0
	e = cR - 48
	m.G0 = e
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch cS {
	case 0, 1, 2:
		goto d
	case 3:
		goto V
	case 4:
		goto W
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an != 0 {
		goto X
	}
	a1 = 0
	ao = a1
	a4 = a1
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	Fn359(m, e+36, e)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cU == 0 {
		goto d
	}
Z:
	a5 = e + 36
	Fn387(m, a5)
	a = m.M
	Fn359(m, a5, e)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cV != 0 {
		goto Z
	}
d:
	m.G0 = e + 48
	E = P
	Q = cQ
p:
	ba = s + aY
	c3 = base.I32_div_u_s(ba-E, int32(24))
	if ba == E {
		goto aa
	}
	n = E
	bb = c3
ab:
	c4 = m.G0
	f = c4 - 48
	m.G0 = f
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch c5 {
	case 0, 1, 2:
		goto e
	case 3:
		goto ac
	case 4:
		goto ad
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ap != 0 {
		goto ae
	}
	bc = 0
	aq = bc
	bf = bc
af:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	Fn359(m, f+36, f)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c7 == 0 {
		goto e
	}
ag:
	bg = f + 36
	Fn387(m, bg)
	a = m.M
	Fn359(m, bg, f)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c8 != 0 {
		goto ag
	}
e:
	m.G0 = f + 48
	bh = bb + -1
	if bh != 0 {
		n = n + 24
		bb = bh
		goto ab
	}
aa:
	if aZ == 0 {
		aV = Q
		goto r
	}
	Fn1868(m, s)
	a = m.M
	aV = Q
	goto r
q:
	if Z == 1 {
		goto ah
	}
	o = P
	bl = c0
ai:
	de = m.G0
	g = de - 48
	m.G0 = g
	df = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch df {
	case 0, 1, 2:
		goto f
	case 3:
		goto aj
	case 4:
		goto ak
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ar != 0 {
		goto al
	}
	bm = 0
	as = bm
	bp = bm
am:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bp
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	Fn359(m, g+36, g)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if dh == 0 {
		goto f
	}
an:
	bq = g + 36
	Fn387(m, bq)
	a = m.M
	Fn359(m, bq, g)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if di != 0 {
		goto an
	}
f:
	m.G0 = g + 48
	br = bl + -1
	if br != 0 {
		o = o + 24
		bl = br
		goto ai
	}
ah:
	if aZ == 0 {
		W = ad
		X = ae
		al = a6
		goto o
	}
	Fn1868(m, s)
	a = m.M
	W = ad
	X = ae
	al = a6
	goto o
ao:
	bi = -1
	dd = m.G0
	bj = 32
	q = dd - bj
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1084144
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Z
	cJ = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(cJ)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(cJ)%64) | base.I64_extend_i32_u(q+4)
	bk = Fn629(m, 1049375, q+16)
	a = m.M
	m.G0 = q + bj
	if ac == 0 {
		ad = bi
		ae = bk
		goto q
	}
	Fn1868(m, ab)
	a = m.M
	ad = bi
	ae = bk
	goto q
u:
	c1 = m.G0
	a9 = 32
	p = c1 - a9
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1085988
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	cI = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(cI)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(cI)%64) | base.I64_extend_i32_u(p+4)
	c2 = Fn629(m, 1049375, p+16)
	a = m.M
	m.G0 = p + a9
	E = a8
	Q = c2
	goto p
U:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == -1 {
		E = P
		Q = ab
		goto p
	}
	if ac == -2 {
		E = P
		Q = ab
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = aY + -24
	c0 = base.I32_div_u_s(a7, int32(24))
	if a7 != 0 {
		goto ao
	}
	ad = ac
	ae = ab
	goto q
W:
	Fn360(m, b+4)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cY == 0 {
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1867(m, cZ)
	a = m.M
	goto d
V:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cW == 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1867(m, cX)
	a = m.M
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = an
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a3
	cT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = 1
	a4 = cT
	goto Y
ad:
	Fn360(m, n+4)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if db == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn1867(m, dc)
	a = m.M
	goto e
ac:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c9 == 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn1867(m, da)
	a = m.M
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ap
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = 1
	bf = c6
	goto af
ak:
	Fn360(m, o+4)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dl == 0 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn1867(m, dm)
	a = m.M
	goto f
aj:
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dj == 0 {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn1867(m, dk)
	a = m.M
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ar
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bo
	dg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	as = 1
	bp = dg
	goto am
G:
	bu = bt
	goto H
t:
	ez = m.G0
	k = ez - 48
	m.G0 = k
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch eA {
	case 0, 1, 2:
		goto g
	case 3:
		goto ap
	case 4:
		goto aq
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aR != 0 {
		goto ar
	}
	cy = 0
	aS = cy
	cB = cy
as:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	Fn359(m, k+36, k)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if eC == 0 {
		goto g
	}
at:
	cC = k + 36
	Fn387(m, cC)
	a = m.M
	Fn359(m, cC, k)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if eD != 0 {
		goto at
	}
g:
	m.G0 = k + 48
	T = cv
	U = cw
	V = cx
	goto n
J:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eg != 0 {
		goto au
	}
	aj = R
	ak = ai
v:
	Fn359(m, b+64, F)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cj == 0 {
		goto av
	}
	aN = cj
aw:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN + ck*24
	cl = aN + ck*12
	ei = *(*int32)(unsafe.Add(a, uint32(cl)+268))
	if ei != 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(cl+268)+4))
		Fn1868(m, ej)
		a = m.M
	}
	ek = m.G0
	d = ek - 48
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(b+88)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch el {
	case 0, 1, 2:
		goto h
	case 3:
		goto ax
	case 4:
		goto ay
	default:
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aO != 0 {
		goto az
	}
	cm = 0
	aP = cm
	cp = cm
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	Fn359(m, d+36, d)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cq == 0 {
		goto h
	}
	aQ = cq
aB:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+44))
	D = aQ + cr*24
	cs = aQ + cr*12
	en = *(*int32)(unsafe.Add(a, uint32(cs)+268))
	if en == 0 {
		goto aC
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cs+268)+4))
	Fn1867(m, eo)
	a = m.M
aC:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch ep {
	case 0, 1, 2:
		goto m
	case 3:
		goto aD
	case 4:
		goto aE
	default:
	}
	Fn358(m, D+4)
	a = m.M
m:
	Fn359(m, d+36, d)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ct != 0 {
		aQ = ct
		goto aB
	}
h:
	m.G0 = d + 48
	Fn359(m, b+64, F)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cu != 0 {
		aN = cu
		goto aw
	}
av:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ey == 255 {
		T = aj
		U = ak
		V = S
		goto n
	}
	cv = aj
	cw = ak
	cx = S
	goto t
w:
	Fn1868(m, ag)
	a = m.M
	y = b2
	z = t
	goto b
aF:
	L = 16
	dY = m.G0
	N = dY - L
	m.G0 = N
	aI = Fn1864(m, L)
	a = m.M
	if aI == 0 {
		goto aG
	}
	base.MemoryCopy(m, aI, int32(1086812), L)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L
	b1 = Fn1554(m, N+4)
	a = m.M
	m.G0 = N + 16
	if 4294967293 < uint32(I+-1) {
		y = b1
		z = t
		goto b
	}
	b2 = b1
	goto w
I:
	bx = 1
	G = b + 64 | bx
	H = b | bx
	I = -1
	au = bw
	t = O
	ag = O
aH:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = au + by*12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+268))
	if bA == -1 {
		R = I
		S = t
		ai = ag
		goto s
	}
	cK = *(*int64)(unsafe.Add(a, uint32(bz)+272))
	av = au + by*24
	eU = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eW
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if do == 255 {
		goto aI
	}
	dp = m.G0
	h = dp - 48
	m.G0 = h
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch dq {
	case 0, 1, 2:
		goto i
	case 3:
		goto aJ
	case 4:
		goto aK
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aw != 0 {
		goto aL
	}
	bB = 0
	ax = bB
	bE = bB
aM:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	Fn359(m, h+36, h)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if ds == 0 {
		goto i
	}
aN:
	bF = h + 36
	Fn387(m, bF)
	a = m.M
	Fn359(m, bF, h)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if dt != 0 {
		goto aN
	}
i:
	m.G0 = h + 48
aI:
	ay = base.I32_wrap_i64(cK)
	eX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eZ
	if cK&-4294967296 != 64424509440 {
		bG = 0
		goto aO
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(ay)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ay+7)))
	bG = base.B2i32(e0^7019267274287510819|(e1^7308324466120551521) == 0)
aO:
	if bA != 0 {
		Fn1868(m, ay)
		a = m.M
	}
	if bG != 0 {
		goto aP
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bI = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bI)
	if bH == bI {
		goto aF
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(H)+15))
	*(*int64)(unsafe.Add(a, uint32(G)+15)) = e4
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(bH)
	w = b + 64
	dy = m.G0
	i = dy - 48
	m.G0 = i
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch dz {
	case 0, 1, 2:
		goto j
	case 3:
		goto aQ
	case 4:
		goto aR
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if az != 0 {
		goto aS
	}
	bJ = 0
	aA = bJ
	bM = bJ
aT:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bM
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	Fn359(m, i+36, i)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if dB == 0 {
		goto j
	}
aU:
	bN = i + 36
	Fn387(m, bN)
	a = m.M
	Fn359(m, bN, i)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if dC != 0 {
		goto aU
	}
j:
	m.G0 = i + 48
	aF = I
	aG = t
	aH = ag
aV:
	Fn359(m, b+64, F)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bZ != 0 {
		I = aF
		au = bZ
		t = aG
		ag = aH
		goto aH
	}
	R = aF
	S = aG
	ai = aH
	goto s
aK:
	Fn360(m, b+4)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dw == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1867(m, dx)
	a = m.M
	goto i
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if du == 0 {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1867(m, dv)
	a = m.M
	goto i
aL:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aw
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bD
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bD
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = 1
	bE = dr
	goto aM
aP:
	if I != -1 {
		goto aW
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bO = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bO)
	if aB == bO {
		goto aX
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(H)+15))
	*(*int64)(unsafe.Add(a, uint32(G)+15)) = e7
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aB)
	if aB == 3 {
		goto aY
	}
	dH = m.G0
	bP = 16
	ah = dH - bP
	m.G0 = ah
	Fn1564(m, ah, b+64)
	a = m.M
	dI = Fn1556(m, ah, b+95, 1086056)
	a = m.M
	m.G0 = ah + bP
	x = b + 64
	dJ = m.G0
	j = dJ - 48
	m.G0 = j
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch dK {
	case 0, 1, 2:
		goto k
	case 3:
		goto aZ
	case 4:
		goto a0
	default:
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aC != 0 {
		goto a1
	}
	bQ = 0
	aD = bQ
	bT = bQ
a2:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = bT
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	Fn359(m, j+36, j)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if dM == 0 {
		goto k
	}
a3:
	bU = j + 36
	Fn387(m, bU)
	a = m.M
	Fn359(m, bU, j)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if dN != 0 {
		goto a3
	}
k:
	m.G0 = j + 48
	y = dI
	z = t
	goto b
aR:
	Fn360(m, b+68)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dF == 0 {
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Fn1867(m, dG)
	a = m.M
	goto j
aQ:
	dD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dD == 0 {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Fn1867(m, dE)
	a = m.M
	goto j
aS:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = az
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bK
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bL
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bL
	dA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aA = 1
	bM = dA
	goto aT
a4:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = bW
	aG = dV
	aH = bV
	goto aV
aW:
	dU = m.G0
	bX = 16
	A = dU - bX
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(A))) = 1084426
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(A)
	bY = Fn629(m, 1060410, A+8)
	a = m.M
	m.G0 = A + bX
	if I != 0 {
		b2 = bY
		goto w
	}
	y = bY
	z = t
	goto b
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bW != -1 {
		goto a4
	}
	y = bV
	z = t
	goto b
aX:
	J = 16
	dS = m.G0
	K = dS - J
	m.G0 = K
	aE = Fn1864(m, J)
	a = m.M
	if aE == 0 {
		goto a5
	}
	base.MemoryCopy(m, aE, int32(1086812), J)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	dT = Fn1554(m, K+4)
	a = m.M
	m.G0 = K + 16
	y = dT
	z = t
	goto b
a0:
	Fn360(m, b+68)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if dQ == 0 {
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn1867(m, dR)
	a = m.M
	goto k
aZ:
	dO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if dO == 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn1867(m, dP)
	a = m.M
	goto k
a1:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aC
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bS
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bS
	dL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aD = 1
	bT = dL
	goto a2
a5:
	Fn27(m, 1, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn27(m, 1, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn360(m, u+4)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ed == 0 {
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(u+8)))
	Fn1867(m, ee)
	a = m.M
	goto c
M:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eb == 0 {
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Fn1867(m, ec)
	a = m.M
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aL = 1
	b9 = d3
	goto P
T:
	Fn360(m, C+4)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if d9 == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(C+8)))
	Fn1867(m, ea)
	a = m.M
	goto l
S:
	d7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if d7 == 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	Fn1867(m, d8)
	a = m.M
	goto l
au:
	cg = -1
	eh = m.G0
	ch = 32
	r = eh - ch
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1085676
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bt
	cL = 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(cL)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(cL)%64) | base.I64_extend_i32_u(r+4)
	ci = Fn629(m, 1049375, r+16)
	a = m.M
	m.G0 = r + ch
	if R == 0 {
		aj = cg
		ak = ci
		goto v
	}
	Fn1868(m, ai)
	a = m.M
	aj = cg
	ak = ci
	goto v
ay:
	Fn360(m, v+4)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ew == 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v+8)))
	Fn1867(m, ex)
	a = m.M
	goto h
ax:
	eu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eu == 0 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Fn1867(m, ev)
	a = m.M
	goto h
az:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aO
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	em = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aP = 1
	cp = em
	goto aA
aE:
	Fn360(m, D+4)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if es == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(D+8)))
	Fn1867(m, et)
	a = m.M
	goto m
aD:
	eq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eq == 0 {
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Fn1867(m, er)
	a = m.M
	goto m
aq:
	Fn360(m, b+4)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eG == 0 {
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1867(m, eH)
	a = m.M
	goto g
ap:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eE == 0 {
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1867(m, eF)
	a = m.M
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aR
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cz
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = cA
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cA
	eB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = 1
	cB = eB
	goto as
A:
	Fn360(m, l1+4)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eP == 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1867(m, eQ)
	a = m.M
	goto a
z:
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eN == 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1867(m, eO)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aT
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cE
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cF
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = 1
	cG = eK
	goto C
}
func Fn690(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var bt, b, H, I, c, af, bu, bv, J, ag, aB, aC, aD, s, aE, aF int32
	var aG, bw, aH, aI, bx, aJ, ah, aK, ai, aL, aM, by, aN, aO, bz, aP int32
	var aj, bA, aQ, d, aR, K, ak, h, aS, al, aT, aU, L, aV, am, bB int32
	var an, v, N, ao, O, bC, bD, A, aW, P, ap, g, aq, ar, bE, aX int32
	var bF, bG, bH, bI, B, as, at, Q, au, bJ, aY, bK, bL, R, aZ, bM int32
	var bN, i, bO, bP, j, bQ, bR, bS, bT, a0, bU, bV, a1, a2, bW, t int32
	var e, bX, bY, a3, av, bZ, C, S, a4, b0, b1, k, b2, T, b3, U int32
	var w, a5, a6, a7, x, b4, y, b5, a8, u, f, b6, b7, a9, aw, b8 int32
	var D, V, ba, b9, ca, l, cb, W, cc, X, z, bb, bc, bd, Y, cd int32
	var be, ce, Z, n, cf, bf, ax, cg, E, bg, ch, ci, cj, bh, ay, ck int32
	var bi, cl, bj, cm, bk, cn, aa, co, bl, cp, ab, o, cq, bm, az, cr int32
	var F, bn, cs, ct, cu, bo, aA, cv, bp, cw, bq, cx, cy, br, cz, G int32
	var bs, cA, cB, cC, ac, cD, ad, cE, ae, cF, p, cG, cH, q, cI, cJ int32
	var r, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	bt = m.G0
	b = bt - 64
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn691(m, b+12, l1, H, I)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2147483647 <= uint32(af) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af + 1
	bu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bv = Fn265(m, bu, b+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	if bv != 0 {
		goto v
	}
	J = I * 12
	ag = H + J
	if I != 0 {
		goto w
	}
	aP = 0
x:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj&3 == 1 {
		goto y
	}
	aQ = bA
z:
	d = aQ + aP
	if uint32(d) < 12 {
		goto A
	}
	aR = 0
	if d < aR {
		ak = aR
		goto B
	}
	K = Fn1865(m, d)
	a = m.M
	if K != 0 {
		goto C
	}
	ak = 1
B:
	if ak == 0 {
		goto D
	}
	Fn34(m, ak, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn1632(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1632(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cJ = m.G0
	r = cJ - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1081952
	cK = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1088484
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn1631(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cH = m.G0
	q = cH - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1081952
	cI = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1088468
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn1631(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cF = m.G0
	p = cF - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1081952
	cG = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1081980
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn1631(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cE = m.G0
	ae = cE - 16
	m.G0 = ae
	*(*int64)(unsafe.Add(a, uint32(ae))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(ae+15)
	Fn92(m, 1050220, ae, 1094388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cD = m.G0
	ad = cD - 16
	m.G0 = ad
	*(*int64)(unsafe.Add(a, uint32(ad))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(ad+15)
	Fn92(m, 1050220, ad, 1094404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cC = m.G0
	ac = cC - 16
	m.G0 = ac
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(ac+15)
	Fn92(m, 1050220, ac, 1094420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
v:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	br = 3
	if cy&br != br {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = cz ^ 3
	bs = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bs + -1
	if bs != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if cA != 0 {
		cB = *(*int32)(unsafe.Add(a, uint32(G+4)))
		Fn1868(m, cB)
		a = m.M
	}
	Fn1868(m, G)
	a = m.M
	goto a
w:
	aB = J + -12
	aC = 12
	aD = base.I32_div_u_s(aB, aC)
	if uint32(aB) < uint32(aC) {
		ai = ag
		aL = 0
		goto L
	}
	s = H + J + -24
	aE = 0
	aF = (aD + 1) & 1073741822
M:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bw = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if aG&3 == 1 {
		goto N
	}
	aH = bw
O:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s+12))))
	bx = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if aI&3 == 1 {
		goto P
	}
	aJ = bx
Q:
	ah = aH + (aJ + aE)
	aK = aF + -2
	if aK != 0 {
		s = s + -24
		aE = ah
		aF = aK
		goto M
	}
	if aD&1 != 0 {
		aO = ah
		goto R
	}
	ai = s + 0
	aL = ah
L:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-12))))
	by = *(*int32)(unsafe.Add(a, uint32(ai+-4)))
	if aM&3 == 1 {
		goto S
	}
	aN = by
T:
	aO = aN + aL
R:
	bz = base.I32_div_u_s(J+-12, int32(12))
	aP = bz<<1 + aO + 2
	goto x
N:
	aH = int32(uint32(aG) >> 2)
	goto O
P:
	aJ = int32(uint32(aI) >> 2)
	goto Q
S:
	aN = int32(uint32(aM) >> 2)
	goto T
g:
	if I != 0 {
		goto U
	}
	aV = 0
	an = aj
	v = aV
	N = aV
	ao = ag
	O = l2
V:
	switch an&3 + -1 {
	default:
	case 1, 2:
		goto W
	}
	A = int32(uint32(an&252) >> 2)
	aW = O + 1
X:
	if uint32(d) < uint32(A) {
		goto I
	}
	if A == 0 {
		goto Y
	}
	base.MemoryCopy(m, L, aW, A)
Y:
	P = L + d
	ap = L + A
	if N == 0 {
		Q = ap
		goto h
	}
	if N == ao {
		Q = ap
		goto h
	}
	g = ao + -12
	aq = ap
Z:
	ar = aq + 2
	if uint32(P) < uint32(ar) {
		goto H
	}
	bE = 14906
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(bE)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aX&3 + -1 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	}
	B = int32(uint32(aX) >> 2)
	as = g + 1
i:
	at = ar + B
	if uint32(P) < uint32(at) {
		goto G
	}
	if B == 0 {
		goto ac
	}
	base.MemoryCopy(m, ar, as, B)
ac:
	if g != N {
		g = g + -12
		aq = at
		goto Z
	}
	Q = at
h:
	if v == 0 {
		goto j
	}
	au = Q + 2
	if uint32(P) < uint32(au) {
		goto ad
	}
	bJ = 14906
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(bJ)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aY&3 + -1 {
	default:
	case 1, 2:
		goto ae
	}
	R = int32(uint32(aY) >> 2)
	aZ = v + 1
af:
	if uint32(P) < uint32(au+R) {
		goto ag
	}
	if R == 0 {
		goto j
	}
	base.MemoryCopy(m, au, aZ, R)
j:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	switch bM&3 + -1 {
	default:
	case 1:
		goto b
	case 2:
		goto ah
	}
	bR = d<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bR)
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bW
	cL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	t = b + 44
	e = b + 24
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch bX&3 + -1 {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bY
	cM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(t))) = cM
k:
	x = Fn1865(m, 32)
	a = m.M
	if x == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 4294967297
	cO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cP
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cQ
	y = Fn1865(m, 32)
	a = m.M
	if y == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967297
	cR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cS
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != 0 {
		goto K
	}
	a8 = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8
	u = b + 40
	f = b + 12
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch b6&3 + a8 {
	default:
	case 1:
		goto al
	case 2:
		goto am
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b7
	cT = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(u))) = cT
l:
	Y = Fn777(m, c+60, b+40, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	if Y == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	be = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = be
	if be != 0 {
		goto m
	}
	ce = m.G0
	Z = ce - 16
	m.G0 = Z
	n = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+20)))
	bf = 3
	if cf&bf != bf {
		goto n
	}
	ax = n + 20
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 16843009
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = 72340172838076673
	E = cg ^ 3
	bg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bg + -1
	if bg != 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if ch == 0 {
		goto an
	}
	ci = *(*int32)(unsafe.Add(a, uint32(E+4)))
	Fn1867(m, ci)
	a = m.M
an:
	Fn1867(m, E)
	a = m.M
n:
	cj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cj == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bh&7 != 0 {
		goto c
	}
	ay = bh + -8
	ck = *(*int32)(unsafe.Add(a, uint32(ay)))
	bi = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ay
	if bi != 0 {
		goto c
	}
	Fn244(m, Z+12)
	a = m.M
c:
	if n == -1 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bj = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bj
	if bj != 0 {
		goto o
	}
	Fn1867(m, n)
	a = m.M
o:
	m.G0 = Z + 16
m:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = cm + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	if bk != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	cV = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cV
	aa = Fn777(m, c+72, b+40, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	if aa == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	bl = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl
	if bl != 0 {
		goto p
	}
	cp = m.G0
	ab = cp - 16
	m.G0 = ab
	o = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	bm = 3
	if cq&bm != bm {
		goto q
	}
	az = o + 20
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 16843009
	cr = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(az))) = 72340172838076673
	F = cr ^ 3
	bn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bn + -1
	if bn != 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if cs == 0 {
		goto ao
	}
	ct = *(*int32)(unsafe.Add(a, uint32(F+4)))
	Fn1867(m, ct)
	a = m.M
ao:
	Fn1867(m, F)
	a = m.M
q:
	cu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cu == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bo&7 != 0 {
		goto d
	}
	aA = bo + -8
	cv = *(*int32)(unsafe.Add(a, uint32(aA)))
	bp = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aA
	if bp != 0 {
		goto d
	}
	Fn244(m, ab+12)
	a = m.M
d:
	if o == -1 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bq = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bq
	if bq != 0 {
		goto r
	}
	Fn1867(m, o)
	a = m.M
r:
	m.G0 = ab + 16
p:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cx + 1
	goto a
ap:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h | 3
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = K - aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aT) < uint32(al) {
		aU = aT
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = al
	aU = al
aq:
	L = aS + aU
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 72340172838076673
	L = b + 40 | 1
	goto g
y:
	aQ = int32(uint32(aj) >> 2)
	goto z
C:
	h = Fn1865(m, 16)
	a = m.M
	if h != 0 {
		goto ap
	}
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	am = ag + -12
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = bB
	v = l2
	N = H
	ao = am
	O = am
	goto V
W:
	bC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	A = bC
	aW = bD
	goto X
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = bH
	as = bI
	goto i
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = bF
	as = bG
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	goto ai
ah:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(d) <= uint32(bS) {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0 = bT ^ 3
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a1 = bU - bV
	a2 = a1 >> 31
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a1 ^ a2 - a2 + d
	goto b
ag:
	bP = m.G0
	j = bP - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1081952
	bQ = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1088484
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bN = m.G0
	i = bN - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1081952
	bO = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1088468
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	R = bK
	aZ = bL
	goto af
s:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	goto k
e:
	w = Fn1864(m, 16)
	a = m.M
	if w != 0 {
		goto ar
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn27(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b3
	cN = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(t))) = cN
	goto k
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	av = a3 ^ 3
	bZ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	C = bZ
at:
	if 4294967293 < uint32(C) {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if S == C {
		goto av
	}
	a4 = S
aw:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a4
	if S != C {
		C = S
		goto at
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = a3
	a6 = b1
	a7 = b0
	goto s
au:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != 0 {
		goto ax
	}
	U = 1
	goto e
av:
	a4 = C + 1
	goto aw
ax:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = Fn1864(m, k)
	a = m.M
	if T == 0 {
		goto as
	}
	if k == 0 {
		U = T
		goto e
	}
	base.MemoryCopy(m, T, b2, k)
	U = T
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	a5 = w | 3
	a6 = U
	a7 = k
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	goto l
f:
	z = Fn1864(m, 16)
	a = m.M
	if z != 0 {
		goto ay
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cc
	cU = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(u))) = cU
	goto l
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = a9 ^ 3
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	D = b8
aA:
	if 4294967293 < uint32(D) {
		goto aB
	}
	V = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if V == D {
		goto aC
	}
	ba = V
aD:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ba
	if V != D {
		D = V
		goto aA
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = a9
	bc = ca
	bd = b9
	goto t
aB:
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l != 0 {
		goto aE
	}
	X = 1
	goto f
aC:
	ba = D + 1
	goto aD
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = Fn1864(m, l)
	a = m.M
	if W == 0 {
		goto az
	}
	if l == 0 {
		X = W
		goto f
	}
	base.MemoryCopy(m, W, cb, l)
	X = W
	goto f
ay:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	bb = z | 3
	bc = X
	bd = l
	goto t
}
func Fn706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cn, b, e, co, cp, f, cq, ah, L, cr, cs, bb, ct, bc, N, cu int32
	var u, ai, cv, bd, cw, cx, g, cy, cz, cA, cB, cC, cD, v, be, cE int32
	var bf, O, cF, w, aj, cG, bg, cH, cI, h, cJ, cK, cL, cM, cN, cO int32
	var ak, al, bh, P, Q, bi, bj, cP, o, am, bk, an, bl, cQ, bm, ao int32
	var ap, cR, cS, cT, cU, cV, cW, aq, bn, ar, bo, R, cX, x, as, cY int32
	var bp, cZ, c0, i, c1, c2, c3, c4, c5, c6, c7, at, au, av, bq, br int32
	var bs, aw, ax, bt, c8, y, ay, c9, da, p, db, dc, dd, de, df, dg int32
	var S, T, dh, di, dj, dk, dl, U, dm, q, az, bu, dn, bv, aA, do int32
	var dp, dq, dr, aB, bw, aC, r, aD, ds, dt, aE, bx, z, A, by, aF int32
	var du, G, dv, dw, bz, dx, aG, V, aH, W, bA, dy, s, aI, bB, aJ int32
	var bC, dz, bD, aK, aL, dA, dB, dC, dD, dE, dF, aM, X, Y, bE, aN int32
	var t, bF, bG, aO, bH, aP, bI, bJ, bK, Z, bL, dG, bM, bN, bO, bP int32
	var bQ, aa, dH, bR, B, dI, aQ, aR, aS, dJ, dK, bS, dL, dM, bT, d int32
	var ab, H, dN, c, bU, bV, bW, bX, bY, bZ, b0, ac, dO, b1, b2, aT int32
	var ad, aU, aV, ae, af, b3, dP, aW, dQ, dR, b4, aX, b5, b6, dS, j int32
	var C, aY, aZ, dT, I, dU, dV, b7, dW, a0, a1, J, b8, D, b9, E int32
	var ca, cb, cc, a2, a3, a4, cd, a5, ce, dX, dY, dZ, cf, F, a6, K int32
	var cg, k, l, n, ch, ci, ag int32
	var d0, cj, d1, a7, d2, d3, d4, ck, d5, a8, d6, d7, cl, d8, a9, d9 int64
	var ea, eb, ba, ec, cm, ed, ee, ef, eg, eh, ei int64
	_ = dk
	cn = m.G0
	b = cn - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch e & 7 {
	default:
	case 1, 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	switch co {
	default:
	case 3:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	}
w:
	cp = m.G0
	f = cp - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1082292
	cq = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1092380
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	goto a
i:
	Fn1868(m, ch)
	a = m.M
	ag = ci
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto a
c:
	cg = 1
	k = cg
	l = cg
	n = K
	goto b
j:
	if a6 == 0 {
		goto E
	}
	Fn34(m, a6, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dZ = m.G0
	cf = 16
	F = dZ - cf
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(F))) = 1082952
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(cf)<<32 | base.I64_extend_i32_u(F)
	Fn92(m, 1050220, F+8, 1083124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ab = b + 48
	H = d + bT<<2
	dN = m.G0
	c = dN - 16
	m.G0 = c
	if d == H {
		goto G
	}
	bU = d + 4
	bV = H - bU
	if bV != -4 {
		goto H
	}
	bW = 0
	Fn27(m, bW, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if 137438953472 <= uint64(ba) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	Fn210(m, b+32, b+48, base.I32_wrap_i64(int64(uint64(ba)>>5)), base.I32_wrap_i64(ba)&31)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bT = dL
	d = dM
	goto k
I:
	dK = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if dK != 0 {
		goto l
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = bS
	d = 4
	goto k
J:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dJ
	goto a
m:
	if aC == 0 {
		k = aQ
		l = aR
		n = aS
		goto b
	}
	Fn1868(m, aD)
	a = m.M
	k = aQ
	l = aR
	n = aS
	goto b
e:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aQ = z
	aR = dI
	aS = t
	goto m
K:
	dH = m.G0
	bR = 16
	B = dH - bR
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(B))) = 1082952
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(bR)<<32 | base.I64_extend_i32_u(B)
	Fn92(m, 1050220, B+8, 1092272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if aa == 0 {
		goto L
	}
	Fn34(m, aa, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bQ = 8
	Fn1632(m, bQ, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bP = 8
	Fn1632(m, bP, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bO = 8
	Fn1632(m, bO, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn34(m, 8, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bN = 8
	Fn1632(m, bN, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bM = 8
	Fn1632(m, bM, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dG
	goto a
D:
	Fn706(m, b+48, e+8)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC == -1 {
		goto J
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn252(m, b+48, e+4)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ds != 1 {
		goto T
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dt
	if aC == 0 {
		goto a
	}
	Fn1868(m, aD)
	a = m.M
	goto a
C:
	bt = 0
	c8 = m.G0
	y = c8 - 16
	m.G0 = y
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay&7 != 0 {
		S = bt
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c9 != 12 {
		S = bt
		goto g
	}
	Fn252(m, y, ay+4)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(y)))
	if da != 1 {
		goto U
	}
	p = *(*int32)(unsafe.Add(a, uint32(y)+4))
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if db == 0 {
		goto V
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn1867(m, dc)
	a = m.M
V:
	dd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dd == 0 {
		goto W
	}
	de = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn1867(m, de)
	a = m.M
W:
	df = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if df == 0 {
		goto X
	}
	dg = *(*int32)(unsafe.Add(a, uint32(p)+28))
	Fn1867(m, dg)
	a = m.M
X:
	Fn1867(m, p)
	a = m.M
	S = 0
g:
	m.G0 = y + 16
	if S != 0 {
		goto Y
	}
	T = Fn1865(m, 8)
	a = m.M
	if T == 0 {
		goto M
	}
	Fn252(m, b+48, l1)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh == 0 {
		goto Z
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = di
	Fn1868(m, T)
	a = m.M
	goto a
aa:
	if au != -1 {
		k = ar
		l = au
		n = at
		goto b
	}
	ag = at
	goto d
ab:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(L))) = d9
	K = L
	goto c
y:
	ax = Fn1865(m, 8)
	a = m.M
	if ax == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(ax))) = int64(-9223372036854775807 - 1)
	K = ax
	goto c
x:
	aw = Fn1865(m, 8)
	a = m.M
	if aw == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(aw))) = -1
	K = aw
	goto c
B:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb + ct<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4
	bc = b + 48
	N = b + 8
	cj = 0
	cu = m.G0
	u = cu - 16
	m.G0 = u
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	cv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ai == cv {
		a7 = cj
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 4
	Fn252(m, u, ai)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if cw != 1 {
		goto ac
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	if g == 0 {
		goto ad
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if cy == 0 {
		goto ae
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1867(m, cz)
	a = m.M
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cA == 0 {
		goto af
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn1867(m, cB)
	a = m.M
af:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if cC == 0 {
		goto ag
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)+28))
	Fn1867(m, cD)
	a = m.M
ag:
	Fn1867(m, g)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cx
	a7 = cj
n:
	*(*int64)(unsafe.Add(a, uint32(bc))) = a7
	m.G0 = u + 16
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if d2 != 1 {
		goto ah
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	v = Fn1865(m, 32)
	a = m.M
	if v == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	be = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cE
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d4
	bf = b + 48
	O = b + 32
	ck = 0
	cF = m.G0
	w = cF - 16
	m.G0 = w
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	cG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aj == cG {
		a8 = ck
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 4
	Fn252(m, w, aj)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if cH != 1 {
		goto ai
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bg)))
	if h == 0 {
		goto aj
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cJ == 0 {
		goto ak
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1867(m, cK)
	a = m.M
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cL == 0 {
		goto al
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn1867(m, cM)
	a = m.M
al:
	cN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cN == 0 {
		goto am
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Fn1867(m, cO)
	a = m.M
am:
	Fn1867(m, h)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cI
	a8 = ck
o:
	*(*int64)(unsafe.Add(a, uint32(bf))) = a8
	m.G0 = w + 16
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if d6 != 1 {
		goto an
	}
	ak = 1
	al = 8
	bh = v
	P = be
ao:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if ak != P {
		aq = bh
		bn = P
		goto p
	}
	Q = b + 20
	bi = 1
	bj = 8
	cP = m.G0
	o = cP - 16
	m.G0 = o
	am = bi + P
	if uint32(bi) <= uint32(am) {
		goto ap
	}
	bk = 0
	Fn27(m, bk, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	L = Fn1865(m, 8)
	a = m.M
	if L == 0 {
		goto Q
	}
	Fn252(m, b+48, l1)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cr == 0 {
		goto ab
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cs
	Fn1868(m, L)
	a = m.M
	goto a
z:
	ah = Fn1865(m, 8)
	a = m.M
	if ah == 0 {
		goto R
	}
	d0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = d0
	K = ah
	goto c
ac:
	d1 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = d1
	a7 = 1
	goto n
ah:
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if br != 0 {
		ag = br
		goto d
	}
	bs = 0
	k = bs
	l = bs
	n = 8
	goto b
ai:
	d5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = d5
	a8 = 1
	goto o
an:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bq != 0 {
		ch = v
		ci = bq
		goto i
	}
	k = 1
	l = 4
	n = v
	goto b
aq:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == 0 {
		goto aa
	}
	if au == 0 {
		ag = av
		goto d
	}
	ch = at
	ci = av
	goto i
p:
	*(*int64)(unsafe.Add(a, uint32(aq+al))) = d7
	ar = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	bo = b + 48
	R = b + 32
	cl = 0
	cX = m.G0
	x = cX - 16
	m.G0 = x
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if as == cY {
		a9 = cl
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 4
	Fn252(m, x, as)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if cZ != 1 {
		goto ar
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bp)))
	if i == 0 {
		goto as
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c1 == 0 {
		goto at
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1867(m, c2)
	a = m.M
at:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if c3 == 0 {
		goto au
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn1867(m, c4)
	a = m.M
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if c5 == 0 {
		goto av
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Fn1867(m, c6)
	a = m.M
av:
	Fn1867(m, i)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(bp))) = c0
	a9 = cl
q:
	*(*int64)(unsafe.Add(a, uint32(bo))) = a9
	m.G0 = x + 16
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c7 != 0 {
		ak = ar
		al = al + 8
		bh = aq
		P = bn
		goto ao
	}
	goto aq
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = cW
	bn = cV
	goto p
ap:
	an = 4
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bm = bl << 1
	if uint32(am) < uint32(bm) {
		goto ax
	}
	ao = am
ay:
	if uint32(ao) < uint32(an) {
		goto az
	}
	ap = ao
aA:
	Fn433(m, o+an, bl, cQ, ap, bj, bj)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cR != 1 {
		goto aB
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn27(m, cS, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ao = bm
	goto ay
az:
	ap = an
	goto aA
aB:
	cU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cU
	m.G0 = o + 16
	goto aw
ar:
	d8 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = d8
	a9 = 1
	goto q
Y:
	Fn252(m, b+48, e+4)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dj != 0 {
		goto S
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	ec = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	U = b + 48
	dm = m.G0
	q = dm - 16
	m.G0 = q
	az = 4
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	dn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bv = bu << 1
	if uint32(az) < uint32(bv) {
		goto aC
	}
	aA = az
aD:
	Fn202(m, q+az, bu, dn, aA)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if do != 1 {
		goto aE
	}
	dp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, dp, dq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ea = *(*int64)(unsafe.Add(a, uint32(y)+8))
	S = base.B2i32(63 < uint64(ea))
	goto g
Z:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(T))) = eb
	K = T
	goto c
aF:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bw == -1 {
		goto I
	}
	goto l
aC:
	aA = bv
	goto aD
aE:
	dr = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = aA
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dr
	m.G0 = q + 16
	goto aF
T:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		bx = 0
		aQ = bx
		aR = bx
		aS = 8
		goto m
	}
	cm = base.I64_extend_i32_u(r) * base.I64_extend_i32_u(aE)
	if base.I32_wrap_i64(int64(uint64(cm)>>32)) != 0 {
		goto K
	}
	z = base.I32_wrap_i64(cm)
	A = z << 3
	by = 0
	if 536870911 < uint32(z) {
		aa = by
		goto f
	}
	if 2147483640 < uint32(A) {
		aa = by
		goto f
	}
	if A != 0 {
		goto aG
	}
	V = 8
	aH = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	if uint32(r) <= uint32(aH) {
		goto aI
	}
	W = b + 48
	bA = 8
	dy = m.G0
	s = dy - 16
	m.G0 = s
	aI = r + 0
	if uint32(r) <= uint32(aI) {
		goto aJ
	}
	bB = 0
	Fn27(m, bB, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	aF = 8
	du = m.G0
	G = du - 16
	m.G0 = G
	if uint32(aF) <= uint32(A) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	dv = Fn1872(m, G+12, aF, A)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if dv != 0 {
		goto aL
	}
	bz = dw
aM:
	aG = bz
aN:
	m.G0 = G + 16
	if aG == 0 {
		aa = aF
		goto f
	}
	V = aG
	aH = z
	goto aH
aK:
	dx = Fn1864(m, A)
	a = m.M
	aG = dx
	goto aN
aL:
	bz = 0
	goto aM
h:
	bF = aN + r
	bG = int32(uint32(aE) >> 1)
	if bG == 0 {
		Z = bF
		goto aO
	}
	aO = bF
	bH = bG
aP:
	aP = aO << 3
	if aP == 0 {
		goto aQ
	}
	base.MemoryCopy(m, t+aP, t, aP)
aQ:
	bI = 1
	bJ = aO << (uint(bI) % 32)
	bK = int32(uint32(bH) >> (uint(bI) % 32))
	if bK != 0 {
		aO = bJ
		bH = bK
		goto aP
	}
	Z = bJ
aO:
	if z == Z {
		goto e
	}
	bL = (z - Z) << 3
	if bL == 0 {
		goto e
	}
	base.MemoryCopy(m, t+Z<<3, t, bL)
	goto e
r:
	bE = r << 3
	if bE == 0 {
		aN = X
		t = Y
		goto h
	}
	base.MemoryCopy(m, Y+X<<3, aD, bE)
	aN = X
	t = Y
	goto h
aI:
	aM = 0
	if r == aM {
		aN = aM
		t = V
		goto h
	}
	X = aM
	Y = V
	goto r
aR:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = dF
	Y = dE
	goto r
aJ:
	aJ = 4
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	dz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bD = bC << 1
	if uint32(aI) < uint32(bD) {
		goto aS
	}
	aK = aI
aT:
	if uint32(aK) < uint32(aJ) {
		goto aU
	}
	aL = aK
aV:
	Fn433(m, s+aJ, bC, dz, aL, bA, bA)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dA != 1 {
		goto aW
	}
	dB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, dB, dC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	aK = bD
	goto aT
aU:
	aL = aJ
	goto aV
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dD
	m.G0 = s + 16
	goto aR
L:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = j << 3
	if 2147483640 < uint32(C) {
		a6 = 0
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C != 0 {
		goto aY
	}
	a1 = 0
	J = 8
aZ:
	if j == 0 {
		goto s
	}
	b8 = j & 3
	if uint32(j) < 4 {
		a3 = 0
		goto a0
	}
	D = J
	b9 = 0
	E = aY
a1:
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	*(*int64)(unsafe.Add(a, uint32(D))) = ee
	ca = 8
	cb = 4
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(E+cb))))
	*(*int64)(unsafe.Add(a, uint32(D+ca))) = ef
	cc = 16
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(E+ca))))
	*(*int64)(unsafe.Add(a, uint32(D+cc))) = eg
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(E+12))))
	*(*int64)(unsafe.Add(a, uint32(D+24))) = eh
	a2 = b9 + cb
	if j&-4 != a2 {
		D = D + 32
		b9 = a2
		E = E + cc
		goto a1
	}
	if b8 == 0 {
		goto s
	}
	a3 = a2
a0:
	a4 = aY + a3<<2
	cd = b8
	a5 = J + a3<<3
a2:
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(a4))))
	*(*int64)(unsafe.Add(a, uint32(a5))) = ei
	ce = cd + -1
	if ce != 0 {
		a4 = a4 + 4
		cd = ce
		a5 = a5 + 8
		goto a2
	}
s:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dX != 0 {
		Fn1868(m, d)
		a = m.M
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dY == 0 {
		k = j
		l = a1
		n = J
		goto b
	}
	Fn1868(m, aY)
	a = m.M
	k = j
	l = a1
	n = J
	goto b
t:
	m.G0 = c + 16
	goto aX
u:
	*(*int32)(unsafe.Add(a, uint32(ad))) = dO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	if bU == H {
		goto a3
	}
	aU = H - d + -8
	aV = 1
	ae = 4
	af = aT
	b3 = ad
a4:
	dP = *(*int32)(unsafe.Add(a, uint32(d+ae)))
	if aV != af {
		b4 = af
		aX = b3
		goto a5
	}
	aW = 4
	Fn311(m, c+aW, af, int32(uint32(aU)>>2)+1, aW, aW)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = dR
	aX = dQ
a5:
	*(*int32)(unsafe.Add(a, uint32(aX+ae))) = dP
	b5 = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	b6 = ae + 4
	if d+b6 != H {
		aU = aU + -4
		aV = b5
		ae = b6
		af = b4
		b3 = aX
		goto a4
	}
a3:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dS
	ed = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(ab))) = ed
	goto t
G:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = 17179869184
	goto t
H:
	bX = int32(uint32(bV) >> 2)
	bY = 3
	if uint32(bY) < uint32(bX) {
		goto a6
	}
	bZ = bY
a7:
	b0 = bZ + 1
	ac = b0 << 2
	if 2147483644 < uint32(ac) {
		b2 = 0
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac != 0 {
		goto a8
	}
	aT = 0
	ad = 4
	goto u
v:
	Fn27(m, b2, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bZ = bX
	goto a7
a8:
	b1 = Fn1864(m, ac)
	a = m.M
	if b1 != 0 {
		aT = b0
		ad = b1
		goto u
	}
	b2 = 4
	goto v
aY:
	aZ = 8
	dT = m.G0
	I = dT - 16
	m.G0 = I
	if uint32(aZ) <= uint32(C) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	dU = Fn1872(m, I+12, aZ, C)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dU != 0 {
		goto ba
	}
	b7 = dV
bb:
	a0 = b7
bc:
	m.G0 = I + 16
	if a0 == 0 {
		a6 = aZ
		goto j
	}
	a1 = j
	J = a0
	goto aZ
a9:
	dW = Fn1864(m, C)
	a = m.M
	a0 = dW
	goto bc
ba:
	b7 = 0
	goto bb
E:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bb, b, ar, c, W, X, k, e, bc, bd, l, be, v, as, at, G int32
	var au, f, y, av, aw, bf, bg, ax, Y, bh, z, H, ay, bi, bj, n int32
	var bk, I, bl, J, w, az, aA, aB, p, i, bm, bn, aC, Z, bo, A int32
	var K, aD, bp, bq, o, br, L, bs, N, x, aE, aF, aG, bt, O, aH int32
	var aI, bu, aJ, aa, ab, aK, bv, B, aL, ac, bw, aM, q, aN, aO, ad int32
	var aP, aQ, bx, by, aR, C, bz, aS, bA, P, r, aT, D, aU, g, aV int32
	var aW, bB, ae, aX, aY, bC, aZ, bD, af, bE, ag, bF, ah, a0, bG, Q int32
	var bH, s, ai, a1, bI, a2, aj, bJ, bK, bL, bM, bN, a3, R, bO, a4 int32
	var a5, bP, ak, a6, a7, bQ, a8, bR, al, bS, am, bT, an, S, T, U int32
	var bU, bV, d, a9, V, ba, bW, bX, bY, j, t, ao, bZ, ap, h, b0 int32
	var u, aq, b1, b2, b3, b4, E, b5, F int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de int64
	bb = m.G0
	b = bb - 48
	m.G0 = b
	ar = int32(uint32(l2) >> (uint(l3) % 32))
	c = l1 + ar&31*36
	W = *(*int32)(unsafe.Add(a, uint32(l1)+1152))
	X = int32(1) << (uint(ar) % 32)
	if W&X == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch k - base.B2i32(k != 0) {
	default:
	case 1:
		goto q
	case 2:
		goto r
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a5 = a4 & 3
	switch a5 + -1 {
	default:
	case 1, 2:
		goto s
	}
	ak = int32(uint32(a4) >> 2)
t:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	a7 = a6 & 3
	switch a7 + -1 {
	default:
	case 1, 2:
		goto u
	}
	a8 = int32(uint32(a6) >> 2)
v:
	if ak == a8 {
		goto w
	}
	an = 0
e:
	if an != 0 {
		goto x
	}
	S = c + 16
	T = l3 + 5
	if 31 < uint32(T) {
		goto y
	}
	if 2 <= uint32(k) {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	ct = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	bV = m.G0
	d = bV - 96
	m.G0 = d
	a9 = 31
	V = int32(uint32(U)>>(uint(T)%32)) & a9
	ba = int32(uint32(l2)>>(uint(T)%32)) & a9
	if V != ba {
		goto A
	}
	if 26 < uint32(T) {
		goto B
	}
	bW = Fn803(m, b, U, l4, l2, l3+10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 92
	bX = Fn288(m, d+8)
	a = m.M
	ap = bX
f:
	m.G0 = d + 96
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
a:
	m.G0 = b + 48
	return
D:
	b5 = m.G0
	F = b5 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 1093516
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 55
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1093460
	Fn1601(m, F+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn92(m, 1083036, 81, 1094908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1632(m, 64, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b4 = m.G0
	E = b4 - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1093516
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 55
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1093460
	Fn1601(m, E+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	c7 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(g))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = de
	goto a
I:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn34(m, 4, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+1152)) = int32(int64(W) | int64(X))
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c6
	goto a
r:
	bO = Fn736(m, c)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	Fn737(m, l0, bO, l2, l3+5, b)
	a = m.M
	goto a
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc != 1 {
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bd != 1 {
		goto N
	}
	r = e
O:
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	aT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if D == 0 {
		goto P
	}
	aU = D << 5
	g = aT
Q:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aW = aV & 3
	switch aW + -1 {
	default:
	case 1, 2:
		goto R
	}
	ae = int32(uint32(aV) >> 2)
S:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aY = aX & 3
	switch aY + -1 {
	default:
	case 1, 2:
		goto T
	}
	aZ = int32(uint32(aX) >> 2)
U:
	if ae == aZ {
		goto V
	}
	ah = 0
g:
	if ah != 0 {
		goto H
	}
	a0 = aU + -32
	if a0 != 0 {
		aU = a0
		g = g + 32
		goto Q
	}
P:
	bG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if D != bG {
		a3 = aT
		goto h
	}
	Q = r + 8
	bH = m.G0
	s = bH - 16
	m.G0 = s
	ai = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a2 = a1 << 1
	if uint32(ai) < uint32(a2) {
		goto W
	}
	aj = ai
X:
	Fn433(m, s+ai, a1, bI, aj, 4, 32)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bJ != 1 {
		goto Y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, bK, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	r = P
	goto O
N:
	C = Fn1865(m, 24)
	a = m.M
	if C == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967297
	cf = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cg
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + aS
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bA + aS
	P = C
	goto b
M:
	l = Fn1865(m, 24)
	a = m.M
	if l == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if v != 0 {
		goto Z
	}
	ac = 4
i:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		P = l
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aO == 0 {
		goto aa
	}
	ad = aN
	aP = aO
ab:
	Fn286(m, ad)
	a = m.M
	aQ = aP + -1
	if aQ != 0 {
		ad = ad + 32
		aP = aQ
		goto ab
	}
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bx == 0 {
		goto ac
	}
	Fn1867(m, aN)
	a = m.M
ac:
	if q == -1 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = by + -1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aR
	if aR != 0 {
		goto j
	}
	Fn1867(m, q)
	a = m.M
j:
	P = l
	goto b
Z:
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = v << 5
	G = Fn1865(m, at)
	a = m.M
	if G == 0 {
		goto K
	}
	au = b + 20
	f = as
	y = 0
	av = l3
	aw = v
ad:
	if v<<5 == y {
		ac = G
		goto i
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bf&3 + -1 {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	b6 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
k:
	p = b + 32
	i = f + 20
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch bm&3 + -1 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bn
	b8 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(p))) = b8
l:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bt == 1 {
		goto ai
	}
	aa = av
	ab = 0
m:
	aK = 32
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bv
	ca = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(au))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	B = G + y
	cb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(B))) = ce
	aL = aw + -1
	if aL != 0 {
		f = f + aK
		y = y + aK
		av = B
		aw = aL
		goto ad
	}
	ac = G
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	goto k
c:
	w = Fn1864(m, 16)
	a = m.M
	if w != 0 {
		goto aj
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn27(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	b7 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	goto k
af:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = ax ^ 3
	bh = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = bh
al:
	if 4294967293 < uint32(z) {
		goto am
	}
	H = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if H == z {
		goto an
	}
	ay = H
ao:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ay
	if H != z {
		z = H
		goto al
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = ax
	aA = bj
	aB = bi
	goto n
am:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n != 0 {
		goto ap
	}
	J = 1
	goto c
an:
	ay = z + 1
	goto ao
ap:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = Fn1864(m, n)
	a = m.M
	if I == 0 {
		goto ak
	}
	if n == 0 {
		J = I
		goto c
	}
	base.MemoryCopy(m, I, bk, n)
	J = I
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	az = w | 3
	aA = J
	aB = n
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	goto l
d:
	x = Fn1864(m, 16)
	a = m.M
	if x != 0 {
		goto aq
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn27(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bs
	b9 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(p))) = b9
	goto l
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = aC ^ 3
	bo = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = bo
as:
	if 4294967293 < uint32(A) {
		goto at
	}
	K = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if K == A {
		goto au
	}
	aD = K
av:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aD
	if K != A {
		A = K
		goto as
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = aC
	aF = bq
	aG = bp
	goto o
at:
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if o != 0 {
		goto aw
	}
	N = 1
	goto d
au:
	aD = A + 1
	goto av
aw:
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = Fn1864(m, o)
	a = m.M
	if L == 0 {
		goto ar
	}
	if o == 0 {
		N = L
		goto d
	}
	base.MemoryCopy(m, L, br, o)
	N = L
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	aE = x | 3
	aF = N
	aG = o
	goto o
ai:
	O = *(*int32)(unsafe.Add(a, uint32(as+16+y)))
	if O&7 != 0 {
		aa = O
		ab = 1
		goto m
	}
	aH = 1
	aI = O + -8
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bu + aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ == 0 {
		goto J
	}
	aa = O
	ab = aH
	goto m
R:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = bB
	goto S
T:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = bC
	goto U
V:
	switch aW + -1 {
	default:
	case 1, 2:
		goto ax
	}
	af = b + 1
ay:
	switch aY + -1 {
	default:
	case 1, 2:
		goto az
	}
	ag = g + 1
aA:
	if af != ag {
		goto aB
	}
	ah = 1
	goto g
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = bD
	goto ay
az:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = bE
	goto aA
aB:
	bF = Fn1848(m, af, ag, ae)
	a = m.M
	ah = base.B2i32(bF == 0)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = D + 1
	R = a3 + D<<5
	cl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(R))) = co
	goto a
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a3 = bN
	goto h
W:
	aj = a2
	goto X
Y:
	bM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bM
	m.G0 = s + 16
	goto aC
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+1152)) = int32(int64(W) | int64(X))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	cT = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cZ
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(b))) = cW
	if 2 <= uint32(k) {
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b3
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	goto a
s:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = bP
	goto t
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	a8 = bQ
	goto v
w:
	switch a5 + -1 {
	default:
	case 1, 2:
		goto aD
	}
	al = c + 1
aE:
	switch a7 + -1 {
	default:
	case 1, 2:
		goto aF
	}
	am = l4 + 1
aG:
	if al != am {
		goto aH
	}
	an = 1
	goto e
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = bR
	goto aE
aF:
	bS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	am = bS
	goto aG
aH:
	bT = Fn1848(m, al, am, ak)
	a = m.M
	an = base.B2i32(bT == 0)
	goto e
y:
	if 2 <= uint32(k) {
		goto G
	}
	h = Fn1865(m, 64)
	a = m.M
	if h == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b0
	cM = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = cS
	u = Fn1865(m, 24)
	a = m.M
	if u == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l2
	aq = 2
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto C
B:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = V
	j = Fn1864(m, 64)
	a = m.M
	if j == 0 {
		goto aI
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = cL
	t = Fn1864(m, 24)
	a = m.M
	if t == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = U
	ao = 2
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 92
	bZ = Fn288(m, d+8)
	a = m.M
	ap = bZ
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = U
	cw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = cD
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = d + 92
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l2
	bY = Fn284(m, d+8)
	a = m.M
	ap = bY
	goto f
aJ:
	Fn34(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn34(m, 4, 64)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aA, bT, b, e, aB, R, bU, bV, aC, C, S, T, aD, aE, bW, U int32
	var D, bX, t, h, bY, aF, aG, aH, bZ, b0, V, b1, aI, b2, b3, E int32
	var d, aJ, W, b4, b5, X, Y, aK, aL, b6, u, b7, aM, F, b8, aN int32
	var b9, ca, G, v, Z, aa, ab, ac, H, aO, cb, aP, cc, aQ, cd, w int32
	var aR, aS, ad, aT, ce, cf, cg, ch, x, aU, ci, aV, aW, aX, cj, aY int32
	var ck, p, aZ, ae, cl, a0, a1, a2, c, a3, cm, i, I, a4, cn, co int32
	var cp, cq, J, a5, a6, a7, a8, a9, ba, cr, cs, ct, bb, K, cu, bc int32
	var cv, cw, L, y, af, ag, ah, ai, N, bd, cx, be, cy, bf, cz, cA int32
	var z, bg, O, cB, bh, j, cC, bi, bj, bk, cD, aj, cE, bl, cF, ak int32
	var bm, cG, bn, P, cH, bo, bp, cI, bq, q, br, al, r, bs, am, bt int32
	var bu, cJ, bv, bw, cK, bx, by, bz, cL, bA, bB, cM, bC, bD, cN, bE int32
	var bF, cO, Q, s, bG, an, ao, bH, bI, ap, cP, bJ, bK, cQ, bL, aq int32
	var bM, cR, cS, cT, cU, A, cV, k, cW, cX, l, cY, cZ, B, c0, n int32
	var c1, c2, o, c3, ar, as, at, bN, bO, c4, au, av, aw, ax, ay, bP int32
	var bQ, c5, az, bR, f, g int32
	var bS, c6, c7 int64
	_ = ci
	aA = 0
	bT = m.G0
	b = bT - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = e - base.B2i32(e != aA)
	switch aB {
	default:
	case 1:
		goto s
	case 2:
		f = aB
		g = aA
		goto a
	}
	if e&1 != 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = aC
	D = aC
k:
	if U != 0 {
		goto u
	}
	f = 2
	g = D
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 32
	return
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+268))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+264))
	U = bU - bV
	D = R
	goto k
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)+264))
	T = 2
	aD = *(*int32)(unsafe.Add(a, uint32(C)+268))
	if aD == S {
		goto v
	}
	aE = C + S<<(uint(T)%32) + aD<<(uint(T)%32) + (S^-1)<<(uint(T)%32) + 8
w:
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	U = bW
	D = C
	goto k
v:
	aE = 1092152
	goto w
u:
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aU = 0
	if l3 == aU {
		p = aU
		goto z
	}
	ci = base.B2i32(uint32(e) < 2)
	if uint32(e) < 2 {
		goto A
	}
	aV = 4
B:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+aV)))
	if uint32(e) < 2 {
		goto C
	}
	aX = 268
D:
	cj = *(*int32)(unsafe.Add(a, uint32(aW+aX)))
	if uint32(e) < 2 {
		goto E
	}
	aY = 264
F:
	ck = *(*int32)(unsafe.Add(a, uint32(aW+aY)))
	p = cj + (ck ^ -1)
z:
	if 2 <= uint32(e) {
		goto G
	}
	aZ = l1 + 8
	ae = Fn818(m, aZ)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(ae)+772))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+768))
	a1 = cl - a0
	if uint32(a1) <= uint32(p) {
		goto H
	}
	a2 = 12
	Fn757(m, b+8, ae+a0*a2+p*a2, l2+-1, l3)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch a3 {
	default:
	case 1:
		goto I
	case 2:
		f = a3
		g = c
		goto a
	}
	I = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= uint32(a4) {
		f = I
		g = c
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+268))
	co = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if a4&1 != 0 {
		goto J
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = Fn816(m, l2, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
J:
	J = Fn819(m, l1+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+260))
	a6 = 2
	a7 = a5 << (uint(a6) % 32)
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+256))
	a9 = a8 << (uint(a6) % 32)
	ba = J + a9
	if p == 0 {
		goto K
	}
	if uint32(a5-a8) <= uint32(p) {
		f = I
		g = c
		goto a
	}
	bg = ba + p<<2
L:
	O = bg
M:
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = co - cn + cB
	bh = O + 4
	if bh != J+a7 {
		O = bh
		goto M
	}
	f = I
	g = c
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	f = bR
	g = d
	goto a
m:
	bR = 1
	goto l
f:
	if az != 0 {
		bR = 0
		goto l
	}
	goto m
N:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+264))
	ay = 2
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+268))
	if bP == ax {
		goto O
	}
	bQ = aw + ax<<(uint(ay)%32) + bP<<(uint(ay)%32) + (ax^-1)<<(uint(ay)%32) + 8
P:
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	az = c5
	goto f
g:
	f = 1
	g = av
	goto a
h:
	if au == 0 {
		av = c
		goto g
	}
	f = 0
	g = c
	goto a
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+264))
	at = 2
	bN = *(*int32)(unsafe.Add(a, uint32(ar)+268))
	if bN == as {
		goto R
	}
	bO = ar + as<<(uint(at)%32) + bN<<(uint(at)%32) + (as^-1)<<(uint(at)%32) + 8
S:
	c4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	au = c4
	goto h
T:
	c2 = m.G0
	o = c2 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 89
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1092656
	c3 = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(c3)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1092700
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	c0 = m.G0
	n = c0 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1092580
	c1 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1092624
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cZ = m.G0
	B = cZ - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1094168
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 58
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1094108
	Fn1601(m, B+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cX = m.G0
	l = cX - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 89
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1092656
	cY = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1092700
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cV = m.G0
	k = cV - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1092580
	cW = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1092624
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cU = m.G0
	A = cU - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1094168
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 58
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1094108
	Fn1601(m, A+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if 2 <= uint32(e) {
		goto X
	}
	h = Fn818(m, l1+8)
	a = m.M
	if l3 == 0 {
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+768))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+772))
	if bY == aF {
		goto W
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h)+772)) = aG
	aH = h + aG*12
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	E = b0
	d = bZ
Z:
	aJ = 0
	W = E - base.B2i32(E != aJ)
	switch W {
	default:
	case 1:
		goto aa
	case 2:
		u = aJ
		goto i
	}
	if E&1 == 0 {
		u = d
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+264))
	Y = 2
	aK = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if aK == X {
		goto ab
	}
	aL = d + X<<(uint(Y)%32) + aK<<(uint(Y)%32) + (X^-1)<<(uint(Y)%32) + 8
ac:
	b6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	u = b6
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= uint32(b7) {
		goto b
	}
	aM = 1
	F = l1 + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b8&aM != 0 {
		goto ad
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if l3 != 0 {
		goto ae
	}
	b9 = Fn816(m, aM, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	ca = Fn819(m, F)
	a = m.M
	v = ca
af:
	Z = *(*int32)(unsafe.Add(a, uint32(v)+256))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+260))
	if Z == aa {
		goto ag
	}
	ab = Z + 1
	*(*int32)(unsafe.Add(a, uint32(v)+256)) = ab
	if ab == aa {
		goto b
	}
	ac = 2
	H = v + ab<<(uint(ac)%32)
	aO = aa<<(uint(ac)%32) - Z<<(uint(ac)%32) + -4
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cb - u
	aP = aO + -4
	if aP != 0 {
		H = H + 4
		aO = aP
		goto ah
	}
b:
	if W == 1 {
		goto ai
	}
	switch W {
	default:
	case 1:
		goto n
	case 2:
		goto aj
	}
	cd = m.G0
	w = cd - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1096428
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 41
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1096316
	Fn1601(m, w+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	if 2 <= uint32(e) {
		av = D
		goto g
	}
	bX = m.G0
	t = bX - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1096360
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 41
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1096316
	Fn1601(m, t+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	V = *(*int32)(unsafe.Add(a, uint32(h)+768))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+772))
	if V == b1 {
		goto V
	}
	aI = h + V*12
	b2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(h)+768)) = V + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	E = b2
	d = b3
	goto Z
aa:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+268))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+264))
	u = b4 - b5
	goto i
ab:
	aL = 1092152
	goto ac
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(G)+256))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+260))
	if cc == aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G)+260)) = aQ + -1
	goto b
ad:
	G = Fn819(m, F)
	a = m.M
	if l3 != 0 {
		goto ak
	}
	v = G
	goto af
ae:
	*(*int32)(unsafe.Add(a, uint32(F))) = aN - u
	goto b
ag:
	Fn92(m, 1092656, 89, 1092700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn92(m, 1092580, 87, 1092624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ch = m.G0
	x = ch - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1096444
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 52
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1096376
	Fn1601(m, x+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ad - base.B2i32(ad != 0) {
	default:
	case 1:
		goto am
	case 2:
		goto m
	}
	if ad&1 != 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = cg
	goto f
am:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aT)+268))
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+264))
	az = ce - cf
	goto f
A:
	aV = 8
	goto B
C:
	aX = 780
	goto D
E:
	aY = 776
	goto F
an:
	j = Fn818(m, aZ)
	a = m.M
	if l3 == 0 {
		goto ao
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+768))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+772))
	if cC == bi {
		goto U
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j)+772)) = bj
	bk = j + bj*12
	c6 = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	cD = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch ak - base.B2i32(ak != 0) {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aq - base.B2i32(aq != 0) {
	default:
	case 1:
		goto as
	case 2:
		av = c
		goto g
	}
	if aq&1 != 0 {
		goto Q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = cT
	goto h
K:
	if a9 == a7 {
		f = I
		g = c
		goto a
	}
	bg = ba
	goto L
I:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= uint32(cr) {
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+268))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+264))
	bb = cs - ct
	K = l1 + 4
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cu&1 != 0 {
		goto au
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if l3 != 0 {
		goto av
	}
	cv = Fn816(m, l2, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cw = Fn819(m, K)
	a = m.M
	y = cw
aw:
	af = *(*int32)(unsafe.Add(a, uint32(y)+256))
	ag = *(*int32)(unsafe.Add(a, uint32(y)+260))
	if af == ag {
		goto ax
	}
	ah = af + 1
	*(*int32)(unsafe.Add(a, uint32(y)+256)) = ah
	if ah == ag {
		goto j
	}
	ai = 2
	N = y + ah<<(uint(ai)%32)
	bd = ag<<(uint(ai)%32) - af<<(uint(ai)%32) + -4
ay:
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cx - bb
	be = bd + -4
	if be != 0 {
		N = N + 4
		bd = be
		goto ay
	}
j:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(cz) < 2 {
		goto an
	}
at:
	cA = m.G0
	z = cA - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1094168
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 58
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1094108
	Fn1601(m, z+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cm = m.G0
	i = cm - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	bS = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bS | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bS | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1096460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cy = *(*int32)(unsafe.Add(a, uint32(L)+256))
	bf = *(*int32)(unsafe.Add(a, uint32(L)+260))
	if cy == bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(L)+260)) = bf + -1
	goto j
au:
	L = Fn819(m, K)
	a = m.M
	if l3 != 0 {
		goto az
	}
	y = L
	goto aw
av:
	*(*int32)(unsafe.Add(a, uint32(K))) = bc - bb
	goto j
ax:
	Fn92(m, 1092656, 89, 1092700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn92(m, 1092580, 87, 1092624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+768))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+772))
	if aj == cE {
		goto T
	}
	bl = j + aj*12
	c7 = *(*int64)(unsafe.Add(a, uint32(bl)))
	cF = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+768)) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	goto ap
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = cN + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		goto c
	}
	bF = 16
	cO = m.G0
	Q = cO - bF
	m.G0 = Q
	s = *(*int32)(unsafe.Add(a, uint32(b+bF|4)))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+268))
	an = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if bG == an {
		goto aB
	}
	ao = s + an<<2 + 8
	bH = bG - an
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bI&7 != 0 {
		goto o
	}
	ap = bI + -8
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	bJ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	if bJ != 0 {
		goto o
	}
	Fn244(m, Q+12)
	a = m.M
o:
	bK = bH + -1
	if bK != 0 {
		ao = ao + 4
		bH = bK
		goto aC
	}
aB:
	if s == -1 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bL
	if bL != 0 {
		goto p
	}
	Fn1867(m, s)
	a = m.M
p:
	m.G0 = Q + 16
	goto c
aq:
	if ak == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = cG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+16|4)))
	if P == -1 {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bo = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bo
	if bo != 0 {
		goto d
	}
	Fn1867(m, P)
	a = m.M
d:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = cI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	if bq != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+780))
	al = *(*int32)(unsafe.Add(a, uint32(q)+776))
	if br == al {
		goto aD
	}
	r = al*12 + q + 16
	bs = br - al
aE:
	am = *(*int32)(unsafe.Add(a, uint32(r+-8)))
	switch am - base.B2i32(am != 0) {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
e:
	bB = bs + -1
	if bB != 0 {
		r = r + 12
		bs = bB
		goto aE
	}
aD:
	if q == -1 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bC = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bC
	if bC != 0 {
		goto q
	}
	Fn1867(m, q)
	a = m.M
q:
	goto c
aG:
	by = r + -4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	cL = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	if bA != 0 {
		goto e
	}
	Fn245(m, by)
	a = m.M
	goto e
aF:
	if am == 0 {
		goto r
	}
	bt = r + -4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto r
	}
	Fn250(m, bt)
	a = m.M
r:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	cK = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	if bx != 0 {
		goto e
	}
	Fn327(m, r)
	a = m.M
	goto e
as:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bM)+268))
	cS = *(*int32)(unsafe.Add(a, uint32(bM)+264))
	au = cR - cS
	goto h
R:
	bO = 1092152
	goto S
O:
	bQ = 1092152
	goto P
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, at, b, w, N, au, h, av, q, n, aw, ax, i, ay, az, aA int32
	var O, P, Q, R, S, T, o, aB, aC, j, aD, aE, aF, U, V, r int32
	var x, aG, k, c, d, p, e, f, g, s, W, aH, aI, l, X, t int32
	var y, z, Y, Z, aa, aJ, aK, ab, ac, aL, ad, A, B, C, ae, af int32
	var D, E, F, G, ag, ah, H, aM, ai, aN, aO, I, aP, aQ, u, J int32
	var aj, ak, K, aR, al, am, an int32
	var ao, ap, aq, ar, v, as, aS, aT, aU, aV int64
	L = 0
	at = m.G0
	b = at - 112
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch w {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(q)))
	switch n & 7 {
	default:
	case 1:
		goto p
	case 2, 3, 4:
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	switch aw {
	default:
	case 1:
		Q = 0
		R = L
		S = L
		goto q
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	O = az
	P = aA
r:
	Q = 1
	R = O
	S = P
q:
	T = q + 4
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	switch o & 7 {
	default:
	case 1:
		goto s
	case 2, 3, 4:
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	switch aB {
	default:
	case 1:
		goto a
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	U = aF
	V = aE
t:
	if Q == 0 {
		goto a
	}
	ap = 32
	aq = base.I64_extend_i32_u(V)<<(uint(ap)%64) | base.I64_extend_i32_u(U)
	ar = base.I64_extend_i32_u(R)<<(uint(ap)%64) | base.I64_extend_i32_u(S)
	v = ar + aq
	if base.B2i32(aq < 0)^base.B2i32(v < ar) != 0 {
		goto a
	}
	if uint64(v+268435456) < 536870912 {
		goto u
	}
	r = Fn1865(m, 56)
	a = m.M
	if r == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967297
	u = r + 8
b:
	J = q
	aj = w
w:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if ak&7 != 0 {
		goto h
	}
	K = ak + -8
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	al = aR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	if al != 0 {
		goto h
	}
	Fn244(m, b+44)
	a = m.M
h:
	am = aj + -1
	if am != 0 {
		J = J + 4
		aj = am
		goto w
	}
	an = u
x:
	if av != 0 {
		Fn1868(m, q)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 112
	return
a:
	Fn812(m, b+28, q)
	a = m.M
	Fn812(m, b+44, T)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if s != 1 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	W = b + 41
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(b)+21)) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aI)
	if d != 0 {
		Fn1868(m, c)
		a = m.M
	}
z:
	aQ = Fn768(m, b+8)
	a = m.M
	u = aQ
	goto b
o:
	x = 1
	aG = m.G0
	k = aG - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	as = base.I64_extend_i32_u(x) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = as | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = as | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1090388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	N = 0
	au = m.G0
	h = au - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	ao = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ao | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ao | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1090372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G0
	i = ax - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1095456
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	O = n >> 31
	P = n >> 3
	goto r
g:
	aC = m.G0
	j = aC - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1095456
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	U = o >> 3
	V = o >> 31
	goto t
v:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	u = base.I32_wrap_i64(v)<<3 | 1
	goto b
y:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch p {
	default:
	case 1:
		goto A
	case 2:
		goto B
	}
	if s == 0 {
		goto i
	}
C:
	if e == l {
		goto D
	}
	Z = base.B2i32(uint32(l) < uint32(e)) - base.B2i32(uint32(e) < uint32(l))
E:
	switch Z & 255 {
	case 0:
		goto c
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	Fn224(m, b+72, b+100)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if g != 0 {
		Fn1868(m, f)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	if ab != 0 {
		goto G
	}
	ac = 1
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ac)
d:
	ag = Fn768(m, b+8)
	a = m.M
	if w != 0 {
		u = ag
		goto b
	}
	an = ag
	goto x
i:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if uint32(d) <= uint32(g) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	Fn223(m, b+88, b+100, b+60)
	a = m.M
	if g != 0 {
		ah = f
		goto j
	}
k:
	H = 1
	if p == H {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aM != 0 {
		goto K
	}
	ai = 1
L:
	I = ai
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(I)
	aV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	goto z
e:
	if g == 0 {
		goto d
	}
	Fn1868(m, f)
	a = m.M
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	Fn224(m, b+72, b+100)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d != 0 {
		Fn1868(m, c)
		a = m.M
	}
	C = 1
	if p == C {
		goto M
	}
	if ad != 0 {
		goto N
	}
	ae = 1
O:
	D = ad
	E = ae
	F = A
	G = B
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(E)
	goto d
c:
	aL = 0
	aT = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	if d == aL {
		goto e
	}
	Fn1868(m, c)
	a = m.M
	goto e
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	aa = b + 57
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(b)+21)) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aK)
	goto e
B:
	if s == 0 {
		goto C
	}
	goto i
D:
	if e == 0 {
		goto c
	}
	X = -4
	t = e << 2
P:
	y = *(*int32)(unsafe.Add(a, uint32(f+X+t)))
	z = *(*int32)(unsafe.Add(a, uint32(c+X+t)))
	if y != z {
		goto Q
	}
	Y = t + -4
	if Y == 0 {
		goto c
	}
	t = Y
	goto P
Q:
	Z = base.B2i32(uint32(z) < uint32(y)) - base.B2i32(uint32(y) < uint32(z))
	goto E
G:
	ac = s
	goto H
M:
	if uint32(B) < 4 {
		D = 0
		E = C
		F = A
		G = B
		goto m
	}
	Fn1868(m, A)
	a = m.M
	af = 0
	D = af
	E = C
	F = 4
	G = af
	goto m
N:
	ae = p
	goto O
j:
	Fn1868(m, ah)
	a = m.M
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	Fn223(m, b+88, b+100, b+72)
	a = m.M
	if d == 0 {
		goto k
	}
	ah = c
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(aN) < 4 {
		I = H
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1868(m, aO)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 17179869184
	I = H
	goto l
K:
	ai = p
	goto L
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, aD, b, w, R, aE, i, aF, q, o, aG, aH, j, aI, aJ, aK int32
	var S, T, U, V, W, X, p, aL, aM, k, aN, aO, aP, Y, Z, r int32
	var x, aQ, l, c, d, n, e, f, g, t, aa, aR, aS, aT, h, ab int32
	var y, aU, ac, ad, aV, aW, aX, aY, aZ, z, a0, a1, ae, u, A, B int32
	var af, ag, a2, ah, C, D, E, ai, aj, ak, al, am, an, ao, ap, a3 int32
	var a4, aq, F, G, H, I, ar, J, K, L, N, as, s, O, at, au int32
	var P, a5, av, aw, ax int32
	var ay, az, aA, aB, v, aC, a6, a7, a8 int64
	Q = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch w {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(q)))
	switch o & 7 {
	default:
	case 1:
		goto r
	case 2, 3, 4:
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	switch aG {
	default:
	case 1:
		U = 0
		V = Q
		W = Q
		goto s
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	S = aJ
	T = aK
t:
	U = 1
	V = S
	W = T
s:
	X = q + 4
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	switch p & 7 {
	default:
	case 1:
		goto u
	case 2, 3, 4:
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	switch aL {
	default:
	case 1:
		goto c
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Y = aP
	Z = aO
v:
	if U == 0 {
		goto c
	}
	az = 32
	aA = base.I64_extend_i32_u(V)<<(uint(az)%64) | base.I64_extend_i32_u(W)
	aB = base.I64_extend_i32_u(Z)<<(uint(az)%64) | base.I64_extend_i32_u(Y)
	v = aA - aB
	if base.B2i32(aA < aB)^base.B2i32(v < 0) != 0 {
		goto c
	}
	if uint64(v+268435456) < 536870912 {
		goto w
	}
	r = Fn1865(m, 56)
	a = m.M
	if r == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967297
	s = r + 8
a:
	O = q
	at = w
y:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if au&7 != 0 {
		goto i
	}
	P = au + -8
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	av = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	if av != 0 {
		goto i
	}
	Fn244(m, b+32)
	a = m.M
i:
	aw = at + -1
	if aw != 0 {
		O = O + 4
		at = aw
		goto y
	}
	ax = s
z:
	if aF != 0 {
		Fn1868(m, q)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 96
	return
c:
	Fn812(m, b+16, q)
	a = m.M
	Fn812(m, b+32, X)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if t != 1 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aa = b + 29
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aS)
	if d == 0 {
		goto j
	}
	Fn1868(m, c)
	a = m.M
	aT = Fn768(m, b)
	a = m.M
	s = aT
	goto a
q:
	x = 1
	aQ = m.G0
	l = aQ - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	aC = base.I64_extend_i32_u(x) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aC | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aC | base.I64_extend_i32_u(l+12)
	Fn92(m, 1048832, l+16, 1090420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	R = 0
	aE = m.G0
	i = aE - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	ay = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ay | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ay | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1090404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = m.G0
	j = aH - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1095456
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = o >> 31
	T = o >> 3
	goto t
h:
	aM = m.G0
	k = aM - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1095456
	aN = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Y = p >> 3
	Z = p >> 31
	goto v
x:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	s = base.I32_wrap_i64(v)<<3 | 1
	goto a
b:
	as = Fn768(m, b)
	a = m.M
	if w == 0 {
		ax = as
		goto z
	}
	s = as
	goto a
d:
	if g == 0 {
		goto b
	}
	Fn1868(m, f)
	a = m.M
	goto b
k:
	if e == h {
		goto B
	}
	ag = base.B2i32(uint32(h) < uint32(e)) - base.B2i32(uint32(e) < uint32(h))
C:
	switch ag & 255 {
	case 0:
		goto e
	case 1:
		goto D
	default:
	}
	switch n {
	default:
		ao = 2
	case 1:
		goto E
	case 2:
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	Fn224(m, b+60, b+84)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g != 0 {
		Fn1868(m, f)
		a = m.M
	}
	if ap != 0 {
		goto H
	}
	aq = 1
I:
	F = ap
	G = a4
	H = a3
	I = aq
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(I)
	goto b
j:
	a1 = Fn768(m, b)
	a = m.M
	s = a1
	goto a
A:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch n {
	default:
	case 1:
		goto J
	case 2:
		goto K
	}
	if t == 0 {
		goto k
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if uint32(d) <= uint32(g) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	Fn223(m, b+72, b+84, b+48)
	a = m.M
	if g != 0 {
		ab = f
		goto m
	}
n:
	y = 1
	if n == y {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU != 0 {
		goto O
	}
	ac = 1
P:
	z = ac
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(aY) < 4 {
		z = y
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1868(m, aZ)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 17179869184
	z = y
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ad = b + 45
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aW)
	aX = 2 - t
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aX)
	goto d
K:
	if t == 0 {
		goto L
	}
	goto k
m:
	Fn1868(m, ab)
	a = m.M
	goto n
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	Fn223(m, b+72, b+84, b+60)
	a = m.M
	if d == 0 {
		goto n
	}
	ab = c
	goto m
O:
	ac = n
	goto P
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(K)
	goto b
Q:
	if uint32(D) < 4 {
		J = 0
		K = E
		L = C
		N = D
		goto f
	}
	Fn1868(m, C)
	a = m.M
	ar = 0
	J = ar
	K = E
	L = 4
	N = ar
	goto f
F:
	ao = 0
	goto G
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	Fn224(m, b+60, b+84)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g != 0 {
		Fn1868(m, f)
		a = m.M
	}
	al = 4
	am = 1
	if uint32(al) <= uint32(ak) {
		goto R
	}
	F = 0
	G = ak
	H = aj
	I = am
	goto l
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	Fn224(m, b+60, b+84)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d != 0 {
		Fn1868(m, c)
		a = m.M
	}
	E = 1
	if n == E {
		goto Q
	}
	if ah != 0 {
		goto S
	}
	ai = 1
T:
	J = ah
	K = ai
	L = C
	N = D
	goto f
e:
	a2 = 0
	a7 = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	if d == a2 {
		goto d
	}
	Fn1868(m, c)
	a = m.M
	goto d
B:
	if e == 0 {
		goto e
	}
	ae = -4
	u = e << 2
U:
	A = *(*int32)(unsafe.Add(a, uint32(f+ae+u)))
	B = *(*int32)(unsafe.Add(a, uint32(c+ae+u)))
	if A != B {
		goto V
	}
	af = u + -4
	if af == 0 {
		goto e
	}
	u = af
	goto U
V:
	ag = base.B2i32(uint32(B) < uint32(A)) - base.B2i32(uint32(A) < uint32(B))
	goto C
S:
	ai = n
	goto T
R:
	Fn1868(m, aj)
	a = m.M
	an = 0
	F = an
	G = an
	H = al
	I = am
	goto l
H:
	aq = ao
	goto I
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bm, b, A, r, ac, s, t, ad, ae, af, ag, bn, B, C, bo, g int32
	var ah, D, E, bp, ai, aj, bq, br, ak, al, am, bs, an, bt, h, bu int32
	var bv, bw, bx, by, F, bz, l, bA, n, bB, ao, G, bC, o, u, ap int32
	var aq, ar, H, as, bD, at, I, au, J, K, bE, bF, av, bG, bH, v int32
	var w, bI, f, aw, bJ, ax, L, bK, bL, bM, bN, bO, N, ay, p, az int32
	var aA, aB, bP, x, aC, aD, bQ, aE, c, d, aF, bR, bS, bT, bU, bV int32
	var aG, O, bW, aH, bX, aI, bY, bZ, aJ, aK, aL, b0, aM, P, b1, aN int32
	var b2, b3, aO, b4, e, Q, R, b5, aP, y, b6, aQ, aR, b7, aS, b8 int32
	var z, i, S, aT, T, aU, q, b9, aV, ca, aW, aX, U, cb, aY, aZ int32
	var cc, a0, a1, cd, a2, V, a3, a4, W, ce, a5, a6, a7, a8, cf, cg int32
	var a9, ba, bb, ch, bc, j, ci, bd, X, be, bf, Y, cj, bg, bh, Z int32
	var bi, bj, aa, ab int32
	var ck, cl, cm, cn, co, cp, k, cq, bk, bl, cr int64
	bm = m.G0
	b = bm - 160
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = Fn1865(m, 396)
	a = m.M
	if s == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	t = Fn1865(m, 8)
	a = m.M
	if t == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967297
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	if A == ad {
		goto x
	}
	ae = b + 112
	Fn254(m, b+120, r)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == -1 {
		Q = t
		R = af
		goto y
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	Fn616(m, b+24, b+32)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bn != 1 {
		goto g
	}
	B = b + 128
	C = b + 80
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = bo
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	Fn254(m, b+72, b+68)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D != -1 {
		goto A
	}
	if g&7 != 0 {
		goto h
	}
	E = g + -8
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	ai = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	if ai != 0 {
		goto h
	}
	Fn244(m, b+120)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aj == 2 {
		goto B
	}
	if aj != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bq == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	an = br
C:
	Fn1868(m, an)
	a = m.M
c:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = bt
	R = ah
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	aP = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP
	if aP != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if y == -1 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aQ = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aQ
	if aQ != 0 {
		goto d
	}
	Fn1867(m, y)
	a = m.M
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto D
	}
	b8 = m.G0
	z = b8 - 16
	m.G0 = z
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+392))
	if S == 0 {
		goto i
	}
	aT = S
E:
	T = base.I32_ctz(aT)
	aU = i + 8 + T*12
	q = aU + 4
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	switch b9 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	ca = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto b
	}
	Fn251(m, q)
	a = m.M
b:
	if T == 31 {
		goto i
	}
	a1 = int32(-2) << (uint(T) % 32) & S
	if a1 != 0 {
		aT = a1
		goto E
	}
i:
	if i == -1 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a2
	if a2 != 0 {
		goto j
	}
	Fn1867(m, i)
	a = m.M
j:
	m.G0 = z + 16
D:
	V = r
	a3 = A
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a4&7 != 0 {
		goto k
	}
	W = a4 + -8
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	a5 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if a5 != 0 {
		goto k
	}
	Fn244(m, b+120)
	a = m.M
k:
	a6 = a3 + -1
	if a6 != 0 {
		V = V + 4
		a3 = a6
		goto H
	}
	a7 = 1
	if ac != 0 {
		bi = a7
		bj = R
		goto l
	}
	aa = a7
	ab = R
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 160
	return
I:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1868(m, r)
	a = m.M
	aa = bi
	ab = bj
	goto m
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a8 == 2 {
		goto J
	}
	if a8 != 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cf == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc = cg
K:
	Fn1868(m, bc)
	a = m.M
e:
	j = Fn1865(m, 56)
	a = m.M
	if j == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	cr = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cr
	ci = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ci
	bd = j + 8
	X = r
	be = A
L:
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	if bf&7 != 0 {
		goto n
	}
	Y = bf + -8
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	bg = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	if bg != 0 {
		goto n
	}
	Fn244(m, b+120)
	a = m.M
n:
	bh = be + -1
	if bh != 0 {
		X = X + 4
		be = bh
		goto L
	}
	Z = 0
	if ac == Z {
		aa = Z
		ab = bd
		goto m
	}
	bi = Z
	bj = bd
	goto l
v:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aO = 0
	b4 = m.G0
	e = b4 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	bl = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bl | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bl | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cn = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(B))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	h = D
o:
	if h != 2 {
		goto M
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	m.T0[bw].(func(*base.Module, int32, int32))(m, b+16, bu)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = bx
	d = by
a:
	if d != 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn268(m, b+156, b+72)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bS = Fn291(m, ae)
	a = m.M
	Fn664(m, b, bS, bR, aF, c)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	if bT&1 != 0 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU + 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = bV
	goto o
B:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto P
	}
	m.T0[am].(func(*base.Module, int32))(m, ak)
	a = m.M
P:
	bs = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bs == 0 {
		goto c
	}
	an = ak
	goto C
N:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 2 {
		goto Q
	}
	if aI != 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bY == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aM = bZ
R:
	Fn1868(m, aM)
	a = m.M
f:
	if g&7 != 0 {
		goto p
	}
	P = g + -8
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	aN = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	if aN != 0 {
		goto p
	}
	Fn244(m, b+120)
	a = m.M
p:
	Fn616(m, b+8, b+32)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b3&1 != 0 {
		g = b2
		goto z
	}
	goto g
M:
	if h != 1 {
		goto S
	}
	F = 0
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if bz == F {
		goto T
	}
	c = h
	d = F
	goto a
q:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP + -1
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	if x&7 != 0 {
		c = x
		d = 1
		goto a
	}
	aC = 1
	aD = x + -8
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bQ + aC
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		c = x
		d = aC
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aA = 1
	c = base.I32_wrap_i64(k)<<3 | aA
	d = aA
	goto a
V:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	n = bA
W:
	if n == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if n == bB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n + 4
	aB = n
	goto q
T:
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if cq < k {
		c = h
		d = F
		goto a
	}
	bk = k + 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(base.B2i32(bk < k))
	if uint64(k+268435456) < 536870912 {
		goto U
	}
	l = Fn1865(m, 56)
	a = m.M
	if l == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	c = l + 8
	d = 1
	goto a
Y:
	c = p
	d = ao
	goto a
r:
	ao = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G != 0 {
		goto Z
	}
	c = G
	d = ao
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto r
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	o = G
	u = bC
aa:
	ap = o << 3
	aq = u + ap
	ar = aq + -4
	H = *(*int32)(unsafe.Add(a, uint32(ar)))
	if H == 0 {
		goto ab
	}
	as = base.I32_ctz(H)
	*(*int32)(unsafe.Add(a, uint32(ar))) = H & base.I32_rotl(int32(-2), as)
	bD = *(*int32)(unsafe.Add(a, uint32(aq+-8)))
	at = bD + as*12
	I = at + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 2 {
		goto ac
	}
	switch au {
	default:
		aB = I
		goto q
	case 1:
		goto ad
	}
ae:
	goto Y
s:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	if p != 0 {
		o = p
		u = az
		goto aa
	}
	goto ae
ac:
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	bG = *(*int32)(unsafe.Add(a, uint32(av)+392))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if o != bH {
		N = u
		goto t
	}
	v = 4
	w = b + 120 | v
	bI = m.G0
	f = bI - 16
	m.G0 = f
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ax = aw << 1
	if uint32(v) < uint32(ax) {
		goto af
	}
	L = v
ag:
	Fn433(m, f+v, aw, bJ, L, 4, 8)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bK != 1 {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, bL, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	bE = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K + bF<<2
	n = K
	goto W
ab:
	p = o + -1
	az = u
	goto s
t:
	ay = N + ap
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(ay))) = av + 8
	p = o + 1
	az = N
	goto s
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	N = bO
	goto t
af:
	L = ax
	goto ag
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bN
	m.G0 = f + 16
	goto ai
O:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aG&7 != 0 {
		goto u
	}
	O = aG + -8
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	aH = bW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if aH != 0 {
		goto u
	}
	Fn244(m, b+72)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = bX
	goto o
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 0 {
		goto aj
	}
	m.T0[aL].(func(*base.Module, int32))(m, aJ)
	a = m.M
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if b0 == 0 {
		goto f
	}
	aM = aJ
	goto R
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	cc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto b
	}
	Fn294(m, q)
	a = m.M
	goto b
F:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if aX&7 != 0 {
		goto b
	}
	U = aX + -8
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	aY = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aY
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	if aY != 0 {
		goto b
	}
	Fn244(m, z+12)
	a = m.M
	goto b
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb == 0 {
		goto ak
	}
	m.T0[bb].(func(*base.Module, int32))(m, a9)
	a = m.M
ak:
	ch = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if ch == 0 {
		goto e
	}
	bc = a9
	goto K
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, cv, b, J, w, x, cw, cx, j, cy, aB, cz, k, aC, cA, cB int32
	var K, cC, aD, c, d, L, cD, aE, D, E, q, V, aF, cE, cF, cG int32
	var cH, N, cI, aG, aH, aI, W, X, Y, Z, aJ, aK, cJ, O, cK, cL int32
	var cM, cN, cO, aL, cP, cQ, cR, aM, cS, aN, aa, cT, aO, ab, cU, aP int32
	var aQ, aR, aS, aT, aU, aV, P, aW, aX, aY, aZ, y, cV, ac, e, h int32
	var a0, z, A, r, a1, a2, s, cW, a3, cX, a4, cY, a5, a6, ad, ae int32
	var af, a7, cZ, t, a8, a9, c0, ba, u, c1, c2, bb, bc, i, c3, Q int32
	var ag, c4, bd, c5, c6, c7, c8, c9, da, db, be, dc, bf, dd, de, ah int32
	var df, ai, bg, bh, aj, dg, bi, bj, dh, bk, di, R, v, bl, ak, al int32
	var bm, bn, am, dj, bo, bp, dk, bq, dl, br, dm, bs, l, dn, bt, do int32
	var dp, bu, dq, bv, an, f, S, T, bw, bx, dr, ao, ap, ds, dt, by int32
	var bz, bA, du, bB, bC, dv, bD, bE, dw, bF, bG, dx, bH, bI, dy, bJ int32
	var dz, bK, aq, B, bL, dA, bM, bN, dB, bO, bP, dC, bQ, bR, dD, bS int32
	var bT, dE, bU, ar, bV, bW, as, dF, bX, bY, bZ, dG, at, au, av, dH int32
	var dI, dJ, n, dK, dL, U, dM, o, dN, b0, dO, dP, b1, b2, b3, b4 int32
	var b5, dQ, b6, b7, b8, dR, b9, ca, dS, p, F, G, H, dT, g, dU int32
	var dV, C, cb, dW, cc, cd, dX, ce, cf, dY, cg, ch, dZ, ci, cj, d0 int32
	var ck, cl, aw, cm, cn, ax, d1, co, cp, ay, cq, cr, az, aA int32
	var cs, ct, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, cu, ee int64
	var ef, eg, eh, ei, ej int64
	I = 0
	cv = m.G0
	b = cv - 192
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(J) < 2 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x&7 != 0 {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	if cw == 8 {
		goto A
	}
z:
	cx = m.G0
	j = cx - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1094992
	cy = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K&7 != 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	if int32(1)<<(uint(cC)%32)&144 == 0 {
		goto j
	}
	aD = 8
	c = b + aD
	d = K + aD
	L = 0
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	switch cD {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = d
	aI = K + 20
	W = cH
D:
	aR = aH
	aS = L
	aT = aI
	aU = 0
	aV = W
	P = W
	aW = L
	aX = L
	aY = L
E:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	aZ = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(y) < uint32(cV) {
		goto F
	}
	F = aZ
	G = 0
	H = I
c:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dT
	ee = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eg
	g = Fn1865(m, 56)
	a = m.M
	if g == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	eh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = ej
	dU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dV == 0 {
		goto k
	}
	C = b + 8
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	dW = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = dW + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if cc != 0 {
		goto H
	}
	Fn245(m, C)
	a = m.M
H:
	cd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = dX + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if ce != 0 {
		goto I
	}
	Fn245(m, b+12)
	a = m.M
I:
	cf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = dY + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	if cg != 0 {
		goto J
	}
	Fn338(m, b+16)
	a = m.M
J:
	ch = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	if ci != 0 {
		goto K
	}
	Fn245(m, b+20)
	a = m.M
K:
	cj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	if ck != 0 {
		goto k
	}
	Fn245(m, b+24)
	a = m.M
k:
	cl = g + 8
	aw = w
	cm = J
L:
	cn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cn&7 != 0 {
		goto l
	}
	ax = cn + -8
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	co = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if co != 0 {
		goto l
	}
	Fn244(m, b+8)
	a = m.M
l:
	cp = cm + -1
	if cp != 0 {
		aw = aw + 4
		cm = cp
		goto L
	}
	ay = 0
	if aC == ay {
		az = ay
		aA = cl
		goto m
	}
	cq = ay
	cr = cl
M:
	Fn1868(m, w)
	a = m.M
	az = cq
	aA = cr
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = b + 192
	return
y:
	aB = 1
	cz = m.G0
	k = cz - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aB
	cs = base.I64_extend_i32_u(aB) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cs | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cs | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1090992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7&7 != 0 {
		goto N
	}
	b8 = b7 + -8
	dR = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = dR + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	if b9 == 0 {
		goto e
	}
N:
	ca = 0
	dS = m.G0
	p = dS - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ca
	cu = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cu | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cu | base.I64_extend_i32_u(p+12)
	Fn92(m, 1048832, p+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = dQ + y<<2
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3 + 1
	F = b2
	G = b4
	H = b5
	goto c
P:
	if ac == 0 {
		goto Q
	}
	b0 = Fn411(m, b+8, y)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dO + 1
	if b0 != 0 {
		b6 = b0
		goto n
	}
	F = aZ
	G = 0
	H = I
	goto c
R:
	dM = m.G0
	o = dM - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1095548
	dN = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(dN)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dL = m.G0
	U = dL - 16
	m.G0 = U
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(U+15)
	Fn92(m, 1050220, U, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+104)
	dJ = m.G0
	n = dJ - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1048681
	dK = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(dK)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cK = *(*int32)(unsafe.Add(a, uint32(D)+264))
	cL = *(*int32)(unsafe.Add(a, uint32(D)+268))
	cM = *(*int32)(unsafe.Add(a, uint32(E)+264))
	cN = *(*int32)(unsafe.Add(a, uint32(E)+268))
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	aL = cO + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL == 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	aM = cR + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM == 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = cS + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	aO = cT + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO
	if aO == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	aP = cU + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP
	if aP == 0 {
		goto a
	}
	aQ = cL - cK + (cN - cM)
	aR = ab
	aS = O + aQ
	aT = D
	aU = E
	aV = q
	P = cQ
	aW = aa
	aX = aQ
	aY = cP
	goto E
T:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+264))
	Z = 2
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+268))
	if aJ == Y {
		goto U
	}
	aK = X + Y<<(uint(Z)%32) + aJ<<(uint(Z)%32) + (Y^-1)<<(uint(Z)%32) + 8
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = cJ
	goto d
B:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+268))
	aG = *(*int32)(unsafe.Add(a, uint32(N)+264))
	aH = N
	aI = N + aG<<2 + 8
	W = cI - aG
	goto D
C:
	aE = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch V - base.B2i32(V != aE) {
	default:
	case 1:
		goto W
	case 2:
		O = aE
		goto d
	}
	if V&1 != 0 {
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	O = cG
	goto d
W:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aF)+268))
	cF = *(*int32)(unsafe.Add(a, uint32(aF)+264))
	O = cE - cF
	goto d
U:
	aK = 1092152
	goto V
F:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cA == 0 {
		goto P
	}
	e = b + 136 | 4
	h = b + 148
	a0 = 0
	z = a0
	A = y
	r = a0
	a1 = ac
	a2 = ac
	s = I
X:
	if a2 != 0 {
		goto Y
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(cW) <= uint32(A) {
		b2 = z
		b3 = A
		b4 = r
		b5 = s
		goto o
	}
	a3 = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	cX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = cX + A<<2
	ae = a3
	af = a1
	a7 = 0
Z:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(h))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = d4
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	a8 = t & 7
	if a8 != 0 {
		goto aa
	}
	a9 = t + -8
	c0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba == 0 {
		goto e
	}
aa:
	u = *(*int32)(unsafe.Add(a, uint32(cB)))
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if c1 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = -1
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bb = 16
	bc = u + bb
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	c3 = m.G0
	Q = c3 - bb
	m.G0 = Q
	if c2 != 0 {
		goto ab
	}
	if i&7 != 0 {
		goto f
	}
	ag = i + -8
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bd = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ag
	if bd != 0 {
		goto f
	}
	Fn244(m, Q+12)
	a = m.M
f:
	m.G0 = Q + 16
	*(*int32)(unsafe.Add(a, uint32(bc))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(u)+8))
	be = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = db + be
	dc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	de = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	m.T0[de].(func(*base.Module, int32, int32, int32))(m, b, dc+(dd+-1)&-8+8, l1)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	df = *(*int32)(unsafe.Add(a, uint32(b)))
	if df != be {
		goto ac
	}
	switch z {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	du = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = du + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	if bB != 0 {
		goto af
	}
	Fn245(m, e)
	a = m.M
af:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bD != 0 {
		goto ag
	}
	Fn245(m, e+4)
	a = m.M
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if bF != 0 {
		goto ah
	}
	Fn338(m, e+8)
	a = m.M
ah:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = dx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	if bH != 0 {
		goto ai
	}
	Fn245(m, e+12)
	a = m.M
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dy + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto b
	}
	Fn245(m, e+16)
	a = m.M
b:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bK = dz
	aq = ah
aj:
	if bK == 0 {
		goto p
	}
	B = b + 8
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM != 0 {
		goto ak
	}
	Fn245(m, B)
	a = m.M
ak:
	bN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bO != 0 {
		goto al
	}
	Fn245(m, b+12)
	a = m.M
al:
	bP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		goto am
	}
	Fn338(m, b+16)
	a = m.M
am:
	bR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		goto an
	}
	Fn245(m, b+20)
	a = m.M
an:
	bT = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto p
	}
	Fn245(m, b+24)
	a = m.M
p:
	ar = w
	bV = J
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bW&7 != 0 {
		goto q
	}
	as = bW + -8
	dF = *(*int32)(unsafe.Add(a, uint32(as)))
	bX = dF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	if bX != 0 {
		goto q
	}
	Fn244(m, b+8)
	a = m.M
q:
	bY = bV + -1
	if bY != 0 {
		ar = ar + 4
		bV = bY
		goto ao
	}
	bZ = 1
	if aC != 0 {
		cq = bZ
		cr = aq
		goto M
	}
	az = bZ
	aA = aq
	goto m
Y:
	a4 = Fn411(m, b+8, A)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = cY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	if a4 == 0 {
		F = z
		G = r
		H = s
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = a4
	ae = a5
	af = a6
	a7 = a6
	goto Z
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c5 == 0 {
		goto ap
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1867(m, c6)
	a = m.M
ap:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if c7 == 0 {
		goto aq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn1867(m, c8)
	a = m.M
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if c9 == 0 {
		goto ar
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Fn1867(m, da)
	a = m.M
ar:
	Fn1867(m, i)
	a = m.M
	goto f
r:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	eb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ed
	dI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(ae) < uint32(dI) {
		z = at
		A = ae
		r = au
		a1 = af
		a2 = a7
		s = av
		goto X
	}
	F = at
	G = au
	H = av
	goto c
as:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	at = bz
	au = dG
	av = by
	goto r
ac:
	if ah&7 != 2 {
		goto R
	}
	if 7 < uint32(ah) {
		goto at
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dl
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d7
	at = z
	au = r
	av = s
	goto r
ae:
	dh = *(*int32)(unsafe.Add(a, uint32(s)))
	bk = dh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto b
	}
	di = m.G0
	R = di - 16
	m.G0 = R
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+268))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+264))
	if bl == ak {
		goto au
	}
	al = v + ak<<2 + 8
	bm = bl - ak
av:
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	if bn&7 != 0 {
		goto s
	}
	am = bn + -8
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	bo = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bo
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = am
	if bo != 0 {
		goto s
	}
	Fn244(m, R+12)
	a = m.M
s:
	bp = bm + -1
	if bp != 0 {
		al = al + 4
		bm = bp
		goto av
	}
au:
	if v == -1 {
		goto t
	}
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bq = dk + -1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bq
	if bq != 0 {
		goto t
	}
	Fn1867(m, v)
	a = m.M
t:
	m.G0 = R + 16
	goto b
ad:
	if r == 0 {
		goto b
	}
	ai = h
	bg = r
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bh&7 != 0 {
		goto u
	}
	aj = bh + -8
	dg = *(*int32)(unsafe.Add(a, uint32(aj)))
	bi = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aj
	if bi != 0 {
		goto u
	}
	Fn244(m, b+188)
	a = m.M
u:
	bj = bg + -1
	if bj != 0 {
		ai = ai + 4
		bg = bj
		goto aw
	}
	goto b
at:
	if a8 != 0 {
		goto ax
	}
	br = t + -8
	dm = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dm + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	if bs == 0 {
		goto e
	}
ax:
	l = b + 136
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	switch dn {
	default:
	case 1:
		goto ay
	case 2:
		goto v
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bu) <= 5 {
		an = bu
		goto w
	}
az:
	Fn748(m, l)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	switch dq {
	default:
	case 1:
		goto g
	case 2:
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bv) < 6 {
		an = bv
		goto w
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d8 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ea
	dt = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dt
	by = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bz != -1 {
		goto as
	}
	bK = af
	aq = by
	goto aj
i:
	*(*int32)(unsafe.Add(a, uint32(f+ap<<2))) = t
	ds = *(*int32)(unsafe.Add(a, uint32(f)+260))
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = ds + 1
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = ao
	ap = ao
	goto i
aA:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn749(m, b+140, t)
	a = m.M
	goto h
g:
	f = Fn746(m, b+140)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)+260))
	T = *(*int32)(unsafe.Add(a, uint32(f)+256))
	if T != 0 {
		goto aB
	}
	if S == 64 {
		goto aA
	}
aB:
	if T == S {
		goto aC
	}
	if S != 64 {
		ap = S
		goto i
	}
	if T == 64 {
		ao = 0
		goto x
	}
	bw = T << 2
	bx = 256 - bw
	if bx == 0 {
		goto aD
	}
	base.MemoryCopy(m, f, f+bw, bx)
aD:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+256))
	ao = 64 - dr
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = an + 1
	*(*int32)(unsafe.Add(a, uint32(l+an<<2)+12)) = t
	goto h
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	do = *(*int32)(unsafe.Add(a, uint32(bt)+264))
	if do != 0 {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bt)+268))
	if dp != 64 {
		goto g
	}
	goto az
aC:
	*(*int64)(unsafe.Add(a, uint32(f)+256)) = 0
	ap = 0
	goto i
Q:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(y) < uint32(dP) {
		goto O
	}
	b1 = 0
	b2 = b1
	b3 = y
	b4 = b1
	b5 = I
	goto o
}
func Fn932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, d, al, am, G, h, H, l, an, ao, n, ap, aq, e, o int32
	var I, ar, p, J, as, q, at, r, K, au, s, av, t, aw, u, i int32
	var ax, f, v, L, ay, w, N, az, x, aA, y, O, aB, z, aC, A int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, B, g, P, j, aL, aM, k, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, Q, aV, R, S, aW, T, aX, aY, U int32
	var aZ, a0, V, a1, a2, W, a3, a4, X, a5, a6, Y, Z, a7, a8, aa int32
	var a9, ba, bb, bc, ab, bd, be, ac, ad, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, ae, bp, bq, br, c int32
	var bs, af, bt, C, ag, bu, D, ah, bv, bw, E, ai, bx, F, aj, by int64
	var bz, bA, bB, bC int64
	ak = m.G0
	b = ak - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d & 7 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	switch al {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	}
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	af = bs
y:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	G = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(H)+12))
	an = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, h, 1093756, 3)
	a = m.M
	if an != 0 {
		c = G
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ao&128 != 0 {
		goto z
	}
	n = 1
	ap = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, h, 1069010, n)
	a = m.M
	if ap != 0 {
		c = n
		goto a
	}
	aq = m.G0
	e = aq - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(b+28)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I&33554432 != 0 {
		goto A
	}
	if I&67108864 != 0 {
		goto B
	}
	ar = Fn163(m, o, l1)
	a = m.M
	t = ar
c:
	m.G0 = e + 16
	if t == 0 {
		goto d
	}
	c = n
a:
	m.G0 = b + 64
	return c
b:
	br = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 1069009, 1)
	a = m.M
	c = br
	goto a
e:
	bq = Fn103(m, b+36, 1069007, 2)
	a = m.M
	if bq != 0 {
		c = 1
		goto a
	}
	goto b
l:
	bo = 16
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bo)
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + ae
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b | ae
	bp = Fn113(m, l1, 1086088, 6, b+48, 1099360)
	a = m.M
	c = bp
	goto a
k:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, bk, 1099349, 11)
	a = m.M
	c = bn
	goto a
j:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, bg, 1099338, 11)
	a = m.M
	c = bj
	goto a
x:
	be = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(be)
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + ac
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + ad
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + ac
	bf = Fn114(m, l1, 1099332, 6, b|ad, 1082784, b+48, 1099248)
	a = m.M
	c = bf
	goto a
w:
	bc = 12
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bc)
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + ab
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b | ab
	bd = Fn113(m, l1, 1099324, 8, b+48, 1099248)
	a = m.M
	c = bd
	goto a
v:
	ba = 11
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ba)
	bC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b | 4
	bb = Fn113(m, l1, 1099312, 12, b+48, 1099296)
	a = m.M
	c = bb
	goto a
u:
	a8 = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a8)
	bA = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 16
	aa = 8
	a9 = Fn114(m, l1, 1099288, aa, b+aa, 1099272, b+48, 1099092)
	a = m.M
	c = a9
	goto a
t:
	a6 = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a6)
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + Y
	Z = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + Z
	a7 = Fn114(m, l1, 1099264, 7, b|Y, 1082816, b+48, 1099248)
	a = m.M
	c = a7
	goto a
s:
	a4 = 8
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a4)
	X = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + X
	bz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 12
	a5 = Fn114(m, l1, 1099240, 6, b|X, 1099208, b+48, 1099224)
	a = m.M
	c = a5
	goto a
r:
	a2 = 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + 8
	W = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b | W
	a3 = Fn113(m, l1, 1097064, W, b+48, 1099144)
	a = m.M
	c = a3
	goto a
q:
	a0 = 6
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a0)
	V = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b | V
	a1 = Fn113(m, l1, 1097068, 3, b+48, 1099192)
	a = m.M
	c = a1
	goto a
p:
	aY = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
	U = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + U
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b | U
	aZ = Fn113(m, l1, 1099184, 6, b+48, 1099168)
	a = m.M
	c = aZ
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + 8
	T = 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b | T
	aX = Fn113(m, l1, 1099160, 5, b+48, 1099144)
	a = m.M
	c = aX
	goto a
n:
	R = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	S = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b | S
	aW = Fn113(m, l1, 1086136, R, b+48, 1099128)
	a = m.M
	c = aW
	goto a
m:
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aU)
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + Q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b | Q
	aV = Fn113(m, l1, 1099124, 3, b+48, 1099108)
	a = m.M
	c = aV
	goto a
i:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(base.B2i32(7 < uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aL = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 1097204, 4)
	a = m.M
	if aL != 0 {
		c = B
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aM&128 != 0 {
		goto C
	}
	k = 1
	aN = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 1069010, k)
	a = m.M
	if aN != 0 {
		c = k
		goto a
	}
	if uint32(d) < 8 {
		goto D
	}
	aO = Fn117(m, l1, 1074423, 4)
	a = m.M
	if aO == 0 {
		goto b
	}
	c = k
	goto a
h:
	af = base.I64_extend_i32_s(d >> 3)
	goto y
d:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, 1069009, 1)
	a = m.M
	c = aK
	goto a
z:
	aw = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, h, 1069011, 2)
	a = m.M
	if aw != 0 {
		c = G
		goto a
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1069424
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 35
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 36
	i = b + 48
	ax = m.G0
	f = ax - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(b+28)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if L&33554432 != 0 {
		goto E
	}
	if L&67108864 != 0 {
		goto F
	}
	ay = Fn163(m, v, i)
	a = m.M
	A = ay
f:
	m.G0 = f + 16
	if A != 0 {
		c = u
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, aD, 1069007, 2)
	a = m.M
	if aG != 0 {
		c = u
		goto a
	}
	goto d
B:
	bu = *(*int64)(unsafe.Add(a, uint32(o)))
	r = 0
	D = bu
G:
	K = 15
	au = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(D)&K)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(e+r+K))) = uint8(au)
	s = r + -1
	ah = int64(uint64(D) >> 4)
	if ah != 0 {
		r = s
		D = ah
		goto G
	}
	av = Fn109(m, l1, 1, 1074381, 2, e+s+16, 0-s)
	a = m.M
	t = av
	goto c
A:
	bt = *(*int64)(unsafe.Add(a, uint32(o)))
	p = 0
	C = bt
H:
	J = 15
	as = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(C)&J)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e+p+J))) = uint8(as)
	q = p + -1
	ag = int64(uint64(C) >> 4)
	if ag != 0 {
		p = q
		C = ag
		goto H
	}
	at = Fn109(m, l1, 1, 1074381, 2, e+q+16, 0-q)
	a = m.M
	t = at
	goto c
F:
	bx = *(*int64)(unsafe.Add(a, uint32(v)))
	y = 0
	F = bx
I:
	O = 15
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)&O)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(f+y+O))) = uint8(aB)
	z = y + -1
	aj = int64(uint64(F) >> 4)
	if aj != 0 {
		y = z
		F = aj
		goto I
	}
	aC = Fn109(m, i, 1, 1074381, 2, f+z+16, 0-z)
	a = m.M
	A = aC
	goto f
E:
	bw = *(*int64)(unsafe.Add(a, uint32(v)))
	w = 0
	E = bw
J:
	N = 15
	az = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&N)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f+w+N))) = uint8(az)
	x = w + -1
	ai = int64(uint64(E) >> 4)
	if ai != 0 {
		w = x
		E = ai
		goto J
	}
	aA = Fn109(m, i, 1, 1074381, 2, f+x+16, 0-x)
	a = m.M
	A = aA
	goto f
D:
	aT = Fn117(m, l1, 1074418, 5)
	a = m.M
	if aT != 0 {
		c = k
		goto a
	}
	goto b
C:
	aP = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 1069011, 2)
	a = m.M
	if aP != 0 {
		c = B
		goto a
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1069424
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 36
	if uint32(d) < 8 {
		goto K
	}
	aR = Fn117(m, b+48, 1074423, 4)
	a = m.M
	if aR == 0 {
		goto e
	}
g:
	c = 1
	goto a
K:
	aS = Fn117(m, b+48, 1074418, 5)
	a = m.M
	if aS == 0 {
		goto e
	}
	goto g
	goto g
}
func Fn939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, b, U, k, V, W, X, Y, Z, aa, ab, r, s, t, d, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, u, al, am, an, ao, ap, v, aq int32
	var ar, w, x, y, e, as, at, au, av, aw, ax, ay, az, aA, aB, l int32
	var aC, aD, aE, aF, aG, aH, z, A, B, f, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, C, aR, D, aS, aT, aU, aV, aW, aX, E, F, G, g int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, H, a8, a9, ba, bb, bc int32
	var n, bd, be, I, J, K, h, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var o, bo, bp, bq, br, bs, L, bt, bu, bv, N, O, P, i, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, p, bF, bG, bH, bI, bJ, bK, q, bL int32
	var bM, Q, R, S, j, bN, bO, bP, bQ, bR, bS, bT, bU, bV, c int32
	T = m.G0
	b = T - 16
	m.G0 = b
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch U {
	default:
		k = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + k
		V = *(*int32)(unsafe.Add(a, uint32(l1)))
		W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		X = *(*int32)(unsafe.Add(a, uint32(W)+12))
		Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 1098784, 9)
		a = m.M
		Z = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(Z)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(Y)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		aa = Fn102(m, b+8, 1084510, 2, l0+16, 1098768)
		a = m.M
		ab = Fn102(m, aa, 1084512, k, b+k, 1082816)
		a = m.M
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		t = r | s
		if r != 1 {
			c = t
		} else {
			if s&1 != 0 {
				c = t
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(ab)))
				ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
				if ac&128 != 0 {
					ah = *(*int32)(unsafe.Add(a, uint32(d)))
					ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
					aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
					ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 1068996, 1)
					a = m.M
					c = ak
				} else {
					ad = *(*int32)(unsafe.Add(a, uint32(d)))
					ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
					af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
					ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 1069373, 2)
					a = m.M
					c = ag
				}
			}
		}
	case 1:
		u = 1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + u
		al = *(*int32)(unsafe.Add(a, uint32(l1)))
		am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		an = *(*int32)(unsafe.Add(a, uint32(am)+12))
		ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 1098812, 9)
		a = m.M
		ap = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ap)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ao)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		v = 8
		aq = Fn102(m, b+v, 1084510, 2, l0+v, 1098768)
		a = m.M
		ar = Fn102(m, aq, 1084421, 5, b+4, 1098796)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		y = w | x
		if w != u {
			c = y
		} else {
			if x&1 != 0 {
				c = y
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(ar)))
				as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
				if as&128 != 0 {
					ax = *(*int32)(unsafe.Add(a, uint32(e)))
					ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
					az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
					aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 1068996, 1)
					a = m.M
					c = aA
				} else {
					at = *(*int32)(unsafe.Add(a, uint32(e)))
					au = *(*int32)(unsafe.Add(a, uint32(e)+4))
					av = *(*int32)(unsafe.Add(a, uint32(au)+12))
					aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 1069373, 2)
					a = m.M
					c = aw
				}
			}
		}
	case 2:
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 16
		aB = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = 8
		aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 1098840, l)
		a = m.M
		aF = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aF)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aE)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		aG = Fn102(m, b+l, 1084510, 2, l0+l, 1098768)
		a = m.M
		aH = Fn102(m, aG, 1084421, 5, b+4, 1098824)
		a = m.M
		z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		B = z | A
		if z != 1 {
			c = B
		} else {
			if A&1 != 0 {
				c = B
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(aH)))
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
				if aI&128 != 0 {
					aN = *(*int32)(unsafe.Add(a, uint32(f)))
					aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
					aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
					aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aN, 1068996, 1)
					a = m.M
					c = aQ
				} else {
					aJ = *(*int32)(unsafe.Add(a, uint32(f)))
					aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
					aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
					aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, 1069373, 2)
					a = m.M
					c = aM
				}
			}
		}
	case 3:
		C = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + C
		aR = *(*int32)(unsafe.Add(a, uint32(l1)))
		D = 8
		aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, aR, 1098848, D)
		a = m.M
		aV = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aV)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aU)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		aW = Fn102(m, b+D, 1084510, 2, l0+16, 1098768)
		a = m.M
		aX = Fn102(m, aW, 1084421, 5, b+C, 1082816)
		a = m.M
		E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		G = E | F
		if E != 1 {
			c = G
		} else {
			if F&1 != 0 {
				c = G
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(aX)))
				aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
				if aY&128 != 0 {
					a3 = *(*int32)(unsafe.Add(a, uint32(g)))
					a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
					a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
					a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, 1068996, 1)
					a = m.M
					c = a6
				} else {
					aZ = *(*int32)(unsafe.Add(a, uint32(g)))
					a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
					a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
					a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, aZ, 1069373, 2)
					a = m.M
					c = a2
				}
			}
		}
	case 4:
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 16
		a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
		H = 8
		a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
		ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, a7, 1098888, H)
		a = m.M
		bb = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bb)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ba)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		bc = Fn102(m, b+H, 1084510, 2, l0+32, 1098768)
		a = m.M
		n = 4
		bd = Fn102(m, bc, 1086900, 6, l0+n, 1098856)
		a = m.M
		be = Fn102(m, bd, 1086906, n, b+n, 1098872)
		a = m.M
		I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		K = I | J
		if I != 1 {
			c = K
		} else {
			if J&1 != 0 {
				c = K
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(be)))
				bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
				if bf&128 != 0 {
					bk = *(*int32)(unsafe.Add(a, uint32(h)))
					bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
					bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
					bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, bk, 1068996, 1)
					a = m.M
					c = bn
				} else {
					bg = *(*int32)(unsafe.Add(a, uint32(h)))
					bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
					bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
					bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, bg, 1069373, 2)
					a = m.M
					c = bj
				}
			}
		}
	case 5:
		o = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + o
		bo = *(*int32)(unsafe.Add(a, uint32(l1)))
		bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
		br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, bo, 1098928, 11)
		a = m.M
		bs = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bs)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(br)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		L = 8
		bt = Fn102(m, b+L, 1084510, 2, l0+24, 1098768)
		a = m.M
		bu = Fn102(m, bt, 1087728, 6, l0+L, 1098896)
		a = m.M
		bv = Fn102(m, bu, 1084525, o, b+o, 1098912)
		a = m.M
		N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		P = N | O
		if N != 1 {
			c = P
		} else {
			if O&1 != 0 {
				c = P
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(bv)))
				bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
				if bw&128 != 0 {
					bB = *(*int32)(unsafe.Add(a, uint32(i)))
					bC = *(*int32)(unsafe.Add(a, uint32(i)+4))
					bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
					bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, bB, 1068996, 1)
					a = m.M
					c = bE
				} else {
					bx = *(*int32)(unsafe.Add(a, uint32(i)))
					by = *(*int32)(unsafe.Add(a, uint32(i)+4))
					bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
					bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, bx, 1069373, 2)
					a = m.M
					c = bA
				}
			}
		}
	case 6:
		p = 8
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + p
		bF = *(*int32)(unsafe.Add(a, uint32(l1)))
		bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
		bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, bF, 1098956, p)
		a = m.M
		bJ = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bJ)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bI)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		bK = Fn102(m, b+p, 1084510, 2, l0+16, 1098768)
		a = m.M
		q = 4
		bL = Fn102(m, bK, 1087796, 5, l0+q, 1098940)
		a = m.M
		bM = Fn102(m, bL, 1084525, q, b+q, 1098912)
		a = m.M
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		S = Q | R
		if Q != 1 {
			c = S
		} else {
			if R&1 != 0 {
				c = S
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(bM)))
				bN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
				if bN&128 != 0 {
					bS = *(*int32)(unsafe.Add(a, uint32(j)))
					bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
					bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
					bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, bS, 1068996, 1)
					a = m.M
					c = bV
				} else {
					bO = *(*int32)(unsafe.Add(a, uint32(j)))
					bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
					bQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
					bR = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, bO, 1069373, 2)
					a = m.M
					c = bR
				}
			}
		}
	}
	m.G0 = b + 16
	return c & 1
}
func Fn949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, b, d, P, Q, g, R, w, as, at, x, au, av, aw, y, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, S, T, h, U, z, aG, aH, A int32
	var aI, V, aJ, W, i, j, aK, aL, B, C, X, Y, aM, k, l, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, Z, n, aa, D, aW, aX, E, aY int32
	var ab, aZ, ac, o, e, ad, a0, a1, F, G, ae, a2, p, f, af, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, ag, q, ah, H, bc, bd, I, be int32
	var bf, bg, J, bh, bi, bj, bk, bl, bm, bn, bo, bp, ai, r, aj, K int32
	var bq, br, L, bs, ak, bt, al, s, t, am, bu, bv, N, O, an, ao int32
	var bw, u, v, ap, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, c int32
	var aq, bS, bT, bU, bV, bW int64
	ar = m.G0
	b = ar - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int64)(unsafe.Add(a, uint32(d)))
	if 1 < uint64(aq) {
		goto g
	}
	P = 0
h:
	switch P {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Q = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(R)+12))
	as = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, g, 1098587, 10)
	a = m.M
	if as != 0 {
		c = Q
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if at&128 != 0 {
		goto p
	}
	x = 1
	au = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, g, 1069010, x)
	a = m.M
	if au != 0 {
		c = x
		goto a
	}
	av = Fn950(m, b+12, l1)
	a = m.M
	if av == 0 {
		goto c
	}
	c = x
a:
	m.G0 = b + 48
	return c
o:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, bO, 1098621, 11)
	a = m.M
	c = bR
	goto a
n:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, bK, 1098608, 13)
	a = m.M
	c = bN
	goto a
m:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, bG, 1098597, 11)
	a = m.M
	c = bJ
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 8
	ai = 1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bq = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, r, 1084653, 10)
	a = m.M
	if bq != 0 {
		c = ai
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if br&128 != 0 {
		goto q
	}
	L = 1
	bs = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, r, 1069010, L)
	a = m.M
	if bs != 0 {
		c = L
		goto a
	}
	ak = 12
	bt = m.G0
	al = 16
	s = bt - al
	m.G0 = s
	t = *(*int32)(unsafe.Add(a, uint32(b+ak)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t + 32
	am = 10
	bu = Fn115(m, l1, 1084653, am, 1084510, 2, t+24, 1098768, 1084512, 4, t+44, 1098856, 1100000, 13, t, 1099952, 1084541, am, s+ak, 1100092)
	a = m.M
	m.G0 = s + al
	if bu == 0 {
		goto b
	}
	c = L
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 8
	ag = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bc = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, 1084641, 12)
	a = m.M
	if bc != 0 {
		c = ag
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bd&128 != 0 {
		goto r
	}
	I = 1
	be = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, 1069010, I)
	a = m.M
	if be != 0 {
		c = I
		goto a
	}
	bf = Fn948(m, b+12, l1)
	a = m.M
	if bf == 0 {
		goto d
	}
	c = I
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 8
	Z = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aW = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, n, 1084620, 11)
	a = m.M
	if aW != 0 {
		c = Z
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aX&128 != 0 {
		goto s
	}
	E = 1
	aY = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, n, 1069010, E)
	a = m.M
	if aY != 0 {
		c = E
		goto a
	}
	ab = 12
	aZ = m.G0
	ac = 16
	o = aZ - ac
	m.G0 = o
	e = *(*int32)(unsafe.Add(a, uint32(b+ab)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e + 72
	ad = 10
	a0 = Fn116(m, l1, 1084620, 11, 1084510, 2, e+64, 1098768, 1084512, 4, e+84, 1098856, 1084631, ad, e+24, 1099936, 1100000, 13, e, 1099952, 1084541, ad, o+ab, 1100092)
	a = m.M
	m.G0 = o + ac
	if a0 == 0 {
		goto e
	}
	c = E
	goto a
i:
	S = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + S
	T = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aG = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, h, 1084612, S)
	a = m.M
	if aG != 0 {
		c = T
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aH&128 != 0 {
		goto t
	}
	A = 1
	aI = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, h, 1069010, A)
	a = m.M
	if aI != 0 {
		c = A
		goto a
	}
	V = 12
	aJ = m.G0
	W = 16
	i = aJ - W
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, uint32(b+V)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j + 32
	aK = Fn115(m, l1, 1084612, 8, 1084510, 2, j+24, 1098768, 1084512, 4, j+44, 1098856, 1100000, 13, j, 1099952, 1084541, 10, i+V, 1100092)
	a = m.M
	m.G0 = i + W
	if aK == 0 {
		goto f
	}
	c = A
	goto a
g:
	P = base.I32_wrap_i64(aq) + -1
	goto h
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, 1069009, 1)
	a = m.M
	c = aF
	goto a
p:
	aw = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, g, 1069011, 2)
	a = m.M
	if aw != 0 {
		c = Q
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	ax = Fn950(m, b+12, b+32)
	a = m.M
	if ax != 0 {
		c = y
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, 1069007, 2)
	a = m.M
	if aB != 0 {
		c = y
		goto a
	}
	goto c
f:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aS, 1069009, 1)
	a = m.M
	c = aV
	goto a
t:
	aL = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, h, 1069011, 2)
	a = m.M
	if aL != 0 {
		c = T
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	C = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + C
	X = 12
	Y = 32
	aM = m.G0
	k = aM - C
	m.G0 = k
	l = *(*int32)(unsafe.Add(a, uint32(b+X)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l + Y
	aN = Fn115(m, b+Y, 1084612, 8, 1084510, 2, l+24, 1098768, 1084512, 4, l+44, 1098856, 1100000, 13, l, 1099952, 1084541, 10, k+X, 1100092)
	a = m.M
	m.G0 = k + C
	if aN != 0 {
		c = B
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, 1069007, 2)
	a = m.M
	if aR != 0 {
		c = B
		goto a
	}
	goto f
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a8, 1069009, 1)
	a = m.M
	c = bb
	goto a
s:
	a1 = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, n, 1069011, 2)
	a = m.M
	if a1 != 0 {
		c = Z
		goto a
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	G = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + G
	ae = 12
	a2 = m.G0
	p = a2 - G
	m.G0 = p
	f = *(*int32)(unsafe.Add(a, uint32(b+ae)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f + 72
	af = 10
	a3 = Fn116(m, b+32, 1084620, 11, 1084510, 2, f+64, 1098768, 1084512, 4, f+84, 1098856, 1084631, af, f+24, 1099936, 1100000, 13, f, 1099952, 1084541, af, p+ae, 1100092)
	a = m.M
	m.G0 = p + G
	if a3 != 0 {
		c = F
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a4, 1069007, 2)
	a = m.M
	if a7 != 0 {
		c = F
		goto a
	}
	goto e
d:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, bm, 1069009, 1)
	a = m.M
	c = bp
	goto a
r:
	bg = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, 1069011, 2)
	a = m.M
	if bg != 0 {
		c = ag
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	bh = Fn948(m, b+12, b+32)
	a = m.M
	if bh != 0 {
		c = J
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, bi, 1069007, 2)
	a = m.M
	if bl != 0 {
		c = J
		goto a
	}
	goto d
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, bC, 1069009, 1)
	a = m.M
	c = bF
	goto a
q:
	bv = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, r, 1069011, 2)
	a = m.M
	if bv != 0 {
		c = ai
		goto a
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + O
	an = 12
	ao = 32
	bw = m.G0
	u = bw - O
	m.G0 = u
	v = *(*int32)(unsafe.Add(a, uint32(b+an)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v + ao
	ap = 10
	bx = Fn115(m, b+ao, 1084653, ap, 1084510, 2, v+24, 1098768, 1084512, 4, v+44, 1098856, 1100000, 13, v, 1099952, 1084541, ap, u+an, 1100092)
	a = m.M
	m.G0 = u + O
	if bx != 0 {
		c = N
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, by, 1069007, 2)
	a = m.M
	if bB != 0 {
		c = N
		goto a
	}
	goto b
	goto b
}
func Fn969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, aH, b, k, d, aI, aJ, Y, J, aK, s, x, Z, aL, aM, f int32
	var aN, y, aO, z, o, aa, ab, ac, aP, ad, g, t, ae, aQ, K, A int32
	var l, u, B, af, e, aR, aS, ag, L, aT, v, C, ah, aU, aV, h int32
	var aW, D, aX, E, p, ai, aj, ak, i, al, am, an, N, O, ao, ap int32
	var aY, q, aZ, aq, P, ar, F, Q, c, n, a0, a1, as, R, a2, w int32
	var G, at, a3, a4, j, a5, H, a6, I, r, au, av, aw, a7, ax, ay int32
	var az, a8 int32
	var S, a9, ba, bb, T, aA, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, U, aB, aC, V, W, aD, aE, bn, bo, bp, aF, aG, bq, br, bs int64
	var bt, bu, bv, bw, bx int64
	X = 0
	S = 0
	aH = m.G0
	b = aH - 144
	m.G0 = b
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	k = b + 12
	d = l1 + 100
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aI&3 + -1 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aJ
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ba
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	Fn279(m, b+24, l1+40)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch ad + 1 {
	default:
		aD = S
		aE = S
		ao = X
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
s:
	ap = -1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aY != ap {
		goto t
	}
	az = ap
	aG = S
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = a9
	bq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = bq
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a8
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(aP)
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	m.G0 = b + 144
	return
g:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	goto f
a:
	o = Fn1864(m, 16)
	a = m.M
	if o != 0 {
		goto v
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aO
	bb = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bb
	goto f
o:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	J = Y ^ 3
	aK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = aK
x:
	if 4294967293 < uint32(s) {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if x == s {
		goto z
	}
	Z = x
A:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Z
	if x != s {
		s = x
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = Y
	ab = aM
	ac = aL
	goto g
y:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto B
	}
	z = 1
	goto a
z:
	Z = s + 1
	goto A
B:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = Fn1864(m, f)
	a = m.M
	if y == 0 {
		goto w
	}
	if f == 0 {
		z = y
		goto a
	}
	base.MemoryCopy(m, y, aN, f)
	z = y
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	aa = o | 3
	ab = z
	ac = f
	goto g
b:
	aD = V
	aE = W<<32 | base.I64_extend_i32_u(N)
	ao = O
	goto s
h:
	V = aB
	W = aC
	N = an
	O = X
	goto b
r:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aB = U
	aC = int64(uint64(U) >> 32)
	an = base.I32_wrap_i64(U)
	goto h
q:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = g << 6
	ae = 0
	if 67108863 < uint32(g) {
		A = ae
		goto c
	}
	if 2147483640 < uint32(t) {
		A = ae
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if t != 0 {
		goto C
	}
	V = aA
	W = base.I64_extend_i32_u(g)
	N = 8
	O = g
	goto b
p:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aB = T
	aC = int64(uint64(T) >> 32)
	an = base.I32_wrap_i64(T)
	goto h
D:
	if g == 0 {
		goto i
	}
	l = b + 88
	u = aQ
	B = 0
	af = g
E:
	if t == B {
		goto i
	}
	bc = *(*int64)(unsafe.Add(a, uint32(u)))
	e = u + 8
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aR&3 + -1 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aS
	bd = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bd
j:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	Fn279(m, b+104, u+24)
	a = m.M
	i = K + B
	bf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(i))) = bm
	al = 64
	am = af + -1
	if am != 0 {
		u = u + al
		B = B + al
		af = am
		goto E
	}
i:
	V = aA
	W = base.I64_extend_i32_u(g)
	N = K
	O = g
	goto b
c:
	if A == 0 {
		goto H
	}
	Fn34(m, A, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = Fn1865(m, t)
	a = m.M
	if K != 0 {
		goto D
	}
	A = 8
	goto c
H:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	goto j
d:
	p = Fn1864(m, 16)
	a = m.M
	if p != 0 {
		goto I
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aX
	be = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = be
	goto j
G:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	L = ag ^ 3
	aT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = aT
K:
	if 4294967293 < uint32(v) {
		goto L
	}
	C = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if C == v {
		goto M
	}
	ah = C
N:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	if C != v {
		v = C
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = ag
	aj = aV
	ak = aU
	goto k
L:
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto O
	}
	E = 1
	goto d
M:
	ah = v + 1
	goto N
O:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = Fn1864(m, h)
	a = m.M
	if D == 0 {
		goto J
	}
	if h == 0 {
		E = D
		goto d
	}
	base.MemoryCopy(m, D, aW, h)
	E = D
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	ai = p | 3
	aj = E
	ak = h
	goto k
P:
	Fn34(m, 4, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if q != 0 {
		goto Q
	}
	aF = 4
R:
	az = q
	aG = aF | base.I64_extend_i32_u(q)<<32
	goto u
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = q * 12
	P = Fn1865(m, aq)
	a = m.M
	if P == 0 {
		goto P
	}
	ar = q
	F = P
	Q = q * 12
	c = aZ
S:
	if Q == 0 {
		goto T
	}
	n = b + 68
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a0&3 + -1 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a1
	bn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bn
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a7
	bp = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(F))) = bp
	ax = 12
	ay = ar + -1
	if ay != 0 {
		ar = ay
		F = F + ax
		Q = Q + -12
		c = c + ax
		goto S
	}
T:
	aF = base.I64_extend_i32_u(P)
	goto R
m:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	goto l
e:
	r = Fn1864(m, 16)
	a = m.M
	if r != 0 {
		goto W
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	bo = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bo
	goto l
V:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	R = as ^ 3
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = a2
Y:
	if 4294967293 < uint32(w) {
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if G == w {
		goto aa
	}
	at = G
ab:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	if G != w {
		w = G
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = as
	av = a4
	aw = a3
	goto m
Z:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto ac
	}
	I = 1
	goto e
aa:
	at = w + 1
	goto ab
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = Fn1864(m, j)
	a = m.M
	if H == 0 {
		goto X
	}
	if j == 0 {
		I = H
		goto e
	}
	base.MemoryCopy(m, H, a5, j)
	I = H
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	au = r | 3
	av = I
	aw = j
	goto m
}
func Fn972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, l, q, d, r, e, L, N, s, O, P, Q, R, S, T int32
	var t, u, f, U, V, W, X, Y, v, Z, aa, ab, ac, w, x, g int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, y, z, h, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, n, aI, A, B, i, aJ, aK, aL, aM, aN, C, aO, aP, aQ int32
	var aR, D, aS, aT, o, aU, aV, E, F, j, aW, aX, aY, aZ, a0, G int32
	var a1, a2, a3, a4, a5, a6, p, a7, H, I, k, a8, a9, ba, bb, bc int32
	var J, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, c int32
	var bp int64
	K = m.G0
	b = K - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == -1 {
		goto k
	}
	q = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(r)+12))
	L = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1088720, 4)
	a = m.M
	if L != 0 {
		c = q
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if N&128 != 0 {
		goto l
	}
	s = 1
	O = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069010, s)
	a = m.M
	if O != 0 {
		c = s
		goto a
	}
	switch l {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 8
	aG = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1100013, 6)
	a = m.M
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	n = 1
	aI = Fn102(m, b+20, 1084510, 2, b+4, 1082832)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if B != n {
		goto e
	}
	if A&1 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if aJ&128 != 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, aK, 1069373, 2)
	a = m.M
	if aN == 0 {
		goto c
	}
	c = 1
a:
	m.G0 = b + 48
	return c
b:
	c = 1
	goto a
k:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, bl, 1092444, 4)
	a = m.M
	c = bo
	goto a
c:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, bh, 1069009, 1)
	a = m.M
	c = bk
	goto a
f:
	if F != 0 {
		c = o
		goto a
	}
	if E&1 != 0 {
		c = o
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 8
	a5 = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1100044, 6)
	a = m.M
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = 1
	a7 = Fn102(m, b+20, 1084510, 2, b+4, 1082832)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if I != p {
		goto g
	}
	if H&1 != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+10)))
	if a8&128 != 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, a9, 1069373, 2)
	a = m.M
	if bc == 0 {
		goto c
	}
	c = 1
	goto a
m:
	D = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + D
	aS = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1100036, 8)
	a = m.M
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = 1
	aU = Fn102(m, b+20, 1084510, 2, l0+16, 1098768)
	a = m.M
	aV = Fn102(m, aU, 1086388, 9, b+D, 1100020)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if F != o {
		goto f
	}
	if E&1 != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if aW&128 != 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, aX, 1069373, 2)
	a = m.M
	if a0 == 0 {
		goto c
	}
	c = 1
	goto a
l:
	P = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069011, 2)
	a = m.M
	if P != 0 {
		c = q
		goto a
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1069424
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 4
	switch l {
	default:
	case 1:
		goto r
	case 2:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 8
	R = Fn103(m, b+4, 1100013, 6)
	a = m.M
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	T = Fn102(m, b+40, 1084510, 2, b+36, 1082832)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if u != 1 {
		goto h
	}
	if t&1 != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if U&128 != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 1069373, 2)
	a = m.M
	if Y != 0 {
		goto b
	}
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, 1069007, 2)
	a = m.M
	if aF == 0 {
		goto c
	}
	c = 1
	goto a
t:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, 1068996, 1)
	a = m.M
	if aB != 0 {
		goto b
	}
	goto d
i:
	if x != 0 {
		goto b
	}
	if w&1 == 0 {
		goto d
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 8
	am = Fn103(m, b+4, 1100044, 6)
	a = m.M
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	ao = Fn102(m, b+40, 1084510, 2, b+36, 1082832)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if z != 1 {
		goto j
	}
	if y&1 != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if ap&128 != 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 1069373, 2)
	a = m.M
	if at != 0 {
		goto b
	}
	goto d
r:
	v = 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + v
	Z = Fn103(m, b+v, 1100036, 8)
	a = m.M
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	ab = Fn102(m, b+40, 1084510, 2, l0+16, 1098768)
	a = m.M
	ac = Fn102(m, ab, 1086388, 9, b+36, 1100020)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if x != 1 {
		goto i
	}
	if w&1 != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if ad&128 != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 1069373, 2)
	a = m.M
	if ah != 0 {
		goto b
	}
	goto d
h:
	if u != 0 {
		goto b
	}
	if t&1 != 0 {
		goto b
	}
	goto d
v:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 1068996, 1)
	a = m.M
	if al != 0 {
		goto b
	}
	goto d
j:
	if z != 0 {
		goto b
	}
	if y&1 != 0 {
		goto b
	}
	goto d
u:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, 1068996, 1)
	a = m.M
	if ax != 0 {
		goto b
	}
	goto d
e:
	if B != 0 {
		c = n
		goto a
	}
	if A&1 == 0 {
		goto c
	}
	c = n
	goto a
o:
	C = 1
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, 1068996, C)
	a = m.M
	if aR == 0 {
		goto c
	}
	c = C
	goto a
q:
	G = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, a1, 1068996, G)
	a = m.M
	if a4 == 0 {
		goto c
	}
	c = G
	goto a
g:
	if I != 0 {
		c = p
		goto a
	}
	if H&1 == 0 {
		goto c
	}
	c = p
	goto a
p:
	J = 1
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, bd, 1068996, J)
	a = m.M
	if bg == 0 {
		goto c
	}
	c = J
	goto a
}
func Fn1107(m *base.Module, l0 int32) {
	a := m.M
	var aF, cQ, aG, b, aH, cR, aI, aJ, cS, aK, aL, cT, aM, aN, cU, aO int32
	var aP, aQ, q, aR, aS, cV, aT, aU, cW, aV, aW, B, cX, l, aX, cY int32
	var cZ, c0, aY, aZ, c1, a0, a1, c, a2, a3, c2, a4, C, c3, n, a5 int32
	var c4, c5, a6, c6, D, a7, E, F, G, a8, a9, H, ba, bb, I, bc int32
	var bd, be, c7, bf, c8, r, f, c9, bg, J, da, bh, g, db, dc, dd int32
	var de, df, dg, dh, bi, bj, bk, di, K, bl, L, N, O, bm, bn, P int32
	var bo, bp, Q, bq, br, bs, dj, bt, dk, s, h, dl, bu, R, dm, bv int32
	var i, dn, do, dp, dq, dr, ds, dt, bw, bx, by, du, S, bz, T, U int32
	var V, bA, bB, W, bC, bD, X, bE, bF, bG, dv, bH, j, bI, dw, dx int32
	var bJ, bK, bL, dy, bM, dz, bN, d, Y, bO, Z, aa, bP, ab, bQ, ac int32
	var bR, bS, ad, bT, bU, bV, dA, bW, bX, bY, dB, dC, bZ, ae, b0, af int32
	var ag, ah, b1, b2, ai, b3, b4, aj, b5, b6, b7, dD, b8, e, ak, b9 int32
	var al, am, ca, an, cb, ao, cc, cd, ap, ce, cf, cg, dE, ch, ci, cj int32
	var dF, dG, ck, cl, cm, dH, cn, co, k, cp, dI, cq, dJ, o, cr, dK int32
	var dL, cs, dM, aq, ct, ar, as, at, cu, cv, au, cw, cx, av, cy, aw int32
	var t, dN, dO, p, cz, dP, dQ, cA, cB, dR int32
	var ax, dS, ay, dT, cC, cD, u, dU, az, dV, cE, cF, v, dW, aA, dX int64
	var cG, cH, w, dY, aB, dZ, cI, cJ, x, d0, aC, d1, cK, cL, y, d2 int64
	var aD, d3, cM, cN, z, d4, aE, d5, cO, cP, A int64
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cR = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto o
	}
	Fn345(m, b+60)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto p
	}
	Fn250(m, b+64)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cT = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto q
	}
	Fn345(m, b+72)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto r
	}
	Fn250(m, b+76)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aQ == 0 {
		goto s
	}
	q = aP
	aR = aQ
t:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	cV = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto u
	}
	Fn378(m, q)
	a = m.M
u:
	aU = aR + -1
	if aU != 0 {
		q = q + 4
		aR = aU
		goto t
	}
s:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW == 0 {
		goto v
	}
	Fn1867(m, aP)
	a = m.M
v:
	Fn361(m, b+16)
	a = m.M
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aV == 0 {
		goto c
	}
	aW = 3
	if aV&aW != aW {
		goto c
	}
	B = b + 48
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 16843009
	cX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B))) = 72340172838076673
	l = cX ^ 3
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aX + -1
	if aX != 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if cY == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Fn1867(m, cZ)
	a = m.M
w:
	Fn1867(m, l)
	a = m.M
c:
	if b == -1 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if aY != 0 {
		goto b
	}
	Fn1867(m, b)
	a = m.M
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ != 0 {
		c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Fn1868(m, c1+(aZ^-1)<<2&-8)
		a = m.M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a1 == 0 {
		goto x
	}
	c = a0
	a2 = a1
y:
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	if ax == -1 {
		goto z
	}
	if 1 < uint64(ax) {
		goto A
	}
	a3 = 0
B:
	switch a3 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	case 4:
		goto F
	}
a:
	a6 = a2 + -1
	if a6 != 0 {
		c = c + 136
		a2 = a6
		goto y
	}
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c6 != 0 {
		Fn1868(m, a0)
		a = m.M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D == 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a7 == 0 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dS = *(*int64)(unsafe.Add(a, uint32(E)))
	F = E
	G = E + 8
	a8 = a7
	ay = (dS ^ -1) & -9187201950435737472
I:
	if ay != 0 {
		I = F
		bc = G
		u = ay
		goto J
	}
	a9 = F
	H = G
K:
	ba = H + 8
	bb = a9 + -128
	dT = *(*int64)(unsafe.Add(a, uint32(H)))
	cC = -9187201950435737472
	cD = dT & cC
	if cD == cC {
		a9 = bb
		H = ba
		goto K
	}
	I = bb
	bc = ba
	u = cD ^ -9187201950435737472
J:
	bd = I - base.I32_wrap_i64(base.I64_ctz(u))<<1&240 + -8
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	c7 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		goto L
	}
	c8 = m.G0
	r = c8 - 16
	m.G0 = r
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c9 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bg&7 != 0 {
		goto d
	}
	J = bg + -8
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	bh = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	if bh != 0 {
		goto d
	}
	Fn244(m, r+12)
	a = m.M
d:
	if f == -1 {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bi
	if bi != 0 {
		goto i
	}
	Fn1867(m, f)
	a = m.M
i:
	m.G0 = r + 16
L:
	bj = a8 + -1
	if bj != 0 {
		F = I
		G = bc
		a8 = bj
		ay = (u + -1) & u
		goto I
	}
H:
	bk = D << 4
	if bk+D != -25 {
		di = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		Fn1868(m, di-bk+-16)
		a = m.M
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if K == 0 {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bl == 0 {
		goto O
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	dU = *(*int64)(unsafe.Add(a, uint32(L)))
	N = L
	O = L + 8
	bm = bl
	az = (dU ^ -1) & -9187201950435737472
P:
	if az != 0 {
		Q = N
		bq = O
		v = az
		goto Q
	}
	bn = N
	P = O
R:
	bo = P + 8
	bp = bn + -128
	dV = *(*int64)(unsafe.Add(a, uint32(P)))
	cE = -9187201950435737472
	cF = dV & cE
	if cF == cE {
		bn = bp
		P = bo
		goto R
	}
	Q = bp
	bq = bo
	v = cF ^ -9187201950435737472
Q:
	br = Q - base.I32_wrap_i64(base.I64_ctz(v))<<1&240 + -8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt != 0 {
		goto S
	}
	dk = m.G0
	s = dk - 16
	m.G0 = s
	h = *(*int32)(unsafe.Add(a, uint32(br)))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dl != 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bu&7 != 0 {
		goto e
	}
	R = bu + -8
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	bv = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	if bv != 0 {
		goto e
	}
	Fn244(m, s+12)
	a = m.M
e:
	if h == -1 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bw
	if bw != 0 {
		goto j
	}
	Fn1867(m, h)
	a = m.M
j:
	m.G0 = s + 16
S:
	bx = bm + -1
	if bx != 0 {
		N = Q
		O = bq
		bm = bx
		az = (v + -1) & v
		goto P
	}
O:
	by = K << 4
	if by+K != -25 {
		du = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		Fn1868(m, du-by+-16)
		a = m.M
	}
N:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if S == 0 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bz == 0 {
		goto V
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	dW = *(*int64)(unsafe.Add(a, uint32(T)))
	U = T
	V = T + 8
	bA = bz
	aA = (dW ^ -1) & -9187201950435737472
W:
	if aA != 0 {
		X = U
		bE = V
		w = aA
		goto X
	}
	bB = U
	W = V
Y:
	bC = W + 8
	bD = bB + -128
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	cG = -9187201950435737472
	cH = dX & cG
	if cH == cG {
		bB = bD
		W = bC
		goto Y
	}
	X = bD
	bE = bC
	w = cH ^ -9187201950435737472
X:
	bF = X - base.I32_wrap_i64(base.I64_ctz(w))<<1&240 + -8
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	dv = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	if bH != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	bI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bI == 2 {
		goto Z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Fn325(m, bI, dw)
	a = m.M
Z:
	if j == -1 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bJ
	if bJ != 0 {
		goto f
	}
	Fn1867(m, j)
	a = m.M
f:
	bK = bA + -1
	if bK != 0 {
		U = X
		V = bE
		bA = bK
		aA = (w + -1) & w
		goto W
	}
V:
	bL = S << 4
	if bL+S != -25 {
		dy = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		Fn1868(m, dy-bL+-16)
		a = m.M
	}
U:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dz = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Y == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bO == 0 {
		goto aa
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dY = *(*int64)(unsafe.Add(a, uint32(Z)))
	aa = Z
	bP = bO
	ab = Z + 8
	aB = (dY ^ -1) & -9187201950435737472
ab:
	if aB != 0 {
		ad = aa
		bT = ab
		x = aB
		goto ac
	}
	bQ = aa
	ac = ab
ad:
	bR = ac + 8
	bS = bQ + -128
	dZ = *(*int64)(unsafe.Add(a, uint32(ac)))
	cI = -9187201950435737472
	cJ = dZ & cI
	if cJ == cI {
		bQ = bS
		ac = bR
		goto ad
	}
	ad = bS
	bT = bR
	x = cJ ^ -9187201950435737472
ac:
	bU = ad - base.I32_wrap_i64(base.I64_ctz(x))<<1&240 + -8
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	dA = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	if bW != 0 {
		goto ae
	}
	Fn367(m, bU)
	a = m.M
ae:
	bX = bP + -1
	if bX != 0 {
		aa = ad
		bP = bX
		ab = bT
		aB = (x + -1) & x
		goto ab
	}
aa:
	bY = Y << 4
	if bY+Y == -25 {
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1867(m, dB-bY+-16)
	a = m.M
k:
	if d == -1 {
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = dC + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bZ
	if bZ != 0 {
		goto g
	}
	Fn1867(m, d)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ae == 0 {
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if b0 == 0 {
		goto ag
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	d0 = *(*int64)(unsafe.Add(a, uint32(af)))
	ag = af
	ah = af + 8
	b1 = b0
	aC = (d0 ^ -1) & -9187201950435737472
ah:
	if aC != 0 {
		aj = ag
		b5 = ah
		y = aC
		goto ai
	}
	b2 = ag
	ai = ah
aj:
	b3 = ai + 8
	b4 = b2 + -128
	d1 = *(*int64)(unsafe.Add(a, uint32(ai)))
	cK = -9187201950435737472
	cL = d1 & cK
	if cL == cK {
		b2 = b4
		ai = b3
		goto aj
	}
	aj = b4
	b5 = b3
	y = cL ^ -9187201950435737472
ai:
	b6 = aj - base.I32_wrap_i64(base.I64_ctz(y))<<1&240 + -8
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	dD = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = dD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b8 != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b6)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ak == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b9 == 0 {
		goto ak
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = *(*int64)(unsafe.Add(a, uint32(al)))
	am = al
	ca = b9
	an = al + 8
	aD = (d2 ^ -1) & -9187201950435737472
al:
	if aD != 0 {
		ap = am
		ce = an
		z = aD
		goto am
	}
	cb = am
	ao = an
an:
	cc = ao + 8
	cd = cb + -128
	d3 = *(*int64)(unsafe.Add(a, uint32(ao)))
	cM = -9187201950435737472
	cN = d3 & cM
	if cN == cM {
		cb = cd
		ao = cc
		goto an
	}
	ap = cd
	ce = cc
	z = cN ^ -9187201950435737472
am:
	cf = ap - base.I32_wrap_i64(base.I64_ctz(z))<<1&240 + -8
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	dE = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = dE + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto ao
	}
	Fn367(m, cf)
	a = m.M
ao:
	ci = ca + -1
	if ci != 0 {
		am = ap
		ca = ci
		an = ce
		aD = (z + -1) & z
		goto al
	}
ak:
	cj = ak << 4
	if cj+ak == -25 {
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1867(m, dF-cj+-16)
	a = m.M
l:
	if e == -1 {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = dG + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ck
	if ck != 0 {
		goto h
	}
	Fn1867(m, e)
	a = m.M
h:
	cl = b1 + -1
	if cl != 0 {
		ag = aj
		ah = b5
		b1 = cl
		aC = (y + -1) & y
		goto ah
	}
ag:
	cm = ae << 4
	if cm+ae != -25 {
		dH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		Fn1868(m, dH-cm+-16)
		a = m.M
	}
af:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if co == 0 {
		goto ap
	}
	k = cn
	cp = co
aq:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cq = 3
	if dI&cq != cq {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16843009
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = 72340172838076673
	o = dJ ^ 3
	cr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cr + -1
	if cr != 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if dK != 0 {
		dL = *(*int32)(unsafe.Add(a, uint32(o+4)))
		Fn1868(m, dL)
		a = m.M
	}
	Fn1868(m, o)
	a = m.M
m:
	cs = cp + -1
	if cs != 0 {
		k = k + 12
		cp = cs
		goto aq
	}
ap:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dM != 0 {
		Fn1868(m, cn)
		a = m.M
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aq == 0 {
		goto ar
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ct == 0 {
		goto as
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d4 = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = ar
	at = ar + 8
	cu = ct
	aE = (d4 ^ -1) & -9187201950435737472
at:
	if aE != 0 {
		av = as
		cy = at
		A = aE
		goto au
	}
	cv = as
	au = at
av:
	cw = au + 8
	cx = cv + -96
	d5 = *(*int64)(unsafe.Add(a, uint32(au)))
	cO = -9187201950435737472
	cP = d5 & cO
	if cP == cO {
		cv = cx
		au = cw
		goto av
	}
	av = cx
	cy = cw
	A = cP ^ -9187201950435737472
au:
	aw = 3
	t = av + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(A)))>>(uint(aw)%32)))*12 + -12
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dN&aw != aw {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16843009
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = 72340172838076673
	p = dO ^ 3
	cz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cz + -1
	if cz != 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if dP != 0 {
		dQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
		Fn1868(m, dQ)
		a = m.M
	}
	Fn1868(m, p)
	a = m.M
n:
	cA = cu + -1
	if cA != 0 {
		as = av
		at = cy
		cu = cA
		aE = (A + -1) & A
		goto at
	}
as:
	cB = aq * 12 & -8
	if cB+aq != -25 {
		dR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		Fn1868(m, dR-cB+-16)
		a = m.M
	}
ar:
	return
z:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a4 = 3
	if c2&a4 != a4 {
		goto a
	}
	C = c + 16
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 16843009
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C))) = 72340172838076673
	n = c3 ^ 3
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a5 + -1
	if a5 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c4 == 0 {
		goto aw
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn1867(m, c5)
	a = m.M
aw:
	Fn1867(m, n)
	a = m.M
	goto a
F:
	Fn1101(m, c+8)
	a = m.M
	goto a
E:
	Fn1104(m, c+8)
	a = m.M
	goto a
D:
	Fn1101(m, c+8)
	a = m.M
	goto a
C:
	Fn1105(m, c)
	a = m.M
	goto a
A:
	a3 = base.I32_wrap_i64(ax) + -1
	goto B
M:
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if db == 0 {
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1867(m, dc)
	a = m.M
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dd == 0 {
		goto ay
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn1867(m, de)
	a = m.M
ay:
	df = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if df == 0 {
		goto az
	}
	dg = *(*int32)(unsafe.Add(a, uint32(g)+28))
	Fn1867(m, dg)
	a = m.M
az:
	Fn1867(m, g)
	a = m.M
	goto d
T:
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if dn == 0 {
		goto aA
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1867(m, do)
	a = m.M
aA:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dp == 0 {
		goto aB
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn1867(m, dq)
	a = m.M
aB:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if dr == 0 {
		goto aC
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Fn1867(m, ds)
	a = m.M
aC:
	Fn1867(m, i)
	a = m.M
	goto e
}
func Fn1240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bk, b, X, Y, bl, Z, q, bm, bn, aa, bo, ab, bp, ac, i, bq int32
	var br, ad, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, ae, bL, af, j, bM, bN, ag, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, f int32
	var d, ah, b7, ai, b8, aj, b9, ca, cb, cc, ak, cd, ce, cf, cg, ch int32
	var ci, al, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var g, e, am, cx, an, cy, ao, cz, cA, cB, cC, ap, cD, cE, cF, cG int32
	var cH, cI, aq, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, ar, cY, cZ, c0, E, as, at, au, av, r, aw, c1, c2, c3 int32
	var c4, ax, ay, az, aA, F, aB, c5, n, c, c6, aC, k, G, aD, aE int32
	var aF, aG, s, aH, c7, c8, c9, da, aI, aJ, aK, aL, H, aM, db, o int32
	var dc, I, dd, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, de, J, aX int32
	var df, t, dg, dh, K, aY, di, u, dj, dk, L, aZ, dl, v, dm, dn int32
	var N, a0, do, w, dp, dq, O, a1, dr, x, ds, dt, P, a2, du, y int32
	var dv, dw, Q, a3, dx, z, dy, dz, R, a4, dA, A, dB, dC, S, a5 int32
	var dD, B, dE, dF, T, a6, dG, C, dH, h, l, U, a7, a8, a9, ba int32
	var D, bb, dI, dJ, dK, dL, bc, bd, be, bf, V, bg, dM, p, bh int32
	var dN, dO, dP, dQ, bi, W, dR, dS, bj, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4 int64
	bk = m.G0
	b = bk - 80
	m.G0 = b
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dO
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X < 0 {
		goto A
	}
	Y = 21
B:
	switch Y + -1 {
	case 0:
		goto C
	default:
	case 3:
		goto D
	case 11:
		goto E
	case 12:
		goto F
	case 13:
		goto G
	case 14:
		goto H
	}
	bl = m.G0
	Z = 16
	q = bl - Z
	m.G0 = q
	Fn1266(m, q, l1)
	a = m.M
	bm = Fn1556(m, q, b+79, 1104472)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = q + Z
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if c6 != 1 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c == -1 {
		h = aC
		goto c
	}
	k = b + 40
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G < 0 {
		goto J
	}
	aD = 21
K:
	switch aD {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto L
	case 14:
		goto M
	case 17, 19:
		goto N
	case 20:
		goto O
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aF == 0 {
		goto P
	}
	aG = aF
	s = aE
Q:
	Fn1061(m, s)
	a = m.M
	Fn1061(m, s+16)
	a = m.M
	aH = aG + -1
	if aH != 0 {
		aG = aH
		s = s + 32
		goto Q
	}
P:
	if G == 0 {
		goto j
	}
	o = aE
m:
	Fn1867(m, o)
	a = m.M
j:
	h = aC
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	bh = 1
R:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bh)
	m.G0 = b + 80
	return
a:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E < 0 {
		goto S
	}
	as = 21
T:
	switch as {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto U
	case 14:
		goto V
	case 17, 19:
		goto W
	case 20:
		goto X
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au == 0 {
		goto Y
	}
	av = au
	r = at
Z:
	Fn1061(m, r)
	a = m.M
	Fn1061(m, r+16)
	a = m.M
	aw = av + -1
	if aw != 0 {
		av = aw
		r = r + 32
		goto Z
	}
Y:
	if E == 0 {
		goto k
	}
	n = at
n:
	Fn1867(m, n)
	a = m.M
k:
	goto i
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1236(m, b+32, cZ, c0)
	a = m.M
	goto a
G:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1236(m, b+32, ar, cY)
	a = m.M
	if cX == 0 {
		goto i
	}
	Fn1868(m, ar)
	a = m.M
	goto i
F:
	g = b + 32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch am + -3 {
	case 0:
		goto aa
	default:
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	case 8:
		goto af
	}
g:
	cT = Fn1233(m, e, am, 1102052, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cT
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cU)
p:
	goto a
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = b + 32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch ah + -3 {
	case 0:
		goto ag
	default:
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	case 8:
		goto al
	}
h:
	ct = Fn1233(m, d, ah, 1102052, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ct
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cu)
q:
	if b6 == 0 {
		goto i
	}
	Fn1868(m, d)
	a = m.M
	goto i
D:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 9 < uint64(W) {
		goto am
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	case 5:
		goto ar
	case 6:
		goto as
	case 7:
		goto at
	case 8:
		goto au
	case 9:
		goto av
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ag)
	goto a
C:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch aa {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto aD
	case 8:
		goto aE
	case 9:
		goto aF
	default:
	}
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(aa)
	ab = b + 56
	bp = m.G0
	ac = 48
	i = bp - ac
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1102492
	dP = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dQ
	bi = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(bi)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(bi)%64) | base.I64_extend_i32_u(i+16)
	bq = Fn1553(m, 1049406, i+32)
	a = m.M
	m.G0 = i + ac
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(br)
	goto a
A:
	Y = X ^ -2147483648
	goto B
aF:
	bI = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bI)
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bJ)
	goto a
aE:
	bG = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bG)
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bH)
	goto a
aD:
	bE = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bE)
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bF)
	goto a
aC:
	bC = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bC)
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bD)
	goto a
aB:
	bA = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bA)
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bB)
	goto a
aA:
	by = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(by)
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bz)
	goto a
az:
	bw = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bw)
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bx)
	goto a
ay:
	bu = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bu)
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bv)
	goto a
ax:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bs)
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bt)
	goto a
aw:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ad)
	goto a
av:
	b4 = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(b4)
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(b5)
	goto a
au:
	b2 = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(b2)
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(b3)
	goto a
at:
	b0 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(b0)
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(b1)
	goto a
as:
	bY = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bY)
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bZ)
	goto a
ar:
	bW = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bW)
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bX)
	goto a
aq:
	bU = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bU)
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bV)
	goto a
ap:
	bS = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bS)
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bT)
	goto a
ao:
	bQ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bQ)
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bR)
	goto a
an:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bO)
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bP)
	goto a
am:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	ae = b + 56
	bL = m.G0
	af = 48
	j = bL - af
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1102492
	dR = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dS
	bj = 32
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(bj)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(bj)%64) | base.I64_extend_i32_u(j+16)
	bM = Fn1553(m, 1049406, j+32)
	a = m.M
	m.G0 = j + af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bM
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bN)
	goto a
e:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cw)
	goto q
aG:
	cv = 9
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cv)
	goto e
al:
	dW = *(*int64)(unsafe.Add(a, uint32(d)))
	dX = *(*int64)(unsafe.Add(a, uint32(d+3)))
	if dW^8386114214840984175|(dX^7957695015159231077) == 0 {
		goto aG
	}
	goto h
ak:
	dU = *(*int64)(unsafe.Add(a, uint32(d)))
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if dU^7953754356895346281|(dV^116) != 0 {
		goto h
	}
	cs = 8
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cs)
	goto e
aj:
	dT = *(*int64)(unsafe.Add(a, uint32(d)))
	if dT != 7809649051790304628 {
		goto h
	}
	cr = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cr)
	goto e
aH:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if (co^30066|(cp^110))&65535 != 0 {
		goto h
	}
	cq = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cq)
	goto e
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	al = d + 4
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if ci^1684959086|(cj^29797) != 0 {
		goto aI
	}
	ck = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ck)
	goto e
ag:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ak = d + 2
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if (cc^25956|(cd^102))&65535 != 0 {
		goto aJ
	}
	ce = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ce)
	goto e
ai:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = d + 3
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b7^1701999984|(b8^1717920869) == 0 {
		aj = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aj)
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b9^1701999984|(ca^1818326629) != 0 {
		goto h
	}
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cb)
	goto e
aJ:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if (cf^24950|(cg^108))&65535 != 0 {
		goto aH
	}
	ch = 3
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ch)
	goto e
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if cl^1769235297|(cm^28271) != 0 {
		goto h
	}
	cn = 5
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cn)
	goto e
f:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cW)
	goto p
aK:
	cV = 9
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cV)
	goto f
af:
	d1 = *(*int64)(unsafe.Add(a, uint32(e)))
	d2 = *(*int64)(unsafe.Add(a, uint32(e+3)))
	if d1^8386114214840984175|(d2^7957695015159231077) == 0 {
		goto aK
	}
	goto g
ae:
	dZ = *(*int64)(unsafe.Add(a, uint32(e)))
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if dZ^7953754356895346281|(d0^116) != 0 {
		goto g
	}
	cS = 8
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cS)
	goto f
ad:
	dY = *(*int64)(unsafe.Add(a, uint32(e)))
	if dY != 7809649051790304628 {
		goto g
	}
	cR = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cR)
	goto f
aL:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if (cO^30066|(cP^110))&65535 != 0 {
		goto g
	}
	cQ = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cQ)
	goto f
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = e + 4
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cI^1684959086|(cJ^29797) != 0 {
		goto aM
	}
	cK = 4
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cK)
	goto f
aa:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	ap = e + 2
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if (cC^25956|(cD^102))&65535 != 0 {
		goto aN
	}
	cE = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cE)
	goto f
ac:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	an = e + 3
	cy = *(*int32)(unsafe.Add(a, uint32(an)))
	if cx^1701999984|(cy^1717920869) == 0 {
		ao = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ao)
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ao)
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if cz^1701999984|(cA^1818326629) != 0 {
		goto g
	}
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cB)
	goto f
aN:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if (cF^24950|(cG^108))&65535 != 0 {
		goto aL
	}
	cH = 3
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cH)
	goto f
aM:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cL^1769235297|(cM^28271) != 0 {
		goto g
	}
	cN = 5
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cN)
	goto f
X:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if az == 0 {
		goto aO
	}
	aA = az
	F = ay
aP:
	Fn1061(m, F)
	a = m.M
	aB = aA + -1
	if aB != 0 {
		aA = aB
		F = F + 16
		goto aP
	}
aO:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c5 == 0 {
		goto k
	}
	n = ay
	goto n
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1061(m, ax)
	a = m.M
	n = ax
	goto n
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c3 == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = c4
	goto n
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c1 == 0 {
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = c2
	goto n
S:
	as = E ^ -2147483648
	goto T
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(I)
	bh = 0
	goto R
b:
	l = b + 16
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U < 0 {
		goto aQ
	}
	a7 = 21
aR:
	switch a7 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto aS
	case 14:
		goto aT
	case 17, 19:
		goto aU
	case 20:
		goto aV
	default:
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a9 == 0 {
		goto aW
	}
	ba = a9
	D = a8
aX:
	Fn1061(m, D)
	a = m.M
	Fn1061(m, D+16)
	a = m.M
	bb = ba + -1
	if bb != 0 {
		ba = bb
		D = D + 32
		goto aX
	}
aW:
	if U == 0 {
		goto l
	}
	p = a8
o:
	Fn1867(m, p)
	a = m.M
l:
	goto d
I:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	dc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if c == -2 {
		h = I
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dd
	d4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	switch I {
	default:
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	case 4:
		goto a1
	case 5:
		goto a2
	case 6:
		goto a3
	case 7:
		goto a4
	case 8:
		goto a5
	case 9:
		goto a6
	}
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto a7
	}
	aN = 21
a8:
	switch aN + -18 {
	case 0:
		goto b
	default:
	case 3:
		goto a9
	}
ba:
	J = 16
	aX = b + J
	df = m.G0
	t = df - J
	m.G0 = t
	Fn1266(m, t, aX)
	a = m.M
	dg = Fn1556(m, t, b+79, 1104168)
	a = m.M
	Fn1061(m, aX)
	a = m.M
	m.G0 = t + J
	h = dg
	goto c
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aK == 0 {
		goto bb
	}
	aL = aK
	H = aJ
bc:
	Fn1061(m, H)
	a = m.M
	aM = aL + -1
	if aM != 0 {
		aL = aM
		H = H + 16
		goto bc
	}
bb:
	db = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if db == 0 {
		goto j
	}
	o = aJ
	goto m
N:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn1061(m, aI)
	a = m.M
	o = aI
	goto m
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c9 == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = da
	goto m
L:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c7 == 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = c8
	goto m
J:
	aD = G ^ -2147483648
	goto K
r:
	T = 16
	a6 = b + T
	dG = m.G0
	C = dG - T
	m.G0 = C
	Fn1266(m, C, a6)
	a = m.M
	dH = Fn1556(m, C, b+79, 1104168)
	a = m.M
	Fn1061(m, a6)
	a = m.M
	m.G0 = C + T
	h = dH
	goto c
bd:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dF == 0 {
		goto b
	}
	goto r
s:
	S = 16
	a5 = b + S
	dD = m.G0
	B = dD - S
	m.G0 = B
	Fn1266(m, B, a5)
	a = m.M
	dE = Fn1556(m, B, b+79, 1104168)
	a = m.M
	Fn1061(m, a5)
	a = m.M
	m.G0 = B + S
	h = dE
	goto c
be:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dC == 0 {
		goto b
	}
	goto s
t:
	R = 16
	a4 = b + R
	dA = m.G0
	A = dA - R
	m.G0 = A
	Fn1266(m, A, a4)
	a = m.M
	dB = Fn1556(m, A, b+79, 1104168)
	a = m.M
	Fn1061(m, a4)
	a = m.M
	m.G0 = A + R
	h = dB
	goto c
bf:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dz == 0 {
		goto b
	}
	goto t
u:
	Q = 16
	a3 = b + Q
	dx = m.G0
	z = dx - Q
	m.G0 = z
	Fn1266(m, z, a3)
	a = m.M
	dy = Fn1556(m, z, b+79, 1104168)
	a = m.M
	Fn1061(m, a3)
	a = m.M
	m.G0 = z + Q
	h = dy
	goto c
bg:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dw == 0 {
		goto b
	}
	goto u
v:
	P = 16
	a2 = b + P
	du = m.G0
	y = du - P
	m.G0 = y
	Fn1266(m, y, a2)
	a = m.M
	dv = Fn1556(m, y, b+79, 1104168)
	a = m.M
	Fn1061(m, a2)
	a = m.M
	m.G0 = y + P
	h = dv
	goto c
bh:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dt == 0 {
		goto b
	}
	goto v
w:
	O = 16
	a1 = b + O
	dr = m.G0
	x = dr - O
	m.G0 = x
	Fn1266(m, x, a1)
	a = m.M
	ds = Fn1556(m, x, b+79, 1104168)
	a = m.M
	Fn1061(m, a1)
	a = m.M
	m.G0 = x + O
	h = ds
	goto c
bi:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dq == 0 {
		goto b
	}
	goto w
x:
	N = 16
	a0 = b + N
	do = m.G0
	w = do - N
	m.G0 = w
	Fn1266(m, w, a0)
	a = m.M
	dp = Fn1556(m, w, b+79, 1104168)
	a = m.M
	Fn1061(m, a0)
	a = m.M
	m.G0 = w + N
	h = dp
	goto c
bj:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dn == 0 {
		goto b
	}
	goto x
y:
	L = 16
	aZ = b + L
	dl = m.G0
	v = dl - L
	m.G0 = v
	Fn1266(m, v, aZ)
	a = m.M
	dm = Fn1556(m, v, b+79, 1104168)
	a = m.M
	Fn1061(m, aZ)
	a = m.M
	m.G0 = v + L
	h = dm
	goto c
bk:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dk == 0 {
		goto b
	}
	goto y
z:
	K = 16
	aY = b + K
	di = m.G0
	u = di - K
	m.G0 = u
	Fn1266(m, u, aY)
	a = m.M
	dj = Fn1556(m, u, b+79, 1104168)
	a = m.M
	Fn1061(m, aY)
	a = m.M
	m.G0 = u + K
	h = dj
	goto c
bl:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dh == 0 {
		goto b
	}
	goto z
a9:
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if de == 0 {
		goto b
	}
	goto ba
a6:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bm
	}
	aW = 21
bn:
	switch aW + -18 {
	case 0:
		goto b
	default:
		goto r
	case 3:
		goto bd
	}
a5:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bo
	}
	aV = 21
bp:
	switch aV + -18 {
	case 0:
		goto b
	default:
		goto s
	case 3:
		goto be
	}
a4:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bq
	}
	aU = 21
br:
	switch aU + -18 {
	case 0:
		goto b
	default:
		goto t
	case 3:
		goto bf
	}
a3:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bs
	}
	aT = 21
bt:
	switch aT + -18 {
	case 0:
		goto b
	default:
		goto u
	case 3:
		goto bg
	}
a2:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bu
	}
	aS = 21
bv:
	switch aS + -18 {
	case 0:
		goto b
	default:
		goto v
	case 3:
		goto bh
	}
a1:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bw
	}
	aR = 21
bx:
	switch aR + -18 {
	case 0:
		goto b
	default:
		goto w
	case 3:
		goto bi
	}
a0:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto by
	}
	aQ = 21
bz:
	switch aQ + -18 {
	case 0:
		goto b
	default:
		goto x
	case 3:
		goto bj
	}
aZ:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bA
	}
	aP = 21
bB:
	switch aP + -18 {
	case 0:
		goto b
	default:
		goto y
	case 3:
		goto bk
	}
aY:
	if c == -1 {
		goto d
	}
	if c < 0 {
		goto bC
	}
	aO = 21
bD:
	switch aO + -18 {
	case 0:
		goto b
	default:
		goto z
	case 3:
		goto bl
	}
a7:
	aN = c ^ -2147483648
	goto a8
bC:
	aO = c ^ -2147483648
	goto bD
bA:
	aP = c ^ -2147483648
	goto bB
by:
	aQ = c ^ -2147483648
	goto bz
bw:
	aR = c ^ -2147483648
	goto bx
bu:
	aS = c ^ -2147483648
	goto bv
bs:
	aT = c ^ -2147483648
	goto bt
bq:
	aU = c ^ -2147483648
	goto br
bo:
	aV = c ^ -2147483648
	goto bp
bm:
	aW = c ^ -2147483648
	goto bn
aV:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if be == 0 {
		goto bE
	}
	bf = be
	V = bd
bF:
	Fn1061(m, V)
	a = m.M
	bg = bf + -1
	if bg != 0 {
		bf = bg
		V = V + 16
		goto bF
	}
bE:
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dM == 0 {
		goto l
	}
	p = bd
	goto o
aU:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn1061(m, bc)
	a = m.M
	p = bc
	goto o
aT:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dK == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	p = dL
	goto o
aS:
	dI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dI == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	p = dJ
	goto o
aQ:
	a7 = U ^ -2147483648
	goto aR
}
func Fn1265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, by, b, ab, V, C, bz, bA, bB, bC, at, bD, r, au, av, u int32
	var L, bE, p, aw, ax, bF, bG, bH, bI, bJ, ac, bK, bL, bM, bN, x int32
	var ay, bO, bP, az, bQ, aA, bR, bS, ad, D, ae, aB, bT, aC, y, bU int32
	var bV, aD, z, bW, bX, aE, aF, bY, aG, A, af, aH, N, aI, bZ, b0 int32
	var s, aJ, c, l, d, n, w, aK, aL, aM, aN, aO, aP, aQ, b1, b2 int32
	var b3, aR, b4, b5, b6, I, b7, b8, b9, ca, cb, cc, cd, J, ce, cf int32
	var cg, v, O, ch, q, aS, aT, ci, cj, ck, cl, cm, ag, cn, co, cp int32
	var cq, B, cr, cs, ct, cu, cv, cw, cx, aU, E, cy, cz, aV, W, cA int32
	var aW, aX, cB, cC, aY, F, aZ, a0, cD, cE, cF, cG, e, h, f, i int32
	var a1, cH, a2, X, cI, cJ, a3, G, cK, a4, a5, a6, a7, a8, a9, ba int32
	var bb, cL, bc, H, cM, P, Q, Y, bd, ah, be, bf, Z, bg, bh, cN int32
	var cO, t, bi, R, cP, K, ai, cQ, aj, bj, bk, bl, bm, aa, bn, cR int32
	var cS, cT, cU, bo, bp, bq, br, ak, bs, cV, S int32
	var T, bt, al, cW, cX, cY, cZ, am, an, ao, c0, ap, bu, bv, bw, o int64
	var j, bx, c1, c2, c3, c4, aq, ar, as, c5, g, k int64
	U = 0
	by = m.G0
	b = by - 160
	m.G0 = b
	Fn1250(m, b+16, l1)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V != -1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
s:
	m.G0 = b + 160
	return
r:
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	Fn1194(m, b+16, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bt == -1 {
		goto t
	}
	base.MemoryCopy(m, l0+12, b+28, int32(108))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj < 0 {
		goto u
	}
	bj = 21
v:
	switch bj {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
	case 12:
		goto w
	case 14:
		goto x
	case 17, 19:
		goto y
	case 20:
		goto z
	default:
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bl == 0 {
		goto A
	}
	bm = bl
	aa = bk
B:
	Fn1061(m, aa)
	a = m.M
	Fn1061(m, aa+16)
	a = m.M
	bn = bm + -1
	if bn != 0 {
		bm = bn
		aa = aa + 32
		goto B
	}
A:
	if aj == 0 {
		goto f
	}
	S = bk
h:
	Fn1867(m, S)
	a = m.M
f:
	goto s
t:
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	switch bz {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
i:
	r = base.I32_wrap_i64(T)
	Fn1868(m, C)
	a = m.M
	au = 0
	if V < au {
		goto E
	}
	av = 21
F:
	switch av + -20 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	cH = m.G0
	a2 = 16
	X = cH - a2
	m.G0 = X
	Fn1266(m, X, b)
	a = m.M
	cI = Fn1556(m, X, b+159, 1104264)
	a = m.M
	m.G0 = X + a2
	t = cI
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	bi = 16
	Fn1065(m, b+bi)
	a = m.M
	R = 64
	cP = m.G0
	K = cP - bi
	m.G0 = K
	ai = Fn1864(m, R)
	a = m.M
	if ai == 0 {
		goto I
	}
	base.MemoryCopy(m, ai, int32(1101778), R)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = R
	cQ = Fn1554(m, K+4)
	a = m.M
	m.G0 = K + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cQ
	goto m
D:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bC != 3 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.T0[bD].(func(*base.Module, int32))(m, at)
	a = m.M
	goto i
C:
	bA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bA == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn1868(m, bB)
	a = m.M
	goto i
n:
	Z = bf<<8 | be&252
	bg = Z + 12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh + -1
	if bh != 0 {
		t = ah
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cN != 0 {
		cO = *(*int32)(unsafe.Add(a, uint32(Z+4)))
		Fn1868(m, cO)
		a = m.M
	}
	Fn1868(m, Z)
	a = m.M
	t = ah
	goto b
j:
	bd = 3
	if Q&bd != bd {
		t = P
		goto b
	}
	ah = P
	be = Q
	bf = Y
	goto n
o:
	cL = m.G0
	bc = 16
	H = cL - bc
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(H))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(H)
	cM = Fn1273(m, 1060390, H+8)
	a = m.M
	m.G0 = H + bc
	P = cM
	Q = ba
	Y = bb
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6<<8 | a7&255
	base.MemoryCopy(m, l0, b+16, int32(120))
	goto m
J:
	if base.I32_wrap_i64(k)&1 == 0 {
		ba = e
		bb = f
		goto o
	}
	if e&255 != 0 {
		goto K
	}
	cJ = m.G0
	a3 = 16
	G = cJ - a3
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = 1101556
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(G)
	cK = Fn1273(m, 1060390, G+8)
	a = m.M
	m.G0 = G + a3
	t = cK
	goto b
L:
	if D&255 == 0 {
		t = aA
		goto b
	}
	a4 = aA
	a5 = bQ
	a6 = int32(uint32(D) >> 8)
	a7 = D
	a8 = base.I32_wrap_i64(int64(uint64(ap) >> 32))
	a9 = base.I32_wrap_i64(ap)
	goto p
H:
	if r != 0 {
		goto M
	}
	ba = au
	bb = U
	goto o
G:
	al = int64(uint64(T) >> 32)
	if al == 0 {
		goto N
	}
	u = b + 136
	L = 0
	bE = m.G0
	p = bE - 32
	m.G0 = p
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if aw < L {
		goto O
	}
	ax = 21
P:
	switch ax + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	default:
	}
	bF = Fn1166(m, r, p+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bF
	x = 1
c:
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	m.G0 = p + 32
	ay = 1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bO != ay {
		goto Y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = bP
	goto b
E:
	av = V ^ -2147483648
	goto F
Z:
	aE = r + base.I32_wrap_i64(al)<<4
	if aE == ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	aF = 4
	bY = m.G0
	aG = 32
	A = bY - aG
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = int32(uint32(aE-ad)>>(uint(aF)%32)) + ae
	bw = 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(bw)%64) | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(bw)%64) | base.I64_extend_i32_u(A+aF)
	af = Fn1273(m, 1049375, A+16)
	a = m.M
	m.G0 = A + aG
	aH = 3
	if D&aH != aH {
		t = af
		goto b
	}
	N = D & -4
	aI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aI + -1
	if aI != 0 {
		t = af
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if bZ != 0 {
		b0 = *(*int32)(unsafe.Add(a, uint32(N+4)))
		Fn1868(m, b0)
		a = m.M
	}
	Fn1868(m, N)
	a = m.M
	t = af
	goto b
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = bX
	goto b
N:
	bV = m.G0
	aD = 32
	z = bV - aD
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1103080
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	bv = 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(bv)%64) | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(bv)%64) | base.I64_extend_i32_u(z+4)
	bW = Fn1273(m, 1049375, z+16)
	a = m.M
	m.G0 = z + aD
	t = bW
	goto b
k:
	x = 0
	goto c
X:
	ao = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if -1 < ao {
		goto ab
	}
	bM = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ao
	bN = Fn1573(m, p+8, p+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bN
	x = 1
	goto c
W:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if -1 < ac {
		goto ac
	}
	bK = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_s(ac)
	bL = Fn1573(m, p+8, p+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bL
	x = 1
	goto c
V:
	an = int64(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if -1 < an {
		goto ad
	}
	bI = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = an
	bJ = Fn1573(m, p+8, p+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bJ
	x = 1
	goto c
U:
	am = int64(*(*int8)(unsafe.Add(a, uint32(r)+4)))
	if -1 < am {
		goto ae
	}
	bG = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = am
	bH = Fn1573(m, p+8, p+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bH
	x = 1
	goto c
T:
	cZ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cZ
	x = L
	goto c
S:
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(r)+4)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cY
	x = L
	goto c
R:
	cX = int64(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cX
	x = L
	goto c
Q:
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cW
	x = L
	goto c
O:
	ax = aw ^ -2147483648
	goto P
ae:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = am
	goto k
ad:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = an
	goto k
ac:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(ac)
	goto k
ab:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ao
	goto k
Y:
	az = r + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if al != 1 {
		goto af
	}
	ap = T
	ad = az
	D = 0
	ae = ay
ag:
	if D&255 != 0 {
		goto Z
	}
	aB = 1
	bT = m.G0
	aC = 32
	y = bT - aC
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 1103080
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aB
	bu = 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(bu)%64) | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(aB)<<(uint(bu)%64) | base.I64_extend_i32_u(y+4)
	bU = Fn1273(m, 1049375, y+16)
	a = m.M
	m.G0 = y + aC
	t = bU
	goto b
af:
	Fn1261(m, b+136, az)
	a = m.M
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bR == 0 {
		goto aa
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+140))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ap = c0
	ad = r + 32
	D = bS
	ae = 2
	goto ag
M:
	s = ab
	aJ = r << 5
	o = T
	j = 0
	c = 0
	l = U
	d = U
	n = U
ah:
	w = s + 16
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if aK < 0 {
		goto ai
	}
	aL = 21
aj:
	switch aL + -1 {
	case 0:
		goto ak
	default:
	case 3:
		goto al
	case 11:
		goto am
	case 12:
		goto an
	case 13:
		goto ao
	case 14:
		goto ap
	}
	cz = m.G0
	aV = 16
	W = cz - aV
	m.G0 = W
	Fn1266(m, W, s)
	a = m.M
	cA = Fn1556(m, W, b+159, 1104600)
	a = m.M
	m.G0 = W + aV
	P = cA
	Q = c
	Y = d
	goto j
a:
	a1 = aJ + -32
	if a1 == 0 {
		goto J
	}
	s = s + 32
	aJ = a1
	o = g
	j = k
	c = e
	l = h
	d = f
	n = i
	goto ah
g:
	if c&255 != 0 {
		goto aq
	}
	Fn1261(m, b+136, w)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if aX != 0 {
		goto ar
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = cB
	goto b
q:
	if aW == 2 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	goto g
as:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	g = c5
	k = 1
	e = c
	h = l
	f = d
	i = n
	goto a
at:
	cx = m.G0
	aU = 16
	E = cx - aU
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(E))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(E)
	cy = Fn1273(m, 1060410, E+8)
	a = m.M
	m.G0 = E + aU
	P = cy
	Q = c
	Y = d
	goto j
au:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ct != 110 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if cu != 97 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if cv != 109 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	if cw != 101 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	goto g
e:
	if j == 1 {
		goto at
	}
	v = b + 136
	O = 0
	ch = m.G0
	q = ch - 32
	m.G0 = q
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS < O {
		goto av
	}
	aT = 21
aw:
	switch aT + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	default:
	}
	ci = Fn1166(m, w, q+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ci
	B = 1
d:
	*(*int32)(unsafe.Add(a, uint32(v))) = B
	m.G0 = q + 32
	cr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cr == 0 {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	P = cs
	Q = c
	Y = d
	goto j
ap:
	J = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(s+8)))
	switch ce + -2 {
	case 0:
		goto aF
	default:
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	case 2:
		goto au
	}
ao:
	I = *(*int32)(unsafe.Add(a, uint32(s+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	switch b7 + -2 {
	case 0:
		goto aG
	default:
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	case 2:
		goto aH
	}
an:
	aR = *(*int32)(unsafe.Add(a, uint32(s+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	switch b4 + -2 {
	case 0:
		goto aI
	default:
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	case 2:
		goto aJ
	}
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(s+8)))
	b1 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	switch b1 + -2 {
	case 0:
		goto aK
	default:
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	case 2:
		goto aL
	}
al:
	bx = *(*int64)(unsafe.Add(a, uint32(s+8)))
	if bx == 0 {
		goto e
	}
	if bx == 1 {
		goto aM
	}
	aP = 2
aN:
	aW = aP
	goto q
ak:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s+4))))
	if aM == 0 {
		goto e
	}
	aN = 1
	if aM == aN {
		goto aO
	}
	aO = 2
aP:
	aW = aO
	goto q
ai:
	aL = aK ^ -2147483648
	goto aj
aO:
	aO = aN
	goto aP
aM:
	aP = 1
	goto aN
aL:
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if b3 == 1701667182 {
		goto g
	}
	g = o
	k = j
	e = c
	h = l
	f = d
	i = n
	goto a
aK:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if b2 == 25705 {
		goto e
	}
	g = o
	k = j
	e = c
	h = l
	f = d
	i = n
	goto a
aJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b6 == 1701667182 {
		goto g
	}
	g = o
	k = j
	e = c
	h = l
	f = d
	i = n
	goto a
aI:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if b5 == 25705 {
		goto e
	}
	g = o
	k = j
	e = c
	h = l
	f = d
	i = n
	goto a
aH:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ca != 110 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if cb != 97 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if cc != 109 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if cd == 101 {
		goto g
	}
	g = o
	k = j
	e = c
	h = l
	f = d
	i = n
	goto a
aG:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if b8 != 105 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if b9 == 100 {
		goto e
	}
	g = o
	k = j
	e = c
	h = l
	f = d
	i = n
	goto a
aF:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cf != 105 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if cg != 100 {
		g = o
		k = j
		e = c
		h = l
		f = d
		i = n
		goto a
	}
	goto e
l:
	B = 0
	goto d
aE:
	as = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if -1 < as {
		goto aQ
	}
	cp = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = as
	cq = Fn1573(m, q+8, q+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cq
	B = 1
	goto d
aD:
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if -1 < ag {
		goto aR
	}
	cn = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(cn)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_s(ag)
	co = Fn1573(m, q+8, q+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = co
	B = 1
	goto d
aC:
	ar = int64(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if -1 < ar {
		goto aS
	}
	cl = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(cl)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ar
	cm = Fn1573(m, q+8, q+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cm
	B = 1
	goto d
aB:
	aq = int64(*(*int8)(unsafe.Add(a, uint32(w)+4)))
	if -1 < aq {
		goto aT
	}
	cj = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(cj)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aq
	ck = Fn1573(m, q+8, q+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ck
	B = 1
	goto d
aA:
	c4 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = c4
	B = O
	goto d
az:
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(w)+4)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = c3
	B = O
	goto d
ay:
	c2 = int64(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = c2
	B = O
	goto d
ax:
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = c1
	B = O
	goto d
av:
	aT = aS ^ -2147483648
	goto aw
aT:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aq
	goto l
aS:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ar
	goto l
aR:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(ag)
	goto l
aQ:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = as
	goto l
ar:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+137)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+139)))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	g = o
	k = j
	e = aX
	h = cF
	f = cD | cE<<16
	i = cG
	goto a
aq:
	cC = m.G0
	aY = 16
	F = cC - aY
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(F))) = 1101556
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(F)
	aZ = Fn1273(m, 1060410, F+8)
	a = m.M
	m.G0 = F + aY
	a0 = 3
	if c&a0 == a0 {
		ah = aZ
		be = c
		bf = d
		goto n
	}
	t = aZ
	goto b
K:
	a4 = base.I32_wrap_i64(g)
	a5 = base.I32_wrap_i64(int64(uint64(g) >> 32))
	a6 = f & 16777215
	a7 = e
	a8 = h
	a9 = i
	goto p
I:
	Fn27(m, 1, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bq == 0 {
		goto aU
	}
	br = bq
	ak = bp
aV:
	Fn1061(m, ak)
	a = m.M
	bs = br + -1
	if bs != 0 {
		br = bs
		ak = ak + 16
		goto aV
	}
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cV == 0 {
		goto f
	}
	S = bp
	goto h
y:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1061(m, bo)
	a = m.M
	S = bo
	goto h
x:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cT == 0 {
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = cU
	goto h
w:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cR == 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = cS
	goto h
u:
	bj = aj ^ -2147483648
	goto v
}
func Fn1361(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, a7, b, a8, c, N, al, B, a9, f, am, ba, an, ao, O, bb int32
	var bc, bd, be, bf, ap, bg, P, aq, C, bh, g, ar, bi, as, at, Q int32
	var bj, bk, bl, bm, bn, q, r, D, bo, bp, bq, au, av, R, e, br int32
	var bs, aw, bt, S, bu, h, ax, bv, ay, az, T, bw, bx, by, bz, bA int32
	var s, t, aA, bB, bC, l, bD, aB, bE, bF, aC, bG, aD, aE, U, u int32
	var aF, bH, bI, n, bJ, E, bK, bL, aG, bM, aH, bN, v, w, V, W int32
	var bO, bP, aI, bQ, F, bR, i, aJ, bS, aK, aL, X, bT, bU, bV, bW int32
	var aM, bX, aN, aO, aP, bY, bZ, G, aQ, Y, Z, b0, aR, aS, aa, H int32
	var I, ab, x, b1, b2, aT, aU, ac, aV, b3, b4, o, b5, ad, ae, af int32
	var J, K, L, y, b6, j, aW, b7, aX, aY, ag, b8, b9, ca, cb, cc int32
	var ah, cd, ce, cf, aZ, a0, ai, k, cg, ch, ci, cj, a1, a2, aj, a3 int32
	var a4, a5, ck, a6, cl, ak, z, A, cm, d int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	p = 0
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(p)
	c = l0 + 12
	if a8 != 1 {
		goto z
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al == -1 {
		q = N
		r = p
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B != al {
		goto i
	}
	a9 = m.G0
	f = a9 - 16
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = am << 1
	ao = 8
	if uint32(ao) < uint32(an) {
		goto A
	}
	O = ao
B:
	Fn28(m, f+4, am, ba, O)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bb != 1 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, bc, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return d
d:
	W = V & 255
	if W == 101 {
		goto e
	}
	if W == 69 {
		goto e
	}
	if W == 46 {
		goto D
	}
	d = 0
	goto a
E:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b+8)))
	w = Fn1864(m, 20)
	a = m.M
	if w != 0 {
		goto F
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bK != 1 {
		goto G
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	V = bL
	goto d
H:
	aB = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bE != aB {
		goto I
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	U = aB
	u = bF
j:
	if U == 0 {
		E = u
		goto c
	}
	if 9 < uint32((u+-48)&255) {
		E = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	aF = b + 8
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto J
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	aA = b + 8
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto K
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b+8)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto M
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b+8)))
	s = Fn1864(m, 20)
	a = m.M
	if s != 0 {
		goto O
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if q&255 == 48 {
		goto H
	}
	if 8 < uint32((q+-49)&255) {
		goto k
	}
	D = r
f:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bo != 1 {
		goto P
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	R = 1
	e = bp
l:
	if R == 0 {
		E = e
		goto c
	}
	if 9 < uint32((e+-48)&255) {
		E = e
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bs)
	if br != 1 {
		D = e
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw == -1 {
		D = e
		goto f
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S != aw {
		goto m
	}
	bu = m.G0
	h = bu - 16
	m.G0 = h
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = ax << 1
	az = 8
	if uint32(az) < uint32(ay) {
		goto Q
	}
	T = az
R:
	Fn28(m, h+4, ax, bv, T)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bw != 1 {
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	by = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, bx, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ap = 24
	Fn1053(m, b+ap, l0+ap)
	a = m.M
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch bg + -254 {
	case 0:
		goto k
	case 1:
		goto T
	default:
		goto N
	}
i:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bf+B))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
	q = N
	r = B
	goto b
A:
	O = an
	goto B
C:
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = be
	m.G0 = f + 16
	goto i
T:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == -1 {
		q = P
		r = p
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C != aq {
		goto n
	}
	bh = m.G0
	g = bh - 16
	m.G0 = g
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = ar << 1
	at = 8
	if uint32(at) < uint32(as) {
		goto U
	}
	Q = at
V:
	Fn28(m, g+4, ar, bi, Q)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bj != 1 {
		goto W
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, bk, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bn+C))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + 1
	q = P
	r = C
	goto b
U:
	Q = as
	goto V
W:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bm
	m.G0 = g + 16
	goto n
P:
	Fn1053(m, b+24, l0+24)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch bq + -254 {
	case 0:
		R = 0
		e = D
		goto l
	case 1:
	default:
		goto L
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(au)
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(av)
	R = av
	e = au
	goto l
m:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bA+S))) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + 1
	D = e
	goto f
Q:
	T = ay
	goto R
S:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	m.G0 = h + 16
	goto m
X:
	d = s
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto X
Y:
	d = t
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto Y
Z:
	d = l
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bB
	bD = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bD
	cr = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cr
	goto Z
I:
	aC = 24
	Fn1053(m, b+aC, l0+aC)
	a = m.M
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch bG + -254 {
	case 0:
		U = 0
		u = r
		goto j
	case 1:
	default:
		goto E
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aD)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aE)
	U = aE
	u = aD
	goto j
aa:
	d = n
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bH
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bJ
	cs = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cs
	goto aa
G:
	aG = 24
	Fn1053(m, b+aG, l0+aG)
	a = m.M
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch bM + -254 {
	case 0:
		V = 0
		goto d
	case 1:
		goto ab
	default:
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b+8)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto ac
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aH)
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bN)
	V = aH
	goto d
ad:
	d = v
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto ad
ae:
	d = w
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto ae
e:
	cm = Fn1408(m, l0)
	a = m.M
	d = cm
	goto a
D:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bP)
	if bO != 1 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == -1 {
		goto o
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F != aI {
		goto p
	}
	bR = m.G0
	i = bR - 16
	m.G0 = i
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = aJ << 1
	aL = 8
	if uint32(aL) < uint32(aK) {
		goto af
	}
	X = aL
ag:
	Fn28(m, i+4, aJ, bS, X)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bT != 1 {
		goto ah
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, bU, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b+8)))
	A = Fn1864(m, 20)
	a = m.M
	if A != 0 {
		goto ai
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if aa == 0 {
		goto r
	}
	if 9 < uint32((I+-48)&255) {
		goto r
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b2)
	if b1 != 1 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT == -1 {
		goto s
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if ac != aT {
		goto aj
	}
	ad = 0
	ae = aU
	af = ac
t:
	J = ad
	K = I
	L = ae
	y = af
h:
	switch J {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
	ah = K
u:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if cd != 1 {
		goto am
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ai = 1
	k = ce
v:
	if ai == 0 {
		goto an
	}
	if uint32((k+-48)&255) < 10 {
		goto ao
	}
an:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if cg == 0 {
		goto ap
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ak = ch
w:
	if (ak|32)&255 == 101 {
		goto e
	}
	d = 0
	goto a
x:
	Fn1053(m, b+24, G)
	a = m.M
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch b0 + -254 {
	case 0:
		aa = 0
		H = G
		I = aQ
		ab = Y
		x = Z
		goto g
	case 1:
		goto aq
	default:
		goto q
	}
o:
	G = l0 + 24
	aQ = E
	Y = l0 + 16
	Z = l0 + 20
	goto x
p:
	aM = l0 + 20
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bX+F))) = uint8(bQ)
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F + aN
	aO = l0 + 24
	aP = l0 + 16
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bY == 0 {
		G = aO
		aQ = F
		Y = aP
		Z = aM
		goto x
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aa = aN
	H = aO
	I = bZ
	ab = aP
	x = aM
	goto g
af:
	X = aK
	goto ag
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bW
	m.G0 = i + 16
	goto p
aq:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aR)
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aS)
	aa = aS
	H = G
	I = aR
	ab = Y
	x = Z
	goto g
s:
	ad = 2
	ae = p
	af = p
	goto t
aj:
	ad = 1
	ae = aU
	af = ac
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	aV = b + 8
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = Fn1864(m, 20)
	a = m.M
	if o != 0 {
		goto ar
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	d = o
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b3
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b5
	cx = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cx
	goto as
at:
	J = 0
	K = k
	L = a2
	y = aj
	goto h
au:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b+8)))
	z = Fn1864(m, 20)
	a = m.M
	if z != 0 {
		goto av
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn1053(m, b+24, H)
	a = m.M
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch ck + -254 {
	case 0:
		ak = 0
		goto w
	case 1:
		goto aw
	default:
		goto au
	}
y:
	J = 1
	K = a3
	L = a4
	y = a5
	goto h
al:
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*uint8)(unsafe.Add(a, uint32(cc+y))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	J = 2
	goto h
ak:
	b6 = m.G0
	j = b6 - 16
	m.G0 = j
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = aW << 1
	aY = 8
	if uint32(aY) < uint32(aX) {
		goto ax
	}
	ag = aY
ay:
	Fn28(m, j+4, aW, b7, ag)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b8 != 1 {
		goto az
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, b9, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	a3 = K
	a4 = L
	a5 = y
	goto y
ax:
	ag = aX
	goto ay
az:
	cb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cb
	m.G0 = j + 16
	goto aA
aB:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == a1 {
		goto at
	}
	a3 = k
	a4 = a2
	a5 = aj
	goto y
am:
	Fn1053(m, b+24, H)
	a = m.M
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch cf + -254 {
	case 0:
		ai = 0
		k = ah
		goto v
	case 1:
	default:
		goto q
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aZ)
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(a0)
	ai = a0
	k = aZ
	goto v
ao:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cj)
	if ci != 1 {
		ah = k
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 == -1 {
		ah = k
		goto u
	}
	goto aB
aw:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(a6)
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cl)
	ak = a6
	goto w
aC:
	d = z
	goto a
av:
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto aC
aD:
	d = A
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto aD
}
func Fn1393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aM, b, ag, aN, aO, B, aP, C, D, V, ah, k, c, aQ, aR, ai int32
	var W, aS, v, E, aj, aT, aU, g, aV, F, aW, G, p, ak, al, am int32
	var an, l, d, aX, aY, ao, X, aZ, w, H, ap, a0, a1, h, a2, I int32
	var a3, J, q, aq, ar, as, r, a4, at, K, au, x, y, av, Y, s int32
	var a5, aw, L, n, N, O, ax, e, a6, a7, ay, Z, a8, z, P, az int32
	var a9, ba, i, bb, Q, bc, R, t, aA, aB, aC, aa, aD, aE, ab, ac int32
	var aF, o, f, bd, be, aG, ad, bf, A, S, aH, bg, bh, j, bi, T int32
	var bj, U, u, aI, aJ, aK, bk, ae, bl, af, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, aL, bB int64
	var bC, bD, bE, bF, bG, bH, bI int64
	aM = m.G0
	b = aM - 48
	m.G0 = b
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ag {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aF = 4
	o = l0 + aF
	f = l1 + aF
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bd&3 + -1 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = be
	bG = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bG
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	m.G0 = b + 48
	return
y:
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1632(m, 120, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn34(m, 8, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn34(m, 8, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn34(m, 4, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ae = Fn1865(m, 120)
	a = m.M
	if ae == 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1411(m, ae, bl)
	a = m.M
	af = Fn1865(m, 40)
	a = m.M
	if af == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1393(m, af, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bI
	goto a
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1393(m, ac, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	goto a
u:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		goto E
	}
	ab = 8
g:
	ac = Fn1865(m, 40)
	a = m.M
	if ac != 0 {
		goto D
	}
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	an = 4
	l = l0 + an
	d = l1 + an
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aX&3 + -1 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aY
	bt = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bt
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if r != 0 {
		goto H
	}
	Y = 8
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	goto a
s:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ah = 4
	k = l0 + ah
	c = l1 + ah
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aQ&3 + -1 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aR
	bq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bq
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	goto a
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if B != 0 {
		goto K
	}
	V = 4
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	goto a
q:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aN)
	goto a
K:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	C = B << 2
	D = Fn1865(m, C)
	a = m.M
	if D == 0 {
		goto C
	}
	if C == 0 {
		V = D
		goto k
	}
	base.MemoryCopy(m, D, aP, C)
	V = D
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	goto j
b:
	p = Fn1864(m, 16)
	a = m.M
	if p != 0 {
		goto L
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aW
	br = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = br
	goto j
J:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	W = ai ^ 3
	aS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = aS
N:
	if 4294967293 < uint32(v) {
		goto O
	}
	E = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if E == v {
		goto P
	}
	aj = E
Q:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aj
	if E != v {
		v = E
		goto N
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = ai
	al = aU
	am = aT
	goto l
O:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 0 {
		goto R
	}
	G = 1
	goto b
P:
	aj = v + 1
	goto Q
R:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = Fn1864(m, g)
	a = m.M
	if F == 0 {
		goto M
	}
	if g == 0 {
		G = F
		goto b
	}
	base.MemoryCopy(m, F, aV, g)
	G = F
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	ak = p | 3
	al = G
	am = g
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	goto h
c:
	q = Fn1864(m, 16)
	a = m.M
	if q != 0 {
		goto S
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a3
	bu = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bu
	goto h
G:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	X = ao ^ 3
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = aZ
U:
	if 4294967293 < uint32(w) {
		goto V
	}
	H = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if H == w {
		goto W
	}
	ap = H
X:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ap
	if H != w {
		w = H
		goto U
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = ao
	ar = a1
	as = a0
	goto m
V:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto Y
	}
	J = 1
	goto c
W:
	ap = w + 1
	goto X
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = Fn1864(m, h)
	a = m.M
	if I == 0 {
		goto T
	}
	if h == 0 {
		J = I
		goto c
	}
	base.MemoryCopy(m, I, a2, h)
	J = I
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	aq = q | 3
	ar = J
	as = h
	goto m
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = r * 40
	K = Fn1865(m, at)
	a = m.M
	if K == 0 {
		goto B
	}
	au = r
	x = 0
Z:
	if r*40 == x {
		Y = K
		goto i
	}
	Fn1393(m, b+8, a4+x)
	a = m.M
	y = K + x
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = bz
	av = au + -1
	if av != 0 {
		au = av
		x = x + 40
		goto Z
	}
	Y = K
	goto i
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = s * 24
	L = Fn1865(m, aw)
	a = m.M
	if L == 0 {
		goto A
	}
	n = b + 16
	N = 0
	O = a5
	ax = s
aa:
	if s*24 == N {
		ab = L
		goto g
	}
	aL = *(*int64)(unsafe.Add(a, uint32(O)))
	e = O + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch a6&3 + -1 {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a7
	bB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bB
n:
	aa = L + N
	*(*int64)(unsafe.Add(a, uint32(aa))) = aL
	bD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aD = 24
	aE = ax + -1
	if aE != 0 {
		N = N + aD
		O = O + aD
		ax = aE
		goto aa
	}
	ab = L
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	goto n
d:
	t = Fn1864(m, 16)
	a = m.M
	if t != 0 {
		goto ad
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn27(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bc
	bC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bC
	goto n
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = ay ^ 3
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = a8
af:
	if 4294967293 < uint32(z) {
		goto ag
	}
	P = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if P == z {
		goto ah
	}
	az = P
ai:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	if P != z {
		z = P
		goto af
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = ay
	aB = ba
	aC = a9
	goto o
ag:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		goto aj
	}
	R = 1
	goto d
ah:
	az = z + 1
	goto ai
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = Fn1864(m, i)
	a = m.M
	if Q == 0 {
		goto ae
	}
	if i == 0 {
		R = Q
		goto d
	}
	base.MemoryCopy(m, Q, bb, i)
	R = Q
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	aA = t | 3
	aB = R
	aC = i
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	goto f
e:
	u = Fn1864(m, 16)
	a = m.M
	if u != 0 {
		goto ak
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bj
	bH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bH
	goto f
x:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = aG ^ 3
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = bf
am:
	if 4294967293 < uint32(A) {
		goto an
	}
	S = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if S == A {
		goto ao
	}
	aH = S
ap:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aH
	if S != A {
		A = S
		goto am
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = aG
	aJ = bh
	aK = bg
	goto p
an:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j != 0 {
		goto aq
	}
	U = 1
	goto e
ao:
	aH = A + 1
	goto ap
aq:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = Fn1864(m, j)
	a = m.M
	if T == 0 {
		goto al
	}
	if j == 0 {
		U = T
		goto e
	}
	base.MemoryCopy(m, T, bi, j)
	U = T
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	aI = u | 3
	aJ = U
	aK = j
	goto p
}
func Fn1411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, aH, b, k, d, aI, aJ, Y, J, aK, s, x, Z, aL, aM, f int32
	var aN, y, aO, z, o, aa, ab, ac, aP, ad, g, t, ae, aQ, K, A int32
	var l, u, B, af, e, aR, aS, ag, L, aT, v, C, ah, aU, aV, h int32
	var aW, D, aX, E, p, ai, aj, ak, i, al, am, an, N, O, ao, ap int32
	var aY, q, aZ, aq, P, ar, F, Q, c, n, a0, a1, as, R, a2, w int32
	var G, at, a3, a4, j, a5, H, a6, I, r, au, av, aw, a7, ax, ay int32
	var az, a8 int32
	var S, a9, ba, bb, T, aA, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, U, aB, aC, V, W, aD, aE, bn, bo, bp, aF, aG, bq, br, bs int64
	var bt, bu, bv, bw, bx int64
	X = 0
	S = 0
	aH = m.G0
	b = aH - 144
	m.G0 = b
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	k = b + 12
	d = l1 + 100
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aI&3 + -1 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aJ
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ba
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	Fn1393(m, b+24, l1+40)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch ad + 1 {
	default:
		aD = S
		aE = S
		ao = X
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
s:
	ap = -1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aY != ap {
		goto t
	}
	az = ap
	aG = S
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = a9
	bq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = bq
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a8
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(aP)
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	m.G0 = b + 144
	return
g:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	goto f
a:
	o = Fn1864(m, 16)
	a = m.M
	if o != 0 {
		goto v
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aO
	bb = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bb
	goto f
o:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	J = Y ^ 3
	aK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = aK
x:
	if 4294967293 < uint32(s) {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if x == s {
		goto z
	}
	Z = x
A:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Z
	if x != s {
		s = x
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = Y
	ab = aM
	ac = aL
	goto g
y:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto B
	}
	z = 1
	goto a
z:
	Z = s + 1
	goto A
B:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = Fn1864(m, f)
	a = m.M
	if y == 0 {
		goto w
	}
	if f == 0 {
		z = y
		goto a
	}
	base.MemoryCopy(m, y, aN, f)
	z = y
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	aa = o | 3
	ab = z
	ac = f
	goto g
b:
	aD = V
	aE = W<<32 | base.I64_extend_i32_u(N)
	ao = O
	goto s
h:
	V = aB
	W = aC
	N = an
	O = X
	goto b
r:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aB = U
	aC = int64(uint64(U) >> 32)
	an = base.I32_wrap_i64(U)
	goto h
q:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = g << 6
	ae = 0
	if 67108863 < uint32(g) {
		A = ae
		goto c
	}
	if 2147483640 < uint32(t) {
		A = ae
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if t != 0 {
		goto C
	}
	V = aA
	W = base.I64_extend_i32_u(g)
	N = 8
	O = g
	goto b
p:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aB = T
	aC = int64(uint64(T) >> 32)
	an = base.I32_wrap_i64(T)
	goto h
D:
	if g == 0 {
		goto i
	}
	l = b + 88
	u = aQ
	B = 0
	af = g
E:
	if t == B {
		goto i
	}
	bc = *(*int64)(unsafe.Add(a, uint32(u)))
	e = u + 8
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aR&3 + -1 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aS
	bd = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bd
j:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	Fn1393(m, b+104, u+24)
	a = m.M
	i = K + B
	bf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(i))) = bm
	al = 64
	am = af + -1
	if am != 0 {
		u = u + al
		B = B + al
		af = am
		goto E
	}
i:
	V = aA
	W = base.I64_extend_i32_u(g)
	N = K
	O = g
	goto b
c:
	if A == 0 {
		goto H
	}
	Fn34(m, A, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = Fn1865(m, t)
	a = m.M
	if K != 0 {
		goto D
	}
	A = 8
	goto c
H:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	goto j
d:
	p = Fn1864(m, 16)
	a = m.M
	if p != 0 {
		goto I
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aX
	be = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = be
	goto j
G:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	L = ag ^ 3
	aT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = aT
K:
	if 4294967293 < uint32(v) {
		goto L
	}
	C = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if C == v {
		goto M
	}
	ah = C
N:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	if C != v {
		v = C
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = ag
	aj = aV
	ak = aU
	goto k
L:
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto O
	}
	E = 1
	goto d
M:
	ah = v + 1
	goto N
O:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = Fn1864(m, h)
	a = m.M
	if D == 0 {
		goto J
	}
	if h == 0 {
		E = D
		goto d
	}
	base.MemoryCopy(m, D, aW, h)
	E = D
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	ai = p | 3
	aj = E
	ak = h
	goto k
P:
	Fn34(m, 4, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if q != 0 {
		goto Q
	}
	aF = 4
R:
	az = q
	aG = aF | base.I64_extend_i32_u(q)<<32
	goto u
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = q * 12
	P = Fn1865(m, aq)
	a = m.M
	if P == 0 {
		goto P
	}
	ar = q
	F = P
	Q = q * 12
	c = aZ
S:
	if Q == 0 {
		goto T
	}
	n = b + 68
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a0&3 + -1 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a1
	bn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bn
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a7
	bp = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(F))) = bp
	ax = 12
	ay = ar + -1
	if ay != 0 {
		ar = ay
		F = F + ax
		Q = Q + -12
		c = c + ax
		goto S
	}
T:
	aF = base.I64_extend_i32_u(P)
	goto R
m:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	goto l
e:
	r = Fn1864(m, 16)
	a = m.M
	if r != 0 {
		goto W
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	bo = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bo
	goto l
V:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	R = as ^ 3
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = a2
Y:
	if 4294967293 < uint32(w) {
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if G == w {
		goto aa
	}
	at = G
ab:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	if G != w {
		w = G
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = as
	av = a4
	aw = a3
	goto m
Z:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto ac
	}
	I = 1
	goto e
aa:
	at = w + 1
	goto ab
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = Fn1864(m, j)
	a = m.M
	if H == 0 {
		goto X
	}
	if j == 0 {
		I = H
		goto e
	}
	base.MemoryCopy(m, H, a5, j)
	I = H
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	au = r | 3
	av = I
	aw = j
	goto m
}
func Fn1669(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bm, b, w, al, bn, bo, bp, e, bq, br, o, bs, bt, bu, bv, bw int32
	var bx, by, N, am, c, O, an, bz, bA, ao, x, l, bB, bC, bD, ap int32
	var aq, f, P, bE, ar, p, bF, as, y, z, at, bG, bH, bI, q, Q int32
	var au, bJ, bK, av, bL, bM, aw, bN, g, ax, bO, bP, h, R, bQ, ay int32
	var r, bR, az, A, B, aA, bS, bT, bU, s, S, aB, bV, bW, aC, bX int32
	var bY, aD, bZ, C, aE, D, T, U, E, aF, b0, k, V, aG, W, aH int32
	var b1, aI, X, Y, b2, b3, b4, b5, b6, b7, F, Z, G, aa, i, ab int32
	var b8, aJ, t, b9, aK, H, I, aL, ca, cb, cc, u, ac, aM, cd, ce int32
	var aN, cf, cg, aO, ch, ci, aP, aQ, J, ad, aR, aS, aT, ae, aU, af int32
	var v, n, d, cj, ck, cl, aV, cm, cn, aW, co, cp, cq, aX, K, aY int32
	var aZ, a0, a1, a2, j, a3, cr, a4, a5, a6, a7, cs, ct, a8, cu, a9 int32
	var ba, bb, bc, bd, cv, cw, be, cx, cy, cz, cA, cB, cC int32
	var cD, bf, cE, ag, cF, cG, cH, cI, cJ, bg, cK, ah, cL, cM, cN, cO int64
	var cP, bh, cQ, ai, aj, cR, cS, cT, cU, bi, L, bj, ak, bk, bl int64
	_, _, _, _, _ = br, bw, bB, cn, cw
	bm = m.G0
	b = bm - 128
	m.G0 = b
	if l1&1 != 0 {
		goto z
	}
	w = -2
d:
	al = 83894272
	if w == -2 {
		goto A
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bn != 47 {
		goto B
	}
A:
	bo = Fn1804(m, l3, al, 0)
	a = m.M
	e = bo
C:
	if e != -1 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, _consts[35]))
	if bq == 1126152 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1126152
E:
	br = 0
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	bs = *(*int32)(unsafe.Add(a, _consts[35]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	bu = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bu != 0 {
		goto d
	}
	if o == 54 {
		goto F
	}
	if o != 32 {
		goto G
	}
F:
	if l1 != 1 {
		goto H
	}
	bv = Fn1800(m, l2, l3)
	a = m.M
	if bv != -1 {
		goto I
	}
	bw = 0
	cD = int64(*(*uint32)(unsafe.Add(a, _consts[36])))
	bx = *(*int32)(unsafe.Add(a, _consts[35]))
	if bx == 1126152 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1126152
J:
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD << 32
a:
	m.G0 = b + 128
	return
z:
	w = l2
	goto d
c:
	cv = Fn1801(m, w, l3)
	a = m.M
	if cv != -1 {
		goto e
	}
	cw = 0
	be = *(*int32)(unsafe.Add(a, _consts[36]))
	cx = *(*int32)(unsafe.Add(a, _consts[35]))
	if cx == 1126152 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1126152
K:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[35]))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	if cB&255 == cy {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(be) << 32
	goto a
f:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + -1
	if aT != 1 {
		goto L
	}
	Fn1660(m, b+80)
	a = m.M
L:
	ae = aR << 5
	aU = b + 112
	af = b + 100
	v = 0
M:
	n = J + v
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int64)(unsafe.Add(a, uint32(n+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cj
	cR = *(*int64)(unsafe.Add(a, uint32(n+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(n+12)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cS
	if d != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
g:
	if ae+-32 == v {
		goto O
	}
	a2 = int32(uint32(ae-v+-32) >> 5)
	j = n + 56
P:
	a3 = j + -24
	cr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cr == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5 + -1
	if a5 != 1 {
		goto R
	}
	Fn1660(m, j)
	a = m.M
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	cs = *(*int32)(unsafe.Add(a, uint32(j+-20)))
	if cs != a7 {
		Fn1868(m, a6)
		a = m.M
	}
h:
	a9 = a2 + -1
	if a9 != 0 {
		a2 = a9
		j = j + 32
		goto P
	}
O:
	if ad == 0 {
		goto a
	}
	Fn1868(m, J)
	a = m.M
	goto a
S:
	Fn34(m, 8, 128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(o) << 32
	goto a
D:
	am = 0
	c = Fn1864(m, 40)
	a = m.M
	if c == am {
		ao = am
		goto i
	}
	O = Fn1864(m, 4096)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	if O != 0 {
		goto T
	}
	Fn1867(m, c)
	a = m.M
	x = 0
j:
	if x == 0 {
		goto U
	}
	l = Fn1865(m, 24)
	a = m.M
	if l != 0 {
		goto V
	}
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bp = Fn1794(m, w, l3, al)
	a = m.M
	e = bp
	goto C
G:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(N)
	goto a
I:
	by = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(by)
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	f = b + 40
	P = b + 20
	bf = 0
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if bE != 0 {
		ag = bf
		goto k
	}
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = ar
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	as = Fn1766(m, bF)
	a = m.M
	if as == ar {
		goto l
	}
	y = as
W:
	z = y + 9
	at = Fn1857(m, z)
	a = m.M
	switch at + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
m:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	cE = *(*int64)(unsafe.Add(a, uint32(y)))
	q = at + 1
	Q = Fn1864(m, q)
	a = m.M
	if Q == 0 {
		goto Z
	}
	if q == 0 {
		goto aa
	}
	base.MemoryCopy(m, Q, z, q)
aa:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
	if au < 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = p
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
ac:
	ag = 1
k:
	*(*int64)(unsafe.Add(a, uint32(f))) = ag
	cF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cF != 1 {
		goto ad
	}
	g = Fn1865(m, 128)
	a = m.M
	if g == 0 {
		goto S
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	h = b + 88
	R = b + 80
	bg = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if bQ != 0 {
		ah = bg
		goto n
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = ay
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+20))
	az = Fn1766(m, bR)
	a = m.M
	if az == ay {
		goto o
	}
	A = az
ae:
	B = A + 9
	aA = Fn1857(m, B)
	a = m.M
	switch aA + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
p:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	cK = *(*int64)(unsafe.Add(a, uint32(A)))
	s = aA + 1
	S = Fn1864(m, s)
	a = m.M
	if S == 0 {
		goto ah
	}
	if s == 0 {
		goto ai
	}
	base.MemoryCopy(m, S, B, s)
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
	if aB < 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
ak:
	ah = 1
n:
	*(*int64)(unsafe.Add(a, uint32(h))) = ah
	cL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if cL == 1 {
		goto al
	}
	J = g
	ad = ax
	aR = 1
	goto f
U:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[36]))
	bD = *(*int32)(unsafe.Add(a, _consts[35]))
	if bD == 1126152 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1126152
am:
	Fn1811(m)
	a = m.M
	ap = Fn1779(m, e)
	a = m.M
	if ap != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	x = ao
	goto j
T:
	an = Fn1784(m, e, O, 4096, 0, c+28)
	a = m.M
	if an != 0 {
		bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
		Fn1867(m, bz)
		a = m.M
		Fn1867(m, c)
		a = m.M
		bA = 0
		*(*int32)(unsafe.Add(a, _consts[36])) = an
		x = bA
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	ao = c
	goto i
an:
	*(*int32)(unsafe.Add(a, _consts[36])) = ap
	goto ao
l:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+4)) = uint8(bL)
	bM = 0
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	if aw == bM {
		ag = bf
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, _consts[35]))
	if bN == 1126152 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1126152
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = base.I64_extend_i32_u(aw) << 32
	goto ac
q:
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	av = Fn1766(m, bK)
	a = m.M
	if av != 0 {
		y = av
		goto W
	}
	goto l
Y:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if bH == 11822 {
		goto q
	}
	goto m
X:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bG != 46 {
		goto m
	}
	goto q
Z:
	Fn34(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + -1
	if aQ != 1 {
		goto c
	}
	Fn1660(m, b+20)
	a = m.M
	goto c
o:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(bX)
	bY = 0
	aD = *(*int32)(unsafe.Add(a, _consts[36]))
	if aD == bY {
		ah = bg
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[35]))
	if bZ == 1126152 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1126152
aq:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = base.I64_extend_i32_u(aD) << 32
	goto ak
r:
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aC = Fn1766(m, bW)
	a = m.M
	if aC != 0 {
		A = aC
		goto ae
	}
	goto o
ag:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if bT == 11822 {
		goto r
	}
	goto p
af:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bS != 46 {
		goto p
	}
	goto r
ah:
	Fn34(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	C = b + 96
	aE = g
	D = 4
	T = 1
	U = 32
ar:
	if T != D {
		F = aE
		Z = D
		goto s
	}
	E = b + 28
	aF = 1
	b0 = m.G0
	k = b0 - 16
	m.G0 = k
	V = aF + D
	if uint32(aF) <= uint32(V) {
		goto as
	}
	aG = 0
	Fn27(m, aG, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	G = F + U
	cM = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(G))) = cP
	aa = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	i = b + 88
	ab = b + 80
	bh = 0
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if b8 != 0 {
		ai = bh
		goto t
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aJ
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aK = Fn1766(m, b9)
	a = m.M
	if aK == aJ {
		goto u
	}
	H = aK
at:
	I = H + 9
	aL = Fn1857(m, I)
	a = m.M
	switch aL + -1 {
	case 0:
		goto au
	case 1:
		goto av
	default:
	}
v:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	cQ = *(*int64)(unsafe.Add(a, uint32(H)))
	u = aL + 1
	ac = Fn1864(m, u)
	a = m.M
	if ac == 0 {
		goto aw
	}
	if u == 0 {
		goto ax
	}
	base.MemoryCopy(m, ac, I, u)
ax:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aM + 1
	if aM < 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = t
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(cc)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
az:
	ai = 1
t:
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	ci = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ci == 0 {
		J = F
		ad = Z
		aR = aa
		goto f
	}
	aE = F
	D = Z
	T = aa
	U = U + 32
	goto ar
aA:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = b7
	Z = b6
	goto s
as:
	W = 4
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aI = aH << 1
	if uint32(V) < uint32(aI) {
		goto aB
	}
	X = V
aC:
	if uint32(X) < uint32(W) {
		goto aD
	}
	Y = X
aE:
	Fn1617(m, k+W, aH, b1, Y, 8, 32)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b2 != 1 {
		goto aF
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, b3, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	X = aI
	goto aC
aD:
	Y = W
	goto aE
aF:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b5
	m.G0 = k + 16
	goto aA
u:
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+4)) = uint8(cf)
	cg = 0
	aO = *(*int32)(unsafe.Add(a, _consts[36]))
	if aO == cg {
		ai = bh
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, _consts[35]))
	if ch == 1126152 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1126152
aG:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = base.I64_extend_i32_u(aO) << 32
	goto az
w:
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aN = Fn1766(m, ce)
	a = m.M
	if aN != 0 {
		H = aN
		goto at
	}
	goto u
av:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if cb == 11822 {
		goto w
	}
	goto v
au:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ca != 46 {
		goto v
	}
	goto w
aw:
	Fn34(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if ad == 0 {
		goto c
	}
	Fn1868(m, J)
	a = m.M
	goto c
b:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb + -1
	if bb != 1 {
		goto aI
	}
	Fn1660(m, aU)
	a = m.M
aI:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bc)
	if aV != bc {
		Fn1868(m, d)
		a = m.M
	}
	bd = v + 32
	if ae != bd {
		v = bd
		goto M
	}
	goto aH
N:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ck
	cT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(af))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aj
	aV = base.I32_wrap_i64(aj)
	switch cl {
	case 0:
		goto aJ
	default:
	case 3:
		goto aK
	}
	cm = Fn1800(m, e, d)
	a = m.M
	if cm != -1 {
		goto b
	}
	cn = 0
	aW = *(*int32)(unsafe.Add(a, _consts[36]))
	bi = 0
	co = *(*int32)(unsafe.Add(a, _consts[35]))
	if co == 1126152 {
		K = aW
		ak = bi
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1126152
	K = aW
	ak = bi
x:
	if K == 44 {
		goto b
	}
	bk = 0
	aY = K
	bl = ak
aL:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 + -1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(aY)<<32 | bl + bk&255
	if a0 != 1 {
		goto aM
	}
	Fn1660(m, aU)
	a = m.M
aM:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a1)
	if aV == a1 {
		goto g
	}
	Fn1868(m, d)
	a = m.M
	goto g
y:
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bj = L & 4294967040
	aX = base.I32_wrap_i64(int64(uint64(L) >> 32))
	switch base.I32_wrap_i64(L) & 255 {
	case 0:
		K = aX
		ak = bj
		goto x
	case 1, 2, 3:
		bk = L
		aY = aX
		bl = bj
		goto aL
	default:
		goto b
	}
aK:
	Fn1682(m, b+40, 1, e, d)
	a = m.M
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cq == 255 {
		goto b
	}
	goto y
aJ:
	Fn1682(m, b+40, 1, e, d)
	a = m.M
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cp != 255 {
		goto y
	}
	goto b
Q:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j+-20))))
	if ct != 3 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	cu = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	m.T0[cu].(func(*base.Module, int32))(m, a8)
	a = m.M
	goto h
e:
	cC = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cC)
	goto a
}
func Fn1868(m *base.Module, l0 int32) {
	a := m.M
	var Q, y, B, C, d, z, c, aK, h, aL, j, D, aM, aN, r, R int32
	var S, T, U, V, k, s, E, t, W, X, Y, Z, f, aa, ab, aO int32
	var aP, aQ, aR, F, G, e, b, p, aS, aT, aU, ac, aV, ad, ae, aW int32
	var aX, A, u, l, H, aY, aZ, v, af, ag, ah, ai, aj, n, w, I int32
	var x, ak, al, g, am, an, a0, a1, a2, a3, J, K, i, L, ao, ap int32
	var aq, a4, N, ar, as, q, O, at, au, av, a5, P, o, a6, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, a7, a8, aH, aI, aJ int32
	_, _, _, _, _, _, _ = aM, aP, aT, aW, aY, a1, a7
	if l0 == 0 {
		goto c
	}
	Q = -8
	y = l0 + Q
	B = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	C = B & Q
	d = y + C
	if B&1 != 0 {
		e = C
		b = y
		goto a
	}
	if B&2 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = y - z
	aK = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(c) < uint32(aK) {
		goto c
	}
	h = z + C
	aL = *(*int32)(unsafe.Add(a, _consts[38]))
	if c == aL {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(z) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != D {
		goto m
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = aN & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	e = h
	b = c
a:
	if uint32(d) <= uint32(b) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&1 == 0 {
		goto c
	}
	if p&2 != 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, _consts[40]))
	if d != aS {
		goto o
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	aU = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = aU + e
	*(*int32)(unsafe.Add(a, _consts[41])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aV = *(*int32)(unsafe.Add(a, _consts[38]))
	if b == aV {
		ad = 0
		*(*int32)(unsafe.Add(a, _consts[42])) = ad
		*(*int32)(unsafe.Add(a, _consts[38])) = ad
		return
	}
c:
	return
d:
	if r == 0 {
		e = h
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	if c != aO {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43]))) = f
	if f != 0 {
		goto f
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aQ & base.I32_rotl(int32(-2), aa)
	e = h
	b = c
	goto a
q:
	f = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	e = h
	b = c
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[42])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		R = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
		f = j
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S == 0 {
		goto r
	}
	U = S
	V = c + 20
s:
	s = U
	t = V
	k = s
	E = t
g:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		s = W
		t = k + 20
		k = s
		E = t
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X != 0 {
		s = X
		t = k + 16
		k = s
		E = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	f = k
	goto d
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto q
	}
	U = T
	V = c + 16
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = f
	e = h
	b = c
	goto a
p:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
v:
	if f == 0 {
		e = h
		b = c
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
	goto v
h:
	if 255 < uint32(i) {
		goto w
	}
	L = i & 248
	ao = L + 1137988
	ap = *(*int32)(unsafe.Add(a, _consts[39]))
	aq = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if ap&aq != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = int32(int64(ap) | int64(aq))
	N = ao
y:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ae {
		i = u
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = u
	return
e:
	if v == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[43])))
	if d != a0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[43]))) = g
	if g != 0 {
		goto i
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = a2 & base.I32_rotl(int32(-2), am)
	goto b
A:
	g = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto h
o:
	ae = *(*int32)(unsafe.Add(a, _consts[38]))
	if d == ae {
		aW = 0
		*(*int32)(unsafe.Add(a, _consts[38])) = b
		aX = *(*int32)(unsafe.Add(a, _consts[42]))
		A = aX + e
		*(*int32)(unsafe.Add(a, _consts[42])) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
		*(*int32)(unsafe.Add(a, uint32(b+A))) = A
		return
	}
	u = p&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(p) {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != H {
		goto C
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = aZ & base.I32_rotl(int32(-2), int32(uint32(p)>>3))
	goto b
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	g = l
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag == 0 {
		goto E
	}
	ai = ag
	aj = d + 20
F:
	w = ai
	x = aj
	n = w
	I = x
j:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ak != 0 {
		w = ak
		x = n + 20
		n = w
		I = x
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if al != 0 {
		w = al
		x = n + 16
		n = w
		I = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	g = n
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto A
	}
	ai = ah
	aj = d + 16
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
G:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = g
	goto b
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a3 != d {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
I:
	if g == 0 {
		goto b
	}
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	goto I
w:
	if 16777215 < uint32(i) {
		q = 31
		goto J
	}
	ar = base.I32_clz(int32(uint32(i) >> 8))
	as = 1
	q = int32(uint32(i)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	O = q << 2
	at = *(*int32)(unsafe.Add(a, _consts[44]))
	au = int32(1) << (uint(q) % 32)
	if at&au != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43]))) = b
	*(*int32)(unsafe.Add(a, _consts[44])) = int32(int64(at) | int64(au))
	ay = 8
	az = 24
	aA = O + 1138252
L:
	aC = ay
	aD = az
	aE = b
	aF = b
	aG = aA
M:
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b+aC))) = aE
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[46]))
	aH = -1
	aI = a8 + aH
	if aI != 0 {
		goto N
	}
	aJ = aH
O:
	*(*int32)(unsafe.Add(a, _consts[46])) = aJ
	goto c
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	N = a4
	goto y
P:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aC = 24
	aD = 8
	aE = 0
	aF = o
	aG = aB
	goto M
K:
	if q == 31 {
		goto Q
	}
	av = 25 - int32(uint32(q)>>1)
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	P = i << (uint(av) % 32)
	o = a5
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6&-8 == i {
		goto P
	}
	aw = o + int32(uint32(P)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		P = P << 1
		o = ax
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 8
	az = 24
	aA = o
	goto L
Q:
	av = 0
	goto R
N:
	aJ = aI
	goto O
}
func Fn1871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, N, y, h, c, aw, j, A, ax, ay, q, O, P, Q, R, S int32
	var k, r, B, s, T, U, V, W, f, X, Y, az, aA, aB, aC, C int32
	var D, b, e, t, aD, aE, aF, Z, aG, aa, ab, aH, aI, z, u, l int32
	var E, aJ, aK, v, ac, ad, ae, af, ag, n, w, F, x, ah, ai, g int32
	var aj, ak, aL, aM, aN, aO, G, H, i, I, al, am, an, aP, J, ao int32
	var ap, p, K, aq, ar, as, aQ, L, o, aR, at, au, av int32
	_, _, _, _, _, _ = ax, aA, aE, aH, aJ, aM
	d = l0 + l1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N&1 != 0 {
		b = l0
		e = l1
		goto a
	}
	if N&2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = y + l1
	c = l0 - y
	aw = *(*int32)(unsafe.Add(a, _consts[38]))
	if c == aw {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(y) {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != A {
		goto m
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ay & base.I32_rotl(int32(-2), int32(uint32(y)>>3))
	b = c
	e = h
a:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&2 != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, _consts[40]))
	if d != aD {
		goto o
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	aF = *(*int32)(unsafe.Add(a, _consts[41]))
	Z = aF + e
	*(*int32)(unsafe.Add(a, _consts[41])) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z | 1
	aG = *(*int32)(unsafe.Add(a, _consts[38]))
	if b == aG {
		aa = 0
		*(*int32)(unsafe.Add(a, _consts[42])) = aa
		*(*int32)(unsafe.Add(a, _consts[38])) = aa
		return
	}
e:
	return
c:
	if q == 0 {
		b = c
		e = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Y = X << 2
	az = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	if c != az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43]))) = f
	if f != 0 {
		goto f
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aB & base.I32_rotl(int32(-2), X)
	b = c
	e = h
	goto a
q:
	f = 0
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	b = c
	e = h
	goto a
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = 3
	if V&W != W {
		b = c
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V & -2
	*(*int32)(unsafe.Add(a, _consts[42])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		O = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(O)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
		f = j
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P == 0 {
		goto r
	}
	R = P
	S = c + 20
s:
	r = R
	s = S
	k = r
	B = s
g:
	T = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if T != 0 {
		r = T
		s = k + 20
		k = r
		B = s
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if U != 0 {
		r = U
		s = k + 16
		k = r
		B = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	f = k
	goto c
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Q == 0 {
		goto q
	}
	R = Q
	S = c + 16
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = f
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D == 0 {
		b = c
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = f
	b = c
	e = h
	goto a
p:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aC != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = f
v:
	if f == 0 {
		b = c
		e = h
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = f
	goto v
h:
	if 255 < uint32(i) {
		goto w
	}
	I = i & 248
	al = I + 1137988
	am = *(*int32)(unsafe.Add(a, _consts[39]))
	an = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if am&an != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = int32(int64(am) | int64(an))
	J = al
y:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ab {
		i = u
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = u
	return
d:
	if v == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = aj << 2
	aL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[43])))
	if d != aL {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[43]))) = g
	if g != 0 {
		goto i
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aN & base.I32_rotl(int32(-2), aj)
	goto b
A:
	g = 0
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto h
o:
	ab = *(*int32)(unsafe.Add(a, _consts[38]))
	if d == ab {
		aH = 0
		*(*int32)(unsafe.Add(a, _consts[38])) = b
		aI = *(*int32)(unsafe.Add(a, _consts[42]))
		z = aI + e
		*(*int32)(unsafe.Add(a, _consts[42])) = z
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = z | 1
		*(*int32)(unsafe.Add(a, uint32(b+z))) = z
		return
	}
	u = t&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(t) {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != E {
		goto C
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = aK & base.I32_rotl(int32(-2), int32(uint32(t)>>3))
	goto b
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	g = l
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	goto b
D:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ad == 0 {
		goto E
	}
	af = ad
	ag = d + 20
F:
	w = af
	x = ag
	n = w
	F = x
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ah != 0 {
		w = ah
		x = n + 20
		n = w
		F = x
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ai != 0 {
		w = ai
		x = n + 16
		n = w
		F = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = n
	goto d
E:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae == 0 {
		goto A
	}
	af = ae
	ag = d + 16
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if H == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aO != d {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
I:
	if g == 0 {
		goto b
	}
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	goto I
w:
	if 16777215 < uint32(i) {
		p = 31
		goto J
	}
	ao = base.I32_clz(int32(uint32(i) >> 8))
	ap = 1
	p = int32(uint32(i)>>(uint(38-ao)%32))&ap | ao<<(uint(ap)%32) ^ 62
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	K = p << 2
	aq = *(*int32)(unsafe.Add(a, _consts[44]))
	ar = int32(1) << (uint(p) % 32)
	if aq&ar != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[43]))) = b
	*(*int32)(unsafe.Add(a, _consts[44])) = int32(int64(aq) | int64(ar))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K + 1138252
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	return
x:
	aP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	J = aP
	goto y
K:
	if p == 31 {
		goto L
	}
	as = 25 - int32(uint32(p)>>1)
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[43])))
	L = i << (uint(as) % 32)
	o = aQ
N:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aR&-8 == i {
		goto O
	}
	at = o + int32(uint32(L)>>29)&4
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if au != 0 {
		L = L << 1
		o = au
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	return
L:
	as = 0
	goto M
O:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	goto e
}
