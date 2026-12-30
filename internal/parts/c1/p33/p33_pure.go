//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p32"
	"unsafe"
)

func Fn242(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 814672+a, int32(0), int32(122480))
	return
}
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, ji, b, c, bD, dC, jj, jk, jl, dD, jm, S, jn, dE, jo, jp int32
	var jq, jr, js, bE, bF, dF, dG, dH, dI, dJ, dK, dL, dM, jt, k, bG int32
	var dN, dO, bi, cw, dP, dQ, cx, T, cy, dR, ju, jv, jw, jx, dS, dT int32
	var aF, jy, dU, dV, jz, jA, dW, e, dX, jB, dY, dZ, d0, aG, d1, d2 int32
	var d3, bH, jC, aH, d4, jD, bI, bJ, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, bK, bL, ee, ef, cz, eg, eh, ei, ej, ek, cA, bj, jE, cB, aI int32
	var jF, el, cC, em, cD, en, jG, aa, s, t, eo, bM, ep, jH, jI, jJ int32
	var eq, jK, U, jL, jM, bN, bO, er, es, et, eu, ev, ew, ex, ey, d int32
	var bP, ez, eA, aT, cE, eB, eC, jN, eD, jO, jP, eE, eF, bQ, eG, jQ int32
	var cF, bk, eH, jR, cG, bl, eI, jS, eJ, bR, eK, eL, bm, jT, jU, jV int32
	var jW, cH, eM, eN, eO, jX, jY, jZ, bS, eP, bn, eQ, bo, eR, bT, eS int32
	var eT, v, j0, j1, bp, ab, j2, bq, j3, br, j4, bs, j5, j6, eU, eV int32
	var i, j, u, g, bt, j7, j8, cI, j9, ka, eW, eX, kb, kc, kd, ke int32
	var D, bU, cJ, kf, kg, eY, eZ, kh, ki, kj, e0, kk, kl, cK, km, kn int32
	var e1, e2, ko, kp, kq, cL, kr, ks, e3, V, e4, kt, ku, kv, e5, kw int32
	var kx, aU, cM, e6, e7, e8, ky, kz, kA, kB, kC, kD, kE, kF, W, e9 int32
	var kG, kH, kI, kJ, fa, kK, kL, aV, cN, fb, fc, fd, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, kU, kV, cO, cP, fe, ff, fg, fh, kW, fi, fj, kX int32
	var aW, aX, ac, aJ, kY, cQ, bV, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var kZ, ft, k0, fu, k1, k2, k3, fv, k4, k5, k6, k7, aY, fw, fx, k8 int32
	var ad, fy, bu, k9, fz, O, fA, aK, cR, bW, fB, fC, fD, fE, bX, fF int32
	var fG, fH, fI, fJ, fK, la, fL, lb, fM, lc, ld, le, fN, lf, lg, lh int32
	var li, aZ, fO, fP, cS, fQ, fR, fS, bY, bZ, fT, fU, lj, lk, ll, lm int32
	var ln, fV, fW, fX, fY, fZ, f0, f1, f2, cT, ae, af, ag, bv, l, n int32
	var o, p, q, F, r, w, b0, f3, f4, f5, f6, f7, b1, f8, f9, b2 int32
	var ga, gb, gc, a0, a1, a2, a3, lo, gd, lp, lq, lr, ge, ls, lt, lu int32
	var lv, G, gf, gg, gh, gi, lw, lx, ly, lz, lA, cU, gj, gk, lB, cV int32
	var gl, b3, gm, gn, gp, gq, bw, b4, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, b5, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, f, x, y, h, z, A, lC, gQ, lD, lE, lF, aL, cW, cX int32
	var cY, lG, gR, lH, lI, cZ, lJ, lK, lL, lM, gS, c0, E, gT, gU, gV int32
	var gW, gX, c1, gY, lN, lO, lP, lQ, gZ, g0, aM, lR, g1, g2, lS, lT int32
	var g3, B, g4, lU, g5, g6, g7, aN, g8, g9, ha, b6, lV, hb, aO, lW int32
	var b7, b8, hc, hd, he, hf, hg, hh, hi, hj, hk, bx, b9, hl, hm, c2 int32
	var hn, ho, hp, hq, hr, ca, lX, c3, aP, lY, hs, c4, ht, c5, hu, lZ int32
	var aQ, aR, aS, c6, hv, l3, l4, l5, l6, l7, l8, l9, hw, hx, hy, a4 int32
	var hz, ma, mb, mc, md, me, mf, mg, hA, hB, mh, mi, c7, c8, hC, hD int32
	var cb, cc, hE, hF, a5, hG, mj, mk, ml, hH, mm, C, hI, mn, mo, by int32
	var mp, mq, mr, c9, ms, mt, mu, P, mv, mw, ah, da, hJ, mx, my, mz int32
	var mA, cd, mB, mC, mD, mE, db, hK, mF, mG, mH, mI, mJ, mK, mL, ce int32
	var mM, dc, hL, mN, mO, mP, mQ, mR, mS, mT, hM, mU, hN, hO, hP, hQ int32
	var mV, mW, mX, mY, X, hR, mZ, hS, m0, m1, m2, H, dd, hT, hU, de int32
	var hV, m3, m4, df, hW, hX, m5, dg, hY, m6, hZ, cf, bz, m7, m8, h0 int32
	var h1, m9, na, nb, cg, nc, nd, dh, h2, ne, nf, ng, nh, ni, nj, nk int32
	var h3, nl, h4, ch, h5, nm, nn, no, h6, np, Y, nq, nr, a6, a7, h7 int32
	var h8, di, dj, h9, ia, ci, cj, ck, cl, ib, ai, ns, dk, ic, id, cm int32
	var dl, ie, ig, ih, ii, nt, nu, nv, dm, ij, ik, nw, bA, dn, do, dp int32
	var dq, dr, il, im, in, io, ip, iq, nx, ny, cn, ir, is, it, iu, iv int32
	var aj, ak, al, iw, ix, ds, co, cp, iy, cq, cr, cs, dt, I, J, K int32
	var L, Q, N, R, du, nz, nA, iz, dv, dw, dx, bB, Z, iA, iB, iC int32
	var iD, nB, nC, nD, nE, nF, dy, iE, iF, nG, dz, dA, iG, iH, iI, iJ int32
	var iK, iL, am, an, ao, ap, aq, ar, as, at, iM, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, ct, iN, iO, cu, iP, iQ, cv, iR, iS, iT int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, dB, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var nH, nI, je, jf, nJ, nK, jg, jh int64
	var nL, nM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, jq, jw, jJ, jW, jZ, kd, kj, kq, kv, kI, ln, lF, lP, l5, mc
	_, _, _, _, _, _, _, _, _ = ml, mH, mP, mX, m2, nb, ng, no, nv
	bC = 0
	ji = m.G0
	b = ji - 432
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bC
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bD != 0 {
		goto bd
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dC + 4697
	jj = m.G16
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, dC+55760, b)
	a = m.M
	cx = bC
ao:
	T = 0
	au = T
	av = T
	aw = T
	ax = cx
	ay = T
	az = T
	aA = T
	aB = T
	aC = 654
	aD = T
	aE = T
f:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if ct == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
p:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if cu == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
q:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if cv == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
r:
	iT = m.G1
	Fn5134(m, iT+36224, aC, iT+2003)
	a = m.M
	a8 = au
	a9 = av
	ba = aw
	bb = ax
	bc = ay
	bd = az
	be = aA
	bf = aB
	bg = aD
	bh = aE
	dB = 0
