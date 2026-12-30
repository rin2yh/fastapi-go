//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p47"
	"unsafe"
)

func Fn375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		return d
	}
	return 0
}
func Fn2889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, ja, b, dl, bJ, dm, cn, dn, co, do, cp, dp, jb, jc, cq, dq int32
	var cr, dr, cs, ds, bK, jd, je, jf, jg, jh, dt, du, ct, cu, ji, cv int32
	var cw, aI, aJ, jj, jk, jl, jm, dv, aK, v, F, al, jn, dw, jo, dx int32
	var jp, jq, G, cx, jr, dy, js, dz, jt, ju, dA, jv, jw, jx, jy, dB int32
	var dC, cy, dD, dE, d, dF, dG, jz, jA, jB, jC, dH, dI, cz, dJ, a2 int32
	var af, dK, dL, jD, bL, dM, dN, c, dO, dP, dQ, dR, jE, cA, jF, a3 int32
	var dS, dT, jG, jH, jI, bM, cB, cC, ag, jJ, dU, jK, dV, jL, jM, am int32
	var cD, cE, jN, dW, jO, dX, jP, jQ, H, jR, dY, jS, dZ, jT, jU, aL int32
	var cF, d0, d1, jV, jW, bN, bO, d2, d3, d4, d5, aM, d6, a4, d7, e int32
	var d8, d9, ea, eb, ec, ed, ee, ef, cG, eg, jX, eh, jY, ei, jZ, j0 int32
	var I, j1, ej, j2, ek, j3, j4, an, el, em, en, j5, cH, j6, a5, eo int32
	var ep, j7, j8, j9, eq, aN, er, es, et, eu, ka, ev, kb, ew, kc, kd int32
	var J, ex, ke, ey, kf, ez, kg, kh, bP, eA, eB, eC, bQ, ki, cI, ao int32
	var kj, eD, cJ, eE, cK, eF, kk, aO, K, L, eG, kl, cL, km, a6, eH int32
	var eI, kn, ko, kp, eJ, N, kq, eK, kr, eL, ks, kt, w, eM, eN, eO int32
	var ku, eP, kv, eQ, kw, kx, o, ky, eR, kz, eS, kA, kB, O, kC, eT int32
	var kD, eU, kE, kF, x, eV, eW, kG, kH, bR, cM, eX, eY, eZ, e0, a7 int32
	var y, e1, e2, kI, ah, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, cN, bS, fg, fh, fi, fj, fk, fl, fm, cO, fn, fo, fp, fq int32
	var z, A, B, bT, fr, fs, P, C, Q, ft, bU, fu, fv, fw, bV, fx int32
	var fy, fz, fA, fB, fC, fD, fE, kJ, ap, ai, kK, fF, kL, kM, kN, kO int32
	var kP, cP, fG, fH, cQ, kQ, fI, cR, fJ, kR, kS, cS, fK, aq, fL, fM int32
	var kT, cT, kU, a8, fN, fO, kV, kW, kX, fP, R, kY, fQ, kZ, fR, k0 int32
	var k1, S, fS, fT, k2, k3, cU, cV, fU, fV, fW, fX, a9, aP, fY, fZ int32
	var ba, f0, f1, f2, f3, bb, f4, f5, f6, D, bc, bW, f7, f8, f9, T int32
	var ga, k4, gb, gc, gd, cW, ge, bd, gf, cX, gg, gh, be, bf, gi, gj int32
	var gk, bX, gl, gm, gn, gp, gq, gr, aQ, bY, bZ, k5, k6, b0, gs, gt int32
	var gu, gv, gw, gx, cY, aR, gy, b1, gz, gA, gB, gC, cZ, gD, gE, f int32
	var gF, k7, c0, k8, bg, gG, gH, gI, k9, la, lb, gJ, b2, lc, bh, c1 int32
	var gK, gL, gM, gN, gO, ld, le, gP, c2, gQ, gR, g, lf, gS, lg, gT int32
	var lh, li, U, b3, c3, lj, gU, lk, gV, ll, lm, p, gW, gX, ln, bi int32
	var lo, lp, c4, lq, lr, ls, V, lt, lu, lv, lw, lx, c5, gY, gZ, g0 int32
	var ly, bj, g1, g2, g3, g4, g5, lz, c6, lA, bk, g6, g7, lB, lC, lD int32
	var g8, c7, g9, lE, c8, lF, bl, ha, hb, lG, lH, lI, hc, W, lJ, hd int32
	var lK, he, lL, lM, r, hf, c9, hg, hh, lN, hi, lO, hj, lP, lQ, aj int32
	var hk, hl, lR, hm, lS, hn, lT, lU, X, lV, ho, lW, hp, lX, lY, b4 int32
	var hq, hr, lZ, l4, da, db, hs, ht, hu, hv, ar, aS, hw, hx, l5, bm int32
	var hy, l6, hz, hA, hB, hC, dc, hD, hE, dd, hF, hG, hH, hI, hJ, de int32
	var hK, hL, hM, as, l7, hN, l8, hO, l9, ma, q, hP, bn, hQ, hR, mb int32
	var hS, mc, hT, md, me, b5, mf, hU, mg, hV, mh, mi, Y, hW, mj, hX int32
	var mk, hY, ml, mm, at, hZ, h0, mn, mo, b6, df, h1, h2, h3, h4, aT int32
	var h5, h6, h7, mp, au, h8, mq, b7, h9, ia, dg, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, b8, dh, mr, ms, mt, ip, di, bo int32
	var bp, bq, br, bs, mu, mv, mw, mx, iq, ir, is, it, my, mz, mA, iu int32
	var bt, bu, bv, bw, bx, iv, iw, b9, ca, cb, cc, h, i, j, k, l int32
	var n, av, aw, ax, ay, az, aA, aB, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var ix, Z, s, aa, ab, ac, ad, t, ak, ae, u, cd, iy, iz, ce, iA int32
	var iB, cf, iC, iD, iE, iF, iG, iH, iI, iJ, iK, dj, by, bz, bA, bB int32
	var bC, bD, bE, bF, iL, iM, aC, aD, E, aE, aF, aG, aH, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, cg, iX, iY, ch, iZ, i0, ci, i1, i2 int32
	var bG, cj, mB, mC, mD, ck, i3, i4, cl, i5, i6, cm, i7, i8, i9, bH int32
	var bI int32
	var mE, mF int64
	_, _, _ = jf, k6, mD
	dk = 0
	ja = m.G0
	b = ja - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dl = m.G1
	mE = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mF
	if l3 == dk {
		goto ai
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto j
	}
	if bJ == 0 {
		goto ai
	}
	dm = l1 + l2<<2
	switch l2 {
	case 0:
		goto bu
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK + 13255
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK + 21106
	jd = m.G13
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, bK+104387, b)
	a = m.M
k:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cl == 0 {
		goto r
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < i5 {
		goto r
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = i6
	if i6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
r:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cm == 0 {
		goto s
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i7 {
		goto s
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i8
	if i8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
s:
	i9 = m.G1
	Fn2460(m, i9+13204, 2606, i9+2690)
	a = m.M
	bH = 0
	bI = b
l:
	m.G0 = bI + 128
	return bH
j:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ck == 0 {
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < i3 {
		goto k
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = i4
	if i4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj + 13255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj + 21106
	mB = m.G13
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_Format(m, mC, cj+104387, b+32)
	a = m.M
	goto j
bx:
	bG = aJ + 2
	goto f
by:
	bG = aJ + 3
	goto f
bz:
	bG = l2 + cu
	goto f
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	jn = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[2])))
	jo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if dx == al {
		goto bA
	}
	jp = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, F, dw)
	a = m.M
	G = jp
bB:
	if G != 0 {
		goto bC
	}
	cx = 0
	b9 = cx
	ca = cx
	cb = cx
	cc = 2610
t:
	h = b9
	i = ca
	j = cb
	k = 0
	l = 0
	n = cc
a:
	av = h
	aw = i
	ax = j
	ay = k
	az = l
	aA = n
	aB = 0
c:
	aU = av
	aV = 0
	aW = aw
	aX = ax
	aY = ay
	aZ = az
	a0 = aA
	a1 = aB
g:
	ix = 0
	Z = aU
	s = aV
	aa = aW
	ab = aX
	ac = aY
	ad = aZ
	t = ix
	ak = a0
	ae = a1
	u = ix
b:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cd == 0 {
		goto u
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iy {
		goto u
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iz
	if iz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
u:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ce == 0 {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iA {
		goto v
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iB
	if iB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf == 0 {
		goto w
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iC {
		goto w
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iD
	if iD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
w:
	if s == 0 {
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iE {
		goto x
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iF
	if iF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if t == 0 {
		goto y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iG {
		goto y
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iH
	if iH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iI {
		goto z
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iJ
	if iJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	iK = m.G1
	Fn2460(m, iK+13204, ak, iK+2690)
	a = m.M
	dj = 0
	if aa == dj {
		aC = Z
		aD = dj
		E = b
		aE = ab
		aF = ac
		aG = ad
		aH = ae
		goto A
	}
	by = Z
	bz = dj
	bA = b
	bB = aa
	bC = ab
	bD = ac
	bE = ad
	bF = ae
al:
	iL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iL {
		aC = by
		aD = bz
		E = bA
		aE = bC
		aF = bD
		aG = bE
		aH = bF
		goto A
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iM
	if iM != 0 {
		aC = by
		aD = bz
		E = bA
		aE = bC
		aF = bD
		aG = bE
		aH = bF
		goto A
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	aC = by
	aD = bz
	E = bA
	aE = bC
	aF = bD
	aG = bE
	aH = bF
A:
	if aC == 0 {
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iN {
		goto B
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iO
	if iO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	if aE == 0 {
		goto C
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iP {
		goto C
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iQ
	if iQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	if aF == 0 {
		goto D
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iR {
		goto D
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iS
	if iS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	if aG == 0 {
		goto E
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iT {
		goto E
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iU
	if iU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iV {
		goto F
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iW
	if iW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
F:
	cg = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if cg == 0 {
		goto G
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iX {
		goto G
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iY
	if iY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
G:
	ch = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if ch == 0 {
		goto H
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iZ {
		goto H
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = i0
	if i0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
H:
	ci = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if ci == 0 {
		bH = aD
		bI = E
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < i1 {
		bH = aD
		bI = E
		goto l
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = i2
	if i2 != 0 {
		bH = aD
		bI = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	bH = aD
	bI = E
	goto l
am:
	dt = 3
	du = l2 & dt
	if du == dt {
		cw = l2
		goto bD
	}
	ct = b + 64 + l2<<2
	cu = 0
bE:
	ji = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ji == 0 {
		goto bz
	}
	cv = cu + 1
	if du^cv != 3 {
		ct = ct + 4
		cu = cv
		goto bE
	}
	cw = l2 + cv
bD:
	if uint32(l2) < 3 {
		goto m
	}
	aI = b + 64 + cw<<2
	aJ = cw
bF:
	jj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if jj == 0 {
		bG = aJ
		goto f
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if jk != 0 {
		goto bG
	}
	bG = aJ + 1
	goto f
bu:
	jg = m.G1
	jh = Fn2662(m, l3, dm, b+80, b+64, l2, bJ, jg+13255)
	a = m.M
	if jh < 0 {
		goto j
	}
	goto am
ai:
	if l2 != 3 {
		goto bw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dq {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dq + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dr {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dr + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ds {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ds + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	goto m
aj:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dp {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dp + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	jb = m.G1
	jc = Fn2662(m, l3, dm, b+80, b+64, l2, bJ, jb+13255)
	a = m.M
	if jc < 0 {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto am
ak:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	do = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < do {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = do + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	goto aj
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dn {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dn + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	goto ak
bG:
	jl = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if jl == 0 {
		goto bx
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	if jm == 0 {
		goto by
	}
	dv = aJ + 4
	if dv != 3 {
		aI = aI + 16
		aJ = dv
		goto bF
	}
	goto m
bA:
	jq = m.Env.PyObject_GetAttr(m, F, dw)
	a = m.M
	G = jq
	goto bB
bC:
	jr = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[3])))
	js = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(js)+64))
	if dz == 0 {
		goto bN
	}
	jt = m.G1
	ju = m.Env.Py_EnterRecursiveCall(m, jt+8445)
	a = m.M
	if ju != 0 {
		goto an
	}
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, G, dy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dA != 0 {
		d = dA
		goto ao
	}
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv != 0 {
		goto an
	}
	jw = m.G1
	jx = m.G18
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	m.Env.PyErr_SetString(m, jy, jw+40250)
	a = m.M
an:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	dD = dB
bO:
	dE = 0
	bt = dE
	bu = G
	bv = dE
	bw = dD
	bx = 2610
ap:
	iv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iv {
		b9 = bt
		ca = bv
		cb = bw
		cc = bx
		goto t
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iw
	if iw != 0 {
		b9 = bt
		ca = bv
		cb = bw
		cc = bx
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	b9 = bt
	ca = bv
	cb = bw
	cc = bx
	goto t
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jz = m.G12
	if aK == jz {
		goto ar
	}
	jA = m.G11
	if aK == jA {
		goto ar
	}
	jB = m.G5
	if aK != jB {
		goto bP
	}
ar:
	jC = m.G12
	dJ = base.B2i32(aK == jC)
bQ:
	if dJ != 0 {
		goto bR
	}
	a2 = 0
	bo = a2
	bp = a2
	bq = a2
	br = a2
	bs = a2
bS:
	mu = m.G12
	if d == mu {
		goto as
	}
	mv = m.G11
	if d == mv {
		goto as
	}
	mw = m.G5
	if d != mw {
		goto bT
	}
as:
	mx = m.G12
	is = base.B2i32(d == mx)
bU:
	if is == 0 {
		goto at
	}
	it = 0
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[4])))
	mA = m.Env.PyObject_SetItem(m, F, mz, d)
	a = m.M
	if it <= mA {
		goto at
	}
	aU = bo
	aV = it
	aW = d
	aX = bp
	aY = bq
	aZ = br
	a0 = 2650
	a1 = bs
	goto g
bN:
	dC = 0
	cy = m.Env.PyObject_Call(m, G, dy, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cy
	if cy != 0 {
		d = cy
		goto ao
	}
	dD = dC
	goto bO
bP:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto bQ
	}
	cz = 0
	h = dH
	i = d
	j = cz
	k = cz
	l = cz
	n = 2611
	goto a
bR:
	af = m.Env.PySequence_List(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	dK = 0
	if af == dK {
		goto au
	}
	dL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if dL == 0 {
		goto bV
	}
	jD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(jD+dL<<2+-4)))
	dM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dM {
		c = bL
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dM + 1
	c = bL
av:
	dO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dO {
		goto aw
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dP
	if dP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aw:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	dR = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[5])))
	cA = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[6])))
	jF = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cA, jF)
	a = m.M
	if a3 == dQ {
		goto bW
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dS + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	ag = a3
bY:
	jJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[7])))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if dV == 0 {
		goto bZ
	}
	jL = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	am = jL
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	cD = 2613
	cE = 0
	if am == cE {
		goto ax
	}
	jN = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[8])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if dX == 0 {
		goto b1
	}
	jP = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	H = jP
b2:
	if H == 0 {
		goto ax
	}
	jR = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[9])))
	jS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if dZ == 0 {
		goto b3
	}
	jT = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, H, dY)
	a = m.M
	aL = jT
b4:
	if aL != 0 {
		goto b5
	}
	cF = 0
	aU = c
	aV = H
	aW = d
	aX = cE
	aY = cF
	aZ = cF
	a0 = cD
	a1 = cF
	goto g
au:
	di = 0
	h = di
	i = d
	j = dK
	k = di
	l = di
	n = 2612
	goto a
bV:
	dN = Fn2660(m, af, -1)
	a = m.M
	if dN == 0 {
		goto au
	}
	c = dN
	goto av
bW:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ay
	}
	jG = m.G17
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, dT, jH)
	a = m.M
	if jI != 0 {
		goto b6
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	h = c
	i = d
	j = bM
	k = bM
	l = bM
	n = 2613
	goto a
ay:
	cB = Fn2463(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	if cB != 0 {
		ag = cB
		goto bY
	}
	cC = 0
	h = c
	i = d
	j = cC
	k = cC
	l = cC
	n = 2613
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bZ:
	jM = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	am = jM
	goto b0
ax:
	ip = 0
	h = c
	i = d
	j = cE
	k = ip
	l = ip
	n = cD
	goto a
b1:
	jQ = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	H = jQ
	goto b2
b3:
	jU = m.Env.PyObject_GetAttr(m, H, dY)
	a = m.M
	aL = jU
	goto b4
b5:
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d0 {
		goto az
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d1
	if d1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	jV = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jW = m.G22
	if jV == jW {
		goto b7
	}
	aM = 0
	d6 = b + 84
	a4 = ag
	d7 = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	e = Fn2447(m, a4, d6, d7)
	a = m.M
	if aM == 0 {
		goto I
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d8 {
		goto I
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d9
	if d9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ea {
		goto aA
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eb
	if eb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ec {
		goto aB
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ed
	if ed != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aB:
	ee = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ee {
		goto aC
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ef
	if ef != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	if e != 0 {
		goto b9
	}
	eg = 0
	h = c
	i = d
	j = eg
	k = cG
	l = eg
	n = cD
	goto a
b7:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d2 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = d2 + 1
ca:
	d3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < d3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = d3 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aD:
	aM = bN
	d6 = b + 80
	a4 = bO
	d7 = 3
	goto b8
b9:
	jX = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[8])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if ei == 0 {
		goto cc
	}
	jZ = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, c, eh)
	a = m.M
	I = jZ
cd:
	if I == 0 {
		goto J
	}
	j1 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[10])))
	j2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(j2)+72))
	if ek == 0 {
		goto ce
	}
	j3 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, I, ej)
	a = m.M
	an = j3
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if an != 0 {
		goto cg
	}
	bt = c
	bu = I
	bv = d
	bw = e
	bx = 2615
	goto ap
cc:
	j0 = m.Env.PyObject_GetAttr(m, c, eh)
	a = m.M
	I = j0
	goto cd
J:
	h = c
	i = d
	j = e
	k = cG
	l = 0
	n = 2615
	goto a
ce:
	j4 = m.Env.PyObject_GetAttr(m, I, ej)
	a = m.M
	an = j4
	goto cf
cg:
	el = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < el {
		goto aE
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = em
	if em != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	en = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[5])))
	cH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[11])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cH, j6)
	a = m.M
	if a5 == 0 {
		goto ch
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eo {
		aN = a5
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eo + 1
	aN = a5
aF:
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		goto aG
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = es
	if es != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aH:
	if an == aN {
		goto ci
	}
	ka = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[8])))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if ew == 0 {
		goto cj
	}
	kc = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	J = kc
ck:
	if J != 0 {
		goto cl
	}
	ex = 0
	h = c
	i = d
	j = e
	k = ex
	l = ex
	n = 2616
	goto a
ch:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto cm
	}
	j7 = m.G17
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ep, j8)
	a = m.M
	if j9 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eq = Fn2463(m, cH)
	a = m.M
	if eq == 0 {
		goto J
	}
	aN = eq
	goto aF
h:
	gF = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[5])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[11])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, k7, c0, k8)
	a = m.M
	if bg == 0 {
		goto cn
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if gG < 1073741824 {
		goto co
	}
	if f == bg {
		goto K
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	gO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gO {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gO + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	gP = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, le, b+80, int32(-2147483646), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	gQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gQ {
		goto aJ
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gR
	if gR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if c2 != 0 {
		g = c2
		goto L
	}
	av = c
	aw = d
	ax = e
	ay = f
	az = 0
	aA = 2631
	aB = gP
	goto c
ci:
	eC = b + 84
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	cI = ki
cq:
	ao = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ao == 0 {
		goto cr
	}
	kj = m.G5
	if ao != kj {
		goto cs
	}
cr:
	eD = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if eD != 0 {
		cI = eD
		goto cq
	}
	cJ = 0
	aO = cJ
	K = cJ
	L = cJ
ct:
	eG = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[5])))
	cL = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[13])))
	km = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cL, km)
	a = m.M
	if a6 == 0 {
		goto cu
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eH {
		N = a6
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eH + 1
	N = a6
aK:
	kq = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[14])))
	kr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if eL == 0 {
		goto cv
	}
	ks = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, N, eK)
	a = m.M
	w = ks
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	eM = 2622
	if w != 0 {
		goto cx
	}
	z = N
	A = eM
	B = 0
d:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bT == 0 {
		P = z
		C = A
		Q = B
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fr {
		P = z
		C = A
		Q = B
		goto i
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fs
	if fs != 0 {
		P = z
		C = A
		Q = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	P = z
	C = A
	Q = B
i:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ft
	bU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bU == ft {
		goto M
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
M:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fw
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV == fw {
		goto N
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fx {
		goto N
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fy
	if fy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
N:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fz
	if Q == fz {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if P == 0 {
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto P
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fD
	if fD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	fE = *(*int32)(unsafe.Add(a, uint32(bQ)+88))
	kJ = m.G14
	if fE == 0 {
		aR = C
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if ap == ai {
		goto Q
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(kK)+84))
	if fF&67108864 == 0 {
		goto cy
	}
	kL = Fn2769(m, ap, ai)
	a = m.M
	cS = kL
aL:
	if cS == 0 {
		aR = C
		goto n
	}
Q:
	fK = m.G1
	Fn2460(m, fK+13204, C, fK+2690)
	a = m.M
	Fn2770(m, bQ, b+120, b+116, b+124)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fL {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fL + 1
cz:
	fM = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[5])))
	cT = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[15])))
	kU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cT, kU)
	a = m.M
	if a8 == 0 {
		goto cA
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fN {
		R = a8
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fN + 1
	R = a8
aM:
	kY = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[16])))
	kZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fR == 0 {
		goto cB
	}
	k0 = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, R, fQ)
	a = m.M
	S = k0
cC:
	if S == 0 {
		D = R
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fS {
		goto aN
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fT
	if fT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aN:
	k2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k3 = m.G22
	if k2 == k3 {
		goto cD
	}
	a9 = S
	aP = 0
	fY = -2147483647
	fZ = eC
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	ba = Fn2447(m, a9, fZ, fY)
	a = m.M
	if aP == 0 {
		goto R
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f0 {
		goto R
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f1
	if f1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f2 {
		goto aO
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f3
	if f3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aO:
	bb = 0
	if ba == bb {
		D = bb
		goto e
	}
	f4 = 0
	Fn2495(m, ba, f4, f4, aq)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f5 {
		D = bb
		goto e
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6
	if f6 != 0 {
		D = bb
		goto e
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	D = bb
e:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	if D == bW {
		goto S
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f7 {
		goto S
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f8
	if f8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	f9 = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	T = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	if T == ga {
		goto cF
	}
	k4 = m.G5
	if T != k4 {
		goto cG
	}
cF:
	gb = 0
	if T == gb {
		goto T
	}
	gc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gc {
		goto T
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gd
	if gd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	gg = 0
	gh = gb
	be = gg
	bf = gg
cH:
	Fn2770(m, bc, b+112, b+108, b+104)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto aP
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gj
	if gj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aP:
	gk = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gh
	if bX == 0 {
		goto U
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gl {
		goto U
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gm
	if gm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
U:
	if bf == 0 {
		goto V
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gn {
		goto V
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gp
	if gp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
V:
	if be == 0 {
		goto W
	}
	gq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gq {
		goto W
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gr
	if gr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bZ == 0 {
		goto aQ
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if k5 == aQ {
		goto aQ
	}
	k6 = m.Env.PyException_SetTraceback(m, bZ, aQ)
	a = m.M
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	*(*int32)(unsafe.Add(a, uint32(bc)+88)) = bZ
	if b0 == 0 {
		goto X
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gs {
		goto X
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gt
	if gt != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
X:
	if bY == 0 {
		goto Y
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gu {
		goto Y
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gv
	if gv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Y:
	if aQ == 0 {
		goto Z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gw {
		goto Z
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gx
	if gx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Z:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	aR = 2626
n:
	gy = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aO
	if b1 == 0 {
		goto aa
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gz {
		goto aa
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gA
	if gA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aa:
	if K == 0 {
		goto ab
	}
	gB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gB {
		goto ab
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gC
	if gC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	cZ = 0
	if L == cZ {
		goto ac
	}
	gD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gD {
		goto ac
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gE
	if gE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = c
	i = d
	j = e
	k = cZ
	l = 0
	n = aR
	goto a
cj:
	kd = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	J = kd
	goto ck
cl:
	ke = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[10])))
	kf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if ez == 0 {
		goto cI
	}
	kg = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, J, ey)
	a = m.M
	bP = kg
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	if bP != 0 {
		goto cK
	}
	bt = c
	bu = J
	bv = d
	bw = e
	bx = 2616
	goto ap
cI:
	kh = m.Env.PyObject_GetAttr(m, J, ey)
	a = m.M
	bP = kh
	goto cJ
cK:
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eA {
		goto aR
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eB
	if eB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f = bP
	goto h
cs:
	eE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eE {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eE + 1
cL:
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < eF {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = eF + 1
cM:
	kk = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	aO = ao
	K = cK
	L = kk
	goto ct
aS:
	fq = 0
	z = fq
	A = fp
	B = fq
	goto d
aT:
	fp = 2622
	goto aS
cu:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto cN
	}
	kn = m.G17
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, eI, ko)
	a = m.M
	if kp == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	eJ = Fn2463(m, cL)
	a = m.M
	if eJ == 0 {
		goto aT
	}
	N = eJ
	goto aK
cv:
	kt = m.Env.PyObject_GetAttr(m, N, eK)
	a = m.M
	w = kt
	goto cw
cx:
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto aU
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aU:
	ku = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[7])))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if eQ == 0 {
		goto cO
	}
	kw = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, c, eP)
	a = m.M
	o = kw
cP:
	if o != 0 {
		goto cQ
	}
	fp = 2623
	goto aS
cO:
	kx = m.Env.PyObject_GetAttr(m, c, eP)
	a = m.M
	o = kx
	goto cP
cQ:
	ky = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[17])))
	kz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if eS == 0 {
		goto cR
	}
	kA = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, v, eR)
	a = m.M
	O = kA
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	if O != 0 {
		goto cT
	}
	P = o
	C = 2623
	Q = 0
	goto i
cR:
	kB = m.Env.PyObject_GetAttr(m, v, eR)
	a = m.M
	O = kB
	goto cS
cT:
	kC = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[18])))
	kD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if eU == 0 {
		goto cU
	}
	kE = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, O, eT)
	a = m.M
	x = kE
cV:
	if x != 0 {
		goto cW
	}
	z = o
	A = 2623
	B = 0
	goto d
cU:
	kF = m.Env.PyObject_GetAttr(m, O, eT)
	a = m.M
	x = kF
	goto cV
cW:
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto aV
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aV:
	kG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kH = m.G22
	if kG == kH {
		goto cX
	}
	a7 = w
	y = 0
	e1 = eC
	e2 = -2147483647
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	kI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	if ah == 0 {
		goto cZ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e3 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = e3 + 1
c0:
	e4 = m.Env.PyObject_Vectorcall(m, a7, e1, e2, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e4
	if y == 0 {
		goto ad
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e5 {
		goto ad
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e6
	if e6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		goto aW
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aW:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e9 {
		goto aX
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fa
	if fa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aX:
	fb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fb {
		goto aY
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fc
	if fc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aY:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fe {
		goto aZ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ff
	if ff != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aZ:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	if e4 == cN {
		z = cN
		A = eM
		B = fd
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	if K == fg {
		goto ae
	}
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fh {
		goto ae
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fi
	if fi != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	if aO == 0 {
		goto af
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fj {
		goto af
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fk
	if fk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
af:
	if L == 0 {
		f = bS
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fl {
		f = bS
		goto h
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fm
	if fm != 0 {
		f = bS
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = bS
	goto h
cX:
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eX {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eX + 1
c1:
	eY = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eY + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto a0
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a0:
	a7 = bR
	y = cM
	e1 = b + 80
	e2 = 2
	goto cY
cZ:
	if y == 0 {
		P = o
		C = 2622
		Q = x
		goto i
	}
	cO = 2622
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		z = o
		A = cO
		B = x
		goto d
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		z = o
		A = cO
		B = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	z = o
	A = cO
	B = x
	goto d
cy:
	kM = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+84))
	if -1 < kN {
		goto o
	}
	if -1 < fF {
		goto o
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if kO&1073741824 == 0 {
		goto o
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if kP&64 == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)+172))
	if cP == 0 {
		goto c3
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if fG < 1 {
		aR = C
		goto n
	}
	fH = fG
	cQ = cP + 16
c4:
	kQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kQ == ai {
		goto Q
	}
	fI = fH + -1
	if fI == 0 {
		aR = C
		goto n
	}
	fH = fI
	cQ = cQ + 4
	goto c4
o:
	kS = m.Env.PyErr_GivenExceptionMatches(m, ap, ai)
	a = m.M
	cS = kS
	goto aL
c3:
	cR = ap
c5:
	if cR == 0 {
		goto c6
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if fJ != ai {
		cR = fJ
		goto c5
	}
	goto Q
c6:
	kR = m.G19
	cS = base.B2i32(ai == kR)
	goto aL
cA:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto a1
	}
	kV = m.G17
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, fO, kW)
	a = m.M
	if kX != 0 {
		goto c7
	}
	D = 0
	goto e
a1:
	fP = Fn2463(m, cT)
	a = m.M
	if fP != 0 {
		R = fP
		goto aM
	}
	D = 0
	goto e
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cB:
	k1 = m.Env.PyObject_GetAttr(m, R, fQ)
	a = m.M
	S = k1
	goto cC
cD:
	cU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fU {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fU + 1
c8:
	fV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fV {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fV + 1
c9:
	fW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fW {
		goto a2
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fX
	if fX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a2:
	a9 = cU
	aP = cV
	fY = 2
	fZ = b + 80
	goto cE
cG:
	cW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ge {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ge + 1
da:
	bd = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bd != 0 {
		goto db
	}
	cX = 0
a3:
	gh = T
	be = cX
	bf = cW
	goto cH
db:
	gf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gf {
		cX = bd
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gf + 1
	cX = bd
	goto a3
ac:
	h = c
	i = d
	j = e
	k = cZ
	l = 0
	n = aR
	goto a
L:
	lf = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[8])))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if gT == 0 {
		goto dc
	}
	lh = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, c, gS)
	a = m.M
	U = lh
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	b3 = 2633
	c3 = 0
	if U == c3 {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = b3
		aB = c3
		goto c
	}
	lj = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[9])))
	lk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if gV == 0 {
		goto de
	}
	ll = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, U, gU)
	a = m.M
	p = ll
df:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	if p == 0 {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = b3
		aB = c3
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gW {
		goto a4
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gX
	if gX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ln = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[20])))
	lo = m.G5
	if bi != lo {
		goto dg
	}
	lp = m.G5
	if p != lp {
		goto p
	}
	bj = 1
q:
	g1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a5:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g3
	if bj == g3 {
		goto dh
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g4
	g5 = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[5])))
	c6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[21])))
	lA = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, lz, c6, lA)
	a = m.M
	if bk == g4 {
		goto di
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g6 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = g6 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	as = bk
dk:
	l7 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[22])))
	l8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if hO == 0 {
		goto dl
	}
	l9 = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, as, hN)
	a = m.M
	q = l9
dm:
	hP = 2634
	bn = 0
	if q == bn {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = hP
		aB = bn
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hQ {
		goto a6
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hR
	if hR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a6:
	mb = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[7])))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(mc)+72))
	if hT == 0 {
		goto dn
	}
	md = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, c, hS)
	a = m.M
	b5 = md
do:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	if b5 != 0 {
		goto dp
	}
	aU = c
	aV = q
	aW = d
	aX = e
	aY = f
	aZ = g
	a0 = 2635
	a1 = bn
	goto g
K:
	gL = m.G5
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < gM {
		g = gL
		goto L
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM + 1
	g = gN
	goto L
a7:
	if 1073741823 < c1 {
		goto a8
	}
	gK = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK
	if gK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	if f != bh {
		goto aI
	}
	goto K
cn:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto a9
	}
	k9 = m.G17
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gI, la)
	a = m.M
	if lb != 0 {
		goto dq
	}
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gJ
	h = c
	i = d
	j = e
	k = f
	l = gJ
	n = 2628
	goto a
co:
	gH = gG + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gH
	bh = bg
	c1 = gH
	goto a7
a9:
	b2 = Fn2463(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	if b2 != 0 {
		goto dr
	}
	h = c
	i = d
	j = e
	k = f
	l = 0
	n = 2628
	goto a
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dr:
	lc = *(*int32)(unsafe.Add(a, uint32(b2)))
	bh = b2
	c1 = lc
	goto a7
a8:
	if f != bh {
		goto aI
	}
	goto K
dc:
	li = m.Env.PyObject_GetAttr(m, c, gS)
	a = m.M
	U = li
	goto dd
de:
	lm = m.Env.PyObject_GetAttr(m, U, gU)
	a = m.M
	p = lm
	goto df
ds:
	ly = m.Env.PyUnicode_Equal(m, p, bi)
	a = m.M
	bj = base.B2i32(ly != 0)
	goto q
p:
	V = m.Env.PyObject_RichCompare(m, p, bi, int32(2))
	a = m.M
	if V == 0 {
		h = c
		i = d
		j = e
		k = f
		l = g
		n = b3
		goto a
	}
	lt = m.G12
	if V == lt {
		goto ba
	}
	lu = m.G11
	if V == lu {
		goto ba
	}
	lv = m.G5
	if V != lv {
		goto dt
	}
ba:
	lw = m.G12
	c5 = base.B2i32(V == lw)
du:
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto bb
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	g0 = 0
	if c5 < g0 {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = b3
		aB = g0
		goto c
	}
	bj = c5
	goto q
dg:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lq = m.G23
	if c4 == lq {
		goto p
	}
	lr = m.G24
	if c4 != lr {
		goto dv
	}
	if p != bi {
		goto p
	}
	bj = 1
	goto q
dv:
	ls = m.G25
	if c4 != ls {
		goto p
	}
	if p != bi {
		goto ds
	}
	bj = 1
	goto q
dt:
	lx = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	c5 = lx
	goto du
bc:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dh
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[23])))
	mt = m.Env.PyObject_SetItem(m, F, ms, b8)
	a = m.M
	if dh <= mt {
		bo = c
		bp = e
		bq = f
		br = g
		bs = b8
		goto bS
	}
	aU = c
	aV = dh
	aW = d
	aX = e
	aY = f
	aZ = g
	a0 = 2648
	a1 = b8
	goto g
dh:
	g9 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[5])))
	c8 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[21])))
	lF = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c8, lF)
	a = m.M
	if bl == 0 {
		goto dw
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ha {
		W = bl
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ha + 1
	W = bl
bd:
	lJ = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[24])))
	lK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	he = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if he == 0 {
		goto dx
	}
	lL = m.T0[he].(func(*base.Module, int32, int32) int32)(m, W, hd)
	a = m.M
	r = lL
