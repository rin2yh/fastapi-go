//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p32"
	"unsafe"
)

func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kC, b, cI, kD, cJ, cK, ed, cL, ee, cM, ef, cN, eg, cO, kE, kF int32
	var eh, kG, ei, kH, ej, a1, kI, cP, kJ, cQ, kK, bG, ek, cR, cS, el int32
	var cT, em, cU, en, kL, eo, kM, ep, a2, kN, eq, er, kO, kP, kQ, A int32
	var I, ai, es, et, g, eu, ev, kR, cV, kS, a3, ew, ex, kT, kU, kV int32
	var ey, Q, kW, kX, cW, cX, ez, eA, eB, eC, a4, eD, ax, eE, d, eF int32
	var eG, eH, eI, bH, eJ, eK, kY, kZ, eL, eM, eN, k0, cY, k1, a5, eO int32
	var eP, k2, k3, k4, eQ, R, k5, k6, cZ, c0, eR, eS, eT, eU, eV, ay int32
	var a6, eW, e, eX, eY, eZ, e0, bI, e1, e2, k7, k8, e3, k9, e4, la int32
	var c1, lb, a7, e5, e6, lc, ld, le, lf, lg, e7, S, lh, li, c2, c3 int32
	var e8, e9, fa, fb, a8, az, fc, fd, fe, ff, fg, fh, fi, fj, lj, lk int32
	var fk, ll, fl, lm, c, fm, c4, ln, lo, f, fn, fo, fp, c5, lp, lq int32
	var h, fq, fr, a9, fs, bJ, lr, ls, k, ft, fu, bK, lt, lu, lv, fv int32
	var lw, fw, fx, fy, lx, ly, lz, lA, fz, fA, fB, lB, lC, lD, lE, fC int32
	var fD, fE, lF, c6, fF, lG, lH, lI, lJ, fG, lK, fH, fI, c7, lL, lM int32
	var J, fJ, fK, lN, lO, lP, lQ, fL, fM, fN, fO, fP, fQ, c8, lR, lS int32
	var K, fR, fS, lT, lU, lV, lW, fT, fU, fV, fW, fX, fY, c9, lX, lY int32
	var L, fZ, f0, lZ, l4, l5, l6, f1, f2, f3, f4, f5, f6, l7, l8, ba int32
	var f7, l9, ma, f8, f9, ga, gb, gc, gd, ge, mb, mc, gf, gg, md, me int32
	var bb, gh, mf, mg, gi, gj, gk, gl, gm, gn, mh, mi, mj, mk, gp, gq int32
	var gr, gs, ml, mm, bc, gt, mn, mo, gu, gv, gw, gx, gy, gz, gA, da int32
	var mp, mq, aj, gB, gC, mr, gD, ms, gE, mt, mu, ak, gF, db, gG, bL int32
	var gH, gI, gJ, gK, gL, mv, mw, bd, bM, gM, mx, my, gN, gO, gP, gQ int32
	var gR, gS, mz, mA, mB, mC, gT, gU, gV, mD, mE, mF, mG, gW, gX, gY int32
	var gZ, mH, mI, be, g0, mJ, mK, g1, g2, g3, g4, g5, g6, g7, aA, mL int32
	var mM, N, g8, g9, mN, mO, mP, mQ, ha, hb, bN, hc, hd, he, mR, dc int32
	var hf, mS, mT, mU, hg, mV, hh, mW, mX, dd, j, mY, mZ, hi, bf, hj int32
	var m0, m1, O, m2, hk, hl, m3, m4, de, bO, df, m5, bP, dg, dh, hm int32
	var i, hn, ho, m6, m7, T, hp, hq, hr, m8, m9, bg, hs, ht, na, nb int32
	var di, dj, hu, hv, hw, hx, dk, hy, hz, bh, z, hA, hB, hC, hD, hE int32
	var nc, nd, U, hF, dl, ne, nf, bi, hG, hH, ng, nh, dm, dn, hI, hJ int32
	var hK, hL, do, hM, hN, bj, l, hO, hP, hQ, hR, dp, ni, hS, nj, hT int32
	var nk, nl, al, Y, hU, hV, nm, hW, nn, hX, no, np, am, nq, nr, aB int32
	var hY, hZ, h0, h1, aC, h2, h3, h4, h5, an, h6, h7, h8, h9, ns, ia int32
	var nt, ib, nu, nv, aD, ic, id, nw, ao, ie, ig, ih, ii, P, nx, dq int32
	var ij, ik, il, aE, dr, im, ds, bQ, dt, ny, nz, du, in, io, ip, Z int32
	var aa, iq, nA, nB, nC, ir, is, nD, it, nE, iu, nF, nG, ap, G, iv int32
	var iw, ix, iy, iz, nH, nI, V, nJ, nK, iA, iB, iC, aF, nL, nM, dv int32
	var dw, iD, iE, iF, iG, iH, bk, dx, iI, nN, nO, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, bR, bS, bT, dy, dz, dA, dB, dC, dD, dE, dF, iR, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, iS, iT, bl, bm, bn, bo, bp, bq int32
	var br, bs, dG, nP, nQ, iU, iV, iW, iX, nR, nS, bt, iY, nT, nU, iZ int32
	var i0, i1, i2, i3, i4, i5, nV, nW, bu, bU, bV, i6, nX, nY, i7, i8 int32
	var i9, ja, jb, jc, jd, nZ, n0, je, jf, n1, n2, bv, jg, n3, n4, jh int32
	var ji, jj, jk, jl, jm, n5, jn, jo, bW, bX, bY, bZ, jp, jq, bw, dH int32
	var dI, dJ, dK, jr, js, jt, n6, n7, dL, ju, jv, jw, n8, n9, oa, ob int32
	var jx, jy, jz, jA, oc, od, dM, jB, jC, jD, jE, oe, of, dN, jF, jG int32
	var jH, W, X, dO, jI, jJ, dP, dQ, b0, dR, dS, dT, dU, dV, dW, dX int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, jK, jL, bx, by, bz, bA, bB, bC int32
	var bD, ab, ac, ad, ae, af, ag, ah, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, dY, E, F, B, C, D, jV, dZ, d0, jW, jX, jY, aX, d1, aY int32
	var jZ, aZ, n, o, p, q, r, s, t, u, v, w, x, y, j0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, j1, j2, cp, cq, cr, cs, aq, ct, ar int32
	var as, at, au, av, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke int32
	var d2, d3, cu, d4, d5, og, d6, d7, d8, d9, ea, eb, kf, cv, cw, cx int32
	var cy, kg, kh, aw, H, a0, ki, kj, cz, kk, kl, cA, km, kn, cB, ko int32
	var kp, cC, kq, kr, ec, cD, oh, oi, oj, cE, ks, kt, cF, ku, kv, cG int32
	var kw, kx, cH, ky, kz, kA, bE, bF int32
	var kB, ok, ol int64
	var om float64
	_, _, _ = kN, kQ, oj
	kC = m.G0
	b = kC - 112
	m.G0 = b
	kB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kB
	cI = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kD
	ok = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ol
	if l3 == 0 {
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cJ < 0 {
		goto p
	}
	if cJ == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto bN
	default:
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 47758
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 30796
	kN = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bP
	}
	eq = a2 + 6360
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	if l2 < 3 {
		goto bR
	}
	er = 4
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, a2+124823, b)
	a = m.M
g:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cF == 0 {
		goto q
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ku {
		goto q
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kv
	if kv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
q:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cG == 0 {
		goto r
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kw {
		goto r
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kx
	if kx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
r:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cH == 0 {
		goto s
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ky {
		goto s
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kz
	if kz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
s:
	kA = m.G1
	Fn389(m, kA+47739, 2019, kA+2451)
	a = m.M
	bE = 0
	bF = b
h:
	m.G0 = bF + 112
	return bE
p:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cE == 0 {
		goto g
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ks {
		goto g
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kt
	if kt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD + 47758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cD + 30796
	oh = m.G10
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, cD+124823, b+32)
	a = m.M
	goto p
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < es {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = es + 1
bT:
	et = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < et {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = et + 1
bU:
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eu {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eu + 1
bV:
	ev = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[3])))
	cV = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[4])))
	kS = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kR, cV, kS)
	a = m.M
	if a3 == 0 {
		goto bW
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ew {
		Q = a3
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ew + 1
	Q = a3
W:
	kW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kX = m.G43
	if kW == kX {
		goto bX
	}
	a4 = Q
	eD = b + 68
	ax = 0
	eE = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	d = Fn400(m, a4, eD, eE)
	a = m.M
	if ax == 0 {
		goto u
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eF {
		goto u
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eG
	if eG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	eH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eH {
		goto X
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eI
	if eI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
X:
	bH = 0
	if d == bH {
		jZ = bH
		goto Y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[5])))
	if d != kZ {
		goto bZ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if eL <= 1073741823 {
		goto b0
	}
	cv = d
	cw = I
	cx = b
	cy = A
b1:
	kg = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kg {
		aw = cv
		H = cx
		a0 = cy
		goto v
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kh
	if kh != 0 {
		aw = cv
		H = cx
		a0 = cy
		goto v
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	aw = cv
	H = cx
	a0 = cy
v:
	ki = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ki {
		goto aa
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kj
	if kj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(H)+96))
	if cz == 0 {
		goto w
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kk {
		goto w
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kl
	if kl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
w:
	cA = *(*int32)(unsafe.Add(a, uint32(H)+100))
	if cA == 0 {
		goto x
	}
	km = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < km {
		goto x
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kn
	if kn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(H)+104))
	if cB == 0 {
		goto y
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ko {
		goto y
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kp
	if kp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(H)+108))
	if cC == 0 {
		bE = aw
		bF = H
		goto h
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kq {
		bE = aw
		bF = H
		goto h
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kr
	if kr != 0 {
		bE = aw
		bF = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bE = aw
	bF = H
	goto h
R:
	switch l2 + -3 {
	case 0:
		cR = 0
		goto ab
	case 1:
		goto b2
	default:
		goto bO
	}
S:
	cO = 0
	kE = m.G1
	kF = Fn526(m, l3, l1+l2<<2, b+64, cO, b+96, l2, cJ, kE+47758, cO)
	a = m.M
	if kF < cO {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eh != 0 {
		a1 = eh
		goto b3
	}
	kG = m.G5
	ei = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < ei {
		goto b4
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = ei + 1
b4:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	a1 = ej
b3:
	if 2 < uint32(l2) {
		A = a1
		goto e
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if kI != 0 {
		goto b5
	}
	ec = l2
	goto t
T:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eg {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = eg + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	goto S
U:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ef {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ef + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	goto T
V:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cL
	goto U
bN:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ed {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ed + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	goto V
b5:
	cP = l2 + 1
	if cP == 3 {
		A = a1
		goto e
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b+96+cP<<2)))
	if kJ == 0 {
		ec = cP
		goto t
	}
	cQ = l2 + 2
	if cQ == 3 {
		A = a1
		goto e
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b+96+cQ<<2)))
	if kK == 0 {
		ec = cQ
		goto t
	}
	A = a1
	goto e
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	el = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < el {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = el + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < em {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = em + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < en {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = en + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	if cR != 0 {
		A = cR
		goto e
	}
	kL = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < eo {
		goto cd
	}
	kM = m.G5
	*(*int32)(unsafe.Add(a, uint32(kM))) = eo + 1
cd:
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ep
	A = ep
	goto e
b2:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ek {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ek + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	cR = bG
	goto ab
bP:
	eq = a2 + 7330
	goto bQ
bR:
	er = 3
	goto bS
ac:
	if 1073741823 < eb {
		goto ad
	}
	kf = eb + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = kf
	if kf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ad:
	if d7 == 0 {
		aw = d6
		H = d9
		a0 = ea
		goto v
	}
	cv = d6
	cw = d7
	cx = d9
	cy = ea
	goto b1
z:
	og = *(*int32)(unsafe.Add(a, uint32(cu)))
	d6 = d2
	d7 = d3
	d8 = cu
	d9 = d4
	ea = d5
	eb = og
	goto ac
i:
	if as == 0 {
		goto A
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < j3 {
		goto A
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = j4
	if j4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	if at == 0 {
		goto B
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < j5 {
		goto B
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = j6
	if j6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j7 {
		goto C
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j8
	if j8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if ar == 0 {
		goto D
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < j9 {
		goto D
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ka
	if ka != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if au == 0 {
		goto E
	}
	kb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kb {
		goto E
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kc
	if kc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	if aq == 0 {
		goto F
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kd {
		goto F
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ke
	if ke != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	d2 = ct
	d3 = cp
	cu = cq
	d4 = cr
	d5 = cs
	goto z
ae:
	j1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < j1 {
		cp = cd
		cq = ce
		cr = cf
		cs = cg
		aq = ch
		ct = ci
		ar = cj
		as = cl
		at = cm
		au = cn
		av = co
		goto i
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j2
	if j2 != 0 {
		cp = cd
		cq = ce
		cr = cf
		cs = cg
		aq = ch
		ct = ci
		ar = cj
		as = cl
		at = cm
		au = cn
		av = co
		goto i
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	cp = cd
	cq = ce
	cr = cf
	cs = cg
	aq = ch
	ct = ci
	ar = cj
	as = cl
	at = cm
	au = cn
	av = co
	goto i
G:
	if b8 == 0 {
		cp = b1
		cq = b2
		cr = b3
		cs = b4
		aq = b5
		ct = b6
		ar = b7
		as = b9
		at = ca
		au = cb
		av = cc
		goto i
	}
	cd = b1
	ce = b2
	cf = b3
	cg = b4
	ch = b5
	ci = b6
	cj = b7
	ck = b8
	cl = b9
	cm = ca
	cn = cb
	co = cc
	goto ae
a:
	j0 = m.G1
	Fn389(m, j0+47739, w, j0+2451)
	a = m.M
	b1 = n
	b2 = o
	b3 = p
	b4 = q
	b5 = r
	b6 = 0
	b7 = s
	b8 = t
	b9 = u
	ca = v
	cb = x
	cc = y
	goto G
Y:
	aZ = 0
	n = I
	o = ai
	p = b
	q = A
	r = jZ
	s = aZ
	t = aZ
	u = aZ
	v = aZ
	w = 2022
	x = aZ
	y = aZ
	goto a
af:
	jZ = 0
	goto Y
bW:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto cf
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, ex, kU)
	a = m.M
	if kV == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	ey = Fn411(m, cV)
	a = m.M
	if ey == 0 {
		goto af
	}
	Q = ey
	goto W
bX:
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ez {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ez + 1
cg:
	eA = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eA {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eA + 1
ch:
	eB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eB {
		goto ag
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eC
	if eC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	a4 = cW
	eD = b + 64
	ax = cX
	eE = 2
	goto bY
bZ:
	eN = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[3])))
	cY = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[4])))
	k1 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, k0, cY, k1)
	a = m.M
	if a5 == 0 {
		goto ci
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eO {
		R = a5
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eO + 1
	R = a5
ah:
	k5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k6 = m.G43
	if k5 == k6 {
		goto cj
	}
	eV = b + 68
	ay = 0
	a6 = R
	eW = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	e = Fn400(m, a6, eV, eW)
	a = m.M
	if ay == 0 {
		goto H
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eX {
		goto H
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eY
	if eY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
H:
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eZ {
		goto ai
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e0
	if e0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	bI = 0
	if e == bI {
		d1 = bI
		goto I
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e1 {
		goto aj
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e2
	if e2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[5])))
	if e != k8 {
		goto cl
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e3 <= 1073741823 {
		goto cm
	}
	d2 = e
	d3 = e
	cu = d
	d4 = b
	d5 = A
	goto z
b0:
	eM = eL + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	d6 = d
	d7 = I
	d8 = d
	d9 = b
	ea = A
	eb = eM
	goto ac
I:
	aY = 0
	n = I
	o = d
	p = b
	q = A
	r = d1
	s = aY
	t = aY
	u = aY
	v = aY
	w = 2025
	x = aY
	y = aY
	goto a
ci:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cn
	}
	k2 = m.G11
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_GivenExceptionMatches(m, eP, k3)
	a = m.M
	if k4 == 0 {
		d1 = bH
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	eQ = Fn411(m, cY)
	a = m.M
	if eQ == 0 {
		d1 = bH
		goto I
	}
	R = eQ
	goto ah
cj:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eR {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eR + 1
co:
	eS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < eS {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eS + 1
cp:
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto ak
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	eV = b + 64
	ay = c0
	a6 = cZ
	eW = 2
	goto ck
cl:
	k9 = m.G5
	if A != k9 {
		c = A
		goto al
	}
	e4 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[3])))
	c1 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[6])))
	lb = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, la, c1, lb)
	a = m.M
	if a7 == 0 {
		goto cq
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e5 {
		S = a7
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = e5 + 1
	S = a7
am:
	lh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	li = m.G43
	if lh == li {
		goto cr
	}
	a8 = S
	az = 0
	fc = b + 68
	fd = -2147483648
cs:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	ff = Fn400(m, a8, fc, fd)
	a = m.M
	if az == fe {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	fi = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fi {
		goto an
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fj
	if fj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
an:
	lj = m.G5
	if ff != 0 {
		goto ct
	}
	dZ = lj
	d0 = 0
ao:
	jW = dZ
	jX = d0
	jY = 2030
cu:
	aX = 0
	n = e
	o = d
	p = b
	q = jW
	r = jX
	s = aX
	t = aX
	u = aX
	v = aX
	w = jY
	x = aX
	y = aX
	goto a
cm:
	*(*int32)(unsafe.Add(a, uint32(e))) = e3 + 1
	d2 = e
	d3 = e
	cu = d
	d4 = b
	d5 = A
	goto z
al:
	fm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fm {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fm + 1
cv:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	f = m.Env.PyObject_VectorcallMethod(m, lo, b+64, int32(-2147483647), c4)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fn {
		goto ap
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fo
	if fo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	if f != 0 {
		goto cw
	}
	jW = c
	jX = c4
	jY = 2034
	goto cu
cq:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cx
	}
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.G5
	lf = m.Env.PyErr_GivenExceptionMatches(m, e6, ld)
	a = m.M
	if lf == 0 {
		dZ = le
		d0 = bI
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	lg = m.G5
	e7 = Fn411(m, c1)
	a = m.M
	if e7 == 0 {
		dZ = lg
		d0 = bI
		goto ao
	}
	S = e7
	goto am
cr:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < e8 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = e8 + 1
cy:
	e9 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < e9 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = e9 + 1
cz:
	fa = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fa {
		goto aq
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fb
	if fb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aq:
	a8 = c2
	az = c3
	fc = b + 64
	fd = 1
	goto cs
ct:
	lk = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < fk {
		goto ar
	}
	ll = m.G5
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = fl
	if fl != 0 {
		goto ar
	}
	lm = m.G5
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
ar:
	c = ff
	goto al
cw:
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fp + 1
cA:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, lq, b+64, int32(-2147483647), c5)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto as
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fr
	if fr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	if h == 0 {
		a9 = 0
		n = e
		o = d
		p = b
		q = c
		r = c5
		s = a9
		t = f
		u = a9
		v = a9
		w = 2035
		x = a9
		y = a9
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs + 1
cB:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	k = m.Env.PyObject_VectorcallMethod(m, ls, b+64, int32(-2147483647), bJ)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ft {
		goto at
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fu
	if fu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	if k == 0 {
		bK = 0
		n = e
		o = d
		p = b
		q = c
		r = bJ
		s = bK
		t = f
		u = h
		v = bK
		w = 2036
		x = bK
		y = bK
		goto a
	}
	lt = m.G5
	lu = m.G30
	lv = m.G31
	fv = base.B2i32(f == lv) | (base.B2i32(f == lu) | base.B2i32(f == lt))
	if fv != 1 {
		goto cC
	}
	lw = m.G31
	fy = base.B2i32(f == lw)
cD:
	if fy != 0 {
		goto au
	}
	lx = m.G31
	if h == lx {
		goto av
	}
	ly = m.G30
	if h == ly {
		goto av
	}
	lz = m.G5
	if h != lz {
		goto cE
	}
av:
	lA = m.G31
	fB = base.B2i32(h == lA)
cF:
	if fB != 0 {
		goto au
	}
	lB = m.G31
	if k == lB {
		goto aw
	}
	lC = m.G30
	if k == lC {
		goto aw
	}
	lD = m.G5
	if k != lD {
		goto cG
	}
aw:
	lE = m.G31
	fE = base.B2i32(k == lE)
cH:
	if fE == 0 {
		goto cI
	}
au:
	lF = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[8])))
	if f == c6 {
		goto ax
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lG = m.G36
	if fF != lG {
		goto cJ
	}
	lH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lH&-6 != 8 {
		iU = c6
		goto cK
	}
	lI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dG = base.B2i32(lI == 2)
ay:
	if dG != 0 {
		goto ax
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[8])))
	iU = nQ
cK:
	iV = 0
	iW = Fn548(m, h, iU, 2)
	a = m.M
	if iV <= iW {
		goto cL
	}
	E = 2041
	F = iV
c:
	B = 0
	C = E
	D = F
b:
	jV = 0
	n = e
	o = d
	p = b
	q = c
	r = B
	s = jV
	t = f
	u = h
	v = k
	w = C
	x = D
	y = jV
	goto a
K:
	E = 2037
	F = dY
	goto c
cC:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fx < fw {
		dY = fw
		goto K
	}
	fy = fx
	goto cD
az:
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
	n = jO
	o = d
	p = b
	q = c
	r = jP
	s = jQ
	t = f
	u = h
	v = k
	w = jR
	x = jS
	y = jT
	goto a
f:
	jM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jM {
		n = ab
		o = d
		p = b
		q = c
		r = ac
		s = ad
		t = f
		u = h
		v = k
		w = ae
		x = af
		y = ag
		goto a
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jN
	if jN != 0 {
		n = ab
		o = d
		p = b
		q = c
		r = ac
		s = ad
		t = f
		u = h
		v = k
		w = ae
		x = af
		y = ag
		goto a
	}
	jO = ab
	jP = ac
	jQ = ad
	jR = ae
	jS = af
	jT = ag
	jU = ah
	goto az
j:
	if bD == 0 {
		n = bx
		o = d
		p = b
		q = c
		r = by
		s = bz
		t = f
		u = h
		v = k
		w = bA
		x = bB
		y = bC
		goto a
	}
	ab = bx
	ac = by
	ad = bz
	ae = bA
	af = bB
	ag = bC
	ah = bD
	goto f
k:
	jK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jK {
		bx = aP
		by = aQ
		bz = aS
		bA = aT
		bB = aU
		bC = aV
		bD = aW
		goto j
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jL
	if jL != 0 {
		bx = aP
		by = aQ
		bz = aS
		bA = aT
		bB = aU
		bC = aV
		bD = aW
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	bx = aP
	by = aQ
	bz = aS
	bA = aT
	bB = aU
	bC = aV
	bD = aW
	goto j
L:
	aP = dR
	aQ = dS
	aR = dT
	aS = dU
	aT = dV
	aU = dW
	aV = dX
	aW = 0
	goto k
M:
	b0 = 0
	dR = e
	dS = b0
	dT = c
	dU = b0
	dV = dQ
	dW = b0
	dX = b0
	goto L
aA:
	dP = 0
	cd = e
	ce = d
	cf = b
	cg = c
	ch = jI
	ci = jJ
	cj = dP
	ck = f
	cl = h
	cm = k
	cn = dP
	co = dP
	goto ae
d:
	dO = 0
	b1 = e
	b2 = d
	b3 = b
	b4 = c
	b5 = W
	b6 = X
	b7 = dO
	b8 = f
	b9 = h
	ca = k
	cb = dO
	cc = dO
	goto G
aB:
	if js == 0 {
		goto cM
	}
	jt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jt {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jt + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	dL = 0
	ju = m.Env.PyObject_VectorcallMethod(m, n7, b+64, int32(-2147483646), dL)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jv {
		goto aC
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jw
	if jw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	if ju != 0 {
		W = dL
		X = ju
		goto d
	}
	B = dL
	C = 2048
	D = 0
	goto b
N:
	jr = 0
	n = dH
	o = d
	p = b
	q = c
	r = dI
	s = jr
	t = f
	u = h
	v = k
	w = dJ
	x = jr
	y = dK
	goto a
aD:
	jp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jp {
		dH = bW
		dI = bJ
		dJ = bX
		dK = bY
		goto N
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jq
	bw = 0
	if jq == bw {
		jO = bW
		jP = bw
		jQ = bw
		jR = bX
		jS = bw
		jT = bY
		jU = bZ
		goto az
	}
	dH = bW
	dI = bw
	dJ = bX
	dK = bY
	goto N
cO:
	jd = 0
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[8])))
	je = Fn548(m, k, n0, 2)
	a = m.M
	if jd <= je {
		goto cP
	}
	B = jd
	C = 2044
	D = 0
	goto b
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	i6 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i7 = m.Env.PyObject_VectorcallMethod(m, nY, b+64, int32(-2147483644), int32(0))
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i8 {
		goto aE
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i9
	if i9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	ja = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ja {
		goto aF
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jb
	if jb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aF:
	jc = 0
	if i7 != 0 {
		jI = jc
		jJ = i7
		goto aA
	}
	B = jc
	C = 2042
	D = 0
	goto b
l:
	bW = e
	bX = bU
	bY = bV
	bZ = c
	goto aD
cL:
	if iW == 0 {
		goto cO
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i5 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i5 + 1
cR:
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[12])))
	bu = Fn383(m, nW)
	a = m.M
	if bu != 0 {
		goto cQ
	}
	bU = 2042
	bV = 0
	goto l
ax:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iX {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iX + 1
cS:
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[12])))
	bt = Fn383(m, nS)
	a = m.M
	if bt != 0 {
		goto cT
	}
	dQ = 2039
	goto M
cI:
	fI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fI {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fI + 1
cU:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	J = m.Env.PyObject_VectorcallMethod(m, lM, b+64, int32(-2147483647), c7)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fJ {
		goto aG
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fK
	if fK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	if J != 0 {
		goto cV
	}
	E = 2054
	F = c7
	goto c
cE:
	fz = 0
	fA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fA < fz {
		dY = fz
		goto K
	}
	fB = fA
	goto cF
cG:
	fC = 0
	fD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if fD < fC {
		dY = fC
		goto K
	}
	fE = fD
	goto cH
cJ:
	lJ = m.G35
	if fF == lJ {
		om = *(*float64)(unsafe.Add(a, uint32(f)+8))
		dG = base.F64_eq(om, float64(2))
		goto ay
	}
	fG = 0
	lK = m.Env.PyObject_RichCompare(m, f, c6, int32(2))
	a = m.M
	fH = Fn424(m, lK)
	a = m.M
	if fG <= fH {
		dG = fH
		goto ay
	}
	E = 2038
	F = fG
	goto c
cV:
	lN = m.G31
	if J == lN {
		goto aH
	}
	lO = m.G30
	if J == lO {
		goto aH
	}
	lP = m.G5
	if J != lP {
		goto cW
	}
aH:
	lQ = m.G31
	fN = base.B2i32(J == lQ)
cX:
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto aI
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	if fN == 0 {
		goto O
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fQ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fQ + 1
cY:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	K = m.Env.PyObject_VectorcallMethod(m, lS, b+64, int32(-2147483647), c8)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto aJ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	if fS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	if K != 0 {
		goto cZ
	}
	E = 2055
	F = c8
	goto c
m:
	if bn != 0 {
		aP = bl
		aQ = bm
		aR = bn
		aS = bo
		aT = bp
		aU = bq
		aV = br
		aW = bs
		goto k
	}
	bx = bl
	by = bm
	bz = bo
	bA = bp
	bB = bq
	bC = br
	bD = bs
	goto j
n:
	iS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iS {
		bl = aG
		bm = aH
		bn = aI
		bo = aJ
		bp = aK
		bq = aL
		br = aM
		bs = aO
		goto m
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iT
	if iT != 0 {
		bl = aG
		bm = aH
		bn = aI
		bo = aJ
		bp = aK
		bq = aL
		br = aM
		bs = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bl = aG
	bm = aH
	bn = aI
	bo = aJ
	bp = aK
	bq = aL
	br = aM
	bs = aO
	goto m
P:
	iR = 0
	aG = dz
	aH = dA
	aI = iR
	aJ = dB
	aK = dC
	aL = dD
	aM = dE
	aN = dF
	aO = iR
	goto n
o:
	dy = 0
	dz = e
	dA = dy
	dB = dy
	dC = bR
	dD = dy
	dE = bS
	dF = bT
	goto P
cW:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if fL <= fM {
		fN = fM
		goto cX
	}
	bR = 2054
	bS = fL
	bT = J
	goto o
c0:
	ge = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[14])))
	gf = Fn401(m, d, mc)
	a = m.M
	if ge <= gf {
		goto c1
	}
	E = 2060
	F = ge
	goto c
O:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f6 + 1
c2:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[12])))
	ba = Fn383(m, l8)
	a = m.M
	if ba != 0 {
		goto c3
	}
	bU = 2057
	bV = 0
	goto l
cZ:
	lT = m.G31
	if K == lT {
		goto aK
	}
	lU = m.G30
	if K == lU {
		goto aK
	}
	lV = m.G5
	if K != lV {
		goto c4
	}
aK:
	lW = m.G31
	fV = base.B2i32(K == lW)
c5:
	fW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fW {
		goto aL
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fX
	if fX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aL:
	if fV == 0 {
		goto O
	}
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fY + 1
c6:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	L = m.Env.PyObject_VectorcallMethod(m, lY, b+64, int32(-2147483647), c9)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fZ {
		goto aM
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f0
	if f0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if L != 0 {
		goto c7
	}
	E = 2056
	F = c9
	goto c
c4:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if fT <= fU {
		fV = fU
		goto c5
	}
	bR = 2055
	bS = fT
	bT = K
	goto o
c7:
	lZ = m.G31
	if L == lZ {
		goto aN
	}
	l4 = m.G30
	if L == l4 {
		goto aN
	}
	l5 = m.G5
	if L != l5 {
		goto c8
	}
aN:
	l6 = m.G31
	f3 = base.B2i32(L == l6)
c9:
	f4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f4 {
		goto aO
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f5
	if f5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	if f3 != 0 {
		goto c0
	}
	goto O
c8:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if f1 <= f2 {
		f3 = f2
		goto c9
	}
	bR = 2056
	bS = f1
	bT = L
	goto o
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	f7 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f8 = m.Env.PyObject_VectorcallMethod(m, ma, b+64, int32(-2147483645), int32(0))
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		goto aP
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	if ga != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	gb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aQ:
	gd = 0
	if f8 != 0 {
		W = gd
		X = f8
		goto d
	}
	B = gd
	C = 2057
	D = 0
	goto b
c1:
	if gf == 0 {
		goto da
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gg + 1
db:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[12])))
	bb = Fn383(m, me)
	a = m.M
	if bb != 0 {
		goto dc
	}
	dQ = 2061
	goto M
da:
	mh = m.G31
	if e == mh {
		goto aR
	}
	mi = m.G30
	if e == mi {
		goto aR
	}
	mj = m.G5
	if e != mj {
		goto dd
	}
aR:
	mk = m.G31
	gr = base.B2i32(e == mk)
de:
	if gr != 0 {
		goto df
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gs {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gs + 1
dg:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[12])))
	bc = Fn383(m, mm)
	a = m.M
	if bc != 0 {
		goto dh
	}
	bU = 2065
	bV = 0
	goto l
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	gh = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gi = m.Env.PyObject_VectorcallMethod(m, mg, b+64, int32(-2147483645), int32(0))
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto aS
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	gl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gl {
		goto aT
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gm
	if gm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aT:
	gn = 0
	if gi != 0 {
		W = gn
		X = gi
		goto d
	}
	B = gn
	C = 2061
	D = 0
	goto b
dd:
	gp = 0
	gq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gp <= gq {
		gr = gq
		goto de
	}
	E = 2064
	F = gp
	goto c
df:
	gA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gA {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gA + 1
di:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aj = m.Env.PyObject_VectorcallMethod(m, mq, b+64, int32(-2147483647), da)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gB {
		goto aU
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gC
	if gC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	if aj != 0 {
		goto dj
	}
	E = 2070
	F = da
	goto c
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	gt = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gu = m.Env.PyObject_VectorcallMethod(m, mo, b+64, int32(-2147483645), int32(0))
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto aV
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	if gw != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	gx = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gx {
		goto aW
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gy
	if gy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aW:
	gz = 0
	if gu != 0 {
		W = gz
		X = gu
		goto d
	}
	B = gz
	C = 2065
	D = 0
	goto b
dj:
	mr = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[19])))
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gE == 0 {
		goto dk
	}
	mt = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, c, gD)
	a = m.M
	ak = mt
dl:
	gF = 2070
	db = 0
	if ak == db {
		bR = gF
		bS = db
		bT = aj
		goto o
	}
	gG = Fn576(m, aj, ak)
	a = m.M
	if 0 <= gG {
		goto dm
	}
	bL = 0
	aG = e
	aH = bL
	aI = ak
	aJ = bL
	aK = gF
	aL = bL
	aM = db
	aN = aj
	aO = bL
	goto n
dk:
	mu = m.Env.PyObject_GetAttr(m, c, gD)
	a = m.M
	ak = mu
	goto dl
dm:
	gH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gH {
		goto aX
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gI
	if gI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aX:
	gJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gJ {
		goto aY
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gK
	if gK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aY:
	if gG == 0 {
		goto dn
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gL {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gL + 1
do:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[12])))
	bd = Fn383(m, mw)
	a = m.M
	if bd != 0 {
		goto dp
	}
	bM = 0
	dz = e
	dA = bM
	dB = bM
	dC = 2071
	dD = bM
	dE = bM
	dF = c
	goto P
dn:
	mz = m.G31
	if d == mz {
		goto aZ
	}
	mA = m.G30
	if d == mA {
		goto aZ
	}
	mB = m.G5
	if d != mB {
		goto dq
	}
aZ:
	mC = m.G31
	gV = base.B2i32(d == mC)
dr:
	if gV != 0 {
		goto a0
	}
	mD = m.G31
	if g == mD {
		goto a1
	}
	mE = m.G30
	if g == mE {
		goto a1
	}
	mF = m.G5
	if g != mF {
		goto ds
	}
a1:
	mG = m.G31
	gY = base.B2i32(g == mG)
dt:
	if gY != 0 {
		goto a0
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gZ {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ + 1
du:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[12])))
	be = Fn383(m, mI)
	a = m.M
	if be != 0 {
		goto dv
	}
	bU = 2079
	bV = 0
	goto l
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	gM = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gN = m.Env.PyObject_VectorcallMethod(m, my, b+64, int32(-2147483645), int32(0))
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gO {
		goto a2
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gP
	if gP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	gQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gQ {
		goto a3
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gR
	if gR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a3:
	gS = 0
	if gN != 0 {
		W = gS
		X = gN
		goto d
	}
	B = gS
	C = 2071
	D = 0
	goto b
a4:
	E = 2078
	F = iQ
	goto c
dq:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gU < gT {
		iQ = gT
		goto a4
	}
	gV = gU
	goto dr
a0:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g7 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g7 + 1
dw:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	N = m.Env.PyObject_VectorcallMethod(m, mM, b+64, int32(-2147483647), aA)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g8 {
		goto a5
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g9
	if g9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	if N != 0 {
		goto dx
	}
	E = 2085
	F = aA
	goto c
ds:
	gW = 0
	gX = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gX < gW {
		iQ = gW
		goto a4
	}
	gY = gX
	goto dt
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	g0 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g1 = m.Env.PyObject_VectorcallMethod(m, mK, b+64, int32(-2147483645), int32(0))
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g2 {
		goto a6
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g3
	if g3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	g4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g4 {
		goto a7
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g5
	if g5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a7:
	g6 = 0
	if g1 != 0 {
		W = g6
		X = g1
		goto d
	}
	B = g6
	C = 2079
	D = 0
	goto b
dx:
	mN = m.G31
	if N == mN {
		goto a8
	}
	mO = m.G30
	if N == mO {
		goto a8
	}
	mP = m.G5
	if N != mP {
		goto dy
	}
a8:
	mQ = m.G31
	hc = base.B2i32(N == mQ)
dz:
	hd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hd {
		goto a9
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = he
	if he != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a9:
	if hc == 0 {
		goto dA
	}
	mR = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[14])))
	hf = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hf {
		j = dc
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = hf + 1
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[14])))
	j = mT
ba:
	mY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mZ = m.G36
	if mY != mZ {
		goto dB
	}
	hi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hi {
		O = e
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hi + 1
	O = e
bb:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if m2&2 != 0 {
		goto dC
	}
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if hk <= 1073741823 {
		goto dD
	}
	i = O
Q:
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hn {
		goto bc
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	if ho != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bc:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[23])))
	T = Fn383(m, m7)
	a = m.M
	if T != 0 {
		goto dE
	}
	hp = 0
	n = i
	o = d
	p = b
	q = c
	r = hp
	s = hp
	t = f
	u = h
	v = k
	w = 2093
	x = aA
	y = j
	goto a
dy:
	ha = 0
	hb = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if ha <= hb {
		hc = hb
		goto dz
	}
	bN = 0
	bl = e
	bm = bN
	bn = N
	bo = bN
	bp = 2085
	bq = bN
	br = bN
	bs = ha
	goto m
dA:
	mU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[24])))
	mV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if hh == 0 {
		goto dF
	}
	mW = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, g, hg)
	a = m.M
	dd = mW
dG:
	if dd != 0 {
		j = dd
		goto ba
	}
	E = 2088
	F = aA
	goto c
dF:
	mX = m.Env.PyObject_GetAttr(m, g, hg)
	a = m.M
	dd = mX
	goto dG
bd:
	if 1073741823 < dh {
		i = bP
		goto Q
	}
	hm = dh + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = hm
	if hm != 0 {
		i = bP
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	i = bP
	goto Q
be:
	if de != 0 {
		goto dH
	}
	df = 0
	dR = e
	dS = df
	dT = bO
	dU = df
	dV = 2092
	dW = df
	dX = j
	goto L
dI:
	m4 = m.Env.PyNumber_Absolute(m, bf)
	a = m.M
	de = m4
	bO = bf
	goto be
dB:
	bf = m.Env.PyNumber_Long(m, e)
	a = m.M
	if bf == 0 {
		hj = 0
		n = e
		o = d
		p = b
		q = c
		r = hj
		s = hj
		t = f
		u = h
		v = k
		w = 2092
		x = aA
		y = j
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m1 = m.G36
	if m0 != m1 {
		goto dI
	}
	O = bf
	goto bb
dC:
	m3 = Fn598(m, O)
	a = m.M
	de = m3
	bO = O
	goto be
dD:
	hl = hk + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = hl
	bP = O
	dg = O
	dh = hl
	goto bd
dH:
	m5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = de
	dg = bO
	dh = m5
	goto bd
dE:
	hq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hq {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hq + 1
dJ:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hr
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bg = m.Env.PyObject_VectorcallMethod(m, m9, b+64, int32(-2147483647), hr)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hs {
		goto bf
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ht
	if ht != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bf:
	if bg == 0 {
		bW = i
		bX = 2093
		bY = j
		bZ = T
		goto aD
	}
	na = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nb = m.G43
	if na == nb {
		goto dK
	}
	dk = 0
	hy = b + 68
	hz = -2147483647
	bh = T
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	z = Fn400(m, bh, hy, hz)
	a = m.M
	Fn369(m, dk)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hA {
		goto bg
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hB
	if hB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bg:
	hC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hC {
		goto bh
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hD
	if hD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bh:
	hE = 0
	if z != 0 {
		goto dM
	}
	dH = i
	dI = hE
	dJ = 2093
	dK = j
	goto N
dK:
	di = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hu {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = hu + 1
dN:
	hv = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hv {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hv + 1
dO:
	hw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hw {
		goto bi
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hx
	if hx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	dk = dj
	hy = b + 64
	hz = 2
	bh = di
	goto dL
dM:
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[23])))
	U = Fn383(m, nd)
	a = m.M
	if U == 0 {
		iP = hE
		goto bj
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hF {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hF + 1
dP:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bi = m.Env.PyObject_VectorcallMethod(m, nf, b+64, int32(-2147483647), dl)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hG {
		goto bk
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hH
	if hH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bk:
	if bi != 0 {
		goto dQ
	}
	ab = i
	ac = dl
	ad = z
	ae = 2094
	af = 0
	ag = j
	ah = U
	goto f
bj:
	n = i
	o = d
	p = b
	q = c
	r = iP
	s = z
	t = f
	u = h
	v = k
	w = 2094
	x = 0
	y = j
	goto a
dQ:
	ng = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nh = m.G43
	if ng == nh {
		goto dR
	}
	do = 0
	hM = b + 68
	hN = -2147483647
	bj = U
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	l = Fn400(m, bj, hM, hN)
	a = m.M
	Fn369(m, do)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto bl
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bl:
	hQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hQ {
		goto bm
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hR
	if hR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bm:
	dp = 0
	if l == dp {
		iP = dp
		goto bj
	}
	ni = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[26])))
	nj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if hT == 0 {
		goto dT
	}
	nk = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, z, hS)
	a = m.M
	al = nk
dU:
	if al != 0 {
		goto dV
	}
	n = i
	o = d
	p = b
	q = c
	r = dp
	s = z
	t = f
	u = h
	v = k
	w = 2097
	x = l
	y = j
	goto a
dR:
	dm = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hI {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = hI + 1
dW:
	hJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hJ {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hJ + 1
dX:
	hK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hK {
		goto bn
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hL
	if hL != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bn:
	do = dn
	hM = b + 64
	hN = 2
	bj = dm
	goto dS
dT:
	nl = m.Env.PyObject_GetAttr(m, z, hS)
	a = m.M
	al = nl
	goto dU
dV:
	Y = m.Env.PyNumber_Remainder(m, al, i)
	a = m.M
	if Y == 0 {
		iO = al
		goto bo
	}
	hU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hU {
		goto bp
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hV
	if hV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bp:
	nm = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[27])))
	nn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if hX == 0 {
		goto dY
	}
	no = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, z, hW)
	a = m.M
	am = no
dZ:
	if am != 0 {
		goto d0
	}
	ab = i
	ac = 0
	ad = z
	ae = 2097
	af = l
	ag = j
	ah = Y
	goto f
bo:
	dz = i
	dA = 0
	dB = z
	dC = 2097
	dD = l
	dE = j
	dF = iO
	goto P
dY:
	np = m.Env.PyObject_GetAttr(m, z, hW)
	a = m.M
	am = np
	goto dZ
d0:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[28])))
	aB = m.Env.PyNumber_Power(m, nr, am, i)
	a = m.M
	if aB == 0 {
		hY = 0
		aG = i
		aH = hY
		aI = hY
		aJ = z
		aK = 2097
		aL = l
		aM = j
		aN = am
		aO = Y
		goto n
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hZ {
		goto bq
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h0
	if h0 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bq:
	h1 = 0
	aC = Fn574(m, Y, aB, h1)
	a = m.M
	if aC == 0 {
		aP = i
		aQ = h1
		aR = aB
		aS = z
		aT = 2097
		aU = l
		aV = j
		aW = Y
		goto k
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h2 {
		goto br
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h3
	if h3 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
br:
	h4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h4 {
		goto bs
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h5
	if h5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bs:
	an = m.Env.PyNumber_Remainder(m, aC, i)
	a = m.M
	if an == 0 {
		iO = aC
		goto bo
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h6 {
		goto bt
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h7
	if h7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bt:
	h8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h8 {
		goto bu
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h9
	if h9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bu:
	ns = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[27])))
	nt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if ib == 0 {
		goto d1
	}
	nu = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, l, ia)
	a = m.M
	aD = nu
d2:
	ic = 2098
	id = 0
	if aD != 0 {
		goto d3
	}
	n = i
	o = d
	p = b
	q = c
	r = id
	s = an
	t = f
	u = h
	v = k
	w = ic
	x = l
	y = j
	goto a
d1:
	nv = m.Env.PyObject_GetAttr(m, l, ia)
	a = m.M
	aD = nv
	goto d2
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	nw = m.G53
	ao = Fn400(m, nw, b+68, -2147483647)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ie {
		goto bv
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ig
	if ig != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bv:
	if ao == 0 {
		n = i
		o = d
		p = b
		q = c
		r = id
		s = an
		t = f
		u = h
		v = k
		w = ic
		x = l
		y = j
		goto a
	}
	ih = 2098
	ii = 0
	P = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	if P == 0 {
		dR = i
		dS = ii
		dT = ao
		dU = an
		dV = ih
		dW = l
		dX = j
		goto L
	}
	nx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(nx)+112))
	if dq == 0 {
		aP = i
		aQ = ii
		aR = ao
		aS = an
		aT = ih
		aU = l
		aV = j
		aW = P
		goto k
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ij {
		goto bw
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ik
	if ik != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bw:
	il = m.T0[dq].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if il != 0 {
		goto d4
	}
	Z = an
	aa = 0
d5:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bx
	}
	nA = m.G22
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = Fn441(m, iq, nB)
	a = m.M
	if nC != 0 {
		goto d6
	}
	ab = i
	ac = aa
	ad = Z
	ae = 2098
	af = l
	ag = j
	ah = P
	goto f
d4:
	dr = an
	ds = 0
	dt = il
	aE = dr
	im = ds
	bQ = dt
d7:
	Fn369(m, im)
	a = m.M
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[28])))
	du = m.Env.PyNumber_Power(m, aE, nz, i)
	a = m.M
	if du != 0 {
		goto d8
	}
	ab = i
	ac = bQ
	ad = aE
	ae = 2099
	af = l
	ag = j
	ah = P
	goto f
d9:
	Z = du
	aa = bQ
	goto d5
d8:
	in = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < in {
		goto by
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = io
	if io != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
by:
	ip = m.T0[dq].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if ip != 0 {
		dr = du
		ds = bQ
		dt = ip
		aE = dr
		im = ds
		bQ = dt
		goto d7
	}
	goto d9
bx:
	ir = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ir {
		goto bz
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = is
	if is != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bz:
	nD = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[26])))
	nE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if iu == 0 {
		goto ea
	}
	nF = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, l, it)
	a = m.M
	ap = nF
eb:
	if ap != 0 {
		goto ec
	}
	n = i
	o = d
	p = b
	q = c
	r = aa
	s = Z
	t = f
	u = h
	v = k
	w = 2100
	x = l
	y = j
	goto a
d6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
ea:
	nG = m.Env.PyObject_GetAttr(m, l, it)
	a = m.M
	ap = nG
	goto eb
ec:
	G = m.Env.PyNumber_Power(m, Z, ap, i)
	a = m.M
	if G == 0 {
		ab = i
		ac = aa
		ad = Z
		ae = 2100
		af = l
		ag = j
		ah = ap
		goto f
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iv {
		goto bA
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iw
	if iw != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bA:
	ix = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ix {
		goto bB
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iy
	if iy != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bB:
	iz = 2102
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[29])))
	V = Fn383(m, nI)
	a = m.M
	if V == 0 {
		n = i
		o = d
		p = b
		q = c
		r = aa
		s = G
		t = f
		u = h
		v = k
		w = iz
		x = l
		y = j
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nK = m.G17
	if nJ != nK {
		goto ed
	}
	iA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iA {
		aF = G
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = iA + 1
	aF = G
bC:
	nL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nM = m.G43
	if nL == nM {
		goto ee
	}
	iH = b + 64 | 4
	bk = V
	dx = 0
	iI = -2147483645
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	iJ = Fn400(m, bk, iH, iI)
	a = m.M
	Fn369(m, dx)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iK {
		goto bD
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iL
	if iL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bD:
	iM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iM {
		goto bE
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iN
	if iN != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bE:
	if iJ == 0 {
		n = i
		o = d
		p = b
		q = c
		r = aa
		s = G
		t = f
		u = h
		v = k
		w = iz
		x = l
		y = j
		goto a
	}
	b1 = i
	b2 = d
	b3 = b
	b4 = c
	b5 = aa
	b6 = iJ
	b7 = G
	b8 = f
	b9 = h
	ca = k
	cb = l
	cc = j
	goto G
ed:
	iB = m.Env.PyObject_Str(m, G)
	a = m.M
	if iB != 0 {
		aF = iB
		goto bC
	}
	iC = 0
	aG = i
	aH = aa
	aI = iC
	aJ = G
	aK = 2102
	aL = l
	aM = j
	aN = V
	aO = iC
	goto n
ee:
	dv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iD {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = iD + 1
eg:
	iE = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iE {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = iE + 1
eh:
	iF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iF {
		goto bF
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iG
	if iG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bF:
	iH = b + 64
	bk = dv
	dx = dw
	iI = 4
	goto ef
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	iY = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	iZ = m.Env.PyObject_VectorcallMethod(m, nU, b+64, int32(-2147483644), int32(0))
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i0 {
		goto bG
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i1
	if i1 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bG:
	i2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < i2 {
		goto bH
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i3
	if i3 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bH:
	i4 = 0
	if iZ != 0 {
		W = i4
		X = iZ
		goto d
	}
	B = i4
	C = 2039
	D = 0
	goto b
cP:
	if je == 0 {
		goto ei
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jf {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jf + 1
ej:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[12])))
	bv = Fn383(m, n2)
	a = m.M
	if bv != 0 {
		goto ek
	}
	dQ = 2045
	goto M
ei:
	if fv == 0 {
		goto el
	}
	n5 = m.G31
	js = base.B2i32(f == n5)
	goto aB
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	jg = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	jh = m.Env.PyObject_VectorcallMethod(m, n4, b+64, int32(-2147483644), int32(0))
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ji {
		goto bI
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jj
	if jj != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bI:
	jk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jk {
		goto bJ
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jl
	if jl != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bJ:
	jm = 0
	if jh != 0 {
		jI = jm
		jJ = jh
		goto aA
	}
	B = jm
	C = 2045
	D = 0
	goto b
el:
	jn = 0
	jo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if jn <= jo {
		js = jo
		goto aB
	}
	B = jn
	C = 2047
	D = 0
	goto b
cM:
	n8 = m.G31
	if h == n8 {
		goto bK
	}
	n9 = m.G30
	if h == n9 {
		goto bK
	}
	oa = m.G5
	if h != oa {
		goto em
	}
bK:
	ob = m.G31
	jz = base.B2i32(h == ob)
en:
	if jz == 0 {
		goto eo
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jA {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jA + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dM = 0
	jB = m.Env.PyObject_VectorcallMethod(m, od, b+64, int32(-2147483646), dM)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jC {
		goto bL
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jD
	if jD != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bL:
	if jB != 0 {
		W = dM
		X = jB
		goto d
	}
	B = dM
	C = 2050
	D = 0
	goto b
em:
	jx = 0
	jy = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jx <= jy {
		jz = jy
		goto en
	}
	B = jx
	C = 2049
	D = 0
	goto b
eo:
	jE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jE {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jE + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dN = 0
	jF = m.Env.PyObject_VectorcallMethod(m, of, b+64, int32(-2147483646), dN)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jG {
		goto bM
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jH
	if jH != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bM:
	if jF != 0 {
		W = dN
		X = jF
		goto d
	}
	B = dN
	C = 2051
	D = 0
	goto b
}
func Fn1867(m *base.Module, l0 int32) int32 {
	a := m.M
	var j1, b, j2, dz, j3, j4, j5, dA, dB, ck, cK, dC, dD, dE, dF, dG int32
	var dH, cL, j6, j7, j8, j9, cM, dI, cN, dJ, ka, dK, cO, kb, dL, kc int32
	var dM, dN, dO, dP, dQ, dR, dS, cP, v, bB, dT, dU, cQ, kd, ke, a1 int32
	var cl, aw, kf, kg, dV, dW, kh, dX, dY, cR, bC, ki, kj, cS, cm, cT int32
	var cU, cn, co, cV, cp, cW, cX, kk, kl, dZ, d0, cq, km, cr, d1, d2 int32
	var kn, d3, d4, ko, U, d5, kp, d6, kq, d7, kr, d8, ks, d9, kt, ea int32
	var ku, eb, kv, ec, ed, ee, cY, kw, kx, ky, ef, eg, kz, bD, bE, eh int32
	var ei, ej, ek, el, kA, em, kB, kC, kD, en, bF, eo, ep, eq, er, kE int32
	var kF, cZ, kG, kH, kI, es, et, eu, ev, ew, ex, ey, kJ, kK, kL, kM int32
	var kN, kO, c0, kP, kQ, kR, kS, c1, kT, kU, ez, kV, kW, K, c2, kX int32
	var kY, kZ, k0, k1, eA, k2, V, k3, ax, eB, k4, eC, a2, eD, k5, k6 int32
	var k7, eE, eF, eG, eH, eI, k8, J, eJ, eK, cs, eL, a3, eM, k9, la int32
	var lb, eN, eO, a4, eP, lc, ld, le, eQ, eR, eS, eT, c3, lf, lg, w int32
	var c4, eU, eV, a5, eW, a6, eX, lh, li, lj, eY, eZ, a7, e0, lk, ll int32
	var lm, e1, e2, a8, e3, ln, lo, lp, e4, e5, e6, e7, e8, lq, lr, ay int32
	var e9, ls, fa, a9, fb, lt, lu, lv, fc, fd, fe, ff, bG, lw, lx, ly int32
	var lz, lA, q, ct, fg, fh, fi, W, fj, ba, fk, lB, lC, lD, fl, fm int32
	var bb, fn, lE, lF, lG, fo, fp, bc, fq, lH, lI, lJ, fr, fs, bd, ft int32
	var lK, lL, lM, fu, fv, fw, fx, lN, lO, be, c5, lP, fy, lQ, az, fz int32
	var bf, fA, fB, fC, fD, fE, fF, fG, fH, lR, lS, lT, fI, fJ, fK, lU int32
	var lV, bg, c6, lW, c7, lX, lY, aA, fL, bh, fM, fN, fO, fP, fQ, bi int32
	var fR, lZ, l1, l2, fS, fT, fU, l3, l4, L, cu, l5, l6, aB, l7, l8 int32
	var bj, bk, fV, fW, fX, fY, bl, fZ, f0, f1, f2, l, f3, f4, f5, r int32
	var f6, f7, bH, x, f8, f9, ga, gb, l9, t, gc, gd, ma, mb, ge, gf int32
	var X, gg, gh, mc, md, me, c8, bI, mf, mg, mh, mi, N, mj, bJ, mk int32
	var ml, mm, gi, mn, mo, gj, gk, gl, gm, mp, mq, aC, mr, gn, gp, ms int32
	var mt, mu, gq, gr, gs, gt, gu, gv, gw, gx, mv, mw, O, bK, cv, mx int32
	var my, aD, mz, mA, bm, bn, gy, gz, gA, gB, bo, gC, gD, gE, gF, gG int32
	var n, gH, gI, gJ, gK, s, gL, gM, bL, y, c9, gN, gO, mB, u, gP int32
	var mC, mD, gQ, gR, Y, gS, gT, mE, mF, mG, da, bM, mH, mI, mJ, mK int32
	var P, mL, bN, mM, mN, mO, gU, mP, mQ, gV, gW, gX, gY, mR, mS, aE int32
	var mT, gZ, g0, mU, mV, mW, g1, g2, g3, g4, g5, g6, g7, g8, g9, cw int32
	var mX, ha, mY, mZ, c, Z, hb, hc, m0, m1, m2, m3, m4, m5, hd, m6 int32
	var m7, he, hf, hg, hh, m8, m9, na, hi, nb, nc, nd, ne, hj, cx, hk int32
	var aF, nf, ng, Q, I, hl, hm, hn, ho, hp, hq, nh, ni, nj, hr, hs int32
	var nk, nl, nm, db, bO, nn, no, np, nq, aG, nr, bP, aH, ht, hu, hv int32
	var hw, ns, nt, nu, hx, nv, nw, hy, hz, hA, hB, dc, bQ, nx, ny, aI int32
	var A, hC, hD, nz, nA, nB, hE, hF, nC, nD, nE, hG, hH, nF, nG, nH int32
	var hI, hJ, nI, nJ, nK, hK, hL, nL, nM, nN, dd, bR, nO, nP, nQ, nR int32
	var aJ, nS, bS, aK, hM, hN, hO, hP, nT, nU, nV, hQ, nW, nX, hR, hS int32
	var hT, hU, de, bp, nY, nZ, aa, R, hV, hW, n0, n1, n2, df, bT, n3 int32
	var n4, n5, n6, aL, n7, bU, aM, hX, hY, hZ, h0, n8, n9, oa, h1, ob int32
	var oc, h2, h3, h4, h5, h6, od, oe, of, aN, og, h7, h8, oh, oi, oj int32
	var h9, ia, ib, ic, id, cy, ok, ie, ol, om, d, S, ig, ih, on, oo int32
	var op, oq, or, os, ii, ot, ou, ij, ik, il, im, ov, ow, ox, in, oy int32
	var oz, oA, oB, io, cz, ip, bV, oC, oD, aO, T, iq, ir, oE, oF, oG int32
	var dg, is, oH, oI, oJ, bW, oK, oL, oM, oN, aP, oO, bX, aQ, it, iu int32
	var iv, iw, oP, oQ, oR, ix, oS, oT, iy, iz, iA, iB, dh, bY, oU, oV int32
	var aR, B, iC, iD, oW, oX, oY, iE, iF, oZ, o0, o1, iG, iH, o2, o3 int32
	var o4, iI, iJ, o5, o6, o7, di, iK, o8, o9, pa, bZ, pb, pc, pd, pe int32
	var aS, pf, b0, aT, iL, iM, iN, iO, pg, ph, pi, iP, pj, pk, iQ, iR int32
	var iS, iT, dj, b1, pl, pm, aU, ab, iU, iV, pn, po, pp, dk, b2, pq int32
	var pr, ps, pt, aV, pu, b3, aW, iW, iX, iY, iZ, pv, pw, px, i0, py int32
	var pz, i1, i2, i3, i4, i5, pA, pB, pC, aX, pD, i6, i7, pE, pF, pG int32
	var i8, i9, ja, jb, bq, jc, jd, pH, pI, pJ, je, jf, jg, jh, br, ji int32
	var dl, dm, dn, jj, jk, bs, do, dp, dq, dr, bt, bu, bv, bw, ac, ad int32
	var ae, af, ag, jl, jm, jn, jo, jp, cA, cB, cC, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, b4, b5, b6, b7, b8, b9, ca, cb, jz, ah, ai, aj int32
	var ak, jA, cc, cd, ce, cf, jB, al, am, an, ao, ap, aq, o, p, ds int32
	var g, h, i, j, k, jC, C, D, E, F, z, G, H, jD, jE, cD int32
	var cE, cF, cG, cH, cI, jF, jG, ar, as, at, au, av, jH, jI, bx, by int32
	var bz, bA, cg, ch, ci, cj, jJ, jK, aY, aZ, a0, jL, jM, jN, jO, jP int32
	var dt, du, jQ, jR, pK, pL, pM, dv, dw, jS, jT, jU, jV, e, f, pN int32
	var jW, pO, pP, dx, jX, cJ, pQ, jY, jZ, pR, pS, pT, pU, pV, pW, j0 int32
	var dy int32
	var pX, pY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ka, mj, mr, mL, mT, nr, nS, n7, og, oO, pf, pu, pD
	j1 = m.G0
	b = j1 - 256
	m.G0 = b
	j2 = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[30])))
	if dz == 0 {
		goto bj
	}
	if dz != l0 {
		goto bk
	}
	dy = 0
J:
	m.G0 = b + 256
	return dy
bj:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA + 1
bl:
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[30]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[31]))) = ck
	cK = 0
	if ck != 0 {
		goto bm
	}
	e = cK
	f = 1
a:
	pN = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[30])))
	if jW == 0 {
		goto bn
	}
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[31])))
	if e^1|base.B2i32(pP == 0) != 0 {
		cJ = jW
		goto bo
	}
	dx = m.G1
	Fn1884(m, dx+24238, f, dx+1201)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[30])))
	if jX == 0 {
		goto f
	}
	cJ = jX
bo:
	pQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[30]))) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jY {
		goto f
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jZ
	if jZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
f:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[30])))
	if pW != 0 {
		goto bp
	}
	j0 = -1
bq:
	dy = j0
	goto J
bk:
	j3 = m.G1
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+120173)
	a = m.M
	dy = -1
	goto J
bm:
	dC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dC + 1
br:
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[32]))) = dE
	if dE == 0 {
		e = cK
		f = 1
		goto a
	}
	dF = m.G1
	dG = m.Env.PyImport_AddModuleRef(m, dF+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[33]))) = dG
	if dG == 0 {
		e = cK
		f = 1
		goto a
	}
	dH = 0
	cL = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[30])))
	j7 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[32])))
	j8 = m.Env.PyObject_SetAttrString(m, j6, cL+106005, j7)
	a = m.M
	if !(dH <= j8) {
		e = dH
		f = 1
		goto a
	}
	j9 = m.G7
	cM = *(*int32)(unsafe.Add(a, uint32(j9)))
	if cM&-65536 == 51314688 {
		goto bs
	}
	dI = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cM) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cM)>>(uint(dI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN + 24243
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN + 61814
	dJ = b + 48
	ka = m.Env.PyOS_snprintf(m, dJ, int32(200), cN+92658, b+dI)
	a = m.M
	dK = 1
	cO = 0
	kb = m.Env.PyErr_WarnEx(m, cO, dJ, dK)
	a = m.M
	if kb < cO {
		e = cO
		f = dK
		goto a
	}
bs:
	dL = 0
	kc = m.G1
	dM = m.Env.PyTuple_New(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[34]))) = dM
	if dM == 0 {
		e = dL
		f = 1
		goto a
	}
	dN = 0
	dO = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, dO+125401, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[35]))) = dP
	if dP == 0 {
		e = dN
		f = 1
		goto a
	}
	dQ = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+125401, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[36]))) = dS
	if dS == 0 {
		e = dQ
		f = 1
		goto a
	}
	cP = 0
	v = m.Env.PyBytes_FromStringAndSize(m, cP, int32(3836))
	a = m.M
	if v == cP {
		e = cP
		f = 1
		goto a
	}
	bB = v + 16
	dT = 0
	dU = dT
	cQ = dT
bt:
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+281728+cQ))))
	a1 = dU
	cl = ke | 65280
	aw = cQ + 1
bu:
	if cl&1 == 0 {
		goto bv
	}
	kf = m.G1
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf+281728+aw))))
	*(*uint8)(unsafe.Add(a, uint32(bB+a1))) = uint8(kg)
	dV = 1
	cn = a1 + dV
	co = aw + dV
bw:
	if 3836 <= uint32(cn) {
		goto bx
	}
	if cl&512 == 0 {
		dU = cn
		cQ = co
		goto bt
	}
	a1 = cn
	cl = int32(uint32(cl) >> 1)
	aw = co
	goto bu
bx:
	if co != 1606 {
		goto by
	}
	cV = 0
	cp = cV
	cW = cV
	cX = cV
bz:
	kk = m.G1
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(kk+281296+cp))))
	dZ = kl & 1023
	d0 = 0
	cq = m.Env.PyUnicode_DecodeUTF8(m, bB+cW, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	if cq == d0 {
		cr = cq
		goto K
	}
	if uint32(cX) < 33 {
		cr = cq
		goto K
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cr = km
K:
	if cr != 0 {
		goto bA
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto v
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	e = 0
	f = 1
	goto a
bv:
	dW = aw + 2
	kh = m.G1
	dX = kh + 281728 + aw
	dY = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	cR = dY & 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dX+1))))
	if dY <= -1 {
		goto bB
	}
	cS = dW
	cm = bC
	cT = cR
L:
	cU = cm + 3
	if cU == 0 {
		goto bC
	}
	base.MemoryCopy(m, bB+a1, bB+(a1-(cT+cm))+-3, cU)
bC:
	cn = cU + a1
	co = cS
	goto bw
bB:
	if !(base.I32_extend8_s(bC) < 0) {
		cS = dW
		cm = bC & 31
		cT = bC<<2&384 + cR
		goto L
	}
	ki = m.G1
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki+281728+aw+2))))
	cS = aw + 3
	cm = kj
	cT = bC<<7&16256 + cR
	goto L
M:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = jU
	f = jV
	goto a