ap:
	if bc == 0 {
		goto s
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iU {
		goto s
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iV
	if iV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	if a8 == 0 {
		goto t
	}
	iW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iW {
		goto t
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iX
	if iX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
t:
	if be == 0 {
		goto u
	}
	iY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iY {
		goto u
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iZ
	if iZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	if bf == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
v:
	if bh == 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i2 {
		goto w
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i3
	if i3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
w:
	if bd == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if ba == 0 {
		goto z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < i8 {
		goto z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = i9
	if i9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	if a9 == 0 {
		goto A
	}
	ja = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ja {
		goto A
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jb
	if jb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if bb == 0 {
		goto B
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jc {
		goto B
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jd
	if jd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	m.G0 = b + 432
	return dB
be:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cy != 0 {
		goto bf
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR + 48013
	ju = m.G16
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, dR+55760, b+32)
	a = m.M
	aW = bi
	aX = 656
i:
	ac = 0
	au = ac
	av = ac
	aw = ac
	ax = aW
	ay = k
	az = ac
	aA = ac
	aB = ac
	aC = aX
	aD = ac
	aE = ac
	goto f
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dD {
		S = bD
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dD + 1
	jm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	S = jm
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = S
	jn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if jn == 0 {
		dE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE + 64134
		jo = m.G16
		jp = *(*int32)(unsafe.Add(a, uint32(jo)))
		jq = m.Env.PyErr_Format(m, jp, dE+55760, b+16)
		a = m.M
		cx = 0
		goto ao
	}
	jr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	js = m.G21
	if jr == js {
		goto bh
	}
	dJ = S
	dK = 0
	dL = b + 400 | 4
	dM = -2147483645
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dK
	jt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jt
	k = Fn5122(m, dJ, dL, dM)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if bG == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bi
	cw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	dP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	if k != 0 {
		goto be
	}
	cx = bi
	goto ao
bh:
	bE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dF {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dF + 1
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dG + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bF
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	dJ = bF
	dK = bE
	dL = b + 400
	dM = 4
	goto bi
c:
	iM = 0
	au = am
	av = iM
	aw = iM
	ax = an
	ay = k
	az = at
	aA = ao
	aB = ap
	aC = aq
	aD = ar
	aE = as
	goto f
g:
	lC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if lC != 0 {
		goto bl
	}
	gQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gQ + 42016
	lD = m.G16
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_Format(m, lE, gQ+55760, b+48)
	a = m.M
	am = f
	an = 0
	ao = x
	ap = y
	aq = 671
	ar = h
	as = z
	at = A
	goto c
as:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	f = gJ
	x = gK
	y = gL
	h = gM
	z = gN
	A = gP
	goto g
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if b0 == 0 {
		goto D
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < f3 {
		goto D
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = f4
	if f4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
D:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = f5
	if w == f5 {
		goto E
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f6 {
		goto E
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f7
	if f7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if b1 == 0 {
		goto F
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f8 {
		goto F
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = f9
	if f9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if b2 == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ga {
		goto G
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gb
	if gb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	gc = m.G1
	Fn5134(m, gc+36224, F, gc+2003)
	a = m.M
	Fn5345(m, bj, b+420, b+428, b+424)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a2
	a3 = m.Env.PyTuple_FromArray(m, b+400, int32(3))
	a = m.M
	if a3 == 0 {
		goto H
	}
	lo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lo)+64))
	if gd != 0 {
		goto bm
	}
	lp = m.Env.PyObject_Call(m, e, a3, int32(0))
	a = m.M
	G = lp
at:
	gf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	gh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gh {
		goto av
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gi
	if gi != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	if G == 0 {
		goto H
	}
	lw = m.G12
	if G == lw {
		goto aw
	}
	lx = m.G11
	if G == lx {
		goto aw
	}
	ly = m.G5
	if G != ly {
		goto bn
	}
aw:
	lz = m.G12
	cU = base.B2i32(G == lz)
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ax
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gk
	if gk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	if cU < 0 {
		goto H
	}
	if cU != 0 {
		goto bp
	}
	lB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5143(m, lB, a0, a1, a2)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cV
H:
	gl = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = aa
	if b3 == 0 {
		goto I
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gm {
		goto I
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gn
	if gn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
I:
	if s == 0 {
		goto J
	}
	gp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gp {
		goto J
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
	if gq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bw = 0
	b4 = 656
	if t == bw {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	am = l
	an = bw
	ao = n
	ap = o
	aq = b4
	ar = p
	as = q
	at = r
	goto c
d:
	bv = 0
	l = ae
	n = af
	o = bv
	p = bv
	q = bv
	F = ag
	r = bv
	w = bv
	goto a
ay:
	cT = 0
	l = d
	n = f0
	o = f1
	p = cT
	q = cT
	F = eT
	r = cT
	w = f2
	goto a
az:
	fY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fY {
		goto aA
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fZ
	if fZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	f0 = 0
	f1 = 0
	f2 = fX
	goto ay
l:
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		goto aB
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	if fU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	lj = Fn5329(m)
	a = m.M
	if lj != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bY
	lk = m.G1
	ll = m.G24
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_Format(m, lm, lk+48057, b+384)
	a = m.M
bq:
	fV = 0
	if ab != 0 {
		fX = fV
		goto az
	}
	fW = 0
	f0 = fW
	f1 = fW
	f2 = fV
	goto ay
K:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cR
	if bW == 0 {
		goto L
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fB {
		goto L
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fC
	if fC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fD + 1
br:
	fE = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = aa
	if bX == 0 {
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fF {
		goto M
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fG
	if fG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
M:
	if s == 0 {
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto N
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	if t == 0 {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fJ {
		goto O
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fK
	if fK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	la = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[0])))
	lb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(lb)+64))
	if fM != 0 {
		goto bs
	}
	lc = m.Env.PyObject_Call(m, e, fL, int32(0))
	a = m.M
	aZ = lc
aC:
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fO {
		goto aD
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	if fP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if aZ != 0 {
		goto bt
	}
	cS = 0
	au = d
	av = cS
	aw = cS
	ax = cS
	ay = k
	az = g
	aA = i
	aB = j
	aC = 656
	aD = D
	aE = u
	goto f
aE:
	l = d
	n = i
	o = j
	p = D
	q = u
	F = 667
	r = g
	w = cL
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aK
	if aK != 0 {
		cR = aK
		goto K
	}
	goto aE
P:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cQ
	if bV == 0 {
		goto Q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fk {
		goto Q
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fl
	if fl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Q:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fm
	if s == fm {
		goto R
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		goto R
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if aa == 0 {
		goto S
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		goto S
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fq
	if fq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if t == 0 {
		goto T
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto T
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	kZ = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[0])))
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(k0)+64))
	if fu != 0 {
		goto bu
	}
	k1 = m.Env.PyObject_Call(m, e, ft, int32(0))
	a = m.M
	aY = k1
aF:
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fw {
		goto aG
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fx
	if fx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	k8 = m.G5
	if aY != 0 {
		goto bv
	}
	ad = 0
	au = k8
	av = ad
	aw = ad
	ax = ad
	ay = k
	az = ad
	aA = ad
	aB = ad
	aC = 656
	aD = ad
	aE = ad
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aJ
	kY = m.G5
	if aJ != 0 {
		cQ = aJ
		goto P
	}
	ae = kY
	af = aT
	ag = 669
	goto d
bf:
	jx = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	aF = m.Env.X_PyType_Lookup(m, dS, dT)
	a = m.M
	if aF == 0 {
		goto bw
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jy)+136))
	if dU != 0 {
		goto bx
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		e = aF
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dV + 1
	e = aF
aH:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dX
	jB = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[2])))
	aG = m.Env.X_PyType_Lookup(m, dZ, d0)
	a = m.M
	if aG == dX {
		goto by
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+136))
	if d2 != 0 {
		goto bz
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aG
	aH = aG
	d4 = d1
bB:
	jD = m.G21
	if d4 == jD {
		goto bC
	}
	d9 = aH
	ea = 0
	eb = b + 404
	ec = -2147483648
bD:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ea
	bK = Fn5122(m, d9, eb, ec)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if bL == ed {
		goto U
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto U
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ef
	if ef != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+428))
	eg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eg {
		goto aI
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = eh
	if eh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aI:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ei
	if bK == ei {
		goto V
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aJ:
	cA = b + 404
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	cB = jE
bE:
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if aI == 0 {
		goto bF
	}
	jF = m.G5
	if aI != jF {
		goto bG
	}
bF:
	el = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if el != 0 {
		cB = el
		goto bE
	}
	cC = 0
	aa = cC
	s = cC
	t = cC
bH:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eo
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bM != 0 {
		goto bI
	}
	ep = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep + 11618
	jH = m.G16
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_Format(m, jI, ep+55760, b+256)
	a = m.M
	ae = eo
	af = 0
	ag = 657
	goto d
bx:
	dW = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, aF, cy, dS)
	a = m.M
	if dW != 0 {
		e = dW
		goto aH
	}
	aW = bi
	aX = 656
	goto i
bw:
	jz = m.G4
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	m.Env.PyErr_SetObject(m, jA, dT)
	a = m.M
	aW = bi
	aX = 656
	goto i
bJ:
	fi = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if fc != 0 {
		goto bK
	}
	fj = fi
bL:
	kX = m.Env.PyLong_FromLong(m, fj+1)
	a = m.M
	aJ = kX
	goto k
bM:
	fg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if e7 != 0 {
		goto bN
	}
	fh = fg
bO:
	kW = m.Env.PyLong_FromLong(m, fh+1)
	a = m.M
	aK = kW
	goto j
V:
	cO = 0
	cP = 656
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		aW = cO
		aX = cP
		goto i
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		aW = cO
		aX = cP
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aW = cO
	aX = cP
	goto i
by:
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	m.Env.PyErr_SetObject(m, kV, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	goto V
bz:
	bH = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, aG, dY, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bH
	if bH == 0 {
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aH = bH
	d4 = jC
	goto bB
bC:
	bI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d5 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5 + 1
bP:
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d6 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d6 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto aK
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	d9 = bJ
	ea = bI
	eb = b + 400
	ec = 1
	goto bD
bG:
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = em + 1
bR:
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < en {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = en + 1
bS:
	jG = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aa = aI
	s = cD
	t = jG
	goto bH
bI:
	eq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eq {
		U = bM
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eq + 1
	jK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = jK
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = U
	jL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jM = m.G21
	if jL == jM {
		goto bU
	}
	ev = 0
	ew = U
	ex = cA
	ey = -2147483647
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ev
	d = Fn5122(m, ew, ex, ey)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if bP == 0 {
		goto W
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ez {
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eA
	if eA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
W:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aT
	cE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eB {
		goto aL
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = eC
	if eC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	if d != 0 {
		goto bW
	}
	ae = 0
	af = aT
	ag = 657
	goto d
bU:
	bN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	er = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < er {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = er + 1
bX:
	es = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < es {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = es + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bO
	et = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < et {
		goto aM
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eu
	if eu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	ev = bN
	ew = bO
	ex = b + 400
	ey = 2
	goto bV
bW:
	jN = m.G5
	if d == jN {
		goto bZ
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = m.G31
	if eD == jO {
		goto b0
	}
	jP = m.G30
	if eD != jP {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eE != 4 {
		bm = eE
		goto aN
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eG {
		cF = eF
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eG + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = jQ
b2:
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eH {
		cG = cF
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eH + 1
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cG = jR
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eI {
		eJ = cG
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eI + 1
	jS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eJ = jS
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bl
	bR = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		i = bQ
		j = bk
		u = bl
		g = bR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
	i = bQ
	j = bk
	u = bl
	g = bR
h:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bt
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j8 = Fn5391(m, i, j7, j)
	a = m.M
	if bt <= j8 {
		goto b5
	}
	l = d
	n = i
	o = j
	p = bt
	q = u
	F = 661
	r = g
	w = 0
	goto a
bZ:
	W = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if W != 0 {
		goto b6
	}
	e9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e9 + 21108
	kG = m.G16
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_Format(m, kH, e9+55760, b+272)
	a = m.M
	kJ = m.G5
	ae = kJ
	af = aT
	ag = 669
	goto d
b1:
	eT = 660
	v = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if v == 0 {
		ae = d
		af = aT
		ag = eT
		goto d
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(j1)+112))
	ab = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ab != 0 {
		goto b7
	}
	bY = j0 + 24961
	bZ = 0
	goto l
b8:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eP + 1
b9:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bn
	eQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eQ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eQ + 1
ca:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bo
	eR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eR + 1
cb:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eS {
		i = bS
		j = bn
		u = bo
		g = bT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eS + 1
	i = bS
	j = bn
	u = bo
	g = bT
	goto h
aN:
	if bm < 5 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 4
	jT = m.G1
	jU = m.G24
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, jT+94881, b+352)
	a = m.M
	ae = d
	af = aT
	ag = 660
	goto d
b0:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eL == 4 {
		goto b8
	}
	bm = eL
	goto aN
cc:
	cH = 0
	eM = 660
	if bm < cH {
		ae = d
		af = cH
		ag = eM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bm
	eN = m.G1
	if bm == 1 {
		goto cd
	}
	eO = 24961
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eN + eO
	jX = m.G24
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_Format(m, jY, eN+48057, b+368)
	a = m.M
	ae = d
	af = cH
	ag = eM
	goto d
cd:
	eO = 95378
	goto ce
b7:
	j2 = m.G1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bq == 0 {
		bY = j2 + 95378
		bZ = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bq
	j3 = m.G1
	br = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if br == 0 {
		bY = j3 + 24961
		bZ = 2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = br
	j4 = m.G1
	bs = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bs == 0 {
		bY = j4 + 24961
		bZ = 3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bs
	j5 = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	j6 = Fn5327(m, j5, 4)
	a = m.M
	if j6 < 0 {
		fX = v
		goto az
	}
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		i = ab
		j = bq
		u = br
		g = bs
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		i = ab
		j = bq
		u = br
		g = bs
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = ab
	j = bq
	u = br
	g = bs
	goto h
b5:
	cI = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ka = Fn5391(m, j, j9, i)
	a = m.M
	if !(cI <= ka) {
		l = d
		n = i
		o = j
		p = cI
		q = u
		F = 662
		r = g
		w = 0
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eW != 0 {
		goto cf
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eX + 7841
	kb = m.G16
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eX+55760, b+288)
	a = m.M
cg:
	l = d
	n = i
	o = j
	p = cI
	q = u
	F = 663
	r = g
	w = 0
	goto a
ch:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bU
	cJ = 664
	kf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kg = Fn5391(m, D, kf, d)
	a = m.M
	if bU <= kg {
		goto ci
	}
	l = d
	n = i
	o = j
	p = D
	q = u
	F = cJ
	r = g
	w = bU
	goto a
cf:
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = Fn5331(m, eW, ke, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = D
	if D != 0 {
		goto ch
	}
	goto cg
ci:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eY == 0 {
		eZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = eZ + 7841
		kh = m.G16
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, eZ+55760, b+304)
		a = m.M
		l = d
		n = i
		o = j
		p = D
		q = u
		F = cJ
		r = g
		w = bU
		goto a
	}
	e0 = 0
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kl = Fn5391(m, eY, kk, d)
	a = m.M
	if !(e0 <= kl) {
		l = d
		n = i
		o = j
		p = D
		q = u
		F = cJ
		r = g
		w = e0
		goto a
	}
	cK = 0
	km = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kn = Fn5391(m, d, km, D)
	a = m.M
	if !(cK <= kn) {
		l = d
		n = i
		o = j
		p = D
		q = u
		F = 665
		r = g
		w = cK
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if e1 != 0 {
		goto cj
	}
	e2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e2 + 7841
	ko = m.G16
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, e2+55760, b+320)
	a = m.M
	e3 = cK
ck:
	l = d
	n = i
	o = j
	p = D
	q = u
	F = 666
	r = g
	w = e3
	goto a
cl:
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if V != 0 {
		goto cm
	}
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e4 + 15614
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, e4+55760, b+336)
	a = m.M
	goto aE
cj:
	cL = 0
	kr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ks = Fn5391(m, d, kr, e1)
	a = m.M
	if cL <= ks {
		goto cl
	}
	e3 = cL
	goto ck
cm:
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kw = m.G34
	kx = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[3])))
	if e5 != kw {
		goto cn
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if cM&1 == 0 {
		goto co
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e6 {
		cR = aU
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e6 + 1
	cR = aU
	goto K
cn:
	kD = m.G33
	if e5 != kD {
		goto cp
	}
	nL = *(*float64)(unsafe.Add(a, uint32(V)+8))
	kE = m.Env.PyFloat_FromDouble(m, base.F64_add(nL, float64(1)))
	a = m.M
	aK = kE
	goto j
co:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto bM
	}
	if e8 != 2 {
		goto cq
	}
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	je = nH<<30 | nI
	if e7 != 0 {
		goto cr
	}
	jf = je
cs:
	ky = m.Env.PyLong_FromLongLong(m, jf+1)
	a = m.M
	aK = ky
	goto j
cq:
	kz = m.G34
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, V, aU)
	a = m.M
	aK = kC
	goto j
cr:
	jf = 0 - je
	goto cs
cp:
	kF = m.Env.PyNumber_InPlaceAdd(m, V, aU)
	a = m.M
	aK = kF
	goto j
b6:
	fa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kK = m.G34
	kL = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[3])))
	if fa != kK {
		goto ct
	}
	cN = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cN&1 == 0 {
		goto cu
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fb {
		cQ = aV
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fb + 1
	cQ = aV
	goto P
ct:
	kR = m.G33
	if fa != kR {
		goto cv
	}
	nM = *(*float64)(unsafe.Add(a, uint32(W)+8))
	kS = m.Env.PyFloat_FromDouble(m, base.F64_add(nM, float64(1)))
	a = m.M
	aJ = kS
	goto k
cu:
	fc = cN & 2
	fd = int32(uint32(cN) >> 3)
	if fd == 1 {
		goto bJ
	}
	if fd != 2 {
		goto cw
	}
	nJ = int64(*(*uint32)(unsafe.Add(a, uint32(W)+16)))
	nK = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	jg = nJ<<30 | nK
	if fc != 0 {
		goto cx
	}
	jh = jg
cy:
	kM = m.Env.PyLong_FromLongLong(m, jh+1)
	a = m.M
	aJ = kM
	goto k
cw:
	kN = m.G34
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+48))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, W, aV)
	a = m.M
	aJ = kQ
	goto k
cx:
	jh = 0 - jg
	goto cy
cv:
	kT = m.Env.PyNumber_InPlaceAdd(m, W, aV)
	a = m.M
	aJ = kT
	goto k
bN:
	fh = 0 - fg
	goto bO
bK:
	fj = 0 - fi
	goto bL
bu:
	k2 = m.G1
	k3 = m.Env.Py_EnterRecursiveCall(m, k2+12646)
	a = m.M
	if k3 != 0 {
		goto aO
	}
	fv = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, e, ft, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fv != 0 {
		aY = fv
		goto aF
	}
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 != 0 {
		goto aO
	}
	k5 = m.G1
	k6 = m.G14
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	m.Env.PyErr_SetString(m, k7, k5+45831)
	a = m.M
aO:
	aY = 0
	goto aF
bv:
	fy = *(*int32)(unsafe.Add(a, uint32(aY)))
	bu = 0
	k9 = m.G5
	if 1073741823 < fy {
		f = k9
		x = bu
		y = bu
		h = bu
		z = bu
		A = bu
		goto g
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fz
	O = 0
	fA = m.G5
	if fz != 0 {
		f = fA
		x = O
		y = O
		h = O
		z = O
		A = O
		goto g
	}
	gJ = fA
	gK = O
	gL = O
	gM = O
	gN = O
	gO = aY
	gP = O
	goto as
bs:
	ld = m.G1
	le = m.Env.Py_EnterRecursiveCall(m, ld+12646)
	a = m.M
	if le != 0 {
		goto aP
	}
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, e, fL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fN != 0 {
		aZ = fN
		goto aC
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		goto aP
	}
	lg = m.G1
	lh = m.G14
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetString(m, li, lg+45831)
	a = m.M
aP:
	aZ = 0
	goto aC
bt:
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto aQ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aQ:
	fS = 0
	a8 = d
	a9 = fS
	ba = fS
	bb = 0
	bc = k
	bd = g
	be = i
	bf = j
	bg = D
	bh = u
	dB = g
	goto ap
bp:
	if a0 == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
X:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gv
	if a1 == gv {
		goto Y
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto Y
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx
	if gx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gy
	if a2 == gy {
		goto Z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gz {
		goto Z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA
	if gA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	gB = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = aa
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gC
	if b5 == gC {
		goto aa
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gD {
		goto aa
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gE
	if gE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aa:
	if s == 0 {
		goto ab
	}
	gF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gF {
		goto ab
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gG
	if gG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if t == 0 {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gH {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gI
	if gI != 0 {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gJ = l
	gK = n
	gL = o
	gM = p
	gN = q
	gO = t
	gP = r
	goto as
bm:
	lq = m.G1
	lr = m.Env.Py_EnterRecursiveCall(m, lq+12646)
	a = m.M
	if lr != 0 {
		goto aR
	}
	ge = m.T0[gd].(func(*base.Module, int32, int32, int32) int32)(m, e, a3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ge != 0 {
		G = ge
		goto at
	}
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls != 0 {
		goto aR
	}
	lt = m.G1
	lu = m.G14
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	m.Env.PyErr_SetString(m, lv, lt+45831)
	a = m.M
aR:
	G = 0
	goto at
bn:
	lA = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cU = lA
	goto bo
bl:
	aL = m.Env.PyDict_Copy(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aL
	cW = 0
	cX = 671
	if aL == cW {
		am = f
		an = cW
		ao = x
		ap = y
		aq = cX
		ar = h
		as = z
		at = A
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lG = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(lG)+64))
	if gR == 0 {
		goto cz
	}
	lH = m.G1
	lI = m.Env.Py_EnterRecursiveCall(m, lH+12646)
	a = m.M
	if lI != 0 {
		goto ac
	}
	cZ = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, cY, l1, aL)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cZ
	E = cZ
cB:
	gT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gT {
		goto aS
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gU
	if gU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gV
	if A == gV {
		goto ad
	}
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gW {
		goto ad
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gX
	if gX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if c1 != 0 {
		goto cC
	}
	gY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY + 48013
	lN = m.G16
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, gY+55760, b+64)
	a = m.M
aT:
	cb = 0
	cc = 673
ae:
	hE = 0
	au = f
	av = hE
	aw = hE
	ax = cb
	ay = k
	az = E
	aA = x
	aB = y
	aC = cc
	aD = h
	aE = z
	goto f
cz:
	c0 = m.Env.PyObject_Call(m, cY, l1, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c0
	if c0 == 0 {
		am = f
		an = cW
		ao = x
		ap = y
		aq = cX
		ar = h
		as = z
		at = A
		goto c
	}
	E = c0
	goto cB
ac:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gS
	am = f
	an = gS
	ao = x
	ap = y
	aq = cX
	ar = h
	as = z
	at = A
	goto c
cA:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ != 0 {
		goto ac
	}
	lK = m.G1
	lL = m.G14
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+45831)
	a = m.M
	goto ac
aU:
	iL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iL {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iL + 1
cD:
	a8 = iG
	a9 = iH
	ba = iI
	bb = iJ
	bc = k
	bd = E
	be = x
	bf = y
	bg = iK
	bh = z
	dB = E
	goto ap
b:
	du = 0
	Fn5093(m, du)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn5093(m, nz)
	a = m.M
	Fn5093(m, du)
	a = m.M
	Fn5093(m, Q)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	Fn5093(m, nA)
	a = m.M
	iz = m.G1
	Fn5134(m, iz+36224, R, iz+2003)
	a = m.M
	Fn5345(m, ca, b+424, b+428, b+420)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dx
	bB = m.Env.PyTuple_FromArray(m, b+400, int32(3))
	a = m.M
	if bB == du {
		goto af
	}
	Z = Fn5131(m, B, bB, 0)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iA {
		goto aV
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iB
	if iB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aV:
	iC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iC {
		goto aW
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iD
	if iD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aW:
	if Z == 0 {
		goto af
	}
	nB = m.G12
	if Z == nB {
		goto aX
	}
	nC = m.G11
	if Z == nC {
		goto aX
	}
	nD = m.G5
	if Z != nD {
		goto cE
	}
aX:
	nE = m.G12
	dy = base.B2i32(Z == nE)
cF:
	iE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iE {
		goto aY
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iF
	if iF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aY:
	if dy < 0 {
		goto af
	}
	if dy != 0 {
		goto cG
	}
	nG = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5143(m, nG, dv, dw, dx)
	a = m.M
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dz
af:
	Fn5125(m, ca, aR, aQ, aS)
	a = m.M
	au = I
	av = J
	aw = K
	ax = L
	ay = k
	az = E
	aA = x
	aB = y
	aC = 673
	aD = N
	aE = z
	goto f
m:
	dt = 0
	I = f
	J = dt
	K = dt
	L = dt
	Q = cr
	N = h
	R = cs
	goto b
n:
	cr = 0
	cs = cq
	goto m
o:
	iy = 0
	I = f
	J = iy
	K = C
	L = iy
	Q = co
	N = h
	R = cp
	goto b
ag:
	I = f
	J = P
	K = C
	L = ah
	Q = ds
	N = h
	R = 699
	goto b
aZ:
	I = f
	J = P
	K = C
	L = ah
	Q = ix
	N = h
	R = 704
	goto b
e:
	iw = 0
	I = H
	J = iw
	K = iw
	L = aj
	Q = ak
	N = X
	R = al
	goto b
a0:
	aj = 0
	ak = iv
	al = bz
	goto e
a1:
	if aR == 0 {
		goto ah
	}
	il = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < il {
		goto ah
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = im
	if im != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ah:
	if aQ == 0 {
		goto ai
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		goto ai
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ai:
	if aS == 0 {
		goto aj
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ip {
		goto aj
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iq
	if iq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[0])))
	cn = Fn5131(m, B, ny, 0)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ir {
		goto a2
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = is
	if is != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a2:
	if cn != 0 {
		goto cH
	}
	au = dr
	av = dn
	aw = do
	ax = dp
	ay = k
	az = E
	aA = x
	aB = y
	aC = 673
	aD = dq
	aE = z
	goto f
cI:
	if a5 != 0 {
		goto cJ
	}
	hQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hQ + 7841
	mV = m.G16
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, hQ+55760, b+112)
	a = m.M
	cq = 708
	goto n
a3:
	dn = hN
	do = hO
	dp = hP
	dq = h
	dr = f
	goto a1
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if hF == 0 {
		goto cI
	}
	if a5 != 0 {
		goto cK
	}
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hG + 7841
	mj = m.G16
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, hG+55760, b+208)
	a = m.M
	cq = 683
	goto n
ak:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = g4
	lU = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[2])))
	aN = m.Env.X_PyType_Lookup(m, g6, g7)
	a = m.M
	if aN == g4 {
		goto cL
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+136))
	if g9 != 0 {
		goto cM
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ha {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ha + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aN
	hb = g8
	aO = aN
cO:
	lW = m.G21
	if hb == lW {
		goto cP
	}
	hg = -2147483648
	hh = aO
	hi = cA
	hj = 0
cQ:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hj
	bx = Fn5122(m, hh, hi, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bx
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if b9 == hk {
		goto al
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hl {
		goto al
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hm
	if hm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hn = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hn {
		goto a5
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ho
	if ho != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a5:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hp
	if bx == hp {
		goto am
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hq {
		goto a6
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hr
	if hr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	ca = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	c3 = lX
cR:
	aP = *(*int32)(unsafe.Add(a, uint32(c3)))
	if aP == 0 {
		goto cS
	}
	lY = m.G5
	if aP != lY {
		goto cT
	}
cS:
	hs = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if hs != 0 {
		c3 = hs
		goto cR
	}
	c4 = 0
	aQ = c4
	aR = c4
	aS = c4
cU:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c6 != 0 {
		goto cV
	}
	hv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hv + 58963
	l3 = m.G16
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, hv+55760, b+80)
	a = m.M
cW:
	cq = 674
	goto n
cC:
	lQ = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[1])))
	aM = m.Env.X_PyType_Lookup(m, gZ, g0)
	a = m.M
	if aM == 0 {
		goto cX
	}
	lR = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(lR)+136))
	if g1 != 0 {
		goto cY
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g2 {
		B = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = g2 + 1
	B = aM
	goto ak
cY:
	g3 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, aM, c1, gZ)
	a = m.M
	if g3 != 0 {
		B = g3
		goto ak
	}
	goto aT
cX:
	lS = m.G4
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetObject(m, lT, g0)
	a = m.M
	goto aT
am:
	c7 = 0
	c8 = 673
	hC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hC {
		cb = c7
		cc = c8
		goto ae
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hD
	if hD != 0 {
		cb = c7
		cc = c8
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cb = c7
	cc = c8
	goto ae
cL:
	mh = m.G4
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	m.Env.PyErr_SetObject(m, mi, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	goto am
cM:
	b6 = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, aN, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b6
	if b6 == 0 {
		goto am
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	hb = lV
	aO = b6
	goto cO
cP:
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hc + 1
cZ:
	hd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hd {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hd + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b8
	he = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < he {
		goto a7
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hf
	if hf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	hg = 1
	hh = b8
	hi = b + 400
	hj = b7
	goto cQ
cT:
	ht = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ht {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ht + 1
c1:
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hu {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hu + 1
c2:
	lZ = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	aQ = aP
	aR = c5
	aS = lZ
	goto cU
c3:
	hw = 0
	hx = m.Env.PyDict_Contains(m, c6, k)
	a = m.M
	if hw <= hx {
		goto c4
	}
	cr = hw
	cs = 674
	goto m
cV:
	l6 = m.G5
	if c6 != l6 {
		goto c3
	}
	l7 = m.G1
	l8 = m.G10
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, l9, l7+58198)
	a = m.M
	goto cW
c4:
	if hx == 1 {
		hy = 0
		hN = hy
		hO = hy
		hP = 0
		goto a3
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a4 == 0 {
		hz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = hz + 45643
		ma = m.G16
		mb = *(*int32)(unsafe.Add(a, uint32(ma)))
		mc = m.Env.PyErr_Format(m, mb, hz+55760, b+96)
		a = m.M
		cq = 681
		goto n
	}
	md = m.G12
	if a4 == md {
		goto a8
	}
	me = m.G11
	if a4 == me {
		goto a8
	}
	mf = m.G5
	if a4 != mf {
		goto c5
	}
a8:
	mg = m.G12
	hF = base.B2i32(a4 == mg)
	goto a4
c5:
	hA = 0
	hB = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	if hA <= hB {
		hF = hB
		goto a4
	}
	cr = hA
	cs = 681
	goto m
cK:
	hH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hH {
		C = a5
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hH + 1
	mm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	C = mm
c6:
	hI = 0
	mn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mo = Fn5391(m, C, mn, k)
	a = m.M
	if !(hI <= mo) {
		co = hI
		cp = 684
		goto o
	}
	by = 0
	mp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mq = Fn5391(m, C, mp, E)
	a = m.M
	if !(by <= mq) {
		co = by
		cp = 685
		goto o
	}
	mr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c9 = Fn5331(m, C, mr, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c9
	if c9 == 0 {
		co = by
		cp = 693
		goto o
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c9
	Fn5093(m, ms)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn5331(m, mt, mu, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = P
	if P == 0 {
		co = by
		cp = 694
		goto o
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = Fn5331(m, mv, mw, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ah
	if ah == 0 {
		I = f
		J = P
		K = C
		L = 0
		Q = by
		N = h
		R = 695
		goto b
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = da
	hJ = 696
	mx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	my = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mz = m.G5
	mA = Fn5391(m, mx, my, mz)
	a = m.M
	if mA < da {
		I = f
		J = P
		K = C
		L = ah
		Q = da
		N = h
		R = hJ
		goto b
	}
	cd = 0
	mB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mD = m.G5
	mE = Fn5391(m, mB, mC, mD)
	a = m.M
	if mE < cd {
		I = f
		J = P
		K = C
		L = ah
		Q = cd
		N = h
		R = hJ
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if db == 0 {
		hK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = hK + 58963
		mF = m.G16
		mG = *(*int32)(unsafe.Add(a, uint32(mF)))
		mH = m.Env.PyErr_Format(m, mG, hK+55760, b+224)
		a = m.M
		ds = cd
		goto ag
	}
	mI = m.G5
	if db == mI {
		mJ = m.G1
		mK = m.G10
		mL = *(*int32)(unsafe.Add(a, uint32(mK)))
		m.Env.PyErr_SetString(m, mL, mJ+58113)
		a = m.M
		ds = cd
		goto ag
	}
	ce = 0
	mM = m.Env.PyDict_DelItem(m, db, P)
	a = m.M
	if mM < ce {
		ds = ce
		goto ag
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dc == 0 {
		hL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = hL + 58963
		mN = m.G16
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, hL+55760, b+240)
		a = m.M
		I = f
		J = P
		K = C
		L = ah
		Q = ce
		N = h
		R = 704
		goto b
	}
	mQ = m.G5
	if dc == mQ {
		mR = m.G1
		mS = m.G10
		mT = *(*int32)(unsafe.Add(a, uint32(mS)))
		m.Env.PyErr_SetString(m, mT, mR+58113)
		a = m.M
		ix = ce
		goto aZ
	}
	hM = 0
	mU = m.Env.PyDict_SetItem(m, dc, k, C)
	a = m.M
	if mU < hM {
		ix = hM
		goto aZ
	}
	hN = P
	hO = C
	hP = ah
	goto a3
cJ:
	mY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = Fn5331(m, a5, mY, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = X
	hR = 0
	if X == 0 {
		cr = hR
		cs = 708
		goto m
	}
	Fn5093(m, h)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if mZ != 0 {
		goto c7
	}
	hS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hS + 7841
	m0 = m.G16
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_Format(m, m1, hS+55760, b+128)
	a = m.M
c8:
	dd = 0
	I = f
	J = dd
	K = dd
	L = dd
	Q = hR
	N = X
	R = 709
	goto b
c9:
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = hT + 1
da:
	hU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(hU))) = X
	de = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hV {
		df = hU
		hW = de
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hV + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	df = m3
	hW = m4
db:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hX {
		dg = df
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hX + 1
	m5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dg = m5
dc:
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = k
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hY {
		hZ = dg
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hY + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hZ = m6
dd:
	*(*int32)(unsafe.Add(a, uint32(hZ)+12)) = E
	Fn5093(m, f)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cf
	bz = 710
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m8 = Fn5391(m, X, m7, H)
	a = m.M
	if m8 < cf {
		iv = cf
		goto a0
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if h0 != 0 {
		goto de
	}
	h1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h1 + 7841
	m9 = m.G16
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, h1+55760, b+144)
	a = m.M
	aj = 0
	ak = cf
	al = bz
	goto e
c7:
	H = m.Env.PyList_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = H
	if H != 0 {
		goto c9
	}
	goto c8
de:
	cg = 0
	nc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nd = Fn5391(m, h0, nc, H)
	a = m.M
	if nd < cg {
		iv = cg
		goto a0
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dh == 0 {
		h2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = h2 + 58963
		ne = m.G16
		nf = *(*int32)(unsafe.Add(a, uint32(ne)))
		ng = m.Env.PyErr_Format(m, nf, h2+55760, b+160)
		a = m.M
		aj = 0
		ak = cg
		al = bz
		goto e
	}
	nh = m.G5
	if dh == nh {
		ni = m.G1
		nj = m.G10
		nk = *(*int32)(unsafe.Add(a, uint32(nj)))
		m.Env.PyErr_SetString(m, nk, ni+58113)
		a = m.M
		aj = 0
		ak = cg
		al = bz
		goto e
	}
	h3 = 0
	nl = m.Env.PyDict_SetItem(m, dh, k, H)
	a = m.M
	if nl < h3 {
		ie = h3
		ig = bz
		goto a9
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h4
	ch = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ch != 0 {
		goto df
	}
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h5 + 43809
	nm = m.G16
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, h5+55760, b+176)
	a = m.M
	aj = 0
	ak = h4
	al = 714
	goto e
dg:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ih != 0 {
		goto dh
	}
	ii = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ii + 51155
	nt = m.G16
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, ii+55760, b+192)
	a = m.M
	aj = cm
	ak = ai
	al = dl
	goto e
a9:
	aj = ie
	ak = 0
	al = ig
	goto e
df:
	h6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < h6 {
		Y = ch
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = h6 + 1
	np = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = np
di:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = Y
	nq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nr = m.G21
	if nq == nr {
		goto dj
	}
	ci = -2147483648
	cj = Y
	ck = 0
	cl = cA
an:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ck
	ai = Fn5122(m, cj, cl, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ai
	ns = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn5093(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ib
	dk = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ic = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ic {
		goto ba
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = id
	if id != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ba:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cm
	dl = 714
	if ai != 0 {
		goto dg
	}
	ie = cm
	ig = dl
	goto a9
dj:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h7 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = h7 + 1
dk:
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h8 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = h8 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = a7
	di = 1
	dj = b + 400
	h9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h9 {
		ci = di
		cj = a7
		ck = a6
		cl = dj
		goto an
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ia
	if ia != 0 {
		ci = di
		cj = a7
		ck = a6
		cl = dj
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ci = di
	cj = a7
	ck = a6
	cl = dj
	goto an
dh:
	dm = Fn5392(m, ai, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dm
	if dm == 0 {
		aj = cm
		ak = ai
		al = dl
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bb:
	nw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dm
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bA
	Fn5093(m, nw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bA
	dn = bA
	do = bA
	dp = bA
	dq = X
	dr = H
	goto a1
cH:
	it = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < it {
		goto bc
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iu
	if iu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bc:
	iG = dr
	iH = dn
	iI = do
	iJ = dp
	iK = dq
	goto aU
cG:
	Fn5093(m, dv)
	a = m.M
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dA
	Fn5093(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dA
	Fn5093(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dA
	Fn5125(m, ca, aR, aQ, aS)
	a = m.M
	iG = I
	iH = J
	iI = K
	iJ = L
	iK = N
	goto aU
cE:
	nF = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	dy = nF
	goto cF
}
func Fn7841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cr, f, e, cs, ct, az, cu, cv, cw, cx, aA, ab, cy, aB, cz, cA int32
	var j, H, ac, aC, aD, aE, aF, cB, cC, cD, cE, h, I, aG, cF, cG int32
	var cH, cI, aH, aI, aJ, aK, aL, cJ, ad, t, cK, aM, ae, aN, af, aO int32
	var cL, u, v, w, cM, aP, ag, cN, aQ, cO, cP, r, aR, aS, aT, aU int32
	var aV, J, aW, aX, aY, aZ, a0, a1, a2, a3, x, a4, cQ, cR, cS, a5 int32
	var a6, a7, cT, cU, cV, cW, cX, a8, cY, cZ, c0, K, a9, ba, bb, c1 int32
	var bc, c2, c3, L, bd, be, d, z, c4, b, bf, c5, c6, ah, c7, bg int32
	var o, c8, c9, da, db, dc, N, bh, bi, dd, bj, de, O, ai, bk, bl int32
	var bm, bn, A, bo, bp, aj, ak, al, df, dg, bq, br, dh, am, di, bs int32
	var p, dj, dk, dl, dm, dn, P, bt, bu, do, dp, dq, dr, ds, bv, dt int32
	var an, du, dv, dw, bw, dx, dy, ao, dz, dA, bx, dB, dC, dD, by, dE int32
	var Q, dF, bz, dG, bA, dH, dI, dJ, R, dK, bB, dL, bC, dM, dN, q int32
	var dO, dP, dQ, dR, dS, S, bD, bE, ap, aq, s, dT, dU, bF, y, bG int32
	var dV, dW, dX, l, bH, bI, ar, bJ, dY, bK, T, bL, bM, dZ, d0, d1 int32
	var d2, bN, bO, bP, bQ, d3, bR, as, d4, bS, d5, d6, n, at, bT, bU int32
	var bV, bW, d7, d8, d9, ea, g, bX, bY, eb, ec, B, bZ, U, b0, ed int32
	var ee, ef, eg, V, b1, b2, b3, b4, W, X, b5, b6, eh, b7, au, ei int32
	var b8, ej, ek, k, C, av, b9, ca, cb, cc, el, em, en, eo, i, Y int32
	var cd, ce, cf, ep, eq, cg, ch, aw, ci, cj, ck, Z, cl, cm, cn, D int32
	var E, co, cp, c, ax, er, cq, ay, aa int32
	var es, et, F, G float64
	_ = cX
	cr = m.G0
	f = cr - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cs {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
		aa = 0
	}
h:
	m.G0 = f + 16
	return aa
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7732(m, l0)
	a = m.M
	aa = ay
	goto h
b:
	ax = 0
	er = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if er == ax {
		ay = ax
		goto i
	}
	cq = m.G1
	Fn7825(m)
	a = m.M
	Fn7722(m, cq+20364, c, cq+1923)
	a = m.M
	ay = ax
	goto i
j:
	cx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[4])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aB == 0 {
		goto V
	}
	cz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, ab, aA)
	a = m.M
	j = cz
W:
	H = 142
	if j == 0 {
		c = H
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF == 0 {
		goto v
	}
	cB = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, j, ac)
	a = m.M
	h = cB
w:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto X
	}
	if 1073741823 < I {
		goto x
	}
	aG = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	cF = m.G12
	if h == cF {
		goto y
	}
	cG = m.G11
	if h == cG {
		goto y
	}
	cH = m.G5
	if h != cH {
		goto Y
	}
y:
	cI = m.G12
	aJ = base.B2i32(h == cI)
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if aJ != 0 {
		goto aa
	}
f:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ad = cJ
ab:
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if t == 0 {
		goto ac
	}
	cK = m.G5
	if t != cK {
		goto ad
	}
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aM != 0 {
		ad = aM
		goto ab
	}
	ae = 0
	u = ae
	v = ae
	w = ae
ae:
	cM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[5])))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aQ == 0 {
		goto af
	}
	cO = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, ag, aP)
	a = m.M
	r = cO
ag:
	if r == 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if aS == 0 {
		goto ah
	}
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aT != 0 {
		goto ai
	}
	Fn7836(m)
	a = m.M
A:
	Fn7707(m, r)
	a = m.M
	a8 = 0
	Fn7707(m, a8)
	a = m.M
	cY = m.G25
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn7828(m, l1, cZ)
	a = m.M
	if c0 == a8 {
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = a9
	if K == a9 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	c1 = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bc {
		goto ak
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bc + 1
ak:
	Fn7829(m, l1, w, u, v)
	a = m.M
	c3 = m.G5
	ay = c3
	goto i
U:
	if l2 != 0 {
		goto j
	}
	c = 154
	goto b
T:
	if l2 != 0 {
		goto j
	}
	c = 143
	goto b
S:
	ct = m.G5
	if l2 == ct {
		goto j
	}
	az = 133
	if l2 == 0 {
		c = az
		goto b
	}
	cu = m.G1
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.Env.PyErr_SetString(m, cw, cu+32934)
	a = m.M
	c = az
	goto b
V:
	cA = m.Env.PyObject_GetAttr(m, ab, aA)
	a = m.M
	j = cA
	goto W
v:
	if aD == 0 {
		goto al
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cC != 0 {
		cD = Fn7834(m, j, ac)
		a = m.M
		h = cD
		goto w
	}
al:
	cE = Fn7835(m, j, ac)
	a = m.M
	h = cE
	goto w
l:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		c = E
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		c = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = E
	goto b
X:
	if 1073741823 < I {
		c = H
		goto b
	}
	aI = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		c = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = H
	goto b
Y:
	aH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aH {
		aJ = aH
		goto Z
	}
	D = h
	E = 142
	goto l
aa:
	eh = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[4])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if b8 == 0 {
		goto am
	}
	ej = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, au, b7)
	a = m.M
	k = ej
an:
	C = 143
	if k == 0 {
		c = C
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+56))
	if cb == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc == 0 {
		goto B
	}
	el = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	i = el
C:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
		goto ao
	}
	if 1073741823 < Y {
		goto D
	}
	cd = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ce + 1
ap:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cf
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	cg = m.Env.PyObject_VectorcallMethod(m, eq, f+8, int32(-2147483647), cf)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto m
	}
	aw = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		cj = aw
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci
aq:
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if cg == 0 {
		c = C
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aa = cg
	goto h
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		c = X
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		c = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	c = X
	goto b
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
as:
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aO + 1
at:
	cL = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	v = cL
	w = af
	goto ae
af:
	cP = m.Env.PyObject_GetAttr(m, ag, aP)
	a = m.M
	r = cP
	goto ag
au:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a5
	if L == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G33
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z != c4 {
		goto av
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = m.G33
	if bf != c5 {
		goto aw
	}
	es = *(*float64)(unsafe.Add(a, uint32(d)+8))
	et = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ne(es, et) != 0 {
		goto a
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bJ {
		bK = ar
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ + 1
	dY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = dY
ax:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aa = bK
	goto h
ah:
	cT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	cU = m.G1
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, cU+32630, f)
	a = m.M
	goto A
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	if J == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cQ
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	a5 = m.Env.PyObject_VectorcallMethod(m, cS, f+8, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if a5 != 0 {
		goto au
	}
	c = 152
	goto b
aj:
	Fn7829(m, l1, w, u, v)
	a = m.M
	c = 149
	goto b
az:
	dZ = m.G12
	if l == dZ {
		goto G
	}
	d0 = m.G11
	if l == d0 {
		goto G
	}
	d1 = m.G5
	if l != d1 {
		goto aA
	}
G:
	d2 = m.G12
	bO = base.B2i32(l == d2)
aB:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bO == 0 {
		goto f
	}
	d3 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[4])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bS == 0 {
		goto aC
	}
	d5 = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, as, bR)
	a = m.M
	n = d5
aD:
	if n != 0 {
		goto aE
	}
	c = 157
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bG + 1
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dV
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	l = m.Env.PyObject_VectorcallMethod(m, dX, f+8, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if l != 0 {
		goto az
	}
	c = 156
	goto b
J:
	if bF != 0 {
		goto c
	}
	goto a
aG:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dT-dU != 0 {
		goto a
	}
	goto c
d:
	if 0 <= s {
		bF = s
		goto J
	}
	c = 153
	goto b
u:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	s = ap
	goto d
e:
	q = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if q != 0 {
		goto aH
	}
	c = 153
	goto b
av:
	dd = m.G34
	if z != dd {
		goto aI
	}
	if d == b {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	de = m.G34
	if bj != de {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != ai {
		goto aK
	}
	A = int32(uint32(O) >> 3)
aL:
	if A == 0 {
		goto c
	}
	if A == 1 {
		goto aG
	}
	bo = A << 2
	bp = 8
	aj = A
	ak = b + bo + bp
	al = d + bo + bp
aM:
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	bq = df - dg
	if uint32(aj) < 2 {
		goto aN
	}
	br = -4
	if bq == 0 {
		aj = aj + -1
		ak = ak + br
		al = al + br
		goto aM
	}
aN:
	if bq != 0 {
		goto a
	}
	goto c
aw:
	c6 = m.G34
	if bf != c6 {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(ah) {
		goto aO
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ne(F, base.F64_convert_i32_s(c7*(1-ah&3))) != 0 {
		goto a
	}
	goto c
aO:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto a
	}
	bg = ah & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aP
	}
	if 1 < uint32(bg) {
		goto a
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aQ:
	o = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if o != 0 {
		goto aR
	}
	c = 153
	goto b
aP:
	if bg == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aQ
aR:
	c8 = m.G12
	if o == c8 {
		goto K
	}
	c9 = m.G11
	if o == c9 {
		goto K
	}
	da = m.G5
	if o != da {
		goto aS
	}
K:
	db = m.G12
	N = base.B2i32(o == db)
aT:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		s = N
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi == 0 {
		ap = N
		aq = o
		goto u
	}
	s = N
	goto d
aS:
	dc = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	N = dc
	goto aT
aI:
	do = m.G20
	if z != do {
		goto aU
	}
	if d == b {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dq = m.G20
	if dp != dq {
		goto e
	}
	dr = m.Env.PyUnicode_Equal(m, d, b)
	a = m.M
	bF = base.B2i32(dr != 0)
	goto J
aJ:
	dh = m.G33
	if bj != dh {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(am) {
		goto aV
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(G, base.F64_convert_i32_s(di*(1-am&3))) != 0 {
		goto a
	}
	goto c
aK:
	bk = 3
	bl = O & bk
	if bl != ai&bk {
		goto a
	}
	bm = 3
	bn = int32(uint32(O) >> (uint(bm) % 32))
	if base.B2i32(bn-int32(uint32(ai)>>(uint(bm)%32)) != 0)&base.B2i32(bl != 1) != 0 {
		goto a
	}
	A = bn
	goto aL
aV:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(G)<<1) {
		goto a
	}
	bs = am & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aW
	}
	if 1 < uint32(bs) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto a
	}
aX:
	p = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if p != 0 {
		goto aY
	}
	c = 153
	goto b
aW:
	if bs == 0 {
		goto a
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aX
aY:
	dj = m.G12
	if p == dj {
		goto L
	}
	dk = m.G11
	if p == dk {
		goto L
	}
	dl = m.G5
	if p != dl {
		goto aZ
	}
L:
	dm = m.G12
	P = base.B2i32(p == dm)
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		s = P
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu == 0 {
		ap = P
		aq = p
		goto u
	}
	s = P
	goto d
aZ:
	dn = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	P = dn
	goto a0
aU:
	ds = m.G35
	if z != ds {
		goto a1
	}
	if d == b {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G35
	if bv != dt {
		goto a2
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	du = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an != du {
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dv != dw {
		goto a
	}
	if an == 1 {
		goto c
	}
	bw = 16
	dx = m.Env.Memcmp(m, d+bw, b+bw, an)
	a = m.M
	if dx != 0 {
		goto a
	}
	goto c
a1:
	dD = m.G36
	if z != dD {
		goto e
	}
	if d == b {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = m.G36
	if by != dE {
		goto a3
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != dF {
		goto a
	}
	if Q == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dG != dH {
		goto a
	}
	if Q == 1 {
		goto c
	}
	dI = m.Env.Memcmp(m, bz, bA, Q)
	a = m.M
	if dI == 0 {
		goto c
	}
	goto a
a2:
	dy = m.G36
	if bv != dy {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != dz {
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dA != dB {
		goto a
	}
	if ao == 1 {
		goto c
	}
	dC = m.Env.Memcmp(m, d+16, bx, ao)
	a = m.M
	if dC != 0 {
		goto a
	}
	goto c
a3:
	dJ = m.G35
	if by != dJ {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != dK {
		goto a
	}
	if R == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	bC = b + 16
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dL != dM {
		goto a
	}
	if R == 1 {
		goto c
	}
	dN = m.Env.Memcmp(m, bB, bC, R)
	a = m.M
	if dN != 0 {
		goto a
	}
	goto c
aH:
	dO = m.G12
	if q == dO {
		goto M
	}
	dP = m.G11
	if q == dP {
		goto M
	}
	dQ = m.G5
	if q != dQ {
		goto a4
	}
M:
	dR = m.G12
	S = base.B2i32(q == dR)
a5:
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		s = S
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		s = S
		goto d
	}
	ap = S
	aq = q
	goto u
a4:
	dS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	S = dS
	goto a5
N:
	goto ar
aA:
	bN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto aB
	}
	W = l
	X = 156
	goto N
aC:
	d6 = m.Env.PyObject_GetAttr(m, as, bR)
	a = m.M
	n = d6
	goto aD
aE:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	if bV == 0 {
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		goto O
	}
	d7 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, n, at)
	a = m.M
	g = d7
P:
	if g != 0 {
		goto a6
	}
	W = n
	X = 157
	goto N
O:
	if bU == 0 {
		goto a7
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if d8 != 0 {
		d9 = Fn7834(m, n, at)
		a = m.M
		g = d9
		goto P
	}
a7:
	ea = Fn7835(m, n, at)
	a = m.M
	g = ea
	goto P
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = m.G30
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eb != ec {
		goto a8
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bZ <= U {
		goto R
	}
	if U <= bZ>>1 {
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U + 1
	ed = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ed+U<<2))) = B
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
a8:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	V = m.Env.PyObject_VectorcallMethod(m, eg, f+8, int32(-2147483646), int32(0))
	a = m.M
	if V != 0 {
		goto ba
	}
	D = g
	E = 157
	goto l
R:
	ee = m.Env.PyList_Append(m, g, B)
	a = m.M
	if 0 <= ee {
		goto g
	}
	D = g
	E = 157
	goto l
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto g
am:
	ek = m.Env.PyObject_GetAttr(m, au, b7)
	a = m.M
	k = ek
	goto an
B:
	if ca == 0 {
		goto bb
	}
	em = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if em != 0 {
		en = Fn7834(m, k, av)
		a = m.M
		i = en
		goto C
	}
bb:
	eo = Fn7835(m, k, av)
	a = m.M
	i = eo
	goto C
ao:
	if 1073741823 < Y {
		c = C
		goto b
	}
	cn = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		c = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = C
	goto b
}
func Fn8978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kD, b, ck, kE, cl, cm, dw, cn, dx, co, dy, cp, dz, kF, kG, dA int32
	var kH, dB, kI, dC, cq, dD, kJ, dE, kK, dF, cr, dG, kL, dH, kM, dI int32
	var cs, kN, bw, kO, kP, kQ, bx, dJ, dK, ar, by, dL, dM, bz, dN, dO int32
	var dP, bA, dQ, ct, cu, cv, cw, dR, kR, dS, kS, dT, cx, kT, dU, kU int32
	var dV, cy, kV, dW, kW, dX, B, V, bB, dY, C, kX, cz, kY, a0, dZ int32
	var as, kZ, d0, d1, d2, k0, k1, k2, bC, d3, d4, bD, d5, d6, bE, d7 int32
	var d8, d9, ea, k3, k4, k5, eb, L, k6, k7, cA, cB, ec, ed, ee, ef int32
	var a1, at, eg, eh, ei, i, ej, ek, el, em, k8, k9, la, cC, lb, en int32
	var eo, ep, eq, lc, a2, ld, le, lf, lg, er, es, et, eu, cD, ev, ew int32
	var cE, ex, ey, ez, eA, lh, N, eB, eC, eD, eE, li, lj, lk, ll, d int32
	var eF, eG, eH, lm, eI, eJ, ln, lo, lp, lq, eK, lr, eL, cF, cG, ls int32
	var lt, bF, lu, lv, a3, au, eM, eN, eO, lw, cH, lx, a4, eP, eQ, ly int32
	var lz, lA, eR, G, lB, lC, lD, eS, lE, lF, cI, cJ, D, cK, lG, eT int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, bG, eU, z, eV, cL int32
	var a5, a6, a7, bH, lS, eW, eX, eY, eZ, cM, lT, A, Y, e0, e1, lU int32
	var bI, bJ, cN, O, cO, e2, lV, e3, e4, cP, lW, a8, cQ, e5, lX, e6 int32
	var e7, lY, e8, bK, bL, cR, e9, lZ, fa, fb, l4, fc, l5, l6, l7, fd int32
	var fe, ff, fg, av, fh, fi, fj, fk, l8, l9, cS, cT, fl, fm, fn, fo int32
	var aw, Z, fp, fq, ma, mb, aa, fr, ab, fs, ft, fu, fv, fw, fx, fy int32
	var fz, cU, fA, fB, fC, fD, a9, fE, fF, fG, fH, bM, mc, md, ax, ba int32
	var me, mf, w, bb, fI, fJ, fK, fL, mg, mh, mi, mj, fM, fN, fO, cV int32
	var mk, fP, fQ, fR, ml, bc, mm, mn, mo, mp, fS, fT, fU, fV, cW, fW int32
	var fX, cX, fY, fZ, f0, f1, mq, P, f2, f3, f4, f5, mr, ms, mt, mu int32
	var j, f6, f7, f8, mv, mw, H, mx, my, mz, mA, f9, ga, gb, gc, gd int32
	var mB, bd, mC, mD, mE, mF, ge, gf, gg, cY, gh, gi, cZ, gj, gk, c0 int32
	var gl, gm, gn, gp, mG, Q, gq, gr, gs, gt, mH, mI, mJ, mK, v, gu int32
	var gv, gw, mL, mM, I, mN, mO, mP, mQ, gx, gy, gz, gA, gB, mR, be int32
	var mS, mT, mU, mV, gC, gD, gE, gF, gG, gH, c1, gI, gJ, c2, gK, gL int32
	var gM, gN, mW, R, gO, gP, gQ, gR, mX, mY, mZ, m0, k, gS, gT, m1 int32
	var m2, m3, m4, gU, gV, gW, m5, m6, m7, m8, gX, gY, m9, gZ, g0, g1 int32
	var c3, g2, y, na, g3, nb, g4, nc, nd, ne, bf, c4, g5, g6, nf, g7 int32
	var ng, nh, ni, nj, nk, g8, nl, g9, nm, bg, ha, hb, nn, hc, bN, hd int32
	var he, hf, hg, hh, no, np, nq, nr, ns, nt, nu, hi, hj, hk, S, nv int32
	var nw, nx, ny, hl, hm, hn, nz, bh, nA, nB, nC, nD, ho, hp, hq, hr int32
	var c5, hs, ht, c6, hu, hv, hw, hx, nE, ac, hy, ay, hz, hA, hB, bO int32
	var hC, hD, hE, hF, hG, hH, nF, bi, nG, nH, nI, nJ, hI, hJ, hK, hL int32
	var c7, hM, hN, c8, hO, hP, hQ, hR, nK, ad, hS, az, hT, hU, hV, bP int32
	var hW, hX, hY, hZ, bQ, h0, h1, h2, h3, h4, h5, f, c, g, h, nL int32
	var nM, J, nN, nO, nP, nQ, h6, h7, h8, h9, ia, nR, bj, nS, nT, nU int32
	var nV, ib, ic, id, ie, ig, c9, ih, ii, da, ij, ik, il, im, nW, T int32
	var in, io, ip, iq, nX, nY, nZ, n0, e, ir, is, it, n1, n2, K, n3 int32
	var n4, n5, n6, iu, iv, iw, ix, n7, bk, n8, n9, oa, ob, iy, iz, iA int32
	var iB, db, iC, iD, dc, iE, iF, iG, iH, oc, U, iI, iJ, iK, iL, od int32
	var oe, of, og, u, iM, iN, oh, iO, iP, oi, oj, ok, ol, iQ, dd, om int32
	var on, aA, oo, op, bR, iR, iS, iT, iU, oq, iV, iW, or, os, ot, ou int32
	var ov, iX, de, bS, iY, iZ, ow, i0, i1, ox, oy, oz, oA, oB, i2, df int32
	var bT, i3, i4, oC, oD, i5, i6, i7, oE, oF, bU, i8, i9, ja, jb, oG int32
	var oH, jc, jd, je, oI, oJ, bV, jf, jg, jh, ji, bW, jj, jk, aB, x int32
	var oK, jl, oL, jm, oM, oN, E, oO, jn, oP, jo, dg, oQ, oR, dh, jp int32
	var oS, oT, oU, oV, di, jq, W, jr, js, oW, jt, oX, ju, oY, oZ, F int32
	var jv, jw, o0, jx, o1, jy, dj, o2, o3, dk, jz, o4, o5, o6, o7, dl int32
	var jA, bX, jB, jC, jD, jE, jF, jG, aC, aD, aE, jH, jI, dm, dn, do int32
	var dp, dq, dr, aF, aG, aH, aI, aJ, aK, aL, jJ, ds, dt, du, dv, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, bY, bZ, b0, b1, b2, b3, b4, b5, aM int32
	var jS, jT, jU, b6, aN, aO, aP, aQ, aR, aS, aT, aU, jV, jW, bl, bm int32
	var bn, bo, bp, bq, br, ae, af, ag, ah, aV, aW, b7, b8, b9, ca, cb int32
	var cc, ai, cd, ce, cf, jX, jY, jZ, j0, j1, bs, j2, j3, j4, j5, bt int32
	var j6, j7, j8, j9, ka, kb, aX, aY, bu, kc, aZ, l, n, o, p, q int32
	var r, s, t, kd, aj, ak, al, am, an, ao, ap, aq, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, X, cg, ku, kv int32
	var ch, kw, kx, ci, ky, kz, cj, kA, kB, bv int32
	var kC, o8, o9 int64
	var pa, pb, pc, pd float64
	_, _, _, _ = kQ, kZ, k2, ns
	kD = m.G0
	b = kD - 128
	m.G0 = b
	kC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kC
	ck = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kE
	o8 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o9
	if l3 == 0 {
		goto Y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl < 0 {
		goto s
	}
	if cl == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto b2
	default:
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 5216
	kZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto b4
	}
	d0 = as + 7248
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d0
	if l2 < 1 {
		goto b6
	}
	d1 = 4
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1
	if l2 < 1 {
		goto b8
	}
	d2 = as + 24961
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d2
	k0 = m.G10
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, as+94797, b)
	a = m.M
k:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bC == 0 {
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d3 {
		goto t
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = d4
	if d4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bD == 0 {
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d5 {
		goto u
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = d6
	if d6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bE == 0 {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d7 {
		goto v
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = d8
	if d8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
v:
	d9 = m.G1
	Fn8838(m, d9+5209, 255, d9+3178)
	a = m.M
	bv = 0
l:
	m.G0 = b + 128
	return bv
f:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg == 0 {
		goto w
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ku {
		goto w
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kv
	if kv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ch == 0 {
		goto x
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kw {
		goto x
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kx
	if kx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
x:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ci == 0 {
		goto y
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ky {
		goto y
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kz
	if kz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
y:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cj == 0 {
		bv = X
		goto l
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kA {
		bv = X
		goto l
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kB
	if kB != 0 {
		bv = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	bv = X
	goto l
m:
	ke = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ke {
		goto ad
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kf
	if kf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	if ak == 0 {
		goto z
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kg {
		goto z
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kh
	if kh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	if an == 0 {
		goto A
	}
	ki = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ki {
		goto A
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kj
	if kj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	if aq == 0 {
		goto B
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kk {
		goto B
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kl
	if kl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	if am == 0 {
		goto C
	}
	km = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < km {
		goto C
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kn
	if kn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ko {
		goto D
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kp
	if kp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	kq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kq {
		goto E
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kr
	if kr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if ao == 0 {
		X = aj
		goto f
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ks {
		X = aj
		goto f
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kt
	if kt != 0 {
		X = aj
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	X = aj
	goto f
a:
	kd = m.G1
	Fn8838(m, kd+5209, r, kd+3178)
	a = m.M
	aj = 0
	ak = l
	al = n
	am = o
	an = p
	ao = q
	ap = s
	aq = t
	goto m
ae:
	aZ = 0
	l = aZ
	n = aZ
	o = aZ
	p = aZ
	q = kc
	r = 261
	s = aZ
	t = aZ
	goto a
af:
	if eq == 0 {
		goto ag
	}
	lc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[15])))
	ld = m.G12
	if a2 == ld {
		goto ah
	}
	le = m.G11
	if a2 == le {
		goto ah
	}
	lf = m.G5
	if a2 != lf {
		goto ca
	}
ah:
	lg = m.G12
	et = base.B2i32(a2 == lg)
cb:
	if et == 0 {
		goto ag
	}
	eu = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[15])))
	ev = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741824 <= ev {
		N = cD
		goto ai
	}
	ey = ev
	ez = cD
	eA = eu + 909000
cc:
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey + 1
	lh = *(*int32)(unsafe.Add(a, uint32(eA)))
	N = lh
ai:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+52))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+56))
	if eD == 0 {
		goto aj
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto aj
	}
	li = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	d = li
ak:
	if d != 0 {
		goto cd
	}
	eF = 0
	fD = eF
	a9 = N
	fE = eF
	fF = 261
ce:
	if a9 == 0 {
		goto F
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fG {
		goto F
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fH
	if fH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
F:
	bM = 0
	bY = fD
	bZ = fE
	b0 = bM
	b1 = bM
	b2 = 0
	b3 = fF
	b4 = bM
	b5 = bM
al:
	aM = 0
	if bY == aM {
		j1 = aM
		bs = bZ
		j2 = b0
		j3 = b1
		j4 = b2
		j5 = b3
		bt = aM
		j6 = b4
		j7 = b5
		goto cf
	}
	aW = bY
	b7 = bZ
	b8 = b0
	b9 = b1
	ca = b2
	cb = aM
	cc = b3
	ai = aM
	cd = aM
	ce = b4
	cf = b5
G:
	jX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jX {
		goto am
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jY
	if jY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	if ai == 0 {
		goto H
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jZ {
		goto H
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j0
	if j0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	j1 = cb
	bs = b7
	j2 = b8
	j3 = b9
	j4 = ca
	j5 = cc
	bt = cd
	j6 = ce
	j7 = cf
cf:
	if bs == 0 {
		goto I
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < j8 {
		goto I
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = j9
	if j9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	if bt == 0 {
		goto J
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ka {
		goto J
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kb
	if kb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
J:
	l = d
	n = j2
	o = j3
	p = j4
	q = j1
	r = j5
	s = j6
	t = j7
	goto a
K:
	ep = m.G1
	Fn8838(m, ep+5209, 258, ep+3178)
	a = m.M
	X = 0
	goto f
L:
	k6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k7 = m.G21
	if k6 == k7 {
		goto cg
	}
	a1 = L
	at = 0
	eg = -2147483648
	eh = b + 84
ch:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	i = Fn8842(m, a1, eh, eg)
	a = m.M
	if at == ei {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	el = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if i == 0 {
		goto K
	}
	k8 = m.G5
	k9 = m.G11
	la = m.G12
	cC = base.B2i32(B == la) | (base.B2i32(B == k9) | base.B2i32(B == k8))
	if cC != 1 {
		goto ci
	}
	lb = m.G12
	eq = base.B2i32(B == lb)
	goto af
cj:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ck
	}
	k3 = m.G15
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, ea, k4)
	a = m.M
	if k5 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eb = Fn8858(m, cz)
	a = m.M
	if eb == 0 {
		goto K
	}
	L = eb
	goto L
n:
	dY = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kX = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[13])))
	cz = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[14])))
	kY = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kX, cz, kY)
	a = m.M
	if a0 == 0 {
		goto cj
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dZ {
		L = a0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dZ + 1
	L = a0
	goto L
Y:
	ar = 0
	switch l2 + -1 {
	case 0:
		ct = ar
		cu = ar
		cv = ar
		goto ao
	case 1:
		dO = ar
		dP = ar
		goto ap
	case 2:
		dM = ar
		goto aq
	case 3:
		goto cl
	default:
		goto b3
	}
s:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bx == 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto k
Z:
	kF = m.G1
	kG = Fn8934(m, l3, l1+l2<<2, b+80, b+112, l2, cl, kF+5216)
	a = m.M
	if kG < 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dA != 0 {
		cq = dA
		goto cm
	}
	kH = m.G12
	dB = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < dB {
		goto cn
	}
	kI = m.G12
	*(*int32)(unsafe.Add(a, uint32(kI))) = dB + 1
cn:
	dC = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	cq = dC
cm:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dD != 0 {
		cr = dD
		goto co
	}
	kJ = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < dE {
		goto cp
	}
	kK = m.G11
	*(*int32)(unsafe.Add(a, uint32(kK))) = dE + 1
cp:
	dF = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dF
	cr = dF
co:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dG != 0 {
		cs = dG
		goto cq
	}
	kL = m.G11
	dH = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < dH {
		goto cr
	}
	kM = m.G11
	*(*int32)(unsafe.Add(a, uint32(kM))) = dH + 1
cr:
	dI = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dI
	cs = dI
cq:
	if l2 != 0 {
		B = cs
		V = cq
		bB = cr
		goto n
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kN != 0 {
		B = cs
		V = cq
		bB = cr
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw + 5216
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw + 95378
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, bw+94797, b+48)
	a = m.M
	goto s
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dz + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	goto Z
ab:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dy {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dy + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	goto aa
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dx {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dx + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	goto ab
b2:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dw {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dw + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	goto ac
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dR {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dR + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	if cu != 0 {
		cx = cu
		goto cx
	}
	kR = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < dS {
		goto cy
	}
	kS = m.G12
	*(*int32)(unsafe.Add(a, uint32(kS))) = dS + 1
cy:
	dT = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	cx = dT
cx:
	if cv != 0 {
		cy = cv
		goto cz
	}
	kT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < dU {
		goto cA
	}
	kU = m.G11
	*(*int32)(unsafe.Add(a, uint32(kU))) = dU + 1
cA:
	dV = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	cy = dV
cz:
	if ct != 0 {
		B = ct
		V = cx
		bB = cy
		goto n
	}
	kV = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < dW {
		goto cB
	}
	kW = m.G11
	*(*int32)(unsafe.Add(a, uint32(kW))) = dW + 1
cB:
	dX = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	B = dX
	V = cx
	bB = cy
	goto n
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dQ {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dQ + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	ct = dP
	cu = bA
	cv = dO
	goto ao
aq:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dN {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	dO = bz
	dP = dM
	goto ap
cl:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dL {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dL + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = by
	dM = by
	goto aq
b4:
	d0 = as + 7675
	goto b5
b6:
	d1 = 1
	goto b7
b8:
	d2 = as + 95378
	goto b9
cg:
	cA = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ec {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = ec + 1
cF:
	ed = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ed {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ed + 1
cG:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	a1 = cA
	at = cB
	eg = 1
	eh = b + 80
	goto ch
ci:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if en <= eo {
		eq = eo
		goto af
	}
	kc = en
	goto ae
ag:
	ew = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[16])))
	ex = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ex {
		N = cE
		goto ai
	}
	ey = ex
	ez = cE
	eA = ew + 908608
	goto cc
ca:
	er = 0
	es = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if es < er {
		kc = er
		goto ae
	}
	et = es
	goto cb
aj:
	if eC == 0 {
		goto cH
	}
	lj = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	if lj != 0 {
		lk = Fn8964(m, i, N)
		a = m.M
		d = lk
		goto ak
	}
cH:
	ll = Fn8965(m, i, N)
	a = m.M
	d = ll
	goto ak
d:
	bu = 0
	l = d
	n = bu
	o = bu
	p = bu
	q = aX
	r = aY
	s = bu
	t = bu
	goto a
as:
	aX = 0
	aY = 266
	goto d
c:
	aV = 0
	aW = G
	b7 = ae
	b8 = aV
	b9 = aV
	ca = aV
	cb = aV
	cc = af
	ai = ag
	cd = ah
	ce = aV
	cf = aV
	goto G
g:
	l = d
	n = bl
	o = bm
	p = bn
	q = bo
	r = bp
	s = bq
	t = br
	goto a
o:
	jV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jV {
		bl = aO
		bm = aP
		bn = aQ
		bo = aR
		bp = aS
		bq = aT
		br = aU
		goto g
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jW
	if jW != 0 {
		bl = aO
		bm = aP
		bn = aQ
		bo = aR
		bp = aS
		bq = aT
		br = aU
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bl = aO
	bm = aP
	bn = aQ
	bo = aR
	bp = aS
	bq = aT
	br = aU
	goto g
at:
	b6 = 0
	l = d
	n = b6
	o = b6
	p = w
	q = jT
	r = jU
	s = b6
	t = b6
	goto a
au:
	jT = jS
	jU = 271
	goto at
cI:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[17])))
	ax = m.Env.PyNumber_Add(m, md, ab)
	a = m.M
	if ax != 0 {
		goto cJ
	}
	ba = 0
	l = d
	n = ba
	o = ba
	p = ab
	q = ba
	r = 268
	s = ba
	t = ba
	goto a
cd:
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto av
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	lm = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[18])))
	if d == eI {
		goto cK
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ln = m.G34
	if eJ != ln {
		goto cL
	}
	lo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lo&-6 != 8 {
		goto aw
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = base.B2i32(lp == 127)
ax:
	if cF == 0 {
		goto aw
	}
cK:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cG
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lt
	bF = 263
	lu = m.G24
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	a3 = Fn8842(m, lv, b+84, -2147483647)
	a = m.M
	if a3 == cG {
		aX = cG
		aY = bF
		goto d
	}
	au = 0
	Fn8883(m, a3, au, au, au)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eM {
		aX = au
		aY = bF
		goto d
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eN
	if eN != 0 {
		aX = au
		aY = bF
		goto d
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aX = au
	aY = bF
	goto d
aw:
	eO = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[13])))
	cH = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[20])))
	lx = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cH, lx)
	a = m.M
	if a4 == 0 {
		goto cM
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eP {
		G = a4
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP + 1
	G = a4
ay:
	lB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lC = m.G34
	if lB != lC {
		goto cN
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if lD&2 != 0 {
		goto cO
	}
	eS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eS {
		D = C
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eS + 1
	D = C
az:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lG = m.G20
	if cK != lG {
		goto cP
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eT {
		z = d
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eT + 1
	z = d
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cL = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[21])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[22])))
	a7 = 266
	bH = 0
	lS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eW = 2
	eX = lS + eW
	eY = eV<<25>>31 + int32(uint32(eV)>>(uint(eW)%32))&7
	eZ = 4
	if eY < eZ {
		goto cQ
	}
	cM = eZ
cR:
	lT = *(*int32)(unsafe.Add(a, uint32(cL+500752+cM<<2)))
	A = m.Env.PyUnicode_New(m, eX, lT)
	a = m.M
	if A == 0 {
		ae = z
		af = a7
		ag = D
		ah = bH
		goto c
	}
	Y = cM >> 1
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if e0&32 == 0 {
		goto cS
	}
	if e0&64 != 0 {
		goto cT
	}
	e1 = 28
cU:
	bI = A + e1
cV:
	bJ = int32(base.Ui32(int32(2147483647)) >> (uint(Y) % 32))
	if bJ < eX {
		goto p
	}
	cN = int32(1) << (uint(Y) % 32)
	O = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if O == 0 {
		goto N
	}
	if bJ < O {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if cO&32 == 0 {
		goto cW
	}
	if cO&64 != 0 {
		goto cX
	}
	e2 = 28
cY:
	e3 = a6 + e2
cZ:
	if int32(uint32(cO)>>2)&7 != cN {
		goto c0
	}
	e4 = O << (uint(Y) % 32)
	if e4 == 0 {
		goto N
	}
	base.MemoryCopy(m, bI, e3, e4)
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if a8 == 0 {
		bK = O
		goto aB
	}
	if bJ-a8 < O {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if cQ&32 == 0 {
		goto c1
	}
	if cQ&64 != 0 {
		goto c2
	}
	e5 = 28
c3:
	e6 = z + e5
c4:
	if int32(uint32(cQ)>>2)&7 == cN {
		goto c5
	}
	e7 = 0
	lY = m.Env.PyUnicode_CopyCharacters(m, A, O, z, e7, a8)
	a = m.M
	if e7 <= lY {
		goto O
	}
P:
	fd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fd {
		ae = z
		af = a7
		ag = D
		ah = bH
		goto c
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fe
	if fe != 0 {
		ae = z
		af = a7
		ag = D
		ah = bH
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ae = z
	af = a7
	ag = D
	ah = bH
	goto c
cL:
	lq = m.G33
	if eJ == lq {
		pa = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cF = base.F64_eq(pa, float64(127))
		goto ax
	}
	eK = 0
	lr = m.Env.PyObject_RichCompare(m, d, eI, int32(2))
	a = m.M
	eL = Fn8951(m, lr)
	a = m.M
	if eK <= eL {
		cF = eL
		goto ax
	}
	aX = eK
	aY = 262
	goto d
cM:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto c6
	}
	ly = m.G15
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, eQ, lz)
	a = m.M
	if lA == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	eR = Fn8858(m, cH)
	a = m.M
	if eR == 0 {
		goto as
	}
	G = eR
	goto ay
aC:
	if cI != 0 {
		D = cI
		goto az
	}
	cJ = 0
	ae = cJ
	af = 266
	ag = cJ
	ah = cJ
	goto c
cN:
	lF = m.Env.PyNumber_Absolute(m, C)
	a = m.M
	cI = lF
	goto aC
cO:
	lE = Fn8979(m, C)
	a = m.M
	cI = lE
	goto aC
cP:
	lH = m.G34
	if cK != lH {
		goto c7
	}
	lI = m.G34
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+44))
	lK = m.T0[lJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bG = lK
aD:
	if bG != 0 {
		z = bG
		goto aA
	}
	eU = 0
	ae = eU
	af = 266
	ag = D
	ah = eU
	goto c
c7:
	lL = m.G33
	if cK == lL {
		lM = m.G33
		lN = *(*int32)(unsafe.Add(a, uint32(lM)+44))
		lO = m.T0[lN].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bG = lO
		goto aD
	}
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[23])))
	lR = m.Env.PyObject_Format(m, d, lQ)
	a = m.M
	bG = lR
	goto aD
cQ:
	cM = eY
	goto cR
cS:
	lU = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bI = lU
	goto cV
cT:
	e1 = 20
	goto cU
q:
	ff = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ff {
		goto aE
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fg
	if fg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	av = m.Env.PyObject_Format(m, D, A)
	a = m.M
	if av != 0 {
		goto c8
	}
	ae = 0
	af = a7
	ag = D
	ah = A
	goto c
p:
	l5 = m.G1
	l6 = m.G28
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.Env.PyErr_SetString(m, l7, l5+50295)
	a = m.M
	goto P
cW:
	lV = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	e3 = lV
	goto cZ
cX:
	e2 = 20
	goto cY
c0:
	cP = 0
	lW = m.Env.PyUnicode_CopyCharacters(m, A, cP, a6, cP, O)
	a = m.M
	if lW < cP {
		goto P
	}
	goto N
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if bL == 0 {
		goto q
	}
	if bJ-bL < bK {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if cR&32 == 0 {
		goto c9
	}
	if cR&64 != 0 {
		goto da
	}
	e9 = 28
db:
	fa = a5 + e9
dc:
	if int32(uint32(cR)>>2)&7 == cN {
		goto dd
	}
	fb = 0
	l4 = m.Env.PyUnicode_CopyCharacters(m, A, bK, a5, fb, bL)
	a = m.M
	if l4 < fb {
		goto P
	}
	goto q
c1:
	lX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e6 = lX
	goto c4
c2:
	e5 = 20
	goto c3
O:
	bK = a8 + O
	goto aB
c5:
	e8 = a8 << (uint(Y) % 32)
	if e8 == 0 {
		goto O
	}
	base.MemoryCopy(m, int32(int64(bI)+int64(O<<(uint(Y)%32))), e6, e8)
	goto O
c9:
	lZ = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	fa = lZ
	goto dc
da:
	e9 = 20
	goto db
dd:
	fc = bL << (uint(Y) % 32)
	if fc == 0 {
		goto q
	}
	base.MemoryCopy(m, int32(int64(bI)+int64(bK<<(uint(Y)%32))), fa, fc)
	goto q
c8:
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto aF
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fi
	if fi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto aG
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	l8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l9 = m.G21
	if l8 == l9 {
		goto de
	}
	aw = G
	Z = 0
	fp = -2147483646
	fq = b + 80 | 4
df:
	ma = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	mb = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[24])))
	if aa == 0 {
		fA = aw
		fB = Z
		fC = av
		goto dg
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fr {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fr + 1
dh:
	ab = m.Env.PyObject_Vectorcall(m, aw, fq, fp, aa)
	a = m.M
	if Z == 0 {
		goto Q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fs {
		goto Q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ft
	if ft != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	fu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fu {
		goto aH
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fv
	if fv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto aI
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aJ:
	if ab != 0 {
		goto cI
	}
	cU = 0
	fA = cU
	fB = cU
	fC = cU
dg:
	fD = fA
	a9 = fB
	fE = fC
	fF = 266
	goto ce
de:
	cS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fl {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fl + 1
di:
	fm = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fm {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fm + 1
dj:
	fn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fn {
		goto aK
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fo
	if fo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	aw = cS
	Z = cT
	fp = 3
	fq = b + 80
	goto df
cJ:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[25])))
	w = m.Env.PyNumber_Add(m, ax, mf)
	a = m.M
	if w == 0 {
		bb = 0
		aN = ax
		aO = bb
		aP = bb
		aQ = ab
		aR = bb
		aS = 268
		aT = bb
		aU = bb
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fI {
		goto aL
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fJ
	if fJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto aM
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aM:
	mg = m.G12
	if V == mg {
		goto aN
	}
	mh = m.G11
	if V == mh {
		goto aN
	}
	mi = m.G5
	if V != mi {
		goto dk
	}
aN:
	mj = m.G12
	fO = base.B2i32(V == mj)
dl:
	if fO != 0 {
		goto dm
	}
	cV = 0
	f = cV
	c = w
	g = cV
	h = cV
h:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[26])))
	J = Fn8980(m, C, nM)
	a = m.M
	if J != 0 {
		goto dn
	}
	id = 0
do:
	l = d
	n = 0
	o = f
	p = c
	q = id
	r = 282
	s = g
	t = h
	goto a
dk:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if fM <= fN {
		fO = fN
		goto dl
	}
	jT = fM
	jU = 270
	goto at
aO:
	bY = jL
	bZ = 0
	b0 = jM
	b1 = jN
	b2 = jO
	b3 = jP
	b4 = jQ
	b5 = jR
	goto al
R:
	jK = 0
	jL = ds
	jM = jK
	jN = dt
	jO = w
	jP = du
	jQ = jK
	jR = dv
	goto aO
i:
	jJ = 0
	if aF != 0 {
		aN = aF
		aO = aG
		aP = aH
		aQ = aI
		aR = jJ
		aS = aJ
		aT = aK
		aU = aL
		goto o
	}
	bl = aG
	bm = aH
	bn = aI
	bo = jJ
	bp = aJ
	bq = aK
	br = aL
	goto g
S:
	aF = dm
	aG = 0
	aH = dn
	aI = do
	aJ = dp
	aK = dq
	aL = dr
	goto i
aP:
	l = d
	n = 0
	o = v
	p = w
	q = jI
	r = 276
	s = k
	t = j
	goto a
dm:
	if cC == 0 {
		goto dp
	}
	mk = m.G12
	fR = base.B2i32(B == mk)
dq:
	if fR == 0 {
		goto aQ
	}
	ml = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[27])))
	mm = m.G12
	if bc == mm {
		goto aR
	}
	mn = m.G11
	if bc == mn {
		goto aR
	}
	mo = m.G5
	if bc != mo {
		goto dr
	}
aR:
	mp = m.G12
	fU = base.B2i32(bc == mp)
ds:
	if fU == 0 {
		goto aQ
	}
	fV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[27])))
	fW = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741824 <= fW {
		P = cW
		goto aS
	}
	fZ = cW
	f0 = fW
	f1 = fV + 908996
dt:
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0 + 1
	mq = *(*int32)(unsafe.Add(a, uint32(f1)))
	P = mq
aS:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+52))
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+56))
	if f4 == 0 {
		goto aT
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	if f5 == 0 {
		goto aT
	}
	mr = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, i, P)
	a = m.M
	j = mr
aU:
	if j != 0 {
		goto du
	}
	f6 = 0
	ds = P
	dt = f6
	du = 271
	dv = f6
	goto R
dp:
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if fQ < fP {
		jS = fP
		goto au
	}
	fR = fQ
	goto dq
aQ:
	fX = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[28])))
	fY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fY {
		P = cX
		goto aS
	}
	fZ = cX
	f0 = fY
	f1 = fX + 907800
	goto dt
dr:
	fS = 0
	fT = m.Env.PyObject_IsTrue(m, bc)
	a = m.M
	if fT < fS {
		jS = fS
		goto au
	}
	fU = fT
	goto ds
aT:
	if f3 == 0 {
		goto dv
	}
	ms = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if ms != 0 {
		mt = Fn8964(m, i, P)
		a = m.M
		j = mt
		goto aU
	}
dv:
	mu = Fn8965(m, i, P)
	a = m.M
	j = mu
	goto aU
du:
	f7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f7 {
		goto aV
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f8
	if f8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[26])))
	H = Fn8980(m, C, mw)
	a = m.M
	if H != 0 {
		goto dw
	}
	gg = 0
dx:
	cY = 0
	l = d
	n = cY
	o = cY
	p = w
	q = gg
	r = 272
	s = cY
	t = j
	goto a
T:
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+52))
	gs = *(*int32)(unsafe.Add(a, uint32(gq)+56))
	if gs == 0 {
		goto aW
	}
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	if gt == 0 {
		goto aW
	}
	mH = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, i, Q)
	a = m.M
	v = mH
aX:
	if v != 0 {
		goto dy
	}
	gu = 0
	dm = Q
	dn = gu
	do = w
	dp = 272
	dq = gu
	dr = j
	goto S
aY:
	*(*int32)(unsafe.Add(a, uint32(gn))) = gm + 1
	mG = *(*int32)(unsafe.Add(a, uint32(gp)))
	Q = mG
	goto T
aZ:
	gk = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[29])))
	gl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gl {
		Q = c0
		goto T
	}
	gm = gl
	gn = c0
	gp = gk + 909920
	goto aY
a0:
	if gh == 0 {
		goto aZ
	}
	gi = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[30])))
	gj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741824 <= gj {
		Q = cZ
		goto T
	}
	gm = gj
	gn = cZ
	gp = gi + 909692
	goto aY
dw:
	mx = m.G12
	if H == mx {
		goto a1
	}
	my = m.G11
	if H == my {
		goto a1
	}
	mz = m.G5
	if H != mz {
		goto dz
	}
a1:
	mA = m.G12
	gb = base.B2i32(H == mA)
dA:
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gc {
		goto a2
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gd
	if gd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	if gb == 0 {
		goto aZ
	}
	mB = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[30])))
	mC = m.G12
	if bd == mC {
		goto a3
	}
	mD = m.G11
	if bd == mD {
		goto a3
	}
	mE = m.G5
	if bd != mE {
		goto dB
	}
a3:
	mF = m.G12
	gh = base.B2i32(bd == mF)
	goto a0
dz:
	f9 = 0
	ga = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if f9 <= ga {
		gb = ga
		goto dA
	}
	ds = H
	dt = f9
	du = 272
	dv = j
	goto R
dB:
	ge = 0
	gf = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if ge <= gf {
		gh = gf
		goto a0
	}
	gg = ge
	goto dx
aW:
	if gr == 0 {
		goto dC
	}
	mI = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	if mI != 0 {
		mJ = Fn8964(m, i, Q)
		a = m.M
		v = mJ
		goto aX
	}
dC:
	mK = Fn8965(m, i, Q)
	a = m.M
	v = mK
	goto aX
dy:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto a4
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a4:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[26])))
	I = Fn8980(m, C, mM)
	a = m.M
	if I != 0 {
		goto dD
	}
	gE = 0
dE:
	gF = 0
	l = d
	n = gF
	o = v
	p = w
	q = gE
	r = 273
	s = gF
	t = j
	goto a
U:
	gO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+52))
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+56))
	if gQ == 0 {
		goto a5
	}
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	if gR == 0 {
		goto a5
	}
	mX = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	k = mX
a6:
	if k != 0 {
		goto dF
	}
	ds = R
	dt = v
	du = 273
	dv = j
	goto R
a7:
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM + 1
	mW = *(*int32)(unsafe.Add(a, uint32(gN)))
	R = mW
	goto U
a8:
	gJ = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[31])))
	gK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gK {
		R = c2
		goto U
	}
	gL = c2
	gM = gK
	gN = gJ + 909924
	goto a7
a9:
	if gG == 0 {
		goto a8
	}
	gH = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[32])))
	gI = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gI {
		R = c1
		goto U
	}
	gL = c1
	gM = gI
	gN = gH + 909696
	goto a7
dD:
	mN = m.G12
	if I == mN {
		goto ba
	}
	mO = m.G11
	if I == mO {
		goto ba
	}
	mP = m.G5
	if I != mP {
		goto dG
	}
ba:
	mQ = m.G12
	gz = base.B2i32(I == mQ)
dH:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto bb
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bb:
	if gz == 0 {
		goto a8
	}
	mR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[32])))
	mS = m.G12
	if be == mS {
		goto bc
	}
	mT = m.G11
	if be == mT {
		goto bc
	}
	mU = m.G5
	if be != mU {
		goto dI
	}
bc:
	mV = m.G12
	gG = base.B2i32(be == mV)
	goto a9
dG:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if gx <= gy {
		gz = gy
		goto dH
	}
	dm = I
	dn = v
	do = w
	dp = 273
	dq = gx
	dr = j
	goto S
dI:
	gC = 0
	gD = m.Env.PyObject_IsTrue(m, be)
	a = m.M
	if gC <= gD {
		gG = gD
		goto a9
	}
	gE = gC
	goto dE
a5:
	if gP == 0 {
		goto dJ
	}
	mY = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	if mY != 0 {
		mZ = Fn8964(m, i, R)
		a = m.M
		k = mZ
		goto a6
	}
dJ:
	m0 = Fn8965(m, i, R)
	a = m.M
	k = m0
	goto a6
dF:
	gS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gS {
		goto bd
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gT
	if gT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bd:
	m1 = m.G12
	if v == m1 {
		goto be
	}
	m2 = m.G11
	if v == m2 {
		goto be
	}
	m3 = m.G5
	if v != m3 {
		goto dK
	}
be:
	m4 = m.G12
	gW = base.B2i32(v == m4)
dL:
	if gW == 0 {
		goto dM
	}
	m5 = m.G12
	if k == m5 {
		goto bf
	}
	m6 = m.G11
	if k == m6 {
		goto bf
	}
	m7 = m.G5
	if k != m7 {
		goto dN
	}
bf:
	m8 = m.G12
	hH = base.B2i32(k == m8)
dO:
	if hH == 0 {
		goto bg
	}
	nF = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[33])))
	nG = m.G12
	if bi == nG {
		goto bh
	}
	nH = m.G11
	if bi == nH {
		goto bh
	}
	nI = m.G5
	if bi != nI {
		goto dP
	}
bh:
	nJ = m.G12
	hK = base.B2i32(bi == nJ)
dQ:
	if hK == 0 {
		goto bg
	}
	hL = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[33])))
	hM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741824 <= hM {
		ad = c7
		goto bi
	}
	hP = hM
	hQ = c7
	hR = hL + 904860
dR:
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hP + 1
	nK = *(*int32)(unsafe.Add(a, uint32(hR)))
	ad = nK
bi:
	hS = 0
	az = Fn8967(m, j, ad, hS)
	a = m.M
	if az != 0 {
		goto dS
	}
	aF = ad
	aG = hS
	aH = v
	aI = w
	aJ = 276
	aK = k
	aL = j
	goto i
dK:
	gU = 0
	gV = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gU <= gV {
		gW = gV
		goto dL
	}
	l = d
	n = 0
	o = v
	p = w
	q = gU
	r = 275
	s = k
	t = j
	goto a
bj:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = v
	c = h4
	g = k
	h = h5
	goto h
dT:
	h0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h0 {
		goto bk
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h1
	if h1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bk:
	h2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h2 {
		f = v
		c = bP
		g = k
		h = j
		goto h
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h3
	if h3 != 0 {
		f = v
		c = bP
		g = k
		h = j
		goto h
	}
	h4 = bP
	h5 = j
	goto bj
bl:
	bQ = 0
	aW = hW
	b7 = hX
	b8 = bQ
	b9 = v
	ca = w
	cb = bQ
	cc = hY
	ai = bQ
	cd = bQ
	ce = k
	cf = hZ
	goto G
dM:
	if cC == 0 {
		goto dU
	}
	m9 = m.G12
	g1 = base.B2i32(B == m9)
dV:
	if g1 == 0 {
		S = j
		goto V
	}
	c3 = 0
	g2 = 1
	y = Fn8966(m, j, -1, g2)
	a = m.M
	if y == c3 {
		g4 = c3
		goto bm
	}
	na = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[33])))
	if y == g3 {
		bN = g2
		goto W
	}
	nb = m.G5
	if y != nb {
		goto dW
	}
	bN = 0
W:
	hd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hd {
		goto bn
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = he
	if he != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bn:
	if bN == 0 {
		S = j
		goto V
	}
	hf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+56))
	if hg == 0 {
		goto dX
	}
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if hh != 0 {
		goto dY
	}
dX:
	no = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = no
	np = m.G1
	nq = m.G10
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+58379, b+32)
	a = m.M
dZ:
	l = d
	n = 0
	o = v
	p = w
	q = c3
	r = 279
	s = k
	t = j
	goto a
dN:
	gX = 0
	gY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gX <= gY {
		hH = gY
		goto dO
	}
	jI = gX
	goto aP
V:
	nv = m.G12
	if k == nv {
		goto bo
	}
	nw = m.G11
	if k == nw {
		goto bo
	}
	nx = m.G5
	if k != nx {
		goto d0
	}
bo:
	ny = m.G12
	hn = base.B2i32(k == ny)
d1:
	if hn == 0 {
		goto bp
	}
	nz = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[33])))
	nA = m.G12
	if bh == nA {
		goto bq
	}
	nB = m.G11
	if bh == nB {
		goto bq
	}
	nC = m.G5
	if bh != nC {
		goto d2
	}
bq:
	nD = m.G12
	hq = base.B2i32(bh == nD)
d3:
	if hq == 0 {
		goto bp
	}
	hr = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[33])))
	hs = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741824 <= hs {
		ac = c5
		goto br
	}
	hv = hs
	hw = c5
	hx = hr + 904860
d4:
	*(*int32)(unsafe.Add(a, uint32(hw))) = hv + 1
	nE = *(*int32)(unsafe.Add(a, uint32(hx)))
	ac = nE
br:
	hy = 0
	ay = Fn8967(m, w, ac, hy)
	a = m.M
	if ay != 0 {
		goto d5
	}
	aF = ac
	aG = hy
	aH = v
	aI = w
	aJ = 280
	aK = k
	aL = S
	goto i
dW:
	nc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nd = m.G20
	if nc != nd {
		goto d6
	}
	ne = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ne != 1 {
		goto d7
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c4 = bf & 32
	g5 = int32(uint32(bf)>>2) & 7
	if g5 == 1 {
		goto d8
	}
	if g5 != 2 {
		goto d9
	}
	if c4 == 0 {
		goto ea
	}
	if bf&64 != 0 {
		goto eb
	}
	g6 = 28
ec:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(y+g6))))
	bg = nf
r:
	if bg == 32 {
		ha = 2
		goto ed
	}
d7:
	ha = 3
ed:
	bN = base.B2i32(2 == ha)
	goto W
bm:
	l = d
	n = 0
	o = v
	p = w
	q = g4
	r = 278
	s = k
	t = j
	goto a
dU:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if g0 < gZ {
		g4 = gZ
		goto bm
	}
	g1 = g0
	goto dV
d6:
	hb = 0
	nn = m.Env.PyObject_RichCompare(m, y, g3, int32(2))
	a = m.M
	hc = Fn8951(m, nn)
	a = m.M
	if hb <= hc {
		bN = hc
		goto W
	}
	aF = y
	aG = hb
	aH = v
	aI = w
	aJ = 278
	aK = k
	aL = j
	goto i
d9:
	if c4 == 0 {
		goto ee
	}
	if bf&64 != 0 {
		goto ef
	}
	g8 = 28
eg:
	g9 = y + g8
eh:
	nm = *(*int32)(unsafe.Add(a, uint32(g9)))
	bg = nm
	goto r
ea:
	nj = *(*int32)(unsafe.Add(a, uint32(y)+28))
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(nj))))
	bg = nk
	goto r
d8:
	if c4 == 0 {
		goto ei
	}
	if bf&64 != 0 {
		goto ej
	}
	g7 = 28
ek:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(y+g7))))
	bg = ng
	goto r
eb:
	g6 = 20
	goto ec
ei:
	nh = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	bg = ni
	goto r
ej:
	g7 = 20
	goto ek
ee:
	nl = *(*int32)(unsafe.Add(a, uint32(y)+28))
	g9 = nl
	goto eh
ef:
	g8 = 20
	goto eg
el:
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hj {
		goto bs
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hk
	if hk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bs:
	S = hi
	goto V
dY:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[34])))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, j, nu)
	a = m.M
	if hi != 0 {
		goto el
	}
	goto dZ
bt:
	l = d
	n = 0
	o = v
	p = w
	q = hG
	r = 280
	s = k
	t = S
	goto a
d0:
	hl = 0
	hm = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if hm < hl {
		hG = hl
		goto bt
	}
	hn = hm
	goto d1
bp:
	ht = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[35])))
	hu = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hu {
		ac = c6
		goto br
	}
	hv = hu
	hw = c6
	hx = ht + 904856
	goto d4
d2:
	ho = 0
	hp = m.Env.PyObject_IsTrue(m, bh)
	a = m.M
	if hp < ho {
		hG = ho
		goto bt
	}
	hq = hp
	goto d3
d5:
	hz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hz {
		goto bu
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hA
	if hA != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bu:
	hB = 0
	bO = Fn8967(m, ay, S, hB)
	a = m.M
	if bO == 0 {
		hW = ay
		hX = hB
		hY = 280
		hZ = S
		goto bl
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hC {
		goto bv
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hD
	if hD != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bv:
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hE {
		f = v
		c = bO
		g = k
		h = S
		goto h
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hF
	if hF != 0 {
		f = v
		c = bO
		g = k
		h = S
		goto h
	}
	h4 = bO
	h5 = S
	goto bj
bg:
	hN = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[35])))
	hO = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hO {
		ad = c8
		goto bi
	}
	hP = hO
	hQ = c8
	hR = hN + 904856
	goto dR
dP:
	hI = 0
	hJ = m.Env.PyObject_IsTrue(m, bi)
	a = m.M
	if hJ < hI {
		jI = hI
		goto aP
	}
	hK = hJ
	goto dQ
dS:
	hT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hT {
		goto bw
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hU
	if hU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bw:
	hV = 0
	bP = Fn8967(m, az, w, hV)
	a = m.M
	if bP != 0 {
		goto dT
	}
	hW = az
	hX = hV
	hY = 276
	hZ = j
	goto bl
X:
	in = *(*int32)(unsafe.Add(a, uint32(i)+4))
	io = *(*int32)(unsafe.Add(a, uint32(in)+52))
	ip = *(*int32)(unsafe.Add(a, uint32(in)+56))
	if ip == 0 {
		goto bx
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if iq == 0 {
		goto bx
	}
	nX = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, i, T)
	a = m.M
	e = nX
by:
	if e != 0 {
		goto em
	}
	dm = T
	dn = f
	do = c
	dp = 282
	dq = g
	dr = h
	goto S
bz:
	*(*int32)(unsafe.Add(a, uint32(il))) = ik + 1
	nW = *(*int32)(unsafe.Add(a, uint32(im)))
	T = nW
	goto X
bA:
	ii = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[36])))
	ij = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ij {
		T = da
		goto X
	}
	ik = ij
	il = da
	im = ii + 909928
	goto bz
bB:
	if ie == 0 {
		goto bA
	}
	ig = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[37])))
	ih = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741824 <= ih {
		T = c9
		goto X
	}
	ik = ih
	il = c9
	im = ig + 909700
	goto bz
dn:
	nN = m.G12
	if J == nN {
		goto bC
	}
	nO = m.G11
	if J == nO {
		goto bC
	}
	nP = m.G5
	if J != nP {
		goto en
	}
bC:
	nQ = m.G12
	h8 = base.B2i32(J == nQ)
eo:
	h9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h9 {
		goto bD
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ia
	if ia != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bD:
	if h8 == 0 {
		goto bA
	}
	nR = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[37])))
	nS = m.G12
	if bj == nS {
		goto bE
	}
	nT = m.G11
	if bj == nT {
		goto bE
	}
	nU = m.G5
	if bj != nU {
		goto ep
	}
bE:
	nV = m.G12
	ie = base.B2i32(bj == nV)
	goto bB
en:
	h6 = 0
	h7 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if h6 <= h7 {
		h8 = h7
		goto eo
	}
	jL = J
	jM = h6
	jN = f
	jO = c
	jP = 282
	jQ = g
	jR = h
	goto aO
ep:
	ib = 0
	ic = m.Env.PyObject_IsTrue(m, bj)
	a = m.M
	if ib <= ic {
		ie = ic
		goto bB
	}
	id = ib
	goto do
bx:
	if io == 0 {
		goto eq
	}
	nY = *(*int32)(unsafe.Add(a, uint32(io)+12))
	if nY != 0 {
		nZ = Fn8964(m, i, T)
		a = m.M
		e = nZ
		goto by
	}
eq:
	n0 = Fn8965(m, i, T)
	a = m.M
	e = n0
	goto by
em:
	ir = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ir {
		goto bF
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = is
	if is != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bF:
	it = 283
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[26])))
	K = Fn8980(m, C, n2)
	a = m.M
	if K == 0 {
		l = d
		n = e
		o = f
		p = c
		q = 0
		r = it
		s = g
		t = h
		goto a
	}
	n3 = m.G12
	if K == n3 {
		goto bG
	}
	n4 = m.G11
	if K == n4 {
		goto bG
	}
	n5 = m.G5
	if K != n5 {
		goto er
	}
bG:
	n6 = m.G12
	iv = base.B2i32(K == n6)
es:
	iw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iw {
		goto bH
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ix
	if ix != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bH:
	if iv == 0 {
		goto bI
	}
	n7 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[38])))
	n8 = m.G12
	if bk == n8 {
		goto bJ
	}
	n9 = m.G11
	if bk == n9 {
		goto bJ
	}
	oa = m.G5
	if bk != oa {
		goto et
	}
bJ:
	ob = m.G12
	iA = base.B2i32(bk == ob)
eu:
	if iA == 0 {
		goto bI
	}
	iB = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[38])))
	iC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741824 <= iC {
		U = db
		goto bK
	}
	iF = db
	iG = iC
	iH = iB + 909748
ev:
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG + 1
	oc = *(*int32)(unsafe.Add(a, uint32(iH)))
	U = oc
bK:
	iI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+52))
	iK = *(*int32)(unsafe.Add(a, uint32(iI)+56))
	if iK == 0 {
		goto bL
	}
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	if iL == 0 {
		goto bL
	}
	od = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	u = od
bM:
	if u != 0 {
		goto ew
	}
	bY = U
	bZ = 0
	b0 = e
	b1 = f
	b2 = c
	b3 = 283
	b4 = g
	b5 = h
	goto al
er:
	iu = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= iu {
		iv = iu
		goto es
	}
	aF = K
	aG = e
	aH = f
	aI = c
	aJ = 283
	aK = g
	aL = h
	goto i
bI:
	iD = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[39])))
	iE = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iE {
		U = dc
		goto bK
	}
	iF = dc
	iG = iE
	iH = iD + 910032
	goto ev
et:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, bk)
	a = m.M
	if iz < iy {
		bl = e
		bm = f
		bn = c
		bo = iy
		bp = it
		bq = g
		br = h
		goto g
	}
	iA = iz
	goto eu
bL:
	if iJ == 0 {
		goto ex
	}
	oe = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	if oe != 0 {
		of = Fn8964(m, i, U)
		a = m.M
		u = of
		goto bM
	}
ex:
	og = Fn8965(m, i, U)
	a = m.M
	u = og
	goto bM
ew:
	iM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iM {
		goto bN
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iN
	if iN != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bN:
	oh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[26])))
	if e == iO {
		goto ey
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oi = m.G34
	if iP != oi {
		goto ez
	}
	oj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dd = oj & 1
bO:
	if dd == 0 {
		goto eA
	}
ey:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[40])))
	aA = m.Env.PyNumber_Add(m, on, c)
	a = m.M
	if aA != 0 {
		goto eB
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 286
	s = g
	t = h
	goto a
b:
	oK = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[41])))
	oL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if jm == 0 {
		goto eC
	}
	oM = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, x, jl)
	a = m.M
	E = oM
eD:
	if E != 0 {
		goto eE
	}
	l = d
	n = e
	o = f
	p = x
	q = u
	r = 300
	s = g
	t = h
	goto a
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = aB
	goto b
eA:
	oq = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[42])))
	if e == iV {
		goto eF
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	or = m.G34
	if iW != or {
		goto eG
	}
	os = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if os&-6 != 8 {
		goto bP
	}
	ot = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = base.B2i32(ot == 1)
bQ:
	if de == 0 {
		goto bP
	}
eF:
	bS = Fn8967(m, u, c, 0)
	a = m.M
	if bS != 0 {
		goto eH
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 288
	s = g
	t = h
	goto a
ez:
	ok = m.G33
	if iP == ok {
		pb = *(*float64)(unsafe.Add(a, uint32(e)+8))
		dd = base.F64_eq(pb, float64(0))
		goto bO
	}
	ol = m.Env.PyObject_RichCompare(m, e, iO, int32(2))
	a = m.M
	iQ = Fn8951(m, ol)
	a = m.M
	if 0 <= iQ {
		dd = iQ
		goto bO
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 285
	s = g
	t = h
	goto a
eB:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[43])))
	bR = m.Env.PyNumber_Add(m, aA, op)
	a = m.M
	if bR == 0 {
		aN = aA
		aO = e
		aP = f
		aQ = c
		aR = u
		aS = 286
		aT = g
		aU = h
		goto o
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iR {
		goto bR
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iS
	if iS != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bR:
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iT {
		x = bR
		goto b
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iU
	if iU == 0 {
		aB = bR
		goto e
	}
	x = bR
	goto b
bP:
	ow = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[44])))
	if e == i0 {
		goto eI
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ox = m.G34
	if i1 != ox {
		goto eJ
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if oy&-6 != 8 {
		goto bS
	}
	oz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	df = base.B2i32(oz == 2)
bT:
	if df == 0 {
		goto bS
	}
eI:
	bT = Fn8967(m, c, u, 0)
	a = m.M
	if bT != 0 {
		goto eK
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 290
	s = g
	t = h
	goto a
eG:
	ou = m.G33
	if iW == ou {
		pc = *(*float64)(unsafe.Add(a, uint32(e)+8))
		de = base.F64_eq(pc, float64(1))
		goto bQ
	}
	ov = m.Env.PyObject_RichCompare(m, e, iV, int32(2))
	a = m.M
	iX = Fn8951(m, ov)
	a = m.M
	if 0 <= iX {
		de = iX
		goto bQ
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 287
	s = g
	t = h
	goto a
eH:
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iY {
		x = bS
		goto b
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ
	if iZ == 0 {
		aB = bS
		goto e
	}
	x = bS
	goto b
bS:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[45])))
	i5 = Fn8962(m, e, oD, 3)
	a = m.M
	if 0 <= i5 {
		goto eL
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 291
	s = g
	t = h
	goto a
eJ:
	oA = m.G33
	if i1 == oA {
		pd = *(*float64)(unsafe.Add(a, uint32(e)+8))
		df = base.F64_eq(pd, float64(2))
		goto bT
	}
	oB = m.Env.PyObject_RichCompare(m, e, i0, int32(2))
	a = m.M
	i2 = Fn8951(m, oB)
	a = m.M
	if 0 <= i2 {
		df = i2
		goto bT
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 289
	s = g
	t = h
	goto a
eK:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i3 {
		x = bT
		goto b
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i4
	if i4 == 0 {
		aB = bT
		goto e
	}
	x = bT
	goto b
eL:
	if i5 == 0 {
		goto eM
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i6 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i6 + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	i7 = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bU = m.Env.PyObject_VectorcallMethod(m, oF, b+80, int32(-2147483645), int32(0))
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i8 {
		goto bU
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i9
	if i9 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bU:
	if bU != 0 {
		goto eO
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 292
	s = g
	t = h
	goto a
eM:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[46])))
	jc = Fn8962(m, e, oH, 4)
	a = m.M
	if 0 <= jc {
		goto eP
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 293
	s = g
	t = h
	goto a
eO:
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ja {
		x = bU
		goto b
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jb
	if jb == 0 {
		aB = bU
		goto e
	}
	x = bU
	goto b
eP:
	if jc == 0 {
		goto eQ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	je = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bV = m.Env.PyObject_VectorcallMethod(m, oJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jf {
		goto bV
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jg
	if jg != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bV:
	if bV != 0 {
		goto eS
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 294
	s = g
	t = h
	goto a
eQ:
	bW = Fn8967(m, u, c, 0)
	a = m.M
	if bW != 0 {
		goto eT
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 298
	s = g
	t = h
	goto a
eS:
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jh {
		x = bV
		goto b
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ji
	if ji == 0 {
		aB = bV
		goto e
	}
	x = bV
	goto b
eT:
	jj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jj {
		x = bW
		goto b
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jk
	if jk != 0 {
		x = bW
		goto b
	}
	aB = bW
	goto e
eC:
	oN = m.Env.PyObject_GetAttr(m, x, jl)
	a = m.M
	E = oN
	goto eD
eE:
	oO = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[47])))
	oP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(oP)+64))
	if jo == 0 {
		goto eU
	}
	dg = 300
	oQ = m.G1
	oR = m.Env.Py_EnterRecursiveCall(m, oQ+12646)
	a = m.M
	if oR != 0 {
		jF = E
		jG = dg
		goto bW
	}
	dh = 0
	jp = m.T0[jo].(func(*base.Module, int32, int32, int32) int32)(m, E, jn, dh)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jp != 0 {
		W = jp
		goto bX
	}
	oS = m.Env.PyErr_Occurred(m)
	a = m.M
	if oS != 0 {
		aC = E
		aD = dh
		aE = dg
		goto j
	}
	oT = m.G1
	oU = m.G14
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	m.Env.PyErr_SetString(m, oV, oT+45831)
	a = m.M
	aC = E
	aD = dh
	aE = dg
j:
	jH = 0
	aW = aC
	b7 = aD
	b8 = e
	b9 = f
	ca = x
	cb = u
	cc = aE
	ai = jH
	cd = jH
	ce = g
	cf = h
	goto G
bW:
	aC = jF
	aD = 0
	aE = jG
	goto j
bY:
	aC = jD
	aD = jE
	aE = 300
	goto j
bX:
	jr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jr {
		goto bZ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = js
	if js != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bZ:
	oW = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[41])))
	oX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if ju == 0 {
		goto eV
	}
	oY = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, W, jt)
	a = m.M
	F = oY
eW:
	if F != 0 {
		goto eX
	}
	aN = W
	aO = e
	aP = f
	aQ = x
	aR = u
	aS = 300
	aT = g
	aU = h
	goto o
eU:
	di = 0
	jq = m.Env.PyObject_Call(m, E, jn, di)
	a = m.M
	if jq == di {
		jD = E
		jE = di
		goto bY
	}
	W = jq
	goto bX
eV:
	oZ = m.Env.PyObject_GetAttr(m, W, jt)
	a = m.M
	F = oZ
	goto eW
eX:
	jv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jv {
		goto b0
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jw
	if jw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b0:
	o0 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[48])))
	o1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(o1)+64))
	if jy == 0 {
		goto eY
	}
	dj = 300
	o2 = m.G1
	o3 = m.Env.Py_EnterRecursiveCall(m, o2+12646)
	a = m.M
	if o3 != 0 {
		jF = F
		jG = dj
		goto bW
	}
	dk = 0
	jz = m.T0[jy].(func(*base.Module, int32, int32, int32) int32)(m, F, jx, dk)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jz != 0 {
		bX = jz
		goto b1
	}
	o4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o4 != 0 {
		aC = F
		aD = dk
		aE = dj
		goto j
	}
	o5 = m.G1
	o6 = m.G14
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	m.Env.PyErr_SetString(m, o7, o5+45831)
	a = m.M
	aC = F
	aD = dk
	aE = dj
	goto j
b1:
	jB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jB {
		aj = bX
		ak = d
		al = e
		am = f
		an = x
		ao = u
		ap = g
		aq = h
		goto m
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jC
	if jC != 0 {
		aj = bX
		ak = d
		al = e
		am = f
		an = x
		ao = u
		ap = g
		aq = h
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aj = bX
	ak = d
	al = e
	am = f
	an = x
	ao = u
	ap = g
	aq = h
	goto m
eY:
	dl = 0
	jA = m.Env.PyObject_Call(m, F, jx, dl)
	a = m.M
	if jA == dl {
		jD = F
		jE = dl
		goto bY
	}
	bX = jA
	goto b1
}
func Fn9001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, iV, b, c, ar, iW, iX, iY, iZ, k, dz, b6, i0, i1, b7, b8 int32
	var b9, Z, dA, i2, dB, i3, as, dC, dD, ca, i4, i5, i6, a5, dE, i7 int32
	var i8, at, a6, dF, dG, dH, dI, a7, dJ, i9, ja, au, a8, dK, dL, dM int32
	var dN, cb, dO, jb, cc, jc, av, dP, dQ, jd, je, jf, dR, x, jg, jh int32
	var cd, ce, dS, dT, dU, dV, aw, dW, dX, dY, ji, f, a9, dZ, d0, d1 int32
	var d2, O, ba, d3, jj, jk, d4, d5, cf, d6, jl, d7, cg, d8, d9, ax int32
	var jm, jn, jo, jp, ch, ea, eb, jq, jr, js, bb, ec, ci, ed, ay, ee int32
	var l, ef, eg, cj, jt, ck, P, eh, ei, ej, ek, cl, ju, el, em, jv int32
	var jw, jx, en, jy, jz, eo, ep, eq, er, es, et, eu, ev, ew, az, g int32
	var ex, n, jA, jB, jC, jD, ey, ez, eA, eB, jE, cm, eC, jF, jG, Q int32
	var jH, cn, jI, eD, bc, co, jJ, jK, jL, eE, eF, jM, jN, aa, bd, eG int32
	var eH, eI, eJ, eK, eL, eM, jO, jP, jQ, jR, eN, eO, eP, eQ, jS, cp int32
	var eR, jT, jU, aA, cq, jV, eS, be, cr, jW, jX, jY, eT, eU, jZ, j0 int32
	var ab, cs, eV, eW, ct, eX, eY, cu, j1, j2, aB, bf, eZ, e0, e1, e2 int32
	var bg, e3, j3, j4, aC, bh, e4, e5, e6, e7, bi, e8, j5, j6, aD, bj int32
	var e9, fa, fb, fc, fd, fe, ff, j7, u, fg, aE, A, B, C, D, j8 int32
	var cv, fh, j9, cw, cx, fi, ka, kb, E, F, fj, fk, fl, fm, fn, fo int32
	var cy, kc, bk, cz, kd, ke, kf, fp, fq, kg, kh, aF, bl, fr, fs, cA int32
	var ft, fu, fv, fw, ki, cB, kj, aG, fx, fy, kk, kl, km, cC, cD, fz int32
	var fA, bm, kn, ko, fB, kp, kq, kr, aH, bn, ks, kt, cE, aI, fC, fD int32
	var cF, cG, cH, fE, fF, bo, aJ, bp, ku, kv, kw, aK, fG, fH, fI, cI int32
	var fJ, fK, cJ, fL, fM, cK, kx, ky, aL, kz, fN, fO, bq, fP, kA, kB int32
	var aM, kC, fQ, fR, br, fS, kD, kE, aN, kF, fT, fU, fV, fW, bs, R int32
	var bt, bu, S, aO, fX, fY, fZ, kG, bv, aP, bw, f0, kH, kI, aQ, kJ int32
	var f1, f2, G, H, kK, kL, I, kM, kN, cL, aR, f3, f4, cM, cN, f5 int32
	var f6, bx, T, by, kO, h, kP, f7, f8, f9, kQ, kR, ga, gb, cO, gc int32
	var kS, gd, cP, ge, gf, aS, kT, kU, kV, kW, cQ, gg, gh, kX, kY, kZ int32
	var bz, gi, cR, gj, cS, gk, gl, o, gm, gn, cT, k0, cU, U, gp, gq int32
	var gr, gs, gt, k1, gu, gv, k2, k3, k4, k5, k6, gw, gx, gy, i, gz int32
	var gA, q, gB, gC, k7, k8, k9, la, gD, gE, gF, gG, bA, lb, lc, ld int32
	var gH, gI, le, cV, gJ, lf, lg, V, lh, gK, li, lj, aT, lk, gL, gM int32
	var gN, gO, ll, lm, ln, lo, gP, gQ, gR, gS, lp, cW, gT, lq, lr, aU int32
	var gU, ls, lt, aV, cX, gV, gW, cY, gX, gY, cZ, lu, lv, aW, lw, gZ int32
	var g0, lx, ly, g1, c0, c1, g2, g3, g4, W, X, c2, c3, c4, c5, c6 int32
	var c7, bB, lz, lA, bC, g5, g6, g7, g8, lB, lC, bD, g9, ha, hb, hc int32
	var lD, lE, bE, hd, he, lF, c8, lG, lH, lI, lJ, lK, c9, da, db, dc int32
	var hf, hg, hh, ac, ad, bF, bG, bH, bI, bJ, bK, bL, lL, lM, lN, J int32
	var lO, lP, dd, ae, hi, hj, de, df, hk, hl, bM, bN, Y, lQ, d, bO int32
	var hm, hn, ho, hp, bP, K, hq, lR, lS, hr, hs, bQ, ht, lT, hu, dg int32
	var hv, hw, aX, lU, lV, lW, lX, dh, hx, hy, lY, lZ, l2, aY, hz, di int32
	var hA, aZ, hB, hC, p, hD, hE, l3, dj, af, hF, hG, l4, l5, hH, hI int32
	var hJ, hK, e, hL, hM, j, hN, hO, l6, l7, l8, l9, hP, hQ, hR, hS int32
	var ma, dk, hT, mb, mc, L, md, dl, me, bR, dm, mf, mg, mh, hU, hV int32
	var mi, mj, a0, bS, hW, hX, hY, hZ, dn, h0, h1, mk, ml, mm, mn, h2 int32
	var h3, h4, h5, mo, do, h6, mp, mq, a1, dp, mr, bT, dq, ms, mt, mu int32
	var h7, h8, mv, mw, a2, dr, h9, ia, ds, ib, ic, id, mx, my, bU, bV int32
	var ie, ig, ih, ii, ij, mz, ik, mA, il, im, in, io, mB, mC, mD, ip int32
	var iq, bW, bX, bY, bZ, b0, b1, ir, is, it, dt, mE, iu, iv, mF, mG int32
	var mH, r, s, t, iw, ix, a3, a4, du, v, w, dv, dw, dx, b2, y int32
	var ag, ah, ai, z, aj, ak, al, b3, iy, iz, b4, iA, iB, iC, iD, b5 int32
	var iE, iF, iG, iH, iI, dy, am, an, ao, ap, aq, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU int32
	_, _, _, _, _, _, _, _, _ = jp, js, jx, kW, kZ, k4, lX, l2, mH
	N = 0
	iV = m.G0
	b = iV - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	c = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	if c != 0 {
		goto bs
	}
	b8 = N
	b9 = 1950
T:
	Z = 0
	y = b8
	ag = b9
	ah = Z
	ai = Z
	z = Z
	aj = Z
	ak = Z
	al = Z
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b3 == 0 {
		goto i
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iy {
		goto i
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iz
	if iz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b4 == 0 {
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iA {
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iB
	if iB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	iC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iC {
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iD
	if iD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b5 == 0 {
		goto l
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iE {
		goto l
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iF
	if iF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	iG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iG {
		goto m
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iH
	if iH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	iI = m.G1
	Fn8838(m, iI+58617, ag, iI+3178)
	a = m.M
	dy = 0
	am = ah
	an = ai
	ao = aj
	ap = ak
	aq = al
U:
	if c == 0 {
		goto n
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iJ {
		goto n
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iK
	if iK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iL {
		goto o
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iM
	if iM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if an == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	if aq == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	if ap == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if ao == 0 {
		goto s
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iT {
		goto s
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iU
	if iU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	m.G0 = b + 192
	return dy
bt:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		dB = b7
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
	i2 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dB = i2
bu:
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = c
	i3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = i3 + 4866
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	as = Fn8842(m, k, b+144|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	if as != 0 {
		goto bv
	}
	v = b6
	w = 1955
b:
	dv = v
	dw = w
	dx = 0
V:
	b2 = 0
	y = dv
	ag = dw
	ah = k
	ai = b2
	z = dx
	aj = b2
	ak = b2
	al = b2
	goto d
bs:
	ar = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	iX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[50])))
	iY = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[13])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	k = Fn8834(m, ar+770712, iW, iX, iY, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	dz = 1951
	if k == 0 {
		b8 = N
		b9 = dz
		goto T
	}
	b6 = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[52])))
	b7 = m.Env.PyObject_CallObject(m, i1, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = b7
	if b7 != 0 {
		goto bt
	}
	b8 = b6
	b9 = dz
	goto T
bv:
	dC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[53])))
	i6 = m.Env.PyDict_DelItem(m, c, i5)
	a = m.M
	if !(ca <= i6) {
		v = ca
		w = 1956
		goto b
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	dE = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[55])))
	at = Fn8842(m, i8, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = at
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a6 == a5 {
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if at == 0 {
		v = a5
		w = 1958
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto X
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	dJ = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[55])))
	au = Fn8842(m, ja, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = au
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a8 == a7 {
		goto u
	}
	dK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dK {
		goto u
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dL
	if dL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if au == 0 {
		v = a7
		w = 1959
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto Y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	dO = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[13])))
	cc = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[57])))
	jc = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, jb, cc, jc)
	a = m.M
	if av == cb {
		goto bw
	}
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		x = av
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dP + 1
	x = av
Z:
	jg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jh = m.G21
	if jg == jh {
		goto bx
	}
	aw = x
	dW = b + 148
	dX = -2147483648
by:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dY
	ji = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ji
	f = Fn8842(m, aw, dW, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a9 == dY {
		goto v
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dZ {
		goto v
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d0
	if d0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d1 {
		goto aa
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2
	if d2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	O = 1960
	ba = 0
	if f == ba {
		v = ba
		w = O
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jj = m.G31
	if d3 == jj {
		goto bz
	}
	jk = m.G30
	if d3 != jk {
		goto bA
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d4 != 2 {
		ax = d4
		goto ab
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d6 {
		d7 = d5
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d6 + 1
	jl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d7 = jl
bB:
	cg = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < d8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = d8 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	ay = cf
ac:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if ee <= 1073741823 {
		goto bD
	}
	az = b + 184
	g = ay
f:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = ex
	n = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	jA = m.G12
	if g == jA {
		goto ad
	}
	jB = m.G11
	if g == jB {
		goto ad
	}
	jC = m.G5
	if g != jC {
		goto bE
	}
ad:
	jD = m.G12
	eA = base.B2i32(g == jD)
bF:
	if eA == 0 {
		goto bG
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		Q = g
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eB + 1
	Q = g
w:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	cn = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jI
	eD = b + 148
	bc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[55])))
	co = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[59])))
	if co != jJ {
		goto bH
	}
	eE = 24
bI:
	eF = *(*int32)(unsafe.Add(a, uint32(bc+eE)))
	if eF == 0 {
		goto ae
	}
	jM = m.T0[eF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, eD, -2147483646, 0)
	a = m.M
	aa = jM
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	bd = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bd == 0 {
		goto x
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eG {
		goto x
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eH
	if eH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eJ {
		goto af
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eK
	if eK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	if aa == 0 {
		ix = eI
		goto ag
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto ah
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jO = m.G12
	if n == jO {
		goto ai
	}
	jP = m.G11
	if n == jP {
		goto ai
	}
	jQ = m.G5
	if n != jQ {
		goto bK
	}
ai:
	jR = m.G12
	eP = base.B2i32(n == jR)
bL:
	if eP == 0 {
		goto bM
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		aA = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ + 1
	aA = n
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	cq = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jV
	eS = b + 148
	be = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[55])))
	cr = *(*int32)(unsafe.Add(a, uint32(be)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[59])))
	if cr != jW {
		goto bN
	}
	eT = 24
bO:
	eU = *(*int32)(unsafe.Add(a, uint32(be+eT)))
	if eU == 0 {
		goto aj
	}
	jZ = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, be, eS, -2147483646, 0)
	a = m.M
	ab = jZ
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	cs = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eV {
		goto ak
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ak:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	if ab == ct {
		iw = ct
		goto al
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		goto am
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY
	if eY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[55])))
	aB = Fn8842(m, j2, b+148, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aB
	bf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bf == cu {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aB != 0 {
		goto bQ
	}
	a3 = cu
	a4 = 1963
g:
	du = 0
	y = a3
	ag = a4
	ah = k
	ai = g
	z = du
	aj = du
	ak = du
	al = n
	goto d
an:
	v = 0
	w = 1960
	goto b
bw:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bR
	}
	jd = m.G15
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dQ, je)
	a = m.M
	if jf == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dR = Fn8858(m, cc)
	a = m.M
	if dR == 0 {
		goto an
	}
	x = dR
	goto Z
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dS + 1
bS:
	dT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dT {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dT + 1
bT:
	dU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	aw = ce
	dW = b + 144
	dX = 1
	goto by
ap:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	az = eu
	g = ev
	goto f
bD:
	es = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	et = b + 184
	if es != 0 {
		az = et
		g = ay
		goto f
	}
	eu = et
	ev = ay
	ew = f
	goto ap
bA:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	if l == 0 {
		v = ba
		w = O
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ef {
		goto aq
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eg
	if eg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	jt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(jt)+112))
	P = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if P == cj {
		ei = cj
		goto bU
	}
	eh = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eh
	if eh != 0 {
		goto bV
	}
	ei = 1
bU:
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cl
	ju = Fn8845(m)
	a = m.M
	if ju != 0 {
		eo = cl
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	el = m.G1
	if P != 0 {
		goto bW
	}
	em = 24961
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el + em
	jv = m.G24
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, el+48057, b+128)
	a = m.M
	dv = P
	dw = O
	dx = cl
	goto V
bY:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ec {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ec + 1
bZ:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	ed = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ed {
		ay = bb
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ed + 1
	ay = bb
	goto ac
ab:
	if ax < 3 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	jm = m.G1
	jn = m.G24
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, jm+94881, b+96)
	a = m.M
	v = ba
	w = O
	goto b
bz:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d9 == 2 {
		goto bY
	}
	ax = d9
	goto ab
b0:
	ch = 0
	if ax < ch {
		v = ch
		w = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ea = m.G1
	if ax == 1 {
		goto b1
	}
	eb = 24961
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ea + eb
	jq = m.G24
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, ea+48057, b+112)
	a = m.M
	v = ch
	w = O
	goto b
b1:
	eb = 95378
	goto b2
b3:
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if ep <= 1073741823 {
		goto b4
	}
	az = b + 176
	g = P
	goto f
as:
	dv = P
	dw = O
	dx = eo
	goto V
bV:
	en = 0
	jy = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	jz = Fn8846(m, jy, 2)
	a = m.M
	if en <= jz {
		goto b3
	}
	eo = en
	goto as
bW:
	em = 95378
	goto bX
b4:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eq
	er = b + 176
	if eq == 0 {
		eu = er
		ev = P
		ew = l
		goto ap
	}
	az = er
	g = P
	goto f
ag:
	a3 = ix
	a4 = 1961
	goto g
bE:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ez < ey {
		ix = ey
		goto ag
	}
	eA = ez
	goto bF
bG:
	jE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[61])))
	eC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eC {
		Q = cm
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eC + 1
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[61])))
	Q = jG
	goto w
ae:
	jN = m.Env.PyObject_VectorcallDict(m, bc, eD, int32(-2147483646), int32(0))
	a = m.M
	aa = jN
	goto bJ
bH:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(co)+85)))
	if jK&8 == 0 {
		goto ae
	}
	jL = *(*int32)(unsafe.Add(a, uint32(co)+28))
	eE = jL
	goto bI
al:
	a3 = iw
	a4 = 1962
	goto g
bK:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eO < eN {
		iw = eN
		goto al
	}
	eP = eO
	goto bL
bM:
	jS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[61])))
	eR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eR {
		aA = cp
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eR + 1
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[61])))
	aA = jU
	goto y
