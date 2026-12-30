//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p31"
	"unsafe"
)

func Fn1846(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, jN, b, dD, jO, jP, dE, r, bR, jQ, jR, e, dF, jS, dG, jT int32
	var dH, jU, jV, aD, bh, jW, ao, dI, jX, jY, c, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, bi, dR, dS, dT, dU, dV, dW, ac, dX, bj, jZ, j0, j1 int32
	var j2, ap, dY, j3, j4, bk, dZ, d0, d1, d2, d3, d4, j5, d5, j6, d6 int32
	var j7, j8, ad, aE, cE, V, d7, d8, j9, ka, kb, d9, ea, kc, kd, ke int32
	var cF, eb, kf, kg, kh, ki, ec, kj, ed, kk, kl, cG, km, kn, ko, kp int32
	var ee, cH, bS, ef, eg, eh, ei, ej, ek, el, kq, bT, kr, ks, kt, aq int32
	var em, ku, kv, bl, en, eo, ep, eq, er, es, kw, et, kx, eu, ky, kz int32
	var aF, bm, cI, ar, ev, ew, kA, kB, kC, cJ, ex, kD, kE, kF, kG, kH int32
	var bn, ey, ez, eA, eB, eC, eD, kI, eE, kJ, eF, kK, kL, aG, a5, cK int32
	var ae, eG, kM, kN, kO, kP, eH, eI, kQ, kR, kS, cL, eJ, kT, kU, kV int32
	var kW, kX, bo, eK, eL, eM, eN, eO, eP, eQ, kY, kZ, bU, k0, k1, k2 int32
	var as, eR, k3, k4, bp, eS, eT, eU, eV, k5, eW, k6, eX, k7, k8, aH int32
	var eY, cM, W, eZ, k9, la, lb, lc, e0, e1, ld, le, lf, e2, e3, lg int32
	var lh, li, cN, e4, lj, lk, ll, bq, br, lm, ln, bs, e5, e6, e7, e8 int32
	var e9, fa, fb, lo, bV, lp, lq, lr, at, fc, ls, lt, bt, fd, fe, ff int32
	var fg, fh, bW, lu, lv, d, fi, fj, lw, fk, lx, fl, ly, lz, q, fm int32
	var lA, fn, lB, lC, lD, lE, bu, cO, fo, fp, lF, fq, lG, lH, lI, lJ int32
	var lK, fr, lL, fs, lM, bv, ft, fu, lN, fv, bX, fw, fx, fy, lO, cP int32
	var fz, lP, lQ, bw, lR, fA, lS, fB, lT, lU, af, cQ, cR, lV, fC, lW int32
	var fD, lX, lY, ag, fE, fF, fG, cS, lZ, l1, cT, fH, fI, l2, fJ, l3 int32
	var fK, l4, l5, P, fL, l6, fM, l7, fN, l8, l9, aI, a6, bY, fO, ma int32
	var mb, aJ, fP, fQ, fR, mc, md, J, me, mf, ah, mg, mh, bZ, cU, fS int32
	var fT, fU, fV, bx, fW, cV, fX, fY, Q, fZ, f0, f1, f2, f3, b0, f4 int32
	var cW, mi, mj, cX, b1, f5, cY, cZ, c0, by, ai, f6, f7, f8, f9, mk int32
	var ml, mm, mn, mo, c1, ga, gb, mp, c2, mq, mr, ms, K, b2, mt, mu int32
	var mv, mw, mx, bz, gc, gd, ge, R, gf, gg, gh, gi, gj, gk, c3, my int32
	var mz, mA, L, G, H, mB, gl, mC, mD, gm, mE, gn, mF, mG, S, mH int32
	var gp, mI, mJ, mK, mL, gq, gr, mM, gs, gt, gu, aK, mN, bA, gv, mO int32
	var gw, mP, gx, mQ, mR, aj, c4, mS, gy, mT, gz, mU, mV, aL, c5, gA int32
	var gB, gC, mW, mX, a7, gD, gE, mY, a8, mZ, m0, s, gF, gG, gH, gI int32
	var m1, m2, gJ, gK, b3, gL, m3, gM, b4, gN, gO, bB, m4, m5, m6, m7 int32
	var c6, gP, gQ, m8, m9, na, bC, gR, bD, gS, c7, c8, gT, gU, gV, O int32
	var gW, gX, c9, nb, da, a9, bE, gY, gZ, g0, g1, nc, g2, g3, nd, ne int32
	var nf, b5, ng, nh, au, av, db, ni, nj, nk, nl, nm, g4, g5, aw, ax int32
	var bF, nn, no, np, bG, nq, ay, g6, g7, g8, nr, ns, b6, g9, ha, nt int32
	var b7, nu, nv, nw, nx, ny, hb, nz, nA, nB, nC, hc, hd, nD, he, nE int32
	var hf, nF, X, Y, T, hg, nG, nH, ak, bH, hh, nI, nJ, nK, Z, nL int32
	var hi, nM, hj, nN, nO, al, nP, hk, nQ, hl, nR, nS, az, nT, hm, nU int32
	var hn, nV, nW, aM, nX, nY, b8, b9, ho, hp, hq, hr, bI, hs, ht, dc int32
	var nZ, aN, hu, aa, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, ca, cb int32
	var cc, cd, ce, cf, dd, hF, n0, n1, aO, n2, n3, h, bJ, hG, hH, bK int32
	var n4, n5, U, n6, hI, n7, hJ, n8, n9, am, hK, oa, hL, ob, hM, oc int32
	var od, aP, hN, oe, of, bL, bM, hO, hP, de, df, hQ, hR, cg, ba, aA int32
	var ch, og, aQ, hS, bb, hT, hU, hV, hW, hX, hY, dg, hZ, h0, h1, h2 int32
	var oh, h3, oi, h4, oj, ok, aB, h5, h6, h7, ol, h8, om, h9, on, oo int32
	var aR, dh, di, dj, dk, ia, op, oq, dl, dm, ib, ic, id, ie, bc, ig int32
	var ci, ih, or, aS, ii, bN, ij, ik, il, im, in, io, ip, iq, ir, is int32
	var it, iu, iv, cj, iw, ix, iy, iz, iA, iB, ck, os, ot, bO, iC, iD int32
	var iE, iF, iG, iH, iI, dn, do, bP, aT, bd, iJ, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, iS, ou, ov, ow, ox, cl, cm, cn, ab, iT, iU, be, bf int32
	var bg, N, dp, dq, I, f, g, bQ, iV, iW, iX, iY, iZ, i0, i1, an int32
	var i2, i3, t, i, u, v, w, x, j, k, l, n, o, p, y, z int32
	var A, B, C, D, E, F, co, i4, i5, i6, i7, cp, i8, i9, cq, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, jp, jq, cD, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	_, _, _, _, _ = m7, na, nf, nB, nK
	aC = 0
	jN = m.G0
	b = jN - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dD + 1
bd:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[0])))
	dE = 0
	r = Fn1628(m, jP, dE, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	if r != 0 {
		goto be
	}
	i2 = aC
	i3 = 664
bf:
	t = 0
	i = i2
	u = t
	v = i3
	w = t
	x = t
	j = t
	k = t
	l = t
	n = t
	o = t
	p = t
	y = l0
	z = t
	A = t
	B = t
	C = t
	D = t
	E = t
	F = t
b:
	co = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if co == 0 {
		goto i
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i4 {
		goto i
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = i5
	if i5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i6 {
		goto j
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i7
	if i7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cp == 0 {
		goto k
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i8 {
		goto k
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = i9
	if i9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
k:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cq == 0 {
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ja {
		goto l
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jb
	if jb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jc {
		goto m
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jd
	if jd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	je = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < je {
		goto n
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jf
	if jf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	jg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jg {
		goto o
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jh
	if jh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ji {
		goto p
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jj
	if jj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	jk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jk {
		goto q
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jl
	if jl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	jm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jm {
		goto r
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jn
	if jn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	jo = m.G1
	Fn1639(m, jo+43222, v, jo+787)
	a = m.M
	dr = 0
	ds = u
	dt = w
	du = x
	dv = y
	dw = z
	dx = A
	dy = B
	dz = C
	dA = D
	dB = E
	dC = F
bg:
	if r == 0 {
		cD = dr
		aU = ds
		aV = dt
		aW = du
		aX = dv
		aY = dw
		aZ = dx
		a0 = dy
		a1 = dz
		a2 = dA
		a3 = dB
		a4 = dC
		goto s
	}
	cr = dr
	cs = ds
	ct = dt
	cu = du
	cv = dv
	cw = dw
	cx = dx
	cy = dy
	cz = dz
	cA = dA
	cB = dB
	cC = dC
bh:
	jp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jp {
		cD = cr
		aU = cs
		aV = ct
		aW = cu
		aX = cv
		aY = cw
		aZ = cx
		a0 = cy
		a1 = cz
		a2 = cA
		a3 = cB
		a4 = cC
		goto s
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jq
	if jq != 0 {
		cD = cr
		aU = cs
		aV = ct
		aW = cu
		aX = cv
		aY = cw
		aZ = cx
		a0 = cy
		a1 = cz
		a2 = cA
		a3 = cB
		a4 = cC
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	cD = cr
	aU = cs
	aV = ct
	aW = cu
	aX = cv
	aY = cw
	aZ = cx
	a0 = cy
	a1 = cz
	a2 = cA
	a3 = cB
	a4 = cC
s:
	if aV == 0 {
		goto t
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jr {
		goto t
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = js
	if js != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if aU == 0 {
		goto u
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jt {
		goto u
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ju
	if ju != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	if a4 == 0 {
		goto v
	}
	jv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jv {
		goto v
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jw
	if jw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a3 == 0 {
		goto w
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jx {
		goto w
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jy
	if jy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	if a2 == 0 {
		goto x
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jz {
		goto x
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jA
	if jA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	if a1 == 0 {
		goto y
	}
	jB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jB {
		goto y
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jC
	if jC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
y:
	if a0 == 0 {
		goto z
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jD {
		goto z
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jE
	if jE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if aW == 0 {
		goto A
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jF {
		goto A
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jG
	if jG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jH {
		goto B
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jI
	if jI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	if aY == 0 {
		goto C
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jJ {
		goto C
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jK
	if jK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
C:
	if aX == 0 {
		goto D
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jL {
		goto D
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jM
	if jM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	m.G0 = b + 144
	return cD
be:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[1])))
	e = Fn1628(m, jR, bR, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	if e == 0 {
		i2 = bR
		i3 = 665
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dF + 1
bi:
	jS = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[2])))
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if dH == 0 {
		goto bj
	}
	jU = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, r, dG)
	a = m.M
	aD = jU
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	if aD != 0 {
		goto bl
	}
	bh = 0
	dR = bh
	dS = bh
	dT = bh
	dU = bh
	dV = bh
	dW = r
bm:
	ac = 0
	i = 0
	u = ac
	v = 667
	w = e
	x = ac
	j = dR
	k = dS
	l = dT
	n = dU
	o = dV
	p = dW
	y = l0
	z = ac
	A = ac
	B = ac
	C = ac
	D = ac
	E = ac
	F = ac
	goto b
bj:
	jV = m.Env.PyObject_GetAttr(m, r, dG)
	a = m.M
	aD = jV
	goto bk
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bj = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j2
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	if ap == 0 {
		goto bp
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dY {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dY + 1
bq:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[10])))
	bk = m.Env.PyObject_VectorcallMethod(m, j4, b+80, int32(-2147483646), ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto N
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto O
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if bk != 0 {
		goto br
	}
bp:
	f = 0
	g = 668
a:
	bQ = 0
	iV = f
	iW = g
	iX = bQ
	iY = bQ
	iZ = bQ
	i0 = bQ
	i1 = bQ
bs:
	an = 0
	i = iV
	u = c
	v = iW
	w = e
	x = an
	j = iX
	k = iY
	l = iZ
	n = i0
	o = i1
	p = an
	y = l0
	z = an
	A = an
	B = an
	C = an
	D = an
	E = an
	F = an
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	jW = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	if ao == 0 {
		dQ = r
		goto bt
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI + 1
bu:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[4])))
	c = m.Env.PyObject_VectorcallMethod(m, jY, b+80, int32(-2147483647), ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	dL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dL {
		goto Q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dM
	if dM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto R
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP
	if dP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if c != 0 {
		goto bn
	}
	dQ = dN
bt:
	bi = 0
	dR = bi
	dS = bi
	dT = bi
	dU = bi
	dV = bi
	dW = dQ
	goto bm
br:
	d3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d3 {
		goto S
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d4
	if d4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
S:
	j5 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[10])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if d6 == 0 {
		goto bv
	}
	j7 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	ad = j7
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	aE = 670
	cE = 0
	if ad == cE {
		f = cE
		g = aE
		goto a
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V == 0 {
		f = cE
		g = aE
		goto a
	}
	d7 = 0
	d8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[11])))
	ka = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[12])))
	kb = m.Env.PyDict_SetItem(m, V, j9, ka)
	a = m.M
	if kb < d7 {
		f = d7
		g = aE
		goto a
	}
	d9 = 0
	ea = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[13])))
	kd = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[14])))
	ke = m.Env.PyDict_SetItem(m, V, kc, kd)
	a = m.M
	if ke < d9 {
		f = d9
		g = aE
		goto a
	}
	cF = 0
	eb = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[15])))
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[16])))
	kh = m.Env.PyDict_SetItem(m, V, kf, kg)
	a = m.M
	if kh < cF {
		f = cF
		g = aE
		goto a
	}
	ki = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[17])))
	kj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(kj)+64))
	if ed == 0 {
		goto bx
	}
	kk = m.G1
	kl = m.Env.Py_EnterRecursiveCall(m, kk+15237)
	a = m.M
	if kl != 0 {
		goto E
	}
	cG = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, ad, ec, V)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cG == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	bS = cG
bz:
	ef = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ef {
		goto T
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eg
	if eg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eh {
		goto U
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ei
	if ei != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	ej = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ej {
		goto V
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ek
	if ek != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kq = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kq
	bT = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kt
	aq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	if aq == 0 {
		goto bB
	}
	em = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < em {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = em + 1
bC:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[10])))
	bl = m.Env.PyObject_VectorcallMethod(m, kv, b+80, int32(-2147483646), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto W
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eo
	if eo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if bl != 0 {
		goto bD
	}
bB:
	f = 0
	g = 673
	goto a
bv:
	j8 = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	ad = j8
	goto bw
bx:
	cH = m.Env.PyObject_Call(m, ad, ec, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cH
	if cH == 0 {
		f = cF
		g = aE
		goto a
	}
	bS = cH
	goto bz
E:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	f = ee
	g = aE
	goto a
by:
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km != 0 {
		goto E
	}
	kn = m.G1
	ko = m.G12
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.Env.PyErr_SetString(m, kp, kn+46857)
	a = m.M
	goto E
bD:
	er = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < er {
		goto Y
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = es
	if es != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Y:
	kw = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[10])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if eu == 0 {
		goto bE
	}
	ky = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	aF = ky
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	bm = 675
	cI = 0
	if aF == cI {
		f = cI
		g = bm
		goto a
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	if ar == 0 {
		f = cI
		g = bm
		goto a
	}
	ev = 0
	ew = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[22])))
	kB = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[23])))
	kC = m.Env.PyDict_SetItem(m, ar, kA, kB)
	a = m.M
	if kC < ev {
		f = ev
		g = bm
		goto a
	}
	cJ = 0
	ex = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[15])))
	kE = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[24])))
	kF = m.Env.PyDict_SetItem(m, ar, kD, kE)
	a = m.M
	if kF < cJ {
		f = cJ
		g = bm
		goto a
	}
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[25])))
	bn = Fn1673(m, aF, kH, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	if bn == 0 {
		f = cJ
		g = bm
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ey {
		goto Z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ez
	if ez != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eC {
		goto ab
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eD
	if eD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ab:
	kI = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[10])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eF == 0 {
		goto bG
	}
	kK = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	aG = kK
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	a5 = 678
	cK = 0
	if aG == cK {
		f = cK
		g = a5
		goto a
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ae
	if ae == 0 {
		f = cK
		g = a5
		goto a
	}
	eG = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[26])))
	kO = m.G36
	kP = m.Env.PyDict_SetItem(m, ae, kN, kO)
	a = m.M
	if kP < eG {
		f = eG
		g = a5
		goto a
	}
	eH = 0
	eI = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[11])))
	kR = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[27])))
	kS = m.Env.PyDict_SetItem(m, ae, kQ, kR)
	a = m.M
	if kS < eH {
		f = eH
		g = a5
		goto a
	}
	cL = 0
	eJ = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[15])))
	kU = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[28])))
	kV = m.Env.PyDict_SetItem(m, ae, kT, kU)
	a = m.M
	if kV < cL {
		f = cL
		g = a5
		goto a
	}
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[29])))
	bo = Fn1673(m, aG, kX, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	if bo == 0 {
		f = cL
		g = a5
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eK {
		goto ac
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eL
	if eL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eM {
		goto ad
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eN
	if eN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kY
	kZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kZ
	bU = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k2
	as = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	if as == 0 {
		goto bJ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eR {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eR + 1
bK:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[10])))
	bp = m.Env.PyObject_VectorcallMethod(m, k4, b+80, int32(-2147483646), as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	Fn1613(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eS {
		goto af
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eT
	if eT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if bp != 0 {
		goto bL
	}
bJ:
	f = 0
	g = 680
	goto a
bE:
	kz = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	aF = kz
	goto bF
bG:
	kL = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	aG = kL
	goto bH
bL:
	eU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eU {
		goto ag
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eV
	if eV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ag:
	k5 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[10])))
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if eX == 0 {
		goto bM
	}
	k7 = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	aH = k7
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	eY = 684
	cM = 0
	if aH == cM {
		f = cM
		g = eY
		goto a
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	if W == 0 {
		bq = cM
		goto e
	}
	eZ = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[26])))
	lb = m.G36
	lc = m.Env.PyDict_SetItem(m, W, la, lb)
	a = m.M
	if lc < eZ {
		bq = eZ
		goto e
	}
	e0 = 0
	e1 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[11])))
	le = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[34])))
	lf = m.Env.PyDict_SetItem(m, W, ld, le)
	a = m.M
	if lf < e0 {
		bq = e0
		goto e
	}
	e2 = 0
	e3 = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[35])))
	lh = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[36])))
	li = m.Env.PyDict_SetItem(m, W, lg, lh)
	a = m.M
	if li < e2 {
		bq = e2
		goto e
	}
	cN = 0
	e4 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[15])))
	lk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[37])))
	ll = m.Env.PyDict_SetItem(m, W, lj, lk)
	a = m.M
	if cN <= ll {
		goto bO
	}
	bq = cN
e:
	br = 0
	iV = bq
	iW = 685
	iX = br
	iY = br
	iZ = br
	i0 = br
	i1 = br
	goto bs
bM:
	k8 = m.Env.PyObject_GetAttr(m, c, eW)
	a = m.M
	aH = k8
	goto bN
bO:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[38])))
	bs = Fn1673(m, aH, ln, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	if bs == 0 {
		f = cN
		g = eY
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	e9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e9 {
		goto aj
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fa
	if fa != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fb + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	lo = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lo
	bV = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lr
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	if at == 0 {
		goto bQ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fc {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fc + 1
bR:
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[10])))
	bt = m.Env.PyObject_VectorcallMethod(m, lt, b+80, int32(-2147483646), at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	Fn1613(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fd {
		goto ak
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fe
	if fe != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if bt != 0 {
		goto bS
	}
bQ:
	f = 0
	g = 687
	goto a
bS:
	ff = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ff {
		goto al
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fg
	if fg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
al:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bW = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[41])))
	d = m.Env.PyObject_VectorcallMethod(m, lv, b+80, int32(-2147483646), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	Fn1613(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	if d == 0 {
		f = bW
		g = 689
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fi {
		goto am
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fj
	if fj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
am:
	lw = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[5])))
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if fl == 0 {
		goto bU
	}
	ly = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, d, fk)
	a = m.M
	q = ly
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	fm = 691
	if q == 0 {
		dp = bW
		dq = fm
		goto F
	}
	lA = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[7])))
	if q != fn {
		goto bW
	}
	bX = 1
G:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		goto an
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fy
	if bX == fy {
		goto bX
	}
	lO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[42])))
	fz = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fz {
		bw = cP
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fz + 1
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[42])))
	bw = lQ
bY:
	lR = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[43])))
	lS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if fB == 0 {
		goto bZ
	}
	lT = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, e, fA)
	a = m.M
	af = lT
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	cQ = 693
	cR = 0
	if af == cR {
		be = cR
		bf = cQ
		bg = bw
		goto d
	}
	lV = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[44])))
	lW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if fD == 0 {
		goto b1
	}
	lX = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, af, fC)
	a = m.M
	ag = lX
b2:
	if ag == 0 {
		be = cR
		bf = cQ
		bg = bw
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fE {
		goto ao
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	if fF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fG + 1
b3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[45])))
	cT = m.Env.PyObject_VectorcallMethod(m, l1, b+80, int32(-2147483647), cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cT
	Fn1613(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cS
	fH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fH {
		goto ap
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fI
	if fI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	if cT != 0 {
		goto b4
	}
	iT = cQ
	iU = bw
b5:
	be = 0
	bf = iT
	bg = iU
d:
	N = 0
	i = be
	u = c
	v = bf
	w = e
	x = N
	j = N
	k = N
	l = N
	n = N
	o = N
	p = N
	y = d
	z = N
	A = N
	B = N
	C = N
	D = N
	E = N
	F = bg
	goto b
bU:
	lz = m.Env.PyObject_GetAttr(m, d, fk)
	a = m.M
	q = lz
	goto bV
F:
	I = 0
	i = dp
	u = c
	v = dq
	w = e
	x = I
	j = I
	k = I
	l = I
	n = I
	o = I
	p = I
	y = d
	z = I
	A = I
	B = I
	C = I
	D = I
	E = I
	F = I
	goto b
bW:
	lB = m.G5
	if q == lB {
		bX = 0
		goto G
	}
	lC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lD = m.G17
	if lC != lD {
		goto b6
	}
	lE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lE != 1 {
		goto b7
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cO = bu & 32
	fo = int32(uint32(bu)>>2) & 7
	if fo == 1 {
		goto b8
	}
	if fo != 2 {
		goto b9
	}
	if cO == 0 {
		goto ca
	}
	if bu&64 != 0 {
		goto cb
	}
	fp = 28
cc:
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(q+fp))))
	bv = lF
f:
	if bv == 45 {
		ft = 1
		goto cd
	}
b7:
	ft = 0
cd:
	bX = ft
	goto G
b6:
	fu = 0
	lN = m.Env.PyObject_RichCompare(m, q, fn, int32(2))
	a = m.M
	fv = Fn1759(m, lN)
	a = m.M
	if fv < fu {
		dp = fu
		dq = fm
		goto F
	}
	bX = fv
	goto G
b9:
	if cO == 0 {
		goto ce
	}
	if bu&64 != 0 {
		goto cf
	}
	fr = 28
cg:
	fs = q + fr
ch:
	lM = *(*int32)(unsafe.Add(a, uint32(fs)))
	bv = lM
	goto f
ca:
	lJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(lJ))))
	bv = lK
	goto f
b8:
	if cO == 0 {
		goto ci
	}
	if bu&64 != 0 {
		goto cj
	}
	fq = 28
ck:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(q+fq))))
	bv = lG
	goto f
cb:
	fp = 20
	goto cc
ci:
	lH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	bv = lI
	goto f
cj:
	fq = 20
	goto ck
ce:
	lL = *(*int32)(unsafe.Add(a, uint32(q)+28))
	fs = lL
	goto ch
cf:
	fr = 20
	goto cg
H:
	mB = m.G5
	gl = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < gl {
		goto cl
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = gl + 1
cl:
	mD = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[46])))
	mE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gn == 0 {
		goto cm
	}
	mF = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, d, gm)
	a = m.M
	S = mF
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	mH = m.G5
	gp = 701
	if S != 0 {
		goto co
	}
	cl = 0
	cm = gp
	cn = mH
I:
	ab = 0
	i = cl
	u = c
	v = cm
	w = e
	x = ab
	j = ab
	k = ab
	l = ab
	n = ab
	o = ab
	p = ab
	y = d
	z = ab
	A = ab
	B = ab
	C = cn
	D = L
	E = G
	F = H
	goto b
cp:
	Fn1613(m, cY)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	Fn1613(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c3
	Fn1613(m, c0)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn1793(m, b0, my, mz, mA)
	a = m.M
	L = Q
	G = c3
	H = P
	goto H
b4:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gk
	L = gk
	G = cT
	H = bw
	goto H
bX:
	l2 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[5])))
	l3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if fK == 0 {
		goto cq
	}
	l4 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, d, fJ)
	a = m.M
	P = l4
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	if P != 0 {
		goto cs
	}
	dp = 0
	dq = 695
	goto F
bZ:
	lU = m.Env.PyObject_GetAttr(m, e, fA)
	a = m.M
	af = lU
	goto b0
b1:
	lY = m.Env.PyObject_GetAttr(m, af, fC)
	a = m.M
	ag = lY
	goto b2
cq:
	l5 = m.Env.PyObject_GetAttr(m, d, fJ)
	a = m.M
	P = l5
	goto cr
cs:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fL
	l6 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[5])))
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if fN == fL {
		goto ct
	}
	l8 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, d, fM)
	a = m.M
	aI = l8
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	a6 = 696
	if aI == 0 {
		iT = a6
		iU = P
		goto b5
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	fO = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = Fn1637(m, mb, b+84, -2147483646, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	fP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fP {
		goto aq
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fQ
	if fQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fR
	if aJ == fR {
		be = bY
		bf = a6
		bg = P
		goto d
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[49])))
	J = Fn1848(m, aJ, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	if J == 0 {
		be = bY
		bf = a6
		bg = P
		goto d
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[50])))
	ah = Fn1848(m, aJ, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	if ah == 0 {
		goto ar
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mh = m.G43
	if mg == mh {
		goto cv
	}
	bx = ah
	fW = -2147483648
	cV = 0
	fX = b + 84
cw:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
	Q = Fn1637(m, bx, fX, fW, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn1613(m, cV)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fZ {
		goto as
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f0
	if f0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
as:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f1
	if Q == f1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f2 {
		goto at
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f3
	if f3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
at:
	b0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1798(m, b0, b+124, b+120, b+116)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4 + 1
cx:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[45])))
	cX = m.Env.PyObject_VectorcallMethod(m, mj, b+80, int32(-2147483647), cW)
	a = m.M
	Fn1613(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cW
	if cX != 0 {
		goto cy
	}
	b1 = 0
	Fn1613(m, b1)
	a = m.M
	Fn1613(m, b1)
	a = m.M
	Fn1613(m, b1)
	a = m.M
	f5 = m.G1
	Fn1639(m, f5+43222, 697, f5+787)
	a = m.M
	Fn1792(m, b0, b+132, b+140, b+128)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	by = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if by == b1 {
		goto J
	}
	ai = Fn1673(m, J, by, 0)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
av:
	if ai == 0 {
		goto J
	}
	mk = m.G31
	if ai == mk {
		goto aw
	}
	ml = m.G30
	if ai == ml {
		goto aw
	}
	mm = m.G5
	if ai != mm {
		goto cz
	}
aw:
	mn = m.G31
	c1 = base.B2i32(ai == mn)
cA:
	ga = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ga {
		goto ax
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gb
	if gb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	if c1 < 0 {
		goto J
	}
	if c1 != 0 {
		goto cp
	}
	mp = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1662(m, mp, cY, cZ, c0)
	a = m.M
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
J:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn1793(m, b0, mq, mr, ms)
	a = m.M
	K = 0
	i = K
	u = c
	v = a6
	w = e
	x = K
	j = K
	k = K
	l = K
	n = K
	o = K
	p = K
	y = d
	z = K
	A = K
	B = K
	C = K
	D = Q
	E = K
	F = P
	goto b
ct:
	l9 = m.Env.PyObject_GetAttr(m, d, fM)
	a = m.M
	aI = l9
	goto cu
ar:
	gh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gh {
		goto ay
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gi
	if gi != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gj
	be = gj
	bf = a6
	bg = P
	goto d
cv:
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fS {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fS + 1
cB:
	fT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fT {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fT + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	fU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fU {
		goto az
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fV
	if fV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	bx = bZ
	fW = 1
	cV = cU
	fX = b + 80
	goto cw
cy:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	mt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn1613(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	mu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1613(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	mv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn1613(m, mv)
	a = m.M
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[51])))
	bz = Fn1673(m, J, mx, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	gc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	if bz != 0 {
		goto cD
	}
	R = 0
	i = ge
	u = c
	v = a6
	w = e
	x = R
	j = R
	k = R
	l = R
	n = R
	o = R
	p = R
	y = d
	z = R
	A = R
	B = R
	C = R
	D = Q
	E = cX
	F = P
	goto b
cz:
	mo = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	c1 = mo
	goto cA
cD:
	gf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gf {
		goto aB
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gg
	if gg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	L = Q
	G = cX
	H = P
	goto H
cm:
	mG = m.Env.PyObject_GetAttr(m, d, gm)
	a = m.M
	S = mG
	goto cn
co:
	mI = m.G31
	if S == mI {
		goto aC
	}
	mJ = m.G30
	if S == mJ {
		goto aC
	}
	mK = m.G5
	if S != mK {
		goto cE
	}
aC:
	mL = m.G31
	gs = base.B2i32(S == mL)
cF:
	gt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gt {
		goto aD
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gu
	if gu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aD:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	mN = m.G5
	if gs == aK {
		X = aK
		Y = aK
		T = mN
		goto aE
	}
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1798(m, bA, b+136, b+116, b+120)
	a = m.M
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gv
	mO = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[46])))
	mP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gx == gv {
		goto cG
	}
	mQ = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, d, gw)
	a = m.M
	aj = mQ
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	c4 = 0
	if aj == c4 {
		au = c4
		av = c4
		goto c
	}
	mS = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[52])))
	mT = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if gz == 0 {
		goto cI
	}
	mU = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, aj, gy)
	a = m.M
	aL = mU
cJ:
	c5 = 0
	if aL == c5 {
		au = c5
		av = c5
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto aF
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	gC = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[53])))
	a7 = Fn1673(m, aL, mX, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	if a7 != 0 {
		goto cK
	}
	au = aL
	av = gC
c:
	Fn1613(m, av)
	a = m.M
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = db
	Fn1613(m, au)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn1613(m, ni)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = db
	nj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn1613(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = db
	nk = m.G25
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn1791(m, bA, nl)
	a = m.M
	if nm != 0 {
		goto cL
	}
	iS = 703
cM:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1793(m, bA, ou, ov, ow)
	a = m.M
	ox = m.G5
	cl = 0
	cm = iS
	cn = ox
	goto I
cE:
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	mM = m.G5
	if gr < gq {
		cl = gq
		cm = gp
		cn = mM
		goto I
	}
	gs = gr
	goto cF
aE:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hg
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[54])))
	ak = Fn1635(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	bH = 710
	if ak == hg {
		goto aG
	}
	if G != 0 {
		goto cN
	}
	hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = hh + 69333
	nI = m.G27
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, hh+11032, b)
	a = m.M
	Z = 0
	i = Z
	u = c
	v = bH
	w = e
	x = X
	j = Z
	k = Z
	l = Z
	n = Z
	o = Z
	p = Z
	y = d
	z = Z
	A = Z
	B = Y
	C = T
	D = L
	E = Z
	F = H
	goto b
cG:
	mR = m.Env.PyObject_GetAttr(m, d, gw)
	a = m.M
	aj = mR
	goto cH
cO:
	hc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hc {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hc + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = ax
	hd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hd {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hd + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = aw
	nD = m.G5
	he = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < he {
		goto aH
	}
	nE = m.G5
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = hf
	if hf != 0 {
		goto aH
	}
	nF = m.G5
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	X = aw
	Y = ax
	T = bG
	goto aE
cL:
	g6 = m.G1
	Fn1639(m, g6+43222, 703, g6+787)
	a = m.M
	Fn1792(m, bA, b+128, b+140, b+132)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g7 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	g8 = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[56])))
	b6 = m.Env.PyObject_VectorcallMethod(m, ns, b+80, int32(-2147483646), int32(0))
	a = m.M
	Fn1613(m, c)
	a = m.M
	if b6 != 0 {
		goto cS
	}
	iS = 705
	goto cM
g:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	nn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn1613(m, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	no = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn1613(m, no)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	np = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1613(m, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	nq = m.G5
	if bG != 0 {
		goto cO
	}
	ay = 0
	i = bF
	u = c
	v = 708
	w = e
	x = aw
	j = ay
	k = ay
	l = ay
	n = ay
	o = ay
	p = ay
	y = d
	z = ay
	A = ay
	B = ax
	C = nq
	D = L
	E = G
	F = H
	goto b
cT:
	g4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g4 {
		aw = bE
		ax = a9
		goto g
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g5
	if g5 != 0 {
		aw = bE
		ax = a9
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aw = bE
	ax = a9
	goto g
cI:
	mV = m.Env.PyObject_GetAttr(m, aj, gy)
	a = m.M
	aL = mV
	goto cJ
cK:
	gD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gD {
		goto aI
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gE
	if gE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aI:
	mY = m.G36
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mY
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	s = Fn1637(m, m0, b+84, -2147483646, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1613(m, a8)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gF {
		goto aJ
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gG
	if gG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aJ:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gH
	if s == gH {
		b5 = a8
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m1 = m.G21
	if gI == m1 {
		goto cU
	}
	m2 = m.G20
	if gI != m2 {
		goto cV
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gJ != 2 {
		bB = gJ
		goto aK
	}
	gK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gL {
		gM = gK
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gL + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gM = m3
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gN {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gN + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b4
	c7 = b4
	c8 = b3
aL:
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gT {
		goto aM
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	if gU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	aw = c7
	ax = c8
	goto g
cY:
	ng = m.T0[da].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	nh = Fn1761(m, ng)
	a = m.M
	if 0 <= nh {
		goto cT
	}
	au = O
	av = bE
	goto c
h:
	au = 0
	av = b5
	goto c
cV:
	gV = 0
	O = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if O == gV {
		au = gV
		av = a8
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gW {
		goto aN
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gX
	if gX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c9
	nb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	da = *(*int32)(unsafe.Add(a, uint32(nb)+112))
	a9 = m.T0[da].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	if a9 == c9 {
		gY = c9
		goto cZ
	}
	bE = m.T0[da].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bE != 0 {
		goto cY
	}
	gY = 1
cZ:
	gZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gZ {
		goto aO
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g0
	if g0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	g1 = 0
	nc = Fn1762(m)
	a = m.M
	if nc != 0 {
		b5 = g1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY
	g2 = m.G1
	if a9 != 0 {
		goto c0
	}
	g3 = 24710
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g2 + g3
	nd = m.G25
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, g2+49421, b+64)
	a = m.M
	b5 = g1
	goto h
c2:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bC
	gR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gR {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gR + 1
c3:
	bD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	gS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gS {
		c7 = bD
		c8 = bC
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gS + 1
	c7 = bD
	c8 = bC
	goto aL
aK:
	if bB < 3 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	m4 = m.G1
	m5 = m.G25
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, m4+98363, b+32)
	a = m.M
	au = 0
	av = a8
	goto c
cU:
	gO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gO == 2 {
		goto c2
	}
	bB = gO
	goto aK
c4:
	c6 = 0
	if bB < c6 {
		b5 = c6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	gP = m.G1
	if bB != 0 {
		goto c5
	}
	gQ = 24710
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP + gQ
	m8 = m.G25
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, gP+49421, b+48)
	a = m.M
	au = 0
	av = c6
	goto c
c5:
	gQ = 98896
	goto c6
c0:
	g3 = 98896
	goto c1
cS:
	g9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g9 {
		goto aP
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ha
	if ha != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aP:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn1613(m, nt)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	nu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn1613(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	nv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn1613(m, nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	nw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1793(m, bA, nw, nx, ny)
	a = m.M
	hb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hb + 31031
	nz = m.G27
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, hb+11032, b+16)
	a = m.M
	nC = m.G5
	cl = b7
	cm = 708
	cn = nC
	goto I
aQ:
	iR = 0
	i = iJ
	u = c
	v = iK
	w = e
	x = X
	j = iL
	k = iM
	l = iN
	n = iO
	o = iP
	p = iQ
	y = d
	z = iR
	A = iR
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
aG:
	bd = 0
	iJ = bd
	iK = bH
	iL = aK
	iM = bd
	iN = bd
	iO = bd
	iP = bd
	iQ = bd
	goto aQ
cN:
	nL = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[58])))
	nM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if hj == 0 {
		goto c7
	}
	nN = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, d, hi)
	a = m.M
	al = nN
c8:
	if al == 0 {
		goto aG
	}
	nP = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[59])))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if hl == 0 {
		goto c9
	}
	nR = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, d, hk)
	a = m.M
	az = nR
da:
	if az != 0 {
		goto db
	}
	cb = 0
	cc = bH
	cd = aK
	ce = al
K:
	cf = 0
	iJ = cb
	iK = cc
	iL = cd
	iM = cf
	iN = cf
	iO = cf
	iP = cf
	iQ = ce
	goto aQ
c7:
	nO = m.Env.PyObject_GetAttr(m, d, hi)
	a = m.M
	al = nO
	goto c8
c9:
	nS = m.Env.PyObject_GetAttr(m, d, hk)
	a = m.M
	az = nS
	goto da
dc:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	hF = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[61])))
	aO = Fn1628(m, n1, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	if aO == dd {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[60])))
	h = Fn1783(m, aO, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	if h == 0 {
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ + 1
	if bJ == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	hG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hG {
		goto aS
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hH
	if hH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aS:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[62])))
	U = Fn1635(m, n5)
	a = m.M
	if U != 0 {
		goto dd
	}
	dn = 0
	do = bK
aT:
	bP = 0
	i = dn
	u = c
	v = 713
	w = e
	x = X
	j = do
	k = bP
	l = bP
	n = bP
	o = bP
	p = bP
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
db:
	nT = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[63])))
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if hn == 0 {
		goto de
	}
	nV = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, d, hm)
	a = m.M
	aM = nV
df:
	if aM != 0 {
		goto dg
	}
	cb = az
	cc = 711
	cd = aK
	ce = al
	goto K
de:
	nW = m.Env.PyObject_GetAttr(m, d, hm)
	a = m.M
	aM = nW
	goto df
dg:
	nX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nY = m.G43
	if nX == nY {
		goto dh
	}
	bI = ak
	hs = b + 80 | 4
	ht = -2147483645
	dc = 0
di:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	nZ = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[64])))
	if aN != 0 {
		goto dj
	}
	cb = az
	cc = bH
	cd = aM
	ce = al
	goto K
