//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p59"
	"unsafe"
)

func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 84134
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+104287, b)
	a = m.M
a:
	H = m.G1
	Fn269(m, H+83651, 701, H+2151)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn269(m, L+83651, 701, L+2151)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	p = Fn437(m, ai, ah+32, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+872340+A<<2)+2952))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn401(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+84134, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < t {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 84134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+104287, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var du, h3, b, h4, cv, cw, dv, h5, h6, Q, bv, h7, h8, h9, bw, dw int32
	var f, dx, ia, ib, ic, id, bx, ie, ig, ih, dy, dz, dA, dB, dC, cx int32
	var by, ii, cy, dD, ij, ik, dE, il, im, dF, dG, in, io, dH, dI, dJ int32
	var dK, dL, c, ip, iq, ir, is, it, iu, iv, iw, ix, iy, dM, dN, dO int32
	var iz, iA, A, dP, dQ, cz, dR, dS, iB, iC, B, dT, cA, dU, dV, dW int32
	var dX, dY, iD, iE, cB, dZ, cC, d0, d1, d2, cD, cE, bz, d3, d4, d5 int32
	var d6, R, d7, iF, cF, iG, aK, d8, d9, iH, iI, iJ, ea, E, iK, iL int32
	var cG, cH, eb, ec, ed, ee, an, aL, ef, eg, eh, ao, ei, ej, ek, el int32
	var y, em, en, iM, iN, i, d, C, eo, ep, cI, eq, er, iO, iP, iQ int32
	var bA, es, et, eu, ev, iR, iS, iT, ew, ex, o, bB, cJ, ey, ez, iU int32
	var bC, ap, aM, F, G, cK, H, eA, iV, j, eB, eC, eD, eE, eF, iW int32
	var iX, k, eG, eH, bD, cL, eI, iY, iZ, eJ, eK, bE, eL, i0, cM, bF int32
	var eM, i1, eN, cN, eO, eP, aN, i2, i3, i4, i5, cO, eQ, eR, i6, i7 int32
	var i8, bG, eS, bH, eT, cP, eU, eV, eW, cQ, eX, aO, aP, aQ, eY, eZ int32
	var r, e0, e1, i9, ja, bI, aq, e2, jb, ar, jc, aR, e3, jd, je, e4 int32
	var e5, e6, e7, e8, e9, e, h, p, fa, fb, fc, fd, fe, ff, bJ, jf int32
	var jg, fg, bK, fh, fi, z, l, fj, jh, fk, ji, jj, jk, jl, aS, cR int32
	var fl, fm, jm, fn, jn, jo, jp, jq, jr, fo, js, fp, jt, aT, fq, ju int32
	var fr, bL, fs, ft, n, fu, jv, fv, jw, jx, jy, jz, aU, cS, fw, fx int32
	var jA, fy, jB, jC, jD, jE, jF, fz, jG, fA, jH, aV, fB, jI, fC, aW int32
	var fD, fE, fF, fG, fH, jJ, jK, jL, jM, jN, bM, jO, jP, N, jQ, fI int32
	var jR, fJ, jS, jT, u, fK, fL, jU, fM, jV, fN, jW, jX, fO, jY, jZ int32
	var j0, j1, fP, fQ, cT, O, fR, fS, j2, fT, j3, fU, j4, j5, v, fV int32
	var fW, j6, fX, j7, fY, j8, j9, fZ, ka, kb, kc, kd, cU, f0, bN, f1 int32
	var f2, f3, f4, g, ke, aX, kf, kg, cV, kh, ki, kj, kk, f5, I, kl int32
	var km, kn, ko, kp, cW, f6, f7, f8, f9, ga, gb, gc, kq, kr, ks, kt int32
	var ku, as, kv, kw, w, kx, aY, ky, kz, cX, kA, kB, kC, J, kD, kE int32
	var kF, kG, kH, cY, gd, ge, gf, kI, aZ, gg, gh, gi, gj, gk, kJ, kK int32
	var kL, kM, kN, kO, kP, x, kQ, a0, kR, kS, cZ, kT, kU, kV, K, kW int32
	var kX, kY, kZ, k0, c0, gl, gm, gn, k1, a1, gp, gq, gr, gs, k2, k3 int32
	var at, gt, gu, gv, bO, gw, gx, gy, gz, q, gA, gB, k4, k5, S, gC int32
	var gD, c1, gE, gF, k6, k7, au, gG, gH, gI, k8, gJ, gK, gL, gM, a2 int32
	var gN, k9, la, a3, c2, a4, a5, a6, gO, gP, gQ, lb, lc, D, gR, gS int32
	var gT, gU, gV, ld, le, c3, gW, c4, gX, gY, gZ, bP, g0, g1, g2, g3 int32
	var c5, c6, av, c7, c8, c9, T, U, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, bQ, da, db, dc, dd, de, df, dg, dh, hd, he, lf, lg, lh, li int32
	var lj, bR, di, dj, dk, dl, dm, dn, hf, hg, hh, hi, hj, hk, hl, hm int32
	var do, dp, dq, dr, ds, hn, ho, hp, hq, hr, hs, s, t, ht, hu, hv int32
	var hw, L, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, hx, aw, ax, ay, az int32
	var V, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, hy, hz, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, hA, hB, bl, bm, W int32
	var bn, bo, ch, X, Y, Z, bp, bq, br, bs, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, dt, ci, cj, ck, cl, cm, cn, co, cp, cq, hL, hM, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, aj, ak, al, cr, cs, ct, hZ, h0, P, am, cu, h1 int32
	var h2, bt, bu int32
	var lk int64
	_, _, _, _, _, _, _, _, _ = h9, ih, iT, i5, i8, jN, ku, kN, lj
	du = 0
	h3 = m.G0
	b = h3 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	h4 = m.G1
	lk = *(*int64)(unsafe.Add(a, uint32(h4)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lk
	if l3 == du {
		goto ab
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv < 0 {
		goto c
	}
	if cv == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx + 33423
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx + 104833
	ie = m.G12
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, bx+104287, b+112)
	a = m.M
c:
	dB = m.G1
	Fn3081(m, dB+33396, 224, dB+843)
	a = m.M
	bt = b
	bu = 0
j:
	m.G0 = bt + 176
	return bu
k:
	cu = *(*int32)(unsafe.Add(a, uint32(P)+164))
	if cu == 0 {
		bt = P
		bu = am
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < h1 {
		bt = P
		bu = am
		goto j
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = h2
	if h2 != 0 {
		bt = P
		bu = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	bt = P
	bu = am
	goto j
ad:
	hZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hZ {
		P = cs
		am = ct
		goto k
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = h0
	if h0 != 0 {
		P = cs
		am = ct
		goto k
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	P = cs
	am = ct
	goto k
d:
	if aj == 0 {
		P = ak
		am = al
		goto k
	}
	cr = aj
	cs = ak
	ct = al
	goto ad
l:
	if ai == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hN {
		goto B
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hO
	if hO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if ah == 0 {
		goto C
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hP {
		goto C
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hQ
	if hQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if ab == 0 {
		goto D
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hR {
		goto D
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hS
	if hS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	if ad == 0 {
		goto E
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hT {
		goto E
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hU
	if hU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	if ag == 0 {
		goto F
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hV {
		goto F
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hW
	if hW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	if ae == 0 {
		aj = aa
		ak = ac
		al = af
		goto d
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hX {
		aj = aa
		ak = ac
		al = af
		goto d
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hY
	if hY != 0 {
		aj = aa
		ak = ac
		al = af
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aj = aa
	ak = ac
	al = af
	goto d
ae:
	hL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hL {
		aa = ci
		ab = cj
		ac = b
		ad = ck
		ae = cl
		af = cm
		ag = cn
		ah = co
		ai = cp
		goto l
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hM
	if hM != 0 {
		aa = ci
		ab = cj
		ac = b
		ad = ck
		ae = cl
		af = cm
		ag = cn
		ah = co
		ai = cp
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	aa = ci
	ab = cj
	ac = b
	ad = ck
	ae = cl
	af = cm
	ag = cn
	ah = co
	ai = cp
	goto l
m:
	if Y == 0 {
		goto G
	}
	hC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hC {
		goto G
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hD
	if hD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	if Z == 0 {
		goto H
	}
	hE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hE {
		goto H
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hF
	if hF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if W == 0 {
		goto I
	}
	hG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hG {
		goto I
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hH
	if hH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	if X == 0 {
		goto J
	}
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hI {
		goto J
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hJ
	if hJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	hK = m.G1
	Fn3081(m, hK+33396, ch, hK+843)
	a = m.M
	dt = 0
	if bs == dt {
		aa = bl
		ab = bm
		ac = b
		ad = bn
		ae = bo
		af = dt
		ag = bp
		ah = bq
		ai = br
		goto l
	}
	ci = bl
	cj = bm
	ck = bn
	cl = bo
	cm = dt
	cn = bp
	co = bq
	cp = br
	cq = bs
	goto ae
K:
	hA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hA {
		bl = a7
		bm = a8
		W = a9
		bn = ba
		bo = bb
		ch = bc
		X = be
		Y = bf
		Z = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		goto m
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hB
	if hB != 0 {
		bl = a7
		bm = a8
		W = a9
		bn = ba
		bo = bb
		ch = bc
		X = be
		Y = bf
		Z = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		goto m
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	bl = a7
	bm = a8
	W = a9
	bn = ba
	bo = bb
	ch = bc
	X = be
	Y = bf
	Z = bg
	bp = bh
	bq = bi
	br = bj
	bs = bk
	goto m
g:
	hy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hy {
		goto af
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hz
	if hz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	if aC == 0 {
		bl = aw
		bm = ax
		W = ay
		bn = az
		bo = aA
		ch = aB
		X = aD
		Y = aE
		Z = aF
		bp = aG
		bq = aH
		br = aI
		bs = aJ
		goto m
	}
	a7 = aw
	a8 = ax
	a9 = ay
	ba = az
	bb = aA
	bc = aB
	bd = aC
	be = aD
	bf = aE
	bg = aF
	bh = aG
	bi = aH
	bj = aI
	bk = aJ
	goto K
n:
	hx = 0
	aw = b4
	ax = b5
	ay = hx
	az = b6
	V = b7
	aA = b8
	aB = b9
	aC = ca
	aD = hx
	aE = cb
	aF = cc
	aG = cd
	aH = ce
	aI = cf
	aJ = cg
	goto g
o:
	b4 = bS
	b5 = bT
	b6 = bU
	b7 = bV
	b8 = bW
	b9 = bX
	ca = bY
	cb = bZ
	cc = 0
	cd = b0
	ce = b1
	cf = b2
	cg = b3
	goto n
ag:
	L = 0
	bS = hu
	bT = L
	bU = L
	bV = hv
	bW = L
	bX = hw
	bY = L
	bZ = L
	b0 = L
	b1 = L
	b2 = L
	b3 = L
	goto o
a:
	ht = m.G1
	Fn3081(m, ht+33396, t, ht+843)
	a = m.M
	aj = s
	ak = b
	al = 0
	goto d
ah:
	if dC != 0 {
		goto ba
	}
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx != 0 {
		goto bb
	}
	s = f
	t = 227
	goto a
bc:
	dA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= dA {
		dC = dA
		goto ah
	}
	s = f
	t = 226
	goto a
bd:
	if Q == 0 {
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
L:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dx + 1
be:
	ia = m.G9
	if f == ia {
		goto ai
	}
	ib = m.G10
	if f == ib {
		goto ai
	}
	ic = m.G5
	if f != ic {
		goto bc
	}
ai:
	id = m.G9
	dC = base.B2i32(f == id)
	goto ah
ab:
	if l2 != 1 {
		goto a9
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bw
	f = bw
	goto L
ac:
	h5 = m.G1
	h6 = Fn3189(m, l3, l1+l2<<2, b+168, b+164, l2, cv, h5+33423)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if h6 < 0 {
		goto bd
	}
	if l2 != 0 {
		f = Q
		goto L
	}
	if Q != 0 {
		f = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv + 33423
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv + 104833
	h7 = m.G12
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, bv+104287, b+144)
	a = m.M
	goto c
a8:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dv {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dv + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	goto ac
ba:
	il = *(*int32)(unsafe.Add(a, uint32(f)+4))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(il)+87)))
	if im&8 == 0 {
		c = f
		goto aj
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dF + 1
bh:
	dG = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = in
	io = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	dH = m.Env.PyObject_VectorcallMethod(m, io, b+168, int32(-2147483646), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	if dH != 0 {
		goto bi
	}
	s = f
	t = 231
	goto a
bb:
	by = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if by == 0 {
		hu = f
		hv = cx
		hw = 227
		goto ag
	}
	ii = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[11])))
	dD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dD {
		dE = cy
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dD + 1
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[11])))
	dE = ik
bj:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = cx
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = dE
	aj = f
	ak = b
	al = by
	goto d
aj:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[12])))
	if iq == 0 {
		goto al
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+87)))
	if is&16 != 0 {
		goto al
	}
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[13])))
	iv = m.G40
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	Fn3118(m, iw, iu, 0)
	a = m.M
	s = c
	t = 234
	goto a
bi:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto am
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	c = dH
	goto aj
al:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[14])))
	dM = m.Env.PySequence_Contains(m, c, iy)
	a = m.M
	if !(0 <= dM) {
		s = c
		t = 237
		goto a
	}
	if dM != 0 {
		goto bk
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bl:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	A = m.Env.PyObject_VectorcallMethod(m, iA, b+168, int32(-2147483647), dO)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	cz = 238
	if A == 0 {
		s = c
		t = cz
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dR + 1
bm:
	dS = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = A
	B = m.Env.PyObject_VectorcallMethod(m, iC, b+168, int32(-2147483646), int32(0))
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dT {
		goto M
	}
	cA = dT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		dV = cA
		goto bn
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto M
	}
	dV = dU
bn:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	if B == 0 {
		s = c
		t = cz
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dX + 1
bo:
	dY = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	cB = m.Env.PyObject_VectorcallMethod(m, iE, b+168, int32(-2147483646), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dZ {
		goto N
	}
	cC = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		d1 = cC
		goto bp
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d0 {
		goto N
	}
	d1 = d0
bp:
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if cB == 0 {
		s = c
		t = cz
		goto a
	}
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD != 0 {
		goto bq
	}
	cE = 0
	d4 = cE
	d5 = cE
	d6 = cE
br:
	R = 0
	a7 = c
	a8 = R
	a9 = d4
	ba = R
	bb = R
	bc = 238
	bd = cB
	be = 0
	bf = d5
	bg = d6
	bh = R
	bi = R
	bj = R
	bk = R
	goto K
bk:
	d7 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[19])))
	cF = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[20])))
	iG = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iF, cF, iG)
	a = m.M
	if aK == 0 {
		goto bs
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d8 {
		E = aK
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8 + 1
	E = aK
ao:
	iK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iL = m.G21
	if iK == iL {
		goto bt
	}
	an = 0
	aL = E
	ef = b + 172
	eg = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	eh = 0
	ao = Fn3071(m, aL, ef, eg, eh)
	a = m.M
	if an == eh {
		goto O
	}
	ei = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ei {
		goto O
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ej
	if ej != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	ek = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ek {
		goto ap
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = el
	if el != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ap:
	if ao != 0 {
		goto bv
	}
	s = c
	t = 240
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = cB
	cr = c
	cs = b
	ct = bz
	goto ad
bq:
	bz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bz != 0 {
		goto bw
	}
	d3 = 0
	d4 = d3
	d5 = cD
	d6 = d3
	goto br
bs:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto aq
	}
	iH = m.G16
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, d9, iI)
	a = m.M
	if iJ != 0 {
		goto bx
	}
	s = c
	t = 240
	goto a
aq:
	ea = Fn3084(m, cF)
	a = m.M
	if ea != 0 {
		E = ea
		goto ao
	}
	s = c
	t = 240
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bt:
	cG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < eb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = eb + 1
by:
	ec = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ec {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ec + 1
bz:
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ed {
		goto ar
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ee
	if ee != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	an = cH
	aL = cG
	ef = b + 168
	eg = 2
	goto bu
bv:
	y = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	if y == 0 {
		hu = c
		hv = ao
		hw = 240
		goto ag
	}
	em = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < em {
		goto as
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = en
	if en != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	iM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+112))
	i = m.T0[iN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if i == 0 {
		goto bA
	}
	d = m.Env.PySequence_List(m, y)
	a = m.M
	if d == 0 {
		C = 0
		a7 = c
		a8 = C
		a9 = C
		ba = C
		bb = C
		bc = 240
		bd = i
		be = C
		bf = y
		bg = C
		bh = C
		bi = C
		bj = C
		bk = C
		goto K
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		goto at
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	if ex != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto bB
	}
	bB = 0
	do = bB
	dp = bB
	dq = bB
	dr = bB
	ds = 241
au:
	hn = m.G1
	Fn3081(m, hn+33396, ds, hn+843)
	a = m.M
	ho = do
	hp = dp
	hq = dq
	hr = 0
	hs = dr
bC:
	ci = c
	cj = ho
	ck = hp
	cl = hq
	cm = hr
	cn = hs
	co = o
	cp = d
	cq = i
	goto ae
bA:
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto av
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	cI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(cI)+88))
	if eq == 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if er == 0 {
		goto e
	}
	iO = m.G23
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = Fn3107(m, er, iP)
	a = m.M
	if iQ != 0 {
		goto bD
	}
	s = c
	t = 240
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev + 21920
	iR = m.G22
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, ev+45284, b)
	a = m.M
	s = c
	t = 240
	goto a
bD:
	bA = *(*int32)(unsafe.Add(a, uint32(cI)+88))
	es = 0
	*(*int32)(unsafe.Add(a, uint32(cI)+88)) = es
	if bA == es {
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < et {
		goto e
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eu
	if eu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto e
bB:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		ez = cJ
		goto bE
	}
	ey = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ey
	ez = ey
bE:
	iU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= iU {
		goto bF
	}
	bC = 0
	a3 = bC
	c2 = ez
	a4 = bC
	a5 = bC
	a6 = bC
bG:
	if 1073741823 < c2 {
		goto aw
	}
	gO = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gO
	if gO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gP {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gP + 1
bH:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gQ
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	D = m.Env.PyObject_VectorcallMethod(m, lc, b+168, int32(-2147483647), gQ)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gR {
		goto ax
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gS
	if gS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	gT = 257
	if D == 0 {
		do = a3
		dp = a4
		dq = a5
		dr = a6
		ds = gT
		goto au
	}
	gU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gU + 1
bI:
	gV = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	c3 = m.Env.PyObject_VectorcallMethod(m, le, b+168, int32(-2147483646), int32(0))
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gW {
		goto P
	}
	c4 = gW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c4
	if c4 != 0 {
		gY = c4
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gX {
		goto P
	}
	gY = gX
bJ:
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gZ
	if gZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if c3 == 0 {
		do = a3
		dp = a4
		dq = a5
		dr = a6
		ds = gT
		goto au
	}
	bP = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bP != 0 {
		goto bK
	}
	g0 = 0
	bS = c
	bT = a3
	bU = a4
	bV = c3
	bW = a5
	bX = 257
	bY = g0
	bZ = g0
	b0 = a6
	b1 = o
	b2 = d
	b3 = i
	goto o
ay:
	hm = 0
	aw = c
	ax = j
	ay = hf
	az = hg
	V = d
	aA = hh
	aB = hi
	aC = hj
	aD = hm
	aE = hk
	aF = hm
	aG = hl
	aH = o
	aI = d
	aJ = i
	goto g
Q:
	hf = di
	hg = dj
	hh = dk
	hi = dl
	hj = dm
	hk = 0
	hl = dn
	goto ay
p:
	di = k
	dj = F
	dk = G
	dl = bD
	dm = bR
	dn = H
	goto Q
R:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		goto az
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	lf = Fn3204(m)
	a = m.M
	if lf != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	lg = m.G1
	lh = m.G22
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, lg+45284, b+96)
	a = m.M
bL:
	b4 = c
	b5 = j
	b6 = F
	b7 = d
	b8 = G
	b9 = bD
	ca = aq
	cb = dh
	cc = 0
	cd = H
	ce = o
	cf = d
	cg = i
	goto n
S:
	bS = c
	bT = j
	bU = da
	bV = d
	bW = db
	bX = dc
	bY = dd
	bZ = 0
	b0 = de
	b1 = o
	b2 = d
	b3 = i
	goto o
q:
	da = e
	db = h
	dc = bQ
	dd = z
	de = p
	goto S
aA:
	hc = 0
	aw = c
	ax = j
	ay = g7
	az = e
	V = d
	aA = g8
	aB = g9
	aC = ha
	aD = hc
	aE = hc
	aF = hb
	aG = p
	aH = o
	aI = d
	aJ = i
	goto g
aB:
	g7 = g5
	g8 = h
	g9 = bK
	ha = 0
	hb = g6
	goto aA
aC:
	di = g4
	dj = e
	dk = h
	dl = bM
	dm = z
	dn = p
	goto Q
b:
	b4 = c
	b5 = j
	b6 = e
	b7 = d
	b8 = h
	b9 = bM
	ca = T
	cb = 0
	cc = U
	cd = p
	ce = o
	cf = d
	cg = i
	goto n
T:
	bS = c
	bT = j
	bU = e
	bV = d
	bW = c7
	bX = c8
	bY = c9
	bZ = bJ
	b0 = p
	b1 = o
	b2 = d
	b3 = i
	goto o
f:
	c7 = g
	c8 = av
	c9 = 0
	goto T
U:
	hf = c5
	hg = e
	hh = g
	hi = c6
	hj = 0
	hk = bJ
	hl = p
	goto ay
aD:
	di = g2
	dj = e
	dk = g
	dl = as
	dm = g3
	dn = p
	goto Q
bF:
	ap = 0
	aM = ap
	F = ap
	G = ap
	cK = ap
	H = ap
	eA = ap
bM:
	iV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(iV+cK)))
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eB {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eB + 1
bN:
	if aM == 0 {
		goto V
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eD
	if eD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
V:
	eE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eE {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eE + 1
bO:
	eF = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	k = m.Env.PyObject_VectorcallMethod(m, iX, b+168, int32(-2147483646), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	bD = 243
	cL = 0
	if k != 0 {
		goto bP
	}
	da = F
	db = G
	dc = bD
	dd = cL
	de = H
	goto S
bQ:
	la = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = j
	c2 = la
	a4 = e
	a5 = a2
	a6 = p
	goto bG
bP:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iY = m.G31
	if eI == iY {
		goto bR
	}
	iZ = m.G32
	if eI != iZ {
		goto bS
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eJ != 3 {
		aN = eJ
		goto aF
	}
	eK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eL {
		cM = eK
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eL + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cM = i0
bT:
	bF = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eM {
		eN = cM
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eM + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eN = i1
bU:
	cN = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if eO <= 1073741823 {
		eV = bE
		eW = eO
		cQ = cN
		eX = bF
		goto aG
	}
	aO = bE
	aP = cN
	aQ = bF
aH:
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eY {
		e = aO
		h = aP
		p = aQ
		goto r
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	if eZ == 0 {
		e6 = k
		e7 = aO
		e8 = aP
		e9 = aQ
		goto aI
	}
	e = aO
	h = aP
	p = aQ
r:
	if F == 0 {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	if H == 0 {
		goto X
	}
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto X
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	if G == 0 {
		goto Y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	bJ = 0
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[23])))
	fg = m.Env.PySequence_Contains(m, e, jg)
	a = m.M
	if bJ <= fg {
		goto bV
	}
	fi = 248
bW:
	c7 = h
	c8 = fi
	c9 = 0
	goto T
aI:
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	e = e7
	h = e8
	p = e9
	goto r
bS:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == 0 {
		bR = cL
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ja)+112))
	aq = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aq != 0 {
		goto bX
	}
	e2 = 0
	df = e2
	dg = i9 + 21920
	dh = e2
	goto R
aG:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eW + 1
	aO = eV
	aP = cQ
	aQ = eX
	goto aH
bY:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eS {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eS + 1
bZ:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eT {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eT + 1
b0:
	cP = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741824 <= eU {
		aO = bG
		aP = cP
		aQ = bH
		goto aH
	}
	eV = bG
	eW = eU
	cQ = cP
	eX = bH
	goto aG
aF:
	if aN < 4 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	i2 = m.G1
	i3 = m.G22
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, i2+104371, b+64)
	a = m.M
	bR = cL
	goto p
bR:
	eP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eP == 3 {
		goto bY
	}
	aN = eP
	goto aF
b1:
	cO = 0
	if aN < cO {
		bR = cO
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	eQ = m.G1
	if aN == 1 {
		goto b2
	}
	eR = 21920
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eQ + eR
	i6 = m.G22
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, eQ+45284, b+80)
	a = m.M
	bR = cO
	goto p
b2:
	eR = 104833
	goto b3
bX:
	jb = m.G1
	ar = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ar == 0 {
		df = 1
		dg = jb + 104833
		dh = 0
		goto R
	}
	jc = m.G1
	aR = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aR == 0 {
		df = 2
		dg = jc + 21920
		dh = ar
		goto R
	}
	e3 = 0
	jd = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	je = Fn3202(m, jd, 3)
	a = m.M
	if !(e3 <= je) {
		aw = c
		ax = j
		ay = e3
		az = F
		V = d
		aA = G
		aB = bD
		aC = aq
		aD = r
		aE = ar
		aF = aR
		aG = H
		aH = o
		aI = d
		aJ = i
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e4 {
		e = aq
		h = aR
		p = ar
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e5
	if e5 != 0 {
		e = aq
		h = aR
		p = ar
		goto r
	}
	e6 = r
	e7 = aq
	e8 = aR
	e9 = ar
	goto aI
s:
	gN = eA + 1
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gN < k9 {
		aM = j
		F = e
		G = a2
		cK = cK + 4
		H = p
		eA = gN
		goto bM
	}
	goto bQ
b4:
	if 2 <= fh {
		goto b5
	}
	g = h
h:
	ke = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[24])))
	kf = m.G5
	if aX != kf {
		goto b6
	}
	kg = m.G5
	if e != kg {
		goto t
	}
Z:
	ga = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+56))
	if gb == 0 {
		goto b7
	}
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if gc != 0 {
		goto b8
	}
b7:
	kq = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kq
	kr = m.G1
	ks = m.G12
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, kr+61493, b+16)
	a = m.M
	av = 254
	goto f
bV:
	if fg == 1 {
		a2 = h
		goto s
	}
	bK = 250
	fh = m.Env.PyObject_Size(m, h)
	a = m.M
	if fh != -1 {
		goto b4
	}
	fi = bK
	goto bW
b5:
	z = 0
	l = Fn3195(m, h, z, z)
	a = m.M
	if l == z {
		bQ = bK
		goto q
	}
	fj = 1
	jh = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[25])))
	if l == fk {
		bL = fj
		goto aa
	}
	ji = m.G5
	if l == ji {
		goto aK
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jk = m.G27
	if jj != jk {
		goto b9
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jl != 1 {
		goto aK
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cR = aS & 32
	fl = int32(uint32(aS)>>2) & 7
	if fl == 1 {
		goto ca
	}
	if fl != 2 {
		goto cb
	}
	if cR == 0 {
		goto cc
	}
	if aS&64 != 0 {
		goto cd
	}
	fm = 28
ce:
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(l+fm))))
	aT = jm
u:
	if aT == 34 {
		bL = fj
		goto aa
	}
aK:
	bL = 0
aa:
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto aL
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	if bL != 0 {
		goto cf
	}
	g = h
	goto h
b9:
	fq = 0
	ju = m.Env.PyObject_RichCompare(m, l, fk, int32(2))
	a = m.M
	fr = Fn3205(m, ju)
	a = m.M
	if fr < fq {
		g5 = l
		g6 = fq
		goto aB
	}
	bL = fr
	goto aa
cb:
	if cR == 0 {
		goto cg
	}
	if aS&64 != 0 {
		goto ch
	}
	fo = 28
ci:
	fp = l + fo
cj:
	jt = *(*int32)(unsafe.Add(a, uint32(fp)))
	aT = jt
	goto u
cc:
	jq = *(*int32)(unsafe.Add(a, uint32(l)+28))
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(jq))))
	aT = jr
	goto u
ca:
	if cR == 0 {
		goto ck
	}
	if aS&64 != 0 {
		goto cl
	}
	fn = 28
cm:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(l+fn))))
	aT = jn
	goto u
cd:
	fm = 20
	goto ce
ck:
	jo = *(*int32)(unsafe.Add(a, uint32(l)+28))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	aT = jp
	goto u
cl:
	fn = 20
	goto cm
cg:
	js = *(*int32)(unsafe.Add(a, uint32(l)+28))
	fp = js
	goto cj
ch:
	fo = 20
	goto ci
cf:
	n = Fn3195(m, h, -1, 1)
	a = m.M
	if n == 0 {
		bQ = bK
		goto q
	}
	fu = 1
	jv = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[25])))
	if n == fv {
		aW = fu
		goto v
	}
	jw = m.G5
	if n != jw {
		goto cn
	}
	aW = 0
v:
	fD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fD {
		goto aM
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fE
	if fE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	if aW != 0 {
		goto co
	}
	g = h
	goto h
cn:
	jx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jy = m.G27
	if jx != jy {
		goto cp
	}
	jz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jz != 1 {
		goto cq
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cS = aU & 32
	fw = int32(uint32(aU)>>2) & 7
	if fw == 1 {
		goto cr
	}
	if fw != 2 {
		goto cs
	}
	if cS == 0 {
		goto ct
	}
	if aU&64 != 0 {
		goto cu
	}
	fx = 28
cv:
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(n+fx))))
	aV = jA
w:
	if aV == 34 {
		aW = fu
		goto v
	}
cq:
	aW = 0
	goto v
cp:
	fB = 0
	jI = m.Env.PyObject_RichCompare(m, n, fv, int32(2))
	a = m.M
	fC = Fn3205(m, jI)
	a = m.M
	if fC < fB {
		g5 = n
		g6 = fB
		goto aB
	}
	aW = fC
	goto v
cs:
	if cS == 0 {
		goto cw
	}
	if aU&64 != 0 {
		goto cx
	}
	fz = 28
cy:
	fA = n + fz
cz:
	jH = *(*int32)(unsafe.Add(a, uint32(fA)))
	aV = jH
	goto w
ct:
	jE = *(*int32)(unsafe.Add(a, uint32(n)+28))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(jE))))
	aV = jF
	goto w
