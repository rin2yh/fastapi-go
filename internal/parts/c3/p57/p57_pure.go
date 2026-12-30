//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p56"
	"unsafe"
)

func Fn1084(m *base.Module) {
	a := m.M
	var c, b, d, e, f int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
a:
	e = m.G23
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn3484(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, dm, b, dn, aW, do, dp, dq, aX, aY, V, ao, aZ, a0, a1, a2 int32
	var a3, a4, ap, dr, ds, dt, du, aq, a5, ar, a6, dv, a7, as, dw, a8 int32
	var dx, a9, ba, bb, bc, bd, be, bf, at, f, B, bg, bh, au, dy, dz int32
	var w, W, n, dA, dB, bi, bj, dC, bk, bl, av, C, dD, dE, aw, X int32
	var ax, ay, Y, Z, az, aA, aa, aB, dF, dG, bm, bn, ab, dH, ac, bo int32
	var bp, dI, bq, br, aC, ad, bs, dJ, bt, bu, aD, aE, bv, bw, bx, by int32
	var bz, aF, aG, dK, dL, dM, bA, g, dN, bB, dO, bC, o, dP, bD, dQ int32
	var bE, dR, bF, dS, bG, dT, bH, dU, bI, bJ, dV, D, E, bK, bL, bM int32
	var bN, bO, dW, bP, dX, dY, dZ, d0, bQ, F, bR, bS, bT, bU, d1, d2 int32
	var bV, d3, d4, d5, d6, aH, d7, d8, d9, ea, aI, eb, ec, bW, ed, ee int32
	var ef, eg, eh, ei, ej, ae, ek, el, em, en, p, e, bX, eo, ep, eq int32
	var bY, bZ, aJ, er, es, et, eu, aK, ev, ew, ex, ey, aL, ez, eA, eB int32
	var eC, aM, eD, eE, eF, eG, G, aN, eH, eI, b0, eJ, q, b1, b2, b3 int32
	var x, eK, eL, eM, b4, b5, y, eN, eO, eP, b6, b7, b8, b9, af, eQ int32
	var eR, eS, ag, ca, cb, eT, eU, eV, ah, eW, eX, eY, eZ, cc, e0, e1 int32
	var e2, e3, e4, cd, e5, e6, e7, e8, e9, H, fa, fb, fc, fd, r, ce int32
	var fe, cf, ff, fg, fh, cg, ch, I, fi, fj, fk, fl, s, ci, fm, cj int32
	var fn, fo, fp, ck, cl, J, fq, fr, fs, ft, h, cm, fu, fv, aO, cn int32
	var co, fw, fx, fy, cp, cq, K, fz, fA, fB, fC, i, cr, fD, fE, aP int32
	var cs, ct, fF, fG, fH, cu, cv, L, fI, fJ, fK, fL, j, cw, fM, fN int32
	var aQ, cx, cy, fO, fP, fQ, cz, cA, N, fR, fS, fT, fU, k, cB, fV int32
	var fW, aR, cC, cD, fX, fY, fZ, cE, cF, O, f0, f1, f2, f3, t, cG int32
	var f4, cH, f5, f6, f7, cI, cJ, P, f8, f9, ga, gb, u, cK, gc, cL int32
	var gd, ge, gf, cM, cN, Q, gg, gh, gi, gj, v, cO, gk, cP, gl, gm int32
	var gn, cQ, cR, gp, gq, z, cS, gr, gs, cT, cU, cV, cW, gt, gu, R int32
	var S, cX, cY, cZ, c0, c1, A, c2, gv, gw, gx, c3, c4, ai, gy, gz int32
	var gA, c5, aj, ak, c6, c7, c8, gB, gC, gD, aS, aT, c9, da, db, dc int32
	var c, d, al, dd, de, T, U, am, df, dg, gE, dh, gF, gG, aU, di int32
	var an, gH, dj, dk, gI, gJ, gK, gL, gM, gN, dl, aV int32
	_, _, _, _, _, _, _, _, _, _ = dv, fe, fm, fu, fD, fM, fV, f4, gc, gk
	l = 0
	dm = m.G0
	b = dm - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	dn = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[0])))
	if aW == l {
		goto J
	}
	if aW == l0 {
		aV = l
		goto j
	}
	do = m.G1
	dp = m.G6
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+102355)
	a = m.M
	aV = -1
j:
	m.G0 = b + 272
	return aV
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX + 1
K:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[0]))) = l0
	V = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[1]))) = V
	ao = 0
	if V != 0 {
		goto L
	}
	c = ao
	d = 1
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al == 0 {
		T = c
		U = d
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		T = c
		U = d
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = de
	if de != 0 {
		T = c
		U = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = c
	U = d
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am == 0 {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
g:
	gE = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[0])))
	if dh == 0 {
		goto M
	}
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[1])))
	if T^1|base.B2i32(gG == 0) != 0 {
		an = dh
		goto N
	}
	aU = m.G1
	Fn3496(m, aU+45619, U, aU+2259)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	if di == 0 {
		goto c
	}
	an = di
N:
	gH = m.G1
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[0]))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dj {
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dk
	if dk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
c:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[0])))
	if gN != 0 {
		goto O
	}
	dl = -1
P:
	aV = dl
	goto j
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ + 1
Q:
	a0 = m.G1
	a1 = m.Env.PyImport_AddModuleRef(m, a0+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[2]))) = a1
	if a1 == 0 {
		c = ao
		d = 1
		goto a
	}
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3]))) = a3
	if a3 == 0 {
		c = ao
		d = 1
		goto a
	}
	a4 = 0
	ap = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	dt = m.Env.PyObject_SetAttrString(m, dr, ap+84169, ds)
	a = m.M
	if !(a4 <= dt) {
		c = a4
		d = 1
		goto a
	}
	du = m.G7
	aq = *(*int32)(unsafe.Add(a, uint32(du)))
	if aq&-65536 == 51314688 {
		goto R
	}
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aq) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aq)>>(uint(a5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar + 45624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 46433
	a6 = b + 64
	dv = m.Env.PyOS_snprintf(m, a6, int32(200), ar+68343, b+a5)
	a = m.M
	a7 = 1
	as = 0
	dw = m.Env.PyErr_WarnEx(m, as, a6, a7)
	a = m.M
	if dw < as {
		c = as
		d = a7
		goto a
	}
R:
	a8 = 0
	dx = m.G1
	a9 = m.Env.PyTuple_New(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[4]))) = a9
	if a9 == 0 {
		c = a8
		d = 1
		goto a
	}
	ba = 0
	bb = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, bb+104833, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5]))) = bc
	if bc == 0 {
		c = ba
		d = 1
		goto a
	}
	bd = 0
	be = m.G1
	bf = m.Env.PyUnicode_FromStringAndSize(m, be+104833, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6]))) = bf
	if bf == 0 {
		c = bd
		d = 1
		goto a
	}
	at = 0
	f = m.Env.PyBytes_FromStringAndSize(m, at, int32(2384))
	a = m.M
	if f == at {
		c = at
		d = 1
		goto a
	}
	B = f + 16
	bg = 0
	bh = bg
	au = bg
S:
	dy = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+330176+au))))
	w = bh
	W = dz | 65280
	n = au + 1
T:
	if W&1 == 0 {
		goto U
	}
	dA = m.G1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+330176+n))))
	*(*uint8)(unsafe.Add(a, uint32(B+w))) = uint8(dB)
	bi = 1
	Y = w + bi
	Z = n + bi
V:
	if 2384 <= uint32(Y) {
		goto W
	}
	if W&512 == 0 {
		bh = Y
		au = Z
		goto S
	}
	w = Y
	W = int32(uint32(W) >> 1)
	n = Z
	goto T
W:
	if Z != 1912 {
		goto X
	}
	az = 0
	aA = az
	aa = az
	aB = az
Y:
	dF = m.G1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+329648+aa))))
	bm = dG & 63
	bn = 0
	ab = m.Env.PyUnicode_DecodeUTF8(m, B+aA, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	if ab == bn {
		ac = ab
		goto k
	}
	if uint32(aB) < 17 {
		ac = ab
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ac = dH
k:
	if ac != 0 {
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	c = 0
	d = 1
	goto a
U:
	bj = n + 2
	dC = m.G1
	bk = dC + 330176 + n
	bl = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	av = bl & 255
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if bl <= -1 {
		goto aa
	}
	aw = bj
	X = C
	ax = av
m:
	ay = X + 3
	if ay == 0 {
		goto ab
	}
	base.MemoryCopy(m, B+w, B+(w-(ax+X))+-3, ay)
ab:
	Y = ay + w
	Z = aw
	goto V
aa:
	if !(base.I32_extend8_s(C) < 0) {
		aw = bj
		X = C & 31
		ax = C<<2&384 + av
		goto m
	}
	dD = m.G1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+330176+n+2))))
	aw = n + 3
	X = dE
	ax = C<<7&16256 + av
	goto m
n:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = db
	d = dc
	goto a
X:
	gB = m.G1
	gC = m.G6
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+67512)
	a = m.M
	aS = 1
	aT = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		c = aT
		d = aS
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		c = aT
		d = aS
		goto a
	}
	db = aT
	dc = aS
	goto n
ac:
	aC = bq
	ad = -108
ad:
	bs = m.G1
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(bs+330064+ad+108))))
	bt = dJ & 511
	bu = m.Env.PyBytes_FromStringAndSize(m, B+aC, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs+905892+ad+684))) = bu
	if bu != 0 {
		goto ae
	}
	aD = 1
	aE = 0
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		c = aE
		d = aD
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw == 0 {
		db = aE
		dc = aD
		goto n
	}
	c = aE
	d = aD
	goto a
Z:
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(dI+905892+aa+160))) = ac
	bq = aA + bm
	br = aB + 1
	if br != 104 {
		aA = bq
		aa = aa + 4
		aB = br
		goto Y
	}
	goto ac
af:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aF = 160
ag:
	aG = 1
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK+905892+aF)))
	dM = m.Env.PyObject_Hash(m, dL)
	a = m.M
	if dM == -1 {
		goto ah
	}
	bA = aF + 4
	if bA != 684 {
		aF = bA
		goto ag
	}
	g = 0
	dN = m.G1
	bB = m.Env.PyLong_FromLong(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[7]))) = bB
	if bB == g {
		c = g
		d = aG
		goto a
	}
	dO = m.G1
	bC = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[8]))) = bC
	if bC == 0 {
		c = g
		d = aG
		goto a
	}
	o = 1
	dP = m.G1
	bD = m.Env.PyLong_FromLong(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[9]))) = bD
	if bD == 0 {
		c = g
		d = o
		goto a
	}
	dQ = m.G1
	bE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[10]))) = bE
	if bE == 0 {
		c = g
		d = o
		goto a
	}
	dR = m.G1
	bF = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[11]))) = bF
	if bF == 0 {
		c = g
		d = o
		goto a
	}
	dS = m.G1
	bG = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[12]))) = bG
	if bG == 0 {
		c = g
		d = o
		goto a
	}
	dT = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[13]))) = bH
	if bH == 0 {
		c = g
		d = o
		goto a
	}
	dU = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[14]))) = bI
	if bI == 0 {
		c = g
		d = o
		goto a
	}
	bJ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bJ == 0 {
		goto e
	}
	dV = m.G1
	D = m.Env.PyUnicode_FromStringAndSize(m, dV+94257, int32(9))
	a = m.M
	if D == 0 {
		goto e
	}
	E = m.Env.PyObject_GetItem(m, bJ, D)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if E == 0 {
		goto e
	}
	bM = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if bM == -1 {
		goto e
	}
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[15]))) = bM
ai:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto b
	}
	d0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	bQ = 1
	F = m.Env.PyTuple_Pack(m, bQ, b)
	a = m.M
	if F == 0 {
		goto aj
	}
	bR = m.G1
	bS = Fn3485(m, 0, bR+729472, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[16]))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		bV = bS
		goto ak
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[16])))
	bV = d2
ak:
	if bV != 0 {
		goto r
	}
aj:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto r
	}
	c = bQ
	d = 1
	goto a
ae:
	bx = ad + 4
	if bx != 0 {
		aC = aC + bt
		ad = bx
		goto ad
	}
	goto af
ah:
	c = 0
	d = aG
	goto a
e:
	bP = 1
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[15]))) = bP
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto ai
	}
	c = bP
	d = 1
	goto a
b:
	c8 = 1
	c = c8
	d = c8
	goto a
r:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 != 0 {
		goto b
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[17])))
	if d6 == 0 {
		goto am
	}
	aH = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[18])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19])))
	ea = m.Env.PyObject_SetAttr(m, d7, d8, d9)
	a = m.M
	if ea < 0 {
		goto b
	}
am:
	aI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aI == 0 {
		goto b
	}
	eb = m.G1
	ec = m.Env.PyDict_GetItemString(m, aI, eb+45624)
	a = m.M
	if ec != 0 {
		goto an
	}
	bW = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	ee = m.Env.PyDict_SetItemString(m, aI, bW+45624, ed)
	a = m.M
	if ee < 0 {
		goto b
	}
an:
	ef = Fn3486(m)
	a = m.M
	if ef < 0 {
		goto b
	}
	eg = Fn3487(m)
	a = m.M
	if eg < 0 {
		goto b
	}
	eh = Fn3488(m)
	a = m.M
	if eh < 0 {
		goto b
	}
	ei = Fn3489(m)
	a = m.M
	if ei < 0 {
		goto b
	}
	ej = Fn3490(m)
	a = m.M
	if ej < 0 {
		goto b
	}
	ae = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	p = Fn3491(m, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	e = 1
	if p == 0 {
		c = e
		d = 5
		goto a
	}
	bX = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	ep = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[24])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, p)
	a = m.M
	if 0 <= eq {
		goto ao
	}
	aj = 5
	ak = p
ap:
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		c = e
		d = aj
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		c = e
		d = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	c = e
	d = aj
	goto a
ao:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aJ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	es = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[25])))
	et = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[26])))
	eu = m.Env.PyDict_SetItem(m, er, es, et)
	a = m.M
	if !(0 <= eu) {
		c = e
		d = 7
		goto a
	}
	aK = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	ew = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	ex = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[14])))
	ey = m.Env.PyDict_SetItem(m, ev, ew, ex)
	a = m.M
	if !(0 <= ey) {
		c = e
		d = 8
		goto a
	}
	aL = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[1])))
	eA = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[28])))
	eB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
	eC = m.Env.PyDict_SetItem(m, ez, eA, eB)
	a = m.M
	if !(0 <= eC) {
		c = e
		d = 9
		goto a
	}
	aM = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	eE = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[30])))
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[31])))
	eG = m.Env.PyDict_SetItem(m, eD, eE, eF)
	a = m.M
	if !(0 <= eG) {
		c = e
		d = 10
		goto a
	}
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3492(m, G, b+60, b+52, b+48)
	a = m.M
	aN = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	b0 = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[34])))
	q = Fn3493(m, eJ, b+64, 2)
	a = m.M
	if q == b0 {
		ca = b0
		goto t
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[33])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[32])))
	x = Fn3494(m, q, b3)
	a = m.M
	if x == 0 {
		goto u
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	eM = m.Env.PyDict_SetItem(m, eL, b3, x)
	a = m.M
	if eM < 0 {
		ag = x
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	y = Fn3494(m, q, b2)
	a = m.M
	if y == 0 {
		goto u
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	eP = m.Env.PyDict_SetItem(m, eO, b2, y)
	a = m.M
	if eP < 0 {
		ag = y
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3483(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	eR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3483(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	eS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3483(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
aq:
	H = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35])))
	fb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	fc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	r = Fn3499(m, H+729328, fa, fb, fc, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	ce = 19
	if r == 0 {
		c = e
		d = ce
		goto a
	}
	fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	cf = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	fg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[35])))
	fh = m.Env.PyDict_SetItem(m, ff, fg, r)
	a = m.M
	if fh < 0 {
		c = e
		d = ce
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	I = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	fk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	fl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	s = Fn3499(m, I+729344, fi, fj, fk, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	ci = 34
	if s == 0 {
		c = e
		d = ci
		goto a
	}
	fm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cj = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	fo = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[38])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, s)
	a = m.M
	if fp < 0 {
		c = e
		d = ci
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	J = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	fr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[36])))
	fs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	ft = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	h = Fn3499(m, J+729360, fq, fr, fs, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	cm = 42
	if h == 0 {
		c = e
		d = cm
		goto a
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	fv = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = aO
	cn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cn + 1
ar:
	co = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	fx = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[20])))
	fy = m.Env.PyDict_SetItem(m, fw, fx, h)
	a = m.M
	if fy < 0 {
		c = e
		d = cm
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	K = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	fA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[36])))
	fB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	fC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
	i = Fn3499(m, K+729376, fz, fA, fB, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	cr = 101
	if i == 0 {
		c = e
		d = cr
		goto a
	}
	fD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	fE = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = aP
	cs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cs + 1
as:
	ct = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	fG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[22])))
	fH = m.Env.PyDict_SetItem(m, fF, fG, i)
	a = m.M
	if fH < 0 {
		c = e
		d = cr
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	L = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	fK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	fL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	j = Fn3499(m, L+729392, fI, fJ, fK, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	cw = 112
	if j == 0 {
		c = e
		d = cw
		goto a
	}
	fM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	fN = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aQ
	cx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cx {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cx + 1
at:
	cy = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	fP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[21])))
	fQ = m.Env.PyDict_SetItem(m, fO, fP, j)
	a = m.M
	if fQ < 0 {
		c = e
		d = cw
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	N = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	fS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	fT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	fU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	k = Fn3499(m, N+729408, fR, fS, fT, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	cB = 153
	if k == 0 {
		c = e
		d = cB
		goto a
	}
	fV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	fW = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aR
	cC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cC + 1
au:
	cD = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	fY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[23])))
	fZ = m.Env.PyDict_SetItem(m, fX, fY, k)
	a = m.M
	if fZ < 0 {
		c = e
		d = cB
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	O = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	f1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	f2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	f3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47])))
	t = Fn3499(m, O+729424, f0, f1, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	cG = 165
	if t == 0 {
		c = e
		d = cG
		goto a
	}
	f4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	cH = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[46])))
	f7 = m.Env.PyDict_SetItem(m, f5, f6, t)
	a = m.M
	if f7 < 0 {
		c = e
		d = cG
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	P = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[48])))
	f9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	ga = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	gb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	u = Fn3499(m, P+729440, f8, f9, ga, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	cK = 170
	if u == 0 {
		c = e
		d = cK
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	cL = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	ge = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[48])))
	gf = m.Env.PyDict_SetItem(m, gd, ge, u)
	a = m.M
	if gf < 0 {
		c = e
		d = cK
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	Q = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	gh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[36])))
	gi = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	gj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	v = Fn3499(m, Q+729456, gg, gh, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	cO = 188
	if v == 0 {
		c = e
		d = cO
		goto a
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cP = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	gm = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[50])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, v)
	a = m.M
	if gn < 0 {
		c = e
		d = cO
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[18])))
	z = Fn3500(m, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	cS = 234
	if z == 0 {
		c = e
		d = cS
		goto a
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[19])))
	cT = Fn3501(m, z, gs)
	a = m.M
	if cT < 0 {
		c = e
		d = cS
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cW
	if cT == cW {
		goto f
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[50])))
	R = Fn3500(m, gu)
	a = m.M
	if R != 0 {
		goto av
	}
	T = 1
	U = 235
	goto d
i:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3498(m, G, gy, gz, gA)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c5 == 0 {
		c = e
		d = ai
		goto a
	}
	aj = ai
	ak = c5
	goto ap
t:
	Fn3483(m, q)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	Fn3483(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	eT = m.G3
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = Fn3495(m, G, eU)
	a = m.M
	if eV != 0 {
		goto aw
	}
	ai = 13
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	ca = ag
	goto t
u:
	ag = 0
	goto h
aw:
	ah = m.G1
	Fn3496(m, ah+45624, 13, ah+2259)
	a = m.M
	Fn3497(m, G, b+56, b+44, b+40)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	eX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	eY = m.G5
	eZ = m.Env.PyDict_SetItem(m, eW, eX, eY)
	a = m.M
	if !(0 <= eZ) {
		ai = 15
		goto i
	}
	cc = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	e1 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[33])))
	e2 = m.G5
	e3 = m.Env.PyDict_SetItem(m, e0, e1, e2)
	a = m.M
	if !(0 <= e3) {
		ai = 16
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3483(m, e4)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3483(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3483(m, e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3498(m, G, e7, e8, e9)
	a = m.M
	goto aq
f:
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if A == 0 {
		goto b
	}
	c2 = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	gw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[52])))
	gx = m.Env.PyDict_SetItem(m, gv, gw, A)
	a = m.M
	if gx < 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c3 {
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c4
	if c4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
av:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = Fn3502(m, R, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	cX = 0
	Fn3483(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cY {
		goto I
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	if S == 0 {
		c = 1
		d = 235
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c0 {
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c1
	if c1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
M:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI != 0 {
		goto c
	}
	gJ = m.G1
	gK = m.G3
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetString(m, gL, gJ+45619)
	a = m.M
	goto c
O:
	dl = 0
	goto P
}
func Fn4167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, hu, hv, hw, hx, cx, cy, hy, hz, cz, cA int64
	var hA, b, bD, hB, bE, bF, cB, bG, cC, bH, cD, bI, cE, hC, hD, cF int32
	var hE, cG, hF, cH, as, hG, bJ, hH, bK, hI, aO, cI, bL, bM, cJ, bN int32
	var cK, bO, cL, hJ, cM, hK, cN, at, hL, cO, cP, hM, hN, hO, af, bP int32
	var cQ, c, aP, T, hP, hQ, hR, cR, cS, cT, aQ, bQ, hS, hT, hU, cU int32
	var cV, hV, hW, n, cW, cX, cY, cZ, c0, hX, hY, c1, f, c2, bR, c3 int32
	var c4, c5, bS, c6, bT, hZ, bU, U, h0, c7, bV, c8, bW, c9, h1, ag int32
	var y, z, da, h2, bX, h3, au, db, dc, h4, h5, h6, bY, av, w, dd int32
	var de, df, h7, h8, h9, ia, ah, dg, dh, di, dj, bZ, dk, dl, ib, b0 int32
	var ic, aw, dm, dn, id, ie, ig, do, A, ih, dp, ii, dq, ij, ik, i int32
	var aR, aS, dr, ds, il, dt, im, du, in, io, B, b1, b2, dv, ip, b3 int32
	var iq, ax, dw, dx, ir, is, it, b4, V, iu, dy, iv, dz, iw, ix, I int32
	var dA, dB, dC, iy, b5, iz, ay, dD, dE, iA, iB, iC, b6, W, iD, dF int32
	var iE, dG, iF, iG, ai, dH, dI, iH, iI, aj, az, dJ, dK, b7, b8, dL int32
	var dM, X, aT, aU, aV, dN, iJ, aW, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, j, dY, iK, dZ, iL, d0, iM, iN, k, b9, ca, d1, ak, d2 int32
	var iO, d3, d4, iP, aA, d5, d6, d7, d8, d9, ea, aX, eb, ec, iQ, ed int32
	var iR, ee, iS, iT, g, cb, ef, iU, iV, al, cc, eg, eh, ei, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, ej, ek, i4, am, J, el, em, en, i5, eo int32
	var i6, ep, i7, i8, eq, er, es, et, d, eu, i9, cd, ja, aB, ev, ew int32
	var jb, jc, jd, ex, Y, x, ey, ez, eA, eB, je, jf, jg, jh, eC, eD int32
	var eE, eF, eG, eH, ji, ce, jj, aC, eI, eJ, jk, jl, jm, eK, C, jn int32
	var eL, jo, eM, jp, jq, e, aD, eN, eO, jr, eP, js, eQ, jt, ju, o int32
	var aE, eR, jv, cf, jw, aF, eS, eT, jx, jy, jz, eU, D, jA, eV, jB int32
	var eW, jC, jD, aY, eX, eY, eZ, e0, jE, cg, jF, aG, e1, e2, jG, jH int32
	var jI, e3, E, jJ, e4, jK, e5, jL, jM, aZ, e6, e7, jN, jO, aH, aI int32
	var e8, e9, ch, ci, fa, fb, K, a0, Z, a1, fc, jP, fd, fe, ff, fg int32
	var cj, fh, fi, ck, fj, fk, fl, fm, aa, fn, fo, fp, jQ, fq, jR, fr int32
	var jS, jT, l, fs, an, ft, jU, fu, fv, jV, aJ, fw, fx, fy, fz, a2 int32
	var fA, fB, fC, fD, jW, fE, jX, fF, jY, jZ, h, cl, fG, j0, j1, ao int32
	var cm, fH, fI, fJ, j2, j3, j4, j5, j6, j7, j8, j9, fK, fL, ka, ab int32
	var ap, fM, fN, fO, kb, fP, kc, fQ, kd, ke, fR, fS, fT, fU, cn, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, a3, a4, f3, f4, f5, f6, F, G, H int32
	var f7, L, N, O, P, Q, f8, f9, ga, co, cp, aK, p, q, r, s int32
	var t, u, a5, gb, gc, gd, a6, a7, a8, a9, ba, bb, ge, gf, ac, ad int32
	var bc, bd, be, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, aL, bf, gr int32
	var gs, gt, bg, gu, gv, gw, gx, gy, gz, ae, kf, kg, kh, gA, gB, gC int32
	var bh, cq, ki, kj, kk, gD, gE, kl, km, v, gF, gG, gH, gI, kn, ko int32
	var bi, gJ, cr, gK, gL, gM, gN, gO, gP, aq, bj, bk, kp, kq, bl, gQ int32
	var gR, gS, gT, gU, gV, cs, bm, gW, bn, gX, gY, gZ, g0, g1, g2, aM int32
	var ar, bo, bp, g3, g4, bq, g5, g6, br, g7, g8, g9, kr, bs, ct, bt int32
	var cu, ha, R, S, hb, hc, bu, hd, he, bv, hf, hg, bw, hh, hi, bx int32
	var hj, hk, cv, by, ks, kt, ku, bz, hl, hm, bA, hn, ho, bB, hp, hq int32
	var bC, hr, hs, ht, aN int32
	var kv, kw float64
	_, _, _, _ = hL, hO, kq, ku
	cw = 0
	hA = m.G0
	b = hA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	bD = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hB
	hu = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hv
	if l3 == 0 {
		goto X
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto l
	}
	if bE == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 31589
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 21920
	hL = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a9
	}
	cO = at + 5130
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	if l2 < 3 {
		goto bb
	}
	cP = 4
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	hM = m.G12
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, at+104287, b)
	a = m.M
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bA == 0 {
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hn {
		goto m
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ho
	if ho != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
m:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bB == 0 {
		goto n
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hp {
		goto n
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hq
	if hq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
n:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bC == 0 {
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hr {
		goto o
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hs
	if hs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
o:
	ht = m.G1
	Fn4053(m, ht+31458, 499, ht+1180)
	a = m.M
	aN = 0
h:
	m.G0 = b + 128
	return aN
l:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == 0 {
		goto g
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hl {
		goto g
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hm
	if hm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 31589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 21920
	ks = m.G12
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, by+104287, b+32)
	a = m.M
	goto l
d:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto bd
	}
	hP = m.G1
	hQ = m.G6
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	m.Env.PyErr_SetString(m, hR, hP+43478)
	a = m.M
	aM = aP
	ar = 0
	bo = 500
q:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bp == 0 {
		goto r
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g3 {
		goto r
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g4
	if g4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bq == 0 {
		goto s
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g5 {
		goto s
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g6
	if g6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
s:
	br = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if br == 0 {
		goto t
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g7 {
		goto t
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g8
	if g8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
t:
	g9 = m.G1
	Fn4053(m, g9+31458, bo, g9+1180)
	a = m.M
	if ar != 0 {
		goto be
	}
	R = aM
	S = 0
i:
	if R == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bu == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto w
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hf {
		goto w
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hg
	if hg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bw == 0 {
		goto x
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hh {
		goto x
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hi
	if hi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bx == 0 {
		aN = S
		goto h
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hj {
		aN = S
		goto h
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hk
	if hk != 0 {
		aN = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aN = S
	goto h
X:
	switch l2 + -3 {
	case 0:
		bL = 0
		goto ac
	case 1:
		goto bf
	default:
		goto a8
	}
Y:
	hC = m.G1
	hD = Fn4093(m, l3, l1+l2<<2, b+64, b+96, l2, bE, hC+31589)
	a = m.M
	if hD < 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cF != 0 {
		as = cF
		goto bg
	}
	hE = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < cG {
		goto bh
	}
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(hF))) = cG + 1
bh:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	as = cH
bg:
	if 2 < uint32(l2) {
		af = as
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if hG != 0 {
		goto bi
	}
	cv = l2
	goto p
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cE {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cE + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	goto Y
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cD + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	goto Z
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cC + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	goto aa
a7:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	goto ab
bi:
	bJ = l2 + 1
	if bJ == 3 {
		af = as
		goto d
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b+96+bJ<<2)))
	if hH == 0 {
		cv = bJ
		goto p
	}
	bK = l2 + 2
	if bK == 3 {
		af = as
		goto d
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b+96+bK<<2)))
	if hI == 0 {
		cv = bK
		goto p
	}
	af = as
	goto d
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cJ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cK + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cL + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	if bL != 0 {
		af = bL
		goto d
	}
	hJ = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < cM {
		goto bq
	}
	hK = m.G5
	*(*int32)(unsafe.Add(a, uint32(hK))) = cM + 1
bq:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	af = cN
	goto d
bf:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cI {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cI + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	bL = aO
	goto ac
a9:
	cO = at + 5883
	goto ba
bb:
	cP = 3
	goto bc
ad:
	if 1073741823 < ct {
		R = bs
		S = bt
		goto i
	}
	ha = ct + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ha
	if ha != 0 {
		R = bs
		S = bt
		goto i
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	R = bs
	S = bt
	goto i
bd:
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cR + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cS = b + 68
	cT = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[56])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[57])))
	if bQ != hS {
		goto bt
	}
	cU = 24
bu:
	cV = *(*int32)(unsafe.Add(a, uint32(aQ+cU)))
	if cV == 0 {
		goto ae
	}
	hV = m.T0[cV].(func(*base.Module, int32, int32, int32, int32) int32)(m, aQ, cS, -2147483646, 0)
	a = m.M
	n = hV
bv:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	cX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cX {
		goto af
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cY
	if cY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	cZ = 500
	if n != 0 {
		goto bw
	}
	aM = cW
	ar = 0
	bo = cZ
	goto q
ae:
	hW = m.Env.PyObject_VectorcallDict(m, aQ, cS, int32(-2147483646), int32(0))
	a = m.M
	n = hW
	goto bv
bt:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+85)))
	if hT&8 == 0 {
		goto ae
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	cU = hU
	goto bu
bw:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c0 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c1 = 0
	f = m.Env.PyObject_VectorcallMethod(m, hY, b+64, int32(-2147483644), c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto y
	}
	bR = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		c4 = bR
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c3 {
		goto y
	}
	c4 = c3
by:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	if f == bS {
		aM = c1
		ar = bS
		bo = cZ
		goto q
	}
	c6 = b + 64 | 4
	bT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	bU = hZ
bz:
	U = *(*int32)(unsafe.Add(a, uint32(bU)))
	if U == 0 {
		goto bA
	}
	h0 = m.G5
	if U != h0 {
		goto bB
	}
bA:
	c7 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if c7 != 0 {
		bU = c7
		goto bz
	}
	bV = 0
	ag = bV
	y = bV
	z = bV
bC:
	da = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[59])))
	bX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[60])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bX, h3)
	a = m.M
	if au == 0 {
		goto bD
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = db + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	av = au
bF:
	w = Fn4133(m, bP, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	dd = 502
	if w == 0 {
		cp = dd
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	h7 = m.G9
	if w == h7 {
		goto ah
	}
	h8 = m.G10
	if w == h8 {
		goto ah
	}
	h9 = m.G5
	if w != h9 {
		goto bG
	}
ah:
	ia = m.G9
	dh = base.B2i32(w == ia)
bH:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto ai
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	if dh == bZ {
		d = bZ
		goto j
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	dl = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[59])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[61])))
	ic = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, ib, b0, ic)
	a = m.M
	if aw == dk {
		goto bI
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		A = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm + 1
	A = aw
aj:
	ih = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[62])))
	ii = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if dq == 0 {
		goto bJ
	}
	ij = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, A, dp)
	a = m.M
	i = ij
bK:
	aR = 503
	if i != 0 {
		goto bL
	}
	aS = 0
	p = aS
	q = A
	r = aS
	s = aR
	t = aS
	u = aS
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a5 == 0 {
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto A
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc
	if gc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gd
	if r == gd {
		ac = p
		ad = q
		bc = s
		bd = t
		be = u
		goto B
	}
	a6 = p
	a7 = q
	a8 = r
	a9 = s
	ba = t
	bb = u
bM:
	ge = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ge {
		ac = a6
		ad = a7
		bc = a9
		bd = ba
		be = bb
		goto B
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gf
	if gf != 0 {
		ac = a6
		ad = a7
		bc = a9
		bd = ba
		be = bb
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	ac = a6
	ad = a7
	bc = a9
	bd = ba
	be = bb
B:
	if ac == 0 {
		goto C
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gg {
		goto C
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gh
	if gh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if ad == 0 {
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gi {
		goto D
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gj
	if gj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	gp = be
	gq = bc
	aL = bd
bN:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf == 0 {
		goto E
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gr {
		goto E
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gs
	if gs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
E:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gt
	bg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bg == gt {
		goto F
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gu {
		goto F
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gv
	if gv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gw
	if aL == gw {
		goto G
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gx {
		goto G
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gy
	if gy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	gz = m.G1
	Fn4053(m, gz+31458, gq, gz+1180)
	a = m.M
	Fn4096(m, bT, b+116, b+120, b+124)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 0 {
		goto bO
	}
	kf = m.G1
	kg = m.G6
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	m.Env.PyErr_SetString(m, kh, kf+43478)
	a = m.M
	bm = 513
H:
	gW = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = ag
	if bn == 0 {
		goto I
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gX {
		goto I
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gY
	if gY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if y == 0 {
		goto J
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gZ {
		goto J
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g0
	if g0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if z == 0 {
		goto K
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g1 {
		goto K
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g2
	if g2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	aM = gp
	ar = f
	bo = bm
	goto q
bB:
	c8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c8 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c8 + 1
bP:
	bW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c9 + 1
bQ:
	h1 = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	ag = U
	y = bW
	z = h1
	goto bC
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gp = gl
	gq = gm
	aL = gn
	goto bN
al:
	gk = 0
	gl = gk
	gm = 502
	gn = gk
	goto ak
bD:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bR
	}
	h4 = m.G16
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dc, h5)
	a = m.M
	if h6 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	bY = Fn4059(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bY
	if bY == 0 {
		goto al
	}
	av = bY
	goto bF
z:
	aK = 0
	p = aK
	q = aK
	r = aK
	s = cp
	t = aK
	u = aK
	goto a
bG:
	ah = 0
	dg = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dg < ah {
		p = ah
		q = ah
		r = ah
		s = dd
		t = ah
		u = ah
		goto a
	}
	dh = dg
	goto bH
am:
	cp = 503
	goto z
an:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	p = co
	q = B
	r = f9
	s = ga
	t = i
	u = co
	goto a
ao:
	f8 = 0
	p = b1
	q = B
	r = f8
	s = aR
	t = i
	u = f8
	goto a
ap:
	p = b1
	q = B
	r = I
	s = 504
	t = i
	u = 0
	goto a
c:
	p = L
	q = 0
	r = N
	s = O
	t = P
	u = Q
	goto a
b:
	f7 = 0
	L = f7
	N = F
	O = G
	P = f7
	Q = H
	goto c
j:
	eu = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[59])))
	cd = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[63])))
	ja = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, i9, cd, ja)
	a = m.M
	if aB == 0 {
		goto bS
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ev {
		Y = aB
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ev + 1
	Y = aB
aq:
	x = Fn4133(m, bP, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	ey = 507
	if x != 0 {
		goto bT
	}
	ez = 0
	L = Y
	N = ez
	O = ey
	P = ez
	Q = d
	goto c
bI:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bU
	}
	id = m.G16
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dn, ie)
	a = m.M
	if ig == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	do = Fn4059(m, b0)
	a = m.M
	if do == 0 {
		goto am
	}
	A = do
	goto aj
bJ:
	ik = m.Env.PyObject_GetAttr(m, A, dp)
	a = m.M
	i = ik
	goto bK
bL:
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	il = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[64])))
	im = *(*int32)(unsafe.Add(a, uint32(f)+4))
	du = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if du == 0 {
		goto bV
	}
	in = m.T0[du].(func(*base.Module, int32, int32) int32)(m, f, dt)
	a = m.M
	B = in
bW:
	b1 = 0
	if B != 0 {
		goto bX
	}
	b2 = 0
	p = b1
	q = b2
	r = b2
	s = aR
	t = i
	u = b2
	goto a
bV:
	io = m.Env.PyObject_GetAttr(m, f, dt)
	a = m.M
	B = io
	goto bW
bX:
	dv = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[59])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[61])))
	iq = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ip, b3, iq)
	a = m.M
	if ax == 0 {
		goto bY
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dw + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	V = ax
b0:
	iu = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[65])))
	iv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if dz == 0 {
		goto b1
	}
	iw = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, V, dy)
	a = m.M
	I = iw
b2:
	if I == 0 {
		goto ao
	}
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	dC = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[59])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[61])))
	iz = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iy, b5, iz)
	a = m.M
	if ay == 0 {
		goto b3
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dD + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	W = ay
b5:
	iD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[66])))
	iE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dG == 0 {
		goto b6
	}
	iF = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, W, dF)
	a = m.M
	ai = iF
