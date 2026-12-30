//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p41"
	"unsafe"
)

func Fn6530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, fH, b, c, fI, fJ, bP, fK, fL, fM, A, bQ, bR, fN, fO, T int32
	var bS, bT, bU, bV, bc, bW, fP, bd, fQ, U, bX, bY, fR, fS, fT, be int32
	var bZ, fU, fV, fW, fX, fY, fZ, f0, f1, b0, az, b1, f2, f3, s, f4 int32
	var f5, aA, aB, b2, b3, b4, b5, I, V, b6, b7, b8, bf, b9, ca, cb int32
	var cc, bg, cd, f6, bh, f7, W, ce, cf, f8, f9, ga, bi, t, gb, gc int32
	var aC, aD, cg, ch, ci, cj, J, X, ck, cl, cm, bj, cn, co, cp, cq int32
	var bk, cr, gd, bl, ge, Y, cs, ct, gf, gg, gh, bm, u, gi, gj, aE int32
	var aF, cu, cv, cw, cx, K, Z, cy, cz, cA, bn, cB, cC, cD, cE, bo int32
	var cF, gk, bp, gl, aa, cG, cH, gm, gn, gp, bq, v, gq, gr, aG, aH int32
	var cI, cJ, cK, cL, L, ab, cM, cN, cO, br, cP, cQ, cR, cS, w, cT int32
	var cU, gs, gt, gu, ac, gv, gw, gx, gy, aI, ad, cV, k, bs, cW, gz int32
	var gA, gB, cX, gC, gD, gE, ae, gF, gG, gH, gI, bt, af, x, cY, cZ int32
	var gJ, gK, gL, ag, c0, gM, gN, gO, gP, aJ, ah, aK, c1, gQ, gR, gS int32
	var c2, aL, c3, c4, c5, gT, c6, bu, gU, c7, gV, gW, l, c8, gX, c9 int32
	var gY, da, gZ, g0, h, db, dc, dd, g1, de, bv, g2, df, g3, g4, n int32
	var dg, g5, dh, g6, di, g7, g8, B, dj, dk, bw, dl, g9, ha, hb, ai int32
	var dm, dn, do, dp, dq, dr, ds, aj, dt, bx, hc, hd, ak, du, dv, dw int32
	var by, dx, dy, he, al, dz, dA, aM, dB, dC, aN, dD, dE, C, dF, dG int32
	var hf, hg, bz, dH, dI, hh, hi, hj, g, am, N, dJ, O, dK, an, aO int32
	var dL, hk, hl, o, dM, hm, hn, aP, bA, dN, dO, dP, dQ, ao, dR, bB int32
	var dS, dT, P, dU, dV, dW, ho, dX, dY, aQ, dZ, aR, d0, bC, hp, hq int32
	var ap, d1, d2, aq, hr, hs, ht, hu, d3, d4, bD, hv, hw, p, D, hx int32
	var hy, aS, aT, d5, d6, d7, d8, ar, d9, bE, ea, hz, hA, E, eb, F int32
	var ec, ed, ee, ef, eg, hB, hC, y, hD, hE, q, hF, hG, aU, bF, eh int32
	var ei, ej, ek, as, bG, el, em, at, en, eo, ep, eq, er, es, et, aV int32
	var eu, aW, hH, hI, au, ev, ew, ex, bH, ey, ez, hJ, av, z, eA, eB int32
	var eC, aX, eD, eE, eF, aY, eG, eH, eI, hK, eJ, hL, eK, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, Q, aZ, eL, bI, bJ, bK, aw, r, eM int32
	var eN, eO, eP, hW, hX, hY, hZ, h0, bL, eQ, eR, h1, bM, h2, h3, h4 int32
	var h5, h6, eS, h7, h8, h9, ia, R, eT, eU, eV, eW, eX, eY, ib, ic int32
	var id, G, eZ, e0, ie, ig, i, e1, e2, e3, e4, ih, ii, ij, ik, e5 int32
	var e6, e7, e8, H, e9, fa, il, im, ax, fb, fc, fd, fe, ff, S, a0 int32
	var a1, in, io, a2, fg, fh, fi, fj, fk, fl, bN, e, fm, a3, ip, a4 int32
	var a5, fn, fo, fp, fq, fr, fs, d, a6, ft, fu, j, a7, fv, fw, ay int32
	var a8, fx, fy, a9, fz, fA, ba, fB, fC, bb, fD, fE, iq, fF, ir, fG int32
	var bO int64
	_ = io
	f = 0
	fH = m.G0
	b = fH - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fI {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
		fG = f
	}
aO:
	m.G0 = b + 80
	return fG
f:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fG = ir
	goto aO
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6332(m, l0)
	a = m.M
	goto f
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 == 0 {
		goto h
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fx {
		goto h
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fy
	if fy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 == 0 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fz {
		goto i
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fA
	if fA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
i:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba == 0 {
		goto j
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fB {
		goto j
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fC
	if fC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
j:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bb == 0 {
		goto k
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fD {
		goto k
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fE
	if fE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
k:
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iq == 0 {
		goto g
	}
	fF = m.G1
	Fn6495(m)
	a = m.M
	Fn6319(m, fF+91335, ay, fF+2662)
	a = m.M
	goto g
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a7 == 0 {
		ay = j
		goto d
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fv {
		ay = j
		goto d
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fw
	if fw != 0 {
		ay = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ay = j
	goto d
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == 0 {
		j = d
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ft {
		j = d
		goto c
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fu
	if fu != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	j = d
	goto c
b:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(fm)))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fm))) = ip
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fn {
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fo
	if fo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	if a5 == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
m:
	if a4 == 0 {
		d = e
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fr {
		d = e
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fs
	if fs != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = e
	goto a
n:
	ff = m.Env.PyThreadState_Get(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 == 0 {
		goto J
	}
	in = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if in == S {
		goto J
	}
	io = m.Env.PyException_SetTraceback(m, a1, S)
	a = m.M
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(ff)+88))
	*(*int32)(unsafe.Add(a, uint32(ff)+88)) = a1
	if a2 == 0 {
		goto o
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fg {
		goto o
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fh
	if fh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	if a0 == 0 {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fi {
		goto p
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fj
	if fj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fk {
		goto q
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fl
	if fl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	e = 439
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eZ + 1
aP:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	i = m.Env.PyObject_VectorcallMethod(m, ig, b, int32(-2147483647), e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	e1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	e4 = 436
	if i == e3 {
		e = e4
		goto b
	}
	ih = m.G31
	if i == ih {
		goto L
	}
	ii = m.G30
	if i == ii {
		goto L
	}
	ij = m.G5
	if i != ij {
		goto aQ
	}
L:
	ik = m.G31
	e6 = base.B2i32(i == ik)
aR:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e7 {
		goto M
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e8
	if e8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if e6 != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	e9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e9 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e9 + 1
aS:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ax = m.Env.PyObject_VectorcallMethod(m, im, b, int32(-2147483647), fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	fb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if ax != 0 {
		goto aT
	}
	e = 437
	goto b
aU:
	Fn6288(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn6288(m, bJ)
	a = m.M
	Fn6288(m, bK)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+32))
	id = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6477(m, l1, ib, ic, id)
	a = m.M
	goto e
O:
	eX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eX {
		e = D
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eY
	if eY != 0 {
		e = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = D
	goto b
r:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eT {
		goto P
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if R != 0 {
		goto aV
	}
	e = 433
	goto b
aW:
	h5 = m.G1
	h6 = m.Env.Py_EnterRecursiveCall(m, h5+19140)
	a = m.M
	if h6 != 0 {
		goto Q
	}
	eS = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, z, eJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eS != 0 {
		R = eS
		goto r
	}
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto Q
	}
	h8 = m.G1
	h9 = m.G12
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	m.Env.PyErr_SetString(m, ia, h8+55227)
	a = m.M
Q:
	R = 0
	goto r
s:
	aZ = 0
	Fn6288(m, aZ)
	a = m.M
	Fn6288(m, aZ)
	a = m.M
	Fn6288(m, aZ)
	a = m.M
	eL = m.G1
	Fn6319(m, eL+91302, 434, eL+2662)
	a = m.M
	Fn6478(m, l1, b+72, b+64, b+40)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aw == aZ {
		goto t
	}
	r = Fn6356(m, Q, aw, 0)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eM {
		goto R
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eN
	if eN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		goto S
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eP
	if eP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	if r == 0 {
		goto t
	}
	hW = m.G31
	if r == hW {
		goto T
	}
	hX = m.G30
	if r == hX {
		goto T
	}
	hY = m.G5
	if r != hY {
		goto aX
	}
T:
	hZ = m.G31
	bL = base.B2i32(r == hZ)
aY:
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		goto U
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bL < 0 {
		goto t
	}
	if bL != 0 {
		goto aU
	}
	h1 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6349(m, h1, bI, bJ, bK)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
t:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6477(m, l1, h2, h3, h4)
	a = m.M
	e = 433
	goto b
aZ:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hR
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	hS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
V:
	if av == 0 {
		goto u
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto u
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eB
	if eB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eC
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == eC {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eD {
		goto v
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eE
	if eE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eF
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY == eF {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eI
	if z == eI {
		goto e
	}
	hK = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[12])))
	hL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hL)+64))
	if eK != 0 {
		goto aW
	}
	hM = m.Env.PyObject_Call(m, z, eJ, int32(0))
	a = m.M
	R = hM
	goto r
W:
	if d4 != 0 {
		goto n
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[13])))
	p = Fn6310(m, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	D = 433
	if p == bD {
		e = D
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hy = m.G43
	if hx == hy {
		goto a0
	}
	ar = p
	d9 = b + 4
	bE = bD
	ea = -2147483648
a1:
	hz = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hz
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	hA = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[14])))
	if E == 0 {
		e = D
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eb + 1
a2:
	F = m.Env.PyObject_Vectorcall(m, ar, d9, ea, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	Fn6288(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	ee = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ee {
		goto Y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ef
	if ef != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	if F == eg {
		e = D
		goto b
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[15])))
	y = Fn6519(m, F, hC)
	a = m.M
	if y == 0 {
		e = D
		goto b
	}
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[16])))
	q = Fn6519(m, F, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if q == 0 {
		goto O
	}
	hF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hG = m.G43
	if hF == hG {
		goto a3
	}
	as = q
	bG = 0
	el = b + 4
	em = -2147483648
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	at = Fn6312(m, as, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	Fn6288(m, bG)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ep
	if at == ep {
		goto O
	}
	eq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eq {
		goto aa
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = er
	if er != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < es {
		goto ab
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = et
	if et != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn6483(m, l1, b+36, b+32, b+28)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eu + 1
a5:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[17])))
	au = m.Env.PyObject_VectorcallMethod(m, hI, b, int32(-2147483647), aW)
	a = m.M
	Fn6288(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	if au == aW {
		Q = y
		goto s
	}
	ev = Fn6494(m, l0, au, b+76)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ew {
		goto ac
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ex
	if ex != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if ev == 1 {
		goto aZ
	}
	if ev != 0 {
		Q = y
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ey {
		goto ad
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ez
	if ez != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = hJ
	z = y
	goto V
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	goto g
x:
	g = 0
	Fn6288(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	Fn6288(m, g)
	a = m.M
	Fn6288(m, g)
	a = m.M
	Fn6288(m, g)
	a = m.M
	Fn6288(m, g)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	if am == g {
		an = g
		aO = g
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	dJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dJ + 1
a7:
	O = *(*int32)(unsafe.Add(a, uint32(am)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if O != 0 {
		goto a8
	}
	an = N
	aO = 0
y:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[18])))
	o = Fn6310(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	dM = 430
	if o == dL {
		e = dM
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hn = m.G43
	if hm == hn {
		goto a9
	}
	ao = o
	dR = b + 4
	bB = 0
	dS = -2147483648
ba:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	P = Fn6312(m, ao, dR, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Fn6288(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dU {
		goto ae
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dV
	if dV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dW
	if P == dW {
		e = dM
		goto b
	}
	ho = Fn6355(m, an, P)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto af
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dY
	if dY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	Fn6349(m, l1, an, am, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	if ho != 0 {
		goto bb
	}
	e = 429
	goto b
bc:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hj
	Fn6342(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
ag:
	if al == 0 {
		goto z
	}
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aM == 0 {
		goto A
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto A
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aN == 0 {
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dD {
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dE
	if dE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dF + 1
bd:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	bz = m.Env.PyObject_VectorcallMethod(m, hg, b, int32(-2147483647), dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		goto ah
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bz != 0 {
		goto a6
	}
	d = 441
	goto a
ai:
	f4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f5 = m.G43
	if f4 == f5 {
		goto be
	}
	I = 0
	V = s
	b6 = b + 4
	b7 = -2147483648
bf:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	bf = Fn6312(m, V, b6, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	if I == b8 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto C
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto aj
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if bf != 0 {
		goto bg
	}
	d = 388
	goto a
aN:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bO
	fY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bO
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = az
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f3
	if l2 != 0 {
		av = b1
		z = b0
		goto V
	}
	Q = b0
	goto s
aM:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fU
	if l2 != 0 {
		al = bZ
		goto ag
	}
	goto x
aL:
	fJ = m.G5
	if l2 == fJ {
		goto bh
	}
	bP = 365
	if l2 == 0 {
		d = bP
		goto a
	}
	fK = m.G1
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.Env.PyErr_SetString(m, fM, fK+77816)
	a = m.M
	d = bP
	goto a
bh:
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
bi:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	T = m.Env.PyObject_VectorcallMethod(m, fO, b, int32(-2147483647), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto ak
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if T == 0 {
		d = 387
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto al
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bW = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	bd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[2])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bd, fQ)
	a = m.M
	if U == bc {
		goto bj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	s = U
	goto ai
bj:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto am
	}
	fR = m.G11
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, bY, fS)
	a = m.M
	if fT != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = 388
	goto a
am:
	be = Fn6322(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	if be != 0 {
		s = be
		goto ai
	}
	d = 388
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
be:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
bm:
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto an
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	I = aA
	V = aB
	b6 = b
	b7 = 1
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	cd = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	bh = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[3])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bh, f7)
	a = m.M
	if W == bg {
		goto bo
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ce + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	t = W
bq:
	gb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gc = m.G43
	if gb == gc {
		goto br
	}
	J = 0
	X = t
	ck = b + 4
	cl = -2147483648
bs:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	bj = Fn6312(m, X, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	if J == cm {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto ao
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if bj != 0 {
		goto bt
	}
	d = 389
	goto a
bo:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto ap
	}
	f8 = m.G11
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cf, f9)
	a = m.M
	if ga != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = 389
	goto a
ap:
	bi = Fn6322(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	if bi != 0 {
		t = bi
		goto bq
	}
	d = 389
	goto a
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
br:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cg {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cg + 1
bv:
	ch = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ch {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ch + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto aq
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	J = aC
	X = aD
	ck = b
	cl = 1
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	cr = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	bl = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	ge = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bl, ge)
	a = m.M
	if Y == bk {
		goto bx
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	u = Y
bz:
	gi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gj = m.G43
	if gi == gj {
		goto bA
	}
	K = 0
	Z = u
	cy = b + 4
	cz = -2147483648
bB:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	bn = Fn6312(m, Z, cy, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	if K == cA {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if bn != 0 {
		goto bC
	}
	d = 390
	goto a
bx:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	gf = m.G11
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, ct, gg)
	a = m.M
	if gh != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = 390
	goto a
as:
	bm = Fn6322(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	if bm != 0 {
		u = bm
		goto bz
	}
	d = 390
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bA:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cu + 1
bE:
	cv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto at
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	K = aE
	Z = aF
	cy = b
	cz = 1
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bn
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	cF = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	bp = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[4])))
	gl = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bp, gl)
	a = m.M
	if aa == bo {
		goto bG
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	v = aa
bI:
	gq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gr = m.G43
	if gq == gr {
		goto bJ
	}
	L = 0
	ab = v
	cM = b + 4
	cN = -2147483648
bK:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	br = Fn6312(m, ab, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	if L == cO {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		goto au
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cS
	if cS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if br != 0 {
		goto bL
	}
	d = 391
	goto a
bG:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto av
	}
	gm = m.G11
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, cH, gn)
	a = m.M
	if gp != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = 391
	goto a
av:
	bq = Fn6322(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	if bq != 0 {
		v = bq
		goto bI
	}
	d = 391
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bJ:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cI + 1
bN:
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cJ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cJ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cK {
		goto aw
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cL
	if cL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	L = aG
	ab = aH
	cM = b
	cN = 1
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	if w == 0 {
		j = 393
		goto c
	}
	cT = 393
	cU = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[5])))
	gt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[6])))
	gu = m.Env.PyDict_SetItem(m, w, gs, gt)
	a = m.M
	if gu < 0 {
		d = cT
		goto a
	}
	ac = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	gw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
	gx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[1])))
	gy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	aI = Fn6313(m, ac+754720, 8, gv, c, gw, gx, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	if aI == 0 {
		d = cT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = w
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 1
	if ad == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	if ad != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aI
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	k = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = 409
	if k == cV {
		d = bs
		goto a
	}
	cW = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[19])))
	gA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[20])))
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if gB < 0 {
		d = bs
		goto a
	}
	cX = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[5])))
	gD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[6])))
	gE = m.Env.PyDict_SetItem(m, k, gC, gD)
	a = m.M
	if gE < 0 {
		d = bs
		goto a
	}
	ae = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	gG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	gH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	gI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	bt = Fn6313(m, ae+754736, 0, gF, c, gG, gH, gI)
	a = m.M
	if bt == 0 {
		j = 409
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = k
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	if af == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	x = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if x == 0 {
		j = 417
		goto c
	}
	cY = 417
	cZ = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[5])))
	gK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[6])))
	gL = m.Env.PyDict_SetItem(m, x, gJ, gK)
	a = m.M
	if gL < 0 {
		d = cY
		goto a
	}
	ag = m.G1
	c0 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[23])))
	gN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[8])))
	gO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	aJ = Fn6313(m, ag+754752, c0, gM, c, gN, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	if aJ == c0 {
		d = cY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = x
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
	if ah == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = c1 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[25])))
	c2 = 0
	aL = m.Env.PyObject_VectorcallMethod(m, gS, b, int32(-2147483646), c2)
	a = m.M
	Fn6288(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	if aL == 0 {
		ay = 424
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c3 {
		goto ax
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = c4
	if c4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ax:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[26])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gU = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bQ
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, bu, c6)
	a = m.M
	l = gV
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c8 = 425
	if l == 0 {
		d = c8
		goto a
	}
	gX = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[27])))
	gY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if da == 0 {
		goto bS
	}
	gZ = m.T0[da].(func(*base.Module, int32, int32) int32)(m, l, c9)
	a = m.M
	h = gZ
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	if h == 0 {
		d = c8
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto ay
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dd + 1
bU:
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[26])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if df == 0 {
		goto bV
	}
	g3 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, bv, de)
	a = m.M
	n = g3
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	dg = 426
	if n == 0 {
		d = dg
		goto a
	}
	g5 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[28])))
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if di == 0 {
		goto bX
	}
	g7 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, n, dh)
	a = m.M
	B = g7
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if B == 0 {
		d = dg
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto az
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	dl = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	ai = m.Env.PyObject_VectorcallMethod(m, hb, b, int32(-2147483644), bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	Fn6288(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	dm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dm {
		goto aA
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dn
	if dn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	if ai == dq {
		d = 425
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dr {
		goto aC
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds
	if ds != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn6483(m, l1, b+52, b+48, b+44)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt + 1
bZ:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[17])))
	ak = m.Env.PyObject_VectorcallMethod(m, hd, b, int32(-2147483647), bx)
	a = m.M
	Fn6288(m, aj)
	a = m.M
	if ak == bx {
		goto x
	}
	du = Fn6494(m, l0, ak, b+76)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto aD
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dw
	if dw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	if du == 1 {
		goto bc
	}
	if du != 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dx {
		goto aE
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dy
	if dy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(b)+52))
	al = he
	goto ag
bQ:
	gW = m.Env.PyObject_GetAttr(m, bu, c6)
	a = m.M
	l = gW
	goto bR
bS:
	g0 = m.Env.PyObject_GetAttr(m, l, c9)
	a = m.M
	h = g0
	goto bT
bV:
	g4 = m.Env.PyObject_GetAttr(m, bv, de)
	a = m.M
	n = g4
	goto bW
bX:
	g8 = m.Env.PyObject_GetAttr(m, n, dh)
	a = m.M
	B = g8
	goto bY
a8:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		an = N
		aO = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dK + 1
	an = N
	aO = O
	goto y
a9:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dN + 1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dO {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dO + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dP {
		goto aF
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dQ
	if dQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	ao = aP
	dR = b
	bB = bA
	dS = 1
	goto ba
bb:
	dZ = m.G1
	Fn6319(m, dZ+91302, 429, dZ+2662)
	a = m.M
	Fn6478(m, l1, b+56, b+60, b+68)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d0 + 1
b2:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[31])))
	ap = m.Env.PyObject_VectorcallMethod(m, hq, b, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn6288(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	if ap == 0 {
		e = 431
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto aG
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hr = m.G31
	if aq == hr {
		goto aH
	}
	hs = m.G30
	if aq == hs {
		goto aH
	}
	ht = m.G5
	if aq != ht {
		goto b3
	}
aH:
	hu = m.G31
	d4 = base.B2i32(aq == hu)
	goto W
b3:
	d3 = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if 0 <= d3 {
		d4 = d3
		goto W
	}
	e = 432
	goto b
a0:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5 + 1
b4:
	d6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d6 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d6 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto aI
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aI:
	ar = aT
	d9 = b
	bE = aS
	ea = 1
	goto a1
a3:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eh {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eh + 1
b6:
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ei {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ei + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	as = aU
	bG = bF
	el = b
	em = 1
	goto a4
aX:
	h0 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bL = h0
	goto aY
aV:
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eV {
		goto e
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eW
	if eW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
aQ:
	e5 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if e5 < 0 {
		e = e4
		goto b
	}
	e6 = e5
	goto aR
aT:
	fd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fd {
		goto aK
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	if fe != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto n
}
func Fn7678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, hd, b, c, he, hf, cz, cA, hg, hh, hi, cB, cC, hj, bx, hk int32
	var az, cD, cE, hl, hm, hn, cF, by, ho, hp, cG, hq, cH, cI, N, hr int32
	var hs, aW, aX, cJ, cK, cL, cM, cN, ai, cO, aA, cP, aj, cQ, cR, cS int32
	var cT, cU, bz, cV, cW, cX, cY, aY, cZ, c0, bA, c1, c2, bB, ht, bC int32
	var U, hu, c3, bD, c4, bE, c5, hv, n, j, k, V, c6, c7, hw, hx int32
	var c8, c9, da, db, aZ, dc, dd, de, df, dg, dh, a0, di, dj, O, bF int32
	var dk, ak, dl, al, dm, o, E, dn, hy, bG, hz, aB, do, dp, hA, hB int32
	var hC, dq, bH, dr, p, hD, hE, hF, hG, ds, hH, dt, bI, du, bJ, bK int32
	var dv, dw, bL, dx, hI, aC, dy, bM, bN, dz, hJ, dA, bO, am, hK, hL int32
	var hM, a1, bP, dB, bQ, dC, hN, dD, bR, dE, hO, dF, aD, bS, hP, a2 int32
	var dG, dH, dI, hQ, hR, a3, dJ, dK, dL, dM, dN, dO, aE, bT, dP, bU int32
	var hS, dQ, hT, hU, W, dR, dS, hV, dT, hW, bV, hX, aF, dU, dV, hY int32
	var hZ, h0, dW, F, h1, dX, dY, dZ, d0, h2, h3, h4, h5, h6, h7, h8 int32
	var v, bW, d1, d2, h9, ia, an, aG, d3, d4, bX, d5, d6, P, X, a4 int32
	var a5, d7, Y, d8, d9, ea, eb, ec, ib, ed, bY, ic, ee, id, ie, ef int32
	var eg, eh, ei, ej, ek, ig, bZ, ih, aH, el, em, ii, ij, ik, en, G int32
	var il, im, ao, aI, eo, ep, b0, eq, er, Z, a6, a7, a8, es, in, a9 int32
	var et, eu, ev, ew, ex, ey, ez, io, eA, b1, ip, eB, iq, ir, r, eC int32
	var eD, is, it, iu, eE, aJ, eF, b2, eG, eH, eI, eJ, eK, ba, bb, iv int32
	var iw, aa, ix, iy, ap, H, eL, eM, eN, eO, iz, iA, aq, ar, eP, eQ int32
	var b3, eR, eS, ab, aK, bc, bd, eT, b4, eU, eV, be, iB, eW, b5, iC int32
	var eX, iD, iE, I, b6, iF, eY, iG, eZ, iH, iI, ac, e0, e1, b7, iJ int32
	var iK, iL, e2, e3, bf, e4, bg, iM, iN, aL, e5, e6, e7, b8, e8, e9 int32
	var J, s, t, iO, fa, b9, iP, fb, iQ, iR, K, fc, ca, iS, fd, iT int32
	var fe, iU, iV, w, ff, fg, fh, iW, iX, iY, iZ, aM, fi, cb, fj, fk int32
	var fl, fm, fn, fo, i0, fp, cc, i1, fq, i2, i3, ad, fr, fs, i4, i5 int32
	var ft, cd, i6, fu, i7, i8, u, fv, fw, i9, ja, jb, fx, aN, fy, ce int32
	var fz, fA, fB, fC, fD, jc, cf, Q, jd, fE, aO, bh, bi, bj, ae, R int32
	var je, fF, cg, jf, fG, jg, jh, L, ch, ji, fH, jj, fI, jk, jl, y int32
	var fJ, fK, fL, jm, jn, bk, jo, jp, aP, fM, fN, fO, fP, fQ, jq, fR int32
	var ci, jr, fS, js, jt, af, fT, fU, ju, jv, fV, cj, jw, fW, jx, jy int32
	var z, fX, fY, jz, ck, jA, jB, aQ, fZ, f0, f1, f2, f3, jC, jD, jE int32
	var jF, jG, jH, as, f4, bl, f5, jI, cl, at, ag, jJ, f6, cm, jK, f7 int32
	var jL, jM, cn, ah, jN, jO, jP, co, f8, f9, cp, ga, gb, cq, gc, gd int32
	var ge, bm, gf, gg, gh, gi, gj, gk, gl, gm, bn, gn, gp, gq, gr, gs int32
	var gt, cr, gu, cs, jQ, gv, jR, jS, x, gw, jT, jU, jV, jW, gx, gy int32
	var gz, gA, gB, jX, jY, aR, bo, jZ, gC, gD, gE, gF, j0, j1, aS, bp int32
	var j2, gG, gH, gI, gJ, gK, aT, au, av, j3, j4, j5, aw, ax, j6, j7 int32
	var j8, j9, ay, ka, kb, ct, cu, cv, cw, cx, gL, gM, gN, d, e, f int32
	var g, l, h, i, gO, bq, gP, gQ, gR, gS, gT, gU, A, B, C, D int32
	var br, gV, gW, aU, S, aV, T, bs, gX, gY, bt, gZ, g0, bu, g1, g2 int32
	var g3, g4, g5, g6, bv, g7, g8, bw, g9, ha, kc, hb, kd, hc int32
	var cy int64
	_ = hR
	q = 0
	hd = m.G0
	b = hd - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	he = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch he {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
		hc = q
	}
a1:
	m.G0 = b + 64
	return hc
l:
	kd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hc = kd
	goto a1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7568(m, l0)
	a = m.M
	goto l
e:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs == 0 {
		goto m
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gX {
		goto m
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gY
	if gY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
m:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bt == 0 {
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gZ {
		goto n
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g0
	if g0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bu == 0 {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g1 {
		goto o
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g2
	if g2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
o:
	if T == 0 {
		goto p
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g3 {
		goto p
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g4
	if g4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g5 {
		goto q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g6
	if g6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bv == 0 {
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g7 {
		goto r
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = g8
	if g8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bw == 0 {
		goto s
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g9 {
		goto s
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ha
	if ha != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
s:
	kc = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	if kc == 0 {
		goto b
	}
	hb = m.G1
	Fn7685(m)
	a = m.M
	Fn7555(m, hb+68878, aV, hb+695)
	a = m.M
	goto b
c:
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br == 0 {
		aU = A
		S = B
		aV = C
		T = D
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gV {
		aU = A
		S = B
		aV = C
		T = D
		goto e
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gW
	if gW != 0 {
		aU = A
		S = B
		aV = C
		T = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aU = A
	S = B
	aV = C
	T = D
	goto e
a:
	gO = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = l
	if bq == 0 {
		goto t
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gP {
		goto t
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gQ
	if gQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gR {
		goto u
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gS
	if gS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if i == 0 {
		A = d
		B = e
		C = f
		D = g
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gT {
		A = d
		B = e
		C = f
		D = g
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gU
	if gU != 0 {
		A = d
		B = e
		C = f
		D = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = d
	B = e
	C = f
	D = g
	goto c
W:
	gN = 0
	d = l1
	e = gN
	f = 122
	g = gN
	l = n
	h = j
	i = k
	goto a
X:
	d = l1
	e = gM
	f = 125
	g = 0
	l = n
	h = j
	i = k
	goto a
Y:
	gM = 0
	goto X
v:
	gL = 0
	d = ct
	e = gL
	f = cu
	g = gL
	l = cv
	h = cw
	i = cx
	goto a
d:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7683(m, ae, j6, j7, j8)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7534(m, j9)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	ka = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7534(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	kb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7534(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	d = ae
	e = aw
	f = ax
	g = 0
	l = bh
	h = bi
	i = bj
	goto a
a2:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto l
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	jJ = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[32])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if f7 == 0 {
		goto a3
	}
	jL = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, cm, f6)
	a = m.M
	cn = jL
a4:
	if cn != 0 {
		goto a5
	}
	ah = 0
	Fn7534(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn7534(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	Fn7534(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	jN = m.G4
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = Fn7684(m, l1, jO)
	a = m.M
	if jP != 0 {
		goto a6
	}
	aT = 138
j:
	au = 0
	av = aT
f:
	Fn7683(m, l1, at, cl, ag)
	a = m.M
	d = l1
	e = au
	f = av
	g = ah
	l = J
	h = s
	i = t
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4 + 1
a8:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	f5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f5 + 1
a9:
	jI = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	cl = Q
	at = bl
	ag = jI
	goto Z
w:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	Fn7534(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	Fn7534(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	Fn7534(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	Fn7682(m, ae, b+20, b+16, b+12)
	a = m.M
	Fn7681(m, ae, b+32, b+28, b+24)
	a = m.M
	je = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[33])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fG == R {
		goto ba
	}
	jg = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, cg, fF)
	a = m.M
	L = jg
bb:
	ch = 133
	if L != 0 {
		goto bc
	}
	aw = 0
	ax = ch
	goto d
aa:
	iO = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[33])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if fb == 0 {
		goto bd
	}
	iQ = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, b9, fa)
	a = m.M
	K = iQ
be:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	fc = 0
	ca = 133
	if K != 0 {
		goto bf
	}
	d = l1
	e = fc
	f = ca
	g = 0
	l = J
	h = s
	i = t
	goto a
ab:
	bB = b + 4
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bC = ht
bg:
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if U == 0 {
		goto bh
	}
	hu = m.G5
	if U != hu {
		goto bi
	}
bh:
	c3 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if c3 != 0 {
		bC = c3
		goto bg
	}
	bD = 0
	n = bD
	j = bD
	k = bD
bj:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	c6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c6 + 1
bk:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	c8 = m.Env.PyObject_VectorcallMethod(m, hx, b, int32(-2147483647), c7)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	if c8 == 0 {
		goto bl
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	if aZ == 0 {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if k == 0 {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	if dh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
bm:
	cV = Fn7680(m, l0, aj, b+60)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	if cV == 1 {
		goto bn
	}
	if cV == 0 {
		goto bo
	}
	aU = l1
	S = 0
	aV = 117
	T = cY
	goto e
z:
	A = l1
	B = bz
	C = 117
	D = 0
	goto c
ae:
	hr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hs = m.G43
	if hr == hs {
		goto bp
	}
	cN = b + 4
	ai = 0
	cO = -2147483648
	aA = N
bq:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = Fn7548(m, aA, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	if ai == cP {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if aj != 0 {
		goto bm
	}
	bz = cS
	goto z
ag:
	bz = 0
	goto z
a0:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = cy
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cy
	cH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hq
	if l2 != 0 {
		J = cI
		s = cG
		t = cH
		goto aa
	}
	bh = cI
	bi = cG
	bj = cH
	goto w
aZ:
	if l2 == 0 {
		goto ag
	}
	goto ab
aY:
	hf = m.G5
	if l2 == hf {
		goto br
	}
	cz = 0
	cA = 116
	if l2 != 0 {
		goto bs
	}
	A = l1
	B = cz
	C = cA
	D = 0
	goto c
br:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	cC = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[35])))
	bx = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[36])))
	hk = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bx, hk)
	a = m.M
	if az == cB {
		goto bt
	}
	cD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cD + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	N = az
	goto ae
bs:
	hg = m.G1
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetString(m, hi, hg+77816)
	a = m.M
	A = l1
	B = cz
	C = cA
	D = 0
	goto c
bt:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ah
	}
	hl = m.G11
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, cE, hm)
	a = m.M
	if hn != 0 {
		goto bv
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cF
	bz = cF
	goto z
ah:
	by = Fn7558(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	if by != 0 {
		N = by
		goto ae
	}
	goto ag
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bp:
	aW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cJ + 1
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	cN = b
	ai = aW
	cO = 1
	aA = aX
	goto bq
bo:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto ab
bn:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 + 1
by:
	bE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = c5 + 1
bz:
	hv = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	n = U
	j = bE
	k = hv
	goto bj
bl:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	if O != 0 {
		goto bA
	}
	dk = 0
	o = dk
	E = dk
D:
	dn = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[35])))
	bG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[37])))
	hz = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bG, hz)
	a = m.M
	if aB == 0 {
		goto bB
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		p = aB
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do + 1
	p = aB
ak:
	if o == p {
		a2 = 1
		goto E
	}
	hD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+84))
	if -1 < hE {
		goto F
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if hF&64 == 0 {
		goto F
	}
	hG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if -1 < ds {
		goto al
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if hH&64 == 0 {
		goto al
	}
	dt = 1
	if o == p {
		aC = dt
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bI == 0 {
		goto bC
	}
	du = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= du {
		goto bD
	}
	dy = 0
bE:
	a2 = dy
E:
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dG {
		goto am
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dH
	if dH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dI
	if O == dI {
		goto an
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if hQ == E {
		goto an
	}
	hR = m.Env.PyException_SetTraceback(m, O, E)
	a = m.M
an:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = O
	if a3 == 0 {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	if o == 0 {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto I
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	if a2 != 0 {
		goto bF
	}
	d = l1
	e = aE
	f = 119
	g = 0
	l = n
	h = j
	i = k
	goto a
bA:
	ak = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dl + 1
bG:
	al = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	if al == 0 {
		o = ak
		E = 0
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dm {
		o = ak
		E = al
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dm + 1
	o = ak
	E = al
	goto D
bB:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ao
	}
	hA = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dp, hB)
	a = m.M
	if hC != 0 {
		goto bH
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dq
	dr = dq
bI:
	d = l1
	e = dr
	f = 120
	g = 0
	l = n
	h = j
	i = k
	goto a
ao:
	bH = Fn7558(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	if bH != 0 {
		p = bH
		goto ak
	}
	dr = 0
	goto bI
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
F:
	hP = m.Env.PyErr_GivenExceptionMatches(m, o, p)
	a = m.M
	a2 = hP
	goto E
al:
	if ds&67108864 == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= bM {
		goto bJ
	}
	bS = 0
ap:
	a2 = bS
	goto E
g:
	dy = aC
	goto bE
bC:
	bL = o
bK:
	if bL == 0 {
		goto bL
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if dx != p {
		bL = dx
		goto bK
	}
	aC = dt
	goto g
bD:
	bJ = bI + 16
	bK = du + -1
bM:
	dv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dw = base.B2i32(dv == p)
	if dv == p {
		aC = dw
		goto g
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto bM
	}
	aC = dw
	goto g
bL:
	hI = m.G14
	aC = base.B2i32(p == hI)
	goto g
bJ:
	bN = p + 16
	dz = bM
bN:
	hJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if o == hJ {
		goto bO
	}
	dA = dz + -1
	if dA != 0 {
		bN = bN + 4
		dz = dA
		goto bN
	}
	bO = 0
bP:
	am = *(*int32)(unsafe.Add(a, uint32(p+16+bO<<2)))
	hK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+84))
	if -1 < hL {
		goto h
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if hM&64 == 0 {
		goto h
	}
	a1 = 1
	if o == am {
		aD = a1
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bP == 0 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if dB < 1 {
		goto h
	}
	bQ = bP + 16
	dC = dB
bR:
	hN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hN == am {
		aD = a1
		goto i
	}
	dD = dC + -1
	if dD == 0 {
		goto h
	}
	bQ = bQ + 4
	dC = dD
	goto bR
bO:
	bS = 1
	goto ap
i:
	bS = aD
	goto ap
bS:
	aD = 0
	goto i
h:
	dF = bO + 1
	if dF != bM {
		bO = dF
		goto bP
	}
	goto bS
bQ:
	bR = o
bT:
	if bR == 0 {
		goto bU
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if dE != am {
		bR = dE
		goto bT
	}
	aD = a1
	goto i
bU:
	hO = m.G14
	if am == hO {
		aD = a1
		goto i
	}
	goto h
bF:
	bT = m.G1
	Fn7555(m, bT+68588, 119, bT+695)
	a = m.M
	Fn7681(m, l1, b+52, b+48, b+56)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[38])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if dQ == 0 {
		goto bV
	}
	hT = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bU, dP)
	a = m.M
	W = hT
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	if W != 0 {
		goto bX
	}
	d = l1
	e = aE
	f = 121
	g = 0
	l = n
	h = j
	i = k
	goto a
bV:
	hU = m.Env.PyObject_GetAttr(m, bU, dP)
	a = m.M
	W = hU
	goto bW
bX:
	dR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hV = m.G5
	if W != hV {
		goto ar
	}
	dT = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[35])))
	bV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[39])))
	hX = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bV, hX)
	a = m.M
	if aF == 0 {
		goto bY
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dU {
		F = aF
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dU + 1
	F = aF
as:
	h1 = m.G56
	dX = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+52))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if dZ == 0 {
		goto at
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if d0 == 0 {
		goto at
	}
	h2 = m.G56
	h3 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, h2, F)
	a = m.M
	v = h3
au:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	bW = 122
	if v != 0 {
		goto bZ
	}
	d = l1
	e = F
	f = bW
	g = 0
	l = n
	h = j
	i = k
	goto a
ar:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ej
	ek = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[35])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[39])))
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bZ, ih)
	a = m.M
	if aH == ej {
		goto b0
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		G = aH
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = el + 1
	G = aH
av:
	il = *(*int32)(unsafe.Add(a, uint32(G)+4))
	im = m.G43
	if il == im {
		goto b1
	}
	Z = G
	a6 = -2147483648
	a7 = 0
	a8 = bB
J:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	in = Fn7548(m, Z, a8, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = in
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 == es {
		goto K
	}
	et = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < et {
		goto K
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eu
	if eu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
K:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ey == 0 {
		gM = ev
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ez
	io = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[38])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if eB == ez {
		goto b2
	}
	iq = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, b1, eA)
	a = m.M
	r = iq
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	eC = 126
	if r == 0 {
		ct = l1
		cu = eC
		cv = n
		cw = j
		cx = k
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eD + 1
b4:
	is = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = is
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	eE = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, iu, b, int32(-2147483646), eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eF {
		goto L
	}
	b2 = eF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		eH = b2
		goto b5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG
b5:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aJ != 0 {
		goto b6
	}
	d = l1
	e = eE
	f = eC
	g = 0
	l = n
	h = j
	i = k
	goto a
bY:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto b7
	}
	hY = m.G11
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, dV, hZ)
	a = m.M
	if h0 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dW = Fn7558(m, bV)
	a = m.M
	if dW == 0 {
		goto W
	}
	F = dW
	goto as
at:
	if dY == 0 {
		goto b8
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	if h4 != 0 {
		h5 = m.G56
		h6 = Fn7559(m, h5, F)
		a = m.M
		v = h6
		goto au
	}
b8:
	h7 = m.G56
	h8 = Fn7560(m, h7, F)
	a = m.M
	v = h8
	goto au
bZ:
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ia = m.G43
	if h9 == ia {
		goto b9
	}
	P = 0
	X = v
	a4 = bB
	a5 = -2147483648
M:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Y = Fn7548(m, X, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	if P == d7 {
		goto N
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto N
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ea {
		goto ay
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eb
	if eb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ec
	if Y != 0 {
		goto ca
	}
	d = l1
	e = ec
	f = bW
	g = 0
	l = n
	h = j
	i = k
	goto a
b9:
	an = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3 + 1
cb:
	d4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d4 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	bX = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d5 {
		P = aG
		X = an
		a4 = b
		a5 = bX
		goto M
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	if d6 != 0 {
		P = aG
		X = an
		a4 = b
		a5 = bX
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	P = aG
	X = an
	a4 = b
	a5 = bX
	goto M
ca:
	ib = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[38])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ic)+76))
	if ee == 0 {
		goto cd
	}
	id = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, bY, ed, Y)
	a = m.M
	ef = id
ce:
	eg = 0
	if eg <= ef {
		goto cf
	}
	d = l1
	e = eg
	f = bW
	g = 0
	l = n
	h = j
	i = k
	goto a
cd:
	ie = m.Env.PyObject_SetAttr(m, bY, ed, Y)
	a = m.M
	ef = ie
	goto ce
cf:
	eh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto ar
b0:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto cg
	}
	ii = m.G11
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, em, ij)
	a = m.M
	if ik == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	en = Fn7558(m, bZ)
	a = m.M
	if en == 0 {
		goto Y
	}
	G = en
	goto av
b1:
	ao = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	aI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eo {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo + 1
ch:
	ep = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ep {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep + 1
ci:
	b0 = 1
	eq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eq {
		Z = aI
		a6 = b0
		a7 = ao
		a8 = b
		goto J
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = er
	if er != 0 {
		Z = aI
		a6 = b0
		a7 = ao
		a8 = b
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Z = aI
	a6 = b0
	a7 = ao
	a8 = b
	goto J
b2:
	ir = m.Env.PyObject_GetAttr(m, b1, eA)
	a = m.M
	r = ir
	goto b3
b6:
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aA:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	bb = 127
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[41])))
	aa = Fn7547(m, iw)
	a = m.M
	if aa == 0 {
		d = l1
		e = ba
		f = bb
		g = 0
		l = n
		h = j
		i = k
		goto a
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[42])))
	ap = Fn7547(m, iy)
	a = m.M
	if ap == 0 {
		d = l1
		e = ba
		f = bb
		g = aa
		l = n
		h = j
		i = k
		goto a
	}
	H = Fn7553(m, aa, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if H == 0 {
		d = l1
		e = ap
		f = bb
		g = aa
		l = n
		h = j
		i = k
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	eN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eN {
		goto aC
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eO
	if eO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	iz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iA = m.G43
	if iz == iA {
		goto cj
	}
	ab = H
	aK = 0
	bc = -2147483648
	bd = bB
O:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	b4 = Fn7548(m, ab, bd, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	Fn7534(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	if b4 != 0 {
		goto ck
	}
	d = l1
	e = be
	f = bb
	g = 0
	l = n
	h = j
	i = k
	goto a
cj:
	aq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eP + 1
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eQ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eQ + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	b3 = 1
	eR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eR {
		ab = ar
		aK = aq
		bc = b3
		bd = b
		goto O
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eS
	if eS != 0 {
		ab = ar
		aK = aq
		bc = b3
		bd = b
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ab = ar
	aK = aq
	bc = b3
	bd = b
	goto O
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	iB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[33])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if eX == 0 {
		goto cn
	}
	iD = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, b5, eW)
	a = m.M
	I = iD
co:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	b6 = 128
	if I != 0 {
		goto cp
	}
	d = l1
	e = be
	f = b6
	g = 0
	l = n
	h = j
	i = k
	goto a
cn:
	iE = m.Env.PyObject_GetAttr(m, b5, eW)
	a = m.M
	I = iE
	goto co
cp:
	iF = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[43])))
	iG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eZ == 0 {
		goto cq
	}
	iH = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, I, eY)
	a = m.M
	ac = iH
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	if ac != 0 {
		goto cs
	}
	d = l1
	e = be
	f = b6
	g = 0
	l = n
	h = j
	i = k
	goto a
cq:
	iI = m.Env.PyObject_GetAttr(m, I, eY)
	a = m.M
	ac = iI
	goto cr
cs:
	e0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e0 {
		goto aE
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e1
	if e1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iL = m.Env.PyObject_SetItem(m, ac, iJ, iK)
	a = m.M
	if !(b7 <= iL) {
		d = l1
		e = b7
		f = b6
		g = 0
		l = n
		h = j
		i = k
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aF
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e4 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e4 + 1
ct:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[44])))
	aL = m.Env.PyObject_VectorcallMethod(m, iN, b, int32(-2147483647), bg)
	a = m.M
	Fn7534(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	if aL == bg {
		bh = n
		bi = j
		bj = k
		goto w
	}
	e5 = Fn7680(m, l0, aL, b+60)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if e5 == 1 {
		goto a2
	}
	if e5 != 0 {
		bh = n
		bi = j
		bj = k
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	J = n
	s = j
	t = k
	goto aa
bd:
	iR = m.Env.PyObject_GetAttr(m, b9, fa)
	a = m.M
	K = iR
	goto be
bf:
	iS = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[43])))
	iT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if fe == 0 {
		goto cu
	}
	iU = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, K, fd)
	a = m.M
	w = iU
cv:
	if w != 0 {
		goto cw
	}
	d = l1
	e = fc
	f = ca
	g = 0
	l = J
	h = s
	i = t
	goto a
cu:
	iV = m.Env.PyObject_GetAttr(m, K, fd)
	a = m.M
	w = iV
	goto cv
cw:
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto aI
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fh + 1
cx:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iW
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aM = m.Env.PyObject_VectorcallMethod(m, iZ, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	if fi < 1073741824 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
P:
	fm = 0
	if aM != 0 {
		goto cz
	}
	d = l1
	e = fm
	f = ca
	g = 0
	l = J
	h = s
	i = t
	goto a
cy:
	cb = fi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fk = cb
cB:
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fl
	if fl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto P
cA:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fj {
		goto P
	}
	fk = fj
	goto cB
cz:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto aJ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	i0 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[38])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if fq == 0 {
		goto cC
	}
	i2 = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, cc, fp)
	a = m.M
	ad = i2
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	if ad != 0 {
		goto cE
	}
	d = l1
	e = fm
	f = 134
	g = 0
	l = J
	h = s
	i = t
	goto a
cC:
	i3 = m.Env.PyObject_GetAttr(m, cc, fp)
	a = m.M
	ad = i3
	goto cD
cE:
	fr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fr {
		goto aK
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fs
	if fs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	i4 = m.G5
	if ad == i4 {
		goto k
	}
	i5 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[38])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fu == 0 {
		goto cF
	}
	i7 = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, cd, ft)
	a = m.M
	u = i7
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	fv = 135
	if u == 0 {
		ct = l1
		cu = fv
		cv = J
		cw = s
		cx = t
		goto v
	}
	fw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fw + 1
cH:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i9
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	fx = 0
	aN = m.Env.PyObject_VectorcallMethod(m, jb, b, int32(-2147483646), fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		goto Q
	}
	ce = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		fA = ce
		goto cI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fz {
		goto Q
	}
	fA = fz
cI:
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if aN != 0 {
		goto cJ
	}
	d = l1
	e = fx
	f = fv
	g = 0
	l = J
	h = s
	i = t
	goto a
k:
	jc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cf = jc
cK:
	Q = *(*int32)(unsafe.Add(a, uint32(cf)))
	if Q == 0 {
		goto cL
	}
	jd = m.G5
	if Q != jd {
		goto a7
	}
cL:
	fE = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if fE != 0 {
		cf = fE
		goto cK
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	cl = aO
	at = aO
	ag = aO
	goto Z
cF:
	i8 = m.Env.PyObject_GetAttr(m, cd, ft)
	a = m.M
	u = i8
	goto cG
cJ:
	fC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto k
ba:
	jh = m.Env.PyObject_GetAttr(m, cg, fF)
	a = m.M
	L = jh
	goto bb
bc:
	ji = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[43])))
	jj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if fI == 0 {
		goto cM
	}
	jk = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, L, fH)
	a = m.M
	y = jk
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if y == 0 {
		aw = L
		ax = ch
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fJ {
		goto aL
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fK
	if fK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fL {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fL + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	jm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jm
	bk = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[45])))
	aP = m.Env.PyObject_VectorcallMethod(m, jp, b, int32(-2147483645), bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	Fn7534(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	fM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	if aP == fO {
		aw = bk
		ax = ch
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	jq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[38])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fS == 0 {
		goto cP
	}
	js = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, ci, fR)
	a = m.M
	af = js
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	if af != 0 {
		goto cR
	}
	aw = bk
	ax = 134
	goto d
cM:
	jl = m.Env.PyObject_GetAttr(m, L, fH)
	a = m.M
	y = jl
	goto cN
cP:
	jt = m.Env.PyObject_GetAttr(m, ci, fR)
	a = m.M
	af = jt
	goto cQ
cR:
	fT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ju = m.G5
	if af == ju {
		goto aP
	}
	jv = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[38])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jw = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fW == 0 {
		goto cS
	}
	jx = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, cj, fV)
	a = m.M
	z = jx
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	fX = 135
	if z != 0 {
		goto cU
	}
	aw = 0
	ax = fX
	goto d
aP:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7683(m, ae, jC, jD, jE)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7584(m, ae, jF, jG, jH)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	ct = ae
	cu = 131
	cv = bh
	cw = bi
	cx = bj
	goto v
cS:
	jy = m.Env.PyObject_GetAttr(m, cj, fV)
	a = m.M
	z = jy
	goto cT
cU:
	fY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fY + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	jz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jz
	ck = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[46])))
	aQ = m.Env.PyObject_VectorcallMethod(m, jB, b, int32(-2147483646), ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	Fn7534(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto aQ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aQ:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f1
	if aQ == f1 {
		aw = ck
		ax = fX
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f2 {
		goto aR
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f3
	if f3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto aP
a3:
	jM = m.Env.PyObject_GetAttr(m, cm, f6)
	a = m.M
	cn = jM
	goto a4
a6:
	cr = m.G1
	Fn7555(m, cr+68588, 138, cr+695)
	a = m.M
	Fn7681(m, l1, b+36, b+44, b+40)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[47])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if gv == 0 {
		goto cW
	}
	jR = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, cs, gu)
	a = m.M
	x = jR
cX:
	gw = 140
	if x == 0 {
		aT = gw
		goto j
	}
	jT = m.G31
	if x == jT {
		goto aS
	}
	jU = m.G30
	if x == jU {
		goto aS
	}
	jV = m.G5
	if x != jV {
		goto cY
	}
aS:
	jW = m.G31
	gy = base.B2i32(x == jW)
cZ:
	gz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gz {
		goto aT
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gA
	if gA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	if gy == 0 {
		goto c0
	}
	gB = 141
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[48])))
	aR = Fn7547(m, jY)
	a = m.M
	if aR == 0 {
		aT = gB
		goto j
	}
	bo = 0
	jZ = m.G5
	Fn7589(m, aR, bo, bo, jZ)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gC {
		au = bo
		av = gB
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gD
	gE = 141
	if gD == 0 {
		gJ = aR
		gK = gE
		goto aU
	}
	au = bo
	av = gE
	goto f
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ga = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ga {
		goto aW
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gb
	if gb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gc {
		goto aX
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gd
	if gd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aX:
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = cl
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	if bm == gf {
		goto R
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gg {
		goto R
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gh
	if gh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
R:
	if at == 0 {
		goto S
	}
	gi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gi {
		goto S
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gj
	if gj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	if ag == 0 {
		goto T
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gk {
		goto T
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gl
	if gl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = J
	if bn == 0 {
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gn {
		goto U
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gp
	if gp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
U:
	if s == 0 {
		goto V
	}
	gq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gq {
		goto V
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gr
	if gr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if t == 0 {
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gs {
		goto b
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
cW:
	jS = m.Env.PyObject_GetAttr(m, cs, gu)
	a = m.M
	x = jS
	goto cX
cY:
	gx = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gx < 0 {
		au = x
		av = gw
		goto f
	}
	gy = gx
	goto cZ
aU:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	aT = gK
	goto j
c0:
	gF = 143
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[49])))
	aS = Fn7547(m, j1)
	a = m.M
	if aS == 0 {
		aT = gF
		goto j
	}
	bp = 0
	j2 = m.G5
	Fn7589(m, aS, bp, bp, j2)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gG {
		au = bp
		av = gF
		goto f
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gH
	gI = 143
	if gH != 0 {
		au = bp
		av = gI
		goto f
	}
	gJ = aS
	gK = gI
	goto aU
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, iC, b, dn, bB, do, cj, dp, ck, dq, cl, dr, iD, iE, cm, ds int32
	var cn, dt, co, du, bC, iF, iG, iH, iI, iJ, dv, dw, cp, cq, iK, cr int32
	var cs, T, U, iL, iM, iN, iO, dx, iP, ct, cu, w, V, iQ, g, dy int32
	var dz, D, aS, dA, dB, iR, dC, iS, dD, iT, iU, W, X, iV, iW, i int32
	var dE, dF, dG, dH, dI, dJ, dK, iX, cv, iY, aT, dL, dM, iZ, i0, i1 int32
	var dN, x, i2, dO, i3, dP, i4, i5, l, bD, dQ, dR, i6, dS, i7, dT int32
	var i8, i9, bE, cw, dU, t, dV, dW, ja, cx, jb, aU, dX, dY, jc, jd int32
	var je, dZ, n, jf, jg, d0, d1, d2, jh, bF, cy, d3, E, N, bG, d4 int32
	var d5, d6, d7, ji, d8, cz, jj, jk, cA, d9, jl, jm, jn, jo, ea, eb int32
	var bH, ec, ed, ee, ef, eg, eh, ei, jp, cB, jq, aV, ej, ek, jr, js int32
	var jt, el, y, ju, em, jv, en, jw, jx, r, eo, ep, jy, eq, jz, er int32
	var jA, jB, O, es, cC, et, jC, cD, jD, aW, eu, ev, jE, jF, jG, ew int32
	var Y, jH, jI, cE, cF, ex, ey, ez, eA, aX, eB, Z, eC, e, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, cG, eL, jJ, jK, jL, jM, eM, eN, eO, eP int32
	var cH, jN, jO, F, jP, jQ, cI, cJ, eQ, eR, eS, eT, aY, eU, cK, eV int32
	var aZ, eW, eX, aa, eY, eZ, e0, jR, cL, jS, a0, e1, e2, jT, jU, jV int32
	var e3, z, jW, e4, jX, e5, jY, jZ, u, e6, e7, j0, e8, j1, e9, j2 int32
	var j3, ab, a1, j4, j5, cM, cN, fa, fb, fc, fd, ac, a2, fe, ff, j int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, j6, j7, j8, j9, ka, kb int32
	var kc, k, fq, kd, ke, fr, fs, bI, ft, kf, fu, cO, fv, fw, a3, kg int32
	var kh, ki, kj, cP, fx, fy, fz, kk, kl, km, bJ, fA, cQ, fB, cR, fC int32
	var fD, a4, a5, fE, fF, o, fG, fH, kn, cS, P, a6, fI, ko, kp, fJ int32
	var fK, fL, fM, fN, fO, c, f, fP, kq, kr, fQ, fR, bK, fS, ks, fT int32
	var cT, fU, fV, a7, kt, ku, kv, kw, cU, fW, fX, fY, kx, ky, kz, bL int32
	var fZ, cV, f0, cW, f1, f2, a8, a9, f3, f4, f5, p, f6, f7, kA, cX int32
	var Q, ba, f8, kB, kC, f9, ga, gb, gc, gd, q, s, ge, gf, gg, kD int32
	var cY, kE, bb, gh, gi, kF, kG, kH, gj, d, bc, kI, gk, kJ, kK, cZ int32
	var gl, kL, gm, A, kM, kN, kO, kP, kQ, bM, gn, gp, kR, gq, kS, bN int32
	var c0, gr, gs, gt, gu, gv, bd, gw, c1, c2, c3, kT, kU, gx, gy, kV int32
	var c4, gz, kW, gA, B, kX, kY, kZ, k0, k1, bO, gB, gC, k2, k3, k4 int32
	var k5, k6, gD, k7, k8, k9, la, lb, gE, lc, ld, le, lf, C, lg, lh int32
	var li, lj, lk, bP, gF, gG, c5, c6, G, gH, ll, lm, h, gI, gJ, gK int32
	var ln, lo, bQ, gL, gM, gN, gO, v, lp, lq, lr, ls, gP, gQ, c7, gR int32
	var gS, gT, gU, c8, c9, gV, gW, gX, lt, gY, gZ, lu, lv, lw, da, g0 int32
	var g1, g2, lx, g3, g4, ly, lz, lA, db, dc, dd, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, de, hd, he, hf, hg, bR, bS, bT, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, hh, hi, hj, bU, df, am, an, ao, ap, aq, ar, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, dg, dh, di, dj, dk int32
	var dl, hw, bV, bW, bX, bY, bZ, b0, b1, b2, hx, hy, b3, hz, hA, hB int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, hU, hV, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, hW, hX, aL, bo, bp, bq, br, bs, bt, bu, bv, bw, hY, hZ, b4 int32
	var b5, b6, R, b7, b8, b9, S, h0, h1, h2, h3, h4, ca, cb, h5, H int32
	var I, J, K, h6, h7, h8, h9, ia, ib, aM, aN, aO, aP, aQ, aR, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, L, cc, ip, iq, cd int32
	var ir, is, ce, it, iu, bx, cf, lB, lC, lD, cg, iv, iw, ch, ix, iy int32
	var ci, iz, iA, iB, by int32
	var lE, lF int64
	var lG, lH, bz, bA float64
	_, _, _, _, _, _, _, _, _ = iH, ka, kj, km, kw, kz, lw, lA, lD
	dm = 0
	iC = m.G0
	b = iC - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	dn = m.G1
	lE = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lF
	if l3 == dm {
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB < 0 {
		goto h
	}
	if bB == 0 {
		goto O
	}
	do = l1 + l2<<2
	switch l2 {
	case 0:
		goto bb
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC + 55029
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bC + 30144
	iF = m.G10
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, bC+122397, b+112)
	a = m.M
i:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ch == 0 {
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ix {
		goto r
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iy
	if iy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ci == 0 {
		goto s
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iz {
		goto s
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iA
	if iA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
s:
	iB = m.G1
	Fn8197(m, iB+54962, 114, iB+2042)
	a = m.M
	by = 0
j:
	m.G0 = b + 208
	return by
h:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cg == 0 {
		goto i
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iv {
		goto i
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iw
	if iw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf + 55029
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf + 30144
	lB = m.G10
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, cf+122397, b+144)
	a = m.M
	goto h
be:
	bx = U + 2
	goto g
bf:
	bx = U + 3
	goto g
bg:
	bx = l2 + cq
	goto g
k:
	iP = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+196))
	w = *(*int32)(unsafe.Add(a, uint32(b)+192))
	V = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[52])))
	g = Fn8187(m, iQ, V, V, V, V)
	a = m.M
	if g == V {
		goto bh
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dy + 1
bi:
	dz = 121
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D != 0 {
		goto bj
	}
	aS = 0
	g5 = g
	g6 = aS
	g7 = aS
	g8 = aS
	g9 = aS
	ha = dz
	hb = aS
bk:
	hc = 0
	ad = hc
	ae = g5
	af = hc
	ag = g6
	ah = g7
	ai = g8
	aj = g9
	ak = ha
	al = hb
t:
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hh <= 1073741823 {
		goto bl
	}
	hi = 0
	hK = ad
	hL = af
	hM = ag
	hN = ah
	hO = ai
	hP = hi
	hQ = aj
	hR = ak
	hS = al
	hT = hi
bm:
	be = hK
	bf = hL
	bg = hM
	bh = hN
	bi = hO
	bj = hP
	bk = hR
	bl = hS
	bm = hQ
	bn = hT
u:
	if be == 0 {
		aC = bf
		aD = bg
		aE = bh
		aF = bi
		aG = bj
		aH = bk
		aI = bl
		aJ = bm
		aK = bn
		goto l
	}
	as = be
	at = bf
	au = bg
	av = bh
	aw = bi
	ax = bj
	ay = bk
	az = bl
	aA = bm
	aB = bn
v:
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		aJ = aA
		aK = aB
		goto l
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		aJ = aA
		aK = aB
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aC = at
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
	aJ = aA
	aK = aB
l:
	if aC == 0 {
		b4 = aD
		b5 = aE
		b6 = aF
		R = aG
		b7 = aH
		b8 = aI
		b9 = aJ
		S = aK
		goto w
	}
	bo = aC
	bp = aD
	bq = aE
	br = aF
	bs = aG
	bt = aH
	bu = aI
	bv = aJ
	bw = aK
R:
	hY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hY {
		b4 = bp
		b5 = bq
		b6 = br
		R = bs
		b7 = bt
		b8 = bu
		b9 = bv
		S = bw
		goto w
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hZ
	if hZ != 0 {
		b4 = bp
		b5 = bq
		b6 = br
		R = bs
		b7 = bt
		b8 = bu
		b9 = bv
		S = bw
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	b4 = bp
	b5 = bq
	b6 = br
	R = bs
	b7 = bt
	b8 = bu
	b9 = bv
	S = bw
w:
	if S == 0 {
		goto x
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h0 {
		goto x
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h1
	if h1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h2 {
		goto y
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h3
	if h3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	h4 = m.G1
	Fn8197(m, h4+54962, b7, h4+2042)
	a = m.M
	aM = b4
	aN = b5
	aO = b6
	aP = 0
	aQ = b8
	aR = b9
S:
	ic = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ic {
		goto T
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = id
	if id != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if aO == 0 {
		goto z
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ie {
		goto z
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ig
	if ig != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	if aM == 0 {
		goto A
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ih {
		goto A
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ii
	if ii != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	if aN == 0 {
		goto B
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ij {
		goto B
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ik
	if ik != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	if aR == 0 {
		goto C
	}
	il = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < il {
		goto C
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = im
	if im != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	if aQ == 0 {
		L = aP
		goto m
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		L = aP
		goto m
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		L = aP
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	L = aP
m:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cc == 0 {
		goto D
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ip {
		goto D
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iq
	if iq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
D:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cd == 0 {
		goto E
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ir {
		goto E
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = is
	if is != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
E:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ce == 0 {
		by = L
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < it {
		by = L
		goto j
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iu
	if iu != 0 {
		by = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	by = L
	goto j
U:
	dv = 3
	dw = l2 & dv
	if dw == dv {
		cs = l2
		goto bn
	}
	cp = b + 192 + l2<<2
	cq = 0
bo:
	iK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if iK == 0 {
		goto bg
	}
	cr = cq + 1
	if dw^cr != 3 {
		cp = cp + 4
		cq = cr
		goto bo
	}
	cs = l2 + cr
bn:
	if uint32(l2) < 3 {
		goto k
	}
	T = b + 192 + cs<<2
	U = cs
bp:
	iL = *(*int32)(unsafe.Add(a, uint32(T)))
	if iL == 0 {
		bx = U
		goto g
	}
	iM = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if iM != 0 {
		goto bq
	}
	bx = U + 1
	goto g
bb:
	iI = m.G1
	iJ = Fn8286(m, l3, do, b+176, b+192, l2, bB, iI+55029)
	a = m.M
	if iJ < 0 {
		goto h
	}
	goto U
O:
	if l2 != 3 {
		goto bd
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ds {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ds + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dt {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dt + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	du = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < du {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = du + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = co
	goto k
P:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dr {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dr + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	iD = m.G1
	iE = Fn8286(m, l3, do, b+176, b+192, l2, bB, iD+55029)
	a = m.M
	if iE < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto U
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dq + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	goto P
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dp + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	goto Q
bq:
	iN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if iN == 0 {
		goto be
	}
	iO = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if iO == 0 {
		goto bf
	}
	dx = U + 4
	if dx != 3 {
		T = T + 16
		U = dx
		goto bp
	}
	goto k
V:
	ib = m.G1
	Fn8197(m, ib+54962, h6, ib+2042)
	a = m.M
	aM = h7
	aN = h8
	aO = i
	aP = 0
	aQ = h9
	aR = ia
	goto S
c:
	h6 = H
	h7 = I
	h8 = J
	h9 = 0
	ia = K
	goto V
n:
	h5 = 0
	H = ca
	I = cb
	J = h5
	K = h5
	goto c
W:
	ca = 122
	cb = 0
	goto n
X:
	aL = 0
	bo = hW
	bp = aL
	bq = aL
	br = i
	bs = aL
	bt = hX
	bu = aL
	bv = aL
	bw = aL
	goto R
Y:
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
	hK = hz
	hL = hB
	hM = hC
	hN = hD
	hO = hE
	hP = hF
	hQ = hG
	hR = hH
	hS = hI
	hT = hJ
	goto bm
Z:
	hx = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hx <= 1073741823 {
		goto bx
	}
	be = bV
	bf = bX
	bg = bY
	bh = bZ
	bi = i
	bj = b0
	bk = b1
	bl = 0
	bm = 0
	bn = b2
	goto u
F:
	hw = 0
	bV = dg
	bW = dh
	bX = di
	bY = dj
	bZ = dk
	b0 = hw
	b1 = dl
	b2 = hw
	goto Z
aa:
	dg = 0
	dh = hs
	di = l
	dj = ht
	dk = hu
	dl = hv
	goto F
ab:
	hr = 0
	as = hk
	at = hl
	au = hm
	av = hn
	aw = i
	ax = hr
	ay = ho
	az = hp
	aA = hq
	aB = hr
	goto v
e:
	hk = am
	hl = an
	hm = ao
	hn = ap
	ho = aq
	hp = 0
	hq = ar
	goto ab
ac:
	df = 0
	am = t
	an = l
	ao = df
	ap = df
	aq = 122
	ar = df
	goto e
o:
	hs = N
	ht = bS
	hu = 0
	hv = bT
	goto aa
ad:
	ca = 123
	cb = 0
	goto n
ae:
	bR = 0
	hk = he
	hl = bR
	hm = hf
	hn = bR
	ho = hg
	hp = bR
	hq = bR
	goto ab
af:
	hd = 0
	am = r
	an = O
	ao = cC
	ap = hd
	aq = es
	ar = hd
	goto e
G:
	H = cH
	I = e
	J = de
	K = 0
	goto c
ag:
	H = 127
	I = e
	J = cG
	K = 0
	goto c
ah:
	if eP == 0 {
		goto by
	}
	cH = 125
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[53])))
	F = Fn8189(m, jO)
	a = m.M
	if F == 0 {
		de = cG
		goto G
	}
	jP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jQ = m.G43
	if jP == jQ {
		goto bz
	}
	aY = F
	eU = b + 180
	cK = 0
	eV = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cK
	aZ = Fn8195(m, aY, eU, eV)
	a = m.M
	Fn8179(m, cK)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ai:
	if aZ == 0 {
		ca = cH
		cb = e
		goto n
	}
	aa = 0
	Fn8230(m, aZ, aa, aa, aa)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eY {
		de = aa
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eZ
	if eZ != 0 {
		de = aa
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	H = cH
	I = e
	J = aa
	K = 0
	goto c
bh:
	eO = m.G1
	Fn8197(m, eO+54962, 119, eO+2042)
	a = m.M
	L = V
	goto m
bj:
	dA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dA {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dA + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cu
	dB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dB {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dB + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ct
	iR = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[54])))
	iS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if dD == 0 {
		goto bD
	}
	iT = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, g, dC)
	a = m.M
	W = iT
bE:
	if W != 0 {
		goto bF
	}
	X = 0
	ad = D
	ae = g
	af = X
	ag = X
	ah = X
	ai = X
	aj = X
	ak = dz
	al = X
	goto t
bD:
	iU = m.Env.PyObject_GetAttr(m, g, dC)
	a = m.M
	W = iU
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	i = m.Env.PyObject_VectorcallMethod(m, iW, b+176, int32(-2147483645), int32(0))
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	dG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dG {
		goto ak
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dH
	if dH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	dI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dI {
		goto al
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	if i == 0 {
		ca = 121
		cb = 0
		goto n
	}
	dK = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[56])))
	cv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[57])))
	iY = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cv, iY)
	a = m.M
	if aT == 0 {
		goto bG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		x = aT
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL + 1
	x = aT
am:
	i2 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[58])))
	i3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if dP == 0 {
		goto bH
	}
	i4 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, x, dO)
	a = m.M
	l = i4
bI:
	if l != 0 {
		goto bJ
	}
	bD = 0
	dg = bD
	dh = x
	di = bD
	dj = bD
	dk = bD
	dl = 122
	goto F
bG:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bK
	}
	iZ = m.G11
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dM, i0)
	a = m.M
	if i1 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dN = Fn8199(m, cv)
	a = m.M
	if dN == 0 {
		goto W
	}
	x = dN
	goto am
bH:
	i5 = m.Env.PyObject_GetAttr(m, x, dO)
	a = m.M
	l = i5
	goto bI
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	i6 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[59])))
	i7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dT == 0 {
		goto bL
	}
	i8 = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, w, dS)
	a = m.M
	bE = i8
bM:
	cw = 122
	if bE == 0 {
		hW = l
		hX = cw
		goto X
	}
	dU = 0
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t != 0 {
		goto bN
	}
	hs = bE
	ht = dU
	hu = 0
	hv = cw
	goto aa
bL:
	i9 = m.Env.PyObject_GetAttr(m, w, dS)
	a = m.M
	bE = i9
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bE
	dV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dV + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	dW = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[56])))
	cx = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[60])))
	jb = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cx, jb)
	a = m.M
	if aU == 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dX {
		n = aU
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dX + 1
	n = aU
ao:
	jf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jg = m.G21
	if jf != jg {
		goto bQ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if d0 <= 1073741823 {
		goto bR
	}
	E = n
H:
	N = m.Env.PyNumber_Add(m, t, E)
	a = m.M
	if N != 0 {
		goto bS
	}
	bG = 0
	ad = t
	ae = E
	af = l
	ag = bG
	ah = bG
	ai = i
	aj = bG
	ak = 122
	al = bG
	goto t
bP:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bT
	}
	jc = m.G11
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dY, jd)
	a = m.M
	if je == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dZ = Fn8199(m, cx)
	a = m.M
	if dZ == 0 {
		goto ac
	}
	n = dZ
	goto ao
ap:
	if 1073741823 < cy {
		E = bF
		goto H
	}
	d3 = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		E = bF
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	E = bF
	goto H
bQ:
	d2 = m.Env.PySequence_Tuple(m, n)
	a = m.M
	if d2 != 0 {
		goto bU
	}
	dg = t
	dh = n
	di = l
	dj = dU
	dk = 0
	dl = cw
	goto F
bR:
	d1 = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	bF = n
	cy = d1
	goto ap
bU:
	jh = *(*int32)(unsafe.Add(a, uint32(n)))
	bF = d2
	cy = jh
	goto ap
bS:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	ji = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ji)+64))
	if d8 == 0 {
		goto bV
	}
	cz = 122
	jj = m.G1
	jk = m.Env.Py_EnterRecursiveCall(m, jj+19140)
	a = m.M
	if jk == 0 {
		goto bW
	}
	bS = 0
	bT = cz
	goto o
as:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	eg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
av:
	ei = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[56])))
	cB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[61])))
	jq = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jp, cB, jq)
	a = m.M
	if aV == 0 {
		goto bX
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ej {
		y = aV
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ej + 1
	y = aV
aw:
	ju = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[62])))
	jv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if en == 0 {
		goto bY
	}
	jw = m.T0[en].(func(*base.Module, int32, int32) int32)(m, y, em)
	a = m.M
	r = jw
bZ:
	if r != 0 {
		goto b0
	}
	hW = y
	hX = 123
	goto X
bV:
	ea = 0
	eb = m.Env.PyObject_Call(m, l, N, ea)
	a = m.M
	if eb != 0 {
		bH = eb
		goto as
	}
	bS = ea
	bT = 122
	goto o
bW:
	cA = 0
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, l, N, cA)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		bH = d9
		goto as
	}
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl != 0 {
		bS = cA
		bT = cz
		goto o
	}
	jm = m.G1
	jn = m.G12
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	m.Env.PyErr_SetString(m, jo, jm+55227)
	a = m.M
	bS = cA
	bT = cz
	goto o
bX:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto b1
	}
	jr = m.G11
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_GivenExceptionMatches(m, ek, js)
	a = m.M
	if jt == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	el = Fn8199(m, cB)
	a = m.M
	if el == 0 {
		goto ad
	}
	y = el
	goto aw
bY:
	jx = m.Env.PyObject_GetAttr(m, y, em)
	a = m.M
	r = jx
	goto bZ
b0:
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	jy = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[63])))
	jz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	er = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if er == 0 {
		goto b2
	}
	jA = m.T0[er].(func(*base.Module, int32, int32) int32)(m, w, eq)
	a = m.M
	O = jA
b3:
	es = 123
	cC = 0
	if O == cC {
		he = r
		hf = cC
		hg = es
		goto ae
	}
	et = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[56])))
	cD = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[64])))
	jD = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, jC, cD, jD)
	a = m.M
	if aW == 0 {
		goto b4
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eu {
		Y = aW
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eu + 1
	Y = aW
ay:
	jH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jI = m.G43
	if jH == jI {
		goto b5
	}
	aX = r
	eB = b + 180
	Z = 0
	eC = -2147483646
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Z
	e = Fn8195(m, aX, eB, eC)
	a = m.M
	if Z == 0 {
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eD {
		goto I
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eE
	if eE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto az
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eH {
		goto aA
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eI
	if eI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eJ {
		goto aB
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aB:
	cG = 0
	if e != 0 {
		goto b7
	}
	eL = 0
	H = 123
	I = eL
	J = cG
	K = eL
	goto c
b2:
	jB = m.Env.PyObject_GetAttr(m, w, eq)
	a = m.M
	O = jB
	goto b3
b4:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto b8
	}
	jE = m.G11
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, ev, jF)
	a = m.M
	if jG == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	ew = Fn8199(m, cD)
	a = m.M
	if ew == 0 {
		goto af
	}
	Y = ew
	goto ay
b5:
	cE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ex {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ex + 1
b9:
	ey = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ey {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ey + 1
ca:
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ez {
		goto aC
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eA
	if eA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aC:
	aX = cE
	eB = b + 176
	Z = cF
	eC = 3
	goto b6
b7:
	jJ = m.G31
	if e == jJ {
		goto aD
	}
	jK = m.G30
	if e == jK {
		goto aD
	}
	jL = m.G5
	if e != jL {
		goto cb
	}
aD:
	jM = m.G31
	eP = base.B2i32(e == jM)
	goto ah
cb:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eM <= eN {
		eP = eN
		goto ah
	}
	H = 124
	I = e
	J = 0
	K = eM
	goto c
by:
	e0 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[56])))
	cL = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[57])))
	jS = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cL, jS)
	a = m.M
	if a0 == 0 {
		goto cc
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e1 {
		z = a0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e1 + 1
	z = a0
aE:
	jW = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[65])))
	jX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if e5 == 0 {
		goto cd
	}
	jY = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, z, e4)
	a = m.M
	u = jY
