//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p37"
	"unsafe"
)

func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, kY, b, d6, kZ, k0, d7, k, d8, k1, k2, d9, be, ea, eb, ec int32
	var ed, ee, cN, k3, k4, l, ef, eg, eh, aB, ah, k5, cO, W, k6, ei int32
	var bf, ej, bL, ek, k7, aC, P, K, el, em, k8, k9, n, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, bM, la, cP, ai, lb, ex, cQ, X, cR int32
	var ey, aD, ez, aE, eA, g, Q, eB, lc, cS, ld, bg, eC, eD, le, lf int32
	var lg, eE, R, lh, eF, li, eG, lj, lk, o, eH, eI, ll, cT, aj, lm int32
	var ln, lo, bh, cU, cV, eJ, eK, cW, cX, eL, cY, lp, cZ, eM, lq, eN int32
	var c0, eO, c1, c2, eP, eQ, c3, eR, lr, E, bN, ls, lt, bi, eS, eT int32
	var eU, lu, lv, bO, eV, eW, eX, eY, eZ, e0, bj, e1, aF, e2, e3, lw int32
	var lx, c4, c5, e4, e5, e6, e7, e8, bk, aG, e9, bl, fa, fb, fc, fd int32
	var fe, ff, bm, fg, S, bP, ly, fh, fi, c6, fj, bn, fk, c7, fl, c8 int32
	var fm, lz, aH, fn, fo, lA, c9, lB, bo, fp, fq, lC, lD, lE, da, ak int32
	var lF, fr, lG, fs, lH, lI, L, ft, fu, fv, lJ, lK, aI, aJ, fw, fx int32
	var db, fy, fz, bQ, bR, al, Y, Z, fA, fB, fC, fD, lL, fE, lM, fF int32
	var lN, lO, e, fG, fH, dc, bS, fI, fJ, fK, bT, fL, fM, fN, fO, fP int32
	var lP, lQ, lR, lS, fQ, fR, fS, lT, dd, fT, lU, lV, lW, lX, lY, fU int32
	var lZ, fV, fW, fX, fY, fZ, f0, de, bU, aK, df, dg, f1, bV, bW, f2 int32
	var f3, dh, bX, f4, l6, bY, di, f5, f6, dj, H, dk, f7, bp, f8, dl int32
	var l7, l8, f, f9, ga, bq, gb, l9, gc, gd, ma, mb, mc, ge, md, gf int32
	var dm, dn, me, mf, mg, mh, aL, gg, gh, gi, gj, br, mi, mj, mk, gk int32
	var bZ, ml, mm, do, gl, b0, mn, mo, dp, p, gm, mp, gn, mq, gp, mr int32
	var ms, am, mt, mu, b1, bs, gq, gr, gs, dq, gt, gu, mv, dr, gv, mw int32
	var mx, ds, my, gw, mz, gx, mA, mB, c, gy, gz, mC, mD, gA, dt, gB int32
	var gC, gD, gE, gF, h, i, j, d, gG, gH, gI, mE, mF, aM, aN, gJ int32
	var gK, du, gL, gM, b2, an, aa, b3, N, gN, gO, gP, gQ, gR, gS, mG int32
	var mH, mI, mJ, gT, gU, gV, gW, b4, mK, mL, mM, mN, aO, gX, gY, gZ int32
	var g0, g1, g2, ab, g3, aP, g4, g5, mO, g6, g7, g8, g9, dv, b5, ha int32
	var F, hb, hc, bt, hd, he, mP, mQ, hf, hg, T, ac, mR, dw, ao, mS int32
	var hh, dx, hi, dy, hj, mT, hk, hl, mU, mV, aQ, aR, hm, hn, dz, ho int32
	var hp, b6, ad, ap, b7, s, hq, hr, hs, ht, hu, hv, hw, mW, hx, hy int32
	var mX, mY, mZ, m0, hz, dA, b8, hA, hB, dB, hC, m1, aq, ae, m2, hD int32
	var m3, m4, m5, m6, m7, dC, hE, dD, hF, m8, hG, dE, hH, m9, na, dF int32
	var hI, hJ, hK, hL, nb, nc, bu, bv, hM, hN, dG, hO, hP, ar, b9, bw int32
	var ca, hQ, hR, hS, nd, bx, hT, hU, dH, hV, hW, dI, hX, hY, hZ, cb int32
	var h0, h1, h2, cc, ne, h3, cd, ce, h4, h5, h6, h7, h8, h9, nf, ng int32
	var nh, ia, as, ib, ni, nj, ic, id, ie, nk, nl, dJ, dK, ig, ih, ii int32
	var ij, by, ik, dL, il, aS, im, in, io, ip, iq, nm, cf, cg, ir, nn int32
	var is, it, no, np, nq, nr, ns, nt, aT, dM, ch, iu, iv, dN, iw, ix int32
	var iy, ci, iz, iA, iB, cj, iC, iD, iE, ck, iF, iG, at, au, av, nu int32
	var nv, nw, iH, cl, nx, cm, cn, iI, iJ, iK, iL, iM, iN, bz, bA, iO int32
	var dO, iP, ny, nz, iQ, nA, nB, nC, iR, dP, nD, nE, bB, iS, iT, nF int32
	var G, I, O, J, af, bC, nG, nH, nI, nJ, iU, nK, nL, iV, nM, nN int32
	var nO, iW, nP, nQ, iX, bD, dQ, nR, nS, nT, nU, aU, nV, nW, iY, iZ int32
	var nX, nY, nZ, n0, n1, n2, aw, co, cp, i0, i1, i2, dR, i3, i4, i5 int32
	var bE, i6, bF, cq, i7, i8, i9, cr, ja, jb, jc, cs, jd, je, dS, jf int32
	var n3, ct, ax, ag, n4, jg, n5, n6, n7, n8, n9, dT, jh, dU, ji, oa int32
	var jj, dV, jk, ob, oc, dW, jl, aV, jm, jn, od, oe, dX, dY, jo, jp int32
	var jq, jr, bG, aW, js, jt, bH, ju, jv, jw, jx, jy, jz, bI, jA, U int32
	var cu, of, jB, jC, dZ, jD, bJ, jE, d0, jF, aX, aY, d1, jG, jH, jI int32
	var cv, jJ, jK, jL, jM, jN, jO, aZ, cw, cx, og, oh, cy, jP, jQ, jR int32
	var jS, jT, jU, a0, bK, jV, cz, oi, cA, cB, jW, jX, jY, jZ, j0, j1 int32
	var j2, ay, j3, a1, d2, a2, j4, j5, j6, cC, j7, j8, j9, ka, kb, kc int32
	var a3, cD, cE, oj, ok, cF, kd, ke, kf, kg, kh, ki, az, cG, cH, kj int32
	var cI, kk, kl, km, kn, ko, kp, kq, aA, d3, d4, V, t, u, q, v int32
	var w, x, y, z, A, B, C, D, cJ, kr, ks, cK, kt, ku, cL, kv int32
	var kw, kx, ky, cM, kz, kA, kB, a4, a5, d5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, kU, kV, kW, kX int32
	var ol, om float64
	_, _, _ = lv, oh, ok
	r = 0
	kY = m.G0
	b = kY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	d6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < d6 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d6 + 1