dy:
	hf = 2642
	if r != 0 {
		goto dz
	}
	c9 = 0
	Z = c
	s = c9
	aa = d
	ab = e
	ac = f
	ad = g
	t = c9
	ak = hf
	ae = c9
	u = W
	goto b
di:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto be
	}
	lB = m.G17
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_GivenExceptionMatches(m, g7, lC)
	a = m.M
	if lD != 0 {
		goto dA
	}
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g8
	av = c
	aw = d
	ax = e
	ay = f
	az = g
	aA = 2634
	aB = g8
	goto c
be:
	c7 = Fn2463(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	if c7 != 0 {
		as = c7
		goto dk
	}
	h = c
	i = d
	j = e
	k = f
	l = g
	n = 2634
	goto a
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
bf:
	h = c
	i = d
	j = e
	k = f
	l = g
	n = 2642
	goto a
dw:
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb == 0 {
		goto dB
	}
	lG = m.G17
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, hb, lH)
	a = m.M
	if lI == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	hc = Fn2463(m, c8)
	a = m.M
	if hc == 0 {
		goto bf
	}
	W = hc
	goto bd
dx:
	lM = m.Env.PyObject_GetAttr(m, W, hd)
	a = m.M
	r = lM
	goto dy
dz:
	hg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hg {
		goto bg
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hh
	if hh != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	lN = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[7])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if hj == 0 {
		goto dC
	}
	lP = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	aj = lP
dD:
	hk = 0
	if aj != 0 {
		goto dE
	}
	hl = 0
	Z = c
	s = hl
	aa = d
	ab = e
	ac = f
	ad = g
	t = r
	ak = 2643
	ae = hk
	u = hl
	goto b
dC:
	lQ = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	aj = lQ
	goto dD
dE:
	lR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[8])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if hn == 0 {
		goto dF
	}
	lT = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, c, hm)
	a = m.M
	X = lT
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if X == 0 {
		goto bh
	}
	lV = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[25])))
	lW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if hp == 0 {
		goto dH
	}
	lX = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, X, ho)
	a = m.M
	b4 = lX
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	if b4 == 0 {
		goto bh
	}
	hq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hq {
		goto bi
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hr
	if hr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bi:
	lZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l4 = m.G22
	if lZ == l4 {
		goto dJ
	}
	ar = 0
	aS = r
	hw = b + 80 | 4
	hx = -2147483647
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	l5 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	if bm == 0 {
		hK = ar
		hL = aS
		hM = aj
		goto dL
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hy {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = hy + 1
dM:
	l6 = m.Env.PyObject_Vectorcall(m, aS, hw, hx, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l6
	if ar == 0 {
		goto ag
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hz {
		goto ag
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hA
	if hA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto bj
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bj:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hD = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hD {
		goto bk
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hE
	if hE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hF = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hF {
		goto bl
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = hG
	if hG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hH {
		goto bm
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hI
	if hI != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hJ != 0 {
		b8 = hJ
		goto bc
	}
	de = 0
	hK = de
	hL = de
	hM = de
dL:
	Z = c
	s = hK
	aa = d
	ab = e
	ac = f
	ad = g
	t = hL
	ak = hf
	ae = 0
	u = hM
	goto b
dF:
	lU = m.Env.PyObject_GetAttr(m, c, hm)
	a = m.M
	X = lU
	goto dG
bh:
	Z = c
	s = 0
	aa = d
	ab = e
	ac = f
	ad = g
	t = r
	ak = 2646
	ae = hk
	u = aj
	goto b
dH:
	lY = m.Env.PyObject_GetAttr(m, X, ho)
	a = m.M
	b4 = lY
	goto dI
dJ:
	da = *(*int32)(unsafe.Add(a, uint32(r)+8))
	db = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hs {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hs + 1
dN:
	ht = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ht {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = ht + 1
dO:
	hu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hu {
		goto bn
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hv
	if hv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bn:
	ar = db
	aS = da
	hw = b + 80
	hx = 2
	goto dK
dl:
	ma = m.Env.PyObject_GetAttr(m, as, hN)
	a = m.M
	q = ma
	goto dm
dn:
	me = m.Env.PyObject_GetAttr(m, c, hS)
	a = m.M
	b5 = me
	goto do
dp:
	mf = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[8])))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if hV == 0 {
		goto dP
	}
	mh = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	Y = mh
dQ:
	if Y != 0 {
		goto dR
	}
	hW = 0
	Z = c
	s = q
	aa = d
	ab = e
	ac = f
	ad = g
	t = hW
	ak = 2638
	ae = bn
	u = hW
	goto b
dP:
	mi = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	Y = mi
	goto dQ
dR:
	mj = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[25])))
	mk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if hY == 0 {
		goto dS
	}
	ml = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, Y, hX)
	a = m.M
	at = ml
dT:
	if at != 0 {
		goto dU
	}
	Z = c
	s = q
	aa = d
	ab = e
	ac = f
	ad = g
	t = 0
	ak = 2638
	ae = bn
	u = Y
	goto b
dS:
	mm = m.Env.PyObject_GetAttr(m, Y, hX)
	a = m.M
	at = mm
	goto dT
dU:
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto bo
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bo:
	mn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mo = m.G22
	if mn == mo {
		goto dV
	}
	aT = q
	h5 = 0
	h6 = b + 80 | 4
	h7 = -2147483647
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h5
	mp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[26])))
	if au == 0 {
		im = aT
		in = at
		goto dX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h8 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = h8 + 1
dY:
	mq = m.Env.PyObject_Vectorcall(m, aT, h6, h7, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mq
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b7 == 0 {
		goto ah
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < h9 {
		goto ah
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ia
	if ia != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ib = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ib {
		goto bp
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ic
	if ic != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < id {
		goto bq
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ie
	if ie != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	ig = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ig {
		goto br
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ih
	if ih != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
br:
	ii = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ii {
		goto bs
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ij
	if ij != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ik != 0 {
		b8 = ik
		goto bc
	}
	il = 0
	im = il
	in = il
dX:
	io = 0
	Z = c
	s = im
	aa = d
	ab = e
	ac = f
	ad = g
	t = in
	ak = hP
	ae = io
	u = io
	goto b
dV:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	df = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h1 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = h1 + 1
dZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < h2 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = h2 + 1
d0:
	h3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h3 {
		goto bt
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h4
	if h4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bt:
	aT = df
	h5 = b6
	h6 = b + 80
	h7 = 2
	goto dW
bT:
	iq = 0
	ir = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if iq <= ir {
		is = ir
		goto bU
	}
	aU = bo
	aV = iq
	aW = d
	aX = bp
	aY = bq
	aZ = br
	a0 = 2649
	a1 = bs
	goto g
at:
	iu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iu {
		by = bo
		bz = F
		bA = b
		bB = d
		bC = bp
		bD = bq
		bE = br
		bF = bs
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = iu + 1
	by = bo
	bz = F
	bA = b
	bB = d
	bC = bp
	bD = bq
	bE = br
	bF = bs
	goto al
}
func Fn3621(m *base.Module, l0 int32) int32 {
	a := m.M
	var hM, c, hN, cJ, hO, hP, hQ, cK, cL, bP, b4, cM, cN, cO, cP, cQ int32
	var cR, b5, hR, hS, hT, hU, b6, cS, b7, cT, hV, cU, b8, hW, cV, hX int32
	var cW, cX, cY, cZ, c0, c1, c2, b9, u, a8, c3, c4, ca, hY, hZ, ax int32
	var bQ, ap, h0, h1, c5, c6, h2, c7, c8, cb, a9, h3, h4, cc, bR, cd int32
	var ce, bS, bT, cf, cg, bU, ch, h5, c9, da, bV, h6, bW, db, dc, h7 int32
	var dd, de, ci, bX, df, h8, dg, dh, cj, ck, di, dj, dk, dl, dm, cl int32
	var cm, h9, ia, ib, dn, ba, ic, do, id, dp, dq, ie, dr, ig, ih, ds int32
	var bb, dt, du, dv, dw, ii, ij, dx, ik, il, cn, im, dy, in, io, ip int32
	var co, iq, ir, is, it, cp, iu, iv, dz, iw, ix, iy, dA, iz, dB, dC int32
	var iA, iB, iC, iD, iE, iF, iG, aj, iH, iI, bY, ay, dD, dE, iJ, iK int32
	var iL, dF, dG, dH, cq, cr, iM, q, bZ, dI, dJ, dK, ak, dL, az, dM int32
	var iN, iO, iP, dN, dO, aA, dP, iQ, iR, iS, dQ, dR, aB, dS, iT, iU int32
	var iV, dT, dU, aC, dV, iW, iX, iY, dW, dX, dY, dZ, aD, iZ, i0, i1 int32
	var i2, i3, cs, i4, n, bc, d0, d1, d2, d3, J, d4, aE, d5, i5, i6 int32
	var i7, d6, d7, aF, d8, i8, i9, ja, d9, ea, aG, eb, jb, jc, jd, ec int32
	var ed, aH, ee, je, jf, jg, ef, eg, aI, eh, jh, ji, jj, ei, ej, ek int32
	var el, bd, jk, jl, aJ, em, jm, jn, jo, en, eo, ep, eq, jp, ct, jq int32
	var aq, er, jr, es, aK, et, js, jt, ju, eu, ev, ew, ex, ey, jv, cu int32
	var jw, ar, ez, jx, eA, aL, eB, jy, jz, jA, eC, eD, eE, eF, cv, jB int32
	var jC, eG, jD, as, eH, jE, eI, aM, eJ, jF, jG, jH, eK, eL, eM, eN int32
	var jI, jJ, K, jK, jL, jM, jN, eO, eP, eQ, eR, eS, eT, jO, jP, L int32
	var aN, be, jQ, jR, at, jS, jT, aO, aP, eU, eV, eW, eX, jU, aQ, eY int32
	var eZ, aR, e0, e1, e2, e3, cw, e4, jV, jW, jX, e5, e6, jY, jZ, r int32
	var j0, j1, al, j2, j3, aS, j4, aT, e7, e8, T, e9, fa, fb, fc, bf int32
	var b0, j5, j6, aU, j7, aV, fd, fe, j8, aW, ff, fg, N, fh, fi, fj int32
	var fk, j9, ka, au, kb, kc, aX, kd, aY, fl, fm, fn, fo, ke, aZ, fp int32
	var fq, a0, fr, fs, ft, fu, a1, fv, fw, fx, fy, fz, fA, kf, kg, kh int32
	var fB, fC, fD, ki, o, fE, b1, p, fF, fG, fH, fI, t, fJ, cx, fK int32
	var kj, kk, s, fL, kl, km, fM, fN, U, fO, fP, kn, ko, kp, bg, kq int32
	var kr, ks, kt, V, ku, bh, kv, kw, kx, fQ, ky, kz, fR, fS, fT, kA int32
	var kB, av, kC, fU, kD, kE, kF, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var cy, kG, f4, kH, b, kI, kJ, f5, f6, f7, kK, kL, f8, cz, cA, W int32
	var f9, kM, kN, kO, bi, kP, kQ, kR, kS, X, kT, bj, kU, kV, kW, ga int32
	var kX, kY, gb, gc, gd, ge, Y, gf, gg, kZ, k0, k1, bk, k2, k3, k4 int32
	var k5, Z, k6, bl, k7, k8, k9, gh, la, lb, gi, gj, gk, b2, F, gl int32
	var lc, ld, le, gm, lf, lg, lh, bm, li, lj, lk, ll, aa, lm, bn, ln int32
	var lo, lp, gn, lq, lr, gp, gq, gr, gs, G, gt, cB, gu, ls, lt, lu int32
	var gv, lv, lw, lx, bo, ly, lz, lA, lB, ab, lC, bp, lD, lE, lF, gw int32
	var lG, lH, gx, gy, gz, bq, v, gA, lI, lJ, lK, gB, lL, lM, lN, gC int32
	var lO, lP, lQ, br, lR, lS, lT, lU, ac, lV, bs, lW, lX, lY, gD, lZ int32
	var l1, gE, gF, gG, gH, ad, gI, gJ, l2, l3, l4, bt, l5, l6, l7, l8 int32
	var ae, l9, bu, ma, mb, mc, gK, md, me, gL, gM, gN, cC, af, gO, mf int32
	var mg, mh, bv, mi, mj, mk, ml, ag, mm, bw, mn, mo, mp, gP, mq, mr int32
	var gQ, gR, gS, gT, ah, gU, gV, ms, mt, mu, bx, mv, mw, mx, my, ai int32
	var mz, by, mA, mB, mC, gW, mD, mE, gX, gY, gZ, g0, mF, mG, g1, mH int32
	var aw, mI, g2, mJ, mK, mL, g3, g4, g5, g6, H, g7, cD, g8, mM, mN int32
	var mO, g9, mP, mQ, mR, bz, mS, mT, mU, mV, am, mW, bA, ha, mX, mY int32
	var mZ, hb, hc, a2, hd, m0, m1, m2, he, hf, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, an, ao, cE, w, x, y, z, hp, bB, bC, bD, hq, A int32
	var B, C, D, E, O, I, P, Q, R, S, hr, hs, a3, a4, a5, a6 int32
	var a7, ht, hu, bE, bF, bG, bH, i, j, k, l, hv, hw, bI, bJ, bK int32
	var f, g, h, hx, hy, bL, bM, bN, bO, hz, hA, hB, m3, m4, m5, cF int32
	var cG, hC, hD, hE, hF, hG, d, e, m6, hH, m7, m8, cH, hI, b3, m9 int32
	var hJ, hK, na, nb, nc, nd, ne, nf, hL, cI int32
	var ng, nh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hV, ku, kC, kT, k6, lm, lC, lV, l9, mm, mz, mI, mW
	hM = m.G0
	c = hM - 256
	m.G0 = c
	hN = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[27])))
	if cJ == 0 {
		goto aT
	}
	if cJ != l0 {
		goto aU
	}
	cI = 0
z:
	m.G0 = c + 256
	return cI
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK + 1
aV:
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[27]))) = l0
	bP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[28]))) = bP
	b4 = 0
	if bP != 0 {
		goto aW
	}
	d = b4
	e = 1
a:
	m6 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[27])))
	if hH == 0 {
		goto aX
	}
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[28])))
	if d^1|base.B2i32(m8 == 0) != 0 {
		b3 = hH
		goto aY
	}
	cH = m.G1
	Fn3641(m, cH+29164, e, cH+1694)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[27])))
	if hI == 0 {
		goto g
	}
	b3 = hI
aY:
	m9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[27]))) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hJ {
		goto g
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hK
	if hK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
g:
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[27])))
	if nf != 0 {
		goto aZ
	}
	hL = -1
a0:
	cI = hL
	goto z
aU:
	hO = m.G1
	hP = m.G6
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	m.Env.PyErr_SetString(m, hQ, hO+101741)
	a = m.M
	cI = -1
	goto z
aW:
	cM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cM + 1
a1:
	cN = m.G1
	cO = m.Env.PyImport_AddModuleRef(m, cN+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[29]))) = cO
	if cO == 0 {
		d = b4
		e = 1
		goto a
	}
	cP = m.G1
	cQ = m.Env.PyImport_AddModuleRef(m, cP+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30]))) = cQ
	if cQ == 0 {
		d = b4
		e = 1
		goto a
	}
	cR = 0
	b5 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[27])))
	hS = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[29])))
	hT = m.Env.PyObject_SetAttrString(m, hR, b5+79008, hS)
	a = m.M
	if !(cR <= hT) {
		d = cR
		e = 1
		goto a
	}
	hU = m.G7
	b6 = *(*int32)(unsafe.Add(a, uint32(hU)))
	if b6&-65536 == 51314688 {
		goto a2
	}
	cS = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(b6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(b6)>>(uint(cS)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b7 + 29169
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b7 + 43003
	cT = c + 48
	hV = m.Env.PyOS_snprintf(m, cT, int32(200), b7+57353, c+cS)
	a = m.M
	cU = 1
	b8 = 0
	hW = m.Env.PyErr_WarnEx(m, b8, cT, cU)
	a = m.M
	if hW < b8 {
		d = b8
		e = cU
		goto a
	}
a2:
	cV = 0
	hX = m.G1
	cW = m.Env.PyTuple_New(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[31]))) = cW
	if cW == 0 {
		d = cV
		e = 1
		goto a
	}
	cX = 0
	cY = m.G1
	cZ = m.Env.PyBytes_FromStringAndSize(m, cY+104795, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[32]))) = cZ
	if cZ == 0 {
		d = cX
		e = 1
		goto a
	}
	c0 = 0
	c1 = m.G1
	c2 = m.Env.PyUnicode_FromStringAndSize(m, c1+104795, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[33]))) = c2
	if c2 == 0 {
		d = c0
		e = 1
		goto a
	}
	b9 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, b9, int32(2127))
	a = m.M
	if u == b9 {
		d = b9
		e = 1
		goto a
	}
	a8 = u + 16
	c3 = 0
	c4 = c3
	ca = c3
a3:
	hY = m.G1
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY+298960+ca))))
	ax = c4
	bQ = hZ | 65280
	ap = ca + 1
a4:
	if bQ&1 == 0 {
		goto a5
	}
	h0 = m.G1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0+298960+ap))))
	*(*uint8)(unsafe.Add(a, uint32(a8+ax))) = uint8(h1)
	c5 = 1
	bS = ax + c5
	bT = ap + c5
a6:
	if 2127 <= uint32(bS) {
		goto a7
	}
	if bQ&512 == 0 {
		c4 = bS
		ca = bT
		goto a3
	}
	ax = bS
	bQ = int32(uint32(bQ) >> 1)
	ap = bT
	goto a4
a7:
	if bT != 1530 {
		goto a8
	}
	cf = 0
	cg = cf
	bU = cf
	ch = cf
a9:
	h5 = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h5+298384+bU))))
	da = 0
	bV = m.Env.PyUnicode_DecodeUTF8(m, a8+cg, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bV
	if bV == da {
		bW = bV
		goto A
	}
	if uint32(ch) < 28 {
		bW = bV
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bW = h6
A:
	if bW != 0 {
		goto ba
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	hG = 1
bb:
	d = 0
	e = hG
	goto a
a5:
	c6 = ap + 2
	h2 = m.G1
	c7 = h2 + 298960 + ap
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	cb = c8 & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+1))))
	if c8 <= -1 {
		goto bc
	}
	cc = c6
	bR = a9
	cd = cb
C:
	ce = bR + 3
	if ce == 0 {
		goto bd
	}
	base.MemoryCopy(m, a8+ax, a8+(ax-(cd+bR))+-3, ce)
bd:
	bS = ce + ax
	bT = cc
	goto a6
bc:
	if !(base.I32_extend8_s(a9) < 0) {
		cc = c6
		bR = a9 & 31
		cd = a9<<2&384 + cb
		goto C
	}
	h3 = m.G1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3+298960+ap+2))))
	cc = ap + 3
	bR = h4
	cd = a9<<7&16256 + cb
	goto C
D:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = hE
	e = hF
	goto a
a8:
	m3 = m.G1
	m4 = m.G6
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m.Env.PyErr_SetString(m, m5, m3+56996)
	a = m.M
	cF = 1
	cG = 0
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		d = cG
		e = cF
		goto a
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hD
	if hD != 0 {
		d = cG
		e = cF
		goto a
	}
	hE = cG
	hF = cF
	goto D
be:
	ci = dd
	bX = -48
bf:
	df = m.G1
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(df+298912+bX+48))))
	dg = h8 & 511
	dh = m.Env.PyBytes_FromStringAndSize(m, a8+ci, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df+820276+bX+744))) = dh
	if dh != 0 {
		goto bg
	}
	cj = 1
	ck = 0
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < di {
		d = ck
		e = cj
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dj
	if dj == 0 {
		hE = ck
		hF = cj
		goto D
	}
	d = ck
	e = cj
	goto a
ba:
	h7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h7+820276+bU+176))) = bW
	dd = cg + c9
	de = ch + 1
	if de != 130 {
		cg = dd
		bU = bU + 4
		ch = de
		goto a9
	}
	goto be
bh:
	dl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	cl = 176
bi:
	cm = 1
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9+820276+cl)))
	ib = m.Env.PyObject_Hash(m, ia)
	a = m.M
	if ib == -1 {
		hG = cm
		goto bb
	}
	dn = cl + 4
	if dn != 744 {
		cl = dn
		goto bi
	}
	ba = 0
	ic = m.G1
	do = m.Env.PyLong_FromLong(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[34]))) = do
	if do == ba {
		d = ba
		e = cm
		goto a
	}
	id = m.G1
	dp = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[35]))) = dp
	if dp == 0 {
		d = ba
		e = cm
		goto a
	}
	dq = 1
	ie = m.G1
	dr = m.Env.PyLong_FromLong(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[36]))) = dr
	if dr == 0 {
		d = ba
		e = dq
		goto a
	}
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig != 0 {
		goto d
	}
	ih = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = ih
	ds = 1
	bb = m.Env.PyTuple_Pack(m, ds, c)
	a = m.M
	if bb == 0 {
		goto bj
	}
	dt = m.G1
	du = Fn3622(m, 0, dt+693840, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[37]))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dv {
		dx = du
		goto bk
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dw
	if dw != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bl:
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[37])))
	dx = ij
bk:
	if dx != 0 {
		goto F
	}
bj:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto F
	}
	d = ds
	e = 1
	goto a
bg:
	dk = bX + 4
	if dk != 0 {
		ci = ci + dg
		bX = dk
		goto bf
	}
	goto bh
d:
	hB = 1
	d = hB
	e = hB
	goto a
F:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto d
	}
	cn = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[37])))
	dy = Fn3622(m, im, cn+693928, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[38]))) = dy
	if dy != 0 {
		goto bm
	}
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in != 0 {
		goto d
	}
bm:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[39])))
	if ip == 0 {
		goto bn
	}
	co = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[27])))
	ir = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[40])))
	is = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[41])))
	it = m.Env.PyObject_SetAttr(m, iq, ir, is)
	a = m.M
	if it < 0 {
		goto d
	}
bn:
	cp = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cp == 0 {
		goto d
	}
	iu = m.G1
	iv = m.Env.PyDict_GetItemString(m, cp, iu+29169)
	a = m.M
	if iv != 0 {
		goto bo
	}
	dz = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[27])))
	ix = m.Env.PyDict_SetItemString(m, cp, dz+29169, iw)
	a = m.M
	if ix < 0 {
		goto d
	}
bo:
	iy = Fn3623(m)
	a = m.M
	if iy < 0 {
		goto d
	}
	dA = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iz
	dB = 1
	dC = m.Env.PyTuple_FromArray(m, c+48, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[43]))) = dC
	if dC == 0 {
		d = dB
		e = 1
		goto a
	}
	iA = Fn3624(m)
	a = m.M
	if iA < 0 {
		goto d
	}
	iB = Fn3625(m)
	a = m.M
	if iB < 0 {
		goto d
	}
	iC = Fn3626(m)
	a = m.M
	if iC < 0 {
		goto d
	}
	iD = Fn3627(m)
	a = m.M
	if iD < 0 {
		goto d
	}
	iE = Fn3628(m)
	a = m.M
	if iE < 0 {
		goto d
	}
	iF = Fn3629(m)
	a = m.M
	if iF < 0 {
		goto d
	}
	iG = Fn3630(m)
	a = m.M
	if iG < 0 {
		goto d
	}
	aj = 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[44])))
	bY = 0
	ay = Fn3631(m, iI, bY, bY, bY, bY)
	a = m.M
	if ay == 0 {
		d = aj
		e = 5
		goto a
	}
	dD = 0
	dE = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[28])))
	iK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[44])))
	iL = m.Env.PyDict_SetItem(m, iJ, iK, ay)
	a = m.M
	if dD <= iL {
		goto bp
	}
	dF = 0
	A = 5
	B = ay
	C = dD
	D = dF
	E = dF
f:
	O = A
	I = B
	P = 0
	Q = C
	R = D
	S = E
h:
	hr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hr {
		goto G
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hs
	if hs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if P == 0 {
		bE = O
		bF = Q
		bG = R
		bH = S
		goto l
	}
	a3 = O
	a4 = P
	a5 = Q
	a6 = R
	a7 = S
m:
	ht = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ht {
		bE = a3
		bF = a5
		bG = a6
		bH = a7
		goto l
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hu
	if hu != 0 {
		bE = a3
		bF = a5
		bG = a6
		bH = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bE = a3
	bF = a5
	bG = a6
	bH = a7
l:
	if bG == 0 {
		bI = bE
		bJ = bF
		bK = bH
		goto n
	}
	i = bE
	j = bF
	k = bG
	l = bH
c:
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		bI = i
		bJ = j
		bK = l
		goto n
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		bI = i
		bJ = j
		bK = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bI = i
	bJ = j
	bK = l
n:
	if bK == 0 {
		bL = bI
		bM = bJ
		goto o
	}
	f = bI
	g = bJ
	h = bK
b:
	hx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hx {
		bL = f
		bM = g
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hy
	if hy != 0 {
		bL = f
		bM = g
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bL = f
	bM = g
o:
	if bM == 0 {
		d = aj
		e = bL
		goto a
	}
	bN = bL
	bO = bM
H:
	hz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hz {
		d = aj
		e = bN
		goto a
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hA
	if hA != 0 {
		d = aj
		e = bN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	d = aj
	e = bN
	goto a
bp:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
I:
	cq = m.G1
	ng = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = nh
	cr = 0
	iM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[47])))
	q = Fn3631(m, iM, c+48, 4, cr, cr)
	a = m.M
	if q == 0 {
		d = aj
		e = 6
		goto a
	}
	bZ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[48])))
	dJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[46])))
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[49])))
	ak = 6
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[45])))
	az = Fn3632(m, q, dL)
	a = m.M
	if az == 0 {
		bB = ak
		bC = q
		bD = cr
		goto j
	}
	dM = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[28])))
	iP = m.Env.PyDict_SetItem(m, iO, dL, az)
	a = m.M
	if iP < dM {
		w = ak
		x = q
		y = az
		z = dM
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto J
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	aA = Fn3632(m, q, dK)
	a = m.M
	if aA == 0 {
		an = ak
		ao = q
		goto i
	}
	dP = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[28])))
	iS = m.Env.PyDict_SetItem(m, iR, dK, aA)
	a = m.M
	if iS < dP {
		w = ak
		x = q
		y = aA
		z = dP
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	aB = Fn3632(m, q, dJ)
	a = m.M
	if aB == 0 {
		an = ak
		ao = q
		goto i
	}
	dS = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[28])))
	iV = m.Env.PyDict_SetItem(m, iU, dJ, aB)
	a = m.M
	if iV < dS {
		w = ak
		x = q
		y = aB
		z = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dT {
		goto L
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
L:
	aC = Fn3632(m, q, dI)
	a = m.M
	if aC == 0 {
		an = ak
		ao = q
		goto i
	}
	dV = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[28])))
	iY = m.Env.PyDict_SetItem(m, iX, dI, aC)
	a = m.M
	if iY < dV {
		w = ak
		x = q
		y = aC
		z = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
M:
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	aD = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i3
	cs = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[55])))
	n = Fn3631(m, i4, c+48, 5, cs, cs)
	a = m.M
	if n != 0 {
		goto bq
	}
	d = aj
	e = 7
	goto a
j:
	hq = 0
	A = bB
	B = bC
	C = bD
	D = hq
	E = hq
	goto f
e:
	hp = 0
	O = w
	I = x
	P = y
	Q = z
	R = hp
	S = hp
	goto h
i:
	cE = 0
	A = an
	B = ao
	C = cE
	D = cE
	E = cE
	goto f