ce:
	if u != 0 {
		goto cf
	}
	he = z
	hf = e
	hg = 127
	goto ae
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eQ {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eQ + 1
cg:
	eR = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eR {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eR + 1
ch:
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	aY = cI
	eU = b + 176
	cK = cJ
	eV = 2
	goto bA
cc:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto ci
	}
	jT = m.G11
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, e2, jU)
	a = m.M
	if jV == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	e3 = Fn8199(m, cL)
	a = m.M
	if e3 == 0 {
		goto ag
	}
	z = e3
	goto aE
cd:
	jZ = m.Env.PyObject_GetAttr(m, z, e4)
	a = m.M
	u = jZ
	goto ce
cf:
	e6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	j0 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[59])))
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if e9 == 0 {
		goto cj
	}
	j2 = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, w, e8)
	a = m.M
	ab = j2
ck:
	if ab != 0 {
		goto cl
	}
	a1 = 0
	bo = u
	bp = e
	bq = a1
	br = i
	bs = a1
	bt = 127
	bu = a1
	bv = a1
	bw = a1
	goto R
cj:
	j3 = m.Env.PyObject_GetAttr(m, w, e8)
	a = m.M
	ab = j3
	goto ck
cl:
	j4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j5 = m.G43
	if j4 == j5 {
		goto cm
	}
	ac = 0
	a2 = u
	fe = b + 180
	ff = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac
	j = Fn8195(m, a2, fe, ff)
	a = m.M
	if ac == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	fi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fi {
		goto aH
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fj
	if fj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	fk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fk {
		goto aI
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fl
	if fl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aI:
	fm = 0
	if j != 0 {
		goto co
	}
	H = 127
	I = e
	J = 0
	K = fm
	goto c
cm:
	cM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fa {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fa + 1
cp:
	fb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fb {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fb + 1
cq:
	fc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	ac = cN
	a2 = cM
	fe = b + 176
	ff = 2
	goto cn
co:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+56))
	if fo == 0 {
		goto cr
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp != 0 {
		goto cs
	}
cr:
	j6 = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = j6
	j7 = m.G1
	j8 = m.G10
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+81188, b)
	a = m.M
ct:
	H = 128
	I = e
	J = j
	K = fm
	goto c
cu:
	fq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kd = m.G21
	if fq == kd {
		goto cv
	}
	ke = m.G20
	if fq != ke {
		goto cw
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fr != 2 {
		a3 = fr
		goto aK
	}
	fs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ft {
		fu = fs
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ft + 1
	kf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fu = kf
cx:
	cO = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fv <= 1073741823 {
		cR = cO
		fC = bI
		fD = fv
		goto aL
	}
	a4 = cO
	a5 = bI
aM:
	fE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fE {
		c = a4
		f = a5
		goto p
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fF
	if fF == 0 {
		fM = a4
		fN = k
		fO = a5
		goto aN
	}
	c = a4
	f = a5
p:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kq = m.G21
	if fP == kq {
		goto cy
	}
	kr = m.G20
	if fP != kr {
		goto cz
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fQ != 2 {
		a7 = fQ
		goto aO
	}
	fR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fS {
		fT = fR
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fS + 1
	ks = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fT = ks
cA:
	cT = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fU <= 1073741823 {
		cW = cT
		f1 = fU
		f2 = bK
		goto aP
	}
	a8 = cT
	a9 = bK
aQ:
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f3 {
		q = a8
		s = a9
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f4
	if f4 == 0 {
		gb = a8
		gc = f
		gd = a9
		goto aR
	}
	q = a8
	s = a9
q:
	ge = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	gg = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[56])))
	cY = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[66])))
	kE = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cY, kE)
	a = m.M
	if bb == 0 {
		goto cB
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gh {
		d = bb
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gh + 1
	d = bb
aT:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = m.G35
	if bc != kI {
		goto cC
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kJ = m.G35
	if gk != kJ {
		goto cD
	}
	lG = *(*float64)(unsafe.Add(a, uint32(c)+8))
	lH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(lG, lH) != 0 {
		goto b
	}
	h = 1
a:
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gI {
		goto aU
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gJ
	if gJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	if h != 0 {
		goto cE
	}
	v = s
K:
	lp = m.G31
	if q == lp {
		goto aV
	}
	lq = m.G30
	if q == lq {
		goto aV
	}
	lr = m.G5
	if q != lr {
		goto cF
	}
aV:
	ls = m.G31
	gQ = base.B2i32(q == ls)
cG:
	if gQ == 0 {
		goto cH
	}
	c7 = 0
	Fn8230(m, v, c7, c7, c7)
	a = m.M
	c8 = 133
	c9 = v
aW:
	h6 = c8
	h7 = e
	h8 = c9
	h9 = c
	ia = q
	goto V
cs:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[67])))
	k = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, j, kc)
	a = m.M
	if k != 0 {
		goto cu
	}
	goto ct
L:
	g5 = k
	g6 = e
	g7 = j
	g8 = i
	g9 = dc
	ha = dd
	hb = 0
	goto bk
aX:
	g1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	lx = Fn8299(m)
	a = m.M
	if lx != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g0
	g3 = m.G1
	if P != 0 {
		goto cJ
	}
	g4 = 30144
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g3 + g4
	ly = m.G25
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, g3+59132, b+96)
	a = m.M