aj:
	j0 = m.Env.PyObject_VectorcallDict(m, be, eS, int32(-2147483646), int32(0))
	a = m.M
	ab = j0
	goto bP
bN:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+85)))
	if jX&8 == 0 {
		goto aj
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	eT = jY
	goto bO
bQ:
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e1 {
		goto at
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e2
	if e2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	e3 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[55])))
	aC = Fn8842(m, j4, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aC
	bh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bh == bg {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aC == 0 {
		a3 = bg
		a4 = 1965
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto au
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	e8 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[55])))
	aD = Fn8842(m, j6, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj == bi {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aD == 0 {
		a3 = bi
		a4 = 1966
		goto g
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fb {
		goto av
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fc
	if fc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fd
	fe = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ff + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	j7 = m.Env.PyDict_Size(m, c)
	a = m.M
	if fe == j7 {
		goto b6
	}
	il = fd
	im = 0
	in = n
	io = g
b7:
	mB = m.G1
	mC = m.G6
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	m.Env.PyErr_SetString(m, mD, mB+42663)
	a = m.M
	bW = 0
	bX = 1967
	bY = il
	bZ = im
	b0 = in
	b1 = io
C:
	y = bW
	ag = bX
	ah = k
	ai = b1
	z = 0
	aj = bY
	ak = bZ
	al = b0
	goto d
a:
	y = r
	ag = s
	ah = k
	ai = D
	z = t
	aj = E
	ak = F
	al = C
	goto d
aw:
	is = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < is {
		goto ax
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = it
	if it != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	dt = 0
	mE = Fn8845(m)
	a = m.M
	if mE == dt {
		goto b8
	}
	r = dt
	s = K
	t = 0
	goto a
ay:
	bW = iq
	bX = 1970
	bY = E
	bZ = F
	b0 = j
	b1 = e
	goto C
az:
	bW = ip
	bX = 1971
	bY = E
	bZ = F
	b0 = j
	b1 = e
	goto C
b6:
	u = b + 148
	fg = 0
	aE = c
	A = fg
	B = fg
	C = n
	D = g
b9:
	j8 = m.Env.PyDict_Next(m, aE, b+172, b+144, b+188)
	a = m.M
	if j8 == 0 {
		goto ca
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fh = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fh {
		cw = cv
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fh + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cw = j9
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fi = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fi {
		E = cx
		F = cw
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fi + 1
	ka = *(*int32)(unsafe.Add(a, uint32(b)+180))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	E = kb
	F = ka
cc:
	if B == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	if A == fl {
		goto E
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fm {
		goto E
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fn
	if fn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fo
	cy = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kc
	bk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[55])))
	cz = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[59])))
	if cz != kd {
		goto cd
	}
	fp = 24
ce:
	fq = *(*int32)(unsafe.Add(a, uint32(bk+fp)))
	if fq == 0 {
		goto aA
	}
	kg = m.T0[fq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bk, u, -2147483646, 0)
	a = m.M
	aF = kg
cf:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bl == 0 {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fr {
		goto F
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fs
	if fs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
F:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cA
	if aF != 0 {
		goto cg
	}
	r = cA
	s = 1968
	t = 0
	goto a
ch:
	il = E
	im = F
	in = j
	io = e
	goto b7
aB:
	lO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lP = m.G21
	if lO == lP {
		goto ci
	}
	bM = -2147483647
	bN = u
	Y = J
G:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lQ
	d = Fn8842(m, Y, bN, bM)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bO == 0 {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto H
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ho = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ho {
		goto aC
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hp
	if hp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	K = 1969
	if d != 0 {
		goto cj
	}
	r = 0
	s = K
	t = bP
	goto a
ca:
	fz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fz {
		goto aD
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fA
	if fA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8835(m, bm, b+164, b+160, b+156)
	a = m.M
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[64])))
	fB = Fn8841(m, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fB
	if fB != 0 {
		goto ck
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	c5 = 0
	c6 = kp
aE:
	Fn8822(m, c5)
	a = m.M
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c7
	Fn8822(m, c6)
	a = m.M
	bB = m.G1
	Fn8838(m, bB+58617, 1975, bB+3178)
	a = m.M
	Fn8839(m, bm, b+184, b+176, b+180)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	lz = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[55])))
	bC = Fn8842(m, lA, b+148, -2147483647)
	a = m.M
	if bC != 0 {
		goto cl
	}
	ac = c7
	ad = 1977
e:
	bF = ac
	bG = ad
	bH = D
	bI = 0
	bJ = A
	bK = B
	bL = C
I:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn8840(m, bm, lL, lM, lN)
	a = m.M
	y = bF
	ag = bG
	ah = k
	ai = bH
	z = bI
	aj = bJ
	ak = bK
	al = bL
	goto d
aA:
	kh = m.Env.PyObject_VectorcallDict(m, bk, u, int32(-2147483646), int32(0))
	a = m.M
	aF = kh
	goto cf
cd:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+85)))
	if ke&8 == 0 {
		goto aA
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cz)+28))
	fp = kf
	goto ce
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		goto aF
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu
	if fu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aF:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fv
	fw = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[13])))
	cB = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[66])))
	kj = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cB, kj)
	a = m.M
	if aG == fv {
		goto cm
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fx {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fx + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	J = aG
	goto aB
cm:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto aG
	}
	kk = m.G15
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, fy, kl)
	a = m.M
	if km != 0 {
		goto co
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	r = cC
	s = 1969
	t = cC
	goto a
aG:
	cD = Fn8858(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cD
	if cD != 0 {
		J = cD
		goto aB
	}
	r = cA
	s = 1969
	t = 0
	goto a
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	hf = m.G5
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < hg {
		dy = hf
		am = k
		an = c9
		ao = da
		ap = db
		aq = dc
		goto U
	}
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(hh))) = hg + 1
	dy = hh
	am = k
	an = c9
	ao = da
	ap = db
	aq = dc
	goto U
