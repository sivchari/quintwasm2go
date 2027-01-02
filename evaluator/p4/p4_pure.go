package p4

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p3"
	"unsafe"
)

func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var oQ, b, dK, A, ci, a4, cj, a5, oR, gI, gJ, dL, Y, ck, gK, oS int32
	var gL, gM, cl, oT, e, dM, B, C, dN, oU, gN, gO, dO, cm, gP, Z int32
	var oV, gQ, gR, cn, oW, f, D, c, dP, E, oX, K, r, p, L, ap int32
	var oY, d, t, co, aa, gS, oZ, bm, bn, o0, gT, bo, gU, gV, dQ, dR int32
	var dS, o1, o2, o3, gW, G, aq, cp, o4, g, gX, gY, dT, dU, cq, ab int32
	var gZ, dV, g0, g1, g2, bp, cr, g3, g4, g5, dW, g6, g7, g8, g9, ha int32
	var hb, hc, dX, hd, o5, he, hf, hg, hh, cs, o6, h, o7, ar, o8, o9 int32
	var as, pa, pb, bq, hi, ac, hj, ct, pc, i, at, cu, ad, hk, pd, br int32
	var bs, pe, hl, bt, hm, hn, dY, dZ, d0, pf, pg, ph, au, N, cv, ae int32
	var ho, pi, bu, bv, pj, hp, bw, hq, hr, d1, d2, d3, pk, pl, pm, av int32
	var cw, af, hs, pn, bx, by, po, ht, bz, hu, hv, d4, d5, d6, pp, pq int32
	var pr, hw, H, aw, ax, cx, ag, hx, ps, bA, bB, pt, hy, bC, hz, hA int32
	var d7, d8, d9, pu, pv, pw, ay, O, cy, ah, hB, px, bD, bE, py, hC int32
	var bF, hD, hE, ea, eb, ec, pz, pA, pB, hF, hG, ed, ee, pC, ef, pD int32
	var hH, bG, eg, pE, q, cz, pF, j, pG, pH, eh, pI, ei, ej, pJ, ek int32
	var pK, hI, pL, pM, el, pN, em, pO, en, aM, bH, a6, pP, I, cA, eo int32
	var ep, eq, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, hJ, p1, hK int32
	var cB, er, cC, cD, p2, p3, cE, p4, u, p5, ai, bI, hL, hM, hN, hO int32
	var es, aN, hP, hQ, hR, hS, hT, hU, hV, cF, hW, hX, p6, p7, hY, p8 int32
	var p9, qa, qb, qc, qd, qe, cG, qf, v, qg, aj, bJ, hZ, h0, h1, h2 int32
	var et, aO, h3, h4, h5, h6, h7, h8, h9, cH, ia, ib, qh, qi, ic, qj int32
	var qk, ql, qm, qn, qo, qp, qq, eu, cI, P, ev, ak, qr, ew, ex, qs int32
	var id, ie, ig, az, ih, ii, ij, bK, bL, bM, qt, qu, ik, il, qv, qw int32
	var ey, qx, ez, eA, qy, eB, qz, im, qA, qB, eC, qC, in, io, ip, iq int32
	var qD, qE, eD, eE, eF, ir, is, it, iu, iv, eG, eH, eI, eJ, iw, ix int32
	var iy, iz, qF, qG, eK, eL, eM, iA, iB, iC, iD, iE, eN, eO, eP, eQ int32
	var eR, qH, eS, aP, bN, a7, qI, J, cJ, eT, eU, eV, qJ, qK, qL, qM int32
	var qN, qO, qP, qQ, qR, qS, qT, iF, qU, iG, cK, eW, cL, cM, qV, qW int32
	var cN, qX, w, qY, al, bO, iH, iI, iJ, iK, eX, aQ, iL, iM, iN, iO int32
	var iP, iQ, iR, cO, iS, iT, qZ, q0, iU, q1, q2, q3, q4, q5, q6, q7 int32
	var cP, q8, x, q9, am, bP, iV, iW, iX, iY, eY, aR, iZ, i0, i1, i2 int32
	var i3, i4, i5, cQ, i6, i7, ra, rb, i8, rc, rd, re, rf, rg, rh, ri int32
	var rj, eZ, cR, Q, e0, an, rk, e1, e2, rl, i9, ja, jb, aA, jc, jd int32
	var je, bQ, bR, bS, rm, rn, jf, jg, ro, rp, e3, rq, jh, ji, e4, e5 int32
	var e6, jj, jk, jl, e7, e8, e9, fa, jm, jn, a8, aS, a9, cS, cT, rr int32
	var cU, cV, fb, T, fc, jo, rs, cW, fd, fe, jp, jq, jr, js, rt, jt int32
	var ju, jv, jw, jx, jy, jz, jA, ru, rv, ff, fg, fh, fi, fj, rw, jB int32
	var rx, ry, fk, rz, jC, rA, rB, rC, jD, rD, fl, rE, jE, rF, rG, fm int32
	var rH, jF, bT, ba, rI, ao, bU, rJ, rK, aT, rL, rM, cX, rN, cY, cZ int32
	var jG, jH, fn, rO, jI, c0, fo, fp, jJ, jK, fq, jL, jM, fr, fs, jN int32
	var jO, jP, jQ, jR, rP, rQ, bV, c1, c2, bb, bc, bd, be, jS, rR, rS int32
	var rT, rU, rV, rW, rX, rY, rZ, jT, jU, jV, ft, jW, jX, c3, c4, jY int32
	var bW, r0, aU, bf, c5, R, bX, jZ, fu, j0, j1, j2, j3, bY, j4, c6 int32
	var fv, j5, j6, j7, j8, j9, ka, kb, kc, kd, fw, ke, fx, kf, fy, kg int32
	var kh, ki, kj, kk, kl, km, c7, kn, ko, kp, kq, kr, fz, ks, r1, kt int32
	var r2, aB, r3, c8, r4, k, aV, aW, ku, kv, kw, kx, ky, bZ, kz, kA int32
	var c9, kB, r5, fA, kC, kD, kE, kF, r6, fB, kG, kH, kI, kJ, kK, fC int32
	var kL, kM, kN, kO, kP, r7, fD, kQ, kR, kS, da, fE, kT, db, r8, l int32
	var r9, aC, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, s, fF, fG int32
	var bg, fH, y, aX, kU, kV, b0, z, sl, kW, kX, kY, kZ, k0, sm, fI int32
	var k1, k2, fJ, fK, sn, k3, k4, k5, U, bh, so, b1, fL, sp, fM, fN int32
	var sq, b2, sr, aD, ss, st, aE, su, fO, V, b3, dc, sv, n, W, X int32
	var k6, k7, dd, b4, k8, k9, la, sw, fP, lb, lc, ld, le, sx, fQ, lf int32
	var lg, lh, li, lj, fR, lk, ll, lm, ln, lo, sy, fS, lp, lq, fT, lr int32
	var de, fU, ls, aY, aZ, lt, fV, lu, lv, lw, df, b5, lx, ly, lz, sz int32
	var fW, lA, lB, lC, lD, sA, fX, lE, lF, lG, lH, lI, fY, lJ, lK, lL int32
	var lM, lN, sB, fZ, lO, lP, lQ, lR, f0, dg, lS, lT, sC, dh, sD, a0 int32
	var f1, lU, lV, sE, lW, f2, lX, f3, sF, sG, sH, sI, sJ, bi, S, lY int32
	var lZ, l6, l7, l8, a1, l9, sK, ma, mb, f4, f5, sL, mc, md, me, di int32
	var sM, aF, sN, sO, aG, sP, dj, sQ, o, F, dk, mf, mg, bj, sR, b6 int32
	var f6, sS, f7, f8, sT, b7, sU, aH, sV, f9, dl, mh, mi, mj, mk, b8 int32
	var dm, ml, sW, ga, mm, mn, mo, mp, sX, gb, mq, mr, ms, mt, mu, gc int32
	var mv, mw, mx, my, mz, sY, gd, mA, mB, mC, mD, dn, ge, mE, a2, mF int32
	var mG, mH, b9, mI, mJ, do, mK, sZ, gf, mL, mM, mN, mO, s0, gg, mP int32
	var mQ, mR, mS, mT, gh, mU, mV, mW, mX, mY, s1, gi, mZ, m0, gj, m1 int32
	var dp, gk, m2, m3, m4, gl, s2, gm, gn, s3, m5, s4, s5, aI, s6, s7 int32
	var aJ, s8, bk, ca, cb, s9, ta, dq, m6, m7, m8, m9, na, nb, nc, nd int32
	var tb, tc, a3, bl, ne, gp, td, gq, dr, te, nf, ds, aK, gr, ng, nh int32
	var ni, nj, gs, cc, aL, nk, nl, nm, gt, nn, dt, cd, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, gu, nx, gv, gw, ny, nz, nA, nB, nC, nD, nE int32
	var nF, nG, du, nH, nI, nJ, nK, gx, tf, nL, tg, th int32
	var dv, nM, nN, dw, nO, nP, ti, tj, tk, tl, dx, nQ, nR, gy, nS, nT int64
	var tm, tn, nU, nV, to, tp, nW, gz, nX, tq, tr, nY, nZ, dy, n0, n1 int64
	var dz, n2, n3, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE int64
	var tF, tG, tH, tI, tJ, tK, tL, dA, n4, dB, n5, n6, tM, tN, tO, tP int64
	var tQ, tR, tS, tT, tU, ce, n7, tV, n8, tW, dC, n9, tX, oa, tY, ob int64
	var gA, oc, od, tZ, oe, of, gB, t0, t1, t2, t3, cf, og, t4, oh, t5 int64
	var dD, oi, t6, oj, t7, ok, gC, ol, om, t8, on, oo, gD, t9, ua, ub int64
	var uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, cg, op, un, oq, uo int64
	var dE, or, up, os, uq, ot, gE, ou, ov, ur, ow, ox, gF, us, ut, uu int64
	var uv, ch, oy, uw, oz, ux, dF, oA, uy, oB, uz, oC, gG, oD, oE, uA int64
	var oF, oG, gH, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN int64
	var uO, uP, uQ, uR, uS, uT, dG, oH, oI, dH, oJ, oK, oL, dI, oM, oN int64
	var dJ, oO, oP int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o2, o3, pg, ph, pl, pm, pq, pr, pv, pw, pA, pB, pQ, p2, qJ, qV
	_, _ = rt, rI
	oQ = m.G0
	b = oQ - 416
	m.G0 = b
	dK = l0
	A = l1
	ci = l2
	a4 = l3
	cj = l4
	a5 = l5
be:
	if a4 != 0 {
		goto bf
	}
	gI = 0
bg:
	dM = dK
	B = A
	C = gI
	dN = ci
bh:
	if a5 != 0 {
		goto bi
	}
	gN = 0
bj:
	D = dM
	c = B
	dP = cj
	E = gN
bk:
	oX = base.B2i32(uint32(C) < uint32(E))
	if oX == 0 {
		goto bl
	}
	K = dN
	r = C
	p = E
	L = dP
bm:
	if uint32(r) < 33 {
		goto bn
	}
	if uint32(r<<1) <= uint32(p) {
		goto bo
	}
	if uint32(r) < 257 {
		goto bp
	}
	ap = b + 256
	oY = base.I32_div_u_s(p, int32(3))
	d = oY + 1
	if uint32(r) < uint32(d) {
		goto bq
	}
	t = d
br:
	if t == 0 {
		goto F
	}
	co = t << 2
	aa = Fn1864(m, co)
	a = m.M
	if aa == 0 {
		goto bs
	}
	if co == 0 {
		goto bt
	}
	base.MemoryCopy(m, aa, K, co)
bt:
	gS = t << 2
	oZ = *(*int32)(unsafe.Add(a, uint32(aa+gS+-4)))
	if oZ == 0 {
		goto bu
	}
	dQ = t
	dR = aa
	dS = t
G:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(ap))) = dQ
	o1 = 2
	*(*uint8)(unsafe.Add(a, uint32(ap)+12)) = uint8(o1)
H:
	gW = r - t
	if uint32(gW) < uint32(d) {
		goto bv
	}
	G = d
bw:
	aq = G + t
	if uint32(aq) <= uint32(r) {
		goto bx
	}
	cp = 1077044
	o4 = m.G0
	g = o4 - 32
	m.G0 = g
	if uint32(r) < uint32(t) {
		goto by
	}
	if uint32(r) < uint32(aq) {
		goto bz
	}
	dx = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(t) <= uint32(aq) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dx | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dx | base.I64_extend_i32_u(g+8)
	Fn92(m, 1048753, g+16, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 416
	return
bp:
	s = int32(uint32(r) >> 1)
	if uint32(p) < uint32(s) {
		goto bB
	}
	fF = r - s
	fG = p - s
	bg = fF + fG
	fH = 1
	y = bg + fH
	aX = y << 2
	if aX != 0 {
		goto bC
	}
	b0 = 0
I:
	z = Fn1865(m, b0)
	a = m.M
	if z == 0 {
		goto p
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(z+-4))))
	if sl&3 == 0 {
		goto p
	}
	if b0 == 0 {
		goto p
	}
	base.MemoryFill(m, z, int32(0), b0)
p:
	if z == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	kW = 2
	kX = s << (uint(kW) % 32)
	kY = K + kX
	kZ = L + kX
	Fn212(m, z, y, kY, fF, kZ, fG)
	a = m.M
	k0 = y << (uint(kW) % 32)
	sm = *(*int32)(unsafe.Add(a, uint32(z+k0+-4)))
	if sm == 0 {
		goto bE
	}
	V = y
	b3 = z
q:
	if uint32(s) <= uint32(c) {
		goto bF
	}
	dc = 1077092
	sv = m.G0
	n = sv - 32
	m.G0 = n
	if uint32(c) < uint32(s) {
		goto bG
	}
	if uint32(c) < uint32(c) {
		goto bH
	}
	dI = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(s) <= uint32(c) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dI | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dI | base.I64_extend_i32_u(n+8)
	Fn92(m, 1048753, n+16, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	at = b + 176
	if G == 0 {
		goto J
	}
	cu = G << 2
	ad = Fn1864(m, cu)
	a = m.M
	if ad == 0 {
		goto bJ
	}
	if cu == 0 {
		goto bK
	}
	base.MemoryCopy(m, ad, K+t<<2, cu)
bK:
	hk = G << 2
	pd = *(*int32)(unsafe.Add(a, uint32(ad+hk+-4)))
	if pd == 0 {
		goto bL
	}
	dY = G
	dZ = ad
	d0 = G
K:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(at))) = dY
	pf = 2
	*(*uint8)(unsafe.Add(a, uint32(at)+12)) = uint8(pf)
L:
	au = b + 240
	N = r - aq
	if N == 0 {
		goto M
	}
	cv = N << 2
	ae = Fn1864(m, cv)
	a = m.M
	if ae == 0 {
		goto bM
	}
	if cv == 0 {
		goto bN
	}
	base.MemoryCopy(m, ae, K+aq<<2, cv)
bN:
	ho = N << 2
	pi = *(*int32)(unsafe.Add(a, uint32(ae+ho+-4)))
	if pi == 0 {
		goto bO
	}
	d1 = N
	d2 = ae
	d3 = N
N:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(au))) = d1
	pk = 2
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(pk)
O:
	if p == 0 {
		goto bP
	}
	av = b + 304
	if d == 0 {
		goto P
	}
	cw = d << 2
	af = Fn1864(m, cw)
	a = m.M
	if af == 0 {
		goto bQ
	}
	if cw == 0 {
		goto bR
	}
	base.MemoryCopy(m, af, L, cw)
bR:
	hs = d << 2
	pn = *(*int32)(unsafe.Add(a, uint32(af+hs+-4)))
	if pn == 0 {
		goto bS
	}
	d4 = d
	d5 = af
	d6 = d
Q:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	pp = 2
	*(*uint8)(unsafe.Add(a, uint32(av)+12)) = uint8(pp)
R:
	hw = p - d
	if uint32(hw) < uint32(d) {
		goto bT
	}
	H = d
bU:
	aw = H + d
	if uint32(p) < uint32(aw) {
		goto bV
	}
	ax = b + 208
	if H == 0 {
		goto S
	}
	cx = H << 2
	ag = Fn1864(m, cx)
	a = m.M
	if ag == 0 {
		goto bW
	}
	if cx == 0 {
		goto bX
	}
	base.MemoryCopy(m, ag, L+d<<2, cx)
bX:
	hx = H << 2
	ps = *(*int32)(unsafe.Add(a, uint32(ag+hx+-4)))
	if ps == 0 {
		goto bY
	}
	d7 = H
	d8 = ag
	d9 = H
T:
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7
	pu = 2
	*(*uint8)(unsafe.Add(a, uint32(ax)+12)) = uint8(pu)
U:
	ay = b + 288
	O = p - aw
	if O == 0 {
		goto V
	}
	cy = O << 2
	ah = Fn1864(m, cy)
	a = m.M
	if ah == 0 {
		goto bZ
	}
	if cy == 0 {
		goto b0
	}
	base.MemoryCopy(m, ah, L+aw<<2, cy)
b0:
	hB = O << 2
	px = *(*int32)(unsafe.Add(a, uint32(ah+hB+-4)))
	if px == 0 {
		goto b1
	}
	ea = O
	eb = ah
	ec = O
W:
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea
	pz = 2
	*(*uint8)(unsafe.Add(a, uint32(ay)+12)) = uint8(pz)
X:
	hF = b + 160
	Fn213(m, hF, b+256, b+240)
	a = m.M
	hG = b + 192
	Fn213(m, hG, b+304, b+288)
	a = m.M
	Fn214(m, b+224, hF, b+176)
	a = m.M
	Fn214(m, b+272, hG, b+208)
	a = m.M
	ed = 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if ee == ed {
		goto Y
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
	switch pC {
	default:
	case 1:
		goto Y
	case 2:
		goto b2
	}
	if ee != 0 {
		goto Z
	}
	ef = 2
aa:
	Fn215(m, b+120, b+256, b+304)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if pD != 0 {
		goto b3
	}
	hH = 1
b4:
	eh = hH
ab:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pI
	tM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = tM
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(eh)
	ei = 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if ej == ei {
		goto ac
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+300)))
	switch pJ {
	default:
	case 1:
		goto ac
	case 2:
		goto b5
	}
	if ej != 0 {
		goto ad
	}
	ek = 2
ae:
	Fn215(m, b+120, b+240, b+288)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if pK != 0 {
		goto b6
	}
	hI = 1
b7:
	el = hI
af:
	pN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pN
	tN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = tN
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(el)
	Fn216(m, b+352, b+160, b+176)
	a = m.M
	Fn216(m, b+368, b+192, b+208)
	a = m.M
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+364)))
	if em == 1 {
		goto ag
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+380)))
	switch pO {
	default:
	case 1:
		goto ag
	case 2:
		goto b8
	}
	if em != 0 {
		goto ah
	}
	en = 2
ai:
	aM = b + 144
	bH = b + 352
	a6 = b + 368
	pP = m.G0
	I = pP - 16
	m.G0 = I
	cA = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if ep == 0 {
		goto b9
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if eq != 0 {
		goto ca
	}
b9:
	pQ = 0
	pR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = pR
	tO = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aM))) = tO
cb:
	pZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if pZ == 0 {
		goto aj
	}
	Fn1867(m, cA)
	a = m.M
aj:
	p0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if p0 == 0 {
		goto ak
	}
	hJ = eo
cc:
	Fn1867(m, hJ)
	a = m.M
ak:
	m.G0 = I + 16
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if p1 != 0 {
		goto cd
	}
	hK = 1
ce:
	ey = hK
al:
	qx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qx
	uc = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = uc
	*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(ey)
	ez = 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if eA == ez {
		goto am
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	switch qy {
	default:
	case 1:
		goto am
	case 2:
		goto cf
	}
	if eA != 0 {
		goto an
	}
	eB = 2
ao:
	Fn215(m, b+120, b+224, b+272)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if qz != 0 {
		goto cg
	}
	im = 1
ch:
	eC = im
ap:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = qC
	ud = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ud
	*(*uint8)(unsafe.Add(a, uint32(b)+348)) = uint8(eC)
	Fn216(m, b+120, b+224, b+240)
	a = m.M
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	io = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ip
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = io
	if io == -1 {
		goto ci
	}
	if iq != 0 {
		goto aq
	}
	qD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qD
	ue = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ue
cj:
	eD = 1
	eE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if in&255 == eD {
		goto ck
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ir != 0 {
		goto cl
	}
	is = 1
cm:
	eG = eE
	eH = ir
	eI = eF
	eJ = is
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(eJ)
	Fn219(m, b+384, b+144, b+256)
	a = m.M
	Fn216(m, b+120, b+272, b+288)
	a = m.M
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ix
	if ix == -1 {
		goto cn
	}
	if iz != 0 {
		goto as
	}
	qF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qF
	uf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = uf
co:
	eK = 1
	eL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if iw&255 == eK {
		goto cp
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iA != 0 {
		goto cq
	}
	iB = 1
cr:
	eN = eL
	eO = iA
	eP = eM
	eQ = iB
at:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eN
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(eQ)
	Fn219(m, b+400, b+144, b+304)
	a = m.M
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if eR == 1 {
		goto au
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+412)))
	switch qH {
	default:
	case 1:
		goto au
	case 2:
		goto cs
	}
	if eR != 0 {
		goto av
	}
	eS = 2
aw:
	aP = b + 144
	bN = b + 384
	a7 = b + 400
	qI = m.G0
	J = qI - 16
	m.G0 = J
	cJ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if eU == 0 {
		goto ct
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if eV != 0 {
		goto cu
	}
ct:
	qJ = 0
	qK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = qK
	ug = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aP))) = ug
cv:
	qS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if qS == 0 {
		goto ax
	}
	Fn1867(m, cJ)
	a = m.M
ax:
	qT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if qT == 0 {
		goto ay
	}
	iF = eT
cw:
	Fn1867(m, iF)
	a = m.M
ay:
	m.G0 = J + 16
	qU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if qU != 0 {
		goto cx
	}
	iG = 1
cy:
	e3 = iG
az:
	rq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rq
	uE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uE
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(e3)
	jh = b + 144
	Fn220(m, jh, b+40, b+320)
	a = m.M
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	Fn221(m, b+120, jh, 3)
	a = m.M
	e4 = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ji == e4 {
		goto cz
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if jj != 0 {
		goto cA
	}
	jk = 1
cB:
	e7 = e6
	e8 = e5
	e9 = jj
	fa = jk
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e7
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(fa)
	jm = b + 120
	jn = b + 336
	Fn220(m, jm, b+320, jn)
	a = m.M
	Fn222(m, b+72, jm)
	a = m.M
	Fn220(m, b+88, jn, b+8)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if cS != 1 {
		goto cC
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cT != 0 {
		goto cD
	}
	fb = 4
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(a9)
cE:
	if a8 != 0 {
		Fn1868(m, aS)
		a = m.M
	}
h:
	Fn222(m, b+144, b+120)
	a = m.M
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 24
	rD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if rD != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 17179869184
cG:
	fl = 1
	if jD&255 == fl {
		goto cH
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if rE != 0 {
		goto cI
	}
	jE = 1
cJ:
	fm = jE
aC:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(fm)
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uJ
	rH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = rH
	jF = b + 120
	Fn216(m, b+104, b+144, jF)
	a = m.M
	uK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = uL
	Fn214(m, jF, b+72, b+24)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rI = 0
	uM = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = uM
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+101)))
	uN = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = uN
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(rK)
	*(*uint8)(unsafe.Add(a, uint32(b)+142)) = uint8(rJ)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if aT != 1 {
		goto cK
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+142)))
	*(*uint8)(unsafe.Add(a, uint32(b)+146)) = uint8(rL)
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+140)))
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(rM)
	bb = ao
	bc = bT
	bd = ba
	be = bU
c:
	jS = b + 101
	rR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if rR != 0 {
		rS = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn1868(m, rS)
		a = m.M
	}
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	*(*uint16)(unsafe.Add(a, uint32(jS))) = uint16(rT)
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+146)))
	*(*uint8)(unsafe.Add(a, uint32(jS)+2)) = uint8(rU)
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	rV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if rV != 0 {
		rW = *(*int32)(unsafe.Add(a, uint32(b)+124))
		Fn1868(m, rW)
		a = m.M
	}
	uO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	rX = 0
	uP = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	uR = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = uQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = uO
	Fn220(m, b+120, b+144, b+56)
	a = m.M
	rY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if rY != rX {
		rZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
		Fn1868(m, rZ)
		a = m.M
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = uT
	jT = 2
	jU = c << (uint(jT) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 8
	jV = b + 140
	ft = 16
cL:
	jW = 2
	jX = int32(uint32(ft) >> (uint(jW) % 32))
	c3 = d << (uint(jT) % 32) * jX
	c4 = jV + -4
	jY = int32(uint32(c4-(b+120)) >> (uint(jW) % 32))
	bW = *(*int32)(unsafe.Add(a, uint32(c4)))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+12)))
	switch r0 {
	default:
	case 1:
		goto b
	case 2:
		goto cM
	}
	aU = jY * d
	if uint32(c) < uint32(aU) {
		goto cN
	}
	bf = c - d*jX
	c5 = c - aU
	R = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if uint32(c5) < uint32(R) {
		goto cO
	}
	bX = R
cP:
	jZ = bX << 2
	fu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX == 0 {
		goto r
	}
	j0 = D + aU<<2
	j1 = 0
	if bX == 1 {
		kf = j1
		fy = j1
		goto cQ
	}
	if uint32(R) < uint32(bf) {
		goto cR
	}
	j2 = bf
cS:
	j3 = 0
	bY = D + c3
	j4 = j3
	c6 = fu
	fv = j3
cT:
	j5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	j6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	j7 = j5 - j6
	*(*int32)(unsafe.Add(a, uint32(bY))) = j7 - fv
	j8 = 4
	j9 = bY + j8
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(c6+j8)))
	kc = ka - kb
	kd = base.B2i32(uint32(j5) < uint32(j6)) | base.B2i32(uint32(j7) < uint32(fv))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kc - kd
	fw = base.B2i32(uint32(ka) < uint32(kb)) | base.B2i32(uint32(kc) < uint32(kd))
	ke = 8
	fx = j4 + 2
	if j2&-2 != fx {
		bY = bY + ke
		j4 = fx
		c6 = c6 + ke
		fv = fw
		goto cT
	}
	if bX&1 == 0 {
		kl = fw
		goto cU
	}
	kf = fx
	fy = fw
cQ:
	kg = kf << 2
	kh = j0 + kg
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(fu+kg)))
	kk = ki - kj
	*(*int32)(unsafe.Add(a, uint32(kh))) = kk - fy
	kl = base.B2i32(uint32(ki) < uint32(kj)) | base.B2i32(uint32(kk) < uint32(fy))
cU:
	if kl == 0 {
		goto r
	}
	if uint32(c5) <= uint32(R) {
		goto s
	}
	if uint32(R) < uint32(bf) {
		goto cV
	}
	km = bf
cW:
	c7 = j0 + jZ
	kn = km<<2 + (c3 - jU)
cX:
	ko = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ko + -1
	if ko != 0 {
		goto r
	}
	kp = 4
	kq = kn + kp
	if kq == 0 {
		goto s
	}
	c7 = c7 + kp
	kn = kq
	goto cX
cY:
	ct = 1077108
	pc = m.G0
	i = pc - 32
	m.G0 = i
	if uint32(c) < uint32(ac) {
		goto cZ
	}
	if uint32(c) < uint32(c) {
		goto c0
	}
	dz = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ac) <= uint32(c) {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dz | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dz | base.I64_extend_i32_u(i+8)
	Fn92(m, 1048753, i+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	if a4 == 1 {
		goto a
	}
	gJ = 4
	dL = dK + gJ
	Y = 1
	ck = ci + gJ
	gK = a4<<2 + -4
c3:
	oS = *(*int32)(unsafe.Add(a, uint32(ck)))
	if oS != 0 {
		goto c4
	}
	gL = 4
	gM = gK + -4
	if gM != 0 {
		dL = dL + gL
		Y = Y + 1
		ck = ck + gL
		gK = gM
		goto c3
	}
	goto a
bf:
	oR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if oR == 0 {
		goto c2
	}
	gI = a4
	goto bg
c4:
	if !(uint32(A) <= uint32(Y+-1)) {
		dM = dL
		B = A - Y
		C = a4 - Y
		dN = ck
		goto bh
	}
	cl = 1076948
	oT = m.G0
	e = oT - 32
	m.G0 = e
	if uint32(A) < uint32(Y) {
		goto c5
	}
	if uint32(A) < uint32(A) {
		goto c6
	}
	dv = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(Y) <= uint32(A) {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dv | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dv | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dv | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dv | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	nN = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = nN | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = nN | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	nM = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = nM | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = nM | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049171, e+16, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	if a5 == 1 {
		goto a
	}
	gO = 4
	dO = dM + gO
	cm = cj + gO
	gP = a5<<2 + -4
	Z = 1
c9:
	oV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if oV != 0 {
		goto da
	}
	gQ = 4
	gR = gP + -4
	if gR == 0 {
		goto a
	}
	dO = dO + gQ
	cm = cm + gQ
	gP = gR
	Z = Z + 1
	goto c9
bi:
	oU = *(*int32)(unsafe.Add(a, uint32(cj)))
	if oU == 0 {
		goto c8
	}
	gN = a5
	goto bj
da:
	if !(uint32(B) <= uint32(Z+-1)) {
		D = dO
		c = B - Z
		dP = cm
		E = a5 - Z
		goto bk
	}
	cn = 1076964
	oW = m.G0
	f = oW - 32
	m.G0 = f
	if uint32(B) < uint32(Z) {
		goto db
	}
	if uint32(B) < uint32(B) {
		goto dc
	}
	dw = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(Z) <= uint32(B) {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dw | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dw | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dw | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dw | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	nP = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = nP | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = nP | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	nO = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = nO | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = nO | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049171, f+16, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	K = dP
	r = E
	p = C
	L = dN
	goto bm
bo:
	ac = int32(uint32(p) >> 1)
	Fn212(m, D, c, K, r, L, ac)
	a = m.M
	if uint32(c) < uint32(ac) {
		goto de
	}
	hj = ac << 2
	dK = D + hj
	A = c - ac
	ci = K
	a4 = r
	cj = L + hj
	a5 = p - ac
	goto be
bn:
	if r == 0 {
		goto a
	}
	gX = 2
	if uint32(E) < uint32(C) {
		goto df
	}
	gY = E
dg:
	dT = K
	dU = c << (uint(gX) % 32)
	cq = D
	ab = 0
dh:
	if uint32(c) < uint32(ab) {
		goto di
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(dT)))
	if gZ == 0 {
		goto t
	}
	dV = c - ab
	if uint32(dV) < uint32(p) {
		goto dj
	}
	g0 = D + ab<<2
	if p != 0 {
		goto dk
	}
	g9 = 0
dl:
	if dV == p {
		goto dm
	}
	ha = g0 + p<<2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = hb + g9
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc
	if uint32(hb) <= uint32(hc) {
		goto t
	}
	if dV-p == 1 {
		goto aD
	}
	dX = gY<<2 + 4
dn:
	hd = cq + dX
	o5 = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = o5 + 1
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	if he != 0 {
		goto t
	}
	hf = dX + 4
	if dU == hf {
		goto aD
	}
	dX = hf
	goto dn
bq:
	t = r
	goto br
F:
	o3 = 0
	tk = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = tk
	tl = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ap))) = tl
	goto H
aE:
	Fn1867(m, aa)
	a = m.M
	goto F
bs:
	Fn27(m, 4, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	o2 = 0
	ti = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = ti
	tj = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ap))) = tj
	Fn1867(m, aa)
	a = m.M
	goto H
do:
	if 4 <= uint32(t) {
		goto aE
	}
	goto aF
bu:
	bm = t
	bn = gS
dp:
	o0 = *(*int32)(unsafe.Add(a, uint32(aa+-4+bn)))
	if o0 != 0 {
		goto dq
	}
	gT = bn + -4
	if gT == 0 {
		goto do
	}
	bm = bm + -1
	bn = gT
	goto dp
dq:
	if uint32(bm) < uint32(t) {
		goto dr
	}
	bo = t
ds:
	if uint32(int32(uint32(t)>>2)) <= uint32(bm) {
		goto dt
	}
	if bn == 0 {
		goto aE
	}
	gU = bo << 2
	gV = Fn1870(m, aa, gU)
	a = m.M
	if gV != 0 {
		dQ = bo
		dR = gV
		dS = bo
		goto G
	}
	Fn27(m, 4, gU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	bo = bm
	goto ds
dt:
	if bn == 0 {
		goto aF
	}
	dQ = t
	dR = aa
	dS = bo
	goto G
bv:
	G = gW
	goto bw
bA:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dx | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dx | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	nR = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = nR | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = nR | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	nQ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = nQ | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = nQ | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049171, g+16, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	gY = C
	goto dg
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	pb = m.G0
	bq = pb - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = 1077188
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = b + 120
	hi = 1076644
	Fn77(m, 0, bq+8, hi, bq+12, hi, 1077192, 75, 1077232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	o9 = m.G0
	as = o9 - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 1076704
	pa = 1
	*(*uint16)(unsafe.Add(a, uint32(as)+28)) = uint16(pa)
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 1077516
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = as + 12
	Fn1631(m, as+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	o7 = m.G0
	ar = o7 - 32
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 1076704
	o8 = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+28)) = uint16(o8)
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = 1077172
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ar + 12
	Fn1631(m, ar+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	cs = 1077124
	o6 = m.G0
	h = o6 - 32
	m.G0 = h
	if uint32(c) < uint32(ab) {
		goto du
	}
	if uint32(c) < uint32(c) {
		goto dv
	}
	dy = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ab) <= uint32(c) {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dy | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dy | base.I64_extend_i32_u(h+8)
	Fn92(m, 1048753, h+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hg = 4
	hh = dT + hg
	if hh == K+r<<(uint(gX)%32) {
		goto a
	}
	dT = hh
	dU = dU + -4
	cq = cq + hg
	ab = ab + 1
	goto dh
dk:
	gy = base.I64_extend_i32_u(gZ)
	g1 = 0
	nS = 0
	if p == 1 {
		g6 = g1
		nX = nS
		goto dx
	}
	g2 = g1
	bp = cq
	cr = L
	nT = nS
dy:
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(bp))))
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(cr))))
	nU = nT + tm + tn*gy
	*(*uint32)(unsafe.Add(a, uint32(bp))) = uint32(nU)
	g3 = 4
	g4 = bp + g3
	nV = 32
	to = int64(*(*uint32)(unsafe.Add(a, uint32(g4))))
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(cr+g3))))
	nW = int64(uint64(nU)>>(uint(nV)%64)) + to + tp*gy
	*(*uint32)(unsafe.Add(a, uint32(g4))) = uint32(nW)
	gz = int64(uint64(nW) >> (uint(nV) % 64))
	g5 = 8
	dW = g2 + 2
	if p&-2 != dW {
		g2 = dW
		bp = bp + g5
		cr = cr + g5
		nT = gz
		goto dy
	}
	if p&1 == 0 {
		nZ = gz
		goto dz
	}
	g6 = dW
	nX = gz
dx:
	g7 = g6 << 2
	g8 = g0 + g7
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(g8))))
	tr = int64(*(*uint32)(unsafe.Add(a, uint32(L+g7))))
	nY = nX + tq + tr*gy
	*(*uint32)(unsafe.Add(a, uint32(g8))) = uint32(nY)
	nZ = int64(uint64(nY) >> 32)
dz:
	g9 = base.I32_wrap_i64(nZ)
	goto dl
dw:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dy | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dy | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	n1 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = n1 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = n1 | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	n0 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = n0 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = n0 | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049171, h+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	goto cY
c1:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dz | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dz | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	n3 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = n3 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = n3 | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	n2 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = n2 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = n2 | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049171, i+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ph = 0
	tu = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = tu
	tv = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(at))) = tv
	goto L
aG:
	Fn1867(m, ad)
	a = m.M
	goto J
bJ:
	Fn27(m, 4, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	pg = 0
	ts = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = ts
	tt = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(at))) = tt
	Fn1867(m, ad)
	a = m.M
	goto L
dA:
	if 4 <= uint32(G) {
		goto aG
	}
	goto aH
bL:
	br = G
	bs = hk
dB:
	pe = *(*int32)(unsafe.Add(a, uint32(ad+-4+bs)))
	if pe != 0 {
		goto dC
	}
	hl = bs + -4
	if hl == 0 {
		goto dA
	}
	br = br + -1
	bs = hl
	goto dB
dC:
	if uint32(br) < uint32(G) {
		goto dD
	}
	bt = G
dE:
	if uint32(int32(uint32(G)>>2)) <= uint32(br) {
		goto dF
	}
	if bs == 0 {
		goto aG
	}
	hm = bt << 2
	hn = Fn1870(m, ad, hm)
	a = m.M
	if hn != 0 {
		dY = bt
		dZ = hn
		d0 = bt
		goto K
	}
	Fn27(m, 4, hm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	bt = br
	goto dE
dF:
	if bs == 0 {
		goto aH
	}
	dY = G
	dZ = ad
	d0 = bt
	goto K
M:
	pm = 0
	ty = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = ty
	tz = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(au))) = tz
	goto O
aI:
	Fn1867(m, ae)
	a = m.M
	goto M
bM:
	Fn27(m, 4, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	pl = 0
	tw = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = tw
	tx = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(au))) = tx
	Fn1867(m, ae)
	a = m.M
	goto O
dG:
	if 4 <= uint32(N) {
		goto aI
	}
	goto aJ
bO:
	bu = N
	bv = ho
dH:
	pj = *(*int32)(unsafe.Add(a, uint32(ae+-4+bv)))
	if pj != 0 {
		goto dI
	}
	hp = bv + -4
	if hp == 0 {
		goto dG
	}
	bu = bu + -1
	bv = hp
	goto dH
dI:
	if uint32(bu) < uint32(N) {
		goto dJ
	}
	bw = N
dK:
	if uint32(int32(uint32(N)>>2)) <= uint32(bu) {
		goto dL
	}
	if bv == 0 {
		goto aI
	}
	hq = bw << 2
	hr = Fn1870(m, ae, hq)
	a = m.M
	if hr != 0 {
		d1 = bw
		d2 = hr
		d3 = bw
		goto N
	}
	Fn27(m, 4, hq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	bw = bu
	goto dK
dL:
	if bv == 0 {
		goto aJ
	}
	d1 = N
	d2 = ae
	d3 = bw
	goto N
Y:
	Fn215(m, b+120, b+256, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	pG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(pG) < 4 {
		eh = ed
		goto ab
	}
	pH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn1868(m, pH)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 17179869184
	eh = ed
	goto ab
bV:
	cz = 1077012
	pF = m.G0
	j = pF - 32
	m.G0 = j
	if uint32(p) < uint32(d) {
		goto dM
	}
	if uint32(p) < uint32(aw) {
		goto dN
	}
	dB = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(aw) {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dB | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dB | base.I64_extend_i32_u(j+8)
	Fn92(m, 1048753, j+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	bG = 0
	eg = 1077028
	pE = m.G0
	q = pE - 32
	m.G0 = q
	if uint32(bG) < uint32(d) {
		goto dP
	}
	dA = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(bG) <= uint32(d) {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dA | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dA | base.I64_extend_i32_u(q+8)
	Fn92(m, 1048753, q+16, eg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	pr = 0
	tC = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = tC
	tD = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(av))) = tD
	goto R
aK:
	Fn1867(m, af)
	a = m.M
	goto P
bQ:
	Fn27(m, 4, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	pq = 0
	tA = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = tA
	tB = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(av))) = tB
	Fn1867(m, af)
	a = m.M
	goto R
dR:
	if 4 <= uint32(d) {
		goto aK
	}
	goto aL
bS:
	bx = d
	by = hs
dS:
	po = *(*int32)(unsafe.Add(a, uint32(af+-4+by)))
	if po != 0 {
		goto dT
	}
	ht = by + -4
	if ht == 0 {
		goto dR
	}
	bx = bx + -1
	by = ht
	goto dS
dT:
	if uint32(bx) < uint32(d) {
		goto dU
	}
	bz = d
dV:
	if uint32(int32(uint32(d)>>2)) <= uint32(bx) {
		goto dW
	}
	if by == 0 {
		goto aK
	}
	hu = bz << 2
	hv = Fn1870(m, af, hu)
	a = m.M
	if hv != 0 {
		d4 = bz
		d5 = hv
		d6 = bz
		goto Q
	}
	Fn27(m, 4, hu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	bz = bx
	goto dV
dW:
	if by == 0 {
		goto aL
	}
	d4 = d
	d5 = af
	d6 = bz
	goto Q
bT:
	H = hw
	goto bU
S:
	pw = 0
	tG = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = tG
	tH = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ax))) = tH
	goto U
aM:
	Fn1867(m, ag)
	a = m.M
	goto S
bW:
	Fn27(m, 4, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	pv = 0
	tE = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = tE
	tF = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ax))) = tF
	Fn1867(m, ag)
	a = m.M
	goto U
dX:
	if 4 <= uint32(H) {
		goto aM
	}
	goto aN
bY:
	bA = H
	bB = hx
dY:
	pt = *(*int32)(unsafe.Add(a, uint32(ag+-4+bB)))
	if pt != 0 {
		goto dZ
	}
	hy = bB + -4
	if hy == 0 {
		goto dX
	}
	bA = bA + -1
	bB = hy
	goto dY
dZ:
	if uint32(bA) < uint32(H) {
		goto d0
	}
	bC = H
d1:
	if uint32(int32(uint32(H)>>2)) <= uint32(bA) {
		goto d2
	}
	if bB == 0 {
		goto aM
	}
	hz = bC << 2
	hA = Fn1870(m, ag, hz)
	a = m.M
	if hA != 0 {
		d7 = bC
		d8 = hA
		d9 = bC
		goto T
	}
	Fn27(m, 4, hz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	bC = bA
	goto d1
d2:
	if bB == 0 {
		goto aN
	}
	d7 = H
	d8 = ag
	d9 = bC
	goto T
V:
	pB = 0
	tK = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = tK
	tL = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ay))) = tL
	goto X
aO:
	Fn1867(m, ah)
	a = m.M
	goto V
bZ:
	Fn27(m, 4, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	pA = 0
	tI = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = tI
	tJ = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ay))) = tJ
	Fn1867(m, ah)
	a = m.M
	goto X
d3:
	if 4 <= uint32(O) {
		goto aO
	}
	goto aP
b1:
	bD = O
	bE = hB
d4:
	py = *(*int32)(unsafe.Add(a, uint32(ah+-4+bE)))
	if py != 0 {
		goto d5
	}
	hC = bE + -4
	if hC == 0 {
		goto d3
	}
	bD = bD + -1
	bE = hC
	goto d4
d5:
	if uint32(bD) < uint32(O) {
		goto d6
	}
	bF = O
d7:
	if uint32(int32(uint32(O)>>2)) <= uint32(bD) {
		goto d8
	}
	if bE == 0 {
		goto aO
	}
	hD = bF << 2
	hE = Fn1870(m, ah, hD)
	a = m.M
	if hE != 0 {
		ea = bF
		eb = hE
		ec = bF
		goto W
	}
	Fn27(m, 4, hD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	bF = bD
	goto d7
d8:
	if bE == 0 {
		goto aP
	}
	ea = O
	eb = ah
	ec = bF
	goto W
Z:
	ef = 0
	goto aa
b2:
	if ee == 0 {
		goto Z
	}
	ef = 2
	goto aa
b3:
	hH = ef
	goto b4
dQ:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bG
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dA | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dA | base.I64_extend_i32_u(q+8)
	Fn92(m, 1049228, q+16, eg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bG
	n4 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = n4 | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = n4 | base.I64_extend_i32_u(q+8)
	Fn92(m, 1049228, q+16, eg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dB | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dB | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049228, j+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	n6 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = n6 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = n6 | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049228, j+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	n5 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = n5 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = n5 | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049171, j+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn215(m, b+120, b+240, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	pL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(pL) < 4 {
		el = ei
		goto af
	}
	pM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn1868(m, pM)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 17179869184
	el = ei
	goto af
ad:
	ek = 0
	goto ae
b5:
	if ej == 0 {
		goto ad
	}
	ek = 2
	goto ae
b6:
	hI = ek
	goto b7
ag:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+372))
	er = *(*int32)(unsafe.Add(a, uint32(b)+356))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cC == 0 {
		goto d9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if cD != 0 {
		goto ea
	}
d9:
	p2 = 0
	p3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p3
	tT = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = tT
eb:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if qt != 0 {
		Fn1868(m, cB)
		a = m.M
	}
ec:
	qu = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if qu == 0 {
		goto aQ
	}
	ik = er
ed:
	Fn1868(m, ik)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	il = 1
	qv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(qv) < 4 {
		ey = il
		goto al
	}
	qw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1868(m, qw)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 17179869184
	ey = il
	goto al
ah:
	en = 0
	goto ai
b8:
	if em == 0 {
		goto ah
	}
	en = 2
	goto ai
ca:
	if eq == 1 {
		goto ee
	}
	if ep == 1 {
		pS = *(*int32)(unsafe.Add(a, uint32(eo)))
		pT = *(*int32)(unsafe.Add(a, uint32(a6)+8))
		*(*int32)(unsafe.Add(a, uint32(I)+8)) = pT
		tP = *(*int64)(unsafe.Add(a, uint32(a6)))
		*(*int64)(unsafe.Add(a, uint32(I))) = tP
		Fn209(m, I, pS)
		a = m.M
		pU = *(*int32)(unsafe.Add(a, uint32(I)+8))
		*(*int32)(unsafe.Add(a, uint32(aM)+8)) = pU
		tQ = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(aM))) = tQ
		goto aj
	}
	Fn218(m, aM, eo, ep, cA, eq)
	a = m.M
	goto cb
ee:
	pV = *(*int32)(unsafe.Add(a, uint32(cA)))
	pW = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = pW
	tR = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(I))) = tR
	Fn209(m, I, pV)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = pX
	tS = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = tS
	pY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if pY == 0 {
		goto ak
	}
	hJ = cA
	goto cc
cd:
	hK = en
	goto ce
ea:
	if cD == 1 {
		goto ef
	}
	if cC != 1 {
		goto eg
	}
	cE = *(*int32)(unsafe.Add(a, uint32(er)))
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p4
	tU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = tU
	u = b + 120
	p5 = m.G0
	ai = p5 - 16
	m.G0 = ai
	switch cE {
	case 0:
		goto eh
	case 1:
		goto d
	default:
	}
	if base.I32_popcnt(cE) == 1 {
		goto ei
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bI == 0 {
		goto d
	}
	hL = (bI + -1) & 1073741823
	hM = hL + 1
	hN = 3
	hO = hM & hN
	ce = base.I64_extend_i32_u(cE)
	es = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(hL) < uint32(hN) {
		hV = es
		oc = 0
		goto ej
	}
	aN = es
	hP = hM & 2147483644
	n7 = 0
ek:
	tV = int64(*(*uint32)(unsafe.Add(a, uint32(aN))))
	n8 = tV*ce + n7
	*(*uint32)(unsafe.Add(a, uint32(aN))) = uint32(n8)
	hQ = aN + 4
	tW = int64(*(*uint32)(unsafe.Add(a, uint32(hQ))))
	dC = 32
	n9 = tW*ce + int64(uint64(n8)>>(uint(dC)%64))
	*(*uint32)(unsafe.Add(a, uint32(hQ))) = uint32(n9)
	hR = aN + 8
	tX = int64(*(*uint32)(unsafe.Add(a, uint32(hR))))
	oa = tX*ce + int64(uint64(n9)>>(uint(dC)%64))
	*(*uint32)(unsafe.Add(a, uint32(hR))) = uint32(oa)
	hS = aN + 12
	tY = int64(*(*uint32)(unsafe.Add(a, uint32(hS))))
	ob = tY*ce + int64(uint64(oa)>>(uint(dC)%64))
	*(*uint32)(unsafe.Add(a, uint32(hS))) = uint32(ob)
	gA = int64(uint64(ob) >> (uint(dC) % 64))
	hT = aN + 16
	hU = hP + -4
	if hU != 0 {
		aN = hT
		hP = hU
		n7 = gA
		goto ek
	}
	if hO == 0 {
		gB = gA
		goto el
	}
	hV = hT
	oc = gA
ej:
	cF = hV
	hW = hO
	od = oc
em:
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(cF))))
	oe = tZ*ce + od
	*(*uint32)(unsafe.Add(a, uint32(cF))) = uint32(oe)
	of = int64(uint64(oe) >> 32)
	hX = hW + -1
	if hX != 0 {
		cF = cF + 4
		hW = hX
		od = of
		goto em
	}
	gB = of
el:
	if gB == 0 {
		goto d
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if bI != p6 {
		hY = es
		goto en
	}
	Fn204(m, u)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hY = p7
en:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bI + 1
	*(*int32)(unsafe.Add(a, uint32(hY+bI<<2))) = base.I32_wrap_i64(gB)
d:
	m.G0 = ai + 16
	qe = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qe
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t2
	goto ec
eg:
	eu = b + 144
	cI = cD + cC
	P = cI + 1
	ev = P << 2
	if uint32(cI) <= 536870910 {
		goto eo
	}
	Fn27(m, 0, ev)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	cG = *(*int32)(unsafe.Add(a, uint32(cB)))
	qf = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qf
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t3
	v = b + 120
	qg = m.G0
	aj = qg - 16
	m.G0 = aj
	switch cG {
	case 0:
		goto ep
	case 1:
		goto e
	default:
	}
	if base.I32_popcnt(cG) == 1 {
		goto eq
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bJ == 0 {
		goto e
	}
	hZ = (bJ + -1) & 1073741823
	h0 = hZ + 1
	h1 = 3
	h2 = h0 & h1
	cf = base.I64_extend_i32_u(cG)
	et = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(hZ) < uint32(h1) {
		h9 = et
		ol = 0
		goto er
	}
	aO = et
	h3 = h0 & 2147483644
	og = 0
es:
	t4 = int64(*(*uint32)(unsafe.Add(a, uint32(aO))))
	oh = t4*cf + og
	*(*uint32)(unsafe.Add(a, uint32(aO))) = uint32(oh)
	h4 = aO + 4
	t5 = int64(*(*uint32)(unsafe.Add(a, uint32(h4))))
	dD = 32
	oi = t5*cf + int64(uint64(oh)>>(uint(dD)%64))
	*(*uint32)(unsafe.Add(a, uint32(h4))) = uint32(oi)
	h5 = aO + 8
	t6 = int64(*(*uint32)(unsafe.Add(a, uint32(h5))))
	oj = t6*cf + int64(uint64(oi)>>(uint(dD)%64))
	*(*uint32)(unsafe.Add(a, uint32(h5))) = uint32(oj)
	h6 = aO + 12
	t7 = int64(*(*uint32)(unsafe.Add(a, uint32(h6))))
	ok = t7*cf + int64(uint64(oj)>>(uint(dD)%64))
	*(*uint32)(unsafe.Add(a, uint32(h6))) = uint32(ok)
	gC = int64(uint64(ok) >> (uint(dD) % 64))
	h7 = aO + 16
	h8 = h3 + -4
	if h8 != 0 {
		aO = h7
		h3 = h8
		og = gC
		goto es
	}
	if h2 == 0 {
		gD = gC
		goto et
	}
	h9 = h7
	ol = gC
er:
	cH = h9
	ia = h2
	om = ol
eu:
	t8 = int64(*(*uint32)(unsafe.Add(a, uint32(cH))))
	on = t8*cf + om
	*(*uint32)(unsafe.Add(a, uint32(cH))) = uint32(on)
	oo = int64(uint64(on) >> 32)
	ib = ia + -1
	if ib != 0 {
		cH = cH + 4
		ia = ib
		om = oo
		goto eu
	}
	gD = oo
et:
	if gD == 0 {
		goto e
	}
	qh = *(*int32)(unsafe.Add(a, uint32(v)))
	if bJ != qh {
		ic = et
		goto ev
	}
	Fn204(m, v)
	a = m.M
	qi = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ic = qi
ev:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(ic+bJ<<2))) = base.I32_wrap_i64(gD)
e:
	m.G0 = aj + 16
	qp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qp
	ub = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ub
	qq = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if qq == 0 {
		goto aQ
	}
	ik = cB
	goto ed
eh:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	goto d
ei:
	p8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if p8 == -1 {
		goto ew
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if p9 != 0 {
		goto aR
	}
	qa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = qa
	t0 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = t0
aS:
	qd = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = qd
	t1 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(u))) = t1
	goto d
aR:
	Fn210(m, ai, u, 0, base.I32_ctz(cE))
	a = m.M
	goto aS
ew:
	qb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+8))
	if qc != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai))) = 17179869184
	goto aS
ep:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	goto e
eq:
	qj = *(*int32)(unsafe.Add(a, uint32(v)))
	if qj == -1 {
		goto ex
	}
	qk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if qk != 0 {
		goto aT
	}
	ql = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ql
	t9 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = t9
aU:
	qo = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = qo
	ua = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(v))) = ua
	goto e
aT:
	Fn210(m, aj, v, 0, base.I32_ctz(cG))
	a = m.M
	goto aU
ex:
	qm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+8))
	if qn != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aj))) = 17179869184
	goto aU
eo:
	ak = Fn1869(m, ev, 1)
	a = m.M
	if ak != 0 {
		goto ey
	}
	Fn27(m, 4, ev)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	Fn212(m, ak, P, er, cC, cB, cD)
	a = m.M
	qr = *(*int32)(unsafe.Add(a, uint32(ak+P<<2+-4)))
	if qr == 0 {
		goto ez
	}
	bK = P
	bL = P
	bM = ak
i:
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(eu))) = bL
	goto eb
eA:
	Fn27(m, 4, ii)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	Fn92(m, 1076713, 73, 1076752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	ew = cI << 2
	ex = cI
eC:
	qs = *(*int32)(unsafe.Add(a, uint32(ak+ew)))
	if qs != 0 {
		goto eD
	}
	id = -4
	ie = ew + id
	if ie != id {
		ew = ie
		ex = ex + -1
		goto eC
	}
	az = 0
eE:
	if uint32(int32(uint32(P)>>2)) <= uint32(az) {
		bK = az
		bL = P
		bM = ak
		goto i
	}
	if uint32(P) < uint32(az) {
		goto eB
	}
	if az != 0 {
		goto eF
	}
	Fn1867(m, ak)
	a = m.M
	ih = 0
	bK = ih
	bL = ih
	bM = 4
	goto i
eD:
	ig = ex + 1
	if uint32(ig) <= uint32(P) {
		az = ig
		goto eE
	}
	bK = P
	bL = P
	bM = ak
	goto i
eF:
	ii = az << 2
	ij = Fn1870(m, ak, ii)
	a = m.M
	if ij == 0 {
		goto eA
	}
	bK = az
	bL = az
	bM = ij
	goto i
am:
	Fn215(m, b+120, b+224, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	qA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(qA) < 4 {
		eC = ez
		goto ap
	}
	qB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn1868(m, qB)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 17179869184
	eC = ez
	goto ap
an:
	eB = 0
	goto ao
cf:
	if eA == 0 {
		goto an
	}
	eB = 2
	goto ao
cg:
	im = eB
	goto ch
aV:
	eG = 0
	eH = it
	eI = iu
	eJ = iv
	goto ar
eG:
	it = 0
	iu = 4
	iv = 1
	goto aV
aq:
	Fn210(m, b+104, b+144, 0, 1)
	a = m.M
	goto cj
ci:
	qE = *(*int32)(unsafe.Add(a, uint32(ip)+8))
	if qE == 0 {
		goto eG
	}
	goto aq
ck:
	if uint32(eE) < 4 {
		eG = eE
		eH = 0
		eI = eF
		eJ = eD
		goto ar
	}
	Fn1868(m, eF)
	a = m.M
	it = 0
	iu = 4
	iv = eD
	goto aV
cl:
	is = in
	goto cm
aW:
	eN = 0
	eO = iC
	eP = iD
	eQ = iE
	goto at
eH:
	iC = 0
	iD = 4
	iE = 1
	goto aW
as:
	Fn210(m, b+104, b+144, 0, 1)
	a = m.M
	goto co
cn:
	qG = *(*int32)(unsafe.Add(a, uint32(iy)+8))
	if qG == 0 {
		goto eH
	}
	goto as
cp:
	if uint32(eL) < 4 {
		eN = eL
		eO = 0
		eP = eM
		eQ = eK
		goto at
	}
	Fn1868(m, eM)
	a = m.M
	iC = 0
	iD = 4
	iE = eK
	goto aW
cq:
	iB = iw
	goto cr
au:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+404))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+388))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if cL == 0 {
		goto eI
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if cM != 0 {
		goto eJ
	}
eI:
	qV = 0
	qW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qW
	ul = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ul
eK:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if rm != 0 {
		Fn1868(m, cK)
		a = m.M
	}
eL:
	rn = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if rn == 0 {
		goto aX
	}
	jf = eW
eM:
	Fn1868(m, jf)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jg = 1
	ro = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(ro) < 4 {
		e3 = jg
		goto az
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1868(m, rp)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 17179869184
	e3 = jg
	goto az
av:
	eS = 0
	goto aw
cs:
	if eR == 0 {
		goto av
	}
	eS = 2
	goto aw
cu:
	if eV == 1 {
		goto eN
	}
	if eU == 1 {
		qL = *(*int32)(unsafe.Add(a, uint32(eT)))
		qM = *(*int32)(unsafe.Add(a, uint32(a7)+8))
		*(*int32)(unsafe.Add(a, uint32(J)+8)) = qM
		uh = *(*int64)(unsafe.Add(a, uint32(a7)))
		*(*int64)(unsafe.Add(a, uint32(J))) = uh
		Fn209(m, J, qL)
		a = m.M
		qN = *(*int32)(unsafe.Add(a, uint32(J)+8))
		*(*int32)(unsafe.Add(a, uint32(aP)+8)) = qN
		ui = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(aP))) = ui
		goto ax
	}
	Fn218(m, aP, eT, eU, cJ, eV)
	a = m.M
	goto cv
eN:
	qO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	qP = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = qP
	uj = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(J))) = uj
	Fn209(m, J, qO)
	a = m.M
	qQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = qQ
	uk = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = uk
	qR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if qR == 0 {
		goto ay
	}
	iF = cJ
	goto cw
cx:
	iG = eS
	goto cy
eJ:
	if cM == 1 {
		goto eO
	}
	if cL != 1 {
		goto eP
	}
	cN = *(*int32)(unsafe.Add(a, uint32(eW)))
	qX = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qX
	um = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = um
	w = b + 120
	qY = m.G0
	al = qY - 16
	m.G0 = al
	switch cN {
	case 0:
		goto eQ
	case 1:
		goto f
	default:
	}
	if base.I32_popcnt(cN) == 1 {
		goto eR
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bO == 0 {
		goto f
	}
	iH = (bO + -1) & 1073741823
	iI = iH + 1
	iJ = 3
	iK = iI & iJ
	cg = base.I64_extend_i32_u(cN)
	eX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(iH) < uint32(iJ) {
		iR = eX
		ou = 0
		goto eS
	}
	aQ = eX
	iL = iI & 2147483644
	op = 0
eT:
	un = int64(*(*uint32)(unsafe.Add(a, uint32(aQ))))
	oq = un*cg + op
	*(*uint32)(unsafe.Add(a, uint32(aQ))) = uint32(oq)
	iM = aQ + 4
	uo = int64(*(*uint32)(unsafe.Add(a, uint32(iM))))
	dE = 32
	or = uo*cg + int64(uint64(oq)>>(uint(dE)%64))
	*(*uint32)(unsafe.Add(a, uint32(iM))) = uint32(or)
	iN = aQ + 8
	up = int64(*(*uint32)(unsafe.Add(a, uint32(iN))))
	os = up*cg + int64(uint64(or)>>(uint(dE)%64))
	*(*uint32)(unsafe.Add(a, uint32(iN))) = uint32(os)
	iO = aQ + 12
	uq = int64(*(*uint32)(unsafe.Add(a, uint32(iO))))
	ot = uq*cg + int64(uint64(os)>>(uint(dE)%64))
	*(*uint32)(unsafe.Add(a, uint32(iO))) = uint32(ot)
	gE = int64(uint64(ot) >> (uint(dE) % 64))
	iP = aQ + 16
	iQ = iL + -4
	if iQ != 0 {
		aQ = iP
		iL = iQ
		op = gE
		goto eT
	}
	if iK == 0 {
		gF = gE
		goto eU
	}
	iR = iP
	ou = gE
eS:
	cO = iR
	iS = iK
	ov = ou
eV:
	ur = int64(*(*uint32)(unsafe.Add(a, uint32(cO))))
	ow = ur*cg + ov
	*(*uint32)(unsafe.Add(a, uint32(cO))) = uint32(ow)
	ox = int64(uint64(ow) >> 32)
	iT = iS + -1
	if iT != 0 {
		cO = cO + 4
		iS = iT
		ov = ox
		goto eV
	}
	gF = ox
eU:
	if gF == 0 {
		goto f
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if bO != qZ {
		iU = eX
		goto eW
	}
	Fn204(m, w)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iU = q0
eW:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bO + 1
	*(*int32)(unsafe.Add(a, uint32(iU+bO<<2))) = base.I32_wrap_i64(gF)
f:
	m.G0 = al + 16
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q7
	uu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = uu
	goto eL
eP:
	eZ = b + 144
	cR = cM + cL
	Q = cR + 1
	e0 = Q << 2
	if uint32(cR) <= 536870910 {
		goto eX
	}
	Fn27(m, 0, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	cP = *(*int32)(unsafe.Add(a, uint32(cK)))
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q8
	uv = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uv
	x = b + 120
	q9 = m.G0
	am = q9 - 16
	m.G0 = am
	switch cP {
	case 0:
		goto eY
	case 1:
		goto g
	default:
	}
	if base.I32_popcnt(cP) == 1 {
		goto eZ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bP == 0 {
		goto g
	}
	iV = (bP + -1) & 1073741823
	iW = iV + 1
	iX = 3
	iY = iW & iX
	ch = base.I64_extend_i32_u(cP)
	eY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(iV) < uint32(iX) {
		i5 = eY
		oD = 0
		goto e0
	}
	aR = eY
	iZ = iW & 2147483644
	oy = 0
e1:
	uw = int64(*(*uint32)(unsafe.Add(a, uint32(aR))))
	oz = uw*ch + oy
	*(*uint32)(unsafe.Add(a, uint32(aR))) = uint32(oz)
	i0 = aR + 4
	ux = int64(*(*uint32)(unsafe.Add(a, uint32(i0))))
	dF = 32
	oA = ux*ch + int64(uint64(oz)>>(uint(dF)%64))
	*(*uint32)(unsafe.Add(a, uint32(i0))) = uint32(oA)
	i1 = aR + 8
	uy = int64(*(*uint32)(unsafe.Add(a, uint32(i1))))
	oB = uy*ch + int64(uint64(oA)>>(uint(dF)%64))
	*(*uint32)(unsafe.Add(a, uint32(i1))) = uint32(oB)
	i2 = aR + 12
	uz = int64(*(*uint32)(unsafe.Add(a, uint32(i2))))
	oC = uz*ch + int64(uint64(oB)>>(uint(dF)%64))
	*(*uint32)(unsafe.Add(a, uint32(i2))) = uint32(oC)
	gG = int64(uint64(oC) >> (uint(dF) % 64))
	i3 = aR + 16
	i4 = iZ + -4
	if i4 != 0 {
		aR = i3
		iZ = i4
		oy = gG
		goto e1
	}
	if iY == 0 {
		gH = gG
		goto e2
	}
	i5 = i3
	oD = gG
e0:
	cQ = i5
	i6 = iY
	oE = oD
e3:
	uA = int64(*(*uint32)(unsafe.Add(a, uint32(cQ))))
	oF = uA*ch + oE
	*(*uint32)(unsafe.Add(a, uint32(cQ))) = uint32(oF)
	oG = int64(uint64(oF) >> 32)
	i7 = i6 + -1
	if i7 != 0 {
		cQ = cQ + 4
		i6 = i7
		oE = oG
		goto e3
	}
	gH = oG
e2:
	if gH == 0 {
		goto g
	}
	ra = *(*int32)(unsafe.Add(a, uint32(x)))
	if bP != ra {
		i8 = eY
		goto e4
	}
	Fn204(m, x)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i8 = rb
e4:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bP + 1
	*(*int32)(unsafe.Add(a, uint32(i8+bP<<2))) = base.I32_wrap_i64(gH)
g:
	m.G0 = am + 16
	ri = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ri
	uD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = uD
	rj = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if rj == 0 {
		goto aX
	}
	jf = cK
	goto eM
eQ:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	goto f
eR:
	q1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if q1 == -1 {
		goto e5
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if q2 != 0 {
		goto aY
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = q3
	us = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(al))) = us
aZ:
	q6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q6
	ut = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ut
	goto f
aY:
	Fn210(m, al, w, 0, base.I32_ctz(cN))
	a = m.M
	goto aZ
e5:
	q4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+8))
	if q5 != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 17179869184
	goto aZ
eY:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	goto g
eZ:
	rc = *(*int32)(unsafe.Add(a, uint32(x)))
	if rc == -1 {
		goto e6
	}
	rd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if rd != 0 {
		goto a0
	}
	re = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = re
	uB = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(am))) = uB
a1:
	rh = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = rh
	uC = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(x))) = uC
	goto g
a0:
	Fn210(m, am, x, 0, base.I32_ctz(cP))
	a = m.M
	goto a1
e6:
	rf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+8))
	if rg != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = 17179869184
	goto a1
eX:
	an = Fn1869(m, e0, 1)
	a = m.M
	if an != 0 {
		goto e7
	}
	Fn27(m, 4, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	Fn212(m, an, Q, eW, cL, cK, cM)
	a = m.M
	rk = *(*int32)(unsafe.Add(a, uint32(an+Q<<2+-4)))
	if rk == 0 {
		goto e8
	}
	bQ = Q
	bR = Q
	bS = an
j:
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bR
	goto eK
e9:
	Fn27(m, 4, jd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	Fn92(m, 1076713, 73, 1076752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	e1 = cR << 2
	e2 = cR
fb:
	rl = *(*int32)(unsafe.Add(a, uint32(an+e1)))
	if rl != 0 {
		goto fc
	}
	i9 = -4
	ja = e1 + i9
	if ja != i9 {
		e1 = ja
		e2 = e2 + -1
		goto fb
	}
	aA = 0
fd:
	if uint32(int32(uint32(Q)>>2)) <= uint32(aA) {
		bQ = aA
		bR = Q
		bS = an
		goto j
	}
	if uint32(Q) < uint32(aA) {
		goto fa
	}
	if aA != 0 {
		goto fe
	}
	Fn1867(m, an)
	a = m.M
	jc = 0
	bQ = jc
	bR = jc
	bS = 4
	goto j
fc:
	jb = e2 + 1
	if uint32(jb) <= uint32(Q) {
		aA = jb
		goto fd
	}
	bQ = Q
	bR = Q
	bS = an
	goto j
fe:
	jd = aA << 2
	je = Fn1870(m, an, jd)
	a = m.M
	if je == 0 {
		goto e9
	}
	bQ = aA
	bR = aA
	bS = je
	goto j
cz:
	if uint32(e6) < 4 {
		e7 = e6
		e8 = e5
		e9 = 0
		fa = e4
		goto aA
	}
	Fn1868(m, e5)
	a = m.M
	jl = 0
	e7 = jl
	e8 = 4
	e9 = jl
	fa = e4
	goto aA
cA:
	jk = ji
	goto cB
cC:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch a9 {
	default:
	case 1:
		goto ff
	case 2:
		goto fg
	}
	if cS == 0 {
		goto a2
	}
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn223(m, b+144, b+104, b+88)
	a = m.M
	uF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uF
	jr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jr
	if jr != 0 {
		goto fi
	}
	js = 1
fj:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(js)
	goto h
fk:
	Fn34(m, 4, cU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cU = cT << 2
	cV = Fn1865(m, cU)
	a = m.M
	if cV == 0 {
		goto fk
	}
	if cU == 0 {
		fb = cV
		goto aB
	}
	base.MemoryCopy(m, cV, rr, cU)
	fb = cV
	goto aB
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	jC = b + 69
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(jC))))
	*(*uint16)(unsafe.Add(a, uint32(b)+133)) = uint16(rA)
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(rB)
	rC = 2 - cS
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(rC)
	goto h
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	fj = 1
	Fn225(m, b+144, b+88, b+120)
	a = m.M
	if a9 == fj {
		goto fm
	}
	rw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if rw != 0 {
		goto fn
	}
	jB = 1
fo:
	fk = jB
a3:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(fk)
	uI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uI
	rz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = rz
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fi
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(fg)
	goto h
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	Fn224(m, b+120, b+88)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if jz != 0 {
		goto fp
	}
	jA = 1
fq:
	ru = *(*int32)(unsafe.Add(a, uint32(b)+124))
	rv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ff = ru
	fg = jA
	fh = jz
	fi = rv
	goto u
fr:
	jy = 0
	goto a4
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	Fn224(m, b+120, b+88)
	a = m.M
	jt = 4
	ju = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jv = 1
	jw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(jt) <= uint32(jw) {
		goto ft
	}
	ff = ju
	fg = jv
	fh = 0
	fi = jw
	goto u
v:
	rt = 0
	uG = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = uG
	uH = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uH
	goto cE
fu:
	switch a9 {
	default:
		jy = 2
		goto a4
	case 1:
		goto fs
	case 2:
		goto fr
	}
a2:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fc == T {
		goto fv
	}
	jq = base.B2i32(uint32(T) < uint32(fc)) - base.B2i32(uint32(fc) < uint32(T))
fw:
	switch jq & 255 {
	case 0:
		goto v
	case 1:
		goto fl
	default:
		goto fu
	}
fg:
	if cS == 0 {
		goto fh
	}
	goto a2
fv:
	if T == 0 {
		goto v
	}
	jo = -4
	rs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cW = T << 2
fx:
	fd = *(*int32)(unsafe.Add(a, uint32(rs+jo+cW)))
	fe = *(*int32)(unsafe.Add(a, uint32(aS+jo+cW)))
	if fd != fe {
		goto fy
	}
	jp = cW + -4
	if jp == 0 {
		goto v
	}
	cW = jp
	goto fx
fy:
	jq = base.B2i32(uint32(fe) < uint32(fd)) - base.B2i32(uint32(fd) < uint32(fe))
	goto fw
fi:
	js = a9
	goto fj
ft:
	Fn1868(m, ju)
	a = m.M
	jx = 0
	ff = jt
	fg = jv
	fh = jx
	fi = jx
	goto u
fp:
	jA = jy
	goto fq
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	rx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(rx) < 4 {
		fk = fj
		goto a3
	}
	ry = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1868(m, ry)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 17179869184
	fk = fj
	goto a3
fn:
	jB = a9
	goto fo
cF:
	Fn210(m, b+104, b+120, 0, 1)
	a = m.M
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	rF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(rF) < 4 {
		fm = fl
		goto aC
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn1868(m, rG)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 17179869184
	fm = fl
	goto aC
cI:
	jE = jD
	goto cJ
cK:
	switch bU {
	default:
	case 1:
		goto fz
	case 2:
		goto fA
	}
	if aT != 0 {
		goto a5
	}
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn223(m, b+144, b+104, b+120)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if jG != 0 {
		goto fC
	}
	jH = 1
fD:
	jQ = jG
	jR = jH
fE:
	rP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bb = jQ
	bc = rQ
	bd = rP
	be = jR
	goto c
k:
	if bT != 0 {
		Fn1868(m, ba)
		a = m.M
	}
	bb = bV
	bc = bV
	bd = c2
	be = c1
	goto c
a5:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ao == fn {
		goto fF
	}
	jK = base.B2i32(uint32(fn) < uint32(ao)) - base.B2i32(uint32(ao) < uint32(fn))
fG:
	switch jK & 255 {
	case 0:
		goto w
	case 1:
		goto fH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn225(m, b+144, b+120, b+104)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if jL != 0 {
		goto fI
	}
	jM = 1
fJ:
	jQ = jL
	jR = jM
	goto fE
fK:
	Fn34(m, 4, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	if aT != 0 {
		goto fB
	}
	goto a5
fz:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cX == 0 {
		bV = 0
		c1 = aT
		c2 = 4
		goto k
	}
	rN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cY = cX << 2
	cZ = Fn1865(m, cY)
	a = m.M
	if cZ == 0 {
		goto fK
	}
	if cY == 0 {
		bV = cX
		c1 = aT
		c2 = cZ
		goto k
	}
	base.MemoryCopy(m, cZ, rN, cY)
	bV = cX
	c1 = aT
	c2 = cZ
	goto k
fC:
	jH = bU
	goto fD
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	Fn224(m, b+144, b+120)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bU == 1 {
		goto fL
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if jN != 0 {
		goto fM
	}
	jO = 1
fN:
	bb = jN
	bc = fs
	bd = fr
	be = jO
	goto c
w:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+146)) = uint8(fq)
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(fq)
	bV = fq
	c1 = 1
	c2 = 4
	goto k
fF:
	if ao == 0 {
		goto w
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jI = -4
	c0 = ao << 2
fO:
	fo = *(*int32)(unsafe.Add(a, uint32(ba+jI+c0)))
	fp = *(*int32)(unsafe.Add(a, uint32(rO+jI+c0)))
	if fo != fp {
		goto fP
	}
	jJ = c0 + -4
	if jJ == 0 {
		goto w
	}
	c0 = jJ
	goto fO
fP:
	jK = base.B2i32(uint32(fp) < uint32(fo)) - base.B2i32(uint32(fo) < uint32(fp))
	goto fG
fI:
	jM = aT
	goto fJ
fL:
	if 4 <= uint32(fs) {
		goto fQ
	}
	bb = 0
	bc = fs
	bd = fr
	be = 1
	goto c
fM:
	jO = bU
	goto fN
fQ:
	Fn1868(m, fr)
	a = m.M
	jP = 0
	bb = jP
	bc = jP
	bd = 4
	be = 1
	goto c
fR:
	sb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if sb != 0 {
		sc = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn1868(m, sc)
		a = m.M
	}
	sd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if sd != 0 {
		se = *(*int32)(unsafe.Add(a, uint32(b)+76))
		Fn1868(m, se)
		a = m.M
	}
	sf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if sf != 0 {
		sg = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, sg)
		a = m.M
	}
	sh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if sh != 0 {
		si = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, si)
		a = m.M
	}
	sj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if sj == 0 {
		goto a
	}
	sk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1868(m, sk)
	a = m.M
	goto a
fS:
	r9 = m.G0
	aC = r9 - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 1076704
	sa = 1
	*(*uint16)(unsafe.Add(a, uint32(aC)+28)) = uint16(sa)
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 1077516
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = aC + 12
	Fn1631(m, aC+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	db = 1076996
	r8 = m.G0
	l = r8 - 32
	m.G0 = l
	if uint32(c) < uint32(aV) {
		goto fU
	}
	if uint32(c) < uint32(c) {
		goto fV
	}
	dH = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aV) <= uint32(c) {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dH | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dH | base.I64_extend_i32_u(l+8)
	Fn92(m, 1048753, l+16, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if b+120 == c4 {
		goto fR
	}
	jV = c4
	ft = ft + -4
	goto cL
cM:
	aV = jY * d
	if uint32(c) < uint32(aV) {
		goto fT
	}
	aW = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	ku = c - aV
	if uint32(ku) < uint32(aW) {
		goto fS
	}
	if aW == 0 {
		goto b
	}
	kv = D + aV<<2
	kw = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	kx = 0
	if aW == 1 {
		kL = kx
		kM = kx
		goto fX
	}
	ky = 0
	bZ = D + c3
	kz = ky
	kA = ky
	c9 = kw
fY:
	kB = *(*int32)(unsafe.Add(a, uint32(c9)))
	r5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fA = kB + r5
	kC = fA + kz
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kC
	kD = 4
	kE = bZ + kD
	kF = *(*int32)(unsafe.Add(a, uint32(c9+kD)))
	r6 = *(*int32)(unsafe.Add(a, uint32(kE)))
	fB = kF + r6
	kG = 1
	kH = fB + (base.B2i32(uint32(fA) < uint32(kB))|base.B2i32(uint32(kC) < uint32(fA)))&kG
	*(*int32)(unsafe.Add(a, uint32(kE))) = kH
	kI = base.B2i32(uint32(fB) < uint32(kF)) | base.B2i32(uint32(kH) < uint32(fB))
	kJ = kI & kG
	kK = 8
	fC = kA + 2
	if aW&-2 != fC {
		bZ = bZ + kK
		kz = kJ
		kA = fC
		c9 = c9 + kK
		goto fY
	}
	if aW&1 == 0 {
		kR = kI
		goto fZ
	}
	kL = kJ
	kM = fC
fX:
	kN = kM << 2
	kO = kv + kN
	kP = *(*int32)(unsafe.Add(a, uint32(kw+kN)))
	r7 = *(*int32)(unsafe.Add(a, uint32(kO)))
	fD = kP + r7
	kQ = fD + kL
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ
	kR = base.B2i32(uint32(fD) < uint32(kP)) | base.B2i32(uint32(kQ) < uint32(fD))
fZ:
	if kR == 0 {
		goto b
	}
	if aW == ku {
		goto b
	}
	kS = aW << 2
	da = kv + kS
	fE = jU + -4 - c3 - kS
f0:
	kT = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = kT + 1
	if kT != -1 {
		goto b
	}
	if fE != 0 {
		da = da + 4
		fE = fE + -4
		goto f0
	}
	goto b
cN:
	c8 = 1076980
	r4 = m.G0
	k = r4 - 32
	m.G0 = k
	if uint32(c) < uint32(aU) {
		goto f1
	}
	if uint32(c) < uint32(c) {
		goto f2
	}
	dG = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aU) <= uint32(c) {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dG | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dG | base.I64_extend_i32_u(k+8)
	Fn92(m, 1048753, k+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	bX = c5
	goto cP
s:
	r2 = m.G0
	aB = r2 - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = 1076812
	r3 = 1
	*(*uint16)(unsafe.Add(a, uint32(aB)+28)) = uint16(r3)
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = 1076864
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = aB + 12
	Fn1631(m, aB+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if uint32(R) <= uint32(c5) {
		goto b
	}
	if uint32(R) < uint32(bf) {
		goto f4
	}
	kr = bf
f5:
	fz = fu + jZ
	ks = R<<2 - kr<<2
f6:
	r1 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if r1 != 0 {
		goto s
	}
	kt = ks + -4
	if kt == 0 {
		goto b
	}
	fz = fz + 4
	ks = kt
	goto f6
cR:
	j2 = R
	goto cS
cV:
	km = R
	goto cW
f4:
	kr = R
	goto f5
f3:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dG | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dG | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049228, k+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	oI = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = oI | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = oI | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049228, k+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	oH = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = oH | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = oH | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049171, k+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dH | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dH | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049228, l+16, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	oK = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = oK | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = oK | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049228, l+16, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fU:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	oJ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = oJ | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = oJ | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049171, l+16, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fO
	V = U
	b3 = fO
	goto q
f7:
	st = m.G0
	aE = st - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 1076713
	su = 1
	*(*uint16)(unsafe.Add(a, uint32(aE)+28)) = uint16(su)
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = aE + 12
	Fn1631(m, aE+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn34(m, 4, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	sr = m.G0
	aD = sr - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 1076704
	ss = 1
	*(*uint16)(unsafe.Add(a, uint32(aD)+28)) = uint16(ss)
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = 1077060
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = aD + 12
	Fn1631(m, aD+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	oL = base.I64_extend_i32_u(aX) * base.I64_extend_i32_u(fH)
	kU = base.I32_wrap_i64(oL)
	if uint32(fH|aX) < 65536 {
		b0 = kU
		goto I
	}
	if base.I32_wrap_i64(int64(uint64(oL)>>32)) != 0 {
		goto f8
	}
	kV = kU
f9:
	b0 = kV
	goto I
f8:
	kV = -1
	goto f9
bE:
	fI = 0
	if k0 == fI {
		U = fI
		goto x
	}
	if uint32(C) < uint32(E) {
		goto ga
	}
	k1 = E
gb:
	if uint32(E) < uint32(C) {
		goto gc
	}
	k2 = E
gd:
	fJ = bg
	fK = (k1+k2)<<2 - s<<3
ge:
	sn = *(*int32)(unsafe.Add(a, uint32(z+fK)))
	if sn != 0 {
		goto gf
	}
	k3 = -4
	k4 = fK + k3
	if k4 == k3 {
		U = fI
		goto x
	}
	fJ = fJ + -1
	fK = k4
	goto ge
x:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	if uint32(int32(uint32(y)>>2)) <= uint32(U) {
		V = U
		b3 = z
		goto q
	}
	if uint32(y) < uint32(U) {
		goto f7
	}
	if U != 0 {
		goto gg
	}
	Fn1868(m, z)
	a = m.M
	fO = 4
	goto a6
ga:
	k1 = C
	goto gb
gc:
	k2 = C
	goto gd
gf:
	k5 = fJ + 1
	if uint32(k5) <= uint32(y) {
		U = k5
		goto x
	}
	V = y
	b3 = z
	goto q
gg:
	bh = U << 2
	so = m.G0
	b1 = so - 16
	m.G0 = b1
	if 4 <= uint32(bh) {
		goto gh
	}
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = fL
	sp = Fn1872(m, b1+12, 4, bh)
	a = m.M
	if sp != 0 {
		b2 = fL
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if fM == 0 {
		b2 = fL
		goto y
	}
	if uint32(aX) < uint32(bh) {
		goto gi
	}
	fN = bh
gj:
	if fN == 0 {
		goto gk
	}
	base.MemoryCopy(m, fM, z, fN)
gk:
	Fn1867(m, z)
	a = m.M
	b2 = fM
y:
	m.G0 = b1 + 16
	if b2 != 0 {
		fO = b2
		goto a6
	}
	Fn34(m, 4, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	sq = Fn1870(m, z, bh)
	a = m.M
	b2 = sq
	goto y
gi:
	fN = aX
	goto gj
bF:
	W = c - s
	if uint32(W) < uint32(V) {
		goto gl
	}
	X = D + s<<2
	if V == 0 {
		goto l
	}
	k6 = 0
	if V == 1 {
		lk = k6
		ll = k6
		goto gm
	}
	k7 = 0
	dd = b3
	b4 = X
	k8 = k7
	k9 = k7
gn:
	la = *(*int32)(unsafe.Add(a, uint32(dd)))
	sw = *(*int32)(unsafe.Add(a, uint32(b4)))
	fP = la + sw
	lb = fP + k8
	*(*int32)(unsafe.Add(a, uint32(b4))) = lb
	lc = 4
	ld = b4 + lc
	le = *(*int32)(unsafe.Add(a, uint32(dd+lc)))
	sx = *(*int32)(unsafe.Add(a, uint32(ld)))
	fQ = le + sx
	lf = 1
	lg = fQ + (base.B2i32(uint32(fP) < uint32(la))|base.B2i32(uint32(lb) < uint32(fP)))&lf
	*(*int32)(unsafe.Add(a, uint32(ld))) = lg
	lh = base.B2i32(uint32(fQ) < uint32(le)) | base.B2i32(uint32(lg) < uint32(fQ))
	li = lh & lf
	lj = 8
	fR = k9 + 2
	if V&-2 != fR {
		dd = dd + lj
		b4 = b4 + lj
		k8 = li
		k9 = fR
		goto gn
	}
	if V&1 == 0 {
		lq = lh
		goto gp
	}
	lk = li
	ll = fR
gm:
	lm = ll << 2
	ln = X + lm
	lo = *(*int32)(unsafe.Add(a, uint32(b3+lm)))
	sy = *(*int32)(unsafe.Add(a, uint32(ln)))
	fS = lo + sy
	lp = fS + lk
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp
	lq = base.B2i32(uint32(fS) < uint32(lo)) | base.B2i32(uint32(lp) < uint32(fS))
gp:
	if lq == 0 {
		goto l
	}
	if V == W {
		goto l
	}
	fT = 2
	lr = V << (uint(fT) % 32)
	de = X + lr
	fU = c<<(uint(fT)%32) - lr - s<<(uint(fT)%32) + -4
gq:
	ls = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ls + 1
	if ls != -1 {
		goto l
	}
	if fU != 0 {
		de = de + 4
		fU = fU + -4
		goto gq
	}
l:
	aY = r & 510
	if uint32(c) < uint32(aY) {
		goto gr
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	lt = c - aY
	if uint32(lt) < uint32(aZ) {
		goto gs
	}
	if aZ == 0 {
		goto m
	}
	fV = D + aY<<2
	lu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lv = 0
	if aZ == 1 {
		lJ = lv
		lK = lv
		goto gt
	}
	lw = 0
	df = lu
	b5 = fV
	lx = lw
	ly = lw
gu:
	lz = *(*int32)(unsafe.Add(a, uint32(df)))
	sz = *(*int32)(unsafe.Add(a, uint32(b5)))
	fW = lz + sz
	lA = fW + lx
	*(*int32)(unsafe.Add(a, uint32(b5))) = lA
	lB = 4
	lC = b5 + lB
	lD = *(*int32)(unsafe.Add(a, uint32(df+lB)))
	sA = *(*int32)(unsafe.Add(a, uint32(lC)))
	fX = lD + sA
	lE = 1
	lF = fX + (base.B2i32(uint32(fW) < uint32(lz))|base.B2i32(uint32(lA) < uint32(fW)))&lE
	*(*int32)(unsafe.Add(a, uint32(lC))) = lF
	lG = base.B2i32(uint32(fX) < uint32(lD)) | base.B2i32(uint32(lF) < uint32(fX))
	lH = lG & lE
	lI = 8
	fY = ly + 2
	if aZ&-2 != fY {
		df = df + lI
		b5 = b5 + lI
		lx = lH
		ly = fY
		goto gu
	}
	if aZ&1 == 0 {
		lP = lG
		goto gv
	}
	lJ = lH
	lK = fY
gt:
	lL = lK << 2
	lM = fV + lL
	lN = *(*int32)(unsafe.Add(a, uint32(lu+lL)))
	sB = *(*int32)(unsafe.Add(a, uint32(lM)))
	fZ = lN + sB
	lO = fZ + lJ
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO
	lP = base.B2i32(uint32(fZ) < uint32(lN)) | base.B2i32(uint32(lO) < uint32(fZ))
gv:
	if lP == 0 {
		goto m
	}
	if aZ == lt {
		goto m
	}
	lQ = 2
	lR = aZ << (uint(lQ) % 32)
	f0 = c<<(uint(lQ)%32) - lR - s&255<<3 + -4
	dg = fV + lR
gw:
	lS = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = lS + 1
	if lS != -1 {
		goto m
	}
	if f0 != 0 {
		f0 = f0 + -4
		dg = dg + 4
		goto gw
	}
m:
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lT
	sC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(bg) < uint32(sC) {
		bi = lT
		goto a7
	}
	dh = b + 144
	sD = m.G0
	a0 = sD - 16
	m.G0 = a0
	f1 = bg + 1
	if uint32(y) <= uint32(f1) {
		goto gx
	}
	lU = 0
	Fn27(m, lU, lU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dI | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dI | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049228, n+16, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	oN = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = oN | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = oN | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049228, n+16, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	oM = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = oM | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = oM | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049171, n+16, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(int32(uint32(dk)>>2)) <= uint32(F) {
		dl = S
		goto a8
	}
	if uint32(dk) < uint32(F) {
		goto gy
	}
	if dk == 0 {
		dl = S
		goto a8
	}
	if F != 0 {
		goto gz
	}
	Fn1868(m, S)
	a = m.M
	f9 = 4
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f9
	dl = f9
a8:
	if uint32(c) < uint32(F) {
		goto gB
	}
	if F == 0 {
		goto n
	}
	mh = 0
	if F == 1 {
		mv = mh
		mw = mh
		goto gC
	}
	mi = 0
	mj = mi
	mk = mi
	b8 = D
	dm = dl
gD:
	ml = *(*int32)(unsafe.Add(a, uint32(dm)))
	sW = *(*int32)(unsafe.Add(a, uint32(b8)))
	ga = ml + sW
	mm = ga + mj
	*(*int32)(unsafe.Add(a, uint32(b8))) = mm
	mn = 4
	mo = b8 + mn
	mp = *(*int32)(unsafe.Add(a, uint32(dm+mn)))
	sX = *(*int32)(unsafe.Add(a, uint32(mo)))
	gb = mp + sX
	mq = 1
	mr = gb + (base.B2i32(uint32(ga) < uint32(ml))|base.B2i32(uint32(mm) < uint32(ga)))&mq
	*(*int32)(unsafe.Add(a, uint32(mo))) = mr
	ms = base.B2i32(uint32(gb) < uint32(mp)) | base.B2i32(uint32(mr) < uint32(gb))
	mt = ms & mq
	mu = 8
	gc = mk + 2
	if F&536870910 != gc {
		mj = mt
		mk = gc
		b8 = b8 + mu
		dm = dm + mu
		goto gD
	}
	if F&1 == 0 {
		mB = ms
		goto gE
	}
	mv = mt
	mw = gc
gC:
	mx = mw << 2
	my = D + mx
	mz = *(*int32)(unsafe.Add(a, uint32(dl+mx)))
	sY = *(*int32)(unsafe.Add(a, uint32(my)))
	gd = mz + sY
	mA = gd + mv
	*(*int32)(unsafe.Add(a, uint32(my))) = mA
	mB = base.B2i32(uint32(gd) < uint32(mz)) | base.B2i32(uint32(mA) < uint32(gd))
gE:
	if mB == 0 {
		goto n
	}
	if F == c {
		goto n
	}
	mC = 2
	mD = F << (uint(mC) % 32)
	dn = D + mD
	ge = c<<(uint(mC)%32) - mD + -4
gF:
	mE = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = mE + 1
	if mE != -1 {
		goto n
	}
	if ge != 0 {
		dn = dn + 4
		ge = ge + -4
		goto gF
	}
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(W) < uint32(a2) {
		goto gG
	}
	if a2 == 0 {
		goto o
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mG = 0
	if a2 == 1 {
		mU = mG
		mV = mG
		goto gH
	}
	mH = 0
	b9 = X
	mI = mH
	mJ = mH
	do = mF
gI:
	mK = *(*int32)(unsafe.Add(a, uint32(do)))
	sZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	gf = mK + sZ
	mL = gf + mI
	*(*int32)(unsafe.Add(a, uint32(b9))) = mL
	mM = 4
	mN = b9 + mM
	mO = *(*int32)(unsafe.Add(a, uint32(do+mM)))
	s0 = *(*int32)(unsafe.Add(a, uint32(mN)))
	gg = mO + s0
	mP = 1
	mQ = gg + (base.B2i32(uint32(gf) < uint32(mK))|base.B2i32(uint32(mL) < uint32(gf)))&mP
	*(*int32)(unsafe.Add(a, uint32(mN))) = mQ
	mR = base.B2i32(uint32(gg) < uint32(mO)) | base.B2i32(uint32(mQ) < uint32(gg))
	mS = mR & mP
	mT = 8
	gh = mJ + 2
	if a2&-2 != gh {
		b9 = b9 + mT
		mI = mS
		mJ = gh
		do = do + mT
		goto gI
	}
	if a2&1 == 0 {
		m0 = mR
		goto gJ
	}
	mU = mS
	mV = gh
gH:
	mW = mV << 2
	mX = X + mW
	mY = *(*int32)(unsafe.Add(a, uint32(mF+mW)))
	s1 = *(*int32)(unsafe.Add(a, uint32(mX)))
	gi = mY + s1
	mZ = gi + mU
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ
	m0 = base.B2i32(uint32(gi) < uint32(mY)) | base.B2i32(uint32(mZ) < uint32(gi))
gJ:
	if m0 == 0 {
		goto o
	}
	if a2 == W {
		goto o
	}
	gj = 2
	m1 = a2 << (uint(gj) % 32)
	dp = X + m1
	gk = c<<(uint(gj)%32) - m1 - s<<(uint(gj)%32) + -4
gK:
	m2 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = m2 + 1
	if m2 != -1 {
		goto o
	}
	if gk != 0 {
		dp = dp + 4
		gk = gk + -4
		goto gK
	}
o:
	m3 = b + 120
	Fn226(m, m3, kY, fF, K, s)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	Fn226(m, m3, kZ, fG, L, s)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gm == 1 {
		goto A
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	switch s4 {
	default:
	case 1:
		goto A
	case 2:
		goto gL
	}
	if gm == 0 {
		goto a9
	}
gM:
	Fn212(m, X, W, gl, m4, gn, m5)
	a = m.M
A:
	if s3 != 0 {
		Fn1868(m, gn)
		a = m.M
	}
	if s2 != 0 {
		Fn1868(m, gl)
		a = m.M
	}
	tg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if tg == 0 {
		goto a
	}
	th = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1868(m, th)
	a = m.M
	goto a
gr:
	dj = 1077076
	sQ = m.G0
	o = sQ - 32
	m.G0 = o
	if uint32(c) < uint32(aY) {
		goto gN
	}
	if uint32(c) < uint32(c) {
		goto gO
	}
	dJ = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aY) <= uint32(c) {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dJ | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dJ | base.I64_extend_i32_u(o+8)
	Fn92(m, 1048753, o+16, dj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	sO = m.G0
	aG = sO - 32
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 1076704
	sP = 1
	*(*uint16)(unsafe.Add(a, uint32(aG)+28)) = uint16(sP)
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = 1077516
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = aG + 12
	Fn1631(m, aG+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	sM = m.G0
	aF = sM - 32
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = 1076704
	sN = 1
	*(*uint16)(unsafe.Add(a, uint32(aF)+28)) = uint16(sN)
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = 1077516
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = aF + 12
	Fn1631(m, aF+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lY = S + bi<<2
	if bg != 0 {
		goto gQ
	}
	l6 = lY
	l7 = bi
gR:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8
	a1 = l7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	Fn212(m, S, a1, K, s, L, s)
	a = m.M
	l9 = a1 << 2
	sK = *(*int32)(unsafe.Add(a, uint32(S+l9+-4)))
	if sK != 0 {
		F = a1
		goto z
	}
	if l9 == 0 {
		di = l8
		goto ba
	}
	if uint32(C) < uint32(E) {
		goto gS
	}
	ma = E
gT:
	if uint32(E) < uint32(C) {
		goto gU
	}
	mb = E
gV:
	f4 = (bi+ma+mb)<<2 - s<<3
	f5 = 0 - a1&1073741823
gW:
	sL = *(*int32)(unsafe.Add(a, uint32(S+f4)))
	if sL != 0 {
		goto gX
	}
	mc = -4
	md = f4 + mc
	if md != mc {
		f4 = md
		f5 = f5 + 1
		goto gW
	}
	di = 0
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = di
	F = di
	goto z
gY:
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bi = sJ
	goto a7
gx:
	lV = *(*int32)(unsafe.Add(a, uint32(dh)))
	sE = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	lW = lV << 1
	if uint32(f1) < uint32(lW) {
		goto gZ
	}
	f2 = f1
g0:
	lX = 4
	if uint32(lX) < uint32(f2) {
		goto g1
	}
	f3 = lX
g2:
	Fn202(m, a0+4, lV, sE, f3)
	a = m.M
	sF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if sF != 1 {
		goto g3
	}
	sG = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn27(m, sG, sH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gZ:
	f2 = lW
	goto g0
g1:
	f3 = f2
	goto g2
g3:
	sI = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(dh))) = f3
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = sI
	m.G0 = a0 + 16
	goto gY
gQ:
	lZ = aX + -4
	if lZ == 0 {
		goto g4
	}
	base.MemoryFill(m, lY, int32(0), lZ)
g4:
	l6 = S + (bi+y)<<2 + -4
	l7 = bi + bg
	goto gR
gS:
	ma = C
	goto gT
gU:
	mb = C
	goto gV
gX:
	me = 0 - f5
	if uint32(a1) < uint32(me) {
		F = a1
		goto z
	}
	di = me
	goto ba
gP:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dJ | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dJ | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049228, o+16, dj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	oP = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = oP | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = oP | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049228, o+16, dj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gN:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	oO = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = oO | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = oO | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049171, o+16, dj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	sU = m.G0
	aH = sU - 32
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 1076713
	sV = 1
	*(*uint16)(unsafe.Add(a, uint32(aH)+28)) = uint16(sV)
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = aH + 12
	Fn1631(m, aH+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	mf = 2
	mg = dk << (uint(mf) % 32)
	bj = F << (uint(mf) % 32)
	sR = m.G0
	b6 = sR - 16
	m.G0 = b6
	if 4 <= uint32(bj) {
		goto g5
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = f6
	sS = Fn1872(m, b6+12, 4, bj)
	a = m.M
	if sS != 0 {
		b7 = f6
		goto B
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if f7 == 0 {
		b7 = f6
		goto B
	}
	if uint32(mg) < uint32(bj) {
		goto g6
	}
	f8 = bj
g7:
	if f8 == 0 {
		goto g8
	}
	base.MemoryCopy(m, f7, S, f8)
g8:
	Fn1867(m, S)
	a = m.M
	b7 = f7
B:
	m.G0 = b6 + 16
	if b7 != 0 {
		f9 = b7
		goto gA
	}
	Fn34(m, 4, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	sT = Fn1870(m, S, bj)
	a = m.M
	b7 = sT
	goto B
g6:
	f8 = mg
	goto g7
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bk = b + 144
	ca = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if uint32(y) <= uint32(ca) {
		nd = y
		goto g9
	}
	cb = y - ca
	s9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(cb) <= uint32(s9-ca) {
		dq = ca
		goto ha
	}
	Fn201(m, bk, ca, cb)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	dq = ta
ha:
	m6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	m7 = 2
	m8 = m6 + dq<<(uint(m7)%32)
	if uint32(cb) < uint32(m7) {
		nb = dq
		nc = m8
		goto hb
	}
	m9 = cb<<2 + -4
	if m9 == 0 {
		goto hc
	}
	base.MemoryFill(m, m8, int32(0), m9)
hc:
	na = dq + cb
	nb = na + -1
	nc = m6 + na<<2 + -4
hb:
	*(*int32)(unsafe.Add(a, uint32(nc))) = 0
	nd = nb + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = nd
	tb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	tc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn212(m, tb, tc, gl, m4, gn, m5)
	a = m.M
	a3 = b + 144
	bl = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if bl != 0 {
		goto hd
	}
	aK = 0
C:
	gr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(int32(uint32(gr)>>2)) <= uint32(aK) {
		goto bb
	}
	if uint32(gr) < uint32(aK) {
		goto he
	}
	if gr == 0 {
		goto bb
	}
	ng = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if aK != 0 {
		goto hf
	}
	Fn1867(m, ng)
	a = m.M
	nj = 4
hg:
	*(*int32)(unsafe.Add(a, uint32(a3))) = aK
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = nj
hh:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(W) < uint32(cc) {
		goto hi
	}
	aL = cc
hj:
	nk = aL << 2
	if aL == 0 {
		goto D
	}
	nl = 0
	if aL == 1 {
		gw = nl
		ny = nl
		goto hk
	}
	nm = 0
	gt = nm
	nn = nm
	dt = gs
	cd = X
hl:
	no = *(*int32)(unsafe.Add(a, uint32(cd)))
	np = *(*int32)(unsafe.Add(a, uint32(dt)))
	nq = no - np
	*(*int32)(unsafe.Add(a, uint32(cd))) = nq - gt
	nr = 4
	ns = cd + nr
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = *(*int32)(unsafe.Add(a, uint32(dt+nr)))
	nv = nt - nu
	nw = base.B2i32(uint32(no) < uint32(np)) | base.B2i32(uint32(nq) < uint32(gt))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nv - nw
	gu = base.B2i32(uint32(nt) < uint32(nu)) | base.B2i32(uint32(nv) < uint32(nw))
	nx = 8
	gv = nn + 2
	if aL&536870910 != gv {
		gt = gu
		nn = gv
		dt = dt + nx
		cd = cd + nx
		goto hl
	}
	if aL&1 == 0 {
		nE = gu
		goto hm
	}
	gw = gu
	ny = gv
hk:
	nz = ny << 2
	nA = X + nz
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(gs+nz)))
	nD = nB - nC
	*(*int32)(unsafe.Add(a, uint32(nA))) = nD - gw
	nE = base.B2i32(uint32(nB) < uint32(nC)) | base.B2i32(uint32(nD) < uint32(gw))
hm:
	if nE == 0 {
		goto D
	}
	if uint32(W) <= uint32(cc) {
		goto E
	}
	nF = 2
	nG = W<<(uint(nF)%32) - aL<<(uint(nF)%32)
	du = X + nk
hn:
	nH = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = nH + -1
	if nH != 0 {
		goto D
	}
	nI = nG + -4
	if nI == 0 {
		goto E
	}
	nG = nI
	du = du + 4
	goto hn
gG:
	s7 = m.G0
	aJ = s7 - 32
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 1076704
	s8 = 1
	*(*uint16)(unsafe.Add(a, uint32(aJ)+28)) = uint16(s8)
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = 1077516
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = aJ + 12
	Fn1631(m, aJ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	s5 = m.G0
	aI = s5 - 32
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 1076704
	s6 = 1
	*(*uint16)(unsafe.Add(a, uint32(aI)+28)) = uint16(s6)
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = 1077516
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = aI + 12
	Fn1631(m, aI+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	if gm == 0 {
		goto gM
	}
	goto a9
hd:
	ne = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gp = bl << 2
	td = *(*int32)(unsafe.Add(a, uint32(ne+gp+-4)))
	if td != 0 {
		aK = bl
		goto C
	}
	if gp != 0 {
		goto ho
	}
	ds = 0
bc:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ds
	aK = ds
	goto C
ho:
	gq = gp
	dr = bl & 1073741823
hp:
	te = *(*int32)(unsafe.Add(a, uint32(ne+-4+gq)))
	if te != 0 {
		goto hq
	}
	nf = gq + -4
	if nf != 0 {
		gq = nf
		dr = dr + -1
		goto hp
	}
	ds = 0
	goto bc
hq:
	if uint32(bl) < uint32(dr) {
		aK = bl
		goto C
	}
	ds = dr
	goto bc
bb:
	goto hh
he:
	Fn92(m, 1076713, 73, 1076752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	nh = aK << 2
	ni = Fn1870(m, ng, nh)
	a = m.M
	if ni != 0 {
		nj = ni
		goto hg
	}
	Fn27(m, 4, nh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hr:
	goto A
hi:
	aL = W
	goto hj
bd:
	goto hr
E:
	Fn92(m, 1076812, 105, 1076864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if uint32(cc) <= uint32(W) {
		goto bd
	}
	nJ = 2
	nK = cc<<(uint(nJ)%32) - aL<<(uint(nJ)%32)
	gx = gs + nk
hs:
	tf = *(*int32)(unsafe.Add(a, uint32(gx)))
	if tf != 0 {
		goto E
	}
	nL = nK + -4
	if nL == 0 {
		goto bd
	}
	nK = nL
	gx = gx + 4
	goto hs
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a8, d, j, k, a9, ba, N, O, A, B, P, b, bb, f, s, ac int32
	var ad, ae, af, Q, l, ag, ah, ai, aj, ak, al, am, C, an, ao, bc int32
	var bd, ap, be, bf, bg, bh, bi, bj, bk, D, n, p, aq, ar, as, at int32
	var t, u, bl, E, q, e, au, bm, R, S, bn, av, aw, ax, ay, h int32
	var az, aA, r, bo, v, T, bp, U, V, bq, w, F, G, br, i, bs int32
	var H, I, W, c, bt, g, x, aB, aC, aD, aE, X, o, aF, aG, aH int32
	var aI, aJ, aK, aL, J, aM, aN, bu, bv, aO, bw, bx, by, bz, bA, bB int32
	var bC int32
	var bD, y, aP, bE, aQ, bF, K, aR, bG, aS, bH, aT, Y, aU, aV, bI int64
	var aW, aX, Z, bJ, bK, bL, aY, z, aZ, bM, a0, bN, L, a1, bO, a2 int64
	var bP, a3, aa, a4, a5, bQ, a6, a7, ab, bR, bS, bT int64
	_ = a9
	a8 = m.G0
	d = a8 - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != 0 {
		goto p
	}
o:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	bD = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
c:
	m.G0 = d + 16
	return
p:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 1 {
		goto q
	}
	if j != 1 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(O)))
	B = k << 2
	P = Fn1865(m, B)
	a = m.M
	if P == 0 {
		goto s
	}
	if B == 0 {
		goto t
	}
	base.MemoryCopy(m, P, N, B)
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	b = d + 4
	bb = m.G0
	f = bb - 16
	m.G0 = f
	switch A {
	case 0:
		goto u
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(A) == 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto a
	}
	ac = (s + -1) & 1073741823
	ad = ac + 1
	ae = 3
	af = ad & ae
	y = base.I64_extend_i32_u(A)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ac) < uint32(ae) {
		am = Q
		aU = 0
		goto w
	}
	l = Q
	ag = ad & 2147483644
	aP = 0
x:
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	aQ = bE*y + aP
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aQ)
	ah = l + 4
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	K = 32
	aR = bF*y + int64(uint64(aQ)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(ah))) = uint32(aR)
	ai = l + 8
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	aS = bG*y + int64(uint64(aR)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(ai))) = uint32(aS)
	aj = l + 12
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	aT = bH*y + int64(uint64(aS)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(aj))) = uint32(aT)
	Y = int64(uint64(aT) >> (uint(K) % 64))
	ak = l + 16
	al = ag + -4
	if al != 0 {
		l = ak
		ag = al
		aP = Y
		goto x
	}
	if af == 0 {
		Z = Y
		goto y
	}
	am = ak
	aU = Y
w:
	C = am
	an = af
	aV = aU
z:
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	aW = bI*y + aV
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(aW)
	aX = int64(uint64(aW) >> 32)
	ao = an + -1
	if ao != 0 {
		C = C + 4
		an = ao
		aV = aX
		goto z
	}
	Z = aX
y:
	if Z == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != bc {
		ap = Q
		goto A
	}
	Fn204(m, b)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = bd
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ap+s<<2))) = base.I32_wrap_i64(Z)
a:
	m.G0 = f + 16
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bk
	bL = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto c
q:
	H = *(*int32)(unsafe.Add(a, uint32(N)))
	I = j << 2
	W = Fn1865(m, I)
	a = m.M
	if W == 0 {
		goto B
	}
	if I == 0 {
		goto C
	}
	base.MemoryCopy(m, W, O, I)
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	c = d + 4
	bt = m.G0
	g = bt - 16
	m.G0 = g
	switch H {
	case 0:
		goto D
	case 1:
		goto b
	default:
	}
	if base.I32_popcnt(H) == 1 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto b
	}
	aB = (x + -1) & 1073741823
	aC = aB + 1
	aD = 3
	aE = aC & aD
	z = base.I64_extend_i32_u(H)
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aB) < uint32(aD) {
		aL = X
		a4 = 0
		goto F
	}
	o = X
	aF = aC & 2147483644
	aZ = 0
G:
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	a0 = bM*z + aZ
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(a0)
	aG = o + 4
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	L = 32
	a1 = bN*z + int64(uint64(a0)>>(uint(L)%64))
	*(*uint32)(unsafe.Add(a, uint32(aG))) = uint32(a1)
	aH = o + 8
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(aH))))
	a2 = bO*z + int64(uint64(a1)>>(uint(L)%64))
	*(*uint32)(unsafe.Add(a, uint32(aH))) = uint32(a2)
	aI = o + 12
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	a3 = bP*z + int64(uint64(a2)>>(uint(L)%64))
	*(*uint32)(unsafe.Add(a, uint32(aI))) = uint32(a3)
	aa = int64(uint64(a3) >> (uint(L) % 64))
	aJ = o + 16
	aK = aF + -4
	if aK != 0 {
		o = aJ
		aF = aK
		aZ = aa
		goto G
	}
	if aE == 0 {
		ab = aa
		goto H
	}
	aL = aJ
	a4 = aa
F:
	J = aL
	aM = aE
	a5 = a4
I:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	a6 = bQ*z + a5
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(a6)
	a7 = int64(uint64(a6) >> 32)
	aN = aM + -1
	if aN != 0 {
		J = J + 4
		aM = aN
		a5 = a7
		goto I
	}
	ab = a7
H:
	if ab == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != bu {
		aO = X
		goto J
	}
	Fn204(m, c)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = bv
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x + 1
	*(*int32)(unsafe.Add(a, uint32(aO+x<<2))) = base.I32_wrap_i64(ab)
b:
	m.G0 = g + 16
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bC
	bT = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto c
d:
	if uint32(int32(uint32(q)>>2)) <= uint32(h) {
		F = q
		G = e
		goto e
	}
	if uint32(q) < uint32(h) {
		goto K
	}
	if q != 0 {
		goto L
	}
	F = 0
	G = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	goto c
i:
	h = 0
	goto d
s:
	Fn34(m, 4, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	D = k + j
	n = D + 1
	p = n << 2
	aq = 0
	if 1073741822 < uint32(D) {
		E = aq
		goto f
	}
	if 2147483644 < uint32(p) {
		E = aq
		goto f
	}
	if p != 0 {
		goto M
	}
	q = 0
	e = 4
N:
	Fn212(m, e, n, O, j, N, k)
	a = m.M
	au = n << 2
	bm = *(*int32)(unsafe.Add(a, uint32(e+au+-4)))
	if bm != 0 {
		h = n
		goto d
	}
	if au == 0 {
		goto i
	}
	R = D << 2
	S = D
O:
	bn = *(*int32)(unsafe.Add(a, uint32(e+R)))
	if bn != 0 {
		goto P
	}
	av = -4
	aw = R + av
	if aw == av {
		goto i
	}
	R = aw
	S = S + -1
	goto O
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if be == -1 {
		goto Q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf != 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bg
	bJ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bJ
k:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	bK = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	goto a
j:
	Fn210(m, f, b, 0, base.I32_ctz(A))
	a = m.M
	goto k
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if bi != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 17179869184
	goto k
R:
	q = n
	e = u
	goto N
f:
	if E == 0 {
		goto S
	}
	Fn34(m, E, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ar = 1
	if p != 0 {
		goto T
	}
	t = 0
l:
	u = Fn1865(m, t)
	a = m.M
	if u == 0 {
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(u+-4))))
	if bl&3 == 0 {
		goto g
	}
	if t == 0 {
		goto g
	}
	base.MemoryFill(m, u, int32(0), t)
g:
	if u != 0 {
		goto R
	}
	E = 4
	goto f
T:
	aY = base.I64_extend_i32_u(p) * base.I64_extend_i32_u(ar)
	as = base.I32_wrap_i64(aY)
	if uint32(ar|p) < 65536 {
		t = as
		goto l
	}
	if base.I32_wrap_i64(int64(uint64(aY)>>32)) != 0 {
		goto U
	}
	at = as
V:
	t = at
	goto l
U:
	at = -1
	goto V
S:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ax = S + 1
	if uint32(ax) < uint32(n) {
		goto W
	}
	ay = n
X:
	h = ay
	goto d
W:
	ay = ax
	goto X
Y:
	Fn34(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	br = m.G0
	i = br - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1076713
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if h == 0 {
		Fn1868(m, e)
		a = m.M
		F = 0
		G = 4
		goto e
	}
	az = 2
	aA = q << (uint(az) % 32)
	r = h << (uint(az) % 32)
	bo = m.G0
	v = bo - 16
	m.G0 = v
	if 4 <= uint32(r) {
		goto Z
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = T
	bp = Fn1872(m, v+12, 4, r)
	a = m.M
	if bp != 0 {
		w = T
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if U == 0 {
		w = T
		goto h
	}
	if uint32(aA) < uint32(r) {
		goto aa
	}
	V = r
ab:
	if V == 0 {
		goto ac
	}
	base.MemoryCopy(m, U, e, V)
ac:
	Fn1867(m, e)
	a = m.M
	w = U
h:
	m.G0 = v + 16
	if w == 0 {
		goto Y
	}
	F = h
	G = w
	goto e
Z:
	bq = Fn1870(m, e, r)
	a = m.M
	w = bq
	goto h
aa:
	V = aA
	goto ab
B:
	Fn34(m, 4, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
E:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw == -1 {
		goto ad
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx != 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = by
	bR = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bR
n:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	bS = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bS
	goto b
m:
	Fn210(m, g, c, 0, base.I32_ctz(H))
	a = m.M
	goto n
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if bA != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 17179869184
	goto n
}
func Fn217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aN, b, r, B, s, t, aO, aP, u, aQ, aR, d, j, L, N, O int32
	var P, C, h, Q, R, S, T, U, V, W, v, X, Y, aS, aT, Z int32
	var aU, aV, aW, aX, aY, aZ, a0, w, a1, a2, e, k, aa, ab, ac, ad int32
	var D, i, ae, af, ag, ah, ai, aj, ak, x, al, am, a3, a4, an, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, y, c, E, f, bd, F, G, be, ao int32
	var ap, aq, g, ar, as, at, l, n, o, bf, bg, au int32
	var bh, bi, p, av, bj, aw, bk, z, ax, bl, ay, bm, az, H, aA, aB int64
	var bn, aC, aD, I, bo, bp, bq, br, q, aE, bs, aF, bt, A, aG, bu int64
	var aH, bv, aI, J, aJ, aK, bw, aL, aM, K, bx, by, bz int64
	_ = aO
	aN = m.G0
	b = aN - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t != 0 {
		goto j
	}
i:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aP
	bh = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
k:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bf != 0 {
		Fn1868(m, r)
		a = m.M
	}
l:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bg == 0 {
		goto d
	}
	au = B
m:
	Fn1868(m, au)
	a = m.M
d:
	m.G0 = b + 16
	return
j:
	if t == 1 {
		goto n
	}
	if s != 1 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	aR = m.G0
	d = aR - 16
	m.G0 = d
	switch u {
	case 0:
		goto p
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(u) == 1 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto a
	}
	L = (j + -1) & 1073741823
	N = L + 1
	O = 3
	P = N & O
	p = base.I64_extend_i32_u(u)
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(L) < uint32(O) {
		W = C
		aA = 0
		goto r
	}
	h = C
	Q = N & 2147483644
	av = 0
s:
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	aw = bj*p + av
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(aw)
	R = h + 4
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	z = 32
	ax = bk*p + int64(uint64(aw)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(R))) = uint32(ax)
	S = h + 8
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(S))))
	ay = bl*p + int64(uint64(ax)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(S))) = uint32(ay)
	T = h + 12
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	az = bm*p + int64(uint64(ay)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(az)
	H = int64(uint64(az) >> (uint(z) % 64))
	U = h + 16
	V = Q + -4
	if V != 0 {
		h = U
		Q = V
		av = H
		goto s
	}
	if P == 0 {
		I = H
		goto t
	}
	W = U
	aA = H
r:
	v = W
	X = P
	aB = aA
u:
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	aC = bn*p + aB
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(aC)
	aD = int64(uint64(aC) >> 32)
	Y = X + -1
	if Y != 0 {
		v = v + 4
		X = Y
		aB = aD
		goto u
	}
	I = aD
t:
	if I == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != aS {
		Z = C
		goto v
	}
	Fn204(m, b)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = aT
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	*(*int32)(unsafe.Add(a, uint32(Z+j<<2))) = base.I32_wrap_i64(I)
a:
	m.G0 = d + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto l
o:
	y = t + s
	c = y + 1
	E = c << 2
	if uint32(y) <= 536870910 {
		goto w
	}
	Fn27(m, 0, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	a2 = m.G0
	e = a2 - 16
	m.G0 = e
	switch w {
	case 0:
		goto x
	case 1:
		goto b
	default:
	}
	if base.I32_popcnt(w) == 1 {
		goto y
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto b
	}
	aa = (k + -1) & 1073741823
	ab = aa + 1
	ac = 3
	ad = ab & ac
	q = base.I64_extend_i32_u(w)
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aa) < uint32(ac) {
		ak = D
		aJ = 0
		goto z
	}
	i = D
	ae = ab & 2147483644
	aE = 0
A:
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	aF = bs*q + aE
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(aF)
	af = i + 4
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	A = 32
	aG = bt*q + int64(uint64(aF)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(aG)
	ag = i + 8
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	aH = bu*q + int64(uint64(aG)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(aH)
	ah = i + 12
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	aI = bv*q + int64(uint64(aH)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(ah))) = uint32(aI)
	J = int64(uint64(aI) >> (uint(A) % 64))
	ai = i + 16
	aj = ae + -4
	if aj != 0 {
		i = ai
		ae = aj
		aE = J
		goto A
	}
	if ad == 0 {
		K = J
		goto B
	}
	ak = ai
	aJ = J
z:
	x = ak
	al = ad
	aK = aJ
C:
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	aL = bw*q + aK
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(aL)
	aM = int64(uint64(aL) >> 32)
	am = al + -1
	if am != 0 {
		x = x + 4
		al = am
		aK = aM
		goto C
	}
	K = aM
B:
	if K == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != a3 {
		an = D
		goto D
	}
	Fn204(m, b)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = a4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(an+k<<2))) = base.I32_wrap_i64(K)
b:
	m.G0 = e + 16
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	bz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bc == 0 {
		goto d
	}
	au = r
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU == -1 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bo
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	bp = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	goto a
e:
	Fn210(m, d, b, 0, base.I32_ctz(u))
	a = m.M
	goto f
E:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if aY != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 17179869184
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5 == -1 {
		goto F
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a6 != 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7
	bx = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bx
h:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	by = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	goto b
g:
	Fn210(m, e, b, 0, base.I32_ctz(w))
	a = m.M
	goto h
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if a9 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 17179869184
	goto h
w:
	f = Fn1869(m, E, 1)
	a = m.M
	if f != 0 {
		goto G
	}
	Fn27(m, 4, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn212(m, f, c, B, s, r, t)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(f+c<<2+-4)))
	if bd == 0 {
		goto H
	}
	l = c
	n = c
	o = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto k
I:
	Fn27(m, 4, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn92(m, 1076713, 73, 1076752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	F = y << 2
	G = y
K:
	be = *(*int32)(unsafe.Add(a, uint32(f+F)))
	if be != 0 {
		goto L
	}
	ao = -4
	ap = F + ao
	if ap != ao {
		F = ap
		G = G + -1
		goto K
	}
	g = 0
M:
	if uint32(int32(uint32(c)>>2)) <= uint32(g) {
		l = g
		n = c
		o = f
		goto c
	}
	if uint32(c) < uint32(g) {
		goto J
	}
	if g != 0 {
		goto N
	}
	Fn1867(m, f)
	a = m.M
	ar = 0
	l = ar
	n = ar
	o = 4
	goto c
L:
	aq = G + 1
	if uint32(aq) <= uint32(c) {
		g = aq
		goto M
	}
	l = c
	n = c
	o = f
	goto c
N:
	as = g << 2
	at = Fn1870(m, f, as)
	a = m.M
	if at == 0 {
		goto I
	}
	l = g
	n = g
	o = at
	goto c
}
func Fn218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c, k, o, p, q, f, b, y, z, l, n, A, r, s, t int32
	var d, u, v, w, g, h, i, B, e, C int32
	var x int64
	j = l4 + l2
	c = j + 1
	k = c << 2
	if uint32(j) <= 536870910 {
		goto d
	}
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 1
	if k != 0 {
		goto e
	}
	f = 0
c:
	b = Fn1865(m, f)
	a = m.M
	if b == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if y&3 == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), f)
b:
	if b != 0 {
		goto f
	}
	Fn34(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn212(m, b, c, l1, l2, l3, l4)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b+c<<2+-4)))
	if z == 0 {
		goto g
	}
	g = c
	h = c
	i = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return
e:
	x = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(o)
	p = base.I32_wrap_i64(x)
	if uint32(o|k) < 65536 {
		f = p
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(x)>>32)) != 0 {
		goto h
	}
	q = p
i:
	f = q
	goto c
h:
	q = -1
	goto i
j:
	Fn34(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	B = m.G0
	e = B - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1076713
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = j << 2
	n = j
l:
	A = *(*int32)(unsafe.Add(a, uint32(b+l)))
	if A != 0 {
		goto m
	}
	r = -4
	s = l + r
	if s != r {
		l = s
		n = n + -1
		goto l
	}
	d = 0
n:
	if uint32(int32(uint32(c)>>2)) <= uint32(d) {
		g = d
		h = c
		i = b
		goto a
	}
	if uint32(c) < uint32(d) {
		goto k
	}
	if d != 0 {
		goto o
	}
	Fn1868(m, b)
	a = m.M
	u = 0
	g = u
	h = u
	i = 4
	goto a
m:
	t = n + 1
	if uint32(t) <= uint32(c) {
		d = t
		goto n
	}
	g = c
	h = c
	i = b
	goto a
o:
	v = d << 2
	w = Fn1870(m, b, v)
	a = m.M
	if w == 0 {
		goto j
	}
	g = d
	h = d
	i = w
	goto a
}
func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dh, b, q, di, ab, dj, bd, dk, be, dl, v, dm, bf, ac, F, bg int32
	var r, d, dn, do, bh, aB, dp, G, ad, bi, dq, dr, g, ds, ae, dt int32
	var af, w, bj, bk, bl, bm, du, bn, aC, H, bo, aD, aE, bp, bq, br int32
	var bs, aF, bt, bu, dv, bv, x, dw, h, ag, aG, bw, aH, aI, bx, by int32
	var bz, bA, dx, ah, bB, bC, dy, bD, dz, aJ, bE, bF, bG, dA, bH, dB int32
	var bI, dC, bJ, i, aK, bK, aL, aM, bL, aN, bM, aO, bN, bO, aP, bP int32
	var bQ, bR, dD, bS, bT, bU, dE, dF, bV, ai, aj, dG, aQ, dH, I, dI int32
	var bW, aR, J, bX, s, e, dJ, dK, bY, aS, dL, K, ak, bZ, dM, dN int32
	var j, dO, al, dP, am, y, b0, b1, b2, b3, dQ, b4, z, L, b5, b6 int32
	var A, b7, dR, b8, dS, N, b9, dT, dU, ca, dV, O, dW, cb, aT, cc int32
	var P, c, B, t, Q, cd, R, f, dX, dY, ce, aU, dZ, S, an, cf int32
	var d0, d1, k, d2, ao, d3, ap, C, cg, ch, ci, T, aV, cj, ck, cl int32
	var cm, aq, cn, ar, co, cp, cq, cr, as, aW, at, aX, d4, cs, ct, cu int32
	var d5, d6, cv, cw, d7, u, d8, d9, cx, aY, ea, U, au, cy, eb, ec int32
	var l, ed, av, ee, aw, D, cz, cA, cB, ef, cC, eg, V, eh, ei, cD int32
	var ej, cE, aZ, ek, W, cF, el, em, en, X, cG, eo, ep, cH, cI, cJ int32
	var eq, er, cK, E, cL, es, cM, et, Y, cN, eu, ev, cO, ew, cP, ex int32
	var cQ, n, a0, cR, a1, a2, cS, a3, cT, a4, cU, cV, a5, cW, cX, cY int32
	var ey, cZ, c0, c1, ez, eA, c2, o, eB, eC, eD, p, eE, c3, c4 int32
	var a6, eF, eG, eH, ax, a7, c5, c6, ay, eI, c7, eJ, eK, eL, c8, eM int64
	var c9, da, eN, eO, a8, eP, db, dc, az, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, Z, a9, dd, aa, eY, eZ, ba, de, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, bb, e8, bc, e9, df, dg, aA int64
	dh = m.G0
	b = dh - 256
	m.G0 = b
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	if a6 == -1 {
		goto b
	}
	if 1 < uint64(a6) {
		goto B
	}
	q = 0
C:
	if 4 < uint32(q) {
		goto b
	}
	if int32(base.Ui32(int32(23))>>(uint(q&255)%32))&1 == 0 {
		goto b
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))))
	ab = l2 + di
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dj != 1 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = dk + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		aC = 4
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bf = v * 12
	ac = Fn1865(m, bf)
	a = m.M
	if ac == 0 {
		goto D
	}
	F = 0
	bg = v
E:
	if v*12 == F {
		aC = ac
		goto k
	}
	r = b + 120
	d = dm + F
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch dn&3 + -1 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = do
	eF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(r))) = eF
l:
	bm = ac + F
	du = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = du
	eH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(bm))) = eH
	bn = bg + -1
	if bn != 0 {
		F = F + 12
		bg = bn
		goto E
	}
	aC = ac
k:
	H = l1 + 92
	ax = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	bo = 656542357
	aD = (base.I32_rotl(base.I32_wrap_i64(ax)*bo, int32(5)) ^ base.I32_wrap_i64(int64(uint64(ax)>>32))) * bo
	aE = int32(uint32(aD) >> 25)
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	br = aD
	bs = 0
H:
	aF = br & bq
	a7 = *(*int64)(unsafe.Add(a, uint32(bp+aF)))
	c5 = a7 ^ base.I64_extend_i32_u(aE)*72340172838076673
	c6 = (c5 ^ -1) & (c5 + -72340172838076673) & -9187201950435737472
	if c6 == 0 {
		goto I
	}
	ay = c6
J:
	bt = bp - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ay)))>>3)+aF)&bq<<4
	eI = *(*int64)(unsafe.Add(a, uint32(bt+-16)))
	if eI == ax {
		bE = bt
		goto m
	}
	c7 = (ay + -1) & ay
	if base.B2i32(c7 == 0) == 0 {
		ay = c7
		goto J
	}
I:
	if base.B2i32(a7&(a7<<1)&-9187201950435737472 == 0) == 0 {
		goto K
	}
	bu = bs + 8
	br = aF + bu
	bs = bu
	goto H
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c4
	m.G0 = b + 256
	return
L:
	Fn1632(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eD = m.G0
	p = eD - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 95
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1095788
	eE = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1095836
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn1631(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn80(m, 1070412, 43, 1088516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn34(m, 4, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn34(m, 4, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1632(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn34(m, 4, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn283(m, b, l1, l3)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(b)))
	c3 = eC
	c4 = eB
	goto n
B:
	q = base.I32_wrap_i64(a6) + -1
	goto C
o:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	goto l
d:
	w = Fn1864(m, 16)
	a = m.M
	if w != 0 {
		goto R
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dt
	eG = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(r))) = eG
	goto l
G:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = bh ^ 3
	dp = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = dp
T:
	if 4294967293 < uint32(G) {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if ad == G {
		goto V
	}
	bi = ad
W:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bi
	if ad != G {
		G = ad
		goto T
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = bh
	bk = dr
	bl = dq
	goto o
U:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 0 {
		goto X
	}
	af = 1
	goto d
V:
	bi = G + 1
	goto W
X:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = Fn1864(m, g)
	a = m.M
	if ae == 0 {
		goto S
	}
	if g == 0 {
		af = ae
		goto d
	}
	base.MemoryCopy(m, ae, ds, g)
	af = ae
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	bj = w | 3
	bk = af
	bl = g
	goto o
m:
	bF = bE + -8
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = dA + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	if bH == 0 {
		goto j
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bF)))
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	dC = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aK == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bK == 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eO = *(*int64)(unsafe.Add(a, uint32(aL)))
	aM = aL
	bL = bK
	aN = aL + 8
	a8 = (eO ^ -1) & -9187201950435737472
Z:
	if a8 != 0 {
		aP = aM
		bP = aN
		az = a8
		goto aa
	}
	bM = aM
	aO = aN
ab:
	bN = aO + 8
	bO = bM + -128
	eP = *(*int64)(unsafe.Add(a, uint32(aO)))
	db = -9187201950435737472
	dc = eP & db
	if dc == db {
		bM = bO
		aO = bN
		goto ab
	}
	aP = bO
	bP = bN
	az = dc ^ -9187201950435737472
aa:
	bQ = aP - base.I32_wrap_i64(base.I64_ctz(az))<<1&240 + -8
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dD = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		goto ac
	}
	Fn367(m, bQ)
	a = m.M
ac:
	bT = bL + -1
	if bT != 0 {
		aM = aP
		bL = bT
		aN = bP
		a8 = (az + -1) & az
		goto Z
	}
Y:
	bU = aK << 4
	if bU+aK == -25 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn1867(m, dE-bU+-16)
	a = m.M
p:
	if i == -1 {
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = dF + -1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bV
	if bV != 0 {
		goto e
	}
	Fn1867(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(H))) = dB
	ai = 4
	aj = 0
	if uint32(ai) < uint32(q) {
		z = aj
		L = ai
		goto c
	}
	if int32(base.Ui32(int32(23))>>(uint(q&255)%32))&1 == 0 {
		z = aj
		L = ai
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[5]))))
	aQ = l2 + dG
	dH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dH == -1 {
		z = aj
		L = ai
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if I == 0 {
		z = aj
		L = 4
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	bW = I * 12
	aR = Fn1865(m, bW)
	a = m.M
	if aR == 0 {
		goto P
	}
	J = 0
	bX = I
ad:
	if I*12 == J {
		goto ae
	}
	s = b + 120
	e = dI + J
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch dJ&3 + -1 {
	default:
	case 1:
		goto af
	case 2:
		goto ag
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dK
	eQ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(s))) = eQ
q:
	b3 = aR + J
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = dQ
	eS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b3))) = eS
	b4 = bX + -1
	if b4 != 0 {
		J = J + 12
		bX = b4
		goto ad
	}
ae:
	z = I
	L = aR
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b6 == 0 {
		goto ah
	}
	A = b5
	b7 = b6
ai:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	b8 = 3
	if dR&b8 != b8 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 16843009
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(A))) = 72340172838076673
	N = dS ^ 3
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b9 + -1
	if b9 != 0 {
		goto r
	}
	dT = *(*int32)(unsafe.Add(a, uint32(N)))
	if dT != 0 {
		dU = *(*int32)(unsafe.Add(a, uint32(N+4)))
		Fn1868(m, dU)
		a = m.M
	}
	Fn1868(m, N)
	a = m.M
r:
	ca = b7 + -1
	if ca != 0 {
		A = A + 12
		b7 = ca
		goto ai
	}
ah:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if dV != 0 {
		Fn1868(m, b5)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = z
	O = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if O != 0 {
		goto aj
	}
	cI = 4
ak:
	Fn283(m, b+8, l1, l3)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if cK == 0 {
		goto al
	}
	E = cJ
	cL = cK
am:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cM = 3
	if es&cM != cM {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 16843009
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = 72340172838076673
	Y = et ^ 3
	cN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cN + -1
	if cN != 0 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eu != 0 {
		ev = *(*int32)(unsafe.Add(a, uint32(Y+4)))
		Fn1868(m, ev)
		a = m.M
	}
	Fn1868(m, Y)
	a = m.M
s:
	cO = cL + -1
	if cO != 0 {
		E = E + 12
		cL = cO
		goto am
	}
al:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ew != 0 {
		Fn1868(m, cJ)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = v
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = ex + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	if cQ != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a0 == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if cR == 0 {
		goto an
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e8 = *(*int64)(unsafe.Add(a, uint32(a1)))
	a2 = a1
	cS = cR
	a3 = a1 + 8
	bc = (e8 ^ -1) & -9187201950435737472
ao:
	if bc != 0 {
		a5 = a2
		cW = a3
		aA = bc
		goto ap
	}
	cT = a2
	a4 = a3
aq:
	cU = a4 + 8
	cV = cT + -128
	e9 = *(*int64)(unsafe.Add(a, uint32(a4)))
	df = -9187201950435737472
	dg = e9 & df
	if dg == df {
		cT = cV
		a4 = cU
		goto aq
	}
	a5 = cV
	cW = cU
	aA = dg ^ -9187201950435737472
ap:
	cX = a5 - base.I32_wrap_i64(base.I64_ctz(aA))<<1&240 + -8
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	ey = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = ey + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	if cZ != 0 {
		goto ar
	}
	Fn367(m, cX)
	a = m.M
ar:
	c0 = cS + -1
	if c0 != 0 {
		a2 = a5
		cS = c0
		a3 = cW
		bc = (aA + -1) & aA
		goto ao
	}
an:
	c1 = a0 << 4
	if c1+a0 == -25 {
		goto t
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn1867(m, ez-c1+-16)
	a = m.M
t:
	if n == -1 {
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c2 = eA + -1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c2
	if c2 != 0 {
		goto f
	}
	Fn1867(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(H))) = dl
	o = Fn1865(m, 28)
	a = m.M
	if o == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = eq
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = er
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	c3 = o
	c4 = 1082704
	goto n
K:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if dv != 0 {
		goto as
	}
	bv = 1
	Fn277(m, b+24, l1+96, bv, b, bv)
	a = m.M
as:
	x = Fn1865(m, 28)
	a = m.M
	if x == 0 {
		goto Q
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dw
	*(*int64)(unsafe.Add(a, uint32(x))) = 4294967297
	eJ = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = eK
	h = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aG = ag & aD
	eL = *(*int64)(unsafe.Add(a, uint32(h+aG)))
	c8 = eL & -9187201950435737472
	if c8 != 0 {
		bx = aG
		da = c8
		goto at
	}
	bw = aG
	aH = 8
au:
	aI = (bw + aH) & ag
	eM = *(*int64)(unsafe.Add(a, uint32(h+aI)))
	c9 = eM & -9187201950435737472
	if c9 == 0 {
		bw = aI
		aH = aH + 8
		goto au
	}
	bx = aI
	da = c9
at:
	by = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(da)))>>3) + bx) & ag
	bz = int32(*(*int8)(unsafe.Add(a, uint32(h+by))))
	if bz < 0 {
		ah = by
		bB = bz
		goto av
	}
	eN = *(*int64)(unsafe.Add(a, uint32(h)))
	bA = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eN&-9187201950435737472))) >> 3)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(h+bA))))
	ah = bA
	bB = dx
av:
	*(*uint8)(unsafe.Add(a, uint32(h+ah))) = uint8(aE)
	bC = -8
	*(*uint8)(unsafe.Add(a, uint32(h+(ah+bC)&ag+8))) = uint8(aE)
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = dy - bB&bD
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = dz + bD
	aJ = h - ah<<4
	*(*int32)(unsafe.Add(a, uint32(aJ+bC))) = x
	*(*int64)(unsafe.Add(a, uint32(aJ+-16))) = ax
	bE = aJ
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	goto q
g:
	y = Fn1864(m, 16)
	a = m.M
	if y != 0 {
		goto aw
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dP
	eR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(s))) = eR
	goto q
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = bY ^ 3
	dL = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	K = dL
ay:
	if 4294967293 < uint32(K) {
		goto az
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if ak == K {
		goto aA
	}
	bZ = ak
aB:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bZ
	if ak != K {
		K = ak
		goto ay
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = bY
	b1 = dN
	b2 = dM
	goto u
az:
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		goto aC
	}
	am = 1
	goto g
aA:
	bZ = K + 1
	goto aB
aC:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = Fn1864(m, j)
	a = m.M
	if al == 0 {
		goto ax
	}
	if j == 0 {
		am = al
		goto g
	}
	base.MemoryCopy(m, al, dO, j)
	am = al
	goto g
aw:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	b0 = y | 3
	b1 = am
	b2 = j
	goto u
aj:
	dW = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cb = O * 12
	aT = Fn1865(m, cb)
	a = m.M
	if aT == 0 {
		goto O
	}
	cc = b + 220
	P = b + 160
	c = b + 40
	B = b + 80
	t = b + 64
	Q = aT
	cd = O
	R = dW
aD:
	eT = *(*int64)(unsafe.Add(a, uint32(R)))
	f = R + 8
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch dX&3 + -1 {
	default:
	case 1:
		goto aE
	case 2:
		goto aF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dY
	eU = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(t))) = eU
v:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eT
	Fn279(m, B, R+24)
	a = m.M
	eW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eX
	Z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch T {
	case 0:
		aW = 0
		goto w
	case 1:
		goto aG
	default:
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cj = 656542357
	ck = (base.I32_rotl(base.I32_wrap_i64(Z)*cj, int32(5)) ^ base.I32_wrap_i64(int64(uint64(Z)>>32))) * cj
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = aV & ck
	cn = 0
aH:
	a9 = *(*int64)(unsafe.Add(a, uint32(cl+aq)))
	dd = a9 ^ base.I64_extend_i32_u(int32(uint32(ck)>>25))*72340172838076673
	aa = (dd ^ -1) & (dd + -72340172838076673) & -9187201950435737472
aI:
	if aa == 0 {
		goto aJ
	}
	ar = *(*int32)(unsafe.Add(a, uint32(cl-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aa)))>>3)+aq)&aV<<2+-4)))
	if uint32(T) <= uint32(ar) {
		goto aK
	}
	eY = *(*int64)(unsafe.Add(a, uint32(cm+ar*136)+120))
	if Z != eY {
		aa = (aa + -1) & aa
		goto aI
	}
	cr = cm
	as = ar
aL:
	if uint32(T) <= uint32(as) {
		goto aM
	}
	aW = cr + as*136
w:
	at = aW
aN:
	if at == 0 {
		goto N
	}
	ba = *(*int64)(unsafe.Add(a, uint32(at)))
	if ba != -1 {
		goto aO
	}
	cs = 8
aP:
	de = *(*int64)(unsafe.Add(a, uint32(at+cs)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	cu = ct & 3
	switch cu + -1 {
	default:
	case 1, 2:
		goto aQ
	}
	cv = b + 41
	cw = int32(uint32(ct) >> 2)
aR:
	d7 = Fn281(m, l1, de, cv, cw)
	a = m.M
	u = b + 244
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch d8&3 + -1 {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d9
	e0 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(u))) = e0
x:
	e2 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(P))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(cc))) = e7
	ef = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = ef
	cC = -1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(eg)
	V = b + 120
	Fn275(m, b+16, l1, V, V)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bb = *(*int64)(unsafe.Add(a, uint32(V)))
	if bb == -1 {
		goto aU
	}
	if 1 < uint64(bb) {
		goto aV
	}
	cD = 0
aW:
	switch cD {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		goto aZ
	default:
	case 4:
		goto a0
	}
a:
	if cu != 3 {
		goto y
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(c))) = 72340172838076673
	X = en ^ 3
	cG = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cG + -1
	if cG != 0 {
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	if eo != 0 {
		ep = *(*int32)(unsafe.Add(a, uint32(X+4)))
		Fn1868(m, ep)
		a = m.M
	}
	Fn1868(m, X)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = eh
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = ei
	cH = cd + -1
	if cH != 0 {
		Q = Q + 12
		cd = cH
		R = R + 64
		goto aD
	}
	cI = aT
	goto ak
z:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(t))) = cg
	goto v
h:
	C = Fn1864(m, 16)
	a = m.M
	if C != 0 {
		goto a1
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn27(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d3
	eV = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(t))) = eV
	goto v
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = ce ^ 3
	dZ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = dZ
a3:
	if 4294967293 < uint32(S) {
		goto a4
	}
	an = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if an == S {
		goto a5
	}
	cf = an
a6:
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cf
	if an != S {
		S = an
		goto a3
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cg = ce
	ch = d1
	ci = d0
	goto z
a4:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k != 0 {
		goto a7
	}
	ap = 1
	goto h
a5:
	cf = S + 1
	goto a6
a7:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = Fn1864(m, k)
	a = m.M
	if ao == 0 {
		goto a2
	}
	if k == 0 {
		ap = ao
		goto h
	}
	base.MemoryCopy(m, ao, d2, k)
	ap = ao
	goto h
a1:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	cg = C | 3
	ch = ap
	ci = k
	goto z
aM:
	Fn105(m, as, T, 1082752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn105(m, ar, T, 1088548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eZ = *(*int64)(unsafe.Add(a, uint32(cq)+120))
	if Z != eZ {
		aW = cp
		goto w
	}
	cr = cq
	as = cp
	goto aL
aJ:
	if a9&(a9<<1)&-9187201950435737472 != 0 {
		at = 0
		goto aN
	}
	co = cn + 8
	aq = (aq + co) & aV
	cn = co
	goto aH
aO:
	if 1 < uint64(ba) {
		goto a8
	}
	aX = 0
a9:
	if 5 <= uint32(aX) {
		goto M
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[8]))))
	cs = d4
	goto aP
a8:
	aX = base.I32_wrap_i64(ba) + -1
	goto a9
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cv = d6
	cw = d5
	goto aR
A:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	goto x
i:
	D = Fn1864(m, 16)
	a = m.M
	if D != 0 {
		goto ba
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ee
	e1 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(u))) = e1
	goto x
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = cx ^ 3
	ea = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	U = ea
bc:
	if 4294967293 < uint32(U) {
		goto bd
	}
	au = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if au == U {
		goto be
	}
	cy = au
bf:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cy
	if au != U {
		U = au
		goto bc
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = cx
	cA = ec
	cB = eb
	goto A
bd:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto bg
	}
	aw = 1
	goto i
be:
	cy = U + 1
	goto bf
bg:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = Fn1864(m, l)
	a = m.M
	if av == 0 {
		goto bb
	}
	if l == 0 {
		aw = av
		goto i
	}
	base.MemoryCopy(m, av, ed, l)
	aw = av
	goto i
ba:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	cz = D | 3
	cA = aw
	cB = l
	goto A
aU:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	cE = 3
	if ej&cE != cE {
		goto a
	}
	aZ = b + 136
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 16843009
	ek = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 72340172838076673
	W = ek ^ 3
	cF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cF + -1
	if cF != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if el == 0 {
		goto bh
	}
	em = *(*int32)(unsafe.Add(a, uint32(W+4)))
	Fn1867(m, em)
	a = m.M
bh:
	Fn1867(m, W)
	a = m.M
	goto a
a0:
	Fn392(m, b+128)
	a = m.M
	goto a
aZ:
	Fn394(m, b+128)
	a = m.M
	goto a
aY:
	Fn392(m, b+128)
	a = m.M
	goto a
aX:
	Fn337(m, V)
	a = m.M
	goto a
aV:
	cD = base.I32_wrap_i64(bb) + -1
	goto aW
}
func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cW, b, i, az, aA, cX, bf, cY, aB, bg, bh, bi, T, bj, aC, bk int32
	var cZ, aD, c0, bl, c1, bm, aE, c2, j, c3, bn, c4, c5, c6, c7, c8 int32
	var e, aF, c, bo, bp, c9, bq, da, br, aG, bs, bt, db, dc, U, y int32
	var bu, bv, bw, bx, z, by, bz, dd, de, df, dg, V, W, aH, aI, aJ int32
	var bA, bB, bC, bD, bE, bF, aK, bG, bH, bI, dh, bJ, bK, J, K, A int32
	var bL, bM, aL, bN, bO, di, bP, bQ, aM, bR, bS, B, X, dj, Y, dk int32
	var dl, dm, bT, bU, aN, dn, aO, C, aP, bV, bW, bX, do, s, bY, aQ int32
	var bZ, b0, dp, aR, b1, b2, dq, b3, dr, aS, ds, aT, dt, aU, b4, b5 int32
	var b6, du, aV, Z, b7, b8, dv, aW, b9, ca, dw, cb, dx, aX, dy, aY int32
	var dz, aZ, a0, cc, dA, cd, dB, dC, L, ce, dD, dE, dF, cf, t, dG int32
	var dH, cg, a1, dI, N, aa, ch, dJ, dK, k, dL, ab, dM, ac, D, ci int32
	var cj, ck, E, dN, cl, dO, dP, cm, cn, dQ, ad, dR, a2, co, cp, cq int32
	var ae, cr, cs, ct, cu, cv, dS, cw, dT, dU, dV, F, a3, a4, dW, u int32
	var d, dX, dY, cx, a5, dZ, O, af, cy, d0, d1, l, d2, ag, d3, ah int32
	var G, cz, cA, cB, v, d4, n, o, d5, cC, cD, ai, d6, aj, ak, d7 int32
	var p, d8, d9, al, ea, q, eb, ec, am, ed, an, ao, w, f, ee, ef int32
	var cE, a6, eg, ap, eh, x, a7, cF, ei, cG, a8, cH, ej, ek, el, em int32
	var en, cI, eo, g, P, ep, eq, aq, er, ar, es, cJ, cK, et, as, eu int32
	var cL, ev, ew, Q, ex, at, au, ey, cM, R, S, r, H, I, ez, cN int32
	var eA, av, eB, cO, eC, eD, aw, a9, ba int32
	var h, bb, bc, cP, cQ, ax, eE, cR, eF, cS, eG, eH, eI, eJ, bd, be int64
	var cT, cU, ay, eK, cV, eL, eM, eN, eO, eP, eQ, eR int64
	cW = m.G0
	b = cW - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 2147483647 <= uint32(az) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = az + 1
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	if h != -1 {
		goto C
	}
	bf = 8
D:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if cY == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bb = *(*int64)(unsafe.Add(a, uint32(l2+bf)))
	bg = 656542357
	bh = (base.I32_rotl(base.I32_wrap_i64(bb)*bg, int32(5)) ^ base.I32_wrap_i64(int64(uint64(bb)>>32))) * bg
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = aB & bh
	bj = 0
E:
	bc = *(*int64)(unsafe.Add(a, uint32(bi+T)))
	cP = bc ^ base.I64_extend_i32_u(int32(uint32(bh)>>25))*72340172838076673
	cQ = (cP ^ -1) & (cP + -72340172838076673) & -9187201950435737472
	if cQ == 0 {
		goto F
	}
	ax = cQ
G:
	aC = bi - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ax)))>>3)+T)&aB<<4
	eE = *(*int64)(unsafe.Add(a, uint32(aC+-16)))
	if bb == eE {
		goto H
	}
	cR = (ax + -1) & ax
	if base.B2i32(cR == 0) == 0 {
		ax = cR
		goto G
	}
F:
	if base.B2i32(bc&(bc<<1)&-9187201950435737472 == 0) == 0 {
		goto j
	}
	bk = bj + 8
	T = (T + bk) & aB
	bj = bk
	goto E
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9
	m.G0 = b + 64
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eD = m.G0
	aw = eD - 16
	m.G0 = aw
	*(*int64)(unsafe.Add(a, uint32(aw))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(aw+15)
	Fn92(m, 1050220, aw, 1094540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eR = *(*int64)(unsafe.Add(a, uint32(l2+S)))
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	cN = ez + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN == 0 {
		goto a
	}
	Fn772(m, b+8, R, eR, r, H)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	if av == 0 {
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	cO = eB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto l
	}
	Fn367(m, b+48)
	a = m.M
l:
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = eC + 1
	a9 = r
	ba = H
	goto f
I:
	ex = Fn791(m, l1, l2+8)
	a = m.M
	at = Fn1865(m, 12)
	a = m.M
	if at != 0 {
		goto J
	}
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ew = m.G0
	Q = ew - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 1094652
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 27
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 1099376
	Fn1601(m, Q+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = Fn1865(m, 20)
	a = m.M
	if w == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	if ao == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ee != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	cE = ef + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if a6 != eg {
		goto n
	}
	ap = f + 84
	eh = m.G0
	x = eh - 16
	m.G0 = x
	a7 = 4
	cF = *(*int32)(unsafe.Add(a, uint32(ap)))
	ei = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cG = cF << 1
	if uint32(a7) < uint32(cG) {
		goto M
	}
	a8 = a7
N:
	cH = 4
	Fn433(m, x+a7, cF, ei, a8, cH, cH)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ej != 1 {
		goto O
	}
	ek = *(*int32)(unsafe.Add(a, uint32(x)+8))
	el = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn27(m, ek, el)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn1632(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ed = m.G0
	an = ed - 16
	m.G0 = an
	*(*int64)(unsafe.Add(a, uint32(an))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(an+15)
	Fn92(m, 1050220, an, 1094636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ec = m.G0
	am = ec - 16
	m.G0 = am
	*(*int64)(unsafe.Add(a, uint32(am))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(am+15)
	Fn92(m, 1050220, am, 1094620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ea = m.G0
	q = ea - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 95
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1095788
	eb = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(eb)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1095836
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn1631(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d9 = m.G0
	al = d9 - 16
	m.G0 = al
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(al+15)
	Fn92(m, 1050220, al, 1094468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if 1 < uint64(h) {
		goto W
	}
	aA = 0
X:
	if 5 <= uint32(aA) {
		goto V
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[8]))))
	bf = cX
	goto D
W:
	aA = base.I32_wrap_i64(h) + -1
	goto X
j:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = az
	if h == -1 {
		goto I
	}
	bm = base.I32_wrap_i64(h)
	if 1 < uint64(h) {
		goto Y
	}
	aE = 0
Z:
	switch aE {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	case 4:
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(62))<<32 | base.I64_extend_i32_u(b+44)
	c2 = m.G0
	j = c2 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1094500
	c3 = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(c3)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1094524
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(aC+-4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+-8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	bl = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bl
	if bl == 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c1 + -1
	a9 = aD
	ba = cZ
	goto f
e:
	if 1 < uint64(h) {
		goto g
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+112)))
	switch d5 + -1 {
	case 0:
		goto ad
	default:
	case 2, 7, 8:
		goto ae
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	d6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if d6 != 0 {
		goto k
	}
	aj = ai + 8
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = -1
	ak = ai + 12
	switch aE {
	case 0:
		R = ak
		S = 80
		r = n
		H = o
		I = aj
		goto b
	case 1, 4:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	default:
	}
	d7 = m.G0
	p = d7 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 95
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1095788
	d8 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(d8)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1095836
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn1631(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+112)))
	if dW == 5 {
		goto ai
	}
	n = a3
	o = a4
	goto e
aj:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dR == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	co = 656542357
	cp = (base.I32_rotl(base.I32_wrap_i64(bd)*co, int32(5)) ^ base.I32_wrap_i64(int64(uint64(bd)>>32))) * co
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	ae = a2 & cp
	cr = 0
ak:
	be = *(*int64)(unsafe.Add(a, uint32(cq+ae)))
	cT = be ^ base.I64_extend_i32_u(int32(uint32(cp)>>25))*72340172838076673
	cU = (cT ^ -1) & (cT + -72340172838076673) & -9187201950435737472
	if cU == 0 {
		goto al
	}
	ay = cU
am:
	cs = cq - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ay)))>>3)+ae)&a2<<4
	eK = *(*int64)(unsafe.Add(a, uint32(cs+-16)))
	if bd == eK {
		goto an
	}
	cV = (ay + -1) & ay
	if base.B2i32(cV == 0) == 0 {
		ay = cV
		goto am
	}
al:
	if base.B2i32(be&(be<<1)&-9187201950435737472 == 0) == 0 {
		goto p
	}
	ct = cr + 8
	ae = (ae + ct) & a2
	cr = ct
	goto ak
ac:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+52)))
	switch cl&3 + -1 {
	default:
	case 1, 2:
		goto ao
	}
	cm = int32(uint32(cl) >> 2)
	cn = l2 + 53
ap:
	dQ = Fn281(m, l1, eJ, cn, cm)
	a = m.M
	ad = Fn1865(m, 12)
	a = m.M
	if ad == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dQ
	*(*int64)(unsafe.Add(a, uint32(ad))) = 4294967297
	n = ad
	o = 1082368
	goto e
ab:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Fn691(m, b+48, cS, c7, c8)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2147483647 <= uint32(aF) {
		goto U
	}
	c = l2 + 52
	bo = aF + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+60))
	c9 = Fn265(m, bp, b+48)
	a = m.M
	if c9 != 0 {
		br = bo
		aG = bp
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	Fn690(m, l1, cS, c)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2147483646 < uint32(bq) {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+60))
	br = bq + 1
	aG = da
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	bt = bs & 3
	switch bt + -1 {
	default:
	case 1, 2:
		goto ar
	}
	U = b + 48 | 1
	y = int32(uint32(bs) >> 2)
as:
	if uint32(y) < 4 {
		J = 0
		K = U
		A = y
		goto q
	}
	bu = y + -4
	bv = int32(uint32(bu)>>2) + 1
	bw = bv & 3
	if uint32(bu) < 12 {
		bB = 0
		bC = U
		bD = y
		goto at
	}
	bx = 0
	z = U
	by = y
	bz = bv & 2147483644
au:
	dd = *(*int32)(unsafe.Add(a, uint32(z+12)))
	de = *(*int32)(unsafe.Add(a, uint32(z+8)))
	df = *(*int32)(unsafe.Add(a, uint32(z+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	V = 5
	W = 656542357
	aH = (dd ^ base.I32_rotl((de^base.I32_rotl((df^base.I32_rotl((dg^base.I32_rotl(bx, V))*W, V))*W, V))*W, V)) * W
	aI = by + -16
	aJ = z + 16
	bA = bz + -4
	if bA != 0 {
		bx = aH
		z = aJ
		by = aI
		bz = bA
		goto au
	}
	if bw == 0 {
		J = aH
		K = aJ
		A = aI
		goto q
	}
	bB = aH
	bC = aJ
	bD = aI
at:
	bE = bB
	bF = bw
	aK = bC
	bG = bD
av:
	bH = bG + -4
	bI = aK + 4
	dh = *(*int32)(unsafe.Add(a, uint32(aK)))
	bJ = (dh ^ base.I32_rotl(bE, int32(5))) * 656542357
	bK = bF + -1
	if bK != 0 {
		bE = bJ
		bF = bK
		aK = bI
		bG = bH
		goto av
	}
	J = bJ
	K = bI
	A = bH
q:
	if A == 0 {
		aN = J
		goto r
	}
	bL = A & 3
	if bL != 0 {
		goto aw
	}
	aM = J
	bR = K
ax:
	if uint32(A) < 4 {
		aN = aM
		goto r
	}
	bS = aM
	B = bR
ay:
	X = 5
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Y = 656542357
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	bT = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(bS, X)^dj)*Y, X)^dk)*Y, X)^dl)*Y, X) ^ dm) * Y
	bU = B + 4
	if bU != K+A {
		bS = bT
		B = bU
		goto ay
	}
	aN = bT
r:
	dn = *(*int32)(unsafe.Add(a, uint32(aG)+776))
	aO = (base.I32_rotl(aN, int32(5)) ^ 255) * 656542357
	if int32(uint32(dn)>>(uint(aO)%32))&1 == 0 {
		goto c
	}
	C = aG + 8 + aO&31*24
	aP = 5
az:
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if bV == 2 {
		goto aA
	}
	switch bV {
	default:
	case 1:
		goto aB
	}
	aV = b + 48
	Z = C + 8
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	b8 = b7 & 3
	switch b8 + -1 {
	default:
	case 1, 2:
		goto aC
	}
	aW = int32(uint32(b7) >> 2)
aD:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ca = b9 & 3
	switch ca + -1 {
	default:
	case 1, 2:
		goto aE
	}
	cb = int32(uint32(b9) >> 2)
aF:
	if aW == cb {
		goto aG
	}
	aZ = 0
s:
	if aZ == 0 {
		goto c
	}
	a0 = Z
aH:
	cc = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = dA + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if cd == 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if bt != 3 {
		goto t
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	L = dC ^ 3
	ce = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ce + -1
	if ce != 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(L)))
	if dD != 0 {
		dE = *(*int32)(unsafe.Add(a, uint32(L+4)))
		Fn1868(m, dE)
		a = m.M
	}
	Fn1868(m, L)
	a = m.M
t:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cf = -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dF + cf
	t = b + 48
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch dG&3 + cf {
	default:
	case 1:
		goto aI
	case 2:
		goto aJ
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dH
	eG = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(t))) = eG
u:
	E = Fn1865(m, 24)
	a = m.M
	if E == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dB
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967297
	eI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = eI
	dN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = dN
	n = E
	o = 1082344
	goto e
aa:
	bn = l2 + 40
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+40)))
	if c4 == 5 {
		goto v
	}
	if bm&1 == 0 {
		goto v
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eF != 0 {
		goto aj
	}
v:
	Fn694(m, b+32, l1, bn)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = c5
	a4 = c6
	goto o
Y:
	aE = bm + -1
	goto Z
ar:
	db = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	U = dc
	y = db
	goto as
aw:
	bM = J
	aL = K
	bN = bL
aK:
	bO = aL + 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bP = (base.I32_rotl(bM, int32(5)) ^ di) * 656542357
	bQ = bN + -1
	if bQ != 0 {
		bM = bP
		aL = bO
		bN = bQ
		goto aK
	}
	aM = bP
	bR = bO
	goto ax
aA:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = int32(uint32(aO) >> (uint(aP) % 32))
	du = *(*int32)(unsafe.Add(a, uint32(b5)+776))
	if int32(uint32(du)>>(uint(b6)%32))&1 != 0 {
		C = b5 + b6&31*24 + 8
		aP = aP + 5
		goto az
	}
	goto c
aB:
	bW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	if bX == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	s = do
	bY = bX << 4
aL:
	aQ = b + 48
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	b0 = bZ & 3
	switch b0 + -1 {
	default:
	case 1, 2:
		goto aM
	}
	aR = int32(uint32(bZ) >> 2)
aN:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	b2 = b1 & 3
	switch b2 + -1 {
	default:
	case 1, 2:
		goto aO
	}
	b3 = int32(uint32(b1) >> 2)
aP:
	if aR == b3 {
		goto aQ
	}
	aU = 0
w:
	if aU != 0 {
		a0 = s
		goto aH
	}
	b4 = bY + -16
	if b4 == 0 {
		goto c
	}
	s = s + 16
	bY = b4
	goto aL
aM:
	dp = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aR = dp
	goto aN
aO:
	dq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b3 = dq
	goto aP
aQ:
	switch b0 + -1 {
	default:
	case 1, 2:
		goto aR
	}
	aS = b + 49
aS:
	switch b2 + -1 {
	default:
	case 1, 2:
		goto aT
	}
	aT = s + 1
aU:
	if aS != aT {
		goto aV
	}
	aU = 1
	goto w
aR:
	dr = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aS = dr
	goto aS
aT:
	ds = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aT = ds
	goto aU
aV:
	dt = Fn1848(m, aS, aT, aR)
	a = m.M
	aU = base.B2i32(dt == 0)
	goto w
aC:
	dv = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = dv
	goto aD
aE:
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cb = dw
	goto aF
aG:
	switch b8 + -1 {
	default:
	case 1, 2:
		goto aW
	}
	aX = b + 49
aX:
	switch ca + -1 {
	default:
	case 1, 2:
		goto aY
	}
	aY = C + 9
aZ:
	if aX != aY {
		goto a0
	}
	aZ = 1
	goto s
aW:
	dx = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aX = dx
	goto aX
aY:
	dy = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aY = dy
	goto aZ
a0:
	dz = Fn1848(m, aX, aY, aW)
	a = m.M
	aZ = base.B2i32(dz == 0)
	goto s
x:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	goto u
h:
	D = Fn1864(m, 16)
	a = m.M
	if D != 0 {
		goto a1
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn27(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dM
	eH = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(t))) = eH
	goto u
aJ:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = cg ^ 3
	dI = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	N = dI
a3:
	if 4294967293 < uint32(N) {
		goto a4
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if aa == N {
		goto a5
	}
	ch = aa
a6:
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ch
	if aa != N {
		N = aa
		goto a3
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = cg
	cj = dK
	ck = dJ
	goto x
a4:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto a7
	}
	ac = 1
	goto h
a5:
	ch = N + 1
	goto a6
a7:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = Fn1864(m, k)
	a = m.M
	if ab == 0 {
		goto a2
	}
	if k == 0 {
		ac = ab
		goto h
	}
	base.MemoryCopy(m, ab, dL, k)
	ac = ab
	goto h
a1:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	ci = D | 3
	cj = ac
	ck = k
	goto x
ao:
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	cm = dO
	cn = dP
	goto ap
an:
	cu = cs + -8
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	dS = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = dS + 1
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if cw == 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(cu)))
	Fn694(m, b+24, l1, bn)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = Fn1865(m, 20)
	a = m.M
	if F == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = dT
	*(*int64)(unsafe.Add(a, uint32(F))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = dU
	a3 = F
	a4 = 1082440
	goto o
p:
	Fn80(m, 1070412, 43, 1094484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	u = b + 48
	d = l2 + 100
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch dX&3 + -1 {
	default:
	case 1:
		goto a8
	case 2:
		goto a9
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dY
	eL = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(u))) = eL
y:
	v = Fn1865(m, 28)
	a = m.M
	if v == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	eN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eN
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d4
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = a3
	n = v
	o = 1082320
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	goto y
i:
	G = Fn1864(m, 16)
	a = m.M
	if G != 0 {
		goto ba
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d3
	eM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(u))) = eM
	goto y
a9:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = cx ^ 3
	dZ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	O = dZ
bc:
	if 4294967293 < uint32(O) {
		goto bd
	}
	af = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if af == O {
		goto be
	}
	cy = af
bf:
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cy
	if af != O {
		O = af
		goto bc
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = cx
	cA = d1
	cB = d0
	goto z
bd:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 0 {
		goto bg
	}
	ah = 1
	goto i
be:
	cy = O + 1
	goto bf
bg:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = Fn1864(m, l)
	a = m.M
	if ag == 0 {
		goto bb
	}
	if l == 0 {
		ah = ag
		goto i
	}
	base.MemoryCopy(m, ag, d2, l)
	ah = ag
	goto i
ba:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	cz = G | 3
	cA = ah
	cB = l
	goto z
ae:
	cD = 1
	if h != 1 {
		ao = cD
		goto d
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eP == 0 {
		ao = cD
		goto d
	}
	goto g
ad:
	cC = 0
	if h != 1 {
		ao = cC
		goto d
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eO != 0 {
		goto g
	}
	ao = cC
	goto d
ah:
	R = ak
	S = 8
	r = n
	H = o
	I = aj
	goto b
ag:
	R = ak
	S = 72
	r = n
	H = o
	I = aj
	goto b
af:
	R = ak
	S = 32
	r = n
	H = o
	I = aj
	goto b
bh:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = -1
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	cJ = es + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ == 0 {
		goto a
	}
	cK = 1082416
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	Fn772(m, b+16, P+12, eQ, g, cK)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = et
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	if as == 0 {
		goto A
	}
	eu = *(*int32)(unsafe.Add(a, uint32(as)))
	cL = eu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cL
	if cL != 0 {
		goto A
	}
	Fn367(m, b+48)
	a = m.M
A:
	ev = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ev + 1
	a9 = g
	ba = cK
	goto f
L:
	er = m.G0
	ar = er - 16
	m.G0 = ar
	*(*int64)(unsafe.Add(a, uint32(ar))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(ar+15)
	Fn92(m, 1050220, ar, 1094572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = Fn1865(m, 20)
	a = m.M
	if g == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	P = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ep = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if ep == 0 {
		goto bi
	}
	eq = m.G0
	aq = eq - 16
	m.G0 = aq
	*(*int64)(unsafe.Add(a, uint32(aq))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(aq+15)
	Fn92(m, 1050220, aq, 1094556)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	en = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(en+a6<<2))) = w
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = a6 + cI
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eo + cI
	goto m
M:
	a8 = cG
	goto N
O:
	em = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a8
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = em
	m.G0 = x + 16
	goto n
J:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ex
	*(*int64)(unsafe.Add(a, uint32(at))) = 4294967297
	au = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ey = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if ey != 0 {
		goto k
	}
	cM = 8
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = -1
	R = au + 12
	S = cM
	r = at
	H = 1082392
	I = au + cM
	goto b
}
func Fn442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bY, b, bZ, b0, f, ak, al, am, b1, g, b2, J, an, ao, ap, aq int32
	var ar, as, at, b3, b4, au, K, av, aw, ax, ay, az, b5, L, aA, b6 int32
	var aB, b7, N, b8, h, O, aC, aD, aE, aF, aG, aH, aI, b9, ca, aJ int32
	var P, aK, aL, aM, aN, aO, cb, Q, aP, cc, aQ, cd, R, aR, ce, S int32
	var cf, i, cg, j, ch, ci, k, aS, T, cj, l, aT, aU, U, aV, ck int32
	var n, aW, aX, cl, o, V, cm, p, cn, q, co, cp, cq, y, W, aY int32
	var cr, r, aZ, a0, X, d, z, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, Y, bb, bc, cs, ct, cu, cv, cw, cx, cy, bd, be, Z, A, aa int32
	var ab, cz, ac, bf, B, bg, bh, cA, s, t, e, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, cB, cC, cD, cE, cF int32
	var cG, cH, by, bz, ad, ae, bA, cI, cJ, cK, u, bB, cL, v, bC, bD int32
	var bE, C, cM, w, cN, x, c int32
	var bF, bG, af, D, bH, ag, E, F, bI, ah, bJ, ai, G, bK, aj, H int64
	var I, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX float64
	bY = m.G0
	b = bY - 48
	m.G0 = b
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch bZ {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	}
	Fn1735(m, b+40, l1, 1088075, 4)
	a = m.M
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if b0 == 255 {
		c = 0
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return c
n:
	Fn1735(m, b+40, l1, 1088097, 1)
	a = m.M
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cN == 255 {
		goto o
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	x = Fn1864(m, 20)
	a = m.M
	if x != 0 {
		goto p
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if V == 0 {
		C = y
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W == 0 {
		C = y
		goto b
	}
	aY = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = W
	aZ = base.B2i32(W != aY)
	a0 = V
	X = y
	d = cr
	z = aY
q:
	if aZ&1 == 0 {
		goto r
	}
	if z == 0 {
		goto s
	}
	A = z
	aa = d
	ab = r
t:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(A)+402)))
	if uint32(cz) <= uint32(aa) {
		goto u
	}
	s = A
	t = aa
	e = ab
v:
	if e != 0 {
		goto w
	}
	ad = t + 1
	ae = s
d:
	if X&1 != 0 {
		goto x
	}
	bA = s + t*12
	cI = *(*int32)(unsafe.Add(a, uint32(bA+276)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bA+272)))
	if X&65280 == 256 {
		goto e
	}
	Fn1735(m, b+40, l1, 1088081, 1)
	a = m.M
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cK == 255 {
		goto e
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto y
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	y = 0
	goto c
j:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cq = Fn443(m, l1, co, cp)
	a = m.M
	c = cq
	goto a
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn1735(m, b+40, l1, 1088080, 1)
	a = m.M
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cm == 255 {
		goto A
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	p = Fn1864(m, 20)
	a = m.M
	if p != 0 {
		goto B
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn1735(m, b+40, l1, 1088079, 1)
	a = m.M
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cj == 255 {
		goto C
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto D
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch b2 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(af) < 10000 {
		K = 20
		E = af
		goto G
	}
	J = 20
	D = af
H:
	an = b + J
	ao = -4
	bH = 10000
	ag = base.I64_div_u_s(D, bH)
	ap = base.I32_wrap_i64(D - ag*bH)
	aq = 65535
	ar = 100
	as = base.I32_div_u_s(ap&aq, ar)
	at = 1
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(at)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(an+ao))) = uint16(b3)
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32((ap-as*ar)&aq<<(uint(at)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(an+-2))) = uint16(b4)
	au = J + ao
	if 99999999 < uint64(D) {
		J = au
		D = ag
		goto H
	}
	K = au
	E = ag
G:
	if uint64(E) <= 99 {
		L = K
		F = E
		goto I
	}
	av = K + -2
	aw = base.I32_wrap_i64(E)
	ax = 65535
	ay = 100
	az = base.I32_div_u_s(aw&ax, ay)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32((aw-az*ay)&ax<<1)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(b+av))) = uint16(b5)
	L = av
	F = base.I64_extend_i32_u(az)
I:
	if uint64(F) < 10 {
		goto J
	}
	aA = L + -2
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)<<1)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(b+aA))) = uint16(b6)
	N = aA
K:
	Fn1735(m, b+40, l1, b+N, 20-N)
	a = m.M
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if b8 == 255 {
		c = 0
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto L
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ak != 0 {
		goto M
	}
	al = 1088066
N:
	if ak != 0 {
		goto O
	}
	am = 5
P:
	Fn1735(m, b+40, l1, al, am)
	a = m.M
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if b1 == 255 {
		c = 0
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto Q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c = f
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto R
M:
	al = 1088071
	goto N
O:
	am = 4
	goto P
S:
	c = g
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto S
F:
	bX = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(base.I64_reinterpret_f64(bX)<<1) < 18437736874454810624 {
		goto T
	}
	Fn1735(m, b+40, l1, 1088075, 4)
	a = m.M
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cg == 255 {
		c = 0
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto U
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bJ = ah >> 63
	ai = ah ^ bJ - bJ
	if uint64(ai) < 10000 {
		P = 20
		H = ai
		goto V
	}
	O = 20
	G = ai
W:
	aC = b + O
	aD = -4
	bK = 10000
	aj = base.I64_div_u_s(G, bK)
	aE = base.I32_wrap_i64(G - aj*bK)
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	aI = 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(aI)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(aC+aD))) = uint16(b9)
	ca = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<(uint(aI)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(aC+-2))) = uint16(ca)
	aJ = O + aD
	if 99999999 < uint64(G) {
		O = aJ
		G = aj
		goto W
	}
	P = aJ
	H = aj
V:
	if uint64(H) <= 99 {
		Q = P
		I = H
		goto X
	}
	aK = P + -2
	aL = base.I32_wrap_i64(H)
	aM = 65535
	aN = 100
	aO = base.I32_div_u_s(aL&aM, aN)
	cb = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<1)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(b+aK))) = uint16(cb)
	Q = aK
	I = base.I64_extend_i32_u(aO)
X:
	if uint64(I) < 10 {
		goto Y
	}
	aP = Q + -2
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)<<1)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(b+aP))) = uint16(cc)
	R = aP
Z:
	if -1 < ah {
		S = R
		goto aa
	}
	aR = R + -1
	ce = 45
	*(*uint8)(unsafe.Add(a, uint32(b+aR))) = uint8(ce)
	S = aR
aa:
	Fn1735(m, b+40, l1, b+S, 20-S)
	a = m.M
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cf == 255 {
		c = 0
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto ab
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aB = L + -1
	b7 = base.I32_wrap_i64(F) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+aB))) = uint8(b7)
	N = aB
	goto K
ac:
	c = h
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto ac
Y:
	aQ = Q + -1
	cd = base.I32_wrap_i64(I) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+aQ))) = uint8(cd)
	R = aQ
	goto Z
ad:
	c = i
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto ad
T:
	ch = Fn1521(m, bX, b)
	a = m.M
	Fn1735(m, b+40, l1, b, ch)
	a = m.M
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ci == 255 {
		c = 0
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto ae
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	c = j
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto af
ag:
	c = k
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto ag
C:
	if T == 0 {
		goto n
	}
	aT = Fn442(m, aS, l1)
	a = m.M
	if aT != 0 {
		c = aT
		goto a
	}
	if T == 1 {
		goto f
	}
	aU = 24
	U = aS + aU
	aV = T*aU + -24
ah:
	Fn1735(m, b+40, l1, 1088081, 1)
	a = m.M
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ck == 255 {
		goto ai
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto aj
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	c = l
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto ak
f:
	Fn1735(m, b+40, l1, 1088097, 1)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cl == 255 {
		c = 0
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	o = Fn1864(m, 20)
	a = m.M
	if o != 0 {
		goto al
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	goto f
ai:
	aW = Fn442(m, U, l1)
	a = m.M
	if aW != 0 {
		c = aW
		goto a
	}
	aX = aV + -24
	if aX != 0 {
		U = U + 24
		aV = aX
		goto ah
	}
	goto am
an:
	c = n
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto an
ao:
	c = o
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto ao
A:
	if V != 0 {
		y = 256
		goto c
	}
	Fn1735(m, b+40, l1, 1088064, 1)
	a = m.M
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cn == 255 {
		goto z
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	q = Fn1864(m, 20)
	a = m.M
	if q != 0 {
		goto ap
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	c = p
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto aq
ar:
	c = q
	goto a
ap:
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto ar
b:
	if C&1 != 0 {
		goto as
	}
	if C&768 != 0 {
		goto at
	}
	c = 0
	goto a
au:
	C = bD
	goto b
av:
	bC = Fn442(m, s+t*24, l1)
	a = m.M
	if bC != 0 {
		c = bC
		goto a
	}
	bD = 512
	bE = a0 + -1
	if bE != 0 {
		r = 0
		aZ = 1
		a0 = bE
		X = bD
		d = ad
		z = ae
		goto q
	}
	goto au
x:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a1 = 0
	if d == a1 {
		Z = r
		goto g
	}
	a2 = d & 7
	if a2 == 0 {
		ba = d
		Y = r
		goto aw
	}
	a3 = d
	a4 = r
	a5 = a2
ax:
	a6 = -1
	a7 = a3 + a6
	a8 = *(*int32)(unsafe.Add(a, uint32(a4)+408))
	a9 = a5 + a6
	if a9 != 0 {
		a3 = a7
		a4 = a8
		a5 = a9
		goto ax
	}
	ba = a7
	Y = a8
aw:
	if uint32(d) < 8 {
		Z = Y
		goto g
	}
	bb = ba
	bc = Y
ay:
	cs = *(*int32)(unsafe.Add(a, uint32(bc)+408))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+408))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+408))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+408))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+408))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+408))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+408))
	bd = *(*int32)(unsafe.Add(a, uint32(cy)+408))
	be = bb + -8
	if be != 0 {
		bb = be
		bc = bd
		goto ay
	}
	Z = bd
g:
	A = Z
	aa = a1
	ab = 0
	goto t
az:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ac = A
	bf = ab
aA:
	B = *(*int32)(unsafe.Add(a, uint32(ac)+264))
	if B == 0 {
		goto az
	}
	bg = bf + 1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+400)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(B)+402)))
	if uint32(cA) <= uint32(bh) {
		ac = B
		bf = bg
		goto aA
	}
	s = B
	t = bh
	e = bg
	goto v
w:
	bi = s + t<<2 + 412
	bj = e & 7
	if bj != 0 {
		goto aB
	}
	bs = bi
	bt = e
	bu = z
aC:
	bv = 0
	if uint32(e) < 8 {
		ad = bv
		ae = bu
		goto d
	}
	bw = bs
	bx = bt
aD:
	cB = *(*int32)(unsafe.Add(a, uint32(bw)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+408))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+408))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+408))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+408))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+408))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+408))
	by = *(*int32)(unsafe.Add(a, uint32(cH)+408))
	bz = bx + -8
	if bz != 0 {
		bw = by + 408
		bx = bz
		goto aD
	}
	ad = bv
	ae = by
	goto d
aB:
	bk = bi
	bl = e
	bm = bj
aE:
	bn = -1
	bo = bl + bn
	bp = *(*int32)(unsafe.Add(a, uint32(bk)))
	bq = bp + 408
	br = bm + bn
	if br != 0 {
		bk = bq
		bl = bo
		bm = br
		goto aE
	}
	bs = bq
	bt = bo
	bu = bp
	goto aC
e:
	bB = Fn443(m, l1, cJ, cI)
	a = m.M
	if bB != 0 {
		c = bB
		goto a
	}
	Fn1735(m, b+40, l1, 1088096, 1)
	a = m.M
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cL == 255 {
		goto av
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto aF
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	c = u
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto aG
aH:
	c = v
	goto a
aF:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto aH
as:
	Fn92(m, 1083036, 81, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1735(m, b+40, l1, 1088064, 1)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cM == 255 {
		c = 0
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	w = Fn1864(m, 20)
	a = m.M
	if w != 0 {
		goto aI
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	c = w
	goto a
aI:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto aJ
o:
	c = 0
	goto a
aK:
	c = x
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto aK
}
func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, d, k, r, I, l, J, s, t, u, f, v, n, w, K int32
	var o, L, x, N, O, P, Q, c, e, R, S, y, z, T, g, U int32
	var A, V, W, h, X, i, B, C int32
	var p, q, D, E, j, Y, F, G int64
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2147483647 <= uint32(k) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if I == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))))
	p = *(*int64)(unsafe.Add(a, uint32(l2+J)))
	s = 656542357
	t = (base.I32_rotl(base.I32_wrap_i64(p)*s, int32(5)) ^ base.I32_wrap_i64(int64(uint64(p)>>32))) * s
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = l & t
	v = 0
f:
	q = *(*int64)(unsafe.Add(a, uint32(u+f)))
	D = q ^ base.I64_extend_i32_u(int32(uint32(t)>>25))*72340172838076673
	E = (D ^ -1) & (D + -72340172838076673) & -9187201950435737472
	if E == 0 {
		goto g
	}
	j = E
h:
	n = u - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(j)))>>3)+f)&l<<4
	Y = *(*int64)(unsafe.Add(a, uint32(n+-16)))
	if p == Y {
		goto i
	}
	F = (j + -1) & j
	if base.B2i32(F == 0) == 0 {
		j = F
		goto h
	}
g:
	if base.B2i32(q&(q<<1)&-9187201950435737472 == 0) == 0 {
		goto a
	}
	w = v + 8
	f = (f + w) & l
	v = w
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 32
	return
j:
	Fn1632(m, 24, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G0
	i = X - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(i+15)
	Fn92(m, 1050220, i, 1094860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))))
	G = *(*int64)(unsafe.Add(a, uint32(l2+O)))
	Fn792(m, b+16, l1, l2)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = Fn1865(m, 24)
	a = m.M
	if c == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	e = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	y = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y == 0 {
		goto c
	}
	z = 1082560
	Fn772(m, b+8, e+12, G, c, z)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	A = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto d
	}
	Fn367(m, b+24)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V + 1
	B = z
	C = c
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	o = *(*int32)(unsafe.Add(a, uint32(n+-8)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	x = L + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	if x == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + -1
	B = K
	C = o
	goto b
k:
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(h+15)
	Fn92(m, 1050220, h, 1094876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, u, g, e, v, b, h, w, x, i, j, d, k, l, y int32
	var n, o, z, p, q, f, r, s, A int32
	var B int64
	t = m.G0
	c = t - 16
	m.G0 = c
	Fn683(m, c+8, l1, l2)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	g = 3
	if u&g != g {
	} else {
		e = l1 + 24
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16843009
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e))) = 72340172838076673
		b = v ^ 3
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + -1
		if h != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(b)))
			if w == 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn1867(m, x)
				a = m.M
			}
			Fn1867(m, b)
			a = m.M
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
	} else {
		d = i
		k = j
		for {
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			y = *(*int32)(unsafe.Add(a, uint32(l)))
			n = y + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = n
			if n != 0 {
			} else {
				Fn367(m, d)
				a = m.M
			}
			o = k + -1
			if o != 0 {
				d = d + 8
				k = o
				continue
			}
			break
			break
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
	} else {
		Fn1867(m, i)
		a = m.M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q == 0 {
	} else {
		f = p
		r = q
		for {
			Fn333(m, f)
			a = m.M
			s = r + -1
			if s != 0 {
				f = f + 40
				r = s
				continue
			}
			break
			break
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A == 0 {
	} else {
		Fn1867(m, p)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = c + 16
	return
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, d, k, t, u, v, w, h, x, i, y, z, A, B, j int32
	var l, n, C, o, K, L, c, p, D, N, E, q, O, e, F, P int32
	var Q, R, G, H int32
	var f, r, I, g, S, T, s int64
	J = m.G0
	b = J - 144
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d {
	case 0:
		l = 0
		goto b
	case 1:
		goto c
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = 656542357
	u = (base.I32_rotl(base.I32_wrap_i64(f)*t, int32(5)) ^ base.I32_wrap_i64(int64(uint64(f)>>32))) * t
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = k & u
	x = 0
d:
	r = *(*int64)(unsafe.Add(a, uint32(v+h)))
	I = r ^ base.I64_extend_i32_u(int32(uint32(u)>>25))*72340172838076673
	g = (I ^ -1) & (I + -72340172838076673) & -9187201950435737472
e:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(v-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(g)))>>3)+h)&k<<2+-4)))
	if uint32(d) <= uint32(i) {
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(w+i*136)+120))
	if f != S {
		g = (g + -1) & g
		goto e
	}
	B = w
	j = i
h:
	if uint32(d) <= uint32(j) {
		goto i
	}
	l = B + j*136
b:
	n = l
j:
	if n == 0 {
		goto k
	}
	C = 24
	o = b + C
	Fn788(m, o, n)
	a = m.M
	Fn275(m, b+16, l1, o, o)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = Fn1865(m, C)
	a = m.M
	if c == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	p = b + 24
	s = *(*int64)(unsafe.Add(a, uint32(p)))
	if s == -1 {
		goto m
	}
	if 1 < uint64(s) {
		goto n
	}
	D = 0
o:
	switch D {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	case 4:
		goto s
	}
a:
	G = c
	H = 1082584
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 144
	return
l:
	Fn1632(m, 24, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn789(m, b+8, l3, l4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = R
	H = 1093420
	goto t
i:
	Fn105(m, j, d, 1082752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn105(m, i, d, 1088548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int64)(unsafe.Add(a, uint32(A)+120))
	if f != T {
		l = z
		goto b
	}
	B = A
	j = z
	goto h
f:
	if r&(r<<1)&-9187201950435737472 != 0 {
		n = 0
		goto j
	}
	y = x + 8
	h = (h + y) & k
	x = y
	goto d
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	E = 3
	if N&E != E {
		goto a
	}
	q = b + 40
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16843009
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = 72340172838076673
	e = O ^ 3
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F + -1
	if F != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn1867(m, Q)
	a = m.M
u:
	Fn1867(m, e)
	a = m.M
	goto a
s:
	Fn392(m, b+32)
	a = m.M
	goto a
r:
	Fn394(m, b+32)
	a = m.M
	goto a
q:
	Fn392(m, b+32)
	a = m.M
	goto a
p:
	Fn337(m, p)
	a = m.M
	goto a
n:
	D = base.I32_wrap_i64(s) + -1
	goto o
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var hY, b, hZ, h0, aZ, dv, h1, a0, h2, a1, a2, b3, h3, a3, V, n int32
	var h4, h5, dw, b4, h6, ax, a4, dx, h7, h8, u, h9, a5, ia, a6, ag int32
	var dy, dz, dA, ah, ib, a7, h, c, dB, b5, b6, b7, dC, dD, dE, W int32
	var j, ai, ay, ic, id, dF, b8, ie, ig, ih, ii, ij, az, ik, a8, a9 int32
	var X, dG, ba, bb, o, il, im, dH, b9, in, aA, bc, dI, io, ip, v int32
	var iq, bd, ir, be, aj, dJ, dK, dL, ca, dM, dN, dO, cb, dP, dQ, dR int32
	var cc, cd, ce, dS, is, it, dT, iu, aB, dU, iv, iw, dV, dW, dX, dY int32
	var s, bf, aC, cf, dZ, d0, d1, d2, bg, d3, bh, d4, d5, d6, d7, bi int32
	var cg, ch, ak, ix, iy, d8, iz, d9, ci, iA, aD, ea, iB, iC, eb, iD int32
	var iE, k, cj, iF, bj, iG, iH, bk, iI, aE, ec, bl, iJ, e, bm, ed int32
	var ck, iK, iL, ee, ef, cl, eg, eh, iM, iN, iO, iP, ei, cm, iQ, ej int32
	var ek, iR, al, iS, bn, iT, el, iU, bo, iV, iW, bp, cn, iX, iY, co int32
	var cp, iZ, i0, i1, i2, bq, em, en, i3, i4, cq, eo, ep, i5, w, cr int32
	var i6, x, i7, i8, eq, i9, y, er, ja, z, cs, jb, A, es, et, eu int32
	var ev, jc, jd, je, jf, Y, i, jg, jh, d, ct, ew, ji, jj, jk, ex int32
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, ey, jv, jw, jx, aF, cu int32
	var ez, eA, eB, eC, br, eD, bs, eE, eF, eG, eH, bt, cv, cw, cx, aG int32
	var jy, cy, jz, eI, cz, jA, am, jB, aH, eJ, bu, aI, eK, eL, jC, eM int32
	var cA, aJ, Z, jD, cB, cC, eN, eO, eP, bv, eQ, eR, eS, jE, eT, eU int32
	var jF, bw, aa, an, jG, B, bx, eV, cD, eW, cE, cF, eX, eY, eZ, e0 int32
	var jH, by, e1, e2, e3, jI, e4, jJ, cG, jK, e5, e6, e7, jL, e8, jM int32
	var aK, e9, jN, fa, C, cH, fb, cI, cJ, fc, cK, fd, cL, fe, ff, cM int32
	var fg, fh, fi, jO, fj, fk, fl, jP, jQ, fm, D, fn, cN, aL, jR, cO int32
	var jS, ao, jT, aM, fo, bz, aN, fp, fq, jU, fr, cP, jV, jW, jX, cQ int32
	var cR, cS, fs, ft, fu, ap, jY, fv, jZ, aO, fw, j0, j1, fx, j2, fy int32
	var j3, j4, fz, fA, fB, aq, j5, fC, j6, aP, fD, j7, j8, fE, j9, ka int32
	var fF, kb, fG, E, cT, fH, cU, cV, fI, cW, fJ, cX, fK, fL, cY, fM int32
	var fN, fO, kc, fP, fQ, fR, kd, ke, fS, kf, cZ, ar, kg, l, kh, ki int32
	var fT, kj, kk, fU, c0, kl, km, kn, ko, kp, kq, aQ, ab, kr, c1, c2 int32
	var fV, fW, fX, bA, fY, fZ, f0, ks, f1, f2, kt, bB, ac, bC, F, bD int32
	var f3, c3, f4, c4, c5, f5, f6, f7, f8, ku, bE, f9, ga, gb, kv, gc int32
	var kw, c6, kx, gd, ge, gf, ky, gg, kz, kA, kB, kC, ad, p, kD, kE int32
	var gh, c7, kF, aR, bF, gi, kG, kH, G, kI, bG, kJ, bH, as, gj, gk int32
	var gl, ae, q, kK, kL, gm, c8, kM, aS, bI, gn, kN, kO, H, kP, bJ int32
	var kQ, bK, at, gp, gq, gr, gs, gt, r, kR, kS, kT, I, kU, gu, kV int32
	var J, gv, kW, K, gw, kX, L, gx, kY, N, gy, kZ, O, gz, k0, P int32
	var gA, k1, Q, k2, gB, c9, da, gC, gD, gE, gF, db, gG, gH, k3, gI int32
	var bL, R, bM, dc, gJ, dd, de, gK, gL, gM, gN, k4, bN, gO, gP, k5 int32
	var gQ, k6, df, gR, gS, gT, k7, gU, k8, k9, la, lb, au, gV, gW, dg int32
	var gX, lc, gY, dh, ld, aT, gZ, le, lf, lg, lh, g0, g1, li, t, g2 int32
	var g3, di, lj, lk, av, ll, g4, g5, lm, ln, S, af, lo, lp, g6, dj int32
	var lq, aU, bO, g7, lr, ls, T, lt, bP, lu, bQ, aw, g8, g9, ha, hb int32
	var bR, aV, hc, aW, hd, dk, U, lv, he, hf, bS, hg, hh, lw, hi, hj int32
	var f, g int32
	var lx, ly, lz, lA, hk, lB, lC, lD, lE, lF, lG, lH, bT, dl, hl, aX int64
	var lI, lJ, dm, lK, lL, lM, lN, lO, lP, lQ, lR, hm, hn, ho, hp, hq int64
	var lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, l9, ma int64
	var mb, mc, md, me, mf, bU, dn, hr, aY, mg, mh, do, mi, bV, hs, dp int64
	var ht, hu, bW, mj, hv, mk, ml, mm, mn, mo, mp, mq, mr, ms, hw, mt int64
	var hx, hy, mu, mv, dq, mw, hz, hA, bX, mx, my, mz, dr, mA, hB, hC int64
	var bY, mB, mC, mD, bZ, hD, ds, hE, hF, b0, mE, hG, mF, mG, mH, mI int64
	var mJ, mK, mL, hH, mM, hI, hJ, mN, mO, mP, mQ, mR, mS, hK, hL, hM int64
	var hN, hO, hP, hQ, b1, dt, hR, hS, b2, mT, hT, mU, hU, mV, hV, hW int64
	var mW, du, hX, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7 int64
	hY = m.G0
	b = hY - 432
	m.G0 = b
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch hZ {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aC {
	case 0:
		cg = 0
		goto s
	case 1:
		goto ac
	default:
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dZ = 656542357
	d0 = (base.I32_rotl(base.I32_wrap_i64(bT)*dZ, int32(5)) ^ base.I32_wrap_i64(int64(uint64(bT)>>32))) * dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = cf & d0
	d3 = 0
ad:
	dl = *(*int64)(unsafe.Add(a, uint32(d1+bg)))
	hl = dl ^ base.I64_extend_i32_u(int32(uint32(d0)>>25))*72340172838076673
	aX = (hl ^ -1) & (hl + -72340172838076673) & -9187201950435737472
ae:
	if aX == 0 {
		goto af
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d1-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aX)))>>3)+bg)&cf<<2+-4)))
	if uint32(aC) <= uint32(bh) {
		goto ag
	}
	lI = *(*int64)(unsafe.Add(a, uint32(d2+bh*136)+120))
	if bT != lI {
		aX = (aX + -1) & aX
		goto ae
	}
	d7 = d2
	bi = bh
ah:
	if uint32(aC) <= uint32(bi) {
		goto ai
	}
	cg = d7 + bi*136
s:
	ch = cg
aj:
	if ch == 0 {
		goto ak
	}
	ak = b + 96
	Fn788(m, ak, ch)
	a = m.M
	Fn275(m, b, l1, ak, ak)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	dm = *(*int64)(unsafe.Add(a, uint32(ak)))
	if dm == -1 {
		goto al
	}
	if 1 < uint64(dm) {
		goto am
	}
	d8 = 0
an:
	switch d8 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
	case 4:
		goto ar
	}
d:
	f = ix
	g = iy
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 432
	return
t:
	bS = W
	hg = c
as:
	hh = *(*int32)(unsafe.Add(a, uint32(bS)))
	lw = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = lw + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	if hi != 0 {
		goto at
	}
	Fn367(m, bS)
	a = m.M
at:
	hj = hg + -1
	if hj != 0 {
		bS = bS + 8
		hg = hj
		goto as
	}
	Fn1868(m, W)
	a = m.M
	f = he
	g = hf
	goto a
au:
	Fn1632(m, 44, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn34(m, 8, hb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1632(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	af = b + 296
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch lo&3 + -1 {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	}
	lp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = lp
	mX = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(af))) = mX
u:
	if c != 0 {
		goto az
	}
	dk = 8
v:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	U = Fn1865(m, 44)
	a = m.M
	if U == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = 4294967297
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = m7
	lv = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = lv
	f = 1082464
	g = U
	goto a
c:
	g0 = 32
	g1 = b + g0
	li = m.G0
	t = li - 144
	m.G0 = t
	hX = *(*int64)(unsafe.Add(a, uint32(l2+g0)))
	g2 = Fn280(m, l1, hX)
	a = m.M
	if g2 == 0 {
		goto aA
	}
	g3 = 24
	di = t + g3
	Fn788(m, di, g2)
	a = m.M
	Fn275(m, t+16, l1, di, di)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	lk = *(*int32)(unsafe.Add(a, uint32(t)+16))
	av = Fn1864(m, g3)
	a = m.M
	if av == 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = hX
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = lk
	*(*int64)(unsafe.Add(a, uint32(av))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = lj
	Fn282(m, t+24)
	a = m.M
	g4 = av
	g5 = 1082584
aC:
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(g1))) = g4
	m.G0 = t + 144
	lm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = Fn1865(m, 28)
	a = m.M
	if S == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = ln
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(S))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = lm
	f = 1082488
	g = S
	goto a
aD:
	lg = *(*int32)(unsafe.Add(a, uint32(d)))
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(ey))))
	if lg^1701869669|(lh^29795) == 0 {
		goto b
	}
	goto c
w:
	dg = b + 96
	du = *(*int64)(unsafe.Add(a, uint32(dg)))
	if du == -1 {
		goto aE
	}
	if 1 < uint64(du) {
		goto aF
	}
	gX = 0
aG:
	switch gX {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	default:
	case 4:
		goto aK
	}
e:
	he = gV
	hf = gW
	goto t
aL:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b1 = *(*int64)(unsafe.Add(a, uint32(l)+80))
	gB = 656542357
	c9 = (base.I32_rotl(base.I32_wrap_i64(b1)*gB, int32(5)) ^ base.I32_wrap_i64(int64(uint64(b1)>>32))) * gB
	da = int32(uint32(c9) >> 25)
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	gE = c9
	gF = 0
aN:
	db = gE & gD
	dt = *(*int64)(unsafe.Add(a, uint32(gC+db)))
	hR = dt ^ base.I64_extend_i32_u(da)*72340172838076673
	hS = (hR ^ -1) & (hR + -72340172838076673) & -9187201950435737472
	if hS == 0 {
		goto aO
	}
	b2 = hS
aP:
	gG = gC - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(b2)))>>3)+db)&gD<<4
	mT = *(*int64)(unsafe.Add(a, uint32(gG+-16)))
	if mT == b1 {
		gR = gG
		goto x
	}
	hT = (b2 + -1) & b2
	if base.B2i32(hT == 0) == 0 {
		b2 = hT
		goto aP
	}
aO:
	if base.B2i32(dt&(dt<<1)&-9187201950435737472 == 0) == 0 {
		goto aQ
	}
	gH = gF + 8
	gE = db + gH
	gF = gH
	goto aN
i:
	k2 = Fn689(m, b+96, W, c, l1)
	a = m.M
	gV = 1088876
	gW = k2
	goto w
aR:
	gA = 0
	k1 = m.G0
	Q = k1 - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = gA
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gA
	hQ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = hQ | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = hQ | base.I64_extend_i32_u(Q+12)
	Fn92(m, 1048832, Q+16, 1094588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn1632(m, 168, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gz = 4
	k0 = m.G0
	P = k0 - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = gz
	hP = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = hP | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = hP | base.I64_extend_i32_u(P+12)
	Fn92(m, 1048832, P+16, 1094828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	gy = 3
	kZ = m.G0
	O = kZ - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gy
	hO = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = hO | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = hO | base.I64_extend_i32_u(O+12)
	Fn92(m, 1048832, O+16, 1094812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	gx = 2
	kY = m.G0
	N = kY - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = gx
	hN = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = hN | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = hN | base.I64_extend_i32_u(N+12)
	Fn92(m, 1048832, N+16, 1094796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	gw = 4
	kX = m.G0
	L = kX - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = gw
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = gw
	hM = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = hM | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = hM | base.I64_extend_i32_u(L+12)
	Fn92(m, 1048832, L+16, 1094732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	gv = 3
	kW = m.G0
	K = kW - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = gv
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = gv
	hL = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = hL | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = hL | base.I64_extend_i32_u(K+12)
	Fn92(m, 1048832, K+16, 1094716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	gu = 2
	kV = m.G0
	J = kV - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = gu
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gu
	hK = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = hK | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = hK | base.I64_extend_i32_u(J+12)
	Fn92(m, 1048832, J+16, 1094700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(b+232)
	kT = m.G0
	I = kT - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 1049967
	kU = 1
	*(*uint16)(unsafe.Add(a, uint32(I)+28)) = uint16(kU)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 1097208
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = I + 12
	Fn1631(m, I+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn34(m, 4, dO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn34(m, 8, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn34(m, 4, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn34(m, 4, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+112)))
	if kh != 4 {
		goto g
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if ki != 4 {
		goto g
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	switch fT&3 + -1 {
	default:
	case 1, 2:
		goto bi
	}
	fU = int32(uint32(fT) >> 2)
	c0 = l + 45
bj:
	if fU != 5 {
		goto g
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c0)))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c0+4))))
	if kl^1332047471|(km^102) != 0 {
		goto g
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if kn != 1 {
		goto g
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l)+60))
	Fn694(m, b+72, l1, ko)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = b + 96
	ab = l1 + 76
	bZ = *(*int64)(unsafe.Add(a, uint32(l)+80))
	kr = m.G0
	c1 = kr - 16
	m.G0 = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fV = 656542357
	fW = (base.I32_rotl(base.I32_wrap_i64(bZ)*fV, int32(5)) ^ base.I32_wrap_i64(int64(uint64(bZ)>>32))) * fV
	hD = base.I64_extend_i32_u(fW)
	fX = *(*int32)(unsafe.Add(a, uint32(ab)))
	bA = c2 & fW
	fY = 0
bk:
	ds = *(*int64)(unsafe.Add(a, uint32(fX+bA)))
	hE = ds ^ int64(uint64(hD)>>25)*72340172838076673
	hF = (hE ^ -1) & (hE + -72340172838076673) & -9187201950435737472
	if hF == 0 {
		goto bl
	}
	b0 = hF
bm:
	fZ = fX - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(b0)))>>3)+bA)&c2<<4
	mE = *(*int64)(unsafe.Add(a, uint32(fZ+-16)))
	if mE == bZ {
		goto bn
	}
	hG = (b0 + -1) & b0
	if base.B2i32(hG == 0) == 0 {
		b0 = hG
		goto bm
	}
bl:
	if base.B2i32(ds&(ds<<1)&-9187201950435737472 == 0) == 0 {
		goto bo
	}
	f0 = fY + 8
	bA = (bA + f0) & c2
	fY = f0
	goto bk
bp:
	if c == 0 {
		goto aR
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+uint32(_consts[10]))))
	bU = *(*int64)(unsafe.Add(a, uint32(h+jx)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aF {
	case 0:
		cv = 0
		goto y
	case 1:
		goto bq
	default:
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ez = 656542357
	eA = (base.I32_rotl(base.I32_wrap_i64(bU)*ez, int32(5)) ^ base.I32_wrap_i64(int64(uint64(bU)>>32))) * ez
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = cu & eA
	eD = 0
br:
	dn = *(*int64)(unsafe.Add(a, uint32(eB+br)))
	hr = dn ^ base.I64_extend_i32_u(int32(uint32(eA)>>25))*72340172838076673
	aY = (hr ^ -1) & (hr + -72340172838076673) & -9187201950435737472
bs:
	if aY == 0 {
		goto bt
	}
	bs = *(*int32)(unsafe.Add(a, uint32(eB-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aY)))>>3)+br)&cu<<2+-4)))
	if uint32(aF) <= uint32(bs) {
		goto bu
	}
	mg = *(*int64)(unsafe.Add(a, uint32(eC+bs*136)+120))
	if bU != mg {
		aY = (aY + -1) & aY
		goto bs
	}
	eH = eC
	bt = bs
bv:
	if uint32(aF) <= uint32(bt) {
		goto bw
	}
	cv = eH + bt*136
y:
	cw = cv
bx:
	if cw == 0 {
		goto by
	}
	Fn788(m, b+96, cw)
	a = m.M
	do = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if do == -1 {
		goto i
	}
	if 1 < uint64(do) {
		goto bz
	}
	cx = 0
bA:
	switch cx {
	case 0:
		aG = b + 112
		goto z
	case 1, 2, 4:
		goto bB
	default:
		goto i
	}
A:
	if co != 7 {
		goto bC
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	i0 = *(*int32)(unsafe.Add(a, uint32(cp+3)))
	if iZ^1949973105|(i0^1953719668) == 0 {
		en = co
		goto bD
	}
bC:
	switch ay + -1 {
	default:
	case 1, 2:
		goto bE
	}
	bq = l2 + 5
	em = int32(uint32(ai) >> 2)
bF:
	if em != 11 {
		goto B
	}
	lO = *(*int64)(unsafe.Add(a, uint32(bq)))
	lP = *(*int64)(unsafe.Add(a, uint32(bq+3)))
	if lO^5725327905873607281|(lP^7305804308060267892) != 0 {
		goto B
	}
	en = bq
bD:
	switch ay + -1 {
	default:
	case 1, 2:
		goto bG
	}
	cq = l2 + 5
	eo = int32(uint32(ai) >> 2)
bH:
	if eo != 11 {
		goto bI
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(cq)))
	lR = *(*int64)(unsafe.Add(a, uint32(cq+3)))
	if lQ^5725327905873607281|(lR^7305804308060267892) == 0 {
		goto bJ
	}
bI:
	switch c {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	if uint32(c) <= 2 {
		goto aZ
	}
	if c == 3 {
		goto aY
	}
	Fn279(m, b+232, h+120)
	a = m.M
	if uint32(c) <= 4 {
		goto aX
	}
	Fn279(m, b+272, h+160)
	a = m.M
	if c == 5 {
		goto bM
	}
	Fn279(m, b+96, h+200)
	a = m.M
	Fn694(m, b+24, l1, h)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	es = i8
	et = h + 40
	eu = h + 80
	ev = i7
bN:
	Fn694(m, b+16, l1, et)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn694(m, b+8, l1, eu)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = Fn1865(m, 40)
	a = m.M
	if Y == 0 {
		goto aT
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(Y))) = lW
	Fn693(m, b+392, l1)
	a = m.M
	lX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lZ
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l9
	i = Fn1865(m, 168)
	a = m.M
	if i == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = je
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = jf
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = jc
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = jd
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = es
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	base.MemoryCopy(m, i+32, b+312, int32(108))
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = 8
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = 1
	he = 1082536
	hf = i
	goto t
bO:
	iX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	co = iX
	cp = iY
	goto A
bP:
	co = int32(uint32(ai) >> 2)
	cp = l2 + 5
	goto A
aa:
	ih = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn694(m, b+48, l1, ih)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+48))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if az != 0 {
		goto bQ
	}
	dX = 0
	dY = 4
bR:
	s = Fn1865(m, 56)
	a = m.M
	if s == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = dX
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = dY
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ii
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ij
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 8
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	bf = Fn1865(m, 12)
	a = m.M
	if bf == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = s + 8
	*(*int64)(unsafe.Add(a, uint32(bf))) = 4294967297
	f = 1092480
	g = bf
	goto a
Z:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if c == 0 {
		W = 4
		goto bS
	}
	dB = c << 3
	b5 = Fn1865(m, dB)
	a = m.M
	if b5 == 0 {
		goto bc
	}
	b6 = h
	b7 = b5
	dC = c
bT:
	dD = 40
	Fn694(m, b+dD, l1, b6)
	a = m.M
	lA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b7))) = lA
	dE = dC + -1
	if dE != 0 {
		b6 = b6 + dD
		b7 = b7 + 8
		dC = dE
		goto bT
	}
	W = b5
bS:
	j = l2 + 4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ay = ai & 3
	switch ay + -1 {
	default:
	case 1, 2:
		goto bU
	}
	dF = int32(uint32(ai) >> 2)
	b8 = l2 + 5
bV:
	if dF != 6 {
		goto bW
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b8)))
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(b8+4))))
	if ie^1769173857|(ig^28263) == 0 {
		goto bp
	}
bW:
	switch ay + -1 {
	default:
		goto bP
	case 1, 2:
		goto bO
	}
Y:
	V = b + 96
	n = l2 + 4
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch h4&3 + -1 {
	default:
	case 1:
		goto bX
	case 2:
		goto bY
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h5
	lx = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(V))) = lx
C:
	ah = Fn1865(m, 56)
	a = m.M
	if ah == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967297
	lz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(ah)+12)) = lz
	ib = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ib
	a7 = Fn1865(m, 12)
	a = m.M
	if a7 == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ah + 8
	*(*int64)(unsafe.Add(a, uint32(a7))) = 4294967297
	f = 1092480
	g = a7
	goto a
X:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if a0 != 0 {
		goto bZ
	}
	b3 = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(h1)
	h3 = Fn768(m, b+96)
	a = m.M
	a3 = Fn1865(m, 12)
	a = m.M
	if a3 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = h3
	*(*int64)(unsafe.Add(a, uint32(a3))) = 4294967297
	f = 1092480
	g = a3
	goto a
W:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	aZ = Fn1865(m, 12)
	a = m.M
	if aZ == 0 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 4294967297
	if h0&1 != 0 {
		goto b0
	}
	dv = 2
b1:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = dv
	f = 1092480
	g = aZ
	goto a
b0:
	dv = 10
	goto b1
bZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	a1 = a0 << 2
	a2 = Fn1865(m, a1)
	a = m.M
	if a2 == 0 {
		goto bg
	}
	if a1 == 0 {
		b3 = a2
		goto D
	}
	base.MemoryCopy(m, a2, h2, a1)
	b3 = a2
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	goto C
j:
	ag = Fn1864(m, 16)
	a = m.M
	if ag != 0 {
		goto b2
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn27(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	ia = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ia
	ly = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(V))) = ly
	goto C
bY:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	b4 = dw ^ 3
	h6 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	ax = h6
b4:
	if 4294967293 < uint32(ax) {
		goto b5
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if a4 == ax {
		goto b6
	}
	dx = a4
b7:
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = dx
	if a4 != ax {
		ax = a4
		goto b4
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = dw
	dz = h8
	dA = h7
	goto E
b5:
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if u != 0 {
		goto b8
	}
	a6 = 1
	goto j
b6:
	dx = ax + 1
	goto b7
b8:
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a5 = Fn1864(m, u)
	a = m.M
	if a5 == 0 {
		goto b3
	}
	if u == 0 {
		a6 = a5
		goto j
	}
	base.MemoryCopy(m, a5, h9, u)
	a6 = a5
	goto j
b2:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ag))) = u
	dy = ag | 3
	dz = a6
	dA = u
	goto E
bU:
	ic = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	id = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dF = ic
	b8 = id
	goto bV
bQ:
	ik = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a8 = az * 24
	a9 = Fn1865(m, a8)
	a = m.M
	if a9 == 0 {
		goto bb
	}
	X = b + 104
	dG = az
	ba = 0
	bb = ik
b9:
	if a8 == ba {
		goto ca
	}
	hk = *(*int64)(unsafe.Add(a, uint32(bb)))
	o = bb + 8
	il = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch il&3 + -1 {
	default:
	case 1:
		goto cb
	case 2:
		goto cc
	}
	im = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = im
	lB = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(X))) = lB
F:
	ca = a9 + ba
	*(*int64)(unsafe.Add(a, uint32(ca))) = hk
	lD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(ca)+16)) = lE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hk
	dM = 24
	dN = dG + -1
	if dN != 0 {
		dG = dN
		ba = ba + dM
		bb = bb + dM
		goto b9
	}
ca:
	dO = az << 2
	cb = Fn1865(m, dO)
	a = m.M
	if cb == 0 {
		goto ba
	}
	dP = b + 104
	dQ = 0
	dR = dQ
	cc = dQ
	cd = cb
cd:
	ce = a9 + cc
	lF = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lH
	dS = Fn791(m, l1, b+96)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(dS)))
	if is == -1 {
		goto f
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	dT = 3
	if it&dT != dT {
		goto G
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(dP))) = 72340172838076673
	aB = iu ^ 3
	dU = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dU + -1
	if dU != 0 {
		goto G
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if iv != 0 {
		iw = *(*int32)(unsafe.Add(a, uint32(aB+4)))
		Fn1868(m, iw)
		a = m.M
	}
	Fn1868(m, aB)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(cd))) = dS
	dV = dR + 1
	dW = cc + 24
	if a8 != dW {
		dR = dV
		cc = dW
		cd = cd + 4
		goto cd
	}
	Fn1868(m, a9)
	a = m.M
	dX = dV
	dY = cb
	goto bR
H:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(X))) = dJ
	goto F
k:
	aj = Fn1864(m, 16)
	a = m.M
	if aj != 0 {
		goto ce
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn27(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	ir = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ir
	lC = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(X))) = lC
	goto F
cc:
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	b9 = dH ^ 3
	in = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aA = in
cg:
	if 4294967293 < uint32(aA) {
		goto ch
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	if bc == aA {
		goto ci
	}
	dI = bc
cj:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = dI
	if bc != aA {
		aA = bc
		goto cg
	}
	io = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dJ = dH
	dK = ip
	dL = io
	goto H
ch:
	v = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if v != 0 {
		goto ck
	}
	be = 1
	goto k
ci:
	dI = aA + 1
	goto cj
ck:
	iq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bd = Fn1864(m, v)
	a = m.M
	if bd == 0 {
		goto cf
	}
	if v == 0 {
		be = bd
		goto k
	}
	base.MemoryCopy(m, bd, iq, v)
	be = bd
	goto k
ce:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	dJ = aj | 3
	dK = be
	dL = v
	goto H
ak:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch eb&3 + -1 {
	default:
	case 1, 2:
		goto cl
	}
	k = l2 + 5
	cj = int32(uint32(eb) >> 2)
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cj
	switch cj + -3 {
	case 0:
		goto cn
	case 1:
		goto co
	case 2:
		goto cp
	default:
		goto h
	case 9:
		goto cq
	}
ai:
	Fn105(m, bi, aC, 1082752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn105(m, bh, aC, 1088548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lJ = *(*int64)(unsafe.Add(a, uint32(d6)+120))
	if bT != lJ {
		cg = d5
		goto s
	}
	d7 = d6
	bi = d5
	goto ah
af:
	if dl&(dl<<1)&-9187201950435737472 != 0 {
		ch = 0
		goto aj
	}
	d4 = d3 + 8
	bg = (bg + d4) & cf
	d3 = d4
	goto ad
al:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	d9 = 3
	if iz&d9 != d9 {
		goto d
	}
	ci = b + 112
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = 16843009
	iA = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = 72340172838076673
	aD = iA ^ 3
	ea = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = ea + -1
	if ea != 0 {
		goto d
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if iB == 0 {
		goto cr
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	Fn1867(m, iC)
	a = m.M
cr:
	Fn1867(m, aD)
	a = m.M
	goto d
ar:
	Fn392(m, b+104)
	a = m.M
	goto d
aq:
	Fn394(m, b+104)
	a = m.M
	goto d
ap:
	Fn392(m, b+104)
	a = m.M
	goto d
ao:
	Fn337(m, ak)
	a = m.M
	goto d
am:
	d8 = base.I32_wrap_i64(dm) + -1
	goto an
cl:
	iD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = iE
	cj = iD
	goto cm
cq:
	lM = *(*int64)(unsafe.Add(a, uint32(k)))
	lN = int64(*(*uint32)(unsafe.Add(a, uint32(k+8))))
	if base.B2i32(lM^6085615858749160049|(lN^1701011826) == 0) == 0 {
		goto h
	}
	cn = Fn1865(m, 8)
	a = m.M
	if cn == 0 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(cn))) = 4294967297
	f = 1097224
	g = cn
	goto a
cn:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	el = k + 2
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if (iT^28233|(iU^116))&65535 != 0 {
		goto cs
	}
	bo = Fn1865(m, 12)
	a = m.M
	if bo == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(bo))) = 4294967297
	f = 1092480
	g = bo
	goto a
ct:
	iI = *(*int32)(unsafe.Add(a, uint32(k)))
	if iI != 1819242306 {
		goto h
	}
	aE = Fn1865(m, 8)
	a = m.M
	if aE == 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(aE))) = 8589934602
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	ec = b + 272
	bl = b + 96
	iJ = m.G0
	e = iJ - 32
	m.G0 = e
	bm = Fn1864(m, 396)
	a = m.M
	if bm == 0 {
		goto cu
	}
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+392)) = ed
	*(*int64)(unsafe.Add(a, uint32(bm))) = 4294967297
	ck = Fn1864(m, 8)
	a = m.M
	if ck == ed {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(ck))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ck
	iK = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(bl)))
	ee = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if ee == ef {
		goto cw
	}
	cl = ee
cx:
	eg = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = eg
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = eh
	Fn268(m, e+24, e+28)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	iN = Fn291(m, e+16)
	a = m.M
	Fn664(m, e, iN, iM, eh, eg)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(e)))
	if iO&1 != 0 {
		goto cy
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = iP + 1
l:
	ek = cl + 4
	if ek != ef {
		cl = ek
		goto cx
	}
cw:
	if iK == 0 {
		goto cz
	}
	Fn1867(m, iL)
	a = m.M
cz:
	iR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = iR
	lK = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(ec))) = lK
	m.G0 = e + 32
	al = Fn1865(m, 56)
	a = m.M
	if al == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(al))) = 4294967297
	lL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = lL
	iS = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = iS
	bn = Fn1865(m, 12)
	a = m.M
	if bn == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = al + 8
	*(*int64)(unsafe.Add(a, uint32(bn))) = 4294967297
	f = 1092480
	g = bn
	goto a
cp:
	iG = *(*int32)(unsafe.Add(a, uint32(k)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if iG^1936482662|(iH^101) != 0 {
		goto h
	}
	bk = Fn1865(m, 12)
	a = m.M
	if bk == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(bk))) = 4294967297
	f = 1092480
	g = bk
	goto a
co:
	iF = *(*int32)(unsafe.Add(a, uint32(k)))
	if iF != 1702195828 {
		goto ct
	}
	bj = Fn1865(m, 12)
	a = m.M
	if bj == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(bj))) = 4294967297
	f = 1092480
	g = bj
	goto a
cv:
	Fn34(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	Fn34(m, 4, 396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ei&7 != 0 {
		goto l
	}
	cm = ei + -8
	iQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	ej = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ej
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cm
	if ej != 0 {
		goto l
	}
	Fn244(m, e+28)
	a = m.M
	goto l
cs:
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if (iV^24910|(iW^116))&65535 != 0 {
		goto h
	}
	bp = Fn1865(m, 12)
	a = m.M
	if bp == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(bp))) = 4294967297
	f = 1092480
	g = bp
	goto a
B:
	switch ay + -1 {
	default:
	case 1, 2:
		goto cA
	}
	d = l2 + 5
	ct = int32(uint32(ai) >> 2)
cB:
	switch ct + -2 {
	case 0:
		goto cC
	case 1:
		goto cD
	case 2:
		goto cE
	case 3:
		goto cF
	case 4:
		goto cG
	case 5:
		goto cH
	default:
		goto c
	case 7:
		goto cI
	case 10:
		goto cJ
	}
bE:
	i1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bq = i2
	em = i1
	goto bF
bG:
	i3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cq = i4
	eo = i3
	goto bH
cK:
	if uint32(c) <= 2 {
		goto aW
	}
	Fn279(m, b+232, h+80)
	a = m.M
	if c == 3 {
		goto aV
	}
	Fn279(m, b+272, h+120)
	a = m.M
	if uint32(c) <= 4 {
		goto aU
	}
	Fn279(m, b+96, h+160)
	a = m.M
	es = 0
	et = h
	eu = h + 40
	ev = en
	goto bN
cL:
	cs = 1
	jb = m.G0
	A = jb - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cs
	hq = base.I64_extend_i32_u(cs) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = hq | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = hq | base.I64_extend_i32_u(A+12)
	Fn92(m, 1048832, A+16, 1094780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	er = 0
	ja = m.G0
	z = ja - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = er
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = er
	hp = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = hp | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = hp | base.I64_extend_i32_u(z+12)
	Fn92(m, 1048832, z+16, 1094764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	cr = 1
	i6 = m.G0
	x = i6 - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cr
	hn = base.I64_extend_i32_u(cr) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = hn | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = hn | base.I64_extend_i32_u(x+12)
	Fn92(m, 1048832, x+16, 1094684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ep = 0
	i5 = m.G0
	w = i5 - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ep
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ep
	hm = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = hm | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = hm | base.I64_extend_i32_u(w+12)
	Fn92(m, 1048832, w+16, 1094668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	switch c {
	case 0:
		goto cM
	case 1:
		goto cL
	default:
		goto cK
	}
bM:
	eq = 5
	i9 = m.G0
	y = i9 - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = eq
	ho = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ho | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ho | base.I64_extend_i32_u(y+12)
	Fn92(m, 1048832, y+16, 1094748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	jg = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = jh
	ct = jg
	goto cB
cG:
	ju = *(*int32)(unsafe.Add(a, uint32(d)))
	ey = d + 4
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(ey))))
	if ju^1769173857|(jv^28263) != 0 {
		goto aD
	}
	goto b
cE:
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	if jr == 1954047342 {
		goto b
	}
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if js == 1852139636 {
		goto b
	}
	jt = *(*int32)(unsafe.Add(a, uint32(d)))
	if jt != 1936745842 {
		goto c
	}
	goto b
cH:
	jp = *(*int32)(unsafe.Add(a, uint32(d)))
	jq = *(*int32)(unsafe.Add(a, uint32(d+3)))
	if jp^1819307369|(jq^1936025964) != 0 {
		goto c
	}
	goto b
cC:
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if jo != 29295 {
		goto c
	}
	goto b
cD:
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ex = d + 2
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if (jk^29801|(jl^101))&65535 == 0 {
		goto b
	}
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if (jm^28257|(jn^100))&65535 != 0 {
		goto c
	}
	goto b
cF:
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if ji^1332047471|(jj^102) != 0 {
		goto c
	}
	goto b
cJ:
	me = *(*int64)(unsafe.Add(a, uint32(d)))
	mf = int64(*(*uint32)(unsafe.Add(a, uint32(d+8))))
	if base.B2i32(me^8241963799409877357|(mf^1953390953) == 0) == 0 {
		goto c
	}
	goto b
cI:
	ma = *(*int64)(unsafe.Add(a, uint32(d)))
	ew = d + 8
	mb = int64(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if ma^7944752642447926113|(mb^121) == 0 {
		goto b
	}
	mc = *(*int64)(unsafe.Add(a, uint32(d)))
	md = int64(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if base.B2i32(mc^7800637454372070241|(md^108) == 0) == 0 {
		goto c
	}
	goto b
by:
	Fn80(m, 1070412, 43, 1094604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn105(m, bt, aF, 1082752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn105(m, bs, aF, 1088548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mh = *(*int64)(unsafe.Add(a, uint32(eG)+120))
	if bU != mh {
		cv = eF
		goto y
	}
	eH = eG
	bt = eF
	goto bv
bt:
	if dn&(dn<<1)&-9187201950435737472 != 0 {
		cw = 0
		goto bx
	}
	eE = eD + 8
	br = (br + eE) & cu
	eD = eE
	goto br
z:
	jy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if jy != 1 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	jz = *(*int32)(unsafe.Add(a, uint32(cy)))
	eI = jz + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = eI
	if eI == 0 {
		goto f
	}
	cz = b + 420
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	jB = m.G0
	aH = jB - 16
	m.G0 = aH
	if am != 0 {
		goto cN
	}
	cA = 4
I:
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cz))) = am
	m.G0 = aH + 16
	aJ = b + 272
	Z = l1 + 96
	bV = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	jD = m.G0
	cB = jD - 16
	m.G0 = cB
	cC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eN = 656542357
	eO = (base.I32_rotl(base.I32_wrap_i64(bV)*eN, int32(5)) ^ base.I32_wrap_i64(int64(uint64(bV)>>32))) * eN
	hs = base.I64_extend_i32_u(eO)
	eP = *(*int32)(unsafe.Add(a, uint32(Z)))
	bv = cC & eO
	eQ = 0
cO:
	dp = *(*int64)(unsafe.Add(a, uint32(eP+bv)))
	ht = dp ^ int64(uint64(hs)>>25)*72340172838076673
	hu = (ht ^ -1) & (ht + -72340172838076673) & -9187201950435737472
	if hu == 0 {
		goto cP
	}
	bW = hu
cQ:
	eR = eP - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bW)))>>3)+bv)&cC<<4
	mj = *(*int64)(unsafe.Add(a, uint32(eR+-16)))
	if mj == bV {
		goto cR
	}
	hv = (bW + -1) & bW
	if base.B2i32(hv == 0) == 0 {
		bW = hv
		goto cQ
	}
cP:
	if base.B2i32(dp&(dp<<1)&-9187201950435737472 == 0) == 0 {
		goto cS
	}
	eS = eQ + 8
	bv = (bv + eS) & cC
	eQ = eS
	goto cO
bB:
	aG = b + 104
	goto z
bz:
	cx = base.I32_wrap_i64(do) + -1
	goto bA
cT:
	Fn27(m, 4, eJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	eJ = am * 12
	bu = Fn1864(m, eJ)
	a = m.M
	if bu == 0 {
		goto cT
	}
	aI = 0
	eK = am
cU:
	if am*12 == aI {
		cA = bu
		goto I
	}
	Fn276(m, aH+4, jA+aI)
	a = m.M
	eL = bu + aI
	jC = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = jC
	mi = *(*int64)(unsafe.Add(a, uint32(aH)+4))
	*(*int64)(unsafe.Add(a, uint32(eL))) = mi
	eM = eK + -1
	if eM != 0 {
		aI = aI + 12
		eK = eM
		goto cU
	}
	cA = bu
	goto I
cV:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jF == 0 {
		goto cW
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mm
cX:
	bw = b + 232
	aa = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if aa == 0 {
		goto cY
	}
	mo = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	mp = *(*int64)(unsafe.Add(a, uint32(bw)))
	an = Fn1864(m, 28)
	a = m.M
	if an == 0 {
		goto cZ
	}
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = jG
	*(*int64)(unsafe.Add(a, uint32(an))) = 4294967297
	mq = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(an)+20)) = mq
	mr = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = mr
	B = *(*int32)(unsafe.Add(a, uint32(aa)))
	bx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eV = base.I32_wrap_i64(mp)
	cD = bx & eV
	ms = *(*int64)(unsafe.Add(a, uint32(B+cD)))
	hw = ms & -9187201950435737472
	if hw != 0 {
		hy = hw
		eX = cD
		goto c0
	}
	eW = cD
	cE = 8
c1:
	cF = (eW + cE) & bx
	mt = *(*int64)(unsafe.Add(a, uint32(B+cF)))
	hx = mt & -9187201950435737472
	if hx == 0 {
		eW = cF
		cE = cE + 8
		goto c1
	}
	hy = hx
	eX = cF
c0:
	eY = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(hy)))>>3) + eX) & bx
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(B+eY))))
	if eZ < 0 {
		by = eY
		e1 = eZ
		goto c2
	}
	mu = *(*int64)(unsafe.Add(a, uint32(B)))
	e0 = int32(uint32(base.I32_wrap_i64(base.I64_ctz(mu&-9187201950435737472))) >> 3)
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(B+e0))))
	by = e0
	e1 = jH
c2:
	e2 = int32(uint32(eV) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(B+by))) = uint8(e2)
	e3 = -8
	*(*uint8)(unsafe.Add(a, uint32(B+(by+e3)&bx+8))) = uint8(e2)
	jI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e4 = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = jI - e1&e4
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = jJ + e4
	cG = B - by<<4
	*(*int32)(unsafe.Add(a, uint32(cG+e3))) = an
	*(*int64)(unsafe.Add(a, uint32(cG+-16))) = mo
	e5 = cG
c3:
	e6 = e5 + -8
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	jL = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = jL + 1
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	if e8 == 0 {
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(e6)))
	aK = l1 + 92
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	jN = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = jN + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	if fa != 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(aK)))
	cH = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cH == 0 {
		goto J
	}
	fb = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if fb == 0 {
		goto c4
	}
	cI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mv = *(*int64)(unsafe.Add(a, uint32(cI)))
	cJ = cI
	fc = fb
	cK = cI + 8
	dq = (mv ^ -1) & -9187201950435737472
c5:
	if dq != 0 {
		cM = cJ
		fg = cK
		bX = dq
		goto c6
	}
	fd = cJ
	cL = cK
c7:
	fe = cL + 8
	ff = fd + -128
	mw = *(*int64)(unsafe.Add(a, uint32(cL)))
	hz = -9187201950435737472
	hA = mw & hz
	if hA == hz {
		fd = ff
		cL = fe
		goto c7
	}
	cM = ff
	fg = fe
	bX = hA ^ -9187201950435737472
c6:
	fh = cM - base.I32_wrap_i64(base.I64_ctz(bX))<<1&240 + -8
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	jO = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = jO + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	if fj != 0 {
		goto c8
	}
	Fn367(m, fh)
	a = m.M
c8:
	fk = fc + -1
	if fk != 0 {
		cJ = cM
		fc = fk
		cK = fg
		dq = (bX + -1) & bX
		goto c5
	}
c4:
	fl = cH << 4
	if fl+cH == -25 {
		goto J
	}
	jP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn1867(m, jP-fl+-16)
	a = m.M
J:
	if C == -1 {
		goto m
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fm = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fm
	if fm != 0 {
		goto m
	}
	Fn1867(m, C)
	a = m.M
m:
	D = l1 + 28
	*(*int32)(unsafe.Add(a, uint32(aK))) = jM
	fn = 4
	cN = 0
	switch cx {
	case 0:
		aL = b + 184
		goto n
	case 1, 4:
		goto c9
	case 2:
		goto da
	default:
		cQ = cN
		cR = fn
		cS = cN
	}
K:
	fs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ft == 0 {
		goto db
	}
	fu = ft
	ap = fs
dc:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	fv = 3
	if jY&fv != fv {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 16843009
	jZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = 72340172838076673
	aO = jZ ^ 3
	fw = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = fw + -1
	if fw != 0 {
		goto L
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if j0 == 0 {
		goto dd
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	Fn1867(m, j1)
	a = m.M
dd:
	Fn1867(m, aO)
	a = m.M
L:
	fx = fu + -1
	if fx != 0 {
		fu = fx
		ap = ap + 12
		goto dc
	}
db:
	j2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if j2 == 0 {
		goto de
	}
	Fn1867(m, fs)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cS
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cR
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l1
	fy = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fy
	j3 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fy + j3<<6
	Fn794(m, b+232, b+272)
	a = m.M
	j4 = Fn689(m, b+96, W, c, l1)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if fA == 0 {
		goto df
	}
	fB = fA
	aq = fz
dg:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	fC = 3
	if j5&fC != fC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 16843009
	j6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = 72340172838076673
	aP = j6 ^ 3
	fD = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = fD + -1
	if fD != 0 {
		goto M
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if j7 == 0 {
		goto dh
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	Fn1867(m, j8)
	a = m.M
dh:
	Fn1867(m, aP)
	a = m.M
M:
	fE = fB + -1
	if fE != 0 {
		fB = fE
		aq = aq + 12
		goto dg
	}
df:
	j9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if j9 == 0 {
		goto di
	}
	Fn1867(m, fz)
	a = m.M
di:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ka
	my = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(D))) = my
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	kb = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = kb + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	if fG != 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(aK)))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cT == 0 {
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if fH == 0 {
		goto dj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	mz = *(*int64)(unsafe.Add(a, uint32(cU)))
	cV = cU
	fI = fH
	cW = cU + 8
	dr = (mz ^ -1) & -9187201950435737472
dk:
	if dr != 0 {
		cY = cV
		fM = cW
		bY = dr
		goto dl
	}
	fJ = cV
	cX = cW
dm:
	fK = cX + 8
	fL = fJ + -128
	mA = *(*int64)(unsafe.Add(a, uint32(cX)))
	hB = -9187201950435737472
	hC = mA & hB
	if hC == hB {
		fJ = fL
		cX = fK
		goto dm
	}
	cY = fL
	fM = fK
	bY = hC ^ -9187201950435737472
dl:
	fN = cY - base.I32_wrap_i64(base.I64_ctz(bY))<<1&240 + -8
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	kc = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = kc + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	if fP != 0 {
		goto dn
	}
	Fn367(m, fN)
	a = m.M
dn:
	fQ = fI + -1
	if fQ != 0 {
		cV = cY
		fI = fQ
		cW = fM
		dr = (bY + -1) & bY
		goto dk
	}
dj:
	fR = cT << 4
	if fR+cT == -25 {
		goto N
	}
	kd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn1867(m, kd-fR+-16)
	a = m.M
N:
	if E == -1 {
		goto o
	}
	ke = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fS = ke + -1
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fS
	if fS != 0 {
		goto o
	}
	Fn1867(m, E)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy
	kf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = kf
	mB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1088876
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j4
	cZ = b + 272
	ar = Fn1864(m, 28)
	a = m.M
	if ar != 0 {
		goto do
	}
	Fn34(m, 4, 28)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = eU
	m.G0 = cB + 16
	goto cV
cS:
	jE = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if jE != 0 {
		goto dp
	}
	eT = 1
	Fn277(m, cB+8, Z, eT, Z, eT)
	a = m.M
dp:
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(aJ))) = hs
	eU = Z
	goto O
cR:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eR
	eU = 0
	goto O
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	mn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mn
	goto cX
cZ:
	Fn34(m, 4, 28)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	jK = *(*int32)(unsafe.Add(a, uint32(bw)))
	e5 = jK
	goto c3
n:
	jR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if jR == -1 {
		cQ = 0
		cR = fn
		cS = cN
		goto K
	}
	cO = b + 272
	jS = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	jT = m.G0
	aM = jT - 16
	m.G0 = aM
	if ao != 0 {
		goto dq
	}
	cP = 4
P:
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(cO))) = ao
	m.G0 = aM + 16
	jV = *(*int32)(unsafe.Add(a, uint32(b)+280))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cQ = jX
	cR = jW
	cS = jV
	goto K
da:
	aL = b + 176
	goto n
c9:
	aL = b + 136
	goto n
dr:
	Fn27(m, 4, fo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	fo = ao * 12
	bz = Fn1864(m, fo)
	a = m.M
	if bz == 0 {
		goto dr
	}
	aN = 0
	fp = ao
ds:
	if ao*12 == aN {
		cP = bz
		goto P
	}
	Fn276(m, aM+4, jS+aN)
	a = m.M
	fq = bz + aN
	jU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = jU
	mx = *(*int64)(unsafe.Add(a, uint32(aM)+4))
	*(*int64)(unsafe.Add(a, uint32(fq))) = mx
	fr = fp + -1
	if fr != 0 {
		aN = aN + 12
		fp = fr
		goto ds
	}
	cP = bz
	goto P
dt:
	gV = 1082728
	gW = ar
	goto w
do:
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967297
	mC = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = mD
	kg = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = kg
	goto dt
bi:
	kj = *(*int32)(unsafe.Add(a, uint32(l)+52))
	kk = *(*int32)(unsafe.Add(a, uint32(l)+48))
	fU = kj
	c0 = kk
	goto bj
du:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kt == 0 {
		goto dv
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mH
dw:
	bB = b + 272
	ac = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if ac == 0 {
		goto dx
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	mK = *(*int64)(unsafe.Add(a, uint32(bB)))
	bC = Fn1864(m, 20)
	a = m.M
	if bC == 0 {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(bC))) = 4294967297
	F = *(*int32)(unsafe.Add(a, uint32(ac)))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	f3 = base.I32_wrap_i64(mK)
	c3 = bD & f3
	mL = *(*int64)(unsafe.Add(a, uint32(F+c3)))
	hH = mL & -9187201950435737472
	if hH != 0 {
		hJ = hH
		f5 = c3
		goto dz
	}
	f4 = c3
	c4 = 8
dA:
	c5 = (f4 + c4) & bD
	mM = *(*int64)(unsafe.Add(a, uint32(F+c5)))
	hI = mM & -9187201950435737472
	if hI == 0 {
		f4 = c5
		c4 = c4 + 8
		goto dA
	}
	hJ = hI
	f5 = c5
dz:
	f6 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(hJ)))>>3) + f5) & bD
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(F+f6))))
	if f7 < 0 {
		bE = f6
		f9 = f7
		goto dB
	}
	mN = *(*int64)(unsafe.Add(a, uint32(F)))
	f8 = int32(uint32(base.I32_wrap_i64(base.I64_ctz(mN&-9187201950435737472))) >> 3)
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(F+f8))))
	bE = f8
	f9 = ku
dB:
	ga = int32(uint32(f3) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(F+bE))) = uint8(ga)
	gb = -8
	*(*uint8)(unsafe.Add(a, uint32(F+(bE+gb)&bD+8))) = uint8(ga)
	kv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gc = 1
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = kv - f9&gc
	kw = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = kw + gc
	c6 = F - bE<<4
	*(*int32)(unsafe.Add(a, uint32(c6+gb))) = bC
	*(*int64)(unsafe.Add(a, uint32(c6+-16))) = mJ
	gd = c6
dC:
	ge = gd + -8
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	ky = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = ky + 1
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	if gg == 0 {
		goto f
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ge)))
	kA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn694(m, b+64, l1, kA)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = b + 220
	p = l + 100
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch kD&3 + -1 {
	default:
	case 1:
		goto dD
	case 2:
		goto dE
	}
	kE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = kE
	mO = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = mO
Q:
	ae = b + 96
	q = b + 220
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch kK&3 + -1 {
	default:
	case 1:
		goto dF
	case 2:
		goto dG
	}
	kL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = kL
	mQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = mQ
R:
	Fn771(m, l1+112, b+96)
	a = m.M
	gs = b + 56
	gt = b + 220
	r = Fn1864(m, 40)
	a = m.M
	if r != 0 {
		goto dH
	}
	Fn34(m, 4, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = f2
	m.G0 = c1 + 16
	goto du
bo:
	ks = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ks != 0 {
		goto dI
	}
	f1 = 1
	Fn277(m, c1+8, ab, f1, ab, f1)
	a = m.M
dI:
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(aQ))) = hD
	f2 = ab
	goto S
bn:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fZ
	f2 = 0
	goto S
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	mI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mI
	goto dw
dy:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	kx = *(*int32)(unsafe.Add(a, uint32(bB)))
	gd = kx
	goto dC
T:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = gl
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(ad))) = gj
	goto Q
p:
	as = Fn1864(m, 16)
	a = m.M
	if as != 0 {
		goto dJ
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	Fn27(m, 1, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	kJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = kJ
	mP = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = mP
	goto Q
dE:
	gh = *(*int32)(unsafe.Add(a, uint32(p)))
	c7 = gh ^ 3
	kF = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	aR = kF
dL:
	if 4294967293 < uint32(aR) {
		goto dM
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if bF == aR {
		goto dN
	}
	gi = bF
dO:
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = gi
	if bF != aR {
		aR = bF
		goto dL
	}
	kG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gj = gh
	gk = kH
	gl = kG
	goto T
dM:
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if G != 0 {
		goto dP
	}
	bH = 1
	goto p
dN:
	gi = aR + 1
	goto dO
dP:
	kI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bG = Fn1864(m, G)
	a = m.M
	if bG == 0 {
		goto dK
	}
	if G == 0 {
		bH = bG
		goto p
	}
	base.MemoryCopy(m, bG, kI, G)
	bH = bG
	goto p
dJ:
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(as))) = G
	gj = as | 3
	gk = bH
	gl = G
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(ae))) = gp
	goto R
q:
	at = Fn1864(m, 16)
	a = m.M
	if at != 0 {
		goto dQ
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn27(m, 1, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	kQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = kQ
	mR = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = mR
	goto R
dG:
	gm = *(*int32)(unsafe.Add(a, uint32(q)))
	c8 = gm ^ 3
	kM = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	aS = kM
dS:
	if 4294967293 < uint32(aS) {
		goto dT
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if bI == aS {
		goto dU
	}
	gn = bI
dV:
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = gn
	if bI != aS {
		aS = bI
		goto dS
	}
	kN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gp = gm
	gq = kO
	gr = kN
	goto U
dT:
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if H != 0 {
		goto dW
	}
	bK = 1
	goto q
dU:
	gn = aS + 1
	goto dV
dW:
	kP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bJ = Fn1864(m, H)
	a = m.M
	if bJ == 0 {
		goto dR
	}
	if H == 0 {
		bK = bJ
		goto q
	}
	base.MemoryCopy(m, bJ, kP, H)
	bK = bJ
	goto q
dQ:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	gp = at | 3
	gq = bK
	gr = H
	goto U
dX:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = 1096792
	g = kS
	goto a
dH:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = kB
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = kC
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = kz
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = kp
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = kq
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967297
	mS = *(*int64)(unsafe.Add(a, uint32(gt)))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = mS
	kR = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = kR
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = 1096792
	*(*int32)(unsafe.Add(a, uint32(gs))) = r
	goto dX
x:
	gS = gR + -8
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	k7 = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = k7 + 1
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	if gU == 0 {
		goto f
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(gS)))
	k9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn694(m, b+80, l1, k9)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	au = Fn1865(m, 20)
	a = m.M
	if au == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = lb
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = k8
	*(*int64)(unsafe.Add(a, uint32(au))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = la
	f = 1082512
	g = au
	goto a
aQ:
	k3 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if k3 != 0 {
		goto dY
	}
	gI = 1
	Fn277(m, b+88, l1+76, gI, b, gI)
	a = m.M
dY:
	bL = Fn1865(m, 20)
	a = m.M
	if bL == 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(bL))) = 4294967297
	R = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	dc = bM & c9
	mU = *(*int64)(unsafe.Add(a, uint32(R+dc)))
	hU = mU & -9187201950435737472
	if hU != 0 {
		gK = dc
		hW = hU
		goto dZ
	}
	gJ = dc
	dd = 8
d0:
	de = (gJ + dd) & bM
	mV = *(*int64)(unsafe.Add(a, uint32(R+de)))
	hV = mV & -9187201950435737472
	if hV == 0 {
		gJ = de
		dd = dd + 8
		goto d0
	}
	gK = de
	hW = hV
dZ:
	gL = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(hW)))>>3) + gK) & bM
	gM = int32(*(*int8)(unsafe.Add(a, uint32(R+gL))))
	if gM < 0 {
		bN = gL
		gO = gM
		goto d1
	}
	mW = *(*int64)(unsafe.Add(a, uint32(R)))
	gN = int32(uint32(base.I32_wrap_i64(base.I64_ctz(mW&-9187201950435737472))) >> 3)
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(R+gN))))
	bN = gN
	gO = k4
d1:
	*(*uint8)(unsafe.Add(a, uint32(R+bN))) = uint8(da)
	gP = -8
	*(*uint8)(unsafe.Add(a, uint32(R+(bN+gP)&bM+8))) = uint8(da)
	k5 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	gQ = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = k5 - gO&gQ
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = k6 + gQ
	df = R - bN<<4
	*(*int32)(unsafe.Add(a, uint32(df+gP))) = bL
	*(*int64)(unsafe.Add(a, uint32(df+-16))) = b1
	gR = df
	goto x
aE:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+16)))
	gY = 3
	if lc&gY != gY {
		goto e
	}
	dh = b + 112
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = 16843009
	ld = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(dh))) = 72340172838076673
	aT = ld ^ 3
	gZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = gZ + -1
	if gZ != 0 {
		goto e
	}
	le = *(*int32)(unsafe.Add(a, uint32(aT)))
	if le == 0 {
		goto d2
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	Fn1867(m, lf)
	a = m.M
d2:
	Fn1867(m, aT)
	a = m.M
	goto e
aK:
	Fn392(m, b+104)
	a = m.M
	goto e
aJ:
	Fn394(m, b+104)
	a = m.M
	goto e
aI:
	Fn392(m, b+104)
	a = m.M
	goto e
aH:
	Fn337(m, dg)
	a = m.M
	goto e
aF:
	gX = base.I32_wrap_i64(du) + -1
	goto aG
aB:
	Fn34(m, 8, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn789(m, t+8, d, ct)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(t)+8))
	g4 = ll
	g5 = 1093420
	goto aC
V:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(af))) = g8
	goto u
r:
	aw = Fn1864(m, 16)
	a = m.M
	if aw != 0 {
		goto d3
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	Fn27(m, 1, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	lu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = lu
	mY = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(af))) = mY
	goto u
ay:
	g6 = *(*int32)(unsafe.Add(a, uint32(j)))
	dj = g6 ^ 3
	lq = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	aU = lq
d5:
	if 4294967293 < uint32(aU) {
		goto d6
	}
	bO = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if bO == aU {
		goto d7
	}
	g7 = bO
d8:
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = g7
	if bO != aU {
		aU = bO
		goto d5
	}
	lr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g8 = g6
	g9 = ls
	ha = lr
	goto V
d6:
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if T != 0 {
		goto d9
	}
	bQ = 1
	goto r
d7:
	g7 = aU + 1
	goto d8
d9:
	lt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bP = Fn1864(m, T)
	a = m.M
	if bP == 0 {
		goto d4
	}
	if T == 0 {
		bQ = bP
		goto r
	}
	base.MemoryCopy(m, bP, lt, T)
	bQ = bP
	goto r
d3:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aw))) = T
	g8 = aw | 3
	g9 = bQ
	ha = T
	goto V
az:
	hb = c * 40
	bR = Fn1865(m, hb)
	a = m.M
	if bR == 0 {
		goto av
	}
	aV = 0
	hc = c
ea:
	if c*40 == aV {
		dk = bR
		goto v
	}
	Fn279(m, b+96, h+aV)
	a = m.M
	aW = bR + aV
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(aW)+32)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(aW))) = m3
	hd = hc + -1
	if hd != 0 {
		aV = aV + 40
		hc = hd
		goto ea
	}
	dk = bR
	goto v
}
func Fn794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aI, b, X, J, K, Y, L, Z, o, c, k, h, i, p, q, aa int32
	var d, aJ, aK, ab, N, aL, r, z, ac, aM, aN, e, aO, A, aP, B int32
	var l, ad, ae, af, s, O, ag, ah, ai, aj, C, ak, D, al, am, an int32
	var ao, E, P, F, Q, aQ, ap, aq, ar, aR, aS, as, at, aT, j, aU int32
	var aV, au, R, aW, t, G, av, aX, aY, f, aZ, H, a0, I, n, aw int32
	var ax, ay, a1, az, a2, u, a3, a4, aA, a5, aB, S, a6, v, aC, a7 int32
	var a8, a9, w, aD, ba, bb, aE, T, aF, bc, g, bd int32
	var be, bf, bg, bh, bi, x, U, aG, y, bj, bk, V, aH, bl, bm, bn int64
	var bo, bp, bq, br, bs, W int64
	aI = m.G0
	b = aI - 240
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X != J {
		goto j
	}
	T = 0
	aF = 4
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 240
	return
l:
	Fn80(m, 1070412, 43, 1088516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bc = m.G0
	g = bc - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 95
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1095788
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1095836
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn34(m, 4, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = int32(uint32(X-J) >> 6)
	Y = K * 12
	L = Fn1865(m, Y)
	a = m.M
	if L == 0 {
		goto n
	}
	Z = b + 204
	o = b + 144
	c = b + 24
	k = b + 64
	h = b + 48
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = L
	q = J
	aa = K
o:
	be = *(*int64)(unsafe.Add(a, uint32(q)))
	d = q + 8
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ&3 + -1 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aK
	bf = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bf
d:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	Fn279(m, k, q+24)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	switch s {
	case 0:
		P = 0
		goto e
	case 1:
		goto r
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ag = 656542357
	ah = (base.I32_rotl(base.I32_wrap_i64(x)*ag, int32(5)) ^ base.I32_wrap_i64(int64(uint64(x)>>32))) * ag
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = O & ah
	ak = 0
s:
	U = *(*int64)(unsafe.Add(a, uint32(ai+C)))
	aG = U ^ base.I64_extend_i32_u(int32(uint32(ah)>>25))*72340172838076673
	y = (aG ^ -1) & (aG + -72340172838076673) & -9187201950435737472
t:
	if y == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(ai-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(y)))>>3)+C)&O<<2+-4)))
	if uint32(s) <= uint32(D) {
		goto v
	}
	bj = *(*int64)(unsafe.Add(a, uint32(aj+D*136)+120))
	if x != bj {
		y = (y + -1) & y
		goto t
	}
	ao = aj
	E = D
w:
	if uint32(s) <= uint32(E) {
		goto x
	}
	P = ao + E*136
e:
	F = P
y:
	if F == 0 {
		goto l
	}
	V = *(*int64)(unsafe.Add(a, uint32(F)))
	if V != -1 {
		goto z
	}
	ap = 8
A:
	aH = *(*int64)(unsafe.Add(a, uint32(F+ap)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	ar = aq & 3
	switch ar + -1 {
	default:
	case 1, 2:
		goto B
	}
	as = int32(uint32(aq) >> 2)
	at = b + 25
C:
	aT = Fn281(m, i, aH, at, as)
	a = m.M
	j = b + 228
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aU&3 + -1 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aV
	bl = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bl
f:
	bn = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(o))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bs
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = a1
	az = -1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(a2)
	u = b + 104
	Fn275(m, b+8, i, u, u)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int64)(unsafe.Add(a, uint32(u)))
	if W == -1 {
		goto F
	}
	if 1 < uint64(W) {
		goto G
	}
	aA = 0
H:
	switch aA {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	case 4:
		goto L
	}
a:
	if ar != 3 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(c))) = 72340172838076673
	w = a9 ^ 3
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD + -1
	if aD != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if ba != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(w+4)))
		Fn1868(m, bb)
		a = m.M
	}
	Fn1868(m, w)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	*(*int32)(unsafe.Add(a, uint32(p+8))) = a3
	*(*int32)(unsafe.Add(a, uint32(p+4))) = a4
	aE = aa + -1
	if aE != 0 {
		p = p + 12
		q = q + 64
		aa = aE
		goto o
	}
	T = K
	aF = L
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	goto d
b:
	l = Fn1864(m, 16)
	a = m.M
	if l != 0 {
		goto M
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn27(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aP
	bg = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bg
	goto d
q:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	N = ab ^ 3
	aL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	r = aL
O:
	if 4294967293 < uint32(r) {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if z == r {
		goto Q
	}
	ac = z
R:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ac
	if z != r {
		r = z
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = ab
	ae = aN
	af = aM
	goto h
P:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e != 0 {
		goto S
	}
	B = 1
	goto b
Q:
	ac = r + 1
	goto R
S:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = Fn1864(m, e)
	a = m.M
	if A == 0 {
		goto N
	}
	if e == 0 {
		B = A
		goto b
	}
	base.MemoryCopy(m, A, aO, e)
	B = A
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	ad = l | 3
	ae = B
	af = e
	goto h
x:
	Fn105(m, E, s, 1082752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn105(m, D, s, 1088548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int64)(unsafe.Add(a, uint32(an)+120))
	if x != bk {
		P = am
		goto e
	}
	ao = an
	E = am
	goto w
u:
	if U&(U<<1)&-9187201950435737472 != 0 {
		F = 0
		goto y
	}
	al = ak + 8
	C = (C + al) & O
	ak = al
	goto s
z:
	if 1 < uint64(V) {
		goto T
	}
	Q = 0
U:
	if 5 <= uint32(Q) {
		goto m
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[8]))))
	ap = aQ
	goto A
T:
	Q = base.I32_wrap_i64(V) + -1
	goto U
B:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = aR
	at = aS
	goto C
i:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	goto f
c:
	n = Fn1864(m, 16)
	a = m.M
	if n != 0 {
		goto V
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a0
	bm = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bm
	goto f
E:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	R = au ^ 3
	aW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = aW
X:
	if 4294967293 < uint32(t) {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if G == t {
		goto Z
	}
	av = G
aa:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	if G != t {
		t = G
		goto X
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = au
	ax = aY
	ay = aX
	goto i
Y:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto ab
	}
	I = 1
	goto c
Z:
	av = t + 1
	goto aa
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = Fn1864(m, f)
	a = m.M
	if H == 0 {
		goto W
	}
	if f == 0 {
		I = H
		goto c
	}
	base.MemoryCopy(m, H, aZ, f)
	I = H
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	aw = n | 3
	ax = I
	ay = f
	goto i
F:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	aB = 3
	if a5&aB != aB {
		goto a
	}
	S = b + 120
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 16843009
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(S))) = 72340172838076673
	v = a6 ^ 3
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aC + -1
	if aC != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a7 == 0 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	Fn1867(m, a8)
	a = m.M
ac:
	Fn1867(m, v)
	a = m.M
	goto a
L:
	Fn392(m, b+112)
	a = m.M
	goto a
K:
	Fn394(m, b+112)
	a = m.M
	goto a
J:
	Fn392(m, b+112)
	a = m.M
	goto a
I:
	Fn337(m, u)
	a = m.M
	goto a
G:
	aA = base.I32_wrap_i64(W) + -1
	goto H
}
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, b, g, l, ar, D, r, i, as, at, au, av, E, aw, F, ax int32
	var G, ay, H, c, az, aA, I, s, aB, h, aC, aD, aE, aF, J, aG int32
	var K, j, aH, aI, aJ, aK, L, aL, aM, aN, N, t, aO, aP, aQ, O int32
	var aR, aS, aT, P, u, aU, aV, aW, aX, aY, aZ, Q, a0, R, S, a1 int32
	var T, a2, a3, n, a4, k, x, a5, d, y, U, V, W, X, v, Y int32
	var a6, a7, a8, a9, Z, aa, ab, ac, z, ad, ba, o, e, A, ae, af int32
	var ag, ah, w, ai, bb, bc, bd, be, aj, ak, al, am, B, an, bf, p int32
	var q, C, bg, bh, ao, f, bi, bj, ap, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	aq = m.G0
	b = aq - 64
	m.G0 = b
	Fn1165(m, b+40, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
j:
	m.G0 = b + 64
	return
k:
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l != -2147483648 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & 255
a:
	e = b + 8
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A < 0 {
		goto m
	}
	ae = 21
n:
	switch ae {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto o
	case 14:
		goto p
	case 17, 19:
		goto q
	case 20:
		goto r
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag == 0 {
		goto s
	}
	ah = ag
	w = af
t:
	Fn1061(m, w)
	a = m.M
	Fn1061(m, w+16)
	a = m.M
	ai = ah + -1
	if ai != 0 {
		ah = ai
		w = w + 32
		goto t
	}
s:
	if A == 0 {
		goto c
	}
	p = af
e:
	Fn1867(m, p)
	a = m.M
c:
	goto j
l:
	ar = m.G0
	D = 16
	r = ar - D
	m.G0 = r
	Fn1266(m, r, b+8)
	a = m.M
	i = Fn1556(m, r, b+63, 1103640)
	a = m.M
	m.G0 = r + D
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	switch as {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
f:
	C = base.I64_extend_i32_u(g)
	Fn1868(m, i)
	a = m.M
	if l < 0 {
		goto w
	}
	F = 21
x:
	switch F + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		f = q
		goto b
	default:
	}
	aA = m.G0
	I = 16
	s = aA - I
	m.G0 = s
	Fn1266(m, s, b+8)
	a = m.M
	aB = Fn1556(m, s, b+63, 1100816)
	a = m.M
	m.G0 = s + I
	h = aB
F:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	switch aC {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
g:
	Fn1868(m, h)
	a = m.M
	Fn1167(m, b+40, b+8)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K == -1 {
		goto I
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	goto a
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if av != 3 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.T0[aw].(func(*base.Module, int32))(m, E)
	a = m.M
	goto f
u:
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1868(m, au)
	a = m.M
	goto f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	goto a
E:
	f = base.I64_extend_i32_s(g)
	goto b
D:
	f = base.I64_extend16_s(C)
	goto b
C:
	f = base.I64_extend8_s(C)
	goto b
B:
	if -1 < q {
		f = q
		goto b
	}
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	G = b + 40
	ay = m.G0
	H = 48
	c = ay - H
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1100816
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	bg = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	ao = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ao)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ao)%64) | base.I64_extend_i32_u(c+16)
	az = Fn1553(m, 1049406, c+32)
	a = m.M
	m.G0 = c + H
	h = az
	goto F
A:
	f = C
	goto b
z:
	f = base.I64_extend_i32_u(g & 65535)
	goto b
y:
	f = base.I64_extend_i32_u(g & 255)
	goto b
w:
	F = l ^ -2147483648
	goto x
H:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aF != 3 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.T0[aG].(func(*base.Module, int32))(m, J)
	a = m.M
	goto g
G:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aD == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1868(m, aE)
	a = m.M
	goto g
I:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	switch aH {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
h:
	Fn1868(m, j)
	a = m.M
	Fn1168(m, b+40, b+8)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aM != -1 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
M:
	N = b + 24
	Fn1063(m, N)
	a = m.M
	Fn1169(m, N, b+8)
	a = m.M
	t = b + 40 | 4
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aO == -1 {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aP
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483644
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto a
K:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aK != 3 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.T0[aL].(func(*base.Module, int32))(m, L)
	a = m.M
	goto h
J:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aI == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn1868(m, aJ)
	a = m.M
	goto h
L:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	ap = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	if base.I32_wrap_i64(ap) == -1 {
		goto M
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto a
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	O = -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1063(m, b+40)
	a = m.M
	Fn1170(m, b+24, b+8)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aR != O {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*int32)(unsafe.Add(a, uint32(t)+8)) = aS
		bp = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(t))) = bp
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483643
		bq = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
		br = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = br
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	P = b + 40
	Fn1063(m, P)
	a = m.M
	Fn1171(m, P, b+8)
	a = m.M
	u = b + 44
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aU == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483642
		aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
		bs = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
		bu = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0))) = bu
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	Fn1063(m, b+24)
	a = m.M
	Fn1172(m, b+40, b+8)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aX == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483641
		aY = *(*int32)(unsafe.Add(a, uint32(u)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
		bv = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = bv
		bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
		bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0))) = bx
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	Fn1063(m, b+24)
	a = m.M
	Fn1173(m, b+40, b+8)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a0 == 0 {
		by = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483640
		bz = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0))) = bz
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	R = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	S = b + 24
	Fn1063(m, S)
	a = m.M
	Fn1174(m, S, b+8)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 != R {
		T = b + 40 | 4
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*int32)(unsafe.Add(a, uint32(T)+8)) = a2
		bA = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(T))) = bA
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483639
		bB = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
		bC = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = bC
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	Fn1063(m, b+40)
	a = m.M
	n = 53
	a4 = m.G0
	k = a4 - 16
	m.G0 = k
	x = Fn1864(m, n)
	a = m.M
	if x == 0 {
		goto O
	}
	base.MemoryCopy(m, x, int32(1101725), n)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	a5 = Fn1554(m, k+4)
	a = m.M
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	d = b + 8
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y < 0 {
		goto P
	}
	U = 21
Q:
	switch U {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto d
	case 12:
		goto R
	case 14:
		goto S
	case 17, 19:
		goto T
	case 20:
		goto U
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W == 0 {
		goto V
	}
	X = W
	v = V
W:
	Fn1061(m, v)
	a = m.M
	Fn1061(m, v+16)
	a = m.M
	Y = X + -1
	if Y != 0 {
		X = Y
		v = v + 32
		goto W
	}
V:
	if y == 0 {
		goto d
	}
	o = V
i:
	Fn1867(m, o)
	a = m.M
d:
	goto j
O:
	Fn27(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab == 0 {
		goto X
	}
	ac = ab
	z = aa
Y:
	Fn1061(m, z)
	a = m.M
	ad = ac + -1
	if ad != 0 {
		ac = ad
		z = z + 16
		goto Y
	}
X:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ba == 0 {
		goto d
	}
	o = aa
	goto i
T:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1061(m, Z)
	a = m.M
	o = Z
	goto i
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a8 == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = a9
	goto i
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a6 == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = a7
	goto i
P:
	U = y ^ -2147483648
	goto Q
r:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if al == 0 {
		goto Z
	}
	am = al
	B = ak
aa:
	Fn1061(m, B)
	a = m.M
	an = am + -1
	if an != 0 {
		am = an
		B = B + 16
		goto aa
	}
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bf == 0 {
		goto c
	}
	p = ak
	goto e
q:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn1061(m, aj)
	a = m.M
	p = aj
	goto e
p:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bd == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = be
	goto e
o:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bb == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = bc
	goto e
m:
	ae = A ^ -2147483648
	goto n
}
func Fn1169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, j, f, k, l, y, z, n, A, o, p, e, g, B int32
	var C, D, E, F, q, G, X, Y, h, Z, d, r, H, aa, I, s int32
	var ab, ac, ad, ae, af, t, u, J, K, v, w, ag, L, N, O, P int32
	var ah, Q, c, ai, x, R, S, aj, T, i, ak int32
	var al, am, U int64
	V = m.G0
	b = V - 48
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W != -2147483628 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = f << 4
	l = j + k
	if f != 0 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	v = j
	w = y
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	am = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == -1 {
		goto a
	}
	if l == v {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	P = 4
	ah = m.G0
	Q = 32
	c = ah - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l-v)>>(uint(P)%32)) + w
	U = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(U)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(U)%64) | base.I64_extend_i32_u(c+P)
	ai = Fn1273(m, 1049375, c+16)
	a = m.M
	m.G0 = c + Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	if N == 0 {
		goto f
	}
	x = O
	R = N
g:
	Fn1064(m, x)
	a = m.M
	S = R + -1
	if S != 0 {
		x = x + 16
		R = S
		goto g
	}
f:
	if L != 0 {
		Fn1868(m, O)
		a = m.M
	}
a:
	m.G0 = b + 48
	return
h:
	Fn34(m, 8, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G0
	T = 16
	i = aj - T
	m.G0 = i
	Fn1266(m, i, l1)
	a = m.M
	ak = Fn1556(m, i, b+47, 1104772)
	a = m.M
	m.G0 = i + T
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	goto a
d:
	z = 65536
	if uint32(f) < uint32(z) {
		goto i
	}
	n = z
j:
	A = n << 4
	o = Fn1865(m, A)
	a = m.M
	if o == 0 {
		goto h
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	e = p
	g = p
	B = o
k:
	Fn1164(m, b+24, j+g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto m
	}
	F = e
	q = E
n:
	Fn1064(m, q)
	a = m.M
	G = F + -1
	if G != 0 {
		F = G
		q = q + 16
		goto n
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == 0 {
		goto a
	}
	Fn1868(m, E)
	a = m.M
	goto a
i:
	n = f
	goto j
o:
	v = l
	w = int32(uint32(k+-16)>>4) + 1
	goto e
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != Y {
		t = B
		goto b
	}
	h = b + 12
	Z = m.G0
	d = Z - 16
	m.G0 = d
	r = 4
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = H << 1
	if uint32(r) < uint32(I) {
		goto p
	}
	s = r
q:
	Fn1145(m, d+r, H, aa, s, 8, 16)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab != 1 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = t + g
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	*(*int64)(unsafe.Add(a, uint32(u+8))) = al
	*(*int32)(unsafe.Add(a, uint32(u+4))) = C
	J = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = g + 16
	if k != K {
		e = J
		g = K
		B = t
		goto k
	}
	goto o
s:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = af
	goto b
p:
	s = I
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ae
	m.G0 = d + 16
	goto s
}
func Fn1170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, ad, i, C, D, ae, E, p, af, v, ag, q, w, x, y, ah int32
	var F, j, G, z, H, I, J, ai, h, K, b, c, d, L, N, aj int32
	var ak, al, am, an, ao, ap, aq, r, ar, as, at, au, av, s, aw, ax int32
	var ay, az, O, P, aA, e, f, g, Q, aB, R, n, aC, aD, S, t int32
	var T, aE, U, k, aF, aG, V, o, aH, A, B, W, X, l, Y, Z int32
	var aa int32
	var ab, aI, ac int64
	u = 0
	ad = m.G0
	i = ad - 16
	m.G0 = i
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < u {
		goto g
	}
	D = 21
h:
	switch D + -20 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	ae = m.G0
	E = 16
	p = ae - E
	m.G0 = p
	Fn1266(m, p, l1)
	a = m.M
	af = Fn1556(m, p, i+15, 1104836)
	a = m.M
	m.G0 = p + E
	l = af
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
k:
	m.G0 = i + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	goto k
e:
	if c == 0 {
		goto l
	}
	B = d
	W = c
m:
	Fn1064(m, B)
	a = m.M
	X = W + -1
	if X != 0 {
		B = B + 16
		W = X
		goto m
	}
l:
	if b == 0 {
		l = A
		goto b
	}
	Fn1868(m, d)
	a = m.M
	l = A
	goto b
n:
	aG = m.G0
	V = 16
	o = aG - V
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 1102627
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(o)
	aH = Fn1273(m, 1060410, o+8)
	a = m.M
	m.G0 = o + V
	A = aH
	goto e
o:
	aE = m.G0
	U = 32
	k = aE - U
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1103280
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(ac)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(ac)%64) | base.I64_extend_i32_u(k+4)
	aF = Fn1273(m, 1049375, k+16)
	a = m.M
	m.G0 = k + U
	l = aF
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = ai
	K = J << 5
	b = -1
	c = u
	d = u
p:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L < 0 {
		goto q
	}
	N = 21
r:
	switch N + -1 {
	case 0:
		goto s
	default:
	case 3:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	}
	aD = m.G0
	S = 16
	t = aD - S
	m.G0 = t
	Fn1266(m, t, h)
	a = m.M
	T = Fn1556(m, t, i+15, 1104948)
	a = m.M
	m.G0 = t + S
	if b == -1 {
		l = T
		goto b
	}
	A = T
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1169(m, i, ag)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == -1 {
		l = q
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v != 1 {
		goto y
	}
	Y = w
	Z = x
	aa = q
	goto d
g:
	D = C ^ -2147483648
	goto h
y:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	ah = m.G0
	F = 32
	j = ah - F
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = (v+-1)&268435455 + y
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(ab)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(y)<<(uint(ab)%64) | base.I64_extend_i32_u(j+4)
	G = Fn1273(m, 1049375, j+16)
	a = m.M
	m.G0 = j + F
	if x == 0 {
		goto z
	}
	z = q
	H = x
A:
	Fn1064(m, z)
	a = m.M
	I = H + -1
	if I != 0 {
		z = z + 16
		H = I
		goto A
	}
z:
	if w == 0 {
		l = G
		goto b
	}
	Fn1868(m, q)
	a = m.M
	l = G
	goto b
f:
	aB = m.G0
	R = 16
	n = aB - R
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = 1102627
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(n)
	aC = Fn1273(m, 1060390, n+8)
	a = m.M
	m.G0 = n + R
	l = aC
	goto b
B:
	if e != -1 {
		Y = e
		Z = f
		aa = g
		goto d
	}
	goto f
a:
	Q = K + -32
	if Q != 0 {
		h = h + 32
		K = Q
		b = e
		c = f
		d = g
		goto p
	}
	goto B
c:
	if b != -1 {
		goto n
	}
	Fn1169(m, i, h+16)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P != -1 {
		goto C
	}
	l = O
	goto b
x:
	av = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if av != 4 {
		e = b
		f = c
		g = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw != 35 {
		e = b
		f = c
		g = d
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if ax != 116 {
		e = b
		f = c
		g = d
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if ay != 117 {
		e = b
		f = c
		g = d
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if az != 112 {
		e = b
		f = c
		g = d
		goto a
	}
	goto c
w:
	aq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aq != 4 {
		e = b
		f = c
		g = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ar != 35 {
		e = b
		f = c
		g = d
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if as != 116 {
		e = b
		f = c
		g = d
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if at != 117 {
		e = b
		f = c
		g = d
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if au == 112 {
		goto c
	}
	e = b
	f = c
	g = d
	goto a
v:
	an = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if an != 4 {
		e = b
		f = c
		g = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 1886745635 {
		goto c
	}
	e = b
	f = c
	g = d
	goto a
u:
	ak = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if ak != 4 {
		e = b
		f = c
		g = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(h+8)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 1886745635 {
		goto c
	}
	e = b
	f = c
	g = d
	goto a
t:
	aI = *(*int64)(unsafe.Add(a, uint32(h+8)))
	if aI == 0 {
		goto c
	}
	e = b
	f = c
	g = d
	goto a
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if aj == 0 {
		goto c
	}
	e = b
	f = c
	g = d
	goto a
q:
	N = L ^ -2147483648
	goto r
C:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = P
	f = aA
	g = O
	goto a
}
func Fn1171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, T, b, y, z, t, U, u, V, v, W, A, j, X, B, Y int32
	var i, C, d, c, D, E, Z, aa, ab, ac, ad, ae, af, ag, p, ah int32
	var ai, aj, ak, al, q, am, an, ao, ap, F, aq, f, g, G, ar, H int32
	var n, as, at, I, r, au, av, J, s, aw, K, ax, L, k, ay, az int32
	var N, o, aA, w, l, O int32
	var P, Q, e, aB, aC, h, R, S int64
	x = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y < x {
		goto g
	}
	z = 21
h:
	switch z + -20 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	av = m.G0
	J = 16
	s = av - J
	m.G0 = s
	Fn1266(m, s, l1)
	a = m.M
	aw = Fn1556(m, s, b+47, 1104820)
	a = m.M
	m.G0 = s + J
	l = aw
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	O = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 48
	return
d:
	if c&1 == 0 {
		l = w
		goto b
	}
	Fn1099(m, b+16)
	a = m.M
	l = w
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	az = m.G0
	N = 16
	o = az - N
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 1102623
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(o)
	aA = Fn1273(m, 1060410, o+8)
	a = m.M
	m.G0 = o + N
	w = aA
	goto d
m:
	ax = m.G0
	L = 32
	k = ax - L
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1103240
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	S = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(S)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(S)%64) | base.I64_extend_i32_u(k+4)
	ay = Fn1273(m, 1049375, k+16)
	a = m.M
	m.G0 = k + L
	l = ay
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	O = 0
	goto k
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = Y
	C = B << 5
	d = x
	e = 0
	c = 0
n:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D < 0 {
		goto o
	}
	E = 21
p:
	switch E + -1 {
	case 0:
		goto q
	default:
	case 3:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	at = m.G0
	I = 16
	r = at - I
	m.G0 = r
	Fn1266(m, r, i)
	a = m.M
	au = Fn1556(m, r, b+47, 1104932)
	a = m.M
	m.G0 = r + I
	w = au
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1241(m, b+28, U)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V == 1 {
		l = u
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if t == 1 {
		K = u
		R = P
		goto e
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	W = m.G0
	A = 32
	j = W - A
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = (t+-1)&268435455 + v
	Q = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(Q)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(v)<<(uint(Q)%64) | base.I64_extend_i32_u(j+4)
	X = Fn1273(m, 1049375, j+16)
	a = m.M
	m.G0 = j + A
	Fn1099(m, b+12)
	a = m.M
	l = X
	goto b
g:
	z = y ^ -2147483648
	goto h
f:
	ar = m.G0
	H = 16
	n = ar - H
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = 1102623
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(n)
	as = Fn1273(m, 1060390, n+8)
	a = m.M
	m.G0 = n + H
	l = as
	goto b
w:
	if g&1 != 0 {
		K = f
		R = h
		goto e
	}
	goto f
a:
	G = C + -32
	if G != 0 {
		i = i + 32
		C = G
		d = f
		e = h
		c = g
		goto n
	}
	goto w
c:
	if c != 0 {
		goto l
	}
	Fn1241(m, b+28, i+16)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq != 0 {
		l = F
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+36))
	f = F
	h = aC
	g = 1
	goto a
v:
	al = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if al != 4 {
		f = d
		h = e
		g = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if am != 35 {
		f = d
		h = e
		g = c
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if an != 115 {
		f = d
		h = e
		g = c
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if ao != 101 {
		f = d
		h = e
		g = c
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if ap != 116 {
		f = d
		h = e
		g = c
		goto a
	}
	goto c
u:
	ag = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if ag != 4 {
		f = d
		h = e
		g = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ah != 35 {
		f = d
		h = e
		g = c
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ai != 115 {
		f = d
		h = e
		g = c
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aj != 101 {
		f = d
		h = e
		g = c
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if ak == 116 {
		goto c
	}
	f = d
	h = e
	g = c
	goto a
t:
	ad = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ad != 4 {
		f = d
		h = e
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 1952805667 {
		goto c
	}
	f = d
	h = e
	g = c
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aa != 4 {
		f = d
		h = e
		g = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 1952805667 {
		goto c
	}
	f = d
	h = e
	g = c
	goto a
r:
	aB = *(*int64)(unsafe.Add(a, uint32(i+8)))
	if aB == 0 {
		goto c
	}
	f = d
	h = e
	g = c
	goto a
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if Z == 0 {
		goto c
	}
	f = d
	h = e
	g = c
	goto a
o:
	E = D ^ -2147483648
	goto p
}
func Fn1172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, cz, b, a7, a8, cA, a9, X, cB, ay, cC, Y, az, aA, aB, ba int32
	var cD, bb, p, bc, Z, bd, be, bf, cE, e, j, bg, d, f, bh, bi int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, aa, cN, cO, cP, cQ, cR, ab, cS int32
	var cT, cU, cV, bj, bk, cW, h, g, i, bl, cX, bm, y, cY, cZ, bn int32
	var ac, bo, c0, bp, q, c1, c2, bq, z, c3, aC, ad, br, bs, r, k int32
	var aD, l, c4, aE, aF, bt, aG, ae, aH, bu, aI, aJ, c5, bv, o, A int32
	var aK, n, aL, aM, aN, c6, bw, aO, H, K, c7, bx, by, I, bz, bA int32
	var L, af, bB, bC, ag, bD, w, N, t, O, P, u, Q, B, C, bE int32
	var c8, s, R, S, ah, ai, bF, bG, c9, da, db, bH, aj, ak, dc, bI int32
	var dd, aP, aQ, de, aR, bJ, bK, al, D, aS, aT, df, bL, dg, v, bM int32
	var E, bN, T, aU, bO, bP, am, F, an, bQ, U, bR, dh, di, dj, dk int32
	var dl, ao, aV, aW, V, dm, bS, bT, aX, bU, bV, bW, dn, bX, bY, bZ int32
	var aY, b0, aZ, do, ap, b1, dp, b2, dq, b3, dr, b4, b5, a0, aq, a1 int32
	var b6, b7, b8, c, ar, as, J, a2, a3, ds, b9, ca, W, dt, at, a4 int32
	var cb, cc, G, du, cd, ce, cf, cg, x, ch, ci, cj, ck, a5, a6, cl int32
	var cm, dv, cn, dw, co, dx, cp, dy, cq, dz, cr, dA, cs, ct, au, av int32
	var aw, cu int32
	var cv, dB, cw, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, cx, cy, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek int64
	_, _ = dt, du
	ax = 0
	cz = m.G0
	b = cz - 144
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a7 < ax {
		goto q
	}
	a8 = 21
r:
	switch a8 + -20 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	cA = m.G0
	a9 = 16
	X = cA - a9
	m.G0 = X
	Fn1266(m, X, l1)
	a = m.M
	cB = Fn1556(m, X, b+143, 1104804)
	a = m.M
	m.G0 = X + a9
	r = cB
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	cu = 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu
	m.G0 = b + 144
	return
g:
	switch l {
	case 0:
		goto v
	case 1:
		goto e
	default:
	}
	if uint32(l) < 21 {
		goto w
	}
	c4 = m.G0
	aE = c4 - 4096
	m.G0 = aE
	aF = l - int32(uint32(l)>>1)
	bt = 250000
	if uint32(l) < uint32(bt) {
		goto x
	}
	aG = bt
y:
	if uint32(aG) < uint32(aF) {
		goto z
	}
	ae = aG
A:
	if uint32(ae) < 129 {
		goto B
	}
	aH = ae << 5
	bu = 0
	if 134217727 < uint32(aF) {
		aJ = bu
		goto h
	}
	if 2147483640 < uint32(aH) {
		aJ = bu
		goto h
	}
	aI = Fn1864(m, aH)
	a = m.M
	if aI != 0 {
		goto C
	}
	aJ = 8
h:
	Fn27(m, aJ, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if f == 0 {
		goto D
	}
	ad = e
	br = f
E:
	Fn1064(m, ad)
	a = m.M
	Fn1064(m, ad+16)
	a = m.M
	bs = br + -1
	if bs != 0 {
		ad = ad + 32
		br = bs
		goto E
	}
D:
	if d == 0 {
		r = aC
		goto b
	}
	Fn1868(m, e)
	a = m.M
	r = aC
	goto b
F:
	c2 = m.G0
	bq = 16
	z = c2 - bq
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = 1102619
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(z)
	c3 = Fn1273(m, 1060410, z+8)
	a = m.M
	m.G0 = z + bq
	aC = c3
	goto i
G:
	c0 = m.G0
	bp = 32
	q = c0 - bp
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1103200
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	cw = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(cw)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(cw)%64) | base.I64_extend_i32_u(q+4)
	c1 = Fn1273(m, 1049375, q+16)
	a = m.M
	m.G0 = q + bp
	r = c1
	goto b
t:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bf == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l1
	j = cE
	bg = bf << 5
	d = -1
	f = ax
H:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if bh < 0 {
		goto I
	}
	bi = 21
J:
	switch bi + -1 {
	case 0:
		goto K
	default:
	case 3:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	case 13:
		goto O
	case 14:
		goto P
	}
	cZ = m.G0
	bn = 16
	ac = cZ - bn
	m.G0 = ac
	Fn1266(m, ac, j)
	a = m.M
	bo = Fn1556(m, ac, b+143, 1104916)
	a = m.M
	m.G0 = ac + bn
	if d == -1 {
		r = bo
		goto b
	}
	aC = bo
	goto i
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ay == 0 {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1277(m, b+8, cC)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az == -1 {
		r = Y
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay != 1 {
		goto Q
	}
	k = Y
	aD = az
	l = aA
	goto g
q:
	a8 = a7 ^ -2147483648
	goto r
Q:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	ba = 8
	cD = m.G0
	bb = 32
	p = cD - bb
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + ba
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = (ay+-1)&268435455 + aB
	cv = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(cv)%64) | base.I64_extend_i32_u(p+ba)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(aB)<<(uint(cv)%64) | base.I64_extend_i32_u(p+4)
	bc = Fn1273(m, 1049375, p+16)
	a = m.M
	m.G0 = p + bb
	if aA == 0 {
		goto R
	}
	Z = Y
	bd = aA
S:
	Fn1064(m, Z)
	a = m.M
	Fn1064(m, Z+16)
	a = m.M
	be = bd + -1
	if be != 0 {
		Z = Z + 32
		bd = be
		goto S
	}
R:
	if az == 0 {
		r = bc
		goto b
	}
	Fn1868(m, Y)
	a = m.M
	r = bc
	goto b
j:
	cX = m.G0
	bm = 16
	y = cX - bm
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = 1102619
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(y)
	cY = Fn1273(m, 1060390, y+8)
	a = m.M
	m.G0 = y + bm
	r = cY
	goto b
T:
	if g != -1 {
		k = h
		aD = g
		l = i
		goto g
	}
	goto j
a:
	bl = bg + -32
	if bl != 0 {
		e = h
		j = j + 32
		bg = bl
		d = g
		f = i
		goto H
	}
	goto T
c:
	if d != -1 {
		goto F
	}
	Fn1277(m, b+8, j+16)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bk != -1 {
		goto U
	}
	r = bj
	goto b
P:
	cR = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cR != 4 {
		h = e
		g = d
		i = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cS != 35 {
		h = e
		g = d
		i = f
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if cT != 109 {
		h = e
		g = d
		i = f
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if cU != 97 {
		h = e
		g = d
		i = f
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if cV != 112 {
		h = e
		g = d
		i = f
		goto a
	}
	goto c
O:
	cM = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if cM != 4 {
		h = e
		g = d
		i = f
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cN != 35 {
		h = e
		g = d
		i = f
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if cO != 109 {
		h = e
		g = d
		i = f
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if cP != 97 {
		h = e
		g = d
		i = f
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	if cQ == 112 {
		goto c
	}
	h = e
	g = d
	i = f
	goto a
N:
	cJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cJ != 4 {
		h = e
		g = d
		i = f
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL == 1885433123 {
		goto c
	}
	h = e
	g = d
	i = f
	goto a
M:
	cG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if cG != 4 {
		h = e
		g = d
		i = f
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == 1885433123 {
		goto c
	}
	h = e
	g = d
	i = f
	goto a
L:
	dB = *(*int64)(unsafe.Add(a, uint32(j+8)))
	if dB == 0 {
		goto c
	}
	h = e
	g = d
	i = f
	goto a
K:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if cF == 0 {
		goto c
	}
	h = e
	g = d
	i = f
	goto a
I:
	bi = bh ^ -2147483648
	goto J
U:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = bj
	g = bk
	i = cW
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	cu = 0
	goto u
k:
	ct = 0
	au = ct
	av = ct
	aw = ax
	goto d
e:
	L = Fn1865(m, 360)
	a = m.M
	if L == 0 {
		goto V
	}
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(L)+358)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(L)+352)) = af
	bB = k + l<<5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	bC = -2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	ag = b + 68
	bD = 4
	w = b + 104 | bD
	N = b + 8 | bD
	t = k
	O = L
	P = bC
	u = L
	Q = bB
	B = af
	C = af
f:
	if P == -2 {
		goto W
	}
	s = t
	R = N
	S = P
X:
	if S != -1 {
		goto Y
	}
	ah = s
Z:
	if Q == ah {
		goto aa
	}
	ai = ah
	bF = int32(uint32(Q-ah) >> 5)
ab:
	Fn1064(m, ai)
	a = m.M
	Fn1064(m, ai+16)
	a = m.M
	bG = bF + -1
	if bG != 0 {
		ai = ai + 32
		bF = bG
		goto ab
	}
aa:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c9 != 0 {
		da = *(*int32)(unsafe.Add(a, uint32(b)+40))
		Fn1868(m, da)
		a = m.M
	}
	if C != 0 {
		goto ac
	}
	au = u
	av = B
	aw = 0
	goto d
v:
	if aD == 0 {
		goto k
	}
	Fn1868(m, k)
	a = m.M
	goto k
w:
	c5 = m.G0
	bv = 32
	o = c5 - bv
	m.G0 = o
	aK = k
	aL = k + bv
	aN = 0
	A = aK
	n = aL
	aM = aN
ad:
	c6 = Fn1142(m, n, A)
	a = m.M
	bw = 255
	if c6&bw != bw {
		goto ae
	}
	dC = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dJ
	if A == k {
		I = k
		goto l
	}
	aO = aM
af:
	H = k + aO
	K = H + -32
	c7 = Fn1142(m, o, K)
	a = m.M
	bx = 255
	if c7&bx != bx {
		I = H
		goto l
	}
	dK = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(H))) = dN
	by = aO + -32
	if by != 0 {
		aO = by
		goto af
	}
	I = k
l:
	dO = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(I))) = dR
ae:
	bz = 32
	bA = n + bz
	if bA != k+l<<5 {
		aK = n
		aL = bA
		aN = aM + bz
		A = aK
		n = aL
		aM = aN
		goto ad
	}
	m.G0 = o + 32
	goto e
m:
	m.G0 = aE + 4096
	goto e
B:
	Fn1138(m, k, l, aE, 128, base.B2i32(uint32(l) < 65))
	a = m.M
	goto m
x:
	aG = l
	goto y
z:
	ae = aF
	goto A
C:
	Fn1138(m, k, l, aI, ae, base.B2i32(uint32(l) < 65))
	a = m.M
	Fn1867(m, aI)
	a = m.M
	goto m
ac:
	aq = u
	a1 = C
ag:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+358)))
	if b6 == 0 {
		goto ah
	}
	b7 = b6 + -1
	b8 = aq + b7<<2
	c = *(*int32)(unsafe.Add(a, uint32(b8)+364))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+358)))
	if 5 <= uint32(ar) {
		goto ai
	}
	as = (5 - ar) & 65535
	J = *(*int32)(unsafe.Add(a, uint32(b8)+360))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+358)))
	if uint32(a2) < uint32(as) {
		goto aj
	}
	a3 = a2 - as
	*(*uint16)(unsafe.Add(a, uint32(J)+358)) = uint16(a3)
	ds = 5
	*(*uint16)(unsafe.Add(a, uint32(c)+358)) = uint16(ds)
	b9 = 4
	ca = as << (uint(b9) % 32)
	W = ar << (uint(b9) % 32)
	dt = base.B2i32(W == 0)
	if W == 0 {
		goto ak
	}
	base.MemoryCopy(m, c+ca, c, W)
ak:
	at = c + 176
	if W == 0 {
		goto al
	}
	base.MemoryCopy(m, at+ca, at, W)
al:
	a4 = a3 + 1
	cb = 4
	cc = a4 << (uint(cb) % 32)
	G = (a2 - a4) << (uint(cb) % 32)
	du = base.B2i32(G == 0)
	if G == 0 {
		goto am
	}
	base.MemoryCopy(m, c, J+cc, G)
am:
	cd = J + 176
	if G == 0 {
		goto an
	}
	base.MemoryCopy(m, at, cd+cc, G)
an:
	ce = 4
	cf = a3 << (uint(ce) % 32)
	cg = cd + cf
	d7 = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d8
	x = aq + b7<<(uint(ce)%32)
	d9 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ea
	ch = J + cf
	eb = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ec
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = eb
	ed = *(*int64)(unsafe.Add(a, uint32(x)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(x)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(x)+176)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(x)+184)) = eg
	ci = c + G
	eh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(ci))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = ei
	cj = at + G
	ej = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(cj))) = ek
	if a1 == 1 {
		au = u
		av = B
		aw = C
		goto d
	}
	ck = 2
	a5 = as << (uint(ck) % 32)
	a6 = c + 360
	cl = ar<<(uint(ck)%32) + 4
	if cl == 0 {
		goto ao
	}
	base.MemoryCopy(m, a6+a5, a6, cl)
ao:
	if a5 == 0 {
		goto ap
	}
	base.MemoryCopy(m, a6, J+a4<<2+360, a5)
ap:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+360))
	dv = 0
	*(*uint16)(unsafe.Add(a, uint32(cm)+356)) = uint16(dv)
	*(*int32)(unsafe.Add(a, uint32(cm)+352)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)+364))
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(cn)+356)) = uint16(dw)
	*(*int32)(unsafe.Add(a, uint32(cn)+352)) = c
	co = *(*int32)(unsafe.Add(a, uint32(c)+368))
	dx = 2
	*(*uint16)(unsafe.Add(a, uint32(co)+356)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(co)+352)) = c
	cp = *(*int32)(unsafe.Add(a, uint32(c)+372))
	dy = 3
	*(*uint16)(unsafe.Add(a, uint32(cp)+356)) = uint16(dy)
	*(*int32)(unsafe.Add(a, uint32(cp)+352)) = c
	cq = *(*int32)(unsafe.Add(a, uint32(c)+376))
	dz = 4
	*(*uint16)(unsafe.Add(a, uint32(cq)+356)) = uint16(dz)
	*(*int32)(unsafe.Add(a, uint32(cq)+352)) = c
	cr = *(*int32)(unsafe.Add(a, uint32(c)+380))
	dA = 5
	*(*uint16)(unsafe.Add(a, uint32(cr)+356)) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(cr)+352)) = c
ai:
	cs = a1 + -1
	if cs == 0 {
		au = u
		av = B
		aw = C
		goto d
	}
	aq = c
	a1 = cs
	goto ag
V:
	Fn1632(m, 360, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	db = *(*int32)(unsafe.Add(a, uint32(R)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = db
	dS = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(w))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	if s != Q {
		goto aq
	}
	bH = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	aP = s
	aQ = bH
n:
	de = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = de
	dY = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dY
	cx = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(cx)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	dZ = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d0
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(O)+358)))
	if uint32(aR) < 11 {
		goto ar
	}
	bJ = O
	bK = 0
as:
	al = *(*int32)(unsafe.Add(a, uint32(bJ)+352))
	if al != 0 {
		goto at
	}
	D = Fn1865(m, 408)
	a = m.M
	if D == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(D)+360)) = u
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+358)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(D)+352)) = aS
	aT = C + 1
	if aT == aS {
		goto av
	}
	df = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+356)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(u)+352)) = D
	v = D
	bM = aT
	E = aT
	bN = D
aw:
	T = Fn1865(m, 360)
	a = m.M
	if T == 0 {
		goto ax
	}
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(T)+358)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(T)+352)) = aU
	bO = E + -1
	if bO == aU {
		ao = T
		goto o
	}
	bP = bO
	am = T
ay:
	F = Fn1865(m, 408)
	a = m.M
	if F == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(F)+360)) = am
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(F)+358)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(F)+352)) = an
	*(*uint16)(unsafe.Add(a, uint32(am)+356)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(am)+352)) = F
	bQ = bP + -1
	if bQ == an {
		ao = F
		goto o
	}
	bP = bQ
	am = F
	goto ay
W:
	if t == Q {
		ah = t
		goto Z
	}
	bE = t + 32
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	s = bE
	R = t + 4
	S = c8
	goto X
o:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(v)+358)))
	if 11 <= uint32(aV) {
		goto aA
	}
	aW = aV + 1
	*(*uint16)(unsafe.Add(a, uint32(v)+358)) = uint16(aW)
	V = v + aV<<4
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = d4
	dm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dm
	d5 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(V)+176)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+184)) = d6
	*(*int32)(unsafe.Add(a, uint32(v+aW<<2)+360)) = ao
	*(*uint16)(unsafe.Add(a, uint32(ao)+356)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(ao)+352)) = v
	if E == 0 {
		a0 = v
		goto p
	}
	bS = E & 3
	if bS != 0 {
		goto aB
	}
	bZ = E
	aY = v
aC:
	if uint32(E) < 4 {
		a0 = aY
		goto p
	}
	b0 = bZ
	aZ = aY
aD:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+358)))
	ap = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ+do<<(uint(ap)%32))+360))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+358)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+dp<<(uint(ap)%32))+360))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+358)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+dq<<(uint(ap)%32))+360))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+358)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+dr<<(uint(ap)%32))+360))
	b5 = b0 + -4
	if b5 != 0 {
		b0 = b5
		aZ = b4
		goto aD
	}
	a0 = b4
p:
	t = aP
	O = a0
	P = aQ
	u = bN
	B = B + 1
	C = bM
	goto f
az:
	Fn1632(m, 408, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn1632(m, 360, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn80(m, 1070412, 43, 1100752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn1632(m, 408, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn1064(m, b+104)
	a = m.M
	Fn1064(m, b+120)
	a = m.M
	t = aj
	P = ak
	goto f
aq:
	aj = s + 32
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	dV = *(*int64)(unsafe.Add(a, uint32(s)+12))
	dW = *(*int64)(unsafe.Add(a, uint32(s)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dX = *(*int64)(unsafe.Add(a, uint32(s)+4))
	*(*int64)(unsafe.Add(a, uint32(N))) = dX
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = dc
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dW
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bI = -1
	if ak == bI {
		aP = aj
		aQ = bI
		goto n
	}
	dd = Fn1278(m, b+104, b+8)
	a = m.M
	if dd != 0 {
		goto aE
	}
	aP = aj
	aQ = ak
	goto n
ar:
	U = O + aR<<4
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	bR = 1
	dh = aR + bR
	*(*uint16)(unsafe.Add(a, uint32(O)+358)) = uint16(dh)
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = di
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(U)+184)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(U)+176)) = d3
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = dj
	P = dl
	Q = dk
	B = B + bR
	goto f
aF:
	v = al
	bM = C
	E = bL
	bN = u
	goto aw
at:
	bL = bK + 1
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(al)+358)))
	if 10 < uint32(dg) {
		bJ = al
		bK = bL
		goto as
	}
	goto aF
aA:
	Fn92(m, 1106808, 65, 1106904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bT = E
	aX = v
	bU = bS
aG:
	bV = -1
	bW = bT + bV
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+358)))
	bX = *(*int32)(unsafe.Add(a, uint32(aX+dn<<2)+360))
	bY = bU + bV
	if bY != 0 {
		bT = bW
		aX = bX
		bU = bY
		goto aG
	}
	bZ = bW
	aY = bX
	goto aC
aj:
	Fn92(m, 1106528, 79, 1106568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn92(m, 1106468, 51, 1106496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a5, c8, b, c9, a6, a7, x, N, q, a8, ab, g, V, n, y, da int32
	var z, A, db, a9, ap, ba, bb, bc, aq, bd, dc, ar, h, B, ac, as int32
	var be, O, dd, at, au, av, aw, ax, bf, bg, bh, bi, bj, ad, ay, bk int32
	var bl, bm, j, de, ae, bn, G, bo, bp, bq, br, bs, bt, df, s, af int32
	var C, D, dg, t, bu, bv, az, bw, bx, by, bz, dh, P, bA, H, aA int32
	var bB, bC, bD, bE, bF, bG, di, dj, dk, bH, aB, aC, bI, aD, bJ, aE int32
	var c, aF, W, aG, k, I, bK, bL, X, J, bM, aH, bN, bO, aI, bP int32
	var bQ, bR, bS, dl, bT, bU, bV, bW, aJ, aK, bX, bY, bZ, b0, aL, Q int32
	var R, b1, b2, dm, b3, dn, b4, do, b5, r, ag, p, i, dp, u, b6 int32
	var b7, b8, aM, b9, ca, cb, cc, aN, v, cd, ce, cf, K, S, cg, dq int32
	var ch, dr, ci, ds, cj, ck, aO, aP, cl, aQ, cm, cn, dt, l, co, Y int32
	var cp, L, Z, du, cq, aR, cr, cs, aS, ct, cu, cv, cw, cx, cy, cz int32
	var cA, aT, cB, aU, cC, cD, cE, aV, T, U, cF, cG, dv, cH, dw, cI int32
	var dx, cJ, dy, cK, dz, cL, w, dA, cM, cN, aW, aX, dB, d, cO, aY int32
	var aZ, dC, e, cP, a0, a1, dD, f, ah, cQ, cR, o, a2, cS, dE, cT int32
	var E, F, ai, aj, ak, cU, dF, cV, al, dG, cW, cX, cY, a3 int32
	var cZ, c0, dH, dI, dJ, dK, dL, dM, dN, dO, dP, c1, dQ, dR, c2, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, aa, a4, d2, d3, d4, d5, c3 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var am, c4, an, c5, ao, c6, c7, em, en int64
	a5 = 0
	c8 = m.G0
	b = c8 - 176
	m.G0 = b
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c9 < a5 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = b + 12
	N = b + 52
	q = b + 116
	a8 = 0
	ab = a7
	g = a8
	V = a8
	n = a5
r:
	Fn1167(m, b+48, ab)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if y != -1 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ap = da
e:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	if g != 0 {
		goto t
	}
	bb = 0
	aq = bb
	bd = bb
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	Fn1090(m, b+48)
	a = m.M
	a3 = b
f:
	m.G0 = a3 + 176
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cY
	a3 = cX
	goto f
q:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cW
	cX = b
	cY = cW
	goto g
p:
	dF = m.G0
	cV = 16
	al = dF - cV
	m.G0 = al
	Fn1266(m, al, l1)
	a = m.M
	dG = Fn1556(m, al, b+175, 1104740)
	a = m.M
	m.G0 = al + cV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dG
	a3 = b
	goto f
v:
	Fn92(m, 1106840, 97, 1106888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn80(m, 1070412, 43, 1100752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1632(m, 368, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	cX = b
	cY = aj
	goto g
z:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(N))) = c0
	dH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dI
	dc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	dJ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	if g == 0 {
		goto A
	}
	ar = n
	h = g
B:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+314)))
	if B != 0 {
		goto C
	}
	j = B
h:
	if ar == 0 {
		goto D
	}
	de = *(*int32)(unsafe.Add(a, uint32(h+j<<2)+320))
	ar = ar + -1
	h = de
	goto B
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1164(m, b+48, ab+16)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if db != -1 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		ap = a9
		goto e
	}
	Fn1868(m, A)
	a = m.M
	ap = a9
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	aq = ba
	bd = V
	goto u
b:
	cU = ab + 32
	if cU != a7+a6<<5 {
		ab = cU
		g = ai
		V = aj
		n = ak
		goto r
	}
	goto y
a:
	ai = E
	aj = V + 1
	ak = F
	goto b
i:
	o = Fn1865(m, 368)
	a = m.M
	if o == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o)+320)) = g
	a2 = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+314)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = a2
	cS = n + 1
	if cS == a2 {
		goto w
	}
	dE = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+312)) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = o
	if cR != n {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(o)+184)) = c7
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = cQ
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+314)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(o)+324)) = ah
	*(*uint16)(unsafe.Add(a, uint32(ah)+312)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(ah)+176)) = o
	em = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(o))) = em
	en = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = en
	E = o
	F = cS
	goto a
E:
	Fn1632(m, 320, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cP = 0
	a0 = 12
	a1 = 1100768
	dD = m.G0
	f = dD - 32
	m.G0 = f
	if uint32(a0) < uint32(v) {
		goto G
	}
	ao = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cP) <= uint32(v) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ao | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ao | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn92(m, 1101268, 81, 1101308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cO = 0
	aY = 11
	aZ = 1106744
	dC = m.G0
	e = dC - 32
	m.G0 = e
	if uint32(aY) < uint32(u) {
		goto K
	}
	an = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cO) <= uint32(u) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = an | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1632(m, 368, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cN = 0
	aW = 11
	aX = 1106744
	dB = m.G0
	d = dB - 32
	m.G0 = d
	if uint32(aW) < uint32(t) {
		goto O
	}
	am = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cN) <= uint32(t) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1632(m, 320, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	w = Fn1865(m, 320)
	a = m.M
	if w == 0 {
		goto E
	}
	dA = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+314)) = uint16(dA)
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(w)+176)) = cM
	*(*int32)(unsafe.Add(a, uint32(w)+188)) = z
	*(*int32)(unsafe.Add(a, uint32(w)+184)) = A
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = y
	ek = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = el
	E = w
	F = cM
	goto a
D:
	ae = h + 180
	if uint32(B) < 11 {
		goto R
	}
	bn = b + 144
	if uint32(j) < 5 {
		s = j
		af = bn
		C = 4
		goto c
	}
	switch j + -5 {
	case 0:
		s = j
		af = bn
		C = j
		goto c
	case 1:
		goto S
	default:
	}
	s = j + -7
	af = b + 136
	C = 6
c:
	D = Fn1865(m, 320)
	a = m.M
	if D == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D)+176)) = 0
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(h)+314)))
	t = dg + (C ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(D)+314)) = uint16(t)
	if 12 <= uint32(t) {
		goto N
	}
	bu = 12
	bv = ae + C*bu
	c2 = *(*int64)(unsafe.Add(a, uint32(bv)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = C + 1
	bx = t * bu
	if bx == 0 {
		goto T
	}
	base.MemoryCopy(m, D+180, ae+bw*12, bx)
T:
	by = t << 4
	if by == 0 {
		goto U
	}
	base.MemoryCopy(m, D, h+bw<<4, by)
U:
	*(*uint16)(unsafe.Add(a, uint32(h)+314)) = uint16(C)
	bz = h + C<<4
	dS = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(N))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	dU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dV
	P = *(*int32)(unsafe.Add(a, uint32(af)))
	bA = P + 180
	H = bA + s*12
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(P)+314)))
	if uint32(s) < uint32(aA) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(H))) = y
j:
	bG = P + s<<4
	dW = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = dX
	di = aA + 1
	*(*uint16)(unsafe.Add(a, uint32(P)+314)) = uint16(di)
	dY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dZ
	dj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	if az == -1 {
		E = g
		F = n
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d1
	bH = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if bH != 0 {
		goto W
	}
	ah = D
	c7 = c2
	cQ = az
	cR = 0
	goto i
X:
	if y != 0 {
		Fn1868(m, A)
		a = m.M
	}
	dL = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(x)+8))
	dO = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(O))) = dO
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = dN
	dP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dP
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	if base.I32_wrap_i64(c1) == -1 {
		ai = g
		aj = V
		ak = n
		goto b
	}
	Fn1064(m, b+152)
	a = m.M
	ai = g
	aj = V
	ak = n
	goto b
C:
	ac = h + 188
	as = 0
	be = B * 12
	O = h
Y:
	dd = *(*int32)(unsafe.Add(a, uint32(ac+-4)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(z) < uint32(at) {
		goto Z
	}
	au = at
aa:
	av = 0
	if au == av {
		ad = av
		goto k
	}
	aw = A
	ax = dd
	bf = au
ab:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bg != bh {
		goto ac
	}
	bi = 1
	bj = bf + -1
	if bj != 0 {
		aw = aw + bi
		ax = ax + bi
		bf = bj
		goto ab
	}
	ad = av
k:
	if ad != 0 {
		goto ad
	}
	ay = z - at
ae:
	bk = 0
	bl = (base.B2i32(bk < ay) - base.B2i32(ay < bk)) & 255
	if bl != 1 {
		goto af
	}
	bm = be + -12
	if bm != 0 {
		ac = ac + 12
		as = as + 1
		be = bm
		O = O + 16
		goto Y
	}
	j = B
	goto h
af:
	if bl == 0 {
		goto X
	}
	j = as
	goto h
Z:
	au = z
	goto aa
ac:
	ad = bg - bh
	goto k
ad:
	ay = ad
	goto ae
S:
	s = 0
	af = b + 136
	C = 5
	goto c
R:
	G = ae + j*12
	if uint32(j) < uint32(B) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(G))) = y
l:
	bt = h + j<<4
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(bt))) = dR
	df = B + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+314)) = uint16(df)
	E = g
	F = n
	goto a
ag:
	bo = j + 1
	bp = B - j
	bq = bp * 12
	if bq == 0 {
		goto ah
	}
	base.MemoryCopy(m, ae+bo*12, G, bq)
ah:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(G))) = y
	br = bp << 4
	if br == 0 {
		goto l
	}
	bs = 4
	base.MemoryCopy(m, h+bo<<(uint(bs)%32), h+j<<(uint(bs)%32), br)
	goto l
V:
	bB = s + 1
	bC = aA - s
	bD = bC * 12
	if bD == 0 {
		goto ai
	}
	base.MemoryCopy(m, bA+bB*12, H, bD)
ai:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(H))) = y
	bE = bC << 4
	if bE == 0 {
		goto j
	}
	bF = 4
	base.MemoryCopy(m, P+bB<<(uint(bF)%32), P+s<<(uint(bF)%32), bE)
	goto j
W:
	aC = D
	a4 = c2
	aD = h
	aE = 0
	aF = bH
	aG = az
	aB = aC
	aa = a4
	bI = aD
	bJ = aE
	c = aF
	W = aG
aj:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+312)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+314)))
	if uint32(I) < 11 {
		goto ak
	}
	bK = b + 144
	if 5 <= uint32(k) {
		goto al
	}
	r = 4
	ag = bK
	p = k
d:
	i = Fn1865(m, 368)
	a = m.M
	if i == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = 0
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+314)))
	u = dp + (r ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(i)+314)) = uint16(u)
	b6 = c + 180
	b7 = 12
	b8 = b6 + r*b7
	aM = *(*int32)(unsafe.Add(a, uint32(b8)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b8)+4))
	b9 = c + r<<4
	d6 = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d7
	if uint32(b7) <= uint32(u) {
		goto J
	}
	ca = r + 1
	cb = u * 12
	if cb == 0 {
		goto am
	}
	base.MemoryCopy(m, i+180, b6+ca*12, cb)
am:
	cc = u << 4
	if cc == 0 {
		goto an
	}
	base.MemoryCopy(m, i, c+ca<<4, cc)
an:
	*(*uint16)(unsafe.Add(a, uint32(c)+314)) = uint16(r)
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(N))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = d9
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+314)))
	v = aN + 1
	if 11 < uint32(aN) {
		goto F
	}
	if I-r != v {
		goto I
	}
	cd = v << 2
	if cd == 0 {
		goto ao
	}
	base.MemoryCopy(m, i+320, c+r<<2+324, cd)
ao:
	ce = 3
	cf = v & ce
	if uint32(aN) < uint32(ce) {
		aO = 0
		goto ap
	}
	K = 3
	S = i + 332
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(S+-12)))
	dq = K + -3
	*(*uint16)(unsafe.Add(a, uint32(cg)+312)) = uint16(dq)
	*(*int32)(unsafe.Add(a, uint32(cg)+176)) = i
	ch = *(*int32)(unsafe.Add(a, uint32(S+-8)))
	dr = K + -2
	*(*uint16)(unsafe.Add(a, uint32(ch)+312)) = uint16(dr)
	*(*int32)(unsafe.Add(a, uint32(ch)+176)) = i
	ci = *(*int32)(unsafe.Add(a, uint32(S+-4)))
	ds = K + -1
	*(*uint16)(unsafe.Add(a, uint32(ci)+312)) = uint16(ds)
	*(*int32)(unsafe.Add(a, uint32(ci)+176)) = i
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*uint16)(unsafe.Add(a, uint32(cj)+312)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(cj)+176)) = i
	ck = K + 4
	if 0-v&28+ck != 3 {
		K = ck
		S = S + 16
		goto aq
	}
	if cf == 0 {
		goto ar
	}
	aO = K + 1
ap:
	aP = aO
	cl = cf
	aQ = i + aO<<2 + 320
as:
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*uint16)(unsafe.Add(a, uint32(cm)+312)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(cm)+176)) = i
	cn = cl + -1
	if cn != 0 {
		aP = aP + 1
		cl = cn
		aQ = aQ + 4
		goto as
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ea = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	co = l + 180
	Y = co + p*12
	cp = 1
	L = p + cp
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l)+314)))
	du = Z + cp
	if uint32(p) < uint32(Z) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	cq = l + p<<4
	ec = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cq))) = ed
m:
	*(*uint16)(unsafe.Add(a, uint32(l)+314)) = uint16(du)
	cx = 2
	*(*int32)(unsafe.Add(a, uint32(l+L<<(uint(cx)%32))+320)) = aB
	cy = Z + cx
	if uint32(cy) <= uint32(L) {
		goto n
	}
	cz = Z - p
	cA = (cz + 1) & 3
	if cA == 0 {
		aV = L
		goto au
	}
	aT = L
	cB = cA
	aU = l + p<<2 + 324
av:
	cC = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*uint16)(unsafe.Add(a, uint32(cC)+312)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(cC)+176)) = l
	cD = aT + 1
	cE = cB + -1
	if cE != 0 {
		aT = cD
		cB = cE
		aU = aU + 4
		goto av
	}
	aV = cD
au:
	if uint32(cz) < 3 {
		goto n
	}
	T = aV
	U = l + aV<<2 + 332
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(U+-12)))
	*(*uint16)(unsafe.Add(a, uint32(cF)+312)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(cF)+176)) = l
	cG = *(*int32)(unsafe.Add(a, uint32(U+-8)))
	dv = T + 1
	*(*uint16)(unsafe.Add(a, uint32(cG)+312)) = uint16(dv)
	*(*int32)(unsafe.Add(a, uint32(cG)+176)) = l
	cH = *(*int32)(unsafe.Add(a, uint32(U+-4)))
	dw = T + 2
	*(*uint16)(unsafe.Add(a, uint32(cH)+312)) = uint16(dw)
	*(*int32)(unsafe.Add(a, uint32(cH)+176)) = l
	cI = *(*int32)(unsafe.Add(a, uint32(U)))
	dx = T + 3
	*(*uint16)(unsafe.Add(a, uint32(cI)+312)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(cI)+176)) = l
	cJ = T + 4
	if cy != cJ {
		T = cJ
		U = U + 16
		goto aw
	}
n:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	eg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eh
	if aM == -1 {
		E = g
		F = n
		goto a
	}
	cK = bJ + 1
	dz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dz
	ei = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	cL = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if cL == 0 {
		ah = i
		c7 = c3
		cQ = aM
		cR = cK
		goto i
	}
	aC = i
	a4 = c3
	aD = c
	aE = cK
	aF = cL
	aG = aM
	aB = aC
	aa = a4
	bI = aD
	bJ = aE
	c = aF
	W = aG
	goto aj
al:
	switch k + -5 {
	case 0:
		r = k
		ag = bK
		p = k
		goto d
	case 1:
		goto ax
	default:
	}
	r = 6
	ag = b + 136
	p = k + -7
	goto d
ak:
	bL = c + 180
	X = bL + k*12
	J = k + 1
	if uint32(k) < uint32(I) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	bM = c + k<<4
	d2 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(bM))) = d3
o:
	dl = I + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+314)) = uint16(dl)
	bT = 2
	*(*int32)(unsafe.Add(a, uint32(c+J<<(uint(bT)%32))+320)) = aB
	bU = I + bT
	if uint32(bU) <= uint32(J) {
		E = g
		F = n
		goto a
	}
	bV = I - k
	bW = (bV + 1) & 3
	if bW == 0 {
		aL = J
		goto az
	}
	aJ = J
	aK = c + k<<2 + 324
	bX = bW
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*uint16)(unsafe.Add(a, uint32(bY)+312)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(bY)+176)) = c
	bZ = aJ + 1
	b0 = bX + -1
	if b0 != 0 {
		aJ = bZ
		aK = aK + 4
		bX = b0
		goto aA
	}
	aL = bZ
az:
	if uint32(bV) < 3 {
		E = g
		F = n
		goto a
	}
	Q = aL
	R = c + aL<<2 + 332
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(R+-12)))
	*(*uint16)(unsafe.Add(a, uint32(b1)+312)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b1)+176)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(R+-8)))
	dm = Q + 1
	*(*uint16)(unsafe.Add(a, uint32(b2)+312)) = uint16(dm)
	*(*int32)(unsafe.Add(a, uint32(b2)+176)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(R+-4)))
	dn = Q + 2
	*(*uint16)(unsafe.Add(a, uint32(b3)+312)) = uint16(dn)
	*(*int32)(unsafe.Add(a, uint32(b3)+176)) = c
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	do = Q + 3
	*(*uint16)(unsafe.Add(a, uint32(b4)+312)) = uint16(do)
	*(*int32)(unsafe.Add(a, uint32(b4)+176)) = c
	b5 = Q + 4
	if bU != b5 {
		Q = b5
		R = R + 16
		goto aB
	}
	E = g
	F = n
	goto a
ay:
	aH = I - k
	bN = aH * 12
	if bN == 0 {
		goto aC
	}
	base.MemoryCopy(m, bL+J*12, X, bN)
aC:
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	bO = 4
	aI = c + k<<(uint(bO)%32)
	bP = aH << (uint(bO) % 32)
	if bP == 0 {
		goto aD
	}
	base.MemoryCopy(m, c+J<<4, aI, bP)
aD:
	d4 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = d5
	bQ = aH << 2
	if bQ == 0 {
		goto o
	}
	bR = c + 320
	bS = 2
	base.MemoryCopy(m, bR+k<<(uint(bS)%32)+8, bR+J<<(uint(bS)%32), bQ)
	goto o
ax:
	r = 5
	ag = b + 136
	p = 0
	goto d
at:
	aR = Z - p
	cr = aR * 12
	if cr == 0 {
		goto aE
	}
	base.MemoryCopy(m, co+L*12, Y, cr)
aE:
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	cs = 4
	aS = l + p<<(uint(cs)%32)
	ct = aR << (uint(cs) % 32)
	if ct == 0 {
		goto aF
	}
	base.MemoryCopy(m, l+L<<4, aS, ct)
aF:
	ee = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = ef
	cu = aR << 2
	if cu == 0 {
		goto m
	}
	cv = l + 320
	cw = 2
	base.MemoryCopy(m, cv+p<<(uint(cw)%32)+8, cv+L<<(uint(cw)%32), cu)
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aW
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aW
	c4 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c4 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c4 | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = an | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	c5 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c5 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c5 | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ao | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ao | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a0
	c6 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c6 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c6 | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cy, b, cz, ao, a3, a4, a5, U, ap, a6, aq, V, j, n, O, cA int32
	var W, ar, h, X, as, at, a7, cB, a8, a9, o, cC, Y, ba, bb, au int32
	var cD, P, Q, cE, u, bc, Z, bd, cF, cG, be, aa, A, cH, v, bf int32
	var ab, bg, cI, cJ, cK, av, R, aw, ac, ad, bh, bi, bj, ax, cL, cM int32
	var cN, bk, bl, ay, g, az, bm, aA, aB, aC, S, aD, k, B, bn, G int32
	var C, cO, bo, bp, cP, bq, br, bs, cQ, bt, bu, bv, bw, aE, aF, bx int32
	var by, bz, bA, aG, H, I, bB, bC, cR, bD, cS, bE, cT, bF, w, q int32
	var ae, i, cU, x, af, cV, aH, bG, cW, aI, t, bH, bI, bJ, D, J int32
	var bK, cX, bL, cY, bM, cZ, bN, bO, aJ, aK, aL, bP, bQ, bR, c0, bS int32
	var K, l, E, T, c1, c2, bT, bU, c3, bV, bW, bX, bY, bZ, b0, b1 int32
	var aM, b2, aN, b3, b4, b5, aO, L, N, b6, b7, c4, b8, c5, b9, c6 int32
	var ca, c7, cb, c8, cc, F, c9, cd, ce, aP, aQ, da, c, cf, aR, aS int32
	var db, d, cg, aT, aU, dc, e, ch, aV, aW, dd, f, ag, ci, cj, p int32
	var aX, ck, de, cl, df, y, z, aY, aZ, a0, cm, r, a1, cn, co, a2 int32
	var dg, cp, dh, cq, s, di, dj, cr, ah, dk, ai int32
	var aj, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, ak, cs int64
	var al, ct, am, cu, an, cv, dy, cw, cx int64
	cy = m.G0
	b = cy - 128
	m.G0 = b
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cz != -2147483628 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	a5 = a3 << 4
	U = ao + a5
	if a3 != 0 {
		goto n
	}
	ap = 0
	r = b
	a1 = ao
	cn = ap
	co = ap
	a2 = ap
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = co
	cw = *(*int64)(unsafe.Add(a, uint32(r)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cw
	*(*int64)(unsafe.Add(a, uint32(r))) = cw
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dg
	if U == a1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+104)) = a2
	cp = 4
	dh = m.G0
	cq = 32
	s = dh - cq
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r + 104
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32(U-a1)>>(uint(cp)%32)) + a2
	cx = 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(cx)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(cx)%64) | base.I64_extend_i32_u(s+cp)
	di = Fn1273(m, 1049375, s+16)
	a = m.M
	m.G0 = s + cq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = di
	Fn1099(m, r)
	a = m.M
	ai = r
b:
	m.G0 = ai + 128
	return
m:
	dj = m.G0
	cr = 16
	ah = dj - cr
	m.G0 = ah
	Fn1266(m, ah, l1)
	a = m.M
	dk = Fn1556(m, ah, b+127, 1104756)
	a = m.M
	m.G0 = ah + cr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dk
	ai = b
	goto b
q:
	Fn92(m, 1106840, 97, 1106888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn80(m, 1070412, 43, 1100752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1632(m, 232, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a6 = 0
	aq = ao
	V = a6
	j = a6
	n = 0
t:
	Fn1164(m, b+104, aq)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != -1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	cA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cA
	Fn1099(m, b+12)
	a = m.M
	ai = b
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	r = b
	a1 = U
	cn = aY
	co = aZ
	a2 = int32(uint32(a5+-16)>>4) + 1
	goto o
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if j == 0 {
		goto w
	}
	ar = n
	h = j
x:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h)+182)))
	if X != 0 {
		goto y
	}
	o = X
d:
	if ar == 0 {
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h+o<<2)+184))
	ar = ar + -1
	h = cC
	goto x
e:
	cm = aq + 16
	if cm != U {
		aq = cm
		V = aY
		j = aZ
		n = a0
		goto t
	}
	goto v
a:
	aY = V + 1
	aZ = y
	a0 = z
	goto e
f:
	p = Fn1865(m, 232)
	a = m.M
	if p == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = j
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+182)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = aX
	ck = n + 1
	if ck == aX {
		goto r
	}
	de = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+180)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = p
	if cj != n {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	cl = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+182)) = uint16(cl)
	dy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = dy
	df = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = ag
	*(*uint16)(unsafe.Add(a, uint32(ag)+180)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(ag)+176)) = p
	y = p
	z = ck
	goto a
A:
	Fn1632(m, 184, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ch = 0
	aV = 12
	aW = 1100768
	dd = m.G0
	f = dd - 32
	m.G0 = f
	if uint32(aV) < uint32(t) {
		goto C
	}
	an = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ch) <= uint32(t) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = an | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = an | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn92(m, 1101268, 81, 1101308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cg = 0
	aT = 11
	aU = 1106744
	dc = m.G0
	e = dc - 32
	m.G0 = e
	if uint32(aT) < uint32(x) {
		goto G
	}
	am = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cg) <= uint32(x) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = am | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = am | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1632(m, 232, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cf = 0
	aR = 11
	aS = 1106744
	db = m.G0
	d = db - 32
	m.G0 = d
	if uint32(aR) < uint32(v) {
		goto K
	}
	al = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cf) <= uint32(v) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1632(m, 184, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ce = 0
	aP = 11
	aQ = 1106744
	da = m.G0
	c = da - 32
	m.G0 = c
	if uint32(aP) < uint32(u) {
		goto O
	}
	ak = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ce) <= uint32(u) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1632(m, 184, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	F = Fn1865(m, 184)
	a = m.M
	if F == 0 {
		goto A
	}
	c9 = 1
	*(*uint16)(unsafe.Add(a, uint32(F)+182)) = uint16(c9)
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(F)+176)) = cd
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F))) = O
	y = F
	z = cd
	goto a
z:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h)+182)))
	if uint32(Y) < 11 {
		goto R
	}
	if uint32(o) < 5 {
		P = 4
		goto g
	}
	switch o + -5 {
	case 0:
		P = o
		goto g
	case 1:
		be = 0
		aa = 5
		goto S
	default:
	}
	be = o + -7
	aa = 6
S:
	A = Fn1865(m, 184)
	a = m.M
	if A == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A)+176)) = 0
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(h)+182)))
	v = cH + (aa ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(A)+182)) = uint16(v)
	if 12 <= uint32(v) {
		goto J
	}
	bf = 4
	ab = h + aa<<(uint(bf)%32)
	bg = v << (uint(bf) % 32)
	if bg == 0 {
		goto T
	}
	base.MemoryCopy(m, A, ab+16, bg)
T:
	*(*uint16)(unsafe.Add(a, uint32(h)+182)) = uint16(aa)
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	dm = *(*int64)(unsafe.Add(a, uint32(ab)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(A)+182)))
	av = A
	R = be
	aw = cK
	ac = A
	ad = cI
U:
	bh = aw & 65535
	if uint32(bh) <= uint32(R) {
		goto h
	}
	bi = (bh - R) << 4
	if bi == 0 {
		goto h
	}
	bj = ac + R<<4
	base.MemoryCopy(m, bj+16, bj, bi)
h:
	ax = ac + R<<4
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = W
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(ax))) = O
	cL = aw + 1
	*(*uint16)(unsafe.Add(a, uint32(ac)+182)) = uint16(cL)
	dn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	cM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	if ad == -1 {
		y = j
		z = n
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	do = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	bk = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if bk != 0 {
		goto V
	}
	ag = av
	ci = ad
	cj = 0
	goto f
W:
	Fn1064(m, b+104)
	a = m.M
	aY = V
	aZ = j
	a0 = n
	goto e
y:
	as = h
	at = 0
	a7 = X << 4
X:
	cB = Fn1142(m, b+104, as)
	a = m.M
	a8 = cB & 255
	if a8 != 1 {
		goto Y
	}
	a9 = a7 + -16
	if a9 != 0 {
		as = as + 16
		at = at + 1
		a7 = a9
		goto X
	}
	o = X
	goto d
Y:
	if a8 == 0 {
		goto W
	}
	o = at
	goto d
g:
	Q = Fn1865(m, 184)
	a = m.M
	if Q == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+176)) = 0
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(h)+182)))
	u = cE + (P ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(Q)+182)) = uint16(u)
	if 12 <= uint32(u) {
		goto N
	}
	bc = 4
	Z = h + P<<(uint(bc)%32)
	bd = u << (uint(bc) % 32)
	if bd == 0 {
		goto Z
	}
	base.MemoryCopy(m, Q, Z+16, bd)
Z:
	*(*uint16)(unsafe.Add(a, uint32(h)+182)) = uint16(P)
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	dl = *(*int64)(unsafe.Add(a, uint32(Z)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dl
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	av = Q
	R = o
	aw = P
	ac = h
	ad = cF
	goto U
R:
	if uint32(Y) <= uint32(o) {
		goto i
	}
	ba = (Y - o) << 4
	if ba == 0 {
		goto i
	}
	bb = h + o<<4
	base.MemoryCopy(m, bb+16, bb, ba)
i:
	au = h + o<<4
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(au))) = O
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = aj
	cD = Y + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+182)) = uint16(cD)
	y = j
	z = n
	goto a
V:
	ay = h
	az = bk
	aA = 0
	aC = av
	aD = ad
	bl = ay
	g = az
	bm = aA
	aB = aC
	S = aD
aa:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+180)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(g)+182)))
	if uint32(B) < 11 {
		goto ab
	}
	bn = b + 64
	if 5 <= uint32(k) {
		goto ac
	}
	w = 4
	q = k
	ae = bn
c:
	i = Fn1865(m, 232)
	a = m.M
	if i == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = 0
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(g)+182)))
	x = cU + (w ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(i)+182)) = uint16(x)
	af = g + w<<4
	dr = *(*int64)(unsafe.Add(a, uint32(af)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	cV = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	if 12 <= uint32(x) {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	bG = x << 4
	if bG == 0 {
		goto ad
	}
	base.MemoryCopy(m, i, af+16, bG)
ad:
	*(*uint16)(unsafe.Add(a, uint32(g)+182)) = uint16(w)
	ds = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+182)))
	t = aI + 1
	if 11 < uint32(aI) {
		goto B
	}
	if B-w != t {
		goto E
	}
	bH = t << 2
	if bH == 0 {
		goto ae
	}
	base.MemoryCopy(m, i+184, g+w<<2+188, bH)
ae:
	bI = 3
	bJ = t & bI
	if uint32(aI) < uint32(bI) {
		aJ = 0
		goto af
	}
	D = 3
	J = i + 196
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(J+-12)))
	cX = D + -3
	*(*uint16)(unsafe.Add(a, uint32(bK)+180)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(bK)+176)) = i
	bL = *(*int32)(unsafe.Add(a, uint32(J+-8)))
	cY = D + -2
	*(*uint16)(unsafe.Add(a, uint32(bL)+180)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(bL)+176)) = i
	bM = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	cZ = D + -1
	*(*uint16)(unsafe.Add(a, uint32(bM)+180)) = uint16(cZ)
	*(*int32)(unsafe.Add(a, uint32(bM)+176)) = i
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*uint16)(unsafe.Add(a, uint32(bN)+180)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(bN)+176)) = i
	bO = D + 4
	if 0-t&28+bO != 3 {
		D = bO
		J = J + 16
		goto ag
	}
	if bJ == 0 {
		goto ah
	}
	aJ = D + 1
af:
	aK = aJ
	aL = i + aJ<<2 + 184
	bP = bJ
ai:
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*uint16)(unsafe.Add(a, uint32(bQ)+180)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(bQ)+176)) = i
	bR = bP + -1
	if bR != 0 {
		aK = aK + 1
		aL = aL + 4
		bP = bR
		goto ai
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	dt = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bS = 1
	K = q + bS
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = l + q<<4
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l)+182)))
	c1 = T + bS
	if uint32(q) < uint32(T) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S
	du = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = du
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c2
j:
	*(*uint16)(unsafe.Add(a, uint32(l)+182)) = uint16(c1)
	bY = 2
	*(*int32)(unsafe.Add(a, uint32(l+K<<(uint(bY)%32))+184)) = aB
	bZ = T + bY
	if uint32(bZ) <= uint32(K) {
		goto k
	}
	b0 = T - q
	b1 = (b0 + 1) & 3
	if b1 == 0 {
		aO = K
		goto ak
	}
	aM = K
	b2 = b1
	aN = l + q<<2 + 188
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*uint16)(unsafe.Add(a, uint32(b3)+180)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(b3)+176)) = l
	b4 = aM + 1
	b5 = b2 + -1
	if b5 != 0 {
		aM = b4
		b2 = b5
		aN = aN + 4
		goto al
	}
	aO = b4
ak:
	if uint32(b0) < 3 {
		goto k
	}
	L = aO
	N = l + aO<<2 + 196
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(N+-12)))
	*(*uint16)(unsafe.Add(a, uint32(b6)+180)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b6)+176)) = l
	b7 = *(*int32)(unsafe.Add(a, uint32(N+-8)))
	c4 = L + 1
	*(*uint16)(unsafe.Add(a, uint32(b7)+180)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(b7)+176)) = l
	b8 = *(*int32)(unsafe.Add(a, uint32(N+-4)))
	c5 = L + 2
	*(*uint16)(unsafe.Add(a, uint32(b8)+180)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(b8)+176)) = l
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	c6 = L + 3
	*(*uint16)(unsafe.Add(a, uint32(b9)+180)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(b9)+176)) = l
	ca = L + 4
	if bZ != ca {
		L = ca
		N = N + 16
		goto am
	}
k:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	dw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dw
	if aH == -1 {
		y = j
		z = n
		goto a
	}
	cb = bm + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c8
	dx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	cc = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if cc == 0 {
		ag = i
		ci = aH
		cj = cb
		goto f
	}
	ay = g
	az = cc
	aA = cb
	aC = i
	aD = aH
	bl = ay
	g = az
	bm = aA
	aB = aC
	S = aD
	goto aa
ac:
	switch k + -5 {
	case 0:
		w = k
		q = k
		ae = bn
		goto c
	case 1:
		goto an
	default:
	}
	w = 6
	q = k + -7
	ae = b + 56
	goto c
ab:
	G = k + 1
	C = g + k<<4
	if uint32(k) < uint32(B) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	dp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = dp
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cO
l:
	cQ = B + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+182)) = uint16(cQ)
	bt = 2
	*(*int32)(unsafe.Add(a, uint32(g+G<<(uint(bt)%32))+184)) = aB
	bu = B + bt
	if uint32(bu) <= uint32(G) {
		y = j
		z = n
		goto a
	}
	bv = B - k
	bw = (bv + 1) & 3
	if bw == 0 {
		aG = G
		goto ap
	}
	aE = G
	aF = g + k<<2 + 188
	bx = bw
aq:
	by = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*uint16)(unsafe.Add(a, uint32(by)+180)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(by)+176)) = g
	bz = aE + 1
	bA = bx + -1
	if bA != 0 {
		aE = bz
		aF = aF + 4
		bx = bA
		goto aq
	}
	aG = bz
ap:
	if uint32(bv) < 3 {
		y = j
		z = n
		goto a
	}
	H = aG
	I = g + aG<<2 + 196
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(I+-12)))
	*(*uint16)(unsafe.Add(a, uint32(bB)+180)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(bB)+176)) = g
	bC = *(*int32)(unsafe.Add(a, uint32(I+-8)))
	cR = H + 1
	*(*uint16)(unsafe.Add(a, uint32(bC)+180)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(bC)+176)) = g
	bD = *(*int32)(unsafe.Add(a, uint32(I+-4)))
	cS = H + 2
	*(*uint16)(unsafe.Add(a, uint32(bD)+180)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(bD)+176)) = g
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	cT = H + 3
	*(*uint16)(unsafe.Add(a, uint32(bE)+180)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(bE)+176)) = g
	bF = H + 4
	if bu != bF {
		H = bF
		I = I + 16
		goto ar
	}
	y = j
	z = n
	goto a
ao:
	bo = B - k
	bp = bo << 4
	if bp == 0 {
		goto as
	}
	base.MemoryCopy(m, g+G<<4, C, bp)
as:
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	dq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = dq
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cP
	bq = bo << 2
	if bq == 0 {
		goto l
	}
	br = g + 184
	bs = 2
	base.MemoryCopy(m, br+k<<(uint(bs)%32)+8, br+G<<(uint(bs)%32), bq)
	goto l
an:
	w = 5
	q = 0
	ae = b + 56
	goto c
aj:
	bT = T - q
	bU = bT << 4
	if bU == 0 {
		goto at
	}
	base.MemoryCopy(m, l+K<<4, E, bU)
at:
	*(*int32)(unsafe.Add(a, uint32(E))) = S
	dv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = dv
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c3
	bV = bT << 2
	if bV == 0 {
		goto j
	}
	bW = l + 184
	bX = 2
	base.MemoryCopy(m, bW+q<<(uint(bX)%32)+8, bW+K<<(uint(bX)%32), bV)
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
	cs = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cs | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cs | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	ct = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ct | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ct | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = am | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = am | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	cu = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cu | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cu | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = an | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = an | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aV
	cv = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cv | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cv | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ai = r
	goto b
}
func Fn1277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, b, au, v, l, w, x, K, L, y, N, z, A, j, h, O int32
	var P, B, av, n, Q, o, p, C, D, R, aw, S, c, ax, T, U int32
	var ay, V, d, az, aA, W, q, aB, aC, r, aD, g, E, X, aE, Y int32
	var F, aF, aG, aH, aI, aJ, G, Z, i, aa, ab, H, I, aK, ac, ad int32
	var ae, af, aL, ag, e, aM, s, ah, ai, aN, aj, t, aO, aP, ak, f int32
	var aQ, k, al, am, u, an, aR int32
	var J, ao, ap, aq, aS, ar, as int64
	at = m.G0
	b = at - 96
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au != -2147483628 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l << 4
	x = v + w
	if l != 0 {
		goto e
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	H = v
	I = K
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	aS = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == -1 {
		goto a
	}
	if x == H {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	af = 4
	aL = m.G0
	ag = 32
	e = aL - ag
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(x-H)>>(uint(af)%32)) + I
	ar = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(ar)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(ar)%64) | base.I64_extend_i32_u(e+af)
	aM = Fn1273(m, 1049375, e+16)
	a = m.M
	m.G0 = e + ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	if ad == 0 {
		goto g
	}
	s = ae
	ah = ad
h:
	Fn1064(m, s)
	a = m.M
	Fn1064(m, s+16)
	a = m.M
	ai = ah + -1
	if ai != 0 {
		s = s + 32
		ah = ai
		goto h
	}
g:
	if ac != 0 {
		Fn1868(m, ae)
		a = m.M
	}
a:
	m.G0 = b + 96
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j == 0 {
		goto i
	}
	am = j
	u = al
j:
	Fn1064(m, u)
	a = m.M
	Fn1064(m, u+16)
	a = m.M
	an = am + -1
	if an != 0 {
		am = an
		u = u + 32
		goto j
	}
i:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aR == 0 {
		goto a
	}
	Fn1868(m, al)
	a = m.M
	goto a
k:
	aP = m.G0
	ak = 32
	f = aP - ak
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1102632
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 95
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	as = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(as)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(as)%64) | base.I64_extend_i32_u(f+4)
	aQ = Fn1273(m, 1049375, f+16)
	a = m.M
	m.G0 = f + ak
	k = aQ
	goto b
l:
	Fn34(m, 8, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aN = m.G0
	aj = 16
	t = aN - aj
	m.G0 = t
	Fn1266(m, t, l1)
	a = m.M
	aO = Fn1556(m, t, b+95, 1104788)
	a = m.M
	m.G0 = t + aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	goto a
e:
	L = 32768
	if uint32(l) < uint32(L) {
		goto m
	}
	y = L
n:
	N = y << 5
	z = Fn1865(m, N)
	a = m.M
	if z == 0 {
		goto l
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	j = A
	h = v
	O = w
	P = z
	B = A
o:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if av != -2147483628 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if n == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	Fn1164(m, b+72, Q)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == -1 {
		k = o
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	if n == 1 {
		goto q
	}
	Fn1164(m, b+72, Q+16)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D != -1 {
		goto r
	}
	T = C
s:
	Fn1064(m, b+56)
	a = m.M
	k = T
	goto b
m:
	y = l
	goto n
t:
	H = x
	I = int32(uint32(w+-16)>>4) + 1
	goto f
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != aC {
		G = P
		goto c
	}
	r = b + 12
	aD = m.G0
	g = aD - 16
	m.G0 = g
	E = 4
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = X << 1
	if uint32(E) < uint32(Y) {
		goto v
	}
	F = E
w:
	Fn1145(m, g+E, X, aE, F, 8, 32)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aF != 1 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, aG, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aA = m.G0
	W = 16
	q = aA - W
	m.G0 = q
	Fn1266(m, q, h)
	a = m.M
	aB = Fn1556(m, q, b+95, 1102632)
	a = m.M
	m.G0 = q + W
	k = aB
	goto b
r:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if n == 2 {
		goto u
	}
	U = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	ay = m.G0
	V = 32
	d = ay - V
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = (n+268435454)&268435455 + U
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(aq)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(aq)%64) | base.I64_extend_i32_u(d+4)
	az = Fn1273(m, 1049375, d+16)
	a = m.M
	m.G0 = d + V
	Fn1064(m, b+24)
	a = m.M
	Fn1064(m, b+40)
	a = m.M
	k = az
	goto b
q:
	R = 1
	aw = m.G0
	S = 32
	c = aw - S
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1102632
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	ao = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(ao)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(R)<<(uint(ao)%64) | base.I64_extend_i32_u(c+4)
	ax = Fn1273(m, 1049375, c+16)
	a = m.M
	m.G0 = c + S
	T = ax
	goto s
c:
	Z = 16
	i = G + B
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int64)(unsafe.Add(a, uint32(i+24))) = ap
	*(*int32)(unsafe.Add(a, uint32(i+20))) = C
	*(*int32)(unsafe.Add(a, uint32(i+Z))) = D
	*(*int64)(unsafe.Add(a, uint32(i+8))) = J
	*(*int32)(unsafe.Add(a, uint32(i+4))) = o
	aa = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = O + -16
	if ab != 0 {
		j = aa
		h = h + Z
		O = ab
		P = G
		B = B + 32
		goto o
	}
	goto t
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = aJ
	goto c
v:
	F = Y
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aI
	m.G0 = g + 16
	goto y
}
func Fn1392(m *base.Module) int32 {
	a := m.M
	var f, ML, b, MM, MN, MO, MP, MQ, sI, sJ, MR, sK, MS, sL, MT, MU int32
	var MV, cO, sM, hM, MW, MX, MY, MZ, sN, M0, sO, mk, M1, hN, M2, hO int32
	var M3, dd, sP, M4, sQ, sR, ml, M5, M6, M7, M8, M9, hP, B, sS, Na int32
	var Nb, Nc, Nd, sT, ay, sU, sV, Ne, Nf, Ng, Nh, Ni, eG, eH, Nj, sW int32
	var cd, Nk, mm, Nl, Nm, Nn, No, az, Np, sX, Nq, sY, ce, Nr, Ns, Nt int32
	var Nu, Nv, aJ, Nw, Nx, Ny, Nz, NA, cf, NB, NC, sZ, cg, ND, NE, NF int32
	var NG, NH, mn, NI, s0, NJ, s1, ch, NK, de, df, s2, NL, ci, NM, NN int32
	var NO, NP, NQ, NR, dg, s3, NS, cj, NT, NU, NV, NW, NX, NY, NZ, N0 int32
	var N1, N2, N3, N4, N5, s4, dh, s5, N6, ck, N7, N8, N9, Oa, Ob, Oc int32
	var Od, Oe, Of, Og, Oh, Oi, Oj, hQ, di, s6, Ok, bN, Ol, Om, On, Oo int32
	var Op, Oq, Or, s7, dj, s8, Os, Ot, s9, ta, tb, Ou, tc, cl, Ov, Ow int32
	var td, Ox, Oy, hR, te, mo, Oz, dk, tf, OA, tg, th, mp, OB, OC, OD int32
	var OE, OF, mq, mr, OG, OH, ms, A, ti, tj, fG, mt, q, a3, k, o int32
	var s, t, u, l, n, g, hS, r, i, aK, aL, aM, aN, p, a4, a5 int32
	var v, OI, d, OJ, OK, eI, hT, OL, mu, OM, dl, tk, ON, tl, tm, mv int32
	var OO, OP, OQ, OR, OS, D, Q, OT, OU, OV, mw, OW, OX, OY, OZ, O0 int32
	var O1, tn, dm, O2, O3, O4, O5, to, dn, O6, tp, O7, tq, do, O8, O9 int32
	var Pa, tr, dp, Pb, Pc, Pd, Pe, bO, Pf, Pg, Ph, Pi, Pj, hU, ts, tt int32
	var Pk, mx, Pl, Pm, Pn, Po, Pp, Pq, Pr, dq, cP, Ps, cm, Pt, Pu, Pv int32
	var Pw, Px, Py, Pz, tu, PA, PB, PC, PD, PE, PF, PG, PH, tv, tw, tx int32
	var PI, my, PJ, ty, PK, tz, tA, tB, PL, mz, PM, tC, tD, PN, tE, PO int32
	var PP, PQ, tF, PR, bP, PS, PT, PU, PV, PW, hV, tG, tH, PX, mA, PY int32
	var PZ, P0, P1, P2, P3, P4, dr, P5, P6, P7, tI, ds, P8, P9, Qa, tJ int32
	var Qb, tK, dt, Qc, Qd, tL, du, Qe, Qf, bQ, Qg, Qh, Qi, Qj, Qk, hW int32
	var tM, tN, Ql, mB, Qm, Qn, Qo, Qp, Qq, Qr, Qs, dv, Qt, Qu, tO, hX int32
	var Qv, bR, Qw, Qx, Qy, Qz, QA, hY, tP, tQ, QB, mC, QC, QD, QE, QF int32
	var QG, QH, QI, dw, QJ, QK, tR, hZ, QL, bS, QM, QN, QO, QP, QQ, h0 int32
	var tS, tT, QR, mD, QS, QT, QU, QV, QW, QX, QY, dx, QZ, Q0, tU, h1 int32
	var Q1, bT, Q2, Q3, Q4, Q5, Q6, h2, tV, tW, Q7, mE, Q8, Q9, Ra, Rb int32
	var Rc, Rd, Re, dy, Rf, Rg, tX, mF, Rh, bU, Ri, Rj, Rk, Rl, Rm, h3 int32
	var tY, tZ, Rn, mG, Ro, Rp, Rq, Rr, Rs, Rt, Ru, dz, Rv, Rw, Rx, Ry int32
	var t0, dA, Rz, RA, RB, t1, dB, RC, RD, RE, bV, RF, RG, RH, RI, RJ int32
	var h4, t2, t3, RK, mH, RL, RM, RN, RO, RP, RQ, RR, dC, t4, RS, RT int32
	var t5, RU, t6, RV, t7, dD, RW, RX, t8, dE, RY, RZ, t9, dF, R0, R1 int32
	var ua, dG, R2, R3, ub, dH, R4, R5, uc, ud, ue, uf, ug, R6, uh, dI int32
	var R7, R8, ui, dJ, R9, fH, mI, a6, uj, uk, ul, mJ, um, Sa, un, uo int32
	var up, mK, uq, Sb, ur, Sc, us, ut, uu, mL, uv, Sd, Se, uw, ux, Sf int32
	var bW, Sg, Sh, Si, Sj, Sk, h5, uy, uz, Sl, mM, Sm, Sn, So, Sp, Sq int32
	var Sr, Ss, dK, uA, St, Su, Sv, uB, Sw, bX, Sx, Sy, Sz, SA, SB, h6 int32
	var uC, uD, SC, mN, SD, SE, SF, SG, SH, SI, SJ, dL, uE, uF, uG, SK int32
	var a7, bY, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bZ, b0, b1, b2 int32
	var bi, b3, b4, bj, SL, uH, SM, uI, cn, SN, uJ, SO, SP, eJ, SQ, dM int32
	var uK, mO, uL, uM, uN, uO, uP, uQ, uR, uS, mP, uT, uU, uV, uW, uX int32
	var uY, SR, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int32
	var mQ, im, mR, in, mS, mT, io, ip, iq, mU, mV, mW, mX, mY, ir, mZ int32
	var m0, m1, bk, uZ, u0, u1, m2, u2, SS, u3, u4, u5, m3, u6, ST, u7 int32
	var SU, u8, u9, va, m4, vb, SV, cx, dN, eK, vc, vd, ve, dO, dP, dQ int32
	var dR, dS, vf, vg, vh, eL, SW, vi, SX, aO, SY, aP, SZ, S0, S1, vj int32
	var S2, S3, S4, S5, is, vk, vl, S6, m5, S7, S8, S9, Ta, Tb, Tc, Td int32
	var am, aQ, vm, Te, vn, Tf, vo, vp, vq, m6, vr, Tg, vs, vt, vu, m7 int32
	var vv, Th, vw, Ti, vx, vy, vz, m8, vA, Tj, Tk, Tl, Tm, Tn, To, Tp int32
	var Tq, Tr, m9, Ts, it, vB, Tt, Tu, eM, Tv, an, ao, ap, aq, ar, as int32
	var at, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, bl, vC, vD, vE, na int32
	var vF, Tw, vG, vH, vI, nb, vJ, Tx, vK, Ty, vL, vM, vN, nc, vO, Tz int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, cy, dT, eN, vP, vQ, vR int32
	var dU, dV, dW, dX, dY, vS, vT, vU, TA, vV, TB, aA, TC, K, TD, TE int32
	var TF, vW, TG, TH, TI, TJ, iE, vX, vY, TK, nd, TL, vZ, TM, TN, TO int32
	var TP, TQ, TR, TS, TT, TU, TV, TW, v0, TX, au, aR, v1, TY, v2, TZ int32
	var v3, v4, v5, ne, v6, T1, v7, v8, v9, nf, wa, T2, wb, T3, wc, wd int32
	var we, ng, wf, T4, T5, T6, T7, T8, T9, Ua, Ub, Uc, nh, Ud, iF, aS int32
	var b5, aB, E, aT, av, aD, aU, co, Ue, Uf, Ug, Uh, wg, wh, wi, Ui int32
	var Uj, aV, Uk, Ul, Um, Un, Uo, wj, Up, Uq, eO, Ur, ni, wk, wl, wm int32
	var nj, wn, Us, wo, wp, wq, nk, wr, Ut, ws, Uu, wt, wu, wv, nl, ww int32
	var Uv, Uw, Ux, Uy, Uz, UA, UB, UC, UD, UE, UF, aE, UG, eP, wx, wy int32
	var cQ, aW, UH, fS, iG, wz, nm, iH, wA, nn, UI, UJ, UK, UL, no, cR int32
	var UM, wB, UN, iI, UO, wC, wD, wE, F, UP, wF, fT, iJ, wG, UQ, wH int32
	var UR, wI, US, wJ, UT, UU, eQ, np, wK, UV, wL, UW, eR, nq, UX, wM int32
	var wN, nr, cp, ns, wO, bm, UY, UZ, wP, U0, wQ, wR, wS, wT, wU, nt int32
	var aX, wV, U1, U2, wW, wX, nu, nv, U3, U4, wY, U5, U6, U7, cq, U8 int32
	var wZ, nw, nx, ny, w0, w1, cz, w2, fU, U9, w3, Va, aY, w4, nz, nA int32
	var w5, nB, w6, nC, w7, w8, iK, w9, xa, Vb, Vc, xb, nD, Vd, xc, xd int32
	var Ve, Vf, b6, nE, xe, nF, xf, nG, xg, xh, xi, xj, aF, nH, Vg, fV int32
	var nI, fW, xk, Vh, xl, fX, iL, fY, xm, fZ, xn, nJ, f0, Vi, nK, iM int32
	var f1, xo, f2, xp, nL, nM, Vj, Vk, Vl, Vm, xq, xr, xs, xt, xu, Vn int32
	var iN, Vo, iO, iP, nN, nO, xv, xw, xx, xy, nP, Vp, cA, xz, xA, dZ int32
	var f3, xB, iQ, iR, xC, xD, nQ, xE, f4, iS, iT, xF, xG, nR, eS, xH int32
	var xI, xJ, xK, xL, xM, Vq, Vr, xN, Vs, xO, xP, f5, aZ, a0, xQ, nS int32
	var aG, iU, iV, iW, xR, Vt, Vu, nT, Vv, nU, xS, xT, Vw, iX, nV, xU int32
	var Vx, nW, Vy, nX, Vz, nY, f6, iY, VA, xV, f7, VB, nZ, xW, xX, VC int32
	var xY, xZ, cB, cr, n0, x0, x1, VD, n1, n2, x2, VE, n3, VF, x3, x4 int32
	var VG, x5, x6, VH, x7, x8, VI, x9, ya, VJ, yb, yc, VK, yd, ye, VL int32
	var yf, x, iZ, yg, n4, VM, VN, VO, cC, O, yh, yi, yj, VP, f8, VQ int32
	var yk, yl, ym, d0, n5, yn, VR, VS, yo, yp, VT, cs, yq, VU, VV, i0 int32
	var VW, d1, n6, yr, VX, ys, n7, VY, VZ, V0, V1, V2, n8, yt, yu, d2 int32
	var yv, e, w, V3, yw, cD, cS, cT, cU, i1, eT, yx, V4, cV, cE, cW int32
	var i2, f9, n9, cX, d3, d4, eU, V5, V6, d5, i3, cF, yy, yz, d6, yA int32
	var oa, ob, oc, V7, yB, V8, yC, od, yD, yE, oe, V9, yF, C, Wa, of int32
	var yG, yH, Wb, Wc, Wd, yI, yJ, yK, i4, i5, i6, ga, og, i7, eV, oh int32
	var gb, gc, i8, yL, oi, yM, oj, We, yN, ok, Wf, yO, yP, yQ, Wg, Wh int32
	var yR, ol, om, Wi, yS, yT, i9, yU, yV, yW, ja, gd, Wj, jb, Wk, yX int32
	var yY, Wl, Wm, yZ, y0, Wn, Wo, y1, y2, Wp, Wq, y3, y4, jc, y5, y6 int32
	var Wr, Ws, y7, y8, on, Wt, jd, Wu, y9, za, zb, Wv, Ww, Wx, ct, zc int32
	var zd, Wy, ze, ge, je, Wz, jf, jg, WA, WB, WC, WD, oo, zf, op, aH int32
	var zg, zh, zi, zj, cG, zk, zl, zm, zn, oq, zo, WE, gf, jh, zp, zq int32
	var zr, WF, cu, zs, gg, gh, gi, ji, zt, zu, G, zv, WG, WH, WI, WJ int32
	var WK, WL, WM, WN, zw, zx, zy, jj, WO, WP, zz, WQ, zA, zB, zC, jk int32
	var WR, WS, zD, WT, zE, zF, zG, jl, zH, WU, zI, zJ, zK, zL, or, zM int32
	var d7, WV, WW, WX, WY, WZ, W0, zN, zO, d8, gj, d9, ea, cY, os, b7 int32
	var ot, jm, cH, gk, W1, W2, W3, cZ, aw, ou, ov, zP, zQ, jn, ow, W4 int32
	var W5, W6, zR, jo, zS, zT, ox, oy, zU, oz, oA, W7, W8, W9, jp, zV int32
	var oB, oC, zW, zX, oD, Xa, Xb, Xc, oE, zY, oF, oG, zZ, z0, z1, Xd int32
	var Xe, oH, z2, oI, oJ, z3, z4, oK, z5, Xf, Xg, z6, oL, z7, z8, oM int32
	var oN, z9, Aa, oO, oP, Xh, Xi, Xj, jq, Ab, Ac, cI, c0, jr, Ad, Ae int32
	var Xk, Af, Xl, Xm, oQ, oR, gl, js, jt, Xn, ju, Xo, eb, oS, Ag, Xp int32
	var Ah, oT, Xq, Xr, Xs, Xt, Xu, oU, b8, Ai, Xv, Xw, Xx, Aj, ax, Xy int32
	var Xz, XA, XB, XC, XD, XE, XF, Ak, Al, Am, jv, XG, XH, An, XI, Ao int32
	var Ap, Aq, jw, XJ, XK, Ar, XL, As, At, Au, jx, Av, XM, XN, c1, XO int32
	var cv, Aw, jy, XP, Ax, H, XQ, XR, XS, XT, XU, XV, XW, XX, Ay, Az int32
	var AA, jz, XY, XZ, AB, X0, AC, AD, AE, jA, X1, X2, AF, X3, AG, AH int32
	var AI, jB, AJ, X4, AK, oV, AL, AM, AN, AO, AP, AQ, AR, AS, AT, AU int32
	var AV, AW, AX, AY, oW, AZ, ec, X5, X6, X7, X8, X9, Ya, A0, A1, oX int32
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, A2, Yb, jC, Yc, jD, o8 int32
	var o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, A3, ed, Yd, Ye, Yf int32
	var Yg, Yh, Yi, A4, pk, jE, gm, jF, jG, ee, jH, gn, jI, jJ, pl, A5 int32
	var Yj, Yk, A6, I, A7, Yl, Ym, Yn, Yo, Yp, Yq, Yr, Ys, A8, A9, Ba int32
	var jK, Yt, Yu, Bb, Yv, Bc, Bd, Be, jL, Yw, Yx, Bf, Yy, Bg, Bh, Bi int32
	var jM, Bj, Yz, Bk, YA, Bl, Bm, Bn, J, Bo, YB, YC, YD, YE, YF, YG int32
	var YH, YI, Bp, Bq, Br, jN, YJ, YK, Bs, YL, Bt, Bu, Bv, jO, YM, YN int32
	var Bw, YO, Bx, By, Bz, jP, BA, YP, BB, YQ, BC, BD, BE, jQ, BF, BG int32
	var BH, ef, pm, BI, YR, YS, BJ, BK, BL, BM, BN, BO, BP, BQ, pn, BR int32
	var BS, BT, BU, BV, BW, po, pp, BX, jR, jS, YT, pq, BY, BZ, B0, jT int32
	var eg, B1, B2, B3, B4, YU, pr, B5, YV, YW, bn, YX, ps, B6, B7, YY int32
	var B8, B9, Ca, pt, Cb, YZ, Y0, Y1, Y2, Y3, Y4, Y5, pu, pv, Cc, pw int32
	var Cd, Y6, Y7, gp, Ce, Y8, Cf, Cg, Y9, Ch, px, gq, Ci, Cj, Za, py int32
	var Ck, pz, Cl, Cm, gr, Cn, Co, Cp, eh, pA, Cq, Zb, Zc, Cr, Cs, Ct int32
	var Cu, Cv, Zd, Ze, Zf, Cw, Cx, jU, Cy, bo, Cz, CA, CB, pB, CC, Zg int32
	var CD, CE, CF, pC, CG, Zh, CH, Zi, CI, CJ, CK, pD, CL, Zj, CM, Zk int32
	var Zl, CN, h, CO, Zm, CP, pE, pF, pG, CQ, CR, jV, CS, CT, CU, gs int32
	var gt, Zn, CV, CW, CX, gu, gv, Zo, eW, cJ, ei, eX, pH, CY, CZ, C0 int32
	var C1, C2, C3, C4, C5, eY, C6, eZ, C7, jW, C8, jX, pI, pJ, e0, e1 int32
	var e2, ej, Zp, Zq, pK, Zr, P, Zs, C9, Zt, Da, Zu, e3, Zv, Db, gw int32
	var Zw, jY, Zx, Dc, Dd, pL, Zy, gx, De, Zz, ZA, Df, Dg, pM, pN, pO int32
	var Dh, Di, pP, Dj, Dk, pQ, Dl, Dm, Dn, Do, ZB, Dp, pR, ZC, Dq, Dr int32
	var ZD, Ds, ZE, Dt, ZF, ZG, jZ, ZH, gy, Du, gz, pS, cw, ZI, e4, cK int32
	var ZJ, Dv, Dw, Dx, ZK, ZL, ZM, pT, ZN, ZO, e5, ZP, pU, ZQ, ZR, Dy int32
	var ZS, pV, j0, j1, j2, j3, Dz, ZT, ZU, DA, ZV, ZW, pW, ZX, DB, ZY int32
	var j4, ZZ, c2, Z0, DC, Z1, c3, gA, Z2, DD, Z3, Z4, j5, Z5, pX, DE int32
	var Z6, pY, DF, pZ, Z7, DG, Z8, DH, Z9, aaa, p0, aab, e6, c4, DI, ek int32
	var DJ, j6, aac, el, p1, DK, aad, DL, p2, DM, aae, aaf, aag, aah, aai, DN int32
	var p3, aaj, p4, p5, DO, DP, p6, j7, DQ, p7, aak, DR, DS, DT, em, DU int32
	var aal, DV, aam, gB, DW, aan, aao, DX, p8, aap, DY, DZ, aaq, D0, aar, D1 int32
	var aas, D2, p9, aat, aau, gC, qa, D3, aav, aaw, D4, qb, D5, D6, j8, qc int32
	var j9, D7, D8, aax, en, qd, D9, qe, Ea, aay, Eb, qf, qg, aaz, aaA, aaB int32
	var aaC, aaD, aaE, qh, Ec, Ed, qi, aaF, aaG, aaH, aaI, ka, kb, kc, kd, ke int32
	var kf, Ee, Ef, qj, qk, ql, gD, a1, eo, Eg, Eh, Ei, Ej, Ek, e7, aaJ int32
	var aaK, El, aaL, aaM, qm, qn, Em, En, Eo, Ep, qo, aaN, Eq, Er, Es, Et int32
	var Eu, gE, Ev, qp, kg, Ew, ep, Ex, kh, Ey, qq, Ez, qr, EA, qs, EB int32
	var qt, ki, kj, kk, qu, EC, ED, EE, kl, qv, EF, EG, EH, km, EI, kn int32
	var EJ, qw, qx, EK, EL, EM, EN, gF, EO, eq, ko, EP, kp, EQ, kq, ER int32
	var kr, aaO, gG, aaP, gH, aaQ, gI, aaR, qy, ES, ET, EU, ks, qz, EV, EW int32
	var EX, EY, EZ, gJ, kt, ku, aaS, E0, qA, E1, E2, aaT, aaU, E3, E4, qB int32
	var aaV, aaW, kv, aaX, er, qC, E5, aaY, E6, qD, E7, aaZ, aa0, aa1, aa2, qE int32
	var aa3, es, gK, bp, E8, E9, Fa, Fb, Fc, e8, aa4, aa5, Fd, aa6, aa7, qF int32
	var qG, Fe, Ff, Fg, Fh, qH, aa8, Fi, Fj, Fk, Fl, gL, Fm, qI, kw, Fn int32
	var et, Fo, kx, Fp, qJ, Fq, qK, Fr, qL, Fs, qM, ky, kz, kA, qN, Ft int32
	var Fu, Fv, kB, qO, Fw, Fx, Fy, kC, Fz, kD, FA, qP, qQ, FB, FC, FD int32
	var FE, gM, FF, eu, kE, FG, kF, FH, kG, FI, kH, aa9, gN, aba, gO, abb int32
	var gP, abc, qR, FJ, FK, FL, kI, qS, FM, FN, FO, FP, FQ, gQ, kJ, kK int32
	var abd, FR, qT, FS, FT, abe, abf, FU, FV, abg, abh, abi, c5, abj, abk, c6 int32
	var abl, c7, abm, abn, kL, abo, c8, abp, abq, qU, abr, abs, abt, gR, bq, ev int32
	var FW, FX, FY, FZ, F0, e9, abu, abv, F1, abw, abx, qV, qW, F2, F3, F4 int32
	var F5, qX, aby, F6, F7, F8, F9, Ga, gS, Gb, qY, kM, Gc, ew, Gd, kN int32
	var Ge, qZ, Gf, q0, Gg, q1, Gh, q2, kO, kP, kQ, q3, Gi, Gj, Gk, kR int32
	var q4, Gl, Gm, Gn, kS, Go, kT, Gp, q5, q6, Gq, Gr, Gs, Gt, gT, Gu int32
	var ex, kU, Gv, kV, Gw, kW, Gx, kX, abz, gU, abA, gV, abB, gW, abC, q7 int32
	var Gy, Gz, GA, kY, q8, GB, GC, GD, GE, GF, gX, kZ, k0, abD, GG, q9 int32
	var GH, GI, abE, abF, GJ, GK, GL, GM, GN, k1, GO, k2, abG, GP, k3, GQ int32
	var GR, gY, fa, GS, k4, GT, abH, abI, k5, GU, GV, abJ, ey, ra, GW, rb int32
	var GX, abK, GY, rc, rd, abL, abM, abN, abO, abP, re, GZ, abQ, abR, abS, c9 int32
	var abT, da, G1, G2, G3, G4, abU, abV, rf, rg, rh, ri, ez, br, G5, G6 int32
	var G7, fb, G8, G9, abW, abX, Ha, abY, abZ, rj, rk, Hb, Hc, rl, Hd, He int32
	var ab0, Hf, Hg, Hh, Hi, Hj, gZ, Hk, rm, k6, Hl, k7, eA, Hm, Hn, rn int32
	var Ho, ro, Hp, rp, Hq, rq, k8, k9, la, rr, Hr, Hs, Ht, lb, rs, Hu int32
	var Hv, Hw, lc, ld, Hx, Hy, rt, ru, Hz, HA, HB, eB, g0, HC, HD, le int32
	var HE, lf, HF, lg, HG, lh, ab1, g1, ab2, g2, ab3, g3, ab4, rv, HH, HI int32
	var HJ, li, rw, HK, HL, HM, lj, g4, HN, HO, lk, ab5, HP, rx, HQ, HR int32
	var ab6, ab7, ry, rz, ab8, HS, ab9, aca, ll, HT, HU, acb, HV, HW, lm, HX int32
	var HY, acc, HZ, H0, H1, acd, H2, H3, ace, H4, H5, acf, H6, acg, ach, H7 int32
	var H8, ln, rA, aci, acj, rB, ack, acl, rC, acm, fc, H9, Ia, rD, rE, Ib int32
	var Ic, rF, lo, Id, rG, acn, Ie, If, Ig, eC, Ih, aco, Ii, acp, g5, Ij int32
	var acq, acr, Ik, rH, acs, Il, Im, act, In, acu, Io, acv, Ip, Iq, Ir, Is int32
	var It, Iu, Iv, lp, Iw, Ix, acw, Iy, Iz, aC, lq, lr, rI, ls, lt, lu int32
	var IA, IB, acx, IC, ID, IE, acy, IF, IG, acz, IH, II, acA, IJ, acB, acC int32
	var IK, IL, IM, IN, IO, IP, lv, IQ, db, rJ, rK, lw, acD, lx, IR, acE int32
	var IS, IT, IU, ly, IV, IW, rL, acF, IX, IY, acG, c, lz, acH, acI, acJ int32
	var acK, IZ, lA, acL, acM, fd, acN, bs, acO, acP, I0, acQ, I1, acR, I2, acS int32
	var acT, g6, acU, I3, acV, I4, acW, fe, acX, bt, acY, acZ, I5, ac0, I6, ac1 int32
	var I7, ac2, ac3, g7, ac4, ac5, ac6, ac7, g8, ac8, ac9, I8, ada, rM, lB, L int32
	var adb, adc, ff, add, bu, ade, adf, I9, adg, Ja, adh, Jb, adi, adj, g9, Jc int32
	var adk, fg, adl, bv, adm, adn, Jd, ado, Je, adp, Jf, adq, adr, ha, ads, fh int32
	var adt, bw, adu, adv, Jg, adw, Jh, adx, Ji, ady, adz, hb, adA, fi, adB, bx int32
	var adC, adD, Jj, adE, Jk, adF, Jl, adG, adH, hc, adI, fj, adJ, by, adK, adL int32
	var Jm, adM, Jn, adN, Jo, adO, adP, adQ, lC, adR, ah, adS, lD, adT, adU, adV int32
	var adW, Jp, adX, adY, adZ, Jq, ad0, fk, Jr, lE, ad1, ad2, y, ad3, lF, ad4 int32
	var ad5, ad6, ad7, Js, ad8, ad9, Jt, Ju, Jv, aea, aeb, Jw, aec, eD, Jx, aed int32
	var aee, fl, aef, bz, aeg, aeh, Jy, aei, Jz, aej, JA, aek, ael, hd, JB, aem int32
	var fm, aen, bA, aeo, aep, JC, aeq, JD, aer, JE, aes, aet, he, aeu, fn, aev int32
	var bB, aew, aex, JF, aey, JG, aez, JH, aeA, aeB, aeC, lG, aeD, ai, aeE, lH int32
	var aeF, aeG, aeH, aeI, JI, aeJ, aeK, aeL, JJ, aeM, fo, JK, lI, aeN, aeO, z int32
	var aeP, lJ, aeQ, aeR, aeS, aeT, JL, aeU, aeV, JM, JN, JO, aeW, aeX, JP, aeY int32
	var eE, JQ, aeZ, ae0, fp, ae1, bC, ae2, ae3, JR, ae4, JS, ae5, JT, ae6, ae7 int32
	var JU, ae8, fq, ae9, bD, afa, afb, JV, afc, JW, afd, JX, afe, aff, hf, JY int32
	var JZ, fr, afg, afh, fs, afi, bE, afj, afk, J0, afl, J1, afm, J2, afn, afo int32
	var hg, afp, J3, afq, ft, afr, bF, afs, aft, J4, afu, J5, afv, J6, afw, afx int32
	var hh, afy, fu, afz, bG, afA, afB, J7, afC, J8, afD, J9, afE, afF, hi, afG int32
	var Ka, afH, fv, afI, bH, afJ, afK, Kb, afL, Kc, afM, Kd, afN, afO, hj, afP int32
	var fw, afQ, bI, afR, afS, Ke, afT, Kf, afU, Kg, afV, afW, hk, Kh, afX, afY int32
	var fx, afZ, bJ, af0, af1, Ki, af2, Kj, af3, Kk, af4, af5, hl, hm, lK, af6 int32
	var af7, aj, af8, lL, af9, aga, agb, agc, Kl, agd, age, agf, Km, agg, fy, lM int32
	var agh, agi, ak, agj, lN, agk, agl, agm, agn, Kn, ago, agp, agq, Ko, agr, fz int32
	var Kp, ags, agt, fA, agu, bK, agv, agw, Kq, agx, Kr, agy, Ks, agz, agA, hn int32
	var agB, agC, Kt, agD, agE, Ku, lO, agF, agG, al, agH, lP, agI, agJ, agK, agL int32
	var Kv, agM, agN, agO, Kw, agP, fB, agQ, agR, Kx, rN, Ky, agS, cL, agT, agU int32
	var agV, agW, agX, ho, cM, Kz, KA, KB, rO, KC, agY, agZ, ag0, ag1, ag2, ag3 int32
	var ag4, bL, KD, KE, KF, rP, KG, ag5, KH, KI, KJ, rQ, KK, ag6, KL, ag7 int32
	var KM, KN, KO, rR, KP, ag8, hp, hq, j, ag9, aha, KQ, b9, ahb, KR, ahc int32
	var ahd, ahe, ahf, KS, KT, ahg, ahh, eF, cN, KU, KV, KW, rS, KX, ahi, ahj int32
	var ahk, ahl, ahm, ahn, aho, bM, KY, KZ, K0, rT, K1, ahp, K2, K3, K4, rU int32
	var K5, ahq, K6, ahr, K7, K8, K9, rV, La, ahs, Lb, aht, ahu, fC, ahv, dc int32
	var ahw, ahx, ahy, ahz, ahA, ahB, Lc, ca, ahC, ahD, ahE, ahF, ahG, Ld, Le, ahH int32
	var ahI, fD, lQ, lR int32
	var ahJ, Lf, Lg, Lh, Li, Lj, ahK, rW, Lk, ahL, Ll, Lm, aI, ahM, ahN, ahO int64
	var ahP, ahQ, ahR, Ln, Lo, ahS, cb, Lp, ahT, lS, lT, ahU, ahV, ahW, lU, lV int64
	var ahX, ahY, a2, ahZ, ah0, ah1, ah2, ah3, ah4, ah5, ah6, ah7, ah8, Lq, ah9, Lr int64
	var rX, aia, aib, Ls, aic, aid, Lt, aie, Lu, aif, aig, rY, aih, aii, aij, fE int64
	var fF, aik, ail, aim, ain, aio, Lv, Lw, Lx, aip, aiq, air, rZ, ais, Ly, Lz int64
	var lW, ait, aiu, r0, aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC, aiD, aiE, aiF, aiG int64
	var aiH, aiI, aiJ, aiK, aiL, aiM, aiN, aiO, aiP, aiQ, cc, N, LA, aiR, hr, LB int64
	var lX, LC, aiS, aiT, aiU, LD, aiV, LE, aiW, aiX, aiY, aiZ, LF, LG, LH, LI int64
	var ai0, ai1, r1, LJ, LK, ai2, hs, r2, lY, LL, LM, ai3, ai4, ai5, LN, LO int64
	var ai6, ai7, ai8, LP, r3, ai9, aja, ajb, LQ, ajc, ajd, aje, LR, LS, ajf, lZ int64
	var ajg, r4, ajh, LT, LU, l0, aji, ajj, LV, ajk, ajl, ajm, LW, ajn, ajo, ajp int64
	var LX, ajq, ajr, ajs, LY, ajt, aju, LZ, L0, L2, ajv, ajw, ajx, ajy, ajz, L3 int64
	var ajA, L6, ajB, ht, r5, l1, L7, r6, ajC, ajD, ajE, L8, ajF, hu, r7, l2 int64
	var Ma, r8, ajG, ajH, ajI, Mb, ajJ, hv, r9, l3, Mc, sa, ajK, ajL, ajM, Md int64
	var ajN, hw, sb, l4, Me, sc, ajO, ajP, ajQ, Mf, ajR, hx, sd, l5, Mg, se int64
	var ajS, ajT, ajU, Mh, ajV, hy, sf, l6, Mi, sg, ajW, ajX, ajY, Mj, ajZ, hz int64
	var sh, l7, Mk, si, aj0, aj1, aj2, aj3, aj4, aj5, aj6, Ml, aj7, hA, sj, l8 int64
	var Mm, sk, aj8, Mn, aj9, hB, sl, l9, Mo, sm, aka, akb, akc, Mp, akd, hC int64
	var sn, ma, Mq, so, ake, akf, akg, akh, aki, akj, akk, Mr, akl, hD, sp, mb int64
	var Ms, sq, akm, Mt, akn, hE, sr, mc, Mu, ss, ako, akp, akq, akr, Mv, aks int64
	var hF, st, md, Mw, su, akt, aku, akv, Mx, akw, hG, sv, me, My, sw, akx int64
	var aky, akz, Mz, akA, hH, sx, mf, MA, sy, akB, akC, akD, MB, akE, hI, sz int64
	var mg, MC, sA, akF, akG, akH, MD, akI, hJ, sB, mh, ME, sC, akJ, akK, akL int64
	var MF, akM, hK, sD, mi, MG, sE, akN, akO, akP, akQ, akR, akS, akT, MH, akU int64
	var hL, sF, mj, MI, sG, akV, akW, akX, akY, akZ, ak0, ak1, ak2, ak3, ak4, ak5 int64
	var ak6 int64
	var MJ, sH, MK float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ot, R5, UJ, UK, U0, U5, VM, V8, Wv, WB, Yj, YT, aaO, aaP, aaQ, aaR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaS, aa9, aba, abb, abc, abd, abz, abA, abB, abC, abD, ab1, ab2, ab3, ab4, ab5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = acO, acY, ade, adm, adu, adC, adK, aeg, aeo, aew, ae2, afa, afj, afs, afA, afJ
	_, _, _, _, _ = afR, af0, agv, ahc, ahD
	f = 0
	ML = m.G0
	b = ML - 1344
	m.G0 = b
	MM = 1
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(MM)
	MN = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if MN == 3 {
		goto aN
	}
	MO = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	switch MO {
	default:
	case 2:
		goto cv
	case 3:
		goto aN
	}
	MP = 0
	MQ = 2
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(MQ)
	sI = Fn1864(m, 8192)
	a = m.M
	if sI == MP {
		goto cw
	}
	sJ = 0
	*(*int64)(unsafe.Add(a, _consts[13])) = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = 8192
	*(*int32)(unsafe.Add(a, _consts[15])) = sI
	MR = 3
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(MR)
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(sJ)
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(sJ)
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1136604
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 0
	sK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = sK
	*(*uint8)(unsafe.Add(a, uint32(b)+376)) = uint8(sK)
	MS = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(MS)
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = 1
	sL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = sL
	Fn1147(m, b+1064, b+336)
	a = m.M
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1064)))
	if MT != sL {
		goto cx
	}
	MU = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	dc = MU
i:
	ahw = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if !(ahw < 1) {
		ahx = *(*int32)(unsafe.Add(a, uint32(b)+352))
		Fn1868(m, ahx)
		a = m.M
	}
	ahy = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ahy != 0 {
		ahz = *(*int32)(unsafe.Add(a, uint32(b)+340))
		Fn1868(m, ahz)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = dc
	ahA = *(*int32)(unsafe.Add(a, _consts[18]))
	if ahA != 2 {
		ahB = m.G0
		Lc = 32
		ca = ahB - Lc
		m.G0 = ca
		ahC = 1
		*(*uint8)(unsafe.Add(a, uint32(ca)+11)) = uint8(ahC)
		*(*int32)(unsafe.Add(a, uint32(ca)+12)) = 1136404
		*(*int32)(unsafe.Add(a, uint32(ca)+24)) = ca + 31
		*(*int32)(unsafe.Add(a, uint32(ca)+20)) = ca + 12
		*(*int32)(unsafe.Add(a, uint32(ca)+16)) = ca + 11
		Fn240(m, 1136412, ca+16, 1075548)
		a = m.M
		m.G0 = ca + Lc
	}
	ahD = 0
	ahE = *(*int32)(unsafe.Add(a, _consts[19]))
	ahF = *(*int32)(unsafe.Add(a, _consts[20]))
	ahG = *(*int32)(unsafe.Add(a, uint32(ahF)+20))
	m.T0[ahG].(func(*base.Module, int32, int32, int32, int32))(m, b+8, ahE, b+856, 1100492)
	a = m.M
	Ld = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Le = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ahH = *(*int32)(unsafe.Add(a, uint32(Le)+24))
	m.T0[ahH].(func(*base.Module, int32, int32))(m, Ld, 1106248)
	a = m.M
	ahI = *(*int32)(unsafe.Add(a, uint32(b)+856))
	fD = Fn1865(m, 16)
	a = m.M
	if fD == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = ahI
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = Le
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = Ld
	*(*int32)(unsafe.Add(a, uint32(fD))) = 1100536
	lQ = b
	lR = fD
S:
	m.G0 = lQ + 1344
	return lR
cv:
	Fn92(m, 1125246, 113, 1125188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	Fn27(m, 1, 8192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1065)))
	if MV != 1 {
		goto cz
	}
	cO = b + 348
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1066)))
	if sM == 91 {
		goto cA
	}
	if sM == 123 {
		goto cB
	}
	hM = Fn1245(m, b+336, b+1343, 1103656)
	a = m.M
	MW = *(*int32)(unsafe.Add(a, uint32(b)+364))
	MX = *(*int32)(unsafe.Add(a, uint32(b)+368))
	MY = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	if MY == 0 {
		goto cC
	}
	sN = hM
cD:
	dc = sN
	goto i
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = 24
	Lb = b + 856
	aht = *(*int32)(unsafe.Add(a, uint32(b)+364))
	ahu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	fC = Fn1864(m, 20)
	a = m.M
	if fC != 0 {
		goto cF
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if a2 != 2 {
		goto cG
	}
	Ue = *(*int32)(unsafe.Add(a, uint32(b)+364))
	Uf = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Ug = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if Ug == 0 {
		goto cH
	}
	wg = aB
cI:
	dc = wg
	goto i
aO:
	TA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+380)))
	vV = 1
	TB = TA + vV
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(TB)
	aA = b + 336
	TC = m.G0
	K = TC - 32
	m.G0 = K
	Fn1147(m, K+4, aA)
	a = m.M
	TD = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if TD != vV {
		goto cJ
	}
	TE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	au = TE
k:
	m.G0 = K + 32
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lU
	aR = b + 872
	base.MemoryCopy(m, aR, b+720, int32(136))
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+1049)) = uint8(dX)
	*(*uint8)(unsafe.Add(a, uint32(b)+1048)) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = vS
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = vT
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = vU
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = vR
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = vP
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = vQ
	lV = 2
	if lU == lV {
		goto cK
	}
	if au != 0 {
		goto cL
	}
	base.MemoryCopy(m, b+584, b+720, int32(136))
	v1 = b + 1008
	TY = *(*int32)(unsafe.Add(a, uint32(v1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = TY
	ahX = *(*int64)(unsafe.Add(a, uint32(v1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ahX
	v2 = b + 1020
	ahY = *(*int64)(unsafe.Add(a, uint32(v2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ahY
	TZ = *(*int32)(unsafe.Add(a, uint32(v2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = TZ
	aS = cy
	b5 = dT
	aB = eN
	E = dU
	aT = dV
	av = dW
	a2 = lU
	aD = dX
	aU = dY
	co = f
	goto g
F:
	cy = iu
	dT = iv
	eN = iw
	vP = ix
	vQ = iy
	vR = iz
	dU = iA
	dV = iB
	dW = iC
	dX = iD
	lU = 2
	dY = f
	vS = f
	vT = f
	vU = f
	goto aO
p:
	bl = b + 1064
	Fn1077(m, bl)
	a = m.M
	Fn1077(m, b+1104)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(bl)+112))
	vD = *(*int32)(unsafe.Add(a, uint32(bl)+116))
	if vD == 0 {
		goto cM
	}
	vE = vD
	na = vC
cN:
	Fn1077(m, na)
	a = m.M
	vF = vE + -1
	if vF != 0 {
		vE = vF
		na = na + 40
		goto cN
	}
cM:
	Tw = *(*int32)(unsafe.Add(a, uint32(bl)+108))
	if Tw == 0 {
		goto cO
	}
	Fn1867(m, vC)
	a = m.M
cO:
	vG = *(*int32)(unsafe.Add(a, uint32(bl)+124))
	vH = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if vH == 0 {
		goto cP
	}
	vI = vH
	nb = vG
cQ:
	Fn1077(m, nb)
	a = m.M
	vJ = vI + -1
	if vJ != 0 {
		vI = vJ
		nb = nb + 40
		goto cQ
	}
cP:
	Tx = *(*int32)(unsafe.Add(a, uint32(bl)+120))
	if Tx == 0 {
		goto cR
	}
	Fn1867(m, vG)
	a = m.M
cR:
	vK = *(*int32)(unsafe.Add(a, uint32(bl)+96))
	if vK == 0 {
		goto cS
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	Fn1867(m, Ty+(vK^-1)<<2&-8)
	a = m.M
cS:
	vL = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	vM = *(*int32)(unsafe.Add(a, uint32(bl)+88))
	if vM == 0 {
		goto cT
	}
	vN = vM
	nc = vL
cU:
	Fn1066(m, nc)
	a = m.M
	vO = vN + -1
	if vO != 0 {
		vN = vO
		nc = nc + 136
		goto cU
	}
cT:
	Tz = *(*int32)(unsafe.Add(a, uint32(bl)+80))
	if Tz == 0 {
		goto cV
	}
	Fn1867(m, vL)
	a = m.M
cV:
	iu = fI
	iv = fJ
	iw = fK
	ix = fL
	iy = fM
	iz = fN
	iA = fO
	iB = fP
	iC = fQ
	iD = fR
	goto F
e:
	if eH == 0 {
		fI = an
		fJ = ao
		fK = ap
		fL = eG
		fM = eH
		fN = mm
		fO = aq
		fP = ar
		fQ = as
		fR = at
		goto p
	}
	Fn1868(m, eG)
	a = m.M
	fI = an
	fJ = ao
	fK = ap
	fL = eG
	fM = eH
	fN = mm
	fO = aq
	fP = ar
	fQ = as
	fR = at
	goto p
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = 24
	vB = b + 856
	Tt = *(*int32)(unsafe.Add(a, uint32(b)+364))
	Tu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	eM = Fn1864(m, 20)
	a = m.M
	if eM != 0 {
		goto cX
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	SW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+380)))
	vi = 1
	SX = SW + vi
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(SX)
	aO = b + 336
	SY = m.G0
	aP = SY - 32
	m.G0 = aP
	Fn1147(m, aP+12, aO)
	a = m.M
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+12)))
	if SZ != vi {
		goto cY
	}
	S0 = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	am = S0
l:
	m.G0 = aP + 32
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lS
	aQ = b + 872
	base.MemoryCopy(m, aQ, b+720, int32(136))
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = am
	*(*uint8)(unsafe.Add(a, uint32(b)+1049)) = uint8(dR)
	*(*uint8)(unsafe.Add(a, uint32(b)+1048)) = uint8(dS)
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = vc
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = vf
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = vg
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = vh
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = ve
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = vd
	lT = 2
	if lS == lT {
		goto cZ
	}
	if am != 0 {
		goto c0
	}
	base.MemoryCopy(m, b+584, b+720, int32(136))
	vm = b + 1008
	Te = *(*int32)(unsafe.Add(a, uint32(vm)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = Te
	ahU = *(*int64)(unsafe.Add(a, uint32(vm)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ahU
	vn = b + 1020
	ahV = *(*int64)(unsafe.Add(a, uint32(vn)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ahV
	Tf = *(*int32)(unsafe.Add(a, uint32(vn)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = Tf
	aS = cx
	b5 = dN
	aB = eK
	E = dO
	aT = dP
	av = dQ
	a2 = lS
	aD = dR
	aU = dS
	co = eL
	goto g
T:
	if 4294967293 < uint32(ip+-1) {
		goto c1
	}
	if io != 0 {
		Fn1868(m, iq)
		a = m.M
	}
c1:
	if base.B2i32(ir != -1)&in == 0 {
		goto aQ
	}
	bk = b + 1064
	Fn1077(m, bk)
	a = m.M
	Fn1077(m, b+1104)
	a = m.M
	uZ = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	u0 = *(*int32)(unsafe.Add(a, uint32(bk)+116))
	if u0 == 0 {
		goto c2
	}
	u1 = u0
	m2 = uZ
c3:
	Fn1077(m, m2)
	a = m.M
	u2 = u1 + -1
	if u2 != 0 {
		u1 = u2
		m2 = m2 + 40
		goto c3
	}
c2:
	SS = *(*int32)(unsafe.Add(a, uint32(bk)+108))
	if SS == 0 {
		goto c4
	}
	Fn1867(m, uZ)
	a = m.M
c4:
	u3 = *(*int32)(unsafe.Add(a, uint32(bk)+124))
	u4 = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if u4 == 0 {
		goto c5
	}
	u5 = u4
	m3 = u3
c6:
	Fn1077(m, m3)
	a = m.M
	u6 = u5 + -1
	if u6 != 0 {
		u5 = u6
		m3 = m3 + 40
		goto c6
	}
c5:
	ST = *(*int32)(unsafe.Add(a, uint32(bk)+120))
	if ST == 0 {
		goto c7
	}
	Fn1867(m, u3)
	a = m.M
c7:
	u7 = *(*int32)(unsafe.Add(a, uint32(bk)+96))
	if u7 == 0 {
		goto c8
	}
	SU = *(*int32)(unsafe.Add(a, uint32(bk)+92))
	Fn1867(m, SU+(u7^-1)<<2&-8)
	a = m.M
c8:
	u8 = *(*int32)(unsafe.Add(a, uint32(bk)+84))
	u9 = *(*int32)(unsafe.Add(a, uint32(bk)+88))
	if u9 == 0 {
		goto c9
	}
	va = u9
	m4 = u8
da:
	Fn1066(m, m4)
	a = m.M
	vb = va + -1
	if vb != 0 {
		va = vb
		m4 = m4 + 136
		goto da
	}
c9:
	SV = *(*int32)(unsafe.Add(a, uint32(bk)+80))
	if SV == 0 {
		goto aQ
	}
	Fn1867(m, u8)
	a = m.M
aQ:
	cx = in
	dN = mT
	eK = mS
	vc = io
	vd = ip
	ve = iq
	dO = mU
	dP = mV
	dQ = mW
	dR = mX
	lS = 2
	dS = mY
	vf = ir
	vg = mZ
	vh = m0
	eL = m1
	goto aP
U:
	if 4294967293 < uint32(mQ+-1) {
		in = h7
		mS = h8
		mT = h9
		io = ia
		ip = ib
		iq = ic
		mU = id
		mV = ie
		mW = ig
		mX = ih
		mY = ii
		ir = ij
		mZ = ik
		m0 = il
		m1 = im
		goto T
	}
	Fn1868(m, mR)
	a = m.M
	in = h7
	mS = h8
	mT = h9
	io = ia
	ip = ib
	iq = ic
	mU = id
	mV = ie
	mW = ig
	mX = ih
	mY = ii
	ir = ij
	mZ = ik
	m0 = il
	m1 = im
	goto T
d:
	h7 = 1
	h8 = R
	h9 = S
	ia = T
	ib = U
	ic = V
	id = W
	ie = X
	ig = Y
	ih = Z
	ii = aa
	ij = ab
	ik = ac
	il = ad
	mQ = ae
	im = af
	mR = ag
	goto U
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = uX
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = mP
	SR = *(*int32)(unsafe.Add(a, uint32(b)+860))
	R = SR
	S = uL
	T = 1
	U = uM
	V = uN
	W = uO
	X = uP
	Y = uQ
	Z = uR
	aa = uS
	ab = mP
	ac = uT
	ad = uU
	ae = uV
	af = uW
	ag = uY
	goto d
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = mO
	R = uK
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = mO
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	uK = dM
	mO = g
	goto aS
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = 5
	uJ = b + 856
	SO = *(*int32)(unsafe.Add(a, uint32(b)+364))
	SP = *(*int32)(unsafe.Add(a, uint32(b)+368))
	eJ = Fn1864(m, 20)
	a = m.M
	if eJ != 0 {
		goto db
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	uH = 8
	SM = m.G0
	uI = 32
	cn = SM - uI
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = 1102728
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = uH
	Lp = 32
	*(*int64)(unsafe.Add(a, uint32(cn)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(Lp)%64) | base.I64_extend_i32_u(cn+uH)
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(Lp)%64) | base.I64_extend_i32_u(cn+4)
	SN = Fn1273(m, 1049375, cn+16)
	a = m.M
	m.G0 = cn + uI
	an = de
	ao = B
	ap = SN
	aq = az
	ar = aJ
	as = cf
	at = hQ
	goto e
cB:
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(b)+380)))
	td = Ow + -1
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(td)
	if td&255 == 0 {
		goto cW
	}
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	Oy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+376)) = uint8(Oy)
	if Ox != 1 {
		mq = f
		mr = f
		goto V
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if hR == -1 {
		mq = hR
		mr = f
		goto V
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(b)+377)))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if mo != hR {
		goto aT
	}
	Oz = m.G0
	dk = Oz - 16
	m.G0 = dk
	tf = *(*int32)(unsafe.Add(a, uint32(cO)))
	OA = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	tg = tf << 1
	th = 8
	if uint32(th) < uint32(tg) {
		goto dd
	}
	mp = th
de:
	Fn28(m, dk+4, tf, OA, mp)
	a = m.M
	OB = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if OB != 1 {
		goto df
	}
	OC = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	OD = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	Fn27(m, OC, OD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+380)))
	sO = M0 + -1
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(sO)
	if sO&255 == 0 {
		goto cE
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	M1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+376)) = uint8(M1)
	if mk != 1 {
		hP = mk
		B = f
		goto W
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if hN == -1 {
		hP = mk
		B = hN
		goto W
	}
	M2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+377)))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if hO != hN {
		goto aU
	}
	M3 = m.G0
	dd = M3 - 16
	m.G0 = dd
	sP = *(*int32)(unsafe.Add(a, uint32(cO)))
	M4 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	sQ = sP << 1
	sR = 8
	if uint32(sR) < uint32(sQ) {
		goto dg
	}
	ml = sR
dh:
	Fn28(m, dd+4, sP, M4, ml)
	a = m.M
	M5 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if M5 != 1 {
		goto di
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	M7 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	Fn27(m, M6, M7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	MZ = Fn1544(m, hM, MW, MX)
	a = m.M
	Fn1867(m, hM)
	a = m.M
	sN = MZ
	goto cD
W:
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = b + 336
	sS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1276)) = uint8(sS)
	Fn1146(m, b+856, b+1272)
	a = m.M
	Na = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if Na != sS {
		goto dj
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+860))
	iu = hP
	iv = B
	iw = Nb
	ix = f
	iy = f
	iz = f
	iA = f
	iB = f
	iC = f
	iD = f
	goto F
aU:
	M9 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*uint8)(unsafe.Add(a, uint32(M9+hO))) = uint8(M2)
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hO + 1
	hP = hO
	B = hN
	goto W
dg:
	ml = sQ
	goto dh
di:
	M8 = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ml
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = M8
	m.G0 = dd + 16
	goto aU
dj:
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	if Nc != 1 {
		goto dk
	}
	Nd = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	Fn1270(m, b+856, Nd)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(b)+856))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+976))
	if ay == -1 {
		iu = ay
		iv = B
		iw = sT
		ix = f
		iy = f
		iz = f
		iA = f
		iB = f
		iC = f
		iD = f
		goto F
	}
	sU = 4
	sV = b + 856
	base.MemoryCopy(m, b+1064|sU, sV|sU, int32(116))
	Ne = *(*int32)(unsafe.Add(a, uint32(b)+988))
	*(*int32)(unsafe.Add(a, uint32(b)+1196)) = Ne
	ahJ = *(*int64)(unsafe.Add(a, uint32(b)+980))
	*(*int64)(unsafe.Add(a, uint32(b)+1188)) = ahJ
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = sT
	Fn1146(m, sV, b+1272)
	a = m.M
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if Nf != 1 {
		goto dl
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+860))
	fI = ay
	fJ = B
	fK = Ng
	fL = f
	fM = f
	fN = f
	fO = f
	fP = f
	fQ = f
	fR = f
	goto p
dm:
	Ou = m.G0
	tc = 32
	cl = Ou - tc
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = 1102728
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = 2
	Lm = 32
	*(*int64)(unsafe.Add(a, uint32(cl)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(Lm)%64) | base.I64_extend_i32_u(cl+8)
	*(*int64)(unsafe.Add(a, uint32(cl)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(Lm)%64) | base.I64_extend_i32_u(cl+4)
	Ov = Fn1273(m, 1049375, cl+16)
	a = m.M
	m.G0 = cl + tc
	an = ay
	ao = B
	ap = Ov
	aq = f
	ar = f
	as = f
	at = f
	goto e
dn:
	Fn1146(m, b+856, b+1272)
	a = m.M
	Ns = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if Ns != 1 {
		goto do
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(b)+860))
	an = ay
	ao = B
	ap = Nt
	aq = az
	ar = f
	as = f
	at = f
	goto e
dp:
	sX = 1
	Nq = m.G0
	sY = 32
	ce = Nq - sY
	m.G0 = ce
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = 1102728
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = sX
	Lg = 32
	*(*int64)(unsafe.Add(a, uint32(ce)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(Lg)%64) | base.I64_extend_i32_u(ce+8)
	*(*int64)(unsafe.Add(a, uint32(ce)+16)) = base.I64_extend_i32_u(sX)<<(uint(Lg)%64) | base.I64_extend_i32_u(ce+4)
	Nr = Fn1273(m, 1049375, ce+16)
	a = m.M
	m.G0 = ce + sY
	fI = ay
	fJ = B
	fK = Nr
	fL = f
	fM = f
	fN = f
	fO = f
	fP = f
	fQ = f
	fR = f
	goto p
dq:
	mm = *(*int32)(unsafe.Add(a, uint32(b)+864))
	Fn1146(m, b+856, b+1272)
	a = m.M
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if Nl != 1 {
		goto dr
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(b)+860))
	an = ay
	ao = B
	ap = Nm
	aq = f
	ar = f
	as = f
	at = f
	goto e
dk:
	Nj = m.G0
	sW = 32
	cd = Nj - sW
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = 1102728
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = 0
	Lf = 32
	*(*int64)(unsafe.Add(a, uint32(cd)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(Lf)%64) | base.I64_extend_i32_u(cd+8)
	*(*int64)(unsafe.Add(a, uint32(cd)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(Lf)%64) | base.I64_extend_i32_u(cd+4)
	Nk = Fn1273(m, 1049375, cd+16)
	a = m.M
	m.G0 = cd + sW
	iu = hP
	iv = B
	iw = Nk
	ix = f
	iy = f
	iz = f
	iA = f
	iB = f
	iC = f
	iD = f
	goto F
dl:
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	if Nh != 1 {
		goto dp
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	Fn1262(m, b+856, Ni)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(b)+860))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if eH != -1 {
		goto dq
	}
	fI = ay
	fJ = B
	fK = eG
	fL = eG
	fM = eH
	fN = f
	fO = f
	fP = f
	fQ = f
	fR = f
	goto p
dr:
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	if Nn != 1 {
		goto dm
	}
	No = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	Fn1260(m, b+144, No)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Np = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Np&1 == 0 {
		goto dn
	}
	an = ay
	ao = B
	ap = az
	aq = az
	ar = f
	as = f
	at = f
	goto e
do:
	Nu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	if Nu != 1 {
		goto ds
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	Fn1260(m, b+136, Nv)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Nw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Nw&1 == 0 {
		goto dt
	}
	an = ay
	ao = B
	ap = aJ
	aq = az
	ar = aJ
	as = f
	at = f
	goto e
aV:
	df = b + 856
	s2 = b + 1272
	NL = m.G0
	ci = NL - 16
	m.G0 = ci
	Fn1146(m, ci, s2)
	a = m.M
	NM = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if NM != 1 {
		goto du
	}
	NN = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = NN
	*(*int64)(unsafe.Add(a, uint32(df))) = -1
X:
	m.G0 = ci + 16
	rW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if rW != -1 {
		goto dv
	}
	NR = *(*int32)(unsafe.Add(a, uint32(b)+864))
	an = de
	ao = B
	ap = NR
	aq = az
	ar = aJ
	as = cf
	at = f
	goto e
dw:
	s0 = 4
	NJ = m.G0
	s1 = 32
	ch = NJ - s1
	m.G0 = ch
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = 1102728
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = s0
	Li = 32
	*(*int64)(unsafe.Add(a, uint32(ch)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(Li)%64) | base.I64_extend_i32_u(ch+8)
	*(*int64)(unsafe.Add(a, uint32(ch)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(Li)%64) | base.I64_extend_i32_u(ch+s0)
	NK = Fn1273(m, 1049375, ch+16)
	a = m.M
	m.G0 = ch + s1
	an = ay
	ao = B
	ap = NK
	aq = az
	ar = aJ
	as = f
	at = f
	goto e
dx:
	Fn1146(m, b+856, b+1272)
	a = m.M
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if NE != 1 {
		goto dy
	}
	NF = *(*int32)(unsafe.Add(a, uint32(b)+860))
	an = ay
	ao = B
	ap = NF
	aq = az
	ar = aJ
	as = cf
	at = f
	goto e
ds:
	NC = m.G0
	sZ = 32
	cg = NC - sZ
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = 1102728
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 3
	Lh = 32
	*(*int64)(unsafe.Add(a, uint32(cg)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(Lh)%64) | base.I64_extend_i32_u(cg+8)
	*(*int64)(unsafe.Add(a, uint32(cg)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(Lh)%64) | base.I64_extend_i32_u(cg+4)
	ND = Fn1273(m, 1049375, cg+16)
	a = m.M
	m.G0 = cg + sZ
	an = ay
	ao = B
	ap = ND
	aq = az
	ar = f
	as = f
	at = f
	goto e
dt:
	Fn1146(m, b+856, b+1272)
	a = m.M
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if Nx == 1 {
		Ny = *(*int32)(unsafe.Add(a, uint32(b)+860))
		an = ay
		ao = B
		ap = Ny
		aq = az
		ar = aJ
		as = f
		at = f
		goto e
	}
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	if Nz != 1 {
		goto dw
	}
	NA = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	Fn1260(m, b+128, NA)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	NB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if NB&1 == 0 {
		goto dx
	}
	an = ay
	ao = B
	ap = cf
	aq = az
	ar = aJ
	as = cf
	at = f
	goto e
dy:
	NG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	if NG != 1 {
		de = 0
		goto aV
	}
	NH = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	Fn1260(m, b+120, NH)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	NI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if NI&1 == 0 {
		de = mn
		goto aV
	}
	an = mn
	ao = B
	ap = mn
	aq = az
	ar = aJ
	as = cf
	at = f
	goto e
du:
	NO = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	if NO == 0 {
		*(*int64)(unsafe.Add(a, uint32(df))) = 2
		goto X
	}
	NP = *(*int32)(unsafe.Add(a, uint32(s2)))
	Fn1243(m, ci, NP)
	a = m.M
	Lj = *(*int64)(unsafe.Add(a, uint32(ci)))
	if Lj == 2 {
		NQ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
		*(*int32)(unsafe.Add(a, uint32(df)+8)) = NQ
		*(*int64)(unsafe.Add(a, uint32(df))) = -1
		goto X
	}
	ahK = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = ahK
	*(*int64)(unsafe.Add(a, uint32(df))) = Lj
	goto X
dv:
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	dg = b + 856
	s3 = b + 1272
	NS = m.G0
	cj = NS - 16
	m.G0 = cj
	Fn1146(m, cj+8, s3)
	a = m.M
	NT = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+8)))
	if NT != 1 {
		goto dz
	}
	NU = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = NU
	NV = 1
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(NV)
Y:
	m.G0 = cj + 16
	N4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if N4 != 1 {
		goto dA
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+860))
	an = de
	ao = B
	ap = N5
	aq = az
	ar = aJ
	as = cf
	at = f
	goto e
dz:
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+9)))
	if NW == 0 {
		NX = 512
		*(*uint16)(unsafe.Add(a, uint32(dg))) = uint16(NX)
		goto Y
	}
	NY = *(*int32)(unsafe.Add(a, uint32(s3)))
	Fn1275(m, cj+8, NY)
	a = m.M
	NZ = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+8)))
	if NZ == 1 {
		N0 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
		*(*int32)(unsafe.Add(a, uint32(dg)+4)) = N0
		N1 = 1
		*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(N1)
		goto Y
	}
	N2 = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+9)))
	*(*uint8)(unsafe.Add(a, uint32(dg)+1)) = uint8(N2)
	N3 = 0
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(N3)
	goto Y
dA:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	dh = b + 856
	s5 = b + 1272
	N6 = m.G0
	ck = N6 - 16
	m.G0 = ck
	Fn1146(m, ck+8, s5)
	a = m.M
	N7 = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+8)))
	if N7 != 1 {
		goto dB
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = N8
	N9 = 1
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(N9)
Z:
	m.G0 = ck + 16
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if Oi != 1 {
		goto dC
	}
	Oj = *(*int32)(unsafe.Add(a, uint32(b)+860))
	an = de
	ao = B
	ap = Oj
	aq = az
	ar = aJ
	as = cf
	at = f
	goto e
dB:
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+9)))
	if Oa == 0 {
		Ob = 65280
		*(*uint16)(unsafe.Add(a, uint32(dh))) = uint16(Ob)
		goto Z
	}
	Oc = *(*int32)(unsafe.Add(a, uint32(s5)))
	Fn1272(m, ck+8, Oc)
	a = m.M
	Od = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+8)))
	if Od == 1 {
		Oe = *(*int32)(unsafe.Add(a, uint32(ck)+12))
		*(*int32)(unsafe.Add(a, uint32(dh)+4)) = Oe
		Of = 1
		*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(Of)
		goto Z
	}
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+9)))
	*(*uint8)(unsafe.Add(a, uint32(dh)+1)) = uint8(Og)
	Oh = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(Oh)
	goto Z
dC:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	if hQ == 255 {
		goto dc
	}
	di = b + 856
	s6 = b + 1272
	Ok = m.G0
	bN = Ok - 16
	m.G0 = bN
	Fn1146(m, bN+4, s6)
	a = m.M
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+4)))
	if Ol != 1 {
		goto dD
	}
	Om = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = Om
	*(*int32)(unsafe.Add(a, uint32(di))) = -2
aa:
	m.G0 = bN + 16
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+860))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if dj == -2 {
		an = de
		ao = dj
		ap = s7
		aq = az
		ar = aJ
		as = cf
		at = hQ
		goto e
	}
	if rW == 2 {
		goto dE
	}
	Ll = rW
dF:
	if s4 == 2 {
		goto dG
	}
	s8 = s4
dH:
	Os = *(*int32)(unsafe.Add(a, uint32(b)+864))
	base.MemoryCopy(m, b+720, b+1064, int32(136))
	Ot = base.B2i32(dj == -1)
	if dj == -1 {
		goto dI
	}
	s9 = Os
dJ:
	if dj == -1 {
		goto dK
	}
	ta = s7
dL:
	if dj == -1 {
		goto dM
	}
	tb = dj
dN:
	cy = de
	dT = base.I32_wrap_i64(int64(uint64(Lk) >> 32))
	eN = base.I32_wrap_i64(Lk)
	vP = eG
	vQ = eH
	vR = mm
	dU = az
	dV = aJ
	dW = cf
	dX = hQ
	lU = Ll
	dY = s8
	vS = s9
	vT = ta
	vU = tb
	goto aO
dD:
	On = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+5)))
	if On == 0 {
		*(*int32)(unsafe.Add(a, uint32(di))) = -1
		goto aa
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(s6)))
	Fn1259(m, bN+4, Oo)
	a = m.M
	Op = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if Op == -1 {
		Oq = *(*int32)(unsafe.Add(a, uint32(bN)+8))
		*(*int32)(unsafe.Add(a, uint32(di)+4)) = Oq
		*(*int32)(unsafe.Add(a, uint32(di))) = -2
		goto aa
	}
	Or = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = Or
	ahL = *(*int64)(unsafe.Add(a, uint32(bN)+4))
	*(*int64)(unsafe.Add(a, uint32(di))) = ahL
	goto aa
dE:
	Ll = 0
	goto dF
dG:
	s8 = 0
	goto dH
dI:
	s9 = 0
	goto dJ
dK:
	ta = 4
	goto dL
dM:
	tb = 0
	goto dN
V:
	OG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1276)) = uint8(OG)
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = b + 336
	Fn1148(m, b+856, b+1272)
	a = m.M
	OH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if OH == 0 {
		goto dO
	}
	ms = -1
	uL = mq
	uM = ms
	uN = f
	uO = f
	uP = f
	uQ = f
	uR = f
	uS = f
	mP = ms
	uT = f
	uU = f
	uV = ms
	uW = f
	uX = f
	uY = f
	goto aR
aT:
	OF = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*uint8)(unsafe.Add(a, uint32(OF+mo))) = uint8(te)
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = mo + 1
	mq = hR
	mr = te
	goto V
dd:
	mp = tg
	goto de
df:
	OE = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	*(*int32)(unsafe.Add(a, uint32(cO))) = mp
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = OE
	m.G0 = dk + 16
	goto aT
dO:
	A = b + 1188
	ti = 4
	tj = b + 980
	fG = 0
	mt = -1
	q = fG
	a3 = mr
	k = mt
	o = f
	s = f
	t = f
	u = f
	aI = 2
	l = 255
	n = 2
	g = mt
	hS = f
	r = f
	i = mt
	aK = fG
	aL = fG
	aM = fG
	aN = fG
	p = f
	a4 = f
	a5 = f
	v = f
dP:
	OI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	if OI != 1 {
		goto dQ
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	OJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	OK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(OK)
	eI = d + 12
	if OJ != 1 {
		D = hS
		goto ab
	}
	hT = *(*int32)(unsafe.Add(a, uint32(eI)))
	if hT == -1 {
		D = hT
		goto ab
	}
	OL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mu != hT {
		goto aW
	}
	OM = m.G0
	dl = OM - 16
	m.G0 = dl
	tk = *(*int32)(unsafe.Add(a, uint32(eI)))
	ON = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	tl = tk << 1
	tm = 8
	if uint32(tm) < uint32(tl) {
		goto dR
	}
	mv = tm
dS:
	Fn28(m, dl+4, tk, ON, mv)
	a = m.M
	OO = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if OO != 1 {
		goto dT
	}
	OP = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	OQ = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	Fn27(m, OP, OQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1148(m, b+856, b+1272)
	a = m.M
	SL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if SL != 0 {
		uL = a7
		uM = a8
		uN = a9
		uO = ba
		uP = bb
		uQ = bc
		uR = bd
		uS = be
		mP = bf
		uT = D
		uU = bg
		uV = bh
		uW = A
		uX = bi
		uY = bj
		goto aR
	}
	q = a7
	a3 = bY
	k = a8
	o = a9
	s = ba
	t = bb
	u = bc
	aI = cb
	l = bd
	n = be
	g = bf
	hS = D
	r = bg
	i = bh
	aK = bZ
	aL = b0
	aM = b1
	aN = b2
	p = bi
	a4 = b3
	a5 = b4
	v = bj
	goto dP
dU:
	Sw = m.G0
	bX = Sw - 32
	m.G0 = bX
	Fn1147(m, bX+12, d)
	a = m.M
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+12)))
	if Sx != 1 {
		goto dV
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	dL = Sy
q:
	m.G0 = bX + 32
	if dL != 0 {
		uG = dL
		goto dW
	}
	Fn1270(m, b+856, d)
	a = m.M
	uE = *(*int32)(unsafe.Add(a, uint32(b)+856))
	uF = *(*int32)(unsafe.Add(a, uint32(b)+976))
	if uF != -1 {
		goto dX
	}
	uG = uE
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	uK = uG
	mO = -1
	goto aS
dY:
	Sf = m.G0
	bW = Sf - 32
	m.G0 = bW
	Fn1147(m, bW+12, d)
	a = m.M
	Sg = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+12)))
	if Sg != 1 {
		goto dZ
	}
	Sh = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	dK = Sh
r:
	m.G0 = bW + 32
	if dK == 0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	uB = dK
d1:
	R = uB
	S = q
	T = 1
	U = -1
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
aX:
	ux = 1
	in = ux
	mS = uw
	mT = q
	io = ux
	ip = k
	iq = o
	mU = s
	mV = t
	mW = u
	mX = l
	mY = n
	ir = g
	mZ = D
	m0 = r
	m1 = A
	goto T
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	Se = *(*int32)(unsafe.Add(a, uint32(b)+860))
	uw = Se
	goto aX
ac:
	a6 = b + 856
	Fn1077(m, a6)
	a = m.M
	Fn1077(m, b+896)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	uk = *(*int32)(unsafe.Add(a, uint32(a6)+116))
	if uk == 0 {
		goto d3
	}
	ul = uk
	mJ = uj
d4:
	Fn1077(m, mJ)
	a = m.M
	um = ul + -1
	if um != 0 {
		ul = um
		mJ = mJ + 40
		goto d4
	}
d3:
	Sa = *(*int32)(unsafe.Add(a, uint32(a6)+108))
	if Sa == 0 {
		goto d5
	}
	Fn1867(m, uj)
	a = m.M
d5:
	un = *(*int32)(unsafe.Add(a, uint32(a6)+124))
	uo = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if uo == 0 {
		goto d6
	}
	up = uo
	mK = un
d7:
	Fn1077(m, mK)
	a = m.M
	uq = up + -1
	if uq != 0 {
		up = uq
		mK = mK + 40
		goto d7
	}
d6:
	Sb = *(*int32)(unsafe.Add(a, uint32(a6)+120))
	if Sb == 0 {
		goto d8
	}
	Fn1867(m, un)
	a = m.M
d8:
	ur = *(*int32)(unsafe.Add(a, uint32(a6)+96))
	if ur == 0 {
		goto d9
	}
	Sc = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	Fn1867(m, Sc+(ur^-1)<<2&-8)
	a = m.M
d9:
	us = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	ut = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	if ut == 0 {
		goto ea
	}
	uu = ut
	mL = us
eb:
	Fn1066(m, mL)
	a = m.M
	uv = uu + -1
	if uv != 0 {
		uu = uv
		mL = mL + 136
		goto eb
	}
ea:
	Sd = *(*int32)(unsafe.Add(a, uint32(a6)+80))
	if Sd == 0 {
		goto ec
	}
	Fn1867(m, us)
	a = m.M
ec:
	h7 = t5
	h8 = mI
	h9 = q
	ia = RU
	ib = k
	ic = o
	id = s
	ie = t
	ig = u
	ih = l
	ii = n
	ij = g
	ik = hS
	il = r
	mQ = i
	im = A
	mR = v
	goto U
G:
	if k == 0 {
		mI = fH
		goto ac
	}
	Fn1868(m, o)
	a = m.M
	mI = fH
	goto ac
ed:
	R8 = m.G0
	ui = 16
	dJ = R8 - ui
	m.G0 = dJ
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 1101371
	*(*int64)(unsafe.Add(a, uint32(dJ)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dJ)
	R9 = Fn1273(m, 1060390, dJ+8)
	a = m.M
	m.G0 = dJ + ui
	h7 = t5
	h8 = R9
	h9 = q
	ia = 1
	ib = k
	ic = o
	id = s
	ie = t
	ig = u
	ih = l
	ii = n
	ij = g
	ik = hS
	il = r
	mQ = i
	im = A
	mR = v
	goto U
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	R6 = m.G0
	uh = 16
	dI = R6 - uh
	m.G0 = dI
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(dI))) = 1101383
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dI)
	R7 = Fn1273(m, 1060410, dI+8)
	a = m.M
	m.G0 = dI + uh
	R = R7
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	t5 = base.B2i32(g == -1)
	if g == -1 {
		goto ed
	}
	base.MemoryCopy(m, b+856, b+1064, int32(136))
	RU = base.B2i32(k == -1)
	if k == -1 {
		goto ef
	}
	if aK&1 == 0 {
		goto eg
	}
	if aL&1 == 0 {
		goto eh
	}
	if aM&1 == 0 {
		goto ei
	}
	t6 = 255
	if l&t6 != t6 {
		goto ej
	}
	RV = m.G0
	t7 = 16
	dD = RV - t7
	m.G0 = dD
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(dD))) = 1101416
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dD)
	RW = Fn1273(m, 1060390, dD+8)
	a = m.M
	m.G0 = dD + t7
	fH = RW
	goto G
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	Fn1248(m, b+856, eI, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+860))
	OT = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if OT == 2 {
		dM = Q
		goto j
	}
	OU = *(*int32)(unsafe.Add(a, uint32(b)+864))
	switch OU + -3 {
	case 0:
		goto ek
	case 1:
		goto el
	case 2:
		goto em
	case 3:
		goto en
	case 4:
		goto eo
	case 5:
		goto ep
	case 6:
		goto eq
	default:
	case 18:
		goto er
	}
h:
	tJ = Fn1271(m, d)
	a = m.M
	if tJ != 0 {
		dM = tJ
		goto j
	}
	a7 = q
	bY = a3
	a8 = k
	a9 = o
	ba = s
	bb = t
	bc = u
	cb = aI
	bd = l
	be = n
	bf = g
	bg = r
	bh = i
	bZ = aK
	b0 = aL
	b1 = aM
	b2 = aN
	bi = p
	b3 = a4
	b4 = a5
	bj = v
	goto f
aW:
	OS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(OS+mu))) = uint8(OL)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mu + 1
	D = hT
	goto ab
dR:
	mv = tl
	goto dS
dT:
	OR = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	*(*int32)(unsafe.Add(a, uint32(eI))) = mv
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = OR
	m.G0 = dl + 16
	goto aW
es:
	RE = m.G0
	bV = RE - 32
	m.G0 = bV
	Fn1147(m, bV+12, d)
	a = m.M
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+12)))
	if RF != 1 {
		goto et
	}
	RG = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	dC = RG
s:
	m.G0 = bV + 32
	if dC == 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	uw = dC
	goto aX
ev:
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	a7 = q
	bY = a3
	a8 = k
	a9 = o
	ba = s
	bb = t
	bc = u
	cb = aI
	bd = RD
	be = n
	bf = g
	bg = r
	bh = i
	bZ = aK
	b0 = aL
	b1 = aM
	b2 = aN
	bi = p
	b3 = a4
	b4 = a5
	bj = v
	goto f
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	RB = m.G0
	t1 = 16
	dB = RB - t1
	m.G0 = dB
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(dB))) = 1101416
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dB)
	RC = Fn1273(m, 1060410, dB+8)
	a = m.M
	m.G0 = dB + t1
	R = RC
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
ex:
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+857)))
	a7 = q
	bY = a3
	a8 = k
	a9 = o
	ba = s
	bb = t
	bc = u
	cb = aI
	bd = l
	be = RA
	bf = g
	bg = r
	bh = i
	bZ = aK
	b0 = aL
	b1 = aM
	b2 = aN
	bi = p
	b3 = a4
	b4 = a5
	bj = v
	goto f
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	Ry = m.G0
	t0 = 16
	dA = Ry - t0
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(dA))) = 1101413
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dA)
	Rz = Fn1273(m, 1060410, dA+8)
	a = m.M
	m.G0 = dA + t0
	R = Rz
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
ez:
	Rh = m.G0
	bU = Rh - 32
	m.G0 = bU
	Fn1147(m, bU+12, d)
	a = m.M
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+12)))
	if Ri != 1 {
		goto eA
	}
	Rj = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	dz = Rj
t:
	m.G0 = bU + 32
	if dz != 0 {
		dM = dz
		goto j
	}
	Fn1243(m, b+856, d)
	a = m.M
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if Ln != 2 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+864))
	R = Rv
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
eC:
	Q1 = m.G0
	bT = Q1 - 32
	m.G0 = bT
	Fn1147(m, bT+12, d)
	a = m.M
	Q2 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+12)))
	if Q2 != 1 {
		goto eD
	}
	Q3 = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	dy = Q3
u:
	m.G0 = bT + 32
	if dy == 0 {
		goto eE
	}
	tX = 1
	mF = dy
eF:
	if tX&1 == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	R = mF
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
eH:
	QL = m.G0
	bS = QL - 32
	m.G0 = bS
	Fn1147(m, bS+12, d)
	a = m.M
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+12)))
	if QM != 1 {
		goto eI
	}
	QN = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	dx = QN
v:
	m.G0 = bS + 32
	if dx == 0 {
		goto eJ
	}
	tU = 1
	h1 = dx
eK:
	if tU&1 == 0 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	R = h1
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = h1
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
eM:
	Qv = m.G0
	bR = Qv - 32
	m.G0 = bR
	Fn1147(m, bR+12, d)
	a = m.M
	Qw = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+12)))
	if Qw != 1 {
		goto eN
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	dw = Qx
w:
	m.G0 = bR + 32
	if dw == 0 {
		goto eO
	}
	tR = 1
	hZ = dw
eP:
	if tR&1 == 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	R = hZ
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = hZ
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
eR:
	if aK == 1 {
		goto ee
	}
	Qf = m.G0
	bQ = Qf - 32
	m.G0 = bQ
	Fn1147(m, bQ+12, d)
	a = m.M
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+12)))
	if Qg != 1 {
		goto eS
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	dv = Qh
x:
	m.G0 = bQ + 32
	if dv == 0 {
		goto eT
	}
	tO = 1
	hX = dv
eU:
	if tO&1 == 0 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	R = hX
	S = q
	T = 1
	U = k
	V = o
	W = hX
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
eW:
	if k == -1 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	Qd = m.G0
	tL = 16
	du = Qd - tL
	m.G0 = du
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(du))) = 1101377
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(du)
	Qe = Fn1273(m, 1060410, du+8)
	a = m.M
	m.G0 = du + tL
	R = Qe
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
eX:
	if g == -1 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	Qb = m.G0
	tK = 16
	dt = Qb - tK
	m.G0 = dt
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(dt))) = 1101371
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dt)
	Qc = Fn1273(m, 1060410, dt+8)
	a = m.M
	m.G0 = dt + tK
	R = Qc
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
em:
	P9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(Q+4))))
	if P9^1853190766|(Qa^115) == 0 {
		goto eR
	}
	goto h
er:
	ahP = *(*int64)(unsafe.Add(a, uint32(Q)))
	ahQ = *(*int64)(unsafe.Add(a, uint32(Q+8)))
	ahR = *(*int64)(unsafe.Add(a, uint32(Q+13)))
	if base.B2i32(ahP^7453010364988355699|(ahQ^7022926448983961439)|(ahR^8317708060514678386) == 0) == 0 {
		goto h
	}
	if i == -1 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	P7 = m.G0
	tI = 16
	ds = P7 - tI
	m.G0 = ds
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = 21
	*(*int32)(unsafe.Add(a, uint32(ds))) = 1101425
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ds)
	P8 = Fn1273(m, 1060410, ds+8)
	a = m.M
	m.G0 = ds + tI
	R = P8
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
eq:
	ahN = *(*int64)(unsafe.Add(a, uint32(Q)))
	ahO = int64(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if base.B2i32(ahN^8388362703184487798|(ahO^121) == 0) == 0 {
		goto h
	}
	tF = 255
	if l&tF != tF {
		goto ew
	}
	PR = m.G0
	bP = PR - 32
	m.G0 = bP
	Fn1147(m, bP+12, d)
	a = m.M
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+12)))
	if PS != 1 {
		goto eY
	}
	PT = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	dr = PT
y:
	m.G0 = bP + 32
	if dr != 0 {
		dM = dr
		goto j
	}
	Fn1272(m, b+856, d)
	a = m.M
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if P5 == 0 {
		goto ev
	}
	P6 = *(*int32)(unsafe.Add(a, uint32(b)+860))
	dM = P6
	goto j
ek:
	Pc = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	Pd = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	if (Pc^25197|(Pd^116))&65535 != 0 {
		goto h
	}
	if n&255 != 2 {
		goto ey
	}
	Pe = m.G0
	bO = Pe - 32
	m.G0 = bO
	Fn1147(m, bO+12, d)
	a = m.M
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+12)))
	if Pf != 1 {
		goto eZ
	}
	Pg = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	dq = Pg
z:
	m.G0 = bO + 32
	if dq != 0 {
		dM = dq
		goto j
	}
	cP = b + 856
	Ps = m.G0
	cm = Ps - 32
	m.G0 = cm
	Fn1147(m, cm+8, d)
	a = m.M
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+8)))
	if Pt != 1 {
		goto e0
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	tu = Pu
e1:
	PA = 1
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(PA)
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = tu
ad:
	m.G0 = cm + 32
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+856)))
	if PP == 0 {
		goto ex
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(b)+860))
	dM = PQ
	goto j
el:
	O9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if O9 != 1684366707 {
		goto h
	}
	if aI == 2 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	Pa = m.G0
	tr = 16
	dp = Pa - tr
	m.G0 = dp
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = 1101409
	*(*int64)(unsafe.Add(a, uint32(dp)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dp)
	Pb = Fn1273(m, 1060410, dp+8)
	a = m.M
	m.G0 = dp + tr
	R = Pb
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
ep:
	ahM = *(*int64)(unsafe.Add(a, uint32(Q)))
	if ahM != 8314877900371817582 {
		goto h
	}
	if aN != 1 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	tp = 8
	O7 = m.G0
	tq = 16
	do = O7 - tq
	m.G0 = do
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = tp
	*(*int32)(unsafe.Add(a, uint32(do))) = 1101401
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(do)
	O8 = Fn1273(m, 1060410, do+tp)
	a = m.M
	m.G0 = do + tq
	R = O8
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
eo:
	O3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	O4 = *(*int32)(unsafe.Add(a, uint32(Q+3)))
	if O3^1634890862|(O4^1936024417) != 0 {
		goto h
	}
	if aM != 1 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	O5 = m.G0
	to = 16
	dn = O5 - to
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(dn))) = 1101394
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dn)
	O6 = Fn1273(m, 1060410, dn+8)
	a = m.M
	m.G0 = dn + to
	R = O6
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
en:
	OV = *(*int32)(unsafe.Add(a, uint32(Q)))
	mw = Q + 4
	OW = int32(*(*uint16)(unsafe.Add(a, uint32(mw))))
	if OV^1936875888|(OW^25701) == 0 {
		goto eX
	}
	OX = *(*int32)(unsafe.Add(a, uint32(Q)))
	OY = int32(*(*uint16)(unsafe.Add(a, uint32(mw))))
	if OX^1920298867|(OY^25955) == 0 {
		goto eW
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	O0 = int32(*(*uint16)(unsafe.Add(a, uint32(mw))))
	if OZ^1702130542|(O0^29552) != 0 {
		goto h
	}
	if aL != 1 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	O1 = m.G0
	tn = 16
	dm = O1 - tn
	m.G0 = dm
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(dm))) = 1101388
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dm)
	O2 = Fn1273(m, 1060410, dm+8)
	a = m.M
	m.G0 = dm + tn
	R = O2
	S = q
	T = 1
	U = k
	V = o
	W = s
	X = t
	Y = u
	Z = l
	aa = n
	ab = g
	ac = D
	ad = r
	ae = i
	af = A
	ag = v
	goto d
eZ:
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+13)))
	if Ph != 1 {
		goto e2
	}
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+14)))
	if Pi != 58 {
		goto e3
	}
	Pj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(hU)
	if Pj != 1 {
		dq = hU
		goto z
	}
	ts = d + 12
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	if tt == -1 {
		dq = hU
		goto z
	}
	Pk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mx != tt {
		goto e4
	}
	Fn32(m, ts)
	a = m.M
e4:
	Pl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(Pl+mx))) = uint8(Pk)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mx + 1
	dq = hU
	goto z
e2:
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = 3
	Pp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Pq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Pr = Fn1544(m, bO+20, Pp, Pq)
	a = m.M
	dq = Pr
	goto z
e3:
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = 6
	Pm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Pn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Po = Fn1544(m, bO+20, Pm, Pn)
	a = m.M
	dq = Po
	goto z
aY:
	PO = 0
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(PO)
	*(*uint8)(unsafe.Add(a, uint32(cP)+1)) = uint8(tE)
	goto ad
aZ:
	PN = 1
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(PN)
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = tD
	goto ad
e5:
	PK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	tz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(tz)
	if PK != 1 {
		goto a0
	}
	tA = d + 12
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	if tB == -1 {
		goto a0
	}
	PL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mz != tB {
		goto e6
	}
	Fn32(m, tA)
	a = m.M
e6:
	PM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(PM+mz))) = uint8(PL)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mz + 1
a0:
	tC = Fn1246(m, d, 1103538, 4)
	a = m.M
	if tC == 0 {
		tE = tz
		goto aY
	}
	tD = tC
	goto aZ
e7:
	PG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	PH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(PH)
	tv = 1
	if PG != tv {
		goto a1
	}
	tw = d + 12
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	if tx == -1 {
		goto a1
	}
	PI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	my = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if my != tx {
		goto e8
	}
	Fn32(m, tw)
	a = m.M
e8:
	PJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(PJ+my))) = uint8(PI)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = my + 1
a1:
	ty = Fn1246(m, d, 1103535, 3)
	a = m.M
	if ty != 0 {
		tD = ty
		goto aZ
	}
	tE = tv
	goto aY
e9:
	PB = Fn1245(m, d, cm+31, 1103640)
	a = m.M
	PC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	PD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	PE = Fn1047(m, PB, PC, PD)
	a = m.M
	PF = 1
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(PF)
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = PE
	goto ad
e0:
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+9)))
	if Pv != 1 {
		goto fa
	}
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+10)))
	switch Pw + -102 {
	case 0:
		goto e5
	default:
		goto e9
	case 14:
		goto e7
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = 5
	Px = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Py = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Pz = Fn1544(m, cm+16, Px, Py)
	a = m.M
	tu = Pz
	goto e1
eY:
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+13)))
	if PU != 1 {
		goto fb
	}
	PV = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+14)))
	if PV != 58 {
		goto fc
	}
	PW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	hV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(hV)
	if PW != 1 {
		dr = hV
		goto y
	}
	tG = d + 12
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	if tH == -1 {
		dr = hV
		goto y
	}
	PX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mA != tH {
		goto fd
	}
	Fn32(m, tG)
	a = m.M
fd:
	PY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(PY+mA))) = uint8(PX)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mA + 1
	dr = hV
	goto y
fb:
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = 3
	P2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	P3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	P4 = Fn1544(m, bP+20, P2, P3)
	a = m.M
	dr = P4
	goto y
fc:
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = 6
	PZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	P0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	P1 = Fn1544(m, bP+20, PZ, P0)
	a = m.M
	dr = P1
	goto y
eT:
	Fn1260(m, b+160, d)
	a = m.M
	Qt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Qu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	tO = Qu
	hX = Qt
	goto eU
eS:
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+13)))
	if Qi != 1 {
		goto fe
	}
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+14)))
	if Qj != 58 {
		goto ff
	}
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	hW = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(hW)
	if Qk != 1 {
		dv = hW
		goto x
	}
	tM = d + 12
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	if tN == -1 {
		dv = hW
		goto x
	}
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mB != tN {
		goto fg
	}
	Fn32(m, tM)
	a = m.M
fg:
	Qm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(Qm+mB))) = uint8(Ql)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mB + 1
	dv = hW
	goto x
fe:
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = 3
	Qq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Qr = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Qs = Fn1544(m, bQ+20, Qq, Qr)
	a = m.M
	dv = Qs
	goto x
ff:
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = 6
	Qn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Qo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Qp = Fn1544(m, bQ+20, Qn, Qo)
	a = m.M
	dv = Qp
	goto x
eV:
	a7 = q
	bY = a3
	a8 = k
	a9 = o
	ba = hX
	bb = t
	bc = u
	cb = aI
	bd = l
	be = n
	bf = g
	bg = r
	bh = i
	bZ = 1
	b0 = aL
	b1 = aM
	b2 = aN
	bi = p
	b3 = a4
	b4 = a5
	bj = v
	goto f
eO:
	Fn1260(m, b+152, d)
	a = m.M
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	QK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	tR = QK
	hZ = QJ
	goto eP
eN:
	Qy = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+13)))
	if Qy != 1 {
		goto fh
	}
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+14)))
	if Qz != 58 {
		goto fi
	}
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	hY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(hY)
	if QA != 1 {
		dw = hY
		goto w
	}
	tP = d + 12
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	if tQ == -1 {
		dw = hY
		goto w
	}
	QB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mC != tQ {
		goto fj
	}
	Fn32(m, tP)
	a = m.M
fj:
	QC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(QC+mC))) = uint8(QB)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mC + 1
	dw = hY
	goto w
fh:
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = 3
	QG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	QH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	QI = Fn1544(m, bR+20, QG, QH)
	a = m.M
	dw = QI
	goto w
fi:
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = 6
	QD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	QE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	QF = Fn1544(m, bR+20, QD, QE)
	a = m.M
	dw = QF
	goto w
eQ:
	a7 = q
	bY = a3
	a8 = k
	a9 = o
	ba = s
	bb = hZ
	bc = u
	cb = aI
	bd = l
	be = n
	bf = g
	bg = r
	bh = i
	bZ = aK
	b0 = 1
	b1 = aM
	b2 = aN
	bi = p
	b3 = a4
	b4 = a5
	bj = v
	goto f
eJ:
	Fn1260(m, b+168, d)
	a = m.M
	QZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Q0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tU = Q0
	h1 = QZ
	goto eK
eI:
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+13)))
	if QO != 1 {
		goto fk
	}
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+14)))
	if QP != 58 {
		goto fl
	}
	QQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	h0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(h0)
	if QQ != 1 {
		dx = h0
		goto v
	}
	tS = d + 12
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	if tT == -1 {
		dx = h0
		goto v
	}
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mD != tT {
		goto fm
	}
	Fn32(m, tS)
	a = m.M
fm:
	QS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(QS+mD))) = uint8(QR)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mD + 1
	dx = h0
	goto v
fk:
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = 3
	QW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	QX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	QY = Fn1544(m, bS+20, QW, QX)
	a = m.M
	dx = QY
	goto v
fl:
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = 6
	QT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	QU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	QV = Fn1544(m, bS+20, QT, QU)
	a = m.M
	dx = QV
	goto v
eL:
	a7 = q
	bY = a3
	a8 = k
	a9 = o
	ba = s
	bb = t
	bc = h1
	cb = aI
	bd = l
	be = n
	bf = g
	bg = r
	bh = i
	bZ = aK
	b0 = aL
	b1 = 1
	b2 = aN
	bi = p
	b3 = a4
	b4 = a5
	bj = v
	goto f
eE:
	Fn1260(m, b+176, d)
	a = m.M
	Rf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	tX = Rg
	mF = Rf
	goto eF
eD:
	Q4 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+13)))
	if Q4 != 1 {
		goto fn
	}
	Q5 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+14)))
	if Q5 != 58 {
		goto fo
	}
	Q6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(h2)
	if Q6 != 1 {
		dy = h2
		goto u
	}
	tV = d + 12
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	if tW == -1 {
		dy = h2
		goto u
	}
	Q7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mE != tW {
		goto fp
	}
	Fn32(m, tV)
	a = m.M
fp:
	Q8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(Q8+mE))) = uint8(Q7)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mE + 1
	dy = h2
	goto u
fn:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = 3
	Rc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Rd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Re = Fn1544(m, bT+20, Rc, Rd)
	a = m.M
	dy = Re
	goto u
fo:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = 6
	Q9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Ra = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Rb = Fn1544(m, bT+20, Q9, Ra)
	a = m.M
	dy = Rb
	goto u
eG:
	a7 = q
	bY = a3
	a8 = k
	a9 = o
	ba = s
	bb = t
	bc = u
	cb = aI
	bd = l
	be = n
	bf = g
	bg = r
	bh = i
	bZ = aK
	b0 = aL
	b1 = aM
	b2 = 1
	bi = p
	b3 = mF
	b4 = a5
	bj = v
	goto f
eA:
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+13)))
	if Rk != 1 {
		goto fq
	}
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+14)))
	if Rl != 58 {
		goto fr
	}
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(h3)
	if Rm != 1 {
		dz = h3
		goto t
	}
	tY = d + 12
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	if tZ == -1 {
		dz = h3
		goto t
	}
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mG != tZ {
		goto fs
	}
	Fn32(m, tY)
	a = m.M
fs:
	Ro = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(Ro+mG))) = uint8(Rn)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mG + 1
	dz = h3
	goto t
fq:
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = 3
	Rs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Rt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Ru = Fn1544(m, bU+20, Rs, Rt)
	a = m.M
	dz = Ru
	goto t
fr:
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = 6
	Rp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Rq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Rr = Fn1544(m, bU+20, Rp, Rq)
	a = m.M
	dz = Rr
	goto t
eB:
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+868))
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+864))
	a7 = Rw
	bY = Rx
	a8 = k
	a9 = o
	ba = s
	bb = t
	bc = u
	cb = Ln
	bd = l
	be = n
	bf = g
	bg = r
	bh = i
	bZ = aK
	b0 = aL
	b1 = aM
	b2 = aN
	bi = p
	b3 = a4
	b4 = a5
	bj = v
	goto f
eu:
	Fn1259(m, b+856, d)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if t4 == -1 {
		goto d2
	}
	RS = *(*int32)(unsafe.Add(a, uint32(b)+864))
	RT = *(*int32)(unsafe.Add(a, uint32(b)+860))
	a7 = q
	bY = a3
	a8 = k
	a9 = o
	ba = s
	bb = t
	bc = u
	cb = aI
	bd = l
	be = n
	bf = g
	bg = r
	bh = t4
	bZ = aK
	b0 = aL
	b1 = aM
	b2 = aN
	bi = p
	b3 = a4
	b4 = RS
	bj = RT
	goto f
et:
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+13)))
	if RH != 1 {
		goto ft
	}
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+14)))
	if RI != 58 {
		goto fu
	}
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(h4)
	if RJ != 1 {
		dC = h4
		goto s
	}
	t2 = d + 12
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	if t3 == -1 {
		dC = h4
		goto s
	}
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mH != t3 {
		goto fv
	}
	Fn32(m, t2)
	a = m.M
fv:
	RL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(RL+mH))) = uint8(RK)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mH + 1
	dC = h4
	goto s
ft:
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = 3
	RP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	RQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	RR = Fn1544(m, bV+20, RP, RQ)
	a = m.M
	dC = RR
	goto s
fu:
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = 6
	RM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	RN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	RO = Fn1544(m, bV+20, RM, RN)
	a = m.M
	dC = RO
	goto s
ej:
	base.MemoryCopy(m, b+720, b+1064, int32(136))
	if aI == 2 {
		goto fw
	}
	Lo = aI
fx:
	R5 = base.B2i32(i == -1)
	if i == -1 {
		goto fy
	}
	uc = a5
fz:
	if i == -1 {
		goto fA
	}
	ud = v
fB:
	if i == -1 {
		goto fC
	}
	ue = i
fD:
	if aN&1 != 0 {
		goto fE
	}
	uf = 0
fF:
	if n&255 == 2 {
		goto fG
	}
	ug = n
fH:
	cx = uf
	dN = q
	eK = a3
	vc = uc
	vd = k
	ve = o
	dO = s
	dP = t
	dQ = u
	dR = l
	lS = Lo
	dS = ug
	vf = ud
	vg = ue
	vh = r
	eL = A
	goto aP
ei:
	R3 = m.G0
	ub = 16
	dH = R3 - ub
	m.G0 = dH
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(dH))) = 1101394
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dH)
	R4 = Fn1273(m, 1060390, dH+8)
	a = m.M
	m.G0 = dH + ub
	fH = R4
	goto G
eh:
	R1 = m.G0
	ua = 16
	dG = R1 - ua
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(dG))) = 1101388
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dG)
	R2 = Fn1273(m, 1060390, dG+8)
	a = m.M
	m.G0 = dG + ua
	fH = R2
	goto G
eg:
	RZ = m.G0
	t9 = 16
	dF = RZ - t9
	m.G0 = dF
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(dF))) = 1101383
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dF)
	R0 = Fn1273(m, 1060390, dF+8)
	a = m.M
	m.G0 = dF + t9
	fH = R0
	goto G
ef:
	RX = m.G0
	t8 = 16
	dE = RX - t8
	m.G0 = dE
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(dE))) = 1101377
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(dE)
	RY = Fn1273(m, 1060390, dE+8)
	a = m.M
	m.G0 = dE + t8
	mI = RY
	goto ac
fw:
	Lo = 0
	goto fx
fy:
	uc = 0
	goto fz
fA:
	ud = 4
	goto fB
fC:
	ue = 0
	goto fD
fE:
	uf = a4
	goto fF
fG:
	ug = 0
	goto fH
d0:
	Fn1262(m, b+856, d)
	a = m.M
	uA = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if uA == -1 {
		goto fI
	}
	St = *(*int32)(unsafe.Add(a, uint32(b)+864))
	Su = *(*int32)(unsafe.Add(a, uint32(b)+860))
	a7 = q
	bY = a3
	a8 = uA
	a9 = Su
	ba = s
	bb = t
	bc = u
	cb = aI
	bd = l
	be = n
	bf = g
	bg = St
	bh = i
	bZ = aK
	b0 = aL
	b1 = aM
	b2 = aN
	bi = p
	b3 = a4
	b4 = a5
	bj = v
	goto f
dZ:
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+13)))
	if Si != 1 {
		goto fJ
	}
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+14)))
	if Sj != 58 {
		goto fK
	}
	Sk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	h5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(h5)
	if Sk != 1 {
		dK = h5
		goto r
	}
	uy = d + 12
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	if uz == -1 {
		dK = h5
		goto r
	}
	Sl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mM != uz {
		goto fL
	}
	Fn32(m, uy)
	a = m.M
fL:
	Sm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(Sm+mM))) = uint8(Sl)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mM + 1
	dK = h5
	goto r
fJ:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = 3
	Sq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Sr = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Ss = Fn1544(m, bW+20, Sq, Sr)
	a = m.M
	dK = Ss
	goto r
fK:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = 6
	Sn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	So = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Sp = Fn1544(m, bW+20, Sn, So)
	a = m.M
	dK = Sp
	goto r
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = g
	Sv = *(*int32)(unsafe.Add(a, uint32(b)+860))
	uB = Sv
	goto d1
dX:
	base.MemoryCopy(m, b+1064|ti, b+856|ti, int32(116))
	SK = *(*int32)(unsafe.Add(a, uint32(tj)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = SK
	ahS = *(*int64)(unsafe.Add(a, uint32(tj)))
	*(*int64)(unsafe.Add(a, uint32(A))) = ahS
	a7 = q
	bY = a3
	a8 = k
	a9 = o
	ba = s
	bb = t
	bc = u
	cb = aI
	bd = l
	be = n
	bf = uF
	bg = r
	bh = i
	bZ = aK
	b0 = aL
	b1 = aM
	b2 = aN
	bi = uE
	b3 = a4
	b4 = a5
	bj = v
	goto f
dV:
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+13)))
	if Sz != 1 {
		goto fM
	}
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+14)))
	if SA != 58 {
		goto fN
	}
	SB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(h6)
	if SB != 1 {
		dL = h6
		goto q
	}
	uC = d + 12
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	if uD == -1 {
		dL = h6
		goto q
	}
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	mN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mN != uD {
		goto fO
	}
	Fn32(m, uC)
	a = m.M
fO:
	SD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(SD+mN))) = uint8(SC)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mN + 1
	dL = h6
	goto q
fM:
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = 3
	SH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	SI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	SJ = Fn1544(m, bX+20, SH, SI)
	a = m.M
	dL = SJ
	goto q
fN:
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = 6
	SE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	SF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	SG = Fn1544(m, bX+20, SE, SF)
	a = m.M
	dL = SG
	goto q
fP:
	dc = eJ
	goto i
db:
	*(*int32)(unsafe.Add(a, uint32(eJ)+16)) = SP
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = SO
	SQ = *(*int32)(unsafe.Add(a, uint32(uJ)+8))
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = SQ
	ahT = *(*int64)(unsafe.Add(a, uint32(uJ)))
	*(*int64)(unsafe.Add(a, uint32(eJ))) = ahT
	goto fP
cY:
	S1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+13)))
	if S1 != 1 {
		goto fQ
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+14)))
	if vj == 125 {
		goto fR
	}
	if vj == 44 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = 22
	S2 = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	S3 = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	S4 = Fn1544(m, aP+20, S2, S3)
	a = m.M
	am = S4
	goto l
fQ:
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = 3
	Tb = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	Tc = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	Td = Fn1544(m, aP+20, Tb, Tc)
	a = m.M
	am = Td
	goto l
fS:
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = 21
	S8 = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	S9 = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	Ta = Fn1544(m, aP+20, S8, S9)
	a = m.M
	am = Ta
	goto l
fR:
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+40)))
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(aO)+40)) = uint8(is)
	if S5 != 1 {
		am = is
		goto l
	}
	vk = b + 348
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	if vl == -1 {
		am = is
		goto l
	}
	S6 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+41)))
	m5 = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if m5 != vl {
		goto fT
	}
	Fn32(m, vk)
	a = m.M
fT:
	S7 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*uint8)(unsafe.Add(a, uint32(S7+m5))) = uint8(S6)
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = m5 + 1
	am = is
	goto l
fU:
	To = *(*int32)(unsafe.Add(a, uint32(am)))
	switch To {
	case 0:
		goto fV
	case 1:
		goto fW
	default:
		it = cx
	}
ae:
	Fn1868(m, am)
	a = m.M
	aS = it
	b5 = dN
	aB = eK
	E = dO
	aT = dP
	av = dQ
	a2 = lT
	aD = dR
	aU = dS
	co = eL
	goto g
c0:
	Fn1077(m, aQ)
	a = m.M
	Fn1077(m, b+912)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	vp = *(*int32)(unsafe.Add(a, uint32(aQ)+116))
	if vp == 0 {
		goto fX
	}
	vq = vp
	m6 = vo
fY:
	Fn1077(m, m6)
	a = m.M
	vr = vq + -1
	if vr != 0 {
		vq = vr
		m6 = m6 + 40
		goto fY
	}
fX:
	Tg = *(*int32)(unsafe.Add(a, uint32(aQ)+108))
	if Tg == 0 {
		goto fZ
	}
	Fn1867(m, vo)
	a = m.M
fZ:
	vs = *(*int32)(unsafe.Add(a, uint32(aQ)+124))
	vt = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if vt == 0 {
		goto f0
	}
	vu = vt
	m7 = vs
f1:
	Fn1077(m, m7)
	a = m.M
	vv = vu + -1
	if vv != 0 {
		vu = vv
		m7 = m7 + 40
		goto f1
	}
f0:
	Th = *(*int32)(unsafe.Add(a, uint32(aQ)+120))
	if Th == 0 {
		goto f2
	}
	Fn1867(m, vs)
	a = m.M
f2:
	vw = *(*int32)(unsafe.Add(a, uint32(aQ)+96))
	if vw == 0 {
		goto f3
	}
	Ti = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	Fn1867(m, Ti+(vw^-1)<<2&-8)
	a = m.M
f3:
	vx = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	vy = *(*int32)(unsafe.Add(a, uint32(aQ)+88))
	if vy == 0 {
		goto f4
	}
	vz = vy
	m8 = vx
f5:
	Fn1066(m, m8)
	a = m.M
	vA = vz + -1
	if vA != 0 {
		vz = vA
		m8 = m8 + 136
		goto f5
	}
f4:
	Tj = *(*int32)(unsafe.Add(a, uint32(aQ)+80))
	if Tj == 0 {
		goto f6
	}
	Fn1867(m, vx)
	a = m.M
f6:
	Tk = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	if Tk != 0 {
		Tl = *(*int32)(unsafe.Add(a, uint32(b)+1012))
		Fn1868(m, Tl)
		a = m.M
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	if Tm != 0 {
		Tn = *(*int32)(unsafe.Add(a, uint32(b)+1024))
		Fn1868(m, Tn)
		a = m.M
	}
	aS = cx
	b5 = dN
	aB = am
	E = dO
	aT = dP
	av = dQ
	a2 = 2
	aD = dR
	aU = dS
	co = eL
	goto g
cZ:
	if am != 0 {
		goto fU
	}
	aS = cx
	b5 = dN
	aB = eK
	E = dO
	aT = dP
	av = dQ
	a2 = lT
	aD = dR
	aU = dS
	co = eL
	goto g
fW:
	Tr = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if Tr != 3 {
		it = cx
		goto ae
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	Ts = *(*int32)(unsafe.Add(a, uint32(m9)+12))
	m.T0[Ts].(func(*base.Module, int32))(m, m9)
	a = m.M
	it = m9
	goto ae
fV:
	Tp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if Tp == 0 {
		it = cx
		goto ae
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Fn1868(m, Tq)
	a = m.M
	Fn1868(m, am)
	a = m.M
	aS = cx
	b5 = dN
	aB = eK
	E = dO
	aT = dP
	av = dQ
	a2 = lT
	aD = dR
	aU = dS
	co = eL
	goto g
f7:
	dc = eM
	goto i
cX:
	*(*int32)(unsafe.Add(a, uint32(eM)+16)) = Tu
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = Tt
	Tv = *(*int32)(unsafe.Add(a, uint32(vB)+8))
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = Tv
	ahW = *(*int64)(unsafe.Add(a, uint32(vB)))
	*(*int64)(unsafe.Add(a, uint32(eM))) = ahW
	goto f7
cJ:
	TF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	if TF != 1 {
		goto f8
	}
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	if vW == 93 {
		goto f9
	}
	if vW == 44 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 22
	TG = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	TH = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	TI = Fn1544(m, K+20, TG, TH)
	a = m.M
	au = TI
	goto k
a2:
	TX = *(*int32)(unsafe.Add(a, uint32(K)+16))
	Fn1062(m, vZ, TX)
	a = m.M
	au = v0
	goto k
af:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 22
	TU = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	TV = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	TW = Fn1544(m, K+20, TU, TV)
	a = m.M
	v0 = TW
	goto a2
f8:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 2
	TR = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	TS = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	TT = Fn1544(m, K+20, TR, TS)
	a = m.M
	au = TT
	goto k
ga:
	Fn1056(m, b+348)
	a = m.M
	Fn1147(m, K+12, aA)
	a = m.M
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if vZ == 1 {
		goto af
	}
	TM = int32(*(*uint8)(unsafe.Add(a, uint32(K)+13)))
	if TM != 1 {
		goto af
	}
	TN = int32(*(*uint8)(unsafe.Add(a, uint32(K)+14)))
	if TN&255 != 93 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 21
	TO = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	TP = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	TQ = Fn1544(m, K+20, TO, TP)
	a = m.M
	v0 = TQ
	goto a2
f9:
	TJ = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+40)))
	iE = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+40)) = uint8(iE)
	if TJ != 1 {
		au = iE
		goto k
	}
	vX = b + 348
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	if vY == -1 {
		au = iE
		goto k
	}
	TK = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+41)))
	nd = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if nd != vY {
		goto gb
	}
	Fn32(m, vX)
	a = m.M
gb:
	TL = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*uint8)(unsafe.Add(a, uint32(TL+nd))) = uint8(TK)
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = nd + 1
	au = iE
	goto k
gc:
	T9 = *(*int32)(unsafe.Add(a, uint32(au)))
	switch T9 {
	case 0:
		goto gd
	case 1:
		goto ge
	default:
		iF = cy
	}
ag:
	Fn1868(m, au)
	a = m.M
	aS = iF
	b5 = dT
	aB = eN
	E = dU
	aT = dV
	av = dW
	a2 = lV
	aD = dX
	aU = dY
	co = f
	goto g
cL:
	Fn1077(m, aR)
	a = m.M
	Fn1077(m, b+912)
	a = m.M
	v3 = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	v4 = *(*int32)(unsafe.Add(a, uint32(aR)+116))
	if v4 == 0 {
		goto gf
	}
	v5 = v4
	ne = v3
gg:
	Fn1077(m, ne)
	a = m.M
	v6 = v5 + -1
	if v6 != 0 {
		v5 = v6
		ne = ne + 40
		goto gg
	}
gf:
	T1 = *(*int32)(unsafe.Add(a, uint32(aR)+108))
	if T1 == 0 {
		goto gh
	}
	Fn1867(m, v3)
	a = m.M
gh:
	v7 = *(*int32)(unsafe.Add(a, uint32(aR)+124))
	v8 = *(*int32)(unsafe.Add(a, uint32(aR)+128))
	if v8 == 0 {
		goto gi
	}
	v9 = v8
	nf = v7
gj:
	Fn1077(m, nf)
	a = m.M
	wa = v9 + -1
	if wa != 0 {
		v9 = wa
		nf = nf + 40
		goto gj
	}
gi:
	T2 = *(*int32)(unsafe.Add(a, uint32(aR)+120))
	if T2 == 0 {
		goto gk
	}
	Fn1867(m, v7)
	a = m.M
gk:
	wb = *(*int32)(unsafe.Add(a, uint32(aR)+96))
	if wb == 0 {
		goto gl
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	Fn1867(m, T3+(wb^-1)<<2&-8)
	a = m.M
gl:
	wc = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	wd = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	if wd == 0 {
		goto gm
	}
	we = wd
	ng = wc
gn:
	Fn1066(m, ng)
	a = m.M
	wf = we + -1
	if wf != 0 {
		we = wf
		ng = ng + 136
		goto gn
	}
gm:
	T4 = *(*int32)(unsafe.Add(a, uint32(aR)+80))
	if T4 == 0 {
		goto gp
	}
	Fn1867(m, wc)
	a = m.M
gp:
	T5 = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	if T5 != 0 {
		T6 = *(*int32)(unsafe.Add(a, uint32(b)+1012))
		Fn1868(m, T6)
		a = m.M
	}
	T7 = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	if T7 != 0 {
		T8 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
		Fn1868(m, T8)
		a = m.M
	}
	aS = cy
	b5 = dT
	aB = au
	E = dU
	aT = dV
	av = dW
	a2 = 2
	aD = dX
	aU = dY
	co = f
	goto g
cK:
	if au != 0 {
		goto gc
	}
	aS = cy
	b5 = dT
	aB = eN
	E = dU
	aT = dV
	av = dW
	a2 = lV
	aD = dX
	aU = dY
	co = f
	goto g
ge:
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if Uc != 3 {
		iF = cy
		goto ag
	}
	nh = *(*int32)(unsafe.Add(a, uint32(au)+8))
	Ud = *(*int32)(unsafe.Add(a, uint32(nh)+12))
	m.T0[Ud].(func(*base.Module, int32))(m, nh)
	a = m.M
	iF = nh
	goto ag
gd:
	Ua = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if Ua == 0 {
		iF = cy
		goto ag
	}
	Ub = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Fn1868(m, Ub)
	a = m.M
	Fn1868(m, au)
	a = m.M
	aS = cy
	b5 = dT
	aB = eN
	E = dU
	aT = dV
	av = dW
	a2 = lV
	aD = dX
	aU = dY
	co = f
	goto g
cG:
	wh = b + 184
	wi = 136
	base.MemoryCopy(m, wh, b+584, wi)
	Ui = *(*int32)(unsafe.Add(a, uint32(b)+1328))
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = Ui
	ahZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ahZ
	ah0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ah0
	Uj = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = Uj
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	aV = b + 400
	base.MemoryCopy(m, aV, wh, wi)
	*(*uint8)(unsafe.Add(a, uint32(b)+577)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+576)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = E
	Uk = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = Uk
	ah1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah1
	ah2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = ah2
	Ul = *(*int32)(unsafe.Add(a, uint32(b)+1312))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = Ul
	Fn1147(m, b+1064, b+336)
	a = m.M
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1064)))
	if Um != 1 {
		goto gq
	}
	Un = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	ni = Un
gr:
	Fn1077(m, aV)
	a = m.M
	Fn1077(m, b+440)
	a = m.M
	wk = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	wl = *(*int32)(unsafe.Add(a, uint32(aV)+116))
	if wl == 0 {
		goto gs
	}
	wm = wl
	nj = wk
gt:
	Fn1077(m, nj)
	a = m.M
	wn = wm + -1
	if wn != 0 {
		wm = wn
		nj = nj + 40
		goto gt
	}
gs:
	Us = *(*int32)(unsafe.Add(a, uint32(aV)+108))
	if Us == 0 {
		goto gu
	}
	Fn1867(m, wk)
	a = m.M
gu:
	wo = *(*int32)(unsafe.Add(a, uint32(aV)+124))
	wp = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	if wp == 0 {
		goto gv
	}
	wq = wp
	nk = wo
gw:
	Fn1077(m, nk)
	a = m.M
	wr = wq + -1
	if wr != 0 {
		wq = wr
		nk = nk + 40
		goto gw
	}
gv:
	Ut = *(*int32)(unsafe.Add(a, uint32(aV)+120))
	if Ut == 0 {
		goto gx
	}
	Fn1867(m, wo)
	a = m.M
gx:
	ws = *(*int32)(unsafe.Add(a, uint32(aV)+96))
	if ws == 0 {
		goto gy
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(aV)+92))
	Fn1867(m, Uu+(ws^-1)<<2&-8)
	a = m.M
gy:
	wt = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	wu = *(*int32)(unsafe.Add(a, uint32(aV)+88))
	if wu == 0 {
		goto gz
	}
	wv = wu
	nl = wt
gA:
	Fn1066(m, nl)
	a = m.M
	ww = wv + -1
	if ww != 0 {
		wv = ww
		nl = nl + 136
		goto gA
	}
gz:
	Uv = *(*int32)(unsafe.Add(a, uint32(aV)+80))
	if Uv == 0 {
		goto gB
	}
	Fn1867(m, wt)
	a = m.M
gB:
	Uw = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if Uw != 0 {
		Ux = *(*int32)(unsafe.Add(a, uint32(b)+540))
		Fn1868(m, Ux)
		a = m.M
	}
	Uy = *(*int32)(unsafe.Add(a, uint32(b)+548))
	if Uy == 0 {
		dc = ni
		goto i
	}
	Uz = *(*int32)(unsafe.Add(a, uint32(b)+552))
	Fn1868(m, Uz)
	a = m.M
	dc = ni
	goto i
cH:
	Uh = Fn1544(m, aB, Ue, Uf)
	a = m.M
	Fn1867(m, aB)
	a = m.M
	wg = Uh
	goto cI
gC:
	UA = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if !(UA < 1) {
		UB = *(*int32)(unsafe.Add(a, uint32(b)+352))
		Fn1868(m, UB)
		a = m.M
	}
	UC = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if UC != 0 {
		UD = *(*int32)(unsafe.Add(a, uint32(b)+340))
		Fn1868(m, UD)
		a = m.M
	}
	base.MemoryCopy(m, b+720, b+184, int32(136))
	UE = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = UE
	ah4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah4
	ah5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah5
	UF = *(*int32)(unsafe.Add(a, uint32(b)+1312))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = UF
	aE = Fn1865(m, 20)
	a = m.M
	if aE == 0 {
		goto gD
	}
	*(*int64)(unsafe.Add(a, uint32(aE))) = 4294967297
	ah6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = ah6
	UG = *(*int32)(unsafe.Add(a, uint32(b)+864))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = UG
	eP = Fn1865(m, 12)
	a = m.M
	if eP == 0 {
		goto gE
	}
	wx = 0
	*(*uint8)(unsafe.Add(a, uint32(eP)+8)) = uint8(wx)
	*(*int64)(unsafe.Add(a, uint32(eP))) = 4294967297
	wy = 1
	cQ = base.B2i32(uint32(aS) < 2) | base.B2i32(base.I32_wrap_i64(a2) == wy)
	if cQ != wy {
		goto gF
	}
	aW = b + 384
	UH = m.G0
	fS = UH - 16
	m.G0 = fS
	iG = Fn1864(m, 780)
	a = m.M
	if iG == 0 {
		goto gG
	}
	wz = 0
	*(*int32)(unsafe.Add(a, uint32(iG)+776)) = wz
	*(*int64)(unsafe.Add(a, uint32(iG))) = 4294967297
	nm = Fn1864(m, 8)
	a = m.M
	if nm == wz {
		goto gH
	}
	*(*int64)(unsafe.Add(a, uint32(nm))) = 4294967297
	iH = Fn1864(m, 780)
	a = m.M
	if iH == 0 {
		goto gI
	}
	wA = 0
	*(*int32)(unsafe.Add(a, uint32(iH)+776)) = wA
	*(*int64)(unsafe.Add(a, uint32(iH))) = 4294967297
	nn = Fn1864(m, 8)
	a = m.M
	if nn == wA {
		goto gJ
	}
	*(*int64)(unsafe.Add(a, uint32(nn))) = 4294967297
	UI = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if UI != 1 {
		goto gK
	}
	UJ = 0
	ah7 = *(*int64)(unsafe.Add(a, _consts[22]))
	ah8 = *(*int64)(unsafe.Add(a, _consts[23]))
	Lr = ah7
	rX = ah8
gL:
	*(*int64)(unsafe.Add(a, uint32(aW)+72)) = 4
	*(*int64)(unsafe.Add(a, uint32(aW)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+60)) = nn
	*(*int32)(unsafe.Add(a, uint32(aW)+56)) = iH
	no = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+52)) = no
	*(*int32)(unsafe.Add(a, uint32(aW)+48)) = nm
	*(*int32)(unsafe.Add(a, uint32(aW)+44)) = iG
	*(*uint8)(unsafe.Add(a, uint32(aW)+80)) = uint8(no)
	*(*uint8)(unsafe.Add(a, uint32(aW)+32)) = uint8(no)
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = Lr
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = rX
	*(*int64)(unsafe.Add(a, _consts[23])) = rX + 1
	aia = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(aW))) = aia
	aib = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = aib
	m.G0 = fS + 16
	base.MemoryCopy(m, b+860, b+384, int32(88))
	cR = Fn1865(m, 104)
	a = m.M
	if cR == 0 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cR))) = 4294967297
	base.MemoryCopy(m, cR+12, b+856, int32(92))
	if a2 != 1 {
		goto gN
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1108)) = uint8(aD)
	Ls = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Ls
	*(*int64)(unsafe.Add(a, uint32(b)+1084)) = Ls
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1220)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 6738671342737314685
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = base.I64_extend_i32_u(b5)<<32 | base.I64_extend_i32_u(aB)
	UM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = UM
	aic = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aic
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = eP
	eQ = b + 1332
gO:
	*(*uint8)(unsafe.Add(a, uint32(cR)+96)) = uint8(aU)
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = np
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = np
	Fn1129(m, b+384, b+800)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	UV = *(*int32)(unsafe.Add(a, uint32(wK)))
	wL = UV + 1
	*(*int32)(unsafe.Add(a, uint32(wK))) = wL
	if wL == np {
		goto A
	}
	UW = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	eR = Fn1865(m, 28)
	a = m.M
	if eR == 0 {
		goto gP
	}
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = nq
	*(*int64)(unsafe.Add(a, uint32(eR))) = 4294967297
	fE = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(eR)+12)) = fE
	fF = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(eR)+20)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = UW
	aik = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aik
	ail = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ail
	aim = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aim
	UX = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = UX
	*(*int64)(unsafe.Add(a, uint32(b)+900)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+908)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+884)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+924)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+916)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+932)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+940)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fF
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1108)))
	wN = b + 856
	nr = b + 720
	Fn694(m, b+112, wN, nr)
	a = m.M
	ain = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ain
	Fn694(m, b+104, wN, b+760)
	a = m.M
	aio = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+1260)) = aio
	cp = b + 584
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+116))
	if ns != 0 {
		goto gQ
	}
	nu = 1
	nv = nq
a3:
	U3 = 13
	*(*uint8)(unsafe.Add(a, uint32(cp)+4)) = uint8(U3)
	U4 = 1
	*(*uint8)(unsafe.Add(a, uint32(cp)+1)) = uint8(U4)
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(nu)
	Lx = 0
	*(*int64)(unsafe.Add(a, uint32(cp)+32)) = Lx
	wY = 2
	*(*int32)(unsafe.Add(a, uint32(cp)+24)) = wY
	*(*int32)(unsafe.Add(a, uint32(cp)+20)) = nv
	*(*int32)(unsafe.Add(a, uint32(cp)+16)) = wY
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = Lx
	U5 = 0
	U6 = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(cp)+5)) = uint16(U6)
	U7 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(cp)+7)) = uint8(U7)
	Fn694(m, b+96, b+856, b+584)
	a = m.M
	aip = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aip
	cq = *(*int32)(unsafe.Add(a, uint32(b)+836))
	if cq != 0 {
		goto gR
	}
	cz = 4
gS:
	w2 = 1
	if aU&w2 == 0 {
		goto gT
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+896))
	U9 = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	if U9 != 0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(fU)+8)) = -1
	w3 = b + 968
	Va = m.G0
	aY = Va - 32
	m.G0 = aY
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+12))
	if w4 == 0 {
		goto gV
	}
	nz = *(*int32)(unsafe.Add(a, uint32(w3)))
	air = *(*int64)(unsafe.Add(a, uint32(nz)))
	nA = nz
	w5 = w4
	nB = nz + 8
	rZ = (air ^ -1) & -9187201950435737472
gW:
	if rZ != 0 {
		iK = nA
		w9 = nB
		lW = rZ
		goto gX
	}
	w6 = nA
	nC = nB
gY:
	w7 = nC + 8
	w8 = w6 + -96
	ais = *(*int64)(unsafe.Add(a, uint32(nC)))
	Ly = -9187201950435737472
	Lz = ais & Ly
	if Lz == Ly {
		w6 = w8
		nC = w7
		goto gY
	}
	iK = w8
	w9 = w7
	lW = Lz ^ -9187201950435737472
gX:
	xa = 0
	Fn276(m, aY+20, iK+(xa-int32(uint32(base.I32_wrap_i64(base.I64_ctz(lW)))>>3))*12+-12)
	a = m.M
	Vb = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = Vb
	ait = *(*int64)(unsafe.Add(a, uint32(aY)+20))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = ait
	Fn734(m, aY, fU+16, aY+8, xa, iK)
	a = m.M
	Vc = *(*int32)(unsafe.Add(a, uint32(aY)))
	switch Vc {
	case 0, 2:
		goto ah
	default:
	}
	xb = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if xb&7 != 0 {
		goto ah
	}
	nD = xb + -8
	Vd = *(*int32)(unsafe.Add(a, uint32(nD)))
	xc = Vd + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = xc
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = nD
	if xc != 0 {
		goto ah
	}
	Fn244(m, aY+20)
	a = m.M
ah:
	xd = w5 + -1
	if xd != 0 {
		nA = iK
		w5 = xd
		nB = w9
		rZ = (lW + -1) & lW
		goto gW
	}
gV:
	m.G0 = aY + 32
	Ve = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	*(*int32)(unsafe.Add(a, uint32(fU)+8)) = Ve + 1
gT:
	h = *(*int32)(unsafe.Add(a, uint32(b)+848))
	if h != 0 {
		goto gZ
	}
	CO = 4
	eW = CO
	cJ = w2
	ei = CO
g0:
	eX = av + 1
	pH = eX * 24
	if uint32(eX) <= 89478485 {
		goto g1
	}
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	Uo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1065)))
	if Uo != 1 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = 22
	wj = b + 856
	Up = *(*int32)(unsafe.Add(a, uint32(b)+364))
	Uq = *(*int32)(unsafe.Add(a, uint32(b)+368))
	eO = Fn1864(m, 20)
	a = m.M
	if eO != 0 {
		goto g2
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	ni = eO
	goto gr
g2:
	*(*int32)(unsafe.Add(a, uint32(eO)+16)) = Uq
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = Up
	Ur = *(*int32)(unsafe.Add(a, uint32(wj)+8))
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = Ur
	ah3 = *(*int64)(unsafe.Add(a, uint32(wj)))
	*(*int64)(unsafe.Add(a, uint32(eO))) = ah3
	goto g3
ai:
	acH = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if acH == 3 {
		goto a4
	}
	acI = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	switch acI {
	default:
	case 2:
		goto g4
	case 3:
		goto a4
	}
	acJ = 0
	acK = 2
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(acK)
	IZ = Fn1864(m, 1024)
	a = m.M
	if IZ == acJ {
		goto g5
	}
	lA = 0
	acL = 3
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(acL)
	*(*int32)(unsafe.Add(a, _consts[29])) = IZ
	*(*int64)(unsafe.Add(a, _consts[30])) = 4398046511104
	*(*int64)(unsafe.Add(a, _consts[31])) = 0
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(lA)
	*(*int32)(unsafe.Add(a, _consts[33])) = lA
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(lA)
	*(*int32)(unsafe.Add(a, _consts[35])) = lA
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+1320)) = 1136520
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = c + 1320
	acM = m.G0
	fd = acM - 16
	m.G0 = fd
	acN = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bs = *(*int32)(unsafe.Add(a, uint32(acN)))
	L6 = *(*int64)(unsafe.Add(a, _consts[36]))
	if L6 != 0 {
		r6 = L6
		goto g6
	}
	ajB = *(*int64)(unsafe.Add(a, _consts[37]))
	ht = ajB
g7:
	if ht == -1 {
		goto g8
	}
	acO = 0
	r5 = ht + 1
	l1 = *(*int64)(unsafe.Add(a, _consts[37]))
	acP = base.B2i32(l1 == ht)
	if l1 == ht {
		goto g9
	}
	L7 = l1
ha:
	*(*int64)(unsafe.Add(a, _consts[37])) = L7
	if acP == 0 {
		ht = l1
		goto g7
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = r5
	r6 = r5
g6:
	ajC = *(*int64)(unsafe.Add(a, uint32(bs)))
	if r6 == ajC {
		goto hb
	}
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+12)))
	acQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+12)) = uint8(acQ)
	*(*uint8)(unsafe.Add(a, uint32(fd)+15)) = uint8(I0)
	if I0 != 0 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bs))) = r6
hd:
	*(*int32)(unsafe.Add(a, uint32(fd)+8)) = bs
	Fn1703(m, c+384, fd+8, 1105100, 1)
	a = m.M
	acR = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	I2 = acR + -1
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = I2
	if I2 != 0 {
		goto he
	}
	acS = 0
	*(*uint8)(unsafe.Add(a, uint32(bs)+12)) = uint8(acS)
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
he:
	m.G0 = fd + 16
	acT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if acT == 255 {
		goto hf
	}
	ajD = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = ajD
	ajE = *(*int64)(unsafe.Add(a, uint32(c+856)))
	g6 = Fn1864(m, 20)
	a = m.M
	if g6 != 0 {
		goto hg
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if cU == 0 {
		goto hh
	}
	if og != 0 {
		Fn1868(m, ga)
		a = m.M
	}
hh:
	A5 = 0
	if pk&base.B2i32(i5 != A5) != A5 {
		Fn1868(m, i4)
		a = m.M
	}
	if yJ != 0 {
		Fn1868(m, yI)
		a = m.M
	}
	Yj = base.B2i32(ee == -1)
	if ee == -1 {
		goto hi
	}
	if jH&255 == 2 {
		goto hj
	}
hi:
	*(*uint8)(unsafe.Add(a, uint32(e)+264)) = uint8(jH)
	Yk = *(*int32)(unsafe.Add(a, uint32(e)+1268))
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = Yk
	ai9 = *(*int64)(unsafe.Add(a, uint32(e)+1260))
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = ai9
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = jE
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = jG
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = jF
	*(*uint8)(unsafe.Add(a, uint32(e)+184)) = uint8(yL)
	aja = *(*int64)(unsafe.Add(a, uint32(e)+1272))
	*(*int64)(unsafe.Add(a, uint32(e)+185)) = aja
	ajb = *(*int64)(unsafe.Add(a, uint32(e)+1279))
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = ajb
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = ji
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = A6
	LQ = 17179869184
	*(*int64)(unsafe.Add(a, uint32(e)+236)) = LQ
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = gg
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = gh
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = gi
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = A6
	*(*int64)(unsafe.Add(a, uint32(e)+248)) = LQ
	if ee == -1 {
		goto ak
	}
	if gm == 0 {
		goto hk
	}
	I = gn
	A7 = gm
hl:
	Yl = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if Yl < 1 {
		goto hm
	}
	Ym = *(*int32)(unsafe.Add(a, uint32(I)+20))
	Fn1867(m, Ym)
	a = m.M
hm:
	Yn = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if Yn < 1 {
		goto hn
	}
	Yo = *(*int32)(unsafe.Add(a, uint32(I)+32))
	Fn1867(m, Yo)
	a = m.M
hn:
	Yp = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if Yp < 1 {
		goto ho
	}
	Yq = *(*int32)(unsafe.Add(a, uint32(I)+44))
	Fn1867(m, Yq)
	a = m.M
ho:
	Yr = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if Yr < 1 {
		goto hp
	}
	Ys = *(*int32)(unsafe.Add(a, uint32(I)+56))
	Fn1867(m, Ys)
	a = m.M
hp:
	Fn1074(m, I+64)
	a = m.M
	Fn1074(m, I+76)
	a = m.M
	A8 = *(*int32)(unsafe.Add(a, uint32(I)+108))
	A9 = *(*int32)(unsafe.Add(a, uint32(I)+112))
	if A9 == 0 {
		goto hq
	}
	Ba = A9
	jK = A8
hr:
	Yt = *(*int32)(unsafe.Add(a, uint32(jK)))
	if Yt == 0 {
		goto hs
	}
	Yu = *(*int32)(unsafe.Add(a, uint32(jK+4)))
	Fn1867(m, Yu)
	a = m.M
hs:
	Bb = Ba + -1
	if Bb != 0 {
		Ba = Bb
		jK = jK + 12
		goto hr
	}
hq:
	Yv = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if Yv == 0 {
		goto ht
	}
	Fn1867(m, A8)
	a = m.M
ht:
	Bc = *(*int32)(unsafe.Add(a, uint32(I)+120))
	Bd = *(*int32)(unsafe.Add(a, uint32(I)+124))
	if Bd == 0 {
		goto hu
	}
	Be = Bd
	jL = Bc
hv:
	Yw = *(*int32)(unsafe.Add(a, uint32(jL)))
	if Yw == 0 {
		goto hw
	}
	Yx = *(*int32)(unsafe.Add(a, uint32(jL+4)))
	Fn1867(m, Yx)
	a = m.M
hw:
	Bf = Be + -1
	if Bf != 0 {
		Be = Bf
		jL = jL + 12
		goto hv
	}
hu:
	Yy = *(*int32)(unsafe.Add(a, uint32(I)+116))
	if Yy == 0 {
		goto hx
	}
	Fn1867(m, Bc)
	a = m.M
hx:
	Bg = *(*int32)(unsafe.Add(a, uint32(I)+132))
	Bh = *(*int32)(unsafe.Add(a, uint32(I)+136))
	if Bh == 0 {
		goto hy
	}
	Bi = Bh
	jM = Bg + 32
hz:
	Fn1074(m, jM+-16)
	a = m.M
	Fn1064(m, jM)
	a = m.M
	Bj = Bi + -1
	if Bj != 0 {
		Bi = Bj
		jM = jM + 48
		goto hz
	}
hy:
	Yz = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if Yz == 0 {
		goto hA
	}
	Fn1867(m, Bg)
	a = m.M
hA:
	Bk = A7 + -1
	if Bk != 0 {
		I = I + 160
		A7 = Bk
		goto hl
	}
hk:
	if ee != 0 {
		Fn1868(m, gn)
		a = m.M
	}
	if jI != 0 {
		BC = jJ
		goto a5
	}
ak:
	BD = *(*int32)(unsafe.Add(a, uint32(e)+1232))
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	*(*int32)(unsafe.Add(a, uint32(BD))) = BE + -1
	if BE != 1 {
		goto al
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(e+1232)))
	if jQ == -1 {
		goto al
	}
	BF = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	*(*int32)(unsafe.Add(a, uint32(jQ)+4)) = BF + -1
	if BF != 1 {
		goto al
	}
	Fn1867(m, jQ)
	a = m.M
al:
	BG = *(*int32)(unsafe.Add(a, uint32(e)+1236))
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = BH + -1
	if BH != 1 {
		goto am
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e+1236)))
	pm = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	if pm == 0 {
		goto a6
	}
	BI = 0
	*(*uint8)(unsafe.Add(a, uint32(pm))) = uint8(BI)
	YR = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	if YR == BI {
		goto a6
	}
	Fn1867(m, pm)
	a = m.M
a6:
	YS = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+32)))
	if YS == 2 {
		goto hB
	}
	if ef == -1 {
		goto am
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = BJ + -1
	if BJ != 1 {
		goto am
	}
	Fn1867(m, ef)
	a = m.M
am:
	BK = *(*int32)(unsafe.Add(a, uint32(e)+1240))
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BL + -1
	if BL != 1 {
		goto hC
	}
	Fn370(m, e+1240)
	a = m.M
hC:
	BM = *(*int32)(unsafe.Add(a, uint32(w)+196))
	*(*int32)(unsafe.Add(a, uint32(w)+196)) = BM + -1
	if BM != 1 {
		goto a7
	}
	BN = *(*int32)(unsafe.Add(a, uint32(w)+64))
	BO = 1
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = BN | BO
	if BN&BO != 0 {
		goto hD
	}
	BP = *(*int32)(unsafe.Add(a, uint32(w)+64))
	BQ = 62
	if BP&BQ != BQ {
		BV = 0
		BW = BP
		goto hE
	}
	pn = 0
hF:
	if uint32(pn) < 7 {
		goto a8
	}
	BR = Fn1792(m)
	a = m.M
	if BR != 0 {
		goto hG
	}
a8:
	BS = pn + 1
	BT = *(*int32)(unsafe.Add(a, uint32(w)+64))
	BU = 62
	if BT&BU == BU {
		pn = BS
		goto hF
	}
	BV = BS
	BW = BT
hE:
	po = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	pp = *(*int32)(unsafe.Add(a, uint32(w)))
	BX = 1
	jR = int32(uint32(pp) >> (uint(BX) % 32))
	jS = int32(uint32(BW) >> (uint(BX) % 32))
	YT = base.B2i32(jR == jS)
	if jR == jS {
		jT = po
		goto a9
	}
	if po != 0 {
		jT = po
		goto a9
	}
	pq = BV
hH:
	if uint32(pq) < 7 {
		goto ba
	}
	BY = Fn1792(m)
	a = m.M
	if BY != 0 {
		goto hI
	}
ba:
	BZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	B0 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = B0
	if BZ == B0 {
		pq = pq + 1
		goto hH
	}
	jT = BZ
a9:
	if jR == jS {
		pw = jT
		Cd = pp
		goto hJ
	}
	eg = jT
	B1 = jR
	B2 = pp
hK:
	B3 = 31
	B4 = B1 & B3
	if B4 != B3 {
		goto hL
	}
	YU = *(*int32)(unsafe.Add(a, uint32(eg)+2976))
	if YU != 0 {
		goto hM
	}
	pr = 0
hN:
	if uint32(pr) < 7 {
		goto bb
	}
	B5 = Fn1792(m)
	a = m.M
	if B5 != 0 {
		goto hO
	}
bb:
	YV = *(*int32)(unsafe.Add(a, uint32(eg)+2976))
	if YV == 0 {
		pr = pr + 1
		goto hN
	}
hM:
	YW = *(*int32)(unsafe.Add(a, uint32(eg)+2976))
	Fn1868(m, eg)
	a = m.M
	pu = YW
hP:
	pv = B2 + 2
	Cc = int32(uint32(pv) >> 1)
	if Cc != jS {
		eg = pu
		B1 = Cc
		B2 = pv
		goto hK
	}
	pw = pu
	Cd = pv
hJ:
	if pw != 0 {
		Fn1868(m, pw)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Cd & -2
hD:
	Y6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+200)))
	Y7 = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+200)) = uint8(Y7)
	if Y6 == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e)+856)) = w
	gp = *(*int32)(unsafe.Add(a, uint32(e+856)))
	Ce = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	Y8 = *(*int32)(unsafe.Add(a, uint32(gp)))
	Cf = -2
	Cg = Y8 & Cf
	Y9 = *(*int32)(unsafe.Add(a, uint32(gp)+64))
	Ch = Y9 & Cf
	if Cg == Ch {
		pz = Ce
		goto hQ
	}
	px = Cg
	gq = Ce
hR:
	Ci = 31
	Cj = int32(uint32(px)>>1) & Ci
	if Cj != Ci {
		goto hS
	}
	Za = *(*int32)(unsafe.Add(a, uint32(gq)+2976))
	Fn1867(m, gq)
	a = m.M
	py = Za
hT:
	Ck = px + 2
	if Ch != Ck {
		px = Ck
		gq = py
		goto hR
	}
	pz = py
hQ:
	if pz == 0 {
		goto hU
	}
	Fn1867(m, pz)
	a = m.M
hU:
	Fn1084(m, gp+132)
	a = m.M
	Fn1867(m, gp)
	a = m.M
a7:
	Fn1088(m, 1, w)
	a = m.M
	Cl = *(*int32)(unsafe.Add(a, uint32(e)+1224))
	Cm = *(*int32)(unsafe.Add(a, uint32(e)+1228))
	if Cm == 0 {
		goto hV
	}
	gr = Cl
	Cn = Cm
hW:
	Co = *(*int32)(unsafe.Add(a, uint32(gr)))
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Co))) = Cp + -1
	if Cp != 1 {
		goto an
	}
	eh = *(*int32)(unsafe.Add(a, uint32(gr)))
	pA = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	if pA == 0 {
		goto bc
	}
	Cq = 0
	*(*uint8)(unsafe.Add(a, uint32(pA))) = uint8(Cq)
	Zb = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	if Zb == Cq {
		goto bc
	}
	Fn1867(m, pA)
	a = m.M
bc:
	Zc = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+32)))
	if Zc == 2 {
		goto hX
	}
	if eh == -1 {
		goto an
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = Cr + -1
	if Cr != 1 {
		goto an
	}
	Fn1867(m, eh)
	a = m.M
an:
	Cs = gr + 4
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	*(*int32)(unsafe.Add(a, uint32(Ct))) = Cu + -1
	if Cu != 1 {
		goto hY
	}
	Fn370(m, Cs)
	a = m.M
hY:
	Cv = Cn + -1
	if Cv != 0 {
		gr = gr + 12
		Cn = Cv
		goto hW
	}
hV:
	Zd = *(*int32)(unsafe.Add(a, uint32(e)+1220))
	if Zd != 0 {
		Fn1868(m, Cl)
		a = m.M
	}
	Ze = *(*int32)(unsafe.Add(a, uint32(e)+1200))
	if Ze != 0 {
		Zf = *(*int32)(unsafe.Add(a, uint32(e)+1204))
		Fn1868(m, Zf)
		a = m.M
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(e)+1212))
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cx + -1
	if Cx != 1 {
		goto ao
	}
	jU = *(*int32)(unsafe.Add(a, uint32(V4)))
	if jU == -1 {
		goto ao
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	*(*int32)(unsafe.Add(a, uint32(jU)+4)) = Cy + -1
	if Cy != 1 {
		goto ao
	}
	Fn1867(m, jU)
	a = m.M
ao:
	bo = e + 1064
	Fn1077(m, bo)
	a = m.M
	Fn1077(m, e+1104)
	a = m.M
	Cz = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	CA = *(*int32)(unsafe.Add(a, uint32(bo)+116))
	if CA == 0 {
		goto hZ
	}
	CB = CA
	pB = Cz
h0:
	Fn1077(m, pB)
	a = m.M
	CC = CB + -1
	if CC != 0 {
		CB = CC
		pB = pB + 40
		goto h0
	}
hZ:
	Zg = *(*int32)(unsafe.Add(a, uint32(bo)+108))
	if Zg == 0 {
		goto h1
	}
	Fn1867(m, Cz)
	a = m.M
h1:
	CD = *(*int32)(unsafe.Add(a, uint32(bo)+124))
	CE = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if CE == 0 {
		goto h2
	}
	CF = CE
	pC = CD
h3:
	Fn1077(m, pC)
	a = m.M
	CG = CF + -1
	if CG != 0 {
		CF = CG
		pC = pC + 40
		goto h3
	}
h2:
	Zh = *(*int32)(unsafe.Add(a, uint32(bo)+120))
	if Zh == 0 {
		goto h4
	}
	Fn1867(m, CD)
	a = m.M
h4:
	CH = *(*int32)(unsafe.Add(a, uint32(bo)+96))
	if CH == 0 {
		goto h5
	}
	Zi = *(*int32)(unsafe.Add(a, uint32(bo)+92))
	Fn1867(m, Zi+(CH^-1)<<2&-8)
	a = m.M
h5:
	CI = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	CJ = *(*int32)(unsafe.Add(a, uint32(bo)+88))
	if CJ == 0 {
		goto h6
	}
	CK = CJ
	pD = CI
h7:
	Fn1066(m, pD)
	a = m.M
	CL = CK + -1
	if CL != 0 {
		CK = CL
		pD = pD + 136
		goto h7
	}
h6:
	Zj = *(*int32)(unsafe.Add(a, uint32(bo)+80))
	if Zj == 0 {
		goto h8
	}
	Fn1867(m, CI)
	a = m.M
h8:
	CM = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = CM + -1
	if CM != 1 {
		c = e
		lz = yx
		goto ai
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if Zk == 0 {
		goto h9
	}
	Zl = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	Fn1867(m, Zl)
	a = m.M
h9:
	if cT == -1 {
		goto bd
	}
	CN = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = CN + -1
	if CN != 1 {
		goto bd
	}
	Fn1867(m, cT)
	a = m.M
bd:
	c = e
	lz = yx
	goto ai
be:
	if gb == 0 {
		goto ia
	}
	pj = gc
	A3 = gb
ib:
	ed = *(*int32)(unsafe.Add(a, uint32(pj)))
	Yd = *(*int32)(unsafe.Add(a, uint32(ed)))
	if Yd != 0 {
		Ye = *(*int32)(unsafe.Add(a, uint32(ed)+4))
		Fn1868(m, Ye)
		a = m.M
	}
	Yf = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	if Yf != 0 {
		Yg = *(*int32)(unsafe.Add(a, uint32(ed)+16))
		Fn1868(m, Yg)
		a = m.M
	}
	Yh = *(*int32)(unsafe.Add(a, uint32(ed)+24))
	if Yh != 0 {
		Yi = *(*int32)(unsafe.Add(a, uint32(ed)+28))
		Fn1868(m, Yi)
		a = m.M
	}
	Fn1868(m, ed)
	a = m.M
	A4 = A3 + -1
	if A4 != 0 {
		pj = pj + 4
		A3 = A4
		goto ib
	}
ia:
	if i8 == 0 {
		pk = o8
		jE = o9
		gm = pa
		jF = pb
		jG = pc
		ee = pd
		jH = pe
		gn = pf
		jI = pg
		jJ = ph
		pl = pi
		goto aj
	}
	Fn1868(m, gc)
	a = m.M
	pk = o8
	jE = o9
	gm = pa
	jF = pb
	jG = pc
	ee = pd
	jH = pe
	gn = pf
	jI = pg
	jJ = ph
	pl = pi
	goto aj
gD:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gE:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	Fn1632(m, 104, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
ic:
	Yc = m.G0
	jD = Yc - 16
	m.G0 = jD
	*(*int64)(unsafe.Add(a, uint32(jD))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(jD+15)
	Fn92(m, 1050220, jD, 1100800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gP:
	Fn1632(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
id:
	Fn34(m, 4, wZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	Yb = m.G0
	jC = Yb - 16
	m.G0 = jC
	*(*int64)(unsafe.Add(a, uint32(jC))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(jC+15)
	Fn92(m, 1050220, jC, 1094844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	base.MemoryCopy(m, b+1064, b+720, int32(136))
	Vf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = Vf
	aiu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aiu
	*(*int32)(unsafe.Add(a, uint32(b)+1212)) = eP
	if uint32(aS) < uint32(E) {
		goto ie
	}
	b6 = E
ig:
	nE = b6 * 12
	if 178956970 < uint32(b6) {
		nF = wx
		goto bf
	}
	if nE != 0 {
		goto ih
	}
	xf = 0
	nG = 4
ii:
	xg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1228)) = xg
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = nG
	*(*int32)(unsafe.Add(a, uint32(b)+1220)) = xf
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = xg
	if 1 < uint32(base.I32_popcnt(int32(16))) {
		xi = 28
		goto bg
	}
	xh = Fn1873(m, 64, 256)
	a = m.M
	if xh != 0 {
		goto ij
	}
	xj = 48
ik:
	if xj != 0 {
		goto bh
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aF == 0 {
		goto bh
	}
	nH = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+200)) = uint8(nH)
	*(*int64)(unsafe.Add(a, uint32(aF)+192)) = 4294967297
	Vg = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+156)) = uint8(Vg)
	*(*int64)(unsafe.Add(a, uint32(aF)+148)) = 4
	r0 = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+140)) = r0
	*(*int64)(unsafe.Add(a, uint32(aF)+132)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(aF)+128)) = uint8(nH)
	*(*int64)(unsafe.Add(a, uint32(aF)+64)) = r0
	*(*int64)(unsafe.Add(a, uint32(aF))) = r0
	Fn914(m, b+1232, E)
	a = m.M
	if E == nH {
		yu = co
		goto bi
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+1180))
	nI = fV * 40
	fW = b + 424
	xk = b + 1104
	Vh = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	xl = nG
	fX = 0
il:
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = fX
	Fn1393(m, b+336, b+1064)
	a = m.M
	Fn1393(m, b+584, xk)
	a = m.M
	if fV == 0 {
		nJ = 8
		goto bj
	}
	iL = Fn1865(m, nI)
	a = m.M
	if iL == 0 {
		goto im
	}
	fY = 0
	xm = fV
in:
	if nI == fY {
		nJ = iL
		goto bj
	}
	Fn1393(m, b+856, Vh+fY)
	a = m.M
	fZ = iL + fY
	aiv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(fZ)+32)) = aiv
	aiw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(fZ)+24)) = aiw
	aix = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(fZ)+16)) = aix
	aiy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(fZ)+8)) = aiy
	aiz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(fZ))) = aiz
	xn = xm + -1
	if xn != 0 {
		fY = fY + 40
		xm = xn
		goto in
	}
	nJ = iL
bj:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if f0 != 0 {
		goto io
	}
	nL = 8
bk:
	Fn1129(m, b+464, b+1144)
	a = m.M
	aiF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(fW))) = aiF
	aiG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = aiG
	aiH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(fW)+16)) = aiH
	aiI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(fW)+24)) = aiI
	aiJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(fW)+32)) = aiJ
	aiK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aiK
	aiL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aiL
	aiM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aiM
	aiN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aiN
	aiO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aiO
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = nL
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nJ
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fV
	nM = base.I32_div_u_s(E, b6)
	Vj = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if Vj != 0 {
		goto ip
	}
	Vk = base.I32_rem_u_s(av, b6)
	Vl = base.I32_div_u_s(av, b6)
	xq = E - nM*b6 + nM
	xr = Vk + Vl
iq:
	xs = *(*int32)(unsafe.Add(a, uint32(b)+1232))
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xs))) = xt + 1
	if xt < 0 {
		goto A
	}
	xu = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = xu + 1
	if xu < 0 {
		goto A
	}
	Vn = *(*int32)(unsafe.Add(a, uint32(b)+1232))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if iN != 0 {
		goto ir
	}
	nN = 4
bl:
	nO = *(*int32)(unsafe.Add(a, uint32(b)+1212))
	xv = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = xv + 1
	if xv < 0 {
		goto A
	}
	xw = *(*int32)(unsafe.Add(a, uint32(aF)+192))
	*(*int32)(unsafe.Add(a, uint32(aF)+192)) = xw + 1
	if xw <= -1 {
		goto is
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_extend_i32_u(int32(1))<<32 | base.I64_extend_i32_u(b+1272)
	xx = b + 1248
	xy = 1048618
	nP = b + 584
	Vp = m.G0
	cA = Vp - 16
	m.G0 = cA
	if nP&1 == 0 {
		goto it
	}
	eS = int32(uint32(nP) >> 1)
bm:
	if eS != 0 {
		goto iu
	}
iv:
	xK = 0
	xL = 1
iw:
	xM = 0
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = xM
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = xL
	*(*int32)(unsafe.Add(a, uint32(cA))) = xK
	Vq = Fn91(m, cA, 1063220, xy, nP)
	a = m.M
	if Vq == xM {
		goto ix
	}
	Fn131(m, 1063260, 86, cA+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	Fn34(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	Fn34(m, 4, 780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	Fn34(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gG:
	Fn34(m, 4, 780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	Fn1685(m, fS)
	a = m.M
	UK = 0
	UL = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(UL)
	Lq = *(*int64)(unsafe.Add(a, uint32(fS)+8))
	*(*int64)(unsafe.Add(a, _consts[22])) = Lq
	ah9 = *(*int64)(unsafe.Add(a, uint32(fS)))
	Lr = Lq
	rX = ah9
	goto gL
gN:
	wB = b + 856
	UN = m.G0
	iI = UN - 16
	m.G0 = iI
	UO = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if UO == 1 {
		wE = 1136436
		goto iy
	}
	wC = 0
	wD = Fn1496(m, 1136436, wC)
	a = m.M
	if wD == wC {
		goto iz
	}
	wE = wD
iy:
	F = *(*int32)(unsafe.Add(a, uint32(wE)))
	UP = *(*int32)(unsafe.Add(a, uint32(F)))
	wF = UP + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = wF
	if wF != 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
iB:
	*(*uint8)(unsafe.Add(a, uint32(b)+1108)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(b)+1100)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+1092)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1084)) = 17179869184
	aih = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aih
	aii = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aii
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1220)) = 0
	UT = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = UT
	aij = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aij
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = eP
	UU = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if UU != 0 {
		goto ic
	}
	eQ = b + 1332
	goto gO
iA:
	*(*int32)(unsafe.Add(a, uint32(iI)+12)) = F
	fT = F + 8
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+264))
	if uint32(iJ) < 63 {
		goto iC
	}
	if iJ != 63 {
		goto iD
	}
	wG = F + 272
	aid = int64(*(*uint32)(unsafe.Add(a, uint32(F)+260)))
	Lt = *(*int64)(unsafe.Add(a, uint32(F)+328))
	if Lt < 1 {
		goto bn
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(F)+336))
	if UQ < 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(F)+328)) = Lt + -256
	Fn635(m, wG, fT)
	a = m.M
iE:
	*(*int32)(unsafe.Add(a, uint32(F)+264)) = 1
	aie = int64(*(*uint32)(unsafe.Add(a, uint32(F)+8)))
	rY = aie<<32 | aid
bo:
	*(*int64)(unsafe.Add(a, uint32(wB)+8)) = 6738671342737314685
	*(*int64)(unsafe.Add(a, uint32(wB))) = rY
	US = *(*int32)(unsafe.Add(a, uint32(F)))
	wJ = US + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = wJ
	if wJ != 0 {
		goto iF
	}
	Fn1497(m, iI+12)
	a = m.M
iF:
	m.G0 = iI + 16
	goto iB
iz:
	Fn1657(m, 1108260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iC:
	wI = 2
	*(*int32)(unsafe.Add(a, uint32(F)+264)) = iJ + wI
	aig = *(*int64)(unsafe.Add(a, uint32(fT+iJ<<(uint(wI)%32))))
	rY = aig
	goto bo
iD:
	wH = F + 272
	Lu = *(*int64)(unsafe.Add(a, uint32(F)+328))
	if Lu < 1 {
		goto bp
	}
	UR = *(*int32)(unsafe.Add(a, uint32(F)+336))
	if UR < 0 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(F)+328)) = Lu + -256
	Fn635(m, wH, fT)
	a = m.M
iG:
	*(*int32)(unsafe.Add(a, uint32(F)+264)) = 2
	aif = *(*int64)(unsafe.Add(a, uint32(F)+8))
	rY = aif
	goto bo
bn:
	Fn1500(m, wG, fT, 0)
	a = m.M
	goto iE
bp:
	Fn1500(m, wH, fT, 0)
	a = m.M
	goto iG
bq:
	Fn34(m, 8, 80)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	wO = *(*int32)(unsafe.Add(a, uint32(nr)+112))
	bm = Fn1864(m, 80)
	a = m.M
	if bm == 0 {
		goto bq
	}
	Fn279(m, bm+40, wO)
	a = m.M
	UY = 13
	*(*uint8)(unsafe.Add(a, uint32(bm)+4)) = uint8(UY)
	UZ = 257
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(UZ)
	Lv = 0
	*(*int64)(unsafe.Add(a, uint32(bm)+32)) = Lv
	wP = 2
	*(*int32)(unsafe.Add(a, uint32(bm)+24)) = wP
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = wP
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = Lv
	U0 = 0
	wQ = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(bm)+5)) = uint16(wQ)
	wR = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(bm)+7)) = uint8(wR)
	wS = 4
	if ns == 1 {
		nu = wS
		nv = bm
		goto a3
	}
	wT = ns + -1
	wU = bm
	nt = wO + 40
iH:
	aX = Fn1864(m, 80)
	a = m.M
	if aX == 0 {
		goto bq
	}
	wV = 40
	Fn279(m, aX+wV, nt)
	a = m.M
	U1 = 13
	*(*uint8)(unsafe.Add(a, uint32(aX)+4)) = uint8(U1)
	U2 = 260
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(U2)
	Lw = 0
	*(*int64)(unsafe.Add(a, uint32(aX)+32)) = Lw
	wW = 2
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = wW
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = wU
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = wW
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = Lw
	*(*uint16)(unsafe.Add(a, uint32(aX)+5)) = uint16(wQ)
	*(*uint8)(unsafe.Add(a, uint32(aX)+7)) = uint8(wR)
	wX = wT + -1
	if wX != 0 {
		wT = wX
		wU = aX
		nt = nt + wV
		goto iH
	}
	nu = wS
	nv = aX
	goto a3
gR:
	U8 = *(*int32)(unsafe.Add(a, uint32(b)+832))
	wZ = cq << 3
	nw = Fn1865(m, wZ)
	a = m.M
	if nw == 0 {
		goto id
	}
	nx = U8
	ny = nw
	w0 = cq
iI:
	Fn694(m, b+88, b+856, nx)
	a = m.M
	aiq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(ny))) = aiq
	w1 = w0 + -1
	if w1 != 0 {
		nx = nx + 40
		ny = ny + 8
		w0 = w1
		goto iI
	}
	cz = nw
	goto gS
ie:
	b6 = aS
	goto ig
iJ:
	xf = b6
	nG = xe
	goto ii
bf:
	if nF == 0 {
		goto iK
	}
	Fn34(m, nF, nE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ih:
	xe = Fn1865(m, nE)
	a = m.M
	if xe != 0 {
		goto iJ
	}
	nF = 4
	goto bf
iK:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn1632(m, 256, 64)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	xj = xi
	goto ik
ij:
	*(*int32)(unsafe.Add(a, uint32(b+856))) = xh
	xi = 0
	goto bg
im:
	Fn34(m, 8, nI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iL:
	Fn34(m, 8, nK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iM:
	Fn34(m, 4, iO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
is:
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iN:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iO:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iP:
	Fn1632(m, 208, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iQ:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1260)) = 34359738368
	yv = 4
	e = b
	w = aF
	V3 = av
	yw = aD
	cD = d2
	cS = yu
	cT = aE
	cU = d2
	i1 = b6
	eT = yv
	yx = cQ
	V4 = b + 1212
	cV = d2
	cE = yv
	cW = -1
	i2 = d2
	f9 = d2
	n9 = d2
	cX = f
	d3 = f
	d4 = f
	eU = f
br:
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+872)) = 0
	LE = 0
	*(*int64)(unsafe.Add(a, uint32(e)+864)) = LE
	*(*int64)(unsafe.Add(a, uint32(e)+856)) = LE
m:
	V5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	V6 = *(*int32)(unsafe.Add(a, uint32(w)))
	d5 = V6
	i3 = 0
	cF = V5
iR:
	yy = int32(uint32(d5) >> 1)
	yz = 31
	d6 = yy & yz
	if d6 != yz {
		goto iS
	}
	if 7 <= uint32(i3) {
		goto bs
	}
ap:
	Wg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Wh = *(*int32)(unsafe.Add(a, uint32(w)))
	d5 = Wh
	i3 = i3 + 1
	cF = Wg
	goto iR
iT:
	yu = xk
	goto bi
io:
	Vi = *(*int32)(unsafe.Add(a, uint32(b)+1188))
	nK = f0 * 40
	iM = Fn1865(m, nK)
	a = m.M
	if iM == 0 {
		goto iL
	}
	f1 = 0
	xo = f0
iU:
	if nK == f1 {
		nL = iM
		goto bk
	}
	Fn1393(m, b+856, Vi+f1)
	a = m.M
	f2 = iM + f1
	aiA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(f2)+32)) = aiA
	aiB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(f2)+24)) = aiB
	aiC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(f2)+16)) = aiC
	aiD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(f2)+8)) = aiD
	aiE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(f2))) = aiE
	xp = xo + -1
	if xp != 0 {
		f1 = f1 + 40
		xo = xp
		goto iU
	}
	nL = iM
	goto bk
ip:
	Vm = base.I32_div_u_s(av, b6)
	xq = nM
	xr = Vm
	goto iq
ir:
	Vo = *(*int32)(unsafe.Add(a, uint32(b)+1204))
	iO = iN << 2
	iP = Fn1865(m, iO)
	a = m.M
	if iP == 0 {
		goto iM
	}
	if iO == 0 {
		nN = iP
		goto bl
	}
	base.MemoryCopy(m, iP, Vo, iO)
	nN = iP
	goto bl
iV:
	xN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+876)) = uint8(xN)
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = xN
	Vs = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = Vs
	aiQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aiQ
	xO = *(*int32)(unsafe.Add(a, _consts[39]))
	if xO != 0 {
		goto iW
	}
	Fn1666(m, b+336, 1105408, 14)
	a = m.M
	xP = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if xP != -1 {
		goto iX
	}
	iZ = 2097152
bt:
	*(*int32)(unsafe.Add(a, _consts[39])) = iZ + 1
	yg = iZ
iY:
	n4 = fX + 1
	aiR = *(*int64)(unsafe.Add(a, _consts[37]))
	hr = aiR
iZ:
	if hr == -1 {
		goto iN
	}
	VM = 0
	LB = hr + 1
	lX = *(*int64)(unsafe.Add(a, _consts[37]))
	VN = base.B2i32(lX == hr)
	if lX == hr {
		goto i0
	}
	LC = lX
i1:
	*(*int64)(unsafe.Add(a, _consts[37])) = LC
	if VN == 0 {
		hr = lX
		goto iZ
	}
	VO = Fn1641(m, LB, b+864)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = VO
	Fn1688(m, b+1320, b+1304)
	a = m.M
	cC = Fn1865(m, 24)
	a = m.M
	if cC == 0 {
		goto iO
	}
	*(*int64)(unsafe.Add(a, uint32(cC))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cC))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cC
	O = Fn1865(m, 208)
	a = m.M
	if O == 0 {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = nO
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = iN
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = nN
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = iN
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aF
	yh = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = yh
	base.MemoryCopy(m, O+24, b+384, int32(136))
	*(*uint8)(unsafe.Add(a, uint32(O)+181)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(O)+180)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(O)+176)) = xr
	*(*int32)(unsafe.Add(a, uint32(O)+172)) = xq
	*(*int32)(unsafe.Add(a, uint32(O)+168)) = aT
	*(*int32)(unsafe.Add(a, uint32(O)+164)) = aE
	*(*int32)(unsafe.Add(a, uint32(O)+160)) = Vn
	*(*int32)(unsafe.Add(a, uint32(O)+200)) = cC
	aiS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(O)+184)) = aiS
	aiT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(O)+192)) = aiT
	yi = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yj + yh
	if yj < 0 {
		goto A
	}
	VP = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	f8 = Fn1865(m, 12)
	a = m.M
	if f8 == 0 {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(f8)+8)) = 1101252
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f8))) = VP
	Fn1647(m, b+584, yg, f8)
	a = m.M
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+584)))
	if VQ == 255 {
		goto i2
	}
	aiU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	yk = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = yk + -1
	if yk != 1 {
		goto i3
	}
	Fn370(m, b+336)
	a = m.M
i3:
	yl = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = ym + -1
	if ym != 1 {
		goto aq
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b+1304)))
	n5 = *(*int32)(unsafe.Add(a, uint32(d0)+16))
	if n5 == 0 {
		goto bu
	}
	yn = 0
	*(*uint8)(unsafe.Add(a, uint32(n5))) = uint8(yn)
	VR = *(*int32)(unsafe.Add(a, uint32(d0)+20))
	if VR == yn {
		goto bu
	}
	Fn1867(m, n5)
	a = m.M
bu:
	VS = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+32)))
	if VS == 2 {
		goto i4
	}
	if d0 == -1 {
		goto aq
	}
	yo = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = yo + -1
	if yo != 1 {
		goto aq
	}
	Fn1867(m, d0)
	a = m.M
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aiU
	yp = 32
	VT = m.G0
	cs = VT - yp
	m.G0 = cs
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = yp
	*(*int32)(unsafe.Add(a, uint32(cs))) = 1106328
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = 1106312
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = b + 856
	LD = 32
	*(*int64)(unsafe.Add(a, uint32(cs)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(LD)%64) | base.I64_extend_i32_u(cs+8)
	yq = 16
	*(*int64)(unsafe.Add(a, uint32(cs)+16)) = base.I64_extend_i32_u(yq)<<(uint(LD)%64) | base.I64_extend_i32_u(cs)
	Fn92(m, 1050157, cs+yq, 1106360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn27(m, xJ, xI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iu:
	xH = Fn1864(m, eS)
	a = m.M
	if xH != 0 {
		xK = eS
		xL = xH
		goto iw
	}
	xI = eS
	xJ = 1
	goto bv
it:
	xz = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if xz == 0 {
		goto iv
	}
	xA = 0
	dZ = xz
	f3 = xA
	xB = xy
	iQ = xA
i5:
	iR = xB + 1
	if -1 < base.I32_extend8_s(dZ) {
		goto i6
	}
	if dZ&255 != 128 {
		goto i7
	}
	xC = int32(*(*uint16)(unsafe.Add(a, uint32(iR))))
	f4 = f3 + xC
	iS = iR + xC + 2
	iT = iQ
bw:
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	if xF != 0 {
		dZ = xF
		f3 = f4
		xB = iS
		iQ = iT
		goto i5
	}
	if iT&base.B2i32(uint32(f4) < 16) != 0 {
		eS = 0
		goto bm
	}
	xG = 0
	nR = f4 << 1
	if nR < xG {
		xI = nR
		xJ = xG
		goto bv
	}
	eS = nR
	goto bm
i6:
	xE = dZ & 255
	f4 = f3 + xE
	iS = iR + xE
	iT = iQ
	goto bw
i7:
	xD = base.I32_rotr(dZ&3, int32(8))
	nQ = 2
	f4 = f3
	iS = iR + int32(uint32(xD<<5&1073741824|xD<<7)>>29) + int32(uint32(dZ)>>1)&nQ + int32(uint32(dZ)>>(uint(nQ)%32))&nQ
	iT = base.B2i32(f3 == 0) | iQ
	goto bw
ix:
	Vr = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	*(*int32)(unsafe.Add(a, uint32(xx)+8)) = Vr
	aiP = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(xx))) = aiP
	m.G0 = cA + 16
	goto iV
iX:
	f5 = b + 584
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if a0 == 0 {
		goto bx
	}
	xQ = a0 + -7
	if uint32(a0) < uint32(xQ) {
		goto i8
	}
	nS = xQ
i9:
	aG = 0
ja:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+aG))))
	iV = base.I32_extend8_s(iU)
	if iV < 0 {
		goto jb
	}
	if ((aZ+3)&-4-aZ-aG)&3 != 0 {
		goto jc
	}
	if uint32(nS) <= uint32(aG) {
		f6 = aG
		goto by
	}
	iW = aG
jd:
	xR = aZ + iW
	Vt = *(*int32)(unsafe.Add(a, uint32(xR+4)))
	Vu = *(*int32)(unsafe.Add(a, uint32(xR)))
	if (Vt|Vu)&-2139062144 != 0 {
		f6 = iW
		goto by
	}
	nT = iW + 8
	if uint32(nT) < uint32(nS) {
		iW = nT
		goto jd
	}
	f6 = nT
by:
	if uint32(a0) <= uint32(f6) {
		f7 = f6
		goto H
	}
	iY = f6
je:
	VA = int32(*(*int8)(unsafe.Add(a, uint32(aZ+iY))))
	if VA < 0 {
		f7 = iY
		goto H
	}
	xV = iY + 1
	if a0 != xV {
		iY = xV
		goto je
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(f5)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
jf:
	VB = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if VB != 1 {
		goto jg
	}
	x = 2097152
b:
	if xP == 0 {
		iZ = x
		goto bt
	}
	Fn1868(m, aZ)
	a = m.M
	iZ = x
	goto bt
iW:
	yg = xO + -1
	goto iY
i8:
	nS = 0
	goto i9
H:
	if uint32(f7) < uint32(a0) {
		aG = f7
		goto ja
	}
	goto bx
jc:
	f7 = aG + 1
	goto H
jb:
	cc = 1103806595072
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+uint32(_consts[41]))))
	switch Vv + -2 {
	case 0:
		goto jh
	case 1:
		goto ji
	case 2:
		goto jj
	default:
		N = cc
	}
c:
	*(*int64)(unsafe.Add(a, uint32(f5)+4)) = N | base.I64_extend_i32_u(aG)
	*(*int32)(unsafe.Add(a, uint32(f5))) = 1
	goto jf
ar:
	f7 = nY + 1
	goto H
I:
	nX = aG + 2
	if uint32(a0) <= uint32(nX) {
		N = 0
		goto c
	}
	Vz = int32(*(*int8)(unsafe.Add(a, uint32(aZ+nX))))
	if Vz <= -65 {
		nY = nX
		goto ar
	}
	N = 2203318222848
	goto c
jk:
	nV = int32(*(*int8)(unsafe.Add(a, uint32(aZ+xT))))
	switch iU + -240 {
	case 0:
		goto jl
	default:
	case 4:
		goto jm
	}
	if 2 < uint32((iV+15)&255) {
		N = cc
		goto c
	}
	if nV < -64 {
		goto as
	}
	N = cc
	goto c
jn:
	iX = int32(*(*int8)(unsafe.Add(a, uint32(aZ+xS))))
	switch iU + -224 {
	case 0:
		goto jo
	default:
	case 13:
		goto jp
	}
	if uint32((iV+31)&255) < 12 {
		goto jq
	}
	if iV&-2 != -18 {
		N = cc
		goto c
	}
	if iX < -64 {
		goto I
	}
	N = cc
	goto c
jr:
	Vw = int32(*(*int8)(unsafe.Add(a, uint32(aZ+nU))))
	if -65 < Vw {
		N = cc
		goto c
	}
	nY = nU
	goto ar
jj:
	xT = aG + 1
	if uint32(xT) < uint32(a0) {
		goto jk
	}
	N = 0
	goto c
ji:
	xS = aG + 1
	if uint32(xS) < uint32(a0) {
		goto jn
	}
	N = 0
	goto c
jh:
	nU = aG + 1
	if uint32(nU) < uint32(a0) {
		goto jr
	}
	N = 0
	goto c
jp:
	if -97 < iX {
		N = cc
		goto c
	}
	goto I
jo:
	if iX&-32 == -96 {
		goto I
	}
	N = cc
	goto c
jq:
	if iX < -64 {
		goto I
	}
	N = cc
	goto c
as:
	xU = aG + 2
	if uint32(xU) < uint32(a0) {
		goto js
	}
	N = 0
	goto c
jm:
	if -113 < nV {
		N = cc
		goto c
	}
	goto as
jl:
	if uint32((nV+112)&255) < 48 {
		goto as
	}
	N = cc
	goto c
js:
	Vx = int32(*(*int8)(unsafe.Add(a, uint32(aZ+xU))))
	if !(Vx <= -65) {
		N = 2203318222848
		goto c
	}
	nW = aG + 3
	if uint32(a0) <= uint32(nW) {
		N = 0
		goto c
	}
	Vy = int32(*(*int8)(unsafe.Add(a, uint32(aZ+nW))))
	if Vy < -64 {
		nY = nW
		goto ar
	}
	N = 3302829850624
	goto c
jg:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+588))
	xW = *(*int32)(unsafe.Add(a, uint32(b)+592))
	switch xW {
	case 0:
		x = 2097152
		goto b
	case 1:
		goto jt
	default:
	}
	VC = int32(*(*uint8)(unsafe.Add(a, uint32(nZ))))
	xY = VC
ju:
	xZ = base.B2i32(xY&255 == 43)
	cB = nZ + xZ
	cr = xW - xZ
	if uint32(cr) < 9 {
		goto jv
	}
	n0 = cB
	x0 = 0
	x1 = cr
jw:
	LA = base.I64_extend_i32_u(x0) * 10
	if base.I32_wrap_i64(int64(uint64(LA)>>32)) == 0 {
		goto jx
	}
	x = 2097152
	goto b
jt:
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(nZ))))
	switch xX + -43 {
	case 0, 2:
		x = 2097152
		goto b
	default:
		xY = xX
		goto ju
	}
jy:
	VE = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	n3 = VE + -48
	if uint32(n3) <= 9 {
		goto jz
	}
	x = 2097152
	goto b
jv:
	if cr != 0 {
		goto jy
	}
	x = 0
	goto b
jA:
	x = 2097152
	goto b
jx:
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(n0))))
	n1 = VD + -48
	if !(uint32(n1) <= 9) {
		x = 2097152
		goto b
	}
	n2 = n1 + base.I32_wrap_i64(LA)
	if uint32(n2) < uint32(n1) {
		goto jA
	}
	x2 = x1 + -1
	if x2 == 0 {
		x = n2
		goto b
	}
	n0 = n0 + 1
	x0 = n2
	x1 = x2
	goto jw
jz:
	if cr == 1 {
		x = n3
		goto b
	}
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+1)))
	x3 = VF + -48
	if !(uint32(x3) <= 9) {
		x = 2097152
		goto b
	}
	x4 = x3 + n3*10
	if cr == 2 {
		x = x4
		goto b
	}
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	x5 = VG + -48
	if !(uint32(x5) <= 9) {
		x = 2097152
		goto b
	}
	x6 = x5 + x4*10
	if cr == 3 {
		x = x6
		goto b
	}
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+3)))
	x7 = VH + -48
	if !(uint32(x7) <= 9) {
		x = 2097152
		goto b
	}
	x8 = x7 + x6*10
	if cr == 4 {
		x = x8
		goto b
	}
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+4)))
	x9 = VI + -48
	if !(uint32(x9) <= 9) {
		x = 2097152
		goto b
	}
	ya = x9 + x8*10
	if cr == 5 {
		x = ya
		goto b
	}
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+5)))
	yb = VJ + -48
	if !(uint32(yb) <= 9) {
		x = 2097152
		goto b
	}
	yc = yb + ya*10
	if cr == 6 {
		x = yc
		goto b
	}
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+6)))
	yd = VK + -48
	if !(uint32(yd) <= 9) {
		x = 2097152
		goto b
	}
	ye = yd + yc*10
	if cr == 7 {
		x = ye
		goto b
	}
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+7)))
	yf = VL + -48
	if 9 < uint32(yf) {
		x = 2097152
		goto b
	}
	x = yf + ye*10
	goto b
i0:
	LC = LB
	goto i1
i2:
	aiV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+588)))
	VU = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	VV = *(*int32)(unsafe.Add(a, uint32(b)+1220))
	if fX != VV {
		n8 = xl
		goto bz
	}
	i0 = b + 1220
	VW = m.G0
	d1 = VW - 16
	m.G0 = d1
	n6 = 4
	yr = *(*int32)(unsafe.Add(a, uint32(i0)))
	VX = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	ys = yr << 1
	if uint32(n6) < uint32(ys) {
		goto jB
	}
	n7 = n6
jC:
	Fn1145(m, d1+n6, yr, VX, n7, 4, 12)
	a = m.M
	VY = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	if VY != 1 {
		goto jD
	}
	VZ = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	V0 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	Fn27(m, VZ, V0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i4:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	yt = n8 + fX*12
	*(*int64)(unsafe.Add(a, uint32(yt)+4)) = aiV<<32 | base.I64_extend_i32_u(cC)
	*(*int32)(unsafe.Add(a, uint32(yt))) = VU
	*(*int32)(unsafe.Add(a, uint32(b)+1228)) = n4
	if n4 != b6 {
		xl = n8
		fX = n4
		goto il
	}
	goto iT
jE:
	V2 = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	n8 = V2
	goto bz
jB:
	n7 = ys
	goto jC
jD:
	V1 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	*(*int32)(unsafe.Add(a, uint32(i0))) = n7
	*(*int32)(unsafe.Add(a, uint32(i0)+4)) = V1
	m.G0 = d1 + 16
	goto jE
bA:
	if cU == 0 {
		goto jF
	}
	if og != 0 {
		Fn1868(m, ga)
		a = m.M
	}
jF:
	A2 = 0
	if A1&base.B2i32(i5 != A2) != A2 {
		Fn1868(m, i4)
		a = m.M
	}
	if yJ == 0 {
		cD = oX
		cS = oY
		cU = gg
		i1 = oZ
		eT = gh
		cV = o0
		cE = o1
		cW = o2
		i2 = gi
		f9 = o3
		n9 = ji
		cX = o4
		d3 = o5
		d4 = o6
		eU = o7
		goto br
	}
	Fn1868(m, yI)
	a = m.M
	cD = oX
	cS = oY
	cU = gg
	i1 = oZ
	eT = gh
	cV = o0
	cE = o1
	cW = o2
	i2 = gi
	f9 = o3
	n9 = ji
	cX = o4
	d3 = o5
	d4 = o6
	eU = o7
	goto br
bB:
	if gb == 0 {
		goto jG
	}
	oW = gc
	AZ = gb
jH:
	ec = *(*int32)(unsafe.Add(a, uint32(oW)))
	X5 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if X5 != 0 {
		X6 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
		Fn1868(m, X6)
		a = m.M
	}
	X7 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if X7 != 0 {
		X8 = *(*int32)(unsafe.Add(a, uint32(ec)+16))
		Fn1868(m, X8)
		a = m.M
	}
	X9 = *(*int32)(unsafe.Add(a, uint32(ec)+24))
	if X9 != 0 {
		Ya = *(*int32)(unsafe.Add(a, uint32(ec)+28))
		Fn1868(m, Ya)
		a = m.M
	}
	Fn1868(m, ec)
	a = m.M
	A0 = AZ + -1
	if A0 != 0 {
		oW = oW + 4
		AZ = A0
		goto jH
	}
jG:
	if i8 != 0 {
		Fn1868(m, gc)
		a = m.M
	}
	A1 = AN
	oX = AO
	oY = AP
	oZ = AT
	o0 = AU
	o1 = AV
	o2 = AR
	o3 = AW
	o4 = AS
	o5 = AX
	o6 = AY
	o7 = AQ
	goto bA
at:
	if oh != 0 {
		Fn1868(m, eV)
		a = m.M
	}
	oV = i1 + -1
	if oV == 0 {
		goto jI
	}
	if cY&255 != 3 {
		goto jJ
	}
jI:
	AL = 1
	if gj != 0 {
		o8 = AL
		o9 = d8
		pa = cS
		pb = d9
		pc = ea
		pd = cW
		pe = cY
		pf = cX
		pg = d3
		ph = d4
		pi = eU
		goto be
	}
	pk = AL
	jE = d8
	gm = cS
	jF = d9
	jG = ea
	ee = cW
	jH = cY
	gn = cX
	jI = d3
	jJ = d4
	pl = eU
	goto aj
bC:
	XP = base.I32_div_u_s(os-jy, int32(160))
	if os == jy {
		goto at
	}
	Ax = XP
	H = jy
jK:
	XQ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if XQ < 1 {
		goto jL
	}
	XR = *(*int32)(unsafe.Add(a, uint32(H)+20))
	Fn1867(m, XR)
	a = m.M
jL:
	XS = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if XS < 1 {
		goto jM
	}
	XT = *(*int32)(unsafe.Add(a, uint32(H)+32))
	Fn1867(m, XT)
	a = m.M
jM:
	XU = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if XU < 1 {
		goto jN
	}
	XV = *(*int32)(unsafe.Add(a, uint32(H)+44))
	Fn1867(m, XV)
	a = m.M
jN:
	XW = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if XW < 1 {
		goto jO
	}
	XX = *(*int32)(unsafe.Add(a, uint32(H)+56))
	Fn1867(m, XX)
	a = m.M
jO:
	Fn1074(m, H+64)
	a = m.M
	Fn1074(m, H+76)
	a = m.M
	Ay = *(*int32)(unsafe.Add(a, uint32(H)+108))
	Az = *(*int32)(unsafe.Add(a, uint32(H)+112))
	if Az == 0 {
		goto jP
	}
	AA = Az
	jz = Ay
jQ:
	XY = *(*int32)(unsafe.Add(a, uint32(jz)))
	if XY == 0 {
		goto jR
	}
	XZ = *(*int32)(unsafe.Add(a, uint32(jz+4)))
	Fn1867(m, XZ)
	a = m.M
jR:
	AB = AA + -1
	if AB != 0 {
		AA = AB
		jz = jz + 12
		goto jQ
	}
jP:
	X0 = *(*int32)(unsafe.Add(a, uint32(H)+104))
	if X0 == 0 {
		goto jS
	}
	Fn1867(m, Ay)
	a = m.M
jS:
	AC = *(*int32)(unsafe.Add(a, uint32(H)+120))
	AD = *(*int32)(unsafe.Add(a, uint32(H)+124))
	if AD == 0 {
		goto jT
	}
	AE = AD
	jA = AC
jU:
	X1 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if X1 == 0 {
		goto jV
	}
	X2 = *(*int32)(unsafe.Add(a, uint32(jA+4)))
	Fn1867(m, X2)
	a = m.M
jV:
	AF = AE + -1
	if AF != 0 {
		AE = AF
		jA = jA + 12
		goto jU
	}
jT:
	X3 = *(*int32)(unsafe.Add(a, uint32(H)+116))
	if X3 == 0 {
		goto jW
	}
	Fn1867(m, AC)
	a = m.M
jW:
	AG = *(*int32)(unsafe.Add(a, uint32(H)+132))
	AH = *(*int32)(unsafe.Add(a, uint32(H)+136))
	if AH == 0 {
		goto jX
	}
	AI = AH
	jB = AG + 32
jY:
	Fn1074(m, jB+-16)
	a = m.M
	Fn1064(m, jB)
	a = m.M
	AJ = AI + -1
	if AJ != 0 {
		AI = AJ
		jB = jB + 48
		goto jY
	}
jX:
	X4 = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if X4 == 0 {
		goto jZ
	}
	Fn1867(m, AG)
	a = m.M
jZ:
	AK = Ax + -1
	if AK != 0 {
		Ax = AK
		H = H + 160
		goto jK
	}
	goto at
j0:
	r3 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+1288)) = base.I64_extend_i32_u(int32(1126344))<<(uint(r3)%64) | 2
	XO = m.G0
	cv = XO - 32
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(cv))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = e + 1288
	*(*int64)(unsafe.Add(a, uint32(cv)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(r3)%64) | base.I64_extend_i32_u(cv+8)
	Aw = 16
	*(*int64)(unsafe.Add(a, uint32(cv)+16)) = base.I64_extend_i32_u(Aw)<<(uint(r3)%64) | base.I64_extend_i32_u(cv)
	Fn92(m, 1050157, cv+Aw, 1126452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	ji = Wd + n9
	zt = 1
	switch Wc {
	default:
		d8 = cD
		gj = zt
		d9 = cV
		ea = cE
		cY = f9
	case 1:
		goto j1
	case 2:
		goto j2
	case 3:
		goto j3
	}
au:
	os = eV + i7*160
	if i7 == 0 {
		jy = eV
		goto bC
	}
	b7 = eV
j4:
	ot = b7 + 160
	LO = *(*int64)(unsafe.Add(a, uint32(b7)))
	if LO == 2 {
		jy = ot
		goto bC
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+152)))
	cH = *(*int32)(unsafe.Add(a, uint32(b7)+136))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+153)))
	base.MemoryCopy(m, e+584, b7+8, int32(128))
	W1 = *(*int32)(unsafe.Add(a, uint32(b7)+148))
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = W1
	ai6 = *(*int64)(unsafe.Add(a, uint32(b7)+140))
	*(*int64)(unsafe.Add(a, uint32(e)+336)) = ai6
	W2 = *(*int32)(unsafe.Add(a, uint32(b7)+154))
	*(*int32)(unsafe.Add(a, uint32(e)+1304)) = W2
	W3 = int32(*(*uint16)(unsafe.Add(a, uint32(b7)+158)))
	*(*uint16)(unsafe.Add(a, uint32(e)+1308)) = uint16(W3)
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+1264))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+1268))
	if aw != 0 {
		goto j5
	}
	jt = 0
j6:
	Xn = *(*int32)(unsafe.Add(a, uint32(e)+1260))
	if aw != Xn {
		oU = cZ
		goto bE
	}
	ju = e + 1260
	Xo = m.G0
	eb = Xo - 16
	m.G0 = eb
	oS = 4
	Ag = *(*int32)(unsafe.Add(a, uint32(ju)))
	Xp = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	Ah = Ag << 1
	if uint32(oS) < uint32(Ah) {
		goto j7
	}
	oT = oS
j8:
	Fn1145(m, eb+oS, Ag, Xp, oT, 8, 160)
	a = m.M
	Xq = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if Xq != 1 {
		goto j9
	}
	Xr = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	Xs = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	Fn27(m, Xr, Xs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ka:
	if i2 != 0 {
		Fn1868(m, eT)
		a = m.M
	}
	gg = i6
	gh = ga
	gi = og
	goto bD
kb:
	zr = 14
	WF = m.G0
	cu = WF - 32
	m.G0 = cu
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = zr
	*(*int32)(unsafe.Add(a, uint32(cu))) = 1106280
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = 1106264
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = e + 1343
	LN = 32
	*(*int64)(unsafe.Add(a, uint32(cu)+24)) = base.I64_extend_i32_u(zr)<<(uint(LN)%64) | base.I64_extend_i32_u(cu+8)
	zs = 16
	*(*int64)(unsafe.Add(a, uint32(cu)+16)) = base.I64_extend_i32_u(zs)<<(uint(LN)%64) | base.I64_extend_i32_u(cu)
	Fn92(m, 1050157, cu+zs, 1106296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto kb
kc:
	if oa&1 != 0 {
		goto J
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(e)+344))
	if y8 == -1 {
		goto av
	}
	LF = *(*int64)(unsafe.Add(a, uint32(e)+336))
	on = e + 584
	Wt = m.G0
	jd = Wt - 16
	m.G0 = jd
	Wu = *(*int32)(unsafe.Add(a, _consts[42]))
	y9 = Fn1778(m, Wu, 1, jd+8)
	a = m.M
	if y9 == 0 {
		goto kd
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = y9
	zb = -1
ke:
	m.G0 = jd + 16
	if zb != -1 {
		goto kf
	}
	Wv = 0
	ai1 = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	Ww = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ww == 1126152 {
		goto kg
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 1126152
kg:
	r1 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+1288)) = ai1 << (uint(r1) % 64)
	Wx = m.G0
	ct = Wx - 32
	m.G0 = ct
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(ct))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = e + 1288
	*(*int64)(unsafe.Add(a, uint32(ct)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(r1)%64) | base.I64_extend_i32_u(ct+8)
	zc = 16
	*(*int64)(unsafe.Add(a, uint32(ct)+16)) = base.I64_extend_i32_u(zc)<<(uint(r1)%64) | base.I64_extend_i32_u(ct)
	Fn92(m, 1050157, ct+zc, 1126468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if i8 == -1 {
		goto J
	}
	aiY = *(*int64)(unsafe.Add(a, uint32(e)+1311))
	*(*int64)(unsafe.Add(a, uint32(e)+1279)) = aiY
	aiZ = *(*int64)(unsafe.Add(a, uint32(e)+1304))
	*(*int64)(unsafe.Add(a, uint32(e)+1272)) = aiZ
	if cU == 0 {
		goto ka
	}
	if i6 == 0 {
		goto bF
	}
	if uint32(cU) < uint32(i6) {
		goto kh
	}
	i9 = i6
ki:
	yU = i9 & 3
	if uint32(i9) < 4 {
		y4 = 0
		goto kj
	}
	yV = 2
	yW = int32(uint32(i9)>>(uint(yV)%32)) & 134217727
	ja = 0
kk:
	gd = eT + ja
	Wj = *(*int32)(unsafe.Add(a, uint32(gd)))
	jb = ga + ja
	Wk = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = Wj + Wk
	yX = 4
	yY = gd + yX
	Wl = *(*int32)(unsafe.Add(a, uint32(yY)))
	Wm = *(*int32)(unsafe.Add(a, uint32(jb+yX)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = Wl + Wm
	yZ = 8
	y0 = gd + yZ
	Wn = *(*int32)(unsafe.Add(a, uint32(y0)))
	Wo = *(*int32)(unsafe.Add(a, uint32(jb+yZ)))
	*(*int32)(unsafe.Add(a, uint32(y0))) = Wn + Wo
	y1 = 12
	y2 = gd + y1
	Wp = *(*int32)(unsafe.Add(a, uint32(y2)))
	Wq = *(*int32)(unsafe.Add(a, uint32(jb+y1)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = Wp + Wq
	y3 = ja + 16
	if yW<<4 != y3 {
		ja = y3
		goto kk
	}
	if yU == 0 {
		goto bF
	}
	y4 = yW << (uint(yV) % 32)
kj:
	jc = y4 << 2
	y5 = yU
kl:
	y6 = eT + jc
	Wr = *(*int32)(unsafe.Add(a, uint32(y6)))
	Ws = *(*int32)(unsafe.Add(a, uint32(ga+jc)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = Wr + Ws
	y7 = y5 + -1
	if y7 != 0 {
		jc = jc + 4
		y5 = y7
		goto kl
	}
bF:
	gg = cU
	gh = eT
	gi = i2
	goto bD
aw:
	Fn1868(m, cF)
	a = m.M
	goto B
km:
	yR = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = yR | 2
	if yR&4 == 0 {
		goto B
	}
	if 28 < uint32(d6) {
		goto aw
	}
	ol = yF
kn:
	om = cF + 184 + ol
	Wi = int32(*(*uint8)(unsafe.Add(a, uint32(om))))
	if Wi&2 != 0 {
		goto ko
	}
	yS = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(om))) = yS | 4
	if yS&2 == 0 {
		goto B
	}
ko:
	yT = ol + 96
	if yT != 2784 {
		ol = yT
		goto kn
	}
	goto aw
bs:
	yQ = Fn1792(m)
	a = m.M
	if yQ != 0 {
		goto kp
	}
kq:
	goto ap
iS:
	yA = d5 + 2
	if d5&1 != 0 {
		ob = yA
		goto kr
	}
	oa = *(*int32)(unsafe.Add(a, uint32(w)+64))
	if yy == int32(uint32(oa)>>1) {
		goto kc
	}
	ob = yA | base.B2i32(63 < uint32(oa^d5))
kr:
	if cF == 0 {
		goto ks
	}
	oc = *(*int32)(unsafe.Add(a, uint32(w)))
	V7 = base.B2i32(oc == d5)
	if oc == d5 {
		goto kt
	}
	yB = oc
ku:
	*(*int32)(unsafe.Add(a, uint32(w))) = yB
	if V7 == 0 {
		goto ap
	}
	V8 = base.B2i32(d6 != 30)
	if d6 != 30 {
		goto kv
	}
	yC = *(*int32)(unsafe.Add(a, uint32(cF)+2976))
	if yC != 0 {
		oe = yC
		goto kw
	}
	od = 0
kx:
	if uint32(od) < 7 {
		goto bG
	}
	yD = Fn1792(m)
	a = m.M
	if yD != 0 {
		goto ky
	}
bG:
	yE = *(*int32)(unsafe.Add(a, uint32(cF)+2976))
	if yE == 0 {
		od = od + 1
		goto kx
	}
	oe = yE
kw:
	V9 = *(*int32)(unsafe.Add(a, uint32(oe)+2976))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = oe
	*(*int32)(unsafe.Add(a, uint32(w))) = ob&-2 | base.B2i32(V9 != 0) + 2
kv:
	*(*int32)(unsafe.Add(a, uint32(e)+868)) = d6
	*(*int32)(unsafe.Add(a, uint32(e)+864)) = cF
	yF = d6 * 96
	C = cF + yF
	Wa = int32(*(*uint8)(unsafe.Add(a, uint32(C)+88)))
	if Wa&1 != 0 {
		goto kz
	}
	of = 0
kA:
	if uint32(of) < 7 {
		goto bH
	}
	yG = Fn1792(m)
	a = m.M
	if yG != 0 {
		goto kB
	}
bH:
	yH = 1
	Wb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+88)))
	if Wb&yH == 0 {
		of = of + yH
		goto kA
	}
kz:
	aiW = *(*int64)(unsafe.Add(a, uint32(C)+1))
	*(*int64)(unsafe.Add(a, uint32(e)+1304)) = aiW
	aiX = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+1311)) = aiX
	Wc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+80)))
	Wd = *(*int32)(unsafe.Add(a, uint32(C)+76))
	yI = *(*int32)(unsafe.Add(a, uint32(C)+68))
	yJ = *(*int32)(unsafe.Add(a, uint32(C)+64))
	yK = *(*int32)(unsafe.Add(a, uint32(C)+60))
	i4 = *(*int32)(unsafe.Add(a, uint32(C)+56))
	i5 = *(*int32)(unsafe.Add(a, uint32(C)+52))
	i6 = *(*int32)(unsafe.Add(a, uint32(C)+48))
	ga = *(*int32)(unsafe.Add(a, uint32(C)+44))
	og = *(*int32)(unsafe.Add(a, uint32(C)+40))
	i7 = *(*int32)(unsafe.Add(a, uint32(C)+36))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+32))
	oh = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+20))
	i8 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if d6 != 30 {
		goto km
	}
	oi = 0
kC:
	yM = cF + oi
	oj = yM + 88
	We = int32(*(*uint8)(unsafe.Add(a, uint32(oj))))
	if We&2 != 0 {
		goto kD
	}
	yN = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = yN | 4
	if yN&2 == 0 {
		goto B
	}
kD:
	ok = yM + 184
	Wf = int32(*(*uint8)(unsafe.Add(a, uint32(ok))))
	if Wf&2 != 0 {
		goto kE
	}
	yO = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = yO | 4
	if yO&2 == 0 {
		goto B
	}
kE:
	yP = oi + 192
	if yP != 2880 {
		oi = yP
		goto kC
	}
	goto aw
ks:
	if uint32(i3) < 7 {
		goto ap
	}
	goto bs
kt:
	yB = ob
	goto ku
ky:
	*(*int32)(unsafe.Add(a, _consts[43])) = yD
	goto bG
kB:
	*(*int32)(unsafe.Add(a, _consts[43])) = yG
	goto bH
kp:
	*(*int32)(unsafe.Add(a, _consts[43])) = yQ
	goto kq
kh:
	i9 = cU
	goto ki
av:
	*(*int32)(unsafe.Add(a, uint32(e)+1292)) = w
	Wy = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*int32)(unsafe.Add(a, uint32(e)+1296)) = e + 336
	*(*int32)(unsafe.Add(a, uint32(e)+1288)) = e + 856
	if Wy == 1 {
		ge = 1136480
		goto kF
	}
	ze = Fn1048(m, 1136480)
	a = m.M
	if ze == 0 {
		goto kG
	}
	ge = ze
kF:
	je = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	if je != 0 {
		goto kH
	}
	Wz = m.G0
	jf = Wz - 16
	m.G0 = jf
	jg = *(*int32)(unsafe.Add(a, _consts[46]))
	if 2 < uint32(jg) {
		goto kI
	}
	if jg == 2 {
		goto kJ
	}
	WA = Fn1640(m, jg)
	a = m.M
	op = WA
bI:
	aH = Fn1864(m, 24)
	a = m.M
	if aH == 0 {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = 1127181
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = op
	*(*int64)(unsafe.Add(a, uint32(aH))) = 4294967297
	m.G0 = jf + 16
	*(*int32)(unsafe.Add(a, uint32(e)+1288)) = 0
	ai3 = *(*int64)(unsafe.Add(a, uint32(e)+1292))
	*(*int64)(unsafe.Add(a, uint32(e)+588)) = ai3
	*(*int32)(unsafe.Add(a, uint32(e)+584)) = e + 856
	Fn1371(m, e+584, aH)
	a = m.M
	zg = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = zg + -1
	if zg != 1 {
		goto m
	}
	zh = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = zi + -1
	if zi != 1 {
		goto kL
	}
	Fn1648(m, aH+8)
	a = m.M
kL:
	if aH == -1 {
		goto bJ
	}
	zj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = zj + -1
	if zj != 1 {
		goto bJ
	}
	Fn1867(m, aH)
	a = m.M
bJ:
	goto m
kf:
	zd = *(*int32)(unsafe.Add(a, uint32(e)+592))
	if 1000000000 <= uint32(zd) {
		goto j0
	}
	LJ = *(*int64)(unsafe.Add(a, uint32(e)+584))
	if LJ != LF {
		goto kM
	}
	if uint32(zd) < uint32(y8) {
		goto av
	}
	goto J
kd:
	za = 0
	*(*int32)(unsafe.Add(a, uint32(on)+12)) = za
	LG = *(*int64)(unsafe.Add(a, uint32(jd)+8))
	LH = 1000000000
	LI = base.I64_div_u_s(LG, LH)
	*(*int64)(unsafe.Add(a, uint32(on))) = LI
	ai0 = LG - LI*LH
	*(*uint32)(unsafe.Add(a, uint32(on)+8)) = uint32(ai0)
	zb = za
	goto ke
kM:
	if LF <= LJ {
		goto J
	}
	goto av
kG:
	oq = e + 1288
	zo = 0
	WE = m.G0
	gf = WE - 16
	m.G0 = gf
	jh = Fn1639(m)
	a = m.M
	zp = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = zo
	if zp == zo {
		goto kN
	}
	ai5 = *(*int64)(unsafe.Add(a, uint32(oq)+4))
	*(*int64)(unsafe.Add(a, uint32(gf)+8)) = ai5
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = zp
	Fn1371(m, gf+4, jh)
	a = m.M
	zq = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = zq + -1
	if zq != 1 {
		goto kO
	}
	Fn1050(m, jh)
	a = m.M
kO:
	m.G0 = gf + 16
	goto m
kH:
	*(*int64)(unsafe.Add(a, uint32(je)+12)) = 0
	ai4 = *(*int64)(unsafe.Add(a, uint32(e)+1292))
	*(*int64)(unsafe.Add(a, uint32(e)+588)) = ai4
	*(*int32)(unsafe.Add(a, uint32(e)+584)) = e + 856
	Fn1371(m, e+584, je)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = je
	if cG == 0 {
		goto m
	}
	zk = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = zk + -1
	if zk != 1 {
		goto m
	}
	zl = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zm + -1
	if zm != 1 {
		goto kP
	}
	Fn1648(m, cG+8)
	a = m.M
kP:
	if cG == -1 {
		goto bK
	}
	zn = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = zn + -1
	if zn != 1 {
		goto bK
	}
	Fn1867(m, cG)
	a = m.M
bK:
	goto m
kQ:
	base.Wasm_trap_unreachable()
	for {
	}
kK:
	Fn34(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kR:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kI:
	oo = jg + -8
	zf = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = zf + 1
	if zf < 0 {
		goto kQ
	}
	op = oo
	goto bI
kJ:
	LK = *(*int64)(unsafe.Add(a, _consts[36]))
	if LK != 0 {
		LM = LK
		goto kS
	}
	ai2 = *(*int64)(unsafe.Add(a, _consts[37]))
	hs = ai2
kT:
	if hs == -1 {
		goto kR
	}
	WB = 0
	r2 = hs + 1
	lY = *(*int64)(unsafe.Add(a, _consts[37]))
	WC = base.B2i32(lY == hs)
	if lY == hs {
		goto kU
	}
	LL = lY
kV:
	*(*int64)(unsafe.Add(a, _consts[37])) = LL
	if WC == 0 {
		hs = lY
		goto kT
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = r2
	LM = r2
kS:
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = -1
	WD = Fn1641(m, LM, jf+4)
	a = m.M
	op = WD
	goto bI
kU:
	LL = r2
	goto kV
kN:
	Fn125(m, 1105344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j3:
	if cD == 0 {
		goto kW
	}
	or = cE
	zM = cD
kX:
	d7 = *(*int32)(unsafe.Add(a, uint32(or)))
	WV = *(*int32)(unsafe.Add(a, uint32(d7)))
	if WV != 0 {
		WW = *(*int32)(unsafe.Add(a, uint32(d7)+4))
		Fn1868(m, WW)
		a = m.M
	}
	WX = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	if WX != 0 {
		WY = *(*int32)(unsafe.Add(a, uint32(d7)+16))
		Fn1868(m, WY)
		a = m.M
	}
	WZ = *(*int32)(unsafe.Add(a, uint32(d7)+24))
	if WZ != 0 {
		W0 = *(*int32)(unsafe.Add(a, uint32(d7)+28))
		Fn1868(m, W0)
		a = m.M
	}
	Fn1868(m, d7)
	a = m.M
	zN = zM + -1
	if zN != 0 {
		or = or + 4
		zM = zN
		goto kX
	}
kW:
	zO = 0
	if cV != zO {
		Fn1868(m, cE)
		a = m.M
	}
	d8 = gb
	gj = zO
	d9 = i8
	ea = gc
	cY = 3
	goto au
j2:
	if f9&255 != 0 {
		d8 = cD
		gj = zt
		d9 = cV
		ea = cE
		cY = f9
		goto au
	}
	if cW == -1 {
		goto kY
	}
	if cS == 0 {
		goto kZ
	}
	G = cX
	zv = cS
k0:
	WG = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if WG < 1 {
		goto k1
	}
	WH = *(*int32)(unsafe.Add(a, uint32(G)+20))
	Fn1867(m, WH)
	a = m.M
k1:
	WI = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if WI < 1 {
		goto k2
	}
	WJ = *(*int32)(unsafe.Add(a, uint32(G)+32))
	Fn1867(m, WJ)
	a = m.M
k2:
	WK = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if WK < 1 {
		goto k3
	}
	WL = *(*int32)(unsafe.Add(a, uint32(G)+44))
	Fn1867(m, WL)
	a = m.M
k3:
	WM = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if WM < 1 {
		goto k4
	}
	WN = *(*int32)(unsafe.Add(a, uint32(G)+56))
	Fn1867(m, WN)
	a = m.M
k4:
	Fn1074(m, G+64)
	a = m.M
	Fn1074(m, G+76)
	a = m.M
	zw = *(*int32)(unsafe.Add(a, uint32(G)+108))
	zx = *(*int32)(unsafe.Add(a, uint32(G)+112))
	if zx == 0 {
		goto k5
	}
	zy = zx
	jj = zw
k6:
	WO = *(*int32)(unsafe.Add(a, uint32(jj)))
	if WO == 0 {
		goto k7
	}
	WP = *(*int32)(unsafe.Add(a, uint32(jj+4)))
	Fn1867(m, WP)
	a = m.M
k7:
	zz = zy + -1
	if zz != 0 {
		zy = zz
		jj = jj + 12
		goto k6
	}
k5:
	WQ = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if WQ == 0 {
		goto k8
	}
	Fn1867(m, zw)
	a = m.M
k8:
	zA = *(*int32)(unsafe.Add(a, uint32(G)+120))
	zB = *(*int32)(unsafe.Add(a, uint32(G)+124))
	if zB == 0 {
		goto k9
	}
	zC = zB
	jk = zA
la:
	WR = *(*int32)(unsafe.Add(a, uint32(jk)))
	if WR == 0 {
		goto lb
	}
	WS = *(*int32)(unsafe.Add(a, uint32(jk+4)))
	Fn1867(m, WS)
	a = m.M
lb:
	zD = zC + -1
	if zD != 0 {
		zC = zD
		jk = jk + 12
		goto la
	}
k9:
	WT = *(*int32)(unsafe.Add(a, uint32(G)+116))
	if WT == 0 {
		goto lc
	}
	Fn1867(m, zA)
	a = m.M
lc:
	zE = *(*int32)(unsafe.Add(a, uint32(G)+132))
	zF = *(*int32)(unsafe.Add(a, uint32(G)+136))
	if zF == 0 {
		goto ld
	}
	zG = zF
	jl = zE + 32
le:
	Fn1074(m, jl+-16)
	a = m.M
	Fn1064(m, jl)
	a = m.M
	zH = zG + -1
	if zH != 0 {
		zG = zH
		jl = jl + 48
		goto le
	}
ld:
	WU = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if WU == 0 {
		goto lf
	}
	Fn1867(m, zE)
	a = m.M
lf:
	zI = zv + -1
	if zI != 0 {
		G = G + 160
		zv = zI
		goto k0
	}
kZ:
	if cW != 0 {
		Fn1868(m, cX)
		a = m.M
	}
	if d3 != 0 {
		Fn1868(m, d4)
		a = m.M
	}
kY:
	zJ = 0
	zK = 2
	zL = i1 + -1
	if zL != 0 {
		AN = zJ
		AO = cD
		AP = i7
		AQ = yK
		AR = oh
		AS = eV
		AT = zL
		AU = cV
		AV = cE
		AW = zK
		AX = i5
		AY = i4
		goto bB
	}
	o8 = zJ
	o9 = cD
	pa = i7
	pb = cV
	pc = cE
	pd = oh
	pe = zK
	pf = eV
	pg = i5
	ph = i4
	pi = yK
	goto be
j1:
	zu = 1
	d8 = cD
	gj = zu
	d9 = cV
	ea = cE
	cY = zu
	goto au
lg:
	XN = m.G0
	c1 = XN - 32
	m.G0 = c1
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = js
	LP = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c1)+24)) = LP | base.I64_extend_i32_u(c1+12)
	*(*int64)(unsafe.Add(a, uint32(c1)+16)) = LP | base.I64_extend_i32_u(c1+8)
	Fn92(m, 1060893, c1+16, 1101236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lh:
	goto lg
j5:
	if aw != 1 {
		goto li
	}
	cI = 0
	c0 = jm
n:
	jr = cZ + cI*160
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+152)))
	if Ad != 1 {
		goto lj
	}
	if c0&1 != 0 {
		goto bL
	}
	gl = 0
K:
	js = cI + gl
lk:
	if uint32(aw) < uint32(js) {
		goto lh
	}
	jt = js
	goto j6
li:
	if uint32(yw&255) < 3 {
		goto ll
	}
	if jm&1 == 0 {
		goto lm
	}
	if gk&1 != 0 {
		goto ln
	}
	ou = 0
	ov = aw
lo:
	zP = 1
	zQ = int32(uint32(ov) >> (uint(zP) % 32))
	jn = zQ + ou
	ow = cZ + jn*160
	W4 = int32(*(*uint8)(unsafe.Add(a, uint32(ow)+152)))
	if W4 == zP {
		goto lp
	}
	jo = jn
bM:
	zS = 1
	zT = ov - zQ
	if uint32(zS) < uint32(zT) {
		ou = jo
		ov = zT
		goto lo
	}
	cI = jo
	c0 = zS
	goto n
ln:
	oM = 0
	oN = aw
lq:
	z9 = 1
	Aa = int32(uint32(oN) >> (uint(z9) % 32))
	oO = Aa + oM
	oP = cZ + oO*160
	Xh = int32(*(*uint8)(unsafe.Add(a, uint32(oP)+152)))
	if Xh != z9 {
		jq = oO
		goto bN
	}
	Xi = int32(*(*uint8)(unsafe.Add(a, uint32(oP)+153)))
	if Xi != 1 {
		goto lr
	}
	Xj = *(*int32)(unsafe.Add(a, uint32(oP+136)))
	if uint32(cH) <= uint32(Xj) {
		jq = oO
		goto bN
	}
lr:
	jq = oM
bN:
	Ab = 1
	Ac = oN - Aa
	if uint32(Ab) < uint32(Ac) {
		oM = jq
		oN = Ac
		goto lq
	}
	cI = jq
	c0 = Ab
	goto n
ll:
	if jm&1 != 0 {
		goto ls
	}
	oF = aw
	oG = 0
lt:
	zZ = int32(uint32(oF) >> 1)
	z0 = zZ + oG
	z1 = cZ + z0*160
	Xd = int32(*(*uint8)(unsafe.Add(a, uint32(z1)+152)))
	if Xd != 0 {
		goto lu
	}
	Xe = *(*int32)(unsafe.Add(a, uint32(z1+136)))
	if uint32(Xe) <= uint32(cH) {
		oH = z0
		goto lv
	}
lu:
	oH = oG
lv:
	z2 = oF - zZ
	if 1 < uint32(z2) {
		oF = z2
		oG = oH
		goto lt
	}
	cI = oH
	c0 = 0
	goto n
lm:
	if gk&1 != 0 {
		goto lw
	}
	ox = 0
	oy = aw
lx:
	zU = int32(uint32(oy) >> 1)
	oz = zU + ox
	oA = cZ + oz*160
	W7 = int32(*(*uint8)(unsafe.Add(a, uint32(oA)+152)))
	if W7 != 0 {
		goto ly
	}
	W8 = int32(*(*uint8)(unsafe.Add(a, uint32(oA)+153)))
	if W8 != 0 {
		jp = oz
		goto bO
	}
	W9 = *(*int32)(unsafe.Add(a, uint32(oA+136)))
	if uint32(W9) <= uint32(cH) {
		jp = oz
		goto bO
	}
ly:
	jp = ox
bO:
	zV = oy - zU
	if 1 < uint32(zV) {
		ox = jp
		oy = zV
		goto lx
	}
	cI = jp
	c0 = 0
	goto n
lp:
	W5 = int32(*(*uint8)(unsafe.Add(a, uint32(ow)+153)))
	if W5 != 0 {
		jo = jn
		goto bM
	}
	W6 = *(*int32)(unsafe.Add(a, uint32(ow+136)))
	if uint32(W6) < uint32(cH) {
		goto lz
	}
	zR = jn
lA:
	jo = zR
	goto bM
lz:
	zR = ou
	goto lA
lw:
	oB = aw
	oC = 0
lB:
	zW = int32(uint32(oB) >> 1)
	zX = zW + oC
	oD = cZ + zX*160
	Xa = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+152)))
	if Xa != 0 {
		goto bP
	}
	Xb = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+153)))
	if Xb != 1 {
		goto bP
	}
	Xc = *(*int32)(unsafe.Add(a, uint32(oD+136)))
	if uint32(Xc) <= uint32(cH) {
		oE = zX
		goto lC
	}
bP:
	oE = oC
lC:
	zY = oB - zW
	if 1 < uint32(zY) {
		oB = zY
		oC = oE
		goto lB
	}
	cI = oE
	c0 = 0
	goto n
ls:
	oI = 0
	oJ = aw
lD:
	z3 = 1
	z4 = int32(uint32(oJ) >> (uint(z3) % 32))
	oK = z4 + oI
	z5 = cZ + oK*160
	Xf = int32(*(*uint8)(unsafe.Add(a, uint32(z5)+152)))
	if Xf == z3 {
		goto lE
	}
	oL = oK
lF:
	z7 = 1
	z8 = oJ - z4
	if uint32(z7) < uint32(z8) {
		oI = oL
		oJ = z8
		goto lD
	}
	cI = oL
	c0 = z7
	goto n
lE:
	Xg = *(*int32)(unsafe.Add(a, uint32(z5+136)))
	if uint32(Xg) < uint32(cH) {
		goto lG
	}
	z6 = oK
lH:
	oL = z6
	goto lF
lG:
	z6 = oI
	goto lH
bL:
	if uint32(yw&255) < 3 {
		goto ax
	}
	Xk = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+153)))
	if Xk != 0 {
		goto lI
	}
	if gk&1 == 0 {
		goto ax
	}
	gl = 0
	goto K
lj:
	Ae = 1
	if c0&Ae != 0 {
		gl = Ae
		goto K
	}
	goto bL
ax:
	if Ad != 0 {
		goto lJ
	}
	Xl = *(*int32)(unsafe.Add(a, uint32(jr+136)))
	oQ = Xl
	oR = cH
lK:
	if oQ == oR {
		js = cI
		goto lk
	}
	gl = base.B2i32(uint32(oQ) < uint32(oR))
	goto K
lI:
	Af = 1
	if gk&Af == 0 {
		gl = Af
		goto K
	}
	goto ax
lJ:
	Xm = *(*int32)(unsafe.Add(a, uint32(jr+136)))
	oQ = cH
	oR = Xm
	goto lK
bE:
	b8 = oU + jt*160
	if uint32(aw) <= uint32(jt) {
		goto bQ
	}
	Ai = (aw - jt) * 160
	if Ai == 0 {
		goto bQ
	}
	base.MemoryCopy(m, b8+160, b8, Ai)
bQ:
	*(*int64)(unsafe.Add(a, uint32(b8))) = LO
	base.MemoryCopy(m, b8+8, e+584, int32(128))
	*(*int32)(unsafe.Add(a, uint32(b8)+136)) = cH
	*(*uint8)(unsafe.Add(a, uint32(b8)+153)) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint32(b8)+152)) = uint8(jm)
	ai7 = *(*int64)(unsafe.Add(a, uint32(e)+336))
	*(*int64)(unsafe.Add(a, uint32(b8)+140)) = ai7
	Xv = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(b8)+148)) = Xv
	Xw = *(*int32)(unsafe.Add(a, uint32(e)+1304))
	*(*int32)(unsafe.Add(a, uint32(b8)+154)) = Xw
	Xx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1308)))
	*(*uint16)(unsafe.Add(a, uint32(b8)+158)) = uint16(Xx)
	*(*int32)(unsafe.Add(a, uint32(e)+1268)) = aw + 1
	if uint32(aw) < uint32(V3) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e)+1268)) = aw
	Aj = 160
	base.MemoryCopy(m, e+856, oU+aw*Aj, Aj)
	ai8 = *(*int64)(unsafe.Add(a, uint32(e)+856))
	if ai8 == 2 {
		goto ay
	}
	ax = e + 856
	Xy = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if Xy < 1 {
		goto lL
	}
	Xz = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	Fn1867(m, Xz)
	a = m.M
lL:
	XA = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	if XA < 1 {
		goto lM
	}
	XB = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	Fn1867(m, XB)
	a = m.M
lM:
	XC = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	if XC < 1 {
		goto lN
	}
	XD = *(*int32)(unsafe.Add(a, uint32(ax)+44))
	Fn1867(m, XD)
	a = m.M
lN:
	XE = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	if XE < 1 {
		goto lO
	}
	XF = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	Fn1867(m, XF)
	a = m.M
lO:
	Fn1074(m, e+920)
	a = m.M
	Fn1074(m, e+932)
	a = m.M
	Ak = *(*int32)(unsafe.Add(a, uint32(ax)+108))
	Al = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if Al == 0 {
		goto lP
	}
	Am = Al
	jv = Ak
lQ:
	XG = *(*int32)(unsafe.Add(a, uint32(jv)))
	if XG == 0 {
		goto lR
	}
	XH = *(*int32)(unsafe.Add(a, uint32(jv+4)))
	Fn1867(m, XH)
	a = m.M
lR:
	An = Am + -1
	if An != 0 {
		Am = An
		jv = jv + 12
		goto lQ
	}
lP:
	XI = *(*int32)(unsafe.Add(a, uint32(ax)+104))
	if XI == 0 {
		goto lS
	}
	Fn1867(m, Ak)
	a = m.M
lS:
	Ao = *(*int32)(unsafe.Add(a, uint32(ax)+120))
	Ap = *(*int32)(unsafe.Add(a, uint32(ax)+124))
	if Ap == 0 {
		goto lT
	}
	Aq = Ap
	jw = Ao
lU:
	XJ = *(*int32)(unsafe.Add(a, uint32(jw)))
	if XJ == 0 {
		goto lV
	}
	XK = *(*int32)(unsafe.Add(a, uint32(jw+4)))
	Fn1867(m, XK)
	a = m.M
lV:
	Ar = Aq + -1
	if Ar != 0 {
		Aq = Ar
		jw = jw + 12
		goto lU
	}
lT:
	XL = *(*int32)(unsafe.Add(a, uint32(ax)+116))
	if XL == 0 {
		goto lW
	}
	Fn1867(m, Ao)
	a = m.M
lW:
	As = *(*int32)(unsafe.Add(a, uint32(ax)+132))
	At = *(*int32)(unsafe.Add(a, uint32(ax)+136))
	if At == 0 {
		goto lX
	}
	Au = At
	jx = As + 32
lY:
	Fn1074(m, jx+-16)
	a = m.M
	Fn1064(m, jx)
	a = m.M
	Av = Au + -1
	if Av != 0 {
		Au = Av
		jx = jx + 48
		goto lY
	}
lX:
	XM = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if XM == 0 {
		goto ay
	}
	Fn1867(m, As)
	a = m.M
ay:
	if ot != os {
		b7 = ot
		goto j4
	}
	goto at
lZ:
	Xu = *(*int32)(unsafe.Add(a, uint32(e)+1264))
	oU = Xu
	goto bE
j7:
	oT = Ah
	goto j8
j9:
	Xt = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	*(*int32)(unsafe.Add(a, uint32(ju))) = oT
	*(*int32)(unsafe.Add(a, uint32(ju)+4)) = Xt
	m.G0 = eb + 16
	goto lZ
jJ:
	AM = 1
	if gj == 0 {
		A1 = AM
		oX = d8
		oY = cS
		oZ = oV
		o0 = d9
		o1 = ea
		o2 = cW
		o3 = cY
		o4 = cX
		o5 = d3
		o6 = d4
		o7 = eU
		goto bA
	}
	AN = AM
	AO = d8
	AP = cS
	AQ = eU
	AR = cW
	AS = cX
	AT = oV
	AU = d9
	AV = ea
	AW = cY
	AX = d3
	AY = d4
	goto bB
a5:
	Fn1868(m, BC)
	a = m.M
	goto ak
hj:
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = gm
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = gn
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = ee
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = jE
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = jG
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = jF
	YA = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+264)) = uint8(YA)
	*(*uint8)(unsafe.Add(a, uint32(e)+184)) = uint8(yL)
	ajc = *(*int64)(unsafe.Add(a, uint32(e)+1272))
	*(*int64)(unsafe.Add(a, uint32(e)+185)) = ajc
	ajd = *(*int64)(unsafe.Add(a, uint32(e)+1279))
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = ajd
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = ji
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = pl
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = jJ
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = jI
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = gg
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = gh
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = gi
	Bl = 0
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = Bl
	*(*int64)(unsafe.Add(a, uint32(e)+248)) = 17179869184
	Bm = *(*int32)(unsafe.Add(a, uint32(e)+1264))
	Bn = *(*int32)(unsafe.Add(a, uint32(e)+1268))
	if Bn == Bl {
		goto l0
	}
	J = Bm
	Bo = Bn
l1:
	YB = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if YB < 1 {
		goto l2
	}
	YC = *(*int32)(unsafe.Add(a, uint32(J)+20))
	Fn1867(m, YC)
	a = m.M
l2:
	YD = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if YD < 1 {
		goto l3
	}
	YE = *(*int32)(unsafe.Add(a, uint32(J)+32))
	Fn1867(m, YE)
	a = m.M
l3:
	YF = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if YF < 1 {
		goto l4
	}
	YG = *(*int32)(unsafe.Add(a, uint32(J)+44))
	Fn1867(m, YG)
	a = m.M
l4:
	YH = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if YH < 1 {
		goto l5
	}
	YI = *(*int32)(unsafe.Add(a, uint32(J)+56))
	Fn1867(m, YI)
	a = m.M
l5:
	Fn1074(m, J+64)
	a = m.M
	Fn1074(m, J+76)
	a = m.M
	Bp = *(*int32)(unsafe.Add(a, uint32(J)+108))
	Bq = *(*int32)(unsafe.Add(a, uint32(J)+112))
	if Bq == 0 {
		goto l6
	}
	Br = Bq
	jN = Bp
l7:
	YJ = *(*int32)(unsafe.Add(a, uint32(jN)))
	if YJ == 0 {
		goto l8
	}
	YK = *(*int32)(unsafe.Add(a, uint32(jN+4)))
	Fn1867(m, YK)
	a = m.M
l8:
	Bs = Br + -1
	if Bs != 0 {
		Br = Bs
		jN = jN + 12
		goto l7
	}
l6:
	YL = *(*int32)(unsafe.Add(a, uint32(J)+104))
	if YL == 0 {
		goto l9
	}
	Fn1867(m, Bp)
	a = m.M
l9:
	Bt = *(*int32)(unsafe.Add(a, uint32(J)+120))
	Bu = *(*int32)(unsafe.Add(a, uint32(J)+124))
	if Bu == 0 {
		goto ma
	}
	Bv = Bu
	jO = Bt
mb:
	YM = *(*int32)(unsafe.Add(a, uint32(jO)))
	if YM == 0 {
		goto mc
	}
	YN = *(*int32)(unsafe.Add(a, uint32(jO+4)))
	Fn1867(m, YN)
	a = m.M
mc:
	Bw = Bv + -1
	if Bw != 0 {
		Bv = Bw
		jO = jO + 12
		goto mb
	}
ma:
	YO = *(*int32)(unsafe.Add(a, uint32(J)+116))
	if YO == 0 {
		goto md
	}
	Fn1867(m, Bt)
	a = m.M
md:
	Bx = *(*int32)(unsafe.Add(a, uint32(J)+132))
	By = *(*int32)(unsafe.Add(a, uint32(J)+136))
	if By == 0 {
		goto me
	}
	Bz = By
	jP = Bx + 32
mf:
	Fn1074(m, jP+-16)
	a = m.M
	Fn1064(m, jP)
	a = m.M
	BA = Bz + -1
	if BA != 0 {
		Bz = BA
		jP = jP + 48
		goto mf
	}
me:
	YP = *(*int32)(unsafe.Add(a, uint32(J)+128))
	if YP == 0 {
		goto mg
	}
	Fn1867(m, Bx)
	a = m.M
mg:
	BB = Bo + -1
	if BB != 0 {
		J = J + 160
		Bo = BB
		goto l1
	}
l0:
	YQ = *(*int32)(unsafe.Add(a, uint32(e)+1260))
	if YQ == 0 {
		goto ak
	}
	BC = Bm
	goto a5
hB:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hG:
	*(*int32)(unsafe.Add(a, _consts[43])) = BR
	goto a8
hI:
	*(*int32)(unsafe.Add(a, _consts[43])) = BY
	goto ba
hL:
	bn = eg + B4*96
	YX = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+88)))
	if YX&1 != 0 {
		goto mh
	}
	ps = 0
mi:
	if uint32(ps) < 7 {
		goto bR
	}
	B6 = Fn1792(m)
	a = m.M
	if B6 != 0 {
		goto mj
	}
bR:
	B7 = 1
	YY = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+88)))
	if YY&B7 == 0 {
		ps = ps + B7
		goto mi
	}
mh:
	Fn1075(m, bn+16)
	a = m.M
	B8 = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	B9 = *(*int32)(unsafe.Add(a, uint32(bn)+36))
	if B9 == 0 {
		goto mk
	}
	Ca = B9
	pt = B8
ml:
	Fn1073(m, pt)
	a = m.M
	Cb = Ca + -1
	if Cb != 0 {
		Ca = Cb
		pt = pt + 160
		goto ml
	}
mk:
	YZ = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	if YZ == 0 {
		goto mm
	}
	Fn1867(m, B8)
	a = m.M
mm:
	Y0 = *(*int32)(unsafe.Add(a, uint32(bn)+40))
	if Y0 == 0 {
		goto mn
	}
	Y1 = *(*int32)(unsafe.Add(a, uint32(bn)+44))
	Fn1867(m, Y1)
	a = m.M
mn:
	Y2 = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	if Y2 == 0 {
		goto mo
	}
	Y3 = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	Fn1867(m, Y3)
	a = m.M
mo:
	Y4 = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if Y4 == 0 {
		goto mp
	}
	Y5 = *(*int32)(unsafe.Add(a, uint32(bn)+68))
	Fn1867(m, Y5)
	a = m.M
mp:
	pu = eg
	goto hP
hO:
	*(*int32)(unsafe.Add(a, _consts[43])) = B5
	goto bb
mj:
	*(*int32)(unsafe.Add(a, _consts[43])) = B6
	goto bR
hS:
	Fn1068(m, gq+Cj*96)
	a = m.M
	py = gq
	goto hT
hX:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	lw = db + 1064
	acD = m.G0
	lx = acD - 16
	m.G0 = lx
	IR = *(*int32)(unsafe.Add(a, uint32(lw)+16))
	acE = *(*int32)(unsafe.Add(a, uint32(IR)))
	IS = acE + -1
	*(*int32)(unsafe.Add(a, uint32(IR))) = IS
	if IS != 0 {
		goto mq
	}
	Fn399(m, db+1080)
	a = m.M
mq:
	IT = *(*int32)(unsafe.Add(a, uint32(lw)+24))
	IU = *(*int32)(unsafe.Add(a, uint32(lw)+28))
	if IU == 0 {
		goto mr
	}
	ly = IT
	IV = IU
ms:
	IW = *(*int32)(unsafe.Add(a, uint32(ly+12)))
	if IW&7 != 0 {
		goto bS
	}
	rL = IW + -8
	*(*int32)(unsafe.Add(a, uint32(lx)+12)) = rL
	acF = *(*int32)(unsafe.Add(a, uint32(rL)))
	IX = acF + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = IX
	if IX != 0 {
		goto bS
	}
	Fn244(m, lx+12)
	a = m.M
bS:
	Fn1078(m, ly)
	a = m.M
	IY = IV + -1
	if IY != 0 {
		ly = ly + 16
		IV = IY
		goto ms
	}
mr:
	acG = *(*int32)(unsafe.Add(a, uint32(lw)+20))
	if acG == 0 {
		goto mt
	}
	Fn1867(m, IT)
	a = m.M
mt:
	Fn1078(m, db+1096)
	a = m.M
	m.G0 = lx + 16
	Fn1131(m, db+184, rJ, db+384)
	a = m.M
	c = db
	lz = rK
	goto ai
bT:
	lv = *(*int32)(unsafe.Add(a, uint32(IN)))
	if lv == -1 {
		goto bU
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	*(*int32)(unsafe.Add(a, uint32(lv)+4)) = IQ + -1
	if IQ != 1 {
		goto bU
	}
	Fn1867(m, lv)
	a = m.M
bU:
	db = IM
	rJ = IO
	rK = IP
	goto az
aA:
	if lq == 0 {
		goto mu
	}
	lu = lr
	IA = lq
mv:
	IB = *(*int32)(unsafe.Add(a, uint32(lu)))
	acx = *(*int32)(unsafe.Add(a, uint32(IB)))
	IC = acx + -1
	*(*int32)(unsafe.Add(a, uint32(IB))) = IC
	if IC != 0 {
		goto mw
	}
	Fn367(m, lu)
	a = m.M
mw:
	ID = IA + -1
	if ID != 0 {
		lu = lu + 8
		IA = ID
		goto mv
	}
	Fn1868(m, lr)
	a = m.M
mu:
	IE = *(*int32)(unsafe.Add(a, uint32(aC)+1288))
	acy = *(*int32)(unsafe.Add(a, uint32(IE)))
	IF = acy + -1
	*(*int32)(unsafe.Add(a, uint32(IE))) = IF
	if IF != 0 {
		goto mx
	}
	Fn367(m, aC+1288)
	a = m.M
mx:
	Fn1077(m, aC+584)
	a = m.M
	IG = *(*int32)(unsafe.Add(a, uint32(aC)+1260))
	acz = *(*int32)(unsafe.Add(a, uint32(IG)))
	IH = acz + -1
	*(*int32)(unsafe.Add(a, uint32(IG))) = IH
	if IH != 0 {
		goto my
	}
	Fn367(m, aC+1260)
	a = m.M
my:
	II = *(*int32)(unsafe.Add(a, uint32(aC)+1248))
	acA = *(*int32)(unsafe.Add(a, uint32(II)))
	IJ = acA + -1
	*(*int32)(unsafe.Add(a, uint32(II))) = IJ
	if IJ != 0 {
		goto mz
	}
	Fn367(m, aC+1248)
	a = m.M
mz:
	Fn1107(m, aC+856)
	a = m.M
	acB = *(*int32)(unsafe.Add(a, uint32(aC)+1320))
	if acB != 0 {
		acC = *(*int32)(unsafe.Add(a, uint32(aC)+1324))
		Fn1868(m, acC)
		a = m.M
	}
	IK = *(*int32)(unsafe.Add(a, uint32(aC)+1332))
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	*(*int32)(unsafe.Add(a, uint32(IK))) = IL + -1
	if IL != 1 {
		db = aC
		rJ = ls
		rK = lt
		goto az
	}
	IM = aC
	IN = rI
	IO = ls
	IP = lt
	goto bT
bV:
	Fn1868(m, Is)
	a = m.M
	lp = eW
	Iw = h
mA:
	Ix = *(*int32)(unsafe.Add(a, uint32(lp)))
	acw = *(*int32)(unsafe.Add(a, uint32(Ix)))
	Iy = acw + -1
	*(*int32)(unsafe.Add(a, uint32(Ix))) = Iy
	if Iy != 0 {
		goto mB
	}
	Fn367(m, lp)
	a = m.M
mB:
	Iz = Iw + -1
	if Iz != 0 {
		lp = lp + 8
		Iw = Iz
		goto mA
	}
	Fn1868(m, eW)
	a = m.M
	aC = Ip
	lq = Iq
	lr = Ir
	rI = It
	ls = Iu
	lt = Iv
	goto aA
aB:
	if h == 0 {
		aC = b
		lq = cq
		lr = cz
		rI = eQ
		ls = aE
		lt = cQ
		goto aA
	}
	Ip = b
	Iq = cq
	Ir = cz
	Is = cJ
	It = eQ
	Iu = aE
	Iv = cQ
	goto bV
aC:
	if e0 != 0 {
		Fn1868(m, e2)
		a = m.M
	}
	ack = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if ack != 0 {
		acl = *(*int32)(unsafe.Add(a, uint32(b)+1308))
		Fn1868(m, acl)
		a = m.M
	}
	if rB == 0 {
		goto aB
	}
	rC = b + 1272
	acm = m.G0
	fc = acm - 16
	m.G0 = fc
	H9 = *(*int32)(unsafe.Add(a, uint32(rC)+4))
	Ia = *(*int32)(unsafe.Add(a, uint32(rC)+8))
	if Ia == 0 {
		goto mC
	}
	rD = 0
mD:
	rE = H9 + rD*24
	Ib = *(*int32)(unsafe.Add(a, uint32(rE)+12))
	Ic = *(*int32)(unsafe.Add(a, uint32(rE)+16))
	if Ic == 0 {
		goto mE
	}
	rF = 0
mF:
	lo = Ib + rF<<4
	Id = *(*int32)(unsafe.Add(a, uint32(lo)+12))
	if Id&7 != 0 {
		goto bW
	}
	rG = Id + -8
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = rG
	acn = *(*int32)(unsafe.Add(a, uint32(rG)))
	Ie = acn + -1
	*(*int32)(unsafe.Add(a, uint32(rG))) = Ie
	if Ie != 0 {
		goto bW
	}
	Fn244(m, fc+8)
	a = m.M
bW:
	If = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	Ig = *(*int32)(unsafe.Add(a, uint32(lo)+8))
	if Ig == 0 {
		goto mG
	}
	eC = If
	Ih = Ig
mH:
	aco = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	Ii = 3
	if aco&Ii != Ii {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = 16843009
	acp = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int64)(unsafe.Add(a, uint32(eC))) = 72340172838076673
	g5 = acp ^ 3
	Ij = *(*int32)(unsafe.Add(a, uint32(g5)+12))
	*(*int32)(unsafe.Add(a, uint32(g5)+12)) = Ij + -1
	if Ij != 0 {
		goto bX
	}
	acq = *(*int32)(unsafe.Add(a, uint32(g5)))
	if acq == 0 {
		goto mI
	}
	acr = *(*int32)(unsafe.Add(a, uint32(g5+4)))
	Fn1867(m, acr)
	a = m.M
mI:
	Fn1867(m, g5)
	a = m.M
bX:
	Ik = *(*int32)(unsafe.Add(a, uint32(eC+12)))
	if Ik&7 != 0 {
		goto bY
	}
	rH = Ik + -8
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = rH
	acs = *(*int32)(unsafe.Add(a, uint32(rH)))
	Il = acs + -1
	*(*int32)(unsafe.Add(a, uint32(rH))) = Il
	if Il != 0 {
		goto bY
	}
	Fn244(m, fc+12)
	a = m.M
bY:
	Im = Ih + -1
	if Im != 0 {
		eC = eC + 16
		Ih = Im
		goto mH
	}
mG:
	act = *(*int32)(unsafe.Add(a, uint32(lo)))
	if act == 0 {
		goto mJ
	}
	Fn1867(m, If)
	a = m.M
mJ:
	In = rF + 1
	if In != Ic {
		rF = In
		goto mF
	}
mE:
	acu = *(*int32)(unsafe.Add(a, uint32(rE)+8))
	if acu == 0 {
		goto mK
	}
	Fn1867(m, Ib)
	a = m.M
mK:
	Io = rD + 1
	if Io != Ia {
		rD = Io
		goto mD
	}
mC:
	acv = *(*int32)(unsafe.Add(a, uint32(rC)))
	if acv == 0 {
		goto mL
	}
	Fn1867(m, H9)
	a = m.M
mL:
	m.G0 = fc + 16
	if h == 0 {
		aC = b
		lq = cq
		lr = cz
		rI = eQ
		ls = aE
		lt = cQ
		goto aA
	}
	Fn1868(m, cJ)
	a = m.M
	Ip = b
	Iq = cq
	Ir = cz
	Is = ei
	It = eQ
	Iu = aE
	Iv = cQ
	goto bV
L:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lZ
	rA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(rA)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lZ
	aci = *(*int32)(unsafe.Add(a, uint32(C6)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aci
	ajz = *(*int64)(unsafe.Add(a, uint32(C6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ajz
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = rA
	L3 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = L3
	acj = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	ajA = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(b)+1084)) = L3
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ajA
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = rA
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = acj
	rB = 1
	goto aC
aD:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+1312))
	if ez != 0 {
		goto mM
	}
	ry = 0
	rz = eY
	sH = float64(0)
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ri
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = rz
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ry
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = sH
	ajy = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = ajy
	ab8 = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ab8
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h
	HS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+452)) = uint8(base.B2i32(rg == HS))
	if rf != HS {
		Fn1868(m, rh)
		a = m.M
	}
	ab9 = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if ab9 != 0 {
		aca = *(*int32)(unsafe.Add(a, uint32(b)+1308))
		Fn1868(m, aca)
		a = m.M
	}
	if h == 0 {
		goto mN
	}
	Fn1868(m, cJ)
	a = m.M
	ll = eW
	HT = h
mO:
	HU = *(*int32)(unsafe.Add(a, uint32(ll)))
	acb = *(*int32)(unsafe.Add(a, uint32(HU)))
	HV = acb + -1
	*(*int32)(unsafe.Add(a, uint32(HU))) = HV
	if HV != 0 {
		goto mP
	}
	Fn367(m, ll)
	a = m.M
mP:
	HW = HT + -1
	if HW != 0 {
		ll = ll + 8
		HT = HW
		goto mO
	}
	Fn1868(m, eW)
	a = m.M
mN:
	if cq == 0 {
		goto mQ
	}
	lm = cz
	HX = cq
mR:
	HY = *(*int32)(unsafe.Add(a, uint32(lm)))
	acc = *(*int32)(unsafe.Add(a, uint32(HY)))
	HZ = acc + -1
	*(*int32)(unsafe.Add(a, uint32(HY))) = HZ
	if HZ != 0 {
		goto mS
	}
	Fn367(m, lm)
	a = m.M
mS:
	H0 = HX + -1
	if H0 != 0 {
		lm = lm + 8
		HX = H0
		goto mR
	}
	Fn1868(m, cz)
	a = m.M
mQ:
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	acd = *(*int32)(unsafe.Add(a, uint32(H1)))
	H2 = acd + -1
	*(*int32)(unsafe.Add(a, uint32(H1))) = H2
	if H2 != 0 {
		goto mT
	}
	Fn367(m, b+1288)
	a = m.M
mT:
	Fn1077(m, b+584)
	a = m.M
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+1260))
	ace = *(*int32)(unsafe.Add(a, uint32(H3)))
	H4 = ace + -1
	*(*int32)(unsafe.Add(a, uint32(H3))) = H4
	if H4 != 0 {
		goto mU
	}
	Fn367(m, b+1260)
	a = m.M
mU:
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+1248))
	acf = *(*int32)(unsafe.Add(a, uint32(H5)))
	H6 = acf + -1
	*(*int32)(unsafe.Add(a, uint32(H5))) = H6
	if H6 != 0 {
		goto mV
	}
	Fn367(m, b+1248)
	a = m.M
mV:
	Fn1107(m, b+856)
	a = m.M
	acg = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if acg != 0 {
		ach = *(*int32)(unsafe.Add(a, uint32(b)+1324))
		Fn1868(m, ach)
		a = m.M
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+1332))
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)))
	*(*int32)(unsafe.Add(a, uint32(H7))) = H8 + -1
	if H8 == 1 {
		IM = b
		IN = eQ
		IO = aE
		IP = cQ
		goto bT
	}
	db = b
	rJ = aE
	rK = cQ
	goto az
b0:
	abq = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	*(*int32)(unsafe.Add(a, uint32(jX)+8)) = abq
	ajt = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(jX))) = ajt
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(c4)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lZ
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = qU
	*(*int64)(unsafe.Add(a, uint32(b)+1084)) = 17179869184
	Fn1124(m, b+1272, b+384, jW, wM)
	a = m.M
	abr = *(*int32)(unsafe.Add(a, uint32(b)+1332))
	abs = 1
	*(*uint8)(unsafe.Add(a, uint32(abr)+8)) = uint8(abs)
	abt = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = abt
	aju = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aju
	gR = b + 336
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1308))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+1312))
	if ev == qU {
		goto mW
	}
	FW = ev & 3
	FX = 0
	if uint32(ev) < 4 {
		F2 = FX
		F3 = FX
		goto mX
	}
	FY = 0
	FZ = FY
	F0 = FY
	e9 = bq
mY:
	abu = *(*int32)(unsafe.Add(a, uint32(e9+12)))
	abv = *(*int32)(unsafe.Add(a, uint32(e9+8)))
	F1 = 4
	abw = *(*int32)(unsafe.Add(a, uint32(e9+F1)))
	abx = *(*int32)(unsafe.Add(a, uint32(e9)))
	qV = abu + (abv + (abw + (abx + F0)))
	qW = FZ + F1
	if ev&536870908 != qW {
		FZ = qW
		F0 = qV
		e9 = e9 + 16
		goto mY
	}
	if FW == 0 {
		F8 = qV
		goto mZ
	}
	F2 = qW
	F3 = qV
mX:
	F4 = FW
	F5 = F3
	qX = bq + F2<<2
m0:
	aby = *(*int32)(unsafe.Add(a, uint32(qX)))
	F6 = aby + F5
	F7 = F4 + -1
	if F7 != 0 {
		F4 = F7
		F5 = F6
		qX = qX + 4
		goto m0
	}
	F8 = F6
mZ:
	if ev != 1 {
		goto m1
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	GJ = F9
	GK = F9
m2:
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = GK
	*(*int32)(unsafe.Add(a, uint32(gR)+8)) = GJ
	*(*float64)(unsafe.Add(a, uint32(gR))) = base.F64_div(base.F64_convert_i32_u(F8), base.F64_convert_i32_u(ev))
m3:
	GL = *(*int32)(unsafe.Add(a, uint32(b)+1328))
	if GL == 0 {
		goto b1
	}
	GM = *(*int32)(unsafe.Add(a, uint32(b)+1324))
	GN = GL << 2
	k1 = GM
	GO = GN
m4:
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	if uint32(h) <= uint32(k2) {
		goto m5
	}
	abG = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+k2))))
	if abG == 1 {
		goto m6
	}
	GP = GO + -4
	if GP == 0 {
		goto b1
	}
	k1 = k1 + 4
	GO = GP
	goto m4
m7:
	Fn34(m, 4, CP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m8:
	Fn34(m, 4, jV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m9:
	Fn34(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gZ:
	Zm = *(*int32)(unsafe.Add(a, uint32(b)+844))
	CP = h << 3
	pE = Fn1865(m, CP)
	a = m.M
	if pE == 0 {
		goto m7
	}
	pF = Zm
	pG = pE
	CQ = h
na:
	Fn694(m, b+80, b+856, pF)
	a = m.M
	aje = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(pG))) = aje
	CR = CQ + -1
	if CR != 0 {
		pF = pF + 40
		pG = pG + 8
		CQ = CR
		goto na
	}
	jV = h << 2
	CS = 1
	if jV != 0 {
		goto nb
	}
	gs = 0
b2:
	gt = Fn1865(m, gs)
	a = m.M
	if gt == 0 {
		goto aE
	}
	Zn = int32(*(*uint8)(unsafe.Add(a, uint32(gt+-4))))
	if Zn&3 == 0 {
		goto aE
	}
	if gs == 0 {
		goto aE
	}
	base.MemoryFill(m, gt, int32(0), gs)
aE:
	if gt == 0 {
		goto m8
	}
	CV = 1
	if h != 0 {
		goto nc
	}
	gu = 0
b3:
	gv = Fn1865(m, gu)
	a = m.M
	if gv == 0 {
		goto aF
	}
	Zo = int32(*(*uint8)(unsafe.Add(a, uint32(gv+-4))))
	if Zo&3 == 0 {
		goto aF
	}
	if gu == 0 {
		goto aF
	}
	base.MemoryFill(m, gv, int32(0), gu)
aF:
	if gv == 0 {
		goto m9
	}
	eW = pE
	cJ = gv
	ei = gt
	goto g0
nb:
	LR = base.I64_extend_i32_u(jV) * base.I64_extend_i32_u(CS)
	CT = base.I32_wrap_i64(LR)
	if uint32(CS|jV) < 65536 {
		gs = CT
		goto b2
	}
	if base.I32_wrap_i64(int64(uint64(LR)>>32)) != 0 {
		goto nd
	}
	CU = CT
ne:
	gs = CU
	goto b2
nd:
	CU = -1
	goto ne
nc:
	LS = base.I64_extend_i32_u(h) * base.I64_extend_i32_u(CV)
	CW = base.I32_wrap_i64(LS)
	if uint32(CV|h) < 65536 {
		gu = CW
		goto b3
	}
	if base.I32_wrap_i64(int64(uint64(LS)>>32)) != 0 {
		goto nf
	}
	CX = CW
ng:
	gu = CX
	goto b3
nf:
	CX = -1
	goto ng
g1:
	if pH != 0 {
		goto nh
	}
	CZ = 0
	C0 = 8
ni:
	C1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1280)) = C1
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = C0
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = CZ
	C2 = 4
	if eX == C1 {
		C5 = C2
		goto nj
	}
	C3 = eX << 2
	C4 = Fn1865(m, C3)
	a = m.M
	if C4 == 0 {
		goto nk
	}
	C5 = C4
nj:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+1308)) = C5
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = eX
	if E == eY {
		rf = eY
		rg = eY
		rh = C2
		ri = eY
		goto aD
	}
	C6 = b + 1096
	eZ = b + 1084
	C7 = 1
	if uint32(C7) < uint32(av) {
		goto nl
	}
	jW = C7
nm:
	C8 = 1
	jX = b + 392
	pI = 0
	pJ = pI
	e0 = pI
	e1 = pI
	e2 = 4
	ej = C8
nn:
	Zp = *(*int32)(unsafe.Add(a, uint32(b)+1332))
	Zq = int32(*(*uint8)(unsafe.Add(a, uint32(Zp)+8)))
	if Zq != 0 {
		goto no
	}
	pK = b + 1220
	Zr = m.G0
	P = Zr - 48
	m.G0 = P
	Zs = *(*int32)(unsafe.Add(a, uint32(pK)))
	C9 = Zs + 1
	*(*int32)(unsafe.Add(a, uint32(pK))) = C9
	Zt = *(*int32)(unsafe.Add(a, uint32(pK)+4))
	Fn409(m, P, C9, Zt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = 1136632
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = P + 28
	Da = Fn442(m, P, P+40)
	a = m.M
	if Da != 0 {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = P + 28
	Fn1676(m, P+32, P+40, 1096788, 3)
	a = m.M
	Zu = int32(*(*uint8)(unsafe.Add(a, uint32(P)+32)))
	if Zu != 255 {
		goto nq
	}
	Fn386(m, P)
	a = m.M
	m.G0 = P + 48
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if h == 0 {
		goto b4
	}
	if h == 0 {
		goto b4
	}
	base.MemoryFill(m, cJ, int32(0), h)
b4:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Zv = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if Zv != 0 {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = -1
	Db = 16
	gw = e3 + Db
	Zw = m.G0
	jY = Zw - Db
	m.G0 = jY
	Zx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+80)))
	if Zx == 0 {
		goto b5
	}
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+32)))
	if Dc == 0 {
		goto aG
	}
	Dd = 3
	if Dc&Dd != Dd {
		goto aG
	}
	pL = e3 + 48
	*(*int32)(unsafe.Add(a, uint32(pL)+8)) = 16843009
	Zy = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int64)(unsafe.Add(a, uint32(pL))) = 72340172838076673
	gx = Zy ^ 3
	De = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	*(*int32)(unsafe.Add(a, uint32(gx)+12)) = De + -1
	if De != 0 {
		goto aG
	}
	Zz = *(*int32)(unsafe.Add(a, uint32(gx)))
	if Zz == 0 {
		goto ns
	}
	ZA = *(*int32)(unsafe.Add(a, uint32(gx+4)))
	Fn1867(m, ZA)
	a = m.M
ns:
	Fn1867(m, gx)
	a = m.M
aG:
	Df = 0
	*(*uint8)(unsafe.Add(a, uint32(gw)+32)) = uint8(Df)
	Dg = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	if Dg == Df {
		goto b5
	}
	pM = *(*int32)(unsafe.Add(a, uint32(gw)))
	ajg = *(*int64)(unsafe.Add(a, uint32(pM)))
	pN = pM
	pO = pM + 8
	Dh = Dg
	r4 = (ajg ^ -1) & -9187201950435737472
nt:
	if r4 != 0 {
		pQ = pN
		Dl = pO
		l0 = r4
		goto nu
	}
	Di = pN
	pP = pO
nv:
	Dj = pP + 8
	Dk = Di + -160
	ajh = *(*int64)(unsafe.Add(a, uint32(pP)))
	LT = -9187201950435737472
	LU = ajh & LT
	if LU == LT {
		Di = Dk
		pP = Dj
		goto nv
	}
	pQ = Dk
	Dl = Dj
	l0 = LU ^ -9187201950435737472
nu:
	Dm = 0
	Dn = pQ + (Dm-int32(uint32(base.I32_wrap_i64(base.I64_ctz(l0)))>>3))*20
	Do = Dn + -8
	ZB = *(*int32)(unsafe.Add(a, uint32(Do)))
	if ZB == Dm {
		goto aH
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(Dn+-4)))
	if Dp&7 != 0 {
		goto aH
	}
	pR = Dp + -8
	ZC = *(*int32)(unsafe.Add(a, uint32(pR)))
	Dq = ZC + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = Dq
	*(*int32)(unsafe.Add(a, uint32(jY)+12)) = pR
	if Dq != 0 {
		goto aH
	}
	Fn244(m, jY+12)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(Do))) = 0
	Dr = Dh + -1
	if Dr != 0 {
		pN = pQ
		pO = Dl
		Dh = Dr
		r4 = (l0 + -1) & l0
		goto nt
	}
b5:
	m.G0 = jY + 16
	ZD = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	Ds = 1
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = ZD + Ds
	ZE = *(*int32)(unsafe.Add(a, uint32(b)+1248))
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+1252))
	ZF = *(*int32)(unsafe.Add(a, uint32(Dt)+8))
	ZG = *(*int32)(unsafe.Add(a, uint32(Dt)+20))
	m.T0[ZG].(func(*base.Module, int32, int32, int32))(m, b+72, ZE+(ZF+-1)&-8+8, b+1064)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ZH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ZH&Ds == 0 {
		goto nw
	}
	ln = jZ
	goto L
nh:
	CY = Fn1865(m, pH)
	a = m.M
	if CY != 0 {
		goto nx
	}
	Fn34(m, 8, pH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nx:
	CZ = eX
	C0 = CY
	goto ni
nk:
	Fn34(m, 4, C3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nl:
	jW = av
	goto nm
ny:
	abo = m.G0
	c8 = abo - 32
	m.G0 = c8
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = 1095548
	abp = 1
	*(*uint16)(unsafe.Add(a, uint32(c8)+28)) = uint16(abp)
	*(*int32)(unsafe.Add(a, uint32(c8)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = c8 + 12
	Fn1631(m, c8+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nr:
	abn = m.G0
	kL = abn - 16
	m.G0 = kL
	*(*int64)(unsafe.Add(a, uint32(kL))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(kL+15)
	Fn92(m, 1050220, kL, 1100784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nz:
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nA:
	abl = m.G0
	c7 = abl - 32
	m.G0 = c7
	*(*int32)(unsafe.Add(a, uint32(c7)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = 1095548
	abm = 1
	*(*uint16)(unsafe.Add(a, uint32(c7)+28)) = uint16(abm)
	*(*int32)(unsafe.Add(a, uint32(c7)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(c7)+20)) = c7 + 12
	Fn1631(m, c7+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nB:
	abk = m.G0
	c6 = abk - 32
	m.G0 = c6
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = pZ
	LY = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c6)+24)) = LY | base.I64_extend_i32_u(c6+8)
	*(*int64)(unsafe.Add(a, uint32(c6)+16)) = LY | base.I64_extend_i32_u(c6+12)
	Fn92(m, 1048832, c6+16, 1105424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nC:
	abi = m.G0
	c5 = abi - 32
	m.G0 = c5
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = 1095548
	abj = 1
	*(*uint16)(unsafe.Add(a, uint32(c5)+28)) = uint16(abj)
	*(*int32)(unsafe.Add(a, uint32(c5)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(c5)+20)) = c5 + 12
	Fn1631(m, c5+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nD:
	if ek != DI {
		goto b6
	}
	kv = b + 1304
	aaX = m.G0
	er = aaX - 16
	m.G0 = er
	qC = 4
	E5 = *(*int32)(unsafe.Add(a, uint32(kv)))
	aaY = *(*int32)(unsafe.Add(a, uint32(kv)+4))
	E6 = E5 << 1
	if uint32(qC) < uint32(E6) {
		goto nE
	}
	qD = qC
nF:
	E7 = 4
	Fn433(m, er+qC, E5, aaY, qD, E7, E7)
	a = m.M
	aaZ = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if aaZ != 1 {
		goto nG
	}
	aa0 = *(*int32)(unsafe.Add(a, uint32(er)+8))
	aa1 = *(*int32)(unsafe.Add(a, uint32(er)+12))
	Fn27(m, aa0, aa1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nH:
	gD = b + 336
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+1308))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+1312))
	if eo == 0 {
		goto nI
	}
	Eg = eo & 3
	Eh = 0
	if uint32(eo) < 4 {
		Em = Eh
		En = Eh
		goto nJ
	}
	Ei = 0
	Ej = Ei
	Ek = Ei
	e7 = a1
nK:
	aaJ = *(*int32)(unsafe.Add(a, uint32(e7+12)))
	aaK = *(*int32)(unsafe.Add(a, uint32(e7+8)))
	El = 4
	aaL = *(*int32)(unsafe.Add(a, uint32(e7+El)))
	aaM = *(*int32)(unsafe.Add(a, uint32(e7)))
	qm = aaJ + (aaK + (aaL + (aaM + Ek)))
	qn = Ej + El
	if eo&536870908 != qn {
		Ej = qn
		Ek = qm
		e7 = e7 + 16
		goto nK
	}
	if Eg == 0 {
		Es = qm
		goto nL
	}
	Em = qn
	En = qm
nJ:
	Eo = Eg
	Ep = En
	qo = a1 + Em<<2
nM:
	aaN = *(*int32)(unsafe.Add(a, uint32(qo)))
	Eq = aaN + Ep
	Er = Eo + -1
	if Er != 0 {
		Eo = Er
		Ep = Eq
		qo = qo + 4
		goto nM
	}
	Es = Eq
nL:
	if eo != 1 {
		goto nN
	}
	Et = *(*int32)(unsafe.Add(a, uint32(a1)))
	E3 = Et
	E4 = Et
nO:
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = E4
	*(*int32)(unsafe.Add(a, uint32(gD)+8)) = E3
	*(*float64)(unsafe.Add(a, uint32(gD))) = base.F64_div(base.F64_convert_i32_u(Es), base.F64_convert_i32_u(eo))
nP:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ej
	qB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+452)) = uint8(qB)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ke
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h
	ajn = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ajn
	ajo = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ajo
	ajp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = ajp
	aaV = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aaV
	aaW = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aaW == qB {
		goto aB
	}
	Fn1868(m, a1)
	a = m.M
	goto aB
nQ:
	rf = qj
	rg = qk
	rh = ql
	ri = E
	goto aD
nw:
	if jZ&7 != 2 {
		goto ny
	}
	gy = 0
	Du = base.B2i32(uint32(jZ) < 8)
	if uint32(jZ) < 8 {
		e6 = gy
		c4 = Du
		goto o
	}
	if aT == -1 {
		e6 = gy
		c4 = Du
		goto o
	}
	gz = h
	pS = 1
nR:
	cw = b + 1064
	ZI = m.G0
	e4 = ZI - 16
	m.G0 = e4
	cK = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	ZJ = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if ZJ != 0 {
		goto nS
	}
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = -1
	Dv = cK + 16
	Fn733(m, Dv)
	a = m.M
	Dw = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	Dx = Dw + 1
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = Dx
	if 2147483647 <= uint32(Dx) {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = Dw + 2
	ZK = Fn741(m, Dv)
	a = m.M
	ZL = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = ZL + -1
	ZM = *(*int32)(unsafe.Add(a, uint32(cw)+40))
	*(*int32)(unsafe.Add(a, uint32(cw)+40)) = 0
	aji = *(*int64)(unsafe.Add(a, uint32(cw)+32))
	*(*int64)(unsafe.Add(a, uint32(cw)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = ZM
	*(*int64)(unsafe.Add(a, uint32(e4))) = aji
	pT = *(*int32)(unsafe.Add(a, uint32(cw)+28))
	ZN = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	if pT != ZN {
		e5 = cK
		goto nU
	}
	Fn776(m, b+1084)
	a = m.M
	ZO = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	e5 = ZO
nU:
	*(*int32)(unsafe.Add(a, uint32(cw)+28)) = pT + 1
	ZP = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	pU = ZP + pT<<4
	ajj = *(*int64)(unsafe.Add(a, uint32(e4)))
	*(*int64)(unsafe.Add(a, uint32(pU))) = ajj
	ZQ = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	*(*int32)(unsafe.Add(a, uint32(pU)+8)) = ZQ
	*(*int32)(unsafe.Add(a, uint32(pU)+12)) = ZK
	ZR = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if ZR == 0 {
		goto nV
	}
	Fn126(m, 1094076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
no:
	rf = e0
	rg = e1
	rh = e2
	ri = ej + -1
	goto aD
nq:
	ajf = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = ajf
	Fn131(m, 1097549, 27, P+40, 1096996, 1097576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
np:
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = Da
	Fn131(m, 1097592, 34, P+40, 1093232, 1097628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	DI = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+1312))
	DJ = *(*int32)(unsafe.Add(a, uint32(b)+1092))
	if DJ == 0 {
		goto nD
	}
	if ek != DI {
		goto b7
	}
	j6 = b + 1304
	aac = m.G0
	el = aac - 16
	m.G0 = el
	p1 = 4
	DK = *(*int32)(unsafe.Add(a, uint32(j6)))
	aad = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	DL = DK << 1
	if uint32(p1) < uint32(DL) {
		goto nW
	}
	p2 = p1
nX:
	DM = 4
	Fn433(m, el+p1, DK, aad, p2, DM, DM)
	a = m.M
	aae = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if aae != 1 {
		goto nY
	}
	aaf = *(*int32)(unsafe.Add(a, uint32(el)+8))
	aag = *(*int32)(unsafe.Add(a, uint32(el)+12))
	Fn27(m, aaf, aag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nZ:
	e6 = gy
	c4 = pX
	goto o
n0:
	if h == 0 {
		gA = gz
		goto C
	}
	if gz == 0 {
		gA = gz
		goto C
	}
	pV = 0
	j0 = eW
	j1 = ei
	j2 = gz
n1:
	j3 = pV + 1
	Dz = cJ + pV
	ZT = int32(*(*uint8)(unsafe.Add(a, uint32(Dz))))
	if ZT != 0 {
		goto n2
	}
	ZU = *(*int32)(unsafe.Add(a, uint32(j0)))
	DA = *(*int32)(unsafe.Add(a, uint32(j0+4)))
	ZV = *(*int32)(unsafe.Add(a, uint32(DA)+8))
	ZW = *(*int32)(unsafe.Add(a, uint32(DA)+20))
	m.T0[ZW].(func(*base.Module, int32, int32, int32))(m, b+64, ZU+(ZV+-1)&-8+8, b+1064)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ZX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ZX&1 != 0 {
		ln = pW
		goto L
	}
	if pW&7 != 2 {
		goto n3
	}
	if 7 < uint32(pW) {
		goto n4
	}
n2:
	if uint32(h) <= uint32(j3) {
		gA = j2
		goto C
	}
	DC = j2
n5:
	if h != j3 {
		pV = j3
		j0 = j0 + 8
		j1 = j1 + 4
		j2 = DC
		goto n1
	}
	Z1 = m.G0
	c3 = Z1 - 32
	m.G0 = c3
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = h
	LV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c3)+24)) = LV | base.I64_extend_i32_u(c3+8)
	*(*int64)(unsafe.Add(a, uint32(c3)+16)) = LV | base.I64_extend_i32_u(c3+12)
	Fn92(m, 1048832, c3+16, 1105360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nV:
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = -1
	Dy = 16
	Fn696(m, e5+Dy)
	a = m.M
	ZS = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = ZS + 1
	m.G0 = e4 + Dy
	goto n0
nS:
	Fn126(m, 1094092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nT:
	Fn128(m, 1094060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Z2 = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	DD = *(*int32)(unsafe.Add(a, uint32(b)+1292))
	Z3 = *(*int32)(unsafe.Add(a, uint32(DD)+8))
	Z4 = *(*int32)(unsafe.Add(a, uint32(DD)+20))
	m.T0[Z4].(func(*base.Module, int32, int32, int32))(m, b+56, Z2+(Z3+-1)&-8+8, b+1064)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Z5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z5&1 != 0 {
		ln = j5
		goto L
	}
	if j5&7 != 2 {
		goto nC
	}
	pX = base.B2i32(uint32(j5) < 8)
	if uint32(j5) < 8 {
		e6 = gy
		c4 = pX
		goto o
	}
	if e1 != 0 {
		goto aI
	}
	DE = *(*int32)(unsafe.Add(a, uint32(b)+1328))
	if DE == 0 {
		goto aI
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(b)+1324))
	pY = Z6
	DF = DE << 2
n6:
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	if uint32(h) <= uint32(pZ) {
		goto nB
	}
	Z7 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+pZ))))
	if Z7 != 0 {
		goto n7
	}
	DG = DF + -4
	if DG == 0 {
		goto aI
	}
	pY = pY + 4
	DF = DG
	goto n6
n3:
	ZZ = m.G0
	c2 = ZZ - 32
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = 1095548
	Z0 = 1
	*(*uint16)(unsafe.Add(a, uint32(c2)+28)) = uint16(Z0)
	*(*int32)(unsafe.Add(a, uint32(c2)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(c2)+20)) = c2 + 12
	Fn1631(m, c2+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n4:
	DB = 1
	*(*uint8)(unsafe.Add(a, uint32(Dz))) = uint8(DB)
	ZY = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = ZY + DB
	j4 = j2 + -1
	if j4 == 0 {
		gA = j4
		goto C
	}
	if uint32(j3) < uint32(h) {
		DC = j4
		goto n5
	}
	gA = j4
	goto C
aI:
	if pS == aT+C8 {
		e6 = gy
		c4 = pX
		goto o
	}
	Z8 = *(*int32)(unsafe.Add(a, uint32(b)+1260))
	DH = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	Z9 = *(*int32)(unsafe.Add(a, uint32(DH)+8))
	aaa = *(*int32)(unsafe.Add(a, uint32(DH)+20))
	m.T0[aaa].(func(*base.Module, int32, int32, int32))(m, b+48, Z8+(Z9+-1)&-8+8, b+1064)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aab&1 != 0 {
		ln = p0
		goto L
	}
	if p0&7 != 2 {
		goto nA
	}
	if 7 < uint32(p0) {
		gz = gA
		pS = pS + 1
		goto nR
	}
	goto nZ
n7:
	e6 = 1
	c4 = 0
	goto o
b7:
	aai = *(*int32)(unsafe.Add(a, uint32(b)+1308))
	*(*int32)(unsafe.Add(a, uint32(aai+ek<<2))) = DJ
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = ek + 1
	if e6 == 0 {
		goto n8
	}
	DN = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1280)) = p3
	if DN == p3 {
		goto b0
	}
	aaj = *(*int32)(unsafe.Add(a, uint32(b)+1276))
	p4 = p3
n9:
	p5 = aaj + p4*24
	DO = *(*int32)(unsafe.Add(a, uint32(p5)+12))
	DP = *(*int32)(unsafe.Add(a, uint32(p5)+16))
	if DP == 0 {
		goto oa
	}
	p6 = 0
ob:
	j7 = DO + p6<<4
	DQ = *(*int32)(unsafe.Add(a, uint32(j7)+12))
	if DQ&7 != 0 {
		goto b8
	}
	p7 = DQ + -8
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = p7
	aak = *(*int32)(unsafe.Add(a, uint32(p7)))
	DR = aak + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = DR
	if DR != 0 {
		goto b8
	}
	Fn244(m, b+384)
	a = m.M
b8:
	DS = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	DT = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	if DT == 0 {
		goto oc
	}
	em = DS
	DU = DT
od:
	aal = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	DV = 3
	if aal&DV != DV {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = 16843009
	aam = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(em))) = 72340172838076673
	gB = aam ^ 3
	DW = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = DW + -1
	if DW != 0 {
		goto b9
	}
	aan = *(*int32)(unsafe.Add(a, uint32(gB)))
	if aan != 0 {
		aao = *(*int32)(unsafe.Add(a, uint32(gB+4)))
		Fn1868(m, aao)
		a = m.M
	}
	Fn1868(m, gB)
	a = m.M
b9:
	DX = *(*int32)(unsafe.Add(a, uint32(em+12)))
	if DX&7 != 0 {
		goto ca
	}
	p8 = DX + -8
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = p8
	aap = *(*int32)(unsafe.Add(a, uint32(p8)))
	DY = aap + -1
	*(*int32)(unsafe.Add(a, uint32(p8))) = DY
	if DY != 0 {
		goto ca
	}
	Fn244(m, b+384)
	a = m.M
ca:
	DZ = DU + -1
	if DZ != 0 {
		em = em + 16
		DU = DZ
		goto od
	}
oc:
	aaq = *(*int32)(unsafe.Add(a, uint32(j7)))
	if aaq != 0 {
		Fn1868(m, DS)
		a = m.M
	}
	D0 = p6 + 1
	if D0 != DP {
		p6 = D0
		goto ob
	}
oa:
	aar = *(*int32)(unsafe.Add(a, uint32(p5)+8))
	if aar != 0 {
		Fn1868(m, DO)
		a = m.M
	}
	D1 = p4 + 1
	if D1 == DN {
		goto b0
	}
	p4 = D1
	goto n9
nW:
	p2 = DL
	goto nX
nY:
	aah = *(*int32)(unsafe.Add(a, uint32(el)+8))
	*(*int32)(unsafe.Add(a, uint32(j6))) = p2
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = aah
	m.G0 = el + 16
	goto b7
n8:
	aas = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	*(*int32)(unsafe.Add(a, uint32(jX)+8)) = aas
	ajk = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(jX))) = ajk
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(c4)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lZ
	D2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = D2
	*(*int64)(unsafe.Add(a, uint32(b)+1084)) = 17179869184
	Fn1124(m, b+1272, b+384, jW, wM)
	a = m.M
	if c4 == D2 {
		Ef = pJ
		qj = e0
		qk = e1
		ql = e2
		goto oe
	}
	if e1 == 0 {
		goto of
	}
	kd = e0
	ke = e2
	kf = pJ
cb:
	Ee = e1 + 1
	if uint32(jW) <= uint32(Ee) {
		goto nH
	}
	Ef = kf
	qj = kd
	qk = Ee
	ql = ke
oe:
	if base.B2i32(ej == E) == 0 {
		pJ = Ef
		e0 = qj
		e1 = qk
		e2 = ql
		ej = ej + 1
		goto nn
	}
	goto nQ
of:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = p9
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cz + cq<<3
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b + 1064
	Fn1130(m, b+40, b+336)
	a = m.M
	aat = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aat != 1 {
		ka = p9
		kb = 4
		kc = p9
		goto aJ
	}
	aau = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gC = Fn1865(m, 16)
	a = m.M
	if gC == 0 {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = aau
	qa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = qa
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = gC
	D3 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = D3
	ajl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ajl
	ajm = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ajm
	Fn1130(m, b+32, b+384)
	a = m.M
	aav = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aav != qa {
		ka = D3
		kb = gC
		kc = qa
		goto aJ
	}
	aaw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D4 = 4
	qb = D4
	D5 = aaw
	D6 = gC
	j8 = D4
	qc = 1
og:
	if qc != j8 {
		qh = D6
		Ec = j8
		goto cc
	}
	j9 = b + 1232
	D7 = 1
	D8 = 4
	aax = m.G0
	en = aax - 16
	m.G0 = en
	qd = D7 + j8
	if uint32(D7) <= uint32(qd) {
		goto oh
	}
	D9 = 0
	Fn27(m, D9, D9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if e0 == 0 {
		kd = ka
		ke = kb
		kf = kc
		goto cb
	}
	Fn1868(m, e2)
	a = m.M
	kd = ka
	ke = kb
	kf = kc
	goto cb
oi:
	aaH = *(*int32)(unsafe.Add(a, uint32(b)+1236))
	aaI = *(*int32)(unsafe.Add(a, uint32(b)+1232))
	ka = aaI
	kb = aaH
	kc = qi
	goto aJ
cc:
	*(*int32)(unsafe.Add(a, uint32(qh+qb))) = D5
	Ed = 1
	qi = qc + Ed
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = qi
	Fn1130(m, b+24, b+384)
	a = m.M
	aaF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aaG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aaG&Ed != 0 {
		qb = qb + 4
		D5 = aaF
		D6 = qh
		j8 = Ec
		qc = qi
		goto og
	}
	goto oi
oj:
	aaD = *(*int32)(unsafe.Add(a, uint32(b)+1232))
	aaE = *(*int32)(unsafe.Add(a, uint32(b)+1236))
	qh = aaE
	Ec = aaD
	goto cc
oh:
	qe = 4
	Ea = *(*int32)(unsafe.Add(a, uint32(j9)))
	aay = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	Eb = Ea << 1
	if uint32(qd) < uint32(Eb) {
		goto ok
	}
	qf = qd
ol:
	if uint32(qf) < uint32(qe) {
		goto om
	}
	qg = qf
on:
	Fn1145(m, en+qe, Ea, aay, qg, D8, D8)
	a = m.M
	aaz = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if aaz != 1 {
		goto oo
	}
	aaA = *(*int32)(unsafe.Add(a, uint32(en)+8))
	aaB = *(*int32)(unsafe.Add(a, uint32(en)+12))
	Fn27(m, aaA, aaB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ok:
	qf = Eb
	goto ol
om:
	qg = qe
	goto on
oo:
	aaC = *(*int32)(unsafe.Add(a, uint32(en)+8))
	*(*int32)(unsafe.Add(a, uint32(j9))) = qg
	*(*int32)(unsafe.Add(a, uint32(j9)+4)) = aaC
	m.G0 = en + 16
	goto oj
nI:
	LW = 0
	*(*int64)(unsafe.Add(a, uint32(gD)+8)) = LW
	*(*int64)(unsafe.Add(a, uint32(gD))) = LW
	goto nP
nN:
	Eu = 1073741823
	gE = eo + Eu
	Ev = 3
	qp = gE & Ev
	kg = *(*int32)(unsafe.Add(a, uint32(a1)))
	Ew = gE&Eu + -1
	if uint32(Ew) < uint32(Ev) {
		EF = a1
		EG = kg
		EH = 0
		goto op
	}
	ep = a1 + 16
	Ex = a1
	kh = kg
	Ey = 0
oq:
	qq = *(*int32)(unsafe.Add(a, uint32(ep)))
	Ez = ep + -4
	qr = *(*int32)(unsafe.Add(a, uint32(Ez)))
	EA = ep + -8
	qs = *(*int32)(unsafe.Add(a, uint32(EA)))
	EB = ep + -12
	qt = *(*int32)(unsafe.Add(a, uint32(EB)))
	if uint32(kh) < uint32(qt) {
		goto or
	}
	ki = kh
os:
	if uint32(ki) < uint32(qs) {
		goto ot
	}
	kj = ki
ou:
	if uint32(kj) < uint32(qr) {
		goto ov
	}
	kk = kj
ow:
	if uint32(kk) < uint32(qq) {
		goto ox
	}
	qu = kk
oy:
	if uint32(qt) < uint32(kh) {
		goto oz
	}
	EC = EB
oA:
	if uint32(qs) < uint32(ki) {
		goto oB
	}
	ED = EA
oC:
	if uint32(qr) < uint32(kj) {
		goto oD
	}
	EE = Ez
oE:
	if uint32(qq) < uint32(kk) {
		goto oF
	}
	kl = ep
oG:
	qv = Ey + 4
	if gE&1073741820 != qv {
		ep = ep + 16
		Ex = kl
		kh = qu
		Ey = qv
		goto oq
	}
	if qp == 0 {
		EM = kl
		goto oH
	}
	EF = kl
	EG = qu
	EH = qv
op:
	km = EH<<2 + a1 + 4
	EI = EF
	kn = EG
	EJ = qp
oI:
	qw = *(*int32)(unsafe.Add(a, uint32(km)))
	if uint32(qw) < uint32(kn) {
		goto oJ
	}
	qx = km
oK:
	if uint32(kn) < uint32(qw) {
		goto oL
	}
	EK = kn
oM:
	EL = EJ + -1
	if EL != 0 {
		km = km + 4
		EI = qx
		kn = EK
		EJ = EL
		goto oI
	}
	EM = qx
oH:
	if 3 <= uint32(Ew) {
		goto oN
	}
	EV = a1
	EW = kg
	EX = 0
oO:
	EY = qp
	EZ = EV
	gJ = EW
	kt = EX<<2 + a1 + 4
oP:
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	aaS = base.B2i32(uint32(ku) < uint32(gJ))
	if uint32(ku) < uint32(gJ) {
		goto oQ
	}
	E0 = gJ
oR:
	if uint32(ku) < uint32(gJ) {
		goto oS
	}
	qA = EZ
oT:
	E1 = EY + -1
	if E1 != 0 {
		EY = E1
		EZ = qA
		gJ = E0
		kt = kt + 4
		goto oP
	}
	E2 = qA
oU:
	aaT = *(*int32)(unsafe.Add(a, uint32(EM)))
	aaU = *(*int32)(unsafe.Add(a, uint32(E2)))
	E3 = aaT
	E4 = aaU
	goto nO
or:
	ki = qt
	goto os
ot:
	kj = qs
	goto ou
ov:
	kk = qr
	goto ow
ox:
	qu = qq
	goto oy
oz:
	EC = Ex
	goto oA
oB:
	ED = EC
	goto oC
oD:
	EE = ED
	goto oE
oF:
	kl = EE
	goto oG
oJ:
	qx = EI
	goto oK
oL:
	EK = qw
	goto oM
oN:
	EN = a1
	gF = kg
	EO = 0
	eq = a1 + 16
oV:
	ko = *(*int32)(unsafe.Add(a, uint32(eq)))
	EP = eq + -4
	kp = *(*int32)(unsafe.Add(a, uint32(EP)))
	EQ = eq + -8
	kq = *(*int32)(unsafe.Add(a, uint32(EQ)))
	ER = eq + -12
	kr = *(*int32)(unsafe.Add(a, uint32(ER)))
	aaO = base.B2i32(uint32(kr) < uint32(gF))
	if uint32(kr) < uint32(gF) {
		goto oW
	}
	gG = gF
oX:
	aaP = base.B2i32(uint32(kq) < uint32(gG))
	if uint32(kq) < uint32(gG) {
		goto oY
	}
	gH = gG
oZ:
	aaQ = base.B2i32(uint32(kp) < uint32(gH))
	if uint32(kp) < uint32(gH) {
		goto o0
	}
	gI = gH
o1:
	aaR = base.B2i32(uint32(ko) < uint32(gI))
	if uint32(ko) < uint32(gI) {
		goto o2
	}
	qy = gI
o3:
	if uint32(kr) < uint32(gF) {
		goto o4
	}
	ES = EN
o5:
	if uint32(kq) < uint32(gG) {
		goto o6
	}
	ET = ES
o7:
	if uint32(kp) < uint32(gH) {
		goto o8
	}
	EU = ET
o9:
	if uint32(ko) < uint32(gI) {
		goto pa
	}
	ks = EU
pb:
	qz = EO + 4
	if gE&1073741820 != qz {
		EN = ks
		gF = qy
		EO = qz
		eq = eq + 16
		goto oV
	}
	if gE&3 == 0 {
		E2 = ks
		goto oU
	}
	EV = ks
	EW = qy
	EX = qz
	goto oO
oW:
	gG = kr
	goto oX
oY:
	gH = kq
	goto oZ
o0:
	gI = kp
	goto o1
o2:
	qy = ko
	goto o3
o4:
	ES = ER
	goto o5
o6:
	ET = EQ
	goto o7
o8:
	EU = EP
	goto o9
pa:
	ks = eq
	goto pb
oQ:
	E0 = ku
	goto oR
oS:
	qA = kt
	goto oT
b6:
	qE = 0
	aa3 = *(*int32)(unsafe.Add(a, uint32(b)+1308))
	*(*int32)(unsafe.Add(a, uint32(aa3+ek<<2))) = qE
	es = ek + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = es
	gK = b + 336
	bp = *(*int32)(unsafe.Add(a, uint32(b)+1308))
	if es == qE {
		goto pc
	}
	E8 = es & 3
	E9 = 0
	if uint32(es) < 4 {
		Fe = E9
		Ff = E9
		goto pd
	}
	Fa = 0
	Fb = Fa
	Fc = Fa
	e8 = bp
pe:
	aa4 = *(*int32)(unsafe.Add(a, uint32(e8+12)))
	aa5 = *(*int32)(unsafe.Add(a, uint32(e8+8)))
	Fd = 4
	aa6 = *(*int32)(unsafe.Add(a, uint32(e8+Fd)))
	aa7 = *(*int32)(unsafe.Add(a, uint32(e8)))
	qF = aa4 + (aa5 + (aa6 + (aa7 + Fc)))
	qG = Fb + Fd
	if es&536870908 != qG {
		Fb = qG
		Fc = qF
		e8 = e8 + 16
		goto pe
	}
	if E8 == 0 {
		Fk = qF
		goto pf
	}
	Fe = qG
	Ff = qF
pd:
	Fg = E8
	Fh = Ff
	qH = bp + Fe<<2
pg:
	aa8 = *(*int32)(unsafe.Add(a, uint32(qH)))
	Fi = aa8 + Fh
	Fj = Fg + -1
	if Fj != 0 {
		Fg = Fj
		Fh = Fi
		qH = qH + 4
		goto pg
	}
	Fk = Fi
pf:
	if es != 1 {
		goto ph
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	FU = Fl
	FV = Fl
pi:
	*(*int32)(unsafe.Add(a, uint32(gK)+12)) = FV
	*(*int32)(unsafe.Add(a, uint32(gK)+8)) = FU
	*(*float64)(unsafe.Add(a, uint32(gK))) = base.F64_div(base.F64_convert_i32_u(Fk), base.F64_convert_i32_u(es))
pj:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ej
	abg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+452)) = uint8(abg)
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h
	ajq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ajq
	ajr = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ajr
	ajs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = ajs
	abh = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = abh
	rB = qE
	goto aC
nE:
	qD = E6
	goto nF
nG:
	aa2 = *(*int32)(unsafe.Add(a, uint32(er)+8))
	*(*int32)(unsafe.Add(a, uint32(kv))) = qD
	*(*int32)(unsafe.Add(a, uint32(kv)+4)) = aa2
	m.G0 = er + 16
	goto b6
pc:
	LX = 0
	*(*int64)(unsafe.Add(a, uint32(gK)+8)) = LX
	*(*int64)(unsafe.Add(a, uint32(gK))) = LX
	goto pj
ph:
	gL = ek + 1073741824
	Fm = 3
	qI = gL & Fm
	kw = *(*int32)(unsafe.Add(a, uint32(bp)))
	Fn = gL&1073741823 + -1
	if uint32(Fn) < uint32(Fm) {
		Fw = bp
		Fx = kw
		Fy = 0
		goto pk
	}
	et = bp + 16
	Fo = bp
	kx = kw
	Fp = 0
pl:
	qJ = *(*int32)(unsafe.Add(a, uint32(et)))
	Fq = et + -4
	qK = *(*int32)(unsafe.Add(a, uint32(Fq)))
	Fr = et + -8
	qL = *(*int32)(unsafe.Add(a, uint32(Fr)))
	Fs = et + -12
	qM = *(*int32)(unsafe.Add(a, uint32(Fs)))
	if uint32(kx) < uint32(qM) {
		goto pm
	}
	ky = kx
pn:
	if uint32(ky) < uint32(qL) {
		goto po
	}
	kz = ky
pp:
	if uint32(kz) < uint32(qK) {
		goto pq
	}
	kA = kz
pr:
	if uint32(kA) < uint32(qJ) {
		goto ps
	}
	qN = kA
pt:
	if uint32(qM) < uint32(kx) {
		goto pu
	}
	Ft = Fs
pv:
	if uint32(qL) < uint32(ky) {
		goto pw
	}
	Fu = Fr
px:
	if uint32(qK) < uint32(kz) {
		goto py
	}
	Fv = Fq
pz:
	if uint32(qJ) < uint32(kA) {
		goto pA
	}
	kB = et
pB:
	qO = Fp + 4
	if gL&1073741820 != qO {
		et = et + 16
		Fo = kB
		kx = qN
		Fp = qO
		goto pl
	}
	if qI == 0 {
		FD = kB
		goto pC
	}
	Fw = kB
	Fx = qN
	Fy = qO
pk:
	kC = Fy<<2 + bp + 4
	Fz = Fw
	kD = Fx
	FA = qI
pD:
	qP = *(*int32)(unsafe.Add(a, uint32(kC)))
	if uint32(qP) < uint32(kD) {
		goto pE
	}
	qQ = kC
pF:
	if uint32(kD) < uint32(qP) {
		goto pG
	}
	FB = kD
pH:
	FC = FA + -1
	if FC != 0 {
		kC = kC + 4
		Fz = qQ
		kD = FB
		FA = FC
		goto pD
	}
	FD = qQ
pC:
	if 3 <= uint32(Fn) {
		goto pI
	}
	FM = bp
	FN = kw
	FO = 0
pJ:
	FP = qI
	FQ = FM
	gQ = FN
	kJ = FO<<2 + bp + 4
pK:
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	abd = base.B2i32(uint32(kK) < uint32(gQ))
	if uint32(kK) < uint32(gQ) {
		goto pL
	}
	FR = gQ
pM:
	if uint32(kK) < uint32(gQ) {
		goto pN
	}
	qT = FQ
pO:
	FS = FP + -1
	if FS != 0 {
		FP = FS
		FQ = qT
		gQ = FR
		kJ = kJ + 4
		goto pK
	}
	FT = qT
pP:
	abe = *(*int32)(unsafe.Add(a, uint32(FD)))
	abf = *(*int32)(unsafe.Add(a, uint32(FT)))
	FU = abe
	FV = abf
	goto pi
pm:
	ky = qM
	goto pn
po:
	kz = qL
	goto pp
pq:
	kA = qK
	goto pr
ps:
	qN = qJ
	goto pt
pu:
	Ft = Fo
	goto pv
pw:
	Fu = Ft
	goto px
py:
	Fv = Fu
	goto pz
pA:
	kB = Fv
	goto pB
pE:
	qQ = Fz
	goto pF
pG:
	FB = qP
	goto pH
pI:
	FE = bp
	gM = kw
	FF = 0
	eu = bp + 16
pQ:
	kE = *(*int32)(unsafe.Add(a, uint32(eu)))
	FG = eu + -4
	kF = *(*int32)(unsafe.Add(a, uint32(FG)))
	FH = eu + -8
	kG = *(*int32)(unsafe.Add(a, uint32(FH)))
	FI = eu + -12
	kH = *(*int32)(unsafe.Add(a, uint32(FI)))
	aa9 = base.B2i32(uint32(kH) < uint32(gM))
	if uint32(kH) < uint32(gM) {
		goto pR
	}
	gN = gM
pS:
	aba = base.B2i32(uint32(kG) < uint32(gN))
	if uint32(kG) < uint32(gN) {
		goto pT
	}
	gO = gN
pU:
	abb = base.B2i32(uint32(kF) < uint32(gO))
	if uint32(kF) < uint32(gO) {
		goto pV
	}
	gP = gO
pW:
	abc = base.B2i32(uint32(kE) < uint32(gP))
	if uint32(kE) < uint32(gP) {
		goto pX
	}
	qR = gP
pY:
	if uint32(kH) < uint32(gM) {
		goto pZ
	}
	FJ = FE
p0:
	if uint32(kG) < uint32(gN) {
		goto p1
	}
	FK = FJ
p2:
	if uint32(kF) < uint32(gO) {
		goto p3
	}
	FL = FK
p4:
	if uint32(kE) < uint32(gP) {
		goto p5
	}
	kI = FL
p6:
	qS = FF + 4
	if gL&1073741820 != qS {
		FE = kI
		gM = qR
		FF = qS
		eu = eu + 16
		goto pQ
	}
	if gL&3 == 0 {
		FT = kI
		goto pP
	}
	FM = kI
	FN = qR
	FO = qS
	goto pJ
pR:
	gN = kH
	goto pS
pT:
	gO = kG
	goto pU
pV:
	gP = kF
	goto pW
pX:
	qR = kE
	goto pY
pZ:
	FJ = FI
	goto p0
p1:
	FK = FH
	goto p2
p3:
	FL = FG
	goto p4
p5:
	kI = eu
	goto p6
pL:
	FR = kK
	goto pM
pN:
	qT = kJ
	goto pO
mW:
	LZ = 0
	*(*int64)(unsafe.Add(a, uint32(gR)+8)) = LZ
	*(*int64)(unsafe.Add(a, uint32(gR))) = LZ
	goto m3
m1:
	Ga = 1073741823
	gS = ev + Ga
	Gb = 3
	qY = gS & Gb
	kM = *(*int32)(unsafe.Add(a, uint32(bq)))
	Gc = gS&Ga + -1
	if uint32(Gc) < uint32(Gb) {
		Gl = bq
		Gm = kM
		Gn = 0
		goto p7
	}
	ew = bq + 16
	Gd = bq
	kN = kM
	Ge = 0
p8:
	qZ = *(*int32)(unsafe.Add(a, uint32(ew)))
	Gf = ew + -4
	q0 = *(*int32)(unsafe.Add(a, uint32(Gf)))
	Gg = ew + -8
	q1 = *(*int32)(unsafe.Add(a, uint32(Gg)))
	Gh = ew + -12
	q2 = *(*int32)(unsafe.Add(a, uint32(Gh)))
	if uint32(kN) < uint32(q2) {
		goto p9
	}
	kO = kN
qa:
	if uint32(kO) < uint32(q1) {
		goto qb
	}
	kP = kO
qc:
	if uint32(kP) < uint32(q0) {
		goto qd
	}
	kQ = kP
qe:
	if uint32(kQ) < uint32(qZ) {
		goto qf
	}
	q3 = kQ
qg:
	if uint32(q2) < uint32(kN) {
		goto qh
	}
	Gi = Gh
qi:
	if uint32(q1) < uint32(kO) {
		goto qj
	}
	Gj = Gg
qk:
	if uint32(q0) < uint32(kP) {
		goto ql
	}
	Gk = Gf
qm:
	if uint32(qZ) < uint32(kQ) {
		goto qn
	}
	kR = ew
qo:
	q4 = Ge + 4
	if gS&1073741820 != q4 {
		ew = ew + 16
		Gd = kR
		kN = q3
		Ge = q4
		goto p8
	}
	if qY == 0 {
		Gs = kR
		goto qp
	}
	Gl = kR
	Gm = q3
	Gn = q4
p7:
	kS = Gn<<2 + bq + 4
	Go = Gl
	kT = Gm
	Gp = qY
qq:
	q5 = *(*int32)(unsafe.Add(a, uint32(kS)))
	if uint32(q5) < uint32(kT) {
		goto qr
	}
	q6 = kS
qs:
	if uint32(kT) < uint32(q5) {
		goto qt
	}
	Gq = kT
qu:
	Gr = Gp + -1
	if Gr != 0 {
		kS = kS + 4
		Go = q6
		kT = Gq
		Gp = Gr
		goto qq
	}
	Gs = q6
qp:
	if 3 <= uint32(Gc) {
		goto qv
	}
	GB = bq
	GC = kM
	GD = 0
qw:
	GE = qY
	GF = GB
	gX = GC
	kZ = GD<<2 + bq + 4
qx:
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	abD = base.B2i32(uint32(k0) < uint32(gX))
	if uint32(k0) < uint32(gX) {
		goto qy
	}
	GG = gX
qz:
	if uint32(k0) < uint32(gX) {
		goto qA
	}
	q9 = GF
qB:
	GH = GE + -1
	if GH != 0 {
		GE = GH
		GF = q9
		gX = GG
		kZ = kZ + 4
		goto qx
	}
	GI = q9
qC:
	abE = *(*int32)(unsafe.Add(a, uint32(Gs)))
	abF = *(*int32)(unsafe.Add(a, uint32(GI)))
	GJ = abE
	GK = abF
	goto m2
p9:
	kO = q2
	goto qa
qb:
	kP = q1
	goto qc
qd:
	kQ = q0
	goto qe
qf:
	q3 = qZ
	goto qg
qh:
	Gi = Gd
	goto qi
qj:
	Gj = Gi
	goto qk
ql:
	Gk = Gj
	goto qm
qn:
	kR = Gk
	goto qo
qr:
	q6 = Go
	goto qs
qt:
	Gq = q5
	goto qu
qv:
	Gt = bq
	gT = kM
	Gu = 0
	ex = bq + 16
qD:
	kU = *(*int32)(unsafe.Add(a, uint32(ex)))
	Gv = ex + -4
	kV = *(*int32)(unsafe.Add(a, uint32(Gv)))
	Gw = ex + -8
	kW = *(*int32)(unsafe.Add(a, uint32(Gw)))
	Gx = ex + -12
	kX = *(*int32)(unsafe.Add(a, uint32(Gx)))
	abz = base.B2i32(uint32(kX) < uint32(gT))
	if uint32(kX) < uint32(gT) {
		goto qE
	}
	gU = gT
qF:
	abA = base.B2i32(uint32(kW) < uint32(gU))
	if uint32(kW) < uint32(gU) {
		goto qG
	}
	gV = gU
qH:
	abB = base.B2i32(uint32(kV) < uint32(gV))
	if uint32(kV) < uint32(gV) {
		goto qI
	}
	gW = gV
qJ:
	abC = base.B2i32(uint32(kU) < uint32(gW))
	if uint32(kU) < uint32(gW) {
		goto qK
	}
	q7 = gW
qL:
	if uint32(kX) < uint32(gT) {
		goto qM
	}
	Gy = Gt
qN:
	if uint32(kW) < uint32(gU) {
		goto qO
	}
	Gz = Gy
qP:
	if uint32(kV) < uint32(gV) {
		goto qQ
	}
	GA = Gz
qR:
	if uint32(kU) < uint32(gW) {
		goto qS
	}
	kY = GA
qT:
	q8 = Gu + 4
	if gS&1073741820 != q8 {
		Gt = kY
		gT = q7
		Gu = q8
		ex = ex + 16
		goto qD
	}
	if gS&3 == 0 {
		GI = kY
		goto qC
	}
	GB = kY
	GC = q7
	GD = q8
	goto qw
qE:
	gU = kX
	goto qF
qG:
	gV = kW
	goto qH
qI:
	gW = kV
	goto qJ
qK:
	q7 = kU
	goto qL
qM:
	Gy = Gx
	goto qN
qO:
	Gz = Gw
	goto qP
qQ:
	GA = Gv
	goto qR
qS:
	kY = ex
	goto qT
qy:
	GG = k0
	goto qz
qA:
	q9 = kZ
	goto qB
cd:
	ajv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = ajv
	abU = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = abU
	ajw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ajw
	ajx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ajx
	abV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+452)) = uint8(abV)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = G4
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = G2
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = G3
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ej
	rB = qU
	goto aC
b1:
	G1 = 0
	G2 = 4
	G3 = G1
	G4 = G1
	goto cd
qU:
	abT = m.G0
	da = abT - 32
	m.G0 = da
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = k4
	L2 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(da)+24)) = L2 | base.I64_extend_i32_u(da+8)
	*(*int64)(unsafe.Add(a, uint32(da)+16)) = L2 | base.I64_extend_i32_u(da+12)
	Fn92(m, 1048832, da+16, 1105376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qV:
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m5:
	abS = m.G0
	c9 = abS - 32
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = k2
	L0 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c9)+24)) = L0 | base.I64_extend_i32_u(c9+8)
	*(*int64)(unsafe.Add(a, uint32(c9)+16)) = L0 | base.I64_extend_i32_u(c9+12)
	Fn92(m, 1048832, c9+16, 1105376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qW:
	k3 = Fn1865(m, 16)
	a = m.M
	if k3 == 0 {
		goto qV
	}
	GQ = 4
	*(*int32)(unsafe.Add(a, uint32(k3))) = k2
	GR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = GR
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = k3
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = GQ
	gY = k1 + GQ
	fa = GR
	GS = k3
ce:
	if gY == GM+GN {
		goto qX
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if uint32(h) <= uint32(k4) {
		goto qU
	}
	GT = gY + 4
	abH = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+k4))))
	if abH != 1 {
		gY = GT
		goto ce
	}
	abI = *(*int32)(unsafe.Add(a, uint32(b)+1232))
	if fa != abI {
		re = GS
		goto cf
	}
	k5 = b + 1232
	GU = 1
	GV = 4
	abJ = m.G0
	ey = abJ - 16
	m.G0 = ey
	ra = GU + fa
	if uint32(GU) <= uint32(ra) {
		goto qY
	}
	GW = 0
	Fn27(m, GW, GW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m6:
	goto qW
qX:
	abQ = *(*int32)(unsafe.Add(a, uint32(b)+1236))
	abR = *(*int32)(unsafe.Add(a, uint32(b)+1232))
	G2 = abQ
	G3 = abR
	G4 = fa
	goto cd
cf:
	*(*int32)(unsafe.Add(a, uint32(re+fa<<2))) = k4
	GZ = fa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = GZ
	gY = GT
	fa = GZ
	GS = re
	goto ce
qZ:
	abP = *(*int32)(unsafe.Add(a, uint32(b)+1236))
	re = abP
	goto cf
qY:
	rb = 4
	GX = *(*int32)(unsafe.Add(a, uint32(k5)))
	abK = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	GY = GX << 1
	if uint32(ra) < uint32(GY) {
		goto q0
	}
	rc = ra
q1:
	if uint32(rc) < uint32(rb) {
		goto q2
	}
	rd = rc
q3:
	Fn1145(m, ey+rb, GX, abK, rd, GV, GV)
	a = m.M
	abL = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if abL != 1 {
		goto q4
	}
	abM = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	abN = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	Fn27(m, abM, abN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q0:
	rc = GY
	goto q1
q2:
	rd = rb
	goto q3
q4:
	abO = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(k5))) = rd
	*(*int32)(unsafe.Add(a, uint32(k5)+4)) = abO
	m.G0 = ey + 16
	goto qZ
mM:
	br = *(*int32)(unsafe.Add(a, uint32(b)+1308))
	G5 = ez & 3
	G6 = 0
	if uint32(ez) < 4 {
		Hb = G6
		Hc = G6
		goto q5
	}
	G7 = 0
	fb = br
	G8 = G7
	G9 = G7
q6:
	abW = *(*int32)(unsafe.Add(a, uint32(fb+12)))
	abX = *(*int32)(unsafe.Add(a, uint32(fb+8)))
	Ha = 4
	abY = *(*int32)(unsafe.Add(a, uint32(fb+Ha)))
	abZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	rj = abW + (abX + (abY + (abZ + G8)))
	rk = G9 + Ha
	if ez&-4 != rk {
		fb = fb + 16
		G8 = rj
		G9 = rk
		goto q6
	}
	if G5 == 0 {
		Hh = rj
		goto q7
	}
	Hb = rj
	Hc = rk
q5:
	rl = br + Hc<<2
	Hd = Hb
	He = G5
q8:
	ab0 = *(*int32)(unsafe.Add(a, uint32(rl)))
	Hf = ab0 + Hd
	Hg = He + -1
	if Hg != 0 {
		rl = rl + 4
		Hd = Hf
		He = Hg
		goto q8
	}
	Hh = Hf
q7:
	MJ = base.F64_div(base.F64_convert_i32_u(Hh), base.F64_convert_i32_u(ez))
	if ez == 1 {
		Hi = *(*int32)(unsafe.Add(a, uint32(br)))
		ry = Hi
		rz = Hi
		sH = MJ
		goto bZ
	}
	Hj = 1073741823
	gZ = ez + Hj
	Hk = 3
	rm = gZ & Hk
	k6 = *(*int32)(unsafe.Add(a, uint32(br)))
	Hl = gZ&Hj + -1
	if uint32(Hl) < uint32(Hk) {
		Hu = k6
		Hv = br
		Hw = 0
		goto q9
	}
	k7 = k6
	eA = br + 16
	Hm = br
	Hn = 0
ra:
	rn = *(*int32)(unsafe.Add(a, uint32(eA)))
	Ho = eA + -4
	ro = *(*int32)(unsafe.Add(a, uint32(Ho)))
	Hp = eA + -8
	rp = *(*int32)(unsafe.Add(a, uint32(Hp)))
	Hq = eA + -12
	rq = *(*int32)(unsafe.Add(a, uint32(Hq)))
	if uint32(k7) < uint32(rq) {
		goto rb
	}
	k8 = k7
rc:
	if uint32(k8) < uint32(rp) {
		goto rd
	}
	k9 = k8
re:
	if uint32(k9) < uint32(ro) {
		goto rf
	}
	la = k9
rg:
	if uint32(la) < uint32(rn) {
		goto rh
	}
	rr = la
ri:
	if uint32(rq) < uint32(k7) {
		goto rj
	}
	Hr = Hq
rk:
	if uint32(rp) < uint32(k8) {
		goto rl
	}
	Hs = Hp
rm:
	if uint32(ro) < uint32(k9) {
		goto rn
	}
	Ht = Ho
ro:
	if uint32(rn) < uint32(la) {
		goto rp
	}
	lb = eA
rq:
	rs = Hn + 4
	if gZ&1073741820 != rs {
		k7 = rr
		eA = eA + 16
		Hm = lb
		Hn = rs
		goto ra
	}
	if rm == 0 {
		HB = lb
		goto rr
	}
	Hu = rr
	Hv = lb
	Hw = rs
q9:
	lc = Hu
	ld = Hw<<2 + br + 4
	Hx = Hv
	Hy = rm
rs:
	rt = *(*int32)(unsafe.Add(a, uint32(ld)))
	if uint32(rt) < uint32(lc) {
		goto rt
	}
	ru = ld
ru:
	if uint32(lc) < uint32(rt) {
		goto rv
	}
	Hz = lc
rw:
	HA = Hy + -1
	if HA != 0 {
		lc = Hz
		ld = ld + 4
		Hx = ru
		Hy = HA
		goto rs
	}
	HB = ru
rr:
	if 3 <= uint32(Hl) {
		goto rx
	}
	HK = k6
	HL = br
	HM = 0
ry:
	lj = HM<<2 + br + 4
	g4 = HK
	HN = HL
	HO = rm
rz:
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ab5 = base.B2i32(uint32(lk) < uint32(g4))
	if uint32(lk) < uint32(g4) {
		goto rA
	}
	HP = g4
rB:
	if uint32(lk) < uint32(g4) {
		goto rC
	}
	rx = HN
rD:
	HQ = HO + -1
	if HQ != 0 {
		lj = lj + 4
		g4 = HP
		HN = rx
		HO = HQ
		goto rz
	}
	HR = rx
rE:
	ab6 = *(*int32)(unsafe.Add(a, uint32(HB)))
	ab7 = *(*int32)(unsafe.Add(a, uint32(HR)))
	ry = ab6
	rz = ab7
	sH = MJ
	goto bZ
rb:
	k8 = rq
	goto rc
rd:
	k9 = rp
	goto re
rf:
	la = ro
	goto rg
rh:
	rr = rn
	goto ri
rj:
	Hr = Hm
	goto rk
rl:
	Hs = Hr
	goto rm
rn:
	Ht = Hs
	goto ro
rp:
	lb = Ht
	goto rq
rt:
	ru = Hx
	goto ru
rv:
	Hz = rt
	goto rw
rx:
	eB = br + 16
	g0 = k6
	HC = br
	HD = 0
rF:
	le = *(*int32)(unsafe.Add(a, uint32(eB)))
	HE = eB + -4
	lf = *(*int32)(unsafe.Add(a, uint32(HE)))
	HF = eB + -8
	lg = *(*int32)(unsafe.Add(a, uint32(HF)))
	HG = eB + -12
	lh = *(*int32)(unsafe.Add(a, uint32(HG)))
	ab1 = base.B2i32(uint32(lh) < uint32(g0))
	if uint32(lh) < uint32(g0) {
		goto rG
	}
	g1 = g0
rH:
	ab2 = base.B2i32(uint32(lg) < uint32(g1))
	if uint32(lg) < uint32(g1) {
		goto rI
	}
	g2 = g1
rJ:
	ab3 = base.B2i32(uint32(lf) < uint32(g2))
	if uint32(lf) < uint32(g2) {
		goto rK
	}
	g3 = g2
rL:
	ab4 = base.B2i32(uint32(le) < uint32(g3))
	if uint32(le) < uint32(g3) {
		goto rM
	}
	rv = g3
rN:
	if uint32(lh) < uint32(g0) {
		goto rO
	}
	HH = HC
rP:
	if uint32(lg) < uint32(g1) {
		goto rQ
	}
	HI = HH
rR:
	if uint32(lf) < uint32(g2) {
		goto rS
	}
	HJ = HI
rT:
	if uint32(le) < uint32(g3) {
		goto rU
	}
	li = HJ
rV:
	rw = HD + 4
	if gZ&1073741820 != rw {
		eB = eB + 16
		g0 = rv
		HC = li
		HD = rw
		goto rF
	}
	if gZ&3 == 0 {
		HR = li
		goto rE
	}
	HK = rv
	HL = li
	HM = rw
	goto ry
rG:
	g1 = lh
	goto rH
rI:
	g2 = lg
	goto rJ
rK:
	g3 = lf
	goto rL
rM:
	rv = le
	goto rN
rO:
	HH = HG
	goto rP
rQ:
	HI = HF
	goto rR
rS:
	HJ = HE
	goto rT
rU:
	li = eB
	goto rV
rA:
	HP = lk
	goto rB
rC:
	rx = lj
	goto rD
g4:
	Fn92(m, 1125246, 113, 1125188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	Fn27(m, 1, 1024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rW:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	Fn1598(m, 0, fd+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	L7 = r5
	goto ha
hb:
	I1 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if I1 == -1 {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = I1 + 1
	goto hd
a:
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = j
	ag9 = *(*int32)(unsafe.Add(a, _consts[18]))
	if ag9 != 2 {
		aha = m.G0
		KQ = 32
		b9 = aha - KQ
		m.G0 = b9
		ahb = 1
		*(*uint8)(unsafe.Add(a, uint32(b9)+11)) = uint8(ahb)
		*(*int32)(unsafe.Add(a, uint32(b9)+12)) = 1136404
		*(*int32)(unsafe.Add(a, uint32(b9)+24)) = b9 + 31
		*(*int32)(unsafe.Add(a, uint32(b9)+20)) = b9 + 12
		*(*int32)(unsafe.Add(a, uint32(b9)+16)) = b9 + 11
		Fn240(m, 1136412, b9+16, 1075548)
		a = m.M
		m.G0 = b9 + KQ
	}
	KR = 16
	ahc = 0
	ahd = *(*int32)(unsafe.Add(a, _consts[19]))
	ahe = *(*int32)(unsafe.Add(a, _consts[20]))
	ahf = *(*int32)(unsafe.Add(a, uint32(ahe)+20))
	m.T0[ahf].(func(*base.Module, int32, int32, int32, int32))(m, c+KR, ahd, c+856, 1100492)
	a = m.M
	KS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	KT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ahg = *(*int32)(unsafe.Add(a, uint32(KT)+24))
	m.T0[ahg].(func(*base.Module, int32, int32))(m, KS, 1106232)
	a = m.M
	ahh = *(*int32)(unsafe.Add(a, uint32(c)+856))
	eF = Fn1865(m, KR)
	a = m.M
	if eF == 0 {
		goto rX
	}
	*(*int32)(unsafe.Add(a, uint32(eF)+12)) = ahh
	*(*int32)(unsafe.Add(a, uint32(eF)+8)) = KT
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = KS
	*(*int32)(unsafe.Add(a, uint32(eF))) = 1100536
	cN = c + 184
	Fn1075(m, c+200)
	a = m.M
	KU = *(*int32)(unsafe.Add(a, uint32(cN)+32))
	KV = *(*int32)(unsafe.Add(a, uint32(cN)+36))
	if KV == 0 {
		goto rY
	}
	KW = KV
	rS = KU
rZ:
	Fn1073(m, rS)
	a = m.M
	KX = KW + -1
	if KX != 0 {
		KW = KX
		rS = rS + 160
		goto rZ
	}
rY:
	ahi = *(*int32)(unsafe.Add(a, uint32(cN)+28))
	if ahi == 0 {
		goto r0
	}
	Fn1867(m, KU)
	a = m.M
r0:
	ahj = *(*int32)(unsafe.Add(a, uint32(cN)+40))
	if ahj == 0 {
		goto r1
	}
	ahk = *(*int32)(unsafe.Add(a, uint32(cN)+44))
	Fn1867(m, ahk)
	a = m.M
r1:
	ahl = *(*int32)(unsafe.Add(a, uint32(cN)+52))
	if ahl == 0 {
		goto r2
	}
	ahm = *(*int32)(unsafe.Add(a, uint32(cN)+56))
	Fn1867(m, ahm)
	a = m.M
r2:
	ahn = *(*int32)(unsafe.Add(a, uint32(cN)+64))
	if ahn == 0 {
		goto r3
	}
	aho = *(*int32)(unsafe.Add(a, uint32(cN)+68))
	Fn1867(m, aho)
	a = m.M
r3:
	if lz == 0 {
		lQ = c
		lR = eF
		goto S
	}
	bM = c + 720
	Fn1077(m, bM)
	a = m.M
	Fn1077(m, c+760)
	a = m.M
	KY = *(*int32)(unsafe.Add(a, uint32(bM)+112))
	KZ = *(*int32)(unsafe.Add(a, uint32(bM)+116))
	if KZ == 0 {
		goto r4
	}
	K0 = KZ
	rT = KY
r5:
	Fn1077(m, rT)
	a = m.M
	K1 = K0 + -1
	if K1 != 0 {
		K0 = K1
		rT = rT + 40
		goto r5
	}
r4:
	ahp = *(*int32)(unsafe.Add(a, uint32(bM)+108))
	if ahp == 0 {
		goto r6
	}
	Fn1867(m, KY)
	a = m.M
r6:
	K2 = *(*int32)(unsafe.Add(a, uint32(bM)+124))
	K3 = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if K3 == 0 {
		goto r7
	}
	K4 = K3
	rU = K2
r8:
	Fn1077(m, rU)
	a = m.M
	K5 = K4 + -1
	if K5 != 0 {
		K4 = K5
		rU = rU + 40
		goto r8
	}
r7:
	ahq = *(*int32)(unsafe.Add(a, uint32(bM)+120))
	if ahq == 0 {
		goto r9
	}
	Fn1867(m, K2)
	a = m.M
r9:
	K6 = *(*int32)(unsafe.Add(a, uint32(bM)+96))
	if K6 == 0 {
		goto sa
	}
	ahr = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	Fn1867(m, ahr+(K6^-1)<<2&-8)
	a = m.M
sa:
	K7 = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	K8 = *(*int32)(unsafe.Add(a, uint32(bM)+88))
	if K8 == 0 {
		goto sb
	}
	K9 = K8
	rV = K7
sc:
	Fn1066(m, rV)
	a = m.M
	La = K9 + -1
	if La != 0 {
		K9 = La
		rV = rV + 136
		goto sc
	}
sb:
	ahs = *(*int32)(unsafe.Add(a, uint32(bM)+80))
	if ahs == 0 {
		goto sd
	}
	Fn1867(m, K7)
	a = m.M
sd:
	lQ = c
	lR = eF
	goto S
hf:
	acU = 512
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(acU)
	I3 = c + 1320
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = I3
	acV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+264)))
	I4 = Fn1159(m, I3, 1101446, 6)
	a = m.M
	if I4 != 0 {
		j = I4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = c + 1320
	acW = m.G0
	fe = acW - 16
	m.G0 = fe
	acX = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bt = *(*int32)(unsafe.Add(a, uint32(acX)))
	L8 = *(*int64)(unsafe.Add(a, _consts[36]))
	if L8 != 0 {
		r8 = L8
		goto se
	}
	ajF = *(*int64)(unsafe.Add(a, _consts[37]))
	hu = ajF
sf:
	if hu == -1 {
		goto sg
	}
	acY = 0
	r7 = hu + 1
	l2 = *(*int64)(unsafe.Add(a, _consts[37]))
	acZ = base.B2i32(l2 == hu)
	if l2 == hu {
		goto sh
	}
	Ma = l2
si:
	*(*int64)(unsafe.Add(a, _consts[37])) = Ma
	if acZ == 0 {
		hu = l2
		goto sf
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = r7
	r8 = r7
se:
	ajG = *(*int64)(unsafe.Add(a, uint32(bt)))
	if r8 == ajG {
		goto sj
	}
	I5 = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+12)))
	ac0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bt)+12)) = uint8(ac0)
	*(*uint8)(unsafe.Add(a, uint32(fe)+15)) = uint8(I5)
	if I5 != 0 {
		goto sk
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bt))) = r8
sl:
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = bt
	Fn1703(m, c+384, fe+8, 1105116, 1)
	a = m.M
	ac1 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	I7 = ac1 + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = I7
	if I7 != 0 {
		goto sm
	}
	ac2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bt)+12)) = uint8(ac2)
	*(*int64)(unsafe.Add(a, uint32(bt))) = 0
sm:
	m.G0 = fe + 16
	ac3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if ac3 == 255 {
		goto sn
	}
	ajH = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = ajH
	ajI = *(*int64)(unsafe.Add(a, uint32(c+856)))
	g7 = Fn1864(m, 20)
	a = m.M
	if g7 != 0 {
		goto so
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sp:
	j = g6
	goto a
hg:
	*(*int64)(unsafe.Add(a, uint32(g6)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g6)+4)) = ajE
	*(*int32)(unsafe.Add(a, uint32(g6))) = 1
	goto sp
sq:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sk:
	Fn1598(m, 0, fe+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sg:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sh:
	Ma = r7
	goto si
sj:
	I6 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if I6 == -1 {
		goto sq
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = I6 + 1
	goto sl
sn:
	switch acV {
	default:
	case 1:
		goto sr
	case 2:
		goto ss
	case 3:
		goto st
	}
	ac4 = Fn1159(m, c+1320, 1101625, 2)
	a = m.M
	g8 = ac4
aK:
	if g8 != 0 {
		j = g8
		goto a
	}
	ac8 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	ac9 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	I8 = Fn1296(m, c+584, ac8, ac9)
	a = m.M
	if I8 != 0 {
		j = I8
		goto a
	}
	ada = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if ada != 0 {
		goto su
	}
	rM = *(*int32)(unsafe.Add(a, uint32(c)+220))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+216))
	L = *(*int32)(unsafe.Add(a, uint32(c)+588))
	adb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+585)))
	if adb == 1 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	adc = m.G0
	ff = adc - 16
	m.G0 = ff
	add = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bu = *(*int32)(unsafe.Add(a, uint32(add)))
	Mb = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mb != 0 {
		sa = Mb
		goto sv
	}
	ajJ = *(*int64)(unsafe.Add(a, _consts[37]))
	hv = ajJ
sw:
	if hv == -1 {
		goto sx
	}
	ade = 0
	r9 = hv + 1
	l3 = *(*int64)(unsafe.Add(a, _consts[37]))
	adf = base.B2i32(l3 == hv)
	if l3 == hv {
		goto sy
	}
	Mc = l3
sz:
	*(*int64)(unsafe.Add(a, _consts[37])) = Mc
	if adf == 0 {
		hv = l3
		goto sw
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = r9
	sa = r9
sv:
	ajK = *(*int64)(unsafe.Add(a, uint32(bu)))
	if sa == ajK {
		goto sA
	}
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+12)))
	adg = 1
	*(*uint8)(unsafe.Add(a, uint32(bu)+12)) = uint8(adg)
	*(*uint8)(unsafe.Add(a, uint32(ff)+15)) = uint8(I9)
	if I9 != 0 {
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bu))) = sa
sC:
	*(*int32)(unsafe.Add(a, uint32(ff)+8)) = bu
	Fn1703(m, c+384, ff+8, 1105101, 1)
	a = m.M
	adh = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	Jb = adh + -1
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = Jb
	if Jb != 0 {
		goto sD
	}
	adi = 0
	*(*uint8)(unsafe.Add(a, uint32(bu)+12)) = uint8(adi)
	*(*int64)(unsafe.Add(a, uint32(bu))) = 0
sD:
	m.G0 = ff + 16
	adj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if adj == 255 {
		goto cg
	}
	ajL = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = ajL
	ajM = *(*int64)(unsafe.Add(a, uint32(c+856)))
	g9 = Fn1864(m, 20)
	a = m.M
	if g9 != 0 {
		goto sE
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sF:
	j = g7
	goto a
so:
	*(*int64)(unsafe.Add(a, uint32(g7)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g7)+4)) = ajI
	*(*int32)(unsafe.Add(a, uint32(g7))) = 1
	goto sF
st:
	ac7 = Fn1159(m, c+1320, 1101606, 5)
	a = m.M
	g8 = ac7
	goto aK
ss:
	ac6 = Fn1159(m, c+1320, 1101636, 8)
	a = m.M
	g8 = ac6
	goto aK
sr:
	ac5 = Fn1159(m, c+1320, 1101627, 9)
	a = m.M
	g8 = ac5
	goto aK
ch:
	ak4 = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = ak4
	ak5 = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hq = Fn1864(m, 20)
	a = m.M
	if hq != 0 {
		goto sG
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	ak2 = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = ak2
	ak3 = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hp = Fn1864(m, 20)
	a = m.M
	if hp != 0 {
		goto sH
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	afh = m.G0
	fs = afh - 16
	m.G0 = fs
	afi = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bE = *(*int32)(unsafe.Add(a, uint32(afi)))
	Mv = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mv != 0 {
		su = Mv
		goto sI
	}
	aks = *(*int64)(unsafe.Add(a, _consts[37]))
	hF = aks
sJ:
	if hF == -1 {
		goto sK
	}
	afj = 0
	st = hF + 1
	md = *(*int64)(unsafe.Add(a, _consts[37]))
	afk = base.B2i32(md == hF)
	if md == hF {
		goto sL
	}
	Mw = md
sM:
	*(*int64)(unsafe.Add(a, _consts[37])) = Mw
	if afk == 0 {
		hF = md
		goto sJ
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = st
	su = st
sI:
	akt = *(*int64)(unsafe.Add(a, uint32(bE)))
	if su == akt {
		goto sN
	}
	J0 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+12)))
	afl = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+12)) = uint8(afl)
	*(*uint8)(unsafe.Add(a, uint32(fs)+15)) = uint8(J0)
	if J0 != 0 {
		goto sO
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bE))) = su
sP:
	*(*int32)(unsafe.Add(a, uint32(fs)+8)) = bE
	Fn1703(m, c+384, fs+8, 1105101, 1)
	a = m.M
	afm = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	J2 = afm + -1
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = J2
	if J2 != 0 {
		goto sQ
	}
	afn = 0
	*(*uint8)(unsafe.Add(a, uint32(bE)+12)) = uint8(afn)
	*(*int64)(unsafe.Add(a, uint32(bE))) = 0
sQ:
	m.G0 = fs + 16
	afo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if afo == 255 {
		goto sR
	}
	aku = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = aku
	akv = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hg = Fn1864(m, 20)
	a = m.M
	if hg != 0 {
		goto sS
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
su:
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = 10
	JY = c + 856
	JZ = 0
	fr = Fn1864(m, 20)
	a = m.M
	if fr != 0 {
		goto sT
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Jc = Fn1159(m, L, 1101458, 10)
	a = m.M
	if Jc != 0 {
		j = Jc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	adk = m.G0
	fg = adk - 16
	m.G0 = fg
	adl = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bv = *(*int32)(unsafe.Add(a, uint32(adl)))
	Md = *(*int64)(unsafe.Add(a, _consts[36]))
	if Md != 0 {
		sc = Md
		goto sU
	}
	ajN = *(*int64)(unsafe.Add(a, _consts[37]))
	hw = ajN
sV:
	if hw == -1 {
		goto sW
	}
	adm = 0
	sb = hw + 1
	l4 = *(*int64)(unsafe.Add(a, _consts[37]))
	adn = base.B2i32(l4 == hw)
	if l4 == hw {
		goto sX
	}
	Me = l4
sY:
	*(*int64)(unsafe.Add(a, _consts[37])) = Me
	if adn == 0 {
		hw = l4
		goto sV
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sb
	sc = sb
sU:
	ajO = *(*int64)(unsafe.Add(a, uint32(bv)))
	if sc == ajO {
		goto sZ
	}
	Jd = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+12)))
	ado = 1
	*(*uint8)(unsafe.Add(a, uint32(bv)+12)) = uint8(ado)
	*(*uint8)(unsafe.Add(a, uint32(fg)+15)) = uint8(Jd)
	if Jd != 0 {
		goto s0
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bv))) = sc
s1:
	*(*int32)(unsafe.Add(a, uint32(fg)+8)) = bv
	Fn1703(m, c+384, fg+8, 1105116, 1)
	a = m.M
	adp = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	Jf = adp + -1
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = Jf
	if Jf != 0 {
		goto s2
	}
	adq = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+12)) = uint8(adq)
	*(*int64)(unsafe.Add(a, uint32(bv))) = 0
s2:
	m.G0 = fg + 16
	adr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if adr == 255 {
		goto s3
	}
	ajP = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = ajP
	ajQ = *(*int64)(unsafe.Add(a, uint32(c+856)))
	ha = Fn1864(m, 20)
	a = m.M
	if ha != 0 {
		goto s4
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s5:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sB:
	Fn1598(m, 0, ff+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sx:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sy:
	Mc = r9
	goto sz
sA:
	Ja = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if Ja == -1 {
		goto s5
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = Ja + 1
	goto sC
s6:
	j = g9
	goto a
sE:
	*(*int64)(unsafe.Add(a, uint32(g9)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g9)+4)) = ajM
	*(*int32)(unsafe.Add(a, uint32(g9))) = 1
	goto s6
s7:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s0:
	Fn1598(m, 0, fg+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sW:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sX:
	Me = sb
	goto sY
sZ:
	Je = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if Je == -1 {
		goto s7
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = Je + 1
	goto s1
s3:
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	ads = m.G0
	fh = ads - 16
	m.G0 = fh
	adt = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bw = *(*int32)(unsafe.Add(a, uint32(adt)))
	Mf = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mf != 0 {
		se = Mf
		goto s8
	}
	ajR = *(*int64)(unsafe.Add(a, _consts[37]))
	hx = ajR
s9:
	if hx == -1 {
		goto ta
	}
	adu = 0
	sd = hx + 1
	l5 = *(*int64)(unsafe.Add(a, _consts[37]))
	adv = base.B2i32(l5 == hx)
	if l5 == hx {
		goto tb
	}
	Mg = l5
tc:
	*(*int64)(unsafe.Add(a, _consts[37])) = Mg
	if adv == 0 {
		hx = l5
		goto s9
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sd
	se = sd
s8:
	ajS = *(*int64)(unsafe.Add(a, uint32(bw)))
	if se == ajS {
		goto td
	}
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+12)))
	adw = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+12)) = uint8(adw)
	*(*uint8)(unsafe.Add(a, uint32(fh)+15)) = uint8(Jg)
	if Jg != 0 {
		goto te
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bw))) = se
tf:
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = bw
	Fn1703(m, c+384, fh+8, 1105099, 1)
	a = m.M
	adx = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	Ji = adx + -1
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = Ji
	if Ji != 0 {
		goto tg
	}
	ady = 0
	*(*uint8)(unsafe.Add(a, uint32(bw)+12)) = uint8(ady)
	*(*int64)(unsafe.Add(a, uint32(bw))) = 0
tg:
	m.G0 = fh + 16
	adz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if adz == 255 {
		goto th
	}
	ajT = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = ajT
	ajU = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hb = Fn1864(m, 20)
	a = m.M
	if hb != 0 {
		goto ti
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tj:
	j = ha
	goto a
s4:
	*(*int64)(unsafe.Add(a, uint32(ha)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ha)+4)) = ajQ
	*(*int32)(unsafe.Add(a, uint32(ha))) = 1
	goto tj
tk:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
te:
	Fn1598(m, 0, fh+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ta:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tb:
	Mg = sd
	goto tc
td:
	Jh = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if Jh == -1 {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = Jh + 1
	goto tf
th:
	if rM != 0 {
		goto tl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	adA = m.G0
	fi = adA - 16
	m.G0 = fi
	adB = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bx = *(*int32)(unsafe.Add(a, uint32(adB)))
	Mh = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mh != 0 {
		sg = Mh
		goto tm
	}
	ajV = *(*int64)(unsafe.Add(a, _consts[37]))
	hy = ajV
tn:
	if hy == -1 {
		goto to
	}
	adC = 0
	sf = hy + 1
	l6 = *(*int64)(unsafe.Add(a, _consts[37]))
	adD = base.B2i32(l6 == hy)
	if l6 == hy {
		goto tp
	}
	Mi = l6
tq:
	*(*int64)(unsafe.Add(a, _consts[37])) = Mi
	if adD == 0 {
		hy = l6
		goto tn
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sf
	sg = sf
tm:
	ajW = *(*int64)(unsafe.Add(a, uint32(bx)))
	if sg == ajW {
		goto tr
	}
	Jj = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+12)))
	adE = 1
	*(*uint8)(unsafe.Add(a, uint32(bx)+12)) = uint8(adE)
	*(*uint8)(unsafe.Add(a, uint32(fi)+15)) = uint8(Jj)
	if Jj != 0 {
		goto ts
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bx))) = sg
tt:
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = bx
	Fn1703(m, c+384, fi+8, 1105117, 1)
	a = m.M
	adF = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	Jl = adF + -1
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = Jl
	if Jl != 0 {
		goto tu
	}
	adG = 0
	*(*uint8)(unsafe.Add(a, uint32(bx)+12)) = uint8(adG)
	*(*int64)(unsafe.Add(a, uint32(bx))) = 0
tu:
	m.G0 = fi + 16
	adH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if adH == 255 {
		goto cj
	}
	ajX = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = ajX
	ajY = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hc = Fn1864(m, 20)
	a = m.M
	if hc != 0 {
		goto tv
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tw:
	j = hb
	goto a
ti:
	*(*int64)(unsafe.Add(a, uint32(hb)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hb)+4)) = ajU
	*(*int32)(unsafe.Add(a, uint32(hb))) = 1
	goto tw
tl:
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	adI = m.G0
	fj = adI - 16
	m.G0 = fj
	adJ = *(*int32)(unsafe.Add(a, uint32(c+856)))
	by = *(*int32)(unsafe.Add(a, uint32(adJ)))
	Mj = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mj != 0 {
		si = Mj
		goto tx
	}
	ajZ = *(*int64)(unsafe.Add(a, _consts[37]))
	hz = ajZ
ty:
	if hz == -1 {
		goto tz
	}
	adK = 0
	sh = hz + 1
	l7 = *(*int64)(unsafe.Add(a, _consts[37]))
	adL = base.B2i32(l7 == hz)
	if l7 == hz {
		goto tA
	}
	Mk = l7
tB:
	*(*int64)(unsafe.Add(a, _consts[37])) = Mk
	if adL == 0 {
		hz = l7
		goto ty
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sh
	si = sh
tx:
	aj0 = *(*int64)(unsafe.Add(a, uint32(by)))
	if si == aj0 {
		goto tC
	}
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(by)+12)))
	adM = 1
	*(*uint8)(unsafe.Add(a, uint32(by)+12)) = uint8(adM)
	*(*uint8)(unsafe.Add(a, uint32(fj)+15)) = uint8(Jm)
	if Jm != 0 {
		goto tD
	}
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(by))) = si
tE:
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = by
	Fn1703(m, c+384, fj+8, 1105100, 1)
	a = m.M
	adN = *(*int32)(unsafe.Add(a, uint32(by)+8))
	Jo = adN + -1
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = Jo
	if Jo != 0 {
		goto tF
	}
	adO = 0
	*(*uint8)(unsafe.Add(a, uint32(by)+12)) = uint8(adO)
	*(*int64)(unsafe.Add(a, uint32(by))) = 0
tF:
	m.G0 = fj + 16
	adP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if adP != 255 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1068)) = L
	adQ = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+1064)) = uint16(adQ)
	lC = c + 1064
	aj1 = *(*int64)(unsafe.Add(a, uint32(lB)+144))
	adR = m.G0
	ah = adR - 32
	m.G0 = ah
	adS = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	if adS != 0 {
		goto tG
	}
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+4))
	adT = int32(*(*uint8)(unsafe.Add(a, uint32(lC)+1)))
	if adT == 1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = lD
	Fn1734(m, ah+8, ah+16, 1105101, 1)
	a = m.M
	adU = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if adU == 255 {
		goto ck
	}
	aj2 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = aj2
	adV = Fn1550(m, ah+16)
	a = m.M
	fk = adV
M:
	m.G0 = ah + 32
	if fk != 0 {
		j = fk
		goto a
	}
	Jr = Fn1284(m, c+1064, lB)
	a = m.M
	if Jr != 0 {
		j = Jr
		goto a
	}
	lE = c + 1064
	ad1 = int32(*(*uint8)(unsafe.Add(a, uint32(lB)+152)))
	ad2 = m.G0
	y = ad2 - 32
	m.G0 = y
	ad3 = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	if ad3 != 0 {
		goto tH
	}
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	ad4 = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+1)))
	if ad4 == 1 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = lF
	Fn1734(m, y+8, y+16, 1105101, 1)
	a = m.M
	ad5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ad5 == 255 {
		goto cl
	}
	aj4 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aj4
	ad6 = Fn1550(m, y+16)
	a = m.M
	eD = ad6
D:
	m.G0 = y + 32
	if eD != 0 {
		j = eD
		goto a
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(c)+1064))
	if Jx&65280 == 0 {
		goto cm
	}
	if Jx&1 != 0 {
		goto cm
	}
	aed = *(*int32)(unsafe.Add(a, uint32(c)+1068))
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = aed
	aee = m.G0
	fl = aee - 16
	m.G0 = fl
	aef = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bz = *(*int32)(unsafe.Add(a, uint32(aef)))
	Ml = *(*int64)(unsafe.Add(a, _consts[36]))
	if Ml != 0 {
		sk = Ml
		goto tI
	}
	aj7 = *(*int64)(unsafe.Add(a, _consts[37]))
	hA = aj7
tJ:
	if hA == -1 {
		goto tK
	}
	aeg = 0
	sj = hA + 1
	l8 = *(*int64)(unsafe.Add(a, _consts[37]))
	aeh = base.B2i32(l8 == hA)
	if l8 == hA {
		goto tL
	}
	Mm = l8
tM:
	*(*int64)(unsafe.Add(a, _consts[37])) = Mm
	if aeh == 0 {
		hA = l8
		goto tJ
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sj
	sk = sj
tI:
	aj8 = *(*int64)(unsafe.Add(a, uint32(bz)))
	if sk == aj8 {
		goto tN
	}
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+12)))
	aei = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+12)) = uint8(aei)
	*(*uint8)(unsafe.Add(a, uint32(fl)+15)) = uint8(Jy)
	if Jy != 0 {
		goto tO
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bz))) = sk
tP:
	*(*int32)(unsafe.Add(a, uint32(fl)+8)) = bz
	Fn1703(m, c+384, fl+8, 1105084, 1)
	a = m.M
	aej = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	JA = aej + -1
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = JA
	if JA != 0 {
		goto tQ
	}
	aek = 0
	*(*uint8)(unsafe.Add(a, uint32(bz)+12)) = uint8(aek)
	*(*int64)(unsafe.Add(a, uint32(bz))) = 0
tQ:
	m.G0 = fl + 16
	ael = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if ael != 255 {
		goto ci
	}
cm:
	if rM == 1 {
		goto cn
	}
	hd = lB + 312
	JB = rM*160 + -160
tR:
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	aem = m.G0
	fm = aem - 16
	m.G0 = fm
	aen = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bA = *(*int32)(unsafe.Add(a, uint32(aen)))
	Mn = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mn != 0 {
		sm = Mn
		goto tS
	}
	aj9 = *(*int64)(unsafe.Add(a, _consts[37]))
	hB = aj9
tT:
	if hB == -1 {
		goto tU
	}
	aeo = 0
	sl = hB + 1
	l9 = *(*int64)(unsafe.Add(a, _consts[37]))
	aep = base.B2i32(l9 == hB)
	if l9 == hB {
		goto tV
	}
	Mo = l9
tW:
	*(*int64)(unsafe.Add(a, _consts[37])) = Mo
	if aep == 0 {
		hB = l9
		goto tT
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sl
	sm = sl
tS:
	aka = *(*int64)(unsafe.Add(a, uint32(bA)))
	if sm == aka {
		goto tX
	}
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+12)))
	aeq = 1
	*(*uint8)(unsafe.Add(a, uint32(bA)+12)) = uint8(aeq)
	*(*uint8)(unsafe.Add(a, uint32(fm)+15)) = uint8(JC)
	if JC != 0 {
		goto tY
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bA))) = sm
tZ:
	*(*int32)(unsafe.Add(a, uint32(fm)+8)) = bA
	Fn1703(m, c+384, fm+8, 1105101, 1)
	a = m.M
	aer = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	JE = aer + -1
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = JE
	if JE != 0 {
		goto t0
	}
	aes = 0
	*(*uint8)(unsafe.Add(a, uint32(bA)+12)) = uint8(aes)
	*(*int64)(unsafe.Add(a, uint32(bA))) = 0
t0:
	m.G0 = fm + 16
	aet = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if aet == 255 {
		goto t1
	}
	akb = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = akb
	akc = *(*int64)(unsafe.Add(a, uint32(c+856)))
	he = Fn1864(m, 20)
	a = m.M
	if he != 0 {
		goto t2
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t3:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ts:
	Fn1598(m, 0, fi+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
to:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tp:
	Mi = sf
	goto tq
tr:
	Jk = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if Jk == -1 {
		goto t3
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = Jk + 1
	goto tt
t4:
	j = hc
	goto a
tv:
	*(*int64)(unsafe.Add(a, uint32(hc)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hc)+4)) = ajY
	*(*int32)(unsafe.Add(a, uint32(hc))) = 1
	goto t4
t5:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tD:
	Fn1598(m, 0, fj+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tz:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tA:
	Mk = sh
	goto tB
tC:
	Jn = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if Jn == -1 {
		goto t5
	}
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = Jn + 1
	goto tE
tG:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 10
	Jq = 0
	ad0 = Fn1544(m, ah+16, Jq, Jq)
	a = m.M
	fk = ad0
	goto M
ck:
	adW = 2
	*(*uint8)(unsafe.Add(a, uint32(lC)+1)) = uint8(adW)
	Jp = Fn1159(m, lD, 1101409, 4)
	a = m.M
	if Jp != 0 {
		fk = Jp
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = lD
	Fn1734(m, ah+8, ah+16, 1105116, 1)
	a = m.M
	adX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if adX != 255 {
		aj3 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
		*(*int64)(unsafe.Add(a, uint32(ah)+16)) = aj3
		adY = Fn1550(m, ah+16)
		a = m.M
		fk = adY
		goto M
	}
	adZ = Fn1177(m, lD, aj1)
	a = m.M
	fk = adZ
	goto M
tH:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 10
	Jw = 0
	aec = Fn1544(m, y+16, Jw, Jw)
	a = m.M
	eD = aec
	goto D
cl:
	ad7 = 2
	*(*uint8)(unsafe.Add(a, uint32(lE)+1)) = uint8(ad7)
	Js = Fn1159(m, lF, 1101550, 6)
	a = m.M
	if Js != 0 {
		eD = Js
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = lF
	Fn1734(m, y+8, y+16, 1105116, 1)
	a = m.M
	ad8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ad8 != 255 {
		aj5 = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = aj5
		ad9 = Fn1550(m, y+16)
		a = m.M
		eD = ad9
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = lF
	Jt = ad1 & 1
	if Jt != 0 {
		goto t6
	}
	Ju = 1105086
t7:
	if Jt != 0 {
		goto t8
	}
	Jv = 5
t9:
	Fn1734(m, y+8, y+16, Ju, Jv)
	a = m.M
	aea = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aea == 255 {
		goto ua
	}
	aj6 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aj6
	aeb = Fn1550(m, y+16)
	a = m.M
	eD = aeb
	goto D
t6:
	Ju = 1105091
	goto t7
t8:
	Jv = 4
	goto t9
ua:
	eD = 0
	goto D
ub:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tO:
	Fn1598(m, 0, fl+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tK:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tL:
	Mm = sj
	goto tM
tN:
	Jz = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if Jz == -1 {
		goto ub
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = Jz + 1
	goto tP
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	ae8 = m.G0
	fq = ae8 - 16
	m.G0 = fq
	ae9 = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bD = *(*int32)(unsafe.Add(a, uint32(ae9)))
	Mt = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mt != 0 {
		ss = Mt
		goto uc
	}
	akn = *(*int64)(unsafe.Add(a, _consts[37]))
	hE = akn
ud:
	if hE == -1 {
		goto ue
	}
	afa = 0
	sr = hE + 1
	mc = *(*int64)(unsafe.Add(a, _consts[37]))
	afb = base.B2i32(mc == hE)
	if mc == hE {
		goto uf
	}
	Mu = mc
ug:
	*(*int64)(unsafe.Add(a, _consts[37])) = Mu
	if afb == 0 {
		hE = mc
		goto ud
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sr
	ss = sr
uc:
	ako = *(*int64)(unsafe.Add(a, uint32(bD)))
	if ss == ako {
		goto uh
	}
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+12)))
	afc = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+12)) = uint8(afc)
	*(*uint8)(unsafe.Add(a, uint32(fq)+15)) = uint8(JV)
	if JV != 0 {
		goto ui
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bD))) = ss
uj:
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = bD
	Fn1703(m, c+384, fq+8, 1105117, 1)
	a = m.M
	afd = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	JX = afd + -1
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = JX
	if JX != 0 {
		goto uk
	}
	afe = 0
	*(*uint8)(unsafe.Add(a, uint32(bD)+12)) = uint8(afe)
	*(*int64)(unsafe.Add(a, uint32(bD))) = 0
uk:
	m.G0 = fq + 16
	aff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if aff == 255 {
		goto cj
	}
	akp = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = akp
	akq = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hf = Fn1864(m, 20)
	a = m.M
	if hf != 0 {
		goto ul
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
um:
	goto cn
un:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tY:
	Fn1598(m, 0, fm+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tU:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tV:
	Mo = sl
	goto tW
tX:
	JD = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if JD == -1 {
		goto un
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = JD + 1
	goto tZ
t1:
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	aeu = m.G0
	fn = aeu - 16
	m.G0 = fn
	aev = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bB = *(*int32)(unsafe.Add(a, uint32(aev)))
	Mp = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mp != 0 {
		so = Mp
		goto uo
	}
	akd = *(*int64)(unsafe.Add(a, _consts[37]))
	hC = akd
up:
	if hC == -1 {
		goto uq
	}
	aew = 0
	sn = hC + 1
	ma = *(*int64)(unsafe.Add(a, _consts[37]))
	aex = base.B2i32(ma == hC)
	if ma == hC {
		goto ur
	}
	Mq = ma
us:
	*(*int64)(unsafe.Add(a, _consts[37])) = Mq
	if aex == 0 {
		hC = ma
		goto up
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sn
	so = sn
uo:
	ake = *(*int64)(unsafe.Add(a, uint32(bB)))
	if so == ake {
		goto ut
	}
	JF = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+12)))
	aey = 1
	*(*uint8)(unsafe.Add(a, uint32(bB)+12)) = uint8(aey)
	*(*uint8)(unsafe.Add(a, uint32(fn)+15)) = uint8(JF)
	if JF != 0 {
		goto uu
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bB))) = so
uv:
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = bB
	Fn1703(m, c+384, fn+8, 1105100, 1)
	a = m.M
	aez = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	JH = aez + -1
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = JH
	if JH != 0 {
		goto uw
	}
	aeA = 0
	*(*uint8)(unsafe.Add(a, uint32(bB)+12)) = uint8(aeA)
	*(*int64)(unsafe.Add(a, uint32(bB))) = 0
uw:
	m.G0 = fn + 16
	aeB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if aeB != 255 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1068)) = L
	aeC = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+1064)) = uint16(aeC)
	lG = c + 1064
	akf = *(*int64)(unsafe.Add(a, uint32(hd+-8)))
	aeD = m.G0
	ai = aeD - 32
	m.G0 = ai
	aeE = int32(*(*uint8)(unsafe.Add(a, uint32(lG))))
	if aeE != 0 {
		goto ux
	}
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+4))
	aeF = int32(*(*uint8)(unsafe.Add(a, uint32(lG)+1)))
	if aeF == 1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = lH
	Fn1734(m, ai+8, ai+16, 1105101, 1)
	a = m.M
	aeG = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if aeG == 255 {
		goto co
	}
	akg = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = akg
	aeH = Fn1550(m, ai+16)
	a = m.M
	fo = aeH
N:
	m.G0 = ai + 32
	if fo != 0 {
		j = fo
		goto a
	}
	JK = Fn1284(m, c+1064, hd+-152)
	a = m.M
	if JK != 0 {
		j = JK
		goto a
	}
	lI = c + 1064
	aeN = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	aeO = m.G0
	z = aeO - 32
	m.G0 = z
	aeP = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if aeP != 0 {
		goto uy
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+4))
	aeQ = int32(*(*uint8)(unsafe.Add(a, uint32(lI)+1)))
	if aeQ == 1 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = lJ
	Fn1734(m, z+8, z+16, 1105101, 1)
	a = m.M
	aeR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aeR == 255 {
		goto cp
	}
	aki = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aki
	aeS = Fn1550(m, z+16)
	a = m.M
	eE = aeS
E:
	m.G0 = z + 32
	if eE != 0 {
		j = eE
		goto a
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(c)+1064))
	if JQ&65280 == 0 {
		goto cq
	}
	if JQ&1 != 0 {
		goto cq
	}
	aeZ = *(*int32)(unsafe.Add(a, uint32(c)+1068))
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = aeZ
	ae0 = m.G0
	fp = ae0 - 16
	m.G0 = fp
	ae1 = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bC = *(*int32)(unsafe.Add(a, uint32(ae1)))
	Mr = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mr != 0 {
		sq = Mr
		goto uz
	}
	akl = *(*int64)(unsafe.Add(a, _consts[37]))
	hD = akl
uA:
	if hD == -1 {
		goto uB
	}
	ae2 = 0
	sp = hD + 1
	mb = *(*int64)(unsafe.Add(a, _consts[37]))
	ae3 = base.B2i32(mb == hD)
	if mb == hD {
		goto uC
	}
	Ms = mb
uD:
	*(*int64)(unsafe.Add(a, _consts[37])) = Ms
	if ae3 == 0 {
		hD = mb
		goto uA
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sp
	sq = sp
uz:
	akm = *(*int64)(unsafe.Add(a, uint32(bC)))
	if sq == akm {
		goto uE
	}
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+12)))
	ae4 = 1
	*(*uint8)(unsafe.Add(a, uint32(bC)+12)) = uint8(ae4)
	*(*uint8)(unsafe.Add(a, uint32(fp)+15)) = uint8(JR)
	if JR != 0 {
		goto uF
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bC))) = sq
uG:
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = bC
	Fn1703(m, c+384, fp+8, 1105084, 1)
	a = m.M
	ae5 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	JT = ae5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = JT
	if JT != 0 {
		goto uH
	}
	ae6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bC)+12)) = uint8(ae6)
	*(*int64)(unsafe.Add(a, uint32(bC))) = 0
uH:
	m.G0 = fp + 16
	ae7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if ae7 != 255 {
		goto ci
	}
cq:
	JU = JB + -160
	if JU != 0 {
		hd = hd + 160
		JB = JU
		goto tR
	}
	goto um
uI:
	j = he
	goto a
t2:
	*(*int64)(unsafe.Add(a, uint32(he)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(he)+4)) = akc
	*(*int32)(unsafe.Add(a, uint32(he))) = 1
	goto uI
uJ:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
uu:
	Fn1598(m, 0, fn+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
uq:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ur:
	Mq = sn
	goto us
ut:
	JG = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if JG == -1 {
		goto uJ
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = JG + 1
	goto uv
ux:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 10
	JJ = 0
	aeM = Fn1544(m, ai+16, JJ, JJ)
	a = m.M
	fo = aeM
	goto N
co:
	aeI = 2
	*(*uint8)(unsafe.Add(a, uint32(lG)+1)) = uint8(aeI)
	JI = Fn1159(m, lH, 1101409, 4)
	a = m.M
	if JI != 0 {
		fo = JI
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = lH
	Fn1734(m, ai+8, ai+16, 1105116, 1)
	a = m.M
	aeJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if aeJ != 255 {
		akh = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(ai)+16)) = akh
		aeK = Fn1550(m, ai+16)
		a = m.M
		fo = aeK
		goto N
	}
	aeL = Fn1177(m, lH, akf)
	a = m.M
	fo = aeL
	goto N
uy:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 10
	JP = 0
	aeY = Fn1544(m, z+16, JP, JP)
	a = m.M
	eE = aeY
	goto E
cp:
	aeT = 2
	*(*uint8)(unsafe.Add(a, uint32(lI)+1)) = uint8(aeT)
	JL = Fn1159(m, lJ, 1101550, 6)
	a = m.M
	if JL != 0 {
		eE = JL
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = lJ
	Fn1734(m, z+8, z+16, 1105116, 1)
	a = m.M
	aeU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aeU != 255 {
		akj = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = akj
		aeV = Fn1550(m, z+16)
		a = m.M
		eE = aeV
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = lJ
	JM = aeN & 1
	if JM != 0 {
		goto uK
	}
	JN = 1105086
uL:
	if JM != 0 {
		goto uM
	}
	JO = 5
uN:
	Fn1734(m, z+8, z+16, JN, JO)
	a = m.M
	aeW = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aeW == 255 {
		goto uO
	}
	akk = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = akk
	aeX = Fn1550(m, z+16)
	a = m.M
	eE = aeX
	goto E
uK:
	JN = 1105091
	goto uL
uM:
	JO = 4
	goto uN
uO:
	eE = 0
	goto E
uP:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
uF:
	Fn1598(m, 0, fp+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
uB:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
uC:
	Ms = sp
	goto uD
uE:
	JS = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if JS == -1 {
		goto uP
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = JS + 1
	goto uG
uQ:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ui:
	Fn1598(m, 0, fq+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ue:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
uf:
	Mu = sr
	goto ug
uh:
	JW = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if JW == -1 {
		goto uQ
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = JW + 1
	goto uj
uR:
	j = hf
	goto a
ul:
	*(*int64)(unsafe.Add(a, uint32(hf)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hf)+4)) = akq
	*(*int32)(unsafe.Add(a, uint32(hf))) = 1
	goto uR
uS:
	j = fr
	goto a
sT:
	*(*int32)(unsafe.Add(a, uint32(fr)+16)) = JZ
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = JZ
	afg = *(*int32)(unsafe.Add(a, uint32(JY)+8))
	*(*int32)(unsafe.Add(a, uint32(fr)+8)) = afg
	akr = *(*int64)(unsafe.Add(a, uint32(JY)))
	*(*int64)(unsafe.Add(a, uint32(fr))) = akr
	goto uS
uT:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sO:
	Fn1598(m, 0, fs+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sK:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sL:
	Mw = st
	goto sM
sN:
	J1 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if J1 == -1 {
		goto uT
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = J1 + 1
	goto sP
sR:
	afp = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+585)) = uint8(afp)
	J3 = Fn1159(m, L, 1101468, 15)
	a = m.M
	if J3 != 0 {
		j = J3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	afq = m.G0
	ft = afq - 16
	m.G0 = ft
	afr = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bF = *(*int32)(unsafe.Add(a, uint32(afr)))
	Mx = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mx != 0 {
		sw = Mx
		goto uU
	}
	akw = *(*int64)(unsafe.Add(a, _consts[37]))
	hG = akw
uV:
	if hG == -1 {
		goto uW
	}
	afs = 0
	sv = hG + 1
	me = *(*int64)(unsafe.Add(a, _consts[37]))
	aft = base.B2i32(me == hG)
	if me == hG {
		goto uX
	}
	My = me
uY:
	*(*int64)(unsafe.Add(a, _consts[37])) = My
	if aft == 0 {
		hG = me
		goto uV
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sv
	sw = sv
uU:
	akx = *(*int64)(unsafe.Add(a, uint32(bF)))
	if sw == akx {
		goto uZ
	}
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+12)))
	afu = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+12)) = uint8(afu)
	*(*uint8)(unsafe.Add(a, uint32(ft)+15)) = uint8(J4)
	if J4 != 0 {
		goto u0
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bF))) = sw
u1:
	*(*int32)(unsafe.Add(a, uint32(ft)+8)) = bF
	Fn1703(m, c+384, ft+8, 1105116, 1)
	a = m.M
	afv = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	J6 = afv + -1
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = J6
	if J6 != 0 {
		goto u2
	}
	afw = 0
	*(*uint8)(unsafe.Add(a, uint32(bF)+12)) = uint8(afw)
	*(*int64)(unsafe.Add(a, uint32(bF))) = 0
u2:
	m.G0 = ft + 16
	afx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if afx == 255 {
		goto u3
	}
	aky = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = aky
	akz = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hh = Fn1864(m, 20)
	a = m.M
	if hh != 0 {
		goto u4
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u5:
	j = hg
	goto a
sS:
	*(*int64)(unsafe.Add(a, uint32(hg)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hg)+4)) = akv
	*(*int32)(unsafe.Add(a, uint32(hg))) = 1
	goto u5
u6:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u0:
	Fn1598(m, 0, ft+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
uW:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
uX:
	My = sv
	goto uY
uZ:
	J5 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if J5 == -1 {
		goto u6
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = J5 + 1
	goto u1
u3:
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	afy = m.G0
	fu = afy - 16
	m.G0 = fu
	afz = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bG = *(*int32)(unsafe.Add(a, uint32(afz)))
	Mz = *(*int64)(unsafe.Add(a, _consts[36]))
	if Mz != 0 {
		sy = Mz
		goto u7
	}
	akA = *(*int64)(unsafe.Add(a, _consts[37]))
	hH = akA
u8:
	if hH == -1 {
		goto u9
	}
	afA = 0
	sx = hH + 1
	mf = *(*int64)(unsafe.Add(a, _consts[37]))
	afB = base.B2i32(mf == hH)
	if mf == hH {
		goto va
	}
	MA = mf
vb:
	*(*int64)(unsafe.Add(a, _consts[37])) = MA
	if afB == 0 {
		hH = mf
		goto u8
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sx
	sy = sx
u7:
	akB = *(*int64)(unsafe.Add(a, uint32(bG)))
	if sy == akB {
		goto vc
	}
	J7 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+12)))
	afC = 1
	*(*uint8)(unsafe.Add(a, uint32(bG)+12)) = uint8(afC)
	*(*uint8)(unsafe.Add(a, uint32(fu)+15)) = uint8(J7)
	if J7 != 0 {
		goto vd
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bG))) = sy
ve:
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = bG
	Fn1703(m, c+384, fu+8, 1105100, 1)
	a = m.M
	afD = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	J9 = afD + -1
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = J9
	if J9 != 0 {
		goto vf
	}
	afE = 0
	*(*uint8)(unsafe.Add(a, uint32(bG)+12)) = uint8(afE)
	*(*int64)(unsafe.Add(a, uint32(bG))) = 0
vf:
	m.G0 = fu + 16
	afF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if afF == 255 {
		goto vg
	}
	akC = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = akC
	akD = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hi = Fn1864(m, 20)
	a = m.M
	if hi != 0 {
		goto vh
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vi:
	j = hh
	goto a
u4:
	*(*int64)(unsafe.Add(a, uint32(hh)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hh)+4)) = akz
	*(*int32)(unsafe.Add(a, uint32(hh))) = 1
	goto vi
vj:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vd:
	Fn1598(m, 0, fu+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u9:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
va:
	MA = sx
	goto vb
vc:
	J8 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if J8 == -1 {
		goto vj
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = J8 + 1
	goto ve
vg:
	*(*int32)(unsafe.Add(a, uint32(c)+1068)) = L
	afG = 512
	*(*uint16)(unsafe.Add(a, uint32(c)+1064)) = uint16(afG)
	MK = *(*float64)(unsafe.Add(a, uint32(c)+184))
	Ka = Fn1159(m, L, 1102174, 18)
	a = m.M
	if Ka != 0 {
		j = Ka
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	afH = m.G0
	fv = afH - 16
	m.G0 = fv
	afI = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bH = *(*int32)(unsafe.Add(a, uint32(afI)))
	MB = *(*int64)(unsafe.Add(a, _consts[36]))
	if MB != 0 {
		sA = MB
		goto vk
	}
	akE = *(*int64)(unsafe.Add(a, _consts[37]))
	hI = akE
vl:
	if hI == -1 {
		goto vm
	}
	afJ = 0
	sz = hI + 1
	mg = *(*int64)(unsafe.Add(a, _consts[37]))
	afK = base.B2i32(mg == hI)
	if mg == hI {
		goto vn
	}
	MC = mg
vo:
	*(*int64)(unsafe.Add(a, _consts[37])) = MC
	if afK == 0 {
		hI = mg
		goto vl
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sz
	sA = sz
vk:
	akF = *(*int64)(unsafe.Add(a, uint32(bH)))
	if sA == akF {
		goto vp
	}
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+12)))
	afL = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+12)) = uint8(afL)
	*(*uint8)(unsafe.Add(a, uint32(fv)+15)) = uint8(Kb)
	if Kb != 0 {
		goto vq
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bH))) = sA
vr:
	*(*int32)(unsafe.Add(a, uint32(fv)+8)) = bH
	Fn1703(m, c+384, fv+8, 1105116, 1)
	a = m.M
	afM = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	Kd = afM + -1
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = Kd
	if Kd != 0 {
		goto vs
	}
	afN = 0
	*(*uint8)(unsafe.Add(a, uint32(bH)+12)) = uint8(afN)
	*(*int64)(unsafe.Add(a, uint32(bH))) = 0
vs:
	m.G0 = fv + 16
	afO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if afO == 255 {
		goto vt
	}
	akG = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = akG
	akH = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hj = Fn1864(m, 20)
	a = m.M
	if hj != 0 {
		goto vu
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vv:
	j = hi
	goto a
vh:
	*(*int64)(unsafe.Add(a, uint32(hi)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hi)+4)) = akD
	*(*int32)(unsafe.Add(a, uint32(hi))) = 1
	goto vv
vw:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vq:
	Fn1598(m, 0, fv+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vm:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vn:
	MC = sz
	goto vo
vp:
	Kc = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if Kc == -1 {
		goto vw
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = Kc + 1
	goto vr
vt:
	if uint64(base.I64_reinterpret_f64(MK)<<1) < 18437736874454810624 {
		goto vx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = L
	afP = m.G0
	fw = afP - 16
	m.G0 = fw
	afQ = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bI = *(*int32)(unsafe.Add(a, uint32(afQ)))
	MD = *(*int64)(unsafe.Add(a, _consts[36]))
	if MD != 0 {
		sC = MD
		goto vy
	}
	akI = *(*int64)(unsafe.Add(a, _consts[37]))
	hJ = akI
vz:
	if hJ == -1 {
		goto vA
	}
	afR = 0
	sB = hJ + 1
	mh = *(*int64)(unsafe.Add(a, _consts[37]))
	afS = base.B2i32(mh == hJ)
	if mh == hJ {
		goto vB
	}
	ME = mh
vC:
	*(*int64)(unsafe.Add(a, _consts[37])) = ME
	if afS == 0 {
		hJ = mh
		goto vz
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sB
	sC = sB
vy:
	akJ = *(*int64)(unsafe.Add(a, uint32(bI)))
	if sC == akJ {
		goto vD
	}
	Ke = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+12)))
	afT = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+12)) = uint8(afT)
	*(*uint8)(unsafe.Add(a, uint32(fw)+15)) = uint8(Ke)
	if Ke != 0 {
		goto vE
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bI))) = sC
vF:
	*(*int32)(unsafe.Add(a, uint32(fw)+8)) = bI
	Fn1703(m, c+384, fw+8, 1105095, 4)
	a = m.M
	afU = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	Kg = afU + -1
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = Kg
	if Kg != 0 {
		goto vG
	}
	afV = 0
	*(*uint8)(unsafe.Add(a, uint32(bI)+12)) = uint8(afV)
	*(*int64)(unsafe.Add(a, uint32(bI))) = 0
vG:
	m.G0 = fw + 16
	afW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if afW == 255 {
		hm = 0
		goto O
	}
	akK = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = akK
	akL = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hk = Fn1864(m, 20)
	a = m.M
	if hk != 0 {
		goto vH
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vI:
	j = hj
	goto a
vu:
	*(*int64)(unsafe.Add(a, uint32(hj)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hj)+4)) = akH
	*(*int32)(unsafe.Add(a, uint32(hj))) = 1
	goto vI
O:
	if hm != 0 {
		j = hm
		goto a
	}
	lK = c + 1064
	af6 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	af7 = m.G0
	aj = af7 - 32
	m.G0 = aj
	af8 = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	if af8 != 0 {
		goto vJ
	}
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	af9 = int32(*(*uint8)(unsafe.Add(a, uint32(lK)+1)))
	if af9 == 1 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = lL
	Fn1734(m, aj+8, aj+16, 1105101, 1)
	a = m.M
	aga = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if aga == 255 {
		goto cr
	}
	akQ = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = akQ
	agb = Fn1550(m, aj+16)
	a = m.M
	fy = agb
P:
	m.G0 = aj + 32
	if fy != 0 {
		j = fy
		goto a
	}
	lM = c + 1064
	agh = *(*int32)(unsafe.Add(a, uint32(c)+196))
	agi = m.G0
	ak = agi - 32
	m.G0 = ak
	agj = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	if agj != 0 {
		goto vK
	}
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	agk = int32(*(*uint8)(unsafe.Add(a, uint32(lM)+1)))
	if agk == 1 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = lN
	Fn1734(m, ak+8, ak+16, 1105101, 1)
	a = m.M
	agl = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if agl == 255 {
		goto cs
	}
	akS = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = akS
	agm = Fn1550(m, ak+16)
	a = m.M
	fz = agm
Q:
	m.G0 = ak + 32
	if fz != 0 {
		j = fz
		goto a
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(c)+1064))
	if Kp&65280 == 0 {
		goto aL
	}
	if Kp&1 != 0 {
		goto aL
	}
	ags = *(*int32)(unsafe.Add(a, uint32(c)+1068))
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = ags
	agt = m.G0
	fA = agt - 16
	m.G0 = fA
	agu = *(*int32)(unsafe.Add(a, uint32(c+856)))
	bK = *(*int32)(unsafe.Add(a, uint32(agu)))
	MH = *(*int64)(unsafe.Add(a, _consts[36]))
	if MH != 0 {
		sG = MH
		goto vL
	}
	akU = *(*int64)(unsafe.Add(a, _consts[37]))
	hL = akU
vM:
	if hL == -1 {
		goto vN
	}
	agv = 0
	sF = hL + 1
	mj = *(*int64)(unsafe.Add(a, _consts[37]))
	agw = base.B2i32(mj == hL)
	if mj == hL {
		goto vO
	}
	MI = mj
vP:
	*(*int64)(unsafe.Add(a, _consts[37])) = MI
	if agw == 0 {
		hL = mj
		goto vM
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sF
	sG = sF
vL:
	akV = *(*int64)(unsafe.Add(a, uint32(bK)))
	if sG == akV {
		goto vQ
	}
	Kq = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+12)))
	agx = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+12)) = uint8(agx)
	*(*uint8)(unsafe.Add(a, uint32(fA)+15)) = uint8(Kq)
	if Kq != 0 {
		goto vR
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bK))) = sG
vS:
	*(*int32)(unsafe.Add(a, uint32(fA)+8)) = bK
	Fn1703(m, c+384, fA+8, 1105084, 1)
	a = m.M
	agy = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	Ks = agy + -1
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = Ks
	if Ks != 0 {
		goto vT
	}
	agz = 0
	*(*uint8)(unsafe.Add(a, uint32(bK)+12)) = uint8(agz)
	*(*int64)(unsafe.Add(a, uint32(bK))) = 0
vT:
	m.G0 = fA + 16
	agA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if agA == 255 {
		goto aL
	}
	akW = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = akW
	akX = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hn = Fn1864(m, 20)
	a = m.M
	if hn != 0 {
		goto vU
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vx:
	Kh = c + 856
	afX = Fn1521(m, MK, Kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = L
	afY = m.G0
	fx = afY - 16
	m.G0 = fx
	afZ = *(*int32)(unsafe.Add(a, uint32(c+336)))
	bJ = *(*int32)(unsafe.Add(a, uint32(afZ)))
	MF = *(*int64)(unsafe.Add(a, _consts[36]))
	if MF != 0 {
		sE = MF
		goto vV
	}
	akM = *(*int64)(unsafe.Add(a, _consts[37]))
	hK = akM
vW:
	if hK == -1 {
		goto vX
	}
	af0 = 0
	sD = hK + 1
	mi = *(*int64)(unsafe.Add(a, _consts[37]))
	af1 = base.B2i32(mi == hK)
	if mi == hK {
		goto vY
	}
	MG = mi
vZ:
	*(*int64)(unsafe.Add(a, _consts[37])) = MG
	if af1 == 0 {
		hK = mi
		goto vW
	}
	*(*int64)(unsafe.Add(a, _consts[36])) = sD
	sE = sD
vV:
	akN = *(*int64)(unsafe.Add(a, uint32(bJ)))
	if sE == akN {
		goto v0
	}
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+12)))
	af2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ)+12)) = uint8(af2)
	*(*uint8)(unsafe.Add(a, uint32(fx)+15)) = uint8(Ki)
	if Ki != 0 {
		goto v1
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bJ))) = sE
v2:
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = bJ
	Fn1703(m, c+384, fx+8, Kh, afX)
	a = m.M
	af3 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	Kk = af3 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = Kk
	if Kk != 0 {
		goto v3
	}
	af4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ)+12)) = uint8(af4)
	*(*int64)(unsafe.Add(a, uint32(bJ))) = 0
v3:
	m.G0 = fx + 16
	af5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if af5 == 255 {
		hm = 0
		goto O
	}
	akO = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = akO
	akP = *(*int64)(unsafe.Add(a, uint32(c+856)))
	hl = Fn1864(m, 20)
	a = m.M
	if hl != 0 {
		goto v4
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v5:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vE:
	Fn1598(m, 0, fw+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vA:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vB:
	ME = sB
	goto vC
vD:
	Kf = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if Kf == -1 {
		goto v5
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = Kf + 1
	goto vF
v6:
	hm = hk
	goto O
vH:
	*(*int64)(unsafe.Add(a, uint32(hk)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hk)+4)) = akL
	*(*int32)(unsafe.Add(a, uint32(hk))) = 1
	goto v6
v7:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v1:
	Fn1598(m, 0, fx+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vX:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vY:
	MG = sD
	goto vZ
v0:
	Kj = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if Kj == -1 {
		goto v7
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = Kj + 1
	goto v2
v8:
	hm = hl
	goto O
v4:
	*(*int64)(unsafe.Add(a, uint32(hl)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hl)+4)) = akP
	*(*int32)(unsafe.Add(a, uint32(hl))) = 1
	goto v8
vJ:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 10
	Km = 0
	agg = Fn1544(m, aj+16, Km, Km)
	a = m.M
	fy = agg
	goto P
cr:
	agc = 2
	*(*uint8)(unsafe.Add(a, uint32(lK)+1)) = uint8(agc)
	Kl = Fn1159(m, lL, 1102192, 14)
	a = m.M
	if Kl != 0 {
		fy = Kl
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = lL
	Fn1734(m, aj+8, aj+16, 1105116, 1)
	a = m.M
	agd = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if agd != 255 {
		akR = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(aj)+16)) = akR
		age = Fn1550(m, aj+16)
		a = m.M
		fy = age
		goto P
	}
	agf = Fn1177(m, lL, base.I64_extend_i32_u(af6))
	a = m.M
	fy = agf
	goto P
vK:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 10
	Ko = 0
	agr = Fn1544(m, ak+16, Ko, Ko)
	a = m.M
	fz = agr
	goto Q
cs:
	agn = 2
	*(*uint8)(unsafe.Add(a, uint32(lM)+1)) = uint8(agn)
	Kn = Fn1159(m, lN, 1102206, 14)
	a = m.M
	if Kn != 0 {
		fz = Kn
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = lN
	Fn1734(m, ak+8, ak+16, 1105116, 1)
	a = m.M
	ago = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if ago != 255 {
		akT = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(ak)+16)) = akT
		agp = Fn1550(m, ak+16)
		a = m.M
		fz = agp
		goto Q
	}
	agq = Fn1177(m, lN, base.I64_extend_i32_u(agh))
	a = m.M
	fz = agq
	goto Q
aL:
	agB = *(*int32)(unsafe.Add(a, uint32(c)+228))
	agC = *(*int32)(unsafe.Add(a, uint32(c)+232))
	Kt = Fn1297(m, c+584, 1101483, 15, agB, agC)
	a = m.M
	if Kt != 0 {
		j = Kt
		goto a
	}
	agD = *(*int32)(unsafe.Add(a, uint32(c)+240))
	agE = *(*int32)(unsafe.Add(a, uint32(c)+244))
	Ku = Fn1297(m, c+584, 1101498, 21, agD, agE)
	a = m.M
	if Ku != 0 {
		j = Ku
		goto a
	}
	lO = c + 584
	agF = *(*int32)(unsafe.Add(a, uint32(c)+260))
	agG = m.G0
	al = agG - 32
	m.G0 = al
	agH = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	if agH != 0 {
		goto v9
	}
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	agI = int32(*(*uint8)(unsafe.Add(a, uint32(lO)+1)))
	if agI == 1 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = lP
	Fn1734(m, al+8, al+16, 1105101, 1)
	a = m.M
	agJ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if agJ == 255 {
		goto ct
	}
	akY = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = akY
	agK = Fn1550(m, al+16)
	a = m.M
	fB = agK
R:
	m.G0 = al + 32
	if fB != 0 {
		j = fB
		goto a
	}
	agQ = *(*int32)(unsafe.Add(a, uint32(c)+252))
	agR = *(*int32)(unsafe.Add(a, uint32(c)+256))
	Kx = Fn1297(m, c+584, 1101526, 18, agQ, agR)
	a = m.M
	if Kx != 0 {
		j = Kx
		goto a
	}
	ak0 = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = ak0
	rN = c + 856
	Ky = 0
	agS = m.G0
	cL = agS - 16
	m.G0 = cL
	agT = int32(*(*uint8)(unsafe.Add(a, uint32(rN))))
	if agT != 0 {
		ho = Ky
		goto aM
	}
	agU = int32(*(*uint8)(unsafe.Add(a, uint32(rN)+1)))
	if agU == 0 {
		ho = Ky
		goto aM
	}
	agV = *(*int32)(unsafe.Add(a, uint32(rN)+4))
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = agV
	Fn1734(m, cL, cL+8, 1105084, 1)
	a = m.M
	agW = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if agW == 255 {
		ho = 0
		goto aM
	}
	ak1 = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = ak1
	agX = Fn1550(m, cL+8)
	a = m.M
	ho = agX
aM:
	m.G0 = cL + 16
	if ho != 0 {
		j = ho
		goto a
	}
	cM = c + 184
	Fn1075(m, c+200)
	a = m.M
	Kz = *(*int32)(unsafe.Add(a, uint32(cM)+32))
	KA = *(*int32)(unsafe.Add(a, uint32(cM)+36))
	if KA == 0 {
		goto wa
	}
	KB = KA
	rO = Kz
wb:
	Fn1073(m, rO)
	a = m.M
	KC = KB + -1
	if KC != 0 {
		KB = KC
		rO = rO + 160
		goto wb
	}
wa:
	agY = *(*int32)(unsafe.Add(a, uint32(cM)+28))
	if agY == 0 {
		goto wc
	}
	Fn1867(m, Kz)
	a = m.M
wc:
	agZ = *(*int32)(unsafe.Add(a, uint32(cM)+40))
	if agZ == 0 {
		goto wd
	}
	ag0 = *(*int32)(unsafe.Add(a, uint32(cM)+44))
	Fn1867(m, ag0)
	a = m.M
wd:
	ag1 = *(*int32)(unsafe.Add(a, uint32(cM)+52))
	if ag1 == 0 {
		goto we
	}
	ag2 = *(*int32)(unsafe.Add(a, uint32(cM)+56))
	Fn1867(m, ag2)
	a = m.M
we:
	ag3 = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if ag3 == 0 {
		goto wf
	}
	ag4 = *(*int32)(unsafe.Add(a, uint32(cM)+68))
	Fn1867(m, ag4)
	a = m.M
wf:
	if lz == 0 {
		goto cu
	}
	bL = c + 720
	Fn1077(m, bL)
	a = m.M
	Fn1077(m, c+760)
	a = m.M
	KD = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	KE = *(*int32)(unsafe.Add(a, uint32(bL)+116))
	if KE == 0 {
		goto wg
	}
	KF = KE
	rP = KD
wh:
	Fn1077(m, rP)
	a = m.M
	KG = KF + -1
	if KG != 0 {
		KF = KG
		rP = rP + 40
		goto wh
	}
wg:
	ag5 = *(*int32)(unsafe.Add(a, uint32(bL)+108))
	if ag5 == 0 {
		goto wi
	}
	Fn1867(m, KD)
	a = m.M
wi:
	KH = *(*int32)(unsafe.Add(a, uint32(bL)+124))
	KI = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if KI == 0 {
		goto wj
	}
	KJ = KI
	rQ = KH
wk:
	Fn1077(m, rQ)
	a = m.M
	KK = KJ + -1
	if KK != 0 {
		KJ = KK
		rQ = rQ + 40
		goto wk
	}
wj:
	ag6 = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	if ag6 == 0 {
		goto wl
	}
	Fn1867(m, KH)
	a = m.M
wl:
	KL = *(*int32)(unsafe.Add(a, uint32(bL)+96))
	if KL == 0 {
		goto wm
	}
	ag7 = *(*int32)(unsafe.Add(a, uint32(bL)+92))
	Fn1867(m, ag7+(KL^-1)<<2&-8)
	a = m.M
wm:
	KM = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	KN = *(*int32)(unsafe.Add(a, uint32(bL)+88))
	if KN == 0 {
		goto wn
	}
	KO = KN
	rR = KM
wo:
	Fn1066(m, rR)
	a = m.M
	KP = KO + -1
	if KP != 0 {
		KO = KP
		rR = rR + 136
		goto wo
	}
wn:
	ag8 = *(*int32)(unsafe.Add(a, uint32(bL)+80))
	if ag8 == 0 {
		goto cu
	}
	Fn1867(m, KM)
	a = m.M
cu:
	lQ = c
	lR = 0
	goto S
wp:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vR:
	Fn1598(m, 0, fA+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vN:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vO:
	MI = sF
	goto vP
vQ:
	Kr = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if Kr == -1 {
		goto wp
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = Kr + 1
	goto vS
wq:
	j = hn
	goto a
vU:
	*(*int64)(unsafe.Add(a, uint32(hn)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hn)+4)) = akX
	*(*int32)(unsafe.Add(a, uint32(hn))) = 1
	goto wq
v9:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 10
	Kw = 0
	agP = Fn1544(m, al+16, Kw, Kw)
	a = m.M
	fB = agP
	goto R
ct:
	agL = 2
	*(*uint8)(unsafe.Add(a, uint32(lO)+1)) = uint8(agL)
	Kv = Fn1159(m, lP, 1101519, 7)
	a = m.M
	if Kv != 0 {
		fB = Kv
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = lP
	Fn1734(m, al+8, al+16, 1105116, 1)
	a = m.M
	agM = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if agM != 255 {
		akZ = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(al)+16)) = akZ
		agN = Fn1550(m, al+16)
		a = m.M
		fB = agN
		goto R
	}
	agO = Fn1177(m, lP, base.I64_extend_i32_u(agF))
	a = m.M
	fB = agO
	goto R
wr:
	j = hp
	goto a
sH:
	*(*int64)(unsafe.Add(a, uint32(hp)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hp)+4)) = ak3
	*(*int32)(unsafe.Add(a, uint32(hp))) = 1
	goto wr
ws:
	j = hq
	goto a
sG:
	*(*int64)(unsafe.Add(a, uint32(hq)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(hq)+4)) = ak5
	*(*int32)(unsafe.Add(a, uint32(hq))) = 1
	goto ws
rX:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
wt:
	dc = fC
	goto i
cF:
	*(*int32)(unsafe.Add(a, uint32(fC)+16)) = ahu
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = aht
	ahv = *(*int32)(unsafe.Add(a, uint32(Lb)+8))
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = ahv
	ak6 = *(*int64)(unsafe.Add(a, uint32(Lb)))
	*(*int64)(unsafe.Add(a, uint32(fC))) = ak6
	goto wt
}