cr:
	if cS == 0 {
		goto cA
	}
	if aU&64 != 0 {
		goto cB
	}
	fy = 28
cC:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(n+fy))))
	aV = jB
	goto w
cu:
	fx = 20
	goto cv
cA:
	jC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	aV = jD
	goto w
cB:
	fy = 20
	goto cC
cw:
	jG = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fA = jG
	goto cz
cx:
	fz = 20
	goto cy
co:
	fF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+56))
	if fG == 0 {
		goto cD
	}
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	if fH != 0 {
		goto cE
	}
cD:
	jJ = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jJ
	jK = m.G1
	jL = m.G12
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, jK+61493, b+48)
	a = m.M
	bQ = 251
	goto q
cE:
	bM = 251
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[26])))
	N = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, h, jP)
	a = m.M
	if N == 0 {
		bQ = bM
		goto q
	}
	jQ = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[27])))
	jR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fJ == 0 {
		goto cF
	}
	jS = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, N, fI)
	a = m.M
	u = jS
cG:
	if u == 0 {
		g4 = N
		goto aC
	}
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	jU = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[28])))
	jV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(jV)+64))
	if fN == 0 {
		goto cH
	}
	jW = m.G1
	jX = m.Env.Py_EnterRecursiveCall(m, jW+11065)
	a = m.M
	if jX != 0 {
		T = z
		U = u
		goto b
	}
	fO = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, u, fM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fO != 0 {
		O = fO
		goto aO
	}
	jY = m.Env.PyErr_Occurred(m)
	a = m.M
	if jY != 0 {
		T = z
		U = u
		goto b
	}
	jZ = m.G1
	j0 = m.G19
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	m.Env.PyErr_SetString(m, j1, jZ+43629)
	a = m.M
	T = z
	U = u
	goto b
cF:
	jT = m.Env.PyObject_GetAttr(m, N, fI)
	a = m.M
	u = jT
	goto cG
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fR {
		goto aP
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fS
	if fS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	j2 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[27])))
	j3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if fU == 0 {
		goto cI
	}
	j4 = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, O, fT)
	a = m.M
	v = j4
cJ:
	if v == 0 {
		g4 = O
		goto aC
	}
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto aQ
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	j6 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[29])))
	j7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(j7)+64))
	if fY == 0 {
		goto cK
	}
	j8 = m.G1
	j9 = m.Env.Py_EnterRecursiveCall(m, j8+11065)
	a = m.M
	if j9 != 0 {
		T = z
		U = v
		goto b
	}
	fZ = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, v, fX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fZ != 0 {
		bN = fZ
		goto aR
	}
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka != 0 {
		T = z
		U = v
		goto b
	}
	kb = m.G1
	kc = m.G19
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+43629)
	a = m.M
	T = z
	U = v
	goto b
cH:
	fP = 0
	fQ = m.Env.PyObject_Call(m, u, fM, fP)
	a = m.M
	if fQ != 0 {
		O = fQ
		goto aO
	}
	cT = 0
	aw = c
	ax = j
	ay = cT
	az = e
	V = d
	aA = h
	aB = bM
	aC = cT
	aD = fP
	aE = cT
	aF = u
	aG = p
	aH = o
	aI = d
	aJ = i
	goto g
cI:
	j5 = m.Env.PyObject_GetAttr(m, O, fT)
	a = m.M
	v = j5
	goto cJ
aR:
	f1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f1 {
		goto aS
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f2
	if f2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	f3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f3 {
		g = bN
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f4
	if f4 != 0 {
		g = bN
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = bN
	goto h
cK:
	cU = 0
	f0 = m.Env.PyObject_Call(m, v, fX, cU)
	a = m.M
	if f0 == cU {
		T = cU
		U = v
		goto b
	}
	bN = f0
	goto aR
i:
	gA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gA {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gA + 1
cL:
	gB = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	S = m.Env.PyObject_VectorcallMethod(m, k5, b+168, int32(-2147483646), int32(0))
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gC {
		goto aT
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gD
	if gD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aT:
	c1 = 256
	if S != 0 {
		goto cM
	}
	c7 = q
	c8 = c1
	c9 = 0
	goto T
aU:
	if f9 != 0 {
		goto Z
	}
	q = g
	goto i
t:
	f5 = 254
	I = m.Env.PyObject_RichCompare(m, e, aX, int32(2))
	a = m.M
	if I == 0 {
		av = f5
		goto f
	}
	kl = m.G9
	if I == kl {
		goto aV
	}
	km = m.G10
	if I == km {
		goto aV
	}
	kn = m.G5
	if I != kn {
		goto cN
	}
aV:
	ko = m.G9
	cW = base.B2i32(I == ko)
cO:
	f6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f6 {
		goto aW
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f7
	if f7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aW:
	f8 = 0
	if f8 <= cW {
		f9 = cW
		goto aU
	}
	da = e
	db = g
	dc = f5
	dd = f8
	de = p
	goto S
b6:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kh = m.G29
	if cV == kh {
		goto t
	}
	ki = m.G28
	if cV != ki {
		goto cP
	}
	if e == aX {
		goto Z
	}
	goto t
cP:
	kj = m.G27
	if cV != kj {
		goto t
	}
	if e == aX {
		goto Z
	}
	kk = m.Env.PyUnicode_Equal(m, e, aX)
	a = m.M
	f9 = base.B2i32(kk != 0)
	goto aU
cN:
	kp = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cW = kp
	goto cO
b8:
	as = 254
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[30])))
	w = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, g, kw)
	a = m.M
	if w == 0 {
		av = as
		goto f
	}
	kx = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[31])))
	ky = m.G5
	if aY != ky {
		goto cQ
	}
	kz = m.G5
	if w != kz {
		goto x
	}
	aZ = 1
y:
	gg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gg {
		goto aX
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gh
	if gh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aX:
	if aZ != 0 {
		goto aY
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+56))
	if gj == 0 {
		goto cR
	}
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if gk != 0 {
		goto cS
	}
cR:
	kJ = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kJ
	kK = m.G1
	kL = m.G12
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, kK+61493, b+32)
	a = m.M
	av = as
	goto f
cT:
	kI = m.Env.PyUnicode_Equal(m, w, aY)
	a = m.M
	aZ = base.B2i32(kI != 0)
	goto y
x:
	J = m.Env.PyObject_RichCompare(m, w, aY, int32(2))
	a = m.M
	if J == 0 {
		c5 = w
		c6 = as
		goto U
	}
	kD = m.G9
	if J == kD {
		goto aZ
	}
	kE = m.G10
	if J == kE {
		goto aZ
	}
	kF = m.G5
	if J != kF {
		goto cU
	}
aZ:
	kG = m.G9
	cY = base.B2i32(J == kG)
cV:
	gd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gd {
		goto a0
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ge
	if ge != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a0:
	gf = 0
	if gf <= cY {
		aZ = cY
		goto y
	}
	g2 = w
	g3 = gf
	goto aD
cQ:
	cX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kA = m.G29
	if cX == kA {
		goto x
	}
	kB = m.G28
	if cX != kB {
		goto cW
	}
	if w != aY {
		goto x
	}
	aZ = 1
	goto y
cW:
	kC = m.G27
	if cX != kC {
		goto x
	}
	if w != aY {
		goto cT
	}
	aZ = 1
	goto y
cU:
	kH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cY = kH
	goto cV
aY:
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gr + 1
cX:
	gs = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	at = m.Env.PyObject_VectorcallMethod(m, k3, b+168, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		goto a1
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a1:
	gv = 255
	if at == 0 {
		av = gv
		goto f
	}
	bO = Fn3195(m, at, -1, 1)
	a = m.M
	if bO == 0 {
		c5 = at
		c6 = gv
		goto U
	}
	gw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gw {
		goto a2
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gx
	if gx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a2:
	gy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gy {
		q = bO
		goto i
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gz
	if gz != 0 {
		q = bO
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = bO
	goto i
cS:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[34])))
	x = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, g, kP)
	a = m.M
	if x == 0 {
		av = as
		goto f
	}
	kQ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[35])))
	kR = m.G5
	if a0 != kR {
		goto cY
	}
	kS = m.G5
	if x != kS {
		goto z
	}
	a1 = 1
A:
	gp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gp {
		goto a3
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gq
	if gq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	if a1 != 0 {
		goto aY
	}
	q = g
	goto i
cZ:
	k1 = m.Env.PyUnicode_Equal(m, x, a0)
	a = m.M
	a1 = base.B2i32(k1 != 0)
	goto A
z:
	K = m.Env.PyObject_RichCompare(m, x, a0, int32(2))
	a = m.M
	if K == 0 {
		c5 = x
		c6 = as
		goto U
	}
	kW = m.G9
	if K == kW {
		goto a4
	}
	kX = m.G10
	if K == kX {
		goto a4
	}
	kY = m.G5
	if K != kY {
		goto c0
	}
a4:
	kZ = m.G9
	c0 = base.B2i32(K == kZ)
c1:
	gl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gl {
		goto a5
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gm
	if gm != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a5:
	gn = 0
	if c0 < gn {
		g2 = x
		g3 = gn
		goto aD
	}
	a1 = c0
	goto A
cY:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kT = m.G29
	if cZ == kT {
		goto z
	}
	kU = m.G28
	if cZ != kU {
		goto c2
	}
	if x != a0 {
		goto z
	}
	a1 = 1
	goto A
c2:
	kV = m.G27
	if cZ != kV {
		goto z
	}
	if x != a0 {
		goto cZ
	}
	a1 = 1
	goto A
c0:
	k0 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	c0 = k0
	goto c1
cM:
	gE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gE {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gE + 1
c3:
	gF = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	au = m.Env.PyObject_VectorcallMethod(m, k7, b+168, int32(-2147483646), int32(0))
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gG {
		goto a6
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gH
	if gH != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	if au == 0 {
		b4 = c
		b5 = j
		b6 = e
		b7 = d
		b8 = q
		b9 = c1
		ca = 0
		cb = bJ
		cc = S
		cd = p
		ce = o
		cf = d
		cg = i
		goto n
	}
	gI = 0
	k8 = m.Env.PyDict_SetItem(m, o, au, S)
	a = m.M
	if !(gI <= k8) {
		g7 = au
		g8 = q
		g9 = c1
		ha = gI
		hb = S
		goto aA
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gJ {
		goto a7
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gK
	if gK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a7:
	gL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gL {
		a2 = q
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gM
	if gM != 0 {
		a2 = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	a2 = q
	goto s
bK:
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = c3
	g1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = g1 + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = o
	ho = a3
	hp = a4
	hq = a5
	hr = bP
	hs = a6
	goto bC
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, gP, c, a4, a5, a6, bA, a7, bB, a8, bC, a9, bD, ba, bE, gQ int32
	var gR, bF, gS, bG, gT, bH, bb, bI, gU, bJ, gV, bK, bc, bL, gW, bM int32
	var gX, bN, bd, bO, gY, bP, gZ, bQ, be, g0, av, g1, g2, g3, aw, bR int32
	var bS, R, ax, bT, bU, ay, bV, bW, bX, az, bY, bZ, b0, b1, aA, b2 int32
	var bf, bg, bh, bi, bj, b3, g4, b4, g5, b5, bk, g6, b6, g7, b7, bl int32
	var g8, b8, g9, b9, bm, ha, ca, hb, cb, p, j, k, X, b, cc, cd int32
	var ce, hc, hd, S, cf, T, he, cg, ch, ci, hf, hg, hh, aB, cj, ck int32
	var aC, cl, cm, aD, cn, co, aE, cp, cq, cr, cs, hi, hj, e, Y, ct int32
	var cu, hk, hl, cv, hm, bn, hn, Z, cw, cx, ho, hp, hq, cy, r, hr int32
	var hs, bo, bp, cz, cA, cB, cC, aa, U, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, d, ht, hu, cM, hv, cN, hw, hx, cO, cP, hy, cQ, hz, cR int32
	var hA, hB, cS, cT, cU, hC, bq, hD, ab, cV, cW, hE, hF, hG, hH, hI int32
	var cX, s, hJ, cY, hK, cZ, hL, hM, x, hN, c0, c1, hO, c2, hP, c3 int32
	var hQ, hR, c4, hS, c5, c6, hT, c7, hU, c8, hV, hW, hX, hY, c9, da int32
	var hZ, h0, db, h1, dc, h2, h3, dd, de, h4, h5, h6, h7, df, dg, dh int32
	var h8, aF, h9, di, ia, ib, ic, id, dj, dk, ie, dl, ig, dm, ih, ii int32
	var dn, do, dp, dq, dr, ij, ds, ik, il, dt, du, dv, dw, dx, im, dy int32
	var in, io, dz, aG, ip, dA, iq, dB, ir, is, n, it, iu, iv, iw, dC int32
	var dD, dE, dF, ix, dG, iy, dH, iz, iA, D, iB, iC, E, dI, dJ, iD int32
	var dK, iE, dL, iF, iG, dM, dN, dO, dP, dQ, dR, dS, iH, dT, iI, iJ int32
	var dU, dV, iK, dW, iL, dX, iM, iN, iO, iP, dY, dZ, d0, d1, d2, iQ int32
	var d3, iR, iS, d4, d5, d6, d7, d8, iT, d9, iU, iV, ea, eb, ec, ed int32
	var ee, iW, ef, iX, iY, eg, eh, ei, ej, ek, iZ, el, i0, i1, em, en int32
	var eo, i2, i3, ac, ad, ep, eq, br, bs, er, es, aH, F, ae, aI, G int32
	var et, eu, i4, ev, i5, ew, i6, i7, ex, ey, ez, eA, eB, eC, eD, i8 int32
	var eE, i9, ja, eF, eG, eH, eI, eJ, jb, eK, jc, jd, eL, eM, eN, eO int32
	var eP, je, eQ, jf, jg, eR, eS, eT, jh, ji, af, ag, eU, eV, bt, bu int32
	var eW, eX, aJ, H, ah, aK, I, eY, eZ, jj, e0, jk, e1, jl, jm, e2 int32
	var e3, e4, e5, jn, e6, jo, e7, jp, jq, jr, js, e8, e9, jt, ju, jv int32
	var jw, fa, fb, fc, jx, bv, fd, jy, jz, aL, fe, ff, jA, jB, bw, fg int32
	var jC, jD, aM, jE, fh, jF, fi, fj, i, jG, fk, jH, fl, jI, jJ, fm int32
	var fn, jK, jL, jM, jN, fo, fp, fq, fr, jO, jP, ai, aj, fs, ft, bx int32
	var by, fu, fv, aN, J, ak, aO, K, fw, fx, jQ, fy, jR, fz, jS, jT int32
	var fA, fB, fC, fD, jU, fE, jV, fF, jW, jX, L, jY, jZ, N, fG, fH int32
	var j0, fI, j1, fJ, j2, j3, fK, fL, fM, fN, j4, fO, j5, fP, j6, j7 int32
	var l, fQ, j8, fR, j9, ka, kb, fS, al, fT, kc, fU, kd, ke, kf, y int32
	var fV, fW, fX, fY, fZ, f0, kg, f1, kh, f2, ki, kj, o, f3, f4, kk int32
	var kl, O, f5, bz, f6, f7, f8, km, f9, kn, ga, ko, kp, gb, gc, gd int32
	var am, ge, gf, gg, gh, gi, aP, gj, gk, gl, f, g, h, z, A, B int32
	var C, gm, gn, gp, gq, q, t, u, v, w, gr, gs, aQ, aR, aS, aT int32
	var an, ao, ap, aq, gt, gu, aU, ar, as, gv, aV, P, aW, aX, aY, gw int32
	var gx, gy, gz, V, W, at, gA, gB, gC, gD, aZ, gE, gF, a0, gG, gH int32
	var a1, gI, gJ, a2, gK, gL, a3, gM, gN, au int32
	var gO, kq, kr, ks int64
	_, _, _ = g3, he, hh
	Q = 0
	gP = m.G0
	c = gP - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Q
	gO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = gO
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gO
	a4 = m.G1
	kq = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ks
	if l3 == Q {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto i
	}
	if a5 == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 80351
	he = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	cg = T + 5130
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cg
	if l2 < 1 {
		goto aE
	}
	ch = 5
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ch
	if l2 < 1 {
		goto aG
	}
	ci = T + 21920
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, T+104287, c)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aB == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aC == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aD == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = co
	if co != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aE == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	cr = m.G1
	Fn4200(m, cr+74781, 17, cr+784)
	a = m.M
	au = 0
f:
	m.G0 = c + 128
	return au
n:
	gA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gA {
		goto K
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gB
	if gB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	if W == 0 {
		goto o
	}
	gC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gC {
		goto o
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gD
	if gD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aZ == 0 {
		goto p
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gE {
		goto p
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gF
	if gF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if a0 == 0 {
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gG {
		goto q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gH
	if gH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if a1 == 0 {
		goto r
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gI {
		goto r
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gJ
	if gJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if a2 == 0 {
		goto s
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gK {
		goto s
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gL
	if gL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a3 == 0 {
		au = V
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gM {
		au = V
		goto f
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gN
	if gN != 0 {
		au = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	au = V
	goto f
aI:
	cs = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[39])))
	e = Fn4188(m, S, hj)
	a = m.M
	if e != 0 {
		goto aJ
	}
	q = S
	t = 19
	u = j
	v = k
	w = cs
b:
	gr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gr {
		goto L
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gs
	if gs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aQ = t
	aR = u
	aS = v
	aT = w
M:
	if aT == 0 {
		aU = aQ
		ar = aR
		as = aS
		goto t
	}
	an = aQ
	ao = aR
	ap = aS
	aq = aT
N:
	gt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gt {
		aU = an
		ar = ao
		as = ap
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gu
	if gu != 0 {
		aU = an
		ar = ao
		as = ap
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aU = an
	ar = ao
	as = ap
t:
	gv = m.G1
	Fn4200(m, gv+74781, aU, gv+784)
	a = m.M
	aV = 0
	if e == aV {
		V = aV
		W = ar
		at = as
		goto n
	}
	P = aV
	aW = ar
	aX = aV
	aY = as
u:
	gw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gw {
		goto O
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gx
	if gx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if P == 0 {
		goto v
	}
	gy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gy {
		goto v
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gz
	if gz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	V = aX
	W = aW
	at = aY
	goto n
g:
	b = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cc + 1
aK:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cd + 1
aL:
	ce = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[40])))
	S = Fn4187(m, hd, c+64, 1)
	a = m.M
	if S != 0 {
		goto aI
	}
	cf = m.G1
	Fn4200(m, cf+74781, 19, cf+784)
	a = m.M
	V = 0
	W = j
	at = k
	goto n
E:
	R = 0
	switch l2 + -1 {
	case 0:
		bf = R
		bg = Q
		bh = R
		bi = R
		goto P
	case 1:
		bZ = Q
		b0 = R
		b1 = R
		goto Q
	case 2:
		bW = Q
		bX = R
		goto R
	case 3:
		bU = Q
		goto S
	case 4:
		goto aM
	default:
		goto aB
	}
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aw == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS
	if bS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto e
F:
	gQ = m.G1
	gR = Fn4280(m, l3, l1+l2<<2, c+64, c+96, l2, a5, gQ+80351)
	a = m.M
	if gR < 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bF != 0 {
		bb = bF
		goto aN
	}
	gS = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < bG {
		goto aO
	}
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(gT))) = bG + 1
aO:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bH
	bb = bH
aN:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bI != 0 {
		bc = bI
		goto aP
	}
	gU = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < bJ {
		goto aQ
	}
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(gV))) = bJ + 1
aQ:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bK
	bc = bK
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bL != 0 {
		bd = bL
		goto aR
	}
	gW = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < bM {
		goto aS
	}
	gX = m.G10
	*(*int32)(unsafe.Add(a, uint32(gX))) = bM + 1
aS:
	bN = m.G10
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bN
	bd = bN
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bO != 0 {
		be = bO
		goto aT
	}
	gY = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < bP {
		goto aU
	}
	gZ = m.G10
	*(*int32)(unsafe.Add(a, uint32(gZ))) = bP + 1
aU:
	bQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bQ
	be = bQ
aT:
	if l2 != 0 {
		p = bd
		j = be
		k = bb
		X = bc
		goto g
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if g0 != 0 {
		p = bd
		j = be
		k = bb
		X = bc
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av + 80351
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = av + 5883
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av + 104833
	g1 = m.G12
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, av+104287, c+32)
	a = m.M
	goto i
G:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bE + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ba
	goto F
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a9
	goto G
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bC + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a8
	goto H
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bB + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a7
	goto I
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bA {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bA + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = a6
	goto J
P:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b3 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bj
	if bh != 0 {
		bk = bh
		goto a1
	}
	g4 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < b4 {
		goto a2
	}
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = b4 + 1
a2:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b5
	bk = b5
a1:
	if bi != 0 {
		bl = bi
		goto a3
	}
	g6 = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < b6 {
		goto a4
	}
	g7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g7))) = b6 + 1
a4:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b7
	bl = b7
a3:
	if bf != 0 {
		bm = bf
		goto a5
	}
	g8 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < b8 {
		goto a6
	}
	g9 = m.G10
	*(*int32)(unsafe.Add(a, uint32(g9))) = b8 + 1
a6:
	b9 = m.G10
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = b9
	bm = b9
a5:
	if bg != 0 {
		p = bm
		j = bg
		k = bk
		X = bl
		goto g
	}
	ha = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < ca {
		goto a7
	}
	hb = m.G10
	*(*int32)(unsafe.Add(a, uint32(hb))) = ca + 1
a7:
	cb = m.G10
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cb
	p = bm
	j = cb
	k = bk
	X = bl
	goto g
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aA
	bf = b0
	bg = bZ
	bh = aA
	bi = b1
	goto P
R:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = az
	bZ = bW
	b0 = bX
	b1 = az
	goto Q
S:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bV {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bV + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ay
	bW = bU
	bX = ay
	goto R
aM:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bT + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ax
	bU = ax
	goto S
aC:
	cg = T + 5883
	goto aD
aE:
	ch = 1
	goto aF
aG:
	ci = T + 104833
	goto aH
aJ:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
	if Y == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	hk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+87)))
	if hl&16 == 0 {
		d = k
		goto bc
	}
	cv = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[73])))
	hn = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bn, hn)
	a = m.M
	if Z == 0 {
		goto bd
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		r = Z
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
	r = Z
U:
	hr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hs = m.G21
	if hr == hs {
		goto be
	}
	aa = r
	U = 0
	cD = c + 68
	cE = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	cF = Fn4192(m, aa, cD, cE)
	a = m.M
	if U == 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cH
	if cH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cI {
		goto V
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	if cF == 0 {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto W
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	d = cF
bc:
	ht = m.G5
	if d == ht {
		goto bg
	}
	hu = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[44])))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if cN == 0 {
		goto bh
	}
	hw = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, b, cM, d)
	a = m.M
	cO = hw
bi:
	cP = 0
	if cP <= cO {
		goto bj
	}
	f = cP
	g = d
	h = 24
a:
	z = f
	A = j
	B = g
	C = h
c:
	gm = m.G1
	Fn4200(m, gm+74781, C, gm+784)
	a = m.M
	gn = z
	gp = A
	gq = B
bk:
	P = gn
	aW = gp
	aX = 0
	aY = gq
	goto u
y:
	f = 0
	g = k
	h = 22
	goto a
bd:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bl
	}
	ho = m.G16
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cx, hp)
	a = m.M
	if hq == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cy = Fn4209(m, bn)
	a = m.M
	if cy == 0 {
		goto y
	}
	r = cy
	goto U
be:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cz {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cz + 1
bm:
	cA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cA {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cA + 1
bn:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	aa = bo
	U = bp
	cD = c + 64
	cE = 2
	goto bf
Y:
	h0 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[46])))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(h1)+76))
	if dc == 0 {
		goto bo
	}
	h2 = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, b, db, p)
	a = m.M
	dd = h2
bp:
	de = 0
	if de <= dd {
		goto bq
	}
	f = de
	g = d
	h = 29
	goto a
bg:
	cU = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[41])))
	bq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[42])))
	hD = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bq, hD)
	a = m.M
	if ab == 0 {
		goto br
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		s = ab
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV + 1
	s = ab
Z:
	hJ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[43])))
	hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if cZ == 0 {
		goto bs
	}
	hL = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, s, cY)
	a = m.M
	x = hL
bt:
	hN = m.G5
	if x != 0 {
		goto bu
	}
	q = s
	t = 27
	u = j
	v = hN
	w = cs
	goto b
bh:
	hx = m.Env.PyObject_SetAttr(m, b, cM, d)
	a = m.M
	cO = hx
	goto bi
bj:
	hy = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[45])))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if cR == 0 {
		goto bv
	}
	hA = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, b, cQ, X)
	a = m.M
	cS = hA
bw:
	cT = 0
	if cT <= cS {
		goto Y
	}
	f = cT
	g = d
	h = 25
	goto a
bv:
	hB = m.Env.PyObject_SetAttr(m, b, cQ, X)
	a = m.M
	cS = hB
	goto bw
br:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto aa
	}
	hE = m.G16
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.G5
	hH = m.Env.PyErr_GivenExceptionMatches(m, cW, hF)
	a = m.M
	if hH != 0 {
		goto bx
	}
	f = 0
	g = hG
	h = 27
	goto a
aa:
	hI = m.G5
	cX = Fn4209(m, bq)
	a = m.M
	if cX != 0 {
		s = cX
		goto Z
	}
	f = 0
	g = hI
	h = 27
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bs:
	hM = m.Env.PyObject_GetAttr(m, s, cY)
	a = m.M
	x = hM
	goto bt
bu:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	hO = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[44])))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hP)+76))
	if c3 == 0 {
		goto by
	}
	hQ = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, b, c2, x)
	a = m.M
	c4 = hQ
bz:
	hS = m.G5
	if 0 <= c4 {
		goto bA
	}
	an = 27
	ao = j
	ap = hS
	aq = x
	goto N
by:
	hR = m.Env.PyObject_SetAttr(m, b, c2, x)
	a = m.M
	c4 = hR
	goto bz
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	hT = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[45])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(hU)+76))
	if c8 == 0 {
		goto bB
	}
	hV = m.G5
	hW = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, b, c7, hV)
	a = m.M
	c9 = hW
bC:
	da = 0
	hZ = m.G5
	if da <= c9 {
		goto Y
	}
	f = da
	g = hZ
	h = 28
	goto a
bB:
	hX = m.G5
	hY = m.Env.PyObject_SetAttr(m, b, c7, hX)
	a = m.M
	c9 = hY
	goto bC
bo:
	h3 = m.Env.PyObject_SetAttr(m, b, db, p)
	a = m.M
	dd = h3
	goto bp
bq:
	h4 = m.G9
	if p == h4 {
		goto ad
	}
	h5 = m.G10
	if p == h5 {
		goto ad
	}
	h6 = m.G5
	if p != h6 {
		goto bD
	}
ad:
	h7 = m.G9
	dh = base.B2i32(p == h7)
bE:
	h8 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[47])))
	if dh == 0 {
		goto bF
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(h9)+76))
	if di == 0 {
		goto bG
	}
	ia = m.G5
	ib = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, b, aF, ia)
	a = m.M
	dj = ib
bH:
	dk = 0
	if dk <= dj {
		goto ae
	}
	f = dk
	g = d
	h = 31
	goto a
bD:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if df <= dg {
		dh = dg
		goto bE
	}
	f = df
	g = d
	h = 30
	goto a
ae:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[49])))
	dr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[50])))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if ds == 0 {
		goto bI
	}
	ik = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, b, dr, dq)
	a = m.M
	dt = ik