dh:
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ho {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ho + 1
dk:
	hp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hp {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hp + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b9
	hq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hq {
		goto aU
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hr
	if hr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	bI = b9
	hs = b + 80
	ht = 4
	dc = b8
	goto di
dj:
	hu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hu {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hu + 1
dm:
	aa = m.Env.PyObject_Vectorcall(m, bI, hs, ht, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	Fn1613(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hv {
		goto aV
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hw
	if hw != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aV:
	hx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	hz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hz {
		goto aX
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA
	if hA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	hB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hB {
		goto aY
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hC
	if hC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aY:
	hD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hD {
		goto aZ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hE
	if hE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aZ:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	if aa != 0 {
		goto dc
	}
	cb = ca
	cc = bH
	cd = ca
	ce = ca
	goto K
aR:
	aT = 0
	i = dd
	u = c
	v = 712
	w = e
	x = X
	j = aT
	k = aT
	l = aT
	n = aT
	o = aT
	p = aT
	y = d
	z = aT
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
dd:
	n6 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[65])))
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if hJ == 0 {
		goto dn
	}
	n8 = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, d, hI)
	a = m.M
	am = n8
do:
	if am == 0 {
		dn = U
		do = bK
		goto aT
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hK + 1
dp:
	oa = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[66])))
	ob = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if hM == 0 {
		goto dq
	}
	oc = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, e, hL)
	a = m.M
	aP = oc
dr:
	hN = 714
	if aP != 0 {
		goto ds
	}
	dh = hN
	di = bK
	dj = 0
	dk = h
a0:
	ia = 0
	i = U
	u = c
	v = dh
	w = e
	x = X
	j = di
	k = dj
	l = dk
	n = ia
	o = ia
	p = am
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
dn:
	n9 = m.Env.PyObject_GetAttr(m, d, hI)
	a = m.M
	am = n9
	goto do
dq:
	od = m.Env.PyObject_GetAttr(m, e, hL)
	a = m.M
	aP = od
	goto dr
dt:
	op = *(*int32)(unsafe.Add(a, uint32(U)+4))
	oq = m.G43
	if op == oq {
		goto du
	}
	bc = U
	ig = b + 80 | 4
	ci = 0
	ih = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	or = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[67])))
	if aS == 0 {
		iw = bc
		ix = ci
		iy = aB
		iz = aR
		iA = am
		goto dw
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ii {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ii + 1
dx:
	bN = m.Env.PyObject_Vectorcall(m, bc, ig, ih, aS)
	a = m.M
	Fn1613(m, ci)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ij {
		goto a1
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ik
	if ik != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	il = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < il {
		goto a2
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = im
	if im != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < in {
		goto a3
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = io
	if io != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a3:
	ip = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ip {
		goto a4
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iq
	if iq != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a4:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto a5
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a5:
	it = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < it {
		goto a6
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iu
	if iu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	iv = 0
	if bN != 0 {
		goto dy
	}
	cj = 0
	iw = iv
	ix = cj
	iy = cj
	iz = cj
	iA = cj
dw:
	iB = 0
	i = iw
	u = c
	v = 713
	w = e
	x = X
	j = ix
	k = iB
	l = iy
	n = iB
	o = iz
	p = iA
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
ds:
	oe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	of = m.G43
	if oe == of {
		goto dz
	}
	cg = b + 84
	ba = 0
	aA = h
	ch = -2147483648
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	og = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[68])))
	if aQ == 0 {
		hZ = ba
		h0 = aA
		h1 = aP
		goto dA
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hS {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hS + 1
dB:
	bb = m.Env.PyObject_Vectorcall(m, aA, cg, ch, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	Fn1613(m, ba)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hT {
		goto a7
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hU
	if hU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a7:
	hV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hV {
		goto a8
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hW
	if hW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a8:
	hX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hX {
		goto a9
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hY
	if hY != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a9:
	if bb != 0 {
		goto dC
	}
	dg = 0
	hZ = dg
	h0 = dg
	h1 = dg
dA:
	h2 = 0
	i = U
	u = c
	v = hN
	w = e
	x = X
	j = h2
	k = hZ
	l = h0
	n = h1
	o = h2
	p = am
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
dz:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hO {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hO + 1
dD:
	hP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hP {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hP + 1
dE:
	de = 1
	df = b + 80
	hQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hQ {
		cg = df
		ba = bM
		aA = bL
		ch = de
		goto M
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hR
	if hR != 0 {
		cg = df
		ba = bM
		aA = bL
		ch = de
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cg = df
	ba = bM
	aA = bL
	ch = de
	goto M
dC:
	oh = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[69])))
	oi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if h4 == 0 {
		goto dF
	}
	oj = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, d, h3)
	a = m.M
	aB = oj
dG:
	h5 = 715
	h6 = 0
	if aB != 0 {
		goto dH
	}
	h7 = 0
	dh = h5
	di = h6
	dj = h7
	dk = h7
	goto a0
dF:
	ok = m.Env.PyObject_GetAttr(m, d, h3)
	a = m.M
	aB = ok
	goto dG
dH:
	ol = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[70])))
	om = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if h9 == 0 {
		goto dI
	}
	on = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, d, h8)
	a = m.M
	aR = on
dJ:
	if aR != 0 {
		goto dt
	}
	dh = h5
	di = h6
	dj = 0
	dk = aB
	goto a0
dI:
	oo = m.Env.PyObject_GetAttr(m, d, h8)
	a = m.M
	aR = oo
	goto dJ
du:
	dl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ib {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = ib + 1
dK:
	ic = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ic {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ic + 1
dL:
	id = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < id {
		goto ba
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ie
	if ie != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ba:
	bc = dl
	ig = b + 80
	ci = dm
	ih = 2
	goto dv
dy:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = Fn1637(m, ot, b+84, -2147483647, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	Fn1613(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	iC = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iC {
		goto bb
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iD
	if iD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bb:
	if bO == 0 {
		dn = iv
		do = 0
		goto aT
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iE {
		goto bc
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iF
	if iF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iG = m.G5
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < iH {
		cr = iG
		cs = c
		ct = e
		cu = X
		cv = d
		cw = h
		cx = aa
		cy = Y
		cz = T
		cA = L
		cB = G
		cC = H
		goto bh
	}
	iI = m.G5
	*(*int32)(unsafe.Add(a, uint32(iI))) = iH + 1
	dr = iI
	ds = c
	dt = e
	du = X
	dv = d
	dw = h
	dx = aa
	dy = Y
	dz = T
	dA = L
	dB = G
	dC = H
	goto bg
}
func Fn4102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, jD, b, jE, cb, cc, dq, jF, jG, ah, bw, jH, jI, jJ, bx, dr int32
	var c, C, D, E, jK, ds, jL, dt, jM, jN, F, du, cd, jO, jP, jQ int32
	var jR, dv, dw, dx, dy, dz, jS, dA, jT, dB, jU, jV, u, R, dC, dD int32
	var jW, jX, h, dE, ce, dF, dG, dH, P, dI, jY, jZ, dJ, dK, a4, dL int32
	var j0, dM, cf, dN, dO, a5, j1, j2, j3, j4, cg, dP, dQ, j5, j6, j7 int32
	var a6, dR, ch, dS, dT, dU, ci, a7, a8, dV, v, dW, dX, cj, j8, ck int32
	var au, a9, dY, dZ, d0, cl, j9, d1, d2, ka, kb, kc, d3, kd, ke, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ba, d, e, ee, ef, eg, eh int32
	var ei, ej, kf, ek, kg, el, kh, ki, ai, av, em, aw, kj, en, kk, eo int32
	var kl, km, aj, ax, ep, eq, er, es, ak, et, eu, ev, ew, ex, kn, ey int32
	var ko, ez, kp, kq, eA, eB, eC, eD, w, kr, cm, al, ks, eE, cn, eF int32
	var co, eG, kt, W, f, g, ku, eH, kv, eI, kw, kx, G, eJ, ky, kz int32
	var eK, kA, kB, kC, n, eL, eM, kD, kE, kF, kG, eN, eO, eP, eQ, kH int32
	var by, kI, bz, kJ, kK, H, eR, eS, kL, kM, bb, eT, cp, eU, eV, eW int32
	var eX, eY, eZ, kN, kO, I, e0, e1, kP, kQ, bc, e2, cq, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, cr, fk int32
	var fl, bd, fm, x, cs, fn, kR, j, kS, am, kT, J, kU, kV, kW, be int32
	var ct, cu, fo, fp, cv, cw, fq, cx, kX, cy, fr, kY, fs, cz, ft, cA int32
	var cB, fu, fv, cC, fw, kZ, y, bA, k0, k1, fx, cD, fy, k2, fz, k3 int32
	var k4, s, cE, cF, fA, an, fB, fC, k5, k6, bB, fD, fE, fF, fG, fH int32
	var fI, ay, fJ, fK, k7, fL, k8, fM, k9, la, Q, az, fN, ao, lb, fO int32
	var lc, fP, ld, le, ap, aA, fQ, fR, fS, fT, aq, fU, fV, fW, fX, lf int32
	var fY, lg, fZ, lh, li, f0, f1, f2, f3, cG, f4, f5, cH, f6, f7, f8 int32
	var bC, f9, ga, gb, bD, gc, gd, ge, gf, gg, gh, gi, k, l, gj, bE int32
	var lj, lk, bf, gk, gl, bF, ll, cI, ar, X, lm, gm, ln, lo, lp, lq int32
	var lr, cJ, gn, cK, gp, ls, gq, cL, gr, lt, lu, cM, lv, cN, gs, lw int32
	var i, lx, as, ly, K, lz, lA, lB, bg, cO, cP, gt, gu, cQ, cR, gv int32
	var cS, lC, cT, gw, lD, gx, cU, gy, cV, cW, gz, gA, cX, gB, lE, z int32
	var bG, lF, lG, gC, gD, gE, aB, bH, bI, lH, lI, bJ, gF, gG, gH, gI int32
	var bK, bL, bM, bN, gJ, gK, gL, lJ, bh, at, Y, lK, gM, lL, lM, lN int32
	var lO, lP, cY, gN, cZ, gO, lQ, gP, c0, gQ, lR, lS, c1, gR, A, gS int32
	var gT, gU, lT, lU, bO, gV, gW, gX, gY, lV, gZ, lW, c2, g0, g1, g2 int32
	var g3, c3, g4, g5, g6, g7, g8, bi, g9, S, c4, lX, ha, hb, c5, hc int32
	var bj, hd, c6, he, hf, lY, hg, lZ, hh, l4, l5, L, hi, l6, l7, l8 int32
	var l9, hj, hk, hl, hm, hn, ma, ho, mb, hp, mc, md, t, c7, c8, hq int32
	var me, hr, mf, hs, mg, mh, aC, mi, mj, bk, ht, hu, hv, hw, hx, hy int32
	var bP, hz, hA, mk, hB, ml, hC, mm, mn, N, hD, mo, mp, mq, mr, hE int32
	var hF, hG, hH, hI, hJ, hK, ms, mt, mu, hL, bl, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, aD, c9, aE, hU, hV, hW, bQ, hX, hY, hZ, h0, h1, h2 int32
	var aF, bR, bS, mv, mw, bT, h3, h4, h5, h6, h7, h8, da, h9, B, ia int32
	var mx, ib, my, ic, mz, mA, O, id, mB, mC, bU, ie, db, ig, ih, ii int32
	var ij, ik, mD, il, mE, dc, im, in, io, ip, dd, iq, ir, is, bm, it int32
	var T, de, mF, iu, iv, df, iw, bn, ix, dg, iy, iz, iA, iB, bo, iC int32
	var iD, bV, iE, iF, iG, iH, mG, iI, mH, iJ, mI, mJ, aG, aH, aI, iK int32
	var aJ, dh, aK, iL, iM, iN, bW, iO, iP, iQ, iR, iS, iT, aL, bX, bY int32
	var mK, mL, bZ, iU, iV, iW, iX, iY, iZ, di, aM, aN, aO, aP, b0, bp int32
	var bq, i0, i1, dj, dk, i2, b1, b2, b3, b4, Z, aa, ab, ac, ad, ae int32
	var af, ag, i3, b5, i4, i5, i6, i7, i8, i9, ja, o, p, q, r, dl int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, U, V, jb, jc, jd, je, aY, aZ int32
	var dm, dn, do, a0, a1, a2, b6, jf, jg, jh, ji, b7, jj, jk, b8, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, br, a3, bs, bt, ju, jv, jw, jx int32
	var b9, jy, jz, jA, jB, ca, mM, mN, mO, jC, bu, bv int32
	var mP int64
	_, _, _, _, _, _, _, _ = jJ, j4, j7, kc, lI, mw, mL, mO
	dp = 0
	jD = m.G0
	b = jD - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dp
	jE = m.G1
	mP = *(*int64)(unsafe.Add(a, uint32(jE)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mP
	if l3 == dp {
		goto as
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb < 0 {
		goto e
	}
	if cb == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto bC
	default:
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca + 3081
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca + 98896
	mM = m.G10
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_Format(m, mN, ca+98279, b+48)
	a = m.M
e:
	jC = m.G1
	Fn3792(m, jC+3030, 1324, jC+969)
	a = m.M
	bu = 0
	bv = b
n:
	m.G0 = bv + 160
	return bu
bE:
	if ah == 0 {
		goto e
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jA {
		goto e
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jB
	if jB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
y:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	D = C
	E = C
o:
	jK = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[73])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if dt == 0 {
		goto bF
	}
	jM = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	F = jM
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	du = 1325
	cd = 0
	if F == cd {
		U = du
		V = cd
		goto d
	}
	jO = m.G31
	if F == jO {
		goto au
	}
	jP = m.G30
	if F == jP {
		goto au
	}
	jQ = m.G5
	if F != jQ {
		goto bH
	}
au:
	jR = m.G31
	dx = base.B2i32(F == jR)
bI:
	dy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dy {
		goto av
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dz
	if dz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if dx != 0 {
		goto bJ
	}
	k = E
	l = D
p:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gj + 1
bK:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bf = m.Env.PyObject_VectorcallMethod(m, lk, b+112, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	gk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gk {
		goto aw
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gl
	if gl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if bf != 0 {
		goto bL
	}
	o = k
	p = 1347
	q = bE
	r = l
a:
	dl = 0
	aQ = dl
	aR = b
	aS = o
	aT = p
	aU = q
	aV = dl
	aW = r
	aX = dl
h:
	aY = aQ
	aZ = aR
	dm = aW
	dn = aS
	do = aT
	a0 = aU
	a1 = aV
	a2 = aX
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ)+156))
	if b6 == 0 {
		goto z
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jf {
		goto z
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jg
	if jg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
z:
	if a2 == 0 {
		goto A
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jh {
		goto A
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ji
	if ji != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(aZ)+152))
	if b7 == 0 {
		goto B
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jj {
		goto B
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jk
	if jk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)+148))
	if b8 == 0 {
		goto C
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jl {
		goto C
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jm
	if jm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
C:
	if a0 == 0 {
		goto D
	}
	jn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jn {
		goto D
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jo
	if jo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
D:
	if a1 == 0 {
		goto E
	}
	jp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jp {
		goto E
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jq
	if jq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jr {
		goto F
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = js
	if js != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	jt = m.G1
	Fn3792(m, jt+3030, do, jt+969)
	a = m.M
	br = 0
	a3 = aZ
	bs = dm
	bt = dn
bM:
	if bt == 0 {
		goto G
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ju {
		goto G
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jv
	if jv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jw {
		goto H
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jx
	if jx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)+108))
	if b9 == 0 {
		bu = br
		bv = a3
		goto n
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jy {
		bu = br
		bv = a3
		goto n
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jz
	if jz != 0 {
		bu = br
		bv = a3
		goto n
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bu = br
	bv = a3
	goto n
as:
	if l2 != 1 {
		goto bD
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dr + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	c = bx
	goto y
at:
	jF = m.G1
	jG = Fn3958(m, l3, l1+l2<<2, b+112, b+108, l2, cb, jF+3081)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jG < 0 {
		goto bE
	}
	if l2 != 0 {
		c = ah
		goto y
	}
	if ah != 0 {
		c = ah
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw + 3081
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw + 98896
	jH = m.G10
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_Format(m, jI, bw+98279, b+80)
	a = m.M
	goto e
bC:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dq + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	goto at
ay:
	je = 0
	aY = je
	aZ = b
	dm = D
	dn = E
	do = jb
	a0 = jc
	a1 = jd
	a2 = je
	goto ax
d:
	jb = U
	jc = V
	jd = 0
	goto ay
az:
	ja = 0
	aQ = ja
	aR = b
	aS = d
	aT = av
	aU = P
	aV = ja
	aW = e
	aX = aw
	goto h
i:
	i3 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = W
	if b5 == 0 {
		goto I
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i4 {
		goto I
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = i5
	if i5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i6 {
		goto J
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i7
	if i7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if g == 0 {
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		aW = af
		aX = ag
		goto h
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i8 {
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		aW = af
		aX = ag
		goto h
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i9
	if i9 != 0 {
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		aW = af
		aX = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aQ = Z
	aR = aa
	aS = ab
	aT = ac
	aU = ad
	aV = ae
	aW = af
	aX = ag
	goto h
q:
	Z = b1
	aa = b
	ab = d
	ac = b2
	ad = b3
	ae = b4
	af = e
	ag = 0
	goto i
K:
	i2 = 0
	b1 = dj
	b2 = dk
	b3 = i2
	b4 = i2
	goto q
aA:
	i1 = 0
	Z = ay
	aa = b
	ab = d
	ac = az
	ad = i1
	ae = i1
	af = e
	ag = Q
	goto i
j:
	i0 = 0
	b1 = i0
	b2 = bp
	b3 = bq
	b4 = i0
	goto q
f:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = b0
	*(*int32)(unsafe.Add(a, uint32(aP))) = b0
	*(*int32)(unsafe.Add(a, uint32(aM))) = b0
	bp = aO
	bq = b0
	goto j
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	Fn3793(m, bm, b+144, b+140, b+136)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto aC
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aC:
	iN = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = dh
	if bW == 0 {
		goto L
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iO {
		goto L
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iP
	if iP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
L:
	if aK == 0 {
		goto M
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iQ {
		goto M
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iR
	if iR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
M:
	if aJ == 0 {
		goto N
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iS {
		goto N
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iT
	if iT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bY == 0 {
		goto aD
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if mK == aL {
		goto aD
	}
	mL = m.Env.PyException_SetTraceback(m, bY, aL)
	a = m.M
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	*(*int32)(unsafe.Add(a, uint32(bm)+88)) = bY
	if bZ == 0 {
		goto O
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iU {
		goto O
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iV
	if iV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
O:
	if bX == 0 {
		goto P
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iW {
		goto P
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iX
	if iX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
P:
	if aL == 0 {
		goto Q
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iY {
		goto Q
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iZ
	if iZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = di
	aM = b + 124
	aN = b + 128
	aO = 1338
	aP = b + 132
	goto f
r:
	iK = 0
	aJ = iK
	dh = de
	aK = iK
	goto aB
g:
	br = aG
	a3 = b
	bs = aI
	bt = aH
	goto bM
k:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = W
	if bV == iC {
		goto R
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iE {
		goto R
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iF
	if iF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
R:
	if f == 0 {
		goto S
	}
	iG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iG {
		goto S
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iH
	if iH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	mG = m.G5
	if g == 0 {
		aG = mG
		aH = d
		aI = e
		goto g
	}
	iI = *(*int32)(unsafe.Add(a, uint32(g)))
	mH = m.G5
	if 1073741823 < iI {
		aG = mH
		aH = d
		aI = e
		goto g
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iJ
	mI = m.G5
	if iJ != 0 {
		aG = mI
		aH = d
		aI = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	mJ = m.G5
	aG = mJ
	aH = d
	aI = e
	goto g
aE:
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	bo = iA
	goto k
s:
	h9 = m.G1
	Fn3792(m, h9+3030, x, h9+969)
	a = m.M
	Fn3793(m, w, b+156, b+152, b+148)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ia = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ia {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ia + 1
bP:
	mx = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[75])))
	my = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if ic == 0 {
		goto bQ
	}
	mz = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, c, ib)
	a = m.M
	O = mz
bR:
	if O == 0 {
		goto aF
	}
	id = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < id {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = id + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	bU = m.Env.PyObject_VectorcallMethod(m, mC, b+112, int32(-2147483646), int32(0))
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ie {
		goto T
	}
	db = ie + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		ih = db
		goto bT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ig {
		goto T
	}
	ih = ig
bT:
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ii
	if ii != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	if bU == 0 {
		goto aF
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aG:
	mD = m.G5
	il = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < il {
		goto bU
	}
	mE = m.G5
	*(*int32)(unsafe.Add(a, uint32(mE))) = il + 1
bU:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	im = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < io {
		goto aI
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ip
	if ip != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iq = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iq {
		goto aJ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ir
	if ir != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(B)))
	if is <= 1073741823 {
		goto bV
	}
	bo = b + 124
	goto k
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn3793(m, bi, b+124, b+128, b+132)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto aL
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aL:
	hW = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c9
	if bQ == 0 {
		goto U
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hX {
		goto U
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hY
	if hY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
U:
	if aE == 0 {
		goto V
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hZ {
		goto V
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h0
	if h0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
V:
	if aD == 0 {
		goto W
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h1 {
		goto W
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h2
	if h2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
W:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS == 0 {
		goto aM
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if mv == aF {
		goto aM
	}
	mw = m.Env.PyException_SetTraceback(m, bS, aF)
	a = m.M
aM:
	bT = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	*(*int32)(unsafe.Add(a, uint32(bi)+88)) = bS
	if bT == 0 {
		goto X
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h3 {
		goto X
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h4
	if h4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
X:
	if bR == 0 {
		goto Y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h5 {
		goto Y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h6
	if h6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	if aF == 0 {
		goto Z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h7 {
		goto Z
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h8
	if h8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = da
	aM = b + 144
	aN = b + 140
	aO = 1343
	aP = b + 136
	goto f
t:
	hT = 0
	aD = hT
	c9 = c4
	aE = hT
	goto aK
bL:
	he = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < he {
		goto aN
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hf
	if hf != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aN:
	lY = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[73])))
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if hh == 0 {
		goto bW
	}
	l4 = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, hg)
	a = m.M
	L = l4
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	hi = 1348
	if L == 0 {
		o = k
		p = hi
		q = bE
		r = l
		goto a
	}
	l6 = m.G31
	if L == l6 {
		goto aO
	}
	l7 = m.G30
	if L == l7 {
		goto aO
	}
	l8 = m.G5
	if L != l8 {
		goto bY
	}
aO:
	l9 = m.G31
	hl = base.B2i32(L == l9)
bZ:
	hm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hm {
		goto aP
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hn
	if hn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if hl != 0 {
		goto aa
	}
	ma = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[77])))
	mb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if hp == 0 {
		goto b0
	}
	mc = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, c, ho)
	a = m.M
	t = mc
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	c7 = 1349
	c8 = 0
	if t == c8 {
		o = k
		p = c7
		q = c8
		r = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	hq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hq + 1
b2:
	me = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[78])))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if hs == 0 {
		goto b3
	}
	mg = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, c, hr)
	a = m.M
	aC = mg
b4:
	if aC == 0 {
		o = k
		p = c7
		q = c8
		r = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	bk = m.Env.PyObject_VectorcallMethod(m, mj, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	ht = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ht {
		goto aQ
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hu
	if hu != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hv {
		goto aR
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hw
	if hw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	hx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hx {
		goto aS
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hy
	if hy != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aS:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	if bk == bP {
		o = k
		p = c7
		q = bP
		r = l
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hz {
		goto aT
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hA
	if hA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aT:
	mk = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[80])))
	ml = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if hC == 0 {
		goto b5
	}
	mm = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, c, hB)
	a = m.M
	N = mm
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	hD = 1350
	if N == 0 {
		o = k
		p = hD
		q = bP
		r = l
		goto a
	}
	mo = m.G31
	if N == mo {
		goto aU
	}
	mp = m.G30
	if N == mp {
		goto aU
	}
	mq = m.G5
	if N != mq {
		goto b7
	}
aU:
	mr = m.G31
	hG = base.B2i32(N == mr)
b8:
	hH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hH {
		goto aV
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hI
	if hI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aV:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hJ
	if hG == hJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK + 1
b9:
	ms = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ms
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	hL = 0
	bl = m.Env.PyObject_VectorcallMethod(m, mu, b+112, int32(-2147483646), hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	hM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hM {
		goto aW
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hN
	if hN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bl != 0 {
		goto ca
	}
	o = k
	p = 1351
	q = hL
	r = l
	goto a
cb:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ll = m.G63
	cI = 0
	if bF == cI {
		i = cI
		goto aX
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	X = *(*int32)(unsafe.Add(a, uint32(ll)))
	if ar == X {
		goto s
	}
	lm = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lm)+84))
	if gm&67108864 == 0 {
		goto cc
	}
	ln = Fn3811(m, ar, X)
	a = m.M
	cM = ln
aY:
	if cM != 0 {
		goto s
	}
	lv = *(*int32)(unsafe.Add(a, uint32(w)+88))
	cN = lv
cd:
	if cN == 0 {
		i = cI
		goto aX
	}
	gs = cN
ce:
	lw = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	i = lw
aX:
	lx = m.G64
	as = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = m.G65
	if i == as {
		goto ab
	}
	K = *(*int32)(unsafe.Add(a, uint32(ly)))
	if i == K {
		goto ab
	}
	lz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto aZ
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lB&64 == 0 {
		goto aZ
	}
	if as == 0 {
		goto cf
	}
	bg = 1
	if i == as {
		z = bg
		goto b
	}
	if i == K {
		z = bg
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cO != 0 {
		goto cg
	}
	cP = i
ch:
	if cP == 0 {
		goto ci
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if gt != as {
		cP = gt
		goto ch
	}
	z = bg
b:
	bG = z
ac:
	gC = bG
cj:
	if gC == 0 {
		goto ck
	}
ab:
	gD = m.G1
	Fn3792(m, gD+3030, x, gD+969)
	a = m.M
	Fn3793(m, w, b+148, b+152, b+156)
	a = m.M
	gE = m.Env.PyThreadState_Get(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bI == 0 {
		goto a0
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if lH == aB {
		goto a0
	}
	lI = m.Env.PyException_SetTraceback(m, bI, aB)
	a = m.M
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(gE)+88))
	*(*int32)(unsafe.Add(a, uint32(gE)+88)) = bI
	if bJ == 0 {
		goto ad
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gF {
		goto ad
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gG
	if gG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ad:
	if bH == 0 {
		goto ae
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gH {
		goto ae
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gI
	if gI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ae:
	bK = 1341
	bL = b + 156
	bM = b + 152
	bN = b + 148
	if aB == 0 {
		aM = bL
		aN = bM
		aO = bK
		aP = bN
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gJ {
		aM = bL
		aN = bM
		aO = bK
		aP = bN
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gK
	if gK != 0 {
		aM = bL
		aN = bM
		aO = bK
		aP = bN
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aM = bL
	aN = bM
	aO = bK
	aP = bN
	goto f
l:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	fn = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if fn == cs {
		j = cs
		goto cl
	}
	kR = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	j = kR
cl:
	kS = m.G77
	am = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = m.G76
	if j == am {
		goto af
	}
	J = *(*int32)(unsafe.Add(a, uint32(kT)))
	if j == J {
		goto af
	}
	kU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+84))
	if -1 < kV {
		goto a1
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if kW&64 == 0 {
		goto a1
	}
	if am == 0 {
		goto cm
	}
	be = 1
	if j == am {
		y = be
		goto c
	}
	if j == J {
		y = be
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if ct != 0 {
		goto cn
	}
	cu = j
co:
	if cu == 0 {
		goto cp
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if fo != am {
		cu = fo
		goto co
	}
	y = be
c:
	bA = y
ag:
	fx = bA
cq:
	if fx == 0 {
		goto cb
	}
af:
	cD = m.G1
	Fn3792(m, cD+3030, x, cD+969)
	a = m.M
	Fn3793(m, w, b+148, b+152, b+156)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[73])))
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if fz == 0 {
		goto cr
	}
	k3 = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	s = k3
cs:
	cE = 1334
	cF = 0
	if s == cF {
		dj = cF
		dk = cE
		goto K
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fA + 1
ct:
	an = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if an != 0 {
		goto cu
	}
	b1 = cF
	b2 = cE
	b3 = s
	b4 = s
	goto q
m:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	x = bd
	goto l
cv:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fj
	cr = 1329
	fk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fk {
		x = cr
		goto l
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fl
	if fl != 0 {
		x = cr
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	x = cr
	goto l
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fh {
		goto a2
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fi
	if fi != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	x = 1329
	goto l
bF:
	jN = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	F = jN
	goto bG
bH:
	dv = 0
	dw = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dv <= dw {
		dx = dw
		goto bI
	}
	jb = du
	jc = 0
	jd = dv
	goto ay
bJ:
	jS = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[73])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if dB == 0 {
		goto cx
	}
	jU = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	u = jU
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	R = 1326
	if u == 0 {
		U = R
		V = cd
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dC + 1
cz:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	h = m.Env.PyObject_VectorcallMethod(m, jX, b+112, int32(-2147483647), dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dE {
		goto ah
	}
	ce = dE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		dG = ce
		goto cA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto ah
	}
	dG = dF
cA:
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	if h == P {
		U = R
		V = P
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jY = m.G21
	if dI == jY {
		goto cB
	}
	jZ = m.G20
	if dI != jZ {
		goto cC
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dJ != 2 {
		a5 = dJ
		goto a3
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dL {
		dM = dK
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dL + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dM = j0
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	cf = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if dN <= 1073741823 {
		dT = dN
		dU = a4
		ci = cf
		goto a4
	}
	a7 = a4
	a8 = cf
a5:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if dV <= 1073741823 {
		goto cE
	}
	ba = b + 156
	d = a7
	e = a8
u:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = ee
	if E == ee {
		goto ai
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto ai
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eh
	if D == eh {
		goto aj
	}
	ei = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ei {
		goto aj
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ej
	if ej != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	kf = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[83])))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if el == 0 {
		goto cF
	}
	kh = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	ai = kh
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	av = 1327
	if ai == 0 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	em = m.Env.PyObject_Size(m, d)
	a = m.M
	if em == -1 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	aw = m.Env.PyLong_FromSsize_t(m, em)
	a = m.M
	if aw == 0 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	kj = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[84])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if eo == 0 {
		goto cH
	}
	kl = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, c, en)
	a = m.M
	aj = kl
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	if aj == 0 {
		goto az
	}
	ax = Fn4097(m, aw, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	if ax == 0 {
		goto az
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ep {
		goto a6
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq
	if eq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto a7
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	ak = Fn4079(m, ai, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	if ak == 0 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < et {
		goto a8
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eu
	if eu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ev {
		goto a9
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ew
	if ew != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a9:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ex
	kn = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[83])))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ko)+76))
	if ez == ex {
		goto cJ
	}
	kp = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, c, ey, ak)
	a = m.M
	eA = kp
cK:
	eB = 0
	if eA < eB {
		o = d
		p = av
		q = eB
		r = e
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eC {
		goto ba
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eD
	if eD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(w)+92))
	cm = kr
cL:
	al = *(*int32)(unsafe.Add(a, uint32(cm)))
	if al == 0 {
		goto cM
	}
	ks = m.G5
	if al != ks {
		goto cN
	}
cM:
	eE = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if eE != 0 {
		cm = eE
		goto cL
	}
	cn = 0
	W = cn
	f = cn
	g = cn
cO:
	ku = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[85])))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if eI == 0 {
		goto cP
	}
	kw = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, eH)
	a = m.M
	G = kw
cQ:
	if G != 0 {
		goto cR
	}
	bd = 1329
	goto m
cx:
	jV = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	u = jV
	goto cy
bb:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	ba = eb
	d = ec
	e = ed
	goto u
cE:
	d8 = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	d9 = b + 156
	if d8 != 0 {
		ba = d9
		d = a7
		e = a8
		goto u
	}
	ea = h
	eb = d9
	ec = a7
	ed = a8
	goto bb
cC:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	if v == 0 {
		U = R
		V = P
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto bc
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bc:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	j8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	au = m.T0[ck].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	if au == cj {
		dY = cj
		goto cS
	}
	a9 = m.T0[ck].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if a9 != 0 {
		goto cT
	}
	dY = 1
cS:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dZ {
		goto bd
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d0
	if d0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bd:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cl
	j9 = Fn3973(m)
	a = m.M
	if j9 != 0 {
		U = R
		V = cl
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dY
	d1 = m.G1
	if au != 0 {
		goto cU
	}
	d2 = 24710
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1 + d2
	ka = m.G25
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, d1+49421, b+32)
	a = m.M
	U = R
	V = cl
	goto d
a4:
	*(*int32)(unsafe.Add(a, uint32(ci))) = dT + 1
	a7 = dU
	a8 = ci
	goto a5
cW:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a6
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dR {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dR + 1
cX:
	ch = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= dS {
		a7 = a6
		a8 = ch
		goto a5
	}
	dT = dS
	dU = a6
	ci = ch
	goto a4
a3:
	if a5 < 3 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j1 = m.G1
	j2 = m.G25
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+98363, b)
	a = m.M
	U = R
	V = P
	goto d
cB:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dO == 2 {
		goto cW
	}
	a5 = dO
	goto a3
cY:
	cg = 0
	if a5 < cg {
		U = R
		V = cg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	dP = m.G1
	if a5 == 1 {
		goto cZ
	}
	dQ = 24710
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dP + dQ
	j5 = m.G25
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, dP+49421, b+16)
	a = m.M
	U = R
	V = cg
	goto d
cZ:
	dQ = 98896
	goto c0
cT:
	d3 = 0
	kd = m.T0[ck].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ke = Fn3972(m, kd, 2)
	a = m.M
	if d3 <= ke {
		goto c1
	}
	d4 = 0
	aY = d4
	aZ = b
	dm = D
	dn = E
	do = R
	a0 = d4
	a1 = d3
	a2 = a9
	goto ax
cU:
	d2 = 98896
	goto cV
c1:
	d5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(d5 <= 1073741823) {
		ba = b + 148
		d = au
		e = a9
		goto u
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	d7 = b + 148
	if d6 == 0 {
		ea = v
		eb = d7
		ec = au
		ed = a9
		goto bb
	}
	ba = d7
	d = au
	e = a9
	goto u
cF:
	ki = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	ai = ki
	goto cG
cH:
	km = m.Env.PyObject_GetAttr(m, c, en)
	a = m.M
	aj = km
	goto cI
cJ:
	kq = m.Env.PyObject_SetAttr(m, c, ey, ak)
	a = m.M
	eA = kq
	goto cK
cN:
	eF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eF {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eF + 1
c2:
	co = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eG {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eG + 1
c3:
	kt = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	W = al
	f = co
	g = kt
	goto cO
cP:
	kx = m.Env.PyObject_GetAttr(m, c, eH)
	a = m.M
	G = kx
	goto cQ
cR:
	eJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ky = m.G9
	kz = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[86])))
	if eJ == ky {
		goto c4
	}
	kA = m.G28
	if eJ != kA {
		goto c5
	}
c4:
	kB = Fn4096(m, G, eK)
	a = m.M
	n = kB
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	if n == 0 {
		goto cw
	}
	eL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eL {
		goto be
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eM
	if eM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	kD = m.G31
	if n == kD {
		goto bf
	}
	kE = m.G30
	if n == kE {
		goto bf
	}
	kF = m.G5
	if n != kF {
		goto c7
	}
bf:
	kG = m.G31
	eO = base.B2i32(n == kG)
c8:
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto bg
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bg:
	kH = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[87])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if eO == 0 {
		goto c9
	}
	if bz == 0 {
		goto da
	}
	kJ = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	H = kJ
db:
	eR = 1330
	if H == 0 {
		bd = eR
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eS + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	bb = m.Env.PyObject_VectorcallMethod(m, kM, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if eT < 1073741824 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
ak:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	if bb == eX {
		bd = eR
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eY {
		goto v
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eZ
	if eZ == 0 {
		e9 = bb
		goto bh
	}
v:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fa
	if f == fa {
		goto al
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto al
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if W == 0 {
		goto am
	}
	fd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fd {
		goto am
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fe
	if fe != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	if g == 0 {
		D = e
		E = d
		goto o
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		D = e
		E = d
		goto o
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		D = e
		E = d
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = e
	E = d
	goto o
c5:
	kC = m.Env.PyObject_GetItem(m, G, eK)
	a = m.M
	n = kC
	goto c6
c7:
	eN = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eN < 0 {
		goto cv
	}
	eO = eN
	goto c8
bh:
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	goto v
c9:
	if bz == 0 {
		goto de
	}
	kN = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	I = kN
df:
	e0 = 1332
	if I == 0 {
		bd = e0
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e1 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = e1 + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	bc = m.Env.PyObject_VectorcallMethod(m, kQ, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	e2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if e2 < 1073741824 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
an:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e6
	if bc == e6 {
		bd = e0
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e8
	if e8 != 0 {
		goto v
	}
	e9 = bc
	goto bh
da:
	kK = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	H = kK
	goto db
dd:
	cp = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp == 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eV = cp
dj:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto ak
di:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eU {
		goto ak
	}
	eV = eU
	goto dj
de:
	kO = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	I = kO
	goto df
dh:
	cq = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e4 = cq
dl:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e5
	if e5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto an
dk:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e3 {
		goto an
	}
	e4 = e3
	goto dl
a1:
	k0 = m.Env.PyErr_GivenExceptionMatches(m, j, am)
	a = m.M
	if k0 != 0 {
		goto af
	}
	k1 = m.Env.PyErr_GivenExceptionMatches(m, j, J)
	a = m.M
	fx = k1
	goto cq
cm:
	fs = 1
	if j == J {
		y = fs
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cz == 0 {
		goto dm
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if 1 <= ft {
		goto dn
	}
	bA = 0
	goto ag
cp:
	kX = m.G14
	if am == kX {
		y = be
		goto c
	}
	cy = j
do:
	if cy == 0 {
		goto dp
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cy)+128))
	if fr != J {
		cy = fr
		goto do
	}
	y = be
	goto c
cn:
	fp = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if !(1 <= fp) {
		bA = 0
		goto ag
	}
	cv = ct + 16
	cw = fp + -1
dq:
	fq = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = base.B2i32(fq == am) | base.B2i32(fq == J)
	if cx != 0 {
		y = cx
		goto c
	}
	if cw != 0 {
		cv = cv + 4
		cw = cw + -1
		goto dq
	}
	y = cx
	goto c
dp:
	kY = m.G14
	bA = base.B2i32(J == kY)
	goto ag
dm:
	cC = j
dr:
	if cC == 0 {
		goto ds
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if fw != J {
		cC = fw
		goto dr
	}
	y = fs
	goto c
dn:
	cA = cz + 16
	cB = ft + -1
dt:
	fu = *(*int32)(unsafe.Add(a, uint32(cA)))
	fv = base.B2i32(fu == J)
	if fu == J {
		y = fv
		goto c
	}
	if cB != 0 {
		cA = cA + 4
		cB = cB + -1
		goto dt
	}
	y = fv
	goto c
ds:
	kZ = m.G14
	y = base.B2i32(J == kZ)
	goto c
cr:
	k4 = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	s = k4
	goto cs
cu:
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fB {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fB + 1
du:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = d
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fC + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	bB = m.Env.PyObject_VectorcallMethod(m, k6, b+112, int32(-2147483646), int32(0))
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fD {
		goto bi
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fE
	if fE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bi:
	fF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fF {
		goto bj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fG
	if fG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bj:
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto bk
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bk:
	ay = 0
	if bB == ay {
		dj = ay
		dk = cE
		goto K
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fJ {
		goto bl
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fK
	if fK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bl:
	k7 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[83])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if fM == 0 {
		goto dw
	}
	k9 = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, c, fL)
	a = m.M
	Q = k9
dx:
	az = 1335
	if Q == 0 {
		dj = ay
		dk = az
		goto K
	}
	fN = m.Env.PyObject_Size(m, d)
	a = m.M
	if fN == -1 {
		goto aA
	}
	ao = m.Env.PyLong_FromSsize_t(m, fN)
	a = m.M
	if ao == 0 {
		goto aA
	}
	lb = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[84])))
	lc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lc)+72))
	if fP == 0 {
		goto dy
	}
	ld = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	ap = ld
dz:
	if ap != 0 {
		goto dA
	}
	Z = ay
	aa = b
	ab = d
	ac = az
	ad = 0
	ae = ao
	af = e
	ag = Q
	goto i
dw:
	la = m.Env.PyObject_GetAttr(m, c, fL)
	a = m.M
	Q = la
	goto dx
dy:
	le = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	ap = le
	goto dz
dA:
	aA = Fn4097(m, ao, ap)
	a = m.M
	if aA == 0 {
		Z = ap
		aa = b
		ab = d
		ac = az
		ad = 0
		ae = ao
		af = e
		ag = Q
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto bm
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bm:
	fS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fS {
		goto bn
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fT
	if fT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bn:
	aq = Fn4024(m, Q, aA)
	a = m.M
	if aq == 0 {
		Z = ay
		aa = b
		ab = d
		ac = az
		ad = aA
		ae = 0
		af = e
		ag = Q
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto bo
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bo:
	fW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fW {
		goto bp
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fX
	if fX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bp:
	lf = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[83])))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(lg)+76))
	if fZ == 0 {
		goto dB
	}
	lh = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, c, fY, aq)
	a = m.M
	f0 = lh
dC:
	f1 = 0
	if f1 <= f0 {
		goto dD
	}
	b1 = aq
	b2 = az
	b3 = f1
	b4 = 0
	goto q
dB:
	li = m.Env.PyObject_SetAttr(m, c, fY, aq)
	a = m.M
	f0 = li
	goto dC
dD:
	f2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f2 {
		goto bq
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f3
	if f3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f4 {
		goto br
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = f5
	if f5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	f6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f6 {
		goto bs
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = f7
	if f7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bs:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f8
	bC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bC == f8 {
		goto ao
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f9 {
		goto ao
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ga
	if ga != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ao:
	gb = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = W
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gc
	if bD == gc {
		goto ap
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gd {
		goto ap
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ge
	if ge != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ap:
	if f == 0 {
		goto aq
	}
	gf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gf {
		goto aq
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gg
	if gg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if g == 0 {
		k = d
		l = e
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gh {
		k = d
		l = e
		goto p
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gi
	if gi != 0 {
		k = d
		l = e
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = d
	l = e
	goto p
cc:
	lo = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+84))
	if -1 < lp {
		goto w
	}
	if -1 < gm {
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if lq&1073741824 == 0 {
		goto w
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if lr&64 == 0 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)+172))
	if cJ == 0 {
		goto dE
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if gn < 1 {
		gs = bF
		goto ce
	}
	cK = cJ + 16
	gp = gn
dF:
	ls = *(*int32)(unsafe.Add(a, uint32(cK)))
	if ls == X {
		goto s
	}
	gq = gp + -1
	if gq == 0 {
		cN = bF
		goto cd
	}
	cK = cK + 4
	gp = gq
	goto dF
w:
	lu = m.Env.PyErr_GivenExceptionMatches(m, ar, X)
	a = m.M
	cM = lu
	goto aY
dE:
	cL = ar
dG:
	if cL == 0 {
		goto dH
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if gr == X {
		goto s
	}
	cL = gr
	goto dG
dH:
	lt = m.G14
	cM = base.B2i32(X == lt)
	goto aY
ck:
	gL = *(*int32)(unsafe.Add(a, uint32(w)+88))
	lJ = m.G71
	bh = 0
	if gL == bh {
		bp = x
		bq = bh
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if at == Y {
		goto ar
	}
	lK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(lK)+84))
	if gM&67108864 == 0 {
		goto dI
	}
	lL = Fn3811(m, at, Y)
	a = m.M
	c1 = lL
bt:
	if c1 == 0 {
		bp = x
		bq = bh
		goto j
	}
ar:
	gR = m.G1
	Fn3792(m, gR+3030, x, gR+969)
	a = m.M
	Fn3793(m, w, b+156, b+152, b+148)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gS {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gS + 1
dJ:
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gT + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	gU = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bO = m.Env.PyObject_VectorcallMethod(m, lU, b+112, int32(-2147483645), int32(0))
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gV {
		goto bu
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gW
	if gW != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bu:
	if bO == 0 {
		goto dL
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gX {
		goto bv
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gY
	if gY != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bv:
	lV = m.G5
	gZ = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < gZ {
		goto dM
	}
	lW = m.G5
	*(*int32)(unsafe.Add(a, uint32(lW))) = gZ + 1
dM:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g0 {
		goto bw
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = g1
	if g1 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g2 {
		goto bx
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g3
	if g3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	g4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < g4 {
		goto by
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = g5
	if g5 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if g6 <= 1073741823 {
		goto dN
	}
	bo = b + 144
	goto k
aZ:
	lF = m.Env.PyErr_GivenExceptionMatches(m, i, as)
	a = m.M
	if lF != 0 {
		goto ab
	}
	lG = m.Env.PyErr_GivenExceptionMatches(m, i, K)
	a = m.M
	gC = lG
	goto cj
cf:
	gx = 1
	if i == K {
		z = gx
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cU == 0 {
		goto dO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if 1 <= gy {
		goto dP
	}
	bG = 0
	goto ac
ci:
	lC = m.G14
	if as == lC {
		z = bg
		goto b
	}
	cT = i
dQ:
	if cT == 0 {
		goto dR
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cT)+128))
	if gw != K {
		cT = gw
		goto dQ
	}
	z = bg
	goto b
cg:
	gu = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if !(1 <= gu) {
		bG = 0
		goto ac
	}
	cQ = cO + 16
	cR = gu + -1
dS:
	gv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = base.B2i32(gv == as) | base.B2i32(gv == K)
	if cS != 0 {
		z = cS
		goto b
	}
	if cR != 0 {
		cQ = cQ + 4
		cR = cR + -1
		goto dS
	}
	z = cS
	goto b
dR:
	lD = m.G14
	bG = base.B2i32(K == lD)
	goto ac
dO:
	cX = i
dT:
	if cX == 0 {
		goto dU
	}
	gB = *(*int32)(unsafe.Add(a, uint32(cX)+128))
	if gB != K {
		cX = gB
		goto dT
	}
	z = gx
	goto b
dP:
	cV = cU + 16
	cW = gy + -1
dV:
	gz = *(*int32)(unsafe.Add(a, uint32(cV)))
	gA = base.B2i32(gz == K)
	if gz == K {
		z = gA
		goto b
	}
	if cW != 0 {
		cV = cV + 4
		cW = cW + -1
		goto dV
	}
	z = gA
	goto b
dU:
	lE = m.G14
	z = base.B2i32(K == lE)
	goto b
dI:
	lM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+84))
	if -1 < lN {
		goto x
	}
	if -1 < gM {
		goto x
	}
	lO = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if lO&1073741824 == 0 {
		goto x
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if lP&64 == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if cY == 0 {
		goto dW
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if gN < 1 {
		bp = x
		bq = bh
		goto j
	}
	cZ = cY + 16
	gO = gN
dX:
	lQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if lQ == Y {
		goto ar
	}
	gP = gO + -1
	if gP == 0 {
		bp = x
		bq = bh
		goto j
	}
	cZ = cZ + 4
	gO = gP
	goto dX
x:
	lS = m.Env.PyErr_GivenExceptionMatches(m, at, Y)
	a = m.M
	c1 = lS
	goto bt
dW:
	c0 = at
dY:
	if c0 == 0 {
		goto dZ
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	if gQ != Y {
		c0 = gQ
		goto dY
	}
	goto ar
dZ:
	lR = m.G14
	c1 = base.B2i32(Y == lR)
	goto bt
dL:
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	S = *(*int32)(unsafe.Add(a, uint32(g9)))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(g9))) = c4
	if S == c4 {
		goto d0
	}
	lX = m.G5
	if S != lX {
		goto d1
	}
d0:
	if S == 0 {
		goto t
	}
	ha = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto t
dN:
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g7
	g8 = b + 144
	if g7 == 0 {
		iA = g8
		iB = A
		goto aE
	}
	bo = g8
	goto k
d1:
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hc {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hc + 1
d2:
	bj = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if bj != 0 {
		goto d3
	}
	c6 = 0
bz:
	aD = c6
	c9 = S
	aE = c5
	goto aK
d3:
	hd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hd {
		c6 = bj
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hd + 1
	c6 = bj
	goto bz
bW:
	l5 = m.Env.PyObject_GetAttr(m, c, hg)
	a = m.M
	L = l5
	goto bX
bY:
	hj = 0
	hk = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if hk < hj {
		o = k
		p = hi
		q = hj
		r = l
		goto a
	}
	hl = hk
	goto bZ
aa:
	hQ = m.G5
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < hR {
		aG = hQ
		aH = k
		aI = l
		goto g
	}
	hS = m.G5
	*(*int32)(unsafe.Add(a, uint32(hS))) = hR + 1
	aG = hS
	aH = k
	aI = l
	goto g
b0:
	md = m.Env.PyObject_GetAttr(m, c, ho)
	a = m.M
	t = md
	goto b1
b3:
	mh = m.Env.PyObject_GetAttr(m, c, hr)
	a = m.M
	aC = mh
	goto b4
b5:
	mn = m.Env.PyObject_GetAttr(m, c, hB)
	a = m.M
	N = mn
	goto b6
b7:
	hE = 0
	hF = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if hF < hE {
		o = k
		p = hD
		q = hE
		r = l
		goto a
	}
	hG = hF
	goto b8
ca:
	hO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hO {
		goto bA
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	if hP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto aa
bQ:
	mA = m.Env.PyObject_GetAttr(m, c, ib)
	a = m.M
	O = mA
	goto bR
bV:
	iy = is + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iy
	iz = b + 124
	if iy != 0 {
		bo = iz
		goto k
	}
	iA = iz
	iB = B
	goto aE
aF:
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	T = *(*int32)(unsafe.Add(a, uint32(it)))
	de = 0
	*(*int32)(unsafe.Add(a, uint32(it))) = de
	if T == de {
		goto d4
	}
	mF = m.G5
	if T != mF {
		goto d5
	}
d4:
	if T == 0 {
		goto r
	}
	iu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iu {
		goto r
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iv
	if iv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto r
d5:
	df = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iw {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = iw + 1
d6:
	bn = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bn != 0 {
		goto d7
	}
	dg = 0
bB:
	aJ = dg
	dh = T
	aK = df
	goto aB
d7:
	ix = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ix {
		dg = bn
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ix + 1
	dg = bn
	goto bB
}
func Fn4230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jQ, c, ak, jR, bc, bT, bU, cS, bV, cT, bW, cU, bX, cV, bY, cW int32
	var bZ, cX, b0, cY, b1, cZ, b2, c0, b3, c1, jS, jT, c2, jU, c3, jV int32
	var c4, N, c5, jW, c6, jX, c7, O, c8, jY, c9, jZ, da, P, db, j0 int32
	var dc, j1, dd, Q, de, j2, df, j3, dg, R, j4, b4, j5, b5, j6, b6 int32
	var j7, b7, j8, r, bd, dh, di, be, dj, dk, dl, bf, dm, dn, do, dp int32
	var bg, dq, dr, ds, dt, du, bh, dv, b8, b9, ca, cb, cc, cd, dw, ce int32
	var dx, cf, dy, cg, dz, ch, dA, j9, dB, ka, dC, ci, kb, dD, kc, dE int32
	var cj, kd, dF, ke, dG, ck, kf, dH, kg, dI, cl, kh, dJ, ki, dK, aw int32
	var kj, dL, dM, kk, kl, km, d, f, s, t, u, e, dN, dO, kn, dP int32
	var b, dQ, dR, dS, ko, cm, kp, ax, dT, kq, dU, dV, kr, ks, kt, cn int32
	var ku, ay, co, dW, kv, kw, dX, kx, ky, dY, kz, kA, az, dZ, d0, d1 int32
	var kB, d2, kC, d3, kD, kE, al, d4, kF, S, d5, d6, kG, d7, kH, d8 int32
	var kI, kJ, d9, ea, eb, kK, ec, kL, ed, kM, kN, T, U, ee, ef, kO int32
	var eg, kP, eh, kQ, kR, ei, cp, ej, ek, kS, el, kT, cq, kU, aA, em int32
	var en, kV, kW, kX, kY, kZ, eo, k0, k1, ep, cr, k2, eq, k3, k4, k5 int32
	var k6, k7, k8, k9, la, lb, lc, ld, bi, V, le, lf, aB, er, es, lg int32
	var lh, aC, et, eu, ev, ew, ex, ey, w, li, ez, lj, eA, lk, ll, cs int32
	var lm, eB, eC, ln, eD, lo, eE, lp, l, lq, eF, lr, ct, ls, aD, eG int32
	var eH, lt, lu, lv, lw, lx, eI, ly, lz, eJ, cu, lA, eK, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, lK, lL, bj, W, lM, lN, aE, eL, eM, lO int32
	var lP, aF, eN, eO, eP, eQ, eR, eS, x, lQ, eT, lR, eU, lS, lT, aG int32
	var lU, eV, eW, lV, eX, lW, eY, lX, o, lY, lZ, l4, l5, eZ, e0, e1 int32
	var l6, cv, l7, aH, e2, e3, l8, l9, ma, e4, y, mb, mc, cw, cx, e5 int32
	var e6, e7, e8, aI, e9, am, fa, bk, fb, fc, fd, fe, ff, fg, p, md int32
	var fh, me, fi, mf, mg, fj, mh, mi, mj, mk, fk, fl, ml, mm, mn, mo int32
	var fm, fn, mp, fo, mq, fp, mr, ms, fq, mt, fr, mu, fs, mv, mw, mx int32
	var my, ft, mz, fu, mA, fv, mB, mC, fw, z, fx, fy, mD, mE, mF, mG int32
	var fz, mH, fA, mI, mJ, fB, fC, fD, fE, fF, mK, mL, E, mM, fG, mN int32
	var fH, mO, mP, A, fI, fJ, mQ, mR, cy, cz, fK, fL, fM, fN, aJ, fO int32
	var cA, fP, X, fQ, fR, mS, fS, mT, fT, mU, mV, fU, fV, fW, fX, fY int32
	var fZ, f0, mW, f1, mX, mY, f2, mZ, f3, m0, f4, m1, m2, f5, m3, f6 int32
	var m4, f7, m5, m6, f8, f9, m7, m8, bl, ga, gb, gc, gd, m9, ge, na int32
	var gf, nb, nc, nd, ne, gg, nf, gh, ng, gi, nh, ni, nj, nk, gj, nl int32
	var gk, nm, gl, nn, no, np, nq, gm, nr, gn, ns, gp, nt, nu, gq, nv int32
	var gr, nw, gs, nx, ny, gt, nz, nA, F, nB, gu, nC, gv, nD, nE, B int32
	var gw, gx, nF, nG, cB, cC, gy, gz, gA, gB, cD, gC, aK, gD, Y, gE int32
	var gF, nH, gG, nI, gH, nJ, nK, gI, gJ, gK, gL, nL, nM, G, nN, gM int32
	var nO, gN, nP, nQ, C, gO, gP, nR, nS, cE, cF, gQ, gR, gS, gT, aL int32
	var gU, cG, gV, Z, gW, gX, nT, gY, nU, gZ, nV, nW, g0, cH, g1, g2 int32
	var nX, nY, H, nZ, g3, n0, g4, n1, n2, I, g5, g6, n3, g7, n4, g8 int32
	var n5, n6, g9, ha, hb, hc, hd, he, n7, hf, n8, n9, hg, oa, ob, oc int32
	var od, hh, hi, oe, of, q, og, hj, oh, hk, oi, oj, J, hl, hm, ok int32
	var hn, ol, ho, om, on, hp, hq, hr, hs, oo, ht, op, hu, oq, or, K int32
	var cI, hv, hw, os, hx, ot, hy, ou, ov, hz, hA, hB, hC, ow, hD, ox int32
	var hE, oy, oz, n, hF, oA, hG, oB, hH, oC, oD, v, cJ, oE, hI, oF int32
	var hJ, oG, oH, D, hK, oI, hL, oJ, hM, oK, oL, L, oM, hN, oN, hO int32
	var oO, oP, aa, oQ, ab, hP, oR, oS, ac, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, oT, h4, oU, h5, oV, oW, h6, h7, h8 int32
	var oX, h9, oY, ia, oZ, o0, o1, o2, ib, o3, ic, o4, id, o5, o6, o7 int32
	var o8, ie, o9, ig, pa, ih, pb, pc, pd, pe, ii, ij, ik, il, pf, im int32
	var pg, ph, in, io, ip, iq, pi, ir, pj, pk, is, it, iu, pl, pm, bm int32
	var iv, iw, ix, iy, pn, iz, po, iA, pp, pq, pr, ps, iB, pt, iC, pu int32
	var iD, pv, pw, px, py, iE, iF, iG, iH, pz, iI, pA, pB, iJ, iK, iL int32
	var iM, pC, iN, pD, pE, iO, iP, iQ, pF, pG, bn, iR, iS, iT, iU, iV int32
	var iW, pH, pI, bo, iX, iY, iZ, i0, i1, i2, i3, i4, aM, aN, an, ao int32
	var ap, i5, cK, cL, cM, cN, cO, g, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aq, jm, jn, bp, bq, br, bs, bt, bu, cP, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, jo, jp, aX, aY, aZ, a0, a1, a2, a3, a4, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, jq, jr, ad, ae, af, ag, ah, ai, aj, js int32
	var jt, ju, jv, jw, jx, ar, as, at, au, av, jy, jz, a5, a6, a7, a8 int32
	var a9, h, i, j, k, jA, jB, bM, bN, bO, jC, jD, jE, jF, jG, jH int32
	var cQ, bP, jI, jJ, jK, ba, bQ, pJ, pK, pL, bR, cR, bS, jL, jM, jN int32
	var jO, jP int32
	var bb, pM, pN, pO, pP, pQ int64
	_, _, _ = kj, km, pL
	jQ = m.G0
	c = jQ - 160
	m.G0 = c
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bb
	ak = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jR
	pM = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pQ
	if l3 == 0 {
		goto x
	}
	bc = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < bc {
		bR = bc
		goto k
	}
	if bT == 0 {
		goto x
	}
	switch l2 {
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
		goto F
	case 8:
		goto G
	case 9:
		goto H
	case 10:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 81865
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw + 24710
	kj = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto bh
	}
	dL = aw + 5792
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dL
	if l2 < 5 {
		goto bj
	}
	dM = 10
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dM
	kk = m.G10
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, aw+98279, c)
	a = m.M
	bR = 0
k:
	cR = bR
bl:
	bS = *(*int32)(unsafe.Add(a, uint32(c+112+cR)))
	if bS == 0 {
		goto l
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jL {
		goto l
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jM
	if jM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
l:
	jN = cR + 4
	if jN != 40 {
		cR = jN
		goto bl
	}
	jO = m.G1
	Fn4117(m, jO+81119, 270, jO+1880)
	a = m.M
	jP = 0
bm:
	m.G0 = c + 160
	return jP
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 5
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ + 81865
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bQ + 6863
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bQ + 24710
	pJ = m.G10
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_Format(m, pK, bQ+98279, c+32)
	a = m.M
	bR = bc
	goto k
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+124))
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+128))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ + 1
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dR + 1
bp:
	dS = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[99])))
	cm = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[100])))
	kp = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cm, kp)
	a = m.M
	if ax == 0 {
		goto bq
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dT < 1073741824 {
		goto br
	}
	kq = m.G5
	if ax == kq {
		goto m
	}
I:
	kB = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[101])))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if d3 == 0 {
		goto bs
	}
	kD = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, b, d2)
	a = m.M
	al = kD
bt:
	d4 = 278
	if al == 0 {
		h = d
		i = f
		j = e
		k = d4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = al
	kF = m.G38
	S = Fn4128(m, kF, c+68, -2147483647)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto J
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	if S == 0 {
		h = d
		i = f
		j = e
		k = d4
		goto b
	}
	kG = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[102])))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(kH)+76))
	if d8 == 0 {
		goto bu
	}
	kI = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, b, d7, S)
	a = m.M
	d9 = kI
bv:
	if 0 <= d9 {
		goto bw
	}
	ar = S
	as = d
	at = f
	au = e
	av = 278
n:
	jy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jy {
		h = as
		i = at
		j = au
		k = av
		goto b
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jz
	if jz != 0 {
		h = as
		i = at
		j = au
		k = av
		goto b
	}
	a5 = ar
	a6 = as
	a7 = at
	a8 = au
	a9 = av
g:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	h = a6
	i = a7
	j = a8
	k = a9
b:
	jA = m.G1
	Fn4117(m, jA+81119, k, jA+1880)
	a = m.M
	jB = 0
	bM = h
	bN = i
	bO = j
bx:
	jC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jC {
		goto K
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jD
	if jD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	jE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jE {
		goto L
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jF
	if jF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
L:
	jG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jG {
		goto M
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jH
	if jH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
M:
	cQ = 0
by:
	bP = *(*int32)(unsafe.Add(a, uint32(c+112+cQ)))
	if bP == 0 {
		goto o
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jI {
		goto o
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jJ
	if jJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
o:
	jK = cQ + 4
	if jK != 40 {
		cQ = jK
		goto by
	}
	jP = jB
	goto bm
x:
	r = 0
	switch l2 + -5 {
	case 0:
		b8 = r
		b9 = r
		ca = r
		cb = r
		cc = r
		goto N
	case 1:
		dr = r
		ds = r
		dt = r
		du = r
		goto O
	case 2:
		dn = r
		do = r
		dp = r
		goto P
	case 3:
		dk = r
		dl = r
		goto Q
	case 4:
		di = r
		goto R
	case 5:
		goto bz
	default:
		goto bg
	}
y:
	jS = m.G1
	jT = Fn4188(m, l3, l1+l2<<2, c+64, c+112, l2, bT, jS+81865)
	a = m.M
	if jT < 0 {
		bR = bc
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if c2 != 0 {
		N = c2
		goto bA
	}
	jU = m.G30
	c3 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < c3 {
		goto bB
	}
	jV = m.G30
	*(*int32)(unsafe.Add(a, uint32(jV))) = c3 + 1
bB:
	c4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c4
	N = c4
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if c5 != 0 {
		O = c5
		goto bC
	}
	jW = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < c6 {
		goto bD
	}
	jX = m.G5
	*(*int32)(unsafe.Add(a, uint32(jX))) = c6 + 1
bD:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c7
	O = c7
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if c8 != 0 {
		P = c8
		goto bE
	}
	jY = m.G31
	c9 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < c9 {
		goto bF
	}
	jZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(jZ))) = c9 + 1
bF:
	da = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = da
	P = da
bE:
	db = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if db != 0 {
		Q = db
		goto bG
	}
	j0 = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < dc {
		goto bH
	}
	j1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j1))) = dc + 1
bH:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dd
	Q = dd
bG:
	de = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if de != 0 {
		R = de
		goto bI
	}
	j2 = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < df {
		goto bJ
	}
	j3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j3))) = df + 1
bJ:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = dg
	R = dg
bI:
	if 4 < uint32(l2) {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c+112+l2<<2)))
	if j4 != 0 {
		goto bK
	}
	ba = l2
	goto e
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c1 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = b3
	goto y
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c0 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b2
	goto z
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cZ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cZ + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = b1
	goto A
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cY + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = b0
	goto B
D:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cX {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cX + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bZ
	goto C
E:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cW {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cW + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bY
	goto D
F:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cV {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cV + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bX
	goto E
G:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cU {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cU + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bW
	goto F
H:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cT {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cT + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bV
	goto G
bf:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cS {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cS + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bU
	goto H
bK:
	b4 = l2 + 1
	if b4 == 5 {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c+112+b4<<2)))
	if j5 == 0 {
		ba = b4
		goto e
	}
	b5 = l2 + 2
	if b5 == 5 {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c+112+b5<<2)))
	if j6 == 0 {
		ba = b5
		goto e
	}
	b6 = l2 + 3
	if b6 == 5 {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c+112+b6<<2)))
	if j7 == 0 {
		ba = b6
		goto e
	}
	b7 = l2 + 4
	if b7 == 5 {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c+112+b7<<2)))
	if j8 == 0 {
		ba = b7
		goto e
	}
	d = R
	f = Q
	s = N
	t = O
	u = P
	goto c
N:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dw {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dw + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dx {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dx + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dy {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dy + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dz {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dz + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dA {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dA + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ch
	if ca != 0 {
		ci = ca
		goto b0
	}
	j9 = m.G30
	dB = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < dB {
		goto b1
	}
	ka = m.G30
	*(*int32)(unsafe.Add(a, uint32(ka))) = dB + 1
b1:
	dC = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dC
	ci = dC
b0:
	if cb != 0 {
		cj = cb
		goto b2
	}
	kb = m.G5
	dD = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < dD {
		goto b3
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = dD + 1
b3:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = dE
	cj = dE
b2:
	if cc != 0 {
		ck = cc
		goto b4
	}
	kd = m.G31
	dF = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < dF {
		goto b5
	}
	ke = m.G31
	*(*int32)(unsafe.Add(a, uint32(ke))) = dF + 1
b5:
	dG = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dG
	ck = dG
b4:
	if b9 != 0 {
		cl = b9
		goto b6
	}
	kf = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < dH {
		goto b7
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = dH + 1
b7:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dI
	cl = dI
b6:
	if b8 != 0 {
		d = b8
		f = cl
		s = ci
		t = cj
		u = ck
		goto c
	}
	kh = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < dJ {
		goto b8
	}
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(ki))) = dJ + 1
b8:
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = dK
	d = dK
	f = cl
	s = ci
	t = cj
	u = ck
	goto c
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dv {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dv + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bh
	b8 = dr
	b9 = dt
	ca = bh
	cb = ds
	cc = du
	goto N
P:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dq + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bg
	dr = dn
	ds = bg
	dt = dp
	du = do
	goto O
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dm + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bf
	dn = dk
	do = bf
	dp = dl
	goto P
R:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dj {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dj + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = be
	dk = di
	dl = be
	goto Q
bz:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dh + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bd
	di = bd
	goto R
bh:
	dL = aw + 6863
	goto bi
bj:
	dM = 5
	goto bk
m:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dX
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ky
	dY = 276
	kz = m.G6
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	az = Fn4128(m, kA, c+68, -2147483647)
	a = m.M
	if az == dX {
		h = d
		i = f
		j = e
		k = dY
		goto b
	}
	Fn4189(m, az)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		h = d
		i = f
		j = e
		k = dY
		goto b
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	d1 = 276
	if d0 == 0 {
		a5 = az
		a6 = d
		a7 = f
		a8 = e
		a9 = d1
		goto g
	}
	h = d
	i = f
	j = e
	k = d1
	goto b
S:
	if 1073741823 < co {
		goto T
	}
	dW = co + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dW
	if dW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	kv = m.G5
	if ay != kv {
		goto I
	}
	goto m
bq:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto U
	}
	kr = m.G11
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, dV, ks)
	a = m.M
	if kt != 0 {
		goto ce
	}
	h = d
	i = f
	j = e
	k = 275
	goto b
br:
	dU = dT + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dU
	ay = ax
	co = dU
	goto S
U:
	cn = Fn4133(m, cm)
	a = m.M
	if cn != 0 {
		goto cf
	}
	h = d
	i = f
	j = e
	k = 275
	goto b
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
cf:
	ku = *(*int32)(unsafe.Add(a, uint32(cn)))
	ay = cn
	co = ku
	goto S
T:
	kw = m.G5
	if ay != kw {
		goto I
	}
	goto m
bs:
	kE = m.Env.PyObject_GetAttr(m, b, d2)
	a = m.M
	al = kE
	goto bt
bu:
	kJ = m.Env.PyObject_SetAttr(m, b, d7, S)
	a = m.M
	d9 = kJ
	goto bv
bw:
	ea = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	kK = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[102])))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if ed == 0 {
		goto cg
	}
	kM = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, b, ec)
	a = m.M
	T = kM
ch:
	if T != 0 {
		goto ci
	}
	h = d
	i = f
	j = e
	k = 279
	goto b
cg:
	kN = m.Env.PyObject_GetAttr(m, b, ec)
	a = m.M
	T = kN
	goto ch
ci:
	U = m.Env.PyMemoryView_FromObject(m, T)
	a = m.M
	if U == 0 {
		ar = T
		as = d
		at = f
		au = e
		av = 279
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto W
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ef
	if ef != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	kO = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[104])))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(kP)+76))
	if eh == 0 {
		goto cj
	}
	kQ = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, b, eg, U)
	a = m.M
	ei = kQ
ck:
	cp = 0
	if cp <= ei {
		goto cl
	}
	bp = U
	bq = d
	br = f
	bs = e
	bt = 279
	bu = cp
p:
	cP = 0
	bv = cP
	bw = bp
	bx = bq
	by = br
	bz = bs
	bA = cP
	bB = cP
	bC = bt
	bD = bu
cm:
	jo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jo {
		aX = bv
		aY = bx
		aZ = by
		a0 = bz
		a1 = bA
		a2 = bB
		a3 = bC
		a4 = bD
		goto q
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jp
	if jp != 0 {
		aX = bv
		aY = bx
		aZ = by
		a0 = bz
		a1 = bA
		a2 = bB
		a3 = bC
		a4 = bD
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aX = bv
	aY = bx
	aZ = by
	a0 = bz
	a1 = bA
	a2 = bB
	a3 = bC
	a4 = bD
q:
	if a4 == 0 {
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		ah = a1
		ai = a2
		aj = a3
		goto r
	}
	bE = aX
	bF = aY
	bG = aZ
	bH = a0
	bI = a1
	bJ = a2
	bK = a3
	bL = a4
cn:
	jq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jq {
		ad = bE
		ae = bF
		af = bG
		ag = bH
		ah = bI
		ai = bJ
		aj = bK
		goto r
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jr
	if jr != 0 {
		ad = bE
		ae = bF
		af = bG
		ag = bH
		ah = bI
		ai = bJ
		aj = bK
		goto r
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	ad = bE
	ae = bF
	af = bG
	ag = bH
	ah = bI
	ai = bJ
	aj = bK
r:
	if ah == 0 {
		goto s
	}
	js = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < js {
		goto s
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jt
	if jt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if ai == 0 {
		goto t
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ju {
		goto t
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jv
	if jv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if ad == 0 {
		h = ae
		i = af
		j = ag
		k = aj
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jw {
		h = ae
		i = af
		j = ag
		k = aj
		goto b
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jx
	if jx != 0 {
		h = ae
		i = af
		j = ag
		k = aj
		goto b
	}
	a5 = ad
	a6 = ae
	a7 = af
	a8 = ag
	a9 = aj
	goto g
cj:
	kR = m.Env.PyObject_SetAttr(m, b, eg, U)
	a = m.M
	ei = kR
	goto ck
cl:
	ej = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ej {
		goto X
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ek
	if ek != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	kS = m.G5
	if f != kS {
		goto co
	}
	el = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[99])))
	cq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[105])))
	kU = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cq, kU)
	a = m.M
	if aA == 0 {
		goto cp
	}
	em = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < em {
		w = aA
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = em + 1
	w = aA
Y:
	li = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[106])))
	lj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if eA == 0 {
		goto cq
	}
	lk = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, w, ez)
	a = m.M
	cs = lk
cr:
	lm = m.G5
	if cs != 0 {
		goto cs
	}
	bp = w
	bq = d
	br = lm
	bs = e
	bt = 282
	bu = cp
	goto p
h:
	jm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jm {
		goto Z
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jn
	if jn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	if aP == 0 {
		aX = aO
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		goto q
	}
	bv = aO
	bw = aP
	bx = aQ
	by = aR
	bz = aS
	bA = aT
	bB = aU
	bC = aV
	bD = aW
	goto cm
aa:
	jl = 0
	aO = jd
	aP = je
	aQ = jf
	aR = jg
	aS = jh
	aT = jl
	aU = jl
	aV = ji
	aW = jj
	aq = jk
	goto h
ab:
	jc = 0
	jd = jc
	je = i6
	jf = i7
	jg = i8
	jh = i9
	ji = ja
	jj = jc
	jk = jb
	goto aa
ac:
	lq = m.G5
	if d != lq {
		goto ct
	}
	eF = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[99])))
	ct = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[105])))
	ls = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, lr, ct, ls)
	a = m.M
	if aD == 0 {
		goto cu
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eG {
		x = aD
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG + 1
	x = aD
ad:
	lQ = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[107])))
	lR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if eU == 0 {
		goto cv
	}
	lS = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, x, eT)
	a = m.M
	aG = lS
cw:
	lU = m.G5
	if aG != 0 {
		goto cx
	}
	ar = x
	as = lU
	at = l
	au = e
	av = 288
	goto n
co:
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[108])))
	ep = Fn4231(m, f, k1)
	a = m.M
	if 0 <= ep {
		goto cy
	}
	h = d
	i = f
	j = e
	k = 283
	goto b
cp:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto ae
	}
	kV = m.G11
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.G5
	kY = m.Env.PyErr_GivenExceptionMatches(m, en, kW)
	a = m.M
	if kY != 0 {
		goto cz
	}
	h = d
	i = kX
	j = e
	k = 282
	goto b
ae:
	kZ = m.G5
	eo = Fn4133(m, cq)
	a = m.M
	if eo != 0 {
		w = eo
		goto Y
	}
	h = d
	i = kZ
	j = e
	k = 282
	goto b
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
cy:
	if ep == 0 {
		l = f
		goto ac
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k2 = m.G17
	if cr != k2 {
		goto cA
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		V = f
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eq + 1
	V = f
af:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[109])))
	aB = m.Env.PyUnicode_Concat(m, lf, V)
	a = m.M
	if aB != 0 {
		goto cB
	}
	i6 = 0
	i7 = d
	i8 = f
	i9 = e
	ja = 285
	jb = V
	goto ab
cA:
	k3 = m.G36
	if cr != k3 {
		goto cC
	}
	k4 = m.G36
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+44))
	k6 = m.T0[k5].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bi = k6
ag:
	if bi != 0 {
		V = bi
		goto af
	}
	h = d
	i = f
	j = e
	k = 286
	goto b
cC:
	k7 = m.G35
	if cr == k7 {
		k8 = m.G35
		k9 = *(*int32)(unsafe.Add(a, uint32(k8)+44))
		la = m.T0[k9].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bi = la
		goto ag
	}
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[110])))
	ld = m.Env.PyObject_Format(m, f, lc)
	a = m.M
	bi = ld
	goto ag
cB:
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto ah
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aB
	lg = m.G25
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	aC = Fn4128(m, lh, c+68, -2147483647)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto ai
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eu
	if eu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ai:
	ev = 284
	if aC == 0 {
		h = d
		i = f
		j = e
		k = ev
		goto b
	}
	Fn4189(m, aC)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ew {
		h = d
		i = f
		j = e
		k = ev
		goto b
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ex
	ey = 284
	if ex == 0 {
		a5 = aC
		a6 = d
		a7 = f
		a8 = e
		a9 = ey
		goto g
	}
	h = d
	i = f
	j = e
	k = ey
	goto b
cq:
	ll = m.Env.PyObject_GetAttr(m, w, ez)
	a = m.M
	cs = ll
	goto cr
cs:
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eB {
		goto aj
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eC
	if eC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	ln = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < eD {
		goto ak
	}
	lo = m.G5
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = eE
	if eE != 0 {
		goto ak
	}
	lp = m.G5
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
ak:
	l = cs
	goto ac
i:
	lY = m.G31
	if e == lY {
		goto al
	}
	lZ = m.G30
	if e == lZ {
		goto al
	}
	l4 = m.G5
	if e != l4 {
		goto cD
	}
al:
	l5 = m.G31
	e0 = base.B2i32(e == l5)
cE:
	if e0 == 0 {
		goto cF
	}
	p = e
u:
	md = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[111])))
	me = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(me)+76))
	if fi == 0 {
		goto cG
	}
	mf = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, b, fh, s)
	a = m.M
	fj = mf
cH:
	if 0 <= fj {
		goto cI
	}
	g = 298
a:
	h = o
	i = l
	j = p
	k = g
	goto b
ct:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[108])))
	eJ = Fn4231(m, d, lz)
	a = m.M
	if 0 <= eJ {
		goto cJ
	}
	h = d
	i = l
	j = e
	k = 289
	goto b
cu:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto am
	}
	lt = m.G11
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.G5
	lw = m.Env.PyErr_GivenExceptionMatches(m, eH, lu)
	a = m.M
	if lw != 0 {
		goto cK
	}
	h = lv
	i = l
	j = e
	k = 288
	goto b
am:
	lx = m.G5
	eI = Fn4133(m, ct)
	a = m.M
	if eI != 0 {
		x = eI
		goto ad
	}
	h = lx
	i = l
	j = e
	k = 288
	goto b
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
cJ:
	if eJ == 0 {
		o = d
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lA = m.G17
	if cu != lA {
		goto cL
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		W = d
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eK + 1
	W = d
an:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[112])))
	aE = m.Env.PyUnicode_Concat(m, lN, W)
	a = m.M
	if aE != 0 {
		goto cM
	}
	bp = W
	bq = d
	br = l
	bs = e
	bt = 291
	bu = 0
	goto p
cL:
	lB = m.G36
	if cu != lB {
		goto cN
	}
	lC = m.G36
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+44))
	lE = m.T0[lD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bj = lE
ao:
	if bj != 0 {
		W = bj
		goto an
	}
	h = d
	i = l
	j = e
	k = 292
	goto b
cN:
	lF = m.G35
	if cu == lF {
		lG = m.G35
		lH = *(*int32)(unsafe.Add(a, uint32(lG)+44))
		lI = m.T0[lH].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bj = lI
		goto ao
	}
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[110])))
	lL = m.Env.PyObject_Format(m, d, lK)
	a = m.M
	bj = lL
	goto ao
cM:
	eL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eL {
		goto ap
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eM
	if eM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aE
	lO = m.G25
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	aF = Fn4128(m, lP, c+68, -2147483647)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aq:
	eP = 290
	if aF == 0 {
		h = d
		i = l
		j = e
		k = eP
		goto b
	}
	Fn4189(m, aF)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eQ {
		h = d
		i = l
		j = e
		k = eP
		goto b
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eR
	eS = 290
	if eR == 0 {
		a5 = aF
		a6 = d
		a7 = l
		a8 = e
		a9 = eS
		goto g
	}
	h = d
	i = l
	j = e
	k = eS
	goto b
cv:
	lT = m.Env.PyObject_GetAttr(m, x, eT)
	a = m.M
	aG = lT
	goto cw
cx:
	eV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eV {
		goto ar
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eW
	if eW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	lV = m.G5
	eX = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < eX {
		o = aG
		goto i
	}
	lW = m.G5
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = eY
	if eY != 0 {
		o = aG
		goto i
	}
	lX = m.G5
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
	o = aG
	goto i
cD:
	eZ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= eZ {
		e0 = eZ
		goto cE
	}
	h = o
	i = l
	j = e
	k = 294
	goto b
v:
	h = o
	i = l
	j = e
	k = 295
	goto b
cF:
	e1 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[99])))
	cv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[113])))
	l7 = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, l6, cv, l7)
	a = m.M
	if aH == 0 {
		goto cO
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e2 {
		y = aH
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e2 + 1
	y = aH
as:
	mb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mc = m.G43
	if mb == mc {
		goto cP
	}
	aI = y
	e9 = c + 68
	am = 0
	fa = -2147483646
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	bk = Fn4128(m, aI, e9, fa)
	a = m.M
	if am == 0 {
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fb {
		goto w
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fc
	if fc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	fd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fd {
		goto at
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fe
	if fe != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
at:
	if bk == 0 {
		goto v
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		p = bk
		goto u
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		p = bk
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = bk
	goto u
cO:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cR
	}
	l8 = m.G11
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, e3, l9)
	a = m.M
	if ma == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	e4 = Fn4133(m, cv)
	a = m.M
	if e4 == 0 {
		goto v
	}
	y = e4
	goto as
cP:
	cw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e5 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e5 + 1
cS:
	e6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e6 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e6 + 1
cT:
	e7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e7 {
		goto au
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e8
	if e8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	aI = cw
	e9 = c + 64
	am = cx
	fa = 3
	goto cQ
cG:
	mg = m.Env.PyObject_SetAttr(m, b, fh, s)
	a = m.M
	fj = mg
	goto cH
cI:
	mh = m.G31
	if t == mh {
		goto av
	}
	mi = m.G30
	if t == mi {
		goto av
	}
	mj = m.G5
	if t != mj {
		goto cU
	}
av:
	mk = m.G31
	fl = base.B2i32(t == mk)
cV:
	if fl == 0 {
		goto aw
	}
	ml = m.G31
	if s == ml {
		goto ax
	}
	mm = m.G30
	if s == mm {
		goto ax
	}
	mn = m.G5
	if s != mn {
		goto cW
	}
ax:
	mo = m.G31
	fn = base.B2i32(s == mo)
cX:
	if fn != 0 {
		goto aw
	}
	mp = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[114])))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(mq)+76))
	if fp == 0 {
		goto cY
	}
	mr = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, b, fo, t)
	a = m.M
	fq = mr
cZ:
	if 0 <= fq {
		goto ay
	}
	g = 300
	goto a
az:
	g = 299
	goto a
cU:
	fk = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fk < 0 {
		goto az
	}
	fl = fk
	goto cV
ay:
	mz = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[115])))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(mA)+76))
	if fv == 0 {
		goto c0
	}
	mB = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, b, fu, p)
	a = m.M
	fw = mB
c1:
	if 0 <= fw {
		goto c2
	}
	g = 303
	goto a
aw:
	mt = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[114])))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(mu)+76))
	if fs == 0 {
		goto c3
	}
	mv = m.G5
	mw = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, b, fr, mv)
	a = m.M
	ft = mw
c4:
	if 0 <= ft {
		goto ay
	}
	g = 302
	goto a
cW:
	fm = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if fm < 0 {
		goto az
	}
	fn = fm
	goto cX
cY:
	ms = m.Env.PyObject_SetAttr(m, b, fo, t)
	a = m.M
	fq = ms
	goto cZ
c3:
	mx = m.G5
	my = m.Env.PyObject_SetAttr(m, b, fr, mx)
	a = m.M
	ft = my
	goto c4
c0:
	mC = m.Env.PyObject_SetAttr(m, b, fu, p)
	a = m.M
	fw = mC
	goto c1
c2:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		g = 306
		goto a
	}
	fx = 0
	fy = 306
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[116])))
	mF = m.Env.PyDict_SetItem(m, z, mE, p)
	a = m.M
	if mF < fx {
		an = fx
		ao = fy
		ap = z
		goto d
	}
	mG = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[117])))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(mH)+76))
	if fA == 0 {
		goto c5
	}
	mI = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, b, fz, z)
	a = m.M
	fB = mI
c6:
	fC = 0
	if fC <= fB {
		goto c7
	}
	fD = 0
	cK = fC
	cL = fD
	cM = fD
	cN = fy
	cO = z
aA:
	bE = cK
	bF = o
	bG = l
	bH = p
	bI = cL
	bJ = cM
	bK = cN
	bL = cO
	goto cn
d:
	i5 = 0
	cK = i5
	cL = an
	cM = i5
	cN = ao
	cO = ap
	goto aA
c5:
	mJ = m.Env.PyObject_SetAttr(m, b, fz, z)
	a = m.M
	fB = mJ
	goto c6
c7:
	fE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fE {
		goto aB
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fF
	if fF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[118])))
	E = Fn4121(m, mL)
	a = m.M
	if E == 0 {
		goto aC
	}
	mM = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[119])))
	mN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if fH == 0 {
		goto c8
	}
	mO = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, E, fG)
	a = m.M
	A = mO
c9:
	if A != 0 {
		goto da
	}
	i6 = 0
	i7 = o
	i8 = l
	i9 = p
	ja = 309
	jb = E
	goto ab
aC:
	g = 309
	goto a
c8:
	mP = m.Env.PyObject_GetAttr(m, E, fG)
	a = m.M
	A = mP
	goto c9
da:
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto aD
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	mQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mR = m.G43
	if mQ == mR {
		goto db
	}
	aJ = A
	fO = c + 68
	cA = 0
	fP = -2147483648
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cA
	X = Fn4128(m, aJ, fO, fP)
	a = m.M
	Fn4105(m, cA)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fQ {
		goto aE
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fR
	if fR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	if X == 0 {
		goto aC
	}
	mS = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[120])))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(mT)+76))
	if fT == 0 {
		goto dd
	}
	mU = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, b, fS, X)
	a = m.M
	fU = mU