b7:
	if ai == 0 {
		goto ap
	}
	dH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iI = m.G21
	if iH == iI {
		goto b8
	}
	X = i
	aT = 0
	aU = c6
	aV = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	dN = 0
	iJ = Fn4046(m, X, aU, aV, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iJ
	aW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aW == dN {
		goto M
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		goto au
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dR
	if dR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	dS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	dU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j == 0 {
		cp = aR
		goto z
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dY
	iK = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[67])))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if d0 == dY {
		goto b9
	}
	iM = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, dZ)
	a = m.M
	k = iM
ca:
	b9 = 505
	ca = 0
	if k == ca {
		F = ca
		G = b9
		H = j
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d1 + 1
cb:
	ak = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ak != 0 {
		goto cc
	}
	L = k
	N = ca
	O = b9
	P = k
	Q = j
	goto c
bY:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ay
	}
	ir = m.G16
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, dx, is)
	a = m.M
	if it != 0 {
		goto cd
	}
	f9 = 0
	ga = 503
	goto an
ay:
	b4 = Fn4059(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	if b4 == 0 {
		goto ao
	}
	V = b4
	goto b0
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
b1:
	ix = m.Env.PyObject_GetAttr(m, V, dy)
	a = m.M
	I = ix
	goto b2
b3:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto az
	}
	iA = m.G16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dE, iB)
	a = m.M
	if iC != 0 {
		goto ce
	}
	f9 = I
	ga = 504
	goto an
az:
	b6 = Fn4059(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	if b6 == 0 {
		goto ap
	}
	W = b6
	goto b5
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
b6:
	iG = m.Env.PyObject_GetAttr(m, W, dF)
	a = m.M
	ai = iG
	goto b7
b8:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dJ + 1
cf:
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dK + 1
cg:
	b7 = 4
	b8 = b + 64
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		X = az
		aT = aj
		aU = b8
		aV = b7
		goto L
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM != 0 {
		X = az
		aT = aj
		aU = b8
		aV = b7
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	X = az
	aT = aj
	aU = b8
	aV = b7
	goto L
b9:
	iN = m.Env.PyObject_GetAttr(m, c, dZ)
	a = m.M
	k = iN
	goto ca
cc:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d2 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d2 + 1
ch:
	iO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(iO))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	iP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aA = m.Env.PyObject_VectorcallMethod(m, iP, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d5 {
		goto aA
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d6
	if d6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto aB
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d9 {
		goto aC
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ea
	if ea != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	aX = 0
	if aA == aX {
		F = aX
		G = b9
		H = j
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eb {
		goto aD
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ec
	if ec != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	iQ = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[70])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if ee == 0 {
		goto ci
	}
	iS = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, ed)
	a = m.M
	g = iS
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	cb = 506
	if g == 0 {
		F = aX
		G = cb
		H = j
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iU = m.G28
	iV = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[71])))
	if ef != iU {
		goto ck
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cc&1 == 0 {
		goto cl
	}
	eg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eg {
		J = al
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eg + 1
	J = al
aE:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = en
	i5 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[70])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(i6)+76))
	if ep == en {
		goto cm
	}
	i7 = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, c, eo, J)
	a = m.M
	eq = i7
cn:
	er = 0
	if er <= eq {
		goto co
	}
	L = J
	N = er
	O = cb
	P = 0
	Q = j
	goto c
ci:
	iT = m.Env.PyObject_GetAttr(m, c, ed)
	a = m.M
	g = iT
	goto cj
e:
	if am == 0 {
		F = aX
		G = cb
		H = j
		goto b
	}
	J = am
	goto aE
cp:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eh != 0 {
		goto cq
	}
	ek = ej
cr:
	i4 = m.Env.PyLong_FromLong(m, ek+1)
	a = m.M
	am = i4
	goto e
ck:
	i1 = m.G29
	if ef != i1 {
		goto cs
	}
	kv = *(*float64)(unsafe.Add(a, uint32(g)+8))
	i2 = m.Env.PyFloat_FromDouble(m, base.F64_add(kv, float64(1)))
	a = m.M
	am = i2
	goto e
cl:
	eh = cc & 2
	ei = int32(uint32(cc) >> 3)
	if ei == 1 {
		goto cp
	}
	if ei != 2 {
		goto ct
	}
	hw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hx = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cx = hw<<30 | hx
	if eh != 0 {
		goto cu
	}
	cy = cx
cv:
	iW = m.Env.PyLong_FromLongLong(m, cy+1)
	a = m.M
	am = iW
	goto e
ct:
	iX = m.G28
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+48))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	am = i0
	goto e
cu:
	cy = 0 - cx
	goto cv
cs:
	i3 = m.Env.PyNumber_InPlaceAdd(m, g, al)
	a = m.M
	am = i3
	goto e
cq:
	ek = 0 - ej
	goto cr
cm:
	i8 = m.Env.PyObject_SetAttr(m, c, eo, J)
	a = m.M
	eq = i8
	goto cn
co:
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < es {
		d = j
		goto j
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = et
	if et != 0 {
		d = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = j
	goto j
aG:
	F = 0
	G = 507
	H = d
	goto b
bS:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cw
	}
	jb = m.G16
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, ew, jc)
	a = m.M
	if jd == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	ex = Fn4059(m, cd)
	a = m.M
	if ex == 0 {
		goto aG
	}
	Y = ex
	goto aq
bT:
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eA {
		goto aH
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eB
	if eB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	je = m.G9
	if x == je {
		goto aI
	}
	jf = m.G10
	if x == jf {
		goto aI
	}
	jg = m.G5
	if x != jg {
		goto cx
	}
aI:
	jh = m.G9
	eE = base.B2i32(x == jh)
cy:
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto aJ
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if eE != 0 {
		goto cz
	}
	cn = d
cA:
	if y == 0 {
		goto N
	}
	fV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fV {
		goto N
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fW
	if fW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	if ag == 0 {
		goto O
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fX {
		goto O
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY
	if fY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	if z == 0 {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f0
	if f0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	f1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if f1 <= 1073741823 {
		goto cB
	}
	R = cn
	S = f
	goto i
cx:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eD < eC {
		F = eC
		G = ey
		H = d
		goto b
	}
	eE = eD
	goto cy
aK:
	F = 0
	G = 508
	H = d
	goto b
aL:
	L = aE
	N = o
	O = 509
	P = e
	Q = d
	goto c
aM:
	f6 = 0
	p = f3
	q = f6
	r = f4
	s = f5
	t = f6
	u = aa
	goto a
k:
	f3 = 0
	f4 = a3
	f5 = a4
	goto aM
cz:
	eH = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[59])))
	ce = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[61])))
	jj = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ji, ce, jj)
	a = m.M
	if aC == 0 {
		goto cC
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eI {
		C = aC
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eI + 1
	C = aC
aN:
	jn = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[62])))
	jo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if eM == 0 {
		goto cD
	}
	jp = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, C, eL)
	a = m.M
	e = jp
cE:
	aD = 508
	if e == 0 {
		F = C
		G = aD
		H = d
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eN {
		goto aO
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eO
	if eO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	jr = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[64])))
	js = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if eQ == 0 {
		goto cF
	}
	jt = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, f, eP)
	a = m.M
	o = jt
cG:
	aE = 0
	if o != 0 {
		goto cH
	}
	L = aE
	N = 0
	O = aD
	P = e
	Q = d
	goto c
cC:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cI
	}
	jk = m.G16
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, eJ, jl)
	a = m.M
	if jm == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	eK = Fn4059(m, ce)
	a = m.M
	if eK == 0 {
		goto aK
	}
	C = eK
	goto aN
cD:
	jq = m.Env.PyObject_GetAttr(m, C, eL)
	a = m.M
	e = jq
	goto cE
cF:
	ju = m.Env.PyObject_GetAttr(m, f, eP)
	a = m.M
	o = ju
	goto cG
cH:
	eR = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[59])))
	cf = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[61])))
	jw = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cf, jw)
	a = m.M
	if aF == 0 {
		goto cJ
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eS {
		D = aF
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eS + 1
	D = aF
aP:
	jA = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[72])))
	jB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eW == 0 {
		goto cK
	}
	jC = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, D, eV)
	a = m.M
	aY = jC
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	if aY != 0 {
		goto cM
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eX
	a6 = eX
	a7 = D
	a8 = o
	a9 = 508
	ba = e
	bb = d
	goto bM
cJ:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto cN
	}
	jx = m.G16
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, eT, jy)
	a = m.M
	if jz == 0 {
		L = aE
		N = o
		O = aD
		P = e
		Q = d
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	eU = Fn4059(m, cf)
	a = m.M
	if eU == 0 {
		L = aE
		N = o
		O = aD
		P = e
		Q = d
		goto c
	}
	D = eU
	goto aP
cK:
	jD = m.Env.PyObject_GetAttr(m, D, eV)
	a = m.M
	aY = jD
	goto cL
cM:
	eY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eY {
		goto aQ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eZ
	if eZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	e0 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[59])))
	cg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[61])))
	jF = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cg, jF)
	a = m.M
	if aG == 0 {
		goto cO
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e1 {
		E = aG
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = e1 + 1
	E = aG
aR:
	jJ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[66])))
	jK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if e5 == 0 {
		goto cP
	}
	jL = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, E, e4)
	a = m.M
	aZ = jL
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	if aZ != 0 {
		goto cR
	}
	p = aE
	q = E
	r = o
	s = 509
	t = e
	u = d
	goto a
cO:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cS
	}
	jG = m.G16
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, e2, jH)
	a = m.M
	if jI == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	e3 = Fn4059(m, cg)
	a = m.M
	if e3 == 0 {
		goto aL
	}
	E = e3
	goto aR
cP:
	jM = m.Env.PyObject_GetAttr(m, E, e4)
	a = m.M
	aZ = jM
	goto cQ
cR:
	e6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e6 {
		goto aS
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e7
	if e7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	jN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = m.G21
	if jN == jO {
		goto cT
	}
	K = 0
	a0 = -2147483645
	Z = e
	a1 = c6
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	fc = 0
	jP = Fn4046(m, Z, a1, a0, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jP
	if K == fc {
		goto R
	}
	fd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fd {
		goto R
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fe
	if fe != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	ff = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ff {
		goto aT
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fg
	if fg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fh {
		goto aU
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fi
	if fi != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fj {
		goto aV
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = fk
	if fk != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fl {
		goto aW
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fm
	if fm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa != 0 {
		goto cU
	}
	F = 0
	G = aD
	H = d
	goto b
cT:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e8 + 1
cV:
	e9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e9 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9 + 1
cW:
	ch = 4
	ci = b + 64
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		K = aI
		a0 = ch
		Z = aH
		a1 = ci
		goto Q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	if fb != 0 {
		K = aI
		a0 = ch
		Z = aH
		a1 = ci
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = aI
	a0 = ch
	Z = aH
	a1 = ci
	goto Q
cU:
	if d == 0 {
		goto S
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto S
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	jQ = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[67])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fr == fp {
		goto cX
	}
	jS = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, fq)
	a = m.M
	l = jS
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	if l != 0 {
		goto cZ
	}
	a3 = 0
	a4 = 510
	goto k
cX:
	jT = m.Env.PyObject_GetAttr(m, c, fq)
	a = m.M
	l = jT
	goto cY
cZ:
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fs + 1
c0:
	an = m.Env.PyList_New(m, int32(1))
	a = m.M
	if an == 0 {
		gl = aa
		gm = 510
		gn = l
		goto ak
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ft {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ft + 1
c1:
	jU = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(jU))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fv
	jV = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aJ = m.Env.PyObject_VectorcallMethod(m, jV, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fw {
		goto aX
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fx
	if fx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aX:
	fy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fy {
		goto aY
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fz
	if fz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto aZ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if aJ == 0 {
		a3 = a2
		a4 = 510
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fC {
		goto a0
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fD
	if fD != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a0:
	jW = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[70])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if fF == 0 {
		goto c2
	}
	jY = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, c, fE)
	a = m.M
	h = jY
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	cl = 511
	if h == 0 {
		a3 = a2
		a4 = cl
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j0 = m.G28
	j1 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[71])))
	if fG != j0 {
		goto c4
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cm&1 == 0 {
		goto c5
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fH {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fH + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = ao
c7:
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		goto a1
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fN
	if fN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fO
	kb = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[70])))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if fQ == fO {
		goto c8
	}
	kd = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, c, fP, ap)
	a = m.M
	fR = kd
c9:
	fS = 0
	if fS <= fR {
		goto da
	}
	f3 = fS
	f4 = 0
	f5 = cl
	goto aM
c2:
	jZ = m.Env.PyObject_GetAttr(m, c, fE)
	a = m.M
	h = jZ
	goto c3
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	if ab == 0 {
		a3 = a2
		a4 = cl
		goto k
	}
	ap = ab
	goto c7
db:
	fK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fI != 0 {
		goto dc
	}
	fL = fK
dd:
	ka = m.Env.PyLong_FromLong(m, fL+1)
	a = m.M
	ab = ka
	goto f
c4:
	j7 = m.G29
	if fG != j7 {
		goto de
	}
	kw = *(*float64)(unsafe.Add(a, uint32(h)+8))
	j8 = m.Env.PyFloat_FromDouble(m, base.F64_add(kw, float64(1)))
	a = m.M
	ab = j8
	goto f
c5:
	fI = cm & 2
	fJ = int32(uint32(cm) >> 3)
	if fJ == 1 {
		goto db
	}
	if fJ != 2 {
		goto df
	}
	hy = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hz = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	cz = hy<<30 | hz
	if fI != 0 {
		goto dg
	}
	cA = cz
dh:
	j2 = m.Env.PyLong_FromLongLong(m, cA+1)
	a = m.M
	ab = j2
	goto f
df:
	j3 = m.G28
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+48))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, h, ao)
	a = m.M
	ab = j6
	goto f
dg:
	cA = 0 - cz
	goto dh
de:
	j9 = m.Env.PyNumber_InPlaceAdd(m, h, ao)
	a = m.M
	ab = j9
	goto f
dc:
	fL = 0 - fK
	goto dd
c8:
	ke = m.Env.PyObject_SetAttr(m, c, fP, ap)
	a = m.M
	fR = ke
	goto c9
da:
	fT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fT {
		goto a2
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fU
	if fU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cn = aa
	goto cA
cB:
	f2 = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = f2
	bs = cn
	ct = f2
	bt = f
	cu = f
	goto ad
bO:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gA {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gB = b + 68
	gC = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[56])))
	cq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[57])))
	if cq != ki {
		goto dj
	}
	gD = 24
dk:
	gE = *(*int32)(unsafe.Add(a, uint32(bh+gD)))
	if gE == 0 {
		goto a3
	}
	kl = m.T0[gE].(func(*base.Module, int32, int32, int32, int32) int32)(m, bh, gB, -2147483646, 0)
	a = m.M
	v = kl
dl:
	gF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gF {
		goto a4
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gG
	if gG != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	gH = 513
	if v == 0 {
		bm = gH
		goto H
	}
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gI + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bi = m.Env.PyObject_VectorcallMethod(m, ko, b+64, int32(-2147483646), int32(0))
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gJ {
		goto T
	}
	cr = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		gL = cr
		goto dn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK
dn:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gM
	if gM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	if bi == 0 {
		bm = gH
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gN {
		goto a5
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gO
	if gO != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a5:
	gP = m.Env.PyThreadState_Get(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bk == 0 {
		goto a6
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if kp == aq {
		goto a6
	}
	kq = m.Env.PyException_SetTraceback(m, bk, aq)
	a = m.M
a6:
	bl = *(*int32)(unsafe.Add(a, uint32(gP)+88))
	*(*int32)(unsafe.Add(a, uint32(gP)+88)) = bk
	if bl == 0 {
		goto U
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gQ {
		goto U
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gR
	if gR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
U:
	if bj == 0 {
		goto V
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gS {
		goto V
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gT
	if gT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
V:
	if aq == 0 {
		goto W
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		goto W
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gV
	if gV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cs
	bm = 514
	goto H
a3:
	km = m.Env.PyObject_VectorcallDict(m, bh, gB, int32(-2147483646), int32(0))
	a = m.M
	v = km
	goto dl
dj:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+85)))
	if kj&8 == 0 {
		goto a3
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	gD = kk
	goto dk
be:
	kr = *(*int32)(unsafe.Add(a, uint32(ar)))
	bs = aM
	ct = kr
	bt = 0
	cu = ar
	goto ad
}
func Fn4180(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, gp, b, gq, b7, gr, gs, gt, b8, b9, aR, z, ca, cb, cc, cd int32
	var ce, cf, bg, gu, gv, gw, gx, bh, cg, bi, ch, gy, bj, gz, ci, gA int32
	var cj, ck, cl, cm, cn, co, cp, cq, j, an, cr, cs, bk, gB, gC, Y int32
	var aS, L, gD, gE, ct, cu, gF, cv, cw, bl, ao, gG, gH, bm, aT, bn int32
	var bo, aU, aV, bp, bq, aW, br, gI, gJ, cx, cy, aX, gK, aY, cz, cA int32
	var gL, cB, cC, bs, aZ, cD, gM, cE, cF, bt, cG, cH, cI, cJ, cK, cL int32
	var bu, bv, gN, gO, gP, cM, cN, gQ, cO, gR, cP, a0, gS, cQ, gT, cR int32
	var gU, cS, bw, gV, gW, cT, ap, cU, cV, cW, cX, gX, gY, cY, gZ, g0 int32
	var bx, cZ, g1, c0, g2, g3, g4, c1, by, g5, g6, g7, g8, bz, g9, ha int32
	var c2, c3, hb, hc, c4, hd, c5, he, c6, hf, c7, hg, c8, c9, hh, bA int32
	var hi, hj, N, da, db, hk, hl, hm, dc, dd, de, df, hn, dg, ho, O int32
	var hp, dh, Z, hq, hr, hs, di, dj, dk, dl, a1, ht, hu, hv, hw, aa int32
	var bB, dm, hx, hy, hz, dn, do, dp, dq, hA, f, g, dr, aq, hB, hC int32
	var hD, hE, r, hF, hG, bC, ds, hH, hI, hJ, dt, hK, hL, du, dv, dw int32
	var bD, ar, hM, hN, hO, hP, P, bE, hQ, bF, hR, hS, Q, dx, dy, dz int32
	var hT, hU, hV, dA, hW, hX, dB, dC, dD, dE, as, hY, hZ, h0, h1, A int32
	var h2, h3, h4, h5, dF, h6, h7, dG, dH, dI, dJ, at, h8, h9, ia, ib int32
	var s, ic, id, bG, dK, ie, ig, ih, dL, ii, ij, dM, dN, dO, dP, au int32
	var ik, il, im, in, B, io, ip, iq, ir, dQ, is, it, dR, dS, dT, dU int32
	var av, iu, iv, iw, ix, C, iy, iz, iA, iB, dV, iC, iD, dW, dX, dY int32
	var dZ, aw, iE, iF, iG, iH, D, iI, iJ, iK, iL, d0, iM, iN, d1, d2 int32
	var d3, d4, ax, iO, iP, iQ, iR, E, iS, iT, iU, iV, d5, iW, iX, d6 int32
	var d7, d8, d9, ay, iY, iZ, i0, i1, t, i2, i3, bH, ea, i4, i5, i6 int32
	var eb, i7, i8, ec, ed, ee, ef, az, i9, ja, jb, jc, F, jd, je, jf int32
	var jg, eg, jh, ji, eh, ei, ej, ek, aA, jj, jk, jl, jm, G, jn, jo int32
	var jp, jq, el, jr, js, em, en, eo, ep, eq, jt, ju, R, jv, er, jw int32
	var jx, jy, es, et, eu, ev, aB, jz, jA, jB, jC, H, jD, jE, bI, ew int32
	var ex, ey, jF, jG, jH, ez, eA, aC, jI, jJ, jK, jL, S, jM, eB, eC int32
	var jN, jO, jP, eD, eE, aD, jQ, jR, jS, jT, T, jU, eF, eG, jV, jW int32
	var jX, eH, eI, aE, jY, jZ, j0, j1, U, j2, eJ, eK, j3, j4, j5, eL int32
	var eM, j6, j7, ab, eN, j8, j9, eO, eP, eQ, eR, ka, kb, I, kc, eS int32
	var kd, eT, ke, kf, V, eU, eV, eW, eX, eY, bJ, bK, kg, kh, ac, bL int32
	var bM, ki, kj, aF, ad, eZ, e0, bN, a2, e1, e2, e3, e4, bO, e5, e6 int32
	var a3, bP, kk, kl, J, km, e7, kn, e8, ko, kp, W, e9, fa, o, ae int32
	var fb, fc, fd, kq, kr, fe, ks, ff, fg, bQ, kt, ku, af, ag, bR, kv int32
	var kw, p, fh, fi, fj, kx, ky, n, fk, kz, kA, ah, K, fl, fm, fn int32
	var fo, fp, fq, a4, fr, kB, kC, kD, fs, ft, ai, a5, kE, kF, u, kG int32
	var kH, X, kI, kJ, aj, kK, kL, aG, ak, fu, fv, fw, fx, fy, fz, aH int32
	var fA, fB, fC, fD, al, fE, fF, a6, kM, kN, kO, kP, kQ, aI, fG, fH int32
	var fI, fJ, fK, fL, a7, a8, a9, fM, fN, fO, fP, bS, bT, bU, bV, bW int32
	var bX, fQ, bY, bZ, b0, aJ, v, fR, fS, fT, fU, kR, kS, kT, kU, kV int32
	var b1, fV, fW, kW, b2, kX, kY, kZ, h, i, fX, k0, k1, k2, am, fY int32
	var fZ, k3, k4, k5, f0, f1, f2, q, f3, k6, k7, k8, b3, f4, f5, f6 int32
	var f7, f8, w, f9, c, d, e, ga, aK, aL, aM, aN, gb, gc, aO, aP int32
	var aQ, ba, bb, bc, gd, ge, k, l, bd, gf, gg, be, gh, gi, k9, gj int32
	var la, lb, b4, gk, bf, lc, gl, gm, ld, le, lf, lg, x, lh, li, gn int32
	var b5, b6 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, hF, hQ, h2, ic, io, iy, iI, iS, i2, jd, jn, jv, jD, jM, jU
	_ = j2
	y = 0
	gp = m.G0
	b = gp - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	gq = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[74])))
	if b7 == y {
		goto at
	}
	if b7 == l0 {
		b5 = b
		b6 = y
		goto m
	}
	gr = m.G1
	gs = m.G6
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	m.Env.PyErr_SetString(m, gt, gr+98612)
	a = m.M
	b5 = b
	b6 = -1
m:
	m.G0 = b5 + 272
	return b6
at:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8 + 1
au:
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[74]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[75]))) = aR
	z = 1
	if aR == 0 {
		w = z
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ca {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ca + 1
av:
	cb = m.G1
	cc = m.Env.PyImport_AddModuleRef(m, cb+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[76]))) = cc
	if cc == 0 {
		w = z
		goto e
	}
	cd = m.G1
	ce = m.Env.PyImport_AddModuleRef(m, cd+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[77]))) = ce
	if ce == 0 {
		w = z
		goto e
	}
	cf = 0
	bg = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[74])))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[76])))
	gw = m.Env.PyObject_SetAttrString(m, gu, bg+84169, gv)
	a = m.M
	if cf <= gw {
		goto aw
	}
	c = cf
	d = z
	e = 0
a:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ga == 0 {
		aO = c
		aP = d
		aQ = e
		goto h
	}
	aK = c
	aL = d
	aM = ga
	aN = e
n:
	gb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gb {
		aO = aK
		aP = aL
		aQ = aN
		goto h
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gc
	if gc != 0 {
		aO = aK
		aP = aL
		aQ = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aO = aK
	aP = aL
	aQ = aN
h:
	if aO == 0 {
		k = aP
		l = aQ
		goto c
	}
	ba = aO
	bb = aP
	bc = aQ
ax:
	gd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gd {
		k = bb
		l = bc
		goto c
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ge
	if ge != 0 {
		k = bb
		l = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	k = bb
	l = bc
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bd == 0 {
		goto i
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gf {
		goto i
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gg
	if gg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be == 0 {
		goto j
	}
	gh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gh {
		goto j
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gi
	if gi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
j:
	k9 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[74])))
	if gj == 0 {
		goto ay
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[75])))
	if l^1|base.B2i32(lb == 0) != 0 {
		bf = gj
		goto az
	}
	b4 = m.G1
	Fn4200(m, b4+3643, k, b4+784)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[74])))
	if gk == 0 {
		x = b
		goto f
	}
	bf = gk
az:
	lc = m.G1
	*(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[74]))) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gl {
		x = b
		goto f
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gm
	if gm != 0 {
		x = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	x = b
f:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[74])))
	if li != 0 {
		goto aA
	}
	gn = -1
aB:
	b5 = x
	b6 = gn
	goto m
e:
	f9 = 0
	c = f9
	d = w
	e = f9
	goto a
aw:
	gx = m.G7
	bh = *(*int32)(unsafe.Add(a, uint32(gx)))
	if bh&-65536 == 51314688 {
		goto aC
	}
	cg = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bh)>>(uint(cg)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi + 3648
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi + 46433
	ch = b + 64
	gy = m.Env.PyOS_snprintf(m, ch, int32(200), bi+68343, b+cg)
	a = m.M
	bj = 0
	gz = m.Env.PyErr_WarnEx(m, bj, ch, int32(1))
	a = m.M
	if gz < bj {
		f8 = bj
		goto o
	}
aC:
	ci = 0
	gA = m.G1
	cj = m.Env.PyTuple_New(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[78]))) = cj
	if cj != 0 {
		goto aD
	}
	c = ci
	d = z
	e = 0
	goto a
o:
	c = f8
	d = 1
	e = 0
	goto a
aD:
	ck = 0
	cl = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, cl+104833, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[79]))) = cm
	if cm == 0 {
		c = ck
		d = z
		e = 0
		goto a
	}
	cn = 0
	co = m.G1
	cp = m.Env.PyUnicode_FromStringAndSize(m, co+104833, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[80]))) = cp
	if cp == 0 {
		c = cn
		d = z
		e = 0
		goto a
	}
	cq = 0
	j = m.Env.PyBytes_FromStringAndSize(m, cq, int32(4177))
	a = m.M
	if j == 0 {
		c = cq
		d = z
		e = 0
		goto a
	}
	an = j + 16
	cr = 0
	cs = cr
	bk = cr
aE:
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+364224+bk))))
	Y = cs
	aS = gC | 65280
	L = bk + 1
aF:
	if aS&1 == 0 {
		goto aG
	}
	gD = m.G1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD+364224+L))))
	*(*uint8)(unsafe.Add(a, uint32(an+Y))) = uint8(gE)
	ct = 1
	aU = Y + ct
	aV = L + ct
aH:
	if 4177 <= uint32(aU) {
		goto aI
	}
	if aS&512 == 0 {
		cs = aU
		bk = aV
		goto aE
	}
	Y = aU
	aS = int32(uint32(aS) >> 1)
	L = aV
	goto aF
aI:
	if aV != 2890 {
		goto aJ
	}
	bp = 0
	bq = bp
	aW = bp
	br = bp
aK:
	gI = m.G1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI+363440+aW))))
	cx = gJ & 127
	cy = 0
	aX = m.Env.PyUnicode_DecodeUTF8(m, an+bq, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	if aX == cy {
		aY = aX
		goto p
	}
	if uint32(br) < 45 {
		aY = aX
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = gK
p:
	if aY != 0 {
		goto aL
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	f8 = 0
	goto o
aG:
	cu = L + 2
	gF = m.G1
	cv = gF + 364224 + L
	cw = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	bl = cw & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(cv+1))))
	if cw <= -1 {
		goto aM
	}
	bm = cu
	aT = ao
	bn = bl
r:
	bo = aT + 3
	if bo == 0 {
		goto aN
	}
	base.MemoryCopy(m, an+Y, an+(Y-(bn+aT))+-3, bo)
aN:
	aU = bo + Y
	aV = bm
	goto aH
aM:
	if !(base.I32_extend8_s(ao) < 0) {
		bm = cu
		aT = ao & 31
		bn = ao<<2&384 + bl
		goto r
	}
	gG = m.G1
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+364224+L+2))))
	bm = L + 3
	aT = gH
	bn = ao<<7&16256 + bl
	goto r
s:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = f7
	goto e
aJ:
	k6 = m.G1
	k7 = m.G6
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	m.Env.PyErr_SetString(m, k8, k6+67512)
	a = m.M
	b3 = 1
	f4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if f4 <= 1073741823 {
		goto aO
	}
	c = 0
	d = b3
	e = 0
	goto a
aP:
	bs = cB
	aZ = -68
aQ:
	cD = m.G1
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(cD+364144+aZ+68))))
	cE = gM & 2047
	cF = m.Env.PyBytes_FromStringAndSize(m, an+bs, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD+911732+aZ+976))) = cF
	if cF != 0 {
		goto aR
	}
	bt = 1
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if cG <= 1073741823 {
		goto aS
	}
	c = 0
	d = bt
	e = 0
	goto a
aL:
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(gL+911732+aW+212))) = aY
	cB = bq + cx
	cC = br + 1
	if cC != 174 {
		bq = cB
		aW = aW + 4
		br = cC
		goto aK
	}
	goto aP
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto t
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bu = 212
aU:
	bv = 1
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN+911732+bu)))
	gP = m.Env.PyObject_Hash(m, gO)
	a = m.M
	if gP == -1 {
		w = bv
		goto e
	}
	cM = bu + 4
	if cM != 976 {
		bu = cM
		goto aU
	}
	cN = 0
	gQ = m.G1
	cO = m.Env.PyLong_FromLong(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[81]))) = cO
	if cO != 0 {
		goto aV
	}
	c = cN
	d = bv
	e = 0
	goto a
aR:
	cJ = aZ + 4
	if cJ != 0 {
		bs = bs + cE
		aZ = cJ
		goto aQ
	}
	goto aT
aS:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	cI = 0
	if cH == cI {
		f7 = bt
		goto s
	}
	c = cI
	d = bt
	e = 0
	goto a
aV:
	gR = m.G1
	cP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[82]))) = cP
	if cP == 0 {
		w = bv
		goto e
	}
	a0 = 1
	gS = m.G1
	cQ = m.Env.PyLong_FromLong(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[83]))) = cQ
	if cQ == 0 {
		w = a0
		goto e
	}
	gT = m.G1
	cR = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[84]))) = cR
	if cR == 0 {
		w = a0
		goto e
	}
	gU = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[85]))) = cS
	if cS == 0 {
		w = a0
		goto e
	}
	bw = 0
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV != 0 {
		q = bw
		goto d
	}
	gW = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gW
	cT = 1
	ap = m.Env.PyTuple_Pack(m, cT, b)
	a = m.M
	if ap == 0 {
		goto aW
	}
	cU = m.G1
	cV = Fn4181(m, 0, cU+737760, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[86]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		cY = cV
		goto aX
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[86])))
	cY = gY
aX:
	if cY != 0 {
		goto u
	}
aW:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto u
	}
	c = bw
	d = cT
	e = 1
	goto a
d:
	f3 = 1
	c = q
	d = f3
	e = f3
	goto a
u:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 != 0 {
		q = bw
		goto d
	}
	bx = m.G1
	cZ = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[86])))
	c0 = Fn4181(m, g1, bx+737848, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[87]))) = c0
	if c0 != 0 {
		goto aZ
	}
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 != 0 {
		q = cZ
		goto d
	}
aZ:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[88])))
	if g4 == 0 {
		goto a0
	}
	c1 = 0
	by = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[74])))
	g6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[89])))
	g7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[90])))
	g8 = m.Env.PyObject_SetAttr(m, g5, g6, g7)
	a = m.M
	if g8 < c1 {
		q = c1
		goto d
	}
a0:
	bz = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bz == 0 {
		goto v
	}
	g9 = m.G1
	ha = m.Env.PyDict_GetItemString(m, bz, g9+3648)
	a = m.M
	if ha != 0 {
		goto a1
	}
	c2 = 0
	c3 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[74])))
	hc = m.Env.PyDict_SetItemString(m, bz, c3+3648, hb)
	a = m.M
	if hc < c2 {
		q = c2
		goto d
	}
a1:
	c4 = 0
	hd = Fn4182(m)
	a = m.M
	if hd < c4 {
		q = c4
		goto d
	}
	c5 = 0
	he = Fn4183(m)
	a = m.M
	if he < c5 {
		q = c5
		goto d
	}
	c6 = 0
	hf = Fn4184(m)
	a = m.M
	if hf < c6 {
		q = c6
		goto d
	}
	c7 = 0
	hg = Fn4185(m)
	a = m.M
	if hg < c7 {
		q = c7
		goto d
	}
	c8 = 0
	c9 = 1
	hh = Fn4186(m)
	a = m.M
	if c8 <= hh {
		goto a2
	}
	c = c8
	d = 1
	e = c9
	goto a
v:
	f2 = 1
	c = 0
	d = f2
	e = f2
	goto a
a2:
	bA = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[91])))
	N = Fn4187(m, hj, bA, bA)
	a = m.M
	if N == 0 {
		c = bA
		d = 10
		e = c9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	da = 0
	db = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[75])))
	hl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[91])))
	hm = m.Env.PyDict_SetItem(m, hk, hl, N)
	a = m.M
	if !(da <= hm) {
		aK = da
		aL = 10
		aM = N
		aN = 1
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dc {
		goto w
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = de
	df = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hn
	dg = 1
	ho = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[93])))
	O = Fn4187(m, ho, b+64, dg)
	a = m.M
	if O == 0 {
		c = de
		d = 11
		e = dg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	hp = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[92])))
	Z = Fn4188(m, O, dh)
	a = m.M
	if Z == 0 {
		aK = 0
		aL = 11
		aM = O
		aN = 1
		goto n
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[75])))
	hs = m.Env.PyDict_SetItem(m, hr, dh, Z)
	a = m.M
	if !(0 <= hs) {
		c = Z
		d = 11
		e = 1
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < di {
		goto x
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	if dj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dl
	if dl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	a1 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hw
	aa = Fn4189(m, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	if aa == 0 {
		k = 13
		l = 1
		goto c
	}
	bB = 0
	dm = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[75])))
	hy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[98])))
	hz = m.Env.PyDict_SetItem(m, hx, hy, aa)
	a = m.M
	if !(bB <= hz) {
		c = bB
		d = 13
		e = 1
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[94])))
	hA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[99])))
	f = Fn4190(m, dq, dq, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if f == 0 {
		k = 15
		l = 1
		goto c
	}
	g = 1
	dr = 17
	aq = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[100])))
	hC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[94])))
	hD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[75])))
	hE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[101])))
	r = Fn4191(m, aq+737520, hB, hC, hD, hE)
	a = m.M
	if r == 0 {
		c = bB
		d = dr
		e = g
		goto a
	}
	hF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	hG = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bC
	ds = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ds {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ds + 1
a3:
	hH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G11
	hJ = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[103])))
	if hH != hI {
		goto a4
	}
	hK = m.Env.PyDict_SetItem(m, f, dt, r)
	a = m.M
	du = hK
a5:
	if 0 <= du {
		goto a6
	}
	c = r
	d = dr
	e = g
	goto a
a4:
	hL = m.Env.PyObject_SetItem(m, f, dt, r)
	a = m.M
	du = hL
	goto a5
a6:
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		goto A
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dw
	if dw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	ar = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[104])))
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[94])))
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[75])))
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[105])))
	P = Fn4191(m, ar+737536, hM, hN, hO, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	bE = 66
	if P == bD {
		c = bD
		d = bE
		e = g
		goto a
	}
	hQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[106])))
	Q = Fn4192(m, hS, b+68, -2147483647)
	a = m.M
	Fn4179(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	dx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dx {
		goto B
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dy
	if dy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	if Q == dz {
		h = bE
		i = g
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hU = m.G11
	hV = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[107])))
	if hT != hU {
		goto a7
	}
	hW = m.Env.PyDict_SetItem(m, f, dA, Q)
	a = m.M
	dB = hW
a8:
	if dB < 0 {
		c = Q
		d = bE
		e = g
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dC {
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dD
	if dD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	dE = 70
	as = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[108])))
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[109])))
	A = Fn4191(m, as+737552, hY, hZ, h0, h1)
	a = m.M
	if A == 0 {
		h = dE
		i = g
		goto b
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h4 = m.G11
	h5 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[110])))
	if h3 != h4 {
		goto a9
	}
	h6 = m.Env.PyDict_SetItem(m, f, dF, A)
	a = m.M
	dG = h6
ba:
	if dG < 0 {
		c = A
		d = dE
		e = g
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto D
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	dJ = 76
	at = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[111])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[94])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[75])))
	ib = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[112])))
	s = Fn4191(m, at+737568, h8, h9, ia, ib)
	a = m.M
	if s == 0 {
		h = dJ
		i = g
		goto b
	}
	ic = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	id = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = bG
	dK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dK + 1
bb:
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ig = m.G11
	ih = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[114])))
	if ie != ig {
		goto bc
	}
	ii = m.Env.PyDict_SetItem(m, f, dL, s)
	a = m.M
	dM = ii
bd:
	if dM < 0 {
		c = s
		d = dJ
		e = g
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto E
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	if dO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	dP = 90
	au = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[115])))
	il = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[94])))
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[75])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[116])))
	B = Fn4191(m, au+737584, ik, il, im, in)
	a = m.M
	if B == 0 {
		h = dP
		i = g
		goto b
	}
	io = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iq = m.G11
	ir = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[117])))
	if ip != iq {
		goto be
	}
	is = m.Env.PyDict_SetItem(m, f, dQ, B)
	a = m.M
	dR = is
bf:
	if dR < 0 {
		c = B
		d = dP
		e = g
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dT
	if dT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	dU = 99
	av = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[118])))
	iv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[94])))
	iw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[75])))
	ix = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[119])))
	C = Fn4191(m, av+737600, iu, iv, iw, ix)
	a = m.M
	if C == 0 {
		h = dU
		i = g
		goto b
	}
	iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iA = m.G11
	iB = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[120])))
	if iz != iA {
		goto bg
	}
	iC = m.Env.PyDict_SetItem(m, f, dV, C)
	a = m.M
	dW = iC
bh:
	if dW < 0 {
		c = C
		d = dU
		e = g
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	dZ = 131
	aw = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[121])))
	iF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[94])))
	iG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[75])))
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[122])))
	D = Fn4191(m, aw+737616, iE, iF, iG, iH)
	a = m.M
	if D == 0 {
		h = dZ
		i = g
		goto b
	}
	iI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iK = m.G11
	iL = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[123])))
	if iJ != iK {
		goto bi
	}
	iM = m.Env.PyDict_SetItem(m, f, d0, D)
	a = m.M
	d1 = iM
bj:
	if d1 < 0 {
		c = D
		d = dZ
		e = g
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	d4 = 277
	ax = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[124])))
	iP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[94])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[75])))
	iR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[125])))
	E = Fn4191(m, ax+737632, iO, iP, iQ, iR)
	a = m.M
	if E == 0 {
		h = d4
		i = g
		goto b
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iU = m.G11
	iV = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[126])))
	if iT != iU {
		goto bk
	}
	iW = m.Env.PyDict_SetItem(m, f, d5, E)
	a = m.M
	d6 = iW
bl:
	if d6 < 0 {
		c = E
		d = d4
		e = g
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto I
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	d9 = 287
	ay = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[127])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[75])))
	i1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[128])))
	t = Fn4191(m, ay+737648, iY, iZ, i0, i1)
	a = m.M
	if t == 0 {
		h = d9
		i = g
		goto b
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	i3 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = bH
	ea = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ea {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ea + 1
bm:
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i5 = m.G11
	i6 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[130])))
	if i4 != i5 {
		goto bn
	}
	i7 = m.Env.PyDict_SetItem(m, f, eb, t)
	a = m.M
	ec = i7
bo:
	if ec < 0 {
		c = t
		d = d9
		e = g
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto J
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	ef = 295
	az = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[131])))
	ja = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[94])))
	jb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[75])))
	jc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	F = Fn4191(m, az+737664, i9, ja, jb, jc)
	a = m.M
	if F == 0 {
		h = ef
		i = g
		goto b
	}
	jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jf = m.G11
	jg = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[133])))
	if je != jf {
		goto bp
	}
	jh = m.Env.PyDict_SetItem(m, f, eg, F)
	a = m.M
	eh = jh
bq:
	if eh < 0 {
		c = F
		d = ef
		e = g
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ei {
		goto K
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ej
	if ej != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	ek = 298
	aA = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[134])))
	jk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	jl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[75])))
	jm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[135])))
	G = Fn4191(m, aA+737680, jj, jk, jl, jm)
	a = m.M
	if G == 0 {
		h = ek
		i = g
		goto b
	}
	jn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jp = m.G11
	jq = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[136])))
	if jo != jp {
		goto br
	}
	jr = m.Env.PyDict_SetItem(m, f, el, G)
	a = m.M
	em = jr
bs:
	if em < 0 {
		c = G
		d = ek
		e = g
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	ep = 15
	eq = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[94])))
	ju = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[78])))
	R = Fn4193(m, jt, ju, f)
	a = m.M
	if R == 0 {
		h = ep
		i = g
		goto b
	}
	jv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	er = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[75])))
	jx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[94])))
	jy = m.Env.PyDict_SetItem(m, jw, jx, R)
	a = m.M
	if jy < 0 {
		c = R
		d = ep
		e = g
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < es {
		goto M
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = et
	if et != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		goto N
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	if ev != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	aB = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[95])))
	jA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[94])))
	jB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[75])))
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[137])))
	H = Fn4191(m, aB+737696, jz, jA, jB, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	if H != 0 {
		goto bt
	}
	k = 304
	l = 1
	goto c
g:
	am = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if am == 0 {
		goto v
	}
	fY = 0
	fZ = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[75])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[138])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, am)
	a = m.M
	if k5 < fY {
		q = fY
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f0 {
		x = b
		goto f
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f1
	if f1 != 0 {
		x = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	x = b
	goto f
bu:
	Fn4179(m, bY)
	a = m.M
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	Fn4179(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	Fn4179(m, b0)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4203(m, a4, k0, k1, k2)
	a = m.M
	goto g
b:
	c = 0
	d = h
	e = i
	goto a
a7:
	hX = m.Env.PyObject_SetItem(m, f, dA, Q)
	a = m.M
	dB = hX
	goto a8
a9:
	h7 = m.Env.PyObject_SetItem(m, f, dF, A)
	a = m.M
	dG = h7
	goto ba
bc:
	ij = m.Env.PyObject_SetItem(m, f, dL, s)
	a = m.M
	dM = ij
	goto bd
be:
	it = m.Env.PyObject_SetItem(m, f, dQ, B)
	a = m.M
	dR = it
	goto bf
bg:
	iD = m.Env.PyObject_SetItem(m, f, dV, C)
	a = m.M
	dW = iD
	goto bh
bi:
	iN = m.Env.PyObject_SetItem(m, f, d0, D)
	a = m.M
	d1 = iN
	goto bj
bk:
	iX = m.Env.PyObject_SetItem(m, f, d5, E)
	a = m.M
	d6 = iX
	goto bl
bn:
	i8 = m.Env.PyObject_SetItem(m, f, eb, t)
	a = m.M
	ec = i8
	goto bo
bp:
	ji = m.Env.PyObject_SetItem(m, f, eg, F)
	a = m.M
	eh = ji
	goto bq
br:
	js = m.Env.PyObject_SetItem(m, f, el, G)
	a = m.M
	em = js
	goto bs
bt:
	jD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	jE = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = bI
	ew = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ew {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ew + 1
bv:
	ex = 0
	ey = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[75])))
	jG = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[95])))
	jH = m.Env.PyDict_SetItem(m, jF, jG, H)
	a = m.M
	if !(ex <= jH) {
		c = ex
		d = 304
		e = 1
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ez {
		goto O
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eA
	if eA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	aC = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[97])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[94])))
	jK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[75])))
	jL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[140])))
	S = Fn4191(m, aC+737712, jI, jJ, jK, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	if S == 0 {
		k = 315
		l = 1
		goto c
	}
	jM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eB = 0
	eC = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[75])))
	jO = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[97])))
	jP = m.Env.PyDict_SetItem(m, jN, jO, S)
	a = m.M
	if !(eB <= jP) {
		c = eB
		d = 315
		e = 1
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eD {
		goto P
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eE
	if eE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	aD = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[96])))
	jR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
	jS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
	jT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[141])))
	T = Fn4191(m, aD+737728, jQ, jR, jS, jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	if T == 0 {
		k = 320
		l = 1
		goto c
	}
	jU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	eF = 0
	eG = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[75])))
	jW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[96])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, T)
	a = m.M
	if !(eF <= jX) {
		c = eF
		d = 320
		e = 1
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eH {
		goto Q
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eI
	if eI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	aE = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[142])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[94])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[75])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[143])))
	U = Fn4191(m, aE+737744, jY, jZ, j0, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	if U == 0 {
		k = 341
		l = 1
		goto c
	}
	j2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	eJ = 0
	eK = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[75])))
	j4 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[142])))
	j5 = m.Env.PyDict_SetItem(m, j3, j4, U)
	a = m.M
	if !(eJ <= j5) {
		c = eJ
		d = 341
		e = 1
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eL {
		goto R
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eM
	if eM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[89])))
	ab = Fn4194(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	if ab == 0 {
		k = 345
		l = 1
		goto c
	}
	eN = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[90])))
	eO = Fn4195(m, ab, j9)
	a = m.M
	if !(eN <= eO) {
		c = eN
		d = 345
		e = 1
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto S
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eR
	if eO == eR {
		goto g
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[91])))
	I = Fn4194(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	if I == 0 {
		k = 346
		l = 1
		goto c
	}
	kc = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[144])))
	kd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if eT == 0 {
		goto bw
	}
	ke = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, I, eS)
	a = m.M
	V = ke
bx:
	if V != 0 {
		goto by
	}
	h = 346
	i = 1
	goto b
bw:
	kf = m.Env.PyObject_GetAttr(m, I, eS)
	a = m.M
	V = kf
	goto bx
by:
	eU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eU {
		goto T
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eV
	if eV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	eW = m.Env.PyObject_Size(m, V)
	a = m.M
	if eW == -1 {
		ba = V
		bb = 346
		bc = 1
		goto ax
	}
	eX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eX {
		goto U
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eY
	if eY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	bJ = 1
	if eW != bJ {
		goto bz
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[142])))
	ac = Fn4194(m, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	if ac != 0 {
		goto bA
	}
	k = 347
	l = 1
	goto c
bz:
	a3 = 349
	bP = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[91])))
	J = Fn4194(m, kl)
	a = m.M
	if J == bP {
		c = bP
		d = a3
		e = bJ
		goto a
	}
	km = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[144])))
	kn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if e8 == 0 {
		goto bB
	}
	ko = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, J, e7)
	a = m.M
	W = ko
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	if W != 0 {
		goto bD
	}
	c = J
	d = a3
	e = bJ
	goto a
bA:
	bL = 1
	bM = 347
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[94])))
	aF = Fn4194(m, kj)
	a = m.M
	if aF == 0 {
		c = bK
		d = bM
		e = bL
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = Fn4192(m, aF, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	eZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eZ {
		goto V
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e0
	if e0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
V:
	if ad == 0 {
		c = bK
		d = bM
		e = bL
		goto a
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	a2 = Fn4192(m, ac, b+68, -2147483647)
	a = m.M
	Fn4179(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e1 {
		goto W
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e2
	if e2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	if a2 == bO {
		c = bO
		d = bM
		e = bL
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e5 {
		goto g
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e6
	if e6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
bB:
	kp = m.Env.PyObject_GetAttr(m, J, e7)
	a = m.M
	W = kp
	goto bC
bD:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto Y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	o = 1
	ae = Fn4196(m, W, o)
	a = m.M
	if ae == 0 {
		c = bP
		d = a3
		e = o
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto Z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	fd = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[75])))
	kr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[145])))
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	ks = m.Env.PyDict_SetItem(m, kq, kr, ae)
	a = m.M
	if !(fe <= ks) {
		c = ae
		d = a3
		e = o
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto aa
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fg
	if fg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[145])))
	af = Fn4194(m, ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = 350
	if af == bQ {
		c = bQ
		d = ag
		e = o
		goto a
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	p = Fn4192(m, kw, b+68, -2147483647)
	a = m.M
	Fn4179(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	fh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fj
	if p == fj {
		h = ag
		i = o
		goto b
	}
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[147])))
	n = Fn4197(m, p, ky)
	a = m.M
	if n == 0 {
		c = p
		d = ag
		e = o
		goto a
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[148])))
	ah = Fn4197(m, p, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	if ah == fk {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = Fn4192(m, ah, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	fl = 0
	Fn4179(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fm {
		goto ad
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fo
	if K == fo {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	fp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fp {
		goto ae
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fq
	if fq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4198(m, a4, b+48, b+44, b+40)
	a = m.M
	fr = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[75])))
	kC = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[149])))
	kD = m.Env.PyDict_SetItem(m, kB, kC, K)
	a = m.M
	if 0 <= kD {
		goto bE
	}
	a7 = K
	a8 = 350
	a9 = 0
k:
	fM = 0
	fN = a7
	fO = a8
	fP = a9
bF:
	bS = fM
	bT = 0
	bU = fN
	bV = fO
	bW = fP
af:
	Fn4179(m, bT)
	a = m.M
	bX = 0
	Fn4179(m, bX)
	a = m.M
	Fn4179(m, bU)
	a = m.M
	Fn4179(m, bW)
	a = m.M
	Fn4179(m, bX)
	a = m.M
	Fn4179(m, bS)
	a = m.M
	fQ = m.G1
	Fn4200(m, fQ+3648, bV, fQ+784)
	a = m.M
	Fn4201(m, a4, b+60, b+56, b+52)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	aJ = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aJ == bX {
		goto l
	}
	v = Fn4199(m, n, aJ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fR {
		goto ag
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fS
	if fS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fT {
		goto ah
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fU
	if fU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ah:
	if v == 0 {
		goto l
	}
	kR = m.G9
	if v == kR {
		goto ai
	}
	kS = m.G10
	if v == kS {
		goto ai
	}
	kT = m.G5
	if v != kT {
		goto bG
	}
ai:
	kU = m.G9
	b1 = base.B2i32(v == kU)
bH:
	fV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fV {
		goto aj
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fW
	if fW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	if b1 < 0 {
		goto l
	}
	if b1 != 0 {
		goto bu
	}
	kW = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4202(m, kW, bY, bZ, b0)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
l:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4203(m, a4, kX, kY, kZ)
	a = m.M
	h = 350
	i = o
	goto b
ac:
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		c = p
		d = ag
		e = o
		goto a
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	if fL != 0 {
		c = p
		d = ag
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = p
	d = ag
	e = o
	goto a
bE:
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto ak
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	ai = 351
	a5 = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[142])))
	u = Fn4194(m, kF)
	a = m.M
	if u == 0 {
		a7 = a5
		a8 = ai
		a9 = 0
		goto k
	}
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[94])))
	X = Fn4194(m, kH)
	a = m.M
	if X == 0 {
		a7 = a5
		a8 = ai
		a9 = u
		goto k
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[149])))
	aj = Fn4194(m, kJ)
	a = m.M
	if aj == 0 {
		fM = X
		fN = a5
		fO = ai
		fP = u
		goto bF
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[145])))
	aG = Fn4194(m, kL)
	a = m.M
	if aG == 0 {
		bS = X
		bT = aj
		bU = a5
		bV = ai
		bW = u
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = Fn4192(m, X, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	fu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fu {
		goto al
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fv
	if fv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	fw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fw {
		goto am
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fx
	if fx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	fy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fy {
		goto an
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fz
	if fz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if ak == 0 {
		a7 = 0
		a8 = ai
		a9 = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	aH = Fn4192(m, u, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fA {
		goto ao
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB
	if fB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	if aH == al {
		bS = al
		bT = al
		bU = al
		bV = ai
		bW = al
		goto af
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fE {
		goto aq
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fF
	if fF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aq:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	kM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4179(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	kN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4179(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	kO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4179(m, kO)
	a = m.M
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[150])))
	aI = Fn4199(m, n, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	fG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fG {
		goto ar
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fH
	if fH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	if aI == 0 {
		c = a6
		d = 350
		e = o
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fI {
		goto as
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fJ
	if fJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto g
bG:
	kV = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	b1 = kV
	goto bH
aO:
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f5
	f6 = 0
	if f5 == f6 {
		f7 = b3
		goto s
	}
	c = f6
	d = b3
	e = 0
	goto a
ay:
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		x = b
		goto f
	}
	le = m.G1
	lf = m.G3
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	m.Env.PyErr_SetString(m, lg, le+3643)
	a = m.M
	x = b
	goto f
aA:
	gn = 0
	goto aB
}
func Fn4633(m *base.Module, l0 int32) int32 {
	a := m.M
	var gN, b, gO, b6, gP, gQ, gR, b7, b8, bm, bD, b9, ca, cb, cc, cd int32
	var ce, bE, gS, gT, gU, gV, bF, cf, bG, cg, gW, ch, bH, gX, ci, gY int32
	var cj, ck, cl, cm, bI, cn, co, bJ, bK, bn, bL, cp, gZ, cq, cr, bo int32
	var g0, bp, g1, cs, ct, bM, bq, bN, g2, cu, cv, cw, bO, cx, bP, g3 int32
	var g4, g5, cy, g6, cz, aO, cA, cB, cC, cD, g7, g8, cE, g9, ha, bQ int32
	var hb, cF, hc, hd, he, bR, hf, hg, hh, hi, bS, hj, hk, cG, hl, hm int32
	var i, bT, hn, ho, hp, hq, br, hr, hs, S, cH, ht, hu, hv, cI, cJ int32
	var cK, hw, cL, hx, T, bU, hy, cM, cN, cO, hz, G, hA, H, cP, hB int32
	var hC, U, cQ, hD, hE, hF, cR, cS, cT, cU, hG, j, cV, hH, hI, cW int32
	var cX, hJ, hK, hL, cY, cZ, hM, hN, k, hO, c0, hP, c1, hQ, hR, l int32
	var c2, c3, hS, hT, V, c4, aP, hU, hV, hW, hX, W, hY, hZ, h0, bs int32
	var c5, c6, c7, c8, c9, da, db, dc, h1, h2, n, h3, dd, h4, de, h5 int32
	var h6, o, df, dg, dh, h7, h8, X, di, aQ, h9, ia, ib, ic, Y, id int32
	var ie, ig, bt, dj, dk, dl, dm, dn, do, dp, dq, ih, ii, Z, dr, ij int32
	var ik, ds, dt, du, h, il, im, p, in, dv, io, dw, ip, iq, q, dx int32
	var dy, dz, ir, is, aa, dA, dB, aR, it, iu, iv, iw, ab, ix, iy, iz int32
	var bu, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aS, iA, iB, iC, iD, I int32
	var iE, dL, iF, iG, iH, dM, dN, dO, aT, iI, iJ, iK, iL, J, iM, dP int32
	var iN, iO, iP, dQ, dR, dS, aU, iQ, iR, iS, iT, K, iU, dT, iV, iW int32
	var iX, dU, dV, iY, iZ, L, dW, dX, i0, i1, r, dY, i2, dZ, i3, d0 int32
	var i4, i5, ac, d1, d2, ad, d3, d4, d5, d6, d7, bv, d8, i6, i7, ae int32
	var i8, af, d9, ea, eb, ec, ed, ee, i9, ja, jb, ef, eg, jc, jd, N int32
	var je, jf, s, jg, eh, jh, ei, ji, jj, ag, ej, ek, el, ah, em, en int32
	var eo, ep, eq, aV, jk, jl, jm, jn, ai, bV, bW, bX, er, jo, aj, es int32
	var et, eu, ev, ew, ex, jp, jq, jr, ey, ez, js, jt, ak, eA, ju, jv int32
	var eB, eC, eD, aW, jw, jx, O, jy, jz, t, jA, eE, jB, eF, jC, jD int32
	var al, eG, eH, am, eI, eJ, eK, eL, aX, jE, jF, jG, jH, an, jI, ao int32
	var eM, eN, eO, eP, eQ, eR, jJ, jK, jL, eS, eT, jM, jN, ap, eU, jO int32
	var jP, eV, eW, eX, aY, jQ, jR, P, eY, eZ, jS, jT, u, jU, e0, jV int32
	var e1, jW, jX, aq, e2, e3, ar, e4, e5, e6, e7, e8, aZ, jY, jZ, j0 int32
	var j1, as, j2, at, e9, fa, fb, fc, fd, fe, j3, j4, j5, ff, fg, j6 int32
	var j7, au, fh, j8, j9, fi, fj, fk, a0, ka, kb, Q, kc, kd, v, fl int32
	var ke, fm, kf, fn, kg, kh, av, fo, fp, fq, aw, fr, fs, ft, fu, fv int32
	var a1, ki, kj, kk, kl, ax, km, ay, fw, fx, fy, fz, fA, fB, kn, ko int32
	var kp, fC, fD, kq, kr, az, fE, ks, kt, fF, fG, fH, bw, ku, kv, R int32
	var fI, fJ, kw, kx, w, bY, bZ, b0, fK, ky, fL, kz, fM, kA, kB, aA int32
	var fN, fO, aB, fP, fQ, fR, fS, fT, a2, kC, kD, kE, kF, aC, kG, aD int32
	var fU, fV, fW, fX, fY, fZ, kH, kI, kJ, f0, f1, f2, f3, b1, kK, f4 int32
	var kL, kM, f5, f6, f7, f8, f9, b2, kN, ga, kO, kP, gb, aE, gc, gd int32
	var kQ, kR, kS, ge, gf, x, y, z, A, B, gg, gh, gi, gj, gk, e int32
	var f, g, gl, gm, gn, aF, aG, aH, aI, bx, by, bz, bA, bB, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, aJ, aK, aL, aM, aN, a3, a4, a5, a6 int32
	var a7, gy, gz, a8, a9, ba, bb, C, D, E, F, gA, gB, bc, bd, be int32
	var bf, bg, bh, gC, gD, bi, bj, gE, bk, bl, b3, gF, gG, gH, c, d int32
	var kT, gI, kU, kV, b4, gJ, bC, kW, gK, gL, kX, kY, kZ, k0, k1, k2 int32
	var gM, b5 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gW, hY, id, ix, iE, iM, iU, i8, jo, jI, j2, km, kG
	gN = m.G0
	b = gN - 256
	m.G0 = b
	gO = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[151])))
	if b6 == 0 {
		goto aK
	}
	if b6 != l0 {
		goto aL
	}
	b5 = 0
u:
	m.G0 = b + 256
	return b5
aK:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b7 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7 + 1
aM:
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[151]))) = l0
	bm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[152]))) = bm
	bD = 0
	if bm != 0 {
		goto aN
	}
	c = bD
	d = 1
a:
	kT = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[151])))
	if gI == 0 {
		goto aO
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[152])))
	if c^1|base.B2i32(kV == 0) != 0 {
		bC = gI
		goto aP
	}
	b4 = m.G1
	Fn4645(m, b4+44114, d, b4+2242)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[151])))
	if gJ == 0 {
		goto d
	}
	bC = gJ
