//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p11"
	"unsafe"
)

func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, b, aq, u, v, E, ar, as, h, w, F, x, G, i, at int32
	var H, I, au, av, aw, J, K, y, L, p, z, j, k, N, ax, O int32
	var ay, A, az, l, P, Q, aA, aB, aC, aD, aE, R, e, aF, S, aG int32
	var T, aH, aI, c, q, U, V, W, aJ, aK, r, X, B, Y, Z, aa int32
	var aL, aM, ab, aN, ac, aO, d, ad, ae, aP, aQ, af, ag, ah, C, aR int32
	var ai, aS, aT, f, g, aj, s, n, ak, al, t, am, an, ao, o int32
	var aU int64
	_ = aw
	D = 0
	ap = m.G0
	b = ap - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	aq = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	if l3 == D {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto b
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56684
	at = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if -1 < l2 {
		goto r
	}
	H = i + 7675
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if -1 < l2 {
		goto t
	}
	I = i + 24961
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, i+94797, b)
	a = m.M
b:
	ao = m.G1
	Fn481(m, ao+56672, 482, ao+2093)
	a = m.M
	o = 0
c:
	m.G0 = b + 32
	return o
j:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
v:
	ax = m.G5
	if k != ax {
		d = k
		goto d
	}
	O = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3])))
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, ay, A, az)
	a = m.M
	if l == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	e = l
k:
	aF = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if T == 0 {
		goto x
	}
	aH = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	c = aH
y:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < q {
		goto l
	}
	U = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aK, b+24, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	B = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		Z = B
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	aL = m.G5
	if r != 0 {
		goto C
	}
	f = aL
	g = 492
a:
	aj = m.G1
	Fn481(m, aj+56672, g, aj+2093)
	a = m.M
	s = f
	n = 0
D:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		o = n
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		o = n
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = j
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
	j = p
	goto e
E:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= L {
		j = y
		goto e
	}
	p = y
	z = L
	goto g
F:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto E
	default:
		goto q
	}
i:
	ar = m.G1
	as = Fn569(m, l3, l1+l2<<2, b+24, b+20, l2, u, ar+56684)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as < 0 {
		goto F
	}
	if h != 0 {
		k = h
		goto j
	}
	w = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if F < 1073741824 {
		p = w
		z = F
		goto g
	}
	j = w
	goto e
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	goto i
G:
	x = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if G < 1073741824 {
		p = x
		z = G
		goto g
	}
	j = x
	goto e
r:
	H = i + 7248
	goto s
t:
	I = i + 95378
	goto u
z:
	C = 492
	aR = m.G5
	if 1073741823 < q {
		f = aR
		g = C
		goto a
	}
	ai = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	aS = m.G5
	if ai != 0 {
		f = aS
		g = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aT = m.G5
	f = aT
	g = C
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
I:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	af = m.Env.PyObject_VectorcallMethod(m, aQ, b+24, int32(-2147483647), ae)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if af == 0 {
		goto J
	}
	s = d
	n = af
	goto D
w:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto o
	}
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.G5
	aD = m.Env.PyErr_GivenExceptionMatches(m, Q, aB)
	a = m.M
	if aD != 0 {
		goto K
	}
	f = aC
	g = 492
	goto a
o:
	aE = m.G5
	R = Fn484(m, A)
	a = m.M
	if R != 0 {
		e = R
		goto k
	}
	f = aE
	g = 492
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
x:
	aI = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	c = aI
	goto y
C:
	aM = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ab {
		d = r
		goto d
	}
	aN = m.G5
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac
	if ac != 0 {
		d = r
		goto d
	}
	aO = m.G5
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = r
	goto d
J:
	f = d
	g = 493
	goto a
}
func Fn5941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, ui, b, c, iy, uj, uk, iz, fd, ul, um, un, fe, ba, uo, iA int32
	var up, iB, uq, ur, cE, bx, us, ut, uu, uv, iC, iD, cF, cG, cH, ff int32
	var fg, iE, uw, W, ux, uy, cI, cJ, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, uz, cK, iO, iP, iQ, fh, iR, iS, iT, iU, by, iV, uA, uB, fi int32
	var iW, iX, fj, fk, iY, uC, X, uD, uE, cL, cM, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, uF, uG, uH, cN, i7, i8, fl, i9, ja, cO, jb, jc, jd int32
	var uI, je, fm, uJ, jf, uK, uL, aH, jg, jh, ji, jj, jk, fn, fo, jl int32
	var jm, cP, jn, jo, jp, fp, fq, fr, fs, ft, jq, uM, bz, uN, uO, bb int32
	var fu, jr, js, fv, fw, fx, jt, ju, cQ, ah, cR, jv, uP, fy, jw, jx int32
	var bA, fz, jy, jz, fA, jA, jB, jC, fB, jD, uQ, Y, uR, uS, fC, cS int32
	var jE, jF, jG, jH, jI, jJ, jK, uT, uU, bc, cT, jL, jM, jN, fD, jO int32
	var jP, jQ, jR, fE, uV, uW, jS, jT, cU, jU, uX, uY, uZ, fF, jV, u0 int32
	var bB, u1, u2, bd, fG, jW, jX, fH, fI, fJ, jY, jZ, cV, ai, cW, u3 int32
	var u4, u5, bC, j0, j1, fK, fL, j2, j3, j4, j5, j6, u6, j7, fM, u7 int32
	var j8, u8, u9, aI, j9, ka, kb, kc, kd, fN, ke, kf, cX, kg, kh, ki int32
	var kj, cY, cZ, c0, kk, kl, km, kn, va, ko, vb, fO, vc, bD, kp, kq int32
	var vd, ve, vf, kr, fP, vg, fQ, vh, bE, ks, kt, vi, vj, vk, ku, fR int32
	var fS, kv, kw, vl, fT, vm, bF, kx, ky, vn, vo, vp, kz, fU, fV, kA int32
	var kB, vq, fW, vr, bG, kC, kD, vs, vt, vu, kE, fX, fY, vv, fZ, kF int32
	var vw, vx, f0, kG, kH, vy, f1, vz, bH, kI, kJ, vA, vB, vC, kK, f2 int32
	var f3, kL, kM, vD, f4, vE, bI, kN, kO, vF, vG, vH, kP, f5, f6, vI int32
	var f7, kQ, vJ, vK, c1, vL, vM, vN, bJ, c2, vO, vP, kR, kS, vQ, kT int32
	var vR, bK, vS, vT, vU, vV, vW, kU, vX, kV, kW, c3, f8, vY, vZ, v0 int32
	var kX, kY, v1, v2, G, c4, kZ, k0, c5, k1, v3, v4, k2, k3, k4, k5 int32
	var f9, v5, k6, v6, ga, c6, c7, k7, c8, bL, k8, be, x, aj, v7, v8 int32
	var k9, v9, gb, la, gc, lb, gd, lc, ge, ld, le, wa, wb, wc, lf, lg int32
	var gf, lh, li, gg, gh, lj, wd, Z, we, wf, bf, bg, lk, ll, gi, gj int32
	var lm, ln, c9, da, db, dc, wg, wh, dd, lo, lp, lq, gk, lr, ls, de int32
	var lt, lu, lv, lw, ak, df, lx, ly, gl, lz, wi, lA, dg, lB, lC, al int32
	var lD, wj, wk, bh, gm, lE, lF, lG, wl, wm, wn, wo, wp, wq, wr, ws int32
	var lH, lI, wt, bi, gn, gp, lJ, lK, wu, gq, aJ, wv, lL, gr, lM, gs int32
	var lN, ww, aK, P, aa, wx, lO, gt, wy, lP, wz, wA, gu, dh, lQ, lR int32
	var gv, lS, wB, ab, wC, wD, di, dj, lT, lU, lV, lW, lX, lY, lZ, l3 int32
	var l4, dk, dl, l5, l6, gw, l7, l8, wE, wF, gx, K, gy, gz, l9, wG int32
	var wH, ma, mb, bM, mc, dm, md, wI, wJ, me, mf, dn, gA, gB, mg, mh int32
	var mi, do, dp, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, ac int32
	var dq, mv, mw, mx, gC, wK, aL, am, wL, my, wM, wN, wO, wP, wQ, gD int32
	var mz, gE, mA, wR, mB, gF, mC, wS, wT, gG, mD, mE, dr, mF, mG, mH int32
	var ds, mI, mJ, mK, mL, mM, mN, mO, bN, bO, bP, bQ, bR, bS, bj, L int32
	var dt, Q, R, S, gH, mP, gI, wU, gJ, aM, wV, mQ, gK, mR, gL, mS int32
	var wW, mT, mU, mV, gM, wX, wY, du, mW, gN, gO, N, mX, wZ, w0, mY int32
	var mZ, dv, m0, w1, gP, dw, m1, w2, m2, dx, m3, m4, bT, w3, w4, w5 int32
	var w6, gQ, m5, m6, m7, w7, w8, w9, dy, m8, dz, m9, dA, na, dB, y int32
	var xa, dC, bU, xb, nb, bV, xc, bW, xd, xe, xf, nc, nd, aN, aO, aP int32
	var dD, ne, nf, dE, ng, nh, dF, ni, nj, gR, nk, xg, nl, dG, nm, nn int32
	var gS, no, np, gT, nq, xh, nr, dH, ns, nt, gU, gV, nu, nv, nw, xi int32
	var xj, xk, xl, xm, aQ, aR, dI, nx, ny, bX, bY, nz, dJ, nA, nB, nC int32
	var nD, nE, dK, nF, nG, nH, dL, nI, nJ, nK, nL, xn, aS, an, xo, nM int32
	var xp, xq, xr, xs, xt, gW, nN, nO, gX, xu, nP, gY, nQ, xv, xw, gZ int32
	var nR, g0, nS, xx, ao, xy, xz, bZ, b0, nT, nU, g1, g2, nV, nW, ap int32
	var aT, dM, dN, xA, xB, nX, nY, nZ, n0, dO, aq, n1, dP, n2, n3, n4 int32
	var n5, b1, n6, n7, n8, n9, oa, dQ, ob, oc, od, dR, oe, of, og, dS int32
	var oh, oi, oj, dT, ok, ol, om, on, oo, op, oq, xC, xD, p, or, os int32
	var xE, xF, ot, ou, dU, ov, xG, g3, g4, ow, xH, ox, g5, oy, oz, b2 int32
	var xI, xJ, xK, xL, g6, oA, oB, oC, xM, xN, xO, dV, oD, g7, oE, g8 int32
	var oF, oG, oH, g9, b3, b4, oI, oJ, dW, z, oK, oL, oM, xP, dX, b5 int32
	var xQ, oN, xR, b6, xS, oO, xT, xU, oP, oQ, oR, oS, oT, b7, b8, xV int32
	var xW, xX, xY, ha, oU, xZ, oV, x0, x1, oW, oX, x2, oY, x3, bk, x4 int32
	var x5, x6, x7, x8, oZ, x9, ya, o0, o1, dY, hb, yb, yc, yd, o2, o3 int32
	var ye, yf, O, dZ, o4, o5, d0, o6, o7, o8, d1, o9, yg, yh, pa, pb int32
	var pc, pd, hc, yi, pe, yj, hd, d2, d3, pf, d4, b9, he, ar, A, as int32
	var yk, yl, pg, ym, hf, ph, hg, pi, hh, pj, d5, hi, pk, yn, yo, yp int32
	var pl, pm, hj, pn, po, hk, hl, pp, yq, at, yr, ys, bl, ca, pq, pr int32
	var hm, hn, ps, pt, aU, d6, d7, d8, yt, yu, d9, pu, pv, pw, px, py int32
	var ea, pz, pA, pB, pC, au, eb, pD, pE, t, pF, ec, pG, pH, pI, yv int32
	var yw, bm, ho, pJ, pK, pL, yx, yy, yz, yA, yB, yC, yD, yE, pM, pN int32
	var yF, aV, pO, pP, pQ, yG, hp, aW, yH, pR, hq, pS, hr, pT, yI, aX int32
	var ad, T, yJ, pU, hs, yK, pV, yL, yM, ed, pW, ee, pX, pY, pZ, ht int32
	var p0, yN, av, yO, yP, hu, hv, p1, p2, p3, p4, cb, p5, p6, p7, yQ int32
	var yR, ef, p8, p9, qa, qb, qc, eg, qd, qe, hw, qf, yS, cc, yT, yU int32
	var hx, cd, qg, qh, hy, hz, hA, qi, qj, aw, eh, ei, yV, yW, hB, qk int32
	var ql, hC, qm, qn, qo, yX, yY, qp, bn, H, hD, yZ, hE, qq, y0, y1 int32
	var hF, qr, hG, qs, y2, y3, qt, qu, qv, ce, qw, ej, qx, y4, y5, qy int32
	var qz, qA, qB, qC, qD, qE, qF, aY, aZ, ek, qG, qH, qI, qJ, qK, ae int32
	var el, qL, qM, qN, hH, y6, a0, ax, y7, qO, y8, y9, za, zb, zc, hI int32
	var qP, hJ, qQ, zd, qR, hK, qS, ze, zf, hL, qT, qU, em, qV, qW, qX int32
	var en, qY, qZ, q0, q1, q2, q3, q4, eo, ep, eq, er, es, et, eu, cf int32
	var ay, ev, cg, a1, U, V, hM, q5, hN, zg, hO, a2, zh, q6, hP, q7 int32
	var hQ, q8, zi, q9, ra, rb, hR, zj, zk, ew, rc, hS, hT, q, rd, zl int32
	var zm, re, rf, ex, rg, zn, hU, ey, rh, zo, hV, hW, ri, zp, rj, ez int32
	var rk, rl, ch, zq, zr, zs, zt, rm, hX, rn, ro, rp, zu, zv, zw, hY int32
	var hZ, eA, rq, eB, rr, h0, rs, eC, rt, eD, u, zx, ru, zy, ci, a3 int32
	var zz, cj, zA, rv, zB, ck, zC, zD, rw, rx, a4, a5, a6, eE, ry, rz int32
	var eF, rA, rB, eG, zE, rC, rD, eH, rE, rF, rG, rH, eI, rI, rJ, rK int32
	var rL, h1, rM, zF, rN, eJ, rO, rP, eK, eL, rQ, rR, rS, zG, zH, zI int32
	var zJ, zK, bo, bp, bq, eM, rT, rU, rV, eN, rW, rX, rY, rZ, r0, r1 int32
	var r2, eO, r3, r4, r5, eP, r6, r7, r8, r9, zL, a7, az, zM, sa, zN int32
	var zO, zP, zQ, zR, h2, sb, sc, h3, zS, sd, h4, se, zT, zU, h5, sf int32
	var h6, sg, zV, aA, zW, zX, cl, cm, sh, si, h7, h8, sj, sk, aB, a8 int32
	var eQ, eR, zY, zZ, sl, sm, sn, so, eS, aC, sp, eT, sq, sr, ss, st int32
	var cn, su, sv, sw, sx, sy, eU, sz, sA, sB, eV, sC, sD, sE, eW, sF int32
	var sG, sH, eX, sI, sJ, sK, sL, sM, sN, sO, z0, j, sP, sQ, z1, z2 int32
	var sR, sS, h9, sT, z3, ia, eY, sU, z4, ib, eZ, sV, z5, sW, ic, sX int32
	var sY, co, z6, z7, z8, z9, id, sZ, s0, s1, Aa, Ab, Ac, ie, s2, e0 int32
	var s3, e1, s4, ig, s5, s6, ih, s7, s8, cp, cq, cr, s9, ta, e2, v int32
	var tb, tc, td, Ad, Ae, cs, te, Af, ct, Ag, cu, Ah, cv, Ai, Aj, tf int32
	var tg, th, ti, tj, tk, cw, cx, cy, Ak, Al, Am, An, Ao, ii, tl, Ap int32
	var tm, ij, br, a9, tn, to, Aq, e3, e4, tp, tq, tr, Ar, As, At, Au int32
	var Av, ts, aD, af, aE, tt, tu, Aw, tv, tw, ik, il, tx, ty, tz, Ax int32
	var Ay, Az, AA, AB, d, e, f, g, h, tA, B, C, D, w, E, F int32
	var e5, tB, tC, tD, tE, k, l, n, i, o, e6, tF, tG, bs, cz, aF int32
	var s, cA, e7, tH, tI, e8, tJ, tK, tL, tM, AC, tN, tO, AD, I, AE int32
	var J, AF, AG, AH, AI, tP, AJ, tQ, im, tR, in, io, tS, tT, ip, tU int32
	var AK, cB, tV, iq, ir, tW, AL, tX, is, bt, AM, AN, AO, e9, it, tY int32
	var iu, tZ, AP, t0, iv, t1, AQ, t2, cC, iw, AR, ix, fa, t3, t4, fb int32
	var t5, t6, t7, AS, AT, bu, cD, t8, t9, AU, AV, ua, ub, uc, ud, ag int32
	var aG, fc, AW, bv, bw int32
	var AX, AY, ue, uf, AZ, A0, ug, uh int64
	var A1, A2 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vR, vW, w6, w9, xm, xL, xO, x3, x8, zt, zw, zK, z9, Ac, Av, AB
	r = 0
	ui = m.G0
	b = ui - 272
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = r
	iy = b + 236
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch uj {
	case 0:
		goto da
	case 1:
		goto db
	case 2:
		goto dc
	case 3:
		goto dd
	case 4:
		goto de
	case 5:
		goto df
	case 6:
		goto dg
	default:
		bv = b
		bw = r
	}
l:
	m.G0 = bv + 272
	return bw
T:
	AW = *(*int32)(unsafe.Add(a, uint32(fc)+260))
	bv = fc
	bw = AW
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = -1
	Fn5829(m, ag)
	a = m.M
	fc = aG
	goto T
m:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)+248))
	if e7 == 0 {
		goto U
	}
	tH = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < tH {
		goto U
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = tI
	if tI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
U:
	e8 = *(*int32)(unsafe.Add(a, uint32(s)+244))
	if e8 == 0 {
		goto V
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < tJ {
		goto V
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = tK
	if tK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
V:
	if aF == 0 {
		goto W
	}
	tL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < tL {
		goto W
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = tM
	if tM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	AC = *(*int32)(unsafe.Add(a, uint32(cz)+88))
	if AC == 0 {
		ag = bs
		aG = s
		goto d
	}
	tN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+88))
	if tO != 0 {
		goto dh
	}
	I = 0
di:
	AE = m.G25
	J = *(*int32)(unsafe.Add(a, uint32(AE)))
	if I == J {
		goto dj
	}
	AF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+84))
	if -1 < AG {
		goto X
	}
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if AH&64 == 0 {
		goto X
	}
	AI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(AI)+84))
	if -1 < tP {
		goto bA
	}
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if AJ&64 == 0 {
		goto bA
	}
	tQ = 1
	if I == J {
		cB = tQ
		goto n
	}
	im = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if im == 0 {
		goto dk
	}
	tR = *(*int32)(unsafe.Add(a, uint32(im)+8))
	if 1 <= tR {
		goto dl
	}
	tV = 0
dm:
	ix = tV
bB:
	if ix == 0 {
		goto i
	}
dj:
	Fn5946(m, tN, s+232, s+268, s+264)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(s)+232))
	if fa == 0 {
		goto Y
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < t3 {
		goto Y
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = t4
	if t4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
Y:
	fb = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if fb == 0 {
		goto Z
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < t5 {
		goto Z
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = t6
	if t6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
Z:
	t7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(s))) = t7 + 42710
	AS = m.G6
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	bu = m.Env.PyObject_CallFunction(m, AT, t7+24961, s)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if bu != 0 {
		goto dn
	}
	if cD == 0 {
		goto i
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < t8 {
		goto i
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = t9
	if t9 == 0 {
		uc = cD
		goto bC
	}
i:
	ud = m.G1
	Fn5816(m, ud+59386, cA, ud+2650)
	a = m.M
	ag = bs
	aG = s
	goto d
b:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+252))
	if e6 == 0 {
		bs = k
		cz = l
		aF = n
		s = i
		cA = o
		goto m
	}
	tF = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < tF {
		bs = k
		cz = l
		aF = n
		s = i
		cA = o
		goto m
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = tG
	if tG != 0 {
		bs = k
		cz = l
		aF = n
		s = i
		cA = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	bs = k
	cz = l
	aF = n
	s = i
	cA = o
	goto m
c:
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+256))
	if e5 == 0 {
		goto aa
	}
	tB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < tB {
		goto aa
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = tC
	if tC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
aa:
	if E == 0 {
		k = B
		l = C
		n = D
		i = w
		o = F
		goto b
	}
	tD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < tD {
		k = B
		l = C
		n = D
		i = w
		o = F
		goto b
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = tE
	if tE != 0 {
		k = B
		l = C
		n = D
		i = w
		o = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = B
	l = C
	n = D
	i = w
	o = F
	goto b
bD:
	tA = 0
	B = l0
	C = l1
	D = tA
	w = b
	E = tA
	F = 363
	goto c
a:
	B = d
	C = e
	D = 0
	w = f
	E = g
	F = h
	goto c
ab:
	tx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < tx {
		goto bE
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ty
	if ty != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bE:
	tz = 0
	Ax = Fn5945(m)
	a = m.M
	if Ax != 0 {
		d = l0
		e = l1
		f = b
		g = tz
		h = dW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ik
	Ay = m.G1
	Az = m.G24
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	AB = m.Env.PyErr_Format(m, AA, Ay+48057, b+112)
	a = m.M
	d = l0
	e = l1
	f = b
	g = tz
	h = dW
	goto a
o:
	tt = m.G5
	*(*int32)(unsafe.Add(a, uint32(af)+260)) = tt
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	if 1073741823 < tu {
		goto do
	}
	Aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(Aw))) = tu + 1
do:
	if aE == 0 {
		ag = aD
		aG = af
		goto d
	}
	tv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < tv {
		ag = aD
		aG = af
		goto d
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = tw
	if tw != 0 {
		ag = aD
		aG = af
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ag = aD
	aG = af
	goto d
bF:
	ts = 0
	B = l0
	C = l1
	D = ts
	w = b
	E = ts
	F = 386
	goto c
x:
	tp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < tp {
		goto bG
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = tq
	if tq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bG:
	tr = 0
	Ar = Fn5945(m)
	a = m.M
	if Ar != 0 {
		d = l0
		e = l1
		f = b
		g = tr
		h = e2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e4
	As = m.G1
	At = m.G24
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	Av = m.Env.PyErr_Format(m, Au, As+48057, b+224)
	a = m.M
	d = l0
	e = l1
	f = b
	g = tr
	h = e2
	goto a
p:
	tn = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9)+260)) = tn
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < to {
		ag = br
		aG = a9
		goto d
	}
	Aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(Aq))) = to + 1
	ag = br
	aG = a9
	goto d
ac:
	d = l0
	e = l1
	f = b
	g = 0
	h = ij
	goto a
y:
	cf = eo
	ay = ep
	ev = eq
	cg = er
	a1 = es
	U = et
	V = eu
z:
	switch cf {
	case 0:
		goto dp
	case 1:
		goto dq
	case 2:
		goto dr
	default:
	}
	rV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = rV
	eN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eN == rV {
		goto ad
	}
	rW = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < rW {
		goto ad
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = rX
	if rX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
ad:
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rY
	if cg == rY {
		goto ae
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < rZ {
		goto ae
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = r0
	if r0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ae:
	if a1 == 0 {
		goto af
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < r1 {
		goto af
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = r2
	if r2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
af:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if eO == 0 {
		goto ag
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < r3 {
		goto ag
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = r4
	if r4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
ag:
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r5
	eP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if eP == r5 {
		goto ah
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < r6 {
		goto ah
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = r7
	if r7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
ah:
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	zL = m.G25
	if r9 == r8 {
		aC = ay
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r9)+4))
	az = *(*int32)(unsafe.Add(a, uint32(zL)))
	if a7 == az {
		goto ai
	}
	zM = *(*int32)(unsafe.Add(a, uint32(az)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(zM)+84))
	if sa&67108864 == 0 {
		goto ds
	}
	zN = Fn5822(m, a7, az)
	a = m.M
	h5 = zN
bH:
	if h5 == 0 {
		aC = ay
		goto A
	}
ai:
	sf = m.G1
	Fn5816(m, sf+59380, ay, sf+2650)
	a = m.M
	Fn5946(m, l1, b+248, b+256, b+252)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sg = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < sg {
		aA = h6
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = sg + 1
	zV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = zV
dt:
	zW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	zX = m.G21
	if zW == zX {
		goto du
	}
	aB = 0
	a8 = aA
	eQ = -2147483647
	eR = iy
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aB
	zY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = zY
	zZ = Fn5815(m, a8, eR, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zZ
	if aB == 0 {
		goto ak
	}
	sl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < sl {
		goto ak
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = sm
	if sm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ak:
	sn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < sn {
		goto bI
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = so
	if so != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bI:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eS != 0 {
		goto dv
	}
	aC = 404
A:
	sp = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eT = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = ev
	if eT == 0 {
		goto al
	}
	sq = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < sq {
		goto al
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = sr
	if sr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
al:
	if U == 0 {
		goto am
	}
	ss = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ss {
		goto am
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = st
	if st != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	cn = 0
	if V == cn {
		d = l0
		e = l1
		f = b
		g = cn
		h = aC
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < su {
		d = l0
		e = l1
		f = b
		g = cn
		h = aC
		goto a
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = sv
	if sv != 0 {
		d = l0
		e = l1
		f = b
		g = cn
		h = aC
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	d = l0
	e = l1
	f = b
	g = cn
	h = aC
	goto a
dw:
	if 1073741823 < c2 {
		oW = bJ
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c2 + 1
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[5])))
	oW = x1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oW
	oX = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[6])))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[7])))
	x3 = m.Env.PyObject_GetOptionalAttr(m, x2, oY, b+232)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bk != 0 {
		goto dy
	}
	x4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if x4 != 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oY
	x5 = m.G1
	x6 = m.G16
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = m.Env.PyErr_Format(m, x7, x5+64208, b+128)
	a = m.M
dz:
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = oZ
	d = l0
	e = l1
	f = b
	g = oZ
	h = 386
	goto a
q:
	bj = bN
	L = bO
	dt = bP
	Q = bQ
	R = bR
	S = bS
r:
	switch bj {
	case 0:
		goto dA
	case 1:
		goto dB
	case 2:
		goto dC
	case 3:
		goto dD
	default:
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dK == 0 {
		goto an
	}
	nF = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nF {
		goto an
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nG
	if nG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
an:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nH
	dL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dL == nH {
		goto ao
	}
	nI = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nI {
		goto ao
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nJ
	if nJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ao:
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	xn = m.G25
	if nL == nK {
		aq = L
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(nL)+4))
	an = *(*int32)(unsafe.Add(a, uint32(xn)))
	if aS == an {
		goto ap
	}
	xo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(xo)+84))
	if nM&67108864 == 0 {
		goto dE
	}
	xp = Fn5822(m, aS, an)
	a = m.M
	gZ = xp
bJ:
	if gZ == 0 {
		aq = L
		goto B
	}
ap:
	nR = m.G1
	Fn5816(m, nR+59380, L, nR+2650)
	a = m.M
	Fn5946(m, l1, b+256, b+244, b+248)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < nS {
		ao = g0
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = nS + 1
	xx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = xx
dF:
	xy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	xz = m.G21
	if xy == xz {
		goto dG
	}
	ap = 0
	aT = ao
	dM = -2147483647
	dN = iy
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ap
	xA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = xA
	xB = Fn5815(m, aT, dN, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = xB
	if ap == 0 {
		goto ar
	}
	nX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nX {
		goto ar
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = nY
	if nY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	nZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nZ {
		goto bK
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = n0
	if n0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bK:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dO != 0 {
		goto dH
	}
	aq = 378
B:
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dP = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = dt
	if dP == 0 {
		goto as
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < n2 {
		goto as
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = n3
	if n3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
as:
	if R == 0 {
		goto at
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < n4 {
		goto at
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = n5
	if n5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	b1 = 0
	if Q == b1 {
		d = l0
		e = l1
		f = b
		g = b1
		h = aq
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < n6 {
		d = l0
		e = l1
		f = b
		g = b1
		h = aq
		goto a
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = n7
	if n7 != 0 {
		d = l0
		e = l1
		f = b
		g = b1
		h = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	d = l0
	e = l1
	f = b
	g = b1
	h = aq
	goto a
bL:
	va = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[8])))
	if kn == 0 {
		goto dI
	}
	vb = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[9])))
	vc = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, ko, fO, vc)
	a = m.M
	if bD == 0 {
		goto dJ
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kp {
		f0 = bD
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = kp + 1
	f0 = bD
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f0
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kG
	kH = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[8])))
	f1 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[10])))
	vz = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, vy, f1, vz)
	a = m.M
	if bH == kG {
		goto dK
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kI {
		f3 = bH
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = kI + 1
	f3 = bH
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f3
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kL
	kM = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[8])))
	f4 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[11])))
	vE = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, vD, f4, vE)
	a = m.M
	if bI == kL {
		goto dL
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kN {
		f6 = bI
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kN + 1
	f6 = bI
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	vI = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[12])))
	kQ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < kQ {
		c1 = f7
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = kQ + 1
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[12])))
	c1 = vK
au:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c1
	vL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	vM = m.G5
	vN = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[5])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if vL != vM {
		goto dw
	}
	if 1073741823 < c2 {
		kR = bJ
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c2 + 1
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[5])))
	kR = vP
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kR
	kS = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[6])))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[7])))
	vR = m.Env.PyObject_GetOptionalAttr(m, vQ, kT, b+232)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bK != 0 {
		goto dN
	}
	vS = m.Env.PyErr_Occurred(m)
	a = m.M
	if vS != 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kT
	vT = m.G1
	vU = m.G16
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	vW = m.Env.PyErr_Format(m, vV, vT+64208, b+16)
	a = m.M
dO:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kU
	d = l0
	e = l1
	f = b
	g = kU
	h = 363
	goto a
bP:
	eo = 3
	ep = kk
	eq = fp
	er = kl
	es = km
	et = fr
	eu = fq
	goto y
C:
	eo = 2
	ep = cY
	eq = fp
	er = cZ
	es = c0
	et = fr
	eu = fq
	goto y
av:
	eo = 1
	ep = jU
	eq = fp
	er = fK
	es = cU
	et = fr
	eu = fq
	goto y
dP:
	bN = 3
	bO = 375
	bP = cF
	bQ = cG
	bR = cH
	bS = iQ
	goto q
bQ:
	bN = 2
	bO = ki
	bP = cF
	bQ = cG
	bR = cH
	bS = kj
	goto q
dQ:
	bN = 1
	bO = iV
	bP = cF
	bQ = cG
	bR = cH
	bS = by
	goto q
dg:
	if l2 != 0 {
		br = l0
		a9 = b
		goto p
	}
	ij = 408
	goto ac
df:
	j6 = 0
	if l2 != 0 {
		goto dR
	}
	d = l0
	e = l1
	f = b
	g = j6
	h = 407
	goto a
de:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fs
	if l2 == fs {
		cY = 398
		cZ = r
		c0 = fs
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jq = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < jq {
		bz = ft
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = jq + 1
	uM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bz = uM
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bz
	uN = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	uO = m.G21
	if uN == uO {
		goto dT
	}
	cQ = b + 236
	ah = 0
	cR = -2147483648
aw:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	uP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	fy = Fn5815(m, uP, cQ, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fy
	if ah == jv {
		goto ax
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jw {
		goto ax
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jx
	if jx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bA
	fz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	jy = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jy {
		goto bR
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = jz
	if jz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	if fy != 0 {
		goto dU
	}
	kk = 399
	kl = bA
	km = 0
	goto bP
dd:
	jp = 0
	if l2 != 0 {
		aD = l0
		af = b
		aE = jp
		goto o
	}
	d = l0
	e = l1
	f = b
	g = jp
	h = 383
	goto a
dc:
	jd = 0
	if l2 != 0 {
		goto dV
	}
	d = l0
	e = l1
	f = b
	g = jd
	h = 382
	goto a
db:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ff
	if l2 == ff {
		ki = 374
		kj = ff
		goto bQ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iE = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < iE {
		W = fg
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = iE + 1
	uw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = uw
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = W
	ux = *(*int32)(unsafe.Add(a, uint32(W)+4))
	uy = m.G21
	if ux == uy {
		goto dX
	}
	iJ = 0
	iK = W
	iL = b + 236
	iM = -2147483648
dY:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iJ
	uz = Fn5815(m, iK, iL, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = uz
	cK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cK == iN {
		goto ay
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iO {
		goto ay
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iP
	if iP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ay:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iQ
	fh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	iR = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < iR {
		goto bS
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = iS
	if iS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bS:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if iU == iT {
		goto dP
	}
	by = 0
	iV = 375
	uA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	uB = Fn5903(m, uA, by, iU)
	a = m.M
	if uB < by {
		ki = iV
		kj = by
		goto bQ
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	iW = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < iW {
		goto bT
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = iX
	if iX != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bT:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < iY {
		X = fk
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = iY + 1
	uC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = uC
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = X
	uD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	uE = m.G21
	if uD == uE {
		goto d0
	}
	i3 = fj
	i4 = X
	i5 = b + 236
	i6 = -2147483646
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = i3
	uF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = uG
	uH = Fn5815(m, i4, i5, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = uH
	cN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cN == 0 {
		goto az
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i7 {
		goto az
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = i8
	if i8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	i9 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < i9 {
		goto bU
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = ja
	if ja != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cO != 0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	bN = 4
	bO = 376
	bP = cF
	bQ = cG
	bR = cH
	bS = by
	goto q
da:
	uk = m.G5
	if l2 == uk {
		goto d3
	}
	iz = 330
	fd = 0
	if l2 == fd {
		d = l0
		e = l1
		f = b
		g = fd
		h = iz
		goto a
	}
	ul = m.G1
	um = m.G10
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	m.Env.PyErr_SetString(m, un, ul+32934)
	a = m.M
	d = l0
	e = l1
	f = b
	g = fd
	h = iz
	goto a
d3:
	fe = 0
	ba = m.Env.PyList_New(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ba
	if ba == 0 {
		k = l0
		l = l1
		n = fe
		i = b
		o = 348
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba
	uo = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[13])))
	up = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(up)+72))
	if iB == 0 {
		goto d4
	}
	uq = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, ba, iA)
	a = m.M
	cE = uq
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cE
	if cE != 0 {
		goto d6
	}
	k = l0
	l = l1
	n = fe
	i = b
	o = 349
	goto b
d4:
	ur = m.Env.PyObject_GetAttr(m, ba, iA)
	a = m.M
	cE = ur
	goto d5
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	us = m.G12
	if bx == us {
		goto bV
	}
	ut = m.G11
	if bx == ut {
		goto bV
	}
	uu = m.G5
	if bx != uu {
		goto d7
	}
bV:
	uv = m.G12
	kn = base.B2i32(bx == uv)
	goto bL
d7:
	iC = 0
	iD = m.Env.PyObject_IsTrue(m, bx)
	a = m.M
	if iC <= iD {
		kn = iD
		goto bL
	}
	d = l0
	e = l1
	f = b
	g = iC
	h = 351
	goto a
dX:
	cI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iF {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = iF + 1
d8:
	iG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iG {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iG + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cJ
	iH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iH {
		goto bW
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iI
	if iI != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bW:
	iJ = cI
	iK = cJ
	iL = b + 232
	iM = 1
	goto dY
d0:
	cL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iZ {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = iZ + 1
ea:
	i0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < i0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = i0 + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cM
	i1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < i1 {
		goto bX
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = i2
	if i2 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bX:
	i3 = cL
	i4 = cM
	i5 = b + 232
	i6 = 3
	goto d1
d2:
	jb = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jb {
		goto bY
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jc
	if jc != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	goto dQ
dV:
	uI = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[14])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	uJ = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(uJ)+72))
	if jf == 0 {
		goto ec
	}
	uK = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, fm, je)
	a = m.M
	aH = uK
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aH
	jg = 383
	if aH == 0 {
		d = l0
		e = l1
		f = b
		g = jd
		h = jg
		goto a
	}
	jh = Fn5942(m, l0, aH, b+260)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ji {
		goto bZ
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jj
	if jj != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bZ:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jk
	if jh == 1 {
		goto ee
	}
	if jh != 0 {
		B = l0
		C = l1
		D = 0
		w = b
		E = jk
		F = jg
		goto c
	}
	fn = 0
	fo = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jl = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < jl {
		aD = l0
		af = b
		aE = fn
		goto o
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = jm
	if jm != 0 {
		aD = l0
		af = b
		aE = fn
		goto o
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	aD = l0
	af = b
	aE = fn
	goto o
ec:
	uL = m.Env.PyObject_GetAttr(m, fm, je)
	a = m.M
	aH = uL
	goto ed
ee:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cP == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jn = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jn {
		goto aA
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jo
	if jo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	fc = b
	goto T
dT:
	bb = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bb
	fu = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jr {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = jr + 1
ef:
	js = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < js {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = js + 1
eg:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fu
	fw = 1
	fx = b + 232
	jt = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jt {
		cQ = fx
		ah = bb
		cR = fw
		goto aw
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = ju
	if ju != 0 {
		cQ = fx
		ah = bb
		cR = fw
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	cQ = fx
	ah = bb
	cR = fw
	goto aw
dU:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fy
	jA = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < jA {
		goto b0
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = jB
	if jB != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
b0:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jC
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jC
	fB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jD = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < jD {
		Y = fB
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = jD + 1
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = uQ
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Y
	uR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	uS = m.G21
	if uR == uS {
		goto ei
	}
	jI = b + 236
	jJ = Y
	jK = -2147483647
ej:
	uT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = uU
	bc = Fn5815(m, jJ, jI, jK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bc
	cT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cT == 0 {
		goto aB
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jL {
		goto aB
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jM
	if jM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aB:
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jN
	fD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	jO = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < jO {
		goto b1
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = jP
	if jP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
b1:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jQ
	jR = 400
	if bc == jQ {
		cY = jR
		cZ = bA
		c0 = jN
		goto C
	}
	fE = 0
	uV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	uW = Fn5903(m, uV, fE, bc)
	a = m.M
	if uW < fE {
		cY = jR
		cZ = bA
		c0 = fE
		goto C
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jS {
		goto b2
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jT
	if jT != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b2:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cU
	jU = 401
	uX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	uY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	uZ = Fn5903(m, uX, 2, uY)
	a = m.M
	if uZ < cU {
		cY = jU
		cZ = bA
		c0 = cU
		goto C
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < jV {
		bB = fF
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = jV + 1
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = u0
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bB
	u1 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	u2 = m.G21
	if u1 == u2 {
		goto el
	}
	cV = b + 236
	ai = 0
	cW = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ai
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u3
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = u4
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bC = Fn5815(m, u5, cV, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	if ai == 0 {
		goto aD
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < j0 {
		goto aD
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j1
	if j1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aD:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(b)+256))
	j2 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < j2 {
		goto b3
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = j3
	if j3 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	if bC != 0 {
		goto em
	}
	kk = 402
	kl = fK
	km = 0
	goto bP
ei:
	fC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fC
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < jE {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = jE + 1
en:
	jF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jF {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = jF + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cS
	jG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jG {
		goto b4
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jH
	if jH != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b4:
	jI = b + 232
	jJ = cS
	jK = 2
	goto ej
el:
	bd = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bd
	fG = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jW {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = jW + 1
ep:
	jX = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < jX {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = jX + 1
eq:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fG
	fI = 3
	fJ = b + 232
	jY = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < jY {
		cV = fJ
		ai = bd
		cW = fI
		goto aC
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = jZ
	if jZ != 0 {
		cV = fJ
		ai = bd
		cW = fI
		goto aC
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	cV = fJ
	ai = bd
	cW = fI
	goto aC
em:
	j4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < j4 {
		goto av
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = j5
	if j5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto av
dR:
	u6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[14])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	u7 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(u7)+72))
	if j8 == 0 {
		goto er
	}
	u8 = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, fM, j7)
	a = m.M
	aI = u8
es:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aI
	j9 = 408
	if aI == 0 {
		d = l0
		e = l1
		f = b
		g = j6
		h = j9
		goto a
	}
	ka = Fn5942(m, l0, aI, b+260)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kb {
		goto b5
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kc
	if kc != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
b5:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kd
	if ka == 1 {
		goto et
	}
	if ka != 0 {
		B = l0
		C = l1
		D = 0
		w = b
		E = kd
		F = j9
		goto c
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ke = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < ke {
		br = l0
		a9 = b
		goto p
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = kf
	if kf != 0 {
		br = l0
		a9 = b
		goto p
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	br = l0
	a9 = b
	goto p
er:
	u9 = m.Env.PyObject_GetAttr(m, fM, j7)
	a = m.M
	aI = u9
	goto es
et:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cX == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kg = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kg {
		goto aE
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kh
	if kh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	fc = b
	goto T
dI:
	vg = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[15])))
	vh = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, ko, fQ, vh)
	a = m.M
	if bE == 0 {
		goto eu
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ks {
		fS = bE
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ks + 1
	fS = bE
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fS
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kv
	kw = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[8])))
	fT = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[16])))
	vm = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, vl, fT, vm)
	a = m.M
	if bF == kv {
		goto ev
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kx {
		fV = bF
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = kx + 1
	fV = bF
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fV
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kA
	kB = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[8])))
	fW = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[17])))
	vr = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, vq, fW, vr)
	a = m.M
	if bG == kA {
		goto ew
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kC {
		fY = bG
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = kC + 1
	fY = bG
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	vv = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[18])))
	kF = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < kF {
		c1 = fZ
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kF + 1
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[18])))
	c1 = vx
	goto au
dJ:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq == 0 {
		goto b9
	}
	vd = m.G15
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	vf = m.Env.PyErr_GivenExceptionMatches(m, kq, ve)
	a = m.M
	if vf != 0 {
		goto ex
	}
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kr
	k = l0
	l = l1
	n = kr
	i = b
	o = 352
	goto b
b9:
	fP = Fn5825(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fP
	if fP != 0 {
		f0 = fP
		goto bM
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 352
	goto b
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b9
eu:
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt == 0 {
		goto ca
	}
	vi = m.G15
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	vk = m.Env.PyErr_GivenExceptionMatches(m, kt, vj)
	a = m.M
	if vk != 0 {
		goto ey
	}
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ku
	k = l0
	l = l1
	n = ku
	i = b
	o = 357
	goto b
ca:
	fR = Fn5825(m, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fR
	if fR != 0 {
		fS = fR
		goto b6
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 357
	goto b
ey:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ca
ev:
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto cb
	}
	vn = m.G15
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	vp = m.Env.PyErr_GivenExceptionMatches(m, ky, vo)
	a = m.M
	if vp != 0 {
		goto ez
	}
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kz
	k = l0
	l = l1
	n = kz
	i = b
	o = 358
	goto b
cb:
	fU = Fn5825(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fU
	if fU != 0 {
		fV = fU
		goto b7
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 358
	goto b
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cb
ew:
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD == 0 {
		goto cc
	}
	vs = m.G15
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, kD, vt)
	a = m.M
	if vu != 0 {
		goto eA
	}
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kE
	k = l0
	l = l1
	n = kE
	i = b
	o = 359
	goto b
cc:
	fX = Fn5825(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fX
	if fX != 0 {
		fY = fX
		goto b8
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 359
	goto b
eA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cc
dK:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ == 0 {
		goto cd
	}
	vA = m.G15
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	vC = m.Env.PyErr_GivenExceptionMatches(m, kJ, vB)
	a = m.M
	if vC != 0 {
		goto eB
	}
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kK
	k = l0
	l = l1
	n = kK
	i = b
	o = 353
	goto b
cd:
	f2 = Fn5825(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f2
	if f2 != 0 {
		f3 = f2
		goto bN
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 353
	goto b
eB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
dL:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto ce
	}
	vF = m.G15
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = m.Env.PyErr_GivenExceptionMatches(m, kO, vG)
	a = m.M
	if vH != 0 {
		goto eC
	}
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kP
	k = l0
	l = l1
	n = kP
	i = b
	o = 354
	goto b
ce:
	f5 = Fn5825(m, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f5
	if f5 != 0 {
		f6 = f5
		goto bO
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 354
	goto b
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ce
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	vX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = vX
	kV = b + 236
	kW = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[19])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[20])))
	if f8 != vY {
		goto eD
	}
	kX = 24
eE:
	kY = *(*int32)(unsafe.Add(a, uint32(c3+kX)))
	if kY == 0 {
		goto cf
	}
	v1 = m.T0[kY].(func(*base.Module, int32, int32, int32, int32) int32)(m, c3, kV, -2147483646, 0)
	a = m.M
	G = v1
eF:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c4
	kZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kZ {
		goto cg
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = k0
	if k0 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	c5 = 363
	if G != 0 {
		goto eG
	}
	B = l0
	C = l1
	D = c4
	w = b
	E = 0
	F = c5
	goto c
cf:
	v2 = m.Env.PyObject_VectorcallDict(m, c3, kV, int32(-2147483646), int32(0))
	a = m.M
	G = v2
	goto eF
eD:
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+85)))
	if vZ&8 == 0 {
		goto cf
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(f8)+28))
	kX = v0
	goto eE
eG:
	k1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	v3 = m.G30
	if k1 == v3 {
		goto eH
	}
	v4 = m.G31
	if k1 != v4 {
		goto eI
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = G
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k3 {
		c8 = k2
		bL = k2
		goto aF
	}
	k4 = k3 + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = k4
	k5 = 0
	ga = k4
	c6 = k5
	c7 = k5
eJ:
	if 1073741823 < ga {
		c8 = c6
		bL = c7
		goto aF
	}
	k7 = ga + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k7
	if k7 != 0 {
		c8 = c6
		bL = c7
		goto aF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c8 = c6
	bL = c7
aF:
	k8 = b + 236
	be = c5
	x = c8
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bL != 0 {
		goto eK
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	v8 = m.G30
	k9 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if v7 != v8 {
		goto eL
	}
	if k9 <= x {
		goto D
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(v9+x<<2)))
	la = *(*int32)(unsafe.Add(a, uint32(gb)))
	if la < 1073741824 {
		gd = gb
		lc = la
		goto ch
	}
	ge = gb
ci:
	lw = ge
	ak = x + 1
eM:
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lw
	if df == 0 {
		goto aG
	}
	lx = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lx {
		goto aG
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ly
	if ly != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aG:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lz = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < lz {
		lA = gl
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = lz + 1
	wi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lA = wi
eN:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lA
	if dg == 0 {
		goto aH
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < lB {
		goto aH
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lC
	if lC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aH:
	al = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lD = *(*int32)(unsafe.Add(a, uint32(al)+4))
	wj = m.G34
	wk = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[18])))
	if lD != wj {
		goto eO
	}
	gm = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if gm&1 == 0 {
		goto eP
	}
	lE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lE {
		gn = bh
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = lE + 1
	gn = bh
cj:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lJ = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < lJ {
		goto ck
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = lK
	if lK != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gn
	wu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gq = wu
eQ:
	aJ = *(*int32)(unsafe.Add(a, uint32(gq)))
	if aJ == 0 {
		goto eR
	}
	wv = m.G5
	if aJ != wv {
		goto eS
	}
eR:
	lL = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	if lL != 0 {
		gq = lL
		goto eQ
	}
	gr = 0
	aK = gr
	P = gr
	aa = gr
eT:
	wx = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[21])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	wy = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(wy)+72))
	if lP == 0 {
		goto eU
	}
	wz = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, gt, lO)
	a = m.M
	gu = wz
eV:
	if gu == 0 {
		goto eW
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gu
	if dh == 0 {
		goto aI
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lQ {
		goto aI
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lR
	if lR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lS = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < lS {
		ab = gv
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = lS + 1
	wB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ab = wB
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ab
	wC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	wD = m.G21
	if wC == wD {
		goto eY
	}
	lX = ab
	lY = -2147483648
	lZ = k8
	l3 = 0
eZ:
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l3
	dk = Fn5815(m, lX, lZ, lY)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dl == l4 {
		goto aJ
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < l5 {
		goto aJ
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = l6
	if l6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	l7 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < l7 {
		goto cl
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = l8
	if l8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
cl:
	if dk == 0 {
		goto cm
	}
	wE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	wF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = Fn5943(m, wE, wF)
	a = m.M
	if gx != 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	do = 366
	dp = dk
e1:
	mj = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < mj {
		ac = do
		goto E
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mk
	if mk != 0 {
		ac = do
		goto E
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	ac = do
E:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dq == 0 {
		goto aK
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mv {
		goto aK
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mw
	if mw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aK:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mx
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	wK = m.G25
	if gC == mx {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	am = *(*int32)(unsafe.Add(a, uint32(wK)))
	if aL != am {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	dr = gC
e3:
	mF = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mF {
		goto aL
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = mG
	if mG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aL:
	mH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ds = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = aK
	if ds == 0 {
		goto aM
	}
	mI = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mI {
		goto aM
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mJ
	if mJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aM:
	if P == 0 {
		goto aN
	}
	mK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mK {
		goto aN
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mL
	if mL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aN:
	if aa == 0 {
		be = ac
		x = ak
		goto e
	}
	mM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mM {
		be = ac
		x = ak
		goto e
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mN
	if mN != 0 {
		be = ac
		x = ak
		goto e
	}
	mO = ac
e4:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	be = mO
	x = ak
	goto e
eI:
	f9 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f9
	if f9 == 0 {
		B = l0
		C = l1
		D = c4
		w = b
		E = G
		F = c5
		goto c
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(v5)+112))
	if k6 == 0 {
		B = l0
		C = l1
		D = c4
		w = b
		E = G
		F = c5
		goto c
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(G)))
	ga = v6
	c6 = -1
	c7 = k6
	goto eJ
e5:
	Fn5812(m, l1, P, aK, aa)
	a = m.M
	ij = ac
	goto ac
D:
	lf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lf {
		goto cn
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lg
	if lg != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cn:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lh = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < lh {
		goto co
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = li
	if li != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
co:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < lj {
		Z = gh
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = lj + 1
	wd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = wd
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Z
	we = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	wf = m.G21
	if we == wf {
		goto e7
	}
	c9 = Z
	da = gg
	db = -2147483647
	dc = k8
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = da
	wg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = wg
	wh = Fn5815(m, c9, dc, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = wh
	dd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dd == 0 {
		goto aP
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lo {
		goto aP
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lp
	if lp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aP:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lq
	gk = *(*int32)(unsafe.Add(a, uint32(b)+252))
	lr = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < lr {
		goto cp
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = ls
	if ls != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if de != 0 {
		goto e8
	}
	bs = l0
	cz = l1
	aF = lq
	s = b
	cA = 369
	goto m
eK:
	ld = m.T0[bL].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	if ld != 0 {
		lw = ld
		ak = x
		goto eM
	}
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le == 0 {
		goto D
	}
	wa = m.G25
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = Fn5842(m, le, wb)
	a = m.M
	if wc == 0 {
		goto bD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ch:
	*(*int32)(unsafe.Add(a, uint32(gd))) = lc + 1
	ge = gd
	goto ci
eL:
	if k9 <= x {
		goto D
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aj+x<<2+16)))
	lb = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < lb {
		ge = gc
		goto ci
	}
	gd = gc
	lc = lb
	goto ch
e7:
	bf = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lk {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = lk + 1
e9:
	ll = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ll {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ll + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bg
	gi = 2
	gj = b + 232
	lm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lm {
		c9 = bg
		da = bf
		db = gi
		dc = gj
		goto aO
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ln
	if ln != 0 {
		c9 = bg
		da = bf
		db = gi
		dc = gj
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c9 = bg
	da = bf
	db = gi
	dc = gj
	goto aO
e8:
	lt = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lt {
		goto cq
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lu
	if lu != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cq:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lv
	bN = lv
	bO = be
	bP = r
	bQ = r
	bR = r
	bS = r
	goto q
s:
	if bi == 0 {
		goto bD
	}
	gn = bi
	goto cj
fb:
	lH = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if lF != 0 {
		goto fc
	}
	lI = lH
fd:
	wt = m.Env.PyLong_FromLong(m, lI+1)
	a = m.M
	bi = wt
	goto s
eO:
	wq = m.G33
	if lD != wq {
		goto fe
	}
	A1 = *(*float64)(unsafe.Add(a, uint32(al)+8))
	wr = m.Env.PyFloat_FromDouble(m, base.F64_add(A1, float64(1)))
	a = m.M
	bi = wr
	goto s
eP:
	lF = gm & 2
	lG = int32(uint32(gm) >> 3)
	if lG == 1 {
		goto fb
	}
	if lG != 2 {
		goto ff
	}
	AX = int64(*(*uint32)(unsafe.Add(a, uint32(al)+16)))
	AY = int64(*(*uint32)(unsafe.Add(a, uint32(al)+12)))
	ue = AX<<30 | AY
	if lF != 0 {
		goto fg
	}
	uf = ue
fh:
	wl = m.Env.PyLong_FromLongLong(m, uf+1)
	a = m.M
	bi = wl
	goto s
ff:
	wm = m.G34
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+48))
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	wp = m.T0[wo].(func(*base.Module, int32, int32) int32)(m, al, bh)
	a = m.M
	bi = wp
	goto s
fg:
	uf = 0 - ue
	goto fh
fe:
	ws = m.Env.PyNumber_Add(m, al, bh)
	a = m.M
	bi = ws
	goto s
fc:
	lI = 0 - lH
	goto fd
eS:
	lM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lM {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lM + 1
fi:
	gs = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < lN {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = lN + 1
fj:
	ww = m.Env.PyException_GetTraceback(m, aJ)
	a = m.M
	aK = aJ
	P = gs
	aa = ww
	goto eT
eU:
	wA = m.Env.PyObject_GetAttr(m, gt, lO)
	a = m.M
	gu = wA
	goto eV
F:
	goto e5
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ac = mu
	goto E
cm:
	mu = 366
	goto cr
cs:
	ml = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ml {
		goto ct
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mm
	if mm != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ct:
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mn
	if P == mn {
		goto aQ
	}
	mo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mo {
		goto aQ
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mp
	if mp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	if aK == 0 {
		goto aR
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mq {
		goto aR
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mr
	if mr != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aR:
	if aa == 0 {
		x = ak
		goto e
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ms {
		x = ak
		goto e
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mt
	if mt != 0 {
		x = ak
		goto e
	}
	mO = be
	goto e4
cu:
	mg = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < mg {
		goto cv
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = mh
	if mh != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cv:
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mi
	if gB == mi {
		ac = gA
		goto E
	}
	do = gA
	dp = gB
	goto e1
eW:
	me = 365
	mf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if mf == 0 {
		mu = me
		goto cr
	}
	dn = mf
	gA = me
	gB = 0
	goto cu
eY:
	di = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lT {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = lT + 1
fk:
	lU = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lU {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = lU + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dj
	lV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lV {
		goto cw
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lW
	if lW != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cw:
	lX = dj
	lY = 1
	lZ = b + 232
	l3 = di
	goto eZ
e0:
	K = m.Env.PyList_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = K
	if K == 0 {
		dn = gx
		gA = 366
		gB = dk
		goto cu
	}
	gy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(gy))) = dk
	gz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l9 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < l9 {
		ma = gz
		mb = gy
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = l9 + 1
	wG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	wH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ma = wH
	mb = wG
fm:
	*(*int32)(unsafe.Add(a, uint32(mb)+8)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mc = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if mc <= dm {
		goto cx
	}
	if dm <= mc>>1 {
		goto cx
	}
	md = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < md {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = md + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = dm + 1
	wI = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	*(*int32)(unsafe.Add(a, uint32(wI+dm<<2))) = K
	goto cs
cx:
	wJ = m.Env.PyList_Append(m, bM, K)
	a = m.M
	if wJ == -1 {
		goto cm
	}
	goto cs
e2:
	wL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	my = *(*int32)(unsafe.Add(a, uint32(wL)+84))
	if my&67108864 == 0 {
		goto fo
	}
	wM = Fn5822(m, aL, am)
	a = m.M
	gG = wM
cy:
	if gG == 0 {
		goto F
	}
cz:
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mE = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = mE
	if mD == mE {
		goto aL
	}
	dr = mD
	goto e3
fo:
	wN = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+84))
	if -1 < wO {
		goto G
	}
	if -1 < my {
		goto G
	}
	wP = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if wP&1073741824 == 0 {
		goto G
	}
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if wQ&64 == 0 {
		goto G
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aL)+172))
	if gD == 0 {
		goto fp
	}
	mz = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	if mz < 1 {
		goto F
	}
	gE = gD + 16
	mA = mz
fq:
	wR = *(*int32)(unsafe.Add(a, uint32(gE)))
	if wR == am {
		goto cz
	}
	mB = mA + -1
	if mB == 0 {
		goto F
	}
	gE = gE + 4
	mA = mB
	goto fq
G:
	wT = m.Env.PyErr_GivenExceptionMatches(m, aL, am)
	a = m.M
	gG = wT
	goto cy
fp:
	gF = aL
fr:
	if gF == 0 {
		goto fs
	}
	mC = *(*int32)(unsafe.Add(a, uint32(gF)+128))
	if mC != am {
		gF = mC
		goto fr
	}
	goto cz
fs:
	wS = m.G18
	gG = base.B2i32(am == wS)
	goto cy
H:
	bj = 4
	goto r
I:
	bj = 0
	goto r
ft:
	if gI != 0 {
		goto fu
	}
	xC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aD = l0
	af = b
	aE = xC
	goto o
dD:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = nz
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dJ == nz {
		goto aS
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nA {
		goto aS
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nB
	if nB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aS:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nC
	if S == nC {
		goto H
	}
	nD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nD {
		goto H
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = nE
	if nE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto H
t:
	bj = 3
	L = bX
	S = bY
	goto r
dC:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dI == 0 {
		bX = L
		bY = S
		goto t
	}
	nx = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nx {
		bX = L
		bY = S
		goto t
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = ny
	if ny != 0 {
		bX = L
		bY = S
		goto t
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	bX = L
	bY = S
	goto t
dB:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	wX = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	if wX == 0 {
		goto fv
	}
	wY = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	du = *(*int32)(unsafe.Add(a, uint32(wY)))
	mW = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mW {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mW + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = du
	N = du
fx:
	mX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	wZ = m.G31
	if mX == wZ {
		goto fy
	}
	w0 = m.G30
	if mX != w0 {
		goto fz
	}
	mY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if mY != 3 {
		bT = mY
		goto cA
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < m0 {
		gP = mZ
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = m0 + 1
	w1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gP = w1
fA:
	dw = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < m1 {
		m2 = gP
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = m1 + 1
	w2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m2 = w2
fB:
	dx = *(*int32)(unsafe.Add(a, uint32(m2)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < m3 {
		aN = dv
		aO = dw
		aP = dx
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = m3 + 1
	aN = dv
	aO = dw
	aP = dx
j:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aN
	if dD == 0 {
		goto aT
	}
	ne = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ne {
		goto aT
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nf
	if nf != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aT:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	if dE == 0 {
		goto aU
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ng {
		goto aU
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nh
	if nh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aU:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	if dF == 0 {
		goto aV
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ni {
		goto aV
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nj
	if nj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aV:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	nk = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < nk {
		nl = gR
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = nk + 1
	xg = *(*int32)(unsafe.Add(a, uint32(b)+256))
	nl = xg
fC:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nl
	if dG == 0 {
		goto aW
	}
	nm = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nm {
		goto aW
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nn
	if nn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aW:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	no = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < no {
		goto cB
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = np
	if np != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	nq = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nq {
		nr = gT
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = nq + 1
	xh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	nr = xh
fD:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Q
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dH == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ns = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ns {
		goto aX
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nt
	if nt != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bv = b
	bw = nr
	goto l
dA:
	gH = 0
	mP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gI = *(*int32)(unsafe.Add(a, uint32(mP)+8))
	if gI == -1 {
		d = l0
		e = l1
		f = b
		g = gH
		h = 370
		goto a
	}
	if gI < 2 {
		goto ft
	}
	wU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gJ = wU
fE:
	aM = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if aM == 0 {
		goto fF
	}
	wV = m.G5
	if aM != wV {
		goto fG
	}
fF:
	mQ = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if mQ != 0 {
		gJ = mQ
		goto fE
	}
	gK = 0
	mT = gK
	mU = gK
	mV = gK
fH:
	bj = 1
	dt = mT
	Q = mU
	R = mV
	goto r
fG:
	mR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mR {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = mR + 1
fI:
	gL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < mS {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = mS + 1
fJ:
	wW = m.Env.PyException_GetTraceback(m, aM)
	a = m.M
	mT = aM
	mU = wW
	mV = gL
	goto fH
fv:
	gN = 0
	gO = Fn5906(m, gM, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gO
	if gO == gN {
		bX = 373
		bY = gN
		goto t
	}
	N = gO
	goto fx
f:
	bj = 2
	L = aQ
	S = aR
	goto r
aY:
	nu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nu {
		goto cC
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nv
	if nv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cC:
	nw = 0
	xi = Fn5945(m)
	a = m.M
	if xi != 0 {
		aQ = dB
		aR = nw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU
	xj = m.G1
	xk = m.G24
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.Env.PyErr_Format(m, xl, xj+48057, b+64)
	a = m.M
	aQ = dB
	aR = nw
	goto f
fz:
	dB = 373
	y = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if y != 0 {
		goto fK
	}
	aQ = dB
	aR = 0
	goto f
fL:
	dy = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m8 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < m8 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = m8 + 1
fM:
	dz = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < m9 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = m9 + 1
fN:
	dA = *(*int32)(unsafe.Add(a, uint32(N)+24))
	na = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < na {
		aN = dy
		aO = dz
		aP = dA
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = na + 1
	aN = dy
	aO = dz
	aP = dA
	goto j
cA:
	if bT < 4 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	w3 = m.G1
	w4 = m.G24
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = m.Env.PyErr_Format(m, w5, w3+94881, b+32)
	a = m.M
	aQ = 373
	aR = 0
	goto f
fy:
	m4 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if m4 == 3 {
		goto fL
	}
	bT = m4
	goto cA
fO:
	gQ = 0
	m5 = 373
	if bT < gQ {
		aQ = m5
		aR = gQ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	m6 = m.G1
	if bT == 1 {
		goto fP
	}
	m7 = 24961
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m6 + m7
	w7 = m.G24
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = m.Env.PyErr_Format(m, w8, m6+48057, b+48)
	a = m.M
	aQ = m5
	aR = gQ
	goto f
fP:
	m7 = 95378
	goto fQ
fK:
	xa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(xa)+112))
	bU = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bU
	xb = m.G1
	nb = 0
	if bU == nb {
		gU = xb + 24961
		gV = nb
		goto aY
	}
	bV = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bV
	xc = m.G1
	if bV == 0 {
		gU = xc + 95378
		gV = 1
		goto aY
	}
	bW = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bW
	xd = m.G1
	if bW == 0 {
		gU = xd + 24961
		gV = 2
		goto aY
	}
	xe = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	xf = Fn5944(m, xe, 3)
	a = m.M
	if xf < 0 {
		aQ = dB
		aR = y
		goto f
	}
	nc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nc {
		aN = bU
		aO = bV
		aP = bW
		goto j
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nd
	if nd != 0 {
		aN = bU
		aO = bV
		aP = bW
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aN = bU
	aO = bV
	aP = bW
	goto j
dH:
	n8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n8 {
		goto cD
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n9
	if n9 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cD:
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oa
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dQ == oa {
		goto aZ
	}
	ob = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ob {
		goto aZ
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oc
	if oc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aZ:
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = od
	dR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dR == od {
		goto a0
	}
	oe = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oe {
		goto a0
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = of
	if of != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
a0:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = og
	dS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dS == og {
		goto a1
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oh {
		goto a1
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = oi
	if oi != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
a1:
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dT = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = dt
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ok
	if dT == ok {
		goto a2
	}
	ol = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ol {
		goto a2
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = om
	if om != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
a2:
	if R == 0 {
		goto a3
	}
	on = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < on {
		goto a3
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = oo
	if oo != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a3:
	if Q == 0 {
		goto I
	}
	op = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < op {
		goto I
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oq
	if oq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto I
dE:
	xq = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+84))
	if -1 < xr {
		goto J
	}
	if -1 < nM {
		goto J
	}
	xs = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if xs&1073741824 == 0 {
		goto J
	}
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if xt&64 == 0 {
		goto J
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if gW == 0 {
		goto fR
	}
	nN = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	if nN < 1 {
		aq = L
		goto B
	}
	nO = nN
	gX = gW + 16
fS:
	xu = *(*int32)(unsafe.Add(a, uint32(gX)))
	if xu == an {
		goto ap
	}
	nP = nO + -1
	if nP == 0 {
		aq = L
		goto B
	}
	nO = nP
	gX = gX + 4
	goto fS
J:
	xw = m.Env.PyErr_GivenExceptionMatches(m, aS, an)
	a = m.M
	gZ = xw
	goto bJ
fR:
	gY = aS
fT:
	if gY == 0 {
		goto fU
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(gY)+128))
	if nQ != an {
		gY = nQ
		goto fT
	}
	goto ap
fU:
	xv = m.G18
	gZ = base.B2i32(an == xv)
	goto bJ
dG:
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	nT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nT {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = nT + 1
fV:
	nU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nU {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nU + 1
fW:
	g1 = 2
	g2 = b + 232
	nV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nV {
		ap = b0
		aT = bZ
		dM = g1
		dN = g2
		goto aq
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nW
	if nW != 0 {
		ap = b0
		aT = bZ
		dM = g1
		dN = g2
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	ap = b0
	aT = bZ
	dM = g1
	dN = g2
	goto aq
fu:
	xD = *(*int32)(unsafe.Add(a, uint32(mP)+12))
	p = *(*int32)(unsafe.Add(a, uint32(xD)))
	or = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < or {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = or + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p
	os = *(*int32)(unsafe.Add(a, uint32(p)+4))
	xE = m.G31
	if os == xE {
		goto fY
	}
	xF = m.G30
	if os != xF {
		goto fZ
	}
	ot = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ot != 3 {
		b2 = ot
		goto cE
	}
	ou = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ov {
		g3 = ou
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = ov + 1
	xG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g3 = xG
f0:
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < ow {
		ox = g3
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = ow + 1
	xH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ox = xH
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ox)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(g5)))
	if oy <= 1073741823 {
		oG = oy
		oH = dU
		g9 = g5
		goto cF
	}
	b3 = dU
	b4 = g5
cG:
	oI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oI {
		b7 = b3
		b8 = b4
		goto K
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = oJ
	if oJ == 0 {
		oR = b3
		oS = p
		oT = b4
		goto cH
	}
	b7 = b3
	b8 = b4
K:
	xV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b7
	Fn5798(m, xV)
	a = m.M
	xW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	xX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = xX
	Fn5798(m, xW)
	a = m.M
	xY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	Fn5798(m, xY)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(c)+64))
	oU = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < oU {
		oV = ha
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = oU + 1
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	oV = xZ
f2:
	Fn5840(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bv = b
	bw = oV
	goto l
cH:
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
	b7 = oR
	b8 = oT
	goto K
fZ:
	dW = 381
	z = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if z == 0 {
		d = l0
		e = l1
		f = b
		g = gH
		h = dW
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oK {
		goto cI
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = oL
	if oL != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cI:
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oM
	xP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(xP)+112))
	b5 = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b5
	xQ = m.G1
	if b5 != 0 {
		goto f3
	}
	ik = xQ + 24961
	il = oM
	goto ab
cF:
	*(*int32)(unsafe.Add(a, uint32(g9))) = oG + 1
	b3 = oH
	b4 = g9
	goto cG
f4:
	dV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	oD = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oD {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = oD + 1
f5:
	g7 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g7
	oE = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < oE {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = oE + 1
f6:
	g8 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	oF = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741824 <= oF {
		b3 = dV
		b4 = g8
		goto cG
	}
	oG = oF
	oH = dV
	g9 = g8
	goto cF
cE:
	if b2 < 4 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	xI = m.G1
	xJ = m.G24
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	xL = m.Env.PyErr_Format(m, xK, xI+94881, b+80)
	a = m.M
	d = l0
	e = l1
	f = b
	g = gH
	h = 381
	goto a
fY:
	oz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oz == 3 {
		goto f4
	}
	b2 = oz
	goto cE
f7:
	g6 = 0
	oA = 381
	if b2 < g6 {
		d = l0
		e = l1
		f = b
		g = g6
		h = oA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	oB = m.G1
	if b2 == 1 {
		goto f8
	}
	oC = 24961
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oB + oC
	xM = m.G24
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	xO = m.Env.PyErr_Format(m, xN, oB+48057, b+96)
	a = m.M
	d = l0
	e = l1
	f = b
	g = g6
	h = oA
	goto a
f8:
	oC = 95378
	goto f9
f3:
	oN = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = oN
	xR = m.G1
	if oN == 0 {
		ik = xR + 95378
		il = 1
		goto ab
	}
	b6 = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b6
	xS = m.G1
	if b6 == 0 {
		ik = xS + 24961
		il = 2
		goto ab
	}
	oO = 0
	xT = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	xU = Fn5944(m, xT, 3)
	a = m.M
	if xU < oO {
		B = l0
		C = l1
		D = z
		w = b
		E = oO
		F = dW
		goto c
	}
	oP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oP {
		b7 = b5
		b8 = b6
		goto K
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oQ
	if oQ != 0 {
		b7 = b5
		b8 = b6
		goto K
	}
	oR = b5
	oS = z
	oT = b6
	goto cH
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bk
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = x9
	ya = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ya
	o0 = b + 236
	o1 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[19])))
	hb = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	yb = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[20])))
	if hb != yb {
		goto ga
	}
	o2 = 24
gb:
	o3 = *(*int32)(unsafe.Add(a, uint32(dY+o2)))
	if o3 == 0 {
		goto cJ
	}
	ye = m.T0[o3].(func(*base.Module, int32, int32, int32, int32) int32)(m, dY, o0, -2147483646, 0)
	a = m.M
	O = ye
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = O
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dZ == 0 {
		goto a4
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < o4 {
		goto a4
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = o5
	if o5 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
a4:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d0
	o6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < o6 {
		goto cK
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = o7
	if o7 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cK:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = o8
	d1 = 386
	if O == o8 {
		d = l0
		e = l1
		f = b
		g = d0
		h = d1
		goto a
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	yg = m.G30
	if o9 == yg {
		goto gd
	}
	yh = m.G31
	if o9 != yh {
		goto ge
	}
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = O
	pa = 0
	pb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pb {
		d4 = pa
		b9 = pa
		goto a5
	}
	pc = pb + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = pc
	pd = 0
	hd = pc
	d2 = pd
	d3 = pd
gf:
	if 1073741823 < hd {
		d4 = d2
		b9 = d3
		goto a5
	}
	pf = hd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pf
	if pf != 0 {
		d4 = d2
		b9 = d3
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d4 = d2
	b9 = d3
a5:
	he = b + 236
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	ar = d1
	A = d4
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if b9 != 0 {
		goto gg
	}
	yk = *(*int32)(unsafe.Add(a, uint32(as)+4))
	yl = m.G30
	pg = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if yk != yl {
		goto gh
	}
	if pg <= A {
		goto L
	}
	ym = *(*int32)(unsafe.Add(a, uint32(as)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(ym+A<<2)))
	ph = *(*int32)(unsafe.Add(a, uint32(hf)))
	if ph < 1073741824 {
		hh = hf
		pj = ph
		goto cL
	}
	d5 = hf
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d5
	pC = d5
	au = A + 1
gi:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pC
	if eb == 0 {
		goto a6
	}
	pD = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < pD {
		goto a6
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = pE
	if pE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
a6:
	t = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pF {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = pF + 1
gj:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	if ec == 0 {
		goto a7
	}
	pG = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < pG {
		goto a7
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = pH
	if pH != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
a7:
	pI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	yv = m.G34
	yw = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[18])))
	if pI != yv {
		goto gk
	}
	ho = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ho&1 == 0 {
		goto gl
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pJ {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = pJ + 1
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bm
	pO = bm
gn:
	pP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pP {
		goto cN
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = pQ
	if pQ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = pO
	yG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	hp = yG
gp:
	aW = *(*int32)(unsafe.Add(a, uint32(hp)))
	if aW == 0 {
		goto gq
	}
	yH = m.G5
	if aW != yH {
		goto gr
	}
gq:
	pR = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	if pR != 0 {
		hp = pR
		goto gp
	}
	hq = 0
	aX = hq
	ad = hq
	T = hq
gs:
	yJ = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[21])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	yK = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(yK)+72))
	if pV == 0 {
		goto gt
	}
	yL = m.T0[pV].(func(*base.Module, int32, int32) int32)(m, hs, pU)
	a = m.M
	ed = yL
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ed
	pW = 0
	if ed != 0 {
		goto gv
	}
	aY = 388
	aZ = pW
a8:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ek == 0 {
		goto a9
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qG {
		goto a9
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = qH
	if qH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
a9:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qI
	if aZ == qI {
		ae = aY
		goto M
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qJ {
		ae = aY
		goto M
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qK
	if qK != 0 {
		ae = aY
		goto M
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ae = aY
M:
	el = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if el == 0 {
		goto ba
	}
	qL = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < qL {
		goto ba
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = qM
	if qM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
ba:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = qN
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	y6 = m.G25
	if hH == qN {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(y6)))
	if a0 != ax {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	em = hH
gx:
	qV = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < qV {
		goto bb
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = qW
	if qW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bb:
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	en = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = aX
	if en == 0 {
		goto bc
	}
	qY = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < qY {
		goto bc
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = qZ
	if qZ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bc:
	if T == 0 {
		goto bd
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < q0 {
		goto bd
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = q1
	if q1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bd:
	if ad == 0 {
		ar = ae
		A = au
		goto g
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < q2 {
		ar = ae
		A = au
		goto g
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = q3
	if q3 != 0 {
		ar = ae
		A = au
		goto g
	}
	q4 = ae
gy:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ar = q4
	A = au
	goto g
cJ:
	yf = m.Env.PyObject_VectorcallDict(m, dY, o0, int32(-2147483646), int32(0))
	a = m.M
	O = yf
	goto gc
ga:
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+85)))
	if yc&8 == 0 {
		goto cJ
	}
	yd = *(*int32)(unsafe.Add(a, uint32(hb)+28))
	o2 = yd
	goto gb
ge:
	hc = m.Env.PyObject_GetIter(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hc
	if hc == 0 {
		d = l0
		e = l1
		f = b
		g = d0
		h = d1
		goto a
	}
	yi = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(yi)+112))
	if pe == 0 {
		d = l0
		e = l1
		f = b
		g = d0
		h = d1
		goto a
	}
	yj = *(*int32)(unsafe.Add(a, uint32(O)))
	hd = yj
	d2 = -1
	d3 = pe
	goto gf
gz:
	Fn5812(m, l1, T, aX, ad)
	a = m.M
	ij = ae
	goto ac
L:
	pl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < pl {
		goto cO
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = pm
	if pm != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cO:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pn = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < pn {
		goto cP
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = po
	if po != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cP:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < pp {
		at = hl
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = pp + 1
	yq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = yq
gA:
	yr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ys = m.G21
	if yr == ys {
		goto gB
	}
	aU = at
	d6 = hk
	d7 = -2147483647
	d8 = he
be:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d6
	yt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = yt
	yu = Fn5815(m, aU, d8, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = yu
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if d9 == 0 {
		goto bf
	}
	pu = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pu {
		goto bf
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = pv
	if pv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bf:
	pw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < px {
		goto cQ
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = py
	if py != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cQ:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ea != 0 {
		goto gC
	}
	d = l0
	e = l1
	f = b
	g = pw
	h = 393
	goto a
gg:
	hi = m.T0[b9].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hi
	if hi != 0 {
		pC = hi
		au = A
		goto gi
	}
	pk = m.Env.PyErr_Occurred(m)
	a = m.M
	if pk == 0 {
		goto L
	}
	yn = m.G25
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = Fn5842(m, pk, yo)
	a = m.M
	if yp == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
cL:
	*(*int32)(unsafe.Add(a, uint32(hh))) = pj + 1
	d5 = hh
	goto cM
gh:
	if pg <= A {
		goto L
	}
	hg = *(*int32)(unsafe.Add(a, uint32(as+A<<2+16)))
	pi = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < pi {
		d5 = hg
		goto cM
	}
	hh = hg
	pj = pi
	goto cL
gB:
	bl = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	ca = *(*int32)(unsafe.Add(a, uint32(at)+8))
	pq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pq {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = pq + 1
gD:
	pr = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < pr {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = pr + 1
gE:
	hm = 2
	hn = b + 232
	ps = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ps {
		aU = ca
		d6 = bl
		d7 = hm
		d8 = hn
		goto be
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pt
	if pt != 0 {
		aU = ca
		d6 = bl
		d7 = hm
		d8 = hn
		goto be
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aU = ca
	d6 = bl
	d7 = hm
	d8 = hn
	goto be
gC:
	pz = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < pz {
		goto cR
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = pA
	if pA != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cR:
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = pB
	eo = pB
	ep = ar
	eq = r
	er = r
	es = r
	et = r
	eu = r
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aV
	if aV == 0 {
		goto bF
	}
	pO = aV
	goto gn
gF:
	pM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if pK != 0 {
		goto gG
	}
	pN = pM
gH:
	yF = m.Env.PyLong_FromLong(m, pN+1)
	a = m.M
	aV = yF
	goto u
gk:
	yC = m.G33
	if pI != yC {
		goto gI
	}
	A2 = *(*float64)(unsafe.Add(a, uint32(t)+8))
	yD = m.Env.PyFloat_FromDouble(m, base.F64_add(A2, float64(1)))
	a = m.M
	aV = yD
	goto u
gl:
	pK = ho & 2
	pL = int32(uint32(ho) >> 3)
	if pL == 1 {
		goto gF
	}
	if pL != 2 {
		goto gJ
	}
	AZ = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	A0 = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	ug = AZ<<30 | A0
	if pK != 0 {
		goto gK
	}
	uh = ug
gL:
	yx = m.Env.PyLong_FromLongLong(m, uh+1)
	a = m.M
	aV = yx
	goto u
gJ:
	yy = m.G34
	yz = *(*int32)(unsafe.Add(a, uint32(yy)+48))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.T0[yA].(func(*base.Module, int32, int32) int32)(m, t, bm)
	a = m.M
	aV = yB
	goto u
gK:
	uh = 0 - ug
	goto gL
gI:
	yE = m.Env.PyNumber_Add(m, t, bm)
	a = m.M
	aV = yE
	goto u
gG:
	pN = 0 - pM
	goto gH
gr:
	pS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pS {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = pS + 1
gM:
	hr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < pT {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = pT + 1
gN:
	yI = m.Env.PyException_GetTraceback(m, aW)
	a = m.M
	aX = aW
	ad = yI
	T = hr
	goto gs
gt:
	yM = m.Env.PyObject_GetAttr(m, hs, pU)
	a = m.M
	ed = yM
	goto gu
N:
	goto gz
gv:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ed
	if ee == 0 {
		goto bg
	}
	pX = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < pX {
		goto bg
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = pY
	if pY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bg:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = pZ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = pZ
	ht = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p0 = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < p0 {
		av = ht
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ht))) = p0 + 1
	yN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	av = yN
gO:
	yO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	yP = m.G21
	if yO == yP {
		goto gP
	}
	cb = av
	p5 = he
	p6 = -2147483648
gQ:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = p7
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = yQ
	yR = Fn5815(m, cb, p5, p6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = yR
	ef = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ef == p7 {
		goto bh
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < p8 {
		goto bh
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = p9
	if p9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	qa = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < qa {
		goto cS
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = qb
	if qb != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cS:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if qc != 0 {
		goto gR
	}
	aY = 389
	aZ = pW
	goto a8
gP:
	hu = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(av)+8))
	p1 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < p1 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = p1 + 1
gS:
	p2 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < p2 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = p2 + 1
gT:
	p3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < p3 {
		goto cT
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = p4
	if p4 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cT:
	cb = hv
	p5 = b + 232
	p6 = 1
	goto gQ
gR:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = qc
	if eg == 0 {
		goto bi
	}
	qd = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < qd {
		goto bi
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = qe
	if qe != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bi:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	qf = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < qf {
		cc = hw
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = qf + 1
	yS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cc = yS
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cc
	yT = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	yU = m.G21
	if yT == yU {
		goto gV
	}
	aw = 0
	eh = he
	ei = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aw
	yV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = yV
	yW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	hB = Fn5815(m, yW, eh, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hB
	if aw == 0 {
		goto bk
	}
	qk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < qk {
		goto bk
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ql
	if ql != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bk:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	qm = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < qm {
		goto cU
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = qn
	if qn != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
cU:
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qo
	if hB == qo {
		goto cV
	}
	yX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	yY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qp = Fn5943(m, yX, yY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qp
	if qp == 0 {
		goto cV
	}
	bn = 390
	H = m.Env.PyList_New(m, int32(4))
	a = m.M
	if H != 0 {
		goto gW
	}
	aY = bn
	aZ = 0
	goto a8
gV:
	hx = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	qg = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < qg {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = qg + 1
gX:
	qh = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < qh {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = qh + 1
gY:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hx
	hz = 2
	hA = b + 232
	qi = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < qi {
		aw = cd
		eh = hA
		ei = hz
		goto bj
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = qj
	if qj != 0 {
		aw = cd
		eh = hA
		ei = hz
		goto bj
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
	aw = cd
	eh = hA
	ei = hz
	goto bj
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	ae = 390
	goto M
gW:
	hD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hB
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = yZ
	hE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	qq = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qq {
		hF = hD
		qr = hE
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = qq + 1
	y0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	y1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hF = y0
	qr = y1
gZ:
	*(*int32)(unsafe.Add(a, uint32(hF)+8)) = qr
	hG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qs = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < qs {
		qt = hF
		qu = hG
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = qs + 1
	y2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qt = y2
	qu = y3
g0:
	*(*int32)(unsafe.Add(a, uint32(qt)+12)) = qu
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = qv
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qv
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qw = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if qw <= ej {
		goto cW
	}
	if ej <= qw>>1 {
		goto cW
	}
	qx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qx {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = qx + 1
g1:
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = ej + 1
	y4 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(y4+ej<<2))) = H
g2:
	qy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qy {
		goto cX
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qz
	if qz != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cX:
	if T == 0 {
		goto bl
	}
	qA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qA {
		goto bl
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qB
	if qB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bl:
	if aX == 0 {
		goto bm
	}
	qC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qC {
		goto bm
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qD
	if qD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bm:
	if ad == 0 {
		ar = bn
		A = au
		goto g
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qE {
		ar = bn
		A = au
		goto g
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qF
	if qF != 0 {
		ar = bn
		A = au
		goto g
	}
	q4 = bn
	goto gy
cW:
	y5 = m.Env.PyList_Append(m, ce, H)
	a = m.M
	if y5 == -1 {
		aY = bn
		aZ = H
		goto a8
	}
	goto g2
gw:
	y7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	qO = *(*int32)(unsafe.Add(a, uint32(y7)+84))
	if qO&67108864 == 0 {
		goto g3
	}
	y8 = Fn5822(m, a0, ax)
	a = m.M
	hL = y8
cY:
	if hL == 0 {
		goto N
	}
cZ:
	qT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = qU
	if qT == qU {
		goto bb
	}
	em = qT
	goto gx
g3:
	y9 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	za = *(*int32)(unsafe.Add(a, uint32(y9)+84))
	if -1 < za {
		goto O
	}
	if -1 < qO {
		goto O
	}
	zb = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if zb&1073741824 == 0 {
		goto O
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if zc&64 == 0 {
		goto O
	}
	hI = *(*int32)(unsafe.Add(a, uint32(a0)+172))
	if hI == 0 {
		goto g4
	}
	qP = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	if qP < 1 {
		goto N
	}
	hJ = hI + 16
	qQ = qP
g5:
	zd = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if zd == ax {
		goto cZ
	}
	qR = qQ + -1
	if qR == 0 {
		goto N
	}
	hJ = hJ + 4
	qQ = qR
	goto g5
O:
	zf = m.Env.PyErr_GivenExceptionMatches(m, a0, ax)
	a = m.M
	hL = zf
	goto cY
g4:
	hK = a0
g6:
	if hK == 0 {
		goto g7
	}
	qS = *(*int32)(unsafe.Add(a, uint32(hK)+128))
	if qS != ax {
		hK = qS
		goto g6
	}
	goto cZ
g7:
	ze = m.G18
	hL = base.B2i32(ax == ze)
	goto cY
P:
	cf = 0
	goto z
g8:
	if hN == 0 {
		br = l0
		a9 = b
		goto p
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(q5)+12))
	j = *(*int32)(unsafe.Add(a, uint32(z0)))
	sP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < sP {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = sP + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = j
	sQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z1 = m.G31
	if sQ == z1 {
		goto ha
	}
	z2 = m.G30
	if sQ != z2 {
		goto hb
	}
	sR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if sR != 4 {
		co = sR
		goto c0
	}
	sS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(sS)))
	sT = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < sT {
		ia = sS
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = sT + 1
	z3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ia = z3
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h9
	eY = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < sU {
		ib = ia
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = sU + 1
	z4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ib = z4
hd:
	eZ = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < sV {
		sW = ib
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = sV + 1
	z5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	sW = z5
he:
	ic = *(*int32)(unsafe.Add(a, uint32(sW)+12))
	sX = *(*int32)(unsafe.Add(a, uint32(ic)))
	if sX <= 1073741823 {
		s6 = sX
		ih = ic
		s7 = eY
		s8 = eZ
		goto c1
	}
	cp = ic
	cq = eY
	cr = eZ
c2:
	s9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s9 {
		cw = cp
		cx = cq
		cy = cr
		goto Q
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ta
	if ta == 0 {
		th = cp
		ti = cq
		tj = j
		tk = cr
		goto c3
	}
	cw = cp
	cx = cq
	cy = cr
Q:
	Ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Al = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Al
	Fn5798(m, Ak)
	a = m.M
	Am = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	Fn5798(m, Am)
	a = m.M
	An = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cy
	Fn5798(m, An)
	a = m.M
	Ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cw
	Fn5798(m, Ao)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(c)+64))
	tl = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < tl {
		tm = ii
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = tl + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(c)+64))
	tm = Ap
hf:
	Fn5840(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	bv = b
	bw = tm
	goto l
k:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eM == 0 {
		goto bn
	}
	rT = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < rT {
		goto bn
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = rU
	if rU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bn:
	cf = 3
	ay = bo
	cg = bp
	a1 = bq
	goto z
R:
	rQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < rQ {
		goto c4
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = rR
	if rR != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
c4:
	rS = 0
	zG = Fn5945(m)
	a = m.M
	if zG != 0 {
		bo = eD
		bp = a3
		bq = rS
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	zH = m.G1
	zI = m.G24
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = m.Env.PyErr_Format(m, zJ, zH+48057, b+176)
	a = m.M
	bo = eD
	bp = a3
	bq = rS
	goto k
h:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a6
	if eE == 0 {
		goto bo
	}
	ry = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ry {
		goto bo
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = rz
	if rz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bo:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	if eF == 0 {
		goto bp
	}
	rA = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < rA {
		goto bp
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = rB
	if rB != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bp:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	zE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = zE
	if eG == 0 {
		goto bq
	}
	rC = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < rC {
		goto bq
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = rD
	if rD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bq:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a5
	rE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = rE
	if eH == rE {
		goto br
	}
	rF = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < rF {
		goto br
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = rG
	if rG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
br:
	rH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rH {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = rH + 1
hg:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	if eI == 0 {
		goto bs
	}
	rI = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < rI {
		goto bs
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = rJ
	if rJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bs:
	rK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rK {
		goto c5
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rL
	if rL != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c5:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rM = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < rM {
		rN = h1
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = rM + 1
	zF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rN = zF
hh:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = V
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eJ == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	rO = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < rO {
		goto bt
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = rP
	if rP != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	bv = b
	bw = rN
	goto l
hi:
	eD = 397
	u = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if u != 0 {
		goto hj
	}
	bo = eD
	bp = 0
	bq = 0
	goto k
hk:
	eA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	rq = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < rq {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = rq + 1
hl:
	eB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	rr = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < rr {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = rr + 1
hm:
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h0
	rs = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < rs {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = rs + 1
hn:
	eC = *(*int32)(unsafe.Add(a, uint32(q)+28))
	rt = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < rt {
		a4 = eB
		a5 = eC
		a6 = eA
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = rt + 1
	a4 = eB
	a5 = eC
	a6 = eA
	goto h
dr:
	bo = ay
	bp = 0
	bq = a1
	goto k
dq:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zj = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	if zj == 0 {
		goto ho
	}
	zk = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(zk)))
	rc = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < rc {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = rc + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ew
	q = ew
hq:
	rd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	zl = m.G31
	if rd == zl {
		goto hr
	}
	zm = m.G30
	if rd != zm {
		goto hi
	}
	re = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if re != 4 {
		ch = re
		goto c6
	}
	rf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(rf)))
	rg = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < rg {
		hU = rf
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = rg + 1
	zn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hU = zn
hs:
	ey = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < rh {
		hV = hU
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = rh + 1
	zo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hV = zo
ht:
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < ri {
		rj = hV
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = ri + 1
	zp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	rj = zp
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hW
	ez = *(*int32)(unsafe.Add(a, uint32(rj)+12))
	rk = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < rk {
		a4 = ey
		a5 = ez
		a6 = ex
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = rk + 1
	a4 = ey
	a5 = ez
	a6 = ex
	goto h
dp:
	hM = 0
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hN = *(*int32)(unsafe.Add(a, uint32(q5)+8))
	if hN == -1 {
		d = l0
		e = l1
		f = b
		g = hM
		h = 394
		goto a
	}
	if hN < 2 {
		goto g8
	}
	zg = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	hO = zg
hv:
	a2 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if a2 == 0 {
		goto hw
	}
	zh = m.G5
	if a2 != zh {
		goto hx
	}
hw:
	q6 = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	if q6 != 0 {
		hO = q6
		goto hv
	}
	hP = 0
	q9 = hP
	ra = hP
	rb = hP
hy:
	cf = 1
	ev = q9
	U = ra
	V = rb
	goto z
hx:
	q7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < q7 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = q7 + 1
hz:
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < q8 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = q8 + 1
hA:
	zi = m.Env.PyException_GetTraceback(m, a2)
	a = m.M
	q9 = a2
	ra = hQ
	rb = zi
	goto hy
bu:
	cf = 2
	ay = hY
	a1 = hZ
	goto z
ho:
	hS = 0
	hT = Fn5906(m, hR, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hT
	if hT == hS {
		hY = 397
		hZ = hS
		goto bu
	}
	q = hT
	goto hq
c6:
	if ch < 5 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 4
	zq = m.G1
	zr = m.G24
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	zt = m.Env.PyErr_Format(m, zs, zq+94881, b+144)
	a = m.M
	rm = 0
	bo = 397
	bp = rm
	bq = rm
	goto k
hr:
	rl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if rl == 4 {
		goto hk
	}
	ch = rl
	goto c6
hB:
	hX = 0
	rn = 397
	if ch < hX {
		hY = rn
		hZ = hX
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	ro = m.G1
	if ch == 1 {
		goto hC
	}
	rp = 24961
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ro + rp
	zu = m.G24
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	zw = m.Env.PyErr_Format(m, zv, ro+48057, b+160)
	a = m.M
	hY = rn
	hZ = hX
	goto bu
hC:
	rp = 95378
	goto hD
hj:
	zx = m.G1
	ru = 0
	zy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(zy)+112))
	a3 = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if a3 == ru {
		eK = ru
		eL = zx + 24961
		goto R
	}
	zz = m.G1
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if cj == 0 {
		eK = 1
		eL = zz + 95378
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cj
	zA = m.G1
	rv = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if rv == 0 {
		eK = 2
		eL = zA + 24961
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = rv
	zB = m.G1
	ck = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ck == 0 {
		eK = 3
		eL = zB + 24961
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ck
	zC = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	zD = Fn5944(m, zC, 4)
	a = m.M
	if zD < 0 {
		bo = eD
		bp = a3
		bq = u
		goto k
	}
	rw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < rw {
		a4 = cj
		a5 = ck
		a6 = a3
		goto h
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = rx
	if rx != 0 {
		a4 = cj
		a5 = ck
		a6 = a3
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	a4 = cj
	a5 = ck
	a6 = a3
	goto h
dv:
	sw = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < sw {
		goto c7
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = sx
	if sx != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
c7:
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sy
	eU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if eU == sy {
		goto bv
	}
	sz = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < sz {
		goto bv
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = sA
	if sA != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bv:
	sB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sB
	eV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eV == sB {
		goto bw
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < sC {
		goto bw
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = sD
	if sD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bw:
	sE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = sE
	eW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if eW == sE {
		goto bx
	}
	sF = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < sF {
		goto bx
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = sG
	if sG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bx:
	sH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eX = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = ev
	sI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = sI
	if eX == sI {
		goto by
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < sJ {
		goto by
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = sK
	if sK != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
by:
	if U == 0 {
		goto bz
	}
	sL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < sL {
		goto bz
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = sM
	if sM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bz:
	if V == 0 {
		goto P
	}
	sN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < sN {
		goto P
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = sO
	if sO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto P
ds:
	zO = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+84))
	if -1 < zP {
		goto S
	}
	if -1 < sa {
		goto S
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if zQ&1073741824 == 0 {
		goto S
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if zR&64 == 0 {
		goto S
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a7)+172))
	if h2 == 0 {
		goto hE
	}
	sb = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	if sb < 1 {
		aC = ay
		goto A
	}
	sc = sb
	h3 = h2 + 16
hF:
	zS = *(*int32)(unsafe.Add(a, uint32(h3)))
	if zS == az {
		goto ai
	}
	sd = sc + -1
	if sd == 0 {
		aC = ay
		goto A
	}
	sc = sd
	h3 = h3 + 4
	goto hF
S:
	zU = m.Env.PyErr_GivenExceptionMatches(m, a7, az)
	a = m.M
	h5 = zU
	goto bH
hE:
	h4 = a7
hG:
	if h4 == 0 {
		goto hH
	}
	se = *(*int32)(unsafe.Add(a, uint32(h4)+128))
	if se != az {
		h4 = se
		goto hG
	}
	goto ai
hH:
	zT = m.G18
	h5 = base.B2i32(az == zT)
	goto bH
du:
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	sh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sh {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = sh + 1
hI:
	si = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < si {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = si + 1
hJ:
	h7 = 2
	h8 = b + 232
	sj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < sj {
		aB = cm
		a8 = cl
		eQ = h7
		eR = h8
		goto aj
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = sk
	if sk != 0 {
		aB = cm
		a8 = cl
		eQ = h7
		eR = h8
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aB = cm
	a8 = cl
	eQ = h7
	eR = h8
	goto aj
c3:
	m.Env.X_Py_Dealloc(m, tj)
	a = m.M
	cw = th
	cx = ti
	cy = tk
	goto Q
hb:
	e2 = 406
	v = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if v == 0 {
		d = l0
		e = l1
		f = b
		g = hM
		h = e2
		goto a
	}
	tb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < tb {
		goto c8
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = tc
	if tc != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c8:
	td = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = td
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(Ae)+112))
	te = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if te != 0 {
		goto hK
	}
	e3 = td
	e4 = Ad + 24961
	goto x
c1:
	*(*int32)(unsafe.Add(a, uint32(ih))) = s6 + 1
	cp = ih
	cq = s7
	cr = s8
	goto c2
hL:
	ie = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ie
	s2 = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < s2 {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = s2 + 1
hM:
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s3 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < s3 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = s3 + 1
hN:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	s4 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < s4 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = s4 + 1
hO:
	ig = *(*int32)(unsafe.Add(a, uint32(j)+28))
	s5 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741824 <= s5 {
		cp = ig
		cq = e0
		cr = e1
		goto c2
	}
	s6 = s5
	ih = ig
	s7 = e0
	s8 = e1
	goto c1
c0:
	if co < 5 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 4
	z6 = m.G1
	z7 = m.G24
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	z9 = m.Env.PyErr_Format(m, z8, z6+94881, b+192)
	a = m.M
	d = l0
	e = l1
	f = b
	g = hM
	h = 406
	goto a
ha:
	sY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if sY == 4 {
		goto hL
	}
	co = sY
	goto c0
hP:
	id = 0
	sZ = 406
	if co < id {
		d = l0
		e = l1
		f = b
		g = id
		h = sZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = co
	s0 = m.G1
	if co == 1 {
		goto hQ
	}
	s1 = 24961
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s0 + s1
	Aa = m.G24
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	Ac = m.Env.PyErr_Format(m, Ab, s0+48057, b+208)
	a = m.M
	d = l0
	e = l1
	f = b
	g = id
	h = sZ
	goto a
hQ:
	s1 = 95378
	goto hR
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = te
	Af = m.G1
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ct == 0 {
		e3 = 1
		e4 = Af + 95378
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ct
	Ag = m.G1
	cu = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cu == 0 {
		e3 = 2
		e4 = Ag + 24961
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
	Ah = m.G1
	cv = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cv == 0 {
		e3 = 3
		e4 = Ah + 24961
		goto x
	}
	Ai = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	Aj = Fn5944(m, Ai, 4)
	a = m.M
	if Aj < 0 {
		B = l0
		C = l1
		D = v
		w = b
		E = cv
		F = e2
		goto c
	}
	tf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < tf {
		cw = cv
		cx = ct
		cy = cu
		goto Q
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = tg
	if tg != 0 {
		cw = cv
		cx = ct
		cy = cu
		goto Q
	}
	th = cv
	ti = ct
	tj = v
	tk = cu
	goto c3
dh:
	AD = *(*int32)(unsafe.Add(a, uint32(tO)+4))
	I = AD
	goto di
X:
	AR = m.Env.PyErr_GivenExceptionMatches(m, I, J)
	a = m.M
	ix = AR
	goto bB
bA:
	if tP&67108864 == 0 {
		goto X
	}
	iq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 1 <= iq {
		goto hS
	}
	iw = 0
c9:
	ix = iw
	goto bB
n:
	tV = cB
	goto dm
dk:
	ip = I
hT:
	if ip == 0 {
		goto hU
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ip)+128))
	if tU != J {
		ip = tU
		goto hT
	}
	cB = tQ
	goto n
dl:
	in = im + 16
	io = tR + -1
hV:
	tS = *(*int32)(unsafe.Add(a, uint32(in)))
	tT = base.B2i32(tS == J)
	if tS == J {
		cB = tT
		goto n
	}
	if io != 0 {
		in = in + 4
		io = io + -1
		goto hV
	}
	cB = tT
	goto n
hU:
	AK = m.G18
	cB = base.B2i32(J == AK)
	goto n
hS:
	ir = J + 16
	tW = iq
hW:
	AL = *(*int32)(unsafe.Add(a, uint32(ir)))
	if I == AL {
		goto hX
	}
	tX = tW + -1
	if tX != 0 {
		ir = ir + 4
		tW = tX
		goto hW
	}
	is = 0
hY:
	bt = *(*int32)(unsafe.Add(a, uint32(J+16+is<<2)))
	AM = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+84))
	if -1 < AN {
		goto v
	}
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+87)))
	if AO&64 == 0 {
		goto v
	}
	e9 = 1
	if I == bt {
		cC = e9
		goto w
	}
	it = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if it == 0 {
		goto hZ
	}
	tY = *(*int32)(unsafe.Add(a, uint32(it)+8))
	if tY < 1 {
		goto v
	}
	iu = it + 16
	tZ = tY
h0:
	AP = *(*int32)(unsafe.Add(a, uint32(iu)))
	if AP == bt {
		cC = e9
		goto w
	}
	t0 = tZ + -1
	if t0 == 0 {
		goto v
	}
	iu = iu + 4
	tZ = t0
	goto h0
hX:
	iw = 1
	goto c9
w:
	iw = cC
	goto c9
h1:
	cC = 0
	goto w
v:
	t2 = is + 1
	if t2 != iq {
		is = t2
		goto hY
	}
	goto h1
hZ:
	iv = I
h2:
	if iv == 0 {
		goto h3
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(iv)+128))
	if t1 != bt {
		iv = t1
		goto h2
	}
	cC = e9
	goto w
h3:
	AQ = m.G18
	if bt == AQ {
		cC = e9
		goto w
	}
	goto v
bC:
	m.Env.X_Py_Dealloc(m, uc)
	a = m.M
	goto i
dn:
	m.Env.PyException_SetCause(m, bu, cD)
	a = m.M
	AU = m.G6
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	m.Env.PyErr_SetObject(m, AV, bu)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ua {
		goto i
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ub
	if ub != 0 {
		goto i
	}
	uc = bu
	goto bC
}
func Fn11011(m *base.Module, l0 int32) int32 {
	a := m.M
	var CU, b, CV, l7, CW, CX, CY, l8, l9, hy, iE, ma, mb, mc, md, me int32
	var mf, iF, CZ, C0, C1, C2, iG, mg, iH, mh, C3, mi, iI, C4, mj, C5 int32
	var mk, ml, mm, mn, mo, mp, mq, iJ, ar, eL, mr, ms, iK, C6, C7, d5 int32
	var hz, c6, C8, C9, mt, mu, Da, mv, mw, iL, eM, Db, Dc, iM, hA, iN int32
	var iO, hB, hC, iP, iQ, hD, iR, Dd, De, mx, my, hE, Df, hF, mz, mA int32
	var Dg, mB, mC, iS, hG, mD, mE, mF, iT, iU, mG, mH, mI, mJ, mK, iV int32
	var mL, Dh, Di, Dj, mM, bu, Dk, mN, d6, Dl, mO, Dm, mP, Dn, mQ, Do int32
	var mR, mS, mT, Dp, mU, Dq, mV, Dr, Ds, mW, eN, mX, mY, mZ, m0, Dt int32
	var Du, m1, Dv, Dw, iW, Dx, m2, Dy, Dz, DA, iX, DB, DC, DD, DE, iY int32
	var DF, DG, m3, DH, DI, DJ, DK, DL, DM, DN, as, DO, iZ, DP, DQ, d7 int32
	var m4, DR, DS, DT, m5, m6, i0, DU, DV, d8, m7, DW, DX, DY, m8, m9 int32
	var i1, DZ, D0, d9, na, D1, D2, D3, nb, nc, i2, D4, D5, ea, nd, D6 int32
	var D7, D8, ne, nf, i3, D9, Ea, eb, ng, Eb, Ec, Ed, nh, ni, hH, Ee int32
	var Ef, ec, nj, Eg, Eh, Ei, nk, nl, i4, Ej, Ek, at, i5, nm, nn, ed int32
	var no, ee, np, El, Em, En, nq, nr, ef, ns, Eo, Ep, Eq, nt, nu, eg int32
	var nv, Er, Es, Et, eO, nw, nx, ny, nz, nA, Eu, a0, nB, nC, hI, nD int32
	var eh, nE, Ev, Ew, Ex, nF, nG, ei, nH, Ey, Ez, EA, eP, nI, nJ, nK int32
	var nL, nM, EB, EC, c7, nN, ED, nO, ej, nP, EE, EF, EG, eQ, nQ, nR int32
	var nS, nT, i6, EH, EI, EJ, EK, EL, EM, cg, EN, nU, EO, nV, EP, EQ int32
	var c8, nW, nX, ER, ES, eR, ek, nY, nZ, n0, n1, n2, n3, ET, EU, EV int32
	var n4, n5, i7, EW, EX, EY, EZ, E0, E1, ch, E2, n6, E3, n7, E4, E5 int32
	var c9, n8, n9, E6, E7, eS, el, oa, ob, oc, od, oe, of, E8, E9, Fa int32
	var og, oh, i8, Fb, Fc, Fd, Fe, i9, Ff, Fg, Fh, Fi, Fj, Fk, ci, Fl int32
	var oi, Fm, oj, Fn, Fo, a1, ok, ol, om, on, Fp, Fq, au, ja, Fr, oo int32
	var op, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, hJ, FD, jb, hK int32
	var oq, aG, FE, FF, av, or, os, jc, FG, ot, ou, FH, FI, FJ, FK, FL int32
	var FM, FN, FO, FP, FQ, FR, hL, jd, FS, hM, je, ov, a2, jf, FT, FU int32
	var FV, ow, ox, FW, FX, oy, oz, oA, oB, oC, eT, oD, oE, oF, oG, em int32
	var oH, oI, oJ, oK, oL, oM, FY, FZ, F0, oN, oO, F1, F2, cj, F3, oP int32
	var F4, oQ, F5, F6, da, oR, oS, F7, F8, eU, en, oT, oU, oV, oW, oX int32
	var oY, F9, Ga, Gb, oZ, o0, aw, o1, hN, o2, Gc, Gd, Ge, o3, o4, Gf int32
	var Gg, Gh, o5, o6, Gi, Gj, Gk, o7, eV, Gl, Gm, Gn, Go, ck, o8, Gp int32
	var eW, jg, o9, Gq, Gr, Gs, pa, pb, Gt, Gu, cl, Gv, pc, Gw, pd, Gx int32
	var Gy, db, pe, pf, jh, pg, O, ph, pi, pj, f, eX, pk, pl, i, hO int32
	var ji, pm, Gz, GA, d, eY, pn, GB, GC, po, pp, jj, GD, GE, cm, GF int32
	var pq, GG, pr, GH, GI, cn, ps, pt, bv, pu, pv, GJ, GK, GL, pw, px int32
	var GM, GN, GO, jk, eZ, GP, GQ, GR, GS, co, GT, GU, jl, py, e0, dc int32
	var pz, pA, pB, pC, GV, GW, GX, pD, GY, GZ, pE, pF, jm, pG, pH, jn int32
	var G4, G5, cp, Ha, pI, Hb, pJ, Hc, Hd, cq, pK, pL, cr, pM, pN, He int32
	var Hf, Hg, jo, e1, Hh, Hi, Hj, Hk, dd, Hl, e2, de, pO, pP, pQ, pR int32
	var Hm, Hn, Ho, pS, Hp, Hq, pT, pU, jp, pV, pW, jq, Hr, Hs, cs, Ht int32
	var pX, Hu, pY, Hv, Hw, ct, pZ, p0, bw, p1, p2, Hx, Hy, Hz, p3, p4 int32
	var HA, HB, HC, jr, e3, HD, HE, HF, HG, df, HH, e4, dg, p5, p6, p7 int32
	var p8, HI, HJ, HK, p9, HL, HM, qa, qb, js, qc, qd, jt, HN, HO, cu int32
	var HP, qe, HQ, qf, HR, HS, cv, qg, qh, a3, qi, qj, HT, HU, HV, qk int32
	var ql, HW, HX, HY, qm, qn, HZ, H0, H1, ju, e5, H2, H3, H4, H5, dh int32
	var H6, e6, di, qo, qp, qq, qr, H7, H8, H9, qs, Ia, Ib, qt, qu, jv int32
	var qv, qw, jw, Ic, Id, cw, Ie, qx, If, qy, Ig, Ih, cx, qz, qA, aL int32
	var qB, qC, Ii, Ij, Ik, qD, qE, Il, Im, In, qF, qG, Io, Ip, Iq, qH int32
	var qI, Ir, Is, It, jx, e7, Iu, Iv, Iw, Ix, cy, Iy, Iz, jy, qJ, e8 int32
	var dj, qK, qL, qM, qN, IA, IB, IC, qO, ID, IE, qP, qQ, jz, qR, qS int32
	var a4, qT, qU, IF, IG, IH, qV, qW, II, IJ, IK, qX, qY, IL, IM, IN int32
	var jA, e9, IO, IP, IQ, IR, a5, IS, IT, jB, qZ, fa, IU, IV, IW, q0 int32
	var IX, IY, q1, q2, q3, jC, IZ, I0, cz, I1, q4, I2, q5, I3, I4, cA int32
	var q6, q7, bx, q8, q9, I5, I6, I7, ra, rb, I8, I9, Ja, jD, fb, Jb int32
	var Jc, Jd, Je, dk, Jf, fc, dl, rc, rd, re, rf, Jg, Jh, Ji, rg, Jj int32
	var Jk, rh, ri, rj, jE, Jl, Jm, cB, Jn, rk, Jo, rl, Jp, Jq, cC, rm int32
	var rn, cD, ro, rp, Jr, Js, Jt, jF, fd, Ju, Jv, Jw, Jx, dm, Jy, fe int32
	var dn, rq, rr, rs, rt, Jz, JA, JB, ru, JC, JD, rv, rw, rx, jG, JE int32
	var JF, cE, JG, ry, JH, rz, JI, JJ, cF, rA, rB, a6, rC, rD, JK, JL int32
	var JM, rE, rF, JN, JO, JP, rG, rH, JQ, JR, JS, jH, ff, JT, JU, JV int32
	var JW, cG, JX, JY, jI, rI, fg, do, rJ, rK, rL, rM, JZ, J0, J1, rN int32
	var J2, J3, rO, rP, rQ, jJ, J4, J5, cH, J6, rR, J7, rS, J8, J9, by int32
	var rT, rU, ax, rV, rW, Ka, Kb, Kc, rX, rY, Kd, Ke, Kf, rZ, r0, Kg int32
	var Kh, Ki, r1, r2, Kj, Kk, Kl, r3, r4, Km, Kn, Ko, jK, fh, Kp, Kq int32
	var Kr, Ks, cI, Kt, Ku, jL, r5, fi, dp, r6, r7, r8, r9, Kv, Kw, Kx int32
	var sa, Ky, Kz, sb, sc, sd, cJ, se, sf, KA, KB, KC, jM, fj, KD, KE int32
	var KF, KG, bz, KH, fk, KI, KJ, KK, sg, KL, KM, sh, si, jN, sj, sk int32
	var aM, sl, sm, KN, KO, KP, sn, so, KQ, KR, KS, sp, sq, KT, KU, KV int32
	var sr, ss, KW, KX, KY, jO, fl, KZ, K0, K1, K2, bA, K3, fm, K4, K5 int32
	var K6, st, K7, K8, su, sv, sw, K9, La, dq, Lb, sx, Lc, Ld, Le, sy int32
	var sz, sA, sB, sC, sD, sE, sF, Lf, P, sG, H, jP, sH, sI, I, hP int32
	var jQ, sJ, Lg, Lh, C, sK, Li, Lj, sL, sM, Lk, Ll, sN, sO, sP, Lm int32
	var Ln, sQ, sR, Lo, Lp, sS, sT, sU, Lq, Lr, sV, sW, Ls, Lt, sX, sY int32
	var sZ, Lu, Lv, s0, jR, cK, s1, s2, Lw, Lx, Ly, fn, Lz, LA, LB, LC int32
	var cL, LD, fo, dr, hQ, s3, s4, LE, LF, LG, s5, LH, LI, s6, s7, s8 int32
	var cM, s9, ta, LJ, LK, LL, jS, fp, LM, LN, LO, LP, ds, LQ, fq, tb int32
	var LR, LS, dt, tc, td, LT, LU, LV, te, LW, LX, tf, tg, th, cN, ti int32
	var tj, LY, LZ, L0, jT, fr, L3, L5, L7, Ma, du, Mb, fs, tk, Mc, Md int32
	var dv, tl, tm, Me, Mf, Mg, tn, Mh, Mi, to, tp, tq, Mj, Mk, dw, Ml int32
	var tr, Mm, Mn, Mo, ts, tt, tu, tv, tw, tx, ty, tz, Mp, Mq, cO, Mr int32
	var tA, Ms, tB, Mt, Mu, eo, tC, tD, ep, tE, tF, jU, tG, Mv, Mw, Mx int32
	var tH, tI, My, Mz, dx, MA, eq, er, tJ, tK, tL, tM, tN, tO, Q, hR int32
	var tP, tQ, tR, j, tS, tT, tU, l, hS, jV, tV, MB, MC, c, tW, MD int32
	var ME, tX, tY, bB, tZ, t0, MF, MG, MH, t1, t2, MI, MJ, MK, jW, ft int32
	var ML, MM, MN, MO, a7, MP, MQ, jX, t3, fu, MR, MS, MT, t4, MU, MV int32
	var t5, t6, t7, t8, bC, t9, ua, MW, MX, MY, ub, uc, MZ, M0, M1, jY int32
	var fv, M2, M3, M4, M5, bD, M6, fw, M7, M8, M9, ud, Na, Nb, ue, uf int32
	var ug, bE, uh, ui, Nc, Nd, Ne, uj, uk, Nf, Ng, Nh, jZ, fx, Ni, Nj int32
	var Nk, Nl, bF, Nm, fy, Nn, No, Np, ul, Nq, Nr, um, un, uo, up, cP int32
	var uq, ur, Ns, Nt, Nu, j0, fz, Nv, Nw, Nx, Ny, bG, Nz, fA, NA, NB int32
	var NC, us, ND, NE, ut, uu, uv, cQ, uw, ux, NF, NG, NH, j1, fB, NI int32
	var NJ, NK, NL, bH, NM, fC, NN, NO, NP, uy, NQ, NR, uz, uA, uB, uC int32
	var cR, uD, uE, NS, NT, NU, j2, fD, NV, NW, NX, NY, bI, NZ, fE, N0 int32
	var N1, N2, uF, N3, N4, uG, uH, uI, a8, uJ, uK, uL, N5, N6, N7, uM int32
	var uN, N8, N9, Oa, uO, uP, Ob, Oc, Od, j3, fF, Oe, Of, Og, Oh, bJ int32
	var Oi, fG, Oj, Ok, Ol, uQ, Om, On, uR, uS, uT, uU, a9, uV, uW, uX int32
	var Oo, Op, Oq, uY, uZ, Or, Os, Ot, u0, u1, Ou, Ov, Ow, j4, fH, Ox int32
	var Oy, Oz, OA, bK, OB, fI, OC, OD, OE, u2, OF, OG, u3, u4, u5, bL int32
	var u6, u7, u8, OH, OI, OJ, u9, va, OK, OL, OM, j5, fJ, ON, OO, OP int32
	var OQ, bM, OR, fK, OS, OT, OU, vb, OV, OW, vc, vd, ve, vf, cS, vg int32
	var vh, vi, OX, OY, OZ, j6, fL, O0, O1, O2, O3, bN, O4, fM, O5, O6 int32
	var O7, vj, O8, O9, vk, vl, vm, bO, vn, vo, vp, Pa, Pb, Pc, j7, vq int32
	var Pd, Pe, Pf, fN, Pg, Ph, Pi, Pj, cT, Pk, fO, dy, vr, vs, Pl, Pm int32
	var Pn, vt, Po, Pp, vu, vv, vw, cU, vx, vy, vz, Pq, Pr, Ps, fP, Pt int32
	var Pu, Pv, Pw, cV, Px, fQ, dz, vA, vB, Py, Pz, PA, vC, PB, PC, vD int32
	var vE, vF, cW, vG, vH, vI, PD, PE, PF, j8, fR, PG, PH, PI, PJ, bP int32
	var PK, fS, PL, PM, PN, vJ, PO, PP, vK, vL, vM, vN, cX, vO, vP, vQ int32
	var PQ, PR, PS, j9, fT, PT, PU, PV, PW, bQ, PX, fU, PY, PZ, P0, vR int32
	var P1, P2, vS, hT, vT, vU, cY, vV, vW, vX, P3, P4, P5, ka, fV, P6 int32
	var P7, P8, P9, bR, Qa, fW, Qb, Qc, Qd, vY, Qe, Qf, vZ, v0, v1, v2 int32
	var Qg, Qh, dA, v3, Qi, v4, v5, Qj, Qk, Ql, v6, v7, v8, v9, wa, wb int32
	var wc, wd, Qm, Qn, cZ, Qo, we, Qp, wf, Qq, Qr, es, wg, wh, et, wi int32
	var wj, wk, wl, Qs, Qt, Qu, wm, wn, kb, Qv, Qw, Qx, Qy, kc, Qz, QA int32
	var QB, QC, wo, wp, wq, QD, QE, eu, wr, QF, ev, ws, wt, R, wu, wv int32
	var ww, F, wx, wy, wz, wA, G, kd, wB, QG, QH, k, wC, QI, QJ, wD int32
	var wE, ba, J, wF, wG, QK, QL, QM, wH, wI, QN, QO, QP, wJ, wK, QQ int32
	var QR, QS, wL, wM, QT, QU, QV, wN, wO, QW, QX, QY, ke, wP, QZ, Q0 int32
	var Q1, fX, Q2, Q3, Q4, Q5, af, Q6, hU, Q7, Q8, wQ, Q9, Ra, wR, Rb int32
	var Rc, Rd, wS, Re, Rf, fY, wT, Rg, Rh, Ri, wU, wV, hV, bS, wW, wX int32
	var Rj, Rk, Rl, kf, fZ, Rm, Rn, Ro, Rp, bT, Rq, f0, Rr, Rs, Rt, wY int32
	var Ru, Rv, wZ, w0, kg, w1, w2, hW, c0, w3, w4, Rw, Rx, Ry, kh, f1 int32
	var Rz, RA, RB, RC, dB, RD, f2, w5, RE, RF, dC, w6, w7, RG, RH, RI int32
	var w8, RJ, RK, w9, xa, ki, xb, xc, f3, bU, xd, xe, RL, RM, RN, kj int32
	var f4, RO, RP, RQ, RR, dD, RS, f5, xf, RT, RU, dE, xg, xh, RV, RW int32
	var RX, xi, RY, RZ, xj, xk, kk, xl, xm, f6, bV, xn, xo, R0, R1, R2 int32
	var kl, f7, R3, R4, R5, R6, dF, R7, f8, xp, R8, R9, dG, xq, xr, Sa int32
	var Sb, Sc, xs, Sd, Se, xt, xu, km, xv, xw, hX, c1, xx, xy, Sf, Sg int32
	var Sh, kn, f9, Si, Sj, Sk, Sl, dH, Sm, ga, xz, Sn, So, dI, xA, xB int32
	var Sp, Sq, Sr, xC, Ss, St, xD, xE, ko, xF, xG, gb, bW, xH, xI, Su int32
	var Sv, Sw, kp, gc, Sx, Sy, Sz, SA, dJ, SB, gd, xJ, SC, SD, dK, xK int32
	var xL, SE, SF, SG, xM, SH, SI, xN, xO, kq, xP, xQ, ge, bX, xR, xS int32
	var SJ, SK, SL, kr, gf, SM, SN, SO, SP, dL, SQ, gg, xT, SR, SS, dM int32
	var xU, xV, ST, SU, SV, xW, SW, SX, xX, xY, ks, xZ, x0, gh, aN, x1 int32
	var x2, SY, SZ, S0, x3, x4, S1, S2, S3, kt, gi, S4, S5, S6, S7, bY int32
	var S8, gj, S9, Ta, Tb, x5, Tc, Td, x6, x7, ku, x8, x9, gk, aO, ya int32
	var yb, Te, Tf, Tg, yc, yd, Th, Ti, Tj, kv, gl, Tk, Tl, Tm, Tn, bZ int32
	var To, gm, Tp, Tq, Tr, ye, Ts, Tt, yf, yg, kw, yh, yi, hY, b0, yj int32
	var yk, Tu, Tv, Tw, kx, gn, Tx, Ty, Tz, TA, b1, TB, gp, TC, TD, TE int32
	var yl, TF, TG, ym, yn, ky, yo, yp, TH, TI, dN, TJ, yq, yr, TK, TL int32
	var TM, ys, yt, yu, yv, yw, yx, yy, yz, TN, TO, ew, hZ, yA, S, yB int32
	var yC, yD, yE, D, yF, yG, E, kz, yH, TP, TQ, e, yI, TR, TS, kA int32
	var yJ, yK, kB, b2, yL, yM, TT, TU, TV, yN, yO, TW, TX, TY, kC, gq int32
	var TZ, T1, T2, T3, b3, T4, gr, T5, T6, T7, yP, T8, T9, yQ, h0, yR int32
	var yS, h1, b4, yT, yU, Ua, Ub, Uc, kD, gs, Ud, Ue, Uf, Ug, b5, Uh int32
	var gt, Ui, Uj, Uk, yV, Ul, Um, yW, yX, yY, yZ, kE, c2, y0, y1, Un int32
	var Uo, Up, kF, gu, Uq, Ur, Us, Ut, b6, Uu, gv, Uv, Uw, Ux, y2, Uy int32
	var Uz, y3, h2, y4, y5, gw, aP, y6, y7, UA, UB, UC, y8, y9, UD, UE int32
	var UF, kG, gx, UG, UH, UI, UJ, bb, UK, UL, kH, za, gy, UM, UN, UO int32
	var zb, UP, UQ, zc, zd, ze, zf, kI, b7, zg, zh, UR, US, UT, zi, zj int32
	var UU, UV, UW, kJ, gz, UX, UY, UZ, U0, b8, U1, gA, U2, U3, U4, zk int32
	var U5, U6, zl, h3, zm, zn, ex, ay, zo, zp, U7, U8, U9, zq, zr, Va int32
	var Vb, Vc, zs, Vd, Ve, Vf, gB, zt, Vg, Vh, Vi, Vj, b9, Vk, gC, Vl int32
	var Vm, Vn, zu, Vo, Vp, zv, zw, zx, zy, kK, aQ, zz, zA, Vq, Vr, Vs int32
	var zB, zC, Vt, Vu, Vv, zD, zE, Vw, Vx, Vy, zF, zG, Vz, VA, VB, kL int32
	var gD, VC, VD, VE, VF, bc, VG, VH, kM, zH, gE, VI, VJ, VK, zI, VL int32
	var VM, zJ, h4, zK, zL, ey, az, zM, VN, VO, VP, zN, VQ, VR, VS, zO int32
	var VT, VU, VV, gF, zP, VW, VX, VY, VZ, bd, V0, V1, kN, zQ, gG, V2 int32
	var V3, V4, zR, V5, V6, zS, zT, zU, zV, kO, ca, zW, zX, V7, V8, V9 int32
	var zY, zZ, Wa, Wb, Wc, kP, gH, Wd, We, Wf, Wg, cb, Wh, gI, Wi, Wj int32
	var Wk, z0, Wl, Wm, z1, h5, z2, z3, ez, aA, z4, Wn, Wo, Wp, z5, Wq int32
	var Wr, Ws, z6, Wt, Wu, Wv, gJ, z7, Ww, Wx, Wy, Wz, be, WA, WB, kQ int32
	var z8, gK, WC, WD, WE, z9, WF, WG, Aa, Ab, Ac, Ad, kR, aH, Ae, Af int32
	var WH, WI, WJ, Ag, Ah, WK, WL, WM, Ai, Aj, WN, WO, WP, Ak, Al, WQ int32
	var WR, WS, Am, An, WT, WU, WV, kS, gL, WW, WX, WY, WZ, bf, W0, W1 int32
	var kT, Ao, gM, W2, W3, W4, Ap, W5, W6, Aq, h6, Ar, As, h7, cc, At int32
	var W7, W8, W9, gN, Au, Xa, Xb, Xc, Xd, cd, Xe, gO, Xf, Xg, Xh, Av int32
	var Xi, Xj, Aw, Ax, Ay, Az, Xk, Xl, dO, Xm, AA, AB, Xn, Xo, Xp, AC int32
	var AD, AE, AF, AG, AH, AI, AJ, kU, Xq, Xr, Xs, Xt, kV, Xu, Xv, Xw int32
	var Xx, Xy, Xz, bg, h8, XA, XB, ce, XC, XD, c3, XE, XF, dP, XG, XH int32
	var eA, XI, kW, XJ, dQ, AK, eB, AL, AM, AN, AO, AP, AQ, AR, AS, AT int32
	var AU, AV, AW, gP, AX, AY, AZ, A0, A1, A2, A3, XK, XL, XM, A4, A5 int32
	var XN, XO, eC, XP, XQ, gQ, eD, A6, A7, A8, A9, Ba, Bb, XR, XS, XT int32
	var Bc, Bd, aR, Be, kX, Bf, XU, XV, XW, Bg, Bh, XX, XY, XZ, kY, gR int32
	var X0, X1, X2, X3, c4, X4, gS, Bi, Bj, X5, X6, X7, Bk, Bl, Bm, Bn int32
	var Bo, Bp, cf, Bq, Br, X8, X9, Ya, Bs, Bt, Yb, Yc, Yd, kZ, gT, Ye int32
	var Yf, Yg, Yh, c5, Yi, gU, Bu, Bv, Yj, Yk, Yl, Bw, Bx, eE, By, Bz int32
	var Ym, Yn, Yo, BA, BB, k0, BC, eF, k1, gV, k2, BD, aS, BE, BF, k3 int32
	var k4, k5, k6, k7, k8, k9, la, aB, aC, BG, eG, eH, BH, eI, eJ, eK int32
	var lb, K, L, N, aT, BI, BJ, BK, BL, BM, lc, BN, ld, h9, ia, BO int32
	var BP, BQ, le, lf, lg, BR, BS, gW, gX, gY, lh, BT, li, BU, BV, BW int32
	var BX, T, U, V, W, X, ag, ah, ai, aj, ak, al, BY, BZ, B0, B1 int32
	var B2, lj, lk, ll, lm, am, an, ao, ap, aq, n, o, p, q, r, s int32
	var gZ, aU, aV, aW, aX, aY, aZ, ln, B3, bh, bi, bj, bk, bl, bm, lo int32
	var g0, B4, ib, B5, B6, B7, B8, lp, lq, ic, g1, lr, ls, lt, lu, B9 int32
	var id, lv, Ca, lw, Cb, Cc, Cd, Ce, Cf, lx, ly, lz, lA, lB, lC, Cg int32
	var Y, Z, aa, ab, ac, ad, ae, Ch, ie, ig, ih, lD, Ci, Cj, ii, ij int32
	var ik, Ck, lE, lF, lG, lH, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, lI, lJ int32
	var lK, g2, il, im, in, lL, lM, lN, lO, lP, g3, g4, lQ, lR, lS, lT int32
	var g5, aI, aJ, aK, Ct, io, ip, iq, ir, is, Cu, bn, bo, bp, bq, br int32
	var bs, bt, Cv, u, t, v, w, x, y, z, A, B, Cw, Cx, lU, lV int32
	var lW, lX, lY, lZ, l1, l2, it, iu, iv, iw, ix, iy, iz, iA, Cy, Cz int32
	var g6, g7, g8, g9, ha, hb, hc, dR, dS, dT, dU, dV, dW, dX, CA, CB int32
	var hd, he, hf, hg, hh, hi, dY, dZ, d0, d1, d2, d3, CC, CD, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, CE, CF, ht, hu, d4, hv, CG, CH int32
	var aD, aE, aF, CI, CJ, hw, hx, iB, iC, CK, CL, CM, Yp, Yq, Yr, l3 int32
	var l4, CN, CO, g, h, Ys, CP, Yt, Yu, l5, CQ, iD, Yv, CR, CS, Yw int32
	var Yx, Yy, Yz, YA, YB, CT, l6 int32
	var YC, YD, YE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C3, Gp, GT, Hl, HH, H6, Iy, IS, Jf, Jy, JX, Kt, KH, K3, Lb, LD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LQ, Mb, Ml, MP, M6, Nm, Nz, NM, NZ, Oi, OB, OR, O4, Pk, Px, PK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = PX, Qa, Qi, Q6, Rq, RD, RS, R7, Sm, SB, SQ, S8, To, TB, TJ, T4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Uh, Uu, UK, U1, Vk, VG, V0, Wh, WA, W0, Xe, Xm, X4, Yi
	CU = m.G0
	b = CU - 288
	m.G0 = b
	CV = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[22])))
	if l7 == 0 {
		goto eY
	}
	if l7 != l0 {
		goto eZ
	}
	l6 = 0
bh:
	m.G0 = b + 288
	return l6
eY:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l8 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l8 + 1
e0:
	l9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[22]))) = l0
	hy = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[23]))) = hy
	iE = 0
	if hy != 0 {
		goto e1
	}
	g = iE
	h = 1
a:
	Ys = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[22])))
	if CP == 0 {
		goto e2
	}
	Yt = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[23])))
	if g^1|base.B2i32(Yu == 0) != 0 {
		iD = CP
		goto e3
	}
	l5 = m.G1
	Fn11033(m, l5+44568, h, l5+2830)
	a = m.M
	CQ = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[22])))
	if CQ == 0 {
		goto r
	}
	iD = CQ
e3:
	Yv = m.G1
	*(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[22]))) = 0
	CR = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < CR {
		goto r
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = CS
	if CS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
r:
	YA = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[22])))
	if YB != 0 {
		goto e4
	}
	CT = -1
e5:
	l6 = CT
	goto bh
eZ:
	CW = m.G1
	CX = m.G6
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	m.Env.PyErr_SetString(m, CY, CW+92081)
	a = m.M
	l6 = -1
	goto bh
e1:
	ma = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < ma {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = ma + 1
e6:
	mb = m.G1
	mc = m.Env.PyImport_AddModuleRef(m, mb+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[24]))) = mc
	if mc == 0 {
		g = iE
		h = 1
		goto a
	}
	md = m.G1
	me = m.Env.PyImport_AddModuleRef(m, md+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[25]))) = me
	if me == 0 {
		g = iE
		h = 1
		goto a
	}
	mf = 0
	iF = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[22])))
	C0 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[24])))
	C1 = m.Env.PyObject_SetAttrString(m, CZ, iF+76223, C0)
	a = m.M
	if !(mf <= C1) {
		g = mf
		h = 1
		goto a
	}
	C2 = m.G7
	iG = *(*int32)(unsafe.Add(a, uint32(C2)))
	if iG&-65536 == 51314688 {
		goto e7
	}
	mg = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(iG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(iG)>>(uint(mg)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	iH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iH + 44573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iH + 49329
	mh = b + 80
	C3 = m.Env.PyOS_snprintf(m, mh, int32(200), iH+66380, b+mg)
	a = m.M
	mi = 1
	iI = 0
	C4 = m.Env.PyErr_WarnEx(m, iI, mh, mi)
	a = m.M
	if C4 < iI {
		g = iI
		h = mi
		goto a
	}
e7:
	mj = 0
	C5 = m.G1
	mk = m.Env.PyTuple_New(m, mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[26]))) = mk
	if mk == 0 {
		g = mj
		h = 1
		goto a
	}
	ml = 0
	mm = m.G1
	mn = m.Env.PyBytes_FromStringAndSize(m, mm+95378, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[27]))) = mn
	if mn == 0 {
		g = ml
		h = 1
		goto a
	}
	mo = 0
	mp = m.G1
	mq = m.Env.PyUnicode_FromStringAndSize(m, mp+95378, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[28]))) = mq
	if mq == 0 {
		g = mo
		h = 1
		goto a
	}
	iJ = 0
	ar = m.Env.PyBytes_FromStringAndSize(m, iJ, int32(7024))
	a = m.M
	if ar == iJ {
		g = iJ
		h = 1
		goto a
	}
	eL = ar + 16
	mr = 0
	ms = mr
	iK = mr
e8:
	C6 = m.G1
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(C6+607232+iK))))
	d5 = ms
	hz = C7 | 65280
	c6 = iK + 1
e9:
	if hz&1 == 0 {
		goto fa
	}
	C8 = m.G1
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(C8+607232+c6))))
	*(*uint8)(unsafe.Add(a, uint32(eL+d5))) = uint8(C9)
	mt = 1
	hB = d5 + mt
	hC = c6 + mt
fb:
	if 7024 <= uint32(hB) {
		goto fc
	}
	if hz&512 == 0 {
		ms = hB
		iK = hC
		goto e8
	}
	d5 = hB
	hz = int32(uint32(hz) >> 1)
	c6 = hC
	goto e9
fc:
	if hC != 4304 {
		goto fd
	}
	iP = 0
	iQ = iP
	hD = iP
	iR = iP
fe:
	Dd = m.G1
	De = int32(*(*uint16)(unsafe.Add(a, uint32(Dd+605936+hD))))
	mx = De & 511
	my = 0
	hE = m.Env.PyUnicode_DecodeUTF8(m, eL+iQ, mx, my)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hE
	if hE == my {
		hF = hE
		goto bi
	}
	if uint32(iR) < 60 {
		hF = hE
		goto bi
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	Df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hF = Df
bi:
	if hF != 0 {
		goto ff
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mz {
		goto bj
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mA
	if mA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	g = 0
	h = 1
	goto a
fa:
	mu = c6 + 2
	Da = m.G1
	mv = Da + 607232 + c6
	mw = int32(*(*int8)(unsafe.Add(a, uint32(mv))))
	iL = mw & 255
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(mv+1))))
	if mw <= -1 {
		goto fg
	}
	iM = mu
	hA = eM
	iN = iL
bk:
	iO = hA + 3
	if iO == 0 {
		goto fh
	}
	base.MemoryCopy(m, eL+d5, eL+(d5-(iN+hA))+-3, iO)
fh:
	hB = iO + d5
	hC = iM
	goto fb
fg:
	if !(base.I32_extend8_s(eM) < 0) {
		iM = mu
		hA = eM & 31
		iN = eM<<2&384 + iL
		goto bk
	}
	Db = m.G1
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(Db+607232+c6+2))))
	iM = c6 + 3
	hA = Dc
	iN = eM<<7&16256 + iL
	goto bk
fd:
	Yp = m.G1
	Yq = m.G6
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)))
	m.Env.PyErr_SetString(m, Yr, Yp+64509)
	a = m.M
	l3 = 0
	l4 = 1
	CN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < CN {
		g = l3
		h = l4
		goto a
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = CO
	if CO != 0 {
		g = l3
		h = l4
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = l3
	h = l4
	goto a
fi:
	iS = mB
	hG = -220
fj:
	mD = m.G1
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(mD+607008+hG+220))))
	mF = m.Env.PyBytes_FromStringAndSize(m, eL+iS, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mD+930676+hG+1640))) = mF
	if mF != 0 {
		goto fk
	}
	iT = 0
	iU = 1
	mG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mG {
		g = iT
		h = iU
		goto a
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mH
	if mH != 0 {
		g = iT
		h = iU
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = iT
	h = iU
	goto a
ff:
	Dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dg+930676+hD+348))) = hF
	mB = iQ + mx
	mC = iR + 1
	if mC != 268 {
		iQ = mB
		hD = hD + 4
		iR = mC
		goto fe
	}
	goto fi
fl:
	mJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mJ {
		goto bl
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mK
	if mK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bl:
	iV = 348
fm:
	mL = 1
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh+930676+iV)))
	Dj = m.Env.PyObject_Hash(m, Di)
	a = m.M
	if Dj == -1 {
		goto fn
	}
	mM = iV + 4
	if mM == 1640 {
		goto fo
	}
	iV = mM
	goto fm
fk:
	mI = hG + 4
	if mI != 0 {
		iS = iS + mE
		hG = mI
		goto fj
	}
	goto fl
fo:
	bu = 0
	Dk = m.G1
	mN = m.Env.PyLong_FromLong(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[29]))) = mN
	if mN == bu {
		g = bu
		h = mL
		goto a
	}
	d6 = 1
	Dl = m.G1
	mO = m.Env.PyLong_FromLong(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[30]))) = mO
	if mO == 0 {
		g = bu
		h = d6
		goto a
	}
	Dm = m.G1
	mP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[31]))) = mP
	if mP == 0 {
		g = bu
		h = d6
		goto a
	}
	Dn = m.G1
	mQ = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[32]))) = mQ
	if mQ == 0 {
		g = bu
		h = d6
		goto a
	}
	Do = m.G1
	mR = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[33]))) = mR
	if mR == 0 {
		g = bu
		h = d6
		goto a
	}
	mS = m.G1
	mT = m.Env.PyLong_FromString(m, mS+611537, b+80, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[34]))) = mT
	if mT == 0 {
		g = bu
		h = d6
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mU = 1
	Dq = m.G1
	mV = m.Env.PyLong_FromString(m, Dp+mU, b+80, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[35]))) = mV
	if mV == 0 {
		g = bu
		h = mU
		goto a
	}
	Dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dr != 0 {
		goto j
	}
	Ds = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Ds
	mW = 1
	eN = m.Env.PyTuple_Pack(m, mW, b)
	a = m.M
	if eN == 0 {
		goto fp
	}
	mX = m.G1
	mY = Fn11012(m, 0, mX+801176, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[36]))) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < mZ {
		m1 = mY
		goto fq
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = m0
	if m0 != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
fr:
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[36])))
	m1 = Du
fq:
	if m1 != 0 {
		goto bm
	}
fp:
	Dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dv == 0 {
		goto bm
	}
	g = 1
	h = mW
	goto a
fn:
	g = 0
	h = mL
	goto a
j:
	CM = 1
	g = CM
	h = CM
	goto a
bm:
	Dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dw != 0 {
		goto j
	}
	iW = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[36])))
	m2 = Fn11012(m, Dx, iW+801256, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[37]))) = m2
	if m2 != 0 {
		goto fs
	}
	Dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dy != 0 {
		goto j
	}
fs:
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[38])))
	if DA == 0 {
		goto ft
	}
	iX = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[22])))
	DC = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[39])))
	DD = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[40])))
	DE = m.Env.PyObject_SetAttr(m, DB, DC, DD)
	a = m.M
	if DE < 0 {
		goto j
	}
ft:
	iY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if iY == 0 {
		goto j
	}
	DF = m.G1
	DG = m.Env.PyDict_GetItemString(m, iY, DF+44573)
	a = m.M
	if DG != 0 {
		goto fu
	}
	m3 = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[22])))
	DI = m.Env.PyDict_SetItemString(m, iY, m3+44573, DH)
	a = m.M
	if DI < 0 {
		goto j
	}
fu:
	DJ = Fn11013(m)
	a = m.M
	if DJ < 0 {
		goto j
	}
	DK = Fn11014(m)
	a = m.M
	if DK < 0 {
		goto j
	}
	DL = Fn11015(m)
	a = m.M
	if DL < 0 {
		goto j
	}
	DM = Fn11016(m)
	a = m.M
	if DM < 0 {
		goto j
	}
	DN = Fn11017(m)
	a = m.M
	if DN < 0 {
		goto j
	}
	as = 1
	DO = Fn11018(m)
	a = m.M
	if !(0 <= DO) {
		g = as
		h = 1
		goto a
	}
	iZ = 0
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[41])))
	d7 = Fn11019(m, DQ, iZ, iZ)
	a = m.M
	if d7 == 0 {
		g = as
		h = 6
		goto a
	}
	m4 = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[23])))
	DS = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[41])))
	DT = m.Env.PyDict_SetItem(m, DR, DS, d7)
	a = m.M
	if 0 <= DT {
		goto fv
	}
	aI = 6
	aJ = d7
	aK = iZ
k:
	Ct = 0
	io = aI
	ip = aJ
	iq = aK
	ir = Ct
	is = Ct
K:
	Cu = 0
	bn = io
	bo = ip
	bp = Cu
	bq = iq
	br = Cu
	bs = ir
	bt = is
q:
	Cv = 0
	u = bn
	t = bo
	v = bp
	w = bq
	x = br
	y = Cv
	z = bs
	A = Cv
	B = bt
c:
	Cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Cw {
		goto bn
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Cx
	if Cx != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bn:
	lU = u
	lV = v
	lW = x
	lX = y
	lY = z
	lZ = A
	l1 = B
	l2 = w
fw:
	if lX == 0 {
		g6 = lU
		g7 = lV
		g8 = lW
		g9 = lY
		ha = lZ
		hb = l1
		hc = l2
		goto L
	}
	it = lU
	iu = lV
	iv = lW
	iw = lX
	ix = lY
	iy = lZ
	iz = l1
	iA = l2
fx:
	Cy = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < Cy {
		g6 = it
		g7 = iu
		g8 = iv
		g9 = ix
		ha = iy
		hb = iz
		hc = iA
		goto L
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = Cz
	if Cz != 0 {
		g6 = it
		g7 = iu
		g8 = iv
		g9 = ix
		ha = iy
		hb = iz
		hc = iA
		goto L
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
	g6 = it
	g7 = iu
	g8 = iv
	g9 = ix
	ha = iy
	hb = iz
	hc = iA
L:
	if ha == 0 {
		hd = g6
		he = g7
		hf = g8
		hg = g9
		hh = hb
		hi = hc
		goto M
	}
	dR = g6
	dS = g7
	dT = g8
	dU = g9
	dV = ha
	dW = hb
	dX = hc
A:
	CA = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < CA {
		hd = dR
		he = dS
		hf = dT
		hg = dU
		hh = dW
		hi = dX
		goto M
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = CB
	if CB != 0 {
		hd = dR
		he = dS
		hf = dT
		hg = dU
		hh = dW
		hi = dX
		goto M
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	hd = dR
	he = dS
	hf = dT
	hg = dU
	hh = dW
	hi = dX
M:
	if hf == 0 {
		hj = hd
		hk = he
		hl = hg
		hm = hh
		hn = hi
		goto N
	}
	dY = hd
	dZ = he
	d0 = hf
	d1 = hg
	d2 = hh
	d3 = hi
B:
	CC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < CC {
		hj = dY
		hk = dZ
		hl = d1
		hm = d2
		hn = d3
		goto N
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = CD
	if CD != 0 {
		hj = dY
		hk = dZ
		hl = d1
		hm = d2
		hn = d3
		goto N
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	hj = dY
	hk = dZ
	hl = d1
	hm = d2
	hn = d3
N:
	if hk == 0 {
		ht = hj
		hu = hl
		d4 = hm
		hv = hn
		goto O
	}
	ho = hj
	hp = hk
	hq = hl
	hr = hm
	hs = hn
bo:
	CE = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < CE {
		ht = ho
		hu = hq
		d4 = hr
		hv = hs
		goto O
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = CF
	if CF != 0 {
		ht = ho
		hu = hq
		d4 = hr
		hv = hs
		goto O
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	ht = ho
	hu = hq
	d4 = hr
	hv = hs
O:
	if d4 == 0 {
		goto P
	}
	CG = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < CG {
		goto P
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = CH
	if CH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
P:
	if hu == 0 {
		hw = ht
		hx = hv
		goto Q
	}
	aD = ht
	aE = hu
	aF = hv
o:
	CI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < CI {
		hw = aD
		hx = aF
		goto Q
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = CJ
	if CJ != 0 {
		hw = aD
		hx = aF
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	hw = aD
	hx = aF
Q:
	if hx == 0 {
		g = as
		h = hw
		goto a
	}
	iB = hw
	iC = hx
fy:
	CK = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < CK {
		g = as
		h = iB
		goto a
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = CL
	if CL != 0 {
		g = as
		h = iB
		goto a
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
	g = as
	h = iB
	goto a
fv:
	m5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < m5 {
		goto bp
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = m6
	if m6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bp:
	i0 = 0
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[42])))
	d8 = Fn11019(m, DV, i0, i0)
	a = m.M
	if d8 == 0 {
		g = as
		h = 7
		goto a
	}
	m7 = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[23])))
	DX = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[42])))
	DY = m.Env.PyDict_SetItem(m, DW, DX, d8)
	a = m.M
	if !(0 <= DY) {
		aI = 7
		aJ = d8
		aK = i0
		goto k
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < m8 {
		goto bq
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = m9
	if m9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bq:
	i1 = 0
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[43])))
	d9 = Fn11019(m, D0, i1, i1)
	a = m.M
	if d9 == 0 {
		g = as
		h = 8
		goto a
	}
	na = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[23])))
	D2 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[43])))
	D3 = m.Env.PyDict_SetItem(m, D1, D2, d9)
	a = m.M
	if !(0 <= D3) {
		aI = 8
		aJ = d9
		aK = i1
		goto k
	}
	nb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < nb {
		goto br
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = nc
	if nc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
br:
	i2 = 0
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[44])))
	ea = Fn11019(m, D5, i2, i2)
	a = m.M
	if ea == 0 {
		g = as
		h = 9
		goto a
	}
	nd = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[23])))
	D7 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[45])))
	D8 = m.Env.PyDict_SetItem(m, D6, D7, ea)
	a = m.M
	if !(0 <= D8) {
		aI = 9
		aJ = ea
		aK = i2
		goto k
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ne {
		goto bs
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nf
	if nf != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bs:
	i3 = 0
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[46])))
	eb = Fn11019(m, Ea, i3, i3)
	a = m.M
	if eb == 0 {
		g = as
		h = 10
		goto a
	}
	ng = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[23])))
	Ec = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[46])))
	Ed = m.Env.PyDict_SetItem(m, Eb, Ec, eb)
	a = m.M
	if !(0 <= Ed) {
		aI = 10
		aJ = eb
		aK = i3
		goto k
	}
	nh = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < nh {
		goto bt
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ni
	if ni != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bt:
	hH = 0
	Ee = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[47])))
	ec = Fn11019(m, Ef, hH, hH)
	a = m.M
	if ec == 0 {
		g = as
		h = 11
		goto a
	}
	nj = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[23])))
	Eh = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[47])))
	Ei = m.Env.PyDict_SetItem(m, Eg, Eh, ec)
	a = m.M
	if !(0 <= Ei) {
		aI = 11
		aJ = ec
		aK = hH
		goto k
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nk {
		goto bu
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = nl
	if nl != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bu:
	i4 = m.G1
	YC = *(*int64)(unsafe.Add(a, uint32(i4)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = YC
	Ej = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[50])))
	at = Fn11019(m, Ek, b+80, 3)
	a = m.M
	if at == 0 {
		g = as
		h = 12
		goto a
	}
	i5 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[49])))
	nn = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[51])))
	ed = 12
	no = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[48])))
	ee = Fn11020(m, at, no)
	a = m.M
	if ee == 0 {
		aI = ed
		aJ = at
		aK = hH
		goto k
	}
	np = 0
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[23])))
	En = m.Env.PyDict_SetItem(m, Em, no, ee)
	a = m.M
	if En < np {
		lQ = ed
		lR = at
		lS = ee
		lT = np
		goto R
	}
	nq = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < nq {
		goto bv
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = nr
	if nr != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bv:
	ef = Fn11020(m, at, nn)
	a = m.M
	if ef == 0 {
		g3 = ed
		g4 = at
		goto v
	}
	ns = 0
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[23])))
	Eq = m.Env.PyDict_SetItem(m, Ep, nn, ef)
	a = m.M
	if Eq < ns {
		lQ = ed
		lR = at
		lS = ef
		lT = ns
		goto R
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nt {
		goto bw
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nu
	if nu != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bw:
	eg = Fn11020(m, at, nm)
	a = m.M
	if eg == 0 {
		g3 = ed
		g4 = at
		goto v
	}
	nv = 0
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[23])))
	Et = m.Env.PyDict_SetItem(m, Es, nm, eg)
	a = m.M
	if nv <= Et {
		goto fz
	}
	eO = 0
	u = ed
	t = at
	v = eO
	w = eO
	x = eO
	y = eg
	z = nv
	A = eO
	B = eO
	goto c
R:
	g5 = 0
	u = lQ
	t = lR
	v = g5
	w = g5
	x = g5
	y = lS
	z = lT
	A = g5
	B = g5
	goto c
v:
	aI = g3
	aJ = g4
	aK = 0
	goto k
fz:
	nw = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < nw {
		goto bx
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = nx
	if nx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bx:
	ny = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ny {
		goto by
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = nz
	if nz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
by:
	nA = m.G1
	YD = *(*int64)(unsafe.Add(a, uint32(nA)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = YD
	Eu = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[53])))
	a0 = Fn11019(m, Eu, b+80, 2)
	a = m.M
	if a0 == 0 {
		g = as
		h = 14
		goto a
	}
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[54])))
	hI = 14
	nD = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[52])))
	eh = Fn11020(m, a0, nD)
	a = m.M
	if eh == 0 {
		g3 = hI
		g4 = a0
		goto v
	}
	nE = 0
	Ev = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[23])))
	Ex = m.Env.PyDict_SetItem(m, Ew, nD, eh)
	a = m.M
	if Ex < nE {
		lQ = hI
		lR = a0
		lS = eh
		lT = nE
		goto R
	}
	nF = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nF {
		goto bz
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = nG
	if nG != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bz:
	ei = Fn11020(m, a0, nC)
	a = m.M
	if ei == 0 {
		g3 = hI
		g4 = a0
		goto v
	}
	nH = 0
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[23])))
	EA = m.Env.PyDict_SetItem(m, Ez, nC, ei)
	a = m.M
	if !(nH <= EA) {
		eP = 0
		u = hI
		t = a0
		v = eP
		w = eP
		x = eP
		y = ei
		z = nH
		A = eP
		B = eP
		goto c
	}
	nI = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nI {
		goto bA
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nJ
	if nJ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bA:
	nK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nK {
		goto bB
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nL
	if nL != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bB:
	nM = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EB
	EC = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[55])))
	c7 = Fn11019(m, EC, b+80, 1)
	a = m.M
	if c7 == 0 {
		g = 1
		h = 15
		goto a
	}
	nN = 15
	ED = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[44])))
	ej = Fn11020(m, c7, nO)
	a = m.M
	if ej == 0 {
		g3 = nN
		g4 = c7
		goto v
	}
	nP = 0
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[23])))
	EG = m.Env.PyDict_SetItem(m, EF, nO, ej)
	a = m.M
	if !(nP <= EG) {
		eQ = 0
		u = nN
		t = c7
		v = eQ
		w = eQ
		x = eQ
		y = ej
		z = nP
		A = eQ
		B = eQ
		goto c
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < nQ {
		goto bC
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = nR
	if nR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bC:
	nS = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nS {
		goto bD
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = nT
	if nT != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bD:
	i6 = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[23])))
	EI = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[56])))
	EJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[57])))
	EK = m.Env.PyDict_SetItem(m, EH, EI, EJ)
	a = m.M
	if !(0 <= EK) {
		g = 1
		h = 28
		goto a
	}
	EL = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[43])))
	cg = Fn11021(m, EM)
	a = m.M
	if cg == 0 {
		goto bE
	}
	EN = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[58])))
	EO = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(EO)+72))
	if nV == 0 {
		goto fA
	}
	EP = m.T0[nV].(func(*base.Module, int32, int32) int32)(m, cg, nU)
	a = m.M
	c8 = EP
fB:
	if c8 != 0 {
		goto fC
	}
	il = 32
	im = cg
	in = 0
S:
	lL = il
	lM = 0
	lN = im
	lO = in
bF:
	lP = 0
	dR = lL
	dS = lP
	dT = lP
	dU = lM
	dV = lN
	dW = lP
	dX = lO
	goto A
bE:
	g = 1
	h = 32
	goto a
fA:
	EQ = m.Env.PyObject_GetAttr(m, cg, nU)
	a = m.M
	c8 = EQ
	goto fB
fC:
	nW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nW {
		goto bG
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = nX
	if nX != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bG:
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[56])))
	eR = Fn11021(m, ES)
	a = m.M
	if eR != 0 {
		goto fD
	}
	gW = 32
	gX = 0
	gY = c8
C:
	lh = 0
	dY = gW
	dZ = gX
	d0 = gY
	d1 = lh
	d2 = lh
	d3 = lh
	goto B
bH:
	g = 1
	h = 42
	goto a
T:
	g2 = 0
	it = lI
	iu = g2
	iv = g2
	iw = lJ
	ix = g2
	iy = lK
	iz = g2
	iA = g2
	goto fx
bI:
	lI = Cr
	lJ = Cs
	lK = 0
	goto T
bJ:
	g = 1
	h = 47
	goto a
bK:
	Cq = 0
	dR = Cl
	dS = Cq
	dT = Cm
	dU = Cn
	dV = Co
	dW = Cq
	dX = Cp
	goto A
U:
	Cl = lE
	Cm = lF
	Cn = 0
	Co = lG
	Cp = lH
	goto bK
bL:
	g = 1
	h = 48
	goto a
D:
	Ck = 0
	io = ii
	ip = ij
	iq = Ck
	ir = ik
	is = Ck
	goto K
bM:
	lI = 60
	lJ = Ci
	lK = Cj
	goto T
E:
	lD = 0
	u = ie
	t = i
	v = lD
	w = lD
	x = d
	y = ig
	z = ih
	A = f
	B = lD
	goto c
f:
	Ch = 0
	u = Y
	t = Z
	v = Ch
	w = aa
	x = ab
	y = Ch
	z = ac
	A = ad
	B = ae
	goto c
V:
	Cg = 0
	Y = lB
	Z = i
	aa = Cg
	ab = d
	ac = Cg
	ad = f
	ae = lC
	goto f
W:
	lA = 0
	u = lx
	t = i
	v = ly
	w = lA
	x = d
	y = lA
	z = lA
	A = f
	B = lz
	goto c
bN:
	Cf = 0
	u = Cb
	t = i
	v = Cc
	w = Cf
	x = d
	y = Cf
	z = Cd
	A = f
	B = Ce
	goto c
X:
	Cb = 63
	Cc = bv
	Cd = cn
	Ce = lw
	goto bN
bO:
	Y = 73
	Z = i
	aa = cr
	ab = d
	ac = Ca
	ad = f
	ae = cq
	goto f
Y:
	Cb = 84
	Cc = bw
	Cd = ct
	Ce = lv
	goto bN
F:
	Y = 96
	Z = i
	aa = a3
	ab = d
	ac = id
	ad = f
	ae = cv
	goto f
Z:
	B9 = 0
	u = lr
	t = i
	v = ls
	w = B9
	x = d
	y = lt
	z = lu
	A = f
	B = B9
	goto c
w:
	lr = 108
	ls = aL
	lt = g1
	lu = cx
	goto Z
G:
	ie = 122
	ig = a4
	ih = ic
	goto E
aa:
	Y = 143
	Z = i
	aa = bx
	ab = d
	ac = lq
	ad = f
	ae = cA
	goto f
bP:
	lp = 0
	u = B6
	t = i
	v = B7
	w = lp
	x = d
	y = lp
	z = B8
	A = f
	B = lp
	goto c
bQ:
	lr = 153
	ls = cD
	lt = cC
	lu = B5
	goto Z
H:
	Y = 161
	Z = i
	aa = a6
	ab = d
	ac = ib
	ad = f
	ae = cF
	goto f
x:
	B4 = 0
	u = 171
	t = i
	v = ax
	w = B4
	x = d
	y = by
	z = g0
	A = f
	B = B4
	goto c
p:
	lo = 0
	u = bh
	t = bi
	v = bj
	w = lo
	x = bk
	y = lo
	z = bl
	A = bm
	B = lo
	goto c
bR:
	bh = 181
	bi = i
	bj = B3
	bk = d
	bl = cJ
	bm = f
	goto p
l:
	ln = 0
	u = aU
	t = aV
	v = ln
	w = ln
	x = aW
	y = aX
	z = aY
	A = aZ
	B = ln
	goto c
y:
	aU = 188
	aV = i
	aW = d
	aX = aM
	aY = gZ
	aZ = f
	goto l
b:
	Y = n
	Z = o
	aa = p
	ab = q
	ac = r
	ad = s
	ae = 0
	goto f
g:
	n = am
	o = an
	p = ao
	q = ap
	r = 0
	s = aq
	goto b
ab:
	am = lj
	an = lk
	ao = 0
	ap = ll
	aq = lm
	goto g
bS:
	n = BY
	o = BZ
	p = 0
	q = B0
	r = B1
	s = B2
	goto b
h:
	bn = ag
	bo = ah
	bp = 0
	bq = ai
	br = aj
	bs = ak
	bt = al
	goto q
e:
	ag = T
	ah = U
	ai = V
	aj = W
	ak = X
	al = 0
	goto h
bT:
	bh = 218
	bi = I
	bj = s1
	bk = H
	bl = C
	bm = cK
	goto p
bU:
	bn = 222
	bo = I
	bp = BX
	bq = cM
	br = H
	bs = C
	bt = 0
	goto q
bV:
	BW = 0
	bn = BU
	bo = I
	bp = BV
	bq = BW
	br = H
	bs = C
	bt = BW
	goto q
bW:
	li = 0
	u = 226
	t = I
	v = BT
	w = li
	x = H
	y = cN
	z = C
	A = li
	B = li
	goto c
bX:
	g = 1
	h = 231
	goto a
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eR
	ek = Fn11022(m, c8, b+84, -2147483647)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < nY {
		goto bY
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = nZ
	if nZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
bY:
	n0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < n0 {
		goto bZ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = n1
	if n1 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bZ:
	if ek == 0 {
		goto bE
	}
	n2 = 0
	n3 = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[23])))
	EU = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[59])))
	EV = m.Env.PyDict_SetItem(m, ET, EU, ek)
	a = m.M
	if !(n2 <= EV) {
		aI = 32
		aJ = ek
		aK = n2
		goto k
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < n4 {
		goto b0
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = n5
	if n5 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
b0:
	i7 = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[23])))
	EX = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[60])))
	EY = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[61])))
	EZ = m.Env.PyDict_SetItem(m, EW, EX, EY)
	a = m.M
	if !(0 <= EZ) {
		g = 1
		h = 41
		goto a
	}
	E0 = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[43])))
	ch = Fn11021(m, E1)
	a = m.M
	if ch == 0 {
		goto bH
	}
	E2 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[58])))
	E3 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(E3)+72))
	if n7 == 0 {
		goto fE
	}
	E4 = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, ch, n6)
	a = m.M
	c9 = E4