de:
	fV = 0
	if fV <= fU {
		goto df
	}
	an = fV
	ao = 309
	ap = X
	goto d
db:
	cy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fK {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fK + 1
dg:
	fL = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fL {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fL + 1
dh:
	fM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fM {
		goto aF
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fN
	if fN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	aJ = cy
	fO = c + 64
	cA = cz
	fP = 1
	goto dc
dd:
	mV = m.Env.PyObject_SetAttr(m, b, fS, X)
	a = m.M
	fU = mV
	goto de
df:
	fW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fW {
		goto aG
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fX
	if fX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aG:
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[108])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[121])))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(mW)+76))
	if f1 == 0 {
		goto di
	}
	mX = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, b, f0, fZ)
	a = m.M
	f2 = mX
dj:
	if 0 <= f2 {
		goto dk
	}
	g = 310
	goto a
di:
	mY = m.Env.PyObject_SetAttr(m, b, f0, fZ)
	a = m.M
	f2 = mY
	goto dj
dk:
	mZ = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[122])))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(m0)+76))
	if f4 == 0 {
		goto dl
	}
	m1 = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, b, f3, dO)
	a = m.M
	f5 = m1
dm:
	if 0 <= f5 {
		goto dn
	}
	g = 312
	goto a
dl:
	m2 = m.Env.PyObject_SetAttr(m, b, f3, dO)
	a = m.M
	f5 = m2
	goto dm
dn:
	m3 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[123])))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(m4)+76))
	if f7 == 0 {
		goto do
	}
	m5 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, b, f6, dP)
	a = m.M
	f8 = m5
dp:
	if 0 <= f8 {
		goto dq
	}
	g = 313
	goto a
do:
	m6 = m.Env.PyObject_SetAttr(m, b, f6, dP)
	a = m.M
	f8 = m6
	goto dp
dq:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f9 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = kn
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bl = m.Env.PyObject_VectorcallMethod(m, m8, c+64, int32(-2147483646), int32(0))
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ga {
		goto aH
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gb
	if gb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	if bl == 0 {
		g = 314
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aI:
	m9 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[125])))
	na = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(na)+76))
	if gf == 0 {
		goto ds
	}
	nb = m.G5
	nc = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, b, ge, nb)
	a = m.M
	gg = nc
dt:
	if 0 <= gg {
		goto du
	}
	g = 315
	goto a
ds:
	nd = m.G5
	ne = m.Env.PyObject_SetAttr(m, b, ge, nd)
	a = m.M
	gg = ne
	goto dt
du:
	nf = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[126])))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(ng)+76))
	if gi == 0 {
		goto dv
	}
	nh = m.G30
	ni = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, b, gh, nh)
	a = m.M
	gj = ni
dw:
	if 0 <= gj {
		goto dx
	}
	g = 316
	goto a
dv:
	nj = m.G30
	nk = m.Env.PyObject_SetAttr(m, b, gh, nj)
	a = m.M
	gj = nk
	goto dw
dx:
	nl = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[127])))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nm)+76))
	if gl == 0 {
		goto dy
	}
	nn = m.G5
	no = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, b, gk, nn)
	a = m.M
	gm = no
dz:
	if 0 <= gm {
		goto dA
	}
	g = 318
	goto a
dy:
	np = m.G5
	nq = m.Env.PyObject_SetAttr(m, b, gk, np)
	a = m.M
	gm = nq
	goto dz
dA:
	nr = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[128])))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(ns)+76))
	if gp == 0 {
		goto dB
	}
	nt = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, b, gn, l)
	a = m.M
	gq = nt
dC:
	if 0 <= gq {
		goto dD
	}
	g = 319
	goto a
dB:
	nu = m.Env.PyObject_SetAttr(m, b, gn, l)
	a = m.M
	gq = nu
	goto dC
dD:
	nv = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[129])))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(nw)+76))
	if gs == 0 {
		goto dE
	}
	nx = m.T0[gs].(func(*base.Module, int32, int32, int32) int32)(m, b, gr, o)
	a = m.M
	gt = nx
dF:
	if 0 <= gt {
		goto dG
	}
	g = 320
	goto a
dE:
	ny = m.Env.PyObject_SetAttr(m, b, gr, o)
	a = m.M
	gt = ny
	goto dF
dG:
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[100])))
	F = Fn4121(m, nA)
	a = m.M
	if F == 0 {
		goto aJ
	}
	nB = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[130])))
	nC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if gv == 0 {
		goto dH
	}
	nD = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, F, gu)
	a = m.M
	B = nD
dI:
	if B != 0 {
		goto dJ
	}
	aM = F
	aN = 322
j:
	ar = aM
	as = o
	at = l
	au = p
	av = aN
	goto n
aJ:
	g = 322
	goto a
dH:
	nE = m.Env.PyObject_GetAttr(m, F, gu)
	a = m.M
	B = nE
	goto dI
dJ:
	gw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gw {
		goto aK
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gx
	if gx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	nF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nG = m.G43
	if nF == nG {
		goto dK
	}
	cD = 0
	gC = c + 68
	aK = B
	gD = -2147483648
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cD
	Y = Fn4128(m, aK, gC, gD)
	a = m.M
	Fn4105(m, cD)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gE {
		goto aL
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gF
	if gF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	if Y == 0 {
		goto aJ
	}
	nH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[131])))
	nI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(nI)+76))
	if gH == 0 {
		goto dM
	}
	nJ = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, b, gG, Y)
	a = m.M
	gI = nJ
dN:
	gJ = 0
	if gJ <= gI {
		goto dO
	}
	an = gJ
	ao = 322
	ap = Y
	goto d
dK:
	cB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gy {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gy + 1
dP:
	gz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gz {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gz + 1
dQ:
	gA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gA {
		goto aM
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gB
	if gB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aM:
	cD = cC
	gC = c + 64
	aK = cB
	gD = 1
	goto dL
dM:
	nK = m.Env.PyObject_SetAttr(m, b, gG, Y)
	a = m.M
	gI = nK
	goto dN
dO:
	gK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gK {
		goto aN
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gL
	if gL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aN:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[100])))
	G = Fn4121(m, nM)
	a = m.M
	if G == 0 {
		goto aO
	}
	nN = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[130])))
	nO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if gN == 0 {
		goto dR
	}
	nP = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, G, gM)
	a = m.M
	C = nP
dS:
	if C != 0 {
		goto dT
	}
	bp = G
	bq = o
	br = l
	bs = p
	bt = 323
	bu = 0
	goto p
aO:
	g = 323
	goto a
dR:
	nQ = m.Env.PyObject_GetAttr(m, G, gM)
	a = m.M
	C = nQ
	goto dS