aP:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[151]))) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gK {
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gL
	if gL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
d:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[151])))
	if k2 != 0 {
		goto aQ
	}
	gM = -1
aR:
	b5 = gM
	goto u
aL:
	gP = m.G1
	gQ = m.G6
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m.Env.PyErr_SetString(m, gR, gP+102276)
	a = m.M
	b5 = -1
	goto u
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b9 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b9 + 1
aS:
	ca = m.G1
	cb = m.Env.PyImport_AddModuleRef(m, ca+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[153]))) = cb
	if cb == 0 {
		c = bD
		d = 1
		goto a
	}
	cc = m.G1
	cd = m.Env.PyImport_AddModuleRef(m, cc+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[154]))) = cd
	if cd == 0 {
		c = bD
		d = 1
		goto a
	}
	ce = 0
	bE = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[151])))
	gT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[153])))
	gU = m.Env.PyObject_SetAttrString(m, gS, bE+84169, gT)
	a = m.M
	if !(ce <= gU) {
		c = ce
		d = 1
		goto a
	}
	gV = m.G7
	bF = *(*int32)(unsafe.Add(a, uint32(gV)))
	if bF&-65536 == 51314688 {
		goto aT
	}
	cf = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bF) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bF)>>(uint(cf)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG + 44119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG + 46433
	cg = b + 48
	gW = m.Env.PyOS_snprintf(m, cg, int32(200), bG+68343, b+cf)
	a = m.M
	ch = 1
	bH = 0
	gX = m.Env.PyErr_WarnEx(m, bH, cg, ch)
	a = m.M
	if gX < bH {
		c = bH
		d = ch
		goto a
	}
aT:
	ci = 0
	gY = m.G1
	cj = m.Env.PyTuple_New(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[155]))) = cj
	if cj == 0 {
		c = ci
		d = 1
		goto a
	}
	ck = 0
	cl = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, cl+104833, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[156]))) = cm
	if cm == 0 {
		c = ck
		d = 1
		goto a
	}
	bI = 0
	cn = m.G1
	co = m.Env.PyUnicode_FromStringAndSize(m, cn+104833, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[157]))) = co
	if co == bI {
		c = bI
		d = 1
		goto a
	}
	bJ = 0
	bK = bJ
	bn = bJ
	bL = bJ
aU:
	cp = m.G1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp+394800+bn))))
	cq = gZ & 63
	cr = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, cp+395168+bK, cq, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	if bo == cr {
		bp = bo
		goto v
	}
	if uint32(bL) < 7 {
		bp = bo
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = g0
v:
	if bp != 0 {
		goto aV
	}
	c = 0
	d = 1
	goto a
aW:
	bM = cs
	bq = -56
aX:
	bN = m.G1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN+395104+bq+56))))
	cu = g2 & 63
	cv = m.Env.PyBytes_FromStringAndSize(m, bN+395168+bM, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN+916180+bq+508))) = cv
	cw = 1
	bO = 0
	if cv == bO {
		c = bO
		d = cw
		goto a
	}
	cx = bq + 4
	if cx != 0 {
		bM = bM + cu
		bq = cx
		goto aX
	}
	bP = 156
aY:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+916180+bP)))
	g5 = m.Env.PyObject_Hash(m, g4)
	a = m.M
	if g5 == -1 {
		c = bO
		d = cw
		goto a
	}
	cy = bP + 4
	if cy != 508 {
		bP = cy
		goto aY
	}
	g6 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	cz = 1
	aO = m.Env.PyTuple_Pack(m, cz, b)
	a = m.M
	if aO == 0 {
		goto aZ
	}
	cA = m.G1
	cB = Fn4634(m, 0, cA+744352, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[158]))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cC {
		cE = cB
		goto a0
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cD
	if cD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a1:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[158])))
	cE = g8
a0:
	if cE != 0 {
		goto w
	}
aZ:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto w
	}
	c = cz
	d = 1
	goto a
aV:
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g1+916180+bn+156))) = bp
	cs = bK + cq
	ct = bL + 1
	if ct != 74 {
		bK = cs
		bn = bn + 4
		bL = ct
		goto aU
	}
	goto aW
w:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha != 0 {
		goto c
	}
	bQ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[158])))
	cF = Fn4634(m, hb, bQ+744440, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[159]))) = cF
	if cF != 0 {
		goto a2
	}
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc != 0 {
		goto c
	}
a2:
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[160])))
	if he == 0 {
		goto a3
	}
	bR = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[151])))
	hg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[161])))
	hh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[162])))
	hi = m.Env.PyObject_SetAttr(m, hf, hg, hh)
	a = m.M
	if hi < 0 {
		goto c
	}
a3:
	bS = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bS == 0 {
		goto c
	}
	hj = m.G1
	hk = m.Env.PyDict_GetItemString(m, bS, hj+44119)
	a = m.M
	if hk != 0 {
		goto a4
	}
	cG = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[151])))
	hm = m.Env.PyDict_SetItemString(m, bS, cG+44119, hl)
	a = m.M
	if hm < 0 {
		goto c
	}
a4:
	i = m.G1
	bT = m.G11
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166]))) = i + 916616
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167]))) = i + 916552
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168]))) = i + 916536
	hn = Fn4635(m)
	a = m.M
	if hn < 0 {
		goto c
	}
	ho = Fn4636(m)
	a = m.M
	if ho < 0 {
		goto c
	}
	hp = Fn4637(m)
	a = m.M
	if hp < 0 {
		goto c
	}
	hq = Fn4638(m)
	a = m.M
	if hq < 0 {
		goto c
	}
	br = 0
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[169])))
	S = Fn4639(m, hs, br, br)
	a = m.M
	if S == br {
		goto c
	}
	cH = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[152])))
	hu = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[169])))
	hv = m.Env.PyDict_SetItem(m, ht, hu, S)
	a = m.M
	if hv < 0 {
		gj = S
		gk = br
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		goto y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	cK = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hw
	cL = 1
	hx = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[169])))
	T = Fn4639(m, hx, b+48, cL)
	a = m.M
	if T != 0 {
		goto a5
	}
	c = cL
	d = 2
	goto a
c:
	gH = 1
	c = gH
	d = gH
	goto a
q:
	b3 = 1
	gF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gF {
		c = b3
		d = bk
		goto a
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gG
	if gG != 0 {
		c = b3
		d = bk
		goto a
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	c = b3
	d = bk
	goto a
z:
	c = 1
	d = gE
	goto a
i:
	if bj != 0 {
		bk = bi
		bl = bj
		goto q
	}
	gE = bi
	goto z
r:
	gC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gC {
		bi = bf
		bj = bh
		goto i
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gD
	if gD != 0 {
		bi = bf
		bj = bh
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	bi = bf
	bj = bh
	goto i
j:
	if bd == 0 {
		bi = bc
		bj = be
		goto i
	}
	bf = bc
	bg = bd
	bh = be
	goto r
e:
	gA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gA {
		bc = C
		bd = E
		be = F
		goto j
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gB
	if gB != 0 {
		bc = C
		bd = E
		be = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bc = C
	bd = E
	be = F
	goto j
k:
	if a9 == 0 {
		bc = a8
		bd = ba
		be = bb
		goto j
	}
	C = a8
	D = a9
	E = ba
	F = bb
	goto e
s:
	gy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gy {
		a8 = a3
		a9 = a4
		ba = a5
		bb = a7
		goto k
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gz
	if gz != 0 {
		a8 = a3
		a9 = a4
		ba = a5
		bb = a7
		goto k
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	a8 = a3
	a9 = a4
	ba = a5
	bb = a7
	goto k
g:
	if aM == 0 {
		a8 = aJ
		a9 = aK
		ba = aL
		bb = aN
		goto k
	}
	a3 = aJ
	a4 = aK
	a5 = aL
	a6 = aM
	a7 = aN
	goto s
A:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	aJ = gt
	aK = gu
	aL = gv
	aM = gw
	aN = gx
	goto g
B:
	gp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gp {
		aJ = by
		aK = bz
		aL = 0
		aM = bA
		aN = bB
		goto g
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gq
	gr = 0
	if gq != 0 {
		aJ = by
		aK = bz
		aL = gr
		aM = bA
		aN = bB
		goto g
	}
	gs = bx
	gt = by
	gu = bz
	gv = gr
	gw = bA
	gx = bB
	goto A
f:
	bx = aF
	by = aG
	bz = aH
	bA = aI
	bB = 0
	goto B
b:
	gl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gl {
		goto C
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gm
	if gm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		gE = g
		goto z
	}
	gn = 0
	aF = f
	aG = g
	aH = gn
	aI = gn
	goto f
x:
	e = gj
	f = gk
	g = 1
	goto b
a5:
	bU = 0
	hy = Fn4640(m, T)
	a = m.M
	if !(bU <= hy) {
		e = T
		f = bU
		g = 2
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	cO = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hz
	G = 1
	hA = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[172])))
	H = Fn4639(m, hA, b+48, G)
	a = m.M
	if H == 0 {
		c = G
		d = 3
		goto a
	}
	cP = 3
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[171])))
	U = Fn4641(m, H, hC)
	a = m.M
	if U == 0 {
		e = H
		f = bU
		g = cP
		goto b
	}
	cQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[152])))
	hE = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[173])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, U)
	a = m.M
	if !(0 <= hF) {
		e = H
		f = U
		g = cP
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	hG = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[152])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		cW = j
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cV + 1
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[152])))
	cW = hI
a6:
	cX = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[174])))
	hL = m.Env.PyDict_SetItem(m, cW, hK, j)
	a = m.M
	if !(cX <= hL) {
		e = j
		f = cX
		g = 5
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[173])))
	k = Fn4642(m, hN)
	a = m.M
	if k == 0 {
		c = G
		d = 7
		goto a
	}
	hO = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[175])))
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if c1 == 0 {
		goto a7
	}
	hQ = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, k, c0)
	a = m.M
	l = hQ
a8:
	if l != 0 {
		goto a9
	}
	bV = k
	bW = 7
	bX = 0
H:
	er = 0
	x = bV
	y = bW
	z = er
	A = bX
	B = er
h:
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if gg <= 1073741823 {
		goto ba
	}
	aJ = y
	aK = z
	aL = A
	aM = B
	aN = 0
	goto g
a7:
	hR = m.Env.PyObject_GetAttr(m, k, c0)
	a = m.M
	l = hR
	goto a8
l:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[174])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[151])))
	kK = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(kK)+76))
	if f4 == 0 {
		goto bb
	}
	kL = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, b1, f3, 0)
	a = m.M
	f5 = kL
bc:
	f6 = 94
	f7 = 1
	if f5 < 0 {
		c = f7
		d = f6
		goto a
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[176])))
	b2 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[151])))
	kN = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kN)+76))
	if ga == 0 {
		goto bd
	}
	kO = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, b2, f9, 0)
	a = m.M
	gb = kO
be:
	if gb < 0 {
		c = f7
		d = f6
		goto a
	}
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		goto c
	}
	gc = 0
	gd = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[152])))
	kR = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[177])))
	kS = m.Env.PyDict_SetItem(m, kQ, kR, aE)
	a = m.M
	if kS < gc {
		gj = aE
		gk = gc
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ge {
		goto d
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gf
	if gf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto d
bf:
	ky = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[178])))
	kz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if fM == 0 {
		goto bg
	}
	kA = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, w, fL)
	a = m.M
	aA = kA
bh:
	if aA != 0 {
		goto bi
	}
	a3 = fI
	a4 = fJ
	a5 = 0
	a6 = R
	a7 = w
	goto s
t:
	fK = 0
	a3 = bY
	a4 = bZ
	a5 = fK
	a6 = b0
	a7 = fK
	goto s
bj:
	jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aj = Fn4644(m, ah, b+52, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	eu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	if aj != 0 {
		goto bk
	}
	c = h
	d = 62
	goto a
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto K
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[161])))
	V = Fn4642(m, hT)
	a = m.M
	if V == 0 {
		bY = 8
		bZ = 0
		b0 = l
		goto t
	}
	c4 = 0
	aP = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[179])))
	hV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[180])))
	hW = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[152])))
	hX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[181])))
	W = Fn4643(m, aP+744160, hU, c4, hV, hW, hX)
	a = m.M
	if W == 0 {
		x = V
		y = 9
		z = 0
		A = c4
		B = l
		goto h
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	bs = Fn4644(m, l, b+48|4, -2147483645)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto L
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		goto M
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c8
	if c8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if bs == 0 {
		c = G
		d = 7
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
O:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[173])))
	n = Fn4642(m, h2)
	a = m.M
	if n == 0 {
		c = G
		d = 14
		goto a
	}
	h3 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[175])))
	h4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if de == 0 {
		goto bl
	}
	h5 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	o = h5
bm:
	if o != 0 {
		goto bn
	}
	df = 0
	C = 14
	D = n
	E = df
	F = df
	goto e
bl:
	h6 = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	o = h6
	goto bm
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[161])))
	X = Fn4642(m, h8)
	a = m.M
	if X == 0 {
		bV = o
		bW = 15
		bX = 0
		goto H
	}
	di = 0
	aQ = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[179])))
	ia = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[180])))
	ib = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[152])))
	ic = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[183])))
	Y = Fn4643(m, aQ+744176, h9, di, ia, ib, ic)
	a = m.M
	if Y == 0 {
		x = o
		y = 16
		z = X
		A = di
		B = 0
		goto h
	}
	id = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bt = Fn4644(m, o, b+48|4, -2147483645)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	dl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dl {
		goto R
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dm
	if dm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto S
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	if bt == 0 {
		c = G
		d = 14
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
T:
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[174])))
	Z = Fn4642(m, ii)
	a = m.M
	if Z == 0 {
		c = G
		d = 18
		goto a
	}
	dr = 0
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[185])))
	ds = m.Env.PySequence_Contains(m, Z, ik)
	a = m.M
	if !(dr <= ds) {
		e = Z
		f = dr
		g = 18
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dt {
		goto U
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = du
	if du != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	h = 1
	if ds != h {
		goto m
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[173])))
	p = Fn4642(m, im)
	a = m.M
	if p != 0 {
		goto bo
	}
	c = h
	d = 19
	goto a
m:
	dK = 0
	aS = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[186])))
	iB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[180])))
	iC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[152])))
	iD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[187])))
	I = Fn4643(m, aS+744208, iA, dK, iB, iC, iD)
	a = m.M
	if I != 0 {
		goto bp
	}
	c = h
	d = 24
	goto a
bo:
	in = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[175])))
	io = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dw == 0 {
		goto bq
	}
	ip = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, p, dv)
	a = m.M
	q = ip
br:
	if q != 0 {
		goto bs
	}
	dx = 0
	aF = p
	aG = 19
	aH = dx
	aI = dx
	goto f
bq:
	iq = m.Env.PyObject_GetAttr(m, p, dv)
	a = m.M
	q = iq
	goto br
bs:
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto V
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dz
	if dz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[161])))
	aa = Fn4642(m, is)
	a = m.M
	if aa == 0 {
		dA = 0
		C = 20
		D = q
		E = dA
		F = dA
		goto e
	}
	dB = 0
	aR = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[179])))
	iu = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[180])))
	iv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[152])))
	iw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[188])))
	ab = Fn4643(m, aR+744192, it, dB, iu, iv, iw)
	a = m.M
	if ab == 0 {
		aF = aa
		aG = 21
		aH = q
		aI = dB
		goto f
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	bu = Fn4644(m, q, b+48|4, -2147483645)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto X
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF
	if dF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto Y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if bu == 0 {
		c = h
		d = 19
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto m
bp:
	iE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	dL = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[152])))
	iG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[186])))
	iH = m.Env.PyDict_SetItem(m, iF, iG, I)
	a = m.M
	if !(0 <= iH) {
		e = I
		f = dK
		g = 24
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto Z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	dO = 0
	aT = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[190])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[180])))
	iK = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[152])))
	iL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[191])))
	J = Fn4643(m, aT+744224, iI, dO, iJ, iK, iL)
	a = m.M
	if J == 0 {
		c = h
		d = 36
		goto a
	}
	iM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dP = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[152])))
	iO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[190])))
	iP = m.Env.PyDict_SetItem(m, iN, iO, J)
	a = m.M
	if !(0 <= iP) {
		e = J
		f = dO
		g = 36
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		goto aa
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	dS = 0
	aU = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[176])))
	iR = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[180])))
	iS = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[152])))
	iT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[192])))
	K = Fn4643(m, aU+744240, iQ, dS, iR, iS, iT)
	a = m.M
	if K == 0 {
		c = h
		d = 50
		goto a
	}
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	dT = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[152])))
	iW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[176])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, K)
	a = m.M
	if !(0 <= iX) {
		e = K
		f = dS
		g = 50
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dU {
		goto ab
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dV
	if dV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[176])))
	L = Fn4642(m, iZ)
	a = m.M
	if L == 0 {
		c = h
		d = 56
		goto a
	}
	dW = 0
	dX = 56
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[169])))
	r = Fn4642(m, i1)
	a = m.M
	if r == 0 {
		dY = 0
		x = L
		y = dX
		z = dW
		A = dY
		B = dY
		goto h
	}
	i2 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[180])))
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if d0 == 0 {
		goto bt
	}
	i4 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, r, dZ)
	a = m.M
	ac = i4
bu:
	if ac != 0 {
		goto bv
	}
	x = L
	y = dX
	z = dW
	A = r
	B = 0
	goto h
bt:
	i5 = m.Env.PyObject_GetAttr(m, r, dZ)
	a = m.M
	ac = i5
	goto bu
bv:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = Fn4644(m, L, b+52, -2147483647)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d3 {
		goto ad
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d4
	if d4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto ae
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if ad == 0 {
		c = h
		d = 56
		goto a
	}
	d7 = 0
	bv = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[180])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[152])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[193])))
	ae = Fn4643(m, bv+744256, d8, d7, d8, i6, i7)
	a = m.M
	if ae == 0 {
		bY = 56
		bZ = d7
		b0 = ad
		goto t
	}
	i8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	af = Fn4644(m, ad, b+52, -2147483647)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d9 {
		goto af
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ea
	if ea != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
af:
	eb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eb {
		goto ag
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ec
	if ec != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	if af == 0 {
		c = h
		d = 56
		goto a
	}
	ed = 0
	ee = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[152])))
	ja = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[180])))
	jb = m.Env.PyDict_SetItem(m, i9, ja, af)
	a = m.M
	if !(ed <= jb) {
		e = af
		f = ed
		g = 56
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[176])))
	N = Fn4642(m, jd)
	a = m.M
	if N == 0 {
		c = h
		d = 62
		goto a
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[169])))
	s = Fn4642(m, jf)
	a = m.M
	if s == 0 {
		bk = 62
		bl = N
		goto q
	}
	jg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[194])))
	jh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	if ei == 0 {
		goto bw
	}
	ji = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, s, eh)
	a = m.M
	ag = ji
bx:
	if ag != 0 {
		goto by
	}
	ej = 0
	bx = s
	by = 62
	bz = ej
	bA = ej
	bB = N
	goto B
bw:
	jj = m.Env.PyObject_GetAttr(m, s, eh)
	a = m.M
	ag = jj
	goto bx
by:
	ek = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ek {
		goto ai
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	if el != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = Fn4644(m, N, b+52, -2147483647)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < em {
		goto aj
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = en
	if en != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto ak
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ep
	if ep != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	if ah == 0 {
		c = h
		d = 62
		goto a
	}
	eq = 0
	aV = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[194])))
	jl = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[180])))
	jm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[152])))
	jn = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[195])))
	ai = Fn4643(m, aV+744272, jk, eq, jl, jm, jn)
	a = m.M
	if ai != 0 {
		goto bj
	}
	bV = ah
	bW = 62
	bX = eq
	goto H
bk:
	ew = 0
	ex = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[152])))
	jq = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[194])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, aj)
	a = m.M
	if !(ew <= jr) {
		e = aj
		f = ew
		g = 62
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ey {
		goto al
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ez
	if ez != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[174])))
	ak = Fn4642(m, jt)
	a = m.M
	if ak == 0 {
		c = h
		d = 68
		goto a
	}
	eA = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[185])))
	eB = m.Env.PySequence_Contains(m, ak, jv)
	a = m.M
	if !(eA <= eB) {
		e = ak
		f = eA
		g = 68
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	aW = 1
	if eB != aW {
		goto n
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[176])))
	O = Fn4642(m, jx)
	a = m.M
	if O != 0 {
		goto bz
	}
	c = aW
	d = 69
	goto a
n:
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[174])))
	ap = Fn4642(m, jN)
	a = m.M
	if ap != 0 {
		goto bA
	}
	c = aW
	d = 75
	goto a
bz:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[169])))
	t = Fn4642(m, jz)
	a = m.M
	if t == 0 {
		bf = 69
		bg = O
		bh = 0
		goto r
	}
	jA = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[185])))
	jB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eF == 0 {
		goto bB
	}
	jC = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, t, eE)
	a = m.M
	al = jC
bC:
	if al != 0 {
		goto bD
	}
	C = 69
	D = t
	E = O
	F = 0
	goto e
bB:
	jD = m.Env.PyObject_GetAttr(m, t, eE)
	a = m.M
	al = jD
	goto bC
bD:
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = Fn4644(m, O, b+52, -2147483647)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eI {
		goto ao
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ
	if eJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	eK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eK {
		goto ap
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eL
	if eL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	if am == 0 {
		c = aW
		d = 69
		goto a
	}
	aX = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[185])))
	jF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[180])))
	jG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[152])))
	jH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[196])))
	an = Fn4643(m, aX+744288, jE, 0, jF, jG, jH)
	a = m.M
	if an == 0 {
		bk = 69
		bl = am
		goto q
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ao = Fn4644(m, am, b+52, -2147483647)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eM {
		goto aq
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eN
	if eN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aq:
	eO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ar:
	if ao == 0 {
		c = aW
		d = 69
		goto a
	}
	eQ = 0
	eR = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[152])))
	jK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[185])))
	jL = m.Env.PyDict_SetItem(m, jJ, jK, ao)
	a = m.M
	if !(eQ <= jL) {
		e = ao
		f = eQ
		g = 69
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eS {
		goto n
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eT
	if eT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto n
bA:
	eU = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[197])))
	eV = m.Env.PySequence_Contains(m, ap, jP)
	a = m.M
	if !(eU <= eV) {
		e = ap
		f = eU
		g = 75
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eW {
		goto as
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eX
	if eX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	aY = 1
	if eV != aY {
		goto o
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[176])))
	P = Fn4642(m, jR)
	a = m.M
	if P != 0 {
		goto bE
	}
	c = aY
	d = 76
	goto a
o:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[174])))
	au = Fn4642(m, j7)
	a = m.M
	if au != 0 {
		goto bF
	}
	c = aY
	d = 81
	goto a
bE:
	eY = 76
	eZ = 0
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[169])))
	u = Fn4642(m, jT)
	a = m.M
	if u == 0 {
		aF = P
		aG = eY
		aH = eZ
		aI = 0
		goto f
	}
	jU = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[197])))
	jV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if e1 == 0 {
		goto bG
	}
	jW = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, u, e0)
	a = m.M
	aq = jW
bH:
	if aq == 0 {
		aF = P
		aG = eY
		aH = eZ
		aI = u
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto at
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = Fn4644(m, P, b+52, -2147483647)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e4 {
		goto au
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e5
	if e5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
au:
	e6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e6 {
		goto av
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e7
	if e7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if ar != 0 {
		goto bI
	}
	c = aY
	d = 76
	goto a
bG:
	jX = m.Env.PyObject_GetAttr(m, u, e0)
	a = m.M
	aq = jX
	goto bH
bI:
	e8 = 0
	aZ = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[197])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[180])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[152])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[198])))
	as = Fn4643(m, aZ+744304, jY, e8, jZ, j0, j1)
	a = m.M
	if as == 0 {
		bf = 76
		bg = ar
		bh = e8
		goto r
	}
	j2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	at = Fn4644(m, ar, b+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto aw
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fa
	if fa != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fb {
		goto ax
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fc
	if fc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	if at == 0 {
		c = aY
		d = 76
		goto a
	}
	fd = 0
	fe = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[152])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[197])))
	j5 = m.Env.PyDict_SetItem(m, j3, j4, at)
	a = m.M
	if !(fd <= j5) {
		e = at
		f = fd
		g = 76
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto o
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto o
bF:
	fh = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[199])))
	fi = m.Env.PySequence_Contains(m, au, j9)
	a = m.M
	if !(fh <= fi) {
		e = au
		f = fh
		g = 81
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	a0 = 1
	if fi != a0 {
		goto p
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[176])))
	Q = Fn4642(m, kb)
	a = m.M
	if Q != 0 {
		goto bJ
	}
	c = a0
	d = 82
	goto a
p:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[174])))
	az = Fn4642(m, kr)
	a = m.M
	if az != 0 {
		goto bK
	}
	c = a0
	d = 88
	goto a
bJ:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[169])))
	v = Fn4642(m, kd)
	a = m.M
	if v == 0 {
		fl = 0
		C = 82
		D = Q
		E = fl
		F = fl
		goto e
	}
	ke = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[199])))
	kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fn == 0 {
		goto bL
	}
	kg = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, v, fm)
	a = m.M
	av = kg
bM:
	if av != 0 {
		goto bN
	}
	fo = 0
	x = v
	y = 82
	z = Q
	A = fo
	B = fo
	goto h
bL:
	kh = m.Env.PyObject_GetAttr(m, v, fm)
	a = m.M
	av = kh
	goto bM
bN:
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fp {
		goto az
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	if fq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = Fn4644(m, Q, b+52, -2147483647)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fr {
		goto aA
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fs
	if fs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aA:
	ft = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	if aw == 0 {
		c = a0
		d = 82
		goto a
	}
	fv = 0
	a1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[199])))
	kj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[180])))
	kk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[152])))
	kl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[200])))
	ax = Fn4643(m, a1+744320, ki, fv, kj, kk, kl)
	a = m.M
	if ax == 0 {
		aF = aw
		aG = 82
		aH = 0
		aI = fv
		goto f
	}
	km = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ay = Fn4644(m, aw, b+52, -2147483647)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fw {
		goto aC
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fx
	if fx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aC:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fy {
		goto aD
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fz
	if fz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	if ay == 0 {
		c = a0
		d = 82
		goto a
	}
	fA = 0
	fB = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[152])))
	ko = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[199])))
	kp = m.Env.PyDict_SetItem(m, kn, ko, ay)
	a = m.M
	if !(fA <= kp) {
		e = ay
		f = fA
		g = 82
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fC {
		goto p
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fD
	if fD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto p
bK:
	fE = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[178])))
	fF = m.Env.PySequence_Contains(m, az, kt)
	a = m.M
	if !(fE <= fF) {
		e = az
		f = fE
		g = 88
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fG {
		goto aE
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fH
	if fH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	bw = 1
	if fF != bw {
		goto l
	}
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[176])))
	R = Fn4642(m, kv)
	a = m.M
	if R == 0 {
		c = bw
		d = 89
		goto a
	}
	fI = 89
	fJ = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[169])))
	w = Fn4642(m, kx)
	a = m.M
	if w != 0 {
		goto bf
	}
	bY = fI
	bZ = fJ
	b0 = R
	goto t
bg:
	kB = m.Env.PyObject_GetAttr(m, w, fL)
	a = m.M
	aA = kB
	goto bh
bi:
	fN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fN {
		goto aF
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fO
	if fO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = Fn4644(m, R, b+52, -2147483647)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		goto aG
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		goto aH
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	if aB == 0 {
		c = bw
		d = 89
		goto a
	}
	fT = 0
	a2 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[178])))
	kD = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[180])))
	kE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[152])))
	kF = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[201])))
	aC = Fn4643(m, a2+744336, kC, fT, kD, kE, kF)
	a = m.M
	if aC == 0 {
		C = 89
		D = aB
		E = 0
		F = fT
		goto e
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aD = Fn4644(m, aB, b+52, -2147483647)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fU {
		goto aI
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fV
	if fV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aI:
	fW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fW {
		goto aJ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fX
	if fX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	if aD == 0 {
		c = bw
		d = 89
		goto a
	}
	fY = 0
	fZ = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[152])))
	kI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[178])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aD)
	a = m.M
	if !(fY <= kJ) {
		e = aD
		f = fY
		g = 89
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto l
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto l
bb:
	kM = m.Env.PyObject_SetAttr(m, b1, f3, int32(0))
	a = m.M
	f5 = kM
	goto bc
bd:
	kP = m.Env.PyObject_SetAttr(m, b2, f9, int32(0))
	a = m.M
	gb = kP
	goto be
ba:
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	gi = 0
	if gh != 0 {
		aJ = y
		aK = z
		aL = A
		aM = B
		aN = gi
		goto g
	}
	gs = x
	gt = y
	gu = z
	gv = A
	gw = B
	gx = gi
	goto A
aO:
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX != 0 {
		goto d
	}
	kY = m.G1
	kZ = m.G3
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	m.Env.PyErr_SetString(m, k0, kY+44114)
	a = m.M
	goto d
aQ:
	gM = 0
	goto aR
}
func Fn6046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cl, jU, b, c, jV, dd, de, eb, jW, jX, ay, cm, jY, jZ, j0, cn int32
	var ec, j, h, df, j1, j2, ed, ee, co, j3, j4, j5, ef, eg, eh, j6 int32
	var j7, ei, ej, j8, j9, ek, T, ka, kb, el, az, kc, kd, ke, kf, em int32
	var kg, kh, en, eo, g, ki, ep, kj, eq, kk, kl, U, km, kn, ko, er int32
	var es, et, d, eu, ev, kp, ew, kq, ex, kr, ks, V, kt, ku, kv, ey int32
	var ez, as, e, eA, eB, kw, eC, kx, eD, ky, kz, W, kA, kB, kC, eE int32
	var eF, eG, eH, eI, eJ, cp, f, eK, eL, kD, kE, eM, kF, eN, kG, kH int32
	var k, kI, eO, eP, kJ, kK, dg, p, eQ, eR, kL, eS, eT, kM, kN, eU int32
	var eV, cq, eW, kO, dh, cr, eX, kP, eY, di, eZ, e0, bl, kQ, kR, kS int32
	var kT, kU, dj, kV, e1, e2, e3, kW, kX, kY, kZ, cs, e4, ct, e5, dk int32
	var e6, e7, e8, e9, dl, bm, bn, bo, fa, fb, k0, t, fc, fd, fe, k1 int32
	var k2, cu, aA, ff, k3, aP, k4, bp, fg, k5, k6, k7, fh, fi, fj, fk int32
	var fl, fm, fn, aB, s, l, fo, fp, k8, fq, k9, fr, la, lb, lc, ld int32
	var le, fs, ft, fu, fv, lf, lg, fw, fx, fy, lh, li, fz, K, fA, fB int32
	var lj, lk, ll, lm, fC, fD, fE, fF, fG, aC, ln, dm, aD, lo, fH, dn int32
	var fI, do, fJ, lp, aE, u, v, fK, lq, dp, lr, bq, fL, fM, ls, lt int32
	var lu, fN, L, lv, fO, lw, fP, lx, ly, X, cv, fQ, lz, lA, br, bs int32
	var fR, fS, dq, dr, fT, fU, at, aF, cw, cx, fV, cy, fW, fX, fY, fZ int32
	var f0, f1, ds, lB, f2, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM int32
	var cz, f3, bt, lN, bu, cA, aG, au, lO, f4, lP, lQ, lR, lS, lT, dt int32
	var f5, du, f6, lU, f7, dv, f8, lV, lW, dw, lX, cB, f9, cC, ga, gb int32
	var gc, cD, gd, ge, gf, gg, dx, gh, gi, bv, Y, gj, lY, lZ, l4, gk int32
	var gl, bw, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, av, aw, gx, cE int32
	var gy, gz, gA, gB, gC, gD, gE, gF, w, gG, cF, dy, dz, dA, gH, dB int32
	var gI, q, gJ, l5, gK, l6, l7, l8, l9, bx, dC, gL, gM, ma, gN, mb int32
	var mc, md, me, mf, gO, mg, gP, mh, by, gQ, mi, gR, gS, gT, gU, gV int32
	var gW, gX, dD, cG, gY, gZ, mj, g0, mk, g1, ml, mm, Z, mn, g2, mo int32
	var g3, dE, mp, mq, dF, g4, mr, ms, mt, mu, g5, g6, aQ, g7, g8, dG int32
	var cH, g9, ha, hb, hc, hd, dH, dI, dJ, dK, x, o, i, he, hf, hg int32
	var mv, dL, mw, hh, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, N int32
	var mI, mJ, aR, hi, hj, cI, cJ, hk, hl, hm, hn, n, mK, ho, mL, dM int32
	var mM, hp, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, O, mY, mZ int32
	var aS, hq, hr, cK, dN, hs, ht, hu, hv, r, dO, m0, hw, m1, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, cL, P, dP, nc, hx, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, nm, nn, cM, aa, no, np, hy, nq, nr, hz int32
	var hA, hB, hC, hD, cN, hE, hF, hG, hH, hI, hJ, aT, bz, ns, nt, nu int32
	var aH, aI, aJ, aK, aL, aM, aN, nv, hK, nw, hL, nx, ny, ab, nz, hM int32
	var nA, hN, nB, nC, ac, hO, hP, hQ, Q, nD, hR, nE, hS, nF, nG, hT int32
	var nH, nI, nJ, nK, hU, R, hV, hW, hX, hY, hZ, h0, dQ, nL, nM, bA int32
	var h1, h2, nN, nO, h3, h4, h5, h6, h7, bB, cO, cP, dR, h8, h9, cQ int32
	var dS, dT, ia, ib, nP, nQ, nR, nS, nT, ic, id, S, dU, dV, dW, cR int32
	var ie, ig, ih, ii, ij, ik, il, im, in, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, i7, i8, i9, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, ja, jb, ax, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, jc, jd, ea, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, je, jf, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, aO, c3, jg, jh, ji, b7, b8, b9, jj, jk, jl, jm, jn, c4 int32
	var c5, c6, c7, c8, c9, jo, jp, jq, jr, js, jt, ju, jv, y, z, A int32
	var B, C, D, E, F, G, H, I, J, jw, ca, da, db, cb, cc, cd int32
	var ce, cf, cg, ch, ci, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, dc, jN, jO, jP, jQ, jR, jS, jT, cj, ck int32
	var nU int64
	_, _, _, _, _ = j0, j5, kT, kY, nT
	cl = 0
	jU = m.G0
	b = jU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == cl {
		cj = b
		ck = cl
		goto j
	}
	jV = m.G1
	nU = *(*int64)(unsafe.Add(a, uint32(jV)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nU
	if l3 == 0 {
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dd < 0 {
		goto d
	}
	if dd == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co + 63736
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co + 104833
	j3 = m.G12
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, co+104287, b+48)
	a = m.M
d:
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto ae
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jS
	if jS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	jT = m.G1
	Fn5898(m, jT+63707, 120, jT+1745)
	a = m.M
	cj = b
	ck = cl
j:
	m.G0 = cj + 128
	return ck
af:
	if cc == 0 {
		goto x
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jx {
		goto x
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jy
	if jy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
x:
	if cd == 0 {
		goto y
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jz {
		goto y
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jA
	if jA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
y:
	if ce == 0 {
		goto z
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jB {
		goto z
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jC
	if jC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
z:
	if cf == 0 {
		goto A
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jD {
		goto A
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jE
	if jE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
A:
	if cb == 0 {
		goto B
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jF {
		goto B
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jG
	if jG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
B:
	if cg == 0 {
		goto C
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jH {
		goto C
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jI
	if jI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
C:
	if ch == 0 {
		goto D
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jJ {
		goto D
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jK
	if jK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
D:
	if ci == 0 {
		goto E
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jL {
		goto E
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jM
	if jM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
E:
	dc = *(*int32)(unsafe.Add(a, uint32(ca)+100))
	if dc == 0 {
		goto F
	}
	jN = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jN {
		goto F
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = jO
	if jO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
F:
	jP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jP {
		cj = ca
		ck = da
		goto j
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = jQ
	if jQ != 0 {
		cj = ca
		ck = da
		goto j
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	cj = ca
	ck = da
	goto j
a:
	jw = m.G1
	Fn5898(m, jw+63707, D, jw+1745)
	a = m.M
	ca = y
	da = z
	db = A
	cb = B
	cc = C
	cd = E
	ce = F
	cf = G
	cg = H
	ch = I
	ci = J
	goto af
ag:
	jv = 0
	y = b
	z = h
	A = c
	B = jo
	C = jp
	D = jq
	E = jr
	F = js
	G = jt
	H = ju
	I = jv
	J = jv
	goto a
k:
	jo = c4
	jp = c5
	jq = c6
	jr = c7
	js = c8
	jt = c9
	ju = 0
	goto ag
ah:
	jn = 0
	c4 = jn
	c5 = jj
	c6 = jk
	c7 = jl
	c8 = jm
	c9 = jn
	goto k
f:
	jj = b7
	jk = b8
	jl = b9
	jm = 0
	goto ah
bk:
	if ed == 1 {
		goto G
	}
	eh = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[203])))
	ei = m.Env.PyDict_Contains(m, c, j7)
	a = m.M
	if ei < eh {
		ji = eh
		goto ai
	}
	if ei == 1 {
		goto G
	}
	ej = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[204])))
	ek = m.Env.PyDict_Contains(m, c, j9)
	a = m.M
	if ek < ej {
		ji = ej
		goto ai
	}
	if ek == 1 {
		goto G
	}
	T = 0
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[205])))
	el = m.Env.PyDict_Contains(m, c, kb)
	a = m.M
	if el < T {
		y = b
		z = h
		A = c
		B = T
		C = T
		D = df
		E = T
		F = T
		G = T
		H = T
		I = T
		J = T
		goto a
	}
	az = 0
	if el != 1 {
		aH = az
		aI = az
		aJ = az
		aK = az
		aL = az
		aM = az
		aN = az
		goto aj
	}
G:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[204])))
	ke = m.Env.PyDict_Pop(m, c, kd, b+112)
	a = m.M
	if ke != 0 {
		goto bl
	}
	kf = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < em {
		goto bm
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = em + 1
bm:
	kh = m.G5
	g = kh
bn:
	ki = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[205])))
	kj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eq == 0 {
		goto bo
	}
	kk = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, j, ep)
	a = m.M
	U = kk
bp:
	if U != 0 {
		goto bq
	}
	b7 = g
	b8 = 123
	b9 = 0
	goto f
br:
	if ay == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg
	if eg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
H:
	h = 0
	df = 121
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[206])))
	ed = m.Env.PyDict_Contains(m, c, j2)
	a = m.M
	if h <= ed {
		goto bk
	}
	ee = 0
	b7 = ee
	b8 = df
	b9 = ee
	goto f
ac:
	if l2 != 1 {
		goto bj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ec {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ec + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	j = cn
	goto H
ad:
	jW = m.G1
	jX = Fn6017(m, l3, l1+l2<<2, b+112, c, b+100, l2, dd, jW+63736, 1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if jX < 0 {
		goto br
	}
	if l2 != 0 {
		j = ay
		goto H
	}
	if ay != 0 {
		j = ay
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm + 63736
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm + 104833
	jY = m.G12
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, cm+104287, b+80)
	a = m.M
	goto d
bi:
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < eb {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = eb + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	goto ad
ai:
	b7 = ji
	b8 = df
	b9 = 0
	goto f
l:
	if aO == 0 {
		goto I
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jg {
		goto I
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jh
	if jh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	y = cS
	z = cT
	A = cU
	B = cV
	C = cW
	D = cX
	E = cY
	F = cZ
	G = c0
	H = c1
	I = c3
	J = c2
	goto a
m:
	je = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < je {
		cS = a7
		cT = a8
		cU = a9
		cV = ba
		cW = bb
		cX = bd
		cY = be
		cZ = bf
		c0 = bg
		c1 = bh
		c2 = bi
		aO = bj
		c3 = bk
		goto l
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jf
	if jf != 0 {
		cS = a7
		cT = a8
		cU = a9
		cV = ba
		cW = bb
		cX = bd
		cY = be
		cZ = bf
		c0 = bg
		c1 = bh
		c2 = bi
		aO = bj
		c3 = bk
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	cS = a7
	cT = a8
	cU = a9
	cV = ba
	cW = bb
	cX = bd
	cY = be
	cZ = bf
	c0 = bg
	c1 = bh
	c2 = bi
	aO = bj
	c3 = bk
	goto l
g:
	if ax == 0 {
		goto J
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jc {
		goto J
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jd
	if jd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	ea = 0
	if aZ == ea {
		cS = aU
		cT = aV
		cU = aW
		cV = aX
		cW = aY
		cX = a0
		cY = a1
		cZ = a2
		c0 = a3
		c1 = a4
		c2 = ea
		aO = a5
		c3 = a6
		goto l
	}
	a7 = aU
	a8 = aV
	a9 = aW
	ba = aX
	bb = aY
	bc = aZ
	bd = a0
	be = a1
	bf = a2
	bg = a3
	bh = a4
	bi = ea
	bj = a5
	bk = a6
	goto m
c:
	ja = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ja {
		ax = ad
		aU = af
		aV = ag
		aW = ah
		aX = ai
		aY = aj
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		goto g
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jb
	if jb != 0 {
		ax = ad
		aU = af
		aV = ag
		aW = ah
		aX = ai
		aY = aj
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ax = ad
	aU = af
	aV = ag
	aW = ah
	aX = ai
	aY = aj
	aZ = ak
	a0 = al
	a1 = am
	a2 = an
	a3 = ao
	a4 = ap
	a5 = aq
	a6 = ar
	goto g
n:
	if bT == 0 {
		ax = bS
		aU = bU
		aV = bV
		aW = bW
		aX = bX
		aY = bY
		aZ = bZ
		a0 = b0
		a1 = b1
		a2 = b2
		a3 = b3
		a4 = b4
		a5 = b5
		a6 = b6
		goto g
	}
	ad = bS
	ae = bT
	af = bU
	ag = bV
	ah = bW
	ai = bX
	aj = bY
	ak = bZ
	al = b0
	am = b1
	an = b2
	ao = b3
	ap = b4
	aq = b5
	ar = b6
	goto c
ak:
	bS = iV
	bT = iW
	bU = iX
	bV = iY
	bW = iZ
	bX = i0
	bY = i1
	bZ = i9
	b0 = i2
	b1 = i3
	b2 = i4
	b3 = i5
	b4 = i6
	b5 = i7
	b6 = i8
	goto n
al:
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	iV = iU
	iW = iF
	iX = iG
	iY = iH
	iZ = iI
	i0 = iJ
	i1 = iK
	i2 = iL
	i3 = iM
	i4 = iN
	i5 = iO
	i6 = iT
	i7 = iQ
	i8 = iP
	i9 = iS
	goto ak
K:
	iD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if iD <= 1073741823 {
		goto bu
	}
	iV = bC
	iW = bE
	iX = bF
	iY = bG
	iZ = bH
	i0 = bI
	i1 = bJ
	i2 = bL
	i3 = bM
	i4 = bN
	i5 = bO
	i6 = bK
	i7 = bQ
	i8 = bP
	i9 = bR
	goto ak
am:
	iC = 0
	bC = io
	bD = ip
	bE = iq
	bF = ir
	bG = is
	bH = it
	bI = iu
	bJ = iv
	bK = iw
	bL = ix
	bM = iy
	bN = iz
	bO = iA
	bP = iB
	bQ = iC
	bR = iC
	goto K
L:
	io = 0
	ip = dX
	iq = dY
	ir = dZ
	is = d0
	it = d1
	iu = d2
	iv = d3
	iw = d4
	ix = d5
	iy = d6
	iz = d7
	iA = d8
	iB = d9
	goto am
an:
	dX = ie
	dY = 0
	dZ = b
	d0 = h
	d1 = c
	d2 = ig
	d3 = ih
	d4 = ii
	d5 = ij
	d6 = ik
	d7 = il
	d8 = im
	d9 = in
	goto L
M:
	cR = 0
	ad = cR
	ae = p
	af = b
	ag = h
	ah = c
	ai = k
	aj = dU
	ak = dV
	al = dW
	am = d
	an = e
	ao = f
	ap = cR
	aq = cR
	ar = cR
	goto c
N:
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ia {
		goto ao
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ib
	if ib != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	nP = Fn6026(m)
	a = m.M
	if nP != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	nQ = m.G1
	nR = m.G22
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+45284, b+32)
	a = m.M
bv:
	ic = m.G5
	id = 129
	S = 0
	if aA == S {
		ax = cQ
		aU = b
		aV = h
		aW = c
		aX = k
		aY = ic
		aZ = S
		a0 = id
		a1 = d
		a2 = e
		a3 = f
		a4 = S
		a5 = S
		a6 = S
		goto g
	}
	bC = cQ
	bD = aA
	bE = S
	bF = b
	bG = h
	bH = c
	bI = k
	bJ = ic
	bK = S
	bL = id
	bM = d
	bN = e
	bO = f
	bP = S
	bQ = S
	bR = S
	goto K
ap:
	y = b
	z = h
	A = c
	B = k
	C = l
	D = h8
	E = d
	F = e
	G = f
	H = s
	I = h9
	J = 0
	goto a
o:
	dR = 0
	ad = dR
	ae = Z
	af = b
	ag = h
	ah = c
	ai = k
	aj = l
	ak = cO
	al = cP
	am = d
	an = e
	ao = f
	ap = s
	aq = dR
	ar = dR
	goto c
h:
	ad = 0
	ae = ac
	af = b
	ag = h
	ah = c
	ai = aH
	aj = aI
	ak = bB
	al = 152
	am = aJ
	an = aK
	ao = aL
	ap = aM
	aq = 0
	ar = aN
	goto c
bw:
	y = b
	z = h
	A = c
	B = aT
	C = i
	D = 150
	E = d
	F = e
	G = f
	H = o
	I = bz
	J = 0
	goto a
aj:
	nv = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[207])))
	nw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if hL == 0 {
		goto bx
	}
	nx = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, j, hK)
	a = m.M
	ab = nx
by:
	if ab != 0 {
		goto bz
	}
	y = b
	z = h
	A = c
	B = aH
	C = aI
	D = 152
	E = aJ
	F = aK
	G = aL
	H = aM
	I = aN
	J = 0
	goto a
bl:
	en = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if en != 0 {
		g = en
		goto bn
	}
	eo = 0
	b7 = eo
	b8 = 122
	b9 = eo
	goto f
bo:
	kl = m.Env.PyObject_GetAttr(m, j, ep)
	a = m.M
	U = kl
	goto bp
bq:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[205])))
	ko = m.Env.PyDict_Pop(m, c, kn, b+112)
	a = m.M
	if ko != 0 {
		goto bA
	}
	er = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < er {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = er + 1
bB:
	d = U
bC:
	eu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eu {
		goto aq
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ev
	if ev != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	kp = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[206])))
	kq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if ex == 0 {
		goto bD
	}
	kr = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, j, ew)
	a = m.M
	V = kr
bE:
	if V != 0 {
		goto bF
	}
	b7 = g
	b8 = 124
	b9 = d
	goto f
ar:
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		goto as
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	kD = m.G5
	if g != kD {
		goto bG
	}
	kE = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[208])))
	kF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if eN == 0 {
		goto bH
	}
	kG = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, j, eM)
	a = m.M
	k = kG
bI:
	kI = m.G5
	if k != 0 {
		goto bJ
	}
	c4 = 0
	c5 = kI
	c6 = 128
	c7 = d
	c8 = e
	c9 = f
	goto k
at:
	cp = 0
	ie = eG
	ig = cp
	ih = g
	ii = cp
	ij = eH
	ik = eI
	il = eJ
	im = cp
	in = cp
	goto an
bA:
	es = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if es != 0 {
		d = es
		goto bC
	}
	et = 0
	eG = U
	eH = 123
	eI = et
	eJ = et
	goto at
bD:
	ks = m.Env.PyObject_GetAttr(m, j, ew)
	a = m.M
	V = ks
	goto bE
bF:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[206])))
	kv = m.Env.PyDict_Pop(m, c, ku, b+112)
	a = m.M
	if kv != 0 {
		goto bK
	}
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ey + 1
bL:
	e = V
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eA {
		goto au
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eB
	if eB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	kw = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[203])))
	kx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if eD == 0 {
		goto bN
	}
	ky = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, j, eC)
	a = m.M
	W = ky
bO:
	if W != 0 {
		goto bP
	}
	jj = g
	jk = 125
	jl = d
	jm = e
	goto ah
bK:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ez != 0 {
		e = ez
		goto bM
	}
	as = 0
	ad = as
	ae = V
	af = b
	ag = h
	ah = c
	ai = as
	aj = g
	ak = as
	al = 124
	am = d
	an = as
	ao = as
	ap = as
	aq = as
	ar = as
	goto c
bN:
	kz = m.Env.PyObject_GetAttr(m, j, eC)
	a = m.M
	W = kz
	goto bO
bP:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[203])))
	kC = m.Env.PyDict_Pop(m, c, kB, b+112)
	a = m.M
	if kC != 0 {
		goto bQ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eE {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eE + 1
bR:
	f = W
	goto ar
bQ:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eF != 0 {
		f = eF
		goto ar
	}
	eG = W
	eH = 125
	eI = d
	eJ = e
	goto at
b:
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = he + 1
bS:
	if x == 0 {
		goto O
	}
	hf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hf {
		goto O
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hg
	if hg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	mv = m.G5
	if d == mv {
		n = i
		goto p
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G27
	if dL != mw {
		goto bT
	}
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hh {
		N = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hh + 1
	N = d
q:
	if N != 0 {
		goto bU
	}
	jo = i
	jp = i
	jq = 143
	jr = d
	js = e
	jt = f
	ju = o
	goto ag
P:
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	x = dH
	o = dI
	i = dK
	goto b
r:
	gY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gY {
		goto av
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ
	if gZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if cG != 0 {
		goto bV
	}
	x = k
	o = s
	i = l
	goto b
aw:
	dD = 0
	bS = dD
	bT = gS
	bU = b
	bV = h
	bW = c
	bX = gT
	bY = gU
	bZ = dD
	b0 = gV
	b1 = d
	b2 = e
	b3 = f
	b4 = gW
	b5 = dD
	b6 = gX
	goto n
ax:
	if gI != 0 {
		goto bW
	}
	x = k
	o = s
	i = l
	goto b
bG:
	fu = 0
	fv = 133
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[209])))
	fw = m.Env.PySequence_Contains(m, g, lg)
	a = m.M
	if fw < fu {
		c4 = fu
		c5 = g
		c6 = fv
		c7 = d
		c8 = e
		c9 = f
		goto k
	}
	if fw != 1 {
		goto ay
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fx {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fx + 1
bX:
	fy = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	fz = 0
	K = m.Env.PyObject_VectorcallMethod(m, li, b+112, int32(-2147483646), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fA {
		goto az
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fB
	if fB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	if K == 0 {
		c4 = fz
		c5 = g
		c6 = fv
		c7 = d
		c8 = e
		c9 = f
		goto k
	}
	lj = m.G9
	if K == lj {
		goto aA
	}
	lk = m.G10
	if K == lk {
		goto aA
	}
	ll = m.G5
	if K != ll {
		goto bY
	}
aA:
	lm = m.G9
	fE = base.B2i32(K == lm)
bZ:
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		goto aB
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	if fE != 0 {
		goto ay
	}
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	dm = ln
b0:
	aD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aD == 0 {
		goto b1
	}
	lo = m.G5
	if aD != lo {
		goto b2
	}
b1:
	fH = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if fH != 0 {
		dm = fH
		goto b0
	}
	dn = 0
	aE = dn
	u = dn
	v = dn
b3:
	fK = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[212])))
	dp = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[213])))
	lr = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, lq, dp, lr)
	a = m.M
	if bq == 0 {
		goto b4
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fL {
		L = bq
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL + 1
	L = bq
aC:
	lv = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[214])))
	lw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fP == 0 {
		goto b5
	}
	lx = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, L, fO)
	a = m.M
	X = lx