by:
	pK = m.G1
	pL = m.G6
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	m.Env.PyErr_SetString(m, pM, pK+90949)
	a = m.M
	dv = 0
	dw = 1
	jS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jS {
		e = dv
		f = dw
		goto a
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jT
	if jT != 0 {
		e = dv
		f = dw
		goto a
	}
	jU = dv
	jV = dw
	goto M
bD:
	ko = m.G1
	U = bB + d3
	d5 = m.Env.PyBytes_FromStringAndSize(m, U, int32(162))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[37]))) = d5
	if d5 == 0 {
		goto g
	}
	kp = m.G1
	d6 = m.Env.PyBytes_FromStringAndSize(m, U+162, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[38]))) = d6
	if d6 == 0 {
		goto g
	}
	kq = m.G1
	d7 = m.Env.PyBytes_FromStringAndSize(m, U+169, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[39]))) = d7
	if d7 == 0 {
		goto g
	}
	kr = m.G1
	d8 = m.Env.PyBytes_FromStringAndSize(m, U+174, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[40]))) = d8
	if d8 == 0 {
		goto g
	}
	ks = m.G1
	d9 = m.Env.PyBytes_FromStringAndSize(m, U+179, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[41]))) = d9
	if d9 == 0 {
		goto g
	}
	kt = m.G1
	ea = m.Env.PyBytes_FromStringAndSize(m, U+196, int32(94))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[42]))) = ea
	if ea == 0 {
		goto g
	}
	ku = m.G1
	eb = m.Env.PyBytes_FromStringAndSize(m, U+290, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[43]))) = eb
	if eb == 0 {
		goto g
	}
	kv = m.G1
	ec = m.Env.PyBytes_FromStringAndSize(m, U+297, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[44]))) = ec
	if ec == 0 {
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto N
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	cY = 140
bE:
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw+931444+cY)))
	ky = m.Env.PyObject_Hash(m, kx)
	a = m.M
	if ky == -1 {
		goto v
	}
	ef = cY + 4
	if ef != 604 {
		cY = ef
		goto bE
	}
	eg = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eg == 0 {
		goto s
	}
	kz = m.G1
	bD = m.Env.PyUnicode_FromStringAndSize(m, kz+114226, int32(9))
	a = m.M
	if bD == 0 {
		goto s
	}
	bE = m.Env.PyObject_GetItem(m, eg, bD)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eh {
		goto O
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ei
	if ei != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
O:
	if bE == 0 {
		goto s
	}
	ej = m.Env.PyObject_IsTrue(m, bE)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ek {
		goto P
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = el
	if el != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
P:
	if ej == -1 {
		goto s
	}
	kA = m.G1
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[45]))) = ej
bF:
	kD = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kD
	en = 1
	bF = m.Env.PyTuple_Pack(m, en, b)
	a = m.M
	if bF == 0 {
		goto bG
	}
	eo = m.G1
	ep = Fn1868(m, 0, eo+681296, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[46]))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eq {
		cZ = ep
		goto bH
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = er
	if er != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bI:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[46])))
	cZ = kF
bH:
	if cZ != 0 {
		es = cZ
		goto Q
	}
bG:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto bJ
	}
	e = 1
	f = en
	goto a
bA:
	kn = m.G1
	*(*int32)(unsafe.Add(a, uint32(kn+931444+cp+140))) = cr
	d3 = cW + dZ
	d4 = cX + 1
	if d4 != 108 {
		cp = cp + 4
		cW = d3
		cX = d4
		goto bz
	}
	goto bD
g:
	dt = 0
	du = 1
	jQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jQ {
		e = dt
		f = du
		goto a
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jR
	if jR == 0 {
		jU = dt
		jV = du
		goto M
	}
	e = dt
	f = du
	goto a
s:
	em = 1
	kB = m.G1
	*(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[45]))) = em
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto bF
	}
	e = 1
	f = em
	goto a
Q:
	et = m.G1
	eu = 0
	ev = Fn1868(m, es, et+681384, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[47]))) = ev
	if ev == eu {
		goto bK
	}
	ew = m.G1
	ex = 0
	ey = Fn1868(m, ex, ew+681404, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[48]))) = ey
	if ey != 0 {
		goto bL
	}
bK:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ != 0 {
		goto d
	}
bL:
	kK = m.Env.PyErr_Occurred(m)
	a = m.M
	if kK != 0 {
		goto d
	}
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL != 0 {
		goto d
	}
	kM = m.Env.PyErr_Occurred(m)
	a = m.M
	if kM != 0 {
		goto d
	}
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[49])))
	if kO == 0 {
		goto bM
	}
	c0 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[30])))
	kQ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[50])))
	kR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[51])))
	kS = m.Env.PyObject_SetAttr(m, kP, kQ, kR)
	a = m.M
	if kS < 0 {
		goto d
	}
bM:
	c1 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c1 == 0 {
		goto d
	}
	kT = m.G1
	kU = m.Env.PyDict_GetItemString(m, c1, kT+24243)
	a = m.M
	if kU != 0 {
		goto bN
	}
	ez = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[30])))
	kW = m.Env.PyDict_SetItemString(m, c1, ez+24243, kV)
	a = m.M
	if kW < 0 {
		goto d
	}
bN:
	K = m.G1
	c2 = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[52]))) = c2
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53]))) = c2
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54]))) = c2
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55]))) = K + 932012
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56]))) = K + 931976
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57]))) = K + 931968
	kX = Fn1869(m)
	a = m.M
	if kX < 0 {
		goto d
	}
	kY = Fn1870(m)
	a = m.M
	if kY < 0 {
		goto d
	}
	kZ = Fn1871(m)
	a = m.M
	if kZ < 0 {
		goto d
	}
	k0 = Fn1872(m)
	a = m.M
	if k0 < 0 {
		goto d
	}
	k1 = Fn1873(m)
	a = m.M
	if k1 < 0 {
		goto d
	}
	eA = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k2
	V = 1
	k3 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[59])))
	ax = Fn1874(m, k3, b+48, V)
	a = m.M
	if ax != 0 {
		goto bO
	}
	e = V
	f = 3
	goto a
bJ:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[46])))
	es = kI
	goto Q
d:
	jP = 1
	e = jP
	f = jP
	goto a
bO:
	eB = 3
	k4 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[58])))
	a2 = Fn1875(m, ax, eC)
	a = m.M
	if a2 == 0 {
		o = eB
		p = ax
		goto c
	}
	eD = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[31])))
	k7 = m.Env.PyDict_SetItem(m, k6, eC, a2)
	a = m.M
	if k7 < eD {
		cc = eB
		cd = a2
		ce = eD
		cf = ax
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eE {
		goto R
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eF
	if eF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
R:
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eG {
		goto S
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	eI = m.G1
	pX = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pX
	k8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[61])))
	J = Fn1874(m, k8, b+48, 2)
	a = m.M
	if J != 0 {
		goto bP
	}
	e = V
	f = 4
	goto a
t:
	if aZ == 0 {
		goto w
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jL {
		goto w
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jM
	if jM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	if a0 == 0 {
		e = V
		f = aY
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jN {
		e = V
		f = aY
		goto a
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jO
	if jO != 0 {
		e = V
		f = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	e = V
	f = aY
	goto a
x:
	jJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jJ {
		aY = cg
		aZ = ch
		a0 = cj
		goto t
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jK
	if jK != 0 {
		aY = cg
		aZ = ch
		a0 = cj
		goto t
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	aY = cg
	aZ = ch
	a0 = cj
	goto t
o:
	if bz == 0 {
		aY = bx
		aZ = by
		a0 = bA
		goto t
	}
	cg = bx
	ch = by
	ci = bz
	cj = bA
	goto x
p:
	if av == 0 {
		bx = ar
		by = as
		bz = at
		bA = au
		goto o
	}
	jH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jH {
		bx = ar
		by = as
		bz = at
		bA = au
		goto o
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jI
	if jI != 0 {
		bx = ar
		by = as
		bz = at
		bA = au
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bx = ar
	by = as
	bz = at
	bA = au
	goto o
T:
	jF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jF {
		ar = cD
		as = cF
		at = cG
		au = cH
		av = cI
		goto p
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jG
	if jG != 0 {
		ar = cD
		as = cF
		at = cG
		au = cH
		av = cI
		goto p
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	ar = cD
	as = cF
	at = cG
	au = cH
	av = cI
	goto p
e:
	jD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jD {
		goto U
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jE
	if jE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if D == 0 {
		ar = C
		as = E
		at = F
		au = G
		av = H
		goto p
	}
	cD = C
	cE = D
	cF = E
	cG = F
	cH = G
	cI = H
	goto T
b:
	jC = 0
	C = g
	D = jC
	E = h
	F = i
	z = j
	G = k
	H = jC
	goto e
c:
	ds = 0
	g = o
	h = ds
	i = ds
	j = p
	k = ds
	goto b
h:
	C = al
	D = am
	E = an
	F = ao
	z = ap
	G = aq
	H = 0
	goto e
n:
	jB = 0
	al = cc
	am = cd
	an = ce
	ao = jB
	ap = cf
	aq = jB
	goto h
bP:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[62])))
	cs = 4
	eL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[60])))
	a3 = Fn1875(m, J, eL)
	a = m.M
	if a3 == 0 {
		o = cs
		p = J
		goto c
	}
	eM = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[31])))
	lb = m.Env.PyDict_SetItem(m, la, eL, a3)
	a = m.M
	if lb < eM {
		ah = cs
		ai = a3
		aj = J
		ak = eM
		goto i
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eN {
		goto V
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eO
	if eO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
V:
	a4 = Fn1875(m, J, eK)
	a = m.M
	if a4 == 0 {
		o = cs
		p = J
		goto c
	}
	eP = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[31])))
	le = m.Env.PyDict_SetItem(m, ld, eK, a4)
	a = m.M
	if le < eP {
		cc = cs
		cd = a4
		ce = eP
		cf = J
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eQ {
		goto W
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eR
	if eR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
W:
	eS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eS {
		goto X
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eT
	if eT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	c3 = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lf
	pY = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = pY
	lg = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[65])))
	w = Fn1874(m, lg, b+48, 3)
	a = m.M
	if w != 0 {
		goto bQ
	}
	e = V
	f = 5
	goto a
i:
	jA = 0
	al = ah
	am = ai
	an = jA
	ao = jA
	ap = aj
	aq = ak
	goto h
bQ:
	c4 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[66])))
	eV = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[64])))
	a5 = 5
	eW = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[63])))
	a6 = Fn1875(m, w, eW)
	a = m.M
	if a6 == 0 {
		o = a5
		p = w
		goto c
	}
	eX = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[31])))
	lj = m.Env.PyDict_SetItem(m, li, eW, a6)
	a = m.M
	if lj < eX {
		ah = a5
		ai = a6
		aj = w
		ak = eX
		goto i
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eY {
		goto Y
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eZ
	if eZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
Y:
	a7 = Fn1875(m, w, eV)
	a = m.M
	if a7 == 0 {
		o = a5
		p = w
		goto c
	}
	e0 = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[31])))
	lm = m.Env.PyDict_SetItem(m, ll, eV, a7)
	a = m.M
	if lm < e0 {
		ah = a5
		ai = a7
		aj = w
		ak = e0
		goto i
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e1 {
		goto Z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e2
	if e2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Z:
	a8 = Fn1875(m, w, eU)
	a = m.M
	if a8 == 0 {
		o = a5
		p = w
		goto c
	}
	e3 = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[31])))
	lp = m.Env.PyDict_SetItem(m, lo, eU, a8)
	a = m.M
	if lp < e3 {
		cc = a5
		cd = a8
		ce = e3
		cf = w
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aa:
	e6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e6 {
		goto ab
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e7
	if e7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	e8 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[68])))
	ay = Fn1874(m, lr, b+48, 1)
	a = m.M
	if ay == 0 {
		e = 1
		f = 6
		goto a
	}
	e9 = 6
	ls = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[67])))
	a9 = Fn1875(m, ay, fa)
	a = m.M
	if a9 == 0 {
		o = e9
		p = ay
		goto c
	}
	fb = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[31])))
	lv = m.Env.PyDict_SetItem(m, lu, fa, a9)
	a = m.M
	if lv < fb {
		cc = e9
		cd = a9
		ce = fb
		cf = ay
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fc {
		goto ac
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fd
	if fd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ac:
	fe = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fe {
		goto ad
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ff
	if ff != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	bG = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[73])))
	q = Fn1874(m, lA, b+48, 4)
	a = m.M
	if q == 0 {
		e = 1
		f = 7
		goto a
	}
	ct = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[72])))
	fh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[71])))
	fi = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[70])))
	W = 7
	fj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[69])))
	ba = Fn1875(m, q, fj)
	a = m.M
	if ba == 0 {
		o = W
		p = q
		goto c
	}
	fk = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[31])))
	lD = m.Env.PyDict_SetItem(m, lC, fj, ba)
	a = m.M
	if lD < fk {
		ah = W
		ai = ba
		aj = q
		ak = fk
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fl {
		goto ae
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fm
	if fm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ae:
	bb = Fn1875(m, q, fi)
	a = m.M
	if bb == 0 {
		o = W
		p = q
		goto c
	}
	fn = 0
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[31])))
	lG = m.Env.PyDict_SetItem(m, lF, fi, bb)
	a = m.M
	if lG < fn {
		ah = W
		ai = bb
		aj = q
		ak = fn
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fo {
		goto af
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fp
	if fp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
af:
	bc = Fn1875(m, q, fh)
	a = m.M
	if bc == 0 {
		o = W
		p = q
		goto c
	}
	fq = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[31])))
	lJ = m.Env.PyDict_SetItem(m, lI, fh, bc)
	a = m.M
	if lJ < fq {
		ah = W
		ai = bc
		aj = q
		ak = fq
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fr {
		goto ag
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fs
	if fs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ag:
	bd = Fn1875(m, q, fg)
	a = m.M
	if bd == 0 {
		o = W
		p = q
		goto c
	}
	ft = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[31])))
	lM = m.Env.PyDict_SetItem(m, lL, fg, bd)
	a = m.M
	if lM < ft {
		cc = W
		cd = bd
		ce = ft
		cf = q
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fu {
		goto ah
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fv
	if fv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ah:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		goto ai
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[70])))
	be = Fn1876(m, lO)
	a = m.M
	if be == 0 {
		e = 1
		f = 9
		goto a
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c5
	lP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lP
	fy = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lQ
	az = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[75])))
	if az == c5 {
		fE = be
		goto bR
	}
	fz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fz {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fz + 1
bS:
	bf = m.Env.PyObject_Vectorcall(m, be, b+52, int32(-2147483647), az)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fA {
		goto aj
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fB
	if fB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aj:
	fC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fC {
		goto ak
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fD
	if fD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ak:
	if bf != 0 {
		goto bT
	}
	fE = 0
bR:
	fF = 0
	ar = 9
	as = fF
	at = c5
	au = fF
	av = fE
	goto p
bT:
	fG = 0
	fH = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[31])))
	lS = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[74])))
	lT = m.Env.PyDict_SetItem(m, lR, lS, bf)
	a = m.M
	if !(fG <= lT) {
		fI = 0
		g = 9
		h = fI
		i = fI
		j = bf
		k = fG
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fJ {
		goto al
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fK
	if fK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
al:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[70])))
	bg = Fn1876(m, lV)
	a = m.M
	if bg == 0 {
		e = 1
		f = 10
		goto a
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c6
	lW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lW
	c7 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lY
	aA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[78])))
	if aA == c6 {
		fQ = bg
		goto bU
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fL + 1
bV:
	bh = m.Env.PyObject_Vectorcall(m, bg, b+48|4, int32(-2147483647), aA)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fM {
		goto am
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fN
	if fN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
am:
	fO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fO {
		goto an
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fP
	if fP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
an:
	if bh != 0 {
		goto bW
	}
	fQ = 0
bU:
	bx = 10
	by = 0
	bz = fQ
	bA = c6
	goto o
bW:
	bi = 0
	fR = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[31])))
	l1 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[76])))
	l2 = m.Env.PyDict_SetItem(m, lZ, l1, bh)
	a = m.M
	if !(bi <= l2) {
		fS = 0
		g = 10
		h = fS
		i = fS
		j = bh
		k = bi
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fT {
		goto ao
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fU
	if fU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ao:
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[69])))
	L = Fn1876(m, l4)
	a = m.M
	if L == 0 {
		e = 1
		f = 13
		goto a
	}
	cu = 13
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[74])))
	aB = Fn1876(m, l6)
	a = m.M
	if aB == 0 {
		b9 = cu
		ca = L
		cb = bi
		goto q
	}
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[76])))
	bj = Fn1876(m, l8)
	a = m.M
	if bj != 0 {
		goto bX
	}
	g = cu
	h = 0
	i = aB
	j = L
	k = bi
	goto b
q:
	jz = 0
	g = b9
	h = jz
	i = jz
	j = ca
	k = cb
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	bk = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bk == 0 {
		b4 = cu
		b5 = bj
		b6 = aB
		b7 = L
		b8 = bi
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fV {
		goto ap
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fW
	if fW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ap:
	fX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fX {
		goto aq
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fY
	if fY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aq:
	bl = Fn1877(m, L, bk)
	a = m.M
	if bl == 0 {
		hl = cu
		hm = L
		hn = bi
		ho = bk
		goto ar
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto as
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	f1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f1 {
		goto at
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f2
	if f2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	l = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if l != 0 {
		goto bY
	}
	jw = bl
	jx = 0
bZ:
	jy = 0
	cD = 13
	cE = jw
	cF = jy
	cG = 0
	cH = jy
	cI = jx
	goto T
r:
	al = b4
	am = b5
	an = 0
	ao = b6
	ap = b7
	aq = b8
	goto h
au:
	C = 14
	D = x
	E = 0
	F = t
	z = r
	G = jv
	H = X
	goto e
av:
	b4 = jr
	b5 = js
	b6 = jt
	b7 = ju
	b8 = 0
	goto r
u:
	jq = 0
	g = cA
	h = cB
	i = jq
	j = cC
	k = jq
	goto b
aw:
	al = 18
	am = u
	an = Y
	ao = y
	ap = s
	aq = jp
	goto h
ax:
	jo = 0
	g = 23
	h = jo
	i = jo
	j = c
	k = jn
	goto b
ay:
	g = 23
	h = 0
	i = Z
	j = c
	k = jm
	goto b
j:
	jl = 0
	C = ac
	D = jl
	E = ad
	F = jl
	z = ae
	G = af
	H = ag
	goto e
k:
	g = bt
	h = bu
	i = bv
	j = bw
	k = 0
	goto b
y:
	g = do
	h = dp
	i = 0
	j = dq
	k = dr
	goto b
b0:
	hp = 0
	hq = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[79])))
	ni = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[80])))
	nj = m.Env.PyDict_SetItem(m, I, nh, ni)
	a = m.M
	if nj < hp {
		ac = aF
		ad = I
		ae = c
		af = hp
		ag = Q
		goto j
	}
	hr = 0
	hs = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[81])))
	nl = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[74])))
	nm = m.Env.PyDict_SetItem(m, I, nk, nl)
	a = m.M
	if nm < hr {
		ac = aF
		ad = I
		ae = c
		af = hr
		ag = Q
		goto j
	}
	db = 0
	bO = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[82])))
	no = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[83])))
	np = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[31])))
	nq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[84])))
	aG = Fn1881(m, bO+681200, db, nn, no, np, nq)
	a = m.M
	if aG == db {
		ac = aF
		ad = I
		ae = c
		af = db
		ag = Q
		goto j
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = I
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bP + 1
	if bP == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = Fn1883(m, Q, b+52, -2147483647)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ht {
		goto az
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hu
	if hu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	hv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hv {
		goto aA
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hw
	if hw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	if aH == 0 {
		o = aF
		p = c
		goto c
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nt = m.G9
	nu = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[85])))
	if ns != nt {
		goto b1
	}
	nv = m.Env.PyDict_SetItem(m, c, hx, aH)
	a = m.M
	hy = nv
b2:
	hz = 0
	if hy < hz {
		bt = aF
		bu = hz
		bv = aH
		bw = c
		goto k
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hA {
		goto aB
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hB
	if hB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aB:
	dc = 0
	bQ = 74
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[72])))
	aI = Fn1876(m, ny)
	a = m.M
	if aI == dc {
		cA = bQ
		cB = dc
		cC = c
		goto u
	}
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		do = bQ
		dp = dc
		dq = c
		dr = aI
		goto y
	}
	hC = 0
	hD = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[79])))
	nA = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[86])))
	nB = m.Env.PyDict_SetItem(m, A, nz, nA)
	a = m.M
	if nB < hC {
		bs = hC
		goto l
	}
	hE = 0
	hF = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[87])))
	nD = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[88])))
	nE = m.Env.PyDict_SetItem(m, A, nC, nD)
	a = m.M
	if nE < hE {
		bs = hE
		goto l
	}
	hG = 0
	hH = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[89])))
	nG = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[90])))
	nH = m.Env.PyDict_SetItem(m, A, nF, nG)
	a = m.M
	if nH < hG {
		bs = hG
		goto l
	}
	hI = 0
	hJ = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[91])))
	nJ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[92])))
	nK = m.Env.PyDict_SetItem(m, A, nI, nJ)
	a = m.M
	if nK < hI {
		bs = hI
		goto l
	}
	hK = 0
	hL = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[81])))
	nM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[76])))
	nN = m.Env.PyDict_SetItem(m, A, nL, nM)
	a = m.M
	if nN < hK {
		bs = hK
		goto l
	}
	dd = 0
	bR = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[93])))
	nP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[83])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[31])))
	nR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[94])))
	aJ = Fn1881(m, bR+681216, dd, nO, nP, nQ, nR)
	a = m.M
	if aJ == dd {
		bs = dd
		goto l
	}
	nS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = A
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bS + 1
	if bS == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = Fn1883(m, aI, b+52, -2147483647)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hM {
		goto aC
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hN
	if hN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aC:
	hO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hO {
		goto aD
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hP
	if hP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aD:
	if aK == 0 {
		o = bQ
		p = c
		goto c
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nU = m.G9
	nV = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[95])))
	if nT != nU {
		goto b3
	}
	nW = m.Env.PyDict_SetItem(m, c, hQ, aK)
	a = m.M
	hR = nW
b4:
	hS = 0
	if hR < hS {
		bt = bQ
		bu = hS
		bv = aK
		bw = c
		goto k
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hT {
		goto aE
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hU
	if hU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aE:
	de = 0
	bp = 94
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[58])))
	aa = Fn1876(m, nZ)
	a = m.M
	if aa == de {
		b9 = bp
		ca = c
		cb = de
		goto q
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		do = bp
		dp = aa
		dq = c
		dr = de
		goto y
	}
	hV = 0
	hW = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[81])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[96])))
	n2 = m.Env.PyDict_SetItem(m, R, n0, n1)
	a = m.M
	if n2 < hV {
		ac = bp
		ad = aa
		ae = c
		af = hV
		ag = R
		goto j
	}
	df = 0
	bT = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[97])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[83])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[31])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[98])))
	aL = Fn1881(m, bT+681232, df, n3, n4, n5, n6)
	a = m.M
	if aL == df {
		ac = bp
		ad = aa
		ae = c
		af = df
		ag = R
		goto j
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = R
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bU + 1
	if bU == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = Fn1883(m, aa, b+52, -2147483647)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hX {
		goto aF
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hY
	if hY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aF:
	hZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hZ {
		goto aG
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h0
	if h0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	if aM == 0 {
		o = bp
		p = c
		goto c
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n9 = m.G9
	oa = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[99])))
	if n8 != n9 {
		goto b5
	}
	ob = m.Env.PyDict_SetItem(m, c, h1, aM)
	a = m.M
	h2 = ob
b6:
	h3 = 0
	if h2 < h3 {
		bt = bp
		bu = h3
		bv = aM
		bw = c
		goto k
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h4 {
		goto aH
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h5
	if h5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aH:
	h6 = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[34])))
	oe = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[100])))
	of = m.G8
	aN = Fn1882(m, of, oe, od, c)
	a = m.M
	if aN != 0 {
		goto b7
	}
	jn = 0
	goto ax
ar:
	ac = hl
	ad = 0
	ae = hm
	af = hn
	ag = ho
	goto j
bY:
	f3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f3 {
		goto aI
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f4
	if f4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aI:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f5 + 1
b8:
	r = Fn1878(m, l)
	a = m.M
	if r == 0 {
		jw = l
		jx = l
		goto bZ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f6 {
		goto aJ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f7
	if f7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	bH = 13
	x = Fn1879(m, r)
	a = m.M
	if x == 0 {
		f8 = 0
		ac = bH
		ad = f8
		ae = r
		af = f8
		ag = l
		goto j
	}
	f9 = 0
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[101])))
	l9 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[83])))
	t = Fn1880(m, x, r, gb, gb, l9, f9)
	a = m.M
	if t == 0 {
		gc = 0
		C = bH
		D = x
		E = gc
		F = gc
		z = r
		G = f9
		H = l
		goto e
	}
	if r == l {
		goto b9
	}
	gd = 0
	ma = m.G1
	mb = m.Env.PyDict_SetItemString(m, t, ma+106098, l)
	a = m.M
	if !(gd <= mb) {
		C = bH
		D = x
		E = 0
		F = t
		z = r
		G = gd
		H = l
		goto e
	}
b9:
	ge = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ge {
		goto aK
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gf
	if gf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		b4 = 14
		b5 = x
		b6 = t
		b7 = r
		b8 = 0
		goto r
	}
	gg = 0
	gh = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[81])))
	md = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[102])))
	me = m.Env.PyDict_SetItem(m, X, mc, md)
	a = m.M
	if me < gg {
		jv = gg
		goto au
	}
	c8 = 0
	bI = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[103])))
	mg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[83])))
	mh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[31])))
	mi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[104])))
	N = Fn1881(m, bI+681168, c8, mf, mg, mh, mi)
	a = m.M
	if N == c8 {
		jv = c8
		goto au
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = X
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ + 1
	if bJ == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	mk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ml = m.G9
	mm = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[99])))
	if mk != ml {
		goto ca
	}
	mn = m.Env.PyDict_SetItem(m, t, gi, N)
	a = m.M
	gj = mn
cb:
	gk = 0
	if gk <= gj {
		goto cc
	}
	C = 14
	D = x
	E = N
	F = t
	z = r
	G = 0
	H = gk
	goto e
ca:
	mo = m.Env.PyObject_SetItem(m, t, gi, N)
	a = m.M
	gj = mo
	goto cb
cc:
	gl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gl {
		goto aL
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gm
	if gm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[101])))
	aC = Fn1882(m, x, mq, r, t)
	a = m.M
	if aC == 0 {
		jr = bH
		js = x
		jt = t
		ju = r
		goto av
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gn = 0
	gp = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[31])))
	mt = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[101])))
	mu = m.Env.PyDict_SetItem(m, ms, mt, aC)
	a = m.M
	if !(gn <= mu) {
		C = bH
		D = x
		E = aC
		F = t
		z = r
		G = 0
		H = gn
		goto e
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gq {
		goto aM
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gr
	if gr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aM:
	gs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[69])))
	O = Fn1876(m, mw)
	a = m.M
	if O == 0 {
		e = 1
		f = 17
		goto a
	}
	bK = 0
	cv = 17
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[74])))
	aD = Fn1876(m, my)
	a = m.M
	if aD == bK {
		b9 = cv
		ca = O
		cb = bK
		goto q
	}
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[76])))
	bm = Fn1876(m, mA)
	a = m.M
	if bm == 0 {
		ah = cv
		ai = aD
		aj = O
		ak = bK
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	bn = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bn == 0 {
		b4 = cv
		b5 = aD
		b6 = bm
		b7 = O
		b8 = bK
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gy {
		goto aQ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gz
	if gz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aQ:
	gA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gA {
		goto aR
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gB
	if gB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aR:
	bo = Fn1877(m, O, bn)
	a = m.M
	if bo == 0 {
		do = cv
		dp = bn
		dq = O
		dr = bK
		goto y
	}
	gC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gC {
		goto aS
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gD
	if gD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	gE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gE {
		goto aT
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gF
	if gF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	gG = 17
	n = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if n == 0 {
		gH = 0
		cg = gG
		ch = gH
		ci = bo
		cj = gH
		goto x
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gI {
		goto aU
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gJ
	if gJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aU:
	gK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gK {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gK + 1
cd:
	s = Fn1878(m, n)
	a = m.M
	if s == 0 {
		cg = gG
		ch = n
		ci = n
		cj = 0
		goto x
	}
	gL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gL {
		goto aV
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gM
	if gM != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aV:
	bL = 17
	y = Fn1879(m, s)
	a = m.M
	if y == 0 {
		cA = bL
		cB = n
		cC = s
		goto u
	}
	c9 = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[105])))
	mB = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[83])))
	u = Fn1880(m, y, s, gO, gO, mB, c9)
	a = m.M
	if u == c9 {
		g = bL
		h = n
		i = y
		j = s
		k = c9
		goto b
	}
	if s == n {
		goto ce
	}
	gP = 0
	mC = m.G1
	mD = m.Env.PyDict_SetItemString(m, u, mC+106098, n)
	a = m.M
	if mD < gP {
		al = bL
		am = u
		an = n
		ao = y
		ap = s
		aq = gP
		goto h
	}
ce:
	gQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gQ {
		goto aW
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gR
	if gR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		b4 = 18
		b5 = u
		b6 = y
		b7 = s
		b8 = 0
		goto r
	}
	gS = 0
	gT = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[81])))
	mF = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[106])))
	mG = m.Env.PyDict_SetItem(m, Y, mE, mF)
	a = m.M
	if mG < gS {
		jp = gS
		goto aw
	}
	da = 0
	bM = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[107])))
	mI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[83])))
	mJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[31])))
	mK = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[108])))
	P = Fn1881(m, bM+681184, da, mH, mI, mJ, mK)
	a = m.M
	if P == da {
		jp = da
		goto aw
	}
	mL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = Y
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	if bN == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	mM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mN = m.G9
	mO = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[109])))
	if mM != mN {
		goto cf
	}
	mP = m.Env.PyDict_SetItem(m, u, gU, P)
	a = m.M
	gV = mP
cg:
	gW = 0
	if gW <= gV {
		goto ch
	}
	C = 18
	D = u
	E = gW
	F = y
	z = s
	G = 0
	H = P
	goto e
cf:
	mQ = m.Env.PyObject_SetItem(m, u, gU, P)
	a = m.M
	gV = mQ
	goto cg
ch:
	gX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gX {
		goto aX
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gY
	if gY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aX:
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[105])))
	aE = Fn1882(m, y, mS, s, u)
	a = m.M
	if aE == 0 {
		jr = bL
		js = u
		jt = y
		ju = s
		goto av
	}
	mT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	gZ = 0
	g0 = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[31])))
	mV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[105])))
	mW = m.Env.PyDict_SetItem(m, mU, mV, aE)
	a = m.M
	if !(gZ <= mW) {
		C = bL
		D = u
		E = gZ
		F = y
		z = s
		G = 0
		H = aE
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g3 {
		goto aZ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g4
	if g4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	g5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g5 {
		goto a0
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g6
	if g6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a0:
	g7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a1:
	g9 = 0
	cw = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[34])))
	ha = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[100])))
	mY = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[83])))
	mZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[110])))
	c = Fn1880(m, g9, mX, ha, ha, mY, mZ)
	a = m.M
	if c == 0 {
		e = 1
		f = 23
		goto a
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		jn = g9
		goto ax
	}
	hb = 0
	hc = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[111])))
	m1 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[112])))
	m2 = m.Env.PyDict_SetItem(m, Z, m0, m1)
	a = m.M
	if m2 < hb {
		jm = hb
		goto ay
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m4 = m.G9
	m5 = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[113])))
	if m3 != m4 {
		goto ci
	}
	m6 = m.Env.PyDict_SetItem(m, c, hd, Z)
	a = m.M
	he = m6
cj:
	hf = 0
	if he < hf {
		jm = hf
		goto ay
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hg {
		goto a2
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hh
	if hh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a2:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = m.G9
	na = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[111])))
	if m8 != m9 {
		goto ck
	}
	nb = m.G5
	nc = m.Env.PyDict_SetItem(m, c, hi, nb)
	a = m.M
	hj = nc
cl:
	cx = 0
	if cx <= hj {
		goto cm
	}
	hk = 0
	g = 38
	h = hk
	i = hk
	j = c
	k = cx
	goto b
ci:
	m7 = m.Env.PyObject_SetItem(m, c, hd, Z)
	a = m.M
	he = m7
	goto cj
ck:
	nd = m.G5
	ne = m.Env.PyObject_SetItem(m, c, hi, nd)
	a = m.M
	hj = ne
	goto cl