bJ:
	du = 0
	if du <= dt {
		goto bK
	}
	f = du
	g = d
	h = 34
	goto a
bF:
	ie = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[48])))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ig)+76))
	if dm == 0 {
		goto bL
	}
	ih = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, b, aF, dl)
	a = m.M
	dn = ih
bM:
	do = 0
	if do <= dn {
		goto ae
	}
	f = do
	g = d
	h = 33
	goto a
bG:
	ic = m.G5
	id = m.Env.PyObject_SetAttr(m, b, aF, ic)
	a = m.M
	dj = id
	goto bH
bL:
	ii = m.Env.PyObject_SetAttr(m, b, aF, dl)
	a = m.M
	dn = ii
	goto bM
bI:
	il = m.Env.PyObject_SetAttr(m, b, dr, dq)
	a = m.M
	dt = il
	goto bJ
bK:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[51])))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[52])))
	im = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(im)+76))
	if dy == 0 {
		goto bN
	}
	in = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, b, dx, dw)
	a = m.M
	dz = in
bO:
	aG = 0
	if aG <= dz {
		goto bP
	}
	f = aG
	g = d
	h = 35
	goto a
bN:
	io = m.Env.PyObject_SetAttr(m, b, dx, dw)
	a = m.M
	dz = io
	goto bO
bP:
	ip = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[46])))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if dB == 0 {
		goto bQ
	}
	ir = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, b, dA)
	a = m.M
	n = ir
bR:
	if n != 0 {
		goto bS
	}
	f = aG
	g = d
	h = 37
	goto a
bQ:
	is = m.Env.PyObject_GetAttr(m, b, dA)
	a = m.M
	n = is
	goto bR
bS:
	it = m.G9
	if n == it {
		goto af
	}
	iu = m.G10
	if n == iu {
		goto af
	}
	iv = m.G5
	if n != iv {
		goto bT
	}
af:
	iw = m.G9
	dD = base.B2i32(n == iw)
bU:
	dE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dE {
		goto ag
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dF
	if dF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	if dD == 0 {
		goto h
	}
	ix = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[52])))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dH == 0 {
		goto bV
	}
	iz = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, b, dG)
	a = m.M
	D = iz
bW:
	if D != 0 {
		goto bX
	}
	f = aG
	g = d
	h = 38
	goto a
bT:
	dC = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dC {
		dD = dC
		goto bU
	}
	aQ = 37
	aR = j
	aS = d
	aT = n
	goto M
h:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[53])))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[54])))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iH)+76))
	if dT == 0 {
		goto bY
	}
	iI = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, b, dS, dR)
	a = m.M
	dU = iI
bZ:
	dV = 0
	if dV <= dU {
		goto b0
	}
	f = dV
	g = d
	h = 40
	goto a
bV:
	iA = m.Env.PyObject_GetAttr(m, b, dG)
	a = m.M
	D = iA
	goto bW
bX:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[74])))
	E = m.Env.PyNumber_InPlaceAdd(m, D, iC)
	a = m.M
	if E == 0 {
		an = 38
		ao = j
		ap = d
		aq = D
		goto N
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	iD = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[52])))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iE)+76))
	if dL == 0 {
		goto b1
	}
	iF = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, b, dK, E)
	a = m.M
	dM = iF
b2:
	dN = 0
	if dN <= dM {
		goto b3
	}
	q = E
	t = 38
	u = j
	v = d
	w = dN
	goto b
b1:
	iG = m.Env.PyObject_SetAttr(m, b, dK, E)
	a = m.M
	dM = iG
	goto b2
b3:
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dO {
		goto h
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto h
bY:
	iJ = m.Env.PyObject_SetAttr(m, b, dS, dR)
	a = m.M
	dU = iJ
	goto bZ
b0:
	iK = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[55])))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iL)+76))
	if dX == 0 {
		goto b4
	}
	iM = m.G10
	iN = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, b, dW, iM)
	a = m.M
	dY = iN
b5:
	dZ = 0
	if dZ <= dY {
		goto b6
	}
	f = dZ
	g = d
	h = 41
	goto a
b4:
	iO = m.G10
	iP = m.Env.PyObject_SetAttr(m, b, dW, iO)
	a = m.M
	dY = iP
	goto b5
b6:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[56])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[57])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iQ)+76))
	if d3 == 0 {
		goto b7
	}
	iR = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, b, d2, d1)
	a = m.M
	d4 = iR
b8:
	d5 = 0
	if d5 <= d4 {
		goto b9
	}
	f = d5
	g = d
	h = 42
	goto a
b7:
	iS = m.Env.PyObject_SetAttr(m, b, d2, d1)
	a = m.M
	d4 = iS
	goto b8
b9:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[58])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[59])))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iT)+76))
	if d9 == 0 {
		goto ca
	}
	iU = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, b, d8, d7)
	a = m.M
	ea = iU
cb:
	eb = 0
	if eb <= ea {
		goto cc
	}
	f = eb
	g = d
	h = 43
	goto a
ca:
	iV = m.Env.PyObject_SetAttr(m, b, d8, d7)
	a = m.M
	ea = iV
	goto cb
cc:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[60])))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[61])))
	iW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iW)+76))
	if ef == 0 {
		goto cd
	}
	iX = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, b, ee, ed)
	a = m.M
	eg = iX
ce:
	eh = 0
	if eh <= eg {
		goto cf
	}
	f = eh
	g = d
	h = 44
	goto a
cd:
	iY = m.Env.PyObject_SetAttr(m, b, ee, ed)
	a = m.M
	eg = iY
	goto ce
cf:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[62])))
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[63])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	el = *(*int32)(unsafe.Add(a, uint32(iZ)+76))
	if el == 0 {
		goto cg
	}
	i0 = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, b, ek, ej)
	a = m.M
	em = i0
ch:
	en = 0
	if en <= em {
		goto ci
	}
	f = en
	g = d
	h = 45
	goto a
cg:
	i1 = m.Env.PyObject_SetAttr(m, b, ek, ej)
	a = m.M
	em = i1
	goto ch
ci:
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eo + 1
cj:
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i3 = m.G21
	if i2 == i3 {
		goto ck
	}
	aH = c + 68
	F = e
	ae = 0
	aI = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ae
	G = Fn4192(m, F, aH, aI)
	a = m.M
	Fn4179(m, ae)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < et {
		goto ai
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	if eu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	if G != 0 {
		goto cl
	}
	f = 0
	g = d
	h = 46
	goto a
ck:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ep {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ep + 1
cm:
	eq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eq {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eq + 1
cn:
	br = 1
	bs = c + 64
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		aH = bs
		F = ac
		ae = ad
		aI = br
		goto z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = es
	if es != 0 {
		aH = bs
		F = ac
		ae = ad
		aI = br
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aH = bs
	F = ac
	ae = ad
	aI = br
	goto z
cl:
	i4 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[64])))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(i5)+76))
	if ew == 0 {
		goto co
	}
	i6 = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, b, ev, G)
	a = m.M
	ex = i6
cp:
	ey = 0
	if ey <= ex {
		goto cq
	}
	q = G
	t = 46
	u = j
	v = d
	w = ey
	goto b
co:
	i7 = m.Env.PyObject_SetAttr(m, b, ev, G)
	a = m.M
	ex = i7
	goto cp
cq:
	ez = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ez {
		goto aj
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eA
	if eA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[65])))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[66])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(i8)+76))
	if eE == 0 {
		goto cr
	}
	i9 = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, b, eD, eC)
	a = m.M
	eF = i9
cs:
	eG = 0
	if eG <= eF {
		goto ct
	}
	f = eG
	g = d
	h = 47
	goto a
cr:
	ja = m.Env.PyObject_SetAttr(m, b, eD, eC)
	a = m.M
	eF = ja
	goto cs
ct:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[67])))
	eJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[68])))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jb)+76))
	if eK == 0 {
		goto cu
	}
	jc = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, b, eJ, eI)
	a = m.M
	eL = jc
cv:
	eM = 0
	if eM <= eL {
		goto cw
	}
	f = eM
	g = d
	h = 48
	goto a
cu:
	jd = m.Env.PyObject_SetAttr(m, b, eJ, eI)
	a = m.M
	eL = jd
	goto cv
cw:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[48])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[69])))
	je = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(je)+76))
	if eQ == 0 {
		goto cx
	}
	jf = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, b, eP, eO)
	a = m.M
	eR = jf
cy:
	eS = 0
	if eS <= eR {
		goto cz
	}
	f = eS
	g = d
	h = 49
	goto a
cx:
	jg = m.Env.PyObject_SetAttr(m, b, eP, eO)
	a = m.M
	eR = jg
	goto cy
cz:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
cA:
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ji = m.G21
	if jh == ji {
		goto cB
	}
	aJ = c + 68
	H = e
	ah = 0
	aK = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah
	I = Fn4192(m, H, aJ, aK)
	a = m.M
	Fn4179(m, ah)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto ak
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	if I != 0 {
		goto cC
	}
	f = 0
	g = d
	h = 50
	goto a
cB:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eU {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eU + 1
cD:
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eV + 1
cE:
	bt = 1
	bu = c + 64
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		aJ = bu
		H = af
		ah = ag
		aK = bt
		goto A
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	if eX != 0 {
		aJ = bu
		H = af
		ah = ag
		aK = bt
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = bu
	H = af
	ah = ag
	aK = bt
	goto A
cC:
	jj = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[70])))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jk)+76))
	if e1 == 0 {
		goto cF
	}
	jl = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, b, e0, I)
	a = m.M
	e2 = jl
cG:
	e3 = 0
	if e3 <= e2 {
		goto cH
	}
	q = I
	t = 50
	u = j
	v = d
	w = e3
	goto b
cF:
	jm = m.Env.PyObject_SetAttr(m, b, e0, I)
	a = m.M
	e2 = jm
	goto cG
cH:
	e4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e4 {
		goto al
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e5
	if e5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	jn = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[71])))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jo)+76))
	if e7 == 0 {
		goto cI
	}
	jp = m.G5
	jq = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, b, e6, jp)
	a = m.M
	e8 = jq
cJ:
	e9 = 0
	if e9 <= e8 {
		goto cK
	}
	f = e9
	g = d
	h = 51
	goto a
cI:
	jr = m.G5
	js = m.Env.PyObject_SetAttr(m, b, e6, jr)
	a = m.M
	e8 = js
	goto cJ
cK:
	jt = m.G9
	if j == jt {
		goto am
	}
	ju = m.G10
	if j == ju {
		goto am
	}
	jv = m.G5
	if j != jv {
		goto cL
	}
am:
	jw = m.G9
	fc = base.B2i32(j == jw)
cM:
	if fc != 0 {
		goto cN
	}
	jx = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[48])))
	fd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fd {
		aL = bv
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd + 1
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[48])))
	aL = jz
cO:
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		i = aL
		goto d
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff == 0 {
		fj = aL
		goto an
	}
	i = aL
d:
	jG = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[75])))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jH)+76))
	if fl == 0 {
		goto cP
	}
	jI = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, b, fk, i)
	a = m.M
	fm = jI
cQ:
	fn = 0
	if fn <= fm {
		goto cR
	}
	z = fn
	A = i
	B = d
	C = 56
	goto c
cL:
	fa = 0
	fb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fa <= fb {
		fc = fb
		goto cM
	}
	f = fa
	g = d
	h = 52
	goto a
an:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = fj
	goto d
cN:
	jA = m.G9
	if j != jA {
		i = j
		goto d
	}
	jB = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[72])))
	fg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fg {
		aM = bw
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fg + 1
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[72])))
	aM = jD
cS:
	jE = m.G9
	fh = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < fh {
		i = aM
		goto d
	}
	jF = m.G9
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = fi
	if fi != 0 {
		i = aM
		goto d
	}
	fj = aM
	goto an
cP:
	jJ = m.Env.PyObject_SetAttr(m, b, fk, i)
	a = m.M
	fm = jJ
	goto cQ
cR:
	jK = m.G9
	if i == jK {
		goto ao
	}
	jL = m.G10
	if i == jL {
		goto ao
	}
	jM = m.G5
	if i != jM {
		goto cT
	}
ao:
	jN = m.G9
	fq = base.B2i32(i == jN)
cU:
	if fq != 0 {
		goto cV
	}
	am = 0
B:
	ge = m.G5
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < gf {
		P = am
		aW = i
		aX = ge
		aY = d
		goto u
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = gf + 1
	P = am
	aW = i
	aX = gg
	aY = d
	goto u
cT:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fo <= fp {
		fq = fp
		goto cU
	}
	z = fo
	A = i
	B = d
	C = 57
	goto c
ap:
	gj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gj {
		goto aq
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gk
	if gk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aq:
	gl = m.G1
	Fn4200(m, gl+74781, gi, gl+784)
	a = m.M
	gn = gh
	gp = i
	gq = d
	goto bk
ar:
	z = 0
	A = i
	B = d
	C = 63
	goto c
cV:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fr {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fr + 1
cW:
	jO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jP = m.G21
	if jO == jP {
		goto cX
	}
	aN = c + 68
	J = e
	ak = 0
	aO = -2147483648
C:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ak
	K = Fn4192(m, J, aN, aO)
	a = m.M
	Fn4179(m, ak)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fw {
		goto as
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fx
	if fx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	if K != 0 {
		goto cY
	}
	z = 0
	A = i
	B = d
	C = 59
	goto c
cX:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fs {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs + 1
cZ:
	ft = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ft {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ft + 1
c0:
	bx = 1
	by = c + 64
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		aN = by
		J = ai
		ak = aj
		aO = bx
		goto C
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		aN = by
		J = ai
		ak = aj
		aO = bx
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aN = by
	J = ai
	ak = aj
	aO = bx
	goto C
cY:
	jQ = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[76])))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jR)+76))
	if fz == 0 {
		goto c1
	}
	jS = m.T0[fz].(func(*base.Module, int32, int32, int32) int32)(m, b, fy, K)
	a = m.M
	fA = jS
c2:
	fB = 0
	if fB <= fA {
		goto c3
	}
	q = K
	t = 59
	u = i
	v = d
	w = fB
	goto b
c1:
	jT = m.Env.PyObject_SetAttr(m, b, fy, K)
	a = m.M
	fA = jT
	goto c2
c3:
	fC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fC {
		goto at
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fD
	if fD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	jU = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[52])))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if fF == 0 {
		goto c4
	}
	jW = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, b, fE)
	a = m.M
	L = jW
c5:
	if L != 0 {
		goto c6
	}
	z = 0
	A = i
	B = d
	C = 61
	goto c
c4:
	jX = m.Env.PyObject_GetAttr(m, b, fE)
	a = m.M
	L = jX
	goto c5
c6:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[77])))
	N = m.Env.PyNumber_InPlaceAdd(m, L, jZ)
	a = m.M
	if N == 0 {
		q = L
		t = 61
		u = i
		v = d
		w = 0
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto au
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	j0 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[52])))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(j1)+76))
	if fJ == 0 {
		goto c7
	}
	j2 = m.T0[fJ].(func(*base.Module, int32, int32, int32) int32)(m, b, fI, N)
	a = m.M
	fK = j2
c8:
	fL = 0
	if fL <= fK {
		goto c9
	}
	gh = fL
	gi = 61
	aP = N
	goto ap
c7:
	j3 = m.Env.PyObject_SetAttr(m, b, fI, N)
	a = m.M
	fK = j3
	goto c8
c9:
	fM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fM {
		goto av
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fN
	if fN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	j4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[52])))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fP == 0 {
		goto da
	}
	j6 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, b, fO)
	a = m.M
	l = j6
db:
	if l == 0 {
		goto ar
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fQ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fQ + 1
dc:
	j8 = m.G11
	fR = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < fR {
		goto dd
	}
	j9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(j9))) = fR + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[78])))
	fS = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fS
	al = m.Env.PyObject_VectorcallMethod(m, kb, c+64, int32(-2147483646), int32(0))
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < fT {
		goto aw
	}
	kc = m.G11
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = fU
	if fU != 0 {
		goto aw
	}
	kd = m.G11
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
aw:
	if al != 0 {
		goto de
	}
	q = l
	t = 63
	u = i
	v = d
	w = l
	goto b
da:
	j7 = m.Env.PyObject_GetAttr(m, b, fO)
	a = m.M
	l = j7
	goto db
de:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = al
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	y = m.Env.PyObject_VectorcallMethod(m, kf, c+64, int32(-2147483646), int32(0))
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto ax
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	fX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fX {
		goto ay
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ay:
	fZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fZ {
		goto az
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f0
	if f0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	if y == 0 {
		goto ar
	}
	kg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[52])))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if f2 == 0 {
		goto df
	}
	ki = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, b, f1)
	a = m.M
	o = ki
dg:
	f3 = 64
	if o == 0 {
		z = y
		A = i
		B = d
		C = f3
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f4 + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = y
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	O = m.Env.PyObject_VectorcallMethod(m, kl, c+64, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f5 {
		goto D
	}
	bz = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		f7 = bz
		goto di
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f6 {
		goto D
	}
	f7 = f6
di:
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if O == 0 {
		z = y
		A = i
		B = d
		C = f3
		goto c
	}
	km = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[52])))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kn)+76))
	if ga == 0 {
		goto dj
	}
	ko = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, b, f9, O)
	a = m.M
	gb = ko
dk:
	if 0 <= gb {
		goto dl
	}
	gh = y
	gi = 64
	aP = O
	goto ap
df:
	kj = m.Env.PyObject_GetAttr(m, b, f1)
	a = m.M
	o = kj
	goto dg
dj:
	kp = m.Env.PyObject_SetAttr(m, b, f9, O)
	a = m.M
	gb = kp
	goto dk
dl:
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gc {
		am = y
		goto B
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gd
	if gd != 0 {
		am = y
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	am = y
	goto B
L:
	aQ = t
	aR = u
	aS = v
	aT = w
	goto M
}
func Fn4870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, hq, hr, hs, ht, hu, cL, cM int64
	var hv, b, aV, hw, bR, bS, cN, bT, cO, bU, cP, hx, hy, cQ, hz, aW int32
	var cR, bV, cS, hA, cT, hB, cU, bW, cV, hC, cW, hD, cX, bX, cY, hE int32
	var cZ, hF, c0, bY, c1, hG, c2, hH, c3, bZ, hI, aX, hJ, hK, hL, aY int32
	var c4, c5, b0, aZ, c6, c7, a0, c8, b1, b2, b3, c9, hM, a1, da, db int32
	var hN, dc, hO, dd, de, hP, ag, hQ, df, hR, dg, hS, a2, v, q, d int32
	var b4, b5, W, dh, di, ah, ai, hT, dj, dk, dl, hU, hV, hW, a3, dm int32
	var dn, a4, do, dp, a5, dq, dr, a6, ds, dt, a7, du, dv, dw, dx, w int32
	var dy, hX, hY, hZ, dz, h0, h1, h2, b6, h3, h4, h5, x, h6, h7, h8 int32
	var h9, ia, b7, dA, dB, dC, dD, dE, dF, dG, ib, dH, a8, ic, id, ie int32
	var dI, G, dJ, ig, ih, ii, dK, ax, a9, dL, dM, ij, ik, ay, dN, dO int32
	var ba, dP, dQ, il, im, H, in, io, t, dR, dS, ip, iq, dT, az, b8 int32
	var dU, ir, is, bb, dV, dW, b9, c, it, iu, iv, iw, ix, dX, dY, dZ int32
	var d0, iy, iz, d1, aj, iA, iB, bc, iC, iD, g, d2, iE, ca, d3, iF int32
	var iG, d4, iH, iI, d5, iJ, d6, d7, d8, d9, iK, iL, ea, cb, eb, ec int32
	var iM, iN, ed, cc, ee, ef, eg, iO, cd, iP, aA, eh, ei, iQ, iR, iS int32
	var ej, y, iT, iU, ce, cf, ek, el, em, en, ak, aB, eo, ep, iV, e int32
	var eq, er, es, et, cg, iW, eu, iX, ev, iY, iZ, r, ew, i0, i1, al int32
	var ch, ex, ey, ez, i2, i3, i4, i5, i6, i7, i8, i9, eA, eB, ja, am int32
	var I, eC, eD, jb, eE, jc, eF, jd, je, eG, eH, eI, eJ, jf, jg, ci int32
	var eK, jh, ji, bd, jj, eL, jk, eM, jl, u, X, jm, jn, eN, eO, jo int32
	var cj, jp, aC, eP, eQ, jq, jr, js, eR, z, jt, eS, ju, eT, jv, jw int32
	var ck, eU, eV, eW, eX, f, jx, eY, eZ, jy, jz, jA, e0, jB, e1, cl int32
	var cm, jC, jD, jE, jF, aD, jG, be, e2, jH, e3, jI, jJ, bf, bg, e4 int32
	var jK, jL, e5, e6, jM, jN, jO, jP, J, jQ, e7, jR, e8, jS, jT, A int32
	var e9, fa, jU, jV, cn, co, fb, fc, fd, fe, cp, ff, fg, aE, fh, fi int32
	var fj, fk, fl, fm, fn, jW, jX, K, jY, fo, jZ, fp, j0, j1, B, fq int32
	var fr, j2, j3, cq, cr, fs, ft, fu, fv, aF, fw, fx, cs, fy, fz, fA int32
	var j4, j5, ct, j6, j7, j8, j9, L, ka, fB, kb, fC, kc, kd, C, fD int32
	var fE, ke, kf, cu, cv, fF, fG, fH, fI, cw, fJ, fK, aG, fL, fM, fN int32
	var s, fO, kg, kh, fP, ki, kj, kk, N, kl, fQ, km, fR, kn, ko, D int32
	var fS, fT, kp, kq, cx, cy, fU, fV, fW, fX, cz, aH, fY, fZ, an, f0 int32
	var f1, kr, f2, f3, f4, ks, kt, ku, O, kv, f5, kw, f6, kx, ky, E int32
	var kz, f7, f8, kA, kB, cA, cB, f9, ga, gb, gc, aI, cC, gd, ge, F int32
	var gf, gg, kC, kD, gh, kE, gi, kF, kG, gj, kH, gk, kI, kJ, gl, gm int32
	var gn, gp, bh, gq, gr, gs, gt, gu, gv, gw, gx, cD, cE, cF, cG, cH int32
	var cI, cJ, gy, gz, gA, cK, h, i, j, k, l, n, o, p, gB, P int32
	var gC, bi, bj, bk, bl, bm, bn, bo, bp, gD, gE, gF, aJ, gG, gH, bq int32
	var br, bs, bt, bu, bv, aK, bw, bx, by, bz, gI, gJ, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var Y, Z, aa, ab, ao, ac, ad, ae, gV, aL, ap, aq, ar, as, at, au int32
	var Q, av, aw, gW, gX, aM, aN, aO, aP, aQ, aR, aS, aT, gY, gZ, g0 int32
	var g1, R, S, T, af, U, V, bJ, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, bK, he, hf, bL, hg, hh, bM, hi, hj, bN, hk, hl int32
	var bO, hm, hn, bP, ho, hp, aU int32
	var kK, kL float64
	_, _, _ = hL, hT, hW
	bQ = 0
	hv = m.G0
	b = hv - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	aV = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hw
	hq = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hs
	if l3 == 0 {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto l
	}
	if bR == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 59910
	hT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aY
	}
	dj = ai + 5130
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	if l2 < 1 {
		goto a0
	}
	dk = 3
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	if l2 < 1 {
		goto a2
	}
	dl = ai + 21920
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	hU = m.G12
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, ai+104287, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	dw = m.G1
	Fn4766(m, dw+59896, 308, dw+922)
	a = m.M
	aU = 0
i:
	m.G0 = b + 144
	return aU
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bJ == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if R == 0 {
		goto t
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g6 {
		goto t
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g7
	if g7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g8 {
		goto u
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g9
	if g9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	ha = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ha {
		goto v
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hb
	if hb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	hc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bK == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
w:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bL == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
x:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bM == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hk {
		goto z
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hl
	if hl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bO == 0 {
		goto A
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
A:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bP == 0 {
		aU = S
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ho {
		aU = S
		goto i
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hp
	if hp != 0 {
		aU = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aU = S
	goto i
P:
	if aP == 0 {
		goto B
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto B
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
B:
	if aT == 0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g1
	if g1 != 0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	R = aM
	S = aN
	T = aO
	af = aQ
	U = aR
	V = aS
	goto e
c:
	gW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gW {
		goto Q
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX
	if gX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	aM = ap
	aN = aw
	aO = aq
	aP = ar
	aQ = as
	aR = at
	aS = au
	aT = av
	goto P
d:
	gV = m.G1
	Fn4766(m, gV+59896, ao, gV+922)
	a = m.M
	aL = 0
	if ad == aL {
		aM = Y
		aN = aL
		aO = Z
		aP = aa
		aQ = ab
		aR = aL
		aS = ac
		aT = ae
		goto P
	}
	ap = Y
	aq = Z
	ar = aa
	as = ab
	at = aL
	au = ac
	Q = ad
	av = ae
	aw = aL
	goto c
R:
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
	Y = gN
	Z = gO
	aa = gP
	ab = gQ
	ao = gR
	ac = gS
	ad = gT
	ae = gU
	goto d
S:
	gK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gK {
		Y = bB
		Z = bC
		aa = bD
		ab = bE
		ao = bF
		ac = bG
		ad = bH
		ae = bI
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gL
	if gL != 0 {
		Y = bB
		Z = bC
		aa = bD
		ab = bE
		ao = bF
		ac = bG
		ad = bH
		ae = bI
		goto d
	}
	gM = bA
	gN = bB
	gO = bC
	gP = bD
	gQ = bE
	gR = bF
	gS = bG
	gT = bH
	gU = bI
	goto R
C:
	gI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gI {
		goto T
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gJ
	if gJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if br == 0 {
		Y = bs
		Z = bt
		aa = bu
		ab = bv
		ao = bw
		ac = bx
		ad = by
		ae = bz
		goto d
	}
	bA = br
	bB = bs
	bC = bt
	bD = bu
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bz
	goto S
U:
	bq = 0
	br = gG
	bs = gH
	bt = q
	bu = bq
	bv = d
	aK = ah
	bw = 317
	bx = bq
	by = bq
	bz = bq
	goto C
f:
	gG = w
	gH = aJ
	goto U
V:
	gD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gD {
		Y = 0
		Z = bk
		aa = bl
		ab = d
		ao = bm
		ac = bn
		ad = bo
		ae = bp
		goto d
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gE
	gF = 0
	if gE != 0 {
		Y = gF
		Z = bk
		aa = bl
		ab = d
		ao = bm
		ac = bn
		ad = bo
		ae = bp
		goto d
	}
	gM = bj
	gN = gF
	gO = bk
	gP = bl
	gQ = d
	gR = bm
	gS = bn
	gT = bo
	gU = bp
	goto R
b:
	gC = m.G1
	Fn4766(m, gC+59896, P, gC+922)
	a = m.M
	bi = 0
	R = bi
	S = bi
	T = q
	af = d
	U = bi
	V = bi
	goto e
a4:
	dx = 0
	w = m.Env.PySet_New(m, dx)
	a = m.M
	if w != 0 {
		goto a5
	}
	gG = dx
	gH = 0
	goto U
D:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dh + 1
a6:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = di + 1
a7:
	ah = m.Env.PySet_New(m, v)
	a = m.M
	if ah != 0 {
		goto a4
	}
	P = 317
	goto b
K:
	b0 = 0
	switch l2 + -1 {
	case 0:
		b1 = b0
		b2 = b0
		goto W
	case 1:
		c7 = b0
		goto X
	case 2:
		goto a8
	default:
		goto aX
	}
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c4 {
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c5
	if c5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto h
L:
	hx = m.G1
	hy = Fn4845(m, l3, l1+l2<<2, b+64, b+96, l2, bR, hx+59910)
	a = m.M
	if hy < 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cQ != 0 {
		bV = cQ
		goto a9
	}
	hz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[85])))
	cR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cR {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cR + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	bV = aW
a9:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cS != 0 {
		bW = cS
		goto bb
	}
	hA = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < cT {
		goto bc
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = cT + 1
bc:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	bW = cU
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cV != 0 {
		bX = cV
		goto bd
	}
	hC = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < cW {
		goto be
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = cW + 1
be:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	bX = cX
bd:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		bY = cY
		goto bf
	}
	hE = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < cZ {
		goto bg
	}
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(hF))) = cZ + 1
bg:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	bY = c0
bf:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c1 != 0 {
		bZ = c1
		goto bh
	}
	hG = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < c2 {
		goto bi
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = c2 + 1
bi:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	bZ = c3
bh:
	if l2 != 0 {
		v = bV
		q = bW
		d = bX
		b4 = bY
		b5 = bZ
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hI != 0 {
		v = bV
		q = bW
		d = bX
		b4 = bY
		b5 = bZ
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 59910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 104833
	hJ = m.G12
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, aX+104287, b+32)
	a = m.M
	goto l
M:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	goto L
N:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	goto M
aW:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cN + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	goto N
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c9 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	if b1 != 0 {
		db = b1
		goto bn
	}
	hM = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[85])))
	da = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = da + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	db = a1
bn:
	if b2 != 0 {
		de = b2
		goto bp
	}
	hN = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < dc {
		goto bq
	}
	hO = m.G5
	*(*int32)(unsafe.Add(a, uint32(hO))) = dc + 1
bq:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = dd
bp:
	hP = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(hP)))
	if ag < 1073741824 {
		goto br
	}
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hQ
bs:
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hR
Y:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	v = db
	q = de
	d = a2
	b4 = a2
	b5 = a2
	goto D
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c8 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c8 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	b1 = a0
	b2 = c7
	goto W
a8:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c6 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	c7 = aZ
	goto X
bv:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = ag + 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg
	if 1073741821 < ag {
		goto Y
	}
	hS = m.G5
	*(*int32)(unsafe.Add(a, uint32(hS))) = ag + 3
	goto Y
br:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df
	if ag != 1073741823 {
		goto bv
	}
	goto bs
aY:
	dj = ai + 5883
	goto aZ
a0:
	dk = 1
	goto a1
a2:
	dl = ai + 104833
	goto a3
a5:
	dy = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[85])))
	hZ = m.Env.PySet_Add(m, w, hY)
	a = m.M
	if hZ < dy {
		aJ = dy
		goto f
	}
	dz = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[86])))
	h2 = m.Env.PySet_Add(m, w, h1)
	a = m.M
	if h2 < dz {
		aJ = dz
		goto f
	}
	b6 = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[87])))
	h5 = m.Env.PySet_Add(m, w, h4)
	a = m.M
	if h5 < b6 {
		aJ = b6
		goto f
	}
	x = m.Env.PyObject_RichCompare(m, ah, w, int32(1))
	a = m.M
	if x == 0 {
		aJ = b6
		goto f
	}
	h6 = m.G9
	if x == h6 {
		goto Z
	}
	h7 = m.G10
	if x == h7 {
		goto Z
	}
	h8 = m.G5
	if x != h8 {
		goto bw
	}