fF:
	if c9 != 0 {
		goto fG
	}
	il = 42
	im = ch
	in = 0
	goto S
fE:
	E5 = m.Env.PyObject_GetAttr(m, ch, n6)
	a = m.M
	c9 = E5
	goto fF
fG:
	n8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < n8 {
		goto b1
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = n9
	if n9 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b1:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[60])))
	eS = Fn11021(m, E7)
	a = m.M
	if eS == 0 {
		Cr = 42
		Cs = c9
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS
	el = Fn11022(m, c9, b+84, -2147483647)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oa {
		goto b2
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = ob
	if ob != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
b2:
	oc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oc {
		goto b3
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = od
	if od != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
b3:
	if el == 0 {
		goto bH
	}
	oe = 0
	of = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[23])))
	E9 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[62])))
	Fa = m.Env.PyDict_SetItem(m, E8, E9, el)
	a = m.M
	if !(oe <= Fa) {
		aI = 42
		aJ = el
		aK = oe
		goto k
	}
	og = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < og {
		goto b4
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = oh
	if oh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
b4:
	i8 = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[23])))
	Fc = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[63])))
	Fd = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[32])))
	Fe = m.Env.PyDict_SetItem(m, Fb, Fc, Fd)
	a = m.M
	if !(0 <= Fe) {
		g = 1
		h = 45
		goto a
	}
	i9 = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[23])))
	Fg = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[64])))
	Fh = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[33])))
	Fi = m.Env.PyDict_SetItem(m, Ff, Fg, Fh)
	a = m.M
	if !(0 <= Fi) {
		g = 1
		h = 46
		goto a
	}
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[43])))
	ci = Fn11021(m, Fk)
	a = m.M
	if ci == 0 {
		goto bJ
	}
	Fl = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[58])))
	Fm = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(Fm)+72))
	if oj == 0 {
		goto fH
	}
	Fn = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, ci, oi)
	a = m.M
	a1 = Fn