cm:
	aF = 40
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[72])))
	Q = Fn1876(m, ng)
	a = m.M
	if Q == 0 {
		b9 = aF
		ca = c
		cb = cx
		goto q
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I != 0 {
		goto b0
	}
	hl = aF
	hm = c
	hn = cx
	ho = Q
	goto ar
b1:
	nw = m.Env.PyObject_SetItem(m, c, hx, aH)
	a = m.M
	hy = nw
	goto b2
l:
	al = bQ
	am = A
	an = bs
	ao = 0
	ap = c
	aq = aI
	goto h
b3:
	nX = m.Env.PyObject_SetItem(m, c, hQ, aK)
	a = m.M
	hR = nX
	goto b4
b5:
	oc = m.Env.PyObject_SetItem(m, c, h1, aM)
	a = m.M
	h2 = oc
	goto b6
b7:
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	h7 = 0
	h8 = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[31])))
	oi = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[100])))
	oj = m.Env.PyDict_SetItem(m, oh, oi, aN)
	a = m.M
	if !(h7 <= oj) {
		g = 23
		h = h7
		i = aN
		j = c
		k = 0
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h9 {
		goto a3
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ia
	if ia != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a3:
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ib {
		goto a4
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ic
	if ic != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	id = 0
	cy = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[34])))
	ie = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[114])))
	ol = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[83])))
	om = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[115])))
	d = Fn1880(m, id, ok, ie, ie, ol, om)
	a = m.M
	if d == 0 {
		e = 1
		f = 109
		goto a
	}
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		jj = id
		goto a5
	}
	ig = 0
	ih = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[116])))
	oo = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[117])))
	op = m.Env.PyDict_SetItem(m, S, on, oo)
	a = m.M
	if op < ig {
		dm = ig
		dn = S
		goto E
	}
	oq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	or = m.G9
	os = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[113])))
	if oq != or {
		goto cn
	}
	ot = m.Env.PyDict_SetItem(m, d, ii, S)
	a = m.M
	ij = ot
co:
	ik = 0
	if ij < ik {
		dm = ik
		dn = S
		goto E
	}
	il = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < il {
		goto a6
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = im
	if im != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a6:
	ov = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ow = m.G9
	ox = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[116])))
	if ov != ow {
		goto cp
	}
	oy = m.G5
	oz = m.Env.PyDict_SetItem(m, d, in, oy)
	a = m.M
	io = oz
cq:
	cz = 0
	if cz <= io {
		goto cr
	}
	ip = 0
	g = 124
	h = ip
	i = ip
	j = d
	k = cz
	goto b
a5:
	jk = 0
	g = 109
	h = jk
	i = jk
	j = d
	k = jj
	goto b
E:
	g = 109
	h = dm
	i = dn
	j = d
	k = 0
	goto b
cn:
	ou = m.Env.PyObject_SetItem(m, d, ii, S)
	a = m.M
	ij = ou
	goto co
cp:
	oA = m.G5
	oB = m.Env.PyObject_SetItem(m, d, in, oA)
	a = m.M
	io = oB
	goto cq
cr:
	bV = 126
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[72])))
	aO = Fn1876(m, oD)
	a = m.M
	if aO == 0 {
		b9 = bV
		ca = d
		cb = cz
		goto q
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		ah = bV
		ai = aO
		aj = d
		ak = cz
		goto i
	}
	iq = 0
	ir = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[79])))
	oF = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[118])))
	oG = m.Env.PyDict_SetItem(m, T, oE, oF)
	a = m.M
	if oG < iq {
		dl = iq
		goto F
	}
	dg = 0
	is = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[81])))
	oI = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[74])))
	oJ = m.Env.PyDict_SetItem(m, T, oH, oI)
	a = m.M
	if oJ < dg {
		dl = dg
		goto F
	}
	bW = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[119])))
	oL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[83])))
	oM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[31])))
	oN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[120])))
	aP = Fn1881(m, bW+681248, 8, oK, oL, oM, oN)
	a = m.M
	if aP == 0 {
		dl = dg
		goto F
	}
	oO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = T
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bX + 1
	if bX == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = Fn1883(m, aO, b+52, -2147483647)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < it {
		goto a7
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iu
	if iu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a7:
	iv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iv {
		goto a8
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iw
	if iw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a8:
	if aQ == 0 {
		o = bV
		p = d
		goto c
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oQ = m.G9
	oR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[121])))
	if oP != oQ {
		goto cs
	}
	oS = m.Env.PyDict_SetItem(m, d, ix, aQ)
	a = m.M
	iy = oS
ct:
	iz = 0
	if iy < iz {
		bt = bV
		bu = iz
		bv = aQ
		bw = d
		goto k
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iA {
		goto a9
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iB
	if iB != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a9:
	dh = 0
	bY = 167
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[72])))
	aR = Fn1876(m, oV)
	a = m.M
	if aR == dh {
		cA = bY
		cB = dh
		cC = d
		goto u
	}
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto cu
	}
	ac = bY
	ad = dh
	ae = d
	af = 0
	ag = aR
	goto j
F:
	al = bV
	am = aO
	an = dl
	ao = 0
	ap = d
	aq = T
	goto h
cs:
	oT = m.Env.PyObject_SetItem(m, d, ix, aQ)
	a = m.M
	iy = oT
	goto ct
cu:
	iC = 0
	iD = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[79])))
	oX = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[122])))
	oY = m.Env.PyDict_SetItem(m, B, oW, oX)
	a = m.M
	if oY < iC {
		br = iC
		goto m
	}
	iE = 0
	iF = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[87])))
	o0 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[88])))
	o1 = m.Env.PyDict_SetItem(m, B, oZ, o0)
	a = m.M
	if o1 < iE {
		br = iE
		goto m
	}
	iG = 0
	iH = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[89])))
	o3 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[90])))
	o4 = m.Env.PyDict_SetItem(m, B, o2, o3)
	a = m.M
	if o4 < iG {
		br = iG
		goto m
	}
	iI = 0
	iJ = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[91])))
	o6 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[92])))
	o7 = m.Env.PyDict_SetItem(m, B, o5, o6)
	a = m.M
	if o7 < iI {
		br = iI
		goto m
	}
	di = 0
	iK = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[81])))
	o9 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[76])))
	pa = m.Env.PyDict_SetItem(m, B, o8, o9)
	a = m.M
	if pa < di {
		br = di
		goto m
	}
	bZ = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[123])))
	pc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[83])))
	pd = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31])))
	pe = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[124])))
	aS = Fn1881(m, bZ+681264, 8, pb, pc, pd, pe)
	a = m.M
	if aS == 0 {
		br = di
		goto m
	}
	pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = B
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
	if b0 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = Fn1883(m, aR, b+52, -2147483647)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iL {
		goto ba
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iM
	if iM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ba:
	iN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iN {
		goto bb
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iO
	if iO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bb:
	if aT == 0 {
		o = bY
		p = d
		goto c
	}
	pg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ph = m.G9
	pi = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[125])))
	if pg != ph {
		goto cv
	}
	pj = m.Env.PyDict_SetItem(m, d, iP, aT)
	a = m.M
	iQ = pj
cw:
	iR = 0
	if iQ < iR {
		bt = bY
		bu = iR
		bv = aT
		bw = d
		goto k
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iS {
		goto bc
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iT
	if iT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	dj = 0
	b1 = 186
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[58])))
	aU = Fn1876(m, pm)
	a = m.M
	if aU == dj {
		cA = b1
		cB = dj
		cC = d
		goto u
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab != 0 {
		goto cx
	}
	g = b1
	h = dj
	i = 0
	j = d
	k = aU
	goto b
m:
	ji = 0
	C = bY
	D = ji
	E = B
	F = br
	z = d
	G = ji
	H = aR
	goto e
cv:
	pk = m.Env.PyObject_SetItem(m, d, iP, aT)
	a = m.M
	iQ = pk
	goto cw
cx:
	iU = 0
	iV = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[81])))
	po = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[126])))
	pp = m.Env.PyDict_SetItem(m, ab, pn, po)
	a = m.M
	if pp < iU {
		jh = iU
		goto bd
	}
	dk = 0
	b2 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[127])))
	pr = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[83])))
	ps = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[31])))
	pt = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[128])))
	aV = Fn1881(m, b2+681280, dk, pq, pr, ps, pt)
	a = m.M
	if aV == dk {
		jh = dk
		goto bd
	}
	pu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = ab
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3 + 1
	if b3 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = Fn1883(m, aU, b+52, -2147483647)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iW {
		goto be
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iX
	if iX != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
be:
	iY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iY {
		goto bf
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iZ
	if iZ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bf:
	if aW == 0 {
		o = b1
		p = d
		goto c
	}
	pv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pw = m.G9
	px = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[109])))
	if pv != pw {
		goto cy
	}
	py = m.Env.PyDict_SetItem(m, d, i0, aW)
	a = m.M
	i1 = py
cz:
	i2 = 0
	if i1 < i2 {
		bt = b1
		bu = i2
		bv = aW
		bw = d
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i3 {
		goto bg
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i4
	if i4 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bg:
	i5 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[34])))
	pB = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[114])))
	pC = m.G8
	aX = Fn1882(m, pC, pB, pA, d)
	a = m.M
	if aX != 0 {
		goto cA
	}
	jj = 0
	goto a5
bd:
	al = b1
	am = ab
	an = jh
	ao = 0
	ap = d
	aq = aU
	goto h
cy:
	pz = m.Env.PyObject_SetItem(m, d, i0, aW)
	a = m.M
	i1 = pz
	goto cz
cA:
	pD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	i6 = 0
	i7 = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[31])))
	pF = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[114])))
	pG = m.Env.PyDict_SetItem(m, pE, pF, aX)
	a = m.M
	if pG < i6 {
		dm = i6
		dn = aX
		goto E
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i8 {
		goto bh
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i9
	if i9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bh:
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ja {
		goto bi
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jb
	if jb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bi:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		goto d
	}
	jc = 0
	jd = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[31])))
	pI = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[129])))
	pJ = m.Env.PyDict_SetItem(m, pH, pI, bq)
	a = m.M
	if !(jc <= pJ) {
		je = 0
		g = 1
		h = je
		i = je
		j = bq
		k = jc
		goto b
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jf {
		goto f
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jg
	if jg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto f
bn:
	pR = m.Env.PyErr_Occurred(m)
	a = m.M
	if pR != 0 {
		goto f
	}
	pS = m.G1
	pT = m.G3
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	m.Env.PyErr_SetString(m, pU, pS+24238)
	a = m.M
	goto f
bp:
	j0 = 0
	goto bq
}
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, jD, b, c, jE, jF, dK, jG, jH, jI, jJ, cI, aA, jK, dL, cJ int32
	var dM, cK, dN, jL, aM, aN, aO, jM, ag, dO, jN, jO, jP, dP, jQ, jR int32
	var jS, aP, dQ, dR, dS, dT, dU, bP, dV, dW, dX, dY, dZ, cL, d0, d1 int32
	var ah, ai, aj, jT, bQ, d2, jU, jV, jW, jX, d3, jY, d4, jZ, j0, V int32
	var j1, d5, j2, d6, j3, j4, d7, cM, j5, j6, j7, j8, cN, cO, cP, cQ int32
	var d8, d9, cR, cS, cT, ea, eb, ec, ed, aB, j9, ka, kb, kc, kd, ke int32
	var ee, ef, kf, kg, bd, eg, eh, ei, ej, ek, kh, be, bf, bg, bR, el int32
	var em, N, n, o, p, en, eo, ki, kj, s, ep, eq, er, kk, kl, es int32
	var et, bS, eu, km, ev, bT, ew, ex, bh, kn, ko, kp, kq, ey, ez, eA int32
	var kr, ks, kt, bi, eB, bj, eC, bk, bl, eD, E, bU, eE, eF, cU, ku int32
	var cV, aQ, bm, eG, eH, eI, kv, eJ, eK, kw, kx, ky, kz, kA, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, ak, bn, bo, cW, eU, kB, O, eV, kC int32
	var kD, eW, kE, kF, eX, eY, eZ, e0, e1, kG, e2, kH, bp, kI, kJ, kK int32
	var cX, bq, kL, kM, aR, e3, e4, bV, kN, kO, aS, e5, e6, e7, e8, cY int32
	var e9, fa, fb, fc, kP, al, fd, kQ, kR, kS, fe, aT, kT, kU, ff, cZ int32
	var br, kV, kW, aU, fg, fh, fi, fj, fk, fl, fm, fn, fo, kX, bW, fp int32
	var fq, c0, aV, aW, aX, fr, fs, ft, fu, fv, fw, fx, fy, fz, kY, c1 int32
	var kZ, bs, fA, fB, k0, k1, k2, c2, aC, k3, fC, k4, fD, k5, k6, P int32
	var fE, fF, fG, fH, k7, k8, bX, bY, fI, fJ, fK, fL, fM, bt, aY, fN int32
	var k9, L, fO, fP, fQ, fR, fS, la, aD, lb, am, lc, c3, ld, le, lf int32
	var c4, lg, lh, li, fT, lj, fU, W, lk, ll, lm, ln, lo, c5, fV, fW int32
	var fX, aE, lp, lq, lr, ls, lt, lu, c6, c7, aZ, bZ, fY, lv, fZ, f0 int32
	var f1, i, j, k, l, b0, f2, f3, f, y, g, h, f4, b1, f5, f6 int32
	var f7, b2, f8, f9, ga, b3, gb, gc, gd, ge, lw, aF, an, lx, gf, ly int32
	var lz, lA, lB, lC, c8, gg, c9, gh, lD, gi, da, gj, lE, lF, db, gk int32
	var dc, gl, gm, ao, gn, lG, lH, lI, gp, lJ, gq, gr, gs, lK, lL, lM int32
	var lN, lO, b4, gt, gu, gv, gw, gx, lP, dd, aG, lQ, gy, de, gz, df int32
	var gA, lR, gB, lS, ap, gC, lT, lU, lV, gD, gE, lW, lX, bu, gF, gG int32
	var gH, gI, dg, gJ, lY, dh, lZ, bv, gK, gL, l3, l4, l5, di, aq, l6 int32
	var l7, b5, b6, gM, gN, gO, gP, bw, gQ, a0, gR, l8, l9, aH, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, ma, b7, bx, mb, X, mc, md, Y, me int32
	var mf, b8, dj, g1, g2, g3, g4, by, g5, dk, g6, bz, g7, g8, g9, ha int32
	var hb, hc, hd, mg, bA, he, mh, mi, mj, hf, b9, mk, ml, bB, hg, hh int32
	var hi, dl, hj, hk, mm, ca, cb, cc, ar, bC, hl, hm, hn, cd, ho, hp int32
	var hq, ce, hr, hs, ht, mn, hu, mo, hv, mp, mq, mr, ms, mt, mu, mv int32
	var mw, mx, my, bD, bE, bF, aI, cf, hw, dm, dn, do, bG, Z, hx, hy int32
	var hz, hA, mz, mA, mB, mC, mD, dp, hB, hC, mE, dq, mF, mG, mH, mI int32
	var mJ, hD, mK, mL, mM, mN, aJ, hE, hF, hG, hH, hI, hJ, dr, mO, mP int32
	var mQ, ds, dt, du, cg, hK, hL, hM, ch, hN, hO, hP, ci, hQ, hR, a1 int32
	var a2, a3, aa, ab, ac, ad, cj, hS, hT, F, Q, q, G, H, as, I int32
	var J, hU, ck, hV, hW, hX, cl, hY, hZ, h0, dv, mR, aK, at, mS, h1 int32
	var mT, mU, mV, mW, mX, dw, h2, dx, h3, mY, h4, dy, h5, mZ, m0, dz int32
	var h6, h7, cm, h8, h9, ia, cn, m1, co, cp, ib, ic, id, ie, ig, ih int32
	var R, e, K, S, T, U, ii, ij, m2, dA, m3, bH, ik, il, m4, m5 int32
	var m6, dB, au, m7, m8, cq, cr, im, in, io, ip, a4, bI, iq, ir, is int32
	var a5, it, iu, iv, iw, ix, iy, m9, iz, iA, iB, iC, na, nb, nc, nd int32
	var dC, iD, ne, dD, nf, bJ, iE, iF, ng, nh, ni, dE, a6, iG, nj, iH int32
	var iI, iJ, cs, nk, ct, cu, iK, iL, iM, iN, iO, iP, z, d, v, A int32
	var B, C, D, a7, a8, cv, iQ, iR, iS, cw, iT, iU, iV, ae, bK, nl int32
	var iW, iX, dF, iY, bL, iZ, dG, i0, a9, dH, bM, dI, i1, i2, i3, i4 int32
	var cx, i5, i6, i7, i8, i9, ja, ba, cy, cz, nm, nn, cA, jb, jc, jd int32
	var je, jf, jg, bN, av, af, aw, bO, ax, ay, az, jh, cB, ji, jj, jk int32
	var jl, jm, jn, t, w, r, x, cC, jo, jp, cD, jq, jr, cE, js, jt int32
	var cF, ju, jv, cG, jw, jx, cH, jy, jz, no, jA, aL, bb, bc, np, jB int32
	var jC int32
	var dJ int64
	_, _, _, _, _, _, _, _, _, _, _ = jP, jW, kq, kt, ky, kS, lI, lM, lV, mj, nn
	u = 0
	jD = m.G0
	b = jD - 224
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jE {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	case 4:
		goto bz
	default:
		jB = b
		jC = u
	}
bA:
	m.G0 = jB + 224
	return jC
h:
	np = *(*int32)(unsafe.Add(a, uint32(bc)+220))
	jB = bc
	jC = np
	goto bA
e:
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = -1
	Fn8606(m, aL)
	a = m.M
	bc = bb
	goto h
b:
	cC = *(*int32)(unsafe.Add(a, uint32(r)+216))
	if cC == 0 {
		goto u
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jo {
		goto u
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jp
	if jp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
u:
	cD = *(*int32)(unsafe.Add(a, uint32(r)+212))
	if cD == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
v:
	cE = *(*int32)(unsafe.Add(a, uint32(r)+208))
	if cE == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(r)+204))
	if cF == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
x:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+200))
	if cG == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cH == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
z:
	no = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if no == 0 {
		aL = t
		bb = r
		goto e
	}
	jA = m.G1
	Fn8720(m)
	a = m.M
	Fn8595(m, jA+87276, x, jA+1148)
	a = m.M
	aL = t
	bb = r
	goto e