bX:
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[0])))
	d7 = 0
	k = Fn4836(m, k0, d7, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k != 0 {
		goto bY
	}
	d3 = r
	d4 = 357
aQ:
	V = 0
	t = V
	u = l4
	q = d3
	v = V
	w = d4
	x = V
	y = V
	z = V
	A = V
	B = V
	C = V
	D = V
a:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cJ == 0 {
		goto p
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kr {
		goto p
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ks
	if ks != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
p:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cK == 0 {
		goto q
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kt {
		goto q
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ku
	if ku != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
q:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cL == 0 {
		goto r
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kv {
		goto r
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kw
	if kw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	kx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kx {
		goto s
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ky
	if ky != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cM == 0 {
		goto t
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kz {
		goto t
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kA
	if kA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
t:
	kB = m.G1
	Fn4841(m, kB+540, w, kB+890)
	a = m.M
	a4 = t
	a5 = u
	d5 = 0
	a6 = v
	a7 = x
	a8 = y
	a9 = z
	ba = A
	bb = B
	bc = C
	bd = D
aR:
	if k == 0 {
		goto u
	}
	kC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kC {
		goto u
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kD
	if kD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if a8 == 0 {
		goto v
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kE {
		goto v
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kF
	if kF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
v:
	if a7 == 0 {
		goto w
	}
	kG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kG {
		goto w
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kH
	if kH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
w:
	if bc == 0 {
		goto x
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kI {
		goto x
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kJ
	if kJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
x:
	if a6 == 0 {
		goto y
	}
	kK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kK {
		goto y
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kL
	if kL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
y:
	if a9 == 0 {
		goto z
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kM {
		goto z
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kN
	if kN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
z:
	if bd == 0 {
		goto A
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kO {
		goto A
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kP
	if kP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	if bb == 0 {
		goto B
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kQ {
		goto B
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kR
	if kR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	if a4 == 0 {
		goto C
	}
	kS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kS {
		goto C
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kT
	if kT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
C:
	if ba == 0 {
		goto D
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kU {
		goto D
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kV
	if kV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
D:
	if a5 == 0 {
		goto E
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kW {
		goto E
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kX
	if kX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	m.G0 = b + 80
	return d5
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d8 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	d9 = 0
	be = m.Env.PyObject_VectorcallMethod(m, k2, b, int32(-2147483644), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ea {
		goto aS
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eb
	if eb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if be == 0 {
		d3 = d9
		d4 = 359
		goto aQ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ec {
		goto aT
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ed
	if ed != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ee {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ee + 1
b0:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	l = m.Env.PyObject_VectorcallMethod(m, k4, b, int32(-2147483647), cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ef {
		goto aU
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg
	if eg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if l == 0 {
		d3 = cN
		d4 = 360
		goto aQ
	}
	eh = 4
	aB = b + eh
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	cO = k5
b1:
	W = *(*int32)(unsafe.Add(a, uint32(cO)))
	if W == 0 {
		goto b2
	}
	k6 = m.G5
	if W != k6 {
		goto b3
	}
b2:
	ei = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if ei != 0 {
		cO = ei
		goto b1
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	aC = bf
	P = bf
	K = bf
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	el = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < el {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = el + 1
b5:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	n = m.Env.PyObject_VectorcallMethod(m, k9, b, int32(-2147483647), em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < en {
		goto aV
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = eo
	if eo != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
aV:
	if n == 0 {
		goto b6
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ep
	if P == ep {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	if aC == es {
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < et {
		goto G
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	if eu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto H
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	cP = la
b7:
	ai = *(*int32)(unsafe.Add(a, uint32(cP)))
	if ai == 0 {
		goto b8
	}
	lb = m.G5
	if ai != lb {
		goto b9
	}
b8:
	ex = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if ex != 0 {
		cP = ex
		goto b7
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cQ
	aH = cQ
ca:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	fo = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[3])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[4])))
	lB = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lA, c9, lB)
	a = m.M
	if bo == fn {
		goto cb
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fp {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fp + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	ak = bo
cd:
	lF = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[5])))
	lG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fs == 0 {
		goto ce
	}
	lH = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ak, fr)
	a = m.M
	L = lH
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	if L == 0 {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ft {
		goto aW
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fu
	if fu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	lJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lK = m.G28
	if lJ == lK {
		goto cg
	}
	bQ = -2147483647
	bR = aB
	al = L
	Y = fv
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = Fn4847(m, al, bR, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	if Y == 0 {
		goto J
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fA {
		goto J
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fB
	if fB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fC {
		goto aX
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fD
	if fD != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	if Z == 0 {
		goto e
	}
	lL = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[6])))
	lM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fF == 0 {
		goto ch
	}
	lN = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, Z, fE)
	a = m.M
	e = lN
ci:
	if e == 0 {
		goto e
	}
	fG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fG {
		goto aY
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fH
	if fH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aY:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dc
	bS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bS == dc {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fI {
		goto K
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fJ
	if fJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
K:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fK
	bT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bT == fK {
		goto L
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fL {
		goto L
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fM
	if fM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
L:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fN
	if aH == fN {
		goto M
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fO {
		goto M
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fP
	if fP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	lP = m.G23
	if e == lP {
		goto aZ
	}
	lQ = m.G24
	if e == lQ {
		goto aZ
	}
	lR = m.G5
	if e != lR {
		goto cj
	}
aZ:
	lS = m.G23
	fS = base.B2i32(e == lS)
ck:
	if fS != 0 {
		goto cl
	}
	lT = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[7])))
	fT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fT {
		i6 = dd
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fT + 1
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[7])))
	i6 = lV
cm:
	bF = 0
	a4 = bF
	a5 = l4
	d5 = i6
	a6 = bF
	a7 = n
	a8 = l
	a9 = bF
	ba = 0
	bb = bF
	bc = e
	bd = bF
	goto aR
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ej = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ej {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ej + 1
cn:
	bL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	ek = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ek {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ek + 1
co:
	k7 = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	aC = W
	P = bL
	K = k7
	goto b4
f:
	kj = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = aC
	if cI == 0 {
		goto N
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kk {
		goto N
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kl
	if kl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
N:
	if P == 0 {
		goto O
	}
	km = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < km {
		goto O
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kn
	if kn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	ko = 0
	if K == ko {
		goto P
	}
	kp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kp {
		goto P
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kq
	if kq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	aA = 0
	t = aA
	u = l4
	q = cG
	v = aA
	w = cH
	x = aA
	y = l
	z = aA
	A = ko
	B = aA
	C = aA
	D = aA
	goto a
a0:
	cG = 0
	cH = 363
	goto f
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	Fn4842(m, bm, b+48, b+44, b+40)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j4 {
		goto a2
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j5
	if j5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a2:
	j6 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	cC = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = d2
	if cC == 0 {
		goto Q
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < j7 {
		goto Q
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = j8
	if j8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
Q:
	if a2 == 0 {
		goto R
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j9 {
		goto R
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ka
	if ka != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
R:
	if a1 == 0 {
		goto S
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kb {
		goto S
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kc
	if kc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cE == 0 {
		goto a3
	}
	oj = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	if oj == a3 {
		goto a3
	}
	ok = m.Env.PyException_SetTraceback(m, cE, a3)
	a = m.M
a3:
	cF = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	*(*int32)(unsafe.Add(a, uint32(bm)+88)) = cE
	if cF == 0 {
		goto T
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kd {
		goto T
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ke
	if ke != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
T:
	if cD == 0 {
		goto U
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kf {
		goto U
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kg
	if kg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
U:
	if a3 == 0 {
		goto V
	}
	kh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kh {
		goto V
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ki
	if ki != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
V:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	cG = az
	cH = 364
	goto f
g:
	j3 = 0
	a1 = j3
	d2 = bP
	a2 = j3
	goto a1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	fl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fl {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fl + 1
cp:
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	fm = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fm {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fm + 1
cq:
	lz = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aH = lz
	goto ca
b6:
	X = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	if X != 0 {
		goto cr
	}
	ey = 0
	g = ey
	Q = ey
W:
	eB = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[3])))
	cS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[8])))
	ld = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lc, cS, ld)
	a = m.M
	if bg == 0 {
		goto cs
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eC {
		R = bg
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eC + 1
	R = bg
a4:
	lh = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[9])))
	li = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if eG == 0 {
		goto ct
	}
	lj = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, R, eF)
	a = m.M
	o = lj
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	if o != 0 {
		goto cv
	}
	cG = R
	cH = 363
	goto f
cr:
	aD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	ez = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ez {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ez + 1
cw:
	aE = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	if aE == 0 {
		g = aD
		Q = 0
		goto W
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eA {
		g = aD
		Q = aE
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eA + 1
	g = aD
	Q = aE
	goto W
cs:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cx
	}
	le = m.G17
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_GivenExceptionMatches(m, eD, lf)
	a = m.M
	if lg == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eE = Fn4865(m, cS)
	a = m.M
	if eE == 0 {
		goto a0
	}
	R = eE
	goto a4
ct:
	lk = m.Env.PyObject_GetAttr(m, R, eF)
	a = m.M
	o = lk
	goto cu
cv:
	eH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eH {
		goto a5
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eI
	if eI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a5:
	ll = m.G4
	cT = 0
	if g == o {
		bi = cT
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ll)))
	if g == aj {
		bi = cT
		goto h
	}
	lm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+84))
	if -1 < ln {
		goto a6
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lo&64 == 0 {
		goto a6
	}
	if aj == 0 {
		goto cy
	}
	bh = 1
	if g == aj {
		E = bh
		goto b
	}
	if g == o {
		E = bh
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cU != 0 {
		goto cz
	}
	cV = g
cA:
	if cV == 0 {
		goto cB
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cV)+128))
	if eJ != aj {
		cV = eJ
		goto cA
	}
	E = bh
b:
	bN = E
X:
	bi = base.B2i32(bN == 0)
h:
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto a7
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	if eT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a7:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eU
	if X == eU {
		goto a8
	}
	lu = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if lu == Q {
		goto a8
	}
	lv = m.Env.PyException_SetTraceback(m, X, Q)
	a = m.M
a8:
	bO = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = X
	if bO == 0 {
		goto Y
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eV {
		goto Y
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = eW
	if eW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Y:
	if g == 0 {
		goto Z
	}
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eX {
		goto Z
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eY
	if eY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if Q == 0 {
		goto aa
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	if bi == bj {
		goto cC
	}
	cG = bj
	cH = 362
	goto f
a6:
	ls = m.Env.PyErr_GivenExceptionMatches(m, g, aj)
	a = m.M
	if ls != 0 {
		bi = cT
		goto h
	}
	lt = m.Env.PyErr_GivenExceptionMatches(m, g, o)
	a = m.M
	bi = base.B2i32(lt == 0)
	goto h
cy:
	eN = 1
	if g == o {
		E = eN
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if c0 == 0 {
		goto cD
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if 1 <= eO {
		goto cE
	}
	bN = 0
	goto X
cB:
	lp = m.G20
	if aj == lp {
		E = bh
		goto b
	}
	cZ = g
cF:
	if cZ == 0 {
		goto cG
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if eM != o {
		cZ = eM
		goto cF
	}
	E = bh
	goto b
cz:
	eK = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if !(1 <= eK) {
		bN = 0
		goto X
	}
	cW = cU + 16
	cX = eK + -1
cH:
	eL = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = base.B2i32(eL == aj) | base.B2i32(eL == o)
	if cY != 0 {
		E = cY
		goto b
	}
	if cX != 0 {
		cW = cW + 4
		cX = cX + -1
		goto cH
	}
	E = cY
	goto b
cG:
	lq = m.G20
	bN = base.B2i32(o == lq)
	goto X
cD:
	c3 = g
cI:
	if c3 == 0 {
		goto cJ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if eR != o {
		c3 = eR
		goto cI
	}
	E = eN
	goto b
cE:
	c1 = c0 + 16
	c2 = eO + -1
cK:
	eP = *(*int32)(unsafe.Add(a, uint32(c1)))
	eQ = base.B2i32(eP == o)
	if eP == o {
		E = eQ
		goto b
	}
	if c2 != 0 {
		c1 = c1 + 4
		c2 = c2 + -1
		goto cK
	}
	E = eQ
	goto b
cJ:
	lr = m.G20
	E = base.B2i32(o == lr)
	goto b
cC:
	e1 = m.G1
	Fn4841(m, e1+540, 362, e1+890)
	a = m.M
	Fn4842(m, ah, b+56, b+68, b+76)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e2 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = e2 + 1
cL:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e3 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e3 + 1
cM:
	lw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lx = m.G28
	if lw == lx {
		goto cN
	}
	e8 = -2147483647
	bk = l2
	aG = 0
	e9 = aB
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	bl = Fn4847(m, bk, e9, e8)
	a = m.M
	if aG == 0 {
		goto ab
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fa {
		goto ab
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fb
	if fb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ab:
	fc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fc {
		goto a9
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fd
	if fd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a9:
	if bl == 0 {
		goto ac
	}
	Fn4940(m, bl, 0)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fe {
		goto ac
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ff
	if ff != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	S = *(*int32)(unsafe.Add(a, uint32(fg)))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(fg))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	if S == bP {
		goto cP
	}
	ly = m.G5
	if S != ly {
		goto cQ
	}
cP:
	if S == 0 {
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fh {
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fi
	if fi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto g
cN:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < e4 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = e4 + 1
cR:
	e5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < e5 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = e5 + 1
cS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e6 {
		goto ba
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e7
	if e7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
ba:
	e8 = 2
	bk = c4
	aG = c5
	e9 = b
	goto cO
cQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fj {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fj + 1
cT:
	bn = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if bn != 0 {
		goto cU
	}
	c7 = 0
bb:
	a1 = c7
	d2 = S
	a2 = c6
	goto a1
cU:
	fk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fk {
		c7 = bn
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fk + 1
	c7 = bn
	goto bb
e:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cq == 0 {
		goto ad
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i7 {
		goto ad
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i8
	if i8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ad:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i9
	cr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cr == i9 {
		goto ae
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ja {
		goto ae
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jb
	if jb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ae:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jc
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cs == jc {
		goto af
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jd {
		goto af
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = je
	if je != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
af:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	jf = *(*int32)(unsafe.Add(a, uint32(bM)+88))
	n3 = m.G55
	ct = 366
	if jf == dS {
		bK = ct
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(n3)))
	if ax == ag {
		goto ag
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(n4)+84))
	if jg&67108864 == 0 {
		goto cV
	}
	n5 = Fn4863(m, ax, ag)
	a = m.M
	dW = n5
bc:
	if dW == 0 {
		bK = ct
		goto i
	}
ag:
	jl = m.G1
	Fn4841(m, jl+540, 366, jl+890)
	a = m.M
	Fn4842(m, bM, b+52, b+76, b+68)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jm {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = jm + 1
cW:
	jn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jn {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jn + 1
cX:
	od = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	oe = m.G28
	if od == oe {
		goto cY
	}
	bG = l2
	aW = 0
	js = -2147483647
	jt = aB
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	bH = Fn4847(m, bG, jt, js)
	a = m.M
	if aW == 0 {
		goto ah
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ju {
		goto ah
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jv
	if jv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ah:
	jw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jw {
		goto bd
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jx
	if jx != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bd:
	if bH == 0 {
		goto ai
	}
	Fn4940(m, bH, 0)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jy {
		goto ai
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jz
	if jz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ai:
	bI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(bI)+92))
	U = *(*int32)(unsafe.Add(a, uint32(jA)))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(jA))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	if U == cu {
		goto c0
	}
	of = m.G5
	if U != of {
		goto c1
	}
c0:
	if U == 0 {
		goto aj
	}
	jB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jB {
		goto aj
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jC
	if jC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	jF = 0
	aX = jF
	aY = jF
	d1 = cu
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	Fn4842(m, bI, b+28, b+32, b+36)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jG {
		goto be
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jH
	if jH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
be:
	jI = *(*int32)(unsafe.Add(a, uint32(bI)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = d1
	if cv == 0 {
		goto ak
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jJ {
		goto ak
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jK
	if jK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ak:
	if aY == 0 {
		goto al
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jL {
		goto al
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jM
	if jM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
al:
	if aX == 0 {
		goto am
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jN {
		goto am
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jO
	if jO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cx == 0 {
		goto bf
	}
	og = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	if og == aZ {
		goto bf
	}
	oh = m.Env.PyException_SetTraceback(m, cx, aZ)
	a = m.M
bf:
	cy = *(*int32)(unsafe.Add(a, uint32(bI)+88))
	*(*int32)(unsafe.Add(a, uint32(bI)+88)) = cx
	if cy == 0 {
		goto an
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jP {
		goto an
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jQ
	if jQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
an:
	if cw == 0 {
		goto ao
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jR {
		goto ao
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jS
	if jS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ao:
	if aZ == 0 {
		goto ap
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jT {
		goto ap
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jU
	if jU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ap:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	bK = 368
i:
	jV = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(jV)))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(jV))) = oi
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cz == 0 {
		goto aq
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jW {
		goto aq
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jX
	if jX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aq:
	if cB == 0 {
		goto ar
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jY {
		goto ar
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jZ
	if jZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ar:
	j0 = 0
	if cA == j0 {
		goto as
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < j1 {
		goto as
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = j2
	if j2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
as:
	ay = 0
	t = ay
	u = l4
	q = j0
	v = ay
	w = bK
	x = n
	y = l
	z = ay
	A = ay
	B = ay
	C = ay
	D = ay
	goto a
cb:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto bg
	}
	lC = m.G17
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, fq, lD)
	a = m.M
	if lE != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto e
bg:
	da = Fn4865(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = da
	if da == 0 {
		goto e
	}
	ak = da
	goto cd
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
ce:
	lI = m.Env.PyObject_GetAttr(m, ak, fr)
	a = m.M
	L = lI
	goto cf
cg:
	aI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fw {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fw + 1
c4:
	fx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fx {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fx + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	db = 2
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fy {
		bQ = db
		bR = b
		al = aJ
		Y = aI
		goto I
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fz
	if fz != 0 {
		bQ = db
		bR = b
		al = aJ
		Y = aI
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bQ = db
	bR = b
	al = aJ
	Y = aI
	goto I
ch:
	lO = m.Env.PyObject_GetAttr(m, Z, fE)
	a = m.M
	e = lO
	goto ci
bh:
	bE = 0
	t = bE
	u = l4
	q = i3
	v = bE
	w = i4
	x = n
	y = l
	z = bE
	A = i5
	B = bE
	C = e
	D = bE
	goto a
c6:
	f2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f2 {
		goto bi
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f3
	if f3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bi:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	if f1 == dh {
		goto c7
	}
	bX = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	if bX != 0 {
		goto c8
	}
	i3 = 0
	i4 = df
	i5 = dh
	goto bh
j:
	i3 = bV
	i4 = bW
	i5 = 0
	goto bh
cj:
	fQ = 0
	fR = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fQ <= fR {
		fS = fR
		goto ck
	}
	bV = fQ
	bW = 369
	goto j
cl:
	lW = m.G5
	lX = m.G24
	lY = m.G23
	fU = base.B2i32(l5 == lY) | (base.B2i32(l5 == lX) | base.B2i32(l5 == lW))
	if fU != 1 {
		goto c9
	}
	lZ = m.G23
	fX = base.B2i32(l5 == lZ)
da:
	if fX == 0 {
		goto db
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fY < 1073741824 {
		f0 = fY
		de = l5
		goto bj
	}
	bU = l5
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	aK = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	df = 372
	dg = 0
	if aK == dg {
		bV = dg
		bW = df
		goto j
	}
	f1 = Fn4950(m, aK, bU)
	a = m.M
	if 0 <= f1 {
		goto c6
	}
	bV = dg
	bW = df
	goto j
c9:
	fV = 0
	fW = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if fV <= fW {
		fX = fW
		goto da
	}
	bV = fV
	bW = 372
	goto j
bj:
	*(*int32)(unsafe.Add(a, uint32(de))) = f0 + 1
	bU = de
	goto bk
db:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fZ {
		bU = e
		goto bk
	}
	f0 = fZ
	de = e
	goto bj
bl:
	if 1073741823 < dj {
		goto bm
	}
	f7 = dj + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = f7
	if f7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bm:
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	if bp == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f8 + 1
dc:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dl
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	f = m.Env.PyObject_VectorcallMethod(m, l8, b, int32(-2147483647), dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f9 {
		goto bn
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ga
	if ga != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if f != 0 {
		goto dd
	}
	bq = 0
	t = bq
	u = l4
	q = dl
	v = H
	w = 373
	x = n
	y = l
	z = bq
	A = bq
	B = bq
	C = e
	D = bq
	goto a
c7:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	di = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < di {
		f6 = di
		goto de
	}
	f5 = di + 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = f5
	f6 = f5
de:
	dj = f6
	H = bY
	dk = bY
	goto bl
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l6 = *(*int32)(unsafe.Add(a, uint32(f4)))
	dj = l6
	H = bX
	dk = f4
	goto bl
dd:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gb
	l9 = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[7])))
	if f == gc {
		goto df
	}
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ma = m.G25
	if gd != ma {
		goto dg
	}
	mb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dm = mb & 1
bo:
	if dm == 0 {
		goto dh
	}
df:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mf
	mg = m.G35
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	aL = Fn4847(m, mh, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	Fn4827(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	gg = 375
	if aL != 0 {
		goto di
	}
	i0 = 0
	i1 = gg
	i2 = gb
dj:
	dR = 0
	t = dR
	u = l4
	q = i0
	v = H
	w = i1
	x = n
	y = l
	z = f
	A = i2
	B = dR
	C = e
	D = dR
	goto a
k:
	i0 = co
	i1 = cp
	i2 = 0
	goto dj
dh:
	br = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[12])))
	mk = m.Env.PyObject_HasAttrWithError(m, k, mj)
	a = m.M
	switch mk + 1 {
	case 0:
		t = br
		u = l4
		q = br
		v = H
		w = 379
		x = n
		y = l
		z = f
		A = br
		B = br
		C = e
		D = br
		goto a
	case 1:
		goto dk
	default:
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gk + 1
dl:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[12])))
	do = m.Env.PyObject_VectorcallMethod(m, mm, b, int32(-2147483647), bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	Fn4827(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bZ
	if do != 0 {
		p = do
		goto bp
	}
	co = bZ
	cp = 380
	goto k
dg:
	mc = m.G22
	if gd == mc {
		ol = *(*float64)(unsafe.Add(a, uint32(f)+8))
		dm = base.F64_eq(ol, float64(0))
		goto bo
	}
	ge = 0
	md = m.Env.PyObject_RichCompare(m, f, gc, int32(2))
	a = m.M
	gf = Fn4930(m, md)
	a = m.M
	if ge <= gf {
		dm = gf
		goto bo
	}
	co = ge
	cp = 374
	goto k
di:
	gh = 0
	Fn4940(m, aL, gh)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gi {
		goto bq
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gj
	if gj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	co = gh
	cp = gg
	goto k
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	gm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gm {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gm + 1
dm:
	mp = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[13])))
	mq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if gp == 0 {
		goto dn
	}
	mr = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, k, gn)
	a = m.M
	am = mr
do:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if am != 0 {
		goto dp
	}
	gs = 0
dq:
	dq = 0
	t = dq
	u = l4
	q = gs
	v = H
	w = 383
	x = n
	y = l
	z = f
	A = dq
	B = dq
	C = e
	D = p
	goto a
dk:
	gl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gl {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gl + 1
dr:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[14])))
	dp = m.Env.PyObject_VectorcallMethod(m, mo, b, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	Fn4827(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	if dp != 0 {
		p = dp
		goto bp
	}
	co = b0
	cp = 382
	goto k
dn:
	ms = m.Env.PyObject_GetAttr(m, k, gn)
	a = m.M
	am = ms
	goto do
ds:
	gt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gt {
		goto br
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gu
	if gu != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
br:
	mv = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[7])))
	gv = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gv {
		ds = dr
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = gv + 1
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[7])))
	ds = mx
dt:
	my = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[15])))
	mz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if gx == 0 {
		goto du
	}
	mA = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, p, gw)
	a = m.M
	c = mA
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	if c != 0 {
		goto dw
	}
	gy = 0
	t = gy
	u = l4
	q = b1
	v = H
	w = 387
	x = n
	y = l
	z = f
	A = gy
	B = ds
	C = e
	D = p
	goto a
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	b1 = 0
	bs = m.Env.PyObject_VectorcallMethod(m, mu, b, int32(-2147483645), b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	Fn4827(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	gq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gq {
		goto bs
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gr
	if gr != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if bs != 0 {
		goto ds
	}
	gs = b1
	goto dq
du:
	mB = m.Env.PyObject_GetAttr(m, p, gw)
	a = m.M
	c = mB
	goto dv
dw:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gz
	mC = m.G5
	mD = m.G24
	gA = m.G23
	dt = base.B2i32(f == gA)
	gB = dt | (base.B2i32(f == mD) | base.B2i32(f == mC))
	gC = l4
	gD = gz
	gE = H
	gF = ds
dx:
	h = gD
	i = gE
	j = gF
	d = gC
l:
	if gB != 0 {
		gH = dt
		goto bt
	}
	gG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gG {
		gH = gG
		goto bt
	}
	G = d
	I = i
	O = 390
	J = h
c:
	af = 0
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	nG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4827(m, nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	nH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4827(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	nI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4827(m, nI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	Fn4827(m, af)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4827(m, nJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	Fn4954(m, bC, b+28, b+32, b+36)
	a = m.M
	Fn4842(m, bC, b+60, b+64, b+72)
	a = m.M
	iU = 419
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[7])))
	iV = Fn4956(m, j, nL)
	a = m.M
	if iV < af {
		dQ = iU
		goto bu
	}
	if iV == 0 {
		goto au
	}
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[17])))
	nO = m.Env.PyObject_HasAttrWithError(m, l3, nN)
	a = m.M
	switch nO + 1 {
	case 0:
		dQ = iU
		goto bu
	case 1:
		goto au
	default:
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < iW {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = iW + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[17])))
	iX = 0
	bD = m.Env.PyObject_VectorcallMethod(m, nQ, b, int32(-2147483646), iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	Fn4827(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iX
	if bD != 0 {
		goto dz
	}
	dQ = 420
bu:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4843(m, bC, nR, nS, nT)
	a = m.M
	nU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4827(m, nU)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	nV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4827(m, nV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	nW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4827(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	t = c
	u = G
	q = af
	v = I
	w = dQ
	x = n
	y = l
	z = f
	A = J
	B = j
	C = e
	D = p
	goto a
bv:
	iO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iO {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iO + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	dO = 0
	iP = 419
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[7])))
	iQ = Fn4956(m, j, nz)
	a = m.M
	if iQ < dO {
		t = c
		u = d
		q = dO
		v = bz
		w = iP
		x = n
		y = l
		z = f
		A = bA
		B = j
		C = e
		D = p
		goto a
	}
	if iQ == 0 {
		goto av
	}
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[17])))
	nC = m.Env.PyObject_HasAttrWithError(m, l3, nB)
	a = m.M
	switch nC + 1 {
	case 0:
		t = c
		u = d
		q = dO
		v = bz
		w = iP
		x = n
		y = l
		z = f
		A = bA
		B = j
		C = e
		D = p
		goto a
	case 1:
		goto av
	default:
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < iR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = iR + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	dP = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[17])))
	bB = m.Env.PyObject_VectorcallMethod(m, nE, b, int32(-2147483646), dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	Fn4827(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dP
	if bB != 0 {
		goto dC
	}
	t = c
	u = d
	q = dP
	v = bz
	w = 420
	x = n
	y = l
	z = f
	A = bA
	B = j
	C = e
	D = p
	goto a
bw:
	iH = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cl = *(*int32)(unsafe.Add(a, uint32(iH)))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(iH))) = nx
	cm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cl == 0 {
		goto aw
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iI {
		goto aw
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iJ
	if iJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aw:
	if cn == 0 {
		goto ax
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iK {
		goto ax
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iL
	if iL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ax:
	if cm == 0 {
		goto ay
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iM {
		goto ay
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iN
	if iN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ay:
	bz = T
	bA = s
	goto bv
dD:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4843(m, ac, nu, nv, nw)
	a = m.M
	G = at
	I = T
	O = au
	J = av
	goto c
bt:
	if gH == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gI {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gI + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	mE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mF = m.G28
	if mE == mF {
		goto dF
	}
	b2 = -2147483647
	an = c
	aa = 0
	b3 = aB
az:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	N = Fn4847(m, an, b3, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	if aa == 0 {
		goto aA
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gN {
		goto aA
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gO
	if gO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gP {
		goto by
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gQ
	if gQ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
by:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gR
	gS = 390
	if N == gR {
		G = d
		I = i
		O = gS
		J = h
		goto c
	}
	mG = m.G23
	if N == mG {
		goto bz
	}
	mH = m.G24
	if N == mH {
		goto bz
	}
	mI = m.G5
	if N != mI {
		goto dG
	}
bz:
	mJ = m.G23
	gU = base.B2i32(N == mJ)
dH:
	gV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gV {
		goto bA
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gW
	if gW != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if gU != 0 {
		goto bx
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mL
	mM = m.G70
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	aO = Fn4847(m, mN, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	Fn4827(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	gX = 391
	if aO == b4 {
		G = d
		I = i
		O = gX
		J = h
		goto c
	}
	Fn4940(m, aO, 0)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gY {
		goto bB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gZ
	if gZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	G = d
	I = i
	O = gX
	J = h
	goto c
bx:
	if fU != 0 {
		g1 = base.B2i32(l5 == gA)
		goto bC
	}
	g0 = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if 0 <= g0 {
		g1 = g0
		goto bC
	}
	G = d
	I = i
	O = 392
	J = h
	goto c
dF:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gJ {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gJ + 1
dI:
	gK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gK {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gK + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	du = 2
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gL {
		b2 = du
		an = aN
		aa = aM
		b3 = b
		goto az
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gM
	if gM != 0 {
		b2 = du
		an = aN
		aa = aM
		b3 = b
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b2 = du
	an = aN
	aa = aM
	b3 = b
	goto az
dG:
	gT = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if gT < 0 {
		G = d
		I = i
		O = gS
		J = h
		goto c
	}
	gU = gT
	goto dH
bC:
	if g1 != 0 {
		goto dK
	}
	T = i
dL:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	dw = mR
dM:
	ao = *(*int32)(unsafe.Add(a, uint32(dw)))
	if ao == 0 {
		goto dN
	}
	mS = m.G5
	if ao != mS {
		goto dO
	}
dN:
	hh = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if hh != 0 {
		dw = hh
		goto dM
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	hk = dx
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hl {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hl + 1
dQ:
	mU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mV = m.G28
	if mU == mV {
		goto dR
	}
	b6 = -2147483645
	ad = 0
	ap = l1
	b7 = b | eh
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	s = Fn4847(m, ap, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if ad == 0 {
		goto aC
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hq {
		goto aC
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hr
	if hr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hs {
		goto bD
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ht
	if ht != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bD:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hu
	if s == hu {
		goto dS
	}
	if h == 0 {
		goto aD
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hv {
		goto aD
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hw
	if hw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mW = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[7])))
	if s == hx {
		goto bw
	}
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mX = m.G25
	if hy != mX {
		goto dT
	}
	mY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dM = mY & 1
bE:
	if dM != 0 {
		goto bw
	}
	ch = Fn4955(m, d, s, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	if ch != 0 {
		goto dU
	}
	at = d
	au = 415
	av = s
d:
	goto dD
dK:
	g2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g2 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g2 + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	ab = Fn4951(m, l5, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	g3 = 393
	if ab == 0 {
		G = d
		I = i
		O = g3
		J = h
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g4 = Fn4952(m, aP, ab)
	a = m.M
	if g4 < 0 {
		G = d
		I = i
		O = g3
		J = h
		goto c
	}
	if g4 == 0 {
		goto dW
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g5 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = g5 + 1
dX:
	mO = *(*int32)(unsafe.Add(a, uint32(ab)))
	g9 = b + 68
	dv = mO
dY:
	b5 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	if 1073741823 < dv {
		F = b5
		goto aE
	}
	ha = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ha
	if ha != 0 {
		F = b5
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	F = b5
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hb {
		goto bF
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hc
	if hc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bt + 1
	if bt == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	if bt != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hd {
		goto bG
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = he
	if he != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bG:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[7])))
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hf
	hg = Fn4953(m, F, mQ)
	a = m.M
	if hf <= hg {
		goto dZ
	}
	G = d
	I = F
	O = 394
	J = h
	goto c
dW:
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if !(g6 < 1073741824) {
		g7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = g7
		F = g7
		goto aE
	}
	g8 = g6 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g8
	g9 = b + 76
	dv = g8
	goto dY
dZ:
	if hg == 0 {
		T = F
		goto dL
	}
	bz = F
	bA = h
	goto bv
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	hi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hi {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = hi + 1
d0:
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	hj = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hj {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hj + 1
d1:
	mT = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	hk = mT
	goto dP
dR:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hm {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hm + 1
d2:
	hn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hn {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hn + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	dz = 4
	ho = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ho {
		b6 = dz
		ad = aQ
		ap = aR
		b7 = b
		goto aB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hp
	if hp != 0 {
		b6 = dz
		ad = aQ
		ap = aR
		b7 = b
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	b6 = dz
	ad = aQ
	ap = aR
	b7 = b
	goto aB
dS:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b8 == dA {
		goto aG
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hA {
		goto aG
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hB
	if hB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aG:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dB
	hC = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	m1 = m.G71
	if hC == dB {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(m1)))
	if aq == ae {
		goto aH
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(m2)+84))
	if hD&67108864 == 0 {
		goto d4
	}
	m3 = Fn4863(m, aq, ae)
	a = m.M
	dF = m3
bH:
	if dF == 0 {
		goto m
	}
aH:
	hI = m.G1
	Fn4841(m, hI+540, 397, hI+890)
	a = m.M
	Fn4842(m, ac, b+68, b+76, b+52)
	a = m.M
	if gB != 0 {
		hK = dt
		goto bI
	}
	hJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= hJ {
		hK = hJ
		goto bI
	}
	at = d
	au = 399
	av = h
	goto d
dT:
	mZ = m.G22
	if hy == mZ {
		om = *(*float64)(unsafe.Add(a, uint32(s)+8))
		dM = base.F64_eq(om, float64(0))
		goto bE
	}
	m0 = m.Env.PyObject_RichCompare(m, s, hx, int32(2))
	a = m.M
	hz = Fn4930(m, m0)
	a = m.M
	if 0 <= hz {
		dM = hz
		goto bE
	}
	at = d
	au = 413
	av = s
	goto d
m:
	nf = m.G55
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = Fn4840(m, ac, ng)
	a = m.M
	if nh != 0 {
		goto d5
	}
	at = d
	au = 397
	av = h
	goto d
d4:
	m4 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+84))
	if -1 < m5 {
		goto n
	}
	if -1 < hD {
		goto n
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if m6&1073741824 == 0 {
		goto n
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if m7&64 == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dC == 0 {
		goto d6
	}
	hE = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if hE < 1 {
		goto m
	}
	dD = dC + 16
	hF = hE
d7:
	m8 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if m8 == ae {
		goto aH
	}
	hG = hF + -1
	if hG == 0 {
		goto m
	}
	dD = dD + 4
	hF = hG
	goto d7
n:
	na = m.Env.PyErr_GivenExceptionMatches(m, aq, ae)
	a = m.M
	dF = na
	goto bH
d6:
	dE = aq
d8:
	if dE == 0 {
		goto d9
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dE)+128))
	if hH != ae {
		dE = hH
		goto d8
	}
	goto aH
d9:
	m9 = m.G20
	dF = base.B2i32(ae == m9)
	goto bH
bI:
	if hK != 0 {
		goto bJ
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hL {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hL + 1
ea:
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G28
	if nb == nc {
		goto eb
	}
	ar = c
	b9 = -2147483648
	bw = 0
	ca = aB
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	hQ = Fn4847(m, ar, ca, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hQ
	Fn4827(m, bw)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hR {
		bx = hQ
		goto ec
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hS
	if hS != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ed:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = nd
ec:
	if bx != 0 {
		goto ee
	}
	at = d
	au = 402
	av = h
	goto d
bJ:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hV = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hV {
		goto bK
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = hW
	if hW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hX = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hX {
		goto bL
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = hY
	if hY != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bL:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hZ
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cb == hZ {
		goto aJ
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h0 {
		goto aJ
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = h1
	if h1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aJ:
	h2 = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(h2)))
	ne = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(h2))) = ne
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cc == h3 {
		goto aK
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h4 {
		goto aK
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = h5
	if h5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aK:
	if ce == 0 {
		goto aL
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h6 {
		goto aL
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h7
	if h7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aL:
	if cd == 0 {
		i = T
		goto l
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < h8 {
		i = T
		goto l
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = h9
	if h9 != 0 {
		i = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	gC = d
	gD = h
	gE = T
	gF = j
	goto dx
eb:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hM {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hM + 1
ef:
	hN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hN {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = hN + 1
eg:
	dG = 1
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		ar = bu
		b9 = dG
		bw = bv
		ca = b
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hP
	if hP != 0 {
		ar = bu
		b9 = dG
		bw = bv
		ca = b
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bu
	b9 = dG
	bw = bv
	ca = b
	goto aI
ee:
	hT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hT {
		goto bM
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hU
	if hU != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto bJ
d5:
	ia = m.G1
	Fn4841(m, ia+540, 397, ia+890)
	a = m.M
	Fn4842(m, ac, b+52, b+76, b+68)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ib = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ib {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ib + 1
eh:
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[7])))
	ic = 0
	id = Fn4931(m, j, nj, ic)
	a = m.M
	if ic <= id {
		goto ei
	}
	cf = 405
aM:
	cg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ir
	nn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4827(m, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	Fn4954(m, cg, b+36, b+32, b+28)
	a = m.M
	Fn4842(m, cg, b+48, b+44, b+40)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < is {
		goto bN
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = it
	if it != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bN:
	no = *(*int32)(unsafe.Add(a, uint32(b)+36))
	np = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn4843(m, cg, no, np, nq)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4918(m, cg, nr, ns, nt)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	at = d
	au = cf
	av = h
	goto d
ei:
	if id == 0 {
		goto ej
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ie {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ie + 1
ek:
	nk = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	nl = m.G28
	if nk == nl {
		goto el
	}
	by = l2
	ik = -2147483647
	dL = 0
	il = aB
em:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	aS = Fn4847(m, by, il, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn4827(m, dL)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < im {
		goto bO
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = in
	if in != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bO:
	io = 410
	if aS == 0 {
		cf = io
		goto aM
	}
	Fn4940(m, aS, 0)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ip {
		goto bP
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iq
	if iq != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cf = io
	goto aM
ej:
	nm = m.G5
	Fn4940(m, as, nm)
	a = m.M
	cf = 411
	goto aM
el:
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ig {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = ig + 1
en:
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ih {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ih + 1
eo:
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ii {
		goto bQ
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ij
	if ij != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bQ:
	by = dJ
	ik = 2
	dL = dK
	il = b
	goto em
dU:
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iu {
		goto bR
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iv
	if iv != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dN = Fn4955(m, j, s, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	if dN == 0 {
		at = ch
		au = 416
		av = s
		goto d
	}
	iw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iw {
		goto bS
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ix
	if ix != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bS:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iy
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ci == iy {
		goto aN
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aN:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iB
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cj == iB {
		goto aO
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iC {
		goto aO
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iD
	if iD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aO:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iE
	ck = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ck == iE {
		goto aP
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iF {
		goto aP
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iG
	if iG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h = s
	i = T
	j = dN
	d = ch
	goto l
av:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a4 = c
	a5 = d
	d5 = nF
	a6 = bz
	a7 = n
	a8 = l
	a9 = f
	ba = bA
	bb = j
	bc = e
	bd = p
	goto aR
dC:
	iS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iS {
		goto bT
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iT
	if iT != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto av
au:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4843(m, bC, nX, nY, nZ)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4918(m, bC, n0, n1, n2)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	t = c
	u = G
	q = aw
	v = I
	w = O
	x = n
	y = l
	z = f
	A = J
	B = j
	C = e
	D = p
	goto a
dz:
	iY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iY {
		goto bU
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iZ
	if iZ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto au
cV:
	n6 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+84))
	if -1 < n7 {
		goto o
	}
	if -1 < jg {
		goto o
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if n8&1073741824 == 0 {
		goto o
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if n9&64 == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)+172))
	if dT == 0 {
		goto ep
	}
	jh = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if jh < 1 {
		bK = ct
		goto i
	}
	dU = dT + 16
	ji = jh
eq:
	oa = *(*int32)(unsafe.Add(a, uint32(dU)))
	if oa == ag {
		goto ag
	}
	jj = ji + -1
	if jj == 0 {
		bK = ct
		goto i
	}
	dU = dU + 4
	ji = jj
	goto eq
o:
	oc = m.Env.PyErr_GivenExceptionMatches(m, ax, ag)
	a = m.M
	dW = oc
	goto bc
ep:
	dV = ax
er:
	if dV == 0 {
		goto es
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dV)+128))
	if jk != ag {
		dV = jk
		goto er
	}
	goto ag
es:
	ob = m.G20
	dW = base.B2i32(ag == ob)
	goto bc
cY:
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jo {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = jo + 1
et:
	jp = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jp {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = jp + 1
eu:
	jq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jq {
		goto bV
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = jr
	if jr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bV:
	bG = dX
	aW = dY
	js = 2
	jt = b
	goto cZ
c1:
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < jD {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = jD + 1
ev:
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if bJ != 0 {
		goto ew
	}
	d0 = 0
bW:
	aX = d0
	aY = dZ
	d1 = U
	goto c2
ew:
	jE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jE {
		d0 = bJ
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jE + 1
	d0 = bJ
	goto bW
}
func Fn10542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, nV, b, fQ, eg, eh, fR, ei, fS, ej, fT, ek, nW, nX, fU, nY int32
	var fV, nZ, fW, el, fX, n0, fY, n1, fZ, em, n2, cW, n3, n4, n5, cX int32
	var f0, f1, cY, f2, f3, cZ, f4, en, eo, ep, f5, n6, f6, n7, f7, eq int32
	var n8, f8, n9, f9, k, j, J, ga, gb, gc, gd, ge, gf, oa, er, ob int32
	var bt, gg, bc, oc, gh, gi, gj, od, oe, of, c0, gk, gl, c1, gm, gn int32
	var gp, gq, og, oh, oi, gr, bd, oj, ok, bu, gs, gt, gu, gv, gw, bv int32
	var gx, gy, gz, ol, es, om, bw, gA, gB, on, oo, op, gC, et, gD, bx int32
	var ac, gE, oq, or, gF, gG, gH, c2, be, os, gI, by, ot, eu, c3, c4 int32
	var c5, gJ, c6, Q, bz, ev, w, aj, c, ou, ov, gK, ow, ew, gL, ex int32
	var gM, ey, gN, c7, ez, gO, ox, oy, oz, gP, gQ, gR, gS, gT, oA, eA int32
	var oB, bA, gU, gV, oC, oD, oE, gW, bf, oF, oG, bB, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, oH, eB, oI, bC, g5, g6, oJ, oK, oL, g7, R, g8 int32
	var oM, oN, g9, ha, hb, c8, oO, hc, bg, oP, c9, eC, da, db, hd, S int32
	var dc, bD, ad, ak, q, oQ, oR, he, oS, eD, hf, eE, hg, eF, hh, eG int32
	var hi, hj, oT, oU, oV, a1, hk, hl, bh, dd, hm, hn, ho, hp, oW, oX int32
	var de, hq, hr, hs, bi, ht, hu, i, g, oY, oZ, o0, o1, hv, hw, eH int32
	var o2, o3, l, hx, hy, hz, o4, bj, o5, o6, o7, hA, hB, o8, o9, hC int32
	var d, hD, hE, pa, pb, al, pc, a2, hF, pd, eI, pe, hG, pf, am, pg int32
	var ph, pi, pj, pk, df, hH, hI, pl, bE, eJ, hJ, eK, hK, hL, hM, hN int32
	var bF, hO, eL, eM, eN, pm, pn, eO, hP, po, pp, bG, hQ, pq, hR, hS int32
	var pr, ps, bH, hT, dg, hU, dh, ae, pt, di, hV, eP, pu, pv, ag, hW int32
	var eQ, hX, hY, hZ, h0, pw, px, py, pz, pA, h1, h2, pB, h3, h4, h5 int32
	var pC, dj, ah, h6, h7, pD, pE, ai, h8, eR, h9, ia, ib, pF, pG, pH int32
	var pI, pJ, ic, id, pK, ie, ig, ih, ii, eS, pL, eT, ij, eU, bI, pM int32
	var V, ik, il, pN, im, pO, pP, in, io, ip, pQ, iq, ir, dk, is, pR int32
	var it, pS, pT, eV, dl, dm, dn, iu, s, bJ, do, W, a3, pU, pV, iv int32
	var pW, eW, iw, eX, ix, iy, eY, eZ, iz, iA, pX, pY, e0, pZ, iB, iC int32
	var a4, af, p0, iD, iE, p1, p2, bk, iF, e1, iG, iH, iI, iJ, p3, p4 int32
	var p5, bl, e2, a5, e3, dp, iK, iL, iM, iN, iO, iP, iQ, aH, iR, iS int32
	var iT, iU, p6, e4, p7, bK, iV, iW, p8, p9, qa, qb, qc, iX, a6, iY int32
	var iZ, qd, i0, i1, i2, i3, i4, i5, i6, i7, h, f, e, i8, i9, ja int32
	var qe, qf, qg, qh, qi, qj, qk, ql, qm, X, qn, bL, qo, qp, e5, qq int32
	var qr, qs, qt, jb, an, jc, qu, qv, qw, qx, qy, e6, jd, je, jf, qz int32
	var qA, bM, jg, jh, qB, ji, qC, e7, qD, bN, jj, jk, qE, qF, qG, qH int32
	var e8, qI, qJ, qK, qL, qM, qN, qO, aI, qP, qQ, dq, e9, jl, jm, jn int32
	var jo, jp, bm, bO, jq, qR, qS, r, jr, js, jt, ju, jv, qT, jw, qU int32
	var qV, jx, jy, bP, jz, qW, jA, fa, jB, jC, bQ, qX, qY, qZ, q0, q1 int32
	var fb, q2, jD, jE, jF, q3, q4, q5, q6, bR, jG, fc, jH, jI, jJ, fd int32
	var bS, bT, jK, jL, q7, Y, jM, jN, jO, jP, q8, fe, ao, bU, jQ, q9 int32
	var ra, ff, jR, jS, jT, jU, jV, T, bn, rb, jW, rc, jX, rd, jY, jZ int32
	var re, rf, j0, rg, j1, rh, ri, j2, rj, rk, rl, j3, rm, j4, rn, ro int32
	var j5, rp, j6, rq, rr, rs, rt, bV, ru, dr, fg, j7, rv, j8, rw, rx int32
	var ry, rz, j9, rA, ka, rB, rC, kb, rD, rE, rF, ap, rG, kc, rH, rI int32
	var ds, fh, kd, ke, kf, kg, bW, kh, fi, ki, dt, kj, kk, kl, rJ, km int32
	var kn, n, x, rK, rL, rM, ko, rN, kp, rO, rP, kq, rQ, kr, rR, rS int32
	var a7, rT, ks, kt, rU, rV, t, rW, rX, ku, kv, kw, rY, rZ, kx, ky int32
	var du, kz, r0, kA, fj, kB, kC, bX, r1, r2, r3, r4, fk, kD, r5, r6 int32
	var kE, kF, r7, r8, r9, dv, kG, fl, kH, kI, kJ, fm, fn, fo, kK, kL int32
	var sa, sb, Z, kM, kN, fp, sc, fq, a8, bY, kO, kP, kQ, kR, sd, se int32
	var sf, sg, sh, si, sj, kS, kT, kU, kV, kW, fr, kX, kY, bo, bp, kZ int32
	var k0, sk, k1, sl, k2, sm, o, p, sn, so, k3, sp, sq, sr, k4, ss int32
	var k5, st, su, aJ, sv, sw, sx, k6, sy, u, k7, k8, k9, sz, sA, la int32
	var lb, bZ, lc, sB, ld, fs, le, lf, b0, sC, sD, sE, sF, sG, ft, lg int32
	var sH, lh, li, sI, sJ, sK, sL, b1, lj, fu, lk, ll, fv, lm, b2, b3 int32
	var ln, lo, sM, aa, lp, lq, sN, fw, aq, b4, lr, sO, sP, sQ, ls, lt int32
	var lu, lv, lw, b5, b6, lx, ly, sR, lz, sS, lA, sT, ar, as, lB, sU int32
	var fx, sV, b7, lC, lD, sW, sX, sY, fy, lE, lF, sZ, s0, s1, s2, s3 int32
	var aK, s4, s5, dw, fz, lG, lH, lI, lJ, b8, bq, lK, lL, dx, lM, lN int32
	var lO, lP, lQ, lR, a9, lS, lT, lU, lV, lW, lX, lY, lZ, l4, s6, dy int32
	var dz, dA, l5, fA, l6, l7, s7, s8, fB, fC, fD, dB, U, ab, l8, l9 int32
	var ma, dC, mb, s9, mc, md, me, mf, mg, mh, mi, mj, mk, ta, tb, tc int32
	var dD, dE, dF, dG, dH, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv int32
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL int32
	var mM, mN, mO, mP, mQ, b9, ca, cb, cc, cd, ce, cf, cg, fE, fF, fG int32
	var fH, fI, fJ, ch, fK, dI, mR, dJ, mS, mT, K, L, v, N, O, P int32
	var dK, mU, mV, mW, mX, dL, aL, br, dM, mY, mZ, m0, m1, td, te, ci int32
	var m2, m3, fL, fM, fN, fO, fP, cj, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, ck, cl, cm, cn, co, cp, cq, cr, cs, ba, ct, cu, cv, cw, nd int32
	var ne, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aM int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, nf, ng int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, nh, ni, d1, d2, d3, d4 int32
	var bb, d5, d6, d7, d8, d9, ea, eb, nj, nk, nl, nm, nn, no, np, nq int32
	var nr, ns, nt, nu, nv, y, z, A, B, C, D, E, F, G, H, I int32
	var nw, cK, cL, cM, a0, cN, cO, cP, cQ, cR, cS, ec, nx, ny, nz, nA int32
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, ed, nP int32
	var nQ, ee, nR, nS, ef, nT, nU, cT, cU int32
	var tf, tg int64
	var bs float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = n5, oc, of, qi, qN, q0, q5, r4, r9, sF, sK, s1, tc
	cV = 0
	nV = m.G0
	b = nV - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	fQ = m.G1
	tf = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tg
	if l3 == cV {
		goto ak
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eg < 0 {
		goto B
	}
	if eg == 0 {
		goto ak
	}
	switch l2 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto b7
	default:
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 8758
	oc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto b9
	}
	gh = bc + 4913
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	if l2 < 1 {
		goto cb
	}
	gi = 3
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gi
	if l2 < 1 {
		goto cd
	}
	gj = bc + 21592
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gj
	od = m.G15
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, bc+102398, b)
	a = m.M
i:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if c0 == 0 {
		goto C
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gk {
		goto C
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = gl
	if gl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c1 == 0 {
		goto D
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gm {
		goto D
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = gn
	if gn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
D:
	gp = m.G1
	Fn10340(m, gp+8745, 593, gp+2409)
	a = m.M
	cT = 0
	cU = b
j:
	m.G0 = cU + 272
	return cT
ao:
	if cK == 0 {
		goto E
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nx {
		goto E
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ny
	if ny != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
E:
	if cS == 0 {
		goto F
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nz {
		goto F
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nA
	if nA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
F:
	if cR == 0 {
		goto G
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nB {
		goto G
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nC
	if nC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
G:
	if cO == 0 {
		goto H
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nD {
		goto H
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nE
	if nE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
H:
	if cQ == 0 {
		goto I
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < nF {
		goto I
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nG
	if nG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
I:
	if cN == 0 {
		goto J
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nH {
		goto J
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nI
	if nI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
J:
	if cL == 0 {
		goto K
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nJ {
		goto K
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = nK
	if nK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
K:
	if cP == 0 {
		goto L
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nL {
		goto L
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nM
	if nM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
L:
	nN = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nN {
		goto ap
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = nO
	if nO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(a0)+248))
	if ed == 0 {
		goto M
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < nP {
		goto M
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = nQ
	if nQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
M:
	ee = *(*int32)(unsafe.Add(a, uint32(a0)+252))
	if ee == 0 {
		goto N
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < nR {
		goto N
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = nS
	if nS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
N:
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+256))
	if ef == 0 {
		cT = cM
		cU = a0
		goto j
	}
	nT = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nT {
		cT = cM
		cU = a0
		goto j
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nU
	if nU != 0 {
		cT = cM
		cU = a0
		goto j
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	cT = cM
	cU = a0
	goto j
a:
	nw = m.G1
	Fn10340(m, nw+8745, F, nw+2409)
	a = m.M
	cK = y
	cL = z
	cM = 0
	a0 = A
	cN = B
	cO = C
	cP = D
	cQ = E
	cR = G
	cS = H
	ec = I
	goto ao
aq:
	y = nl
	z = nm
	A = nn
	B = np
	C = nq
	D = nr
	E = ns
	F = nt
	G = nu
	H = nv
	I = no
	goto a
k:
	if bb == 0 {
		goto O
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nj {
		goto O
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nk
	if nk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
O:
	nl = d1
	nm = d2
	nn = d3
	no = d4
	np = eb
	nq = ea
	nr = d5
	ns = d6
	nt = d7
	nu = d9
	nv = d8
	goto aq
f:
	nh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nh {
		d1 = aN
		d2 = aO
		d3 = aP
		d4 = aQ
		bb = aS
		d5 = aT
		d6 = aU
		d7 = aV
		d8 = aW
		d9 = aX
		ea = aY
		eb = aZ
		goto k
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ni
	if ni != 0 {
		d1 = aN
		d2 = aO
		d3 = aP
		d4 = aQ
		bb = aS
		d5 = aT
		d6 = aU
		d7 = aV
		d8 = aW
		d9 = aX
		ea = aY
		eb = aZ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d1 = aN
	d2 = aO
	d3 = aP
	d4 = aQ
	bb = aS
	d5 = aT
	d6 = aU
	d7 = aV
	d8 = aW
	d9 = aX
	ea = aY
	eb = aZ
	goto k
l:
	if cB == 0 {
		d1 = cx
		d2 = cy
		d3 = cz
		d4 = cA
		bb = cC
		d5 = cD
		d6 = cE
		d7 = cF
		d8 = cG
		d9 = cH
		ea = cI
		eb = cJ
		goto k
	}
	aN = cx
	aO = cy
	aP = cz
	aQ = cA
	aR = cB
	aS = cC
	aT = cD
	aU = cE
	aV = cF
	aW = cG
	aX = cH
	aY = cI
	aZ = cJ
	goto f
e:
	nf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nf {
		cx = at
		cy = au
		cz = aw
		cA = ax
		cB = ay
		cC = az
		cD = aA
		cE = aB
		cF = aC
		cG = aD
		cH = aE
		cI = aF
		cJ = aG
		goto l
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ng
	if ng != 0 {
		cx = at
		cy = au
		cz = aw
		cA = ax
		cB = ay
		cC = az
		cD = aA
		cE = aB
		cF = aC
		cG = aD
		cH = aE
		cI = aF
		cJ = aG
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	cx = at
	cy = au
	cz = aw
	cA = ax
	cB = ay
	cC = az
	cD = aA
	cE = aB
	cF = aC
	cG = aD
	cH = aE
	cI = aF
	cJ = aG
	goto l
ar:
	aM = 0
	at = aM
	au = J
	av = J
	aw = b
	ax = k
	ay = aM
	az = aM
	aA = j
	aB = aM
	aC = 596
	aD = aM
	aE = aM
	aF = aM
	aG = aM
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bd
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = J
	bu = m.Env.PyObject_VectorcallMethod(m, ok, b+224, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bu
	gs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gs {
		goto as
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gt
	if gt != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	gu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gu {
		goto at
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gv
	if gv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
at:
	gw = 0
	if bu != 0 {
		goto cf
	}
	bv = 0
	y = bv
	z = J
	A = b
	B = bv
	C = bv
	D = j
	E = gw
	F = 596
	G = bv
	H = bv
	I = k
	goto a
cg:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto ch
	}
	og = m.G17
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_GivenExceptionMatches(m, gq, oh)
	a = m.M
	if oi == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	gr = Fn10347(m, er)
	a = m.M
	if gr == 0 {
		goto ar
	}
	bd = gr
	goto P
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gb {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gb + 1
ci:
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gc + 1
cj:
	gd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gd {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gd + 1
ck:
	ge = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ge {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ge + 1
cl:
	gf = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[22])))
	er = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[23])))
	ob = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, oa, er, ob)
	a = m.M
	if bt == 0 {
		goto cg
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gg {
		bd = bt
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gg + 1
	bd = bt
	goto P
ak:
	switch l2 + -1 {
	case 0:
		en = cV
		eo = 0
		goto au
	case 1:
		f3 = cV
		goto av
	case 2:
		goto cm
	default:
		goto b8
	}
B:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cX == 0 {
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < f0 {
		goto i
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = f1
	if f1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto i
al:
	ek = 0
	nW = m.G1
	nX = Fn10470(m, l3, l1+l2<<2, b+224, ek, b+248, l2, eg, nW+8758, ek)
	a = m.M
	if nX < ek {
		goto B
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if fU != 0 {
		el = fU
		goto cn
	}
	nY = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < fV {
		goto co
	}
	nZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(nZ))) = fV + 1
co:
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fW
	el = fW
cn:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if fX != 0 {
		em = fX
		goto cp
	}
	n0 = m.G23
	fY = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < fY {
		goto cq
	}
	n1 = m.G23
	*(*int32)(unsafe.Add(a, uint32(n1))) = fY + 1
cq:
	fZ = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fZ
	em = fZ
cp:
	if l2 != 0 {
		k = em
		j = el
		goto m
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if n2 != 0 {
		k = em
		j = el
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW + 8758
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW + 102944
	n3 = m.G15
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, cW+102398, b+192)
	a = m.M
	goto B
am:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	fT = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < fT {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = fT + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ej
	goto al
an:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < fS {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = fS + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ei
	goto am
b7:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < fR {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = fR + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eh
	goto an
au:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < f5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = f5 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ep
	if eo != 0 {
		eq = eo
		goto cv
	}
	n6 = m.G5
	f6 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < f6 {
		goto cw
	}
	n7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n7))) = f6 + 1
cw:
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f7
	eq = f7
cv:
	if en != 0 {
		k = en
		j = eq
		goto m
	}
	n8 = m.G23
	f8 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < f8 {
		goto cx
	}
	n9 = m.G23
	*(*int32)(unsafe.Add(a, uint32(n9))) = f8 + 1
cx:
	f9 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f9
	k = f9
	j = eq
	goto m
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f4 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f4 + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cZ
	en = f3
	eo = cZ
	goto au
cm:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < f2 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = f2 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cY
	f3 = cY
	goto av
b9:
	gh = bc + 5666
	goto ca
cb:
	gi = 1
	goto cc
cd:
	gj = bc + 102944
	goto ce
cf:
	gx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gx {
		goto aw
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gy
	if gy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	gz = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[22])))
	es = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[24])))
	om = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ol, es, om)
	a = m.M
	if bw == 0 {
		goto cA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gA {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gA + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bw
	ac = bw
cC:
	gE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oq = m.G12
	if gE == oq {
		goto cD
	}
	or = m.G29
	if gE != or {
		goto cE
	}
cD:
	gF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gF <= 1073741823 {
		goto cF
	}
	c6 = 0
	Q = ac
	bz = 0
Q:
	ev = b + 228
	w = 0
	aj = c6
	c = bu
R:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if bz != 0 {
		goto cG
	}
	ou = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ov = m.G12
	gK = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ou != ov {
		goto cH
	}
	if gK <= aj {
		goto n
	}
	ow = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ow+aj<<2)))
	gL = *(*int32)(unsafe.Add(a, uint32(ew)))
	if gL < 1073741824 {
		ey = ew
		gN = gL
		goto ax
	}
	c7 = ew
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c7
	br = c7
	dM = aj + 1
cI:
	if w == 0 {
		goto S
	}
	mY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mY {
		goto S
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mZ
	if mZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	m0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = m0 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = br
	m1 = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = td
	te = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	ci = m.Env.PyObject_VectorcallMethod(m, te, b+224, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ci
	m2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m2 {
		goto az
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m3
	if m3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if ci != 0 {
		goto cK
	}
	fL = br
	fM = Q
	fN = j
	fO = 598
	fP = 0
aA:
	cj = 0
	aN = fL
	aO = c
	aP = b
	aQ = k
	aR = fM
	aS = cj
	aT = fN
	aU = cj
	aV = fO
	aW = fP
	aX = cj
	aY = cj
	aZ = cj
	goto f
cA:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto aB
	}
	on = m.G17
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, gB, oo)
	a = m.M
	if op != 0 {
		goto cL
	}
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gC
	gD = gC
cM:
	bx = 0
	y = bx
	z = bu
	A = b
	B = bx
	C = bx
	D = j
	E = gD
	F = 597
	G = bx
	H = bx
	I = k
	goto a
aB:
	et = Fn10347(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = et
	if et != 0 {
		ac = et
		goto cC
	}
	gD = gw
	goto cM
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
T:
	if dP == 0 {
		cx = dN
		cy = dO
		cz = dQ
		cA = dR
		cB = dS
		cC = dT
		cD = dU
		cE = dV
		cF = dW
		cG = dX
		cH = dY
		cI = dZ
		cJ = d0
		goto l
	}
	at = dN
	au = dO
	av = dP
	aw = dQ
	ax = dR
	ay = dS
	az = dT
	aA = dU
	aB = dV
	aC = dW
	aD = dX
	aE = dY
	aF = dZ
	aG = d0
	goto e
g:
	nd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nd {
		goto aC
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ne
	if ne != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aC:
	dN = ck
	dO = cl
	dP = cr
	dQ = b
	dR = cm
	dS = ct
	dT = cn
	dU = co
	dV = cp
	dW = cq
	dX = cs
	dY = cu
	dZ = cv
	d0 = cw
	goto T
aD:
	nc = 0
	ck = 0
	cl = bu
	cm = k
	cn = nc
	co = j
	cp = nc
	cq = 597
	cr = m6
	cs = m7
	ba = ac
	ct = m8
	cu = m9
	cv = na
	cw = nb
	goto g
aE:
	if 1073741823 < eu {
		c6 = c3
		Q = c4
		bz = c5
		goto Q
	}
	gJ = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gJ
	if gJ != 0 {
		c6 = c3
		Q = c4
		bz = c5
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	c6 = c3
	Q = c4
	bz = c5
	goto Q
cE:
	c2 = m.Env.PyObject_GetIter(m, ac)
	a = m.M
	if c2 != 0 {
		goto cN
	}
	be = 0
	m6 = be
	m7 = be
	m8 = be
	m9 = be
	na = be
	nb = be
	goto aD
cF:
	gG = gF + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gG
	gH = 0
	eu = gG
	c3 = gH
	c4 = ac
	c5 = gH
	goto aE
cN:
	os = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(os)+112))
	if gI == 0 {
		by = 0
		m6 = by
		m7 = by
		m8 = c2
		m9 = by
		na = by
		nb = by
		goto aD
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ac)))
	eu = ot
	c3 = -1
	c4 = c2
	c5 = gI
	goto aE
cK:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m4 {
		w = br
		aj = dM
		c = ci
		goto R
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m5
	if m5 != 0 {
		w = br
		aj = dM
		c = ci
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = br
	aj = dM
	c = ci
	goto R
n:
	gP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gP {
		goto aF
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gQ
	if gQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	gR = m.G5
	if j != gR {
		goto cO
	}
	i = w
	g = gR
U:
	oY = m.G23
	if k == oY {
		goto aG
	}
	oZ = m.G24
	if k == oZ {
		goto aG
	}
	o0 = m.G5
	if k != o0 {
		goto cP
	}
aG:
	o1 = m.G23
	eH = base.B2i32(k == o1)
cQ:
	o2 = m.G24
	o3 = m.G23
	if eH != 0 {
		goto cR
	}
	l = o2
cS:
	hx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hx {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = hx + 1
cT:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		goto aH
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	o4 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < bj {
		goto V
	}
	o5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o5))) = bj + 1
	if bj == 1073741823 {
		goto V
	}
	o6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o6))) = bj + 2
	if 1073741821 < bj {
		goto V
	}
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o7))) = bj + 3
V:
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hA {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hA + 1
cU:
	hB = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	hC = 0
	d = m.Env.PyObject_VectorcallMethod(m, o9, b+224, int32(-2147483646), hC)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hD {
		goto aI
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hE
	if hE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	pa = m.G5
	if d != 0 {
		goto cV
	}
	K = c
	L = hC
	v = pa
	N = g
	O = 0
	P = 606
c:
	y = i
	z = K
	A = b
	B = L
	C = v
	D = N
	E = O
	F = P
	G = v
	H = v
	I = l
	goto a
cG:
	ez = m.T0[bz].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ez
	if ez != 0 {
		br = ez
		dM = aj
		goto cI
	}
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto n
	}
	ox = m.G30
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = Fn10362(m, gO, oy)
	a = m.M
	if oz != 0 {
		goto cW
	}
	fL = w
	fM = Q
	fN = j
	fO = 597
	fP = 0
	goto aA
ax:
	*(*int32)(unsafe.Add(a, uint32(ey))) = gN + 1
	c7 = ey
	goto ay
cH:
	if gK <= aj {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Q+16+aj<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < gM {
		c7 = ex
		goto ay
	}
	ey = ex
	gN = gM
	goto ax
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aJ:
	aL = 0
	ck = w
	cl = c
	cm = k
	cn = aL
	co = j
	cp = aL
	cq = 600
	cr = aL
	cs = aL
	ba = j
	ct = aL
	cu = aL
	cv = aL
	cw = aL
	goto g
aK:
	dL = 0
	nl = mU
	nm = c
	nn = b
	no = k
	np = dL
	nq = dL
	nr = mV
	ns = mW
	nt = mX
	nu = dL
	nv = dL
	goto aq
aL:
	dK = 0
	y = w
	z = c
	A = b
	B = dK
	C = dK
	D = bB
	E = g1
	F = 601
	G = dK
	H = dK
	I = k
	goto a
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = j
	gS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gS {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gS + 1
cX:
	gT = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[22])))
	eA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[23])))
	oB = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oA, eA, oB)
	a = m.M
	if bA == 0 {
		goto cY
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gU {
		bf = bA
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gU + 1
	bf = bA
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bf
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	bB = m.Env.PyObject_VectorcallMethod(m, oG, b+224, int32(-2147483646), int32(0))
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gX {
		goto aN
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gY
	if gY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gZ {
		goto aO
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g0
	if g0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aO:
	g1 = 0
	if bB != 0 {
		goto cZ
	}
	mU = w
	mV = j
	mW = g1
	mX = 600
	goto aK
cY:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto c0
	}
	oC = m.G17
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_GivenExceptionMatches(m, gV, oD)
	a = m.M
	if oE == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	gW = Fn10347(m, eA)
	a = m.M
	if gW == 0 {
		goto aJ
	}
	bf = gW
	goto aM
cZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g2 {
		goto aP
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g3
	if g3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	g4 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[22])))
	eB = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[24])))
	oI = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, oH, eB, oI)
	a = m.M
	if bC == 0 {
		goto c1
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		R = bC
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = g5 + 1
	R = bC
aQ:
	g8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oM = m.G12
	if g8 == oM {
		goto c2
	}
	oN = m.G29
	if g8 != oN {
		goto c3
	}
c2:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if g9 <= 1073741823 {
		goto c4
	}
	S = R
	dc = 0
	bD = 0
W:
	ad = w
	ak = dc
	q = bB
X:
	if bD != 0 {
		goto c5
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oR = m.G12
	he = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if oQ != oR {
		goto c6
	}
	if he <= ak {
		goto o
	}
	oS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(oS+ak<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if hf < 1073741824 {
		eF = eD
		hh = hf
		goto aR
	}
	eG = eD
aS:
	bh = eG
	dd = ak + 1
c7:
	if ad == 0 {
		goto Y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hm {
		goto Y
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hn
	if hn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	ho = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ho {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ho + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bh
	hp = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
	de = m.Env.PyObject_VectorcallMethod(m, oX, b+224, int32(-2147483645), int32(0))
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hq {
		goto aT
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hr
	if hr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aT:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hs
	if de != 0 {
		goto c9
	}
	bi = 0
	at = bh
	au = c
	av = S
	aw = b
	ax = k
	ay = bi
	az = bi
	aA = q
	aB = hs
	aC = 602
	aD = bi
	aE = bi
	aF = bi
	aG = bi
	goto e
c1:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto da
	}
	oJ = m.G17
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, g6, oK)
	a = m.M
	if oL == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	g7 = Fn10347(m, eB)
	a = m.M
	if g7 == 0 {
		goto aL
	}
	R = g7
	goto aQ
aU:
	if 1073741823 < eC {
		S = c9
		dc = da
		bD = db
		goto W
	}
	hd = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hd
	if hd != 0 {
		S = c9
		dc = da
		bD = db
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = c9
	dc = da
	bD = db
	goto W
c3:
	c8 = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if c8 != 0 {
		goto db
	}
	fL = w
	fM = R
	fN = bB
	fO = 601
	fP = 0
	goto aA
c4:
	ha = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = ha
	hb = 0
	c9 = R
	eC = ha
	da = hb
	db = hb
	goto aU
db:
	oO = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(oO)+112))
	if hc == 0 {
		bg = 0
		at = w
		au = c
		av = c8
		aw = b
		ax = k
		ay = R
		az = bg
		aA = bB
		aB = bg
		aC = 601
		aD = bg
		aE = bg
		aF = bg
		aG = bg
		goto e
	}
	oP = *(*int32)(unsafe.Add(a, uint32(R)))
	c9 = c8
	eC = oP
	da = -1
	db = hc
	goto aU
o:
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		i = ad
		g = q
		goto U
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hl
	if hl != 0 {
		i = ad
		g = q
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = ad
	g = q
	goto U
c5:
	hi = m.T0[bD].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if hi != 0 {
		bh = hi
		dd = ak
		goto c7
	}
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto o
	}
	oT = m.G30
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = Fn10362(m, hj, oU)
	a = m.M
	if oV != 0 {
		goto dc
	}
	a1 = 0
	at = ad
	au = c
	av = S
	aw = b
	ax = k
	ay = a1
	az = a1
	aA = q
	aB = a1
	aC = 601
	aD = a1
	aE = a1
	aF = a1
	aG = a1
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(eF))) = hh + 1
	eG = eF
	goto aS
c6:
	if he <= ak {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(S+16+ak<<2)))
	hg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hg {
		eG = eE
		goto aS
	}
	eF = eE
	hh = hg
	goto aR
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
c9:
	ht = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ht {
		ad = bh
		ak = dd
		q = de
		goto X
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hu
	if hu != 0 {
		ad = bh
		ak = dd
		q = de
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ad = bh
	ak = dd
	q = de
	goto X
cP:
	hv = 0
	hw = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if hv <= hw {
		eH = hw
		goto cQ
	}
	mU = i
	mV = g
	mW = hv
	mX = 604
	goto aK
cR:
	l = o3
	goto cS
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	pb = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[30])))
	pc = m.G5
	if al == pc {
		goto aV
	}
	a2 = 0
	if d == al {
		h = c
		f = a2
		e = g
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pd = m.G22
	if hF != pd {
		goto dd
	}
	bs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if 15 < uint32(eI) {
		goto de
	}
	pe = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if base.F64_gt(bs, base.F64_convert_i32_s(pe*(1-eI&3))) == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
p:
	dh = 0
	ae = Fn10494(m, c, dh, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ae
	pt = m.G5
	di = 607
	if ae == dh {
		K = c
		L = dh
		v = pt
		N = g
		O = d
		P = di
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hV {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hV + 1
df:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eP
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ae
	ag = m.Env.PyObject_VectorcallMethod(m, pv, b+224, int32(-2147483647), eP)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hW {
		goto Z
	}
	eQ = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		hY = eQ
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hX {
		goto Z
	}
	hY = hX
dg:
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hZ
	if hZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h0
	pw = m.G5
	if ag == h0 {
		K = c
		L = eP
		v = pw
		N = g
		O = d
		P = di
		goto c
	}
	px = m.G23
	if ag == px {
		goto aW
	}
	py = m.G24
	if ag == py {
		goto aW
	}
	pz = m.G5
	if ag != pz {
		goto dh
	}
aW:
	pA = m.G23
	h3 = base.B2i32(ag == pA)
di:
	h4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h4 {
		goto aX
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h5
	if h5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aX:
	if h3 != 0 {
		goto dj
	}
	h = c
	f = 0
	e = g
b:
	i8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+56))
	if i9 == 0 {
		goto dk
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	if ja != 0 {
		goto dl
	}
dk:
	qe = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qe
	qf = m.G1
	qg = m.G15
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_Format(m, qh, qf+60018, b+32)
	a = m.M
	qj = m.G5
	K = h
	L = f
	v = qj
	N = e
	O = d
	P = 613
	goto c
aY:
	mT = 0
	dN = i
	dO = c
	dP = mR
	dQ = b
	dR = l
	dS = mT
	dT = mT
	dU = g
	dV = d
	dW = 607
	dX = dJ
	dY = dJ
	dZ = dJ
	d0 = mS
	goto T
aZ:
	aN = i
	aO = c
	aP = b
	aQ = l
	aR = s
	aS = 0
	aT = g
	aU = d
	aV = 609
	aW = dI
	aX = dI
	aY = dI
	aZ = aH
	goto f
aa:
	at = i
	au = fE
	av = fF
	aw = b
	ax = l
	ay = fG
	az = fH
	aA = fI
	aB = d
	aC = fJ
	aD = ch
	aE = ch
	aF = ch
	aG = fK
	goto e
h:
	fE = b9
	fF = ca
	fG = cc
	fH = cd
	fI = ce
	fJ = cf
	ch = cg
	fK = cb
	goto aa
a0:
	b9 = h
	ca = mN
	cb = f
	cc = 0
	cd = mO
	ce = e
	cf = mP
	cg = mQ
	goto h
a1:
	K = h
	L = f
	v = mM
	N = e
	O = d
	P = 614
	goto c
a2:
	ck = i
	cl = mB
	cm = mC
	cn = 0
	co = mD
	cp = d
	cq = mE
	cr = mF
	cs = mG
	ba = mH
	ct = mI
	cu = mJ
	cv = mK
	cw = mL
	goto g
a3:
	mB = mt
	mC = mu
	mD = e
	mE = mv
	mF = mw
	mG = mx
	mH = my
	mI = 0
	mJ = mz
	mK = mA
	mL = f
	goto a2
a4:
	mt = mm
	mu = l
	mv = mo
	mw = mp
	mx = mq
	my = mr
	mz = ms
	mA = mn
	goto a3
ab:
	ml = m.G5
	if dH != 0 {
		goto dm
	}
	y = i
	z = dD
	A = b
	B = f
	C = dE
	D = e
	E = d
	F = dF
	G = ml
	H = dG
	I = l
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mi
	mj = m.G1
	if me != 0 {
		goto dn
	}
	mk = 102944
do:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mj + mk
	ta = m.G35
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, mj+44210, b+80)
	a = m.M
	dD = mc
	dE = md
	dF = mf
	dG = mg
	dH = mh
	goto ab
a6:
	l9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < l9 {
		goto a7
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ma
	if ma != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	dC = m.G5
	mb = 614
	s9 = Fn10502(m)
	a = m.M
	if s9 == 0 {
		goto dp
	}
	dD = h
	dE = dC
	dF = mb
	dG = dC
	dH = ao
	goto ab
d:
	y = i
	z = bn
	A = b
	B = f
	C = U
	D = e
	E = d
	F = ab
	G = U
	H = T
	I = l
	goto a
a8:
	rK = m.G5
	if eH != 0 {
		goto dq
	}
	o = x
	p = rK
q:
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[32])))
	k3 = m.Env.PySequence_Contains(m, o, so)
	a = m.M
	sp = m.G5
	if 0 <= k3 {
		goto dr
	}
	y = i
	z = o
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 622
	G = sp
	H = n
	I = l
	goto a
a9:
	qP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	qQ = m.G28
	if qP == qQ {
		goto ds
	}
	jp = -2147483646
	bm = 0
	bO = aI
	jq = ev
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bm
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = qS
	r = Fn10330(m, bO, jq, jp)
	a = m.M
	if bm == 0 {
		goto ac
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jr {
		goto ac
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = js
	if js != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	jt = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jt {
		goto ba
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ju
	if ju != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ba:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jv
	qT = m.G5
	if r == jv {
		mM = qT
		goto a1
	}
	jw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qU = m.G29
	if jw == qU {
		goto du
	}
	qV = m.G12
	if jw != qV {
		goto dv
	}
	jx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jx != 2 {
		bQ = jx
		goto bb
	}
	jy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jz {
		jA = jy
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jz + 1
	qW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jA = qW
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bP
	fa = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(fa)))
	if jB <= 1073741823 {
		jI = jB
		jJ = bP
		fd = fa
		goto bc
	}
	bS = bP
	bT = fa
bd:
	jK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jK {
		T = bS
		bn = bT
		goto r
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jL
	if jL == 0 {
		jT = r
		jU = bS
		jV = bT
		goto be
	}
	T = bS
	bn = bT
r:
	rb = m.G5
	jW = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < jW {
		goto bf
	}
	rc = m.G5
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = jX
	if jX != 0 {
		goto bf
	}
	rd = m.G5
	m.Env.X_Py_Dealloc(m, rd)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jY {
		goto bg
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jZ
	if jZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bg:
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[34])))
	j0 = m.Env.PySequence_Contains(m, T, rf)
	a = m.M
	rg = m.G5
	j1 = 615
	if j0 < 0 {
		U = rg
		ab = j1
		goto d
	}
	if j0 != 1 {
		goto dx
	}
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[35])))
	j2 = m.Env.PySequence_Contains(m, T, ri)
	a = m.M
	rj = m.G5
	if j2 < 0 {
		U = rj
		ab = j1
		goto d
	}
	if j2 == 0 {
		goto dy
	}
dx:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[35])))
	j3 = m.Env.PySequence_Contains(m, T, rl)
	a = m.M
	rm = m.G5
	j4 = 616
	if j3 < 0 {
		U = rm
		ab = j4
		goto d
	}
	if j3 != 1 {
		goto bh
	}
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[34])))
	j5 = m.Env.PySequence_Contains(m, T, ro)
	a = m.M
	rp = m.G5
	if j5 < 0 {
		U = rp
		ab = j4
		goto d
	}
	if j5 != 0 {
		goto bh
	}
dy:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j6
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = rr
	rs = m.G35
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	bV = Fn10330(m, rt, b+228, -2147483647)
	a = m.M
	ru = m.G5
	dr = 617
	if bV == j6 {
		U = ru
		ab = dr
		goto d
	}
	fg = 0
	Fn10373(m, bV, fg, fg, fg)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	rv = m.G5
	if 1073741823 < j7 {
		U = rv
		ab = dr
		goto d
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j8
	rw = m.G5
	if j8 != 0 {
		U = rw
		ab = dr
		goto d
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	rx = m.G5
	U = rx
	ab = dr
	goto d
bi:
	qJ = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = qJ
	qK = m.G1
	qL = m.G15
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_Format(m, qM, qK+60018, b+176)
	a = m.M
	qO = m.G5
	K = c
	L = 0
	v = qO
	N = g
	O = d
	P = 608
	goto c
bj:
	if hU != 0 {
		goto p
	}
	h = c
	f = 0
	e = g
	goto b
s:
	hU = base.B2i32(0 < dg)
	goto bj
ad:
	if bH == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
	if bE&2 != 0 {
		goto dz
	}
	hT = bH
dA:
	dg = hT
	goto s
dB:
	pr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bH = pr - ps
	goto ad
bk:
	K = c
	L = hR
	v = hS
	N = g
	O = d
	P = 607
	goto c
t:
	hQ = 0
	pq = m.G5
	if hQ <= bG {
		hU = bG
		goto bj
	}
	hR = hQ
	hS = pq
	goto bk
aV:
	po = m.Env.PyObject_RichCompare(m, d, al, int32(4))
	a = m.M
	pp = Fn10484(m, po)
	a = m.M
	bG = pp
	goto t
dd:
	pl = m.G25
	if hF != pl {
		goto aV
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if bE != eJ {
		goto dC
	}
	bF = int32(uint32(bE) >> 3)
dD:
	if bF == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
	if bF == 1 {
		goto dB
	}
	hO = bF<<2 + 8
	eL = bF
	eM = d + hO
	eN = al + hO
dE:
	pm = *(*int32)(unsafe.Add(a, uint32(eM)))
	pn = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = pm - pn
	if uint32(eL) < 2 {
		bH = eO
		goto ad
	}
	hP = -4
	if eO == 0 {
		eL = eL + -1
		eM = eM + hP
		eN = eN + hP
		goto dE
	}
	bH = eO
	goto ad
de:
	if uint64(base.I64_reinterpret_f64(bs)<<1) < 18437736874454810624 {
		goto dF
	}
	if base.F64_gt(bs, float64(0)) != 0 {
		goto p
	}
	h = c
	f = a2
	e = g
	goto b
dF:
	hG = eI & 3
	if base.F64_ge(bs, float64(0)) == 0 {
		goto dG
	}
	if 1 < uint32(hG) {
		goto p
	}
	if base.F64_lt(bs, float64(1.073741824e+09)) != 0 {
		h = c
		f = a2
		e = g
		goto b
	}
dH:
	pf = m.G5
	am = m.Env.PyObject_RichCompare(m, d, al, int32(4))
	a = m.M
	if am != 0 {
		goto dI
	}
	hR = 0
	hS = pf
	goto bk
dG:
	if hG == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
	if base.F64_gt(bs, float64(-1.073741824e+09)) != 0 {
		goto p
	}
	goto dH
dI:
	pg = m.G23
	if am == pg {
		goto bl
	}
	ph = m.G24
	if am == ph {
		goto bl
	}
	pi = m.G5
	if am != pi {
		goto dJ
	}
bl:
	pj = m.G23
	df = base.B2i32(am == pj)
dK:
	hH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hH {
		bG = df
		goto t
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hI
	if hI != 0 {
		bG = df
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bG = df
	goto t
dJ:
	pk = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	df = pk
	goto dK
dC:
	hJ = 3
	eK = bE & hJ
	hK = eJ & hJ
	if !(uint32(eK) <= uint32(hK)) {
		dg = -1
		goto s
	}
	if !(uint32(hK) <= uint32(eK)) {
		dg = 1
		goto s
	}
	hL = 3
	hM = int32(uint32(bE) >> (uint(hL) % 32))
	hN = (hM - int32(uint32(eJ)>>(uint(hL)%32))) * (1 - eK)
	if hN != 0 {
		dg = hN
		goto s
	}
	bF = hM
	goto dD
dz:
	hT = 0 - bH
	goto dA
dh:
	h1 = 0
	h2 = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	pB = m.G5
	if h2 < h1 {
		mR = ag
		dJ = pB
		mS = h1
		goto aY
	}
	h3 = h2
	goto di
dj:
	pC = m.G5
	dj = 0
	ah = Fn10494(m, c, dj, dj)
	a = m.M
	if ah == dj {
		K = c
		L = dj
		v = pC
		N = g
		O = d
		P = di
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h6 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = h6 + 1
dL:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h7
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = m.Env.PyObject_VectorcallMethod(m, pE, b+224, int32(-2147483647), h7)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if h8 < 1073741824 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
ae:
	pF = m.G5
	if ai != 0 {
		goto dN
	}
	K = c
	L = 0
	v = pF
	N = g
	O = d
	P = di
	goto c
dM:
	eR = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eR
	if eR == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	ia = eR
dP:
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ib
	if ib != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto ae
dO:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h9 {
		goto ae
	}
	ia = h9
	goto dP
dN:
	pG = m.G23
	if ai == pG {
		goto bm
	}
	pH = m.G24
	if ai == pH {
		goto bm
	}
	pI = m.G5
	if ai != pI {
		goto dQ
	}
bm:
	pJ = m.G23
	ie = base.B2i32(ai == pJ)
dR:
	ig = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ig {
		goto bn
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ih
	if ih != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bn:
	if ie != 0 {
		goto dS
	}
	h = c
	f = 0
	e = g
	goto b
dQ:
	ic = 0
	id = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	pK = m.G5
	if id < ic {
		mR = ai
		dJ = pK
		mS = ic
		goto aY
	}
	ie = id
	goto dR
dS:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ii)+56))
	if eS == 0 {
		goto bi
	}
	pL = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if pL == 0 {
		goto bi
	}
	eT = 0
	ij = 608
	eU = m.G5
	bI = m.Env.PySlice_New(m, eU, d, eU)
	a = m.M
	if bI == eT {
		K = c
		L = eT
		v = eU
		N = g
		O = d
		P = ij
		goto c
	}
	pM = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	V = m.T0[pM].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ik {
		goto bo
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = il
	if il != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bo:
	pN = m.G5
	if V == 0 {
		K = c
		L = eT
		v = pN
		N = g
		O = d
		P = ij
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pO = m.G12
	if im == pO {
		goto dT
	}
	pP = m.G29
	if im != pP {
		goto dU
	}
dT:
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	if in <= 1073741823 {
		goto dV
	}
	s = V
	bJ = 0
	do = 0
af:
	W = 0
	a3 = do
dW:
	if bJ != 0 {
		goto dX
	}
	pU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pV = m.G12
	iv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if pU != pV {
		goto dY
	}
	if iv <= a3 {
		goto u
	}
	pW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(pW+a3<<2)))
	iw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if iw < 1073741824 {
		iy = iw
		eY = eW
		goto bp
	}
	eZ = eW
bq:
	aH = eZ
	iR = a3 + 1
dZ:
	if W == 0 {
		goto ag
	}
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iS {
		goto ag
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iT
	if iT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	iU = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[22])))
	e4 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[38])))
	p7 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, p6, e4, p7)
	a = m.M
	if bK == 0 {
		goto d0
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iV {
		a6 = bK
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = iV + 1
	a6 = bK
br:
	iY = 0
	iZ = m.Env.PySequence_Contains(m, a6, aH)
	a = m.M
	qd = m.G5
	if iY <= iZ {
		goto d1
	}
	b9 = c
	ca = a6
	cb = aH
	cc = s
	cd = iY
	ce = g
	cf = 609
	cg = qd
	goto h
bs:
	if 1073741823 < eV {
		s = dl
		bJ = dm
		do = dn
		goto af
	}
	iu = eV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iu
	if iu != 0 {
		s = dl
		bJ = dm
		do = dn
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	s = dl
	bJ = dm
	do = dn
	goto af
dU:
	pQ = m.G5
	iq = 0
	ir = 608
	dk = m.Env.PyObject_GetIter(m, V)
	a = m.M
	if dk != 0 {
		goto d2
	}
	is = 0
	fE = c
	fF = V
	fG = is
	fH = iq
	fI = g
	fJ = ir
	ch = pQ
	fK = is
	goto aa
dV:
	io = in + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = io
	ip = 0
	eV = io
	dl = V
	dm = ip
	dn = ip
	goto bs
d2:
	pR = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	it = *(*int32)(unsafe.Add(a, uint32(pR)+112))
	pS = m.G5
	if it == 0 {
		fE = c
		fF = V
		fG = dk
		fH = iq
		fI = g
		fJ = ir
		ch = pS
		fK = 0
		goto aa
	}
	pT = *(*int32)(unsafe.Add(a, uint32(V)))
	eV = pT
	dl = dk
	dm = it
	dn = -1
	goto bs
bt:
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
	h = i4
	f = i5
	e = i7
	goto b
d3:
	i2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i2 {
		h = c
		f = aH
		e = g
		goto b
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i3
	if i3 != 0 {
		h = c
		f = aH
		e = g
		goto b
	}
	i4 = c
	i5 = aH
	i6 = s
	i7 = g
	goto bt
u:
	iB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iB {
		goto bu
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iC
	if iC != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bu:
	a4 = 0
	af = Fn10530(m, c, a4, a4, a4, b+268, a4, a4, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = af
	p0 = m.G5
	if af == a4 {
		iQ = p0
		goto bv
	}
	iD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iD {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = iD + 1
d4:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iE
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = af
	bk = m.Env.PyObject_VectorcallMethod(m, p2, b+224, int32(-2147483647), iE)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iF {
		goto ah
	}
	e1 = iF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e1
	if e1 != 0 {
		iH = e1
		goto d5
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iG {
		goto ah
	}
	iH = iG
d5:
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iI
	if iI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iJ
	p3 = m.G5
	if bk == iJ {
		iQ = p3
		goto bv
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[40])))
	bl = Fn10531(m, d, p5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bl
	e2 = m.G5
	if bl != 0 {
		goto d6
	}
	aN = i
	aO = c
	aP = b
	aQ = l
	aR = bk
	aS = 0
	aT = g
	aU = d
	aV = 612
	aW = e2
	aX = e2
	aY = e2
	aZ = W
	goto f
dX:
	iz = m.T0[bJ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if iz != 0 {
		aH = iz
		iR = a3
		goto dZ
	}
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto u
	}
	pX = m.G30
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	e0 = m.G5
	pZ = Fn10362(m, iA, pY)
	a = m.M
	if pZ != 0 {
		goto d7
	}
	aN = i
	aO = c
	aP = b
	aQ = l
	aR = s
	aS = 0
	aT = g
	aU = d
	aV = 608
	aW = e0
	aX = e0
	aY = e0
	aZ = W
	goto f
bp:
	*(*int32)(unsafe.Add(a, uint32(eY))) = iy + 1
	eZ = eY
	goto bq
dY:
	if iv <= a3 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(s+16+a3<<2)))
	ix = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ix {
		eZ = eX
		goto bq
	}
	iy = ix
	eY = eX
	goto bp
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
bv:
	K = c
	L = W
	v = iQ
	N = g
	O = d
	P = 612
	goto c
d6:
	a5 = 0
	e3 = m.G5
	dp = Fn10530(m, c, a5, a5, b+264, a5, a5, a5, a5)
	a = m.M
	if dp == 0 {
		mB = c
		mC = l
		mD = g
		mE = 612
		mF = a5
		mG = e3
		mH = bl
		mI = bk
		mJ = e3
		mK = e3
		mL = W
		goto a2
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iK {
		goto bw
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iL
	if iL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iM {
		goto bx
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iN
	if iN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bx:
	iO = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(iO <= 1073741823) {
		h = dp
		f = W
		e = bk
		goto b
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iP
	if iP != 0 {
		h = dp
		f = W
		e = bk
		goto b
	}
	i4 = dp
	i5 = W
	i6 = c
	i7 = bk
	goto bt
d0:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto d8
	}
	p8 = m.G17
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.G5
	qb = m.Env.PyErr_GivenExceptionMatches(m, iW, p9)
	a = m.M
	if qb == 0 {
		dI = qa
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	qc = m.G5
	iX = Fn10347(m, e4)
	a = m.M
	if iX == 0 {
		dI = qc
		goto aZ
	}
	a6 = iX
	goto br
d1:
	i0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i0 {
		goto by
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i1
	if i1 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
by:
	if iZ != 0 {
		W = aH
		a3 = iR
		goto dW
	}
	goto d3
dl:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[41])))
	qm = m.G5
	X = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, h, ql)
	a = m.M
	if X == 0 {
		K = h
		L = f
		v = qm
		N = e
		O = d
		P = 613
		goto c
	}
	qn = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[42])))
	qo = m.G5
	if bL != qo {
		goto d9
	}
	qp = m.G5
	if X != qp {
		goto v
	}
	bM = 1
w:
	jg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jg {
		goto bz
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jh
	if jh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bz:
	qB = m.G5
	if bM != 0 {
		goto ea
	}
	n = qB
	x = h
	goto a8
eb:
	qA = m.Env.PyUnicode_Equal(m, X, bL)
	a = m.M
	bM = base.B2i32(qA != 0)
	goto w
v:
	qt = m.G5
	jb = 613
	an = m.Env.PyObject_RichCompare(m, X, bL, int32(2))
	a = m.M
	if an != 0 {
		goto ec
	}
	jc = 0
	b9 = h
	ca = X
	cb = f
	cc = jc
	cd = jc
	ce = e
	cf = jb
	cg = qt
	goto h
d9:
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qq = m.G22
	if e5 == qq {
		goto v
	}
	qr = m.G25
	if e5 != qr {
		goto ed
	}
	if X != bL {
		goto v
	}
	bM = 1
	goto w
ed:
	qs = m.G11
	if e5 != qs {
		goto v
	}
	if X != bL {
		goto eb
	}
	bM = 1
	goto w
ec:
	qu = m.G23
	if an == qu {
		goto bA
	}
	qv = m.G24
	if an == qv {
		goto bA
	}
	qw = m.G5
	if an != qw {
		goto ee
	}
bA:
	qx = m.G23
	e6 = base.B2i32(an == qx)
ef:
	jd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jd {
		goto bB
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = je
	if je != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bB:
	jf = 0
	qz = m.G5
	if jf <= e6 {
		bM = e6
		goto w
	}
	mN = X
	mO = jf
	mP = jb
	mQ = qz
	goto a0
ee:
	qy = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	e6 = qy
	goto ef
ea:
	ji = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[22])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[43])))
	qD = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, qC, e7, qD)
	a = m.M
	if bN == 0 {
		goto eg
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jj {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = jj + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bN
	aI = bN
	goto a9
eg:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto bC
	}
	qE = m.G17
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = m.Env.PyErr_GivenExceptionMatches(m, jk, qF)
	a = m.M
	if qG != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	qH = m.G5
	K = h
	L = f
	v = qH
	N = e
	O = d
	P = 614
	goto c
bC:
	e8 = Fn10347(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e8
	qI = m.G5
	if e8 != 0 {
		aI = e8
		goto a9
	}
	mM = qI
	goto a1
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
ds:
	dq = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jl {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = jl + 1
ej:
	jm = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jm {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = jm + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dq
	jn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jn {
		goto bD
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jo
	if jo != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bD:
	jp = 3
	bm = e9
	bO = dq
	jq = b + 224
	goto dt
be:
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
	T = jU
	bn = jV
	goto r
el:
	jO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jO {
		goto bE
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jP
	if jP != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bE:
	q8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(q8)+112))
	ao = m.T0[fe].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ao
	if ao != 0 {
		goto em
	}
	l8 = 0
	goto a6
bF:
	jN = 0
	b9 = h
	ca = r
	cb = f
	cc = jN
	cd = jN
	ce = e
	cf = 614
	cg = jM
	goto h
dv:
	q7 = m.G5
	Y = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if Y != 0 {
		goto el
	}
	jM = q7
	goto bF
bc:
	*(*int32)(unsafe.Add(a, uint32(fd))) = jI + 1
	bS = jJ
	bT = fd
	goto bd
en:
	bR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bR
	jG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jG {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = jG + 1
eo:
	fc = *(*int32)(unsafe.Add(a, uint32(r)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741824 <= jH {
		bS = bR
		bT = fc
		goto bd
	}
	jI = jH
	jJ = bR
	fd = fc
	goto bc
bb:
	if bQ < 3 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	qX = m.G1
	qY = m.G35
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = m.Env.PyErr_Format(m, qZ, qX+102482, b+144)
	a = m.M
	q1 = m.G5
	jM = q1
	goto bF
du:
	jC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jC == 2 {
		goto en
	}
	bQ = jC
	goto bb
ep:
	fb = 0
	q2 = m.G5
	jD = 614
	if bQ < fb {
		mN = r
		mO = fb
		mP = jD
		mQ = q2
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	jE = m.G1
	if bQ == 1 {
		goto eq
	}
	jF = 21592
er:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jE + jF
	q3 = m.G35
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = m.Env.PyErr_Format(m, q4, jE+44210, b+160)
	a = m.M
	q6 = m.G5
	b9 = h
	ca = r
	cb = f
	cc = 0
	cd = fb
	ce = e
	cf = jD
	cg = q6
	goto h
eq:
	jF = 102944
	goto er
em:
	bU = m.T0[fe].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	if bU == 0 {
		l8 = 1
		goto a6
	}
	jQ = 0
	q9 = m.T0[fe].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	ra = Fn10500(m, q9, 2)
	a = m.M
	ff = m.G5
	if !(jQ <= ra) {
		ck = i
		cl = h
		cm = l
		cn = Y
		co = e
		cp = d
		cq = 614
		cr = jQ
		cs = ff
		ba = ao
		ct = bU
		cu = ff
		cv = ff
		cw = f
		goto g
	}
	jR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jR {
		T = ao
		bn = bU
		goto r
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jS
	if jS != 0 {
		T = ao
		bn = bU
		goto r
	}
	jT = Y
	jU = ao
	jV = bU
	goto be
bh:
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[34])))
	j9 = m.Env.PySequence_Contains(m, T, rz)
	a = m.M
	rA = m.G5
	ka = 618
	if j9 < 0 {
		U = rA
		ab = ka
		goto d
	}
	if j9 != 1 {
		goto x
	}
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[35])))
	kb = m.Env.PySequence_Contains(m, T, rC)
	a = m.M
	rD = m.G5
	if kb < 0 {
		U = rD
		ab = ka
		goto d
	}
	if kb != 1 {
		goto x
	}
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[44])))
	ap = Fn10323(m, rF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ap
	rG = m.G5
	kc = 619
	if ap == 0 {
		U = rG
		ab = kc
		goto d
	}
	rH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	rI = m.G28
	if rH == rI {
		goto es
	}
	bW = ap
	kh = -2147483647
	fi = 0
	ki = ev
et:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fi
	dt = Fn10330(m, bW, ki, kh)
	a = m.M
	Fn10302(m, fi)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kj {
		goto bG
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kk
	if kk != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bG:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kl
	rJ = m.G5
	if dt == kl {
		U = rJ
		ab = kc
		goto d
	}
	km = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < km {
		goto x
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kn
	if kn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
x:
	n = T
	x = bn
	goto a8
es:
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < kd {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = kd + 1
eu:
	ke = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ke {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ke + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ds
	kf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kf {
		goto bH
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kg
	if kg != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bH:
	bW = ds
	kh = 2
	fi = fh
	ki = b + 224
	goto et
ai:
	mt = x
	mu = fB
	mv = fC
	mw = fD
	mx = n
	my = t
	mz = dB
	mA = dB
	goto a3
bI:
	s7 = m.G5
	s8 = m.G23
	fB = s8
	fC = l6
	fD = l7
	dB = s7
	goto ai
bJ:
	dN = i
	dO = x
	dP = a8
	dQ = b
	dR = l5
	dS = kR
	dT = 0
	dU = e
	dV = d
	dW = 621
	dX = n
	dY = fA
	dZ = fA
	d0 = f
	goto T
y:
	aN = i
	aO = o
	aP = b
	aQ = l
	aR = u
	aS = dy
	aT = e
	aU = d
	aV = dz
	aW = n
	aX = dA
	aY = p
	aZ = f
	goto f
bK:
	lY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lY {
		goto bL
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lZ
	if lZ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bL:
	l4 = 623
	s6 = Fn10502(m)
	a = m.M
	if s6 == 0 {
		goto ew
	}
	dD = o
	dE = p
	dF = l4
	dG = n
	dH = aq
	goto ab
bM:
	s4 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	s5 = m.G28
	if s4 == s5 {
		goto ex
	}
	b8 = aK
	bq = 0
	lK = -2147483647
	lL = ev
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bq
	dx = Fn10330(m, b8, lL, lK)
	a = m.M
	if bq == 0 {
		goto aj
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lM {
		goto aj
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lN
	if lN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aj:
	lO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lO {
		goto bN
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lP
	if lP != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if dx != 0 {
		goto ez
	}
	y = i
	z = ar
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 624
	G = as
	H = n
	I = l
	goto a
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kO
	lE = m.G1
	if a8 != 0 {
		goto eB
	}
	lF = 21592
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lE + lF
	sZ = m.G35
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, lE+44210, b+128)
	a = m.M
	s2 = m.G5
	s3 = m.G23
	l5 = s3
	fA = s2
	goto bJ
dq:
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[45])))
	ko = m.Env.PySequence_Contains(m, x, rM)
	a = m.M
	rN = m.G23
	kp = m.G5
	if !(0 <= ko) {
		y = i
		z = x
		A = b
		B = f
		C = kp
		D = e
		E = d
		F = 620
		G = kp
		H = n
		I = rN
		goto a
	}
	rO = m.G5
	if ko != 1 {
		o = x
		p = rO
		goto q
	}
	rP = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[46])))
	rQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(rQ)+72))
	if kr == 0 {
		goto eD
	}
	rR = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, x, kq)
	a = m.M
	a7 = rR
eE:
	rT = m.G23
	ks = m.G5
	if a7 != 0 {
		goto eF
	}
	y = i
	z = x
	A = b
	B = f
	C = ks
	D = e
	E = d
	F = 621
	G = ks
	H = n
	I = rT
	goto a
eD:
	rS = m.Env.PyObject_GetAttr(m, x, kq)
	a = m.M
	a7 = rS
	goto eE
eF:
	kt = 0
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[47])))
	t = Fn10333(m, a7, rV, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = t
	rW = m.G23
	rX = m.G5
	if t != 0 {
		goto eG
	}
	kS = a7
	kT = rW
	kU = 0
	kV = kt
	kW = 621
	fr = rX
eH:
	at = i
	au = x
	av = kS
	aw = b
	ax = kT
	ay = kU
	az = kV
	aA = e
	aB = d
	aC = kW
	aD = n
	aE = fr
	aF = fr
	aG = f
	goto e
z:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kZ {
		goto bO
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k0
	if k0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bO:
	sk = m.G5
	k1 = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < k1 {
		o = bo
		p = bp
		goto q
	}
	sl = m.G5
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = k2
	if k2 != 0 {
		o = bo
		p = bp
		goto q
	}
	sm = m.G5
	m.Env.X_Py_Dealloc(m, sm)
	a = m.M
	o = bo
	p = bp
	goto q
eI:
	kX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kX {
		bo = a8
		bp = bY
		goto z
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kY
	if kY != 0 {
		bo = a8
		bp = bY
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bo = a8
	bp = bY
	goto z
eG:
	ku = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ku {
		goto bP
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kv
	if kv != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bP:
	kw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rY = m.G29
	if kw == rY {
		goto eJ
	}
	rZ = m.G12
	if kw != rZ {
		goto eK
	}
	kx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kx != 2 {
		bX = kx
		goto bQ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(t)+12))
	du = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < kz {
		kA = ky
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = kz + 1
	r0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kA = r0
eL:
	fj = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(fj)))
	if kB <= 1073741823 {
		kI = kB
		kJ = du
		fm = fj
		goto bR
	}
	fn = du
	fo = fj
bS:
	kK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kK {
		goto bT
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kL
	if kL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	bo = fn
	bp = fo
	goto z
eK:
	sa = m.G5
	sb = m.G23
	Z = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if Z != 0 {
		goto eM
	}
	fB = sb
	fC = 621
	fD = 0
	dB = sa
	goto ai
bR:
	*(*int32)(unsafe.Add(a, uint32(fm))) = kI + 1
	fn = kJ
	fo = fm
	goto bS
eN:
	dv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	kG = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kG {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = kG + 1
eO:
	fl = *(*int32)(unsafe.Add(a, uint32(t)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741824 <= kH {
		fn = dv
		fo = fl
		goto bS
	}
	kI = kH
	kJ = dv
	fm = fl
	goto bR
bQ:
	if bX < 3 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	r1 = m.G1
	r2 = m.G35
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, r1+102482, b+96)
	a = m.M
	l6 = 621
	l7 = 0
	goto bI
eJ:
	kC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kC == 2 {
		goto eN
	}
	bX = kC
	goto bQ
eP:
	fk = 0
	kD = 621
	r5 = m.G5
	r6 = m.G23
	if bX < fk {
		fB = r6
		fC = kD
		fD = fk
		dB = r5
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	kE = m.G1
	if bX == 1 {
		goto eQ
	}
	kF = 21592
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE + kF
	r7 = m.G35
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = m.Env.PyErr_Format(m, r8, kE+44210, b+112)
	a = m.M
	l6 = kD
	l7 = fk
	goto bI
eQ:
	kF = 102944
	goto eR
eM:
	kM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kM {
		goto bU
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kN
	if kN != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bU:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fp
	sc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(sc)+112))
	a8 = m.T0[fq].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if a8 == fp {
		kO = fp
		goto eS
	}
	bY = m.T0[fq].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if bY != 0 {
		goto eT
	}
	kO = 1
eS:
	kP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kP {
		goto bV
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kQ
	if kQ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bV:
	kR = 0
	sd = m.G5
	se = m.G23
	sf = Fn10502(m)
	a = m.M
	if sf == kR {
		goto eA
	}
	l5 = se
	fA = sd
	goto bJ
eT:
	sg = m.T0[fq].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	sh = Fn10500(m, sg, 2)
	a = m.M
	si = m.G23
	sj = m.G5
	if 0 <= sh {
		goto eI
	}
	kS = a8
	kT = si
	kU = bY
	kV = Z
	kW = 621
	fr = sj
	goto eH
dr:
	sq = m.G5
	if k3 == 1 {
		goto eU
	}
	ar = o
	as = sq
eV:
	lB = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[22])))
	fx = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[48])))
	sV = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, sU, fx, sV)
	a = m.M
	if b7 == 0 {
		goto eW
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lC {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = lC + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b7
	aK = b7
	goto bM
eU:
	sr = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[46])))
	ss = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if k5 == 0 {
		goto eY
	}
	st = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, o, k4)
	a = m.M
	aJ = st
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aJ
	sv = m.G5
	if aJ != 0 {
		goto e0
	}
	y = i
	z = o
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 623
	G = sv
	H = n
	I = l
	goto a
eY:
	su = m.Env.PyObject_GetAttr(m, o, k4)
	a = m.M
	aJ = su
	goto eZ
e0:
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[49])))
	k6 = 0
	sy = m.G5
	u = Fn10333(m, aJ, sx, k6)
	a = m.M
	if u == 0 {
		mm = o
		mn = p
		mo = 623
		mp = k6
		mq = n
		mr = aJ
		ms = sy
		goto a4
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < k7 {
		goto bW
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k8
	if k8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	sz = m.G29
	if k9 == sz {
		goto e1
	}
	sA = m.G12
	if k9 != sA {
		goto e2
	}
	la = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if la != 2 {
		b0 = la
		goto bX
	}
	lb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lc {
		ld = lb
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lc + 1
	sB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ld = sB
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bZ
	fs = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	le = *(*int32)(unsafe.Add(a, uint32(fs)))
	if le <= 1073741823 {
		ll = le
		fv = fs
		lm = bZ
		goto bY
	}
	b2 = fs
	b3 = bZ
bZ:
	ln = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ln {
		b5 = b2
		b6 = b3
		goto A
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lo
	if lo == 0 {
		lu = b2
		lv = b3
		lw = u
		goto b0
	}
	b5 = b2
	b6 = b3
A:
	lx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lx {
		goto b1
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ly
	if ly != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b1:
	sR = m.G5
	lz = *(*int32)(unsafe.Add(a, uint32(sR)))
	if 1073741823 < lz {
		goto b2
	}
	sS = m.G5
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(sS))) = lA
	if lA != 0 {
		goto b2
	}
	sT = m.G5
	m.Env.X_Py_Dealloc(m, sT)
	a = m.M
b2:
	ar = b6
	as = b5
	goto eV
b0:
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
	b5 = lu
	b6 = lv
	goto A
e2:
	sM = m.G5
	aa = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aa != 0 {
		goto e4
	}
	dy = 0
	dz = 623
	dA = sM
	goto y
bY:
	*(*int32)(unsafe.Add(a, uint32(fv))) = ll + 1
	b2 = fv
	b3 = lm
	goto bZ
e5:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b1
	lj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lj {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = lj + 1
e6:
	fu = *(*int32)(unsafe.Add(a, uint32(u)+20))
	lk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741824 <= lk {
		b2 = fu
		b3 = b1
		goto bZ
	}
	ll = lk
	fv = fu
	lm = b1
	goto bY
bX:
	if b0 < 3 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	sC = m.G1
	sD = m.G35
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, sC+102482, b+48)
	a = m.M
	sG = m.G5
	dy = 0
	dz = 623
	dA = sG
	goto y
e1:
	lf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if lf == 2 {
		goto e5
	}
	b0 = lf
	goto bX
e7:
	ft = 0
	lg = 623
	sH = m.G5
	if b0 < ft {
		dy = ft
		dz = lg
		dA = sH
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	lh = m.G1
	if b0 == 1 {
		goto e8
	}
	li = 21592
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lh + li
	sI = m.G35
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, lh+44210, b+64)
	a = m.M
	sL = m.G5
	dy = ft
	dz = lg
	dA = sL
	goto y
e8:
	li = 102944
	goto e9
e4:
	lp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lp {
		goto b3
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lq
	if lq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b3:
	sN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(sN)+112))
	aq = m.T0[fw].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aq
	if aq == 0 {
		lX = 0
		goto bK
	}
	b4 = m.T0[fw].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	if b4 == 0 {
		lX = 1
		goto bK
	}
	lr = 0
	sO = m.T0[fw].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	sP = Fn10500(m, sO, 2)
	a = m.M
	sQ = m.G5
	if !(lr <= sP) {
		ck = i
		cl = o
		cm = l
		cn = aa
		co = e
		cp = d
		cq = 623
		cr = b4
		cs = n
		ba = aq
		ct = lr
		cu = sQ
		cv = p
		cw = f
		goto g
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ls {
		b5 = b4
		b6 = aq
		goto A
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lt
	if lt != 0 {
		b5 = b4
		b6 = aq
		goto A
	}
	lu = b4
	lv = aq
	lw = aa
	goto b0
eW:
	lD = m.Env.PyErr_Occurred(m)
	a = m.M
	if lD == 0 {
		goto b4
	}
	sW = m.G17
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, lD, sX)
	a = m.M
	if sY != 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	y = i
	z = ar
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 624
	G = as
	H = n
	I = l
	goto a
b4:
	fy = Fn10347(m, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fy
	if fy != 0 {
		aK = fy
		goto bM
	}
	y = i
	z = ar
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 624
	G = as
	H = n
	I = l
	goto a
fa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
eB:
	lF = 102944
	goto eC
ex:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lG {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = lG + 1
fb:
	lH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lH {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = lH + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dw
	lI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lI {
		goto b5
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lJ
	if lJ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b5:
	b8 = dw
	bq = fz
	lK = 2
	lL = b + 224
	goto ey
ez:
	lQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lQ {
		goto b6
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lR
	if lR != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
b6:
	a9 = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if a9 == 0 {
		y = i
		z = ar
		A = b
		B = f
		C = p
		D = e
		E = d
		F = 625
		G = as
		H = n
		I = l
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lS {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lS + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = e
	lT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lT {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = lT + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = n
	lU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lU {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = lU + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = ar
	lV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lV {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lV + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(a9)+28)) = as
	lW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lW {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = lW + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = p
	cK = i
	cL = ar
	cM = a9
	a0 = b
	cN = f
	cO = p
	cP = e
	cQ = d
	cR = as
	cS = n
	ec = l
	goto ao
ew:
	mc = o
	md = p
	me = base.B2i32(aq == 0)
	mf = l4
	mg = n
	mh = aq
	mi = lX
	goto a5
dp:
	mc = h
	md = dC
	me = base.B2i32(ao == 0)
	mf = mb
	mg = dC
	mh = ao
	mi = l8
	goto a5
dn:
	mk = 21592
	goto do
dm:
	mm = dD
	mn = dE
	mo = dF
	mp = 0
	mq = dG
	mr = dH
	ms = ml
	goto a4
}
func Fn10746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var nR, b, gR, gS, gT, gU, q, K, gV, gW, gX, nS, fj, gY, nT, fk int32
	var gZ, nU, fl, g0, nV, g1, g2, nW, nX, nY, g3, ah, g4, fm, g5, g6 int32
	var g7, nZ, n0, g8, g9, ha, hb, n1, bP, fn, hc, hd, aW, n2, fo, he int32
	var hf, dr, n3, n4, n5, n6, bQ, ds, bR, hg, hh, n7, aA, n8, n9, hi int32
	var oa, hj, ob, oc, Y, od, oe, hk, of, hl, og, oh, hm, hn, ho, bS int32
	var oi, fp, hp, at, hq, hr, oj, hs, ok, ht, ol, om, Z, on, hu, hv int32
	var oo, hw, op, hx, oq, or, hy, hz, hA, aX, os, fq, hB, I, hC, hD int32
	var hE, hF, hG, hH, ot, ou, hI, au, hJ, hK, ov, ow, hL, ox, hM, oy int32
	var oz, aa, oA, hN, hO, oB, hP, oC, hQ, oD, oE, hR, hS, hT, aY, oF int32
	var hU, hV, W, hW, hX, hY, hZ, h0, h1, oG, dt, oH, oI, oJ, oK, bT int32
	var du, oL, bU, h2, oM, h3, oN, oO, h4, oP, fr, oQ, bV, h5, h6, oR int32
	var oS, oT, oU, oV, h7, ak, oW, oX, fs, ft, h8, h9, ia, ib, ic, aZ int32
	var bW, id, oY, oZ, dv, ie, ig, ih, ii, o0, o1, ij, o2, ik, L, o3 int32
	var il, fu, o4, dw, o5, o6, o7, o8, bX, dx, o9, bY, im, pa, in, pb int32
	var pc, pd, pe, pf, pg, ph, a0, io, pi, ip, iq, dy, pj, bZ, dz, pk int32
	var pl, ir, pm, is, pn, po, pp, fv, it, iu, iv, iw, pq, pr, ps, pt int32
	var al, pu, pv, fw, ix, iy, iz, iA, pw, px, py, pz, av, pA, pB, aB int32
	var iB, iC, iD, iE, pC, fx, iF, iG, iH, iI, pD, pE, pF, pG, aw, iJ int32
	var pH, pI, ax, iK, iL, iM, iN, iO, iP, iQ, iR, pJ, pK, pL, pM, pN int32
	var pO, pP, pQ, pR, a1, pS, aC, iS, iT, iU, iV, iW, iX, iY, pT, fy int32
	var pU, b0, iZ, i0, pV, pW, pX, pY, pZ, i1, am, p0, i2, p1, i3, p2 int32
	var p3, an, i4, i5, i6, p4, p5, fz, fA, i7, i8, i9, ja, a2, jb, b1 int32
	var jc, dA, jd, je, jf, jg, p6, jh, ji, aD, fB, jj, N, p7, jk, fC int32
	var p8, dB, p9, qa, qb, qc, b2, dC, qd, b3, jl, qe, jm, qf, qg, qh int32
	var qi, qj, qk, ql, a3, jn, qm, jo, jp, dD, qn, b4, dE, qo, qp, jq int32
	var qq, jr, qr, qs, js, qt, fD, qu, b5, jt, ju, qv, qw, qx, qy, qz int32
	var jv, ao, qA, jw, qB, jx, qC, qD, ap, qE, jy, jz, qF, qG, fE, fF int32
	var jA, jB, jC, jD, jE, b6, a4, jF, dF, jG, jH, jI, jJ, qH, jK, jL int32
	var fG, jM, O, aE, dG, jN, fH, qI, dH, qJ, qK, qL, qM, b7, dI, qN int32
	var b8, jO, qO, jP, qP, qQ, jQ, qR, qS, jR, jS, dJ, jT, qT, fI, dK int32
	var jU, qU, fJ, dL, jV, qV, fK, dM, jW, qW, fL, dN, jX, qX, jY, dO int32
	var jZ, j0, b9, qY, qZ, q0, q1, q2, fM, j1, q3, j2, j3, q4, q5, q6 int32
	var q7, dP, j4, dQ, j5, dR, j6, dS, j7, dT, j8, dU, j9, q8, J, q9 int32
	var ra, aF, ca, cb, rb, fN, aG, rc, a5, ka, kb, kc, kd, rd, cc, re int32
	var dV, rf, fO, rg, rh, ri, ke, kf, cd, ce, a6, a7, a8, a9, kg, kh int32
	var rj, rk, rl, rm, rn, ki, dW, dX, af, aq, ar, P, Q, R, S, T int32
	var U, kj, ro, rp, kk, kl, rq, km, rr, rs, kn, rt, dY, ru, rv, rw int32
	var rx, cf, dZ, ry, cg, ko, rz, kp, rA, rB, kq, rC, rD, kr, ks, rE int32
	var kt, rF, rG, ku, rH, d0, rI, rJ, rK, rL, ch, d1, rM, ci, kv, rN int32
	var kw, rO, rP, kx, rQ, rR, ky, kz, rS, kA, rT, rU, kB, rV, d2, rW int32
	var rX, rY, rZ, cj, d3, r0, ck, kC, r1, kD, r2, r3, kE, r4, r5, kF int32
	var kG, r6, kH, r7, r8, kI, r9, d4, sa, sb, sc, sd, cl, d5, se, cm int32
	var kJ, sf, kK, sg, sh, kL, si, sj, kM, kN, sk, kO, sl, sm, kP, sn int32
	var d6, so, sp, sq, sr, cn, d7, ss, co, kQ, st, kR, su, sv, kS, sw int32
	var sx, kT, kU, sy, fP, sz, sA, kV, sB, d8, sC, sD, sE, sF, cp, d9 int32
	var sG, cq, kW, sH, kX, sI, sJ, sK, sL, sM, ba, fQ, kY, as, kZ, k0 int32
	var sN, sO, sP, aH, sQ, sR, k1, sS, bb, fR, sT, aI, k2, k3, k4, k5 int32
	var sU, sV, sW, bc, sX, k6, aJ, k7, k8, k9, la, lb, sY, sZ, lc, s0 int32
	var bd, fS, s1, be, ld, le, lf, lg, s2, lh, ea, li, lj, lk, ll, fT int32
	var lm, ln, fU, lo, cr, lp, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var s3, lq, lr, ls, lt, lu, el, lv, em, lw, lx, ly, lz, en, lA, lB int32
	var lC, c, d, e, lD, eo, fV, fW, fX, ep, ag, lE, lF, r, s, t int32
	var fY, fZ, f0, f1, lG, lH, lI, lJ, lK, aK, f, g, h, i, j, k int32
	var l, n, o, p, f2, s4, s5, lL, lM, s6, f3, s7, cs, lN, lO, s8 int32
	var s9, ta, lP, aL, lQ, lR, lS, lT, tb, tc, eq, td, te, ct, lU, lV int32
	var lW, tf, lX, tg, th, lY, ti, aM, tj, lZ, tk, tl, tm, cu, f4, l8 int32
	var f5, l9, ma, mb, mc, cv, md, f6, f7, f8, tn, to, f9, me, tp, tq int32
	var ga, tr, ts, cw, mf, er, mg, mh, tt, tu, tv, tw, cx, es, mi, mj int32
	var mk, ml, tx, gb, ty, cy, mm, mn, tz, tA, tB, mo, aN, H, mp, mq int32
	var mr, ms, tC, tD, tE, X, tF, mt, tG, mu, mv, mw, tH, mx, my, tI int32
	var tJ, mz, tK, mA, mB, tL, tM, mC, mD, tN, mE, tO, mF, tP, mG, tQ int32
	var tR, tS, tT, tU, tV, tW, tX, tY, tZ, aO, t0, gc, gd, et, mH, ai int32
	var t1, t2, bf, eu, cz, mI, mJ, mK, mL, ay, t3, bg, mM, mN, t4, t5 int32
	var ev, mO, mP, mQ, mR, t6, bh, mS, mT, t7, t8, ew, mU, mV, mW, mX int32
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, ge, gf, gg, gh, gi, gj, aj int32
	var m7, m8, gk, gl, gm, t9, ua, ub, m9, ex, ey, ez, cA, cB, cC, cD int32
	var gn, na, nb, nc, nd, ne, nf, ng, nh, bi, bj, bk, az, bl, bm, bn int32
	var bo, bp, ni, nj, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, V, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, bq, eL, eM, eN, eO, eP int32
	var nk, nl, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, nm, nn, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, aP, cS, cT, no, np, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, nq, nr, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, ns, nt, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, fg, fh, aQ, fi, nu, nv, ab, ac, ad, ae, aR, aS, aT int32
	var aU, aV, bG, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var nw, dp, bH, dq, gP, bI, gQ, bJ, bK, bL, bM, bN, bO, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP int32
	var nQ int32
	_, _, _, _, _ = pN, q1, q6, rn, tY
	nR = m.G0
	b = nR - 96
	m.G0 = b
	gR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gR + 1
bu:
	gS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gS + 1
bv:
	gT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gT {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gT + 1
bw:
	gU = 210
	q = 0
	K = m.Env.PyList_New(m, int32(5))
	a = m.M
	if K != 0 {
		goto bx
	}
	aR = l1
	aS = l5
	aT = l2
	aU = gU
	aV = 0
g:
	bG = 0
	u = aR
	v = bG
	w = aS
	x = b
	y = aT
	z = aU
	A = q
	B = aV
	C = bG
	D = bG
	E = bG
	F = bG
	G = bG
c:
	nw = m.G1
	Fn10645(m, nw+78349, z, nw+2510)
	a = m.M
	dp = u
	bH = v
	dq = w
	gP = x
	bI = y
	gQ = A
	bJ = B
	bK = C
	bL = D
	bM = E
	bN = F
	bO = G
V:
	if bJ == 0 {
		goto s
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < nx {
		goto s
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ny
	if ny != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
s:
	if bH == 0 {
		goto t
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nz {
		goto t
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nA
	if nA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
t:
	if bL == 0 {
		goto u
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < nB {
		goto u
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = nC
	if nC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
u:
	if bO == 0 {
		goto v
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nD {
		goto v
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nE
	if nE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
v:
	if bN == 0 {
		goto w
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < nF {
		goto w
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = nG
	if nG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
w:
	if bM == 0 {
		goto x
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < nH {
		goto x
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = nI
	if nI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
x:
	if bK == 0 {
		goto y
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nJ {
		goto y
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nK
	if nK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
y:
	nL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < nL {
		goto W
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = nM
	if nM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
W:
	if bI == 0 {
		goto z
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < nN {
		goto z
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = nO
	if nO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
z:
	nP = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nP {
		goto X
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = nQ
	if nQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
X:
	m.G0 = gP + 96
	return gQ
bx:
	gV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gV + 1
by:
	gW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(gW))) = l1
	gX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gX {
		fj = gW
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gX + 1
	nS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fj = nS
bz:
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = l2
	gY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gY {
		fk = fj
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gY + 1
	nT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fk = nT
bA:
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = l3
	gZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < gZ {
		fl = fk
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = gZ + 1
	nU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fl = nU
bB:
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = l4
	g0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < g0 {
		g1 = fl
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = g0 + 1
	nV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g1 = nV
bC:
	*(*int32)(unsafe.Add(a, uint32(g1)+16)) = l5
	g2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g2 + 1
bD:
	nW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nW
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	g3 = 0
	ah = m.Env.PyObject_VectorcallMethod(m, nY, b+80, int32(-2147483646), g3)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g4 {
		goto A
	}
	fm = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fm
	if fm != 0 {
		g6 = fm
		goto bE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g5 {
		goto A
	}
	g6 = g5
bE:
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g7
	if g7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	if ah == 0 {
		ab = l1
		ac = l5
		ad = gU
		ae = g3
		goto d
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(nZ)+87)))
	if n0&1 == 0 {
		goto bF
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g9 = int32(uint32(g8) >> 3)
	switch g9 {
	case 0:
		fo = g9
		goto B
	case 1:
		goto bG
	default:
	}
	n1 = m.Env.PyLong_AsSsize_t(m, ah)
	a = m.M
	aW = n1
k:
	if aW != -1 {
		fo = aW
		goto B
	}
bH:
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 == 0 {
		fo = -1
		goto B
	}
	ex = l1
	ey = 210
	ez = ah
C:
	cA = ex
	cB = ey
	cC = ez
	cD = 0
l:
	gn = 0
	na = cA
	nb = cB
	nc = cC
	nd = gn
	ne = gn
	nf = cD
	ng = gn
bI:
	nh = 0
	bi = na
	bj = nh
	bk = nb
	az = nc
	bl = nd
	bm = ne
	bn = nf
	bo = ng
	bp = nh
h:
	ni = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ni {
		goto Y
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nj
	if nj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Y:
	gp = bi
	gq = bj
	gr = l2
	gs = bk
	gt = bm
	gu = bn
	gv = bo
	gw = bp
	gx = l5
	gy = bl
bJ:
	V = 0
	if gv == V {
		gz = gp
		gA = V
		gB = gq
		gC = gr
		gD = gs
		gE = V
		gF = V
		gG = V
		gH = V
		gI = V
		gJ = V
		gK = gt
		gL = gu
		gM = gw
		gN = gx
		gO = gy
		goto bK
	}
	eA = V
	eB = gp
	eC = gq
	eD = V
	eE = V
	eF = V
	eG = gr
	eH = gs
	eI = V
	eJ = gt
	eK = gu
	bq = gv
	eL = gw
	eM = gx
	eN = gy
	eO = V
	eP = V
D:
	nk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nk {
		goto Z
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nl
	if nl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
Z:
	gz = eB
	gA = eO
	gB = eC
	gC = eG
	gD = eH
	gE = eP
	gF = eI
	gG = eF
	gH = eD
	gI = eE
	gJ = eA
	gK = eJ
	gL = eK
	gM = eL
	gN = eM
	gO = eN
bK:
	if gB == 0 {
		cE = gz
		cF = gA
		cG = b
		cH = gC
		cI = gD
		cJ = q
		cK = gE
		cL = gF
		cM = gG
		cN = gH
		cO = gI
		cP = gJ
		cQ = gK
		cR = gL
		aP = gM
		cS = gN
		cT = gO
		goto E
	}
	eQ = gz
	eR = gA
	eS = gB
	eT = gC
	eU = gD
	eV = gE
	eW = gF
	eX = gG
	eY = gH
	eZ = gI
	e0 = gJ
	e1 = gK
	e2 = gL
	e3 = gM
	e4 = gN
	e5 = gO
bL:
	nm = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < nm {
		cE = eQ
		cF = eR
		cG = b
		cH = eT
		cI = eU
		cJ = q
		cK = eV
		cL = eW
		cM = eX
		cN = eY
		cO = eZ
		cP = e0
		cQ = e1
		cR = e2
		aP = e3
		cS = e4
		cT = e5
		goto E
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = nn
	if nn != 0 {
		cE = eQ
		cF = eR
		cG = b
		cH = eT
		cI = eU
		cJ = q
		cK = eV
		cL = eW
		cM = eX
		cN = eY
		cO = eZ
		cP = e0
		cQ = e1
		cR = e2
		aP = e3
		cS = e4
		cT = e5
		goto E
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	cE = eQ
	cF = eR
	cG = b
	cH = eT
	cI = eU
	cJ = q
	cK = eV
	cL = eW
	cM = eX
	cN = eY
	cO = eZ
	cP = e0
	cQ = e1
	cR = e2
	aP = e3
	cS = e4
	cT = e5
E:
	if aP == 0 {
		goto F
	}
	no = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < no {
		goto F
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = np
	if np != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	if cQ == 0 {
		da = cE
		db = cF
		dc = cG
		dd = cH
		de = cI
		df = cJ
		dg = cK
		dh = cL
		di = cM
		dj = cN
		dk = cO
		dl = cP
		dm = cR
		dn = cS
		do = cT
		goto G
	}
	cU = cE
	cV = cF
	cW = cG
	cX = cH
	cY = cI
	cZ = cJ
	c0 = cK
	c1 = cL
	c2 = cM
	c3 = cN
	c4 = cO
	c5 = cP
	c6 = cQ
	c7 = cR
	c8 = cS
	c9 = cT
aa:
	nq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nq {
		da = cU
		db = cV
		dc = cW
		dd = cX
		de = cY
		df = cZ
		dg = c0
		dh = c1
		di = c2
		dj = c3
		dk = c4
		dl = c5
		dm = c7
		dn = c8
		do = c9
		goto G
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = nr
	if nr != 0 {
		da = cU
		db = cV
		dc = cW
		dd = cX
		de = cY
		df = cZ
		dg = c0
		dh = c1
		di = c2
		dj = c3
		dk = c4
		dl = c5
		dm = c7
		dn = c8
		do = c9
		goto G
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	da = cU
	db = cV
	dc = cW
	dd = cX
	de = cY
	df = cZ
	dg = c0
	dh = c1
	di = c2
	dj = c3
	dk = c4
	dl = c5
	dm = c7
	dn = c8
	do = c9
G:
	if do == 0 {
		e6 = da
		e7 = db
		e8 = dc
		e9 = dd
		fa = de
		fb = df
		fc = dg
		fd = dh
		fe = di
		ff = dj
		fg = dk
		fh = dl
		aQ = dm
		fi = dn
		goto H
	}
	br = da
	bs = db
	bt = dc
	bu = dd
	bv = de
	bw = df
	bx = dg
	by = dh
	bz = di
	bA = dj
	bB = dk
	bC = dl
	bD = dm
	bE = dn
	bF = do
I:
	ns = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ns {
		e6 = br
		e7 = bs
		e8 = bt
		e9 = bu
		fa = bv
		fb = bw
		fc = bx
		fd = by
		fe = bz
		ff = bA
		fg = bB
		fh = bC
		aQ = bD
		fi = bE
		goto H
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nt
	if nt != 0 {
		e6 = br
		e7 = bs
		e8 = bt
		e9 = bu
		fa = bv
		fb = bw
		fc = bx
		fd = by
		fe = bz
		ff = bA
		fg = bB
		fh = bC
		aQ = bD
		fi = bE
		goto H
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	e6 = br
	e7 = bs
	e8 = bt
	e9 = bu
	fa = bv
	fb = bw
	fc = bx
	fd = by
	fe = bz
	ff = bA
	fg = bB
	fh = bC
	aQ = bD
	fi = bE
H:
	if aQ == 0 {
		goto J
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nu {
		goto J
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nv
	if nv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	u = e6
	v = e7
	w = fi
	x = e8
	y = e9
	z = fa
	A = fb
	B = fc
	C = fd
	D = fe
	E = ff
	F = fg
	G = fh
	goto c
d:
	aR = ab
	aS = ac
	aT = l2
	aU = ad
	aV = ae
	goto g
B:
	he = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	if fo == 4 {
		goto bM
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dr
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n4
	n5 = m.G15
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	bQ = Fn10635(m, n6, b+84, -2147483647)
	a = m.M
	Fn10620(m, dr)
	a = m.M
	ds = 211
	if bQ == dr {
		ab = l1
		ac = l5
		ad = ds
		ae = dr
		goto d
	}
	bR = 0
	Fn10682(m, bQ, bR, bR)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hg {
		ab = l1
		ac = l5
		ad = ds
		ae = bR
		goto d
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hh
	if hh != 0 {
		ab = l1
		ac = l5
		ad = ds
		ae = bR
		goto d
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	ab = l1
	ac = l5
	ad = ds
	ae = bR
	goto d
bF:
	bP = m.Env.PyNumber_Index(m, ah)
	a = m.M
	if bP == 0 {
		goto bH
	}
	fn = Fn10749(m, bP)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		aW = fn
		goto k
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hd
	if hd != 0 {
		aW = fn
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aW = fn
	goto k
bG:
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if g8&2 != 0 {
		goto bN
	}
	hb = ha
bO:
	aW = hb
	goto k
bN:
	hb = 0 - ha
	goto bO
bM:
	n7 = m.G5
	if l5 == n7 {
		goto bP
	}
	aA = 0
	f = l1
	g = aA
	h = l2
	i = aA
	j = aA
	k = aA
	l = aA
	n = aA
	o = aA
	p = l5
e:
	f2 = 253
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[52])))
	lL = Fn10755(m, s5, p)
	a = m.M
	if 0 <= lL {
		goto bQ
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = f2
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
ac:
	ex = l1
	ey = 216
	ez = m9
	goto C
K:
	t9 = m.G1
	ua = m.G16
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	m.Env.PyErr_SetString(m, ub, t9+42561)
	a = m.M
	ex = gk
	ey = gl
	ez = gm
	goto C
ad:
	cA = l1
	cB = 216
	cC = m7
	cD = m8
	goto l
L:
	aj = 0
	eQ = ge
	eR = aj
	eS = gf
	eT = gg
	eU = gh
	eV = gi
	eW = aj
	eX = aj
	eY = aj
	eZ = aj
	e0 = aj
	e1 = aj
	e2 = aj
	e3 = aj
	e4 = gj
	e5 = aj
	goto bL
ae:
	ge = m2
	gf = m3
	gg = l2
	gh = m4
	gi = m5
	gj = m6
	goto L
af:
	ab = W
	ac = m1
	ad = 220
	ae = h1
	goto d
bP:
	n8 = m.G5
	if l1 == n8 {
		goto bR
	}
	n9 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[53])))
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if hj == 0 {
		goto bS
	}
	ob = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, l1, hi)
	a = m.M
	Y = ob
bT:
	od = m.G5
	if Y != 0 {
		goto bU
	}
	aR = l1
	aS = od
	aT = l2
	aU = 216
	aV = 0
	goto g
ag:
	aK = 0
	f = lJ
	g = aK
	h = l2
	i = aK
	j = aK
	k = aK
	l = aK
	n = aK
	o = aK
	p = lK
	goto e
ah:
	ge = f1
	gf = lG
	gg = l2
	gh = lH
	gi = lI
	gj = f1
	goto L
M:
	f1 = fY
	lG = fZ
	lH = f0
	lI = 0
	goto ah
b:
	aR = r
	aS = r
	aT = l2
	aU = s
	aV = t
	goto g
ai:
	r = lE
	s = lF
	t = 0
	goto b
N:
	ag = 0
	eA = ag
	eB = ep
	eC = fV
	eD = ag
	eE = ag
	eF = ag
	eG = l2
	eH = fW
	eI = ag
	eJ = ag
	eK = ag
	bq = fX
	eL = ag
	eM = ep
	eN = ag
	eO = ag
	eP = ag
	goto D
O:
	aR = eo
	aS = eo
	aT = aC
	aU = 227
	aV = 0
	goto g
aj:
	r = lD
	s = 232
	t = fC
	goto b
a:
	u = c
	v = P
	w = c
	x = b
	y = c
	z = d
	A = q
	B = Q
	C = e
	D = R
	E = S
	F = T
	G = U
	goto c
ak:
	lC = 0
	cU = en
	cV = P
	cW = b
	cX = en
	cY = lA
	cZ = q
	c0 = Q
	c1 = as
	c2 = R
	c3 = S
	c4 = T
	c5 = U
	c6 = lB
	c7 = lC
	c8 = en
	c9 = lC
	goto aa
al:
	cU = em
	cV = P
	cW = b
	cX = em
	cY = lw
	cZ = q
	c0 = Q
	c1 = as
	c2 = R
	c3 = S
	c4 = T
	c5 = U
	c6 = lx
	c7 = ly
	c8 = em
	c9 = lz
	goto aa
am:
	eA = U
	eB = el
	eC = lq
	eD = S
	eE = T
	eF = R
	eG = el
	eH = lr
	eI = as
	eJ = ls
	eK = 0
	bq = lt
	eL = lu
	eM = el
	eN = lv
	eO = P
	eP = Q
	goto D
m:
	s3 = m.G5
	m.Env.X_Py_Dealloc(m, s3)
	a = m.M
	f = eb
	g = ec
	h = ed
	i = ee
	j = ef
	k = eg
	l = eh
	n = ei
	o = ej
	p = ek
	goto e
bR:
	o3 = m.G5
	if l3 == o3 {
		goto bV
	}
	il = m.Env.PyObject_Size(m, l3)
	a = m.M
	fu = 0
	o4 = m.G5
	if il == 16 {
		goto bW
	}
	if il != -1 {
		goto bX
	}
	r = o4
	s = 222
	t = fu
	goto b
bS:
	oc = m.Env.PyObject_GetAttr(m, l1, hi)
	a = m.M
	Y = oc
	goto bT
bU:
	oe = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[54])))
	of = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(of)+64))
	if hl == 0 {
		goto bY
	}
	og = m.G1
	oh = m.Env.Py_EnterRecursiveCall(m, og+10679)
	a = m.M
	if oh != 0 {
		m9 = Y
		goto ac
	}
	hm = 0
	hn = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, Y, hk, hm)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hn != 0 {
		at = hn
		goto an
	}
	ho = 216
	bS = 0
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi != 0 {
		bi = l1
		bj = bS
		bk = ho
		az = Y
		bl = bS
		bm = bS
		bn = hm
		bo = bS
		bp = bS
		goto h
	}
	gk = l1
	gl = ho
	gm = Y
	goto K
an:
	hq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hq {
		goto ao
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hr
	if hr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ao:
	oj = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[53])))
	ok = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if ht == 0 {
		goto bZ
	}
	ol = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, at, hs)
	a = m.M
	Z = ol
b0:
	on = m.G5
	if Z != 0 {
		goto b1
	}
	m2 = l1
	m3 = at
	m4 = 216
	m5 = 0
	m6 = on
	goto ae
bY:
	fp = 0
	hp = m.Env.PyObject_Call(m, Y, hk, fp)
	a = m.M
	if hp == fp {
		m7 = Y
		m8 = fp
		goto ad
	}
	at = hp
	goto an
bZ:
	om = m.Env.PyObject_GetAttr(m, at, hs)
	a = m.M
	Z = om
	goto b0
b1:
	hu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ap:
	oo = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[55])))
	op = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(op)+64))
	if hx == 0 {
		goto b2
	}
	oq = m.G1
	or = m.Env.Py_EnterRecursiveCall(m, oq+10679)
	a = m.M
	if or != 0 {
		m9 = Z
		goto ac
	}
	hy = 0
	hz = m.T0[hx].(func(*base.Module, int32, int32, int32) int32)(m, Z, hw, hy)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hz != 0 {
		I = hz
		goto aq
	}
	hA = 216
	aX = 0
	os = m.Env.PyErr_Occurred(m)
	a = m.M
	if os == aX {
		gk = l1
		gl = hA
		gm = Z
		goto K
	}
	bi = l1
	bj = aX
	bk = hA
	az = Z
	bl = aX
	bm = aX
	bn = hy
	bo = aX
	bp = aX
	goto h
aq:
	hC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hC {
		goto ar
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hD
	if hD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	hE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hE {
		goto as
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hF
	if hF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
as:
	hG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hG + 1
b3:
	hH = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	hI = 0
	au = m.Env.PyObject_VectorcallMethod(m, ou, b+80, int32(-2147483646), hI)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hJ {
		goto at
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hK
	if hK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	ov = m.G5
	if au != 0 {
		goto b4
	}
	aR = I
	aS = ov
	aT = l2
	aU = 217
	aV = hI
	goto g
b2:
	fq = 0
	hB = m.Env.PyObject_Call(m, Z, hw, fq)
	a = m.M
	if hB == fq {
		m7 = Z
		m8 = fq
		goto ad
	}
	I = hB
	goto aq
b4:
	ow = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[53])))
	ox = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if hM == 0 {
		goto b5
	}
	oy = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, au, hL)
	a = m.M
	aa = oy
b6:
	oA = m.G5
	if aa != 0 {
		goto b7
	}
	m2 = I
	m3 = au
	m4 = 217
	m5 = 0
	m6 = oA
	goto ae
b5:
	oz = m.Env.PyObject_GetAttr(m, au, hL)
	a = m.M
	aa = oz
	goto b6
b7:
	hN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hN {
		goto au
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hO
	if hO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	oB = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[58])))
	oC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(oC)+64))
	if hQ == 0 {
		goto b8
	}
	oD = m.G1
	oE = m.Env.Py_EnterRecursiveCall(m, oD+10679)
	a = m.M
	if oE == 0 {
		goto b9
	}
	cA = I
	cB = 217
	cC = aa
	cD = 0
	goto l
av:
	hW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hW {
		goto aw
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hX
	if hX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	hY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hY {
		goto ax
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hZ
	if hZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	h0 = m.Env.PyObject_Size(m, W)
	a = m.M
	h1 = 0
	oG = m.G5
	if h0 == 32 {
		goto ca
	}
	if h0 != -1 {
		goto cb
	}
	ab = W
	ac = oG
	ad = 218
	ae = h1
	goto d
b8:
	hU = 0
	hV = m.Env.PyObject_Call(m, aa, hP, hU)
	a = m.M
	if hV != 0 {
		W = hV
		goto av
	}
	cA = I
	cB = 217
	cC = aa
	cD = hU
	goto l
b9:
	hR = 0
	hS = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, aa, hP, hR)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hS != 0 {
		W = hS
		goto av
	}
	hT = 217
	aY = 0
	oF = m.Env.PyErr_Occurred(m)
	a = m.M
	if oF == aY {
		gk = I
		gl = hT
		gm = aa
		goto K
	}
	bi = I
	bj = aY
	bk = hT
	az = aa
	bl = aY
	bm = aY
	bn = hR
	bo = aY
	bp = aY
	goto h
ca:
	h4 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[59])))
	fr = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[60])))
	oQ = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, oP, fr, oQ)
	a = m.M
	if bV == 0 {
		goto cc
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h5 {
		ak = bV
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = h5 + 1
	ak = bV
ay:
	oW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	oX = m.G28
	if oW == oX {
		goto cd
	}
	ic = -2147483646
	aZ = 0
	bW = ak
	id = b + 84
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oZ
	dv = Fn10635(m, bW, id, ic)
	a = m.M
	if aZ == 0 {
		goto P
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ie {
		goto P
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ig
	if ig != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
P:
	ih = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ih {
		goto az
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ii
	if ii != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
az:
	o0 = m.G5
	if dv != 0 {
		goto cf
	}
	ab = W
	ac = o0
	ad = 220
	ae = 0
	goto d
cb:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dt
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oI
	oJ = m.G35
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	bT = Fn10635(m, oK, b+84, -2147483647)
	a = m.M
	Fn10620(m, dt)
	a = m.M
	du = 219
	oL = m.G5
	if bT == dt {
		ab = W
		ac = oL
		ad = du
		ae = dt
		goto d
	}
	bU = 0
	Fn10682(m, bT, bU, bU)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	oM = m.G5
	if 1073741823 < h2 {
		ab = W
		ac = oM
		ad = du
		ae = bU
		goto d
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h3
	oN = m.G5
	if h3 != 0 {
		ab = W
		ac = oN
		ad = du
		ae = bU
		goto d
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	oO = m.G5
	ab = W
	ac = oO
	ad = du
	ae = bU
	goto d
cc:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto cg
	}
	oR = m.G17
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.G5
	oU = m.Env.PyErr_GivenExceptionMatches(m, h6, oS)
	a = m.M
	if oU == 0 {
		m1 = oT
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	oV = m.G5
	h7 = Fn10651(m, fr)
	a = m.M
	if h7 == 0 {
		m1 = oV
		goto af
	}
	ak = h7
	goto ay
cd:
	fs = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < h8 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = h8 + 1
ch:
	h9 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < h9 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = h9 + 1
ci:
	ia = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ia {
		goto aA
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ib
	if ib != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	ic = 3
	aZ = ft
	bW = fs
	id = b + 80
	goto ce
cf:
	o1 = m.G5
	ij = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < ij {
		lJ = W
		lK = dv
		goto ag
	}
	o2 = m.G5
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(o2))) = ik
	L = 0
	if ik == L {
		eb = W
		ec = L
		ed = l2
		ee = L
		ef = L
		eg = L
		eh = L
		ei = L
		ej = L
		ek = dv
		goto m
	}
	f = W
	g = L
	h = l2
	i = L
	j = L
	k = L
	l = L
	n = L
	o = L
	p = dv
	goto e
bV:
	p7 = m.G5
	if l2 == p7 {
		goto cj
	}
	jk = m.Env.PyObject_Size(m, l2)
	a = m.M
	fC = 0
	p8 = m.G5
	if jk == 16 {
		goto ck
	}
	if jk != -1 {
		goto cl
	}
	r = p8
	s = 229
	t = fC
	goto b
bW:
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[63])))
	if pe == 0 {
		goto aB
	}
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[64])))
	ph = m.G5
	a0 = Fn10633(m, pg)
	a = m.M
	if a0 != 0 {
		goto cm
	}
	r = ph
	s = 224
	t = fu
	goto b
bX:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dw
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o6
	o7 = m.G35
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	bX = Fn10635(m, o8, b+84, -2147483647)
	a = m.M
	Fn10620(m, dw)
	a = m.M
	dx = 223
	o9 = m.G5
	if bX == dw {
		r = o9
		s = dx
		t = dw
		goto b
	}
	bY = 0
	Fn10682(m, bX, bY, bY)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(bX)))
	pa = m.G5
	if 1073741823 < im {
		r = pa
		s = dx
		t = bY
		goto b
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = in
	pb = m.G5
	if in != 0 {
		r = pb
		s = dx
		t = bY
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	pc = m.G5
	r = pc
	s = dx
	t = bY
	goto b
aB:
	pp = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[66])))
	it = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+52))
	iv = *(*int32)(unsafe.Add(a, uint32(it)+56))
	if iv == 0 {
		goto aC
	}
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if iw == 0 {
		goto aC
	}
	pq = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, l3, fv)
	a = m.M
	al = pq
aD:
	pu = m.G5
	if al != 0 {
		goto cn
	}
	r = pu
	s = 225
	t = fu
	goto b
cm:
	io = m.Env.PyObject_IsInstance(m, l3, a0)
	a = m.M
	pi = m.G5
	if io == -1 {
		fY = pi
		fZ = a0
		f0 = 224
		goto M
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ip {
		goto aE
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iq
	if iq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aE:
	if io != 0 {
		goto aB
	}
	dy = 224
	pj = m.G5
	bZ = m.Env.PyObject_Repr(m, l3)
	a = m.M
	if bZ == 0 {
		lE = pj
		lF = dy
		goto ai
	}
	dz = 0
	pk = m.G44
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	Fn10682(m, pl, bZ, dz)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(bZ)))
	pm = m.G5
	if 1073741823 < ir {
		r = pm
		s = dy
		t = dz
		goto b
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = is
	pn = m.G5
	if is != 0 {
		r = pn
		s = dy
		t = dz
		goto b
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	po = m.G5
	r = po
	s = dy
	t = dz
	goto b
aC:
	if iu == 0 {
		goto co
	}
	pr = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	if pr != 0 {
		ps = Fn10750(m, l3, fv)
		a = m.M
		al = ps
		goto aD
	}
co:
	pt = Fn10751(m, l3, fv)
	a = m.M
	al = pt
	goto aD
cn:
	pv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[67])))
	ix = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+52))
	iz = *(*int32)(unsafe.Add(a, uint32(ix)+56))
	if iz == 0 {
		goto aF
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	if iA == 0 {
		goto aF
	}
	pw = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, l3, fw)
	a = m.M
	av = pw
aG:
	pA = m.G5
	if av != 0 {
		goto cp
	}
	fY = pA
	fZ = al
	f0 = 225
	goto M
aF:
	if iy == 0 {
		goto cq
	}
	px = *(*int32)(unsafe.Add(a, uint32(iy)+12))
	if px != 0 {
		py = Fn10750(m, l3, fw)
		a = m.M
		av = py
		goto aG
	}
cq:
	pz = Fn10751(m, l3, fw)
	a = m.M
	av = pz
	goto aG
cp:
	pB = m.G5
	aB = Fn10752(m, al, av)
	a = m.M
	if aB == 0 {
		fV = al
		fW = 225
		fX = av
		ep = pB
		goto N
	}
	iB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iB {
		goto aH
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iC
	if iC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	iD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iD {
		goto aI
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iE
	if iE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aI:
	pC = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[68])))
	iF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+52))
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+56))
	if iH == 0 {
		goto aJ
	}
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if iI == 0 {
		goto aJ
	}
	pD = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, l3, fx)
	a = m.M
	aw = pD
aK:
	iJ = 0
	pH = m.G5
	if aw != 0 {
		goto cr
	}
	cA = pH
	cB = 226
	cC = aB
	cD = iJ
	goto l
aJ:
	if iG == 0 {
		goto cs
	}
	pE = *(*int32)(unsafe.Add(a, uint32(iG)+12))
	if pE != 0 {
		pF = Fn10750(m, l3, fx)
		a = m.M
		aw = pF
		goto aK
	}
cs:
	pG = Fn10751(m, l3, fx)
	a = m.M
	aw = pG
	goto aK
cr:
	pI = m.G5
	ax = Fn10752(m, aB, aw)
	a = m.M
	if ax == 0 {
		iK = 0
		na = pI
		nb = 225
		nc = aB
		nd = iK
		ne = iK
		nf = iJ
		ng = aw
		goto bI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iL {
		goto aL
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iM
	if iM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aL:
	iN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iN {
		goto aM
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iO
	if iO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aM:
	iP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+56))
	if iQ == 0 {
		goto ct
	}
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	if iR != 0 {
		goto cu
	}
ct:
	pJ = *(*int32)(unsafe.Add(a, uint32(iP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pJ
	pK = m.G1
	pL = m.G15
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_Format(m, pM, pK+60018, b+64)
	a = m.M
	pO = m.G5
	f1 = pO
	lG = ax
	lH = 226
	lI = 0
	goto ah
cu:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[69])))
	pR = m.G5
	a1 = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, l3, pQ)
	a = m.M
	if a1 == 0 {
		fY = pR
		fZ = ax
		f0 = 226
		goto M
	}
	pS = m.G5
	aC = Fn10752(m, ax, a1)
	a = m.M
	if aC == 0 {
		fV = ax
		fW = 226
		fX = a1
		ep = pS
		goto N
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iS {
		goto aN
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iT
	if iT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	iU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iU {
		goto aO
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iV
	if iV != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aO:
	iW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < iW {
		goto aP
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = iX
	if iX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aP:
	iY = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[59])))
	fy = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[60])))
	pU = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, pT, fy, pU)
	a = m.M
	if b0 == 0 {
		goto cv
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iZ {
		am = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iZ + 1
	am = b0
aQ:
	p0 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[70])))
	p1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if i3 == 0 {
		goto cw
	}
	p2 = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, am, i2)
	a = m.M
	an = p2
cx:
	i4 = m.G5
	if an != 0 {
		goto cy
	}
	ge = i4
	gf = am
	gg = aC
	gh = 227
	gi = 0
	gj = i4
	goto L
cv:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto cz
	}
	pV = m.G17
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.G5
	pY = m.Env.PyErr_GivenExceptionMatches(m, i0, pW)
	a = m.M
	if pY == 0 {
		eo = pX
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	pZ = m.G5
	i1 = Fn10651(m, fy)
	a = m.M
	if i1 == 0 {
		eo = pZ
		goto O
	}
	am = i1
	goto aQ
cw:
	p3 = m.Env.PyObject_GetAttr(m, am, i2)
	a = m.M
	an = p3
	goto cx
cy:
	i5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i5 {
		goto aR
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i6
	if i6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aR:
	p4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p5 = m.G28
	if p4 == p5 {
		goto cA
	}
	a2 = 0
	jb = -2147483647
	b1 = an
	jc = b + 84
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	dA = Fn10635(m, b1, jc, jb)
	a = m.M
	if a2 == 0 {
		goto Q
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jd {
		goto Q
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = je
	if je != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Q:
	jf = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jf {
		goto aS
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jg
	if jg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aS:
	p6 = m.G5
	if dA == 0 {
		eo = p6
		goto O
	}
	jh = m.G5
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	if ji <= 1073741823 {
		goto cC
	}
	aD = 0
	f = jh
	g = aD
	h = aC
	i = aD
	j = aD
	k = aD
	l = aD
	n = aD
	o = aD
	p = dA
	goto e
cA:
	fz = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(an)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < i7 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = i7 + 1
cD:
	i8 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < i8 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = i8 + 1
cE:
	i9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i9 {
		goto aT
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ja
	if ja != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aT:
	a2 = fA
	jb = 2
	b1 = fz
	jc = b + 80
	goto cB
cC:
	fB = m.G5
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = jj
	N = 0
	if jj == N {
		eb = fB
		ec = N
		ed = aC
		ee = N
		ef = N
		eg = N
		eh = N
		ei = N
		ej = N
		ek = dA
		goto m
	}
	f = fB
	g = N
	h = aC
	i = N
	j = N
	k = N
	l = N
	n = N
	o = N
	p = dA
	goto e
cj:
	aE = 0
	dG = m.G5
	if l4 == dG {
		f = dG
		g = aE
		h = dG
		i = aE
		j = aE
		k = aE
		l = aE
		n = aE
		o = aE
		p = dG
		goto e
	}
	jN = m.Env.PyObject_Size(m, l4)
	a = m.M
	fH = 0
	qI = m.G5
	if jN == 6 {
		goto cF
	}
	if jN != -1 {
		goto cG
	}
	af = qI
	aq = 234
	ar = fH
f:
	aR = af
	aS = af
	aT = af
	aU = aq
	aV = ar
	goto g
ck:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[63])))
	if qi == 0 {
		goto aU
	}
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[64])))
	ql = m.G5
	a3 = Fn10633(m, qk)
	a = m.M
	if a3 != 0 {
		goto cH
	}
	r = ql
	s = 231
	t = fC
	goto b
cl:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dB
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qa
	qb = m.G35
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	b2 = Fn10635(m, qc, b+84, -2147483647)
	a = m.M
	Fn10620(m, dB)
	a = m.M
	dC = 230
	qd = m.G5
	if b2 == dB {
		r = qd
		s = dC
		t = dB
		goto b
	}
	b3 = 0
	Fn10682(m, b2, b3, b3)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(b2)))
	qe = m.G5
	if 1073741823 < jl {
		r = qe
		s = dC
		t = b3
		goto b
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jm
	qf = m.G5
	if jm != 0 {
		r = qf
		s = dC
		t = b3
		goto b
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	qg = m.G5
	r = qg
	s = dC
	t = b3
	goto b
aU:
	js = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[59])))
	fD = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[60])))
	qu = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, qt, fD, qu)
	a = m.M
	if b5 == 0 {
		goto cI
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jt {
		ao = b5
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jt + 1
	ao = b5
aV:
	qA = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[70])))
	qB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(qB)+72))
	if jx == 0 {
		goto cJ
	}
	qC = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, ao, jw)
	a = m.M
	ap = qC
cK:
	qE = m.G5
	if ap != 0 {
		goto cL
	}
	fV = 0
	fW = 232
	fX = ao
	ep = qE
	goto N
cH:
	jn = m.Env.PyObject_IsInstance(m, l2, a3)
	a = m.M
	qm = m.G5
	if jn == -1 {
		ex = qm
		ey = 231
		ez = a3
		goto C
	}
	jo = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jo {
		goto aW
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jp
	if jp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aW:
	if jn != 0 {
		goto aU
	}
	dD = 231
	qn = m.G5
	b4 = m.Env.PyObject_Repr(m, l2)
	a = m.M
	if b4 == 0 {
		lE = qn
		lF = dD
		goto ai
	}
	dE = 0
	qo = m.G44
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	Fn10682(m, qp, b4, dE)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(b4)))
	qq = m.G5
	if 1073741823 < jq {
		r = qq
		s = dD
		t = dE
		goto b
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jr
	qr = m.G5
	if jr != 0 {
		r = qr
		s = dD
		t = dE
		goto b
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	qs = m.G5
	r = qs
	s = dD
	t = dE
	goto b
cI:
	ju = m.Env.PyErr_Occurred(m)
	a = m.M
	if ju == 0 {
		goto cM
	}
	qv = m.G17
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = m.G5
	qy = m.Env.PyErr_GivenExceptionMatches(m, ju, qw)
	a = m.M
	if qy == 0 {
		lD = qx
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	qz = m.G5
	jv = Fn10651(m, fD)
	a = m.M
	if jv == 0 {
		lD = qz
		goto aj
	}
	ao = jv
	goto aV
cJ:
	qD = m.Env.PyObject_GetAttr(m, ao, jw)
	a = m.M
	ap = qD
	goto cK
cL:
	jy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jy {
		goto aX
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jz
	if jz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	qF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	qG = m.G28
	if qF == qG {
		goto cN
	}
	jE = b + 84
	b6 = ap
	a4 = 0
	jF = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	dF = Fn10635(m, b6, jE, jF)
	a = m.M
	if a4 == 0 {
		goto R
	}
	jG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jG {
		goto R
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jH
	if jH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
R:
	jI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jI {
		goto aY
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jJ
	if jJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aY:
	qH = m.G5
	if dF != 0 {
		goto cP
	}
	r = qH
	s = 232
	t = 0
	goto b
cN:
	fE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < jA {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = jA + 1
cQ:
	jB = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < jB {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = jB + 1
cR:
	jC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jC {
		goto aZ
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jD
	if jD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	jE = b + 80
	b6 = fE
	a4 = fF
	jF = 2
	goto cO
cP:
	jK = m.G5
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < jL {
		lJ = jK
		lK = dF
		goto ag
	}
	fG = m.G5
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = jM
	O = 0
	if jM == O {
		eb = fG
		ec = O
		ed = l2
		ee = O
		ef = O
		eg = O
		eh = O
		ei = O
		ej = O
		ek = dF
		goto m
	}
	f = fG
	g = O
	h = l2
	i = O
	j = O
	k = O
	l = O
	n = O
	o = O
	p = dF
	goto e
i:
	kj = 0
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[52])))
	kk = Fn10755(m, rp, Q)
	a = m.M
	kl = 238
	rq = m.G5
	if kk < kj {
		c = rq
		d = kl
		e = kj
		goto a
	}
	if kk == 0 {
		goto cS
	}
	km = 0
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[72])))
	kn = Fn10756(m, Q, rs)
	a = m.M
	rt = m.G5
	if kn < km {
		c = rt
		d = kl
		e = km
		goto a
	}
	if kn != 0 {
		goto cT
	}
cS:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dY
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rv
	rw = m.G35
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	cf = Fn10635(m, rx, b+84, -2147483647)
	a = m.M
	Fn10620(m, dY)
	a = m.M
	dZ = 239
	ry = m.G5
	if cf == dY {
		c = ry
		d = dZ
		e = dY
		goto a
	}
	cg = 0
	Fn10682(m, cf, cg, cg)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(cf)))
	rz = m.G5
	if 1073741823 < ko {
		c = rz
		d = dZ
		e = cg
		goto a
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kp
	rA = m.G5
	if kp != 0 {
		c = rA
		d = dZ
		e = cg
		goto a
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	rB = m.G5
	c = rB
	d = dZ
	e = cg
	goto a
cF:
	jQ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	qR = m.G29
	if jQ == qR {
		goto cU
	}
	qS = m.G12
	if jQ != qS {
		goto cV
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jR != 6 {
		b9 = jR
		goto a0
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jT {
		fI = jS
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jT + 1
	qT = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	fI = qT
cW:
	dK = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jU {
		fJ = fI
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jU + 1
	qU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	fJ = qU
cX:
	dL = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jV {
		fK = fJ
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jV + 1
	qV = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	fK = qV
cY:
	dM = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jW {
		fL = fK
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jW + 1
	qW = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	fL = qW
cZ:
	dN = *(*int32)(unsafe.Add(a, uint32(fL)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < jX {
		jY = fL
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = jX + 1
	qX = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	jY = qX
c0:
	dO = *(*int32)(unsafe.Add(a, uint32(jY)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jZ {
		P = dK
		Q = dJ
		R = dL
		S = dO
		T = dN
		U = dM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jZ + 1
	P = dK
	Q = dJ
	R = dL
	S = dO
	T = dN
	U = dM
	goto i
cG:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dH
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qK
	qL = m.G35
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	b7 = Fn10635(m, qM, b+84, -2147483647)
	a = m.M
	Fn10620(m, dH)
	a = m.M
	dI = 235
	qN = m.G5
	if b7 == dH {
		af = qN
		aq = dI
		ar = dH
		goto f
	}
	b8 = 0
	Fn10682(m, b7, b8, b8)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(b7)))
	qO = m.G5
	if 1073741823 < jO {
		af = qO
		aq = dI
		ar = b8
		goto f
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jP
	qP = m.G5
	if jP != 0 {
		af = qP
		aq = dI
		ar = b8
		goto f
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	qQ = m.G5
	af = qQ
	aq = dI
	ar = b8
	goto f
cV:
	q8 = m.G5
	J = m.Env.PyObject_GetIter(m, l4)
	a = m.M
	if J != 0 {
		goto c1
	}
	af = q8
	aq = 236
	ar = fH
	goto f
c2:
	dP = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	j4 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < j4 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = j4 + 1
c3:
	dQ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	j5 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < j5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = j5 + 1
c4:
	dR = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	j6 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < j6 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = j6 + 1
c5:
	dS = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	j7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < j7 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = j7 + 1
c6:
	dT = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	j8 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < j8 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = j8 + 1
c7:
	dU = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	j9 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < j9 {
		P = dQ
		Q = dP
		R = dR
		S = dU
		T = dT
		U = dS
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = j9 + 1
	P = dQ
	Q = dP
	R = dR
	S = dU
	T = dT
	U = dS
	goto i
a0:
	if b9 < 7 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	qY = m.G1
	qZ = m.G35
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, qY+102482, b+16)
	a = m.M
	q2 = m.G5
	af = q2
	aq = 236
	ar = fH
	goto f
cU:
	j0 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j0 == 6 {
		goto c2
	}
	b9 = j0
	goto a0
c8:
	fM = 0
	j1 = 236
	q3 = m.G5
	if b9 < fM {
		af = q3
		aq = j1
		ar = fM
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	j2 = m.G1
	if b9 == 1 {
		goto c9
	}
	j3 = 21592
da:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j2 + j3
	q4 = m.G35
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, j2+44210, b+32)
	a = m.M
	q7 = m.G5
	af = q7
	aq = j1
	ar = fM
	goto f
c9:
	j3 = 102944
	goto da
c1:
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ra)+112))
	ca = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ca != 0 {
		goto db
	}
	cb = 0
	cd = q9 + 21592
	ce = cb
	a6 = cb
	a7 = cb
	a8 = cb
	a9 = cb
n:
	kg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kg {
		goto a1
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kh
	if kh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a1:
	rj = Fn10754(m)
	a = m.M
	if rj != 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	rk = m.G1
	rl = m.G35
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.Env.PyErr_Format(m, rm, rk+44210, b+48)
	a = m.M
dc:
	ki = 236
	dW = 0
	dX = m.G5
	if ca != 0 {
		bi = dX
		bj = a6
		bk = ki
		az = ca
		bl = dW
		bm = a7
		bn = dW
		bo = a8
		bp = a9
		goto h
	}
	gp = dX
	gq = a6
	gr = dX
	gs = ki
	gt = a7
	gu = dW
	gv = a8
	gw = a9
	gx = dX
	gy = dW
	goto bJ
db:
	rb = m.G1
	fN = 0
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if aG != 0 {
		goto dd
	}
	ka = rb + 102944
	kb = 1
	kc = 0
de:
	kd = 0
	cd = ka
	ce = kb
	a6 = kc
	a7 = fN
	a8 = kd
	a9 = kd
	goto n
df:
	rd = m.G1
	cc = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if cc != 0 {
		goto dg
	}
	cd = rd + 21592
	ce = 3
	a6 = aG
	a7 = fN
	a8 = 0
	a9 = a5
	goto n
dd:
	rc = m.G1
	a5 = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if a5 != 0 {
		goto df
	}
	ka = rc + 21592
	kb = 2
	kc = aG
	goto de
dg:
	re = m.G1
	dV = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if dV == 0 {
		cd = re + 21592
		ce = 4
		a6 = aG
		a7 = fN
		a8 = cc
		a9 = a5
		goto n
	}
	rf = m.G1
	fO = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if fO == 0 {
		cd = rf + 21592
		ce = 5
		a6 = aG
		a7 = dV
		a8 = cc
		a9 = a5
		goto n
	}
	rg = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	rh = Fn10753(m, rg, 6)
	a = m.M
	ri = m.G5
	if !(0 <= rh) {
		bi = ri
		bj = aG
		bk = 236
		az = ca
		bl = fO
		bm = dV
		bn = J
		bo = cc
		bp = a5
		goto h
	}
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto a2
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a2:
	P = aG
	Q = ca
	R = a5
	S = fO
	T = dV
	U = cc
	goto i
cT:
	kq = 0
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[52])))
	kr = Fn10755(m, rD, P)
	a = m.M
	ks = 240
	rE = m.G5
	if kr < kq {
		c = rE
		d = ks
		e = kq
		goto a
	}
	if kr == 0 {
		goto dh
	}
	kt = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[75])))
	ku = Fn10757(m, P, rG)
	a = m.M
	rH = m.G5
	if ku < kt {
		c = rH
		d = ks
		e = kt
		goto a
	}
	if ku != 0 {
		goto di
	}
dh:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rJ
	rK = m.G35
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	ch = Fn10635(m, rL, b+84, -2147483647)
	a = m.M
	Fn10620(m, d0)
	a = m.M
	d1 = 241
	rM = m.G5
	if ch == d0 {
		c = rM
		d = d1
		e = d0
		goto a
	}
	ci = 0
	Fn10682(m, ch, ci, ci)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(ch)))
	rN = m.G5
	if 1073741823 < kv {
		c = rN
		d = d1
		e = ci
		goto a
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kw
	rO = m.G5
	if kw != 0 {
		c = rO
		d = d1
		e = ci
		goto a
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	rP = m.G5
	c = rP
	d = d1
	e = ci
	goto a
di:
	kx = 0
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[52])))
	ky = Fn10755(m, rR, R)
	a = m.M
	kz = 242
	rS = m.G5
	if ky < kx {
		c = rS
		d = kz
		e = kx
		goto a
	}
	if ky == 0 {
		goto dj
	}
	kA = 0
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[75])))
	kB = Fn10757(m, R, rU)
	a = m.M
	rV = m.G5
	if kB < kA {
		c = rV
		d = kz
		e = kA
		goto a
	}
	if kB != 0 {
		goto dk
	}
dj:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rX
	rY = m.G35
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	cj = Fn10635(m, rZ, b+84, -2147483647)
	a = m.M
	Fn10620(m, d2)
	a = m.M
	d3 = 243
	r0 = m.G5
	if cj == d2 {
		c = r0
		d = d3
		e = d2
		goto a
	}
	ck = 0
	Fn10682(m, cj, ck, ck)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(cj)))
	r1 = m.G5
	if 1073741823 < kC {
		c = r1
		d = d3
		e = ck
		goto a
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kD
	r2 = m.G5
	if kD != 0 {
		c = r2
		d = d3
		e = ck
		goto a
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	r3 = m.G5
	c = r3
	d = d3
	e = ck
	goto a
dk:
	kE = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[52])))
	kF = Fn10755(m, r5, U)
	a = m.M
	kG = 244
	r6 = m.G5
	if kF < kE {
		c = r6
		d = kG
		e = kE
		goto a
	}
	if kF == 0 {
		goto dl
	}
	kH = 0
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[78])))
	kI = Fn10757(m, U, r8)
	a = m.M
	r9 = m.G5
	if kI < kH {
		c = r9
		d = kG
		e = kH
		goto a
	}
	if kI != 0 {
		goto dm
	}
dl:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sb
	sc = m.G35
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	cl = Fn10635(m, sd, b+84, -2147483647)
	a = m.M
	Fn10620(m, d4)
	a = m.M
	d5 = 245
	se = m.G5
	if cl == d4 {
		c = se
		d = d5
		e = d4
		goto a
	}
	cm = 0
	Fn10682(m, cl, cm, cm)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	sf = m.G5
	if 1073741823 < kJ {
		c = sf
		d = d5
		e = cm
		goto a
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kK
	sg = m.G5
	if kK != 0 {
		c = sg
		d = d5
		e = cm
		goto a
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	sh = m.G5
	c = sh
	d = d5
	e = cm
	goto a
dm:
	kL = 0
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[52])))
	kM = Fn10755(m, sj, T)
	a = m.M
	kN = 246
	sk = m.G5
	if kM < kL {
		c = sk
		d = kN
		e = kL
		goto a
	}
	if kM == 0 {
		goto dn
	}
	kO = 0
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[78])))
	kP = Fn10757(m, T, sm)
	a = m.M
	sn = m.G5
	if kP < kO {
		c = sn
		d = kN
		e = kO
		goto a
	}
	if kP != 0 {
		goto do
	}
dn:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d6
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sp
	sq = m.G35
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	cn = Fn10635(m, sr, b+84, -2147483647)
	a = m.M
	Fn10620(m, d6)
	a = m.M
	d7 = 247
	ss = m.G5
	if cn == d6 {
		c = ss
		d = d7
		e = d6
		goto a
	}
	co = 0
	Fn10682(m, cn, co, co)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	st = m.G5
	if 1073741823 < kQ {
		c = st
		d = d7
		e = co
		goto a
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kR
	su = m.G5
	if kR != 0 {
		c = su
		d = d7
		e = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	sv = m.G5
	c = sv
	d = d7
	e = co
	goto a
do:
	kS = 0
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[52])))
	kT = Fn10755(m, sx, S)
	a = m.M
	kU = 248
	sy = m.G5
	if kT < kS {
		c = sy
		d = kU
		e = kS
		goto a
	}
	if kT == 0 {
		goto dp
	}
	fP = 0
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[81])))
	kV = Fn10756(m, S, sA)
	a = m.M
	sB = m.G5
	if kV < fP {
		c = sB
		d = kU
		e = fP
		goto a
	}
	if kV != 0 {
		goto dq
	}
dp:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sD
	sE = m.G35
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	cp = Fn10635(m, sF, b+84, -2147483647)
	a = m.M
	Fn10620(m, d8)
	a = m.M
	d9 = 249
	sG = m.G5
	if cp == d8 {
		c = sG
		d = d9
		e = d8
		goto a
	}
	cq = 0
	Fn10682(m, cp, cq, cq)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(cp)))
	sH = m.G5
	if 1073741823 < kW {
		c = sH
		d = d9
		e = cq
		goto a
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kX
	sI = m.G5
	if kX != 0 {
		c = sI
		d = d9
		e = cq
		goto a
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	sJ = m.G5
	c = sJ
	d = d9
	e = cq
	goto a
dq:
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[83])))
	sM = m.G5
	ba = Fn10758(m, U, sL, 8)
	a = m.M
	if ba == 0 {
		c = sM
		d = 250
		e = fP
		goto a
	}
	fQ = m.G5
	kY = 0
	as = Fn10759(m, ba, T, kY)
	a = m.M
	if as == 0 {
		br = fQ
		bs = P
		bt = b
		bu = fQ
		bv = 250
		bw = q
		bx = Q
		by = 0
		bz = R
		bA = S
		bB = T
		bC = U
		bD = kY
		bE = fQ
		bF = ba
		goto I
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kZ {
		goto a3
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = k0
	if k0 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a3:
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[84])))
	sP = m.G5
	aH = m.Env.PyNumber_Lshift(m, Q, sO)
	a = m.M
	if aH == 0 {
		c = sP
		d = 251
		e = as
		goto a
	}
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[85])))
	k1 = 251
	sS = m.G5
	bb = m.Env.PyNumber_Lshift(m, P, sR)
	a = m.M
	if bb == 0 {
		en = sS
		lA = k1
		lB = aH
		goto ak
	}
	fR = 0
	sT = m.G5
	aI = Fn10759(m, aH, bb, fR)
	a = m.M
	if aI == fR {
		em = sT
		lw = k1
		lx = aH
		ly = fR
		lz = bb
		goto al
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < k2 {
		goto a4
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = k3
	if k3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a4:
	k4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k4 {
		goto a5
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k5
	if k5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a5:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[86])))
	sW = m.G5
	bc = m.Env.PyNumber_Lshift(m, R, sV)
	a = m.M
	if bc != 0 {
		goto dr
	}
	li = 0
	lj = 252
	lk = aI
	ll = sW
ds:
	fT = 0
	lq = li
	lr = lj
	ls = fT
	lt = lk
	lu = fT
	el = ll
	lv = fT
	goto am
dt:
	lm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lm {
		goto a6
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ln
	if ln != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a6:
	fU = m.G5
	lo = *(*int32)(unsafe.Add(a, uint32(fU)))
	if lo <= 1073741823 {
		goto du
	}
	f = fU
	g = P
	h = fU
	i = Q
	j = as
	k = R
	l = S
	n = T
	o = U
	p = ea
	goto e
dr:
	sX = m.G5
	k6 = 0
	aJ = Fn10759(m, aI, bc, k6)
	a = m.M
	if aJ == 0 {
		k7 = 0
		lq = k6
		lr = 251
		ls = k7
		lt = aI
		lu = k7
		el = sX
		lv = bc
		goto am
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < k8 {
		goto a7
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = k9
	if k9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a7:
	la = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < la {
		goto a8
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lb
	if lb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a8:
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[87])))
	lc = 252
	s0 = m.G5
	bd = Fn10758(m, as, sZ, 48)
	a = m.M
	if bd == 0 {
		en = s0
		lA = lc
		lB = aJ
		goto ak
	}
	fS = 0
	s1 = m.G5
	be = Fn10759(m, aJ, bd, fS)
	a = m.M
	if be == fS {
		em = s1
		lw = lc
		lx = aJ
		ly = fS
		lz = bd
		goto al
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ld {
		goto a9
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = le
	if le != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a9:
	lf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lf {
		goto ba
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lg
	if lg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ba:
	s2 = m.G5
	lh = 0
	ea = Fn10759(m, be, S, lh)
	a = m.M
	if ea != 0 {
		goto dt
	}
	li = lh
	lj = 252
	lk = be
	ll = s2
	goto ds
du:
	cr = m.G5
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lp
	if lp != 0 {
		f = cr
		g = P
		h = cr
		i = Q
		j = as
		k = R
		l = S
		n = T
		o = U
		p = ea
		goto e
	}
	eb = cr
	ec = P
	ed = cr
	ee = Q
	ef = as
	eg = R
	eh = S
	ei = T
	ej = U
	ek = ea
	goto m
bQ:
	if lL == 0 {
		goto bb
	}
	lM = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[59])))
	f3 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[88])))
	s7 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, s6, f3, s7)
	a = m.M
	if cs == 0 {
		goto dv
	}
	lN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lN {
		aL = cs
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = lN + 1
	aL = cs
bc:
	lQ = 0
	lR = Fn10760(m, p, aL)
	a = m.M
	if lQ <= lR {
		goto dw
	}
	br = f
	bs = g
	bt = b
	bu = h
	bv = 253
	bw = q
	bx = i
	by = j
	bz = k
	bA = l
	bB = n
	bC = o
	bD = lQ
	bE = p
	bF = aL
	goto I
dx:
	tf = m.G5
	if l6 != tf {
		goto dy
	}
	ay = p
S:
	t3 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[89])))
	mM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mM {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = mM + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	mN = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t4
	t5 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	ev = m.Env.PyObject_VectorcallMethod(m, t5, b+80, int32(-2147483644), int32(0))
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mO {
		goto bd
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mP
	if mP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bd:
	if ev != 0 {
		goto dA
	}
	u = f
	v = g
	w = ay
	x = b
	y = h
	z = 264
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tc
	eq = 254
	td = m.G35
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	ct = Fn10635(m, te, b+84, -2147483647)
	a = m.M
	if ct != 0 {
		goto dB
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = eq
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dv:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO == 0 {
		goto be
	}
	s8 = m.G17
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = m.Env.PyErr_GivenExceptionMatches(m, lO, s9)
	a = m.M
	if ta != 0 {
		goto dC
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = f2
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
be:
	lP = Fn10651(m, f3)
	a = m.M
	if lP != 0 {
		aL = lP
		goto bc
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = f2
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
dw:
	lS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lS {
		goto bf
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lT
	if lT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bf:
	if lR != 0 {
		goto dx
	}
	goto bb
dB:
	lU = 0
	Fn10682(m, ct, lU, lU)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if !(lV <= 1073741823) {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = eq
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lW
	if lW != 0 {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = eq
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	u = f
	v = g
	w = p
	x = b
	y = h
	z = eq
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
bg:
	u = f
	v = g
	w = p
	x = b
	y = h
	z = 259
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dy:
	lX = 256
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[93])))
	lY = Fn10755(m, th, l6)
	a = m.M
	if !(0 <= lY) {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = lX
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	if lY == 0 {
		goto bh
	}
	ti = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[83])))
	tj = m.G5
	if aM == tj {
		goto bi
	}
	if l6 == aM {
		goto o
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	tk = m.G22
	if lZ != tk {
		goto dD
	}
	tl = Fn10761(m, l6, aM)
	a = m.M
	ga = tl
dE:
	if 0 <= ga {
		mg = ga
		goto bj
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = lX
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
o:
	ml = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[59])))
	gb = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[94])))
	ty = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, tx, gb, ty)
	a = m.M
	if cy == 0 {
		goto dF
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mm {
		aN = cy
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = mm + 1
	aN = cy
bk:
	H = Fn10762(m, p, aN, 1)
	a = m.M
	if H != 0 {
		goto dG
	}
	br = f
	bs = g
	bt = b
	bu = h
	bv = 259
	bw = q
	bx = i
	by = j
	bz = k
	bA = l
	bB = n
	bC = o
	bD = 0
	bE = p
	bF = aN
	goto I
bh:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mh
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tu
	tv = m.G35
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	cx = Fn10635(m, tw, b+84, -2147483647)
	a = m.M
	Fn10620(m, mh)
	a = m.M
	es = 257
	if cx != 0 {
		goto dH
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = es
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
bj:
	if mg != 0 {
		goto o
	}
	goto bh
p:
	mg = base.B2i32(er < 1)
	goto bj
T:
	if cw == 0 {
		goto o
	}
	if cu&2 != 0 {
		goto dI
	}
	mf = cw
dJ:
	er = mf
	goto p
dK:
	tr = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	ts = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	cw = tr - ts
	goto T
bi:
	tp = m.Env.PyObject_RichCompare(m, l6, aM, int32(1))
	a = m.M
	tq = Fn10743(m, tp)
	a = m.M
	ga = tq
	goto dE
dD:
	tm = m.G25
	if lZ != tm {
		goto bi
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if cu != f4 {
		goto dL
	}
	cv = int32(uint32(cu) >> 3)
dM:
	if cv == 0 {
		goto o
	}
	if cv == 1 {
		goto dK
	}
	md = cv<<2 + 8
	f6 = l6 + md
	f7 = aM + md
	f8 = cv
dN:
	tn = *(*int32)(unsafe.Add(a, uint32(f6)))
	to = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = tn - to
	if uint32(f8) < 2 {
		cw = f9
		goto T
	}
	me = -4
	if f9 == 0 {
		f6 = f6 + me
		f7 = f7 + me
		f8 = f8 + -1
		goto dN
	}
	cw = f9
	goto T
dL:
	l8 = 3
	f5 = cu & l8
	l9 = f4 & l8
	if !(uint32(f5) <= uint32(l9)) {
		er = -1
		goto p
	}
	if !(uint32(l9) <= uint32(f5)) {
		er = 1
		goto p
	}
	ma = 3
	mb = int32(uint32(cu) >> (uint(ma) % 32))
	mc = (mb - int32(uint32(f4)>>(uint(ma)%32))) * (1 - f5)
	if mc != 0 {
		er = mc
		goto p
	}
	cv = mb
	goto dM
dI:
	mf = 0 - cw
	goto dJ
dH:
	mi = 0
	Fn10682(m, cx, mi, mi)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if !(mj <= 1073741823) {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = es
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mk
	if mk != 0 {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = es
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	u = f
	v = g
	w = p
	x = b
	y = h
	z = es
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dF:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto dO
	}
	tz = m.G17
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_GivenExceptionMatches(m, mn, tA)
	a = m.M
	if tB == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	mo = Fn10651(m, gb)
	a = m.M
	if mo == 0 {
		goto bg
	}
	aN = mo
	goto bk
dG:
	mp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mp {
		goto bl
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mq
	if mq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bl:
	mr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mr {
		goto bm
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ms
	if ms != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bm:
	tC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	tD = m.G25
	tE = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[96])))
	if tC != tD {
		goto dP
	}
	tF = m.G5
	if X == tF {
		goto U
	}
	mt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 15 < uint32(mt) {
		goto dQ
	}
	tG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	mu = tG * (1 - mt&3)
	if mu != 0 {
		goto dR
	}
	mv = *(*int32)(unsafe.Add(a, uint32(X)))
	if mv <= 1073741823 {
		goto dS
	}
	aO = X
j:
	if aO == 0 {
		goto bn
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(H)))
	gd = t0
	et = aO
dT:
	if 1073741823 < gd {
		ai = et
		goto q
	}
	mH = gd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mH
	if mH != 0 {
		ai = et
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ai = et
q:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[97])))
	bf = m.Env.PyNumber_Lshift(m, l6, t2)
	a = m.M
	if bf != 0 {
		goto dU
	}
	u = f
	v = g
	w = ai
	x = b
	y = h
	z = 263
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
bo:
	*(*int32)(unsafe.Add(a, uint32(H))) = gc
	gd = gc
	et = H
	goto dT
bn:
	u = f
	v = g
	w = H
	x = b
	y = h
	z = 261
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dP:
	tZ = m.Env.PyNumber_InPlaceOr(m, H, X)
	a = m.M
	aO = tZ
	goto j
U:
	tM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(tM)+48))
	if mC == 0 {
		goto r
	}
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+60))
	if mD == 0 {
		goto r
	}
	tN = m.G42
	mE = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, H, X)
	a = m.M
	if tN != mE {
		aO = mE
		goto j
	}
	tO = m.G42
	mF = *(*int32)(unsafe.Add(a, uint32(tO)))
	if 1073741823 < mF {
		goto r
	}
	tP = m.G42
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(tP))) = mG
	if mG != 0 {
		goto r
	}
	tQ = m.G42
	m.Env.X_Py_Dealloc(m, tQ)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 15740
	tR = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+12))
	tT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = tS
	tV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	tW = m.G15
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, tV+102789, b)
	a = m.M
	goto bn
bp:
	tK = m.G25
	mA = *(*int32)(unsafe.Add(a, uint32(tK)+48))
	if mA == 0 {
		goto U
	}
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+60))
	if mB == 0 {
		goto U
	}
	tL = m.T0[mB].(func(*base.Module, int32, int32) int32)(m, H, X)
	a = m.M
	aO = tL
	goto j
dQ:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if tJ&1 == 0 {
		goto bp
	}
	mz = *(*int32)(unsafe.Add(a, uint32(H)))
	if mz <= 1073741823 {
		goto dV
	}
	ai = H
	goto q
dR:
	mw = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 15 < uint32(mw) {
		goto bp
	}
	tH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	mx = tH * (1 - mw&3)
	if mx != 0 {
		goto dW
	}
	my = *(*int32)(unsafe.Add(a, uint32(H)))
	if my <= 1073741823 {
		goto dX
	}
	ai = H
	goto q
dS:
	*(*int32)(unsafe.Add(a, uint32(X))) = mv + 1
	aO = X
	goto j
dW:
	tI = m.Env.PyLong_FromSsize_t(m, mx|mu)
	a = m.M
	aO = tI
	goto j
dX:
	gc = my + 1
	goto bo
dV:
	gc = mz + 1
	goto bo
dU:
	eu = Fn10759(m, ai, bf, 1)
	a = m.M
	if eu == 0 {
		cz = 0
		eA = o
		eB = f
		eC = cz
		eD = l
		eE = n
		eF = k
		eG = h
		eH = 263
		eI = j
		eJ = cz
		eK = cz
		bq = bf
		eL = cz
		eM = ai
		eN = cz
		eO = g
		eP = i
		goto D
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mI {
		goto bq
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mJ
	if mJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bq:
	mK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mK {
		ay = eu
		goto S
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mL
	if mL != 0 {
		ay = eu
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ay = eu
	goto S
dA:
	mQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < mQ {
		goto br
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = mR
	if mR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
br:
	t6 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[89])))
	mS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mS {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = mS + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l7
	mT = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t7
	t8 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	ew = m.Env.PyObject_VectorcallMethod(m, t8, b+80, int32(-2147483644), int32(0))
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mU {
		goto bs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mV
	if mV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bs:
	if ew == 0 {
		u = f
		v = g
		w = ay
		x = b
		y = h
		z = 265
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < mW {
		goto bt
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = mX
	if mX != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bt:
	mY = m.G5
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < mZ {
		dp = f
		bH = g
		dq = ay
		gP = b
		bI = h
		gQ = mY
		bJ = i
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto V
	}
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m0))) = mZ + 1
	dp = f
	bH = g
	dq = ay
	gP = b
	bI = h
	gQ = m0
	bJ = i
	bK = j
	bL = k
	bM = l
	bN = n
	bO = o
	goto V
}
func Fn11576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var i, kF, b, c5, c6, kG, c7, kH, kI, kJ, kK, ao, bU, c8, c9, kL int32
	var da, kM, kN, kO, kP, kQ, db, kR, dc, kS, ap, dd, kT, de, kU, df int32
	var kV, kW, kX, aq, bV, dg, dh, kY, di, kZ, k0, k1, dj, k2, k3, k4 int32
	var k5, k6, dk, k7, dl, k8, ar, dm, k9, dn, la, do, lb, lc, ld, as int32
	var bW, dp, dq, le, dr, lf, lg, lh, li, lj, ds, lk, dt, ll, at, du int32
	var lm, dv, dw, ln, dx, lo, lp, lq, lr, au, bX, dy, dz, ls, dA, lt int32
	var lu, lv, lw, lx, dB, ly, dC, lz, av, dD, lA, dE, aw, dF, dG, bY int32
	var bZ, lB, lC, lD, lE, b0, bh, b1, dH, dI, dJ, bi, dK, dL, dM, dN int32
	var lF, b2, lG, ax, dO, dP, lH, lI, lJ, dQ, b3, E, lK, lL, bj, bk int32
	var dR, dS, dT, dU, ay, Z, dV, dW, lM, dX, dY, dZ, d0, d1, bl, d2 int32
	var d3, d4, lN, d5, lO, d6, lP, lQ, d7, d8, lR, d9, lS, ea, lT, lU int32
	var lV, lW, eb, ec, ed, ee, ef, lX, eg, lY, lZ, eh, ei, bm, l8, ej int32
	var l9, ek, ma, mb, el, em, b4, en, eo, ep, bn, mc, eq, md, er, me int32
	var mf, es, et, b5, eu, ev, ew, mg, ex, mh, ey, mi, mj, ez, eA, mk int32
	var eB, ml, eC, mm, mn, eD, eE, mo, eF, mp, eG, mq, mr, eH, eI, ms int32
	var eJ, mt, eK, mu, mv, mw, mx, eL, eM, eN, eO, eP, my, eQ, mz, mA int32
	var eR, eS, mB, eT, mC, eU, mD, mE, eV, eW, mF, eX, mG, eY, mH, mI int32
	var eZ, e0, mJ, e1, mK, e2, mL, mM, w, mN, mO, mP, mQ, e3, e4, mR int32
	var e5, bo, e6, e7, e8, mS, e9, mT, mU, mV, mW, az, b6, fa, fb, mX int32
	var fc, mY, mZ, m0, m1, m2, fd, m3, fe, m4, aA, ff, fg, m5, fh, fi int32
	var bp, m6, m7, m8, m9, b7, fj, bq, b8, fk, fl, fm, na, nb, aB, nc int32
	var fn, nd, fo, ne, nf, N, b9, fp, fq, fr, fs, ft, fu, fv, ng, nh int32
	var F, ni, fw, nj, fx, nk, nl, q, fy, fz, fA, nm, nn, ca, br, fB int32
	var fC, fD, fE, fF, aC, fG, no, cb, np, fH, fI, cc, fJ, fK, c, nq int32
	var nr, ns, bs, nt, bt, nu, fL, nv, nw, fM, fN, nx, fO, ny, fP, nz int32
	var nA, fQ, cd, f, G, fR, fS, nB, nC, nD, fT, fU, nE, nF, nG, fV int32
	var fW, nH, nI, nJ, fX, fY, nK, nL, nM, fZ, f0, nN, nO, nP, f1, f2 int32
	var nQ, nR, nS, ce, f3, nT, nU, nV, cf, x, aD, nW, nX, aE, nY, nZ int32
	var f4, n0, f5, n1, n2, r, cg, f6, f7, f8, n3, n4, aa, ab, f9, ga int32
	var ch, gb, gc, aF, bu, bv, O, P, gd, ge, ci, n5, gf, n6, gg, n7 int32
	var n8, gh, gi, gj, gk, cj, n9, oa, ob, bw, oc, bx, od, oe, of, og int32
	var oh, gl, gm, ck, gn, gp, cl, gq, gr, cm, gs, gt, gu, oi, oj, ok int32
	var ol, om, on, oo, op, cn, by, oq, or, os, ot, gv, ou, ov, gw, gx int32
	var ow, gy, ox, gz, oy, oz, gA, co, oA, oB, oC, bz, gB, oD, gC, oE int32
	var gD, oF, oG, gE, gF, cp, gG, gH, s, gI, t, gJ, gK, gL, gM, oH int32
	var gN, oI, oJ, gO, gP, gQ, oK, oL, H, oM, gR, oN, gS, oO, oP, cq int32
	var gT, gU, gV, cr, oQ, oR, ac, cs, gW, gX, ct, cu, gY, gZ, bA, bB int32
	var aG, g0, bC, Q, g1, g2, cv, oS, g3, oT, g4, oU, oV, g5, g6, g7 int32
	var g8, g9, oW, ha, oX, hb, oY, oZ, o0, o1, hc, hd, o2, he, o3, hf int32
	var o4, o5, o6, o7, hg, hh, cw, o8, hi, o9, pa, pb, pc, aH, cx, hj int32
	var hk, pd, hl, pe, pf, pg, ph, pi, hm, pj, hn, pk, aI, ho, hp, pl int32
	var hq, hr, hs, bD, pm, pn, aJ, po, ht, hu, cy, hv, hw, pp, hx, pq int32
	var pr, ps, pt, aK, cz, hy, hz, pu, hA, pv, pw, px, py, pz, hB, pA int32
	var hC, pB, aL, hD, hE, pC, hF, pD, pE, pF, hG, pG, cA, hH, pH, hI int32
	var pI, pJ, pK, aM, cB, hJ, hK, pL, hL, pM, pN, pO, pP, pQ, hM, pR int32
	var hN, pS, aN, hO, hP, pT, hQ, bE, hR, hS, hT, pU, hU, pV, hV, pW int32
	var pX, pY, pZ, hW, hX, aO, p0, hY, p1, hZ, p2, p3, y, h0, p4, h1 int32
	var cC, p5, p6, R, p7, h2, h3, h4, p8, h5, p9, h6, qa, qb, h7, h8 int32
	var h9, ia, aP, qc, ib, qd, ic, qe, qf, I, cD, id, qg, ie, qh, ig int32
	var qi, qj, S, qk, ql, qm, ih, aQ, ii, ij, cE, ik, il, cF, im, in int32
	var bF, qn, qo, qp, qq, z, qr, qs, io, qt, ip, qu, qv, qw, qx, qy int32
	var cG, bG, qz, A, qA, iq, qB, ir, qC, qD, ad, qE, qF, cH, cI, is int32
	var it, iu, iv, aR, iw, cJ, ix, T, iy, iz, iA, iB, qG, iC, qH, iD int32
	var qI, qJ, iE, iF, iG, iH, iI, iJ, iK, iL, qK, iM, qL, qM, iN, iO int32
	var qN, iP, qO, iQ, qP, qQ, qR, qS, iR, iS, qT, iT, qU, qV, qW, qX int32
	var aS, cK, iU, iV, qY, iW, qZ, q0, q1, q2, q3, iX, q4, iY, q5, aT int32
	var iZ, i0, q6, i1, q7, cL, q8, q9, ra, rb, rc, i2, U, i3, cM, rd int32
	var re, aU, rf, i4, i5, i6, rg, i7, rh, i8, ri, rj, B, cN, i9, rk int32
	var ja, rl, jb, rm, rn, ae, ro, rp, rq, jc, aV, rr, jd, je, jf, jg int32
	var jh, ji, jj, bH, rs, rt, ru, aW, rv, rw, rx, ry, af, jk, bI, jl int32
	var jm, aX, rz, bJ, rA, rB, aY, jn, ag, jo, ah, jp, aZ, bK, rC, rD int32
	var cO, rE, cP, jq, jr, J, cQ, js, rF, jt, rG, rH, ai, cR, rI, ju int32
	var rJ, jv, rK, rL, V, cS, jw, jx, rM, rN, jy, jz, jA, cT, jB, jC int32
	var jD, rO, jE, rP, jF, rQ, rR, rS, rT, jG, cU, rU, jH, rV, jI, rW int32
	var rX, p, cV, jJ, cW, rY, rZ, jK, jL, cX, jM, jN, jO, r0, bL, r1 int32
	var jP, r2, jQ, r3, r4, jR, jS, cY, jT, jU, bM, r5, r6, r7, r8, r9 int32
	var sa, C, D, sb, sc, sd, cZ, a0, se, sf, sg, jV, sh, jW, si, sj int32
	var sk, sl, sm, c0, jX, sn, jY, so, sp, sq, sr, jZ, j0, ss, st, su int32
	var sv, c1, sw, sx, sy, sz, sA, sB, c2, sC, sD, K, L, sE, sF, sG int32
	var u, v, sH, c3, sI, sJ, sK, c4, j1, sL, j2, sM, sN, a1, j3, sO int32
	var j4, sP, j5, sQ, sR, sS, sT, j6, j7, sU, sV, a2, j8, j9, bN, sW int32
	var sX, sY, sZ, bO, s0, s1, s2, s3, bP, s4, s5, ka, kb, kc, kd, g int32
	var h, ke, kf, kg, d, e, kh, j, k, l, n, o, bQ, ki, kj, a3 int32
	var a4, a5, a6, a7, kk, kl, W, X, Y, aj, ak, al, am, an, bR, km int32
	var kn, ko, kp, kq, a8, a9, ba, bb, bc, bS, kr, ks, bT, kt, ku, kv int32
	var bd, kw, be, bf, bg, kx, ky, kz, kA, kB, kC, kD, kE int32
	i = 0
	kF = m.G0
	b = kF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c5 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c5 + 1
a2:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
a3:
	kG = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	if l2 == c7 {
		goto c
	}
	kH = m.G5
	if l2 == kH {
		goto a4
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kJ = m.G11
	if kI != kJ {
		goto a5
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kK != 1 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bU = ao & 32
	c8 = int32(uint32(ao)>>2) & 7
	if c8 == 1 {
		goto a6
	}
	if c8 != 2 {
		goto a7
	}
	if bU == 0 {
		goto a8
	}
	if ao&64 != 0 {
		goto a9
	}
	c9 = 28
ba:
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(l2+c9))))
	ap = kL
l:
	if ap != 114 {
		goto z
	}
c:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dK {
		goto R
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dL
	if dL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
bb:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dM
	dN = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[100])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[101])))
	lG = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, lF, b2, lG)
	a = m.M
	if ax == dM {
		goto bc
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	E = ax
be:
	lK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lL = m.G28
	if lK == lL {
		goto bf
	}
	ay = E
	Z = 0
	dV = b + 4
	dW = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	lM = Fn11261(m, ay, dV, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lM
	if Z == 0 {
		goto A
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto A
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d0 {
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d1
	if d1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bl != 0 {
		goto bh
	}
	W = 0
	X = dZ
	Y = 1455
h:
	aj = l1
	ak = W
	al = 0
	am = X
	an = Y
T:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bR == 0 {
		a8 = aj
		a9 = ak
		ba = al
		bb = am
		bc = an
		goto m
	}
	km = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < km {
		a8 = aj
		a9 = ak
		ba = al
		bb = am
		bc = an
		goto m
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kn
	if kn != 0 {
		a8 = aj
		a9 = ak
		ba = al
		bb = am
		bc = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a8 = aj
	a9 = ak
	ba = al
	bb = am
	bc = an
m:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto B
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kr {
		goto B
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ks
	if ks != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
B:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bT == 0 {
		goto C
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kt {
		goto C
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ku
	if ku != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
C:
	kv = m.G1
	Fn11252(m, kv+77640, bc, kv+2891)
	a = m.M
	bd = a8
	kw = 0
	be = a9
	bf = ba
	bg = bb
bi:
	if bg == 0 {
		goto D
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kx {
		goto D
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ky
	if ky != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	if be == 0 {
		goto E
	}
	kz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kz {
		goto E
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kA
	if kA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
E:
	if bf == 0 {
		goto F
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kB {
		goto F
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kC
	if kC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
F:
	if bd == 0 {
		goto G
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kD {
		goto G
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kE
	if kE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
G:
	m.G0 = b + 64
	return kw
U:
	kq = 0
	a8 = l1
	a9 = kq
	ba = ko
	bb = kq
	bc = kp
	goto m
V:
	kl = 0
	W = kl
	X = kl
	Y = kk
	goto h
i:
	aj = a7
	ak = a3
	al = a4
	am = a5
	an = a6
	goto T
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == 0 {
		a3 = j
		a4 = k
		a5 = l
		a6 = n
		a7 = o
		goto i
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ki {
		a3 = j
		a4 = k
		a5 = l
		a6 = n
		a7 = o
		goto i
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kj
	if kj != 0 {
		a3 = j
		a4 = k
		a5 = l
		a6 = n
		a7 = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	a3 = j
	a4 = k
	a5 = l
	a6 = n
	a7 = o
	goto i
a:
	kh = 0
	j = kh
	k = d
	l = kh
	n = e
	o = l1
	goto d
n:
	d = bi
	e = 1452
	goto a
o:
	dw = 0
	ln = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[102])))
	if l2 == dx {
		aw = dw
		goto p
	}
	lo = m.G5
	if l2 != lo {
		goto bj
	}
	aw = 1
p:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dF {
		goto W
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dG
	if dG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
W:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	if aw == bY {
		goto bb
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lC
	lD = m.G35
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	b0 = Fn11261(m, lE, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	Fn11230(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	if b0 != 0 {
		goto bk
	}
	ko = bY
	kp = 1453
	goto U
H:
	la = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[104])))
	if l2 == do {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lc = m.G11
	if lb != lc {
		goto bl
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ld != 1 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bW = as & 32
	dp = int32(uint32(as)>>2) & 7
	if dp == 1 {
		goto bm
	}
	if dp != 2 {
		goto bn
	}
	if bW == 0 {
		goto bo
	}
	if as&64 != 0 {
		goto bp
	}
	dq = 28
bq:
	le = int32(*(*uint16)(unsafe.Add(a, uint32(l2+dq))))
	at = le
q:
	if at == 120 {
		goto c
	}
	goto o
br:
	dm = 0
	k9 = m.Env.PyObject_RichCompare(m, l2, df, int32(3))
	a = m.M
	dn = Fn11425(m, k9)
	a = m.M
	if dn < dm {
		bi = dm
		goto n
	}
	if dn == 0 {
		goto c
	}
	goto H
j:
	if ar == 119 {
		goto c
	}
	goto H
bs:
	if bV == 0 {
		goto bt
	}
	if aq&64 != 0 {
		goto bu
	}
	dk = 28
bv:
	dl = l2 + dk
bw:
	k8 = *(*int32)(unsafe.Add(a, uint32(dl)))
	ar = k8
	goto j
bx:
	k5 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(k5))))
	ar = k6
	goto j
by:
	if bV == 0 {
		goto bz
	}
	if aq&64 != 0 {
		goto bA
	}
	dj = 28
bB:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+dj))))
	ar = k2
	goto j
a4:
	di = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[105])))
	k0 = m.G5
	if kZ == k0 {
		goto c
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[104])))
	if l2 == k1 {
		goto c
	}
	goto o
z:
	kU = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[105])))
	if l2 == df {
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kW = m.G11
	if kV != kW {
		goto br
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kX != 1 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bV = aq & 32
	dg = int32(uint32(aq)>>2) & 7
	if dg == 1 {
		goto by
	}
	if dg != 2 {
		goto bs
	}
	if bV == 0 {
		goto bx
	}
	if aq&64 != 0 {
		goto bC
	}
	dh = 28
bD:
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(l2+dh))))
	ar = kY
	goto j
a5:
	dd = 0
	kT = m.Env.PyObject_RichCompare(m, l2, c7, int32(3))
	a = m.M
	de = Fn11425(m, kT)
	a = m.M
	if de < dd {
		bi = dd
		goto n
	}
	if de == 0 {
		goto c
	}
	goto z
a7:
	if bU == 0 {
		goto bE
	}
	if ao&64 != 0 {
		goto bF
	}
	db = 28
bG:
	dc = l2 + db
bH:
	kS = *(*int32)(unsafe.Add(a, uint32(dc)))
	ap = kS
	goto l
a8:
	kP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP))))
	ap = kQ
	goto l
a6:
	if bU == 0 {
		goto bI
	}
	if ao&64 != 0 {
		goto bJ
	}
	da = 28
bK:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+da))))
	ap = kM
	goto l
a9:
	c9 = 20
	goto ba
bI:
	kN = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	ap = kO
	goto l
bJ:
	da = 20
	goto bK
bE:
	kR = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dc = kR
	goto bH
bF:
	db = 20
	goto bG
bC:
	dh = 20
	goto bD
bz:
	k3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	ar = k4
	goto j
bA:
	dj = 20
	goto bB
bt:
	k7 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dl = k7
	goto bw
bu:
	dk = 20
	goto bv
bl:
	du = 0
	lm = m.Env.PyObject_RichCompare(m, l2, do, int32(3))
	a = m.M
	dv = Fn11425(m, lm)
	a = m.M
	if dv < du {
		bi = du
		goto n
	}
	if dv == 0 {
		goto c
	}
	goto o
bn:
	if bW == 0 {
		goto bL
	}
	if as&64 != 0 {
		goto bM
	}
	ds = 28
bN:
	dt = l2 + ds
bO:
	ll = *(*int32)(unsafe.Add(a, uint32(dt)))
	at = ll
	goto q
bo:
	li = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(li))))
	at = lj
	goto q
bm:
	if bW == 0 {
		goto bP
	}
	if as&64 != 0 {
		goto bQ
	}
	dr = 28
bR:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l2+dr))))
	at = lf
	goto q
bp:
	dq = 20
	goto bq
bP:
	lg = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg))))
	at = lh
	goto q
bQ:
	dr = 20
	goto bR
bL:
	lk = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dt = lk
	goto bO
bM:
	ds = 20
	goto bN
bj:
	lp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lq = m.G11
	if lp != lq {
		goto bS
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lr != 1 {
		goto bT
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bX = au & 32
	dy = int32(uint32(au)>>2) & 7
	if dy == 1 {
		goto bU
	}
	if dy != 2 {
		goto bV
	}
	if bX == 0 {
		goto bW
	}
	if au&64 != 0 {
		goto bX
	}
	dz = 28
bY:
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(l2+dz))))
	av = ls
r:
	if av == 97 {
		aw = dw
		goto p
	}
bT:
	aw = 1
	goto p
bS:
	dD = 0
	lA = m.Env.PyObject_RichCompare(m, l2, dx, int32(3))
	a = m.M
	dE = Fn11425(m, lA)
	a = m.M
	if dE < dD {
		bi = dD
		goto n
	}
	aw = dE
	goto p
bV:
	if bX == 0 {
		goto bZ
	}
	if au&64 != 0 {
		goto b0
	}
	dB = 28
b1:
	dC = l2 + dB
b2:
	lz = *(*int32)(unsafe.Add(a, uint32(dC)))
	av = lz
	goto r
bW:
	lw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(lw))))
	av = lx
	goto r
bU:
	if bX == 0 {
		goto b3
	}
	if au&64 != 0 {
		goto b4
	}
	dA = 28
b5:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(l2+dA))))
	av = lt
	goto r
bX:
	dz = 20
	goto bY
b3:
	lu = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	av = lv
	goto r
b4:
	dA = 20
	goto b5
bZ:
	ly = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dC = ly
	goto b2
b0:
	dB = 20
	goto b1
bk:
	bh = 0
	Fn11302(m, b0, bh, bh, bh)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dH {
		goto X
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = dI
	if dI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
X:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dJ
	W = dJ
	X = bh
	Y = 1453
	goto h
bc:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto Y
	}
	lH = m.G17
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, dP, lI)
	a = m.M
	if lJ != 0 {
		goto b6
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	d = dQ
	e = 1455
	goto a
Y:
	b3 = Fn11271(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	if b3 != 0 {
		E = b3
		goto be
	}
	d = 0
	e = 1455
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bf:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dR + 1
b7:
	dS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dS {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dS + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto Z
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	ay = bk
	Z = bj
	dV = b
	dW = 2
	goto bg
bh:
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d2 {
		goto aa
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = d3
	if d3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	lN = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[106])))
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(lO)+76))
	if d6 == d4 {
		goto b9
	}
	lP = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, l0, d5, l4)
	a = m.M
	d7 = lP
ca:
	d8 = 0
	if d8 <= d7 {
		goto cb
	}
	d = d8
	e = 1457
	goto a
b9:
	lQ = m.Env.PyObject_SetAttr(m, l0, d5, l4)
	a = m.M
	d7 = lQ
	goto ca
cb:
	lR = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[107])))
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(lS)+76))
	if ea == 0 {
		goto cc
	}
	lT = m.G24
	lU = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, l0, d9, lT)
	a = m.M
	eb = lU
cd:
	ec = 0
	if ec <= eb {
		goto ce
	}
	d = ec
	e = 1458
	goto a
cc:
	lV = m.G24
	lW = m.Env.PyObject_SetAttr(m, l0, d9, lV)
	a = m.M
	eb = lW
	goto cd
ce:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[108])))
	ef = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[109])))
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(lX)+76))
	if eg == 0 {
		goto cf
	}
	lY = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, l0, ef, ee)
	a = m.M
	eh = lY
cg:
	ei = 0
	if ei <= eh {
		goto ch
	}
	d = ei
	e = 1459
	goto a
cf:
	lZ = m.Env.PyObject_SetAttr(m, l0, ef, ee)
	a = m.M
	eh = lZ
	goto cg
ch:
	bm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	if bm == 0 {
		kk = 1460
		goto V
	}
	l8 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[110])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l9)+76))
	if ek == 0 {
		goto ci
	}
	ma = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, l0, ej, bm)
	a = m.M
	el = ma
cj:
	em = 0
	if em <= el {
		goto ck
	}
	d = em
	e = 1460
	goto a
ci:
	mb = m.Env.PyObject_SetAttr(m, l0, ej, bm)
	a = m.M
	el = mb
	goto cj
ck:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	en = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < en {
		goto ab
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = eo
	if eo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ab:
	ep = 0
	bn = m.Env.PyList_New(m, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	if bn == 0 {
		W = 0
		X = ep
		Y = 1461
		goto h
	}
	mc = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[111])))
	md = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = *(*int32)(unsafe.Add(a, uint32(md)+76))
	if er == 0 {
		goto cl
	}
	me = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, l0, eq, bn)
	a = m.M
	es = me
cm:
	et = 0
	if et <= es {
		goto cn
	}
	d = et
	e = 1461
	goto a
cl:
	mf = m.Env.PyObject_SetAttr(m, l0, eq, bn)
	a = m.M
	es = mf
	goto cm
cn:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ac:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ew
	mg = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[112])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if ey == ew {
		goto co
	}
	mi = m.T0[ey].(func(*base.Module, int32, int32, int32) int32)(m, l0, ex, l3)
	a = m.M
	ez = mi
cp:
	eA = 0
	if eA <= ez {
		goto cq
	}
	d = eA
	e = 1462
	goto a
co:
	mj = m.Env.PyObject_SetAttr(m, l0, ex, l3)
	a = m.M
	ez = mj
	goto cp
cq:
	mk = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[113])))
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ml)+76))
	if eC == 0 {
		goto cr
	}
	mm = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, l0, eB, l5)
	a = m.M
	eD = mm
cs:
	eE = 0
	if eE <= eD {
		goto ct
	}
	d = eE
	e = 1463
	goto a
cr:
	mn = m.Env.PyObject_SetAttr(m, l0, eB, l5)
	a = m.M
	eD = mn
	goto cs
ct:
	mo = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[114])))
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(mp)+76))
	if eG == 0 {
		goto cu
	}
	mq = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, l0, eF, l2)
	a = m.M
	eH = mq
cv:
	eI = 0
	if eI <= eH {
		goto cw
	}
	d = eI
	e = 1464
	goto a
cu:
	mr = m.Env.PyObject_SetAttr(m, l0, eF, l2)
	a = m.M
	eH = mr
	goto cv
cw:
	ms = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[115])))
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(mt)+76))
	if eK == 0 {
		goto cx
	}
	mu = m.G5
	mv = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, l0, eJ, mu)
	a = m.M
	eL = mv
cy:
	eM = 0
	if eM <= eL {
		goto cz
	}
	d = eM
	e = 1465
	goto a
cx:
	mw = m.G5
	mx = m.Env.PyObject_SetAttr(m, l0, eJ, mw)
	a = m.M
	eL = mx
	goto cy
cz:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[116])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[117])))
	my = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(my)+76))
	if eQ == 0 {
		goto cA
	}
	mz = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, eP, eO)
	a = m.M
	eR = mz
cB:
	eS = 0
	if eS <= eR {
		goto cC
	}
	d = eS
	e = 1466
	goto a
cA:
	mA = m.Env.PyObject_SetAttr(m, l0, eP, eO)
	a = m.M
	eR = mA
	goto cB
cC:
	mB = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[118])))
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(mC)+76))
	if eU == 0 {
		goto cD
	}
	mD = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, l0, eT, l6)
	a = m.M
	eV = mD
cE:
	eW = 0
	if eW <= eV {
		goto cF
	}
	d = eW
	e = 1467
	goto a
cD:
	mE = m.Env.PyObject_SetAttr(m, l0, eT, l6)
	a = m.M
	eV = mE
	goto cE
cF:
	mF = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[119])))
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(mG)+76))
	if eY == 0 {
		goto cG
	}
	mH = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, l0, eX, l7)
	a = m.M
	eZ = mH