bq:
	bc = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[54])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[53])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[52])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[51])))
	J = 7
	d4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[50])))
	aE = Fn3632(m, n, d4)
	a = m.M
	if aE == 0 {
		bB = J
		bC = n
		bD = cs
		goto j
	}
	d5 = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[28])))
	i7 = m.Env.PyDict_SetItem(m, i6, d4, aE)
	a = m.M
	if i7 < d5 {
		w = J
		x = n
		y = aE
		z = d5
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	aF = Fn3632(m, n, d3)
	a = m.M
	if aF == 0 {
		an = J
		ao = n
		goto i
	}
	d8 = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[28])))
	ja = m.Env.PyDict_SetItem(m, i9, d3, aF)
	a = m.M
	if ja < d8 {
		w = J
		x = n
		y = aF
		z = d8
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	aG = Fn3632(m, n, d2)
	a = m.M
	if aG == 0 {
		an = J
		ao = n
		goto i
	}
	eb = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[28])))
	jd = m.Env.PyDict_SetItem(m, jc, d2, aG)
	a = m.M
	if jd < eb {
		w = J
		x = n
		y = aG
		z = eb
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Q:
	aH = Fn3632(m, n, d1)
	a = m.M
	if aH == 0 {
		an = J
		ao = n
		goto i
	}
	ee = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[28])))
	jg = m.Env.PyDict_SetItem(m, jf, d1, aH)
	a = m.M
	if jg < ee {
		w = J
		x = n
		y = aH
		z = ee
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	aI = Fn3632(m, n, d0)
	a = m.M
	if aI == 0 {
		an = J
		ao = n
		goto i
	}
	eh = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[28])))
	jj = m.Env.PyDict_SetItem(m, ji, d0, aI)
	a = m.M
	if jj < eh {
		w = J
		x = n
		y = aI
		z = eh
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		goto T
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	bd = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[56])))
	aJ = Fn3631(m, jl, bd, bd, bd, bd)
	a = m.M
	if aJ == 0 {
		d = aj
		e = 9
		goto a
	}
	em = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[28])))
	jn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[56])))
	jo = m.Env.PyDict_SetItem(m, jm, jn, aJ)
	a = m.M
	if !(0 <= jo) {
		en = 0
		A = 9
		B = aJ
		C = bd
		D = en
		E = en
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto U
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
U:
	eq = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jp
	ct = 0
	jq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[58])))
	aq = Fn3631(m, jq, c+48, 1, ct, ct)
	a = m.M
	if aq == 0 {
		d = 1
		e = 10
		goto a
	}
	er = 10
	jr = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[57])))
	aK = Fn3632(m, aq, es)
	a = m.M
	if aK == 0 {
		bB = er
		bC = aq
		bD = ct
		goto j
	}
	et = 0
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[28])))
	ju = m.Env.PyDict_SetItem(m, jt, es, aK)
	a = m.M
	if ju < et {
		w = er
		x = aq
		y = aK
		z = et
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
V:
	ew = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	ey = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jv
	cu = 0
	jw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[60])))
	ar = Fn3631(m, jw, c+48, 1, cu, cu)
	a = m.M
	if ar == 0 {
		d = 1
		e = 11
		goto a
	}
	ez = 11
	jx = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[59])))
	aL = Fn3632(m, ar, eA)
	a = m.M
	if aL == 0 {
		bB = ez
		bC = ar
		bD = cu
		goto j
	}
	eB = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[28])))
	jA = m.Env.PyDict_SetItem(m, jz, eA, aL)
	a = m.M
	if jA < eB {
		w = ez
		x = ar
		y = aL
		z = eB
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto Y
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	cv = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[62])))
	eG = 1
	jD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[63])))
	as = Fn3631(m, jC, c+48, eG, jD, eG)
	a = m.M
	if as == 0 {
		d = 1
		e = 13
		goto a
	}
	eH = 13
	jE = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[61])))
	aM = Fn3632(m, as, eI)
	a = m.M
	if aM == 0 {
		an = eH
		ao = as
		goto i
	}
	eJ = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[28])))
	jH = m.Env.PyDict_SetItem(m, jG, eI, aM)
	a = m.M
	if jH < eJ {
		w = eH
		x = as
		y = aM
		z = eJ
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eK {
		goto Z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eL
	if eL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aa:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[50])))
	K = Fn3633(m, jJ)
	a = m.M
	if K == 0 {
		d = 1
		e = 15
		goto a
	}
	jK = m.G12
	if K == jK {
		goto ab
	}
	jL = m.G11
	if K == jL {
		goto ab
	}
	jM = m.G5
	if K != jM {
		goto br
	}
ab:
	jN = m.G12
	eR = base.B2i32(K == jN)
bs:
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	if eR == 0 {
		goto k
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[48])))
	L = Fn3633(m, jP)
	a = m.M
	if L != 0 {
		goto bt
	}
	d = 1
	e = 16
	goto a
br:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eO <= eP {
		eR = eP
		goto bs
	}
	eQ = 0
	A = 15
	B = K
	C = eO
	D = eQ
	E = eQ
	goto f
ad:
	A = hl
	B = hm
	C = hn
	D = 0
	E = ho
	goto f
ae:
	i = 17
	j = 0
	k = hk
	l = r
	goto c
af:
	A = 17
	B = hi
	C = 0
	D = hj
	E = r
	goto f
ag:
	a3 = 17
	a4 = hg
	a5 = 0
	a6 = hh
	a7 = r
	goto m
k:
	ki = m.G25
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ki
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o != 0 {
		goto bu
	}
	d = 1
	e = 20
	goto a
bt:
	aN = 0
	be = 16
	jQ = m.G5
	jR = m.G25
	at = m.Env.PyNumber_Or(m, jR, jQ)
	a = m.M
	if at == aN {
		bB = be
		bC = L
		bD = aN
		goto j
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[51])))
	aO = Fn3633(m, jT)
	a = m.M
	if aO == 0 {
		w = be
		x = L
		y = at
		z = aN
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if aP == 0 {
		O = be
		I = L
		P = at
		Q = aN
		R = aO
		S = 0
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eU {
		goto ah
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eV
	if eV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	jU = m.G32
	aQ = Fn3634(m, jU, aP)
	a = m.M
	if aQ == 0 {
		hl = be
		hm = L
		hn = aN
		ho = aP
		goto ad
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	aR = Fn3634(m, L, aQ)
	a = m.M
	if aR == 0 {
		A = be
		B = L
		C = aN
		D = aQ
		E = 0
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
al:
	cw = 0
	e4 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[28])))
	jW = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[64])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, aR)
	a = m.M
	if !(cw <= jX) {
		f = 16
		g = cw
		h = aR
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[48])))
	r = Fn3633(m, jZ)
	a = m.M
	if r == 0 {
		d = 1
		e = 17
		goto a
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[51])))
	al = Fn3633(m, j1)
	a = m.M
	if al == 0 {
		f = 17
		g = cw
		h = r
		goto b
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[51])))
	aS = Fn3633(m, j3)
	a = m.M
	if aS == 0 {
		hk = al
		goto ae
	}
	j4 = m.G32
	aT = Fn3634(m, j4, aS)
	a = m.M
	if aT == 0 {
		hi = aS
		hj = al
		goto af
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
an:
	T = Fn3635(m, al, aT)
	a = m.M
	if T == 0 {
		hg = aT
		hh = al
		goto ag
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e9 {
		goto ao
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fa
	if fa != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	fb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fb {
		goto ap
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fc
	if fc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ap:
	bf = 0
	b0 = 17
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[51])))
	aU = Fn3633(m, j6)
	a = m.M
	if aU == bf {
		hl = b0
		hm = T
		hn = bf
		ho = r
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aU
	j7 = m.G25
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j7
	aV = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if aV == 0 {
		O = b0
		I = T
		P = aU
		Q = bf
		R = 0
		S = r
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fd {
		goto aq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fe
	if fe != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aq:
	j8 = m.G32
	aW = Fn3634(m, j8, aV)
	a = m.M
	if aW == 0 {
		A = b0
		B = T
		C = bf
		D = aV
		E = r
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ar:
	N = Fn3635(m, T, aW)
	a = m.M
	if N == 0 {
		O = b0
		I = T
		P = aW
		Q = bf
		R = 0
		S = r
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto as
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	fj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fj {
		goto at
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fk
	if fk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
at:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[51])))
	au = Fn3633(m, ka)
	a = m.M
	if au == 0 {
		hk = N
		goto ae
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[51])))
	aX = Fn3633(m, kc)
	a = m.M
	if aX == 0 {
		hg = au
		hh = N
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	kd = m.G25
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kd
	aY = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aY == 0 {
		O = 17
		I = aX
		P = au
		Q = 0
		R = N
		S = r
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fl {
		goto au
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fm
	if fm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	fn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fn {
		goto av
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fo
	if fo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	ke = m.G32
	aZ = Fn3634(m, ke, aY)
	a = m.M
	if aZ == 0 {
		i = 17
		j = aY
		k = N
		l = r
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fp {
		goto aw
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fq
	if fq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aw:
	a0 = Fn3635(m, N, aZ)
	a = m.M
	if a0 == 0 {
		hi = aZ
		hj = N
		goto af
	}
	fr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fr {
		goto ax
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fs
	if fs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ft {
		goto ay
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fu
	if fu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ay:
	a1 = Fn3634(m, r, a0)
	a = m.M
	if a1 == 0 {
		f = 17
		g = a0
		h = r
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fv {
		goto az
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	if fw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto aA
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy
	if fy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aA:
	fz = 0
	fA = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[28])))
	kg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[65])))
	kh = m.Env.PyDict_SetItem(m, kf, kg, a1)
	a = m.M
	if !(fz <= kh) {
		fB = 0
		A = 17
		B = a1
		C = fz
		D = fB
		E = fB
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto k
bu:
	fE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fE {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fE + 1
bv:
	b1 = 20
	p = Fn3636(m, o)
	a = m.M
	if p == 0 {
		fF = 0
		A = b1
		B = o
		C = o
		D = fF
		E = fF
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fG {
		goto aB
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fH
	if fH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	fI = 0
	t = Fn3637(m, p)
	a = m.M
	if t == 0 {
		fJ = 0
		O = b1
		I = o
		P = fI
		Q = fJ
		R = fJ
		S = p
		goto h
	}
	cx = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[66])))
	kj = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[67])))
	kk = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[68])))
	s = Fn3638(m, t, p, fK, fK, kj, kk)
	a = m.M
	if s == 0 {
		O = b1
		I = o
		P = fI
		Q = t
		R = 0
		S = p
		goto h
	}
	if p == o {
		goto bw
	}
	fL = 0
	kl = m.G1
	km = m.Env.PyDict_SetItemString(m, s, kl+79956, o)
	a = m.M
	if km < fL {
		O = b1
		I = o
		P = fL
		Q = t
		R = s
		S = p
		goto h
	}
bw:
	fM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fM {
		goto aC
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fN
	if fN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		i = 25
		j = t
		k = s
		l = p
		goto c
	}
	fO = 25
	fP = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[69])))
	ko = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[70])))
	kp = m.Env.PyDict_SetItem(m, U, kn, ko)
	a = m.M
	if kp < 0 {
		A = fO
		B = U
		C = t
		D = s
		E = p
		goto f
	}
	bg = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[71])))
	kr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[67])))
	ks = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[28])))
	kt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[72])))
	V = Fn3639(m, bg+693680, kq, kr, ks, kt)
	a = m.M
	if V == 0 {
		A = fO
		B = U
		C = t
		D = s
		E = p
		goto f
	}
	ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = U
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bh {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bh + 1
	if bh == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	kv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kw = m.G10
	kx = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[73])))
	if kv != kw {
		goto bx
	}
	ky = m.Env.PyDict_SetItem(m, s, fQ, V)
	a = m.M
	fR = ky
by:
	if 0 <= fR {
		goto bz
	}
	a3 = 25
	a4 = V
	a5 = t
	a6 = s
	a7 = p
	goto m
bx:
	kz = m.Env.PyObject_SetItem(m, s, fQ, V)
	a = m.M
	fR = kz
	goto by
bz:
	fS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[66])))
	av = Fn3640(m, t, kB, p, s)
	a = m.M
	if av == 0 {
		i = 20
		j = t
		k = s
		l = p
		goto c
	}
	kC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	fU = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[28])))
	kE = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[66])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, av)
	a = m.M
	if !(0 <= kF) {
		a3 = 20
		a4 = av
		a5 = t
		a6 = s
		a7 = p
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aE:
	fX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fX {
		goto aF
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fY
	if fY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fZ {
		goto aG
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f0
	if f0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto aH
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	f3 = 0
	cy = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[31])))
	f4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[74])))
	kH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[67])))
	b = Fn3638(m, f3, kG, f4, f4, kH, f3)
	a = m.M
	if b == 0 {
		d = 1
		e = 29
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kJ = m.G10
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[31])))
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[75])))
	if kI != kJ {
		goto bA
	}
	kK = m.Env.PyDict_SetItem(m, b, f7, f6)
	a = m.M
	f8 = kK
bB:
	cz = 0
	if cz <= f8 {
		goto bC
	}
	f = 35
	g = cz
	h = b
	goto b
bA:
	kL = m.Env.PyObject_SetItem(m, b, f7, f6)
	a = m.M
	f8 = kL
	goto bB
bC:
	cA = 37
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		f = cA
		g = cz
		h = b
		goto b
	}
	f9 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[69])))
	kN = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[64])))
	kO = m.Env.PyDict_SetItem(m, W, kM, kN)
	a = m.M
	if !(0 <= kO) {
		f = cA
		g = W
		h = b
		goto b
	}
	bi = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[76])))
	kQ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[67])))
	kR = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[28])))
	kS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[77])))
	X = Fn3639(m, bi+693696, kP, kQ, kR, kS)
	a = m.M
	if X == 0 {
		f = cA
		g = W
		h = b
		goto b
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bj + 1
	if bj == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kV = m.G10
	kW = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[78])))
	if kU != kV {
		goto bD
	}
	kX = m.Env.PyDict_SetItem(m, b, ga, X)
	a = m.M
	gb = kX
bE:
	gc = 0
	if gc <= gb {
		goto bF
	}
	i = 37
	j = gc
	k = X
	l = b
	goto c
bD:
	kY = m.Env.PyObject_SetItem(m, b, ga, X)
	a = m.M
	gb = kY
	goto bE
bF:
	gd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gd {
		goto aI
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ge
	if ge != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aI:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		f = 50
		g = 0
		h = b
		goto b
	}
	gf = 50
	gg = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[69])))
	k0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[70])))
	k1 = m.Env.PyDict_SetItem(m, Y, kZ, k0)
	a = m.M
	if !(0 <= k1) {
		i = gf
		j = 0
		k = Y
		l = b
		goto c
	}
	bk = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[79])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[67])))
	k4 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[28])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80])))
	Z = Fn3639(m, bk+693712, k2, k3, k4, k5)
	a = m.M
	if Z == 0 {
		i = gf
		j = 0
		k = Y
		l = b
		goto c
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Y
	bl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bl {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl + 1
	if bl == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k8 = m.G10
	k9 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[81])))
	if k7 != k8 {
		goto bG
	}
	la = m.Env.PyDict_SetItem(m, b, gh, Z)
	a = m.M
	gi = la
bH:
	if 0 <= gi {
		goto bI
	}
	f = 50
	g = Z
	h = b
	goto b
bG:
	lb = m.Env.PyObject_SetItem(m, b, gh, Z)
	a = m.M
	gi = lb
	goto bH
bI:
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	b2 = 54
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		f = b2
		g = 0
		h = b
		goto b
	}
	gl = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[82])))
	ld = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[51])))
	le = m.Env.PyDict_SetItem(m, F, lc, ld)
	a = m.M
	if le < 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	gm = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[69])))
	lg = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[70])))
	lh = m.Env.PyDict_SetItem(m, F, lf, lg)
	a = m.M
	if lh < 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	bm = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[83])))
	lj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[67])))
	lk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[28])))
	ll = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84])))
	aa = Fn3639(m, bm+693728, li, lj, lk, ll)
	a = m.M
	if aa == 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = F
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn + 1
	if bn == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lo = m.G10
	lp = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[85])))
	if ln != lo {
		goto bJ
	}
	lq = m.Env.PyDict_SetItem(m, b, gn, aa)
	a = m.M
	gp = lq
bK:
	gq = 0
	if gq <= gp {
		goto bL
	}
	i = 54
	j = gq
	k = aa
	l = b
	goto c
bJ:
	lr = m.Env.PyObject_SetItem(m, b, gn, aa)
	a = m.M
	gp = lr
	goto bK
bL:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto aK
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = 59
		g = 0
		h = b
		goto b
	}
	gt = 0
	cB = 59
	gu = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[86])))
	lt = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[70])))
	lu = m.Env.PyDict_SetItem(m, G, ls, lt)
	a = m.M
	if lu < gt {
		i = cB
		j = gt
		k = G
		l = b
		goto c
	}
	gv = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[69])))
	lw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[70])))
	lx = m.Env.PyDict_SetItem(m, G, lv, lw)
	a = m.M
	if !(0 <= lx) {
		i = cB
		j = 0
		k = G
		l = b
		goto c
	}
	bo = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[87])))
	lz = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[67])))
	lA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[28])))
	lB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[88])))
	ab = Fn3639(m, bo+693744, ly, lz, lA, lB)
	a = m.M
	if ab == 0 {
		i = cB
		j = 0
		k = G
		l = b
		goto c
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = G
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp + 1
	if bp == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G10
	lF = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[89])))
	if lD != lE {
		goto bM
	}
	lG = m.Env.PyDict_SetItem(m, b, gw, ab)
	a = m.M
	gx = lG
bN:
	if 0 <= gx {
		goto bO
	}
	f = 59
	g = ab
	h = b
	goto b
bM:
	lH = m.Env.PyObject_SetItem(m, b, gw, ab)
	a = m.M
	gx = lH
	goto bN
bO:
	gy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gy {
		goto aL
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gz
	if gz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	bq = 62
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = bq
		g = 0
		h = b
		goto b
	}
	gA = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[90])))
	lJ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[91])))
	lK = m.Env.PyDict_SetItem(m, v, lI, lJ)
	a = m.M
	if lK < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	gB = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[92])))
	lM = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[51])))
	lN = m.Env.PyDict_SetItem(m, v, lL, lM)
	a = m.M
	if lN < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	gC = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[69])))
	lP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[93])))
	lQ = m.Env.PyDict_SetItem(m, v, lO, lP)
	a = m.M
	if lQ < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	br = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[94])))
	lS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[67])))
	lT = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[28])))
	lU = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[95])))
	ac = Fn3639(m, br+693760, lR, lS, lT, lU)
	a = m.M
	if ac == 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	lV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = v
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs + 1
	if bs == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G10
	lY = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[96])))
	if lW != lX {
		goto bP
	}
	lZ = m.Env.PyDict_SetItem(m, b, gD, ac)
	a = m.M
	gE = lZ
bQ:
	gF = 0
	if gF <= gE {
		goto bR
	}
	i = 62
	j = gF
	k = ac
	l = b
	goto c
bP:
	l1 = m.Env.PyObject_SetItem(m, b, gD, ac)
	a = m.M
	gE = l1
	goto bQ
bR:
	gG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gG {
		goto aM
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gH
	if gH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		f = 75
		g = 0
		h = b
		goto b
	}
	gI = 75
	gJ = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[69])))
	l3 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[65])))
	l4 = m.Env.PyDict_SetItem(m, ad, l2, l3)
	a = m.M
	if !(0 <= l4) {
		i = gI
		j = 0
		k = ad
		l = b
		goto c
	}
	bt = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[97])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[67])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[28])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[98])))
	ae = Fn3639(m, bt+693776, l5, l6, l7, l8)
	a = m.M
	if ae == 0 {
		i = gI
		j = 0
		k = ad
		l = b
		goto c
	}
	l9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ad
	bu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bu {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu + 1
	if bu == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mb = m.G10
	mc = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[99])))
	if ma != mb {
		goto bS
	}
	md = m.Env.PyDict_SetItem(m, b, gK, ae)
	a = m.M
	gL = md
bT:
	if 0 <= gL {
		goto bU
	}
	f = 75
	g = ae
	h = b
	goto b
bS:
	me = m.Env.PyObject_SetItem(m, b, gK, ae)
	a = m.M
	gL = me
	goto bT
bU:
	gM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gM {
		goto aN
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gN
	if gN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	cC = 83
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		f = cC
		g = 0
		h = b
		goto b
	}
	gO = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[69])))
	mg = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[70])))
	mh = m.Env.PyDict_SetItem(m, af, mf, mg)
	a = m.M
	if mh < 0 {
		f = cC
		g = af
		h = b
		goto b
	}
	bv = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[100])))
	mj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[67])))
	mk = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[28])))
	ml = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[101])))
	ag = Fn3639(m, bv+693792, mi, mj, mk, ml)
	a = m.M
	if ag == 0 {
		f = cC
		g = af
		h = b
		goto b
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = af
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
	if bw == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mo = m.G10
	mp = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[102])))
	if mn != mo {
		goto bV
	}
	mq = m.Env.PyDict_SetItem(m, b, gP, ag)
	a = m.M
	gQ = mq
bW:
	gR = 0
	if gR <= gQ {
		goto bX
	}
	i = 83
	j = gR
	k = ag
	l = b
	goto c
bV:
	mr = m.Env.PyObject_SetItem(m, b, gP, ag)
	a = m.M
	gQ = mr
	goto bW
bX:
	gS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gS {
		goto aO
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gT
	if gT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		f = 86
		g = 0
		h = b
		goto b
	}
	gU = 86
	gV = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[69])))
	mt = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[70])))
	mu = m.Env.PyDict_SetItem(m, ah, ms, mt)
	a = m.M
	if !(0 <= mu) {
		i = gU
		j = 0
		k = ah
		l = b
		goto c
	}
	bx = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[103])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[67])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[28])))
	my = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[104])))
	ai = Fn3639(m, bx+693808, mv, mw, mx, my)
	a = m.M
	if ai == 0 {
		i = gU
		j = 0
		k = ah
		l = b
		goto c
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = ah
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
	if by == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mB = m.G10
	mC = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[73])))
	if mA != mB {
		goto bY
	}
	mD = m.Env.PyDict_SetItem(m, b, gW, ai)
	a = m.M
	gX = mD
bZ:
	if 0 <= gX {
		goto b0
	}
	f = 86
	g = ai
	h = b
	goto b
bY:
	mE = m.Env.PyObject_SetItem(m, b, gW, ai)
	a = m.M
	gX = mE
	goto bZ
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gY {
		goto aP
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gZ
	if gZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aP:
	g0 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[31])))
	mG = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[74])))
	g1 = 29
	mH = m.G8
	aw = Fn3640(m, mH, mG, mF, b)
	a = m.M
	if aw == 0 {
		f = g1
		g = 0
		h = b
		goto b
	}
	mI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	g2 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[28])))
	mK = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[74])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, aw)
	a = m.M
	if mL < 0 {
		f = g1
		g = aw
		h = b
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g3 {
		goto aQ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g4
	if g4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g5 {
		goto aR
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	if g6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aR:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = 1
		e = 90
		goto a
	}
	g7 = 0
	cD = 90
	g8 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[105])))
	mN = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[51])))
	mO = m.Env.PyDict_SetItem(m, H, mM, mN)
	a = m.M
	if mO < g7 {
		f = cD
		g = g7
		h = H
		goto b
	}
	g9 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[69])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[70])))
	mR = m.Env.PyDict_SetItem(m, H, mP, mQ)
	a = m.M
	if !(0 <= mR) {
		f = cD
		g = 0
		h = H
		goto b
	}
	bz = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[106])))
	mT = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[67])))
	mU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[28])))
	mV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[107])))
	am = Fn3639(m, bz+693824, mS, mT, mU, mV)
	a = m.M
	if am == 0 {
		f = cD
		g = 0
		h = H
		goto b
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = H
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA + 1
	if bA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	ha = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[28])))
	mY = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[106])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, am)
	a = m.M
	if !(0 <= mZ) {
		bN = 90
		bO = am
		goto H
	}
	hb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hb {
		goto aS
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hc
	if hc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aS:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		goto d
	}
	hd = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[28])))
	m1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[108])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, a2)
	a = m.M
	if !(0 <= m2) {
		bN = 1
		bO = a2
		goto H
	}
	he = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < he {
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hf
	if hf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
aX:
	na = m.Env.PyErr_Occurred(m)
	a = m.M
	if na != 0 {
		goto g
	}
	nb = m.G1
	nc = m.G3
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	m.Env.PyErr_SetString(m, nd, nb+29164)
	a = m.M
	goto g
aZ:
	hL = 0
	goto a0
}
func Fn3843(m *base.Module, l0 int32) int32 {
	a := m.M
	var iU, b, iV, dm, iW, iX, iY, dn, do, bW, cp, dp, dq, dr, ds, dt int32
	var du, cq, iZ, i0, i1, i2, cr, dv, cs, dw, i3, dx, ct, i4, dy, i5 int32
	var dz, dA, dB, dC, dD, dE, dF, cu, y, bj, dG, dH, cv, i6, i7, aR int32
	var bX, at, i8, i9, dI, dJ, ja, dK, dL, cw, bk, jb, jc, cx, bY, cy int32
	var cz, bZ, b0, cA, b1, cB, cC, jd, je, dM, dN, b2, jf, b3, dO, dP int32
	var jg, dQ, dR, jh, O, dS, ji, dT, jj, dU, jk, dV, jl, dW, jm, dX int32
	var jn, dY, jo, dZ, jp, d0, d1, d2, cD, jq, jr, js, d3, jt, ju, d4 int32
	var bl, d5, d6, d7, d8, jv, jw, d9, jx, jy, jz, jA, cE, jB, jC, jD int32
	var jE, cF, jF, jG, ea, jH, jI, jJ, eb, jK, ec, ed, jL, jM, ee, jN int32
	var cG, au, jO, av, ef, jP, eg, aS, eh, jQ, jR, jS, ei, ej, ek, el int32
	var b4, jT, jU, jV, cH, jW, z, cI, em, en, aT, eo, aU, ep, jX, jY int32
	var jZ, eq, er, aV, es, j0, j1, j2, et, eu, aW, ev, j3, j4, j5, ew int32
	var ex, ey, ez, eA, j6, cJ, j7, aw, eB, j8, eC, aX, eD, j9, ka, kb int32
	var eE, eF, eG, eH, b5, kc, kd, ke, eI, kf, H, eJ, eK, b6, eL, aY int32
	var eM, kg, kh, ki, eN, eO, aZ, eP, kj, kk, kl, eQ, eR, eS, eT, km int32
	var kn, I, ko, kp, kq, kr, eU, eV, eW, eX, eY, b7, ks, kt, ku, eZ int32
	var kv, J, e0, e1, b8, e2, a0, e3, kw, kx, ky, e4, e5, a1, e6, kz int32
	var kA, kB, e7, e8, e9, fa, cK, kC, kD, fb, kE, ax, fc, kF, fd, a2 int32
	var fe, kG, kH, kI, ff, fg, fh, fi, cL, kJ, kK, fj, kL, ay, fk, kM int32
	var fl, a3, fm, kN, kO, kP, fn, fo, fp, fq, cM, kQ, kR, fr, kS, az int32
	var fs, kT, ft, a4, fu, kU, kV, kW, fv, fw, fx, fy, kX, kY, B, aA int32
	var a5, kZ, k0, aB, k1, k2, a6, aC, fz, fA, fB, fC, k3, k4, a7, fD int32
	var a8, cN, fE, fF, fG, fH, a9, fI, fJ, fK, fL, cO, fM, k5, k6, k7 int32
	var fN, fO, k8, k9, K, la, lb, ba, aD, fP, fQ, fR, fS, lc, ld, bb int32
	var fT, bc, fU, fV, fW, fX, bd, fY, fZ, f0, f1, f2, f3, le, lf, lg int32
	var f4, f5, lh, li, be, f6, f7, q, f8, f9, ga, gb, p, gc, gd, s int32
	var cP, ge, lj, lk, h, gf, ll, lm, gg, gh, bf, A, gi, gj, ln, lo int32
	var lp, gk, gl, lq, lr, ls, cQ, gm, lt, lu, lv, bm, lw, lx, ly, lz int32
	var P, lA, bn, lB, lC, lD, gn, lE, lF, gp, gq, gr, gs, bo, C, gt int32
	var gu, lG, lH, lI, cR, gv, lJ, lK, lL, bp, lM, lN, lO, lP, Q, lQ int32
	var bq, lR, lS, lT, gw, lU, lV, gx, gy, gz, gA, br, D, gB, gC, lW int32
	var lX, lY, cS, gD, lZ, l1, l2, bs, l3, l4, l5, l6, R, l7, bt, l8 int32
	var l9, ma, gE, mb, mc, gF, gG, gH, gI, gJ, md, me, aE, mf, gK, gL int32
	var mg, mh, mi, gM, gN, gO, gP, gQ, gR, gS, gT, mj, mk, bg, r, gU int32
	var gV, gW, f, gX, gY, gZ, g, cT, g0, ml, mm, c, g1, mn, mo, g2 int32
	var g3, aF, t, g4, g5, mp, mq, mr, g6, g7, ms, mt, mu, g8, g9, mv int32
	var mw, mx, cU, ha, my, mz, mA, bu, mB, mC, mD, mE, L, mF, mG, cV int32
	var hb, bv, mH, mI, mJ, hc, mK, mL, hd, he, hf, hg, bw, E, hh, hi int32
	var mM, mN, mO, cW, hj, mP, mQ, mR, bx, mS, mT, mU, mV, S, mW, by int32
	var mX, mY, mZ, hk, m0, m1, hl, hm, hn, ho, b9, T, cX, hp, m2, m3 int32
	var m4, bz, m5, m6, m7, m8, U, m9, bA, na, nb, nc, hq, nd, ne, hr int32
	var hs, ht, hu, bB, F, hv, hw, nf, ng, nh, cY, hx, ni, nj, nk, bC int32
	var nl, nm, nn, no, V, np, bD, nq, nr, ns, hy, nt, nu, hz, hA, hB int32
	var hC, bE, W, cZ, hD, nv, nw, nx, bF, ny, nz, nA, nB, aG, nC, bG int32
	var hE, nD, nE, aH, hF, hG, nF, nG, nH, hH, nI, nJ, hI, hJ, hK, hL int32
	var bH, G, hM, hN, nK, nL, nM, c0, hO, nN, nO, nP, bI, nQ, nR, nS int32
	var nT, X, nU, bJ, nV, nW, nX, hP, nY, nZ, hQ, hR, hS, hT, n0, n1 int32
	var aI, hU, n2, hV, hW, n3, n4, n5, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var bh, h5, h6, n6, n7, n8, h7, h8, ak, al, am, h9, bi, ia, an, ao int32
	var ap, aq, ar, as, ib, i, j, k, l, n, o, ic, Y, Z, aa, id int32
	var ca, ie, ig, ih, ii, ij, ik, il, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, im, da, db, dc, dd, cb, cc, cd, ce, cf, de, ab, ac, u, v int32
	var w, x, cg, aJ, aK, aL, df, in, io, ip, iq, ir, is, it, ad, ae int32
	var af, ag, ah, N, ai, aj, iu, iv, ch, ci, cj, ck, cl, cm, cn, iw int32
	var ix, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, iy, iz, aM int32
	var aN, aO, aP, aQ, iA, iB, iC, iD, iE, iF, iG, iH, iI, dg, dh, iJ int32
	var iK, n9, oa, ob, di, dj, iL, iM, iN, iO, d, e, oc, iP, od, oe int32
	var dk, iQ, co, of, iR, iS, og, oh, oi, oj, ok, ol, iT, dl int32
	_, _, _, _, _, _, _, _, _, _, _, _ = i3, lA, lQ, l7, mf, mF, mW, m9, np, nC, nU, n2
	iU = m.G0
	b = iU - 256
	m.G0 = b
	iV = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[109])))
	if dm == 0 {
		goto a0
	}
	if dm != l0 {
		goto a1
	}
	dl = 0
J:
	m.G0 = b + 256
	return dl
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dn + 1
a2:
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[109]))) = l0
	bW = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[110]))) = bW
	cp = 0
	if bW != 0 {
		goto a3
	}
	d = cp
	e = 1
a:
	oc = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[109])))
	if iP == 0 {
		goto a4
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[110])))
	if d^1|base.B2i32(oe == 0) != 0 {
		co = iP
		goto a5
	}
	dk = m.G1
	Fn3859(m, dk+56858, e, dk+2464)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[109])))
	if iQ == 0 {
		goto h
	}
	co = iQ
a5:
	of = m.G1
	*(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[109]))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iR {
		goto h
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iS
	if iS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
h:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[109])))
	if ol != 0 {
		goto a6
	}
	iT = -1
a7:
	dl = iT
	goto J
a1:
	iW = m.G1
	iX = m.G6
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	m.Env.PyErr_SetString(m, iY, iW+103483)
	a = m.M
	dl = -1
	goto J
a3:
	dp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dp + 1
a8:
	dq = m.G1
	dr = m.Env.PyImport_AddModuleRef(m, dq+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[111]))) = dr
	if dr == 0 {
		d = cp
		e = 1
		goto a
	}
	ds = m.G1
	dt = m.Env.PyImport_AddModuleRef(m, ds+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[112]))) = dt
	if dt == 0 {
		d = cp
		e = 1
		goto a
	}
	du = 0
	cq = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[109])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[111])))
	i1 = m.Env.PyObject_SetAttrString(m, iZ, cq+79008, i0)
	a = m.M
	if !(du <= i1) {
		d = du
		e = 1
		goto a
	}
	i2 = m.G7
	cr = *(*int32)(unsafe.Add(a, uint32(i2)))
	if cr&-65536 == 51314688 {
		goto a9
	}
	dv = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cr) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cr)>>(uint(dv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cs + 56863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs + 43003
	dw = b + 48
	i3 = m.Env.PyOS_snprintf(m, dw, int32(200), cs+57353, b+dv)
	a = m.M
	dx = 1
	ct = 0
	i4 = m.Env.PyErr_WarnEx(m, ct, dw, dx)
	a = m.M
	if i4 < ct {
		d = ct
		e = dx
		goto a
	}
a9:
	dy = 0
	i5 = m.G1
	dz = m.Env.PyTuple_New(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[113]))) = dz
	if dz == 0 {
		d = dy
		e = 1
		goto a
	}
	dA = 0
	dB = m.G1
	dC = m.Env.PyBytes_FromStringAndSize(m, dB+104795, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[114]))) = dC
	if dC == 0 {
		d = dA
		e = 1
		goto a
	}
	dD = 0
	dE = m.G1
	dF = m.Env.PyUnicode_FromStringAndSize(m, dE+104795, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[115]))) = dF
	if dF == 0 {
		d = dD
		e = 1
		goto a
	}
	cu = 0
	y = m.Env.PyBytes_FromStringAndSize(m, cu, int32(2807))
	a = m.M
	if y == cu {
		d = cu
		e = 1
		goto a
	}
	bj = y + 16
	dG = 0
	dH = dG
	cv = dG