i:
	jh = *(*int32)(unsafe.Add(a, uint32(af)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bO
	if cB == 0 {
		goto A
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ji {
		goto A
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jj
	if jj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
A:
	if ay == 0 {
		goto B
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jk {
		goto B
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jl
	if jl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if az == 0 {
		t = av
		w = af
		r = aw
		x = ax
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jm {
		t = av
		w = af
		r = aw
		x = ax
		goto b
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jn
	if jn != 0 {
		t = av
		w = af
		r = aw
		x = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	t = av
	w = af
	r = aw
	x = ax
	goto b
c:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = a8
	cv = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if cv == a8 {
		goto C
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iQ {
		goto C
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iR
	if iR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
C:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = iS
	cw = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if cw == iS {
		goto D
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iT {
		goto D
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iU
	if iU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
D:
	iV = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(iV)))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(iV))) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bK
	if ae == bK {
		goto bB
	}
	nl = m.G5
	if ae != nl {
		goto bC
	}
bB:
	if ae == 0 {
		goto E
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iW {
		goto E
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iX
	if iX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	i0 = 0
	a9 = i0
	dH = bK
	bM = i0
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = dH
	Fn8702(m, a7, d+188, d+192, d+196)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < i1 {
		goto ar
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = i2
	if i2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ar:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = dH
	if cx == i3 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
F:
	if bM == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
G:
	if a9 == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
H:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+196))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+188))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if cz == 0 {
		goto as
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if nm == ba {
		goto as
	}
	nn = m.Env.PyException_SetTraceback(m, cz, ba)
	a = m.M
as:
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	*(*int32)(unsafe.Add(a, uint32(a7)+88)) = cz
	if cA == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
I:
	if cy == 0 {
		goto J
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jd {
		goto J
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = je
	if je != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
J:
	if ba == 0 {
		goto K
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jf {
		goto K
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jg
	if jg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
K:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = bN
	av = z
	af = a7
	aw = d
	bO = A
	ax = B
	ay = C
	az = D
	goto i
n:
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	cs = *(*int32)(unsafe.Add(a, uint32(iJ)))
	nk = *(*int32)(unsafe.Add(a, uint32(q)+192))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = nk
	ct = *(*int32)(unsafe.Add(a, uint32(q)+188))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+196))
	if cs == 0 {
		goto L
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iK {
		goto L
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iL
	if iL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
L:
	if cu == 0 {
		goto M
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iM {
		goto M
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iN
	if iN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
M:
	if ct == 0 {
		z = F
		d = q
		v = G
		A = H
		B = as
		C = I
		D = J
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iO {
		z = F
		d = q
		v = G
		A = H
		B = as
		C = I
		D = J
		goto c
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iP
	if iP != 0 {
		z = F
		d = q
		v = G
		A = H
		B = as
		C = I
		D = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	z = F
	d = q
	v = G
	A = H
	B = as
	C = I
	D = J
	goto c
j:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ii
	ij = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[130])))
	dA = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[131])))
	m3 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, m2, dA, m3)
	a = m.M
	if bH == ii {
		goto bE
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ik {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ik + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = bH
	au = bH
bG:
	m7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m8 = m.G43
	if m7 == m8 {
		goto bH
	}
	a4 = 0
	bI = au
	iq = e + 164
	ir = -2147483648
bI:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = is
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = a4
	a5 = Fn8592(m, bI, iq, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = a5
	if a4 == is {
		goto N
	}
	it = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < it {
		goto N
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iu
	if iu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = 0
	iv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iv {
		goto at
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = iw
	if iw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
at:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = ix
	iy = 90
	if a5 == ix {
		z = R
		d = e
		v = K
		A = S
		B = iy
		C = T
		D = U
		goto c
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iz = m.Env.PyObject_IsInstance(m, m9, a5)
	a = m.M
	if iz == -1 {
		z = R
		d = e
		v = K
		A = S
		B = iy
		C = T
		D = U
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iA {
		goto au
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iB
	if iB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = iC
	if iz == iC {
		goto bJ
	}
	na = m.Env.PyThreadState_Get(m)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(e)+212))
	nc = *(*int32)(unsafe.Add(a, uint32(e)+208))
	nd = *(*int32)(unsafe.Add(a, uint32(e)+204))
	Fn8623(m, na, nb, nc, nd)
	a = m.M
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = dC
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = dC
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = dC
	z = R
	d = e
	v = K
	A = S
	B = 91
	C = T
	D = U
	goto c
k:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(q)+200)) = hU
	ck = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if ck == hU {
		goto O
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hV {
		goto O
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hW
	if hW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
O:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = hX
	cl = *(*int32)(unsafe.Add(a, uint32(q)+216))
	if cl == hX {
		goto P
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hY {
		goto P
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hZ
	if hZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
P:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+216)) = h0
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	mR = m.G73
	if dv == h0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	at = *(*int32)(unsafe.Add(a, uint32(mR)))
	if aK != at {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = 0
	cm = dv
bL:
	h8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h8 {
		goto Q
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = h9
	if h9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
Q:
	ia = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(ia)))
	m1 = *(*int32)(unsafe.Add(a, uint32(q)+192))
	*(*int32)(unsafe.Add(a, uint32(ia))) = m1
	co = *(*int32)(unsafe.Add(a, uint32(q)+188))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+196))
	if cn == 0 {
		goto R
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ib {
		goto R
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ic
	if ic != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
R:
	if cp == 0 {
		goto S
	}
	id = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < id {
		goto S
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ie
	if ie != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
S:
	if co == 0 {
		R = F
		e = q
		K = G
		S = H
		T = I
		U = J
		goto j
	}
	ig = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ig {
		R = F
		e = q
		K = G
		S = H
		T = I
		U = J
		goto j
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ih
	if ih != 0 {
		R = F
		e = q
		K = G
		S = H
		T = I
		U = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	R = F
	e = q
	K = G
	S = H
	T = I
	U = J
	goto j
f:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cj == 0 {
		F = l0
		Q = l1
		q = b
		G = c
		H = aa
		as = ab
		I = ac
		J = ad
		goto k
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hS {
		F = l0
		Q = l1
		q = b
		G = c
		H = aa
		as = ab
		I = ac
		J = ad
		goto k
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hT
	if hT != 0 {
		F = l0
		Q = l1
		q = b
		G = c
		H = aa
		as = ab
		I = ac
		J = ad
		goto k
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	F = l0
	Q = l1
	q = b
	G = c
	H = aa
	as = ab
	I = ac
	J = ad
	goto k
g:
	aa = a1
	ab = 85
	ac = a2
	ad = a3
	goto f
T:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cg == 0 {
		goto U
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hK {
		goto U
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hL
	if hL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
U:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hM
	ch = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ch == hM {
		goto V
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hN {
		goto V
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hO
	if hO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
V:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hP
	ci = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ci == hP {
		goto W
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hQ {
		goto W
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hR
	if hR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	R = l0
	e = b
	K = c
	S = ds
	T = dt
	U = du
	goto j
bM:
	Fn8579(m, dm)
	a = m.M
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dr
	Fn8579(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dr
	Fn8579(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dr
	mO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8703(m, l1, mO, mP, mQ)
	a = m.M
	ds = bD
	dt = bE
	du = bF
	goto T
av:
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hI {
		aa = f
		ab = b7
		ac = g
		ad = h
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hJ
	if hJ != 0 {
		aa = f
		ab = b7
		ac = g
		ad = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aa = f
	ab = b7
	ac = g
	ad = h
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	hE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hE {
		goto aw
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hF
	if hF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aw:
	if aJ == 0 {
		a1 = ca
		a2 = cb
		a3 = cc
		goto g
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hG {
		goto ax
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hH
	if hH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ds = ca
	dt = cb
	du = cc
	goto T
bN:
	mI = m.G1
	mJ = m.Env.Py_EnterRecursiveCall(m, mI+19531)
	a = m.M
	if mJ != 0 {
		goto ay
	}
	hD = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, ar, hu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hD != 0 {
		aJ = hD
		goto X
	}
	mK = m.Env.PyErr_Occurred(m)
	a = m.M
	if mK != 0 {
		goto ay
	}
	mL = m.G1
	mM = m.G12
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	m.Env.PyErr_SetString(m, mN, mL+56327)
	a = m.M
ay:
	aJ = 0
	goto X
o:
	cf = 0
	Fn8579(m, cf)
	a = m.M
	Fn8579(m, cf)
	a = m.M
	Fn8579(m, cf)
	a = m.M
	hw = m.G1
	Fn8595(m, hw+87250, 86, hw+1148)
	a = m.M
	Fn8702(m, l1, b+216, b+184, b+200)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	bG = m.Env.PyTuple_FromArray(m, b+160, int32(3))
	a = m.M
	if bG == cf {
		goto Y
	}
	Z = Fn8630(m, aI, bG)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hx {
		goto az
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hy
	if hy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	hz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hz {
		goto aA
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hA
	if hA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aA:
	if Z == 0 {
		goto Y
	}
	mz = m.G31
	if Z == mz {
		goto aB
	}
	mA = m.G30
	if Z == mA {
		goto aB
	}
	mB = m.G5
	if Z != mB {
		goto bO
	}
aB:
	mC = m.G31
	dp = base.B2i32(Z == mC)
bP:
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hB {
		goto aC
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC
	if hC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	if dp < 0 {
		goto Y
	}
	if dp != 0 {
		goto bM
	}
	mE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8623(m, mE, dm, dn, do)
	a = m.M
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dq
Y:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8703(m, l1, mF, mG, mH)
	a = m.M
	a1 = bD
	a2 = bE
	a3 = bF
	goto g
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	mq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = mu
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = X
	mv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = mx
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	my = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = my
	bc = b
	goto h
aD:
	if bC == 0 {
		goto Z
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hl {
		goto Z
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hm
	if hm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Z:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hn
	cd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cd == hn {
		goto aa
	}
	ho = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ho {
		goto aa
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hp
	if hp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aa:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hq
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ce == hq {
		goto ab
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hr {
		goto ab
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hs
	if hs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ab:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ht
	if ar == ht {
		ds = ca
		dt = cb
		du = cc
		goto T
	}
	mn = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[132])))
	mo = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(mo)+64))
	if hv != 0 {
		goto bN
	}
	mp = m.Env.PyObject_Call(m, ar, hu, int32(0))
	a = m.M
	aJ = mp
	goto X
d:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f4
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if b1 == f4 {
		goto ac
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f5 {
		goto ac
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = f6
	if f6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ac:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f7
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if b2 == f7 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ad:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ga
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b3 == ga {
		goto ae
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gb {
		goto ae
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gc
	if gc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ae:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lw = m.G70
	if ge == gd {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	an = *(*int32)(unsafe.Add(a, uint32(lw)))
	if aF == an {
		goto af
	}
	lx = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if gf&67108864 == 0 {
		goto bR
	}
	ly = Fn8713(m, aF, an)
	a = m.M
	db = ly
aE:
	if db == 0 {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
af:
	gk = m.G1
	Fn8595(m, gk+87250, y, gk+1148)
	a = m.M
	Fn8702(m, l1, b+212, b+208, b+204)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+208))
	gl = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gl {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gl + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dc
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(gm)+88))
	if ao != 0 {
		goto bT
	}
	gn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gn + 24230
	lG = m.G15
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_Format(m, lH, gn+77819, b)
	a = m.M
	z = l0
	d = b
	v = c
	A = f
	B = 82
	C = g
	D = h
	goto c
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if b0 == 0 {
		f = i
		y = j
		g = k
		h = l
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < f2 {
		f = i
		y = j
		g = k
		h = l
		goto d
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = f3
	if f3 != 0 {
		f = i
		y = j
		g = k
		h = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	f = i
	y = j
	g = k
	h = l
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c0
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fr
	if aW == fr {
		goto ah
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ah:
	if aV == 0 {
		goto ai
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fu {
		goto ai
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fv
	if fv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	if aX == 0 {
		goto aj
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fw {
		goto aj
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fx
	if fx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aj:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fy
	fz = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[130])))
	c1 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[133])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, kY, c1, kZ)
	a = m.M
	if bs == fy {
		goto bU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fA {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fA + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bs
	aC = bs
bW:
	k3 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[134])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(k4)+72))
	if fD == 0 {
		goto bX
	}
	k5 = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, aC, fC)
	a = m.M
	P = k5
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	fE = 95
	if P == 0 {
		t = l0
		w = l1
		r = b
		x = fE
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fF {
		goto aF
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fG
	if fG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fH
	k7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k8 = m.G43
	if k7 == k8 {
		goto bZ
	}
	fM = b + 164
	bt = P
	aY = fH
	fN = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aY
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k9
	L = Fn8592(m, bt, fM, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	if aY == 0 {
		goto ak
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fP
	if fP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fQ {
		goto aG
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fR
	if fR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aG:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fS
	if L == fS {
		t = l0
		w = l1
		r = b
		x = fE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	la = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[135])))
	lb = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aD != lb {
		goto b1
	}
	lc = m.G5
	if am != lc {
		goto p
	}
	aE = L
l:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[136])))
	if lq == 0 {
		goto aH
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+87)))
	if ls&64 != 0 {
		goto aH
	}
	lt = m.G23
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	c6 = 0
	Fn8628(m, lu, c6, c6, c6)
	a = m.M
	t = l0
	w = l1
	r = b
	x = 97
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = N
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = en + 1
b2:
	eo = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	s = m.Env.PyObject_VectorcallMethod(m, kj, b+160, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		goto aI
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if s != 0 {
		goto b3
	}
	f = n
	y = 74
	g = o
	h = p
	goto d
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ai
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < el {
		goto am
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = em
	if em != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bc = b
	goto h
m:
	i = be
	j = 73
	k = bf
	l = bg
	goto a
aJ:
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ei = Fn8700(m, l0, bd, b+220)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ej {
		goto aL
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ek
	if ek != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if ei == 1 {
		goto b4
	}
	if ei != 0 {
		be = ah
		bf = ai
		bg = aj
		goto m
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	N = kh
	n = ah
	o = ai
	p = aj
	goto al
bz:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dJ
	ed = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = dJ
	kb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kb
	kd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ke
	ee = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aB
	ef = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ef
	kf = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kg
	if l2 != 0 {
		ca = eb
		cb = ec
		cc = ed
		ar = ee
		bC = ef
		goto aD
	}
	bD = eb
	bE = ec
	bF = ed
	aI = ee
	goto o
by:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	if l2 != 0 {
		goto b5
	}
	i = cR
	j = 80
	k = cS
	l = cT
	goto a
bx:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d8
	if l2 == d8 {
		be = cO
		bf = cP
		bg = cQ
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d9 {
		N = l2
		n = cO
		o = cP
		p = cQ
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d9 + 1
	N = l2
	n = cO
	o = cP
	p = cQ
	goto al
aM:
	jT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(jT)+16))
	if bQ != 0 {
		goto b6
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2 + 89978
	jU = m.G15
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, d2+77819, b+80)
	a = m.M
	be = ah
	bf = ai
	bg = aj
	goto m
b7:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	d0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d0 {
		goto aN
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = d1
	if d1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ah = aM
	ai = aN
	aj = aO
	goto aM
bw:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	if l2 != 0 {
		ah = dX
		ai = dY
		aj = dZ
		goto aM
	}
	i = dX
	j = 72
	k = dY
	l = dZ
	goto a
bv:
	jF = m.G5
	if l2 == jF {
		goto b8
	}
	dK = 70
	if l2 == 0 {
		t = l0
		w = l1
		r = b
		x = dK
		goto b
	}
	jG = m.G1
	jH = m.G10
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	m.Env.PyErr_SetString(m, jI, jG+79133)
	a = m.M
	t = l0
	w = l1
	r = b
	x = dK
	goto b
b8:
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cI = jJ
b9:
	aA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if aA == 0 {
		goto ca
	}
	jK = m.G5
	if aA != jK {
		goto cb
	}
ca:
	dL = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if dL != 0 {
		cI = dL
		goto b9
	}
	cJ = 0
	aM = cJ
	aN = cJ
	aO = cJ
cc:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(jM)+84))
	if ag != 0 {
		goto cd
	}
	dO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dO + 51936
	jN = m.G15
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, dO+77819, b+64)
	a = m.M
	i = aM
	j = 72
	k = aN
	l = aO
	goto a
cb:
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dM {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM + 1
ce:
	cK = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dN {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dN + 1
cf:
	jL = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	aM = aA
	aN = cK
	aO = jL
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
	dP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dP {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dP + 1
cg:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jQ
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	aP = m.Env.PyObject_VectorcallMethod(m, jS, b+160, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aP
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dQ {
		goto aO
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dR
	if dR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if aP == 0 {
		i = aM
		j = 72
		k = aN
		l = aO
		goto a
	}
	dS = Fn8700(m, l0, aP, b+220)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dT {
		goto aP
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dU
	if dU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if dS == 1 {
		goto ch
	}
	if dS == 0 {
		goto b7
	}
	f = aM
	y = 72
	g = aN
	h = aO
	goto d
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aN
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bP == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bc = b
	goto h
b6:
	jX = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[140])))
	jY = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if d4 == 0 {
		goto ci
	}
	jZ = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, bQ, d3)
	a = m.M
	V = jZ
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	if V != 0 {
		goto ck
	}
	f = ah
	y = 73
	g = ai
	h = aj
	goto d
ci:
	j0 = m.Env.PyObject_GetAttr(m, bQ, d3)
	a = m.M
	V = j0
	goto cj
ck:
	j1 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[141])))
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(j2)+64))
	if d6 == 0 {
		goto cl
	}
	j3 = m.G1
	j4 = m.Env.Py_EnterRecursiveCall(m, j3+19531)
	a = m.M
	if j4 != 0 {
		goto ao
	}
	d7 = 0
	cM = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, V, d5, d7)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cM == d7 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cM
	bd = cM
	goto aJ
cl:
	cN = m.Env.PyObject_Call(m, V, d5, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	if cN != 0 {
		bd = cN
		goto aJ
	}
	be = ah
	bf = ai
	bg = aj
	goto m
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	be = ah
	bf = ai
	bg = aj
	goto m
cm:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto ao
	}
	j6 = m.G1
	j7 = m.G12
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	m.Env.PyErr_SetString(m, j8, j6+56327)
	a = m.M
	goto ao
b5:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ea {
		c0 = l2
		aV = cR
		aW = cS
		aX = cT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ea + 1
	c0 = l2
	aV = cR
	aW = cS
	aX = cT
	goto ag
b3:
	er = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kk = m.G21
	if er == kk {
		goto cn
	}
	kl = m.G20
	if er != kl {
		goto co
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if es != 2 {
		bh = es
		goto aQ
	}
	et = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eu {
		ev = et
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eu + 1
	km = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ev = km
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ew {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ew + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bT
	bk = bS
	bl = bT
aR:
	eD = *(*int32)(unsafe.Add(a, uint32(s)))
	if eD <= 1073741823 {
		goto cr
	}
	ak = bk
	bn = b + 212
	bo = bl
q:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = cW
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cW
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		O = ak
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eU + 1
	kB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = kB
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	eV = 75
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[142])))
	eW = Fn8710(m, O, kD)
	a = m.M
	if eW < 0 {
		i = n
		j = eV
		k = o
		l = p
		goto a
	}
	if eW == 0 {
		goto ct
	}
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[135])))
	eX = Fn8710(m, O, kF)
	a = m.M
	if eX < 0 {
		i = n
		j = eV
		k = o
		l = p
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto aS
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e0
	if eX == e0 {
		goto aT
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e1
	kG = m.G1
	e2 = 77
	kH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = m.Env.PyObject_Repr(m, kH)
	a = m.M
	if bp == e1 {
		f = n
		y = e2
		g = o
		h = p
		goto d
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[143])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kK = m.G17
	if kJ != kK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = bp
cv:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[144])))
	aR = m.Env.PyUnicode_Concat(m, kM, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aR
	if aR != 0 {
		goto cw
	}
	i = n
	j = 77
	k = o
	l = p
	goto a
aU:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	ak = eQ
	bn = eR
	bo = eT
	goto q
cr:
	eO = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eO
	eP = b + 212
	if eO != 0 {
		ak = bk
		bn = eP
		bo = bl
		goto q
	}
	eQ = bk
	eR = eP
	eS = s
	eT = bl
	goto aU
co:
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	bU = 74
	if E == 0 {
		i = n
		j = bU
		k = o
		l = p
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eE {
		goto aV
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eF
	if eF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aV:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cU
	ku = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ku)+112))
	aQ = m.T0[cV].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	if aQ == cU {
		eG = cU
		goto cx
	}
	bm = m.T0[cV].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bm
	if bm != 0 {
		goto cy
	}
	eG = 1
cx:
	eH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eH {
		goto aW
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eI
	if eI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	kv = Fn8707(m)
	a = m.M
	if kv != 0 {
		i = n
		j = bU
		k = o
		l = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eJ = m.G1
	if aQ != 0 {
		goto cz
	}
	eK = 30796
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eJ + eK
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, eJ+60307, b+144)
	a = m.M
	i = n
	j = bU
	k = o
	l = p
	goto a
cB:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bi
	eB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eB {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eB + 1
cC:
	bj = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bj
	eC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eC {
		bk = bi
		bl = bj
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eC + 1
	bk = bi
	bl = bj
	goto aR
aQ:
	if bh < 3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	kn = m.G1
	ko = m.G25
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, kn+124907, b+112)
	a = m.M
	i = n
	j = 74
	k = o
	l = p
	goto a
cn:
	ex = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ex == 2 {
		goto cB
	}
	bh = ex
	goto aQ
cD:
	ey = 74
	if bh < 0 {
		i = n
		j = ey
		k = o
		l = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	ez = m.G1
	if bh != 0 {
		goto cE
	}
	eA = 30796
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ez + eA
	kr = m.G25
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, ez+60307, b+128)
	a = m.M
	i = n
	j = ey
	k = o
	l = p
	goto a
cE:
	eA = 125401
	goto cF
cy:
	kz = m.T0[cV].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	kA = Fn8708(m, kz)
	a = m.M
	if kA < 0 {
		i = n
		j = bU
		k = o
		l = p
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(E)))
	if eL <= 1073741823 {
		goto cG
	}
	ak = aQ
	bn = b + 204
	bo = bm
	goto q
cz:
	eK = 125401
	goto cA
cG:
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eM
	eN = b + 204
	if eM == 0 {
		eQ = aQ
		eR = eN
		eS = E
		eT = bm
		goto aU
	}
	ak = aQ
	bn = eN
	bo = bm
	goto q
aT:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(kP)+16))
	if al != 0 {
		goto cH
	}
	fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fd + 89978
	kQ = m.G15
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, fd+77819, b+96)
	a = m.M
	i = n
	j = 80
	k = o
	l = p
	goto a
ct:
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto aX
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	goto aT
cu:
	cX = Fn8711(m, bp, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cX
	if cX == 0 {
		f = n
		y = e2
		g = o
		h = p
		goto d
	}
	bq = cX
	goto cv
cw:
	e3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e3 {
		goto aY
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = e4
	if e4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aY:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	kN = m.G6
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	aS = Fn8592(m, kO, b+164, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aS
	Fn8579(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bV
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto aZ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aZ:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e7
	e8 = 76
	if aS == e7 {
		i = n
		j = e8
		k = o
		l = p
		goto a
	}
	cY = 0
	Fn8628(m, aS, cY, cY, cY)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e9 {
		goto a0
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fa
	if fa != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	i = n
	j = e8
	k = o
	l = p
	goto a
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = al
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fe + 1
cI:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	kU = m.G36
	if kT != kU {
		goto cJ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ff {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ff + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aT
	br = aT
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	aU = m.Env.PyObject_VectorcallMethod(m, kW, b+160, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aU
	fg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fg {
		goto a1
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fh
	if fh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fi {
		goto a2
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fj
	if fj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a2:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fk
	fl = 80
	if aU == fk {
		i = n
		j = fl
		k = o
		l = p
		goto a
	}
	fm = Fn8700(m, l0, aU, b+220)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fn {
		goto a3
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fo
	if fo != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if fm == 1 {
		goto cM
	}
	if fm != 0 {
		i = n
		j = fl
		k = o
		l = p
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	c0 = kX
	aV = n
	aW = o
	aX = p
	goto ag
cJ:
	cZ = m.Env.PyNumber_Long(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cZ
	if cZ != 0 {
		br = cZ
		goto cL
	}
	i = n
	j = 80
	k = o
	l = p
	goto a
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bW == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fp {
		goto ap
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fq
	if fq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bc = b
	goto h
bU:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto a4
	}
	k0 = m.G11
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, fB, k1)
	a = m.M
	if k2 != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	t = l0
	w = l1
	r = b
	x = 95
	goto b
a4:
	c2 = Fn8598(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c2
	if c2 == 0 {
		t = l0
		w = l1
		r = b
		x = 95
		goto b
	}
	aC = c2
	goto bW
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
bX:
	k6 = m.Env.PyObject_GetAttr(m, aC, fC)
	a = m.M
	P = k6
	goto bY
bZ:
	bX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fI + 1
cO:
	fJ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fJ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bY
	fK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fK {
		goto a5
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fL
	if fL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a5:
	fM = b + 160
	bt = bY
	aY = bX
	fN = 2
	goto b0
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fY {
		fZ = aZ
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fY + 1
	lv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fZ = lv
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fZ
	if bZ == 0 {
		aL = l0
		bb = b
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < f0 {
		aL = l0
		bb = b
		goto e
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = f1
	if f1 != 0 {
		aL = l0
		bb = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	aL = l0
	bb = b
	goto e
p:
	fU = 96
	W = m.Env.PyObject_RichCompare(m, am, aD, int32(2))
	a = m.M
	if W == 0 {
		t = l0
		w = l1
		r = b
		x = fU
		goto b
	}
	lk = m.G31
	if W == lk {
		goto a6
	}
	ll = m.G30
	if W == ll {
		goto a6
	}
	lm = m.G5
	if W != lm {
		goto cR
	}
a6:
	ln = m.G31
	c5 = base.B2i32(W == ln)
cS:
	fV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fV {
		goto a7
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fW
	if fW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	if c5 < 0 {
		t = l0
		w = l1
		r = b
		x = fU
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if c5 == 0 {
		aZ = fX
		goto r
	}
	aE = fX
	goto l
b1:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ld = m.G35
	if c3 == ld {
		goto p
	}
	le = m.G36
	if c3 != le {
		goto cT
	}
	if am == aD {
		aE = L
		goto l
	}
	goto p
cT:
	lf = m.G37
	if c3 != lf {
		goto p
	}
	if am == aD {
		aE = L
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if c4 != lg {
		aZ = L
		goto r
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if lh != li {
		aZ = L
		goto r
	}
	if c4 == 1 {
		aE = L
		goto l
	}
	fT = 16
	lj = m.Env.Memcmp(m, am+fT, aD+fT, c4)
	a = m.M
	if lj == 0 {
		aE = L
		goto l
	}
	aZ = L
	goto r
cR:
	lo = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	c5 = lo
	goto cS
aH:
	c7 = 0
	Fn8628(m, aE, c7, c7, c7)
	a = m.M
	t = l0
	w = l1
	r = b
	x = 98
	goto b
bR:
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto s
	}
	if -1 < gf {
		goto s
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if lB&1073741824 == 0 {
		goto s
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if lC&64 == 0 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if c8 == 0 {
		goto cU
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if gg < 1 {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
	c9 = c8 + 16
	gh = gg
cV:
	lD = *(*int32)(unsafe.Add(a, uint32(c9)))
	if lD == an {
		goto af
	}
	gi = gh + -1
	if gi == 0 {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
	c9 = c9 + 4
	gh = gi
	goto cV
s:
	lF = m.Env.PyErr_GivenExceptionMatches(m, aF, an)
	a = m.M
	db = lF
	goto aE
cU:
	da = aF
cW:
	if da == 0 {
		goto cX
	}
	gj = *(*int32)(unsafe.Add(a, uint32(da)+128))
	if gj != an {
		da = gj
		goto cW
	}
	goto af
cX:
	lE = m.G14
	db = base.B2i32(an == lE)
	goto aE
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	gp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gp {
		gq = gm
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gq = lJ
cY:
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+68))
	if gr == 0 {
		gs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gs + 23807
		lK = m.G15
		lL = *(*int32)(unsafe.Add(a, uint32(lK)))
		lM = m.Env.PyErr_Format(m, lL, gs+77819, b+16)
		a = m.M
		z = l0
		d = b
		v = c
		A = f
		B = 82
		C = g
		D = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gr
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ao
	b4 = m.Env.PyObject_VectorcallMethod(m, lO, b+160, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gt {
		goto a8
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gu
	if gu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if b4 == 0 {
		z = l0
		d = b
		v = c
		A = f
		B = 82
		C = g
		D = h
		goto c
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gv {
		goto a9
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gw
	if gw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
a9:
	gx = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dd = lP
cZ:
	aG = *(*int32)(unsafe.Add(a, uint32(dd)))
	if aG == 0 {
		goto c0
	}
	lQ = m.G5
	if aG != lQ {
		goto c1
	}
c0:
	gy = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if gy != 0 {
		dd = gy
		goto cZ
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	gB = de
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gB
	lS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(lS)+68))
	if ap != 0 {
		goto c3
	}
	gC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC + 23807
	lT = m.G15
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, gC+77819, b+32)
	a = m.M
	aa = f
	ab = 84
	ac = g
	ad = h
	goto f
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aG
	gz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gz {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gz + 1
c4:
	df = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = df
	gA = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gA {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gA + 1
c5:
	lR = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	gB = lR
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	gD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gD {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gD + 1
c6:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gE
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	bu = m.Env.PyObject_VectorcallMethod(m, lX, b+160, int32(-2147483647), gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bu
	gF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gF {
		goto ba
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gG
	if gG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ba:
	if bu == 0 {
		F = l0
		Q = l1
		q = b
		G = c
		H = f
		as = 84
		I = g
		J = h
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bb:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
	gJ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[130])))
	dh = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[148])))
	lZ = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, lY, dh, lZ)
	a = m.M
	if bv == dg {
		goto c7
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gK {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gK + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	aq = bv
c9:
	l6 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l7 = m.G43
	if l6 == l7 {
		goto da
	}
	bw = aq
	gQ = gx
	a0 = 0
	gR = -2147483648
db:
	l8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	l9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[149])))
	if aH == 0 {
		a1 = f
		a2 = g
		a3 = h
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gS {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gS + 1
dc:
	gT = m.Env.PyObject_Vectorcall(m, bw, gQ, gR, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gT
	if a0 == 0 {
		goto aq
	}
	gU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gU {
		goto aq
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gV
	if gV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gW {
		goto bc
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gX
	if gX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bc:
	gY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gY {
		goto bd
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gZ
	if gZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bd:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	if gT == g0 {
		a1 = f
		a2 = g
		a3 = h
		goto g
	}
	ma = m.G1
	b7 = 85
	bx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[150])))
	X = Fn8704(m, bx, mb)
	a = m.M
	if X == 0 {
		aa = f
		ab = b7
		ac = g
		ad = h
		goto f
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[151])))
	Y = Fn8704(m, bx, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Y
	if Y == 0 {
		goto av
	}
	me = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mf = m.G43
	if me == mf {
		goto dd
	}
	by = Y
	g5 = gx
	dk = 0
	g6 = -2147483648
de:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	bz = Fn8592(m, by, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bz
	Fn8579(m, dk)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g7 {
		goto be
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g8
	if g8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
be:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g9
	if bz == g9 {
		goto av
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ha {
		goto bf
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hb
	if hb != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hc {
		goto bg
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd
	if hd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bg:
	Fn8709(m, l1, b+180, b+176, b+172)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(mg)+68))
	if bA != 0 {
		goto df
	}
	he = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = he + 23807
	mh = m.G15
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, he+77819, b+48)
	a = m.M
	bD = f
	bE = g
	bF = h
	aI = X
	goto o
c7:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto bh
	}
	l3 = m.G11
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, gL, l4)
	a = m.M
	if l5 != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	a1 = f
	a2 = g
	a3 = h
	goto g
bh:
	di = Fn8598(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = di
	if di == 0 {
		a1 = f
		a2 = g
		a3 = h
		goto g
	}
	aq = di
	goto c9
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
da:
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gM {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gM + 1
dh:
	gN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gN {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gN + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto bi
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	bw = b6
	gQ = b + 160
	a0 = b5
	gR = 1
	goto db
dd:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < g1 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = g1 + 1
dj:
	g2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g2 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = g2 + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b8
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g3 {
		goto bj
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g4
	if g4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bj:
	by = b8
	g5 = b + 160
	dk = dj
	g6 = 1
	goto de
df:
	hf = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hf {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hf + 1
dl:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[152])))
	bB = m.Env.PyObject_VectorcallMethod(m, ml, b+160, int32(-2147483647), b9)
	a = m.M
	Fn8579(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	if bB == b9 {
		bD = f
		bE = g
		bF = h
		aI = X
		goto o
	}
	hg = Fn8700(m, l0, bB, b+220)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hh {
		goto bk
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hi
	if hi != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if hg == 1 {
		goto bQ
	}
	if hg != 0 {
		bD = f
		bE = g
		bF = h
		aI = X
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hj = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hj {
		goto bl
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hk
	if hk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ca = f
	cb = g
	cc = h
	ar = X
	bC = mm
	goto aD
bO:
	mD = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	dp = mD
	goto bP
bK:
	mS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(mS)+84))
	if h1&67108864 == 0 {
		goto dm
	}
	mT = Fn8713(m, aK, at)
	a = m.M
	dz = mT
bm:
	if dz == 0 {
		goto n
	}
bn:
	h6 = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = h7
	if h6 == h7 {
		goto Q
	}
	cm = h6
	goto bL
dm:
	mU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+84))
	if -1 < mV {
		goto t
	}
	if -1 < h1 {
		goto t
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aK)+84))
	if mW&1073741824 == 0 {
		goto t
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if mX&64 == 0 {
		goto t
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+172))
	if dw == 0 {
		goto dn
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if h2 < 1 {
		goto n
	}
	dx = dw + 16
	h3 = h2
do:
	mY = *(*int32)(unsafe.Add(a, uint32(dx)))
	if mY == at {
		goto bn
	}
	h4 = h3 + -1
	if h4 == 0 {
		goto n
	}
	dx = dx + 4
	h3 = h4
	goto do
t:
	m0 = m.Env.PyErr_GivenExceptionMatches(m, aK, at)
	a = m.M
	dz = m0
	goto bm
dn:
	dy = aK
dp:
	if dy == 0 {
		goto dq
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(dy)+128))
	if h5 != at {
		dy = h5
		goto dp
	}
	goto bn
dq:
	mZ = m.G14
	dz = base.B2i32(at == mZ)
	goto bm
bE:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bo
	}
	m4 = m.G11
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, il, m5)
	a = m.M
	if m6 != 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 0
	z = R
	d = e
	v = K
	A = S
	B = 90
	C = T
	D = U
	goto c
bo:
	dB = Fn8598(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = dB
	if dB != 0 {
		au = dB
		goto bG
	}
	z = R
	d = e
	v = K
	A = S
	B = 90
	C = T
	D = U
	goto c
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
bH:
	cq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	im = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < im {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = im + 1
ds:
	in = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < in {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = in + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = cr
	io = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < io {
		goto bp
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ip
	if ip != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bp:
	a4 = cq
	bI = cr
	iq = e + 160
	ir = 1
	goto bI
bJ:
	iD = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[130])))
	dD = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[153])))
	nf = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, ne, dD, nf)
	a = m.M
	if bJ == 0 {
		goto du
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iE {
		a6 = bJ
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iE + 1
	a6 = bJ
bq:
	iG = 0
	nj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8628(m, a6, iG, iG, nj)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iH {
		goto br
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iI
	if iI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = 0
bs:
	z = R
	d = e
	v = K
	A = S
	B = 93
	C = T
	D = U
	goto c
du:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto bt
	}
	ng = m.G11
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, iF, nh)
	a = m.M
	if ni != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = 0
	goto bs
bt:
	dE = Fn8598(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = dE
	if dE == 0 {
		goto bs
	}
	a6 = dE
	goto bq
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
bC:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iY {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = iY + 1
dw:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if bL != 0 {
		goto dx
	}
	dG = 0
bu:
	a9 = dG
	dH = ae
	bM = dF
	goto bD
dx:
	iZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iZ {
		dG = bL
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = iZ + 1
	dG = bL
	goto bu
}
func Fn10480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, li, b, c, lj, lk, ll, en, eo, lm, ln, X, ep, eq, lo, lp int32
	var s, er, es, lq, et, lr, ls, lt, lu, lv, eu, ev, ew, ex, ey, ez int32
	var eA, u, lw, lx, ly, lz, eB, eC, lA, lB, lC, cF, cG, cH, eD, eE int32
	var eF, cI, eG, cJ, cK, eH, eI, eJ, cL, eK, lD, lE, lF, ai, eL, eM int32
	var eN, lG, aj, eO, eP, lH, lI, r, eQ, eR, lJ, eS, eT, eU, lK, lL int32
	var cM, eV, cN, eW, eX, eY, lM, Y, eZ, e0, lN, lO, aO, e1, e2, lP int32
	var e3, e4, lQ, cO, Z, lR, e5, cP, e6, cQ, e7, lS, v, w, x, lT int32
	var e8, cR, lU, e9, lV, lW, i, cS, lX, lY, aP, fa, bt, fb, lZ, l3 int32
	var l4, l5, fc, bu, fd, fe, ff, fg, l6, fh, cT, fi, fj, ak, al, am int32
	var l7, fk, l8, fl, l9, ma, fm, cU, mb, fn, mc, bv, fo, fp, md, q int32
	var fq, fr, me, mf, mg, aQ, fs, cV, cW, cX, aR, aa, mh, ft, cY, mi int32
	var fu, mj, mk, t, fv, ml, mm, mn, fw, aS, fx, fy, fz, fA, fB, fC int32
	var mo, mp, mq, mr, ms, mt, cZ, fD, fE, fF, c0, fG, fH, c1, mu, mv int32
	var fI, mw, mx, my, mz, mA, mB, mC, mD, mE, c2, c3, c4, c5, K, aT int32
	var aU, aV, aW, c6, ab, fJ, fK, fL, bw, fM, fN, fO, bx, fP, fQ, fR int32
	var y, c7, mF, fS, fT, fU, c8, fV, aX, fW, c9, fX, fY, by, bz, bA int32
	var fZ, f0, f1, da, an, db, ao, mG, dc, L, mH, f2, aY, f3, bB, f4 int32
	var mI, aZ, bC, bD, ac, f5, f6, mJ, mK, ap, f7, f8, f9, ga, gb, gc int32
	var dd, gd, ge, bE, gf, gg, N, de, gh, aq, gi, ar, gj, e, z, gk int32
	var mL, df, mM, a0, gl, gm, mN, mO, mP, gn, A, mQ, gp, mR, gq, mS int32
	var mT, g, gr, gs, mU, mV, mW, mX, gt, mY, gu, dg, gv, dh, di, gw int32
	var gx, dj, gy, mZ, a1, gz, dk, dl, gA, m0, gB, dm, as, m1, m2, m3 int32
	var bF, dn, gC, do, gD, m4, gE, dp, gF, m5, gG, a2, dq, m6, bG, gH int32
	var gI, m7, m8, bH, gJ, gK, gL, gM, gN, gO, bI, gP, B, gQ, gR, m9 int32
	var gS, dr, gT, gU, ds, gV, gW, gX, bJ, gY, gZ, g0, g1, g2, bK, g3 int32
	var g4, g5, bL, g6, g7, g8, g9, ha, hb, hc, a3, dt, at, au, hd, a4 int32
	var he, bM, hf, hg, hh, hi, hj, hk, hl, na, O, av, bN, hm, hn, ho int32
	var bO, hp, hq, hr, bP, hs, ht, hu, C, du, nb, hv, hw, hx, dv, hy int32
	var a5, hz, dw, hA, bQ, nc, hB, hC, hD, hE, hF, hG, hH, hI, dx, aw int32
	var a6, nd, hJ, ne, dy, nf, hK, hL, hM, bR, hN, hO, hP, hQ, hR, hS int32
	var ax, bS, bT, ng, nh, bU, hT, hU, hV, hW, hX, hY, ay, ni, dz, dA int32
	var nj, hZ, h0, h1, h2, nk, h3, nl, nm, nn, h4, p, h5, dB, dC, a7 int32
	var a8, a9, h6, h7, h8, h9, dD, dE, dF, dG, no, dH, P, np, ia, ba int32
	var ib, bV, ic, nq, bW, bX, bb, ad, id, ie, nr, ns, az, ig, ih, ii int32
	var ij, ik, il, dI, im, in, nt, nu, nv, nw, nx, ny, bY, io, ip, Q int32
	var dJ, iq, aA, ir, aB, is, f, D, it, nz, dK, nA, bc, iu, iv, nB int32
	var nC, nD, iw, E, nE, ix, nF, iy, nG, nH, h, iz, iA, nI, nJ, nK int32
	var nL, iB, nM, iC, dL, iD, dM, dN, iE, iF, dO, iG, nN, bd, iH, dP int32
	var dQ, iI, nO, iJ, dR, aC, nP, nQ, nR, bZ, dS, iK, dT, iL, nS, iM int32
	var dU, iN, nT, iO, be, dV, nU, b0, iP, iQ, nV, nW, b1, iR, iS, iT int32
	var iU, iV, iW, b2, iX, F, iY, iZ, nX, i0, dW, i1, i2, dX, i3, i4 int32
	var i5, b3, i6, i7, i8, i9, ja, b4, jb, jc, jd, b5, nY, je, b6, b7 int32
	var jf, jg, jh, ji, jj, jk, aD, jl, jm, dY, dZ, d0, jn, bf, bg, jo int32
	var b8, jp, jq, jr, js, jt, ju, jv, nZ, aE, aF, b9, jw, jx, jy, ca int32
	var jz, jA, jB, cb, jC, jD, jE, G, d1, n0, jF, jG, jH, d2, jI, bh int32
	var jJ, d3, jK, cc, n1, cd, ce, jL, jM, jN, jO, jP, jQ, aG, cf, cg int32
	var n2, n3, ch, jR, jS, jT, jU, jV, jW, ae, d4, d5, d6, d7, d8, d9 int32
	var ea, jX, jY, bi, bj, n4, jZ, n5, eb, n6, j0, j1, j2, ci, j3, j4 int32
	var j5, j6, j7, j8, aH, cj, ck, n7, n8, cl, j9, ka, kb, kc, kd, ke int32
	var cm, kf, cn, ec, ed, ee, ef, eg, kg, co, n9, cp, cq, kh, ki, kj int32
	var kk, kl, km, cr, kn, ko, kp, cs, kq, kr, ks, ct, kt, ku, bk, oa int32
	var R, bl, aI, aJ, kv, bm, bn, bo, cu, kw, kx, ky, cv, kz, kA, kB int32
	var kC, kD, cw, kE, kF, kG, kH, kI, kJ, ob, af, S, oc, kK, od, oe int32
	var of, og, oh, eh, kL, ei, kM, oi, kN, ej, kO, oj, ok, ek, ol, aK int32
	var kP, kQ, om, on, cx, kR, kS, oo, kT, kU, kV, aL, cy, cz, op, oq int32
	var cA, kW, kX, kY, kZ, k0, k1, el, or, H, I, k2, cB, k3, k4, k5 int32
	var k6, k7, k8, k, l, j, n, o, cC, k9, la, T, U, J, V, W int32
	var cD, lb, lc, aM, bp, ag, bq, br, cE, ld, le, os, ot, ah, aN, bs int32
	var ou, lf, lg int32
	var lh, em int64
	_, _, _, _, _, _ = m8, nh, nW, n3, n8, oq
	d = 0
	li = m.G0
	b = li - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lj {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2:
		goto b5
	case 3:
		goto b6
	default:
		lf = b
		lg = d
	}
b7:
	m.G0 = lf + 64
	return lg
m:
	ou = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	lf = bs
	lg = ou
	goto b7
b:
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = -1
	Fn10281(m, ah)
	a = m.M
	bs = aN
	goto m
c:
	cE = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if cE == 0 {
		goto t
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ld {
		goto t
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = le
	if le != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
t:
	os = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	if os == 0 {
		ah = aM
		aN = ag
		goto b
	}
	ot = m.G1
	Fn10451(m)
	a = m.M
	Fn10270(m, ot+14515, bq, br)
	a = m.M
	ah = aM
	aN = ag
	goto b
d:
	cD = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if cD == 0 {
		aM = T
		bp = U
		ag = J
		bq = V
		br = W
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lb {
		aM = T
		bp = U
		ag = J
		bq = V
		br = W
		goto c
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lc
	if lc != 0 {
		aM = T
		bp = U
		ag = J
		bq = V
		br = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	aM = T
	bp = U
	ag = J
	bq = V
	br = W
	goto c
a:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if cC == 0 {
		T = k
		U = l
		J = j
		V = n
		W = o
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < k9 {
		T = k
		U = l
		J = j
		V = n
		W = o
		goto d
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = la
	if la != 0 {
		T = k
		U = l
		J = j
		V = n
		W = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	T = k
	U = l
	J = j
	V = n
	W = o
	goto d
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cu == 0 {
		goto u
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kw {
		goto u
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kx
	if kx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
u:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ky
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cv == ky {
		goto v
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kz {
		goto v
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kA
	if kA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
v:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kB
	if bl == kB {
		goto w
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kC {
		goto w
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kD
	if kD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cw == 0 {
		goto x
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kE {
		goto x
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kF
	if kF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
x:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kG
	if bo == kG {
		goto y
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kH {
		goto y
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kI
	if kI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
y:
	kJ = *(*int32)(unsafe.Add(a, uint32(R)+88))
	ob = m.G70
	if kJ == 0 {
		H = aI
		I = aJ
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	S = *(*int32)(unsafe.Add(a, uint32(ob)))
	if af == S {
		goto z
	}
	oc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(oc)+84))
	if kK&67108864 == 0 {
		goto b8
	}
	od = Fn10469(m, af, S)
	a = m.M
	ek = od
a0:
	if ek == 0 {
		H = aI
		I = aJ
		goto e
	}
z:
	ol = m.G1
	Fn10270(m, ol+14349, aI, aJ)
	a = m.M
	Fn10453(m, R, b+48, b+40, b+44)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = kP + 1
b9:
	kQ = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = om
	on = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	cx = m.Env.PyObject_VectorcallMethod(m, on, b+56, int32(-2147483646), int32(0))
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kR {
		goto a1
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kS
	if kS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	oo = m.G1
	if cx != 0 {
		goto ca
	}
	H = 300
	I = oo + 1767
e:
	k2 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = kv
	if cB == 0 {
		goto A
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < k3 {
		goto A
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = k4
	if k4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
A:
	if bm == 0 {
		goto B
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < k5 {
		goto B
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = k6
	if k6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
B:
	if bn == 0 {
		k = l0
		l = R
		j = b
		n = H
		o = I
		goto a
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < k7 {
		k = l0
		l = R
		j = b
		n = H
		o = I
		goto a
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = k8
	if k8 != 0 {
		k = l0
		l = R
		j = b
		n = H
		o = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	k = l0
	l = R
	j = b
	n = H
	o = I
	goto a
C:
	kg = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	co = *(*int32)(unsafe.Add(a, uint32(kg)))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(kg))) = n9
	cp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if co == 0 {
		goto D
	}
	kh = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kh {
		goto D
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ki
	if ki != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
D:
	if cq == 0 {
		goto E
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kj {
		goto E
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kk
	if kk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
E:
	if cp == 0 {
		goto F
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kl {
		goto F
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = km
	if km != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cr == 0 {
		goto G
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kn {
		goto G
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ko
	if ko != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
G:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kp
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cs == kp {
		goto H
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kq {
		goto H
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kr
	if kr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
H:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ks
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ct == ks {
		goto I
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kt {
		goto I
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ku
	if ku != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
I:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	oa = m.G1
	R = cn
	bl = bk
	aI = ec
	aJ = oa + 1767
	kv = ed
	bm = ee
	bn = ef
	bo = eg
	goto aZ
a2:
	Fn10464(m, p, dF, dE, dG)
	a = m.M
	cn = p
	ec = 286
	ed = a7
	ee = a8
	ef = a9
	eg = kf
	goto C
a3:
	kf = 0
	goto a2
a4:
	Fn10453(m, aF, b+4, b+8, b+12)
	a = m.M
	n4 = m.G5
	jZ = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < jZ {
		goto cb
	}
	n5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n5))) = jZ + 1
cb:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n6
	j0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < j0 {
		goto a5
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = j1
	if j1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
a5:
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	ci = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = jY
	if ci == 0 {
		goto J
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto J
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	if bj == 0 {
		goto K
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j5 {
		goto K
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = j6
	if j6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
K:
	if bi == 0 {
		goto L
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < j7 {
		goto L
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = j8
	if j8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
L:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ck == 0 {
		goto a6
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if n7 == aH {
		goto a6
	}
	n8 = m.Env.PyException_SetTraceback(m, ck, aH)
	a = m.M
a6:
	cl = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = ck
	if cl == 0 {
		goto M
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j9 {
		goto M
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ka
	if ka != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
M:
	if cj == 0 {
		goto N
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kb {
		goto N
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kc
	if kc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
N:
	if aH == 0 {
		goto O
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kd {
		goto O
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ke
	if ke != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
O:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	cn = aF
	ec = 291
	ed = dY
	ee = dZ
	ef = d0
	eg = cm
	goto C
n:
	jX = 0
	jY = jF
	bi = jX
	bj = jX
	goto a4
P:
	R = d4
	bl = d5
	aI = d6
	aJ = d7
	kv = d8
	bm = d9
	bn = ea
	bo = 0
	goto aZ
a7:
	jo = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jn
	if b8 == 0 {
		goto Q
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jp {
		goto Q
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jq
	if jq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Q:
	if bf == 0 {
		goto R
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jr {
		goto R
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = js
	if js != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	if bg == 0 {
		goto S
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jt {
		goto S
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ju
	if ju != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
S:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nZ = m.G5
	if jv == nZ {
		goto cc
	}
	aE = 0
	Fn10303(m, jv, aE, aE)
	a = m.M
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b9 == aE {
		goto T
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jw {
		goto T
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jx
	if jx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
T:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jy
	ca = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ca == jy {
		goto U
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jz {
		goto U
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jA
	if jA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
U:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jB
	cb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cb == jB {
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jC {
		goto V
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jD
	if jD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
V:
	jE = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	G = *(*int32)(unsafe.Add(a, uint32(jE)))
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(jE))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d1
	if G == d1 {
		goto cd
	}
	n0 = m.G5
	if G != n0 {
		goto ce
	}
cd:
	jF = 0
	if G == jF {
		goto n
	}
	jG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jG {
		goto n
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jH
	if jH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto n
a8:
	dD = h5
	dE = h6
	dF = h8
	dG = h9
a9:
	switch dD {
	case 0:
		goto cf
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+88))
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	if Q != 0 {
		goto cg
	}
	iq = 0
	f = iq
	D = iq
W:
	it = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[156])))
	dK = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[157])))
	nA = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, nz, dK, nA)
	a = m.M
	if bc == 0 {
		goto ch
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iu {
		E = bc
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = iu + 1
	E = bc
ba:
	nE = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[158])))
	nF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if iy == 0 {
		goto ci
	}
	nG = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, E, ix)
	a = m.M
	h = nG
cj:
	if h == 0 {
		kf = E
		goto a2
	}
	iz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iz {
		goto bb
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iA
	if iA != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bb:
	if f == h {
		b0 = 1
		goto X
	}
	nI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+84))
	if -1 < nJ {
		goto Y
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if nK&64 == 0 {
		goto Y
	}
	nL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(nL)+84))
	if -1 < iB {
		goto bc
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if nM&64 == 0 {
		goto bc
	}
	iC = 1
	if f == h {
		bd = iC
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dL == 0 {
		goto ck
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if 1 <= iD {
		goto cl
	}
	iH = 0
cm:
	b0 = iH
X:
	iP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iP {
		goto bd
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iQ
	if iQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bd:
	if Q == 0 {
		goto be
	}
	nV = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if nV == D {
		goto be
	}
	nW = m.Env.PyException_SetTraceback(m, Q, D)
	a = m.M
be:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = Q
	if b1 == 0 {
		goto Z
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iR {
		goto Z
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iS
	if iS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
Z:
	if f == 0 {
		goto aa
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iT {
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iU
	if iU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if D == 0 {
		goto ab
	}
	iV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iV {
		goto ab
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iW
	if iW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b2
	if b0 != 0 {
		goto cn
	}
	Fn10464(m, p, dF, dE, dG)
	a = m.M
	cn = p
	ec = 284
	ed = a7
	ee = a8
	ef = a9
	eg = b2
	goto C
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h1
	Fn10453(m, c6, b+16, b+20, b+24)
	a = m.M
	nk = m.G5
	h3 = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < h3 {
		goto co
	}
	nl = m.G5
	*(*int32)(unsafe.Add(a, uint32(nl))) = h3 + 1
co:
	nm = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nm
	nn = m.G1
	h4 = 0
	p = c6
	h5 = h4
	dB = aT
	dC = nn + 1767
	a7 = aU
	a8 = aV
	a9 = aW
	h6 = d
	h7 = h4
	h8 = d
	h9 = d
	goto a8
o:
	hZ = 0
	h0 = hZ
	h1 = hZ
	h2 = fS
	goto bf
ac:
	Fn10464(m, l1, ao, db, an)
	a = m.M
	nj = m.G1
	d4 = l1
	d5 = dz
	d6 = dA
	d7 = nj + 1767
	d8 = by
	d9 = bz
	ea = bA
	goto P
bg:
	dz = 0
	dA = 286
	goto ac
bh:
	he = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hd
	if bM == 0 {
		goto ad
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hf {
		goto ad
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hg
	if hg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ad:
	if a4 == 0 {
		goto ae
	}
	hh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hh {
		goto ae
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hi
	if hi != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ae:
	if a3 == 0 {
		goto af
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hj {
		goto af
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hk
	if hk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
af:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	na = m.G5
	if hl == na {
		goto cp
	}
	O = 0
	Fn10303(m, hl, O, O)
	a = m.M
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN == O {
		goto ag
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hm {
		goto ag
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hn
	if hn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ag:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bO == ho {
		goto ah
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hp {
		goto ah
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hq
	if hq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ah:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hr
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bP == hr {
		goto ai
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hs {
		goto ai
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ht
	if ht != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ai:
	hu = *(*int32)(unsafe.Add(a, uint32(av)+92))
	C = *(*int32)(unsafe.Add(a, uint32(hu)))
	du = 0
	*(*int32)(unsafe.Add(a, uint32(hu))) = du
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if C == du {
		goto cq
	}
	nb = m.G5
	if C != nb {
		goto cr
	}
cq:
	hv = 0
	if C == hv {
		goto aj
	}
	hw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hw {
		goto aj
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hx
	if hx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	hI = 0
	dx = hv
	aw = hI
	a6 = hI
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	Fn10453(m, av, b+24, b+28, b+32)
	a = m.M
	nd = m.G5
	hJ = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < hJ {
		goto ct
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = hJ + 1
ct:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nf
	hK = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hK {
		goto bi
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hL
	if hL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bi:
	hM = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = dx
	if bR == 0 {
		goto ak
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hN {
		goto ak
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hO
	if hO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ak:
	if aw == 0 {
		goto al
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hP {
		goto al
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hQ
	if hQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	if a6 == 0 {
		goto am
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hR {
		goto am
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hS
	if hS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
am:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bT == 0 {
		goto bj
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	if ng == ax {
		goto bj
	}
	nh = m.Env.PyException_SetTraceback(m, bT, ax)
	a = m.M
bj:
	bU = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = bT
	if bU == 0 {
		goto an
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hT {
		goto an
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hU
	if hU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
an:
	if bS == 0 {
		goto ao
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hV {
		goto ao
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hW
	if hW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ao:
	if ax == 0 {
		goto ap
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hX {
		goto ap
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hY
	if hY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ap:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	ni = m.G1
	d4 = av
	d5 = ay
	d6 = 291
	d7 = ni + 1767
	d8 = dt
	d9 = at
	ea = au
	goto P
bk:
	da = fX
	an = fY
	db = fZ
	ao = f0
bl:
	switch da {
	case 0:
		goto cu
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	de = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N != 0 {
		goto cv
	}
	gh = 0
	e = gh
	z = gh
aq:
	gk = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[156])))
	df = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[157])))
	mM = *(*int32)(unsafe.Add(a, uint32(df)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, mL, df, mM)
	a = m.M
	if a0 == 0 {
		goto cw
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gl {
		A = a0
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gl + 1
	A = a0
bm:
	mQ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[158])))
	mR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if gq == 0 {
		goto cx
	}
	mS = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, A, gp)
	a = m.M
	g = mS
cy:
	if g != 0 {
		goto cz
	}
	dz = A
	dA = 286
	goto ac
g:
	c6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	if K == ab {
		goto ar
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fJ {
		goto ar
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fK
	if fK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bw == fL {
		goto as
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fM {
		goto as
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fN
	if fN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
as:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fO
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bx == fO {
		goto at
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fP {
		goto at
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fQ
	if fQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
at:
	fR = *(*int32)(unsafe.Add(a, uint32(c6)+92))
	y = *(*int32)(unsafe.Add(a, uint32(fR)))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(fR))) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c7
	if y == c7 {
		goto cA
	}
	mF = m.G5
	if y != mF {
		goto cB
	}
cA:
	fS = 0
	if y == fS {
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fT {
		goto o
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fU
	if fU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto o
au:
	K = 0
	aT = c2
	aU = c3
	aV = c4
	aW = c5
	goto g
bn:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10464(m, aR, mz, mA, mB)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10236(m, mC)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10236(m, mD)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10236(m, mE)
	a = m.M
	c2 = 275
	c3 = cV
	c4 = cW
	c5 = cX
	goto au
p:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	if aQ == c0 {
		K = c0
		aT = fq
		aU = ak
		aV = al
		aW = am
		goto g
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fG {
		goto bo
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fH
	if fH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bo:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	mu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	mv = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < fI {
		goto cC
	}
	mw = m.G5
	*(*int32)(unsafe.Add(a, uint32(mw))) = fI + 1
cC:
	mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mx
	my = m.G31
	fX = 0
	fY = d
	by = ak
	bz = al
	bA = am
	fZ = d
	f0 = d
	f1 = my
	goto bk
cD:
	cZ = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fE = cZ
cF:
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fF
	if fF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto p
bp:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	Fn10236(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn10236(m, aa)
	a = m.M
	Fn10236(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn10463(m, aR, b+24, b+20, b+16)
	a = m.M
	Fn10453(m, aR, b+36, b+32, b+28)
	a = m.M
	mh = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[159])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if fu == aa {
		goto cG
	}
	mj = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, cY, ft)
	a = m.M
	t = mj
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if t == 0 {
		goto bn
	}
	fv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fv + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ml = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ml
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[160])))
	fw = 0
	aS = m.Env.PyObject_VectorcallMethod(m, mn, b+56, int32(-2147483646), fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	Fn10236(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fx {
		goto bq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	if fy != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bq:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	if aS == fz {
		goto bn
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fA {
		goto br
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fB
	if fB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
br:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	mo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10464(m, aR, mo, mp, mq)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10298(m, aR, mr, ms, mt)
	a = m.M
	K = fC
	aT = 272
	aU = cV
	aV = cW
	aW = cX
	goto g
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	fq = 275
	if q == 0 {
		c2 = fq
		c3 = ak
		c4 = al
		c5 = am
		goto au
	}
	fr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fr + 1
cJ:
	me = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = me
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aQ = m.Env.PyObject_VectorcallMethod(m, mg, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if fs < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto p
cK:
	md = m.Env.PyObject_GetAttr(m, cU, fm)
	a = m.M
	q = md
	goto bs
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fo {
		goto av
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fp
	if fp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bs = b
	goto m
q:
	l7 = m.G31
	fk = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < fk {
		goto cM
	}
	l8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(l8))) = fk + 1
cM:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	l9 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l9
	ma = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[159])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mb = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if fn == fl {
		goto cK
	}
	mc = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, cU, fm)
	a = m.M
	q = mc
	goto bs
bt:
	eI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eI {
		goto bu
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eJ
	if eJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if eH != 0 {
		goto cN
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cL
	eK = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lD
	lE = m.G6
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	ai = Fn10269(m, lF, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10236(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
	if ai != 0 {
		goto cO
	}
	aM = l0
	bp = l1
	ag = b
	bq = 264
	br = eK + 1767
	goto c
cP:
	p = l1
	h5 = 1
	dB = eB
	dC = eC
	a7 = ey
	a8 = ez
	a9 = eA
	h6 = cG
	h7 = lz
	h8 = cF
	h9 = cH
	goto a8
b6:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	em = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = em
	eF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = em
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cJ
	if l2 != 0 {
		a3 = cJ
		dt = eD
		at = eE
		au = eF
		hd = cK
		a4 = cI
		goto bh
	}
	fX = 1
	fY = cJ
	by = eD
	bz = eE
	bA = eF
	fZ = cK
	f0 = cI
	f1 = eG
	goto bk
b5:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = lh
	eA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	lw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	lx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = lh
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lx
	lz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lC
	cF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 == u {
		goto cP
	}
	aD = l1
	jl = eB
	jm = eC
	dY = ey
	dZ = ez
	d0 = eA
	jn = cG
	bf = cF
	bg = cH
	goto a7
b4:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		ak = ev
		al = ew
		am = ex
		goto q
	}
	cV = ev
	cW = ew
	cX = ex
	goto bp
b3:
	lk = m.G5
	if l2 == lk {
		goto cQ
	}
	ll = m.G1
	en = 248
	if l2 != 0 {
		goto cR
	}
	k = l0
	l = l1
	j = b
	n = en
	o = ll + 1767
	goto a
cQ:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ep + 1
cS:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eq
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	s = m.Env.PyObject_VectorcallMethod(m, lp, b+56, int32(-2147483647), eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	er = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < er {
		goto bv
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = es
	if es != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	lq = m.G1
	et = 263
	if s != 0 {
		goto cT
	}
	k = l0
	l = l1
	j = b
	n = et
	o = lq + 1767
	goto a
cR:
	eo = m.G1
	lm = m.G10
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, eo+79133)
	a = m.M
	k = l0
	l = l1
	j = b
	n = en
	o = eo + 1767
	goto a
cT:
	lr = m.G31
	if s == lr {
		goto bw
	}
	ls = m.G30
	if s == ls {
		goto bw
	}
	lt = m.G5
	if s != lt {
		goto cU
	}
bw:
	lu = m.G31
	eH = base.B2i32(s == lu)
	goto bt
cU:
	lv = m.G1
	eu = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= eu {
		eH = eu
		goto bt
	}
	k = l0
	l = l1
	j = b
	n = et
	o = lv + 1767
	goto a
cN:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO + 1
cV:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eP
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	r = m.Env.PyObject_VectorcallMethod(m, lI, b+56, int32(-2147483647), eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	eQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eQ {
		goto bx
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eR
	if eR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bx:
	lJ = m.G1
	eS = 266
	if r != 0 {
		goto cW
	}
	k = l0
	l = l1
	j = b
	n = eS
	o = lJ + 1767
	goto a
cO:
	eL = 0
	Fn10303(m, ai, eL, eL)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eM {
		goto by
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eN
	if eN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	lG = m.G1
	T = l0
	U = l1
	J = b
	V = 264
	W = lG + 1767
	goto d
cW:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eT + 1
cX:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eU
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cM = m.Env.PyObject_VectorcallMethod(m, lL, b+56, int32(-2147483647), eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if eV < 1073741824 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lM = m.G1
	if cM != 0 {
		goto cZ
	}
	k = l0
	l = l1
	j = b
	n = eS
	o = lM + 1767
	goto a
cY:
	cN = eV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eX = cN
c1:
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto aw
c0:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW
	goto c1
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eZ + 1
c2:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	aO = m.Env.PyObject_VectorcallMethod(m, lO, b+56, int32(-2147483647), e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e1 {
		goto bz
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e2
	if e2 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lP = m.G1
	if aO == 0 {
		k = l0
		l = l1
		j = b
		n = 267
		o = lP + 1767
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e3 {
		goto bA
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e4
	if e4 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bA:
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cO = lQ
c3:
	Z = *(*int32)(unsafe.Add(a, uint32(cO)))
	if Z == 0 {
		goto c4
	}
	lR = m.G5
	if Z != lR {
		goto c5
	}
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if e5 != 0 {
		cO = e5
		goto c3
	}
	cP = 0
	v = cP
	w = cP
	x = cP
c6:
	lT = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[159])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lU = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if e9 == 0 {
		goto c7
	}
	lV = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, cR, e8)
	a = m.M
	i = lV
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	cS = 270
	if i == 0 {
		c2 = cS
		c3 = v
		c4 = w
		c5 = x
		goto au
	}
	lX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lY = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lX != lY {
		goto c9
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fa <= bt {
		goto bB
	}
	if bt <= fa>>1 {
		goto bB
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fb {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fb + 1
da:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bt + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(lZ+bt<<2))) = aP
r:
	ff = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ff {
		goto bC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fg
	if fg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fh = Fn10450(m, l0, l6, b+52)
	a = m.M
	if fh == 1 {
		goto cL
	}
	if fh != 0 {
		cV = v
		cW = w
		cX = x
		goto bp
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fi = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fi {
		ak = v
		al = w
		am = x
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = fj
	if fj != 0 {
		ak = v
		al = w
		am = x
		goto q
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	ak = v
	al = w
	am = x
	goto q
c5:
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e6 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = e6 + 1
db:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < e7 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e7 + 1
dc:
	lS = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	v = Z
	w = cQ
	x = lS
	goto c6
c7:
	lW = m.Env.PyObject_GetAttr(m, cR, e8)
	a = m.M
	i = lW
	goto c8
c9:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	fc = 0
	bu = m.Env.PyObject_VectorcallMethod(m, l5, b+56, int32(-2147483646), fc)
	a = m.M
	if bu == fc {
		K = i
		aT = cS
		aU = v
		aV = w
		aW = x
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto r
bB:
	l3 = m.Env.PyList_Append(m, i, aP)
	a = m.M
	if 0 <= l3 {
		goto r
	}
	K = i
	aT = cS
	aU = v
	aV = w
	aW = x
	goto g
cG:
	mk = m.Env.PyObject_GetAttr(m, cY, ft)
	a = m.M
	t = mk
	goto cH
cE:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto p
	}
	fE = fD
	goto cF
cB:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fV {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fV + 1
dd:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aX != 0 {
		goto de
	}
	c9 = 0
bD:
	h0 = c8
	h1 = c9
	h2 = y
	goto bf
de:
	fW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fW {
		c9 = aX
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fW + 1
	c9 = aX
	goto bD
bE:
	da = 1
	an = aZ
	db = bC
	ao = bD
	goto bl
cu:
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dc = mG
df:
	L = *(*int32)(unsafe.Add(a, uint32(dc)))
	if L == 0 {
		goto dg
	}
	mH = m.G5
	if L != mH {
		goto dh
	}
dg:
	f2 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if f2 != 0 {
		dc = f2
		goto df
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	aZ = aY
	bC = aY
	bD = aY
di:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f5 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = f5 + 1
dj:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f6
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ap = m.Env.PyObject_VectorcallMethod(m, mK, b+56, int32(-2147483647), f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto bF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bF:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f9
	if ap == f9 {
		goto bE
	}
	ga = Fn10450(m, l0, ap, b+52)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gb {
		goto bG
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gc
	if gc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if ga == 1 {
		goto dk
	}
	if ga != 0 {
		goto bE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gd {
		goto bH
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ge
	if ge != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	a3 = aZ
	dt = by
	at = bz
	au = bA
	hd = bC
	a4 = bD
	goto bh
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	f3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = f3 + 1
dl:
	bB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bB
	f4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f4 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = f4 + 1
dm:
	mI = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	aZ = mI
	bC = L
	bD = bB
	goto di
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bz
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bE == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		goto ax
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gg
	if gg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bs = b
	goto m
cv:
	aq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi + 1
dn:
	ar = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	if ar == 0 {
		e = aq
		z = 0
		goto aq
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		e = aq
		z = ar
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gj + 1
	e = aq
	z = ar
	goto aq
cw:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto do
	}
	mN = m.G11
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gm, mO)
	a = m.M
	if mP == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	gn = Fn10277(m, df)
	a = m.M
	if gn == 0 {
		goto bg
	}
	A = gn
	goto bm
cx:
	mT = m.Env.PyObject_GetAttr(m, A, gp)
	a = m.M
	g = mT
	goto cy
cz:
	gr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gr {
		goto bI
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gs
	if gs != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bI:
	if e == g {
		bG = 1
		goto ay
	}
	mU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+84))
	if -1 < mV {
		goto az
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if mW&64 == 0 {
		goto az
	}
	mX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(mX)+84))
	if -1 < gt {
		goto bJ
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if mY&64 == 0 {
		goto bJ
	}
	gu = 1
	if e == g {
		a1 = gu
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if dg == 0 {
		goto dp
	}
	gv = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if 1 <= gv {
		goto dq
	}
	gz = 0
dr:
	bG = gz
ay:
	gH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gH {
		goto bK
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gI
	if gI != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bK:
	if N == 0 {
		goto bL
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if m7 == z {
		goto bL
	}
	m8 = m.Env.PyException_SetTraceback(m, N, z)
	a = m.M
bL:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = N
	if bH == 0 {
		goto aA
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gJ {
		goto aA
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gK
	if gK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aA:
	if e == 0 {
		goto aB
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gL {
		goto aB
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gM
	if gM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	if z == 0 {
		goto aC
	}
	gN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gN {
		goto aC
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gO
	if gO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	if bG != 0 {
		goto ds
	}
	dz = bI
	dA = 284
	goto ac
az:
	m6 = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	bG = m6
	goto ay
bJ:
	if gt&67108864 == 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= dk {
		goto dt
	}
	dq = 0
bM:
	bG = dq
	goto ay
h:
	gz = a1
	goto dr
dp:
	dj = e
du:
	if dj == 0 {
		goto dv
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dj)+128))
	if gy != g {
		dj = gy
		goto du
	}
	a1 = gu
	goto h
dq:
	dh = dg + 16
	di = gv + -1
dw:
	gw = *(*int32)(unsafe.Add(a, uint32(dh)))
	gx = base.B2i32(gw == g)
	if gw == g {
		a1 = gx
		goto h
	}
	if di != 0 {
		dh = dh + 4
		di = di + -1
		goto dw
	}
	a1 = gx
	goto h
dv:
	mZ = m.G14
	a1 = base.B2i32(g == mZ)
	goto h
dt:
	dl = g + 16
	gA = dk
dx:
	m0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if e == m0 {
		goto dy
	}
	gB = gA + -1
	if gB != 0 {
		dl = dl + 4
		gA = gB
		goto dx
	}
	dm = 0
dz:
	as = *(*int32)(unsafe.Add(a, uint32(g+16+dm<<2)))
	m1 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+84))
	if -1 < m2 {
		goto i
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if m3&64 == 0 {
		goto i
	}
	bF = 1
	if e == as {
		a2 = bF
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if dn == 0 {
		goto dA
	}
	gC = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if gC < 1 {
		goto i
	}
	do = dn + 16
	gD = gC
dB:
	m4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if m4 == as {
		a2 = bF
		goto j
	}
	gE = gD + -1
	if gE == 0 {
		goto i
	}
	do = do + 4
	gD = gE
	goto dB
dy:
	dq = 1
	goto bM
j:
	dq = a2
	goto bM
dC:
	a2 = 0
	goto j
i:
	gG = dm + 1
	if gG != dk {
		dm = gG
		goto dz
	}
	goto dC
dA:
	dp = e
dD:
	if dp == 0 {
		goto dE
	}
	gF = *(*int32)(unsafe.Add(a, uint32(dp)+128))
	if gF != as {
		dp = gF
		goto dD
	}
	a2 = bF
	goto j
dE:
	m5 = m.G14
	if as == m5 {
		a2 = bF
		goto j
	}
	goto i
ds:
	gP = m.G1
	Fn10270(m, gP+14349, 284, gP+1767)
	a = m.M
	Fn10453(m, l1, b+44, b+40, b+48)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gQ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	gR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gR {
		gS = B
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gR + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gS = m9
dG:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gT {
		goto bN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gU
	if gU != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gV {
		goto bO
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = gW
	if gW != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bO:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gX
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == gX {
		goto aD
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gY {
		goto aD
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gZ
	if gZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g0 {
		goto bP
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g1
	if g1 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g2
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bK == g2 {
		goto aE
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto aE
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aE:
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = db
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6
	if bL == g6 {
		goto aF
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g7 {
		goto aF
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g8
	if g8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aF:
	if ao == 0 {
		goto aG
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g9 {
		goto aG
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ha
	if ha != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	if an == 0 {
		goto aH
	}
	hb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aH:
	da = 0
	goto bl
cp:
	hA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dt
	nc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nc
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hB
	if bQ == hB {
		goto aI
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hC {
		goto aI
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hD
	if hD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aI:
	if at == 0 {
		goto aJ
	}
	hE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hE {
		goto aJ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hF
	if hF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	if au == 0 {
		ah = l0
		aN = b
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hG {
		ah = l0
		aN = b
		goto b
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hH
	if hH != 0 {
		ah = l0
		aN = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ah = l0
	aN = b
	goto b
cr:
	dv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hy {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hy + 1
dH:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if a5 != 0 {
		goto dI
	}
	dw = 0
bQ:
	dx = C
	aw = dv
	a6 = dw
	goto cs
dI:
	hz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hz {
		dw = a5
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hz + 1
	dw = a5
	goto bQ
bR:
	dD = 1
	dE = bW
	dF = bX
	dG = bb
	goto a9
cf:
	no = *(*int32)(unsafe.Add(a, uint32(p)+92))
	dH = no
dJ:
	P = *(*int32)(unsafe.Add(a, uint32(dH)))
	if P == 0 {
		goto dK
	}
	np = m.G5
	if P != np {
		goto dL
	}
dK:
	ia = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if ia != 0 {
		dH = ia
		goto dJ
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bW = ba
	bX = ba
	bb = ba
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	id = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < id {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = id + 1
dN:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ie
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	az = m.Env.PyObject_VectorcallMethod(m, ns, b+56, int32(-2147483647), ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	ig = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ig {
		goto bS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ih
	if ih != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bS:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ii
	if az == ii {
		goto bR
	}
	ij = Fn10450(m, l0, az, b+52)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ik {
		goto bT
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = il
	if il != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if ij == 1 {
		goto dO
	}
	if ij != 0 {
		goto bR
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	im = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < im {
		goto bU
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = in
	if in != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aD = p
	jl = dB
	jm = dC
	dY = a7
	dZ = a8
	d0 = a9
	jn = bW
	bf = bX
	bg = bb
	goto a7
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ib = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ib {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ib + 1
dP:
	bV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	ic = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ic {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ic + 1
dQ:
	nq = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	bW = P
	bX = bV
	bb = nq
	goto dM
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bX
	nt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nt
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8
	nu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ny
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h7
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bY == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < io {
		goto aK
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ip
	if ip != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bs = b
	goto m
cg:
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	ir = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ir {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ir + 1
dR:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	if aB == 0 {
		f = aA
		D = 0
		goto W
	}
	is = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < is {
		f = aA
		D = aB
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = is + 1
	f = aA
	D = aB
	goto W
ch:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto dS
	}
	nB = m.G11
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = m.Env.PyErr_GivenExceptionMatches(m, iv, nC)
	a = m.M
	if nD == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	iw = Fn10277(m, dK)
	a = m.M
	if iw == 0 {
		goto a3
	}
	E = iw
	goto ba
ci:
	nH = m.Env.PyObject_GetAttr(m, E, ix)
	a = m.M
	h = nH
	goto cj
Y:
	nU = m.Env.PyErr_GivenExceptionMatches(m, f, h)
	a = m.M
	b0 = nU
	goto X
bc:
	if iB&67108864 == 0 {
		goto Y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= dP {
		goto dT
	}
	dV = 0
bV:
	b0 = dV
	goto X
f:
	iH = bd
	goto cm
ck:
	dO = f
dU:
	if dO == 0 {
		goto dV
	}
	iG = *(*int32)(unsafe.Add(a, uint32(dO)+128))
	if iG != h {
		dO = iG
		goto dU
	}
	bd = iC
	goto f
cl:
	dM = dL + 16
	dN = iD + -1
dW:
	iE = *(*int32)(unsafe.Add(a, uint32(dM)))
	iF = base.B2i32(iE == h)
	if iE == h {
		bd = iF
		goto f
	}
	if dN != 0 {
		dM = dM + 4
		dN = dN + -1
		goto dW
	}
	bd = iF
	goto f
dV:
	nN = m.G14
	bd = base.B2i32(h == nN)
	goto f
dT:
	dQ = h + 16
	iI = dP
dX:
	nO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if f == nO {
		goto dY
	}
	iJ = iI + -1
	if iJ != 0 {
		dQ = dQ + 4
		iI = iJ
		goto dX
	}
	dR = 0
dZ:
	aC = *(*int32)(unsafe.Add(a, uint32(h+16+dR<<2)))
	nP = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+84))
	if -1 < nQ {
		goto k
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if nR&64 == 0 {
		goto k
	}
	bZ = 1
	if f == aC {
		be = bZ
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dS == 0 {
		goto d0
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if iK < 1 {
		goto k
	}
	dT = dS + 16
	iL = iK
d1:
	nS = *(*int32)(unsafe.Add(a, uint32(dT)))
	if nS == aC {
		be = bZ
		goto l
	}
	iM = iL + -1
	if iM == 0 {
		goto k
	}
	dT = dT + 4
	iL = iM
	goto d1
dY:
	dV = 1
	goto bV
l:
	dV = be
	goto bV
d2:
	be = 0
	goto l
k:
	iO = dR + 1
	if iO != dP {
		dR = iO
		goto dZ
	}
	goto d2
d0:
	dU = f
d3:
	if dU == 0 {
		goto d4
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dU)+128))
	if iN != aC {
		dU = iN
		goto d3
	}
	be = bZ
	goto l
d4:
	nT = m.G14
	if aC == nT {
		be = bZ
		goto l
	}
	goto k
cn:
	iX = m.G1
	Fn10270(m, iX+14349, 284, iX+1767)
	a = m.M
	Fn10453(m, p, b+44, b+40, b+48)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iY {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = iY + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	iZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iZ {
		i0 = F
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = iZ + 1
	nX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i0 = nX
d6:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < i1 {
		goto bW
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = i2
	if i2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bW:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < i3 {
		goto bX
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = i4
	if i4 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bX:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i5
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b3 == i5 {
		goto aL
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i6 {
		goto aL
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i7
	if i7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i8 {
		goto bY
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i9
	if i9 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bY:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ja
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b4 == ja {
		goto aM
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jb {
		goto aM
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jc
	if jc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aM:
	jd = *(*int32)(unsafe.Add(a, uint32(p)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(jd)))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(jd))) = nY
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = je
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b5 == je {
		goto aN
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jf {
		goto aN
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jg
	if jg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aN:
	if b7 == 0 {
		goto aO
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jh {
		goto aO
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ji
	if ji != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aO:
	if b6 == 0 {
		goto aP
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jj {
		goto aP
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jk
	if jk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aP:
	dD = 0
	goto a9
cc:
	jK = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(jK)))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(jK))) = n1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cc == 0 {
		goto aQ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jL {
		goto aQ
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jM
	if jM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aQ:
	if ce == 0 {
		goto aR
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jN {
		goto aR
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jO
	if jO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aR:
	if cd == 0 {
		goto aS
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jP {
		goto aS
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jQ
	if jQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aS:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cg == 0 {
		goto bZ
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	if n2 == aG {
		goto bZ
	}
	n3 = m.Env.PyException_SetTraceback(m, cg, aG)
	a = m.M
bZ:
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = cg
	if ch == 0 {
		goto aT
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jR {
		goto aT
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jS
	if jS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aT:
	if cf == 0 {
		goto aU
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jT {
		goto aU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jU
	if jU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aU:
	if aG == 0 {
		goto aV
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jV {
		goto aV
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jW
	if jW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aV:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	d4 = aD
	d5 = ae
	d6 = jl
	d7 = jm
	d8 = dY
	d9 = dZ
	ea = d0
	goto P
ce:
	d2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jI {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = jI + 1
d7:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bh != 0 {
		goto d8
	}
	d3 = 0
b0:
	jY = G
	bi = d3
	bj = d2
	goto a4
d8:
	jJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jJ {
		d3 = bh
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = jJ + 1
	d3 = bh
	goto b0
b8:
	oe = *(*int32)(unsafe.Add(a, uint32(af)+4))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+84))
	if -1 < of {
		goto s
	}
	if -1 < kK {
		goto s
	}
	og = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if og&1073741824 == 0 {
		goto s
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if oh&64 == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if eh == 0 {
		goto d9
	}
	kL = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if kL < 1 {
		H = aI
		I = aJ
		goto e
	}
	ei = eh + 16
	kM = kL
ea:
	oi = *(*int32)(unsafe.Add(a, uint32(ei)))
	if oi == S {
		goto z
	}
	kN = kM + -1
	if kN == 0 {
		H = aI
		I = aJ
		goto e
	}
	ei = ei + 4
	kM = kN
	goto ea
s:
	ok = m.Env.PyErr_GivenExceptionMatches(m, af, S)
	a = m.M
	ek = ok
	goto a0
d9:
	ej = af
eb:
	if ej == 0 {
		goto ec
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ej)+128))
	if kO != S {
		ej = kO
		goto eb
	}
	goto z
ec:
	oj = m.G14
	ek = base.B2i32(S == oj)
	goto a0
ca:
	kT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kT {
		goto b1
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kU
	if kU != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b1:
	kV = m.Env.PyThreadState_Get(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cz == 0 {
		goto b2
	}
	op = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if op == aL {
		goto b2
	}
	oq = m.Env.PyException_SetTraceback(m, cz, aL)
	a = m.M
b2:
	cA = *(*int32)(unsafe.Add(a, uint32(kV)+88))
	*(*int32)(unsafe.Add(a, uint32(kV)+88)) = cz
	if cA == 0 {
		goto aW
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kW {
		goto aW
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kX
	if kX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aW:
	if cy == 0 {
		goto aX
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kY {
		goto aX
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kZ
	if kZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aX:
	if aL == 0 {
		goto aY
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < k0 {
		goto aY
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = k1
	if k1 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el
	or = m.G1
	H = 301
	I = or + 1767
	goto e
}
func Fn14453(m *base.Module, l0 int32) int32 {
	a := m.M
	var j9, i, ka, dx, kb, kc, kd, dy, dz, bO, cC, dA, dB, dC, dD, dE int32
	var dF, cD, ke, kf, kg, kh, cE, dG, cF, dH, ki, dI, cG, kj, dJ, kk int32
	var dK, dL, dM, dN, dO, dP, dQ, cH, L, ba, dR, dS, cI, kl, km, aZ int32
	var bP, aK, kn, ko, dT, dU, kp, dV, dW, cJ, bb, kq, kr, cK, bQ, cL int32
	var cM, bR, bS, cN, cO, bT, cP, ks, kt, dX, dY, bU, ku, bV, dZ, d0 int32
	var kv, d1, d2, cQ, bW, d3, kw, d4, d5, cR, cS, d6, d7, d8, d9, ea int32
	var cT, eb, ec, kx, ky, kz, ed, kA, ee, kB, kC, ef, bc, eg, eh, ei int32
	var ej, kD, kE, ek, kF, kG, kH, kI, cU, kJ, kK, kL, kM, cV, kN, kO int32
	var el, kP, kQ, kR, kS, kT, kU, aL, kV, kW, kX, em, a0, en, eo, kY int32
	var kZ, k0, ep, eq, bX, k1, k2, a1, er, k3, k4, k5, es, et, eu, k6 int32
	var k7, aM, ev, k8, ew, a2, cW, cX, cY, cZ, c0, k9, la, lb, ex, ey int32
	var ez, eA, eB, lc, ld, n, eC, bY, N, eD, eE, eF, eG, X, eH, eI int32
	var eJ, le, ah, eK, lf, lg, eL, eM, lh, li, aN, lj, eN, eO, lk, ll int32
	var lm, eP, eQ, eR, eS, eT, eU, eV, eW, ln, lo, a3, eX, eY, lp, lq int32
	var lr, eZ, e0, bZ, ls, lt, lu, lv, a4, e1, e2, lw, lx, ly, e3, e4 int32
	var b0, e5, lz, lA, aO, lB, c1, e6, lC, lD, lE, e7, e8, lF, lG, ap int32
	var lH, e9, lI, fa, lJ, lK, s, fb, fc, b1, bd, lL, lM, aq, lN, fd int32
	var lO, fe, lP, lQ, O, ff, fg, lR, lS, ar, lT, fh, lU, fi, lV, lW int32
	var R, fj, fk, c2, lX, lY, as, fl, lZ, fm, l1, fn, l2, l3, p, fo int32
	var fp, l4, l5, at, l6, fq, l7, fr, l8, l9, t, b2, b3, fs, ft, ma int32
	var mb, au, mc, fu, md, fv, me, mf, E, fw, fx, fy, mg, mh, av, mi int32
	var fz, mj, fA, mk, ml, P, fB, fC, c3, fD, d, mm, fE, fF, fG, mn int32
	var mo, fH, mp, mq, fI, mr, ms, fJ, mt, mu, fK, mv, mw, fL, mx, my int32
	var fM, mz, mA, fN, mB, mC, fO, mD, mE, fP, mF, mG, fQ, mH, mI, fR int32
	var mJ, mK, fS, mL, mM, mN, fT, mO, fU, fV, fW, mP, fX, fY, fZ, f0 int32
	var mQ, f1, f2, f3, mR, f4, f5, f6, mS, f7, f8, f9, mT, ga, gb, gc int32
	var mU, mV, mW, mX, mY, gd, ge, gf, mZ, c4, b4, gg, aw, gh, m0, m1 int32
	var m2, gi, gj, k, be, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, gk int32
	var gl, gm, nd, c5, b5, gn, ax, gp, gq, ne, nf, ng, gr, gs, bf, nh int32
	var ni, nj, nk, ay, nl, nm, c6, gt, b6, gu, nn, no, np, gv, gw, nq int32
	var nr, az, ns, gx, nt, gy, nu, nv, j, gz, gA, nw, nx, aA, ny, gB int32
	var nz, gC, nA, nB, l, gD, gE, nC, nD, aB, nE, gF, nF, gG, nG, nH int32
	var o, gH, gI, nI, nJ, aC, nK, gJ, nL, gK, nM, nN, q, gL, gM, nO int32
	var nP, aD, nQ, gN, nR, gO, nS, nT, u, gP, gQ, b7, b8, nU, nV, aE int32
	var gR, nW, gS, nX, gT, nY, nZ, F, gU, gV, n0, n1, aF, n2, gW, n3 int32
	var gX, n4, n5, Q, gY, gZ, bg, g0, e, n6, g1, g2, g3, n7, g4, g5 int32
	var g6, n8, g7, g8, g9, n9, oa, ha, ob, oc, hb, od, oe, hc, of, og int32
	var hd, oh, oi, he, oj, ok, hf, ol, hg, hh, hi, om, on, hj, oo, op int32
	var hk, oq, hl, hm, hn, ho, or, hp, hq, hr, os, hs, ht, hu, ot, ou int32
	var ov, ow, ox, hv, hw, hx, oy, c7, b9, hy, aG, hz, hA, oz, oA, oB int32
	var hB, hC, aH, hD, hE, hF, oC, oD, oE, hG, hH, oF, oG, oH, hI, hJ int32
	var bh, oI, oJ, oK, oL, S, oM, ca, oN, oO, hK, c8, oP, oQ, hL, oR int32
	var oS, c9, hM, oT, oU, oV, hN, hO, oW, oX, aP, hP, oY, oZ, a5, hQ int32
	var o0, o1, hR, hS, hT, hU, bi, o2, o3, o4, o5, T, o6, cb, o7, o8 int32
	var hV, da, o9, pa, hW, pb, pc, db, hX, pd, pe, pf, hY, hZ, pg, ph int32
	var aQ, h0, pi, pj, a6, h1, pk, pl, h2, h3, h4, h5, bj, pm, pn, po int32
	var pp, U, pq, cc, pr, ps, h6, dc, pt, pu, h7, pv, pw, dd, h8, px int32
	var py, pz, h9, ia, pA, pB, aR, ib, pC, pD, a7, ic, pE, pF, id, ie int32
	var ig, ih, bk, pG, pH, pI, pJ, V, pK, cd, pL, pM, ii, de, pN, pO int32
	var ij, pP, pQ, df, ik, pR, pS, pT, il, im, pU, pV, aS, in, pW, pX int32
	var a8, io, pY, pZ, ip, iq, ir, is, bl, p0, p1, p2, p3, aT, p4, bm int32
	var it, p5, p6, p7, iu, iv, iw, p8, p9, ai, dg, qa, qb, aI, qc, qd int32
	var aJ, qe, ix, qf, iy, qg, qh, aU, iz, iA, iB, qi, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, dh, qj, iK, qk, ql, iL, bn, qm, qn, qo, qp, aV int32
	var qq, iM, iN, qr, qs, qt, iO, iP, bo, qu, qv, qw, qx, W, qy, ce int32
	var qz, qA, iQ, iR, qB, qC, iS, qD, qE, iT, iU, qF, qG, qH, iV, iW int32
	var iX, iY, di, qI, iZ, qJ, qK, i0, i1, i2, i3, dj, qL, i4, qM, qN int32
	var i5, bp, qO, qP, qQ, qR, aW, qS, i6, i7, qT, qU, qV, i8, i9, a9 int32
	var ja, jb, qW, qX, qY, jc, jd, f, g, h, je, cf, dk, aX, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, dl, dm, dn, do int32
	var v, dp, dq, dr, jt, ju, jv, jw, jx, jy, jz, jA, G, H, I, J int32
	var K, ds, bq, br, bs, cg, aj, ak, al, am, an, ao, jB, jC, jD, jE int32
	var jF, jG, jH, jI, r, w, x, y, z, A, B, C, D, jJ, jK, ch int32
	var ci, cj, ck, cl, cm, cn, co, jL, jM, bt, bu, bv, bw, bx, by, bz int32
	var Y, Z, aa, ab, ac, ad, ae, jN, jO, bA, bB, bC, aY, bD, bE, jP int32
	var jQ, cp, cq, cr, cs, ct, jR, jS, bF, bG, bH, bI, cu, cv, cw, cx int32
	var jT, jU, bJ, bK, bL, cy, cz, cA, jV, jW, bM, bN, af, ag, jX, jY int32
	var jZ, qZ, q0, q1, dt, du, j0, j1, j2, j3, b, c, q2, j4, q3, q4 int32
	var dv, j5, cB, q5, j6, j7, q6, q7, q8, q9, ra, rb, j8, dw int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ki, lj, lB, nl, oM, o6, pq, pK, p4, qq, qy, qS
	j9 = m.G0
	i = j9 - 256
	m.G0 = i
	ka = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[168])))
	if dx == 0 {
		goto a4
	}
	if dx != l0 {
		goto a5
	}
	dw = 0
x:
	m.G0 = i + 256
	return dw
a4:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dy {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dy + 1
a6:
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[168]))) = l0
	bO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[169]))) = bO
	cC = 0
	if bO != 0 {
		goto a7
	}
	b = cC
	c = 1
a:
	q2 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[168])))
	if j4 == 0 {
		goto a8
	}
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[169])))
	if b^1|base.B2i32(q4 == 0) != 0 {
		cB = j4
		goto a9
	}
	dv = m.G1
	Fn14474(m, dv+719, c, dv+760)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[168])))
	if j5 == 0 {
		goto g
	}
	cB = j5
a9:
	q5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[168]))) = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j6 {
		goto g
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = j7
	if j7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
g:
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[168])))
	if rb != 0 {
		goto ba
	}
	j8 = -1
bb:
	dw = j8
	goto x
a5:
	kb = m.G1
	kc = m.G6
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+118774)
	a = m.M
	dw = -1
	goto x
a7:
	dA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dA {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dA + 1
bc:
	dB = m.G1
	dC = m.Env.PyImport_AddModuleRef(m, dB+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[170]))) = dC
	if dC == 0 {
		b = cC
		c = 1
		goto a
	}
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[171]))) = dE
	if dE == 0 {
		b = cC
		c = 1
		goto a
	}
	dF = 0
	cD = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[168])))
	kf = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[170])))
	kg = m.Env.PyObject_SetAttrString(m, ke, cD+106005, kf)
	a = m.M
	if !(dF <= kg) {
		b = dF
		c = 1
		goto a
	}
	kh = m.G7
	cE = *(*int32)(unsafe.Add(a, uint32(kh)))
	if cE&-65536 == 51314688 {
		goto bd
	}
	dG = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(cE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(cE)>>(uint(dG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	cF = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cF + 724
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cF + 61814
	dH = i + 48
	ki = m.Env.PyOS_snprintf(m, dH, int32(200), cF+92658, i+dG)
	a = m.M
	dI = 1
	cG = 0
	kj = m.Env.PyErr_WarnEx(m, cG, dH, dI)
	a = m.M
	if kj < cG {
		b = cG
		c = dI
		goto a
	}
bd:
	dJ = 0
	kk = m.G1
	dK = m.Env.PyTuple_New(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[172]))) = dK
	if dK == 0 {
		b = dJ
		c = 1
		goto a
	}
	dL = 0
	dM = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, dM+125401, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[173]))) = dN
	if dN == 0 {
		b = dL
		c = 1
		goto a
	}
	dO = 0
	dP = m.G1
	dQ = m.Env.PyUnicode_FromStringAndSize(m, dP+125401, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[174]))) = dQ
	if dQ == 0 {
		b = dO
		c = 1
		goto a
	}
	cH = 0
	L = m.Env.PyBytes_FromStringAndSize(m, cH, int32(2211))
	a = m.M
	if L == cH {
		b = cH
		c = 1
		goto a
	}
	ba = L + 16
	dR = 0
	dS = dR
	cI = dR
be:
	kl = m.G1
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl+648576+cI))))
	aZ = dS
	bP = km | 65280
	aK = cI + 1
bf:
	if bP&1 == 0 {
		goto bg
	}
	kn = m.G1
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn+648576+aK))))
	*(*uint8)(unsafe.Add(a, uint32(ba+aZ))) = uint8(ko)
	dT = 1
	bR = aZ + dT
	bS = aK + dT
bh:
	if 2211 <= uint32(bR) {
		goto bi
	}
	if bP&512 == 0 {
		dS = bR
		cI = bS
		goto be
	}
	aZ = bR
	bP = int32(uint32(bP) >> 1)
	aK = bS
	goto bf
bi:
	if bS != 1686 {
		goto bj
	}
	cN = 0
	cO = cN
	bT = cN
	cP = cN
bk:
	ks = m.G1
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks+648128+bT))))
	dX = kt & 63
	dY = 0
	bU = m.Env.PyUnicode_DecodeUTF8(m, ba+cO, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bU
	if bU == dY {
		bV = bU
		goto y
	}
	if uint32(cP) < 11 {
		bV = bU
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(i)+48))
	bV = ku
y:
	if bV != 0 {
		goto bl
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dZ {
		goto z
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d0
	if d0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	b = 0
	c = 1
	goto a
bg:
	dU = aK + 2
	kp = m.G1
	dV = kp + 648576 + aK
	dW = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	cJ = dW & 255
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(dV+1))))
	if dW <= -1 {
		goto bm
	}
	cK = dU
	bQ = bb
	cL = cJ
A:
	cM = bQ + 3
	if cM == 0 {
		goto bn
	}
	base.MemoryCopy(m, ba+aZ, ba+(aZ-(cL+bQ))+-3, cM)
bn:
	bR = cM + aZ
	bS = cK
	goto bh
bm:
	if !(base.I32_extend8_s(bb) < 0) {
		cK = dU
		bQ = bb & 31
		cL = bb<<2&384 + cJ
		goto A
	}
	kq = m.G1
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kq+648576+aK+2))))
	cK = aK + 3
	bQ = kr
	cL = bb<<7&16256 + cJ
	goto A
B:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	b = j2
	c = j3
	goto a
bj:
	qZ = m.G1
	q0 = m.G6
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	m.Env.PyErr_SetString(m, q1, qZ+90949)
	a = m.M
	dt = 0
	du = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < j0 {
		b = dt
		c = du
		goto a
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = j1
	if j1 != 0 {
		b = dt
		c = du
		goto a
	}
	j2 = dt
	j3 = du
	goto B
bo:
	cQ = d1
	bW = -40
bp:
	d3 = m.G1
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(d3+648528+bW+40))))
	d4 = kw & 511
	d5 = m.Env.PyBytes_FromStringAndSize(m, ba+cQ, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3+1023108+bW+580))) = d5
	if d5 != 0 {
		goto bq
	}
	cR = 0
	cS = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		b = cR
		c = cS
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 == 0 {
		j2 = cR
		j3 = cS
		goto B
	}
	b = cR
	c = cS
	goto a
bl:
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(kv+1023108+bT+140))) = bV
	d1 = cO + dX
	d2 = cP + 1
	if d2 != 100 {
		cO = d1
		bT = bT + 4
		cP = d2
		goto bk
	}
	goto bo
br:
	d9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d9 {
		goto C
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ea
	if ea != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	cT = 140
bs:
	eb = 0
	ec = 1
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx+1023108+cT)))
	kz = m.Env.PyObject_Hash(m, ky)
	a = m.M
	if kz == -1 {
		b = eb
		c = ec
		goto a
	}
	ed = cT + 4
	if ed != 580 {
		cT = ed
		goto bs
	}
	kA = m.G1
	ee = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[175]))) = ee
	if ee == 0 {
		b = eb
		c = ec
		goto a
	}
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB != 0 {
		goto f
	}
	kC = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = kC
	ef = 1
	bc = m.Env.PyTuple_Pack(m, ef, i)
	a = m.M
	if bc == 0 {
		goto bt
	}
	eg = m.G1
	eh = Fn14454(m, 0, eg+909872, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[176]))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ei {
		ek = eh
		goto bu
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ej
	if ej != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bv:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[176])))
	ek = kE
bu:
	if ek != 0 {
		goto D
	}
bt:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto D
	}
	b = 1
	c = ef
	goto a
bq:
	d8 = bW + 4
	if d8 != 0 {
		cQ = cQ + d4
		bW = d8
		goto bp
	}
	goto br
f:
	jZ = 1
	b = jZ
	c = jZ
	goto a
D:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG != 0 {
		goto f
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[177])))
	if kI == 0 {
		goto bw
	}
	cU = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[168])))
	kK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[178])))
	kL = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[179])))
	kM = m.Env.PyObject_SetAttr(m, kJ, kK, kL)
	a = m.M
	if kM < 0 {
		goto f
	}
bw:
	cV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cV == 0 {
		goto f
	}
	kN = m.G1
	kO = m.Env.PyDict_GetItemString(m, cV, kN+724)
	a = m.M
	if kO != 0 {
		goto bx
	}
	el = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[168])))
	kQ = m.Env.PyDict_SetItemString(m, cV, el+724, kP)
	a = m.M
	if kQ < 0 {
		goto f
	}
bx:
	kR = Fn14455(m)
	a = m.M
	if kR < 0 {
		goto f
	}
	kS = Fn14456(m)
	a = m.M
	if kS < 0 {
		goto f
	}
	kT = Fn14457(m)
	a = m.M
	if kT < 0 {
		goto f
	}
	kU = Fn14458(m)
	a = m.M
	if kU < 0 {
		goto f
	}
	aL = 1
	kV = Fn14459(m)
	a = m.M
	if !(0 <= kV) {
		b = aL
		c = 1
		goto a
	}
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[180])))
	em = 0
	a0 = Fn14460(m, kX, em, em)
	a = m.M
	if a0 == 0 {
		b = aL
		c = 52
		goto a
	}
	en = 0
	eo = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[169])))
	kZ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[180])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, a0)
	a = m.M
	if en <= k0 {
		goto by
	}
	cW = a0
	cX = 52
	cY = en
E:
	cZ = 0
	aj = cW
	ak = cX
	al = cY
	am = cZ
	an = cZ
	ao = cZ
h:
	jB = aj
	jC = ak
	jD = 0
	jE = al
	jF = am
	jG = an
	jH = ao
bz:
	jI = 0
	r = jB
	w = jC
	x = jD
	y = jE
	z = jI
	A = jF
	B = jG
	C = jH
	D = jI
d:
	jJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jJ {
		goto F
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jK
	if jK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if y == 0 {
		bt = w
		bu = x
		bv = z
		bw = A
		bx = B
		by = C
		bz = D
		goto m
	}
	ch = w
	ci = x
	cj = y
	ck = z
	cl = A
	cm = B
	cn = C
	co = D
bA:
	jL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jL {
		bt = ch
		bu = ci
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bz = co
		goto m
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jM
	if jM != 0 {
		bt = ch
		bu = ci
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bz = co
		goto m
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	bt = ch
	bu = ci
	bv = ck
	bw = cl
	bx = cm
	by = cn
	bz = co
m:
	if bw == 0 {
		bA = bt
		bB = bu
		bC = bv
		aY = bx
		bD = by
		bE = bz
		goto n
	}
	Y = bt
	Z = bu
	aa = bv
	ab = bw
	ac = bx
	ad = by
	ae = bz
i:
	jN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jN {
		bA = Y
		bB = Z
		bC = aa
		aY = ac
		bD = ad
		bE = ae
		goto n
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jO
	if jO != 0 {
		bA = Y
		bB = Z
		bC = aa
		aY = ac
		bD = ad
		bE = ae
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	bA = Y
	bB = Z
	bC = aa
	aY = ac
	bD = ad
	bE = ae
n:
	if aY == 0 {
		goto o
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jP {
		goto o
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jQ
	if jQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
o:
	if bD == 0 {
		bF = bA
		bG = bB
		bH = bC
		bI = bE
		goto p
	}
	cp = bA
	cq = bB
	cr = bC
	cs = bD
	ct = bE
bB:
	jR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jR {
		bF = cp
		bG = cq
		bH = cr
		bI = ct
		goto p
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jS
	if jS != 0 {
		bF = cp
		bG = cq
		bH = cr
		bI = ct
		goto p
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bF = cp
	bG = cq
	bH = cr
	bI = ct
p:
	if bG == 0 {
		bJ = bF
		bK = bH
		bL = bI
		goto q
	}
	cu = bF
	cv = bG
	cw = bH
	cx = bI
bC:
	jT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jT {
		bJ = cu
		bK = cw
		bL = cx
		goto q
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jU
	if jU != 0 {
		bJ = cu
		bK = cw
		bL = cx
		goto q
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	bJ = cu
	bK = cw
	bL = cx
q:
	if bL == 0 {
		bM = bJ
		bN = bK
		goto r
	}
	cy = bJ
	cz = bK
	cA = bL
bD:
	jV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jV {
		bM = cy
		bN = cz
		goto r
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jW
	if jW != 0 {
		bM = cy
		bN = cz
		goto r
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	bM = cy
	bN = cz
r:
	if bN == 0 {
		b = aL
		c = bM
		goto a
	}
	af = bM
	ag = bN
j:
	jX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jX {
		b = aL
		c = af
		goto a
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	if jY != 0 {
		b = aL
		c = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	b = aL
	c = af
	goto a
bE:
	c0 = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[169])))
	lb = m.Env.PyDict_SetItem(m, la, ew, a2)
	a = m.M
	if c0 <= lb {
		goto bF
	}
	ex = 0
	aj = aM
	ak = ev
	al = a2
	am = ex
	an = c0
	ao = ex
	goto h
by:
	ep = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ep {
		goto G
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eq
	if eq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
G:
	bX = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[181])))
	a1 = Fn14460(m, k2, bX, bX)
	a = m.M
	if a1 == 0 {
		b = aL
		c = 53
		goto a
	}
	er = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[169])))
	k4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[181])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, a1)
	a = m.M
	if !(0 <= k5) {
		cW = a1
		cX = 53
		cY = bX
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < es {
		goto H
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = et
	if et != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	eu = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[183])))
	aM = Fn14460(m, k7, i+48, 1)
	a = m.M
	if aM == 0 {
		b = 1
		c = 54
		goto a
	}
	ev = 54
	k8 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[182])))
	a2 = Fn14461(m, aM, ew)
	a = m.M
	if a2 != 0 {
		goto bE
	}
	cW = aM
	cX = ev
	cY = bX
	goto E
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	eA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ld
	n = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if n == 0 {
		b = 1
		c = 56
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eC + 1
bG:
	bY = 56
	N = Fn14462(m, n)
	a = m.M
	if N == 0 {
		eD = 0
		aj = n
		ak = bY
		al = n
		am = eD
		an = c0
		ao = eD
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eE {
		goto K
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	eG = 0
	X = Fn14463(m, N)
	a = m.M
	if X == 0 {
		eH = 0
		aj = n
		ak = bY
		al = eH
		am = N
		an = eH
		ao = eG
		goto h
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[184])))
	le = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[185])))
	ah = Fn14464(m, X, N, eJ, eJ, le)
	a = m.M
	if ah == 0 {
		aj = n
		ak = bY
		al = X
		am = N
		an = 0
		ao = eG
		goto h
	}
	if N == n {
		goto bH
	}
	eK = 0
	lf = m.G1
	lg = m.Env.PyDict_SetItemString(m, ah, lf+106098, n)
	a = m.M
	if lg < eK {
		aj = n
		ak = bY
		al = X
		am = N
		an = ah
		ao = eK
		goto h
	}
bH:
	eL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eL {
		goto L
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eM
	if eM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[184])))
	aN = Fn14465(m, X, li, N, ah)
	a = m.M
	if aN != 0 {
		goto bI
	}
	G = 56
	H = X
	I = N
	J = ah
	K = 0
e:
	ds = 0
	ch = G
	ci = ds
	cj = H
	ck = ds
	cl = I
	cm = J
	cn = K
	co = ds
	goto bA
l:
	cg = 0
	Y = bq
	Z = cg
	aa = br
	ab = bs
	ac = cg
	ad = cg
	ae = cg
	goto i
bI:
	lj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	eN = 0
	eO = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[169])))
	ll = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[184])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aN)
	a = m.M
	if !(eN <= lm) {
		aj = aN
		ak = 56
		al = X
		am = N
		an = ah
		ao = eN
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eP {
		goto M
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eQ
	if eQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eR {
		goto N
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eS
	if eS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	eT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eT {
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eU
	if eU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	eV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eV {
		goto P
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eW
	if eW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[184])))
	a3 = Fn14466(m, lo)
	a = m.M
	if a3 == 0 {
		b = 1
		c = 58
		goto a
	}
	eX = 0
	eY = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[169])))
	lq = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[186])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, a3)
	a = m.M
	if !(eX <= lr) {
		bq = 58
		br = eX
		bs = a3
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Q:
	bZ = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = lv
	a4 = Fn14467(m, i+48, 4)
	a = m.M
	if a4 == 0 {
		b = 1
		c = 60
		goto a
	}
	e1 = 0
	e2 = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[169])))
	lx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[189])))
	ly = m.Env.PyDict_SetItem(m, lw, lx, a4)
	a = m.M
	if !(e1 <= ly) {
		bq = 60
		br = e1
		bs = a4
		goto l
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
R:
	b0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[185])))
	lz = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[169])))
	lA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[190])))
	aO = Fn14468(m, b0+909712, e5, e5, lz, lA)
	a = m.M
	if aO == 0 {
		b = 1
		c = 62
		goto a
	}
	lB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	c1 = 0
	e6 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[169])))
	lD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[185])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aO)
	a = m.M
	if !(c1 <= lE) {
		bq = 62
		br = c1
		bs = aO
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e7 {
		goto S
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e8
	if e8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
S:
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[180])))
	ap = Fn14466(m, lG)
	a = m.M
	if ap == 0 {
		b = 1
		c = 103
		goto a
	}
	lH = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[191])))
	lI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if fa == 0 {
		goto bJ
	}
	lJ = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, ap, e9)
	a = m.M
	s = lJ
bK:
	if s != 0 {
		goto bL
	}
	bq = 103
	br = c1
	bs = ap
	goto l
bJ:
	lK = m.Env.PyObject_GetAttr(m, ap, e9)
	a = m.M
	s = lK
	goto bK
bL:
	fb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fb {
		goto T
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fc
	if fc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	b1 = 105
	bd = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[180])))
	aq = Fn14466(m, lM)
	a = m.M
	if aq == bd {
		jx = b1
		jy = s
		jz = bd
		goto U
	}
	lN = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[192])))
	lO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if fe == 0 {
		goto bM
	}
	lP = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, aq, fd)
	a = m.M
	O = lP
bN:
	if O == 0 {
		jt = b1
		ju = s
		jv = aq
		jw = bd
		goto V
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ff {
		goto W
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fg
	if fg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[180])))
	ar = Fn14466(m, lS)
	a = m.M
	if ar != 0 {
		goto bO
	}
	G = b1
	H = s
	I = 0
	J = O
	K = bd
	goto e
U:
	jA = 0
	G = jx
	H = jy
	I = jA
	J = jA
	K = jz
	goto e
bM:
	lQ = m.Env.PyObject_GetAttr(m, aq, fd)
	a = m.M
	O = lQ
	goto bN
V:
	G = jt
	H = ju
	I = jv
	J = 0
	K = jw
	goto e
bO:
	lT = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[193])))
	lU = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fi == 0 {
		goto bP
	}
	lV = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, ar, fh)
	a = m.M
	R = lV
bQ:
	if R == 0 {
		G = b1
		H = s
		I = ar
		J = O
		K = bd
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fj {
		goto X
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fk
	if fk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	c2 = 0
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[180])))
	as = Fn14466(m, lY)
	a = m.M
	if as != 0 {
		goto bR
	}
	fl = 0
	b2 = fl
	b3 = fl
s:
	dp = 0
	dq = b2
	dr = b3
Y:
	r = R
	w = 106
	x = dp
	y = s
	z = c2
	A = dq
	B = O
	C = dr
	D = 0
	goto d
bP:
	lW = m.Env.PyObject_GetAttr(m, ar, fh)
	a = m.M
	R = lW
	goto bQ
bS:
	fs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fs {
		goto Z
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ft
	if ft != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[180])))
	au = Fn14466(m, mb)
	a = m.M
	if au != 0 {
		goto bT
	}
	dp = t
	dq = 0
	dr = p
	goto Y
bR:
	lZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[194])))
	l1 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if fn == 0 {
		goto bU
	}
	l2 = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, as, fm)
	a = m.M
	p = l2
bV:
	if p != 0 {
		goto bW
	}
	b2 = as
	b3 = 0
	goto s
bU:
	l3 = m.Env.PyObject_GetAttr(m, as, fm)
	a = m.M
	p = l3
	goto bV
bW:
	fo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aa:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[180])))
	at = Fn14466(m, l5)
	a = m.M
	if at == 0 {
		b2 = 0
		b3 = p
		goto s
	}
	l6 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[195])))
	l7 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if fr == 0 {
		goto bX
	}
	l8 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, at, fq)
	a = m.M
	t = l8
bY:
	if t != 0 {
		goto bS
	}
	b2 = at
	b3 = p
	goto s
bX:
	l9 = m.Env.PyObject_GetAttr(m, at, fq)
	a = m.M
	t = l9
	goto bY
bT:
	mc = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[196])))
	md = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if fv == 0 {
		goto bZ
	}
	me = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, au, fu)
	a = m.M
	E = me
b0:
	if E == 0 {
		dp = t
		dq = au
		dr = p
		goto Y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fw {
		goto ab
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fx
	if fx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ab:
	fy = 107
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[181])))
	av = Fn14466(m, mh)
	a = m.M
	if av != 0 {
		goto b1
	}
	r = R
	w = fy
	x = t
	y = s
	z = c2
	A = 0
	B = O
	C = p
	D = E
	goto d
bZ:
	mf = m.Env.PyObject_GetAttr(m, au, fu)
	a = m.M
	E = mf
	goto b0
b1:
	mi = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[197])))
	mj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if fA == 0 {
		goto b2
	}
	mk = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, av, fz)
	a = m.M
	P = mk
b3:
	if P == 0 {
		r = R
		w = fy
		x = t
		y = s
		z = c2
		A = av
		B = O
		C = p
		D = E
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fB {
		goto ac
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fC
	if fC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	c3 = 103
	fD = 0
	d = m.Env.PySet_New(m, fD)
	a = m.M
	if d != 0 {
		goto b4
	}
	r = R
	w = c3
	x = t
	y = s
	z = P
	A = fD
	B = O
	C = p
	D = E
	goto d
b2:
	ml = m.Env.PyObject_GetAttr(m, av, fz)
	a = m.M
	P = ml
	goto b3
b4:
	mm = m.Env.PySet_Add(m, d, s)
	a = m.M
	if mm < 0 {
		v = s
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fE {
		goto ad
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fF
	if fF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	fG = 0
	mn = m.G36
	mo = m.Env.PySet_Add(m, d, mn)
	a = m.M
	if mo < fG {
		v = fG
		goto c
	}
	fH = 0
	mp = m.G35
	mq = m.Env.PySet_Add(m, d, mp)
	a = m.M
	if mq < fH {
		v = fH
		goto c
	}
	fI = 0
	mr = m.G59
	ms = m.Env.PySet_Add(m, d, mr)
	a = m.M
	if ms < fI {
		v = fI
		goto c
	}
	fJ = 0
	mt = m.G52
	mu = m.Env.PySet_Add(m, d, mt)
	a = m.M
	if mu < fJ {
		v = fJ
		goto c
	}
	fK = 0
	mv = m.G17
	mw = m.Env.PySet_Add(m, d, mv)
	a = m.M
	if mw < fK {
		v = fK
		goto c
	}
	fL = 0
	mx = m.G21
	my = m.Env.PySet_Add(m, d, mx)
	a = m.M
	if my < fL {
		v = fL
		goto c
	}
	fM = 0
	mz = m.G37
	mA = m.Env.PySet_Add(m, d, mz)
	a = m.M
	if mA < fM {
		v = fM
		goto c
	}
	fN = 0
	mB = m.G28
	mC = m.Env.PySet_Add(m, d, mB)
	a = m.M
	if mC < fN {
		v = fN
		goto c
	}
	fO = 0
	mD = m.G62
	mE = m.Env.PySet_Add(m, d, mD)
	a = m.M
	if mE < fO {
		v = fO
		goto c
	}
	fP = 0
	mF = m.G8
	mG = m.Env.PySet_Add(m, d, mF)
	a = m.M
	if mG < fP {
		v = fP
		goto c
	}
	fQ = 0
	mH = m.G53
	mI = m.Env.PySet_Add(m, d, mH)
	a = m.M
	if mI < fQ {
		v = fQ
		goto c
	}
	fR = 0
	mJ = m.G60
	mK = m.Env.PySet_Add(m, d, mJ)
	a = m.M
	if mK < fR {
		v = fR
		goto c
	}
	fS = 0
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[198])))
	mN = m.Env.PySet_Add(m, d, mM)
	a = m.M
	if mN < fS {
		v = fS
		goto c
	}
	fT = 0
	mO = m.Env.PySet_Add(m, d, O)
	a = m.M
	if mO < fT {
		v = fT
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fU {
		goto ae
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fV
	if fV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	fW = 0
	mP = m.Env.PySet_Add(m, d, R)
	a = m.M
	if fW <= mP {
		goto b5
	}
	r = R
	w = c3
	x = t
	y = fW
	z = P
	A = d
	B = 0
	C = p
	D = E
	goto d
c:
	r = R
	w = c3
	x = t
	y = v
	z = P
	A = d
	B = O
	C = p
	D = E
	goto d
b5:
	fX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fX {
		goto af
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fY
	if fY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	fZ = 0
	f0 = 103
	mQ = m.Env.PySet_Add(m, d, p)
	a = m.M
	if !(fZ <= mQ) {
		Y = f0
		Z = t
		aa = P
		ab = d
		ac = fZ
		ad = p
		ae = E
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto ag
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	f3 = 0
	mR = m.Env.PySet_Add(m, d, t)
	a = m.M
	if f3 <= mR {
		goto b6
	}
	dl = t
	dm = P
	dn = f3
	do = E
ah:
	Y = f0
	Z = dl
	aa = dm
	ab = d
	ac = 0
	ad = dn
	ae = do
	goto i
b6:
	f4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f5
	if f5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	f6 = 0
	mS = m.Env.PySet_Add(m, d, E)
	a = m.M
	if !(f6 <= mS) {
		dl = f6
		dm = P
		dn = 0
		do = E
		goto ah
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f7 {
		goto aj
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f8
	if f8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	f9 = 0
	mT = m.Env.PySet_Add(m, d, P)
	a = m.M
	if f9 <= mT {
		goto b7
	}
	jq = P
	jr = f9
b8:
	js = 0
	dl = js
	dm = jq
	dn = js
	do = jr
	goto ah
b7:
	ga = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ga {
		goto ak
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gb
	if gb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	gc = 0
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[199])))
	mW = m.Env.PySet_Add(m, d, mV)
	a = m.M
	if mW < gc {
		goto al
	}
	mX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mY = m.G62
	if mX != mY {
		goto b9
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)))
	if gd <= 1073741823 {
		goto ca
	}
	aw = d
t:
	gh = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[169])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[200])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, aw)
	a = m.M
	if 0 <= m2 {
		goto cb
	}
	af = 103
	ag = aw
	goto j
al:
	jq = 0
	jr = gc
	goto b8
am:
	if 1073741823 < c4 {
		aw = b4
		goto t
	}
	gg = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gg
	if gg != 0 {
		aw = b4
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aw = b4
	goto t
b9:
	gf = m.Env.PyFrozenSet_New(m, d)
	a = m.M
	if gf == 0 {
		goto al
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = mZ
	b4 = gf
	goto am
ca:
	ge = gd + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ge
	c4 = ge
	b4 = d
	goto am
cb:
	gi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gi {
		goto an
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gj
	if gj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
an:
	k = m.Env.PySet_New(m, int32(0))
	a = m.M
	if k == 0 {
		b = 1
		c = 108
		goto a
	}
	be = 108
	m3 = m.G20
	m4 = m.Env.PySet_Add(m, k, m3)
	a = m.M
	if m4 < 0 {
		af = be
		ag = k
		goto j
	}
	m5 = m.G9
	m6 = m.Env.PySet_Add(m, k, m5)
	a = m.M
	if m6 < 0 {
		af = be
		ag = k
		goto j
	}
	m7 = m.G56
	m8 = m.Env.PySet_Add(m, k, m7)
	a = m.M
	if m8 < 0 {
		af = be
		ag = k
		goto j
	}
	m9 = m.G38
	na = m.Env.PySet_Add(m, k, m9)
	a = m.M
	if na < 0 {
		af = be
		ag = k
		goto j
	}
	nb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nc = m.G62
	if nb != nc {
		goto cc
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if gk <= 1073741823 {
		goto cd
	}
	ax = k
u:
	gp = 0
	gq = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[169])))
	nf = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[201])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, ax)
	a = m.M
	if gp <= ng {
		goto ce
	}
	bq = 108
	br = gp
	bs = ax
	goto l
ao:
	if 1073741823 < c5 {
		ax = b5
		goto u
	}
	gn = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gn
	if gn != 0 {
		ax = b5
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ax = b5
	goto u
cc:
	gm = m.Env.PyFrozenSet_New(m, k)
	a = m.M
	if gm == 0 {
		af = be
		ag = k
		goto j
	}
	nd = *(*int32)(unsafe.Add(a, uint32(k)))
	c5 = nd
	b5 = gm
	goto ao
cd:
	gl = gk + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	c5 = gl
	b5 = k
	goto ao
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gr {
		goto ap
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gs
	if gs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ap:
	bf = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[187])))
	ni = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[185])))
	nj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[169])))
	nk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[202])))
	ay = Fn14468(m, bf+909728, nh, ni, nj, nk)
	a = m.M
	if ay == 0 {
		b = 1
		c = 110
		goto a
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	nm = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = c6
	gt = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gt {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gt + 1
cf:
	b6 = 0
	gu = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[169])))
	no = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[187])))
	np = m.Env.PyDict_SetItem(m, nn, no, ay)
	a = m.M
	if b6 <= np {
		goto cg
	}
	jg = 110
	jh = ay
ch:
	ji = jg
	jj = 0
	jk = jh
ci:
	jl = ji
	jm = jj
	jn = jk
	jo = 0
cj:
	jp = 0
	Y = jl
	Z = jp
	aa = jm
	ab = jn
	ac = b6
	ad = jp
	ae = jo
	goto i
cg:
	gv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gv {
		goto aq
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gw
	if gw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[180])))
	az = Fn14466(m, nr)
	a = m.M
	if az == 0 {
		b = 1
		c = 164
		goto a
	}
	ns = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[191])))
	nt = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if gy == 0 {
		goto ck
	}
	nu = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, az, gx)
	a = m.M
	j = nu
cl:
	if j != 0 {
		goto cm
	}
	jg = 164
	jh = az
	goto ch
ck:
	nv = m.Env.PyObject_GetAttr(m, az, gx)
	a = m.M
	j = nv
	goto cl
cm:
	gz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gz {
		goto ar
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gA
	if gA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ar:
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[180])))
	aA = Fn14466(m, nx)
	a = m.M
	if aA == 0 {
		af = 164
		ag = j
		goto j
	}
	ny = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[193])))
	nz = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if gC == 0 {
		goto cn
	}
	nA = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, aA, gB)
	a = m.M
	l = nA
co:
	if l != 0 {
		goto cp
	}
	ji = 164
	jj = j
	jk = aA
	goto ci
cn:
	nB = m.Env.PyObject_GetAttr(m, aA, gB)
	a = m.M
	l = nB
	goto co
cp:
	gD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gD {
		goto as
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gE
	if gE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[180])))
	aB = Fn14466(m, nD)
	a = m.M
	if aB == 0 {
		cy = 164
		cz = j
		cA = l
		goto bD
	}
	nE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[194])))
	nF = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if gG == 0 {
		goto cq
	}
	nG = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, aB, gF)
	a = m.M
	o = nG
cr:
	if o != 0 {
		goto cs
	}
	jl = 164
	jm = j
	jn = aB
	jo = l
	goto cj
cq:
	nH = m.Env.PyObject_GetAttr(m, aB, gF)
	a = m.M
	o = nH
	goto cr
cs:
	gH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gH {
		goto at
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gI
	if gI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[180])))
	aC = Fn14466(m, nJ)
	a = m.M
	if aC == 0 {
		cu = 165
		cv = o
		cw = j
		cx = l
		goto bC
	}
	nK = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[196])))
	nL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if gK == 0 {
		goto ct
	}
	nM = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, aC, gJ)
	a = m.M
	q = nM
cu:
	if q != 0 {
		goto cv
	}
	Y = 165
	Z = o
	aa = j
	ab = aC
	ac = b6
	ad = 0
	ae = l
	goto i
ct:
	nN = m.Env.PyObject_GetAttr(m, aC, gJ)
	a = m.M
	q = nN
	goto cu
cv:
	gL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gL {
		goto au
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gM
	if gM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[180])))
	aD = Fn14466(m, nP)
	a = m.M
	if aD == 0 {
		cp = 166
		cq = o
		cr = j
		cs = q
		ct = l
		goto bB
	}
	nQ = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[192])))
	nR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if gO == 0 {
		goto cw
	}
	nS = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, aD, gN)
	a = m.M
	u = nS
cx:
	if u != 0 {
		goto cy
	}
	Y = 166
	Z = o
	aa = j
	ab = aD
	ac = b6
	ad = q
	ae = l
	goto i
cw:
	nT = m.Env.PyObject_GetAttr(m, aD, gN)
	a = m.M
	u = nT
	goto cx
cy:
	gP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gP {
		goto av
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gQ
	if gQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	b7 = 166
	b8 = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[180])))
	aE = Fn14466(m, nV)
	a = m.M
	if aE == 0 {
		gR = 0
		r = u
		w = b7
		x = o
		y = b8
		z = j
		A = gR
		B = gR
		C = q
		D = l
		goto d
	}
	nW = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[195])))
	nX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if gT == 0 {
		goto cz
	}
	nY = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, aE, gS)
	a = m.M
	F = nY
cA:
	if F != 0 {
		goto cB
	}
	r = u
	w = b7
	x = o
	y = b8
	z = j
	A = aE
	B = 0
	C = q
	D = l
	goto d
cz:
	nZ = m.Env.PyObject_GetAttr(m, aE, gS)
	a = m.M
	F = nZ
	goto cA
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gU {
		goto aw
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gV
	if gV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aw:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[181])))
	aF = Fn14466(m, n1)
	a = m.M
	if aF == 0 {
		r = u
		w = b7
		x = o
		y = b8
		z = j
		A = 0
		B = F
		C = q
		D = l
		goto d
	}
	n2 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[197])))
	n3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if gX == 0 {
		goto cC
	}
	n4 = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, aF, gW)
	a = m.M
	Q = n4
cD:
	if Q == 0 {
		r = u
		w = b7
		x = o
		y = b8
		z = j
		A = aF
		B = F
		C = q
		D = l
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gY {
		goto ax
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gZ
	if gZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ax:
	bg = 164
	g0 = 0
	e = m.Env.PySet_New(m, g0)
	a = m.M
	if e != 0 {
		goto cE
	}
	r = u
	w = bg
	x = o
	y = Q
	z = j
	A = g0
	B = F
	C = q
	D = l
	goto d
cC:
	n5 = m.Env.PyObject_GetAttr(m, aF, gW)
	a = m.M
	Q = n5
	goto cD
cE:
	n6 = m.Env.PySet_Add(m, e, j)
	a = m.M
	if n6 < 0 {
		jf = j
		goto ay
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g1 {
		goto az
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g2
	if g2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	g3 = 0
	n7 = m.Env.PySet_Add(m, e, l)
	a = m.M
	if n7 < g3 {
		jf = g3
		goto ay
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g4 {
		goto aA
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g5
	if g5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	g6 = 0
	n8 = m.Env.PySet_Add(m, e, o)
	a = m.M
	if g6 <= n8 {
		goto cF
	}
	r = u
	w = bg
	x = o
	y = Q
	z = 0
	A = e
	B = F
	C = q
	D = g6
	goto d
ay:
	r = u
	w = bg
	x = o
	y = Q
	z = jf
	A = e
	B = F
	C = q
	D = l
	goto d
cF:
	g7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g7 {
		goto aB
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g8
	if g8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	g9 = 0
	n9 = m.G36
	oa = m.Env.PySet_Add(m, e, n9)
	a = m.M
	if oa < g9 {
		aX = g9
		goto k
	}
	ha = 0
	ob = m.G35
	oc = m.Env.PySet_Add(m, e, ob)
	a = m.M
	if oc < ha {
		aX = ha
		goto k
	}
	hb = 0
	od = m.G59
	oe = m.Env.PySet_Add(m, e, od)
	a = m.M
	if oe < hb {
		aX = hb
		goto k
	}
	hc = 0
	of = m.G52
	og = m.Env.PySet_Add(m, e, of)
	a = m.M
	if og < hc {
		aX = hc
		goto k
	}
	hd = 0
	oh = m.G37
	oi = m.Env.PySet_Add(m, e, oh)
	a = m.M
	if oi < hd {
		aX = hd
		goto k
	}
	he = 0
	oj = m.G17
	ok = m.Env.PySet_Add(m, e, oj)
	a = m.M
	if ok < he {
		aX = he
		goto k
	}
	hf = 0
	ol = m.Env.PySet_Add(m, e, q)
	a = m.M
	if ol < hf {
		aX = hf
		goto k
	}
	hg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hg {
		goto aC
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hh
	if hh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	hi = 0
	om = m.G8
	on = m.Env.PySet_Add(m, e, om)
	a = m.M
	if on < hi {
		dk = hi
		goto v
	}
	hj = 0
	oo = m.G53
	op = m.Env.PySet_Add(m, e, oo)
	a = m.M
	if op < hj {
		dk = hj
		goto v
	}
	hk = 0
	oq = m.Env.PySet_Add(m, e, u)
	a = m.M
	if oq < hk {
		dk = hk
		goto v
	}
	hl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hl {
		goto aD
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hm
	if hm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	hn = 0
	ho = 164
	or = m.Env.PySet_Add(m, e, F)
	a = m.M
	if hn <= or {
		goto cG
	}
	G = ho
	H = Q
	I = e
	J = F
	K = hn
	goto e
k:
	jB = u
	jC = bg
	jD = aX
	jE = Q
	jF = e
	jG = F
	jH = q
	goto bz
v:
	aj = u
	ak = bg
	al = Q
	am = e
	an = F
	ao = dk
	goto h
cG:
	hp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hp {
		goto aE
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hq
	if hq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	hr = 0
	os = m.Env.PySet_Add(m, e, Q)
	a = m.M
	if !(hr <= os) {
		G = ho
		H = Q
		I = e
		J = hr
		K = 0
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hs {
		goto aF
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ht
	if ht != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	hu = 0
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[198])))
	ov = m.Env.PySet_Add(m, e, ou)
	a = m.M
	if ov < hu {
		goto aG
	}
	ow = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ox = m.G62
	if ow != ox {
		goto cH
	}
	hv = *(*int32)(unsafe.Add(a, uint32(e)))
	if hv <= 1073741823 {
		goto cI
	}
	aG = e
w:
	hz = 0
	hA = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[169])))
	oA = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[204])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, aG)
	a = m.M
	if hz <= oB {
		goto cJ
	}
	f = 164
	g = aG
	h = hz
b:
	je = 0
	G = f
	H = g
	I = h
	J = je
	K = je
	goto e
aG:
	cf = 0
	Y = 164
	Z = cf
	aa = hu
	ab = e
	ac = cf
	ad = cf
	ae = cf
	goto i
aH:
	if 1073741823 < c7 {
		aG = b9
		goto w
	}
	hy = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hy
	if hy != 0 {
		aG = b9
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aG = b9
	goto w
cH:
	hx = m.Env.PyFrozenSet_New(m, e)
	a = m.M
	if hx == 0 {
		goto aG
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = oy
	b9 = hx
	goto aH
cI:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hw
	c7 = hw
	b9 = e
	goto aH
cJ:
	hB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hB {
		goto aI
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hC
	if hC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		b = 1
		c = 168
		goto a
	}
	hD = 0
	hE = 168
	hF = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[169])))
	oD = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[205])))
	oE = m.Env.PyDict_SetItem(m, oC, oD, aH)
	a = m.M
	if oE < hD {
		f = hE
		g = aH
		h = hD
		goto b
	}
	hG = 0
	hH = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[169])))
	oG = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[206])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, aH)
	a = m.M
	if oH < hG {
		f = hE
		g = aH
		h = hG
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hI {
		goto aJ
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hJ
	if hJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	bh = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[207])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[185])))
	oK = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[169])))
	oL = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[208])))
	S = Fn14468(m, bh+909744, oI, oJ, oK, oL)
	a = m.M
	if S == 0 {
		b = 1
		c = 171
		goto a
	}
	oM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	ca = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[209])))
	hK = m.Env.PyObject_CallObject(m, oO, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = hK
	c8 = 171
	if hK == ca {
		f = c8
		g = S
		h = ca
		goto b
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[187])))
	hL = Fn14466(m, oQ)
	a = m.M
	if hL == 0 {
		f = c8
		g = S
		h = ca
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(S)+56))
	*(*int32)(unsafe.Add(a, uint32(oR)+8)) = hL
	oS = m.G2
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = oS + 8857
	c9 = 0
	hM = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[169])))
	oU = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[207])))
	oV = m.Env.PyDict_SetItem(m, oT, oU, S)
	a = m.M
	if oV < c9 {
		f = c8
		g = S
		h = c9
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hN {
		goto aK
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hO
	if hO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aK:
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[207])))
	aP = Fn14466(m, oX)
	a = m.M
	if aP == 0 {
		b = 1
		c = 178
		goto a
	}
	hP = 178
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[206])))
	a5 = Fn14466(m, oZ)
	a = m.M
	if a5 == 0 {
		f = hP
		g = aP
		h = c9
		goto b
	}
	hQ = 0
	o0 = m.G20
	o1 = m.Env.PyObject_SetItem(m, a5, o0, aP)
	a = m.M
	if !(hQ <= o1) {
		G = hP
		H = aP
		I = a5
		J = hQ
		K = 0
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hR {
		goto aL
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hS
	if hS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aL:
	hT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hT {
		goto aM
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hU
	if hU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aM:
	bi = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[210])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[185])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[169])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[211])))
	T = Fn14468(m, bi+909760, o2, o3, o4, o5)
	a = m.M
	if T == 0 {
		b = 1
		c = 180
		goto a
	}
	o6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	cb = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[209])))
	hV = m.Env.PyObject_CallObject(m, o8, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = hV
	da = 180
	if hV == cb {
		f = da
		g = T
		h = cb
		goto b
	}
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[187])))
	hW = Fn14466(m, pa)
	a = m.M
	if hW == 0 {
		f = da
		g = T
		h = cb
		goto b
	}
	pb = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(pb)+8)) = hW
	pc = m.G2
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = pc + 8858
	db = 0
	hX = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[169])))
	pe = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[210])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, T)
	a = m.M
	if pf < db {
		f = da
		g = T
		h = db
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hY {
		goto aN
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hZ
	if hZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aN:
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[210])))
	aQ = Fn14466(m, ph)
	a = m.M
	if aQ == 0 {
		b = 1
		c = 195
		goto a
	}
	h0 = 195
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[206])))
	a6 = Fn14466(m, pj)
	a = m.M
	if a6 == 0 {
		f = h0
		g = aQ
		h = db
		goto b
	}
	h1 = 0
	pk = m.G21
	pl = m.Env.PyObject_SetItem(m, a6, pk, aQ)
	a = m.M
	if !(h1 <= pl) {
		G = h0
		H = aQ
		I = a6
		J = h1
		K = 0
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h2 {
		goto aO
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h3
	if h3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h4 {
		goto aP
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h5
	if h5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aP:
	bj = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[212])))
	pn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[185])))
	po = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[169])))
	pp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[213])))
	U = Fn14468(m, bj+909776, pm, pn, po, pp)
	a = m.M
	if U == 0 {
		b = 1
		c = 197
		goto a
	}
	pq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	cc = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[209])))
	h6 = m.Env.PyObject_CallObject(m, ps, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = h6
	dc = 197
	if h6 == cc {
		f = dc
		g = U
		h = cc
		goto b
	}
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[187])))
	h7 = Fn14466(m, pu)
	a = m.M
	if h7 == 0 {
		f = dc
		g = U
		h = cc
		goto b
	}
	pv = *(*int32)(unsafe.Add(a, uint32(U)+56))
	*(*int32)(unsafe.Add(a, uint32(pv)+8)) = h7
	pw = m.G2
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = pw + 8859
	dd = 0
	h8 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[169])))
	py = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[212])))
	pz = m.Env.PyDict_SetItem(m, px, py, U)
	a = m.M
	if pz < dd {
		f = dc
		g = U
		h = dd
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h9 {
		goto aQ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ia
	if ia != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aQ:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[212])))
	aR = Fn14466(m, pB)
	a = m.M
	if aR == 0 {
		b = 1
		c = 203
		goto a
	}
	ib = 203
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[206])))
	a7 = Fn14466(m, pD)
	a = m.M
	if a7 == 0 {
		f = ib
		g = aR
		h = dd
		goto b
	}
	ic = 0
	pE = m.G9
	pF = m.Env.PyObject_SetItem(m, a7, pE, aR)
	a = m.M
	if !(ic <= pF) {
		G = ib
		H = aR
		I = a7
		J = ic
		K = 0
		goto e
	}
	id = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < id {
		goto aR
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ie
	if ie != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aR:
	ig = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ig {
		goto aS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ih
	if ih != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aS:
	bk = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[214])))
	pH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[185])))
	pI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[169])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[215])))
	V = Fn14468(m, bk+909792, pG, pH, pI, pJ)
	a = m.M
	if V == 0 {
		b = 1
		c = 205
		goto a
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	cd = 0
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[209])))
	ii = m.Env.PyObject_CallObject(m, pM, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = ii
	de = 205
	if ii == cd {
		f = de
		g = V
		h = cd
		goto b
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[187])))
	ij = Fn14466(m, pO)
	a = m.M
	if ij == 0 {
		f = de
		g = V
		h = cd
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(pP)+8)) = ij
	pQ = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = pQ + 8860
	df = 0
	ik = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[169])))
	pS = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[214])))
	pT = m.Env.PyDict_SetItem(m, pR, pS, V)
	a = m.M
	if pT < df {
		f = de
		g = V
		h = df
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < il {
		goto aT
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = im
	if im != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[214])))
	aS = Fn14466(m, pV)
	a = m.M
	if aS == 0 {
		b = 1
		c = 218
		goto a
	}
	in = 218
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[206])))
	a8 = Fn14466(m, pX)
	a = m.M
	if a8 == 0 {
		f = in
		g = aS
		h = df
		goto b
	}
	io = 0
	pY = m.G28
	pZ = m.Env.PyObject_SetItem(m, a8, pY, aS)
	a = m.M
	if !(io <= pZ) {
		G = in
		H = aS
		I = a8
		J = io
		K = 0
		goto e
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ip {
		goto aU
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iq
	if iq != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aU:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto aV
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aV:
	bl = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[216])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[185])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[169])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[217])))
	aT = Fn14468(m, bl+909808, p0, p1, p2, p3)
	a = m.M
	if aT == 0 {
		b = 1
		c = 220
		goto a
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	bm = 0
	it = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[169])))
	p6 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[216])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, aT)
	a = m.M
	if !(bm <= p7) {
		iu = 0
		G = 220
		H = aT
		I = iu
		J = iu
		K = bm
		goto e
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iv {
		goto aW
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iw
	if iw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aW:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[216])))
	ai = Fn14466(m, p9)
	a = m.M
	if ai == 0 {
		b = 1
		c = 222
		goto a
	}
	dg = 222
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[206])))
	aI = Fn14466(m, qb)
	a = m.M
	if aI == 0 {
		jx = dg
		jy = ai
		jz = bm
		goto U
	}
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[180])))
	aJ = Fn14466(m, qd)
	a = m.M
	if aJ == 0 {
		jt = dg
		ju = ai
		jv = aI
		jw = bm
		goto V
	}
	qe = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[218])))
	qf = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if iy == 0 {
		goto cK
	}
	qg = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, aJ, ix)
	a = m.M
	aU = qg