b6:
	cv = *(*int32)(unsafe.Add(a, uint32(L)))
	if X == 0 {
		goto b7
	}
	if 1073741823 < cv {
		goto aD
	}
	fQ = cv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fQ
	if fQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aD:
	lz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	lA = m.G21
	if lz == lA {
		goto b8
	}
	at = 0
	aF = X
	cw = b + 116
	cx = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	fV = 0
	cy = Fn5893(m, aF, cw, cx, fV)
	a = m.M
	if at == fV {
		goto R
	}
	fW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fW {
		goto R
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fX
	if fX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	fY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aE:
	if cy == 0 {
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < f0 {
		goto aF
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = f1
	if f1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lB = m.G27
	if ds != lB {
		goto b9
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		Y = g
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f2 + 1
	Y = g
aG:
	gj = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	l4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gk = 2
	gl = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bw = Fn6024(m, b+112, 3, l4+gk, gl<<25>>31+int32(uint32(gl)>>(uint(gk)%32))&7)
	a = m.M
	if bw == 0 {
		gw = Y
		goto aH
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gm {
		goto aI
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gn
	if gn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		goto aJ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	if gq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aJ:
	if u == 0 {
		goto S
	}
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gr {
		goto S
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gs
	if gs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if aE == 0 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	gv = 0
	if v != 0 {
		goto ca
	}
	x = 0
	o = gv
	i = bw
	goto b
bH:
	kH = m.Env.PyObject_GetAttr(m, j, eM)
	a = m.M
	k = kH
	goto bI
bJ:
	eO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eO {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eO + 1
cb:
	eP = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	dg = 0
	p = m.Env.PyObject_VectorcallMethod(m, kK, b+112, int32(-2147483646), dg)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto aK
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	kL = m.G5
	if p == 0 {
		eS = 0
		y = b
		z = h
		A = c
		B = k
		C = kL
		D = 129
		E = d
		F = e
		G = f
		H = eS
		I = dg
		J = eS
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kM = m.G31
	if eT == kM {
		goto cc
	}
	kN = m.G32
	if eT != kN {
		goto cd
	}
	eU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eU != 3 {
		bl = eU
		goto aL
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eW {
		dh = eV
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eW + 1
	kO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = kO
ce:
	cr = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eX {
		eY = dh
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eX + 1
	kP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eY = kP
cf:
	di = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(di)))
	if eZ <= 1073741823 {
		e7 = cq
		e8 = eZ
		e9 = cr
		dl = di
		goto aM
	}
	bm = cq
	bn = cr
	bo = di
aN:
	fa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fa {
		aB = bm
		s = bn
		l = bo
		goto s
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fb
	if fb == 0 {
		fk = bm
		fl = p
		fm = bn
		fn = bo
		goto aO
	}
	aB = bm
	s = bn
	l = bo
s:
	fo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fo {
		goto aP
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fp
	if fp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aP:
	k8 = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fq {
		goto aQ
	}
	k9 = m.G5
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = fr
	if fr != 0 {
		goto aQ
	}
	la = m.G5
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
aQ:
	lb = m.G9
	if l == lb {
		goto aR
	}
	lc = m.G10
	if l == lc {
		goto aR
	}
	ld = m.G5
	if l != ld {
		goto cg
	}
aR:
	le = m.G9
	gI = base.B2i32(l == le)
	goto ax
aO:
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	aB = fk
	s = fm
	l = fn
	goto s
ch:
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		goto aS
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fe
	if fe != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	aA = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aA != 0 {
		goto ci
	}
	ff = 0
	cQ = ff
	dS = k1 + 21920
	dT = ff
	goto N
aT:
	dU = fc
	dV = 0
	dW = 129
	goto M
cd:
	k0 = m.G5
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto ch
	}
	fc = k0
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(dl))) = e8 + 1
	bm = e7
	bn = e9
	bo = dl
	goto aN
cj:
	cs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < e4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = e4 + 1
ck:
	ct = *(*int32)(unsafe.Add(a, uint32(p)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < e5 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = e5 + 1
cl:
	dk = *(*int32)(unsafe.Add(a, uint32(p)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741824 <= e6 {
		bm = cs
		bn = ct
		bo = dk
		goto aN
	}
	e7 = cs
	e8 = e6
	e9 = ct
	dl = dk
	goto aM
aL:
	if bl < 4 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	kQ = m.G1
	kR = m.G22
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+104371, b)
	a = m.M
	kU = m.G5
	fc = kU
	goto aT
cc:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if e0 == 3 {
		goto cj
	}
	bl = e0
	goto aL
cm:
	dj = 0
	kV = m.G5
	e1 = 129
	if bl < dj {
		dU = kV
		dV = dj
		dW = e1
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bl
	e2 = m.G1
	if bl == 1 {
		goto cn
	}
	e3 = 21920
co:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e2 + e3
	kW = m.G22
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, e2+45284, b+16)
	a = m.M
	kZ = m.G5
	dU = kZ
	dV = dj
	dW = e1
	goto M
cn:
	e3 = 104833
	goto co
ci:
	k3 = m.G1
	aP = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aP == 0 {
		cQ = 0
		dS = k3 + 104833
		dT = 1
		goto N
	}
	k4 = m.G1
	bp = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bp == 0 {
		cQ = aP
		dS = k4 + 21920
		dT = 2
		goto N
	}
	fg = 0
	k5 = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	k6 = Fn6023(m, k5, 3)
	a = m.M
	k7 = m.G5
	if !(fg <= k6) {
		fh = 0
		bC = aP
		bD = aA
		bE = fh
		bF = b
		bG = h
		bH = c
		bI = k
		bJ = k7
		bK = fg
		bL = 129
		bM = d
		bN = e
		bO = f
		bP = fh
		bQ = t
		bR = bp
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fi {
		aB = aA
		s = aP
		l = bp
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fj
	if fj != 0 {
		aB = aA
		s = aP
		l = bp
		goto s
	}
	fk = aA
	fl = t
	fm = aP
	fn = bp
	goto aO
cg:
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fs <= ft {
		gI = ft
		goto ax
	}
	y = b
	z = h
	A = c
	B = k
	C = l
	D = 131
	E = d
	F = e
	G = f
	H = s
	I = 0
	J = fs
	goto a
U:
	x = 0
	o = dB
	i = g
	goto b
ay:
	dB = 0
	goto U
V:
	gH = 0
	gS = dy
	gT = dz
	gU = g
	gV = dA
	gW = gH
	gX = gH
	goto aw
bY:
	fC = 0
	fD = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if fC <= fD {
		fE = fD
		goto bZ
	}
	dy = K
	dz = fC
	dA = 133
	goto V
b2:
	fI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fI {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fI + 1
cp:
	do = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fJ {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fJ + 1
cq:
	lp = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	aE = aD
	u = do
	v = lp
	goto b3
cr:
	gG = gD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gG
	cF = 0
	if gG != 0 {
		x = cF
		o = cF
		i = bw
		goto b
	}
	dH = cF
	dI = cF
	dJ = v
	dK = bw
	goto P
cs:
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		dy = av
		dz = gC
		dA = aw
		goto V
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	w = 0
	if gF == w {
		iF = av
		iG = b
		iH = h
		iI = c
		iJ = w
		iK = g
		iL = aw
		iM = d
		iN = e
		iO = f
		iP = w
		iQ = w
		iR = v
		iS = w
		iT = w
		iU = w
		goto al
	}
	bS = w
	bT = av
	bU = b
	bV = h
	bW = c
	bX = w
	bY = g
	bZ = w
	b0 = aw
	b1 = d
	b2 = e
	b3 = f
	b4 = w
	b5 = w
	b6 = w
	goto n
ca:
	gD = *(*int32)(unsafe.Add(a, uint32(v)))
	if gD <= 1073741823 {
		goto cr
	}
	x = 0
	o = gv
	i = bw
	goto b
i:
	gx = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = aE
	if cE == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
W:
	if u == 0 {
		goto X
	}
	gA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gA {
		goto X
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gB
	if gB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	gC = 0
	if v != 0 {
		goto cs
	}
	dy = av
	dz = gC
	dA = aw
	goto V
aH:
	av = gw
	aw = 139
	goto i
e:
	bt = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	lN = m.G22
	bu = 0
	cA = 135
	if bt == bu {
		av = bu
		aw = cA
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	au = *(*int32)(unsafe.Add(a, uint32(lN)))
	if aG != au {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = 0
	cC = bt
cu:
	ga = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ga {
		goto Y
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gb
	if gb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
Y:
	gc = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	cD = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aE
	if cD == 0 {
		goto Z
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gd {
		goto Z
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ge
	if ge != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
Z:
	if u == 0 {
		goto aa
	}
	gf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gf {
		goto aa
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gg
	if gg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	dx = 0
	if v == dx {
		dB = dx
		goto U
	}
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		dB = dx
		goto U
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	bv = 0
	if gi == bv {
		dH = bv
		dI = bv
		dJ = v
		dK = g
		goto P
	}
	x = bv
	o = bv
	i = g
	goto b
b4:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cv
	}
	ls = m.G16
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fM, lt)
	a = m.M
	if lu == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fN = Fn5901(m, dp)
	a = m.M
	if fN == 0 {
		goto e
	}
	L = fN
	goto aC
b5:
	ly = m.Env.PyObject_GetAttr(m, L, fO)
	a = m.M
	X = ly
	goto b6
b7:
	if 1073741823 < cv {
		goto e
	}
	f3 = cv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f3
	if f3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
b8:
	br = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fR {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fR + 1
cw:
	fS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fS {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fS + 1
cx:
	dq = 2
	dr = b + 112
	fT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fT {
		at = bs
		aF = br
		cw = dr
		cx = dq
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fU
	if fU != 0 {
		at = bs
		aF = br
		cw = dr
		cx = dq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	at = bs
	aF = br
	cw = dr
	cx = dq
	goto Q
b9:
	lC = m.G28
	if ds != lC {
		goto cy
	}
	lD = m.G28
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cz = lF
aU:
	if cz != 0 {
		Y = cz
		goto aG
	}
	gw = 0
	goto aH
cy:
	lG = m.G29
	if ds == lG {
		lH = m.G29
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		cz = lJ
		goto aU
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[218])))
	lM = m.Env.PyObject_Format(m, g, lL)
	a = m.M
	cz = lM
	goto aU
ct:
	lO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(lO)+84))
	if f4&67108864 == 0 {
		goto cz
	}
	lP = Fn6047(m, aG, au)
	a = m.M
	dw = lP
aV:
	if dw == 0 {
		av = bu
		aw = cA
		goto i
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	cB = lX
aW:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = f9
	if cB == f9 {
		goto Y
	}
	cC = cB
	goto cu
cz:
	lQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+84))
	if -1 < lR {
		goto t
	}
	if -1 < f4 {
		goto t
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if lS&1073741824 == 0 {
		goto t
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if lT&64 == 0 {
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if dt == 0 {
		goto cA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if f5 < 1 {
		av = bu
		aw = cA
		goto i
	}
	du = dt + 16
	f6 = f5
cB:
	lU = *(*int32)(unsafe.Add(a, uint32(du)))
	if lU == au {
		cB = bt
		goto aW
	}
	f7 = f6 + -1
	if f7 == 0 {
		av = bu
		aw = cA
		goto i
	}
	du = du + 4
	f6 = f7
	goto cB
t:
	lW = m.Env.PyErr_GivenExceptionMatches(m, aG, au)
	a = m.M
	dw = lW
	goto aV
cA:
	dv = aG
cC:
	if dv == 0 {
		goto cD
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if f8 != au {
		dv = f8
		goto cC
	}
	cB = bt
	goto aW
cD:
	lV = m.G18
	dw = base.B2i32(au == lV)
	goto aV
bW:
	q = Fn6048(m, l, -1, 1)
	a = m.M
	if q == 0 {
		h8 = 131
		h9 = dg
		goto ap
	}
	gJ = 0
	l5 = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[215])))
	if q == gK {
		cG = gJ
		goto r
	}
	l6 = m.G5
	if q == l6 {
		goto aX
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l8 = m.G27
	if l7 != l8 {
		goto cE
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l9 != 1 {
		goto aX
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dC = bx & 32
	gL = int32(uint32(bx)>>2) & 7
	if gL == 1 {
		goto cF
	}
	if gL != 2 {
		goto cG
	}
	if dC == 0 {
		goto cH
	}
	if bx&64 != 0 {
		goto cI
	}
	gM = 28
cJ:
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(q+gM))))
	by = ma
u:
	if by == 93 {
		cG = gJ
		goto r
	}
aX:
	cG = 1
	goto r
cE:
	gQ = 0
	mi = m.Env.PyObject_RichCompare(m, q, gK, int32(3))
	a = m.M
	gR = Fn6033(m, mi)
	a = m.M
	if gQ <= gR {
		cG = gR
		goto r
	}
	gS = q
	gT = k
	gU = l
	gV = 131
	gW = s
	gX = gQ
	goto aw
cG:
	if dC == 0 {
		goto cK
	}
	if bx&64 != 0 {
		goto cL
	}
	gO = 28
cM:
	gP = q + gO
cN:
	mh = *(*int32)(unsafe.Add(a, uint32(gP)))
	by = mh
	goto u
cH:
	me = *(*int32)(unsafe.Add(a, uint32(q)+28))
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(me))))
	by = mf
	goto u
cF:
	if dC == 0 {
		goto cO
	}
	if bx&64 != 0 {
		goto cP
	}
	gN = 28
cQ:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(q+gN))))
	by = mb
	goto u
cI:
	gM = 20
	goto cJ
cO:
	mc = *(*int32)(unsafe.Add(a, uint32(q)+28))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(mc))))
	by = md
	goto u
cP:
	gN = 20
	goto cQ
cK:
	mg = *(*int32)(unsafe.Add(a, uint32(q)+28))
	gP = mg
	goto cN
cL:
	gO = 20
	goto cM
bV:
	mj = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[219])))
	mk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if g1 == 0 {
		goto cR
	}
	ml = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l, g0)
	a = m.M
	Z = ml
cS:
	if Z != 0 {
		goto cT
	}
	h8 = 132
	h9 = 0
	goto ap
cR:
	mm = m.Env.PyObject_GetAttr(m, l, g0)
	a = m.M
	Z = mm
	goto cS
cT:
	mn = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[220])))
	mo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(mo)+64))
	if g3 == 0 {
		goto cU
	}
	dE = 132
	mp = m.G1
	mq = m.Env.Py_EnterRecursiveCall(m, mp+11065)
	a = m.M
	if mq == 0 {
		goto cV
	}
	cO = 0
	cP = dE
	goto o
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g7 {
		goto aZ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g8
	if g8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aZ:
	dG = 0
	cH = Fn6048(m, aQ, dG, dG)
	a = m.M
	if cH != 0 {
		goto cW
	}
	g9 = 0
	a7 = b
	a8 = h
	a9 = c
	ba = k
	bb = l
	bc = aQ
	bd = 132
	be = d
	bf = e
	bg = f
	bh = s
	bi = g9
	bj = dG
	bk = g9
	goto m
cU:
	g5 = 0
	g6 = m.Env.PyObject_Call(m, Z, g2, g5)
	a = m.M
	if g6 != 0 {
		aQ = g6
		goto aY
	}
	cO = g5
	cP = 132
	goto o
cV:
	dF = 0
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, Z, g2, dF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g4 != 0 {
		aQ = g4
		goto aY
	}
	mr = m.Env.PyErr_Occurred(m)
	a = m.M
	if mr != 0 {
		cO = dF
		cP = dE
		goto o
	}
	ms = m.G1
	mt = m.G19
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	m.Env.PyErr_SetString(m, mu, ms+43629)
	a = m.M
	cO = dF
	cP = dE
	goto o
cW:
	ha = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ha {
		goto a0
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hb
	if hb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a0:
	hc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hc {
		x = k
		o = s
		i = cH
		goto b
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hd
	if hd != 0 {
		x = k
		o = s
		i = cH
		goto b
	}
	dH = k
	dI = s
	dJ = l
	dK = cH
	goto P
p:
	mK = m.G5
	if e != mK {
		goto cX
	}
	aT = n
	bz = 0
ab:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[208])))
	nu = m.Env.PyDict_SetItem(m, c, nt, aT)
	a = m.M
	if nu < 0 {
		goto bw
	}
	aH = aT
	aI = i
	aJ = d
	aK = e
	aL = f
	aM = o
	aN = bz
	goto aj
bT:
	mx = m.G28
	if dL == mx {
		my = m.G28
		mz = *(*int32)(unsafe.Add(a, uint32(my)+44))
		mA = m.T0[mz].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		N = mA
		goto q
	}
	mB = m.G29
	if dL == mB {
		mC = m.G29
		mD = *(*int32)(unsafe.Add(a, uint32(mC)+44))
		mE = m.T0[mD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		N = mE
		goto q
	}
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[218])))
	mH = m.Env.PyObject_Format(m, d, mG)
	a = m.M
	N = mH
	goto q
bU:
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[209])))
	aR = m.Env.PyUnicode_Concat(m, mJ, N)
	a = m.M
	if aR == 0 {
		ie = N
		ig = i
		ih = i
		ii = o
		ij = 143
		ik = d
		il = e
		im = f
		in = 0
		goto an
	}
	hi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hi {
		goto a1
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hj
	if hj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a1:
	cI = m.Env.PyNumber_InPlaceAdd(m, i, aR)
	a = m.M
	if cI == 0 {
		cJ = 0
		ad = cJ
		ae = aR
		af = b
		ag = h
		ah = c
		ai = i
		aj = i
		ak = cJ
		al = 143
		am = d
		an = e
		ao = f
		ap = o
		aq = cJ
		ar = cJ
		goto c
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hk {
		goto a2
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hl
	if hl != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a2:
	hm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hm {
		n = cI
		goto p
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hn
	if hn != 0 {
		n = cI
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = cI
	goto p
cX:
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ho {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ho + 1
cY:
	mL = m.G5
	if f == mL {
		r = e
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mM = m.G27
	if dM != mM {
		goto cZ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hp {
		O = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hp + 1
	O = f
w:
	if O != 0 {
		goto c0
	}
	y = b
	z = h
	A = c
	B = n
	C = i
	D = 147
	E = d
	F = e
	G = f
	H = o
	I = e
	J = 0
	goto a
v:
	dO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m0 = m.G27
	if dO != m0 {
		goto c1
	}
	hw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hw {
		P = r
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hw + 1
	P = r
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nc = m.G27
	if dP != nc {
		goto c2
	}
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		aa = n
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hx + 1
	aa = n
a4:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = np
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	hy = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	nq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	hA = 25
	hB = 31
	hC = 2
	hD = 7
	cN = Fn6024(m, b+112, 3, nq+nr+1, hz<<(uint(hA)%32)>>(uint(hB)%32)+int32(uint32(hz)>>(uint(hC)%32))&hD|(hy<<(uint(hA)%32)>>(uint(hB)%32)+int32(uint32(hy)>>(uint(hC)%32))&hD))
	a = m.M
	if cN != 0 {
		goto c3
	}
	io = 0
	ip = P
	iq = aa
	ir = b
	is = h
	it = c
	iu = n
	iv = i
	iw = o
	ix = 148
	iy = d
	iz = e
	iA = f
	iB = r
	goto am
cZ:
	mN = m.G28
	if dM == mN {
		mO = m.G28
		mP = *(*int32)(unsafe.Add(a, uint32(mO)+44))
		mQ = m.T0[mP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = mQ
		goto w
	}
	mR = m.G29
	if dM == mR {
		mS = m.G29
		mT = *(*int32)(unsafe.Add(a, uint32(mS)+44))
		mU = m.T0[mT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = mU
		goto w
	}
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[218])))
	mX = m.Env.PyObject_Format(m, f, mW)
	a = m.M
	O = mX
	goto w
c0:
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[209])))
	aS = m.Env.PyUnicode_Concat(m, mZ, O)
	a = m.M
	if aS == 0 {
		dX = O
		dY = 0
		dZ = b
		d0 = h
		d1 = c
		d2 = n
		d3 = i
		d4 = o
		d5 = 147
		d6 = d
		d7 = e
		d8 = f
		d9 = e
		goto L
	}
	hq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hq {
		goto a5
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hr
	if hr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	cK = m.Env.PyNumber_InPlaceAdd(m, e, aS)
	a = m.M
	if cK == 0 {
		dN = 0
		ad = dN
		ae = aS
		af = b
		ag = h
		ah = c
		ai = n
		aj = i
		ak = dN
		al = 147
		am = d
		an = e
		ao = f
		ap = o
		aq = dN
		ar = e
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hs {
		goto a6
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ht
	if ht != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a6:
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hu {
		r = cK
		goto v
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hv
	if hv != 0 {
		r = cK
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = cK
	goto v
c1:
	m1 = m.G28
	if dO != m1 {
		goto c4
	}
	m2 = m.G28
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+44))
	m4 = m.T0[m3].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	cL = m4
a7:
	if cL != 0 {
		P = cL
		goto a3
	}
	y = b
	z = h
	A = c
	B = n
	C = i
	D = 148
	E = d
	F = e
	G = f
	H = o
	I = r
	J = 0
	goto a
c4:
	m5 = m.G29
	if dO == m5 {
		m6 = m.G29
		m7 = *(*int32)(unsafe.Add(a, uint32(m6)+44))
		m8 = m.T0[m7].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		cL = m8
		goto a7
	}
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[218])))
	nb = m.Env.PyObject_Format(m, r, na)
	a = m.M
	cL = nb
	goto a7
c2:
	nd = m.G28
	if dP != nd {
		goto c5
	}
	ne = m.G28
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+44))
	ng = m.T0[nf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	cM = ng
a8:
	if cM != 0 {
		aa = cM
		goto a4
	}
	dX = P
	dY = 0
	dZ = b
	d0 = h
	d1 = c
	d2 = n
	d3 = i
	d4 = o
	d5 = 148
	d6 = d
	d7 = e
	d8 = f
	d9 = r
	goto L
c5:
	nh = m.G29
	if dP == nh {
		ni = m.G29
		nj = *(*int32)(unsafe.Add(a, uint32(ni)+44))
		nk = m.T0[nj].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		cM = nk
		goto a8
	}
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[218])))
	nn = m.Env.PyObject_Format(m, n, nm)
	a = m.M
	cM = nn
	goto a8
c3:
	hE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hE {
		goto a9
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hF
	if hF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a9:
	hG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hG {
		goto ba
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hH
	if hH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ba:
	hI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hI {
		aT = cN
		bz = r
		goto ab
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hJ
	if hJ != 0 {
		aT = cN
		bz = r
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aT = cN
	bz = r
	goto ab
bx:
	ny = m.Env.PyObject_GetAttr(m, j, hK)
	a = m.M
	ab = ny
	goto by
bz:
	nz = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[221])))
	nA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if hN == 0 {
		goto c6
	}
	nB = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, ab, hM)
	a = m.M
	ac = nB
c7:
	if ac != 0 {
		goto c8
	}
	hO = 0
	a7 = b
	a8 = h
	a9 = c
	ba = aH
	bb = aI
	bc = ab
	bd = 152
	be = aJ
	bf = aK
	bg = aL
	bh = aM
	bi = hO
	bj = hO
	bk = aN
	goto m
c6:
	nC = m.Env.PyObject_GetAttr(m, ab, hM)
	a = m.M
	ac = nC
	goto c7
c8:
	hP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hP {
		goto bb
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hQ
	if hQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bb:
	Q = m.Env.PyDict_Copy(m, c)
	a = m.M
	if Q == 0 {
		bB = 0
		goto h
	}
	nD = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[222])))
	nE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(nE)+64))
	if hS == 0 {
		goto c9
	}
	nF = m.G1
	nG = m.Env.Py_EnterRecursiveCall(m, nF+11065)
	a = m.M
	if nG != 0 {
		bB = Q
		goto h
	}
	hT = m.T0[hS].(func(*base.Module, int32, int32, int32) int32)(m, ac, hR, Q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hT != 0 {
		R = hT
		goto bc
	}
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH != 0 {
		bB = Q
		goto h
	}
	nI = m.G1
	nJ = m.G19
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	m.Env.PyErr_SetString(m, nK, nI+43629)
	a = m.M
	bB = Q
	goto h
bc:
	hV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hV {
		goto bd
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hW
	if hW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bd:
	hX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hX {
		goto be
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hY
	if hY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
be:
	hZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hZ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hZ + 1
da:
	h0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h0 + 1
db:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	bA = m.Env.PyObject_VectorcallMethod(m, nM, b+104, int32(-2147483647), dQ)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h1 {
		goto bf
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	if h2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bf:
	if bA != 0 {
		goto dc
	}
	a7 = b
	a8 = h
	a9 = c
	ba = aH
	bb = aI
	bc = j
	bd = 153
	be = aJ
	bf = aK
	bg = aL
	bh = aM
	bi = R
	bj = dQ
	bk = aN
	goto m
c9:
	hU = m.Env.PyObject_Call(m, ac, hR, Q)
	a = m.M
	if hU == 0 {
		bB = Q
		goto h
	}
	R = hU
	goto bc
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	h3 = m.Env.PyObject_VectorcallMethod(m, nO, b+104, int32(-2147483646), int32(0))
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h4 {
		goto bg
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h5
	if h5 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h6 {
		goto bh
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h7
	if h7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bh:
	if h3 != 0 {
		ca = b
		da = h3
		db = c
		cb = aH
		cc = aI
		cd = aJ
		ce = aK
		cf = aL
		cg = aM
		ch = aN
		ci = R
		goto af
	}
	y = b
	z = h
	A = c
	B = aH
	C = aI
	D = 153
	E = aJ
	F = aK
	G = aL
	H = aM
	I = aN
	J = R
	goto a
bu:
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iE
	if iE != 0 {
		bS = bC
		bT = bE
		bU = bF
		bV = bG
		bW = bH
		bX = bI
		bY = bJ
		bZ = bR
		b0 = bL
		b1 = bM
		b2 = bN
		b3 = bO
		b4 = bK
		b5 = bQ
		b6 = bP
		goto n
	}
	iF = bE
	iG = bF
	iH = bG
	iI = bH
	iJ = bI
	iK = bJ
	iL = bL
	iM = bM
	iN = bN
	iO = bO
	iP = bP
	iQ = bQ
	iR = bD
	iS = bR
	iT = bK
	iU = bC
	goto al
}
func Fn9605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, hG, b, hH, bR, bS, cE, hI, hJ, P, bd, hK, hL, hM, be, cF int32
	var c, aB, hN, hO, n, hP, hQ, cG, p, bf, hR, hS, hT, cH, cI, cJ int32
	var hU, bT, hV, aC, cK, cL, hW, hX, hY, cM, w, hZ, h0, bU, bV, cN int32
	var cO, cP, cQ, X, aD, cR, cS, h1, h2, Y, cT, cU, cV, cW, cX, h3 int32
	var h4, h5, cY, cZ, c0, h6, bW, h7, aE, c1, c2, h8, h9, ia, c3, x int32
	var ib, ic, bX, bY, c4, c5, c6, c7, Z, aF, c8, c9, id, ie, aa, da int32
	var db, dc, dd, de, ig, ih, ii, df, dg, dh, ij, bZ, ik, aG, di, dj int32
	var il, im, in, dk, y, io, ip, b0, b1, dl, dm, dn, do, ab, aH, dp int32
	var dq, iq, ir, ac, dr, ds, dt, du, dv, is, it, iu, dw, dx, dy, dz int32
	var b2, iv, iw, aI, dA, dB, ix, iy, bg, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, iz, iA, dK, iB, iC, iD, q, iE, iF, iG, iH, dL, dM, b3, dN int32
	var dO, dP, dQ, dR, b4, dS, dT, b5, dU, dV, dW, dX, iI, aJ, dY, iJ int32
	var iK, dZ, iL, iM, iN, r, d0, d1, d2, iO, iP, iQ, iR, d3, d4, d5 int32
	var d6, d7, d8, b6, d9, ea, b7, eb, ec, ed, ee, iS, bh, C, bi, bj int32
	var bk, z, iT, iU, ad, ef, eg, eh, ei, iV, iW, iX, ej, ek, el, iY int32
	var b8, iZ, aK, em, en, i0, i1, i2, eo, i, ep, i3, b9, i4, aL, eq int32
	var er, i5, i6, i7, es, A, i8, et, i9, eu, ja, jb, o, ca, ae, ev int32
	var ew, ex, ey, jc, cb, jd, aM, ez, eA, je, jf, jg, eB, B, jh, ji int32
	var cc, cd, eC, eD, eE, eF, af, aN, eG, eH, jj, jk, aO, eI, eJ, eK int32
	var eL, eM, jl, jm, aP, eN, eO, eP, eQ, eR, eS, jn, jo, ce, cf, eT int32
	var eU, eV, eW, ag, aQ, eX, eY, ah, eZ, e0, e1, e2, e3, e4, cg, jp int32
	var jq, jr, e5, e6, e7, js, ch, jt, aR, e8, e9, ju, jv, jw, fa, Q int32
	var jx, jy, fb, fc, fd, fe, ff, fg, fh, jz, jA, D, jB, fi, jC, fj int32
	var jD, jE, ai, ci, fk, fl, jF, jG, j, fm, fn, fo, fp, fq, jH, jI int32
	var E, jJ, fr, jK, fs, jL, jM, k, ft, fu, fv, fw, jN, jO, F, jP int32
	var jQ, cj, ck, fx, fy, fz, fA, fB, aS, cl, fC, aT, fD, fE, jR, jS int32
	var aj, fF, fG, fH, fI, fJ, fK, fL, jT, jU, jV, fM, fN, fO, jW, jX int32
	var fP, jY, jZ, j0, R, fQ, j1, j2, j3, fR, fS, d, fT, j4, j5, j6 int32
	var j7, j8, ak, fU, j9, ka, kb, fV, fW, kc, kd, G, ke, fX, kf, fY int32
	var kg, kh, e, fZ, f0, f1, bl, cm, ki, kj, u, kk, kl, H, f2, km int32
	var f3, kn, f4, ko, kp, al, f5, f6, kq, kr, cn, co, f7, f8, f9, ga int32
	var aU, cp, gb, gc, aV, gd, ge, gf, gg, ks, kt, am, gh, gi, gj, gk int32
	var gl, gm, gn, ku, kv, kw, gp, gq, kx, ky, I, kz, gr, kA, gs, kB int32
	var kC, l, gt, gu, gv, gw, kD, kE, gx, kF, kG, kH, an, cq, kI, kJ int32
	var kK, s, gy, gz, gA, gB, gC, gD, kL, kM, J, kN, gE, kO, gF, kP int32
	var kQ, t, gG, gH, gI, kR, kS, v, gJ, cr, gK, gL, gM, kT, kU, kV int32
	var kW, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, kX, gZ, kY int32
	var kZ, k0, k1, g0, g1, g2, bm, bn, bo, bp, bq, cs, ct, br, ao, cu int32
	var cv, cw, aW, g3, g4, g5, g6, bs, bt, bu, bv, bw, cx, K, L, N int32
	var cy, cz, cA, cB, cC, g7, g8, g9, ha, hb, hc, hd, he, bx, by, ap int32
	var bz, bA, bB, bC, bD, bE, hf, hg, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, hh, hi, a5, a6, a7, S, a8, a9 int32
	var ba, aq, ar, as, at, au, av, aw, ax, hj, hk, bN, T, bO, U, bP int32
	var V, W, hl, hm, hn, ho, hp, hq, hr, hs, bb, ht, f, g, h, hu int32
	var ay, az, aA, hv, hw, hx, hy, hz, hA, hB, hC, O, bQ, hD, hE, hF int32
	var bc int32
	var k2 int64
	_, _ = hM, hT
	cD = 0
	hG = m.G0
	b = hG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	hH = m.G1
	k2 = *(*int64)(unsafe.Add(a, uint32(hH)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k2
	if l3 == cD {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto c
	}
	if bR == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 3578
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 104833
	hR = m.G12
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, bf+104287, b)
	a = m.M
c:
	hF = m.G1
	Fn9503(m, hF+3568, 384, hF+2801)
	a = m.M
	bc = 0
f:
	m.G0 = b + 80
	return bc
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == 0 {
		bc = O
		goto f
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hD {
		bc = O
		goto f
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hE
	if hE != 0 {
		bc = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bc = O
	goto f
n:
	hv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hv {
		goto M
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hw
	if hw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if p == 0 {
		goto o
	}
	hx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hx {
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hy
	if hy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if ay == 0 {
		goto p
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hz {
		goto p
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hA
	if hA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	if az == 0 {
		O = aA
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hB {
		O = aA
		goto d
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hC
	if hC != 0 {
		O = aA
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	O = aA
	goto d
a:
	hu = m.G1
	Fn9503(m, hu+3568, h, hu+2801)
	a = m.M
	ay = f
	az = g
	aA = 0
	goto n
N:
	f = aB
	g = 0
	h = 389
	goto a
e:
	ht = 0
	f = ht
	g = ht
	h = bb
	goto a
g:
	if V == 0 {
		goto q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hl {
		goto q
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hm
	if hm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	if U == 0 {
		goto r
	}
	hn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hn {
		goto r
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ho
	if ho != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if W == 0 {
		goto s
	}
	hp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hp {
		goto s
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hq
	if hq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if T == 0 {
		goto t
	}
	hr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hr {
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hs
	if hs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	f = bN
	g = bP
	h = bO
	goto a
h:
	hj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hj {
		bN = aq
		T = ar
		bO = at
		U = au
		bP = av
		V = aw
		W = ax
		goto g
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hk
	if hk != 0 {
		bN = aq
		T = ar
		bO = at
		U = au
		bP = av
		V = aw
		W = ax
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bN = aq
	T = ar
	bO = at
	U = au
	bP = av
	V = aw
	W = ax
	goto g
i:
	if a6 == 0 {
		bN = a5
		T = S
		bO = a7
		U = S
		bP = a8
		V = a9
		W = ba
		goto g
	}
	aq = a5
	ar = S
	as = a6
	at = a7
	au = S
	av = a8
	aw = a9
	ax = ba
	goto h
u:
	hh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hh {
		a5 = aX
		a6 = aY
		a7 = aZ
		S = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto i
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hi
	if hi != 0 {
		a5 = aX
		a6 = aY
		a7 = aZ
		S = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	a5 = aX
	a6 = aY
	a7 = aZ
	S = a1
	a8 = a2
	a9 = a3
	ba = a4
	goto i
v:
	if bI == 0 {
		a5 = bF
		a6 = bG
		a7 = bH
		S = bJ
		a8 = bK
		a9 = bL
		ba = bM
		goto i
	}
	aX = bF
	aY = bG
	aZ = bH
	a0 = bI
	a1 = bJ
	a2 = bK
	a3 = bL
	a4 = bM
	goto u
j:
	hf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hf {
		goto O
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hg
	if hg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	bF = bx
	bG = bz
	bH = bA
	bI = bB
	bJ = bD
	bK = by
	bL = bC
	bM = bE
	goto v
P:
	he = 0
	bx = g7
	by = g8
	ap = g9
	bz = ha
	bA = hb
	bB = hc
	bC = hd
	bD = he
	bE = he
	goto j
w:
	cC = 0
	g7 = cy
	g8 = cz
	g9 = cA
	ha = cC
	hb = cB
	hc = cC
	hd = cC
	goto P
b:
	cy = K
	cz = 0
	cA = L
	cB = N
	goto w
x:
	bb = 390
	goto e
y:
	bb = 391
	goto e
k:
	cx = 0
	aq = bs
	ar = cx
	as = bt
	at = bu
	au = cx
	av = bv
	aw = bw
	ax = cx
	goto h
Q:
	bs = g3
	bt = g4
	bu = g5
	bv = g6
	bw = 0
	goto k
z:
	aW = 0
	aX = aW
	aY = aW
	aZ = cu
	a0 = cv
	a1 = cw
	a2 = aW
	a3 = aW
	a4 = aW
	goto u
A:
	bb = 407
	goto e
R:
	K = 0
	L = i
	N = 407
	goto b
B:
	ao = 0
	bx = ao
	by = ao
	ap = i
	bz = ao
	bA = ca
	bB = ao
	bC = ao
	bD = o
	bE = ao
	goto j
S:
	bb = 408
	goto e
C:
	bs = cs
	bt = br
	bu = ct
	bv = 0
	bw = br
	goto k
l:
	bq = 0
	aX = bm
	aY = bq
	aZ = bn
	a0 = bo
	a1 = bp
	a2 = bq
	a3 = bq
	a4 = bq
	goto u
T:
	f = d
	g = 0
	h = 414
	goto a
U:
	f = d
	g = 0
	h = 417
	goto a
V:
	gX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gX {
		goto W
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gY
	if gY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	kX = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[232])))
	if gW == 0 {
		goto bg
	}
	kY = m.Env.PyObject_SetItem(m, c, gZ, s)
	a = m.M
	if 0 <= kY {
		goto X
	}
	f = d
	g = s
	h = 419
	goto a
Y:
	gV = 0
	bF = gP
	bG = gQ
	bH = gR
	bI = gS
	bJ = gV
	bK = gT
	bL = gU
	bM = gV
	goto v
Z:
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dP {
		goto aa
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dQ
	if dQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	if dO == 0 {
		goto bh
	}
	dR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[233])))
	dS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= dS {
		aJ = b4
		goto ab
	}
	dV = dR + 956532
	dW = dS
	dX = b4
bi:
	*(*int32)(unsafe.Add(a, uint32(dX))) = dW + 1
	iI = *(*int32)(unsafe.Add(a, uint32(dV)))
	aJ = iI
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iJ = m.G11
	iK = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[234])))
	if dY == iJ {
		goto bj
	}
	iL = m.G33
	if dY != iL {
		goto bk
	}
bj:
	iM = Fn9493(m, c, dZ)
	a = m.M
	r = iM
bl:
	d0 = 0
	d1 = 403
	if r != 0 {
		goto bm
	}
	d2 = 0
	bi = d2
	bj = d1
	bk = d2
ac:
	z = 0
	if aJ == z {
		bF = d0
		bG = bi
		bH = bj
		bI = bk
		bJ = z
		bK = z
		bL = z
		bM = z
		goto v
	}
	bx = d0
	by = z
	ap = aJ
	bz = bi
	bA = bj
	bB = bk
	bC = z
	bD = z
	bE = z
	goto j
bn:
	dN = m.G1
	Fn9503(m, dN+3568, 387, dN+2801)
	a = m.M
	O = 0
	goto d
bo:
	cJ = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[228])))
	bT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[229])))
	hV = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hU, bT, hV)
	a = m.M
	if aC == 0 {
		goto bp
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cK {
		w = aC
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cK + 1
	w = aC
ad:
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h0 = m.G21
	if hZ == h0 {
		goto bq
	}
	X = 0
	aD = w
	cR = b + 68
	cS = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	Y = Fn9495(m, aD, cR, cS)
	a = m.M
	if X == 0 {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto D
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	cV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cW
	if cW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ae:
	if Y != 0 {
		goto bs
	}
	bb = 389
	goto e
bt:
	if P == 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
E:
	aB = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[226])))
	n = Fn9488(m, hO, aB, aB)
	a = m.M
	if n == aB {
		goto bn
	}
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[227])))
	cG = 0
	p = Fn9488(m, hQ, cG, cG)
	a = m.M
	if p != 0 {
		goto bo
	}
	f = aB
	g = 0
	h = 388
	goto a
K:
	if l2 != 1 {
		goto bf
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cF {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cF + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	c = be
	goto E
L:
	hI = m.G1
	hJ = Fn9559(m, l3, l1+l2<<2, b+64, b+60, l2, bR, hI+3578)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if hJ < 0 {
		goto bt
	}
	if l2 != 0 {
		c = P
		goto E
	}
	if P != 0 {
		c = P
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 3578
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 104833
	hK = m.G12
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, bd+104287, b+32)
	a = m.M
	goto c
be:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cE {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cE + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	goto L
bp:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bw
	}
	hW = m.G16
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, cL, hX)
	a = m.M
	if hY == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cM = Fn9505(m, bT)
	a = m.M
	if cM == 0 {
		goto N
	}
	w = cM
	goto ad
bq:
	bU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cN + 1
bx:
	cO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cO {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cO + 1
by:
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto af
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	X = bV
	aD = bU
	cR = b + 64
	cS = 2
	goto br
bs:
	cX = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[231])))
	h5 = m.Env.PyObject_SetItem(m, c, h4, Y)
	a = m.M
	if !(cX <= h5) {
		K = cX
		L = Y
		N = 389
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto ag
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	c0 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[228])))
	bW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[229])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bW, h7)
	a = m.M
	if aE == 0 {
		goto bz
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		x = aE
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c1 + 1
	x = aE
ah:
	ib = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ic = m.G21
	if ib == ic {
		goto bA
	}
	Z = 0
	aF = x
	c8 = b + 68
	c9 = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ie
	aa = Fn9495(m, aF, c8, c9)
	a = m.M
	if Z == 0 {
		goto F
	}
	da = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < da {
		goto F
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = db
	if db != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ai:
	if aa == 0 {
		goto x
	}
	de = 0
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[236])))
	ii = m.Env.PyObject_SetItem(m, c, ih, aa)
	a = m.M
	if de <= ii {
		goto bC
	}
	K = de
	L = aa
	N = 390
	goto b
bz:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bD
	}
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, c2, h9)
	a = m.M
	if ia == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c3 = Fn9505(m, bW)
	a = m.M
	if c3 == 0 {
		goto x
	}
	x = c3
	goto ah
bA:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c4 + 1
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c5 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c5 + 1
bF:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	Z = bY
	aF = bX
	c8 = b + 64
	c9 = 2
	goto bB
bC:
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	dh = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[228])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[229])))
	ik = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ij, bZ, ik)
	a = m.M
	if aG == 0 {
		goto bG
	}
	di = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < di {
		y = aG
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = di + 1
	y = aG
al:
	io = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ip = m.G21
	if io == ip {
		goto bH
	}
	ab = 0
	aH = y
	dp = b + 68
	dq = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ir
	ac = Fn9495(m, aH, dp, dq)
	a = m.M
	if ab == 0 {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ds
	if ds != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	dt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dt {
		goto am
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = du
	if du != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	if ac == 0 {
		goto y
	}
	dv = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[238])))
	iu = m.Env.PyObject_SetItem(m, c, it, ac)
	a = m.M
	if dv <= iu {
		goto bJ
	}
	K = dv
	L = ac
	N = 391
	goto b