cH:
	e0 = 0
	if e0 <= eZ {
		goto cI
	}
	d = e0
	e = 1468
	goto a
cG:
	mI = m.Env.PyObject_SetAttr(m, l0, eX, l7)
	a = m.M
	eZ = mI
	goto cH
cI:
	mJ = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[119])))
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if e2 == 0 {
		goto cJ
	}
	mL = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, l0, e1)
	a = m.M
	w = mL
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	if w != 0 {
		goto cL
	}
	kk = 1471
	goto V
cJ:
	mM = m.Env.PyObject_GetAttr(m, l0, e1)
	a = m.M
	w = mM
	goto cK
cL:
	mN = m.G23
	if w == mN {
		goto ad
	}
	mO = m.G24
	if w == mO {
		goto ad
	}
	mP = m.G5
	if w != mP {
		goto cM
	}
ad:
	mQ = m.G23
	e5 = base.B2i32(w != mQ)
	bo = w
cN:
	e6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e6 {
		goto ae
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = e7
	if e7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e8
	if e5 != 0 {
		goto I
	}
	mS = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[99])))
	if l2 == e9 {
		goto I
	}
	mT = m.G5
	if l2 == mT {
		goto cO
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mV = m.G11
	if mU != mV {
		goto cP
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if mW != 1 {
		goto cQ
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b6 = az & 32
	fa = int32(uint32(az)>>2) & 7
	if fa == 1 {
		goto cR
	}
	if fa != 2 {
		goto cS
	}
	if b6 == 0 {
		goto cT
	}
	if az&64 != 0 {
		goto cU
	}
	fb = 28
cV:
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(l2+fb))))
	aA = mX