cL:
	if aU == 0 {
		G = dg
		H = ai
		I = aI
		J = aJ
		K = bm
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iz {
		goto aX
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iA
	if iA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	iB = 0
	qi = m.Env.PyObject_SetItem(m, aI, aU, ai)
	a = m.M
	if iB <= qi {
		goto cM
	}
	aj = aU
	ak = 222
	al = ai
	am = aI
	an = iB
	ao = 0
	goto h
cK:
	qh = m.Env.PyObject_GetAttr(m, aJ, ix)
	a = m.M
	aU = qh
	goto cL
cM:
	iC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iC {
		goto aY
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iD
	if iD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	iE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iE {
		goto aZ
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iF
	if iF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	iG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iG {
		goto a0
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iH
	if iH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[206])))
	dh = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[168])))
	qj = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(qj)+76))
	if iK == 0 {
		goto cN
	}
	qk = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, dh, iJ, 0)
	a = m.M
	iL = qk
cO:
	if 0 <= iL {
		goto cP
	}
	b = 1
	c = 224
	goto a
cN:
	ql = m.Env.PyObject_SetAttr(m, dh, iJ, int32(0))
	a = m.M
	iL = ql
	goto cO
cP:
	bn = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[219])))
	qn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[185])))
	qo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[169])))
	qp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[220])))
	aV = Fn14468(m, bn+909824, qm, qn, qo, qp)
	a = m.M
	if aV == 0 {
		b = 1
		c = 226
		goto a
	}
	qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	iM = 0
	iN = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[169])))
	qs = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[219])))
	qt = m.Env.PyDict_SetItem(m, qr, qs, aV)
	a = m.M
	if !(iM <= qt) {
		f = 226
		g = aV
		h = iM
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iO {
		goto a1
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iP
	if iP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	bo = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[221])))
	qv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[185])))
	qw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[169])))
	qx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[222])))
	W = Fn14468(m, bo+909840, qu, qv, qw, qx)
	a = m.M
	if W == 0 {
		b = 1
		c = 242
		goto a
	}
	qy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	ce = 0
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[209])))
	iQ = m.Env.PyObject_CallObject(m, qA, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = iQ
	iR = 242
	if iQ == ce {
		f = iR
		g = W
		h = ce
		goto b
	}
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[187])))
	iS = Fn14466(m, qC)
	a = m.M
	if iS == 0 {
		f = 244
		g = W
		h = ce
		goto b
	}
	qD = *(*int32)(unsafe.Add(a, uint32(W)+56))
	*(*int32)(unsafe.Add(a, uint32(qD)+8)) = iS
	qE = m.G2
	*(*int32)(unsafe.Add(a, uint32(W)+72)) = qE + 8861
	iT = 0
	iU = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[169])))
	qG = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[221])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, W)
	a = m.M
	if qH < iT {
		f = iR
		g = W
		h = iT
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iV {
		goto a2
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iW
	if iW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[180])))
	di = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[168])))
	qI = *(*int32)(unsafe.Add(a, uint32(di)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(qI)+76))
	if iZ == 0 {
		goto cQ
	}
	qJ = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, di, iY, 0)
	a = m.M
	i0 = qJ