ba:
	i6 = m.G1
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6+303152+cv))))
	aR = dH
	bX = i7 | 65280
	at = cv + 1
bb:
	if bX&1 == 0 {
		goto bc
	}
	i8 = m.G1
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8+303152+at))))
	*(*uint8)(unsafe.Add(a, uint32(bj+aR))) = uint8(i9)
	dI = 1
	bZ = aR + dI
	b0 = at + dI
bd:
	if 2807 <= uint32(bZ) {
		goto be
	}
	if bX&512 == 0 {
		dH = bZ
		cv = b0
		goto ba
	}
	aR = bZ
	bX = int32(uint32(bX) >> 1)
	at = b0
	goto bb
be:
	if b0 != 1631 {
		goto bf
	}
	cA = 0
	b1 = cA
	cB = cA
	cC = cA
bg:
	jd = m.G1
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jd+302720+b1))))
	dM = je & 511
	dN = 0
	b2 = m.Env.PyUnicode_DecodeUTF8(m, bj+cB, dM, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	if b2 == dN {
		b3 = b2
		goto K
	}
	if uint32(cC) < 20 {
		b3 = b2
		goto K
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b3 = jf
K:
	if b3 != 0 {
		goto bh
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	d = 0
	e = 1
	goto a
bc:
	dJ = at + 2
	ja = m.G1
	dK = ja + 303152 + at
	dL = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	cw = dL & 255
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dK+1))))
	if dL <= -1 {
		goto bi
	}
	cx = dJ
	bY = bk
	cy = cw
L:
	cz = bY + 3
	if cz == 0 {
		goto bj
	}
	base.MemoryCopy(m, bj+aR, bj+(aR-(cy+bY))+-3, cz)
bj:
	bZ = cz + aR
	b0 = cx
	goto bd
bi:
	if !(base.I32_extend8_s(bk) < 0) {
		cx = dJ
		bY = bk & 31
		cy = bk<<2&384 + cw
		goto L
	}
	jb = m.G1
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+303152+at+2))))
	cx = at + 3
	bY = jc
	cy = bk<<7&16256 + cw
	goto L
M:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = iN
	e = iO
	goto a
bf:
	n9 = m.G1
	oa = m.G6
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	m.Env.PyErr_SetString(m, ob, n9+56996)
	a = m.M
	di = 1
	dj = 0
	iL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iL {
		d = dj
		e = di
		goto a
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iM
	if iM != 0 {
		d = dj
		e = di
		goto a
	}
	iN = dj
	iO = di
	goto M
bk:
	jh = m.G1
	O = bj + dQ
	dS = m.Env.PyBytes_FromStringAndSize(m, O, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[116]))) = dS
	if dS == 0 {
		goto d
	}
	ji = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, O+20, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[117]))) = dT
	if dT == 0 {
		goto d
	}
	jj = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, O+58, int32(85))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[118]))) = dU
	if dU == 0 {
		goto d
	}
	jk = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, O+143, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[119]))) = dV
	if dV == 0 {
		goto d
	}
	jl = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, O+162, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[120]))) = dW
	if dW == 0 {
		goto d
	}
	jm = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, O+177, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[121]))) = dX
	if dX == 0 {
		goto d
	}
	jn = m.G1
	dY = m.Env.PyBytes_FromStringAndSize(m, O+199, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[122]))) = dY
	if dY == 0 {
		goto d
	}
	jo = m.G1
	dZ = m.Env.PyBytes_FromStringAndSize(m, O+244, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[123]))) = dZ
	if dZ == 0 {
		goto d
	}
	jp = m.G1
	d0 = m.Env.PyBytes_FromStringAndSize(m, O+358, int32(79))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[124]))) = d0
	if d0 == 0 {
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto N
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	cD = 124
bl:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq+821588+cD)))
	js = m.Env.PyObject_Hash(m, jr)
	a = m.M
	if js == -1 {
		goto s
	}
	d3 = cD + 4
	if d3 != 592 {
		cD = d3
		goto bl
	}
	jt = m.Env.PyErr_Occurred(m)
	a = m.M
	if jt != 0 {
		goto e
	}
	ju = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ju
	d4 = 1
	bl = m.Env.PyTuple_Pack(m, d4, b)
	a = m.M
	if bl == 0 {
		goto bm
	}
	d5 = m.G1
	d6 = Fn3844(m, 0, d5+697104, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[125]))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d7 {
		d9 = d6
		goto bn
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = d8
	if d8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bo:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[125])))
	d9 = jw
bn:
	if d9 != 0 {
		goto O
	}
bm:
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		goto O
	}
	d = d4
	e = 1
	goto a
bh:
	jg = m.G1
	*(*int32)(unsafe.Add(a, uint32(jg+821588+b1+124))) = b3
	dQ = cB + dM
	dR = cC + 1
	if dR != 108 {
		b1 = b1 + 4
		cB = dQ
		cC = dR
		goto bg
	}
	goto bk
d:
	dg = 1
	dh = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iJ {
		d = dh
		e = dg
		goto a
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iK
	if iK == 0 {
		iN = dh
		iO = dg
		goto M
	}
	d = dh
	e = dg
	goto a
e:
	iI = 1
	d = iI
	e = iI
	goto a
O:
	jy = m.Env.PyErr_Occurred(m)
	a = m.M
	if jy != 0 {
		goto e
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[126])))
	if jA == 0 {
		goto bp
	}
	cE = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[109])))
	jC = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[127])))
	jD = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[128])))
	jE = m.Env.PyObject_SetAttr(m, jB, jC, jD)
	a = m.M
	if jE < 0 {
		goto e
	}
bp:
	cF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cF == 0 {
		goto e
	}
	jF = m.G1
	jG = m.Env.PyDict_GetItemString(m, cF, jF+56863)
	a = m.M
	if jG != 0 {
		goto bq
	}
	ea = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[109])))
	jI = m.Env.PyDict_SetItemString(m, cF, ea+56863, jH)
	a = m.M
	if jI < 0 {
		goto e
	}
bq:
	jJ = Fn3845(m)
	a = m.M
	if jJ < 0 {
		goto e
	}
	eb = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jK
	ec = 1
	ed = m.Env.PyTuple_FromArray(m, b+48, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[130]))) = ed
	if ed == 0 {
		d = ec
		e = 1
		goto a
	}
	jL = Fn3846(m)
	a = m.M
	if jL < 0 {
		goto e
	}
	jM = Fn3847(m)
	a = m.M
	if jM < 0 {
		goto e
	}
	ee = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jN
	cG = 0
	au = 1
	jO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[132])))
	av = Fn3848(m, jO, b+48, au, cG, cG)
	a = m.M
	if av == 0 {
		d = au
		e = 5
		goto a
	}
	ef = 5
	jP = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[131])))
	aS = Fn3849(m, av, eg)
	a = m.M
	if aS == 0 {
		aJ = ef
		aK = cG
		aL = av
		goto l
	}
	eh = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[110])))
	jS = m.Env.PyDict_SetItem(m, jR, eg, aS)
	a = m.M
	if jS < eh {
		u = aS
		v = ef
		w = eh
		x = av
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		goto P
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	ek = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = el
	if el != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	b4 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jV
	cH = 0
	jW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[136])))
	z = Fn3848(m, jW, b+48, 3, cH, cH)
	a = m.M
	if z != 0 {
		goto br
	}
	d = au
	e = 6
	goto a
n:
	if aQ == 0 {
		goto t
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iA {
		goto t
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iB
	if iB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	if aP == 0 {
		goto u
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iC {
		goto u
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iD
	if iD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	if aN == 0 {
		goto v
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iE {
		goto v
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iF
	if iF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if aO == 0 {
		d = au
		e = aM
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iG {
		d = au
		e = aM
		goto a
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iH
	if iH != 0 {
		d = au
		e = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = au
	e = aM
	goto a
w:
	iy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iy {
		aM = bQ
		aN = bR
		aO = bS
		aP = bT
		aQ = bU
		goto n
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iz
	if iz != 0 {
		aM = bQ
		aN = bR
		aO = bS
		aP = bT
		aQ = bU
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	aM = bQ
	aN = bR
	aO = bS
	aP = bT
	aQ = bU
	goto n
o:
	if bP == 0 {
		aM = bK
		aN = bL
		aO = bM
		aP = bN
		aQ = bO
		goto n
	}
	bQ = bK
	bR = bL
	bS = bM
	bT = bN
	bU = bO
	bV = bP
	goto w
R:
	iw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iw {
		bK = ci
		bL = cj
		bM = ck
		bN = cl
		bO = cm
		bP = cn
		goto o
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ix
	if ix != 0 {
		bK = ci
		bL = cj
		bM = ck
		bN = cl
		bO = cm
		bP = cn
		goto o
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	bK = ci
	bL = cj
	bM = ck
	bN = cl
	bO = cm
	bP = cn
	goto o
i:
	iu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iu {
		goto S
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iv
	if iv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	if ad == 0 {
		bK = ae
		bL = af
		bM = ag
		bN = ah
		bO = ai
		bP = aj
		goto o
	}
	ch = ad
	ci = ae
	cj = af
	ck = ag
	cl = ah
	cm = ai
	cn = aj
	goto R
T:
	it = 0
	ad = it
	ae = in
	af = io
	ag = ip
	ah = iq
	N = ir
	ai = is
	aj = it
	goto i
l:
	df = 0
	in = aJ
	io = df
	ip = aK
	iq = df
	ir = aL
	is = df
	goto T
c:
	cg = 0
	ad = u
	ae = v
	af = cg
	ag = w
	ah = cg
	N = x
	ai = cg
	aj = cg
	goto i
br:
	cI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[135])))
	en = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[134])))
	aT = 6
	eo = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[133])))
	aU = Fn3849(m, z, eo)
	a = m.M
	if aU == 0 {
		aJ = aT
		aK = cH
		aL = z
		goto l
	}
	ep = 0
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[110])))
	jZ = m.Env.PyDict_SetItem(m, jY, eo, aU)
	a = m.M
	if jZ < ep {
		u = aU
		v = aT
		w = ep
		x = z
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eq {
		goto U
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = er
	if er != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	aV = Fn3849(m, z, en)
	a = m.M
	if aV == 0 {
		ab = aT
		ac = z
		goto f
	}
	es = 0
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[110])))
	j2 = m.Env.PyDict_SetItem(m, j1, en, aV)
	a = m.M
	if j2 < es {
		u = aV
		v = aT
		w = es
		x = z
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	aW = Fn3849(m, z, em)
	a = m.M
	if aW == 0 {
		ab = aT
		ac = z
		goto f
	}
	ev = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[110])))
	j5 = m.Env.PyDict_SetItem(m, j4, em, aW)
	a = m.M
	if j5 < ev {
		u = aW
		v = aT
		w = ev
		x = z
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
W:
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto X
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	eA = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j6
	cJ = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[138])))
	aw = Fn3848(m, j7, b+48, 1, cJ, cJ)
	a = m.M
	if aw != 0 {
		goto bs
	}
	d = 1
	e = 8
	goto a
f:
	aJ = ab
	aK = 0
	aL = ac
	goto l
bs:
	eB = 8
	j8 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[137])))
	aX = Fn3849(m, aw, eC)
	a = m.M
	if aX == 0 {
		aJ = eB
		aK = cJ
		aL = aw
		goto l
	}
	eD = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[110])))
	kb = m.Env.PyDict_SetItem(m, ka, eC, aX)
	a = m.M
	if kb < eD {
		u = aX
		v = eB
		w = eD
		x = aw
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eE {
		goto Y
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eF
	if eF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	eG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eG {
		goto Z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eH
	if eH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Z:
	b5 = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[141])))
	eI = 2
	kf = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[142])))
	H = Fn3848(m, ke, b+48, eI, kf, eI)
	a = m.M
	if H == 0 {
		d = 1
		e = 10
		goto a
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[140])))
	b6 = 10
	eL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[139])))
	aY = Fn3849(m, H, eL)
	a = m.M
	if aY == 0 {
		ab = b6
		ac = H
		goto f
	}
	eM = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[110])))
	ki = m.Env.PyDict_SetItem(m, kh, eL, aY)
	a = m.M
	if ki < eM {
		u = aY
		v = b6
		w = eM
		x = H
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eN {
		goto aa
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eO
	if eO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aa:
	aZ = Fn3849(m, H, eK)
	a = m.M
	if aZ == 0 {
		ab = b6
		ac = H
		goto f
	}
	eP = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[110])))
	kl = m.Env.PyDict_SetItem(m, kk, eK, aZ)
	a = m.M
	if kl < eP {
		u = aZ
		v = b6
		w = eP
		x = H
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eQ {
		goto ab
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eR
	if eR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ab:
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[133])))
	I = Fn3850(m, kn)
	a = m.M
	if I == 0 {
		d = 1
		e = 12
		goto a
	}
	ko = m.G12
	if I == ko {
		goto ad
	}
	kp = m.G11
	if I == kp {
		goto ad
	}
	kq = m.G5
	if I != kq {
		goto bt
	}
ad:
	kr = m.G12
	eW = base.B2i32(I == kr)
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto ae
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	if eW == 0 {
		goto p
	}
	b7 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[145])))
	eZ = 2
	kv = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[146])))
	J = Fn3848(m, ku, b+48, eZ, kv, eZ)
	a = m.M
	if J != 0 {
		goto bv
	}
	d = 1
	e = 13
	goto a
bt:
	eU = 0
	eV = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if eU <= eV {
		eW = eV
		goto bu
	}
	aJ = 12
	aK = eU
	aL = I
	goto l
q:
	de = 0
	ad = cb
	ae = cc
	af = de
	ag = cd
	ah = de
	N = ce
	ai = de
	aj = cf
	goto i
x:
	dd = 0
	bQ = da
	bR = dd
	bS = db
	bT = dd
	bU = dd
	bV = dc
	goto w
y:
	im = 0
	ch = c5
	ci = c6
	cj = im
	ck = im
	cl = c7
	cm = c8
	cn = c9
	goto R
z:
	c5 = c1
	c6 = c2
	c7 = 0
	c8 = c3
	c9 = c4
	goto y
af:
	c1 = ik
	c2 = 19
	c3 = 0
	c4 = il
	goto z
ag:
	ij = 0
	bQ = ie
	bR = ij
	bS = ig
	bT = ij
	bU = ih
	bV = ii
	goto w
r:
	cb = s
	cc = ca
	cd = 0
	ce = h
	cf = p
	goto q
g:
	id = 0
	ad = s
	ae = Y
	af = id
	ag = Z
	ah = id
	N = h
	ai = aa
	aj = p
	goto i
b:
	ic = 0
	ad = i
	ae = j
	af = ic
	ag = k
	ah = l
	N = n
	ai = ic
	aj = o
	goto i
j:
	ib = 0
	ad = ib
	ae = an
	af = ao
	ag = ap
	ah = aq
	N = ar
	ai = ib
	aj = as
	goto i
p:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[140])))
	be = Fn3850(m, li)
	a = m.M
	if be != 0 {
		goto bw
	}
	d = 1
	e = 22
	goto a
bv:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[144])))
	b8 = 13
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[143])))
	a0 = Fn3849(m, J, e2)
	a = m.M
	if a0 == 0 {
		ab = b8
		ac = J
		goto f
	}
	e3 = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[110])))
	ky = m.Env.PyDict_SetItem(m, kx, e2, a0)
	a = m.M
	if ky < e3 {
		u = a0
		v = b8
		w = e3
		x = J
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e4 {
		goto ah
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e5
	if e5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	a1 = Fn3849(m, J, e1)
	a = m.M
	if a1 == 0 {
		ab = b8
		ac = J
		goto f
	}
	e6 = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[110])))
	kB = m.Env.PyDict_SetItem(m, kA, e1, a1)
	a = m.M
	if kB < e6 {
		u = a1
		v = b8
		w = e6
		x = J
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ai:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aj
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	cK = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[148])))
	fb = 1
	kE = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[149])))
	ax = Fn3848(m, kD, b+48, fb, kE, fb)
	a = m.M
	if ax == 0 {
		d = 1
		e = 14
		goto a
	}
	fc = 14
	kF = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[147])))
	a2 = Fn3849(m, ax, fd)
	a = m.M
	if a2 == 0 {
		ab = fc
		ac = ax
		goto f
	}
	fe = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[110])))
	kI = m.Env.PyDict_SetItem(m, kH, fd, a2)
	a = m.M
	if kI < fe {
		u = a2
		v = fc
		w = fe
		x = ax
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	cL = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[151])))
	fj = 1
	kL = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[152])))
	ay = Fn3848(m, kK, b+48, fj, kL, fj)
	a = m.M
	if ay == 0 {
		d = 1
		e = 15
		goto a
	}
	fk = 15
	kM = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[150])))
	a3 = Fn3849(m, ay, fl)
	a = m.M
	if a3 == 0 {
		ab = fk
		ac = ay
		goto f
	}
	fm = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[110])))
	kP = m.Env.PyDict_SetItem(m, kO, fl, a3)
	a = m.M
	if kP < fm {
		u = a3
		v = fk
		w = fm
		x = ay
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fn {
		goto am
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fo
	if fo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
am:
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto an
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
an:
	cM = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[154])))
	fr = 1
	kS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[155])))
	az = Fn3848(m, kR, b+48, fr, kS, fr)
	a = m.M
	if az == 0 {
		d = 1
		e = 16
		goto a
	}
	fs = 16
	kT = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[153])))
	a4 = Fn3849(m, az, ft)
	a = m.M
	if a4 == 0 {
		ab = fs
		ac = az
		goto f
	}
	fu = 0
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[110])))
	kW = m.Env.PyDict_SetItem(m, kV, ft, a4)
	a = m.M
	if kW < fu {
		u = a4
		v = fs
		w = fu
		x = az
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fv {
		goto ao
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fw
	if fw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ao:
	fx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fx {
		goto ap
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fy
	if fy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ap:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[131])))
	B = Fn3850(m, kY)
	a = m.M
	if B == 0 {
		d = 1
		e = 18
		goto a
	}
	aA = 0
	a5 = 18
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[147])))
	aB = Fn3850(m, k0)
	a = m.M
	if aB == aA {
		aJ = a5
		aK = aA
		aL = B
		goto l
	}
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[140])))
	a6 = Fn3850(m, k2)
	a = m.M
	if a6 == 0 {
		u = aB
		v = a5
		w = aA
		x = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = Fn3851(m, b+48, 2)
	a = m.M
	if aC == 0 {
		cb = aB
		cc = a5
		cd = aA
		ce = B
		cf = a6
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fz {
		goto aq
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fA
	if fA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	fB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fB {
		goto ar
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fC
	if fC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ar:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[144])))
	a7 = Fn3850(m, k4)
	a = m.M
	if a7 == 0 {
		fD = 0
		in = a5
		io = fD
		ip = aA
		iq = fD
		ir = B
		is = aC
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	a8 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a8 == 0 {
		cN = 0
		ad = cN
		ae = a5
		af = cN
		ag = aA
		ah = cN
		N = B
		ai = aC
		aj = a7
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fE {
		goto as
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fF
	if fF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
as:
	fG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fG {
		goto at
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fH
	if fH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
at:
	a9 = Fn3852(m, B, a8)
	a = m.M
	if a9 == 0 {
		u = a8
		v = a5
		w = aA
		x = B
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fI {
		goto au
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fJ
	if fJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	fK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fK {
		goto av
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fL
	if fL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
av:
	cO = 0
	fM = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[110])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[156])))
	k7 = m.Env.PyDict_SetItem(m, k5, k6, a9)
	a = m.M
	if !(cO <= k7) {
		da = 18
		db = cO
		dc = a9
		goto x
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fN {
		goto aw
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fO
	if fO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aw:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[131])))
	K = Fn3850(m, k9)
	a = m.M
	if K == 0 {
		d = 1
		e = 19
		goto a
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[147])))
	ba = Fn3850(m, lb)
	a = m.M
	if ba == 0 {
		da = 19
		db = cO
		dc = K
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	aD = Fn3851(m, b+48, 1)
	a = m.M
	if aD == 0 {
		ik = ba
		il = K
		goto af
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fP {
		goto ax
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fQ
	if fQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ax:
	fR = 0
	fS = 19
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[144])))
	bb = Fn3850(m, ld)
	a = m.M
	if bb == 0 {
		fT = 0
		an = fS
		ao = fT
		ap = fR
		aq = fT
		ar = aD
		as = K
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	bc = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bc == 0 {
		cb = bb
		cc = fS
		cd = fR
		ce = aD
		cf = K
		goto q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fU {
		goto ay
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fV
	if fV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	fW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fW {
		goto az
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fX
	if fX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
az:
	bd = Fn3852(m, K, bc)
	a = m.M
	if bd == 0 {
		ie = 19
		ig = 0
		ih = bc
		ii = K
		goto ag
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aA
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	f0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f0 {
		goto aB
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f1
	if f1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aB:
	f2 = 0
	f3 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[110])))
	lf = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[157])))
	lg = m.Env.PyDict_SetItem(m, le, lf, bd)
	a = m.M
	if lg < f2 {
		ik = bd
		il = f2
		goto af
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f5
	if f5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto p
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	f6 = 22
	f7 = 0
	q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if q == 0 {
		f8 = 0
		c5 = be
		c6 = f6
		c7 = f7
		c8 = f8
		c9 = f8
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f9 {
		goto aC
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ga
	if ga != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aC:
	gb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gb {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gb + 1
bx:
	p = Fn3853(m, q)
	a = m.M
	if p == 0 {
		c5 = q
		c6 = f6
		c7 = f7
		c8 = q
		c9 = 0
		goto y
	}
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gc {
		goto aD
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gd
	if gd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	s = Fn3854(m, p)
	a = m.M
	if s == 0 {
		ie = 22
		ig = 0
		ih = q
		ii = p
		goto ag
	}
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[158])))
	lj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[159])))
	lk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[160])))
	h = Fn3855(m, s, p, ge, ge, lj, lk)
	a = m.M
	if h == 0 {
		c1 = s
		c2 = 22
		c3 = q
		c4 = p
		goto z
	}
	if p == q {
		goto by
	}
	gf = 0
	ll = m.G1
	lm = m.Env.PyDict_SetItemString(m, h, ll+79956, q)
	a = m.M
	if !(gf <= lm) {
		Y = 22
		Z = gf
		aa = q
		goto g
	}
by:
	gg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gg {
		goto aE
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gh
	if gh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aE:
	bf = 32
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		ca = bf
		goto r
	}
	gi = 0
	gj = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[161])))
	lo = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[143])))
	lp = m.Env.PyDict_SetItem(m, A, ln, lo)
	a = m.M
	if lp < gi {
		Y = bf
		Z = gi
		aa = A
		goto g
	}
	gk = 0
	gl = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[162])))
	lr = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[163])))
	ls = m.Env.PyDict_SetItem(m, A, lq, lr)
	a = m.M
	if ls < gk {
		Y = bf
		Z = gk
		aa = A
		goto g
	}
	cQ = 0
	gm = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[164])))
	lu = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[165])))
	lv = m.Env.PyDict_SetItem(m, A, lt, lu)
	a = m.M
	if lv < cQ {
		Y = bf
		Z = cQ
		aa = A
		goto g
	}
	bm = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[166])))
	lx = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[159])))
	ly = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[110])))
	lz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[167])))
	P = Fn3856(m, bm+696960, lw, lx, ly, lz)
	a = m.M
	if P == 0 {
		Y = bf
		Z = cQ
		aa = A
		goto g
	}
	lA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = A
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn + 1
	if bn == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	lB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lC = m.G10
	lD = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[168])))
	if lB != lC {
		goto bz
	}
	lE = m.Env.PyDict_SetItem(m, h, gn, P)
	a = m.M
	gp = lE
bA:
	gq = 0
	if gp < gq {
		i = s
		j = bf
		k = gq
		l = P
		n = h
		o = p
		goto b
	}
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gr {
		goto aF
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	if gs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aF:
	bo = 37
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		ca = bo
		goto r
	}
	gt = 0
	gu = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[137])))
	lH = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[147])))
	lI = m.Env.PyDict_SetItem(m, C, lG, lH)
	a = m.M
	if lI < gt {
		i = s
		j = bo
		k = gt
		l = C
		n = h
		o = p
		goto b
	}
	cR = 0
	gv = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[164])))
	lK = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[144])))
	lL = m.Env.PyDict_SetItem(m, C, lJ, lK)
	a = m.M
	if lL < cR {
		i = s
		j = bo
		k = cR
		l = C
		n = h
		o = p
		goto b
	}
	bp = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[169])))
	lN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[159])))
	lO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[110])))
	lP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[170])))
	Q = Fn3856(m, bp+696976, lM, lN, lO, lP)
	a = m.M
	if Q == 0 {
		i = s
		j = bo
		k = cR
		l = C
		n = h
		o = p
		goto b
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = C
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq + 1
	if bq == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	lR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lS = m.G10
	lT = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[171])))
	if lR != lS {
		goto bB
	}
	lU = m.Env.PyDict_SetItem(m, h, gw, Q)
	a = m.M
	gx = lU
bC:
	gy = 0
	if gx < gy {
		Y = bo
		Z = gy
		aa = Q
		goto g
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gz {
		goto aG
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA
	if gA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	br = 40
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ca = br
		goto r
	}
	gB = 0
	gC = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[172])))
	lX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[144])))
	lY = m.Env.PyDict_SetItem(m, D, lW, lX)
	a = m.M
	if lY < gB {
		Y = br
		Z = gB
		aa = D
		goto g
	}
	cS = 0
	gD = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[164])))
	l1 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[144])))
	l2 = m.Env.PyDict_SetItem(m, D, lZ, l1)
	a = m.M
	if l2 < cS {
		Y = br
		Z = cS
		aa = D
		goto g
	}
	bs = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[173])))
	l4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[159])))
	l5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[110])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[174])))
	R = Fn3856(m, bs+696992, l3, l4, l5, l6)
	a = m.M
	if R == 0 {
		Y = br
		Z = cS
		aa = D
		goto g
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = D
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	if bt == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	l8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l9 = m.G10
	ma = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[175])))
	if l8 != l9 {
		goto bD
	}
	mb = m.Env.PyDict_SetItem(m, h, gE, R)
	a = m.M
	gF = mb
bE:
	gG = 0
	if gF < gG {
		i = s
		j = br
		k = gG
		l = R
		n = h
		o = p
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gH {
		goto aH
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gI
	if gI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	gJ = 22
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[158])))
	aE = Fn3857(m, s, me, p, h)
	a = m.M
	if aE == 0 {
		ca = gJ
		goto r
	}
	mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	gK = 0
	gL = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[110])))
	mh = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[158])))
	mi = m.Env.PyDict_SetItem(m, mg, mh, aE)
	a = m.M
	if mi < gK {
		i = s
		j = gJ
		k = gK
		l = aE
		n = h
		o = p
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gM {
		goto aI
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gN
	if gN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aI:
	gO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gO {
		goto aJ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gP
	if gP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	gQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gQ {
		goto aK
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gR
	if gR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	gS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gS {
		goto aL
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gT
	if gT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[139])))
	bg = Fn3850(m, mk)
	a = m.M
	if bg != 0 {
		goto bF
	}
	d = 1
	e = 66
	goto a
bz:
	lF = m.Env.PyObject_SetItem(m, h, gn, P)
	a = m.M
	gp = lF
	goto bA
bB:
	lV = m.Env.PyObject_SetItem(m, h, gw, Q)
	a = m.M
	gx = lV
	goto bC
bD:
	mc = m.Env.PyObject_SetItem(m, h, gE, R)
	a = m.M
	gF = mc
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	r = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if r == 0 {
		da = 66
		db = 0
		dc = bg
		goto x
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gU {
		goto aM
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gV
	if gV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aM:
	gW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gW {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gW + 1
bG:
	f = Fn3853(m, r)
	a = m.M
	if f == 0 {
		c1 = r
		c2 = 66
		c3 = 0
		c4 = r
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gX {
		goto aN
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	if gY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aN:
	gZ = 0
	g = Fn3854(m, f)
	a = m.M
	if g == 0 {
		u = r
		v = 66
		w = gZ
		x = f
		goto c
	}
	cT = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[176])))
	ml = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[159])))
	mm = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[177])))
	c = Fn3855(m, g, f, g0, g0, ml, mm)
	a = m.M
	if c == 0 {
		cb = r
		cc = 66
		cd = gZ
		ce = f
		cf = g
		goto q
	}
	if f == r {
		goto bH
	}
	g1 = 0
	mn = m.G1
	mo = m.Env.PyDict_SetItemString(m, c, mn+79956, r)
	a = m.M
	if !(g1 <= mo) {
		i = r
		j = 66
		k = g1
		l = c
		n = f
		o = g
		goto b
	}
bH:
	g2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g2 {
		goto aO
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g3
	if g3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	aF = 73
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		bi = aF
		goto m
	}
	g4 = 0
	g5 = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[178])))
	mq = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[179])))
	mr = m.Env.PyDict_SetItem(m, t, mp, mq)
	a = m.M
	if mr < g4 {
		i = t
		j = aF
		k = g4
		l = c
		n = f
		o = g
		goto b
	}
	g6 = 0
	g7 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[180])))
	mt = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[150])))
	mu = m.Env.PyDict_SetItem(m, t, ms, mt)
	a = m.M
	if mu < g6 {
		i = t
		j = aF
		k = g6
		l = c
		n = f
		o = g
		goto b
	}
	g8 = 0
	g9 = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[181])))
	mw = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[182])))
	mx = m.Env.PyDict_SetItem(m, t, mv, mw)
	a = m.M
	if mx < g8 {
		i = t
		j = aF
		k = g8
		l = c
		n = f
		o = g
		goto b
	}
	cU = 0
	ha = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[164])))
	mz = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[165])))
	mA = m.Env.PyDict_SetItem(m, t, my, mz)
	a = m.M
	if mA < cU {
		i = t
		j = aF
		k = cU
		l = c
		n = f
		o = g
		goto b
	}
	bu = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[183])))
	mC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[159])))
	mD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[110])))
	mE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[184])))
	L = Fn3856(m, bu+697008, mB, mC, mD, mE)
	a = m.M
	if L == 0 {
		i = t
		j = aF
		k = cU
		l = c
		n = f
		o = g
		goto b
	}
	mF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	mG = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = cV
	hb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hb + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = t
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bv + 1
	if bv == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mI = m.G10
	mJ = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[168])))
	if mH != mI {
		goto bJ
	}
	mK = m.Env.PyDict_SetItem(m, c, hc, L)
	a = m.M
	hd = mK
bK:
	he = 0
	if hd < he {
		ak = aF
		al = he
		am = L
		goto k
	}
	hf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hf {
		goto aP
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hg
	if hg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	bw = 83
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bi = bw
		goto m
	}
	hh = 0
	hi = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[185])))
	mN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[134])))
	mO = m.Env.PyDict_SetItem(m, E, mM, mN)
	a = m.M
	if mO < hh {
		ak = bw
		al = hh
		am = E
		goto k
	}
	cW = 0
	hj = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[164])))
	mQ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[186])))
	mR = m.Env.PyDict_SetItem(m, E, mP, mQ)
	a = m.M
	if mR < cW {
		ak = bw
		al = cW
		am = E
		goto k
	}
	bx = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[187])))
	mT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[159])))
	mU = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[110])))
	mV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[188])))
	S = Fn3856(m, bx+697024, mS, mT, mU, mV)
	a = m.M
	if S == 0 {
		ak = bw
		al = cW
		am = E
		goto k
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = E
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
	if by == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	mX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mY = m.G10
	mZ = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[171])))
	if mX != mY {
		goto bL
	}
	m0 = m.Env.PyDict_SetItem(m, c, hk, S)
	a = m.M
	hl = m0