s:
	if aA == 114 {
		ff = 2
		goto cW
	}
cQ:
	ff = 3
cW:
	fi = base.B2i32(3 == ff)
cX:
	if fi == 0 {
		goto I
	}
cO:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m7
	m8 = m.G35
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	b7 = Fn11261(m, m9, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	Fn11230(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	fj = 1472
	if b7 != 0 {
		goto cY
	}
	W = bp
	X = 0
	Y = fj
	goto h
af:
	d = kg
	e = 1471
	goto a
cM:
	e3 = 0
	e4 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if e4 < e3 {
		kg = e3
		goto af
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e5 = base.B2i32(e4 == 0)
	bo = mR
	goto cN
I:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[121])))
	aB = Fn11250(m, nb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	if aB == 0 {
		kf = e8
		goto ag
	}
	nc = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[122])))
	nd = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fo == 0 {
		goto cZ
	}
	ne = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, aB, fn)
	a = m.M
	N = ne
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	if N != 0 {
		goto c1
	}
	d = 0
	e = 1476
	goto a
cP:
	fg = 0
	m5 = m.Env.PyObject_RichCompare(m, l2, e9, int32(3))
	a = m.M
	fh = Fn11425(m, m5)
	a = m.M
	if fh < fg {
		kg = fg
		goto af
	}
	fi = fh
	goto cX