Z:
	h9 = m.G9
	b7 = base.B2i32(x == h9)
bx:
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto aa
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	dC = 0
	if b7 < dC {
		aJ = dC
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dD {
		goto ab
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dE
	if dE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto ac
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if b7 != 0 {
		goto by
	}
	ib = m.G1
	dH = 318
	a8 = m.Env.PyObject_Repr(m, v)
	a = m.M
	if a8 == 0 {
		P = dH
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[88])))
	id = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ie = m.G27
	if id == ie {
		G = a8
		goto bz
	}
	dI = Fn4863(m, a8, ic)
	a = m.M
	if dI == 0 {
		P = dH
		goto b
	}
	G = dI
bz:
	dJ = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ii = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ax = Fn4864(m, b+64, 3, ii+36, dK<<25>>31+int32(uint32(dK)>>2)&7)
	a = m.M
	if ax != 0 {
		goto bA
	}
	a9 = 0
	bj = G
	bk = q
	bl = a9
	bm = 318
	bn = a9
	bo = a9
	bp = a9
	goto V
bw:
	ia = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	b7 = ia
	goto bx
by:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[86])))
	H = m.Env.PySequence_Contains(m, v, im)
	a = m.M
	if 0 <= H {
		goto bB
	}
	P = 319
	goto b
bA:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	ij = m.G22
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	ay = Fn4772(m, ik, b+136, -2147483647)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dN {
		goto ae
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO
	if dO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	ba = 318
	if ay == 0 {
		P = ba
		goto b
	}
	Fn4865(m, ay, 0)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dP {
		P = ba
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		P = ba
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	P = ba
	goto b
bB:
	in = m.G10
	io = m.G9
	if H == 1 {
		goto bC
	}
	t = in
bD:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dR + 1
bE:
	dS = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[85])))
	dT = m.Env.PySequence_Contains(m, v, iq)
	a = m.M
	if dS <= dT {
		goto bF
	}
	az = 0
	h = az
	i = 320
	j = q
	k = az
	l = d
	n = az
	o = az
	p = az
a:
	gB = m.G1
	Fn4766(m, gB+59896, i, gB+922)
	a = m.M
	ap = h
	aq = j
	ar = k
	as = l
	at = n
	au = o
	Q = t
	av = p
	aw = dS
	goto c
bC:
	t = io
	goto bD
bF:
	if dT != 1 {
		goto bG
	}
	b8 = m.G9
	dU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dU < 1073741824 {
		dW = dU
		b9 = b8
		goto af
	}
	c = b8
ag:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[91])))
	if iu == 0 {
		goto E
	}
	iv = m.G9
	if c == iv {
		goto bH
	}
	iw = m.G10
	if c != iw {
		goto bI
	}
bH:
	ix = m.G9
	dZ = base.B2i32(c == ix)
bJ:
	if H == 1 {
		goto E
	}
	if dZ != 0 {
		goto E
	}
	d0 = 0
	iy = m.G40
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	Fn4865(m, iz, d0)
	a = m.M
	d1 = d0
bK:
	gz = 321
	gA = d1
bL:
	cK = 0
	h = cK
	i = gz
	j = q
	k = c
	l = d
	n = gA
	o = cK
	p = cK
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dW + 1
	c = b9
	goto ag
bG:
	ir = m.G9
	is = m.G10
	if H == 1 {
		goto bM
	}
	bb = ir
bN:
	dV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dV {
		c = bb
		goto ag
	}
	dW = dV
	b9 = bb
	goto af
bM:
	bb = is
	goto bN
E:
	aj = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[87])))
	bc = m.Env.PySequence_Contains(m, v, iB)
	a = m.M
	if aj <= bc {
		goto bO
	}
	gz = 322
	gA = aj
	goto bL
bI:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dY < dX {
		d1 = dX
		goto bK
	}
	dZ = dY
	goto bJ
bO:
	iC = m.G10
	iD = m.G9
	if bc == 1 {
		goto bP
	}
	g = iC
bQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d2 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d2 + 1
bR:
	iE = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[92])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d3 {
		d4 = ca
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d3 + 1
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[92])))
	d4 = iG
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d4
	iH = m.G10
	iI = m.G9
	d5 = base.B2i32(c == iI) | base.B2i32(c == iH)
	if d5 != 1 {
		goto bT
	}
	iJ = m.G9
	d9 = base.B2i32(c == iJ)
bU:
	if d9 == 0 {
		goto j
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[85])))
	ea = Fn4860(m, b+140, iL)
	a = m.M
	if ea != 0 {
		goto bV
	}
	cI = 325
	cJ = aj
ah:
	gy = 0
	h = gy
	i = cI
	j = q
	k = c
	l = d
	n = cJ
	o = gy
	p = g
	goto a
bP:
	g = iD
	goto bQ
bT:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d6 <= d7 {
		d9 = d7
		goto bU
	}
	d8 = 0
	h = d6
	i = 324
	j = q
	k = c
	l = d
	n = d8
	o = d8
	p = g
	goto a
j:
	if H != 1 {
		goto k
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[86])))
	ed = Fn4860(m, b+140, iN)
	a = m.M
	if ed != 0 {
		goto bW
	}
	cI = 327
	cJ = aj
	goto ah
bV:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto j
k:
	eg = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[93])))
	cd = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[94])))
	iP = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cd, iP)
	a = m.M
	if aA == 0 {
		goto bX
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		y = aA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eh + 1
	y = aA
ai:
	iT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iU = m.G21
	if iT == iU {
		goto bY
	}
	ak = 0
	aB = y
	eo = b + 68
	ep = -2147483646
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	iV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iV
	e = Fn4772(m, aB, eo, ep)
	a = m.M
	if ak == 0 {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	es = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < es {
		goto aj
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = et
	if et != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	cg = 0
	if e == cg {
		cH = cg
		goto G
	}
	iW = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[95])))
	iX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ev == 0 {
		goto b0
	}
	iY = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, W, eu)
	a = m.M
	r = iY
b1:
	if r != 0 {
		goto b2
	}
	h = 0
	i = 329
	j = q
	k = c
	l = d
	n = cg
	o = e
	p = g
	goto a
bW:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ee {
		goto k
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ef
	if ef != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto k
G:
	cI = 328
	cJ = cH
	goto ah
bX:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto b3
	}
	iQ = m.G16
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, ei, iR)
	a = m.M
	if iS == 0 {
		cH = aj
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	ej = Fn4790(m, cd)
	a = m.M
	if ej == 0 {
		cH = aj
		goto G
	}
	y = ej
	goto ai
bY:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ek {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
b4:
	el = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < el {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = el + 1
b5:
	em = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	ak = cf
	aB = ce
	eo = b + 64
	ep = 3
	goto bZ
b0:
	iZ = m.Env.PyObject_GetAttr(m, W, eu)
	a = m.M
	r = iZ
	goto b1
b2:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i0 = m.G28
	i1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[96])))
	if ew != i0 {
		goto b6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ch&1 == 0 {
		goto b7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		I = al
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
	I = al
al:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	jb = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[95])))
	jc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if eF == 0 {
		goto b8
	}
	jd = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, W, eE, I)
	a = m.M
	eG = jd
b9:
	eH = 0
	if eH <= eG {
		goto ca
	}
	cD = eH
	cE = q
	cF = I
	cG = 329
an:
	br = cD
	bs = 0
	bt = cE
	bu = c
	bv = d
	aK = cF
	bw = cG
	bx = e
	by = t
	bz = g
	goto C
g:
	if am != 0 {
		I = am
		goto al
	}
	bA = r
	bB = 0
	bC = q
	bD = c
	bE = d
	bF = 329
	bG = e
	bH = t
	bI = g
	goto S
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ey != 0 {
		goto cc
	}
	eB = eA
cd:
	ja = m.Env.PyLong_FromLong(m, eB+1)
	a = m.M
	am = ja
	goto g
b6:
	i7 = m.G29
	if ew != i7 {
		goto ce
	}
	kK = *(*float64)(unsafe.Add(a, uint32(r)+8))
	i8 = m.Env.PyFloat_FromDouble(m, base.F64_add(kK, float64(1)))
	a = m.M
	am = i8
	goto g
b7:
	ey = ch & 2
	ez = int32(uint32(ch) >> 3)
	if ez == 1 {
		goto cb
	}
	if ez != 2 {
		goto cf
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	cL = ht<<30 | hu
	if ey != 0 {
		goto cg
	}
	cM = cL
ch:
	i2 = m.Env.PyLong_FromLongLong(m, cM+1)
	a = m.M
	am = i2
	goto g
cf:
	i3 = m.G28
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+48))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, r, al)
	a = m.M
	am = i6
	goto g
cg:
	cM = 0 - cL
	goto ch
ce:
	i9 = m.Env.PyNumber_InPlaceAdd(m, r, al)
	a = m.M
	am = i9
	goto g
cc:
	eB = 0 - eA
	goto cd
b8:
	je = m.Env.PyObject_SetAttr(m, W, eE, I)
	a = m.M
	eG = je
	goto b9
ca:
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eI {
		goto ao
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eJ
	if eJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	jf = m.G5
	if q != jf {
		u = q
		goto H
	}
	jg = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[97])))
	eK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eK {
		bd = ci
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eK + 1
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[97])))
	bd = ji
ci:
	jj = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < eL {
		u = bd
		goto H
	}
	jk = m.G5
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = eM
	if eM != 0 {
		u = bd
		goto H
	}
	jl = m.G5
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
	u = bd
H:
	X = 0
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[98])))
	eN = Fn4871(m, u, jn)
	a = m.M
	if !(X <= eN) {
		h = 0
		i = 332
		j = u
		k = c
		l = d
		n = X
		o = e
		p = g
		goto a
	}
	if eN == 0 {
		f = u
		goto ap
	}
	eO = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[93])))
	cj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[99])))
	jp = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jo, cj, jp)
	a = m.M
	if aC == 0 {
		goto cj
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eP {
		z = aC
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eP + 1
	z = aC
aq:
	jt = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[100])))
	ju = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eT == 0 {
		goto ck
	}
	jv = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, z, eS)
	a = m.M
	ck = jv
cl:
	if ck != 0 {
		goto cm
	}
	cD = 0
	cE = u
	cF = z
	cG = 333
	goto an
ar:
	h = 0
	i = 333
	j = u
	k = c
	l = d
	n = X
	o = e
	p = g
	goto a
ap:
	jx = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[98])))
	if f == eY {
		goto cn
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jy = m.G28
	if eZ != jy {
		goto co
	}
	jz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = jz & 1
as:
	if cl == 0 {
		goto cp
	}
cn:
	if bc == 1 {
		goto cq
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jD
	jE = m.G22
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	aD = Fn4772(m, jF, b+68, -2147483647)
	a = m.M
	jG = m.G10
	if aD == cm {
		bf = cm
		bg = jG
		goto I
	}
	be = 0
	Fn4865(m, aD, be)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	jH = m.G10
	if 1073741823 < e2 {
		bf = be
		bg = jH
		goto I
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e3
	jI = m.G10
	if e3 != 0 {
		bf = be
		bg = jI
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	jJ = m.G10
	bf = be
	bg = jJ
I:
	h = 0
	i = 336
	j = f
	k = c
	l = d
	n = bf
	o = e
	p = bg
	goto a
cj:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto cr
	}
	jq = m.G16
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eQ, jr)
	a = m.M
	if js == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	eR = Fn4790(m, cj)
	a = m.M
	if eR == 0 {
		goto ar
	}
	z = eR
	goto aq
ck:
	jw = m.Env.PyObject_GetAttr(m, z, eS)
	a = m.M
	ck = jw
	goto cl
cm:
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eU {
		goto at
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	eW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eW {
		goto au
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eX
	if eX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	f = ck
	goto ap
av:
	ap = 0
	aq = f
	ar = c
	as = d
	at = 0
	au = e
	Q = t
	av = gx
	aw = e
	goto c
cp:
	if d5 != 0 {
		goto cs
	}
	e5 = 0
	e6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if e5 <= e6 {
		goto ct
	}
	h = e5
	i = 338
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
co:
	jA = m.G29
	if eZ == jA {
		kL = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cl = base.F64_eq(kL, float64(0))
		goto as
	}
	e0 = 0
	jB = m.Env.PyObject_RichCompare(m, f, eY, int32(2))
	a = m.M
	e1 = Fn4855(m, jB)
	a = m.M
	if e0 <= e1 {
		cl = e1
		goto as
	}
	h = e0
	i = 334
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
cq:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	jK = m.G9
	if 1073741823 < e4 {
		gx = jK
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e4 + 1
	jL = m.G9
	gx = jL
	goto av
aw:
	h = 0
	i = 341
	j = f
	k = c
	l = d
	n = gw
	o = e
	p = g
	goto a
ax:
	gs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ay:
	gu = m.G1
	Fn4766(m, gu+59896, gr, gu+922)
	a = m.M
	gv = 0
	ap = gq
	aq = f
	ar = c
	as = d
	at = gv
	au = e
	Q = t
	av = g
	aw = gv
	goto c
az:
	h = 0
	i = 344
	j = f
	k = c
	l = d
	n = gp
	o = e
	p = g
	goto a
J:
	if bc != 1 {
		goto cu
	}
	fO = *(*int32)(unsafe.Add(a, uint32(s)))
	kg = m.G9
	if 1073741823 < fO {
		fP = kg
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fO + 1
	kh = m.G9
	fP = kh
cv:
	ap = s
	aq = f
	ar = c
	as = d
	at = 0
	au = e
	Q = t
	av = fP
	aw = s
	goto c
aA:
	if fn == 0 {
		goto cw
	}
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[99])))
	K = Fn4769(m, jX)
	a = m.M
	if K == 0 {
		gw = X
		goto aw
	}
	jY = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[102])))
	jZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fp == 0 {
		goto cx
	}
	j0 = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, K, fo)
	a = m.M
	B = j0
cy:
	if B != 0 {
		goto cz
	}
	cD = 0
	cE = f
	cF = K
	cG = 341
	goto an
aB:
	h = 0
	i = 339
	j = f
	k = c
	l = d
	n = fm
	o = e
	p = g
	goto a
aC:
	fk = 0
	fl = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fk <= fl {
		fn = fl
		goto aA
	}
	h = fk
	i = 340
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
aD:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[99])))
	J = Fn4769(m, jP)
	a = m.M
	if J == 0 {
		fm = X
		goto aB
	}
	jQ = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[103])))
	jR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if e8 == 0 {
		goto cA
	}
	jS = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, J, e7)
	a = m.M
	A = jS
cB:
	if A != 0 {
		goto cC
	}
	bh = J
	gq = 0
	gr = 339
	goto ax
ct:
	if H != 1 {
		goto aC
	}
	if e6 == 0 {
		goto aC
	}
	goto aD
cs:
	if H != 1 {
		goto cD
	}
	jM = m.G9
	if c == jM {
		goto aD
	}
cD:
	jN = m.G9
	fn = base.B2i32(c == jN)
	goto aA
cA:
	jT = m.Env.PyObject_GetAttr(m, J, e7)
	a = m.M
	A = jT
	goto cB
cC:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aE
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	jU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jV = m.G21
	if jU == jV {
		goto cE
	}
	cp = 0
	ff = b + 64 | 4
	fg = -2147483645
	aE = A
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	fh = Fn4772(m, aE, ff, fg)
	a = m.M
	Fn4752(m, cp)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	if fh != 0 {
		s = fh
		goto J
	}
	fm = 0
	goto aB
cE:
	cn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	co = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fb {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fb + 1
cG:
	fc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fc + 1
cH:
	fd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fd {
		goto aG
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fe
	if fe != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	cp = co
	ff = b + 64
	fg = 4
	aE = cn
	goto cF
cw:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[91])))
	if j5 == 0 {
		goto aH
	}
	if H == 1 {
		goto aH
	}
	ct = 0
	j6 = m.G40
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	Fn4865(m, j7, ct)
	a = m.M
	h = ct
	i = 343
	j = f
	k = c
	l = d
	n = ct
	o = e
	p = g
	goto a
cx:
	j1 = m.Env.PyObject_GetAttr(m, K, fo)
	a = m.M
	B = j1
	goto cy
cz:
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto aI
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	j2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j3 = m.G21
	if j2 == j3 {
		goto cI
	}
	aF = B
	fw = b + 68
	fx = -2147483646
	cs = 0
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	fy = Fn4772(m, aF, fw, fx)
	a = m.M
	Fn4752(m, cs)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	if fy != 0 {
		s = fy
		goto J
	}
	gw = 0
	goto aw
cI:
	cq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fs {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fs + 1
cK:
	ft = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ft {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ft + 1
cL:
	fu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	aF = cq
	fw = b + 64
	fx = 3
	cs = cr
	goto cJ
aH:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[99])))
	L = Fn4769(m, j9)
	a = m.M
	if L == 0 {
		gp = X
		goto az
	}
	ka = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[104])))
	kb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if fC == 0 {
		goto cM
	}
	kc = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, L, fB)
	a = m.M
	C = kc
cN:
	if C != 0 {
		goto cO
	}
	bj = L
	bk = f
	bl = c
	bm = 344
	bn = e
	bo = t
	bp = g
	goto V
cM:
	kd = m.Env.PyObject_GetAttr(m, L, fB)
	a = m.M
	C = kd
	goto cN
cO:
	fD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fD {
		goto aL
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fE
	if fE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	ke = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kf = m.G21
	if ke == kf {
		goto cP
	}
	cw = 0
	fJ = b + 68
	fK = -2147483646
	aG = C
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cw
	fL = Fn4772(m, aG, fJ, fK)
	a = m.M
	Fn4752(m, cw)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aM:
	if fL != 0 {
		s = fL
		goto J
	}
	gp = 0
	goto az
cP:
	cu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fF {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fF + 1
cR:
	fG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fG {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fG + 1
cS:
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	cw = cv
	fJ = b + 64
	fK = 3
	aG = cu
	goto cQ
cu:
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[99])))
	kk = m.G10
	N = Fn4769(m, kj)
	a = m.M
	if N == 0 {
		h = s
		i = 347
		j = f
		k = c
		l = d
		n = X
		o = e
		p = kk
		goto a
	}
	kl = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[105])))
	km = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if fR == 0 {
		goto cT
	}
	kn = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, N, fQ)
	a = m.M
	D = kn
cU:
	if D != 0 {
		goto cV
	}
	bh = N
	gq = s
	gr = 347
	goto ax
cT:
	ko = m.Env.PyObject_GetAttr(m, N, fQ)
	a = m.M
	D = ko
	goto cU
cV:
	fS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fS {
		goto aO
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fT
	if fT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aO:
	kp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kq = m.G21
	if kp == kq {
		goto cW
	}
	cz = 0
	aH = D
	fY = b + 68
	fZ = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	an = Fn4772(m, aH, fY, fZ)
	a = m.M
	Fn4752(m, cz)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f0 {
		goto aP
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f1
	if f1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	kr = m.G10
	f2 = 0
	if an != 0 {
		goto cY
	}
	h = s
	i = 347
	j = f
	k = c
	l = d
	n = f2
	o = e
	p = kr
	goto a
cW:
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fU {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fU + 1
cZ:
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fV + 1
c0:
	fW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fW {
		goto aQ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fX
	if fX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	cz = cy
	aH = cx
	fY = b + 64
	fZ = 2
	goto cX
cY:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f3 {
		goto aR
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f4
	if f4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aR:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[99])))
	ku = m.G10
	O = Fn4769(m, kt)
	a = m.M
	if O == 0 {
		gm = f2
		gn = ku
		goto aS
	}
	kv = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[106])))
	kw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if f6 == 0 {
		goto c1
	}
	kx = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, O, f5)
	a = m.M
	E = kx
c2:
	kz = m.G10
	if E != 0 {
		goto c3
	}
	br = 0
	bs = s
	bt = f
	bu = c
	bv = an
	aK = O
	bw = 348
	bx = e
	by = t
	bz = kz
	goto C
aS:
	h = s
	i = 348
	j = f
	k = c
	l = an
	n = gm
	o = e
	p = gn
	goto a
c1:
	ky = m.Env.PyObject_GetAttr(m, O, f5)
	a = m.M
	E = ky
	goto c2
c3:
	f7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f7 {
		goto aT
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	kA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kB = m.G21
	if kA == kB {
		goto c4
	}
	aI = E
	cC = 0
	gd = b + 64 | 4
	ge = -2147483644
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	F = Fn4772(m, aI, gd, ge)
	a = m.M
	Fn4752(m, cC)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gf {
		goto aU
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gg
	if gg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	kC = m.G10
	if F != 0 {
		goto c6
	}
	gm = 0
	gn = kC
	goto aS
c4:
	cA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f9 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f9 + 1
c7:
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga + 1
c8:
	gb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gb {
		goto aV
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gc
	if gc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	aI = cA
	cC = cB
	gd = b + 64
	ge = 5
	goto c5
c6:
	kD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[107])))
	kE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kE)+76))
	if gi == 0 {
		goto c9
	}
	kF = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, F, gh, v)
	a = m.M
	gj = kF
da:
	kH = m.G10
	if 0 <= gj {
		goto db
	}
	h = s
	i = 349
	j = f
	k = c
	l = an
	n = F
	o = e
	p = kH
	goto a
c9:
	kG = m.Env.PyObject_SetAttr(m, F, gh, v)
	a = m.M
	gj = kG
	goto da
db:
	gk = *(*int32)(unsafe.Add(a, uint32(F)))
	kI = m.G10
	if 1073741823 < gk {
		gl = kI
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gk + 1
	kJ = m.G10
	gl = kJ
dc:
	ap = s
	aq = f
	ar = c
	as = an
	at = F
	au = e
	Q = t
	av = gl
	aw = F
	goto c
}
func Fn8978(m *base.Module, l0 int32) int32 {
	a := m.M
	var dz, d, dA, bM, dB, dC, dD, bN, bO, J, U, bP, bQ, bR, bS, bT int32
	var bU, V, dE, dF, dG, dH, W, bV, X, bW, dI, bX, Y, dJ, bY, dK int32
	var bZ, b0, b1, b2, b3, b4, b5, Z, j, C, b6, b7, aa, dL, dM, u int32
	var K, q, dN, dO, b8, b9, dP, ca, cb, ab, D, dQ, dR, ac, L, ad int32
	var ae, N, O, af, P, ag, ah, dS, dT, cc, cd, Q, dU, R, ce, cf int32
	var dV, cg, ch, dW, ci, cj, dX, ck, cl, cm, ai, r, s, dY, dZ, d0 int32
	var cn, d1, co, d2, cp, d3, cq, d4, cr, d5, cs, d6, aj, ak, d7, d8 int32
	var ct, cu, d9, ea, cv, E, cw, cx, cy, cz, eb, ec, cA, ed, ee, ef int32
	var eg, al, eh, ei, ej, ek, am, el, em, cB, en, eo, l, an, ep, eq int32
	var v, er, es, et, cC, w, ao, cD, eu, ev, ew, cE, cF, cG, ex, ey int32
	var t, cH, ez, cI, x, eA, eB, eC, cJ, cK, cL, cM, e, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, y, cN, cO, ff, fg, fh, cP, cQ, ap, fi, fj, fk, fl int32
	var aq, fm, fn, fo, fp, ar, fq, fr, fs, ft, as, fu, fv, fw, fx, at int32
	var fy, fz, fA, fB, au, fC, fD, fE, fF, av, fG, fH, fI, fJ, aw, fK int32
	var fL, fM, fN, ax, fO, fP, fQ, fR, ay, fS, fT, fU, fV, az, fW, fX int32
	var fY, fZ, aA, f0, f1, f2, f3, aB, f4, f5, f6, f7, aC, f8, f9, ga int32
	var gb, aD, gc, gd, ge, gf, aE, gg, gh, gi, gj, aF, gk, gl, gm, gn int32
	var aG, gp, gq, gr, gs, aH, gt, gu, gv, gw, aI, gx, gy, gz, gA, aJ int32
	var gB, gC, gD, gE, aK, gF, gG, gH, gI, aL, gJ, gK, gL, gM, aM, gN int32
	var gO, gP, gQ, aN, gR, gS, gT, gU, aO, gV, gW, gX, gY, aP, gZ, g0 int32
	var g1, g2, aQ, g3, g4, g5, g6, aR, g7, g8, g9, ha, aS, hb, hc, hd int32
	var he, aT, hf, hg, hh, hi, aU, hj, hk, hl, hm, aV, hn, ho, hp, hq int32
	var aW, hr, hs, ht, hu, aX, hv, hw, hx, hy, aY, hz, hA, hB, hC, aZ int32
	var hD, hE, hF, hG, a0, hH, hI, hJ, hK, a1, hL, hM, hN, hO, a2, hP int32
	var hQ, hR, hS, a3, hT, hU, hV, hW, a4, hX, hY, hZ, h0, a5, h1, h2 int32
	var h3, h4, a6, h5, h6, h7, h8, a7, h9, ia, ib, ic, a8, id, ie, ig int32
	var ih, a9, ii, ij, ik, il, ba, im, in, io, ip, bb, iq, ir, is, it int32
	var bc, iu, iv, iw, ix, bd, iy, iz, iA, iB, be, iC, iD, iE, iF, bf int32
	var iG, iH, iI, iJ, bg, iK, iL, iM, iN, bh, iO, iP, iQ, iR, bi, iS int32
	var iT, iU, iV, bj, iW, iX, iY, iZ, bk, i0, i1, i2, i3, bl, i4, i5 int32
	var i6, i7, bm, i8, i9, ja, jb, bn, jc, jd, je, jf, bo, jg, jh, ji int32
	var jj, bp, jk, jl, jm, jn, bq, jo, jp, jq, jr, br, js, jt, ju, jv int32
	var bs, jw, jx, jy, jz, bt, jA, jB, jC, jD, bu, jE, jF, jG, jH, bv int32
	var jI, jJ, jK, jL, bw, jM, jN, jO, jP, bx, jQ, jR, jS, jT, by, jU int32
	var jV, jW, jX, bz, jY, jZ, j0, j1, bA, j2, j3, j4, j5, bB, j6, j7 int32
	var j8, j9, bC, ka, kb, kc, kd, bD, ke, kf, kg, kh, bE, ki, kj, kk int32
	var kl, i, cR, S, cS, km, kn, ko, cT, cU, kp, kq, kr, cV, cW, ks int32
	var kt, ku, cX, cY, kv, kw, kx, cZ, c0, ky, kz, kA, c1, c2, k, c3 int32
	var bF, c4, kB, kC, kD, c5, kE, kF, kG, F, kH, kI, kJ, kK, o, kL int32
	var G, c6, kM, kN, kO, c7, c8, n, c9, da, kP, kQ, kR, H, kS, kT int32
	var kU, kV, p, kW, I, db, dc, kX, kY, kZ, dd, de, z, df, dg, k0 int32
	var k1, k2, dh, di, f, g, h, dj, dk, A, B, dl, dm, dn, bG, bH int32
	var do, dp, k3, k4, k5, bI, bJ, dq, dr, ds, dt, b, c, k6, du, k7 int32
	var k8, bK, dv, T, k9, dw, dx, la, lb, lc, ld, le, lf, dy, bL int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int64
	var lw, lx, ly, lz int64
	_, _, _ = dI, kL, kW
	dz = m.G0
	d = dz - 368
	m.G0 = d
	dA = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[108])))
	if bM == 0 {
		goto x
	}
	if bM != l0 {
		goto y
	}
	bL = 0