bM:
	hm = 0
	if hl < hm {
		i = S
		j = bw
		k = hm
		l = c
		n = f
		o = g
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hn {
		goto aQ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ho
	if ho != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aQ:
	b9 = 93
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		bi = b9
		goto m
	}
	cX = 0
	hp = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[164])))
	m3 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[153])))
	m4 = m.Env.PyDict_SetItem(m, T, m2, m3)
	a = m.M
	if m4 < cX {
		i = T
		j = b9
		k = cX
		l = c
		n = f
		o = g
		goto b
	}
	bz = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[189])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[159])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[110])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[190])))
	U = Fn3856(m, bz+697040, m5, m6, m7, m8)
	a = m.M
	if U == 0 {
		i = T
		j = b9
		k = cX
		l = c
		n = f
		o = g
		goto b
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = T
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bA + 1
	if bA == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nb = m.G10
	nc = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[191])))
	if na != nb {
		goto bN
	}
	nd = m.Env.PyDict_SetItem(m, c, hq, U)
	a = m.M
	hr = nd
bO:
	hs = 0
	if hr < hs {
		ak = b9
		al = hs
		am = U
		goto k
	}
	ht = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ht {
		goto aR
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hu
	if hu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	bB = 96
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		bi = bB
		goto m
	}
	hv = 0
	hw = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[185])))
	ng = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[134])))
	nh = m.Env.PyDict_SetItem(m, F, nf, ng)
	a = m.M
	if nh < hv {
		ak = bB
		al = hv
		am = F
		goto k
	}
	cY = 0
	hx = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[164])))
	nj = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[186])))
	nk = m.Env.PyDict_SetItem(m, F, ni, nj)
	a = m.M
	if nk < cY {
		ak = bB
		al = cY
		am = F
		goto k
	}
	bC = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[192])))
	nm = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[159])))
	nn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[110])))
	no = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[193])))
	V = Fn3856(m, bC+697056, nl, nm, nn, no)
	a = m.M
	if V == 0 {
		ak = bB
		al = cY
		am = F
		goto k
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = F
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bD + 1
	if bD == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nr = m.G10
	ns = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[180])))
	if nq != nr {
		goto bP
	}
	nt = m.Env.PyDict_SetItem(m, c, hy, V)
	a = m.M
	hz = nt
bQ:
	hA = 0
	if hz < hA {
		i = V
		j = bB
		k = hA
		l = c
		n = f
		o = g
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hB {
		goto aS
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hC
	if hC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	bE = 99
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		bi = bE
		goto m
	}
	cZ = 0
	hD = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[164])))
	nw = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[194])))
	nx = m.Env.PyDict_SetItem(m, W, nv, nw)
	a = m.M
	if nx < cZ {
		an = bE
		ao = W
		ap = cZ
		aq = c
		ar = f
		as = g
		goto j
	}
	bF = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[195])))
	nz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[159])))
	nA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[110])))
	nB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[196])))
	aG = Fn3856(m, bF+697072, ny, nz, nA, nB)
	a = m.M
	if aG == 0 {
		an = bE
		ao = W
		ap = cZ
		aq = c
		ar = f
		as = g
		goto j
	}
	nC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = W
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG + 1
	if bG == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hE
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = Fn3858(m, nE, b+52, -2147483647)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hF {
		goto aT
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hG
	if hG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	if aH != 0 {
		goto bR
	}
	an = bE
	ao = 0
	ap = hE
	aq = c
	ar = f
	as = g
	goto j
m:
	ia = 0
	an = bi
	ao = ia
	ap = ia
	aq = c
	ar = f
	as = g
	goto j
bJ:
	mL = m.Env.PyObject_SetItem(m, c, hc, L)
	a = m.M
	hd = mL
	goto bK
k:
	h9 = 0
	ad = h9
	ae = ak
	af = h9
	ag = al
	ah = c
	N = f
	ai = am
	aj = g
	goto i
bL:
	m1 = m.Env.PyObject_SetItem(m, c, hk, S)
	a = m.M
	hl = m1
	goto bM
bN:
	ne = m.Env.PyObject_SetItem(m, c, hq, U)
	a = m.M
	hr = ne
	goto bO
bP:
	nu = m.Env.PyObject_SetItem(m, c, hy, V)
	a = m.M
	hz = nu
	goto bQ
bR:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G10
	nH = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[198])))
	if nF != nG {
		goto bS
	}
	nI = m.Env.PyDict_SetItem(m, c, hH, aH)
	a = m.M
	hI = nI
bT:
	hJ = 0
	if hI < hJ {
		i = aH
		j = bE
		k = hJ
		l = c
		n = f
		o = g
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hK {
		goto aU
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hL
	if hL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	bH = 103
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		bi = bH
		goto m
	}
	hM = 0
	hN = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[199])))
	nL = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[186])))
	nM = m.Env.PyDict_SetItem(m, G, nK, nL)
	a = m.M
	if nM < hM {
		i = G
		j = bH
		k = hM
		l = c
		n = f
		o = g
		goto b
	}
	c0 = 0
	hO = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[164])))
	nO = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[186])))
	nP = m.Env.PyDict_SetItem(m, G, nN, nO)
	a = m.M
	if nP < c0 {
		i = G
		j = bH
		k = c0
		l = c
		n = f
		o = g
		goto b
	}
	bI = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[200])))
	nR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[159])))
	nS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[110])))
	nT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[201])))
	X = Fn3856(m, bI+697088, nQ, nR, nS, nT)
	a = m.M
	if X == 0 {
		i = G
		j = bH
		k = c0
		l = c
		n = f
		o = g
		goto b
	}
	nU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = G
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ + 1
	if bJ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nW = m.G10
	nX = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[175])))
	if nV != nW {
		goto bU
	}
	nY = m.Env.PyDict_SetItem(m, c, hP, X)
	a = m.M
	hQ = nY
bV:
	hR = 0
	if hR <= hQ {
		goto bW
	}
	an = bH
	ao = hR
	ap = X
	aq = c
	ar = f
	as = g
	goto j
bS:
	nJ = m.Env.PyObject_SetItem(m, c, hH, aH)
	a = m.M
	hI = nJ
	goto bT
bU:
	nZ = m.Env.PyObject_SetItem(m, c, hP, X)
	a = m.M
	hQ = nZ
	goto bV
bW:
	hS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hS {
		goto aV
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hT
	if hT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aV:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[176])))
	aI = Fn3857(m, g, n1, f, c)
	a = m.M
	if aI == 0 {
		hU = 0
		an = 66
		ao = hU
		ap = hU
		aq = c
		ar = f
		as = g
		goto j
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	hV = 0
	hW = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[110])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[176])))
	n5 = m.Env.PyDict_SetItem(m, n3, n4, aI)
	a = m.M
	if !(hV <= n5) {
		an = 66
		ao = hV
		ap = aI
		aq = c
		ar = f
		as = g
		goto j
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hX {
		goto aW
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hY
	if hY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hZ {
		goto aX
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h0
	if h0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	h1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h1 {
		goto aY
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h2
	if h2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aY:
	h3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h3 {
		goto aZ
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h4
	if h4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aZ:
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		goto e
	}
	h5 = 0
	h6 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[110])))
	n7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[202])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, bh)
	a = m.M
	if !(h5 <= n8) {
		aJ = 1
		aK = h5
		aL = bh
		goto l
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < h7 {
		goto h
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h8
	if h8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto h
a4:
	og = m.Env.PyErr_Occurred(m)
	a = m.M
	if og != 0 {
		goto h
	}
	oh = m.G1
	oi = m.G3
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	m.Env.PyErr_SetString(m, oj, oh+56858)
	a = m.M
	goto h
a6:
	iT = 0
	goto a7
}
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fm, b, bR, fn, aG, bS, a5, bT, a6, bU, fo, fp, a7, bV, a8, bW int32
	var aH, fq, fr, fs, ft, fu, bX, a9, ba, bY, fv, bZ, b0, bb, K, L int32
	var fw, fx, fy, fz, b1, c, d, aI, bc, bd, b2, b3, fA, be, fB, ac int32
	var b4, b5, fC, fD, fE, b6, n, fF, fG, bf, bg, b7, b8, b9, ca, N int32
	var ad, cb, cc, fH, cd, ce, cf, cg, ch, ae, af, fI, fJ, ci, cj, ck int32
	var cl, cm, cn, ag, co, j, cp, fK, fL, cq, cr, aJ, cs, bh, fM, ct int32
	var O, bi, h, fN, fO, cu, P, fP, bj, cv, bk, cw, bl, cx, fQ, bm int32
	var bn, cy, cz, cA, fR, fS, fT, bo, cB, cC, cD, cE, cF, ah, cG, cH int32
	var cI, fU, fV, H, cJ, cK, fW, bp, fX, fY, cL, cM, bq, cN, fZ, cO int32
	var f0, f1, f2, f3, f4, cP, f5, cQ, cR, cS, cT, I, cU, cV, f6, f7 int32
	var br, bs, cW, cX, f8, aK, aL, ai, bt, bu, k, cY, cZ, c0, i, o int32
	var p, f9, e, c1, c2, c3, q, c4, c5, ga, aj, gb, gc, bv, gd, ge int32
	var gf, gg, c6, c7, c8, r, gh, gi, gj, gk, gl, bw, c9, da, db, dc int32
	var gm, gn, dd, de, gp, bx, gq, ak, df, gr, al, gs, gt, dg, gu, gv int32
	var gw, dh, by, bz, gx, gy, gz, gA, di, s, gB, gC, gD, gE, gF, bA int32
	var dj, dk, dl, dm, dn, do, gG, gH, dp, gI, gJ, gK, f, aM, gL, dq int32
	var gM, gN, gO, dr, gP, gQ, ds, gR, dt, du, dv, J, dw, dx, gS, gT int32
	var bB, bC, dy, dz, gU, aN, aO, am, bD, bE, dA, gV, gW, Q, dB, dC int32
	var dD, dE, gX, dF, dG, R, dH, dI, dJ, dK, S, t, u, gY, an, dL int32
	var dM, ao, dN, dO, dP, dQ, gZ, bF, g0, ap, dR, dS, g1, g2, g3, dT int32
	var v, g4, g5, bG, bH, dU, dV, dW, dX, aq, dY, T, dZ, ar, d0, d1 int32
	var d2, d3, d4, as, g6, g7, d5, U, d6, d7, d8, d9, ea, g8, g9, V int32
	var eb, ec, ed, ha, hb, ee, ef, eg, eh, ei, ej, ek, hc, hd, aP, he int32
	var el, em, bI, bJ, at, au, en, eo, ep, eq, er, es, w, x, y, hf int32
	var hg, aQ, bK, et, eu, ev, ew, av, ex, W, ey, aw, ez, eA, eB, eC int32
	var aR, bL, hh, hi, X, eD, eE, eF, eG, eH, hj, hk, hl, eI, eJ, bM int32
	var aS, aT, eK, Y, Z, aU, bN, bO, eL, eM, aa, ab, eN, eO, eP, eQ int32
	var eR, eS, z, A, B, C, D, E, eT, eU, bP, aV, aW, bQ, ax, ay int32
	var F, G, az, aX, eV, eW, aY, eX, eY, eZ, e0, e1, e2, aZ, e3, e4 int32
	var e5, aA, aB, aC, e6, e7, e8, e9, fa, fb, fc, l, g, a0, fd, fe int32
	var a1, ff, fg, aD, a2, hm, hn, ho, a3, fh, fi, a4, fj, fk, fl, aE int32
	var aF int32
	var hp int64
	_, _, _, _ = fs, f2, gO, ho
	fm = m.G0
	b = fm - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bR = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fn
	hp = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hp
	if l3 == 0 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto h
	}
	if aG == 0 {
		goto S
	}
	bS = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto T
	case 2:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 64554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 21106
	fq = m.G13
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aH+104387, b+32)
	a = m.M
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a4 == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fj {
		goto t
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fk
	if fk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	fl = m.G1
	Fn5516(m, fl+64511, 200, fl+2659)
	a = m.M
	aE = 0
	aF = b
j:
	m.G0 = aF + 144
	return aE
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a3 == 0 {
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fh {
		goto i
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fi
	if fi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2 + 64554
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2 + 21106
	hm = m.G13
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, a2+104387, b+64)
	a = m.M
	goto h
aR:
	aD = K + 2
	goto g
aS:
	aD = K + 3
	goto g
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+84))
	if bd&268435456 == aI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
aU:
	b3 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[205])))
	be = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[206])))
	fB = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fA, be, fB)
	a = m.M
	if ac == 0 {
		goto aV
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		n = ac
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4 + 1
	n = ac
U:
	fF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = m.G22
	if fF == fG {
		goto aW
	}
	N = 0
	ad = n
	cb = b + 100
	cc = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	fH = Fn5509(m, ad, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fH
	if N == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	ch = 206
	ae = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ae == 0 {
		bP = ch
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[207])))
	ci = 0
	cj = m.Env.PyObject_VectorcallMethod(m, fJ, b+96, int32(-2147483646), ci)
	a = m.M
	if af == ci {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	if cj != 0 {
		l = cj
		g = b
		goto b
	}
	ax = ag
	ay = ag
	F = ag
	G = ag
	az = ch
l:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX == 0 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eV {
		goto x
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eW
	if eW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aY == 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eX {
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eY
	if eY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if F == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ == 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto B
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	e5 = m.G1
	Fn5516(m, e5+64511, az, e5+2659)
	a = m.M
	aA = 0
	aB = ax
	aC = ay
aY:
	if aB == 0 {
		goto C
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e6 {
		goto C
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e7
	if e7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	if aC == 0 {
		l = aA
		g = b
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e8 {
		l = aA
		g = b
		goto b
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e9
	if e9 != 0 {
		l = aA
		g = b
		goto b
	}
	fa = aA
	fb = b
	fc = aC
aZ:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	l = fa
	g = fb
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if a0 == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if a1 == 0 {
		aE = l
		aF = g
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ff {
		aE = l
		aF = g
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fg
	if fg != 0 {
		aE = l
		aF = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aE = l
	aF = g
	goto j
X:
	bX = (2 - l2) & 3
	if bX == 0 {
		bb = l2
		goto a0
	}
	a9 = l2
	ba = b + 112 + l2<<2
	bY = bX
a1:
	fv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fv == 0 {
		aD = a9
		goto g
	}
	bZ = a9 + 1
	b0 = bY + -1
	if b0 != 0 {
		a9 = bZ
		ba = ba + 4
		bY = b0
		goto a1
	}
	bb = bZ
a0:
	if uint32(l2+1) < 3 {
		goto k
	}
	K = bb
	L = b + 112 + bb<<2
a2:
	fw = *(*int32)(unsafe.Add(a, uint32(L)))
	if fw == 0 {
		aD = K
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if fx != 0 {
		goto a3
	}
	aD = K + 1
	goto g
aO:
	ft = m.G1
	fu = Fn5653(m, l3, bS, b+96, b+112, l2, aG, ft+64554)
	a = m.M
	if fu < 0 {
		goto h
	}
	goto X
S:
	if l2 != 2 {
		goto aQ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	goto k
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	fo = m.G1
	fp = Fn5653(m, l3, bS, b+96, b+112, l2, aG, fo+64554)
	a = m.M
	if fp < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto X
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	goto T
a3:
	fy = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if fy == 0 {
		goto aR
	}
	fz = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fz == 0 {
		goto aS
	}
	b1 = K + 4
	if b1 != 2 {
		K = b1
		L = L + 16
		goto a2
	}
	goto k
m:
	bQ = 0
	ax = aV
	ay = bQ
	F = bQ
	G = bQ
	az = aW
	goto l
v:
	aV = 0
	aW = bP
	goto m
Y:
	bP = 206
	goto v
aT:
	if bd&33554432 == 0 {
		goto a8
	}
	co = 0
	j = m.Env.PyList_New(m, co)
	a = m.M
	if j != 0 {
		goto a9
	}
	aV = co
	aW = 208
	goto m
aV:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ba
	}
	fC = m.G17
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, b5, fD)
	a = m.M
	if fE == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b6 = Fn5519(m, be)
	a = m.M
	if b6 == 0 {
		goto Y
	}
	n = b6
	goto U
aW:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b8 + 1
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	N = bg
	ad = bf
	cb = b + 96
	cc = 2
	goto aX
c:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eT {
		ax = A
		ay = B
		F = C
		G = D
		az = E
		goto l
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		ax = A
		ay = B
		F = C
		G = D
		az = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ax = A
	ay = B
	F = C
	G = D
	az = E
	goto l
aa:
	z = eO
	A = eP
	B = eQ
	C = 0
	D = eR
	E = eS
	goto c
d:
	eN = 0
	eO = j
	eP = aa
	eQ = eN
	eR = eN
	eS = ab
	goto aa
ab:
	bN = 208
	bO = 0
	eL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eL {
		aa = bO
		ab = bN
		goto d
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eM
	if eM != 0 {
		aa = bO
		ab = bN
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aa = bO
	ab = bN
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	aU = ah
	goto ab
a8:
	bq = 0
	if bd&536870912 == bq {
		aS = bq
		aT = bq
		goto n
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	fZ = m.G5
	if d != fZ {
		goto bd
	}
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cO + 14935
	f0 = m.G4
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, cO+104551, b)
	a = m.M
	aV = cN
	aW = 210
	goto m
a9:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = m.G37
	if cp == fK {
		goto be
	}
	fL = m.G32
	if cp != fL {
		goto bf
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
bg:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	O = d
	bi = cr
bh:
	h = 0
ad:
	if bi != 0 {
		goto bi
	}
	fN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fO = m.G37
	cu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if fN != fO {
		goto bj
	}
	if cu <= P {
		goto ae
	}
	fP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(fP+P<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cv < 1073741824 {
		bl = bj
		cx = cv
		goto af
	}
	bm = P
	bn = bj
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm + 1
	ah = bn
bk:
	if h == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	H = m.Env.PyObject_VectorcallMethod(m, fV, b+96, int32(-2147483646), int32(0))
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if H == 0 {
		goto ac
	}
	fW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fW <= bp {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bp + 1
	fX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fX+bp<<2))) = H
	h = ah
	goto ad
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = -1
	aJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	cs = 208
	bh = 0
	if aJ == bh {
		aa = bh
		ab = cs
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+112))
	if ct == 0 {
		aa = bh
		ab = cs
		goto d
	}
	O = aJ
	bi = ct
	goto bh
bn:
	if h != 0 {
		aU = h
		goto ab
	}
	aa = 0
	ab = 208
	goto d
F:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cB {
		goto ai
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = cC
	if cC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ai:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	if h == cD {
		l = j
		g = b
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		l = j
		g = b
		goto b
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF == 0 {
		fa = j
		fb = b
		fc = h
		goto aZ
	}
	l = j
	g = b
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto F
bi:
	cy = m.T0[bi].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if cy != 0 {
		ah = cy
		goto bk
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == cz {
		goto F
	}
	fR = m.G27
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = Fn5540(m, cA, fS)
	a = m.M
	if fT == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
af:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cx + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bm = fQ
	bn = bl
	goto ag
bj:
	if cu <= P {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O+16+P<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cw {
		bm = P
		bn = bk
		goto ag
	}
	bl = bk
	cx = cw
	goto af
bm:
	fY = m.Env.PyList_Append(m, j, H)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cL {
		goto aj
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	if cM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if fY == 0 {
		h = ah
		goto ad
	}
	goto ac
e:
	z = k
	A = e
	B = q
	C = Y
	D = 0
	E = Z
	goto c
n:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eK + 1
bo:
	aA = d
	aB = aS
	aC = aT
	goto aY
bd:
	f3 = m.G10
	f4 = m.G1
	if bc == f3 {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[209])))
	f5 = m.G38
	if bc != f5 {
		goto bq
	}
bp:
	cQ = m.Env.PyDict_Size(m, d)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR <= 1073741823 {
		goto br
	}
	ai = d
	bt = cQ
	bu = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	if ai != 0 {
		k = ai
		cY = bt
		cZ = bu
		goto al
	}
	bP = 210
	goto v
al:
	c0 = b + 100
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	o = i
	p = i
bs:
	f9 = Fn5673(m, k, cY, b+132, b+136, b+140, cZ)
	a = m.M
	switch f9 + 1 {
	case 0:
		z = k
		A = o
		B = p
		C = 0
		D = i
		E = 210
		goto c
	case 1:
		goto bt
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o == 0 {
		goto G
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c3
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if p == c3 {
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto H
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ga = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[210])))
	gb = m.G5
	if aj != gb {
		goto bu
	}
	gc = m.G5
	if e != gc {
		goto o
	}
I:
	gm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+87)))
	if gn&16 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bv:
	de = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[205])))
	bx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[206])))
	gq = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bx, gq)
	a = m.M
	if ak == 0 {
		goto bw
	}
	df = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < df {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = df + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	y = ak
by:
	hf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hg = m.G22
	if hf == hg {
		goto bz
	}
	av = y
	ex = -2147483647
	W = 0
	ey = c0
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	aw = Fn5509(m, av, ey, ex)
	a = m.M
	if W == 0 {
		goto J
	}
	ez = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ez {
		goto J
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eA
	if eA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eB {
		goto an
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eC
	if eC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	bL = 212
	if aw == aR {
		Y = aR
		Z = bL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	X = m.Env.PyObject_VectorcallMethod(m, hi, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto ao
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eE
	if eE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		goto ap
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eG
	if eG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	if X == 0 {
		Y = aR
		Z = bL
		goto e
	}
	eH = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[210])))
	hl = m.Env.PyObject_SetItem(m, d, hk, X)
	a = m.M
	if hl < eH {
		Y = eH
		Z = bL
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto f
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eJ
	if eJ != 0 {
		goto f
	}
	bM = X
aq:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	o = e
	p = q
	goto bs
ar:
	k = I
	cY = 0
	cZ = cT
	goto al
bq:
	if cP == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	cT = 0
	I = m.Env.PyObject_VectorcallMethod(m, cP, b+96, int32(-2147483647), cT)
	a = m.M
	if I != 0 {
		goto bC
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	aV = cU
	aW = 210
	goto m
br:
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + cS
	ai = d
	bt = cQ
	bu = cS
	goto ak
p:
	ai = aK
	bt = aL
	bu = 0
	goto ak
bB:
	f8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	aK = f8
	aL = 0
	goto p
bC:
	cV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f6 = m.G32
	if cV == f6 {
		goto ar
	}
	f7 = m.G37
	if cV == f7 {
		goto ar
	}
	br = m.Env.PyObject_GetIter(m, I)
	a = m.M
	bs = 0
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		aK = br
		aL = bs
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		aK = br
		aL = bs
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aK = br
	aL = bs
	goto p
a:
	eO = k
	eP = e
	eQ = q
	eR = w
	eS = x
	goto aa
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	t = S
	u = S
K:
	gY = Fn5673(m, R, dH, b+124, b+128, b+136, dI)
	a = m.M
	switch gY + 1 {
	case 0:
		at = t
		au = u
		en = 216
		eo = S
		goto bD
	case 1:
		goto bE
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u == 0 {
		goto L
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dL {
		goto L
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dM
	if dM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto M
	}
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dN {
		goto M
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dO
	if dO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
bF:
	dQ = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[205])))
	bF = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[211])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bF, g0)
	a = m.M
	if ap == 0 {
		goto bG
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		v = ap
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR + 1
	v = ap
au:
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g5 = m.G22
	if g4 == g5 {
		goto bH
	}
	aq = v
	dY = -2147483647
	T = 0
	dZ = c0
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	ar = Fn5509(m, aq, dZ, dY)
	a = m.M
	if T == 0 {
		goto N
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d0 {
		goto N
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d1
	if d1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	d2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
av:
	d4 = 215
	if ar == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[212])))
	d5 = 0
	U = m.Env.PyObject_VectorcallMethod(m, g7, b+96, int32(-2147483646), d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	if as == d5 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aw:
	if U == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ea + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	V = m.Env.PyObject_VectorcallMethod(m, g9, b+96, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto ax
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	if ec != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ed
	if V == ed {
		goto O
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hb = m.Env.PyDict_SetItem(m, ha, U, V)
	a = m.M
	if hb == 0 {
		goto bK
	}
	bI = d4
	bJ = V
ay:
	at = ao
	au = an
	en = bI
	eo = bJ
bD:
	if au == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Q:
	if at == 0 {
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	z = k
	A = e
	B = q
	C = R
	D = eo
	E = en
	goto c
az:
	R = J
	dH = 0
	dI = 0
	goto as
bL:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto aA
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	dD = 219
	if Q == 0 {
		w = i
		x = dD
		goto a
	}
	dE = 0
	gX = m.Env.PyObject_SetItem(m, d, e, Q)
	a = m.M
	if gX < dE {
		Y = dE
		Z = dD
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dF {
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dG
	if dG != 0 {
		goto f
	}
	bM = Q
	goto aq
q:
	dn = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dn
	if dn != 0 {
		goto bN
	}
	z = k
	A = e
	B = q
	C = 0
	D = i
	E = 214
	goto c
aB:
	if dm == 0 {
		goto bL
	}
	goto q
r:
	di = 213
	s = m.Env.PyObject_RichCompare(m, e, al, int32(2))
	a = m.M
	if s == 0 {
		w = i
		x = di
		goto a
	}
	gB = m.G12
	if s == gB {
		goto aC
	}
	gC = m.G11
	if s == gC {
		goto aC
	}
	gD = m.G5
	if s != gD {
		goto bO
	}
aC:
	gE = m.G12
	bA = base.B2i32(s == gE)
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dj {
		goto aD
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	if dk != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	dl = 0
	if bA < dl {
		Y = dl
		Z = di
		goto e
	}
	dm = bA
	goto aB
bQ:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = m.G23
	if bz == gx {
		goto r
	}
	gy = m.G24
	if bz != gy {
		goto bR
	}
	if e == al {
		goto q
	}
	goto r
bw:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto aE
	}
	gu = m.G17
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, dg, gv)
	a = m.M
	if gw != 0 {
		goto bS
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	w = dh
	x = 212
	goto a
am:
	gr = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[213])))
	gs = m.G5
	if al != gs {
		goto bQ
	}
	gt = m.G5
	if e != gt {
		goto r
	}
	goto q
aF:
	if dc == 0 {
		goto am
	}
	goto I
o:
	c8 = 211
	r = m.Env.PyObject_RichCompare(m, e, aj, int32(2))
	a = m.M
	if r == 0 {
		w = i
		x = c8
		goto a
	}
	gh = m.G12
	if r == gh {
		goto aG
	}
	gi = m.G11
	if r == gi {
		goto aG
	}
	gj = m.G5
	if r != gj {
		goto bT
	}
aG:
	gk = m.G12
	bw = base.B2i32(r == gk)
bU:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto aH
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	db = 0
	if bw < db {
		Y = db
		Z = c8
		goto e
	}
	dc = bw
	goto aF
bt:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		aS = o
		aT = p
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		aS = o
		aT = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aS = o
	aT = p
	goto n
bu:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = m.G23
	if bv == gd {
		goto o
	}
	ge = m.G24
	if bv != ge {
		goto bV
	}
	if e == aj {
		goto I
	}
	goto o
bV:
	gf = m.G25
	if bv != gf {
		goto o
	}
	if e == aj {
		goto I
	}
	gg = m.Env.PyUnicode_Equal(m, e, aj)
	a = m.M
	dc = base.B2i32(gg != 0)
	goto aF
bT:
	gl = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bw = gl
	goto bU
aE:
	by = Fn5519(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	if by != 0 {
		y = by
		goto by
	}
	w = i
	x = 212
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bR:
	gz = m.G25
	if bz != gz {
		goto r
	}
	if e == al {
		goto q
	}
	gA = m.Env.PyUnicode_Equal(m, e, al)
	a = m.M
	dm = base.B2i32(gA != 0)
	goto aB
bO:
	gF = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bA = gF
	goto bP
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G10
	gH = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[213])))
	if do == gG {
		goto bW
	}
	gI = m.G38
	if do != gI {
		goto bX
	}
bW:
	gJ = Fn5674(m, d, dp)
	a = m.M
	f = gJ
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aM = 216
	if f == 0 {
		w = i
		x = aM
		goto a
	}
	gL = m.G5
	if f != gL {
		goto bZ
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq + 14935
	gM = m.G4
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, dq+104551, b+16)
	a = m.M
	w = i
	x = aM
	goto a
bX:
	gK = m.Env.PyObject_GetItem(m, d, dp)
	a = m.M
	f = gK
	goto bY
bZ:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gP = m.G10
	gQ = m.G1
	if dr == gP {
		goto b0
	}
	ds = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[209])))
	gR = m.G38
	if dr != gR {
		goto b1
	}
b0:
	dt = m.Env.PyDict_Size(m, f)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if du <= 1073741823 {
		goto b2
	}
	am = f
	bD = dt
	bE = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	if am == 0 {
		w = i
		x = aM
		goto a
	}
	R = am
	dH = bD
	dI = bE
	goto as
b1:
	if ds == 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	J = m.Env.PyObject_VectorcallMethod(m, ds, b+96, int32(-2147483647), int32(0))
	a = m.M
	if J != 0 {
		goto b4
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dw
	w = dw
	x = aM
	goto a
b2:
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = du + dv
	am = f
	bD = dt
	bE = dv
	goto aI
s:
	am = aN
	bD = 0
	bE = aO
	goto aI
b3:
	gU = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aN = gU
	aO = 0
	goto s
b4:
	dx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gS = m.G32
	if dx == gS {
		goto az
	}
	gT = m.G37
	if dx == gT {
		goto az
	}
	bB = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bC = 0
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		aN = bB
		aO = bC
		goto s
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dz
	if dz != 0 {
		aN = bB
		aO = bC
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aN = bB
	aO = bC
	goto s
aJ:
	bI = 215
	bJ = S
	goto ay
O:
	bI = d4
	bJ = 0
	goto ay
bE:
	ei = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ei {
		goto aK
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ej
	if ej != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	Fn5484(m, u)
	a = m.M
	Fn5484(m, t)
	a = m.M
	ek = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[213])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	he = m.Env.PyObject_SetItem(m, d, hd, aP)
	a = m.M
	if ek <= he {
		goto b5
	}
	z = k
	A = e
	B = q
	C = ek
	D = 0
	E = 214
	goto c
bG:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto b6
	}
	g1 = m.G17
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dS, g2)
	a = m.M
	if g3 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	dT = Fn5519(m, bF)
	a = m.M
	if dT == 0 {
		goto aJ
	}
	v = dT
	goto au
bH:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dU {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dU + 1
b7:
	dV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dV {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dV + 1
b8:
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto aL
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	aq = bG
	dY = 2
	T = bH
	dZ = b + 96
	goto bI
bK:
	ee = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ee {
		goto aM
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ef
	if ef != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		t = ao
		u = an
		goto K
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		t = ao
		u = an
		goto K
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	t = ao
	u = an
	goto K
b5:
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < el {
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = em
	if em == 0 {
		bM = aP
		goto aq
	}
	goto f
bz:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	et = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < et {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = et + 1
b9:
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto aN
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aN:
	av = aQ
	ex = 2
	W = bK
	ey = b + 96
	goto bA
}
func Fn7632(m *base.Module, l0 int32) int32 {
	a := m.M
	var ib, b, ic, cR, id, ie, ig, cS, cT, bw, b2, cU, cV, cW, cX, cY int32
	var cZ, b3, ih, ii, ij, ik, b4, c0, b5, c1, il, c2, b6, im, c3, in int32
	var c4, c5, c6, c7, c8, c9, da, b7, r, a4, db, dc, b8, io, ip, ay int32
	var bx, aj, iq, ir, dd, de, is, df, dg, b9, a5, it, iu, ca, by, cb int32
	var cc, bz, bA, cd, ce, bB, cf, iv, dh, di, bC, iw, bD, dj, dk, ix int32
	var dl, dm, cg, bE, dn, iy, do, dp, ch, ci, dq, dr, ds, dt, du, cj int32
	var dv, iz, iA, iB, dw, bF, iC, dx, dy, iD, dz, iE, dA, a6, dB, dC int32
	var dD, dE, iF, iG, dF, iH, iI, iJ, dG, iK, a7, a8, dH, dI, dJ, dK int32
	var dL, iL, dM, iM, iN, iO, iP, ck, iQ, iR, iS, iT, cl, iU, iV, dN int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, dO, i5, dP, i6, ak, dQ, i7 int32
	var dR, az, dS, i8, i9, ja, dT, dU, dV, dW, I, jb, jc, jd, je, jf int32
	var jg, jh, aA, V, ji, jj, jk, jl, jm, jn, cm, dX, aB, jo, jp, jq int32
	var dY, dZ, d0, d1, d2, d3, jr, d4, js, al, d5, jt, d6, aC, d7, ju int32
	var jv, jw, d8, d9, ea, eb, ec, jx, ed, jy, am, ee, jz, ef, aD, eg int32
	var jA, jB, jC, eh, ei, ej, ek, el, jD, cn, jE, an, em, jF, en, aE int32
	var eo, jG, jH, jI, ep, eq, er, es, co, jJ, jK, jL, J, et, eu, bG int32
	var ev, aF, ew, jM, jN, jO, ex, ey, aG, ez, jP, jQ, jR, eA, eB, eC int32
	var eD, eE, jS, eF, jT, ao, eG, jU, eH, aH, eI, jV, jW, jX, eJ, eK int32
	var eL, eM, eN, jY, s, jZ, ap, eO, j0, eP, aI, eQ, j1, j2, j3, eR int32
	var eS, eT, eU, cp, j4, j5, j6, j7, j8, j9, K, ka, kb, kc, kd, eV int32
	var eW, eX, eY, eZ, e0, ke, kf, aq, e1, kg, e2, aJ, e3, kh, ki, kj int32
	var e4, e5, e6, e7, kk, kl, ar, km, kn, aK, cq, e8, ko, as, e9, aL int32
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, W, fj, kp, kq, kr, fk, fl int32
	var ks, kt, t, X, ku, kv, at, kw, kx, aM, fm, L, fn, fo, fp, fq int32
	var ky, kz, ai, kA, kB, aN, kC, aO, fr, fs, aP, ft, fu, fv, fw, kD int32
	var aQ, fx, fy, fz, fA, aR, cr, fB, fC, fD, fE, fF, fG, kE, kF, kG int32
	var fH, fI, kH, kI, Y, bH, D, cs, kJ, kK, kL, kM, E, fJ, fK, kN int32
	var kO, kP, fL, fM, kQ, kR, kS, fN, fO, kT, kU, kV, ct, a9, kW, kX int32
	var kY, kZ, Z, k0, k1, cu, fP, fQ, fR, fS, fT, fU, fV, fW, aS, fX int32
	var fY, fZ, f0, f1, f2, k2, k3, k4, f3, f4, k5, k6, au, aa, f5, f6 int32
	var k7, k8, k9, f7, f8, la, lb, lc, cv, ba, ld, le, lf, lg, av, lh int32
	var bb, f9, aT, ga, gb, gc, gd, ge, gf, li, lj, lk, gg, gh, x, cw int32
	var bI, ll, lm, ln, lo, y, gi, gj, lp, lq, lr, gk, gl, ls, lt, lu int32
	var gm, gn, lv, lw, lx, gp, bc, ly, lz, lA, lB, N, lC, lD, cx, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, lE, lF, lG, gz, gA, cy, lH, lI int32
	var lJ, lK, cz, lL, lM, lN, lO, cA, lP, lQ, lR, lS, cB, lT, lU, lV int32
	var lW, gB, cC, lX, gC, lY, c, bJ, F, gD, lZ, l1, l2, gE, l3, l4 int32
	var l5, bd, l6, l7, l8, l9, ab, ma, be, mb, mc, md, gF, me, mf, gG int32
	var gH, gI, gJ, u, gK, bK, gL, mg, mh, mi, gM, gN, mj, mk, ml, gO int32
	var gP, mm, mn, mo, gQ, bf, mp, mq, mr, ms, ac, mt, bg, mu, mv, mw int32
	var gR, mx, my, gS, gT, gU, bh, v, gV, mz, mA, mB, gW, mC, mD, mE int32
	var gX, mF, mG, mH, bi, mI, gY, mJ, mK, mL, ad, mM, bj, mN, mO, mP int32
	var gZ, mQ, mR, g0, g1, g2, g3, w, g4, bL, g5, mS, mT, mU, g6, g7 int32
	var mV, mW, mX, g8, g9, mY, mZ, m0, ha, bk, m1, m2, m3, m4, ae, m5 int32
	var bl, m6, m7, m8, hb, m9, na, hc, hd, he, bM, G, hf, nb, nc, nd int32
	var hg, ne, nf, ng, bm, nh, hh, ni, nj, nk, af, nl, bn, nm, nn, no int32
	var hi, np, nq, hj, hk, hl, hm, q, hn, aU, ho, nr, ns, nt, hp, hq int32
	var nu, nv, nw, hr, hs, nx, ny, nz, ht, hu, nA, nB, nC, hv, hw, nD int32
	var nE, nF, hx, bo, nG, nH, nI, nJ, ag, nK, bp, nL, nM, nN, hy, nO int32
	var nP, hz, hA, hB, hC, nQ, nR, hD, nS, aw, nT, hE, nU, nV, nW, hF int32
	var hG, hH, hI, aV, hJ, hK, nX, nY, nZ, hL, hM, cD, aW, aX, aY, hN int32
	var cE, hO, bN, z, A, B, C, cF, cG, cH, cI, cJ, O, P, hP, bO int32
	var bP, bQ, bR, hQ, Q, R, H, S, T, U, hR, hS, cK, bS, bT, bU int32
	var bV, bW, bX, hT, hU, aZ, a0, a1, a2, a3, k, l, n, o, p, hV int32
	var hW, bq, br, bs, ax, hX, hY, g, h, i, j, hZ, h0, bt, bu, bv int32
	var bY, bZ, b0, cL, h1, h2, h3, n0, n1, n2, cM, cN, h4, h5, e, d int32
	var f, n3, h6, n4, n5, cO, h7, b1, n6, h8, h9, n7, n8, n9, oa, ah int32
	var ob, oc, ia, cP, cQ int32
	var od, oe, of, og, oh, oi int64
	_, _, _, _, _, _, _, _, _, _, _ = il, k0, lh, lC, ma, mt, mM, m5, nl, nK, nT
	ib = m.G0
	b = ib - 256
	m.G0 = b
	ic = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[214])))
	if cR == 0 {
		goto aQ
	}
	if cR != l0 {
		goto aR
	}
	cP = 0
	cQ = b
B:
	m.G0 = cQ + 256
	return cP
aQ:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS + 1
aS:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[214]))) = l0
	bw = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[215]))) = bw
	b2 = 0
	if bw != 0 {
		goto aT
	}
	e = b2
	d = b
	f = 1
a:
	n3 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[214])))
	if h6 == 0 {
		goto aU
	}
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[215])))
	if e^1|base.B2i32(n5 == 0) != 0 {
		b1 = h6
		goto aV
	}
	cO = m.G1
	Fn7649(m, cO+29459, f, cO+1729)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[214])))
	if h7 == 0 {
		ah = d
		goto h
	}
	b1 = h7