ck:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[53])))
	aH = Fn8841(m, kr)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aH == 0 {
		c5 = bn
		c6 = 0
		goto aE
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	kt = m.G21
	if ks == kt {
		goto cp
	}
	bo = -2147483646
	aJ = 0
	bp = u
J:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	kw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aK = Fn8842(m, kw, bp, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn8822(m, aJ)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aI:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fI
	cI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aJ:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	if aK == cJ {
		c5 = fI
		c6 = cJ
		goto aE
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fL {
		goto aK
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fM
	if fM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aK:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[55])))
	aL = Fn8842(m, ky, b+148, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	kz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8822(m, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	if aL != 0 {
		goto cq
	}
	ac = cK
	ad = 1981
	goto e
cp:
	cE = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fC + 1
cr:
	fD = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fD + 1
cs:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	cG = 3
	cH = b + 144
	fE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fE {
		bo = cG
		aJ = aI
		bp = cH
		goto J
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fF
	if fF != 0 {
		bo = cG
		aJ = aI
		bp = cH
		goto J
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	bo = cG
	aJ = aI
	bp = cH
	goto J
cq:
	fN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fN {
		goto aL
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fO
	if fO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	fP = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[55])))
	aM = Fn8842(m, kB, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	kC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8822(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq
	if aM == 0 {
		ac = bq
		ad = 1982
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fQ {
		goto aM
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fR
	if fR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aM:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
	fS = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[55])))
	aN = Fn8842(m, kE, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aN
	kF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8822(m, kF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = br
	if aN == 0 {
		ac = br
		ad = 1983
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fV = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	bs = b + 148
	R = D
	bt = A
	bu = B
	S = C
	aO = c
	fX = fV
cu:
	fY = 0
	fZ = 1
	kG = Fn9003(m, aO, fX, b+168, b+180, b+176, fZ)
	a = m.M
	switch kG + fZ {
	case 0:
		bF = fY
		bG = 1984
		bH = R
		bI = fY
		bJ = bt
		bK = bu
		bL = S
		goto I
	case 1:
		goto cv
	default:
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8822(m, bu)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	bw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8822(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	f0 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[55])))
	aQ = Fn8842(m, kI, bs, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8822(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	if aQ != 0 {
		goto cw
	}
	W = aP
	X = 1985
c:
	c2 = W
	c3 = X
	c4 = 0
aO:
	bF = c2
	bG = c3
	bH = R
	bI = c4
	bJ = bw
	bK = bv
	bL = S
	goto I
aP:
	bF = g2
	bG = g3
	bH = i
	bI = g4
	bJ = bw
	bK = bv
	bL = q
	goto I
K:
	g2 = c0
	g3 = c1
	g4 = 0
	goto aP
cx:
	c0 = g1
	c1 = 1988
	goto K
aQ:
	if gH == 0 {
		goto cy
	}
	gI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gI {
		V = i
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gI + 1
	V = i
L:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lh
	gK = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	aT = Fn8842(m, lj, bs, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	lk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8822(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aR:
	if aT != 0 {
		goto cz
	}
	c0 = G
	c1 = 1987
	goto K
cv:
	gF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gF {
		goto aS
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gG
	if gG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aS:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	lb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn8822(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bA
	lc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn8822(m, lc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	ld = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn8822(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bA
	c9 = R
	da = bt
	db = bu
	dc = S
	goto aH
cw:
	f1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f1 {
		goto aT
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f2
	if f2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aT:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = G
	H = 1986
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[66])))
	I = Fn8841(m, kL)
	a = m.M
	if I == G {
		W = G
		X = H
		goto c
	}
	kM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kN = m.G21
	if kM == kN {
		goto cA
	}
	bx = -2147483647
	T = I
	by = u
M:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	kO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kO
	h = Fn8842(m, T, by, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	kP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8822(m, kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f7 {
		goto aU
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f8
	if f8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	if h == 0 {
		W = G
		X = H
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kQ = m.G31
	if f9 == kQ {
		goto cB
	}
	kR = m.G30
	if f9 != kR {
		goto cC
	}
	ga = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ga != 2 {
		aS = ga
		goto aV
	}
	gb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gc {
		gd = gb
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gc + 1
	kS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gd = kS
cD:
	cP = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ge {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = ge + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	cS = cO
aW:
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	i = cS
N:
	gz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gz {
		goto aY
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gA
	if gA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gB {
		goto aZ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gC
	if gC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	k7 = m.G12
	if i == k7 {
		goto a0
	}
	k8 = m.G11
	if i == k8 {
		goto a0
	}
	k9 = m.G5
	if i != k9 {
		goto cF
	}
a0:
	la = m.G12
	gH = base.B2i32(i == la)
	goto aQ
cA:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cL
	aR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < f3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = f3 + 1
cG:
	f4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f4 + 1
cH:
	cM = 2
	cN = b + 144
	f5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f5 {
		bx = cM
		T = aR
		by = cN
		goto M
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f6
	if f6 != 0 {
		bx = cM
		T = aR
		by = cN
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bx = cM
	T = aR
	by = cN
	goto M
cC:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o == 0 {
		W = G
		X = H
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto a1
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cT
	k0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(k0)+112))
	U = m.T0[cU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if U == cT {
		gq = cT
		goto cI
	}
	gp = m.T0[cU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gp
	if gp != 0 {
		goto cJ
	}
	gq = 1
cI:
	gr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gr {
		goto a2
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gs
	if gs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a2:
	gt = 0
	k1 = Fn8845(m)
	a = m.M
	if k1 != 0 {
		gw = gt
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gq
	gu = m.G1
	if U != 0 {
		goto cK
	}
	gv = 24961
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gu + gv
	k2 = m.G24
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, gu+48057, b+32)
	a = m.M
	c2 = U
	c3 = H
	c4 = gt
	goto aO
cM:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gi {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gi + 1
cN:
	cR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cR
	gj = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gj {
		cS = bz
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gj + 1
	cS = bz
	goto aW
aV:
	if aS < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kT = m.G1
	kU = m.G24
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, kT+94881, b)
	a = m.M
	W = G
	X = H
	goto c
cB:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gf == 2 {
		goto cM
	}
	aS = gf
	goto aV
cO:
	cQ = 0
	if aS < cQ {
		W = cQ
		X = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	gg = m.G1
	if aS == 1 {
		goto cP
	}
	gh = 24961
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gg + gh
	kX = m.G24
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_Format(m, kY, gg+48057, b+16)
	a = m.M
	W = cQ
	X = H
	goto c
cP:
	gh = 95378
	goto cQ
cR:
	gx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gx {
		i = U
		goto N
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gy
	if gy != 0 {
		i = U
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = U
	goto N
a3:
	c2 = U
	c3 = H
	c4 = gw
	goto aO
cJ:
	k5 = m.T0[cU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	k6 = Fn8846(m, k5, 2)
	a = m.M
	if 0 <= k6 {
		goto cR
	}
	gw = o
	goto a3
cK:
	gv = 95378
	goto cL
cF:
	gD = 0
	gE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if gD <= gE {
		gH = gE
		goto aQ
	}
	g2 = 0
	g3 = 1987
	g4 = gD
	goto aP
cy:
	le = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[61])))
	gJ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gJ {
		V = cV
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = gJ + 1
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[61])))
	V = lg
	goto L
cz:
	gN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gN {
		goto a4
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gO
	if gO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	ll = m.G12
	if q == ll {
		goto a5
	}
	lm = m.G11
	if q == lm {
		goto a5
	}
	ln = m.G5
	if q != ln {
		goto cS
	}
a5:
	lo = m.G12
	gR = base.B2i32(q == lo)
cT:
	if gR == 0 {
		goto cU
	}
	gS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gS {
		aU = q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gS + 1
	aU = q
O:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aU
	gU = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[55])))
	aV = Fn8842(m, lt, bs, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aV
	cX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gV = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gV {
		goto a6
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gW
	if gW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
a6:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cY
	if aV == cY {
		g1 = cY
		goto a7
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gX {
		goto a8
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gY
	if gY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a8:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[55])))
	aW = Fn8842(m, lv, bs, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	lw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8822(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cZ
	if aW != 0 {
		goto cV
	}
	c0 = cZ
	c1 = 1989
	goto K
a7:
	goto cx
cS:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gQ < gP {
		g1 = gP
		goto a7
	}
	gR = gQ
	goto cT
cU:
	lp = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[61])))
	gT = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gT {
		aU = cW
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gT + 1
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[61])))
	aU = lr
	goto O
cV:
	gZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gZ {
		goto a9
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = g0
	if g0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+184))
	R = i
	bt = bw
	bu = bv
	S = q
	aO = ly
	fX = lx
	goto cu
cl:
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		goto ba
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g6
	if g6 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ba:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g7
	g8 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[55])))
	bD = Fn8842(m, lC, b+148, -2147483647)
	a = m.M
	if bD == 0 {
		ac = g7
		ad = 1978
		goto e
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g9 {
		goto bb
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ha
	if ha != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bb:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hb
	hc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[55])))
	bE = Fn8842(m, lE, b+148, -2147483647)
	a = m.M
	if bE == 0 {
		ac = hb
		ad = 1979
		goto e
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hd {
		goto bc
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = he
	if he != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bc:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8822(m, lF)
	a = m.M
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c8
	lG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8822(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c8
	lH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8822(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c8
	lI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn8840(m, bm, lI, lJ, lK)
	a = m.M
	c9 = D
	da = A
	db = B
	dc = C
	goto aH
ci:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	ae = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hi {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hi + 1
cW:
	hj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hj {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hj + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	de = 2
	df = b + 144
	hk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hk {
		bM = de
		bN = df
		Y = ae
		goto G
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hl
	if hl != 0 {
		bM = de
		bN = df
		Y = ae
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bM = de
	bN = df
	Y = ae
	goto G
cj:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lR = m.G31
	if hq == lR {
		goto cY
	}
	lS = m.G30
	if hq != lS {
		goto cZ
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hr != 2 {
		aX = hr
		goto bd
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ht {
		hu = hs
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ht + 1
	lT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hu = lT
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bQ
	dg = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hv {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hv + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dg
	aZ = bQ
be:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hB {
		e = aZ
		goto h
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hC
	if hC == 0 {
		hJ = d
		hK = aZ
		goto bf
	}
	e = aZ
h:
	hL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hL {
		goto bg
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hM
	if hM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hN {
		goto bh
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hO
	if hO != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	l6 = m.G12
	if e == l6 {
		goto bi
	}
	l7 = m.G11
	if e == l7 {
		goto bi
	}
	l8 = m.G5
	if e != l8 {
		goto c2
	}
bi:
	l9 = m.G12
	hR = base.B2i32(e == l9)
c3:
	if hR == 0 {
		goto c4
	}
	hS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hS {
		L = e
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hS + 1
	L = e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = L
	md = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = md
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	dl = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = me
	bR = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[55])))
	dm = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[59])))
	if dm != mf {
		goto c5
	}
	hU = 24
c6:
	hV = *(*int32)(unsafe.Add(a, uint32(bR+hU)))
	if hV == 0 {
		goto bj
	}
	mi = m.T0[hV].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, u, -2147483646, 0)
	a = m.M
	a0 = mi
c7:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bS == 0 {
		goto Q
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hW {
		goto Q
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hX
	if hX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hY {
		goto bk
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hZ
	if hZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bk:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dn
	if a0 == dn {
		iq = dn
		goto ay
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h0 {
		goto bl
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h1
	if h1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	mk = m.G12
	if j == mk {
		goto bm
	}
	ml = m.G11
	if j == ml {
		goto bm
	}
	mm = m.G5
	if j != mm {
		goto c8
	}
bm:
	mn = m.G12
	h4 = base.B2i32(j == mn)
c9:
	if h4 == 0 {
		goto da
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h5 {
		a1 = j
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h5 + 1
	a1 = j
R:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	dp = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mr
	bT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[55])))
	dq = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[59])))
	if dq != ms {
		goto db
	}
	h7 = 24
dc:
	h8 = *(*int32)(unsafe.Add(a, uint32(bT+h7)))
	if h8 == 0 {
		goto bn
	}
	mv = m.T0[h8].(func(*base.Module, int32, int32, int32, int32) int32)(m, bT, u, -2147483646, 0)
	a = m.M
	a2 = mv
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	h9 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < h9 {
		goto bo
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = ia
	if ia != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bo:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ds
	if a2 == ds {
		ip = ds
		goto az
	}
	ib = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ib {
		goto bp
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ic
	if ic != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[55])))
	bU = Fn8842(m, my, u, -2147483648)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bV == id {
		goto S
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ie {
		goto S
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ig
	if ig != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
S:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ih
	if bU != 0 {
		goto de
	}
	bW = ih
	bX = 1972
	bY = E
	bZ = F
	b0 = j
	b1 = e
	goto C
bf:
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
	e = hK
	goto h
cZ:
	p = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if p == 0 {
		r = d
		s = K
		t = bP
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hD {
		goto bq
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hE
	if hE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bq:
	l3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	af = m.T0[dj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = af
	if af != 0 {
		goto df
	}
	ir = 0
	goto aw
dg:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	hz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hz {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hz + 1
dh:
	di = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	hA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hA {
		aZ = aY
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hA + 1
	aZ = aY
	goto be
bd:
	if aX < 3 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lU = m.G1
	lV = m.G24
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, lU+94881, b+48)
	a = m.M
	r = d
	s = K
	t = bP
	goto a
cY:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hw == 2 {
		goto dg
	}
	aX = hw
	goto bd
di:
	dh = 0
	if aX < dh {
		r = d
		s = K
		t = dh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	hx = m.G1
	if aX == 1 {
		goto dj
	}
	hy = 24961
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx + hy
	lY = m.G24
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = m.Env.PyErr_Format(m, lZ, hx+48057, b+64)
	a = m.M
	r = d
	s = K
	t = dh
	goto a
dj:
	hy = 95378
	goto dk
df:
	hF = m.T0[dj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hF
	if hF == 0 {
		ir = 1
		goto aw
	}
	hG = 0
	l4 = m.T0[dj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	l5 = Fn8846(m, l4, 2)
	a = m.M
	if !(hG <= l5) {
		r = hG
		s = K
		t = p
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hH {
		e = af
		goto h
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hI
	if hI != 0 {
		e = af
		goto h
	}
	hJ = p
	hK = af
	goto bf
c2:
	hP = 0
	hQ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hQ < hP {
		iq = hP
		goto ay
	}
	hR = hQ
	goto c3
c4:
	ma = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[61])))
	hT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hT {
		L = dk
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hT + 1
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[61])))
	L = mc
	goto P
bj:
	mj = m.Env.PyObject_VectorcallDict(m, bR, u, int32(-2147483646), int32(0))
	a = m.M
	a0 = mj
	goto c7
c5:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+85)))
	if mg&8 == 0 {
		goto bj
	}
	mh = *(*int32)(unsafe.Add(a, uint32(dm)+28))
	hU = mh
	goto c6
c8:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if h3 < h2 {
		ip = h2
		goto az
	}
	h4 = h3
	goto c9
da:
	mo = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[61])))
	h6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h6 {
		a1 = do
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = h6 + 1
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[61])))
	a1 = mq
	goto R
bn:
	mw = m.Env.PyObject_VectorcallDict(m, bT, u, int32(-2147483646), int32(0))
	a = m.M
	a2 = mw
	goto dd
db:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+85)))
	if mt&8 == 0 {
		goto bn
	}
	mu = *(*int32)(unsafe.Add(a, uint32(dq)+28))
	h7 = mu
	goto dc
de:
	ii = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ii {
		goto br
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ij
	if ij != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
br:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mA = m.Env.PyDict_Size(m, ik)
	a = m.M
	if mz == mA {
		aE = ik
		A = E
		B = F
		C = j
		D = e
		goto b9
	}
	goto ch
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ir
	iu = m.G1
	if af != 0 {
		goto dl
	}
	iv = 24961
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iu + iv
	mF = m.G24
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, iu+48057, b+80)
	a = m.M
	r = dt
	s = K
	t = 0
	goto a
dl:
	iv = 95378
	goto dm
}
func Fn9558(m *base.Module, l0 int32) int32 {
	a := m.M
	var i1, d, i2, dg, i3, i4, i5, dh, di, bK, cc, dj, dk, dl, dm, dn int32
	var do, cd, i6, i7, i8, i9, ce, dp, cf, dq, ja, dr, cg, jb, ds, jc int32
	var dt, du, dv, dw, dx, dy, dz, ch, s, aY, dA, dB, ci, jd, je, aA int32
	var bL, ah, jf, jg, dC, dD, jh, dE, dF, cj, aZ, ji, jj, ck, bM, cl int32
	var cm, bN, bO, cn, co, bP, cp, jk, jl, dG, dH, bQ, jm, bR, dI, dJ int32
	var jn, dK, dL, cq, bS, dM, jo, dN, dO, cr, cs, dP, dQ, dR, dS, dT int32
	var ct, cu, jp, jq, jr, dU, Q, js, dV, jt, dW, ai, ju, dX, jv, dY int32
	var jw, dZ, jx, d0, jy, d1, jz, d2, jA, jB, d3, a0, d4, d5, d6, d7 int32
	var jC, jD, d8, jE, jF, cv, jG, d9, jH, jI, jJ, cw, jK, jL, jM, jN int32
	var cx, jO, jP, ea, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, cy int32
	var j1, a1, j2, z, cz, eb, ec, aB, ed, aC, ee, j3, j4, j5, ef, eg int32
	var aD, eh, j6, j7, j8, ei, ej, aE, ek, j9, ka, kb, el, em, en, eo int32
	var ep, kc, kd, aj, eq, ke, er, aF, es, kf, kg, kh, et, eu, ev, ew int32
	var cA, ki, kj, kk, R, ex, ey, bT, ez, aG, eA, kl, km, kn, eB, eC int32
	var aH, eD, ko, kp, kq, eE, eF, eG, eH, bU, kr, ks, kt, j, bV, eI int32
	var eJ, eK, Z, eL, aI, eM, ku, kv, kw, eN, eO, aJ, eP, kx, ky, kz int32
	var eQ, eR, aK, eS, kA, kB, kC, eT, eU, aL, eV, kD, kE, kF, eW, eX int32
	var eY, eZ, e0, kG, kH, ak, e1, kI, e2, aM, e3, kJ, kK, kL, e4, e5 int32
	var e6, e7, e8, kM, kN, al, e9, kO, fa, aN, fb, kP, kQ, kR, fc, fd int32
	var fe, ff, fg, kS, kT, am, fh, kU, fi, aO, fj, kV, kW, kX, fk, fl int32
	var fm, fn, kY, kZ, aP, k0, k1, a2, aQ, fo, fp, fq, fr, fs, ft, k2 int32
	var k3, k4, fu, fv, cB, k5, k6, k7, k8, l, fw, aR, fx, k9, la, lb int32
	var fy, fz, lc, ld, le, cC, fA, lf, lg, lh, a3, li, lj, lk, ll, A int32
	var lm, bW, ln, lo, fB, lp, lq, fC, lr, ls, a4, fD, fE, lt, lu, lv int32
	var fF, fG, n, fH, bX, fI, lw, lx, ly, fJ, fK, lz, lA, lB, cD, fL int32
	var lC, lD, lE, a5, lF, lG, lH, lI, B, lJ, bY, lK, lL, fM, cE, lM int32
	var lN, fN, lO, lP, a6, fO, fP, lQ, lR, lS, fQ, fR, h, fS, aS, fT int32
	var lT, lU, lV, fU, fV, lW, lX, lY, fW, fX, lZ, l1, l2, fY, fZ, l3 int32
	var l4, l5, cF, f0, l6, l7, l8, a7, l9, ma, mb, mc, aa, md, a8, f1 int32
	var f2, me, mf, mg, f3, f4, o, f5, a9, f6, mh, mi, mj, f7, f8, mk int32
	var ml, mm, f9, ga, mn, mo, mp, cG, gb, mq, mr, ms, ba, mt, mu, mv int32
	var mw, S, mx, my, cH, gc, bb, gd, ge, mz, mA, mB, gf, gg, f, gh int32
	var an, gi, mC, mD, mE, gj, gk, mF, mG, mH, gl, gm, mI, mJ, mK, gn int32
	var gp, mL, mM, mN, gq, gr, mO, mP, mQ, cI, gs, mR, mS, mT, bc, mU int32
	var mV, mW, mX, T, mY, mZ, cJ, gt, bd, cK, gu, m0, m1, m2, gv, gw int32
	var m3, m4, ab, m5, gx, m6, gy, m7, m8, ao, gz, gA, cL, gB, i, gC int32
	var gD, gE, g, bZ, gF, gG, k, cM, b0, cN, gH, m9, na, e, cO, gI int32
	var nb, nc, gJ, gK, nd, ne, gL, gM, gN, nf, ng, gO, gP, nh, ni, gQ int32
	var gR, gS, nj, nk, gT, gU, nl, nm, gV, gW, gX, nn, no, gY, gZ, np int32
	var nq, g0, g1, g2, nr, ns, g3, g4, nt, nu, g5, g6, g7, nv, nw, g8 int32
	var cP, t, g9, ha, nx, ny, nz, hb, hc, nA, nB, nC, hd, he, nD, nE int32
	var nF, cQ, hf, nG, nH, nI, be, nJ, nK, nL, nM, p, nN, cR, nO, nP int32
	var hg, nQ, nR, ac, nS, hh, nT, hi, nU, nV, cS, hj, hk, nW, nX, bf int32
	var nY, nZ, n0, hl, n1, n2, hm, hn, ho, hp, u, hq, hr, n3, n4, n5 int32
	var hs, ht, n6, n7, n8, hu, hv, n9, oa, ob, cT, hw, oc, od, oe, bg int32
	var of, og, oh, oi, q, oj, b1, ok, ol, hx, om, on, ad, oo, hy, op int32
	var hz, oq, or, cU, hA, hB, os, ot, bh, ou, ov, ow, hC, ox, oy, hD int32
	var hE, hF, hG, ae, hH, hI, oz, oA, oB, bi, oC, oD, oE, oF, ap, oG int32
	var bj, hJ, oH, oI, aq, hK, hL, oJ, oK, oL, hM, oM, oN, hN, hO, hP int32
	var hQ, oO, oP, ar, oQ, hR, hS, oR, oS, oT, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, O, h1, cV, h2, oU, oV, oW, cW, h3, oX, oY, oZ, bk, o0 int32
	var o1, o2, o3, af, o4, bl, h4, h5, o5, o6, o7, h6, h7, P, h8, cX int32
	var h9, o8, o9, pa, cY, ia, pb, pc, pd, bm, pe, pf, pg, ph, ag, pi int32
	var bn, ib, ic, pj, pk, pl, id, ie, aT, ig, ih, pm, pn, po, ii, ij int32
	var bo, bp, bq, ik, br, cZ, c0, c1, il, bs, U, V, im, in, io, ip int32
	var bt, bu, bv, iq, K, L, N, W, X, Y, bw, bx, by, ir, is, it int32
	var iu, iv, b2, b3, b4, b5, c2, as, at, au, av, aU, aV, aW, aX, iw int32
	var ix, iy, iz, iA, c3, C, D, v, w, x, iB, iC, iD, iE, c4, c5 int32
	var c6, c7, c8, c9, da, db, E, r, F, y, G, H, I, J, iF, iG int32
	var iH, iI, bz, bA, bB, bC, bD, bE, iJ, iK, bF, bG, bH, bI, bJ, b6 int32
	var b7, b8, b9, ca, iL, iM, aw, ax, ay, az, iN, iO, iP, iQ, iR, iS int32
	var iT, pp, pq, pr, dc, dd, iU, iV, b, c, ps, iW, pt, pu, de, iX int32
	var cb, pv, iY, iZ, pw, px, py, pz, pA, pB, i0, df int32
	var pC, pD int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ja, lm, lJ, md, mx, mY, nN, oj, oG, oQ, o4, pi
	i1 = m.G0
	d = i1 - 256
	m.G0 = d
	i2 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[72])))
	if dg == 0 {
		goto aN
	}
	if dg != l0 {
		goto aO
	}
	df = 0
I:
	m.G0 = d + 256
	return df
aN:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dh {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dh + 1
aP:
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[72]))) = l0
	bK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[73]))) = bK
	cc = 0
	if bK != 0 {
		goto aQ
	}
	b = cc
	c = 1
a:
	ps = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[72])))
	if iW == 0 {
		goto aR
	}
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[73])))
	if b^1|base.B2i32(pu == 0) != 0 {
		cb = iW
		goto aS
	}
	de = m.G1
	Fn9582(m, de+42919, c, de+3834)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[72])))
	if iX == 0 {
		goto h
	}
	cb = iX
aS:
	pv = m.G1
	*(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[72]))) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iY {
		goto h
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iZ
	if iZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
h:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[72])))
	if pB != 0 {
		goto aT
	}
	i0 = -1
