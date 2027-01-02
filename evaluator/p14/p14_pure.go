package p14

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p13"
	"math"
	"unsafe"
)

func Fn31(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, b, E, J, s, p, c, f, K, L, bB, aM, bC, aN, N, aO int32
	var af, ag, aP, bD, ah, aQ, bE, ai, aR, bF, w, i, j, aj, v, bG int32
	var aS, O, ak, P, bH, x, al, aT, aU, bI, aV, am, aW, an, bJ, bK int32
	var bL, bM, bN, bO, bP, ao, Q, R, ap, aq, ar, S, T, aX, bQ, y int32
	var as, aY, aZ, bR, a0, at, a1, au, bS, bT, bU, bV, bW, bX, av, a2 int32
	var a3, bY, a4, a5, a6, F, U, t, q, d, g, V, W, bZ, a7, b0 int32
	var a8, X, a9, aw, ax, ba, b1, ay, bb, b2, az, bc, b3, z, k, l int32
	var bd, G, be, b4, A, b5, Y, b6, B, aA, bf, bg, b7, bh, aB, bi int32
	var aC, b8, b9, ca, cb, cc, Z, cd, aD, H, ce, aa, bj, cf, C, aE int32
	var bk, bl, cg, bm, aF, bn, aG, ch, ci, cj, ck, cl, aH, cm, bo, bp int32
	var bq, I, ab, u, r, e, h, ac, ad, cn, br, co, bs, ae, bt, aI int32
	var aJ, bu, cp, aK, bv, cq, aL, bw, cr, D, n, o, bx, cs, by, bz int32
	var ct, cu int64
	bA = m.G0
	b = bA - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	E = b + 20
	J = b + 4
	s = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if s == 0 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	c = 0
x:
	f = c + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p+c))))
	L = base.I32_extend8_s(K)
	if L <= -1 {
		goto y
	}
	w = f
g:
	if uint32(w) < uint32(s) {
		c = w
		goto x
	}
	i = w
	j = w
a:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = s - j
	*(*int32)(unsafe.Add(a, uint32(J))) = p + j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j - i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = p + i
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj == 0 {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bG == 0 {
		by = v
		bz = aj
		goto o
	}
	if l2 != 0 {
		goto B
	}
	O = 1
C:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	if uint32(v) <= uint32(l2) {
		goto D
	}
	P = b + 36
	bH = m.G0
	x = bH - 16
	m.G0 = x
	al = v + 0
	if uint32(v) <= uint32(al) {
		goto E
	}
	aT = 0
	Fn27(m, aT, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto z
y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[0]))))
	switch bB + -2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		i = c
		j = f
		goto a
	}
d:
	ai = c + 2
	if uint32(ai) < uint32(s) {
		goto I
	}
	aR = 1063164
J:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if -64 <= bF {
		i = c
		j = ai
		goto a
	}
	w = c + 3
	goto g
h:
	ag = c + 2
	if uint32(ag) < uint32(s) {
		goto K
	}
	aP = 1063164
L:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if -65 < bD {
		i = c
		j = ag
		goto a
	}
	ah = c + 3
	if uint32(ah) < uint32(s) {
		goto M
	}
	aQ = 1063164
N:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if -65 < bE {
		i = c
		j = ah
		goto a
	}
	w = c + 4
	goto g
O:
	if -113 < af {
		i = c
		j = f
		goto a
	}
	goto h
P:
	if 48 <= uint32((af+112)&255) {
		i = c
		j = f
		goto a
	}
	goto h
Q:
	if 2 < uint32((L+15)&255) {
		i = c
		j = f
		goto a
	}
	if -64 <= af {
		i = c
		j = f
		goto a
	}
	goto h
R:
	if uint32((L+31)&255) < 12 {
		goto S
	}
	if L&-2 != -18 {
		i = c
		j = f
		goto a
	}
	if -64 <= N {
		i = c
		j = f
		goto a
	}
	goto d
T:
	if -97 < N {
		i = c
		j = f
		goto a
	}
	goto d
U:
	if N&-32 != -96 {
		i = c
		j = f
		goto a
	}
	goto d
H:
	if uint32(f) < uint32(s) {
		goto V
	}
	aO = 1063164
W:
	af = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	switch K + -240 {
	case 0:
		goto P
	default:
		goto Q
	case 4:
		goto O
	}
G:
	if uint32(f) < uint32(s) {
		goto X
	}
	aN = 1063164
Y:
	N = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	switch K + -224 {
	case 0:
		goto U
	default:
		goto R
	case 13:
		goto T
	}
F:
	if uint32(f) < uint32(s) {
		goto Z
	}
	aM = 1063164
aa:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if -64 <= bC {
		i = c
		j = f
		goto a
	}
	w = c + 2
	goto g
Z:
	aM = p + f
	goto aa
X:
	aN = p + f
	goto Y
V:
	aO = p + f
	goto W
S:
	if -64 <= N {
		i = c
		j = f
		goto a
	}
	goto d
K:
	aP = p + ag
	goto L
M:
	aQ = p + ah
	goto N
I:
	aR = p + ai
	goto J
p:
	m.G0 = b + 48
	return
ab:
	Fn34(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto p
A:
	by = 0
	bz = 1
	goto o
B:
	aS = Fn1865(m, l2)
	a = m.M
	if aS == 0 {
		goto ab
	}
	O = aS
	goto C
i:
	S = ar + v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	if 2 < uint32(ap-S) {
		av = S
		a2 = aq
		goto q
	}
	T = b + 36
	aX = 3
	bQ = m.G0
	y = bQ - 16
	m.G0 = y
	as = aX + S
	if uint32(aX) <= uint32(as) {
		goto ac
	}
	aY = 0
	Fn27(m, aY, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if v == 0 {
		ap = ao
		aq = Q
		ar = R
		goto i
	}
	base.MemoryCopy(m, Q+R, aj, v)
	ap = ao
	aq = Q
	ar = R
	goto i
D:
	if v == 0 {
		ap = l2
		aq = O
		ar = ak
		goto i
	}
	ao = l2
	Q = O
	R = ak
	goto r
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ao = bN
	Q = bO
	R = bP
	goto r
E:
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aV = aU << 1
	if uint32(al) < uint32(aV) {
		goto ae
	}
	am = al
af:
	aW = 8
	if uint32(aW) < uint32(am) {
		goto ag
	}
	an = aW
ah:
	Fn28(m, x+4, aU, bI, an)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bJ != 1 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn27(m, bK, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	am = aV
	goto af
ag:
	an = am
	goto ah
ai:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bM
	m.G0 = x + 16
	goto ad
q:
	a3 = a2 + av
	bY = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(a3)+2)) = uint8(a4)
	a5 = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(a5)
	a6 = av + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	ct = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ct
	F = b + 20
	U = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if t == bY {
		goto aj
	}
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	d = 0
ak:
	g = d + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q+d))))
	W = base.I32_extend8_s(V)
	if W <= -1 {
		goto al
	}
	z = g
j:
	if uint32(z) < uint32(t) {
		d = z
		goto ak
	}
	k = z
	l = z
b:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = t - l
	*(*int32)(unsafe.Add(a, uint32(U))) = q + l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l - k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = q + k
am:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bd == 0 {
		goto s
	}
	G = a6
	be = bd
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(A) <= uint32(b5-G) {
		goto ao
	}
	Y = b + 36
	b6 = m.G0
	B = b6 - 16
	m.G0 = B
	aA = A + G
	if uint32(A) <= uint32(aA) {
		goto ap
	}
	bf = 0
	Fn27(m, bf, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = bX
	a2 = bW
	goto q
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a0 = aZ << 1
	if uint32(as) < uint32(a0) {
		goto ar
	}
	at = as
as:
	a1 = 8
	if uint32(a1) < uint32(at) {
		goto at
	}
	au = a1
au:
	Fn28(m, y+4, aZ, bR, au)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bS != 1 {
		goto av
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn27(m, bT, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	at = a0
	goto as
at:
	au = at
	goto au
av:
	bV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = au
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bV
	m.G0 = y + 16
	goto aq
aj:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto am
al:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[0]))))
	switch bZ + -2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
		k = d
		l = g
		goto b
	}
e:
	az = d + 2
	if uint32(az) < uint32(t) {
		goto az
	}
	bc = 1063164
aA:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	if -64 <= b3 {
		k = d
		l = az
		goto b
	}
	z = d + 3
	goto j
k:
	ax = d + 2
	if uint32(ax) < uint32(t) {
		goto aB
	}
	ba = 1063164
aC:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	if -65 < b1 {
		k = d
		l = ax
		goto b
	}
	ay = d + 3
	if uint32(ay) < uint32(t) {
		goto aD
	}
	bb = 1063164
aE:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	if -65 < b2 {
		k = d
		l = ay
		goto b
	}
	z = d + 4
	goto j
aF:
	if -113 < aw {
		k = d
		l = g
		goto b
	}
	goto k
aG:
	if 48 <= uint32((aw+112)&255) {
		k = d
		l = g
		goto b
	}
	goto k
aH:
	if 2 < uint32((W+15)&255) {
		k = d
		l = g
		goto b
	}
	if -64 <= aw {
		k = d
		l = g
		goto b
	}
	goto k
aI:
	if uint32((W+31)&255) < 12 {
		goto aJ
	}
	if W&-2 != -18 {
		k = d
		l = g
		goto b
	}
	if -64 <= X {
		k = d
		l = g
		goto b
	}
	goto e
aK:
	if -97 < X {
		k = d
		l = g
		goto b
	}
	goto e
aL:
	if X&-32 != -96 {
		k = d
		l = g
		goto b
	}
	goto e
ay:
	if uint32(g) < uint32(t) {
		goto aM
	}
	a9 = 1063164
aN:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	switch V + -240 {
	case 0:
		goto aG
	default:
		goto aH
	case 4:
		goto aF
	}
ax:
	if uint32(g) < uint32(t) {
		goto aO
	}
	a8 = 1063164
aP:
	X = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	switch V + -224 {
	case 0:
		goto aL
	default:
		goto aI
	case 13:
		goto aK
	}
aw:
	if uint32(g) < uint32(t) {
		goto aQ
	}
	a7 = 1063164
aR:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	if -64 <= b0 {
		k = d
		l = g
		goto b
	}
	z = d + 2
	goto j
aQ:
	a7 = q + g
	goto aR
aO:
	a8 = q + g
	goto aP
aM:
	a9 = q + g
	goto aN
aJ:
	if -64 <= X {
		k = d
		l = g
		goto b
	}
	goto e
aB:
	ba = q + ax
	goto aC
aD:
	bb = q + ay
	goto aE
az:
	bc = q + az
	goto aA
s:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cs
	cu = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto p
l:
	H = aD + A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	if b4 == 0 {
		bq = H
		goto t
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 2 < uint32(ce-H) {
		aH = H
		goto u
	}
	aa = b + 36
	bj = 3
	cf = m.G0
	C = cf - 16
	m.G0 = C
	aE = bj + H
	if uint32(bj) <= uint32(aE) {
		goto aS
	}
	bk = 0
	Fn27(m, bk, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if A == 0 {
		aD = Z
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, cd+Z, be, A)
	aD = Z
	goto l
ao:
	if A == 0 {
		aD = G
		goto l
	}
	Z = G
	goto v
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = cc
	goto v
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bh = bg << 1
	if uint32(aA) < uint32(bh) {
		goto aU
	}
	aB = aA
aV:
	bi = 8
	if uint32(bi) < uint32(aB) {
		goto aW
	}
	aC = bi
aX:
	Fn28(m, B+4, bg, b7, aC)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if b8 != 1 {
		goto aY
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn27(m, b9, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aB = bh
	goto aV
aW:
	aC = aB
	goto aX
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cb
	m.G0 = B + 16
	goto aT
t:
	I = b + 20
	ab = b + 12
	u = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if u == 0 {
		goto aZ
	}
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = 0
a0:
	h = e + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	ad = base.I32_extend8_s(ac)
	if ad <= -1 {
		goto a1
	}
	D = h
m:
	if uint32(D) < uint32(u) {
		e = D
		goto a0
	}
	n = D
	o = D
c:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = u - o
	*(*int32)(unsafe.Add(a, uint32(ab))) = r + o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o - n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r + n
a2:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bx != 0 {
		G = bq
		be = bx
		goto an
	}
	goto s
u:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bo = cm + aH
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(bo)+2)) = uint8(a4)
	bp = aH + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	bq = bp
	goto t
a3:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH = cl
	goto u
aS:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bm = bl << 1
	if uint32(aE) < uint32(bm) {
		goto a4
	}
	aF = aE
a5:
	bn = 8
	if uint32(bn) < uint32(aF) {
		goto a6
	}
	aG = bn
a7:
	Fn28(m, C+4, bl, cg, aG)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ch != 1 {
		goto a8
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn27(m, ci, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	aF = bm
	goto a5
a6:
	aG = aF
	goto a7
a8:
	ck = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ck
	m.G0 = C + 16
	goto a3
aZ:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto a2
a1:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[0]))))
	switch cn + -2 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
		n = e
		o = h
		goto c
	}
f:
	aL = e + 2
	if uint32(aL) < uint32(u) {
		goto bc
	}
	bw = 1063164
bd:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(bw))))
	if -64 <= cr {
		n = e
		o = aL
		goto c
	}
	D = e + 3
	goto m
n:
	aJ = e + 2
	if uint32(aJ) < uint32(u) {
		goto be
	}
	bu = 1063164
bf:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	if -65 < cp {
		n = e
		o = aJ
		goto c
	}
	aK = e + 3
	if uint32(aK) < uint32(u) {
		goto bg
	}
	bv = 1063164
bh:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	if -65 < cq {
		n = e
		o = aK
		goto c
	}
	D = e + 4
	goto m
bi:
	if -113 < aI {
		n = e
		o = h
		goto c
	}
	goto n
bj:
	if 48 <= uint32((aI+112)&255) {
		n = e
		o = h
		goto c
	}
	goto n
bk:
	if 2 < uint32((ad+15)&255) {
		n = e
		o = h
		goto c
	}
	if -64 <= aI {
		n = e
		o = h
		goto c
	}
	goto n
bl:
	if uint32((ad+31)&255) < 12 {
		goto bm
	}
	if ad&-2 != -18 {
		n = e
		o = h
		goto c
	}
	if -64 <= ae {
		n = e
		o = h
		goto c
	}
	goto f
bn:
	if -97 < ae {
		n = e
		o = h
		goto c
	}
	goto f
bo:
	if ae&-32 != -96 {
		n = e
		o = h
		goto c
	}
	goto f
bb:
	if uint32(h) < uint32(u) {
		goto bp
	}
	bt = 1063164
bq:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	switch ac + -240 {
	case 0:
		goto bj
	default:
		goto bk
	case 4:
		goto bi
	}
ba:
	if uint32(h) < uint32(u) {
		goto br
	}
	bs = 1063164
bs:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	switch ac + -224 {
	case 0:
		goto bo
	default:
		goto bl
	case 13:
		goto bn
	}
a9:
	if uint32(h) < uint32(u) {
		goto bt
	}
	br = 1063164
bu:
	co = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	if -64 <= co {
		n = e
		o = h
		goto c
	}
	D = e + 2
	goto m
bt:
	br = r + h
	goto bu
br:
	bs = r + h
	goto bs
bp:
	bt = r + h
	goto bq
bm:
	if -64 <= ae {
		n = e
		o = h
		goto c
	}
	goto f
be:
	bu = r + aJ
	goto bf
bg:
	bv = r + aK
	goto bh
bc:
	bw = r + aL
	goto bd
}
func Fn84(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, f, Q, R, S, k, x, g, y, l, T, U, V, W, z int32
	var A, B, C, n, o, p, c, D, q, X, Y, d, Z, h, E, r int32
	var F, s, aa, ab, ac, i, e, G, t, u, H, ad, I, ae, J, af int32
	var K, ag, L, v, N, j, w int32
	var O int64
	P = m.G0
	b = P - 16
	m.G0 = b
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if f != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = Fn112(m, Q, R, l1)
	a = m.M
	w = S
d:
	m.G0 = b + 16
	return w
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	l = base.I32_wrap_i64(O)
	if l&16777216 == 0 {
		n = f
		o = g
		p = l
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, y, g)
	a = m.M
	if W != 0 {
		goto a
	}
	z = l&-1612709888 | 536870960
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	A = 0
	B = f - g&65535
	if uint32(f) < uint32(B) {
		goto h
	}
	C = B
i:
	n = C
	o = A
	p = z
g:
	if k == 0 {
		s = o
		goto j
	}
	c = x
	D = k
	q = o
k:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch X {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = Y
b:
	E = q + h
	if uint32(E) < uint32(q) {
		goto n
	}
	r = E
o:
	F = D + -1
	if F != 0 {
		c = c + 12
		D = F
		q = r
		goto k
	}
	s = r
j:
	if uint32(s) < uint32(n&65535) {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = Fn112(m, aa, ab, b)
	a = m.M
	j = ac
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	w = j
	goto d
a:
	w = 1
	goto d
h:
	C = A
	goto i
q:
	h = int32(uint32((d+393206)&(d+524188)^(d+916504)&(d+514288))>>17) + 1
	goto b
m:
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = Z
	goto b
l:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if d != 0 {
		goto q
	}
	h = 1
	goto b
n:
	r = -1
	goto o
p:
	i = n - s
	switch int32(uint32(p)>>29) & 3 {
	default:
		e = 0
	case 1, 3:
		goto r
	case 2:
		goto s
	}
e:
	G = p & 2097151
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = e & 65535
	if H == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = 0
u:
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, u, G)
	a = m.M
	if ae != 0 {
		goto a
	}
	J = I + 1
	if uint32(J&65535) < uint32(H) {
		I = J
		goto u
	}
t:
	af = Fn112(m, u, t, b)
	a = m.M
	if af != 0 {
		goto a
	}
	K = 65535
	if i&K == e&K {
		j = 0
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+16))
	L = 0
v:
	v = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, u, G)
	a = m.M
	if v != 0 {
		j = v
		goto c
	}
	N = L + 1
	if uint32(N&65535) < uint32((i-e)&65535) {
		L = N
		goto v
	}
	j = v
	goto c
s:
	e = int32(uint32(i&65534) >> 1)
	goto e
r:
	e = i
	goto e
}
func Fn91(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, q, E, F, r, e, c, f, h, s, t, G, H, I, u int32
	var J, v, w, K, L, i, x, N, j, n, O, k, o, P, y, p int32
	var Q, z, R, A, B, S, T, U, g, l, C, d int32
	D = m.G0
	b = D - 16
	m.G0 = b
	if l3&1 != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if q != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = b + 16
	return d
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l2
	c = q
	f = 0
e:
	h = e + 1
	if -1 < base.I32_extend8_s(c) {
		goto f
	}
	s = c & 255
	if s == 128 {
		goto g
	}
	if s != 192 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	t = l3 + f<<3
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+4))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, G, b)
	a = m.M
	if I == 0 {
		goto i
	}
	d = 1
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, int32(uint32(l3)>>1))
	a = m.M
	d = F
	goto a
j:
	d = 0
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if C != 0 {
		e = g
		c = C
		f = l
		goto e
	}
	goto j
h:
	if c&1 == 0 {
		i = h
		x = 1610612768
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+1))
	i = e + 5
	x = L
k:
	if c&2 != 0 {
		goto l
	}
	j = i
	n = 0
m:
	if c&4 != 0 {
		goto n
	}
	k = j
	o = 0
o:
	if c&8 != 0 {
		goto p
	}
	y = k
	p = f
q:
	if c&16 == 0 {
		z = n
		goto r
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l3+n&65535<<3)+4)))
	z = Q
r:
	if c&32 == 0 {
		A = o
		goto s
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l3+o&65535<<3)+4)))
	A = R
s:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	B = l3 + p<<3
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, S, b)
	a = m.M
	if U == 0 {
		goto t
	}
	d = 1
	goto a
i:
	g = h
	l = f + 1
	goto b
g:
	v = e + 3
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	K = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, v, w)
	a = m.M
	if K != 0 {
		goto u
	}
	g = v + w
	l = f
	goto b
f:
	u = c & 255
	J = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, u)
	a = m.M
	if J == 0 {
		g = h + u
		l = f
		goto b
	}
	d = 1
	goto a
u:
	d = 1
	goto a
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = i + 2
	n = N
	goto m
n:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	k = j + 2
	o = O
	goto o
p:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	y = k + 2
	p = P
	goto q
t:
	g = y
	l = p + 1
	goto b
}
func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, u, v, w, c, i, x, h, b, d, y, j, k, R, z, A int32
	var l, S, B, C, D, n, E, F, G, H, I, J, s, o, p, T int32
	var K, q, L, e, U, f, r, N, O, P, V, W, X, Y, Q, Z int32
	var aa, t int32
	g = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = g
	i = g
	x = g
h:
	if x&1 != 0 {
		t = g
		goto d
	}
	if uint32(l2) < uint32(i) {
		f = i
		goto a
	}
	h = i
i:
	b = l1 + h
	d = l2 - h
	if 7 < uint32(d) {
		goto j
	}
	if l2 != h {
		goto k
	}
	f = l2
a:
	if l2 == c {
		t = g
		goto d
	}
	r = l2
	N = f
	O = 1
	P = c
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if V == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, v, 1074150, 4)
	a = m.M
	if X != 0 {
		goto n
	}
m:
	if r == c {
		Q = 0
		goto o
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r+-1))))
	Q = base.B2i32(Y == 10)
o:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Q)
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, v, l1+c, r-c)
	a = m.M
	if aa == 0 {
		c = P
		i = N
		x = O
		goto h
	}
n:
	t = 1
d:
	return t
e:
	f = e
	goto a
b:
	L = q + h
	e = L + 1
	if uint32(l2) <= uint32(L) {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	if U != 10 {
		goto f
	}
	r = e
	N = e
	O = 0
	P = e
	goto l
c:
	if d != o {
		goto p
	}
	f = l2
	goto a
g:
	n = C
q:
	E = 16843008
	F = b + n
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = 168430090
	I = *(*int32)(unsafe.Add(a, uint32(F+4)))
	J = -2139062144
	if (E-(G^H)|G)&(E-(I^H)|I)&J != J {
		o = n
		goto c
	}
	s = n + 8
	if uint32(s) <= uint32(D) {
		n = s
		goto q
	}
	o = s
	goto c
r:
	C = 0
	D = d + -8
	goto g
k:
	l = 0
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	if S == 10 {
		q = l
		goto b
	}
	B = l + 1
	if d != B {
		l = B
		goto s
	}
	f = l2
	goto a
j:
	y = (b + 3) & -4
	if y == b {
		goto r
	}
	j = y - b
	k = 0
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	if R == 10 {
		q = k
		goto b
	}
	z = k + 1
	if j != z {
		k = z
		goto t
	}
	A = d + -8
	if uint32(A) < uint32(j) {
		o = j
		goto c
	}
	C = j
	D = A
	goto g
p:
	p = o
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	if T != 10 {
		goto v
	}
	q = p
	goto b
w:
	f = l2
	goto a
v:
	K = p + 1
	if d != K {
		p = K
		goto u
	}
	goto w
f:
	if uint32(e) <= uint32(l2) {
		h = e
		goto i
	}
	goto e
	goto e
}
func Fn106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, s, t, k, n, o, O, u, v, i, w, p, b, q, P int32
	var l, x, Q, d, R, e, S, f, T, g, y, z, A, B, C, U int32
	var V, r, j, D, E, F, G, W, X, H, I, Y int32
	var J, K, L, N int64
	if 1280 <= uint32(l1) {
		goto d
	}
	c = int32(uint32(l1) >> 5)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if h == 0 {
		goto e
	}
	if 40 < uint32(h) {
		goto f
	}
	s = 2
	t = -4
	k = h
	n = h<<(uint(s)%32) + l0 + t
	o = (h+c)<<(uint(s)%32) + l0 + t
g:
	if 39 < uint32(c+-1+k) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	u = -4
	v = k + -1
	if v != 0 {
		k = v
		n = n + u
		o = o + u
		goto g
	}
e:
	i = l1 & 31
	if c == 0 {
		goto a
	}
	w = c << 2
	if w == 0 {
		goto a
	}
	base.MemoryFill(m, l0, int32(0), w)
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b = p + c
	if i != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b
	return l0
b:
	z = c + 1
	if uint32(b) <= uint32(z) {
		goto c
	}
	if p&1 == 0 {
		goto j
	}
	r = b
k:
	if p == 2 {
		goto c
	}
	j = r<<2 + l0 + -12
	D = r
l:
	E = j + 8
	F = j + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = int32(int64(int32(uint32(G)>>(uint(l)%32))) | int64(W<<(uint(i)%32)))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(F))) = int32(int64(int32(uint32(X)>>(uint(l)%32))) | int64(G<<(uint(i)%32)))
	H = D + -2
	if uint32(z) < uint32(H) {
		j = j + -8
		D = H
		goto l
	}
c:
	I = l0 + c<<2
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = Y << (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = y
	return l0
m:
	T = m.G0
	g = T - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	N = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = N | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G0
	f = S - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h + -1
	L = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn92(m, 1069392, 59, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	R = m.G0
	e = R - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + k + -1
	K = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = K | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = K | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = b + -1
	if 39 < uint32(q) {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+q<<2)))
	l = 32 - i
	x = int32(uint32(P) >> (uint(l) % 32))
	if x == 0 {
		y = b
		goto b
	}
	if !(39 < uint32(b)) {
		*(*int32)(unsafe.Add(a, uint32(l0+b<<2))) = x
		y = b + 1
		goto b
	}
	Q = m.G0
	d = Q - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	J = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = J | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = b + -1
	B = 2
	C = l0 + A<<(uint(B)%32)
	U = *(*int32)(unsafe.Add(a, uint32(l0+b<<(uint(B)%32)+-8)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = int32(int64(int32(uint32(U)>>(uint(l)%32))) | int64(V<<(uint(i)%32)))
	r = A
	goto k
}
func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, f, j, x, y, z, k, l, e, A, h, n, o, B, i, C int32
	var p, q, D, E, F, G, H, b, r, c, s, d, t, u, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, v, g int32
	w = m.G0
	f = w - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, x, j)
	a = m.M
	if z == 0 {
		goto d
	}
	g = 1
b:
	m.G0 = f + 16
	return g
d:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = l
g:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	switch A {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(h) < 65 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	o = h
k:
	B = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1069448, 64)
	a = m.M
	if B == 0 {
		goto l
	}
	g = 1
	goto b
e:
	g = 0
	goto b
c:
	v = e + 12
	if v != l+k*12 {
		e = v
		goto g
	}
	goto e
h:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	if b != 0 {
		goto m
	}
	c = 1
n:
	s = c + -1
	d = f + 8 + s
	t = 10
	u = base.I32_div_u_s(b, t)
	I = b - u*t | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	if s == 0 {
		goto a
	}
	J = base.I32_rem_u_s(u, int32(10))
	K = J | 48
	*(*uint8)(unsafe.Add(a, uint32(d+-1))) = uint8(K)
	if c == 2 {
		goto a
	}
	L = base.I32_div_u_s(b, int32(100))
	N = base.I32_rem_u_s(L, int32(10))
	O = N | 48
	*(*uint8)(unsafe.Add(a, uint32(d+-2))) = uint8(O)
	if c == 3 {
		goto a
	}
	P = base.I32_div_u_s(b, int32(1000))
	Q = base.I32_rem_u_s(P, int32(10))
	R = Q | 48
	*(*uint8)(unsafe.Add(a, uint32(d+-3))) = uint8(R)
	if c == 4 {
		goto a
	}
	S = base.I32_div_u_s(b, int32(10000))
	T = S | 48
	*(*uint8)(unsafe.Add(a, uint32(d+-4))) = uint8(T)
	if c == 5 {
		goto a
	}
	U = 48
	*(*uint8)(unsafe.Add(a, uint32(d+-5))) = uint8(U)
	if c == 6 {
		goto a
	}
	V = 48
	*(*uint8)(unsafe.Add(a, uint32(d+-6))) = uint8(V)
	if c == 7 {
		goto a
	}
	W = 48
	*(*uint8)(unsafe.Add(a, uint32(d+-7))) = uint8(W)
a:
	X = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l0, f+8, c)
	a = m.M
	if Y == 0 {
		goto c
	}
	g = 1
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, E, F)
	a = m.M
	if H == 0 {
		goto c
	}
	g = 1
	goto b
f:
	D = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1069448, p)
	a = m.M
	if D == 0 {
		goto c
	}
	g = 1
	goto b
j:
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	p = h
	q = C
	goto f
l:
	i = o + -64
	if 64 < uint32(i) {
		o = i
		goto k
	}
	p = i
	q = n
	goto f
m:
	c = int32(uint32((b+393206)&(b+524188)^(b+916504)&(b+514288))>>17) + 1
	goto n
}
func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, b, d, j, e, k, l, f, n, o, p, q, g, r, s, t int32
	var u, v, w, x, y, z, A, B, h, C, D, E, F, G, H, I int32
	var J, K, L, N, O, c int32
	var P, Q, R, S int64
	i = m.G0
	b = i - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	if k == 0 {
		goto c
	}
	c = 1
a:
	m.G0 = b + 32
	return c
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if l&128 != 0 {
		goto d
	}
	f = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069010, f)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l3, l0)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if x&128 != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 1069000, 2)
	a = m.M
	if B == 0 {
		goto g
	}
	c = 1
	goto a
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069011, 2)
	a = m.M
	if q != 0 {
		c = 1
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	r = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if s != 0 {
		c = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 1069007, 2)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	goto e
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 1069009, 1)
	a = m.M
	c = O
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l5, l0)
	a = m.M
	if J != 0 {
		c = 1
		goto a
	}
	goto b
f:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	C = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l5, b+16)
	a = m.M
	if D != 0 {
		c = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 1069007, 2)
	a = m.M
	if H == 0 {
		goto b
	}
	c = h
	goto a
}
func Fn123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, b, L, aE, d, h, l, i, N, O, P, n, Q, R, S, T int32
	var U, aF, aG, V, o, f, W, X, Y, Z, aH, p, q, aa, aI, r int32
	var ab, aJ, aK, s, t, aL, u, ac, ad, ae, af, aM, aN, v, w, aO int32
	var x, ag, ah, ai, aP, aQ, aR, aS, aT, y, aj, aU, e, j, z, k int32
	var ak, al, am, A, an, ao, ap, aq, ar, aV, aW, as, B, g, at, au int32
	var av, aw, aX, C, D, ax, aY, E, ay, aZ, a0, F, G, a1, H, az int32
	var aA, a2, a3, I, J, a4, K, aB, aC, a5, c int32
	aD = m.G0
	b = aD - 16
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto c
	}
	if L&67108864 != 0 {
		goto d
	}
	aE = m.G0
	d = aE - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(h) < 1000 {
		o = 10
		f = h
		goto e
	}
	l = 10
	i = h
f:
	N = d + 6 + l
	O = -4
	P = 10000
	n = base.I32_div_u_s(i, P)
	Q = i - n*P
	R = 65535
	S = 100
	T = base.I32_div_u_s(Q&R, S)
	U = 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(N+O))) = uint16(aF)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32((Q-T*S)&R<<(uint(U)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(N+-2))) = uint16(aG)
	V = l + O
	if 9999999 < uint32(i) {
		l = V
		i = n
		goto f
	}
	o = V
	f = n
e:
	if 9 < uint32(f) {
		goto g
	}
	p = f
	q = o
h:
	if h == 0 {
		goto i
	}
	if p == 0 {
		r = q
		goto j
	}
i:
	aa = q + -1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(d+6+aa))) = uint8(aI)
	r = aa
j:
	ab = 1
	aJ = Fn109(m, l1, ab, ab, 0, d+6+r, 10-r)
	a = m.M
	m.G0 = d + 16
	if aJ == 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, 1074148, 2)
	a = m.M
	if aT == 0 {
		goto k
	}
	c = 1
	goto a
d:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 0
	w = aN
l:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+v+7))) = uint8(aO)
	x = v + -1
	ag = int32(uint32(w) >> 4)
	if ag != 0 {
		v = x
		w = ag
		goto l
	}
	ah = 1
	ai = 8
	aP = Fn109(m, l1, ah, 1074381, 2, b+ai+x+ai, 0-x)
	a = m.M
	if aP != 0 {
		c = ah
		goto a
	}
	goto b
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 0
	t = aK
m:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+7))) = uint8(aL)
	u = s + -1
	ac = int32(uint32(t) >> 4)
	if ac != 0 {
		s = u
		t = ac
		goto m
	}
	ad = 1
	ae = 8
	af = 0
	aM = Fn109(m, l1, ad, 1074381, 2, b+ae+u+ae, af-u)
	a = m.M
	if aM == af {
		goto b
	}
	c = ad
	goto a
g:
	W = o + -2
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(f&X, Y)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((f-Z*Y)&X<<1)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+W))) = uint16(aH)
	p = Z
	q = W
	goto h
k:
	y = l0 + 4
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj&33554432 != 0 {
		goto n
	}
	if aj&67108864 != 0 {
		goto o
	}
	aU = m.G0
	e = aU - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(j) < 1000 {
		B = 10
		g = j
		goto p
	}
	z = 10
	k = j
q:
	ak = e + 6 + z
	al = -4
	am = 10000
	A = base.I32_div_u_s(k, am)
	an = k - A*am
	ao = 65535
	ap = 100
	aq = base.I32_div_u_s(an&ao, ap)
	ar = 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(ar)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(ak+al))) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((an-aq*ap)&ao<<(uint(ar)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(ak+-2))) = uint16(aW)
	as = z + al
	if 9999999 < uint32(k) {
		z = as
		k = A
		goto q
	}
	B = as
	g = A
p:
	if 9 < uint32(g) {
		goto r
	}
	C = g
	D = B
s:
	if j == 0 {
		goto t
	}
	if C == 0 {
		E = D
		goto u
	}
t:
	ax = D + -1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(e+6+ax))) = uint8(aY)
	E = ax
u:
	ay = 1
	aZ = Fn109(m, l1, ay, ay, 0, e+6+E, 10-E)
	a = m.M
	m.G0 = e + 16
	c = aZ
	goto a
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	I = 0
	J = a3
v:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+I+7))) = uint8(a4)
	K = I + -1
	aB = int32(uint32(J) >> 4)
	if aB != 0 {
		I = K
		J = aB
		goto v
	}
	aC = 8
	a5 = Fn109(m, l1, 1, 1074381, 2, b+aC+K+aC, 0-K)
	a = m.M
	c = a5
	goto a
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	F = 0
	G = a0
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+F+7))) = uint8(a1)
	H = F + -1
	az = int32(uint32(G) >> 4)
	if az != 0 {
		F = H
		G = az
		goto w
	}
	aA = 8
	a2 = Fn109(m, l1, 1, 1074381, 2, b+aA+H+aA, 0-H)
	a = m.M
	c = a2
	goto a
r:
	at = B + -2
	au = 65535
	av = 100
	aw = base.I32_div_u_s(g&au, av)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32((g-aw*av)&au<<1)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+at))) = uint16(aX)
	C = aw
	D = at
	goto s
}
func Fn145(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var g, f, a, b, i, j, w, q, x, r, k, s, l, n, t, y int32
	var o, u, z, p, v, A, h, c, d int32
	g = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	if g == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(e, uint32(l1)))
	a = 0
f:
	b = a + 1
	i = int32(*(*uint8)(unsafe.Add(e, uint32(f+a))))
	j = base.I32_extend8_s(i)
	if j <= -1 {
		goto g
	}
	h = b
c:
	if uint32(h) < uint32(g) {
		a = h
		goto f
	}
	c = h
	d = h
a:
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(e, uint32(l0))) = f
	*(*int32)(unsafe.Add(e, uint32(l1)+4)) = g - d
	*(*int32)(unsafe.Add(e, uint32(l1))) = f + d
	*(*int32)(unsafe.Add(e, uint32(l0)+12)) = d - c
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = f + c
	return
e:
	*(*int32)(unsafe.Add(e, uint32(l0))) = 0
	return
g:
	w = int32(*(*uint8)(unsafe.Add(e, uint32(i)+uint32(_consts[0]))))
	switch w + -2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		c = a
		d = b
		goto a
	}
b:
	p = a + 2
	if uint32(p) < uint32(g) {
		goto k
	}
	v = 1063164
l:
	A = int32(*(*int8)(unsafe.Add(e, uint32(v))))
	if -64 <= A {
		c = a
		d = p
		goto a
	}
	h = a + 3
	goto c
d:
	n = a + 2
	if uint32(n) < uint32(g) {
		goto m
	}
	t = 1063164
n:
	y = int32(*(*int8)(unsafe.Add(e, uint32(t))))
	if -65 < y {
		c = a
		d = n
		goto a
	}
	o = a + 3
	if uint32(o) < uint32(g) {
		goto o
	}
	u = 1063164
p:
	z = int32(*(*int8)(unsafe.Add(e, uint32(u))))
	if -65 < z {
		c = a
		d = o
		goto a
	}
	h = a + 4
	goto c
q:
	if -113 < l {
		c = a
		d = b
		goto a
	}
	goto d
r:
	if 48 <= uint32((l+112)&255) {
		c = a
		d = b
		goto a
	}
	goto d
s:
	if 2 < uint32((j+15)&255) {
		c = a
		d = b
		goto a
	}
	if -64 <= l {
		c = a
		d = b
		goto a
	}
	goto d
t:
	if uint32((j+31)&255) < 12 {
		goto u
	}
	if j&-2 != -18 {
		c = a
		d = b
		goto a
	}
	if -64 <= k {
		c = a
		d = b
		goto a
	}
	goto b
v:
	if -97 < k {
		c = a
		d = b
		goto a
	}
	goto b
w:
	if k&-32 != -96 {
		c = a
		d = b
		goto a
	}
	goto b
j:
	if uint32(b) < uint32(g) {
		goto x
	}
	s = 1063164
y:
	l = int32(*(*int8)(unsafe.Add(e, uint32(s))))
	switch i + -240 {
	case 0:
		goto r
	default:
		goto s
	case 4:
		goto q
	}
i:
	if uint32(b) < uint32(g) {
		goto z
	}
	r = 1063164
A:
	k = int32(*(*int8)(unsafe.Add(e, uint32(r))))
	switch i + -224 {
	case 0:
		goto w
	default:
		goto t
	case 13:
		goto v
	}
h:
	if uint32(b) < uint32(g) {
		goto B
	}
	q = 1063164
C:
	x = int32(*(*int8)(unsafe.Add(e, uint32(q))))
	if -64 <= x {
		c = a
		d = b
		goto a
	}
	h = a + 2
	goto c
B:
	q = f + b
	goto C
z:
	r = f + b
	goto A
x:
	s = f + b
	goto y
u:
	if -64 <= k {
		c = a
		d = b
		goto a
	}
	goto b
m:
	t = f + n
	goto n
o:
	u = f + o
	goto p
k:
	v = f + p
	goto l
}
func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, r, s, t, y, z, A, l, B, C, D, E, F, G, h int32
	var H, I, J, K, L, j, n, u, ac, v, o, ad, N, O, ae, e int32
	var af, ag, P, b, f, k, w, Q, R, p, q, ah, g, ai int32
	var i, S, T, aj, U, V, ak, W, X, x, Y, al, Z, aa, ab int64
	if l2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l2) < 65536 {
		goto e
	}
	if c == 0 {
		goto c
	}
	i = base.I64_extend_i32_u(l2)
	r = c << 2
	s = r + -4
	if s != 0 {
		goto f
	}
	K = d + r
	Y = 0
g:
	L = K + -4
	al = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	Z = Y<<32 | al
	aa = base.I64_div_u_s(Z, i)
	*(*uint32)(unsafe.Add(a, uint32(L))) = uint32(aa)
	ab = Z - aa*i
h:
	j = base.I32_wrap_i64(ab)
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = c << 2
	ac = *(*int32)(unsafe.Add(a, uint32(d+u+-4)))
	if ac != 0 {
		b = c
		f = n
		k = j
		goto a
	}
	if u != 0 {
		goto j
	}
	b = 0
	f = n
	k = j
a:
	if uint32(b) < uint32(int32(uint32(f)>>2)) {
		goto k
	}
	p = f
	q = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	return
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = 0
	b = P
	f = ag
	k = P
	goto a
d:
	ae = m.G0
	e = ae - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1077532
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1077656
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = d + r + -8
	S = 0
	H = (int32(uint32(s)>>2) + 1) & 2147483646
l:
	I = h + 4
	T = 32
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	U = S<<(uint(T)%64) | aj
	V = base.I64_div_u_s(U, i)
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(V)
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	W = (U-V*i)<<(uint(T)%64) | ak
	X = base.I64_div_u_s(W, i)
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(X)
	x = W - X*i
	J = H + -2
	if J != 0 {
		h = h + -8
		S = x
		H = J
		goto l
	}
	if s&4 != 0 {
		ab = x
		goto h
	}
	K = h + 0
	Y = x
	goto g
e:
	if c == 0 {
		goto c
	}
	t = c << 2
	y = 0
m:
	z = d + -4 + t
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 16
	B = int32(uint32(A) >> (uint(l) % 32))
	C = base.I32_div_u_s(B|y<<(uint(l)%32), l2)
	D = (B-C*l2)<<(uint(l)%32) | A&65535
	E = base.I32_div_u_s(D, l2)
	*(*int32)(unsafe.Add(a, uint32(z))) = E | C<<(uint(l)%32)
	F = D - E*l2
	G = t + -4
	if G != 0 {
		t = G
		y = F
		goto m
	}
	j = F
	goto i
j:
	v = u
	o = c & 1073741823
n:
	ad = *(*int32)(unsafe.Add(a, uint32(d+-4+v)))
	if ad != 0 {
		goto o
	}
	N = v + -4
	if N != 0 {
		v = N
		o = o + -1
		goto n
	}
	b = 0
	f = n
	k = j
	goto a
o:
	if uint32(o) < uint32(c) {
		goto p
	}
	O = c
q:
	b = O
	f = n
	k = j
	goto a
p:
	O = o
	goto q
r:
	Fn34(m, 4, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = m.G0
	g = ah - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1076713
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(f) < uint32(b) {
		goto s
	}
	w = 0
	if f == w {
		p = w
		q = d
		goto b
	}
	if b == 0 {
		Fn1868(m, d)
		a = m.M
		p = w
		q = 4
		goto b
	}
	Q = b << 2
	R = Fn1870(m, d, Q)
	a = m.M
	if R == 0 {
		goto r
	}
	p = b
	q = R
	goto b
}
func Fn222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, l, z, W, g, A, n, X, B, Y, C, f, Z, D, aa int32
	var ab, ac, ad, ae, c, h, af, E, i, F, ag, G, H, ah, I, j int32
	var ai, d, o, J, aj, K, p, ak, al, am, an, ao, L, ap, N, k int32
	var aq, e, q, O, ar, P, r, as, at, au, av, aw, Q, R, ax, s int32
	var t, u, S, T, U, v, w, x, y int32
	var ay, az, aA int64
	V = m.G0
	b = V - 32
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if l != 0 {
		D = 0
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = W
	A = z << 2
	n = 0
k:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X != 0 {
		goto l
	}
	B = A + -4
	if B != 0 {
		g = g + 4
		A = B
		n = n + 1
		goto k
	}
j:
	Y = m.G0
	C = 16
	f = Y - C
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 28
	*(*int32)(unsafe.Add(a, uint32(f))) = 1076660
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(C)<<32 | base.I64_extend_i32_u(f)
	Fn92(m, 1050220, f+8, 1076688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa == -1 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
d:
	if D == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	az = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	if c == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	E = af + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto a
	}
	if c == 1 {
		goto f
	}
	i = h + 4
	F = c<<2 + -4
o:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	G = ag + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto a
	}
	H = F + -4
	if H == 0 {
		goto f
	}
	i = i + 4
	F = H
	goto o
l:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	D = base.B2i32(base.I32_ctz(Z)|n == 0)
	goto b
c:
	Fn227(m, b, l1, 0, 1)
	a = m.M
	goto d
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	goto d
e:
	s = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == s {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto q
	}
	T = 1
r:
	v = S
	w = u
	x = t
	y = T
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(y)
	m.G0 = b + 32
	return
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	goto e
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != ap {
		Q = h
		goto h
	}
	N = 16
	k = b + N
	aq = m.G0
	e = aq - N
	m.G0 = e
	q = 4
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = O << 1
	if uint32(q) < uint32(P) {
		goto s
	}
	r = q
t:
	Fn202(m, e+q, O, ar, r)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as != 1 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, at, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah != 0 {
		goto i
	}
	I = 16
	j = b + I
	ai = m.G0
	d = ai - I
	m.G0 = d
	o = 4
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = J << 1
	if uint32(o) < uint32(K) {
		goto v
	}
	p = o
w:
	Fn202(m, d+o, J, aj, p)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak != 1 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	goto a
v:
	p = K
	goto w
x:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = an
	m.G0 = d + 16
	goto i
h:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(Q+c<<2))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + R
	goto a
y:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = aw
	goto h
s:
	r = P
	goto t
u:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = av
	m.G0 = e + 16
	goto y
p:
	if uint32(u) < 4 {
		v = 0
		w = u
		x = t
		y = s
		goto g
	}
	Fn1868(m, t)
	a = m.M
	U = 0
	v = U
	w = U
	x = 4
	y = s
	goto g
q:
	T = l
	goto r
}
func Fn224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, c, x, o, g, y, z, i, p, A, j, B, C, D, E int32
	var F, G, H, I, J, q, K, r, s, L, N, O, P, Q, R, S int32
	var T, k, U, V, W, X, t, Y, ae, Z, af, d, ag, u, ah, v int32
	var l, ai, aa, n, e, w, ab, ac, aj, f, ak, ad int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) < uint32(h) {
		goto g
	}
	c = h
h:
	x = c << 2
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	y = 0
	if c == 1 {
		s = y
		L = y
		goto i
	}
	z = 0
	i = g
	p = z
	A = z
	j = o
j:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = B - C
	*(*int32)(unsafe.Add(a, uint32(i))) = D - p
	E = 4
	F = i + E
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(j+E)))
	I = G - H
	J = base.B2i32(uint32(B) < uint32(C)) | base.B2i32(uint32(D) < uint32(p))
	*(*int32)(unsafe.Add(a, uint32(F))) = I - J
	q = base.B2i32(uint32(G) < uint32(H)) | base.B2i32(uint32(I) < uint32(J))
	K = 8
	r = A + 2
	if c&-2 != r {
		i = i + K
		p = q
		A = r
		j = j + K
		goto j
	}
	if c&1 == 0 {
		S = q
		goto k
	}
	s = q
	L = r
i:
	N = L << 2
	O = g + N
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(o+N)))
	R = P - Q
	*(*int32)(unsafe.Add(a, uint32(O))) = R - s
	S = base.B2i32(uint32(P) < uint32(Q)) | base.B2i32(uint32(R) < uint32(s))
k:
	if S == 0 {
		goto a
	}
	if uint32(b) <= uint32(h) {
		goto b
	}
	T = 2
	k = g + x
	U = b<<(uint(T)%32) - c<<(uint(T)%32)
l:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + -1
	if V != 0 {
		goto a
	}
	W = U + -4
	if W == 0 {
		goto b
	}
	k = k + 4
	U = W
	goto l
g:
	c = b
	goto h
d:
	if b != 0 {
		goto m
	}
	e = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(int32(uint32(w)>>2)) <= uint32(e) {
		goto e
	}
	if uint32(w) < uint32(e) {
		goto n
	}
	if w == 0 {
		goto e
	}
	if e != 0 {
		goto o
	}
	Fn1868(m, g)
	a = m.M
	ad = 4
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	return
b:
	af = m.G0
	d = af - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1076812
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1076864
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if uint32(h) <= uint32(b) {
		goto d
	}
	X = 2
	t = o + x
	Y = h<<(uint(X)%32) - c<<(uint(X)%32)
q:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae != 0 {
		goto b
	}
	Z = Y + -4
	if Z == 0 {
		goto d
	}
	t = t + 4
	Y = Z
	goto q
m:
	u = b << 2
	ah = *(*int32)(unsafe.Add(a, uint32(g+u+-4)))
	if ah != 0 {
		e = b
		goto c
	}
	if u != 0 {
		goto r
	}
	n = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	e = n
	goto c
r:
	v = u
	l = b & 1073741823
s:
	ai = *(*int32)(unsafe.Add(a, uint32(g+-4+v)))
	if ai != 0 {
		goto t
	}
	aa = v + -4
	if aa != 0 {
		v = aa
		l = l + -1
		goto s
	}
	n = 0
	goto f
t:
	if uint32(b) < uint32(l) {
		e = b
		goto c
	}
	n = l
	goto f
e:
	return
n:
	aj = m.G0
	f = aj - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1076713
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ab = e << 2
	ac = Fn1870(m, g, ab)
	a = m.M
	if ac != 0 {
		ad = ac
		goto p
	}
	Fn34(m, 4, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, c, B, ah, q, g, ai, r, i, C, s, D, E, d, F, G int32
	var H, I, J, K, L, t, aj, j, u, N, ak, O, k, al, e, P int32
	var am, Q, R, v, an, ao, ap, aq, ar, as, S, l, T, U, w, V int32
	var n, x, at, W, o, au, f, X, av, Y, Z, y, aw, ax, ay, az int32
	var aA, aB, aa, ab, aC, h, z, aD, b int32
	var A, ac, ad, ae, aE, p, af int64
	ag = m.G0
	c = ag - 16
	m.G0 = c
	B = l2 & 255
	if B == 0 {
		goto f
	}
	ah = base.I32_div_u_s(int32(32), B)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		A = 0
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q+g<<2+-4)))
	A = base.I64_extend_i32_u(g)<<5 - base.I64_extend_i32_u(base.I32_clz(ai))
g:
	ac = base.I64_extend_i32_u(l2) & 255
	ad = base.I64_div_u_s(A, ac)
	ae = ad + base.I64_extend_i32_u(base.B2i32(A-ad*ac != 0))
	r = base.I32_wrap_i64(ae)
	if uint64(ae) < 4294967296 {
		goto h
	}
	i = -1
i:
	if i < 0 {
		s = 0
		goto b
	}
	if i != 0 {
		goto j
	}
	D = 0
	E = 1
k:
	d = g + -1
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if g == F {
		goto l
	}
	G = l2 & 31
	H = -1
	I = int32(int64(H<<(uint(l2)%32)) ^ int64(H))
	J = q + d<<2
	K = 0
	if 32 < uint32(l2&255) {
		w = K
		goto a
	}
	if d == 0 {
		w = K
		goto a
	}
	L = 0
	t = q
m:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	j = L
	u = aj
	N = 0
n:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != ak {
		goto c
	}
	O = 4
	k = c + O
	al = m.G0
	e = al - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = P << 1
	R = 8
	if uint32(R) < uint32(Q) {
		goto o
	}
	v = R
p:
	Fn28(m, e+O, P, am, v)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an != 1 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, ao, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn92(m, 1070960, 51, 1077420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if s == 0 {
		goto r
	}
	Fn34(m, s, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = r
	goto i
j:
	C = Fn1865(m, i)
	a = m.M
	if C != 0 {
		D = r
		E = C
		goto k
	}
	s = 1
	goto b
r:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = 0
	z = 1077436
	aD = m.G0
	b = aD - 32
	m.G0 = b
	if uint32(h) < uint32(d) {
		goto s
	}
	p = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(h) <= uint32(d) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if V == 0 {
		goto d
	}
	n = w
	x = V
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n != at {
		goto e
	}
	W = 4
	o = c + W
	au = m.G0
	f = au - 16
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = X << 1
	Z = 8
	if uint32(Z) < uint32(Y) {
		goto v
	}
	y = Z
w:
	Fn28(m, f+W, X, av, y)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aw != 1 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, ax, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	w = l
	goto a
z:
	U = t + 4
	if U != J {
		L = l
		t = U
		goto m
	}
	goto y
c:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = u & I
	*(*uint8)(unsafe.Add(a, uint32(ar+j))) = uint8(as)
	S = 1
	l = j + S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	T = N + S
	if uint32(T&255) < uint32(ah) {
		j = l
		u = int32(uint32(u) >> (uint(G) % 32))
		N = T
		goto n
	}
	goto z
o:
	v = Q
	goto p
q:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aq
	m.G0 = e + 16
	goto c
d:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	aE = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	m.G0 = c + 16
	return
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = x & I
	*(*uint8)(unsafe.Add(a, uint32(aA+n))) = uint8(aB)
	aa = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	ab = int32(uint32(x) >> (uint(G) % 32))
	if ab != 0 {
		n = aa
		x = ab
		goto u
	}
	goto d
v:
	y = Y
	goto w
x:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = az
	m.G0 = f + 16
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	af = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, K, L, N, o, O, P, y, z, Q, A, p, R, l, S int32
	var T, B, aj, q, r, ak, h, U, al, V, C, am, an, ao, ap, aq int32
	var D, W, X, E, F, k, Y, ar, as, at, s, t, au, i, Z, av int32
	var aa, G, aw, ax, ay, az, ab, f, j, u, n, H, aA, v, I, aB int32
	var ac, ad, c, d, e, J, ae, af, w, x, aC, g, aD int32
	var ag, ah int64
	ai = m.G0
	b = ai - 16
	m.G0 = b
	ag = base.I64_extend_i32_u(l3) & 255 * base.I64_extend_i32_u(l2)
	if uint64(ag) <= 17179869152 {
		goto e
	}
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = int64(uint64(ag+31) >> 5)
	if base.B2i32(ah == 0) == 0 {
		goto f
	}
	o = 4
	O = 0
g:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 == P {
		goto h
	}
	y = 0
	z = l1
	Q = l2
	A = o
	p = y
	R = y
	l = y
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = int32(int64(S<<(uint(p)%32)) | int64(R))
	B = p + l3
	if 31 < uint32(B&255) {
		goto j
	}
	X = A
	E = B
	F = T
	k = l
k:
	Y = Q + -1
	if Y == 0 {
		goto l
	}
	z = z + 1
	Q = Y
	A = X
	p = E
	R = F
	l = k
	goto i
f:
	K = base.I32_wrap_i64(ah)
	L = K << 2
	N = Fn1865(m, L)
	a = m.M
	if N != 0 {
		o = N
		O = K
		goto g
	}
	Fn34(m, 4, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if uint32(c) < uint32(int32(uint32(e)>>2)) {
		goto m
	}
	w = d
	x = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 16
	return
l:
	if E&255 != 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = as
	j = k
o:
	u = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == u {
		c = u
		d = f
		e = n
		goto a
	}
	H = j << 2
	aA = *(*int32)(unsafe.Add(a, uint32(f+H+-4)))
	if aA == 0 {
		goto p
	}
	c = j
	d = f
	e = n
	goto a
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = 0
	d = o
	e = ar
	goto a
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != aj {
		D = A
		goto c
	}
	q = 4
	r = b + q
	ak = m.G0
	h = ak - 16
	m.G0 = h
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = U << 1
	if uint32(q) < uint32(V) {
		goto q
	}
	C = q
r:
	Fn202(m, h+q, U, al, C)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if am != 1 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, an, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(D+l<<2))) = T
	W = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	X = D
	E = B + -32
	F = int32(uint32(S) >> (uint(0-p) % 32))
	k = W
	goto k
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = aq
	goto c
q:
	C = V
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ap
	m.G0 = h + 16
	goto t
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != at {
		goto d
	}
	s = 4
	t = b + s
	au = m.G0
	i = au - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aa = Z << 1
	if uint32(s) < uint32(aa) {
		goto u
	}
	G = s
v:
	Fn202(m, i+s, Z, av, G)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aw != 1 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, ax, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ab+k<<2))) = F
	f = ab
	j = k + 1
	goto o
u:
	G = aa
	goto v
w:
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = az
	m.G0 = i + 16
	goto d
p:
	if H == 0 {
		c = u
		d = f
		e = n
		goto a
	}
	v = j & 1073741823
	I = H
x:
	aB = *(*int32)(unsafe.Add(a, uint32(f+I+-4)))
	if aB != 0 {
		goto y
	}
	ac = I + -4
	if ac == 0 {
		c = u
		d = f
		e = n
		goto a
	}
	v = v + -1
	I = ac
	goto x
y:
	if uint32(v) < uint32(j) {
		goto z
	}
	ad = j
A:
	c = ad
	d = f
	e = n
	goto a
z:
	ad = v
	goto A
B:
	Fn34(m, 4, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aC = m.G0
	g = aC - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1076713
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if uint32(e) < uint32(c) {
		goto C
	}
	J = 0
	if e == J {
		w = d
		x = J
		goto b
	}
	if c == 0 {
		Fn1868(m, d)
		a = m.M
		w = 4
		x = J
		goto b
	}
	ae = c << 2
	af = Fn1870(m, d, ae)
	a = m.M
	if af == 0 {
		goto B
	}
	w = af
	x = c
	goto b
}
func Fn237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, e, u, Z, b, c, v, f, w, i, x, y, z, A, j, d int32
	var k, B, C, l, D, E, n, F, G, o, H, I, J, g, aa, K int32
	var L, ab, h, p, N, ac, q, ad, O, P, ae, Q, af, r, s, R int32
	var ag, S, ah, ai, t, T, U, V, W, X int32
	Y = m.G0
	e = Y - 16
	m.G0 = e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z == 0 {
		goto b
	}
	Fn228(m, e+4, l0, 10)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == 0 {
		goto a
	}
	v = c & 3
	if v == 0 {
		A = b
		goto c
	}
	f = b
	w = v
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(i) < 10 {
		goto e
	}
	x = i + 87
f:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	y = f + 1
	z = w + -1
	if z != 0 {
		f = y
		w = z
		goto d
	}
	A = y
c:
	j = b + c
	if uint32(c) < 4 {
		goto g
	}
	d = A
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(k) < 10 {
		goto i
	}
	B = k + 87
j:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	C = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32(l) < 10 {
		goto k
	}
	D = l + 87
l:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	E = d + 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32(n) < 10 {
		goto m
	}
	F = n + 87
n:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	G = d + 3
	o = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32(o) < 10 {
		goto o
	}
	H = o + 87
p:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
	I = d + 4
	if I != j {
		d = I
		goto h
	}
g:
	J = int32(uint32(c) >> 1)
	switch J {
	case 0:
		goto a
	case 1:
		s = 0
		goto q
	default:
	}
	h = 0
	p = c + -1
r:
	N = b + p
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	q = b + h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ac)
	O = -2
	P = j + (h ^ O)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = q + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ae)
	r = h + 2
	if J&2147483646 != r {
		h = r
		p = p + O
		goto r
	}
	if c&2 == 0 {
		goto a
	}
	s = r
q:
	R = b + s
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	S = j + (s ^ -1)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ag)
a:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = 0
	T = Fn109(m, l1, base.B2i32(u&255 != t), 1, t, b, c)
	a = m.M
	if ai == t {
		W = T
		goto s
	}
	U = T
	V = b
t:
	Fn1868(m, V)
	a = m.M
	W = U
s:
	m.G0 = e + 16
	return W
u:
	X = 1
	Fn1632(m, X, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = Fn1865(m, 1)
	a = m.M
	if g == 0 {
		goto u
	}
	aa = 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aa)
	K = 0
	L = 1
	ab = Fn109(m, l1, base.B2i32(u&255 != K), L, K, g, L)
	a = m.M
	U = ab
	V = g
	goto t
e:
	x = i | 48
	goto f
i:
	B = k | 48
	goto j
k:
	D = l | 48
	goto l
m:
	F = n | 48
	goto n
o:
	H = o | 48
	goto p
}
func Fn249(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var aq, b, j, o, ar, F, k, as, G, c, at, f, au, H, av, g int32
	var p, I, J, K, q, L, aw, N, r, O, P, s, t, ax, ay, Q int32
	var az, aA, R, S, T, u, U, V, aB, l, v, W, w, X, aC, Y int32
	var aD, x, Z, aE, aF, aG, aH, aa, y, aI, ab, d, aJ, h, aK, ac int32
	var aL, i, z, ad, ae, af, A, ag, aM, ah, B, ai, aj, C, D, aN int32
	var aO, ak, aP, aQ, al, am, an, E, ao, ap, aR, n, aS, aT, e, aU int32
	var aV int64
	aq = m.G0
	b = aq - 64
	m.G0 = b
	j = Fn1865(m, 396)
	a = m.M
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	o = Fn1865(m, 8)
	a = m.M
	if o == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn1865(m, 56)
	a = m.M
	if k == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)+392))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 8
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	c = b + 12
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = at
k:
	if f == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == au {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + 4
	V = f
m:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB + -1
	l = V
c:
	if l == 0 {
		goto n
	}
	v = l
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W + 1
	if int64(uint64(l1)>>(uint(base.I64_extend_i32_u(W))%64))&1 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w&7 != 0 {
		x = w
		goto p
	}
	X = w + -8
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aC + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	x = aD
p:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	Fn268(m, b+56, b+60)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aF = Fn291(m, b+48)
	a = m.M
	Fn664(m, b, aF, aE, Z, x)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG&1 != 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH + 1
a:
	d = b + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = aJ
s:
	if h == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == aK {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h + 4
	ap = h
u:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR + -1
	n = ap
e:
	if n != 0 {
		v = n
		goto o
	}
n:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aS != 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn1868(m, aT)
		a = m.M
	}
	e = Fn1865(m, 56)
	a = m.M
	if e == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	aV = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = aV
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aU
	m.G0 = b + 64
	return e + 8
h:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	l = 0
	goto c
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != 0 {
		goto x
	}
	l = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto b
x:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = H
	p = av
y:
	I = g << 3
	J = p + I
	K = J + -4
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if q == 0 {
		goto z
	}
	L = base.I32_ctz(q)
	*(*int32)(unsafe.Add(a, uint32(K))) = q & base.I32_rotl(int32(-2), L)
	aw = *(*int32)(unsafe.Add(a, uint32(J+-8)))
	N = aw + L*12
	r = N + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 2 {
		goto A
	}
	switch O {
	default:
		V = r
		goto m
	case 1:
		goto B
	}
C:
	goto w
f:
	if u != 0 {
		g = u
		p = U
		goto y
	}
	goto C
A:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(Q)+392))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != aA {
		goto D
	}
	Fn404(m, c)
	a = m.M
D:
	R = g + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = S + I
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(T))) = Q + 8
	u = R
	U = S
	goto f
B:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	ax = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t + ay<<2
	f = t
	goto k
z:
	P = g + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	u = P
	U = p
	goto f
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa&7 != 0 {
		goto a
	}
	y = aa + -8
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	if ab != 0 {
		goto a
	}
	Fn244(m, b+60)
	a = m.M
	goto a
E:
	n = 0
	goto e
d:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac != 0 {
		goto F
	}
	n = 0
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto d
F:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ac
	z = aL
G:
	ad = i << 3
	ae = z + ad
	af = ae + -4
	A = *(*int32)(unsafe.Add(a, uint32(af)))
	if A == 0 {
		goto H
	}
	ag = base.I32_ctz(A)
	*(*int32)(unsafe.Add(a, uint32(af))) = A & base.I32_rotl(int32(-2), ag)
	aM = *(*int32)(unsafe.Add(a, uint32(ae+-8)))
	ah = aM + ag*12
	B = ah + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == 2 {
		goto I
	}
	switch ai {
	default:
		ap = B
		goto u
	case 1:
		goto J
	}
K:
	goto E
g:
	if E != 0 {
		i = E
		z = ao
		goto G
	}
	goto K
I:
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)+392))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != aQ {
		goto L
	}
	Fn404(m, d)
	a = m.M
L:
	al = i + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = am + ad
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(an))) = ak + 8
	E = al
	ao = am
	goto g
J:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	aN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D + aO<<2
	h = D
	goto s
H:
	aj = i + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	E = aj
	ao = z
	goto g
v:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, b, j, o, as, G, k, at, H, au, av, c, aw, f, ax, I int32
	var ay, g, p, J, K, L, q, N, az, O, r, P, Q, s, t, aA int32
	var aB, R, aC, aD, S, T, U, u, V, W, aE, l, v, w, X, aF int32
	var x, Y, aG, Z, aH, y, aa, aI, aJ, aK, aL, ab, z, aM, ac, d int32
	var aN, h, aO, ad, aP, i, A, ae, af, ag, B, ah, aQ, ai, C, aj int32
	var ak, D, E, aR, aS, al, aT, aU, am, an, ao, F, ap, aq, aV, n int32
	var aW, aX, e, aY int32
	var aZ int64
	ar = m.G0
	b = ar - 64
	m.G0 = b
	j = Fn1865(m, 396)
	a = m.M
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	o = Fn1865(m, 8)
	a = m.M
	if o == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn1865(m, 56)
	a = m.M
	if k == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)+392))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 8
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = b + 12
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = aw
k:
	if f == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == ax {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + 4
	W = f
m:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE + -1
	l = W
c:
	if l == 0 {
		goto n
	}
	v = l
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w + 1
	X = int32(uint32(w) >> 5)
	if uint32(av) <= uint32(X) {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(au+X<<2)))
	if int32(uint32(aF)>>(uint(w)%32))&1 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if x&7 != 0 {
		y = x
		goto p
	}
	Y = x + -8
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aG + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	y = aH
p:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	Fn268(m, b+56, b+60)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = Fn291(m, b+48)
	a = m.M
	Fn664(m, b, aJ, aI, aa, y)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK&1 != 0 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL + 1
a:
	d = b + 12
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = aN
s:
	if h == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == aO {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h + 4
	aq = h
u:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV + -1
	n = aq
e:
	if n != 0 {
		v = n
		goto o
	}
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aW != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn1868(m, aX)
		a = m.M
	}
	e = Fn1865(m, 56)
	a = m.M
	if e == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = aZ
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aY
	m.G0 = b + 64
	return e + 8
h:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	l = 0
	goto c
b:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I != 0 {
		goto x
	}
	l = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto b
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = I
	p = ay
y:
	J = g << 3
	K = p + J
	L = K + -4
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	if q == 0 {
		goto z
	}
	N = base.I32_ctz(q)
	*(*int32)(unsafe.Add(a, uint32(L))) = q & base.I32_rotl(int32(-2), N)
	az = *(*int32)(unsafe.Add(a, uint32(K+-8)))
	O = az + N*12
	r = O + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 2 {
		goto A
	}
	switch P {
	default:
		W = r
		goto m
	case 1:
		goto B
	}
C:
	goto w
f:
	if u != 0 {
		g = u
		p = V
		goto y
	}
	goto C
A:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(R)+392))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != aD {
		goto D
	}
	Fn404(m, c)
	a = m.M
D:
	S = g + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = T + J
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(U))) = R + 8
	u = S
	V = T
	goto f
B:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	aA = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t + aB<<2
	f = t
	goto k
z:
	Q = g + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	u = Q
	V = p
	goto f
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab&7 != 0 {
		goto a
	}
	z = ab + -8
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	if ac != 0 {
		goto a
	}
	Fn244(m, b+60)
	a = m.M
	goto a
E:
	n = 0
	goto e
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad != 0 {
		goto F
	}
	n = 0
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto d
F:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ad
	A = aP
G:
	ae = i << 3
	af = A + ae
	ag = af + -4
	B = *(*int32)(unsafe.Add(a, uint32(ag)))
	if B == 0 {
		goto H
	}
	ah = base.I32_ctz(B)
	*(*int32)(unsafe.Add(a, uint32(ag))) = B & base.I32_rotl(int32(-2), ah)
	aQ = *(*int32)(unsafe.Add(a, uint32(af+-8)))
	ai = aQ + ah*12
	C = ai + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 2 {
		goto I
	}
	switch aj {
	default:
		aq = C
		goto u
	case 1:
		goto J
	}
K:
	goto E
g:
	if F != 0 {
		i = F
		A = ap
		goto G
	}
	goto K
I:
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	aT = *(*int32)(unsafe.Add(a, uint32(al)+392))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != aU {
		goto L
	}
	Fn404(m, d)
	a = m.M
L:
	am = i + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = an + ae
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ao))) = al + 8
	F = am
	ap = an
	goto g
J:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	aR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E + aS<<2
	h = E
	goto s
H:
	ak = i + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	F = ak
	ap = A
	goto g
v:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn284(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, b, ai, r, l, aj, ak, s, A, d, B, C, c, al, am, an int32
	var t, D, ao, E, i, u, F, v, j, G, H, ap, I, J, aq, K int32
	var L, N, w, k, O, P, ar, Q, R, as, S, at, T, g, au, p int32
	var av, U, aw, n, V, ax, ay, az, W, x, aA, o, X, aB, aC, aD int32
	var Y, y, aE, Z, aa, aF, ab, h, ac, ad, z, ae, af, aG, aH, ag int32
	var q, aI, e, aJ, aK, f, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	ah = m.G0
	b = ah - 1200
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 32 <= uint32(r) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = int32(1) << (uint(r) % 32)
	l = b + 4 + r*36
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aj
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aP
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	s = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 31 < uint32(s) {
		goto k
	}
	A = 36
	d = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(b)+1156))
	C = int32(1) << (uint(s) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = int32(int64(B) | int64(C))
	c = b + 4 + s*A
	if B&C != 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
a:
	q = Fn1865(m, 1164)
	a = m.M
	if q != 0 {
		*(*int64)(unsafe.Add(a, uint32(q))) = 4294967297
		base.MemoryCopy(m, q+8, b+4, int32(1156))
		m.G0 = b + 1200
		return q
	}
	Fn1632(m, 1164, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = m.G0
	f = aK - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1092956
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1092996
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = m.G0
	e = aI - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1092956
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1092996
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aU = *(*int64)(unsafe.Add(a, uint32(c)))
	aV = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+1192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aU
	t = *(*int32)(unsafe.Add(a, uint32(b)+1172))
	if t == -1 {
		goto a
	}
	switch t - base.B2i32(t != 0) {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+1160)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+1160))
	if u == 0 {
		goto d
	}
	F = i + 8
	v = base.I32_ctz(u)
	j = F + v*36
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch G - base.B2i32(G != 0) {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	Fn285(m, j)
	a = m.M
b:
	if v == 31 {
		goto d
	}
	L = v
q:
	N = int32(-2) << (uint(L) % 32) & u
	if N == 0 {
		goto d
	}
	w = base.I32_ctz(N)
	k = F + w*36
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	switch O - base.B2i32(O != 0) {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ar + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto c
	}
	Fn285(m, k)
	a = m.M
c:
	if w != 31 {
		L = w
		goto q
	}
d:
	if i == -1 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = at + -1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	if T != 0 {
		goto f
	}
	Fn1867(m, i)
	a = m.M
f:
	goto a
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+1160)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ad == 0 {
		goto t
	}
	z = ac
	ae = ad
u:
	Fn286(m, z)
	a = m.M
	af = ae + -1
	if af != 0 {
		z = z + 32
		ae = af
		goto u
	}
t:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aG == 0 {
		goto v
	}
	Fn1867(m, ac)
	a = m.M
v:
	if h == -1 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	if ag != 0 {
		goto g
	}
	Fn1867(m, h)
	a = m.M
g:
	goto a
m:
	g = b + 1160
	au = m.G0
	p = au - 16
	m.G0 = p
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	U = 3
	if av&U != U {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
	n = aw ^ 3
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V + -1
	if V != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if ax == 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn1867(m, ay)
	a = m.M
w:
	Fn1867(m, n)
	a = m.M
h:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	W = 3
	if az&W != W {
		goto i
	}
	x = b + 1180
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16843009
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(x))) = 72340172838076673
	o = aA ^ 3
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X + -1
	if X != 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Fn1867(m, aC)
	a = m.M
x:
	Fn1867(m, o)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aD == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Y&7 != 0 {
		goto e
	}
	y = Y + -8
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = y
	if Z != 0 {
		goto e
	}
	Fn244(m, p+12)
	a = m.M
e:
	m.G0 = p + 16
	goto a
o:
	Fn286(m, j)
	a = m.M
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ap + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	Fn287(m, j)
	a = m.M
	goto b
s:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	S = as + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto c
	}
	Fn287(m, k)
	a = m.M
	goto c
r:
	Fn286(m, k)
	a = m.M
	goto c
}
func Fn299(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.M
	var Z, bD, I, bE, J, bF, aa, bG, K, bH, bI, ab, ac, ad, bJ, ae int64
	var af, ag, ah, ai, aj, bK, bL, bM, bN, L, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, bO, N, bP, O, bQ, aA int64
	var bR, P, bS, Q, bT, aB, bU, R, bV, bW, aC, aD, aE, bX, aF, aG int64
	var aH, aI, aJ, aK, bY, bZ, b0, b1, S, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, b2, T, b3, U, b4, a1, b5 int64
	var a2, b6, b7, b8, b9, a3, a4, s, a5, a6, t, a7, g, a8, a9, u int64
	var ba, bb, bc, bd, v, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv int64
	var ca, d, bw, cb, cc, e, f, b, cd, w, o, ce, x, j, y, p int32
	var bx, z, by, V, W, A, bz, k, B, cf, c, h, i, cg, C, q int32
	var ch, D, l, E, r, bA, F, bB, X, Y, G, bC, n, H int32
	_, _ = ce, ch
	Z = 0
	ca = m.G0
	d = ca - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch bw&3 + -1 {
	default:
	case 1, 2:
		goto a
	}
	e = l2 + 1
	f = int32(uint32(bw) >> 2)
b:
	b = d + 8
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd + f
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w != 0 {
		goto c
	}
	p = 0
d:
	bx = f - p
	z = bx & 7
	by = bx & -8
	if uint32(by) <= uint32(p) {
		A = p
		goto e
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bN = *(*int64)(unsafe.Add(a, uint32(b)))
	V = p
	L = bL
	ak = bK
	al = bM
	am = bN
f:
	an = *(*int64)(unsafe.Add(a, uint32(e+V)))
	ao = an ^ al
	ap = ao + ak
	aq = am + L
	ar = aq ^ base.I64_rotl(L, int64(13))
	as = ap + ar
	at = as ^ base.I64_rotl(ar, int64(17))
	au = ap ^ base.I64_rotl(ao, int64(16))
	av = 32
	aw = au + base.I64_rotl(aq, av)
	ax = base.I64_rotl(au, int64(21)) ^ aw
	ay = base.I64_rotl(as, av)
	az = aw ^ an
	W = V + 8
	if uint32(W) < uint32(by) {
		V = W
		L = at
		ak = ay
		al = ax
		am = az
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	A = W
e:
	bz = 4
	if uint32(bz) <= uint32(z) {
		goto g
	}
	k = 0
	N = 0
h:
	if uint32(z) <= uint32(k|1) {
		B = k
		O = N
		goto i
	}
	bP = int64(*(*uint16)(unsafe.Add(a, uint32(e+A+k))))
	B = k | 2
	O = bP<<(uint(base.I64_extend_i32_u(k<<3))%64) | N
i:
	if uint32(z) <= uint32(B) {
		aA = O
		goto j
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(e+(B+A)))))
	aA = bQ<<(uint(base.I64_extend_i32_u(B<<3))%64) | O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
k:
	cf = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(cf)
	c = d + 8
	h = d + 79
	i = 1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cg + i
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if C != 0 {
		goto l
	}
	r = 0
m:
	bA = i - r
	F = bA & 7
	bB = bA & -8
	if uint32(bB) <= uint32(r) {
		G = r
		goto n
	}
	bY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	b1 = *(*int64)(unsafe.Add(a, uint32(c)))
	X = r
	S = bZ
	aL = bY
	aM = b0
	aN = b1
o:
	aO = *(*int64)(unsafe.Add(a, uint32(h+X)))
	aP = aO ^ aM
	aQ = aP + aL
	aR = aN + S
	aS = aR ^ base.I64_rotl(S, int64(13))
	aT = aQ + aS
	aU = aT ^ base.I64_rotl(aS, int64(17))
	aV = aQ ^ base.I64_rotl(aP, int64(16))
	aW = 32
	aX = aV + base.I64_rotl(aR, aW)
	aY = base.I64_rotl(aV, int64(21)) ^ aX
	aZ = base.I64_rotl(aT, aW)
	a0 = aX ^ aO
	Y = X + 8
	if uint32(Y) < uint32(bB) {
		X = Y
		S = aU
		aL = aZ
		aM = aY
		aN = a0
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	G = Y
n:
	bC = 4
	if uint32(bC) <= uint32(F) {
		goto p
	}
	n = 0
	T = 0
q:
	if uint32(F) <= uint32(n|1) {
		H = n
		U = T
		goto r
	}
	b3 = int64(*(*uint16)(unsafe.Add(a, uint32(h+G+n))))
	H = n | 2
	U = b3<<(uint(base.I64_extend_i32_u(n<<3))%64) | T
r:
	if uint32(F) <= uint32(H) {
		a1 = U
		goto s
	}
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(h+(H+G)))))
	a1 = b4<<(uint(base.I64_extend_i32_u(H<<3))%64) | U
s:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
t:
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a3 = b7 | b6<<56
	a4 = b8 ^ a3
	s = 16
	a5 = a4 + b9
	a6 = base.I64_rotl(a4, s) ^ a5
	t = 21
	a7 = a2 + b5
	g = 32
	a8 = a6 + base.I64_rotl(a7, g)
	a9 = base.I64_rotl(a6, t) ^ a8
	u = 13
	ba = base.I64_rotl(a2, u) ^ a7
	bb = a5 + ba
	bc = a9 + (base.I64_rotl(bb, g) ^ 255)
	bd = base.I64_rotl(a9, s) ^ bc
	v = 17
	be = bb ^ base.I64_rotl(ba, v)
	bf = a8 ^ a3 + be
	bg = bd + base.I64_rotl(bf, g)
	bh = base.I64_rotl(bd, t) ^ bg
	bi = bf ^ base.I64_rotl(be, u)
	bj = bi + bc
	bk = bh + base.I64_rotl(bj, g)
	bl = base.I64_rotl(bh, s) ^ bk
	bm = bj ^ base.I64_rotl(bi, v)
	bn = bm + bg
	bo = bl + base.I64_rotl(bn, g)
	bp = base.I64_rotl(bl, t) ^ bo
	bq = base.I64_rotl(bm, u) ^ bn
	br = bq + bk
	bs = bp + base.I64_rotl(br, g)
	bt = base.I64_rotl(bq, v) ^ br
	bu = base.I64_rotl(bt, u) ^ (bt + bo)
	bv = bu + bs
	return base.I64_rotl(base.I64_rotl(bp, s)^bs, t) ^ base.I64_rotl(bu, v) ^ base.I64_rotl(bv, g) ^ bv
a:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = cc
	f = cb
	goto b
c:
	o = 8 - w
	ce = base.B2i32(uint32(f) < uint32(o))
	if uint32(f) < uint32(o) {
		goto u
	}
	x = o
v:
	if 4 <= uint32(x) {
		goto w
	}
	j = 0
	I = 0
x:
	if uint32(x) <= uint32(j|1) {
		y = j
		J = I
		goto y
	}
	bE = int64(*(*uint16)(unsafe.Add(a, uint32(e+j))))
	y = j | 2
	J = bE<<(uint(base.I64_extend_i32_u(j<<3))%64) | I
y:
	if uint32(x) <= uint32(y) {
		aa = J
		goto z
	}
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	aa = bF<<(uint(base.I64_extend_i32_u(y<<3))%64) | J
z:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	K = bG | aa<<(uint(base.I64_extend_i32_u(w<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	if uint32(f) < uint32(o) {
		goto A
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ab = bI ^ K
	ac = bH + ab
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)))
	ae = ad + bJ
	af = base.I64_rotl(ad, int64(13)) ^ ae
	ag = ac + af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag ^ base.I64_rotl(af, int64(17))
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(ag, ah)
	ai = ac ^ base.I64_rotl(ab, int64(16))
	aj = ai + base.I64_rotl(ae, ah)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ai, int64(21)) ^ aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj ^ K
	p = o
	goto d
w:
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	j = 4
	I = bD
	goto x
u:
	x = f
	goto v
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + f
	goto k
g:
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(e+A))))
	k = bz
	N = bO
	goto h
l:
	q = 8 - C
	ch = base.B2i32(uint32(i) < uint32(q))
	if uint32(i) < uint32(q) {
		goto B
	}
	D = q
C:
	if 4 <= uint32(D) {
		goto D
	}
	l = 0
	P = 0
E:
	if uint32(D) <= uint32(l|1) {
		E = l
		Q = P
		goto F
	}
	bS = int64(*(*uint16)(unsafe.Add(a, uint32(h+l))))
	E = l | 2
	Q = bS<<(uint(base.I64_extend_i32_u(l<<3))%64) | P
F:
	if uint32(D) <= uint32(E) {
		aB = Q
		goto G
	}
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(h+E))))
	aB = bT<<(uint(base.I64_extend_i32_u(E<<3))%64) | Q
G:
	bU = *(*int64)(unsafe.Add(a, uint32(c)+48))
	R = bU | aB<<(uint(base.I64_extend_i32_u(C<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	if uint32(i) < uint32(q) {
		goto H
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aC = bW ^ R
	aD = bV + aC
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	aF = aE + bX
	aG = base.I64_rotl(aE, int64(13)) ^ aF
	aH = aD + aG
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH ^ base.I64_rotl(aG, int64(17))
	aI = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aH, aI)
	aJ = aD ^ base.I64_rotl(aC, int64(16))
	aK = aJ + base.I64_rotl(aF, aI)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aJ, int64(21)) ^ aK
	*(*int64)(unsafe.Add(a, uint32(c))) = aK ^ R
	r = q
	goto m
D:
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	l = 4
	P = bR
	goto E
B:
	D = i
	goto C
H:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C + i
	goto t
p:
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(h+G))))
	n = bC
	T = b2
	goto q
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var Y, c, v, Z, aa, ab, ac, b, g, w, x, y, z, A, d, B int32
	var ad, ae, af, ag, j, k, o, p, q, C, D, E, F, G, H, I int32
	var r, J, K, ah, L, N, h, e, i, O, s, P, Q, R, ai, S int32
	var T, U, t, f, V, l, aj, n, ak, al, am, W, X, u int32
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Y + (0-l2)*12
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+-12))))
	switch v&3 + -1 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	b = int32(uint32(v) >> 2)
	g = c + -11
a:
	if uint32(b) < 4 {
		h = 0
		e = b
		i = g
		goto b
	}
	w = b + -4
	x = int32(uint32(w)>>2) + 1
	y = x & 3
	if uint32(w) < 12 {
		D = 0
		E = b
		F = g
		goto f
	}
	z = 0
	A = b
	d = g
	B = x & 2147483644
g:
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	j = 5
	k = 656542357
	o = (ad ^ base.I32_rotl((ae^base.I32_rotl((af^base.I32_rotl((ag^base.I32_rotl(z, j))*k, j))*k, j))*k, j)) * k
	p = A + -16
	q = d + 16
	C = B + -4
	if C != 0 {
		z = o
		A = p
		d = q
		B = C
		goto g
	}
	if y == 0 {
		h = o
		e = p
		i = q
		goto b
	}
	D = o
	E = p
	F = q
f:
	G = y
	H = D
	I = E
	r = F
h:
	J = I + -4
	K = r + 4
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	L = (ah ^ base.I32_rotl(H, int32(5))) * 656542357
	N = G + -1
	if N != 0 {
		G = N
		H = L
		I = J
		r = K
		goto h
	}
	h = L
	e = J
	i = K
b:
	if e == 0 {
		u = h
		goto c
	}
	O = e & 3
	if O != 0 {
		goto i
	}
	U = i
	t = h
j:
	if uint32(e) < 4 {
		u = t
		goto c
	}
	f = U
	V = t
k:
	l = 5
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = 656542357
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	W = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(V, l)^aj)*n, l)^ak)*n, l)^al)*n, l) ^ am) * n
	X = f + 4
	if X != i+e {
		f = X
		V = W
		goto k
	}
	u = W
c:
	return base.I64_extend_i32_u((base.I32_rotl(u, int32(5)) ^ 255) * 656542357)
d:
	ab = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	b = ab
	g = ac
	goto a
e:
	Z = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	b = Z
	g = aa
	goto a
i:
	s = i
	P = h
	Q = O
l:
	R = s + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = (base.I32_rotl(P, int32(5)) ^ ai) * 656542357
	T = Q + -1
	if T != 0 {
		s = R
		P = S
		Q = T
		goto l
	}
	U = R
	t = S
	goto j
}
func Fn304(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.M
	var Z, bD, I, bE, J, bF, aa, bG, K, bH, bI, ab, ac, ad, bJ, ae int64
	var af, ag, ah, ai, aj, bK, bL, bM, bN, L, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, bO, N, bP, O, bQ, aA int64
	var bR, P, bS, Q, bT, aB, bU, R, bV, bW, aC, aD, aE, bX, aF, aG int64
	var aH, aI, aJ, aK, bY, bZ, b0, b1, S, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, b2, T, b3, U, b4, a1, b5 int64
	var a2, b6, b7, b8, b9, a3, a4, s, a5, a6, t, a7, g, a8, a9, u int64
	var ba, bb, bc, bd, v, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv int64
	var ca, d, bw, cb, cc, e, f, b, cd, w, o, ce, x, j, y, p int32
	var bx, z, by, V, W, A, bz, k, B, cf, c, h, i, cg, C, q int32
	var ch, D, l, E, r, bA, F, bB, X, Y, G, bC, n, H int32
	_, _ = ce, ch
	Z = 0
	ca = m.G0
	d = ca - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch bw&3 + -1 {
	default:
	case 1, 2:
		goto a
	}
	e = l2 + 1
	f = int32(uint32(bw) >> 2)
b:
	b = d + 8
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd + f
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w != 0 {
		goto c
	}
	p = 0
d:
	bx = f - p
	z = bx & 7
	by = bx & -8
	if uint32(by) <= uint32(p) {
		A = p
		goto e
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bN = *(*int64)(unsafe.Add(a, uint32(b)))
	V = p
	L = bL
	ak = bK
	al = bM
	am = bN
f:
	an = *(*int64)(unsafe.Add(a, uint32(e+V)))
	ao = an ^ al
	ap = ao + ak
	aq = am + L
	ar = aq ^ base.I64_rotl(L, int64(13))
	as = ap + ar
	at = as ^ base.I64_rotl(ar, int64(17))
	au = ap ^ base.I64_rotl(ao, int64(16))
	av = 32
	aw = au + base.I64_rotl(aq, av)
	ax = base.I64_rotl(au, int64(21)) ^ aw
	ay = base.I64_rotl(as, av)
	az = aw ^ an
	W = V + 8
	if uint32(W) < uint32(by) {
		V = W
		L = at
		ak = ay
		al = ax
		am = az
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	A = W
e:
	bz = 4
	if uint32(bz) <= uint32(z) {
		goto g
	}
	k = 0
	N = 0
h:
	if uint32(z) <= uint32(k|1) {
		B = k
		O = N
		goto i
	}
	bP = int64(*(*uint16)(unsafe.Add(a, uint32(e+A+k))))
	B = k | 2
	O = bP<<(uint(base.I64_extend_i32_u(k<<3))%64) | N
i:
	if uint32(z) <= uint32(B) {
		aA = O
		goto j
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(e+(B+A)))))
	aA = bQ<<(uint(base.I64_extend_i32_u(B<<3))%64) | O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
k:
	cf = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(cf)
	c = d + 8
	h = d + 79
	i = 1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cg + i
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if C != 0 {
		goto l
	}
	r = 0
m:
	bA = i - r
	F = bA & 7
	bB = bA & -8
	if uint32(bB) <= uint32(r) {
		G = r
		goto n
	}
	bY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	b1 = *(*int64)(unsafe.Add(a, uint32(c)))
	X = r
	S = bZ
	aL = bY
	aM = b0
	aN = b1
o:
	aO = *(*int64)(unsafe.Add(a, uint32(h+X)))
	aP = aO ^ aM
	aQ = aP + aL
	aR = aN + S
	aS = aR ^ base.I64_rotl(S, int64(13))
	aT = aQ + aS
	aU = aT ^ base.I64_rotl(aS, int64(17))
	aV = aQ ^ base.I64_rotl(aP, int64(16))
	aW = 32
	aX = aV + base.I64_rotl(aR, aW)
	aY = base.I64_rotl(aV, int64(21)) ^ aX
	aZ = base.I64_rotl(aT, aW)
	a0 = aX ^ aO
	Y = X + 8
	if uint32(Y) < uint32(bB) {
		X = Y
		S = aU
		aL = aZ
		aM = aY
		aN = a0
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	G = Y
n:
	bC = 4
	if uint32(bC) <= uint32(F) {
		goto p
	}
	n = 0
	T = 0
q:
	if uint32(F) <= uint32(n|1) {
		H = n
		U = T
		goto r
	}
	b3 = int64(*(*uint16)(unsafe.Add(a, uint32(h+G+n))))
	H = n | 2
	U = b3<<(uint(base.I64_extend_i32_u(n<<3))%64) | T
r:
	if uint32(F) <= uint32(H) {
		a1 = U
		goto s
	}
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(h+(H+G)))))
	a1 = b4<<(uint(base.I64_extend_i32_u(H<<3))%64) | U
s:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
t:
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a3 = b7 | b6<<56
	a4 = b8 ^ a3
	s = 16
	a5 = a4 + b9
	a6 = base.I64_rotl(a4, s) ^ a5
	t = 21
	a7 = a2 + b5
	g = 32
	a8 = a6 + base.I64_rotl(a7, g)
	a9 = base.I64_rotl(a6, t) ^ a8
	u = 13
	ba = base.I64_rotl(a2, u) ^ a7
	bb = a5 + ba
	bc = a9 + (base.I64_rotl(bb, g) ^ 255)
	bd = base.I64_rotl(a9, s) ^ bc
	v = 17
	be = bb ^ base.I64_rotl(ba, v)
	bf = a8 ^ a3 + be
	bg = bd + base.I64_rotl(bf, g)
	bh = base.I64_rotl(bd, t) ^ bg
	bi = bf ^ base.I64_rotl(be, u)
	bj = bi + bc
	bk = bh + base.I64_rotl(bj, g)
	bl = base.I64_rotl(bh, s) ^ bk
	bm = bj ^ base.I64_rotl(bi, v)
	bn = bm + bg
	bo = bl + base.I64_rotl(bn, g)
	bp = base.I64_rotl(bl, t) ^ bo
	bq = base.I64_rotl(bm, u) ^ bn
	br = bq + bk
	bs = bp + base.I64_rotl(br, g)
	bt = base.I64_rotl(bq, v) ^ br
	bu = base.I64_rotl(bt, u) ^ (bt + bo)
	bv = bu + bs
	return base.I64_rotl(base.I64_rotl(bp, s)^bs, t) ^ base.I64_rotl(bu, v) ^ base.I64_rotl(bv, g) ^ bv
a:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = cc
	f = cb
	goto b
c:
	o = 8 - w
	ce = base.B2i32(uint32(f) < uint32(o))
	if uint32(f) < uint32(o) {
		goto u
	}
	x = o
v:
	if 4 <= uint32(x) {
		goto w
	}
	j = 0
	I = 0
x:
	if uint32(x) <= uint32(j|1) {
		y = j
		J = I
		goto y
	}
	bE = int64(*(*uint16)(unsafe.Add(a, uint32(e+j))))
	y = j | 2
	J = bE<<(uint(base.I64_extend_i32_u(j<<3))%64) | I
y:
	if uint32(x) <= uint32(y) {
		aa = J
		goto z
	}
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	aa = bF<<(uint(base.I64_extend_i32_u(y<<3))%64) | J
z:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	K = bG | aa<<(uint(base.I64_extend_i32_u(w<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	if uint32(f) < uint32(o) {
		goto A
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ab = bI ^ K
	ac = bH + ab
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)))
	ae = ad + bJ
	af = base.I64_rotl(ad, int64(13)) ^ ae
	ag = ac + af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag ^ base.I64_rotl(af, int64(17))
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(ag, ah)
	ai = ac ^ base.I64_rotl(ab, int64(16))
	aj = ai + base.I64_rotl(ae, ah)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ai, int64(21)) ^ aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj ^ K
	p = o
	goto d
w:
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	j = 4
	I = bD
	goto x
u:
	x = f
	goto v
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + f
	goto k
g:
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(e+A))))
	k = bz
	N = bO
	goto h
l:
	q = 8 - C
	ch = base.B2i32(uint32(i) < uint32(q))
	if uint32(i) < uint32(q) {
		goto B
	}
	D = q
C:
	if 4 <= uint32(D) {
		goto D
	}
	l = 0
	P = 0
E:
	if uint32(D) <= uint32(l|1) {
		E = l
		Q = P
		goto F
	}
	bS = int64(*(*uint16)(unsafe.Add(a, uint32(h+l))))
	E = l | 2
	Q = bS<<(uint(base.I64_extend_i32_u(l<<3))%64) | P
F:
	if uint32(D) <= uint32(E) {
		aB = Q
		goto G
	}
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(h+E))))
	aB = bT<<(uint(base.I64_extend_i32_u(E<<3))%64) | Q
G:
	bU = *(*int64)(unsafe.Add(a, uint32(c)+48))
	R = bU | aB<<(uint(base.I64_extend_i32_u(C<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	if uint32(i) < uint32(q) {
		goto H
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aC = bW ^ R
	aD = bV + aC
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	aF = aE + bX
	aG = base.I64_rotl(aE, int64(13)) ^ aF
	aH = aD + aG
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH ^ base.I64_rotl(aG, int64(17))
	aI = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aH, aI)
	aJ = aD ^ base.I64_rotl(aC, int64(16))
	aK = aJ + base.I64_rotl(aF, aI)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aJ, int64(21)) ^ aK
	*(*int64)(unsafe.Add(a, uint32(c))) = aK ^ R
	r = q
	goto m
D:
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	l = 4
	P = bR
	goto E
B:
	D = i
	goto C
H:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C + i
	goto t
p:
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(h+G))))
	n = bC
	T = b2
	goto q
}
func Fn424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, aM, v, w, x, y, z, A, ab, ac, ad, ae, af, l, aN, aO int32
	var B, C, D, E, F, G, ag, ah, ai, aj, ak, n, o, aP, al, b int32
	var am, p, H, an, ao, c, ap, aQ, q, aR, aq, I, J, K, L, N int32
	var O, ar, as, at, au, av, r, d, aS, aw, ax, aT, aU, ay, P, Q int32
	var R, S, T, U, az, aA, aB, aC, aD, s, e, aV, f, aW, aE, g int32
	var aX, aF, V, W, X, Y, Z, aa, aG, aH, aI, aJ, aK, t, h, u int32
	var aY, i, j, k int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	_, _, _, _ = aP, aS, aV, aY
	aL = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(v) < uint32(w) {
		goto f
	}
	x = w
g:
	y = 0
	if x == y {
		l = y
		goto a
	}
	z = aL
	A = aM
	ab = x
h:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ac != ad {
		goto i
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		z = z + ae
		A = A + ae
		ab = af
		goto h
	}
	l = y
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(B) < uint32(C) {
		goto j
	}
	D = C
k:
	E = 0
	if D == E {
		n = E
		goto b
	}
	F = aN
	G = aO
	ag = D
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ah != ai {
		goto m
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		F = F + aj
		G = G + aj
		ag = ak
		goto l
	}
	n = E
b:
	if n != 0 {
		goto n
	}
	o = B - C
o:
	aP = base.B2i32(o < 0)
	if o < 0 {
		goto p
	}
	al = 64
q:
	b = l0 + al
	if o < 0 {
		goto r
	}
	am = 96
s:
	p = l0 + am
	if l != 0 {
		goto t
	}
	H = v - w
u:
	an = 26
	ao = 32
	c = l0 + int32(uint32(H^-1)>>(uint(an)%32))&ao
	ap = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(b+ap)))
	q = l0 + int32(uint32(H)>>(uint(an)%32))&ao
	aR = *(*int32)(unsafe.Add(a, uint32(q+ap)))
	aq = 8
	I = *(*int32)(unsafe.Add(a, uint32(b+aq)))
	J = *(*int32)(unsafe.Add(a, uint32(q+aq)))
	if uint32(I) < uint32(J) {
		goto v
	}
	K = J
w:
	L = 0
	if K == L {
		r = L
		goto c
	}
	N = aQ
	O = aR
	ar = K
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if as != at {
		goto y
	}
	au = 1
	av = ar + -1
	if av != 0 {
		N = N + au
		O = O + au
		ar = av
		goto x
	}
	r = L
c:
	if r != 0 {
		goto z
	}
	d = I - J
A:
	aS = base.B2i32(d < 0)
	if d < 0 {
		goto B
	}
	aw = b
C:
	ax = 4
	aT = *(*int32)(unsafe.Add(a, uint32(p+ax)))
	aU = *(*int32)(unsafe.Add(a, uint32(c+ax)))
	ay = 8
	P = *(*int32)(unsafe.Add(a, uint32(p+ay)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+ay)))
	if uint32(P) < uint32(Q) {
		goto D
	}
	R = Q
E:
	S = 0
	if R == S {
		s = S
		goto d
	}
	T = aT
	U = aU
	az = R
F:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aA != aB {
		goto G
	}
	aC = 1
	aD = az + -1
	if aD != 0 {
		T = T + aC
		U = U + aC
		az = aD
		goto F
	}
	s = S
d:
	if s != 0 {
		goto H
	}
	e = P - Q
I:
	aV = base.B2i32(e < 0)
	if e < 0 {
		goto J
	}
	f = aw
K:
	aW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if e < 0 {
		goto L
	}
	aE = c
M:
	if d < 0 {
		goto N
	}
	g = aE
O:
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aF = 8
	V = *(*int32)(unsafe.Add(a, uint32(f+aF)))
	W = *(*int32)(unsafe.Add(a, uint32(g+aF)))
	if uint32(V) < uint32(W) {
		goto P
	}
	X = W
Q:
	Y = 0
	if X == Y {
		t = Y
		goto e
	}
	Z = aW
	aa = aX
	aG = X
R:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aH != aI {
		goto S
	}
	aJ = 1
	aK = aG + -1
	if aK != 0 {
		Z = Z + aJ
		aa = aa + aJ
		aG = aK
		goto R
	}
	t = Y
e:
	if d < 0 {
		goto T
	}
	h = q
U:
	aZ = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a2
	if t != 0 {
		goto V
	}
	u = V - W
W:
	aY = base.B2i32(u < 0)
	if u < 0 {
		goto X
	}
	i = g
Y:
	a3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = a6
	if u < 0 {
		goto Z
	}
	j = f
aa:
	a7 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = ba
	if e < 0 {
		goto ab
	}
	k = p
ac:
	bb = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+120)) = be
	return
f:
	x = v
	goto g
i:
	l = ac - ad
	goto a
j:
	D = B
	goto k
m:
	n = ah - ai
	goto b
n:
	o = n
	goto o
p:
	al = 96
	goto q
r:
	am = 64
	goto s
t:
	H = l
	goto u
v:
	K = I
	goto w
y:
	r = as - at
	goto c
z:
	d = r
	goto A
B:
	aw = c
	goto C
D:
	R = P
	goto E
G:
	s = aA - aB
	goto d
H:
	e = s
	goto I
J:
	f = p
	goto K
L:
	aE = b
	goto M
N:
	g = q
	goto O
P:
	X = V
	goto Q
S:
	t = aH - aI
	goto e
T:
	h = b
	goto U
V:
	u = t
	goto W
X:
	i = f
	goto Y
Z:
	j = g
	goto aa
ab:
	k = c
	goto ac
}
func Fn438(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, e, f, o, c, k, p, s, q, t, u, v, w, x, R int32
	var S, g, T, y, U, z, l, n, A, B, r, C, D, E, F, V int32
	var W, h, X, Y, G, H, I, J, K, Z, aa, i, ab, L, N, O int32
	var P, ac, ad, j, ae, af, d int32
	var ag, ah, ai, aj int64
	Q = m.G0
	b = Q - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(c) <= uint32(o) {
		t = o
		goto d
	}
	k = o
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f+k))))
	s = p + -9
	if 23 < uint32(s) {
		goto b
	}
	if int32(1)<<(uint(s)%32)&8388627 == 0 {
		goto b
	}
	q = k + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	if c != q {
		k = q
		goto e
	}
	t = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	u = 1
	v = t + u
	if uint32(c) < uint32(v) {
		goto f
	}
	w = v
g:
	Fn1543(m, b+24, f, c, w)
	a = m.M
	x = b + 36
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto h
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	m.G0 = b + 48
	return
b:
	if p != 93 {
		goto i
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(y)
	d = y
	goto a
f:
	w = c
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	d = u
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	ag = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	goto j
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if U != 0 {
		goto k
	}
	if p != 44 {
		goto l
	}
	z = 1
	l = k + z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	if uint32(c) <= uint32(l) {
		C = l
		goto m
	}
	n = l
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	B = A + -9
	if 23 < uint32(B) {
		goto c
	}
	if int32(1)<<(uint(B)%32)&8388627 == 0 {
		goto c
	}
	r = n + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	if c != r {
		n = r
		goto n
	}
	C = c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 5
	D = C + 1
	if uint32(c) < uint32(D) {
		goto o
	}
	E = D
p:
	Fn1543(m, b, f, c, E)
	a = m.M
	F = b + 36
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if A != 93 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 21
	L = 1
	N = n + L
	if uint32(c) < uint32(N) {
		goto s
	}
	O = N
t:
	Fn1543(m, b+8, f, c, O)
	a = m.M
	P = b + 36
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto u
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 7
	H = 1
	I = k + H
	if uint32(c) < uint32(I) {
		goto v
	}
	J = I
w:
	Fn1543(m, b+16, f, c, J)
	a = m.M
	K = b + 36
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Y)
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(G)
	d = G
	goto a
o:
	E = c
	goto p
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	d = z
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	X = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	ah = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ah
	goto y
v:
	J = c
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	d = H
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ab
	ai = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	goto z
r:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(af)
	d = 0
	goto a
s:
	O = c
	goto t
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	d = L
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	aj = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aj
	goto A
}
func Fn446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, f, x, g, n, y, an, ao, ap, aq, e, z, h, b, o int32
	var A, B, C, D, E, F, G, H, I, J, p, K, L, N, ar, as int32
	var at, au, av, aw, ax, O, P, q, i, r, s, ay, t, Q, j, R int32
	var S, az, k, l, d, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aA, aB, aC, aD, aE, aF, aG, aj, ak, u, v int32
	var al, am int32
	w = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = c << 2
	if 1073741823 < uint32(c) {
		g = w
		goto a
	}
	if 2147483644 < uint32(f) {
		g = w
		goto a
	}
	if f != 0 {
		goto d
	}
	n = 4
	y = 0
e:
	if c == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = ap
	z = an
	h = ao
	b = aq
	o = 0
	A = c
g:
	if z&1 == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	i = h
	r = b
	s = e
j:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(i)+182)))
	if uint32(ay) <= uint32(r) {
		goto k
	}
	k = i
	l = r
	d = s
l:
	if d != 0 {
		goto m
	}
	u = k
	v = l + 1
b:
	*(*int32)(unsafe.Add(a, uint32(n+o<<2))) = k + l<<4
	al = 1
	am = A + -1
	if am != 0 {
		e = 0
		z = al
		h = u
		b = v
		o = o + al
		A = am
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	return
a:
	if g == 0 {
		goto n
	}
	Fn34(m, g, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = Fn1865(m, f)
	a = m.M
	if x != 0 {
		n = x
		y = c
		goto e
	}
	g = 4
	goto a
n:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = 0
	if b == B {
		q = e
		goto c
	}
	C = b & 7
	if C == 0 {
		p = e
		K = b
		goto p
	}
	D = C
	E = e
	F = b
q:
	G = -1
	H = F + G
	I = *(*int32)(unsafe.Add(a, uint32(E)+184))
	J = D + G
	if J != 0 {
		D = J
		E = I
		F = H
		goto q
	}
	p = I
	K = H
p:
	if uint32(b) < 8 {
		q = p
		goto c
	}
	L = p
	N = K
r:
	ar = *(*int32)(unsafe.Add(a, uint32(L)+184))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+184))
	at = *(*int32)(unsafe.Add(a, uint32(as)+184))
	au = *(*int32)(unsafe.Add(a, uint32(at)+184))
	av = *(*int32)(unsafe.Add(a, uint32(au)+184))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+184))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+184))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+184))
	P = N + -8
	if P != 0 {
		L = O
		N = P
		goto r
	}
	q = O
c:
	i = q
	r = B
	s = 0
	goto j
k:
	t = i
	Q = s
s:
	j = *(*int32)(unsafe.Add(a, uint32(t)+176))
	if j == 0 {
		goto o
	}
	R = Q + 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(t)+180)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(j)+182)))
	if uint32(az) <= uint32(S) {
		t = j
		Q = R
		goto s
	}
	k = j
	l = S
	d = R
	goto l
m:
	T = k + l<<2 + 188
	U = d & 7
	if U != 0 {
		goto t
	}
	ad = d
	ae = T
	af = h
u:
	ag = 0
	if uint32(d) < 8 {
		u = af
		v = ag
		goto b
	}
	ah = ad
	ai = ae
v:
	aA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+184))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+184))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+184))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+184))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+184))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+184))
	aj = *(*int32)(unsafe.Add(a, uint32(aG)+184))
	ak = ah + -8
	if ak != 0 {
		ah = ak
		ai = aj + 184
		goto v
	}
	u = aj
	v = ag
	goto b
t:
	V = d
	W = T
	X = U
w:
	Y = -1
	Z = V + Y
	aa = *(*int32)(unsafe.Add(a, uint32(W)))
	ab = aa + 184
	ac = X + Y
	if ac != 0 {
		V = Z
		W = ab
		X = ac
		goto w
	}
	ad = Z
	ae = ab
	af = aa
	goto u
}
func Fn447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, f, x, g, n, y, ap, aq, ar, as, e, z, h, b, o int32
	var A, B, C, D, E, F, G, H, I, J, p, K, L, N, at, au int32
	var av, aw, ax, ay, az, O, P, q, i, r, s, aA, t, Q, j, R int32
	var S, aB, k, l, d, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aC, aD, aE, aF, aG, aH, aI, aj, ak, u, v int32
	var al, am, an, ao int32
	w = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = c << 3
	if 536870911 < uint32(c) {
		g = w
		goto a
	}
	if 2147483644 < uint32(f) {
		g = w
		goto a
	}
	if f != 0 {
		goto d
	}
	n = 4
	y = 0
e:
	if c == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = ar
	z = ap
	h = aq
	b = as
	o = 0
	A = c
g:
	if z&1 == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	i = h
	r = b
	s = e
j:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(i)+358)))
	if uint32(aA) <= uint32(r) {
		goto k
	}
	k = i
	l = r
	d = s
l:
	if d != 0 {
		goto m
	}
	u = k
	v = l + 1
b:
	al = n + o<<3
	am = k + l<<4
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = am + 176
	an = 1
	ao = A + -1
	if ao != 0 {
		e = 0
		z = an
		h = u
		b = v
		o = o + an
		A = ao
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	return
a:
	if g == 0 {
		goto n
	}
	Fn34(m, g, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = Fn1865(m, f)
	a = m.M
	if x != 0 {
		n = x
		y = c
		goto e
	}
	g = 4
	goto a
n:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = 0
	if b == B {
		q = e
		goto c
	}
	C = b & 7
	if C == 0 {
		p = e
		K = b
		goto p
	}
	D = C
	E = e
	F = b
q:
	G = -1
	H = F + G
	I = *(*int32)(unsafe.Add(a, uint32(E)+360))
	J = D + G
	if J != 0 {
		D = J
		E = I
		F = H
		goto q
	}
	p = I
	K = H
p:
	if uint32(b) < 8 {
		q = p
		goto c
	}
	L = p
	N = K
r:
	at = *(*int32)(unsafe.Add(a, uint32(L)+360))
	au = *(*int32)(unsafe.Add(a, uint32(at)+360))
	av = *(*int32)(unsafe.Add(a, uint32(au)+360))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+360))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+360))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+360))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+360))
	O = *(*int32)(unsafe.Add(a, uint32(az)+360))
	P = N + -8
	if P != 0 {
		L = O
		N = P
		goto r
	}
	q = O
c:
	i = q
	r = B
	s = 0
	goto j
k:
	t = i
	Q = s
s:
	j = *(*int32)(unsafe.Add(a, uint32(t)+352))
	if j == 0 {
		goto o
	}
	R = Q + 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(t)+356)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+358)))
	if uint32(aB) <= uint32(S) {
		t = j
		Q = R
		goto s
	}
	k = j
	l = S
	d = R
	goto l
m:
	T = k + l<<2 + 364
	U = d & 7
	if U != 0 {
		goto t
	}
	ad = d
	ae = T
	af = h
u:
	ag = 0
	if uint32(d) < 8 {
		u = af
		v = ag
		goto b
	}
	ah = ad
	ai = ae
v:
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+360))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+360))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+360))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+360))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+360))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+360))
	aj = *(*int32)(unsafe.Add(a, uint32(aI)+360))
	ak = ah + -8
	if ak != 0 {
		ah = ak
		ai = aj + 360
		goto v
	}
	u = aj
	v = ag
	goto b
t:
	V = d
	W = T
	X = U
w:
	Y = -1
	Z = V + Y
	aa = *(*int32)(unsafe.Add(a, uint32(W)))
	ab = aa + 360
	ac = X + Y
	if ac != 0 {
		V = Z
		W = ab
		X = ac
		goto w
	}
	ad = Z
	ae = ab
	af = aa
	goto u
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, b, X int32
	switch l2 + -2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 7:
		goto f
	case 8:
		goto g
	case 10:
		goto h
	}
a:
	b = 7
b:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	return
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if U != 97 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if V != 109 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if W != 101 {
		goto a
	}
	b = 1
	goto b
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P != 100 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Q != 101 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if R != 112 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if S != 116 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if T != 104 {
		goto a
	}
	b = 6
	goto b
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 110 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F != 97 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if G != 109 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if H != 101 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if I != 115 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if J != 112 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if K != 97 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if L != 99 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N != 101 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if O != 115 {
		goto a
	}
	b = 5
	goto b
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s != 105 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if t != 109 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if u != 112 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if v != 111 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w != 114 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if x != 116 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if y != 101 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if z != 100 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A != 70 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if B != 114 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C != 111 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if D != 109 {
		goto a
	}
	b = 4
	goto b
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 113 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 117 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 97 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 108 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n != 105 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 102 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if p != 105 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if q != 101 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 114 {
		goto a
	}
	b = 2
	goto b
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch e + -101 {
	case 0:
		goto j
	default:
		goto a
	case 9:
		goto i
	}
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 105 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d != 100 {
		goto a
	}
	b = 0
	goto b
j:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if f != 120 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if g != 112 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if h != 114 {
		goto a
	}
	b = 3
	goto b
}
func Fn471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, f, i, j, G, k, g, H, I, l, J, n, o, K, p, d int32
	var L, N, q, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, r, s, ad, t, e, ae, af, u, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, b, v, au, w, av, x, aw, ax int32
	var ay, az, y, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, c, z, aS, A, aT, B, aU, aV, aW, aX, C int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj int32
	var bk, bl, D, h, bm, bn, E, bo, bp int64
	F = m.G0
	f = F - 32
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < 0 {
		goto h
	}
	j = 21
i:
	switch j + -1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	}
	G = m.G0
	k = 16
	g = G - k
	m.G0 = g
	Fn628(m, g, l1)
	a = m.M
	H = Fn1556(m, g, f+31, 1087804)
	a = m.M
	m.G0 = g + k
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
a:
	m.G0 = f + 32
	return
o:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn607(m, l0, bi, bj)
	a = m.M
	goto a
n:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn607(m, l0, bg, bh)
	a = m.M
	goto a
m:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch z + -3 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	}
d:
	bc = Fn606(m, c, z, 1085236, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bd)
f:
	goto a
l:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch v + -3 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	}
e:
	aO = Fn606(m, b, v, 1085236, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aP)
g:
	goto a
k:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 7 < uint64(h) {
		goto z
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	goto a
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch l {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	default:
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(l)
	n = 8
	o = f + n
	K = m.G0
	p = 48
	d = K - p
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1085324
	bk = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bl
	D = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(D)%64) | base.I64_extend_i32_u(d+n)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(D)%64) | base.I64_extend_i32_u(d+16)
	L = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	goto a
h:
	j = i ^ -2147483648
	goto i
O:
	aa = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aa)
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ab)
	goto a
N:
	Y = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Y)
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	goto a
M:
	W = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(W)
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	goto a
L:
	U = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(U)
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	goto a
K:
	S = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(S)
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	goto a
J:
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Q)
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	goto a
I:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(O)
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	goto a
H:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	goto a
G:
	as = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(as)
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	goto a
F:
	aq = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aq)
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ar)
	goto a
E:
	ao = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ao)
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	goto a
D:
	am = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(am)
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(an)
	goto a
C:
	ak = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ak)
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
	goto a
B:
	ai = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ai)
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
	goto a
A:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ag)
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ah)
	goto a
z:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	r = 8
	s = f + r
	ad = m.G0
	t = 48
	e = ad - t
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1085324
	bm = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bn
	E = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(E)%64) | base.I64_extend_i32_u(e+r)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(E)%64) | base.I64_extend_i32_u(e+16)
	ae = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	goto a
b:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aR)
	goto g
P:
	aQ = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aQ)
	goto b
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if aM^1869641829|(aN^29810) == 0 {
		goto P
	}
	goto e
y:
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	if bo != 7305804385369681513 {
		goto e
	}
	aL = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aL)
	goto b
R:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aI^1869639017|(aJ^29810) != 0 {
		goto Q
	}
	aK = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aK)
	goto b
v:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if aF^1936617315|(aG^116) != 0 {
		goto e
	}
	aH = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aH)
	goto b
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+3)))
	if aC^1701869940|(aD^1717920869) != 0 {
		goto e
	}
	aE = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aE)
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	y = b + 4
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if az^1970500449|(aA^25965) != 0 {
		goto R
	}
	aB = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aB)
	goto b
u:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	w = b + 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if (au^25956|(av^102))&65535 == 0 {
		x = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(x)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
		goto g
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if (aw^24950|(ax^114))&65535 != 0 {
		goto e
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ay)
	goto b
c:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bf)
	goto f
S:
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(be)
	goto c
T:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if ba^1869641829|(bb^29810) == 0 {
		goto S
	}
	goto d
t:
	bp = *(*int64)(unsafe.Add(a, uint32(c)))
	if bp != 7305804385369681513 {
		goto d
	}
	a9 = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a9)
	goto c
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if a6^1869639017|(a7^29810) != 0 {
		goto T
	}
	a8 = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a8)
	goto c
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if a3^1936617315|(a4^116) != 0 {
		goto d
	}
	a5 = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a5)
	goto c
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+3)))
	if a0^1701869940|(a1^1717920869) != 0 {
		goto d
	}
	a2 = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a2)
	goto c
r:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	C = c + 4
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aX^1970500449|(aY^25965) != 0 {
		goto U
	}
	aZ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aZ)
	goto c
p:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	A = c + 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if (aS^25956|(aT^102))&65535 == 0 {
		B = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(B)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
		goto f
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if (aU^24950|(aV^114))&65535 != 0 {
		goto d
	}
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aW)
	goto c
}
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, b, P int32
	switch l2 + -2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 8:
		goto e
	case 10:
		goto f
	}
a:
	b = 5
b:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	return
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F != 115 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if G != 115 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if H != 117 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if I != 109 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if J != 112 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if K != 116 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if L != 105 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N != 111 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if O != 110 {
		goto a
	}
	b = 2
	goto b
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t != 105 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if u != 109 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if v != 112 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if w != 111 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if x != 114 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if y != 116 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if z != 101 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if A != 100 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if B != 70 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if C != 114 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D != 111 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if E != 109 {
		goto a
	}
	b = 3
	goto b
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch i + -97 {
	case 0:
		goto g
	default:
		goto a
	case 13:
		goto h
	}
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 110 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if f != 97 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if g != 109 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if h != 101 {
		goto a
	}
	b = 1
	goto b
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 105 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d != 100 {
		goto a
	}
	b = 0
	goto b
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 97 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 109 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 101 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n != 115 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 112 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if p != 97 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if q != 99 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 101 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if s != 115 {
		goto a
	}
	b = 4
	goto b
}
func Fn541(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, i, c, d, j, k, z, p, q, r, A, B, e, C, s int32
	var D, E, f, F, l, G, t, u, n, H, v, I, J, g, K, L int32
	var N int32
	var O, P, w, h, x, o, Q int64
	var R float64
	y = m.G0
	b = y - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(c) <= uint32(i) {
		goto d
	}
	d = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	if k != 48 {
		goto e
	}
	if uint32(c) <= uint32(d) {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j+d))))
	if uint32((z+-48)&255) < 10 {
		goto g
	}
f:
	Fn785(m, l0, l1, l2, 0)
	a = m.M
a:
	m.G0 = b + 48
	return
b:
	Fn1561(m, b+32, l1, l2, h)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if L != 1 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1543(m, b+24, H, c, i)
	a = m.M
	v = b + 32
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto i
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32((k+-49)&255) < 9 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 13
	Fn1543(m, b+16, j, c, d)
	a = m.M
	s = b + 32
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto k
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 13
	p = i + 2
	if uint32(c) < uint32(p) {
		goto l
	}
	q = p
m:
	Fn1543(m, b+8, j, c, q)
	a = m.M
	r = b + 32
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = c
	goto m
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	C = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	O = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	goto o
j:
	w = base.I64_extend_i32_u(k+-48) & 255
	if uint32(c) <= uint32(d) {
		o = w
		goto c
	}
	l = d
	h = w
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j+l))))
	t = G + -48
	u = t & 255
	if 10 <= uint32(u) {
		o = h
		goto c
	}
	if uint64(h) < 1844674407370955161 {
		goto q
	}
	if h != 1844674407370955161 {
		goto b
	}
	if 5 < uint32(u) {
		goto b
	}
q:
	n = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = n
	x = h*10 + base.I64_extend_i32_u(t)&255
	if c != n {
		l = n
		h = x
		goto p
	}
	o = x
c:
	Fn785(m, l0, l1, l2, o)
	a = m.M
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	P = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	K = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	Q = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	goto s
h:
	R = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn547(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, d, n, c, e, r, o, s, t, u, v, I, J, f, K int32
	var w, x, y, L, N, g, O, l, j, z, A, p, B, C, D, P int32
	var Q, h, R, q, E, F, G, S, T, i, U, k int32
	var V, W, X, Y int64
	H = m.G0
	b = H - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) <= uint32(n) {
		s = n
		goto b
	}
	e = n
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	switch r + -9 {
	case 0, 1, 4, 23:
		goto f
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto g
	case 35:
		goto h
	default:
	}
	if r == 93 {
		goto i
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 22
	w = e + 1
	if uint32(c) < uint32(w) {
		goto j
	}
	x = w
k:
	Fn1543(m, b, d, c, x)
	a = m.M
	y = b + 36
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto l
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return k
h:
	l = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	if uint32(c) <= uint32(l) {
		q = l
		goto c
	}
	j = l
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	A = z + -9
	if 23 < uint32(A) {
		goto d
	}
	if int32(1)<<(uint(A)%32)&8388627 == 0 {
		goto d
	}
	p = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	if c != p {
		j = p
		goto m
	}
	q = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 22
	E = q + 1
	if uint32(c) < uint32(E) {
		goto n
	}
	F = E
o:
	Fn1543(m, b+16, d, c, F)
	a = m.M
	G = b + 36
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto p
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 1
	k = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	t = s + 1
	if uint32(c) < uint32(t) {
		goto q
	}
	u = t
r:
	Fn1543(m, b+8, d, c, u)
	a = m.M
	v = b + 36
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto s
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	s = c
	goto b
f:
	o = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	if c != o {
		e = o
		goto e
	}
	goto t
q:
	u = c
	goto r
u:
	k = f
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	K = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	V = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	goto u
j:
	x = c
	goto k
v:
	k = g
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	O = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	W = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g))) = W
	goto v
d:
	if z != 93 {
		q = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 21
	B = j + 1
	if uint32(c) < uint32(B) {
		goto w
	}
	C = B
x:
	Fn1543(m, b+24, d, c, C)
	a = m.M
	D = b + 36
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto y
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	C = c
	goto x
z:
	k = h
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	R = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	X = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(h))) = X
	goto z
n:
	F = c
	goto o
A:
	k = i
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	U = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	Y = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(i))) = Y
	goto A
}
func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, b, aR, E, aS, aT, Z, aU, j, aV, c, aW, aX, aa, aY, ab int32
	var aZ, ac, a0, a1, s, a2, a3, ad, a4, ae, a5, k, a6, d, a7, a8 int32
	var af, a9, ag, ba, ah, bb, bc, t, l, ai, bd, n, be, e, bf, bg int32
	var aj, bh, ak, bi, al, bj, bk, u, am, bl, o, bm, f, bn, bo, an int32
	var bp, ao, bq, ap, br, bs, v, bt, bu, aq, ar, F, bv, bw, as, bx int32
	var p, by, g, bz, bA, at, bB, au, bC, av, bD, bE, aw, ax, w, ay int32
	var bF, q, bG, h, bH, bI, az, bJ, aA, bK, aB, bL, bM, x, aC, aD int32
	var r, bN, i int32
	var aE, bO, y, N, G, aF, O, bP, bQ, bR, aG, bS, z, P, H, aH int64
	var Q, bT, bU, bV, aI, bW, A, R, I, aJ, S, bX, bY, bZ, aK, b0 int64
	var B, T, J, aL, U, b1, b2, b3, aM, b4, C, V, K, aN, W, b5 int64
	var b6, b7, aO, b8, D, X, L, aP, Y, b9, ca, cb, cc int64
	_, _, _, _, _, _ = aW, a7, bf, bn, bz, bH
	aQ = m.G0
	b = aQ - 32
	m.G0 = b
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aR != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aS == 1 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	Z = 16
	aU = m.G0
	j = aU - Z
	m.G0 = j
	aV = *(*int32)(unsafe.Add(a, uint32(b+Z)))
	c = *(*int32)(unsafe.Add(a, uint32(aV)))
	aE = *(*int64)(unsafe.Add(a, _consts[7]))
	if aE != 0 {
		O = aE
		goto e
	}
	bO = *(*int64)(unsafe.Add(a, _consts[8]))
	y = bO
f:
	if y == -1 {
		goto g
	}
	aW = 0
	N = y + 1
	G = *(*int64)(unsafe.Add(a, _consts[8]))
	aX = base.B2i32(G == y)
	if G == y {
		goto h
	}
	aF = G
i:
	*(*int64)(unsafe.Add(a, _consts[8])) = aF
	if aX == 0 {
		y = G
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = N
	O = N
e:
	bP = *(*int64)(unsafe.Add(a, uint32(c)))
	if O == bP {
		goto j
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(aa)
	if aa != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = O
l:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	Fn1703(m, b+8, j+8, 1088081, 1)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	if ac != 0 {
		goto m
	}
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
m:
	m.G0 = j + 16
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a1 == 255 {
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b+16)))
	s = Fn1864(m, 20)
	a = m.M
	if s != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	aC = b + 16
	aD = 0
	r = Fn1864(m, 20)
	a = m.M
	if r != 0 {
		goto o
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = Fn449(m, a3, 1085027, 12)
	a = m.M
	if ad != 0 {
		i = ad
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	ae = 16
	a5 = m.G0
	k = a5 - ae
	m.G0 = k
	a6 = *(*int32)(unsafe.Add(a, uint32(b+ae)))
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	aG = *(*int64)(unsafe.Add(a, _consts[7]))
	if aG != 0 {
		Q = aG
		goto p
	}
	bS = *(*int64)(unsafe.Add(a, _consts[8]))
	z = bS
q:
	if z == -1 {
		goto r
	}
	a7 = 0
	P = z + 1
	H = *(*int64)(unsafe.Add(a, _consts[8]))
	a8 = base.B2i32(H == z)
	if H == z {
		goto s
	}
	aH = H
t:
	*(*int64)(unsafe.Add(a, _consts[8])) = aH
	if a8 == 0 {
		z = H
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = P
	Q = P
p:
	bT = *(*int64)(unsafe.Add(a, uint32(d)))
	if Q == bT {
		goto u
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(af)
	if af != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
w:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	Fn1703(m, b+8, k+8, 1088096, 1)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	if ah != 0 {
		goto x
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
x:
	m.G0 = k + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bc == 255 {
		goto y
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b+16)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1598(m, 0, j+15, 1063164, 1126710, 65, 1126744)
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
	aF = N
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab + 1
	goto l
B:
	i = s
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto B
C:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1598(m, 0, k+15, 1063164, 1126710, 65, 1126744)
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
	aH = P
	goto t
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag + 1
	goto w
y:
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ai = 16
	bd = m.G0
	n = bd - ai
	m.G0 = n
	be = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	aI = *(*int64)(unsafe.Add(a, _consts[7]))
	if aI != 0 {
		S = aI
		goto D
	}
	bW = *(*int64)(unsafe.Add(a, _consts[8]))
	A = bW
E:
	if A == -1 {
		goto F
	}
	bf = 0
	R = A + 1
	I = *(*int64)(unsafe.Add(a, _consts[8]))
	bg = base.B2i32(I == A)
	if I == A {
		goto G
	}
	aJ = I
H:
	*(*int64)(unsafe.Add(a, _consts[8])) = aJ
	if bg == 0 {
		A = I
		goto E
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = R
	S = R
D:
	bX = *(*int64)(unsafe.Add(a, uint32(e)))
	if S == bX {
		goto I
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(aj)
	if aj != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = S
K:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b+8, n+8, 1088079, 1)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	if al != 0 {
		goto L
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
L:
	m.G0 = n + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bk == 255 {
		goto M
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b+16)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto N
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	i = t
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto O
P:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aJ = R
	goto H
I:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ak == -1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak + 1
	goto K
M:
	if l2 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	am = 16
	bl = m.G0
	o = bl - am
	m.G0 = o
	bm = *(*int32)(unsafe.Add(a, uint32(b+am)))
	f = *(*int32)(unsafe.Add(a, uint32(bm)))
	aK = *(*int64)(unsafe.Add(a, _consts[7]))
	if aK != 0 {
		U = aK
		goto R
	}
	b0 = *(*int64)(unsafe.Add(a, _consts[8]))
	B = b0
S:
	if B == -1 {
		goto T
	}
	bn = 0
	T = B + 1
	J = *(*int64)(unsafe.Add(a, _consts[8]))
	bo = base.B2i32(J == B)
	if J == B {
		goto U
	}
	aL = J
V:
	*(*int64)(unsafe.Add(a, _consts[8])) = aL
	if bo == 0 {
		B = J
		goto S
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = T
	U = T
R:
	b1 = *(*int64)(unsafe.Add(a, uint32(f)))
	if U == b1 {
		goto W
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(an)
	if an != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = U
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b+8, o+8, 1088097, 1)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	if ap != 0 {
		goto Z
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(br)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
Z:
	m.G0 = o + 16
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bs == 255 {
		goto aa
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto ab
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	i = u
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto ac
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aq = Fn449(m, l, bt, bu)
	a = m.M
	if aq != 0 {
		i = aq
		goto a
	}
	if l2 == 1 {
		goto c
	}
	ar = l2*12 + -12
	F = l1 + 16
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	as = 16
	bx = m.G0
	p = bx - as
	m.G0 = p
	by = *(*int32)(unsafe.Add(a, uint32(b+as)))
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	aM = *(*int64)(unsafe.Add(a, _consts[7]))
	if aM != 0 {
		W = aM
		goto ae
	}
	b4 = *(*int64)(unsafe.Add(a, _consts[8]))
	C = b4
af:
	if C == -1 {
		goto ag
	}
	bz = 0
	V = C + 1
	K = *(*int64)(unsafe.Add(a, _consts[8]))
	bA = base.B2i32(K == C)
	if K == C {
		goto ah
	}
	aN = K
ai:
	*(*int64)(unsafe.Add(a, _consts[8])) = aN
	if bA == 0 {
		C = K
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = V
	W = V
ae:
	b5 = *(*int64)(unsafe.Add(a, uint32(g)))
	if W == b5 {
		goto aj
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(at)
	if at != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = W
al:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b+8, p+8, 1088081, 1)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = av
	if av != 0 {
		goto am
	}
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
am:
	m.G0 = p + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bE != 255 {
		goto an
	}
	aw = Fn449(m, l, bw, bv)
	a = m.M
	if aw != 0 {
		i = aw
		goto a
	}
	ax = ar + -12
	if ax == 0 {
		goto c
	}
	ar = ax
	F = F + 12
	goto ad
ao:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aL = T
	goto V
W:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ao == -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ao + 1
	goto Y
aa:
	i = 0
	goto a
ap:
	i = v
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ay = 16
	bF = m.G0
	q = bF - ay
	m.G0 = q
	bG = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	aO = *(*int64)(unsafe.Add(a, _consts[7]))
	if aO != 0 {
		Y = aO
		goto aq
	}
	b8 = *(*int64)(unsafe.Add(a, _consts[8]))
	D = b8
ar:
	if D == -1 {
		goto as
	}
	bH = 0
	X = D + 1
	L = *(*int64)(unsafe.Add(a, _consts[8]))
	bI = base.B2i32(L == D)
	if L == D {
		goto at
	}
	aP = L
au:
	*(*int64)(unsafe.Add(a, _consts[8])) = aP
	if bI == 0 {
		D = L
		goto ar
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = X
	Y = X
aq:
	b9 = *(*int64)(unsafe.Add(a, uint32(h)))
	if Y == b9 {
		goto av
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(az)
	if az != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
ax:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	Fn1703(m, b+8, q+8, 1088097, 1)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aB
	if aB != 0 {
		goto ay
	}
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
ay:
	m.G0 = q + 16
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bM != 255 {
		goto az
	}
	i = 0
	goto a
an:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	w = Fn1864(m, 20)
	a = m.M
	if w != 0 {
		goto aA
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aN = V
	goto ai
aj:
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if au == -1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = au + 1
	goto al
aC:
	i = w
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto aC
aD:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aP = X
	goto au
av:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aA == -1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aA + 1
	goto ax
az:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b+16)))
	x = Fn1864(m, 20)
	a = m.M
	if x != 0 {
		goto aE
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	i = x
	goto a
aE:
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto aF
aG:
	i = r
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aD
	bN = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bN
	cc = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(r))) = cc
	goto aG
}
func Fn615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, N, q, c, d, b, i, r, O, P, Q, R, f, S, s, t int32
	var u, j, k, l, n, v, w, T, g, U, V, W, X, Y, x, Z int32
	var aa, ab, y, ac, z, o, ad, A, p, ae, B, C, D, E, F, G int32
	var H, h, I, J, K int32
	var L int64
	e = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch N {
	default:
	case 1:
		goto c
	case 2:
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l1
	u = l1 + 12
	j = R
e:
	D = t
	E = e
	F = u
	G = 0
	H = j
	h = j
	I = e
	J = e
	K = e
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)+264))
	V = *(*int32)(unsafe.Add(a, uint32(c)+268))
	W = *(*int32)(unsafe.Add(a, uint32(d)+264))
	X = *(*int32)(unsafe.Add(a, uint32(d)+268))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	x = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	A = ad + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if A == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	B = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	if B == 0 {
		goto a
	}
	C = V - U + (X - W)
	D = p
	E = g + C
	F = c
	G = d
	H = b
	h = aa
	I = o
	J = C
	K = Z
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+264))
	n = 2
	v = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if v == l {
		goto h
	}
	w = k + l<<(uint(n)%32) + v<<(uint(n)%32) + (l^-1)<<(uint(n)%32) + 8
i:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	g = T
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+268))
	s = *(*int32)(unsafe.Add(a, uint32(f)+264))
	t = f
	u = f + s<<2 + 8
	j = S - s
	goto e
d:
	q = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch i - base.B2i32(i != q) {
	default:
	case 1:
		goto j
	case 2:
		g = q
		goto b
	}
	if i&1 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Q
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(r)+268))
	P = *(*int32)(unsafe.Add(a, uint32(r)+264))
	g = O - P
	goto b
h:
	w = 1092152
	goto i
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, f, d, aa, g, b, h, e, u, i, v, l, n, j, w, c int32
	var k int32
	var ab, o, ac, p, ad, x, ae, q, af, ag, y, z, A, ah, B, C int64
	var D, E, F, G, ai, aj, ak, al, r, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, am, s, an, t, ao, Y int64
	_ = aa
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Z + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f != 0 {
		goto a
	}
	e = 0
b:
	u = l2 - e
	i = u & 7
	v = u & -8
	if uint32(v) <= uint32(e) {
		j = e
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = e
	r = aj
	H = ai
	I = ak
	J = al
d:
	K = *(*int64)(unsafe.Add(a, uint32(l1+l)))
	L = K ^ I
	N = L + H
	O = J + r
	P = O ^ base.I64_rotl(r, int64(13))
	Q = N + P
	R = Q ^ base.I64_rotl(P, int64(17))
	S = N ^ base.I64_rotl(L, int64(16))
	T = 32
	U = S + base.I64_rotl(O, T)
	V = base.I64_rotl(S, int64(21)) ^ U
	W = base.I64_rotl(Q, T)
	X = U ^ K
	n = l + 8
	if uint32(n) < uint32(v) {
		l = n
		r = R
		H = W
		I = V
		J = X
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	j = n
c:
	w = 4
	if uint32(w) <= uint32(i) {
		goto e
	}
	c = 0
	s = 0
f:
	if uint32(i) <= uint32(c|1) {
		k = c
		t = s
		goto g
	}
	an = int64(*(*uint16)(unsafe.Add(a, uint32(l1+j+c))))
	k = c | 2
	t = an<<(uint(base.I64_extend_i32_u(c<<3))%64) | s
g:
	if uint32(i) <= uint32(k) {
		Y = t
		goto h
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(l1+(k+j)))))
	Y = ao<<(uint(base.I64_extend_i32_u(k<<3))%64) | t
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	return
a:
	d = 8 - f
	aa = base.B2i32(uint32(l2) < uint32(d))
	if uint32(l2) < uint32(d) {
		goto i
	}
	g = d
j:
	if 4 <= uint32(g) {
		goto k
	}
	b = 0
	o = 0
l:
	if uint32(g) <= uint32(b|1) {
		h = b
		p = o
		goto m
	}
	ac = int64(*(*uint16)(unsafe.Add(a, uint32(l1+b))))
	h = b | 2
	p = ac<<(uint(base.I64_extend_i32_u(b<<3))%64) | o
m:
	if uint32(g) <= uint32(h) {
		x = p
		goto n
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	x = ad<<(uint(base.I64_extend_i32_u(h<<3))%64) | p
n:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = ae | x<<(uint(base.I64_extend_i32_u(f<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q
	if uint32(l2) < uint32(d) {
		goto o
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	y = ag ^ q
	z = af + y
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	B = A + ah
	C = base.I64_rotl(A, int64(13)) ^ B
	D = z + C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D ^ base.I64_rotl(C, int64(17))
	E = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(D, E)
	F = z ^ base.I64_rotl(y, int64(16))
	G = F + base.I64_rotl(B, E)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(F, int64(21)) ^ G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G ^ q
	e = d
	goto b
k:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b = 4
	o = ab
	goto l
i:
	g = l2
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f + l2
	return
e:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l1+j))))
	c = w
	s = am
	goto f
}
func Fn683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, c, j, p, I, J, q, r, i, K, b, L, N, O, s, t int32
	var f, P, Q, u, R, S, T, U, g, V, v, W, d, w, k, x int32
	var X, Y, y, z, Z, A, aa, B, ab, ac, l, ad, ae, C, D, h int32
	var n, af, ag, o, e, ah, E, F int32
	var G, ai, aj int64
	H = m.G0
	c = H - 32
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	p = j & 3
	switch p + -1 {
	default:
	case 1, 2:
		goto c
	}
	q = int32(uint32(j) >> 2)
	r = l1 + 25
d:
	Fn684(m, c+16, r, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1093860
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.T0[K].(func(*base.Module, int32, int32, int32))(m, c+8, l2, l1)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 1 {
		e = 0
		goto a
	}
	switch p + -1 {
	default:
	case 1, 2:
		goto e
	}
	s = int32(uint32(j) >> 2)
	t = l1 + 25
f:
	f = 1
	if s != 4 {
		e = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if P != 1852139636 {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != 6 {
		e = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(u+4))))
	if R^894717521|(S^13105) != 0 {
		e = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if T != 0 {
		e = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if U == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch V {
	default:
		h = 16
	case 1, 2:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	}
b:
	aj = *(*int64)(unsafe.Add(a, uint32(g+h)))
	n = Fn1865(m, 8)
	a = m.M
	if n == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = aj
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if af != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, ag)
		a = m.M
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	e = o
a:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	E = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto l
	}
	Fn367(m, c+24)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = c + 32
	return
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	q = I
	r = J
	goto d
k:
	F = 8
	Fn1632(m, F, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = N
	t = O
	goto f
j:
	h = 24
	goto b
h:
	h = 8
	goto b
i:
	w = 32
	k = g + 4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch x&3 + -1 {
	default:
	case 1, 2:
		goto m
	}
	y = int32(uint32(x) >> 2)
	z = g + 5
n:
	if y != 4 {
		A = 0
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = base.B2i32(Z == 1852139636)
o:
	if A == 0 {
		h = w
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(aa) < 2 {
		h = w
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B)+40)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[9]))))
	ai = *(*int64)(unsafe.Add(a, uint32(B+ac)))
	l = Fn1864(m, 8)
	a = m.M
	if l == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = ai
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1867(m, ae)
	a = m.M
q:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	e = f
	goto a
g:
	v = 0
	W = m.G0
	d = W - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	G = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = G | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1088600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = X
	z = Y
	goto n
p:
	D = 8
	Fn34(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, d, i, f, j, k, l, n, g, o, p, q, r, s, t, u int32
	var v, b, e, w, c, x int32
	var y, z, A, B, C, D int64
	h = m.G0
	d = h - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	switch l2 + -2 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
	case 7:
		goto i
	case 10:
		goto j
	}
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(d)
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1049815
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1097048
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = Fn1865(m, 12)
	a = m.M
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1093860
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = d + 16
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if u^1701869669|(v^29795) != 0 {
		goto b
	}
	b = 78
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 1852139636 {
		goto l
	}
	b = 76
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if q^1332047471|(r^102) != 0 {
		goto b
	}
	b = 75
	goto a
j:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if base.B2i32(C^8241963799409877357|(D^1953390953) == 0) == 0 {
		goto b
	}
	b = 74
	goto a
m:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if (o^29801|(p^101))&65535 != 0 {
		goto b
	}
	b = 73
	goto a
i:
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = l1 + 8
	z = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(y^7944752642447926113|(z^121) == 0) == 0 {
		goto n
	}
	b = 71
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if l^1819307369|(n^1936025964) != 0 {
		goto b
	}
	b = 70
	goto a
c:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if k != 29295 {
		goto b
	}
	b = 69
	goto a
d:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	f = l1 + 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if (i^28257|(j^100))&65535 != 0 {
		goto m
	}
	b = 68
	goto a
n:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(A^7800637454372070241|(B^108) == 0) == 0 {
		goto b
	}
	b = 72
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 1936745842 {
		goto b
	}
	b = 77
	goto a
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, aa, b, C, ab, ac, ad, d, i, e, ae, af, D, j, k, E int32
	var F, f, g, G, H, ag, c, l, I, n, J, ah, K, o, p, ai int32
	var aj, ak, al, am, an, q, L, N, h, ao, ap, r, s, O, P, Q int32
	var R, t, u, v, aq, S, ar, as, at, au, T, U, w, V, W, x int32
	var X, y, av, Y, Z, z, A int32
	var aw, ax int64
	B = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C + ab<<3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	Fn687(m, b+24, b+36)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ac != 1 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn1865(m, 16)
	a = m.M
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	i = 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aw = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn687(m, b+16, b+64)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae != e {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = 4
	j = 1
	k = D
	E = d
	F = af
	f = D
j:
	if j != f {
		q = E
		L = f
		goto c
	}
	g = b + 52
	G = 1
	H = 4
	ag = m.G0
	c = ag - 16
	m.G0 = c
	l = G + f
	if uint32(G) <= uint32(l) {
		goto k
	}
	I = 0
	Fn27(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = b + 80
	return
d:
	W = T
	x = w
l:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if X&7 != 0 {
		goto e
	}
	y = X + -8
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	if Y != 0 {
		goto e
	}
	Fn244(m, b+64)
	a = m.M
e:
	Z = W + -1
	if Z != 0 {
		W = Z
		x = x + 4
		goto l
	}
	if U != 0 {
		Fn1868(m, w)
		a = m.M
	}
	z = 1
	A = V
	goto a
h:
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	as = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.T0[as].(func(*base.Module, int32, int32, int32, int32))(m, b, aq+(ar+-1)&-8+8, l2, b+68)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	z = au
	A = at
	goto a
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R != 0 {
		T = e
		U = i
		w = d
		V = R
		goto d
	}
	t = e
	u = i
	v = d
	goto b
f:
	z = 1
	A = Q
	goto a
m:
	if s != -1 {
		t = h
		u = s
		v = r
		goto b
	}
	Q = r
	goto f
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P != 0 {
		Q = P
		goto f
	}
	t = 0
	u = B
	v = 4
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O == 0 {
		goto m
	}
	T = h
	U = s
	w = r
	V = O
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(q+k))) = F
	N = 1
	h = j + N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	Fn687(m, b+8, b+64)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap&N != 0 {
		j = h
		k = k + 4
		E = q
		F = ao
		f = L
		goto j
	}
	goto n
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = an
	L = am
	goto c
k:
	n = 4
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = J << 1
	if uint32(l) < uint32(K) {
		goto p
	}
	o = l
q:
	if uint32(o) < uint32(n) {
		goto r
	}
	p = o
s:
	Fn433(m, c+n, J, ah, p, H, H)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai != 1 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = K
	goto q
r:
	p = n
	goto s
t:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	m.G0 = c + 16
	goto o
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, f, n, E, b, F, G, c, H, h, o, I, s, J, K, i int32
	var t, L, p, u, N, v, O, P, w, Q, j, x, R, S, T, y int32
	var U, z, V, W, g, X, d, Y, Z, l, A, aa, e int32
	var q, ab, ac, B, ad, k, r, ae, C int64
	D = m.G0
	f = D - 16
	m.G0 = f
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	if q == -1 {
		goto e
	}
	if 1 < uint64(q) {
		goto f
	}
	n = 0
g:
	switch n {
	case 0:
		goto h
	case 1, 4:
		goto i
	case 2:
		goto j
	case 3:
		goto b
	default:
	}
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1095788
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1095836
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn1631(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn690(m, l3, k, l0+h)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	if r != -1 {
		goto k
	}
	s = 8
l:
	ae = *(*int64)(unsafe.Add(a, uint32(l0+s)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	Fn691(m, f+4, ae, J, K)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 2147483647 <= uint32(t) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t + 1
	L = *(*int32)(unsafe.Add(a, uint32(i)+72))
	p = Fn265(m, L, f+4)
	a = m.M
	if p == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	v = N + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	w = 3
	if P&w != w {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = Q ^ 3
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x + -1
	if x != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R != 0 {
		S = *(*int32)(unsafe.Add(a, uint32(j+4)))
		Fn1868(m, S)
		a = m.M
	}
	Fn1868(m, j)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T + -1
	if uint32(l2) < 2 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	z = U + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = Fn1865(m, 20)
	a = m.M
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	m.G0 = f + 16
	return g
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	k = ad
	h = 100
	goto a
b:
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1095852
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1095888
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	switch n + -1 {
	default:
		k = B
		h = 52
		goto a
	case 1:
		goto q
	case 2:
		goto b
	}
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	k = ac
	h = 16
	goto a
j:
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	k = ab
	h = 92
	goto a
f:
	n = base.I32_wrap_i64(q) + -1
	goto g
q:
	k = B
	h = 92
	goto a
p:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	A = 1
	aa = m.G0
	e = aa - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	C = base.I64_extend_i32_u(A) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = C | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = C | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1088860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Z = m.G0
	l = Z - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(l+15)
	Fn92(m, 1050220, l, 1094436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = m.G0
	d = X - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 95
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095788
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095836
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if 1 < uint64(r) {
		goto s
	}
	o = 0
t:
	if 5 <= uint32(o) {
		goto r
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[10]))))
	s = I
	goto l
s:
	o = base.I32_wrap_i64(r) + -1
	goto t
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn80(m, 1070412, 43, 1094452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, i, c, y, r, d, J, b, z, e, K, j, s, f, L, k int32
	var t, l, N, n, o, u, A, B, O, C, P, v, w, Q, D, R int32
	var E, S, p, g, T, F, x, U, G, h, V, W, X, Y, Z, aa int32
	var ab, H, ac, q int32
	I = m.G0
	i = I - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2147483647 <= uint32(y) {
		goto g
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + r
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != r {
		goto h
	}
	b = Fn1864(m, 36)
	a = m.M
	if b == 0 {
		goto i
	}
	z = 1
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		s = z
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = Fn1864(m, e)
	a = m.M
	if j == 0 {
		goto j
	}
	if e == 0 {
		s = j
		goto b
	}
	base.MemoryCopy(m, j, K, e)
	s = j
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 0 {
		t = z
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn1864(m, f)
	a = m.M
	if k == 0 {
		goto k
	}
	if f == 0 {
		t = k
		goto c
	}
	base.MemoryCopy(m, k, L, f)
	t = k
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if l != 0 {
		goto l
	}
	u = 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	v = b
	w = r
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + D
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	E = R + D
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto m
	}
	S = m.G0
	p = S - 16
	m.G0 = p
	g = *(*int32)(unsafe.Add(a, uint32(i+12)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if T != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if F&7 != 0 {
		goto a
	}
	x = F + -8
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	G = U + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = G
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	if G != 0 {
		goto a
	}
	Fn244(m, p+12)
	a = m.M
a:
	if g == -1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	if H != 0 {
		goto f
	}
	Fn1867(m, g)
	a = m.M
f:
	m.G0 = p + 16
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = i + 16
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = m.G0
	q = ac - 16
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(q+15)
	Fn92(m, 1050220, q, 1088764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = 0
	if d&7 != 0 {
		v = d
		w = A
		goto e
	}
	B = d + -8
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	C = O + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = P
	w = A
	goto e
p:
	Fn27(m, 8, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn27(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(d)+28))
	n = l << 3
	o = Fn1864(m, n)
	a = m.M
	if o == 0 {
		goto p
	}
	if n == 0 {
		u = o
		goto d
	}
	base.MemoryCopy(m, o, N, n)
	u = o
	goto d
n:
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1867(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn1867(m, Y)
	a = m.M
r:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Z == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Fn1867(m, aa)
	a = m.M
s:
	Fn1867(m, h)
	a = m.M
	goto a
}
func Fn733(m *base.Module, l0 int32) {
	a := m.M
	var at, b, au, K, l, av, L, aw, h, ax, n, N, ay, e, O, P int32
	var Q, R, u, S, az, o, T, v, w, x, aA, aB, U, aC, aD, y int32
	var V, W, X, aE, i, z, Y, c, aF, f, aG, aH, Z, aI, aJ, aa int32
	var A, aK, ab, aL, ac, aM, aN, j, aO, p, ad, aP, g, ae, af, ag int32
	var ah, B, ai, aQ, q, aj, C, D, E, aR, aS, ak, aT, aU, F, al int32
	var am, an, aV, k, aW, aX, ao, aY, G, ap, d, aZ, H, a0, aq, I int32
	var a1, ar, a2, J, as, a3, r, a4, s, a5, t int32
	at = m.G0
	b = at - 32
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = Fn1865(m, 56)
	a = m.M
	if l == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)+776))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 8
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = L
j:
	if h == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h == ax {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 16
	X = h
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + -1
	i = X
a:
	if i == 0 {
		goto m
	}
	z = i
n:
	Y = Fn265(m, aw, z)
	a = m.M
	if Y == 0 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aG != 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4294967295
	Z = c + 16
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aJ == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa&7 != 0 {
		goto b
	}
	A = aa + -8
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if ab != 0 {
		goto b
	}
	Fn244(m, b+28)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL + ac
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM + ac
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = aN
r:
	if j == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == aO {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16
	an = j
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + -1
	k = an
c:
	if k != 0 {
		z = k
		goto n
	}
m:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if aW != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn1868(m, aX)
		a = m.M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ao == 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = aY
	ap = ao << 2
v:
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	H = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 == H {
		J = H
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aq&7 != 0 {
		J = H
		goto f
	}
	I = aq + -8
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	ar = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if ar != 0 {
		goto x
	}
	Fn244(m, b)
	a = m.M
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = a2 + 1
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	as = ap + -4
	if as != 0 {
		G = G + 4
		ap = as
		goto v
	}
u:
	m.G0 = b + 32
	return
w:
	a5 = m.G0
	t = a5 - 16
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(t+15)
	Fn92(m, 1050220, t, 1092428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a4 = m.G0
	s = a4 - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(s+15)
	Fn92(m, 1050220, s, 1092396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a3 = m.G0
	r = a3 - 16
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(r+15)
	Fn92(m, 1050220, r, 1092412)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N == n {
		i = n
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = N
	O = ay
g:
	P = e << 3
	Q = O + P
	R = Q + -4
	u = *(*int32)(unsafe.Add(a, uint32(R)))
	if u == 0 {
		goto y
	}
	S = base.I32_ctz(u)
	*(*int32)(unsafe.Add(a, uint32(R))) = u & base.I32_rotl(int32(-2), S)
	az = *(*int32)(unsafe.Add(a, uint32(Q+-8)))
	o = az + S*24
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if T == 2 {
		goto z
	}
	switch T {
	default:
	case 1:
		goto A
	}
	X = o + 8
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto d
z:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(U)+776))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != aD {
		goto B
	}
	Fn404(m, b)
	a = m.M
B:
	y = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = V + P
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(W))) = U + 8
	if y == 0 {
		i = n
		goto a
	}
	e = y
	O = V
	goto g
A:
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	aA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x + aB<<4
	h = x
	goto j
y:
	v = e + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if v == 0 {
		i = n
		goto a
	}
	e = v
	goto g
e:
	p = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad == p {
		k = p
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = ad
	ae = aP
h:
	af = g << 3
	ag = ae + af
	ah = ag + -4
	B = *(*int32)(unsafe.Add(a, uint32(ah)))
	if B == 0 {
		goto C
	}
	ai = base.I32_ctz(B)
	*(*int32)(unsafe.Add(a, uint32(ah))) = B & base.I32_rotl(int32(-2), ai)
	aQ = *(*int32)(unsafe.Add(a, uint32(ag+-8)))
	q = aQ + ai*24
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if aj == 2 {
		goto D
	}
	switch aj {
	default:
	case 1:
		goto E
	}
	an = q + 8
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto e
D:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)+776))
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != aU {
		goto F
	}
	Fn404(m, b)
	a = m.M
F:
	F = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = al + af
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(am))) = ak + 8
	if F == 0 {
		k = p
		goto c
	}
	g = F
	ae = al
	goto h
E:
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	aR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E + aS<<4
	j = E
	goto r
C:
	C = g + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	if C == 0 {
		k = p
		goto c
	}
	g = C
	goto h
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, l, ad, y, c, b, z, d, A, B, n, C, f, o, D, E int32
	var ae, p, F, G, af, H, ag, q, ah, r, ai, s, g, I, J, aj int32
	var K, h, L, N, ak, O, al, t, P, am, Q, u, R, v, an, S int32
	var ao, e, T, ap, aq, i, j, U, V, W int32
	var ar, as, X, Y, w, Z, aa, k, ab, x, at, au int64
	ac = m.G0
	l = ac - 16
	m.G0 = l
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	X = Fn299(m, ar, as, l2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad != 0 {
		goto c
	}
	y = 1
	Fn298(m, l+8, l1, y, l1+16, y)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = int64(uint64(X) >> 25)
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 0
	d = c & base.I32_wrap_i64(X)
	A = z
	B = z
	n = 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(b+d)))
	Z = w ^ Y&127*72340172838076673
	aa = (Z ^ -1) & (Z + -72340172838076673) & -9187201950435737472
	if aa == 0 {
		goto e
	}
	k = aa
f:
	C = 3
	f = b + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(k)))>>(uint(C)%32))+d)&c)*20
	o = f + -20
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	E = D & C
	switch E + -1 {
	default:
	case 1, 2:
		goto g
	}
	p = int32(uint32(D) >> 2)
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	G = F & 3
	switch G + -1 {
	default:
	case 1, 2:
		goto i
	}
	H = int32(uint32(F) >> 2)
j:
	if p == H {
		goto k
	}
	s = 0
b:
	if s != 0 {
		goto l
	}
	ab = (k + -1) & k
	if base.B2i32(ab == 0) == 0 {
		k = ab
		goto f
	}
e:
	x = w & -9187201950435737472
	if A == 1 {
		g = n
		goto m
	}
	if x == 0 {
		goto n
	}
	g = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(x)))>>3) + d) & c
m:
	if x&(w<<1) != 0 {
		goto o
	}
	U = 1
	V = g
p:
	W = B + 8
	d = (W + d) & c
	A = U
	B = W
	n = V
	goto d
n:
	U = 0
	V = n
	goto p
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = l + 16
	return
l:
	Q = f + -4
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l4
	R = f + -8
	v = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = l3
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	S = 3
	if an&S != S {
		i = v
		j = u
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = ao ^ 3
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T + -1
	if T != 0 {
		i = v
		j = u
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
		Fn1868(m, aq)
		a = m.M
	}
	Fn1868(m, e)
	a = m.M
	i = v
	j = u
	goto a
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = ae
	goto h
i:
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	H = af
	goto j
k:
	switch E + -1 {
	default:
	case 1, 2:
		goto q
	}
	q = l2 + 1
r:
	switch G + -1 {
	default:
	case 1, 2:
		goto s
	}
	r = f + -19
t:
	if q != r {
		goto u
	}
	s = 1
	goto b
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = ag
	goto r
s:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r = ah
	goto t
u:
	ai = Fn1848(m, q, r, p)
	a = m.M
	s = base.B2i32(ai == 0)
	goto b
o:
	I = int32(*(*int8)(unsafe.Add(a, uint32(b+g))))
	if I < 0 {
		K = I
		h = g
		goto v
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	J = int32(uint32(base.I32_wrap_i64(base.I64_ctz(at&-9187201950435737472))) >> 3)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+J))))
	K = aj
	h = J
v:
	L = base.I32_wrap_i64(Y) & 127
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(L)
	N = -8
	*(*uint8)(unsafe.Add(a, uint32(b+(h+N)&c+8))) = uint8(L)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak - K&O
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = al + O
	t = b + (0-h)*20
	*(*int32)(unsafe.Add(a, uint32(t+N))) = l3
	*(*int32)(unsafe.Add(a, uint32(t+-4))) = l4
	P = t + -20
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = am
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(P))) = au
	i = 2
	j = b
	goto a
}
func Fn738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, l, H, v, n, d, I, J, w, al, am, x, K, y, i int32
	var z, A, B, L, N, O, o, P, Q, C, R, S, T, g, U, p int32
	var c, an, ao, V, D, ap, j, q, W, aq, ar, e, as, r, at, s int32
	var h, X, Y, Z, au, av, t, aa, ab, aw, ac, k, E, F, ad, ax int32
	var ae, af, ag, ay, f, az int32
	var aA, aB, ah, aC, G, aD, ai, aj, u, aE, aF, aG, aH int64
	ak = m.G0
	b = ak - 32
	m.G0 = b
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != 0 {
		goto i
	}
	H = 0
	ae = 1082680
	af = H
	ag = H
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 32
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1632(m, d, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ay = m.G0
	f = ay - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1076484
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = base.I64_extend_i32_u(l+1) * 20
	if base.I32_wrap_i64(int64(uint64(ah)>>32)) != 0 {
		goto a
	}
	v = (base.I32_wrap_i64(ah) + 4) & -8
	n = l + 9
	d = v + n
	if uint32(d) < uint32(v) {
		goto a
	}
	if 2147483640 < uint32(d) {
		goto a
	}
	if d != 0 {
		goto l
	}
	K = 8
m:
	y = K + v
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == 0 {
		goto n
	}
	base.MemoryCopy(m, y, i, n)
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z == 0 {
		goto o
	}
	aC = *(*int64)(unsafe.Add(a, uint32(i)))
	A = i
	G = (aC ^ -1) & -9187201950435737472
	B = i + 8
	L = n
	N = z
p:
	if G != 0 {
		C = A
		u = G
		R = B
		S = L
		goto q
	}
	O = A
	o = B
r:
	P = o + 8
	Q = O + -160
	aD = *(*int64)(unsafe.Add(a, uint32(o)))
	ai = -9187201950435737472
	aj = aD & ai
	if aj == ai {
		O = Q
		o = P
		goto r
	}
	C = Q
	u = aj ^ -9187201950435737472
	R = P
	S = o
q:
	T = 0
	g = b + 12
	U = 3
	p = C + (T-int32(uint32(base.I32_wrap_i64(base.I64_ctz(u)))>>(uint(U)%32)))*20
	c = p + -20
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch an&U + -1 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aE
d:
	au = base.I32_div_s(i-p, int32(-20))
	av = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	if av != 1 {
		k = S
		E = T
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	if t&7 != 0 {
		k = t
		E = 1
		goto e
	}
	aa = 1
	ab = t + -8
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aw + aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac == 0 {
		goto k
	}
	k = t
	E = aa
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = y + au*20 + -20
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(F))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aH
	ad = N + -1
	if ad != 0 {
		A = C
		G = (u + -1) & u
		B = R
		L = k
		N = ad
		goto p
	}
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = y
	af = z
	ag = ax
	goto j
l:
	if 7 < uint32(d) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		J = 28
		goto f
	}
	if uint32(d) <= 4294967224 {
		goto v
	}
	w = 48
g:
	if w != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = al
w:
	if x == 0 {
		goto c
	}
	K = x
	goto m
u:
	am = Fn1865(m, d)
	a = m.M
	x = am
	goto w
f:
	w = J
	goto g
x:
	if I != 0 {
		goto y
	}
	w = 48
	goto g
v:
	I = Fn1873(m, 16, d)
	a = m.M
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = I
	J = 0
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	goto d
b:
	h = Fn1864(m, 16)
	a = m.M
	if h != 0 {
		goto z
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn27(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	aF = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aF
	goto d
t:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	D = V ^ 3
	ap = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = ap
B:
	if 4294967293 < uint32(j) {
		goto C
	}
	q = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if q == j {
		goto D
	}
	W = q
E:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = W
	if q != j {
		j = q
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = V
	Y = ar
	Z = aq
	goto h
C:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto F
	}
	s = 1
	goto b
D:
	W = j + 1
	goto E
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = Fn1864(m, e)
	a = m.M
	if r == 0 {
		goto A
	}
	if e == 0 {
		s = r
		goto b
	}
	base.MemoryCopy(m, r, as, e)
	s = r
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	X = h | 3
	Y = s
	Z = e
	goto h
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, b, A, ai, aj, c, j, B, C, D, E, F, d, G, ak, al int32
	var am, an, k, l, s, t, u, H, I, J, K, L, N, v, O, P int32
	var Q, ao, R, S, g, e, h, T, U, V, w, W, ap, X, Y, x int32
	var Z, aa, f, n, aq, o, ar, as, at, ab, ac, p, au, av, ad, aw int32
	var ax, y, z, ae, af, i, ag, ay, az, q, r int32
	var aA int64
	ah = m.G0
	b = ah - 32
	m.G0 = b
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch A&3 + -1 {
	default:
	case 1, 2:
		goto d
	}
	c = int32(uint32(A) >> 2)
	j = l2 + 1
e:
	if uint32(c) < 4 {
		g = 0
		e = c
		h = j
		goto b
	}
	B = c + -4
	C = int32(uint32(B)>>2) + 1
	D = C & 3
	if uint32(B) < 12 {
		I = 0
		J = c
		K = j
		goto f
	}
	E = 0
	F = c
	d = j
	G = C & 2147483644
g:
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	al = *(*int32)(unsafe.Add(a, uint32(d+8)))
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	k = 5
	l = 656542357
	s = (ak ^ base.I32_rotl((al^base.I32_rotl((am^base.I32_rotl((an^base.I32_rotl(E, k))*l, k))*l, k))*l, k)) * l
	t = F + -16
	u = d + 16
	H = G + -4
	if H != 0 {
		E = s
		F = t
		d = u
		G = H
		goto g
	}
	if D == 0 {
		g = s
		e = t
		h = u
		goto b
	}
	I = s
	J = t
	K = u
f:
	L = I
	N = J
	v = K
	O = D
h:
	P = N + -4
	Q = v + 4
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	R = (ao ^ base.I32_rotl(L, int32(5))) * 656542357
	S = O + -1
	if S != 0 {
		L = R
		N = P
		v = Q
		O = S
		goto h
	}
	g = R
	e = P
	h = Q
b:
	if e == 0 {
		p = g
		goto c
	}
	T = e & 3
	if T != 0 {
		goto i
	}
	x = g
	Z = h
j:
	if uint32(e) < 4 {
		p = x
		goto c
	}
	aa = x
	f = Z
k:
	n = 5
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	o = 656542357
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	ab = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(aa, n)^aq)*o, n)^ar)*o, n)^as)*o, n) ^ at) * o
	ac = f + 4
	if ac != h+e {
		aa = ab
		f = ac
		goto k
	}
	p = ab
c:
	au = Fn780(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	ad = 0
	Fn781(m, b, au, (base.I32_rotl(p, int32(5))^255)*656542357, ad, b+16)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax + 1
	q = p
	r = ad
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 32
	return
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = ai
	j = aj
	goto e
i:
	U = g
	V = T
	w = h
m:
	W = w + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = (base.I32_rotl(U, int32(5)) ^ ap) * 656542357
	Y = V + -1
	if Y != 0 {
		U = X
		V = Y
		w = W
		goto m
	}
	x = X
	Z = W
	goto j
l:
	y = 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = 3
	if ae&af != af {
		q = z
		r = y
		goto a
	}
	i = ae & -4
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag + -1
	if ag != 0 {
		q = z
		r = y
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if ay != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(i+4)))
		Fn1868(m, az)
		a = m.M
	}
	Fn1868(m, i)
	a = m.M
	q = z
	r = y
	goto a
}
func Fn768(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, p, q, r, s, t, u, v, f, ae, w, g, x, y, h int64
	var af, z, c, A, ag, ah, e, B, i int64
	var ai, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, j, Y, Z, aa, k, ab, ac, b, d, l int32
	var aj, ak, ad int32
	n = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch ai {
	default:
	case 1:
		i = n
		goto b
	case 2:
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C != 0 {
		goto g
	}
	c = 0
c:
	A = int64(-9223372036854775807 - 1)
	switch (base.B2i32(uint64(A) < uint64(c)) - base.B2i32(-1 < c)) & 255 {
	case 0:
		B = A
		goto h
	case 1:
		goto a
	default:
	}
	e = 0 - c
i:
	if uint64(e+268435456) < 536870912 {
		i = e
		goto b
	}
	B = e
h:
	d = Fn1865(m, 56)
	a = m.M
	if d == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	l = d + 8
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		ad = l
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1868(m, ak)
	a = m.M
	return l
j:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return ad
b:
	l = base.I32_wrap_i64(i)<<3 | 1
	goto k
l:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn1865(m, 56)
	a = m.M
	if b == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ah
	ad = b + 8
	goto d
e:
	k = aa
	y = o
	ab = H << 3
	h = x
m:
	af = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	z = af<<(uint(h)%64) + y
	ac = ab + -8
	if ac != 0 {
		k = k + 4
		y = z
		ab = ac
		h = h + 32
		goto m
	}
	c = z
	goto c
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N == 0 {
		i = n
		goto b
	}
	O = N << 2
	if uint32(O+-9) < 4294967291 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = O + -4
	R = int32(uint32(Q)>>2) + 1
	S = R & 3
	r = 0
	if 12 <= uint32(Q) {
		goto n
	}
	X = P
	u = 0
o:
	v = r
	j = X
	Y = S << 3
	f = u
p:
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	w = ae<<(uint(f)%64) + v
	Z = Y + -8
	if Z != 0 {
		v = w
		j = j + 4
		Y = Z
		f = f + 32
		goto p
	}
	g = w
q:
	if g < 0 {
		goto a
	}
	e = g
	goto i
g:
	D = C << 2
	if uint32(D+-9) < 4294967291 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = D + -4
	G = int32(uint32(F)>>2) + 1
	H = G & 3
	o = 0
	if !(12 <= uint32(F)) {
		aa = E
		x = 0
		goto e
	}
	I = E
	J = G & 2147483644
	p = 0
r:
	q = p + 128
	K = I + 16
	L = J + -4
	if L != 0 {
		I = K
		J = L
		p = q
		goto r
	}
	if H != 0 {
		aa = K
		x = q
		goto e
	}
	c = o
	goto c
n:
	T = P
	U = R & 2147483644
	s = 0
s:
	t = s + 128
	V = T + 16
	W = U + -4
	if W != 0 {
		T = V
		U = W
		s = t
		goto s
	}
	if S != 0 {
		X = V
		u = t
		goto o
	}
	g = r
	goto q
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var L, i, p, q, N, r, c, j, b, s, d, t, u, k, l, e int32
	var v, w, x, O, y, f, z, P, A, Q, g, B, R, C, S, D int32
	var E, F, G, H int32
	var n, I, J, h, T, K, o, U int64
	L = m.G0
	i = L - 16
	m.G0 = i
	p = 656542357
	q = (base.I32_rotl(base.I32_wrap_i64(l2)*p, int32(5)) ^ base.I32_wrap_i64(int64(uint64(l2)>>32))) * p
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 0 {
		goto b
	}
	r = 1
	Fn277(m, i+8, l1, r, l1, r)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(uint32(q) >> 25)
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 0
	d = c & q
	t = s
	u = s
	k = 0
c:
	n = *(*int64)(unsafe.Add(a, uint32(b+d)))
	I = n ^ base.I64_extend_i32_u(j)*72340172838076673
	J = (I ^ -1) & (I + -72340172838076673) & -9187201950435737472
	if J == 0 {
		goto d
	}
	h = J
e:
	l = b - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(h)))>>3)+d)&c<<4
	T = *(*int64)(unsafe.Add(a, uint32(l+-16)))
	if l2 == T {
		goto f
	}
	K = (h + -1) & h
	if base.B2i32(K == 0) == 0 {
		h = K
		goto e
	}
d:
	o = n & -9187201950435737472
	if t == 1 {
		e = k
		goto g
	}
	if o == 0 {
		goto h
	}
	e = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(o)))>>3) + d) & c
g:
	if o&(n<<1) != 0 {
		goto i
	}
	F = 1
	G = e
j:
	H = u + 8
	d = (H + d) & c
	t = F
	u = H
	k = G
	goto c
h:
	F = 0
	G = k
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = i + 16
	return
f:
	B = l + -4
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l4
	C = l + -8
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l3
	D = R
	E = S
	goto a
i:
	v = 0
	w = int32(*(*int8)(unsafe.Add(a, uint32(b+e))))
	if w < v {
		y = w
		f = e
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)))
	x = int32(uint32(base.I32_wrap_i64(base.I64_ctz(U&-9187201950435737472))) >> 3)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	y = O
	f = x
k:
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(j)
	z = -8
	*(*uint8)(unsafe.Add(a, uint32(b+(f+z)&c+8))) = uint8(j)
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P - y&A
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q + A
	g = b - f<<4
	*(*int64)(unsafe.Add(a, uint32(g+-16))) = l2
	*(*int32)(unsafe.Add(a, uint32(g+z))) = l3
	*(*int32)(unsafe.Add(a, uint32(g+-4))) = l4
	D = g
	E = v
	goto a
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, K, b, g, t, u, L, N, O, j, k, l, v, w, P, c int32
	var h, x, Q, R, S, n, o, p, y, z, T, e, A, B, q, r int32
	var s, C, D, E, U, F, V, W, G, d, H, I, X, Y, f, J int32
	var Z, aa int64
	i = 0
	K = m.G0
	b = K - 768
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = g - base.B2i32(g != i)
	switch t {
	default:
	case 1:
		goto d
	case 2:
		c = i
		goto a
	}
	if g&1 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = O
a:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch h - base.B2i32(h != 0) {
	default:
	case 1:
		goto f
	case 2:
		e = i
		goto b
	}
	if h&1 != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = S
b:
	A = l3 + 1
	if 5 < uint32(A) {
		goto c
	}
	switch t {
	default:
	case 1:
		goto h
	case 2:
		goto c
	}
	B = l1 + 4
	if g != 1 {
		E = B
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+264))
	s = 2
	C = *(*int32)(unsafe.Add(a, uint32(q)+268))
	if C == r {
		goto j
	}
	D = q + r<<(uint(s)%32) + C<<(uint(s)%32) + (r^-1)<<(uint(s)%32) + 8
k:
	E = D
i:
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	G = U
l:
	if h == 1 {
		goto c
	}
	if int32(1)<<(uint(A*6)%32) == G {
		goto m
	}
c:
	d = Fn1865(m, 272)
	a = m.M
	if d == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e + c
	H = 1
	I = d
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	f = Fn1865(m, 784)
	a = m.M
	if f == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	J = 768
	base.MemoryCopy(m, f+8, b, J)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int64)(unsafe.Add(a, uint32(f)+776)) = 8589934592
	m.G0 = b + J
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(u)+268))
	N = *(*int32)(unsafe.Add(a, uint32(u)+264))
	c = L - N
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+264))
	l = 2
	v = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if v == k {
		goto q
	}
	w = j + k<<(uint(l)%32) + v<<(uint(l)%32) + (k^-1)<<(uint(l)%32) + 8
r:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	c = P
	goto a
q:
	w = 1092152
	goto r
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+268))
	R = *(*int32)(unsafe.Add(a, uint32(x)+264))
	e = Q - R
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+264))
	p = 2
	y = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if y == o {
		goto s
	}
	z = n + o<<(uint(p)%32) + y<<(uint(p)%32) + (o^-1)<<(uint(p)%32) + 8
t:
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	e = T
	goto b
s:
	z = 1092152
	goto t
p:
	Fn1632(m, 784, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	H = 0
	I = e + c
	goto o
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)+268))
	W = *(*int32)(unsafe.Add(a, uint32(F)+264))
	G = V - W
	goto l
j:
	D = 1092152
	goto k
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, b, y, ag, ah, c, j, z, A, B, C, D, d, E, ai, aj int32
	var ak, al, k, l, q, r, s, F, G, H, I, J, K, t, L, N int32
	var O, am, P, Q, g, e, h, R, S, T, u, U, an, V, W, v int32
	var X, Y, f, n, ao, o, ap, aq, ar, Z, aa, w, as, at, ab, au int32
	var av, x, ac, ad, i, ae, aw, ax, p int32
	var ay int64
	af = m.G0
	b = af - 32
	m.G0 = b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch y&3 + -1 {
	default:
	case 1, 2:
		goto d
	}
	c = int32(uint32(y) >> 2)
	j = l1 + 1
e:
	if uint32(c) < 4 {
		g = 0
		e = c
		h = j
		goto b
	}
	z = c + -4
	A = int32(uint32(z)>>2) + 1
	B = A & 3
	if uint32(z) < 12 {
		G = 0
		H = c
		I = j
		goto f
	}
	C = 0
	D = c
	d = j
	E = A & 2147483644
g:
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	k = 5
	l = 656542357
	q = (ai ^ base.I32_rotl((aj^base.I32_rotl((ak^base.I32_rotl((al^base.I32_rotl(C, k))*l, k))*l, k))*l, k)) * l
	r = D + -16
	s = d + 16
	F = E + -4
	if F != 0 {
		C = q
		D = r
		d = s
		E = F
		goto g
	}
	if B == 0 {
		g = q
		e = r
		h = s
		goto b
	}
	G = q
	H = r
	I = s
f:
	J = G
	K = H
	t = I
	L = B
h:
	N = K + -4
	O = t + 4
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	P = (am ^ base.I32_rotl(J, int32(5))) * 656542357
	Q = L + -1
	if Q != 0 {
		J = P
		K = N
		t = O
		L = Q
		goto h
	}
	g = P
	e = N
	h = O
b:
	if e == 0 {
		w = g
		goto c
	}
	R = e & 3
	if R != 0 {
		goto i
	}
	v = g
	X = h
j:
	if uint32(e) < 4 {
		w = v
		goto c
	}
	Y = v
	f = X
k:
	n = 5
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	o = 656542357
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	Z = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(Y, n)^ao)*o, n)^ap)*o, n)^aq)*o, n) ^ ar) * o
	aa = f + 4
	if aa != h+e {
		Y = Z
		f = aa
		goto k
	}
	w = Z
c:
	as = Fn778(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	ab = 0
	Fn779(m, b, as, (base.I32_rotl(w, int32(5))^255)*656542357, ab, b+16)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au != 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av + 1
	p = ab
a:
	m.G0 = b + 32
	return p
d:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = ag
	j = ah
	goto e
i:
	S = g
	T = R
	u = h
m:
	U = u + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	V = (base.I32_rotl(S, int32(5)) ^ an) * 656542357
	W = T + -1
	if W != 0 {
		S = V
		T = W
		u = U
		goto m
	}
	v = V
	X = U
	goto j
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = 3
	if ac&ad != ad {
		p = x
		goto a
	}
	i = ac & -4
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae + -1
	if ae != 0 {
		p = x
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if aw != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(i+4)))
		Fn1868(m, ax)
		a = m.M
	}
	Fn1868(m, i)
	a = m.M
	p = x
	goto a
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var K, b, r, d, n, s, L, i, t, u, j, v, w, x, c, h int32
	var N, f, O, y, P, z, A, o, Q, B, C, p, R, D, E, S int32
	var F, k, g, e, G, H, I, l, q int32
	var T, J int64
	K = m.G0
	b = K - 544
	m.G0 = b
	r = 31
	d = int32(uint32(l2)>>(uint(l6)%32)) & r
	n = int32(uint32(l5)>>(uint(l6)%32)) & r
	if d != n {
		goto e
	}
	if 26 < uint32(l6) {
		goto f
	}
	s = b + 28 + d<<4
	L = Fn783(m, l0, l1, l2, l3, l4, l5, l6+5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = int32(1) << (uint(d) % 32)
	i = Fn1865(m, 524)
	a = m.M
	if i == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	base.MemoryCopy(m, i+8, b+28, int32(516))
	q = i
b:
	m.G0 = b + 544
	return q
h:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = Fn1865(m, 16)
	a = m.M
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	e = Fn1865(m, 24)
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	G = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	H = b + 28 + d<<4
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = e
	I = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = I << (uint(d) % 32)
	l = Fn1865(m, 524)
	a = m.M
	if l == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	base.MemoryCopy(m, l+8, b+28, int32(516))
	q = l
	goto b
e:
	t = b + 28
	u = 4
	j = t + d<<(uint(u)%32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	v = 1
	w = v << (uint(d) % 32)
	x = v << (uint(n) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = int32(int64(w) | int64(x))
	c = t + n<<(uint(u)%32)
	if w&x != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
c:
	k = Fn1865(m, 524)
	a = m.M
	if k == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	base.MemoryCopy(m, k+8, b+28, int32(516))
	q = k
	goto b
l:
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	if base.I32_wrap_i64(J) == -1 {
		goto c
	}
	h = b + 8
	N = m.G0
	f = N - 16
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	switch O {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	z = P + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto a
	}
	Fn352(m, b+12)
	a = m.M
a:
	m.G0 = f + 16
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	F = S + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto a
	}
	Fn353(m, b+12)
	a = m.M
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if A&7 != 0 {
		goto d
	}
	o = A + -8
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	B = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	if B != 0 {
		goto d
	}
	Fn244(m, f+12)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C&7 != 0 {
		goto a
	}
	p = C + -8
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	D = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	if D != 0 {
		goto a
	}
	Fn244(m, f+8)
	a = m.M
	goto a
}
func Fn784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, c, z, b, l, af, ag, A, f, B, C, D, E, n, o, F int32
	var g, p, q, ah, r, ai, G, s, aj, H, I, J, t, ak, K, i int32
	var u, j, v, L, w, al, N, O, d, P, x, e, Q, y, R, S int32
	var am, T, U, an, V, W, X, ao, Y, Z, ap, aa, ab, aq, ac, k int32
	var ar, ad, as, h int32
	ae = m.G0
	c = ae - 784
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(z) {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 1 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, c+8, b+12, int32(772))
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if b == -1 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	if A == 0 {
		Fn1868(m, b)
		a = m.M
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	base.MemoryCopy(m, l0+4, c+8, int32(772))
d:
	if z == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == -1 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ad = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ad
	if ad != 0 {
		goto a
	}
	Fn1867(m, k)
	a = m.M
a:
	m.G0 = c + 784
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G0
	h = as - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1094308
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 47
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1094260
	Fn1601(m, h+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	f = *(*int32)(unsafe.Add(a, uint32(b)+776))
	*(*int32)(unsafe.Add(a, uint32(c)+780)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = f
	B = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if uint32(B) <= uint32(f) {
		N = l
		goto k
	}
	C = f * 12
	D = l
	E = f
	n = c + 8
	o = b
	F = 0
l:
	g = o + C
	p = *(*int32)(unsafe.Add(a, uint32(g+8)))
	switch p - base.B2i32(p != 0) {
	default:
	case 1:
		goto m
	case 2:
		i = D
		u = 3
		j = F
		goto e
	}
	if p&1 != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+12)))
	I = ai
	J = 0
o:
	t = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	K = ak + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	if K == 0 {
		goto c
	}
	i = I
	u = J
	j = t
e:
	v = n + C
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v+8))) = j
	*(*int32)(unsafe.Add(a, uint32(v+4))) = i
	L = 12
	w = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+780)) = w
	if B != w {
		D = i
		E = w
		n = n + L
		o = o + L
		F = j
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	N = al
k:
	base.MemoryCopy(m, l0, c+8, int32(776))
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+780))
	x = *(*int32)(unsafe.Add(a, uint32(d)+776))
	if P == x {
		goto p
	}
	e = x*12 + d + 16
	Q = P - x
q:
	y = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	switch y - base.B2i32(y != 0) {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
b:
	Z = Q + -1
	if Z != 0 {
		e = e + 12
		Q = Z
		goto q
	}
p:
	if d == -1 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	if aa != 0 {
		goto f
	}
	Fn1867(m, d)
	a = m.M
f:
	goto d
m:
	q = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	r = ah + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto c
	}
	i = q
	u = 2
	j = r
	goto e
n:
	G = 1
	s = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	H = aj + G
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if H == 0 {
		goto c
	}
	I = s
	J = G
	goto o
s:
	W = e + -4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = ao + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto b
	}
	Fn245(m, W)
	a = m.M
	goto b
r:
	if y == 0 {
		goto g
	}
	R = e + -4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	T = am + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto g
	}
	Fn250(m, R)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	V = an + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto b
	}
	Fn327(m, e)
	a = m.M
	goto b
}
func Fn790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, f, n, d, o, g, s, t, h, u, v, w, i, x, y int32
	var z, A, B, C, D, E, F, p, e, q, j, G, H, k, I, J int32
	var K, l, L, N, O, P, Q, R, S, T, U, c int32
	var V, W, X int64
	r = m.G0
	b = r - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int64)(unsafe.Add(a, uint32(f)))
	if V != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 8
	n = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	s = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 1099877, 5)
	a = m.M
	if s != 0 {
		c = n
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto e
	}
	h = 1
	u = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069010, h)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	v = Fn941(m, b+12, l1)
	a = m.M
	if v == 0 {
		goto c
	}
	c = h
a:
	m.G0 = b + 48
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	p = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, e, 1099867, 10)
	a = m.M
	if G != 0 {
		c = p
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if H&128 != 0 {
		goto f
	}
	k = 1
	I = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, e, 1069010, k)
	a = m.M
	if I != 0 {
		c = k
		goto a
	}
	J = Fn949(m, b+12, l1)
	a = m.M
	if J == 0 {
		goto b
	}
	c = k
	goto a
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 1069009, 1)
	a = m.M
	c = F
	goto a
e:
	w = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069011, 2)
	a = m.M
	if w != 0 {
		c = n
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	x = Fn941(m, b+12, b+32)
	a = m.M
	if x != 0 {
		c = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 1069007, 2)
	a = m.M
	if B != 0 {
		c = i
		goto a
	}
	goto c
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 1069009, 1)
	a = m.M
	c = U
	goto a
f:
	K = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, e, 1069011, 2)
	a = m.M
	if K != 0 {
		c = p
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	L = Fn949(m, b+12, b+32)
	a = m.M
	if L != 0 {
		c = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 1069007, 2)
	a = m.M
	if Q != 0 {
		c = l
		goto a
	}
	goto b
	goto b
}
func Fn812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, c, R, S, T, U, d, V, A, B, C, W, g, l, D int32
	var n, X, e, o, E, Y, F, p, Z, aa, ab, ac, ad, ae, q, G int32
	var af, ag, ah, H, ai, h, r, I, s, aj, f, t, J, ak, K, u int32
	var al, am, an, ao, ap, aq, v, L, ar, as, at, i, au, j, k, w int32
	var N, x, av, y, O, aw, ax, ay, az, z, P, aA int64
	_ = ah
	Q = m.G0
	b = Q - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch c & 7 {
	default:
	case 1:
		goto f
	case 2, 3, 4:
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	switch R {
	default:
	case 1:
		goto g
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = T
	B = S
h:
	N = base.I64_extend_i32_u(B) << 32
	x = N | base.I64_extend_i32_u(A)
	if -1 < N {
		goto i
	}
	C = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	av = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	g = 1
	l = C
	y = 0 - x
	D = 4
	n = C
j:
	if g+-1 != n {
		q = D
		G = n
		goto c
	}
	X = m.G0
	e = X - 16
	m.G0 = e
	o = 4
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = E << 1
	if uint32(o) < uint32(F) {
		goto k
	}
	p = o
l:
	Fn202(m, e+o, E, Y, p)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Z != 1 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, aa, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn34(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i != 0 {
		goto o
	}
	w = 4
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(at)
	goto a
f:
	A = c >> 3
	B = c >> 31
	goto h
b:
	U = m.G0
	d = U - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095456
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095612
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if x != 0 {
		goto p
	}
	ah = 0
	ax = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto a
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ag)
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(q+l))) = base.I32_wrap_i64(y)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	O = int64(uint64(y) >> 32)
	if base.B2i32(O == 0) == 0 {
		g = g + 1
		l = l + 4
		y = O
		D = q
		n = G
		goto j
	}
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	q = ad
	G = ae
	goto c
k:
	p = F
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	m.G0 = e + 16
	goto r
p:
	H = 0
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	az = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	h = 1
	r = H
	z = x
	I = 4
	s = H
s:
	if h+-1 != s {
		v = I
		L = s
		goto e
	}
	aj = m.G0
	f = aj - 16
	m.G0 = f
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = J << 1
	if uint32(t) < uint32(K) {
		goto t
	}
	u = t
u:
	Fn202(m, f+t, J, ak, u)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al != 1 {
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	aA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(as)
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(v+r))) = base.I32_wrap_i64(z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	P = int64(uint64(z) >> 32)
	if base.B2i32(P == 0) == 0 {
		h = h + 1
		r = r + 4
		z = P
		I = v
		s = L
		goto s
	}
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	v = ap
	L = aq
	goto e
t:
	u = K
	goto u
v:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	m.G0 = f + 16
	goto x
o:
	au = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = i << 2
	k = Fn1865(m, j)
	a = m.M
	if k == 0 {
		goto n
	}
	if j == 0 {
		w = k
		goto d
	}
	base.MemoryCopy(m, k, au, j)
	w = k
	goto d
}
func Fn816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, E, b, i, v, d, h, l, w, x, F, y, G, z, H, I int32
	var e, J, n, o, K, p, q, j, c, f, r, A, L, B, N, C int32
	var O, P, g, Q, s, t, R, k, D int32
	_, _ = F, L
	u = 0
	E = m.G0
	b = E - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	if 5 < uint32(l0) {
		j = l1
		c = u
		goto a
	}
	i = int32(1) << (uint(l0*6) % 32)
	if uint32(l1) <= uint32(i) {
		j = l1
		c = u
		goto a
	}
	v = l1
	d = 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+264))
	l = 2
	w = h << (uint(l) % 32)
	x = b + 8 + w
	F = base.B2i32(d == h)
	if d == h {
		goto e
	}
	y = x + d<<(uint(l)%32) + (h^-1)<<(uint(l)%32)
f:
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if d != 64 {
		goto g
	}
	if h == 0 {
		goto h
	}
g:
	if d == h {
		goto i
	}
	if d != 64 {
		o = d
		goto b
	}
	if h == 64 {
		n = 0
		goto j
	}
	z = 256 - w
	if z == 0 {
		goto k
	}
	base.MemoryCopy(m, b+8, x, z)
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+264))
	n = 64 - H
j:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	o = n
b:
	*(*int32)(unsafe.Add(a, uint32(b+8+o<<2))) = int32(int64(G) + int64(i))
	K = *(*int32)(unsafe.Add(a, uint32(b)+268))
	p = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = p
	q = v - i
	if uint32(i) < uint32(q) {
		v = q
		d = p
		goto d
	}
	j = q
	c = p
a:
	if j == 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+264))
	r = 2
	A = b + 8 + f<<(uint(r)%32)
	L = base.B2i32(c == f)
	if c == f {
		goto m
	}
	B = A + c<<(uint(r)%32) + (f^-1)<<(uint(r)%32)
n:
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if c != 64 {
		goto o
	}
	if f == 0 {
		goto p
	}
o:
	if c == f {
		goto q
	}
	if c != 64 {
		t = c
		goto c
	}
	if f == 64 {
		s = 0
		goto r
	}
	C = 256 - f<<2
	if C == 0 {
		goto s
	}
	base.MemoryCopy(m, b+8, A, C)
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = 64 - O
r:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	t = s
c:
	*(*int32)(unsafe.Add(a, uint32(b+8+t<<2))) = N + j
	R = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = R + 1
l:
	k = Fn1865(m, 272)
	a = m.M
	if k == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	D = 8
	base.MemoryCopy(m, k+D, b+D, int32(264))
	m.G0 = b + 272
	return k
e:
	y = 1092152
	goto f
h:
	I = m.G0
	e = I - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1092716
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	o = 0
	goto b
m:
	B = 1092152
	goto n
p:
	P = m.G0
	g = P - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1092716
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	t = 0
	goto c
t:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, B, C, b, d, c, j, o, D, p, E, q, F, r, s, i int32
	var t, G, u, H, I, h, g, v, w, x, J, k, y, z, K, e int32
	var L, N, f, O, l, n, P int32
	_ = D
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = Fn816(m, l2, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	b = Fn819(m, l0+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+260))
	c = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if l1 == 0 {
		goto d
	}
	j = 2
	o = b + c<<(uint(j)%32)
	D = base.B2i32(d == c)
	if d == c {
		goto e
	}
	p = o + d<<(uint(j)%32) + (c^-1)<<(uint(j)%32)
f:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if c != 0 {
		goto g
	}
	if d == 64 {
		goto h
	}
g:
	if d == c {
		goto i
	}
	if d != 64 {
		n = d
		goto a
	}
	if c == 64 {
		l = 0
		goto j
	}
	q = 256 - c<<2
	if q == 0 {
		goto k
	}
	base.MemoryCopy(m, b, o, q)
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+256))
	l = 64 - F
j:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l
	n = l
a:
	*(*int32)(unsafe.Add(a, uint32(b+n<<2))) = E + l3
	P = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = P + 1
	return
l:
	N = m.G0
	f = N - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1092520
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1092564
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	K = m.G0
	e = K - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1092716
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c != d {
		goto m
	}
	h = c
	g = c
n:
	if h != 0 {
		goto o
	}
	if g == 64 {
		goto l
	}
o:
	if h == g {
		k = 64
		goto b
	}
	if h != 0 {
		y = h
		goto p
	}
	v = 64
	w = v - g
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = w
	if g == 0 {
		k = v
		goto b
	}
	x = g << 2
	if x == 0 {
		goto q
	}
	base.MemoryCopy(m, b+w<<2, b, x)
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+256))
	k = J
b:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 64
	y = k
p:
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int32)(unsafe.Add(a, uint32(b+z<<2))) = l3
	return
e:
	p = 1092152
	goto f
i:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	n = 0
	goto a
m:
	r = 2
	s = c << (uint(r) % 32)
	i = b + s
	t = d<<(uint(r)%32) - s
r:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G + l3
	u = t + -4
	if u != 0 {
		i = i + 4
		t = u
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+260))
	I = *(*int32)(unsafe.Add(a, uint32(b)+256))
	h = I
	g = H
	goto n
}
func Fn818(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, ad, c, b, ae, af, f, g, B, C, D, n, o, E, F, h int32
	var p, q, ag, r, ah, G, s, ai, H, I, J, t, aj, K, u, i int32
	var j, v, L, w, x, ak, N, d, O, y, e, P, z, Q, R, al int32
	var S, T, am, U, V, W, an, X, Y, ao, Z, k, aa, ap, ab, aq int32
	var l, ac int32
	A = 0
	ad = m.G0
	c = ad - 1552
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae != 1 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if af != 1 {
		goto h
	}
	ac = b
i:
	m.G0 = c + 1552
	return ac + 8
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1632(m, 784, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	ac = l
	goto i
h:
	k = Fn1865(m, 784)
	a = m.M
	if k == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	aa = 8
	base.MemoryCopy(m, k+aa, b+aa, int32(776))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + ab
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + ab
	l = k
	goto c
g:
	f = Fn1865(m, 784)
	a = m.M
	if f == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	g = *(*int32)(unsafe.Add(a, uint32(b)+776))
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = g
	B = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if uint32(B) <= uint32(g) {
		goto l
	}
	C = g * 12
	D = g
	n = c + 776
	o = b
	E = A
	F = A
m:
	h = o + C
	p = *(*int32)(unsafe.Add(a, uint32(h+8)))
	switch p - base.B2i32(p != 0) {
	default:
	case 1:
		goto n
	case 2:
		u = 3
		i = E
		j = F
		goto d
	}
	if p&1 != 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h+12)))
	I = 0
	J = ah
p:
	t = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	K = aj + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	if K == 0 {
		goto b
	}
	u = I
	i = J
	j = t
d:
	v = n + C
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v+8))) = j
	*(*int32)(unsafe.Add(a, uint32(v+4))) = i
	L = 12
	w = D + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = w
	if B != w {
		D = w
		n = n + L
		o = o + L
		E = i
		F = j
		goto m
	}
l:
	x = 776
	base.MemoryCopy(m, c, c+x, x)
	base.MemoryCopy(m, f+8, c, x)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	N = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		l = f
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+780))
	y = *(*int32)(unsafe.Add(a, uint32(d)+776))
	if O == y {
		goto q
	}
	e = y*12 + d + 16
	P = O - y
r:
	z = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	switch z - base.B2i32(z != 0) {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
a:
	Y = P + -1
	if Y != 0 {
		e = e + 12
		P = Y
		goto r
	}
q:
	if d == -1 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	if Z != 0 {
		goto e
	}
	Fn1867(m, d)
	a = m.M
e:
	l = f
	goto c
k:
	Fn1632(m, 784, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	r = ag + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto b
	}
	u = 2
	i = q
	j = r
	goto d
o:
	G = 1
	s = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	H = ai + G
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if H == 0 {
		goto b
	}
	I = G
	J = s
	goto p
t:
	V = e + -4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	X = an + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto a
	}
	Fn245(m, V)
	a = m.M
	goto a
s:
	if z == 0 {
		goto f
	}
	Q = e + -4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	S = al + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	Fn250(m, Q)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	U = am + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto a
	}
	Fn327(m, e)
	a = m.M
	goto a
}
func Fn819(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, c, b, O, P, f, d, g, v, w, x, y, z, n, o, Q int32
	var p, A, B, q, C, r, s, e, h, i, D, R, t, E, S, u int32
	var T, U, F, G, V, H, j, W, I, k, J, X, K, Y, l, L int32
	N = m.G0
	c = N - 272
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P != 1 {
		goto e
	}
	L = b
f:
	m.G0 = c + 272
	return L + 8
g:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	L = l
	goto f
e:
	k = Fn1865(m, 272)
	a = m.M
	if k == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	J = 8
	base.MemoryCopy(m, k+J, b+J, int32(264))
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	K = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + K
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + K
	l = k
	goto a
d:
	f = Fn1865(m, 272)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	d = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(g) <= uint32(d) {
		goto b
	}
	v = (g - d) & 3
	if v == 0 {
		q = d
		goto i
	}
	w = d << 2
	x = 8
	y = d
	z = v
	n = c + x + w
	o = w + b + x
j:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	p = y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	A = 4
	B = z + -1
	if B != 0 {
		y = p
		z = B
		n = n + A
		o = o + A
		goto j
	}
	q = p
i:
	if 4294967292 < uint32(d-g) {
		goto b
	}
	C = q << 2
	r = b
	s = c + 8
	e = q + 4
k:
	h = s + C
	i = r + C
	D = 8
	R = *(*int32)(unsafe.Add(a, uint32(i+D)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = e + -3
	t = 4
	E = 12
	S = *(*int32)(unsafe.Add(a, uint32(i+E)))
	*(*int32)(unsafe.Add(a, uint32(h+t))) = S
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = e + -2
	u = 16
	T = *(*int32)(unsafe.Add(a, uint32(i+u)))
	*(*int32)(unsafe.Add(a, uint32(h+D))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = e + -1
	U = *(*int32)(unsafe.Add(a, uint32(i+20)))
	*(*int32)(unsafe.Add(a, uint32(h+E))) = U
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = e
	F = e + t
	if 0-g+F != t {
		r = r + u
		s = s + u
		e = F
		goto k
	}
b:
	G = 8
	base.MemoryCopy(m, f+G, c+G, int32(264))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	H = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		l = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == -1 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = W + -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	if I != 0 {
		goto c
	}
	Fn1867(m, j)
	a = m.M
c:
	l = f
	goto a
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, r, j, T, k, s, z, A, l, n, t, U, B, u, f int32
	var c, V, W, C, v, X, i, o, D, Y, Z, d, aa, p, ab, q int32
	var g, E, F, G, H, ac, I, ad, J, ae, af, K, w, ag, L, N int32
	var ah, h, ai, x, O, P, y, aj, Q, R, ak, e, al int32
	var am, an, ao, ap, aq, ar int64
	S = m.G0
	b = S - 64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = Fn1865(m, 780)
	a = m.M
	if k == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+776)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	s = Fn1865(m, 8)
	a = m.M
	if s == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	A = r << 2 & 2147483640
	if A == z {
		goto c
	}
	l = b + 48 | 1
	n = j
j:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t&7 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U != 2 {
		goto d
	}
	B = 4
	u = *(*int32)(unsafe.Add(a, uint32(n+B)))
	f = b + 48
	c = t + B
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch V&3 + -1 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = am
e:
	if u&7 != 0 {
		goto m
	}
	H = u + -8
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ac + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I == 0 {
		goto n
	}
m:
	ao = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ad = *(*int32)(unsafe.Add(a, uint32(l)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+39)) = ad
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if J == 0 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = ap
	ae = *(*int32)(unsafe.Add(a, uint32(b)+39))
	*(*int32)(unsafe.Add(a, uint32(l)+7)) = ae
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(J)
	Fn742(m, b+8, b+20, b+48, u)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K&7 != 0 {
		goto a
	}
	w = K + -8
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	L = ag + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	if L != 0 {
		goto a
	}
	Fn244(m, b+60)
	a = m.M
a:
	N = n + 8
	if N != j+A {
		n = N
		goto j
	}
c:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	h = Fn1865(m, 56)
	a = m.M
	if h == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	ar = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = ar
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ai
	if r == 0 {
		goto p
	}
	x = j
	O = r
q:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P&7 != 0 {
		goto f
	}
	y = P + -8
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = aj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if Q != 0 {
		goto f
	}
	Fn244(m, b+48)
	a = m.M
f:
	R = O + -1
	if R != 0 {
		x = x + 4
		O = R
		goto q
	}
p:
	if T != 0 {
		Fn1868(m, j)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 64
	return
o:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G0
	e = ak - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1095516
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1095532
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	goto e
b:
	g = Fn1864(m, 16)
	a = m.M
	if g != 0 {
		goto r
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn27(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = an
	goto e
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	v = C ^ 3
	X = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = X
t:
	if 4294967293 < uint32(i) {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if o == i {
		goto v
	}
	D = o
w:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = D
	if o != i {
		i = o
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = C
	F = Z
	G = Y
	goto g
u:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto x
	}
	q = 1
	goto b
v:
	D = i + 1
	goto w
x:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = Fn1864(m, d)
	a = m.M
	if p == 0 {
		goto s
	}
	if d == 0 {
		q = p
		goto b
	}
	base.MemoryCopy(m, p, aa, d)
	q = p
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	E = g | 3
	F = q
	G = d
	goto g
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, v, I, o, as, at, i, w, x, J, K, y, au, L, N int32
	var O, P, Q, z, av, d, R, S, g, j, T, p, q, U, V, A int32
	var W, k, r, s, X, Y, B, h, Z, aa, ab, ac, ad, ae, aw, ax int32
	var ay, l, af, e, C, ag, t, ah, D, c, u, E, ai, aj, F, az int32
	var ak, al, am, an, ao, G, H, ap, aA, f int32
	var n, aB, aq int64
	ar = m.G0
	b = ar - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn252(m, b+8, o)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = at
a:
	E = o
	ai = v
l:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj&7 != 0 {
		goto b
	}
	F = aj + -8
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if ak != 0 {
		goto b
	}
	Fn244(m, b+8)
	a = m.M
b:
	al = ai + -1
	if al != 0 {
		E = E + 4
		ai = al
		goto l
	}
	am = 1
	if I == 0 {
		G = am
		H = u
		goto c
	}
	an = am
	ao = u
m:
	Fn1868(m, o)
	a = m.M
	G = an
	H = ao
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 32
	return
n:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ap = 0
	aA = m.G0
	f = aA - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	aq = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aq | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aq | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1091716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	if n < 0 {
		goto o
	}
	if uint64(n) < 268435456 {
		goto p
	}
	i = Fn1865(m, 56)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	w = i + 8
q:
	x = o
	J = v
r:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K&7 != 0 {
		goto d
	}
	y = K + -8
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	L = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if L != 0 {
		goto d
	}
	Fn244(m, b+8)
	a = m.M
d:
	N = J + -1
	if N != 0 {
		x = x + 4
		J = N
		goto r
	}
	O = 0
	if I != 0 {
		an = O
		ao = w
		goto m
	}
	G = O
	H = w
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(17))<<32 | base.I64_extend_i32_u(b)
	P = b + 8
	Q = 1059480
	z = b + 24
	av = m.G0
	d = av - 16
	m.G0 = d
	if z&1 == 0 {
		goto s
	}
	h = int32(uint32(z) >> 1)
e:
	if h != 0 {
		goto t
	}
u:
	ac = 0
	ad = 1
v:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	aw = Fn91(m, d, 1063220, Q, z)
	a = m.M
	if aw == ae {
		goto w
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	w = base.I32_wrap_i64(n)<<3 | 1
	goto q
x:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = 6
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = Fn1864(m, l)
	a = m.M
	if C != 0 {
		goto y
	}
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn27(m, ab, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Z = Fn1864(m, h)
	a = m.M
	if Z != 0 {
		ac = h
		ad = Z
		goto v
	}
	aa = h
	ab = 1
	goto f
s:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if R == 0 {
		goto u
	}
	S = 0
	g = R
	j = S
	T = Q
	p = S
z:
	q = T + 1
	if -1 < base.I32_extend8_s(g) {
		goto A
	}
	if g&255 != 128 {
		goto B
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	k = j + U
	r = q + U + 2
	s = p
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 0 {
		g = X
		j = k
		T = r
		p = s
		goto z
	}
	if s&base.B2i32(uint32(k) < 16) != 0 {
		h = 0
		goto e
	}
	Y = 0
	B = k << 1
	if B < Y {
		aa = B
		ab = Y
		goto f
	}
	h = B
	goto e
A:
	W = g & 255
	k = j + W
	r = q + W
	s = p
	goto g
B:
	V = base.I32_rotr(g&3, int32(8))
	A = 2
	k = j
	r = q + int32(uint32(V<<5&1073741824|V<<7)>>29) + int32(uint32(g)>>1)&A + int32(uint32(g)>>(uint(A)%32))&A
	s = base.B2i32(j == 0) | p
	goto g
w:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(P))) = aB
	m.G0 = d + 16
	goto x
C:
	if ay == 0 {
		u = c
		goto a
	}
	Fn1868(m, af)
	a = m.M
	u = c
	goto a
D:
	ag = 0
	if e < ag {
		ah = ag
		goto h
	}
	if e != 0 {
		goto E
	}
	D = 1
i:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto C
y:
	base.MemoryCopy(m, C, int32(1088664), l)
	goto D
G:
	if e == 0 {
		D = t
		goto i
	}
	base.MemoryCopy(m, t, af, e)
	D = t
	goto i
h:
	Fn27(m, ah, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	t = Fn1864(m, e)
	a = m.M
	if t != 0 {
		goto G
	}
	ah = 1
	goto h
F:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aF, b, E, aG, n, p, aH, Y, g, e, c, aI, h, Z, o, aa int32
	var q, r, F, ab, aJ, ac, G, ad, aK, ae, af, ag, H, ah, ai, s int32
	var aj, aL, ak, al, aM, aN, aO, aP, aQ, I, aR, J, K, aS, am, aT int32
	var aU, L, aV, an, N, aW, ao, O, aX, ap, P, aY, aq, t, u, v int32
	var w, x, y, z, Q, ar, aZ, as, a0, A, i, a1, at, a2, a3, au int32
	var a4, av, R, d, B, C, aw, ax, a5, S, T, a6, f, a7, U, ay int32
	var az, V, a8, aA, aB, a9, j, ba, aC, bb, k, W, bc, l int32
	var X, bd, D, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, aD, aE int64
	aF = m.G0
	b = aF - 96
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p&7 != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if int32(1)<<(uint(aH)%32)&144 == 0 {
		goto f
	}
	Y = 8
	g = b + Y
	e = p + Y
	c = 0
	X = 0
	aI = m.G0
	h = aI - 32
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	switch Z {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o != 0 {
		goto n
	}
	t = o
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	D = X
b:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if E == 1 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if Q&7 != 0 {
		A = Q
		goto p
	}
	ar = Q + -8
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = a0
p:
	i = b + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	switch a1 {
	default:
	case 1:
		goto r
	case 2:
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(au) <= 5 {
		R = au
		goto h
	}
s:
	Fn748(m, i)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	switch a4 {
	default:
	case 1:
		goto c
	case 2:
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(av) < 6 {
		R = av
		goto h
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	W = 1
	bc = m.G0
	l = bc - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = W
	aE = base.I64_extend_i32_u(W) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aE | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aE | base.I64_extend_i32_u(l+12)
	Fn92(m, 1048832, l+16, 1091748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aC = 0
	bb = m.G0
	k = bb - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aC
	aD = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aD | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aD | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1091732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+8)
	a9 = m.G0
	j = a9 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1048681
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	am = aS + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	if am == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	an = aV + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = an
	if an == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	ao = aW + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	if ao == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = aX + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	if ap == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	aq = aY + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aq
	if aq == 0 {
		goto a
	}
	t = L
	u = P
	v = K
	w = aT
	x = N
	y = O
	z = aU
	D = X
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aR + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J == 0 {
		goto a
	}
	t = c
	u = c
	v = I
	w = c
	x = J
	y = c
	z = c
	D = X
	goto b
n:
	if o == 1 {
		ah = 0
		goto u
	}
	aa = 0
	q = p + 24
	r = h + 8
v:
	F = *(*int32)(unsafe.Add(a, uint32(q+-4)))
	if F&7 != 0 {
		goto w
	}
	ab = F + -8
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac == 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(r+-4))) = F
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G&7 != 0 {
		goto x
	}
	ad = G + -8
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aK + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae == 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	af = 8
	ag = q + af
	H = aa + 2
	if o&-2 != H {
		aa = H
		q = ag
		r = r + af
		goto v
	}
	if o&1 == 0 {
		al = ag
		goto y
	}
	ah = H
u:
	ai = ah << 2
	s = *(*int32)(unsafe.Add(a, uint32(p+20+ai)))
	if s&7 != 0 {
		goto z
	}
	aj = s + -8
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = aL + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak == 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(h|4+ai))) = s
	al = s
y:
	bd = *(*int64)(unsafe.Add(a, uint32(h)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = o
	u = aO
	v = al
	w = aM
	x = aQ
	y = aP
	z = aN
	D = bd
	goto b
d:
	be = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bi
	f = Fn1865(m, 56)
	a = m.M
	if f == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	bj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = bn
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = a7
	U = n
	ay = E
A:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if az&7 != 0 {
		goto i
	}
	V = az + -8
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	aA = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	if aA != 0 {
		goto i
	}
	Fn244(m, b+48)
	a = m.M
i:
	aB = ay + -1
	if aB != 0 {
		U = U + 4
		ay = aB
		goto A
	}
	if aG != 0 {
		Fn1868(m, n)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 96
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d+T<<2))) = A
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+260))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = a6 + 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = S
	T = S
	goto e
B:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn749(m, b+12, A)
	a = m.M
	goto d
c:
	d = Fn746(m, b+12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)+260))
	C = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if C != 0 {
		goto C
	}
	if B == 64 {
		goto B
	}
C:
	if C == B {
		goto D
	}
	if B != 64 {
		T = B
		goto e
	}
	if C == 64 {
		S = 0
		goto j
	}
	aw = C << 2
	ax = 256 - aw
	if ax == 0 {
		goto E
	}
	base.MemoryCopy(m, d, d+aw, ax)
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+256))
	S = 64 - a5
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R + 1
	*(*int32)(unsafe.Add(a, uint32(i+R<<2)+12)) = A
	goto d
r:
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)+264))
	if a2 != 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(at)+268))
	if a3 != 64 {
		goto c
	}
	goto s
D:
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = 0
	T = 0
	goto e
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, q, l, j, aa, ab, B, ac, C, ad, ae, D, af, E, ag int32
	var u, ah, k, c, ai, aj, F, v, ak, p, r, G, al, am, d, an int32
	var s, ao, t, n, H, I, J, w, K, ap, L, aq, N, ar, O, x int32
	var as, P, o, at, Q, y, R, z, au, S, T, U, av, e, aw, f int32
	var ax, ay, g, az, A, aA, h, V, aB, i int32
	var aC, aD, aE, W, X, Y int64
	Z = m.G0
	b = Z - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l)))
	if j&7 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa != 5 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ac + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	E = af + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if q == 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if u&7 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah != 2 {
		goto e
	}
	k = b + 8
	c = u + 4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ai&3 + -1 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aj
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aC
f:
	if uint32(q) <= 2 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if w&7 != 0 {
		N = w
		goto n
	}
	K = w + -8
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ap + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	N = aq
n:
	Fn742(m, b, b+20, b+8, N)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if ar == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O&7 != 0 {
		goto b
	}
	x = O + -8
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	P = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if P != 0 {
		goto b
	}
	Fn244(m, b+8)
	a = m.M
b:
	o = Fn1865(m, 56)
	a = m.M
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	aE = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = aE
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = at
	Q = q
	y = l
p:
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if R&7 != 0 {
		goto g
	}
	z = R + -8
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	S = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if S != 0 {
		goto g
	}
	Fn244(m, b+8)
	a = m.M
g:
	T = Q + -1
	if T != 0 {
		Q = T
		y = y + 4
		goto p
	}
	if ab != 0 {
		Fn1868(m, l)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 32
	return
o:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = 2
	aB = m.G0
	i = aB - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	Y = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = Y | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Y | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1091908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = 1
	aA = m.G0
	h = aA - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	X = base.I64_extend_i32_u(A) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = X | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = X | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1091892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G0
	g = ay - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1095516
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1095532
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G0
	f = aw - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1095424
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095440
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	U = 0
	av = m.G0
	e = av - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	W = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = W | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = W | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1091876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	goto f
c:
	n = Fn1864(m, 16)
	a = m.M
	if n != 0 {
		goto q
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn27(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ao
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aD
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	v = F ^ 3
	ak = *(*int32)(unsafe.Add(a, uint32(v)+12))
	p = ak
s:
	if 4294967293 < uint32(p) {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if r == p {
		goto u
	}
	G = r
v:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = G
	if r != p {
		p = r
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = F
	I = am
	J = al
	goto h
t:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto w
	}
	t = 1
	goto c
u:
	G = p + 1
	goto v
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = Fn1864(m, d)
	a = m.M
	if s == 0 {
		goto r
	}
	if d == 0 {
		t = s
		goto c
	}
	base.MemoryCopy(m, s, an, d)
	t = s
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	H = n | 3
	I = t
	J = d
	goto h
}
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, v, I, o, as, at, i, w, x, J, K, y, au, L, N int32
	var O, P, Q, z, av, d, R, S, g, j, T, p, q, U, V, A int32
	var W, k, r, s, X, Y, B, h, Z, aa, ab, ac, ad, ae, aw, ax int32
	var ay, l, af, e, C, ag, t, ah, D, c, u, E, ai, aj, F, az int32
	var ak, al, am, an, ao, G, H, ap, aA, f int32
	var n, aB, aq int64
	ar = m.G0
	b = ar - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn252(m, b+8, o)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = at
a:
	E = o
	ai = v
l:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj&7 != 0 {
		goto b
	}
	F = aj + -8
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if ak != 0 {
		goto b
	}
	Fn244(m, b+8)
	a = m.M
b:
	al = ai + -1
	if al != 0 {
		E = E + 4
		ai = al
		goto l
	}
	am = 1
	if I == 0 {
		G = am
		H = u
		goto c
	}
	an = am
	ao = u
m:
	Fn1868(m, o)
	a = m.M
	G = an
	H = ao
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 32
	return
n:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ap = 0
	aA = m.G0
	f = aA - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	aq = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aq | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aq | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1090580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	if n < 0 {
		goto o
	}
	if uint64(n) < 268435456 {
		goto p
	}
	i = Fn1865(m, 56)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	w = i + 8
q:
	x = o
	J = v
r:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K&7 != 0 {
		goto d
	}
	y = K + -8
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	L = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if L != 0 {
		goto d
	}
	Fn244(m, b+8)
	a = m.M
d:
	N = J + -1
	if N != 0 {
		x = x + 4
		J = N
		goto r
	}
	O = 0
	if I != 0 {
		an = O
		ao = w
		goto m
	}
	G = O
	H = w
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(17))<<32 | base.I64_extend_i32_u(b)
	P = b + 8
	Q = 1059658
	z = b + 24
	av = m.G0
	d = av - 16
	m.G0 = d
	if z&1 == 0 {
		goto s
	}
	h = int32(uint32(z) >> 1)
e:
	if h != 0 {
		goto t
	}
u:
	ac = 0
	ad = 1
v:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	aw = Fn91(m, d, 1063220, Q, z)
	a = m.M
	if aw == ae {
		goto w
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	w = base.I32_wrap_i64(n)<<3 | 1
	goto q
x:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = 6
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = Fn1864(m, l)
	a = m.M
	if C != 0 {
		goto y
	}
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn27(m, ab, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Z = Fn1864(m, h)
	a = m.M
	if Z != 0 {
		ac = h
		ad = Z
		goto v
	}
	aa = h
	ab = 1
	goto f
s:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if R == 0 {
		goto u
	}
	S = 0
	g = R
	j = S
	T = Q
	p = S
z:
	q = T + 1
	if -1 < base.I32_extend8_s(g) {
		goto A
	}
	if g&255 != 128 {
		goto B
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	k = j + U
	r = q + U + 2
	s = p
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 0 {
		g = X
		j = k
		T = r
		p = s
		goto z
	}
	if s&base.B2i32(uint32(k) < 16) != 0 {
		h = 0
		goto e
	}
	Y = 0
	B = k << 1
	if B < Y {
		aa = B
		ab = Y
		goto f
	}
	h = B
	goto e
A:
	W = g & 255
	k = j + W
	r = q + W
	s = p
	goto g
B:
	V = base.I32_rotr(g&3, int32(8))
	A = 2
	k = j
	r = q + int32(uint32(V<<5&1073741824|V<<7)>>29) + int32(uint32(g)>>1)&A + int32(uint32(g)>>(uint(A)%32))&A
	s = base.B2i32(j == 0) | p
	goto g
w:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(P))) = aB
	m.G0 = d + 16
	goto x
C:
	if ay == 0 {
		u = c
		goto a
	}
	Fn1868(m, af)
	a = m.M
	u = c
	goto a
D:
	ag = 0
	if e < ag {
		ah = ag
		goto h
	}
	if e != 0 {
		goto E
	}
	D = 1
i:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto C
y:
	base.MemoryCopy(m, C, int32(1088664), l)
	goto D
G:
	if e == 0 {
		D = t
		goto i
	}
	base.MemoryCopy(m, t, af, e)
	D = t
	goto i
h:
	Fn27(m, ah, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	t = Fn1864(m, e)
	a = m.M
	if t != 0 {
		goto G
	}
	ah = 1
	goto h
F:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, j, g, h, O, P, r, Q, s, R, S, t, T, u, U int32
	var k, v, V, w, W, x, l, y, X, z, Y, A, Z, B, n, aa int32
	var C, i, ab, D, o, E, p, ac, F, G, H, ad, c, ae, d, af int32
	var q, ag, e, I, ah, f int32
	var ai, J, K, L int64
	N = m.G0
	b = N - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&7 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O != 6 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Q + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	u = T + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	if j == 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k&7 != 0 {
		x = k
		goto g
	}
	v = k + -8
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	w = V + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = W
g:
	if uint32(j) < 3 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l&7 != 0 {
		A = l
		goto i
	}
	y = l + -8
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	z = X + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = Y
i:
	Fn405(m, b+8, b+16, x, A)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B&7 != 0 {
		goto b
	}
	n = B + -8
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	C = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if C != 0 {
		goto b
	}
	Fn244(m, b+28)
	a = m.M
b:
	i = Fn1865(m, 56)
	a = m.M
	if i == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = ai
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	D = j
	o = g
k:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if E&7 != 0 {
		goto d
	}
	p = E + -8
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	F = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if F != 0 {
		goto d
	}
	Fn244(m, b+28)
	a = m.M
d:
	G = D + -1
	if G != 0 {
		D = G
		o = o + 4
		goto k
	}
	if P != 0 {
		Fn1868(m, g)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 32
	return
j:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	I = 2
	ah = m.G0
	f = ah - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	L = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1090848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = 1
	ag = m.G0
	e = ag - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	K = base.I64_extend_i32_u(q) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = K | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = K | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G0
	d = ae - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095488
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095500
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = 0
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	J = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1090816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, t, F, i, az, aA, G, H, I, u, aB, d, J, K, g int32
	var j, L, o, p, N, O, v, P, k, q, r, Q, R, w, h, S int32
	var T, U, V, W, X, aC, aD, aE, l, Y, e, x, Z, s, aa, y int32
	var c, ab, ac, aF, ad, ae, aG, aH, af, ag, ah, aI, ai, z, aj, ak int32
	var A, aJ, al, am, an, ao, aK, f, n, B, ap, aq, C, aL, ar, as int32
	var at, au, av, D, E int32
	var aw, aM, aN, aO, aP, ax int64
	ay = m.G0
	b = ay - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn252(m, b+48, i)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = aA
a:
	B = i
	ap = t
m:
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if aq&7 != 0 {
		goto c
	}
	C = aq + -8
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	if ar != 0 {
		goto c
	}
	Fn244(m, b+48)
	a = m.M
c:
	as = ap + -1
	if as != 0 {
		B = B + 4
		ap = as
		goto m
	}
	at = 1
	if F == 0 {
		D = at
		E = n
		goto d
	}
	au = at
	av = n
n:
	Fn1868(m, i)
	a = m.M
	D = au
	E = av
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 80
	return
k:
	ao = 0
	aK = m.G0
	f = aK - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ao
	ax = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ax | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ax | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1090040)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	if aw == 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(17))<<32 | base.I64_extend_i32_u(b+8)
	G = b + 48
	H = 1060463
	I = 16
	u = b + I
	aB = m.G0
	d = aB - I
	m.G0 = d
	if u&1 == 0 {
		goto p
	}
	h = int32(uint32(u) >> 1)
e:
	if h != 0 {
		goto q
	}
r:
	V = 0
	W = 1
s:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	aC = Fn91(m, d, 1063220, H, u)
	a = m.M
	if aC == X {
		goto t
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn254(m, b+48, i)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ac == -1 {
		n = ab
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn616(m, b, b+16)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF != 1 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae == 2 {
		goto v
	}
	if ae != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aG == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = aH
w:
	Fn1868(m, ai)
	a = m.M
b:
	z = i
	aj = t
x:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if ak&7 != 0 {
		goto f
	}
	A = ak + -8
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	al = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	if al != 0 {
		goto f
	}
	Fn244(m, b+48)
	a = m.M
f:
	am = aj + -1
	if am != 0 {
		z = z + 4
		aj = am
		goto x
	}
	an = 0
	if F != 0 {
		au = an
		av = ad
		goto n
	}
	D = an
	E = ad
	goto d
y:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = 6
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = Fn1864(m, l)
	a = m.M
	if x != 0 {
		goto z
	}
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn27(m, U, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	S = Fn1864(m, h)
	a = m.M
	if S != 0 {
		V = h
		W = S
		goto s
	}
	T = h
	U = 1
	goto g
p:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if J == 0 {
		goto r
	}
	K = 0
	g = J
	j = K
	L = H
	o = K
A:
	p = L + 1
	if -1 < base.I32_extend8_s(g) {
		goto B
	}
	if g&255 != 128 {
		goto C
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	k = j + N
	q = p + N + 2
	r = o
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Q != 0 {
		g = Q
		j = k
		L = q
		o = r
		goto A
	}
	if r&base.B2i32(uint32(k) < 16) != 0 {
		h = 0
		goto e
	}
	R = 0
	w = k << 1
	if w < R {
		T = w
		U = R
		goto g
	}
	h = w
	goto e
B:
	P = g & 255
	k = j + P
	q = p + P
	r = o
	goto h
C:
	O = base.I32_rotr(g&3, int32(8))
	v = 2
	k = j
	q = p + int32(uint32(O<<5&1073741824|O<<7)>>29) + int32(uint32(g)>>1)&v + int32(uint32(g)>>(uint(v)%32))&v
	r = base.B2i32(j == 0) | o
	goto h
t:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aD
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(G))) = aM
	m.G0 = d + 16
	goto y
D:
	if aE == 0 {
		n = c
		goto a
	}
	Fn1868(m, Y)
	a = m.M
	n = c
	goto a
E:
	Z = 0
	if e < Z {
		aa = Z
		goto i
	}
	if e != 0 {
		goto F
	}
	y = 1
j:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto D
z:
	base.MemoryCopy(m, x, int32(1089560), l)
	goto E
H:
	if e == 0 {
		y = s
		goto j
	}
	base.MemoryCopy(m, s, Y, e)
	y = s
	goto j
i:
	Fn27(m, aa, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	s = Fn1864(m, e)
	a = m.M
	if s != 0 {
		goto H
	}
	aa = 1
	goto i
G:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn80(m, 1070412, 43, 1090056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == 0 {
		goto I
	}
	m.T0[ah].(func(*base.Module, int32))(m, af)
	a = m.M
I:
	aI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aI == 0 {
		goto b
	}
	ai = af
	goto w
}
func Fn913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, L, b, f, N, O, d, P, Q, R, x, y, z, A, B, g int32
	var S, T, e, U, V, W, C, D, k, o, h, i, p, X, E, Y int32
	var l, q, r, F, j, s, Z, G, aa, n, t, u, H, c, ab, ac int32
	var ad, ae, v int32
	var I, J, K int64
	w = 0
	L = m.G0
	b = L - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch f & 7 {
	default:
	case 1:
		goto e
	case 2, 3, 4:
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	switch N {
	default:
	case 1:
		z = 0
		A = w
		B = w
		goto f
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = Q
	y = R
g:
	z = 1
	A = x
	B = y
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch g & 7 {
	default:
	case 1:
		goto h
	case 2, 3, 4:
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	switch S {
	default:
	case 1:
		goto i
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = W
	D = V
j:
	if z != 0 {
		goto k
	}
i:
	Fn812(m, b, l0)
	a = m.M
	Fn812(m, b+16, l1)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if k == o {
		goto l
	}
	c = base.B2i32(o < k) - base.B2i32(k < o)
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn1868(m, ac)
		a = m.M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad == 0 {
		v = c
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1868(m, ae)
	a = m.M
	v = c
d:
	m.G0 = b + 32
	return v
b:
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095456
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = f >> 31
	y = f >> 3
	goto g
k:
	I = 32
	J = base.I64_extend_i32_u(A)<<(uint(I)%64) | base.I64_extend_i32_u(B)
	K = base.I64_extend_i32_u(D)<<(uint(I)%64) | base.I64_extend_i32_u(C)
	v = base.B2i32(K < J) - base.B2i32(J < K)
	goto d
c:
	T = m.G0
	e = T - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1095456
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = g >> 3
	D = g >> 31
	goto j
l:
	h = 0
	switch k {
	default:
	case 1:
		c = h
		goto a
	case 2:
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == p {
		goto n
	}
	c = base.B2i32(uint32(p) < uint32(i)) - base.B2i32(uint32(i) < uint32(p))
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == s {
		goto o
	}
	c = base.B2i32(uint32(s) < uint32(j)) - base.B2i32(uint32(j) < uint32(s))
	goto a
n:
	if i == 0 {
		c = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = -4
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = i << 2
p:
	q = *(*int32)(unsafe.Add(a, uint32(Y+E+l)))
	r = *(*int32)(unsafe.Add(a, uint32(X+E+l)))
	if q != r {
		goto q
	}
	F = l + -4
	if F == 0 {
		c = h
		goto a
	}
	l = F
	goto p
q:
	c = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
	goto a
o:
	if j == 0 {
		c = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = -4
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = j << 2
r:
	t = *(*int32)(unsafe.Add(a, uint32(aa+G+n)))
	u = *(*int32)(unsafe.Add(a, uint32(Z+G+n)))
	if t != u {
		goto s
	}
	H = n + -4
	if H == 0 {
		c = h
		goto a
	}
	n = H
	goto r
s:
	c = base.B2i32(uint32(u) < uint32(t)) - base.B2i32(uint32(t) < uint32(u))
	goto a
}
func Fn931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, W, t, X, u, v, h, Y, i, f, w, x, y, z, A, B int32
	var j, k, l, C, n, Z, aa, g, D, b, E, F, G, H, I, J int32
	var o, p, K, ab, ac, L, N, q, r, O, P, c, d, e int32
	var Q, R, S, T, U, V int64
	s = 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W != -1 {
		goto b
	}
	t = 0
	c = s
	d = t
	e = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X == -1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto d
	}
	Fn92(m, 1083036, 81, 1097820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(n+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(n+4)))
	g = int32(uint32(Z-aa) >> 2)
	D = u << 5
	if D != 32 {
		goto e
	}
	c = s
	d = g
	e = g
	goto a
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		h = 1
		c = h
		d = h
		e = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = 1
	f = Y + 28
	w = i
	x = i
	y = i
	z = v
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	Q = base.I64_extend_i32_u(int32(uint32(A-B) >> 2))
	R = base.I64_extend_i32_u(x) * Q
	if base.I32_wrap_i64(int64(uint64(R)>>32)) != 0 {
		goto g
	}
	j = base.I32_wrap_i64(R)
h:
	if w&1 != 0 {
		goto i
	}
	k = base.B2i32(A == B)
	l = 0
j:
	C = z + -1
	if C != 0 {
		f = f + 32
		w = k
		x = j
		y = l
		z = C
		goto f
	}
	c = k
	d = j
	e = l
	goto a
g:
	j = -1
	goto h
i:
	S = base.I64_extend_i32_u(y) * Q
	k = base.B2i32(base.I32_wrap_i64(int64(uint64(S)>>32)) == 0)
	l = base.I32_wrap_i64(S)
	goto j
e:
	b = n + 60
	E = 1
	F = g
	G = g
	H = int32(uint32(D+-32) >> 5)
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	T = base.I64_extend_i32_u(int32(uint32(I-J) >> 2))
	U = base.I64_extend_i32_u(F) * T
	if base.I32_wrap_i64(int64(uint64(U)>>32)) != 0 {
		goto l
	}
	o = base.I32_wrap_i64(U)
m:
	if E&1 != 0 {
		goto n
	}
	p = 0
	K = base.B2i32(I == J)
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b+-16)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+-24)))
	L = int32(uint32(ab-ac) >> 2)
	N = o + L
	if uint32(N) < uint32(o) {
		goto p
	}
	q = N
q:
	r = L + p
	O = K & base.B2i32(uint32(p) <= uint32(r))
	P = H + -1
	if P != 0 {
		b = b + 32
		E = O
		F = q
		G = r
		H = P
		goto k
	}
	c = O
	d = q
	e = r
	goto a
l:
	o = -1
	goto m
n:
	V = base.I64_extend_i32_u(G) * T
	p = base.I32_wrap_i64(V)
	K = base.B2i32(base.I32_wrap_i64(int64(uint64(V)>>32)) == 0)
	goto o
p:
	q = -1
	goto q
}
func Fn938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, i, f, g, j, k, w, l, n, x, o, y, p, z, A int32
	var B, C, D, E, c, q, e, r, s, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, d, t, h, S, T, U, V, u int32
	var W, X, Y, Z int64
	v = m.G0
	b = v - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i+8)))
	g = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, 1070668, j)
	a = m.M
	if f != 0 {
		if n != 0 {
			c = j
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				E = Fn939(m, g, l1)
				a = m.M
				c = E
			} else {
				o = 1
				y = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, 1069014, o)
				a = m.M
				if y != 0 {
					c = o
				} else {
					W = *(*int64)(unsafe.Add(a, uint32(l1)))
					p = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
					*(*int64)(unsafe.Add(a, uint32(b))) = W
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
					X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					z = Fn939(m, g, b+16)
					a = m.M
					if z != 0 {
						c = p
					} else {
						A = *(*int32)(unsafe.Add(a, uint32(b)+16))
						B = *(*int32)(unsafe.Add(a, uint32(b)+20))
						C = *(*int32)(unsafe.Add(a, uint32(B)+12))
						D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 1069007, 2)
						a = m.M
						c = D
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			q = 40
			e = g + q
			r = f*q + -40
			s = c
			for {
				if s&1 == 0 {
					F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if F&128 == 0 {
						N = *(*int32)(unsafe.Add(a, uint32(l1)))
						O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						P = *(*int32)(unsafe.Add(a, uint32(O)+12))
						Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 1069000, 2)
						a = m.M
						if Q != 0 {
							d = 1
						} else {
							R = Fn939(m, e, l1)
							a = m.M
							d = R
						}
					} else {
						Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						G = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(G)
						*(*int64)(unsafe.Add(a, uint32(b))) = Z
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						H = Fn939(m, e, b+16)
						a = m.M
						if H == 0 {
							I = *(*int32)(unsafe.Add(a, uint32(b)+16))
							J = *(*int32)(unsafe.Add(a, uint32(b)+20))
							K = *(*int32)(unsafe.Add(a, uint32(J)+12))
							L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 1069007, 2)
							a = m.M
							d = L
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				t = r + -40
				if t != 0 {
					e = e + 40
					r = t
					s = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = n
	}
	if h != 0 {
		u = 1
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l1)))
		T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		U = *(*int32)(unsafe.Add(a, uint32(T)+12))
		V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 1069015, 1)
		a = m.M
		u = V
	}
	m.G0 = b + 32
	return u
}
func Fn950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, g, b, c, p, h, q, r, s, d, t, i, u, v, w int32
	var x, y, z, j, k, l, e, A, B, C, D, E, F, G, H, I int32
	var f int32
	n = 0
	o = m.G0
	g = 80
	b = o - g
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1099984
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1099968
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1099952
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1099936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1099920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1098856
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1098768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 5
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 1084505, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	d = 1069512
	t = Fn102(m, b+72, 1084510, 2, b+12, d)
	a = m.M
	i = 4
	u = Fn102(m, t, 1084512, i, b+20, d)
	a = m.M
	v = Fn102(m, u, 1084516, 9, b+28, d)
	a = m.M
	w = Fn102(m, v, 1084525, i, b+36, d)
	a = m.M
	x = Fn102(m, w, 1100000, 13, b+44, d)
	a = m.M
	y = Fn102(m, x, 1084541, 10, b+52, d)
	a = m.M
	z = Fn102(m, y, 1084551, h, b+60, d)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	l = j | k
	if j != 1 {
		f = l
	} else {
		if k&1 != 0 {
			f = l
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(z)))
			A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
			if A&128 != 0 {
				F = *(*int32)(unsafe.Add(a, uint32(e)))
				G = *(*int32)(unsafe.Add(a, uint32(e)+4))
				H = *(*int32)(unsafe.Add(a, uint32(G)+12))
				I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 1068996, 1)
				a = m.M
				f = I
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(e)))
				C = *(*int32)(unsafe.Add(a, uint32(e)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 1069373, 2)
				a = m.M
				f = E
			}
		}
	}
	m.G0 = b + 80
	return f & 1
}
func Fn954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, al, b, am, F, an, G, ao, H, ap, aq, ar, n, as, I, c int32
	var at, i, au, o, J, av, g, K, L, N, O, u, P, aw, p, Q int32
	var v, w, x, ax, ay, R, az, aA, y, S, T, U, aB, j, z, aC int32
	var aD, aE, V, q, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, W, r int32
	var aO, d, aP, k, aQ, s, X, aR, h, Y, Z, aa, ab, A, ac, aS int32
	var t, ad, B, C, D, aT, aU, ae, aV, aW, E, af, ag, ah, aX, l int32
	var aY, aZ, a0, a1, ai, a2, a3, a4, a5, aj, a6, f, a7 int32
	var a8, a9 int64
	ak = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(F+8)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, 1070667, H)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(H)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(ak)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = Fn1865(m, 56)
	a = m.M
	if n == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)+776))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = as
	I = 8
	*(*int32)(unsafe.Add(a, uint32(n))) = G + I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	c = b + I
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = at
j:
	if i == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == au {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 16
	U = i
l:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB + -1
	j = U
a:
	if j == 0 {
		goto m
	}
	z = j
n:
	aC = Fn108(m, b, z, 1098856)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aD != 0 {
		r = 1
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if aE == 0 {
		goto o
	}
	V = z + 12
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if aF&128 != 0 {
		goto p
	}
	aG = Fn932(m, V, q)
	a = m.M
	if aG != 0 {
		r = 1
		goto b
	}
q:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(W)
	r = W
b:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(r)
	d = b + 8
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = aP
r:
	if k == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == aQ {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k + 16
	ah = k
t:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX + -1
	l = ah
c:
	if l != 0 {
		z = l
		goto n
	}
m:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn1868(m, aZ)
		a = m.M
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a0 != 0 {
		aj = 1
		goto u
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if a1 == 1 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, 1068996, 1)
	a = m.M
	aj = a5
u:
	m.G0 = b + 64
	return aj
i:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == o {
		j = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = J
	K = av
f:
	L = g << 3
	N = K + L
	O = N + -4
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	if u == 0 {
		goto w
	}
	P = base.I32_ctz(u)
	*(*int32)(unsafe.Add(a, uint32(O))) = u & base.I32_rotl(int32(-2), P)
	aw = *(*int32)(unsafe.Add(a, uint32(N+-8)))
	p = aw + P*24
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q == 2 {
		goto x
	}
	switch Q {
	default:
	case 1:
		goto y
	}
	U = p + 8
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto d
x:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(R)+776))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != aA {
		goto z
	}
	Fn404(m, c)
	a = m.M
z:
	y = g + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = S + L
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(T))) = R + 8
	if y == 0 {
		j = o
		goto a
	}
	g = y
	K = S
	goto f
y:
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	ax = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x + ay<<4
	i = x
	goto j
w:
	v = g + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v == 0 {
		j = o
		goto a
	}
	g = v
	goto f
g:
	r = 1
	goto b
A:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, aK, 1069007, 2)
	a = m.M
	if aN == 0 {
		goto q
	}
	goto g
o:
	aI = m.G0
	e = aI - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1069148
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1069196
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1069424
	a8 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 36
	aH = Fn932(m, V, b+48)
	a = m.M
	if aH == 0 {
		goto A
	}
	goto g
e:
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == s {
		l = s
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = X
	Y = aR
h:
	Z = h << 3
	aa = Y + Z
	ab = aa + -4
	A = *(*int32)(unsafe.Add(a, uint32(ab)))
	if A == 0 {
		goto B
	}
	ac = base.I32_ctz(A)
	*(*int32)(unsafe.Add(a, uint32(ab))) = A & base.I32_rotl(int32(-2), ac)
	aS = *(*int32)(unsafe.Add(a, uint32(aa+-8)))
	t = aS + ac*24
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if ad == 2 {
		goto C
	}
	switch ad {
	default:
	case 1:
		goto D
	}
	ah = t + 8
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto e
C:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ae)+776))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != aW {
		goto E
	}
	Fn404(m, d)
	a = m.M
E:
	E = h + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = af + Z
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae + 8
	if E == 0 {
		l = s
		goto c
	}
	h = E
	Y = af
	goto h
D:
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	aT = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D + aU<<4
	k = D
	goto r
B:
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	if B == 0 {
		l = s
		goto c
	}
	h = B
	goto h
v:
	a6 = m.G0
	f = a6 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1069016
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1069212
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, al, b, am, F, an, G, ao, H, ap, aq, ar, n, as, I, c int32
	var at, i, au, o, J, av, g, K, L, N, O, u, P, aw, p, Q int32
	var v, w, x, ax, ay, R, az, aA, y, S, T, U, aB, j, z, aC int32
	var aD, aE, V, q, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, W, r int32
	var aO, d, aP, k, aQ, s, X, aR, h, Y, Z, aa, ab, A, ac, aS int32
	var t, ad, B, C, D, aT, aU, ae, aV, aW, E, af, ag, ah, aX, l int32
	var aY, aZ, a0, a1, ai, a2, a3, a4, a5, aj, a6, f, a7 int32
	var a8, a9 int64
	ak = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(F+8)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, 1070667, H)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(H)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(ak)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = Fn1865(m, 56)
	a = m.M
	if n == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)+520))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = as
	I = 8
	*(*int32)(unsafe.Add(a, uint32(n))) = G + I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	c = b + I
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = at
j:
	if i == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == au {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 8
	U = i
l:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB + -1
	j = U
a:
	if j == 0 {
		goto m
	}
	z = j
n:
	aC = Fn108(m, b, z, 1099716)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aD != 0 {
		r = 1
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if aE == 0 {
		goto o
	}
	V = z + 4
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if aF&128 != 0 {
		goto p
	}
	aG = Fn932(m, V, q)
	a = m.M
	if aG != 0 {
		r = 1
		goto b
	}
q:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(W)
	r = W
b:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(r)
	d = b + 8
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = aP
r:
	if k == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == aQ {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k + 8
	ah = k
t:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX + -1
	l = ah
c:
	if l != 0 {
		z = l
		goto n
	}
m:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn1868(m, aZ)
		a = m.M
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a0 != 0 {
		aj = 1
		goto u
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if a1 == 1 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, 1068996, 1)
	a = m.M
	aj = a5
u:
	m.G0 = b + 64
	return aj
i:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == o {
		j = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = J
	K = av
f:
	L = g << 3
	N = K + L
	O = N + -4
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	if u == 0 {
		goto w
	}
	P = base.I32_ctz(u)
	*(*int32)(unsafe.Add(a, uint32(O))) = u & base.I32_rotl(int32(-2), P)
	aw = *(*int32)(unsafe.Add(a, uint32(N+-8)))
	p = aw + P<<4
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q == 2 {
		goto x
	}
	switch Q {
	default:
	case 1:
		goto y
	}
	U = p + 8
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto d
x:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(R)+520))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != aA {
		goto z
	}
	Fn404(m, c)
	a = m.M
z:
	y = g + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = S + L
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(T))) = R + 8
	if y == 0 {
		j = o
		goto a
	}
	g = y
	K = S
	goto f
y:
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	ax = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x + ay<<3
	i = x
	goto j
w:
	v = g + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v == 0 {
		j = o
		goto a
	}
	g = v
	goto f
g:
	r = 1
	goto b
A:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, aK, 1069007, 2)
	a = m.M
	if aN == 0 {
		goto q
	}
	goto g
o:
	aI = m.G0
	e = aI - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1069148
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1069196
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1069424
	a8 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 36
	aH = Fn932(m, V, b+48)
	a = m.M
	if aH == 0 {
		goto A
	}
	goto g
e:
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == s {
		l = s
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = X
	Y = aR
h:
	Z = h << 3
	aa = Y + Z
	ab = aa + -4
	A = *(*int32)(unsafe.Add(a, uint32(ab)))
	if A == 0 {
		goto B
	}
	ac = base.I32_ctz(A)
	*(*int32)(unsafe.Add(a, uint32(ab))) = A & base.I32_rotl(int32(-2), ac)
	aS = *(*int32)(unsafe.Add(a, uint32(aa+-8)))
	t = aS + ac<<4
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if ad == 2 {
		goto C
	}
	switch ad {
	default:
	case 1:
		goto D
	}
	ah = t + 8
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto e
C:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ae)+520))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != aW {
		goto E
	}
	Fn404(m, d)
	a = m.M
E:
	E = h + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = af + Z
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae + 8
	if E == 0 {
		l = s
		goto c
	}
	h = E
	Y = af
	goto h
D:
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	aT = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D + aU<<3
	k = D
	goto r
B:
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	if B == 0 {
		l = s
		goto c
	}
	h = B
	goto h
v:
	a6 = m.G0
	f = a6 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1069016
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1069212
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, i, f, g, j, k, v, l, n, w, o, x, p, y, z int32
	var A, B, C, D, c, e, q, r, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, d, s, h, R, S, T, U, t int32
	var V, W, X, Y int64
	u = m.G0
	b = u - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i+4)))
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(v)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, 1070668, j)
	a = m.M
	if f != 0 {
		if n != 0 {
			c = j
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				D = Fn932(m, g, l1)
				a = m.M
				c = D
			} else {
				o = 1
				x = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, 1069014, o)
				a = m.M
				if x != 0 {
					c = o
				} else {
					V = *(*int64)(unsafe.Add(a, uint32(l1)))
					p = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
					*(*int64)(unsafe.Add(a, uint32(b))) = V
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
					W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					y = Fn932(m, g, b+16)
					a = m.M
					if y != 0 {
						c = p
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(b)+16))
						A = *(*int32)(unsafe.Add(a, uint32(b)+20))
						B = *(*int32)(unsafe.Add(a, uint32(A)+12))
						C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 1069007, 2)
						a = m.M
						c = C
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			q = f<<2 + -4
			r = c
			for {
				if r&1 == 0 {
					E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if E&128 == 0 {
						L = *(*int32)(unsafe.Add(a, uint32(l1)))
						N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						O = *(*int32)(unsafe.Add(a, uint32(N)+12))
						P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 1069000, 2)
						a = m.M
						if P != 0 {
							d = 1
						} else {
							Q = Fn932(m, e, l1)
							a = m.M
							d = Q
						}
					} else {
						X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						F = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(F)
						*(*int64)(unsafe.Add(a, uint32(b))) = Y
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						G = Fn932(m, e, b+16)
						a = m.M
						if G == 0 {
							H = *(*int32)(unsafe.Add(a, uint32(b)+16))
							I = *(*int32)(unsafe.Add(a, uint32(b)+20))
							J = *(*int32)(unsafe.Add(a, uint32(I)+12))
							K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 1069007, 2)
							a = m.M
							d = K
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -4
				if s != 0 {
					e = e + 4
					q = s
					r = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = n
	}
	if h != 0 {
		t = 1
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		T = *(*int32)(unsafe.Add(a, uint32(S)+12))
		U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 1069015, 1)
		a = m.M
		t = U
	}
	m.G0 = b + 32
	return t
}
func Fn966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, U, c, B, d, C, e, f, q, D, V, E, r, F, W, G int32
	var H, I, s, J, K, g, L, X, N, O, Y, Z, aa, ab, ac, t int32
	var ad, u, v, ae, P, af, ag, w, ah, Q, x, ai, R, y, aj, S int32
	var z, ak, T, h, i, j, k, l, n, o int32
	var A, al, p int64
	b = 0
	A = 0
	U = m.G0
	c = U - 32
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch B {
	default:
	case 1:
		goto c
	case 2:
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	h = d
	i = b
	j = b
	k = b
	l = b
	n = b
	o = b
	p = A
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	P = ae + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if P == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = ah + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	if Q == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	R = ai + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	if R == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	S = aj + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	T = ak + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	if T == 0 {
		goto a
	}
	h = w
	i = z
	j = v
	k = af
	l = x
	n = y
	o = ag
	p = A
	goto b
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ad + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto a
	}
	h = b
	i = b
	j = t
	k = b
	l = u
	n = b
	o = b
	p = A
	goto b
e:
	if d == 1 {
		J = 0
		goto f
	}
	C = 0
	e = l1 + 16
	f = c + 8
g:
	q = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	if q&7 != 0 {
		goto h
	}
	D = q + -8
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	E = V + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E == 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(f+-4))) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r&7 != 0 {
		goto i
	}
	F = r + -8
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	G = W + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G == 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	H = 8
	I = e + H
	s = C + 2
	if d&-2 != s {
		C = s
		e = I
		f = f + H
		goto g
	}
	if d&1 == 0 {
		O = I
		goto j
	}
	J = s
f:
	K = J << 2
	g = *(*int32)(unsafe.Add(a, uint32(l1+12+K)))
	if g&7 != 0 {
		goto k
	}
	L = g + -8
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	N = X + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N == 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c|4+K))) = g
	O = g
j:
	al = *(*int64)(unsafe.Add(a, uint32(c)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = d
	i = aa
	j = O
	k = Y
	l = ac
	n = ab
	o = Z
	p = al
	goto b
}
func Fn1023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, g, b, c, p, h, q, r, s, d, t, i, u, v, w int32
	var x, y, z, j, k, l, e, A, B, C, D, E, F, G, H, I int32
	var f int32
	n = 0
	o = m.G0
	g = 80
	b = o - g
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1099984
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1099968
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1099952
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1099936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1099920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1098856
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1098768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 5
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 1084505, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	d = 1069512
	t = Fn102(m, b+72, 1084510, 2, b+12, d)
	a = m.M
	i = 4
	u = Fn102(m, t, 1084512, i, b+20, d)
	a = m.M
	v = Fn102(m, u, 1084516, 9, b+28, d)
	a = m.M
	w = Fn102(m, v, 1084525, i, b+36, d)
	a = m.M
	x = Fn102(m, w, 1100000, 13, b+44, d)
	a = m.M
	y = Fn102(m, x, 1084541, 10, b+52, d)
	a = m.M
	z = Fn102(m, y, 1084551, h, b+60, d)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	l = j | k
	if j != 1 {
		f = l
	} else {
		if k&1 != 0 {
			f = l
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(z)))
			A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
			if A&128 != 0 {
				F = *(*int32)(unsafe.Add(a, uint32(e)))
				G = *(*int32)(unsafe.Add(a, uint32(e)+4))
				H = *(*int32)(unsafe.Add(a, uint32(G)+12))
				I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 1068996, 1)
				a = m.M
				f = I
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(e)))
				C = *(*int32)(unsafe.Add(a, uint32(e)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 1069373, 2)
				a = m.M
				f = E
			}
		}
	}
	m.G0 = b + 80
	return f & 1
}
func Fn1024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, e, h, i, j, v, k, l, w, n, x, o, y, z, A int32
	var B, C, D, c, p, f, q, r, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, d, s, g, R, S, T, U, t int32
	var V, W, X, Y int64
	u = m.G0
	b = u - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 1070668, i)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		if l != 0 {
			c = i
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				D = Fn941(m, b+12, l1)
				a = m.M
				c = D
			} else {
				n = 1
				x = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 1069014, n)
				a = m.M
				if x != 0 {
					c = n
				} else {
					V = *(*int64)(unsafe.Add(a, uint32(l1)))
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(o)
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
					W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
					y = Fn941(m, b+12, b+32)
					a = m.M
					if y != 0 {
						c = o
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(b)+32))
						A = *(*int32)(unsafe.Add(a, uint32(b)+36))
						B = *(*int32)(unsafe.Add(a, uint32(A)+12))
						C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 1069007, 2)
						a = m.M
						c = C
					}
				}
			}
		}
		if e == 1 {
			g = c
		} else {
			p = 24
			f = h + p
			q = e*p + -24
			r = c
			for {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
				if r&1 == 0 {
					E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if E&128 == 0 {
						L = *(*int32)(unsafe.Add(a, uint32(l1)))
						N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						O = *(*int32)(unsafe.Add(a, uint32(N)+12))
						P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 1069000, 2)
						a = m.M
						if P != 0 {
							d = 1
						} else {
							Q = Fn941(m, b+12, l1)
							a = m.M
							d = Q
						}
					} else {
						X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						F = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(F)
						*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
						*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
						G = Fn941(m, b+12, b+32)
						a = m.M
						if G == 0 {
							H = *(*int32)(unsafe.Add(a, uint32(b)+32))
							I = *(*int32)(unsafe.Add(a, uint32(b)+36))
							J = *(*int32)(unsafe.Add(a, uint32(I)+12))
							K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 1069007, 2)
							a = m.M
							d = K
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -24
				if s != 0 {
					f = f + 24
					q = s
					r = d
					continue
				}
				break
				break
			}
			g = d
		}
	} else {
		g = l
	}
	if g != 0 {
		t = 1
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		T = *(*int32)(unsafe.Add(a, uint32(S)+12))
		U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 1069015, 1)
		a = m.M
		t = U
	}
	m.G0 = b + 48
	return t
}
func Fn1025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, b, k, W, X, l, Y, Z, aa, aE, ab, aF, ac, ad, i, aG int32
	var c, n, ae, aH, o, af, aI, p, aJ, q, ag, aK, r, aL, s, aM int32
	var aN, aO, aP, aQ, d, t, ah, aR, u, ai, aS, v, aT, w, aj, aU int32
	var x, aV, y, e, z, ak, al, aW, aX, am, j, aY, f, A, an, aZ int32
	var B, ao, a0, C, a1, D, ap, a2, E, a3, F, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, g, G, aq, bd, H, ar, be, I, bf, J, as, bg int32
	var K, bh, L, h, at, N, bi, bj, bk, bl, au int32
	var bm, bn, O, av, bo, P, aw, bp, Q, ax, bq, R, ay, br, bs, bt int64
	var S, az, bu, T, aA, bv, U, aB, bw, V, aC int64
	aD = m.G0
	b = aD - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, l, 1070668, X)
	a = m.M
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
		if aa != 0 {
			e = X
		} else {
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if aE&128 == 0 {
				aQ = m.G0
				d = aQ - 16
				m.G0 = d
				t = *(*int32)(unsafe.Add(a, uint32(b+12)))
				ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				if ah&33554432 != 0 {
					bp = *(*int64)(unsafe.Add(a, uint32(t)))
					u = 0
					Q = bp
					for {
						ai = 15
						aS = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q)&ai)+uint32(_consts[3]))))
						*(*uint8)(unsafe.Add(a, uint32(d+u+ai))) = uint8(aS)
						v = u + -1
						ax = int64(uint64(Q) >> 4)
						if ax != 0 {
							u = v
							Q = ax
							continue
						}
						break
						break
					}
					aT = Fn109(m, l1, 1, 1074381, 2, d+v+16, 0-v)
					a = m.M
					y = aT
				} else {
					if ah&67108864 != 0 {
						bq = *(*int64)(unsafe.Add(a, uint32(t)))
						w = 0
						R = bq
						for {
							aj = 15
							aU = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(R)&aj)+uint32(_consts[4]))))
							*(*uint8)(unsafe.Add(a, uint32(d+w+aj))) = uint8(aU)
							x = w + -1
							ay = int64(uint64(R) >> 4)
							if ay != 0 {
								w = x
								R = ay
								continue
							}
							break
							break
						}
						aV = Fn109(m, l1, 1, 1074381, 2, d+x+16, 0-x)
						a = m.M
						y = aV
					} else {
						aR = Fn89(m, t, l1)
						a = m.M
						y = aR
					}
				}
				m.G0 = d + 16
				e = y
			} else {
				ab = 1
				aF = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, l, 1069014, ab)
				a = m.M
				if aF != 0 {
					e = ab
				} else {
					ac = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ac)
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
					bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
					ad = 16
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + ad
					i = b + 32
					aG = m.G0
					c = aG - ad
					m.G0 = c
					n = *(*int32)(unsafe.Add(a, uint32(b+12)))
					ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
					if ae&33554432 != 0 {
						bn = *(*int64)(unsafe.Add(a, uint32(n)))
						o = 0
						O = bn
						for {
							af = 15
							aI = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&af)+uint32(_consts[3]))))
							*(*uint8)(unsafe.Add(a, uint32(c+o+af))) = uint8(aI)
							p = o + -1
							av = int64(uint64(O) >> 4)
							if av != 0 {
								o = p
								O = av
								continue
							}
							break
							break
						}
						aJ = Fn109(m, i, 1, 1074381, 2, c+p+16, 0-p)
						a = m.M
						s = aJ
					} else {
						if ae&67108864 != 0 {
							bo = *(*int64)(unsafe.Add(a, uint32(n)))
							q = 0
							P = bo
							for {
								ag = 15
								aK = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&ag)+uint32(_consts[4]))))
								*(*uint8)(unsafe.Add(a, uint32(c+q+ag))) = uint8(aK)
								r = q + -1
								aw = int64(uint64(P) >> 4)
								if aw != 0 {
									q = r
									P = aw
									continue
								}
								break
								break
							}
							aL = Fn109(m, i, 1, 1074381, 2, c+r+16, 0-r)
							a = m.M
							s = aL
						} else {
							aH = Fn89(m, n, i)
							a = m.M
							s = aH
						}
					}
					m.G0 = c + 16
					if s != 0 {
						e = ac
					} else {
						aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
						aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
						aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
						aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, 1069007, 2)
						a = m.M
						e = aP
					}
				}
			}
		}
		if k == 1 {
			N = e
		} else {
			z = W + 8
			ak = k<<3 + -8
			al = e
			for {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
				if al&1 == 0 {
					aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if aW&128 == 0 {
						a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
						a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
						bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a8, 1069000, 2)
						a = m.M
						if bb != 0 {
							h = 1
						} else {
							bc = m.G0
							g = bc - 16
							m.G0 = g
							G = *(*int32)(unsafe.Add(a, uint32(b+12)))
							aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
							if aq&33554432 != 0 {
								bv = *(*int64)(unsafe.Add(a, uint32(G)))
								H = 0
								U = bv
								for {
									ar = 15
									be = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(U)&ar)+uint32(_consts[3]))))
									*(*uint8)(unsafe.Add(a, uint32(g+H+ar))) = uint8(be)
									I = H + -1
									aB = int64(uint64(U) >> 4)
									if aB != 0 {
										H = I
										U = aB
										continue
									}
									break
									break
								}
								bf = Fn109(m, l1, 1, 1074381, 2, g+I+16, 0-I)
								a = m.M
								L = bf
							} else {
								if aq&67108864 != 0 {
									bw = *(*int64)(unsafe.Add(a, uint32(G)))
									J = 0
									V = bw
									for {
										as = 15
										bg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(V)&as)+uint32(_consts[4]))))
										*(*uint8)(unsafe.Add(a, uint32(g+J+as))) = uint8(bg)
										K = J + -1
										aC = int64(uint64(V) >> 4)
										if aC != 0 {
											J = K
											V = aC
											continue
										}
										break
										break
									}
									bh = Fn109(m, l1, 1, 1074381, 2, g+K+16, 0-K)
									a = m.M
									L = bh
								} else {
									bd = Fn89(m, G, l1)
									a = m.M
									L = bd
								}
							}
							m.G0 = g + 16
							h = L
						}
					} else {
						br = *(*int64)(unsafe.Add(a, uint32(l1)))
						aX = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aX)
						*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
						bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
						am = 16
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + am
						j = b + 32
						aY = m.G0
						f = aY - am
						m.G0 = f
						A = *(*int32)(unsafe.Add(a, uint32(b+12)))
						an = *(*int32)(unsafe.Add(a, uint32(j)+8))
						if an&33554432 != 0 {
							bt = *(*int64)(unsafe.Add(a, uint32(A)))
							B = 0
							S = bt
							for {
								ao = 15
								a0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(S)&ao)+uint32(_consts[3]))))
								*(*uint8)(unsafe.Add(a, uint32(f+B+ao))) = uint8(a0)
								C = B + -1
								az = int64(uint64(S) >> 4)
								if az != 0 {
									B = C
									S = az
									continue
								}
								break
								break
							}
							a1 = Fn109(m, j, 1, 1074381, 2, f+C+16, 0-C)
							a = m.M
							F = a1
						} else {
							if an&67108864 != 0 {
								bu = *(*int64)(unsafe.Add(a, uint32(A)))
								D = 0
								T = bu
								for {
									ap = 15
									a2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(T)&ap)+uint32(_consts[4]))))
									*(*uint8)(unsafe.Add(a, uint32(f+D+ap))) = uint8(a2)
									E = D + -1
									aA = int64(uint64(T) >> 4)
									if aA != 0 {
										D = E
										T = aA
										continue
									}
									break
									break
								}
								a3 = Fn109(m, j, 1, 1074381, 2, f+E+16, 0-E)
								a = m.M
								F = a3
							} else {
								aZ = Fn89(m, A, j)
								a = m.M
								F = aZ
							}
						}
						m.G0 = f + 16
						if F == 0 {
							a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
							a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
							a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
							a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a4, 1069007, 2)
							a = m.M
							h = a7
						} else {
							h = 1
						}
					}
				} else {
					h = 1
				}
				at = ak + -8
				if at != 0 {
					z = z + 8
					ak = at
					al = h
					continue
				}
				break
				break
			}
			N = h
		}
	} else {
		N = aa
	}
	if N != 0 {
		au = 1
	} else {
		bi = *(*int32)(unsafe.Add(a, uint32(l1)))
		bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
		bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, bi, 1069015, 1)
		a = m.M
		au = bl
	}
	m.G0 = b + 48
	return au
}
func Fn1027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, o, f, g, t, p, d, q, h, u, v, i, w, x, y int32
	var j, z, A, B, C, D, E, F, G, H, e, r, k, I, J, l int32
	var K, L, N, n, O, P, Q, R, S, T, U, V, W, c int32
	var X, Y int64
	s = m.G0
	b = s - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = o + 4
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if t != g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	p = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	u = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 1100110, 3)
	a = m.M
	if u != 0 {
		c = p
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v&128 != 0 {
		goto e
	}
	i = 1
	w = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069010, i)
	a = m.M
	if w != 0 {
		c = i
		goto a
	}
	x = Fn946(m, b+12, l1)
	a = m.M
	if x == 0 {
		goto c
	}
	c = i
a:
	m.G0 = b + 48
	return c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(r)+12))
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, e, 1100108, 2)
	a = m.M
	if I != 0 {
		c = g
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if J&128 != 0 {
		goto f
	}
	l = 1
	K = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, e, 1069010, l)
	a = m.M
	if K != 0 {
		c = l
		goto a
	}
	L = Fn932(m, f, l1)
	a = m.M
	if L == 0 {
		goto b
	}
	c = l
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 1069009, 1)
	a = m.M
	c = H
	goto a
e:
	y = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069011, 2)
	a = m.M
	if y != 0 {
		c = p
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 19
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	z = Fn946(m, b+12, b+32)
	a = m.M
	if z != 0 {
		c = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 1069007, 2)
	a = m.M
	if D != 0 {
		c = j
		goto a
	}
	goto c
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 1069009, 1)
	a = m.M
	c = W
	goto a
f:
	N = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, e, 1069011, 2)
	a = m.M
	if N != 0 {
		c = g
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	O = Fn932(m, f, b+32)
	a = m.M
	if O != 0 {
		c = n
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 1069007, 2)
	a = m.M
	if S != 0 {
		c = n
		goto a
	}
	goto b
	goto b
}
func Fn1091(m *base.Module, l0 int32) {
	a := m.M
	var ac, ad, n, o, e, p, b, q, r, s, h, t, ae, u, v, w int32
	var i, x, af, y, ag, z, A, B, j, C, ah, D, E, f, F, G int32
	var H, d, ai, aj, I, ak, al, J, K, L, c, N, O, P, k, Q int32
	var R, am, l, S, T, U, g, V, W, X, Y, an, Z, ao, aa, ab int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ac != 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Fn1868(m, ad)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + -1
	if o != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == -1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p + -1
	if p != 1 {
		goto a
	}
	Fn1867(m, e)
	a = m.M
a:
	b = l0 + 24
	Fn1077(m, b)
	a = m.M
	Fn1077(m, l0+64)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r == 0 {
		goto f
	}
	s = r
	h = q
g:
	Fn1077(m, h)
	a = m.M
	t = s + -1
	if t != 0 {
		s = t
		h = h + 40
		goto g
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto h
	}
	Fn1867(m, q)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto i
	}
	w = v
	i = u
j:
	Fn1077(m, i)
	a = m.M
	x = w + -1
	if x != 0 {
		w = x
		i = i + 40
		goto j
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto k
	}
	Fn1867(m, u)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1867(m, ag+(y^-1)<<2&-8)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto m
	}
	B = A
	j = z
n:
	Fn1066(m, j)
	a = m.M
	C = B + -1
	if C != 0 {
		B = C
		j = j + 136
		goto n
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah == 0 {
		goto o
	}
	Fn1867(m, z)
	a = m.M
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + -1
	if E != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	if f == -1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F + -1
	if F != 1 {
		goto b
	}
	Fn1867(m, f)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H + -1
	if H != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1867(m, aj)
	a = m.M
p:
	if d == -1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I + -1
	if I != 1 {
		goto c
	}
	Fn1867(m, d)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1088(m, ak, al)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = K
	if J == K {
		goto d
	}
	L = l0 + 196
	c = J
q:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + -1
	if N != 1 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c == -1 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q + -1
	if Q == 1 {
		Fn1868(m, c)
		a = m.M
	}
r:
	if k == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	if R == 0 {
		goto s
	}
	m.T0[R].(func(*base.Module, int32))(m, k)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if am != 0 {
		Fn1868(m, k)
		a = m.M
	}
	if O != 0 {
		c = O
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S + -1
	if S != 1 {
		goto d
	}
	Fn1659(m, L)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if U == 0 {
		goto t
	}
	g = T
	V = U
u:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		goto v
	}
	m.T0[Y].(func(*base.Module, int32))(m, W)
	a = m.M
v:
	an = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if an != 0 {
		Fn1868(m, W)
		a = m.M
	}
	Z = V + -1
	if Z != 0 {
		g = g + 8
		V = Z
		goto u
	}
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if ao != 0 {
		Fn1868(m, T)
		a = m.M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + -1
	if ab != 1 {
		goto w
	}
	Fn370(m, l0+200)
	a = m.M
w:
	return
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, c, B, C, D, p, Z, E, F, q, G, r, H, aa, I int32
	var h, d, J, K, s, j, t, k, L, ab, g, u, N, O, ac, P int32
	var Q, v, w, ad, ae, af, ag, ah, ai, l, n, x, y, R, S, z int32
	var o, A, i, aj, ak, T, U, V, W, X, al, e, am, an, f, ao int32
	var ap int64
	Y = m.G0
	b = Y - 16
	m.G0 = b
	if l2 == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = 3
	C = l2 << (uint(B) % 32)
	D = C + -8
	p = c + int32(uint32(D)>>(uint(B)%32))
	if uint32(p) < uint32(c) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == 1 {
		d = p
		goto c
	}
	E = D
	F = p
	q = l1 + 12
i:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	r = G + F
	if uint32(r) < uint32(G) {
		goto b
	}
	H = E + -8
	if H == 0 {
		d = r
		goto c
	}
	E = H
	F = r
	q = q + 8
	goto i
j:
	an = m.G0
	f = an - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1106408
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1101148
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = m.G0
	e = al - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1106408
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1101148
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 16
	return
e:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if uint32(c) <= uint32(d) {
		goto l
	}
	k = b + 4
	L = 1
	ab = m.G0
	g = ab - 16
	m.G0 = g
	u = c + 0
	if uint32(c) <= uint32(u) {
		goto m
	}
	N = 0
	Fn27(m, N, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
c:
	J = 0
	if d < J {
		s = J
		goto f
	}
	if d != 0 {
		goto n
	}
	j = 1
	goto e
b:
	aa = m.G0
	I = 16
	h = aa - I
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(h))) = 1101164
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(I)<<32 | base.I64_extend_i32_u(h)
	Fn92(m, 1050220, h+8, 1101220)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if s == 0 {
		goto o
	}
	Fn34(m, s, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = Fn1865(m, d)
	a = m.M
	if K != 0 {
		j = K
		goto e
	}
	s = 1
	goto f
o:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	R = x + c
	S = d - R
	if l2 == 1 {
		X = S
		goto p
	}
	z = y + R
	o = l1 + 8
	A = S
q:
	if A == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = 32
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ak)
	T = A + -1
	if uint32(T) < uint32(i) {
		goto j
	}
	U = z + 1
	if i == 0 {
		goto r
	}
	base.MemoryCopy(m, U, aj, i)
r:
	V = T - i
	W = o + 8
	if W != l1+C {
		z = U + i
		o = W
		A = V
		goto q
	}
	X = V
p:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d - X
	goto d
g:
	if c == 0 {
		x = l
		y = n
		goto a
	}
	base.MemoryCopy(m, n+l, Z, c)
	x = l
	y = n
	goto a
l:
	if c == 0 {
		x = t
		y = j
		goto a
	}
	l = t
	n = j
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = ai
	n = ah
	goto g
m:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = 8
	Q = O << 1
	if uint32(u) < uint32(Q) {
		goto t
	}
	v = u
u:
	if uint32(v) < uint32(P) {
		goto v
	}
	w = v
w:
	Fn1145(m, g+4, O, ac, w, L, L)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ad != 1 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, ae, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	v = Q
	goto u
v:
	w = P
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ag
	m.G0 = g + 16
	goto s
}
func Fn1146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, c, B, C, D, l, E, n, o, F, G, e, H, p, I int32
	var J, K, L, i, q, N, j, O, d, r, P, s, t, k, Q, R int32
	var S, T, U, V, W, X, Y, Z, u, v, aa, ab, f, ac, ad, ae int32
	var af, ag, ah, w, x, ai, aj, g, ak, al, y, z, am, an, h, ao int32
	var ap int32
	var aq, ar, as, at int64
	A = m.G0
	b = A - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1147(m, b+12, c)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if B != 1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = C
e:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
a:
	m.G0 = b + 32
	return
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if J != 0 {
		goto g
	}
	if l&255 != 44 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(L)
	if K != 1 {
		goto b
	}
	i = c + 12
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == -1 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j != q {
		goto c
	}
	O = m.G0
	d = O - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = r << 1
	t = 8
	if uint32(t) < uint32(s) {
		goto i
	}
	k = t
j:
	Fn28(m, d+4, r, P, k)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != 1 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, R, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if D != 1 {
		goto l
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if l&255 != 93 {
		goto f
	}
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(E)
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	n = 20
	o = b + n
	F = *(*int32)(unsafe.Add(a, uint32(c+28)))
	G = *(*int32)(unsafe.Add(a, uint32(c+32)))
	e = Fn1864(m, n)
	a = m.M
	if e != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = e
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aq
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	y = 20
	z = b + y
	am = *(*int32)(unsafe.Add(a, uint32(c+28)))
	an = *(*int32)(unsafe.Add(a, uint32(c+32)))
	h = Fn1864(m, y)
	a = m.M
	if h != 0 {
		goto p
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7
	w = 20
	x = b + w
	ai = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+32)))
	g = Fn1864(m, w)
	a = m.M
	if g != 0 {
		goto q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(ag)
	ah = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ah)
	goto a
b:
	Fn1147(m, b+12, c)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if V == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	goto a
c:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(U+j))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j + 1
	goto b
i:
	k = s
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	m.G0 = d + 16
	goto c
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if Y != 1 {
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if Z != 93 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21
	u = 20
	v = b + u
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+32)))
	f = Fn1864(m, u)
	a = m.M
	if f != 0 {
		goto t
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ae)
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ad)
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	ac = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac
	ar = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ar
	goto u
v:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	as = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	ao = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ao
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(h))) = at
	goto w
}
func Fn1147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, ah, b, K, A, ai, L, aj, B, ak, N, O, r, al, f, e int32
	var l, n, P, o, am, an, Q, R, C, D, E, F, v, w, x, y int32
	var s, ao, g, S, ap, T, U, G, aq, ar, as, at, au, t, z, av int32
	var aw, H, ax, u, V, W, X, d, c, p, q, Y, Z, aa, ay, az int32
	var ab, ac, I, ad, ae, af, ag, h, i, j, k int32
	var aA, aB, aC, aD int64
	J = 0
	ah = m.G0
	b = ah - 16
	m.G0 = b
	K = l1 + 24
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if ai != 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	Fn1053(m, b, K)
	a = m.M
	B = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ak + -254 {
	case 0:
		f = A
		e = L
		l = B
		n = B
		goto b
	case 1:
		goto j
	default:
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b+8)))
	r = Fn1864(m, 20)
	a = m.M
	if r != 0 {
		goto k
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l != 0 {
		h = f
		i = e
		j = l
		k = n
		goto a
	}
	if n&1 == 0 {
		h = f
		i = e
		j = l
		k = n
		goto a
	}
	P = e&255 + -9
	if 23 < uint32(P) {
		goto e
	}
	if int32(1)<<(uint(P)%32)&8388627 == 0 {
		goto e
	}
	o = l1 + 12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(an)
	if am != 1 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if Q == -1 {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if C != Q {
		goto l
	}
	D = 0
	E = R
	F = C
g:
	v = f
	w = e
	x = D
	y = E
	s = F
c:
	switch x {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	t = v
	z = w
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if av != 1 {
		goto o
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	d = t
	c = aw
	p = 0
	q = 1
d:
	if p != 0 {
		h = d
		i = c
		j = p
		k = q
		goto a
	}
	if q == 0 {
		h = d
		i = c
		j = p
		k = q
		goto a
	}
	Y = 1
	Z = 0
	aa = c&255 + -9
	if 23 < uint32(aa) {
		h = d
		i = c
		j = Z
		k = Y
		goto a
	}
	if int32(1)<<(uint(aa)%32)&8388627 == 0 {
		h = d
		i = c
		j = Z
		k = Y
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(az)
	if ay != 1 {
		t = d
		z = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab == -1 {
		t = d
		z = c
		goto h
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if I == ab {
		goto p
	}
	ad = d
	ae = c
	af = ac
	ag = I
q:
	v = ad
	w = ae
	x = 1
	y = af
	s = ag
	goto c
i:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	f = A
	e = al
	l = 0
	n = 1
	goto b
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(N)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(O)
	f = A
	e = N
	l = B
	n = O
	goto b
r:
	f = r
	e = L
	l = 1
	n = aj
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	m.G0 = b + 16
	return
e:
	h = f
	i = e
	j = 0
	k = 1
	goto a
f:
	D = 2
	E = J
	F = J
	goto g
l:
	D = 1
	E = R
	F = C
	goto g
p:
	v = d
	w = c
	x = 0
	y = ac
	s = I
	goto c
n:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(au+s))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s + 1
	x = 2
	goto c
m:
	ao = m.G0
	g = ao - 16
	m.G0 = g
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = S << 1
	U = 8
	if uint32(U) < uint32(T) {
		goto s
	}
	G = U
t:
	Fn28(m, g+4, S, ap, G)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aq != 1 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ad = v
	ae = w
	af = y
	ag = s
	goto q
s:
	G = T
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = at
	m.G0 = g + 16
	goto v
o:
	Fn1053(m, b, K)
	a = m.M
	H = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ax + -254 {
	case 0:
		d = t
		c = z
		p = H
		q = H
		goto d
	case 1:
		goto w
	default:
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b+8)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(W)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(X)
	d = t
	c = W
	p = H
	q = X
	goto d
y:
	V = 1
	d = u
	c = z
	p = V
	q = V
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto y
}
func Fn1148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, c, I, J, K, l, L, p, q, N, O, e, P, r, Q int32
	var R, S, T, k, s, U, n, V, d, t, W, u, v, o, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, w, x, y, ag, ah, f, ai, aj, ak int32
	var al, z, A, am, an, g, ao, ap, aq, B, C, ar, as, h, at, au int32
	var D, E, av, aw, i, ax, ay, F, G, az, aA, j, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ int64
	H = m.G0
	b = H - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1147(m, b+12, c)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if I != 1 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = J
e:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
a:
	m.G0 = b + 32
	return
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if R != 0 {
		goto g
	}
	if l&255 != 44 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(T)
	if S != 1 {
		goto b
	}
	k = c + 12
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s == -1 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n != s {
		goto c
	}
	V = m.G0
	d = V - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u = t << 1
	v = 8
	if uint32(v) < uint32(u) {
		goto i
	}
	o = v
j:
	Fn28(m, d+4, t, W, o)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 1 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if K != 1 {
		goto l
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if l&255 != 125 {
		goto f
	}
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(L)
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	p = 20
	q = b + p
	N = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = *(*int32)(unsafe.Add(a, uint32(c+32)))
	e = Fn1864(m, p)
	a = m.M
	if e != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = e
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	aE = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aE
	goto n
o:
	aD = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aD)
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	F = 20
	G = b + F
	az = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+32)))
	j = Fn1864(m, F)
	a = m.M
	if j != 0 {
		goto q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8
	D = 20
	E = b + D
	av = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+32)))
	i = Fn1864(m, D)
	a = m.M
	if i != 0 {
		goto r
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(aq)
	if l&255 == 34 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17
	B = 20
	C = b + B
	ar = *(*int32)(unsafe.Add(a, uint32(c+28)))
	as = *(*int32)(unsafe.Add(a, uint32(c+32)))
	h = Fn1864(m, B)
	a = m.M
	if h != 0 {
		goto s
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1147(m, b+12, c)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ac == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	goto a
c:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(ab+n))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + 1
	goto b
i:
	o = u
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aa
	m.G0 = d + 16
	goto c
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if af != 1 {
		goto p
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if w == 34 {
		goto u
	}
	if w == 125 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17
	x = 20
	y = b + x
	ag = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+32)))
	f = Fn1864(m, x)
	a = m.M
	if f != 0 {
		goto w
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21
	z = 20
	A = b + z
	am = *(*int32)(unsafe.Add(a, uint32(c+28)))
	an = *(*int32)(unsafe.Add(a, uint32(c+32)))
	g = Fn1864(m, z)
	a = m.M
	if g != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ak)
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	ai = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aF
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	aG = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aG
	goto z
A:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ar
	at = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	aH = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aH
	goto A
B:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	aI = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aI
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = az
	aB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB
	aJ = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aJ
	goto C
}
func Fn1152(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, f, x, g, n, y, an, ao, ap, aq, e, z, h, b, o int32
	var A, B, C, D, E, F, G, H, I, J, p, K, L, N, ar, as int32
	var at, au, av, aw, ax, O, P, q, i, r, s, ay, t, Q, j, R int32
	var S, az, k, l, d, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aA, aB, aC, aD, aE, aF, aG, aj, ak, u, v int32
	var al, am int32
	w = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = c << 2
	if 1073741823 < uint32(c) {
		g = w
		goto a
	}
	if 2147483644 < uint32(f) {
		g = w
		goto a
	}
	if f != 0 {
		goto d
	}
	n = 4
	y = 0
e:
	if c == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = ap
	z = an
	h = ao
	b = aq
	o = 0
	A = c
g:
	if z&1 == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	i = h
	r = b
	s = e
j:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(i)+182)))
	if uint32(ay) <= uint32(r) {
		goto k
	}
	k = i
	l = r
	d = s
l:
	if d != 0 {
		goto m
	}
	u = k
	v = l + 1
b:
	*(*int32)(unsafe.Add(a, uint32(n+o<<2))) = k + l<<4
	al = 1
	am = A + -1
	if am != 0 {
		e = 0
		z = al
		h = u
		b = v
		o = o + al
		A = am
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	return
a:
	if g == 0 {
		goto n
	}
	Fn34(m, g, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = Fn1865(m, f)
	a = m.M
	if x != 0 {
		n = x
		y = c
		goto e
	}
	g = 4
	goto a
n:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = 0
	if b == B {
		q = e
		goto c
	}
	C = b & 7
	if C == 0 {
		p = e
		K = b
		goto p
	}
	D = C
	E = e
	F = b
q:
	G = -1
	H = F + G
	I = *(*int32)(unsafe.Add(a, uint32(E)+184))
	J = D + G
	if J != 0 {
		D = J
		E = I
		F = H
		goto q
	}
	p = I
	K = H
p:
	if uint32(b) < 8 {
		q = p
		goto c
	}
	L = p
	N = K
r:
	ar = *(*int32)(unsafe.Add(a, uint32(L)+184))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+184))
	at = *(*int32)(unsafe.Add(a, uint32(as)+184))
	au = *(*int32)(unsafe.Add(a, uint32(at)+184))
	av = *(*int32)(unsafe.Add(a, uint32(au)+184))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+184))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+184))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+184))
	P = N + -8
	if P != 0 {
		L = O
		N = P
		goto r
	}
	q = O
c:
	i = q
	r = B
	s = 0
	goto j
k:
	t = i
	Q = s
s:
	j = *(*int32)(unsafe.Add(a, uint32(t)+176))
	if j == 0 {
		goto o
	}
	R = Q + 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(t)+180)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(j)+182)))
	if uint32(az) <= uint32(S) {
		t = j
		Q = R
		goto s
	}
	k = j
	l = S
	d = R
	goto l
m:
	T = k + l<<2 + 188
	U = d & 7
	if U != 0 {
		goto t
	}
	ad = d
	ae = T
	af = h
u:
	ag = 0
	if uint32(d) < 8 {
		u = af
		v = ag
		goto b
	}
	ah = ad
	ai = ae
v:
	aA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+184))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+184))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+184))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+184))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+184))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+184))
	aj = *(*int32)(unsafe.Add(a, uint32(aG)+184))
	ak = ah + -8
	if ak != 0 {
		ah = ak
		ai = aj + 184
		goto v
	}
	u = aj
	v = ag
	goto b
t:
	V = d
	W = T
	X = U
w:
	Y = -1
	Z = V + Y
	aa = *(*int32)(unsafe.Add(a, uint32(W)))
	ab = aa + 184
	ac = X + Y
	if ac != 0 {
		V = Z
		W = ab
		X = ac
		goto w
	}
	ad = Z
	ae = ab
	af = aa
	goto u
}
func Fn1153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, f, x, g, n, y, ap, aq, ar, as, e, z, h, b, o int32
	var A, B, C, D, E, F, G, H, I, J, p, K, L, N, at, au int32
	var av, aw, ax, ay, az, O, P, q, i, r, s, aA, t, Q, j, R int32
	var S, aB, k, l, d, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aC, aD, aE, aF, aG, aH, aI, aj, ak, u, v int32
	var al, am, an, ao int32
	w = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = c << 3
	if 536870911 < uint32(c) {
		g = w
		goto a
	}
	if 2147483644 < uint32(f) {
		g = w
		goto a
	}
	if f != 0 {
		goto d
	}
	n = 4
	y = 0
e:
	if c == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = ar
	z = ap
	h = aq
	b = as
	o = 0
	A = c
g:
	if z&1 == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	i = h
	r = b
	s = e
j:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(i)+358)))
	if uint32(aA) <= uint32(r) {
		goto k
	}
	k = i
	l = r
	d = s
l:
	if d != 0 {
		goto m
	}
	u = k
	v = l + 1
b:
	al = n + o<<3
	am = k + l<<4
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = am + 176
	an = 1
	ao = A + -1
	if ao != 0 {
		e = 0
		z = an
		h = u
		b = v
		o = o + an
		A = ao
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	return
a:
	if g == 0 {
		goto n
	}
	Fn34(m, g, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = Fn1865(m, f)
	a = m.M
	if x != 0 {
		n = x
		y = c
		goto e
	}
	g = 4
	goto a
n:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = 0
	if b == B {
		q = e
		goto c
	}
	C = b & 7
	if C == 0 {
		p = e
		K = b
		goto p
	}
	D = C
	E = e
	F = b
q:
	G = -1
	H = F + G
	I = *(*int32)(unsafe.Add(a, uint32(E)+360))
	J = D + G
	if J != 0 {
		D = J
		E = I
		F = H
		goto q
	}
	p = I
	K = H
p:
	if uint32(b) < 8 {
		q = p
		goto c
	}
	L = p
	N = K
r:
	at = *(*int32)(unsafe.Add(a, uint32(L)+360))
	au = *(*int32)(unsafe.Add(a, uint32(at)+360))
	av = *(*int32)(unsafe.Add(a, uint32(au)+360))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+360))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+360))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+360))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+360))
	O = *(*int32)(unsafe.Add(a, uint32(az)+360))
	P = N + -8
	if P != 0 {
		L = O
		N = P
		goto r
	}
	q = O
c:
	i = q
	r = B
	s = 0
	goto j
k:
	t = i
	Q = s
s:
	j = *(*int32)(unsafe.Add(a, uint32(t)+352))
	if j == 0 {
		goto o
	}
	R = Q + 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(t)+356)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+358)))
	if uint32(aB) <= uint32(S) {
		t = j
		Q = R
		goto s
	}
	k = j
	l = S
	d = R
	goto l
m:
	T = k + l<<2 + 364
	U = d & 7
	if U != 0 {
		goto t
	}
	ad = d
	ae = T
	af = h
u:
	ag = 0
	if uint32(d) < 8 {
		u = af
		v = ag
		goto b
	}
	ah = ad
	ai = ae
v:
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+360))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+360))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+360))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+360))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+360))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+360))
	aj = *(*int32)(unsafe.Add(a, uint32(aI)+360))
	ak = ah + -8
	if ak != 0 {
		ah = ak
		ai = aj + 360
		goto v
	}
	u = aj
	v = ag
	goto b
t:
	V = d
	W = T
	X = U
w:
	Y = -1
	Z = V + Y
	aa = *(*int32)(unsafe.Add(a, uint32(W)))
	ab = aa + 360
	ac = X + Y
	if ac != 0 {
		V = Z
		W = ab
		X = ac
		goto w
	}
	ad = Z
	ae = ab
	af = aa
	goto u
}
func Fn1189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, b, X int32
	switch l2 + -2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 7:
		goto f
	case 8:
		goto g
	case 10:
		goto h
	}
a:
	b = 7
b:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	return
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if U != 97 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if V != 109 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if W != 101 {
		goto a
	}
	b = 1
	goto b
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P != 100 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Q != 101 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if R != 112 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if S != 116 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if T != 104 {
		goto a
	}
	b = 6
	goto b
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 110 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F != 97 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if G != 109 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if H != 101 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if I != 115 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if J != 112 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if K != 97 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if L != 99 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N != 101 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if O != 115 {
		goto a
	}
	b = 5
	goto b
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s != 105 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if t != 109 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if u != 112 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if v != 111 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w != 114 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if x != 116 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if y != 101 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if z != 100 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A != 70 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if B != 114 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C != 111 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if D != 109 {
		goto a
	}
	b = 4
	goto b
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 113 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 117 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 97 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 108 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n != 105 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 102 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if p != 105 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if q != 101 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 114 {
		goto a
	}
	b = 2
	goto b
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch e + -101 {
	case 0:
		goto j
	default:
		goto a
	case 9:
		goto i
	}
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 105 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d != 100 {
		goto a
	}
	b = 0
	goto b
j:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if f != 120 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if g != 112 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if h != 114 {
		goto a
	}
	b = 3
	goto b
}
func Fn1196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, f, i, j, G, k, g, H, I, l, J, n, o, K, p, d int32
	var L, N, q, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, r, s, ad, t, e, ae, af, u, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, b, v, au, w, av, x, aw, ax int32
	var ay, az, y, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, c, z, aS, A, aT, B, aU, aV, aW, aX, C int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj int32
	var bk, bl, D, h, bm, bn, E, bo, bp int64
	F = m.G0
	f = F - 32
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < 0 {
		goto h
	}
	j = 21
i:
	switch j + -1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	}
	G = m.G0
	k = 16
	g = G - k
	m.G0 = g
	Fn1266(m, g, l1)
	a = m.M
	H = Fn1556(m, g, f+31, 1104884)
	a = m.M
	m.G0 = g + k
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
a:
	m.G0 = f + 32
	return
o:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1234(m, l0, bi, bj)
	a = m.M
	goto a
n:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1234(m, l0, bg, bh)
	a = m.M
	goto a
m:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch z + -3 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	}
d:
	bc = Fn1233(m, c, z, 1102368, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bd)
f:
	goto a
l:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch v + -3 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	}
e:
	aO = Fn1233(m, b, v, 1102368, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aP)
g:
	goto a
k:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 7 < uint64(h) {
		goto z
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	goto a
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch l {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	default:
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(l)
	n = 8
	o = f + n
	K = m.G0
	p = 48
	d = K - p
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1102456
	bk = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bl
	D = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(D)%64) | base.I64_extend_i32_u(d+n)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(D)%64) | base.I64_extend_i32_u(d+16)
	L = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	goto a
h:
	j = i ^ -2147483648
	goto i
O:
	aa = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aa)
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ab)
	goto a
N:
	Y = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Y)
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	goto a
M:
	W = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(W)
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	goto a
L:
	U = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(U)
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	goto a
K:
	S = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(S)
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	goto a
J:
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Q)
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	goto a
I:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(O)
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	goto a
H:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	goto a
G:
	as = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(as)
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	goto a
F:
	aq = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aq)
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ar)
	goto a
E:
	ao = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ao)
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	goto a
D:
	am = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(am)
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(an)
	goto a
C:
	ak = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ak)
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
	goto a
B:
	ai = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ai)
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
	goto a
A:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ag)
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ah)
	goto a
z:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	r = 8
	s = f + r
	ad = m.G0
	t = 48
	e = ad - t
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1102456
	bm = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bn
	E = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(E)%64) | base.I64_extend_i32_u(e+r)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(E)%64) | base.I64_extend_i32_u(e+16)
	ae = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	goto a
b:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aR)
	goto g
P:
	aQ = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aQ)
	goto b
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if aM^1869641829|(aN^29810) == 0 {
		goto P
	}
	goto e
y:
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	if bo != 7305804385369681513 {
		goto e
	}
	aL = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aL)
	goto b
R:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aI^1869639017|(aJ^29810) != 0 {
		goto Q
	}
	aK = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aK)
	goto b
v:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if aF^1936617315|(aG^116) != 0 {
		goto e
	}
	aH = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aH)
	goto b
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+3)))
	if aC^1701869940|(aD^1717920869) != 0 {
		goto e
	}
	aE = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aE)
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	y = b + 4
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if az^1970500449|(aA^25965) != 0 {
		goto R
	}
	aB = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aB)
	goto b
u:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	w = b + 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if (au^25956|(av^102))&65535 == 0 {
		x = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(x)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
		goto g
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if (aw^24950|(ax^114))&65535 != 0 {
		goto e
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ay)
	goto b
c:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bf)
	goto f
S:
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(be)
	goto c
T:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if ba^1869641829|(bb^29810) == 0 {
		goto S
	}
	goto d
t:
	bp = *(*int64)(unsafe.Add(a, uint32(c)))
	if bp != 7305804385369681513 {
		goto d
	}
	a9 = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a9)
	goto c
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if a6^1869639017|(a7^29810) != 0 {
		goto T
	}
	a8 = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a8)
	goto c
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if a3^1936617315|(a4^116) != 0 {
		goto d
	}
	a5 = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a5)
	goto c
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+3)))
	if a0^1701869940|(a1^1717920869) != 0 {
		goto d
	}
	a2 = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a2)
	goto c
r:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	C = c + 4
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aX^1970500449|(aY^25965) != 0 {
		goto U
	}
	aZ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aZ)
	goto c
p:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	A = c + 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if (aS^25956|(aT^102))&65535 == 0 {
		B = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(B)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
		goto f
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if (aU^24950|(aV^114))&65535 != 0 {
		goto d
	}
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aW)
	goto c
}
func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, b, P int32
	switch l2 + -2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 8:
		goto e
	case 10:
		goto f
	}
a:
	b = 5
b:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	return
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F != 115 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if G != 115 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if H != 117 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if I != 109 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if J != 112 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if K != 116 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if L != 105 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N != 111 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if O != 110 {
		goto a
	}
	b = 2
	goto b
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t != 105 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if u != 109 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if v != 112 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if w != 111 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if x != 114 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if y != 116 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if z != 101 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if A != 100 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if B != 70 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if C != 114 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D != 111 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if E != 109 {
		goto a
	}
	b = 3
	goto b
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch i + -97 {
	case 0:
		goto g
	default:
		goto a
	case 13:
		goto h
	}
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 110 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if f != 97 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if g != 109 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if h != 101 {
		goto a
	}
	b = 1
	goto b
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 105 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d != 100 {
		goto a
	}
	b = 0
	goto b
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 97 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 109 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 101 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n != 115 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 112 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if p != 97 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if q != 99 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 101 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if s != 115 {
		goto a
	}
	b = 4
	goto b
}
func Fn1262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, e, o, I, j, J, d, p, K int32
	var q, r, k, L, N, O, P, Q, s, t, u, R, S, f, T, v int32
	var g, U, V, W, X, w, c, x, y, l, z, A, n, h, i int32
	var Y int64
	B = m.G0
	b = B - 32
	m.G0 = b
	Fn1147(m, b+8, l1)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 1 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
a:
	m.G0 = b + 32
	return
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t != 1 {
		goto k
	}
	x = 0
	if c < x {
		l = x
		goto d
	}
	if c != 0 {
		goto l
	}
	i = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto a
m:
	g = Fn1245(m, l1, b+31, 1103516)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if W == 0 {
		goto n
	}
	w = g
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if E != 1 {
		goto p
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if F != 34 {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(H)
	e = l1 + 12
	if G != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == -1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j != o {
		goto e
	}
	J = m.G0
	d = J - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = p << 1
	r = 8
	if uint32(r) < uint32(q) {
		goto q
	}
	k = r
r:
	Fn28(m, d+4, p, K, k)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L != 1 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	u = b + 16
	R = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto t
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	Fn1248(m, b+16, e, l1)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t != 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(Q+j))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j + 1
	goto c
q:
	k = q
	goto r
s:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	m.G0 = d + 16
	goto e
u:
	v = f
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	Y = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f))) = Y
	goto u
n:
	X = Fn1544(m, g, U, V)
	a = m.M
	Fn1867(m, g)
	a = m.M
	w = X
	goto o
f:
	if c == 0 {
		i = h
		goto b
	}
	base.MemoryCopy(m, h, s, c)
	i = h
	goto b
k:
	z = 0
	if c < z {
		n = z
		goto g
	}
	if c != 0 {
		goto v
	}
	i = 1
	goto b
d:
	if l == 0 {
		goto w
	}
	Fn34(m, l, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = Fn1865(m, c)
	a = m.M
	if y != 0 {
		h = y
		goto f
	}
	l = 1
	goto d
w:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if n == 0 {
		goto x
	}
	Fn34(m, n, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	A = Fn1865(m, c)
	a = m.M
	if A != 0 {
		h = A
		goto f
	}
	n = 1
	goto g
x:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, y, z, aq, f, A, B, d, h, C, D, E, F, G, H, I int32
	var J, K, p, L, N, O, ar, as, at, au, av, aw, ax, P, Q, q int32
	var i, r, s, ay, t, R, j, S, T, az, k, l, e, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, aA, aB, aC int32
	var aD, aE, aF, aG, ak, al, u, v, n, aH, b, aI, c, aJ, aK, w int32
	var aL, aM, aN, aO, aP, aQ, aR, am, aS, x, aT, aU, aV, aW, aX, aY int32
	var aZ, g, an, ao, ap int32
	var a0, a1 int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		return 0
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		return 0
	}
	z = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = o
	A = y
	B = base.B2i32(o != z)
	d = aq
	h = z
e:
	if B&1 == 0 {
		goto f
	}
	if h == 0 {
		goto g
	}
	i = h
	r = d
	s = f
h:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(i)+270)))
	if uint32(ay) <= uint32(r) {
		goto i
	}
	k = i
	l = r
	e = s
j:
	if e != 0 {
		goto k
	}
	u = l + 1
	v = k
b:
	n = k + l*12
	aH = m.G0
	b = aH - 16
	m.G0 = b
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aI == 1 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aJ == 1 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aK-w) < 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = 44
	*(*uint8)(unsafe.Add(a, uint32(aL+w))) = uint8(aM)
c:
	aP = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(n+12)))
	am = Fn1151(m, c, aQ, aR)
	a = m.M
	if am != 0 {
		g = am
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aS-x) < 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = 58
	*(*uint8)(unsafe.Add(a, uint32(aT+x))) = uint8(aU)
o:
	aX = *(*int32)(unsafe.Add(a, uint32(n+140)))
	aY = *(*int32)(unsafe.Add(a, uint32(n+144)))
	aZ = Fn1151(m, c, aX, aY)
	a = m.M
	g = aZ
a:
	m.G0 = b + 16
	if g != 0 {
		ap = g
		goto p
	}
	an = 0
	ao = A + -1
	if ao != 0 {
		f = an
		A = ao
		B = 1
		d = u
		h = v
		goto e
	}
	ap = an
p:
	return ap
f:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	C = 0
	if d == C {
		q = f
		goto d
	}
	D = d & 7
	if D == 0 {
		p = f
		L = d
		goto r
	}
	E = D
	F = f
	G = d
s:
	H = -1
	I = G + H
	J = *(*int32)(unsafe.Add(a, uint32(F)+272))
	K = E + H
	if K != 0 {
		E = K
		F = J
		G = I
		goto s
	}
	p = J
	L = I
r:
	if uint32(d) < 8 {
		q = p
		goto d
	}
	N = p
	O = L
t:
	ar = *(*int32)(unsafe.Add(a, uint32(N)+272))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+272))
	at = *(*int32)(unsafe.Add(a, uint32(as)+272))
	au = *(*int32)(unsafe.Add(a, uint32(at)+272))
	av = *(*int32)(unsafe.Add(a, uint32(au)+272))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+272))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+272))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+272))
	Q = O + -8
	if Q != 0 {
		N = P
		O = Q
		goto t
	}
	q = P
d:
	i = q
	r = C
	s = 0
	goto h
i:
	t = i
	R = s
u:
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if j == 0 {
		goto q
	}
	S = R + 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(t)+268)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(j)+270)))
	if uint32(az) <= uint32(T) {
		t = j
		R = S
		goto u
	}
	k = j
	l = T
	e = S
	goto j
k:
	U = k + l<<2 + 276
	V = e & 7
	if V != 0 {
		goto v
	}
	ae = e
	af = U
	ag = h
w:
	ah = 0
	if uint32(e) < 8 {
		u = ah
		v = ag
		goto b
	}
	ai = ae
	aj = af
x:
	aA = *(*int32)(unsafe.Add(a, uint32(aj)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+272))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+272))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+272))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+272))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+272))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+272))
	ak = *(*int32)(unsafe.Add(a, uint32(aG)+272))
	al = ai + -8
	if al != 0 {
		ai = al
		aj = ak + 272
		goto x
	}
	u = ah
	v = ak
	goto b
v:
	W = e
	X = U
	Y = V
y:
	Z = -1
	aa = W + Z
	ab = *(*int32)(unsafe.Add(a, uint32(X)))
	ac = ab + 272
	ad = Y + Z
	if ad != 0 {
		W = aa
		X = ac
		Y = ad
		goto y
	}
	ae = aa
	af = ac
	ag = ab
	goto w
l:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1150(m, b, c, 1105101, 1)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aN == 255 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	aO = Fn1550(m, b+8)
	a = m.M
	g = aO
	goto a
n:
	Fn1150(m, b, c, 1105116, 1)
	a = m.M
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aV == 255 {
		goto o
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	aW = Fn1550(m, b+8)
	a = m.M
	g = aW
	goto a
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aP, b, aQ, j, aR, Y, aS, k, aT, c, aU, aV, Z, aW, aa, aX int32
	var ab, aY, aZ, s, a0, ac, ad, a1, l, a2, d, a3, a4, ae, a5, af int32
	var a6, ag, a7, a8, t, ah, a9, n, ba, e, bb, bc, ai, bd, aj, be int32
	var ak, bf, bg, u, al, bh, o, bi, f, bj, bk, am, bl, an, bm, ao int32
	var bn, bo, v, bp, bq, ap, E, aq, br, bs, ar, bt, p, bu, g, bv int32
	var bw, as, bx, at, by, au, bz, bA, av, aw, w, ax, bB, q, bC, h int32
	var bD, bE, ay, bF, az, bG, aA, bH, bI, x, aB, aC, r, bJ, i int32
	var aD, bK, y, L, F, aE, N, bL, bM, bN, aF, bO, z, O, G, aG int64
	var P, bP, bQ, bR, aH, bS, A, Q, H, aI, R, bT, bU, bV, aJ, bW int64
	var B, S, I, aK, T, bX, bY, bZ, aL, b0, C, U, J, aM, V, b1 int64
	var b2, b3, aN, b4, D, W, K, aO, X, b5, b6, b7, b8 int64
	_, _, _, _, _, _ = aU, a3, bb, bj, bv, bD
	aP = m.G0
	b = aP - 32
	m.G0 = b
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aQ != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aR == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Y = 16
	aS = m.G0
	k = aS - Y
	m.G0 = k
	aT = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	aD = *(*int64)(unsafe.Add(a, _consts[7]))
	if aD != 0 {
		N = aD
		goto e
	}
	bK = *(*int64)(unsafe.Add(a, _consts[8]))
	y = bK
f:
	if y == -1 {
		goto g
	}
	aU = 0
	L = y + 1
	F = *(*int64)(unsafe.Add(a, _consts[8]))
	aV = base.B2i32(F == y)
	if F == y {
		goto h
	}
	aE = F
i:
	*(*int64)(unsafe.Add(a, _consts[8])) = aE
	if aV == 0 {
		y = F
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = L
	N = L
e:
	bL = *(*int64)(unsafe.Add(a, uint32(c)))
	if N == bL {
		goto j
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(Z)
	if Z != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = N
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	Fn1703(m, b+8, k+8, 1105101, 1)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	if ab != 0 {
		goto m
	}
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
m:
	m.G0 = k + 16
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aZ == 255 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b+16)))
	s = Fn1864(m, 20)
	a = m.M
	if s != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	aB = b + 16
	aC = 0
	r = Fn1864(m, 20)
	a = m.M
	if r != 0 {
		goto o
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a0)
	ac = Fn1159(m, j, l1, l2)
	a = m.M
	if ac != 0 {
		i = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ad = 16
	a1 = m.G0
	l = a1 - ad
	m.G0 = l
	a2 = *(*int32)(unsafe.Add(a, uint32(b+ad)))
	d = *(*int32)(unsafe.Add(a, uint32(a2)))
	aF = *(*int64)(unsafe.Add(a, _consts[7]))
	if aF != 0 {
		P = aF
		goto p
	}
	bO = *(*int64)(unsafe.Add(a, _consts[8]))
	z = bO
q:
	if z == -1 {
		goto r
	}
	a3 = 0
	O = z + 1
	G = *(*int64)(unsafe.Add(a, _consts[8]))
	a4 = base.B2i32(G == z)
	if G == z {
		goto s
	}
	aG = G
t:
	*(*int64)(unsafe.Add(a, _consts[8])) = aG
	if a4 == 0 {
		z = G
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = O
	P = O
p:
	bP = *(*int64)(unsafe.Add(a, uint32(d)))
	if P == bP {
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(ae)
	if ae != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = P
w:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	Fn1703(m, b+8, l+8, 1105116, 1)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	if ag != 0 {
		goto x
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
x:
	m.G0 = l + 16
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a8 == 255 {
		goto y
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b+16)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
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
	aE = L
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa + 1
	goto l
B:
	i = s
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto B
C:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1598(m, 0, l+15, 1063164, 1126710, 65, 1126744)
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
	aG = O
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af == -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af + 1
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ah = 16
	a9 = m.G0
	n = a9 - ah
	m.G0 = n
	ba = *(*int32)(unsafe.Add(a, uint32(b+ah)))
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	aH = *(*int64)(unsafe.Add(a, _consts[7]))
	if aH != 0 {
		R = aH
		goto D
	}
	bS = *(*int64)(unsafe.Add(a, _consts[8]))
	A = bS
E:
	if A == -1 {
		goto F
	}
	bb = 0
	Q = A + 1
	H = *(*int64)(unsafe.Add(a, _consts[8]))
	bc = base.B2i32(H == A)
	if H == A {
		goto G
	}
	aI = H
H:
	*(*int64)(unsafe.Add(a, _consts[8])) = aI
	if bc == 0 {
		A = H
		goto E
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = Q
	R = Q
D:
	bT = *(*int64)(unsafe.Add(a, uint32(e)))
	if R == bT {
		goto I
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(ai)
	if ai != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = R
K:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b+8, n+8, 1105099, 1)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = be + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	if ak != 0 {
		goto L
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
L:
	m.G0 = n + 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bg == 255 {
		goto M
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b+16)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto N
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	i = t
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto O
P:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aI = Q
	goto H
I:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aj == -1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj + 1
	goto K
M:
	if l4 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	al = 16
	bh = m.G0
	o = bh - al
	m.G0 = o
	bi = *(*int32)(unsafe.Add(a, uint32(b+al)))
	f = *(*int32)(unsafe.Add(a, uint32(bi)))
	aJ = *(*int64)(unsafe.Add(a, _consts[7]))
	if aJ != 0 {
		T = aJ
		goto R
	}
	bW = *(*int64)(unsafe.Add(a, _consts[8]))
	B = bW
S:
	if B == -1 {
		goto T
	}
	bj = 0
	S = B + 1
	I = *(*int64)(unsafe.Add(a, _consts[8]))
	bk = base.B2i32(I == B)
	if I == B {
		goto U
	}
	aK = I
V:
	*(*int64)(unsafe.Add(a, _consts[8])) = aK
	if bk == 0 {
		B = I
		goto S
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = S
	T = S
R:
	bX = *(*int64)(unsafe.Add(a, uint32(f)))
	if T == bX {
		goto W
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(am)
	if am != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = T
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b+8, o+8, 1105117, 1)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ao
	if ao != 0 {
		goto Z
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
Z:
	m.G0 = o + 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bo == 255 {
		goto aa
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b+16)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto ab
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	i = u
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto ac
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ap = Fn1159(m, j, bp, bq)
	a = m.M
	if ap != 0 {
		i = ap
		goto a
	}
	if l4 == 1 {
		goto c
	}
	E = l3 + 16
	aq = l4*12 + -12
ad:
	br = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ar = 16
	bt = m.G0
	p = bt - ar
	m.G0 = p
	bu = *(*int32)(unsafe.Add(a, uint32(b+ar)))
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	aL = *(*int64)(unsafe.Add(a, _consts[7]))
	if aL != 0 {
		V = aL
		goto ae
	}
	b0 = *(*int64)(unsafe.Add(a, _consts[8]))
	C = b0
af:
	if C == -1 {
		goto ag
	}
	bv = 0
	U = C + 1
	J = *(*int64)(unsafe.Add(a, _consts[8]))
	bw = base.B2i32(J == C)
	if J == C {
		goto ah
	}
	aM = J
ai:
	*(*int64)(unsafe.Add(a, _consts[8])) = aM
	if bw == 0 {
		C = J
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = U
	V = U
ae:
	b1 = *(*int64)(unsafe.Add(a, uint32(g)))
	if V == b1 {
		goto aj
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(as)
	if as != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = V
al:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b+8, p+8, 1105101, 1)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = by + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = au
	if au != 0 {
		goto am
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
am:
	m.G0 = p + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bA != 255 {
		goto an
	}
	av = Fn1159(m, j, bs, br)
	a = m.M
	if av != 0 {
		i = av
		goto a
	}
	aw = aq + -12
	if aw == 0 {
		goto c
	}
	E = E + 12
	aq = aw
	goto ad
ao:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aK = S
	goto V
W:
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if an == -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an + 1
	goto Y
aa:
	i = 0
	goto a
ap:
	i = v
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ax = 16
	bB = m.G0
	q = bB - ax
	m.G0 = q
	bC = *(*int32)(unsafe.Add(a, uint32(b+ax)))
	h = *(*int32)(unsafe.Add(a, uint32(bC)))
	aN = *(*int64)(unsafe.Add(a, _consts[7]))
	if aN != 0 {
		X = aN
		goto aq
	}
	b4 = *(*int64)(unsafe.Add(a, _consts[8]))
	D = b4
ar:
	if D == -1 {
		goto as
	}
	bD = 0
	W = D + 1
	K = *(*int64)(unsafe.Add(a, _consts[8]))
	bE = base.B2i32(K == D)
	if K == D {
		goto at
	}
	aO = K
au:
	*(*int64)(unsafe.Add(a, _consts[8])) = aO
	if bE == 0 {
		D = K
		goto ar
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = W
	X = W
aq:
	b5 = *(*int64)(unsafe.Add(a, uint32(h)))
	if X == b5 {
		goto av
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(ay)
	if ay != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = X
ax:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	Fn1703(m, b+8, q+8, 1105117, 1)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aA
	if aA != 0 {
		goto ay
	}
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
ay:
	m.G0 = q + 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bI != 255 {
		goto az
	}
	i = 0
	goto a
an:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	w = Fn1864(m, 20)
	a = m.M
	if w != 0 {
		goto aA
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aM = U
	goto ai
aj:
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if at == -1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at + 1
	goto al
aC:
	i = w
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto aC
aD:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aO = W
	goto au
av:
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if az == -1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az + 1
	goto ax
az:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	x = Fn1864(m, 20)
	a = m.M
	if x != 0 {
		goto aE
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	i = x
	goto a
aE:
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto aF
aG:
	i = r
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aC
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bJ
	b8 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(r))) = b8
	goto aG
}
func Fn1293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aZ, b, a0, l, a1, ad, a2, o, a3, e, a4, a5, ae, a6, af, a7 int32
	var ag, a8, a9, w, ba, ah, ai, bb, p, bc, f, bd, be, aj, bf, ak int32
	var bg, al, bh, bi, x, am, bj, q, bk, g, bl, bm, an, bn, ao, bo int32
	var ap, bp, bq, y, aq, br, r, bs, h, bt, bu, ar, bv, as, bw, at int32
	var bx, by, bz, bA, d, bB, I, bC, bD, bE, bF, au, bG, bH, bI, av int32
	var bJ, s, aw, bK, bL, c, bM, J, bN, bO, bP, bQ, ax, bR, bS, ay int32
	var az, aA, bT, bU, aB, bV, n, aC, bW, aD, bX, t, bY, i, bZ, b0 int32
	var aE, b1, aF, b2, aG, b3, b4, aH, b5, u, b6, j, b7, b8, aI, b9 int32
	var aJ, ca, aK, cb, cc, z, A, B, aL, aM, v, cd, k int32
	var aN, ce, C, R, K, aO, S, cf, cg, ch, aP, ci, D, T, L, aQ int64
	var U, cj, ck, cl, aR, cm, E, V, N, aS, W, cn, co, cp, aT, cq int64
	var F, X, O, aU, Y, cr, cs, ct, cu, cv, cw, cx, aV, cy, G, Z int64
	var P, aW, aa, cz, aX, cA, H, ab, Q, aY, ac, cB, cC, cD, cE, cF int64
	var cG, cH, cI int64
	_, _, _, _, _, _ = a4, bd, bl, bt, bZ, b7
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a0 != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a1 == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ad = 16
	a2 = m.G0
	o = a2 - ad
	m.G0 = o
	a3 = *(*int32)(unsafe.Add(a, uint32(b+ad)))
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	aN = *(*int64)(unsafe.Add(a, _consts[7]))
	if aN != 0 {
		S = aN
		goto i
	}
	ce = *(*int64)(unsafe.Add(a, _consts[8]))
	C = ce
j:
	if C == -1 {
		goto k
	}
	a4 = 0
	R = C + 1
	K = *(*int64)(unsafe.Add(a, _consts[8]))
	a5 = base.B2i32(K == C)
	if K == C {
		goto l
	}
	aO = K
m:
	*(*int64)(unsafe.Add(a, _consts[8])) = aO
	if a5 == 0 {
		C = K
		goto j
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = R
	S = R
i:
	cf = *(*int64)(unsafe.Add(a, uint32(e)))
	if S == cf {
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(ae)
	if ae != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = S
p:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	Fn1703(m, b+8, o+8, 1105101, 1)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	if ag != 0 {
		goto q
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
q:
	m.G0 = o + 16
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a9 == 255 {
		goto d
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b+16)))
	w = Fn1864(m, 20)
	a = m.M
	if w != 0 {
		goto r
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	aL = b + 16
	aM = 0
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto s
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ba)
	ah = Fn1159(m, l, 1101619, 6)
	a = m.M
	if ah != 0 {
		k = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ai = 16
	bb = m.G0
	p = bb - ai
	m.G0 = p
	bc = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	aP = *(*int64)(unsafe.Add(a, _consts[7]))
	if aP != 0 {
		U = aP
		goto t
	}
	ci = *(*int64)(unsafe.Add(a, _consts[8]))
	D = ci
u:
	if D == -1 {
		goto v
	}
	bd = 0
	T = D + 1
	L = *(*int64)(unsafe.Add(a, _consts[8]))
	be = base.B2i32(L == D)
	if L == D {
		goto w
	}
	aQ = L
x:
	*(*int64)(unsafe.Add(a, _consts[8])) = aQ
	if be == 0 {
		D = L
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = T
	U = T
t:
	cj = *(*int64)(unsafe.Add(a, uint32(f)))
	if U == cj {
		goto y
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(aj)
	if aj != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = U
A:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f
	Fn1703(m, b+8, p+8, 1105116, 1)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	if al != 0 {
		goto B
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
B:
	m.G0 = p + 16
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bi == 255 {
		goto C
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b+16)))
	x = Fn1864(m, 20)
	a = m.M
	if x != 0 {
		goto D
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aO = R
	goto m
n:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if af == -1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 1
	goto p
F:
	k = w
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto F
G:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aQ = T
	goto x
y:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak == -1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak + 1
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	am = 16
	bj = m.G0
	q = bj - am
	m.G0 = q
	bk = *(*int32)(unsafe.Add(a, uint32(b+am)))
	g = *(*int32)(unsafe.Add(a, uint32(bk)))
	aR = *(*int64)(unsafe.Add(a, _consts[7]))
	if aR != 0 {
		W = aR
		goto H
	}
	cm = *(*int64)(unsafe.Add(a, _consts[8]))
	E = cm
I:
	if E == -1 {
		goto J
	}
	bl = 0
	V = E + 1
	N = *(*int64)(unsafe.Add(a, _consts[8]))
	bm = base.B2i32(N == E)
	if N == E {
		goto K
	}
	aS = N
L:
	*(*int64)(unsafe.Add(a, _consts[8])) = aS
	if bm == 0 {
		E = N
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = V
	W = V
H:
	cn = *(*int64)(unsafe.Add(a, uint32(g)))
	if W == cn {
		goto M
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(an)
	if an != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = W
O:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	Fn1703(m, b+8, q+8, 1105099, 1)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ap
	if ap != 0 {
		goto P
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
P:
	m.G0 = q + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bq == 255 {
		goto Q
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b+16)))
	y = Fn1864(m, 20)
	a = m.M
	if y != 0 {
		goto R
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	k = x
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto S
T:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aS = V
	goto L
M:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ao == -1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao + 1
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	aq = 16
	br = m.G0
	r = br - aq
	m.G0 = r
	bs = *(*int32)(unsafe.Add(a, uint32(b+aq)))
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	aT = *(*int64)(unsafe.Add(a, _consts[7]))
	if aT != 0 {
		Y = aT
		goto U
	}
	cq = *(*int64)(unsafe.Add(a, _consts[8]))
	F = cq
V:
	if F == -1 {
		goto W
	}
	bt = 0
	X = F + 1
	O = *(*int64)(unsafe.Add(a, _consts[8]))
	bu = base.B2i32(O == F)
	if O == F {
		goto X
	}
	aU = O
Y:
	*(*int64)(unsafe.Add(a, _consts[8])) = aU
	if bu == 0 {
		F = O
		goto V
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = X
	Y = X
U:
	cr = *(*int64)(unsafe.Add(a, uint32(h)))
	if Y == cr {
		goto Z
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(ar)
	if ar != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
ab:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	Fn1703(m, b+8, r+8, 1105100, 1)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	if at != 0 {
		goto ac
	}
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bx)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
ac:
	m.G0 = r + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if by != 255 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	bz = 256
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bz)
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+144))
	bA = m.G0
	d = bA - 32
	m.G0 = d
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bB != 0 {
		goto ae
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bC == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	Fn1734(m, d+8, d+16, 1105101, 1)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bD == 255 {
		goto e
	}
	ct = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ct
	bE = Fn1550(m, d+16)
	a = m.M
	s = bE
c:
	m.G0 = d + 32
	if s != 0 {
		k = s
		goto a
	}
	aw = Fn1284(m, b, l1)
	a = m.M
	if aw != 0 {
		k = aw
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	bL = m.G0
	c = bL - 32
	m.G0 = c
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bM != 0 {
		goto af
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bN == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	Fn1734(m, c+8, c+16, 1105101, 1)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bO == 255 {
		goto f
	}
	cv = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cv
	bP = Fn1550(m, c+16)
	a = m.M
	n = bP
b:
	m.G0 = c + 32
	if n != 0 {
		k = n
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aC&65280 == 0 {
		goto g
	}
	if aC&1 != 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bW
	aD = 16
	bX = m.G0
	t = bX - aD
	m.G0 = t
	bY = *(*int32)(unsafe.Add(a, uint32(b+aD)))
	i = *(*int32)(unsafe.Add(a, uint32(bY)))
	aV = *(*int64)(unsafe.Add(a, _consts[7]))
	if aV != 0 {
		aa = aV
		goto ag
	}
	cy = *(*int64)(unsafe.Add(a, _consts[8]))
	G = cy
ah:
	if G == -1 {
		goto ai
	}
	bZ = 0
	Z = G + 1
	P = *(*int64)(unsafe.Add(a, _consts[8]))
	b0 = base.B2i32(P == G)
	if P == G {
		goto aj
	}
	aW = P
ak:
	*(*int64)(unsafe.Add(a, _consts[8])) = aW
	if b0 == 0 {
		G = P
		goto ah
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = Z
	aa = Z
ag:
	cz = *(*int64)(unsafe.Add(a, uint32(i)))
	if aa == cz {
		goto al
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(aE)
	if aE != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = aa
an:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	Fn1703(m, b+8, t+8, 1105084, 1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG
	if aG != 0 {
		goto ao
	}
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
ao:
	m.G0 = t + 16
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if b4 != 255 {
		goto ap
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	aH = 16
	b5 = m.G0
	u = b5 - aH
	m.G0 = u
	b6 = *(*int32)(unsafe.Add(a, uint32(b+aH)))
	j = *(*int32)(unsafe.Add(a, uint32(b6)))
	aX = *(*int64)(unsafe.Add(a, _consts[7]))
	if aX != 0 {
		ac = aX
		goto aq
	}
	cA = *(*int64)(unsafe.Add(a, _consts[8]))
	H = cA
ar:
	if H == -1 {
		goto as
	}
	b7 = 0
	ab = H + 1
	Q = *(*int64)(unsafe.Add(a, _consts[8]))
	b8 = base.B2i32(Q == H)
	if Q == H {
		goto at
	}
	aY = Q
au:
	*(*int64)(unsafe.Add(a, _consts[8])) = aY
	if b8 == 0 {
		H = Q
		goto ar
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = ab
	ac = ab
aq:
	cB = *(*int64)(unsafe.Add(a, uint32(j)))
	if ac == cB {
		goto av
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(aI)
	if aI != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = ac
ax:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	Fn1703(m, b+8, u+8, 1105117, 1)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aK = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aK
	if aK != 0 {
		goto ay
	}
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
ay:
	m.G0 = u + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cc != 255 {
		goto az
	}
	k = 0
	goto a
aA:
	k = y
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	goto aA
aB:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn1598(m, 0, r+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aU = X
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if as == -1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as + 1
	goto ab
az:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b+16)))
	B = Fn1864(m, 20)
	a = m.M
	if B != 0 {
		goto aC
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b+16)))
	A = Fn1864(m, 20)
	a = m.M
	if A != 0 {
		goto aD
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b+16)))
	z = Fn1864(m, 20)
	a = m.M
	if z != 0 {
		goto aE
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 10
	av = 0
	bJ = Fn1544(m, d+16, av, av)
	a = m.M
	s = bJ
	goto c
e:
	bF = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bF)
	au = Fn1159(m, I, 1101409, 4)
	a = m.M
	if au != 0 {
		s = au
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	Fn1734(m, d+8, d+16, 1105116, 1)
	a = m.M
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bG != 255 {
		cu = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = cu
		bH = Fn1550(m, d+16)
		a = m.M
		s = bH
		goto c
	}
	bI = Fn1177(m, I, cs)
	a = m.M
	s = bI
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	aB = 0
	bV = Fn1544(m, c+16, aB, aB)
	a = m.M
	n = bV
	goto b
f:
	bQ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bQ)
	ax = Fn1159(m, J, 1101550, 6)
	a = m.M
	if ax != 0 {
		n = ax
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	Fn1734(m, c+8, c+16, 1105116, 1)
	a = m.M
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bR != 255 {
		cw = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = cw
		bS = Fn1550(m, c+16)
		a = m.M
		n = bS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	ay = bK & 1
	if ay != 0 {
		goto aF
	}
	az = 1105086
aG:
	if ay != 0 {
		goto aH
	}
	aA = 5
aI:
	Fn1734(m, c+8, c+16, az, aA)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bT == 255 {
		goto aJ
	}
	cx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cx
	bU = Fn1550(m, c+16)
	a = m.M
	n = bU
	goto b
aF:
	az = 1105091
	goto aG
aH:
	aA = 4
	goto aI
aJ:
	n = 0
	goto b
aK:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn1598(m, 0, t+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aW = Z
	goto ak
al:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aF == -1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aF + 1
	goto an
aL:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1598(m, 0, u+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aY = ab
	goto au
av:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aJ == -1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aJ + 1
	goto ax
aM:
	k = z
	goto a
aE:
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto aM
aN:
	k = A
	goto a
aD:
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto aN
aO:
	k = B
	goto a
aC:
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto aO
aP:
	k = v
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aM
	cd = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cd
	cI = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(v))) = cI
	goto aP
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, b, aQ, j, aR, Y, aS, k, aT, c, aU, aV, Z, aW, aa, aX int32
	var ab, aY, aZ, s, a0, ac, ad, a1, l, a2, d, a3, a4, ae, a5, af int32
	var a6, ag, a7, a8, t, ah, a9, n, ba, e, bb, bc, ai, bd, aj, be int32
	var ak, bf, bg, u, al, bh, o, bi, f, bj, bk, am, bl, an, bm, ao int32
	var bn, bo, v, bp, ap, K, aq, bq, ar, br, p, bs, g, bt, bu, as int32
	var bv, at, bw, au, bx, by, av, aw, w, ax, bz, q, bA, h, bB, bC int32
	var ay, bD, az, bE, aA, bF, bG, x, aB, aC, r, bH, i int32
	var aD, bI, y, L, E, aE, N, bJ, bK, bL, aF, bM, z, O, F, aG int64
	var P, bN, bO, bP, aH, bQ, A, Q, G, aI, R, bR, bS, bT, aJ, bU int64
	var B, S, H, aK, T, bV, bW, bX, aL, bY, C, U, I, aM, V, bZ int64
	var b0, b1, aN, b2, D, W, J, aO, X, b3, b4, b5, b6 int64
	_, _, _, _, _, _ = aU, a3, bb, bj, bt, bB
	aP = m.G0
	b = aP - 32
	m.G0 = b
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aQ != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aR == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Y = 16
	aS = m.G0
	k = aS - Y
	m.G0 = k
	aT = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	aD = *(*int64)(unsafe.Add(a, _consts[7]))
	if aD != 0 {
		N = aD
		goto e
	}
	bI = *(*int64)(unsafe.Add(a, _consts[8]))
	y = bI
f:
	if y == -1 {
		goto g
	}
	aU = 0
	L = y + 1
	E = *(*int64)(unsafe.Add(a, _consts[8]))
	aV = base.B2i32(E == y)
	if E == y {
		goto h
	}
	aE = E
i:
	*(*int64)(unsafe.Add(a, _consts[8])) = aE
	if aV == 0 {
		y = E
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = L
	N = L
e:
	bJ = *(*int64)(unsafe.Add(a, uint32(c)))
	if N == bJ {
		goto j
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(Z)
	if Z != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = N
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	Fn1703(m, b+8, k+8, 1105101, 1)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	if ab != 0 {
		goto m
	}
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
m:
	m.G0 = k + 16
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aZ == 255 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b+16)))
	s = Fn1864(m, 20)
	a = m.M
	if s != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	aB = b + 16
	aC = 0
	r = Fn1864(m, 20)
	a = m.M
	if r != 0 {
		goto o
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a0)
	ac = Fn1159(m, j, 1101452, 6)
	a = m.M
	if ac != 0 {
		i = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ad = 16
	a1 = m.G0
	l = a1 - ad
	m.G0 = l
	a2 = *(*int32)(unsafe.Add(a, uint32(b+ad)))
	d = *(*int32)(unsafe.Add(a, uint32(a2)))
	aF = *(*int64)(unsafe.Add(a, _consts[7]))
	if aF != 0 {
		P = aF
		goto p
	}
	bM = *(*int64)(unsafe.Add(a, _consts[8]))
	z = bM
q:
	if z == -1 {
		goto r
	}
	a3 = 0
	O = z + 1
	F = *(*int64)(unsafe.Add(a, _consts[8]))
	a4 = base.B2i32(F == z)
	if F == z {
		goto s
	}
	aG = F
t:
	*(*int64)(unsafe.Add(a, _consts[8])) = aG
	if a4 == 0 {
		z = F
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = O
	P = O
p:
	bN = *(*int64)(unsafe.Add(a, uint32(d)))
	if P == bN {
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(ae)
	if ae != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = P
w:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	Fn1703(m, b+8, l+8, 1105116, 1)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	if ag != 0 {
		goto x
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
x:
	m.G0 = l + 16
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a8 == 255 {
		goto y
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b+16)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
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
	aE = L
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa + 1
	goto l
B:
	i = s
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto B
C:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1598(m, 0, l+15, 1063164, 1126710, 65, 1126744)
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
	aG = O
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af == -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af + 1
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ah = 16
	a9 = m.G0
	n = a9 - ah
	m.G0 = n
	ba = *(*int32)(unsafe.Add(a, uint32(b+ah)))
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	aH = *(*int64)(unsafe.Add(a, _consts[7]))
	if aH != 0 {
		R = aH
		goto D
	}
	bQ = *(*int64)(unsafe.Add(a, _consts[8]))
	A = bQ
E:
	if A == -1 {
		goto F
	}
	bb = 0
	Q = A + 1
	G = *(*int64)(unsafe.Add(a, _consts[8]))
	bc = base.B2i32(G == A)
	if G == A {
		goto G
	}
	aI = G
H:
	*(*int64)(unsafe.Add(a, _consts[8])) = aI
	if bc == 0 {
		A = G
		goto E
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = Q
	R = Q
D:
	bR = *(*int64)(unsafe.Add(a, uint32(e)))
	if R == bR {
		goto I
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(ai)
	if ai != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = R
K:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b+8, n+8, 1105099, 1)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = be + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	if ak != 0 {
		goto L
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
L:
	m.G0 = n + 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bg == 255 {
		goto M
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b+16)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto N
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	i = t
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto O
P:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aI = Q
	goto H
I:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aj == -1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj + 1
	goto K
M:
	if l2 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	al = 16
	bh = m.G0
	o = bh - al
	m.G0 = o
	bi = *(*int32)(unsafe.Add(a, uint32(b+al)))
	f = *(*int32)(unsafe.Add(a, uint32(bi)))
	aJ = *(*int64)(unsafe.Add(a, _consts[7]))
	if aJ != 0 {
		T = aJ
		goto R
	}
	bU = *(*int64)(unsafe.Add(a, _consts[8]))
	B = bU
S:
	if B == -1 {
		goto T
	}
	bj = 0
	S = B + 1
	H = *(*int64)(unsafe.Add(a, _consts[8]))
	bk = base.B2i32(H == B)
	if H == B {
		goto U
	}
	aK = H
V:
	*(*int64)(unsafe.Add(a, _consts[8])) = aK
	if bk == 0 {
		B = H
		goto S
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = S
	T = S
R:
	bV = *(*int64)(unsafe.Add(a, uint32(f)))
	if T == bV {
		goto W
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(am)
	if am != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = T
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b+8, o+8, 1105117, 1)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ao
	if ao != 0 {
		goto Z
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
Z:
	m.G0 = o + 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bo == 255 {
		goto aa
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b+16)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto ab
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	i = u
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto ac
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = Fn1176(m, bp, j)
	a = m.M
	if ap != 0 {
		i = ap
		goto a
	}
	if l2 == 1 {
		goto c
	}
	K = l1 + 4
	aq = l2<<2 + -4
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ar = 16
	br = m.G0
	p = br - ar
	m.G0 = p
	bs = *(*int32)(unsafe.Add(a, uint32(b+ar)))
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	aL = *(*int64)(unsafe.Add(a, _consts[7]))
	if aL != 0 {
		V = aL
		goto ae
	}
	bY = *(*int64)(unsafe.Add(a, _consts[8]))
	C = bY
af:
	if C == -1 {
		goto ag
	}
	bt = 0
	U = C + 1
	I = *(*int64)(unsafe.Add(a, _consts[8]))
	bu = base.B2i32(I == C)
	if I == C {
		goto ah
	}
	aM = I
ai:
	*(*int64)(unsafe.Add(a, _consts[8])) = aM
	if bu == 0 {
		C = I
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = U
	V = U
ae:
	bZ = *(*int64)(unsafe.Add(a, uint32(g)))
	if V == bZ {
		goto aj
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(as)
	if as != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = V
al:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b+8, p+8, 1105101, 1)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = au
	if au != 0 {
		goto am
	}
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bx)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
am:
	m.G0 = p + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if by != 255 {
		goto an
	}
	av = Fn1176(m, bq, j)
	a = m.M
	if av != 0 {
		i = av
		goto a
	}
	aw = aq + -4
	if aw == 0 {
		goto c
	}
	K = K + 4
	aq = aw
	goto ad
ao:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aK = S
	goto V
W:
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if an == -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an + 1
	goto Y
aa:
	i = 0
	goto a
ap:
	i = v
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ax = 16
	bz = m.G0
	q = bz - ax
	m.G0 = q
	bA = *(*int32)(unsafe.Add(a, uint32(b+ax)))
	h = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = *(*int64)(unsafe.Add(a, _consts[7]))
	if aN != 0 {
		X = aN
		goto aq
	}
	b2 = *(*int64)(unsafe.Add(a, _consts[8]))
	D = b2
ar:
	if D == -1 {
		goto as
	}
	bB = 0
	W = D + 1
	J = *(*int64)(unsafe.Add(a, _consts[8]))
	bC = base.B2i32(J == D)
	if J == D {
		goto at
	}
	aO = J
au:
	*(*int64)(unsafe.Add(a, _consts[8])) = aO
	if bC == 0 {
		D = J
		goto ar
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = W
	X = W
aq:
	b3 = *(*int64)(unsafe.Add(a, uint32(h)))
	if X == b3 {
		goto av
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(ay)
	if ay != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = X
ax:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	Fn1703(m, b+8, q+8, 1105117, 1)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aA
	if aA != 0 {
		goto ay
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
ay:
	m.G0 = q + 16
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bG != 255 {
		goto az
	}
	i = 0
	goto a
an:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	w = Fn1864(m, 20)
	a = m.M
	if w != 0 {
		goto aA
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aM = U
	goto ai
aj:
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if at == -1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at + 1
	goto al
aC:
	i = w
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto aC
aD:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aO = W
	goto au
av:
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if az == -1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az + 1
	goto ax
az:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	x = Fn1864(m, 20)
	a = m.M
	if x != 0 {
		goto aE
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	i = x
	goto a
aE:
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto aF
aG:
	i = r
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aC
	bH = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bH
	b6 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(r))) = b6
	goto aG
}
func Fn1297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bF, b, bG, l, bH, au, bI, n, bJ, e, bK, bL, av, bM, aw, bN int32
	var ax, bO, bP, u, bQ, ay, az, bR, o, bS, f, bT, bU, aA, bV, aB int32
	var bW, aC, bX, bY, v, aD, bZ, p, b0, g, b1, b2, aE, b3, aF, b4 int32
	var aG, b5, b6, w, aH, b7, q, b8, h, b9, ca, aI, cb, aJ, cc, aK int32
	var cd, ce, x, cf, c, T, aL, aM, aN, aO, aP, aQ, aR, cg, ch, aS int32
	var U, aT, aU, aV, aW, aX, ci, V, aY, cj, aZ, ck, W, cl, cm, X int32
	var a0, Y, a1, cn, r, co, i, cp, cq, a2, cr, a3, cs, a4, ct, cu int32
	var cv, d, Z, a5, a6, a7, a8, a9, ba, bb, cw, cx, bc, aa, bd, be int32
	var bf, bg, bh, cy, ab, bi, cz, bj, cA, ac, cB, cC, ad, bk, y, bl int32
	var cD, s, cE, j, cF, cG, bm, cH, bn, cI, bo, cJ, cK, z, bp, bq int32
	var t, cL, k int32
	var br, cM, A, ae, G, bs, af, cN, cO, cP, bt, cQ, B, ag, H, bu int64
	var ah, cR, cS, cT, bv, cU, C, ai, I, bw, aj, cV, cW, cX, bx, cY int64
	var D, ak, J, by, al, cZ, c0, c1, am, K, bz, an, L, N, c2, ao int64
	var bA, c3, E, ap, O, bB, aq, c4, P, bC, ar, Q, R, c5, c6, c7 int64
	var bD, c8, F, as, S, bE, at, c9, da, db, dc int64
	_, _, _, _, _, _ = bK, bT, b1, b9, cp, cF
	bF = m.G0
	b = bF - 32
	m.G0 = b
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bG != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bH == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	au = 16
	bI = m.G0
	n = bI - au
	m.G0 = n
	bJ = *(*int32)(unsafe.Add(a, uint32(b+au)))
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	br = *(*int64)(unsafe.Add(a, _consts[7]))
	if br != 0 {
		af = br
		goto e
	}
	cM = *(*int64)(unsafe.Add(a, _consts[8]))
	A = cM
f:
	if A == -1 {
		goto g
	}
	bK = 0
	ae = A + 1
	G = *(*int64)(unsafe.Add(a, _consts[8]))
	bL = base.B2i32(G == A)
	if G == A {
		goto h
	}
	bs = G
i:
	*(*int64)(unsafe.Add(a, _consts[8])) = bs
	if bL == 0 {
		A = G
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = ae
	af = ae
e:
	cN = *(*int64)(unsafe.Add(a, uint32(e)))
	if af == cN {
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(av)
	if av != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = af
l:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b+8, n+8, 1105101, 1)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	if ax != 0 {
		goto m
	}
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bO)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
m:
	m.G0 = n + 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bP == 255 {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b+16)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	bp = b + 16
	bq = 0
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto o
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bQ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bQ)
	ay = Fn1159(m, l, l1, l2)
	a = m.M
	if ay != 0 {
		k = ay
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	az = 16
	bR = m.G0
	o = bR - az
	m.G0 = o
	bS = *(*int32)(unsafe.Add(a, uint32(b+az)))
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	bt = *(*int64)(unsafe.Add(a, _consts[7]))
	if bt != 0 {
		ah = bt
		goto p
	}
	cQ = *(*int64)(unsafe.Add(a, _consts[8]))
	B = cQ
q:
	if B == -1 {
		goto r
	}
	bT = 0
	ag = B + 1
	H = *(*int64)(unsafe.Add(a, _consts[8]))
	bU = base.B2i32(H == B)
	if H == B {
		goto s
	}
	bu = H
t:
	*(*int64)(unsafe.Add(a, _consts[8])) = bu
	if bU == 0 {
		B = H
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = ag
	ah = ag
p:
	cR = *(*int64)(unsafe.Add(a, uint32(f)))
	if ah == cR {
		goto u
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(aA)
	if aA != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
w:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b+8, o+8, 1105116, 1)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	if aC != 0 {
		goto x
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
x:
	m.G0 = o + 16
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bY == 255 {
		goto y
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b+16)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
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
	bs = ae
	goto i
j:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw + 1
	goto l
B:
	k = u
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto B
C:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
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
	bu = ag
	goto t
u:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aB == -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB + 1
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	aD = 16
	bZ = m.G0
	p = bZ - aD
	m.G0 = p
	b0 = *(*int32)(unsafe.Add(a, uint32(b+aD)))
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	bv = *(*int64)(unsafe.Add(a, _consts[7]))
	if bv != 0 {
		aj = bv
		goto D
	}
	cU = *(*int64)(unsafe.Add(a, _consts[8]))
	C = cU
E:
	if C == -1 {
		goto F
	}
	b1 = 0
	ai = C + 1
	I = *(*int64)(unsafe.Add(a, _consts[8]))
	b2 = base.B2i32(I == C)
	if I == C {
		goto G
	}
	bw = I
H:
	*(*int64)(unsafe.Add(a, _consts[8])) = bw
	if b2 == 0 {
		C = I
		goto E
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = ai
	aj = ai
D:
	cV = *(*int64)(unsafe.Add(a, uint32(g)))
	if aj == cV {
		goto I
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(aE)
	if aE != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = aj
K:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b+8, p+8, 1105099, 1)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	if aG != 0 {
		goto L
	}
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(b5)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
L:
	m.G0 = p + 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if b6 == 255 {
		goto M
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b+16)))
	w = Fn1864(m, 20)
	a = m.M
	if w != 0 {
		goto N
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	k = v
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto O
P:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bw = ai
	goto H
I:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aF == -1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aF + 1
	goto K
M:
	if l4 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	aH = 16
	b7 = m.G0
	q = b7 - aH
	m.G0 = q
	b8 = *(*int32)(unsafe.Add(a, uint32(b+aH)))
	h = *(*int32)(unsafe.Add(a, uint32(b8)))
	bx = *(*int64)(unsafe.Add(a, _consts[7]))
	if bx != 0 {
		al = bx
		goto R
	}
	cY = *(*int64)(unsafe.Add(a, _consts[8]))
	D = cY
S:
	if D == -1 {
		goto T
	}
	b9 = 0
	ak = D + 1
	J = *(*int64)(unsafe.Add(a, _consts[8]))
	ca = base.B2i32(J == D)
	if J == D {
		goto U
	}
	by = J
V:
	*(*int64)(unsafe.Add(a, _consts[8])) = by
	if ca == 0 {
		D = J
		goto S
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = ak
	al = ak
R:
	cZ = *(*int64)(unsafe.Add(a, uint32(h)))
	if al == cZ {
		goto W
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(aI)
	if aI != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = al
Y:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	Fn1703(m, b+8, q+8, 1105117, 1)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aK
	if aK != 0 {
		goto Z
	}
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cd)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
Z:
	m.G0 = q + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ce == 255 {
		goto aa
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	x = Fn1864(m, 20)
	a = m.M
	if x != 0 {
		goto ab
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	k = w
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto ac
Q:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	cf = m.G0
	c = cf - 64
	m.G0 = c
	if uint64(am) < 10000 {
		L = am
		U = 20
		goto ad
	}
	K = am
	T = 20
ae:
	aL = c + 16 + T
	aM = -4
	bz = 10000
	an = base.I64_div_u_s(K, bz)
	aN = base.I32_wrap_i64(K - an*bz)
	aO = 65535
	aP = 100
	aQ = base.I32_div_u_s(aN&aO, aP)
	aR = 1
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<(uint(aR)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(aL+aM))) = uint16(cg)
	ch = int32(*(*uint16)(unsafe.Add(a, uint32((aN-aQ*aP)&aO<<(uint(aR)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(aL+-2))) = uint16(ch)
	aS = T + aM
	if 99999999 < uint64(K) {
		K = an
		T = aS
		goto ae
	}
	L = an
	U = aS
ad:
	if uint64(L) <= 99 {
		N = L
		V = U
		goto af
	}
	aT = U + -2
	aU = base.I32_wrap_i64(L)
	aV = 65535
	aW = 100
	aX = base.I32_div_u_s(aU&aV, aW)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32((aU-aX*aW)&aV<<1)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(c+16+aT))) = uint16(ci)
	N = base.I64_extend_i32_u(aX)
	V = aT
af:
	if uint64(N) < 10 {
		goto ag
	}
	aY = V + -2
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)<<1)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(c+16+aY))) = uint16(cj)
	W = aY
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l
	Fn1734(m, c+8, c+60, c+16+W, 20-W)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cl == 255 {
		X = 0
		goto ai
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c2
	cm = Fn1550(m, c+16)
	a = m.M
	X = cm
ai:
	m.G0 = c + 64
	if X != 0 {
		k = X
		goto a
	}
	if l4 == 1 {
		goto c
	}
	a0 = l4<<2 + -4
	Y = l3 + 4
aj:
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	a1 = 16
	cn = m.G0
	r = cn - a1
	m.G0 = r
	co = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	i = *(*int32)(unsafe.Add(a, uint32(co)))
	bA = *(*int64)(unsafe.Add(a, _consts[7]))
	if bA != 0 {
		aq = bA
		goto ak
	}
	c3 = *(*int64)(unsafe.Add(a, _consts[8]))
	E = c3
al:
	if E == -1 {
		goto am
	}
	cp = 0
	ap = E + 1
	O = *(*int64)(unsafe.Add(a, _consts[8]))
	cq = base.B2i32(O == E)
	if O == E {
		goto an
	}
	bB = O
ao:
	*(*int64)(unsafe.Add(a, _consts[8])) = bB
	if cq == 0 {
		E = O
		goto al
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = ap
	aq = ap
ak:
	c4 = *(*int64)(unsafe.Add(a, uint32(i)))
	if aq == c4 {
		goto ap
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(a2)
	if a2 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = aq
ar:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	Fn1703(m, b+8, r+8, 1105101, 1)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a4
	if a4 != 0 {
		goto as
	}
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
as:
	m.G0 = r + 16
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cu != 255 {
		goto at
	}
	cv = m.G0
	d = cv - 64
	m.G0 = d
	if uint64(ao) < 10000 {
		Q = ao
		aa = 20
		goto au
	}
	P = ao
	Z = 20
av:
	a5 = d + 16 + Z
	a6 = -4
	bC = 10000
	ar = base.I64_div_u_s(P, bC)
	a7 = base.I32_wrap_i64(P - ar*bC)
	a8 = 65535
	a9 = 100
	ba = base.I32_div_u_s(a7&a8, a9)
	bb = 1
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<(uint(bb)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(a5+a6))) = uint16(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32((a7-ba*a9)&a8<<(uint(bb)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(a5+-2))) = uint16(cx)
	bc = Z + a6
	if 99999999 < uint64(P) {
		P = ar
		Z = bc
		goto av
	}
	Q = ar
	aa = bc
au:
	if uint64(Q) <= 99 {
		R = Q
		ab = aa
		goto aw
	}
	bd = aa + -2
	be = base.I32_wrap_i64(Q)
	bf = 65535
	bg = 100
	bh = base.I32_div_u_s(be&bf, bg)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32((be-bh*bg)&bf<<1)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(d+16+bd))) = uint16(cy)
	R = base.I64_extend_i32_u(bh)
	ab = bd
aw:
	if uint64(R) < 10 {
		goto ax
	}
	bi = ab + -2
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(R)<<1)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(d+16+bi))) = uint16(cz)
	ac = bi
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l
	Fn1734(m, d+8, d+60, d+16+ac, 20-ac)
	a = m.M
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cB == 255 {
		ad = 0
		goto az
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c5
	cC = Fn1550(m, d+16)
	a = m.M
	ad = cC
az:
	m.G0 = d + 64
	if ad != 0 {
		k = ad
		goto a
	}
	bk = a0 + -4
	if bk == 0 {
		goto c
	}
	a0 = bk
	Y = Y + 4
	goto aj
aA:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	by = ak
	goto V
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aJ == -1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ + 1
	goto Y
aa:
	k = 0
	goto a
aB:
	k = x
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto aB
ag:
	aZ = V + -1
	ck = base.I32_wrap_i64(N) | 48
	*(*uint8)(unsafe.Add(a, uint32(c+16+aZ))) = uint8(ck)
	W = aZ
	goto ah
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	bl = 16
	cD = m.G0
	s = cD - bl
	m.G0 = s
	cE = *(*int32)(unsafe.Add(a, uint32(b+bl)))
	j = *(*int32)(unsafe.Add(a, uint32(cE)))
	bD = *(*int64)(unsafe.Add(a, _consts[7]))
	if bD != 0 {
		at = bD
		goto aC
	}
	c8 = *(*int64)(unsafe.Add(a, _consts[8]))
	F = c8
aD:
	if F == -1 {
		goto aE
	}
	cF = 0
	as = F + 1
	S = *(*int64)(unsafe.Add(a, _consts[8]))
	cG = base.B2i32(S == F)
	if S == F {
		goto aF
	}
	bE = S
aG:
	*(*int64)(unsafe.Add(a, _consts[8])) = bE
	if cG == 0 {
		F = S
		goto aD
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = as
	at = as
aC:
	c9 = *(*int64)(unsafe.Add(a, uint32(j)))
	if at == c9 {
		goto aH
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(s)+15)) = uint8(bm)
	if bm != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = at
aJ:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	Fn1703(m, b+8, s+8, 1105117, 1)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bo = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bo
	if bo != 0 {
		goto aK
	}
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(cJ)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
aK:
	m.G0 = s + 16
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cK != 255 {
		goto aL
	}
	k = 0
	goto a
at:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	y = Fn1864(m, 20)
	a = m.M
	if y != 0 {
		goto aM
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn1598(m, 0, r+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bB = ap
	goto ao
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a3 == -1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a3 + 1
	goto ar
ax:
	bj = ab + -1
	cA = base.I32_wrap_i64(R) | 48
	*(*uint8)(unsafe.Add(a, uint32(d+16+bj))) = uint8(cA)
	ac = bj
	goto ay
aO:
	k = y
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	goto aO
aP:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn1598(m, 0, s+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bE = as
	goto aG
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bn == -1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bn + 1
	goto aJ
aL:
	da = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b+16)))
	z = Fn1864(m, 20)
	a = m.M
	if z != 0 {
		goto aQ
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	k = z
	goto a
aQ:
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto aR
aS:
	k = t
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bq
	cL = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cL
	dc = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dc
	goto aS
}
func Fn1407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var N, b, g, c, O, P, Q, s, R, i, n, t, u, v, w, o int32
	var j, x, y, z, A, S, T, B, U, p, V, d, C, W, D, E int32
	var q, X, Y, Z, aa, ab, F, e, ac, G, f, ad, h int32
	var H, k, I, r, J, K, l, L float64
	var ae, af, ag, ah int64
	N = m.G0
	b = N - 32
	m.G0 = b
	g = l1 + 12
	c = 0
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if O != 1 {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	i = P
c:
	if uint32((i+-48)&255) < 10 {
		goto i
	}
	n = i & 255
	if n == 46 {
		goto j
	}
	if n == 69 {
		goto d
	}
	if n == 101 {
		goto d
	}
	H = base.F64_convert_i64_u(l3)
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	v = c >> 31
	w = c ^ v - v
	if uint32(w) < 309 {
		z = w
		A = c
		r = H
		goto k
	}
	o = c
	k = H
l:
	if base.F64_eq(k, float64(0)) != 0 {
		l = k
		goto e
	}
	if -1 < o {
		goto m
	}
	I = base.F64_div(k, float64(1e+308))
	j = o + 308
	x = j >> 31
	y = j ^ x - x
	if 309 <= uint32(y) {
		o = j
		k = I
		goto l
	}
	z = y
	A = j
	r = I
k:
	J = *(*float64)(unsafe.Add(a, uint32(z<<3)+uint32(_consts[19])))
	if -1 < A {
		goto n
	}
	l = base.F64_div(r, J)
e:
	if l2 != 0 {
		goto o
	}
	L = base.F64_neg(l)
p:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 32
	return
q:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b+16)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto r
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1405(m, l0, l1, l2, l3, c)
	a = m.M
	goto a
j:
	Fn1404(m, l0, l1, l2, l3, c)
	a = m.M
	goto a
n:
	K = base.F64_mul(r, J)
	if base.F64_ne(base.F64_abs(K), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		l = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14
	G = b + 16
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto s
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14
	F = b + 16
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto t
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1053(m, b+8, l1+24)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch Q + -254 {
	case 0:
		i = 0
		goto c
	case 1:
	default:
		goto q
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(s)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(R)
	i = s
	goto c
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(T)
	if S != 1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == -1 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p != B {
		goto f
	}
	V = m.G0
	d = V - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = C << 1
	E = 8
	if uint32(E) < uint32(D) {
		goto u
	}
	q = E
v:
	Fn28(m, d+4, C, W, q)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 1 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = c + 1
	goto g
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(ab+p))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p + 1
	goto b
u:
	q = D
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa
	m.G0 = d + 16
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	ae = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	ad = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	af = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(f))) = af
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto z
o:
	L = l
	goto p
}
func Fn1412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, p, O, q, r, h, e, k, s, t, u, l, n, v, i int32
	var j, P, o, Q, w, x, R, y, z, S, A, B, T, C, D, U int32
	var E, F, V, G, H, W, I, f, c, d, X, Y, Z, g, J int32
	var K, aa, L int64
	N = m.G0
	b = N - 32
	m.G0 = b
	switch l2 {
	case 0:
		c = 1074276
		d = 38
		goto a
	case 1:
		goto d
	default:
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = O
e:
	r = base.B2i32(q&255 == 43)
	h = l1 + r
	e = l2 - r
	if uint32(e) < 9 {
		goto f
	}
	k = h
	s = 0
	t = e
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = base.I64_extend_i32_u(s) * 10
	if base.I32_wrap_i64(int64(uint64(K)>>32)) != 0 {
		goto h
	}
	l = u + -48
	if uint32(l) < 10 {
		goto i
	}
j:
	c = 1074314
	d = 29
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	X = Fn117(m, b+12, c, d)
	a = m.M
	if X != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
l:
	m.G0 = b + 32
	return
k:
	Z = m.G0
	g = Z - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 1107644
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1107628
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 31
	L = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(L)%64) | base.I64_extend_i32_u(g+8)
	J = 16
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(J)<<(uint(L)%64) | base.I64_extend_i32_u(g)
	Fn92(m, 1050157, g+J, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch p + -43 {
	case 0, 2:
		c = 1074314
		d = 29
		goto a
	default:
		q = p
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto l
m:
	i = 1074314
	j = 29
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	o = P + -48
	if 9 < uint32(o) {
		c = i
		d = j
		goto a
	}
	if e == 1 {
		f = o
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	w = Q + -48
	if 9 < uint32(w) {
		c = i
		d = j
		goto a
	}
	x = w + o*10
	if e == 2 {
		f = x
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	y = R + -48
	if 9 < uint32(y) {
		c = i
		d = j
		goto a
	}
	z = y + x*10
	if e == 3 {
		f = z
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	A = S + -48
	if 9 < uint32(A) {
		c = i
		d = j
		goto a
	}
	B = A + z*10
	if e == 4 {
		f = B
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	C = T + -48
	if 9 < uint32(C) {
		c = i
		d = j
		goto a
	}
	D = C + B*10
	if e == 5 {
		f = D
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	E = U + -48
	if 9 < uint32(E) {
		c = i
		d = j
		goto a
	}
	F = E + D*10
	if e == 6 {
		f = F
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	G = V + -48
	if 9 < uint32(G) {
		c = i
		d = j
		goto a
	}
	H = G + F*10
	if e == 7 {
		f = H
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	I = W + -48
	if 9 < uint32(I) {
		c = i
		d = j
		goto a
	}
	f = I + H*10
	goto b
f:
	if e != 0 {
		goto m
	}
	f = 0
	goto b
c:
	c = 1074343
	d = 38
	goto a
i:
	n = l + base.I32_wrap_i64(K)
	if uint32(n) < uint32(l) {
		goto c
	}
	v = t + -1
	if v == 0 {
		f = n
		goto b
	}
	k = k + 1
	s = n
	t = v
	goto g
h:
	if 10 <= uint32((u+-48)&255) {
		goto j
	}
	goto c
	goto c
}
func Fn1496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, z, j, k, A, l, h, n, o, B, d, C, D, E, F int32
	var G, c, p, q, r, i, H, s, f, I, t, J, u, K, v, e int32
	var g, L, N, w, x int64
	y = m.G0
	b = y - 48
	m.G0 = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch z {
	default:
	case 1:
		e = l0
		goto a
	case 2:
		goto d
	}
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if j == k {
		goto b
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
e:
	Fn1645(m, l0, 482)
	a = m.M
	e = l0
a:
	m.G0 = b + 48
	return e
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 0
	goto a
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	l = m.Wasi_snapshot_preview1.Random_get(m, b+16, int32(32))
	a = m.M
	if l == 0 {
		goto g
	}
	h = Fn1865(m, 4)
	a = m.M
	if h == 0 {
		goto h
	}
	n = l & 65535
	if n != 0 {
		goto i
	}
	o = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1108404
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(481))<<32 | base.I64_extend_i32_u(b+8)
	B = m.G0
	d = B - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1049931
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1108276
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1632(m, 344, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = 4
	Fn1632(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = Fn1865(m, 344)
	a = m.M
	if c == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	p = 0
	base.MemoryFill(m, c+8, p, int32(256))
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 64
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = p
	x = 65536
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = x
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(r)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if q == r {
		goto l
	}
	switch q {
	default:
		goto e
	case 1:
		goto f
	case 2:
		goto m
	}
i:
	o = n
	goto j
m:
	Fn1498(m, b+16)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J != 3 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.T0[K].(func(*base.Module, int32))(m, u)
	a = m.M
n:
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		e = l0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f == -1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = I + -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	if t != 0 {
		goto c
	}
	Fn1867(m, f)
	a = m.M
c:
	e = l0
	goto a
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float32 {
	a := m.M
	var bb, b, x, y, z, X, A, Y, Z, aa, ab, ac, B, i, bc, j int32
	var bd, be, bf, ad, C, ae, af, ag, D, ah, bg, ai, aj, ak, al, am int32
	var E, bh, an, bi, ao, bj, k, d, F, e, ap, f, G, aq, ar, c int32
	var as, at, l, n, o, p, au, av, aw, ax, ay, H, az, aA, I, aB int32
	var aC, aD, aE, aF, q, aG, aH, aI, aJ, J, r, bk, s, bl, bm, bn int32
	var K, L, aK, aL, N, aM, aN, bo, aO, aP, t, aQ, aR, aS, aT, aU int32
	var O, u, bp, v, bq, br, bs, P, Q, aV, aW, aX, aY, R, bt, aZ int32
	var a0, w, S, a1, a2, a3, bu, g, a4, bv, a5, h, bw, bx, by, bz int32
	var bA, a6, bB, bC, bD int32
	var a7, T, U, V, W, a8, a9, ba float32
	bb = m.G0
	b = bb - 32
	m.G0 = b
	if uint32(l1) < 16 {
		goto h
	}
	x = (l0 + 3) & -4
	y = x - l0
	if uint32(l1) < uint32(y) {
		goto d
	}
	z = l1 - y
	X = int32(uint32(z) >> 2)
	if X == 0 {
		goto d
	}
	A = z & 3
	Y = 0
	if x == l0 {
		al = Y
		goto i
	}
	Z = 0
	aa = l0 - x
	if 4294967292 < uint32(aa) {
		ae = Z
		af = Z
		goto j
	}
	ab = 0
	ac = ab
	B = ab
k:
	i = l0 + B
	bc = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = -65
	bd = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	be = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	ad = ac + base.B2i32(j < bc) + base.B2i32(j < bd) + base.B2i32(j < be) + base.B2i32(j < bf)
	C = B + 4
	if C != 0 {
		ac = ad
		B = C
		goto k
	}
	ae = ad
	af = C
j:
	ag = ae
	D = l0 + af
	ah = aa
l:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ai = ag + base.B2i32(-65 < bg)
	aj = 1
	ak = ah + aj
	if ak != 0 {
		ag = ai
		D = D + aj
		ah = ak
		goto l
	}
	al = ai
i:
	am = l0 + y
	if A == 0 {
		k = Y
		goto a
	}
	E = am + z&2147483644
	bh = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	an = base.B2i32(-65 < bh)
	if A == 1 {
		k = an
		goto a
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(E)+1)))
	ao = an + base.B2i32(-65 < bi)
	if A == 2 {
		k = ao
		goto a
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	k = ao + base.B2i32(-65 < bj)
a:
	d = X
	F = k + al
	e = am
m:
	if d == 0 {
		t = F
		goto b
	}
	ap = 192
	if uint32(d) < uint32(ap) {
		goto n
	}
	f = ap
o:
	G = f & 3
	aq = f << 2
	ar = aq & 1008
	if ar != 0 {
		goto p
	}
	H = 0
q:
	az = 16711935
	aA = int32(uint32((int32(uint32(H)>>8)&az+H&az)*65537)>>16) + F
	if G == 0 {
		d = d - f
		F = aA
		e = e + aq
		goto m
	}
	I = e + f&252<<2
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	aC = (int32(uint32(aB^-1)>>7) | int32(uint32(aB)>>6)) & 16843009
	if G == 1 {
		q = aC
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = (int32(uint32(aD^-1)>>7)|int32(uint32(aD)>>6))&16843009 + aC
	if G == 2 {
		q = aE
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = (int32(uint32(aF^-1)>>7)|int32(uint32(aF)>>6))&16843009 + aE
e:
	t = int32(uint32((int32(uint32(q)>>8)&459007+q&16711935)*65537)>>16) + aA
b:
	aQ = t
r:
	w = aQ
c:
	Fn1517(m, b+8, l0, l1)
	a = m.M
	Fn1517(m, b+20, l2, l3)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = float32(0)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a1 == 0 {
		V = a7
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a2 == 0 {
		V = a7
		goto f
	}
	a3 = 12
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = S
	T = float32(0)
s:
	a4 = g + 12
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = a2 * a3
	h = bu
t:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if bv != bw {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	by = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bx != by {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bz == bA {
		goto u
	}
g:
	a6 = a5 + -12
	if a6 != 0 {
		a5 = a6
		h = h + 12
		goto t
	}
	U = T
v:
	if a4 != S+a1*a3 {
		g = a4
		T = U
		goto s
	}
	V = U
f:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bB != 0 {
		bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn1868(m, bC)
		a = m.M
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bD != 0 {
		Fn1868(m, S)
		a = m.M
	}
	m.G0 = b + 32
	W = base.F32_div(V, base.F32_convert_i32_u(w+1))
	if base.F32_le(W, float32(1)) != 0 {
		goto w
	}
	a8 = float32(0)
x:
	a9 = float32(0)
	if base.F32_ge(W, a9) != 0 {
		goto y
	}
	ba = a9
z:
	return ba
h:
	if l1 != 0 {
		goto A
	}
	w = 0
	goto c
d:
	if l1 != 0 {
		goto B
	}
	aQ = 0
	goto r
n:
	f = d
	goto o
p:
	c = e
	as = 0
C:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	l = -1
	n = 7
	o = 6
	p = 16843009
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ax = (int32(uint32(at^l)>>(uint(n)%32))|int32(uint32(at)>>(uint(o)%32)))&p + as + (int32(uint32(au^l)>>(uint(n)%32))|int32(uint32(au)>>(uint(o)%32)))&p + (int32(uint32(av^l)>>(uint(n)%32))|int32(uint32(av)>>(uint(o)%32)))&p + (int32(uint32(aw^l)>>(uint(n)%32))|int32(uint32(aw)>>(uint(o)%32)))&p
	ay = c + 16
	if ay != e+ar {
		c = ay
		as = ax
		goto C
	}
	H = ax
	goto q
B:
	aG = l1 & 3
	aH = 0
	if uint32(l1) < 4 {
		aK = aH
		aL = aH
		goto D
	}
	aI = 0
	aJ = aI
	J = aI
E:
	r = l0 + J
	bk = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = -65
	bl = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(r+2))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(r+3))))
	K = aJ + base.B2i32(s < bk) + base.B2i32(s < bl) + base.B2i32(s < bm) + base.B2i32(s < bn)
	L = J + 4
	if l1&-4 != L {
		aJ = K
		J = L
		goto E
	}
	if aG == 0 {
		t = K
		goto b
	}
	aK = K
	aL = L
D:
	N = l0 + aL
	aM = aG
	aN = aK
F:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aO = aN + base.B2i32(-65 < bo)
	aP = aM + -1
	if aP != 0 {
		N = N + 1
		aM = aP
		aN = aO
		goto F
	}
	t = aO
	goto b
A:
	aR = l1 & 3
	aS = 0
	if uint32(l1) < 4 {
		aV = aS
		aW = aS
		goto G
	}
	aT = 0
	aU = aT
	O = aT
H:
	u = l0 + O
	bp = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	v = -65
	bq = int32(*(*int8)(unsafe.Add(a, uint32(u+1))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(u+2))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(u+3))))
	P = aU + base.B2i32(v < bp) + base.B2i32(v < bq) + base.B2i32(v < br) + base.B2i32(v < bs)
	Q = O + 4
	if l1&12 != Q {
		aU = P
		O = Q
		goto H
	}
	if aR == 0 {
		w = P
		goto c
	}
	aV = P
	aW = Q
G:
	aX = aV
	aY = aR
	R = l0 + aW
I:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aZ = aX + base.B2i32(-65 < bt)
	a0 = aY + -1
	if a0 != 0 {
		aX = aZ
		aY = a0
		R = R + 1
		goto I
	}
	w = aZ
	goto c
u:
	U = base.F32_add(T, float32(1))
	goto v
w:
	a8 = W
	goto x
y:
	ba = a8
	goto z
}
func Fn1517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c6, b, bo, aG, ak, al, bp, bq, aH, br, f, c7, D, c8, bs, aI int32
	var c9, bt, da, u, am, bu, bv, g, db, E, dc, bw, aJ, dd, bx, de int32
	var F, h, df, G, dg, by, aK, dh, bz, di, aL, bA, H, dj, aM, an int32
	var I, p, bB, bC, dk, aN, v, dl, aO, bD, bE, bF, bG, aP, ao, bH int32
	var bI, q, J, K, ap, bJ, w, bK, dm, aQ, aR, L, bL, dn, aS, N int32
	var bM, do, bN, aT, bO, bP, bQ, aq, bR, dp, O, bS, bT, bU, bV, bW int32
	var bX, x, P, Q, ar, bY, bZ, b0, b1, aU, b2, dq, b3, as, b4, aV int32
	var aW, b5, R, aX, dr, at, c, au, b6, b7, aY, b8, i, ds, S, dt int32
	var b9, aZ, du, ca, dv, y, av, cb, cc, j, dw, T, dx, cd, a0, dy int32
	var ce, dz, U, k, dA, V, dB, cf, a1, dC, cg, dD, a2, ch, W, dE int32
	var a3, a4, ci, aw, a5, e, ax, X, r, cj, ck, dF, a6, z, dG, a7 int32
	var cl, cm, cn, co, a8, ay, cp, cq, s, Y, Z, az, cr, A, cs, dH int32
	var a9, ba, aa, ct, dI, bb, ab, cu, dJ, cv, bc, cw, cx, cy, aA, cz int32
	var dK, ac, cA, cB, cC, cD, cE, cF, B, ad, ae, aB, cG, cH, cI, cJ int32
	var bd, cK, aC, dL, cL, be, dM, t, bf, cM, cN, dN, cO, bg, cP, bh int32
	var dO, dP, dQ, dR, dS, dT, bi, cQ, cR, dU, cS, aD, d, aE, cT, cU int32
	var bj, cV, l, dV, af, dW, cW, bk, dX, cX, dY, C, aF, cY, cZ, n int32
	var dZ, ag, d0, c0, bl, d1, c1, d2, ah, o, d3, ai, d4, c2, bm, d5 int32
	var c3, d6, bn, c4, aj, d7, d8 int32
	var c5, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	c6 = m.G0
	b = c6 - 160
	m.G0 = b
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	bo = 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 137438953504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	aG = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	ak = b + 68
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch al + 3 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	bp = -1
	if al == bp {
		goto H
	}
	bq = bp
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	if al != -1 {
		u = al
		goto d
	}
G:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aH == -2 {
		goto J
	}
	br = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	if aH != br {
		u = aH
		goto d
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -3
F:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f == c7 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if -1 < base.I32_extend8_s(D) {
		u = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 2
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bs = c8 & 63
	aI = D & 31
	if 223 < uint32(D) {
		goto K
	}
	u = aI<<6 | bs
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am == -2 {
		goto L
	}
	bu = -1
	if am == bu {
		goto M
	}
	bv = bu
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if am != -1 {
		F = am
		goto g
	}
L:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == db {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if -1 < base.I32_extend8_s(E) {
		F = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bw = dc & 63
	aJ = E & 31
	if 223 < uint32(E) {
		goto O
	}
	F = aJ<<6 | bw
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h == df {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if -1 < base.I32_extend8_s(G) {
		H = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h + 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	by = dg & 63
	aK = G & 31
	if 223 < uint32(G) {
		goto Q
	}
	H = aK<<6 | by
h:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ak))) = u
R:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dj == -1 {
		goto S
	}
	aM = b + 80
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == -3 {
		goto T
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 0 {
		goto U
	}
	if I == -2 {
		goto V
	}
	bB = base.B2i32(I != -1)
	if p == -2 {
		v = bB
		goto m
	}
	v = base.B2i32(p != -1) + bB
m:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aO = dl - an
	bD = aO + v
	q = bD
	J = base.B2i32(uint32(v) <= uint32(bD))
	K = int32(uint32(aO)>>2) + v + base.B2i32(aO&3 != 0)
n:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bJ == -2 {
		goto W
	}
	w = base.B2i32(bJ != -1)
	if ap != 0 {
		goto X
	}
	aR = w
	L = w
t:
	if uint32(q) < uint32(L) {
		goto Y
	}
	bL = L
Z:
	aT = aR
	bO = L
	bP = bL
	bQ = 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bR == 0 {
		goto ab
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = dp - bR
	bS = int32(uint32(O) >> 2)
	bT = base.B2i32(O&3 != 0)
	if aq == -2 {
		goto ac
	}
	bU = base.B2i32(aq != -1)
	bV = O + bU
	x = bV
	P = bS + bT + bU
	Q = base.B2i32(uint32(O) <= uint32(bV))
o:
	if bQ == 0 {
		b0 = x
		b1 = Q
		goto ad
	}
	if J != 0 {
		goto ae
	}
	ar = bO
af:
	if uint32(ar) < uint32(x) {
		goto ag
	}
	bY = x
ah:
	if Q != 0 {
		goto ai
	}
	bZ = ar
aj:
	b0 = bZ
	b1 = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = b1
	if uint32(K) < uint32(aT) {
		goto ak
	}
	aU = aT
al:
	if uint32(aU) < uint32(P) {
		goto am
	}
	b2 = P
an:
	*(*int32)(unsafe.Add(a, uint32(aM))) = b2
	dq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b3 = dq + 1
	if b3 != 0 {
		goto ao
	}
	as = -1
ap:
	b4 = 4
	if uint32(b4) < uint32(as) {
		goto aq
	}
	aV = b4
ar:
	aW = aV * 12
	if uint32(as) <= 178956970 {
		goto as
	}
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(ak))) = -1
	goto R
H:
	bq = -2
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 3
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bt = bs<<6 | c9&63
	if !(240 <= uint32(D)) {
		u = bt | aI<<12
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 4
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	u = bt<<6 | da&63 | aI<<18&1835008
	goto d
M:
	bv = -2
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bx = bw<<6 | dd&63
	if !(240 <= uint32(E)) {
		F = bx | aJ<<12
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	F = bx<<6 | de&63 | aJ<<18&1835008
	goto g
s:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aL == -2 {
		goto a
	}
	bA = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA
	if aL == bA {
		goto a
	}
	H = aL
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto s
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h + 3
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bz = by<<6 | dh&63
	if !(240 <= uint32(G)) {
		H = bz | aK<<12
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h + 4
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	H = bz<<6 | di&63 | aK<<18&1835008
	goto h
u:
	m.G0 = b + 160
	return
v:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = dr
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(R))) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	ea = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eg
	at = b + 136
	c = b + 80
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch au + 3 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	b6 = -1
	if au == b6 {
		goto av
	}
	b7 = b6
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	if au != -1 {
		y = au
		goto e
	}
au:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aY == -2 {
		goto ax
	}
	b8 = -1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b8
	if aY != b8 {
		y = aY
		goto e
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -3
at:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == ds {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if -1 < base.I32_extend8_s(S) {
		y = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 2
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	b9 = dt & 63
	aZ = S & 31
	if 223 < uint32(S) {
		goto ay
	}
	y = aZ<<6 | b9
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av == -2 {
		goto az
	}
	cb = -1
	if av == cb {
		goto aA
	}
	cc = cb
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if av != -1 {
		U = av
		goto i
	}
az:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == dw {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if -1 < base.I32_extend8_s(T) {
		U = T
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	cd = dx & 63
	a0 = T & 31
	if 223 < uint32(T) {
		goto aC
	}
	U = a0<<6 | cd
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if k == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k == dA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if -1 < base.I32_extend8_s(V) {
		W = V
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k + 2
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cf = dB & 63
	a1 = V & 31
	if 223 < uint32(V) {
		goto aE
	}
	W = a1<<6 | cf
j:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(at))) = y
aF:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dE == -1 {
		goto x
	}
	a3 = 12
	a4 = 1
	ci = R
	aw = aX
aG:
	if a4 != aw {
		bi = ci
		cQ = aw
		goto y
	}
	a5 = b + 148
	e = b + 80
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X == -3 {
		goto aH
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ax == 0 {
		goto aI
	}
	if X == -2 {
		goto aJ
	}
	cj = base.B2i32(X != -1)
	if r == -2 {
		z = cj
		goto p
	}
	z = base.B2i32(r != -1) + cj
p:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = dG - ax
	cl = a7 + z
	s = cl
	Y = base.B2i32(uint32(z) <= uint32(cl))
	Z = int32(uint32(a7)>>2) + z + base.B2i32(a7&3 != 0)
q:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if cr == -2 {
		goto aK
	}
	A = base.B2i32(cr != -1)
	if az != 0 {
		goto aL
	}
	ba = A
	aa = A
z:
	if uint32(s) < uint32(aa) {
		goto aM
	}
	ct = aa
aN:
	bc = ba
	cw = aa
	cx = ct
	cy = 1
aO:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cz == 0 {
		goto aP
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ac = dK - cz
	cA = int32(uint32(ac) >> 2)
	cB = base.B2i32(ac&3 != 0)
	if aA == -2 {
		goto aQ
	}
	cC = base.B2i32(aA != -1)
	cD = ac + cC
	B = cD
	ad = cA + cB + cC
	ae = base.B2i32(uint32(ac) <= uint32(cD))
r:
	if cy == 0 {
		cI = B
		cJ = ae
		goto aR
	}
	if Y != 0 {
		goto aS
	}
	aB = cw
aT:
	if uint32(aB) < uint32(B) {
		goto aU
	}
	cG = B
aV:
	if ae != 0 {
		goto aW
	}
	cH = aB
aX:
	cI = cH
	cJ = 1
aR:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cJ
	if uint32(Z) < uint32(bc) {
		goto aY
	}
	bd = bc
aZ:
	if uint32(bd) < uint32(ad) {
		goto a0
	}
	cK = ad
a1:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cK
	aC = b + 56
	dL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cL = dL + 1
	if cL != 0 {
		goto a2
	}
	be = -1
a3:
	dM = m.G0
	t = dM - 16
	m.G0 = t
	bf = be + aw
	if uint32(be) <= uint32(bf) {
		goto a4
	}
	cM = 0
	Fn27(m, cM, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	goto u
A:
	bI = 0
	q = bI
	J = bH
	K = bI
	goto n
U:
	if I == -2 {
		goto a5
	}
	bE = base.B2i32(I != -1)
	bF = 1
	if p == -2 {
		aP = bF
		ao = bE
		goto B
	}
	aP = bF
	ao = base.B2i32(p != -1) + bE
B:
	q = ao
	J = aP
	K = ao
	goto n
V:
	if p == -2 {
		v = 0
		goto m
	}
	v = base.B2i32(p != -1)
	goto m
T:
	bC = 1
	if an == 0 {
		bH = bC
		goto A
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = dk - an
	q = aN
	J = bC
	K = int32(uint32(aN)>>2) + base.B2i32(aN&3 != 0)
	goto n
a5:
	bG = 1
	if p == -2 {
		bH = bG
		goto A
	}
	aP = bG
	ao = base.B2i32(p != -1)
	goto B
X:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = dn - ap
	N = aS + w
	if uint32(q) < uint32(N) {
		goto a6
	}
	bM = N
a7:
	do = base.B2i32(uint32(w) <= uint32(N))
	if uint32(w) <= uint32(N) {
		goto a8
	}
	bN = q
a9:
	aT = int32(uint32(aS)>>2) + w + base.B2i32(aS&3 != 0)
	bO = N
	bP = bN
	bQ = J | do
	goto aa
W:
	if ap == 0 {
		bK = 0
		aR = bK
		L = bK
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = dm - ap
	aR = int32(uint32(aQ)>>2) + base.B2i32(aQ&3 != 0)
	L = aQ
	goto t
Y:
	bL = q
	goto Z
a6:
	bM = q
	goto a7
a8:
	bN = bM
	goto a9
ac:
	x = O
	P = bS + bT
	Q = 1
	goto o
ab:
	bW = 1
	if aq == -2 {
		x = 0
		P = 0
		Q = bW
		goto o
	}
	bX = base.B2i32(aq != -1)
	x = bX
	P = bX
	Q = bW
	goto o
ae:
	ar = bP
	goto af
ag:
	bY = ar
	goto ah
ai:
	bZ = bY
	goto aj
ak:
	aU = K
	goto al
am:
	b2 = aU
	goto an
ao:
	as = b3
	goto ap
aq:
	aV = as
	goto ar
as:
	if aW == 0 {
		R = 4
		aX = 0
		goto v
	}
	b5 = Fn1865(m, aW)
	a = m.M
	if b5 != 0 {
		R = b5
		aX = aV
		goto v
	}
	Fn34(m, 4, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(at))) = -1
	goto aF
av:
	b7 = -2
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 3
	du = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ca = b9<<6 | du&63
	if !(240 <= uint32(S)) {
		y = ca | aZ<<12
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 4
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	y = ca<<6 | dv&63 | aZ<<18&1835008
	goto e
aA:
	cc = -2
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + 3
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ce = cd<<6 | dy&63
	if !(240 <= uint32(T)) {
		U = ce | a0<<12
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + 4
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	U = ce<<6 | dz&63 | a0<<18&1835008
	goto i
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a2 == -2 {
		goto b
	}
	ch = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ch
	if a2 == ch {
		goto b
	}
	W = a2
	goto j
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto w
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k + 3
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	cg = cf<<6 | dC&63
	if !(240 <= uint32(V)) {
		W = cg | a1<<12
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k + 4
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	W = cg<<6 | dD&63 | a1<<18&1835008
	goto j
x:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d8
	ei = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
	goto u
y:
	cR = bi + a3
	dU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = dU
	eh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(cR))) = eh
	cS = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	aD = b + 136
	d = b + 80
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch aE + 3 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	cT = -1
	if aE == cT {
		goto bc
	}
	cU = cT
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cU
	if aE != -1 {
		C = aE
		goto f
	}
bb:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bj == -2 {
		goto be
	}
	cV = -1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cV
	if bj != cV {
		C = bj
		goto f
	}
be:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -3
ba:
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l == 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == dV {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if -1 < base.I32_extend8_s(af) {
		C = af
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l + 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cW = dW & 63
	bk = af & 31
	if 223 < uint32(af) {
		goto bf
	}
	C = bk<<6 | cW
f:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF == -2 {
		goto bg
	}
	cY = -1
	if aF == cY {
		goto bh
	}
	cZ = cY
bi:
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if aF != -1 {
		ah = aF
		goto k
	}
bg:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n == 0 {
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n == dZ {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if -1 < base.I32_extend8_s(ag) {
		ah = ag
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n + 2
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	c0 = d0 & 63
	bl = ag & 31
	if 223 < uint32(ag) {
		goto bj
	}
	ah = bl<<6 | c0
k:
	o = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if o == 0 {
		goto C
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if o == d3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if -1 < base.I32_extend8_s(ai) {
		aj = ai
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o + 2
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	c2 = d4 & 63
	bm = ai & 31
	if 223 < uint32(ai) {
		goto bl
	}
	aj = bm<<6 | c2
l:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
bm:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d7 != -1 {
		a3 = a3 + 12
		a4 = cS
		ci = bi
		aw = cQ
		goto aG
	}
	goto x
D:
	cq = 0
	s = cq
	Y = cp
	Z = cq
	goto q
aI:
	if X == -2 {
		goto bn
	}
	cm = base.B2i32(X != -1)
	cn = 1
	if r == -2 {
		a8 = cn
		ay = cm
		goto E
	}
	a8 = cn
	ay = base.B2i32(r != -1) + cm
E:
	s = ay
	Y = a8
	Z = ay
	goto q
aJ:
	if r == -2 {
		z = 0
		goto p
	}
	z = base.B2i32(r != -1)
	goto p
aH:
	ck = 1
	if ax == 0 {
		cp = ck
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a6 = dF - ax
	s = a6
	Y = ck
	Z = int32(uint32(a6)>>2) + base.B2i32(a6&3 != 0)
	goto q
bn:
	co = 1
	if r == -2 {
		cp = co
		goto D
	}
	a8 = co
	ay = base.B2i32(r != -1)
	goto E
aL:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = dI - az
	ab = bb + A
	if uint32(s) < uint32(ab) {
		goto bo
	}
	cu = ab
bp:
	dJ = base.B2i32(uint32(A) <= uint32(ab))
	if uint32(A) <= uint32(ab) {
		goto bq
	}
	cv = s
br:
	bc = int32(uint32(bb)>>2) + A + base.B2i32(bb&3 != 0)
	cw = ab
	cx = cv
	cy = Y | dJ
	goto aO
aK:
	if az == 0 {
		cs = 0
		ba = cs
		aa = cs
		goto z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = dH - az
	ba = int32(uint32(a9)>>2) + base.B2i32(a9&3 != 0)
	aa = a9
	goto z
aM:
	ct = s
	goto aN
bo:
	cu = s
	goto bp
bq:
	cv = cu
	goto br
aQ:
	B = ac
	ad = cA + cB
	ae = 1
	goto r
aP:
	cE = 1
	if aA == -2 {
		B = 0
		ad = 0
		ae = cE
		goto r
	}
	cF = base.B2i32(aA != -1)
	B = cF
	ad = cF
	ae = cE
	goto r
aS:
	aB = cx
	goto aT
aU:
	cG = aB
	goto aV
aW:
	cH = cG
	goto aX
aY:
	bd = Z
	goto aZ
a0:
	cK = bd
	goto a1
a2:
	be = cL
	goto a3
bs:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bi = dT
	cQ = dS
	goto y
a4:
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	dN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cO = cN << 1
	if uint32(bf) < uint32(cO) {
		goto bt
	}
	bg = bf
bu:
	cP = 4
	if uint32(cP) < uint32(bg) {
		goto bv
	}
	bh = cP
bw:
	Fn1515(m, t+4, cN, dN, bh)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dO != 1 {
		goto bx
	}
	dP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, dP, dQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bg = cO
	goto bu
bv:
	bh = bg
	goto bw
bx:
	dR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bh
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dR
	m.G0 = t + 16
	goto bs
c:
	*(*int32)(unsafe.Add(a, uint32(aD))) = -1
	goto bm
bc:
	cU = -2
	goto bd
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l + 3
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cX = cW<<6 | dX&63
	if !(240 <= uint32(af)) {
		C = cX | bk<<12
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l + 4
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	C = cX<<6 | dY&63 | bk<<18&1835008
	goto f
bh:
	cZ = -2
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n + 3
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	c1 = c0<<6 | d1&63
	if !(240 <= uint32(ag)) {
		ah = c1 | bl<<12
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n + 4
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	ah = c1<<6 | d2&63 | bl<<18&1835008
	goto k
C:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bn == -2 {
		goto c
	}
	c4 = -1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c4
	if bn == c4 {
		goto c
	}
	aj = bn
	goto l
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	goto C
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o + 3
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	c3 = c2<<6 | d5&63
	if !(240 <= uint32(ai)) {
		aj = c3 | bm<<12
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o + 4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	aj = c3<<6 | d6&63 | bm<<18&1835008
	goto l
}
func Fn1520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, g, b, C, D, af, u, d, ag, v, E, F, G, H, w, q int32
	var I, J, c, h, i, r, K, e, L, ah, x, y, j, N, ai, z int32
	var k, O, aj, P, A, Q, R, S, s, T, ak, l, U, V, W, X int32
	var Y, Z, f, n, o, t, aa, ab, ac, ad, B, ae int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == -3 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p == 0 {
		goto h
	}
	if g == -2 {
		goto i
	}
	C = base.B2i32(g != -1)
	if b == -2 {
		d = C
		goto a
	}
	d = base.B2i32(b != -1) + C
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	v = ag - p
	E = v + d
	c = E
	h = base.B2i32(uint32(d) <= uint32(E))
	i = int32(uint32(v)>>2) + d + base.B2i32(v&3 != 0)
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == -2 {
		goto j
	}
	e = base.B2i32(K != -1)
	if r != 0 {
		goto k
	}
	y = e
	j = e
d:
	if uint32(c) < uint32(j) {
		goto l
	}
	N = j
m:
	A = y
	Q = j
	R = N
	S = 1
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if T == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	l = ak - T
	U = int32(uint32(l) >> 2)
	V = base.B2i32(l&3 != 0)
	if s == -2 {
		goto p
	}
	W = base.B2i32(s != -1)
	X = l + W
	f = X
	n = U + V + W
	o = base.B2i32(uint32(l) <= uint32(X))
c:
	if S == 0 {
		ac = f
		ad = o
		goto q
	}
	if h != 0 {
		goto r
	}
	t = Q
s:
	if uint32(t) < uint32(f) {
		goto t
	}
	aa = f
u:
	if o != 0 {
		goto v
	}
	ab = t
w:
	ac = ab
	ad = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	if uint32(i) < uint32(A) {
		goto x
	}
	B = A
y:
	if uint32(B) < uint32(n) {
		goto z
	}
	ae = n
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	return
e:
	J = 0
	c = J
	h = I
	i = J
	goto b
h:
	if g == -2 {
		goto B
	}
	F = base.B2i32(g != -1)
	G = 1
	if b == -2 {
		w = G
		q = F
		goto f
	}
	w = G
	q = base.B2i32(b != -1) + F
f:
	c = q
	h = w
	i = q
	goto b
i:
	if b == -2 {
		d = 0
		goto a
	}
	d = base.B2i32(b != -1)
	goto a
g:
	D = 1
	if p == 0 {
		I = D
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = af - p
	c = u
	h = D
	i = int32(uint32(u)>>2) + base.B2i32(u&3 != 0)
	goto b
B:
	H = 1
	if b == -2 {
		I = H
		goto e
	}
	w = H
	q = base.B2i32(b != -1)
	goto f
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = ai - r
	k = z + e
	if uint32(c) < uint32(k) {
		goto C
	}
	O = k
D:
	aj = base.B2i32(uint32(e) <= uint32(k))
	if uint32(e) <= uint32(k) {
		goto E
	}
	P = c
F:
	A = int32(uint32(z)>>2) + e + base.B2i32(z&3 != 0)
	Q = k
	R = P
	S = h | aj
	goto n
j:
	if r == 0 {
		L = 0
		y = L
		j = L
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = ah - r
	y = int32(uint32(x)>>2) + base.B2i32(x&3 != 0)
	j = x
	goto d
l:
	N = c
	goto m
C:
	O = c
	goto D
E:
	P = O
	goto F
p:
	f = l
	n = U + V
	o = 1
	goto c
o:
	Y = 1
	if s == -2 {
		f = 0
		n = 0
		o = Y
		goto c
	}
	Z = base.B2i32(s != -1)
	f = Z
	n = Z
	o = Y
	goto c
r:
	t = R
	goto s
t:
	aa = t
	goto u
v:
	ab = aa
	goto w
x:
	B = i
	goto y
z:
	ae = B
	goto A
}
func Fn1558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var ah, b, D, E, d, l, F, ai, aj, G, H, n, e, s, I, ak int32
	var t, al, J, f, am, an, ao, ap, aq, ar, u, g, as, v, w, K int32
	var at, o, L, N, au, x, av, y, aw, O, ax, P, h, ay, az, aA int32
	var aB, aC, aD, c, z, Q, A, R, i, S, T, B, p, U, V, W int32
	var X, aE, Y, j, aF, aG, aH, aI, aJ, aK, aL, Z, k, aM, aN, aO int32
	var aP, aQ, aR, aa int32
	var ab, ac, q, ad, C, ae, af, r, ag float64
	ah = m.G0
	b = ah - 16
	m.G0 = b
	D = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = E + D
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l) <= uint32(d) {
		n = D
		e = d
		goto c
	}
	F = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+d))))
	switch aj + -43 {
	case 0:
		G = F
		goto d
	default:
		n = F
		e = d
	case 2:
		goto i
	}
c:
	if uint32(l) <= uint32(e) {
		goto j
	}
	s = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I+e))))
	t = (ak + -48) & 255
	if uint32(t) < 10 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	al = m.G0
	J = 16
	f = al - J
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, f+8, am, an, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = Fn1544(m, b+4, ap, aq)
	a = m.M
	m.G0 = f + J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
a:
	m.G0 = b + 16
	return
d:
	H = E + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H
	n = G
	e = H
	goto c
i:
	G = 0
	goto d
b:
	if n != 0 {
		goto l
	}
	z = l4 - c
	if base.B2i32(l4 < c)^base.B2i32(z < 0) != 0 {
		goto m
	}
	Q = z
n:
	i = Q
o:
	ac = base.F64_convert_i64_u(l3)
	S = i >> 31
	T = i ^ S - S
	if uint32(T) < 309 {
		W = i
		X = T
		C = ac
		goto p
	}
	B = i
	q = ac
q:
	if base.F64_eq(q, float64(0)) != 0 {
		r = q
		goto e
	}
	if -1 < B {
		goto r
	}
	ad = base.F64_div(q, float64(1e+308))
	p = B + 308
	U = p >> 31
	V = p ^ U - U
	if 309 <= uint32(V) {
		B = p
		q = ad
		goto q
	}
	W = p
	X = V
	C = ad
p:
	ae = *(*float64)(unsafe.Add(a, uint32(X<<3)+uint32(_consts[19])))
	if -1 < W {
		goto s
	}
	r = base.F64_div(C, ae)
e:
	if l2 != 0 {
		goto t
	}
	ag = base.F64_neg(r)
u:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ag
	aa = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	ax = m.G0
	P = 16
	h = ax - P
	m.G0 = h
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, h+8, ay, az, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = Fn1544(m, b+4, aB, aC)
	a = m.M
	m.G0 = h + P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	goto a
k:
	if uint32(l) <= uint32(s) {
		c = t
		goto b
	}
	u = s
	g = t
w:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I+u))))
	v = (as + -48) & 255
	if 10 <= uint32(v) {
		c = g
		goto b
	}
	w = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = w
	if g <= 214748363 {
		goto x
	}
	if g != 214748364 {
		goto f
	}
	if 7 < uint32(v) {
		goto f
	}
x:
	K = g*10 + v
	if l != w {
		u = w
		g = K
		goto w
	}
	c = K
	goto b
y:
	at = m.G0
	o = at - 16
	m.G0 = o
	if l3 == 0 {
		goto z
	}
	if n != 0 {
		goto A
	}
z:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(N) <= uint32(L) {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = L
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+x))))
	if 10 <= uint32((av+-48)&255) {
		goto g
	}
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = y
	if N != y {
		x = y
		goto B
	}
g:
	if l2 != 0 {
		goto C
	}
	ab = math.Float64frombits(uint64(0x8000000000000000))
D:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ab
	O = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = o + 16
	goto a
f:
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 14
	aw = Fn1559(m, l1, o+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	O = 1
	goto E
C:
	ab = float64(0)
	goto D
l:
	A = l4 + c
	if base.B2i32(c < 0)^base.B2i32(A < l4) != 0 {
		goto F
	}
	R = A
G:
	i = R
	goto o
m:
	Q = z>>31 ^ -2147483648
	goto n
F:
	R = A>>31 ^ -2147483648
	goto G
h:
	aa = 1
	goto v
s:
	af = base.F64_mul(C, ae)
	if base.F64_ne(base.F64_abs(af), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		r = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	aL = m.G0
	Z = 16
	k = aL - Z
	m.G0 = k
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, k+8, aM, aN, aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = Fn1544(m, b+4, aP, aQ)
	a = m.M
	m.G0 = k + Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	aE = m.G0
	Y = 16
	j = aE - Y
	m.G0 = j
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, j+8, aF, aG, aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aK = Fn1544(m, b+4, aI, aJ)
	a = m.M
	m.G0 = j + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	goto h
t:
	ag = r
	goto u
}
func Fn1588(m *base.Module, l0 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, h, C, D, E, F, G, H int32
	var I, k, l, J, c, K, L, d, N, n, O, P, Q, R, S, o int32
	var T, U, V, W, p, X, Y, q, Z, aa, ab, f int32
	var r, s, ac, e, i, g, t, j, ad int64
	_, _, _, _ = F, H, O, Q
	u = m.G0
	b = u - 16
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	switch v {
	default:
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	}
	w = 0
	x = 2
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	if y != 1 {
		goto f
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if A == 3 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	switch B {
	default:
	case 2:
		goto h
	case 3:
		goto i
	}
	h = 0
	C = 3
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(C)
	*(*int64)(unsafe.Add(a, _consts[27])) = 1
	r = 0
	*(*int64)(unsafe.Add(a, _consts[24])) = r
	*(*int64)(unsafe.Add(a, _consts[22])) = r
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(D)
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(h)
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(h)
	*(*int32)(unsafe.Add(a, _consts[23])) = h
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if E != 0 {
		goto a
	}
g:
	s = *(*int64)(unsafe.Add(a, _consts[7]))
	if s != 0 {
		j = s
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, _consts[8]))
	e = ac
k:
	if e == -1 {
		goto l
	}
	F = 0
	i = e + 1
	g = *(*int64)(unsafe.Add(a, _consts[8]))
	G = base.B2i32(g == e)
	if g == e {
		goto m
	}
	t = g
n:
	*(*int64)(unsafe.Add(a, _consts[8])) = t
	if G == 0 {
		e = g
		goto k
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = i
	j = i
j:
	ad = *(*int64)(unsafe.Add(a, _consts[22]))
	if j == ad {
		goto o
	}
	H = 0
	I = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(k)
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = j
	n = k
p:
	O = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = n
	P = *(*int32)(unsafe.Add(a, _consts[24]))
	if P != 0 {
		goto q
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = -1
	R = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if R != 0 {
		goto b
	}
	Fn1590(m, b+8, 1136540)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if S != 3 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.T0[T].(func(*base.Module, int32))(m, o)
	a = m.M
b:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[26]))
	if V != U {
		W = *(*int32)(unsafe.Add(a, _consts[27]))
		Fn1868(m, W)
		a = m.M
	}
	p = 0
	*(*int64)(unsafe.Add(a, _consts[26])) = 4294967296
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = X + 1
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	q = Y + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = q
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(p)
	*(*int32)(unsafe.Add(a, _consts[28])) = p
	if q != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, _consts[22])) = 0
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(Z)
a:
	aa = 3
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(aa)
e:
	m.G0 = b + 16
	return
q:
	ab = m.G0
	f = ab - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(f+15)
	Fn92(m, 1050220, f, 1127404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	n = l + 1
	goto p
d:
	L = m.G0
	d = L - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1125246
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1127184
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1125204
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1127184
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	if l != -1 {
		goto r
	}
	goto a
f:
	Fn80(m, 1070412, 43, 1125712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn92(m, 1125246, 113, 1125188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	t = i
	goto n
}
func Fn1641(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var Z, c, u, b, d, aa, x, k, l, ab, y, z, A, ac, B, ad int32
	var C, ae, D, af, E, ag, F, ah, G, H, n, I, J, K, L, N int32
	var v, o, p, ai, O, P, Q, q, aj, g, R, i, ak, S, T, al int32
	var U, am, r, an, j, V, s, t, ao, ap, aq, ar, W, X, h, as int32
	var f, w, at, e int32
	var Y int64
	Z = m.G0
	c = Z - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != -1 {
		goto f
	}
	W = 0
	X = 0
g:
	h = Fn1865(m, 40)
	a = m.M
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = l0
	m.G0 = c + 32
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	w = 16
	at = m.G0
	e = at - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(e))) = 1128272
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1128256
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + w
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(Y)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(w)<<(uint(Y)%64) | base.I64_extend_i32_u(e)
	Fn92(m, 1050157, e+w, 1128320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 7 < uint32(d) {
		goto i
	}
	if d == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa != 0 {
		goto j
	}
	f = 0
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	P = c + 8
	Q = 16
	q = c + Q
	aj = m.G0
	g = aj - Q
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	i = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if R != i {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = 1
	T = i + S
	Fn28(m, g+4, i, ak, T)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if al == S {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(U+i))) = uint8(am)
	s = T
	t = U
c:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(P))) = t
	m.G0 = g + 16
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = ar
	X = aq
	goto g
d:
	if d == o {
		goto a
	}
	p = o
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	if ai != 0 {
		goto n
	}
	f = p
	goto b
e:
	n = G
o:
	I = 16843008
	J = b + n
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(J+4)))
	N = -2139062144
	if (I-K|K)&(I-L|L)&N != N {
		o = n
		goto d
	}
	v = n + 8
	if uint32(v) <= uint32(H) {
		n = v
		goto o
	}
	o = v
	goto d
p:
	G = 0
	H = d + -8
	goto e
j:
	A = 1
	if d == A {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ac == 0 {
		f = A
		goto b
	}
	B = 2
	if d == B {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ad == 0 {
		f = B
		goto b
	}
	C = 3
	if d == C {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ae == 0 {
		f = C
		goto b
	}
	D = 4
	if d == D {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if af == 0 {
		f = D
		goto b
	}
	E = 5
	if d == E {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ag == 0 {
		f = E
		goto b
	}
	F = 6
	if d == F {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ah != 0 {
		goto a
	}
	f = F
	goto b
i:
	x = (b + 3) & -4
	if x == b {
		goto p
	}
	k = x - b
	l = 0
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	if ab == 0 {
		f = l
		goto b
	}
	y = l + 1
	if k != y {
		l = y
		goto q
	}
	z = d + -8
	if uint32(z) < uint32(k) {
		o = k
		goto d
	}
	G = k
	H = z
	goto e
n:
	O = p + 1
	if d != O {
		p = O
		goto m
	}
	goto a
r:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, ao, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(r+i))) = uint8(an)
	j = i + 1
	if uint32(R) <= uint32(j) {
		s = j
		t = r
		goto c
	}
	if j == 0 {
		Fn1867(m, r)
		a = m.M
		s = 0
		t = 1
		goto c
	}
	V = Fn1870(m, r, j)
	a = m.M
	if V == 0 {
		goto r
	}
	s = j
	t = V
	goto c
h:
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, Q, o, b, e, R, f, S, T, r, s, j, t, k, u, l int32
	var v, c, w, x, y, z, A, g, p, B, U, V, C, D, E, F int32
	var W, G, X, i, H, I, J, h, q, K, Y, Z, L, N, O, P int32
	var aa, ab int32
	var d int64
	n = 0
	Q = m.G0
	o = 48
	b = Q - o
	m.G0 = b
	e = b + 8
	R = m.G0
	f = R - o
	m.G0 = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(e))) = d
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	Fn1840(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	T = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	Fn1841(m)
	a = m.M
	m.G0 = f + o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	r = b + 8
	s = 2048
	if uint32(s) < uint32(l1) {
		goto g
	}
	j = s
h:
	if uint32(j+-1073743872) < 3221225472 {
		k = 28
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	t = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = t
	k = t
i:
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k != 28 {
		goto j
	}
	u = b + 8
	l = int32(*(*int16)(unsafe.Add(a, _consts[33])))
	if l != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 28
	c = -1
a:
	w = (j + c + -1) & (0 - c)
	if uint32(w+-1073743872) < 3221225472 {
		y = 28
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = x
	y = x
l:
	if y == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(int32(1126508))<<32 | 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + -1
	if A != 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if p == 0 {
		goto e
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(B)
	U = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if U == B {
		goto e
	}
	Fn1867(m, p)
	a = m.M
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if V == 2 {
		goto m
	}
	if g == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C + -1
	if C != 1 {
		goto b
	}
	Fn1867(m, g)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto n
	}
	m.T0[F].(func(*base.Module, int32))(m, D)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if W != 0 {
		Fn1868(m, D)
		a = m.M
	}
	Fn1868(m, l2)
	a = m.M
o:
	m.G0 = b + 48
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + -1
	if J != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q == 0 {
		goto f
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(K)
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Y == K {
		goto f
	}
	Fn1867(m, q)
	a = m.M
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if Z == 2 {
		goto p
	}
	if h == -1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L + -1
	if L != 1 {
		goto c
	}
	Fn1867(m, h)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto q
	}
	m.T0[P].(func(*base.Module, int32))(m, N)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aa != 0 {
		Fn1868(m, N)
		a = m.M
	}
	Fn1868(m, l2)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[32]))
	if ab == 1126152 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 1126152
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(int32(58)) << 32
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto o
j:
	G = 0
	X = m.G0
	i = X - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1126484
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 44
	H = 1125336
	Fn77(m, G, i+8, H, i+12, H, G, b, 1126520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = l1
	goto h
k:
	if -2 < l {
		goto s
	}
	switch l&255 + -1 {
	case 0:
		v = 200809
		goto t
	case 1:
		goto u
	default:
	case 3:
		goto v
	case 5, 6:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	}
s:
	v = l
t:
	c = v
	goto a
x:
	c = 0
	goto a
w:
	c = 1
	goto a
y:
	c = 2147483647
	goto a
v:
	c = 65536
	goto a
u:
	c = 131072
	goto a
m:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, l, n, d, e, E, o, p, F, G, H, I, J, K, L int32
	var q, r, f, s, t, u, v, w, i, g, x, h, N, y, c, z int32
	var O, j, P, A, B, Q, R, S, C, T, U, V, k int32
	var W int64
	_ = T
	D = m.G0
	b = D - 528
	m.G0 = b
	if 383 < uint32(l2) {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, b, l1, l2)
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l2))) = uint8(l)
	if uint32(l2) < 7 {
		goto g
	}
	n = (b + 3) & -4
	if n == b {
		goto h
	}
	d = n - b
	e = 0
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	if E == 0 {
		c = e
		goto b
	}
	o = e + 1
	if d != o {
		e = o
		goto i
	}
	p = l2 + -7
	if uint32(p) < uint32(d) {
		g = d
		goto d
	}
	q = d
	r = p
j:
	f = q
k:
	s = 16843008
	t = b + f
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(t+4)))
	w = -2139062144
	if (s-u|u)&(s-v|v)&w != w {
		g = f
		goto d
	}
	i = f + 8
	if uint32(i) <= uint32(r) {
		f = i
		goto k
	}
	g = i
d:
	x = l2 + 1
	if x == g {
		goto a
	}
	h = g
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
	if N != 0 {
		goto m
	}
	c = h
b:
	if c == l2 {
		goto n
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	W = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = W
c:
	m.G0 = b + 528
	return
n:
	z = b + 384
	base.MemoryFill(m, z, int32(0), int32(144))
	O = m.G0
	j = O - 16
	m.G0 = j
	P = *(*int32)(unsafe.Add(a, _consts[36]))
	A = Fn1813(m, b, j+12, 1136664, P)
	a = m.M
	B = -1
	if A != B {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 44
	C = B
p:
	m.G0 = j + 16
	if C != -1 {
		goto q
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	if V == 1126152 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 1126152
r:
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
h:
	q = 0
	r = l2 + -7
	goto j
e:
	Fn1612(m, l0, l1, l2, 525)
	a = m.M
	goto c
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if F == 0 {
		c = l
		goto b
	}
	if l2 == 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if G == 0 {
		c = 1
		goto b
	}
	if l2 == 1 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if H == 0 {
		c = 2
		goto b
	}
	if l2 == 2 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if I == 0 {
		c = 3
		goto b
	}
	if l2 == 3 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J == 0 {
		c = 4
		goto b
	}
	if l2 == 4 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if K == 0 {
		c = 5
		goto b
	}
	if l2 == 5 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if L&255 != 0 {
		goto a
	}
	c = 6
	goto b
m:
	y = h + 1
	if x != y {
		h = y
		goto l
	}
	goto a
q:
	base.MemoryCopy(m, l0+8, b+384, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
o:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[37]))
	S = Fn1795(m, A, R, z, Q)
	a = m.M
	C = S
	goto p
}
func Fn1663(m *base.Module, l0 int32) {
	a := m.M
	var as, b, at, e, j, P, k, Q, p, g, x, q, y, au, R, av int32
	var S, l, T, aw, n, ax, ay, U, az, z, A, V, W, X, B, C int32
	var D, Y, c, aA, r, aB, s, aC, Z, t, aD, E, h, aa, ab, ac int32
	var ad, F, ae, af, ag, G, ah, ai, aE, o, d, u, H, aF, aG, f int32
	var I, aj, aH, ak, J, aI, aJ, aK, aL, aM, K, L, al, N, am, an int32
	var aN, ao, O, ap, aq, ar, v, i, w int32
	as = m.G0
	b = as - 16
	m.G0 = b
	at = m.Wasi_snapshot_preview1.Args_sizes_get(m, b+12, b)
	a = m.M
	if at != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = e << 2
	P = 0
	if 1073741823 < uint32(e) {
		p = P
		goto d
	}
	if 2147483644 < uint32(j) {
		p = P
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto l
	}
	g = 4
	x = 0
m:
	if k < 0 {
		y = 0
		goto n
	}
	if k == 0 {
		goto o
	}
	q = Fn1865(m, k)
	a = m.M
	if q != 0 {
		goto p
	}
	y = 1
n:
	if y == 0 {
		goto q
	}
	Fn34(m, y, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + w*12
	m.G0 = b + 16
	return
e:
	ar = 0
	v = ar
	i = 4
	w = ar
	goto c
d:
	if p == 0 {
		goto r
	}
	Fn34(m, p, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = Fn1865(m, j)
	a = m.M
	if Q != 0 {
		g = Q
		x = e
		goto m
	}
	p = 4
	goto d
r:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = 4
	aq = 0
	if x != 0 {
		goto s
	}
	v = aq
	i = ap
	w = 0
	goto c
g:
	l = e * 12
	if 178956970 < uint32(e) {
		O = 0
		goto h
	}
	if l != 0 {
		goto t
	}
	A = 4
	V = 0
u:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if e == W {
		an = 0
		goto i
	}
	X = j
	B = 0
	C = g
	D = 8
	Y = A
v:
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	if c&3 == 0 {
		h = c
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA != 0 {
		goto w
	}
	d = c - c
x:
	if d == 0 {
		H = 1
		goto j
	}
	u = Fn1865(m, d)
	a = m.M
	if u == 0 {
		goto y
	}
	if d == 0 {
		H = u
		goto j
	}
	base.MemoryCopy(m, u, c, d)
	H = u
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != aF {
		K = Y
		goto k
	}
	aG = m.G0
	f = aG - 16
	m.G0 = f
	I = 4
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = aj << 1
	if uint32(I) < uint32(ak) {
		goto z
	}
	J = I
A:
	Fn1617(m, f+I, aj, aH, J, 4, 12)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aI != 1 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = 1
	av = m.Wasi_snapshot_preview1.Args_get(m, g, R)
	a = m.M
	if av != 0 {
		goto f
	}
	S = R
	goto g
p:
	au = m.Wasi_snapshot_preview1.Args_get(m, g, q)
	a = m.M
	if au == 0 {
		S = q
		goto g
	}
	Fn1868(m, q)
	a = m.M
	goto f
q:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn34(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if O == 0 {
		goto C
	}
	Fn34(m, O, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	T = 4
	aw = m.G0
	n = aw - 16
	m.G0 = n
	if uint32(T) <= uint32(l) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	ax = Fn1872(m, n+12, 4, l)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ax != 0 {
		goto E
	}
	U = ay
F:
	z = U
G:
	m.G0 = n + 16
	if z == 0 {
		O = T
		goto h
	}
	A = z
	V = e
	goto u
D:
	az = Fn1864(m, l)
	a = m.M
	z = az
	goto G
E:
	U = 0
	goto F
i:
	if x != 0 {
		Fn1868(m, g)
		a = m.M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		Fn1868(m, S)
		a = m.M
	}
	if ao == -1 {
		goto e
	}
	v = ao
	i = aN
	w = an
	goto c
H:
	an = N
	goto i
b:
	d = o - c
	goto x
a:
	aa = h + -5
	ab = h + -4
I:
	ac = 4
	ad = aa + ac
	F = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = F
		goto I
	}
	ag = ad
	G = F
J:
	ah = 1
	ai = ag + ah
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aE != 0 {
		ag = ai
		G = G + ah
		goto J
	}
	o = ai
	goto b
w:
	r = c + 1
	if r&3 == 0 {
		h = r
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aB == 0 {
		o = r
		goto b
	}
	s = c + 2
	if s&3 == 0 {
		h = s
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aC == 0 {
		o = s
		goto b
	}
	Z = 3
	t = c + Z
	if t&Z == 0 {
		h = t
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aD == 0 {
		o = t
		goto b
	}
	E = c + 4
	if E&3 != 0 {
		o = E
		goto b
	}
	h = E
	goto a
k:
	L = K + D
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	al = -4
	*(*int32)(unsafe.Add(a, uint32(L+al))) = H
	*(*int32)(unsafe.Add(a, uint32(L+-8))) = d
	N = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = X + al
	if am != 0 {
		X = am
		B = N
		C = C + 4
		D = D + 12
		Y = K
		goto v
	}
	goto H
K:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = aM
	goto k
z:
	J = ak
	goto A
B:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	m.G0 = f + 16
	goto K
C:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1868(m, g)
	a = m.M
	v = aq
	i = ap
	w = 0
	goto c
}
func Fn1688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, ab, b, ac, p, ad, ae, C, q, D, g, c, E, F, G, d int32
	var H, I, J, r, K, L, af, N, ag, ah, ai, O, P, aj, f, Q int32
	var R, S, h, n, s, t, ak, al, am, T, U, an, o, u, ao, e int32
	var v, V, w, W, ap, X, x, y, aq, ar, as, at, au, z, Y, A int32
	var av, Z, aa, aw, i, j, k, l int32
	B = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if ac == B {
		g = 1136352
		goto c
	}
	p = 1136352
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	switch ad {
	default:
		C = p
	case 1:
		goto f
	case 2:
		goto g
	}
h:
	q = C
i:
	if q != 0 {
		g = q
		goto c
	}
	D = 0
	i = B
	j = 4
	k = D
	l = D
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	m.G0 = b + 32
	return
j:
	Fn34(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if c != 0 {
		goto l
	}
	i = c
	j = 4
	k = 0
	l = E
	goto a
g:
	C = 0
	goto h
f:
	Fn1645(m, p, 523)
	a = m.M
	ae = 0
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(ae)
	q = p
	goto i
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	if F < 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	if G == 0 {
		goto b
	}
	d = G
m:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + -1
	if H != 1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d == -1 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K + -1
	if K == 1 {
		Fn1868(m, d)
		a = m.M
	}
n:
	if r == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	if L == 0 {
		goto o
	}
	m.T0[L].(func(*base.Module, int32))(m, r)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if af != 0 {
		Fn1868(m, r)
		a = m.M
	}
	if I != 0 {
		d = I
		goto m
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, b+8, ag, l1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O == 0 {
		P = 0
		i = c
		j = 4
		k = P
		l = P
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn1865(m, 32)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	R = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if N == 0 {
		i = c
		j = f
		k = R
		l = Q
		goto a
	}
	S = f
	h = 1
	n = N
	s = 12
p:
	t = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	al = *(*int32)(unsafe.Add(a, uint32(n+12)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+20))
	m.T0[am].(func(*base.Module, int32, int32, int32))(m, b, ak, l1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U == 0 {
		Z = T
		aa = h
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != T {
		z = S
		goto e
	}
	o = b + 20
	if t != 0 {
		goto q
	}
	u = 1
r:
	ao = m.G0
	e = ao - 16
	m.G0 = e
	v = u + h
	if uint32(u) <= uint32(v) {
		goto s
	}
	V = 0
	Fn27(m, V, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = c
	j = aw
	k = Z
	l = aa
	goto a
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = av
	aa = A
	goto d
e:
	Y = z + s
	*(*int32)(unsafe.Add(a, uint32(Y))) = an
	*(*int32)(unsafe.Add(a, uint32(Y+-4))) = U
	A = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if t != 0 {
		S = z
		h = A
		n = t
		s = s + 8
		goto p
	}
	goto t
q:
	u = 2
	goto r
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = au
	goto e
s:
	w = 4
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = W << 1
	if uint32(v) < uint32(X) {
		goto v
	}
	x = v
w:
	if uint32(x) < uint32(w) {
		goto x
	}
	y = x
y:
	Fn1617(m, e+w, W, ap, y, 4, 8)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq != 1 {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	x = X
	goto w
x:
	y = w
	goto y
z:
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = at
	m.G0 = e + 16
	goto u
}
func Fn1710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bm, b, am, p, an, q, ao, ap, aq, bn, ar, bo, as, at, n, bp int32
	var c, r, au, i, av, aw, ax, bq, s, t, ay, br, u, az, bs, bt int32
	var v, w, aA, bu, x, aB, aC, bv, bw, y, z, aD, bx, A, aE, aF int32
	var by, B, bz, bA, bB, bC, bD, d, C, aG, j, aH, aI, aJ, bE, D int32
	var E, aK, bF, F, aL, bG, bH, G, H, aM, bI, I, aN, aO, bJ, bK int32
	var J, K, aP, bL, L, aQ, aR, bM, N, g, O, aS, aT, aU, bN, bO int32
	var bP, bQ, bR, bS, e, P, aV, k, aW, aX, aY, bT, Q, R, aZ, bU int32
	var S, a0, bV, bW, T, U, a1, bX, V, a2, a3, bY, bZ, W, X, a4 int32
	var b0, Y, a5, a6, b1, Z, b2, a7, o, b3, f, aa, a8, l, a9, ba int32
	var bb, b4, ab, ac, bc, b5, ad, bd, b6, b7, ae, af, be, b8, ag, bf int32
	var bg, b9, ca, ah, ai, bh, cb, aj, bi, bj, cc, ak, cd, ce, cf, cg int32
	var h, bk, al, ch, ci, cj, ck, bl int32
	var cl, cm, cn int64
	bm = m.G0
	b = bm - 48
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, q, 1070668, 1)
	a = m.M
	if p != 0 {
		goto h
	}
	al = aq
c:
	if al != 0 {
		bl = 1
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, ch, 1069015, 1)
	a = m.M
	bl = ck
i:
	m.G0 = b + 48
	return bl
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	if aq != 0 {
		g = 1
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bn&128 == 0 {
		goto j
	}
	ar = 1
	bo = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, q, 1069014, ar)
	a = m.M
	if bo != 0 {
		g = ar
		goto a
	}
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	at = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + at
	n = b + 32
	bp = m.G0
	c = bp - at
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(b+12)))
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if au&33554432 != 0 {
		goto k
	}
	if au&67108864 != 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(i) < 10 {
		s = 3
		t = i
		goto m
	}
	av = 1
	aw = 100
	ax = base.I32_div_u_s(i, aw)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32((i-ax*aw)&255<<(uint(av)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bq)
	s = av
	t = ax
m:
	if i == 0 {
		goto n
	}
	if t == 0 {
		u = s
		goto o
	}
n:
	ay = s + -1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+ay))) = uint8(br)
	u = ay
o:
	az = 1
	bs = Fn109(m, n, az, az, 0, c+11+u, u^3)
	a = m.M
	B = bs
d:
	m.G0 = c + 16
	if B != 0 {
		g = as
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, bz, 1069007, 2)
	a = m.M
	g = bC
a:
	if p == 1 {
		al = g
		goto c
	}
	O = an + 1
	aS = p + -1
	aT = g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aU = 1
	if aT&aU != 0 {
		h = aU
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bN&128 != 0 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, bO, 1069000, 2)
	a = m.M
	if bR != 0 {
		h = 1
		goto b
	}
	bS = m.G0
	e = bS - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aV&33554432 != 0 {
		goto r
	}
	if aV&67108864 != 0 {
		goto s
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(k) < 10 {
		Q = 3
		R = k
		goto t
	}
	aW = 1
	aX = 100
	aY = base.I32_div_u_s(k, aX)
	bT = int32(*(*uint16)(unsafe.Add(a, uint32((k-aY*aX)&255<<(uint(aW)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bT)
	Q = aW
	R = aY
t:
	if k == 0 {
		goto u
	}
	if R == 0 {
		S = Q
		goto v
	}
u:
	aZ = Q + -1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aZ))) = uint8(bU)
	S = aZ
v:
	a0 = 1
	bV = Fn109(m, l1, a0, a0, 0, e+11+S, S^3)
	a = m.M
	Z = bV
e:
	m.G0 = e + 16
	h = Z
b:
	bk = aS + -1
	if bk != 0 {
		O = O + 1
		aS = bk
		aT = h
		goto p
	}
	al = h
	goto c
j:
	bD = m.G0
	d = bD - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aG&33554432 != 0 {
		goto w
	}
	if aG&67108864 != 0 {
		goto x
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32(j) < 10 {
		D = 3
		E = j
		goto y
	}
	aH = 1
	aI = 100
	aJ = base.I32_div_u_s(j, aI)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32((j-aJ*aI)&255<<(uint(aH)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bE)
	D = aH
	E = aJ
y:
	if j == 0 {
		goto z
	}
	if E == 0 {
		F = D
		goto A
	}
z:
	aK = D + -1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aK))) = uint8(bF)
	F = aK
A:
	aL = 1
	bG = Fn109(m, l1, aL, aL, 0, d+11+F, F^3)
	a = m.M
	N = bG
f:
	m.G0 = d + 16
	g = N
	goto a
l:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = 0
	z = bw
B:
	aD = 15
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(z&aD)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+y+1))) = uint8(bx)
	A = y + -1
	aE = int32(uint32(z)>>4) & aD
	if aE != 0 {
		y = A
		z = aE
		goto B
	}
	aF = 2
	by = Fn109(m, n, 1, 1074381, aF, c+14+A+aF, 0-A)
	a = m.M
	B = by
	goto d
k:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	v = 0
	w = bt
C:
	aA = 15
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(w&aA)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+v+1))) = uint8(bu)
	x = v + -1
	aB = int32(uint32(w)>>4) & aA
	if aB != 0 {
		v = x
		w = aB
		goto C
	}
	aC = 2
	bv = Fn109(m, n, 1, 1074381, aC, c+9+x+aC, 0-x)
	a = m.M
	B = bv
	goto d
x:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	J = 0
	K = bK
D:
	aP = 15
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(K&aP)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+J+1))) = uint8(bL)
	L = J + -1
	aQ = int32(uint32(K)>>4) & aP
	if aQ != 0 {
		J = L
		K = aQ
		goto D
	}
	aR = 2
	bM = Fn109(m, l1, 1, 1074381, aR, d+14+L+aR, 0-L)
	a = m.M
	N = bM
	goto f
w:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	G = 0
	H = bH
E:
	aM = 15
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(H&aM)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+G+1))) = uint8(bI)
	I = G + -1
	aN = int32(uint32(H)>>4) & aM
	if aN != 0 {
		G = I
		H = aN
		goto E
	}
	aO = 2
	bJ = Fn109(m, l1, 1, 1074381, aO, d+9+I+aO, 0-I)
	a = m.M
	N = bJ
	goto f
q:
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + a7
	o = b + 32
	b3 = m.G0
	f = b3 - a7
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if a8&33554432 != 0 {
		goto F
	}
	if a8&67108864 != 0 {
		goto G
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if uint32(l) < 10 {
		ab = 3
		ac = l
		goto H
	}
	a9 = 1
	ba = 100
	bb = base.I32_div_u_s(l, ba)
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32((l-bb*ba)&255<<(uint(a9)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(b4)
	ab = a9
	ac = bb
H:
	if l == 0 {
		goto I
	}
	if ac == 0 {
		ad = ab
		goto J
	}
I:
	bc = ab + -1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(f+11+bc))) = uint8(b5)
	ad = bc
J:
	bd = 1
	b6 = Fn109(m, o, bd, bd, 0, f+11+ad, ad^3)
	a = m.M
	ak = b6
g:
	m.G0 = f + 16
	if ak == 0 {
		goto K
	}
	h = 1
	goto b
s:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	W = 0
	X = bZ
L:
	a4 = 15
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(X&a4)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+W+1))) = uint8(b0)
	Y = W + -1
	a5 = int32(uint32(X)>>4) & a4
	if a5 != 0 {
		W = Y
		X = a5
		goto L
	}
	a6 = 2
	b1 = Fn109(m, l1, 1, 1074381, a6, e+14+Y+a6, 0-Y)
	a = m.M
	Z = b1
	goto e
r:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	T = 0
	U = bW
M:
	a1 = 15
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(U&a1)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+T+1))) = uint8(bX)
	V = T + -1
	a2 = int32(uint32(U)>>4) & a1
	if a2 != 0 {
		T = V
		U = a2
		goto M
	}
	a3 = 2
	bY = Fn109(m, l1, 1, 1074381, a3, e+9+V+a3, 0-V)
	a = m.M
	Z = bY
	goto e
K:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, cd, 1069007, 2)
	a = m.M
	h = cg
	goto b
G:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ah = 0
	ai = ca
N:
	bh = 15
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ai&bh)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ah+1))) = uint8(cb)
	aj = ah + -1
	bi = int32(uint32(ai)>>4) & bh
	if bi != 0 {
		ah = aj
		ai = bi
		goto N
	}
	bj = 2
	cc = Fn109(m, o, 1, 1074381, bj, f+14+aj+bj, 0-aj)
	a = m.M
	ak = cc
	goto g
F:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ae = 0
	af = b7
O:
	be = 15
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(af&be)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+ae+1))) = uint8(b8)
	ag = ae + -1
	bf = int32(uint32(af)>>4) & be
	if bf != 0 {
		ae = ag
		af = bf
		goto O
	}
	bg = 2
	b9 = Fn109(m, o, 1, 1074381, bg, f+9+ag+bg, 0-ag)
	a = m.M
	ak = b9
	goto g
}
func Fn1743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, L, c, p, y, N, z, A, O, P, Q, j, R, h, S, d int32
	var k, T, g, q, B, U, e, V, r, C, W, X, Y, Z, s, D int32
	var aa, l, n, ab, b, E, ac, ad, ae, F, af, t int32
	var G, o, H, I, i, u, v, w, x, J, K int64
	f = l1
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(f) < 128 {
		goto e
	}
	p = f&63 | -128
	y = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(p)
	N = y | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(N)
	j = 2
a:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if S != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	d = j
	k = c + 4
h:
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	q = Fn1785(m, 2, g+8, 1, g+4)
	a = m.M
	if q == 0 {
		goto i
	}
	if q == 76 {
		goto j
	}
	B = q
k:
	*(*int32)(unsafe.Add(a, _consts[34])) = B
	e = -1
l:
	m.G0 = g + 16
	if e != -1 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	if V == 1126152 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 1126152
n:
	r = 0
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	W = *(*int32)(unsafe.Add(a, _consts[32]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if Y != 0 {
		s = d
		D = k
		goto b
	}
	E = c + 8
o:
	i = *(*int64)(unsafe.Add(a, uint32(E)))
	u = int64(uint64(i) >> 32)
	if i&255 == 0 {
		goto p
	}
	v = i
	w = i
	x = u
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad + 1
	J = 255
	K = w & J
	if K == J {
		t = 0
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ae != 3 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[af].(func(*base.Module, int32))(m, F)
	a = m.M
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = v&4294967040 | x<<32 | K
	t = 1
d:
	m.G0 = c + 16
	return t
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(f)
	j = 1
	goto a
f:
	z = int32(uint32(f) >> 12)
	A = y&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(p)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(A)
		O = z | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(O)
		j = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(A)
	P = z&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(P)
	Q = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(Q)
	j = 4
	goto a
r:
	n = 1128664
	ab = m.G0
	b = ab - 32
	m.G0 = b
	if uint32(d) < uint32(e) {
		goto s
	}
	if uint32(d) < uint32(d) {
		goto t
	}
	o = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e) <= uint32(d) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G0
	l = aa - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(l+15)
	Fn92(m, 1050220, l, 1128648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	G = 0
	v = G
	w = 255
	x = G
	goto c
b:
	if s != 0 {
		d = s
		k = D
		goto h
	}
	goto v
m:
	Z = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e != 0 {
		goto w
	}
	E = 1127384
	goto o
i:
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = U
	goto l
j:
	B = 8
	goto k
w:
	if uint32(d) < uint32(e) {
		goto r
	}
	s = d - e
	D = k + e
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	I = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	H = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if u != 8 {
		v = i
		w = i
		x = u
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ac + 1
	t = 0
	goto d
}
func Fn1747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, D, c, l, r, E, s, t, F, G, H, h, d, i, I, g int32
	var n, u, J, e, K, o, v, L, N, O, P, p, w, j, Q, b int32
	var x, R, y, S, q int32
	var k, z, A, B, C int64
	f = l1
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(f) < 128 {
		goto d
	}
	l = f&63 | -128
	r = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(l)
	E = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(E)
	h = 2
a:
	d = h
	i = c + 4
f:
	I = m.G0
	g = I - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	n = Fn1785(m, 2, g+8, 1, g+4)
	a = m.M
	if n == 0 {
		goto g
	}
	if n == 76 {
		goto h
	}
	u = n
i:
	*(*int32)(unsafe.Add(a, _consts[34])) = u
	e = -1
j:
	m.G0 = g + 16
	if e != -1 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	if K == 1126152 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 1126152
l:
	o = 0
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(o)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(o)
	L = *(*int32)(unsafe.Add(a, _consts[32]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if O != 0 {
		p = d
		w = i
		goto b
	}
	x = c + 8
m:
	B = *(*int64)(unsafe.Add(a, uint32(x)))
	C = 255
	if B&C != C {
		goto n
	}
	q = 0
c:
	m.G0 = c + 16
	return q
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(f)
	h = 1
	goto a
e:
	s = int32(uint32(f) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(l)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(t)
		F = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(F)
		h = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(t)
	G = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(G)
	H = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(H)
	h = 4
	goto a
o:
	j = 1128664
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if uint32(d) < uint32(e) {
		goto p
	}
	if uint32(d) < uint32(d) {
		goto q
	}
	k = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	q = 0
	goto c
b:
	if p != 0 {
		d = p
		i = w
		goto f
	}
	goto s
k:
	P = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e != 0 {
		goto t
	}
	x = 1127384
	goto m
g:
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = J
	goto j
h:
	u = 8
	goto i
t:
	if uint32(d) < uint32(e) {
		goto o
	}
	p = d - e
	w = i + e
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	A = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	z = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if R != 3 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.T0[S].(func(*base.Module, int32))(m, y)
	a = m.M
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	q = 1
	goto c
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, e, C, D, v, E, w, ab, F, f, d, l, G, x, ac, n int32
	var H, I, J, ad, j, ae, y, K, af, ag, ah, ai, L, N, O, p int32
	var z, A, P, Q, R, o, g, k, S, aj, h, ak, al, i, am, T int32
	var an, ao, U, ap, q, B, r, aq, b, s, ar, c, as, V int32
	var t, W, X, u, Y, Z, at int64
	aa = m.G0
	e = aa - 16
	m.G0 = e
	if l3 == 0 {
		goto a
	}
	C = 3
	D = l3 << (uint(C) % 32)
	v = l2 + 4
	E = D
	w = 0
d:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if ab != 0 {
		f = w
		goto e
	}
	F = E + -8
	if F != 0 {
		v = v + 8
		E = F
		w = w + 1
		goto d
	}
	f = int32(uint32(D+-8)>>(uint(C)%32)) + 1
e:
	if uint32(l3) < uint32(f) {
		goto f
	}
	if l3 == f {
		goto a
	}
	d = l3 - f
	l = l2 + f<<3
g:
	G = 16
	if uint32(d) < uint32(G) {
		goto h
	}
	x = G
i:
	ac = m.G0
	n = ac - 16
	m.G0 = n
	H = -1
	if H < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 28
	j = H
c:
	m.G0 = n + 16
	if j != -1 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[32]))
	if ae == 1126152 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 1126152
l:
	y = 0
	K = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(y)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	af = *(*int32)(unsafe.Add(a, _consts[32]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if ah != 0 {
		q = d
		B = l
		goto b
	}
	V = e + 8
m:
	at = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
n:
	m.G0 = e + 16
	return
a:
	as = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	goto n
o:
	s = 1126924
	ar = m.G0
	c = ar - 32
	m.G0 = c
	if uint32(d) < uint32(g) {
		goto p
	}
	if uint32(d) < uint32(d) {
		goto q
	}
	u = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(g) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = 1126924
	aq = m.G0
	b = aq - 32
	m.G0 = b
	if uint32(l3) < uint32(f) {
		goto s
	}
	if uint32(l3) < uint32(l3) {
		goto t
	}
	t = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(f) <= uint32(l3) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if q != 0 {
		d = q
		l = B
		goto g
	}
	goto a
k:
	ai = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	if j != 0 {
		goto v
	}
	V = 1127384
	goto m
h:
	x = d
	goto i
j:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	J = Fn1785(m, 2, l, x, n+12)
	a = m.M
	if J != I {
		*(*int32)(unsafe.Add(a, _consts[34])) = J
		j = -1
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	j = ad
	goto c
v:
	L = 3
	N = d << (uint(L) % 32)
	O = N
	p = j
	z = 0
	A = l + 4
w:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(p) < uint32(P) {
		o = p
		g = z
		goto x
	}
	Q = p - P
	R = O + -8
	if R != 0 {
		O = R
		p = Q
		z = z + 1
		A = A + 8
		goto w
	}
	o = Q
	g = int32(uint32(N+-8)>>(uint(L)%32)) + 1
x:
	if uint32(d) < uint32(g) {
		goto o
	}
	if d != g {
		goto y
	}
	if o != 0 {
		goto z
	}
	goto a
A:
	T = d - g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S - o
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ao != 3 {
		q = T
		B = k
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.T0[ap].(func(*base.Module, int32))(m, U)
	a = m.M
	q = T
	B = k
	goto b
z:
	al = m.G0
	i = al - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 79
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1126868
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1126908
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k = l + g<<3
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(o) <= uint32(S) {
		goto A
	}
	aj = m.G0
	h = aj - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 71
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1126816
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1126852
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	X = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	W = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	Z = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	Y = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1766(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, i, O, B, P, Q, C, e, b, j, D, k, E, F, p, R int32
	var as, q, S, T, r, at, s, U, V, t, au, u, W, X, v, av int32
	var Y, f, c, d, aw, y, G, ax, Z, aa, ab, H, I, z, l, n int32
	var A, ac, ay, ad, ae, af, ag, w, az, J, aA, ah, aB, x, K, ai int32
	var aC, aj, aD, aE, g, o, aF, aG, aH, aI, ak, al, aJ, aK, aL, am int32
	var aM, aN, aO, an, aP, ao, L, aQ, h, ap int32
	var aq, aR, aS, aT, N int64
	ar = m.G0
	i = ar - 144
	m.G0 = i
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = O - B
	if 23 < uint32(P) {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Q) <= uint32(O) {
		goto o
	}
	h = 0
b:
	m.G0 = i + 144
	return h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(F)
	o = g + 9
	if b == 0 {
		goto p
	}
	base.MemoryCopy(m, o, p, b)
p:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(aF)
	if aq != 0 {
		L = F
		N = aq
		goto j
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aG != 46 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if aH != 46 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if aI != 0 {
		goto d
	}
	L = F
	N = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aQ + j
	h = g
	goto b
q:
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = 48
	h = aE
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	ai = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = Fn1784(m, aC, K, x, aS, l0+28)
	a = m.M
	if aj == ai {
		ap = ai
		goto h
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = aj
	h = aD
	goto b
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Q
	K = aB
	goto e
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = C + B
	b = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = b + 24
	if b == 0 {
		goto k
	}
	if uint32(j) <= uint32(P) {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(D) < uint32(j) {
		goto s
	}
	x = D
	K = C
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = b + 10
	if uint32(ag) <= uint32(af) {
		goto u
	}
	w = af
v:
	if uint32(w) < uint32(ag) {
		w = w << 1
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = Fn1870(m, az, w)
	a = m.M
	if J == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	g = J
	goto i
k:
	ap = j + B
	goto h
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	aq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(e)))
	p = e + 24
	R = 0
	if p&3 == R {
		goto l
	}
	if b == 0 {
		goto l
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if as != 0 {
		goto x
	}
	l = p
	n = b
c:
	A = l
	ac = n
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ay != 0 {
		goto z
	}
	ae = A
A:
	if ae == 0 {
		goto t
	}
	goto k
s:
	k = D
B:
	if uint32(k) < uint32(j) {
		k = k << 1
		goto B
	}
	E = Fn1870(m, C, k)
	a = m.M
	if E == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	x = k
	K = E
	goto e
f:
	ae = 0
	goto A
a:
	if f == 0 {
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw == 0 {
		I = c
		z = d
		goto m
	}
	if uint32(d) < 4 {
		I = c
		z = d
		goto m
	}
	y = c
	G = d
C:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = ax ^ 0
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		l = y
		n = G
		goto c
	}
	ab = y + 4
	H = G + -4
	if 3 < uint32(H) {
		y = ab
		G = H
		goto C
	}
	I = ab
	z = H
m:
	if z == 0 {
		goto f
	}
	l = I
	n = z
	goto c
l:
	f = base.B2i32(b != R)
	c = p
	d = b
	goto a
x:
	q = b + -1
	S = 0
	T = base.B2i32(q != S)
	r = e + 25
	if r&3 == S {
		f = T
		c = r
		d = q
		goto a
	}
	if q == 0 {
		f = T
		c = r
		d = q
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 0 {
		l = r
		n = q
		goto c
	}
	s = b + -2
	U = 0
	V = base.B2i32(s != U)
	t = e + 26
	if t&3 == U {
		f = V
		c = t
		d = s
		goto a
	}
	if s == 0 {
		f = V
		c = t
		d = s
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au == 0 {
		l = t
		n = s
		goto c
	}
	u = b + -3
	W = 0
	X = base.B2i32(u != W)
	v = e + 27
	if v&3 == W {
		f = X
		c = v
		d = u
		goto a
	}
	if u == 0 {
		f = X
		c = v
		d = u
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av == 0 {
		l = v
		n = u
		goto c
	}
	Y = b + -4
	f = base.B2i32(Y != 0)
	c = e + 28
	d = Y
	goto a
z:
	ad = ac + -1
	if ad != 0 {
		A = A + 1
		ac = ad
		goto y
	}
	goto f
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ah != 0 {
		g = ah
		goto i
	}
	h = 0
	goto b
w:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = 48
	h = aA
	goto b
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = 1
	if ak == -2 {
		goto D
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aJ != 47 {
		goto E
	}
D:
	aK = Fn1809(m, o, i, al)
	a = m.M
	am = aK
F:
	if am == 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, _consts[34]))
	if aM == 44 {
		goto H
	}
	h = 0
	goto b
G:
	aT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	an = base.I32_rotl(aO&61440, int32(20)) + -1
	if 11 < uint32(an) {
		ao = 0
		goto I
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[39]))))
	ao = aP
I:
	L = ao
	N = aT
	goto j
E:
	aL = Fn1795(m, ak, o, i, al)
	a = m.M
	am = aL
	goto F
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + j
	goto g
}
func Fn1845(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, h, i int64
	var z, j, k, f, A int32
	var l, b, n, o, e, B, C, p, q, r, D, E, F, G, H, I float64
	var J, K, L, s, N, t, u, O, P, Q, c, v, w, x, g, R float64
	var S, T, U, V, W, X, y float64
	_, _ = z, A
	d = base.I64_reinterpret_f64(l0)
	if !(581272283906047 < uint64(d+-4606800540372828160)) {
		z = 0
		l = *(*float64)(unsafe.Add(a, _consts[41]))
		b = base.F64_add(l0, float64(-1))
		n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
		o = base.F64_mul(l, n)
		e = base.F64_mul(b, b)
		B = *(*float64)(unsafe.Add(a, _consts[52]))
		C = *(*float64)(unsafe.Add(a, _consts[53]))
		p = base.F64_mul(e, base.F64_add(base.F64_mul(b, B), C))
		q = base.F64_add(o, p)
		r = base.F64_mul(e, e)
		D = *(*float64)(unsafe.Add(a, _consts[54]))
		E = *(*float64)(unsafe.Add(a, _consts[55]))
		F = *(*float64)(unsafe.Add(a, _consts[56]))
		G = *(*float64)(unsafe.Add(a, _consts[57]))
		H = *(*float64)(unsafe.Add(a, _consts[58]))
		I = *(*float64)(unsafe.Add(a, _consts[59]))
		J = *(*float64)(unsafe.Add(a, _consts[60]))
		K = *(*float64)(unsafe.Add(a, _consts[61]))
		L = *(*float64)(unsafe.Add(a, _consts[51]))
		return base.F64_add(q, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, D), E)), base.F64_add(base.F64_mul(b, F), G))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, H), I)), base.F64_add(base.F64_mul(b, J), K)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b, n), l), base.F64_mul(b, L)), base.F64_add(p, base.F64_sub(o, q)))))
	}
	j = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if 4294934559 < uint32(j+-32752) {
		h = d
		goto a
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto c
	}
	return math.Float64frombits(uint64(0xfff0000000000000))
b:
	return y
a:
	i = h + -4604367669032910848
	f = base.I32_wrap_i64(int64(uint64(i)>>46)) & 63 << 4
	N = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	t = base.F64_add(N, base.F64_convert_i64_s(i>>52))
	A = 0
	u = *(*float64)(unsafe.Add(a, _consts[41]))
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	P = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	c = base.F64_mul(O, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), P), Q))
	v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	w = base.F64_mul(u, v)
	x = base.F64_add(t, w)
	g = base.F64_mul(c, c)
	R = *(*float64)(unsafe.Add(a, _consts[45]))
	S = *(*float64)(unsafe.Add(a, _consts[46]))
	T = *(*float64)(unsafe.Add(a, _consts[47]))
	U = *(*float64)(unsafe.Add(a, _consts[48]))
	V = *(*float64)(unsafe.Add(a, _consts[49]))
	W = *(*float64)(unsafe.Add(a, _consts[50]))
	X = *(*float64)(unsafe.Add(a, _consts[51]))
	y = base.F64_add(x, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(c, T), U)), base.F64_add(base.F64_mul(c, V), W)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, v), u), base.F64_mul(X, c)), base.F64_add(w, base.F64_sub(t, x)))))
	goto b
c:
	if d == 9218868437227405312 {
		y = l0
		goto b
	}
	if d < 0 {
		goto d
	}
	k = 32752
	if j&k != k {
		goto e
	}
d:
	s = base.F64_sub(l0, l0)
	return base.F64_div(s, s)
e:
	h = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto a
}