h:
	m.G0 = d + 368
	return bL
x:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN + 1
z:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[108]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[109]))) = J
	U = 0
	if J != 0 {
		goto A
	}
	b = U
	c = 1
a:
	k6 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[108])))
	if du == 0 {
		goto B
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[109])))
	if b^1|base.B2i32(k8 == 0) != 0 {
		T = du
		goto C
	}
	bK = m.G1
	Fn8987(m, bK+12080, c, bK+1001)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[108])))
	if dv == 0 {
		goto c
	}
	T = dv
C:
	k9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[108]))) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dx
	if dx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[108])))
	if lf != 0 {
		goto D
	}
	dy = -1
E:
	bL = dy
	goto h
y:
	dB = m.G1
	dC = m.G6
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+99272)
	a = m.M
	bL = -1
	goto h
A:
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bP + 1
F:
	bQ = m.G1
	bR = m.Env.PyImport_AddModuleRef(m, bQ+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[110]))) = bR
	if bR == 0 {
		b = U
		c = 1
		goto a
	}
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[111]))) = bT
	if bT == 0 {
		b = U
		c = 1
		goto a
	}
	bU = 0
	V = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[110])))
	dG = m.Env.PyObject_SetAttrString(m, dE, V+84169, dF)
	a = m.M
	if !(bU <= dG) {
		b = bU
		c = 1
		goto a
	}
	dH = m.G7
	W = *(*int32)(unsafe.Add(a, uint32(dH)))
	if W&-65536 == 51314688 {
		goto G
	}
	bV = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(W) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(W)>>(uint(bV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X + 12085
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X + 46433
	bW = d + 48
	dI = m.Env.PyOS_snprintf(m, bW, int32(200), X+68343, d+bV)
	a = m.M
	bX = 1
	Y = 0
	dJ = m.Env.PyErr_WarnEx(m, Y, bW, bX)
	a = m.M
	if dJ < Y {
		b = Y
		c = bX
		goto a
	}
G:
	bY = 0
	dK = m.G1
	bZ = m.Env.PyTuple_New(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[112]))) = bZ
	if bZ == 0 {
		b = bY
		c = 1
		goto a
	}
	b0 = 0
	b1 = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, b1+104833, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[113]))) = b2
	if b2 == 0 {
		b = b0
		c = 1
		goto a
	}
	b3 = 0
	b4 = m.G1
	b5 = m.Env.PyUnicode_FromStringAndSize(m, b4+104833, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[114]))) = b5
	if b5 == 0 {
		b = b3
		c = 1
		goto a
	}
	Z = 0
	j = m.Env.PyBytes_FromStringAndSize(m, Z, int32(2577))
	a = m.M
	if j == Z {
		b = Z
		c = 1
		goto a
	}
	C = j + 16
	b6 = 0
	b7 = b6
	aa = b6
H:
	dL = m.G1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+487952+aa))))
	u = b7
	K = dM | 65280
	q = aa + 1
I:
	if K&1 == 0 {
		goto J
	}
	dN = m.G1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+487952+q))))
	*(*uint8)(unsafe.Add(a, uint32(C+u))) = uint8(dO)
	b8 = 1
	N = u + b8
	O = q + b8
K:
	if 2577 <= uint32(N) {
		goto L
	}
	if K&512 == 0 {
		b7 = N
		aa = O
		goto H
	}
	u = N
	K = int32(uint32(K) >> 1)
	q = O
	goto I
L:
	if O != 1767 {
		goto M
	}
	af = 0
	P = af
	ag = af
	ah = af
N:
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+487456+P))))
	cc = dT & 63
	cd = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, C+ah, cc, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Q
	if Q == cd {
		R = Q
		goto i
	}
	if uint32(ag) < 8 {
		R = Q
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(d)+48))
	R = dU
i:
	if R != 0 {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	b = 0
	c = 1
	goto a
J:
	b9 = q + 2
	dP = m.G1
	ca = dP + 487952 + q
	cb = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	ab = cb & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ca+1))))
	if cb <= -1 {
		goto P
	}
	ac = b9
	L = D
	ad = ab
k:
	ae = L + 3
	if ae == 0 {
		goto Q
	}
	base.MemoryCopy(m, C+u, C+(u-(ad+L))+-3, ae)
Q:
	N = ae + u
	O = ac
	goto K
P:
	if !(base.I32_extend8_s(D) < 0) {
		ac = b9
		L = D & 31
		ad = D<<2&384 + ab
		goto k
	}
	dQ = m.G1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+487952+q+2))))
	ac = q + 3
	L = dR
	ad = D<<7&16256 + ab
	goto k
l:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = ds
	c = dt
	goto a
M:
	k3 = m.G1
	k4 = m.G6
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	m.Env.PyErr_SetString(m, k5, k3+67512)
	a = m.M
	bI = 0
	bJ = 1
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		b = bI
		c = bJ
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		b = bI
		c = bJ
		goto a
	}
	ds = bI
	dt = bJ
	goto l
R:
	dW = m.G1
	ci = C + cg
	cj = m.Env.PyBytes_FromStringAndSize(m, ci, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[115]))) = cj
	if cj == 0 {
		goto m
	}
	dX = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, ci+28, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[116]))) = ck
	if ck == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ai = 96
S:
	r = 0
	s = 1
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+950132+ai)))
	d0 = m.Env.PyObject_Hash(m, dZ)
	a = m.M
	if d0 == -1 {
		b = r
		c = s
		goto a
	}
	cn = ai + 4
	if cn != 600 {
		ai = cn
		goto S
	}
	d1 = m.G1
	co = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[117]))) = co
	if co == 0 {
		b = r
		c = s
		goto a
	}
	d2 = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[118]))) = cp
	if cp == 0 {
		b = r
		c = s
		goto a
	}
	d3 = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[119]))) = cq
	if cq == 0 {
		b = r
		c = s
		goto a
	}
	d4 = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[120]))) = cr
	if cr == 0 {
		b = r
		c = s
		goto a
	}
	d5 = m.G1
	cs = m.Env.PyLong_FromLong(m, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[121]))) = cs
	if cs == 0 {
		b = r
		c = s
		goto a
	}
	d6 = m.G1
	aj = d6 + 950752
	ak = -148
T:
	d7 = m.G1
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(d7+489728+ak+148))))
	ct = m.Env.PyLong_FromLong(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct == 0 {
		b = r
		c = s
		goto a
	}
	cu = ak + 2
	if cu != 0 {
		aj = aj + 4
		ak = cu
		goto T
	}
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 != 0 {
		goto d
	}
	ea = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	cv = 1
	E = m.Env.PyTuple_Pack(m, cv, d)
	a = m.M
	if E == 0 {
		goto U
	}
	cw = m.G1
	cx = Fn8979(m, 0, cw+816608, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[122]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		cA = cx
		goto V
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[122])))
	cA = ec
V:
	if cA != 0 {
		goto o
	}
U:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto o
	}
	b = 1
	c = cv
	goto a
O:
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(dV+950132+P+96))) = R
	cg = ah + cc
	ch = ag + 1
	if ch != 124 {
		P = P + 4
		ag = ch
		ah = cg
		goto N
	}
	goto R
m:
	bG = 0
	bH = 1
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		b = bG
		c = bH
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp == 0 {
		ds = bG
		dt = bH
		goto l
	}
	b = bG
	c = bH
	goto a
d:
	dn = 1
	b = dn
	c = dn
	goto a
o:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		goto d
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[123])))
	if eg == 0 {
		goto X
	}
	al = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[108])))
	ei = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[124])))
	ej = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[125])))
	ek = m.Env.PyObject_SetAttr(m, eh, ei, ej)
	a = m.M
	if ek < 0 {
		goto d
	}
X:
	am = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if am == 0 {
		goto d
	}
	el = m.G1
	em = m.Env.PyDict_GetItemString(m, am, el+12085)
	a = m.M
	if em != 0 {
		goto Y
	}
	cB = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[108])))
	eo = m.Env.PyDict_SetItemString(m, am, cB+12085, en)
	a = m.M
	if eo < 0 {
		goto d
	}
Y:
	l = m.G1
	an = m.G11
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))) = l + 950712
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))) = l + 950684
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = l + 950672
	ep = Fn8980(m)
	a = m.M
	if ep < 0 {
		goto d
	}
	eq = Fn8981(m)
	a = m.M
	if eq < 0 {
		goto d
	}
	v = 1
	er = Fn8982(m)
	a = m.M
	if !(0 <= er) {
		b = v
		c = 1
		goto a
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[132])))
	cC = 0
	w = Fn8983(m, et, cC, cC)
	a = m.M
	if w == 0 {
		b = v
		c = 11
		goto a
	}
	ao = 0
	cD = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[109])))
	ev = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[132])))
	ew = m.Env.PyDict_SetItem(m, eu, ev, w)
	a = m.M
	if ao <= ew {
		goto Z
	}
	f = w
	g = ao
	h = 11
b:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto p
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		b = v
		c = h
		goto a
	}
	A = g
	B = h
e:
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		b = v
		c = B
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		b = v
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	b = v
	c = B
	goto a
Z:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	cG = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[134])))
	t = Fn8983(m, ey, d+48, 1)
	a = m.M
	if t == 0 {
		b = 1
		c = 13
		goto a
	}
	cH = 13
	ez = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[133])))
	x = Fn8984(m, t, cI)
	a = m.M
	if x == 0 {
		f = t
		g = ao
		h = cH
		goto b
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[109])))
	eC = m.Env.PyDict_SetItem(m, eB, cI, x)
	a = m.M
	if !(0 <= eC) {
		f = t
		g = x
		h = cH
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto r
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cK
	if cK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	e = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eD
	lg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = lm
	eE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = eF
	ln = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(d)+164)) = lt
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = eH
	lu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = lv
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = eI
	lw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = lz
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = fe
	y = Fn8985(m, d+48, 78)
	a = m.M
	if y == 0 {
		b = 1
		c = 15
		goto a
	}
	cN = 0
	cO = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[109])))
	fg = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[193])))
	fh = m.Env.PyDict_SetItem(m, ff, fg, y)
	a = m.M
	if !(cN <= fh) {
		f = y
		g = cN
		h = 15
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ap = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	fj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[135])))
	fk = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[118])))
	fl = m.Env.PyDict_SetItem(m, fi, fj, fk)
	a = m.M
	if !(0 <= fl) {
		b = 1
		c = 96
		goto a
	}
	aq = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[109])))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	fo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[119])))
	fp = m.Env.PyDict_SetItem(m, fm, fn, fo)
	a = m.M
	if !(0 <= fp) {
		b = 1
		c = 97
		goto a
	}
	ar = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[109])))
	fr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[194])))
	fs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[120])))
	ft = m.Env.PyDict_SetItem(m, fq, fr, fs)
	a = m.M
	if !(0 <= ft) {
		b = 1
		c = 98
		goto a
	}
	as = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[109])))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[137])))
	fw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[121])))
	fx = m.Env.PyDict_SetItem(m, fu, fv, fw)
	a = m.M
	if !(0 <= fx) {
		b = 1
		c = 99
		goto a
	}
	at = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[109])))
	fz = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[195])))
	fA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[196])))
	fB = m.Env.PyDict_SetItem(m, fy, fz, fA)
	a = m.M
	if !(0 <= fB) {
		b = 1
		c = 100
		goto a
	}
	au = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[109])))
	fD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[138])))
	fE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[197])))
	fF = m.Env.PyDict_SetItem(m, fC, fD, fE)
	a = m.M
	if !(0 <= fF) {
		b = 1
		c = 101
		goto a
	}
	av = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[109])))
	fH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[198])))
	fI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[199])))
	fJ = m.Env.PyDict_SetItem(m, fG, fH, fI)
	a = m.M
	if !(0 <= fJ) {
		b = 1
		c = 102
		goto a
	}
	aw = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[109])))
	fL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[139])))
	fM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[200])))
	fN = m.Env.PyDict_SetItem(m, fK, fL, fM)
	a = m.M
	if !(0 <= fN) {
		b = 1
		c = 103
		goto a
	}
	ax = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[109])))
	fP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[201])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[202])))
	fR = m.Env.PyDict_SetItem(m, fO, fP, fQ)
	a = m.M
	if !(0 <= fR) {
		b = 1
		c = 104
		goto a
	}
	ay = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[109])))
	fT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[140])))
	fU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[203])))
	fV = m.Env.PyDict_SetItem(m, fS, fT, fU)
	a = m.M
	if !(0 <= fV) {
		b = 1
		c = 105
		goto a
	}
	az = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[109])))
	fX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[204])))
	fY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[205])))
	fZ = m.Env.PyDict_SetItem(m, fW, fX, fY)
	a = m.M
	if !(0 <= fZ) {
		b = 1
		c = 106
		goto a
	}
	aA = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
	f1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[141])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[206])))
	f3 = m.Env.PyDict_SetItem(m, f0, f1, f2)
	a = m.M
	if !(0 <= f3) {
		b = 1
		c = 107
		goto a
	}
	aB = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[109])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[207])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[208])))
	f7 = m.Env.PyDict_SetItem(m, f4, f5, f6)
	a = m.M
	if !(0 <= f7) {
		b = 1
		c = 108
		goto a
	}
	aC = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[109])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[142])))
	ga = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[209])))
	gb = m.Env.PyDict_SetItem(m, f8, f9, ga)
	a = m.M
	if !(0 <= gb) {
		b = 1
		c = 109
		goto a
	}
	aD = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	gd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[210])))
	ge = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[211])))
	gf = m.Env.PyDict_SetItem(m, gc, gd, ge)
	a = m.M
	if !(0 <= gf) {
		b = 1
		c = 110
		goto a
	}
	aE = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[109])))
	gh = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[143])))
	gi = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[212])))
	gj = m.Env.PyDict_SetItem(m, gg, gh, gi)
	a = m.M
	if !(0 <= gj) {
		b = 1
		c = 111
		goto a
	}
	aF = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[109])))
	gl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[144])))
	gm = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[213])))
	gn = m.Env.PyDict_SetItem(m, gk, gl, gm)
	a = m.M
	if !(0 <= gn) {
		b = 1
		c = 112
		goto a
	}
	aG = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[109])))
	gq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[145])))
	gr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[214])))
	gs = m.Env.PyDict_SetItem(m, gp, gq, gr)
	a = m.M
	if !(0 <= gs) {
		b = 1
		c = 113
		goto a
	}
	aH = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[109])))
	gu = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[215])))
	gv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[216])))
	gw = m.Env.PyDict_SetItem(m, gt, gu, gv)
	a = m.M
	if !(0 <= gw) {
		b = 1
		c = 114
		goto a
	}
	aI = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[109])))
	gy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[146])))
	gz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[217])))
	gA = m.Env.PyDict_SetItem(m, gx, gy, gz)
	a = m.M
	if !(0 <= gA) {
		b = 1
		c = 115
		goto a
	}
	aJ = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[109])))
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[218])))
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[219])))
	gE = m.Env.PyDict_SetItem(m, gB, gC, gD)
	a = m.M
	if !(0 <= gE) {
		b = 1
		c = 116
		goto a
	}
	aK = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[109])))
	gG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[147])))
	gH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[220])))
	gI = m.Env.PyDict_SetItem(m, gF, gG, gH)
	a = m.M
	if !(0 <= gI) {
		b = 1
		c = 117
		goto a
	}
	aL = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[109])))
	gK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[221])))
	gL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[222])))
	gM = m.Env.PyDict_SetItem(m, gJ, gK, gL)
	a = m.M
	if !(0 <= gM) {
		b = 1
		c = 118
		goto a
	}
	aM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[109])))
	gO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[148])))
	gP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[223])))
	gQ = m.Env.PyDict_SetItem(m, gN, gO, gP)
	a = m.M
	if !(0 <= gQ) {
		b = 1
		c = 119
		goto a
	}
	aN = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[109])))
	gS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[224])))
	gT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[225])))
	gU = m.Env.PyDict_SetItem(m, gR, gS, gT)
	a = m.M
	if !(0 <= gU) {
		b = 1
		c = 120
		goto a
	}
	aO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[109])))
	gW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[149])))
	gX = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[226])))
	gY = m.Env.PyDict_SetItem(m, gV, gW, gX)
	a = m.M
	if !(0 <= gY) {
		b = 1
		c = 121
		goto a
	}
	aP = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[109])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[227])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[228])))
	g2 = m.Env.PyDict_SetItem(m, gZ, g0, g1)
	a = m.M
	if !(0 <= g2) {
		b = 1
		c = 122
		goto a
	}
	aQ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[109])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[150])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[229])))
	g6 = m.Env.PyDict_SetItem(m, g3, g4, g5)
	a = m.M
	if !(0 <= g6) {
		b = 1
		c = 123
		goto a
	}
	aR = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[109])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[230])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[231])))
	ha = m.Env.PyDict_SetItem(m, g7, g8, g9)
	a = m.M
	if !(0 <= ha) {
		b = 1
		c = 124
		goto a
	}
	aS = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[109])))
	hc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[151])))
	hd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[232])))
	he = m.Env.PyDict_SetItem(m, hb, hc, hd)
	a = m.M
	if !(0 <= he) {
		b = 1
		c = 125
		goto a
	}
	aT = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[109])))
	hg = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[233])))
	hh = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[234])))
	hi = m.Env.PyDict_SetItem(m, hf, hg, hh)
	a = m.M
	if !(0 <= hi) {
		b = 1
		c = 126
		goto a
	}
	aU = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[109])))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[152])))
	hl = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[235])))
	hm = m.Env.PyDict_SetItem(m, hj, hk, hl)
	a = m.M
	if !(0 <= hm) {
		b = 1
		c = 127
		goto a
	}
	aV = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[109])))
	ho = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[153])))
	hp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[236])))
	hq = m.Env.PyDict_SetItem(m, hn, ho, hp)
	a = m.M
	if !(0 <= hq) {
		b = 1
		c = 128
		goto a
	}
	aW = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[109])))
	hs = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[154])))
	ht = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[237])))
	hu = m.Env.PyDict_SetItem(m, hr, hs, ht)
	a = m.M
	if !(0 <= hu) {
		b = 1
		c = 129
		goto a
	}
	aX = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[109])))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[238])))
	hx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[239])))
	hy = m.Env.PyDict_SetItem(m, hv, hw, hx)
	a = m.M
	if !(0 <= hy) {
		b = 1
		c = 130
		goto a
	}
	aY = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[109])))
	hA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[155])))
	hB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[240])))
	hC = m.Env.PyDict_SetItem(m, hz, hA, hB)
	a = m.M
	if !(0 <= hC) {
		b = 1
		c = 131
		goto a
	}
	aZ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[109])))
	hE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[241])))
	hF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[242])))
	hG = m.Env.PyDict_SetItem(m, hD, hE, hF)
	a = m.M
	if !(0 <= hG) {
		b = 1
		c = 132
		goto a
	}
	a0 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[109])))
	hI = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[156])))
	hJ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[243])))
	hK = m.Env.PyDict_SetItem(m, hH, hI, hJ)
	a = m.M
	if !(0 <= hK) {
		b = 1
		c = 133
		goto a
	}
	a1 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[109])))
	hM = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[157])))
	hN = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[244])))
	hO = m.Env.PyDict_SetItem(m, hL, hM, hN)
	a = m.M
	if !(0 <= hO) {
		b = 1
		c = 134
		goto a
	}
	a2 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[109])))
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[245])))
	hR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[246])))
	hS = m.Env.PyDict_SetItem(m, hP, hQ, hR)
	a = m.M
	if !(0 <= hS) {
		b = 1
		c = 135
		goto a
	}
	a3 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[109])))
	hU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[158])))
	hV = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[247])))
	hW = m.Env.PyDict_SetItem(m, hT, hU, hV)
	a = m.M
	if !(0 <= hW) {
		b = 1
		c = 136
		goto a
	}
	a4 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[109])))
	hY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[248])))
	hZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[249])))
	h0 = m.Env.PyDict_SetItem(m, hX, hY, hZ)
	a = m.M
	if !(0 <= h0) {
		b = 1
		c = 137
		goto a
	}
	a5 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[109])))
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[159])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[250])))
	h4 = m.Env.PyDict_SetItem(m, h1, h2, h3)
	a = m.M
	if !(0 <= h4) {
		b = 1
		c = 138
		goto a
	}
	a6 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[109])))
	h6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[251])))
	h7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[252])))
	h8 = m.Env.PyDict_SetItem(m, h5, h6, h7)
	a = m.M
	if !(0 <= h8) {
		b = 1
		c = 139
		goto a
	}
	a7 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[109])))
	ia = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[160])))
	ib = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[253])))
	ic = m.Env.PyDict_SetItem(m, h9, ia, ib)
	a = m.M
	if !(0 <= ic) {
		b = 1
		c = 140
		goto a
	}
	a8 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[109])))
	ie = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[254])))
	ig = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[255])))
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if !(0 <= ih) {
		b = 1
		c = 141
		goto a
	}
	a9 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[109])))
	ij = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[161])))
	ik = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[256])))
	il = m.Env.PyDict_SetItem(m, ii, ij, ik)
	a = m.M
	if !(0 <= il) {
		b = 1
		c = 142
		goto a
	}
	ba = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[109])))
	in = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[162])))
	io = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[257])))
	ip = m.Env.PyDict_SetItem(m, im, in, io)
	a = m.M
	if !(0 <= ip) {
		b = 1
		c = 143
		goto a
	}
	bb = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[109])))
	ir = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[163])))
	is = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[258])))
	it = m.Env.PyDict_SetItem(m, iq, ir, is)
	a = m.M
	if !(0 <= it) {
		b = 1
		c = 144
		goto a
	}
	bc = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[109])))
	iv = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[164])))
	iw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[259])))
	ix = m.Env.PyDict_SetItem(m, iu, iv, iw)
	a = m.M
	if !(0 <= ix) {
		b = 1
		c = 145
		goto a
	}
	bd = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[109])))
	iz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[165])))
	iA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[260])))
	iB = m.Env.PyDict_SetItem(m, iy, iz, iA)
	a = m.M
	if !(0 <= iB) {
		b = 1
		c = 146
		goto a
	}
	be = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[109])))
	iD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[166])))
	iE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[261])))
	iF = m.Env.PyDict_SetItem(m, iC, iD, iE)
	a = m.M
	if !(0 <= iF) {
		b = 1
		c = 147
		goto a
	}
	bf = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[109])))
	iH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[167])))
	iI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[262])))
	iJ = m.Env.PyDict_SetItem(m, iG, iH, iI)
	a = m.M
	if !(0 <= iJ) {
		b = 1
		c = 148
		goto a
	}
	bg = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[109])))
	iL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[168])))
	iM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[263])))
	iN = m.Env.PyDict_SetItem(m, iK, iL, iM)
	a = m.M
	if !(0 <= iN) {
		b = 1
		c = 149
		goto a
	}
	bh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	iP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[169])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[264])))
	iR = m.Env.PyDict_SetItem(m, iO, iP, iQ)
	a = m.M
	if !(0 <= iR) {
		b = 1
		c = 150
		goto a
	}
	bi = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[109])))
	iT = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[170])))
	iU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[265])))
	iV = m.Env.PyDict_SetItem(m, iS, iT, iU)
	a = m.M
	if !(0 <= iV) {
		b = 1
		c = 151
		goto a
	}
	bj = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[109])))
	iX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[171])))
	iY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[266])))
	iZ = m.Env.PyDict_SetItem(m, iW, iX, iY)
	a = m.M
	if !(0 <= iZ) {
		b = 1
		c = 152
		goto a
	}
	bk = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[109])))
	i1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[172])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[267])))
	i3 = m.Env.PyDict_SetItem(m, i0, i1, i2)
	a = m.M
	if !(0 <= i3) {
		b = 1
		c = 153
		goto a
	}
	bl = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[109])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[173])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[268])))
	i7 = m.Env.PyDict_SetItem(m, i4, i5, i6)
	a = m.M
	if !(0 <= i7) {
		b = 1
		c = 154
		goto a
	}
	bm = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[109])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[174])))
	ja = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[269])))
	jb = m.Env.PyDict_SetItem(m, i8, i9, ja)
	a = m.M
	if !(0 <= jb) {
		b = 1
		c = 155
		goto a
	}
	bn = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[109])))
	jd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[175])))
	je = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[270])))
	jf = m.Env.PyDict_SetItem(m, jc, jd, je)
	a = m.M
	if !(0 <= jf) {
		b = 1
		c = 156
		goto a
	}
	bo = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[109])))
	jh = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[176])))
	ji = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[271])))
	jj = m.Env.PyDict_SetItem(m, jg, jh, ji)
	a = m.M
	if !(0 <= jj) {
		b = 1
		c = 157
		goto a
	}
	bp = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[109])))
	jl = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[177])))
	jm = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[272])))
	jn = m.Env.PyDict_SetItem(m, jk, jl, jm)
	a = m.M
	if !(0 <= jn) {
		b = 1
		c = 158
		goto a
	}
	bq = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[109])))
	jp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[178])))
	jq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[273])))
	jr = m.Env.PyDict_SetItem(m, jo, jp, jq)
	a = m.M
	if !(0 <= jr) {
		b = 1
		c = 166
		goto a
	}
	br = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[109])))
	jt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[179])))
	ju = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[274])))
	jv = m.Env.PyDict_SetItem(m, js, jt, ju)
	a = m.M
	if !(0 <= jv) {
		b = 1
		c = 167
		goto a
	}
	bs = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[109])))
	jx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[180])))
	jy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[275])))
	jz = m.Env.PyDict_SetItem(m, jw, jx, jy)
	a = m.M
	if !(0 <= jz) {
		b = 1
		c = 168
		goto a
	}
	bt = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[109])))
	jB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[181])))
	jC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[276])))
	jD = m.Env.PyDict_SetItem(m, jA, jB, jC)
	a = m.M
	if !(0 <= jD) {
		b = 1
		c = 169
		goto a
	}
	bu = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[109])))
	jF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[182])))
	jG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[277])))
	jH = m.Env.PyDict_SetItem(m, jE, jF, jG)
	a = m.M
	if !(0 <= jH) {
		b = 1
		c = 170
		goto a
	}
	bv = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[109])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[183])))
	jK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[278])))
	jL = m.Env.PyDict_SetItem(m, jI, jJ, jK)
	a = m.M
	if !(0 <= jL) {
		b = 1
		c = 171
		goto a
	}
	bw = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[109])))
	jN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[184])))
	jO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[279])))
	jP = m.Env.PyDict_SetItem(m, jM, jN, jO)
	a = m.M
	if !(0 <= jP) {
		b = 1
		c = 172
		goto a
	}
	bx = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[109])))
	jR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[185])))
	jS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[280])))
	jT = m.Env.PyDict_SetItem(m, jQ, jR, jS)
	a = m.M
	if !(0 <= jT) {
		b = 1
		c = 173
		goto a
	}
	by = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[109])))
	jV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[186])))
	jW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[281])))
	jX = m.Env.PyDict_SetItem(m, jU, jV, jW)
	a = m.M
	if !(0 <= jX) {
		b = 1
		c = 174
		goto a
	}
	bz = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[109])))
	jZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[187])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[282])))
	j1 = m.Env.PyDict_SetItem(m, jY, jZ, j0)
	a = m.M
	if !(0 <= j1) {
		b = 1
		c = 175
		goto a
	}
	bA = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[109])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[188])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[283])))
	j5 = m.Env.PyDict_SetItem(m, j2, j3, j4)
	a = m.M
	if !(0 <= j5) {
		b = 1
		c = 176
		goto a
	}
	bB = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[109])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[189])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[284])))
	j9 = m.Env.PyDict_SetItem(m, j6, j7, j8)
	a = m.M
	if !(0 <= j9) {
		b = 1
		c = 177
		goto a
	}
	bC = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[109])))
	kb = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[190])))
	kc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[285])))
	kd = m.Env.PyDict_SetItem(m, ka, kb, kc)
	a = m.M
	if !(0 <= kd) {
		b = 1
		c = 178
		goto a
	}
	bD = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[109])))
	kf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[191])))
	kg = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[286])))
	kh = m.Env.PyDict_SetItem(m, ke, kf, kg)
	a = m.M
	if !(0 <= kh) {
		b = 1
		c = 179
		goto a
	}
	bE = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[109])))
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[192])))
	kk = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[287])))
	kl = m.Env.PyDict_SetItem(m, ki, kj, kk)
	a = m.M
	if !(0 <= kl) {
		b = 1
		c = 180
		goto a
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		b = 1
		c = 183
		goto a
	}
	cR = 0
	S = 183
	cS = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[288])))
	kn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[242])))
	ko = m.Env.PyDict_SetItem(m, i, km, kn)
	a = m.M
	if ko < cR {
		f = i
		g = cR
		h = S
		goto b
	}
	cT = 0
	cU = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[289])))
	kq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[243])))
	kr = m.Env.PyDict_SetItem(m, i, kp, kq)
	a = m.M
	if kr < cT {
		f = i
		g = cT
		h = S
		goto b
	}
	cV = 0
	cW = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[290])))
	kt = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[246])))
	ku = m.Env.PyDict_SetItem(m, i, ks, kt)
	a = m.M
	if ku < cV {
		f = i
		g = cV
		h = S
		goto b
	}
	cX = 0
	cY = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[291])))
	kw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[252])))
	kx = m.Env.PyDict_SetItem(m, i, kv, kw)
	a = m.M
	if kx < cX {
		f = i
		g = cX
		h = S
		goto b
	}
	cZ = 0
	c0 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[109])))
	kz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[292])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, i)
	a = m.M
	if !(cZ <= kA) {
		f = i
		g = cZ
		h = 182
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		b = 1
		c = 190
		goto a
	}
	c3 = 0
	bF = 190
	c4 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[293])))
	kC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[294])))
	kD = m.Env.PyDict_SetItem(m, k, kB, kC)
	a = m.M
	if kD < c3 {
		f = k
		g = c3
		h = bF
		goto b
	}
	c5 = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[295])))
	kF = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[296])))
	kG = m.Env.PyDict_SetItem(m, k, kE, kF)
	a = m.M
	if !(0 <= kG) {
		f = k
		g = 0
		h = bF
		goto b
	}
	F = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[297])))
	kI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[298])))
	kJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[109])))
	kK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[299])))
	o = Fn8986(m, F+816576, kH, kI, kJ, kK)
	a = m.M
	if o == 0 {
		f = k
		g = 0
		h = bF
		goto b
	}
	kL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = k
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
	if G == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	c6 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[109])))
	kN = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[297])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, o)
	a = m.M
	if !(0 <= kO) {
		A = o
		B = 190
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 210
		goto a
	}
	c9 = 210
	da = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[295])))
	kQ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[300])))
	kR = m.Env.PyDict_SetItem(m, n, kP, kQ)
	a = m.M
	if kR < 0 {
		A = n
		B = c9
		goto e
	}
	H = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[301])))
	kT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[298])))
	kU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109])))
	kV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[302])))
	p = Fn8986(m, H+816592, kS, kT, kU, kV)
	a = m.M
	if p == 0 {
		A = n
		B = c9
		goto e
	}
	kW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = n
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	if I == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	db = 0
	dc = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[109])))
	kY = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[301])))
	kZ = m.Env.PyDict_SetItem(m, kX, kY, p)
	a = m.M
	if !(db <= kZ) {
		f = p
		g = db
		h = 210
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto d
	}
	df = 0
	dg = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[109])))
	k1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[303])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, z)
	a = m.M
	if !(df <= k2) {
		f = z
		g = df
		h = 1
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
B:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la != 0 {
		goto c
	}
	lb = m.G1
	lc = m.G3
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	m.Env.PyErr_SetString(m, ld, lb+12080)
	a = m.M
	goto c
D:
	dy = 0
	goto E
}
func Fn11916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f8, b, an, f9, aP, aQ, bp, aR, bq, aS, br, aT, bs, aU, bt, aV int32
	var bu, ga, gb, bv, gc, bw, gd, bx, N, by, ge, bz, gf, bA, O, gg int32
	var aW, gh, aX, gi, aY, gj, aZ, ao, bB, bC, ap, bD, a0, a1, a2, bE int32
	var a3, bF, a4, bG, a5, bH, gk, bI, gl, bJ, a6, gm, bK, gn, bL, ac int32
	var gp, bM, bN, gq, gr, gs, s, i, d, bO, h, c, aq, gt, bP, gu int32
	var bQ, gv, gw, bR, bS, gx, bT, gy, bU, gz, gA, bV, bW, gB, bX, gC int32
	var bY, gD, gE, bZ, a7, gF, b0, gG, b1, gH, gI, t, gJ, b2, gK, b3 int32
	var gL, gM, b4, b5, b6, b7, gN, b8, gO, b9, gP, gQ, u, gR, ca, gS int32
	var cb, gT, gU, cc, cd, ce, cf, gV, cg, gW, ch, gX, gY, v, gZ, ci int32
	var g0, cj, g1, g2, ck, cl, cm, cn, co, g3, a8, g4, ad, cp, cq, g5 int32
	var g6, g7, cr, l, g8, cs, g9, ct, ha, hb, P, hc, hd, a9, ba, cu int32
	var cv, cw, cx, Q, cy, cz, ae, E, cA, cB, cC, cD, cE, cF, he, cG int32
	var hf, cH, hg, hh, cI, cJ, cK, cL, hi, cM, hj, cN, hk, hl, hm, hn int32
	var cO, cP, cQ, cR, cS, ho, cT, hp, hq, cU, cV, cW, cX, cY, hr, cZ int32
	var hs, ht, c0, c1, hu, c2, hv, c3, hw, hx, hy, hz, c4, c5, hA, c6 int32
	var hB, c7, hC, hD, c8, bb, hE, c9, hF, da, hG, hH, w, hI, db, hJ int32
	var dc, hK, hL, dd, de, df, dg, bc, hM, hN, hO, hP, dh, hQ, di, hR int32
	var hS, x, hT, dj, hU, dk, hV, hW, dl, dm, dn, do, dp, hX, hY, y int32
	var hZ, h0, bd, be, dq, dr, ds, dt, af, bf, du, dv, h1, h2, F, dw int32
	var dx, h3, dy, h4, dz, h5, h6, dA, dB, dC, dD, h7, dE, h8, dF, h9 int32
	var ia, ib, ic, dG, dH, id, dI, ie, dJ, ig, ih, ii, ij, dK, dL, R int32
	var dM, bg, ik, il, n, dN, dO, dP, im, in, io, ip, dQ, dR, dS, dT int32
	var dU, bh, iq, ir, G, dV, dW, dX, is, dY, it, dZ, iu, iv, d0, d1 int32
	var d2, iw, d3, ix, d4, iy, iz, z, d5, iA, d6, iB, d7, iC, iD, d8 int32
	var d9, ea, iE, eb, iF, ec, iG, iH, A, ed, iI, ee, iJ, ef, iK, iL int32
	var eg, eh, ei, iM, ej, iN, ek, iO, iP, B, el, iQ, em, iR, en, iS int32
	var iT, eo, ep, eq, iU, er, iV, es, iW, iX, C, et, iY, eu, iZ, ev int32
	var i0, i1, ew, ex, ey, i2, ez, i3, eA, i4, i5, i6, i7, eB, eC, j int32
	var k, i8, i9, ja, ar, eD, eE, eF, jb, jc, jd, je, jf, jg, jh, bi int32
	var ji, jj, jk, eG, jl, eH, jm, jn, jo, jp, eI, eJ, jq, jr, js, jt int32
	var eK, eL, eM, eN, ju, eO, jv, eP, jw, jx, D, eQ, eR, jy, jz, S int32
	var eS, o, eT, eU, eV, eW, jA, jB, jC, jD, eX, eY, eZ, e0, jE, as int32
	var jF, e1, jG, jH, H, jI, jJ, T, e2, e3, jK, jL, at, e4, e5, jM int32
	var e6, jN, jO, I, jP, jQ, U, e7, e8, jR, jS, au, e9, fa, fb, fc int32
	var q, fd, bj, jT, jU, ag, fe, ff, fg, jV, fh, jW, fi, jX, jY, r int32
	var jZ, bk, j0, fj, j1, j2, j3, j4, V, fk, fl, j5, j6, ah, fm, fn int32
	var av, bl, fo, fp, W, fq, fr, fs, bm, bn, ft, fu, fv, aw, X, fw int32
	var fx, p, fy, J, K, L, fz, ai, aj, Y, ak, al, fA, fB, ax, ay int32
	var az, aA, fC, fD, e, f, g, fE, Z, aa, ab, fF, fG, fH, fI, aB int32
	var fJ, fK, aC, fL, fM, aD, fN, fO, aE, fP, fQ, aF, fR, fS, aG, fT int32
	var fU, aH, aI, j7, j8, j9, aJ, fV, fW, aK, fX, fY, aL, fZ, f0, aM int32
	var f1, f2, aN, f3, f4, aO, f5, f6, f7, am int32
	var bo, ka, kb, kc int64
	_, _, _ = gp, gs, j9
	f8 = m.G0
	b = f8 - 144
	m.G0 = b
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	an = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f9
	ka = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kc
	if l3 == 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto m
	}
	if aP == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 21920
	gp = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aB
	}
	bM = ac + 5130
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 4 {
		goto aD
	}
	bN = 6
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	gq = m.G12
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, ac+104287, b)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fX {
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fY
	if fY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	f7 = m.G1
	Fn11626(m, f7+79202, 978, f7+2932)
	a = m.M
	am = 0
i:
	m.G0 = b + 144
	return am
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ == 0 {
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fV {
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fW
	if fW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 21920
	j7 = m.G12
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, aI+104287, b+32)
	a = m.M
	goto m
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	gt = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[308])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gu)+76))
	if bQ == aq {
		goto aF
	}
	gv = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, h)
	a = m.M
	bR = gv