aU:
	df = i0
	goto I
aO:
	i3 = m.G1
	i4 = m.G6
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+91997)
	a = m.M
	df = -1
	goto I
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dj {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dj + 1
aV:
	dk = m.G1
	dl = m.Env.PyImport_AddModuleRef(m, dk+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[74]))) = dl
	if dl == 0 {
		b = cc
		c = 1
		goto a
	}
	dm = m.G1
	dn = m.Env.PyImport_AddModuleRef(m, dm+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[75]))) = dn
	if dn == 0 {
		b = cc
		c = 1
		goto a
	}
	do = 0
	cd = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[72])))
	i7 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[74])))
	i8 = m.Env.PyObject_SetAttrString(m, i6, cd+76223, i7)
	a = m.M
	if !(do <= i8) {
		b = do
		c = 1
		goto a
	}
	i9 = m.G7
	ce = *(*int32)(unsafe.Add(a, uint32(i9)))
	if ce&-65536 == 51314688 {
		goto aW
	}
	dp = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ce) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ce)>>(uint(dp)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cf + 42924
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cf + 49329
	dq = d + 48
	ja = m.Env.PyOS_snprintf(m, dq, int32(200), cf+66380, d+dp)
	a = m.M
	dr = 1
	cg = 0
	jb = m.Env.PyErr_WarnEx(m, cg, dq, dr)
	a = m.M
	if jb < cg {
		b = cg
		c = dr
		goto a
	}
aW:
	ds = 0
	jc = m.G1
	dt = m.Env.PyTuple_New(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[76]))) = dt
	if dt == 0 {
		b = ds
		c = 1
		goto a
	}
	du = 0
	dv = m.G1
	dw = m.Env.PyBytes_FromStringAndSize(m, dv+95378, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[77]))) = dw
	if dw == 0 {
		b = du
		c = 1
		goto a
	}
	dx = 0
	dy = m.G1
	dz = m.Env.PyUnicode_FromStringAndSize(m, dy+95378, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[78]))) = dz
	if dz == 0 {
		b = dx
		c = 1
		goto a
	}
	ch = 0
	s = m.Env.PyBytes_FromStringAndSize(m, ch, int32(2678))
	a = m.M
	if s == ch {
		b = ch
		c = 1
		goto a
	}
	aY = s + 16
	dA = 0
	dB = dA
	ci = dA