bG:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bK
	}
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, dj, im)
	a = m.M
	if in == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dk = Fn9505(m, bZ)
	a = m.M
	if dk == 0 {
		goto y
	}
	y = dk
	goto al
bH:
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dl {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dl + 1
bL:
	dm = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dm {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dm + 1
bM:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	ab = b1
	aH = b0
	dp = b + 64
	dq = 2
	goto bI
bJ:
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dw {
		goto ao
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dx
	if dx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dy + 1
bN:
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dz {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dz + 1
bO:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aI = m.Env.PyObject_VectorcallMethod(m, iw, b+64, int32(-2147483647), b2)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dA {
		goto ap
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dB
	if dB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	if aI == 0 {
		g3 = b2
		g4 = c
		g5 = 394
		g6 = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bg = m.Env.PyObject_VectorcallMethod(m, iy, b+64, int32(-2147483646), int32(0))
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto aq
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	dE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dE {
		goto ar
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dF
	if dF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ar:
	dG = 0
	if bg == 0 {
		f = dG
		g = 0
		h = 394
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dH {
		goto as
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dI
	if dI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iz = m.G11
	iA = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[241])))
	if dJ == iz {
		goto bP
	}
	iB = m.G33
	if dJ != iB {
		goto bQ
	}
bP:
	iC = Fn9493(m, c, dK)
	a = m.M
	q = iC
bR:
	if q != 0 {
		goto bS
	}
	f = dG
	g = 0
	h = 402
	goto a
bQ:
	iD = m.Env.PyObject_GetItem(m, c, dK)
	a = m.M
	q = iD
	goto bR
bS:
	iE = m.G9
	if q == iE {
		goto at
	}
	iF = m.G10
	if q == iF {
		goto at
	}
	iG = m.G5
	if q != iG {
		goto bT
	}
at:
	iH = m.G9
	dO = base.B2i32(q == iH)
	goto Z
bT:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dL <= dM {
		dO = dM
		goto Z
	}
	b3 = 0
	gP = dL
	gQ = b3
	gR = 402
	gS = q
	gT = b3
	gU = b3
	goto Y
bh:
	dT = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[242])))
	dU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dU {
		aJ = b5
		goto ab
	}
	dV = dT + 955236
	dW = dU
	dX = b5
	goto bi
bk:
	iN = m.Env.PyObject_GetItem(m, c, dZ)
	a = m.M
	r = iN
	goto bl
bU:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aJ
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[242])))
	ad = m.Env.PyUnicode_Join(m, iU, C)
	a = m.M
	if ad != 0 {
		goto bV
	}
	ef = 0
	g3 = ef
	g4 = C
	g5 = 400
	g6 = ef
	goto Q
bm:
	iO = m.G9
	if r == iO {
		goto au
	}
	iP = m.G10
	if r == iP {
		goto au
	}
	iQ = m.G5
	if r != iQ {
		goto bW
	}
au:
	iR = m.G9
	d5 = base.B2i32(r == iR)
bX:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	if d5 == 0 {
		goto bY
	}
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[243])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= d9 {
		bh = b6
		goto aw
	}
	ec = d9
	ed = d8 + 955740
	ee = b6
bZ:
	*(*int32)(unsafe.Add(a, uint32(ee))) = ec + 1
	iS = *(*int32)(unsafe.Add(a, uint32(ed)))
	bh = iS
aw:
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C != 0 {
		goto bU
	}
	bi = 0
	bj = 402
	bk = bh
	goto ac
bW:
	d3 = 0
	d4 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d3 <= d4 {
		d5 = d4
		goto bX
	}
	bi = r
	bj = d1
	bk = d3
	goto ac
bY:
	ea = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[242])))
	eb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eb {
		bh = b7
		goto aw
	}
	ec = eb
	ed = ea + 955236
	ee = b7
	goto bZ
bV:
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eg {
		goto ax
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eh
	if eh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ax:
	ei = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[244])))
	iX = m.Env.PyObject_SetItem(m, c, iW, ad)
	a = m.M
	if !(ei <= iX) {
		cu = 400
		cv = ad
		cw = ei
		goto z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ej {
		goto ay
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ek
	if ek != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	el = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[228])))
	b8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[245])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b8, iZ)
	a = m.M
	if aK == 0 {
		goto b0
	}
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < em {
		i = aK
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = em + 1
	i = aK
az:
	ep = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[228])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[246])))
	i4 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, i3, b9, i4)
	a = m.M
	if aL == 0 {
		goto b1
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		A = aL
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eq + 1
	A = aL
aA:
	i8 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[247])))
	i9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if eu == 0 {
		goto b2
	}
	ja = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, A, et)
	a = m.M
	o = ja
b3:
	ca = 407
	if o != 0 {
		goto b4
	}
	ae = 0
	bx = ae
	by = ae
	ap = i
	bz = ae
	bA = ca
	bB = ae
	bC = ae
	bD = ae
	bE = A
	goto j
b0:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto b5
	}
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, en, i1)
	a = m.M
	if i2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eo = Fn9505(m, b8)
	a = m.M
	if eo == 0 {
		goto A
	}
	i = eo
	goto az
b1:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto b6
	}
	i5 = m.G16
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, er, i6)
	a = m.M
	if i7 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	es = Fn9505(m, b9)
	a = m.M
	if es == 0 {
		goto R
	}
	A = es
	goto aA
b2:
	jb = m.Env.PyObject_GetAttr(m, A, et)
	a = m.M
	o = jb
	goto b3
b4:
	ev = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ev {
		goto aB
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ew
	if ew != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ex + 1
b7:
	ey = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[228])))
	cb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[248])))
	jd = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jc, cb, jd)
	a = m.M
	if aM == 0 {
		goto b8
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ez {
		B = aM
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ez + 1
	B = aM
aC:
	jh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ji = m.G21
	if jh == ji {
		goto b9
	}
	af = 0
	aN = B
	eG = b + 68
	eH = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jk
	aO = Fn9495(m, aN, eG, eH)
	a = m.M
	if af == 0 {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	eK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	if aO == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	eM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aP = m.Env.PyObject_VectorcallMethod(m, jm, b+64, int32(-2147483645), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eN {
		goto aE
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eO
	if eO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aE:
	eP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eP {
		goto aF
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eQ
	if eQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aF:
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	if aP != 0 {
		goto cb
	}
	K = 0
	L = i
	N = ca
	goto b
b8:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto cc
	}
	je = m.G16
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eA, jf)
	a = m.M
	if jg == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eB = Fn9505(m, cb)
	a = m.M
	if eB == 0 {
		goto B
	}
	B = eB
	goto aC
b9:
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eC {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eC + 1
cd:
	eD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eD {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eD + 1
ce:
	eE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eE {
		goto aH
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eF
	if eF != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	af = cd
	aN = cc
	eG = b + 64
	eH = 2
	goto ca
cb:
	jn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jo = m.G21
	if jn == jo {
		goto cf
	}
	ag = 0
	aQ = i
	eX = b + 68
	eY = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = Fn9495(m, aQ, eX, eY)
	a = m.M
	if ag == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	e1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e1 {
		goto aI
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e2
	if e2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aI:
	e3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e3 {
		goto aJ
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e4
	if e4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aJ:
	if ah == 0 {
		goto A
	}
	cg = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[252])))
	jr = m.Env.PyObject_SetItem(m, c, jq, ah)
	a = m.M
	if cg <= jr {
		goto ch
	}
	cu = 407
	cv = ah
	cw = cg
	goto z
cf:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eT + 1
ci:
	eU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eU {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eU + 1
cj:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eV {
		goto aK
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	ag = cf
	aQ = ce
	eX = b + 64
	eY = 2
	goto cg
ch:
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e5 {
		goto aL
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e6
	if e6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aL:
	e7 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[228])))
	ch = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[253])))
	jt = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, js, ch, jt)
	a = m.M
	if aR == 0 {
		goto ck
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		Q = aR
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8 + 1
	Q = aR
aM:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[254])))
	fb = m.Env.PyObject_HasAttrWithError(m, Q, jy)
	a = m.M
	if fb != -1 {
		goto cl
	}
	cu = 408
	cv = Q
	cw = cg
	goto z
ck:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cm
	}
	ju = m.G16
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, e9, jv)
	a = m.M
	if jw == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	fa = Fn9505(m, ch)
	a = m.M
	if fa == 0 {
		goto S
	}
	Q = fa
	goto aM
cl:
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fc {
		goto aN
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fd
	if fd != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aN:
	fe = 0
	if fb == fe {
		d = fe
		goto m
	}
	ff = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ff {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ff + 1
cn:
	fg = 409
	fh = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[253])))
	D = Fn9491(m, jA)
	a = m.M
	if D != 0 {
		goto co
	}
	cy = fh
	cz = 0
	cA = n
	cB = fg
	goto w
m:
	fT = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[255])))
	j5 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[256])))
	j6 = m.Env.PyObject_SetItem(m, c, j4, j5)
	a = m.M
	if 0 <= j6 {
		goto cp
	}
	f = d
	g = 0
	h = 412
	goto a
co:
	jB = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[254])))
	jC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fj == 0 {
		goto cq
	}
	jD = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, D, fi)
	a = m.M
	ai = jD
cr:
	if ai != 0 {
		goto cs
	}
	ci = 0
	g7 = fh
	g8 = ci
	g9 = n
	ha = ci
	hb = fg
	hc = ci
	hd = D
	goto P
cq:
	jE = m.Env.PyObject_GetAttr(m, D, fi)
	a = m.M
	ai = jE
	goto cr
cs:
	fk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fk {
		goto aO
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fl
	if fl != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	j = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483646), int32(0))
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto aP
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	fo = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fo {
		goto aQ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fp
	if fp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	fq = 0
	if j == 0 {
		f = 0
		g = fq
		h = 409
		goto a
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[246])))
	E = Fn9491(m, jI)
	a = m.M
	if E == 0 {
		f = j
		g = fq
		h = 410
		goto a
	}
	jJ = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[247])))
	jK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if fs == 0 {
		goto ct
	}
	jL = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, E, fr)
	a = m.M
	k = jL
cu:
	if k != 0 {
		goto cv
	}
	K = j
	L = E
	N = 410
	goto b
ct:
	jM = m.Env.PyObject_GetAttr(m, E, fr)
	a = m.M
	k = jM
	goto cu
cv:
	ft = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ft {
		goto aR
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fu
	if fu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fv {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fv + 1
cw:
	fw = 410
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[245])))
	F = Fn9491(m, jO)
	a = m.M
	if F == 0 {
		cs = j
		ct = fw
		br = k
		goto C
	}
	jP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jQ = m.G21
	if jP == jQ {
		goto cx
	}
	fB = b + 68
	aS = F
	cl = 0
	fC = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	aT = Fn9495(m, aS, fB, fC)
	a = m.M
	Fn9480(m, cl)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fD {
		goto aS
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fE
	if fE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aS:
	if aT == 0 {
		cs = j
		ct = fw
		br = k
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aj = m.Env.PyObject_VectorcallMethod(m, jS, b+64, int32(-2147483646), int32(0))
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fF {
		goto aT
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fG
	if fG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aT:
	fH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fH {
		goto aU
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fI
	if fI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aU:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		goto aV
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	if aj != 0 {
		goto cz
	}
	f = j
	g = 0
	h = 410
	goto a
cx:
	cj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fx {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fx + 1
cA:
	fy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fy {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fy + 1
cB:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto aW
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	fB = b + 64
	aS = cj
	cl = ck
	fC = 2
	goto cy
cz:
	fL = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[259])))
	jV = m.Env.PyObject_SetItem(m, c, jU, aj)
	a = m.M
	if !(fL <= jV) {
		bm = j
		bn = 410
		bo = aj
		bp = fL
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fM {
		goto aX
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fN
	if fN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aX:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jW = m.G11
	jX = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[259])))
	if fO == jW {
		goto cC
	}
	jY = m.G33
	if fO != jY {
		goto cD
	}
cC:
	jZ = Fn9493(m, c, fP)
	a = m.M
	R = jZ
cE:
	if R != 0 {
		goto cF
	}
	f = j
	g = 0
	h = 411
	goto a
cD:
	j0 = m.Env.PyObject_GetItem(m, c, fP)
	a = m.M
	R = j0
	goto cE
cF:
	fQ = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[260])))
	j3 = m.Env.PyObject_SetItem(m, c, j2, R)
	a = m.M
	if !(fQ <= j3) {
		bm = j
		bn = 411
		bo = R
		bp = fQ
		goto l
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		d = j
		goto m
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS != 0 {
		d = j
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = j
	goto m
cp:
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[261])))
	ak = Fn9491(m, j8)
	a = m.M
	if ak == 0 {
		f = d
		g = 0
		h = 413
		goto a
	}
	fU = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[262])))
	kb = m.Env.PyObject_SetItem(m, c, ka, ak)
	a = m.M
	if !(fU <= kb) {
		bm = d
		bn = 413
		bo = ak
		bp = fU
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fV {
		goto aY
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fW
	if fW != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aY:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[246])))
	G = Fn9491(m, kd)
	a = m.M
	if G == 0 {
		goto T
	}
	ke = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[247])))
	kf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fY == 0 {
		goto cG
	}
	kg = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, G, fX)
	a = m.M
	e = kg
cH:
	if e != 0 {
		goto cI
	}
	K = d
	L = G
	N = 414
	goto b
cG:
	kh = m.Env.PyObject_GetAttr(m, G, fX)
	a = m.M
	e = kh
	goto cH
cI:
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fZ {
		goto aZ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f0
	if f0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f1 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f1 + 1
cJ:
	bl = 414
	cm = 0
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[245])))
	u = Fn9491(m, kj)
	a = m.M
	if u == 0 {
		bs = d
		bt = e
		bu = bl
		bv = cm
		bw = e
		goto k
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[253])))
	H = Fn9491(m, kl)
	a = m.M
	if H == 0 {
		f2 = 0
		aq = d
		ar = u
		as = e
		at = bl
		au = f2
		av = cm
		aw = e
		ax = f2
		goto h
	}
	km = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[263])))
	kn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f4 == 0 {
		goto cK
	}
	ko = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, H, f3)
	a = m.M
	al = ko
cL:
	if al != 0 {
		goto cM
	}
	aq = d
	ar = u
	as = e
	at = bl
	au = H
	av = cm
	aw = e
	ax = 0
	goto h
cK:
	kp = m.Env.PyObject_GetAttr(m, H, f3)
	a = m.M
	al = kp
	goto cL
cM:
	f5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f5 {
		goto a0
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f6
	if f6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	kq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kr = m.G21
	if kq == kr {
		goto cN
	}
	aU = u
	cp = 0
	gb = b + 68
	gc = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	aV = Fn9495(m, aU, gb, gc)
	a = m.M
	Fn9480(m, cp)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gd {
		goto a1
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ge
	if ge != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a1:
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gf {
		goto a2
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg
	if gg != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a2:
	if aV == 0 {
		cs = d
		ct = bl
		br = e
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	am = m.Env.PyObject_VectorcallMethod(m, kt, b+64, int32(-2147483646), int32(0))
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gh {
		goto a3
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gi
	if gi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	gj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gj {
		goto a4
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gk
	if gk != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a4:
	gl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gl {
		goto a5
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gm
	if gm != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a5:
	if am == 0 {
		goto T
	}
	gn = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[265])))
	kw = m.Env.PyObject_SetItem(m, c, kv, am)
	a = m.M
	if gn <= kw {
		goto cP
	}
	bm = d
	bn = 414
	bo = am
	bp = gn
	goto l
cN:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < f7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = f7 + 1
cQ:
	f8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f8 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = f8 + 1
cR:
	f9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f9 {
		goto a6
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ga
	if ga != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a6:
	aU = cn
	cp = co
	gb = b + 64
	gc = 2
	goto cO
cP:
	gp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gp {
		goto a7
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gq
	if gq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a7:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[246])))
	I = Fn9491(m, ky)
	a = m.M
	if I == 0 {
		goto U
	}
	kz = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[247])))
	kA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if gs == 0 {
		goto cS
	}
	kB = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, I, gr)
	a = m.M
	l = kB
cT:
	if l != 0 {
		goto cU
	}
	K = d
	L = I
	N = 417
	goto b
cS:
	kC = m.Env.PyObject_GetAttr(m, I, gr)
	a = m.M
	l = kC
	goto cT
cU:
	gt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gt {
		goto a8
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gu
	if gu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a8:
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gv {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gv + 1
cV:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kD = m.G11
	kE = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[266])))
	if gw == kD {
		goto cW
	}
	kF = m.G33
	if gw != kF {
		goto cX
	}
cW:
	kG = Fn9493(m, c, gx)
	a = m.M
	an = kG
cY:
	if an != 0 {
		goto cZ
	}
	bs = d
	bt = l
	bu = 417
	bv = 0
	bw = l
	goto k
cX:
	kH = m.Env.PyObject_GetItem(m, c, gx)
	a = m.M
	an = kH
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	cq = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	s = m.Env.PyObject_VectorcallMethod(m, kK, b+64, int32(-2147483644), int32(0))
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gy {
		goto a9
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gz
	if gz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a9:
	gA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gA {
		goto ba
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gB
	if gB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ba:
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		goto bb
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gD
	if gD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bb:
	if s == 0 {
		goto U
	}
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[246])))
	J = Fn9491(m, kM)
	a = m.M
	if J == 0 {
		f = d
		g = s
		h = 418
		goto a
	}
	kN = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[247])))
	kO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gF == 0 {
		goto c0
	}
	kP = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, J, gE)
	a = m.M
	t = kP
c1:
	if t != 0 {
		goto c2
	}
	cy = d
	cz = s
	cA = J
	cB = 418
	goto w
c0:
	kQ = m.Env.PyObject_GetAttr(m, J, gE)
	a = m.M
	t = kQ
	goto c1
c2:
	gG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gG {
		goto bc
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gH
	if gH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gI + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	v = m.Env.PyObject_VectorcallMethod(m, kS, b+64, int32(-2147483646), int32(0))
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gJ {
		goto J
	}
	cr = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		gL = cr
		goto c4
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gK {
		goto J
	}
	gL = gK
c4:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gM
	if gM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if v == 0 {
		f = d
		g = s
		h = 418
		goto a
	}
	kT = m.G9
	if v == kT {
		goto bd
	}
	kU = m.G10
	if v == kU {
		goto bd
	}
	kV = m.G5
	if v != kV {
		goto c5
	}
bd:
	kW = m.G9
	gW = base.B2i32(v == kW)
	goto V
c5:
	gN = 0
	gO = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gN <= gO {
		gW = gO
		goto V
	}
	gP = d
	gQ = 0
	gR = 418
	gS = v
	gT = s
	gU = gN
	goto Y
X:
	g0 = m.G5
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < g1 {
		ay = d
		az = s
		aA = g0
		goto n
	}
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g2))) = g1 + 1
	ay = d
	az = s
	aA = g2
	goto n