aV:
	n6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[214]))) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h8 {
		ah = d
		goto h
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = h9
	if h9 != 0 {
		ah = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	ah = d
h:
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[214])))
	if oc != 0 {
		goto aW
	}
	ia = -1
aX:
	cP = ia
	cQ = ah
	goto B
aR:
	id = m.G1
	ie = m.G6
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.Env.PyErr_SetString(m, ig, id+101819)
	a = m.M
	cP = -1
	cQ = b
	goto B
aT:
	cU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cU + 1
aY:
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[216]))) = cW
	if cW == 0 {
		e = b2
		d = b
		f = 1
		goto a
	}
	cX = m.G1
	cY = m.Env.PyImport_AddModuleRef(m, cX+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[217]))) = cY
	if cY == 0 {
		e = b2
		d = b
		f = 1
		goto a
	}
	cZ = 0
	b3 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[214])))
	ii = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[216])))
	ij = m.Env.PyObject_SetAttrString(m, ih, b3+79008, ii)
	a = m.M
	if !(cZ <= ij) {
		e = cZ
		d = b
		f = 1
		goto a
	}
	ik = m.G7
	b4 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if b4&-65536 == 51314688 {
		goto aZ
	}
	c0 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(b4) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(b4)>>(uint(c0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5 + 29464
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b5 + 43003
	c1 = b + 48
	il = m.Env.PyOS_snprintf(m, c1, int32(200), b5+57353, b+c0)
	a = m.M
	c2 = 1
	b6 = 0
	im = m.Env.PyErr_WarnEx(m, b6, c1, c2)
	a = m.M
	if im < b6 {
		e = b6
		d = b
		f = c2
		goto a
	}
aZ:
	c3 = 0
	in = m.G1
	c4 = m.Env.PyTuple_New(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[218]))) = c4
	if c4 == 0 {
		e = c3
		d = b
		f = 1
		goto a
	}
	c5 = 0
	c6 = m.G1
	c7 = m.Env.PyBytes_FromStringAndSize(m, c6+104795, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[219]))) = c7
	if c7 == 0 {
		e = c5
		d = b
		f = 1
		goto a
	}
	c8 = 0
	c9 = m.G1
	da = m.Env.PyUnicode_FromStringAndSize(m, c9+104795, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[220]))) = da
	if da == 0 {
		e = c8
		d = b
		f = 1
		goto a
	}
	b7 = 0
	r = m.Env.PyBytes_FromStringAndSize(m, b7, int32(4760))
	a = m.M
	if r == b7 {
		e = b7
		d = b
		f = 1
		goto a
	}
	a4 = r + 16
	db = 0
	dc = db
	b8 = db
a0:
	io = m.G1
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io+561744+b8))))
	ay = dc
	bx = ip | 65280
	aj = b8 + 1
a1:
	if bx&1 == 0 {
		goto a2
	}
	iq = m.G1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq+561744+aj))))
	*(*uint8)(unsafe.Add(a, uint32(a4+ay))) = uint8(ir)
	dd = 1
	bz = ay + dd
	bA = aj + dd
a3:
	if 4760 <= uint32(bz) {
		goto a4
	}
	if bx&512 == 0 {
		dc = bz
		b8 = bA
		goto a0
	}
	ay = bz
	bx = int32(uint32(bx) >> 1)
	aj = bA
	goto a1
a4:
	if bA != 3067 {
		goto a5
	}
	cd = 0
	ce = cd
	bB = cd
	cf = cd
a6:
	iv = m.G1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(iv+560864+bB))))
	di = 0
	bC = m.Env.PyUnicode_DecodeUTF8(m, a4+ce, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	if bC == di {
		bD = bC
		goto C
	}
	if uint32(cf) < 33 {
		bD = bC
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bD = iw
C:
	if bD != 0 {
		goto a7
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	e = 0
	d = b
	f = 1
	goto a
a2:
	de = aj + 2
	is = m.G1
	df = is + 561744 + aj
	dg = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	b9 = dg & 255
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(df+1))))
	if dg <= -1 {
		goto a8
	}
	ca = de
	by = a5
	cb = b9
E:
	cc = by + 3
	if cc == 0 {
		goto a9
	}
	base.MemoryCopy(m, a4+ay, a4+(ay-(cb+by))+-3, cc)
a9:
	bz = cc + ay
	bA = ca
	goto a3
a8:
	if !(base.I32_extend8_s(a5) < 0) {
		ca = de
		by = a5 & 31
		cb = a5<<2&384 + b9
		goto E
	}
	it = m.G1
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(it+561744+aj+2))))
	ca = aj + 3
	by = iu
	cb = a5<<7&16256 + b9
	goto E
a5:
	n0 = m.G1
	n1 = m.G6
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	m.Env.PyErr_SetString(m, n2, n0+56996)
	a = m.M
	cM = 0
	cN = 1
	h4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h4 {
		e = cM
		d = b
		f = cN
		goto a
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h5
	if h5 != 0 {
		e = cM
		d = b
		f = cN
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = cM
	d = b
	f = cN
	goto a
ba:
	cg = dl
	bE = -60
bb:
	dn = m.G1
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(dn+561680+bE+60))))
	do = iy & 1023
	dp = m.Env.PyBytes_FromStringAndSize(m, a4+cg, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn+863700+bE+1056))) = dp
	if dp != 0 {
		goto bc
	}
	ch = 0
	ci = 1
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		e = ch
		d = b
		f = ci
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		e = ch
		d = b
		f = ci
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = ch
	d = b
	f = ci
	goto a
a7:
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(ix+863700+bB+184))) = bD
	dl = ce + dh
	dm = cf + 1
	if dm != 203 {
		ce = dl
		bB = bB + 4
		cf = dm
		goto a6
	}
	goto ba
bd:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto F
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	cj = 184
be:
	dv = 1
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz+863700+cj)))
	iB = m.Env.PyObject_Hash(m, iA)
	a = m.M
	if iB == -1 {
		goto bf
	}
	dw = cj + 4
	if dw != 1056 {
		cj = dw
		goto be
	}
	bF = 0
	iC = m.G1
	dx = m.Env.PyLong_FromLong(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[221]))) = dx
	if dx == bF {
		e = bF
		d = b
		f = dv
		goto a
	}
	dy = 1
	iD = m.G1
	dz = m.Env.PyLong_FromLong(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[222]))) = dz
	if dz == 0 {
		e = bF
		d = b
		f = dy
		goto a
	}
	iE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = iE
	dA = 1
	a6 = m.Env.PyTuple_Pack(m, dA, b)
	a = m.M
	if a6 == 0 {
		goto bg
	}
	dB = m.G1
	dC = Fn7633(m, 0, dB+754784, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[223]))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dD {
		dF = dC
		goto bh
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dE
	if dE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bi:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[223])))
	dF = iG
bh:
	if dF != 0 {
		goto G
	}
bg:
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto G
	}
	e = 1
	d = b
	f = dA
	goto a
bc:
	ds = bE + 4
	if ds != 0 {
		cg = cg + do
		bE = ds
		goto bb
	}
	goto bd
d:
	h3 = 1
	e = h3
	d = b
	f = h3
	goto a
H:
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[224])))
	if iP == 0 {
		goto bj
	}
	ck = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[214])))
	iR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[225])))
	iS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[226])))
	iT = m.Env.PyObject_SetAttr(m, iQ, iR, iS)
	a = m.M
	if iT < 0 {
		goto d
	}
bj:
	cl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cl == 0 {
		goto d
	}
	iU = m.G1
	iV = m.Env.PyDict_GetItemString(m, cl, iU+29464)
	a = m.M
	if iV != 0 {
		goto bk
	}
	dN = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[214])))
	iX = m.Env.PyDict_SetItemString(m, cl, dN+29464, iW)
	a = m.M
	if iX < 0 {
		goto d
	}
bk:
	iY = Fn7634(m)
	a = m.M
	if iY < 0 {
		goto d
	}
	iZ = Fn7635(m)
	a = m.M
	if iZ < 0 {
		goto d
	}
	i0 = Fn7636(m)
	a = m.M
	if i0 < 0 {
		goto d
	}
	i1 = Fn7637(m)
	a = m.M
	if i1 < 0 {
		goto d
	}
	i2 = Fn7638(m)
	a = m.M
	if i2 < 0 {
		goto d
	}
	i3 = Fn7639(m)
	a = m.M
	if i3 < 0 {
		goto d
	}
	i4 = Fn7640(m)
	a = m.M
	if i4 < 0 {
		goto d
	}
	dO = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	dP = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[228])))
	ak = Fn7641(m, i6, b+48, dP)
	a = m.M
	if ak != 0 {
		goto bl
	}
	e = 1
	d = b
	f = dP
	goto a
bf:
	e = 0
	d = b
	f = dv
	goto a
G:
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI != 0 {
		goto d
	}
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ != 0 {
		goto d
	}
	dG = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dG == 0 {
		goto p
	}
	iK = m.G1
	a7 = m.Env.PyUnicode_FromStringAndSize(m, iK+86943, int32(9))
	a = m.M
	if a7 == 0 {
		goto p
	}
	a8 = m.Env.PyObject_GetItem(m, dG, a7)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dH {
		goto I
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dI
	if dI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
I:
	if a8 == 0 {
		goto p
	}
	dJ = m.Env.PyObject_IsTrue(m, a8)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dK {
		goto J
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dL
	if dL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
J:
	if dJ != -1 {
		iL = m.G1
		*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[229]))) = dJ
		goto H
	}
p:
	dM = 1
	iM = m.G1
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[229]))) = dM
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto H
	}
	e = 1
	d = b
	f = dM
	goto a
bl:
	dQ = 1
	i7 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[227])))
	az = Fn7642(m, ak, dR)
	a = m.M
	if az == 0 {
		O = dQ
		P = ak
		goto f
	}
	dS = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[215])))
	ja = m.Env.PyDict_SetItem(m, i9, dR, az)
	a = m.M
	if ja < dS {
		z = dQ
		A = az
		B = ak
		C = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dT {
		goto K
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dU
	if dU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
K:
	dV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dV {
		goto L
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dW
	if dW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	I = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = je
	od = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = od
	jf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jf
	oe = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = of
	jg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[239])))
	aA = Fn7641(m, jh, b+48, 12)
	a = m.M
	if aA != 0 {
		goto bm
	}
	e = 1
	d = b
	f = 2
	goto a
M:
	cL = 1
	h1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h1 {
		e = cL
		d = bY
		f = bZ
		goto a
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2
	if h2 != 0 {
		e = cL
		d = bY
		f = bZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	e = cL
	d = bY
	f = bZ
	goto a
k:
	if bv != 0 {
		bY = bt
		bZ = bu
		b0 = bv
		goto M
	}
	e = 1
	d = bt
	f = bu
	goto a
b:
	hZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hZ {
		bt = g
		bu = h
		bv = i
		goto k
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h0
	if h0 != 0 {
		bt = g
		bu = h
		bv = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bt = g
	bu = h
	bv = i
	goto k
l:
	if ax == 0 {
		goto q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hX {
		goto q
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hY
	if hY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
q:
	if bs == 0 {
		bt = b
		bu = bq
		bv = br
		goto k
	}
	g = b
	h = bq
	i = br
	j = bs
	goto b
c:
	hV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hV {
		bq = k
		br = l
		bs = n
		ax = p
		goto l
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hW
	if hW != 0 {
		bq = k
		br = l
		bs = n
		ax = p
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bq = k
	br = l
	bs = n
	ax = p
	goto l
j:
	if a2 == 0 {
		bq = aZ
		br = a0
		bs = a1
		ax = a3
		goto l
	}
	k = aZ
	l = a0
	n = a1
	o = a2
	p = a3
	goto c
N:
	hT = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hT {
		aZ = bS
		a0 = bU
		a1 = bV
		a2 = bW
		a3 = bX
		goto j
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hU
	if hU != 0 {
		aZ = bS
		a0 = bU
		a1 = bV
		a2 = bW
		a3 = bX
		goto j
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	aZ = bS
	a0 = bU
	a1 = bV
	a2 = bW
	a3 = bX
	goto j
g:
	hR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hR {
		goto O
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hS
	if hS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	cK = 0
	if R == cK {
		aZ = Q
		a0 = cK
		a1 = S
		a2 = T
		a3 = U
		goto j
	}
	bS = Q
	bT = R
	bU = cK
	bV = S
	bW = T
	bX = U
	goto N
m:
	hQ = 0
	Q = bO
	R = hQ
	H = bP
	S = bQ
	T = hQ
	U = bR
	goto g
f:
	hP = 0
	bO = O
	bP = P
	bQ = hP
	bR = hP
	goto m
r:
	Q = cF
	R = cG
	H = cH
	S = cI
	T = 0
	U = cJ
	goto g
e:
	cF = z
	cG = A
	cH = B
	cI = C
	cJ = 0
	goto r
bm:
	V = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jl
	og = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = og
	jm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jm
	oh = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = oi
	jn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jn
	cm = 0
bn:
	dX = *(*int32)(unsafe.Add(a, uint32(b+48+cm)))
	aB = Fn7642(m, aA, dX)
	a = m.M
	if aB == 0 {
		goto P
	}
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[215])))
	jq = m.Env.PyDict_SetItem(m, jp, dX, aB)
	a = m.M
	if jq < 0 {
		goto P
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		goto Q
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dZ
	if dZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	d0 = cm + 4
	if d0 != 48 {
		cm = d0
		goto bn
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d1 {
		goto R
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d2
	if d2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	d3 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jr
	d4 = 1
	js = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[241])))
	al = Fn7641(m, js, b+48, d4)
	a = m.M
	if al != 0 {
		goto bo
	}
	e = d4
	d = b
	f = 4
	goto a
S:
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto T
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if eX == 0 {
		goto n
	}
	e0 = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[243])))
	aq = Fn7641(m, kf, b+48, 1)
	a = m.M
	if aq != 0 {
		goto bp
	}
	e = 1
	d = b
	f = 14
	goto a
P:
	z = 2
	A = aB
	B = aA
	C = 0
	goto e
bo:
	d5 = 4
	jt = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[240])))
	aC = Fn7642(m, al, d6)
	a = m.M
	if aC == 0 {
		O = d5
		P = al
		goto f
	}
	d7 = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[215])))
	jw = m.Env.PyDict_SetItem(m, jv, d6, aC)
	a = m.M
	if jw < d7 {
		z = d5
		A = aC
		B = al
		C = d7
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d8 {
		goto U
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d9
	if d9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
U:
	ea = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	ec = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jx
	ed = 1
	jy = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[245])))
	am = Fn7641(m, jy, b+48, ed)
	a = m.M
	if am == 0 {
		e = ed
		d = b
		f = 5
		goto a
	}
	ee = 5
	jz = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[244])))
	aD = Fn7642(m, am, ef)
	a = m.M
	if aD == 0 {
		O = ee
		P = am
		goto f
	}
	eg = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[215])))
	jC = m.Env.PyDict_SetItem(m, jB, ef, aD)
	a = m.M
	if jC < eg {
		z = ee
		A = aD
		B = am
		C = eg
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto W
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
W:
	ej = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ej {
		goto X
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ek
	if ek != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	el = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jD
	cn = 1
	jE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[247])))
	an = Fn7641(m, jE, b+48, cn)
	a = m.M
	if an == 0 {
		e = cn
		d = b
		f = 6
		goto a
	}
	em = 6
	jF = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[246])))
	aE = Fn7642(m, an, en)
	a = m.M
	if aE == 0 {
		O = em
		P = an
		goto f
	}
	eo = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[215])))
	jI = m.Env.PyDict_SetItem(m, jH, en, aE)
	a = m.M
	if jI < eo {
		z = em
		A = aE
		B = an
		C = eo
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		goto Y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Y:
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		goto Z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = es
	if es != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	co = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[250])))
	J = Fn7641(m, jL, b+48, 2)
	a = m.M
	if J == 0 {
		e = cn
		d = b
		f = 7
		goto a
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[249])))
	bG = 7
	ev = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[248])))
	aF = Fn7642(m, J, ev)
	a = m.M
	if aF == 0 {
		O = bG
		P = J
		goto f
	}
	ew = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[215])))
	jO = m.Env.PyDict_SetItem(m, jN, ev, aF)
	a = m.M
	if jO < ew {
		z = bG
		A = aF
		B = J
		C = ew
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ex {
		goto aa
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ey
	if ey != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	aG = Fn7642(m, J, eu)
	a = m.M
	if aG == 0 {
		O = bG
		P = J
		goto f
	}
	ez = 0
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[215])))
	jR = m.Env.PyDict_SetItem(m, jQ, eu, aG)
	a = m.M
	if jR < ez {
		z = bG
		A = aG
		B = J
		C = ez
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eA {
		goto ab
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eB
	if eB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ab:
	eC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eC {
		goto ac
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eD
	if eD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	eE = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jS
	eF = 1
	jT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[243])))
	ao = Fn7641(m, jT, b+48, eF)
	a = m.M
	if ao == 0 {
		e = eF
		d = b
		f = 8
		goto a
	}
	eG = 8
	jU = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[251])))
	aH = Fn7642(m, ao, eH)
	a = m.M
	if aH == 0 {
		O = eG
		P = ao
		goto f
	}
	eI = 0
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[215])))
	jX = m.Env.PyDict_SetItem(m, jW, eH, aH)
	a = m.M
	if jX < eI {
		z = eG
		A = aH
		B = ao
		C = eI
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eJ {
		goto ad
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	if eK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ad:
	eL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eL {
		goto ae
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eM
	if eM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	eN = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jY
	s = 1
	jZ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[253])))
	ap = Fn7641(m, jZ, b+48, s)
	a = m.M
	if ap == 0 {
		e = s
		d = b
		f = 9
		goto a
	}
	eO = 9
	j0 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[252])))
	aI = Fn7642(m, ap, eP)
	a = m.M
	if aI == 0 {
		O = eO
		P = ap
		goto f
	}
	eQ = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[215])))
	j3 = m.Env.PyDict_SetItem(m, j2, eP, aI)
	a = m.M
	if j3 < eQ {
		z = eO
		A = aI
		B = ap
		C = eQ
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eR {
		goto af
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eS
	if eS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
af:
	eT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eT {
		goto ag
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eU
	if eU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ag:
	cp = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[215])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[254])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[255])))
	j7 = m.Env.PyDict_SetItem(m, j4, j5, j6)
	a = m.M
	if !(0 <= j7) {
		e = s
		d = b
		f = 11
		goto a
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[230])))
	K = Fn7643(m, j9)
	a = m.M
	if K == 0 {
		e = s
		d = b
		f = 13
		goto a
	}
	ka = m.G12
	if K == ka {
		goto ah
	}
	kb = m.G11
	if K == kb {
		goto ah
	}
	kc = m.G5
	if K != kc {
		goto bq
	}
ah:
	kd = m.G12
	eX = base.B2i32(K == kd)
	goto S
bq:
	eV = 0
	eW = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eV <= eW {
		eX = eW
		goto S
	}
	bO = 13
	bP = K
	bQ = eV
	bR = 0
	goto m
o:
	Q = bH
	R = 0
	H = Y
	S = E
	T = bN
	U = D
	goto g
s:
	hO = 0
	bS = 25
	bT = aa
	bU = au
	bV = hO
	bW = cE
	bX = hO
	goto N
i:
	hN = 0
	k = aW
	l = aX
	n = hN
	o = aY
	p = hN
	goto c
n:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[238])))
	Y = Fn7643(m, kI)
	a = m.M
	if Y != 0 {
		goto br
	}
	e = s
	d = b
	f = 20
	goto a
bp:
	e1 = 14
	kg = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[242])))
	aJ = Fn7642(m, aq, e2)
	a = m.M
	if aJ == 0 {
		O = e1
		P = aq
		goto f
	}
	e3 = 0
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[215])))
	kj = m.Env.PyDict_SetItem(m, ki, e2, aJ)
	a = m.M
	if kj < e3 {
		z = e1
		A = aJ
		B = aq
		C = e3
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto ai
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	e6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e6 {
		goto aj
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e7
	if e7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[237])))
	ar = Fn7643(m, kl)
	a = m.M
	if ar == 0 {
		e = 1
		d = b
		f = 16
		goto a
	}
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[242])))
	aK = Fn7643(m, kn)
	a = m.M
	if aK == 0 {
		aW = 16
		aX = 0
		aY = ar
		goto i
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	e8 = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ko
	as = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[257])))
	if as == cq {
		fh = ar
		fi = aK
		goto bs
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e9 + 1
bt:
	aL = m.Env.PyObject_Vectorcall(m, ar, b+52, int32(-2147483647), as)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fa {
		goto ak
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb
	if fb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ak:
	fc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fc {
		goto al
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fd
	if fd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	fe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fe {
		goto am
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ff
	if ff != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
am:
	if aL != 0 {
		goto bu
	}
	fg = 0
	fh = fg
	fi = fg
bs:
	aZ = 16
	a0 = 0
	a1 = cq
	a2 = fh
	a3 = fi
	goto j
bu:
	W = 0
	fj = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[215])))
	kq = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[256])))
	kr = m.Env.PyDict_SetItem(m, kp, kq, aL)
	a = m.M
	if !(W <= kr) {
		z = 16
		A = W
		B = aL
		C = 0
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
an:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[258])))
	t = Fn7643(m, kt)
	a = m.M
	if t == 0 {
		e = 1
		d = b
		f = 17
		goto a
	}
	X = 17
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[259])))
	at = Fn7643(m, kv)
	a = m.M
	if at == 0 {
		z = X
		A = W
		B = t
		C = 0
		goto e
	}
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[231])))
	aM = Fn7643(m, kx)
	a = m.M
	if aM == 0 {
		fm = 0
		Q = X
		R = W
		H = t
		S = fm
		T = at
		U = fm
		goto g
	}
	L = Fn7644(m, at, aM)
	a = m.M
	if L == 0 {
		Q = X
		R = W
		H = t
		S = aM
		T = at
		U = 0
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fn {
		goto ao
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fo
	if fo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	fp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fp {
		goto ap
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fq
	if fq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[233])))
	ai = Fn7643(m, kz)
	a = m.M
	if ai == 0 {
		cF = X
		cG = W
		cH = t
		cI = 0
		cJ = L
		goto r
	}
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[231])))
	aN = Fn7643(m, kB)
	a = m.M
	if aN == 0 {
		cF = X
		cG = W
		cH = t
		cI = ai
		cJ = L
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	kC = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kC
	aO = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aO == 0 {
		Q = X
		R = W
		H = t
		S = ai
		T = aN
		U = L
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fr {
		goto aq
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fs
	if fs != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	aP = Fn7644(m, ai, aO)
	a = m.M
	if aP == 0 {
		Q = X
		R = aO
		H = t
		S = ai
		T = 0
		U = L
		goto g
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ft {
		goto ar
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fu
	if fu != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ar:
	fv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fv {
		goto as
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fw
	if fw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kD
	aQ = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if aQ == 0 {
		Q = X
		R = W
		H = t
		S = 0
		T = aP
		U = L
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto at
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	fz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fz {
		goto au
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fA
	if fA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
au:
	aR = Fn7644(m, t, aQ)
	a = m.M
	if aR == 0 {
		cr = 0
		Q = X
		R = aQ
		H = t
		S = cr
		T = cr
		U = cr
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fB {
		goto av
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fC
	if fC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto aw
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aw:
	fF = 0
	fG = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[215])))
	kF = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[260])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, aR)
	a = m.M
	if !(fF <= kG) {
		aW = 17
		aX = fF
		aY = aR
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fH {
		goto n
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fI
	if fI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto n
br:
	bH = 20
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		O = bH
		P = Y
		goto f
	}
	cs = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[261])))
	kL = m.G5
	kM = m.Env.PyDict_SetItem(m, D, kK, kL)
	a = m.M
	if kM < cs {
		bO = bH
		bP = Y
		bQ = cs
		bR = D
		goto m
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bO = bH
		bP = Y
		bQ = cs
		bR = D
		goto m
	}
	fJ = 0
	fK = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[262])))
	kO = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[263])))
	kP = m.Env.PyDict_SetItem(m, E, kN, kO)
	a = m.M
	if kP < fJ {
		bN = fJ
		goto o
	}
	fL = 0
	fM = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[261])))
	kR = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[264])))
	kS = m.Env.PyDict_SetItem(m, E, kQ, kR)
	a = m.M
	if kS < fL {
		bN = fL
		goto o
	}
	fN = 0
	fO = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[265])))
	kU = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[266])))
	kV = m.Env.PyDict_SetItem(m, E, kT, kU)
	a = m.M
	if kV < fN {
		bN = fN
		goto o
	}
	ct = 0
	a9 = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[267])))
	kX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[268])))
	kY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[215])))
	kZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[269])))
	Z = Fn7645(m, a9+754640, kW, ct, kX, kY, kZ)
	a = m.M
	if Z == ct {
		bN = ct
		goto o
	}
	k0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	k1 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cu
	fP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fP + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = D
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fQ + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = E
	fR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fR {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fR + 1
bx:
	fS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fS {
		goto ax
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fT
	if fT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	fU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fU {
		goto ay
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fV
	if fV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aS = Fn7646(m, Y, b+52, -2147483647, fW)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto az
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
az:
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fZ {
		goto aA
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f0
	if f0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	if aS == 0 {
		e = s
		d = b
		f = 20
		goto a
	}
	f1 = 0
	f2 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[215])))
	k3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[267])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aS)
	a = m.M
	if !(f1 <= k4) {
		aW = 20
		aX = f1
		aY = aS
		goto i
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f3 {
		goto aB
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f4
	if f4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aB:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[238])))
	au = Fn7643(m, k6)
	a = m.M
	if au == 0 {
		e = s
		d = b
		f = 25
		goto a
	}
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		bY = b
		bZ = 25
		b0 = au
		goto M
	}
	f5 = 0
	f6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[262])))
	k8 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[271])))
	k9 = m.Env.PyDict_SetItem(m, aa, k7, k8)
	a = m.M
	if k9 < f5 {
		cE = f5
		goto s
	}
	f7 = 0
	f8 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[265])))
	lb = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[271])))
	lc = m.Env.PyDict_SetItem(m, aa, la, lb)
	a = m.M
	if lc < f7 {
		cE = f7
		goto s
	}
	cv = 0
	ba = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[267])))
	le = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[268])))
	lf = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[215])))
	lg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[272])))
	av = Fn7645(m, ba+754656, ld, cv, le, lf, lg)
	a = m.M
	if av == cv {
		cE = cv
		goto s
	}
	lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = aa
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
	if bb == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aT = Fn7646(m, au, b+52, -2147483647, f9)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ga {
		goto aC
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gb
	if gb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aC:
	gc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gc {
		goto aD
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gd
	if gd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aD:
	if aT == 0 {
		e = s
		d = b
		f = 25
		goto a
	}
	ge = 0
	gf = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[215])))
	lj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[267])))
	lk = m.Env.PyDict_SetItem(m, li, lj, aT)
	a = m.M
	if !(ge <= lk) {
		aW = 25
		aX = ge
		aY = aT
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gg {
		goto aE
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gh
	if gh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aE:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		e = s
		d = b
		f = 30
		goto a
	}
	cw = 0
	bI = 30
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[261])))
	ln = m.G5
	lo = m.Env.PyDict_SetItem(m, x, lm, ln)
	a = m.M
	if lo < cw {
		aW = bI
		aX = cw
		aY = x
		goto i
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		aW = bI
		aX = cw
		aY = x
		goto i
	}
	gi = 0
	gj = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[262])))
	lq = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[273])))
	lr = m.Env.PyDict_SetItem(m, y, lp, lq)
	a = m.M
	if lr < gi {
		cD = gi
		goto u
	}
	gk = 0
	gl = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[261])))
	lt = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[264])))
	lu = m.Env.PyDict_SetItem(m, y, ls, lt)
	a = m.M
	if lu < gk {
		cD = gk
		goto u
	}
	gm = 0
	gn = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[265])))
	lw = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[231])))
	lx = m.Env.PyDict_SetItem(m, y, lv, lw)
	a = m.M
	if lx < gm {
		cD = gm
		goto u
	}
	gp = 0
	bc = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[267])))
	lz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[268])))
	lA = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[215])))
	lB = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[274])))
	N = Fn7645(m, bc+754672, ly, gp, lz, lA, lB)
	a = m.M
	if N != 0 {
		goto by
	}
	k = bI
	l = y
	n = 0
	o = x
	p = gp
	goto c