aX:
	jd = m.G1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd+532944+ci))))
	aA = dB
	bL = je | 65280
	ah = ci + 1
aY:
	if bL&1 == 0 {
		goto aZ
	}
	jf = m.G1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf+532944+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aY+aA))) = uint8(jg)
	dC = 1
	bN = aA + dC
	bO = ah + dC
a0:
	if 2678 <= uint32(bN) {
		goto a1
	}
	if bL&512 == 0 {
		dB = bN
		ci = bO
		goto aX
	}
	aA = bN
	bL = int32(uint32(bL) >> 1)
	ah = bO
	goto aY
a1:
	if bO != 1845 {
		goto a2
	}
	cn = 0
	co = cn
	bP = cn
	cp = cn
a3:
	jk = m.G1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk+532288+bP))))
	dG = jl & 127
	dH = 0
	bQ = m.Env.PyUnicode_DecodeUTF8(m, aY+co, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bQ
	if bQ == dH {
		bR = bQ
		goto J
	}
	if uint32(cp) < 31 {
		bR = bQ
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bR = jm
J:
	if bR != 0 {
		goto a4
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	b = 0
	c = 1
	goto a
aZ:
	dD = ah + 2
	jh = m.G1
	dE = jh + 532944 + ah
	dF = int32(*(*int8)(unsafe.Add(a, uint32(dE))))
	cj = dF & 255
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(dE+1))))
	if dF <= -1 {
		goto a5
	}
	ck = dD
	bM = aZ
	cl = cj
L:
	cm = bM + 3
	if cm == 0 {
		goto a6
	}
	base.MemoryCopy(m, aY+aA, aY+(aA-(cl+bM))+-3, cm)
a6:
	bN = cm + aA
	bO = ck
	goto a0
a5:
	if !(base.I32_extend8_s(aZ) < 0) {
		ck = dD
		bM = aZ & 31
		cl = aZ<<2&384 + cj
		goto L
	}
	ji = m.G1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+532944+ah+2))))
	ck = ah + 3
	bM = jj
	cl = aZ<<7&16256 + cj
	goto L
a2:
	pp = m.G1
	pq = m.G6
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	m.Env.PyErr_SetString(m, pr, pp+64509)
	a = m.M
	dc = 1
	dd = 0
	iU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iU {
		b = dd
		c = dc
		goto a
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iV
	if iV != 0 {
		b = dd
		c = dc
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = dd
	c = dc
	goto a
a7:
	cq = dK
	bS = -40
a8:
	dM = m.G1
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(dM+532896+bS+40))))
	dN = jo & 511
	dO = m.Env.PyBytes_FromStringAndSize(m, aY+cq, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM+919188+bS+840))) = dO
	if dO != 0 {
		goto a9
	}
	cr = 1
	cs = 0
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		b = cs
		c = cr
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		b = cs
		c = cr
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = cs
	c = cr
	goto a
a4:
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(jn+919188+bP+196))) = bR
	dK = co + dG
	dL = cp + 1
	if dL != 151 {
		co = dK
		bP = bP + 4
		cp = dL
		goto a3
	}
	goto a7
ba:
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ct = 196
bb:
	cu = 1
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp+919188+ct)))
	jr = m.Env.PyObject_Hash(m, jq)
	a = m.M
	if jr == -1 {
		goto bc
	}
	dU = ct + 4
	if dU == 840 {
		goto bd
	}
	ct = dU
	goto bb
a9:
	dR = bS + 4
	if dR != 0 {
		cq = cq + dN
		bS = dR
		goto a8
	}
	goto ba
bd:
	Q = 0
	js = m.G1
	dV = m.Env.PyLong_FromLong(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[79]))) = dV
	if dV == Q {
		b = Q
		c = cu
		goto a
	}
	jt = m.G1
	dW = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[80]))) = dW
	if dW == 0 {
		b = Q
		c = cu
		goto a
	}
	ai = 1
	ju = m.G1
	dX = m.Env.PyLong_FromLong(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[81]))) = dX
	if dX == 0 {
		b = Q
		c = ai
		goto a
	}
	jv = m.G1
	dY = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[82]))) = dY
	if dY == 0 {
		b = Q
		c = ai
		goto a
	}
	jw = m.G1
	dZ = m.Env.PyLong_FromLong(m, int32(180))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[83]))) = dZ
	if dZ == 0 {
		b = Q
		c = ai
		goto a
	}
	jx = m.G1
	d0 = m.Env.PyLong_FromLong(m, int32(4096))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[84]))) = d0
	if d0 == 0 {
		b = Q
		c = ai
		goto a
	}
	jy = m.G1
	d1 = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[85]))) = d1
	if d1 == 0 {
		b = Q
		c = ai
		goto a
	}
	jz = m.G1
	d2 = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[86]))) = d2
	if d2 == 0 {
		b = Q
		c = ai
		goto a
	}
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA != 0 {
		goto b
	}
	jB = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = jB
	d3 = 1
	a0 = m.Env.PyTuple_Pack(m, d3, d)
	a = m.M
	if a0 == 0 {
		goto be
	}
	d4 = m.G1
	d5 = Fn9559(m, 0, d4+778496, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[87]))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d6 {
		d8 = d5
		goto bf
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d7
	if d7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bg:
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[87])))
	d8 = jD
bf:
	if d8 != 0 {
		goto N
	}
be:
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE == 0 {
		goto N
	}
	b = d3
	c = 1
	goto a
bc:
	b = 0
	c = cu
	goto a
b:
	iT = 1
	b = iT
	c = iT
	goto a
N:
	jF = m.Env.PyErr_Occurred(m)
	a = m.M
	if jF != 0 {
		goto b
	}
	cv = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[87])))
	d9 = Fn9559(m, jG, cv+778584, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[88]))) = d9
	if d9 != 0 {
		goto bh
	}
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH != 0 {
		goto b
	}
bh:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[89])))
	if jJ == 0 {
		goto bi
	}
	cw = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[72])))
	jL = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[90])))
	jM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[91])))
	jN = m.Env.PyObject_SetAttr(m, jK, jL, jM)
	a = m.M
	if jN < 0 {
		goto b
	}
bi:
	cx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cx == 0 {
		goto b
	}
	jO = m.G1
	jP = m.Env.PyDict_GetItemString(m, cx, jO+42924)
	a = m.M
	if jP != 0 {
		goto bj
	}
	ea = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[72])))
	jR = m.Env.PyDict_SetItemString(m, cx, ea+42924, jQ)
	a = m.M
	if jR < 0 {
		goto b
	}
bj:
	jS = Fn9560(m)
	a = m.M
	if jS < 0 {
		goto b
	}
	jT = Fn9561(m)
	a = m.M
	if jT < 0 {
		goto b
	}
	jU = Fn9562(m)
	a = m.M
	if jU < 0 {
		goto b
	}
	jV = Fn9563(m)
	a = m.M
	if jV < 0 {
		goto b
	}
	jW = Fn9564(m)
	a = m.M
	if jW < 0 {
		goto b
	}
	jX = Fn9565(m)
	a = m.M
	if jX < 0 {
		goto b
	}
	jY = Fn9566(m)
	a = m.M
	if jY < 0 {
		goto b
	}
	jZ = Fn9567(m)
	a = m.M
	if jZ < 0 {
		goto b
	}
	j0 = Fn9568(m)
	a = m.M
	if j0 < 0 {
		goto b
	}
	cy = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j1
	pC = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = pC
	a1 = 1
	j2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[94])))
	z = Fn9569(m, j2, d+48, 3)
	a = m.M
	if z == 0 {
		b = a1
		c = 4
		goto a
	}
	cz = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[95])))
	ec = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[93])))
	aB = 4
	ed = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[92])))
	aC = Fn9570(m, z, ed)
	a = m.M
	if aC == 0 {
		C = aB
		D = z
		goto d
	}
	ee = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[73])))
	j5 = m.Env.PyDict_SetItem(m, j4, ed, aC)
	a = m.M
	if j5 < ee {
		aU = aB
		aV = aC
		aW = z
		aX = ee
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto O
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
O:
	aD = Fn9570(m, z, ec)
	a = m.M
	if aD == 0 {
		C = aB
		D = z
		goto d
	}
	eh = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[73])))
	j8 = m.Env.PyDict_SetItem(m, j7, ec, aD)
	a = m.M
	if j8 < eh {
		aU = aB
		aV = aD
		aW = z
		aX = eh
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ei {
		goto P
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ej
	if ej != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	aE = Fn9570(m, z, eb)
	a = m.M
	if aE == 0 {
		C = aB
		D = z
		goto d
	}
	ek = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[73])))
	kb = m.Env.PyDict_SetItem(m, ka, eb, aE)
	a = m.M
	if kb < ek {
		as = aB
		at = aE
		au = z
		av = ek
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		goto Q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = em
	if em != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Q:
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto R
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	if eo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	ep = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[97])))
	aj = Fn9569(m, kd, d+48, 1)
	a = m.M
	if aj != 0 {
		goto bk
	}
	b = 1
	c = 5
	goto a
p:
	if ax == 0 {
		goto t
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iN {
		goto t
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iO
	if iO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	iP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iP {
		goto u
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iQ
	if iQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if ay == 0 {
		b = a1
		c = aw
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iR {
		b = a1
		c = aw
		goto a
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iS
	if iS != 0 {
		b = a1
		c = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b = a1
	c = aw
	goto a
S:
	iL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iL {
		aw = b6
		ax = b8
		ay = b9
		az = ca
		goto p
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iM
	if iM != 0 {
		aw = b6
		ax = b8
		ay = b9
		az = ca
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	aw = b6
	ax = b8
	ay = b9
	az = ca
	goto p
q:
	if bG == 0 {
		aw = bF
		ax = bH
		ay = bI
		az = bJ
		goto p
	}
	b6 = bF
	b7 = bG
	b8 = bH
	b9 = bI
	ca = bJ
	goto S
v:
	iJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iJ {
		bF = bz
		bG = bA
		bH = bB
		bI = bC
		bJ = bD
		goto q
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iK
	if iK != 0 {
		bF = bz
		bG = bA
		bH = bB
		bI = bC
		bJ = bD
		goto q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bF = bz
	bG = bA
	bH = bB
	bI = bC
	bJ = bD
	goto q
e:
	iF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iF {
		goto T
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iG
	if iG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	if r == 0 {
		goto w
	}
	iH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iH {
		goto w
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iI
	if iI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if J == 0 {
		bF = E
		bG = F
		bH = G
		bI = H
		bJ = I
		goto q
	}
	bz = E
	bA = F
	bB = G
	bC = H
	bD = I
	bE = J
	goto v
x:
	E = c5
	r = 0
	F = c6
	y = c7
	G = c8
	H = c9
	I = da
	J = db
	goto e
U:
	c4 = 0
	c5 = iB
	c6 = c4
	c7 = iC
	c8 = c4
	c9 = iD
	da = iE
	db = c4
	goto x
c:
	iB = v
	iC = w
	iD = x
	iE = 0
	goto U
d:
	v = C
	w = D
	x = 0
	goto c
V:
	c3 = 0
	E = iw
	r = ix
	F = c3
	y = iy
	G = c3
	H = iz
	I = iA
	J = c3
	goto e
k:
	iw = aU
	ix = aV
	iy = aW
	iz = aX
	iA = 0
	goto V
j:
	iw = as
	ix = at
	iy = au
	iz = 0
	iA = av
	goto V
bk:
	eq = 5
	ke = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[96])))
	aF = Fn9570(m, aj, er)
	a = m.M
	if aF == 0 {
		C = eq
		D = aj
		goto d
	}
	es = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[73])))
	kh = m.Env.PyDict_SetItem(m, kg, er, aF)
	a = m.M
	if kh < es {
		as = eq
		at = aF
		au = aj
		av = es
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < et {
		goto W
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eu
	if eu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	ev = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
X:
	cA = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[100])))
	R = Fn9569(m, kk, d+48, 2)
	a = m.M
	if R == 0 {
		b = 1
		c = 6
		goto a
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[99])))
	bT = 6
	ez = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[98])))
	aG = Fn9570(m, R, ez)
	a = m.M
	if aG == 0 {
		C = bT
		D = R
		goto d
	}
	eA = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[73])))
	kn = m.Env.PyDict_SetItem(m, km, ez, aG)
	a = m.M
	if kn < eA {
		aU = bT
		aV = aG
		aW = R
		aX = eA
		goto k
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto Y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Y:
	aH = Fn9570(m, R, ey)
	a = m.M
	if aH == 0 {
		C = bT
		D = R
		goto d
	}
	eD = 0
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[73])))
	kq = m.Env.PyDict_SetItem(m, kp, ey, aH)
	a = m.M
	if kq < eD {
		as = bT
		at = aH
		au = R
		av = eD
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eE {
		goto Z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eF
	if eF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	eG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	bU = m.G1
	pD = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = pD
	kr = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[104])))
	j = Fn9569(m, kt, d+48, 4)
	a = m.M
	if j == 0 {
		b = 1
		c = 8
		goto a
	}
	bV = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[103])))
	eJ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[102])))
	eK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[105])))
	Z = 8
	eL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[101])))
	aI = Fn9570(m, j, eL)
	a = m.M
	if aI == 0 {
		C = Z
		D = j
		goto d
	}
	eM = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[73])))
	kw = m.Env.PyDict_SetItem(m, kv, eL, aI)
	a = m.M
	if kw < eM {
		aU = Z
		aV = aI
		aW = j
		aX = eM
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eN {
		goto ab
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eO
	if eO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ab:
	aJ = Fn9570(m, j, eK)
	a = m.M
	if aJ == 0 {
		C = Z
		D = j
		goto d
	}
	eP = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[73])))
	kz = m.Env.PyDict_SetItem(m, ky, eK, aJ)
	a = m.M
	if kz < eP {
		aU = Z
		aV = aJ
		aW = j
		aX = eP
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eQ {
		goto ac
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eR
	if eR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ac:
	aK = Fn9570(m, j, eJ)
	a = m.M
	if aK == 0 {
		C = Z
		D = j
		goto d
	}
	eS = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[73])))
	kC = m.Env.PyDict_SetItem(m, kB, eJ, aK)
	a = m.M
	if kC < eS {
		aU = Z
		aV = aK
		aW = j
		aX = eS
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ad:
	aL = Fn9570(m, j, eI)
	a = m.M
	if aL == 0 {
		C = Z
		D = j
		goto d
	}
	eV = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[73])))
	kF = m.Env.PyDict_SetItem(m, kE, eI, aL)
	a = m.M
	if kF < eV {
		as = Z
		at = aL
		au = j
		av = eV
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eW {
		goto ae
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eX
	if eX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ae:
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto af
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	e0 = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[107])))
	ak = Fn9569(m, kH, d+48, 1)
	a = m.M
	if ak == 0 {
		b = 1
		c = 14
		goto a
	}
	e1 = 14
	kI = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[106])))
	aM = Fn9570(m, ak, e2)
	a = m.M
	if aM == 0 {
		C = e1
		D = ak
		goto d
	}
	e3 = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[73])))
	kL = m.Env.PyDict_SetItem(m, kK, e2, aM)
	a = m.M
	if kL < e3 {
		as = e1
		at = aM
		au = ak
		av = e3
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e4 {
		goto ag
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e5
	if e5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	e6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e6 {
		goto ah
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e7
	if e7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	e8 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[109])))
	al = Fn9569(m, kN, d+48, 1)
	a = m.M
	if al == 0 {
		b = 1
		c = 15
		goto a
	}
	e9 = 15
	kO = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[108])))
	aN = Fn9570(m, al, fa)
	a = m.M
	if aN == 0 {
		C = e9
		D = al
		goto d
	}
	fb = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[73])))
	kR = m.Env.PyDict_SetItem(m, kQ, fa, aN)
	a = m.M
	if kR < fb {
		as = e9
		at = aN
		au = al
		av = fb
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fc {
		goto ai
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fd
	if fd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ai:
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto aj
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ff
	if ff != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	fg = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[111])))
	am = Fn9569(m, kT, d+48, 1)
	a = m.M
	if am == 0 {
		b = 1
		c = 16
		goto a
	}
	fh = 16
	kU = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[110])))
	aO = Fn9570(m, am, fi)
	a = m.M
	if aO == 0 {
		C = fh
		D = am
		goto d
	}
	fj = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[73])))
	kX = m.Env.PyDict_SetItem(m, kW, fi, aO)
	a = m.M
	if kX < fj {
		as = fh
		at = aO
		au = am
		av = fj
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fk {
		goto ak
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fl
	if fl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fm {
		goto al
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fn
	if fn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[96])))
	aP = Fn9571(m, kZ)
	a = m.M
	if aP == 0 {
		goto am
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[90])))
	a2 = Fn9571(m, k1)
	a = m.M
	if a2 != 0 {
		goto bl
	}
	bw = 18
	bx = 0
	by = aP
r:
	ir = bw
	is = bx
	it = 0
	iu = by
bm:
	iv = 0
	bz = ir
	bA = iv
	bB = iv
	bC = is
	bD = it
	bE = iu
	goto v
am:
	b = 1
	c = 18
	goto a
s:
	c2 = 0
	c5 = b2
	c6 = c2
	c7 = b3
	c8 = c2
	c9 = b4
	da = c2
	db = b5
	goto x
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a2
	aQ = Fn9572(m, aP, d+52, -2147483647)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fo {
		goto an
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp
	if fp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	fq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fq {
		goto ao
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fr
	if fr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	if aQ == 0 {
		goto am
	}
	fs = 0
	ft = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[73])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[112])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aQ)
	a = m.M
	if !(fs <= k4) {
		v = 18
		w = aQ
		x = fs
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fu {
		goto ap
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv
	if fv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	cB = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[73])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[113])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[82])))
	k8 = m.Env.PyDict_SetItem(m, k5, k6, k7)
	a = m.M
	if !(0 <= k8) {
		b = 1
		c = 19
		goto a
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 22
		goto a
	}
	fw = 0
	aR = 22
	fx = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[114])))
	la = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[115])))
	lb = m.Env.PyDict_SetItem(m, l, k9, la)
	a = m.M
	if lb < fw {
		v = aR
		w = l
		x = fw
		goto c
	}
	fy = 0
	fz = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[116])))
	ld = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[117])))
	le = m.Env.PyDict_SetItem(m, l, lc, ld)
	a = m.M
	if le < fy {
		v = aR
		w = l
		x = fy
		goto c
	}
	cC = 0
	fA = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[118])))
	lg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[115])))
	lh = m.Env.PyDict_SetItem(m, l, lf, lg)
	a = m.M
	if lh < cC {
		v = aR
		w = l
		x = cC
		goto c
	}
	a3 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[119])))
	lj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[120])))
	lk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[73])))
	ll = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[121])))
	A = Fn9573(m, a3+778336, li, lj, lk, ll)
	a = m.M
	if A == 0 {
		v = aR
		w = l
		x = cC
		goto c
	}
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	bW = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[122])))
	fB = m.Env.PyObject_CallObject(m, lo, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = fB
	if fB == bW {
		b2 = aR
		b3 = l
		b4 = bW
		b5 = A
		goto s
	}
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[113])))
	fC = Fn9571(m, lq)
	a = m.M
	if fC == 0 {
		b2 = aR
		b3 = l
		b4 = bW
		b5 = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = l
	lr = *(*int32)(unsafe.Add(a, uint32(A)+56))
	*(*int32)(unsafe.Add(a, uint32(lr)+8)) = fC
	ls = m.G2
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = ls + 5245
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4 + 1
	if a4 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	fD = 0
	fE = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[73])))
	lu = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[119])))
	lv = m.Env.PyDict_SetItem(m, lt, lu, A)
	a = m.M
	if !(fD <= lv) {
		bw = 22
		bx = fD
		by = A
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aq
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 29
		goto a
	}
	fH = 0
	bX = 29
	fI = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[123])))
	lx = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[115])))
	ly = m.Env.PyDict_SetItem(m, n, lw, lx)
	a = m.M
	if ly < fH {
		W = bX
		X = fH
		Y = n
		goto g
	}
	fJ = 0
	fK = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[116])))
	lA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[117])))
	lB = m.Env.PyDict_SetItem(m, n, lz, lA)
	a = m.M
	if lB < fJ {
		W = bX
		X = fJ
		Y = n
		goto g
	}
	cD = 0
	fL = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[118])))
	lD = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[115])))
	lE = m.Env.PyDict_SetItem(m, n, lC, lD)
	a = m.M
	if lE < cD {
		W = bX
		X = cD
		Y = n
		goto g
	}
	a5 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[124])))
	lG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[120])))
	lH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[73])))
	lI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[125])))
	B = Fn9573(m, a5+778352, lF, lG, lH, lI)
	a = m.M
	if B == 0 {
		W = bX
		X = cD
		Y = n
		goto g
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	bY = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[122])))
	fM = m.Env.PyObject_CallObject(m, lL, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = fM
	cE = 29
	if fM == bY {
		b2 = cE
		b3 = B
		b4 = bY
		b5 = n
		goto s
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[113])))
	fN = Fn9571(m, lN)
	a = m.M
	if fN == 0 {
		b2 = cE
		b3 = B
		b4 = bY
		b5 = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = n
	lO = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(lO)+8)) = fN
	lP = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = lP + 5246
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
	if a6 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	fO = 0
	fP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[73])))
	lR = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[124])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, B)
	a = m.M
	if lS < fO {
		K = cE
		L = B
		N = fO
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fQ {
		goto ar
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	if fR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto bn
	}
	b = 1
	c = 37
	goto a
g:
	ir = W
	is = 0
	it = X
	iu = Y
	goto bm
f:
	iB = K
	iC = L
	iD = 0
	iE = N
	goto U
bn:
	fS = 0
	aS = 37
	fT = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[126])))
	lU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[127])))
	lV = m.Env.PyDict_SetItem(m, h, lT, lU)
	a = m.M
	if lV < fS {
		v = aS
		w = h
		x = fS
		goto c
	}
	fU = 0
	fV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[128])))
	lX = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[115])))
	lY = m.Env.PyDict_SetItem(m, h, lW, lX)
	a = m.M
	if lY < fU {
		v = aS
		w = h
		x = fU
		goto c
	}
	fW = 0
	fX = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[129])))
	l1 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[115])))
	l2 = m.Env.PyDict_SetItem(m, h, lZ, l1)
	a = m.M
	if l2 < fW {
		v = aS
		w = h
		x = fW
		goto c
	}
	fY = 0
	fZ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[130])))
	l4 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[131])))
	l5 = m.Env.PyDict_SetItem(m, h, l3, l4)
	a = m.M
	if l5 < fY {
		v = aS
		w = h
		x = fY
		goto c
	}
	cF = 0
	f0 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[118])))
	l7 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[132])))
	l8 = m.Env.PyDict_SetItem(m, h, l6, l7)
	a = m.M
	if l8 < cF {
		v = aS
		w = h
		x = cF
		goto c
	}
	a7 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[133])))
	ma = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[120])))
	mb = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[73])))
	mc = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[134])))
	aa = Fn9573(m, a7+778368, l9, ma, mb, mc)
	a = m.M
	if aa == 0 {
		v = aS
		w = h
		x = cF
		goto c
	}
	md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = h
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
	if a8 == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	f1 = 0
	f2 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[73])))
	mf = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[133])))
	mg = m.Env.PyDict_SetItem(m, me, mf, aa)
	a = m.M
	if !(f1 <= mg) {
		bw = 37
		bx = f1
		by = aa
		goto r
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f3 {
		goto as
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f4
	if f4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 51
		goto a
	}
	f5 = 0
	a9 = 51
	f6 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[135])))
	mi = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[136])))
	mj = m.Env.PyDict_SetItem(m, o, mh, mi)
	a = m.M
	if mj < f5 {
		W = a9
		X = f5
		Y = o
		goto g
	}
	f7 = 0
	f8 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[137])))
	ml = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[117])))
	mm = m.Env.PyDict_SetItem(m, o, mk, ml)
	a = m.M
	if mm < f7 {
		W = a9
		X = f7
		Y = o
		goto g
	}
	f9 = 0
	ga = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[126])))
	mo = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[127])))
	mp = m.Env.PyDict_SetItem(m, o, mn, mo)
	a = m.M
	if mp < f9 {
		W = a9
		X = f9
		Y = o
		goto g
	}
	cG = 0
	gb = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[118])))
	mr = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[138])))
	ms = m.Env.PyDict_SetItem(m, o, mq, mr)
	a = m.M
	if ms < cG {
		W = a9
		X = cG
		Y = o
		goto g
	}
	ba = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[139])))
	mu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[120])))
	mv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[73])))
	mw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[140])))
	S = Fn9573(m, ba+778384, mt, mu, mv, mw)
	a = m.M
	if S == 0 {
		W = a9
		X = cG
		Y = o
		goto g
	}
	mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	my = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cH
	gc = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gc {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gc + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = o
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb + 1
	if bb == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	gd = 0
	ge = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[73])))
	mA = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[139])))
	mB = m.Env.PyDict_SetItem(m, mz, mA, S)
	a = m.M
	if !(gd <= mB) {
		v = 51
		w = S
		x = gd
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gf {
		goto at
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gg
	if gg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		b = 1
		c = 79
		goto a
	}
	gh = 0
	an = 79
	gi = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[135])))
	mD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[136])))
	mE = m.Env.PyDict_SetItem(m, f, mC, mD)
	a = m.M
	if mE < gh {
		K = an
		L = f
		N = gh
		goto f
	}
	gj = 0
	gk = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[142])))
	mG = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[117])))
	mH = m.Env.PyDict_SetItem(m, f, mF, mG)
	a = m.M
	if mH < gj {
		K = an
		L = f
		N = gj
		goto f
	}
	gl = 0
	gm = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[137])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[117])))
	mK = m.Env.PyDict_SetItem(m, f, mI, mJ)
	a = m.M
	if mK < gl {
		K = an
		L = f
		N = gl
		goto f
	}
	gn = 0
	gp = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[143])))
	mM = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[117])))
	mN = m.Env.PyDict_SetItem(m, f, mL, mM)
	a = m.M
	if mN < gn {
		K = an
		L = f
		N = gn
		goto f
	}
	gq = 0
	gr = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[126])))
	mP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[127])))
	mQ = m.Env.PyDict_SetItem(m, f, mO, mP)
	a = m.M
	if mQ < gq {
		K = an
		L = f
		N = gq
		goto f
	}
	cI = 0
	gs = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[118])))
	mS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[138])))
	mT = m.Env.PyDict_SetItem(m, f, mR, mS)
	a = m.M
	if mT < cI {
		K = an
		L = f
		N = cI
		goto f
	}
	bc = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[144])))
	mV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[120])))
	mW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[73])))
	mX = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[145])))
	T = Fn9573(m, bc+778400, mU, mV, mW, mX)
	a = m.M
	if T == 0 {
		K = an
		L = f
		N = cI
		goto f
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	mZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cJ
	gt = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gt {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gt + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
	if bd == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cK = 0
	gu = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[73])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[144])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, T)
	a = m.M
	if !(cK <= m2) {
		bw = 79
		bx = cK
		by = T
		goto r
	}
	gv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gv {
		goto au
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gw
	if gw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[110])))
	ab = Fn9571(m, m4)
	a = m.M
	if ab == 0 {
		b = 1
		c = 104
		goto a
	}
	m5 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[146])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if gy == 0 {
		goto bq
	}
	m7 = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ab, gx)
	a = m.M
	ao = m7