fI:
	if a1 != 0 {
		goto fJ
	}
	il = 47
	im = ci
	in = 0
	goto S
fH:
	Fo = m.Env.PyObject_GetAttr(m, ci, oi)
	a = m.M
	a1 = Fo
	goto fI
fJ:
	ok = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ok {
		goto b5
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ol
	if ol != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
b5:
	om = 47
	on = 0
	Fp = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[56])))
	au = Fn11021(m, Fq)
	a = m.M
	if au != 0 {
		goto fK
	}
	or = 0
fL:
	os = 0
	dY = om
	dZ = or
	d0 = a1
	d1 = on
	d2 = os
	d3 = os
	goto B
fM:
	jc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	FG = m.G20
	if jc != FG {
		goto fN
	}
	ot = *(*int32)(unsafe.Add(a, uint32(av)))
	if ot <= 1073741823 {
		goto fO
	}
	a2 = av
ac:
	jf = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FT
	FU = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FU
	FV = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	ow = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	ox = 5
	FW = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	FX = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	oz = 25
	oA = 31
	oB = 2
	oC = 7
	eT = Fn11023(m, b+48, ox, FW+FX+ox, oy<<(uint(oz)%32)>>(uint(oA)%32)+int32(uint32(oy)>>(uint(oB)%32))&oC|(ow<<(uint(oz)%32)>>(uint(oA)%32)+int32(uint32(ow)>>(uint(oB)%32))&oC))
	a = m.M
	if eT != 0 {
		goto fP
	}
	dY = om
	dZ = aG
	d0 = a1
	d1 = on
	d2 = a2
	d3 = 0
	goto B