dT:
	gO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gO {
		goto aP
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gP
	if gP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	nR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nS = m.G43
	if nR == nS {
		goto dU
	}
	aL = C
	gU = c + 68
	cG = 0
	gV = -2147483648
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cG
	Z = Fn4128(m, aL, gU, gV)
	a = m.M
	Fn4105(m, cG)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gW {
		goto aQ
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gX
	if gX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aQ:
	if Z == 0 {
		goto aO
	}
	nT = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[132])))
	nU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(nU)+76))
	if gZ == 0 {
		goto dW
	}
	nV = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, b, gY, Z)
	a = m.M
	g0 = nV
dX:
	cH = 0
	if cH <= g0 {
		goto dY
	}
	an = cH
	ao = 323
	ap = Z
	goto d
dU:
	cE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gQ {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gQ + 1
dZ:
	gR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gR {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gR + 1
d0:
	gS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gS {
		goto aR
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gT
	if gT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	aL = cE
	gU = c + 64
	cG = cF
	gV = 1
	goto dV
dW:
	nW = m.Env.PyObject_SetAttr(m, b, gY, Z)
	a = m.M
	g0 = nW
	goto dX
dY:
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g1 {
		goto aS
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g2
	if g2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aS:
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[133])))
	H = Fn4121(m, nY)
	a = m.M
	if H == 0 {
		g = 324
		goto a
	}
	nZ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[134])))
	n0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if g4 == 0 {
		goto d1
	}
	n1 = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, H, g3)
	a = m.M
	I = n1
d2:
	if I != 0 {
		goto d3
	}
	an = cH
	ao = 324
	ap = H
	goto d
d1:
	n2 = m.Env.PyObject_GetAttr(m, H, g3)
	a = m.M
	I = n2
	goto d2
d3:
	g5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g5 {
		goto aT
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g6
	if g6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aT:
	n3 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[135])))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(n4)+76))
	if g8 == 0 {
		goto d4
	}
	n5 = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, b, g7, I)
	a = m.M
	g9 = n5
d5:
	if 0 <= g9 {
		goto d6
	}
	aM = I
	aN = 324
	goto j
d4:
	n6 = m.Env.PyObject_SetAttr(m, b, g7, I)
	a = m.M
	g9 = n6
	goto d5
d6:
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ha {
		goto aU
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hb
	if hb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[108])))
	he = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[136])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(n7)+76))
	if hf == 0 {
		goto d7
	}
	n8 = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, b, he, hd)
	a = m.M
	hg = n8
d8:
	if 0 <= hg {
		goto d9
	}
	g = 325
	goto a
d7:
	n9 = m.Env.PyObject_SetAttr(m, b, he, hd)
	a = m.M
	hg = n9
	goto d8
d9:
	oa = m.G31
	if u == oa {
		goto aV
	}
	ob = m.G30
	if u == ob {
		goto aV
	}
	oc = m.G5
	if u != oc {
		goto ea
	}
aV:
	od = m.G31
	hi = base.B2i32(u == od)
eb:
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[137])))
	q = Fn4121(m, of)
	a = m.M
	if hi == 0 {
		goto ec
	}
	if q != 0 {
		goto ed
	}
	g = 327
	goto a
ea:
	hh = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= hh {
		hi = hh
		goto eb
	}
	g = 326
	goto a
f:
	ow = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[115])))
	ox = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if hE == 0 {
		goto ee
	}
	oy = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, b, hD)
	a = m.M
	n = oy
ef:
	if n == 0 {
		goto aW
	}
	hF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hF {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hF + 1
eg:
	oA = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[131])))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hH == 0 {
		goto eh
	}
	oC = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, b, hG)
	a = m.M
	v = oC
ei:
	cJ = 0
	if v != 0 {
		goto ej
	}
	hK = 0
ek:
	jd = cJ
	je = hK
	jf = o
	jg = l
	jh = p
	ji = 331
	jj = n
	jk = n
	goto aa
aX:
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	goto f
ec:
	if q != 0 {
		goto el
	}
	g = 329
	goto a
ed:
	og = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[138])))
	oh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if hk == 0 {
		goto em
	}
	oi = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, q, hj)
	a = m.M
	J = oi
en:
	if J != 0 {
		goto eo
	}
	aM = q
	aN = 327
	goto j
em:
	oj = m.Env.PyObject_GetAttr(m, q, hj)
	a = m.M
	J = oj
	goto en
eo:
	hl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hl {
		goto aY
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hm
	if hm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aY:
	ok = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[139])))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(ol)+76))
	if ho == 0 {
		goto ep
	}
	om = m.T0[ho].(func(*base.Module, int32, int32, int32) int32)(m, b, hn, J)
	a = m.M
	hp = om
eq:
	hq = 0
	if hq <= hp {
		goto er
	}
	an = hq
	ao = 327
	ap = J
	goto d
ep:
	on = m.Env.PyObject_SetAttr(m, b, hn, J)
	a = m.M
	hp = on
	goto eq
er:
	hr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hr {
		goto f
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hs
	if hs == 0 {
		hC = J
		goto aX
	}
	goto f
el:
	oo = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[140])))
	op = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if hu == 0 {
		goto es
	}
	oq = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, q, ht)
	a = m.M
	K = oq
et:
	if K != 0 {
		goto eu
	}
	cI = 0
	cK = cI
	cL = cI
	cM = cI
	cN = 329
	cO = q
	goto aA
es:
	or = m.Env.PyObject_GetAttr(m, q, ht)
	a = m.M
	K = or
	goto et
eu:
	hv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hv {
		goto aZ
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hw
	if hw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aZ:
	os = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[139])))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(ot)+76))
	if hy == 0 {
		goto ev
	}
	ou = m.T0[hy].(func(*base.Module, int32, int32, int32) int32)(m, b, hx, K)
	a = m.M
	hz = ou
ew:
	if 0 <= hz {
		goto ex
	}
	aM = K
	aN = 329
	goto j
ev:
	ov = m.Env.PyObject_SetAttr(m, b, hx, K)
	a = m.M
	hz = ov
	goto ew
ex:
	hA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hA {
		goto f
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hB
	if hB != 0 {
		goto f
	}
	hC = K
	goto aX
ee:
	oz = m.Env.PyObject_GetAttr(m, b, hD)
	a = m.M
	n = oz
	goto ef
aW:
	h = o
	i = l
	j = p
	k = 330
	goto b
eh:
	oD = m.Env.PyObject_GetAttr(m, b, hG)
	a = m.M
	v = oD
	goto ei
ey:
	oI = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[111])))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if hM == 0 {
		goto ez
	}
	oK = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, b, hL)
	a = m.M
	L = oK
eA:
	if L != 0 {
		goto eB
	}
	aO = cJ
	aP = v
	aQ = o
	aR = l
	aS = p
	aT = D
	aU = 0
	aV = 332
	aW = n
	aq = n
	goto h
ej:
	oE = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[132])))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(oF)+72))
	if hJ == 0 {
		goto eC
	}
	oG = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, b, hI)
	a = m.M
	D = oG
eD:
	if D != 0 {
		goto ey
	}
	hK = v
	goto ek
eC:
	oH = m.Env.PyObject_GetAttr(m, b, hI)
	a = m.M
	D = oH
	goto eD
ez:
	oL = m.Env.PyObject_GetAttr(m, b, hL)
	a = m.M
	L = oL
	goto eA
eB:
	oM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[114])))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hO == 0 {
		goto eE
	}
	oO = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, b, hN)
	a = m.M
	aa = oO
eF:
	if aa != 0 {
		goto eG
	}
	aO = cJ
	aP = v
	aQ = o
	aR = l
	aS = p
	aT = D
	aU = L
	aV = 333
	aW = n
	aq = n
	goto h
eE:
	oP = m.Env.PyObject_GetAttr(m, b, hN)
	a = m.M
	aa = oP
	goto eF
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	oQ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[141])))
	if ab == 0 {
		goto eH
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hP {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = hP + 1
eI:
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[142])))
	ac = m.Env.PyObject_VectorcallMethod(m, oS, c+64, int32(-2147483645), ab)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hQ {
		goto a0
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hR
	if hR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto a1
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a1:
	hU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hU {
		goto a2
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hV
	if hV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	hW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hW {
		goto a3
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hX
	if hX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a3:
	hY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hY {
		goto a4
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hZ
	if hZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a4:
	h0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h0 {
		goto a5
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h1
	if h1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a5:
	h2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h2 {
		goto a6
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h3
	if h3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a6:
	if ac == 0 {
		goto aW
	}
	oT = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[143])))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(oU)+76))
	if h5 == 0 {
		goto eJ
	}
	oV = m.T0[h5].(func(*base.Module, int32, int32, int32) int32)(m, b, h4, ac)
	a = m.M
	h6 = oV
eK:
	if 0 <= h6 {
		goto eL
	}
	aM = ac
	aN = 330
	goto j
a7:
	jB = i4
	bM = o
	bN = l
	bO = p
	goto bx
eH:
	aO = aa
	aP = v
	aQ = o
	aR = l
	aS = p
	aT = D
	aU = L
	aV = 330
	aW = n
	aq = n
	goto h
eJ:
	oW = m.Env.PyObject_SetAttr(m, b, h4, ac)
	a = m.M
	h6 = oW
	goto eK
eL:
	h7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h7 {
		goto a8
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h8
	if h8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a8:
	oX = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[144])))
	oY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oY)+76))
	if ia == 0 {
		goto eM
	}
	oZ = m.G30
	o0 = m.T0[ia].(func(*base.Module, int32, int32, int32) int32)(m, b, h9, oZ)
	a = m.M
	ib = o0
eN:
	if 0 <= ib {
		goto eO
	}
	g = 337
	goto a
eM:
	o1 = m.G30
	o2 = m.Env.PyObject_SetAttr(m, b, h9, o1)
	a = m.M
	ib = o2
	goto eN
eO:
	o3 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[145])))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	id = *(*int32)(unsafe.Add(a, uint32(o4)+76))
	if id == 0 {
		goto eP
	}
	o5 = m.G30
	o6 = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, b, ic, o5)
	a = m.M
	ie = o6
eQ:
	if 0 <= ie {
		goto eR
	}
	g = 339
	goto a
eP:
	o7 = m.G30
	o8 = m.Env.PyObject_SetAttr(m, b, ic, o7)
	a = m.M
	ie = o8
	goto eQ
eR:
	o9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[146])))
	pa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(pa)+76))
	if ih == 0 {
		goto eS
	}
	pb = m.G30
	pc = m.T0[ih].(func(*base.Module, int32, int32, int32) int32)(m, b, ig, pb)
	a = m.M
	ii = pc
eT:
	if 0 <= ii {
		goto eU
	}
	g = 341
	goto a
eS:
	pd = m.G30
	pe = m.Env.PyObject_SetAttr(m, b, ig, pd)
	a = m.M
	ii = pe
	goto eT
eU:
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[108])))
	il = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[147])))
	pf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	im = *(*int32)(unsafe.Add(a, uint32(pf)+76))
	if im == 0 {
		goto eV
	}
	pg = m.T0[im].(func(*base.Module, int32, int32, int32) int32)(m, b, il, ik)
	a = m.M
	in = pg
eW:
	if 0 <= in {
		goto eX
	}
	g = 342
	goto a
eV:
	ph = m.Env.PyObject_SetAttr(m, b, il, ik)
	a = m.M
	in = ph
	goto eW
eX:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[108])))
	iq = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[148])))
	pi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(pi)+76))
	if ir == 0 {
		goto eY
	}
	pj = m.T0[ir].(func(*base.Module, int32, int32, int32) int32)(m, b, iq, ip)
	a = m.M
	is = pj
eZ:
	if 0 <= is {
		goto e0
	}
	g = 343
	goto a
eY:
	pk = m.Env.PyObject_SetAttr(m, b, iq, ip)
	a = m.M
	is = pk
	goto eZ
e0:
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < it {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = it + 1
e1:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iu
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bm = m.Env.PyObject_VectorcallMethod(m, pm, c+64, int32(-2147483647), iu)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iv {
		goto a9
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iw
	if iw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a9:
	if bm == 0 {
		g = 344
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ix {
		goto ba
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iy
	if iy != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ba:
	pn = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[150])))
	po = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(po)+76))
	if iA == 0 {
		goto e2
	}
	pp = m.G30
	pq = m.T0[iA].(func(*base.Module, int32, int32, int32) int32)(m, b, iz, pp)
	a = m.M
	iB = pq
e3:
	if 0 <= iB {
		goto e4
	}
	g = 345
	goto a
e2:
	pr = m.G30
	ps = m.Env.PyObject_SetAttr(m, b, iz, pr)
	a = m.M
	iB = ps
	goto e3
e4:
	pt = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[151])))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(pu)+76))
	if iD == 0 {
		goto e5
	}
	pv = m.G30
	pw = m.T0[iD].(func(*base.Module, int32, int32, int32) int32)(m, b, iC, pv)
	a = m.M
	iE = pw
e6:
	if 0 <= iE {
		goto e7
	}
	g = 347
	goto a
e5:
	px = m.G30
	py = m.Env.PyObject_SetAttr(m, b, iC, px)
	a = m.M
	iE = py
	goto e6
e7:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[108])))
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[152])))
	pz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(pz)+76))
	if iI == 0 {
		goto e8
	}
	pA = m.T0[iI].(func(*base.Module, int32, int32, int32) int32)(m, b, iH, iG)
	a = m.M
	iJ = pA
e9:
	if 0 <= iJ {
		goto fa
	}
	g = 348
	goto a
e8:
	pB = m.Env.PyObject_SetAttr(m, b, iH, iG)
	a = m.M
	iJ = pB
	goto e9
fa:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[108])))
	iM = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[153])))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(pC)+76))
	if iN == 0 {
		goto fb
	}
	pD = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, b, iM, iL)
	a = m.M
	iO = pD
fc:
	if 0 <= iO {
		goto fd
	}
	g = 349
	goto a
fb:
	pE = m.Env.PyObject_SetAttr(m, b, iM, iL)
	a = m.M
	iO = pE
	goto fc
fd:
	iP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iP {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = iP + 1
fe:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iQ
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bn = m.Env.PyObject_VectorcallMethod(m, pG, c+64, int32(-2147483647), iQ)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iR {
		goto bb
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iS
	if iS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bb:
	if bn == 0 {
		g = 350
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iT {
		goto bc
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iU
	if iU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bc:
	iV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iV {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = iV + 1
ff:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iW
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bo = m.Env.PyObject_VectorcallMethod(m, pI, c+64, int32(-2147483647), iW)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iX {
		goto bd
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iY
	if iY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bd:
	if bo == 0 {
		g = 351
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iZ {
		goto be
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i0
	if i0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
be:
	i1 = m.G5
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < i2 {
		i4 = i1
		goto a7
	}
	i3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i3))) = i2 + 1
	i4 = i3
	goto a7
}
func Fn7609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aB, k0, b, dV, k1, dW, dX, k2, ct, k3, a0, dY, dZ, k4, k5, k6 int32
	var d0, k7, cu, k8, d, k9, la, lb, lc, d1, ld, d2, le, lf, bx, d3 int32
	var d4, c, O, lg, lh, li, lj, d5, lk, d6, ll, lm, aC, d7, d8, P int32
	var ln, lo, lp, lq, d9, lr, ea, ls, lt, aD, eb, ec, Q, lu, lv, lw int32
	var lx, ed, ly, ee, lz, lA, aE, ef, eg, R, lB, lC, lD, lE, eh, lF int32
	var ei, lG, lH, aF, ej, ek, by, w, el, e, S, lI, lJ, lK, lL, em int32
	var lM, en, lN, lO, t, bz, eo, ep, lP, lQ, aG, eq, cv, er, es, et int32
	var cw, g, eu, ev, cx, lR, cy, ew, ex, cz, lS, ey, ez, cA, aH, cB int32
	var aI, lT, f, eA, eB, lU, lV, eC, eD, bA, eE, lW, eF, cC, eG, eH int32
	var a1, lX, lY, lZ, l7, eI, cD, eJ, eK, eL, l8, l9, ma, a2, eM, cE int32
	var eN, cF, eO, eP, bB, i, eQ, eR, eS, cG, mb, cH, aJ, eT, eU, eV int32
	var eW, cI, mc, eX, eY, eZ, md, me, e0, e1, A, e2, e3, e4, a3, e5 int32
	var e6, e7, e8, mf, cJ, mg, a4, e9, fa, mh, mi, mj, fb, cK, fc, fd int32
	var mk, ml, mm, a5, B, fe, ff, fg, fh, mn, cL, mo, fi, mp, mq, mr int32
	var fj, ms, aj, cM, fk, mt, ak, fl, mu, mv, a6, fm, fn, fo, fp, fq int32
	var fr, a7, mw, cN, al, mx, fs, cO, ft, cP, fu, my, am, h, j, fv int32
	var mz, cQ, mA, a8, fw, fx, mB, mC, mD, cR, T, mE, mF, bC, cS, fy int32
	var fz, fA, fB, U, fC, x, fD, mG, V, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, an, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, bD, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, mH, bE, ao, W, mI, f8, mJ int32
	var mK, mL, mM, mN, cT, f9, cU, ga, mO, gb, cV, gc, mP, mQ, cW, gd int32
	var k, ge, gf, gg, mR, ap, gh, mS, mT, bF, gi, gj, gk, gl, gm, gn int32
	var bG, gp, gq, gr, gs, gt, bH, gu, gv, gw, bI, gx, gy, gz, gA, gB int32
	var gC, gD, a9, gE, C, cX, mU, gF, gG, cY, gH, ba, gI, cZ, gJ, bb int32
	var gK, bc, gL, gM, gN, bJ, gO, gP, gQ, gR, gS, gT, aK, bK, bL, mV int32
	var mW, bM, gU, gV, gW, gX, gY, gZ, c0, X, g0, bN, g1, g2, g3, g4 int32
	var g5, g6, c1, mX, Y, g7, mY, mZ, bd, g8, g9, ha, hb, hc, m0, m1 int32
	var c2, hd, he, hf, Z, m2, m3, m4, hg, hh, m5, c3, m6, be, hi, hj int32
	var m7, m8, m9, c4, c5, c6, na, nb, nc, nd, hk, hl, ne, c7, nf, bf int32
	var hm, hn, ng, nh, ni, c8, c9, ho, bO, nj, hp, nk, da, nl, bg, hq int32
	var hr, nm, nn, no, db, dc, hs, np, ht, nq, hu, nr, ns, D, hv, nt int32
	var dd, nu, hw, nv, nw, nx, ny, aL, de, hx, hy, bh, nz, nA, aM, hz int32
	var hA, bP, bQ, bR, hB, hC, hD, aa, nB, nC, bS, df, hE, hF, hG, hH int32
	var bi, aq, hI, hJ, nD, ar, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var dg, hU, hV, hW, ab, nE, nF, bT, bU, hX, hY, hZ, h0, bj, aN, h1 int32
	var h2, h3, as, h4, h5, aO, h6, h7, bV, h8, u, nG, nH, dh, h9, ia int32
	var di, nI, bk, dj, ib, ic, id, ie, ig, ih, nJ, dk, nK, bW, ii, ij int32
	var nL, nM, nN, ik, il, nO, nP, nQ, nR, im, in, io, dl, dm, dn, ip int32
	var iq, v, nS, nT, ir, is, it, nU, do, bX, iu, ac, iv, iw, ix, iy int32
	var nV, dp, iz, nW, nX, at, aP, au, nY, nZ, bY, dq, iA, iB, iC, iD int32
	var av, iE, bl, iF, n0, aw, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, dr, iS, iT, bZ, ds, iU, n1, dt, n2, bm, iV, iW, n3, n4 int32
	var n5, iX, E, n6, n7, b0, du, iY, iZ, i0, i1, i2, i3, aQ, i4, n8 int32
	var ax, i5, n9, b1, i6, i7, i8, i9, ja, jb, b2, jc, jd, oa, ob, ad int32
	var oc, od, dv, dw, je, jf, jg, jh, aR, b3, ji, jj, oe, ae, jk, bn int32
	var jl, jm, jn, jo, jp, dx, dy, jq, jr, js, jt, ju, jv, jw, jx, dz int32
	var dA, dB, ay, az, jy, b4, b5, b6, b7, jz, af, of, og, b8, b9, jA int32
	var jB, jC, jD, bo, jE, jF, aS, oh, ag, jG, ca, jH, jI, jJ, jK, jL int32
	var jM, bp, jN, jO, cb, dC, jP, jQ, jR, jS, jT, jU, l, n, o, jV int32
	var jW, jX, jY, dD, cc, cd, ce, cf, cg, ch, ci, dE, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, y, z, cj, aT, aU, aV, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, ah, oi, oj, ck, cl, kc int32
	var kd, ke, kf, bq, kg, kh, aW, ok, aA, ki, kj, kk, kl, km, kn, ko int32
	var kp, ol, dQ, kq, kr, ks, kt, dR, ku, kv, kw, kx, aX, aY, aZ, ai int32
	var F, p, G, q, H, r, s, I, J, K, L, N, cm, ky, kz, cn int32
	var kA, kB, co, kC, kD, kE, kF, kG, kH, kI, kJ, kK, dS, kL, br, bs int32
	var bt, bu, bv, bw, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX int32
	var kY, om, dT, cp, dU, cq, kZ, cr, cs int32
	_, _, _, _ = l7, ma, mm, mW
	aB = 0
	k0 = m.G0
	b = k0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dV + 1
bI:
	k1 = m.G5
	if l0 != k1 {
		goto bJ
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dW
	dX = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[156])))
	ct = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[157])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, k2, ct, k3)
	a = m.M
	if a0 == dW {
		goto bK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dY {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dY + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	ah = a0
bM:
	oi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	oj = m.G43
	if oi == oj {
		goto bN
	}
	bq = ah
	kg = -2147483648
	kh = b + 48 | 4
	aW = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	ok = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[158])))
	if aA == 0 {
		goto bP
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ki {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ki + 1
bQ:
	kj = m.Env.PyObject_Vectorcall(m, bq, kh, kg, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kj
	if aW == 0 {
		goto p
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kk {
		goto p
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kl
	if kl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	km = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < km {
		goto al
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kn
	if kn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
al:
	ko = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ko {
		goto am
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kp
	if kp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if kj != 0 {
		goto bR
	}
bP:
	ol = m.G5
	kv = ol
bS:
	kw = kv
	kx = 0
bT:
	aX = kw
	aY = kx
	aZ = 97
i:
	ai = 0
	F = aX
	p = b
	G = ai
	q = aY
	H = aZ
	r = ai
	s = ai
	I = ai
	J = ai
	K = ai
	L = ai
	N = ai
d:
	cm = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if cm == 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ky {
		goto q
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kz
	if kz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
q:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if cn == 0 {
		goto r
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kA {
		goto r
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kB
	if kB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
r:
	co = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if co == 0 {
		goto s
	}
	kC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kC {
		goto s
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kD
	if kD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
s:
	if s == 0 {
		goto t
	}
	kE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kE {
		goto t
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kF
	if kF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if r == 0 {
		goto u
	}
	kG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kG {
		goto u
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kH
	if kH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if q == 0 {
		goto v
	}
	kI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kI {
		goto v
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kJ
	if kJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	kK = m.G1
	Fn7465(m, kK+21816, H, kK+1473)
	a = m.M
	dS = F
	kL = p
	br = G
	bs = I
	bt = J
	bu = K
	bv = L
	bw = N
	kM = 0
bU:
	if br == 0 {
		goto w
	}
	kN = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kN {
		goto w
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kO
	if kO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
w:
	if bw == 0 {
		goto x
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kP {
		goto x
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kQ
	if kQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	if bv == 0 {
		goto y
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kR {
		goto y
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kS
	if kS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
y:
	if bu == 0 {
		goto z
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kT {
		goto z
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kU
	if kU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
z:
	if bt == 0 {
		goto A
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kV {
		goto A
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kW
	if kW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
A:
	if bs == 0 {
		goto B
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kX {
		goto B
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kY
	if kY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
B:
	om = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = dS
	cp = kL
	dU = om
	cq = kM
bV:
	if 1073741823 < dU {
		cr = cp
		cs = cq
		goto C
	}
	kZ = dU + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = kZ
	if kZ != 0 {
		cr = cp
		cs = cq
		goto C
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	cr = cp
	cs = cq
C:
	m.G0 = cr + 112
	return cs
bJ:
	d = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[159])))
	lb = m.Env.PyObject_HasAttrWithError(m, l0, la)
	a = m.M
	switch lb + 1 {
	case 0:
		F = l0
		p = b
		G = d
		q = d
		H = 101
		r = d
		s = d
		I = d
		J = d
		K = d
		L = d
		N = d
		goto d
	case 1:
		c = l0
		goto an
	default:
	}
	lc = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[159])))
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if d2 == 0 {
		goto bW
	}
	le = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, l0, d1)
	a = m.M
	bx = le
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	if bx != 0 {
		goto bY
	}
	aX = l0
	aY = d
	aZ = 102
	goto i
bK:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto ao
	}
	k4 = m.G11
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_GivenExceptionMatches(m, dZ, k5)
	a = m.M
	if k6 != 0 {
		goto bZ
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d0
	k7 = m.G5
	kw = k7
	kx = d0
	goto bT
ao:
	cu = Fn7466(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	k8 = m.G5
	if cu != 0 {
		ah = cu
		goto bM
	}
	kv = k8
	goto bS
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
an:
	O = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[160])))
	li = m.Env.PyObject_HasAttrWithError(m, c, lh)
	a = m.M
	switch li + 1 {
	case 0:
		F = c
		p = b
		G = O
		q = d
		H = 104
		r = O
		s = O
		I = O
		J = O
		K = O
		L = O
		N = O
		goto d
	case 1:
		goto b0
	default:
	}
	lj = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[160])))
	lk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if d6 == 0 {
		goto b1
	}
	ll = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	aC = ll
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	if aC != 0 {
		goto b3
	}
	aX = c
	aY = d
	aZ = 105
	goto i
bW:
	lf = m.Env.PyObject_GetAttr(m, l0, d1)
	a = m.M
	bx = lf
	goto bX
bY:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d3 {
		goto ap
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d4
	if d4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c = bx
	goto an
aq:
	S = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[161])))
	lK = m.Env.PyObject_HasAttrWithError(m, e, lJ)
	a = m.M
	switch lK + 1 {
	case 0:
		F = el
		p = b
		G = S
		q = d
		H = 113
		r = S
		s = S
		I = S
		J = S
		K = S
		L = S
		N = S
		goto d
	case 1:
		goto b4
	default:
	}
	lL = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[161])))
	lM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	en = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if en == 0 {
		goto b5
	}
	lN = m.T0[en].(func(*base.Module, int32, int32) int32)(m, e, em)
	a = m.M
	t = lN
b6:
	bz = 114
	if t == 0 {
		bP = d
		bQ = bz
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eo {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eo + 1
b7:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ep
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	aG = m.Env.PyObject_VectorcallMethod(m, lQ, b+48, int32(-2147483647), ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	eq = *(*int32)(unsafe.Add(a, uint32(t)))
	if eq < 1073741824 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
D:
	cw = 0
	if aG == cw {
		bP = cw
		bQ = bz
		goto l
	}
	g = m.Env.PySequence_List(m, aG)
	a = m.M
	if g == 0 {
		bP = cw
		bQ = bz
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eu {
		goto ar
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ev
	if ev != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ar:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cx
	lR = m.Env.PyList_Sort(m, g)
	a = m.M
	if cx <= lR {
		goto b9
	}
	jV = cx
	jW = bz
	jX = 0
	jY = g
ca:
	dD = 0
	cc = jV
	cd = jW
	ce = jX
	cf = jY
	cg = dD
	ch = dD
	ci = dD
E:
	dE = 0
	dG = dE
	dH = cc
	dI = cd
	dJ = ce
	dK = cf
	dL = cg
	dM = ch
	dN = ci
	dO = dE
	dP = dE
as:
	F = e
	p = b
	G = dG
	q = dH
	H = dI
	r = dJ
	s = dK
	I = dL
	J = dM
	K = dN
	L = dO
	N = dP
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	el = w
	e = w
	goto aq
m:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = by
	goto c
b0:
	P = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[163])))
	lp = m.Env.PyObject_HasAttrWithError(m, c, lo)
	a = m.M
	switch lp + 1 {
	case 0:
		F = c
		p = b
		G = P
		q = d
		H = 106
		r = P
		s = P
		I = P
		J = P
		K = P
		L = P
		N = P
		goto d
	case 1:
		goto cb
	default:
	}
	lq = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[163])))
	lr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if ea == 0 {
		goto cc
	}
	ls = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, c, d9)
	a = m.M
	aD = ls
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	if aD != 0 {
		goto ce
	}
	aX = c
	aY = d
	aZ = 107
	goto i
b1:
	lm = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	aC = lm
	goto b2
b3:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		w = aC
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	if d8 == 0 {
		by = aC
		goto m
	}
	w = aC
	goto c
cb:
	Q = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[164])))
	lw = m.Env.PyObject_HasAttrWithError(m, c, lv)
	a = m.M
	switch lw + 1 {
	case 0:
		F = c
		p = b
		G = Q
		q = d
		H = 108
		r = Q
		s = Q
		I = Q
		J = Q
		K = Q
		L = Q
		N = Q
		goto d
	case 1:
		goto cf
	default:
	}
	lx = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[164])))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if ee == 0 {
		goto cg
	}
	lz = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, ed)
	a = m.M
	aE = lz
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	if aE != 0 {
		goto ci
	}
	aX = c
	aY = d
	aZ = 109
	goto i
cc:
	lt = m.Env.PyObject_GetAttr(m, c, d9)
	a = m.M
	aD = lt
	goto cd
ce:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		w = aD
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	if ec == 0 {
		by = aD
		goto m
	}
	w = aD
	goto c
cf:
	R = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[165])))
	lD = m.Env.PyObject_HasAttrWithError(m, c, lC)
	a = m.M
	switch lD + 1 {
	case 0:
		F = c
		p = b
		G = R
		q = d
		H = 110
		r = R
		s = R
		I = R
		J = R
		K = R
		L = R
		N = R
		goto d
	case 1:
		el = c
		e = c
		goto aq
	default:
	}
	lE = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[165])))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if ei == 0 {
		goto cj
	}
	lG = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, c, eh)
	a = m.M
	aF = lG
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	if aF != 0 {
		goto cl
	}
	aX = c
	aY = d
	aZ = 111
	goto i
cg:
	lA = m.Env.PyObject_GetAttr(m, c, ed)
	a = m.M
	aE = lA
	goto ch
ci:
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		w = aE
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg == 0 {
		by = aE
		goto m
	}
	w = aE
	goto c
cj:
	lH = m.Env.PyObject_GetAttr(m, c, eh)
	a = m.M
	aF = lH
	goto ck
cl:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		w = aF
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	if ek != 0 {
		w = aF
		goto c
	}
	by = aF
	goto m
e:
	dF = 0
	dG = g
	dH = aT
	dI = aU
	dJ = aV
	dK = g
	dL = dF
	dM = dF
	dN = dF
	dO = aI
	dP = aH
	goto as
b:
	cj = 0
	dG = g
	dH = y
	dI = z
	dJ = cj
	dK = g
	dL = cj
	dM = cj
	dN = cj
	dO = a3
	dP = A
	goto as
at:
	j8 = m.G5
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < j9 {
		kb = j8
		goto cm
	}
	ka = m.G5
	*(*int32)(unsafe.Add(a, uint32(ka))) = j9 + 1
	kb = ka
cm:
	dS = j7
	kL = j0
	br = j1
	bs = j2
	bt = j3
	bu = j4
	bv = j5
	bw = j6
	kM = kb
	goto bU
F:
	jZ = 0
	j0 = b
	j1 = g
	j2 = cz
	j3 = jZ
	j4 = jZ
	j5 = hd
	j6 = he
	j7 = e
	goto at
a:
	jV = l
	jW = n
	jX = o
	jY = 0
	goto ca
G:
	jU = 0
	l = jU
	n = 124
	o = jU
	goto a
au:
	jT = 0
	j0 = b
	j1 = jT
	j2 = jP
	j3 = jQ
	j4 = jR
	j5 = jS
	j6 = jT
	j7 = e
	goto at
n:
	dC = 0
	jP = cb
	jQ = dC
	jR = dC
	jS = dC
	goto au
av:
	of = *(*int32)(unsafe.Add(a, uint32(af)+4))
	og = m.G43
	if of == og {
		goto cn
	}
	bo = af
	jE = -2147483647
	jF = b + 48 | 4
	aS = 0
co:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	oh = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	if ag == 0 {
		goto G
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jG {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = jG + 1
cp:
	ca = m.Env.PyObject_Vectorcall(m, bo, jF, jE, ag)
	a = m.M
	if aS == 0 {
		goto H
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jH {
		goto H
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jI
	if jI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jJ {
		goto aw
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jK
	if jK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jL {
		goto ax
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jM
	if jM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ax:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if ca == bp {
		goto G
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jN {
		cb = bp
		goto n
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jO
	if jO != 0 {
		cb = bp
		goto n
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	cb = bp
	goto n
ay:
	nE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	nF = m.G43
	if nE == nF {
		goto cq
	}
	bj = ab
	aN = 0
	h1 = -2147483647
	h2 = b + 52
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	h3 = 0
	as = Fn7449(m, bj, h2, h1, h3)
	a = m.M
	if aN == h3 {
		goto I
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h4 {
		goto I
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h5
	if h5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	h6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h6 {
		goto az
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = h7
	if h7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if as != 0 {
		goto cs
	}
	l = aO
	n = 126
	o = 0
	goto a
aA:
	nB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nC = m.G43
	if nB == nC {
		goto ct
	}
	bi = aa
	aq = 0
	hI = -2147483647
	hJ = b + 48 | 4
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	nD = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[166])))
	if ar == 0 {
		hT = aq
		goto cv
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hK {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = hK + 1
cw:
	hL = m.Env.PyObject_Vectorcall(m, bi, hJ, hI, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hL
	if aq == 0 {
		goto J
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hM {
		goto J
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hN
	if hN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	hO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hO {
		goto aB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hP
	if hP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	hQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hQ {
		goto aC
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hR
	if hR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aC:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hS
	if hL != 0 {
		goto cx
	}
	hT = hS
cv:
	l = hT
	n = 135
	o = 0
	goto a
cy:
	bR = 0
	Fn7453(m, aM, bR, bR, bR)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hB {
		goto aD
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hC
	if hC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hD
	l = bR
	n = de
	o = hD
	goto a
l:
	l = bP
	n = bQ
	o = 0
	goto a
b4:
	Z = 0
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[167])))
	m4 = m.Env.PyObject_HasAttrWithError(m, e, m3)
	a = m.M
	switch m4 + 1 {
	case 0:
		F = e
		p = b
		G = Z
		q = d
		H = 123
		r = Z
		s = Z
		I = Z
		J = Z
		K = Z
		L = Z
		N = Z
		goto d
	case 1:
		goto cz
	default:
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hg
	hh = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[156])))
	c3 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[168])))
	m6 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, m5, c3, m6)
	a = m.M
	if be == hg {
		goto cA
	}
	hi = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hi {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hi + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	af = be
	goto av
b5:
	lO = m.Env.PyObject_GetAttr(m, e, em)
	a = m.M
	t = lO
	goto b6
b8:
	cv = eq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	es = cv
cD:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto D
cC:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < er {
		goto D
	}
	es = er
	goto cD
b9:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		ex = cy
		goto cE
	}
	ew = cy + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	ex = ew
cE:
	cz = 0
	lS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if lS < 1 {
		c2 = ex
		hd = cz
		he = cz
		goto aE
	}
	ey = b + 48 | 4
	ez = b + 52
	cA = 0
	aH = cA
	cB = cA
	aI = cA
cF:
	lT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = *(*int32)(unsafe.Add(a, uint32(lT+cB<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eA + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lU = m.G21
	if eB == lU {
		goto cH
	}
	lV = m.G20
	if eB != lV {
		goto cI
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eC != 2 {
		a1 = eC
		goto aF
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eE {
		eF = eD
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eE + 1
	lW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eF = lW
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	cC = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eG {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eG + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	cF = bA
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	A = cF
K:
	if aH == 0 {
		goto L
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e2 {
		goto L
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e3
	if e3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e4
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == e4 {
		goto M
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e6
	if e6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	e8 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[156])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[169])))
	mg = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, mf, cJ, mg)
	a = m.M
	if a4 == e7 {
		goto cL
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e9 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e9 + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a5 = a4
cN:
	B = 0
	fe = m.Env.PyObject_IsInstance(m, a3, a5)
	a = m.M
	if fe == -1 {
		fj = B
		goto aI
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aJ:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fh
	if fe == fh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	mn = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[170])))
	mo = m.G5
	if cL == mo {
		goto cO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	mq = m.G17
	if fi == mq {
		goto aL
	}
	if mp&268435456 == 0 {
		goto aL
	}
cO:
	mr = m.Env.PyNumber_Remainder(m, cL, A)
	a = m.M
	aj = mr
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	cM = 117
	if aj == 0 {
		y = B
		z = cM
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fk
	mt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[171])))
	if ak == fk {
		y = B
		z = cM
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fl {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fl + 1
cQ:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[172])))
	a6 = m.Env.PyObject_Vectorcall(m, mv, ez, int32(-2147483647), ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	fm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fm {
		goto aM
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fn
	if fn != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fo {
		goto aN
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fp
	if fp != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aN:
	if a6 == 0 {
		y = B
		z = cM
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fq {
		goto aO
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fr
	if fr != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	cN = mw
cR:
	al = *(*int32)(unsafe.Add(a, uint32(cN)))
	if al == 0 {
		goto cS
	}
	mx = m.G5
	if al != mx {
		goto cT
	}
cS:
	fs = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if fs != 0 {
		cN = fs
		goto cR
	}
	cO = 0
	am = cO
	h = cO
	j = cO
cU:
	fv = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[156])))
	cQ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[173])))
	mA = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mz, cQ, mA)
	a = m.M
	if a8 == 0 {
		goto cV
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fw + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	T = a8
cX:
	mE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mF = m.G43
	if mE == mF {
		goto cY
	}
	U = T
	fC = -2147483647
	x = 0
	fD = ey
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	mG = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	if V == 0 {
		goto c0
	}
	fE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fE {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fE + 1
c1:
	fF = m.Env.PyObject_Vectorcall(m, U, fD, fC, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fF
	if x == 0 {
		goto N
	}
	fG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fG {
		goto N
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fH
	if fH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	fI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fI {
		goto aP
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fJ
	if fJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fK {
		goto aQ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fL
	if fL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aQ:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fF == 0 {
		goto c2
	}
	fM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fM {
		goto aR
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fN
	if fN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aR:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	if h == fO {
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fP {
		goto O
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fQ
	if fQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	if am == 0 {
		goto P
	}
	fR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fR {
		goto P
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fS
	if fS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
P:
	if j == 0 {
		goto f
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fT {
		goto f
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fU
	if fU != 0 {
		goto f
	}
c3:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	mX = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y == c1 {
		goto c4
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g7 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = g7 + 1
c5:
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[172])))
	bd = m.Env.PyObject_Vectorcall(m, mZ, ez, int32(-2147483648), Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	g8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g8 {
		goto aS
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g9
	if g9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if bd != 0 {
		goto c6
	}
c4:
	y = B
	z = 122
	goto b
aE:
	if 1073741823 < c2 {
		goto F
	}
	hf = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hf
	if hf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto F
c7:
	m1 = *(*int32)(unsafe.Add(a, uint32(g)))
	c2 = m1
	hd = a3
	he = A
	goto aE
aK:
	hc = cB + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hc < m0 {
		aH = A
		cB = hc
		aI = a3
		goto cF
	}
	goto c7
aL:
	ms = m.Env.PyUnicode_Format(m, cL, A)
	a = m.M
	aj = ms
	goto cP
aI:
	y = fj
	z = 116
	goto b
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eU
	fc = m.G1
	if aJ != 0 {
		goto c9
	}
	fd = 24710
da:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fc + fd
	mk = m.G25
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, fc+49421, b+32)
	a = m.M
	aT = cI
	aU = bB
	aV = 0
	goto e
db:
	eZ = 0
	md = m.T0[cH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	me = Fn7596(m, md, 2)
	a = m.M
	if me < eZ {
		aT = eZ
		aU = bB
		aV = i
		goto e
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e0 {
		A = aJ
		goto K
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e1
	if e1 != 0 {
		A = aJ
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = aJ
	goto K
aT:
	aT = eX
	aU = eY
	aV = 0
	goto e
cI:
	bB = 115
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto dc
	}
	eQ = 0
	aT = eQ
	aU = bB
	aV = eQ
	goto e
dd:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	eM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eM {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eM + 1
de:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	eN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eN {
		cF = a2
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = eN + 1
	cF = a2
	goto aG
aF:
	if a1 < 3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	lX = m.G1
	lY = m.G25
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l7 = m.Env.PyErr_Format(m, lZ, lX+98363, b)
	a = m.M
	eI = 0
	aT = eI
	aU = 115
	aV = eI
	goto e
cH:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eH == 2 {
		goto dd
	}
	a1 = eH
	goto aF
df:
	cD = 0
	eJ = 115
	if a1 < cD {
		eX = cD
		eY = eJ
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	eK = m.G1
	if a1 == 1 {
		goto dg
	}
	eL = 24710
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK + eL
	l8 = m.G25
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, eK+49421, b+16)
	a = m.M
	aT = cD
	aU = eJ
	aV = 0
	goto e
dg:
	eL = 98896
	goto dh
dc:
	eR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eR {
		goto aU
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eS
	if eS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aU:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	mb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(mb)+112))
	aJ = m.T0[cH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	if aJ == cG {
		eU = cG
		goto di
	}
	eT = m.T0[cH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eT
	if eT != 0 {
		goto db
	}
	eU = 1
di:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eV {
		goto aV
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aV:
	cI = 0
	mc = Fn7469(m)
	a = m.M
	if mc == cI {
		goto c8
	}
	eX = cI
	eY = bB
	goto aT
cL:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto aW
	}
	mh = m.G11
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_GivenExceptionMatches(m, fa, mi)
	a = m.M
	if mj != 0 {
		goto dj
	}
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fb
	y = fb
	z = 116
	goto b
aW:
	cK = Fn7466(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	if cK != 0 {
		a5 = cK
		goto cN
	}
	fj = 0
	goto aI
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
c9:
	fd = 98896
	goto da
cT:
	ft = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ft {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ft + 1
dk:
	cP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fu {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fu + 1
dl:
	my = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	am = al
	h = cP
	j = my
	goto cU
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	mH = m.G10
	bE = 119
	if f7 == 0 {
		X = bE
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	W = *(*int32)(unsafe.Add(a, uint32(mH)))
	if ao == W {
		goto Q
	}
	mI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(mI)+84))
	if f8&67108864 == 0 {
		goto dm
	}
	mJ = Fn7599(m, ao, W)
	a = m.M
	cW = mJ
aX:
	if cW == 0 {
		X = bE
		goto k
	}
Q:
	gd = m.G1
	Fn7465(m, gd+21816, 119, gd+1473)
	a = m.M
	Fn7610(m, a7, b+108, b+100, b+104)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ge = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ge {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ge + 1
dn:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	gg = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mR
	ap = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[171])))
	if ap == gf {
		goto aY
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gh {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gh + 1
do:
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[172])))
	bF = m.Env.PyObject_Vectorcall(m, mT, ey, int32(-2147483646), ap)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gi {
		goto aZ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gj
	if gj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	if bF == 0 {
		goto aY
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gk {
		goto a0
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gl
	if gl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a0:
	gm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gm {
		goto a1
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gn
	if gn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a1:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bG == 0 {
		goto R
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gr {
		goto a2
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gs
	if gs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gt
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH == gt {
		goto S
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gu {
		goto S
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gv
	if gv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
S:
	gw = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = am
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gx
	if bI == gx {
		goto T
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gy {
		goto T
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gz
	if gz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
T:
	if h == 0 {
		goto U
	}
	gA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gA {
		goto U
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gB
	if gB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	if j == 0 {
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gC {
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gD
	if gD == 0 {
		goto c3
	}
	goto f
c0:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f4
	if x == f4 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f5 {
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f6
	if f6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto j
g:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fX
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bD == fX {
		goto V
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fY {
		goto V
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fZ
	if fZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
V:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f0
	goto j
cV:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto dp
	}
	mB = m.G11
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_GivenExceptionMatches(m, fx, mC)
	a = m.M
	if mD == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	cR = Fn7466(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cR
	if cR == 0 {
		goto g
	}
	T = cR
	goto cX
cY:
	bC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fy {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fy + 1
dq:
	fz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fz {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fz + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	fA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fA {
		goto a4
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fB
	if fB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a4:
	U = bC
	fC = 2
	x = cS
	fD = b + 48
	goto cZ
c2:
	if an == 0 {
		goto g
	}
	fV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fV {
		goto g
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fW
	if fW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
k:
	g0 = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = am
	if bN == 0 {
		goto W
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g1 {
		goto W
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g2
	if g2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
W:
	if h == 0 {
		goto X
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g3 {
		goto X
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g4
	if g4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if j == 0 {
		y = B
		z = X
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		y = B
		z = X
		goto b
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		y = B
		z = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = B
	z = X
	goto b
dm:
	mK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+84))
	if -1 < mL {
		goto o
	}
	if -1 < f8 {
		goto o
	}
	mM = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	if mM&1073741824 == 0 {
		goto o
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if mN&64 == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)+172))
	if cT == 0 {
		goto ds
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if f9 < 1 {
		X = bE
		goto k
	}
	cU = cT + 16
	ga = f9
dt:
	mO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if mO == W {
		goto Q
	}
	gb = ga + -1
	if gb == 0 {
		X = bE
		goto k
	}
	cU = cU + 4
	ga = gb
	goto dt
o:
	mQ = m.Env.PyErr_GivenExceptionMatches(m, ao, W)
	a = m.M
	cW = mQ
	goto aX
ds:
	cV = ao
du:
	if cV == 0 {
		goto dv
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cV)+128))
	if gc != W {
		cV = gc
		goto du
	}
	goto Q
dv:
	mP = m.G14
	cW = base.B2i32(W == mP)
	goto aX
aY:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	C = *(*int32)(unsafe.Add(a, uint32(gE)))
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(gE))) = cX
	if C == cX {
		goto dw
	}
	mU = m.G5
	if C != mU {
		goto dx
	}
dw:
	if C == 0 {
		goto Y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	gJ = 0
	bb = gJ
	gK = cX
	bc = gJ
dy:
	Fn7610(m, a9, b+96, b+92, b+88)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gL {
		goto a5
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gM
	if gM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	gN = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	if bJ == 0 {
		goto Z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gO {
		goto Z
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gP
	if gP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Z:
	if bc == 0 {
		goto aa
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gQ {
		goto aa
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gR
	if gR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aa:
	if bb == 0 {
		goto ab
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gS {
		goto ab
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gT
	if gT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bL == 0 {
		goto a6
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	if mV == aK {
		goto a6
	}
	mW = m.Env.PyException_SetTraceback(m, bL, aK)
	a = m.M
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = bL
	if bM == 0 {
		goto ac
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gU {
		goto ac
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gV
	if gV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ac:
	if bK == 0 {
		goto ad
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gW {
		goto ad
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gX
	if gX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ad:
	if aK == 0 {
		goto ae
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gY {
		goto ae
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gZ
	if gZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	X = 121
	goto k
dx:
	cY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gH + 1
dz:
	ba = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ba != 0 {
		goto dA
	}
	cZ = 0
a7:
	bb = cZ
	gK = C
	bc = cY
	goto dy
dA:
	gI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gI {
		cZ = ba
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gI + 1
	cZ = ba
	goto a7
c6:
	ha = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ha {
		goto a8
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hb
	if hb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto aK
cz:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	na = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	nb = m.G38
	if c6 == nb {
		goto a9
	}
	if na&134217728 != 0 {
		goto a9
	}
	nc = m.G38
	nd = m.Env.PyType_IsSubtype(m, c6, nc)
	a = m.M
	if nd == 0 {
		goto dB
	}
a9:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hk
	hl = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[156])))
	c7 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[175])))
	nf = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, ne, c7, nf)
	a = m.M
	if bf == hk {
		goto dC
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hm {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hm + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	ab = bf
	goto ay
cA:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto ba
	}
	m7 = m.G11
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, hj, m8)
	a = m.M
	if m9 != 0 {
		goto dE
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c4
	l = c4
	n = 124
	o = c4
	goto a
ba:
	c5 = Fn7466(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	if c5 != 0 {
		af = c5
		goto av
	}
	goto G
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
dB:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+87)))
	if nj&16 == 0 {
		goto dF
	}
	hp = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[156])))
	da = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[176])))
	nl = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, nk, da, nl)
	a = m.M
	if bg == 0 {
		goto dG
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hq {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hq + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	aa = bg
	goto aA
dC:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto bb
	}
	ng = m.G11
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, hn, nh)
	a = m.M
	if ni != 0 {
		goto dI
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	l = c8
	n = 126
	o = c8
	goto a
bb:
	c9 = Fn7466(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	if c9 != 0 {
		ab = c9
		goto ay
	}
	ho = 0
	l = ho
	n = 126
	o = ho
	goto a
dI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
dF:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hs
	np = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[177])))
	nq = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if hu == hs {
		goto dJ
	}
	nr = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, bO, ht)
	a = m.M
	D = nr
dK:
	hv = 0
	if D != 0 {
		goto dL
	}
	l = hv
	n = 138
	o = 0
	goto a
dG:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto bc
	}
	nm = m.G11
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, hr, nn)
	a = m.M
	if no != 0 {
		goto dM
	}
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	l = db
	n = 135
	o = db
	goto a
bc:
	dc = Fn7466(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	if dc != 0 {
		aa = dc
		goto aA
	}
	l = d
	n = 135
	o = 0
	goto a
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
dJ:
	ns = m.Env.PyObject_GetAttr(m, bO, ht)
	a = m.M
	D = ns
	goto dK
dL:
	nt = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[178])))
	nu = m.G5
	if dd == nu {
		goto dN
	}
	hw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(hw)+84))
	nw = m.G17
	if hw == nw {
		goto bd
	}
	if nv&268435456 == 0 {
		goto bd
	}
dN:
	nx = m.Env.PyNumber_Remainder(m, dd, D)
	a = m.M
	aL = nx
dO:
	de = 137
	if aL == 0 {
		l = hv
		n = de
		o = D
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hx {
		goto be
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hy
	if hy != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	nz = m.G10
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	aM = Fn7449(m, nA, b+52, -2147483647, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	Fn7424(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	hz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hz {
		goto bf
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hA
	if hA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bf:
	if aM != 0 {
		goto cy
	}
	bP = bh
	bQ = de
	goto l
bd:
	ny = m.Env.PyUnicode_Format(m, dd, D)
	a = m.M
	aL = ny
	goto dO
ct:
	bS = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hE + 1
dP:
	hF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hF {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hF + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	hG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hG {
		goto bg
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hH
	if hH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bg:
	bi = bS
	aq = df
	hI = 2
	hJ = b + 48
	goto cu
cx:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hU = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hU {
		goto bh
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = hV
	if hV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bh:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hW
	cb = hW
	goto n
cq:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hX {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hX + 1
dR:
	hY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hY {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hY + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	hZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hZ {
		goto bi
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h0
	if h0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bi:
	bj = bU
	aN = bT
	h1 = 2
	h2 = b + 48
	goto cr
cs:
	bV = 127
	h8 = m.Env.PyObject_Size(m, as)
	a = m.M
	if h8 == -1 {
		ay = aO
		az = bV
		goto h
	}
	u = m.Env.PyLong_FromSsize_t(m, h8)
	a = m.M
	if u == 0 {
		ay = aO
		az = bV
		goto h
	}
	nG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nH = m.G17
	if nG != nH {
		goto dT
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		ia = dh
		goto dU
	}
	h9 = dh + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = h9
	ia = h9
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	bk = u
	dj = ia
dV:
	if 1073741823 < dj {
		goto bj
	}
	ib = dj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ib
	if ib != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bj:
	ic = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if ic == -1 {
		ay = aO
		az = bV
		goto h
	}
	id = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < id {
		goto bk
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ie
	if ie != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bk:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ig
	ih = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[156])))
	dk = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[179])))
	nK = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, nJ, dk, nK)
	a = m.M
	if bW == ig {
		goto dW
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ii {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ii + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
dY:
	nO = m.G31
	if l5 == nO {
		goto bl
	}
	nP = m.G30
	if l5 == nP {
		goto bl
	}
	nQ = m.G5
	if l5 != nQ {
		goto dZ
	}
bl:
	nR = m.G31
	io = base.B2i32(l5 == nR)
d0:
	if io == 0 {
		goto d1
	}
	dl = 0
	dm = 129
	dn = m.Env.PyObject_Size(m, e)
	a = m.M
	if dn == -1 {
		goto af
	}
	ip = 10001
	if ip < dn {
		goto d2
	}
	iq = ip
d3:
	v = m.Env.PyLong_FromSsize_t(m, iq+-2)
	a = m.M
	if v == 0 {
		goto af
	}
	nS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nT = m.G17
	if nS != nT {
		goto d4
	}
	ir = *(*int32)(unsafe.Add(a, uint32(v)))
	if ir <= 1073741823 {
		goto d5
	}
	ac = v
ag:
	iv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if iv == -1 {
		dz = ac
		dA = dm
		dB = dl
		goto ah
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iw {
		goto bm
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ix
	if ix != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bm:
	iy = m.Env.PyLong_FromSsize_t(m, iv)
	a = m.M
	if iy == 0 {
		goto af
	}
	at = iy
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	aP = m.Env.PyLong_FromSsize_t(m, ic+4)
	a = m.M
	if aP != 0 {
		goto d6
	}
	ay = 0
	az = 130
h:
	jy = 0
	b4 = ay
	b5 = az
	b6 = jy
	b7 = jy
ai:
	jz = 0
	cc = b4
	cd = b5
	ce = b6
	cf = b7
	cg = jz
	ch = jz
	ci = as
	goto E
ah:
	b4 = dz
	b5 = dA
	b6 = 0
	b7 = dB
	goto ai
dT:
	di = m.Env.PyObject_Str(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	if di == 0 {
		dz = aO
		dA = bV
		dB = u
		goto ah
	}
	nI = *(*int32)(unsafe.Add(a, uint32(u)))
	bk = di
	dj = nI
	goto dV
dW:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij == 0 {
		goto bo
	}
	nL = m.G11
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = m.Env.PyErr_GivenExceptionMatches(m, ij, nM)
	a = m.M
	if nN != 0 {
		goto d7
	}
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ik
	ay = ik
	az = 128
	goto h
bo:
	il = Fn7466(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = il
	if il != 0 {
		goto dY
	}
	ay = 0
	az = 128
	goto h
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dZ:
	im = 0
	in = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if im <= in {
		io = in
		goto d0
	}
	ay = im
	az = 129
	goto h
af:
	dz = 0
	dA = dm
	dB = dl
	goto ah
d1:
	nV = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[180])))
	iz = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < iz {
		at = dp
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = iz + 1
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[180])))
	at = nX
	goto bn
d2:
	iq = dn
	goto d3
bp:
	if 1073741823 < do {
		ac = bX
		goto ag
	}
	iu = do + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iu
	if iu != 0 {
		ac = bX
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ac = bX
	goto ag
d4:
	it = m.Env.PyObject_Str(m, v)
	a = m.M
	if it != 0 {
		goto d8
	}
	b4 = 0
	b5 = dm
	b6 = v
	b7 = dl
	goto ai
d5:
	is = ir + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = is
	do = is
	bX = v
	goto bp
d8:
	nU = *(*int32)(unsafe.Add(a, uint32(v)))
	do = nU
	bX = it
	goto bp
d6:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	nZ = m.G43
	if nY == nZ {
		goto d9
	}
	av = 0
	iE = b + 48 | 4
	bl = au
	iF = -2147483648
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	n0 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[181])))
	if aw == 0 {
		iS = aP
		iT = av
		goto eb
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iG {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = iG + 1
ec:
	iH = m.Env.PyObject_Vectorcall(m, bl, iE, iF, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iH
	if av == 0 {
		goto aj
	}
	iI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iI {
		goto aj
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iJ
	if iJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	iK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iK {
		goto bq
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iL
	if iL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iM {
		goto br
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iN
	if iN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
br:
	iO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iO {
		goto bs
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iP
	if iP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bs:
	iQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iQ {
		goto bt
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iR
	if iR != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bt:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dr
	if iH != 0 {
		goto ed
	}
	iS = dr
	iT = dr
eb:
	b4 = iS
	b5 = 128
	b6 = 0
	b7 = iT
	goto ai
d9:
	bY = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iA + 1
ee:
	iB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iB {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iB + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	iC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iC {
		goto bu
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iD
	if iD != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bu:
	av = dq
	iE = b + 48
	bl = bY
	iF = 1
	goto ea
ed:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	iU = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[156])))
	dt = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[182])))
	n2 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, n1, dt, n2)
	a = m.M
	if bm == ds {
		goto eg
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iV {
		E = bm
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = iV + 1
	E = bm
bv:
	n6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n7 = m.G43
	if n6 == n7 {
		goto eh
	}
	i2 = 0
	i3 = b + 52
	aQ = E
	i4 = -2147483648
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i2
	n8 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[183])))
	if ax == 0 {
		jc = aQ
		goto ej
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i5 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = i5 + 1
ek:
	n9 = m.Env.PyObject_Vectorcall(m, aQ, i3, i4, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n9
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 == 0 {
		goto ak
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i6 {
		goto ak
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i7
	if i7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i8 {
		goto bw
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i9
	if i9 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bw:
	ja = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ja {
		goto bx
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jb
	if jb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bx:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b2 != 0 {
		goto el
	}
	jc = 0
ej:
	ju = 0
	jv = 132
	jw = jc
em:
	jx = 0
	cc = ju
	cd = jv
	ce = jw
	cf = jx
	cg = jx
	ch = bZ
	ci = as
	goto E
by:
	jt = 0
	ju = jt
	jv = 132
	jw = jt
	goto em
eg:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto en
	}
	n3 = m.G11
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_GivenExceptionMatches(m, iW, n4)
	a = m.M
	if n5 == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	iX = Fn7466(m, dt)
	a = m.M
	if iX == 0 {
		goto by
	}
	E = iX
	goto bv
eh:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	du = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iY {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iY + 1
eo:
	iZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < iZ {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = iZ + 1
ep:
	i0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < i0 {
		goto bz
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i1
	if i1 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bz:
	i2 = b0
	i3 = b + 48
	aQ = du
	i4 = 1
	goto ei
el:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jd
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[184])))
	ad = Fn7447(m, ob)
	a = m.M
	if ad != 0 {
		goto eq
	}
	dx = jd
	dy = 0
bA:
	cc = dx
	cd = 133
	ce = dy
	cf = 0
	cg = b2
	ch = bZ
	ci = as
	goto E
er:
	jq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jq {
		goto bB
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jr
	if jr != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bB:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = js
	jP = b2
	jQ = bZ
	jR = as
	jS = js
	goto au
eq:
	oc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	od = m.G43
	if oc == od {
		goto es
	}
	aR = ad
	b3 = 0
	ji = -2147483647
	jj = b + 48 | 4
et:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3
	oe = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	if ae != 0 {
		goto eu
	}
	dx = aR
	dy = b3
	goto bA
es:
	dv = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	je = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < je {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = je + 1
ev:
	jf = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < jf {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = jf + 1
ew:
	jg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jg {
		goto bC
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jh
	if jh != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bC:
	aR = dv
	b3 = dw
	ji = 2
	jj = b + 48
	goto et
eu:
	jk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jk {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = jk + 1
ex:
	bn = m.Env.PyObject_Vectorcall(m, aR, jj, ji, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	Fn7424(m, b3)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jl {
		goto bD
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jm
	if jm != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jo {
		goto bE
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jp
	if jp != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bE:
	if bn != 0 {
		goto er
	}
	dx = jn
	dy = 0
	goto bA
cn:
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jA {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jA + 1
ey:
	jB = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jB {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jB + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	jC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jC {
		goto bF
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jD
	if jD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bF:
	bo = b9
	jE = 2
	jF = b + 48
	aS = b8
	goto co
bN:
	ck = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kc {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kc + 1
eA:
	kd = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kd {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = kd + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	ke = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ke {
		goto bG
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kf
	if kf != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bG:
	bq = cl
	kg = 1
	kh = b + 48
	aW = ck
	goto bO
bR:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kq = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < kq {
		goto bH
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = kr
	if kr != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ks = m.G5
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < kt {
		cr = b
		cs = ks
		goto C
	}
	dR = m.G5
	ku = kt + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = ku
	dT = dR
	cp = b
	dU = ku
	cq = dR
	goto bV
}
func Fn8472(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, mf, b, az, mg, en, mh, eo, mi, mj, ep, eq, dg, er, es, et int32
	var bL, mk, ml, cO, eu, ev, ew, ex, mm, ey, mn, ez, mo, mp, d, mq int32
	var eA, mr, eB, ms, mt, e, cP, eC, dh, mu, mv, c, eD, eE, di, eF int32
	var dj, mw, mx, cQ, eG, eH, eI, eJ, dk, f, my, eK, mz, eL, mA, mB int32
	var ar, mC, eM, mD, eN, mE, mF, aA, eO, dl, eP, eQ, eR, bb, eS, eT int32
	var eU, eV, eW, eX, mG, mH, mI, mJ, eY, eZ, mK, e0, mL, e1, mM, mN int32
	var O, e2, mO, e3, mP, e4, mQ, mR, X, e5, e6, e7, e8, e9, mS, mT int32
	var mU, mV, Y, fa, fb, fc, fd, mW, fe, ff, fg, fh, fi, fj, fk, mX int32
	var fl, fm, mY, mZ, fn, fo, m0, fp, m1, fq, m2, m3, fr, fs, ft, cR int32
	var m4, m5, N, m6, m7, as, m8, fu, m9, fv, na, nb, T, fw, fx, nc int32
	var fy, nd, fz, ne, nf, bc, ng, nh, dm, dn, fA, fB, fC, fD, bM, do int32
	var fE, fF, dp, fG, fH, fI, fJ, bN, dq, fK, bO, ni, fL, fM, dr, nj int32
	var fN, fO, nk, nl, P, fP, nm, fQ, nn, fR, no, np, Z, fS, fT, fU int32
	var fV, fW, nq, nr, ns, nt, v, fX, fY, fZ, f0, f1, nu, f2, nv, nw int32
	var nx, ny, bP, ds, f3, f4, nz, f5, nA, nB, nC, nD, nE, f6, nF, f7 int32
	var nG, bQ, f8, f9, nH, ga, cS, gb, gc, dt, bR, gd, ge, nI, gf, nJ int32
	var gg, nK, nL, aB, gh, gi, gj, nM, gk, nN, gl, nO, nP, aC, nQ, nR int32
	var gm, aD, gn, gp, nS, gq, nT, gr, nU, nV, gs, gt, gu, gv, y, nW int32
	var gw, nX, gx, nY, nZ, U, n0, gy, n1, gz, n2, n3, aE, cT, cU, gA int32
	var gB, gC, bd, gD, gE, gF, gG, gH, gI, gJ, gK, n4, n5, cV, gL, gM int32
	var gN, gO, gP, n6, gQ, n7, gR, n8, n9, at, be, gS, gT, gU, gV, gW int32
	var gX, oa, gY, ob, gZ, oc, od, Q, oe, g0, of, g1, og, oh, aa, g2 int32
	var du, g3, g4, g5, g6, oi, oj, ok, ol, w, g7, g8, g9, ha, om, hb int32
	var on, oo, op, oq, bS, dv, hc, hd, or, he, os, ot, ou, ov, ow, hf int32
	var ox, hg, oy, bT, hh, hi, oz, hj, dw, cW, hk, hl, hm, hn, oA, oB int32
	var bf, ho, hp, oC, hq, oD, hr, oE, oF, aF, oG, oH, hs, aG, cX, ht int32
	var hu, oI, hv, oJ, hw, oK, oL, hx, hy, hz, hA, bU, hB, cY, hC, hD int32
	var hE, hF, oM, hG, oN, hH, oO, oP, au, hI, oQ, hJ, oR, hK, oS, oT int32
	var aH, hL, hM, z, cZ, c0, c1, c2, hN, hO, hP, hQ, hR, oU, hS, oV int32
	var oW, oX, oY, bV, dx, hT, hU, oZ, hV, o0, o1, o2, o3, o4, hW, o5 int32
	var hX, o6, bW, hY, hZ, o7, h0, c3, h1, h2, h3, bg, o8, o9, r, pa int32
	var h4, pb, h5, pc, pd, R, pe, pf, pg, ph, h6, h7, pi, pj, pk, pl int32
	var h8, h9, ia, pm, pn, av, po, ib, pp, ic, pq, pr, V, id, ie, ps int32
	var ig, pt, ih, pu, pv, bh, pw, px, dy, dz, ii, ij, ik, il, dA, im int32
	var in, bX, c4, io, ip, iq, ir, dB, dC, bY, bZ, py, is, it, b0, pz int32
	var iu, pA, iv, pB, pC, aw, iw, pD, ix, pE, iy, pF, pG, aI, aJ, iz int32
	var iA, iB, iC, iD, pH, iE, pI, iF, pJ, pK, aK, iG, iH, iI, iJ, iK int32
	var iL, iM, pL, iN, pM, iO, pN, pO, aL, iP, pP, pQ, iQ, aM, iR, iS int32
	var pR, iT, pS, iU, pT, pU, iV, iW, iX, iY, c5, iZ, dD, dE, dF, dG int32
	var dH, dI, i0, i1, i2, i3, i4, pV, pW, A, pX, i5, pY, i6, pZ, p0 int32
	var ab, i7, i8, p1, p2, dJ, dK, i9, ja, jb, jc, jd, b1, dL, je, bi int32
	var jf, jg, p3, p4, ax, jh, ji, p5, jj, p6, jk, p7, p8, aN, jl, jm int32
	var p9, qa, bj, jn, jo, jp, jq, jr, js, jt, ju, bk, jv, jw, jx, jy int32
	var qb, qc, dM, jz, jA, b2, jB, b3, qd, jC, jD, dN, qe, jE, qf, jF int32
	var qg, qh, ac, jG, jH, jI, qi, qj, dO, dP, jJ, jK, jL, jM, b4, jN int32
	var dQ, jO, dR, jP, jQ, b5, jR, b6, qk, jS, jT, dS, jU, jV, jW, dT int32
	var dU, dV, bl, bm, dW, dX, dY, dZ, d0, d1, d2, d3, d4, jX, d5, d6 int32
	var d7, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, ql, d8 int32
	var qm, b7, kb, kc, qn, qo, qp, kd, ad, qq, ke, qr, kf, qs, qt, W int32
	var kg, kh, qu, ki, qv, kj, qw, qx, bn, kk, qy, qz, d9, ea, kl, km int32
	var kn, ko, bo, b8, kp, kq, c6, kr, ks, kt, ku, kv, kw, c7, kx, eb int32
	var b9, c8, c9, da, db, ky, ca, qA, kz, dc, kA, kB, dd, aO, aP, aQ int32
	var aR, t, u, s, kC, kD, qB, qC, de, kE, kF, kG, kH, qD, kI, qE int32
	var kJ, qF, qG, ae, qH, kK, qI, kL, qJ, qK, aS, kM, kN, kO, bp, kP int32
	var kQ, kR, kS, kT, kU, qL, kV, qM, kW, qN, qO, S, qP, kX, qQ, kY int32
	var qR, qS, af, kZ, k0, k1, k2, k3, k4, qT, qU, qV, qW, x, ec, ed int32
	var ee, ef, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, qX, lg, qY int32
	var qZ, q0, q1, cb, eg, lh, li, q2, lj, q3, q4, q5, q6, q7, lk, q8 int32
	var ll, q9, cc, lm, ln, ra, lo, df, lp, lq, rb, lr, rc, ls, rd, re int32
	var L, lt, rf, rg, bq, eh, lu, lv, lw, rh, ri, rj, rk, rl, rm, rn int32
	var ro, lx, ly, rp, br, ay, lz, lA, rq, lB, rr, lC, rs, rt, lD, lE int32
	var lF, lG, lH, ei, ej, ek, lI, lJ, lK, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, cd, ce, cf, cg, ch, ci, cj, ck, cl, lL, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, lM, lN, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, lO, lP, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, lQ, lR, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, B, C int32
	var D, E, F, G, H, I, J, K, lS, lT, lU, lV, lW, el, em, cH int32
	var h, i, j, k, l, n, o, p, q, lX, lY, lZ, cI, cJ, cK, cL int32
	var cM, cN, l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var ru, rv, md, me int64
	var rw float64
	g = 0
	mf = m.G0
	b = mf - 16
	m.G0 = b
	az = m.Env.PyList_New(m, g)
	a = m.M
	if az != 0 {
		goto bJ
	}
	el = 276
	em = 0
O:
	cH = 0
	h = b
	i = g
	j = el
	k = em
	l = cH
	n = cH
	o = cH
	p = cH
	q = cH
a:
	lX = m.G1
	Fn8378(m, lX+19183, j, lX+1789)
	a = m.M
	lY = h
	lZ = i
	cI = k
	cJ = l
	cK = n
	cL = o
	cM = p
	cN = q
bK:
	if cJ == 0 {
		goto u
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l1 {
		goto u
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l2
	if l2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
u:
	if cK == 0 {
		goto v
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < l3 {
		goto v
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = l4
	if l4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
v:
	if cL == 0 {
		goto w
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < l5 {
		goto w
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = l6
	if l6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
w:
	if cM == 0 {
		goto x
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < l7 {
		goto x
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = l8
	if l8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
x:
	if cN == 0 {
		goto y
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < l9 {
		goto y
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ma
	if ma != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
y:
	if cI == 0 {
		goto z
	}
	mb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mb {
		goto z
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mc
	if mc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
z:
	m.G0 = lY + 16
	return lZ
bJ:
	mg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[186])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if eo == 0 {
		goto bL
	}
	mi = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, l0, en, az)
	a = m.M
	ep = mi
bM:
	eq = 0
	if eq <= ep {
		goto bN
	}
	dg = 0
	dD = az
	dE = 276
	dF = eq
	dG = dg
	dH = dg
	dI = dg
P:
	i0 = 0
	aT = dD
	aU = dE
	aV = i0
	aW = dF
	aX = dG
	aY = dH
	aZ = dI
	a0 = i0
e:
	cd = aT
	ce = aU
	cf = aV
	cg = aW
	ch = aX
	ci = aY
	cj = aZ
	ck = a0
	cl = 0
j:
	lL = 0
	cm = cd
	cn = ce
	co = cf
	cp = lL
	cq = cg
	cr = ch
	cs = ci
	ct = cj
	cu = ck
	cv = cl
	cw = lL
Q:
	lM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lM {
		cx = cn
		cy = co
		cz = cp
		cA = cq
		cB = cr
		cC = cs
		cD = ct
		cE = cu
		cF = cv
		cG = cw
		goto A
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lN
	if lN != 0 {
		cx = cn
		cy = co
		cz = cp
		cA = cq
		cB = cr
		cC = cs
		cD = ct
		cE = cu
		cF = cv
		cG = cw
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	cx = cn
	cy = co
	cz = cp
	cA = cq
	cB = cr
	cC = cs
	cD = ct
	cE = cu
	cF = cv
	cG = cw
A:
	if cF == 0 {
		bs = cx
		bt = cy
		bu = cz
		bv = cA
		bw = cB
		bx = cC
		by = cD
		bz = cE
		bA = cG
		goto k
	}
	a1 = cx
	a2 = cy
	a3 = cz
	a4 = cA
	a5 = cB
	a6 = cC
	a7 = cD
	a8 = cE
	a9 = cF
	ba = cG
l:
	lO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lO {
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = ba
		goto k
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lP
	if lP != 0 {
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = ba
		goto k
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bs = a1
	bt = a2
	bu = a3
	bv = a4
	bw = a5
	bx = a6
	by = a7
	bz = a8
	bA = ba
k:
	if bA == 0 {
		bB = b
		bC = g
		bD = bs
		bE = bt
		bF = bu
		bG = bv
		bH = bw
		bI = bx
		bJ = by
		bK = bz
		goto m
	}
	ag = b
	ah = g
	ai = bs
	aj = bt
	ak = bu
	al = bv
	am = bw
	an = bx
	ao = by
	ap = bz
	aq = bA
f:
	lQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lQ {
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		bF = ak
		bG = al
		bH = am
		bI = an
		bJ = ao
		bK = ap
		goto m
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lR
	if lR != 0 {
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		bF = ak
		bG = al
		bH = am
		bI = an
		bJ = ao
		bK = ap
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bB = ag
	bC = ah
	bD = ai
	bE = aj
	bF = ak
	bG = al
	bH = am
	bI = an
	bJ = ao
	bK = ap
m:
	if bF == 0 {
		h = bB
		i = bC
		j = bD
		k = bE
		l = bG
		n = bH
		o = bI
		p = bJ
		q = bK
		goto a
	}
	B = bB
	C = bC
	D = bD
	E = bE
	F = bF
	G = bG
	H = bH
	I = bI
	J = bJ
	K = bK
c:
	lS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lS {
		h = B
		i = C
		j = D
		k = E
		l = G
		n = H
		o = I
		p = J
		q = K
		goto a
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lT
	if lT != 0 {
		h = B
		i = C
		j = D
		k = E
		l = G
		n = H
		o = I
		p = J
		q = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	h = B
	i = C
	j = D
	k = E
	l = G
	n = H
	o = I
	p = J
	q = K
	goto a
bL:
	mj = m.Env.PyObject_SetAttr(m, l0, en, az)
	a = m.M
	ep = mj
	goto bM
R:
	lW = 0
	h = b
	i = g
	j = lU
	k = lV
	l = d
	n = e
	o = c
	p = lW
	q = lW
	goto a
S:
	aT = ar
	aU = eO
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = dl
	goto e
T:
	cd = ar
	ce = eO
	cf = 0
	cg = d
	ch = e
	ci = c
	cj = f
	ck = lJ
	cl = lK
	goto j
B:
	lI = 0
	h = b
	i = g
	j = 289
	k = lI
	l = d
	n = e
	o = c
	p = f
	q = lI
	goto a
C:
	ek = 0
	ag = b
	ah = g
	ai = ei
	aj = ek
	ak = ek
	al = d
	am = e
	an = c
	ao = f
	ap = ek
	aq = ej
	goto f
U:
	ei = 289
	ej = lH
	goto C
V:
	h = b
	i = g
	j = 329
	k = t
	l = d
	n = e
	o = c
	p = s
	q = u
	goto a
W:
	B = b
	C = g
	D = 329
	E = t
	F = ae
	G = d
	H = e
	I = c
	J = s
	K = u
	goto c
h:
	lG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = lG + 1
bO:
	lY = b
	lZ = s
	cI = t
	cJ = d
	cK = e
	cL = c
	cM = s
	cN = u
	goto bK
bP:
	lc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lc {
		goto X
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ld
	if ld != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	le = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < le {
		goto Y
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lf
	if lf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	qX = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[187])))
	if x != lg {
		goto bQ
	}
	df = 1
D:
	lp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lp {
		goto Z
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lq
	if lq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if df == 0 {
		goto h
	}
	rb = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[188])))
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if ls == 0 {
		goto bR
	}
	rd = m.T0[ls].(func(*base.Module, int32, int32) int32)(m, l0, lr)
	a = m.M
	L = rd
bS:
	if L != 0 {
		goto bT
	}
	h = b
	i = g
	j = 330
	k = t
	l = d
	n = e
	o = c
	p = s
	q = u
	goto a
aa:
	cm = k5
	cn = k6
	co = k7
	cp = k8
	cq = d
	cr = e
	cs = c
	ct = k9
	cu = la
	cv = lb
	cw = 0
	goto Q
b:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kC + 1
bU:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kD
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	de = m.Env.PyObject_VectorcallMethod(m, qC, b+8, int32(-2147483647), kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kE {
		goto ab
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kF
	if kF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ab:
	if de != 0 {
		goto bV
	}
	h = b
	i = g
	j = 328
	k = t
	l = d
	n = e
	o = c
	p = s
	q = u
	goto a
d:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	t = aO
	u = aQ
	s = aR
	goto b
bW:
	kB = kz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kB
	dd = 0
	if kB != 0 {
		t = dd
		u = dd
		s = ca
		goto b
	}
	aO = dd
	aP = f
	aQ = dd
	aR = ca
	goto d
n:
	kA = 0
	t = kA
	u = kA
	s = dc
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = c6
	ca = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ca == 0 {
		lH = b9
		goto U
	}
	qA = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(qA))) = b9
	kz = *(*int32)(unsafe.Add(a, uint32(f)))
	if kz <= 1073741823 {
		goto bW
	}
	dc = ca
	goto n
o:
	ky = 0
	a1 = c8
	a2 = c9
	a3 = da
	a4 = d
	a5 = e
	a6 = c
	a7 = f
	a8 = ky
	a9 = db
	ba = ky
	goto l
bY:
	ka = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[190])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[191])))
	qm = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, ql, d8, qm)
	a = m.M
	if b7 == 0 {
		goto bZ
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kb {
		ad = b7
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kb + 1
	ad = b7
ac:
	qq = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[192])))
	qr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if kf == 0 {
		goto b0
	}
	qs = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, ad, ke)
	a = m.M
	W = qs
b1:
	if W == 0 {
		lH = ad
		goto U
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kg {
		goto ad
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kh
	if kh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	qu = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[186])))
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if kj == 0 {
		goto b2
	}
	qw = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, l0, ki)
	a = m.M
	bn = qw
b3:
	if bn != 0 {
		goto b4
	}
	kk = 0
	B = b
	C = g
	D = 289
	E = kk
	F = W
	G = d
	H = e
	I = c
	J = f
	K = kk
	goto c
E:
	j9 = 0
	t = j9
	u = j9
	s = f
	goto b
ae:
	if j8 != 0 {
		goto bY
	}
	goto E
af:
	j7 = 0
	ag = b
	ah = g
	ai = j4
	aj = j7
	ak = j5
	al = d
	am = e
	an = c
	ao = f
	ap = j7
	aq = j6
	goto f
ag:
	aT = j3
	aU = 297
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = N
	goto e
ah:
	h = b
	i = g
	j = j1
	k = j2
	l = d
	n = e
	o = c
	p = bR
	q = 0
	goto a
ai:
	B = b
	C = g
	D = jY
	E = jZ
	F = j0
	G = d
	H = e
	I = c
	J = bR
	K = 0
	goto c
F:
	aT = d5
	aU = d6
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = y
	a0 = d7
	goto e
G:
	jX = 0
	k5 = d0
	k6 = d1
	k7 = jX
	k8 = d2
	k9 = d3
	la = d4
	lb = jX
	goto aa
H:
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = y
	d4 = dZ
	goto G
g:
	h = b
	i = g
	j = bl
	k = bm
	l = d
	n = e
	o = c
	p = y
	q = 0
	goto a
I:
	B = b
	C = g
	D = dT
	E = dU
	F = dV
	G = d
	H = e
	I = c
	J = y
	K = 0
	goto c
aj:
	aT = jV
	aU = jW
	aV = r
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = 0
	goto e
ak:
	jV = jU
	jW = 317
	goto aj
b5:
	if A != 0 {
		goto b6
	}
	h = b
	i = g
	j = 320
	k = r
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
b7:
	jt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jt {
		goto al
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ju
	if ju != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	bk = m.Env.PyNumber_Add(m, ax, bj)
	a = m.M
	if bk != 0 {
		goto b8
	}
	ag = b
	ah = g
	ai = 317
	aj = r
	ak = bj
	al = d
	am = e
	an = c
	ao = f
	ap = 0
	aq = ax
	goto f
am:
	js = 0
	cm = jn
	cn = jo
	co = jp
	cp = js
	cq = d
	cr = e
	cs = c
	ct = f
	cu = jq
	cv = js
	cw = jr
	goto Q
an:
	i3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i3 {
		goto ao
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i4
	if i4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ao:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[191])))
	A = Fn8375(m, pW)
	a = m.M
	if i2 == 0 {
		goto b5
	}
	if A != 0 {
		goto b9
	}
	h = b
	i = g
	j = 317
	k = r
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
ap:
	i1 = 0
	h = b
	i = g
	j = 324
	k = i1
	l = d
	n = e
	o = c
	p = f
	q = i1
	goto a
bN:
	er = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < er {
		goto aq
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = es
	if es != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	et = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < et {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = et + 1
ca:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	cO = m.Env.PyObject_VectorcallMethod(m, ml, b+8, int32(-2147483647), bL)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eu {
		goto ar
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ev
	if ev != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ar:
	if cO == 0 {
		el = 277
		em = bL
		goto O
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ew {
		goto as
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ex
	if ex != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
as:
	mm = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[188])))
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if ez == 0 {
		goto cb
	}
	mo = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, l0, ey)
	a = m.M
	d = mo
cc:
	if d != 0 {
		goto cd
	}
	el = 279
	em = bL
	goto O
cb:
	mp = m.Env.PyObject_GetAttr(m, l0, ey)
	a = m.M
	d = mp
	goto cc
cd:
	mq = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[186])))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if eB == 0 {
		goto ce
	}
	ms = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, l0, eA)
	a = m.M
	e = ms
cf:
	if e != 0 {
		goto cg
	}
	cP = 0
	h = b
	i = g
	j = 280
	k = bL
	l = d
	n = cP
	o = cP
	p = cP
	q = cP
	goto a
ce:
	mt = m.Env.PyObject_GetAttr(m, l0, eA)
	a = m.M
	e = mt
	goto cf
cg:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eC {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eC + 1
ch:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dh
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	c = m.Env.PyObject_VectorcallMethod(m, mv, b+8, int32(-2147483647), dh)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eD {
		goto at
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eE
	if eE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
at:
	if c == 0 {
		di = 0
		h = b
		i = g
		j = 281
		k = dh
		l = d
		n = e
		o = di
		p = di
		q = di
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eF + 1
ci:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	cQ = m.Env.PyObject_VectorcallMethod(m, mx, b+8, int32(-2147483647), dj)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	if cQ == 0 {
		lU = 283
		lV = dj
		goto R
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
av:
	dk = 0
	f = m.Env.PyList_New(m, dk)
	a = m.M
	if f == 0 {
		lU = 284
		lV = dk
		goto R
	}
	my = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[188])))
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if eL == 0 {
		goto cj
	}
	mA = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, l0, eK)
	a = m.M
	ar = mA
ck:
	if ar != 0 {
		goto cl
	}
	h = b
	i = g
	j = 286
	k = dk
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cj:
	mB = m.Env.PyObject_GetAttr(m, l0, eK)
	a = m.M
	ar = mB
	goto ck
cl:
	mC = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[194])))
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if eN == 0 {
		goto cm
	}
	mE = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, l0, eM)
	a = m.M
	aA = mE
cn:
	eO = 286
	dl = 0
	if aA == dl {
		goto S
	}
	eP = m.Env.PyObject_Size(m, aA)
	a = m.M
	if eP == -1 {
		lJ = dl
		lK = aA
		goto T
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eQ {
		goto aw
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eR
	if eR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aw:
	bb = m.Env.PyLong_FromSsize_t(m, eP)
	a = m.M
	if bb == 0 {
		goto S
	}
	eS = 0
	eT = Fn8435(m, ar, bb)
	a = m.M
	if eT < eS {
		lJ = eS
		lK = bb
		goto T
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eU {
		goto ax
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eV
	if eV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	eW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eW {
		goto ay
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eX
	if eX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ay:
	if eT == 0 {
		goto co
	}
	mG = m.G31
	if c == mG {
		goto az
	}
	mH = m.G30
	if c == mH {
		goto az
	}
	mI = m.G5
	if c != mI {
		goto cp
	}
az:
	mJ = m.G31
	j8 = base.B2i32(c == mJ)
	goto ae
cm:
	mF = m.Env.PyObject_GetAttr(m, l0, eM)
	a = m.M
	aA = mF
	goto cn
co:
	mK = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[194])))
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if e1 == 0 {
		goto cq
	}
	mM = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, l0, e0)
	a = m.M
	O = mM
cr:
	if O != 0 {
		goto cs
	}
	e2 = 0
	h = b
	i = g
	j = 291
	k = e2
	l = d
	n = e
	o = c
	p = f
	q = e2
	goto a
cp:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if eY <= eZ {
		j8 = eZ
		goto ae
	}
	h = b
	i = g
	j = 288
	k = eY
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cq:
	mN = m.Env.PyObject_GetAttr(m, l0, e0)
	a = m.M
	O = mN
	goto cr
cs:
	mO = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[188])))
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if e4 == 0 {
		goto ct
	}
	mQ = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, l0, e3)
	a = m.M
	X = mQ
cu:
	if X != 0 {
		goto cv
	}
	e5 = 0
	B = b
	C = g
	D = 291
	E = e5
	F = O
	G = d
	H = e
	I = c
	J = f
	K = e5
	goto c
ct:
	mR = m.Env.PyObject_GetAttr(m, l0, e3)
	a = m.M
	X = mR
	goto cu
cv:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+52))
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)+56))
	if e8 == 0 {
		goto aA
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	if e9 == 0 {
		goto aA
	}
	mS = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, O, X)
	a = m.M
	Y = mS
aB:
	if Y != 0 {
		goto cw
	}
	j4 = 291
	j5 = O
	j6 = X
	goto af
aA:
	if e7 == 0 {
		goto cx
	}
	mT = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if mT != 0 {
		mU = Fn8460(m, O, X)
		a = m.M
		Y = mU
		goto aB
	}
cx:
	mV = Fn8461(m, O, X)
	a = m.M
	Y = mV
	goto aB
cw:
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	fc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	mW = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[195])))
	if Y != fe {
		goto cy
	}
	fh = 0
cz:
	fi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fi {
		goto aE
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fj
	if fj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fh != 0 {
		goto cA
	}
	mX = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[188])))
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if fm == 0 {
		goto cB
	}
	mY = m.T0[fm].(func(*base.Module, int32, int32, int32) int32)(m, l0, fl, d)
	a = m.M
	fn = mY
cC:
	fo = 0
	if fo <= fn {
		goto cD
	}
	h = b
	i = g
	j = 294
	k = fo
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cE:
	hO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hO {
		goto aF
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hP
	if hP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aF:
	hQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hQ {
		goto aG
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hR
	if hR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	oU = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[196])))
	if z != hS {
		goto cF
	}
	c3 = 1
J:
	h1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h1 {
		goto aH
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h2
	if h2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	if c3 == 0 {
		goto cG
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3 + 1
cH:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[197])))
	r = m.Env.PyObject_VectorcallMethod(m, o9, b+8, int32(-2147483647), bg)
	a = m.M
	Fn8364(m, l0)
	a = m.M
	if r != 0 {
		goto cI
	}
	h = b
	i = g
	j = 314
	k = 0
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
p:
	hN = 0
	a1 = cZ
	a2 = hN
	a3 = c0
	a4 = d
	a5 = e
	a6 = c
	a7 = f
	a8 = hN
	a9 = c1
	ba = c2
	goto l
cy:
	ff = 0
	fg = m.Env.PyUnicode_Contains(m, fe, Y)
	a = m.M
	if !(fg < ff) {
		fh = base.B2i32(fg != 1)
		goto cz
	}
	cZ = 291
	c0 = ff
	c1 = Y
	c2 = 0
	goto p
cA:
	nj = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[194])))
	fO = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if fO == 0 {
		goto cJ
	}
	nk = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, l0, fN)
	a = m.M
	P = nk
cK:
	if P != 0 {
		goto cL
	}
	fP = 0
	h = b
	i = g
	j = 299
	k = fP
	l = d
	n = e
	o = c
	p = f
	q = fP
	goto a
cB:
	mZ = m.Env.PyObject_SetAttr(m, l0, fl, d)
	a = m.M
	fn = mZ
	goto cC
cD:
	m0 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[186])))
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(m1)+76))
	if fq == 0 {
		goto cM
	}
	m2 = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, l0, fp, e)
	a = m.M
	fr = m2
cN:
	fs = 0
	if fs <= fr {
		goto cO
	}
	h = b
	i = g
	j = 295
	k = fs
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cM:
	m3 = m.Env.PyObject_SetAttr(m, l0, fp, e)
	a = m.M
	fr = m3
	goto cN
cO:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ft {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ft + 1
cP:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[198])))
	N = m.Env.PyObject_VectorcallMethod(m, m5, b+8, int32(-2147483647), cR)
	a = m.M
	Fn8364(m, l0)
	a = m.M
	if N == 0 {
		h = b
		i = g
		j = 296
		k = cR
		l = d
		n = e
		o = c
		p = f
		q = 0
		goto a
	}
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[191])))
	as = Fn8375(m, m7)
	a = m.M
	if as == 0 {
		h = b
		i = g
		j = 297
		k = cR
		l = d
		n = e
		o = c
		p = f
		q = N
		goto a
	}
	m8 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[192])))
	m9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(m9)+72))
	if fv == 0 {
		goto cQ
	}
	na = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, as, fu)
	a = m.M
	T = na
cR:
	if T != 0 {
		goto cS
	}
	B = b
	C = g
	D = 297
	E = 0
	F = as
	G = d
	H = e
	I = c
	J = f
	K = N
	goto c
cQ:
	nb = m.Env.PyObject_GetAttr(m, as, fu)
	a = m.M
	T = nb
	goto cR
cS:
	fw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fw {
		goto aI
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	nc = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[186])))
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fz == 0 {
		goto cT
	}
	ne = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, l0, fy)
	a = m.M
	bc = ne
cU:
	if bc == 0 {
		j3 = T
		goto ag
	}
	ng = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nh = m.G43
	if ng == nh {
		goto cV
	}
	bM = T
	do = 0
	fE = b + 12
	fF = -2147483647
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	dp = Fn8385(m, bM, fE, fF)
	a = m.M
	Fn8364(m, do)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fG {
		goto aJ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fH
	if fH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aJ:
	fI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fI {
		goto aK
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fJ
	if fJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aK:
	if dp != 0 {
		goto cX
	}
	h = b
	i = g
	j = 297
	k = 0
	l = d
	n = e
	o = c
	p = f
	q = N
	goto a
cT:
	nf = m.Env.PyObject_GetAttr(m, l0, fy)
	a = m.M
	bc = nf
	goto cU
cV:
	dm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < fA {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = fA + 1
cY:
	fB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fB {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fB + 1
cZ:
	fC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fC {
		goto aL
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fD
	if fD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	bM = dm
	do = dn
	fE = b + 8
	fF = 2
	goto cW
cX:
	bN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bN == 0 {
		dq = 0
		a1 = 297
		a2 = dq
		a3 = dq
		a4 = d
		a5 = e
		a6 = c
		a7 = f
		a8 = N
		a9 = dp
		ba = dq
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = dp
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fK + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = N
	bO = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bO == 0 {
		j3 = bN
		goto ag
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	*(*int32)(unsafe.Add(a, uint32(ni))) = bN
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(fL <= 1073741823) {
		t = 0
		u = N
		s = bO
		goto b
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	dr = 0
	if fM == dr {
		aO = dr
		aP = f
		aQ = N
		aR = bO
		goto d
	}
	t = dr
	u = N
	s = bO
	goto b
cJ:
	nl = m.Env.PyObject_GetAttr(m, l0, fN)
	a = m.M
	P = nl
	goto cK
cL:
	nm = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[188])))
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if fR == 0 {
		goto c1
	}
	no = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, l0, fQ)
	a = m.M
	Z = no
c2:
	if Z != 0 {
		goto c3
	}
	fS = 0
	cZ = 299
	c0 = fS
	c1 = P
	c2 = fS
	goto p
c1:
	np = m.Env.PyObject_GetAttr(m, l0, fQ)
	a = m.M
	Z = np
	goto c2
c3:
	fT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+52))
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+56))
	if fV == 0 {
		goto aM
	}
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	if fW == 0 {
		goto aM
	}
	nq = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, P, Z)
	a = m.M
	v = nq
aN:
	if v != 0 {
		goto c4
	}
	fX = 0
	cd = Z
	ce = 299
	cf = fX
	cg = d
	ch = e
	ci = c
	cj = f
	ck = fX
	cl = P
	goto j
aM:
	if fU == 0 {
		goto c5
	}
	nr = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	if nr != 0 {
		ns = Fn8460(m, P, Z)
		a = m.M
		v = ns
		goto aN
	}
c5:
	nt = Fn8461(m, P, Z)
	a = m.M
	v = nt
	goto aN
c4:
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto aO
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f0 {
		goto aP
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f1
	if f1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	nu = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[199])))
	if v != f2 {
		goto c6
	}
	cS = 1
K:
	gb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	if cS == 0 {
		goto c7
	}
	dt = 0
	bR = m.Env.PyList_New(m, dt)
	a = m.M
	if bR != 0 {
		goto c8
	}
	h = b
	i = g
	j = 301
	k = dt
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
c6:
	nv = m.G5
	if v == nv {
		cS = 0
		goto K
	}
	nw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nx = m.G17
	if nw != nx {
		goto c9
	}
	ny = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ny != 1 {
		goto da
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ds = bP & 32
	f3 = int32(uint32(bP)>>2) & 7
	if f3 == 1 {
		goto db
	}
	if f3 != 2 {
		goto dc
	}
	if ds == 0 {
		goto dd
	}
	if bP&64 != 0 {
		goto de
	}
	f4 = 28
df:
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(v+f4))))
	bQ = nz
q:
	if bQ == 58 {
		f8 = 2
		goto dg
	}
da:
	f8 = 3
dg:
	cS = base.B2i32(2 == f8)
	goto K
c9:
	f9 = 0
	nH = m.Env.PyObject_RichCompare(m, v, f2, int32(2))
	a = m.M
	ga = Fn8437(m, nH)
	a = m.M
	if f9 <= ga {
		cS = ga
		goto K
	}
	bB = b
	bC = g
	bD = 299
	bE = 0
	bF = v
	bG = d
	bH = e
	bI = c
	bJ = f
	bK = f9
	goto m
dc:
	if ds == 0 {
		goto dh
	}
	if bP&64 != 0 {
		goto di
	}
	f6 = 28
dj:
	f7 = v + f6
dk:
	nG = *(*int32)(unsafe.Add(a, uint32(f7)))
	bQ = nG
	goto q
dd:
	nD = *(*int32)(unsafe.Add(a, uint32(v)+28))
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD))))
	bQ = nE
	goto q
db:
	if ds == 0 {
		goto dl
	}
	if bP&64 != 0 {
		goto dm
	}
	f5 = 28
dn:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(v+f5))))
	bQ = nA
	goto q
de:
	f4 = 20
	goto df
dl:
	nB = *(*int32)(unsafe.Add(a, uint32(v)+28))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	bQ = nC
	goto q
dm:
	f5 = 20
	goto dn
dh:
	nF = *(*int32)(unsafe.Add(a, uint32(v)+28))
	f7 = nF
	goto dk
di:
	f6 = 20
	goto dj
c7:
	oM = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[194])))
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hH == 0 {
		goto do
	}
	oO = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, l0, hG)
	a = m.M
	au = oO
dp:
	if au != 0 {
		goto dq
	}
	hI = 0
	h = b
	i = g
	j = 312
	k = hI
	l = d
	n = e
	o = c
	p = f
	q = hI
	goto a
c8:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto aR
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aR:
	nI = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[194])))
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if gg == 0 {
		goto dr
	}
	nK = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, l0, gf)
	a = m.M
	aB = nK