br:
	if ao != 0 {
		goto bs
	}
	bw = 104
	bx = cK
	by = ab
	goto r
bq:
	m8 = m.Env.PyObject_GetAttr(m, ab, gx)
	a = m.M
	ao = m8
	goto br
bs:
	gz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gz {
		goto av
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gA
	if gA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao
	cL = 0
	gB = 104
	i = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if i == cL {
		K = gB
		L = ao
		N = cL
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gC {
		goto aw
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gD
	if gD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gE + 1
bt:
	g = Fn9576(m, i)
	a = m.M
	if g == 0 {
		bZ = 0
		E = gB
		r = bZ
		F = bZ
		y = i
		G = bZ
		H = bZ
		I = cL
		J = i
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gF {
		goto ax
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gG
	if gG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	k = Fn9577(m, g)
	a = m.M
	if k == 0 {
		cM = 0
		bz = 104
		bA = g
		bB = cM
		bC = cM
		bD = cM
		bE = i
		goto v
	}
	b0 = 104
	cN = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[147])))
	m9 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[120])))
	na = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[148])))
	e = Fn9578(m, k, g, gH, gH, m9, na)
	a = m.M
	if e == 0 {
		cO = 0
		c5 = b0
		c6 = g
		c7 = k
		c8 = cO
		c9 = cO
		da = cO
		db = i
		goto x
	}
	if g == i {
		goto bu
	}
	gI = 0
	nb = m.G1
	nc = m.Env.PyDict_SetItemString(m, e, nb+76538, i)
	a = m.M
	if nc < gI {
		bt = b0
		bu = gI
		bv = i
		goto l
	}
bu:
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gJ {
		goto ay
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gK
	if gK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	nd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ne = m.G9
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[85])))
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[149])))
	if nd != ne {
		goto bv
	}
	nf = m.Env.PyDict_SetItem(m, e, gN, gM)
	a = m.M
	gO = nf
bw:
	gP = 0
	if gP <= gO {
		goto bx
	}
	U = 107
	V = gP
i:
	im = U
	in = V
	io = 0
by:
	ip = 0
	E = im
	r = e
	F = g
	y = k
	G = ip
	H = in
	I = io
	J = ip
	goto e
l:
	iq = 0
	E = bt
	r = e
	F = g
	y = k
	G = iq
	H = iq
	I = bu
	J = bv
	goto e
bv:
	ng = m.Env.PyObject_SetItem(m, e, gN, gM)
	a = m.M
	gO = ng
	goto bw
bx:
	nh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ni = m.G9
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[84])))
	gS = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[150])))
	if nh != ni {
		goto bz
	}
	nj = m.Env.PyDict_SetItem(m, e, gS, gR)
	a = m.M
	gT = nj
bA:
	gU = 0
	if gU <= gT {
		goto bB
	}
	U = 108
	V = gU
	goto i
bz:
	nk = m.Env.PyObject_SetItem(m, e, gS, gR)
	a = m.M
	gT = nk
	goto bA
bB:
	nl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nm = m.G9
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[83])))
	gX = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[151])))
	if nl != nm {
		goto bC
	}
	nn = m.Env.PyDict_SetItem(m, e, gX, gW)
	a = m.M
	gY = nn
bD:
	gZ = 0
	if gZ <= gY {
		goto bE
	}
	U = 109
	V = gZ
	goto i
bC:
	no = m.Env.PyObject_SetItem(m, e, gX, gW)
	a = m.M
	gY = no
	goto bD
bE:
	np = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nq = m.G9
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[86])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[152])))
	if np != nq {
		goto bF
	}
	nr = m.Env.PyDict_SetItem(m, e, g2, g1)
	a = m.M
	g3 = nr
bG:
	g4 = 0
	if g4 <= g3 {
		goto bH
	}
	U = 113
	V = g4
	goto i
bF:
	ns = m.Env.PyObject_SetItem(m, e, g2, g1)
	a = m.M
	g3 = ns
	goto bG
bH:
	nt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nu = m.G9
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[153])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[154])))
	if nt != nu {
		goto bI
	}
	nv = m.Env.PyDict_SetItem(m, e, g7, g6)
	a = m.M
	g8 = nv
bJ:
	cP = 0
	if cP <= g8 {
		goto bK
	}
	U = 114
	V = cP
	goto i
bI:
	nw = m.Env.PyObject_SetItem(m, e, g7, g6)
	a = m.M
	g8 = nw
	goto bJ
bK:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		U = 116
		V = cP
		goto i
	}
	g9 = 0
	ha = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[155])))
	ny = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[156])))
	nz = m.Env.PyDict_SetItem(m, t, nx, ny)
	a = m.M
	if nz < g9 {
		bs = g9
		goto m
	}
	hb = 0
	hc = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[157])))
	nB = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[158])))
	nC = m.Env.PyDict_SetItem(m, t, nA, nB)
	a = m.M
	if nC < hb {
		bs = hb
		goto m
	}
	hd = 0
	he = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[159])))
	nE = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[160])))
	nF = m.Env.PyDict_SetItem(m, t, nD, nE)
	a = m.M
	if nF < hd {
		bs = hd
		goto m
	}
	cQ = 0
	hf = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[118])))
	nH = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[108])))
	nI = m.Env.PyDict_SetItem(m, t, nG, nH)
	a = m.M
	if nI < cQ {
		bs = cQ
		goto m
	}
	be = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[161])))
	nK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[120])))
	nL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[73])))
	nM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[162])))
	p = Fn9573(m, be+778416, nJ, nK, nL, nM)
	a = m.M
	if p == 0 {
		bs = cQ
		goto m
	}
	nN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	cR = 0
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[122])))
	hg = m.Env.PyObject_CallObject(m, nP, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = hg
	if hg != 0 {
		goto bL
	}
	E = 116
	r = e
	F = g
	y = k
	G = p
	H = 0
	I = cR
	J = t
	goto e
m:
	bt = 116
	bu = bs
	bv = t
	goto l
bL:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[110])))
	ac = Fn9571(m, nR)
	a = m.M
	if ac == 0 {
		E = 120
		r = e
		F = g
		y = k
		G = p
		H = 0
		I = cR
		J = t
		goto e
	}
	nS = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[163])))
	nT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if hi == 0 {
		goto bM
	}
	nU = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, ac, hh)
	a = m.M
	cS = nU
bN:
	if cS != 0 {
		goto bO
	}
	E = 120
	r = e
	F = g
	y = k
	G = p
	H = 0
	I = ac
	J = t
	goto e
bM:
	nV = m.Env.PyObject_GetAttr(m, ac, hh)
	a = m.M
	cS = nV
	goto bN
bO:
	hj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hj {
		goto az
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hk
	if hk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = t
	nW = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(nW)+8)) = cS
	nX = m.G2
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = nX + 5247
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf + 1
	if bf == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	nY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nZ = m.G9
	n0 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[164])))
	if nY != nZ {
		goto bP
	}
	n1 = m.Env.PyDict_SetItem(m, e, hl, p)
	a = m.M
	hm = n1
bQ:
	hn = 0
	if hn <= hm {
		goto bR
	}
	cZ = 116
	c0 = p
	c1 = hn
aA:
	il = 0
	E = cZ
	r = e
	F = g
	y = k
	G = c0
	H = il
	I = c1
	J = il
	goto e
bP:
	n2 = m.Env.PyObject_SetItem(m, e, hl, p)
	a = m.M
	hm = n2
	goto bQ
bR:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		goto aB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hp
	if hp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		U = 186
		V = 0
		goto i
	}
	hq = 0
	hr = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[155])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[156])))
	n5 = m.Env.PyDict_SetItem(m, u, n3, n4)
	a = m.M
	if n5 < hq {
		br = hq
		goto n
	}
	hs = 0
	ht = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[157])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[158])))
	n8 = m.Env.PyDict_SetItem(m, u, n6, n7)
	a = m.M
	if n8 < hs {
		br = hs
		goto n
	}
	hu = 0
	hv = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[165])))
	oa = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[166])))
	ob = m.Env.PyDict_SetItem(m, u, n9, oa)
	a = m.M
	if ob < hu {
		br = hu
		goto n
	}
	cT = 0
	hw = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[118])))
	od = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[132])))
	oe = m.Env.PyDict_SetItem(m, u, oc, od)
	a = m.M
	if oe < cT {
		br = cT
		goto n
	}
	bg = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[167])))
	og = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[120])))
	oh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[73])))
	oi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[168])))
	q = Fn9573(m, bg+778432, of, og, oh, oi)
	a = m.M
	if q == 0 {
		br = cT
		goto n
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	b1 = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[122])))
	hx = m.Env.PyObject_CallObject(m, ol, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = hx
	if hx != 0 {
		goto bS
	}
	E = 186
	r = e
	F = g
	y = k
	G = u
	H = 0
	I = b1
	J = q
	goto e
n:
	cZ = 186
	c0 = u
	c1 = br
	goto aA
bS:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[110])))
	ad = Fn9571(m, on)
	a = m.M
	if ad == 0 {
		E = 190
		r = e
		F = g
		y = k
		G = u
		H = 0
		I = b1
		J = q
		goto e
	}
	oo = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[169])))
	op = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if hz == 0 {
		goto bT
	}
	oq = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, ad, hy)
	a = m.M
	cU = oq
bU:
	if cU != 0 {
		goto bV
	}
	E = 190
	r = e
	F = g
	y = k
	G = u
	H = ad
	I = b1
	J = q
	goto e
bT:
	or = m.Env.PyObject_GetAttr(m, ad, hy)
	a = m.M
	cU = or
	goto bU
bV:
	hA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hA {
		goto aC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hB
	if hB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = u
	os = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(os)+8)) = cU
	ot = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = ot + 5248
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
	if bh == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	ou = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ov = m.G9
	ow = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[170])))
	if ou != ov {
		goto bW
	}
	ox = m.Env.PyDict_SetItem(m, e, hC, q)
	a = m.M
	hD = ox
bX:
	hE = 0
	if hE <= hD {
		goto bY
	}
	bt = 186
	bu = hE
	bv = q
	goto l
bW:
	oy = m.Env.PyObject_SetItem(m, e, hC, q)
	a = m.M
	hD = oy
	goto bX
bY:
	hF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hF {
		goto aD
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hG
	if hG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		U = 213
		V = 0
		goto i
	}
	hH = 0
	hI = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[118])))
	oA = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[171])))
	oB = m.Env.PyDict_SetItem(m, ae, oz, oA)
	a = m.M
	if oB < hH {
		goto aE
	}
	bi = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[172])))
	oD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[120])))
	oE = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[73])))
	oF = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[173])))
	ap = Fn9573(m, bi+778448, oC, oD, oE, oF)
	a = m.M
	if ap == 0 {
		goto aE
	}
	oG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = ae
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj + 1
	if bj == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hJ
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ap
	aq = Fn9572(m, oI, d+52, -2147483647)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hK {
		goto aF
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL
	if hL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aF:
	if aq != 0 {
		goto bZ
	}
	im = 213
	in = 0
	io = hJ
	goto by
aE:
	cZ = 213
	c0 = hH
	c1 = ae
	goto aA
bZ:
	oJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oK = m.G9
	oL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[175])))
	if oJ != oK {
		goto b0
	}
	oM = m.Env.PyDict_SetItem(m, e, hM, aq)
	a = m.M
	hN = oM
b1:
	hO = 0
	if hO <= hN {
		goto b2
	}
	bt = 213
	bu = hO
	bv = aq
	goto l
b0:
	oN = m.Env.PyObject_SetItem(m, e, hM, aq)
	a = m.M
	hN = oN
	goto b1
b2:
	hP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hP {
		goto aG
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hQ
	if hQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[147])))
	ar = Fn9581(m, k, oP, g, e)
	a = m.M
	if ar == 0 {
		U = b0
		V = 0
		goto i
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	hR = 0
	hS = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[73])))
	oS = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[147])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, ar)
	a = m.M
	if oT < hR {
		bt = b0
		bu = hR
		bv = ar
		goto l
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto aH
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto aI
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hW
	if hW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	hX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hX {
		goto aJ
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hY
	if hY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hZ {
		goto aK
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h0
	if h0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aK:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		b = 1
		c = 219
		goto a
	}
	h1 = 0
	cV = 219
	h2 = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[176])))
	oV = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[136])))
	oW = m.Env.PyDict_SetItem(m, O, oU, oV)
	a = m.M
	if oW < h1 {
		bo = cV
		bp = O
		bq = h1
		goto o
	}
	cW = 0
	h3 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[118])))
	oY = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[138])))
	oZ = m.Env.PyDict_SetItem(m, O, oX, oY)
	a = m.M
	if oZ < cW {
		bo = cV
		bp = O
		bq = cW
		goto o
	}
	bk = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[177])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[120])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[73])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[178])))
	af = Fn9573(m, bk+778464, o0, o1, o2, o3)
	a = m.M
	if af == 0 {
		bo = cV
		bp = O
		bq = cW
		goto o
	}
	o4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = O
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bl + 1
	if bl == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	h4 = 0
	h5 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[73])))
	o6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[177])))
	o7 = m.Env.PyDict_SetItem(m, o5, o6, af)
	a = m.M
	if h4 <= o7 {
		goto b3
	}
	v = 219
	w = af
	x = h4
	goto c
o:
	ik = 0
	b6 = bo
	b7 = bp
	b8 = bq
	b9 = ik
	ca = ik
	goto S
b3:
	h6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h6 {
		goto aL
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h7
	if h7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		b = 1
		c = 232
		goto a
	}
	h8 = 0
	cX = 232
	h9 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[179])))
	o9 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[180])))
	pa = m.Env.PyDict_SetItem(m, P, o8, o9)
	a = m.M
	if pa < h8 {
		K = cX
		L = P
		N = h8
		goto f
	}
	cY = 0
	ia = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[118])))
	pc = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[138])))
	pd = m.Env.PyDict_SetItem(m, P, pb, pc)
	a = m.M
	if pd < cY {
		K = cX
		L = P
		N = cY
		goto f
	}
	bm = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[181])))
	pf = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[120])))
	pg = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[73])))
	ph = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[182])))
	ag = Fn9573(m, bm+778480, pe, pf, pg, ph)
	a = m.M
	if ag == 0 {
		K = cX
		L = P
		N = cY
		goto f
	}
	pi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = P
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
	if bn == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	ib = 0
	ic = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[73])))
	pk = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[181])))
	pl = m.Env.PyDict_SetItem(m, pj, pk, ag)
	a = m.M
	if !(ib <= pl) {
		bo = 232
		bp = ag
		bq = ib
		goto o
	}
	id = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < id {
		goto aM
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ie
	if ie != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto b
	}
	ig = 0
	ih = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[73])))
	pn = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[183])))
	po = m.Env.PyDict_SetItem(m, pm, pn, aT)
	a = m.M
	if !(ig <= po) {
		bo = 1
		bp = aT
		bq = ig
		goto o
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ii {
		goto h
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ij
	if ij != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto h
aR:
	pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if pw != 0 {
		goto h
	}
	px = m.G1
	py = m.G3
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	m.Env.PyErr_SetString(m, pz, px+42919)
	a = m.M
	goto h
aT:
	i0 = 0
	goto aU
}
func Fn10477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bR, jT, b, dT, jU, cH, jV, bd, dU, dV, jW, jX, jY, dW, P, jZ int32
	var dX, j0, dY, j1, j2, I, cI, dZ, d0, d1, d2, j3, cJ, j4, be, d3 int32
	var d4, j5, j6, j7, d5, aL, j8, j9, bS, cK, d6, d7, d8, d9, bf, aM int32
	var ea, eb, e, ec, ed, ee, ef, eg, eh, q, ka, kb, kc, kd, ei, ej int32
	var ek, el, ke, cL, em, kf, aN, kg, kh, h, bg, en, eo, ep, eq, er int32
	var ki, kj, aO, kk, kl, i, bh, es, et, cM, eu, km, cN, kn, bi, ev int32
	var ew, ko, kp, kq, ex, Q, kr, ey, ks, ez, kt, ku, r, bj, cO, eA int32
	var eB, eC, kv, kw, bk, bl, eD, eE, cP, cQ, eF, eG, bT, al, aw, bU int32
	var eH, bV, eI, eJ, eK, eL, cR, eM, kx, ky, aP, bm, eN, eO, cS, cT int32
	var eP, eQ, am, ax, bW, bX, eR, cU, eS, eT, eU, eV, cV, bY, eW, kz int32
	var kA, bZ, cW, eX, eY, eZ, e0, e1, e2, e3, bn, kB, b0, e4, e5, cX int32
	var e6, e7, e8, e9, fa, b1, fb, kC, cY, fc, kD, aQ, kE, kF, d, bo int32
	var fd, fe, ff, f, bp, fg, fh, kG, kH, cZ, x, fi, fj, c0, fk, kI int32
	var kJ, fl, fm, fn, b2, kK, fo, c1, kL, c2, b3, b4, b5, fp, b6, g int32
	var bq, aR, fq, s, J, kM, kN, fr, kO, c3, fs, c4, ft, fu, c5, c6 int32
	var c7, fv, kP, kQ, kR, fw, fx, fy, fz, kS, c8, kT, br, fA, fB, kU int32
	var kV, kW, fC, c9, fD, ay, kX, fE, kY, fF, kZ, k0, K, fG, fH, fI int32
	var fJ, k1, k2, aS, aT, fK, fL, da, db, fM, fN, an, b7, az, b8, fO int32
	var fP, fQ, dc, fR, fS, aA, fT, fU, dd, t, bs, fV, fW, fX, fY, k3 int32
	var k4, c, fZ, f0, f1, f2, f3, f4, f5, f6, k5, k6, y, f7, f8, b9 int32
	var k7, bt, k8, k9, de, la, lb, lc, R, ld, le, lf, lg, lh, df, f9 int32
	var ga, gb, li, bu, gc, gd, ge, gf, gg, lj, dg, lk, bv, gh, gi, ll int32
	var lm, ln, gj, dh, aU, lo, di, aB, lp, gk, dj, gl, dk, gm, lq, aV int32
	var S, T, gn, lr, ls, bw, bx, gp, gq, dl, dm, gr, gs, z, ca, u int32
	var cb, gt, lt, aC, gu, ao, gv, gw, gx, gy, gz, gA, aD, gB, gC, gD int32
	var gE, L, gF, gG, gH, gI, lu, lv, ap, gJ, dn, gK, gL, gM, lw, lx int32
	var cc, cd, gN, gO, gP, gQ, by, gR, aW, gS, gT, v, gU, gV, gW, gX int32
	var gY, gZ, ce, g0, ly, lz, g1, g2, g3, g4, g5, g6, g7, g8, g9, do int32
	var ha, hb, cf, hc, hd, cg, he, hf, lA, lB, lC, lD, lE, aE, aF, hg int32
	var hh, hi, hj, dp, hk, hl, o, ch, hm, hn, w, dq, lF, aq, ar, lG int32
	var ho, lH, lI, lJ, lK, lL, dr, hp, ds, hq, lM, hr, dt, hs, lN, lO int32
	var du, lP, dv, lQ, as, lR, at, lS, ht, lT, lU, lV, lW, lX, dw, hu int32
	var dx, hv, lY, hw, dy, hx, lZ, l2, dz, ci, l3, dA, l4, bz, hy, hz int32
	var l5, l6, l7, hA, U, l8, hB, l9, hC, ma, mb, V, hD, hE, hF, mc int32
	var md, dB, dC, hG, hH, hI, hJ, aX, bA, hK, hL, me, mf, cj, hM, hN int32
	var hO, hP, hQ, hR, hS, aY, ck, cl, mg, mh, cm, hT, hU, hV, hW, hX int32
	var hY, cn, hZ, dD, mi, h0, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, co, j, h1, dE, bB, bC, au, mu, h2, h3, h4, dF, mv, p, aG int32
	var h5, h6, mw, cp, cq, dG, W, dH, h7, mx, h8, h9, dI, my, bD, dJ int32
	var ia, mz, ib, ic, mA, id, cr, cs, dK, ie, mB, ig, ih, mC, ii, mD int32
	var mE, mF, ij, ik, il, im, bE, mG, mH, N, in, io, ip, iq, mI, ir int32
	var bF, aZ, is, it, iu, mJ, mK, mL, mM, mN, mO, mP, mQ, iv, iw, ix int32
	var iy, a0, a1, k, l, n, iz, ct, iA, iB, iC, iD, bG, iE, iF, aH int32
	var mR, iG, mS, iH, mT, mU, X, iI, iJ, iK, iL, mV, mW, a2, bH, iM int32
	var iN, dL, dM, iO, iP, aI, cu, cv, cw, mX, mY, mZ, cx, iQ, iR, iS int32
	var iT, iU, cy, iV, iW, cz, m0, m1, av, cA, m2, iX, m3, iY, m4, m5 int32
	var O, iZ, i0, dN, a3, m6, m7, cB, dO, i1, i2, i3, i4, bI, dP, i5 int32
	var i6, bJ, i7, i8, i9, ja, jb, jc, cC, jd, je, dQ, jf, jg, Y, Z int32
	var aa, jh, cD, bK, bL, a4, A, B, C, D, E, F, G, H, ji, jj int32
	var jk, dR, bM, bN, bO, bP, bQ, dS, aJ, jl, jm, jn, jo, jp, jq, jr int32
	var aK, ab, a5, a6, a7, ac, ad, a8, ae, a9, ba, bb, cE, js, jt, ju int32
	var jv, jw, jx, cF, jy, jz, jA, jB, cG, jC, jD, jE, jF, jG, af, ag int32
	var ah, ai, aj, bc, ak, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS int32
	_, _, _ = lE, mh, mN
	bR = 0
	jT = m.G0
	b = jT - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	dT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[184])))
	cH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[185])))
	jV = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jU, cH, jV)
	a = m.M
	if bd == bR {
		goto bC
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dU {
		P = bd
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dU + 1
	P = bd
ap:
	jZ = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[186])))
	j0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if dY == 0 {
		goto bD
	}
	j1 = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, P, dX)
	a = m.M
	I = j1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	cI = 108
	if I != 0 {
		goto bF
	}
	dZ = 0
	jo = P
	jp = cI
	jq = dZ
	jr = dZ
bG:
	aK = 0
	ab = jo
	a5 = aK
	a6 = aK
	a7 = jp
	ac = jq
	ad = jr
	a8 = aK
	ae = aK
	a9 = aK
	ba = aK
	bb = aK
g:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+44))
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
	if ae == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if ab == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cF == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
z:
	if ad == 0 {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jA {
		goto A
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jB
	if jB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cG == 0 {
		goto B
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jC {
		goto B
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jD
	if jD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jE {
		goto C
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jF
	if jF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	jG = m.G1
	Fn10423(m, jG+16149, a7, jG+4088)
	a = m.M
	af = a6
	ag = ba
	ah = bb
	ai = a8
	aj = a9
	bc = 0
	ak = a5
h:
	if ah == 0 {
		goto D
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jH {
		goto D
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jI
	if jI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	if ak == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jJ {
		goto E
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jK
	if jK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
E:
	if ag == 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jL {
		goto F
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jM
	if jM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	if ai == 0 {
		goto G
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jN {
		goto G
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jO
	if jO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jP {
		goto H
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jQ
	if jQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if af == 0 {
		goto I
	}
	jR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jR {
		goto I
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jS
	if jS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	m.G0 = b + 48
	return bc
aq:
	jn = 0
	jo = jn
	jp = jl
	jq = jm
	jr = jn
	goto bG
ar:
	jl = 108
	jm = 0
	goto aq
bC:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bH
	}
	jW = m.G15
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, dV, jX)
	a = m.M
	if jY == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dW = Fn10425(m, cH)
	a = m.M
	if dW == 0 {
		goto ar
	}
	P = dW
	goto ap
bD:
	j2 = m.Env.PyObject_GetAttr(m, P, dX)
	a = m.M
	I = j2
	goto bE
bF:
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	d2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[184])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[187])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, j3, cJ, j4)
	a = m.M
	if be == 0 {
		goto bI
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d3 {
		aL = be
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = d3 + 1
	aL = be
at:
	j8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j9 = m.G21
	if j8 == j9 {
		goto bJ
	}
	bf = I
	aM = 0
	ea = b + 28
	eb = -2147483647
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	e = Fn10418(m, bf, ea, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if aM == 0 {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ed
	if ed != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
au:
	eg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
av:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if e == q {
		ab = q
		a5 = q
		a6 = q
		a7 = cI
		ac = q
		ad = q
		a8 = q
		ae = q
		a9 = q
		ba = q
		bb = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ka = m.G12
	if e == ka {
		goto aw
	}
	kb = m.G11
	if e == kb {
		goto aw
	}
	kc = m.G5
	if e != kc {
		goto bL
	}
aw:
	kd = m.G12
	ek = base.B2i32(e == kd)
bM:
	if ek != 0 {
		goto bN
	}
	el = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ke
	cL = 0
	em = 111
	kf = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[189])))
	aN = Fn10415(m, kf, b+24, 1)
	a = m.M
	if aN == cL {
		bK = em
		bL = cL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[188])))
	h = Fn10416(m, aN, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h == 0 {
		bK = em
		bL = cL
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bg + 1
	if bg == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eq
	er = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[191])))
	aO = Fn10415(m, kj, b+24, 1)
	a = m.M
	if aO == eq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[190])))
	i = Fn10416(m, aO, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bh + 1
	if bh == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto az
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
az:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	eu = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[184])))
	cN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[192])))
	kn = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, km, cN, kn)
	a = m.M
	if bi == cM {
		goto bO
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ev {
		Q = bi
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ev + 1
	Q = bi
aA:
	kr = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[193])))
	ks = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if ez == 0 {
		goto bP
	}
	kt = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, Q, ey)
	a = m.M
	r = kt
bQ:
	bj = 120
	if r != 0 {
		goto bR
	}
	cO = 0
	bM = Q
	bN = bj
	bO = cO
	bP = cO
	bQ = cO
k:
	dS = 0
	ab = bM
	a5 = h
	a6 = dS
	a7 = bN
	ac = bO
	ad = bP
	a8 = dS
	ae = bQ
	a9 = dS
	ba = i
	bb = e
	goto g
aB:
	jl = cI
	jm = 0
	goto aq
bI:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bS
	}
	j5 = m.G15
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, d4, j6)
	a = m.M
	if j7 == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	d5 = Fn10425(m, cJ)
	a = m.M
	if d5 == 0 {
		goto aB
	}
	aL = d5
	goto at
bJ:
	bS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < d6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = d6 + 1