u:
	k = bI
	l = y
	n = cD
	o = x
	p = 0
	goto c
by:
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lD = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = cx
	gq = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = x
	gr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gr {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gr + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = y
	gs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gs {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gs + 1
bB:
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gt {
		goto aF
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gu
	if gu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	gv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gv {
		goto aG
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gw
	if gw != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	gx = 0
	gy = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[215])))
	lF = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[267])))
	lG = m.Env.PyDict_SetItem(m, lE, lF, N)
	a = m.M
	if !(gx <= lG) {
		g = b
		h = 30
		i = gx
		j = N
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gz {
		goto aH
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gA
	if gA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	cy = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[215])))
	lI = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[275])))
	lJ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[276])))
	lK = m.Env.PyDict_SetItem(m, lH, lI, lJ)
	a = m.M
	if !(0 <= lK) {
		e = s
		d = b
		f = 54
		goto a
	}
	cz = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[215])))
	lM = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[277])))
	lN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[278])))
	lO = m.Env.PyDict_SetItem(m, lL, lM, lN)
	a = m.M
	if !(0 <= lO) {
		e = s
		d = b
		f = 55
		goto a
	}
	cA = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[215])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[279])))
	lR = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[280])))
	lS = m.Env.PyDict_SetItem(m, lP, lQ, lR)
	a = m.M
	if !(0 <= lS) {
		e = s
		d = b
		f = 56
		goto a
	}
	cB = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[215])))
	lU = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[281])))
	lV = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[282])))
	lW = m.Env.PyDict_SetItem(m, lT, lU, lV)
	a = m.M
	if !(0 <= lW) {
		e = s
		d = b
		f = 57
		goto a
	}
	gB = 0
	cC = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[218])))
	gC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[283])))
	lY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[268])))
	c = Fn7647(m, gB, lX, gC, gC, lY)
	a = m.M
	if c == 0 {
		e = s
		d = b
		f = 60
		goto a
	}
	bJ = 61
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g = b
		h = bJ
		i = gB
		j = c
		goto b
	}
	gD = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[284])))
	l1 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[271])))
	l2 = m.Env.PyDict_SetItem(m, F, lZ, l1)
	a = m.M
	if !(0 <= l2) {
		g = b
		h = bJ
		i = F
		j = c
		goto b
	}
	gE = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[261])))
	l4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[264])))
	l5 = m.Env.PyDict_SetItem(m, F, l3, l4)
	a = m.M
	if !(0 <= l5) {
		g = b
		h = bJ
		i = F
		j = c
		goto b
	}
	bd = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[285])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[268])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[215])))
	l9 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[286])))
	ab = Fn7645(m, bd+754688, l6, 0, l7, l8, l9)
	a = m.M
	if ab == 0 {
		g = b
		h = bJ
		i = F
		j = c
		goto b
	}
	ma = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = F
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = be + 1
	if be == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	mb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mc = m.G10
	md = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[287])))
	if mb != mc {
		goto bC
	}
	me = m.Env.PyDict_SetItem(m, c, gF, ab)
	a = m.M
	gG = me
bD:
	gH = 0
	if gH <= gG {
		goto bE
	}
	k = 61
	l = gH
	n = c
	o = ab
	p = 0
	goto c
bC:
	mf = m.Env.PyObject_SetItem(m, c, gF, ab)
	a = m.M
	gG = mf
	goto bD
bE:
	gI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gI {
		goto aI
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gJ
	if gJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		g = b
		h = 128
		i = 0
		j = c
		goto b
	}
	gK = 0
	bK = 128
	gL = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[288])))
	mh = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[231])))
	mi = m.Env.PyDict_SetItem(m, u, mg, mh)
	a = m.M
	if !(gK <= mi) {
		k = bK
		l = gK
		n = c
		o = u
		p = 0
		goto c
	}
	gM = 0
	gN = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[289])))
	mk = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[231])))
	ml = m.Env.PyDict_SetItem(m, u, mj, mk)
	a = m.M
	if !(gM <= ml) {
		k = bK
		l = gM
		n = c
		o = u
		p = 0
		goto c
	}
	gO = 0
	gP = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[265])))
	mn = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[248])))
	mo = m.Env.PyDict_SetItem(m, u, mm, mn)
	a = m.M
	if !(gO <= mo) {
		k = bK
		l = gO
		n = c
		o = u
		p = 0
		goto c
	}
	gQ = 0
	bf = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[290])))
	mq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[268])))
	mr = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[215])))
	ms = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[291])))
	ac = Fn7645(m, bf+754704, mp, gQ, mq, mr, ms)
	a = m.M
	if ac == 0 {
		k = bK
		l = 0
		n = c
		o = u
		p = gQ
		goto c
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = u
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bg + 1
	if bg == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mv = m.G10
	mw = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[292])))
	if mu != mv {
		goto bF
	}
	mx = m.Env.PyDict_SetItem(m, c, gR, ac)
	a = m.M
	gS = mx
bG:
	if 0 <= gS {
		goto bH
	}
	g = b
	h = 128
	i = ac
	j = c
	goto b
bF:
	my = m.Env.PyObject_SetItem(m, c, gR, ac)
	a = m.M
	gS = my
	goto bG
bH:
	gT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gT {
		goto aJ
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gU
	if gU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	bh = 132
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		g = b
		h = bh
		i = 0
		j = c
		goto b
	}
	gV = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[288])))
	mA = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[231])))
	mB = m.Env.PyDict_SetItem(m, v, mz, mA)
	a = m.M
	if mB < 0 {
		g = b
		h = bh
		i = v
		j = c
		goto b
	}
	gW = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[289])))
	mD = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[231])))
	mE = m.Env.PyDict_SetItem(m, v, mC, mD)
	a = m.M
	if mE < 0 {
		g = b
		h = bh
		i = v
		j = c
		goto b
	}
	gX = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[265])))
	mG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[231])))
	mH = m.Env.PyDict_SetItem(m, v, mF, mG)
	a = m.M
	if mH < 0 {
		g = b
		h = bh
		i = v
		j = c
		goto b
	}
	bi = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[293])))
	gY = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[268])))
	mK = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[215])))
	mL = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[294])))
	ad = Fn7645(m, bi+754720, mI, gY, mJ, mK, mL)
	a = m.M
	if ad == gY {
		g = b
		h = bh
		i = v
		j = c
		goto b
	}
	mM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = v
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bj + 1
	if bj == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mO = m.G10
	mP = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[295])))
	if mN != mO {
		goto bI
	}
	mQ = m.Env.PyDict_SetItem(m, c, gZ, ad)
	a = m.M
	g0 = mQ
bJ:
	g1 = 0
	if g1 <= g0 {
		goto bK
	}
	k = 132
	l = g1
	n = c
	o = ad
	p = 0
	goto c
bI:
	mR = m.Env.PyObject_SetItem(m, c, gZ, ad)
	a = m.M
	g0 = mR
	goto bJ
bK:
	g2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g2 {
		goto aK
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g3
	if g3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		g = b
		h = 136
		i = 0
		j = c
		goto b
	}
	g4 = 0
	bL = 136
	g5 = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[288])))
	mT = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[296])))
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if !(g4 <= mU) {
		k = bL
		l = g4
		n = c
		o = w
		p = 0
		goto c
	}
	g6 = 0
	g7 = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[289])))
	mW = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[297])))
	mX = m.Env.PyDict_SetItem(m, w, mV, mW)
	a = m.M
	if !(g6 <= mX) {
		k = bL
		l = g6
		n = c
		o = w
		p = 0
		goto c
	}
	g8 = 0
	g9 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[265])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[297])))
	m0 = m.Env.PyDict_SetItem(m, w, mY, mZ)
	a = m.M
	if !(g8 <= m0) {
		k = bL
		l = g8
		n = c
		o = w
		p = 0
		goto c
	}
	ha = 0
	bk = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[298])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[268])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[215])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[299])))
	ae = Fn7645(m, bk+754736, m1, ha, m2, m3, m4)
	a = m.M
	if ae == 0 {
		k = bL
		l = 0
		n = c
		o = w
		p = ha
		goto c
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = w
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
	if bl == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m7 = m.G10
	m8 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[300])))
	if m6 != m7 {
		goto bL
	}
	m9 = m.Env.PyDict_SetItem(m, c, hb, ae)
	a = m.M
	hc = m9
bM:
	if 0 <= hc {
		goto bN
	}
	g = b
	h = 136
	i = ae
	j = c
	goto b
bL:
	na = m.Env.PyObject_SetItem(m, c, hb, ae)
	a = m.M
	hc = na
	goto bM
bN:
	hd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hd {
		goto aL
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = he
	if he != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	bM = 179
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		g = b
		h = bM
		i = 0
		j = c
		goto b
	}
	hf = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[301])))
	nc = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[248])))
	nd = m.Env.PyDict_SetItem(m, G, nb, nc)
	a = m.M
	if nd < 0 {
		g = b
		h = bM
		i = G
		j = c
		goto b
	}
	hg = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[265])))
	nf = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[231])))
	ng = m.Env.PyDict_SetItem(m, G, ne, nf)
	a = m.M
	if ng < 0 {
		g = b
		h = bM
		i = G
		j = c
		goto b
	}
	bm = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[302])))
	hh = 0
	ni = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[268])))
	nj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[215])))
	nk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[303])))
	af = Fn7645(m, bm+754752, nh, hh, ni, nj, nk)
	a = m.M
	if af == hh {
		g = b
		h = bM
		i = G
		j = c
		goto b
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = G
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bn + 1
	if bn == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	nm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nn = m.G10
	no = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[304])))
	if nm != nn {
		goto bO
	}
	np = m.Env.PyDict_SetItem(m, c, hi, af)
	a = m.M
	hj = np
bP:
	hk = 0
	if hk <= hj {
		goto bQ
	}
	k = 179
	l = hk
	n = c
	o = af
	p = 0
	goto c
bO:
	nq = m.Env.PyObject_SetItem(m, c, hi, af)
	a = m.M
	hj = nq
	goto bP
bQ:
	hl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hl {
		goto aM
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hm
	if hm != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aM:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		g = b
		h = 208
		i = 0
		j = c
		goto b
	}
	hn = 0
	aU = 208
	ho = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[305])))
	ns = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[297])))
	nt = m.Env.PyDict_SetItem(m, q, nr, ns)
	a = m.M
	if !(hn <= nt) {
		k = aU
		l = hn
		n = c
		o = q
		p = 0
		goto c
	}
	hp = 0
	hq = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[306])))
	nv = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[307])))
	nw = m.Env.PyDict_SetItem(m, q, nu, nv)
	a = m.M
	if !(hp <= nw) {
		k = aU
		l = hp
		n = c
		o = q
		p = 0
		goto c
	}
	hr = 0
	hs = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[308])))
	ny = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[307])))
	nz = m.Env.PyDict_SetItem(m, q, nx, ny)
	a = m.M
	if !(hr <= nz) {
		k = aU
		l = hr
		n = c
		o = q
		p = 0
		goto c
	}
	ht = 0
	hu = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[261])))
	nB = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[264])))
	nC = m.Env.PyDict_SetItem(m, q, nA, nB)
	a = m.M
	if !(ht <= nC) {
		k = aU
		l = ht
		n = c
		o = q
		p = 0
		goto c
	}
	hv = 0
	hw = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[265])))
	nE = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[263])))
	nF = m.Env.PyDict_SetItem(m, q, nD, nE)
	a = m.M
	if !(hv <= nF) {
		k = aU
		l = hv
		n = c
		o = q
		p = 0
		goto c
	}
	hx = 0
	bo = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[309])))
	nH = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[268])))
	nI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[215])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[310])))
	ag = Fn7645(m, bo+754768, nG, hx, nH, nI, nJ)
	a = m.M
	if ag == 0 {
		k = aU
		l = 0
		n = c
		o = q
		p = hx
		goto c
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = q
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bp + 1
	if bp == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	nL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nM = m.G10
	nN = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[249])))
	if nL != nM {
		goto bR
	}
	nO = m.Env.PyDict_SetItem(m, c, hy, ag)
	a = m.M
	hz = nO
bS:
	if 0 <= hz {
		goto bT
	}
	g = b
	h = 208
	i = ag
	j = c
	goto b
bR:
	nP = m.Env.PyObject_SetItem(m, c, hy, ag)
	a = m.M
	hz = nP
	goto bS