cS:
	if b6 == 0 {
		goto c2
	}
	if az&64 != 0 {
		goto c3
	}
	fd = 28
c4:
	fe = l2 + fd
c5:
	m4 = *(*int32)(unsafe.Add(a, uint32(fe)))
	aA = m4
	goto s
cT:
	m1 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(m1))))
	aA = m2
	goto s
cR:
	if b6 == 0 {
		goto c6
	}
	if az&64 != 0 {
		goto c7
	}
	fc = 28
c8:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+fc))))
	aA = mY
	goto s
cU:
	fb = 20
	goto cV
c6:
	mZ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	aA = m0
	goto s
c7:
	fc = 20
	goto c8
c2:
	m3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	fe = m3
	goto c5
c3:
	fd = 20
	goto c4
cY:
	bq = 0
	Fn11302(m, b7, bq, bq, bq)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fk = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fk {
		goto ah
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fl
	if fl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ah:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fm
	W = fm
	X = bq
	Y = fj
	goto h
ag:
	W = 0
	X = kf
	Y = 1476
	goto h
cZ:
	nf = m.Env.PyObject_GetAttr(m, aB, fn)
	a = m.M
	N = nf
	goto c0
c1:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fp {
		goto ai
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fq
	if fq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ai:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fr
	fs = m.Env.PyObject_IsInstance(m, l1, N)
	a = m.M
	if fs == -1 {
		kf = fr
		goto ag
	}
	ft = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ft {
		goto aj
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fu
	if fu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	if fs != 0 {
		goto c9
	}
	c = l1
da:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+87)))
	ns = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[123])))
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if nr&16 == 0 {
		goto db
	}
	nu = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[108])))
	if bt == 0 {
		goto dc
	}
	nv = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l0, bs, fL)
	a = m.M
	fM = nv