fK:
	ja = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Fr = m.G20
	if ja != Fr {
		goto fQ
	}
	oo = *(*int32)(unsafe.Add(a, uint32(au)))
	if oo <= 1073741823 {
		goto fR
	}
	aG = au
ad:
	FE = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[60])))
	av = Fn11021(m, FF)
	a = m.M
	if av != 0 {
		goto fM
	}
	or = aG
	goto fL
b6:
	if 1073741823 < jb {
		aG = hK
		goto ad
	}
	oq = jb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oq
	if oq != 0 {
		aG = hK
		goto ad
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aG = hK
	goto ad
fQ:
	Fs = m.G34
	if ja != Fs {
		goto fS
	}
	Ft = m.G34
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+44))
	Fv = m.T0[Fu].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	hJ = Fv
b7:
	if hJ != 0 {
		goto fT
	}
	lE = 47
	lF = a1
	lG = au
	lH = 0
	goto U
fR:
	op = oo + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = op
	jb = op
	hK = au
	goto b6
fS:
	Fw = m.G33
	if ja == Fw {
		Fx = m.G33
		Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+44))
		Fz = m.T0[Fy].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		hJ = Fz
		goto b7
	}
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[28])))
	FC = m.Env.PyObject_Format(m, au, FB)
	a = m.M
	hJ = FC
	goto b7
fT:
	FD = *(*int32)(unsafe.Add(a, uint32(au)))
	jb = FD
	hK = hJ
	goto b6
b8:
	if 1073741823 < je {
		a2 = hM
		goto ac
	}
	ov = je + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ov
	if ov != 0 {
		a2 = hM
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	a2 = hM
	goto ac
fN:
	FH = m.G34
	if jc != FH {
		goto fU
	}
	FI = m.G34
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+44))
	FK = m.T0[FJ].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	hL = FK
b9:
	if hL != 0 {
		goto fV
	}
	jd = 0
	dR = 47
	dS = aG
	dT = a1
	dU = jd
	dV = av
	dW = jd
	dX = jd
	goto A
fO:
	ou = ot + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = ou
	hM = av
	je = ou
	goto b8
fU:
	FL = m.G33
	if jc == FL {
		FM = m.G33
		FN = *(*int32)(unsafe.Add(a, uint32(FM)+44))
		FO = m.T0[FN].(func(*base.Module, int32) int32)(m, av)
		a = m.M
		hL = FO
		goto b9
	}
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[28])))
	FR = m.Env.PyObject_Format(m, av, FQ)
	a = m.M
	hL = FR
	goto b9
fV:
	FS = *(*int32)(unsafe.Add(a, uint32(av)))
	hM = hL
	je = FS
	goto b8
fP:
	oD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oD {
		goto ca
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oE
	if oE != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ca:
	oF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oF {
		goto cb
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oG
	if oG != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eT
	em = Fn11022(m, a1, b+84, -2147483647)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < oH {
		goto cc
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = oI
	if oI != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cc:
	oJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oJ {
		goto cd
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oK
	if oK != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cd:
	if em == 0 {
		goto bJ
	}
	oL = 0
	oM = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[23])))
	FZ = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[68])))
	F0 = m.Env.PyDict_SetItem(m, FY, FZ, em)
	a = m.M
	if !(oL <= F0) {
		aI = 47
		aJ = em
		aK = oL
		goto k
	}
	oN = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < oN {
		goto ce
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = oO
	if oO != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ce:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[42])))
	cj = Fn11021(m, F2)
	a = m.M
	if cj == 0 {
		goto bL
	}
	F3 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[69])))
	F4 = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(F4)+72))
	if oQ == 0 {
		goto fW
	}
	F5 = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, cj, oP)
	a = m.M
	da = F5
fX:
	if da != 0 {
		goto fY
	}
	il = 48
	im = cj
	in = 0
	goto S
fW:
	F6 = m.Env.PyObject_GetAttr(m, cj, oP)
	a = m.M
	da = F6
	goto fX
fY:
	oR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < oR {
		goto cf
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = oS
	if oS != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cf:
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[39])))
	eU = Fn11021(m, F8)
	a = m.M
	if eU == 0 {
		Cr = 48
		Cs = da
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	en = Fn11022(m, da, b+84, -2147483647)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < oT {
		goto cg
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = oU
	if oU != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cg:
	oV = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < oV {
		goto ch
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = oW
	if oW != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ch:
	if en == 0 {
		goto bL
	}
	oX = 0
	oY = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[23])))
	Ga = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[70])))
	Gb = m.Env.PyDict_SetItem(m, F9, Ga, en)
	a = m.M
	if !(oX <= Gb) {
		aI = 48
		aJ = en
		aK = oX
		goto k
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < oZ {
		goto ci
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = o0
	if o0 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
ci:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		g = 1
		h = 51
		goto a
	}
	o1 = 0
	hN = 51
	o2 = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[71])))
	Gd = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[72])))
	Ge = m.Env.PyDict_SetItem(m, aw, Gc, Gd)
	a = m.M
	if Ge < o1 {
		ii = hN
		ij = aw
		ik = o1
		goto D
	}
	o3 = 0
	o4 = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[73])))
	Gg = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[72])))
	Gh = m.Env.PyDict_SetItem(m, aw, Gf, Gg)
	a = m.M
	if Gh < o3 {
		ii = hN
		ij = aw
		ik = o3
		goto D
	}
	o5 = 0
	o6 = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[74])))
	Gj = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[75])))
	Gk = m.Env.PyDict_SetItem(m, aw, Gi, Gj)
	a = m.M
	if Gk < o5 {
		ii = hN
		ij = aw
		ik = o5
		goto D
	}
	o7 = 0
	eV = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[76])))
	Gm = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[77])))
	Gn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[23])))
	Go = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[78])))
	ck = Fn11024(m, eV+800272, o7, Gl, Gm, Gn, Go)
	a = m.M
	if ck == 0 {
		o8 = 0
		io = hN
		ip = aw
		iq = o8
		ir = o7
		is = o8
		goto K
	}
	Gp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = aw
	eW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eW + 1
	if eW == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eW
	if eW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	jg = 0
	o9 = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[23])))
	Gr = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[76])))
	Gs = m.Env.PyDict_SetItem(m, Gq, Gr, ck)
	a = m.M
	if !(jg <= Gs) {
		lI = 51
		lJ = ck
		lK = jg
		goto T
	}
	pa = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pa {
		goto cj
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = pb
	if pb != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cj:
	Gt = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[41])))
	cl = Fn11021(m, Gu)
	a = m.M
	if cl == 0 {
		g = 1
		h = 60
		goto a
	}
	Gv = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[79])))
	Gw = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if pd == 0 {
		goto fZ
	}
	Gx = m.T0[pd].(func(*base.Module, int32, int32) int32)(m, cl, pc)
	a = m.M
	db = Gx
f0:
	if db == 0 {
		Ci = cl
		Cj = jg
		goto bM
	}
	pe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < pe {
		goto ck
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = pf
	if pf != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	jh = 0
	pg = 60
	O = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if O == jh {
		ii = pg
		ij = db
		ik = jh
		goto D
	}
	ph = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ph {
		goto cl
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = pi
	if pi != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cl:
	pj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pj {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = pj + 1
f1:
	f = Fn11025(m, O)
	a = m.M
	if f != 0 {
		goto f2
	}
	eX = 0
	u = pg
	t = O
	v = eX
	w = eX
	x = eX
	y = O
	z = jh
	A = eX
	B = eX
	goto c
fZ:
	Gy = m.Env.PyObject_GetAttr(m, cl, pc)
	a = m.M
	db = Gy
	goto f0
f2:
	pk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pk {
		goto cm
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pl
	if pl != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cm:
	i = Fn11026(m, f)
	a = m.M
	if i == 0 {
		Ci = O
		Cj = f
		goto bM
	}
	hO = 60
	ji = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[80])))
	Gz = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[77])))
	GA = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[81])))
	d = Fn11027(m, i, f, pm, pm, Gz, GA)
	a = m.M
	if d == 0 {
		eY = 0
		u = hO
		t = i
		v = eY
		w = eY
		x = eY
		y = O
		z = eY
		A = f
		B = eY
		goto c
	}
	if f == O {
		goto f3
	}
	pn = 0
	GB = m.G1
	GC = m.Env.PyDict_SetItemString(m, d, GB+76538, O)
	a = m.M
	if GC < pn {
		ie = hO
		ig = O
		ih = pn
		goto E
	}
f3:
	po = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < po {
		goto cn
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pp
	if pp != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cn:
	jj = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[41])))
	cm = Fn11021(m, GE)
	a = m.M
	if cm == 0 {
		lB = 63
		lC = jj
		goto V
	}
	GF = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[82])))
	GG = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(GG)+72))
	if pr == 0 {
		goto f4
	}
	GH = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, cm, pq)
	a = m.M
	cn = GH
f5:
	if cn != 0 {
		goto f6
	}
	lx = 63
	ly = cm
	lz = jj
	goto W
f4:
	GI = m.Env.PyObject_GetAttr(m, cm, pq)
	a = m.M
	cn = GI
	goto f5
f6:
	ps = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ps {
		goto co
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = pt
	if pt != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
co:
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		Y = 63
		Z = i
		aa = 0
		ab = d
		ac = cn
		ad = f
		ae = jj
		goto f
	}
	pu = 0
	pv = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[83])))
	GK = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[84])))
	GL = m.Env.PyDict_SetItem(m, bv, GJ, GK)
	a = m.M
	if GL < pu {
		lw = pu
		goto X
	}
	pw = 0
	px = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[74])))
	GN = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[85])))
	GO = m.Env.PyDict_SetItem(m, bv, GM, GN)
	a = m.M
	if GO < pw {
		lw = pw
		goto X
	}
	jk = 0
	eZ = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[86])))
	GQ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[77])))
	GR = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[23])))
	GS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[87])))
	co = Fn11024(m, eZ+800288, jk, GP, GQ, GR, GS)
	a = m.M
	if co == jk {
		lw = jk
		goto X
	}
	GT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	GU = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(co)+64)) = jl
	py = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < py {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = py + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = bv
	e0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = e0 + 1
	if e0 == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = e0
	if e0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	dc = Fn11022(m, cn, b+84, -2147483647)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pz {
		goto cp
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pA
	if pA != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cp:
	pB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < pB {
		goto cq
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = pC
	if pC != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cq:
	if dc == 0 {
		am = 63
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	GV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	GW = m.G9
	GX = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[89])))
	if GV != GW {
		goto f8
	}
	GY = m.Env.PyDict_SetItem(m, d, pD, dc)
	a = m.M
	pE = GY
f9:
	pF = 0
	if pF <= pE {
		goto ga
	}
	jm = 0
	u = 63
	t = i
	v = jm
	w = jm
	x = d
	y = dc
	z = pF
	A = f
	B = jm
	goto c
f8:
	GZ = m.Env.PyObject_SetItem(m, d, pD, dc)
	a = m.M
	pE = GZ
	goto f9
ga:
	pG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pG {
		goto cr
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pH
	if pH != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cr:
	jn = 0
	G4 = m.G1
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[41])))
	cp = Fn11021(m, G5)
	a = m.M
	if cp == 0 {
		n = 73
		o = i
		p = 0
		q = d
		r = jn
		s = f
		goto b
	}
	Ha = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[82])))
	Hb = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(Hb)+72))
	if pJ == 0 {
		goto gb
	}
	Hc = m.T0[pJ].(func(*base.Module, int32, int32) int32)(m, cp, pI)
	a = m.M
	cq = Hc
gc:
	if cq != 0 {
		goto gd
	}
	n = 73
	o = i
	p = cp
	q = d
	r = jn
	s = f
	goto b
gb:
	Hd = m.Env.PyObject_GetAttr(m, cp, pI)
	a = m.M
	cq = Hd
	goto gc
gd:
	pK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pK {
		goto cs
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pL
	if pL != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cs:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		Y = 73
		Z = i
		aa = 0
		ab = d
		ac = jn
		ad = f
		ae = cq
		goto f
	}
	pM = 0
	pN = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[74])))
	Hf = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[90])))
	Hg = m.Env.PyDict_SetItem(m, cr, He, Hf)
	a = m.M
	if Hg < pM {
		Ca = pM
		goto bO
	}
	jo = 0
	e1 = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[91])))
	Hi = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[77])))
	Hj = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[23])))
	Hk = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[92])))
	dd = Fn11024(m, e1+800304, jo, Hh, Hi, Hj, Hk)
	a = m.M
	if dd == jo {
		Ca = jo
		goto bO
	}
	Hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+76)) = cr
	e2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < e2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = e2 + 1
	if e2 == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = e2
	if e2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	de = Fn11022(m, cq, b+84, -2147483647)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < pO {
		goto ct
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = pP
	if pP != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ct:
	pQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < pQ {
		goto cu
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pR
	if pR != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cu:
	if de == 0 {
		am = 73
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Hn = m.G9
	Ho = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[93])))
	if Hm != Hn {
		goto ge
	}
	Hp = m.Env.PyDict_SetItem(m, d, pS, de)
	a = m.M
	pT = Hp
gf:
	pU = 0
	if pU <= pT {
		goto gg
	}
	jp = 0
	u = 73
	t = i
	v = jp
	w = jp
	x = d
	y = de
	z = pU
	A = f
	B = jp
	goto c
ge:
	Hq = m.Env.PyObject_SetItem(m, d, pS, de)
	a = m.M
	pT = Hq
	goto gf
gg:
	pV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < pV {
		goto cv
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = pW
	if pW != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cv:
	jq = 0
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[41])))
	cs = Fn11021(m, Hs)
	a = m.M
	if cs == 0 {
		lB = 84
		lC = jq
		goto V
	}
	Ht = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[82])))
	Hu = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(Hu)+72))
	if pY == 0 {
		goto gh
	}
	Hv = m.T0[pY].(func(*base.Module, int32, int32) int32)(m, cs, pX)
	a = m.M
	ct = Hv
gi:
	if ct != 0 {
		goto gj
	}
	lx = 84
	ly = cs
	lz = jq
	goto W
gh:
	Hw = m.Env.PyObject_GetAttr(m, cs, pX)
	a = m.M
	ct = Hw
	goto gi
gj:
	pZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < pZ {
		goto cw
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = p0
	if p0 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cw:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		Y = 84
		Z = i
		aa = 0
		ab = d
		ac = ct
		ad = f
		ae = jq
		goto f
	}
	p1 = 0
	p2 = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[94])))
	Hy = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[95])))
	Hz = m.Env.PyDict_SetItem(m, bw, Hx, Hy)
	a = m.M
	if Hz < p1 {
		lv = p1
		goto Y
	}
	p3 = 0
	p4 = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[74])))
	HB = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[85])))
	HC = m.Env.PyDict_SetItem(m, bw, HA, HB)
	a = m.M
	if HC < p3 {
		lv = p3
		goto Y
	}
	jr = 0
	e3 = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[96])))
	HE = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[77])))
	HF = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[23])))
	HG = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[97])))
	df = Fn11024(m, e3+800320, jr, HD, HE, HF, HG)
	a = m.M
	if df == jr {
		lv = jr
		goto Y
	}
	HH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+76)) = bw
	e4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e4 + 1
	if e4 == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e4
	if e4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	dg = Fn11022(m, ct, b+84, -2147483647)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < p5 {
		goto cx
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = p6
	if p6 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cx:
	p7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < p7 {
		goto cy
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = p8
	if p8 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cy:
	if dg == 0 {
		am = 84
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	HI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HJ = m.G9
	HK = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[98])))
	if HI != HJ {
		goto gk
	}
	HL = m.Env.PyDict_SetItem(m, d, p9, dg)
	a = m.M
	qa = HL
gl:
	qb = 0
	if qb <= qa {
		goto gm
	}
	js = 0
	u = 84
	t = i
	v = js
	w = js
	x = d
	y = dg
	z = qb
	A = f
	B = js
	goto c
gk:
	HM = m.Env.PyObject_SetItem(m, d, p9, dg)
	a = m.M
	qa = HM
	goto gl
gm:
	qc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < qc {
		goto cz
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = qd
	if qd != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cz:
	jt = 0
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[41])))
	cu = Fn11021(m, HO)
	a = m.M
	if cu == 0 {
		n = 96
		o = i
		p = 0
		q = d
		r = jt
		s = f
		goto b
	}
	HP = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[82])))
	HQ = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(HQ)+72))
	if qf == 0 {
		goto gn
	}
	HR = m.T0[qf].(func(*base.Module, int32, int32) int32)(m, cu, qe)
	a = m.M
	cv = HR
gp:
	if cv != 0 {
		goto gq
	}
	n = 96
	o = i
	p = cu
	q = d
	r = jt
	s = f
	goto b
gn:
	HS = m.Env.PyObject_GetAttr(m, cu, qe)
	a = m.M
	cv = HS
	goto gp
gq:
	qg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qg {
		goto cA
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qh
	if qh != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cA:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		Y = 96
		Z = i
		aa = 0
		ab = d
		ac = jt
		ad = f
		ae = cv
		goto f
	}
	qi = 0
	qj = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[71])))
	HU = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[72])))
	HV = m.Env.PyDict_SetItem(m, a3, HT, HU)
	a = m.M
	if HV < qi {
		id = qi
		goto F
	}
	qk = 0
	ql = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[73])))
	HX = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[99])))
	HY = m.Env.PyDict_SetItem(m, a3, HW, HX)
	a = m.M
	if HY < qk {
		id = qk
		goto F
	}
	qm = 0
	qn = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[74])))
	H0 = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[85])))
	H1 = m.Env.PyDict_SetItem(m, a3, HZ, H0)
	a = m.M
	if H1 < qm {
		id = qm
		goto F
	}
	ju = 0
	e5 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[100])))
	H3 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[77])))
	H4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[23])))
	H5 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[101])))
	dh = Fn11024(m, e5+800336, ju, H2, H3, H4, H5)
	a = m.M
	if dh == ju {
		id = ju
		goto F
	}
	H6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+76)) = a3
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = e6 + 1
	if e6 == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = e6
	if e6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	di = Fn11022(m, cv, b+84, -2147483647)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < qo {
		goto cB
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = qp
	if qp != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cB:
	qq = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < qq {
		goto cC
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = qr
	if qr != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cC:
	if di == 0 {
		am = 96
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H8 = m.G9
	H9 = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[102])))
	if H7 != H8 {
		goto gr
	}
	Ia = m.Env.PyDict_SetItem(m, d, qs, di)
	a = m.M
	qt = Ia
gs:
	qu = 0
	if qu <= qt {
		goto gt
	}
	jv = 0
	u = 96
	t = i
	v = jv
	w = jv
	x = d
	y = di
	z = qu
	A = f
	B = jv
	goto c
gr:
	Ib = m.Env.PyObject_SetItem(m, d, qs, di)
	a = m.M
	qt = Ib
	goto gs
gt:
	qv = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < qv {
		goto cD
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = qw
	if qw != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cD:
	jw = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[41])))
	cw = Fn11021(m, Id)
	a = m.M
	if cw == 0 {
		lB = 108
		lC = jw
		goto V
	}
	Ie = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[82])))
	If = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(If)+72))
	if qy == 0 {
		goto gu
	}
	Ig = m.T0[qy].(func(*base.Module, int32, int32) int32)(m, cw, qx)
	a = m.M
	cx = Ig
gv:
	if cx != 0 {
		goto gw
	}
	lx = 108
	ly = cw
	lz = jw
	goto W
gu:
	Ih = m.Env.PyObject_GetAttr(m, cw, qx)
	a = m.M
	cx = Ih
	goto gv
gw:
	qz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qz {
		goto cE
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qA
	if qA != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cE:
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		Y = 108
		Z = i
		aa = 0
		ab = d
		ac = cx
		ad = f
		ae = jw
		goto f
	}
	qB = 0
	qC = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[103])))
	Ij = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[72])))
	Ik = m.Env.PyDict_SetItem(m, aL, Ii, Ij)
	a = m.M
	if Ik < qB {
		g1 = qB
		goto w
	}
	qD = 0
	qE = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[94])))
	Im = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[104])))
	In = m.Env.PyDict_SetItem(m, aL, Il, Im)
	a = m.M
	if In < qD {
		g1 = qD
		goto w
	}
	qF = 0
	qG = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[105])))
	Ip = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[84])))
	Iq = m.Env.PyDict_SetItem(m, aL, Io, Ip)
	a = m.M
	if Iq < qF {
		g1 = qF
		goto w
	}
	qH = 0
	qI = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[74])))
	Is = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[85])))
	It = m.Env.PyDict_SetItem(m, aL, Ir, Is)
	a = m.M
	if It < qH {
		g1 = qH
		goto w
	}
	jx = 0
	e7 = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[106])))
	Iv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[77])))
	Iw = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[23])))
	Ix = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[107])))
	cy = Fn11024(m, e7+800352, jx, Iu, Iv, Iw, Ix)
	a = m.M
	if cy == jx {
		g1 = jx
		goto w
	}
	Iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	Iz = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(cy)+64)) = jy
	qJ = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < qJ {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = qJ + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = aL
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e8 + 1
	if e8 == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e8
	if e8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	dj = Fn11022(m, cx, b+84, -2147483647)
	a = m.M
	qK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qK {
		goto cF
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qL
	if qL != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cF:
	qM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qM {
		goto cG
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qN
	if qN != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cG:
	if dj == 0 {
		am = 108
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	IA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IB = m.G9
	IC = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[109])))
	if IA != IB {
		goto gy
	}
	ID = m.Env.PyDict_SetItem(m, d, qO, dj)
	a = m.M
	qP = ID
gz:
	qQ = 0
	if qQ <= qP {
		goto gA
	}
	jz = 0
	u = 108
	t = i
	v = jz
	w = jz
	x = d
	y = dj
	z = qQ
	A = f
	B = jz
	goto c
gy:
	IE = m.Env.PyObject_SetItem(m, d, qO, dj)
	a = m.M
	qP = IE
	goto gz
gA:
	qR = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qR {
		goto cH
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = qS
	if qS != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cH:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		am = 122
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	qT = 0
	qU = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[110])))
	IG = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[90])))
	IH = m.Env.PyDict_SetItem(m, a4, IF, IG)
	a = m.M
	if IH < qT {
		ic = qT
		goto G
	}
	qV = 0
	qW = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[94])))
	IJ = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[104])))
	IK = m.Env.PyDict_SetItem(m, a4, II, IJ)
	a = m.M
	if IK < qV {
		ic = qV
		goto G
	}
	qX = 0
	qY = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[74])))
	IM = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[85])))
	IN = m.Env.PyDict_SetItem(m, a4, IL, IM)
	a = m.M
	if IN < qX {
		ic = qX
		goto G
	}
	jA = 0
	e9 = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[111])))
	IP = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[77])))
	IQ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[23])))
	IR = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[112])))
	a5 = Fn11024(m, e9+800368, jA, IO, IP, IQ, IR)
	a = m.M
	if a5 == jA {
		ic = jA
		goto G
	}
	IS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	IT = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = jB
	qZ = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < qZ {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = qZ + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = a4
	fa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fa {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa + 1
	if fa == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa
	if fa != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ak:
	IU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IV = m.G9
	IW = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[113])))
	if IU != IV {
		goto gC
	}
	IX = m.Env.PyDict_SetItem(m, d, q0, a5)
	a = m.M
	q1 = IX