bT:
	d7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d7 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d8 {
		goto aC
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d9
	if d9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	bf = bS
	aM = cK
	ea = b + 24
	eb = 2
	goto bK
ay:
	aJ = 0
	ab = aJ
	a5 = h
	a6 = aJ
	a7 = 116
	ac = en
	ad = aJ
	a8 = aJ
	ae = aJ
	a9 = aJ
	ba = aJ
	bb = e
	goto g
aD:
	dR = 0
	bM = dR
	bN = jj
	bO = jk
	bP = dR
	bQ = dR
	goto k
aE:
	jj = 120
	jk = 0
	goto aD
b:
	ji = 0
	ab = A
	a5 = ji
	a6 = B
	a7 = C
	ac = D
	ad = E
	a8 = F
	ae = G
	a9 = H
	ba = ji
	bb = e
	goto g
i:
	a4 = 0
	A = a4
	B = a4
	C = bK
	D = bL
	E = a4
	F = a4
	G = a4
	H = a4
	goto b
bL:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ei <= ej {
		ek = ej
		goto bM
	}
	bK = 109
	bL = ei
	goto i
bN:
	fb = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kC
	cY = 0
	fc = 123
	kD = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[195])))
	aQ = Fn10415(m, kD, b+24, 1)
	a = m.M
	if aQ == cY {
		bK = fc
		bL = cY
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[194])))
	d = Fn10416(m, aQ, kF)
	a = m.M
	if d == 0 {
		bK = fc
		bL = cY
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
	if bo == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	fd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fd {
		goto aF
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fe
	if fe != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aF:
	ff = 0
	f = m.Env.PyList_New(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f != 0 {
		goto bV
	}
	bp = 0
	A = bp
	B = bp
	C = 127
	D = ff
	E = bp
	F = d
	G = bp
	H = bp
	goto b
bO:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto bW
	}
	ko = m.G15
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, ew, kp)
	a = m.M
	if kq == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ex = Fn10425(m, cN)
	a = m.M
	if ex == 0 {
		goto aE
	}
	Q = ex
	goto aA
bP:
	ku = m.Env.PyObject_GetAttr(m, Q, ey)
	a = m.M
	r = ku
	goto bQ
bR:
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto aG
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eC + 1
bX:
	kv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kw = m.G21
	if kv == kw {
		goto bY
	}
	bT = b + 28
	al = 0
	aw = i
	bU = -2147483648
N:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	bV = Fn10418(m, aw, bT, bU)
	a = m.M
	if al == eH {
		goto O
	}
	eI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ
	if eJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	eK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eK {
		goto aH
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eL
	if eL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	if bV != 0 {
		goto bZ
	}
	cR = 0
	bM = cR
	bN = bj
	bO = cR
	bP = cR
	bQ = r
	goto k
bY:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eD + 1
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eE {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eE + 1
b1:
	cP = 1
	cQ = b + 24
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eF {
		bT = cQ
		al = bl
		aw = bk
		bU = cP
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG
	if eG != 0 {
		bT = cQ
		al = bl
		aw = bk
		bU = cP
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bT = cQ
	al = bl
	aw = bk
	bU = cP
	goto N
bZ:
	eM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eM {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eM + 1
b2:
	kx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ky = m.G21
	if kx == ky {
		goto b3
	}
	am = 0
	ax = h
	bW = b + 28
	bX = -2147483648
P:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	cU = Fn10418(m, ax, bW, bX)
	a = m.M
	if am == eR {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eS {
		goto Q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eT
	if eT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	eU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eU {
		goto aI
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eV
	if eV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	if cU != 0 {
		goto b4
	}
	bM = bV
	bN = bj
	bO = cV
	bP = 0
	bQ = r
	goto k
b3:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eN {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eN + 1
b5:
	eO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eO {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	cS = 1
	cT = b + 24
	eP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eP {
		am = bm
		ax = aP
		bW = cT
		bX = cS
		goto P
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eQ
	if eQ != 0 {
		am = bm
		ax = aP
		bW = cT
		bX = cS
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	am = bm
	ax = aP
	bW = cT
	bX = cS
	goto P
b4:
	bY = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bY
	if bY == 0 {
		bM = bV
		bN = bj
		bO = cV
		bP = cU
		bQ = r
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(eW))) = bV
	kz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kA = m.G21
	if kz == kA {
		goto b7
	}
	e1 = 0
	e2 = b + 28
	e3 = -2147483647
	bn = r
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e1
	kB = Fn10418(m, bn, e2, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kB
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b0 == 0 {
		goto R
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e4 {
		goto R
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = e5
	if e5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < e6 {
		goto aJ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = e7
	if e7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e8 {
		goto aK
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e9
	if e9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aK:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fa != 0 {
		goto b9
	}
	jj = bj
	jk = 0
	goto aD
b7:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bZ
	cW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eX {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eX + 1
ca:
	eY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eY {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eY + 1
cb:
	eZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eZ {
		goto aL
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e0
	if e0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	e1 = bZ
	e2 = b + 24
	e3 = 2
	bn = cW
	goto b8
b9:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	af = b1
	ag = i
	ah = e
	ai = b1
	aj = b1
	bc = fa
	ak = h
	goto h
bV:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fg + 1
cc:
	fh = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	cZ = 0
	x = m.Env.PyObject_VectorcallMethod(m, kH, b+24, int32(-2147483646), cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	c0 = 128
	if x == 0 {
		goto aN
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kI = m.G30
	if fk == kI {
		goto cd
	}
	kJ = m.G31
	if fk != kJ {
		goto ce
	}
cd:
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	if fl <= 1073741823 {
		goto cf
	}
	b6 = 0
	g = x
	bq = 0
S:
	aR = b + 28
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fq
	s = fq
	J = b6
l:
	if bq != 0 {
		goto cg
	}
	kM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kN = m.G30
	fr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kM != kN {
		goto ch
	}
	if fr <= J {
		goto m
	}
	kO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(kO+J<<2)))
	fs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fs < 1073741824 {
		fu = fs
		c5 = c3
		goto aO
	}
	c6 = c3
aP:
	t = c6
	bs = J + 1
ci:
	if s == 0 {
		goto T
	}
	fV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fV {
		goto T
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fW
	if fW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	fX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fX {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fX + 1
cj:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fY
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	c = m.Env.PyObject_VectorcallMethod(m, k4, b+24, int32(-2147483647), fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fZ {
		goto aQ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1
	if c != 0 {
		goto ck
	}
	f2 = 0
	A = f2
	B = t
	C = 129
	D = f1
	E = f2
	F = d
	G = g
	H = f
	goto b
aN:
	cD = 0
	A = cD
	B = cD
	C = c0
	D = cZ
	E = cD
	F = d
	G = cD
	H = f
	goto b
aR:
	if 1073741823 < c2 {
		b6 = b3
		g = b4
		bq = b5
		goto S
	}
	fp = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fp
	if fp != 0 {
		b6 = b3
		g = b4
		bq = b5
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b6 = b3
	g = b4
	bq = b5
	goto S
ce:
	b2 = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if b2 == 0 {
		goto aN
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kK)+112))
	if fo != 0 {
		goto cl
	}
	c1 = 0
	A = c1
	B = c1
	C = c0
	D = cZ
	E = c1
	F = d
	G = b2
	H = f
	goto b
cf:
	fm = fl + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	fn = 0
	c2 = fm
	b3 = fn
	b4 = x
	b5 = fn
	goto aR
cl:
	kL = *(*int32)(unsafe.Add(a, uint32(x)))
	c2 = kL
	b3 = -1
	b4 = b2
	b5 = fo
	goto aR
c:
	jh = 0
	A = jh
	B = Y
	C = Z
	D = aa
	E = jh
	F = d
	G = g
	H = f
	goto b
aS:
	Y = jf
	Z = jg
	aa = 0
	goto c
U:
	Y = c
	Z = 130
	aa = dQ
	goto c
aT:
	mR = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[199])))
	mS = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if iH == 0 {
		goto cm
	}
	mT = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, aH, iG)
	a = m.M
	X = mT
cn:
	iI = 131
	if X == 0 {
		jf = c
		jg = iI
		goto aS
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iJ {
		goto aU
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iK
	if iK != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iL
	mV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mW = m.G21
	if mV == mW {
		goto co
	}
	aI = X
	cu = iL
	cv = -2147483647
	cw = aR
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cu
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mY
	mZ = Fn10418(m, aI, cw, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mZ
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cx == 0 {
		goto W
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iQ {
		goto W
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iR
	if iR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
W:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cy == 0 {
		Y = c
		Z = iI
		aa = iS
		goto c
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iV {
		goto aW
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iW
	if iW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aW:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[192])))
	av = Fn10417(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	cA = 132
	if av == cz {
		Y = c
		Z = cA
		aa = cz
		goto c
	}
	m2 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[193])))
	m3 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if iY == 0 {
		goto cp
	}
	m4 = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, av, iX)
	a = m.M
	O = m4
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	if O == 0 {
		Y = c
		Z = cA
		aa = cz
		goto c
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iZ {
		goto aX
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i0
	if i0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aX:
	dN = 0
	a3 = m.Env.PyList_New(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	if a3 == dN {
		Y = c
		Z = cA
		aa = dN
		goto c
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m7 = m.G21
	if m6 == m7 {
		goto cr
	}
	bI = O
	dP = 0
	i5 = -2147483647
	i6 = aR
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	bJ = Fn10418(m, bI, i6, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	Fn10408(m, dP)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < i7 {
		goto aY
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i8
	if i8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aY:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ja {
		goto aZ
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jb
	if jb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aZ:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jc
	if bJ == jc {
		Y = c
		Z = cA
		aa = i9
		goto c
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cC
	jd = *(*int32)(unsafe.Add(a, uint32(g)))
	if jd <= 1073741823 {
		goto ct
	}
	af = c
	ag = cC
	ah = e
	ai = d
	aj = f
	bc = bJ
	ak = 0
	goto h
d:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ch == 0 {
		goto X
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hm {
		goto X
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hn
	if hn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
X:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	dq = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	lF = m.G25
	if dq != 0 {
		goto cu
	}
	k = o
	l = 0
	n = w
a:
	iz = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = aV
	if ct == 0 {
		goto Y
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iA {
		goto Y
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iB
	if iB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
Y:
	if S == 0 {
		goto Z
	}
	iC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iC {
		goto Z
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iD
	if iD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	bG = 0
	if T == bG {
		A = bG
		B = c
		C = k
		D = l
		E = n
		F = d
		G = g
		H = f
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iE {
		A = bG
		B = c
		C = k
		D = l
		E = n
		F = d
		G = g
		H = f
		goto b
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iF
	if iF != 0 {
		A = bG
		B = c
		C = k
		D = l
		E = n
		F = d
		G = g
		H = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = bG
	B = c
	C = k
	D = l
	E = n
	F = d
	G = g
	H = f
	goto b
cv:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hj
	dp = 136
	hk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hk {
		o = dp
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hl
	if hl != 0 {
		o = dp
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	o = dp
	goto d
a0:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hi
	o = 142
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hg {
		o = aF
		goto d
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hh
	if hh != 0 {
		o = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	o = aF
	goto d
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aE = aD
	aF = 135
	goto j
cw:
	lA = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lA
	lB = m.G1
	lC = m.G10
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_Format(m, lD, lB+32630, b+16)
	a = m.M
	goto a1
cx:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hd
	cg = 137
	if u == hd {
		aE = z
		aF = cg
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < he {
		aE = z
		aF = cg
		goto j
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hf
	if hf != 0 {
		aE = z
		aF = cg
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aE = z
	aF = cg
	goto j
n:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hc
	o = cf
	goto d
cy:
	do = 134
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ha {
		cf = do
		goto n
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hb
	if hb != 0 {
		cf = do
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	cf = do
	goto n
m:
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		goto a2
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	if fx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fy
	fz = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[184])))
	c8 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[192])))
	kT = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, kS, c8, kT)
	a = m.M
	if br == fy {
		goto cz
	}
	fA = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fA {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fA + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	ay = br
cB:
	kX = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[193])))
	kY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fF == 0 {
		goto cC
	}
	kZ = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, ay, fE)
	a = m.M
	K = kZ
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	fG = 149
	if K != 0 {
		goto cE
	}
	fT = fG
	fU = 0
cF:
	dd = 0
	A = dd
	B = s
	C = fT
	D = fU
	E = dd
	F = d
	G = dd
	H = f
	goto b
cg:
	c7 = m.T0[bq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c7
	if c7 != 0 {
		t = c7
		bs = J
		goto ci
	}
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto m
	}
	kP = m.G25
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn10422(m, fv, kQ)
	a = m.M
	if kR == 0 {
		jf = s
		jg = c0
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aO:
	*(*int32)(unsafe.Add(a, uint32(c5))) = fu + 1
	c6 = c5
	goto aP
ch:
	if fr <= J {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g+16+J<<2)))
	ft = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ft {
		c6 = c4
		goto aP
	}
	fu = ft
	c5 = c4
	goto aO
cz:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto a3
	}
	kU = m.G15
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, fB, kV)
	a = m.M
	if kW != 0 {
		goto cG
	}
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC
	fD = fC
cH:
	fT = 149
	fU = fD
	goto cF
a3:
	c9 = Fn10425(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c9
	if c9 != 0 {
		ay = c9
		goto cB
	}
	fD = 0
	goto cH
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cC:
	k0 = m.Env.PyObject_GetAttr(m, ay, fE)
	a = m.M
	K = k0
	goto cD
cE:
	fH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fH {
		goto a4
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fI
	if fI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fJ
	k1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k2 = m.G21
	if k1 == k2 {
		goto cI
	}
	an = fJ
	b7 = -2147483647
	az = K
	b8 = aR
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	fO = Fn10418(m, az, b8, b7)
	a = m.M
	if an == 0 {
		goto ab
	}
	fP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fP {
		goto ab
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fQ
	if fQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ab:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fR {
		goto a5
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fS
	if fS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	if fO != 0 {
		af = s
		ag = dc
		ah = e
		ai = d
		aj = f
		bc = fO
		ak = aA
		goto h
	}
	ab = aA
	a5 = aA
	a6 = s
	a7 = fG
	ac = dc
	ad = aA
	a8 = d
	ae = aA
	a9 = f
	ba = aA
	bb = e
	goto g
cI:
	aS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fK + 1
cJ:
	fL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fL {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fL + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	da = 2
	db = b + 24
	fM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fM {
		an = aS
		b7 = da
		az = aT
		b8 = db
		goto aa
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fN
	if fN != 0 {
		an = aS
		b7 = da
		az = aT
		b8 = db
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	an = aS
	b7 = da
	az = aT
	b8 = db
	goto aa
ck:
	f3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f3 {
		goto a6
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f4
	if f4 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f5 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f5 + 1
cL:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f6
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = m.Env.PyObject_VectorcallMethod(m, k6, b+24, int32(-2147483647), f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f7 {
		goto a7
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f8
	if f8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	if y == b9 {
		dQ = b9
		goto U
	}
	k7 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[202])))
	k8 = m.G5
	if bt != k8 {
		goto cM
	}
	k9 = m.G5
	if y != k9 {
		goto o
	}
	bu = 1
p:
	gc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gc {
		goto a8
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gd
	if gd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ge
	if bu == ge {
		goto cN
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gf
	gg = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[184])))
	dg = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[203])))
	lk = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, lj, dg, lk)
	a = m.M
	if bv == gf {
		goto cO
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gh {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gh + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	aH = bv
	goto aT
cQ:
	li = m.Env.PyUnicode_Equal(m, y, bt)
	a = m.M
	bu = base.B2i32(li != 0)
	goto p
o:
	R = m.Env.PyObject_RichCompare(m, y, bt, int32(2))
	a = m.M
	if R == 0 {
		dQ = b9
		goto U
	}
	ld = m.G12
	if R == ld {
		goto a9
	}
	le = m.G11
	if R == le {
		goto a9
	}
	lf = m.G5
	if R != lf {
		goto cR
	}
a9:
	lg = m.G12
	df = base.B2i32(R == lg)
cS:
	f9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f9 {
		goto ba
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ga
	if ga != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ba:
	gb = 0
	if df < gb {
		dQ = gb
		goto U
	}
	bu = df
	goto p
cM:
	de = *(*int32)(unsafe.Add(a, uint32(y)+4))
	la = m.G33
	if de == la {
		goto o
	}
	lb = m.G34
	if de != lb {
		goto cT
	}
	if y != bt {
		goto o
	}
	bu = 1
	goto p
cT:
	lc = m.G20
	if de != lc {
		goto o
	}
	if y != bt {
		goto cQ
	}
	bu = 1
	goto p
cR:
	lh = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	df = lh
	goto cS
cN:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	di = lo
cU:
	aB = *(*int32)(unsafe.Add(a, uint32(di)))
	if aB == 0 {
		goto cV
	}
	lp = m.G5
	if aB != lp {
		goto cW
	}
cV:
	gk = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if gk != 0 {
		di = gk
		goto cU
	}
	dj = 0
	aV = dj
	S = dj
	T = dj
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gn {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gn + 1
cY:
	lr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ls = m.G21
	if lr == ls {
		goto cZ
	}
	z = d
	ca = -2147483648
	u = 0
	cb = aR
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	gt = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lt
	aC = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[205])))
	if aC == 0 {
		goto cx
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gu {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gu + 1
c0:
	ao = m.Env.PyObject_Vectorcall(m, z, cb, ca, aC)
	a = m.M
	if u == 0 {
		goto ad
	}
	gv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gv {
		goto ad
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gw
	if gw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	gx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gx {
		goto bb
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gy
	if gy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bb:
	gz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gz {
		goto bc
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gA
	if gA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bc:
	if ao != 0 {
		goto c1
	}
	cf = 137
	goto n
cO:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto bd
	}
	ll = m.G15
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, gi, lm)
	a = m.M
	if ln != 0 {
		goto c2
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gj
	Y = c
	Z = 131
	aa = gj
	goto c
bd:
	dh = Fn10425(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dh
	if dh != 0 {
		aH = dh
		goto aT
	}
	Y = c
	Z = 131
	aa = 0
	goto c
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
cW:
	gl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gl {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gl + 1
c3:
	dk = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gm {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gm + 1
c4:
	lq = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	aV = aB
	S = dk
	T = lq
	goto cX
cZ:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gp {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gp + 1
c5:
	gq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gq {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gq + 1
c6:
	dl = 1
	dm = b + 24
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		z = bw
		ca = dl
		u = bx
		cb = dm
		goto ac
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		z = bw
		ca = dl
		u = bx
		cb = dm
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	z = bw
	ca = dl
	u = bx
	cb = dm
	goto ac
c1:
	aD = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	if aD == 0 {
		goto cv
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gB {
		goto be
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gC
	if gC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
be:
	gD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if gE == 0 {
		goto cw
	}
	L = m.T0[gE].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	if L == 0 {
		Fn10478(m)
		a = m.M
		goto a1
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gF {
		goto bf
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gG
	if gG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bf:
	gH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gH {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gH + 1
c7:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gI
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	ap = m.Env.PyObject_VectorcallMethod(m, lv, b+24, int32(-2147483647), gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto ae
	}
	dn = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		gL = dn
		goto c8
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gK {
		goto ae
	}
	gL = gK
c8:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gM
	if gM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if ap == 0 {
		goto a0
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lx = m.G21
	if lw == lx {
		goto c9
	}
	by = ap
	gR = -2147483648
	aW = 0
	gS = aR
da:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	v = Fn10418(m, by, gS, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if aW == gT {
		goto af
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gU {
		goto af
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gV
	if gV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gW {
		goto bg
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gX
	if gX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bg:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gY
	if v == gY {
		goto a0
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gZ <= ce {
		goto bh
	}
	if ce <= gZ>>1 {
		goto bh
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g0 + 1
db:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ce + 1
	ly = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ly+ce<<2))) = v
dc:
	g1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g1 {
		goto bi
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g2
	if g2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bi:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	if S == g3 {
		goto ag
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g4 {
		goto ag
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g5
	if g5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if aV == 0 {
		goto ah
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g6 {
		goto ah
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g7
	if g7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ah:
	if T == 0 {
		s = c
		J = bs
		goto l
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g8 {
		s = c
		J = bs
		goto l
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g9
	if g9 != 0 {
		s = c
		J = bs
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	s = c
	J = bs
	goto l
c9:
	cc = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gN {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gN + 1
dd:
	gO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gO {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gO + 1
de:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd
	gP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gP {
		goto bj
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gQ
	if gQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	by = cd
	gR = 1
	aW = cc
	gS = b + 24
	goto da
bh:
	lz = m.Env.PyList_Append(m, f, v)
	a = m.M
	if lz == -1 {
		goto cy
	}
	goto dc
cu:
	aq = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(lF)))
	if aq == ar {
		goto q
	}
	lG = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(lG)+84))
	if ho&67108864 == 0 {
		goto df
	}
	lH = Fn10479(m, aq, ar)
	a = m.M
	du = lH
bk:
	if du != 0 {
		goto q
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	dv = lP
dg:
	if dv != 0 {
		goto dh
	}
	k = o
	l = 0
	n = w
	goto a
e:
	k = a0
	l = a1
	n = 0
	goto a
q:
	hZ = m.G1
	Fn10423(m, hZ+16149, o, hZ+4088)
	a = m.M
	Fn10480(m, aU, b+44, b+36, b+40)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mi = m.G20
	if dD != mi {
		goto di
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h0 {
		j = c
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h0 + 1
	j = c
bl:
	h1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dE = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[207])))
	bC = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[208])))
	au = 145
	mu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	h2 = mu + 64
	h3 = h1<<25>>31 + int32(uint32(h1)>>2)&7
	h4 = 4
	if h3 < h4 {
		goto dj
	}
	dF = h4
dk:
	mv = *(*int32)(unsafe.Add(a, uint32(dE+580976+dF<<2)))
	p = m.Env.PyUnicode_New(m, h2, mv)
	a = m.M
	if p == 0 {
		k = au
		l = j
		n = w
		goto a
	}
	aG = dF >> 1
	h5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if h5&32 == 0 {
		goto dl
	}
	if h5&64 != 0 {
		goto dm
	}
	h6 = 28
dn:
	cp = p + h6
do:
	cq = int32(base.Ui32(int32(2147483647)) >> (uint(aG) % 32))
	if cq < h2 {
		goto r
	}
	dG = int32(1) << (uint(aG) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if W == 0 {
		goto ai
	}
	if cq < W {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if dH&32 == 0 {
		goto dp
	}
	if dH&64 != 0 {
		goto dq
	}
	h7 = 28
dr:
	h8 = bC + h7
ds:
	if int32(uint32(dH)>>2)&7 != dG {
		goto dt
	}
	h9 = W << (uint(aG) % 32)
	if h9 == 0 {
		goto ai
	}
	base.MemoryCopy(m, cp, h8, h9)
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bD == 0 {
		cr = W
		goto bm
	}
	if cq-bD < W {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if dJ&32 == 0 {
		goto du
	}
	if dJ&64 != 0 {
		goto dv
	}
	ia = 28
dw:
	ib = j + ia
dx:
	if int32(uint32(dJ)>>2)&7 == dG {
		goto dy
	}
	ic = 0
	mA = m.Env.PyUnicode_CopyCharacters(m, p, W, j, ic, bD)
	a = m.M
	if ic <= mA {
		goto aj
	}
ak:
	ij = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ij {
		k = au
		l = j
		n = w
		goto a
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ik
	if ik != 0 {
		k = au
		l = j
		n = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = au
	l = j
	n = w
	goto a
bn:
	lR = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(lR)))
	if as == at {
		goto s
	}
	lS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if ht&67108864 == 0 {
		goto dz
	}
	lT = Fn10479(m, as, at)
	a = m.M
	dz = lT
bo:
	if dz != 0 {
		goto s
	}
	k = o
	l = 0
	n = w
	goto a
df:
	lI = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+84))
	if -1 < lJ {
		goto t
	}
	if -1 < ho {
		goto t
	}
	lK = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if lK&1073741824 == 0 {
		goto t
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if lL&64 == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dr == 0 {
		goto dA
	}
	hp = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if hp < 1 {
		as = aq
		goto bn
	}
	ds = dr + 16
	hq = hp
dB:
	lM = *(*int32)(unsafe.Add(a, uint32(ds)))
	if lM == ar {
		goto q
	}
	hr = hq + -1
	if hr == 0 {
		dv = dq
		goto dg
	}
	ds = ds + 4
	hq = hr
	goto dB
t:
	lO = m.Env.PyErr_GivenExceptionMatches(m, aq, ar)
	a = m.M
	du = lO
	goto bk
dA:
	dt = aq
dC:
	if dt == 0 {
		goto dD
	}
	hs = *(*int32)(unsafe.Add(a, uint32(dt)+128))
	if hs == ar {
		goto q
	}
	dt = hs
	goto dC
dD:
	lN = m.G18
	du = base.B2i32(ar == lN)
	goto bk
dh:
	lQ = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	as = lQ
	goto bn
s:
	ci = m.G1
	Fn10423(m, ci+16149, o, ci+4088)
	a = m.M
	Fn10480(m, aU, b+40, b+36, b+44)
	a = m.M
	l3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[184])))
	dA = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[203])))
	l4 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, l3, dA, l4)
	a = m.M
	if bz == 0 {
		goto dE
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hy {
		U = bz
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hy + 1
	U = bz
bp:
	l8 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[209])))
	l9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if hC == 0 {
		goto dF
	}
	ma = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, U, hB)
	a = m.M
	V = ma
dG:
	hD = 147
	if V != 0 {
		goto dH
	}
	k = hD
	l = 0
	n = U
	goto a
dz:
	lU = *(*int32)(unsafe.Add(a, uint32(as)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+84))
	if -1 < lV {
		goto u
	}
	if -1 < ht {
		goto u
	}
	lW = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if lW&1073741824 == 0 {
		goto u
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if lX&64 == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(as)+172))
	if dw == 0 {
		goto dI
	}
	hu = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if 1 <= hu {
		goto dJ
	}
	k = o
	l = 0
	n = w
	goto a
u:
	l2 = m.Env.PyErr_GivenExceptionMatches(m, as, at)
	a = m.M
	dz = l2
	goto bo
dI:
	dy = as
dK:
	if dy == 0 {
		goto dL
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dy)+128))
	if hx == at {
		goto s
	}
	dy = hx
	goto dK
dJ:
	dx = dw + 16
	hv = hu
dM:
	lY = *(*int32)(unsafe.Add(a, uint32(dx)))
	if lY == at {
		goto s
	}
	hw = hv + -1
	if hw != 0 {
		dx = dx + 4
		hv = hw
		goto dM
	}
	k = o
	l = 0
	n = w
	goto a
dL:
	lZ = m.G18
	dz = base.B2i32(at == lZ)
	goto bo
bq:
	k = 147
	l = 0
	n = w
	goto a
dE:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto dN
	}
	l5 = m.G15
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, hz, l6)
	a = m.M
	if l7 == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	hA = Fn10425(m, dA)
	a = m.M
	if hA == 0 {
		goto bq
	}
	U = hA
	goto bp
dF:
	mb = m.Env.PyObject_GetAttr(m, U, hB)
	a = m.M
	V = mb
	goto dG
dH:
	hE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hE {
		goto br
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hF
	if hF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
br:
	mc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	md = m.G21
	if mc == md {
		goto dO
	}
	aX = 0
	bA = V
	hK = -2147483646
	hL = aR
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mf
	cj = Fn10418(m, bA, hL, hK)
	a = m.M
	if aX == 0 {
		goto al
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hM {
		goto al
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hN
	if hN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
al:
	hO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hO {
		goto bs
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hP
	if hP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bs:
	if cj != 0 {
		goto dQ
	}
	a0 = hD
	a1 = 0
	goto e
dO:
	dB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hG {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hG + 1
dR:
	hH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hH {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hH + 1
dS:
	hI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hI {
		goto bt
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hJ
	if hJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bt:
	aX = dC
	bA = dB
	hK = 3
	hL = b + 24
	goto dP
dQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hQ {
		goto bu
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hR
	if hR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bu:
	hS = m.Env.PyThreadState_Get(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cl == 0 {
		goto bv
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	if mg == aY {
		goto bv
	}
	mh = m.Env.PyException_SetTraceback(m, cl, aY)
	a = m.M
bv:
	cm = *(*int32)(unsafe.Add(a, uint32(hS)+88))
	*(*int32)(unsafe.Add(a, uint32(hS)+88)) = cl
	if cm == 0 {
		goto am
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hT {
		goto am
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hU
	if hU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
am:
	if ck == 0 {
		goto an
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hV {
		goto an
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hW
	if hW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
an:
	if aY == 0 {
		goto ao
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hX {
		goto ao
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hY
	if hY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ao:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cn
	a0 = 148
	a1 = cn
	goto e
di:
	mj = m.G34
	if dD != mj {
		goto dT
	}
	mk = m.G34
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+44))
	mm = m.T0[ml].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	co = mm
bw:
	if co != 0 {
		j = co
		goto bl
	}
	k = 145
	l = 0
	n = w
	goto a
dT:
	mn = m.G33
	if dD == mn {
		mo = m.G33
		mp = *(*int32)(unsafe.Add(a, uint32(mo)+44))
		mq = m.T0[mp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		co = mq
		goto bw
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[211])))
	mt = m.Env.PyObject_Format(m, c, ms)
	a = m.M
	co = mt
	goto bw
dj:
	dF = h3
	goto dk
dl:
	mw = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cp = mw
	goto do
dm:
	h6 = 20
	goto dn
v:
	il = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < il {
		goto bx
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = im
	if im != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bx:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	mG = m.G24
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	N = Fn10418(m, mH, b+28, -2147483647)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < in {
		goto by
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = io
	if io != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
by:
	if N == 0 {
		a0 = au
		a1 = bE
		goto e
	}
	ip = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+84))
	if iq&1073741824 == 0 {
		goto dU
	}
	m.Env.PyErr_SetObject(m, ip, N)
	a = m.M
f:
	ix = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ix {
		a0 = au
		a1 = bE
		goto e
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iy
	if iy != 0 {
		a0 = au
		a1 = bE
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	a0 = au
	a1 = bE
	goto e
r:
	mD = m.G1
	mE = m.G28
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	m.Env.PyErr_SetString(m, mF, mD+50295)
	a = m.M
	goto ak
dp:
	mx = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	h8 = mx
	goto ds
dq:
	h7 = 20
	goto dr
dt:
	dI = 0
	my = m.Env.PyUnicode_CopyCharacters(m, p, dI, bC, dI, W)
	a = m.M
	if my < dI {
		goto ak
	}
	goto ai
bm:
	cs = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if cs == 0 {
		goto v
	}
	if cq-cs < cr {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if dK&32 == 0 {
		goto dV
	}
	if dK&64 != 0 {
		goto dW
	}
	ie = 28
dX:
	ig = bB + ie
dY:
	if int32(uint32(dK)>>2)&7 == dG {
		goto dZ
	}
	ih = 0
	mC = m.Env.PyUnicode_CopyCharacters(m, p, cr, bB, ih, cs)
	a = m.M
	if mC < ih {
		goto ak
	}
	goto v
du:
	mz = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ib = mz
	goto dx
dv:
	ia = 20
	goto dw
aj:
	cr = bD + W
	goto bm
dy:
	id = bD << (uint(aG) % 32)
	if id == 0 {
		goto aj
	}
	base.MemoryCopy(m, int32(int64(cp)+int64(W<<(uint(aG)%32))), ib, id)
	goto aj
dV:
	mB = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	ig = mB
	goto dY
dW:
	ie = 20
	goto dX
dZ:
	ii = cs << (uint(aG) % 32)
	if ii == 0 {
		goto v
	}
	base.MemoryCopy(m, int32(int64(cp)+int64(cr<<(uint(aG)%32))), ig, ii)
	goto v
dU:
	if -1 < iq {
		goto bz
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if mI&64 == 0 {
		goto bz
	}
	ir = 0
	bF = m.Env.PyTuple_New(m, ir)
	a = m.M
	if bF == ir {
		goto f
	}
	aZ = m.Env.PyObject_Call(m, N, bF, int32(0))
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < is {
		goto bA
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = it
	if it != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bA:
	if aZ == 0 {
		goto f
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+87)))
	if mJ&64 != 0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iu
	mK = m.G1
	mL = m.G10
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, mK+84572, b)
	a = m.M
d1:
	iv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iv {
		goto f
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iw
	if iw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto f
d0:
	m.Env.PyErr_SetObject(m, N, aZ)
	a = m.M
	goto d1
bz:
	mO = m.G1
	mP = m.G10
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	m.Env.PyErr_SetString(m, mQ, mO+41824)
	a = m.M
	goto f
cm:
	mU = m.Env.PyObject_GetAttr(m, aH, iG)
	a = m.M
	X = mU
	goto cn
co:
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	bH = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iM {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = iM + 1
d2:
	iN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iN {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iN + 1
d3:
	dL = 2
	dM = b + 24
	iO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iO {
		aI = bH
		cu = a2
		cv = dL
		cw = dM
		goto V
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iP
	if iP != 0 {
		aI = bH
		cu = a2
		cv = dL
		cw = dM
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aI = bH
	cu = a2
	cv = dL
	cw = dM
	goto V
cp:
	m5 = m.Env.PyObject_GetAttr(m, av, iX)
	a = m.M
	O = m5
	goto cq
cr:
	cB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < i1 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = i1 + 1
d4:
	i2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i2 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = i2 + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cB
	i3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i3 {
		goto bB
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i4
	if i4 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bB:
	bI = cB
	dP = dO
	i5 = 2
	i6 = b + 24
	goto cs
ct:
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = je
	if je != 0 {
		af = c
		ag = cC
		ah = e
		ai = d
		aj = f
		bc = bJ
		ak = 0
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	af = c
	ag = cC
	ah = e
	ai = d
	aj = f
	bc = bJ
	ak = 0
	goto h
}