dd:
	fN = 0
	if fN <= fM {
		goto de
	}
	g = fN
	h = 1480
b:
	ke = 0
	j = ke
	k = g
	l = ke
	n = h
	o = c
	goto d
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[121])))
	F = Fn11250(m, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	if F == 0 {
		ko = fv
		kp = 1477
		goto U
	}
	ni = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[124])))
	nj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if fx == 0 {
		goto df
	}
	nk = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, F, fw)
	a = m.M
	q = nk
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	fy = 1477
	if q != 0 {
		goto dh
	}
	d = 0
	e = fy
	goto a
df:
	nl = m.Env.PyObject_GetAttr(m, F, fw)
	a = m.M
	q = nl
	goto dg
dh:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto ak
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nn = m.G28
	if nm == nn {
		goto di
	}
	fF = -2147483647
	aC = q
	fG = b + 4
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	no = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = no
	cb = Fn11261(m, aC, fG, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	np = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fH {
		goto al
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fI
	if fI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
al:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
	if cb == cc {
		d = cc
		e = fy
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fJ {
		goto am
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fK
	if fK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c = cb
	goto da
di:
	ca = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fB {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fB + 1
dk:
	fC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fC + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto an
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	fF = 2
	aC = br
	fG = b
	goto dj
ao:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[125])))
	gM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[126])))
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(oH)+76))
	if gN == gJ {
		goto dm
	}
	oI = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, l0, gM, gL)
	a = m.M
	gO = oI