gD:
	if 0 <= q1 {
		goto gE
	}
	n = 122
	o = i
	p = 0
	q = d
	r = a5
	s = f
	goto b
gC:
	IY = m.Env.PyObject_SetItem(m, d, q0, a5)
	a = m.M
	q1 = IY
	goto gD
gE:
	q2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < q2 {
		goto cI
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = q3
	if q3 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cI:
	jC = 0
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[41])))
	cz = Fn11021(m, I0)
	a = m.M
	if cz == 0 {
		n = 143
		o = i
		p = 0
		q = d
		r = jC
		s = f
		goto b
	}
	I1 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[82])))
	I2 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	q5 = *(*int32)(unsafe.Add(a, uint32(I2)+72))
	if q5 == 0 {
		goto gF
	}
	I3 = m.T0[q5].(func(*base.Module, int32, int32) int32)(m, cz, q4)
	a = m.M
	cA = I3
gG:
	if cA != 0 {
		goto gH
	}
	n = 143
	o = i
	p = cz
	q = d
	r = jC
	s = f
	goto b
gF:
	I4 = m.Env.PyObject_GetAttr(m, cz, q4)
	a = m.M
	cA = I4
	goto gG
gH:
	q6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < q6 {
		goto cJ
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = q7
	if q7 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cJ:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		Y = 143
		Z = i
		aa = 0
		ab = d
		ac = jC
		ad = f
		ae = cA
		goto f
	}
	q8 = 0
	q9 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[103])))
	I6 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[72])))
	I7 = m.Env.PyDict_SetItem(m, bx, I5, I6)
	a = m.M
	if I7 < q8 {
		lq = q8
		goto aa
	}
	ra = 0
	rb = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[74])))
	I9 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[85])))
	Ja = m.Env.PyDict_SetItem(m, bx, I8, I9)
	a = m.M
	if Ja < ra {
		lq = ra
		goto aa
	}
	jD = 0
	fb = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[114])))
	Jc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[77])))
	Jd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[23])))
	Je = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[115])))
	dk = Fn11024(m, fb+800384, jD, Jb, Jc, Jd, Je)
	a = m.M
	if dk == jD {
		lq = jD
		goto aa
	}
	Jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+76)) = bx
	fc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fc {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fc + 1
	if fc == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fc
	if fc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dk
	dl = Fn11022(m, cA, b+84, -2147483647)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < rc {
		goto cK
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = rd
	if rd != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cK:
	re = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < re {
		goto cL
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = rf
	if rf != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cL:
	if dl == 0 {
		am = 143
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Jh = m.G9
	Ji = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[116])))
	if Jg != Jh {
		goto gI
	}
	Jj = m.Env.PyDict_SetItem(m, d, rg, dl)
	a = m.M
	rh = Jj
gJ:
	if 0 <= rh {
		goto gK
	}
	n = 143
	o = i
	p = 0
	q = d
	r = dl
	s = f
	goto b
gI:
	Jk = m.Env.PyObject_SetItem(m, d, rg, dl)
	a = m.M
	rh = Jk
	goto gJ
gK:
	ri = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ri {
		goto cM
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = rj
	if rj != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cM:
	jE = 0
	Jl = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[41])))
	cB = Fn11021(m, Jm)
	a = m.M
	if cB == 0 {
		n = 153
		o = i
		p = 0
		q = d
		r = jE
		s = f
		goto b
	}
	Jn = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[82])))
	Jo = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(Jo)+72))
	if rl == 0 {
		goto gL
	}
	Jp = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, cB, rk)
	a = m.M
	cC = Jp
gM:
	if cC != 0 {
		goto gN
	}
	B6 = 153
	B7 = cB
	B8 = jE
	goto bP
gL:
	Jq = m.Env.PyObject_GetAttr(m, cB, rk)
	a = m.M
	cC = Jq
	goto gM
gN:
	rm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < rm {
		goto cN
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = rn
	if rn != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cN:
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		ie = 153
		ig = cC
		ih = jE
		goto E
	}
	ro = 0
	rp = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[74])))
	Js = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[75])))
	Jt = m.Env.PyDict_SetItem(m, cD, Jr, Js)
	a = m.M
	if Jt < ro {
		B5 = ro
		goto bQ
	}
	jF = 0
	fd = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[117])))
	Jv = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[77])))
	Jw = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[23])))
	Jx = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[118])))
	dm = Fn11024(m, fd+800400, jF, Ju, Jv, Jw, Jx)
	a = m.M
	if dm == jF {
		B5 = jF
		goto bQ
	}
	Jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = cD
	fe = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fe {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fe + 1
	if fe == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fe
	if fe != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm
	dn = Fn11022(m, cC, b+84, -2147483647)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < rq {
		goto cO
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = rr
	if rr != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cO:
	rs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rs {
		goto cP
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rt
	if rt != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cP:
	if dn == 0 {
		am = 153
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	JA = m.G9
	JB = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[119])))
	if Jz != JA {
		goto gO
	}
	JC = m.Env.PyDict_SetItem(m, d, ru, dn)
	a = m.M
	rv = JC
gP:
	if 0 <= rv {
		goto gQ
	}
	n = 153
	o = i
	p = 0
	q = d
	r = dn
	s = f
	goto b
gO:
	JD = m.Env.PyObject_SetItem(m, d, ru, dn)
	a = m.M
	rv = JD
	goto gP
gQ:
	rw = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < rw {
		goto cQ
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = rx
	if rx != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cQ:
	jG = 0
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[41])))
	cE = Fn11021(m, JF)
	a = m.M
	if cE == 0 {
		n = 161
		o = i
		p = 0
		q = d
		r = jG
		s = f
		goto b
	}
	JG = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[82])))
	JH = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(JH)+72))
	if rz == 0 {
		goto gR
	}
	JI = m.T0[rz].(func(*base.Module, int32, int32) int32)(m, cE, ry)
	a = m.M
	cF = JI
gS:
	if cF != 0 {
		goto gT
	}
	n = 161
	o = i
	p = cE
	q = d
	r = jG
	s = f
	goto b
gR:
	JJ = m.Env.PyObject_GetAttr(m, cE, ry)
	a = m.M
	cF = JJ
	goto gS
gT:
	rA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rA {
		goto cR
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rB
	if rB != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cR:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		Y = 161
		Z = i
		aa = 0
		ab = d
		ac = jG
		ad = f
		ae = cF
		goto f
	}
	rC = 0
	rD = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[120])))
	JL = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[121])))
	JM = m.Env.PyDict_SetItem(m, a6, JK, JL)
	a = m.M
	if JM < rC {
		ib = rC
		goto H
	}
	rE = 0
	rF = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[122])))
	JO = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[123])))
	JP = m.Env.PyDict_SetItem(m, a6, JN, JO)
	a = m.M
	if JP < rE {
		ib = rE
		goto H
	}
	rG = 0
	rH = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[74])))
	JR = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[85])))
	JS = m.Env.PyDict_SetItem(m, a6, JQ, JR)
	a = m.M
	if JS < rG {
		ib = rG
		goto H
	}
	jH = 0
	ff = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[124])))
	JU = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[77])))
	JV = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[23])))
	JW = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[125])))
	cG = Fn11024(m, ff+800416, jH, JT, JU, JV, JW)
	a = m.M
	if cG == jH {
		ib = jH
		goto H
	}
	JX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	JY = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(cG)+64)) = jI
	rI = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < rI {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = rI + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(cG)+76)) = a6
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fg {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fg + 1
	if fg == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fg
	if fg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	do = Fn11022(m, cF, b+84, -2147483647)
	a = m.M
	rJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < rJ {
		goto cS
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = rK
	if rK != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cS:
	rL = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rL {
		goto cT
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rM
	if rM != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cT:
	if do == 0 {
		am = 161
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J0 = m.G9
	J1 = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[126])))
	if JZ != J0 {
		goto gV
	}
	J2 = m.Env.PyDict_SetItem(m, d, rN, do)
	a = m.M
	rO = J2
gW:
	if 0 <= rO {
		goto gX
	}
	n = 161
	o = i
	p = 0
	q = d
	r = do
	s = f
	goto b
gV:
	J3 = m.Env.PyObject_SetItem(m, d, rN, do)
	a = m.M
	rO = J3
	goto gW
gX:
	rP = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rP {
		goto cU
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = rQ
	if rQ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cU:
	jJ = 0
	J4 = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[41])))
	cH = Fn11021(m, J5)
	a = m.M
	if cH == 0 {
		n = 171
		o = i
		p = 0
		q = d
		r = jJ
		s = f
		goto b
	}
	J6 = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[82])))
	J7 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(J7)+72))
	if rS == 0 {
		goto gY
	}
	J8 = m.T0[rS].(func(*base.Module, int32, int32) int32)(m, cH, rR)
	a = m.M
	by = J8
gZ:
	if by != 0 {
		goto g0
	}
	B6 = 171
	B7 = cH
	B8 = jJ
	goto bP
gY:
	J9 = m.Env.PyObject_GetAttr(m, cH, rR)
	a = m.M
	by = J9
	goto gZ
g0:
	rT = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rT {
		goto cV
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rU
	if rU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cV:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		ie = 171
		ig = by
		ih = jJ
		goto E
	}
	rV = 0
	rW = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[127])))
	Kb = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[128])))
	Kc = m.Env.PyDict_SetItem(m, ax, Ka, Kb)
	a = m.M
	if !(rV <= Kc) {
		lr = 171
		ls = ax
		lt = by
		lu = rV
		goto Z
	}
	rX = 0
	rY = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[94])))
	Ke = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[104])))
	Kf = m.Env.PyDict_SetItem(m, ax, Kd, Ke)
	a = m.M
	if Kf < rX {
		g0 = rX
		goto x
	}
	rZ = 0
	r0 = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[105])))
	Kh = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[84])))
	Ki = m.Env.PyDict_SetItem(m, ax, Kg, Kh)
	a = m.M
	if Ki < rZ {
		g0 = rZ
		goto x
	}
	r1 = 0
	r2 = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[129])))
	Kk = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[75])))
	Kl = m.Env.PyDict_SetItem(m, ax, Kj, Kk)
	a = m.M
	if Kl < r1 {
		g0 = r1
		goto x
	}
	r3 = 0
	r4 = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[74])))
	Kn = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[85])))
	Ko = m.Env.PyDict_SetItem(m, ax, Km, Kn)
	a = m.M
	if Ko < r3 {
		g0 = r3
		goto x
	}
	jK = 0
	fh = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[130])))
	Kq = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[77])))
	Kr = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[23])))
	Ks = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[131])))
	cI = Fn11024(m, fh+800432, jK, Kp, Kq, Kr, Ks)
	a = m.M
	if cI == jK {
		g0 = jK
		goto x
	}
	Kt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	Ku = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(cI)+64)) = jL
	r5 = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < r5 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = r5 + 1
g1:
	*(*int32)(unsafe.Add(a, uint32(cI)+76)) = ax
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fi + 1
	if fi == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fi
	if fi != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	dp = Fn11022(m, by, b+84, -2147483647)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < r6 {
		goto cW
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = r7
	if r7 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cW:
	r8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < r8 {
		goto cX
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = r9
	if r9 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cX:
	if dp == 0 {
		am = 171
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Kw = m.G9
	Kx = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[133])))
	if Kv != Kw {
		goto g2
	}
	Ky = m.Env.PyDict_SetItem(m, d, sa, dp)
	a = m.M
	sb = Ky
g3:
	if 0 <= sb {
		goto g4
	}
	n = 171
	o = i
	p = 0
	q = d
	r = dp
	s = f
	goto b
g2:
	Kz = m.Env.PyObject_SetItem(m, d, sa, dp)
	a = m.M
	sb = Kz
	goto g3
g4:
	sc = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < sc {
		goto cY
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = sd
	if sd != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cY:
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		am = 181
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	se = 0
	sf = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[74])))
	KB = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[80])))
	KC = m.Env.PyDict_SetItem(m, cJ, KA, KB)
	a = m.M
	if KC < se {
		B3 = se
		goto bR
	}
	jM = 0
	fj = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[134])))
	KE = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[77])))
	KF = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[23])))
	KG = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[135])))
	bz = Fn11024(m, fj+800448, jM, KD, KE, KF, KG)
	a = m.M
	if bz == jM {
		B3 = jM
		goto bR
	}
	KH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = cJ
	fk = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fk {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fk + 1
	if fk == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fk
	if fk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ap:
	KI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	KJ = m.G9
	KK = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[136])))
	if KI != KJ {
		goto g5
	}
	KL = m.Env.PyDict_SetItem(m, d, sg, bz)
	a = m.M
	sh = KL
g6:
	si = 0
	if si <= sh {
		goto g7
	}
	jN = 0
	u = 181
	t = i
	v = jN
	w = jN
	x = d
	y = bz
	z = si
	A = f
	B = jN
	goto c
g5:
	KM = m.Env.PyObject_SetItem(m, d, sg, bz)
	a = m.M
	sh = KM
	goto g6
g7:
	sj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < sj {
		goto cZ
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = sk
	if sk != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cZ:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		am = 188
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	sl = 0
	sm = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[137])))
	KO = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[138])))
	KP = m.Env.PyDict_SetItem(m, aM, KN, KO)
	a = m.M
	if KP < sl {
		gZ = sl
		goto y
	}
	sn = 0
	so = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[139])))
	KR = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[140])))
	KS = m.Env.PyDict_SetItem(m, aM, KQ, KR)
	a = m.M
	if KS < sn {
		gZ = sn
		goto y
	}
	sp = 0
	sq = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[141])))
	KU = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[142])))
	KV = m.Env.PyDict_SetItem(m, aM, KT, KU)
	a = m.M
	if KV < sp {
		gZ = sp
		goto y
	}
	sr = 0
	ss = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[74])))
	KX = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[85])))
	KY = m.Env.PyDict_SetItem(m, aM, KW, KX)
	a = m.M
	if KY < sr {
		gZ = sr
		goto y
	}
	jO = 0
	fl = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[143])))
	K0 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[77])))
	K1 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[23])))
	K2 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[144])))
	bA = Fn11024(m, fl+800464, jO, KZ, K0, K1, K2)
	a = m.M
	if bA == jO {
		gZ = jO
		goto y
	}
	K3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = aM
	fm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fm {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fm + 1
	if fm == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fm
	if fm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aq:
	K4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K5 = m.G9
	K6 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[145])))
	if K4 != K5 {
		goto g8
	}
	K7 = m.Env.PyDict_SetItem(m, d, st, bA)
	a = m.M
	su = K7
g9:
	if 0 <= su {
		goto ha
	}
	n = 188
	o = i
	p = 0
	q = d
	r = bA
	s = f
	goto b
g8:
	K8 = m.Env.PyObject_SetItem(m, d, st, bA)
	a = m.M
	su = K8
	goto g9
ha:
	sv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < sv {
		goto c0
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = sw
	if sw != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c0:
	K9 = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(K9)+uint32(_consts[80])))
	dq = Fn11028(m, i, La, f, d)
	a = m.M
	if dq == 0 {
		lj = hO
		lk = i
		ll = d
		lm = f
		goto ab
	}
	Lb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	sx = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[23])))
	Ld = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[80])))
	Le = m.Env.PyDict_SetItem(m, Lc, Ld, dq)
	a = m.M
	if Le < 0 {
		BY = hO
		BZ = i
		B0 = d
		B1 = dq
		B2 = f
		goto bS
	}
	sy = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < sy {
		goto c1
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sz
	if sz != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
c1:
	sA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sA {
		goto c2
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = sB
	if sB != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c2:
	sC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < sC {
		goto c3
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = sD
	if sD != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c3:
	sE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < sE {
		goto c4
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = sF
	if sF != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c4:
	Lf = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Lf
	P = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if P == 0 {
		g = 1
		h = 199
		goto a
	}
	sG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sG {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = sG + 1
hb:
	H = Fn11025(m, P)
	a = m.M
	if H != 0 {
		goto hc
	}
	jP = 0
	k3 = 199
	k4 = P
	k5 = jP
	k6 = jP
	k7 = P
	k8 = jP
c5:
	k9 = 0
	u = k3
	t = k4
	v = k9
	w = k5
	x = k9
	y = k9
	z = k6
	A = k7
	B = k8
	goto c
c6:
	lE = 234
	lF = BR
	lG = BS
	lH = 0
	goto U
ar:
	bh = 245
	bi = l
	bj = lg
	bk = j
	bl = c
	bm = bB
	goto p
as:
	bn = 268
	bo = l
	bp = lf
	bq = bC
	br = j
	bs = c
	bt = 0
	goto q
at:
	bh = 271
	bi = l
	bj = le
	bk = j
	bl = c
	bm = bE
	goto p
c7:
	bn = 274
	bo = l
	bp = BQ
	bq = cP
	br = j
	bs = c
	bt = 0
	goto q
c8:
	bh = 277
	bi = l
	bj = BP
	bk = j
	bl = c
	bm = cQ
	goto p
c9:
	bn = 280
	bo = l
	bp = BO
	bq = cR
	br = j
	bs = c
	bt = 0
	goto q
I:
	bh = 284
	bi = l
	bj = ia
	bk = j
	bl = c
	bm = a8
	goto p
J:
	bn = 313
	bo = l
	bp = h9
	bq = a9
	br = j
	bs = c
	bt = 0
	goto q
au:
	bh = 351
	bi = l
	bj = ld
	bk = j
	bl = c
	bm = bL
	goto p
da:
	bn = 372
	bo = l
	bp = BN
	bq = cS
	br = j
	bs = c
	bt = 0
	goto q
av:
	bh = 381
	bi = l
	bj = lc
	bk = j
	bl = c
	bm = bO
	goto p
db:
	aU = 420
	aV = l
	aW = j
	aX = vy
	aY = c
	aZ = cU
	goto l
dc:
	aU = 424
	aV = l
	aW = j
	aX = BM
	aY = c
	aZ = cW
	goto l
dd:
	n = 427
	o = l
	p = cX
	q = j
	r = c
	s = BL
	goto b
de:
	aU = 430
	aV = l
	aW = j
	aX = BK
	aY = c
	aZ = cY
	goto l
df:
	g = 1
	h = 434
	goto a
dg:
	io = BI
	ip = F
	iq = G
	ir = k
	is = BJ
	goto K
m:
	BI = aT
	BJ = 0
	goto dg
d:
	n = K
	o = F
	p = G
	q = L
	r = k
	s = N
	goto b
s:
	lb = 0
	u = eI
	t = F
	v = lb
	w = G
	x = eJ
	y = eK
	z = k
	A = lb
	B = lb
	goto c
dh:
	ag = hW
	ah = F
	ai = G
	aj = BH
	ak = k
	al = c0
	goto h
t:
	T = eG
	U = F
	V = G
	W = eH
	X = k
	goto e
di:
	ag = hX
	ah = F
	ai = G
	aj = BG
	ak = k
	al = c1
	goto h
i:
	n = aB
	o = E
	p = 0
	q = aC
	r = D
	s = e
	goto b
aw:
	n = kB
	o = E
	p = b2
	q = la
	r = D
	s = e
	goto b
hc:
	sH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sH {
		goto dj
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sI
	if sI != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dj:
	I = Fn11026(m, H)
	a = m.M
	if I == 0 {
		lE = 199
		lF = H
		lG = P
		lH = 0
		goto U
	}
	hP = 199
	jQ = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[146])))
	Lg = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[77])))
	Lh = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[147])))
	C = Fn11027(m, I, H, sJ, sJ, Lg, Lh)
	a = m.M
	if C == 0 {
		lj = hP
		lk = I
		ll = H
		lm = P
		goto ab
	}
	if H == P {
		goto hd
	}
	sK = 0
	Li = m.G1
	Lj = m.Env.PyDict_SetItemString(m, C, Li+76538, P)
	a = m.M
	if Lj < sK {
		bh = hP
		bi = I
		bj = sK
		bk = H
		bl = C
		bm = P
		goto p
	}
hd:
	sL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sL {
		goto dk
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sM
	if sM != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dk:
	Lk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Ll = m.G9
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[29])))
	sP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[148])))
	if Lk != Ll {
		goto he
	}
	Lm = m.Env.PyDict_SetItem(m, C, sP, sO)
	a = m.M
	sQ = Lm
hf:
	sR = 0
	if sR <= sQ {
		goto hg
	}
	T = 214
	U = I
	V = sR
	W = H
	X = C
	goto e
he:
	Ln = m.Env.PyObject_SetItem(m, C, sP, sO)
	a = m.M
	sQ = Ln
	goto hf
hg:
	Lo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Lp = m.G9
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[30])))
	sU = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[149])))
	if Lo != Lp {
		goto hh
	}
	Lq = m.Env.PyDict_SetItem(m, C, sU, sT)
	a = m.M
	sV = Lq
hi:
	sW = 0
	if sW <= sV {
		goto hj
	}
	T = 215
	U = I
	V = sW
	W = H
	X = C
	goto e
hh:
	Lr = m.Env.PyObject_SetItem(m, C, sU, sT)
	a = m.M
	sV = Lr
	goto hi
hj:
	Ls = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Lt = m.G9
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[31])))
	sZ = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[150])))
	if Ls != Lt {
		goto hk
	}
	Lu = m.Env.PyDict_SetItem(m, C, sZ, sY)
	a = m.M
	s0 = Lu
hl:
	jR = 0
	if jR <= s0 {
		goto hm
	}
	T = 216
	U = I
	V = jR
	W = H
	X = C
	goto e
hk:
	Lv = m.Env.PyObject_SetItem(m, C, sZ, sY)
	a = m.M
	s0 = Lv
	goto hl
hm:
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		T = 218
		U = I
		V = jR
		W = H
		X = C
		goto e
	}
	s1 = 0
	s2 = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[74])))
	Lx = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[146])))
	Ly = m.Env.PyDict_SetItem(m, cK, Lw, Lx)
	a = m.M
	if Ly < s1 {
		goto bT
	}
	fn = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[151])))
	LA = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[77])))
	LB = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[23])))
	LC = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[152])))
	cL = Fn11024(m, fn+800480, 2, Lz, LA, LB, LC)
	a = m.M
	if cL == 0 {
		goto bT
	}
	LD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+76)) = cK
	fo = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fo {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fo + 1
	if fo == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fo
	if fo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ax:
	dr = Fn11029(m, cL)
	a = m.M
	if dr == 0 {
		hQ = 0
		u = 218
		t = I
		v = hQ
		w = hQ
		x = H
		y = cL
		z = C
		A = hQ
		B = hQ
		goto c
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < s3 {
		goto dl
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = s4
	if s4 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
dl:
	LE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	LF = m.G9
	LG = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[153])))
	if LE != LF {
		goto hn
	}
	LH = m.Env.PyDict_SetItem(m, C, s5, dr)
	a = m.M
	s6 = LH
ho:
	if 0 <= s6 {
		goto hp
	}
	n = 218
	o = I
	p = 0
	q = H
	r = C
	s = dr
	goto b
hn:
	LI = m.Env.PyObject_SetItem(m, C, s5, dr)
	a = m.M
	s6 = LI
	goto ho
hp:
	s7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < s7 {
		goto dm
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = s8
	if s8 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dm:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		T = 222
		U = I
		V = 0
		W = H
		X = C
		goto e
	}
	s9 = 0
	ta = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[74])))
	LK = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[75])))
	LL = m.Env.PyDict_SetItem(m, cM, LJ, LK)
	a = m.M
	if LL < s9 {
		BX = s9
		goto bU
	}
	jS = 0
	fp = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[154])))
	LN = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[77])))
	LO = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[23])))
	LP = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[155])))
	ds = Fn11024(m, fp+800496, jS, LM, LN, LO, LP)
	a = m.M
	if ds == jS {
		BX = jS
		goto bU
	}
	LQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+76)) = cM
	fq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fq + 1
	if fq == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fq
	if fq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ay:
	tb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tb
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	dt = Fn11022(m, LS, b+84, -2147483647)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < tc {
		goto dn
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = td
	if td != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
dn:
	if dt == 0 {
		BU = 222
		BV = tb
		goto bV
	}
	LT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	LU = m.G9
	LV = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[157])))
	if LT != LU {
		goto hq
	}
	LW = m.Env.PyDict_SetItem(m, C, te, dt)
	a = m.M
	tf = LW
hr:
	if 0 <= tf {
		goto hs
	}
	n = 222
	o = I
	p = 0
	q = H
	r = C
	s = dt
	goto b
hq:
	LX = m.Env.PyObject_SetItem(m, C, te, dt)
	a = m.M
	tf = LX
	goto hr
hs:
	tg = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < tg {
		goto do
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = th
	if th != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
do:
	cN = m.Env.PyDict_New(m)
	a = m.M
	if cN == 0 {
		T = 226
		U = I
		V = 0
		W = H
		X = C
		goto e
	}
	ti = 0
	tj = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[74])))
	LZ = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[75])))
	L0 = m.Env.PyDict_SetItem(m, cN, LY, LZ)
	a = m.M
	if L0 < ti {
		BT = ti
		goto bW
	}
	jT = 0
	fr = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[158])))
	L5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[77])))
	L7 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[23])))
	Ma = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[159])))
	du = Fn11024(m, fr+800512, jT, L3, L5, L7, Ma)
	a = m.M
	if du == jT {
		BT = jT
		goto bW
	}
	Mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+76)) = cN
	fs = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fs + 1
	if fs == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fs
	if fs != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
az:
	tk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tk
	Mc = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	dv = Fn11022(m, Md, b+84, -2147483647)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < tl {
		goto dp
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = tm
	if tm != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dp:
	if dv == 0 {
		BU = 226
		BV = tk
		goto bV
	}
	Me = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Mf = m.G9
	Mg = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[160])))
	if Me != Mf {
		goto ht
	}
	Mh = m.Env.PyDict_SetItem(m, C, tn, dv)
	a = m.M
	to = Mh
hu:
	if 0 <= to {
		goto hv
	}
	n = 226
	o = I
	p = 0
	q = H
	r = C
	s = dv
	goto b
ht:
	Mi = m.Env.PyObject_SetItem(m, C, tn, dv)
	a = m.M
	to = Mi
	goto hu
hv:
	tp = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < tp {
		goto dq
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = tq
	if tq != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dq:
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[146])))
	dw = Fn11028(m, I, Mk, H, C)
	a = m.M
	if dw == 0 {
		T = hP
		U = I
		V = 0
		W = H
		X = C
		goto e
	}
	Ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	tr = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[23])))
	Mn = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[146])))
	Mo = m.Env.PyDict_SetItem(m, Mm, Mn, dw)
	a = m.M
	if Mo < 0 {
		BY = hP
		BZ = I
		B0 = H
		B1 = C
		B2 = dw
		goto bS
	}
	ts = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ts {
		goto dr
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = tt
	if tt != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
dr:
	tu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tu {
		goto ds
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tv
	if tv != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ds:
	tw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < tw {
		goto dt
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = tx
	if tx != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dt:
	ty = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ty {
		goto du
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = tz
	if tz != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
du:
	Mp = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[146])))
	cO = Fn11021(m, Mq)
	a = m.M
	if cO == 0 {
		goto bX
	}
	Mr = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[153])))
	Ms = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(Ms)+72))
	if tB == 0 {
		goto hw
	}
	Mt = m.T0[tB].(func(*base.Module, int32, int32) int32)(m, cO, tA)
	a = m.M
	eo = Mt
hx:
	if eo != 0 {
		goto hy
	}
	aD = 231
	aE = cO
	aF = 0
	goto o
hw:
	Mu = m.Env.PyObject_GetAttr(m, cO, tA)
	a = m.M
	eo = Mu
	goto hx
hy:
	tC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < tC {
		goto dv
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = tD
	if tD != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dv:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ep = Fn11022(m, eo, b+84, -2147483648)
	a = m.M
	tE = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < tE {
		goto dw
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = tF
	if tF != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
dw:
	if ep == 0 {
		goto bX
	}
	jU = 0
	tG = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[23])))
	Mw = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[161])))
	Mx = m.Env.PyDict_SetItem(m, Mv, Mw, ep)
	a = m.M
	if !(jU <= Mx) {
		gW = 231
		gX = jU
		gY = ep
		goto C
	}
	tH = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tH {
		goto dx
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = tI
	if tI != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
dx:
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[51])))
	dx = Fn11021(m, Mz)
	a = m.M
	if dx == 0 {
		g = 1
		h = 234
		goto a
	}
	MA = m.G1
	YE = *(*int64)(unsafe.Add(a, uint32(MA)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = YE
	eq = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if eq == 0 {
		gW = 234
		gX = jU
		gY = dx
		goto C
	}
	er = Fn11030(m, dx, eq)
	a = m.M
	if er == 0 {
		BR = dx
		BS = eq
		goto c6
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < tJ {
		goto dy
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tK
	if tK != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dy:
	tL = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < tL {
		goto dz
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = tM
	if tM != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = er
	tN = 0
	tO = 234
	Q = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if Q == 0 {
		hR = 0
		bn = tO
		bo = er
		bp = hR
		bq = hR
		br = hR
		bs = tN
		bt = hR
		goto q
	}
	tP = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < tP {
		goto dA
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = tQ
	if tQ != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
dA:
	tR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tR {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = tR + 1
hz:
	j = Fn11025(m, Q)
	a = m.M
	if j == 0 {
		tS = 0
		k3 = tO
		k4 = Q
		k5 = tS
		k6 = tN
		k7 = Q
		k8 = tS
		goto c5
	}
	tT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tT {
		goto dB
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = tU
	if tU != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dB:
	l = Fn11026(m, j)
	a = m.M
	if l == 0 {
		BR = j
		BS = Q
		goto c6
	}
	hS = 234
	jV = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[163])))
	MB = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[77])))
	MC = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[164])))
	c = Fn11027(m, l, j, tV, tV, MB, MC)
	a = m.M
	if c == 0 {
		lj = hS
		lk = l
		ll = j
		lm = Q
		goto ab
	}
	if j == Q {
		goto hA
	}
	tW = 0
	MD = m.G1
	ME = m.Env.PyDict_SetItemString(m, c, MD+76538, Q)
	a = m.M
	if ME < tW {
		bh = hS
		bi = l
		bj = tW
		bk = j
		bl = c
		bm = Q
		goto p
	}
hA:
	tX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tX {
		goto dC
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = tY
	if tY != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dC:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		T = 245
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	tZ = 0
	t0 = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[165])))
	MG = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[166])))
	MH = m.Env.PyDict_SetItem(m, bB, MF, MG)
	a = m.M
	if MH < tZ {
		lg = tZ
		goto ar
	}
	t1 = 0
	t2 = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[74])))
	MJ = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[85])))
	MK = m.Env.PyDict_SetItem(m, bB, MI, MJ)
	a = m.M
	if MK < t1 {
		lg = t1
		goto ar
	}
	jW = 0
	ft = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[167])))
	MM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[77])))
	MN = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[23])))
	MO = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[168])))
	a7 = Fn11024(m, ft+800536, jW, ML, MM, MN, MO)
	a = m.M
	if a7 == jW {
		lg = jW
		goto ar
	}
	MP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	MQ = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = jX
	t3 = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < t3 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = t3 + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = bB
	fu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fu + 1
	if fu == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fu
	if fu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aA:
	MR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	MS = m.G9
	MT = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[169])))
	if MR != MS {
		goto hC
	}
	MU = m.Env.PyDict_SetItem(m, c, t4, a7)
	a = m.M
	t5 = MU
hD:
	t6 = 0
	if t6 <= t5 {
		goto hE
	}
	n = 245
	o = l
	p = a7
	q = j
	r = c
	s = t6
	goto b
hC:
	MV = m.Env.PyObject_SetItem(m, c, t4, a7)
	a = m.M
	t5 = MV
	goto hD
hE:
	t7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < t7 {
		goto dD
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = t8
	if t8 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dD:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		T = 268
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	t9 = 0
	ua = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[170])))
	MX = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[171])))
	MY = m.Env.PyDict_SetItem(m, bC, MW, MX)
	a = m.M
	if MY < t9 {
		lf = t9
		goto as
	}
	ub = 0
	uc = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[74])))
	M0 = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[75])))
	M1 = m.Env.PyDict_SetItem(m, bC, MZ, M0)
	a = m.M
	if M1 < ub {
		lf = ub
		goto as
	}
	jY = 0
	fv = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[172])))
	M3 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[77])))
	M4 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[23])))
	M5 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[173])))
	bD = Fn11024(m, fv+800552, jY, M2, M3, M4, M5)
	a = m.M
	if bD == jY {
		lf = jY
		goto as
	}
	M6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = bC
	fw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fw + 1
	if fw == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fw
	if fw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aB:
	M7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	M8 = m.G9
	M9 = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[174])))
	if M7 != M8 {
		goto hF
	}
	Na = m.Env.PyDict_SetItem(m, c, ud, bD)
	a = m.M
	ue = Na
hG:
	if 0 <= ue {
		goto hH
	}
	n = 268
	o = l
	p = 0
	q = j
	r = c
	s = bD
	goto b
hF:
	Nb = m.Env.PyObject_SetItem(m, c, ud, bD)
	a = m.M
	ue = Nb
	goto hG
hH:
	uf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < uf {
		goto dE
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ug
	if ug != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dE:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		T = 271
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uh = 0
	ui = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[71])))
	Nd = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[72])))
	Ne = m.Env.PyDict_SetItem(m, bE, Nc, Nd)
	a = m.M
	if Ne < uh {
		le = uh
		goto at
	}
	uj = 0
	uk = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[74])))
	Ng = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[72])))
	Nh = m.Env.PyDict_SetItem(m, bE, Nf, Ng)
	a = m.M
	if Nh < uj {
		le = uj
		goto at
	}
	jZ = 0
	fx = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[175])))
	Nj = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[77])))
	Nk = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[23])))
	Nl = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[176])))
	bF = Fn11024(m, fx+800568, jZ, Ni, Nj, Nk, Nl)
	a = m.M
	if bF == jZ {
		le = jZ
		goto at
	}
	Nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = bE
	fy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fy {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fy + 1
	if fy == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fy
	if fy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aC:
	Nn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	No = m.G9
	Np = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[177])))
	if Nn != No {
		goto hI
	}
	Nq = m.Env.PyDict_SetItem(m, c, ul, bF)
	a = m.M
	um = Nq
hJ:
	un = 0
	if un <= um {
		goto hK
	}
	n = 271
	o = l
	p = bF
	q = j
	r = c
	s = un
	goto b
hI:
	Nr = m.Env.PyObject_SetItem(m, c, ul, bF)
	a = m.M
	um = Nr
	goto hJ
hK:
	uo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uo {
		goto dF
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = up
	if up != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dF:
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		T = 274
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uq = 0
	ur = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[74])))
	Nt = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[178])))
	Nu = m.Env.PyDict_SetItem(m, cP, Ns, Nt)
	a = m.M
	if Nu < uq {
		BQ = uq
		goto c7
	}
	j0 = 0
	fz = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[179])))
	Nw = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[77])))
	Nx = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[23])))
	Ny = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[180])))
	bG = Fn11024(m, fz+800584, j0, Nv, Nw, Nx, Ny)
	a = m.M
	if bG == j0 {
		BQ = j0
		goto c7
	}
	Nz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = cP
	fA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fA + 1
	if fA == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fA
	if fA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aD:
	NA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NB = m.G9
	NC = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[181])))
	if NA != NB {
		goto hL
	}
	ND = m.Env.PyDict_SetItem(m, c, us, bG)
	a = m.M
	ut = ND