cR:
	i1 = 287
	if 0 <= i0 {
		goto cS
	}
	b = 1
	c = i1
	goto a
cQ:
	qK = m.Env.PyObject_SetAttr(m, di, iY, int32(0))
	a = m.M
	i0 = qK
	goto cR
cS:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[181])))
	dj = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[168])))
	qL = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(qL)+76))
	if i4 == 0 {
		goto cT
	}
	qM = m.T0[i4].(func(*base.Module, int32, int32, int32) int32)(m, dj, i3, 0)
	a = m.M
	i5 = qM
cU:
	if 0 <= i5 {
		goto cV
	}
	b = 1
	c = i1
	goto a
cT:
	qN = m.Env.PyObject_SetAttr(m, dj, i3, int32(0))
	a = m.M
	i5 = qN
	goto cU
cV:
	bp = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[188])))
	qP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[185])))
	qQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[169])))
	qR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[223])))
	aW = Fn14468(m, bp+909856, qO, qP, qQ, qR)
	a = m.M
	if aW == 0 {
		b = 1
		c = 290
		goto a
	}
	qS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	i6 = 0
	i7 = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[169])))
	qU = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[188])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, aW)
	a = m.M
	if !(i6 <= qV) {
		f = 290
		g = aW
		h = i6
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i8 {
		goto a3
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i9
	if i9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a3:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		goto f
	}
	ja = 0
	jb = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[169])))
	qX = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[224])))
	qY = m.Env.PyDict_SetItem(m, qW, qX, a9)
	a = m.M
	if !(ja <= qY) {
		f = 1
		g = a9
		h = ja
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jc {
		goto g
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jd
	if jd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto g
a8:
	q6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q6 != 0 {
		goto g
	}
	q7 = m.G1
	q8 = m.G3
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	m.Env.PyErr_SetString(m, q9, q7+719)
	a = m.M
	goto g
ba:
	j8 = 0
	goto bb
}