dn:
	gP = 0
	if gP <= gO {
		goto do
	}
	j = s
	k = gP
	l = t
	n = 1498
	o = c
	goto d
db:
	ot = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[125])))
	if bt == 0 {
		goto dp
	}
	ou = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l0, bs, gv)
	a = m.M
	gw = ou
dq:
	gx = 0
	if gx <= gw {
		goto dr
	}
	g = gx
	h = 1495
	goto b
dc:
	nw = m.Env.PyObject_SetAttr(m, l0, bs, fL)
	a = m.M
	fM = nw
	goto dd
de:
	nx = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[127])))
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ny)+76))
	if fP == 0 {
		goto ds
	}
	nz = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, l0, fO, c)
	a = m.M
	fQ = nz
dt:
	cd = 0
	if cd <= fQ {
		goto du
	}
	g = cd
	h = 1481
	goto b
ds:
	nA = m.Env.PyObject_SetAttr(m, l0, fO, c)
	a = m.M
	fQ = nA
	goto dt
du:
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	G = 1482
	if f == 0 {
		g = cd
		h = G
		goto b
	}
	fR = 0
	fS = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[99])))
	nC = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[128])))
	nD = m.Env.PyDict_SetItem(m, f, nB, nC)
	a = m.M
	if nD < fR {
		g = fR
		h = G
		goto b
	}
	fT = 0
	fU = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[105])))
	nF = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[129])))
	nG = m.Env.PyDict_SetItem(m, f, nE, nF)
	a = m.M
	if nG < fT {
		g = fT
		h = G
		goto b
	}
	fV = 0
	fW = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[104])))
	nI = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[130])))
	nJ = m.Env.PyDict_SetItem(m, f, nH, nI)
	a = m.M
	if nJ < fV {
		g = fV
		h = G
		goto b
	}
	fX = 0
	fY = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[102])))
	nL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[131])))
	nM = m.Env.PyDict_SetItem(m, f, nK, nL)
	a = m.M
	if nM < fX {
		g = fX
		h = G
		goto b
	}
	fZ = 0
	f0 = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[131])))
	nO = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[129])))
	nP = m.Env.PyDict_SetItem(m, f, nN, nO)
	a = m.M
	if nP < fZ {
		g = fZ
		h = G
		goto b
	}
	f1 = 0
	f2 = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[129])))
	nR = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[132])))
	nS = m.Env.PyDict_SetItem(m, f, nQ, nR)
	a = m.M
	if nS < f1 {
		g = f1
		h = G
		goto b
	}
	ce = 0
	f3 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[130])))
	nU = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[133])))
	nV = m.Env.PyDict_SetItem(m, f, nT, nU)
	a = m.M
	if nV < ce {
		g = ce
		h = G
		goto b
	}
	cf = Fn11577(m, f, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	if cf == 0 {
		j = 0
		k = ce
		l = f
		n = 1484
		o = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	x = cf
dv:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11249(m, aD, b+44, b+40, b+36)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[134])))
	aE = Fn11250(m, nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	if aE != 0 {
		goto dw
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bw = nY
J:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, oc)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	Fn11230(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	od = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	oe = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11230(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	of = m.G55
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = Fn11251(m, aD, og)
	a = m.M
	if oh != 0 {
		goto dx
	}
	by = 1487
K:
	oq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	or = *(*int32)(unsafe.Add(a, uint32(b)+40))
	os = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11254(m, aD, oq, or, os)
	a = m.M
	j = x
	k = 0
	l = f
	n = by
	o = c
	goto d
dy:
	om = m.Env.PyThreadState_Get(m)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	op = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11293(m, om, on, oo, op)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	by = 1492
	goto K
dw:
	nZ = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[135])))
	n0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if f5 == 0 {
		goto dz
	}
	n1 = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, aE, f4)
	a = m.M
	r = n1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if r != 0 {
		goto dB
	}
	bw = 0
	goto J
dz:
	n2 = m.Env.PyObject_GetAttr(m, aE, f4)
	a = m.M
	r = n2
	goto dA
dB:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < f6 {
		goto ap
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = f7
	if f7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ap:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f8
	n3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n4 = m.G28
	if n3 == n4 {
		goto dC
	}
	aF = f8
	bu = -2147483646
	bv = b + 4
	O = r
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	P = Fn11261(m, O, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Fn11230(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	if P == ci {
		bw = ci
		goto J
	}
	n5 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[136])))
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(n6)+76))
	if gg == 0 {
		goto dD
	}
	n7 = m.T0[gg].(func(*base.Module, int32, int32, int32) int32)(m, l0, gf, P)
	a = m.M
	gh = n7
dE:
	gi = 0
	if gh < gi {
		bw = gi
		goto J
	}
	gj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gj {
		goto ar
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gk
	if gk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11230(m, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj
	oa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11230(m, oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	ob = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11230(m, ob)
	a = m.M
	s = x
	gI = b + 36
	t = f
	goto ao
dC:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f9 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = f9 + 1
dF:
	ga = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ga {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ga + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ch = 3
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		aF = aa
		bu = ch
		bv = b
		O = ab
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		aF = aa
		bu = ch
		bv = b
		O = ab
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aF = aa
	bu = ch
	bv = b
	O = ab
	goto L
dD:
	n8 = m.Env.PyObject_SetAttr(m, l0, gf, P)
	a = m.M
	gh = n8
	goto dE
dx:
	gl = m.G1
	Fn11252(m, gl+77640, 1487, gl+2891)
	a = m.M
	Fn11253(m, aD, b+52, b+56, b+48)
	a = m.M
	gm = m.Env.PyDict_Contains(m, f, x)
	a = m.M
	if !(0 <= gm) {
		by = 1489
		goto K
	}
	if gm != 1 {
		goto dy
	}
	ck = Fn11577(m, f, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	if ck == 0 {
		by = 1490
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gn {
		goto as
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gp
	if gp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gq = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gq {
		goto at
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gr
	if gr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gs = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gs {
		goto au
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gt
	if gt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
au:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	oi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11230(m, oi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gu
	oj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11254(m, aD, oj, ok, ol)
	a = m.M
	x = ck
	goto dv
dp:
	ov = m.Env.PyObject_SetAttr(m, l0, bs, gv)
	a = m.M
	gw = ov
	goto dq
dr:
	ow = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[136])))
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(ox)+76))
	if gz == 0 {
		goto dH
	}
	oy = m.T0[gz].(func(*base.Module, int32, int32, int32) int32)(m, l0, gy, c)
	a = m.M
	gA = oy
dI:
	co = 0
	if co <= gA {
		goto dJ
	}
	g = co
	h = 1496
	goto b
dH:
	oz = m.Env.PyObject_SetAttr(m, l0, gy, c)
	a = m.M
	gA = oz
	goto dI
dJ:
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[137])))
	oC = m.G5
	bz = Fn11553(m, c, oB, oC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	gB = 1497
	if bz == 0 {
		g = co
		h = gB
		goto b
	}
	oD = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[127])))
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(oE)+76))
	if gD == 0 {
		goto dK
	}
	oF = m.T0[gD].(func(*base.Module, int32, int32, int32) int32)(m, l0, gC, bz)
	a = m.M
	gE = oF
dL:
	gF = 0
	if gE < gF {
		g = gF
		h = gB
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
av:
	s = 0
	gI = b + 48
	t = 0
	goto ao
dK:
	oG = m.Env.PyObject_SetAttr(m, l0, gC, bz)
	a = m.M
	gE = oG
	goto dL
dm:
	oJ = m.Env.PyObject_SetAttr(m, l0, gM, gL)
	a = m.M
	gO = oJ
	goto dn
do:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gQ
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[138])))
	H = Fn11250(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	if H == 0 {
		j = s
		k = gQ
		l = t
		n = 1499
		o = c
		goto d
	}
	oM = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[139])))
	oN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if gS == 0 {
		goto dM
	}
	oO = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, H, gR)
	a = m.M
	cq = oO
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	gT = 1499
	if cq != 0 {
		goto dO
	}
	aj = c
	ak = s
	al = 0
	am = t
	an = gT
	goto T
dM:
	oP = m.Env.PyObject_GetAttr(m, H, gR)
	a = m.M
	cq = oP
	goto dN
dO:
	gU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gU {
		goto aw
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gV
	if gV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	oR = m.G28
	if oQ == oR {
		goto dP
	}
	bA = b + 4
	bB = -2147483648
	aG = 0
M:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = Fn11261(m, bC, bA, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn11230(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g1 {
		goto ax
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g2
	if g2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ax:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	if Q == cv {
		a3 = s
		a4 = cv
		a5 = t
		a6 = gT
		a7 = c
		goto i
	}
	oS = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[140])))
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(oT)+76))
	if g4 == 0 {
		goto dQ
	}
	oU = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, l0, g3, Q)
	a = m.M
	g5 = oU
dR:
	g6 = 0
	if g6 <= g5 {
		goto dS
	}
	j = s
	k = g6
	l = t
	n = 1499
	o = c
	goto d
dP:
	ac = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gW {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gW + 1
dT:
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gX {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gX + 1
dU:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	cu = 1
	gY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gY {
		bA = b
		bB = cu
		aG = ac
		goto M
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = gZ
	if gZ != 0 {
		bA = b
		bB = cu
		aG = ac
		goto M
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	bA = b
	bB = cu
	aG = ac
	goto M
dQ:
	oV = m.Env.PyObject_SetAttr(m, l0, g3, Q)
	a = m.M
	g5 = oV
	goto dR
dS:
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g7 {
		goto ay
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g8
	if g8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	oW = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[141])))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(oX)+76))
	if hb == g9 {
		goto dV
	}
	oY = m.G23
	oZ = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, l0, ha, oY)
	a = m.M
	hc = oZ
dW:
	hd = 0
	if hd <= hc {
		goto dX
	}
	j = s
	k = hd
	l = t
	n = 1500
	o = c
	goto d
dV:
	o0 = m.G23
	o1 = m.Env.PyObject_SetAttr(m, l0, ha, o0)
	a = m.M
	hc = o1
	goto dW
dX:
	o2 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[142])))
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(o3)+76))
	if hf == 0 {
		goto dY
	}
	o4 = m.G24
	o5 = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, l0, he, o4)
	a = m.M
	hg = o5
dZ:
	hh = 0
	if hh <= hg {
		goto d0
	}
	j = s
	k = hh
	l = t
	n = 1501
	o = c
	goto d
dY:
	o6 = m.G24
	o7 = m.Env.PyObject_SetAttr(m, l0, he, o6)
	a = m.M
	hg = o7
	goto dZ
d0:
	cw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11249(m, cw, b+36, b+40, b+44)
	a = m.M
	o8 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[99])))
	if l2 == hi {
		goto d1
	}
	o9 = m.G5
	if l2 == o9 {
		goto az
	}
	pa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pb = m.G11
	if pa != pb {
		goto d2
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pc != 1 {
		goto d3
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cx = aH & 32
	hj = int32(uint32(aH)>>2) & 7
	if hj == 1 {
		goto d4
	}
	if hj != 2 {
		goto d5
	}
	if cx == 0 {
		goto d6
	}
	if aH&64 != 0 {
		goto d7
	}
	hk = 28
d8:
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hk))))
	aI = pd
t:
	if aI == 114 {
		ho = 2
		goto d9
	}
d3:
	ho = 3
d9:
	hr = base.B2i32(2 == ho)
ea:
	if hr == 0 {
		goto az
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	hs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hs {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hs + 1
eb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[143])))
	aJ = m.Env.PyObject_VectorcallMethod(m, pn, b, int32(-2147483647), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	po = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, po)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	if aJ != 0 {
		goto ec
	}
	u = bD
	v = 1505
e:
	sH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, sH)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	Fn11230(m, u)
	a = m.M
	Fn11230(m, c3)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11230(m, sI)
	a = m.M
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, sJ)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11230(m, sK)
	a = m.M
	c4 = m.G1
	Fn11252(m, c4+77640, v, c4+2891)
	a = m.M
	Fn11253(m, cw, b+48, b+52, b+56)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[136])))
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if j2 == c3 {
		goto ed
	}
	sM = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, l0, j1)
	a = m.M
	a1 = sM
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	if a1 != 0 {
		goto ef
	}
	bO = 1539
N:
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11254(m, cw, s0, s1, s2)
	a = m.M
	j = s
	k = a1
	l = t
	n = bO
	o = c
	goto d
k:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11230(m, s3)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11230(m, s4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bP
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11230(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	ka = m.G5
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < kb {
		kd = ka
		goto eg
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = kb + 1
	kd = kc
eg:
	bd = c
	kw = kd
	be = s
	bf = bP
	bg = t
	goto bi
az:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cy {
		hw = cy
		goto eh
	}
	hv = cy + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hv
	hw = hv
eh:
	pp = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	if l2 == hx {
		cA = hw
		goto ei
	}
	pq = m.G5
	if l2 == pq {
		goto ej
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ps = m.G11
	if pr != ps {
		goto ek
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pt != 1 {
		goto el
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cz = aK & 32
	hy = int32(uint32(aK)>>2) & 7
	if hy == 1 {
		goto em
	}
	if hy != 2 {
		goto en
	}
	if cz == 0 {
		goto eo
	}
	if aK&64 != 0 {
		goto ep
	}
	hz = 28
eq:
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hz))))
	aL = pu
u:
	if aL == 119 {
		hD = 2
		goto er
	}
el:
	hD = 3
er:
	hG = base.B2i32(2 == hD)
es:
	if hG == 0 {
		goto et
	}
	pG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cA = pG
ei:
	if 1073741823 < cA {
		goto aA
	}
	hH = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hH
	if hH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
eu:
	pU = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[107])))
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(pV)+76))
	if hV == 0 {
		goto ev
	}
	pW = m.G23
	pX = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, l0, hU, pW)
	a = m.M
	hW = pX
ew:
	hX = 0
	if hX <= hW {
		goto ex
	}
	u = hX
	v = 1509
	goto e
d2:
	hp = 0
	pl = m.Env.PyObject_RichCompare(m, l2, hi, int32(2))
	a = m.M
	hq = Fn11425(m, pl)
	a = m.M
	if hp <= hq {
		hr = hq
		goto ea
	}
	u = hp
	v = 1504
	goto e
d5:
	if cx == 0 {
		goto ey
	}
	if aH&64 != 0 {
		goto ez
	}
	hm = 28
eA:
	hn = l2 + hm
eB:
	pk = *(*int32)(unsafe.Add(a, uint32(hn)))
	aI = pk
	goto t
d6:
	ph = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(ph))))
	aI = pi
	goto t
d4:
	if cx == 0 {
		goto eC
	}
	if aH&64 != 0 {
		goto eD
	}
	hl = 28
eE:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hl))))
	aI = pe
	goto t
d7:
	hk = 20
	goto d8
eC:
	pf = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf))))
	aI = pg
	goto t
eD:
	hl = 20
	goto eE
ey:
	pj = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hn = pj
	goto eB
ez:
	hm = 20
	goto eA
ec:
	ht = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ht {
		goto aB
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hu
	if hu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto k
f:
	sE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11254(m, aO, sE, sF, sG)
	a = m.M
	u = K
	v = L
	goto e
aC:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11230(m, sB)
	a = m.M
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	sC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn11230(m, sC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c2
	sD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11230(m, sD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c2
	goto k
O:
	Fn11230(m, cZ)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	se = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11230(m, se)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	sf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, sf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	sg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11230(m, sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	jV = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	if jV == a0 {
		jW = cD
		goto eF
	}
	sh = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	jW = sh
eF:
	si = m.G55
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = m.G4
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = Fn11304(m, jW, sl, sj)
	a = m.M
	if sm != 0 {
		goto eG
	}
	j0 = 1519
eH:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+20))
	st = *(*int32)(unsafe.Add(a, uint32(b)+16))
	su = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11254(m, aP, ss, st, su)
	a = m.M
	K = 0
	L = j0
	goto f
v:
	rz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, rz)
	a = m.M
	bJ = 0
	Fn11230(m, bJ)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, rA)
	a = m.M
	rB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11230(m, rB)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	if aY != 0 {
		goto eI
	}
	jn = 0
	aZ = jn
	bK = jn
P:
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[144])))
	cO = Fn11250(m, rD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	if cO != 0 {
		goto eJ
	}
	C = 0
	D = 1528
g:
	sb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	sc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11254(m, U, sb, sc, sd)
	a = m.M
	u = C
	v = D
	goto e
aD:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rw
	rx = m.G35
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	af = Fn11261(m, ry, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	Fn11230(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	jk = 1537
	if af == aW {
		u = aW
		v = jk
		goto e
	}
	bI = 0
	Fn11302(m, af, bI, bI, bI)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto aE
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	u = bI
	v = jk
	goto e
aF:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11249(m, U, b+24, b+28, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i3 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i3 + 1
eK:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[143])))
	aU = m.Env.PyObject_VectorcallMethod(m, re, b, int32(-2147483647), cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	rf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, rf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	if aU != 0 {
		goto eL
	}
	aX = 1525
	goto v
aG:
	if i2 == 0 {
		goto aD
	}
	goto aF
eM:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, q7)
	a = m.M
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11230(m, q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	ra = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11254(m, aO, ra, rb, rc)
	a = m.M
	goto k
eN:
	qT = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[102])))
	if l2 == iT {
		goto aF
	}
	qU = m.G5
	if l2 == qU {
		goto aD
	}
	qV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qW = m.G11
	if qV != qW {
		goto eO
	}
	qX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if qX != 1 {
		goto eP
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cK = aS & 32
	iU = int32(uint32(aS)>>2) & 7
	if iU == 1 {
		goto eQ
	}
	if iU != 2 {
		goto eR
	}
	if cK == 0 {
		goto eS
	}
	if aS&64 != 0 {
		goto eT
	}
	iV = 28
eU:
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(l2+iV))))
	aT = qY
w:
	if aT == 97 {
		iZ = 2
		goto eV
	}
eP:
	iZ = 3
eV:
	i2 = base.B2i32(2 == iZ)
	goto aG
x:
	hR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hR {
		goto aH
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hS
	if hS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aH:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hT
	if bE == hT {
		goto eN
	}
	goto eu
et:
	pH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[104])))
	if l2 != hI {
		goto eW
	}
	bE = 1
	goto x
ej:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[104])))
	pF = m.G5
	bE = base.B2i32(pE == pF)
	goto x
ek:
	hE = 0
	pC = m.Env.PyObject_RichCompare(m, l2, hx, int32(2))
	a = m.M
	hF = Fn11425(m, pC)
	a = m.M
	if hE <= hF {
		hG = hF
		goto es
	}
	u = hE
	v = 1506
	goto e
en:
	if cz == 0 {
		goto eX
	}
	if aK&64 != 0 {
		goto eY
	}
	hB = 28
eZ:
	hC = l2 + hB
e0:
	pB = *(*int32)(unsafe.Add(a, uint32(hC)))
	aL = pB
	goto u
eo:
	py = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(py))))
	aL = pz
	goto u
em:
	if cz == 0 {
		goto e1
	}
	if aK&64 != 0 {
		goto e2
	}
	hA = 28
e3:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hA))))
	aL = pv
	goto u
ep:
	hz = 20
	goto eq
e1:
	pw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(pw))))
	aL = px
	goto u
e2:
	hA = 20
	goto e3
eX:
	pA = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hC = pA
	goto e0
eY:
	hB = 20
	goto eZ
eW:
	pI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pJ = m.G11
	if pI != pJ {
		goto e4
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pK != 1 {
		goto e5
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cB = aM & 32
	hJ = int32(uint32(aM)>>2) & 7
	if hJ == 1 {
		goto e6
	}
	if hJ != 2 {
		goto e7
	}
	if cB == 0 {
		goto e8
	}
	if aM&64 != 0 {
		goto e9
	}
	hK = 28
fa:
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hK))))
	aN = pL
y:
	if aN == 120 {
		hO = 2
		goto fb
	}
e5:
	hO = 3
fb:
	bE = base.B2i32(2 == hO)
	goto x
e4:
	hP = 0
	pT = m.Env.PyObject_RichCompare(m, l2, hI, int32(2))
	a = m.M
	hQ = Fn11425(m, pT)
	a = m.M
	if hP <= hQ {
		bE = hQ
		goto x
	}
	u = hP
	v = 1506
	goto e
e7:
	if cB == 0 {
		goto fc
	}
	if aM&64 != 0 {
		goto fd
	}
	hM = 28
fe:
	hN = l2 + hM
ff:
	pS = *(*int32)(unsafe.Add(a, uint32(hN)))
	aN = pS
	goto y
e8:
	pP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(pP))))
	aN = pQ
	goto y
e6:
	if cB == 0 {
		goto fg
	}
	if aM&64 != 0 {
		goto fh
	}
	hL = 28
fi:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hL))))
	aN = pM
	goto y
e9:
	hK = 20
	goto fa
fg:
	pN = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(pN))))
	aN = pO
	goto y
fh:
	hL = 20
	goto fi
fc:
	pR = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hN = pR
	goto ff
fd:
	hM = 20
	goto fe
ev:
	pY = m.G23
	pZ = m.Env.PyObject_SetAttr(m, l0, hU, pY)
	a = m.M
	hW = pZ
	goto ew
ex:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11249(m, aO, b+32, b+28, b+24)
	a = m.M
	p0 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[136])))
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if hZ == 0 {
		goto fj
	}
	p2 = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, l0, hY)
	a = m.M
	y = p2
fk:
	if y == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	h0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h0 {
		h1 = y
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h0 + 1
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h1 = p4
fl:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(b))) = h1
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[146])))
	R = m.Env.PyObject_VectorcallMethod(m, p6, b, int32(-2147483647), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, p7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC
	h2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h2 {
		goto aI
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h3
	if h3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aI:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h4
	if R == h4 {
		goto Q
	}
	p8 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[147])))
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(p9)+76))
	if h6 == 0 {
		goto fm
	}
	qa = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, l0, h5, R)
	a = m.M
	h7 = qa
fn:
	if h7 < 0 {
		goto Q
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h8 {
		goto aJ
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h9
	if h9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aJ:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ia
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11249(m, aP, b+20, b+16, b+12)
	a = m.M
	qc = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[136])))
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(qd)+72))
	if ic == ia {
		goto fo
	}
	qe = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l0, ib)
	a = m.M
	I = qe
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	cD = 0
	if I == cD {
		cZ = cD
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	id = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < id {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = id + 1
fq:
	qg = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[147])))
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if ig == 0 {
		goto fr
	}
	qi = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, l0, ie)
	a = m.M
	S = qi
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	if S != 0 {
		goto ft
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cZ = qk
	goto O
fj:
	p3 = m.Env.PyObject_GetAttr(m, l0, hY)
	a = m.M
	y = p3
	goto fk
Q:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, qq)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	Fn11230(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	qr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	qs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11230(m, qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	io = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	if io == z {
		ip = z
		goto fu
	}
	qt = *(*int32)(unsafe.Add(a, uint32(io)+4))
	ip = qt
fu:
	qu = m.G55
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = m.G4
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = Fn11304(m, ip, qx, qv)
	a = m.M
	if qy != 0 {
		goto fv
	}
	K = z
	L = 1511
	goto f
fm:
	qb = m.Env.PyObject_SetAttr(m, l0, h5, R)
	a = m.M
	h7 = qb
	goto fn
fo:
	qf = m.Env.PyObject_GetAttr(m, l0, ib)
	a = m.M
	I = qf
	goto fp
fr:
	qj = m.Env.PyObject_GetAttr(m, l0, ie)
	a = m.M
	S = qj
	goto fs
ft:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	ih = 0
	aQ = m.Env.PyObject_VectorcallMethod(m, qm, b, int32(-2147483646), ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	Fn11230(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ii {
		goto aK
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ij
	if ij != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ik = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ik {
		goto aL
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = il
	if il != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aL:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cF
	if aQ == cF {
		cZ = cF
		goto O
	}
	im = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < im {
		goto aM
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = in
	if in != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aM:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	qn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11230(m, qn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	qo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11230(m, qo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	qp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11230(m, qp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	goto aC
fv:
	cG = m.G1
	Fn11252(m, cG+77640, 1511, cG+2891)
	a = m.M
	Fn11253(m, aO, b+52, b+60, b+48)
	a = m.M
	bG = 1513
	qz = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[149])))
	A = Fn11250(m, qz)
	a = m.M
	if A == 0 {
		K = z
		L = bG
		goto f
	}
	qA = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[136])))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(qB)+72))
	if ir == 0 {
		goto fw
	}
	qC = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, l0, iq)
	a = m.M
	ad = qC
fx:
	if ad != 0 {
		goto fy
	}
	K = A
	L = bG
	goto f
fw:
	qD = m.Env.PyObject_GetAttr(m, l0, iq)
	a = m.M
	ad = qD
	goto fx
fy:
	qE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qF = m.G28
	if qE == qF {
		goto fz
	}
	aR = A
	iw = b + 4
	cJ = 0
	ix = -2147483647
fA:
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	T = Fn11261(m, aR, iw, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	Fn11230(m, cJ)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iy {
		goto aN
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iz
	if iz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	iA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iA {
		goto aO
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iB
	if iB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	if T != 0 {
		goto fB
	}
	K = 0
	L = bG
	goto f
fz:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	is = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < is {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = is + 1
fC:
	it = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < it {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = it + 1
fD:
	iu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iu {
		goto aP
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iv
	if iv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	aR = cH
	iw = b
	cJ = cI
	ix = 2
	goto fA
fB:
	qG = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[136])))
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(qH)+76))
	if iD == 0 {
		goto fE
	}
	qI = m.T0[iD].(func(*base.Module, int32, int32, int32) int32)(m, l0, iC, T)
	a = m.M
	iE = qI
fF:
	iF = 0
	if iE < iF {
		K = iF
		L = bG
		goto f
	}
	iG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iG {
		goto aQ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iH
	if iH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iI
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[108])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[147])))
	qK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(qK)+76))
	if iM == iI {
		goto fG
	}
	qL = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, l0, iL, iK)
	a = m.M
	iN = qL