hM:
	if 0 <= ut {
		goto hN
	}
	n = 274
	o = l
	p = 0
	q = j
	r = c
	s = bG
	goto b
hL:
	NE = m.Env.PyObject_SetItem(m, c, us, bG)
	a = m.M
	ut = NE
	goto hM
hN:
	uu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < uu {
		goto dG
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = uv
	if uv != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dG:
	cQ = m.Env.PyDict_New(m)
	a = m.M
	if cQ == 0 {
		T = 277
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uw = 0
	ux = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[74])))
	NG = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[182])))
	NH = m.Env.PyDict_SetItem(m, cQ, NF, NG)
	a = m.M
	if NH < uw {
		BP = uw
		goto c8
	}
	j1 = 0
	fB = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[183])))
	NJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[77])))
	NK = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[23])))
	NL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[184])))
	bH = Fn11024(m, fB+800600, j1, NI, NJ, NK, NL)
	a = m.M
	if bH == j1 {
		BP = j1
		goto c8
	}
	NM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = cQ
	fC = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fC {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fC + 1
	if fC == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fC
	if fC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aE:
	NN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NO = m.G9
	NP = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[185])))
	if NN != NO {
		goto hO
	}
	NQ = m.Env.PyDict_SetItem(m, c, uy, bH)
	a = m.M
	uz = NQ
hP:
	uA = 0
	if uA <= uz {
		goto hQ
	}
	n = 277
	o = l
	p = bH
	q = j
	r = c
	s = uA
	goto b
hO:
	NR = m.Env.PyObject_SetItem(m, c, uy, bH)
	a = m.M
	uz = NR
	goto hP
hQ:
	uB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uB {
		goto dH
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = uC
	if uC != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dH:
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR == 0 {
		T = 280
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uD = 0
	uE = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[74])))
	NT = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[72])))
	NU = m.Env.PyDict_SetItem(m, cR, NS, NT)
	a = m.M
	if NU < uD {
		BO = uD
		goto c9
	}
	j2 = 0
	fD = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[186])))
	NW = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[77])))
	NX = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[23])))
	NY = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[187])))
	bI = Fn11024(m, fD+800616, j2, NV, NW, NX, NY)
	a = m.M
	if bI == j2 {
		BO = j2
		goto c9
	}
	NZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = cR
	fE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fE + 1
	if fE == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fE
	if fE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aF:
	N0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N1 = m.G9
	N2 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[188])))
	if N0 != N1 {
		goto hR
	}
	N3 = m.Env.PyDict_SetItem(m, c, uF, bI)
	a = m.M
	uG = N3
hS:
	if 0 <= uG {
		goto hT
	}
	n = 280
	o = l
	p = 0
	q = j
	r = c
	s = bI
	goto b
hR:
	N4 = m.Env.PyObject_SetItem(m, c, uF, bI)
	a = m.M
	uG = N4
	goto hS
hT:
	uH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < uH {
		goto dI
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = uI
	if uI != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dI:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		uJ = 0
		ag = 284
		ah = l
		ai = uJ
		aj = j
		ak = c
		al = uJ
		goto h
	}
	uK = 0
	uL = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[71])))
	N6 = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[72])))
	N7 = m.Env.PyDict_SetItem(m, a8, N5, N6)
	a = m.M
	if N7 < uK {
		ia = uK
		goto I
	}
	uM = 0
	uN = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[73])))
	N9 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[72])))
	Oa = m.Env.PyDict_SetItem(m, a8, N8, N9)
	a = m.M
	if Oa < uM {
		ia = uM
		goto I
	}
	uO = 0
	uP = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[74])))
	Oc = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[163])))
	Od = m.Env.PyDict_SetItem(m, a8, Ob, Oc)
	a = m.M
	if Od < uO {
		ia = uO
		goto I
	}
	j3 = 0
	fF = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[189])))
	Of = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[77])))
	Og = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[23])))
	Oh = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[190])))
	bJ = Fn11024(m, fF+800632, j3, Oe, Of, Og, Oh)
	a = m.M
	if bJ == j3 {
		ia = j3
		goto I
	}
	Oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = a8
	fG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fG + 1
	if fG == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fG
	if fG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aG:
	Oj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ok = m.G9
	Ol = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[191])))
	if Oj != Ok {
		goto hU
	}
	Om = m.Env.PyDict_SetItem(m, c, uQ, bJ)
	a = m.M
	uR = Om
hV:
	uS = 0
	if uS <= uR {
		goto hW
	}
	n = 284
	o = l
	p = bJ
	q = j
	r = c
	s = uS
	goto b
hU:
	On = m.Env.PyObject_SetItem(m, c, uQ, bJ)
	a = m.M
	uR = On
	goto hV
hW:
	uT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < uT {
		goto dJ
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uU
	if uU != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dJ:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		uV = 0
		ag = 313
		ah = l
		ai = uV
		aj = j
		ak = c
		al = uV
		goto h
	}
	uW = 0
	uX = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[71])))
	Op = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[72])))
	Oq = m.Env.PyDict_SetItem(m, a9, Oo, Op)
	a = m.M
	if Oq < uW {
		h9 = uW
		goto J
	}
	uY = 0
	uZ = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[73])))
	Os = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[72])))
	Ot = m.Env.PyDict_SetItem(m, a9, Or, Os)
	a = m.M
	if Ot < uY {
		h9 = uY
		goto J
	}
	u0 = 0
	u1 = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[74])))
	Ov = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[163])))
	Ow = m.Env.PyDict_SetItem(m, a9, Ou, Ov)
	a = m.M
	if Ow < u0 {
		h9 = u0
		goto J
	}
	j4 = 0
	fH = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[192])))
	Oy = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[77])))
	Oz = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[23])))
	OA = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[193])))
	bK = Fn11024(m, fH+800648, j4, Ox, Oy, Oz, OA)
	a = m.M
	if bK == j4 {
		h9 = j4
		goto J
	}
	OB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = a9
	fI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fI + 1
	if fI == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aH:
	OC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OD = m.G9
	OE = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(OE)+uint32(_consts[194])))
	if OC != OD {
		goto hX
	}
	OF = m.Env.PyDict_SetItem(m, c, u2, bK)
	a = m.M
	u3 = OF
hY:
	if 0 <= u3 {
		goto hZ
	}
	n = 313
	o = l
	p = 0
	q = j
	r = c
	s = bK
	goto b
hX:
	OG = m.Env.PyObject_SetItem(m, c, u2, bK)
	a = m.M
	u3 = OG
	goto hY
hZ:
	u4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < u4 {
		goto dK
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = u5
	if u5 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dK:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		u6 = 0
		ag = 351
		ah = l
		ai = u6
		aj = j
		ak = c
		al = u6
		goto h
	}
	u7 = 0
	u8 = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[71])))
	OI = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[72])))
	OJ = m.Env.PyDict_SetItem(m, bL, OH, OI)
	a = m.M
	if OJ < u7 {
		ld = u7
		goto au
	}
	u9 = 0
	va = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[74])))
	OL = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[163])))
	OM = m.Env.PyDict_SetItem(m, bL, OK, OL)
	a = m.M
	if OM < u9 {
		ld = u9
		goto au
	}
	j5 = 0
	fJ = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[195])))
	OO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[77])))
	OP = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[23])))
	OQ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[196])))
	bM = Fn11024(m, fJ+800664, j5, ON, OO, OP, OQ)
	a = m.M
	if bM == j5 {
		ld = j5
		goto au
	}
	OR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = bL
	fK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fK + 1
	if fK == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fK
	if fK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aI:
	OS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OT = m.G9
	OU = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[197])))
	if OS != OT {
		goto h0
	}
	OV = m.Env.PyDict_SetItem(m, c, vb, bM)
	a = m.M
	vc = OV
h1:
	vd = 0
	if vd <= vc {
		goto h2
	}
	n = 351
	o = l
	p = bM
	q = j
	r = c
	s = vd
	goto b
h0:
	OW = m.Env.PyObject_SetItem(m, c, vb, bM)
	a = m.M
	vc = OW
	goto h1
h2:
	ve = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ve {
		goto dL
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = vf
	if vf != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dL:
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		vg = 0
		ag = 372
		ah = l
		ai = vg
		aj = j
		ak = c
		al = vg
		goto h
	}
	vh = 0
	vi = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[74])))
	OY = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[72])))
	OZ = m.Env.PyDict_SetItem(m, cS, OX, OY)
	a = m.M
	if OZ < vh {
		BN = vh
		goto da
	}
	j6 = 0
	fL = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[198])))
	O1 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[77])))
	O2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[23])))
	O3 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[199])))
	bN = Fn11024(m, fL+800680, j6, O0, O1, O2, O3)
	a = m.M
	if bN == j6 {
		BN = j6
		goto da
	}
	O4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = cS
	fM = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fM + 1
	if fM == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fM
	if fM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aJ:
	O5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O6 = m.G9
	O7 = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[200])))
	if O5 != O6 {
		goto h3
	}
	O8 = m.Env.PyDict_SetItem(m, c, vj, bN)
	a = m.M
	vk = O8
h4:
	if 0 <= vk {
		goto h5
	}
	n = 372
	o = l
	p = 0
	q = j
	r = c
	s = bN
	goto b
h3:
	O9 = m.Env.PyObject_SetItem(m, c, vj, bN)
	a = m.M
	vk = O9
	goto h4
h5:
	vl = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < vl {
		goto dM
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = vm
	if vm != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dM:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		vn = 0
		ag = 381
		ah = l
		ai = vn
		aj = j
		ak = c
		al = vn
		goto h
	}
	vo = 0
	vp = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[201])))
	Pb = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[202])))
	Pc = m.Env.PyDict_SetItem(m, bO, Pa, Pb)
	a = m.M
	if Pc < vo {
		lc = vo
		goto av
	}
	j7 = 0
	vq = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[74])))
	Pe = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[163])))
	Pf = m.Env.PyDict_SetItem(m, bO, Pd, Pe)
	a = m.M
	if Pf < j7 {
		lc = j7
		goto av
	}
	fN = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[203])))
	Ph = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[77])))
	Pi = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[23])))
	Pj = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[204])))
	cT = Fn11024(m, fN+800696, 2, Pg, Ph, Pi, Pj)
	a = m.M
	if cT == 0 {
		lc = j7
		goto av
	}
	Pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = bO
	fO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fO + 1
	if fO == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aK:
	dy = Fn11029(m, cT)
	a = m.M
	if dy == 0 {
		ag = 381
		ah = l
		ai = cT
		aj = j
		ak = c
		al = 0
		goto h
	}
	vr = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < vr {
		goto dN
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = vs
	if vs != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dN:
	Pl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pm = m.G9
	Pn = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[205])))
	if Pl != Pm {
		goto h6
	}
	Po = m.Env.PyDict_SetItem(m, c, vt, dy)
	a = m.M
	vu = Po
h7:
	if 0 <= vu {
		goto h8
	}
	n = 381
	o = l
	p = 0
	q = j
	r = c
	s = dy
	goto b
h6:
	Pp = m.Env.PyObject_SetItem(m, c, vt, dy)
	a = m.M
	vu = Pp
	goto h7
h8:
	vv = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < vv {
		goto dO
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = vw
	if vw != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dO:
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		vx = 0
		ag = 420
		ah = l
		ai = vx
		aj = j
		ak = c
		al = vx
		goto h
	}
	vy = 0
	vz = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[74])))
	Pr = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[163])))
	Ps = m.Env.PyDict_SetItem(m, cU, Pq, Pr)
	a = m.M
	if Ps < vy {
		goto db
	}
	fP = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[206])))
	Pu = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[77])))
	Pv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[23])))
	Pw = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[207])))
	cV = Fn11024(m, fP+800712, 2, Pt, Pu, Pv, Pw)
	a = m.M
	if cV == 0 {
		goto db
	}
	Px = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+76)) = cU
	fQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fQ + 1
	if fQ == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fQ
	if fQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aL:
	dz = Fn11029(m, cV)
	a = m.M
	if dz == 0 {
		ag = 420
		ah = l
		ai = cV
		aj = j
		ak = c
		al = 0
		goto h
	}
	vA = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < vA {
		goto dP
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = vB
	if vB != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dP:
	Py = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pz = m.G9
	PA = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[153])))
	if Py != Pz {
		goto h9
	}
	PB = m.Env.PyDict_SetItem(m, c, vC, dz)
	a = m.M
	vD = PB
ia:
	if 0 <= vD {
		goto ib
	}
	n = 420
	o = l
	p = 0
	q = j
	r = c
	s = dz
	goto b
h9:
	PC = m.Env.PyObject_SetItem(m, c, vC, dz)
	a = m.M
	vD = PC
	goto ia
ib:
	vE = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < vE {
		goto dQ
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = vF
	if vF != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
dQ:
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW == 0 {
		vG = 0
		ag = 424
		ah = l
		ai = vG
		aj = j
		ak = c
		al = vG
		goto h
	}
	vH = 0
	vI = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[74])))
	PE = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[208])))
	PF = m.Env.PyDict_SetItem(m, cW, PD, PE)
	a = m.M
	if PF < vH {
		BM = vH
		goto dc
	}
	j8 = 0
	fR = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[209])))
	PH = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[77])))
	PI = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[23])))
	PJ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[210])))
	bP = Fn11024(m, fR+800728, j8, PG, PH, PI, PJ)
	a = m.M
	if bP == j8 {
		BM = j8
		goto dc
	}
	PK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = cW
	fS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS + 1
	if fS == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS
	if fS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aM:
	PL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PM = m.G9
	PN = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[211])))
	if PL != PM {
		goto ic
	}
	PO = m.Env.PyDict_SetItem(m, c, vJ, bP)
	a = m.M
	vK = PO
id:
	vL = 0
	if vL <= vK {
		goto ie
	}
	n = 424
	o = l
	p = bP
	q = j
	r = c
	s = vL
	goto b
ic:
	PP = m.Env.PyObject_SetItem(m, c, vJ, bP)
	a = m.M
	vK = PP
	goto id
ie:
	vM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < vM {
		goto dR
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = vN
	if vN != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dR:
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		vO = 0
		ag = 427
		ah = l
		ai = vO
		aj = j
		ak = c
		al = vO
		goto h
	}
	vP = 0
	vQ = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[74])))
	PR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[212])))
	PS = m.Env.PyDict_SetItem(m, cX, PQ, PR)
	a = m.M
	if PS < vP {
		BL = vP
		goto dd
	}
	j9 = 0
	fT = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[213])))
	PU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[77])))
	PV = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[23])))
	PW = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[214])))
	bQ = Fn11024(m, fT+800744, j9, PT, PU, PV, PW)
	a = m.M
	if bQ == j9 {
		BL = j9
		goto dd
	}
	PX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = cX
	fU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fU + 1
	if fU == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aN:
	PY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PZ = m.G9
	P0 = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[215])))
	if PY != PZ {
		goto ig
	}
	P1 = m.Env.PyDict_SetItem(m, c, vR, bQ)
	a = m.M
	vS = P1
ih:
	if 0 <= vS {
		goto ii
	}
	hT = 0
	u = 427
	t = l
	v = hT
	w = hT
	x = j
	y = hT
	z = c
	A = bQ
	B = hT
	goto c
ig:
	P2 = m.Env.PyObject_SetItem(m, c, vR, bQ)
	a = m.M
	vS = P2
	goto ih
ii:
	vT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < vT {
		goto dS
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = vU
	if vU != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dS:
	cY = m.Env.PyDict_New(m)
	a = m.M
	if cY == 0 {
		vV = 0
		ag = 430
		ah = l
		ai = vV
		aj = j
		ak = c
		al = vV
		goto h
	}
	vW = 0
	vX = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[74])))
	P4 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[216])))
	P5 = m.Env.PyDict_SetItem(m, cY, P3, P4)
	a = m.M
	if P5 < vW {
		BK = vW
		goto de
	}
	ka = 0
	fV = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[217])))
	P7 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[77])))
	P8 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[23])))
	P9 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[218])))
	bR = Fn11024(m, fV+800760, ka, P6, P7, P8, P9)
	a = m.M
	if bR == ka {
		BK = ka
		goto de
	}
	Qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = cY
	fW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fW + 1
	if fW == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fW
	if fW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aO:
	Qb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qc = m.G9
	Qd = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[219])))
	if Qb != Qc {
		goto ij
	}
	Qe = m.Env.PyDict_SetItem(m, c, vY, bR)
	a = m.M
	vZ = Qe
ik:
	v0 = 0
	if v0 <= vZ {
		goto il
	}
	n = 430
	o = l
	p = bR
	q = j
	r = c
	s = v0
	goto b
ij:
	Qf = m.Env.PyObject_SetItem(m, c, vY, bR)
	a = m.M
	vZ = Qf
	goto ik
il:
	v1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < v1 {
		goto dT
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = v2
	if v2 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dT:
	Qg = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[163])))
	dA = Fn11028(m, l, Qh, j, c)
	a = m.M
	if dA == 0 {
		v3 = 0
		ag = hS
		ah = l
		ai = v3
		aj = j
		ak = c
		al = v3
		goto h
	}
	Qi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	v4 = 0
	v5 = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[23])))
	Qk = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[163])))
	Ql = m.Env.PyDict_SetItem(m, Qj, Qk, dA)
	a = m.M
	if !(v4 <= Ql) {
		n = hS
		o = l
		p = dA
		q = j
		r = c
		s = v4
		goto b
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < v6 {
		goto dU
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = v7
	if v7 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
dU:
	v8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v8 {
		goto dV
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v9
	if v9 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dV:
	wa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < wa {
		goto dW
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = wb
	if wb != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
dW:
	wc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < wc {
		goto dX
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = wd
	if wd != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dX:
	Qm = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[163])))
	cZ = Fn11021(m, Qn)
	a = m.M
	if cZ == 0 {
		goto df
	}
	Qo = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[153])))
	Qp = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	wf = *(*int32)(unsafe.Add(a, uint32(Qp)+72))
	if wf == 0 {
		goto im
	}
	Qq = m.T0[wf].(func(*base.Module, int32, int32) int32)(m, cZ, we)
	a = m.M
	es = Qq
in:
	if es != 0 {
		goto io
	}
	aD = 434
	aE = cZ
	aF = 0
	goto o
im:
	Qr = m.Env.PyObject_GetAttr(m, cZ, we)
	a = m.M
	es = Qr
	goto in
io:
	wg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < wg {
		goto dY
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = wh
	if wh != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dY:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	et = Fn11022(m, es, b+84, -2147483648)
	a = m.M
	wi = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < wi {
		goto dZ
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = wj
	if wj != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
dZ:
	if et == 0 {
		goto df
	}
	wk = 0
	wl = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[23])))
	Qt = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[220])))
	Qu = m.Env.PyDict_SetItem(m, Qs, Qt, et)
	a = m.M
	if !(wk <= Qu) {
		gW = 434
		gX = wk
		gY = et
		goto C
	}
	wm = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < wm {
		goto d0
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = wn
	if wn != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
d0:
	kb = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[23])))
	Qw = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[221])))
	Qx = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[35])))
	Qy = m.Env.PyDict_SetItem(m, Qv, Qw, Qx)
	a = m.M
	if !(0 <= Qy) {
		g = 1
		h = 435
		goto a
	}
	kc = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[23])))
	QA = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[222])))
	QB = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[34])))
	QC = m.Env.PyDict_SetItem(m, Qz, QA, QB)
	a = m.M
	if !(0 <= QC) {
		g = 1
		h = 436
		goto a
	}
	wo = m.G43
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wo
	wp = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wo
	wq = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = QD
	QE = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QE
	eu = m.Env.PyTuple_FromArray(m, b+80, int32(6))
	a = m.M
	if eu == 0 {
		g = 1
		h = 439
		goto a
	}
	wr = 0
	QF = m.G31
	ev = Fn11030(m, QF, eu)
	a = m.M
	if ev == 0 {
		gW = 439
		gX = wr
		gY = eu
		goto C
	}
	ws = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ws {
		goto d1
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = wt
	if wt != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	R = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if R == 0 {
		iB = 439
		iC = ev
		goto fy
	}
	wu = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < wu {
		goto d2
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = wv
	if wv != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
d2:
	ww = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ww {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ww + 1
ip:
	F = Fn11025(m, R)
	a = m.M
	if F == 0 {
		wx = 0
		dY = 439
		dZ = wr
		d0 = R
		d1 = wx
		d2 = wx
		d3 = R
		goto B
	}
	wy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < wy {
		goto d3
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = wz
	if wz != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
d3:
	wA = 0
	G = Fn11026(m, F)
	a = m.M
	if G == 0 {
		am = 439
		an = F
		ao = 0
		ap = R
		aq = wA
		goto g
	}
	kd = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[90])))
	QG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[77])))
	QH = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[223])))
	k = Fn11027(m, G, F, wB, wB, QG, QH)
	a = m.M
	if k == 0 {
		am = 439
		an = F
		ao = G
		ap = R
		aq = wA
		goto g
	}
	if F == R {
		goto iq
	}
	wC = 0
	QI = m.G1
	QJ = m.Env.PyDict_SetItemString(m, k, QI+76538, R)
	a = m.M
	if !(wC <= QJ) {
		n = 439
		o = F
		p = G
		q = R
		r = k
		s = wC
		goto b
	}
iq:
	wD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < wD {
		goto d4
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = wE
	if wE != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
d4:
	ba = 453
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		aT = ba
		goto m
	}
	wF = 0
	wG = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[224])))
	QL = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[182])))
	QM = m.Env.PyDict_SetItem(m, J, QK, QL)
	a = m.M
	if QM < wF {
		K = ba
		L = J
		N = wF
		goto d
	}
	wH = 0
	wI = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[225])))
	QO = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[182])))
	QP = m.Env.PyDict_SetItem(m, J, QN, QO)
	a = m.M
	if QP < wH {
		K = ba
		L = J
		N = wH
		goto d
	}
	wJ = 0
	wK = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[226])))
	QR = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[75])))
	QS = m.Env.PyDict_SetItem(m, J, QQ, QR)
	a = m.M
	if QS < wJ {
		K = ba
		L = J
		N = wJ
		goto d
	}
	wL = 0
	wM = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[227])))
	QU = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[228])))
	QV = m.Env.PyDict_SetItem(m, J, QT, QU)
	a = m.M
	if QV < wL {
		K = ba
		L = J
		N = wL
		goto d
	}
	wN = 0
	wO = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[229])))
	QX = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[230])))
	QY = m.Env.PyDict_SetItem(m, J, QW, QX)
	a = m.M
	if QY < wN {
		K = ba
		L = J
		N = wN
		goto d
	}
	ke = 0
	wP = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[74])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[90])))
	Q1 = m.Env.PyDict_SetItem(m, J, QZ, Q0)
	a = m.M
	if Q1 < ke {
		eI = ba
		eJ = J
		eK = ke
		goto s
	}
	fX = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[231])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[77])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[23])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[232])))
	af = Fn11024(m, fX+800776, 1, Q2, Q3, Q4, Q5)
	a = m.M
	if af == 0 {
		eI = ba
		eJ = J
		eK = ke
		goto s
	}
	Q6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	hU = 0
	Q7 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[233])))
	wQ = m.Env.PyObject_CallObject(m, Q8, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = wQ
	if wQ == 0 {
		Y = ba
		Z = F
		aa = G
		ab = J
		ac = k
		ad = af
		ae = hU
		goto f
	}
	Q9 = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[161])))
	wR = Fn11021(m, Ra)
	a = m.M
	if wR == 0 {
		Y = 458
		Z = F
		aa = G
		ab = J
		ac = k
		ad = af
		ae = hU
		goto f
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(Rb)+8)) = wR
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[220])))
	wS = Fn11021(m, Rd)
	a = m.M
	if wS == 0 {
		Y = 459
		Z = F
		aa = G
		ab = J
		ac = k
		ad = af
		ae = hU
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = J
	Re = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(Re)+12)) = wS
	Rf = m.G2
	*(*int32)(unsafe.Add(a, uint32(af)+72)) = Rf + 6070
	fY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fY {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fY + 1
	if fY == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fY
	if fY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	wT = 0
	Rg = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[234])))
	Ri = Fn11032(m, k, Rh, af)
	a = m.M
	if !(wT <= Ri) {
		n = ba
		o = F
		p = G
		q = wT
		r = k
		s = af
		goto b
	}
	wU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < wU {
		goto d5
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = wV
	if wV != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d5:
	hV = 475
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		aT = hV
		goto m
	}
	wW = 0
	wX = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[74])))
	Rk = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[235])))
	Rl = m.Env.PyDict_SetItem(m, bS, Rj, Rk)
	a = m.M
	if Rl < wW {
		K = hV
		L = wW
		N = bS
		goto d
	}
	kf = 0
	fZ = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[236])))
	Rn = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[77])))
	Ro = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[23])))
	Rp = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[237])))
	bT = Fn11024(m, fZ+800792, kf, Rm, Rn, Ro, Rp)
	a = m.M
	if bT == kf {
		K = hV
		L = kf
		N = bS
		goto d
	}
	Rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = bS
	f0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < f0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = f0 + 1
	if f0 == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aQ:
	Rr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Rs = m.G9
	Rt = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[238])))
	if Rr != Rs {
		goto ir
	}
	Ru = m.Env.PyDict_SetItem(m, k, wY, bT)
	a = m.M
	wZ = Ru
is:
	w0 = 0
	if w0 <= wZ {
		goto it
	}
	kg = 0
	u = hV
	t = F
	v = kg
	w = G
	x = bT
	y = kg
	z = k
	A = w0
	B = kg
	goto c
ir:
	Rv = m.Env.PyObject_SetItem(m, k, wY, bT)
	a = m.M
	wZ = Rv
	goto is
it:
	w1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < w1 {
		goto d6
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = w2
	if w2 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d6:
	hW = 486
	c0 = m.Env.PyDict_New(m)
	a = m.M
	if c0 == 0 {
		aT = hW
		goto m
	}
	w3 = 0
	w4 = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[74])))
	Rx = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[182])))
	Ry = m.Env.PyDict_SetItem(m, c0, Rw, Rx)
	a = m.M
	if Ry < w3 {
		BH = w3
		goto dh
	}
	kh = 0
	f1 = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[239])))
	RA = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[77])))
	RB = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[23])))
	RC = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[240])))
	dB = Fn11024(m, f1+800808, kh, Rz, RA, RB, RC)
	a = m.M
	if dB == kh {
		BH = kh
		goto dh
	}
	RD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = c0
	f2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f2 + 1
	if f2 == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f2
	if f2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aR:
	w5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w5
	RE = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	dC = Fn11022(m, RF, b+84, -2147483647)
	a = m.M
	w6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < w6 {
		goto d7
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = w7
	if w7 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
d7:
	if dC == 0 {
		eG = hW
		eH = w5
		goto t
	}
	RG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	RH = m.G9
	RI = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[224])))
	if RG != RH {
		goto iu
	}
	RJ = m.Env.PyDict_SetItem(m, k, w8, dC)
	a = m.M
	w9 = RJ
iv:
	xa = 0
	if xa <= w9 {
		goto iw
	}
	ki = 0
	u = hW
	t = F
	v = ki
	w = G
	x = dC
	y = ki
	z = k
	A = xa
	B = ki
	goto c
iu:
	RK = m.Env.PyObject_SetItem(m, k, w8, dC)
	a = m.M
	w9 = RK
	goto iv
iw:
	xb = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < xb {
		goto d8
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = xc
	if xc != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
d8:
	f3 = 490
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		aT = f3
		goto m
	}
	xd = 0
	xe = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[74])))
	RM = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[182])))
	RN = m.Env.PyDict_SetItem(m, bU, RL, RM)
	a = m.M
	if RN < xd {
		K = f3
		L = xd
		N = bU
		goto d
	}
	kj = 0
	f4 = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[241])))
	RP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[77])))
	RQ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[23])))
	RR = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[242])))
	dD = Fn11024(m, f4+800824, kj, RO, RP, RQ, RR)
	a = m.M
	if dD == kj {
		K = f3
		L = kj
		N = bU
		goto d
	}
	RS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+76)) = bU
	f5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f5 + 1
	if f5 == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f5
	if f5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aS:
	xf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xf
	RT = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	dE = Fn11022(m, RU, b+84, -2147483647)
	a = m.M
	xg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < xg {
		goto d9
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = xh
	if xh != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
d9:
	if dE == 0 {
		eG = f3
		eH = xf
		goto t
	}
	RV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	RW = m.G9
	RX = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[225])))
	if RV != RW {
		goto ix
	}
	RY = m.Env.PyDict_SetItem(m, k, xi, dE)
	a = m.M
	xj = RY
iy:
	xk = 0
	if xk <= xj {
		goto iz
	}
	kk = 0
	u = f3
	t = F
	v = kk
	w = G
	x = dE
	y = kk
	z = k
	A = xk
	B = kk
	goto c
ix:
	RZ = m.Env.PyObject_SetItem(m, k, xi, dE)
	a = m.M
	xj = RZ
	goto iy
iz:
	xl = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < xl {
		goto ea
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = xm
	if xm != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ea:
	f6 = 494
	bV = m.Env.PyDict_New(m)
	a = m.M
	if bV == 0 {
		aT = f6
		goto m
	}
	xn = 0
	xo = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[74])))
	R1 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[75])))
	R2 = m.Env.PyDict_SetItem(m, bV, R0, R1)
	a = m.M
	if R2 < xn {
		eI = f6
		eJ = xn
		eK = bV
		goto s
	}
	kl = 0
	f7 = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[243])))
	R4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[77])))
	R5 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[23])))
	R6 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[244])))
	dF = Fn11024(m, f7+800840, kl, R3, R4, R5, R6)
	a = m.M
	if dF == kl {
		eI = f6
		eJ = kl
		eK = bV
		goto s
	}
	R7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+76)) = bV
	f8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f8 + 1
	if f8 == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aT:
	xp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xp
	R8 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dF
	dG = Fn11022(m, R9, b+84, -2147483647)
	a = m.M
	xq = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < xq {
		goto eb
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = xr
	if xr != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
eb:
	if dG == 0 {
		eG = f6
		eH = xp
		goto t
	}
	Sa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Sb = m.G9
	Sc = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[226])))
	if Sa != Sb {
		goto iA
	}
	Sd = m.Env.PyDict_SetItem(m, k, xs, dG)
	a = m.M
	xt = Sd
iB:
	xu = 0
	if xu <= xt {
		goto iC
	}
	km = 0
	u = f6
	t = F
	v = km
	w = G
	x = dG
	y = km
	z = k
	A = xu
	B = km
	goto c
iA:
	Se = m.Env.PyObject_SetItem(m, k, xs, dG)
	a = m.M
	xt = Se
	goto iB
iC:
	xv = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < xv {
		goto ec
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = xw
	if xw != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
ec:
	hX = 498
	c1 = m.Env.PyDict_New(m)
	a = m.M
	if c1 == 0 {
		aT = hX
		goto m
	}
	xx = 0
	xy = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[74])))
	Sg = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[146])))
	Sh = m.Env.PyDict_SetItem(m, c1, Sf, Sg)
	a = m.M
	if Sh < xx {
		BG = xx
		goto di
	}
	kn = 0
	f9 = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[245])))
	Sj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[77])))
	Sk = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[23])))
	Sl = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[246])))
	dH = Fn11024(m, f9+800856, kn, Si, Sj, Sk, Sl)
	a = m.M
	if dH == kn {
		BG = kn
		goto di
	}
	Sm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+76)) = c1
	ga = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ga {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ga + 1
	if ga == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ga
	if ga != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aU:
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xz
	Sn = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH
	dI = Fn11022(m, So, b+84, -2147483647)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < xA {
		goto ed
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = xB
	if xB != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ed:
	if dI == 0 {
		eG = hX
		eH = xz
		goto t
	}
	Sp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Sq = m.G9
	Sr = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[227])))
	if Sp != Sq {
		goto iD
	}
	Ss = m.Env.PyDict_SetItem(m, k, xC, dI)
	a = m.M
	xD = Ss
iE:
	xE = 0
	if xE <= xD {
		goto iF
	}
	ko = 0
	u = hX
	t = F
	v = ko
	w = G
	x = dI
	y = ko
	z = k
	A = xE
	B = ko
	goto c
iD:
	St = m.Env.PyObject_SetItem(m, k, xC, dI)
	a = m.M
	xD = St
	goto iE
iF:
	xF = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < xF {
		goto ee
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = xG
	if xG != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ee:
	gb = 502
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		aT = gb
		goto m
	}
	xH = 0
	xI = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[74])))
	Sv = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[163])))
	Sw = m.Env.PyDict_SetItem(m, bW, Su, Sv)
	a = m.M
	if Sw < xH {
		K = gb
		L = xH
		N = bW
		goto d
	}
	kp = 0
	gc = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[247])))
	Sy = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[77])))
	Sz = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[23])))
	SA = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[248])))
	dJ = Fn11024(m, gc+800872, kp, Sx, Sy, Sz, SA)
	a = m.M
	if dJ == kp {
		K = gb
		L = kp
		N = bW
		goto d
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+76)) = bW
	gd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gd {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gd + 1
	if gd == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gd
	if gd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aV:
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xJ
	SC = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
	dK = Fn11022(m, SD, b+84, -2147483647)
	a = m.M
	xK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < xK {
		goto ef
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = xL
	if xL != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
ef:
	if dK == 0 {
		eG = gb
		eH = xJ
		goto t
	}
	SE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	SF = m.G9
	SG = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[229])))
	if SE != SF {
		goto iG
	}
	SH = m.Env.PyDict_SetItem(m, k, xM, dK)
	a = m.M
	xN = SH
iH:
	xO = 0
	if xO <= xN {
		goto iI
	}
	kq = 0
	u = gb
	t = F
	v = kq
	w = G
	x = dK
	y = kq
	z = k
	A = xO
	B = kq
	goto c
iG:
	SI = m.Env.PyObject_SetItem(m, k, xM, dK)
	a = m.M
	xN = SI
	goto iH
iI:
	xP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < xP {
		goto eg
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = xQ
	if xQ != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
eg:
	ge = 506
	bX = m.Env.PyDict_New(m)
	a = m.M
	if bX == 0 {
		aT = ge
		goto m
	}
	xR = 0
	xS = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[74])))
	SK = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[75])))
	SL = m.Env.PyDict_SetItem(m, bX, SJ, SK)
	a = m.M
	if SL < xR {
		eI = ge
		eJ = xR
		eK = bX
		goto s
	}
	kr = 0
	gf = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[249])))
	SN = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[77])))
	SO = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[23])))
	SP = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[250])))
	dL = Fn11024(m, gf+800888, kr, SM, SN, SO, SP)
	a = m.M
	if dL == kr {
		eI = ge
		eJ = kr
		eK = bX
		goto s
	}
	SQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = bX
	gg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gg {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg + 1
	if gg == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg
	if gg != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aW:
	xT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xT
	SR = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dL
	dM = Fn11022(m, SS, b+84, -2147483647)
	a = m.M
	xU = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < xU {
		goto eh
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = xV
	if xV != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
eh:
	if dM == 0 {
		eG = ge
		eH = xT
		goto t
	}
	ST = *(*int32)(unsafe.Add(a, uint32(k)+4))
	SU = m.G9
	SV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[251])))
	if ST != SU {
		goto iJ
	}
	SW = m.Env.PyDict_SetItem(m, k, xW, dM)
	a = m.M
	xX = SW
iK:
	xY = 0
	if xY <= xX {
		goto iL
	}
	ks = 0
	u = ge
	t = F
	v = ks
	w = G
	x = dM
	y = ks
	z = k
	A = xY
	B = ks
	goto c
iJ:
	SX = m.Env.PyObject_SetItem(m, k, xW, dM)
	a = m.M
	xX = SX
	goto iK