ds:
	if aB != 0 {
		goto dt
	}
	j1 = 303
	j2 = dt
	goto ah
dr:
	nL = m.Env.PyObject_GetAttr(m, l0, gf)
	a = m.M
	aB = nL
	goto ds
dt:
	gh = m.Env.PyObject_Size(m, aB)
	a = m.M
	if gh == -1 {
		jY = 303
		jZ = 0
		j0 = aB
		goto ai
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gi {
		goto aS
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj
	if gj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aS:
	nM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[188])))
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if gl == 0 {
		goto du
	}
	nO = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l0, gk)
	a = m.M
	aC = nO
dv:
	if aC != 0 {
		goto dw
	}
	j1 = 304
	j2 = 0
	goto ah
du:
	nP = m.Env.PyObject_GetAttr(m, l0, gk)
	a = m.M
	aC = nP
	goto dv
dw:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[200])))
	gm = 1
	aD = Fn8444(m, aC, nR, gm, gm)
	a = m.M
	if aD == 0 {
		jY = 304
		jZ = 0
		j0 = aC
		goto ai
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gn {
		goto aT
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gp
	if gp != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aT:
	nS = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[188])))
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nT)+76))
	if gr == 0 {
		goto dx
	}
	nU = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, l0, gq, aD)
	a = m.M
	gs = nU
dy:
	gt = 0
	if gt <= gs {
		goto dz
	}
	aT = aD
	aU = 304
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = bR
	a0 = gt
	goto e
dx:
	nV = m.Env.PyObject_SetAttr(m, l0, gq, aD)
	a = m.M
	gs = nV
	goto dy
dz:
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto aU
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gv
	if gv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aU:
	y = bR
L:
	nW = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[188])))
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if gx == 0 {
		goto dA
	}
	nY = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, l0, gw)
	a = m.M
	U = nY
dB:
	if U != 0 {
		goto dC
	}
	bl = 305
	bm = 0
	goto g
dA:
	nZ = m.Env.PyObject_GetAttr(m, l0, gw)
	a = m.M
	U = nZ
	goto dB
dC:
	n0 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[194])))
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if gz == 0 {
		goto dD
	}
	n2 = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, l0, gy)
	a = m.M
	aE = n2