aG:
	bS = 0
	if bS <= bR {
		goto aH
	}
	p = 980
c:
	fy = 0
	e = fy
	f = fy
	g = p
a:
	fE = m.G1
	Fn11626(m, fE+79202, g, fE+2932)
	a = m.M
	Z = e
	aa = f
	ab = bS
K:
	if Z == 0 {
		goto s
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fF {
		goto s
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fG
	if fG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fH {
		goto t
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fI
	if fI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto u
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fJ {
		goto u
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fK
	if fK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto v
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fL {
		goto v
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fM
	if fM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto w
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fN {
		goto w
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fO
	if fO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto x
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fP {
		goto x
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ
	if fQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fR {
		goto y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fS
	if fS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG == 0 {
		am = ab
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fT {
		am = ab
		goto i
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fU
	if fU != 0 {
		am = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	am = ab
	goto i
D:
	aZ = 0
	switch l2 + -4 {
	case 0:
		a0 = aZ
		a1 = aZ
		goto L
	case 1:
		bC = aZ
		goto M
	case 2:
		goto aI
	default:
		goto aA
	}
E:
	ga = m.G1
	gb = Fn11780(m, l3, l1+l2<<2, b+64, b+96, l2, aP, ga+80351)
	a = m.M
	if gb < 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bv != 0 {
		N = bv
		goto aJ
	}
	gc = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < bw {
		goto aK
	}
	gd = m.G5
	*(*int32)(unsafe.Add(a, uint32(gd))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	N = bx
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		O = by
		goto aL
	}
	ge = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bz {
		goto aM
	}
	gf = m.G10
	*(*int32)(unsafe.Add(a, uint32(gf))) = bz + 1
aM:
	bA = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	O = bA
aL:
	if 3 < uint32(l2) {
		s = O
		i = N
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gg != 0 {
		goto aN
	}
	aH = l2
	goto j
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bu {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bu + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	goto E
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bt + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	goto F
H:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bs + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	goto G
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < br {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = br + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	goto H
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	goto I
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	goto J
aN:
	aW = l2 + 1
	if aW == 4 {
		s = O
		i = N
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b+96+aW<<2)))
	if gh == 0 {
		aH = aW
		goto j
	}
	aX = l2 + 2
	if aX == 4 {
		s = O
		i = N
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b+96+aX<<2)))
	if gi == 0 {
		aH = aX
		goto j
	}
	aY = l2 + 3
	if aY == 4 {
		s = O
		i = N
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b+96+aY<<2)))
	if gj == 0 {
		aH = aY
		goto j
	}
	s = O
	i = N
	goto d
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bF + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bH + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	if a1 != 0 {
		a6 = a1
		goto aY
	}
	gk = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < bI {
		goto aZ
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = bI + 1
aZ:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	a6 = bJ
aY:
	if a0 != 0 {
		s = a0
		i = a6
		goto d
	}
	gm = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < bK {
		goto a0
	}
	gn = m.G10
	*(*int32)(unsafe.Add(a, uint32(gn))) = bK + 1
a0:
	bL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	s = bL
	i = a6
	goto d
M:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	a0 = bC
	a1 = ap
	goto L
aI:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	bC = ao
	goto M
aB:
	bM = ac + 5883
	goto aC
aD:
	bN = 4
	goto aE
aF:
	gw = m.Env.PyObject_SetAttr(m, c, bP, h)
	a = m.M
	bR = gw
	goto aG
N:
	fC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fC {
		e = ax
		f = ay
		g = az
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fD
	if fD != 0 {
		e = ax
		f = ay
		g = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = ax
	f = ay
	g = az
	goto a
k:
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	if al == 0 {
		e = ai
		f = aj
		g = ak
		goto a
	}
	ax = ai
	ay = aj
	az = ak
	aA = al
	goto N
e:
	fz = 0
	ai = fz
	aj = fz
	Y = J
	ak = K
	al = L
	goto k
aH:
	gx = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[309])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(gy)+76))
	if bU == 0 {
		goto a3
	}
	gz = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, i)
	a = m.M
	bV = gz
a4:
	bW = 0
	if bW <= bV {
		goto a5
	}
	e = bW
	f = 0
	g = 981
	goto a
a3:
	gA = m.Env.PyObject_SetAttr(m, c, bT, i)
	a = m.M
	bV = gA
	goto a4
a5:
	gB = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[310])))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(gC)+76))
	if bY == 0 {
		goto a6
	}
	gD = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, c, bX, s)
	a = m.M
	bZ = gD
a7:
	a7 = 0
	if a7 <= bZ {
		goto a8
	}
	e = a7
	f = 0
	g = 982
	goto a
a6:
	gE = m.Env.PyObject_SetAttr(m, c, bX, s)
	a = m.M
	bZ = gE
	goto a7
a8:
	gF = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[311])))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if b1 == 0 {
		goto a9
	}
	gH = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	t = gH
ba:
	if t != 0 {
		goto bb
	}
	e = a7
	f = 0
	g = 984
	goto a
a9:
	gI = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	t = gI
	goto ba
bb:
	gJ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[312])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(gK)+76))
	if b3 == 0 {
		goto bc
	}
	gL = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, t)
	a = m.M
	b4 = gL
bd:
	b5 = 0
	if b5 <= b4 {
		goto be
	}
	J = t
	K = 984
	L = b5
	goto e
bc:
	gM = m.Env.PyObject_SetAttr(m, c, b2, t)
	a = m.M
	b4 = gM
	goto bd
be:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	gN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[313])))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if b9 == 0 {
		goto bf
	}
	gP = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, d, b8)
	a = m.M
	u = gP
bg:
	if u != 0 {
		goto bh
	}
	p = 985
	goto c
bf:
	gQ = m.Env.PyObject_GetAttr(m, d, b8)
	a = m.M
	u = gQ
	goto bg
bh:
	gR = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[314])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cb == 0 {
		goto bi
	}
	gT = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, u)
	a = m.M
	cc = gT
bj:
	cd = 0
	if cd <= cc {
		goto bk
	}
	J = u
	K = 985
	L = cd
	goto e
bi:
	gU = m.Env.PyObject_SetAttr(m, c, ca, u)
	a = m.M
	cc = gU
	goto bj
bk:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	gV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[315])))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if ch == 0 {
		goto bl
	}
	gX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, cg)
	a = m.M
	v = gX
bm:
	if v != 0 {
		goto bn
	}
	p = 986
	goto c
bl:
	gY = m.Env.PyObject_GetAttr(m, d, cg)
	a = m.M
	v = gY
	goto bm
bn:
	gZ = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[316])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if cj == 0 {
		goto bo
	}
	g1 = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, c, ci, v)
	a = m.M
	ck = g1
bp:
	cl = 0
	if cl <= ck {
		goto bq
	}
	J = v
	K = 986
	L = cl
	goto e
bo:
	g2 = m.Env.PyObject_SetAttr(m, c, ci, v)
	a = m.M
	ck = g2
	goto bp
bq:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	co = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[317])))
	a8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[318])))
	g4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, g3, a8, g4)
	a = m.M
	if ad == 0 {
		goto br
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		l = ad
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp + 1
	l = ad
S:
	g8 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[312])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if ct == 0 {
		goto bs
	}
	ha = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	P = ha
bt:
	if P != 0 {
		goto bu
	}
	aw = 988
	X = l
z:
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto T
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	e = 0
	f = 0
	g = aw
	goto a
A:
	p = 988
	goto c
br:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bv
	}
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, cq, g6)
	a = m.M
	if g7 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cr = Fn11645(m, a8)
	a = m.M
	if cr == 0 {
		goto A
	}
	l = cr
	goto S
bs:
	hb = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	P = hb
	goto bt
bu:
	hc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hd = m.G21
	if hc == hd {
		goto bw
	}
	Q = 0
	cy = b + 68
	cz = -2147483647
	ae = l
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	E = Fn11635(m, ae, cy, cz)
	a = m.M
	if Q == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto V
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	if E == 0 {
		goto A
	}
	he = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[319])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(hf)+76))
	if cH == 0 {
		goto by
	}
	hg = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, cG, E)
	a = m.M
	cI = hg
bz:
	cJ = 0
	if cJ <= cI {
		goto bA
	}
	J = E
	K = 988
	L = cJ
	goto e
bw:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cu + 1
bB:
	cv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cv {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cv + 1
bC:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	Q = ba
	cy = b + 64
	cz = 2
	ae = a9
	goto bx
by:
	hh = m.Env.PyObject_SetAttr(m, c, cG, E)
	a = m.M
	cI = hh
	goto bz
bA:
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto X
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	hi = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[320])))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hj)+76))
	if cN == 0 {
		goto bD
	}
	hk = m.G10
	hl = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, c, cM, hk)
	a = m.M
	cO = hl
bE:
	cP = 0
	if cP <= cO {
		goto bF
	}
	e = cP
	f = 0
	g = 990
	goto a
bD:
	hm = m.G10
	hn = m.Env.PyObject_SetAttr(m, c, cM, hm)
	a = m.M
	cO = hn
	goto bE
bF:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[321])))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[322])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ho)+76))
	if cT == 0 {
		goto bG
	}
	hp = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, cR)
	a = m.M
	cU = hp
bH:
	cV = 0
	if cV <= cU {
		goto bI
	}
	e = cV
	f = 0
	g = 991
	goto a
bG:
	hq = m.Env.PyObject_SetAttr(m, c, cS, cR)
	a = m.M
	cU = hq
	goto bH
bI:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[323])))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[324])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if cZ == 0 {
		goto bJ
	}
	hs = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, c, cY, cX)
	a = m.M
	c0 = hs
bK:
	c1 = 0
	if c1 <= c0 {
		goto bL
	}
	e = c1
	f = 0
	g = 992
	goto a
bJ:
	ht = m.Env.PyObject_SetAttr(m, c, cY, cX)
	a = m.M
	c0 = ht
	goto bK
bL:
	hu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[325])))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if c3 == 0 {
		goto bM
	}
	hw = m.G5
	hx = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, hw)
	a = m.M
	c4 = hx
bN:
	c5 = 0
	if c5 <= c4 {
		goto bO
	}
	e = c5
	f = 0
	g = 994
	goto a
bM:
	hy = m.G5
	hz = m.Env.PyObject_SetAttr(m, c, c2, hy)
	a = m.M
	c4 = hz
	goto bN
bO:
	hA = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[326])))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hB)+76))
	if c7 == 0 {
		goto bP
	}
	hC = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c, c6, bO)
	a = m.M
	c8 = hC
bQ:
	bb = 0
	if bb <= c8 {
		goto bR
	}
	e = bb
	f = 0
	g = 996
	goto a
bP:
	hD = m.Env.PyObject_SetAttr(m, c, c6, bO)
	a = m.M
	c8 = hD
	goto bQ
bR:
	hE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[327])))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if da == 0 {
		goto bS
	}
	hG = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c9)
	a = m.M
	w = hG
bT:
	if w != 0 {
		goto bU
	}
	e = bb
	f = 0
	g = 997
	goto a
bS:
	hH = m.Env.PyObject_GetAttr(m, d, c9)
	a = m.M
	w = hH
	goto bT
bU:
	hI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[328])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+76))
	if dc == 0 {
		goto bV
	}
	hK = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, c, db, w)
	a = m.M
	dd = hK
bW:
	de = 0
	if de <= dd {
		goto bX
	}
	J = w
	K = 997
	L = de
	goto e
bV:
	hL = m.Env.PyObject_SetAttr(m, c, db, w)
	a = m.M
	dd = hL
	goto bW
bX:
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		goto Y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dg
	if dg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	bc = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[329])))
	hO = m.Env.PyObject_HasAttrWithError(m, d, hN)
	a = m.M
	switch hO + 1 {
	case 0:
		e = bc
		f = bc
		g = 999
		goto a
	case 1:
		goto bY
	default:
	}
	hP = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[329])))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if di == 0 {
		goto bZ
	}
	hR = m.T0[di].(func(*base.Module, int32, int32) int32)(m, d, dh)
	a = m.M
	x = hR
b0:
	if x != 0 {
		goto b1
	}
	e = bc
	f = 0
	g = 1000
	goto a
l:
	id = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[330])))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ie)+76))
	if dJ == 0 {
		goto b2
	}
	ig = m.G10
	ih = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, c, dI, ig)
	a = m.M
	dK = ih
b3:
	dL = 0
	if dL <= dK {
		goto b4
	}
	e = dL
	f = 0
	g = 1005
	goto a
bY:
	h7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[331])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(h8)+76))
	if dF == 0 {
		goto b5
	}
	h9 = m.G5
	ia = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, h9)
	a = m.M
	dG = ia
b6:
	dH = 0
	if dH <= dG {
		goto l
	}
	e = dH
	f = 0
	g = 1003
	goto a
bZ:
	hS = m.Env.PyObject_GetAttr(m, d, dh)
	a = m.M
	x = hS
	goto b0
b1:
	hT = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[331])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hU)+76))
	if dk == 0 {
		goto b7
	}
	hV = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, x)
	a = m.M
	dl = hV
b8:
	dm = 0
	if dm <= dl {
		goto b9
	}
	J = x
	K = 1000
	L = dm
	goto e
b7:
	hW = m.Env.PyObject_SetAttr(m, c, dj, x)
	a = m.M
	dl = hW
	goto b8
b9:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto Z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	dp = 1001
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[332])))
	y = Fn11624(m, hY)
	a = m.M
	if y == 0 {
		p = dp
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h0 = m.G21
	if hZ == h0 {
		goto ca
	}
	af = y
	bf = 0
	du = b + 68
	dv = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	F = Fn11635(m, af, du, dv)
	a = m.M
	Fn11604(m, bf)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	if F == 0 {
		p = dp
		goto c
	}
	h3 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[333])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(h4)+76))
	if dz == 0 {
		goto cc
	}
	h5 = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, F)
	a = m.M
	dA = h5
cd:
	dB = 0
	if dB <= dA {
		goto ce
	}
	J = F
	K = 1001
	L = dB
	goto e
ca:
	bd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	be = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dq {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dq + 1
cf:
	dr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dr {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dr + 1
cg:
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	af = bd
	bf = be
	du = b + 64
	dv = 2
	goto cb
cc:
	h6 = m.Env.PyObject_SetAttr(m, c, dy, F)
	a = m.M
	dA = h6
	goto cd
ce:
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dC {
		goto l
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dD
	if dD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto l
b5:
	ib = m.G5
	ic = m.Env.PyObject_SetAttr(m, c, dE, ib)
	a = m.M
	dG = ic
	goto b6
b2:
	ii = m.G10
	ij = m.Env.PyObject_SetAttr(m, c, dI, ii)
	a = m.M
	dK = ij
	goto b3
b4:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, R, b+140, b+136, b+132)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dM + 1
ch:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = m.Env.PyObject_VectorcallMethod(m, il, b+64, int32(-2147483647), bg)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	dP = 1007
	if n == 0 {
		j = bg
		k = dP
		goto b
	}
	im = m.G9
	if n == im {
		goto ad
	}
	in = m.G10
	if n == in {
		goto ad
	}
	io = m.G5
	if n != io {
		goto ci
	}
ad:
	ip = m.G9
	dR = base.B2i32(n == ip)
cj:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto ae
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	if dR == 0 {
		goto af
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dU + 1
ck:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	G = m.Env.PyObject_VectorcallMethod(m, ir, b+64, int32(-2147483647), bh)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	dX = 1008
	if G == 0 {
		j = bh
		k = dX
		goto b
	}
	is = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[336])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(it)+76))
	if dZ == 0 {
		goto cl
	}
	iu = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, G)
	a = m.M
	d0 = iu
cm:
	if 0 <= d0 {
		goto cn
	}
	j = G
	k = dX
b:
	Fn11604(m, j)
	a = m.M
	i8 = m.G4
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = Fn11625(m, R, i9)
	a = m.M
	if ja == 0 {
		goto co
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)+88))
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = eD
	if ar == eD {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11628(m, R, jb, jc, jd)
	a = m.M
cp:
	jk = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[337])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jl)+76))
	if eH == 0 {
		goto cq
	}
	jm = m.G5
	jn = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, jm)
	a = m.M
	eI = jn
cr:
	eJ = 0
	if eJ <= eI {
		goto cs
	}
	e = eJ
	f = 0
	g = 1017
	goto a
af:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn11604(m, jh)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	ji = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11604(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	jj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11604(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	goto cp
ci:
	dQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dQ {
		dR = dQ
		goto cj
	}
	j = n
	k = dP
	goto b
cl:
	iv = m.Env.PyObject_SetAttr(m, c, dY, G)
	a = m.M
	d0 = iv
	goto cm
cn:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		goto ah
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	iw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[313])))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if d4 == 0 {
		goto ct
	}
	iy = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, d, d3)
	a = m.M
	z = iy
cu:
	d5 = 1009
	if z != 0 {
		goto cv
	}
	j = 0
	k = d5
	goto b
ct:
	iz = m.Env.PyObject_GetAttr(m, d, d3)
	a = m.M
	z = iz
	goto cu
cv:
	iA = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[338])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if d7 == 0 {
		goto cw
	}
	iC = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, c, d6, z)
	a = m.M
	d8 = iC
cx:
	if d8 < 0 {
		j = z
		k = d5
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d9 {
		goto ai
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	if ea != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	iE = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[315])))
	iF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if ec == 0 {
		goto cy
	}
	iG = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, d, eb)
	a = m.M
	A = iG
cz:
	ed = 1010
	if A != 0 {
		goto cA
	}
	j = 0
	k = ed
	goto b
cw:
	iD = m.Env.PyObject_SetAttr(m, c, d6, z)
	a = m.M
	d8 = iD
	goto cx
cy:
	iH = m.Env.PyObject_GetAttr(m, d, eb)
	a = m.M
	A = iH
	goto cz
cA:
	iI = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[339])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if ef == 0 {
		goto cB
	}
	iK = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, A)
	a = m.M
	eg = iK
cC:
	if eg < 0 {
		j = A
		k = ed
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aj
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	iM = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[333])))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if ek == 0 {
		goto cD
	}
	iO = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, c, ej)
	a = m.M
	B = iO
cE:
	el = 1011
	if B != 0 {
		goto cF
	}
	j = 0
	k = el
	goto b
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ee, A)
	a = m.M
	eg = iL
	goto cC
cD:
	iP = m.Env.PyObject_GetAttr(m, c, ej)
	a = m.M
	B = iP
	goto cE
cF:
	iQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[340])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if en == 0 {
		goto cG
	}
	iS = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, c, em, B)
	a = m.M
	eo = iS
cH:
	if eo < 0 {
		j = B
		k = el
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto ak
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	iU = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[331])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if es == 0 {
		goto cI
	}
	iW = m.T0[es].(func(*base.Module, int32, int32) int32)(m, c, er)
	a = m.M
	C = iW
cJ:
	et = 1012
	if C != 0 {
		goto cK
	}
	j = 0
	k = et
	goto b
cG:
	iT = m.Env.PyObject_SetAttr(m, c, em, B)
	a = m.M
	eo = iT
	goto cH
cI:
	iX = m.Env.PyObject_GetAttr(m, c, er)
	a = m.M
	C = iX
	goto cJ
cK:
	iY = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[341])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+76))
	if ev == 0 {
		goto cL
	}
	i0 = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, c, eu, C)
	a = m.M
	ew = i0
cM:
	if ew < 0 {
		j = C
		k = et
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ex {
		goto al
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ey
	if ey != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	i2 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[330])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(i3)+76))
	if eA == 0 {
		goto cN
	}
	i4 = m.G9
	i5 = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, c, ez, i4)
	a = m.M
	eB = i5
cO:
	eC = 0
	if eC <= eB {
		goto af
	}
	j = eC
	k = 1013
	goto b
cL:
	i1 = m.Env.PyObject_SetAttr(m, c, eu, C)
	a = m.M
	ew = i1
	goto cM