iL:
	xZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < xZ {
		goto ei
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = x0
	if x0 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ei:
	gh = 510
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		aT = gh
		goto m
	}
	x1 = 0
	x2 = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[252])))
	SZ = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[72])))
	S0 = m.Env.PyDict_SetItem(m, aN, SY, SZ)
	a = m.M
	if S0 < x1 {
		K = gh
		L = aN
		N = x1
		goto d
	}
	x3 = 0
	x4 = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[74])))
	S2 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[85])))
	S3 = m.Env.PyDict_SetItem(m, aN, S1, S2)
	a = m.M
	if S3 < x3 {
		K = gh
		L = aN
		N = x3
		goto d
	}
	kt = 0
	gi = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[253])))
	S5 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[77])))
	S6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[23])))
	S7 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[254])))
	bY = Fn11024(m, gi+800904, kt, S4, S5, S6, S7)
	a = m.M
	if bY == kt {
		K = gh
		L = aN
		N = kt
		goto d
	}
	S8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = aN
	gj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj + 1
	if gj == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj
	if gj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aX:
	S9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Ta = m.G9
	Tb = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[255])))
	if S9 != Ta {
		goto iM
	}
	Tc = m.Env.PyDict_SetItem(m, k, x5, bY)
	a = m.M
	x6 = Tc
iN:
	x7 = 0
	if x7 <= x6 {
		goto iO
	}
	ku = 0
	u = gh
	t = F
	v = ku
	w = G
	x = x7
	y = ku
	z = k
	A = bY
	B = ku
	goto c
iM:
	Td = m.Env.PyObject_SetItem(m, k, x5, bY)
	a = m.M
	x6 = Td
	goto iN
iO:
	x8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < x8 {
		goto ej
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = x9
	if x9 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ej:
	gk = 513
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		aT = gk
		goto m
	}
	ya = 0
	yb = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[252])))
	Tf = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[72])))
	Tg = m.Env.PyDict_SetItem(m, aO, Te, Tf)
	a = m.M
	if Tg < ya {
		K = gk
		L = ya
		N = aO
		goto d
	}
	yc = 0
	yd = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[74])))
	Ti = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[85])))
	Tj = m.Env.PyDict_SetItem(m, aO, Th, Ti)
	a = m.M
	if Tj < yc {
		K = gk
		L = yc
		N = aO
		goto d
	}
	kv = 0
	gl = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[256])))
	Tl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[77])))
	Tm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[23])))
	Tn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[257])))
	bZ = Fn11024(m, gl+800920, kv, Tk, Tl, Tm, Tn)
	a = m.M
	if bZ == kv {
		K = gk
		L = kv
		N = aO
		goto d
	}
	To = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aO
	gm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm + 1
	if gm == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm
	if gm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aY:
	Tp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Tq = m.G9
	Tr = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[258])))
	if Tp != Tq {
		goto iP
	}
	Ts = m.Env.PyDict_SetItem(m, k, ye, bZ)
	a = m.M
	yf = Ts
iQ:
	yg = 0
	if yg <= yf {
		goto iR
	}
	kw = 0
	u = gk
	t = F
	v = kw
	w = G
	x = bZ
	y = kw
	z = k
	A = yg
	B = kw
	goto c
iP:
	Tt = m.Env.PyObject_SetItem(m, k, ye, bZ)
	a = m.M
	yf = Tt
	goto iQ
iR:
	yh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < yh {
		goto ek
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = yi
	if yi != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ek:
	hY = 519
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		aT = hY
		goto m
	}
	yj = 0
	yk = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[74])))
	Tv = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[72])))
	Tw = m.Env.PyDict_SetItem(m, b0, Tu, Tv)
	a = m.M
	if Tw < yj {
		K = hY
		L = b0
		N = yj
		goto d
	}
	kx = 0
	gn = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[259])))
	Ty = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[77])))
	Tz = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[23])))
	TA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[260])))
	b1 = Fn11024(m, gn+800936, kx, Tx, Ty, Tz, TA)
	a = m.M
	if b1 == kx {
		K = hY
		L = b0
		N = kx
		goto d
	}
	TB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = b0
	gp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gp + 1
	if gp == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gp
	if gp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aZ:
	TC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	TD = m.G9
	TE = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[188])))
	if TC != TD {
		goto iS
	}
	TF = m.Env.PyDict_SetItem(m, k, yl, b1)
	a = m.M
	ym = TF
iT:
	yn = 0
	if yn <= ym {
		goto iU
	}
	ky = 0
	u = hY
	t = F
	v = ky
	w = G
	x = yn
	y = ky
	z = k
	A = b1
	B = ky
	goto c
iS:
	TG = m.Env.PyObject_SetItem(m, k, yl, b1)
	a = m.M
	ym = TG
	goto iT
iU:
	yo = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < yo {
		goto el
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = yp
	if yp != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
el:
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[90])))
	dN = Fn11028(m, G, TI, F, k)
	a = m.M
	if dN == 0 {
		BI = 439
		BJ = 0
		goto dg
	}
	TJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	yq = 0
	yr = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[23])))
	TL = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[90])))
	TM = m.Env.PyDict_SetItem(m, TK, TL, dN)
	a = m.M
	if !(yq <= TM) {
		n = 439
		o = F
		p = G
		q = yq
		r = k
		s = dN
		goto b
	}
	ys = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ys {
		goto em
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = yt
	if yt != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
em:
	yu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < yu {
		goto en
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = yv
	if yv != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
en:
	yw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yw {
		goto eo
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yx
	if yx != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
eo:
	yy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < yy {
		goto ep
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = yz
	if yz != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ep:
	TN = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[80])))
	ew = Fn11021(m, TO)
	a = m.M
	if ew == 0 {
		g = 1
		h = 523
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ew
	hZ = 0
	yA = 523
	S = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if S == 0 {
		yB = 0
		T = yA
		U = ew
		V = yB
		W = hZ
		X = yB
		goto e
	}
	yC = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < yC {
		goto eq
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = yD
	if yD != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
eq:
	yE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < yE {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = yE + 1
iV:
	D = Fn11025(m, S)
	a = m.M
	if D == 0 {
		T = yA
		U = S
		V = S
		W = hZ
		X = 0
		goto e
	}
	yF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < yF {
		goto er
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = yG
	if yG != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
er:
	E = Fn11026(m, D)
	a = m.M
	if E == 0 {
		aD = 523
		aE = D
		aF = S
		goto o
	}
	kz = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[261])))
	TP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[77])))
	TQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[262])))
	e = Fn11027(m, E, D, yH, yH, TP, TQ)
	a = m.M
	if e == 0 {
		T = 523
		U = E
		V = S
		W = hZ
		X = D
		goto e
	}
	if D == S {
		goto iW
	}
	yI = 0
	TR = m.G1
	TS = m.Env.PyDict_SetItemString(m, e, TR+76538, S)
	a = m.M
	if !(yI <= TS) {
		kA = 0
		u = 523
		t = E
		v = kA
		w = S
		x = kA
		y = yI
		z = D
		A = e
		B = kA
		goto c
	}
iW:
	yJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < yJ {
		goto es
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = yK
	if yK != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
es:
	kB = 529
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		aB = kB
		aC = hZ
		goto i
	}
	yL = 0
	yM = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[110])))
	TU = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[90])))
	TV = m.Env.PyDict_SetItem(m, b2, TT, TU)
	a = m.M
	if TV < yL {
		la = yL
		goto aw
	}
	yN = 0
	yO = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[74])))
	TX = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[85])))
	TY = m.Env.PyDict_SetItem(m, b2, TW, TX)
	a = m.M
	if TY < yN {
		la = yN
		goto aw
	}
	kC = 0
	gq = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[263])))
	T1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[77])))
	T2 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[23])))
	T3 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[264])))
	b3 = Fn11024(m, gq+800952, kC, TZ, T1, T2, T3)
	a = m.M
	if b3 == kC {
		la = kC
		goto aw
	}
	T4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = b2
	gr = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gr + 1
	if gr == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a0:
	T5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T6 = m.G9
	T7 = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[169])))
	if T5 != T6 {
		goto iX
	}
	T8 = m.Env.PyDict_SetItem(m, e, yP, b3)
	a = m.M
	yQ = T8
iY:
	if 0 <= yQ {
		goto iZ
	}
	h0 = 0
	u = kB
	t = E
	v = h0
	w = h0
	x = b3
	y = h0
	z = D
	A = e
	B = h0
	goto c
iX:
	T9 = m.Env.PyObject_SetItem(m, e, yP, b3)
	a = m.M
	yQ = T9
	goto iY
iZ:
	yR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < yR {
		goto et
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = yS
	if yS != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
et:
	h1 = 532
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		aS = h1
		goto n
	}
	yT = 0
	yU = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[74])))
	Ub = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[90])))
	Uc = m.Env.PyDict_SetItem(m, b4, Ua, Ub)
	a = m.M
	if Uc < yT {
		aU = h1
		aV = E
		aW = b4
		aX = yT
		aY = D
		aZ = e
		goto l
	}
	kD = 0
	gs = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[265])))
	Ue = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[77])))
	Uf = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[23])))
	Ug = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[266])))
	b5 = Fn11024(m, gs+800968, kD, Ud, Ue, Uf, Ug)
	a = m.M
	if b5 == kD {
		aU = h1
		aV = E
		aW = b4
		aX = kD
		aY = D
		aZ = e
		goto l
	}
	Uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = b4
	gt = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gt + 1
	if gt == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gt
	if gt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
a1:
	Ui = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Uj = m.G9
	Uk = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[93])))
	if Ui != Uj {
		goto i0
	}
	Ul = m.Env.PyDict_SetItem(m, e, yV, b5)
	a = m.M
	yW = Ul
i1:
	yX = 0
	if yX <= yW {
		goto i2
	}
	n = h1
	o = E
	p = b5
	q = yX
	r = D
	s = e
	goto b
eu:
	k3 = BE
	k4 = E
	k5 = 0
	k6 = D
	k7 = e
	k8 = BF
	goto c5
n:
	BE = aS
	BF = 0
	goto eu
i0:
	Um = m.Env.PyObject_SetItem(m, e, yV, b5)
	a = m.M
	yW = Um
	goto i1
i2:
	yY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < yY {
		goto ev
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = yZ
	if yZ != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ev:
	kE = 535
	c2 = m.Env.PyDict_New(m)
	a = m.M
	if c2 == 0 {
		aS = kE
		goto n
	}
	y0 = 0
	y1 = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[74])))
	Uo = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[75])))
	Up = m.Env.PyDict_SetItem(m, c2, Un, Uo)
	a = m.M
	if Up < y0 {
		BD = y0
		goto ew
	}
	kF = 0
	gu = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[267])))
	Ur = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[77])))
	Us = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[23])))
	Ut = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[268])))
	b6 = Fn11024(m, gu+800984, kF, Uq, Ur, Us, Ut)
	a = m.M
	if b6 == kF {
		BD = kF
		goto ew
	}
	Uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = c2
	gv = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gv + 1
	if gv == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gv
	if gv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a2:
	Uv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Uw = m.G9
	Ux = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[119])))
	if Uv != Uw {
		goto i3
	}
	Uy = m.Env.PyDict_SetItem(m, e, y2, b6)
	a = m.M
	y3 = Uy
i4:
	if 0 <= y3 {
		goto i5
	}
	h2 = 0
	u = kE
	t = E
	v = h2
	w = h2
	x = b6
	y = h2
	z = D
	A = e
	B = h2
	goto c
ew:
	n = kE
	o = E
	p = c2
	q = BD
	r = D
	s = e
	goto b
i3:
	Uz = m.Env.PyObject_SetItem(m, e, y2, b6)
	a = m.M
	y3 = Uz
	goto i4
i5:
	y4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < y4 {
		goto ex
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = y5
	if y5 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ex:
	gw = 538
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		aS = gw
		goto n
	}
	y6 = 0
	y7 = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[83])))
	UB = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[84])))
	UC = m.Env.PyDict_SetItem(m, aP, UA, UB)
	a = m.M
	if UC < y6 {
		aU = gw
		aV = E
		aW = aP
		aX = y6
		aY = D
		aZ = e
		goto l
	}
	y8 = 0
	y9 = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[74])))
	UE = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[85])))
	UF = m.Env.PyDict_SetItem(m, aP, UD, UE)
	a = m.M
	if UF < y8 {
		aU = gw
		aV = E
		aW = aP
		aX = y8
		aY = D
		aZ = e
		goto l
	}
	kG = 0
	gx = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[269])))
	UH = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[77])))
	UI = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[23])))
	UJ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[270])))
	bb = Fn11024(m, gx+801000, kG, UG, UH, UI, UJ)
	a = m.M
	if bb == kG {
		aU = gw
		aV = E
		aW = aP
		aX = kG
		aY = D
		aZ = e
		goto l
	}
	UK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	UL = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = kH
	za = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < za {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = za + 1
i6:
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aP
	gy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gy {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy + 1
	if gy == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy
	if gy != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a3:
	UM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	UN = m.G9
	UO = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[89])))
	if UM != UN {
		goto i7
	}
	UP = m.Env.PyDict_SetItem(m, e, zb, bb)
	a = m.M
	zc = UP
i8:
	zd = 0
	if zd <= zc {
		goto i9
	}
	n = gw
	o = E
	p = bb
	q = zd
	r = D
	s = e
	goto b
i7:
	UQ = m.Env.PyObject_SetItem(m, e, zb, bb)
	a = m.M
	zc = UQ
	goto i8
i9:
	ze = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ze {
		goto ey
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = zf
	if zf != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ey:
	kI = 541
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		aS = kI
		goto n
	}
	zg = 0
	zh = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[94])))
	US = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[95])))
	UT = m.Env.PyDict_SetItem(m, b7, UR, US)
	a = m.M
	if UT < zg {
		k2 = zg
		goto a4
	}
	zi = 0
	zj = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[74])))
	UV = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[85])))
	UW = m.Env.PyDict_SetItem(m, b7, UU, UV)
	a = m.M
	if UW < zi {
		k2 = zi
		goto a4
	}
	kJ = 0
	gz = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[271])))
	UY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[77])))
	UZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[23])))
	U0 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[272])))
	b8 = Fn11024(m, gz+801016, kJ, UX, UY, UZ, U0)
	a = m.M
	if b8 == kJ {
		k2 = kJ
		goto a4
	}
	U1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = b7
	gA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gA + 1
	if gA == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a5:
	U2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U3 = m.G9
	U4 = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[98])))
	if U2 != U3 {
		goto ja
	}
	U5 = m.Env.PyDict_SetItem(m, e, zk, b8)
	a = m.M
	zl = U5
jb:
	if 0 <= zl {
		goto jc
	}
	h3 = 0
	u = kI
	t = E
	v = h3
	w = h3
	x = b8
	y = h3
	z = D
	A = e
	B = h3
	goto c
a4:
	n = kI
	o = E
	p = b7
	q = k2
	r = D
	s = e
	goto b
ja:
	U6 = m.Env.PyObject_SetItem(m, e, zk, b8)
	a = m.M
	zl = U6
	goto jb
jc:
	zm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < zm {
		goto ez
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = zn
	if zn != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ez:
	ex = 544
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		aS = ex
		goto n
	}
	zo = 0
	zp = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[71])))
	U8 = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[72])))
	U9 = m.Env.PyDict_SetItem(m, ay, U7, U8)
	a = m.M
	if U9 < zo {
		aU = ex
		aV = E
		aW = ay
		aX = zo
		aY = D
		aZ = e
		goto l
	}
	zq = 0
	zr = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[73])))
	Vb = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[99])))
	Vc = m.Env.PyDict_SetItem(m, ay, Va, Vb)
	a = m.M
	if Vc < zq {
		aU = ex
		aV = E
		aW = ay
		aX = zq
		aY = D
		aZ = e
		goto l
	}
	zs = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[74])))
	Ve = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[85])))
	Vf = m.Env.PyDict_SetItem(m, ay, Vd, Ve)
	a = m.M
	if Vf < 0 {
		aB = ex
		aC = ay
		goto i
	}
	gB = m.G1
	zt = 0
	Vg = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[273])))
	Vh = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[77])))
	Vi = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[23])))
	Vj = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[274])))
	b9 = Fn11024(m, gB+801032, zt, Vg, Vh, Vi, Vj)
	a = m.M
	if b9 == zt {
		aB = ex
		aC = ay
		goto i
	}
	Vk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = ay
	gC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gC {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gC + 1
	if gC == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gC
	if gC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	Vl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Vm = m.G9
	Vn = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[102])))
	if Vl != Vm {
		goto jd
	}
	Vo = m.Env.PyDict_SetItem(m, e, zu, b9)
	a = m.M
	zv = Vo
je:
	zw = 0
	if zw <= zv {
		goto jf
	}
	n = ex
	o = E
	p = b9
	q = zw
	r = D
	s = e
	goto b
jd:
	Vp = m.Env.PyObject_SetItem(m, e, zu, b9)
	a = m.M
	zv = Vp
	goto je
jf:
	zx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < zx {
		goto eA
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = zy
	if zy != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
eA:
	kK = 547
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		aS = kK
		goto n
	}
	zz = 0
	zA = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[103])))
	Vr = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[72])))
	Vs = m.Env.PyDict_SetItem(m, aQ, Vq, Vr)
	a = m.M
	if Vs < zz {
		gV = zz
		goto z
	}
	zB = 0
	zC = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[94])))
	Vu = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[104])))
	Vv = m.Env.PyDict_SetItem(m, aQ, Vt, Vu)
	a = m.M
	if Vv < zB {
		gV = zB
		goto z
	}
	zD = 0
	zE = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[105])))
	Vx = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[84])))
	Vy = m.Env.PyDict_SetItem(m, aQ, Vw, Vx)
	a = m.M
	if Vy < zD {
		gV = zD
		goto z
	}
	zF = 0
	zG = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[74])))
	VA = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[85])))
	VB = m.Env.PyDict_SetItem(m, aQ, Vz, VA)
	a = m.M
	if VB < zF {
		gV = zF
		goto z
	}
	kL = 0
	gD = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[275])))
	VD = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[77])))
	VE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[23])))
	VF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[276])))
	bc = Fn11024(m, gD+801048, kL, VC, VD, VE, VF)
	a = m.M
	if bc == kL {
		gV = kL
		goto z
	}
	VG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	VH = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(bc)+64)) = kM
	zH = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < zH {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(kM))) = zH + 1
jg:
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = aQ
	gE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE + 1
	if gE == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE
	if gE != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	VI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	VJ = m.G9
	VK = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[109])))
	if VI != VJ {
		goto jh
	}
	VL = m.Env.PyDict_SetItem(m, e, zI, bc)
	a = m.M
	zJ = VL
ji:
	if 0 <= zJ {
		goto jj
	}
	h4 = 0
	u = kK
	t = E
	v = h4
	w = h4
	x = bc
	y = h4
	z = D
	A = e
	B = h4
	goto c
z:
	n = kK
	o = E
	p = aQ
	q = gV
	r = D
	s = e
	goto b
jh:
	VM = m.Env.PyObject_SetItem(m, e, zI, bc)
	a = m.M
	zJ = VM
	goto ji
jj:
	zK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < zK {
		goto eB
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = zL
	if zL != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eB:
	ey = 555
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		aS = ey
		goto n
	}
	zM = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[110])))
	VO = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[90])))
	VP = m.Env.PyDict_SetItem(m, az, VN, VO)
	a = m.M
	if VP < 0 {
		aB = ey
		aC = az
		goto i
	}
	zN = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[94])))
	VR = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[104])))
	VS = m.Env.PyDict_SetItem(m, az, VQ, VR)
	a = m.M
	if VS < 0 {
		aB = ey
		aC = az
		goto i
	}
	zO = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[74])))
	VU = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[85])))
	VV = m.Env.PyDict_SetItem(m, az, VT, VU)
	a = m.M
	if VV < 0 {
		aB = ey
		aC = az
		goto i
	}
	gF = m.G1
	zP = 0
	VW = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[277])))
	VX = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[77])))
	VY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[23])))
	VZ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[278])))
	bd = Fn11024(m, gF+801064, zP, VW, VX, VY, VZ)
	a = m.M
	if bd == zP {
		aB = ey
		aC = az
		goto i
	}
	V0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	V1 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = kN
	zQ = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < zQ {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = zQ + 1
jk:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = az
	gG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gG {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gG + 1
	if gG == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gG
	if gG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a8:
	V2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V3 = m.G9
	V4 = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[113])))
	if V2 != V3 {
		goto jl
	}
	V5 = m.Env.PyDict_SetItem(m, e, zR, bd)
	a = m.M
	zS = V5
jm:
	zT = 0
	if zT <= zS {
		goto jn
	}
	n = ey
	o = E
	p = bd
	q = zT
	r = D
	s = e
	goto b
jl:
	V6 = m.Env.PyObject_SetItem(m, e, zR, bd)
	a = m.M
	zS = V6
	goto jm
jn:
	zU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < zU {
		goto eC
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = zV
	if zV != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
eC:
	kO = 562
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		aS = kO
		goto n
	}
	zW = 0
	zX = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[103])))
	V8 = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[72])))
	V9 = m.Env.PyDict_SetItem(m, ca, V7, V8)
	a = m.M
	if V9 < zW {
		k1 = zW
		goto a9
	}
	zY = 0
	zZ = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[74])))
	Wb = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[85])))
	Wc = m.Env.PyDict_SetItem(m, ca, Wa, Wb)
	a = m.M
	if Wc < zY {
		k1 = zY
		goto a9
	}
	kP = 0
	gH = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[279])))
	We = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[77])))
	Wf = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[23])))
	Wg = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[280])))
	cb = Fn11024(m, gH+801080, kP, Wd, We, Wf, Wg)
	a = m.M
	if cb == kP {
		k1 = kP
		goto a9
	}
	Wh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = ca
	gI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gI {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gI + 1
	if gI == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gI
	if gI != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ba:
	Wi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Wj = m.G9
	Wk = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[116])))
	if Wi != Wj {
		goto jo
	}
	Wl = m.Env.PyDict_SetItem(m, e, z0, cb)
	a = m.M
	z1 = Wl
jp:
	if 0 <= z1 {
		goto jq
	}
	h5 = 0
	u = kO
	t = E
	v = h5
	w = h5
	x = cb
	y = h5
	z = D
	A = e
	B = h5
	goto c
a9:
	n = kO
	o = E
	p = ca
	q = k1
	r = D
	s = e
	goto b
jo:
	Wm = m.Env.PyObject_SetItem(m, e, z0, cb)
	a = m.M
	z1 = Wm
	goto jp
jq:
	z2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < z2 {
		goto eD
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = z3
	if z3 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
eD:
	ez = 565
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		aS = ez
		goto n
	}
	z4 = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[120])))
	Wo = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[121])))
	Wp = m.Env.PyDict_SetItem(m, aA, Wn, Wo)
	a = m.M
	if Wp < 0 {
		aB = ez
		aC = aA
		goto i
	}
	z5 = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[122])))
	Wr = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[123])))
	Ws = m.Env.PyDict_SetItem(m, aA, Wq, Wr)
	a = m.M
	if Ws < 0 {
		aB = ez
		aC = aA
		goto i
	}
	z6 = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[74])))
	Wu = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[85])))
	Wv = m.Env.PyDict_SetItem(m, aA, Wt, Wu)
	a = m.M
	if Wv < 0 {
		aB = ez
		aC = aA
		goto i
	}
	gJ = m.G1
	z7 = 0
	Ww = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[281])))
	Wx = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[77])))
	Wy = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[23])))
	Wz = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[282])))
	be = Fn11024(m, gJ+801096, z7, Ww, Wx, Wy, Wz)
	a = m.M
	if be == z7 {
		aB = ez
		aC = aA
		goto i
	}
	WA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	WB = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = kQ
	z8 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < z8 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = z8 + 1
jr:
	*(*int32)(unsafe.Add(a, uint32(be)+76)) = aA
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gK + 1
	if gK == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gK
	if gK != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bb:
	WC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	WD = m.G9
	WE = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[126])))
	if WC != WD {
		goto js
	}
	WF = m.Env.PyDict_SetItem(m, e, z9, be)
	a = m.M
	Aa = WF
jt:
	Ab = 0
	if Ab <= Aa {
		goto ju
	}
	n = ez
	o = E
	p = be
	q = Ab
	r = D
	s = e
	goto b
js:
	WG = m.Env.PyObject_SetItem(m, e, z9, be)
	a = m.M
	Aa = WG
	goto jt
ju:
	Ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ac {
		goto eE
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Ad
	if Ad != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
eE:
	kR = 572
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		aS = kR
		goto n
	}
	Ae = 0
	Af = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[127])))
	WI = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[128])))
	WJ = m.Env.PyDict_SetItem(m, aH, WH, WI)
	a = m.M
	if WJ < Ae {
		eF = Ae
		goto u
	}
	Ag = 0
	Ah = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[94])))
	WL = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[104])))
	WM = m.Env.PyDict_SetItem(m, aH, WK, WL)
	a = m.M
	if WM < Ag {
		eF = Ag
		goto u
	}
	Ai = 0
	Aj = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[105])))
	WO = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[84])))
	WP = m.Env.PyDict_SetItem(m, aH, WN, WO)
	a = m.M
	if WP < Ai {
		eF = Ai
		goto u
	}
	Ak = 0
	Al = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[129])))
	WR = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[75])))
	WS = m.Env.PyDict_SetItem(m, aH, WQ, WR)
	a = m.M
	if WS < Ak {
		eF = Ak
		goto u
	}
	Am = 0
	An = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[74])))
	WU = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[85])))
	WV = m.Env.PyDict_SetItem(m, aH, WT, WU)
	a = m.M
	if WV < Am {
		eF = Am
		goto u
	}
	kS = 0
	gL = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[283])))
	WX = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[77])))
	WY = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[23])))
	WZ = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[284])))
	bf = Fn11024(m, gL+801112, kS, WW, WX, WY, WZ)
	a = m.M
	if bf == kS {
		eF = kS
		goto u
	}
	W0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	W1 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(bf)+64)) = kT
	Ao = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < Ao {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = Ao + 1
jv:
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = aH
	gM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gM + 1
	if gM == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gM
	if gM != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bc:
	W2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W3 = m.G9
	W4 = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[133])))
	if W2 != W3 {
		goto jw
	}
	W5 = m.Env.PyDict_SetItem(m, e, Ap, bf)
	a = m.M
	Aq = W5
jx:
	if 0 <= Aq {
		goto jy
	}
	h6 = 0
	u = kR
	t = E
	v = h6
	w = h6
	x = bf
	y = h6
	z = D
	A = e
	B = h6
	goto c
u:
	n = kR
	o = E
	p = aH
	q = eF
	r = D
	s = e
	goto b
jw:
	W6 = m.Env.PyObject_SetItem(m, e, Ap, bf)
	a = m.M
	Aq = W6
	goto jx
jy:
	Ar = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Ar {
		goto eF
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = As
	if As != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
eF:
	h7 = 581
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		aS = h7
		goto n
	}
	At = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[74])))
	W8 = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[72])))
	W9 = m.Env.PyDict_SetItem(m, cc, W7, W8)
	a = m.M
	if W9 < 0 {
		aB = h7
		aC = cc
		goto i
	}
	gN = m.G1
	Au = 0
	Xa = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[285])))
	Xb = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[77])))
	Xc = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[23])))
	Xd = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[286])))
	cd = Fn11024(m, gN+801128, Au, Xa, Xb, Xc, Xd)
	a = m.M
	if cd == Au {
		aB = h7
		aC = cc
		goto i
	}
	Xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = cc
	gO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gO + 1
	if gO == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gO
	if gO != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bd:
	Xf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Xg = m.G9
	Xh = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[188])))
	if Xf != Xg {
		goto jz
	}
	Xi = m.Env.PyDict_SetItem(m, e, Av, cd)
	a = m.M
	Aw = Xi
jA:
	Ax = 0
	if Ax <= Aw {
		goto jB
	}
	n = h7
	o = E
	p = cd
	q = Ax
	r = D
	s = e
	goto b
jz:
	Xj = m.Env.PyObject_SetItem(m, e, Av, cd)
	a = m.M
	Aw = Xj
	goto jA
jB:
	Ay = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Ay {
		goto eG
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Az
	if Az != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eG:
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[261])))
	dO = Fn11028(m, E, Xl, D, e)
	a = m.M
	if dO == 0 {
		BE = 523
		BF = 0
		goto eu
	}
	Xm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	AA = 0
	AB = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[23])))
	Xo = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[261])))
	Xp = m.Env.PyDict_SetItem(m, Xn, Xo, dO)
	a = m.M
	if !(AA <= Xp) {
		n = 523
		o = E
		p = dO
		q = AA
		r = D
		s = e
		goto b
	}
	AC = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < AC {
		goto eH
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = AD
	if AD != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
eH:
	AE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < AE {
		goto eI
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = AF
	if AF != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eI:
	AG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < AG {
		goto eJ
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = AH
	if AH != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
eJ:
	AI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < AI {
		goto eK
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = AJ
	if AJ != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
eK:
	kU = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[23])))
	Xr = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[287])))
	Xs = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[29])))
	Xt = m.Env.PyDict_SetItem(m, Xq, Xr, Xs)
	a = m.M
	if !(0 <= Xt) {
		g = 1
		h = 585
		goto a
	}
	kV = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[23])))
	Xv = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[288])))
	Xw = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[29])))
	Xx = m.Env.PyDict_SetItem(m, Xu, Xv, Xw)
	a = m.M
	if !(0 <= Xx) {
		g = 1
		h = 586
		goto a
	}
	Xy = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[90])))
	bg = Fn11021(m, Xz)
	a = m.M
	if bg == 0 {
		g = 1
		h = 587
		goto a
	}
	h8 = 0
	XA = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(XA)+uint32(_consts[288])))
	ce = Fn11021(m, XB)
	a = m.M
	if ce == 0 {
		lL = 588
		lM = h8
		lN = bg
		lO = 0
		goto bF
	}
	XC = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[287])))
	c3 = Fn11021(m, XD)
	a = m.M
	if c3 == 0 {
		lL = 589
		lM = h8
		lN = bg
		lO = ce
		goto bF
	}
	XE = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[161])))
	dP = Fn11021(m, XF)
	a = m.M
	if dP == 0 {
		Cl = 591
		Cm = c3
		Cn = h8
		Co = bg
		Cp = ce
		goto bK
	}
	XG = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[220])))
	eA = Fn11021(m, XH)
	a = m.M
	if eA == 0 {
		dR = 592
		dS = 0
		dT = c3
		dU = h8
		dV = bg
		dW = dP
		dX = ce
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dP
	XI = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = XI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kW
	XJ = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[289])))
	if dQ == kW {
		AX = c3
		AY = eA
		AZ = bg
		A0 = dP
		A1 = ce
		goto jC
	}
	AK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < AK {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = AK + 1
jD:
	eB = m.Env.PyObject_Vectorcall(m, bg, b+80|4, int32(-2147483648), dQ)
	a = m.M
	AL = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < AL {
		goto eL
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = AM
	if AM != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eL:
	AN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < AN {
		goto eM
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = AO
	if AO != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
eM:
	AP = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < AP {
		goto eN
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = AQ
	if AQ != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
eN:
	AR = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < AR {
		goto eO
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = AS
	if AS != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
eO:
	AT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < AT {
		goto eP
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = AU
	if AU != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
eP:
	AV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < AV {
		goto eQ
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = AW
	if AW != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
eQ:
	if eB != 0 {
		goto jE
	}
	gP = 0
	AX = gP
	AY = gP
	AZ = gP
	A0 = gP
	A1 = gP
jC:
	lU = 587
	lV = 0
	lW = AX
	lX = AY
	lY = kW
	lZ = AZ
	l1 = A0
	l2 = A1
	goto fw
jE:
	A2 = 0
	A3 = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[23])))
	XL = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[290])))
	XM = m.Env.PyDict_SetItem(m, XK, XL, eB)
	a = m.M
	if !(A2 <= XM) {
		aD = 587
		aE = eB
		aF = A2
		goto o
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < A4 {
		goto eR
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = A5
	if A5 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
eR:
	XN = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[261])))
	eC = Fn11021(m, XO)
	a = m.M
	if eC == 0 {
		goto eS
	}
	XP = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[290])))
	gQ = Fn11021(m, XQ)
	a = m.M
	if gQ != 0 {
		goto jF
	}
	Bk = 594
	Bl = eC
	Bm = 0
jG:
	Bn = 0
	ho = Bk
	hp = Bl
	hq = Bn
	hr = Bn
	hs = Bm
	goto bo
eS:
	g = 1
	h = 594
	goto a
jH:
	Bo = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Bo {
		goto eT
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Bp
	if Bp != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
eT:
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf != 0 {
		goto jI
	}
	g = 1
	h = 608
	goto a
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gQ
	eD = Fn11022(m, eC, b+84, -2147483647)
	a = m.M
	A6 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < A6 {
		goto eU
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = A7
	if A7 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
eU:
	A8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < A8 {
		goto eV
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = A9
	if A9 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
eV:
	if eD == 0 {
		goto eS
	}
	Ba = 0
	Bb = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[23])))
	XS = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[291])))
	XT = m.Env.PyDict_SetItem(m, XR, XS, eD)
	a = m.M
	if !(Ba <= XT) {
		aD = 594
		aE = eD
		aF = Ba
		goto o
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Bc {
		goto eW
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Bd
	if Bd != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
eW:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		g = 1
		h = 597
		goto a
	}
	Be = 0
	kX = 597
	Bf = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[224])))
	XV = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[182])))
	XW = m.Env.PyDict_SetItem(m, aR, XU, XV)
	a = m.M
	if XW < Be {
		aD = kX
		aE = aR
		aF = Be
		goto o
	}
	Bg = 0
	Bh = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[74])))
	XY = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[72])))
	XZ = m.Env.PyDict_SetItem(m, aR, XX, XY)
	a = m.M
	if XZ < Bg {
		aD = kX
		aE = aR
		aF = Bg
		goto o
	}
	kY = 0
	gR = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[292])))
	X1 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[77])))
	X2 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[23])))
	X3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[293])))
	c4 = Fn11024(m, gR+801144, kY, X0, X1, X2, X3)
	a = m.M
	if c4 == kY {
		aD = kX
		aE = aR
		aF = kY
		goto o
	}
	X4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = aR
	gS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gS {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gS + 1
	if gS == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gS
	if gS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
be:
	Bi = 0
	Bj = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[23])))
	X6 = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[292])))
	X7 = m.Env.PyDict_SetItem(m, X5, X6, c4)
	a = m.M
	if Bi <= X7 {
		goto jH
	}
	Bk = 597
	Bl = c4
	Bm = Bi
	goto jG
jI:
	Bq = 0
	Br = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[225])))
	X9 = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[182])))
	Ya = m.Env.PyDict_SetItem(m, cf, X8, X9)
	a = m.M
	if Ya < Bq {
		k0 = Bq
		goto bf
	}
	Bs = 0
	Bt = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[74])))
	Yc = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[72])))
	Yd = m.Env.PyDict_SetItem(m, cf, Yb, Yc)
	a = m.M
	if Yd < Bs {
		k0 = Bs
		goto bf
	}
	kZ = 0
	gT = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[294])))
	Yf = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[77])))
	Yg = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[23])))
	Yh = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[295])))
	c5 = Fn11024(m, gT+801160, kZ, Ye, Yf, Yg, Yh)
	a = m.M
	if c5 == kZ {
		k0 = kZ
		goto bf
	}
	Yi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+76)) = cf
	gU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gU {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gU + 1
	if gU == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gU
	if gU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bg:
	Bu = 0
	Bv = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[23])))
	Yk = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[294])))
	Yl = m.Env.PyDict_SetItem(m, Yj, Yk, c5)
	a = m.M
	if Bu <= Yl {
		goto jJ
	}
	aD = 608
	aE = c5
	aF = Bu
	goto o
bf:
	BC = 0
	ho = 608
	hp = cf
	hq = BC
	hr = BC
	hs = k0
	goto bo
jJ:
	Bw = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Bw {
		goto eX
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Bx
	if Bx != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
eX:
	eE = m.Env.PyDict_New(m)
	a = m.M
	if eE == 0 {
		goto j
	}
	By = 0
	Bz = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[23])))
	Yn = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[296])))
	Yo = m.Env.PyDict_SetItem(m, Ym, Yn, eE)
	a = m.M
	if !(By <= Yo) {
		aD = 1
		aE = eE
		aF = By
		goto o
	}
	BA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < BA {
		goto r
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = BB
	if BB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	goto r
e2:
	Yw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Yw != 0 {
		goto r
	}
	Yx = m.G1
	Yy = m.G3
	Yz = *(*int32)(unsafe.Add(a, uint32(Yy)))
	m.Env.PyErr_SetString(m, Yz, Yx+44568)
	a = m.M
	goto r
e4:
	CT = 0
	goto e5
}