dE:
	cT = 305
	cU = 0
	if aE == cU {
		d5 = U
		d6 = cT
		d7 = cU
		goto F
	}
	gA = m.Env.PyObject_Size(m, aE)
	a = m.M
	if gA == -1 {
		dW = U
		dX = cT
		dY = aE
		dZ = cU
		goto H
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto aV
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	bd = m.Env.PyLong_FromSsize_t(m, gA)
	a = m.M
	if bd == 0 {
		d5 = U
		d6 = cT
		d7 = cU
		goto F
	}
	gD = 0
	gE = Fn8448(m, U, bd)
	a = m.M
	if gE < gD {
		dW = U
		dX = cT
		dY = bd
		dZ = gD
		goto H
	}
	gF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gF {
		goto aW
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gG
	if gG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	gH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gH {
		goto aX
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gI
	if gI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aX:
	if gE == 0 {
		dc = y
		goto n
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gJ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gJ + 1
dF:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gK
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	cV = m.Env.PyObject_VectorcallMethod(m, n5, b+8, int32(-2147483647), gK)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gL {
		goto aY
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gM
	if gM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aY:
	gN = 0
	if cV != 0 {
		goto dG
	}
	bl = 306
	bm = gN
	goto g
dD:
	n3 = m.Env.PyObject_GetAttr(m, l0, gy)
	a = m.M
	aE = n3
	goto dE
dG:
	gO = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gO {
		goto aZ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = gP
	if gP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aZ:
	n6 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[188])))
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gR == 0 {
		goto dH
	}
	n8 = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, l0, gQ)
	a = m.M
	at = n8
dI:
	if at != 0 {
		goto dJ
	}
	bl = 307
	bm = gN
	goto g
dH:
	n9 = m.Env.PyObject_GetAttr(m, l0, gQ)
	a = m.M
	at = n9
	goto dI
dJ:
	be = m.Env.PyLong_FromSsize_t(m, gh)
	a = m.M
	if be == 0 {
		dT = 307
		dU = 0
		dV = at
		goto I
	}
	gS = 0
	gT = Fn8448(m, at, be)
	a = m.M
	if !(gS <= gT) {
		d0 = be
		d1 = 307
		d2 = at
		d3 = y
		d4 = gS
		goto G
	}
	gU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gU {
		goto a0
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gV
	if gV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a0:
	gW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gW {
		goto a1
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gX
	if gX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a1:
	if gT == 0 {
		goto a2
	}
	oa = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[194])))
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if gZ == 0 {
		goto dK
	}
	oc = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, l0, gY)
	a = m.M
	Q = oc
dL:
	if Q != 0 {
		goto dM
	}
	bl = 307
	bm = 0
	goto g
dN:
	hB = 0
	cY = Fn8436(m, y, bf, hB)
	a = m.M
	if cY != 0 {
		goto dO
	}
	dT = 310
	dU = hB
	dV = bf
	goto I
dP:
	oC = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[188])))
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if hr == 0 {
		goto dQ
	}
	oE = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, l0, hq)
	a = m.M
	aF = oE
dR:
	if aF != 0 {
		goto dS
	}
	bl = 308
	bm = 0
	goto g
a2:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hm {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hm + 1
dT:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hn
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	bf = m.Env.PyObject_VectorcallMethod(m, oB, b+8, int32(-2147483647), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ho {
		goto a3
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hp
	if hp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a3:
	if bf != 0 {
		goto dN
	}
	bl = 310
	bm = 0
	goto g
dK:
	od = m.Env.PyObject_GetAttr(m, l0, gY)
	a = m.M
	Q = od
	goto dL
dM:
	oe = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[188])))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if g1 == 0 {
		goto dU
	}
	og = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l0, g0)
	a = m.M
	aa = og
dV:
	g2 = 307
	du = 0
	if aa == du {
		d5 = Q
		d6 = g2
		d7 = du
		goto F
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+52))
	g5 = *(*int32)(unsafe.Add(a, uint32(g3)+56))
	if g5 == 0 {
		goto a4
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	if g6 == 0 {
		goto a4
	}
	oi = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, Q, aa)
	a = m.M
	w = oi
a5:
	if w == 0 {
		dW = Q
		dX = g2
		dY = aa
		dZ = du
		goto H
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g7 {
		goto a6
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g8
	if g8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g9 {
		goto a7
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ha
	if ha != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a7:
	om = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[202])))
	if w != hb {
		goto dW
	}
	cW = 1
M:
	hk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hk {
		goto a8
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hl
	if hl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a8:
	if cW != 0 {
		goto dP
	}
	goto a2
dU:
	oh = m.Env.PyObject_GetAttr(m, l0, g0)
	a = m.M
	aa = oh
	goto dV
a4:
	if g4 == 0 {
		goto dX
	}
	oj = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	if oj != 0 {
		ok = Fn8460(m, Q, aa)
		a = m.M
		w = ok
		goto a5
	}
dX:
	ol = Fn8461(m, Q, aa)
	a = m.M
	w = ol
	goto a5
dW:
	on = m.G5
	if w == on {
		cW = 0
		goto M
	}
	oo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	op = m.G17
	if oo != op {
		goto dY
	}
	oq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if oq != 1 {
		goto dZ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dv = bS & 32
	hc = int32(uint32(bS)>>2) & 7
	if hc == 1 {
		goto d0
	}
	if hc != 2 {
		goto d1
	}
	if dv == 0 {
		goto d2
	}
	if bS&64 != 0 {
		goto d3
	}
	hd = 28
d4:
	or = int32(*(*uint16)(unsafe.Add(a, uint32(w+hd))))
	bT = or
r:
	if bT == 59 {
		hh = 2
		goto d5
	}
dZ:
	hh = 3
d5:
	cW = base.B2i32(2 == hh)
	goto M
dY:
	hi = 0
	oz = m.Env.PyObject_RichCompare(m, w, hb, int32(2))
	a = m.M
	hj = Fn8437(m, oz)
	a = m.M
	if hi <= hj {
		cW = hj
		goto M
	}
	dw = 0
	cx = 307
	cy = dw
	cz = dw
	cA = d
	cB = e
	cC = c
	cD = y
	cE = hi
	cF = w
	cG = dw
	goto A
d1:
	if dv == 0 {
		goto d6
	}
	if bS&64 != 0 {
		goto d7
	}
	hf = 28
d8:
	hg = w + hf
d9:
	oy = *(*int32)(unsafe.Add(a, uint32(hg)))
	bT = oy
	goto r
d2:
	ov = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(ov))))
	bT = ow
	goto r
d0:
	if dv == 0 {
		goto ea
	}
	if bS&64 != 0 {
		goto eb
	}
	he = 28
ec:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(w+he))))
	bT = os
	goto r
d3:
	hd = 20
	goto d4
ea:
	ot = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot))))
	bT = ou
	goto r
eb:
	he = 20
	goto ec
d6:
	ox = *(*int32)(unsafe.Add(a, uint32(w)+28))
	hg = ox
	goto d9
d7:
	hf = 20
	goto d8
dQ:
	oF = m.Env.PyObject_GetAttr(m, l0, hq)
	a = m.M
	aF = oF
	goto dR
dS:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[200])))
	hs = 1
	aG = Fn8444(m, aF, oH, hs, hs)
	a = m.M
	if aG == 0 {
		cX = 0
		a1 = 308
		a2 = cX
		a3 = cX
		a4 = d
		a5 = e
		a6 = c
		a7 = y
		a8 = cX
		a9 = aF
		ba = cX
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ht {
		goto a9
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hu
	if hu != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a9:
	oI = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[188])))
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(oJ)+76))
	if hw == 0 {
		goto ed
	}
	oK = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, l0, hv, aG)
	a = m.M
	hx = oK
ee:
	hy = 0
	if hy <= hx {
		goto ef
	}
	dT = 308
	dU = hy
	dV = aG
	goto I
ed:
	oL = m.Env.PyObject_SetAttr(m, l0, hv, aG)
	a = m.M
	hx = oL
	goto ee
ef:
	hz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hz {
		dc = y
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hA
	bU = 0
	if hA == bU {
		aO = bU
		aP = aG
		aQ = bU
		aR = y
		goto d
	}
	t = bU
	u = bU
	s = y
	goto b
dO:
	hC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hC {
		goto ba
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hD
	if hD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ba:
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hE {
		y = cY
		goto L
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hF
	if hF != 0 {
		y = cY
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	y = cY
	goto L
do:
	oP = m.Env.PyObject_GetAttr(m, l0, hG)
	a = m.M
	au = oP
	goto dp
dq:
	oQ = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[188])))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hK == 0 {
		goto eg
	}
	oS = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, l0, hJ)
	a = m.M
	aH = oS
eh:
	hL = 0
	hM = 312
	if aH != 0 {
		goto ei
	}
	cZ = hM
	c0 = 0
	c1 = au
	c2 = hL
	goto p
eg:
	oT = m.Env.PyObject_GetAttr(m, l0, hJ)
	a = m.M
	aH = oT
	goto eh
ei:
	z = Fn8449(m, au, aH)
	a = m.M
	if z != 0 {
		goto cE
	}
	cZ = hM
	c0 = aH
	c1 = au
	c2 = hL
	goto p
cF:
	oV = m.G5
	if z == oV {
		c3 = 0
		goto J
	}
	oW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oX = m.G17
	if oW != oX {
		goto ej
	}
	oY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if oY != 1 {
		goto ek
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dx = bV & 32
	hT = int32(uint32(bV)>>2) & 7
	if hT == 1 {
		goto el
	}
	if hT != 2 {
		goto em
	}
	if dx == 0 {
		goto en
	}
	if bV&64 != 0 {
		goto eo
	}
	hU = 28
ep:
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(z+hU))))
	bW = oZ
s:
	if bW == 60 {
		hY = 2
		goto eq
	}
ek:
	hY = 3
eq:
	c3 = base.B2i32(2 == hY)
	goto J
ej:
	hZ = 0
	o7 = m.Env.PyObject_RichCompare(m, z, hS, int32(2))
	a = m.M
	h0 = Fn8437(m, o7)
	a = m.M
	if hZ <= h0 {
		c3 = h0
		goto J
	}
	aT = z
	aU = 312
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = hZ
	goto e
em:
	if dx == 0 {
		goto er
	}
	if bV&64 != 0 {
		goto es
	}
	hW = 28
et:
	hX = z + hW
eu:
	o6 = *(*int32)(unsafe.Add(a, uint32(hX)))
	bW = o6
	goto s
en:
	o3 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(o3))))
	bW = o4
	goto s
el:
	if dx == 0 {
		goto ev
	}
	if bV&64 != 0 {
		goto ew
	}
	hV = 28
ex:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(z+hV))))
	bW = o0
	goto s
eo:
	hU = 20
	goto ep
ev:
	o1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(o1))))
	bW = o2
	goto s
ew:
	hV = 20
	goto ex
er:
	o5 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	hX = o5
	goto eu
es:
	hW = 20
	goto et
cG:
	pi = m.G31
	if c == pi {
		goto bb
	}
	pj = m.G30
	if c == pj {
		goto bb
	}
	pk = m.G5
	if c != pk {
		goto ey
	}
bb:
	pl = m.G31
	ia = base.B2i32(c == pl)
ez:
	if ia == 0 {
		goto eA
	}
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[191])))
	av = Fn8375(m, pn)
	a = m.M
	if av == 0 {
		goto ap
	}
	po = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[192])))
	pp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if ic == 0 {
		goto eB
	}
	pq = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, av, ib)
	a = m.M
	V = pq
eC:
	if V == 0 {
		iZ = av
		goto bc
	}
	id = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < id {
		goto bd
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ie
	if ie != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	ps = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[186])))
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if ih == 0 {
		goto eD
	}
	pu = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, l0, ig)
	a = m.M
	bh = pu
eE:
	if bh != 0 {
		goto eF
	}
	ei = 324
	ej = V
	goto C
cI:
	pa = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[186])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if h5 == 0 {
		goto eG
	}
	pc = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l0, h4)
	a = m.M
	R = pc
eH:
	if R != 0 {
		goto eI
	}
	h = b
	i = g
	j = 316
	k = r
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
eG:
	pd = m.Env.PyObject_GetAttr(m, l0, h4)
	a = m.M
	R = pd
	goto eH
eI:
	pe = m.G31
	if R == pe {
		goto be
	}
	pf = m.G30
	if R == pf {
		goto be
	}
	pg = m.G5
	if R != pg {
		goto eJ
	}
be:
	ph = m.G31
	i2 = base.B2i32(R == ph)
	goto an
eJ:
	h6 = 0
	h7 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if h6 <= h7 {
		i2 = h7
		goto an
	}
	cd = R
	ce = 316
	cf = r
	cg = d
	ch = e
	ci = c
	cj = f
	ck = 0
	cl = h6
	goto j
ey:
	h8 = 0
	h9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if h8 <= h9 {
		ia = h9
		goto ez
	}
	h = b
	i = g
	j = 323
	k = h8
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
bc:
	dD = iZ
	dE = 324
	dF = d
	dG = e
	dH = c
	dI = f
	goto P
eA:
	pz = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[194])))
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if iv == 0 {
		goto eK
	}
	pB = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l0, iu)
	a = m.M
	aw = pB
eL:
	if aw != 0 {
		goto eM
	}
	iw = 0
	h = b
	i = g
	j = 325
	k = iw
	l = d
	n = e
	o = c
	p = f
	q = iw
	goto a
eB:
	pr = m.Env.PyObject_GetAttr(m, av, ib)
	a = m.M
	V = pr
	goto eC
eD:
	pv = m.Env.PyObject_GetAttr(m, l0, ig)
	a = m.M
	bh = pv
	goto eE
eF:
	pw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	px = m.G43
	if pw == px {
		goto eN
	}
	dA = 0
	im = b + 12
	in = -2147483647
	bX = V
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	c4 = Fn8385(m, bX, im, in)
	a = m.M
	Fn8364(m, dA)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < io {
		goto bf
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ip
	if ip != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bf:
	iq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iq {
		goto bg
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ir
	if ir != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bg:
	if c4 == 0 {
		goto ap
	}
	dB = 0
	dC = Fn8420(m, c, dB, dB)
	a = m.M
	if dC != 0 {
		goto eP
	}
	B = b
	C = g
	D = 324
	E = dB
	F = c4
	G = d
	H = e
	I = c
	J = f
	K = 0
	goto c
eN:
	dy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ii {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ii + 1
eQ:
	ij = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ij {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ij + 1
eR:
	ik = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ik {
		goto bh
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = il
	if il != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bh:
	dA = dz
	im = b + 8
	in = 2
	bX = dy
	goto eO
eP:
	bY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bY == 0 {
		j4 = 324
		j5 = c4
		j6 = dC
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = c4
	bZ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bZ == 0 {
		iZ = bY
		goto bc
	}
	py = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(py))) = bY
	is = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < is {
		dc = bZ
		goto n
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = it
	b0 = 0
	if it == b0 {
		aO = b0
		aP = f
		aQ = b0
		aR = bZ
		goto d
	}
	t = b0
	u = b0
	s = bZ
	goto b
eK:
	pC = m.Env.PyObject_GetAttr(m, l0, iu)
	a = m.M
	aw = pC
	goto eL
eM:
	pD = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[188])))
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if iy == 0 {
		goto eS
	}
	pF = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, l0, ix)
	a = m.M
	aI = pF
eT:
	if aI != 0 {
		goto eU
	}
	ei = 325
	ej = aw
	goto C
eS:
	pG = m.Env.PyObject_GetAttr(m, l0, ix)
	a = m.M
	aI = pG
	goto eT
eU:
	aJ = Fn8449(m, aw, aI)
	a = m.M
	if aJ == 0 {
		iz = 0
		jn = aI
		jo = 325
		jp = iz
		jq = iz
		jr = aw
		goto am
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iA {
		goto bi
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iB
	if iB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bi:
	iC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iC {
		goto bj
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iD
	if iD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bj:
	pH = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[203])))
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if iF == 0 {
		goto eV
	}
	pJ = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	aK = pJ
eW:
	if aK != 0 {
		goto eX
	}
	iG = 0
	B = b
	C = g
	D = 325
	E = iG
	F = aJ
	G = d
	H = e
	I = c
	J = f
	K = iG
	goto c
eV:
	pK = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	aK = pK
	goto eW
eX:
	iH = 0
	iI = m.Env.PySequence_Contains(m, aK, aJ)
	a = m.M
	if !(iH <= iI) {
		d0 = aK
		d1 = 325
		d2 = aJ
		d3 = f
		d4 = iH
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iJ {
		goto bk
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iK
	if iK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bk:
	iL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iL {
		goto bl
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iM
	if iM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	if iI != 1 {
		goto E
	}
	pL = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[188])))
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if iO == 0 {
		goto eY
	}
	pN = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, l0, iN)
	a = m.M
	aL = pN
eZ:
	if aL != 0 {
		goto e0
	}
	iP = 0
	h = b
	i = g
	j = 326
	k = iP
	l = d
	n = e
	o = c
	p = f
	q = iP
	goto a
eY:
	pO = m.Env.PyObject_GetAttr(m, l0, iN)
	a = m.M
	aL = pO
	goto eZ
e0:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[200])))
	iQ = 1
	aM = Fn8444(m, aL, pQ, iQ, iQ)
	a = m.M
	if aM == 0 {
		dD = aL
		dE = 326
		dF = d
		dG = e
		dH = c
		dI = f
		goto P
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iR {
		goto bm
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iS
	if iS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bm:
	pR = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[188])))
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(pS)+76))
	if iU == 0 {
		goto e1
	}
	pT = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, l0, iT, aM)
	a = m.M
	iV = pT
e2:
	iW = 0
	if iW <= iV {
		goto e3
	}
	B = b
	C = g
	D = 326
	E = iW
	F = aM
	G = d
	H = e
	I = c
	J = f
	K = 0
	goto c
e1:
	pU = m.Env.PyObject_SetAttr(m, l0, iT, aM)
	a = m.M
	iV = pU
	goto e2
e3:
	iX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iX {
		goto E
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iY
	c5 = 0
	if iY != 0 {
		t = c5
		u = c5
		s = f
		goto b
	}
	aO = c5
	aP = aM
	aQ = c5
	aR = f
	goto d
b9:
	pX = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[192])))
	pY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(pY)+72))
	if i6 == 0 {
		goto e4
	}
	pZ = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, A, i5)
	a = m.M
	ab = pZ
e5:
	if ab != 0 {
		goto e6
	}
	c8 = 317
	c9 = r
	da = 0
	db = A
	goto o
e4:
	p0 = m.Env.PyObject_GetAttr(m, A, i5)
	a = m.M
	ab = p0
	goto e5
e6:
	i7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i7 {
		goto bn
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i8
	if i8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bn:
	p1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p2 = m.G43
	if p1 == p2 {
		goto e7
	}
	jd = b + 12
	b1 = ab
	dL = 0
	je = -2147483647
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	bi = Fn8385(m, b1, jd, je)
	a = m.M
	Fn8364(m, dL)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jf {
		goto bo
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jg
	if jg != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bo:
	if bi != 0 {
		goto e9
	}
	h = b
	i = g
	j = 317
	k = r
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
e7:
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < i9 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = i9 + 1
fa:
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ja {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ja + 1
fb:
	jb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jb {
		goto bp
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jc
	if jc != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bp:
	jd = b + 8
	b1 = dJ
	dL = dK
	je = 2
	goto e8
e9:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[204])))
	ax = m.Env.PyNumber_Add(m, bi, p4)
	a = m.M
	if ax == 0 {
		jU = bi
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jh {
		goto bq
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ji
	if ji != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	p5 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[186])))
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if jk == 0 {
		goto fc
	}
	p7 = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, l0, jj)
	a = m.M
	aN = p7
fd:
	if aN != 0 {
		goto fe
	}
	jl = 0
	ag = b
	ah = g
	ai = 318
	aj = r
	ak = jl
	al = d
	am = e
	an = c
	ao = f
	ap = jl
	aq = ax
	goto f
fc:
	p8 = m.Env.PyObject_GetAttr(m, l0, jj)
	a = m.M
	aN = p8
	goto fd
fe:
	jm = 318
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[205])))
	bj = m.Env.PyUnicode_Join(m, qa, aN)
	a = m.M
	if bj != 0 {
		goto b7
	}
	jn = aN
	jo = jm
	jp = r
	jq = 0
	jr = ax
	goto am
b8:
	jv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jv {
		goto br
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jw
	if jw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
br:
	jx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jx {
		goto bs
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jy
	if jy != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bs:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[206])))
	dM = m.Env.PyNumber_Add(m, bk, qc)
	a = m.M
	if dM == 0 {
		jV = bk
		jW = jm
		goto aj
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jz {
		goto bt
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jA
	if jA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bt:
	b2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b2 == 0 {
		B = b
		C = g
		D = 317
		E = r
		F = dM
		G = d
		H = e
		I = c
		J = f
		K = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = dM
	jB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jB {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jB + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = r
	b3 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b3 == 0 {
		jU = b2
		goto ak
	}
	qd = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(qd))) = b2
	jC = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(jC <= 1073741823) {
		t = r
		u = 0
		s = b3
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jD
	dN = 0
	if jD == dN {
		aO = r
		aP = f
		aQ = dN
		aR = b3
		goto d
	}
	t = r
	u = dN
	s = b3
	goto b
b6:
	qe = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[192])))
	qf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if jF == 0 {
		goto fg
	}
	qg = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, A, jE)
	a = m.M
	ac = qg
fh:
	if ac != 0 {
		goto fi
	}
	jG = 0
	ag = b
	ah = g
	ai = 320
	aj = r
	ak = jG
	al = d
	am = e
	an = c
	ao = f
	ap = jG
	aq = A
	goto f
fg:
	qh = m.Env.PyObject_GetAttr(m, A, jE)
	a = m.M
	ac = qh
	goto fh
fi:
	jH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jH {
		goto bu
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jI
	if jI != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bu:
	qi = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	qj = m.G43
	if qi == qj {
		goto fj
	}
	b4 = ac
	jN = b + 12
	dQ = 0
	jO = -2147483647
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dQ
	dR = Fn8385(m, b4, jN, jO)
	a = m.M
	Fn8364(m, dQ)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jP {
		goto bv
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jQ
	if jQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bv:
	if dR != 0 {
		goto fl
	}
	h = b
	i = g
	j = 320
	k = r
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
fj:
	dO = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < jJ {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = jJ + 1
fm:
	jK = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jK + 1
fn:
	jL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jL {
		goto bw
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jM
	if jM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bw:
	b4 = dO
	jN = b + 8
	dQ = dP
	jO = 2
	goto fk
fl:
	b5 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b5 == 0 {
		B = b
		C = g
		D = 320
		E = r
		F = dR
		G = d
		H = e
		I = c
		J = f
		K = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = dR
	jR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jR {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jR + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = r
	b6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b6 == 0 {
		c8 = 320
		c9 = r
		da = 0
		db = b5
		goto o
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(qk))) = b5
	jS = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(jS <= 1073741823) {
		t = r
		u = 0
		s = b6
		goto b
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jT
	dS = 0
	if jT == dS {
		aO = r
		aP = f
		aQ = dS
		aR = b6
		goto d
	}
	t = r
	u = dS
	s = b6
	goto b
bZ:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto fp
	}
	qn = m.G11
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	qp = m.Env.PyErr_GivenExceptionMatches(m, kc, qo)
	a = m.M
	if qp == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fp:
	kd = Fn8384(m, d8)
	a = m.M
	if kd == 0 {
		goto B
	}
	ad = kd
	goto ac
b0:
	qt = m.Env.PyObject_GetAttr(m, ad, ke)
	a = m.M
	W = qt
	goto b1
b2:
	qx = m.Env.PyObject_GetAttr(m, l0, ki)
	a = m.M
	bn = qx
	goto b3
b4:
	qy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qz = m.G43
	if qy == qz {
		goto fq
	}
	bo = 0
	b8 = W
	kp = b + 12
	kq = -2147483647
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	c6 = Fn8385(m, b8, kp, kq)
	a = m.M
	if bo == 0 {
		goto N
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kr {
		goto N
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ks
	if ks != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
N:
	kt = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kt {
		goto bx
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ku
	if ku != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bx:
	kv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kv {
		goto by
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kw
	if kw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
by:
	if c6 == 0 {
		goto B
	}
	c7 = 0
	kx = 289
	eb = Fn8420(m, c, c7, c7)
	a = m.M
	if eb != 0 {
		goto fs
	}
	c8 = kx
	c9 = c7
	da = 0
	db = c6
	goto o
fq:
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < kl {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = kl + 1
ft:
	km = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < km {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = km + 1
fu:
	kn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kn {
		goto bz
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ko
	if ko != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bz:
	bo = ea
	b8 = d9
	kp = b + 8
	kq = 2
	goto fr
fs:
	b9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b9 != 0 {
		goto bX
	}
	c8 = kx
	c9 = c7
	da = eb
	db = c6
	goto o
bV:
	kG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kG {
		goto bA
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kH
	if kH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bA:
	qD = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[188])))
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(qE)+72))
	if kJ == 0 {
		goto fv
	}
	qF = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, l0, kI)
	a = m.M
	ae = qF
fw:
	if ae == 0 {
		goto V
	}
	qH = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[194])))
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if kL == 0 {
		goto fx
	}
	qJ = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, l0, kK)
	a = m.M
	aS = qJ
fy:
	if aS == 0 {
		goto W
	}
	kM = m.Env.PyObject_Size(m, aS)
	a = m.M
	if kM != -1 {
		goto fz
	}
	ec = aS
	ed = 329
	ee = ae
	ef = 0
bB:
	k5 = ec
	k6 = ed
	k7 = t
	k8 = ee
	k9 = s
	la = u
	lb = ef
	goto aa
fv:
	qG = m.Env.PyObject_GetAttr(m, l0, kI)
	a = m.M
	ae = qG
	goto fw
fx:
	qK = m.Env.PyObject_GetAttr(m, l0, kK)
	a = m.M
	aS = qK
	goto fy
fz:
	kN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kN {
		goto bC
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kO
	if kO != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bC:
	bp = m.Env.PyLong_FromSsize_t(m, kM)
	a = m.M
	if bp == 0 {
		goto W
	}
	kP = 0
	kQ = Fn8448(m, ae, bp)
	a = m.M
	if !(kP <= kQ) {
		ec = bp
		ed = 329
		ee = ae
		ef = kP
		goto bB
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kR {
		goto bD
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kS
	if kS != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	kT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kT {
		goto bE
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kU
	if kU != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bE:
	if kQ == 0 {
		goto h
	}
	qL = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[194])))
	qM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(qM)+72))
	if kW == 0 {
		goto fA
	}
	qN = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, l0, kV)
	a = m.M
	S = qN
fB:
	if S == 0 {
		goto V
	}
	qP = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[188])))
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if kY == 0 {
		goto fC
	}
	qR = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, l0, kX)
	a = m.M
	af = qR
fD:
	kZ = 329
	k0 = 0
	if af != 0 {
		goto fE
	}
	cd = S
	ce = kZ
	cf = t
	cg = d
	ch = e
	ci = c
	cj = s
	ck = u
	cl = k0
	goto j
fA:
	qO = m.Env.PyObject_GetAttr(m, l0, kV)
	a = m.M
	S = qO
	goto fB
fC:
	qS = m.Env.PyObject_GetAttr(m, l0, kX)
	a = m.M
	af = qS
	goto fD
fE:
	k1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+52))
	k3 = *(*int32)(unsafe.Add(a, uint32(k1)+56))
	if k3 == 0 {
		goto bF
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	if k4 == 0 {
		goto bF
	}
	qT = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, S, af)
	a = m.M
	x = qT
bG:
	if x != 0 {
		goto bP
	}
	ec = S
	ed = kZ
	ee = af
	ef = k0
	goto bB
bF:
	if k2 == 0 {
		goto fF
	}
	qU = *(*int32)(unsafe.Add(a, uint32(k2)+12))
	if qU != 0 {
		qV = Fn8460(m, S, af)
		a = m.M
		x = qV
		goto bG
	}
fF:
	qW = Fn8461(m, S, af)
	a = m.M
	x = qW
	goto bG
bQ:
	qY = m.G5
	if x == qY {
		df = 0
		goto D
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q0 = m.G17
	if qZ != q0 {
		goto fG
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if q1 != 1 {
		goto fH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eg = cb & 32
	lh = int32(uint32(cb)>>2) & 7
	if lh == 1 {
		goto fI
	}
	if lh != 2 {
		goto fJ
	}
	if eg == 0 {
		goto fK
	}
	if cb&64 != 0 {
		goto fL
	}
	li = 28
fM:
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(x+li))))
	cc = q2
t:
	if cc == 44 {
		lm = 2
		goto fN
	}
fH:
	lm = 3
fN:
	df = base.B2i32(2 == lm)
	goto D
fG:
	ln = 0
	ra = m.Env.PyObject_RichCompare(m, x, lg, int32(2))
	a = m.M
	lo = Fn8437(m, ra)
	a = m.M
	if ln <= lo {
		df = lo
		goto D
	}
	bs = 329
	bt = t
	bu = ln
	bv = d
	bw = e
	bx = c
	by = s
	bz = u
	bA = x
	goto k
fJ:
	if eg == 0 {
		goto fO
	}
	if cb&64 != 0 {
		goto fP
	}
	lk = 28
fQ:
	ll = x + lk
fR:
	q9 = *(*int32)(unsafe.Add(a, uint32(ll)))
	cc = q9
	goto t
fK:
	q6 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(q6))))
	cc = q7
	goto t
fI:
	if eg == 0 {
		goto fS
	}
	if cb&64 != 0 {
		goto fT
	}
	lj = 28
fU:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(x+lj))))
	cc = q3
	goto t
fL:
	li = 20
	goto fM
fS:
	q4 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(q4))))
	cc = q5
	goto t
fT:
	lj = 20
	goto fU
fO:
	q8 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ll = q8
	goto fR
fP:
	lk = 20
	goto fQ
bR:
	re = m.Env.PyObject_GetAttr(m, l0, lr)
	a = m.M
	L = re
	goto bS
bT:
	lt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	rf = m.G36
	rg = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[200])))
	if lt != rf {
		goto fV
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if eh&1 == 0 {
		goto fW
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lu {
		ay = bq
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = lu + 1
	ay = bq
bH:
	lz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lz {
		goto bI
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lA
	if lA != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bI:
	rq = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[188])))
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(rr)+76))
	if lC == 0 {
		goto fX
	}
	rs = m.T0[lC].(func(*base.Module, int32, int32, int32) int32)(m, l0, lB, ay)
	a = m.M
	lD = rs
fY:
	if 0 <= lD {
		goto fZ
	}
	B = b
	C = g
	D = 330
	E = t
	F = ay
	G = d
	H = e
	I = c
	J = s
	K = u
	goto c
i:
	if br != 0 {
		ay = br
		goto bH
	}
	ag = b
	ah = g
	ai = 330
	aj = t
	ak = 0
	al = d
	am = e
	an = c
	ao = s
	ap = u
	aq = L
	goto f
f0:
	lx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if lv != 0 {
		goto f1
	}
	ly = lx
f2:
	rp = m.Env.PyLong_FromLong(m, ly+1)
	a = m.M
	br = rp
	goto i
fV:
	rm = m.G35
	if lt != rm {
		goto f3
	}
	rw = *(*float64)(unsafe.Add(a, uint32(L)+8))
	rn = m.Env.PyFloat_FromDouble(m, base.F64_add(rw, float64(1)))
	a = m.M
	br = rn
	goto i
fW:
	lv = eh & 2
	lw = int32(uint32(eh) >> 3)
	if lw == 1 {
		goto f0
	}
	if lw != 2 {
		goto f4
	}
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(L)+16)))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(L)+12)))
	md = ru<<30 | rv
	if lv != 0 {
		goto f5
	}
	me = md
f6:
	rh = m.Env.PyLong_FromLongLong(m, me+1)
	a = m.M
	br = rh
	goto i
f4:
	ri = m.G36
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+48))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.T0[rk].(func(*base.Module, int32, int32) int32)(m, L, bq)
	a = m.M
	br = rl
	goto i
f5:
	me = 0 - md
	goto f6
f3:
	ro = m.Env.PyNumber_InPlaceAdd(m, L, bq)
	a = m.M
	br = ro
	goto i
f1:
	ly = 0 - lx
	goto f2
fX:
	rt = m.Env.PyObject_SetAttr(m, l0, lB, ay)
	a = m.M
	lD = rt
	goto fY
fZ:
	lE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lE {
		goto h
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lF
	if lF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
}