fH:
	iO = 0
	if iO <= iN {
		goto fI
	}
	K = iO
	L = 1514
	goto f
fE:
	qJ = m.Env.PyObject_SetAttr(m, l0, iC, T)
	a = m.M
	iE = qJ
	goto fF
fG:
	qM = m.Env.PyObject_SetAttr(m, l0, iL, iK)
	a = m.M
	iN = qM
	goto fH
fI:
	qN = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[141])))
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(qO)+76))
	if iQ == 0 {
		goto fJ
	}
	qP = m.G24
	qQ = m.T0[iQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, iP, qP)
	a = m.M
	iR = qQ
fK:
	iS = 0
	if iS <= iR {
		goto eM
	}
	K = iS
	L = 1515
	goto f
fJ:
	qR = m.G24
	qS = m.Env.PyObject_SetAttr(m, l0, iP, qR)
	a = m.M
	iR = qS
	goto fK
eO:
	i0 = 0
	q6 = m.Env.PyObject_RichCompare(m, l2, iT, int32(2))
	a = m.M
	i1 = Fn11425(m, q6)
	a = m.M
	if i0 <= i1 {
		i2 = i1
		goto aG
	}
	u = i0
	v = 1522
	goto e
eR:
	if cK == 0 {
		goto fL
	}
	if aS&64 != 0 {
		goto fM
	}
	iX = 28
fN:
	iY = l2 + iX
fO:
	q5 = *(*int32)(unsafe.Add(a, uint32(iY)))
	aT = q5
	goto w
eS:
	q2 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(q2))))
	aT = q3
	goto w
eQ:
	if cK == 0 {
		goto fP
	}
	if aS&64 != 0 {
		goto fQ
	}
	iW = 28
fR:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+iW))))
	aT = qZ
	goto w
eT:
	iV = 20
	goto eU
fP:
	q0 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(q0))))
	aT = q1
	goto w
fQ:
	iW = 20
	goto fR
fL:
	q4 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	iY = q4
	goto fO
fM:
	iX = 20
	goto fN
eL:
	i4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i4 {
		goto aR
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i5
	if i5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aR:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i6
	rg = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[136])))
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if i8 == i6 {
		goto fS
	}
	ri = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, l0, i7)
	a = m.M
	B = ri
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	cN = 1527
	if B == 0 {
		aX = cN
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	i9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i9 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = i9 + 1
fU:
	rk = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[147])))
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(rl)+72))
	if jb == 0 {
		goto fV
	}
	rm = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	ae = rm
fW:
	if ae == 0 {
		aX = cN
		goto v
	}
	ro = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = ro
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	jc = 0
	aV = m.Env.PyObject_VectorcallMethod(m, rq, b, int32(-2147483646), jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	rr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, rr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jd {
		goto aS
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = je
	if je != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jh
	if aV == jh {
		aX = cN
		goto v
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ji {
		goto aU
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jj
	if jj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aU:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	rs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11230(m, rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bH
	rt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn11230(m, rt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	ru = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11230(m, ru)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	goto k
fS:
	rj = m.Env.PyObject_GetAttr(m, l0, i7)
	a = m.M
	B = rj
	goto fT
fV:
	rn = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	ae = rn
	goto fW
eI:
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	jo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jo {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = jo + 1
fX:
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	if ah == 0 {
		aZ = ag
		bK = 0
		goto P
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jp {
		aZ = ag
		bK = ah
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = jp + 1
	aZ = ag
	bK = ah
	goto P
eJ:
	rE = Fn11292(m, aZ, cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jq = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jq {
		goto aV
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jr
	if jr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aV:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	Fn11293(m, U, aZ, aY, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if rE == J {
		C = J
		D = aX
		goto g
	}
	cQ = m.G1
	Fn11252(m, cQ+77640, aX, cQ+2891)
	a = m.M
	Fn11253(m, U, b+56, b+52, b+48)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[136])))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if jt == 0 {
		goto fY
	}
	rG = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, l0, js)
	a = m.M
	ai = rG
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	cR = 1530
	if ai == 0 {
		C = J
		D = cR
		goto g
	}
	rI = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[148])))
	rJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if jv == 0 {
		goto f0
	}
	rK = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, ai, ju)
	a = m.M
	V = rK
f1:
	if V == 0 {
		C = J
		D = cR
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jw = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jw {
		goto aW
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jx
	if jx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aW:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[150])))
	jy = Fn11303(m, V, rN, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	if jy != 0 {
		goto f2
	}
	C = V
	D = cR
	goto g
fY:
	rH = m.Env.PyObject_GetAttr(m, l0, js)
	a = m.M
	ai = rH
	goto fZ
f0:
	rL = m.Env.PyObject_GetAttr(m, ai, ju)
	a = m.M
	V = rL
	goto f1
f2:
	jz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jz {
		goto aX
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jA
	if jA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aX:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jB = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jB {
		goto aY
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jC
	if jC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aY:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jD
	rO = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[107])))
	rP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(rP)+76))
	if jF == jD {
		goto f3
	}
	rQ = m.G23
	rR = m.T0[jF].(func(*base.Module, int32, int32, int32) int32)(m, l0, jE, rQ)
	a = m.M
	jG = rR
f4:
	cU = 0
	if cU <= jG {
		goto f5
	}
	C = cU
	D = 1534
	goto g
f3:
	rS = m.G23
	rT = m.Env.PyObject_SetAttr(m, l0, jE, rS)
	a = m.M
	jG = rT
	goto f4
f5:
	rU = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[136])))
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(rV)+72))
	if jI == 0 {
		goto f6
	}
	rW = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, l0, jH)
	a = m.M
	p = rW
f7:
	cV = 1535
	if p == 0 {
		C = cU
		D = cV
		goto g
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jJ {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jJ + 1
f8:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	jK = m.Env.PyObject_VectorcallMethod(m, rZ, b, int32(-2147483647), cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jL {
		bL = jK
		goto f9
	}
	cX = jL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		jN = cX
		goto ga
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jM {
		goto aZ
	}
	jN = jM
ga:
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jO
	if jO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bL = r0
f9:
	if bL == 0 {
		C = cW
		D = cV
		goto g
	}
	r1 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[147])))
	r2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(r2)+76))
	if jQ == 0 {
		goto gb
	}
	r3 = m.T0[jQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, jP, bL)
	a = m.M
	jR = r3
gc:
	jS = 0
	if jR < jS {
		C = jS
		D = cV
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jT {
		goto a0
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jU
	if jU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
a0:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11230(m, r5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, r6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11230(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bM
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11254(m, U, r8, r9, sa)
	a = m.M
	goto k
f6:
	rX = m.Env.PyObject_GetAttr(m, l0, jH)
	a = m.M
	p = rX
	goto f7
gb:
	r4 = m.Env.PyObject_SetAttr(m, l0, jP, bL)
	a = m.M
	jR = r4
	goto gc
gd:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11230(m, sv)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	sw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11230(m, sw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	sx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11230(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	sy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11254(m, aP, sy, sz, sA)
	a = m.M
	goto aC
eG:
	c0 = m.G1
	Fn11252(m, c0+77640, 1519, c0+2891)
	a = m.M
	Fn11253(m, aP, b+48, b+60, b+52)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[141])))
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(sn)+76))
	if jY == 0 {
		goto ge
	}
	so = m.G24
	sp = m.T0[jY].(func(*base.Module, int32, int32, int32) int32)(m, l0, jX, so)
	a = m.M
	jZ = sp
gf:
	if 0 <= jZ {
		goto gd
	}
	j0 = 1521
	goto eH
ge:
	sq = m.G24
	sr = m.Env.PyObject_SetAttr(m, l0, jX, sq)
	a = m.M
	jZ = sr
	goto gf
ed:
	sN = m.Env.PyObject_GetAttr(m, l0, j1)
	a = m.M
	a1 = sN
	goto ee
ef:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j3
	sO = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[136])))
	sP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(sP)+76))
	if j5 == j3 {
		goto gg
	}
	sQ = m.G5
	sR = m.T0[j5].(func(*base.Module, int32, int32, int32) int32)(m, l0, j4, sQ)
	a = m.M
	j6 = sR
gh:
	if 0 <= j6 {
		goto gi
	}
	bO = 1540
	goto N
gg:
	sS = m.G5
	sT = m.Env.PyObject_SetAttr(m, l0, j4, sS)
	a = m.M
	j6 = sT
	goto gh
gi:
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j7 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j7 + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[151])))
	a2 = m.Env.PyObject_VectorcallMethod(m, sV, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	Fn11230(m, l0)
	a = m.M
	if a2 == 0 {
		bO = 1541
		goto N
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j8 {
		goto a1
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j9
	if j9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	sW = m.Env.PyThreadState_Get(m)
	a = m.M
	sX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	sY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11293(m, sW, sX, sY, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = 1542
	goto N
}
func Fn12206(m *base.Module, l0 int32) int32 {
	a := m.M
	var ef, d, eg, bq, eh, ei, ej, br, bs, at, aQ, bt, bu, bv, bw, bx int32
	var by, aR, ek, el, em, en, aS, aT, bz, eo, bA, aU, ep, bB, eq, bC int32
	var bD, bE, bF, bG, bH, bI, aV, g, ac, bJ, bK, aW, er, es, P, au int32
	var z, et, eu, bL, bM, ev, bN, bO, aX, ad, ew, ex, aY, av, aZ, a0 int32
	var aw, ax, a1, a2, ay, a3, ey, ez, bP, bQ, az, eA, aA, bR, bS, eB int32
	var bT, bU, a4, aB, bV, eC, bW, bX, a5, a6, bY, bZ, b0, b1, b2, a7 int32
	var aC, aD, eD, eE, eF, b3, eG, b4, eH, b5, eI, b6, eJ, b7, ae, b8 int32
	var b9, ca, cb, eK, eL, cc, eM, eN, a8, eO, cd, eP, eQ, eR, a9, eS int32
	var eT, eU, eV, ba, eW, eX, ce, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, bb, Q, cf, cg, e9, fa, fb, ch, ci, j, bc, fc, fd, R int32
	var cj, fe, ff, fg, ck, cl, af, fh, fi, fj, fk, v, fl, fm, bd, cm int32
	var cn, co, fn, fo, fp, cp, cq, ag, fq, fr, fs, ft, w, fu, fv, be int32
	var cr, cs, ct, fw, fx, fy, cu, cv, ah, fz, fA, fB, fC, A, fD, cw int32
	var cx, fE, fF, fG, cy, cz, ai, fH, fI, fJ, fK, B, fL, cA, cB, fM int32
	var fN, fO, cC, cD, aj, fP, fQ, fR, fS, C, fT, cE, cF, fU, fV, fW int32
	var cG, cH, fX, fY, x, fZ, cI, f0, cJ, f1, f2, e, cK, cL, cM, cN int32
	var aE, bf, f3, f4, y, f5, cO, f6, cP, f7, f8, l, cQ, cR, f9, cS int32
	var ga, cT, gb, gc, D, cU, cV, gd, ge, ak, cW, cX, gf, gg, E, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, gh, gi, gj, gk, gl, gm, gn, S int32
	var c7, c8, c9, da, db, gp, gq, gr, dc, dd, al, gs, gt, gu, gv, i int32
	var gw, aF, gx, gy, de, bg, gz, gA, df, gB, gC, dg, dh, gD, gE, gF int32
	var di, dj, dk, dl, bh, gG, dm, gH, gI, dn, am, gJ, gK, gL, gM, F int32
	var gN, do, dp, gO, gP, gQ, dq, dr, gR, gS, aG, f, ds, dt, h, n int32
	var o, p, q, du, dv, k, aH, bi, dw, gT, gU, r, gV, gW, dx, dy int32
	var gX, gY, G, gZ, dz, g0, g1, g2, dA, dB, dC, dD, dE, dF, dG, dH int32
	var bj, g3, g4, g5, g6, g7, g8, T, bk, dI, g9, H, dJ, aI, dK, dL int32
	var dM, dN, dO, dP, dQ, U, dR, ha, hb, hc, dS, dT, I, J, K, L int32
	var N, dU, dV, an, ao, ap, aq, dW, V, W, O, X, Y, dX, dY, aJ int32
	var aK, aL, aM, dZ, d0, Z, aa, ab, s, t, u, d1, d2, ar, as, aN int32
	var aO, bl, d3, d4, d5, hd, he, hf, bm, bn, d6, d7, d8, d9, b, c int32
	var hg, ea, hh, hi, bo, eb, aP, hj, ec, ed, hk, hl, hm, hn, ho, hp int32
	var ee, bp int32
	_, _, _, _, _, _, _, _, _, _ = eo, fl, fu, fD, fL, fT, gl, gw, gN, gZ
	ef = m.G0
	d = ef - 272
	m.G0 = d
	eg = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[152])))
	if bq == 0 {
		goto U
	}
	if bq != l0 {
		goto V
	}
	bp = 0
k:
	m.G0 = d + 272
	return bp
U:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < br {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = br + 1
W:
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[152]))) = l0
	at = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[153]))) = at
	aQ = 0
	if at != 0 {
		goto X
	}
	b = aQ
	c = 1
a:
	hg = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[152])))
	if ea == 0 {
		goto Y
	}
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[153])))
	if b^1|base.B2i32(hi == 0) != 0 {
		aP = ea
		goto Z
	}
	bo = m.G1
	Fn12224(m, bo+44797, c, bo+2271)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[152])))
	if eb == 0 {
		goto c
	}
	aP = eb
Z:
	hj = m.G1
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[152]))) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto c
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ed
	if ed != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
c:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[152])))
	if hp != 0 {
		goto aa
	}
	ee = -1
ab:
	bp = ee
	goto k
V:
	eh = m.G1
	ei = m.G6
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.Env.PyErr_SetString(m, ej, eh+100622)
	a = m.M
	bp = -1
	goto k
X:
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bt {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bt + 1
ac:
	bu = m.G1
	bv = m.Env.PyImport_AddModuleRef(m, bu+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[154]))) = bv
	if bv == 0 {
		b = aQ
		c = 1
		goto a
	}
	bw = m.G1
	bx = m.Env.PyImport_AddModuleRef(m, bw+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[155]))) = bx
	if bx == 0 {
		b = aQ
		c = 1
		goto a
	}
	by = 0
	aR = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[152])))
	el = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[154])))
	em = m.Env.PyObject_SetAttrString(m, ek, aR+82552, el)
	a = m.M
	if !(by <= em) {
		b = by
		c = 1
		goto a
	}
	en = m.G7
	aS = *(*int32)(unsafe.Add(a, uint32(en)))
	if aS&-65536 == 51314688 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = int32(uint32(aS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+52))) = int32(uint32(aS)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 64424509443
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aT + 44802
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aT + 45249
	bz = d + 64
	eo = m.Env.PyOS_snprintf(m, bz, int32(200), aT+66868, d+32)
	a = m.M
	bA = 1
	aU = 0
	ep = m.Env.PyErr_WarnEx(m, aU, bz, bA)
	a = m.M
	if ep < aU {
		b = aU
		c = bA
		goto a
	}
ad:
	bB = 0
	eq = m.G1
	bC = m.Env.PyTuple_New(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[156]))) = bC
	if bC == 0 {
		b = bB
		c = 1
		goto a
	}
	bD = 0
	bE = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, bE+102944, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[157]))) = bF
	if bF == 0 {
		b = bD
		c = 1
		goto a
	}
	bG = 0
	bH = m.G1
	bI = m.Env.PyUnicode_FromStringAndSize(m, bH+102944, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[158]))) = bI
	if bI == 0 {
		b = bG
		c = 1
		goto a
	}
	aV = 0
	g = m.Env.PyBytes_FromStringAndSize(m, aV, int32(2465))
	a = m.M
	if g == aV {
		b = aV
		c = 1
		goto a
	}
	ac = g + 16
	bJ = 0
	bK = bJ
	aW = bJ
ae:
	er = m.G1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+669152+aW))))
	P = bK
	au = es | 65280
	z = aW + 1
af:
	if au&1 == 0 {
		goto ag
	}
	et = m.G1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et+669152+z))))
	*(*uint8)(unsafe.Add(a, uint32(ac+P))) = uint8(eu)
	bL = 1
	aw = P + bL
	ax = z + bL
ah:
	if 2465 <= uint32(aw) {
		goto ai
	}
	if au&512 == 0 {
		bK = aw
		aW = ax
		goto ae
	}
	P = aw
	au = int32(uint32(au) >> 1)
	z = ax
	goto af
ai:
	if ax != 1946 {
		goto aj
	}
	a1 = 0
	a2 = a1
	ay = a1
	a3 = a1
ak:
	ey = m.G1
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey+668576+ay))))
	bP = ez & 127
	bQ = 0
	az = m.Env.PyUnicode_DecodeUTF8(m, ac+a2, bP, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = az
	if az == bQ {
		aA = az
		goto l
	}
	if uint32(a3) < 19 {
		aA = az
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, d+64)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aA = eA
l:
	if aA != 0 {
		goto al
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	b = 0
	c = 1
	goto a
ag:
	bM = z + 2
	ev = m.G1
	bN = ev + 669152 + z
	bO = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	aX = bO & 255
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bN+1))))
	if bO <= -1 {
		goto am
	}
	aY = bM
	av = ad
	aZ = aX
n:
	a0 = av + 3
	if a0 == 0 {
		goto an
	}
	base.MemoryCopy(m, ac+P, ac+(P-(aZ+av))+-3, a0)
an:
	aw = a0 + P
	ax = aY
	goto ah
am:
	if !(base.I32_extend8_s(ad) < 0) {
		aY = bM
		av = ad & 31
		aZ = ad<<2&384 + aX
		goto n
	}
	ew = m.G1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+669152+z+2))))
	aY = z + 3
	av = ex
	aZ = ad<<7&16256 + aX
	goto n
o:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = d8
	c = d9
	goto a
aj:
	hd = m.G1
	he = m.G6
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.PyErr_SetString(m, hf, hd+66037)
	a = m.M
	bm = 1
	bn = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		b = bn
		c = bm
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	if d7 != 0 {
		b = bn
		c = bm
		goto a
	}
	d8 = bn
	d9 = bm
	goto o
ao:
	a4 = bT
	aB = -44
ap:
	bV = m.G1
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bV+669104+aB+44))))
	bW = eC & 511
	bX = m.Env.PyBytes_FromStringAndSize(m, ac+a4, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV+970244+aB+756))) = bX
	if bX != 0 {
		goto aq
	}
	a5 = 1
	a6 = 0
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		b = a6
		c = a5
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ == 0 {
		d8 = a6
		d9 = a5
		goto o
	}
	b = a6
	c = a5
	goto a
al:
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(eB+970244+ay+184))) = aA
	bT = a2 + bP
	bU = a3 + 1
	if bU != 132 {
		a2 = bT
		ay = ay + 4
		a3 = bU
		goto ak
	}
	goto ao
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto p
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a7 = 184
as:
	aC = 1
	aD = 0
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD+970244+a7)))
	eF = m.Env.PyObject_Hash(m, eE)
	a = m.M
	if eF == -1 {
		b = aD
		c = aC
		goto a
	}
	b3 = a7 + 4
	if b3 != 756 {
		a7 = b3
		goto as
	}
	eG = m.G1
	b4 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[159]))) = b4
	if b4 == 0 {
		b = aD
		c = aC
		goto a
	}
	eH = m.G1
	b5 = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[160]))) = b5
	if b5 == 0 {
		b = aD
		c = aC
		goto a
	}
	eI = m.G1
	b6 = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[161]))) = b6
	if b6 == 0 {
		b = aD
		c = aC
		goto a
	}
	eJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eJ
	b7 = 1
	ae = m.Env.PyTuple_Pack(m, b7, d+16)
	a = m.M
	if ae == 0 {
		goto at
	}
	b8 = m.G1
	b9 = Fn12207(m, 0, b8+858336, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[162]))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ca {
		cc = b9
		goto au
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cb
	if cb != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
av:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[162])))
	cc = eL
au:
	if cc != 0 {
		goto q
	}
at:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto q
	}
	b = b7
	c = 1
	goto a
aq:
	b0 = aB + 4
	if b0 != 0 {
		a4 = a4 + bW
		aB = b0
		goto ap
	}
	goto ar
q:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN != 0 {
		goto b
	}
	a8 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[162])))
	cd = Fn12207(m, eO, a8+858424, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[163]))) = cd
	if cd != 0 {
		goto aw
	}
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP != 0 {
		goto b
	}
aw:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[164])))
	if eR == 0 {
		goto ax
	}
	a9 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[152])))
	eT = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[165])))
	eU = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[166])))
	eV = m.Env.PyObject_SetAttr(m, eS, eT, eU)
	a = m.M
	if eV < 0 {
		goto b
	}
ax:
	ba = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ba == 0 {
		goto b
	}
	eW = m.G1
	eX = m.Env.PyDict_GetItemString(m, ba, eW+44802)
	a = m.M
	if eX != 0 {
		goto ay
	}
	ce = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[152])))
	eZ = m.Env.PyDict_SetItemString(m, ba, ce+44802, eY)
	a = m.M
	if eZ < 0 {
		goto b
	}
ay:
	e0 = Fn12208(m)
	a = m.M
	if e0 < 0 {
		goto b
	}
	e1 = Fn12209(m)
	a = m.M
	if e1 < 0 {
		goto b
	}
	e2 = Fn12210(m)
	a = m.M
	if e2 < 0 {
		goto b
	}
	e3 = Fn12211(m)
	a = m.M
	if e3 < 0 {
		goto b
	}
	e4 = Fn12212(m)
	a = m.M
	if e4 < 0 {
		goto b
	}
	e5 = Fn12213(m)
	a = m.M
	if e5 < 0 {
		goto b
	}
	e6 = Fn12214(m)
	a = m.M
	if e6 < 0 {
		goto b
	}
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[167])))
	bb = 0
	Q = Fn12215(m, e8, bb, bb)
	a = m.M
	if Q == bb {
		goto b
	}
	cf = 0
	cg = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[153])))
	fa = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[167])))
	fb = m.Env.PyDict_SetItem(m, e9, fa, Q)
	a = m.M
	if cf <= fb {
		goto az
	}
	n = Q
	o = 1
	p = cf
	q = 0
d:
	I = n
	J = o
	K = p
	L = q
	N = 0
f:
	dU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dU {
		an = J
		ao = K
		ap = L
		aq = N
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dV
	if dV != 0 {
		an = J
		ao = K
		ap = L
		aq = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	an = J
	ao = K
	ap = L
	aq = N
i:
	dW = 0
	if ao == dW {
		Z = an
		aa = ap
		ab = aq
		goto g
	}
	V = dW
	W = an
	O = ao
	X = ap
	Y = aq
h:
	dX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dX {
		goto r
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dY
	if dY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	if V == 0 {
		Z = W
		aa = X
		ab = Y
		goto g
	}
	aJ = V
	aK = W
	aL = X
	aM = Y
aA:
	dZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dZ {
		Z = aK
		aa = aL
		ab = aM
		goto g
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d0
	if d0 != 0 {
		Z = aK
		aa = aL
		ab = aM
		goto g
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	Z = aK
	aa = aL
	ab = aM
g:
	if aa == 0 {
		ar = Z
		as = ab
		goto j
	}
	s = Z
	t = aa
	u = ab
e:
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		ar = s
		as = u
		goto j
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		ar = s
		as = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ar = s
	as = u
j:
	if as != 0 {
		aN = ar
		aO = as
		goto s
	}
	b = 1
	c = ar
	goto a
b:
	d5 = 1
	b = d5
	c = d5
	goto a
s:
	bl = 1
	d3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d3 {
		b = bl
		c = aN
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d4
	if d4 != 0 {
		b = bl
		c = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	b = bl
	c = aN
	goto a
aB:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	k = Fn12221(m, h)
	a = m.M
	if k != 0 {
		goto aC
	}
	s = 188
	t = f
	u = h
	goto e
az:
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	j = 1
	bc = 0
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[168])))
	R = Fn12215(m, fd, bc, bc)
	a = m.M
	if R == 0 {
		b = j
		c = 2
		goto a
	}
	cj = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[153])))
	ff = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[168])))
	fg = m.Env.PyDict_SetItem(m, fe, ff, R)
	a = m.M
	if !(0 <= fg) {
		n = R
		o = 2
		p = bc
		q = 0
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	af = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[169])))
	fi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[170])))
	fj = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[153])))
	fk = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[171])))
	v = Fn12216(m, af+858224, fh, fi, fj, fk)
	a = m.M
	if v == 0 {
		b = j
		c = 5
		goto a
	}
	fl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	fm = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bd
	cm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cm + 1
aD:
	cn = 0
	co = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[153])))
	fo = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[169])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, v)
	a = m.M
	if !(cn <= fp) {
		n = v
		o = 5
		p = cn
		q = 0
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	ag = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173])))
	fr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[170])))
	fs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[153])))
	ft = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[174])))
	w = Fn12216(m, ag+858240, fq, fr, fs, ft)
	a = m.M
	if w == 0 {
		b = j
		c = 35
		goto a
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	fv = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = be
	cr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cr {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
aE:
	cs = 0
	ct = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[153])))
	fx = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[173])))
	fy = m.Env.PyDict_SetItem(m, fw, fx, w)
	a = m.M
	if !(cs <= fy) {
		n = w
		o = 35
		p = cs
		q = 0
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto x
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	ah = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[176])))
	fA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[170])))
	fB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[153])))
	fC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[177])))
	A = Fn12216(m, ah+858256, fz, fA, fB, fC)
	a = m.M
	if A == 0 {
		b = j
		c = 43
		goto a
	}
	fD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	cw = 0
	cx = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[153])))
	fF = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[176])))
	fG = m.Env.PyDict_SetItem(m, fE, fF, A)
	a = m.M
	if !(cw <= fG) {
		n = A
		o = 43
		p = cw
		q = 0
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	ai = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[178])))
	fI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[170])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[153])))
	fK = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[179])))
	B = Fn12216(m, ai+858272, fH, fI, fJ, fK)
	a = m.M
	if B == 0 {
		b = j
		c = 66
		goto a
	}
	fL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	cA = 0
	cB = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[153])))
	fN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[178])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, B)
	a = m.M
	if !(cA <= fO) {
		n = B
		o = 66
		p = cA
		q = 0
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	aj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[180])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[170])))
	fR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[153])))
	fS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[181])))
	C = Fn12216(m, aj+858288, fP, fQ, fR, fS)
	a = m.M
	if C == 0 {
		b = j
		c = 78
		goto a
	}
	fT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	cE = 0
	cF = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[153])))
	fV = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[180])))
	fW = m.Env.PyDict_SetItem(m, fU, fV, C)
	a = m.M
	if !(cE <= fW) {
		n = C
		o = 78
		p = cE
		q = 0
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[167])))
	x = Fn12217(m, fY)
	a = m.M
	if x == 0 {
		b = j
		c = 89
		goto a
	}
	fZ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[182])))
	f0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cJ == 0 {
		goto aF
	}
	f1 = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, x, cI)
	a = m.M
	e = f1
aG:
	if e != 0 {
		goto aH
	}
	cK = 0
	aJ = x
	aK = 89
	aL = cK
	aM = cK
	goto aA
aF:
	f2 = m.Env.PyObject_GetAttr(m, x, cI)
	a = m.M
	e = f2
	goto aG
aH:
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cL {
		goto B
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cM
	if cM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cN + 1
aI:
	aE = 89
	bf = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[167])))
	y = Fn12217(m, f4)
	a = m.M
	if y == 0 {
		V = 0
		W = aE
		O = e
		X = e
		Y = bf
		goto h
	}
	f5 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[182])))
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cP == 0 {
		goto aJ
	}
	f7 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, y, cO)
	a = m.M
	l = f7
aK:
	if l != 0 {
		goto aL
	}
	V = y
	W = aE
	O = e
	X = e
	Y = bf
	goto h
aJ:
	f8 = m.Env.PyObject_GetAttr(m, y, cO)
	a = m.M
	l = f8
	goto aK
aL:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto C
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	f9 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[183])))
	ga = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cT == 0 {
		goto aM
	}
	gb = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, l, cS)
	a = m.M
	D = gb
aN:
	if D != 0 {
		goto aO
	}
	V = 0
	W = aE
	O = e
	X = e
	Y = l
	goto h
aM:
	gc = m.Env.PyObject_GetAttr(m, l, cS)
	a = m.M
	D = gc
	goto aN
aO:
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto D
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[184])))
	ak = Fn12218(m, D, ge)
	a = m.M
	if ak == 0 {
		V = D
		W = aE
		O = e
		X = e
		Y = bf
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cW {
		goto E
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cX
	if cX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ak
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = e
	E = m.Env.PyObject_VectorcallMethod(m, gg, d+64, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto H
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if E == 0 {
		b = j
		c = 89
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+56))
	if c5 == 0 {
		goto aP
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c6 != 0 {
		goto aQ
	}
aP:
	gh = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = gh
	gi = m.G1
	gj = m.G15
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, gi+60018, d)
	a = m.M
aR:
	c7 = 0
	n = E
	o = 89
	p = c7
	q = c7
	goto d
aS:
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c8 {
		goto I
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c9
	if c9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	da = 0
	db = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[153])))
	gq = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[186])))
	gr = m.Env.PyDict_SetItem(m, gp, gq, S)
	a = m.M
	if da <= gr {
		goto aT
	}
	s = 89
	t = S
	u = da
	goto e
aQ:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[187])))
	S = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, E, gn)
	a = m.M
	if S != 0 {
		goto aS
	}
	goto aR
aT:
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto J
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	al = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[188])))
	gt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[170])))
	gu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[153])))
	gv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[189])))
	i = Fn12216(m, al+858304, gs, gt, gu, gv)
	a = m.M
	if i == 0 {
		b = j
		c = 92
		goto a
	}
	gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	aF = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[190])))
	de = m.Env.PyObject_CallObject(m, gy, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = de
	bg = 92
	if de == aF {
		s = bg
		t = i
		u = aF
		goto e
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[186])))
	df = Fn12217(m, gA)
	a = m.M
	if df == 0 {
		s = bg
		t = i
		u = aF
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = df
	gC = m.G2
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = gC + 6786
	dg = 0
	dh = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[153])))
	gE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[188])))
	gF = m.Env.PyDict_SetItem(m, gD, gE, i)
	a = m.M
	if gF < dg {
		s = bg
		t = i
		u = dg
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto K
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[186])))
	bh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[152])))
	gG = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gG)+76))
	if dm == 0 {
		goto aU
	}
	gH = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, bh, dl, 0)
	a = m.M
	dn = gH
aV:
	if 0 <= dn {
		goto aW
	}
	b = j
	c = 115
	goto a
aU:
	gI = m.Env.PyObject_SetAttr(m, bh, dl, int32(0))
	a = m.M
	dn = gI
	goto aV
aW:
	am = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[191])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[170])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[153])))
	gM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[192])))
	F = Fn12216(m, am+858320, gJ, gK, gL, gM)
	a = m.M
	if F == 0 {
		b = j
		c = 118
		goto a
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	do = 0
	dp = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[153])))
	gP = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[191])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, F)
	a = m.M
	if !(do <= gQ) {
		s = 118
		t = F
		u = do
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dq {
		goto L
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dr
	if dr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	gR = m.G21
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gS
	aG = 1
	f = m.Env.PyTuple_FromArray(m, d+64, aG)
	a = m.M
	if f == 0 {
		b = aG
		c = 188
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
aX:
	dt = 0
	h = Fn12220(m, f)
	a = m.M
	if h != 0 {
		goto aB
	}
	n = f
	o = 188
	p = dt
	q = f
	goto d
aC:
	aH = 188
	bi = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[193])))
	gT = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[170])))
	gU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[194])))
	r = Fn12222(m, k, h, dw, dw, gT, gU)
	a = m.M
	if r == 0 {
		I = k
		J = aH
		K = dt
		L = f
		N = h
		goto f
	}
	if h == f {
		goto aY
	}
	gV = m.G1
	gW = m.Env.PyDict_SetItemString(m, r, gV+83084, f)
	a = m.M
	if !(0 <= gW) {
		I = k
		J = aH
		K = r
		L = f
		N = h
		goto f
	}
aY:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto M
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dy
	if dy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[193])))
	G = Fn12223(m, k, gY, h, r)
	a = m.M
	if G == 0 {
		I = k
		J = aH
		K = r
		L = 0
		N = h
		goto f
	}
	gZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	dz = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[153])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[193])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, G)
	a = m.M
	if !(0 <= g2) {
		I = k
		J = aH
		K = r
		L = G
		N = h
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		goto N
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dB
	if dB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto O
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	dE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dE {
		goto P
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	if dF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	dG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bj = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[153])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[195])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[156])))
	g6 = m.Env.PyDict_SetItem(m, g3, g4, g5)
	a = m.M
	if !(0 <= g6) {
		b = aG
		c = 192
		goto a
	}
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[169])))
	T = Fn12217(m, g8)
	a = m.M
	if T == 0 {
		b = aG
		c = 193
		goto a
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bk
	dI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = g9
	H = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[196])))
	if H == bk {
		dO = T
		goto aZ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dJ + 1
a0:
	aI = m.Env.PyObject_Vectorcall(m, T, d+68, int32(-2147483648), H)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto R
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	dM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dM {
		goto S
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dN
	if dN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	if aI != 0 {
		goto a1
	}
	dO = 0
aZ:
	an = 193
	ao = dO
	ap = 0
	aq = bk
	goto i
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dP {
		goto T
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dQ
	if dQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		goto b
	}
	dR = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[153])))
	hb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[197])))
	hc = m.Env.PyDict_SetItem(m, ha, hb, U)
	a = m.M
	if !(0 <= hc) {
		aN = 1
		aO = U
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto c
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto c
Y:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk != 0 {
		goto c
	}
	hl = m.G1
	hm = m.G3
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+44797)
	a = m.M
	goto c
aa:
	ee = 0
	goto ab
}