bT:
	hA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hA {
		goto aN
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hB
	if hB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aN:
	hC = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[218])))
	nR = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[283])))
	hD = 60
	nS = m.G8
	aw = Fn7648(m, nS, nR, nQ, c)
	a = m.M
	if aw == 0 {
		g = b
		h = hD
		i = 0
		j = c
		goto b
	}
	nT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	hE = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[215])))
	nV = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[283])))
	nW = m.Env.PyDict_SetItem(m, nU, nV, aw)
	a = m.M
	if nW < 0 {
		g = b
		h = hD
		i = aw
		j = c
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hF {
		goto aO
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hG
	if hG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aO:
	hH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hH {
		goto aP
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hI
	if hI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		goto d
	}
	hJ = 0
	hK = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[215])))
	nY = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[311])))
	nZ = m.Env.PyDict_SetItem(m, nX, nY, aV)
	a = m.M
	if !(hJ <= nZ) {
		g = b
		h = 1
		i = hJ
		j = aV
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hL {
		ah = b
		goto h
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hM
	if hM != 0 {
		ah = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ah = b
	goto h
aU:
	n7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n7 != 0 {
		ah = d
		goto h
	}
	n8 = m.G1
	n9 = m.G3
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	m.Env.PyErr_SetString(m, oa, n8+29459)
	a = m.M
	ah = d
	goto h
aW:
	ia = 0
	goto aX
}
func Fn9415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fe, ln, b, b9, d0, lo, d1, ff, lp, lq, fg, lr, fh, ls, fi, fj int32
	var fk, lt, fl, lu, fm, fn, fo, ca, fp, fq, fr, lv, fs, lw, ft, j int32
	var fu, lx, fv, ly, fw, fx, lz, fy, fz, lA, lB, lC, lD, lE, d2, lF int32
	var lG, lH, lI, cb, lJ, lK, lL, cc, lM, lN, lO, cd, fA, fB, ce, fC int32
	var fD, cf, fE, fF, cg, fG, fH, ch, fI, fJ, ci, fK, fL, cj, fM, fN int32
	var fO, i, fP, fQ, d3, lP, lQ, lR, U, fR, fS, lS, fT, lT, k, aY int32
	var f, aZ, fU, fV, lU, lV, lW, lX, fW, fX, fY, fZ, f0, d4, an, a0 int32
	var lY, f1, d5, f2, d, f3, lZ, d6, l4, a1, f4, f5, l5, l6, l7, f6 int32
	var E, f7, l8, d7, l9, a2, f8, f9, ma, mb, mc, ga, ao, md, me, d8 int32
	var d9, gb, gc, gd, ge, a3, gf, ap, gg, F, gh, gi, gj, gk, gl, gm int32
	var a4, mf, mg, mh, mi, gn, gp, ea, gq, gr, gs, gt, mj, ck, mk, G int32
	var gu, gv, ml, mm, mn, gw, H, gx, mo, eb, mp, a5, gy, gz, mq, mr int32
	var ms, gA, s, gB, mt, ec, mu, a6, gC, gD, mv, mw, mx, gE, gF, gG int32
	var my, mz, mA, gH, C, gI, mB, ed, mC, a7, gJ, gK, mD, mE, mF, gL int32
	var I, gM, mG, mH, gN, mI, mJ, mK, aq, ee, gO, gP, mL, mM, ef, eg int32
	var gQ, gR, gS, gT, ar, a8, gU, gV, e, gW, gX, gY, gZ, g0, g1, eh int32
	var g2, g3, c, mN, g4, mO, g5, mP, mQ, J, cl, cm, mR, g6, mS, g7 int32
	var mT, mU, p, as, g8, g9, mV, mW, mX, mY, ha, hb, at, hc, V, hd int32
	var mZ, he, m0, hf, m1, m2, K, a9, ei, D, hg, m3, m4, m5, hh, hi int32
	var hj, m6, m7, ba, bb, hk, hl, ej, ek, hm, hn, cn, P, W, co, h int32
	var ho, hp, hq, hr, bc, m8, m9, na, nb, hs, ht, hu, hv, nc, nd, ne int32
	var hw, nf, ng, el, cp, hx, hy, hz, hA, nh, ni, Q, nj, nk, em, en int32
	var hB, hC, hD, hE, hF, au, hG, cq, nl, X, hH, l, hI, hJ, hK, hL int32
	var hM, hN, hO, hP, nm, nn, hQ, hR, cr, hS, no, eo, cs, hT, np, hU int32
	var ep, hV, hW, bd, nq, nr, ns, nt, eq, hX, hY, hZ, nu, nv, nw, ct int32
	var h0, cu, h1, er, h2, h3, h4, h5, es, be, bf, bg, h6, h7, r, h8 int32
	var h9, nx, ny, cv, av, ia, nz, aw, nA, bh, nB, nC, ib, ic, id, ie int32
	var ig, ih, n, q, o, ii, nD, nE, et, cw, ij, ik, il, im, nF, in int32
	var nG, io, nH, nI, L, nJ, ip, nK, iq, nL, nM, g, ir, is, nN, nO int32
	var it, nP, nQ, bi, bj, iu, iv, eu, ev, iw, ix, cx, Y, bk, cy, R int32
	var iy, iz, nR, iA, nS, iB, nT, nU, Z, iC, iD, iE, iF, iG, cz, nV int32
	var nW, bl, bm, iH, iI, ew, ex, iJ, iK, bn, cA, aa, cB, cC, iL, iM int32
	var iN, iO, nX, nY, bo, bp, iP, iQ, ey, ez, iR, iS, bq, cD, ab, cE int32
	var cF, iT, iU, iV, iW, iX, nZ, n0, cG, iY, iZ, i0, i1, eA, br, i2 int32
	var i3, i4, eB, eC, eD, i5, i6, n1, n2, n3, n4, n5, eE, eF, i7, i8 int32
	var i9, ja, jb, eG, eH, eI, eJ, eK, eL, eM, ax, cH, cI, eN, jc, eO int32
	var N, jd, je, jf, jg, n6, n7, n8, n9, ac, jh, ji, jj, jk, oa, ob int32
	var eP, eQ, jl, jm, jn, jo, ay, bs, jp, jq, S, jr, js, jt, ju, jv int32
	var jw, eR, jx, jy, jz, oc, eS, od, bt, jA, jB, oe, of, og, jC, O int32
	var oh, oi, eT, eU, jD, jE, jF, jG, jH, jI, ad, az, oj, ae, jJ, T int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, aA, cJ, bu, jT, cK, eV, bv int32
	var eW, jU, bw, jV, jW, jX, bx, cL, eX, eY, jY, jZ, j0, cM, cN, cO int32
	var by, eZ, e0, e1, e2, e3, cP, j1, j2, j3, j4, j5, j6, j7, j8, j9 int32
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, bz, bA, bB, bC, t, u int32
	var v, w, x, y, z, A, B, kk, kl, e4, e5, e6, e7, e8, e9, fa int32
	var km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, bD, aB, bE, bF, bG, bH, bI, bJ, bK, bL, bM, kE, kF, af int32
	var aC, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, kG, kH, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, kI, kJ, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, fb, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, kK, kL, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, kM, kN, bY, bZ, b0, b1, b2 int32
	var b3, b4, dN, b5, b6, kO, fc, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, kP, kQ, dO, dP, ag, ah, ai, aj, ak, al, am, dQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, dR, b7, dS, k5, k6 int32
	var k7, k8, dT, k9, la, dU, lb, lc, dV, ld, le, dW, lf, lg, dX, lh int32
	var li, dY, lj, lk, dZ, ll, lm, b8 int32
	var fd, ok, ol, om, on int64
	_, _, _, _, _, _, _ = lE, lI, lL, lO, nt, nw, n5
	fe = 0
	ln = m.G0
	b = ln - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fe
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	b9 = m.G1
	ok = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = on
	if l3 == fe {
		goto ae
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d0 < 0 {
		goto d
	}
	if d0 == 0 {
		goto ae
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto af
	case 1:
		goto bB
	default:
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb + 61773
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb + 104795
	lJ = m.G13
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_Format(m, lK, cb+104387, b+16)
	a = m.M
f:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ce == 0 {
		goto p
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fC {
		goto p
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fD
	if fD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
p:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cf == 0 {
		goto q
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fE {
		goto q
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fF
	if fF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
q:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cg == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
r:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ch == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
s:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ci == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cj == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
u:
	fO = m.G1
	Fn9234(m, fO+61754, 551, fO+2736)
	a = m.M
	b8 = 0
g:
	m.G0 = b + 208
	return b8
bD:
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fP {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fP + 1
bE:
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fQ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fQ + 1
bF:
	d3 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[319])))
	U = Fn9220(m, lR, b+144, 2)
	a = m.M
	if U != 0 {
		goto bG
	}
	fR = m.G1
	Fn9234(m, fR+61754, 568, fR+2736)
	a = m.M
	dR = i
	b7 = 0
	dS = j
bH:
	k5 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < k5 {
		goto ag
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = k6
	if k6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ag:
	k7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < k7 {
		goto ah
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = k8
	if k8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ah:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dT == 0 {
		goto v
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < k9 {
		goto v
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = la
	if la != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
v:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dU == 0 {
		goto w
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lb {
		goto w
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = lc
	if lc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
w:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dV == 0 {
		goto x
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ld {
		goto x
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = le
	if le != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
x:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dW == 0 {
		goto y
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < lf {
		goto y
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = lg
	if lg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
y:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dX == 0 {
		goto z
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < lh {
		goto z
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = li
	if li != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
z:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dY == 0 {
		goto A
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < lj {
		goto A
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = lk
	if lk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
A:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dZ == 0 {
		b8 = b7
		goto g
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ll {
		b8 = b7
		goto g
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = lm
	if lm != 0 {
		b8 = b7
		goto g
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	b8 = b7
	goto g
d:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cd == 0 {
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fA {
		goto f
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fB
	if fB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto f
bI:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc + 61773
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc + 104795
	lM = m.G13
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_Format(m, lN, cc+104387, b+48)
	a = m.M
	goto d
ae:
	if l2 != 1 {
		goto bC
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d2 + 61773
	lF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lF
	lG = m.G13
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_Format(m, lH, d2+91793, b)
	a = m.M
	goto d
af:
	lp = m.G1
	lq = Fn9374(m, l3, l1+l2<<2, b+144, b+176, l2, d0, lp+61773)
	a = m.M
	if lq < 0 {
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fg != 0 {
		fj = fg
		goto bJ
	}
	lr = m.G12
	fh = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < fh {
		goto bK
	}
	ls = m.G12
	*(*int32)(unsafe.Add(a, uint32(ls))) = fh + 1
bK:
	fi = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fi
	fj = fi
bJ:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fk != 0 {
		fn = fk
		goto bL
	}
	lt = m.G5
	fl = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < fl {
		goto bM
	}
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(lu))) = fl + 1
bM:
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fm
	fn = fm
bL:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fo != 0 {
		fq = fo
		goto bN
	}
	ca = *(*int32)(unsafe.Add(a, uint32(lo)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fp + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ca
	fq = ca
bN:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fr != 0 {
		j = fr
		goto bP
	}
	lv = m.G5
	fs = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < fs {
		goto bQ
	}
	lw = m.G5
	*(*int32)(unsafe.Add(a, uint32(lw))) = fs + 1
bQ:
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ft
	j = ft
bP:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fu != 0 {
		fx = fu
		goto bR
	}
	lx = m.G5
	fv = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < fv {
		goto bS
	}
	ly = m.G5
	*(*int32)(unsafe.Add(a, uint32(ly))) = fv + 1
bS:
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fw
	fx = fw
bR:
	if l2 != 0 {
		goto bT
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if lz == 0 {
		goto bI
	}
bT:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fy != 0 {
		goto bD
	}
	fz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fz + 61773
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lB
	lC = m.G13
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_Format(m, lD, fz+91793, b+80)
	a = m.M
	goto d
bB:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ff = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ff {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = ff + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	goto af
bG:
	fS = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[318])))
	fT = 0
	lT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[317])))
	k = Fn9221(m, U, lT)
	a = m.M
	if k == fT {
		goto ai
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY + 1
	if aY == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	f = Fn9221(m, U, lS)
	a = m.M
	if f == 0 {
		goto ai
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ + 1
	if aZ == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	fU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fU {
		goto aj
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fV
	if fV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	lU = m.G12
	if j == lU {
		goto ak
	}
	lV = m.G11
	if j == lV {
		goto ak
	}
	lW = m.G5
	if j != lW {
		goto bV
	}
ak:
	lX = m.G12
	fY = base.B2i32(j == lX)
bW:
	if fY == 0 {
		goto bX
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fZ {
		d = j
		goto bY
	}
	f0 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = f0
	f1 = j
	d5 = f0
bZ:
	if 1073741823 < d5 {
		goto al
	}
	f2 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f2
	if f2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	d = f1
bY:
	f3 = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[320])))
	d6 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[321])))
	l4 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, d6, l4)
	a = m.M
	if a1 == 0 {
		goto b0
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f4 {
		E = a1
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f4 + 1
	E = a1
am:
	f7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[320])))
	d7 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[322])))
	l9 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, l8, d7, l9)
	a = m.M
	if a2 == 0 {
		goto b1
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f8 {
		ao = a2
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = f8 + 1
	ao = a2
an:
	md = *(*int32)(unsafe.Add(a, uint32(E)+4))
	me = m.G22
	if md == me {
		goto b2
	}
	a3 = E
	gf = b + 148
	ap = 0
	gg = -2147483646
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ap
	F = Fn9244(m, a3, gf, gg)
	a = m.M
	if ap == 0 {
		goto D
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gh {
		goto D
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gi
	if gi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	gj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gj {
		goto ao
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gk
	if gk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	gl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gl {
		goto ap
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gm
	if gm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ap:
	a4 = 0
	if F != 0 {
		goto b4
	}
	bz = 571
	bA = d
	bB = a4
h:
	bC = 0
	t = bz
	u = bA
	v = bB
	w = bC
	x = bC
	y = bC
	z = bC
	A = bC
	B = i
a:
	kk = m.G1
	Fn9234(m, kk+61754, t, kk+2736)
	a = m.M
	aO = 0
	aP = u
	aQ = v
	aR = w
	aS = x
	aT = y
	aU = z
	aV = A
	aW = f
	aX = B
E:
	kP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kP {
		dO = aO
		dP = aP
		ag = aQ
		ah = aR
		ai = aS
		aj = aT
		ak = aU
		al = aV
		am = aW
		dQ = aX
		goto F
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kQ
	if kQ != 0 {
		dO = aO
		dP = aP
		ag = aQ
		ah = aR
		ai = aS
		aj = aT
		ak = aU
		al = aV
		am = aW
		dQ = aX
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dO = aO
	dP = aP
	ag = aQ
	ah = aR
	ai = aS
	aj = aT
	ak = aU
	al = aV
	am = aW
	dQ = aX
F:
	if am == 0 {
		goto G
	}
	kR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kR {
		goto G
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kS
	if kS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	if ah == 0 {
		goto H
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kT {
		goto H
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kU
	if kU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	kV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kV {
		goto I
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kW
	if kW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if aj == 0 {
		goto J
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kX {
		goto J
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kY
	if kY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	if ai == 0 {
		goto K
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kZ {
		goto K
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = k0
	if k0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if ak == 0 {
		goto L
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < k1 {
		goto L
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = k2
	if k2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if ag == 0 {
		goto M
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k3 {
		goto M
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = k4
	if k4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	dR = dQ
	b7 = dO
	dS = dP
	goto bH
i:
	kO = m.G1
	Fn9234(m, kO+61754, dN, kO+2736)
	a = m.M
	fc = 0
	if k == fc {
		dO = fc
		dP = bY
		ag = bZ
		ah = b0
		ai = b1
		aj = b2
		ak = b3
		al = b4
		am = b5
		dQ = b6
		goto F
	}
	aO = fc
	aP = bY
	aQ = bZ
	aR = b0
	aS = b1
	aT = b2
	aU = b3
	aV = b4
	aW = b5
	aX = b6
	goto E
aq:
	kM = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kM {
		bY = dC
		bZ = dD
		b0 = dE
		b1 = dF
		b2 = dG
		b3 = dH
		b4 = dI
		dN = dJ
		b5 = dK
		b6 = dL
		goto i
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = kN
	if kN != 0 {
		bY = dC
		bZ = dD
		b0 = dE
		b1 = dF
		b2 = dG
		b3 = dH
		b4 = dI
		dN = dJ
		b5 = dK
		b6 = dL
		goto i
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	bY = dC
	bZ = dD
	b0 = dE
	b1 = dF
	b2 = dG
	b3 = dH
	b4 = dI
	dN = dJ
	b5 = dK
	b6 = dL
	goto i
j:
	if bX == 0 {
		bY = bN
		bZ = bO
		b0 = bP
		b1 = bQ
		b2 = bR
		b3 = bS
		b4 = bT
		dN = bU
		b5 = bV
		b6 = bW
		goto i
	}
	dC = bN
	dD = bO
	dE = bP
	dF = bQ
	dG = bR
	dH = bS
	dI = bT
	dJ = bU
	dK = bV
	dL = bW
	dM = bX
	goto aq
ar:
	kK = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < kK {
		bN = dq
		bO = dr
		bP = ds
		bQ = dt
		bR = du
		bS = dv
		bT = dw
		bU = dx
		bV = dy
		bW = dz
		bX = dB
		goto j
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = kL
	if kL != 0 {
		bN = dq
		bO = dr
		bP = ds
		bQ = dt
		bR = du
		bS = dv
		bT = dw
		bU = dx
		bV = dy
		bW = dz
		bX = dB
		goto j
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	bN = dq
	bO = dr
	bP = ds
	bQ = dt
	bR = du
	bS = dv
	bT = dw
	bU = dx
	bV = dy
	bW = dz
	bX = dB
	goto j
e:
	fb = 0
	if aM == fb {
		bN = aD
		bO = fb
		bP = aE
		bQ = aF
		bR = aG
		bS = aH
		bT = aI
		bU = aJ
		bV = aK
		bW = aL
		bX = aN
		goto j
	}
	dq = aD
	dr = fb
	ds = aE
	dt = aF
	du = aG
	dv = aH
	dw = aI
	dx = aJ
	dy = aK
	dz = aL
	dA = aM
	dB = aN
	goto ar
as:
	kI = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kI {
		aD = df
		aE = dg
		aF = dh
		aG = di
		aH = dj
		aI = dk
		aJ = dl
		aK = dm
		aL = dn
		aM = do
		aN = dp
		goto e
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kJ
	if kJ != 0 {
		aD = df
		aE = dg
		aF = dh
		aG = di
		aH = dj
		aI = dk
		aJ = dl
		aK = dm
		aL = dn
		aM = do
		aN = dp
		goto e
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	aD = df
	aE = dg
	aF = dh
	aG = di
	aH = dj
	aI = dk
	aJ = dl
	aK = dm
	aL = dn
	aM = do
	aN = dp
	goto e
N:
	if c2 == 0 {
		aD = c3
		aE = c4
		aF = c5
		aG = c6
		aH = c7
		aI = c8
		aJ = c9
		aK = da
		aL = db
		aM = dc
		aN = dd
		goto e
	}
	de = c2
	df = c3
	dg = c4
	dh = c5
	di = c6
	dj = c7
	dk = c8
	dl = c9
	dm = da
	dn = db
	do = dc
	dp = dd
	goto as
k:
	kG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kG {
		goto at
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kH
	if kH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
at:
	c2 = cQ
	c3 = cR
	c4 = cT
	c5 = cS
	c6 = cU
	c7 = cW
	c8 = cV
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	goto N
l:
	kE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kE {
		goto au
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kF
	if kF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
au:
	af = 0
	if bD == af {
		c2 = bE
		c3 = bF
		c4 = bG
		c5 = af
		c6 = af
		c7 = af
		c8 = bH
		c9 = bI
		da = bJ
		db = bK
		dc = bL
		dd = bM
		goto N
	}
	aC = bD
	cQ = bE
	cR = bF
	cS = af
	cT = bG
	cU = af
	cV = bH
	cW = af
	cX = bI
	cY = bJ
	cZ = bK
	c0 = bL
	c1 = bM
	goto k
av:
	kD = 0
	bD = ku
	aB = kv
	bE = kw
	bF = kx
	bG = ky
	bH = kz
	bI = kA
	bJ = kB
	bK = kC
	bL = kD
	bM = kD
	goto l
aw:
	ku = km
	kv = kn
	kw = 0
	kx = ko
	ky = kp
	kz = kq
	kA = kr
	kB = ks
	kC = kt
	goto av
O:
	km = 0
	kn = e4
	ko = e5
	kp = e6
	kq = e7
	kr = e8
	ks = e9
	kt = fa
	goto aw
ai:
	kl = 0
	e4 = U
	e5 = j
	e6 = fT
	e7 = kl
	e8 = 568
	e9 = kl
	fa = i
	goto O
ax:
	bz = 570
	bA = j
	bB = kj
	goto h
bV:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fX < fW {
		kj = fW
		goto ax
	}
	fY = fX
	goto bW
bX:
	d4 = 0
	an = m.Env.PySet_New(m, d4)
	a = m.M
	if an == d4 {
		kj = d4
		goto ax
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	if a0 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0
	if a0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	lY = *(*int32)(unsafe.Add(a, uint32(j)))
	f1 = an
	d5 = lY
	goto bZ
ay:
	bz = 571
	bA = d
	bB = 0
	goto h
b0:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto b5
	}
	l5 = m.G17
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, f5, l6)
	a = m.M
	if l7 == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	f6 = Fn9237(m, d6)
	a = m.M
	if f6 == 0 {
		goto ay
	}
	E = f6
	goto am
az:
	ki = 0
	aC = j9
	cQ = ka
	cR = d
	cS = kb
	cT = kc
	cU = kd
	cV = ke
	cW = kf
	cX = kg
	cY = f
	cZ = kh
	c0 = ki
	c1 = ki
	goto k
aA:
	j9 = j1
	ka = 0
	kb = j2
	kc = j3
	kd = j4
	ke = j5
	kf = j6
	kg = j7
	kh = j8
	goto az
Q:
	cP = 0
	j1 = e0
	j2 = cP
	j3 = e1
	j4 = cP
	j5 = cP
	j6 = cP
	j7 = e2
	j8 = e3
	goto aA
aB:
	e0 = E
	e1 = 0
	e2 = 571
	e3 = i
	goto Q
b1:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto b6
	}
	ma = m.G17
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, f9, mb)
	a = m.M
	if mc == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	ga = Fn9237(m, d7)
	a = m.M
	if ga == 0 {
		goto aB
	}
	ao = ga
	goto an
b2:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < gb {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = gb + 1
b7:
	gc = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < gc {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = gc + 1
b8:
	gd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gd {
		goto aC
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ge
	if ge != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	a3 = d8
	gf = b + 144
	ap = d9
	gg = 3
	goto b3
b4:
	mf = m.G12
	if F == mf {
		goto aD
	}
	mg = m.G11
	if F == mg {
		goto aD
	}
	mh = m.G5
	if F != mh {
		goto b9
	}
aD:
	mi = m.G12
	gq = base.B2i32(F == mi)
ca:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto aE
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gs
	if gs != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	gt = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[320])))
	ck = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[323])))
	mk = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, mj, ck, mk)
	a = m.M
	if gq == 0 {
		goto cb
	}
	if G == 0 {
		goto cc
	}
	gu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gu {
		H = G
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gu + 1
	H = G
aF:
	gx = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[320])))
	eb = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[324])))
	mp = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mo, eb, mp)
	a = m.M
	if a5 == 0 {
		goto cd
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gy {
		s = a5
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gy + 1
	s = a5
aG:
	gB = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[320])))
	ec = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[322])))
	mu = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, mt, ec, mu)
	a = m.M
	if a6 == 0 {
		goto ce
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gC {
		N = a6
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gC + 1
	N = a6
aH:
	jd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+52))
	jf = *(*int32)(unsafe.Add(a, uint32(jd)+56))
	if jf == 0 {
		goto aI
	}
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	if jg == 0 {
		goto aI
	}
	n6 = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, s, N)
	a = m.M
	ac = n6
aJ:
	if ac == 0 {
		cL = N
		goto aK
	}
	jh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jh {
		goto aL
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ji
	if ji != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aL:
	jj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jj {
		goto aM
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jk
	if jk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aM:
	oa = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ob = m.G22
	if oa == ob {
		goto cf
	}
	ay = 0
	bs = H
	jp = b + 148
	jq = -2147483646
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	S = Fn9244(m, bs, jp, jq)
	a = m.M
	if ay == 0 {
		goto R
	}
	jr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jr {
		goto R
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = js
	if js != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
R:
	jt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jt {
		goto aN
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ju
	if ju != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	jv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jv {
		goto aO
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jw
	if jw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aO:
	eR = 0
	if S == eR {
		eZ = eR
		goto S
	}
	jx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jx {
		goto aP
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jy
	if jy != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	jz = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[320])))
	eS = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[325])))
	od = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, oc, eS, od)
	a = m.M
	if bt == 0 {
		goto ch
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jA {
		O = bt
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = jA + 1
	O = bt
aQ:
	oh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oi = m.G22
	if oh == oi {
		goto ci
	}
	jH = -2147483647
	jI = b + 148
	ad = 0
	az = O
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	oj = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[326])))
	if ae == 0 {
		jR = ad
		jS = az
		goto ck
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jJ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = jJ + 1
cl:
	T = m.Env.PyObject_Vectorcall(m, az, jI, jH, ae)
	a = m.M
	if ad == 0 {
		goto T
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jK {
		goto T
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jL
	if jL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	jM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jM {
		goto aR
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jN
	if jN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	jO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jO {
		goto aS
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jP
	if jP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	if T != 0 {
		goto cm
	}
	jQ = 0
	jR = jQ
	jS = jQ
ck:
	aA = 0
	c2 = jR
	c3 = d
	c4 = aA
	c5 = aA
	c6 = aA
	c7 = aA
	c8 = aA
	c9 = 573
	da = f
	db = S
	dc = aA
	dd = jS
	goto N
S:
	bz = 572
	bA = d
	bB = eZ
	goto h
m:
	by = 0
	de = H
	df = d
	dg = by
	dh = by
	di = by
	dj = by
	dk = by
	dl = cM
	dm = f
	dn = i
	do = cN
	dp = cO
	goto as
aT:
	j0 = 0
	cM = 572
	cN = j0
	cO = j0
	goto m
aK:
	eX = 0
	eY = 572
	jY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jY {
		cM = eY
		cN = cL
		cO = eX
		goto m
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jZ
	if jZ != 0 {
		cM = eY
		cN = cL
		cO = eX
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cM = eY
	cN = cL
	cO = eX
	goto m
aU:
	bx = 0
	t = jV
	u = d
	v = jW
	w = bx
	x = bx
	y = bx
	z = bx
	A = bx
	B = jX
	goto a
aV:
	cL = 0
	goto aK
U:
	bz = 575
	bA = d
	bB = eO
	goto h
aW:
	jc = 0
	e4 = C
	e5 = d
	e6 = jc
	e7 = jc
	e8 = 575
	e9 = f
	fa = i
	goto O
n:
	eN = 0
	t = cH
	u = d
	v = cI
	w = c
	x = eN
	y = eN
	z = eN
	A = h
	B = e
	goto a
aX:
	ax = 0
	if eG == ax {
		aD = d
		aE = eH
		aF = ax
		aG = ax
		aH = ax
		aI = eI
		aJ = eJ
		aK = f
		aL = eK
		aM = eL
		aN = eM
		goto e
	}
	bD = ax
	aB = eG
	bE = ax
	bF = d
	bG = eH
	bH = eI
	bI = eJ
	bJ = f
	bK = eK
	bL = eL
	bM = eM
	goto l
b9:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gn <= gp {
		gq = gp
		goto ca
	}
	ea = 0
	eG = F
	eH = ea
	eI = ea
	eJ = 571
	eK = i
	eL = ea
	eM = gn
	goto aX
cb:
	if G == 0 {
		goto cn
	}
	gF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gF {
		C = G
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gF + 1
	C = G
aY:
	gI = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[320])))
	ed = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[324])))
	mC = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, mB, ed, mC)
	a = m.M
	if a7 == 0 {
		goto co
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gJ {
		I = a7
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gJ + 1
	I = a7
aZ:
	gM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mG = m.G10
	mH = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[327])))
	if gM == mG {
		goto cp
	}
	mI = m.G38
	if gM != mI {
		goto cq
	}
cp:
	mJ = Fn9223(m, I, gN)
	a = m.M
	aq = mJ
cr:
	if aq != 0 {
		goto cs
	}
	ee = 0
	ku = ee
	kv = C
	kw = I
	kx = d
	ky = ee
	kz = ee
	kA = 575
	kB = f
	kC = i
	goto av
cc:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto ct
	}
	ml = m.G17
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, gv, mm)
	a = m.M
	if mn == 0 {
		eZ = a4
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	gw = Fn9237(m, ck)
	a = m.M
	if gw == 0 {
		eZ = a4
		goto S
	}
	H = gw
	goto aF
cd:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cu
	}
	mq = m.G17
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_GivenExceptionMatches(m, gz, mr)
	a = m.M
	if ms == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	gA = Fn9237(m, eb)
	a = m.M
	if gA == 0 {
		goto aT
	}
	s = gA
	goto aG
ce:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto cv
	}
	mv = m.G17
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, gD, mw)
	a = m.M
	if mx == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	gE = Fn9237(m, ec)
	a = m.M
	if gE != 0 {
		N = gE
		goto aH
	}
	goto aV
cn:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto cw
	}
	my = m.G17
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, gG, mz)
	a = m.M
	if mA == 0 {
		eO = a4
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	gH = Fn9237(m, ck)
	a = m.M
	if gH == 0 {
		eO = a4
		goto U
	}
	C = gH
	goto aY
co:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK == 0 {
		goto cx
	}
	mD = m.G17
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, gK, mE)
	a = m.M
	if mF == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	gL = Fn9237(m, ed)
	a = m.M
	if gL == 0 {
		goto aW
	}
	I = gL
	goto aZ
cq:
	mK = m.Env.PyObject_GetItem(m, I, gN)
	a = m.M
	aq = mK
	goto cr
cs:
	gO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gO {
		goto a0
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gP
	if gP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a0:
	mL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mM = m.G22
	if mL == mM {
		goto cy
	}
	ar = 0
	a8 = C
	gU = b + 148
	gV = -2147483646
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ar
	e = Fn9244(m, a8, gU, gV)
	a = m.M
	if ar == 0 {
		goto V
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gW {
		goto V
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gX
	if gX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	gY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gY {
		goto a1
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gZ
	if gZ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a1:
	g0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g0 {
		goto a2
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = g1
	if g1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a2:
	eh = 0
	if e == eh {
		eO = eh
		goto U
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g2 {
		goto a3
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g3
	if g3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto cA
	}
	jV = 576
	jW = eh
	jX = e
	goto aU
cy:
	ef = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < gQ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = gQ + 1
cB:
	gR = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < gR {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = gR + 1
cC:
	gS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gS {
		goto a4
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gT
	if gT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	ar = eg
	a8 = ef
	gU = b + 144
	gV = 3
	goto cz
cA:
	mN = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[328])))
	mO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if g5 == 0 {
		goto cD
	}
	mP = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, e, g4)
	a = m.M
	J = mP
cE:
	cl = 576
	cm = 0
	if J == cm {
		e0 = c
		e1 = cm
		e2 = cl
		e3 = e
		goto Q
	}
	mR = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[329])))
	mS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if g7 == 0 {
		goto cF
	}
	mT = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, J, g6)
	a = m.M
	p = mT
cG:
	if p != 0 {
		goto cH
	}
	as = 0
	aC = c
	cQ = as
	cR = d
	cS = as
	cT = cm
	cU = as
	cV = as
	cW = as
	cX = cl
	cY = f
	cZ = e
	c0 = J
	c1 = as
	goto k
cD:
	mQ = m.Env.PyObject_GetAttr(m, e, g4)
	a = m.M
	J = mQ
	goto cE
cF:
	mU = m.Env.PyObject_GetAttr(m, J, g6)
	a = m.M
	p = mU
	goto cG
cH:
	g8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g8 {
		goto a5
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g9
	if g9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	mV = m.G12
	if p == mV {
		goto a6
	}
	mW = m.G11
	if p == mW {
		goto a6
	}
	mX = m.G5
	if p != mX {
		goto cI
	}
a6:
	mY = m.G12
	hc = base.B2i32(p == mY)
cJ:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if hc != 0 {
		goto cK
	}
	if 1073741823 < V {
		goto a7
	}
	hd = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hd
	if hd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a7:
	mZ = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[330])))
	m0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(m0)+72))
	if hf == 0 {
		goto cL
	}
	m1 = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, e, he)
	a = m.M
	K = m1
cM:
	if K == 0 {
		e0 = c
		e1 = cm
		e2 = cl
		e3 = e
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		D = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a9 + 1
	if a9 == 1073741823 {
		D = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 == 0 {
		ei = K
		goto a8
	}
	D = K
c:
	hg = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[329])))
	m5 = m.Env.PyDict_SetItem(m, c, m4, D)
	a = m.M
	if hg <= m5 {
		goto cN
	}
	km = c
	kn = D
	ko = d
	kp = hg
	kq = 0
	kr = 576
	ks = f
	kt = e
	goto aw
cI:
	ha = 0
	hb = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if ha <= hb {
		hc = hb
		goto cJ
	}
	at = 0
	aC = c
	cQ = at
	cR = d
	cS = at
	cT = at
	cU = at
	cV = ha
	cW = at
	cX = cl
	cY = f
	cZ = e
	c0 = at
	c1 = p
	goto k
a8:
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	D = ei
	goto c
cK:
	if 1073741823 < V {
		D = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	if V == 1073741823 {
		D = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		D = p
		goto c
	}
	ei = p
	goto a8
cL:
	m2 = m.Env.PyObject_GetAttr(m, e, he)
	a = m.M
	K = m2
	goto cM
cN:
	hh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hh {
		goto a9
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hi
	if hi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a9:
	hj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hj + 1
cO:
	m6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m7 = m.G22
	if m6 == m7 {
		goto cP
	}
	cn = b + 148
	P = 0
	W = k
	co = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	h = Fn9244(m, W, cn, co)
	a = m.M
	if P == 0 {
		goto X
	}
	ho = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ho {
		goto X
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hp
	if hp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	hq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hq {
		goto ba
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hr
	if hr != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	if h != 0 {
		goto cQ
	}
	bc = 0
	t = 577
	u = d
	v = bc
	w = c
	x = bc
	y = bc
	z = bc
	A = bc
	B = e
	goto a
cP:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hk {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hk + 1
cR:
	hl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hl {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hl + 1
cS:
	ej = 2
	ek = b + 144
	hm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hm {
		cn = ek
		P = bb
		W = ba
		co = ej
		goto W
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hn
	if hn != 0 {
		cn = ek
		P = bb
		W = ba
		co = ej
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cn = ek
	P = bb
	W = ba
	co = ej
	goto W
cQ:
	m8 = m.G12
	if h == m8 {
		goto bb
	}
	m9 = m.G11
	if h == m9 {
		goto bb
	}
	na = m.G5
	if h != na {
		goto cT
	}
bb:
	nb = m.G12
	hu = base.B2i32(h == nb)
cU:
	if hu == 0 {
		goto bc
	}
	hv = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[331])))
	ne = m.Env.PyObject_SetItem(m, c, nd, h)
	a = m.M
	if hv <= ne {
		goto bc
	}
	cH = 579
	cI = hv
	goto n
cT:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if hs <= ht {
		hu = ht
		goto cU
	}
	cH = 578
	cI = hs
	goto n
bc:
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	el = 0
	cp = m.Env.PyObject_VectorcallMethod(m, ng, b+144, int32(-2147483646), el)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bd:
	if cp == 0 {
		cH = 580
		cI = el
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hz {
		goto be
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hA
	if hA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
be:
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[333])))
	Q = Fn9222(m, ni)
	a = m.M
	if Q == 0 {
		cH = 581
		cI = el
		goto n
	}
	nj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nk = m.G22
	if nj == nk {
		goto cW
	}
	hF = b + 144 | 4
	au = Q
	hG = -2147483647
	cq = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	nl = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[334])))
	if X == 0 {
		hN = au
		hO = cq
		goto cY
	}
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hH {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = hH + 1
cZ:
	l = m.Env.PyObject_Vectorcall(m, au, hF, hG, X)
	a = m.M
	Fn9202(m, cq)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hI {
		goto bf
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hJ
	if hJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bf:
	hK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hK {
		goto bg
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hL
	if hL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bg:
	if l != 0 {
		goto c0
	}
	hM = 0
	hN = hM
	hO = hM
cY:
	i8 = hN
	i9 = 581
	ja = 0
	jb = hO
c1:
	eG = i8
	eH = c
	eI = h
	eJ = i9
	eK = e
	eL = ja
	eM = jb
	goto aX
cW:
	em = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hB {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hB + 1
c2:
	hC = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hC {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hC + 1
c3:
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto bh
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	hF = b + 144
	au = em
	hG = 2
	cq = en
	goto cX
c0:
	hP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nm = m.G32
	if hP == nm {
		goto c4
	}
	nn = m.G37
	if hP != nn {
		goto c5
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hQ != 3 {
		bd = hQ
		goto bi
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hS {
		eo = hR
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hS + 1
	no = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eo = no
c6:
	cs = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hT {
		hU = eo
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hT + 1
	np = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hU = np
c7:
	ep = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(ep)))
	if hV <= 1073741823 {
		h3 = hV
		h4 = cs
		h5 = cr
		es = ep
		goto bj
	}
	be = cs
	bf = cr
	bg = ep
bk:
	h6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h6 {
		n = be
		q = bf
		o = bg
		goto o
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h7
	if h7 == 0 {
		id = l
		ie = be
		ig = bf
		ih = bg
		goto bl
	}
	n = be
	q = bf
	o = bg
o:
	ii = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ii {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ii + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	et = 0
	cw = m.Env.PyObject_VectorcallMethod(m, nE, b+144, int32(-2147483646), et)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ij {
		goto bm
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ik
	if ik != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	if cw != 0 {
		goto c9
	}
	t = 589
	u = d
	v = et
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
Y:
	i7 = 0
	j1 = l
	j2 = i7
	j3 = c
	j4 = eE
	j5 = h
	j6 = i7
	j7 = eF
	j8 = e
	goto aA
Z:
	i5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i5 {
		goto bn
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i6
	if i6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bn:
	n1 = Fn9383(m)
	a = m.M
	if n1 != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eB
	n2 = m.G1
	n3 = m.G26
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, n2+41674, b+128)
	a = m.M
da:
	i8 = av
	i9 = 581
	ja = eD
	jb = 0
	goto c1
bl:
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
	n = ie
	q = ig
	o = ih
	goto o
db:
	h8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h8 {
		goto bo
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h9
	if h9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bo:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ny)+112))
	av = m.T0[cv].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if av != 0 {
		goto dc
	}
	ia = 0
	eB = nx + 21106
	eC = ia
	eD = ia
	goto Z
bp:
	eE = 0
	eF = 581
	goto Y
c5:
	r = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if r != 0 {
		goto db
	}
	goto bp
bj:
	*(*int32)(unsafe.Add(a, uint32(es))) = h3 + 1
	be = h4
	bf = h5
	bg = es
	goto bk
dd:
	ct = *(*int32)(unsafe.Add(a, uint32(l)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < h0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = h0 + 1
de:
	cu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < h1 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = h1 + 1
df:
	er = *(*int32)(unsafe.Add(a, uint32(l)+24))
	h2 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741824 <= h2 {
		be = cu
		bf = ct
		bg = er
		goto bk
	}
	h3 = h2
	h4 = cu
	h5 = ct
	es = er
	goto bj
bi:
	if bd < 4 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	nq = m.G1
	nr = m.G26
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = m.Env.PyErr_Format(m, ns, nq+104471, b+96)
	a = m.M
	goto bp
c4:
	hW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hW == 3 {
		goto dd
	}
	bd = hW
	goto bi
dg:
	eq = 0
	hX = 581
	if bd < eq {
		eE = eq
		eF = hX
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	hY = m.G1
	if bd == 1 {
		goto dh
	}
	hZ = 21106
di:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hY + hZ
	nu = m.G26
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_Format(m, nv, hY+41674, b+112)
	a = m.M
	eE = eq
	eF = hX
	goto Y
dh:
	hZ = 104795
	goto di
dc:
	nz = m.G1
	aw = m.T0[cv].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aw == 0 {
		eB = nz + 104795
		eC = 1
		eD = 0
		goto Z
	}
	nA = m.G1
	bh = m.T0[cv].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bh == 0 {
		eB = nA + 21106
		eC = 2
		eD = aw
		goto Z
	}
	nB = m.T0[cv].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	nC = Fn9381(m, nB, 3)
	a = m.M
	if !(0 <= nC) {
		bD = 0
		aB = av
		bE = r
		bF = d
		bG = c
		bH = h
		bI = 581
		bJ = f
		bK = e
		bL = aw
		bM = bh
		goto l
	}
	ib = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ib {
		n = aw
		q = av
		o = bh
		goto o
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ic
	if ic != 0 {
		n = aw
		q = av
		o = bh
		goto o
	}
	id = r
	ie = aw
	ig = av
	ih = bh
	goto bl
c9:
	il = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < il {
		goto bq
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = im
	if im != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bq:
	nF = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[328])))
	nG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if io == 0 {
		goto dj
	}
	nH = m.T0[io].(func(*base.Module, int32, int32) int32)(m, e, in)
	a = m.M
	L = nH
dk:
	if L != 0 {
		goto dl
	}
	t = 590
	u = d
	v = et
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
dj:
	nI = m.Env.PyObject_GetAttr(m, e, in)
	a = m.M
	L = nI
	goto dk
dl:
	nJ = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[336])))
	nK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if iq == 0 {
		goto dm
	}
	nL = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, L, ip)
	a = m.M
	g = nL
dn:
	if g != 0 {
		goto do
	}
	j9 = L
	ka = 0
	kb = n
	kc = c
	kd = q
	ke = h
	kf = o
	kg = 590
	kh = e
	goto az
dm:
	nM = m.Env.PyObject_GetAttr(m, L, ip)
	a = m.M
	g = nM
	goto dn
do:
	ir = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ir {
		goto br
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = is
	if is != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
br:
	nN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+64))
	if nO == 0 {
		goto dp
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < it {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = it + 1
dq:
	nP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nQ = m.G22
	if nP == nQ {
		goto dr
	}
	cx = b + 148
	Y = f
	bk = 0
	cy = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	R = Fn9244(m, Y, cx, cy)
	a = m.M
	Fn9202(m, bk)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iy {
		goto bs
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iz
	if iz != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bs:
	if R != 0 {
		goto ds
	}
	t = 592
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
b:
	br = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if br != 0 {
		goto dt
	}
	t = 598
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
ab:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	goto b
dp:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iX {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iX + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	cG = m.Env.PyObject_VectorcallMethod(m, n0, b+144, int32(-2147483646), int32(0))
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iY {
		goto bt
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ
	if iZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bt:
	if cG != 0 {
		goto dv
	}
	t = 597
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
dr:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iu {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iu + 1
dw:
	iv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iv {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = iv + 1
dx:
	eu = 2
	ev = b + 144
	iw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iw {
		cx = ev
		Y = bi
		bk = bj
		cy = eu
		goto aa
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ix
	if ix != 0 {
		cx = ev
		Y = bi
		bk = bj
		cy = eu
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	cx = ev
	Y = bi
	bk = bj
	cy = eu
	goto aa
ds:
	nR = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[337])))
	nS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if iB == 0 {
		goto dy
	}
	nT = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, R, iA)
	a = m.M
	Z = nT
dz:
	if Z != 0 {
		goto dA
	}
	dC = d
	dD = g
	dE = c
	dF = n
	dG = q
	dH = o
	dI = h
	dJ = 592
	dK = f
	dL = e
	dM = R
	goto aq
dy:
	nU = m.Env.PyObject_GetAttr(m, R, iA)
	a = m.M
	Z = nU
	goto dz
dA:
	iC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iC {
		goto bu
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iD
	if iD != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bu:
	iE = m.Env.PyObject_Size(m, Z)
	a = m.M
	if iE == -1 {
		dq = d
		dr = g
		ds = c
		dt = n
		du = q
		dv = o
		dw = h
		dx = 592
		dy = f
		dz = e
		dA = Z
		dB = 0
		goto ar
	}
	iF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iF {
		goto bv
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iG
	if iG != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bv:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if iE != 1 {
		goto dB
	}
	if 1073741823 < cz {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cz + 1
dC:
	nV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nW = m.G22
	if nV == nW {
		goto dD
	}
	bn = 0
	cA = b + 148
	aa = g
	cB = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	cC = Fn9244(m, aa, cA, cB)
	a = m.M
	Fn9202(m, bn)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iL {
		goto bw
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iM
	if iM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bw:
	if cC != 0 {
		goto dE
	}
	t = 593
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
dB:
	if 1073741823 < cz {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cz + 1
dF:
	nX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nY = m.G22
	if nX == nY {
		goto dG
	}
	bq = 0
	cD = b + 148
	ab = g
	cE = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	cF = Fn9244(m, ab, cD, cE)
	a = m.M
	Fn9202(m, bq)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iT {
		goto bx
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iU
	if iU != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bx:
	if cF != 0 {
		goto dH
	}
	t = 595
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
dD:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iH {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = iH + 1
dI:
	iI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iI {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iI + 1
dJ:
	ew = 2
	ex = b + 144
	iJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iJ {
		bn = bm
		cA = ex
		aa = bl
		cB = ew
		goto ac
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iK
	if iK != 0 {
		bn = bm
		cA = ex
		aa = bl
		cB = ew
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bn = bm
	cA = ex
	aa = bl
	cB = ew
	goto ac
dE:
	iN = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iN {
		goto b
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iO
	if iO == 0 {
		eA = cC
		goto ab
	}
	goto b
dG:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iP {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = iP + 1
dK:
	iQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iQ {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iQ + 1
dL:
	ey = 3
	ez = b + 144
	iR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iR {
		bq = bp
		cD = ez
		ab = bo
		cE = ey
		goto ad
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iS
	if iS != 0 {
		bq = bp
		cD = ez
		ab = bo
		cE = ey
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bq = bp
	cD = ez
	ab = bo
	cE = ey
	goto ad
dH:
	iV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < iV {
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = iW
	if iW == 0 {
		eA = cF
		goto ab
	}
	goto b
dv:
	i0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < i0 {
		goto b
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = i1
	if i1 != 0 {
		goto b
	}
	eA = cG
	goto ab
dt:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i2 + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = c
	i3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i3 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i3 + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(br)+20)) = n
	i4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i4 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = i4 + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(br)+24)) = o
	aO = br
	aP = d
	aQ = g
	aR = c
	aS = n
	aT = q
	aU = o
	aV = h
	aW = f
	aX = e
	goto E
aI:
	if je == 0 {
		goto dP
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(je)+12))
	if n7 != 0 {
		n8 = Fn9238(m, s, N)
		a = m.M
		ac = n8
		goto aJ
	}
dP:
	n9 = Fn9239(m, s, N)
	a = m.M
	ac = n9
	goto aJ
cf:
	eP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jl {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jl + 1
dQ:
	jm = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jm {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = jm + 1
dR:
	jn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jn {
		goto by
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jo
	if jo != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
by:
	ay = eQ
	bs = eP
	jp = b + 144
	jq = 3
	goto cg
bz:
	jV = 573
	jW = eR
	jX = S
	goto aU
ch:
	jB = m.Env.PyErr_Occurred(m)
	a = m.M
	if jB == 0 {
		goto dS
	}
	oe = m.G17
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_GivenExceptionMatches(m, jB, of)
	a = m.M
	if og == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	jC = Fn9237(m, eS)
	a = m.M
	if jC == 0 {
		goto bz
	}
	O = jC
	goto aQ
ci:
	eT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(O)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jD {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jD + 1
dT:
	jE = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jE {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jE + 1
dU:
	jF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jF {
		goto bA
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jG
	if jG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bA:
	jH = 2
	jI = b + 144
	ad = eU
	az = eT
	goto cj
cm:
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		bu = 0
		t = 574
		u = d
		v = bu
		w = T
		x = bu
		y = bu
		z = bu
		A = bu
		B = S
		goto a
	}
	jT = 574
	cK = 0
	eV = m.Env.PySet_New(m, cK)
	a = m.M
	if eV == cK {
		e4 = cJ
		e5 = d
		e6 = T
		e7 = cK
		e8 = jT
		e9 = f
		fa = S
		goto O
	}
	bv = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bv == 0 {
		eW = 0
		bD = eW
		aB = cJ
		bE = eW
		bF = d
		bG = T
		bH = cK
		bI = jT
		bJ = f
		bK = S
		bL = eW
		bM = eV
		goto l
	}
	jU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jU {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = jU + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = eV
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = T
	bw = 0
	aO = bv
	aP = d
	aQ = bw
	aR = T
	aS = bw
	aT = bw
	aU = bw
	aV = bw
	aW = f
	aX = S
	goto E
}