bg:
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[242])))
	k1 = m.Env.PyObject_SetItem(m, c, gZ, k0)
	a = m.M
	if 0 <= k1 {
		goto X
	}
	f = d
	g = s
	h = 421
	goto a
}
func Fn11596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, hb, b, hc, bK, bL, cE, bM, hd, he, Q, aX, hf, hg, hh, aY int32
	var cF, g, an, hi, cG, hj, cH, hk, aZ, hl, hm, hn, cI, cJ, ho, l int32
	var hp, cK, hq, hr, hs, ht, hu, cL, cM, cN, cO, cP, cQ, cR, bN, cS int32
	var hv, c, cT, bO, hw, hx, q, cU, cV, hy, hz, hA, hB, hC, hD, cW int32
	var cX, bP, cY, cZ, c0, bQ, hE, hF, aB, c1, c2, hG, aC, bR, c3, c4 int32
	var R, hH, c5, hI, c6, a0, hJ, j, v, a1, a2, hK, c7, hL, bS, hM int32
	var aD, c8, c9, hN, hO, hP, da, hQ, bT, hR, S, hS, db, hT, dc, hU int32
	var hV, n, hW, dd, de, df, hX, hY, hZ, h0, h1, dg, dh, di, dj, dk int32
	var dl, dm, dn, h2, h3, a3, do, dp, bU, h4, dq, dr, ds, h5, bV, h6 int32
	var aE, dt, du, h7, h8, h9, dv, ia, bW, ib, T, ic, dw, id, dx, ie int32
	var ig, ih, ii, dy, ij, dz, dA, dB, d, ik, il, im, in, io, dC, dD int32
	var dE, ip, iq, dF, ir, dG, is, it, iu, iv, e, iw, dH, dI, aF, ix int32
	var bX, U, iy, dJ, bY, dK, bZ, dL, iz, dM, dN, iA, iB, ao, ap, dO int32
	var dP, b0, b1, dQ, dR, a4, J, a5, V, b2, W, dS, dT, dU, dV, dW int32
	var iC, dX, dY, dZ, a6, d0, d1, d2, a7, d3, d4, d5, a8, d6, d7, X int32
	var iD, d8, iE, d9, Y, Z, aa, K, iF, ea, iG, iH, iI, iJ, iK, b3 int32
	var iL, eb, ec, b4, iM, ed, b5, ee, iN, iO, b6, b7, iP, b8, iQ, aG int32
	var ef, eg, iR, iS, iT, iU, iV, eh, w, iW, ei, iX, ej, iY, iZ, i int32
	var i0, aq, ek, el, em, i1, b9, i2, aH, en, eo, i3, i4, i5, i6, i7 int32
	var ep, eq, er, x, i8, es, i9, et, ja, jb, y, jc, eu, ev, jd, je int32
	var ca, cb, ew, ex, ey, ez, ar, eA, aI, eB, cc, o, eC, eD, eE, eF int32
	var jf, aJ, eG, jg, jh, eH, eI, ji, eJ, jj, cd, a9, eK, k, jk, eL int32
	var eM, jl, eN, jm, jn, jo, eO, eP, ba, eQ, eR, eS, eT, eU, eV, bb int32
	var eW, eX, eY, bc, eZ, e0, e1, bd, e2, e3, e4, be, jp, e5, bf, bg int32
	var e6, e7, e8, e9, fa, fb, fc, jq, jr, bh, bi, bj, ce, bk, bl, fd int32
	var fe, ff, fg, ab, ac, ad, ae, af, ag, fh, bm, js, bn, bo, fi, fj int32
	var fk, fl, fm, fn, as, at, jt, ju, jv, fo, jw, fp, jx, jy, ah, jz int32
	var jA, fq, fr, fs, ft, fu, bp, jB, jC, jD, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, aK, aL, aM, aN, co, fv, fw, au, cp, cq, cr, ai, z int32
	var r, s, f, aj, ak, A, al, t, u, av, bq, br, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, bs, fI, fJ, fK, bt, fL, fM, fN, B int32
	var cs, jE, fO, fP, fQ, ct, fR, aO, fS, cu, fT, C, D, cv, fU, jF int32
	var cw, jG, aP, fV, fW, jH, jI, jJ, fX, cx, L, jK, fY, jL, fZ, jM int32
	var jN, jO, jP, f0, f1, f2, f3, f4, jQ, jR, jS, f5, cy, jT, jU, aQ int32
	var f6, f7, f8, f9, ga, bu, gb, gc, gd, ge, gf, gg, aw, bv, bw, jV int32
	var jW, bx, gh, gi, gj, gk, gl, gm, cz, gn, aR, aS, gp, by, gq, gr int32
	var gs, gt, gu, gv, bz, gw, gx, gy, bA, gz, gA, gB, bB, gC, gD, jX int32
	var N, h, O, gE, gF, jY, cA, jZ, aT, gG, gH, j0, j1, j2, j3, cB int32
	var j4, P, j5, gI, j6, gJ, j7, j8, j9, ka, gK, bC, bD, bE, bF, bG int32
	var kb, gL, gM, gN, cC, kc, kd, ke, gO, gP, kf, kg, aU, gQ, gR, kh int32
	var gS, gT, gU, gV, gW, gX, ki, kj, E, p, F, G, H, I, bH, gY int32
	var gZ, bI, g0, g1, kk, ax, ay, am, az, aA, g2, g3, g4, g5, g6, g7 int32
	var bJ, g8, g9, ha, aV, aW int32
	var kl int64
	_, _, _, _, _ = hh, hn, jS, jW, ke
	cD = 0
	hb = m.G0
	b = hb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	hc = m.G1
	kl = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kl
	if l3 == cD {
		goto af
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK < 0 {
		goto b
	}
	if bK == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ + 68715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 104833
	hl = m.G12
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, aZ+104287, b+32)
	a = m.M
b:
	ha = m.G1
	Fn11364(m, ha+68698, 543, ha+2380)
	a = m.M
	aV = 0
	aW = b
e:
	m.G0 = aW + 128
	return aV
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	hp = m.G1
	cK = 550
	if l != 0 {
		goto bd
	}
	cp = 0
	cq = cK
	cr = hp + 2380
ai:
	ai = 0
	z = ai
	r = ai
	s = cp
	f = ai
	aj = cq
	ak = cr
	A = ai
	al = ai
	t = ai
	u = ai
c:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br == bq {
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fx {
		goto i
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fy
	if fy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
i:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fz
	if s == fz {
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto j
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fB
	if fB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if r == 0 {
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fE {
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fF
	if fF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fG {
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fH
	if fH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == 0 {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fI {
		goto n
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fJ
	if fJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fK
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bt == fK {
		goto o
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fL {
		goto o
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fM
	if fM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	fN = *(*int32)(unsafe.Add(a, uint32(av)+92))
	B = *(*int32)(unsafe.Add(a, uint32(fN)))
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(fN))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	if B == cs {
		goto be
	}
	jE = m.G5
	if B != jE {
		goto bf
	}
be:
	fO = 0
	if B == fO {
		goto p
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto p
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	fT = 0
	C = fT
	D = fT
	cv = fO
bg:
	Fn11494(m, av, b+108, b+112, b+120)
	a = m.M
	fU = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[271])))
	cw = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[272])))
	jG = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cw, jG)
	a = m.M
	if aP == 0 {
		goto bh
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	L = aP
bj:
	jK = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[273])))
	jL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if fZ == 0 {
		goto bk
	}
	jM = m.G9
	jN = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, L, fY, jM)
	a = m.M
	f0 = jN
bl:
	if f0 < 0 {
		gn = L
		goto aj
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f1 {
		goto ak
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f2
	if f2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f3
	if al == f3 {
		goto al
	}
	if f != 0 {
		goto bm
	}
	f4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f4 + 68822
	jQ = m.G38
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, f4+7505, b)
	a = m.M
	aR = 0
	aS = 576
q:
	gp = *(*int32)(unsafe.Add(a, uint32(av)+92))
	by = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = cv
	if by == 0 {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gq {
		goto r
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gr
	if gr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
r:
	if D == 0 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gs {
		goto s
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gt
	if gt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	gu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bz == 0 {
		goto u
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gw {
		goto u
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gx
	if gx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gy
	bA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bA == gy {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
v:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gB
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bB == gB {
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gC {
		goto w
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gD
	if gD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jX = m.G1
	if aR != 0 {
		bC = z
		bD = aR
		bE = f
		bF = aS
		bG = A
		goto am
	}
	E = z
	p = b
	F = f
	G = aS
	H = jX + 2380
	I = A
a:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if bH == 0 {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gY {
		goto x
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gZ
	if gZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if bI == 0 {
		goto y
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g0 {
		goto y
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g1
	if g1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
y:
	kk = m.G1
	Fn11364(m, kk+68698, G, H)
	a = m.M
	ax = E
	ay = 0
	am = p
	az = F
	aA = I
an:
	if az == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g2 {
		goto z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g3
	if g3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if ax == 0 {
		goto A
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g4 {
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g5
	if g5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
A:
	if aA == 0 {
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(am)+92))
	if bJ == 0 {
		aV = ay
		aW = am
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g8 {
		aV = ay
		aW = am
		goto e
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g9
	if g9 != 0 {
		aV = ay
		aW = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	aV = ay
	aW = am
	goto e
bn:
	ho = m.Env.PyObject_GetAttr(m, g, cG)
	a = m.M
	l = ho
	goto ah
bo:
	if Q == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cI {
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cJ
	if cJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
C:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	hi = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[274])))
	hj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cH == an {
		goto bn
	}
	hk = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, g, cG)
	a = m.M
	l = hk
	goto ah
af:
	if l2 != 1 {
		goto bc
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	g = aY
	goto C
ag:
	bM = 0
	hd = m.G1
	he = Fn11492(m, l3, l1+l2<<2, b+96, bM, b+92, l2, bK, hd+68715, bM)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if he < bM {
		goto bo
	}
	if l2 != 0 {
		g = Q
		goto C
	}
	if Q != 0 {
		g = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX + 68715
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX + 104833
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, aX+104287, b+64)
	a = m.M
	goto b
bb:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cE {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cE + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	goto ag
br:
	gX = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gX
	ki = m.G1
	if gX == 0 {
		goto bs
	}
	E = bC
	p = b
	F = bE
	G = bF
	H = ki + 2380
	I = bG
	goto a
bt:
	gM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gM {
		goto ao
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gN
	if gN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if gE != 0 {
		goto ap
	}
	if h != 0 {
		goto bu
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cC + 68822
	kc = m.G38
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_Format(m, kd, cC+7505, b+16)
	a = m.M
	E = N
	p = b
	F = 0
	G = 576
	H = cC + 2380
	I = O
	goto a
am:
	kb = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if gL <= 1073741823 {
		goto br
	}
	E = bC
	p = b
	F = bE
	G = bF
	H = kb + 2380
	I = bG
	goto a
aq:
	gF = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[271])))
	cA = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[272])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jY, cA, jZ)
	a = m.M
	if aT == 0 {
		goto bv
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gG + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	P = aT
bx:
	j5 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[273])))
	j6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(j6)+76))
	if gJ == 0 {
		goto by
	}
	j7 = m.G9
	j8 = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, P, gI, j7)
	a = m.M
	gK = j8
bz:
	if 0 <= gK {
		goto bt
	}
	bC = N
	bD = P
	bE = h
	bF = 574
	bG = O
	goto am
bd:
	hq = m.G9
	if l == hq {
		goto ar
	}
	hr = m.G10
	if l == hr {
		goto ar
	}
	hs = m.G5
	if l != hs {
		goto bA
	}
ar:
	ht = m.G9
	cN = base.B2i32(l == ht)
bB:
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cO {
		goto as
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cP
	if cP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	if cN != 0 {
		goto bC
	}
	cR = 0
	N = cR
	h = cR
	O = cQ
	gE = 1
	goto aq
bA:
	hu = m.G1
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cL <= cM {
		cN = cM
		goto bB
	}
	cp = cL
	cq = cK
	cr = hu + 2380
	goto ai
bC:
	bN = 0
	cS = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[275])))
	c = Fn11351(m, hv, bN, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	if c == 0 {
		cp = bN
		cq = 551
		cr = cS + 2380
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bD:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	q = m.Env.PyObject_VectorcallMethod(m, hx, b+96, int32(-2147483647), bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hy = m.G1
	if q != 0 {
		goto bE
	}
	fv = bO
	fw = hy + 2380
bF:
	au = 0
	z = au
	r = au
	s = fv
	f = c
	aj = 552
	ak = fw
	A = au
	al = au
	t = au
	u = au
	goto c
bE:
	hz = m.G9
	if q == hz {
		goto au
	}
	hA = m.G10
	if q == hA {
		goto au
	}
	hB = m.G5
	if q != hB {
		goto bG
	}
au:
	hC = m.G9
	bP = base.B2i32(q == hC)
bH:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if bP != 0 {
		goto bI
	}
	R = 0
D:
	hH = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < c5 {
		goto bJ
	}
	hI = m.G5
	*(*int32)(unsafe.Add(a, uint32(hI))) = c5 + 1
bJ:
	c6 = b + 100
	a0 = 0
	hJ = m.G5
	j = hJ
	v = a0
	a1 = a0
	a2 = a0
aw:
	hK = m.G5
	if j == hK {
		goto ax
	}
	c7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[271])))
	bS = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[272])))
	hM = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bS, hM)
	a = m.M
	if aD == 0 {
		goto bK
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c8 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = c8 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	S = aD
bM:
	hS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[277])))
	hT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dc == 0 {
		goto bN
	}
	hU = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, S, db)
	a = m.M
	n = hU
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	hW = m.G1
	dd = 557
	if n != 0 {
		goto bP
	}
	cl = j
	cm = dd
	cn = hW + 2380
ay:
	aK = cl
	aL = 0
	aM = cm
	aN = cn
f:
	co = 0
	z = aK
	r = co
	s = aL
	f = c
	aj = aM
	ak = aN
	A = v
	al = R
	t = co
	u = co
	goto c
bG:
	hD = m.G1
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cW <= cX {
		bP = cX
		goto bH
	}
	fv = cW
	fw = hD + 2380
	goto bF
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c0 + 1
bQ:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, hF, b+96, int32(-2147483647), bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto az
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hG = m.G1
	if aB == 0 {
		aC = 0
		z = aC
		r = aC
		s = bQ
		f = c
		aj = 554
		ak = hG + 2380
		A = aC
		al = 1
		t = aC
		u = aC
		goto c
	}
	bR = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		R = bR
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		R = bR
		goto D
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	R = bR
	goto D
E:
	ck = 0
	z = a3
	r = ck
	s = ci
	f = c
	aj = 559
	ak = cj
	A = v
	al = R
	t = ck
	u = ck
	goto c
F:
	ch = 0
	z = d
	r = ch
	s = cf
	f = c
	aj = 571
	ak = cg
	A = e
	al = R
	t = ch
	u = ch
	goto c
bR:
	bp = 0
	jB = m.G40
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	Fn11398(m, jC, bp, bp, bp)
	a = m.M
	jD = m.G1
	cf = bp
	cg = jD + 2380
	goto F
aA:
	ik = m.G9
	if d == ik {
		goto aB
	}
	il = m.G10
	if d == il {
		goto aB
	}
	im = m.G5
	if d != im {
		goto bS
	}
aB:
	in = m.G9
	dE = base.B2i32(d == in)
bT:
	if dE == 0 {
		N = d
		h = c
		O = v
		gE = base.B2i32(bP == a0)
		goto aq
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iq = m.G32
	if ip != iq {
		goto bU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dF <= ir>>1 {
		goto bV
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dG
	is = *(*int32)(unsafe.Add(a, uint32(d)+12))
	it = *(*int32)(unsafe.Add(a, uint32(is+dG<<2)))
	e = it
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	iw = m.G1
	if e != 0 {
		goto bW
	}
	cl = d
	cm = 562
	cn = iw + 2380
	goto ay
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dm + 1
bX:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	a3 = m.Env.PyObject_VectorcallMethod(m, h3, b+96, int32(-2147483647), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < do {
		goto aD
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	if dp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	h4 = m.G1
	if a3 != 0 {
		goto bY
	}
	aK = j
	aL = bU
	aM = 558
	aN = h4 + 2380
	goto f
bK:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aE
	}
	hN = m.G16
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, c9, hO)
	a = m.M
	if hP != 0 {
		goto bZ
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	hQ = m.G1
	aK = j
	aL = da
	aM = 557
	aN = hQ + 2380
	goto f
aE:
	bT = Fn11367(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bT
	hR = m.G1
	if bT != 0 {
		S = bT
		goto bM
	}
	cl = j
	cm = 557
	cn = hR + 2380
	goto ay
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bN:
	hV = m.Env.PyObject_GetAttr(m, S, db)
	a = m.M
	n = hV
	goto bO
bP:
	de = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < de {
		goto aF
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = df
	if df != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hX = m.G9
	if n == hX {
		goto aG
	}
	hY = m.G10
	if n == hY {
		goto aG
	}
	hZ = m.G5
	if n != hZ {
		goto b0
	}
aG:
	h0 = m.G9
	di = base.B2i32(n == h0)
b1:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	if di == dl {
		d = j
		goto aA
	}
	goto ax
b0:
	h1 = m.G1
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dg <= dh {
		di = dh
		goto b1
	}
	aK = j
	aL = dg
	aM = dd
	aN = h1 + 2380
	goto f
bY:
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto aI
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	ds = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[271])))
	bV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[272])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bV, h6)
	a = m.M
	if aE == 0 {
		goto b2
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dt {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dt + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	T = aE
b4:
	ic = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[277])))
	id = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(id)+76))
	if dx == 0 {
		goto b5
	}
	ie = m.G10
	ig = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, T, dw, ie)
	a = m.M
	dy = ig
b6:
	ij = m.G1
	dz = 0
	if dz <= dy {
		goto b7
	}
	ci = dz
	cj = ij + 2380
	goto E
b2:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aJ
	}
	h7 = m.G16
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, du, h8)
	a = m.M
	if h9 != 0 {
		goto b8
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	ia = m.G1
	ci = dv
	cj = ia + 2380
	goto E
aJ:
	bW = Fn11367(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	ib = m.G1
	if bW != 0 {
		T = bW
		goto b4
	}
	ci = bU
	cj = ib + 2380
	goto E
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b5:
	ih = m.G10
	ii = m.Env.PyObject_SetAttr(m, T, dw, ih)
	a = m.M
	dy = ii
	goto b6
b7:
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dA {
		goto aK
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	if dB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = a3
	goto aA
bS:
	io = m.G1
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dC <= dD {
		dE = dD
		goto bT
	}
	aK = d
	aL = dC
	aM = 560
	aN = io + 2380
	goto f
bU:
	iv = Fn11598(m, d)
	a = m.M
	e = iv
	goto aC
bV:
	iu = Fn11597(m, d)
	a = m.M
	e = iu
	goto aC
bW:
	if v == 0 {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	bX = ix
b9:
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	if U == 0 {
		goto ca
	}
	iy = m.G5
	if U != iy {
		goto cb
	}
ca:
	dJ = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dJ != 0 {
		bX = dJ
		goto b9
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	dM = bY
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	iA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G21
	if iA == iB {
		goto ce
	}
	a4 = -2147483648
	J = 0
	a5 = c6
	V = e
H:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	W = Fn11362(m, V, a5, a4, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if J == b2 {
		goto I
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto I
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dU {
		goto aL
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dV
	if dV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dW
	iC = m.G1
	if W == dW {
		goto cf
	}
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		goto aM
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dY
	if dY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aM:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 == dZ {
		goto J
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d0 {
		goto J
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d1
	if d1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a7 == d2 {
		goto K
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d3 {
		goto K
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d4
	if d4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
K:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d5
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == d5 {
		goto L
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	as = a1
	at = a2
g:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[280])))
	if ju == 0 {
		j = d
		v = e
		a1 = as
		a2 = at
		goto aw
	}
	jv = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[274])))
	jw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fp == 0 {
		goto cg
	}
	jx = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, g, fo)
	a = m.M
	ah = jx
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	jz = m.G1
	if ah != 0 {
		goto ci
	}
	cf = 0
	cg = jz + 2380
	goto F
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dK + 1
cj:
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dL {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dL + 1
ck:
	iz = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	dM = iz
	goto cc
ce:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO + 1
cl:
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dP + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	b0 = 1
	b1 = b + 96
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		a4 = b0
		J = ao
		a5 = b1
		V = ap
		goto H
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		a4 = b0
		J = ao
		a5 = b1
		V = ap
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a4 = b0
	J = ao
	a5 = b1
	V = ap
	goto H
cf:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	iD = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	iE = m.G16
	d9 = 568
	if d8 != 0 {
		goto cn
	}
	bk = d9
	bl = iD + 2380
M:
	fd = 0
	fe = bk
	ff = bl
co:
	fg = 0
	ab = fg
	ac = fd
	ad = fe
	ae = ff
	af = fg
	ag = X
d:
	fh = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(fh)))
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(fh))) = js
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto N
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fi {
		goto N
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fj
	if fj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
N:
	if bo == 0 {
		goto O
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fk {
		goto O
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fl
	if fl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
O:
	if bn == 0 {
		goto P
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fm {
		goto P
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fn
	if fn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
P:
	z = d
	r = ab
	s = ac
	f = c
	aj = ad
	ak = ae
	A = e
	al = R
	t = af
	u = ag
	goto c
cn:
	if W != 0 {
		goto cp
	}
	Y = 568
cq:
	if W != 0 {
		goto cr
	}
	Z = iC + 2380
cs:
	aa = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	K = *(*int32)(unsafe.Add(a, uint32(iE)))
	if aa == K {
		goto Q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iF)+84))
	if ea&67108864 == 0 {
		goto ct
	}
	iG = Fn11501(m, aa, K)
	a = m.M
	b6 = iG
aN:
	if b6 == 0 {
		goto aO
	}
Q:
	b7 = m.G1
	Fn11364(m, b7+68698, Y, Z)
	a = m.M
	Fn11494(m, aF, b+116, b+104, b+124)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[271])))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[281])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, iP, b8, iQ)
	a = m.M
	if aG == 0 {
		goto cu
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		w = aG
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ef + 1
	w = aG
aP:
	iW = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[282])))
	iX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ej == 0 {
		goto cv
	}
	iY = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, w, ei)
	a = m.M
	i = iY
cw:
	i0 = m.G1
	aq = 570
	if i != 0 {
		goto cx
	}
	fd = w
	fe = aq
	ff = i0 + 2380
	goto co
cp:
	Y = a2
	goto cq
cr:
	Z = a1
	goto cs
aO:
	ce = 0
	ab = ce
	ac = ce
	ad = Y
	ae = Z
	af = ce
	ag = X
	goto d
ct:
	iH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+84))
	if -1 < iI {
		goto h
	}
	if -1 < ea {
		goto h
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if iJ&1073741824 == 0 {
		goto h
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if iK&64 == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if b3 == 0 {
		goto cy
	}
	iL = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if 1 <= eb {
		goto cz
	}
	bk = d9
	bl = iL + 2380
	goto M
h:
	iO = m.Env.PyErr_GivenExceptionMatches(m, aa, K)
	a = m.M
	b6 = iO
	goto aN
cy:
	b5 = aa
cA:
	if b5 == 0 {
		goto cB
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b5)+128))
	if ee != K {
		b5 = ee
		goto cA
	}
	goto Q
cz:
	ec = eb
	b4 = b3 + 16
cC:
	iM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if iM == K {
		goto Q
	}
	ed = ec + -1
	if ed != 0 {
		ec = ed
		b4 = b4 + 4
		goto cC
	}
	goto aO
cB:
	iN = m.G18
	b6 = base.B2i32(K == iN)
	goto aN
cu:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto aQ
	}
	iR = m.G1
	iS = m.G16
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, eg, iT)
	a = m.M
	if iU != 0 {
		goto cD
	}
	bk = 570
	bl = iR + 2380
	goto M
aQ:
	iV = m.G1
	eh = Fn11367(m, b8)
	a = m.M
	if eh != 0 {
		w = eh
		goto aP
	}
	bk = 570
	bl = iV + 2380
	goto M
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cv:
	iZ = m.Env.PyObject_GetAttr(m, w, ei)
	a = m.M
	i = iZ
	goto cw
cx:
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto aR
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = el
	if el != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aR:
	em = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[271])))
	b9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[281])))
	i2 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, i1, b9, i2)
	a = m.M
	if aH == 0 {
		goto cE
	}
	en = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < en {
		x = aH
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = en + 1
	x = aH
aS:
	i8 = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[283])))
	i9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	et = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if et == 0 {
		goto cF
	}
	ja = m.T0[et].(func(*base.Module, int32, int32) int32)(m, x, es)
	a = m.M
	y = ja
cG:
	jc = m.G1
	if y != 0 {
		goto cH
	}
	bh = x
	bi = jc + 2380
	bj = X
R:
	ab = bh
	ac = 0
	ad = aq
	ae = bi
	af = i
	ag = bj
	goto d
cE:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aT
	}
	i3 = m.G1
	i4 = m.G16
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, eo, i5)
	a = m.M
	if i6 != 0 {
		goto cI
	}
	eq = i3 + 2380
cJ:
	er = 0
	ab = er
	ac = er
	ad = aq
	ae = eq
	af = i
	ag = X
	goto d
aT:
	i7 = m.G1
	ep = Fn11367(m, b9)
	a = m.M
	if ep != 0 {
		x = ep
		goto aS
	}
	eq = i7 + 2380
	goto cJ
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cF:
	jb = m.Env.PyObject_GetAttr(m, x, es)
	a = m.M
	y = jb
	goto cG
cH:
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto aU
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aU:
	jd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	je = m.G21
	if jd == je {
		goto cK
	}
	ar = 0
	eA = -2147483648
	aI = y
	eB = c6
cL:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	o = Fn11362(m, aI, eB, eA, cc)
	a = m.M
	if ar == cc {
		goto S
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eC {
		goto S
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD
	if eD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		goto aV
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF
	if eF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	jf = m.G1
	aJ = 0
	if o != 0 {
		goto cM
	}
	eG = 0
	ab = aJ
	ac = eG
	ad = aq
	ae = jf + 2380
	af = i
	ag = eG
	goto d
cK:
	ca = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ew {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ew + 1
cN:
	ex = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ex + 1
cO:
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto aW
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	ar = cb
	eA = 1
	aI = ca
	eB = b + 96
	goto cL
cM:
	jg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jh = m.G31
	if jg != jh {
		goto cP
	}
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if eH <= 1073741823 {
		goto cQ
	}
	k = o
T:
	jk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jk)+64))
	if eL == 0 {
		goto cR
	}
	eM = m.G1
	jl = m.Env.Py_EnterRecursiveCall(m, eM+11065)
	a = m.M
	if jl == 0 {
		goto cS
	}
	bh = aJ
	bi = eM + 2380
	bj = k
	goto R
aX:
	if 1073741823 < cd {
		k = a9
		goto T
	}
	eK = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eK
	if eK != 0 {
		k = a9
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = a9
	goto T
cP:
	ji = m.G1
	eJ = m.Env.PySequence_Tuple(m, o)
	a = m.M
	if eJ != 0 {
		goto cT
	}
	ab = aJ
	ac = o
	ad = aq
	ae = ji + 2380
	af = i
	ag = 0
	goto d
cQ:
	eI = eH + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eI
	cd = eI
	a9 = o
	goto aX
cT:
	jj = *(*int32)(unsafe.Add(a, uint32(o)))
	cd = jj
	a9 = eJ
	goto aX
cU:
	fc = m.G1
	jq = m.G19
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, fc+43629)
	a = m.M
	bh = aJ
	bi = fc + 2380
	bj = k
	goto R
aY:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eQ {
		goto aZ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eR
	if eR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto a0
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a0:
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eU {
		goto a1
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eV
	if eV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a1:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto U
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eW {
		goto U
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eX
	if eX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == eY {
		goto V
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eZ {
		goto V
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e0
	if e0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
V:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd == e1 {
		goto W
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e2 {
		goto W
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e3
	if e3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	e4 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	be = *(*int32)(unsafe.Add(a, uint32(e4)))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(e4))) = jp
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e5
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if be == e5 {
		goto X
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		goto X
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	if e7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
X:
	if bg == 0 {
		goto Y
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e8 {
		goto Y
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e9
	if e9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Y:
	if bf == 0 {
		as = Z
		at = Y
		goto g
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fa {
		as = Z
		at = Y
		goto g
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fb
	if fb != 0 {
		as = Z
		at = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	as = Z
	at = Y
	goto g
cR:
	jo = m.G1
	eO = 0
	eP = m.Env.PyObject_Call(m, i, k, eO)
	a = m.M
	if eP != 0 {
		ba = eP
		goto aY
	}
	ab = 0
	ac = eO
	ad = aq
	ae = jo + 2380
	af = i
	ag = k
	goto d
cS:
	eN = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, i, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		ba = eN
		goto aY
	}
	jm = m.G1
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn == 0 {
		goto cU
	}
	bh = aJ
	bi = jm + 2380
	bj = k
	goto R
cg:
	jy = m.Env.PyObject_GetAttr(m, g, fo)
	a = m.M
	ah = jy
	goto ch
ci:
	jA = m.G1
	fq = 0
	fr = m.Env.PySequence_Contains(m, ah, e)
	a = m.M
	if !(fq <= fr) {
		cf = fq
		cg = jA + 2380
		goto F
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fs {
		goto a2
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ft
	if ft != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fu
	if fr == fu {
		j = d
		v = e
		a1 = as
		a2 = at
		goto aw
	}
	goto bR
bf:
	ct = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fR + 1
cV:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aO != 0 {
		goto cW
	}
	cu = 0
a3:
	C = cu
	D = ct
	cv = B
	goto bg
cW:
	fS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fS {
		cu = aO
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fS + 1
	cu = aO
	goto a3
aj:
	aR = gn
	aS = 574
	goto q
bh:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto a4
	}
	jH = m.G16
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, fW, jI)
	a = m.M
	if jJ != 0 {
		goto cX
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fX
	gn = fX
	goto aj
a4:
	cx = Fn11367(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	if cx != 0 {
		L = cx
		goto bj
	}
	aR = 0
	aS = 574
	goto q
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
bk:
	jO = m.G9
	jP = m.Env.PyObject_SetAttr(m, L, fY, jO)
	a = m.M
	f0 = jP
	goto bl
al:
	ga = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = cv
	if bu == 0 {
		goto Z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gb {
		goto Z
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gc
	if gc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
Z:
	if D == 0 {
		goto aa
	}
	gd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gd {
		goto aa
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ge
	if ge != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	if C == 0 {
		goto ab
	}
	gf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gf {
		goto ab
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gg
	if gg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw == 0 {
		goto a5
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if jV == aw {
		goto a5
	}
	jW = m.Env.PyException_SetTraceback(m, bw, aw)
	a = m.M
a5:
	bx = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = bw
	if bx == 0 {
		goto ac
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gh {
		goto ac
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gi
	if gi != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ac:
	if bv == 0 {
		goto ad
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gj {
		goto ad
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gk
	if gk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ad:
	if aw == 0 {
		goto ae
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gl {
		goto ae
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gm
	if gm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	E = z
	p = b
	F = f
	G = aj
	H = ak
	I = A
	goto a
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f5 + 1
cY:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aQ = m.Env.PyObject_VectorcallMethod(m, jU, b+96, int32(-2147483647), cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f6 {
		goto a6
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aQ == 0 {
		aR = cy
		aS = 576
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f8 {
		goto a7
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f9
	if f9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto al
bv:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto a8
	}
	j0 = m.G16
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_GivenExceptionMatches(m, gH, j1)
	a = m.M
	if j2 != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j3 = m.G1
	E = N
	p = b
	F = h
	G = 574
	H = j3 + 2380
	I = O
	goto a
a8:
	cB = Fn11367(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	j4 = m.G1
	if cB != 0 {
		P = cB
		goto bx
	}
	E = N
	p = b
	F = h
	G = 574
	H = j4 + 2380
	I = O
	goto a
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
by:
	j9 = m.G9
	ka = m.Env.PyObject_SetAttr(m, P, gI, j9)
	a = m.M
	gK = ka
	goto bz
ap:
	gU = m.G5
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < gV {
		ax = N
		ay = gU
		am = b
		az = h
		aA = O
		goto an
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = gV + 1
	ax = N
	ay = gW
	am = b
	az = h
	aA = O
	goto an
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	gO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gO {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gO + 1
c0:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gP
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	aU = m.Env.PyObject_VectorcallMethod(m, kg, b+96, int32(-2147483647), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gQ {
		goto a9
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	if gR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kh = m.G1
	if aU == 0 {
		E = N
		p = b
		F = h
		G = 576
		H = kh + 2380
		I = O
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gS {
		goto ba
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gT
	if gT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto ap
bs:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	kj = m.G1
	E = bC
	p = b
	F = bE
	G = bF
	H = kj + 2380
	I = bG
	goto a
}