cI:
	db = 0
	aC = P
	aD = e
	aE = j
	aF = i
	aG = db
	aH = 128
	aI = db
	aJ = 0
	aK = db
	goto l
aN:
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	c = fM
	f = fO
	goto p
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fG {
		goto aZ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fH
	if fH != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	kn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	P = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if P != 0 {
		goto cM
	}
	g0 = 0
	goto aX
a0:
	dc = 0
	dd = 128
	goto L
cw:
	o = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if o != 0 {
		goto cL
	}
	goto a0
aL:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fD + 1
	a4 = cR
	a5 = fC
	goto aM
cN:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fA {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fA + 1
cO:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= fB {
		a4 = cQ
		a5 = bJ
		goto aM
	}
	cR = cQ
	fC = bJ
	fD = fB
	goto aL
aK:
	if a3 < 3 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kg = m.G1
	kh = m.G25
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, kg+122481, b+64)
	a = m.M
	goto a0
cv:
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw == 2 {
		goto cN
	}
	a3 = fw
	goto aK
cP:
	cP = 0
	fx = 128
	if a3 < cP {
		dc = cP
		dd = fx
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	fy = m.G1
	if a3 != 0 {
		goto cQ
	}
	fz = 30144
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fy + fz
	kk = m.G25
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, fy+59132, b+80)
	a = m.M
	dc = cP
	dd = fx
	goto L
cQ:
	fz = 122975
	goto cR
cM:
	a6 = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if a6 == 0 {
		g0 = 1
		goto aX
	}
	fI = 0
	ko = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	kp = Fn8300(m, ko)
	a = m.M
	if !(fI <= kp) {
		fJ = 0
		as = a6
		at = P
		au = e
		av = j
		aw = i
		ax = fJ
		ay = 128
		az = fJ
		aA = fI
		aB = o
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fK {
		c = a6
		f = P
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fL
	if fL != 0 {
		c = a6
		f = P
		goto p
	}
	fM = a6
	fN = o
	fO = P
	goto aN
a1:
	gW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gW {
		goto a2
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gX
	if gX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	lt = Fn8299(m)
	a = m.M
	if lt != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gV
	gY = m.G1
	if Q != 0 {
		goto cT
	}
	gZ = 30144
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gY + gZ
	lu = m.G25
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, gY+59132, b+48)
	a = m.M
cS:
	da = 0
	as = c
	at = da
	au = e
	av = j
	aw = i
	ax = da
	ay = f5
	az = da
	aA = 0
	aB = Q
	goto v
aR:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	q = gb
	s = gd
	goto q
cz:
	f5 = 128
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p != 0 {
		goto cV
	}
	am = c
	an = f
	ao = e
	ap = j
	aq = f5
	ar = 0
	goto e
aP:
	*(*int32)(unsafe.Add(a, uint32(cW))) = f1 + 1
	a8 = cW
	a9 = f2
	goto aQ
cW:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fZ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fZ + 1
cX:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741824 <= f0 {
		a8 = cV
		a9 = bL
		goto aQ
	}
	cW = cV
	f1 = f0
	f2 = bL
	goto aP
aO:
	if a7 < 3 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	kt = m.G1
	ku = m.G25
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, kt+122481, b+16)
	a = m.M
	am = c
	an = f
	ao = e
	ap = j
	aq = 128
	ar = 0
	goto e
cy:
	fV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fV == 2 {
		goto cW
	}
	a7 = fV
	goto aO
cY:
	cU = 0
	fW = 128
	if a7 < cU {
		am = c
		an = f
		ao = e
		ap = j
		aq = fW
		ar = cU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	fX = m.G1
	if a7 != 0 {
		goto cZ
	}
	fY = 30144
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fX + fY
	kx = m.G25
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, fX+59132, b+32)
	a = m.M
	am = c
	an = f
	ao = e
	ap = j
	aq = fW
	ar = cU
	goto e
cZ:
	fY = 122975
	goto c0
cV:
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f6 {
		goto a3
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	kA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(kA)+112))
	Q = m.T0[cX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if Q == 0 {
		gV = 0
		goto a1
	}
	ba = m.T0[cX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ba == 0 {
		gV = 1
		goto a1
	}
	f8 = 0
	kB = m.T0[cX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	kC = Fn8300(m, kB)
	a = m.M
	if !(f8 <= kC) {
		bV = c
		bW = ba
		bX = f8
		bY = e
		bZ = j
		b0 = p
		b1 = 128
		b2 = Q
		goto Z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f9 {
		q = ba
		s = Q
		goto q
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ga
	if ga != 0 {
		q = ba
		s = Q
		goto q
	}
	gb = ba
	gc = p
	gd = Q
	goto aR
a4:
	c8 = gU
	c9 = s
	goto aW
a5:
	gU = 129
	goto a4
cB:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto c1
	}
	kF = m.G11
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, gi, kG)
	a = m.M
	if kH == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	gj = Fn8199(m, cY)
	a = m.M
	if gj == 0 {
		goto a5
	}
	d = gj
	goto aT
a6:
	ad = 0
	ae = d
	af = gS
	ag = e
	ah = s
	ai = i
	aj = q
	ak = gT
	al = c
	goto t
M:
	gS = 0
	gT = 129
	goto a6
b:
	h = 0
	goto a
c2:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = base.B2i32(ll-lm == 0)
	goto a
d:
	gH = 0
	if gH <= G {
		h = G
		goto a
	}
	gS = gH
	gT = 129
	goto a6
N:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	G = c6
	goto d
f:
	C = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if C == 0 {
		goto M
	}
	lg = m.G31
	if C == lg {
		goto a7
	}
	lh = m.G30
	if C == lh {
		goto a7
	}
	li = m.G5
	if C != li {
		goto c3
	}
a7:
	lj = m.G31
	bP = base.B2i32(C == lj)
c4:
	gF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gF {
		G = bP
		goto d
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gG
	if gG != 0 {
		G = bP
		goto d
	}
	c5 = C
	c6 = bP
	goto N
cC:
	kR = m.G36
	if bc != kR {
		goto c5
	}
	if c == d {
		h = 1
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kS = m.G36
	if gq != kS {
		goto c6
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN != c0 {
		goto c7
	}
	bd = int32(uint32(bN) >> 3)
c8:
	if bd == 0 {
		h = 1
		goto a
	}
	if bd == 1 {
		goto c2
	}
	gw = bd<<2 + 8
	c1 = bd
	c2 = c + gw
	c3 = d + gw
c9:
	kT = *(*int32)(unsafe.Add(a, uint32(c2)))
	kU = *(*int32)(unsafe.Add(a, uint32(c3)))
	gx = kT - kU
	if uint32(c1) < 2 {
		goto da
	}
	gy = -4
	if gx == 0 {
		c1 = c1 + -1
		c2 = c2 + gy
		c3 = c3 + gy
		goto c9
	}
da:
	h = base.B2i32(gx == 0)
	goto a
cD:
	kK = m.G36
	if gk != kK {
		goto f
	}
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cZ) {
		goto db
	}
	gl = 1
	kL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bz, base.F64_convert_i32_s(kL*(gl-cZ&3))) != 0 {
		goto b
	}
	h = gl
	goto a
db:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bz)<<1) {
		goto b
	}
	gm = cZ & 3
	if base.F64_ge(bz, float64(0)) == 0 {
		goto dc
	}
	if 1 < uint32(gm) {
		goto b
	}
	if base.F64_lt(bz, float64(1.073741824e+09)) != 0 {
		goto b
	}
dd:
	A = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if A == 0 {
		goto M
	}
	kM = m.G31
	if A == kM {
		goto a8
	}
	kN = m.G30
	if A == kN {
		goto a8
	}
	kO = m.G5
	if A != kO {
		goto de
	}
a8:
	kP = m.G31
	bM = base.B2i32(A == kP)
df:
	gn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gn {
		G = bM
		goto d
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gp
	if gp == 0 {
		c5 = A
		c6 = bM
		goto N
	}
	G = bM
	goto d
dc:
	if gm == 0 {
		goto b
	}
	if base.F64_gt(bz, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto dd
de:
	kQ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bM = kQ
	goto df
c5:
	k2 = m.G17
	if bc != k2 {
		goto dg
	}
	if c != d {
		goto dh
	}
	h = 1
	goto a
c6:
	kV = m.G35
	if gq != kV {
		goto f
	}
	bA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(c4) {
		goto di
	}
	gz = 1
	kW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(bA, base.F64_convert_i32_s(kW*(gz-c4&3))) != 0 {
		h = gz
		goto a
	}
	goto b
c7:
	gr = 3
	gs = bN & gr
	if gs != c0&gr {
		h = 0
		goto a
	}
	gt = 0
	gu = 3
	gv = int32(uint32(bN) >> (uint(gu) % 32))
	if base.B2i32(gv-int32(uint32(c0)>>(uint(gu)%32)) != gt)&base.B2i32(gs != 1) != 0 {
		h = gt
		goto a
	}
	bd = gv
	goto c8
di:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bA)<<1) {
		goto b
	}
	gA = c4 & 3
	if base.F64_ge(bA, float64(0)) == 0 {
		goto dj
	}
	if 1 < uint32(gA) {
		goto b
	}
	if base.F64_lt(bA, float64(1.073741824e+09)) != 0 {
		goto b
	}
dk:
	B = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if B == 0 {
		goto M
	}
	kX = m.G31
	if B == kX {
		goto a9
	}
	kY = m.G30
	if B == kY {
		goto a9
	}
	kZ = m.G5
	if B != kZ {
		goto dl
	}
a9:
	k0 = m.G31
	bO = base.B2i32(B == k0)
dm:
	gB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gB {
		G = bO
		goto d
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gC
	if gC == 0 {
		c5 = B
		c6 = bO
		goto N
	}
	G = bO
	goto d
dj:
	if gA == 0 {
		goto b
	}
	if base.F64_gt(bA, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto dk
dl:
	k1 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bO = k1
	goto dm
dg:
	k6 = m.G37
	if bc != k6 {
		goto dn
	}
	if c != d {
		goto do
	}
	h = 1
	goto a
dh:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = m.G17
	if k3 != k4 {
		goto f
	}
	k5 = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	h = base.B2i32(k5 != 0)
	goto a
dn:
	lb = m.G38
	if bc != lb {
		goto f
	}
	if c != d {
		goto dp
	}
	h = 1
	goto a
do:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k7 = m.G37
	if gD == k7 {
		k8 = Fn8304(m, c, d)
		a = m.M
		h = k8
		goto a
	}
	k9 = m.G38
	if gD != k9 {
		goto f
	}
	la = Fn8305(m, c, d)
	a = m.M
	h = la
	goto a
dp:
	gE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lc = m.G38
	if gE == lc {
		ld = Fn8306(m, c, d)
		a = m.M
		h = ld
		goto a
	}
	le = m.G37
	if gE != le {
		goto f
	}
	lf = Fn8307(m, c, d)
	a = m.M
	h = lf
	goto a
c3:
	lk = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bP = lk
	goto c4
cE:
	gK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gK {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gK + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	bQ = m.Env.PyObject_VectorcallMethod(m, lo, b+176, int32(-2147483646), int32(0))
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gL {
		goto ba
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gM
	if gM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ba:
	if bQ == 0 {
		gU = 130
		goto a4
	}
	gN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gN {
		v = bQ
		goto K
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gO
	if gO != 0 {
		v = bQ
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = bQ
	goto K
cF:
	gP = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gP {
		gQ = gP
		goto cG
	}
	c8 = 132
	c9 = v
	goto aW
cH:
	gR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gR {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gR + 1
dr:
	aM = e
	aN = v
	aO = i
	aP = v
	aQ = c
	aR = q
	goto S
cT:
	gZ = 122975
	goto cU
cJ:
	g4 = 122975
	goto cK
bl:
	hj = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hj
	bU = 0
	if hj != 0 {
		be = ad
		bf = af
		bg = ag
		bh = ah
		bi = ai
		bj = bU
		bk = ak
		bl = al
		bm = aj
		bn = bU
		goto u
	}
	hz = ad
	hA = ae
	hB = af
	hC = ag
	hD = ah
	hE = ai
	hF = bU
	hG = aj
	hH = ak
	hI = al
	hJ = bU
	goto Y
bx:
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hy
	b3 = 0
	if hy != 0 {
		be = bV
		bf = bX
		bg = bY
		bh = bZ
		bi = i
		bj = b0
		bk = b1
		bl = b3
		bm = b3
		bn = b2
		goto u
	}
	hz = bV
	hA = bW
	hB = bX
	hC = bY
	hD = bZ
	hE = i
	hF = b0
	hG = b3
	hH = b1
	hI = b3
	hJ = b2
	goto Y
}
func Fn9352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, gB, b, c, gC, gD, ch, bw, gE, gF, gG, gH, ci, bx, gI, cj int32
	var gJ, gK, gL, gM, ck, cl, gN, cm, by, gO, cn, gP, gQ, S, co, cp int32
	var cq, gR, cr, cs, gS, ae, ct, bz, gT, gU, bA, cu, cv, cw, cx, gV int32
	var bB, gW, ax, cy, cz, gX, gY, gZ, cA, w, g0, cB, g1, cC, g2, g3 int32
	var h, aT, aU, cD, cE, g4, cF, bC, g5, cG, g6, g7, L, cH, aV, cI int32
	var bD, cJ, g8, cK, g9, ha, bE, bF, cL, cM, cN, cO, T, af, cP, cQ int32
	var hb, ay, cR, hc, cS, cT, cU, cV, bG, cW, cX, bH, cY, cZ, c0, c1 int32
	var ag, bI, c2, c3, c4, c5, c6, bJ, hd, he, az, c7, c8, c9, hf, hg int32
	var N, hh, da, hi, db, hj, hk, s, dc, dd, hl, hm, aW, bK, de, df int32
	var dg, dh, aA, di, bL, dj, hn, aB, dk, dl, dm, ho, hp, ah, hq, hr int32
	var x, hs, ht, aX, bM, dn, do, dp, dq, aC, dr, bN, ds, dt, ai, du int32
	var dv, dw, dx, dy, dz, dA, hu, hv, hw, hx, hy, hz, hA, bO, hB, aj int32
	var dB, dC, dD, dE, bP, bQ, aY, dF, ak, bR, dG, dH, hC, bS, U, hD int32
	var dI, bT, dJ, bU, dK, hE, aZ, a0, a1, hF, dL, bV, dM, dN, hG, hH int32
	var hI, a2, dO, dP, hJ, hK, hL, dQ, dR, dS, dT, al, aD, am, an, ao int32
	var dU, hM, hN, hO, aE, aF, dV, dW, dX, dY, dZ, d0, d1, hP, d2, hQ int32
	var hR, hS, hT, hU, d3, hV, hW, hX, hY, hZ, h0, h1, d4, a3, bW, bX int32
	var bY, d5, t, aG, ap, O, P, h2, h3, h4, h5, h6, bZ, d6, d7, h7 int32
	var h8, h9, ia, b0, aq, y, z, d8, a4, d9, ea, eb, ec, ed, ee, ef int32
	var a5, eg, eh, ei, a6, ej, ek, el, a7, em, en, eo, a8, ep, eq, er int32
	var es, et, eu, ev, ib, ew, ic, id, ex, ey, aH, aI, aJ, aK, ez, eA int32
	var eB, eC, eD, eE, eF, eG, d, ie, eH, ig, eI, ih, ii, ij, eJ, ik int32
	var il, im, in, V, eK, eL, eM, eN, eO, b1, io, ip, iq, ir, a9, eP int32
	var eQ, b2, b3, eR, W, eS, b4, is, it, aL, eT, eU, eV, eW, ba, eX int32
	var eY, bb, eZ, e0, bc, e1, e2, bd, e3, e4, e5, be, e6, e7, e8, bf int32
	var e9, fa, u, fb, iu, bg, X, Q, iv, fc, iw, ix, iy, iz, iA, b5 int32
	var fd, b6, fe, iB, ff, b7, fg, iC, iD, b8, bh, iE, b9, iF, aM, fh int32
	var fi, iG, iH, iI, fj, A, iJ, fk, iK, fl, iL, iM, i, bi, fm, fn int32
	var fo, Y, ca, iN, fp, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY int32
	var iZ, aN, R, fq, i0, i1, i2, fr, ar, fs, ft, i3, i4, cb, cc, fu int32
	var fv, fw, fx, as, Z, fy, fz, i5, i6, fA, i7, aa, fB, bj, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, bk, fK, fL, i8, fM, cd, i9, fN, ja, jb int32
	var e, fO, ce, fP, jc, jd, ab, fQ, je, jf, bl, fR, fS, fT, fU, fV int32
	var fW, cf, fX, fY, jg, jh, ji, jj, jk, jl, fZ, f0, jm, aO, aP, bm int32
	var bn, bo, f1, B, v, C, f, D, E, F, G, f2, bp, jn, bq, br int32
	var f3, f4, f5, f6, aQ, f7, f8, aR, aS, f9, ga, gb, gc, gd, ge, j int32
	var k, l, g, n, o, p, q, r, bs, gf, gg, gh, gi, gj, gk, gl int32
	var gm, ac, at, H, I, au, J, bt, gn, gp, bu, gq, gr, gs, gt, gu int32
	var gv, jo, gw, ad, av, aw, jp, gx, gy int32
	var gz, cg, bv, gA int64
	K = 0
	gB = m.G0
	b = gB - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gC {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	default:
		gx = b
		gy = K
	}
aZ:
	m.G0 = gx + 64
	return gy
h:
	jp = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	gx = aw
	gy = jp
	goto aZ
d:
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = -1
	Fn8975(m, ad)
	a = m.M
	aw = av
	goto h
e:
	bt = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if bt == 0 {
		goto q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gn {
		goto q
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gp
	if gp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
q:
	bu = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if bu == 0 {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gq {
		goto r
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gr
	if gr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
r:
	if I == 0 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		goto s
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if J == 0 {
		goto t
	}
	gu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	jo = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if jo == 0 {
		ad = ac
		av = H
		goto d
	}
	gw = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, gw+33544, au, gw+918)
	a = m.M
	ad = ac
	av = H
	goto d
b:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if bs == 0 {
		goto u
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gf {
		goto u
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gg
	if gg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gh {
		goto v
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gi
	if gi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	gj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gj {
		goto w
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gk
	if gk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if r == 0 {
		ac = j
		at = k
		H = g
		I = n
		au = o
		J = q
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gl {
		ac = j
		at = k
		H = g
		I = n
		au = o
		J = q
		goto e
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gm
	if gm != 0 {
		ac = j
		at = k
		H = g
		I = n
		au = o
		J = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ac = j
	at = k
	H = g
	I = n
	au = o
	J = q
	goto e
U:
	ge = 0
	j = l0
	k = l1
	l = ge
	g = b
	n = ga
	o = gb
	p = ge
	q = gc
	r = gd
	goto b
i:
	f9 = 0
	ga = aR
	gb = aS
	gc = f9
	gd = f9
	goto U
V:
	aR = 0
	aS = 611
	goto i
f:
	f2 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(f2)))
	jn = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f2))) = jn
	bq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	br = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bp == 0 {
		goto x
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f3 {
		goto x
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f4
	if f4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
x:
	if br == 0 {
		goto y
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f5 {
		goto y
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f6
	if f6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
y:
	aQ = 0
	if bq == aQ {
		j = B
		k = v
		l = C
		g = f
		n = D
		o = E
		p = F
		q = G
		r = aQ
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f7 {
		j = B
		k = v
		l = C
		g = f
		n = D
		o = E
		p = F
		q = G
		r = aQ
		goto b
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f8
	if f8 != 0 {
		j = B
		k = v
		l = C
		g = f
		n = D
		o = E
		p = F
		q = G
		r = aQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	j = B
	k = v
	l = C
	g = f
	n = D
	o = E
	p = F
	q = G
	r = aQ
	goto b
m:
	f1 = 0
	B = l0
	v = l1
	C = f1
	f = b
	D = bm
	E = bn
	F = f1
	G = bo
	goto f
j:
	bm = 0
	bn = aO
	bo = aP
	goto m
W:
	bm = 0
	bn = 617
	bo = u
	goto m
k:
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < f0 {
		ad = l0
		av = b
		goto d
	}
	jm = m.G5
	*(*int32)(unsafe.Add(a, uint32(jm))) = f0 + 1
	ad = l0
	av = b
	goto d
a:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bd == 0 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e3 {
		goto z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e4
	if e4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
z:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be == e5 {
		goto A
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		goto A
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	if e7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
A:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e8
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bf == e8 {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iu = m.G77
	bg = 614
	if fb == u {
		aO = bg
		aP = u
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(iu)))
	if X == Q {
		goto C
	}
	iv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(iv)+84))
	if fc&67108864 == 0 {
		goto a0
	}
	iw = Fn8965(m, X, Q)
	a = m.M
	b8 = iw
X:
	if b8 == 0 {
		aO = bg
		aP = u
		goto j
	}
C:
	bh = m.G1
	Fn8947(m, bh+33510, 614, bh+918)
	a = m.M
	Fn8948(m, l1, b+48, b+52, b+56)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[69])))
	b9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[70])))
	iF = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iE, b9, iF)
	a = m.M
	if aM == 0 {
		goto a1
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fh {
		A = aM
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh + 1
	A = aM
Y:
	iJ = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[71])))
	iK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if fl == 0 {
		goto a2
	}
	iL = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, A, fk)
	a = m.M
	i = iL
a3:
	bi = 617
	if i != 0 {
		goto a4
	}
	fm = 0
	B = l0
	v = l1
	C = A
	f = b
	D = fm
	E = bi
	F = fm
	G = u
	goto f
l:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	eS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eS + 1
a5:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	aL = m.Env.PyObject_VectorcallMethod(m, it, b, int32(-2147483647), b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	eT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eT {
		goto Z
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eU
	if eU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if aL != 0 {
		goto a6
	}
	bm = b4
	bn = 622
	bo = 0
	goto m
aa:
	if 1073741823 < b3 {
		goto l
	}
	eR = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eR
	if eR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto l
c:
	if d == 0 {
		goto l
	}
	ie = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[73])))
	ig = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(ig)+64))
	if eI != 0 {
		goto a7
	}
	ih = m.Env.PyObject_Call(m, d, eH, int32(0))
	a = m.M
	V = ih
ab:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto ac
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if V == 0 {
		goto a
	}
	eM = Fn9287(m, l0, V, b+60)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto ad
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	if eM == 1 {
		goto a8
	}
	if eM != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = b1
	b3 = io
	goto aa
ae:
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	d = eF
	goto c
af:
	if aK == 0 {
		goto D
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ez {
		goto D
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eA
	if eA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	if aH == 0 {
		goto E
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eB {
		goto E
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eC
	if eC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
E:
	if aJ == 0 {
		d = aI
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eD {
		d = aI
		goto c
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eE
	if eE != 0 {
		d = aI
		goto c
	}
	eF = aI
	eG = aJ
	goto ae
aY:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gA
	ib = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ew
	ic = *(*int32)(unsafe.Add(a, uint32(c)+32))
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ic
	if l2 == ew {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ex {
		goto l
	}
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ey
	b2 = l2
	b3 = ey
	goto aa
a9:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 == 0 {
		goto F
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eg {
		goto F
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eh
	if eh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 == ei {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ej {
		goto G
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ek
	if ek != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a7 == el {
		goto H
	}
	em = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < em {
		goto H
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = en
	if en != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
H:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aG
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	if a8 == ep {
		goto I
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eq {
		goto I
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = er
	if er != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
I:
	if P == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if O == 0 {
		d = ap
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eu {
		d = ap
		goto c
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ev
	if ev != 0 {
		d = ap
		goto c
	}
	eF = ap
	eG = O
	goto ae
ag:
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	goto a
g:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aq
	if a4 == 0 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d9 {
		goto K
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ea
	if ea != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
K:
	if z == 0 {
		goto L
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto L
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if y == 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ed {
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ee
	if ee != 0 {
		goto a
	}
	ef = y
	goto ag
M:
	h2 = m.G31
	if t == h2 {
		goto ah
	}
	h3 = m.G30
	if t == h3 {
		goto ah
	}
	h4 = m.G5
	if t != h4 {
		goto ba
	}
ah:
	h5 = m.G31
	bZ = base.B2i32(t == h5)
bb:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d6 {
		goto ai
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d7
	if d7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	if bZ < 0 {
		aq = aG
		y = O
		z = P
		goto g
	}
	if bZ != 0 {
		goto a9
	}
	h7 = m.Env.PyThreadState_Get(m)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8992(m, h7, h8, h9, ia)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	aq = aG
	y = O
	z = P
	goto g
aX:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	hY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h0
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	bW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	bX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	bY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bv
	if l2 == a3 {
		aq = bX
		y = bY
		z = bW
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d5 {
		t = l2
		aG = bX
		ap = d4
		O = bY
		P = bW
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d5 + 1
	t = l2
	aG = bX
	ap = d4
	O = bY
	P = bW
	goto M
aj:
	ao = 0
	Fn8899(m, ao)
	a = m.M
	Fn8899(m, ao)
	a = m.M
	Fn8899(m, ao)
	a = m.M
	Fn8899(m, ao)
	a = m.M
	Fn8899(m, ao)
	a = m.M
	dU = m.G1
	Fn8947(m, dU+33510, 615, dU+918)
	a = m.M
	Fn8948(m, l1, b+56, b+52, b+48)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b))) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hO
	aE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aE == ao {
		aq = al
		y = am
		z = an
		goto g
	}
	aF = Fn8998(m, aD, aE, 0)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dV {
		goto ak
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dW
	if dW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	if aF == 0 {
		aq = al
		y = am
		z = an
		goto g
	}
	dZ = Fn9287(m, l0, aF, b+60)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d0 {
		goto am
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d1
	if d1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
am:
	if dZ == 1 {
		goto bc
	}
	if dZ != 0 {
		aq = al
		y = am
		z = an
		goto g
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d2
	t = hP
	aG = al
	ap = d2
	O = am
	P = an
	goto M
aW:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cg
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cg
	dS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hK
	if l2 != 0 {
		aH = dT
		aI = dR
		aJ = dS
		aK = dQ
		goto af
	}
	al = dT
	aD = dR
	am = dS
	an = dQ
	goto aj
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dG {
		goto an
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = dH
	if dH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bS = hC
bd:
	U = *(*int32)(unsafe.Add(a, uint32(bS)))
	if U == 0 {
		goto be
	}
	hD = m.G5
	if U != hD {
		goto bf
	}
be:
	dI = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if dI != 0 {
		bS = dI
		goto bd
	}
	bT = 0
	aZ = bT
	a0 = bT
	a1 = bT
bg:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = Fn9287(m, l0, hF, b+60)
	a = m.M
	if dL == 1 {
		goto bh
	}
	if dL != 0 {
		al = aZ
		aD = ak
		am = a0
		an = a1
		goto aj
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aH = aZ
	aI = ak
	aJ = a0
	aK = a1
	goto af
ap:
	if 1073741823 < bQ {
		ak = aY
		goto n
	}
	dF = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dF
	if dF != 0 {
		ak = aY
		goto n
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	ak = aY
	goto n
bi:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dD {
		ak = bO
		goto n
	}
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dE
	bP = l2
	bQ = dE
	aY = bO
	goto ap
o:
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dB {
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC
	if dC == 0 {
		ef = aj
		goto ag
	}
	goto a
aV:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = gz
	bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hB
	if l2 != 0 {
		goto bi
	}
	aj = bO
	goto o
aU:
	gD = m.G5
	if l2 == gD {
		goto bj
	}
	ch = 600
	bw = 0
	if l2 == bw {
		aR = bw
		aS = ch
		goto i
	}
	gE = m.G1
	gF = m.G10
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	m.Env.PyErr_SetString(m, gG, gE+77816)
	a = m.M
	aR = bw
	aS = ch
	goto i
bj:
	gH = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[74])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if cj == 0 {
		goto bk
	}
	gJ = m.G31
	gK = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, bx, ci, gJ)
	a = m.M
	ck = gK
bl:
	cl = 0
	if cl <= ck {
		goto bm
	}
	aR = cl
	aS = 607
	goto i
bk:
	gL = m.G31
	gM = m.Env.PyObject_SetAttr(m, bx, ci, gL)
	a = m.M
	ck = gM
	goto bl
bm:
	gN = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[75])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(by)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cn == 0 {
		goto bn
	}
	gP = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, by, cm)
	a = m.M
	S = gP
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	if S != 0 {
		goto bp
	}
	co = 0
	ac = l0
	at = l1
	H = b
	I = co
	au = 608
	J = co
	goto e
bn:
	gQ = m.Env.PyObject_GetAttr(m, by, cm)
	a = m.M
	S = gQ
	goto bo
bp:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto aq
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aq:
	gR = m.G5
	if S != gR {
		goto bq
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < cs {
		ad = l0
		av = b
		goto d
	}
	gS = m.G5
	*(*int32)(unsafe.Add(a, uint32(gS))) = cs + 1
	ad = l0
	av = b
	goto d
bq:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct + 1
br:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	bA = m.Env.PyObject_VectorcallMethod(m, gU, b, int32(-2147483647), bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		goto ar
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	if bA == 0 {
		aR = bz
		aS = 610
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[69])))
	bB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[77])))
	gW = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bB, gW)
	a = m.M
	if ax == cw {
		goto bs
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cy {
		w = ax
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cy + 1
	w = ax
as:
	g0 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[78])))
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cC == 0 {
		goto bt
	}
	g2 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, w, cB)
	a = m.M
	h = g2
bu:
	aT = 611
	if h != 0 {
		goto bv
	}
	aU = 0
	j = l0
	k = l1
	l = aU
	g = b
	n = aU
	o = aT
	p = w
	q = aU
	r = aU
	goto b
bs:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bw
	}
	gX = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cz, gY)
	a = m.M
	if gZ == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cA = Fn8967(m, bB)
	a = m.M
	if cA == 0 {
		goto V
	}
	w = cA
	goto as
bt:
	g3 = m.Env.PyObject_GetAttr(m, w, cB)
	a = m.M
	h = g3
	goto bu
bv:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto at
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	g4 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[79])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cG == 0 {
		goto bx
	}
	g6 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, bC, cF)
	a = m.M
	L = g6
by:
	cH = 0
	if L != 0 {
		goto bz
	}
	ga = cH
	gb = aT
	gc = 0
	gd = h
	goto U
bx:
	g7 = m.Env.PyObject_GetAttr(m, bC, cF)
	a = m.M
	L = g7
	goto by
bz:
	aV = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	if aV == 0 {
		cI = 0
		j = l0
		k = l1
		l = cI
		g = b
		n = cH
		o = aT
		p = L
		q = cI
		r = h
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cJ {
		cK = bD
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cJ + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = g8
bA:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = cK
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ha = m.G43
	if g9 == ha {
		goto bB
	}
	T = 0
	af = h
	cP = b + 4
	cQ = -2147483648
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	hb = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	if ay == 0 {
		c2 = T
		c3 = L
		c4 = af
		goto bD
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cR + 1
bE:
	hc = m.Env.PyObject_Vectorcall(m, af, cP, cQ, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hc
	if T == 0 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto au
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cW {
		goto av
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = cX
	if cX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cY {
		goto aw
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = cZ
	if cZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c0 {
		goto ax
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c1
	if c1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ag != 0 {
		goto bF
	}
	bI = 0
	c2 = bI
	c3 = bI
	c4 = bI
bD:
	c5 = 0
	j = l0
	k = l1
	l = c2
	g = b
	n = c5
	o = aT
	p = c3
	q = c5
	r = c4
	goto b
bB:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cL {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cL + 1
bG:
	cM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cM + 1
bH:
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto ay
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	T = bF
	af = bE
	cP = b
	cQ = 1
	goto bC
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6 + 1
bI:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[81])))
	az = m.Env.PyObject_VectorcallMethod(m, he, b, int32(-2147483647), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	Fn8899(m, ag)
	a = m.M
	if az == 0 {
		ac = l0
		at = l1
		H = b
		I = bJ
		au = 612
		J = 0
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c7 {
		goto az
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c8
	if c8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c9
	Fn8945(m, l1, b+44, b+40, b+36)
	a = m.M
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[82])))
	N = Fn8951(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	if N == c9 {
		goto a
	}
	hh = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[83])))
	hi = *(*int32)(unsafe.Add(a, uint32(N)+4))
	db = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if db == 0 {
		goto bJ
	}
	hj = m.T0[db].(func(*base.Module, int32, int32) int32)(m, N, da)
	a = m.M
	s = hj
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	if s == 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dc {
		goto aA
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dd
	if dd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hm = m.G43
	if hl == hm {
		goto bL
	}
	aA = s
	di = b + 4
	bL = 0
	dj = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	hn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hn
	aB = Fn8957(m, aA, di, dj, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn8899(m, bL)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto aB
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dm
	if aB == dm {
		goto a
	}
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[84])))
	ah = Fn9353(m, aB, hp)
	a = m.M
	if ah == 0 {
		goto a
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[85])))
	x = Fn9353(m, aB, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	if x == 0 {
		aj = ah
		goto o
	}
	hs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ht = m.G43
	if hs == ht {
		goto bN
	}
	aC = x
	dr = b + 4
	bN = 0
	ds = -2147483648
bO:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	ai = Fn8957(m, aC, dr, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	Fn8899(m, bN)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < du {
		goto aC
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dv
	if dv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aC:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	if ai == dw {
		aj = ah
		goto o
	}
	dx = Fn9287(m, l0, ai, b+60)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dy {
		goto aD
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz
	if dz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if dx == 1 {
		goto bP
	}
	if dx != 0 {
		aj = ah
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(dA)))
	bP = dA
	bQ = hu
	aY = ah
	goto ap
bJ:
	hk = m.Env.PyObject_GetAttr(m, N, da)
	a = m.M
	s = hk
	goto bK
bL:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < de {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = de + 1
bQ:
	df = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < df {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = df + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto aE
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	aA = aW
	di = b
	bL = bK
	dj = 2
	goto bM
bN:
	aX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dn {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dn + 1
bS:
	do = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < do {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = do + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dp {
		goto aF
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dq
	if dq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	aC = aX
	dr = b
	bN = bM
	ds = 1
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	hv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ah
	hx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hx
	Fn8985(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aw = b
	goto h
bf:
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dJ + 1
bU:
	bU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dK + 1
bV:
	hE = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	aZ = U
	a0 = hE
	a1 = bU
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	hG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hI
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a2 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dO {
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dP
	if dP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aw = b
	goto h
bc:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hU
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d3
	hV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aw = b
	goto h
ba:
	h6 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bZ = h6
	goto bb
a7:
	ii = m.G1
	ij = m.Env.Py_EnterRecursiveCall(m, ii+19140)
	a = m.M
	if ij != 0 {
		goto aG
	}
	eJ = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, d, eH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eJ != 0 {
		V = eJ
		goto ab
	}
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik != 0 {
		goto aG
	}
	il = m.G1
	im = m.G12
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	m.Env.PyErr_SetString(m, in, il+55227)
	a = m.M
aG:
	V = 0
	goto ab
a8:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ir
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eP {
		goto P
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eQ
	if eQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aw = b
	goto h
a6:
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto aH
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aH:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba == 0 {
		goto Q
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eX {
		goto Q
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eY
	if eY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bb == 0 {
		goto R
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e0
	if e0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
R:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bc == 0 {
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e1 {
		goto k
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e2
	if e2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto k
a0:
	ix = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+84))
	if -1 < iy {
		goto p
	}
	if -1 < fc {
		goto p
	}
	iz = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if iz&1073741824 == 0 {
		goto p
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if iA&64 == 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)+172))
	if b5 == 0 {
		goto bW
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if fd < 1 {
		aO = bg
		aP = u
		goto j
	}
	b6 = b5 + 16
	fe = fd
bX:
	iB = *(*int32)(unsafe.Add(a, uint32(b6)))
	if iB == Q {
		goto C
	}
	ff = fe + -1
	if ff == 0 {
		aO = bg
		aP = u
		goto j
	}
	b6 = b6 + 4
	fe = ff
	goto bX
p:
	iD = m.Env.PyErr_GivenExceptionMatches(m, X, Q)
	a = m.M
	b8 = iD
	goto X
bW:
	b7 = X
bY:
	if b7 == 0 {
		goto bZ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if fg != Q {
		b7 = fg
		goto bY
	}
	goto C
bZ:
	iC = m.G14
	b8 = base.B2i32(Q == iC)
	goto X
a1:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto b0
	}
	iG = m.G11
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, fi, iH)
	a = m.M
	if iI == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	fj = Fn8967(m, b9)
	a = m.M
	if fj == 0 {
		goto W
	}
	A = fj
	goto Y
a2:
	iM = m.Env.PyObject_GetAttr(m, A, fk)
	a = m.M
	i = iM
	goto a3
a4:
	fn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iN = m.G17
	if ca != iN {
		goto b1
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fp {
		R = Y
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fp + 1
	iO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = iO
S:
	if aN != 0 {
		R = aN
		goto aJ
	}
	bm = i
	bn = 618
	bo = u
	goto m
aJ:
	fq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ar = Fn9300(m, b+24, 3, i2+67, fr<<25>>31+int32(uint32(fr)>>2)&7)
	a = m.M
	if ar != 0 {
		goto b2
	}
	B = l0
	v = l1
	C = R
	f = b
	D = i
	E = bi
	F = 0
	G = u
	goto f
b1:
	iP = m.G36
	if ca == iP {
		iQ = m.G36
		iR = *(*int32)(unsafe.Add(a, uint32(iQ)+44))
		iS = m.T0[iR].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		aN = iS
		goto S
	}
	iT = m.G35
	if ca == iT {
		iU = m.G35
		iV = *(*int32)(unsafe.Add(a, uint32(iU)+44))
		iW = m.T0[iV].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		aN = iW
		goto S
	}
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[88])))
	iZ = m.Env.PyObject_Format(m, Y, iY)
	a = m.M
	aN = iZ
	goto S
b2:
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto aK
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ft
	if ft != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	i3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i4 = m.G43
	if i3 == i4 {
		goto b3
	}
	as = i
	Z = 0
	fy = b | 4
	fz = -2147483646
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	i5 = m.G16
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i6
	fA = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i7
	aa = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[90])))
	if aa != 0 {
		goto b5
	}
	B = l0
	v = l1
	C = 0
	f = b
	D = as
	E = bi
	F = Z
	G = ar
	goto f
b3:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fu {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fu + 1
b6:
	fv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fv {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fv + 1
b7:
	fw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fw {
		goto aL
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fx
	if fx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aL:
	as = cb
	Z = cc
	fy = b
	fz = 3
	goto b4
b5:
	fB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fB {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fB + 1
b8:
	bj = m.Env.PyObject_Vectorcall(m, as, fy, fz, aa)
	a = m.M
	if Z == 0 {
		goto T
	}
	fC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fC {
		goto T
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fD
	if fD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		goto aM
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aM:
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto aN
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	fI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fI {
		goto aO
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fJ
	if fJ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aO:
	if bj == 0 {
		bk = 0
		B = l0
		v = l1
		C = bk
		f = b
		D = bk
		E = bi
		F = bk
		G = bk
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fK {
		goto aP
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fL
	if fL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aP:
	i8 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[75])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if fN == 0 {
		goto b9
	}
	ja = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, cd, fM)
	a = m.M
	e = ja
ca:
	fO = 620
	ce = 0
	if e == ce {
		aO = fO
		aP = ce
		goto j
	}
	fP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fP {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fP + 1
cb:
	jc = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jc
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	jd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[91])))
	if ab == 0 {
		cf = e
		goto cc
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fQ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fQ + 1
cd:
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[92])))
	bl = m.Env.PyObject_VectorcallMethod(m, jf, b, int32(-2147483647), ab)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fR {
		goto aQ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fS
	if fS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aQ:
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fT {
		goto aR
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fU
	if fU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	fV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fV {
		goto aS
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fW
	if fW != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aS:
	if bl != 0 {
		goto ce
	}
	cf = 0
cc:
	B = l0
	v = l1
	C = cf
	f = b
	D = cf
	E = fO
	F = 0
	G = ce
	goto f
b9:
	jb = m.Env.PyObject_GetAttr(m, cd, fM)
	a = m.M
	e = jb
	goto ca
ce:
	fX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8899(m, jg)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8899(m, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8899(m, ji)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8949(m, l1, jj, jk, jl)
	a = m.M
	goto k
}
func Fn12591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gC, b, ci, gD, aS, cj, bu, ck, bv, cl, bw, gE, gF, bx, cm, by int32
	var cn, aT, gG, gH, gI, bz, gJ, gK, co, bA, bB, cp, gL, cq, cr, bC int32
	var ae, af, gM, gN, gO, gP, cs, g, f, r, ct, gQ, gR, aA, cu, cv int32
	var cw, cx, cy, bD, ag, gS, bE, N, gT, cz, bF, cA, bG, cB, gU, O int32
	var P, Q, gV, cC, gW, cD, gX, gY, R, gZ, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, g0, bH, g1, aB, cN, aU, g2, g3, g4, aV, cO, cP, cQ int32
	var g5, cR, g6, g7, cS, g8, g9, ha, cT, bI, S, hb, cU, hc, cV, hd int32
	var he, T, cW, cX, bJ, cY, cZ, c0, c1, c2, hf, aW, hg, l, c3, c4 int32
	var hh, hi, hj, c5, bK, c6, c7, hk, hl, hm, c8, bL, U, hn, c9, ho int32
	var da, hp, hq, ah, db, dc, V, hr, dd, hs, de, ht, hu, ai, df, dg int32
	var dh, di, e, aX, hv, bM, W, hw, dj, bN, dk, bO, dl, hx, aj, s int32
	var t, dm, dn, hy, bP, hz, aC, do, dp, hA, hB, hC, dq, u, hD, dr int32
	var hE, ds, hF, hG, n, dt, du, hH, hI, ak, al, dv, dw, bQ, bR, dx int32
	var dy, C, X, aY, aZ, dz, aD, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, hJ, dO, hK, dP, hL, aE, a0, dQ, dR, o, bS int32
	var a1, dS, dT, dU, dV, dW, dX, hM, a2, Y, D, hN, dY, hO, hP, hQ int32
	var hR, hS, bT, dZ, bU, d0, hT, d1, bV, d2, hU, hV, bW, d3, h, d4 int32
	var hW, d5, hX, d6, hY, hZ, p, aF, d7, h0, bX, h1, aG, d8, d9, h2 int32
	var h3, h4, ea, h5, i, h6, h7, h8, h9, eb, ec, ed, ee, am, ia, bY int32
	var Z, ib, ef, bZ, eg, b0, eh, ic, E, F, G, ei, ej, id, b1, ie int32
	var aH, ek, el, ig, ih, ii, em, b2, H, ij, en, ik, eo, il, im, q int32
	var b3, ep, eq, er, in, io, an, ao, es, et, b4, b5, eu, ev, I, aa int32
	var a3, a4, ip, iq, ew, aI, ex, ey, ez, eA, ir, is, it, eB, eC, eD int32
	var ap, iu, eE, iv, eF, iw, ix, iy, iz, iA, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, v, eQ, eR, iB, iC, J, iD, eS, iE, eT, iF, iG int32
	var w, eU, eV, iH, iI, aJ, aK, eW, eX, b6, b7, eY, eZ, ab, aL, a5 int32
	var a6, iJ, iK, e0, e1, e2, iL, aM, b8, a7, e3, e4, e5, iM, iN, iO int32
	var iP, iQ, iR, aq, e6, e7, e8, e9, iS, b9, iT, iU, fa, fb, fc, x int32
	var iV, fd, iW, fe, iX, iY, ac, ff, fg, fh, fi, fj, fk, fl, fm, ca int32
	var iZ, fn, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, a8, fo, a9 int32
	var jb, ar, jc, ba, fp, fq, fr, fs, ft, fu, fv, y, fw, jd, je, fx int32
	var jf, fy, aN, fz, fA, cb, jg, jh, as, fB, fC, fD, cc, cd, ce, fE int32
	var fF, bb, bc, fG, bd, be, z, A, at, aO, ad, fH, fI, bf, fJ, fK int32
	var fL, fM, fN, fO, B, ji, jj, fP, fQ, fR, cf, fS, aP, fT, cg, fU int32
	var au, av, ch, fV, fW, fX, bg, fY, fZ, f0, f1, f2, f3, aw, bh, bi int32
	var jk, jl, bj, f4, f5, f6, f7, f8, f9, ax, K, ga, bk, gb, gc, gd int32
	var ge, gf, gg, c, d, bl, gh, gi, j, k, bm, gj, gk, bn, gl, gm int32
	var bo, gn, gp, gq, ay, az, gr, gs, L, bp, gt, gu, bq, gv, gw, aQ int32
	var br, jm, jn, jo, bs, gx, gy, bt, gz, gA, gB, aR int32
	var jp int64
	_, _, _, _ = gI, jc, jl, jo
	gC = m.G0
	b = gC - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ci = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gD
	jp = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jp
	if l3 == 0 {
		goto ac
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto i
	}
	if aS == 0 {
		goto ac
	}
	cj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto ad
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 39543
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT + 30144
	gG = m.G10
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, aT+122397, b)
	a = m.M
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bt == 0 {
		goto p
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gz {
		goto p
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gA
	if gA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	gB = m.G1
	Fn12445(m, gB+39500, 146, gB+854)
	a = m.M
	aR = 0
k:
	m.G0 = b + 128
	return aR
i:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bs == 0 {
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gx {
		goto j
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gy
	if gy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br + 39543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br + 30144
	jm = m.G10
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, br+122397, b+32)
	a = m.M
	goto i
aW:
	aQ = ae + 2
	goto f
aX:
	aQ = ae + 3
	goto f
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ct + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aA = m.Env.PyObject_VectorcallMethod(m, gR, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cw
	if aA != 0 {
		goto aZ
	}
	c = cw
	d = 151
a:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bl == 0 {
		j = c
		k = d
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gh {
		j = c
		k = d
		goto b
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gi
	if gi != 0 {
		j = c
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	j = c
	k = d
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto q
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gj {
		goto q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gk
	if gk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bn == 0 {
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gl {
		goto r
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gm
	if gm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo == 0 {
		goto s
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto s
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	gq = m.G1
	Fn12445(m, gq+39500, k, gq+854)
	a = m.M
	ay = j
	az = 0
af:
	if ay == 0 {
		L = az
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gr {
		L = az
		goto m
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gs
	if gs != 0 {
		L = az
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	L = az
m:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bp == 0 {
		goto t
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gt {
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gu
	if gu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq == 0 {
		aR = L
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gv {
		aR = L
		goto k
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gw
	if gw != 0 {
		aR = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aR = L
	goto k
ag:
	co = (2 - l2) & 3
	if co == 0 {
		bC = l2
		goto a0
	}
	bA = l2
	bB = b + 56 + l2<<2
	cp = co
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gL == 0 {
		aQ = bA
		goto f
	}
	cq = bA + 1
	cr = cp + -1
	if cr != 0 {
		bA = cq
		bB = bB + 4
		cp = cr
		goto a1
	}
	bC = cq
a0:
	if uint32(l2+1) < 3 {
		goto l
	}
	ae = bC
	af = b + 56 + bC<<2
a2:
	gM = *(*int32)(unsafe.Add(a, uint32(af)))
	if gM == 0 {
		aQ = ae
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if gN != 0 {
		goto a3
	}
	aQ = ae + 1
	goto f
aT:
	bz = 0
	gJ = m.G1
	gK = Fn12564(m, l3, cj, b+96, bz, b+56, l2, aS, gJ+39543, bz)
	a = m.M
	if gK < bz {
		goto i
	}
	goto ag
ac:
	if l2 != 2 {
		goto aV
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cm + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	goto l
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = 0
	gE = m.G1
	gF = Fn12564(m, l3, cj, b+96, bw, b+56, l2, aS, gE+39543, bw)
	a = m.M
	if gF < bw {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ck {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	goto ad
a3:
	gO = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if gO == 0 {
		goto aW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if gP == 0 {
		goto aX
	}
	cs = ae + 4
	if cs != 2 {
		ae = cs
		af = af + 16
		goto a2
	}
	goto l
aZ:
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ah:
	bD = b + 100
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bE = gS
a8:
	N = *(*int32)(unsafe.Add(a, uint32(bE)))
	if N == 0 {
		goto a9
	}
	gT = m.G5
	if N != gT {
		goto ba
	}
a9:
	cz = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if cz != 0 {
		bE = cz
		goto a8
	}
	bF = 0
	O = bF
	P = bF
	Q = bF
bb:
	gV = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[96])))
	gW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cD == 0 {
		goto bc
	}
	gX = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, f, cC)
	a = m.M
	R = gX
bd:
	if R == 0 {
		goto ai
	}
	gZ = m.Env.PyObject_DelItem(m, R, g)
	a = m.M
	if gZ < 0 {
		goto ai
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto aj
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	if P == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	if O == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cM = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[97])))
	bH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[98])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bH, g1)
	a = m.M
	if aB == 0 {
		goto be
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cN {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	S = aB
bg:
	hb = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[99])))
	hc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cV == 0 {
		goto bh
	}
	hd = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, S, cU)
	a = m.M
	T = hd
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if T != 0 {
		goto bj
	}
	c = 0
	d = 157
	goto a
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cA {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cA + 1
bk:
	bG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cB {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cB + 1
bl:
	gU = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	P = bG
	Q = gU
	goto bb
bc:
	gY = m.Env.PyObject_GetAttr(m, f, cC)
	a = m.M
	R = gY
	goto bd
bm:
	Fn12574(m, ag, P, O, Q)
	a = m.M
	c = aU
	d = 153
	goto a
be:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	g8 = m.G11
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, cS, g9)
	a = m.M
	if ha != 0 {
		goto bn
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cT
	j = cT
	k = 157
	goto b
ai:
	Fn12417(m, R)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	g2 = m.G54
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = Fn12573(m, ag, g3)
	a = m.M
	if g4 == aU {
		goto bm
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = cO
	if aV == cO {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	g5 = m.G30
	cR = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < cR {
		goto bo
	}
	g6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(g6))) = cR + 1
bo:
	Fn12574(m, ag, P, O, Q)
	a = m.M
	g7 = m.G30
	L = g7
	goto m
ak:
	bI = Fn12448(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	if bI != 0 {
		S = bI
		goto bg
	}
	j = 0
	k = 157
	goto b
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bh:
	he = m.Env.PyObject_GetAttr(m, S, cU)
	a = m.M
	T = he
	goto bi
bj:
	cW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	cY = Fn12584(m, g, T)
	a = m.M
	if !(bJ <= cY) {
		j = bJ
		k = 157
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[97])))
	aW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[98])))
	hg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, hf, aW, hg)
	a = m.M
	if cY == c1 {
		goto bp
	}
	if l == 0 {
		goto bq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	V = l
bs:
	hr = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[100])))
	hs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if de == 0 {
		goto bt
	}
	ht = m.T0[de].(func(*base.Module, int32, int32) int32)(m, V, dd)
	a = m.M
	ai = ht
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai != 0 {
		goto bv
	}
	j = 0
	k = 158
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bM = hv
bw:
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	if W == 0 {
		goto bx
	}
	hw = m.G5
	if W != hw {
		goto by
	}
bx:
	dj = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if dj != 0 {
		bM = dj
		goto bw
	}
	bN = 0
	aj = bN
	s = bN
	t = bN
bz:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	dn = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[97])))
	bP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[98])))
	hz = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bP, hz)
	a = m.M
	if aC == dm {
		goto bA
	}
	do = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < do {
		u = aC
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = do + 1
	u = aC
an:
	hD = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[98])))
	hE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if ds == 0 {
		goto bB
	}
	hF = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, u, dr)
	a = m.M
	n = hF
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	if n == 0 {
		o = u
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto ao
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hI = m.G43
	if hH == hI {
		goto bD
	}
	C = 0
	X = n
	aY = bD
	aZ = -2147483646
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	dz = 0
	aD = Fn12434(m, X, aY, aZ, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	if C == dz {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto z
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dB
	if dB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dE
	if aD == dE {
		goto bE
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aq:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dH
	if s == dH {
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto A
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if aj == 0 {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dK {
		goto B
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dL
	if dL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	hJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[96])))
	hK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dP == 0 {
		goto bF
	}
	hL = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, f, dO)
	a = m.M
	i = hL
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto bH
	}
	j = e
	k = 170
	goto b
ar:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	e = dh
	goto g
bp:
	if l == 0 {
		goto bI
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c6 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	U = l
bK:
	hn = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[101])))
	ho = *(*int32)(unsafe.Add(a, uint32(U)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if da == 0 {
		goto bL
	}
	hp = m.T0[da].(func(*base.Module, int32, int32) int32)(m, U, c9)
	a = m.M
	ah = hp
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah != 0 {
		goto bN
	}
	c = 0
	d = 160
	goto a
bq:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto as
	}
	hh = m.G11
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_GivenExceptionMatches(m, c4, hi)
	a = m.M
	if hj != 0 {
		goto bO
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	c = c5
	d = 158
	goto a
as:
	bK = Fn12448(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	if bK != 0 {
		V = bK
		goto bs
	}
	c = 0
	d = 158
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bI:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto at
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, c7, hl)
	a = m.M
	if hm != 0 {
		goto bP
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8
	j = c8
	k = 160
	goto b
at:
	bL = Fn12448(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	if bL != 0 {
		U = bL
		goto bK
	}
	j = 0
	k = 160
	goto b
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bL:
	hq = m.Env.PyObject_GetAttr(m, U, c9)
	a = m.M
	ah = hq
	goto bM
bN:
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		e = ah
		goto g
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		e = ah
		goto g
	}
	dh = ah
	di = U
	goto ar
bt:
	hu = m.Env.PyObject_GetAttr(m, V, dd)
	a = m.M
	ai = hu
	goto bu
bv:
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		e = ai
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		e = ai
		goto g
	}
	dh = ai
	di = V
	goto ar
by:
	dk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dk {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dk + 1
bQ:
	bO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dl {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dl + 1
bR:
	hx = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	aj = W
	s = bO
	t = hx
	goto bz
h:
	ga = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aj
	if bk == 0 {
		goto D
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gb {
		goto D
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gc
	if gc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto E
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if t == 0 {
		c = e
		d = K
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gf {
		c = e
		d = K
		goto a
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gg
	if gg != 0 {
		c = e
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = e
	d = K
	goto a
d:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if A == ad {
		goto F
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto F
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bf == 0 {
		goto G
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fJ {
		goto G
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fK
	if fK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	if z == fL {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	fO = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	B = *(*int32)(unsafe.Add(a, uint32(fO)))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ji
	if B == 0 {
		goto bS
	}
	jj = m.G5
	if B != jj {
		goto bT
	}
bS:
	fP = 0
	if B == fP {
		goto I
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fQ {
		goto I
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	if fR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	fU = 0
	au = fU
	av = fU
	ch = fP
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	Fn12582(m, aO, b+92, b+88, b+84)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fV {
		goto au
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fW
	if fW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = ch
	if bg == 0 {
		goto J
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fY {
		goto J
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fZ
	if fZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	if av == 0 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f0 {
		goto K
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f1
	if f1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	if au == 0 {
		goto L
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f2 {
		goto L
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f3
	if f3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto av
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if jk == aw {
		goto av
	}
	jl = m.Env.PyException_SetTraceback(m, bi, aw)
	a = m.M
av:
	bj = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	*(*int32)(unsafe.Add(a, uint32(aO)+88)) = bi
	if bj == 0 {
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
M:
	if bh == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f7
	if f7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	if aw == 0 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	K = at
	goto h
n:
	z = 0
	A = bd
	at = be
	goto d
P:
	iV = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[102])))
	iW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if fe == 0 {
		goto bV
	}
	iX = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, x, fd)
	a = m.M
	ac = iX
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	if ac != 0 {
		goto bX
	}
	z = p
	A = x
	at = aF
	goto d
bF:
	h5 = m.Env.PyObject_GetAttr(m, f, dO)
	a = m.M
	i = h5
	goto bG
c:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 == bS {
		goto Q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Q:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	if o == dU {
		goto R
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dV {
		goto R
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dW
	if dW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	dX = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	hM = m.G67
	a2 = 163
	if dX == 0 {
		K = a2
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	D = *(*int32)(unsafe.Add(a, uint32(hM)))
	if Y == D {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hN)+84))
	if dY&67108864 == 0 {
		goto bY
	}
	hO = Fn12571(m, Y, D)
	a = m.M
	bW = hO
aw:
	if bW == 0 {
		K = a2
		goto h
	}
S:
	d3 = m.G1
	Fn12445(m, d3+39500, 163, d3+854)
	a = m.M
	Fn12582(m, aX, b+120, b+116, b+124)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d4 + 1
bZ:
	hW = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[103])))
	hX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d6 == 0 {
		goto b0
	}
	hY = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, h, d5)
	a = m.M
	p = hY
b1:
	aF = 165
	if p != 0 {
		goto b2
	}
	bd = 0
	be = aF
	goto n
bA:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ax
	}
	hA = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dp, hB)
	a = m.M
	if hC != 0 {
		goto b3
	}
	o = 0
	goto c
ax:
	dq = Fn12448(m, bP)
	a = m.M
	if dq != 0 {
		u = dq
		goto an
	}
	o = 0
	goto c
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bB:
	hG = m.Env.PyObject_GetAttr(m, u, dr)
	a = m.M
	n = hG
	goto bC
bD:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dv + 1
b4:
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dw + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	bQ = 3
	bR = b + 96
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		C = ak
		X = al
		aY = bR
		aZ = bQ
		goto y
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		C = ak
		X = al
		aY = bR
		aZ = bQ
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	C = ak
	X = al
	aY = bR
	aZ = bQ
	goto y
bE:
	aE = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == aE {
		o = aE
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dQ {
		o = aE
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dR
	if dR != 0 {
		o = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	o = aE
	goto c
bY:
	hP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+84))
	if -1 < hQ {
		goto o
	}
	if -1 < dY {
		goto o
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if hR&1073741824 == 0 {
		goto o
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if hS&64 == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if bT == 0 {
		goto b6
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if dZ < 1 {
		K = a2
		goto h
	}
	bU = bT + 16
	d0 = dZ
b7:
	hT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if hT == D {
		goto S
	}
	d1 = d0 + -1
	if d1 == 0 {
		K = a2
		goto h
	}
	bU = bU + 4
	d0 = d1
	goto b7
o:
	hV = m.Env.PyErr_GivenExceptionMatches(m, Y, D)
	a = m.M
	bW = hV
	goto aw
b6:
	bV = Y
b8:
	if bV == 0 {
		goto b9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if d2 != D {
		bV = d2
		goto b8
	}
	goto S
b9:
	hU = m.G14
	bW = base.B2i32(D == hU)
	goto aw
b0:
	hZ = m.Env.PyObject_GetAttr(m, h, d5)
	a = m.M
	p = hZ
	goto b1
b2:
	d7 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[97])))
	bX = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[103])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bX, h1)
	a = m.M
	if aG == 0 {
		goto ca
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		x = aG
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8 + 1
	x = aG
	goto P
ca:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto ay
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, d9, h3)
	a = m.M
	if h4 != 0 {
		goto cb
	}
	z = p
	A = 0
	at = aF
	goto d
ay:
	ea = Fn12448(m, bX)
	a = m.M
	if ea != 0 {
		x = ea
		goto P
	}
	z = p
	A = 0
	at = aF
	goto d
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bH:
	h6 = m.G31
	if i == h6 {
		goto az
	}
	h7 = m.G30
	if i == h7 {
		goto az
	}
	h8 = m.G5
	if i != h8 {
		goto cc
	}
az:
	h9 = m.G31
	ec = base.B2i32(i == h9)
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if ec != 0 {
		goto e
	}
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bY = ia
ce:
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	if Z == 0 {
		goto cf
	}
	ib = m.G5
	if Z != ib {
		goto cg
	}
cf:
	ef = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if ef != 0 {
		bY = ef
		goto ce
	}
	bZ = 0
	E = bZ
	F = bZ
	G = bZ
ch:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ei
	ej = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[97])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[98])))
	ie = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, id, b1, ie)
	a = m.M
	if aH == ei {
		goto ci
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ek {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ek + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	H = aH
ck:
	ij = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[104])))
	ik = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if eo == 0 {
		goto cl
	}
	il = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, H, en)
	a = m.M
	q = il
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	if q != 0 {
		goto cn
	}
	b3 = H
aB:
	ep = 0
	eB = b3
	eC = ep
	eD = ep
co:
	Fn12417(m, eC)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	Fn12417(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	iu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12417(m, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	Fn12417(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	eE = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if eE == ap {
		eF = ap
		goto cp
	}
	iv = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	eF = iv
cp:
	iw = m.G67
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.G25
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = Fn12481(m, eF, iz, ix)
	a = m.M
	if iA != 0 {
		goto cq
	}
	Fn12574(m, am, F, E, G)
	a = m.M
	c = e
	d = 172
	goto a
cc:
	eb = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= eb {
		ec = eb
		goto cd
	}
	c = e
	d = 170
	goto a
e:
	fa = m.G31
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		ay = e
		az = fa
		goto af
	}
	fc = m.G31
	*(*int32)(unsafe.Add(a, uint32(fc))) = fb + 1
	ay = e
	az = fc
	goto af
cg:
	eg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eg {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg + 1
cr:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eh {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eh + 1
cs:
	ic = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	E = Z
	F = b0
	G = ic
	goto ch
cq:
	eP = m.G1
	Fn12445(m, eP+39500, 172, eP+854)
	a = m.M
	Fn12582(m, am, b+124, b+112, b+116)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
ct:
	eR = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[105])))
	J = Fn12432(m, iC)
	a = m.M
	if J == eR {
		b8 = eR
		goto aC
	}
	iD = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[106])))
	iE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if eT == 0 {
		goto cu
	}
	iF = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, J, eS)
	a = m.M
	w = iF
cv:
	if w != 0 {
		goto cw
	}
	b8 = J
aC:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	Fn12417(m, b8)
	a = m.M
	Fn12583(m, a7, b+84, b+88, b+92)
	a = m.M
	Fn12582(m, a7, b+72, b+76, b+80)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e4 {
		goto aD
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e5
	if e5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn12574(m, a7, iM, iN, iO)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12473(m, a7, iP, iQ, iR)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	Fn12574(m, am, F, E, G)
	a = m.M
	c = e
	d = 174
	goto a
cx:
	eG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eI
	if F == eI {
		goto T
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	if E == 0 {
		goto U
	}
	eL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	if G == 0 {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto e
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
cn:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eq {
		goto aF
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = er
	if er != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(q)+4))
	io = m.G43
	if in == io {
		goto cy
	}
	I = 0
	aa = q
	a3 = -2147483647
	a4 = bD
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iq
	ew = 0
	aI = Fn12434(m, aa, a4, a3, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	if I == ew {
		goto W
	}
	ex = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ex {
		goto W
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ey
	if ey != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ez {
		goto aG
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eA
	if eA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if aI != 0 {
		goto cx
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+120))
	is = *(*int32)(unsafe.Add(a, uint32(b)+116))
	it = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eB = ir
	eC = it
	eD = is
	goto co
ci:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aH
	}
	ig = m.G11
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, el, ih)
	a = m.M
	if ii != 0 {
		goto cz
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = em
	b3 = em
	goto aB
aH:
	b2 = Fn12448(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	if b2 != 0 {
		H = b2
		goto ck
	}
	b3 = 0
	goto aB
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cl:
	im = m.Env.PyObject_GetAttr(m, H, en)
	a = m.M
	q = im
	goto cm
cy:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	es = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < es {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = es + 1
cA:
	et = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < et {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = et + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	b4 = 2
	b5 = b + 96
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		I = an
		aa = ao
		a3 = b4
		a4 = b5
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		I = an
		aa = ao
		a3 = b4
		a4 = b5
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = an
	aa = ao
	a3 = b4
	a4 = b5
	goto V
cC:
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12417(m, iS)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	iT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12417(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	iU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12417(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	Fn12574(m, am, F, E, G)
	a = m.M
	goto e
cu:
	iG = m.Env.PyObject_GetAttr(m, J, eS)
	a = m.M
	w = iG
	goto cv
cw:
	eU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eU {
		goto aK
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eV
	if eV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	iH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iI = m.G43
	if iH == iI {
		goto cD
	}
	ab = w
	aL = 0
	a5 = -2147483646
	a6 = bD
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iK
	e0 = Fn12434(m, ab, a6, a5, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e0
	Fn12417(m, aL)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e1 {
		aM = e0
		goto cE
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e2
	if e2 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cF:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aM = iL
cE:
	if aM != 0 {
		goto cC
	}
	b8 = 0
	goto aC
cD:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eW + 1
cG:
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eX {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eX + 1
cH:
	b6 = 3
	b7 = b + 96
	eY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eY {
		ab = aJ
		aL = aK
		a5 = b6
		a6 = b7
		goto X
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eZ
	if eZ != 0 {
		ab = aJ
		aL = aK
		a5 = b6
		a6 = b7
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ab = aJ
	aL = aK
	a5 = b6
	a6 = b7
	goto X
bV:
	iY = m.Env.PyObject_GetAttr(m, x, fd)
	a = m.M
	ac = iY
	goto bW
bX:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aL
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	fh = Fn12584(m, p, ac)
	a = m.M
	if !(0 <= fh) {
		z = p
		A = 0
		at = aF
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aM:
	fk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fk {
		goto aN
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fl
	if fl != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fm
	if fh == fm {
		goto cI
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iZ = m.G17
	if ca != iZ {
		goto cJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fn {
		y = g
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fn + 1
	y = g
aO:
	fw = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = je
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	fx = 166
	jf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aN = Fn12578(m, b+96, jf+21, fy<<25>>31+int32(uint32(fy)>>2)&7)
	a = m.M
	if aN == 0 {
		bd = y
		be = fx
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fz {
		goto aP
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fA
	if fA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	jg = m.G6
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	as = Fn12434(m, jh, b+68, -2147483647, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	fB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fB {
		goto aQ
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fC
	if fC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aQ:
	fD = 0
	if as == fD {
		z = fD
		A = cb
		at = fx
		goto d
	}
	cc = 0
	Fn12435(m, as, cc, cc, cc)
	a = m.M
	cd = 166
	ce = b + 112
	fE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fE {
		bb = ce
		bc = cd
		goto Y
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fF
	if fF != 0 {
		bb = ce
		bc = cd
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bb = ce
	bc = cd
Y:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	bd = fG
	be = bc
	goto n
cI:
	fo = m.Env.PyThreadState_Get(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if jb == ar {
		goto cK
	}
	jc = m.Env.PyException_SetTraceback(m, h, ar)
	a = m.M
cK:
	ba = *(*int32)(unsafe.Add(a, uint32(fo)+88))
	*(*int32)(unsafe.Add(a, uint32(fo)+88)) = h
	if ba == 0 {
		goto Z
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fp {
		goto Z
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fq
	if fq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	if a9 == 0 {
		goto aa
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fr {
		goto aa
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fs
	if fs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	if ar == 0 {
		goto ab
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fv
	bb = b + 124
	bc = 168
	goto Y
cJ:
	i0 = m.G36
	if ca != i0 {
		goto cL
	}
	i1 = m.G36
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+44))
	i3 = m.T0[i2].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a8 = i3
aR:
	if a8 != 0 {
		y = a8
		goto aO
	}
	bd = 0
	be = 166
	goto n
cL:
	i4 = m.G35
	if ca == i4 {
		i5 = m.G35
		i6 = *(*int32)(unsafe.Add(a, uint32(i5)+44))
		i7 = m.T0[i6].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		a8 = i7
		goto aR
	}
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[111])))
	ja = m.Env.PyObject_Format(m, g, i9)
	a = m.M
	a8 = ja
	goto aR
bT:
	cf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fS {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fS + 1
cM:
	aP = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aP != 0 {
		goto cN
	}
	cg = 0
aS:
	au = cg
	av = cf
	ch = B
	goto bU
cN:
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		cg = aP
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fT + 1
	cg = aP
	goto aS
}
func Fn12669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, hq, b, hr, bt, bu, cp, bv, hs, ht, V, aR, hu, hv, hw, aS int32
	var cq, c, ak, hx, hy, aT, hz, hA, hB, cr, cs, hC, ct, hD, cu, hE int32
	var hF, v, cv, hG, hH, hI, hJ, cw, cx, cy, cz, cA, cB, hK, hL, hM int32
	var hN, cC, cD, cE, w, hO, bw, W, hP, cF, bx, cG, by, cH, hQ, J int32
	var i, j, cI, hR, bz, hS, aq, cJ, cK, hT, hU, hV, bA, K, hW, cL int32
	var hX, cM, hY, hZ, x, cN, cO, h0, cP, h1, cQ, h2, h3, ar, h4, cR int32
	var h5, cS, h6, h7, aU, h8, h9, as, at, cT, cU, bB, bC, cV, cW, L int32
	var aV, aW, X, cX, ia, cY, cZ, bD, c0, c1, bE, c2, c3, c4, c5, d int32
	var ib, c6, ic, c7, id, ie, Y, aX, aY, c8, c9, da, q, ig, ih, db int32
	var ii, ij, ik, aZ, bF, dc, dd, de, df, dg, au, dh, bG, bH, bI, il int32
	var im, di, dj, in, io, bJ, dk, dl, dm, dn, a0, a1, do, dp, ip, iq int32
	var N, dq, dr, al, ir, ds, is, dt, it, iu, r, du, dv, bK, iv, iw int32
	var av, dw, bL, dx, dy, dz, dA, dB, dC, dD, ix, dE, iy, dF, iz, iA int32
	var n, bM, dG, iB, dH, iC, dI, iD, iE, Z, iF, iG, aw, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, a2, iH, iI, ax, dS, dT, dU, dV, iJ, dW int32
	var iK, dX, iL, iM, y, dY, iN, iO, iP, iQ, dZ, d0, d1, d2, d3, d4 int32
	var iR, d5, iS, d6, iT, iU, o, bN, d7, iV, d8, iW, d9, iX, iY, aa int32
	var iZ, i0, ay, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, i1, i2, i3 int32
	var ek, az, el, em, en, eo, i4, ep, i5, eq, a3, er, es, et, eu, i6 int32
	var ev, i7, ew, i8, i9, ja, jb, ex, jc, ey, jd, ez, je, jf, O, a4 int32
	var eA, bO, jg, eB, aA, eC, jh, ji, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, jj, jk, jl, jm, jn, eN, ab, eO, eP, eQ, a5, eR, eS, bP int32
	var aB, jo, k, jp, ac, jq, z, jr, js, jt, aC, bQ, bR, eT, eU, bS int32
	var bT, eV, bU, ju, bV, eW, jv, eX, bW, eY, bX, bY, eZ, e0, bZ, e1 int32
	var jw, s, a6, jx, jy, jz, jA, a7, e2, ad, e3, e4, e5, jB, l, jC int32
	var ae, jD, A, jE, jF, jG, aD, b0, b1, e6, e7, b2, b3, e8, b4, jH int32
	var b5, e9, jI, fa, b6, fb, b7, b8, fc, fd, b9, fe, jJ, t, a8, jK int32
	var jL, ff, fg, fh, am, a9, ba, jM, jN, bb, fi, fj, fk, fl, fm, fn int32
	var bc, fo, jO, bd, aE, af, P, jP, fp, jQ, jR, jS, jT, jU, ca, fq int32
	var cb, fr, jV, fs, cc, ft, jW, jX, cd, fu, fv, G, fw, jY, fx, jZ int32
	var fy, j0, j1, B, fz, fA, H, j2, j3, be, fB, ce, fC, fD, fE, fF int32
	var fG, j4, fH, j5, fI, j6, j7, h, ag, fJ, j8, j9, an, cf, fK, fL int32
	var fM, fN, ka, kb, kc, fO, kd, fP, fQ, fR, fS, fT, u, fU, fV, ke int32
	var fW, kf, fX, kg, kh, fY, fZ, f0, f1, ki, f2, kj, f3, kk, kl, p int32
	var cg, ch, f4, km, f5, kn, f6, ko, kp, ao, kq, kr, bf, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, ks, kt, gi, bg, gj, gk, gl, gm int32
	var gn, gp, ku, ci, kv, kw, gq, bh, gr, gs, gt, gu, cj, gv, gw, ck int32
	var aF, aG, ah, ai, aj, aH, aI, gx, aJ, aK, bi, gy, gz, gA, gB, gC int32
	var gD, gE, I, cl, kx, gF, gG, cm, gH, aL, gI, cn, gJ, aM, gK, aN int32
	var gL, gM, gN, bj, gO, gP, gQ, gR, gS, gT, ap, bk, bl, ky, kz, bm int32
	var gU, gV, gW, gX, gY, gZ, bn, C, D, e, f, g, g0, bo, g1, g2 int32
	var g3, g4, g5, g6, Q, R, S, bp, g7, g8, T, aO, aP, bq, g9, ha int32
	var hb, hc, br, hd, he, hf, hg, U, hh, hi, hj, E, F, hk, hl, bs int32
	var hm, hn, aQ int32
	var kA, kB, kC, ho, hp int64
	var kD float64
	_, _, _, _, _ = hw, hB, jn, jN, kz
	co = 0
	hq = m.G0
	b = hq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	hr = m.G1
	kA = *(*int64)(unsafe.Add(a, uint32(hr)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kA
	if l3 == co {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto i
	}
	if bt == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 3675
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 122975
	hz = m.G10
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, aT+122397, b+16)
	a = m.M
i:
	cE = m.G1
	Fn12445(m, cE+3631, 753, cE+854)
	a = m.M
	aQ = 0
o:
	m.G0 = b + 112
	return aQ
e:
	if F == 0 {
		goto s
	}
	hk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hk {
		goto s
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hl
	if hl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bs == 0 {
		aQ = E
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		aQ = E
		goto o
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		aQ = E
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aQ = E
	goto o
f:
	hh = m.G5
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		E = hh
		F = U
		goto e
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = hi + 1
	E = hj
	F = U
	goto e
ae:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	U = hg
	goto f
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bq == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	if T == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if br == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	hf = m.G1
	Fn12445(m, hf+3631, aP, hf+854)
	a = m.M
	E = 0
	F = aO
	goto e
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g7 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g8
	if g8 != 0 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	T = Q
	aO = R
	aP = S
	goto k
af:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bw = hO
a8:
	W = *(*int32)(unsafe.Add(a, uint32(bw)))
	if W == 0 {
		goto a9
	}
	hP = m.G5
	if W != hP {
		goto ba
	}
a9:
	cF = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if cF != 0 {
		bw = cF
		goto a8
	}
	bx = 0
	J = bx
	i = bx
	j = bx
bb:
	cI = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[97])))
	bz = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[113])))
	hS = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bz, hS)
	a = m.M
	if aq == 0 {
		goto bc
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	K = aq
be:
	hW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[114])))
	hX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if cM == 0 {
		goto bf
	}
	hY = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, K, cL)
	a = m.M
	x = hY
bg:
	if x == 0 {
		dl = K
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	h0 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[115])))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if cQ == 0 {
		goto bh
	}
	h2 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	ar = h2
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar == 0 {
		eN = x
		goto ai
	}
	h4 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[116])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if cS == 0 {
		goto bj
	}
	h6 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	aU = h6
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	if aU == 0 {
		dl = ar
		goto ag
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h9 = m.G43
	if h8 == h9 {
		goto bl
	}
	L = 0
	aV = b + 76
	aW = -2147483646
	X = x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	cX = 0
	ia = Fn12434(m, X, aV, aW, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ia
	if L == cX {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		goto bm
	}
	ib = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[116])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if c7 == 0 {
		goto bn
	}
	id = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	Y = id
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	aX = 770
	aY = 0
	if Y == aY {
		e = aY
		f = d
		g = aX
		goto a
	}
	c8 = m.Env.PyObject_Size(m, Y)
	a = m.M
	if c8 == -1 {
		e = aY
		f = d
		g = aX
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c9 {
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = da
	if da != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	q = m.Env.PyLong_FromSsize_t(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q == 0 {
		e = aY
		f = d
		g = aX
		goto a
	}
	ig = m.G5
	if q != ig {
		goto bp
	}
	ih = m.G5
	if d != ih {
		goto an
	}
	N = 1
g:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto ao
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if N == al {
		goto bq
	}
	ir = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[116])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dt == 0 {
		goto br
	}
	it = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	r = it
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	du = 771
	if r == 0 {
		C = d
		D = du
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dv + 1
bt:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	av = m.Env.PyObject_VectorcallMethod(m, iw, b+72, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto y
	}
	bL = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		dy = bL
		goto bu
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto y
	}
	dy = dx
bu:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if av == dA {
		e = bK
		f = d
		g = du
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto ap
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	ix = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[118])))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dF == dD {
		goto bv
	}
	iz = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	n = iz
bw:
	bM = 772
	if n == 0 {
		C = d
		D = bM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dG + 1
bx:
	iB = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[115])))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if dI == 0 {
		goto by
	}
	iD = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	Z = iD
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if Z == 0 {
		e = n
		f = d
		g = bM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	aw = m.Env.PyObject_VectorcallMethod(m, iG, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if aw == 0 {
		C = d
		D = bM
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dP {
		goto at
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dQ
	if dQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
bA:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, iI, b+72, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if ax != 0 {
		goto bB
	}
	e = a2
	f = d
	g = 773
a:
	g0 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = J
	if bo == 0 {
		goto z
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g1 {
		goto z
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g2
	if g2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g3 {
		goto A
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g4
	if g4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if j == 0 {
		Q = e
		R = f
		S = g
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		Q = e
		R = f
		S = g
		goto l
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		Q = e
		R = f
		S = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	Q = e
	R = f
	S = g
	goto l
bC:
	hC = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[116])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cu == 0 {
		goto bD
	}
	hE = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	v = hE
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto bF
	}
	cv = 0
	T = cv
	aO = cv
	aP = 754
	goto k
bG:
	if V == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cs
	if cs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
B:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[121])))
	if hy != 0 {
		goto bC
	}
	goto af
ac:
	if l2 != 1 {
		goto a7
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cq {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cq + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	c = aS
	goto B
ad:
	bv = 0
	hs = m.G1
	ht = Fn12564(m, l3, l1+l2<<2, b+72, bv, b+68, l2, bt, hs+3675, bv)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ht < bv {
		goto bG
	}
	if l2 != 0 {
		c = V
		goto B
	}
	if V != 0 {
		c = V
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 3675
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 122975
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aR+122397, b+48)
	a = m.M
	goto i
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	goto ad
bD:
	hF = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	v = hF
	goto bE
bF:
	hG = m.G31
	if v == hG {
		goto av
	}
	hH = m.G30
	if v == hH {
		goto av
	}
	hI = m.G5
	if v != hI {
		goto bJ
	}
av:
	hJ = m.G31
	cy = base.B2i32(v == hJ)
bK:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto aw
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	if cy != 0 {
		goto af
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[122])))
	hM = m.G23
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	cC = 0
	Fn12435(m, hN, hL, cC, cC)
	a = m.M
	cD = cB
bL:
	Q = 0
	R = cD
	S = 754
	goto l
bJ:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cx < cw {
		cD = cw
		goto bL
	}
	cy = cx
	goto bK
ba:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cG + 1
bM:
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cH + 1
bN:
	hQ = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	J = W
	i = by
	j = hQ
	goto bb
d:
	e = 0
	f = C
	g = D
	goto a
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 == 0 {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eR {
		goto C
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eS
	if eS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	aB = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if aB == bP {
		k = bP
		goto bO
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	k = jo
bO:
	jp = m.G80
	ac = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = m.G79
	if k == ac {
		ad = aB
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(jq)))
	if k == z {
		ad = aB
		goto D
	}
	jr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+84))
	if -1 < js {
		goto ax
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if jt&64 == 0 {
		goto ax
	}
	if ac == 0 {
		goto bP
	}
	aC = 1
	if k == ac {
		s = aC
		goto b
	}
	if k == z {
		s = aC
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bQ != 0 {
		goto bQ
	}
	bR = k
bR:
	if bR == 0 {
		goto bS
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if eT != ac {
		bR = eT
		goto bR
	}
	s = aC
b:
	a6 = s
E:
	a7 = aB
	e2 = a6
bT:
	if e2 == 0 {
		goto bU
	}
	ad = a7
D:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = e3
	if ad == e3 {
		goto p
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e4 {
		goto p
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e5
	if e5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	gq = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = J
	if bh == 0 {
		goto F
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gr {
		goto F
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gs
	if gs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gt {
		goto G
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gu
	if gu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cj = 0
	if j == cj {
		U = cj
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gv {
		U = cj
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gw
	ck = 0
	if gw == ck {
		hg = ck
		goto ae
	}
	U = ck
	goto f
q:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	if ab == eO {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ab = eN
	goto q
ay:
	eN = 0
	goto ai
bc:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bV
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, cK, hU)
	a = m.M
	if hV == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	bA = Fn12448(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA == 0 {
		goto ay
	}
	K = bA
	goto be
bf:
	hZ = m.Env.PyObject_GetAttr(m, K, cL)
	a = m.M
	x = hZ
	goto bg
bW:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	N = base.B2i32(ip-iq == 0)
	goto g
az:
	do = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < do {
		ab = a1
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dp
	if dp != 0 {
		ab = a1
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ab = a1
	goto q
bm:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dn == dm {
		goto m
	}
	a0 = dn
	a1 = dm
	goto az
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a0 = dl
	a1 = x
	goto az
bh:
	h3 = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	ar = h3
	goto bi
bj:
	h7 = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	aU = h7
	goto bk
bl:
	as = *(*int32)(unsafe.Add(a, uint32(x)+8))
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cT + 1
bX:
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cU + 1
bY:
	bB = 3
	bC = b + 72
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		L = at
		aV = bC
		aW = bB
		X = as
		goto w
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		L = at
		aV = bC
		aW = bB
		X = as
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	L = at
	aV = bC
	aW = bB
	X = as
	goto w
bn:
	ie = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	Y = ie
	goto bo
aA:
	dk = 0
	if bJ < dk {
		e = dk
		f = d
		g = aX
		goto a
	}
	N = bJ
	goto g
an:
	in = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	io = Fn12562(m, in)
	a = m.M
	bJ = io
	goto aA
bp:
	if d == q {
		N = 1
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = m.G35
	if db == ii {
		ij = Fn12585(m, d, q)
		a = m.M
		bJ = ij
		goto aA
	}
	ik = m.G36
	if db != ik {
		goto an
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aZ != bF {
		goto bZ
	}
	au = int32(uint32(aZ) >> 3)
b0:
	if au == 0 {
		N = 1
		goto g
	}
	if au == 1 {
		goto bW
	}
	dh = au<<2 + 8
	bG = au
	bH = d + dh
	bI = q + dh
b1:
	il = *(*int32)(unsafe.Add(a, uint32(bH)))
	im = *(*int32)(unsafe.Add(a, uint32(bI)))
	di = il - im
	if uint32(bG) < 2 {
		goto b2
	}
	dj = -4
	if di == 0 {
		bG = bG + -1
		bH = bH + dj
		bI = bI + dj
		goto b1
	}
b2:
	N = base.B2i32(di == 0)
	goto g
bZ:
	dc = 3
	dd = aZ & dc
	if dd != bF&dc {
		N = 0
		goto g
	}
	de = 0
	df = 3
	dg = int32(uint32(aZ) >> (uint(df) % 32))
	if base.B2i32(dg-int32(uint32(bF)>>(uint(df)%32)) != de)&base.B2i32(dd != 1) != 0 {
		N = de
		goto g
	}
	au = dg
	goto b0
bq:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[123])))
	ex = Fn12664(m, d, jb)
	a = m.M
	if 0 <= ex {
		goto b3
	}
	e = al
	f = d
	g = 778
	goto a
br:
	iu = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	r = iu
	goto bs
bv:
	iA = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	n = iA
	goto bw
by:
	iE = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	Z = iE
	goto bz
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	iJ = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[124])))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dX == 0 {
		goto b4
	}
	iL = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	y = iL
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	dY = 774
	if y == 0 {
		e = a2
		f = d
		g = dY
		goto a
	}
	iN = m.G31
	if y == iN {
		goto aC
	}
	iO = m.G30
	if y == iO {
		goto aC
	}
	iP = m.G5
	if y != iP {
		goto b6
	}
aC:
	iQ = m.G31
	d1 = base.B2i32(y == iQ)
b7:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d2 {
		goto aD
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d3
	if d3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	if d1 == d4 {
		goto aE
	}
	iR = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[118])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if d6 == 0 {
		goto b8
	}
	iT = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	o = iT
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bN = 775
	if o == 0 {
		C = d
		D = bN
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d7 + 1
ca:
	iV = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[115])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if d9 == 0 {
		goto cb
	}
	iX = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	aa = iX
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	if aa == 0 {
		e = o
		f = d
		g = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	ay = m.Env.PyObject_VectorcallMethod(m, i0, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto aF
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aH
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aH:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	if ay == eg {
		C = d
		D = bN
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eh {
		goto aI
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ei
	if ei != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ej + 1
cd:
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i1
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ek = 0
	az = m.Env.PyObject_VectorcallMethod(m, i3, b+72, int32(-2147483646), ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if az != 0 {
		goto ce
	}
	e = ek
	f = d
	g = 776
	goto a
b4:
	iM = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	y = iM
	goto b5
b6:
	dZ = 0
	d0 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if d0 < dZ {
		e = dZ
		f = d
		g = dY
		goto a
	}
	d1 = d0
	goto b7
aE:
	i4 = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ep {
		goto cf
	}
	i5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i5))) = ep + 1
cf:
	eq = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = J
	if a3 == 0 {
		goto H
	}
	er = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto I
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eu
	if eu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	i6 = m.G5
	if j == 0 {
		E = i6
		F = d
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	i7 = m.G5
	if 1073741823 < ev {
		E = i7
		F = d
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	i8 = m.G5
	if ew != 0 {
		E = i8
		F = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i9 = m.G5
	E = i9
	F = d
	goto e
b8:
	iU = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	o = iU
	goto b9
cb:
	iY = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	aa = iY
	goto cc
ce:
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < en {
		goto aK
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eo
	if eo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aE
b3:
	if ex == 0 {
		goto cg
	}
	jc = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[116])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if ez == 0 {
		goto ch
	}
	je = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	O = je
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a4 = 779
	if O == 0 {
		e = al
		f = d
		g = a4
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eA)+56))
	if bO == 0 {
		goto aL
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if jg == 0 {
		goto aL
	}
	eB = m.G5
	aA = m.Env.PySlice_New(m, eB, d, eB)
	a = m.M
	if aA == 0 {
		e = al
		f = d
		g = a4
		goto a
	}
	eC = 0
	jh = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	ji = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, O, aA, eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eD {
		goto aM
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eE
	if eE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if ji < 0 {
		e = eC
		f = d
		g = a4
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto aN
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
cg:
	if i == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eH {
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eI
	if eI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eJ {
		goto K
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eK
	if eK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if j == 0 {
		U = d
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		U = d
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		U = d
		goto f
	}
	hg = d
	goto ae
aL:
	jj = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj
	jk = m.G1
	jl = m.G10
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+49538, b)
	a = m.M
	e = al
	f = d
	g = a4
	goto a
ch:
	jf = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	O = jf
	goto ci
aO:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if aI == bi {
		goto L
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gy {
		goto L
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gz
	if gz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if aJ == 0 {
		goto M
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gA {
		goto M
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gB
	if gB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	if aH == 0 {
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	I = *(*int32)(unsafe.Add(a, uint32(gE)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(gE))) = cl
	if I == cl {
		goto cj
	}
	kx = m.G5
	if I != kx {
		goto ck
	}
cj:
	if I == 0 {
		goto O
	}
	gF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gF {
		goto O
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gG
	if gG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	gJ = 0
	aM = gJ
	gK = cl
	aN = gJ
cl:
	Fn12582(m, aK, b+96, b+92, b+88)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gL {
		goto aP
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gM
	if gM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	gN = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	if bj == 0 {
		goto P
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gO {
		goto P
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gP
	if gP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
P:
	if aN == 0 {
		goto Q
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gQ {
		goto Q
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gR
	if gR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	if aM == 0 {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gS {
		goto R
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gT
	if gT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl == 0 {
		goto aQ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if ky == ap {
		goto aQ
	}
	kz = m.Env.PyException_SetTraceback(m, bl, ap)
	a = m.M
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bl
	if bm == 0 {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gU {
		goto S
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gV
	if gV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
S:
	if bk == 0 {
		goto T
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gW {
		goto T
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gX
	if gX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	if ap == 0 {
		goto U
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gY {
		goto U
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gZ
	if gZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	C = bn
	D = gx
	goto d
h:
	aH = ah
	aI = ai
	gx = aj
	aJ = 0
	goto aO
n:
	ah = 0
	ai = aF
	aj = aG
	goto h
bU:
	if a7 != 0 {
		goto cm
	}
	l = 0
cn:
	jC = m.G74
	ae = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = m.G75
	if l == ae {
		goto V
	}
	A = *(*int32)(unsafe.Add(a, uint32(jD)))
	if l == A {
		goto V
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if -1 < jF {
		goto aR
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if jG&64 == 0 {
		goto aR
	}
	if ae == 0 {
		goto co
	}
	aD = 1
	if l == ae {
		t = aD
		goto c
	}
	if l == A {
		t = aD
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if b0 != 0 {
		goto cp
	}
	b1 = l
cq:
	if b1 == 0 {
		goto cr
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if e6 != ae {
		b1 = e6
		goto cq
	}
	t = aD
c:
	a8 = t
W:
	ff = a8
cs:
	if ff == 0 {
		goto ct
	}
V:
	fg = m.G1
	Fn12445(m, fg+3631, 757, fg+854)
	a = m.M
	Fn12582(m, w, b+108, b+104, b+100)
	a = m.M
	fh = m.Env.PyThreadState_Get(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto aS
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if jM == am {
		goto aS
	}
	jN = m.Env.PyException_SetTraceback(m, ba, am)
	a = m.M
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(fh)+88))
	*(*int32)(unsafe.Add(a, uint32(fh)+88)) = ba
	if bb == 0 {
		goto X
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fi {
		goto X
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj
	if fj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
X:
	if a9 == 0 {
		goto Y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fk {
		goto Y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fl
	if fl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	if am == 0 {
		goto Z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	C = bc
	D = 761
	goto d
ax:
	jx = m.Env.PyErr_GivenExceptionMatches(m, k, ac)
	a = m.M
	if jx == 0 {
		goto cu
	}
	jy = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ad = jy
	goto D
bP:
	eX = 1
	if k == z {
		s = eX
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bW == 0 {
		goto cv
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if 1 <= eY {
		goto cw
	}
	a6 = 0
	goto E
bS:
	ju = m.G14
	if ac == ju {
		s = aC
		goto b
	}
	bV = k
cx:
	if bV == 0 {
		goto cy
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if eW != z {
		bV = eW
		goto cx
	}
	s = aC
	goto b
bQ:
	eU = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if !(1 <= eU) {
		a6 = 0
		goto E
	}
	bS = bQ + 16
	bT = eU + -1
cz:
	eV = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = base.B2i32(eV == ac) | base.B2i32(eV == z)
	if bU != 0 {
		s = bU
		goto b
	}
	if bT != 0 {
		bS = bS + 4
		bT = bT + -1
		goto cz
	}
	s = bU
	goto b
cy:
	jv = m.G14
	a6 = base.B2i32(z == jv)
	goto E
cv:
	bZ = k
cA:
	if bZ == 0 {
		goto cB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if e1 != z {
		bZ = e1
		goto cA
	}
	s = eX
	goto b
cw:
	bX = bW + 16
	bY = eY + -1
cC:
	eZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	e0 = base.B2i32(eZ == z)
	if eZ == z {
		s = e0
		goto b
	}
	if bY != 0 {
		bX = bX + 4
		bY = bY + -1
		goto cC
	}
	s = e0
	goto b
cB:
	jw = m.G14
	s = base.B2i32(z == jw)
	goto b
cu:
	jz = m.Env.PyErr_GivenExceptionMatches(m, k, z)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(w)+88))
	a7 = jA
	e2 = jz
	goto bT
cm:
	jB = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	l = jB
	goto cn
ct:
	fo = *(*int32)(unsafe.Add(a, uint32(w)+88))
	jO = m.G70
	bd = 757
	aE = 0
	if fo == aE {
		C = aE
		D = bd
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	P = *(*int32)(unsafe.Add(a, uint32(jO)))
	if af == P {
		goto aa
	}
	jP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if fp&67108864 == 0 {
		goto cD
	}
	jQ = Fn12571(m, af, P)
	a = m.M
	cd = jQ
aT:
	fu = 0
	if cd == fu {
		e = fu
		f = aE
		g = bd
		goto a
	}
aa:
	fv = m.G1
	Fn12445(m, fv+3631, 757, fv+854)
	a = m.M
	Fn12582(m, w, b+100, b+104, b+108)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fw {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fw + 1
cE:
	jY = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[116])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fy == 0 {
		goto cF
	}
	j0 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	B = j0
cG:
	fz = 763
	if B == 0 {
		gd = fz
		goto aU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fA + 1
cH:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	be = m.Env.PyObject_VectorcallMethod(m, j3, b+72, int32(-2147483647), H)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fB {
		goto ab
	}
	ce = fB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		fD = ce
		goto cI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fC {
		goto ab
	}
	fD = fC
cI:
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if be == 0 {
		aF = H
		aG = fz
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aV:
	j4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[127])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fI == 0 {
		goto cJ
	}
	j6 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, c, fH)
	a = m.M
	h = j6
cK:
	ag = 764
	if h == 0 {
		aF = H
		aG = ag
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j8 = m.G36
	j9 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[128])))
	if fJ != j8 {
		goto cL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cf&1 == 0 {
		goto cM
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		u = an
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fK + 1
	u = an
j:
	fU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fU {
		goto aW
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fV
	if fV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	ke = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[127])))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kf)+76))
	if fX == 0 {
		goto cN
	}
	kg = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, c, fW, u)
	a = m.M
	fY = kg
cO:
	fZ = 0
	if fZ <= fY {
		goto cP
	}
	ah = fZ
	ai = u
	aj = ag
	goto h
aR:
	jK = m.Env.PyErr_GivenExceptionMatches(m, l, ae)
	a = m.M
	if jK != 0 {
		goto V
	}
	jL = m.Env.PyErr_GivenExceptionMatches(m, l, A)
	a = m.M
	ff = jL
	goto cs
co:
	fa = 1
	if l == A {
		t = fa
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if b6 == 0 {
		goto cQ
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if 1 <= fb {
		goto cR
	}
	a8 = 0
	goto W
cr:
	jH = m.G14
	if ae == jH {
		t = aD
		goto c
	}
	b5 = l
cS:
	if b5 == 0 {
		goto cT
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b5)+128))
	if e9 != A {
		b5 = e9
		goto cS
	}
	t = aD
	goto c
cp:
	e7 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if !(1 <= e7) {
		a8 = 0
		goto W
	}
	b2 = b0 + 16
	b3 = e7 + -1
cU:
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = base.B2i32(e8 == ae) | base.B2i32(e8 == A)
	if b4 != 0 {
		t = b4
		goto c
	}
	if b3 != 0 {
		b2 = b2 + 4
		b3 = b3 + -1
		goto cU
	}
	t = b4
	goto c
cT:
	jI = m.G14
	a8 = base.B2i32(A == jI)
	goto W
cQ:
	b9 = l
cV:
	if b9 == 0 {
		goto cW
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if fe != A {
		b9 = fe
		goto cV
	}
	t = fa
	goto c
cR:
	b7 = b6 + 16
	b8 = fb + -1
cX:
	fc = *(*int32)(unsafe.Add(a, uint32(b7)))
	fd = base.B2i32(fc == A)
	if fc == A {
		t = fd
		goto c
	}
	if b8 != 0 {
		b7 = b7 + 4
		b8 = b8 + -1
		goto cX
	}
	t = fd
	goto c
cW:
	jJ = m.G14
	t = base.B2i32(A == jJ)
	goto c
cD:
	jR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+84))
	if -1 < jS {
		goto r
	}
	if -1 < fp {
		goto r
	}
	jT = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if jT&1073741824 == 0 {
		goto r
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if jU&64 == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if ca == 0 {
		goto cY
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if fq < 1 {
		C = aE
		D = bd
		goto d
	}
	cb = ca + 16
	fr = fq
cZ:
	jV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jV == P {
		goto aa
	}
	fs = fr + -1
	if fs == 0 {
		C = aE
		D = bd
		goto d
	}
	cb = cb + 4
	fr = fs
	goto cZ
r:
	jX = m.Env.PyErr_GivenExceptionMatches(m, af, P)
	a = m.M
	cd = jX
	goto aT
cY:
	cc = af
c0:
	if cc == 0 {
		goto c1
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if ft != P {
		cc = ft
		goto c0
	}
	goto aa
c1:
	jW = m.G14
	cd = base.B2i32(P == jW)
	goto aT
cF:
	j1 = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	B = j1
	goto cG
c2:
	ge = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ge {
		goto aX
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gf
	if gf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aX:
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gg + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	gh = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	gi = 0
	bg = m.Env.PyObject_VectorcallMethod(m, kt, b+72, int32(-2147483645), gi)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto aY
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if bg != 0 {
		goto c4
	}
	aF = gi
	aG = 768
	goto n
aU:
	aF = 0
	aG = gd
	goto n
cJ:
	j7 = m.Env.PyObject_GetAttr(m, c, fH)
	a = m.M
	h = j7
	goto cK
c5:
	fR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fL != 0 {
		goto c6
	}
	fS = fR
c7:
	fT = m.Env.PyLong_FromLong(m, fS+1)
	a = m.M
	if fT == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fT
	goto j
cL:
	kd = m.G35
	if fJ != kd {
		goto c8
	}
	kD = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fP = m.Env.PyFloat_FromDouble(m, base.F64_add(kD, float64(1)))
	a = m.M
	if fP == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fP
	goto j
cM:
	fL = cf & 2
	fM = int32(uint32(cf) >> 3)
	if fM == 1 {
		goto c5
	}
	if fM != 2 {
		goto c9
	}
	kB = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	kC = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	ho = kB<<30 | kC
	if fL != 0 {
		goto da
	}
	hp = ho
db:
	fN = m.Env.PyLong_FromLongLong(m, hp+1)
	a = m.M
	if fN == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fN
	goto j
c9:
	ka = m.G36
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	fO = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, h, an)
	a = m.M
	if fO == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fO
	goto j
da:
	hp = 0 - ho
	goto db
c8:
	fQ = m.Env.PyNumber_InPlaceAdd(m, h, an)
	a = m.M
	if fQ == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fQ
	goto j
c6:
	fS = 0 - fR
	goto c7
cN:
	kh = m.Env.PyObject_SetAttr(m, c, fW, u)
	a = m.M
	fY = kh
	goto cO
cP:
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	ki = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[118])))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if f3 == 0 {
		goto dc
	}
	kk = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, c, f2)
	a = m.M
	p = kk
dd:
	cg = 767
	ch = 0
	if p == ch {
		aF = ch
		aG = cg
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f4 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f4 + 1
de:
	km = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[115])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f6 == 0 {
		goto df
	}
	ko = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, c, f5)
	a = m.M
	ao = ko
dg:
	if ao != 0 {
		goto dh
	}
	aH = p
	aI = ch
	gx = cg
	aJ = p
	goto aO
dc:
	kl = m.Env.PyObject_GetAttr(m, c, f2)
	a = m.M
	p = kl
	goto dd
df:
	kp = m.Env.PyObject_GetAttr(m, c, f5)
	a = m.M
	ao = kp
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	bf = m.Env.PyObject_VectorcallMethod(m, kr, b+72, int32(-2147483646), int32(0))
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto a0
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f8
	if f8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	f9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f9 {
		goto a1
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ga
	if ga != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gb {
		goto a2
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	if gc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	if bf != 0 {
		goto c2
	}
	gd = cg
	goto aU
c4:
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		goto a3
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm
	if gm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a3:
	gn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gn {
		goto a4
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gp
	if gp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a4:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn12417(m, ku)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	kv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12417(m, kv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	kw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn12417(m, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	goto p
ck:
	cm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gH {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gH + 1
di:
	aL = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aL != 0 {
		goto dj
	}
	cn = 0
a5:
	aM = cn
	gK = I
	aN = cm
	goto cl
dj:
	gI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gI {
		cn = aL
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gI + 1
	cn = aL
	goto a5
}
func Fn12808(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn12809(m)
	return a
}
func Fn13748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hR, b, aK, hS, cI, bK, bL, cJ, bM, cK, bN, cL, bO, cM, hT, hU int32
	var cN, hV, cO, hW, cP, aL, cQ, hX, cR, hY, cS, aM, cT, hZ, cU, h0 int32
	var cV, aN, cW, aO, cX, aP, h1, bP, h2, bQ, aQ, cY, cZ, aR, c0, bR int32
	var bS, bT, c1, bU, c2, h3, c3, h4, c4, c5, h5, c6, h6, c7, c8, h7 int32
	var c9, h8, h9, aS, da, ia, an, ib, db, dc, ic, id, ie, T, x, c int32
	var aT, dd, l, bV, de, ig, ih, ii, ij, df, dg, dh, di, ik, y, dj int32
	var il, im, dk, dl, dm, dn, do, in, io, bW, dp, ip, iq, dq, dr, ir int32
	var bX, is, ao, ds, dt, it, iu, iv, du, bY, z, iw, ix, aU, aV, dv int32
	var dw, dx, dy, dz, U, dA, ap, g, dB, dC, dD, dE, dF, bZ, b0, dG int32
	var iy, iz, dH, iA, b1, dI, dJ, b2, iB, iC, iD, iE, dK, dL, dM, dN int32
	var iF, iG, iH, b3, dO, dP, b4, aq, dQ, dR, k, dS, dT, iI, dU, b5 int32
	var dV, iJ, iK, dW, dX, aW, f, dY, iL, iM, dZ, d0, d1, b6, d2, iN int32
	var d3, d4, iO, iP, iQ, d5, d6, iR, aX, b7, d7, h, d8, iS, iT, d9 int32
	var b8, iU, iV, iW, iX, ar, ea, aY, b9, eb, ec, ed, ee, iY, ca, iZ int32
	var as, ef, eg, i0, i1, i2, eh, cb, O, i3, ei, i4, ej, i5, i6, n int32
	var ek, el, em, en, i7, i8, aZ, a0, eo, ep, eq, er, es, at, et, V int32
	var eu, W, ev, ew, ex, ey, ez, eA, cc, eB, eC, X, P, eD, p, i9 int32
	var cd, Q, ja, eE, ce, eF, cf, eG, jb, a1, i, j, eH, jc, cg, jd int32
	var au, eI, eJ, je, jf, jg, ch, A, jh, eK, ji, eL, jj, jk, o, eM int32
	var eN, jl, eO, jm, eP, jn, jo, R, jp, jq, a2, ci, eQ, eR, eS, eT int32
	var Y, av, eU, eV, aw, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, a3 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, a4, fh, fi, a5, fj int32
	var fk, a6, fl, fm, B, cj, fn, Z, fo, aa, fp, q, d, fq, jr, ck int32
	var js, ax, fr, fs, jt, ju, jv, ft, e, jw, jx, jy, jz, fu, jA, fv int32
	var cl, fw, fx, cm, fy, jB, fz, cn, fA, jC, ay, fB, co, cp, fC, jD int32
	var fD, cq, ab, jE, jF, jG, a7, cr, fE, cs, fF, jH, fG, ct, fH, jI int32
	var fI, az, cu, jJ, a8, fJ, fK, jK, jL, a9, fL, fM, fN, fO, fP, fQ int32
	var aA, fR, jM, fS, jN, cv, jO, aB, fT, fU, jP, jQ, jR, fV, r, jS int32
	var fW, jT, fX, jU, jV, s, cw, fY, fZ, jW, jX, cx, cy, f0, f1, f2 int32
	var f3, f4, ac, aC, f5, f6, ad, f7, f8, f9, ga, cz, gb, jY, jZ, j0 int32
	var gc, gd, ge, gf, gg, j1, j2, j3, j4, ba, gh, j5, cA, j6, aD, gi int32
	var gj, j7, j8, j9, gk, t, ka, gl, kb, gm, kc, kd, u, gn, gp, gq int32
	var ke, kf, cB, cC, gr, gs, gt, gu, gv, aE, ae, gw, bb, gx, gy, gz int32
	var gA, gB, gC, bc, gD, gE, gF, bd, gG, gH, gI, be, gJ, gK, gL, bf int32
	var gM, gN, gO, gP, gQ, gR, gS, bg, bh, bi, bj, gT, aF, aG, aH, aI int32
	var gU, bk, gV, gW, gX, gY, gZ, g0, cD, cE, cF, cG, g1, g2, g3, g4 int32
	var g5, g6, bl, bm, bn, bo, bp, bq, br, g7, g8, bs, bt, C, D, E int32
	var F, g9, G, H, I, J, K, L, bu, ha, hb, v, w, af, ag, ah int32
	var ai, bv, hc, hd, bw, he, hf, hg, hh, hi, hj, hk, aj, ak, al, am int32
	var hl, hm, hn, ho, N, S, hp, hq, bx, hr, hs, by, ht, hu, bz, hv int32
	var hw, bA, hx, hy, bB, hz, hA, bC, hB, hC, hD, bD, kg, kh, ki, bE int32
	var hE, hF, bF, hG, hH, bG, hI, hJ, bH, hK, hL, bI, hM, hN, bJ, hO int32
	var hP, hQ, aJ int32
	var cH, kj, kk, kl int64
	_, _, _, _, _, _, _, _ = ib, ie, iE, iH, iQ, jL, j0, ki
	hR = m.G0
	b = hR - 208
	m.G0 = b
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	aK = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hS
	kj = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kl
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK < 0 {
		goto q
	}
	if bK == 0 {
		goto ai
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 5800
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 30144
	ib = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bi
	}
	db = an + 6181
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	if l2 < 2 {
		goto bk
	}
	dc = 4
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, an+122397, b)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bF == 0 {
		goto r
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hG {
		goto r
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hH
	if hH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
r:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bG == 0 {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hI {
		goto s
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hJ
	if hJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
s:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bH == 0 {
		goto t
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hK {
		goto t
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hL
	if hL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bI == 0 {
		goto u
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hM {
		goto u
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hN
	if hN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ == 0 {
		goto v
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hO {
		goto v
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hP
	if hP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
v:
	hQ = m.G1
	Fn13657(m, hQ+5737, 173, hQ+1691)
	a = m.M
	aJ = 0
h:
	m.G0 = b + 208
	return aJ
q:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bE == 0 {
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hE {
		goto g
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hF
	if hF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD + 5800
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD + 30144
	kg = m.G10
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, bD+122397, b+96)
	a = m.M
	goto q
i:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bV
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
bm:
	ig = m.G31
	if x == ig {
		goto ao
	}
	ih = m.G30
	if x == ih {
		goto ao
	}
	ii = m.G5
	if x != ii {
		goto bn
	}
ao:
	ij = m.G31
	dh = base.B2i32(x == ij)
bo:
	if dh != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = di + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	ik = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	if y == 0 {
		goto br
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dj + 1
bs:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[136])))
	dk = m.Env.PyObject_VectorcallMethod(m, im, b+128, int32(-2147483646), y)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto ap
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if dk != 0 {
		N = dk
		S = c
		goto j
	}
br:
	bs = 0
	bt = 214
w:
	C = c
	D = bs
	E = bt
	F = 0
a:
	g9 = 0
	G = g9
	H = g9
	I = C
	J = D
	K = E
	L = F
k:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bu == 0 {
		v = G
		w = H
		af = I
		ag = J
		ah = K
		ai = L
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ha {
		v = G
		w = H
		af = I
		ag = J
		ah = K
		ai = L
		goto c
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hb
	if hb != 0 {
		v = G
		w = H
		af = I
		ag = J
		ah = K
		ai = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	v = G
	w = H
	af = I
	ag = J
	ah = K
	ai = L
c:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bv == 0 {
		goto x
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hc {
		goto x
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hd
	if hd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
x:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bw == 0 {
		goto y
	}
	he = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < he {
		goto y
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf
	if hf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	hg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hg {
		goto z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hh
	if hh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if v == 0 {
		goto A
	}
	hi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hi {
		goto A
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hj
	if hj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	hk = m.G1
	Fn13657(m, hk+5737, ah, hk+1691)
	a = m.M
	aj = 0
	ak = af
	al = ag
	am = ai
ar:
	if al == 0 {
		goto B
	}
	hl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hl {
		goto B
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hm
	if hm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if am == 0 {
		N = aj
		S = ak
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hn {
		N = aj
		S = ak
		goto j
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ho
	if ho != 0 {
		N = aj
		S = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	N = aj
	S = ak
j:
	hp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hp {
		goto as
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hq
	if hq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bx == 0 {
		goto C
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hr {
		goto C
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hs
	if hs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if by == 0 {
		goto D
	}
	ht = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ht {
		goto D
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hu
	if hu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
D:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bz == 0 {
		goto E
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hv {
		goto E
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hw
	if hw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
E:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bA == 0 {
		goto F
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hx {
		goto F
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hy
	if hy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
F:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bB == 0 {
		goto G
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hz {
		goto G
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hA
	if hA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
G:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bC == 0 {
		aJ = N
		goto h
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hB {
		aJ = N
		goto h
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hC
	if hC != 0 {
		aJ = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	aJ = N
	goto h
ai:
	bQ = 0
	switch l2 + -2 {
	case 0:
		bR = bQ
		bS = bQ
		goto at
	case 1:
		cZ = bQ
		goto au
	case 2:
		goto bt
	default:
		goto bh
	}
aj:
	hT = m.G1
	hU = Fn13703(m, l3, l1+l2<<2, b+128, b+160, l2, bK, hT+5800)
	a = m.M
	if hU < 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cN != 0 {
		aL = cN
		goto bu
	}
	hV = m.G31
	cO = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < cO {
		goto bv
	}
	hW = m.G31
	*(*int32)(unsafe.Add(a, uint32(hW))) = cO + 1
bv:
	cP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cP
	aL = cP
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cQ != 0 {
		aM = cQ
		goto bw
	}
	hX = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < cR {
		goto bx
	}
	hY = m.G5
	*(*int32)(unsafe.Add(a, uint32(hY))) = cR + 1
bx:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	aM = cS
bw:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cT != 0 {
		aN = cT
		goto by
	}
	hZ = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < cU {
		goto bz
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = cU + 1
bz:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cV
	aN = cV
by:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cW != 0 {
		aP = cW
		goto bA
	}
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cX {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cX + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	aP = aO
bA:
	if 1 < uint32(l2) {
		T = aN
		x = aL
		c = aM
		aT = aP
		goto i
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if h1 == 0 {
		hD = l2
		goto an
	}
	bP = l2 + 1
	if bP == 2 {
		T = aN
		x = aL
		c = aM
		aT = aP
		goto i
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b+160+bP<<2)))
	if h2 == 0 {
		hD = bP
		goto an
	}
	T = aN
	x = aL
	c = aM
	aT = aP
	goto i
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cM {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cM + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	goto aj
al:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cL {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cL + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	goto ak
am:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cK + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	goto al
bg:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cJ + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	goto am
at:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c1 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c1 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c2 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c2 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	if bR != 0 {
		c5 = bR
		goto bI
	}
	h3 = m.G31
	c3 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < c3 {
		goto bJ
	}
	h4 = m.G31
	*(*int32)(unsafe.Add(a, uint32(h4))) = c3 + 1
bJ:
	c4 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = c4
bI:
	if bS != 0 {
		c8 = bS
		goto bK
	}
	h5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < c6 {
		goto bL
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = c6 + 1
bL:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	c8 = c7
bK:
	h7 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < c9 {
		goto bM
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = c9 + 1
bM:
	h9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h9
	aS = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < da {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = da + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	ia = m.G5
	T = ia
	x = c5
	c = c8
	aT = aS
	goto i
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c0 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	bR = aR
	bS = cZ
	goto at
bt:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cY {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cY + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	cZ = aQ
	goto au
bi:
	db = an + 7131
	goto bj
bk:
	dc = 2
	goto bl
bn:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if df <= dg {
		dh = dg
		goto bo
	}
	bs = df
	bt = 213
	goto w
bp:
	in = m.G5
	if T != in {
		goto bQ
	}
	io = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[137])))
	dp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dp {
		f = bW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dp + 1
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[137])))
	f = iq
av:
	dY = m.G5
	if c == dY {
		X = dY
		P = 0
		goto aw
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iM = m.G36
	if iL != iM {
		goto bR
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ <= 1073741823 {
		goto bS
	}
	h = c
H:
	d8 = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[138])))
	d9 = Fn13749(m, h, iT)
	a = m.M
	if d8 <= d9 {
		goto bT
	}
	C = h
	D = f
	E = 221
	F = d8
	goto a
ax:
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		G = bl
		H = bm
		I = bo
		J = bp
		K = bq
		L = br
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		G = bl
		H = bm
		I = bo
		J = bp
		K = bq
		L = br
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	G = bl
	H = bm
	I = bo
	J = bp
	K = bq
	L = br
	goto k
ay:
	g6 = 0
	bl = g6
	bm = g6
	bn = g1
	bo = g2
	bp = g3
	bq = g4
	br = g5
	goto ax
I:
	g1 = g
	g2 = c
	g3 = cF
	g4 = cG
	g5 = 0
	goto ay
J:
	C = h
	D = f
	E = cD
	F = cE
	goto a
aw:
	eD = b + 132
l:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	cd = i9
bU:
	Q = *(*int32)(unsafe.Add(a, uint32(cd)))
	if Q == 0 {
		goto bV
	}
	ja = m.G5
	if Q != ja {
		goto bW
	}
bV:
	eE = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if eE != 0 {
		cd = eE
		goto bU
	}
	ce = 0
	a1 = ce
	i = ce
	j = ce
bX:
	eH = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[139])))
	cg = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[140])))
	jd = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jc, cg, jd)
	a = m.M
	if au == 0 {
		goto bY
	}
	eI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eI {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eI + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = au
	A = au
b0:
	jh = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[141])))
	ji = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if eL == 0 {
		goto b1
	}
	jj = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, A, eK)
	a = m.M
	o = jj
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	if o == 0 {
		a4 = A
		goto az
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eM {
		goto aA
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eN
	if eN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	jl = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[142])))
	jm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eP == 0 {
		goto b3
	}
	jn = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, l, eO)
	a = m.M
	R = jn
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = R
	if R == 0 {
		goto b
	}
	jp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jq = m.G43
	if jp == jq {
		goto b5
	}
	Y = 0
	av = o
	eU = -2147483645
	eV = b + 128 | 4
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	aw = Fn13652(m, av, eV, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aw
	if Y == 0 {
		goto K
	}
	eW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eW {
		goto K
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eX
	if eX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	eY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eY {
		goto aB
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eZ
	if eZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto aC
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aC:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e2
	if aw == e2 {
		goto b7
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	e5 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = a1
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6
	if a3 == e6 {
		goto L
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e7 {
		goto L
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e8
	if e8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto M
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if j == 0 {
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < fe {
		aj = fd
		ak = X
		al = f
		am = P
		goto ar
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = fe + 1
	aj = ff
	ak = X
	al = f
	am = P
	goto ar
aE:
	if 1073741823 < b7 {
		h = aX
		goto H
	}
	d7 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		h = aX
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = aX
	goto H
bR:
	d6 = m.Env.PyNumber_Long(m, c)
	a = m.M
	if d6 != 0 {
		goto b8
	}
	bs = f
	bt = 220
	goto w
bS:
	d5 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	aX = c
	b7 = d5
	goto aE
b9:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto aF
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d1
	if d1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b6
	d2 = 218
	iN = Fn13711(m)
	a = m.M
	if iN == b6 {
		goto ca
	}
	C = c
	D = 0
	E = d2
	F = b6
	goto a
bQ:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dq
	dr = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[139])))
	bX = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[143])))
	is = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ir, bX, is)
	a = m.M
	if ao == dq {
		goto cb
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ao
	z = ao
cd:
	iw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ix = m.G43
	if iw == ix {
		goto ce
	}
	dz = -2147483647
	U = 0
	dA = b + 132
	ap = z
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	g = Fn13652(m, ap, dA, dz)
	a = m.M
	if U == 0 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dB {
		goto O
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	if dC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dE {
		goto aG
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dF
	if dF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if g != 0 {
		goto cg
	}
	bZ = dD
aH:
	b0 = 0
	v = bZ
	w = b0
	af = c
	ag = b0
	ah = 218
	ai = b0
	goto c
cg:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iy = m.G21
	if dG == iy {
		goto ch
	}
	iz = m.G20
	if dG != iz {
		goto ci
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dH != 1 {
		b2 = dH
		goto aI
	}
	iA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(iA)))
	dI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if dI <= 1073741823 {
		dP = dI
		b4 = b1
		goto aJ
	}
	aq = b1
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		aW = aq
		goto P
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dR
	if dR != 0 {
		aW = aq
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aW = aq
P:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	f = aW
	goto av
cb:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto aL
	}
	it = m.G11
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, dt, iu)
	a = m.M
	if iv != 0 {
		goto cj
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	bZ = du
	goto aH
aL:
	bY = Fn13659(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bY
	if bY != 0 {
		z = bY
		goto cd
	}
	bZ = 0
	goto aH
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
ce:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dv {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dv + 1
ck:
	dw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dw {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dw + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aV
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto aM
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dy
	if dy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	dz = 2
	U = aU
	dA = b + 128
	ap = aV
	goto cf
cm:
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dS {
		goto aN
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dT
	if dT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	iI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iI)+112))
	b5 = m.T0[dU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b5
	if b5 == 0 {
		goto b9
	}
	dV = 0
	iJ = m.T0[dU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	iK = Fn13710(m, iJ, 1)
	a = m.M
	if dV <= iK {
		goto cn
	}
	C = c
	D = 0
	E = 218
	F = dV
	goto a
aO:
	cF = 0
	cG = 218
	goto I
ci:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	if k != 0 {
		goto cm
	}
	goto aO
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = dP + 1
	aq = b4
	goto aK
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= dO {
		aq = b3
		goto aK
	}
	dP = dO
	b4 = b3
	goto aJ
aI:
	if b2 < 2 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	iB = m.G1
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+122481, b+48)
	a = m.M
	goto aO
ch:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dJ == 1 {
		goto co
	}
	b2 = dJ
	goto aI
cp:
	dK = 0
	dL = 218
	if b2 < dK {
		cF = dK
		cG = dL
		goto I
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dM
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + 30144
	iF = m.G25
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dN+59132, b+64)
	a = m.M
	cF = dM
	cG = dL
	goto I
cn:
	dW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dW {
		goto aP
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dX
	if dX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	aW = b5
	goto P
ca:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4 + 30144
	iO = m.G25
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, d4+59132, b+80)
	a = m.M
	bs = d3
	bt = d2
	goto w
b8:
	iR = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = d6
	b7 = iR
	goto aE
bT:
	if d9 == 0 {
		goto cq
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iV
	iW = m.G25
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	ar = Fn13652(m, iX, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b8
	if ar != 0 {
		goto cr
	}
	ea = 0
	v = b8
	w = ea
	af = h
	ag = f
	ah = 222
	ai = ea
	goto c
cq:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ed
	ee = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[139])))
	ca = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[145])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, iY, ca, iZ)
	a = m.M
	if as == ed {
		goto cs
	}
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ef + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = as
	O = as
cu:
	i3 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[146])))
	i4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if ej == 0 {
		goto cv
	}
	i5 = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, O, ei)
	a = m.M
	n = i5
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	ek = 223
	if n != 0 {
		goto cx
	}
	el = ek
cy:
	C = h
	D = f
	E = el
	F = 0
	goto a
cr:
	aY = 0
	Fn13719(m, ar, aY)
	a = m.M
	b9 = 222
	eb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eb {
		cD = b9
		cE = aY
		goto J
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ec
	if ec != 0 {
		cD = b9
		cE = aY
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	C = h
	D = f
	E = b9
	F = aY
	goto a
cx:
	em = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < em {
		goto aQ
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = en
	if en != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i8 = m.G43
	if i7 == i8 {
		goto cz
	}
	es = -2147483648
	at = n
	et = b + 132
	V = 0
cA:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	W = Fn13652(m, at, et, es)
	a = m.M
	if V == eu {
		goto Q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto Q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ey {
		goto aR
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ez
	if ez != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eA
	if W == eA {
		cD = ek
		cE = ex
		goto J
	}
	cc = Fn13750(m, W, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	if cc != 0 {
		goto cB
	}
	g1 = W
	g2 = h
	g3 = f
	g4 = 223
	g5 = 0
	goto ay
cs:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto aS
	}
	i0 = m.G11
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, eg, i1)
	a = m.M
	if i2 != 0 {
		goto cC
	}
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	C = h
	D = f
	E = 223
	F = eh
	goto a
aS:
	cb = Fn13659(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cb
	if cb != 0 {
		O = cb
		goto cu
	}
	el = 223
	goto cy
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cv:
	i6 = m.Env.PyObject_GetAttr(m, O, ei)
	a = m.M
	n = i6
	goto cw
cz:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eo {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eo + 1
cD:
	ep = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ep {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ep + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eq {
		goto aT
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = er
	if er != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	es = 1
	at = a0
	et = b + 128
	V = aZ
	goto cA
cB:
	eB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eB {
		goto aU
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eC
	if eC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	X = h
	P = cc
	goto aw
m:
	gU = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = a1
	if bk == 0 {
		goto R
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gV {
		goto R
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gW
	if gW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
R:
	if i == 0 {
		goto S
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		goto S
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if j == 0 {
		goto T
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gZ {
		goto T
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	if g0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if aH == 0 {
		G = aF
		H = aG
		I = X
		J = f
		K = aI
		L = P
		goto k
	}
	bl = aF
	bm = aG
	bn = aH
	bo = X
	bp = f
	bq = aI
	br = P
	goto ax
n:
	gT = 0
	aF = bi
	aG = gT
	aH = gT
	aI = bj
	goto m
aV:
	bi = 0
	bj = 227
	goto n
o:
	aF = bg
	aG = 0
	aH = aA
	aI = bh
	goto m
aW:
	bg = 0
	bh = 228
	goto o
cF:
	bg = 0
	bh = 230
	goto o
bW:
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eF {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF + 1
cG:
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eG {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eG + 1
cH:
	jb = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	a1 = Q
	i = cf
	j = jb
	goto bX
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if a5 == 0 {
		goto U
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fj {
		goto U
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fk
	if fk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if a6 == 0 {
		goto V
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	B = *(*int32)(unsafe.Add(a, uint32(p)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	if B != 0 {
		goto cI
	}
	fn = 0
	q = fn
	d = fn
W:
	fq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[139])))
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[147])))
	js = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jr, ck, js)
	a = m.M
	if ax == 0 {
		goto cJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fr {
		e = ax
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fr + 1
	e = ax
aX:
	if d == e {
		a8 = 1
		goto p
	}
	jw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+84))
	if -1 < jx {
		goto X
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if jy&64 == 0 {
		goto X
	}
	jz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(jz)+84))
	if -1 < fu {
		goto aY
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jA&64 == 0 {
		goto aY
	}
	fv = 1
	if d == e {
		ay = fv
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cl == 0 {
		goto cK
	}
	fw = 0
	fx = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if fx < 1 {
		ay = fw
		goto d
	}
	cm = cl + 16
	fy = fx
cL:
	jB = *(*int32)(unsafe.Add(a, uint32(cm)))
	if jB == e {
		goto cM
	}
	fz = fy + -1
	if fz == 0 {
		ay = fw
		goto d
	}
	cm = cm + 4
	fy = fz
	goto cL
bY:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cN
	}
	je = m.G11
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eJ, jf)
	a = m.M
	if jg == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	ch = Fn13659(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ch
	if ch == 0 {
		goto b
	}
	A = ch
	goto b0
b1:
	jk = m.Env.PyObject_GetAttr(m, A, eK)
	a = m.M
	o = jk
	goto b2
az:
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto b
b3:
	jo = m.Env.PyObject_GetAttr(m, l, eO)
	a = m.M
	R = jo
	goto b4
b5:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eQ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eQ + 1
cO:
	eR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eR {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eR + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a2
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto aZ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	if eT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aZ:
	Y = ci
	av = a2
	eU = 4
	eV = b + 128
	goto b6
b7:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fg == 0 {
		goto b
	}
	a4 = fg
	goto az
cI:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Z
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fo + 1
cQ:
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aa
	if aa == 0 {
		q = 0
		d = Z
		goto W
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		q = aa
		d = Z
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fp + 1
	q = aa
	d = Z
	goto W
cJ:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto cR
	}
	jt = m.G11
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, fs, ju)
	a = m.M
	if jv == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	ft = Fn13659(m, ck)
	a = m.M
	if ft == 0 {
		goto aV
	}
	e = ft
	goto aX
p:
	fJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fJ {
		goto a0
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fK
	if fK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	if B == 0 {
		goto a1
	}
	jK = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if jK == q {
		goto a1
	}
	jL = m.Env.PyException_SetTraceback(m, B, q)
	a = m.M
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = B
	if a9 == 0 {
		goto Y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	if d == 0 {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if q == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	if a8 != 0 {
		goto cS
	}
	bg = 0
	bh = 226
	goto o
X:
	jJ = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	a8 = jJ
	goto p
aY:
	if fu&67108864 == 0 {
		goto X
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= co {
		goto cT
	}
	cu = 0
a2:
	a8 = cu
	goto p
a3:
	a8 = fB
	goto p
d:
	fB = ay
	goto a3
cK:
	cn = d
cU:
	if cn == 0 {
		goto cV
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if fA != e {
		cn = fA
		goto cU
	}
	ay = fv
	goto d
cM:
	fB = 1
	goto a3
cV:
	jC = m.G14
	ay = base.B2i32(e == jC)
	goto d
cT:
	cp = e + 16
	fC = co
cW:
	jD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if d == jD {
		goto cX
	}
	fD = fC + -1
	if fD != 0 {
		cp = cp + 4
		fC = fD
		goto cW
	}
	cq = 0
cY:
	ab = *(*int32)(unsafe.Add(a, uint32(e+16+cq<<2)))
	jE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if -1 < jF {
		goto e
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if jG&64 == 0 {
		goto e
	}
	a7 = 1
	if d == ab {
		az = a7
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cr == 0 {
		goto cZ
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if fE < 1 {
		goto e
	}
	cs = cr + 16
	fF = fE
c0:
	jH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if jH == ab {
		az = a7
		goto f
	}
	fG = fF + -1
	if fG == 0 {
		goto e
	}
	cs = cs + 4
	fF = fG
	goto c0
cX:
	cu = 1
	goto a2
f:
	cu = az
	goto a2
c1:
	az = 0
	goto f
e:
	fI = cq + 1
	if fI != co {
		cq = fI
		goto cY
	}
	goto c1
cZ:
	ct = d
c2:
	if ct == 0 {
		goto c3
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if fH != ab {
		ct = fH
		goto c2
	}
	az = a7
	goto f
c3:
	jI = m.G14
	if ab == jI {
		az = a7
		goto f
	}
	goto e
cS:
	fR = m.G1
	Fn13657(m, fR+5737, 226, fR+1691)
	a = m.M
	Fn13733(m, p, b+204, b+200, b+196)
	a = m.M
	jM = m.G5
	if X == jM {
		goto a4
	}
	fS = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[139])))
	cv = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[145])))
	jO = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cv, jO)
	a = m.M
	if aB == 0 {
		goto c4
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fT {
		r = aB
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fT + 1
	r = aB
a5:
	jS = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[146])))
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fX == 0 {
		goto c5
	}
	jU = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, r, fW)
	a = m.M
	s = jU
c6:
	cw = 228
	if s == 0 {
		bg = r
		bh = cw
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fY {
		goto a6
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fZ
	if fZ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a6:
	jW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jX = m.G43
	if jW == jX {
		goto c7
	}
	f4 = -2147483648
	ac = 0
	aC = s
	f5 = eD
c8:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = Fn13652(m, aC, f5, f4)
	a = m.M
	if ac == f6 {
		goto ab
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto ab
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	f9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	cz = 0
	if ad == cz {
		bi = cz
		bj = cw
		goto n
	}
	if P != 0 {
		goto c9
	}
	gb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gb + 85638
	jY = m.G27
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, gb+10998, b+32)
	a = m.M
	ge = cz
da:
	aF = ge
	aG = 0
	aH = ad
	aI = cw
	goto m
a4:
	gh = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[139])))
	cA = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[145])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cA, j6)
	a = m.M
	if aD == 0 {
		goto db
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gi {
		t = aD
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gi + 1
	t = aD
a8:
	ka = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[148])))
	kb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if gm == 0 {
		goto dc
	}
	kc = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, t, gl)
	a = m.M
	u = kc
dd:
	gn = 230
	if u != 0 {
		goto de
	}
	aF = 0
	aG = t
	aH = aA
	aI = gn
	goto m
c4:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto df
	}
	jP = m.G11
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fU, jQ)
	a = m.M
	if jR == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fV = Fn13659(m, cv)
	a = m.M
	if fV == 0 {
		goto aW
	}
	r = fV
	goto a5
c5:
	jV = m.Env.PyObject_GetAttr(m, r, fW)
	a = m.M
	s = jV
	goto c6
c7:
	cx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < f0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = f0 + 1
dg:
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < f1 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f1 + 1
dh:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto a9
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	if f3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a9:
	f4 = 1
	ac = cy
	aC = cx
	f5 = b + 128
	goto c8
di:
	gf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gf {
		goto ba
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gg
	if gg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	if gd == 0 {
		goto a4
	}
	j1 = m.Env.PyThreadState_Get(m)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn13715(m, j1, j2, j3, j4)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	bi = ba
	bj = 229
	goto n
c9:
	gc = 0
	gd = Fn13751(m, ad, P)
	a = m.M
	if gc <= gd {
		goto di
	}
	ge = gc
	goto da
bb:
	goto cF
db:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto dj
	}
	j7 = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, gj, j8)
	a = m.M
	if j9 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	gk = Fn13659(m, cA)
	a = m.M
	if gk == 0 {
		goto bb
	}
	t = gk
	goto a8
dc:
	kd = m.Env.PyObject_GetAttr(m, t, gl)
	a = m.M
	u = kd
	goto dd
de:
	gp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gp {
		goto bc
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gq
	if gq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bc:
	ke = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kf = m.G43
	if ke == kf {
		goto dk
	}
	gv = -2147483647
	aE = u
	ae = 0
	gw = eD
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	bb = Fn13652(m, aE, gw, gv)
	a = m.M
	if ae == 0 {
		goto ac
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto ac
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ac:
	gz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gz {
		goto bd
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gA
	if gA != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bd:
	if bb != 0 {
		goto dm
	}
	bi = 0
	bj = gn
	goto n
dk:
	cB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gr {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gr + 1
dn:
	gs = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gs {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gs + 1
do:
	gt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gt {
		goto be
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gu
	if gu != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
be:
	gv = 2
	aE = cB
	ae = cC
	gw = b + 128
	goto dl
dm:
	gB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gB {
		goto bf
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gC
	if gC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bf:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bc == 0 {
		goto ad
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gD {
		goto ad
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	if gE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gF
	bd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bd == gF {
		goto ae
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gG {
		goto ae
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gH
	if gH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ae:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gI
	be = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if be == gI {
		goto af
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gJ {
		goto af
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gK
	if gK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
af:
	gL = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = a1
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gM
	if bf == gM {
		goto ag
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gN {
		goto ag
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gO
	if gO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ag:
	if i == 0 {
		goto ah
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gP {
		goto ah
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gQ
	if gQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	if j == 0 {
		goto l
	}
	gR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gR {
		goto l
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gS
	if gS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto l
}