cN:
	i6 = m.G9
	i7 = m.Env.PyObject_SetAttr(m, c, ez, i6)
	a = m.M
	eB = i7
	goto cO
co:
	je = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11628(m, R, je, jf, jg)
	a = m.M
	p = k
	goto c
cq:
	jo = m.G5
	jp = m.Env.PyObject_SetAttr(m, c, eG, jo)
	a = m.M
	eI = jp
	goto cr
cs:
	jq = m.G9
	if i == jq {
		goto am
	}
	jr = m.G10
	if i == jr {
		goto am
	}
	js = m.G5
	if i != js {
		goto cP
	}
am:
	jt = m.G9
	eM = base.B2i32(i == jt)
cQ:
	if eM != 0 {
		goto cR
	}
	eN = 0
	bm = eN
	bn = eN
cS:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		Z = bm
		aa = bn
		ab = ft
		goto K
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	Z = bm
	aa = bn
	ab = fv
	goto K
cP:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if eK <= eL {
		eM = eL
		goto cQ
	}
	e = eK
	f = 0
	g = 1018
	goto a
cR:
	ju = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[342])))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if eP == 0 {
		goto cT
	}
	jw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, d, eO)
	a = m.M
	D = jw
cU:
	if D != 0 {
		goto cV
	}
	p = 1019
	goto c
cT:
	jx = m.Env.PyObject_GetAttr(m, d, eO)
	a = m.M
	D = jx
	goto cU
cV:
	eQ = 1019
	eR = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[343])))
	S = Fn11624(m, jz)
	a = m.M
	if S == 0 {
		eS = 0
		ai = eS
		aj = eR
		Y = D
		ak = eQ
		al = eS
		goto k
	}
	o = Fn11870(m, D, S)
	a = m.M
	if o == 0 {
		ai = 0
		aj = eR
		Y = D
		ak = eQ
		al = S
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eT {
		goto an
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eU
	if eU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	eV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eV {
		goto ao
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eW
	if eW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	jA = m.G9
	if o == jA {
		goto ap
	}
	jB = m.G10
	if o == jB {
		goto ap
	}
	jC = m.G5
	if o != jC {
		goto cW
	}
ap:
	jD = m.G9
	eY = base.B2i32(o == jD)
cX:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto aq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	jE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eY == 0 {
		goto cY
	}
	jF = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[344])))
	if as == 0 {
		goto cZ
	}
	jG = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, e1)
	a = m.M
	H = jG
c0:
	if H != 0 {
		goto c1
	}
	p = 1021
	goto c
cW:
	eX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= eX {
		eY = eX
		goto cX
	}
	aw = 1019
	X = o
	goto z
ar:
	fs = 0
	ax = fs
	ay = fs
	az = fq
	aA = fr
	goto N
f:
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
c2:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483647), bj)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto as
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	if ff != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if ag != 0 {
		goto c3
	}
	e = q
	f = bj
	g = 1025
	goto a
at:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	q = fb
	goto f
cY:
	jM = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[329])))
	if as == 0 {
		goto c4
	}
	jN = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, e6)
	a = m.M
	I = jN
c5:
	if I != 0 {
		goto c6
	}
	p = 1024
	goto c
cZ:
	jH = m.Env.PyObject_GetAttr(m, d, e1)
	a = m.M
	H = jH
	goto c0
c1:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[346])))
	T = Fn11864(m, H, jJ, 8, 0)
	a = m.M
	if T == 0 {
		aw = 1021
		X = H
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e2 {
		goto au
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e3
	if e3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[347])))
	at = Fn11865(m, T, jL, 255)
	a = m.M
	if at == 0 {
		fq = 1021
		fr = T
		goto ar
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e4 {
		q = at
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e5
	if e5 == 0 {
		fb = at
		fc = T
		goto at
	}
	q = at
	goto f
c4:
	jO = m.Env.PyObject_GetAttr(m, d, e6)
	a = m.M
	I = jO
	goto c5
c6:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[348])))
	U = Fn11864(m, I, jQ, 24, 0)
	a = m.M
	if U == 0 {
		aw = 1024
		X = I
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto av
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[347])))
	au = Fn11865(m, U, jS, 255)
	a = m.M
	if au == 0 {
		fq = 1024
		fr = U
		goto ar
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		q = au
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		q = au
		goto f
	}
	fb = au
	fc = U
	goto at
c3:
	fg = Fn11835(m, ag, q)
	a = m.M
	if 0 <= fg {
		goto c7
	}
	W = 1026
g:
	e = q
	f = ag
	g = W
	goto a
c7:
	if fg == 0 {
		bm = q
		bn = ag
		goto cS
	}
	jV = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[349])))
	jW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if fi == 0 {
		goto c8
	}
	jX = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, d, fh)
	a = m.M
	r = jX
c9:
	if r != 0 {
		goto da
	}
	W = 1027
	goto g
c8:
	jY = m.Env.PyObject_GetAttr(m, d, fh)
	a = m.M
	r = jY
	goto c9
da:
	jZ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[350])))
	j0 = m.G5
	if bk == j0 {
		goto db
	}
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	j2 = m.G27
	if fj == j2 {
		goto aw
	}
	if j1&268435456 == 0 {
		goto aw
	}
db:
	j3 = m.Env.PyNumber_Remainder(m, bk, r)
	a = m.M
	V = j3
dc:
	if V != 0 {
		goto dd
	}
	ai = q
	aj = ag
	Y = r
	ak = 1027
	al = 0
	goto k
aw:
	j4 = m.Env.PyUnicode_Format(m, bk, r)
	a = m.M
	V = j4
	goto dc
dd:
	fk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fk {
		goto ax
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fl
	if fl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	j5 = m.G6
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	ah = Fn11635(m, j6, b+68, -2147483647)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fm {
		goto ay
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fn
	if fn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	av = 1027
	if ah == 0 {
		W = av
		goto g
	}
	bl = 0
	Fn11676(m, ah, bl, bl, bl)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fo {
		W = av
		goto g
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fp
	if fp != 0 {
		W = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	W = av
	goto g
}
func Fn11986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, gb, b, bd, be, bf, b0, bg, b1, bh, b2, bi, b3, bj, b4, gc int32
	var gd, b5, ge, b6, gf, b7, aA, b8, gg, b9, gh, ca, aB, cb, gi, cc int32
	var gj, cd, aC, gk, bk, gl, bl, aD, ce, cf, aE, cg, ch, ci, aF, cj int32
	var bm, bn, bo, bp, ck, bq, cl, gm, cm, gn, cn, br, gp, co, gq, cp int32
	var bs, gr, cq, gs, cr, ae, gt, cs, ct, gu, gv, gw, G, af, H, cu int32
	var d, o, gx, cv, gy, cw, gz, gA, j, gB, gC, gD, gE, cx, cy, cz int32
	var cA, cB, bt, gF, gG, aG, gH, gI, ag, T, cC, cD, gJ, cE, gK, cF int32
	var gL, gM, k, gN, gO, gP, gQ, cG, cH, cI, cJ, cK, bu, gR, gS, aH int32
	var gT, gU, ah, U, cL, cM, cN, gV, bv, gW, ai, cO, cP, gX, gY, gZ int32
	var cQ, bw, I, g0, cR, g1, cS, g2, g3, p, V, cT, cU, g4, cV, g5 int32
	var cW, g6, g7, J, g8, g9, aI, bx, cX, cY, cZ, c0, c1, aj, q, c2 int32
	var ha, B, c3, c, c4, c5, c6, c7, c8, c9, da, db, ak, dc, al, hb int32
	var hc, r, dd, de, hd, he, hf, hg, df, am, dg, dh, e, f, di, dj int32
	var dk, dl, dm, dn, do, hh, dp, hi, hj, dq, dr, ds, dt, du, hk, dv int32
	var hl, hm, dw, dx, dy, hn, ho, dz, aJ, dA, dB, dC, dD, hp, hq, dE int32
	var hr, dF, hs, ht, dG, dH, hu, dI, hv, dJ, hw, hx, C, hy, dK, hz int32
	var dL, hA, hB, dM, dN, dO, hC, hD, dP, hE, dQ, hF, hG, dR, dS, hH int32
	var dT, hI, dU, hJ, hK, D, hL, dV, hM, dW, hN, hO, dX, dY, dZ, by int32
	var hP, d0, aK, bz, hQ, hR, hS, d1, d2, hT, hU, g, bA, d3, hV, d4 int32
	var d5, K, hW, d6, d7, d8, h, d9, hX, ea, eb, L, ec, ed, ee, aL int32
	var hY, N, ef, hZ, aM, aN, eg, eh, ei, ej, an, ek, el, W, em, O int32
	var en, eo, ep, eq, er, es, et, aO, eu, ev, h0, h1, bB, l, ew, ex int32
	var h2, h3, i, bC, h4, h5, y, h6, h7, aP, bD, ey, ez, eA, eB, ao int32
	var bE, eC, eD, eE, X, eF, eG, eH, eI, eJ, aQ, aR, h8, h9, E, eK int32
	var ia, eL, ib, eM, ic, id, s, eN, eO, ie, ig, aS, aT, eP, eQ, eR int32
	var eS, ap, bF, eT, eU, ih, ii, aq, eV, eW, eX, ij, ik, bG, bH, bI int32
	var eY, bJ, bK, Y, ar, z, eZ, e0, e1, e2, il, im, in, io, e3, e4 int32
	var aU, ip, iq, ir, is, it, as, e5, e6, iu, iv, bL, e7, e8, iw, aV int32
	var aW, ix, iy, iz, e9, fa, bM, fb, fc, F, P, iA, iB, fd, fe, bN int32
	var bO, bP, at, A, ff, fg, fh, fi, iC, iD, iE, iF, iG, bQ, fj, fk int32
	var iH, bR, iI, iJ, iK, bS, iL, iM, iN, iO, bT, iP, iQ, iR, iS, au int32
	var fl, fm, fn, fo, iT, iU, bU, fp, fq, iV, iW, n, t, u, fr, fs int32
	var bV, iX, iY, iZ, aX, aY, ft, fu, fv, v, w, x, Z, aa, ab, ac int32
	var aZ, fw, fx, fy, fz, fA, fB, bW, bX, bY, fC, a0, fD, fE, a1, fF int32
	var fG, fH, bZ, av, aw, ax, ay, fI, fJ, Q, R, S, fK, fL, fM, fN int32
	var a2, fO, fP, a3, fQ, fR, a4, fS, fT, a5, fU, fV, a6, fW, fX, fY int32
	var a7, i0, i1, i2, a8, fZ, f0, a9, f1, f2, ba, f3, f4, bb, f5, f6 int32
	var bc, f7, f8, f9, az int32
	var ga, i3, i4, i5 int64
	_, _, _ = gt, gw, i2
	ad = 0
	gb = m.G0
	b = gb - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ga
	bd = m.G1
	i3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i5
	if l3 == ad {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto k
	}
	if be == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 21920
	gt = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	cs = ae + 5130
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aQ
	}
	ct = 5
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gu = m.G12
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, ae+104287, b)
	a = m.M
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f1 {
		goto l
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f2
	if f2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto m
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f3 {
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f4
	if f4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f5 {
		goto n
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f6
	if f6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f7 {
		goto o
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f8
	if f8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	f9 = m.G1
	Fn11626(m, f9+51194, 2000, f9+2932)
	a = m.M
	az = 0
h:
	m.G0 = b + 160
	return az
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fZ {
		goto g
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f0
	if f0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 21920
	i0 = m.G12
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, a7+104287, b+32)
	a = m.M
	goto k
e:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	gx = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[354])))
	gy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cw == o {
		goto aS
	}
	gz = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, d, cv)
	a = m.M
	j = gz
aT:
	if j != 0 {
		goto aU
	}
	e = 0
	f = 2004
a:
	di = 0
	Z = di
	aa = e
	ab = di
	ac = f
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		goto p
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fw {
		goto p
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fx
	if fx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
p:
	bW = Z
	bX = aa
	bY = ab
	fC = ac
aV:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	fH = m.G1
	Fn11626(m, fH+51194, fC, fH+2932)
	a = m.M
	bZ = 0
	if bW == bZ {
		Q = bZ
		R = bX
		S = bY
		goto s
	}
	av = bZ
	aw = bW
	ax = bX
	ay = bY
M:
	fI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fI {
		Q = av
		R = ax
		S = ay
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fJ
	if fJ != 0 {
		Q = av
		R = ax
		S = ay
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Q = av
	R = ax
	S = ay
s:
	if S == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if R == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fQ {
		goto w
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fR
	if fR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto x
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fS {
		goto x
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fT
	if fT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto y
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto y
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fV
	if fV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		az = Q
		goto h
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fW {
		az = Q
		goto h
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fX
	if fX != 0 {
		az = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	az = Q
	goto h
F:
	bl = 0
	switch l2 + -2 {
	case 0:
		bm = ad
		bn = bl
		bo = bl
		goto N
	case 1:
		ch = ad
		ci = bl
		goto O
	case 2:
		cf = ad
		goto P
	case 3:
		goto aW
	default:
		goto aN
	}
G:
	gc = m.G1
	gd = Fn11780(m, l3, l1+l2<<2, b+64, b+96, l2, be, gc+51423)
	a = m.M
	if gd < 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b5 != 0 {
		aA = b5
		goto aX
	}
	ge = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < b6 {
		goto aY
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = b6 + 1
aY:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	aA = b7
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 != 0 {
		aB = b8
		goto aZ
	}
	gg = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b9 {
		goto a0
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = b9 + 1
a0:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	aB = ca
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb != 0 {
		aC = cb
		goto a1
	}
	gi = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < cc {
		goto a2
	}
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(gj))) = cc + 1
a2:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	aC = cd
a1:
	if 1 < uint32(l2) {
		G = aC
		af = aA
		H = aB
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gk == 0 {
		fY = l2
		goto L
	}
	bk = l2 + 1
	if bk == 2 {
		G = aC
		af = aA
		H = aB
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b+96+bk<<2)))
	if gl == 0 {
		fY = bk
		goto L
	}
	G = aC
	af = aA
	H = aB
	goto e
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b4 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	goto G
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b3 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b2 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	goto I
K:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b1 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	goto J
aM:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b0 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	goto K
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bn != 0 {
		br = bn
		goto ba
	}
	gm = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < cm {
		goto bb
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = cm + 1
bb:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	br = cn
ba:
	if bo != 0 {
		bs = bo
		goto bc
	}
	gp = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < co {
		goto bd
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = co + 1
bd:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	bs = cp
bc:
	if bm != 0 {
		G = bm
		af = br
		H = bs
		goto e
	}
	gr = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < cq {
		goto be
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = cq + 1
be:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	G = cr
	af = br
	H = bs
	goto e
O:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	bm = ch
	bn = aF
	bo = ci
	goto N
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	ch = cf
	ci = aE
	goto O
aW:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ce {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ce + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cf = aD
	goto P
aO:
	cs = ae + 5883
	goto aP
aQ:
	ct = 2
	goto aR
aS:
	gA = m.Env.PyObject_GetAttr(m, d, cv)
	a = m.M
	j = gA
	goto aT
Q:
	fB = 0
	bW = fz
	bX = fB
	bY = fB
	fC = fA
	goto aV
R:
	fz = 0
	fA = fy
	goto Q
b:
	Z = v
	aa = w
	ab = 0
	ac = x
	goto f
z:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		av = ft
		aw = c
		ax = aX
		ay = aY
		goto M
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	av = fv
	aw = c
	ax = aX
	ay = aY
	goto M
S:
	v = t
	w = 0
	x = u
	goto b
bi:
	Fn11604(m, bN)
	a = m.M
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	Fn11604(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	Fn11604(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	iX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11628(m, aO, iX, iY, iZ)
	a = m.M
	aX = F
	aY = O
	goto z
c:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto S
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = t
	w = 0
	x = u
	goto b
T:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if dj == 0 {
		goto bj
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[323])))
	do = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[313])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dp == 0 {
		goto bk
	}
	hi = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, c, do, dn)
	a = m.M
	dq = hi
bl:
	dr = 0
	if dr <= dq {
		goto bm
	}
	v = c
	w = dr
	x = 2016
	goto b
aU:
	gB = m.G9
	if j == gB {
		goto V
	}
	gC = m.G10
	if j == gC {
		goto V
	}
	gD = m.G5
	if j != gD {
		goto bn
	}
V:
	gE = m.G9
	cz = base.B2i32(j == gE)
bo:
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	if cz != 0 {
		goto bp
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gG
	aG = 2005
	gH = m.G22
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	ag = Fn11635(m, gI, b+68, -2147483647)
	a = m.M
	if ag == bt {
		e = bt
		f = aG
		goto a
	}
	T = 0
	Fn11676(m, ag, T, T, T)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		e = T
		f = aG
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		e = T
		f = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	e = T
	f = aG
	goto a
bn:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cx <= cy {
		cz = cy
		goto bo
	}
	n = j
	t = cx
	u = 2004
	goto c
bp:
	gJ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[355])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if cF == 0 {
		goto bq
	}
	gL = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, d, cE)
	a = m.M
	k = gL
br:
	if k != 0 {
		goto bs
	}
	e = 0
	f = 2007
	goto a
bq:
	gM = m.Env.PyObject_GetAttr(m, d, cE)
	a = m.M
	k = gM
	goto br
bs:
	gN = m.G9
	if k == gN {
		goto X
	}
	gO = m.G10
	if k == gO {
		goto X
	}
	gP = m.G5
	if k != gP {
		goto bt
	}
X:
	gQ = m.G9
	cI = base.B2i32(k == gQ)
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cJ {
		goto Y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	if cI == 0 {
		goto bv
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	aH = 2008
	gT = m.G22
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	ah = Fn11635(m, gU, b+68, -2147483647)
	a = m.M
	if ah == bu {
		e = bu
		f = aH
		goto a
	}
	U = 0
	Fn11676(m, ah, U, U, U)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		e = U
		f = aH
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		e = U
		f = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = U
	f = aH
	goto a
bt:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cG <= cH {
		cI = cH
		goto bu
	}
	n = k
	t = cG
	u = 2007
	goto c
bv:
	cN = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[317])))
	bv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[356])))
	gW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bv, gW)
	a = m.M
	if ai == 0 {
		goto bw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	I = ai
by:
	g0 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[357])))
	g1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cS == 0 {
		goto bz
	}
	g2 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, I, cR)
	a = m.M
	p = g2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	V = 2012
	if p != 0 {
		goto bB
	}
	e = 0
	f = V
	goto a
bw:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto Z
	}
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cP, gY)
	a = m.M
	if gZ != 0 {
		goto bC
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cQ
	fz = cQ
	fA = 2012
	goto Q
Z:
	bw = Fn11645(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	if bw != 0 {
		I = bw
		goto by
	}
	fy = 2012
	goto R
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bz:
	g3 = m.Env.PyObject_GetAttr(m, I, cR)
	a = m.M
	p = g3
	goto bA
bB:
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	g4 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[358])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cW == 0 {
		goto bD
	}
	g6 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	J = g6
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	if J != 0 {
		goto bF
	}
	fy = 2013
	goto R
bD:
	g7 = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	J = g7
	goto bE
bF:
	g8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g9 = m.G21
	if g8 == g9 {
		goto bG
	}
	c1 = b + 64 | 4
	aj = p
	q = 0
	c2 = -2147483646
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ha = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	if B == 0 {
		goto bI
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c3 + 1
bJ:
	c = m.Env.PyObject_Vectorcall(m, aj, c1, c2, B)
	a = m.M
	if q == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	if c == ak {
		Z = ak
		aa = ak
		ab = ak
		ac = V
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bK:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, hc, b+64, int32(-2147483647), al)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if r != 0 {
		goto bL
	}
	v = c
	w = al
	x = 2015
	goto b
bG:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cX + 1
bM:
	cY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cY {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cY + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	c1 = b + 64
	aj = aI
	q = bx
	c2 = 3
	goto bH
bI:
	am = 0
	if q == am {
		e = am
		f = V
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		e = am
		f = V
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		e = am
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = am
	f = V
	goto a
bL:
	hd = m.G9
	if r == hd {
		goto ag
	}
	he = m.G10
	if r == he {
		goto ag
	}
	hf = m.G5
	if r != hf {
		goto bO
	}
ag:
	hg = m.G9
	dj = base.B2i32(r == hg)
	goto T
bO:
	df = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= df {
		dj = df
		goto T
	}
	n = r
	t = c
	u = 2015
	goto c
bj:
	hp = m.G5
	if H == hp {
		goto bP
	}
	hq = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[311])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if dF == 0 {
		goto bQ
	}
	hs = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, H)
	a = m.M
	dG = hs
bR:
	dH = 0
	if dH <= dG {
		goto i
	}
	Z = c
	aa = 0
	ab = dH
	ac = 2021
	goto f
bk:
	hj = m.Env.PyObject_SetAttr(m, c, do, dn)
	a = m.M
	dq = hj
	goto bl
bm:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[323])))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[329])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hk)+76))
	if dv == 0 {
		goto bS
	}
	hl = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, c, du, dt)
	a = m.M
	dw = hl
bT:
	dx = 0
	if dx <= dw {
		goto bU
	}
	v = c
	w = dx
	x = 2017
	goto b
bS:
	hm = m.Env.PyObject_SetAttr(m, c, du, dt)
	a = m.M
	dw = hm
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dy + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dz = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, ho, b+64, int32(-2147483646), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aJ == 0 {
		v = c
		w = dz
		x = 2018
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	aX = 0
	aY = 0
	goto z
i:
	hC = m.G5
	if G == hC {
		goto bW
	}
	hD = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[364])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dQ == 0 {
		goto bX
	}
	hF = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, G)
	a = m.M
	dR = hF
bY:
	dS = 0
	if dS <= dR {
		goto j
	}
	v = c
	w = dS
	x = 2026
	goto b
bP:
	hu = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[365])))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dJ == 0 {
		goto bZ
	}
	hw = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	C = hw
b0:
	if C != 0 {
		goto b1
	}
	v = c
	w = al
	x = 2023
	goto b
bQ:
	ht = m.Env.PyObject_SetAttr(m, c, dE, H)
	a = m.M
	dG = ht
	goto bR
bZ:
	hx = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	C = hx
	goto b0
b1:
	hy = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[311])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if dL == 0 {
		goto b2
	}
	hA = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, c, dK, C)
	a = m.M
	dM = hA
b3:
	if 0 <= dM {
		goto b4
	}
	n = C
	t = c
	u = 2023
	goto c
b2:
	hB = m.Env.PyObject_SetAttr(m, c, dK, C)
	a = m.M
	dM = hB
	goto b3
b4:
	dN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dN {
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dO
	if dO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	by = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hP
	d0 = b + 68
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[367])))
	bz = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[368])))
	if bz != hQ {
		goto b5
	}
	d1 = 24
b6:
	d2 = *(*int32)(unsafe.Add(a, uint32(aK+d1)))
	if d2 == 0 {
		goto aj
	}
	hT = m.T0[d2].(func(*base.Module, int32, int32, int32, int32) int32)(m, aK, d0, -2147483646, 0)
	a = m.M
	g = hT
b7:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	d3 = 2030
	if g == bA {
		v = c
		w = bA
		x = d3
		goto b
	}
	hV = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[369])))
	K = m.Env.X_PyType_Lookup(m, d4, d5)
	a = m.M
	if K == 0 {
		goto b8
	}
	hW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hW)+136))
	if d6 != 0 {
		goto b9
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		h = K
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d7 + 1
	h = K
ak:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	hX = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[370])))
	L = m.Env.X_PyType_Lookup(m, ea, eb)
	a = m.M
	if L == d9 {
		goto ca
	}
	ec = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+136))
	if ed != 0 {
		goto cb
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ee + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	N = L
	ef = ec
cd:
	hZ = m.G21
	if ef == hZ {
		goto ce
	}
	an = N
	ek = b + 68
	el = -2147483648
	W = 0
cf:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	O = Fn11635(m, an, ek, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if W == em {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < en {
		goto B
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eo
	if eo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ep {
		goto al
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eq
	if eq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = er
	if O == er {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < es {
		goto am
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = et
	if et != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, aO, b+144, b+140, b+136)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ev = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bB = 0
	l = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483645), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		goto an
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	if ex != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if l != 0 {
		goto ch
	}
	F = bB
	P = 0
d:
	Fn11604(m, P)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn11604(m, iA)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn11604(m, iB)
	a = m.M
	fd = 2030
	fe = m.G1
	Fn11626(m, fe+51194, fd, fe+2932)
	a = m.M
	Fn11627(m, aO, b+156, b+152, b+148)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	at = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if at == 0 {
		goto D
	}
	A = Fn11677(m, h, at, 0)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	fh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ap:
	if A == 0 {
		goto D
	}
	iC = m.G9
	if A == iC {
		goto aq
	}
	iD = m.G10
	if A == iD {
		goto aq
	}
	iE = m.G5
	if A != iE {
		goto ci
	}
aq:
	iF = m.G9
	bQ = base.B2i32(A == iF)
cj:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	if bQ < 0 {
		goto D
	}
	if bQ != 0 {
		goto bi
	}
	iH = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11667(m, iH, bN, bO, bP)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
D:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11628(m, aO, iI, iJ, iK)
	a = m.M
	Z = c
	aa = F
	ab = O
	ac = fd
	goto f
bW:
	hH = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[373])))
	hI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dU == 0 {
		goto ck
	}
	hJ = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	D = hJ
cl:
	if D != 0 {
		goto cm
	}
	v = c
	w = al
	x = 2028
	goto b
bX:
	hG = m.Env.PyObject_SetAttr(m, c, dP, G)
	a = m.M
	dR = hG
	goto bY
ck:
	hK = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	D = hK
	goto cl
cm:
	hL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[364])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hM)+76))
	if dW == 0 {
		goto cn
	}
	hN = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, c, dV, D)
	a = m.M
	dX = hN
co:
	if 0 <= dX {
		goto cp
	}
	n = D
	t = c
	u = 2028
	goto c
cn:
	hO = m.Env.PyObject_SetAttr(m, c, dV, D)
	a = m.M
	dX = hO
	goto co
cp:
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto j
aj:
	hU = m.Env.PyObject_VectorcallDict(m, aK, d0, int32(-2147483646), int32(0))
	a = m.M
	g = hU
	goto b7
b5:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+85)))
	if hR&8 == 0 {
		goto aj
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	d1 = hS
	goto b6
as:
	n = g
	t = c
	u = 2030
	goto c
b8:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, d5)
	a = m.M
	goto as
b9:
	d8 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, K, g, d4)
	a = m.M
	if d8 == 0 {
		goto as
	}
	h = d8
	goto ak
C:
	bU = 2030
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fp {
		n = g
		t = c
		u = bU
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fq
	if fq != 0 {
		n = g
		t = c
		u = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = g
	t = c
	u = bU
	goto c
ca:
	iT = m.G4
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetObject(m, iU, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto C
cb:
	aL = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, L, g, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	if aL == 0 {
		goto C
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	N = aL
	ef = hY
	goto cd
ce:
	aM = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg + 1
cq:
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eh + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	an = aN
	ek = b + 64
	el = 1
	W = aM
	goto cf
au:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11604(m, iO)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	iP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn11604(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11604(m, iQ)
	a = m.M
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[374])))
	au = Fn11677(m, h, iS, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto av
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if au != 0 {
		goto cs
	}
	Z = c
	aa = X
	ab = O
	ac = d3
	goto f
ct:
	Fn11604(m, bJ)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bS
	Fn11604(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	Fn11604(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	iL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11628(m, aQ, iL, iM, iN)
	a = m.M
	goto au
ch:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[369])))
	i = Fn11823(m, l, h3)
	a = m.M
	if i == 0 {
		F = bB
		P = l
		goto d
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[370])))
	y = Fn11823(m, l, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	if y == bC {
		goto aw
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h7 = m.G21
	if h6 == h7 {
		goto cu
	}
	ao = y
	bE = bC
	eC = b + 68
	eD = -2147483648
cv:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	X = Fn11635(m, ao, eC, eD)
	a = m.M
	Fn11604(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto ax
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ax:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	if X == eH {
		goto aw
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eI {
		goto ay
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eJ
	if eJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	aQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, aQ, b+132, b+128, b+124)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[375])))
	E = Fn11624(m, h9)
	a = m.M
	if E != 0 {
		goto cw
	}
	eK = 0
	bG = eK
	bH = eK
	bI = aR
az:
	Fn11604(m, bH)
	a = m.M
	Fn11604(m, bG)
	a = m.M
	Fn11604(m, bI)
	a = m.M
	eY = m.G1
	Fn11626(m, eY+51194, 2031, eY+2932)
	a = m.M
	Fn11627(m, aQ, b+148, b+152, b+156)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	Y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	ar = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if ar == 0 {
		aW = Y
		goto E
	}
	z = Fn11677(m, i, ar, 0)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eZ {
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
	if e0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e1 {
		goto aB
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2
	if e2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if z == 0 {
		aW = Y
		goto E
	}
	il = m.G9
	if z == il {
		goto aC
	}
	im = m.G10
	if z == im {
		goto aC
	}
	in = m.G5
	if z != in {
		goto cx
	}
aC:
	io = m.G9
	bL = base.B2i32(z == io)
cy:
	e7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e7 {
		goto aD
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	if bL < 0 {
		aW = Y
		goto E
	}
	if bL != 0 {
		goto ct
	}
	iw = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11667(m, iw, bJ, bK, Y)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = aV
E:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11628(m, aQ, ix, iy, iz)
	a = m.M
	F = X
	P = aW
	goto d
aw:
	bM = 0
	fb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fb {
		F = bM
		P = l
		goto d
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fc
	if fc != 0 {
		F = bM
		P = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	F = bM
	P = l
	goto d
cu:
	aP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ey {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ey + 1
cz:
	ez = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ez {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	eA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	ao = aP
	bE = bD
	eC = b + 64
	eD = 1
	goto cv
cB:
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto aF
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fa
	if fa != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto au
cx:
	iv = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bL = iv
	goto cy
cC:
	e3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	ip = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11604(m, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	iq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11604(m, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aU
	ir = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, ir)
	a = m.M
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[374])))
	as = Fn11677(m, i, it, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	e5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e5 {
		goto aH
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e6
	if e6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	if as != 0 {
		goto cB
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	F = X
	P = iu
	goto d
cw:
	ia = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[376])))
	ib = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if eM == 0 {
		goto cD
	}
	ic = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, E, eL)
	a = m.M
	s = ic
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	if s != 0 {
		goto cF
	}
	bG = 0
	bH = E
	bI = aR
	goto az
cD:
	id = m.Env.PyObject_GetAttr(m, E, eL)
	a = m.M
	s = id
	goto cE
cF:
	eN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	ie = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ig = m.G21
	if ie == ig {
		goto cG
	}
	ap = s
	bF = 0
	eT = -2147483645
	eU = b + 64 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ii
	aq = Fn11635(m, ap, eU, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	Fn11604(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eV {
		goto aJ
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eW
	if eW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aJ:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eX
	if aq != 0 {
		goto cC
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bG = ik
	bH = eX
	bI = ij
	goto az
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eP {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eP + 1
cI:
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	eR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eR {
		goto aK
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eS
	if eS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	ap = aT
	bF = aS
	eT = 4
	eU = b + 64
	goto cH
ci:
	iG = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bQ = iG
	goto cj
cs:
	fn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aX = X
	aY = O
	goto z
}
func Fn11987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, gG, b, bj, bk, bl, b7, bm, b8, bn, b9, bo, ca, bp, cb, gH int32
	var gI, cc, gJ, cd, gK, ce, al, cf, gL, cg, gM, ch, am, gN, bq, gO int32
	var br, gP, aG, ci, cj, aH, ck, bs, bt, bu, cl, bv, cm, bw, cn, gQ int32
	var co, gR, cp, bx, gS, cq, gT, cr, an, gU, cs, ct, gV, gW, gX, x int32
	var y, U, d, h, cu, by, cv, bz, gY, gZ, cw, g0, g1, cx, ao, cy int32
	var cz, cA, cB, cC, e, cD, g2, bA, g3, ap, cE, cF, g4, g5, g6, aI int32
	var bB, bC, aq, cG, cH, cI, cJ, cK, cL, g7, bD, g8, ar, cM, cN, g9 int32
	var ha, hb, cO, bE, z, hc, hd, aJ, bF, cP, cQ, cR, cS, as, V, cT int32
	var cU, p, cV, cW, cX, cY, bG, cZ, c0, he, hf, bH, c1, bI, c2, c3 int32
	var c4, at, au, c5, c, hg, c6, hh, c7, hi, hj, l, c8, hk, hl, hm int32
	var hn, c9, da, db, dc, dd, bJ, ho, hp, hq, hr, W, aK, X, de, df int32
	var hs, dg, ht, dh, hu, hv, n, hw, hx, hy, hz, di, dj, dk, dl, dm int32
	var bK, dn, hA, hB, hC, hD, Y, aL, Z, do, dp, hE, hF, dq, hG, dr int32
	var hH, hI, ds, dt, hJ, hK, du, hL, dv, hM, hN, dw, dx, dy, B, hO int32
	var dz, hP, dA, hQ, hR, dB, dC, dD, dE, hS, dF, hT, dG, hU, hV, q int32
	var hW, dH, dI, C, hX, dJ, dK, hY, hZ, dL, f, dM, h0, dN, dO, D int32
	var dP, dQ, dR, aM, h1, E, dS, h2, aN, aO, dT, dU, dV, dW, av, aa int32
	var dX, dY, dZ, aP, d0, d1, d2, d3, d4, d5, d6, d7, d8, aQ, h3, bL int32
	var F, h4, d9, bM, ea, bN, eb, h5, G, i, j, ec, ed, h6, A, ee int32
	var h7, h8, u, ef, eg, eh, ei, bO, h9, ej, ek, H, ia, el, em, ib int32
	var ic, en, id, ie, bP, bQ, eo, ep, r, s, k, ig, eq, er, I, es int32
	var et, eu, aR, ih, J, ev, ii, aS, bR, ew, ex, ey, ez, aw, ab, eA int32
	var eB, eC, g, eD, eE, eF, eG, eH, eI, eJ, aT, ij, bS, K, ik, eK int32
	var bT, eL, bU, eM, il, aU, aV, aW, eN, im, in, aX, eO, eP, eQ, eR int32
	var eS, bV, io, ip, aY, eT, eU, eV, eW, eX, bW, bX, bY, ax, v, eY int32
	var eZ, e0, e1, iq, ir, is, it, iu, bZ, e2, e3, iv, b0, iw, ix, b1 int32
	var e4, e5, L, ac, N, aZ, e6, e7, e8, a0, e9, fa, fb, fc, fd, a1 int32
	var fe, ff, fg, w, ad, ae, af, iy, fh, iz, iA, iB, fi, iC, iD, iE int32
	var iF, o, fj, fk, fl, fm, iG, iH, iI, iJ, iK, b2, fn, fo, iL, a2 int32
	var a3, fp, a4, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, a5, fF, fG, fH, fI, fJ, fK, fL, b3, fM, fN, fO, fP, fQ int32
	var fR, iM, fS, iN, fT, iO, iP, iQ, fU, iR, iS, iT, iU, ag, fV, fW int32
	var fX, fY, fZ, f0, O, f1, f2, f3, f4, f5, P, ah, b4, b5, ay, az int32
	var aA, aB, aC, a6, f6, f7, Q, R, S, t, T, a7, f8, f9, ga, gb int32
	var gc, ai, aj, ak, aD, gd, ge, gf, gg, gh, gi, a8, gj, gk, a9, gl int32
	var gm, ba, gn, gp, bb, gq, gr, bc, gs, gt, b6, bd, iV, iW, iX, be int32
	var gu, gv, bf, gw, gx, bg, gy, gz, bh, gA, gB, bi, gC, gD, gE, aE int32
	var gF, iY, iZ, i0 int64
	_, _, _ = gU, gX, iX
	aF = 0
	gG = m.G0
	b = gG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gF
	bj = m.G1
	iY = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i0
	if l3 == aF {
		goto ab
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto l
	}
	if bk == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 22036
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 21920
	gU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a3
	}
	cs = an + 5130
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 3 {
		goto a5
	}
	ct = 5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gV = m.G12
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, an+104287, b)
	a = m.M
g:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf == 0 {
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gw {
		goto m
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gx
	if gx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto n
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gy {
		goto n
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gz
	if gz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto o
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gA {
		goto o
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gB
	if gB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		goto p
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gC {
		goto p
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gD
	if gD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
p:
	gE = m.G1
	Fn11626(m, gE+22020, 2033, gE+2932)
	a = m.M
	aE = 0
h:
	m.G0 = b + 128
	return aE
l:
	be = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if be == 0 {
		goto g
	}
	gu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gu {
		goto g
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gv
	if gv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 22036
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 21920
	iV = m.G12
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, bd+104287, b+32)
	a = m.M
	goto l
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		bz = by
		goto a7
	}
	cv = by + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	bz = cv
a7:
	gY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+87)))
	if gZ&16 != 0 {
		goto a8
	}
	e = h
r:
	cD = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[317])))
	bA = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[356])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bA, g3)
	a = m.M
	if ap == 0 {
		goto a9
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	aq = ap
bb:
	cG = m.Env.PyObject_IsInstance(m, U, aq)
	a = m.M
	if cG != -1 {
		goto bc
	}
	at = 0
	au = 2042
i:
	c5 = 0
	ay = e
	az = c5
	aA = c5
	aB = at
	aC = au
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		goto s
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f6 {
		goto s
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f7
	if f7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	Q = az
	R = aA
	S = ay
	t = aB
	T = aC
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto t
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f8 {
		goto t
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f9
	if f9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	if t == 0 {
		goto u
	}
	ga = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ga {
		goto u
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gb
	if gb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	gc = m.G1
	Fn11626(m, gc+22020, T, gc+2932)
	a = m.M
	ai = 0
	aj = Q
	ak = R
	aD = S
ah:
	if aj == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if ak == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	gh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gh {
		goto ai
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gi
	if gi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto x
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gj {
		goto x
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gk
	if gk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gl {
		goto y
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gm
	if gm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gn {
		goto z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gp
	if gp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto A
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gq {
		goto A
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gr
	if gr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		aE = ai
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gs {
		aE = ai
		goto h
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gt
	if gt != 0 {
		aE = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aE = ai
	goto h
ab:
	switch l2 + -3 {
	case 0:
		bs = aF
		bt = 0
		goto aj
	case 1:
		cj = aF
		goto ak
	case 2:
		goto bd
	default:
		goto a2
	}
ac:
	gH = m.G1
	gI = Fn11780(m, l3, l1+l2<<2, b+64, b+96, l2, bk, gH+22036)
	a = m.M
	if gI < 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cc != 0 {
		al = cc
		goto be
	}
	gJ = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cd {
		goto bf
	}
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(gK))) = cd + 1
bf:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	al = ce
be:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cf != 0 {
		am = cf
		goto bg
	}
	gL = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cg {
		goto bh
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cg + 1
bh:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	am = ch
bg:
	if 2 < uint32(l2) {
		x = am
		y = al
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gN != 0 {
		goto bi
	}
	b6 = l2
	goto q
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	goto ac
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ca + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	goto ad
af:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b9 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	goto ae
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b8 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b8 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	goto af
a1:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b7 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b7 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	goto ag
bi:
	bq = l2 + 1
	if bq == 3 {
		x = am
		y = al
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b+96+bq<<2)))
	if gO == 0 {
		b6 = bq
		goto q
	}
	br = l2 + 2
	if br == 3 {
		x = am
		y = al
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b+96+br<<2)))
	if gP == 0 {
		b6 = br
		goto q
	}
	x = am
	y = al
	goto c
aj:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cl + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cm + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cn {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cn + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bt != 0 {
		bx = bt
		goto br
	}
	gQ = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < co {
		goto bs
	}
	gR = m.G5
	*(*int32)(unsafe.Add(a, uint32(gR))) = co + 1
bs:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	bx = cp
br:
	if bs != 0 {
		x = bs
		y = bx
		goto c
	}
	gS = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < cq {
		goto bt
	}
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(gT))) = cq + 1
bt:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	x = cr
	y = bx
	goto c
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ck {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ck + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	bs = cj
	bt = aH
	goto aj
bd:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ci {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ci + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	cj = aG
	goto ak
a3:
	cs = an + 5883
	goto a4
a5:
	ct = 3
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	if 1073741823 < bz {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
bw:
	cw = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cx = 0
	ao = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ao == 0 {
		cA = 0
		ay = h
		az = cA
		aA = cA
		aB = cx
		aC = 2041
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		e = ao
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		e = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = ao
	goto r
a9:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto am
	}
	g4 = m.G16
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, cF, g5)
	a = m.M
	if g6 != 0 {
		goto bx
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	Q = aI
	R = aI
	S = e
	t = aI
	T = 2042
	goto d
am:
	bB = Fn11645(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if bB != 0 {
		aq = bB
		goto bb
	}
	bC = 0
	Q = bC
	R = bC
	S = e
	t = bC
	T = 2042
	goto d
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
B:
	hg = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[354])))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if c7 == 0 {
		goto by
	}
	hi = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, d, c6)
	a = m.M
	l = hi
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	c8 = 0
	if l != 0 {
		goto bA
	}
	Q = c
	R = 0
	S = e
	t = c8
	T = 2047
	goto d
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto an
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
an:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	if cG == cJ {
		goto bB
	}
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cK {
		c = U
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cK + 1
	c = U
	goto B
bB:
	cL = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[317])))
	bD = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[356])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bD, g8)
	a = m.M
	if ar == 0 {
		goto bC
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	z = ar
bE:
	hc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hd = m.G21
	if hc == hd {
		goto bF
	}
	as = z
	V = 0
	cT = b + 68
	cU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	p = Fn11635(m, as, cT, cU)
	a = m.M
	if V == 0 {
		goto C
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto C
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	cZ = 2045
	if p == bG {
		at = bG
		au = cZ
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c0 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bH = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c1 < 1073741824 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
D:
	if bH != 0 {
		c = bH
		goto B
	}
	at = 0
	au = cZ
	goto i
bC:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto ap
	}
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, cN, ha)
	a = m.M
	if hb != 0 {
		goto bJ
	}
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	at = cO
	au = 2045
	goto i
ap:
	bE = Fn11645(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	if bE != 0 {
		z = bE
		goto bE
	}
	at = 0
	au = 2045
	goto i
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bF:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cP {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cP + 1
bK:
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cQ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cQ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto aq
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	as = aJ
	V = bF
	cT = b + 64
	cU = 2
	goto bG
bI:
	bI = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c3 = bI
bN:
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto D
bM:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto D
	}
	c3 = c2
	goto bN
by:
	hj = m.Env.PyObject_GetAttr(m, d, c6)
	a = m.M
	l = hj
	goto bz
bA:
	hk = m.G9
	if l == hk {
		goto ar
	}
	hl = m.G10
	if l == hl {
		goto ar
	}
	hm = m.G5
	if l != hm {
		goto bO
	}
ar:
	hn = m.G9
	db = base.B2i32(l == hn)
bP:
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto as
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dd
	if dd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if db != 0 {
		goto bQ
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hp
	hq = m.G22
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	W = Fn11635(m, hr, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	aK = 2048
	if W == bJ {
		b4 = bJ
		b5 = aK
		goto at
	}
	X = 0
	Fn11676(m, W, X, X, X)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		P = X
		ah = aK
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		P = X
		ah = aK
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	P = X
	ah = aK
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	b4 = P
	b5 = ah
at:
	Q = c
	R = 0
	S = e
	t = b4
	T = b5
	goto d
au:
	f5 = 0
	Q = c
	R = f5
	S = e
	t = f5
	T = f4
	goto d
e:
	f1 = m.G5
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < f2 {
		ai = f1
		aj = c
		ak = O
		aD = e
		goto ah
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = f2 + 1
	ai = f3
	aj = c
	ak = O
	aD = e
	goto ah
av:
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	O = fZ
	goto e
k:
	if i == 0 {
		goto E
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto E
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if G == 0 {
		goto F
	}
	fO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fO {
		goto F
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fP
	if fP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	iM = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[374])))
	iN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(iN)+64))
	if fT != 0 {
		goto bR
	}
	iO = m.Env.PyObject_Call(m, f, fS, int32(0))
	a = m.M
	ag = iO
aw:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		goto ax
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if ag != 0 {
		goto bS
	}
	ay = e
	az = c
	aA = g
	aB = 0
	aC = 2062
	goto j
bT:
	Fn11604(m, bW)
	a = m.M
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	Fn11604(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b3
	Fn11604(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	Fn11628(m, aT, aV, aU, aW)
	a = m.M
	goto k
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aZ == 0 {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e6 {
		goto I
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7
	if e7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e8
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a0 == e8 {
		goto J
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto J
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
J:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fb
	if ac == fb {
		goto K
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto K
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a1 == 0 {
		goto L
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fe {
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ff
	if ff != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	fg = m.G1
	Fn11626(m, fg+22020, 2063, fg+2932)
	a = m.M
	Fn11627(m, aQ, b+116, b+124, b+120)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if af == 0 {
		a3 = w
		goto M
	}
	iy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iy)+64))
	if fh != 0 {
		goto bU
	}
	iz = m.Env.PyObject_Call(m, f, af, int32(0))
	a = m.M
	o = iz
ay:
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fj {
		goto az
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fk
	if fk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	fl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aA:
	if o == 0 {
		a3 = w
		goto M
	}
	iG = m.G9
	if o == iG {
		goto aB
	}
	iH = m.G10
	if o == iH {
		goto aB
	}
	iI = m.G5
	if o != iI {
		goto bV
	}
aB:
	iJ = m.G9
	b2 = base.B2i32(o == iJ)
bW:
	fn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	if b2 < 0 {
		a3 = w
		goto M
	}
	if b2 != 0 {
		goto bX
	}
	iL = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11667(m, iL, w, ad, ae)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = a2
M:
	fp = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = G
	if a4 == 0 {
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fq {
		goto N
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fr
	if fr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fs {
		goto O
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	fu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fu {
		goto P
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fv
	if fv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	ay = e
	az = c
	aA = N
	aB = a3
	aC = 2062
	goto j
b:
	ac = L
	N = 0
	goto H
Q:
	ig = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[370])))
	I = m.Env.X_PyType_Lookup(m, eq, er)
	a = m.M
	if I == 0 {
		goto bY
	}
	es = *(*int32)(unsafe.Add(a, uint32(I)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+136))
	if et != 0 {
		goto bZ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eu {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eu + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = I
	ev = es
b1:
	ii = m.G21
	if ev == ii {
		goto b2
	}
	aw = J
	ab = 0
	eA = b + 68
	eB = -2147483648
b3:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	g = Fn11635(m, aw, eA, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if ab == eC {
		goto R
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto R
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		goto aD
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eG
	if eG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eH
	if g == eH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		goto aE
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	bS = ij
b4:
	K = *(*int32)(unsafe.Add(a, uint32(bS)))
	if K == 0 {
		goto b5
	}
	ik = m.G5
	if K != ik {
		goto b6
	}
b5:
	eK = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if eK != 0 {
		bS = eK
		goto b4
	}
	bT = 0
	aU = bT
	aV = bT
	aW = bT
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eN {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eN + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aX = m.Env.PyObject_VectorcallMethod(m, in, b+64, int32(-2147483646), int32(0))
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eQ
	if aX == eQ {
		goto b9
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aG:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	Fn11604(m, aV)
	a = m.M
	Fn11604(m, aU)
	a = m.M
	Fn11604(m, aW)
	a = m.M
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[374])))
	aY = Fn11677(m, k, ip, bV)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eT {
		goto aH
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eU
	if eU != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	if aY == 0 {
		ac = bV
		N = g
		goto H
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eV {
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eW
	if eW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto k
a:
	ay = e
	az = c
	aA = 0
	aB = r
	aC = s
	goto j
bO:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if c9 <= da {
		db = da
		goto bP
	}
	r = c9
	s = 2047
	goto a
bQ:
	hs = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[355])))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dh == 0 {
		goto ca
	}
	hu = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, d, dg)
	a = m.M
	n = hu
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto cc
	}
	Q = c
	R = 0
	S = e
	t = c8
	T = 2050
	goto d
ca:
	hv = m.Env.PyObject_GetAttr(m, d, dg)
	a = m.M
	n = hv
	goto cb
cc:
	hw = m.G9
	if n == hw {
		goto aI
	}
	hx = m.G10
	if n == hx {
		goto aI
	}
	hy = m.G5
	if n != hy {
		goto cd
	}
aI:
	hz = m.G9
	dk = base.B2i32(n == hz)
ce:
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto aJ
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aJ:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	if dk == bK {
		goto cf
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dn
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hB
	hC = m.G22
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	Y = Fn11635(m, hD, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	aL = 2051
	if Y == dn {
		b4 = bK
		b5 = aL
		goto at
	}
	Z = 0
	Fn11676(m, Y, Z, Z, Z)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < do {
		P = Z
		ah = aL
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dp
	if dp != 0 {
		P = Z
		ah = aL
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = Z
	ah = aL
	goto f
cd:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if di <= dj {
		dk = dj
		goto ce
	}
	r = di
	s = 2050
	goto a
cf:
	hE = m.G5
	if y == hE {
		goto cg
	}
	hF = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[311])))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hG)+76))
	if dr == 0 {
		goto ch
	}
	hH = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, c, dq, y)
	a = m.M
	ds = hH
ci:
	dt = 0
	if !(dt <= ds) {
		r = dt
		s = 2056
		goto a
	}
cg:
	hJ = m.G5
	if x == hJ {
		goto aK
	}
	hK = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[364])))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hL)+76))
	if dv == 0 {
		goto cj
	}
	hM = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, c, du, x)
	a = m.M
	dw = hM
ck:
	dx = 0
	if dx <= dw {
		goto aK
	}
	r = dx
	s = 2059
	goto a
ch:
	hI = m.Env.PyObject_SetAttr(m, c, dq, y)
	a = m.M
	ds = hI
	goto ci
aK:
	dy = m.Env.PyObject_Size(m, e)
	a = m.M
	if dy != -1 {
		goto cl
	}
	r = 0
	s = 2061
	goto a
cj:
	hN = m.Env.PyObject_SetAttr(m, c, du, x)
	a = m.M
	dw = hN
	goto ck
cl:
	B = m.Env.PyLong_FromSsize_t(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B == 0 {
		f4 = 2061
		goto au
	}
	hO = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[315])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hP)+76))
	if dA == 0 {
		goto cm
	}
	hQ = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, B)
	a = m.M
	dB = hQ
cn:
	dC = 0
	if dC <= dB {
		goto co
	}
	r = dC
	s = 2061
	goto a
cm:
	hR = m.Env.PyObject_SetAttr(m, c, dz, B)
	a = m.M
	dB = hR
	goto cn
co:
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto aL
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	hS = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[386])))
	hT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dG == 0 {
		goto cp
	}
	hU = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	q = hU
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q != 0 {
		goto cr
	}
	f4 = 2062
	goto au
cp:
	hV = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	q = hV
	goto cq
cr:
	hW = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[369])))
	C = m.Env.X_PyType_Lookup(m, dH, dI)
	a = m.M
	if C == 0 {
		goto cs
	}
	hX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hX)+136))
	if dJ != 0 {
		goto ct
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		f = C
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dK + 1
	f = C
aM:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	h0 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[370])))
	D = m.Env.X_PyType_Lookup(m, dN, dO)
	a = m.M
	if D == dM {
		goto cu
	}
	dP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+136))
	if dQ != 0 {
		goto cv
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dR + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	E = D
	dS = dP
cx:
	h2 = m.G21
	if dS == h2 {
		goto cy
	}
	av = E
	aa = 0
	dX = b + 68
	dY = -2147483648
cz:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	aP = Fn11635(m, av, dX, dY)
	a = m.M
	if aa == dZ {
		goto T
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto aN
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aN:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d4
	if aP == d4 {
		goto U
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto aO
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aO:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		goto aP
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	bL = h3
cA:
	F = *(*int32)(unsafe.Add(a, uint32(bL)))
	if F == 0 {
		goto cB
	}
	h4 = m.G5
	if F != h4 {
		goto cC
	}
cB:
	d9 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if d9 != 0 {
		bL = d9
		goto cA
	}
	bM = 0
	G = bM
	i = bM
	j = bM
cD:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ec + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ed = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h6
	A = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	if A == 0 {
		L = d
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ee + 1
cF:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[372])))
	u = m.Env.PyObject_VectorcallMethod(m, h8, b+64, int32(-2147483646), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		goto aQ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eg
	if eg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aR
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aR:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	if u == bO {
		L = bO
		goto b
	}
	h9 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[369])))
	H = m.Env.X_PyType_Lookup(m, ej, ek)
	a = m.M
	if H == 0 {
		goto cG
	}
	ia = *(*int32)(unsafe.Add(a, uint32(H)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ia)+136))
	if el != 0 {
		goto cH
	}
	em = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < em {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = em + 1
	k = H
	goto Q
aS:
	r = 0
	s = 2062
	goto a
ct:
	dL = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, C, q, dH)
	a = m.M
	if dL != 0 {
		f = dL
		goto aM
	}
	goto aS
cs:
	hY = m.G4
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	m.Env.PyErr_SetObject(m, hZ, dI)
	a = m.M
	goto aS
U:
	bP = 2062
	bQ = 0
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		r = bQ
		s = bP
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep != 0 {
		r = bQ
		s = bP
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = bQ
	s = bP
	goto a
cu:
	id = m.G4
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	m.Env.PyErr_SetObject(m, ie, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto U
cv:
	aM = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, D, q, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	if aM == 0 {
		goto U
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	E = aM
	dS = h1
	goto cx
cy:
	aN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dT {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dT + 1
cI:
	dU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dU {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dU + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto aT
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dW
	if dW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	av = aO
	aa = aN
	dX = b + 64
	dY = 1
	goto cz
cC:
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ea + 1
cK:
	bN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eb {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eb + 1
cL:
	h5 = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = bN
	j = h5
	goto cD
cH:
	en = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, H, u, ej)
	a = m.M
	if en != 0 {
		k = en
		goto Q
	}
	L = 0
	goto b
cG:
	ib = m.G4
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetObject(m, ic, ek)
	a = m.M
	L = 0
	goto b
S:
	b1 = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e4 {
		L = b1
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e5
	if e5 != 0 {
		L = b1
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = b1
	goto b
bY:
	iw = m.G4
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetObject(m, ix, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto S
bZ:
	aR = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, I, u, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	if aR == 0 {
		goto S
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	J = aR
	ev = ih
	goto b1
b2:
	aS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ew {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ew + 1
cM:
	ex = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ex {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ex + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ey {
		goto aU
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	if ez != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	aw = aS
	ab = bR
	eA = b + 64
	eB = 1
	goto b3
b6:
	eL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eL {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eL + 1
cO:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eM {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eM + 1
cP:
	il = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	aU = K
	aV = bU
	aW = il
	goto b7
b9:
	eX = m.G1
	Fn11626(m, eX+22020, 2064, eX+2932)
	a = m.M
	Fn11627(m, aT, b+120, b+124, b+116)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	ax = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if ax == 0 {
		goto V
	}
	v = Fn11677(m, k, ax, 0)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eY {
		goto aV
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	if eZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	e0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e0 {
		goto aW
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e1
	if e1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aW:
	if v == 0 {
		goto V
	}
	iq = m.G9
	if v == iq {
		goto aX
	}
	ir = m.G10
	if v == ir {
		goto aX
	}
	is = m.G5
	if v != is {
		goto cQ
	}
aX:
	it = m.G9
	bZ = base.B2i32(v == it)
cR:
	e2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e2 {
		goto aY
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e3
	if e3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aY:
	if bZ < 0 {
		goto V
	}
	if bZ != 0 {
		goto bT
	}
	iv = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11667(m, iv, bW, bX, bY)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b0
V:
	Fn11628(m, aT, aV, aU, aW)
	a = m.M
	ac = 0
	N = g
	goto H
cQ:
	iu = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bZ = iu
	goto cR
bX:
	if w == 0 {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fy
	if ad == fy {
		goto X
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		goto X
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fB
	if ae == fB {
		goto Y
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fC {
		goto Y
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fD
	if fD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	fE = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = G
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fF
	if a5 == fF {
		goto Z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fG {
		goto Z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fH
	if fH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	fI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fI {
		goto aa
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fJ
	if fJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if j == 0 {
		O = N
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		O = N
		goto e
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL == 0 {
		fZ = N
		f0 = j
		goto av
	}
	O = N
	goto e
bU:
	iA = m.G1
	iB = m.Env.Py_EnterRecursiveCall(m, iA+11065)
	a = m.M
	if iB != 0 {
		goto aZ
	}
	fi = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, f, af, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fi != 0 {
		o = fi
		goto ay
	}
	iC = m.Env.PyErr_Occurred(m)
	a = m.M
	if iC != 0 {
		goto aZ
	}
	iD = m.G1
	iE = m.G19
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	m.Env.PyErr_SetString(m, iF, iD+43629)
	a = m.M
aZ:
	o = 0
	goto ay
bV:
	iK = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	b2 = iK
	goto bW
bR:
	iP = m.G1
	iQ = m.Env.Py_EnterRecursiveCall(m, iP+11065)
	a = m.M
	if iQ != 0 {
		goto a0
	}
	fU = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, f, fS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fU != 0 {
		ag = fU
		goto aw
	}
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR != 0 {
		goto a0
	}
	iS = m.G1
	iT = m.G19
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetString(m, iU, iS+43629)
	a = m.M
a0:
	ag = 0
	goto aw
bS:
	fX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fX {
		O = g
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY
	if fY != 0 {
		O = g
		goto e
	}
	fZ = g
	f0 = ag
	goto av
}
