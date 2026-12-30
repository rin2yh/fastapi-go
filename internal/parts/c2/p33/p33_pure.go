//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p32"
	"unsafe"
)

func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn257(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, mW, b, aA, I, mX, cY, ag, mY, ek, cZ, el, c0, em, mZ, J int32
	var f, g, en, eo, m0, m1, B, ep, eq, er, es, m2, m3, k, et, eu int32
	var a5, m4, c1, ah, m5, ev, c2, ew, c3, ex, m6, ai, o, p, ey, m7 int32
	var c4, m8, a6, ez, eA, m9, na, nb, c5, C, nc, nd, ne, nf, eB, eC int32
	var eD, eE, eF, aB, ng, c6, aj, nh, eG, c7, eH, c8, eI, ni, aC, eJ int32
	var eK, nj, c9, nk, a7, eL, eM, nl, nm, nn, da, K, no, np, bJ, bK int32
	var eN, eO, eP, eQ, eR, a8, aD, eS, a9, eT, eU, eV, eW, eX, eY, eZ int32
	var nq, e0, nr, e1, bL, ns, bM, e2, e3, e4, e5, e6, e7, e8, bN, e9 int32
	var fa, fb, bO, fc, fd, fe, ff, nt, bP, ak, L, nu, fg, nv, nw, nx int32
	var ny, nz, db, fh, fi, dc, nA, fj, dd, fk, nB, nC, de, fl, h, fm int32
	var nD, fn, nE, fo, nF, nG, c, u, fp, nH, df, nI, ba, fq, fr, nJ int32
	var nK, nL, fs, al, ft, fu, fv, fw, nM, dg, nN, bb, fx, fy, nO, nP int32
	var nQ, fz, am, fA, fB, fC, fD, nR, dh, nS, bc, fE, fF, nT, nU, nV int32
	var fG, an, fH, fI, fJ, nW, nX, aE, fK, fL, fM, fN, fO, bQ, fP, fQ int32
	var v, w, x, bR, aF, fR, fS, nY, nZ, n0, n1, n2, n3, aG, N, fT int32
	var bS, n4, bT, bU, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bV, f4 int32
	var f5, f6, f7, f8, bW, f9, ga, gb, bX, n5, gc, bY, bZ, gd, ge, gf int32
	var gg, gh, gi, gj, n6, di, n7, bd, gk, gl, n8, n9, oa, dj, D, ob int32
	var oc, od, oe, gm, gn, gp, gq, gr, aH, of, dk, ao, og, gs, dl, gt int32
	var dm, gu, oh, gv, gw, gx, oi, dn, oj, be, gy, gz, ok, ol, om, do int32
	var O, on, oo, b0, b1, gA, gB, gC, gD, gE, gF, bf, aI, bg, gG, gH int32
	var gI, gJ, gK, gL, gM, op, gN, oq, gO, b2, or, b3, b4, gP, gQ, gR int32
	var gS, gT, gU, b5, gV, gW, dp, b6, gX, gY, gZ, g0, os, b7, ap, P int32
	var ot, g1, ou, ov, ow, ox, oy, dq, g2, g3, dr, oz, g4, ds, g5, oA int32
	var oB, dt, g6, i, g7, oC, g8, oD, g9, oE, oF, q, b8, ha, hb, oG int32
	var du, oH, bh, hc, hd, oI, oJ, oK, he, aq, hf, hg, hh, hi, oL, dv int32
	var oM, bi, hj, hk, oN, oO, oP, hl, hm, hn, ar, ho, hp, hq, hr, hs int32
	var bj, bk, bl, bm, b9, aJ, ht, hu, oQ, oR, oS, oT, oU, oV, aK, Q int32
	var hv, ca, oW, cb, cc, hw, hx, hy, hz, hA, hB, hC, hD, cd, hE, hF int32
	var hG, hH, hI, ce, hJ, hK, hL, cf, oX, hM, cg, ch, hN, hO, hP, hQ int32
	var hR, hS, hT, oY, dw, oZ, bn, hU, hV, o0, o1, o2, dx, E, o3, o4 int32
	var o5, o6, hW, hX, hY, hZ, h0, aL, o7, dy, as, o8, h1, dz, h2, dA int32
	var h3, o9, h4, h5, h6, pa, dB, pb, bo, h7, h8, pc, pd, pe, dC, R int32
	var pf, pg, ci, cj, h9, ia, ib, ic, id, ie, bp, aM, bq, ig, ih, ii int32
	var ij, ik, il, im, ph, in, pi, io, ck, pj, cl, cm, ip, iq, ir, is int32
	var it, iu, cn, iv, iw, ix, co, iy, iz, dD, iA, pk, iB, S, z, pl int32
	var iC, pm, pn, po, pp, pq, iD, dE, iE, dF, dG, iF, iG, dH, iH, pr int32
	var br, iI, ps, dI, iJ, r, iK, pt, iL, pu, iM, pv, pw, l, bs, px int32
	var py, aN, iN, iO, iP, pz, pA, aO, iQ, iR, iS, iT, iU, cp, iV, iW int32
	var bt, bu, bv, cq, aP, iX, iY, pB, pC, pD, pE, pF, pG, aQ, dJ, pH int32
	var pI, pJ, iZ, i0, i1, i2, pK, i3, pL, pM, pN, pO, i4, pP, dK, pQ int32
	var bw, i5, i6, pR, pS, pT, dL, F, pU, pV, pW, pX, i7, i8, i9, ja int32
	var jb, aR, pY, dM, at, pZ, jc, dN, jd, dO, je, p0, jf, jg, jh, p1 int32
	var dP, p2, bx, ji, jj, p3, p4, p5, dQ, T, p6, p7, cr, cs, jk, jl int32
	var jm, jn, jo, jp, by, aS, bz, jq, jr, js, jt, p8, p9, ju, jv, qa int32
	var jw, qb, jx, ct, qc, cu, cv, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var cw, qd, qe, qf, jH, s, jI, qg, jJ, qh, jK, qi, qj, U, dR, qk int32
	var ql, aT, jL, jM, jN, jO, jP, cx, jQ, jR, dS, dT, dU, cy, aU, jS int32
	var jT, qm, qn, qo, qp, qq, qr, aV, jU, qs, qt, qu, jV, jW, qv, dV int32
	var qw, qx, qy, qz, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int32
	var cz, j9, cA, ka, kb, kc, kd, ke, kf, kg, cB, kh, ki, kj, kk, kl int32
	var qA, km, qB, kn, qC, qD, cC, ko, d, cD, kp, kq, A, kr, cE, ks int32
	var kt, ku, cF, kv, kw, kx, ky, qE, au, V, qF, kz, qG, qH, qI, qJ int32
	var qK, dW, kA, kB, dX, qL, kC, dY, kD, qM, qN, dZ, kE, y, kF, qO int32
	var kG, qP, kH, qQ, qR, W, kI, qS, kJ, qT, kK, qU, qV, kL, kM, kN int32
	var qW, kO, qX, kP, qY, qZ, X, kQ, q0, kR, q1, kS, q2, q3, kT, kU int32
	var kV, cG, Y, bA, bB, av, kW, kX, kY, G, q4, q5, kZ, k0, k1, d0 int32
	var k2, bC, k3, d1, k4, aW, aX, d2, k5, k6, k7, cH, k8, k9, la, lb int32
	var lc, ld, aY, cI, cJ, q6, q7, cK, le, lf, lg, lh, li, lj, aZ, Z int32
	var lk, cL, ll, lm, ln, lo, lp, lq, bD, aw, d3, q8, ax, aa, q9, lr int32
	var ra, rb, rc, rd, re, d4, ls, d5, lt, rf, lu, d6, lv, rg, rh, d7 int32
	var lw, lx, cM, ly, lz, lA, cN, lB, lC, lD, lE, d8, lF, lG, d9, ab int32
	var ac, lH, cO, lI, lJ, lK, lL, lM, lN, ea, ri, lO, H, rj, lP, rk int32
	var lQ, rl, rm, j, rn, lR, ro, lS, rp, rq, n, ad, lT, rr, rs, bE int32
	var bF, lU, lV, eb, ec, lW, lX, ay, cP, cQ, ae, rt, ru, e, lY, lZ int32
	var l2, l3, l4, l5, l6, l7, rv, rw, rx, ry, l8, l9, ma, mb, mc, rz int32
	var rA, bG, bH, md, me, ed, ee, mf, mg, az, cR, af, cS, cT, mh, mi int32
	var mj, mk, cU, ef, eg, ml, mm, mn, eh, mo, mp, mq, mr, bI, ms, mt int32
	var mu, mv, mw, mx, my, mz, mA, mB, cV, mC, mD, mE, mF, mG, cW, mH int32
	var mI, cX, mJ, mK, mL, a0, ei, a1, a2, a3, ej, a4, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV int32
	_ = q7
	t = 0
	mW = m.G0
	b = mW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aA = b + 8
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cY = mX
cj:
	ag = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ag == 0 {
		goto ck
	}
	mY = m.G5
	if ag != mY {
		goto cl
	}
ck:
	ek = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if ek != 0 {
		cY = ek
		goto cj
	}
	cZ = 0
	J = cZ
	f = cZ
	g = cZ
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < en {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = en + 1
cn:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	B = m.Env.PyObject_VectorcallMethod(m, m1, b+4, int32(-2147483647), eo)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ep {
		goto aZ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eq
	if eq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	if B != 0 {
		goto co
	}
	bD = 118
cp:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	q8 = m.G17
	if d3 == aw {
		ab = bD
		ac = aw
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(q8)))
	if ax != aa {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	cM = d3
cr:
	ly = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ly {
		goto B
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lz
	if lz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
B:
	lA = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = J
	if cN == 0 {
		goto C
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lB {
		goto C
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lC
	if lC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	lD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lD {
		goto D
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lE
	if lE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	d8 = 0
	if g == d8 {
		H = d8
		goto e
	}
	lF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lF {
		H = d8
		goto e
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lG
	d9 = 0
	if lG == d9 {
		lO = d9
		goto a0
	}
	H = d9
e:
	rj = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[1])))
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if lQ == 0 {
		goto cs
	}
	rl = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l0, lP)
	a = m.M
	j = rl
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j != 0 {
		goto cu
	}
	mz = 0
	mA = 162
cv:
	mB = 0
	cV = b
	mC = 0
	mD = mz
	mE = B
	mF = mA
	mG = H
cw:
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+56))
	if cW == 0 {
		goto E
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < mH {
		goto E
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = mI
	if mI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
E:
	cX = *(*int32)(unsafe.Add(a, uint32(cV)+40))
	if cX == 0 {
		goto F
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mJ {
		goto F
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mK
	if mK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
F:
	mL = m.G1
	Fn557(m, mL+41743, mF, mL+1090)
	a = m.M
	a0 = mB
	ei = cV
	a1 = mC
	a2 = mD
	a3 = mE
	ej = 0
	a4 = mG
a1:
	if a3 == 0 {
		goto G
	}
	mM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mM {
		goto G
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mN
	if mN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	if a4 == 0 {
		goto H
	}
	mO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mO {
		goto H
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mP
	if mP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mQ {
		goto I
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mR
	if mR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	if a0 == 0 {
		goto J
	}
	mS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mS {
		goto J
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mT
	if mT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
J:
	if a1 == 0 {
		goto K
	}
	mU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mU {
		goto K
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mV
	if mV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
K:
	m.G0 = ei + 64
	return ej
cl:
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < el {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = el + 1
cx:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	em = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < em {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = em + 1
cy:
	mZ = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	J = ag
	f = c0
	g = mZ
	goto cm
a2:
	if bI == 0 {
		goto L
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mx {
		goto L
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = my
	if my != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
L:
	mB = mw
	cV = b
	mC = ms
	mD = mt
	mE = B
	mF = mu
	mG = mv
	goto cw
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = lO
	goto e
d:
	lH = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cO = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = J
	if cO == 0 {
		goto M
	}
	lI = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lI {
		goto M
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lJ
	if lJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	lK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lK {
		goto N
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lL
	if lL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	lM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lM {
		goto O
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lN
	if lN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	ea = 0
	ri = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bI = ri
	ms = ea
	mt = ea
	mu = ab
	mv = ac
	mw = ea
	goto a2
co:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < er {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = er + 1
cz:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	k = m.Env.PyObject_VectorcallMethod(m, m3, b+4, int32(-2147483647), es)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < et {
		goto a3
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = eu
	if eu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if k == 0 {
		bD = 119
		goto cp
	}
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	c1 = m4
cA:
	ah = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ah == 0 {
		goto cB
	}
	m5 = m.G5
	if ah != m5 {
		goto cC
	}
cB:
	ev = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if ev != 0 {
		c1 = ev
		goto cA
	}
	c2 = 0
	ai = c2
	o = c2
	p = c2
cD:
	ey = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[2])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[3])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, m7, c4, m8)
	a = m.M
	if a6 == 0 {
		goto cE
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ez {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ez + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	C = a6
cG:
	nc = m.G12
	if C == nc {
		goto a4
	}
	nd = m.G11
	if C == nd {
		goto a4
	}
	ne = m.G5
	if C != ne {
		goto cH
	}
a4:
	nf = m.G12
	eC = base.B2i32(C == nf)
cI:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto a5
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a5:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eF
	if eC == eF {
		goto i
	}
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	c6 = ng
cJ:
	aj = *(*int32)(unsafe.Add(a, uint32(c6)))
	if aj == 0 {
		goto cK
	}
	nh = m.G5
	if aj != nh {
		goto cL
	}
cK:
	eG = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if eG != 0 {
		c6 = eG
		goto cJ
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	aC = c7
cM:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	eK = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[2])))
	c9 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[3])))
	nk = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nj, c9, nk)
	a = m.M
	if a7 == eJ {
		goto cN
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eL {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eL + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	K = a7
cP:
	no = *(*int32)(unsafe.Add(a, uint32(K)+4))
	np = m.G22
	if no == np {
		goto cQ
	}
	eR = aA
	a8 = K
	aD = 0
	eS = -2147483646
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	a9 = Fn587(m, a8, eR, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	if aD == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eT {
		goto P
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eU
	if eU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eV {
		goto a6
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eW
	if eW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a6:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eX
	if a9 == eX {
		goto cS
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eY {
		goto a7
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eZ
	if eZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nq = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < e0 {
		goto cT
	}
	nr = m.G5
	*(*int32)(unsafe.Add(a, uint32(nr))) = e0 + 1
cT:
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(e1)))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(e1))) = ns
	bM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bL == 0 {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e2 {
		goto Q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e3
	if e3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
Q:
	if bM == 0 {
		goto R
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e4 {
		goto R
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e5
	if e5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
R:
	if aC == 0 {
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto b
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto b
	}
	cz = aC
S:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
b:
	j9 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = ai
	if cA == 0 {
		goto T
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ka {
		goto T
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kb
	if kb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
T:
	if o == 0 {
		goto U
	}
	kc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kc {
		goto U
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kd
	if kd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if p == 0 {
		goto V
	}
	ke = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ke {
		goto V
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kf
	if kf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	kg = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = J
	if cB == 0 {
		goto W
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kh {
		goto W
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ki
	if ki != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	kj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kj {
		goto X
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kk
	if kk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	kl = 0
	qA = m.G5
	if g == kl {
		cC = qA
		goto Y
	}
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	qB = m.G5
	if 1073741823 < km {
		cC = qB
		goto Y
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kn
	qC = m.G5
	if kn != 0 {
		cC = qC
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	qD = m.G5
	cC = qD
Y:
	ko = 0
	a0 = ko
	ei = b
	a1 = kl
	a2 = ko
	a3 = B
	ej = cC
	a4 = k
	goto a1
cC:
	ew = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ew {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ew + 1
cU:
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ex {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ex + 1
cV:
	m6 = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = ah
	o = c3
	p = m6
	goto cD
f:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kr
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cE == kr {
		goto Z
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ks {
		goto Z
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kt
	if kt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
Z:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ku
	cF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cF == ku {
		goto aa
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kv {
		goto aa
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kw
	if kw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aa:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	qE = m.G41
	if ky == kx {
		Z = A
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	V = *(*int32)(unsafe.Add(a, uint32(qE)))
	if au == V {
		goto ab
	}
	qF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(qF)+84))
	if kz&67108864 == 0 {
		goto cW
	}
	qG = Fn563(m, au, V)
	a = m.M
	dZ = qG
a8:
	if dZ == 0 {
		Z = A
		goto m
	}
ab:
	kE = m.G1
	Fn557(m, kE+41743, A, kE+1090)
	a = m.M
	Fn558(m, a5, b+56, b+40, b+60)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kF {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kF + 1
cX:
	qO = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[4])))
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if kH == 0 {
		goto cY
	}
	qQ = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, l0, kG)
	a = m.M
	W = qQ
cZ:
	kI = 157
	if W != 0 {
		goto c0
	}
	Y = 0
	bA = kI
n:
	bB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	if Y == av {
		goto ac
	}
	kW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kW {
		goto ac
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kX
	if kX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ac:
	kY = *(*int32)(unsafe.Add(a, uint32(bB)+92))
	G = *(*int32)(unsafe.Add(a, uint32(kY)))
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(kY))) = q4
	if G == 0 {
		goto c1
	}
	q5 = m.G5
	if G != q5 {
		goto c2
	}
c1:
	kZ = 0
	if G == kZ {
		goto ad
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k0 {
		goto ad
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k1
	if k1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	k4 = 0
	aW = k4
	aX = k4
	d2 = kZ
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	Fn558(m, bB, b+52, b+48, b+44)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k5 {
		goto a9
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k6
	if k6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	k7 = *(*int32)(unsafe.Add(a, uint32(bB)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = d2
	if cH == 0 {
		goto ae
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k8 {
		goto ae
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k9
	if k9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ae:
	if aX == 0 {
		goto af
	}
	la = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < la {
		goto af
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lb
	if lb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
af:
	if aW == 0 {
		goto ag
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lc {
		goto ag
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ld
	if ld != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cJ == 0 {
		goto ba
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if q6 == aY {
		goto ba
	}
	q7 = m.Env.PyException_SetTraceback(m, cJ, aY)
	a = m.M
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	*(*int32)(unsafe.Add(a, uint32(bB)+88)) = cJ
	if cK == 0 {
		goto ah
	}
	le = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < le {
		goto ah
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lf
	if lf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ah:
	if cI == 0 {
		goto ai
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lg {
		goto ai
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lh
	if lh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ai:
	if aY == 0 {
		goto aj
	}
	li = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < li {
		goto aj
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lj
	if lj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aj:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	Z = bA
m:
	lk = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = ai
	if cL == 0 {
		goto ak
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ll {
		goto ak
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lm
	if lm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ak:
	if o == 0 {
		goto al
	}
	ln = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ln {
		goto al
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lo
	if lo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if p == 0 {
		ab = Z
		ac = k
		goto d
	}
	lp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lp {
		ab = Z
		ac = k
		goto d
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lq
	if lq != 0 {
		ab = Z
		ac = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ab = Z
	ac = k
	goto d
a:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cD == 0 {
		A = d
		goto f
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kp {
		A = d
		goto f
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kq
	if kq != 0 {
		A = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	A = d
	goto f
am:
	d = 125
	goto a
cE:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto bb
	}
	m9 = m.G17
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, eA, na)
	a = m.M
	if nb != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto am
bb:
	c5 = Fn569(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c5
	if c5 == 0 {
		goto am
	}
	C = c5
	goto cG
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cH:
	eB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= eB {
		eC = eB
		goto cI
	}
	goto am
i:
	gj = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[2])))
	di = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[5])))
	n7 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, n6, di, n7)
	a = m.M
	if bd == 0 {
		goto c5
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gk {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gk + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	D = bd
c7:
	ob = m.G12
	if D == ob {
		goto bc
	}
	oc = m.G11
	if D == oc {
		goto bc
	}
	od = m.G5
	if D != od {
		goto c8
	}
bc:
	oe = m.G12
	gn = base.B2i32(D == oe)
c9:
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gp {
		goto bd
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gq
	if gq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bd:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gr
	if gn == gr {
		goto j
	}
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	dk = of
da:
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ao == 0 {
		goto db
	}
	og = m.G5
	if ao != og {
		goto dc
	}
db:
	gs = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if gs != 0 {
		dk = gs
		goto da
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dl
	gv = dl
dd:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gv
	gx = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[2])))
	dn = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[5])))
	oj = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, oi, dn, oj)
	a = m.M
	if be == gw {
		goto de
	}
	gy = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gy {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gy + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	O = be
dg:
	on = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oo = m.G22
	if on == oo {
		goto dh
	}
	gE = -2147483646
	gF = aA
	bf = O
	aI = 0
di:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bg = Fn587(m, bf, gF, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	if aI == 0 {
		goto an
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gG {
		goto an
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gH
	if gH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gI {
		goto be
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gJ
	if gJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
be:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gK
	if bg == gK {
		goto dj
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	op = m.G5
	gN = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < gN {
		goto dk
	}
	oq = m.G5
	*(*int32)(unsafe.Add(a, uint32(oq))) = gN + 1
dk:
	gO = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(gO)))
	or = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gO))) = or
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b2 == 0 {
		goto ao
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gP {
		goto ao
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gQ
	if gQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ao:
	if b4 == 0 {
		goto ap
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gR {
		goto ap
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gS
	if gS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ap:
	if b3 == 0 {
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gT {
		goto b
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gU
	if gU == 0 {
		cz = b3
		goto S
	}
	goto b
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	eH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eH + 1
dl:
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	eI = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eI {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eI + 1
dm:
	ni = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	aC = ni
	goto cM
k:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fb
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bO == fb {
		goto aq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fc {
		goto aq
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fd
	if fd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aq:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	nt = m.G41
	bP = 127
	if ff == fe {
		N = bP
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	L = *(*int32)(unsafe.Add(a, uint32(nt)))
	if ak == L {
		goto ar
	}
	nu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(nu)+84))
	if fg&67108864 == 0 {
		goto dn
	}
	nv = Fn563(m, ak, L)
	a = m.M
	de = nv
bg:
	if de == 0 {
		N = bP
		goto o
	}
ar:
	fl = m.G1
	Fn557(m, fl+41743, 127, fl+1090)
	a = m.M
	Fn558(m, aB, b+60, b+40, b+56)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fm {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fm + 1
do:
	nD = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[6])))
	nE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if fo == 0 {
		goto dp
	}
	nF = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, h, fn)
	a = m.M
	c = nF
dq:
	u = 130
	if c != 0 {
		goto dr
	}
	fP = 0
	fQ = u
ds:
	v = fP
	w = fQ
	x = 0
c:
	bR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn544(m, x)
	a = m.M
	Fn544(m, v)
	a = m.M
	Fn659(m, bR, b+24, b+20, b+16)
	a = m.M
	Fn558(m, bR, b+36, b+32, b+28)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fR {
		goto bh
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fS
	if fS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bh:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn559(m, bR, nY, nZ, n0)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn585(m, bR, n1, n2, n3)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	N = w
o:
	fT = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(fT)))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fT))) = n4
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto as
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
as:
	if bU == 0 {
		goto at
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fW {
		goto at
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fX
	if fX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
at:
	if bT == 0 {
		d = N
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fY {
		d = N
		goto a
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fZ
	if fZ != 0 {
		d = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	d = N
	goto a
cS:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e8
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bN == e8 {
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e9 {
		goto k
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fa
	if fa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto k
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto k
cN:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto dt
	}
	nl = m.G17
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, eM, nm)
	a = m.M
	if nn == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	da = Fn569(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	if da == 0 {
		goto bi
	}
	K = da
	goto cP
cQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eN {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eN + 1
du:
	eO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eO {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eO + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bK
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto bj
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bj:
	eR = b + 4
	a8 = bK
	aD = bJ
	eS = 3
	goto cR
p:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto bk
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bk:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bV == 0 {
		goto au
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f4 {
		goto au
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = f5
	if f5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f6 {
		goto bl
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f7
	if f7 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bl:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f8
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bW == f8 {
		goto av
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < f9 {
		goto av
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ga
	if ga != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
av:
	gb = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(gb)))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gb))) = n5
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gc
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bX == gc {
		goto aw
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gd {
		goto aw
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ge
	if ge != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aw:
	if bZ == 0 {
		goto ax
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gf {
		goto ax
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gg
	if gg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ax:
	if bY == 0 {
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gh {
		goto i
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gi
	if gi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto i
ay:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto p
dn:
	nw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+84))
	if -1 < nx {
		goto q
	}
	if -1 < fg {
		goto q
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if ny&1073741824 == 0 {
		goto q
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if nz&64 == 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if db == 0 {
		goto dw
	}
	fh = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if fh < 1 {
		N = bP
		goto o
	}
	fi = fh
	dc = db + 16
dx:
	nA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if nA == L {
		goto ar
	}
	fj = fi + -1
	if fj == 0 {
		N = bP
		goto o
	}
	fi = fj
	dc = dc + 4
	goto dx
q:
	nC = m.Env.PyErr_GivenExceptionMatches(m, ak, L)
	a = m.M
	de = nC
	goto bg
dw:
	dd = ak
dy:
	if dd == 0 {
		goto dz
	}
	fk = *(*int32)(unsafe.Add(a, uint32(dd)+128))
	if fk != L {
		dd = fk
		goto dy
	}
	goto ar
dz:
	nB = m.G19
	de = base.B2i32(L == nB)
	goto bg
dp:
	nG = m.Env.PyObject_GetAttr(m, h, fn)
	a = m.M
	c = nG
	goto dq
dr:
	fp = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[2])))
	df = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[7])))
	nI = *(*int32)(unsafe.Add(a, uint32(df)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, nH, df, nI)
	a = m.M
	if ba == 0 {
		goto dA
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fq {
		al = ba
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fq + 1
	al = ba
bm:
	ft = Fn658(m, c, al)
	a = m.M
	if ft < 0 {
		v = al
		w = u
		x = c
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fu {
		goto bn
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fv
	if fv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bn:
	if ft == 0 {
		goto ay
	}
	fw = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[2])))
	dg = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[8])))
	nN = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, nM, dg, nN)
	a = m.M
	if bb == 0 {
		goto dB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fx {
		am = bb
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fx + 1
	am = bb
bo:
	fA = Fn658(m, c, am)
	a = m.M
	if fA < 0 {
		v = am
		w = u
		x = c
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fB {
		goto bp
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fC
	if fC != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bp:
	if fA == 0 {
		goto ay
	}
	fD = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[2])))
	dh = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[9])))
	nS = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, nR, dh, nS)
	a = m.M
	if bc == 0 {
		goto dC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		an = bc
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE + 1
	an = bc
bq:
	fH = Fn658(m, c, an)
	a = m.M
	if fH < 0 {
		v = an
		w = u
		x = c
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fI {
		goto br
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fJ
	if fJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
br:
	if fH == 0 {
		goto ay
	}
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[10])))
	aE = Fn561(m, nX)
	a = m.M
	if aE != 0 {
		goto dD
	}
	v = 0
	w = u
	x = c
	goto c
dA:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto bs
	}
	nJ = m.G17
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_GivenExceptionMatches(m, fr, nK)
	a = m.M
	if nL != 0 {
		goto dE
	}
	v = 0
	w = u
	x = c
	goto c
bs:
	fs = Fn569(m, df)
	a = m.M
	if fs != 0 {
		al = fs
		goto bm
	}
	v = 0
	w = u
	x = c
	goto c
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
dB:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto bt
	}
	nO = m.G17
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = m.Env.PyErr_GivenExceptionMatches(m, fy, nP)
	a = m.M
	if nQ != 0 {
		goto dF
	}
	v = 0
	w = u
	x = c
	goto c
bt:
	fz = Fn569(m, dg)
	a = m.M
	if fz != 0 {
		am = fz
		goto bo
	}
	v = 0
	w = u
	x = c
	goto c
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
dC:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto bu
	}
	nT = m.G17
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_GivenExceptionMatches(m, fF, nU)
	a = m.M
	if nV != 0 {
		goto dG
	}
	v = 0
	w = u
	x = c
	goto c
bu:
	fG = Fn569(m, dh)
	a = m.M
	if fG != 0 {
		an = fG
		goto bq
	}
	v = 0
	w = u
	x = c
	goto c
dG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dD:
	fK = Fn658(m, c, aE)
	a = m.M
	if fK < 0 {
		v = aE
		w = u
		x = c
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fL {
		goto bv
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fM
	if fM != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bv:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto bw
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	if fK == 0 {
		goto p
	}
	bQ = 0
	Fn595(m, h, bQ, bQ, bQ)
	a = m.M
	fP = bQ
	fQ = 131
	goto ds
c5:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto bx
	}
	n8 = m.G17
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, gl, n9)
	a = m.M
	if oa != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d = 134
	goto a
bx:
	dj = Fn569(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	if dj != 0 {
		D = dj
		goto c7
	}
	d = 134
	goto a
dH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
c8:
	gm = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= gm {
		gn = gm
		goto c9
	}
	d = 134
	goto a
j:
	hT = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[2])))
	dw = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[11])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, oY, dw, oZ)
	a = m.M
	if bn == 0 {
		goto dI
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hU + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	E = bn
dK:
	o3 = m.G12
	if E == o3 {
		goto by
	}
	o4 = m.G11
	if E == o4 {
		goto by
	}
	o5 = m.G5
	if E != o5 {
		goto dL
	}
by:
	o6 = m.G12
	hX = base.B2i32(E == o6)
dM:
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hY {
		goto bz
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hZ
	if hZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bz:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h0
	if hX == h0 {
		goto bA
	}
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	dy = o7
dN:
	as = *(*int32)(unsafe.Add(a, uint32(dy)))
	if as == 0 {
		goto dO
	}
	o8 = m.G5
	if as != o8 {
		goto dP
	}
dO:
	h1 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if h1 != 0 {
		dy = h1
		goto dN
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	h4 = dz
dQ:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h4
	h6 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[2])))
	dB = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[11])))
	pb = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, pa, dB, pb)
	a = m.M
	if bo == h5 {
		goto dR
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = h7 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	R = bo
dT:
	pf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pg = m.G22
	if pf == pg {
		goto dU
	}
	id = -2147483646
	ie = aA
	bp = R
	aM = 0
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	bq = Fn587(m, bp, ie, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	if aM == 0 {
		goto az
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ig {
		goto az
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ih
	if ih != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ii {
		goto bB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ij
	if ij != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bB:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	if bq == ik {
		goto dW
	}
	il = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < il {
		goto bC
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = im
	if im != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ph = m.G5
	in = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < in {
		goto dX
	}
	pi = m.G5
	*(*int32)(unsafe.Add(a, uint32(pi))) = in + 1
dX:
	io = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	ck = *(*int32)(unsafe.Add(a, uint32(io)))
	pj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(io))) = pj
	cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ck == 0 {
		goto aA
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ip {
		goto aA
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iq
	if iq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aA:
	if cm == 0 {
		goto aB
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ir {
		goto aB
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = is
	if is != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aB:
	if cl == 0 {
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < it {
		goto b
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iu
	if iu == 0 {
		cz = cl
		goto S
	}
	goto b
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	gt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gt {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gt + 1
dY:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dm
	gu = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gu {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gu + 1
dZ:
	oh = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	gv = oh
	goto dd
g:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == dp {
		goto aC
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gX {
		goto aC
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gY
	if gY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aC:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	os = m.G41
	b7 = 136
	if g0 == gZ {
		Q = b7
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(os)))
	if ap == P {
		goto aD
	}
	ot = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if g1&67108864 == 0 {
		goto d0
	}
	ou = Fn563(m, ap, P)
	a = m.M
	dt = ou
bD:
	if dt == 0 {
		Q = b7
		goto r
	}
aD:
	g6 = m.G1
	Fn557(m, g6+41743, 136, g6+1090)
	a = m.M
	Fn558(m, aH, b+56, b+60, b+40)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g7 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g7 + 1
d1:
	oC = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[6])))
	oD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if g9 == 0 {
		goto d2
	}
	oE = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, i, g8)
	a = m.M
	q = oE
d3:
	b8 = 139
	if q != 0 {
		goto d4
	}
	ha = 0
	bk = ha
	bl = ha
	bm = b8
s:
	b9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	Fn544(m, bk)
	a = m.M
	Fn544(m, bl)
	a = m.M
	Fn659(m, b9, b+28, b+32, b+36)
	a = m.M
	Fn558(m, b9, b+16, b+20, b+24)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ht {
		goto bE
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hu
	if hu != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bE:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn559(m, b9, oQ, oR, oS)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn585(m, b9, oT, oU, oV)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	Q = bm
r:
	hv = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(hv)))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hv))) = oW
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ca == 0 {
		goto aE
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hw {
		goto aE
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hx
	if hx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aE:
	if cc == 0 {
		goto aF
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hy {
		goto aF
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hz
	if hz != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aF:
	if cb == 0 {
		d = Q
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hA {
		d = Q
		goto a
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hB
	if hB != 0 {
		d = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	d = Q
	goto a
de:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto d5
	}
	ok = m.G17
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_GivenExceptionMatches(m, gz, ol)
	a = m.M
	if om == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	do = Fn569(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	if do == 0 {
		goto g
	}
	O = do
	goto dg
dh:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gA {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gA + 1
d6:
	gB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gB {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gB + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	gC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gC {
		goto bF
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gD
	if gD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bF:
	gE = 3
	gF = b + 4
	bf = b1
	aI = b0
	goto di
dj:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b5 == 0 {
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gV {
		goto g
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gW
	if gW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto g
t:
	hC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hC {
		goto bG
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hD
	if hD != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bG:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cd == 0 {
		goto aG
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hE {
		goto aG
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hF
	if hF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hG {
		goto bH
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hH
	if hH != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bH:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hI
	ce = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ce == hI {
		goto aH
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hJ {
		goto aH
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hK
	if hK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aH:
	hL = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(hL)))
	oX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hL))) = oX
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hM
	cg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cf == hM {
		goto aI
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hN {
		goto aI
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hO
	if hO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aI:
	if ch == 0 {
		goto aJ
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hP {
		goto aJ
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hQ
	if hQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aJ:
	if cg == 0 {
		goto j
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hR {
		goto j
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hS
	if hS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto j
d0:
	ov = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if -1 < ow {
		goto u
	}
	if -1 < g1 {
		goto u
	}
	ox = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if ox&1073741824 == 0 {
		goto u
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if oy&64 == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ap)+172))
	if dq == 0 {
		goto d8
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if g2 < 1 {
		Q = b7
		goto r
	}
	g3 = g2
	dr = dq + 16
d9:
	oz = *(*int32)(unsafe.Add(a, uint32(dr)))
	if oz == P {
		goto aD
	}
	g4 = g3 + -1
	if g4 == 0 {
		Q = b7
		goto r
	}
	g3 = g4
	dr = dr + 4
	goto d9
u:
	oB = m.Env.PyErr_GivenExceptionMatches(m, ap, P)
	a = m.M
	dt = oB
	goto bD
d8:
	ds = ap
ea:
	if ds == 0 {
		goto eb
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ds)+128))
	if g5 != P {
		ds = g5
		goto ea
	}
	goto aD
eb:
	oA = m.G19
	dt = base.B2i32(P == oA)
	goto bD
d2:
	oF = m.Env.PyObject_GetAttr(m, i, g8)
	a = m.M
	q = oF
	goto d3
d4:
	hb = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[2])))
	du = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[12])))
	oH = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, oG, du, oH)
	a = m.M
	if bh == 0 {
		goto ec
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		aq = bh
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hc + 1
	aq = bh
bI:
	hf = Fn658(m, q, aq)
	a = m.M
	if hf < 0 {
		bk = q
		bl = aq
		bm = b8
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hg {
		goto bJ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hh
	if hh != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bJ:
	if hf == 0 {
		goto ed
	}
	hi = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[2])))
	dv = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[13])))
	oM = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, oL, dv, oM)
	a = m.M
	if bi == 0 {
		goto ee
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hj {
		ar = bi
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hj + 1
	ar = bi
bK:
	ho = Fn658(m, q, ar)
	a = m.M
	if ho < 0 {
		bk = q
		bl = ar
		bm = b8
		goto s
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hp {
		goto bL
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hq
	if hq != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bL:
	hr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hr {
		goto bM
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bM:
	if ho == 0 {
		goto t
	}
	bj = 0
	Fn595(m, i, bj, bj, bj)
	a = m.M
	bk = bj
	bl = bj
	bm = 140
	goto s
v:
	bk = q
	bl = 0
	bm = b8
	goto s
ec:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto ef
	}
	oI = m.G17
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, hd, oJ)
	a = m.M
	if oK == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	he = Fn569(m, du)
	a = m.M
	if he == 0 {
		goto v
	}
	aq = he
	goto bI
ed:
	hm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hm {
		goto t
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hn
	if hn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto t
ee:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto eg
	}
	oN = m.G17
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, hk, oO)
	a = m.M
	if oP == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	hl = Fn569(m, dv)
	a = m.M
	if hl != 0 {
		ar = hl
		goto bK
	}
	goto v
dI:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto bN
	}
	o0 = m.G17
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.Env.PyErr_GivenExceptionMatches(m, hV, o1)
	a = m.M
	if o2 != 0 {
		goto eh
	}
	A = 141
	goto f
bN:
	dx = Fn569(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dx
	if dx != 0 {
		E = dx
		goto dK
	}
	A = 141
	goto f
eh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
dL:
	hW = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= hW {
		hX = hW
		goto dM
	}
	d = 141
	goto a
bA:
	i4 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[2])))
	dK = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[14])))
	pQ = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, pP, dK, pQ)
	a = m.M
	if bw == 0 {
		goto ei
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < i5 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = i5 + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	F = bw
ek:
	pU = m.G12
	if F == pU {
		goto bO
	}
	pV = m.G11
	if F == pV {
		goto bO
	}
	pW = m.G5
	if F != pW {
		goto el
	}
bO:
	pX = m.G12
	i8 = base.B2i32(F == pX)
em:
	i9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i9 {
		goto bP
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ja
	if ja != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bP:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jb
	if i8 == jb {
		goto bQ
	}
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	dM = pY
en:
	at = *(*int32)(unsafe.Add(a, uint32(dM)))
	if at == 0 {
		goto eo
	}
	pZ = m.G5
	if at != pZ {
		goto ep
	}
eo:
	jc = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if jc != 0 {
		dM = jc
		goto en
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dN
	jf = dN
eq:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jf
	jh = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[2])))
	dP = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[14])))
	p2 = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, p1, dP, p2)
	a = m.M
	if bx == jg {
		goto er
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ji {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ji + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	T = bx
et:
	p6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p7 = m.G22
	if p6 == p7 {
		goto eu
	}
	jo = -2147483646
	jp = aA
	by = T
	aS = 0
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	bz = Fn587(m, by, jp, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	if aS == 0 {
		goto aK
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jq {
		goto aK
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jr
	if jr != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < js {
		goto bR
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jt
	if jt != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bz != 0 {
		goto ew
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jF = p8
	jG = p9
ex:
	cw = 0
	Fn544(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	Fn544(m, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	Fn544(m, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cw
	qd = m.G41
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = Fn556(m, aR, qe)
	a = m.M
	if qf != 0 {
		goto ey
	}
	jU = 150
ez:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn559(m, aR, qs, qt, qu)
	a = m.M
	d = jU
	goto a
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	h2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h2 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = h2 + 1
eA:
	dA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	h3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < h3 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = h3 + 1
eB:
	o9 = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	h4 = o9
	goto dQ
h:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ix
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co == ix {
		goto aL
	}
	iy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iy {
		goto aL
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iz
	if iz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aL:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	iA = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	pk = m.G41
	iB = 143
	if iA == dD {
		dJ = iB
		goto bS
	}
	S = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	z = *(*int32)(unsafe.Add(a, uint32(pk)))
	if S == z {
		goto eC
	}
	pl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pl)+84))
	if iC&67108864 == 0 {
		goto eD
	}
	pm = Fn563(m, S, z)
	a = m.M
	dI = pm
bT:
	if dI == 0 {
		dJ = iB
		goto bS
	}
eC:
	iJ = m.G1
	Fn557(m, iJ+41743, 143, iJ+1090)
	a = m.M
	Fn558(m, aL, b+40, b+56, b+60)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iK {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iK + 1
eE:
	pt = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[6])))
	pu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if iM == 0 {
		goto eF
	}
	pv = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, r, iL)
	a = m.M
	l = pv
eG:
	bs = 146
	if l != 0 {
		goto eH
	}
	iV = 0
	iW = bs
eI:
	bt = iV
	bu = 0
	bv = iW
w:
	cq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	Fn544(m, bu)
	a = m.M
	Fn544(m, bt)
	a = m.M
	Fn659(m, cq, b+24, b+20, b+16)
	a = m.M
	Fn558(m, cq, b+36, b+32, b+28)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iX {
		goto bU
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iY
	if iY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bU:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn559(m, cq, pB, pC, pD)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	pF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn585(m, cq, pE, pF, pG)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	dJ = bv
bS:
	pH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn559(m, aL, pH, pI, pJ)
	a = m.M
	d = dJ
	goto a
dR:
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 == 0 {
		goto eJ
	}
	pc = m.G17
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.Env.PyErr_GivenExceptionMatches(m, h8, pd)
	a = m.M
	if pe == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	dC = Fn569(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dC
	if dC == 0 {
		goto h
	}
	R = dC
	goto dT
dU:
	ci = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < h9 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = h9 + 1
eK:
	ia = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ia {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ia + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ib {
		goto bV
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ic
	if ic != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bV:
	id = 3
	ie = b + 4
	bp = cj
	aM = ci
	goto dV
dW:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cn == 0 {
		goto h
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iv {
		goto h
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iw
	if iw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto h
x:
	i1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i1 {
		goto bW
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i2
	if i2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bW:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn544(m, pK)
	a = m.M
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i3
	Fn544(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i3
	pL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn544(m, pL)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn559(m, aL, pM, pN, pO)
	a = m.M
	goto bA
eM:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iZ {
		goto x
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i0
	if i0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto x
eD:
	pn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	po = *(*int32)(unsafe.Add(a, uint32(pn)+84))
	if -1 < po {
		goto y
	}
	if -1 < iC {
		goto y
	}
	pp = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if pp&1073741824 == 0 {
		goto y
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if pq&64 == 0 {
		goto y
	}
	iD = 1
	if S == z {
		br = iD
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if dE == 0 {
		goto eN
	}
	iE = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if 1 <= iE {
		goto eO
	}
	iI = 0
eP:
	dI = iI
	goto bT
y:
	ps = m.Env.PyErr_GivenExceptionMatches(m, S, z)
	a = m.M
	dI = ps
	goto bT
l:
	iI = br
	goto eP
eN:
	dH = S
eQ:
	if dH == 0 {
		goto eR
	}
	iH = *(*int32)(unsafe.Add(a, uint32(dH)+128))
	if iH != z {
		dH = iH
		goto eQ
	}
	br = iD
	goto l
eO:
	dF = dE + 16
	dG = iE + -1
eS:
	iF = *(*int32)(unsafe.Add(a, uint32(dF)))
	iG = base.B2i32(iF == z)
	if iF == z {
		br = iG
		goto l
	}
	if dG != 0 {
		dF = dF + 4
		dG = dG + -1
		goto eS
	}
	br = iG
	goto l
eR:
	pr = m.G19
	br = base.B2i32(z == pr)
	goto l
eF:
	pw = m.Env.PyObject_GetAttr(m, r, iL)
	a = m.M
	l = pw
	goto eG
eH:
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[9])))
	aN = Fn561(m, py)
	a = m.M
	if aN == 0 {
		bt = 0
		bu = l
		bv = bs
		goto w
	}
	iN = Fn658(m, l, aN)
	a = m.M
	if iN < 0 {
		bt = aN
		bu = l
		bv = bs
		goto w
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iO {
		goto bX
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iP
	if iP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bX:
	if iN == 0 {
		goto eM
	}
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[10])))
	aO = Fn561(m, pA)
	a = m.M
	if aO == 0 {
		bt = 0
		bu = l
		bv = bs
		goto w
	}
	iQ = Fn658(m, l, aO)
	a = m.M
	if iQ < 0 {
		bt = aO
		bu = l
		bv = bs
		goto w
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iR {
		goto bY
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iS
	if iS != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bY:
	iT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iT {
		goto bZ
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iU
	if iU != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bZ:
	if iQ == 0 {
		goto x
	}
	cp = 0
	Fn595(m, r, cp, cp, cp)
	a = m.M
	iV = cp
	iW = 147
	goto eI
ei:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto b0
	}
	pR = m.G17
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_GivenExceptionMatches(m, i6, pS)
	a = m.M
	if pT != 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	d = 148
	goto a
b0:
	dL = Fn569(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	if dL != 0 {
		F = dL
		goto ek
	}
	d = 148
	goto a
eT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
el:
	i7 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= i7 {
		i8 = i7
		goto em
	}
	d = 148
	goto a
bQ:
	if o == 0 {
		goto aM
	}
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto aM
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	if ai == 0 {
		goto aN
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jZ {
		goto aN
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j0
	if j0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	if p == 0 {
		goto aO
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j1 {
		goto aO
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = j2
	if j2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	if f == 0 {
		goto aP
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j3 {
		goto aP
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = j4
	if j4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aP:
	if J == 0 {
		goto aQ
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j5 {
		goto aQ
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j6
	if j6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	if g == 0 {
		H = k
		goto e
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j7 {
		H = k
		goto e
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j8
	if j8 != 0 {
		H = k
		goto e
	}
	lO = k
	goto a0
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	jd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jd {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = jd + 1
eU:
	dO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dO
	je = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < je {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = je + 1
eV:
	p0 = m.Env.PyException_GetTraceback(m, at)
	a = m.M
	jf = p0
	goto eq
b1:
	jE = 0
	jF = jE
	jG = jE
	goto ex
er:
	jj = m.Env.PyErr_Occurred(m)
	a = m.M
	if jj == 0 {
		goto eW
	}
	p3 = m.G17
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_GivenExceptionMatches(m, jj, p4)
	a = m.M
	if p5 == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eW:
	dQ = Fn569(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dQ
	if dQ == 0 {
		goto b1
	}
	T = dQ
	goto et
eu:
	cr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jk {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jk + 1
eX:
	jl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jl {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jl + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cs
	jm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jm {
		goto b2
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jn
	if jn != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b2:
	jo = 3
	jp = b + 4
	by = cs
	aS = cr
	goto ev
ew:
	ju = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ju {
		goto b3
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jv
	if jv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	qa = m.G5
	jw = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < jw {
		goto eZ
	}
	qb = m.G5
	*(*int32)(unsafe.Add(a, uint32(qb))) = jw + 1
eZ:
	jx = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(jx)))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(jx))) = qc
	cu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ct == 0 {
		goto aR
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jy {
		goto aR
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jz
	if jz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aR:
	if cv == 0 {
		goto aS
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jA {
		goto aS
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jB
	if jB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aS:
	if cu == 0 {
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jC {
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jD
	if jD == 0 {
		cz = cu
		goto S
	}
	goto b
e0:
	jV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jV {
		goto b4
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jW
	if jW != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b4:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn544(m, qv)
	a = m.M
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dV
	Fn544(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dV
	qw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn544(m, qw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dV
	qx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn559(m, aR, qx, qy, qz)
	a = m.M
	goto bQ
ey:
	jH = m.G1
	Fn557(m, jH+41743, 150, jH+1090)
	a = m.M
	Fn558(m, aR, b+60, b+40, b+56)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jI {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = jI + 1
e1:
	qg = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[6])))
	qh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if jK == 0 {
		goto e2
	}
	qi = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, s, jJ)
	a = m.M
	U = qi
e3:
	dR = 153
	if U != 0 {
		goto e4
	}
	jQ = 0
	jR = dR
e5:
	dS = 0
	dT = jQ
	dU = jR
b5:
	cy = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	Fn544(m, dS)
	a = m.M
	Fn544(m, dT)
	a = m.M
	Fn659(m, cy, b+28, b+32, b+36)
	a = m.M
	Fn558(m, cy, b+16, b+20, b+24)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jS {
		goto b6
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jT
	if jT != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b6:
	qm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	qn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn559(m, cy, qm, qn, qo)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn585(m, cy, qp, qq, qr)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	jU = dU
	goto ez
e2:
	qj = m.Env.PyObject_GetAttr(m, s, jJ)
	a = m.M
	U = qj
	goto e3
e4:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[15])))
	aT = Fn561(m, ql)
	a = m.M
	if aT == 0 {
		dS = U
		dT = 0
		dU = dR
		goto b5
	}
	jL = Fn658(m, U, aT)
	a = m.M
	if jL < 0 {
		dS = U
		dT = aT
		dU = dR
		goto b5
	}
	jM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jM {
		goto b7
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jN
	if jN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b7:
	jO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jO {
		goto b8
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jP
	if jP != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
b8:
	if jL == 0 {
		goto e0
	}
	cx = 0
	Fn595(m, s, cx, cx, cx)
	a = m.M
	jQ = cx
	jR = 154
	goto e5
cW:
	qH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+84))
	if -1 < qI {
		goto z
	}
	if -1 < kz {
		goto z
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if qJ&1073741824 == 0 {
		goto z
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if qK&64 == 0 {
		goto z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(au)+172))
	if dW == 0 {
		goto e6
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	if kA < 1 {
		Z = A
		goto m
	}
	kB = kA
	dX = dW + 16
e7:
	qL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if qL == V {
		goto ab
	}
	kC = kB + -1
	if kC == 0 {
		Z = A
		goto m
	}
	kB = kC
	dX = dX + 4
	goto e7
z:
	qN = m.Env.PyErr_GivenExceptionMatches(m, au, V)
	a = m.M
	dZ = qN
	goto a8
e6:
	dY = au
e8:
	if dY == 0 {
		goto e9
	}
	kD = *(*int32)(unsafe.Add(a, uint32(dY)+128))
	if kD != V {
		dY = kD
		goto e8
	}
	goto ab
e9:
	qM = m.G19
	dZ = base.B2i32(V == qM)
	goto a8
cY:
	qR = m.Env.PyObject_GetAttr(m, l0, kG)
	a = m.M
	W = qR
	goto cZ
c0:
	qS = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[16])))
	qT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qT)+76))
	if kK == 0 {
		goto fa
	}
	qU = m.T0[kK].(func(*base.Module, int32, int32, int32) int32)(m, y, kJ, W)
	a = m.M
	kL = qU
fb:
	if kL < 0 {
		Y = W
		bA = kI
		goto n
	}
	kM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kM {
		goto b9
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kN
	if kN != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b9:
	qW = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[4])))
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if kP == 0 {
		goto fc
	}
	qY = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, l1, kO)
	a = m.M
	X = qY
fd:
	kQ = 158
	if X != 0 {
		goto fe
	}
	Y = 0
	bA = kQ
	goto n
fa:
	qV = m.Env.PyObject_SetAttr(m, y, kJ, W)
	a = m.M
	kL = qV
	goto fb
fc:
	qZ = m.Env.PyObject_GetAttr(m, l1, kO)
	a = m.M
	X = qZ
	goto fd
fe:
	q0 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[17])))
	q1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(q1)+76))
	if kS == 0 {
		goto ff
	}
	q2 = m.T0[kS].(func(*base.Module, int32, int32, int32) int32)(m, y, kR, X)
	a = m.M
	kT = q2
fg:
	if kT < 0 {
		Y = X
		bA = kQ
		goto n
	}
	kU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kU {
		goto ca
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kV
	if kV != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ca:
	cG = 0
	Fn595(m, y, cG, cG, cG)
	a = m.M
	Y = cG
	bA = 159
	goto n
ff:
	q3 = m.Env.PyObject_SetAttr(m, y, kR, X)
	a = m.M
	kT = q3
	goto fg
c2:
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < k2 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = k2 + 1
fh:
	bC = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bC != 0 {
		goto fi
	}
	d1 = 0
cb:
	aW = d1
	aX = d0
	d2 = G
	goto c3
fi:
	k3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < k3 {
		d1 = bC
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = k3 + 1
	d1 = bC
	goto cb
cq:
	q9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(q9)+84))
	if lr&67108864 == 0 {
		goto fj
	}
	ra = Fn563(m, ax, aa)
	a = m.M
	d7 = ra
cc:
	if d7 == 0 {
		ab = bD
		ac = aw
		goto d
	}
cd:
	lw = *(*int32)(unsafe.Add(a, uint32(I)+88))
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = lx
	if lw == lx {
		goto B
	}
	cM = lw
	goto cr
fj:
	rb = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+84))
	if -1 < rc {
		goto A
	}
	if -1 < lr {
		goto A
	}
	rd = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if rd&1073741824 == 0 {
		goto A
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if re&64 == 0 {
		goto A
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)+172))
	if d4 == 0 {
		goto fk
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if ls < 1 {
		ab = bD
		ac = aw
		goto d
	}
	d5 = d4 + 16
	lt = ls
fl:
	rf = *(*int32)(unsafe.Add(a, uint32(d5)))
	if rf == aa {
		goto cd
	}
	lu = lt + -1
	if lu == 0 {
		ab = bD
		ac = aw
		goto d
	}
	d5 = d5 + 4
	lt = lu
	goto fl
A:
	rh = m.Env.PyErr_GivenExceptionMatches(m, ax, aa)
	a = m.M
	d7 = rh
	goto cc
fk:
	d6 = ax
fm:
	if d6 == 0 {
		goto fn
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d6)+128))
	if lv != aa {
		d6 = lv
		goto fm
	}
	goto cd
fn:
	rg = m.G19
	d7 = base.B2i32(aa == rg)
	goto cc
cs:
	rm = m.Env.PyObject_GetAttr(m, l0, lP)
	a = m.M
	j = rm
	goto ct
cu:
	rn = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[18])))
	ro = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if lS == 0 {
		goto fo
	}
	rp = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, l1, lR)
	a = m.M
	n = rp
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	if n != 0 {
		goto fq
	}
	mz = j
	mA = 163
	goto cv
fo:
	rq = m.Env.PyObject_GetAttr(m, l1, lR)
	a = m.M
	n = rq
	goto fp
fq:
	ad = 0
aT:
	lT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lT {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = lT + 1
fr:
	rr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rs = m.G22
	if rr == rs {
		goto fs
	}
	ay = j
	cP = aA
	cQ = -2147483647
	ae = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ru
	e = Fn587(m, ay, cP, cQ)
	a = m.M
	if ae == 0 {
		goto aV
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lY {
		goto aV
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lZ
	if lZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aV:
	l2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < l2 {
		goto ce
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = l3
	if l3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ce:
	l4 = 164
	if e != 0 {
		goto ft
	}
	cU = 0
	ef = ad
	eg = l4
cf:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ml
	bI = cU
	ms = ef
	mt = j
	mu = eg
	mv = H
	mw = n
	goto a2
fu:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	mo = m.G5
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < mp {
		mr = mo
		goto fv
	}
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(mq))) = mp + 1
	mr = mq
fv:
	a0 = n
	ei = b
	a1 = e
	a2 = j
	a3 = B
	ej = mr
	a4 = H
	goto a1
fs:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < lU {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = lU + 1
fw:
	lV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lV {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = lV + 1
fx:
	eb = 2
	ec = b + 4
	lW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lW {
		ay = bE
		cP = ec
		cQ = eb
		ae = bF
		goto aU
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lX
	if lX != 0 {
		ay = bE
		cP = ec
		cQ = eb
		ae = bF
		goto aU
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ay = bE
	cP = ec
	cQ = eb
	ae = bF
	goto aU
fy:
	mm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mm {
		ad = e
		goto aT
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mn
	if mn != 0 {
		ad = e
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	ad = e
	goto aT
ft:
	l5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l5 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l5 + 1
fz:
	if ad == 0 {
		goto aW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < l6 {
		goto aW
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l7
	if l7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aW:
	rv = m.G12
	if e == rv {
		goto cg
	}
	rw = m.G11
	if e == rw {
		goto cg
	}
	rx = m.G5
	if e != rx {
		goto fA
	}
cg:
	ry = m.G12
	l9 = base.B2i32(e == ry)
fB:
	ma = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ma {
		goto ch
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mb
	if mb != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ch:
	if l9 == 0 {
		goto fu
	}
	mc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = mc + 1
fC:
	rz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	rA = m.G22
	if rz == rA {
		goto fD
	}
	az = n
	cR = aA
	af = 0
	cS = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	cT = Fn587(m, az, cR, cS)
	a = m.M
	if af == 0 {
		goto aY
	}
	mh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mh {
		goto aY
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mi
	if mi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	mj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mj {
		goto ci
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mk
	if mk != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ci:
	if cT != 0 {
		goto fy
	}
	cU = 0
	ef = e
	eg = 165
	goto cf
fA:
	l8 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= l8 {
		l9 = l8
		goto fB
	}
	cU = e
	ef = e
	eg = l4
	goto cf
fD:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	md = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < md {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = md + 1
fE:
	me = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < me {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = me + 1
fF:
	ed = 2
	ee = b + 4
	mf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mf {
		az = bG
		cR = ee
		af = bH
		cS = ed
		goto aX
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mg
	if mg != 0 {
		az = bG
		cR = ee
		af = bH
		cS = ed
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	az = bG
	cR = ee
	af = bH
	cS = ed
	goto aX
}
func Fn876(m *base.Module) int32 {
	a := m.M
	var dK, b, by, c, a6, dL, dM, dN, dO, dP, bz, ao, dQ, dR, dS, dT int32
	var dU, dV, bA, ap, dW, dX, dY, dZ, d0, d1, bB, a7, d2, d3, d4, d5 int32
	var d6, bC, a8, d7, d8, d9, ea, eb, bD, t, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, bE, aq, el, em, en, eo, ep, eq, bF, H, er, es, et int32
	var eu, ev, ew, ex, ey, bG, T, ez, eA, eB, eC, eD, eE, bH, U, eF int32
	var eG, eH, eI, eJ, eK, eL, bI, V, eM, eN, eO, eP, eQ, eR, eS, bJ int32
	var ar, eT, eU, eV, eW, eX, eY, bK, u, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, bL, W, e8, e9, fa, fb, fc, fd, fe, bM, X, ff, fg, fh int32
	var fi, fj, fk, fl, bN, n, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var bO, Y, fw, fx, fy, fz, fA, fB, fC, bP, a9, fD, fE, fF, fG, fH int32
	var bQ, Z, fI, fJ, fK, fL, fM, fN, fO, bR, v, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, bS, ba, fY, fZ, f0, f1, f2, bT, as, f3, f4, f5 int32
	var f6, f7, f8, bU, aa, f9, ga, gb, gc, gd, ge, gf, bV, at, gg, gh int32
	var gi, gj, gk, gl, bW, au, gm, gn, gp, gq, gr, gs, bX, f, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bY, av, gI int32
	var gJ, gK, gL, gM, gN, bZ, aw, gO, gP, gQ, gR, gS, gT, b0, d, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, b1, ax, hc, hd, he, hf, hg, hh, b2, ay, hi, hj, hk, hl, hm int32
	var hn, b3, I, ho, hp, hq, hr, hs, ht, hu, hv, b4, az, hw, hx, hy int32
	var hz, hA, hB, b5, ab, hC, hD, hE, hF, hG, hH, hI, b6, aA, hJ, hK int32
	var hL, hM, hN, hO, b7, ac, hP, hQ, hR, hS, hT, hU, hV, b8, aB, hW int32
	var hX, hY, hZ, h0, h1, b9, w, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ca, x, ib, ic, id, ie, ig, ih, ii, ij, ik, cb, g, il, im, in int32
	var io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, cc, aC, iz, iA, iB int32
	var iC, iD, iE, cd, h, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, ce, aD, iS, iT, iU, iV, iW, iX, cf, i, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, cg, k, jb, jc, jd, je, jf int32
	var jg, jh, ji, jj, jk, jl, ch, o, jm, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, ci, e, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, cj, y, jN, jO, jP, jQ, jR, jS, jT, jU, ck int32
	var aE, jV, jW, jX, jY, jZ, j0, cl, p, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, cm, z, kb, kc, kd, ke, kf, kg, kh, ki, kj, cn, aF int32
	var kk, kl, km, kn, ko, kp, co, aG, kq, kr, ks, kt, ku, kv, cp, aH int32
	var kw, kx, ky, kz, kA, kB, cq, aI, kC, kD, kE, kF, kG, kH, cr, aJ int32
	var kI, kJ, kK, kL, kM, kN, cs, aK, kO, kP, kQ, kR, kS, kT, ct, bb int32
	var kU, kV, kW, kX, kY, cu, bc, kZ, k0, k1, k2, k3, cv, bd, k4, k5 int32
	var k6, k7, k8, cw, ad, k9, la, lb, lc, ld, le, lf, cx, be, lg, lh int32
	var li, lj, lk, cy, bf, ll, lm, ln, lo, lp, cz, bg, lq, lr, ls, lt int32
	var lu, cA, aL, lv, lw, lx, ly, lz, lA, cB, ae, lB, lC, lD, lE, lF int32
	var lG, lH, cC, af, lI, lJ, lK, lL, lM, lN, lO, cD, bh, lP, lQ, lR int32
	var lS, lT, cE, bi, lU, lV, lW, lX, lY, cF, aM, lZ, l0, l1, l2, l3 int32
	var l4, cG, aN, l5, l6, l7, l8, l9, ma, cH, ag, mb, mc, md, me, mf int32
	var mg, mh, cI, aO, mi, mj, mk, ml, mm, mn, cJ, bj, mo, mp, mq, mr int32
	var ms, cK, aP, mt, mu, mv, mw, mx, my, cL, aQ, mz, mA, mB, mC, mD int32
	var mE, cM, aR, mF, mG, mH, mI, mJ, mK, cN, A, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, cO, aS, mU, mV, mW, mX, mY, mZ, cP, ah, m0, m1 int32
	var m2, m3, m4, m5, m6, cQ, ai, m7, m8, m9, na, nb, nc, nd, cR, aT int32
	var ne, nf, ng, nh, ni, nj, cS, aU, nk, nl, nm, nn, no, np, cT, aV int32
	var nq, nr, ns, nt, nu, nv, cU, bk, nw, nx, ny, nz, nA, cV, bl, nB int32
	var nC, nD, nE, nF, cW, bm, nG, nH, nI, nJ, nK, cX, bn, nL, nM, nN int32
	var nO, nP, cY, bo, nQ, nR, nS, nT, nU, cZ, bp, nV, nW, nX, nY, nZ int32
	var c0, bq, n0, n1, n2, n3, n4, c1, aW, n5, n6, n7, n8, n9, oa, c2 int32
	var aX, ob, oc, od, oe, of, og, c3, J, oh, oi, oj, ok, ol, om, on int32
	var oo, c4, B, op, oq, or, os, ot, ou, ov, ow, ox, c5, K, oy, oz int32
	var oA, oB, oC, oD, oE, oF, c6, aj, oG, oH, oI, oJ, oK, oL, oM, c7 int32
	var L, oN, oO, oP, oQ, oR, oS, oT, oU, c8, C, oV, oW, oX, oY, oZ int32
	var o0, o1, o2, o3, c9, N, o4, o5, o6, o7, o8, o9, pa, pb, da, ak int32
	var pc, pd, pe, pf, pg, ph, pi, db, aY, pj, pk, pl, pm, pn, po, dc int32
	var aZ, pp, pq, pr, ps, pt, pu, dd, a0, pv, pw, px, py, pz, pA, de int32
	var O, pB, pC, pD, pE, pF, pG, pH, pI, df, P, pJ, pK, pL, pM, pN int32
	var pO, pP, pQ, dg, Q, pR, pS, pT, pU, pV, pW, pX, pY, dh, br, pZ int32
	var p0, p1, p2, p3, di, bs, p4, p5, p6, p7, p8, dj, bt, p9, qa, qb int32
	var qc, qd, dk, al, qe, qf, qg, qh, qi, qj, qk, dl, am, ql, qm, qn int32
	var qo, qp, qq, qr, dm, an, qs, qt, qu, qv, qw, qx, qy, dn, a1, qz int32
	var qA, qB, qC, qD, qE, do, a2, qF, qG, qH, qI, qJ, qK, dp, a3, qL int32
	var qM, qN, qO, qP, qQ, dq, a4, qR, qS, qT, qU, qV, qW, dr, R, qX int32
	var qY, qZ, q0, q1, q2, q3, q4, ds, q, q5, q6, q7, q8, q9, ra, rb int32
	var rc, rd, re, dt, D, rf, rg, rh, ri, rj, rk, rl, rm, rn, du, S int32
	var ro, rp, rq, rr, rs, rt, ru, rv, dv, E, rw, rx, ry, rz, rA, rB int32
	var rC, rD, rE, dw, j, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP int32
	var rQ, dx, bu, rR, rS, rT, rU, rV, dy, a5, rW, rX, rY, rZ, r0, r1 int32
	var dz, F, r2, r3, r4, r5, r6, r7, r8, r9, sa, dA, r, sb, sc, sd int32
	var se, sf, sg, sh, si, sj, sk, dB, G, sl, sm, sn, so, sp, sq, sr int32
	var ss, st, dC, s, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, dD, l int32
	var sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, dE, dF, dG, bw, dH int32
	var bx, dI, dJ, bv int32
	var sP, sQ, sR, sS int64
	dK = m.G0
	b = dK - 592
	m.G0 = b
	by = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bv = by
		goto b
	}
	a6 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[22])))
	dO = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[23])))
	dP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[24])))
	bz = Fn898(m, b+524, b+528, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25]))) = bz
	if bz == 0 {
		goto a
	}
	ao = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[22])))
	dU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[29])))
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[30])))
	bA = Fn898(m, b+520, b+528, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[31]))) = bA
	if bA == 0 {
		goto a
	}
	ap = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[22])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[29])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[34])))
	bB = Fn898(m, b+516, b+528, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[35]))) = bB
	if bB == 0 {
		goto a
	}
	a7 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[22])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[37])))
	d6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[38])))
	bC = Fn898(m, b+512, b+528, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[39]))) = bC
	if bC == 0 {
		goto a
	}
	a8 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[22])))
	ea = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[41])))
	eb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[42])))
	bD = Fn898(m, b+508, b+528, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[43]))) = bD
	if bD == 0 {
		goto a
	}
	t = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	bE = Fn898(m, b+504, b+528, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))) = bE
	if bE == 0 {
		goto a
	}
	aq = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = el
	em = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = em
	en = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22])))
	ep = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[47])))
	eq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[53])))
	bF = Fn898(m, b+500, b+528, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[54]))) = bF
	if bF == 0 {
		goto a
	}
	H = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = er
	es = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = es
	et = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	bG = Fn898(m, b+496, b+528, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60]))) = bG
	if bG == 0 {
		goto a
	}
	T = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eA
	sP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = sP
	eB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	eD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	eE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	bH = Fn898(m, b+492, b+528, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[65]))) = bH
	if bH == 0 {
		goto a
	}
	U = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[22])))
	eK = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	eL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70])))
	bI = Fn898(m, b+488, b+528, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[71]))) = bI
	if bI == 0 {
		goto a
	}
	V = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	eR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[73])))
	eS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	bJ = Fn898(m, b+484, b+528, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[75]))) = bJ
	if bJ == 0 {
		goto a
	}
	ar = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[22])))
	eX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	eY = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[78])))
	bK = Fn898(m, b+480, b+528, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[79]))) = bK
	if bK == 0 {
		goto a
	}
	u = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	bL = Fn898(m, b+476, b+528, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87]))) = bL
	if bL == 0 {
		goto a
	}
	W = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	fd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[90])))
	fe = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	bM = Fn898(m, b+472, b+528, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[92]))) = bM
	if bM == 0 {
		goto a
	}
	X = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	fk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	fl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	bN = Fn898(m, b+468, b+528, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99]))) = bN
	if bN == 0 {
		goto a
	}
	n = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	fv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	bO = Fn898(m, b+464, b+528, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107]))) = bO
	if bO == 0 {
		goto a
	}
	Y = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	fB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	fC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[112])))
	bP = Fn898(m, b+460, b+528, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[113]))) = bP
	if bP == 0 {
		goto a
	}
	a9 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	fG = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[115])))
	fH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[116])))
	bQ = Fn898(m, b+456, b+528, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[117]))) = bQ
	if bQ == 0 {
		goto a
	}
	Z = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	fN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[120])))
	fO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[121])))
	bR = Fn898(m, b+452, b+528, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[122]))) = bR
	if bR == 0 {
		goto a
	}
	v = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	fW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	fX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	bS = Fn898(m, b+448, b+528, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129]))) = bS
	if bS == 0 {
		goto a
	}
	ba = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[22])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[131])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[132])))
	bT = Fn898(m, b+444, b+528, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[133]))) = bT
	if bT == 0 {
		goto a
	}
	as = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[22])))
	f7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[135])))
	f8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[136])))
	bU = Fn898(m, b+440, b+528, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[137]))) = bU
	if bU == 0 {
		goto a
	}
	aa = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	ge = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[140])))
	gf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[141])))
	bV = Fn898(m, b+436, b+528, gd, ge, gf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[142]))) = bV
	if bV == 0 {
		goto a
	}
	at = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[22])))
	gk = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	gl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[145])))
	bW = Fn898(m, b+432, b+528, gj, gk, gl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[146]))) = bW
	if bW == 0 {
		goto a
	}
	au = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[22])))
	gr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[149])))
	gs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[150])))
	bX = Fn898(m, b+428, b+528, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[151]))) = bX
	if bX == 0 {
		goto a
	}
	f = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	gG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	gH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	bY = Fn898(m, b+424, b+528, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161]))) = bY
	if bY == 0 {
		goto a
	}
	av = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[22])))
	gM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[163])))
	gN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[164])))
	bZ = Fn898(m, b+420, b+528, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[165]))) = bZ
	if bZ == 0 {
		goto a
	}
	aw = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[22])))
	gS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[167])))
	gT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[168])))
	b0 = Fn898(m, b+416, b+528, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[169]))) = b0
	if b0 == 0 {
		goto a
	}
	d = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	ha = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	hb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	b1 = Fn898(m, b+412, b+528, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181]))) = b1
	if b1 == 0 {
		goto a
	}
	ax = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[22])))
	hg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[183])))
	hh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[184])))
	b2 = Fn898(m, b+408, b+528, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[185]))) = b2
	if b2 == 0 {
		goto a
	}
	ay = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[22])))
	hm = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[187])))
	hn = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[188])))
	b3 = Fn898(m, b+404, b+528, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[189]))) = b3
	if b3 == 0 {
		goto a
	}
	I = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	hu = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[192])))
	hv = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[193])))
	b4 = Fn898(m, b+400, b+528, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[194]))) = b4
	if b4 == 0 {
		goto a
	}
	az = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[22])))
	hA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[196])))
	hB = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[197])))
	b5 = Fn898(m, b+396, b+528, hz, hA, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[198]))) = b5
	if b5 == 0 {
		goto a
	}
	ab = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22])))
	hH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[200])))
	hI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[201])))
	b6 = Fn898(m, b+392, b+528, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[202]))) = b6
	if b6 == 0 {
		goto a
	}
	aA = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	hN = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[204])))
	hO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[205])))
	b7 = Fn898(m, b+388, b+528, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[206]))) = b7
	if b7 == 0 {
		goto a
	}
	ac = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22])))
	hU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[208])))
	hV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[209])))
	b8 = Fn898(m, b+384, b+528, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[210]))) = b8
	if b8 == 0 {
		goto a
	}
	aB = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[22])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[212])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[213])))
	b9 = Fn898(m, b+380, b+528, hZ, h0, h1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[214]))) = b9
	if b9 == 0 {
		goto a
	}
	w = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	h9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218])))
	ia = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
	ca = Fn898(m, b+376, b+528, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[220]))) = ca
	if ca == 0 {
		goto a
	}
	x = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	ij = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[223])))
	ik = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[224])))
	cb = Fn898(m, b+372, b+528, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225]))) = cb
	if cb == 0 {
		goto a
	}
	g = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = il
	im = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = im
	in = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = in
	io = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = is
	it = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	ix = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	iy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	cc = Fn898(m, b+368, b+528, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231]))) = cc
	if cc == 0 {
		goto a
	}
	aC = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[22])))
	iD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[233])))
	iE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[234])))
	cd = Fn898(m, b+364, b+528, iC, iD, iE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[235]))) = cd
	if cd == 0 {
		goto a
	}
	h = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iN
	sQ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = sQ
	iO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	iQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	iR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	ce = Fn898(m, b+360, b+528, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242]))) = ce
	if ce == 0 {
		goto a
	}
	aD = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[22])))
	iW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[244])))
	iX = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[245])))
	cf = Fn898(m, b+356, b+528, iV, iW, iX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[246]))) = cf
	if cf == 0 {
		goto a
	}
	i = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	ja = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	cg = Fn898(m, b+352, b+528, i8, i9, ja, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252]))) = cg
	if cg == 0 {
		goto a
	}
	k = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	jj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254])))
	jk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	jl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jl
	ch = Fn898(m, b+348, b+528, ji, jj, jk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257]))) = ch
	if ch == 0 {
		goto a
	}
	o = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	ju = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	jv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	ci = Fn898(m, b+344, b+528, jt, ju, jv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261]))) = ci
	if ci == 0 {
		goto a
	}
	e = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	jL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	jM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	cj = Fn898(m, b+340, b+528, jK, jL, jM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268]))) = cj
	if cj == 0 {
		goto a
	}
	y = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jR
	sR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = base.I64_rotl(sR, int64(32))
	jS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	jT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[272])))
	jU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[273])))
	ck = Fn898(m, b+336, b+528, jS, jT, jU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[274]))) = ck
	if ck == 0 {
		goto a
	}
	aE = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[22])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[276])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[277])))
	cl = Fn898(m, b+332, b+528, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[278]))) = cl
	if cl == 0 {
		goto a
	}
	p = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	j9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	ka = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282])))
	cm = Fn898(m, b+328, b+528, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[283]))) = cm
	if cm == 0 {
		goto a
	}
	z = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	ki = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[288])))
	kj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[289])))
	cn = Fn898(m, b+324, b+528, kh, ki, kj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[290]))) = cn
	if cn == 0 {
		goto a
	}
	aF = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[22])))
	ko = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[292])))
	kp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[293])))
	co = Fn898(m, b+320, b+528, kn, ko, kp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[294]))) = co
	if co == 0 {
		goto a
	}
	aG = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[22])))
	ku = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[296])))
	kv = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[297])))
	cp = Fn898(m, b+316, b+528, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[298]))) = cp
	if cp == 0 {
		goto a
	}
	aH = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[22])))
	kA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[301])))
	kB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[302])))
	cq = Fn898(m, b+312, b+528, kz, kA, kB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[303]))) = cq
	if cq == 0 {
		goto a
	}
	aI = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[22])))
	kG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[90])))
	kH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[305])))
	cr = Fn898(m, b+308, b+528, kF, kG, kH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[306]))) = cr
	if cr == 0 {
		goto a
	}
	aJ = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[22])))
	kM = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[308])))
	kN = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[309])))
	cs = Fn898(m, b+304, b+528, kL, kM, kN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[310]))) = cs
	if cs == 0 {
		goto a
	}
	aK = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	kS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[312])))
	kT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[313])))
	ct = Fn898(m, b+300, b+528, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[314]))) = ct
	if ct == 0 {
		goto a
	}
	bb = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[22])))
	kX = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[316])))
	kY = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[317])))
	cu = Fn898(m, b+296, b+528, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[318]))) = cu
	if cu == 0 {
		goto a
	}
	bc = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[22])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[320])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[317])))
	cv = Fn898(m, b+292, b+528, k1, k2, k3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[321]))) = cv
	if cv == 0 {
		goto a
	}
	bd = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[323])))
	k8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[317])))
	cw = Fn898(m, b+288, b+528, k6, k7, k8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[324]))) = cw
	if cw == 0 {
		goto a
	}
	ad = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22])))
	le = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[327])))
	lf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[328])))
	cx = Fn898(m, b+284, b+528, ld, le, lf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[329]))) = cx
	if cx == 0 {
		goto a
	}
	be = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[22])))
	lj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[331])))
	lk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[332])))
	cy = Fn898(m, b+280, b+528, li, lj, lk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[333]))) = cy
	if cy == 0 {
		goto a
	}
	bf = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[22])))
	lo = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[335])))
	lp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[336])))
	cz = Fn898(m, b+276, b+528, ln, lo, lp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[337]))) = cz
	if cz == 0 {
		goto a
	}
	bg = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	lt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[339])))
	lu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[332])))
	cA = Fn898(m, b+272, b+528, ls, lt, lu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[340]))) = cA
	if cA == 0 {
		goto a
	}
	aL = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[22])))
	lz = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[342])))
	lA = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[343])))
	cB = Fn898(m, b+268, b+528, ly, lz, lA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[344]))) = cB
	if cB == 0 {
		goto a
	}
	ae = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	lG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[346])))
	lH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[347])))
	cC = Fn898(m, b+264, b+528, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[348]))) = cC
	if cC == 0 {
		goto a
	}
	af = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	lN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[350])))
	lO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[351])))
	cD = Fn898(m, b+260, b+528, lM, lN, lO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[352]))) = cD
	if cD == 0 {
		goto a
	}
	bh = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[22])))
	lS = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[354])))
	lT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[355])))
	cE = Fn898(m, b+256, b+528, lR, lS, lT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[356]))) = cE
	if cE == 0 {
		goto a
	}
	bi = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[22])))
	lX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[358])))
	lY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[332])))
	cF = Fn898(m, b+252, b+528, lW, lX, lY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[359]))) = cF
	if cF == 0 {
		goto a
	}
	aM = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[22])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[361])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[362])))
	cG = Fn898(m, b+248, b+528, l2, l3, l4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[363]))) = cG
	if cG == 0 {
		goto a
	}
	aN = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[22])))
	l9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[365])))
	ma = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[366])))
	cH = Fn898(m, b+244, b+528, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[367]))) = cH
	if cH == 0 {
		goto a
	}
	ag = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = md
	me = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	mg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[370])))
	mh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[371])))
	cI = Fn898(m, b+240, b+528, mf, mg, mh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[372]))) = cI
	if cI == 0 {
		goto a
	}
	aO = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[22])))
	mm = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[374])))
	mn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[375])))
	cJ = Fn898(m, b+236, b+528, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[376]))) = cJ
	if cJ == 0 {
		goto a
	}
	bj = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[22])))
	mr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[378])))
	ms = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[379])))
	cK = Fn898(m, b+232, b+528, mq, mr, ms, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[380]))) = cK
	if cK == 0 {
		goto a
	}
	aP = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[22])))
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[382])))
	my = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[383])))
	cL = Fn898(m, b+228, b+528, mw, mx, my, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[384]))) = cL
	if cL == 0 {
		goto a
	}
	aQ = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[22])))
	mD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[386])))
	mE = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[383])))
	cM = Fn898(m, b+224, b+528, mC, mD, mE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[387]))) = cM
	if cM == 0 {
		goto a
	}
	aR = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	mJ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[389])))
	mK = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[375])))
	cN = Fn898(m, b+220, b+528, mI, mJ, mK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[390]))) = cN
	if cN == 0 {
		goto a
	}
	A = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	mS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[392])))
	mT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[393])))
	cO = Fn898(m, b+216, b+528, mR, mS, mT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[394]))) = cO
	if cO == 0 {
		goto a
	}
	aS = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[22])))
	mY = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[396])))
	mZ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[397])))
	cP = Fn898(m, b+212, b+528, mX, mY, mZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[398]))) = cP
	if cP == 0 {
		goto a
	}
	ah = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	m5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[400])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[401])))
	cQ = Fn898(m, b+208, b+528, m4, m5, m6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[402]))) = cQ
	if cQ == 0 {
		goto a
	}
	ai = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = m8
	m9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
	nc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[404])))
	nd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[405])))
	cR = Fn898(m, b+204, b+528, nb, nc, nd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[406]))) = cR
	if cR == 0 {
		goto a
	}
	aT = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[22])))
	ni = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[408])))
	nj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[409])))
	cS = Fn898(m, b+200, b+528, nh, ni, nj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[410]))) = cS
	if cS == 0 {
		goto a
	}
	aU = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[22])))
	no = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[412])))
	np = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[413])))
	cT = Fn898(m, b+196, b+528, nn, no, np, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[414]))) = cT
	if cT == 0 {
		goto a
	}
	aV = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22])))
	nu = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[416])))
	nv = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[417])))
	cU = Fn898(m, b+192, b+528, nt, nu, nv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[418]))) = cU
	if cU == 0 {
		goto a
	}
	bk = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[22])))
	nz = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[420])))
	nA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[317])))
	cV = Fn898(m, b+188, b+528, ny, nz, nA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[421]))) = cV
	if cV == 0 {
		goto a
	}
	bl = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[22])))
	nE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[423])))
	nF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[424])))
	cW = Fn898(m, b+184, b+528, nD, nE, nF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[425]))) = cW
	if cW == 0 {
		goto a
	}
	bm = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[22])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[427])))
	nK = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[428])))
	cX = Fn898(m, b+180, b+528, nI, nJ, nK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[429]))) = cX
	if cX == 0 {
		goto a
	}
	bn = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[22])))
	nO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[431])))
	nP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[432])))
	cY = Fn898(m, b+176, b+528, nN, nO, nP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[433]))) = cY
	if cY == 0 {
		goto a
	}
	bo = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[22])))
	nT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[435])))
	nU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[317])))
	cZ = Fn898(m, b+172, b+528, nS, nT, nU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[436]))) = cZ
	if cZ == 0 {
		goto a
	}
	bp = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[22])))
	nY = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[438])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[317])))
	c0 = Fn898(m, b+168, b+528, nX, nY, nZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[439]))) = c0
	if c0 == 0 {
		goto a
	}
	bq = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[22])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[441])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[442])))
	c1 = Fn898(m, b+164, b+528, n2, n3, n4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[443]))) = c1
	if c1 == 0 {
		goto a
	}
	aW = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
	n9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[445])))
	oa = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[446])))
	c2 = Fn898(m, b+160, b+528, n8, n9, oa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[447]))) = c2
	if c2 == 0 {
		goto a
	}
	aX = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[22])))
	of = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[449])))
	og = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[450])))
	c3 = Fn898(m, b+156, b+528, oe, of, og, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[451]))) = c3
	if c3 == 0 {
		goto a
	}
	J = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oh
	oi = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	on = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[454])))
	oo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[455])))
	c4 = Fn898(m, b+152, b+528, om, on, oo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[456]))) = c4
	if c4 == 0 {
		goto a
	}
	B = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = or
	os = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	ow = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[460])))
	ox = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[461])))
	c5 = Fn898(m, b+148, b+528, ov, ow, ox, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[462]))) = c5
	if c5 == 0 {
		goto a
	}
	K = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	oE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[464])))
	oF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[465])))
	c6 = Fn898(m, b+144, b+528, oD, oE, oF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[466]))) = c6
	if c6 == 0 {
		goto a
	}
	aj = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	oL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[468])))
	oM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[469])))
	c7 = Fn898(m, b+140, b+528, oK, oL, oM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[470]))) = c7
	if c7 == 0 {
		goto a
	}
	L = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	oT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[472])))
	oU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[473])))
	c8 = Fn898(m, b+136, b+528, oS, oT, oU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[474]))) = c8
	if c8 == 0 {
		goto a
	}
	C = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	o2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[476])))
	o3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[477])))
	c9 = Fn898(m, b+132, b+528, o1, o2, o3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[478]))) = c9
	if c9 == 0 {
		goto a
	}
	N = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	pa = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[480])))
	pb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[481])))
	da = Fn898(m, b+128, b+528, o9, pa, pb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[482]))) = da
	if da == 0 {
		goto a
	}
	ak = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	ph = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[484])))
	pi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[485])))
	db = Fn898(m, b+124, b+528, pg, ph, pi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[486]))) = db
	if db == 0 {
		goto a
	}
	aY = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[22])))
	pn = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[488])))
	po = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[489])))
	dc = Fn898(m, b+120, b+528, pm, pn, po, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[490]))) = dc
	if dc == 0 {
		goto a
	}
	aZ = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pq
	pr = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[22])))
	pt = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[492])))
	pu = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[493])))
	dd = Fn898(m, b+116, b+528, ps, pt, pu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[494]))) = dd
	if dd == 0 {
		goto a
	}
	a0 = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = px
	py = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	pz = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[496])))
	pA = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[493])))
	de = Fn898(m, b+112, b+528, py, pz, pA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[497]))) = de
	if de == 0 {
		goto a
	}
	O = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
	pH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[499])))
	pI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[500])))
	df = Fn898(m, b+108, b+528, pG, pH, pI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[501]))) = df
	if df == 0 {
		goto a
	}
	P = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	pP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[503])))
	pQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[504])))
	dg = Fn898(m, b+104, b+528, pO, pP, pQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[505]))) = dg
	if dg == 0 {
		goto a
	}
	Q = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pR
	pS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	pX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[508])))
	pY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[509])))
	dh = Fn898(m, b+100, b+528, pW, pX, pY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[510]))) = dh
	if dh == 0 {
		goto a
	}
	br = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[22])))
	p2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[512])))
	p3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[513])))
	di = Fn898(m, b+96, b+528, p1, p2, p3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[514]))) = di
	if di == 0 {
		goto a
	}
	bs = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[22])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[516])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[30])))
	dj = Fn898(m, b+92, b+528, p6, p7, p8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[517]))) = dj
	if dj == 0 {
		goto a
	}
	bt = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[22])))
	qc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[519])))
	qd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[520])))
	dk = Fn898(m, b+88, b+528, qb, qc, qd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[521]))) = dk
	if dk == 0 {
		goto a
	}
	al = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qe
	qf = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[22])))
	qj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[524])))
	qk = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[525])))
	dl = Fn898(m, b+84, b+528, qi, qj, qk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[526]))) = dl
	if dl == 0 {
		goto a
	}
	am = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ql
	qm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qm
	qn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = qn
	qo = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[22])))
	qq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[528])))
	qr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[529])))
	dm = Fn898(m, b+80, b+528, qp, qq, qr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[530]))) = dm
	if dm == 0 {
		goto a
	}
	an = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qs
	qt = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[22])))
	qx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[532])))
	qy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[533])))
	dn = Fn898(m, b+76, b+528, qw, qx, qy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[534]))) = dn
	if dn == 0 {
		goto a
	}
	a1 = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qz
	qA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[22])))
	qD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[536])))
	qE = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[537])))
	do = Fn898(m, b+72, b+528, qC, qD, qE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[538]))) = do
	if do == 0 {
		goto a
	}
	a2 = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[22])))
	qJ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[540])))
	qK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[541])))
	dp = Fn898(m, b+68, b+528, qI, qJ, qK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[542]))) = dp
	if dp == 0 {
		goto a
	}
	a3 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[22])))
	qP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[544])))
	qQ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[545])))
	dq = Fn898(m, b+64, b+528, qO, qP, qQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[546]))) = dq
	if dq == 0 {
		goto a
	}
	a4 = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qR
	qS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qS
	qT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qT
	qU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[22])))
	qV = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[548])))
	qW = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[549])))
	dr = Fn898(m, b+60, b+528, qU, qV, qW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[550]))) = dr
	if dr == 0 {
		goto a
	}
	R = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qX
	qY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = qY
	qZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = q0
	q1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q1
	q2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	q3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[553])))
	q4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[554])))
	ds = Fn898(m, b+56, b+528, q2, q3, q4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[555]))) = ds
	if ds == 0 {
		goto a
	}
	q = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = q5
	q6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = q8
	q9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = q9
	ra = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ra
	rb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rb
	rc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	rd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[560])))
	re = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[561])))
	dt = Fn898(m, b+52, b+528, rc, rd, re, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[562]))) = dt
	if dt == 0 {
		goto a
	}
	D = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rf
	rg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rg
	rh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	rm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[565])))
	rn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[566])))
	du = Fn898(m, b+48, b+528, rl, rm, rn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[567]))) = du
	if du == 0 {
		goto a
	}
	S = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rp
	rq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = rq
	rr = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = rr
	rs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	ru = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[569])))
	rv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[570])))
	dv = Fn898(m, b+44, b+528, rt, ru, rv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[571]))) = dv
	if dv == 0 {
		goto a
	}
	E = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rx
	ry = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = rA
	rB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rB
	rC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	rD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[575])))
	rE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[576])))
	dw = Fn898(m, b+40, b+528, rC, rD, rE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[577]))) = dw
	if dw == 0 {
		goto a
	}
	j = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = rJ
	rK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = rK
	sS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sS
	rL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rN
	rO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	rP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[583])))
	rQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[584])))
	dx = Fn898(m, b+36, b+528, rO, rP, rQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[585]))) = dx
	if dx == 0 {
		goto a
	}
	bu = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rS
	rT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[22])))
	rU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[587])))
	rV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[588])))
	dy = Fn898(m, b+32, b+528, rT, rU, rV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[589]))) = dy
	if dy == 0 {
		goto a
	}
	a5 = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = rW
	rX = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = rX
	rY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
	r0 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[591])))
	r1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[592])))
	dz = Fn898(m, b+28, b+528, rZ, r0, r1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[593]))) = dz
	if dz == 0 {
		goto a
	}
	F = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	r9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[595])))
	sa = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[596])))
	dA = Fn898(m, b+24, b+528, r8, r9, sa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[597]))) = dA
	if dA == 0 {
		goto a
	}
	r = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = sg
	sh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	sj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[600])))
	sk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[601])))
	dB = Fn898(m, b+20, b+528, si, sj, sk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[602]))) = dB
	if dB == 0 {
		goto a
	}
	G = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	ss = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[604])))
	st = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[605])))
	dC = Fn898(m, b+16, b+528, sr, ss, st, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[606]))) = dC
	if dC == 0 {
		goto a
	}
	s = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = su
	sv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = sv
	sw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = sz
	sA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sA
	sB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	sC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[609])))
	sD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[610])))
	dD = Fn898(m, b+12, b+528, sB, sC, sD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[611]))) = dD
	if dD == 0 {
		goto a
	}
	l = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = sF
	sG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = sJ
	sK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = sK
	sL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	sM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[616])))
	sN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[617])))
	sO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = sO
	dE = Fn898(m, b+8, b+528, sL, sM, sN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[619]))) = dE
	if dE == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		bv = 0
		goto b
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	bw = 0
	if dG == bw {
		dJ = bw
		goto c
	}
	bv = bw
b:
	m.G0 = b + 592
	return bv
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bv = dJ
	goto b
a:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		bv = by
		goto b
	}
	bx = -1
	dI = dH + bx
	*(*int32)(unsafe.Add(a, uint32(c))) = dI
	if dI != 0 {
		bv = bx
		goto b
	}
	dJ = bx
	goto c
}
func Fn2817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, nU, b, fN, cD, fO, nV, fP, fQ, bt, nW, nX, fR, fS, fT, fU int32
	var fV, fW, c, fX, fY, nY, cE, nZ, fZ, n0, f0, n1, n2, e, dO, f1 int32
	var n3, f2, dP, n4, f3, n5, n6, h, f4, ao, f5, f6, f7, n7, n8, n9 int32
	var f8, f9, oa, ob, oc, dQ, bu, od, oe, of, og, i, bv, oh, ga, oi int32
	var gb, oj, ok, K, gc, ol, om, on, oo, gd, ge, gf, gg, gh, a7, cF int32
	var gi, op, dR, oq, bw, gj, gk, or, os, ot, gl, dS, aD, ou, gm, ov int32
	var gn, ow, ox, F, bx, gp, dT, oy, oz, by, gq, dU, gr, gs, gt, gu int32
	var oA, oB, cG, dV, gv, gw, gx, gy, gz, a8, gA, gB, L, gC, gD, gE int32
	var gF, dW, gG, gH, bz, gI, oC, oD, gJ, gK, gL, gM, dX, oE, gN, oF int32
	var dY, cH, cI, gO, cJ, bA, N, aO, aE, oG, oH, gP, oI, dZ, gQ, d0 int32
	var gR, gS, d1, d2, gT, gU, oJ, oK, oL, gV, gW, gX, gY, gZ, oM, cK int32
	var g0, aF, g1, g2, g3, g4, oN, d3, oO, bB, g5, g6, oP, oQ, oR, g7 int32
	var O, oS, g8, oT, g9, oU, oV, ap, d4, d5, oW, ha, oX, hb, oY, oZ int32
	var aq, hc, hd, he, hf, hg, hh, o0, o1, o2, o3, s, hi, hj, hk, hl int32
	var hm, o4, o5, aP, hn, d6, ho, hp, hq, d7, bC, o6, d8, o7, d9, hr int32
	var hs, cL, ht, cM, cN, cO, bD, bE, bF, bG, bH, ea, hu, hv, r, hw int32
	var o8, hx, eb, o9, hy, pa, pb, P, hz, hA, pc, pd, ar, hB, ec, hC int32
	var hD, hE, cP, pe, hF, hG, aQ, pf, hH, hI, pg, ph, hJ, q, hK, pi int32
	var hL, hM, aR, hN, hO, hP, cQ, pj, aS, hQ, pk, cR, cS, hR, hS, hT int32
	var hU, bI, a9, hV, hW, hX, cT, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var aT, cU, pl, ed, aU, pm, h7, ee, h8, ef, h9, pn, aV, ac, ad, po int32
	var ia, eg, pp, ib, pq, pr, aW, ic, id, ps, j, ie, ba, pt, aG, ig int32
	var pu, pv, eh, ih, ii, ij, ik, il, im, in, bb, pw, px, ei, io, ip int32
	var iq, ir, bJ, is, it, iu, iv, iw, ix, iy, py, pz, cV, iz, iA, cW int32
	var iB, iC, iD, iE, pA, pB, ej, iF, iG, iH, aH, cX, iI, iJ, bK, cY int32
	var iK, iL, iM, ek, el, em, bc, pC, iN, pD, pE, pF, iO, pG, pH, pI int32
	var pJ, Q, iP, iQ, iR, iS, pK, pL, pM, pN, pO, en, iT, iU, pP, eo int32
	var iV, cZ, iW, iX, iY, iZ, bL, i0, i1, ep, f, pQ, i2, pR, i3, pS int32
	var pT, R, i4, pU, pV, pW, pX, i5, i6, i7, i8, i9, ja, c0, pY, pZ int32
	var as, c1, p0, jb, p1, jc, p2, p3, S, jd, eq, p4, p5, bM, je, er int32
	var jf, jg, jh, p6, p7, bd, be, ji, jj, es, et, jk, jl, bN, aX, c2 int32
	var c3, d, jm, jn, jo, jp, eu, c4, ev, p8, p9, aI, qa, qb, bO, bP int32
	var jq, jr, ew, ex, js, jt, aY, bQ, c5, c6, ae, ju, jv, qc, qd, qe int32
	var qf, jw, jx, jy, jz, jA, bR, qg, jB, ey, qh, jC, qi, qj, qk, ql int32
	var jD, jE, aZ, jF, qm, qn, jG, jH, jI, c7, qo, jJ, G, ez, c8, at int32
	var au, qp, qq, jK, qr, eA, jL, eB, jM, eC, jN, eD, jO, eE, jP, qs int32
	var qt, qu, jQ, jR, jS, aJ, bS, af, eF, qv, qw, jT, jU, jV, qx, jW int32
	var qy, jX, eG, ag, qz, eH, eI, jY, eJ, jZ, j0, qA, eK, j1, j2, eL int32
	var j3, eM, eN, bf, j4, a0, j5, j6, j7, j8, j9, ka, kb, qB, c9, qC int32
	var eO, kc, eP, eQ, eR, da, db, bg, bT, dc, qD, kd, aK, aL, qE, qF int32
	var ke, qG, eS, kf, eT, kg, eU, kh, eV, ki, ah, bU, kj, kk, kl, qH int32
	var eW, eX, qI, km, kn, ko, kp, dd, eY, eZ, kq, kr, qJ, qK, qL, bV int32
	var bW, e0, e1, e2, de, ks, kt, ku, bX, kv, kw, e3, qM, qN, av, kx int32
	var ky, qO, qP, qQ, bh, qR, qS, df, e4, kz, kA, kB, kC, bY, e5, kD int32
	var kE, a1, kF, kG, e6, kH, kI, dg, qT, qU, aM, qV, qW, bZ, b0, kJ int32
	var kK, e7, e8, kL, kM, a2, b1, dh, di, e9, kN, kO, kP, kQ, kR, b2 int32
	var kS, b3, H, dj, kT, kU, qX, kV, qY, kW, qZ, q0, aw, q1, kX, q2 int32
	var kY, q3, q4, bi, kZ, k0, k1, k2, q5, q6, fa, k3, q7, q8, T, U int32
	var V, dk, k4, dl, q9, ra, ai, k5, rb, rc, rd, re, k6, k7, k8, k9 int32
	var la, fb, rf, rg, ax, fc, lb, rh, ri, rj, rk, rl, dm, fd, lc, ld int32
	var le, lf, b4, fe, lg, lh, rm, b5, li, lj, ff, lk, ll, aj, rn, lm int32
	var ro, ln, rp, rq, W, lo, rr, rs, rt, ru, lp, lq, lr, ls, lt, lu int32
	var b6, lv, lw, rv, rw, rx, fg, dn, ry, rz, ak, rA, lx, rB, ly, rC int32
	var rD, X, lz, fh, rE, rF, b7, lA, fi, lB, lC, lD, rG, rH, bj, b8 int32
	var lE, lF, fj, fk, lG, lH, a3, b9, do, dp, ca, lI, lJ, lK, lL, rI int32
	var rJ, fl, fm, lM, lN, lO, lP, g, rK, rL, ay, az, lQ, lR, lS, lT int32
	var lU, lV, rM, rN, dq, fn, lW, lX, lY, lZ, l4, cb, fo, l5, rO, k int32
	var l6, l7, cc, l8, rP, rQ, l9, ma, cd, mb, rR, mc, fp, md, me, ce int32
	var rS, rT, rU, rV, fq, mf, mg, rW, rX, rY, cf, mh, fr, mi, fs, mj int32
	var mk, cg, ch, ml, mm, I, mn, mo, ft, rZ, fu, bk, ci, mp, mq, mr int32
	var ms, r0, mt, mu, r1, r2, r3, mv, r4, r5, mw, mx, my, mz, mA, al int32
	var am, mB, an, fv, fw, r6, r7, aA, mC, r8, r9, dr, fx, mD, mE, mF int32
	var mG, ds, cj, mH, mI, sa, a4, mJ, ck, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, sb, sc, sd, fy, fz, mV, se, dt, mW, mX, mY, mZ int32
	var m0, m1, bl, bm, bn, du, m2, m3, cl, Y, Z, aa, m4, fA, fB, fC int32
	var fD, fE, fF, fG, fH, m5, cm, cn, m6, dv, dw, m7, m8, m9, na, nb int32
	var dx, nc, nd, bo, bp, bq, a5, ab, a6, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, fI, fJ, fK, ne, aB, aC, fL, co, cp, cq, cr, cs, br, fM int32
	var nf, ng, nh, aN, dH, dI, dJ, J, l, t, n, u, o, v, p, w int32
	var x, y, z, A, B, C, D, E, dK, ni, nj, nk, nl, nm, nn, dL int32
	var no, np, nq, nr, dM, ns, nt, nu, nv, ct, cu, nw, cv, dN, cw, cx int32
	var cy, cz, cA, cB, cC, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS int32
	var nT int64
	_, _, _, _, _, _, _, _ = nW, qQ, rj, rx, rV, rY, r3, sd
	bs = 0
	nU = m.G0
	b = nU - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	fN = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[620])))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[621])))
	if fO < 1 {
		goto ar
	}
	nV = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	if nV != 16 {
		goto ar
	}
	fP = m.G1
	fQ = fO + -1
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[621]))) = fQ
	bt = *(*int32)(unsafe.Add(a, uint32(fP+805924+fQ<<2)+uint32(_consts[622])))
	nT = 0
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = nT
	*(*int64)(unsafe.Add(a, uint32(bt))) = nT
	nW = m.Env.PyObject_Init(m, bt, cD)
	a = m.M
	m.Env.PyObject_GC_Track(m, bt)
	a = m.M
	c = bt
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fX {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fX + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	fY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fY {
		cE = l2
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fY + 1
	nY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = nY
cb:
	nZ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[623])))
	n0 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if f0 == 0 {
		goto cc
	}
	n1 = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, cE, fZ)
	a = m.M
	e = n1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	dO = 0
	f1 = 1344
	if e == dO {
		dH = dO
		dI = c
		dJ = f1
		goto i
	}
	n3 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[624])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n4 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if f3 == 0 {
		goto ce
	}
	n5 = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, dP, f2)
	a = m.M
	h = n5
cf:
	if h == 0 {
		dH = dO
		dI = c
		dJ = f1
		goto i
	}
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f4
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao != 0 {
		goto cg
	}
	f5 = 0
	nf = f5
	ng = f4
	nh = f5
ch:
	aN = 0
	l = nf
	t = aN
	n = ng
	u = aN
	o = b
	v = aN
	p = nh
	w = c
	x = 1346
	y = e
	z = h
	A = aN
	B = aN
	C = aN
	D = aN
	E = aN
a:
	dK = *(*int32)(unsafe.Add(a, uint32(o)+140))
	if dK == 0 {
		goto r
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ni {
		goto r
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nj
	if nj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nk {
		goto s
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nl
	if nl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	nm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nm {
		goto t
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nn
	if nn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	dL = *(*int32)(unsafe.Add(a, uint32(o)+136))
	if dL == 0 {
		goto u
	}
	no = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < no {
		goto u
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = np
	if np != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	nq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nq {
		goto v
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nr
	if nr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	dM = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if dM == 0 {
		goto w
	}
	ns = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ns {
		goto w
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nt
	if nt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
w:
	nu = m.G1
	Fn2460(m, nu+69574, x, nu+2690)
	a = m.M
	nv = 0
	ct = t
	cu = u
	nw = o
	cv = v
	dN = w
	cw = y
	cx = z
	cy = A
	cz = B
	cA = C
	cB = D
	cC = E
ci:
	if cw == 0 {
		goto x
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nx {
		goto x
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ny
	if ny != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
x:
	if cx == 0 {
		goto y
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < nz {
		goto y
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = nA
	if nA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
y:
	if cy == 0 {
		goto z
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < nB {
		goto z
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = nC
	if nC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
z:
	if cv == 0 {
		goto A
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nD {
		goto A
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nE
	if nE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	if cA == 0 {
		goto B
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nF {
		goto B
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = nG
	if nG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
B:
	if cB == 0 {
		goto C
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nH {
		goto C
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nI
	if nI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
C:
	if cz == 0 {
		goto D
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nJ {
		goto D
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nK
	if nK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
D:
	if cC == 0 {
		goto E
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < nL {
		goto E
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nM
	if nM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
E:
	if ct == 0 {
		goto F
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nN {
		goto F
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nO
	if nO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
F:
	if cu == 0 {
		goto G
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nP {
		goto G
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nQ
	if nQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
G:
	nR = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nR {
		goto as
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nS
	if nS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
as:
	m.G0 = nw + 144
	return nv
i:
	J = 0
	l = J
	t = J
	n = dH
	u = J
	o = b
	v = J
	p = J
	w = dI
	x = dJ
	y = J
	z = J
	A = J
	B = J
	C = J
	D = J
	E = J
	goto a
ar:
	nX = *(*int32)(unsafe.Add(a, uint32(cD)+152))
	fR = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, cD, 0)
	a = m.M
	if fR != 0 {
		c = fR
		goto b9
	}
	fS = 0
	fT = 1341
	fU = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < fV {
		dH = fS
		dI = fU
		dJ = fT
		goto i
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV + 1
	dH = fS
	dI = fW
	dJ = fT
	goto i
cc:
	n2 = m.Env.PyObject_GetAttr(m, cE, fZ)
	a = m.M
	e = n2
	goto cd
ce:
	n6 = m.Env.PyObject_GetAttr(m, dP, f2)
	a = m.M
	h = n6
	goto cf
cg:
	f6 = 0
	f7 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[625])))
	n8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[626])))
	n9 = m.Env.PyDict_SetItem(m, ao, n7, n8)
	a = m.M
	if n9 < f6 {
		fM = f6
		goto H
	}
	f8 = 0
	f9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[627])))
	ob = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[626])))
	oc = m.Env.PyDict_SetItem(m, ao, oa, ob)
	a = m.M
	if oc < f8 {
		fM = f8
		goto H
	}
	dQ = 0
	bu = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[628])))
	oe = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[629])))
	of = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[630])))
	og = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[631])))
	i = Fn2448(m, bu+682612, dQ, od, c, oe, of, og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i == dQ {
		fM = dQ
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = ao
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bv {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv + 1
	if bv == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	oh = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[632])))
	oi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if gb == 0 {
		goto cj
	}
	oj = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, l3, ga)
	a = m.M
	K = oj
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	gc = 1351
	if K != 0 {
		goto cl
	}
	aB = 0
	aC = gc
d:
	fL = 0
	co = fL
	cp = aB
	cq = fL
	cr = fL
	cs = aC
j:
	br = 0
	l = co
	t = br
	n = cp
	u = cq
	o = b
	v = br
	p = cr
	w = c
	x = cs
	y = e
	z = h
	A = i
	B = br
	C = br
	D = br
	E = br
	goto a
H:
	nf = ao
	ng = fM
	nh = 0
	goto ch
cj:
	ok = m.Env.PyObject_GetAttr(m, l3, ga)
	a = m.M
	K = ok
	goto ck
cl:
	ol = m.G12
	if K == ol {
		goto at
	}
	om = m.G11
	if K == om {
		goto at
	}
	on = m.G5
	if K != on {
		goto cm
	}
at:
	oo = m.G12
	gf = base.B2i32(K == oo)
cn:
	gg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gg {
		goto au
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gh
	if gh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
au:
	a7 = 0
	cF = m.Env.PyList_New(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if gf == a7 {
		goto co
	}
	if cF != 0 {
		goto cp
	}
	aB = a7
	aC = 1352
	goto d
cm:
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if ge < gd {
		aB = gd
		aC = gc
		goto d
	}
	gf = ge
	goto cn
J:
	ne = 0
	co = fI
	cp = fJ
	cq = ne
	cr = ne
	cs = fK
	goto j
av:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hw
	o8 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[633])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if hy == hw {
		goto cq
	}
	pa = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, eb, hx)
	a = m.M
	P = pa
cr:
	hz = 1359
	if P != 0 {
		goto cs
	}
	ab = 0
c:
	a6 = 0
	dy = a6
	dz = a6
	dA = ab
	dB = a6
	dC = a6
	dD = hz
	dE = a6
	dF = a6
	dG = a6
K:
	l = dy
	t = dz
	n = dA
	u = dB
	o = b
	v = r
	p = dC
	w = c
	x = dD
	y = e
	z = h
	A = i
	B = dE
	C = 0
	D = dF
	E = dG
	goto a
aw:
	ou = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[632])))
	ov = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if gn == 0 {
		goto ct
	}
	ow = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, l3, gm)
	a = m.M
	F = ow
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	bx = 1354
	if F == 0 {
		aB = a7
		aC = bx
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gp {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gp + 1
cv:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	by = m.Env.PyObject_VectorcallMethod(m, oz, b+112, int32(-2147483647), dT)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gq {
		goto L
	}
	dU = gq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	if dU != 0 {
		gs = dU
		goto cw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto L
	}
	gs = gr
cw:
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gt
	if gt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gu
	if by == gu {
		aB = dT
		aC = bx
		goto d
	}
	oA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	oB = m.G22
	if oA == oB {
		goto cx
	}
	gz = b + 116
	a8 = 0
	gA = aD
	gB = -2147483646
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	L = Fn2447(m, gA, gz, gB)
	a = m.M
	if a8 == 0 {
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gC {
		goto M
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gD
	if gD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
M:
	gE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gE {
		goto ax
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gF
	if gF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ax:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gG = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gG {
		goto ay
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = gH
	if gH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
ay:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	if L == bz {
		aB = bz
		aC = bx
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	oC = m.G37
	if gI == oC {
		goto cz
	}
	oD = m.G32
	if gI != oD {
		goto cA
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gK {
		cJ = gJ
		bA = gJ
		goto N
	}
	gL = gK + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = gL
	gM = 0
	dY = gL
	cH = gM
	cI = gM
cB:
	if 1073741823 < dY {
		cJ = cH
		bA = cI
		goto N
	}
	gO = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gO
	if gO != 0 {
		cJ = cH
		bA = cI
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cJ = cH
	bA = cI
N:
	N = 0
	aO = cJ
cC:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bA != 0 {
		goto cD
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	oH = m.G37
	gP = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if oG != oH {
		goto cE
	}
	if gP <= aO {
		goto k
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(oI+aO<<2)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if gQ < 1073741824 {
		gS = gQ
		d1 = dZ
		goto az
	}
	d2 = dZ
aA:
	aF = d2
	g1 = aO + 1
cF:
	if N == 0 {
		goto O
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g2 {
		goto O
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g3
	if g3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	g4 = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[630])))
	d3 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[635])))
	oO = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, oN, d3, oO)
	a = m.M
	if bB == 0 {
		goto cG
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g5 {
		O = bB
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = g5 + 1
	O = bB
aB:
	oS = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[636])))
	oT = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(oT)+72))
	if g9 == 0 {
		goto cH
	}
	oU = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, aF, g8)
	a = m.M
	ap = oU
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	d4 = 1353
	d5 = 0
	if ap == d5 {
		goto aC
	}
	oW = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[637])))
	oX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if hb == 0 {
		goto cJ
	}
	oY = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, ap, ha)
	a = m.M
	aq = oY
cK:
	if aq == 0 {
		goto aC
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hc {
		goto aD
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hd
	if hd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	he = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+52))
	hg = *(*int32)(unsafe.Add(a, uint32(he)+56))
	if hg == 0 {
		goto aE
	}
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if hh == 0 {
		goto aE
	}
	o0 = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, O, aq)
	a = m.M
	s = o0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	if s != 0 {
		goto cL
	}
	bD = d5
	bE = aq
	bF = aF
	bG = O
	bH = d4
aG:
	ea = 0
	hu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hu {
		co = bD
		cp = bE
		cq = ea
		cr = bG
		cs = bH
		goto j
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hv
	if hv != 0 {
		co = bD
		cp = bE
		cq = ea
		cr = bG
		cs = bH
		goto j
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	co = bD
	cp = bE
	cq = ea
	cr = bG
	cs = bH
	goto j
co:
	if cF != 0 {
		r = cF
		goto av
	}
	aB = a7
	aC = 1357
	goto d
cp:
	gi = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[630])))
	dR = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[638])))
	oq = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, op, dR, oq)
	a = m.M
	if bw == 0 {
		goto cM
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gj {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gj + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	aD = bw
	goto aw
cM:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto aH
	}
	or = m.G17
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_GivenExceptionMatches(m, gk, os)
	a = m.M
	if ot != 0 {
		goto cO
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gl
	aB = gl
	aC = 1354
	goto d
aH:
	dS = Fn2463(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dS
	if dS != 0 {
		aD = dS
		goto aw
	}
	aB = a7
	aC = 1354
	goto d
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
ct:
	ox = m.Env.PyObject_GetAttr(m, l3, gm)
	a = m.M
	F = ox
	goto cu
cx:
	cG = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < gv {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = gv + 1
cP:
	gw = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gw {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gw + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cG
	gx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gx {
		goto aI
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gy
	if gy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aI:
	gz = b + 112
	a8 = dV
	gA = cG
	gB = 3
	goto cy
cA:
	dX = m.Env.PyObject_GetIter(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dX
	if dX == 0 {
		fI = L
		fJ = bz
		fK = bx
		goto J
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(oE)+112))
	if gN == 0 {
		fI = L
		fJ = bz
		fK = bx
		goto J
	}
	oF = *(*int32)(unsafe.Add(a, uint32(L)))
	dY = oF
	cH = -1
	cI = gN
	goto cB
l:
	bD = cM
	bE = 0
	bF = aF
	bG = cN
	bH = cO
	goto aG
aJ:
	ht = 0
	cM = ht
	cN = ht
	cO = 1353
	goto l
aC:
	cM = d5
	cN = O
	cO = d4
	goto l
cR:
	cM = aP
	cN = d7
	cO = 1352
	goto l
cS:
	cK = 0
	g0 = 1354
	if N != 0 {
		bD = cK
		bE = cK
		bF = N
		bG = cK
		bH = g0
		goto aG
	}
	fI = cK
	fJ = 0
	fK = g0
	goto J
k:
	gV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gV {
		goto aK
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gW
	if gW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gX
	if N == gX {
		goto P
	}
	gY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gY {
		goto P
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gZ
	if gZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	r = oM
	goto av
cD:
	gT = m.T0[bA].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if gT != 0 {
		aF = gT
		g1 = aO
		goto cF
	}
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto k
	}
	oJ = m.G27
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = Fn2484(m, gU, oK)
	a = m.M
	if oL == 0 {
		goto cS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
az:
	*(*int32)(unsafe.Add(a, uint32(d1))) = gS + 1
	d2 = d1
	goto aA
cE:
	if gP <= aO {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aE+aO<<2+16)))
	gR = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gR {
		d2 = d0
		goto aA
	}
	gS = gR
	d1 = d0
	goto az
cG:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto cT
	}
	oP = m.G17
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_GivenExceptionMatches(m, g6, oQ)
	a = m.M
	if oR == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	g7 = Fn2463(m, d3)
	a = m.M
	if g7 == 0 {
		goto aJ
	}
	O = g7
	goto aB
cH:
	oV = m.Env.PyObject_GetAttr(m, aF, g8)
	a = m.M
	ap = oV
	goto cI
cJ:
	oZ = m.Env.PyObject_GetAttr(m, ap, ha)
	a = m.M
	aq = oZ
	goto cK
aE:
	if hf == 0 {
		goto cU
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	if o1 != 0 {
		o2 = Fn2464(m, O, aq)
		a = m.M
		s = o2
		goto aF
	}
cU:
	o3 = Fn2465(m, O, aq)
	a = m.M
	s = o3
	goto aF
cL:
	hi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hi {
		goto aL
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hj
	if hj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aL:
	hk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hk {
		goto aM
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hl
	if hl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	hm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hm {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hm + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aP = m.Env.PyObject_VectorcallMethod(m, o5, b+112, int32(-2147483646), int32(0))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hn {
		goto Q
	}
	d6 = hn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		hp = d6
		goto cW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ho {
		goto Q
	}
	hp = ho
cW:
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hq
	if hq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	if aP == 0 {
		cM = 0
		cN = d7
		cO = d4
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o6 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if o6 <= d8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = d8 + 1
	o7 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	*(*int32)(unsafe.Add(a, uint32(o7+d8<<2))) = aP
	cL = 0
R:
	if cL == 0 {
		N = aF
		aO = g1
		goto cC
	}
	goto cR
cX:
	d9 = m.Env.PyList_Append(m, bC, aP)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hr {
		cL = d9
		goto R
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hs
	if hs != 0 {
		cL = d9
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	cL = d9
	goto R
cq:
	pb = m.Env.PyObject_GetAttr(m, eb, hx)
	a = m.M
	P = pb
	goto cr
cs:
	hA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hA {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = hA + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	ar = m.Env.PyObject_VectorcallMethod(m, pd, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	hB = *(*int32)(unsafe.Add(a, uint32(P)))
	if hB < 1073741824 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
S:
	cP = 0
	if ar == cP {
		ab = cP
		goto c
	}
	pe = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[641])))
	aQ = m.Env.X_PyType_Lookup(m, hF, hG)
	a = m.M
	if aQ == 0 {
		goto c0
	}
	pf = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(pf)+136))
	if hH != 0 {
		goto c1
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hI {
		q = aQ
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hI + 1
	q = aQ
aN:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hK
	pi = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[642])))
	aR = m.Env.X_PyType_Lookup(m, hL, hM)
	a = m.M
	if aR == hK {
		goto c2
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+136))
	if hO != 0 {
		goto c3
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hP {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hP + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aS = aR
	hQ = hN
c5:
	pk = m.G22
	if hQ == pk {
		goto c6
	}
	bI = aS
	a9 = 0
	hV = b + 116
	hW = -2147483648
c7:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	cT = Fn2447(m, bI, hV, hW)
	a = m.M
	if a9 == hX {
		goto T
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hY {
		goto T
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hZ
	if hZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < h0 {
		goto aO
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = h1
	if h1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aO:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h2
	if cT == h2 {
		goto U
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h3 {
		goto aP
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = h4
	if h4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aP:
	h5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h5 {
		goto aQ
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h6
	if h6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	aT = b + 116
	cU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(cU)+92))
	ed = pl
c8:
	aU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aU == 0 {
		goto c9
	}
	pm = m.G5
	if aU != pm {
		goto da
	}
c9:
	h7 = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if h7 != 0 {
		ed = h7
		goto c8
	}
	ee = 0
	aV = ee
	ac = ee
	ad = ee
db:
	po = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[643])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if ib == 0 {
		goto dc
	}
	pq = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, eg, ia)
	a = m.M
	aW = pq
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	if aW != 0 {
		goto de
	}
	aH = 1360
m:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cX == 0 {
		bK = aH
		goto n
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iI {
		bK = aH
		goto n
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iJ
	if iJ != 0 {
		bK = aH
		goto n
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	bK = aH
n:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cY == 0 {
		goto V
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iK {
		goto V
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iL
	if iL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
V:
	iM = m.G1
	Fn2460(m, iM+69574, bK, iM+2690)
	a = m.M
	Fn2770(m, cU, b+140, b+132, b+136)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = el
	em = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = em
	bc = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	if bc == 0 {
		goto W
	}
	pC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(pC)+64))
	if iN != 0 {
		goto df
	}
	pD = m.Env.PyObject_Call(m, q, bc, int32(0))
	a = m.M
	Q = pD
aR:
	iP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iP {
		goto aS
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iQ
	if iQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	iR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iR {
		goto aT
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iS
	if iS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aT:
	if Q == 0 {
		goto W
	}
	pK = m.G12
	if Q == pK {
		goto aU
	}
	pL = m.G11
	if Q == pL {
		goto aU
	}
	pM = m.G5
	if Q != pM {
		goto dg
	}
aU:
	pN = m.G12
	en = base.B2i32(Q == pN)
dh:
	iT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aV:
	if en < 0 {
		goto W
	}
	if en != 0 {
		goto di
	}
	pP = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2485(m, pP, ek, el, em)
	a = m.M
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eo
W:
	iV = *(*int32)(unsafe.Add(a, uint32(cU)+92))
	cZ = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = aV
	if cZ == 0 {
		goto X
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iW {
		goto X
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iX
	if iX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
X:
	if ac == 0 {
		goto Y
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iY {
		goto Y
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iZ
	if iZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	bL = 0
	if ad == bL {
		ab = bL
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i0 {
		ab = bL
		goto c
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i1
	if i1 != 0 {
		ab = bL
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ab = bL
	goto c
cZ:
	ec = hB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ec
	if ec == 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hD = ec
dk:
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hE
	if hE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto S
dj:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hC {
		goto S
	}
	hD = hC
	goto dk
c1:
	hJ = m.T0[hH].(func(*base.Module, int32, int32, int32) int32)(m, aQ, ar, hF)
	a = m.M
	if hJ == 0 {
		ab = cP
		goto c
	}
	q = hJ
	goto aN
c0:
	pg = m.G4
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	m.Env.PyErr_SetObject(m, ph, hG)
	a = m.M
	ab = cP
	goto c
e:
	a5 = 0
	l = a5
	t = a5
	n = bo
	u = a5
	o = b
	v = r
	p = a5
	w = c
	x = bp
	y = e
	z = h
	A = i
	B = a5
	C = bq
	D = a5
	E = a5
	goto a
aW:
	bo = 0
	bp = nc
	bq = nd
	goto e
o:
	pQ = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[644])))
	pR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if i3 == 0 {
		goto dl
	}
	pS = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, l3, i2)
	a = m.M
	R = pS
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	i4 = 1370
	if R == 0 {
		nc = i4
		nd = f
		goto aW
	}
	pU = m.G12
	if R == pU {
		goto aX
	}
	pV = m.G11
	if R == pV {
		goto aX
	}
	pW = m.G5
	if R != pW {
		goto dn
	}
aX:
	pX = m.G12
	i7 = base.B2i32(R == pX)
do:
	i8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i8 {
		goto aY
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i9
	if i9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ja
	if i7 != 0 {
		goto dp
	}
	T = ja
	U = f
	V = 0
dq:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < k4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = k4 + 1
dr:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[645])))
	ai = m.Env.PyObject_VectorcallMethod(m, ra, b+112, int32(-2147483647), dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	Fn2410(m, dk)
	a = m.M
	k5 = 1387
	if ai == dl {
		Y = dl
		Z = k5
		aa = U
		goto b
	}
	rb = m.G12
	if ai == rb {
		goto aZ
	}
	rc = m.G11
	if ai == rc {
		goto aZ
	}
	rd = m.G5
	if ai != rd {
		goto ds
	}
aZ:
	re = m.G12
	k8 = base.B2i32(ai == re)
dt:
	k9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k9 {
		goto a0
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = la
	if la != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fb
	if k8 == fb {
		goto du
	}
	aj = U
Z:
	rn = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[646])))
	ro = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if ln == 0 {
		goto dv
	}
	rp = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, l3, lm)
	a = m.M
	W = rp
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	lo = 1390
	if W == 0 {
		m0 = lo
		goto a1
	}
	rr = m.G12
	if W == rr {
		goto a2
	}
	rs = m.G11
	if W == rs {
		goto a2
	}
	rt = m.G5
	if W != rt {
		goto dx
	}
a2:
	ru = m.G12
	lr = base.B2i32(W == ru)
dy:
	ls = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ls {
		goto a3
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lt
	if lt != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a3:
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lu
	if lr != 0 {
		goto dz
	}
	g = aj
dA:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[647])))
	ay = Fn2441(m, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = 1395
	if ay != 0 {
		goto dB
	}
	lQ = lu
	lR = 0
	lS = az
	lT = T
	lU = g
	lV = V
dC:
	fA = lQ
	fB = lR
	fC = 0
	fD = lS
	fE = lT
	fF = lU
	fG = lV
a4:
	fH = 0
	l = fA
	t = fH
	n = fB
	u = fH
	o = b
	v = r
	p = fC
	w = c
	x = fD
	y = e
	z = h
	A = i
	B = fE
	C = fF
	D = fG
	E = fH
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aH = iH
	goto m
U:
	ej = 0
	iF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iF {
		ab = ej
		goto c
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iG
	if iG != 0 {
		ab = ej
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ab = ej
	goto c
c2:
	pA = m.G4
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	m.Env.PyErr_SetObject(m, pB, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto U
c3:
	cQ = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, aR, ar, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	if cQ == 0 {
		goto U
	}
	pj = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	aS = cQ
	hQ = pj
	goto c5
c6:
	cR = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hR {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hR + 1
dD:
	hS = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hS {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hS + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cS
	hT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hT {
		goto a6
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hU
	if hU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a6:
	bI = cS
	a9 = cR
	hV = b + 112
	hW = 1
	goto c7
da:
	h8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h8 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = h8 + 1
dF:
	ef = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < h9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = h9 + 1
dG:
	pn = m.Env.PyException_GetTraceback(m, aU)
	a = m.M
	aV = aU
	ac = ef
	ad = pn
	goto db
dc:
	pr = m.Env.PyObject_GetAttr(m, eg, ia)
	a = m.M
	aW = pr
	goto dd
de:
	ic = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ic {
		goto a7
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = id
	if id != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a7:
	ps = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aW == ps {
		goto dH
	}
	ie = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ie {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ie + 1
dI:
	ba = m.Env.PyNumber_Add(m, h, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	if ba != 0 {
		goto dJ
	}
	cW = 1362
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iB {
		aH = cW
		goto m
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iC
	if iC != 0 {
		aH = cW
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aH = cW
	goto m
dL:
	iD = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iD {
		f = bJ
		goto o
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = iE
	if iE != 0 {
		f = bJ
		goto o
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	f = bJ
	goto o
dM:
	cW = 1361
	goto dK
a8:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = is
	if ac == is {
		goto aa
	}
	it = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < it {
		goto aa
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iu
	if iu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	if aV == 0 {
		goto ab
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iv {
		goto ab
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iw
	if iw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ab:
	if ad == 0 {
		goto ac
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ix {
		goto ac
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iy
	if iy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[648])))
	cV = Fn2496(m, q, pz)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iz {
		goto a9
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iA
	if iA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	if cV != 0 {
		goto dL
	}
	nc = hz
	nd = bJ
	goto aW
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	in = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < in {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = in + 1
dN:
	bb = m.Env.PyNumber_Add(m, h, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	if bb != 0 {
		goto dO
	}
	iH = 1367
	goto a5
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	pt = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[649])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	if aG == 0 {
		goto dM
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ig {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ig + 1
dP:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[650])))
	eh = m.Env.PyObject_VectorcallMethod(m, pv, b+112, int32(-2147483645), aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ih {
		goto ba
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ii
	if ii != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ba:
	ij = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	il = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < il {
		goto bc
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = im
	if im != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if eh != 0 {
		bJ = eh
		goto a8
	}
	bK = 1361
	goto n
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	ei = m.Env.PyObject_VectorcallMethod(m, px, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ei
	io = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < io {
		goto bd
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ip
	if ip != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if ei != 0 {
		bJ = ei
		goto a8
	}
	iH = 1365
	goto a5
di:
	Fn2410(m, ek)
	a = m.M
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ep
	Fn2410(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	Fn2410(m, em)
	a = m.M
	Fn2774(m, cU, ac, aV, ad)
	a = m.M
	f = ep
	goto o
df:
	pE = m.G1
	pF = m.Env.Py_EnterRecursiveCall(m, pE+8445)
	a = m.M
	if pF != 0 {
		goto bf
	}
	iO = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, q, bc, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iO != 0 {
		Q = iO
		goto aR
	}
	pG = m.Env.PyErr_Occurred(m)
	a = m.M
	if pG != 0 {
		goto bf
	}
	pH = m.G1
	pI = m.G18
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	m.Env.PyErr_SetString(m, pJ, pH+40250)
	a = m.M
bf:
	Q = 0
	goto aR
dg:
	pO = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	en = pO
	goto dh
dl:
	pT = m.Env.PyObject_GetAttr(m, l3, i2)
	a = m.M
	R = pT
	goto dm
dn:
	i5 = 0
	i6 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if i6 < i5 {
		bo = i5
		bp = i4
		bq = f
		goto e
	}
	i7 = i6
	goto do
bg:
	dx = 0
	l = m8
	t = dx
	n = m9
	u = dx
	o = b
	v = r
	p = na
	w = c
	x = nb
	y = e
	z = h
	A = i
	B = dx
	C = f
	D = d
	E = dx
	goto a
p:
	m7 = 0
	m8 = m7
	m9 = dv
	na = m7
	nb = dw
	goto bg
g:
	Fn2410(m, cn)
	a = m.M
	m6 = 0
	m8 = cm
	m9 = m6
	na = m6
	nb = 1378
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m5
	cm = G
	cn = H
	goto g
bi:
	m5 = 0
	goto bh
b:
	m4 = 0
	fA = m4
	fB = Y
	fC = m4
	fD = Z
	fE = T
	fF = aa
	fG = V
	goto a4
bj:
	cl = 0
	dy = cl
	dz = cl
	dA = m2
	dB = cl
	dC = cl
	dD = m3
	dE = T
	dF = V
	dG = cl
	goto K
f:
	du = 0
	l = du
	t = du
	n = bl
	u = du
	o = b
	v = r
	p = bm
	w = c
	x = bn
	y = e
	z = h
	A = i
	B = T
	C = aj
	D = V
	E = du
	goto a
a1:
	m1 = 0
	bl = m1
	bm = m1
	bn = m0
	goto f
dB:
	rM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	rN = m.G22
	if rM == rN {
		goto dQ
	}
	l4 = -2147483647
	cb = ay
	fo = 0
	l5 = aT
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fo
	rO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rO
	k = Fn2447(m, cb, l5, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	Fn2410(m, fo)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < l6 {
		goto bk
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = l7
	if l7 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bk:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	if k == cc {
		Y = cc
		Z = az
		aa = g
		goto b
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rP = m.G32
	if l8 == rP {
		goto dS
	}
	rQ = m.G37
	if l8 != rQ {
		goto dT
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l9 != 2 {
		ce = l9
		goto bl
	}
	ma = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mb {
		mc = ma
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mb + 1
	rR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	mc = rR
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cd
	fp = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	md = *(*int32)(unsafe.Add(a, uint32(fp)))
	if md <= 1073741823 {
		fs = fp
		mj = md
		mk = cd
		goto bm
	}
	cg = fp
	ch = cd
bn:
	ml = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ml {
		al = cg
		am = ch
		goto q
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mm
	if mm == 0 {
		my = k
		mz = cg
		mA = ch
		goto bo
	}
	al = cg
	am = ch
q:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mB
	an = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	if an != 0 {
		goto dV
	}
	fv = 0
	l = fv
	t = al
	n = mB
	u = fv
	o = b
	v = r
	p = fv
	w = c
	x = 1396
	y = e
	z = h
	A = i
	B = T
	C = g
	D = V
	E = am
	goto a
dp:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[638])))
	as = Fn2441(m, pZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	c1 = 1375
	if as == c0 {
		bo = c0
		bp = c1
		bq = f
		goto e
	}
	p0 = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[644])))
	p1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if jc == 0 {
		goto dW
	}
	p2 = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, l3, jb)
	a = m.M
	S = p2
dX:
	if S == 0 {
		bo = c0
		bp = c1
		bq = f
		goto e
	}
	jd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jd {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jd + 1
dY:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eq
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	bM = m.Env.PyObject_VectorcallMethod(m, p5, b+112, int32(-2147483647), eq)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < je {
		goto ad
	}
	er = je + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = er
	if er != 0 {
		jg = er
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jf {
		goto ad
	}
	jg = jf
dZ:
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jh
	if jh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	if bM == 0 {
		bo = eq
		bp = c1
		bq = f
		goto e
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	p7 = m.G22
	if p6 == p7 {
		goto d0
	}
	bN = 0
	aX = as
	c2 = -2147483646
	c3 = aT
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	d = Fn2447(m, aX, c3, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	Fn2410(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jm {
		goto bp
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jn
	if jn != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bp:
	jo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jo {
		goto bq
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jp
	if jp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bq:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eu
	if d == eu {
		bo = eu
		bp = c1
		bq = f
		goto e
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	ev = 1376
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[651])))
	aI = Fn2441(m, p9)
	a = m.M
	if aI == c4 {
		dv = c4
		dw = ev
		goto p
	}
	qa = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	qb = m.G22
	if qa == qb {
		goto d1
	}
	aY = aI
	bQ = 0
	c5 = -2147483647
	c6 = aT
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bQ
	ae = Fn2447(m, aY, c6, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn2410(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ju {
		goto br
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jv
	if jv != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
br:
	if ae != 0 {
		goto d2
	}
	dv = 0
	dw = ev
	goto p
dW:
	p3 = m.Env.PyObject_GetAttr(m, l3, jb)
	a = m.M
	S = p3
	goto dX
d0:
	bd = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ji {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ji + 1
d3:
	jj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jj {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jj + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	es = 3
	et = b + 112
	jk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jk {
		bN = bd
		aX = be
		c2 = es
		c3 = et
		goto ae
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jl
	if jl != 0 {
		bN = bd
		aX = be
		c2 = es
		c3 = et
		goto ae
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bN = bd
	aX = be
	c2 = es
	c3 = et
	goto ae
d1:
	bO = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jq {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jq + 1
d5:
	jr = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jr {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = jr + 1
d6:
	ew = 2
	ex = b + 112
	js = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < js {
		aY = bO
		bQ = bP
		c5 = ew
		c6 = ex
		goto af
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jt
	if jt != 0 {
		aY = bO
		bQ = bP
		c5 = ew
		c6 = ex
		goto af
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aY = bO
	bQ = bP
	c5 = ew
	c6 = ex
	goto af
d2:
	qc = m.G12
	if ae == qc {
		goto bs
	}
	qd = m.G11
	if ae == qd {
		goto bs
	}
	qe = m.G5
	if ae != qe {
		goto d7
	}
bs:
	qf = m.G12
	jy = base.B2i32(ae == qf)
d8:
	jz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jz {
		goto bt
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jA
	if jA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	if jy == bR {
		goto bu
	}
	qg = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[652])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(qh)+76))
	if jC == 0 {
		goto d9
	}
	qi = m.G12
	qj = m.T0[jC].(func(*base.Module, int32, int32, int32) int32)(m, ey, jB, qi)
	a = m.M
	jD = qj
ea:
	jE = 0
	if jE <= jD {
		goto bu
	}
	dv = jE
	dw = 1377
	goto p
d7:
	jw = 0
	jx = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if jx < jw {
		dv = jw
		dw = ev
		goto p
	}
	jy = jx
	goto d8
bu:
	aZ = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	if aZ != 0 {
		goto eb
	}
	cm = 0
	cn = bR
	goto g
d9:
	qk = m.G12
	ql = m.Env.PyObject_SetAttr(m, ey, jB, qk)
	a = m.M
	jD = ql
	goto ea
eb:
	jF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qm = m.G37
	if jF == qm {
		goto ec
	}
	qn = m.G32
	if jF != qn {
		goto ed
	}
ec:
	jG = 0
	jH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jH {
		G = d
		ez = jG
		c8 = jG
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jH + 1
	jI = 0
	G = d
	ez = jI
	c8 = jI
bv:
	at = 0
	au = ez
ag:
	if c8 != 0 {
		goto ee
	}
	qp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	qq = m.G37
	jK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if qp != qq {
		goto ef
	}
	if jK <= au {
		goto bw
	}
	qr = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(qr+au<<2)))
	jL = *(*int32)(unsafe.Add(a, uint32(eA)))
	if jL < 1073741824 {
		eC = eA
		jN = jL
		goto bx
	}
	eD = eA
by:
	H = eD
	dj = au + 1
eg:
	if at == 0 {
		goto ah
	}
	kT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kT {
		goto ah
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kU
	if kU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	qX = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[636])))
	qY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(qY)+72))
	if kW == 0 {
		goto eh
	}
	qZ = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, H, kV)
	a = m.M
	aw = qZ
ei:
	if aw == 0 {
		goto bi
	}
	q1 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[653])))
	q2 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if kY == 0 {
		goto ej
	}
	q3 = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, aw, kX)
	a = m.M
	bi = q3
ek:
	if bi == 0 {
		m5 = aw
		goto bh
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kZ {
		goto bz
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = k0
	if k0 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bz:
	k1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k1 {
		goto bA
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = k2
	if k2 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bA:
	q5 = m.G12
	if bi != q5 {
		at = H
		au = dj
		goto ag
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if q6 <= fa {
		goto el
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < k3 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = k3 + 1
em:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = fa + 1
	q7 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(q7+fa<<2))) = H
	at = H
	au = dj
	goto ag
ed:
	c7 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if c7 == 0 {
		cm = 0
		cn = bR
		goto g
	}
	qo = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(qo)+112))
	if jJ == 0 {
		cm = c7
		cn = bR
		goto g
	}
	G = c7
	ez = -1
	c8 = jJ
	goto bv
ai:
	jR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jR {
		goto bB
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jS
	if jS != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bB:
	Fn2410(m, at)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bS = 0
	af = m.Env.PyList_New(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	if af == bS {
		bV = bS
		bW = bS
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qv = m.G37
	if eF == qv {
		goto en
	}
	qw = m.G32
	if eF != qw {
		goto eo
	}
en:
	jT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jT {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jT + 1
ep:
	jU = d + 12
	jV = d + 16
	qx = m.G37
	jW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eF == qx {
		goto eq
	}
	jX = 1
	if jX <= jW {
		goto er
	}
es:
	e0 = d
	e1 = qy
	e2 = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e1
	de = e0
	ks = e2
et:
	kt = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kt {
		goto bD
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = ku
	if ku != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bD:
	Fn2410(m, ks)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kv {
		goto bE
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kw
	if kw != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bE:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e3
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[654])))
	av = Fn2441(m, qN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	kx = 1380
	if av == e3 {
		kS = e3
		goto bF
	}
	if f != 0 {
		goto eu
	}
	ky = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ky + 70777
	qO = m.G35
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	qQ = m.Env.PyErr_Format(m, qP, ky+5851, b+96)
	a = m.M
	bh = 0
	dy = bh
	dz = bh
	dA = bh
	dB = bh
	dC = bh
	dD = kx
	dE = aJ
	dF = bX
	dG = bh
	goto K
bw:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jQ
	goto ai
ee:
	jO = m.T0[c8].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if jO != 0 {
		H = jO
		dj = au
		goto eg
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eE
	jP = m.Env.PyErr_Occurred(m)
	a = m.M
	if jP == eE {
		goto ai
	}
	qs = m.G27
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = Fn2484(m, jP, qt)
	a = m.M
	if qu != 0 {
		goto ev
	}
	cm = G
	cn = at
	goto g
bx:
	*(*int32)(unsafe.Add(a, uint32(eC))) = jN + 1
	eD = eC
	goto by
ef:
	if jK <= au {
		goto bw
	}
	eB = *(*int32)(unsafe.Add(a, uint32(G+16+au<<2)))
	jM = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jM {
		eD = eB
		goto by
	}
	eC = eB
	jN = jM
	goto bx
ev:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bG:
	de = eZ
	ks = eY
	goto et
h:
	Fn2410(m, bW)
	a = m.M
	lQ = bV
	lR = bS
	lS = 1379
	lT = aJ
	lU = f
	lV = d
	goto dC
bH:
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kq
	kr = m.Env.PyErr_Occurred(m)
	a = m.M
	if kr == kq {
		goto bG
	}
	qJ = m.G27
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = Fn2484(m, kr, qK)
	a = m.M
	if qL != 0 {
		goto ew
	}
	bV = eZ
	bW = eY
	goto h
bI:
	kb = m.Env.PySequence_Contains(m, aJ, a0)
	a = m.M
	if 0 <= kb {
		goto ex
	}
	dd = a0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bV = bf
	bW = dd
	goto h
ak:
	bf = d
	j4 = 1
	a0 = eM
	j5 = eN
	j6 = d + 8
	j7 = jU
	j8 = d + 4
	j9 = jV
	ka = 0
	goto bI
bJ:
	j3 = 1
	*(*int32)(unsafe.Add(a, uint32(eL))) = j2 + j3
	eM = eL
	eN = j3
	goto ak
eq:
	j0 = 1
	if jW < j0 {
		goto es
	}
	qA = *(*int32)(unsafe.Add(a, uint32(jU)))
	eK = *(*int32)(unsafe.Add(a, uint32(qA)))
	j1 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < j1 {
		eM = eK
		eN = j0
		goto ak
	}
	j2 = j1
	eL = eK
	goto bJ
er:
	eJ = *(*int32)(unsafe.Add(a, uint32(jV)))
	jZ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if jZ < 1073741824 {
		j2 = jZ
		eL = eJ
		goto bJ
	}
	eM = eJ
	eN = jX
	goto ak
eo:
	eG = 0
	ag = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ag == eG {
		bV = eG
		bW = eG
		goto h
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(qz)+112))
	if eH == 0 {
		bV = ag
		bW = 0
		goto h
	}
	eI = 0
	jY = m.T0[eH].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	if jY == eI {
		eY = eI
		eZ = ag
		goto bH
	}
	bf = ag
	j4 = -1
	a0 = jY
	j5 = eI
	j6 = ag + 8
	j7 = ag + 12
	j8 = ag + 4
	j9 = ag + 16
	ka = eH
	goto bI
ex:
	if kb != 0 {
		kc = bs
		goto bK
	}
	qB = *(*int32)(unsafe.Add(a, uint32(af)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if c9 < qB {
		goto ey
	}
	qC = m.Env.PyList_Append(m, af, a0)
	a = m.M
	if qC == 0 {
		kc = c9
		goto bK
	}
	dd = a0
	goto aj
al:
	da = eP
	db = j4
	bg = a0
	bT = eQ
	dc = eR
am:
	switch da {
	case 0:
		goto ez
	case 1:
		goto eA
	default:
	}
	aK = db
	aL = bg
bL:
	if j5 == 0 {
		goto eB
	}
	qE = *(*int32)(unsafe.Add(a, uint32(j8)))
	qF = m.G37
	ke = *(*int32)(unsafe.Add(a, uint32(j6)))
	if qE != qF {
		goto eC
	}
	if aK < ke {
		goto eD
	}
	e0 = bf
	e1 = 0
	e2 = aL
	goto bC
bK:
	eP = 2
	eQ = kc
	eR = bs
	goto al
ey:
	eO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if !(1073741823 < eO) {
		eP = 0
		eQ = c9
		eR = eO
		goto al
	}
	eP = 1
	eQ = c9
	eR = eO
	goto al
bM:
	da = 1
	db = km
	bg = kn
	bT = ko
	dc = kp
	goto am
eA:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bT + 1
	qD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kd = 2
	*(*int32)(unsafe.Add(a, uint32(qD+bT<<(uint(kd)%32)))) = bg
	da = kd
	goto am
ez:
	*(*int32)(unsafe.Add(a, uint32(bg))) = dc + 1
	km = db
	kn = bg
	ko = bT
	kp = dc
	goto bM
eE:
	da = 0
	db = bU
	bg = ah
	bT = eW
	dc = eX
	goto am
bN:
	kj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kj {
		goto bO
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kk
	if kk != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bO:
	kl = m.Env.PySequence_Contains(m, aJ, ah)
	a = m.M
	if kl < 0 {
		dd = ah
		goto aj
	}
	if kl != 0 {
		aK = bU
		aL = ah
		goto bL
	}
	qH = *(*int32)(unsafe.Add(a, uint32(af)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if qH <= eW {
		goto eF
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eX < 1073741824 {
		goto eE
	}
	km = bU
	kn = ah
	ko = eW
	kp = eX
	goto bM
eB:
	ki = m.T0[ka].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	if ki != 0 {
		ah = ki
		bU = aK
		goto bN
	}
	eY = aL
	eZ = bf
	goto bH
an:
	ah = eV
	bU = aK + 1
	goto bN
bP:
	*(*int32)(unsafe.Add(a, uint32(eU))) = kh + 1
	eV = eU
	goto an
eC:
	if aK < ke {
		goto eG
	}
	e0 = bf
	e1 = 0
	e2 = aL
	goto bC
eD:
	qG = *(*int32)(unsafe.Add(a, uint32(j7)))
	eS = *(*int32)(unsafe.Add(a, uint32(qG+aK<<2)))
	kf = *(*int32)(unsafe.Add(a, uint32(eS)))
	if kf < 1073741824 {
		eU = eS
		kh = kf
		goto bP
	}
	eV = eS
	goto an
eG:
	eT = *(*int32)(unsafe.Add(a, uint32(j9+aK<<2)))
	kg = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < kg {
		eV = eT
		goto an
	}
	eU = eT
	kh = kg
	goto bP
eF:
	qI = m.Env.PyList_Append(m, af, ah)
	a = m.M
	if qI == 0 {
		aK = bU
		aL = ah
		goto bL
	}
	dd = ah
	goto aj
ew:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bG
bF:
	b3 = 0
	l = b3
	t = b3
	n = kS
	u = b3
	o = b
	v = r
	p = b3
	w = c
	x = kx
	y = e
	z = h
	A = i
	B = aJ
	C = f
	D = bX
	E = b3
	goto a
eu:
	qR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	qS = m.G22
	if qR == qS {
		goto eH
	}
	bY = av
	e5 = 0
	kD = -2147483646
	kE = aT
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e5
	a1 = Fn2447(m, bY, kE, kD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a1
	Fn2410(m, e5)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kF {
		goto bQ
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kG
	if kG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bQ:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e6
	if a1 == e6 {
		kS = e6
		goto bF
	}
	kH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kH {
		goto bR
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kI
	if kI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bR:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dg
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[655])))
	aM = Fn2441(m, qU)
	a = m.M
	if aM == dg {
		kR = dg
		goto eJ
	}
	qV = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	qW = m.G22
	if qV == qW {
		goto eK
	}
	a2 = aM
	b1 = 0
	dh = -2147483646
	di = aT
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	e9 = Fn2447(m, a2, di, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e9
	Fn2410(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kN {
		goto bS
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kO
	if kO != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bS:
	if e9 != 0 {
		goto eL
	}
	kR = 0
eJ:
	b2 = 0
	l = b2
	t = b2
	n = kR
	u = b2
	o = b
	v = r
	p = b2
	w = c
	x = 1382
	y = e
	z = h
	A = i
	B = aJ
	C = a1
	D = bX
	E = b2
	goto a
eH:
	df = *(*int32)(unsafe.Add(a, uint32(av)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kz {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kz + 1
eM:
	kA = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kA {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = kA + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	kB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kB {
		goto bT
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kC
	if kC != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bT:
	bY = df
	e5 = e4
	kD = 3
	kE = b + 112
	goto eI
eK:
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kJ {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = kJ + 1
eO:
	kK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kK {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kK + 1
eP:
	e7 = 3
	e8 = b + 112
	kL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kL {
		a2 = bZ
		b1 = b0
		dh = e7
		di = e8
		goto ao
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kM
	if kM != 0 {
		a2 = bZ
		b1 = b0
		dh = e7
		di = e8
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	a2 = bZ
	b1 = b0
	dh = e7
	di = e8
	goto ao
eL:
	kP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kP {
		goto bU
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kQ
	if kQ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bU:
	T = aJ
	U = e9
	V = bX
	goto dq
eh:
	q0 = m.Env.PyObject_GetAttr(m, H, kV)
	a = m.M
	aw = q0
	goto ei
ej:
	q4 = m.Env.PyObject_GetAttr(m, aw, kX)
	a = m.M
	bi = q4
	goto ek
el:
	q8 = m.Env.PyList_Append(m, aZ, H)
	a = m.M
	if q8 == 0 {
		at = H
		au = dj
		goto ag
	}
	goto bi
ds:
	k6 = 0
	k7 = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if k7 < k6 {
		Y = k6
		Z = k5
		aa = U
		goto b
	}
	k8 = k7
	goto dt
du:
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[656])))
	ax = Fn2441(m, rg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	fc = 1388
	if ax == 0 {
		Y = fb
		Z = fc
		aa = U
		goto b
	}
	if U == 0 {
		lb = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = lb + 70777
		rh = m.G35
		ri = *(*int32)(unsafe.Add(a, uint32(rh)))
		rj = m.Env.PyErr_Format(m, ri, lb+5851, b)
		a = m.M
		m2 = 0
		m3 = fc
		goto bj
	}
	rk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	rl = m.G22
	if rk == rl {
		goto eQ
	}
	b4 = ax
	fe = 0
	lg = -2147483646
	lh = aT
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fe
	rm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rm
	b5 = Fn2447(m, b4, lh, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b5
	Fn2410(m, fe)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < li {
		goto bV
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lj
	if lj != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bV:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ff
	if b5 == ff {
		Y = ff
		Z = fc
		aa = U
		goto b
	}
	lk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lk {
		aj = b5
		goto Z
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ll
	if ll != 0 {
		aj = b5
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aj = b5
	goto Z
eQ:
	dm = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lc {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = lc + 1
eS:
	ld = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ld {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = ld + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dm
	le = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < le {
		goto bW
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lf
	if lf != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bW:
	b4 = dm
	fe = fd
	lg = 3
	lh = b + 112
	goto eR
dv:
	rq = m.Env.PyObject_GetAttr(m, l3, lm)
	a = m.M
	W = rq
	goto dw
dx:
	lp = 0
	lq = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if lp <= lq {
		lr = lq
		goto dy
	}
	bl = lp
	bm = 0
	bn = lo
	goto f
dz:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b6
	lv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lv {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = lv + 1
eU:
	if aj == 0 {
		lw = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = lw + 70777
		rv = m.G35
		rw = *(*int32)(unsafe.Add(a, uint32(rv)))
		rx = m.Env.PyErr_Format(m, rw, lw+5851, b+80)
		a = m.M
		m2 = 0
		m3 = 1392
		goto bj
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fg
	dn = 1392
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[638])))
	ak = Fn2441(m, rz)
	a = m.M
	if ak == 0 {
		bl = 0
		bm = fg
		bn = dn
		goto f
	}
	rA = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[646])))
	rB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if ly == 0 {
		goto eV
	}
	rC = m.T0[ly].(func(*base.Module, int32, int32) int32)(m, l3, lx)
	a = m.M
	X = rC
eW:
	if X == 0 {
		bl = ak
		bm = fg
		bn = dn
		goto f
	}
	lz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lz {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = lz + 1
eX:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fh
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	b7 = m.Env.PyObject_VectorcallMethod(m, rF, b+112, int32(-2147483647), fh)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lA {
		goto ap
	}
	fi = lA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fi
	if fi != 0 {
		lC = fi
		goto eY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lB {
		goto ap
	}
	lC = lB
eY:
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lD
	if lD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	if b7 == 0 {
		bl = ak
		bm = fh
		bn = dn
		goto f
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	rH = m.G22
	if rG == rH {
		goto eZ
	}
	a3 = ak
	b9 = 0
	do = aT
	dp = -2147483646
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	ca = Fn2447(m, a3, do, dp)
	a = m.M
	Fn2410(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lI {
		goto bX
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lJ
	if lJ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bX:
	lK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lK {
		goto bY
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lL
	if lL != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bY:
	if ca == 0 {
		m0 = dn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	fl = 0
	fm = m.Env.PyObject_VectorcallMethod(m, rJ, b+112, int32(-2147483645), fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fm
	Fn2410(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl
	lM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lM {
		goto bZ
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lN
	if lN != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bZ:
	if fm != 0 {
		goto e0
	}
	bl = fl
	bm = 0
	bn = 1391
	goto f
eV:
	rD = m.Env.PyObject_GetAttr(m, l3, lx)
	a = m.M
	X = rD
	goto eW
eZ:
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lE {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = lE + 1
e1:
	lF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lF {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = lF + 1
e2:
	fj = 3
	fk = b + 112
	lG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lG {
		a3 = b8
		b9 = bj
		do = fk
		dp = fj
		goto aq
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lH
	if lH != 0 {
		a3 = b8
		b9 = bj
		do = fk
		dp = fj
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	a3 = b8
	b9 = bj
	do = fk
	dp = fj
	goto aq
e0:
	lO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lO {
		goto b0
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lP
	if lP != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	g = fm
	goto dA
dQ:
	dq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < lW {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = lW + 1
e3:
	lX = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lX {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = lX + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	lY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lY {
		goto b1
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lZ
	if lZ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b1:
	l4 = 2
	cb = dq
	fo = fn
	l5 = b + 112
	goto dR
bo:
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
	al = mz
	am = mA
	goto q
dT:
	I = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if I == 0 {
		Y = cc
		Z = az
		aa = g
		goto b
	}
	mn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mn {
		goto b2
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mo
	if mo != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b2:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ft
	rZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(rZ)+112))
	bk = m.T0[fu].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	if bk == ft {
		mp = ft
		goto e5
	}
	ci = m.T0[fu].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if ci != 0 {
		goto e6
	}
	mp = 1
e5:
	mq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mq {
		goto b3
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mr
	if mr != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b3:
	ms = 0
	r0 = Fn2678(m)
	a = m.M
	if r0 != 0 {
		Y = ms
		Z = az
		aa = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mp
	mt = m.G1
	if bk != 0 {
		goto e7
	}
	mu = 21106
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mt + mu
	r1 = m.G26
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = m.Env.PyErr_Format(m, r2, mt+41674, b+64)
	a = m.M
	Y = ms
	Z = az
	aa = g
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(fs))) = mj + 1
	cg = fs
	ch = mk
	goto bn
e9:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	mh = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mh {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mh + 1
fa:
	fr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741824 <= mi {
		cg = fr
		ch = cf
		goto bn
	}
	fs = fr
	mj = mi
	mk = cf
	goto bm
bl:
	if ce < 3 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	rS = m.G1
	rT = m.G26
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, rS+104471, b+32)
	a = m.M
	Y = cc
	Z = az
	aa = g
	goto b
dS:
	me = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if me == 2 {
		goto e9
	}
	ce = me
	goto bl
fb:
	fq = 0
	if ce < fq {
		Y = fq
		Z = az
		aa = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	mf = m.G1
	if ce == 1 {
		goto fc
	}
	mg = 21106
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf + mg
	rW = m.G26
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = m.Env.PyErr_Format(m, rX, mf+41674, b+48)
	a = m.M
	Y = fq
	Z = az
	aa = g
	goto b
fc:
	mg = 104795
	goto fd
e6:
	mv = 0
	r4 = m.T0[fu].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	r5 = Fn2681(m, r4, 2)
	a = m.M
	if mv <= r5 {
		goto fe
	}
	fA = ci
	fB = I
	fC = mv
	fD = az
	fE = T
	fF = g
	fG = V
	goto a4
e7:
	mu = 104795
	goto e8
fe:
	mw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mw {
		al = ci
		am = bk
		goto q
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mx
	if mx != 0 {
		al = ci
		am = bk
		goto q
	}
	my = I
	mz = ci
	mA = bk
	goto bo
dV:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fw
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[658])))
	aA = Fn2441(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	mC = 1397
	if aA == fw {
		mX = fw
		mY = mC
		goto b4
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	r9 = m.G22
	if r8 == r9 {
		goto ff
	}
	ds = 0
	cj = aA
	mH = b + 112 | 4
	mI = -2147483647
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ds
	sa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[659])))
	if a4 == 0 {
		mP = ds
		goto fh
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mJ {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = mJ + 1
fi:
	ck = m.Env.PyObject_Vectorcall(m, cj, mH, mI, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
	Fn2410(m, ds)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mK {
		goto b5
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mL
	if mL != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b5:
	mM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mM {
		goto b6
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mN
	if mN != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b6:
	mO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mO
	if ck != 0 {
		goto fj
	}
	mP = mO
fh:
	mQ = 0
	l = mP
	t = al
	n = mQ
	u = an
	o = b
	v = r
	p = mQ
	w = c
	x = mC
	y = e
	z = h
	A = i
	B = T
	C = g
	D = V
	E = am
	goto a
b4:
	mZ = 0
	l = mZ
	t = al
	n = mX
	u = an
	o = b
	v = r
	p = mZ
	w = c
	x = mY
	y = e
	z = h
	A = i
	B = T
	C = g
	D = V
	E = am
	goto a
ff:
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mD {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = mD + 1
fk:
	mE = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mE {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = mE + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	mF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mF {
		goto b7
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mG
	if mG != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b7:
	ds = fx
	cj = dr
	mH = b + 112
	mI = 2
	goto fg
fj:
	mR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mR {
		goto b8
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mS
	if mS != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b8:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = mT
	if g == 0 {
		mU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = mU + 70777
		sb = m.G35
		sc = *(*int32)(unsafe.Add(a, uint32(sb)))
		sd = m.Env.PyErr_Format(m, sc, mU+5851, b+16)
		a = m.M
		fy = 0
		dy = fy
		dz = al
		dA = fy
		dB = an
		dC = fy
		dD = 1401
		dE = T
		dF = V
		dG = am
		goto K
	}
	fz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if fz == 0 {
		mX = mT
		mY = 1401
		goto b4
	}
	mV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mV {
		dt = fz
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mV + 1
	se = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dt = se
fm:
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = g
	mW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mW {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = mW + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(dt)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	nv = dt
	ct = al
	cu = an
	nw = b
	cv = r
	dN = c
	cw = e
	cx = h
	cy = i
	cz = T
	cA = g
	cB = V
	cC = am
	goto ci
}
func Fn5204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32, l32 int32, l33 int32, l34 int32, l35 int32, l36 int32, l37 int32, l38 int32) int32 {
	a := m.M
	var fj, mR, c, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, b, df, mS, fG, mT, fH, mU int32
	var mV, fI, fJ, dg, bp, fK, mW, dh, mX, bq, fL, fM, fN, mY, mZ, m0 int32
	var di, m1, br, dj, fO, m2, fP, m3, fQ, m4, fR, m5, m6, fS, m7, m8 int32
	var m9, e, na, fT, nb, fU, nc, fV, fW, fX, fY, fZ, f0, nd, f1, cE int32
	var f2, ne, dk, nf, bs, f3, f4, f5, ng, nh, ni, dl, nj, aR, dm, f6 int32
	var cF, nk, nl, f7, nm, dn, nn, bt, f8, f9, no, np, nq, ga, do, gb int32
	var gc, gd, nr, ns, nt, d, nu, ge, nv, gf, nw, nx, gg, dp, gh, ny int32
	var dq, nz, bu, gi, gj, gk, nA, nB, nC, dr, nD, bv, ds, gl, nE, gm int32
	var nF, gn, nG, gp, nH, nI, gq, nJ, nK, nL, f, nM, gr, nN, gs, nO int32
	var nP, gt, cG, gu, nQ, dt, nR, bw, gv, gw, gx, nS, nT, nU, du, nV int32
	var aS, dv, gy, cH, nW, dw, nX, nY, gz, nZ, n0, bx, dx, gA, gB, cI int32
	var gC, gD, n1, dy, n2, by, gE, gF, gG, n3, n4, n5, dz, n6, bz, dA int32
	var gH, n7, gI, n8, gJ, n9, gK, oa, ob, gL, oc, od, oe, h, of, gM int32
	var og, gN, oh, oi, gO, dB, gP, oj, dC, ok, bA, gQ, gR, gS, ol, om int32
	var on, dD, oo, bB, dE, gT, op, gU, oq, gV, or, gW, os, ot, gX, ou int32
	var ov, ow, g, gY, ox, dF, oy, bC, gZ, g0, g1, oz, oA, oB, dG, oC int32
	var bD, dH, g2, oD, g3, oE, g4, oF, g5, oG, oH, g6, oI, oJ, oK, j int32
	var oL, g7, oM, g8, oN, oO, g9, dI, ha, oP, dJ, oQ, bE, hb, hc, hd int32
	var oR, oS, oT, dK, oU, bF, dL, he, oV, hf, oW, hg, oX, hh, oY, oZ int32
	var hi, o0, o1, o2, i, o3, hj, o4, hk, o5, o6, hl, dM, o7, hm, hn int32
	var o8, ho, hp, o9, pa, pb, bG, hq, pc, pd, pe, pf, hr, hs, ht, hu int32
	var hv, hw, hx, ae, pg, ph, pi, pj, hy, hz, hA, dN, af, k, pk, hB int32
	var pl, hC, pm, pn, hD, hE, hF, hG, hH, po, dO, pp, bH, hI, hJ, hK int32
	var pq, pr, ps, dP, pt, dQ, bI, hL, pu, hM, pv, hN, pw, hO, px, py int32
	var hP, pz, pA, pB, l, pC, hQ, pD, hR, pE, pF, hS, dR, pG, pH, bJ int32
	var hT, hU, pI, hV, pJ, hW, pK, hX, pL, pM, hY, pN, pO, pP, o, pQ int32
	var hZ, pR, h0, pS, pT, h1, dS, pU, pV, bK, h2, h3, pW, h4, pX, h5 int32
	var pY, h6, pZ, p0, h7, p1, p2, p3, p, p4, h8, p5, h9, p6, p7, ia int32
	var dT, p8, p9, bL, ib, ic, qa, id, qb, ie, qc, ig, qd, qe, ih, qf int32
	var qg, qh, R, qi, ii, qj, ij, qk, ql, ik, dU, qm, qn, bM, il, im int32
	var qo, in, qp, io, qq, ip, qr, qs, iq, qt, qu, qv, T, qw, ir, qx int32
	var is, qy, qz, it, dV, qA, qB, bN, iu, iv, qC, iw, qD, ix, qE, iy int32
	var qF, qG, iz, qH, qI, qJ, U, qK, iA, qL, iB, qM, qN, iC, dW, qO int32
	var qP, bO, iD, iE, qQ, iF, qR, iG, qS, iH, qT, qU, iI, qV, qW, qX int32
	var W, qY, iJ, qZ, iK, q0, q1, iL, cJ, q2, q3, bP, iM, iN, q4, iO int32
	var q5, iP, iQ, iR, iS, q6, V, q7, iT, q8, iU, q9, ra, iV, dX, rb int32
	var rc, bQ, iW, iX, rd, iY, re, iZ, rf, i0, rg, rh, i1, ri, rj, rk int32
	var X, rl, i2, rm, i3, rn, ro, i4, dY, rp, rq, bR, i5, i6, rr, i7 int32
	var rs, i8, rt, i9, ru, rv, ja, rw, rx, ry, Y, rz, jb, rA, jc, rB int32
	var rC, jd, dZ, rD, rE, bS, je, jf, rF, jg, rG, jh, rH, ji, rI, rJ int32
	var jj, rK, rL, rM, Z, rN, jk, rO, jl, rP, rQ, jm, d0, rR, rS, bT int32
	var jn, jo, rT, jp, rU, jq, rV, jr, rW, rX, js, rY, rZ, r0, aa, r1 int32
	var jt, r2, ju, r3, r4, jv, d1, r5, r6, bU, jw, jx, r7, jy, r8, jz int32
	var r9, jA, sa, sb, jB, sc, sd, se, ab, sf, jC, sg, jD, sh, si, jE int32
	var d2, sj, sk, bV, jF, jG, sl, jH, sm, jI, sn, jJ, so, sp, jK, sq int32
	var sr, ss, ac, st, jL, su, jM, sv, sw, jN, d3, sx, sy, bW, jO, jP int32
	var sz, jQ, sA, jR, sB, jS, sC, sD, jT, sE, sF, sG, ad, sH, jU, sI int32
	var jV, sJ, sK, jW, S, sL, sM, bX, jX, jY, sN, sO, sP, sQ, sR, bY int32
	var jZ, j0, sS, sT, sU, sV, sW, bZ, j1, j2, sX, sY, sZ, s0, s1, b0 int32
	var j3, j4, s2, s3, s4, s5, s6, b1, j5, j6, s7, s8, s9, ta, tb, b2 int32
	var j7, j8, tc, td, te, tf, tg, b3, j9, ka, th, ti, tj, tk, tl, b4 int32
	var kb, kc, tm, tn, to, tp, tq, b5, kd, ke, tr, ts, tt, tu, tv, b6 int32
	var kf, kg, tw, tx, ty, tz, tA, b7, kh, ki, tB, tC, tD, tE, tF, b8 int32
	var kj, kk, tG, tH, tI, tJ, tK, b9, kl, km, tL, tM, tN, tO, tP, ca int32
	var kn, ko, tQ, tR, tS, tT, tU, cb, kp, kq, tV, tW, tX, tY, kr, tZ int32
	var t0, ks, kt, ku, ah, t1, kv, t2, kw, t3, t4, kx, ky, kz, t5, ag int32
	var d4, t6, kA, d5, cc, cd, kB, t7, cK, kC, ce, t8, t9, aT, kD, kE int32
	var ua, kF, kG, cL, kH, kI, kJ, kK, ai, ub, kL, uc, kM, ud, ue, kN int32
	var kO, kP, uf, kQ, ug, kR, uh, ui, uj, uk, kS, ul, um, aj, un, kT int32
	var uo, kU, up, uq, kV, kW, kX, ur, us, ak, ut, kY, uu, kZ, uv, uw int32
	var k0, k1, k2, ux, k3, uy, k4, uz, uA, uB, uC, k5, k6, k7, k8, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, aU, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, k9, la, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, lb, lc, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, al, am, an, ld, le, lf, lg, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, cf, cg, ch, ff, fg, lh, li, lj int32
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, q, r, s, n, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, dd, lO, lP, de, lQ, lR, lS, fh, ci, cj int32
	var fi, bm, bn, bo, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, lT, lU, lV, lW, lX, lY, lZ, ma int32
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq int32
	var mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG int32
	var mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	fj = 0
	mR = m.G0
	c = mR - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fk {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fk + 1
b3:
	fl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fl + 1
b4:
	fm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fm {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = fm + 1
b5:
	fn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < fn {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = fn + 1
b6:
	fo = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fo {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = fo + 1
b7:
	fp = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < fp {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = fp + 1
b8:
	fq = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < fq {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = fq + 1
b9:
	fr = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < fr {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = fr + 1
ca:
	fs = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < fs {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = fs + 1
cb:
	ft = *(*int32)(unsafe.Add(a, uint32(l10)))
	if 1073741823 < ft {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l10))) = ft + 1
cc:
	fu = *(*int32)(unsafe.Add(a, uint32(l11)))
	if 1073741823 < fu {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l11))) = fu + 1
cd:
	fv = *(*int32)(unsafe.Add(a, uint32(l12)))
	if 1073741823 < fv {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l12))) = fv + 1
ce:
	fw = *(*int32)(unsafe.Add(a, uint32(l13)))
	if 1073741823 < fw {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(l13))) = fw + 1
cf:
	fx = *(*int32)(unsafe.Add(a, uint32(l14)))
	if 1073741823 < fx {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l14))) = fx + 1
cg:
	fy = *(*int32)(unsafe.Add(a, uint32(l15)))
	if 1073741823 < fy {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l15))) = fy + 1
ch:
	fz = *(*int32)(unsafe.Add(a, uint32(l16)))
	if 1073741823 < fz {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l16))) = fz + 1
ci:
	fA = *(*int32)(unsafe.Add(a, uint32(l17)))
	if 1073741823 < fA {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l17))) = fA + 1
cj:
	fB = *(*int32)(unsafe.Add(a, uint32(l18)))
	if 1073741823 < fB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l18))) = fB + 1
ck:
	fC = *(*int32)(unsafe.Add(a, uint32(l19)))
	if 1073741823 < fC {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l19))) = fC + 1
cl:
	fD = *(*int32)(unsafe.Add(a, uint32(l20)))
	if 1073741823 < fD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l20))) = fD + 1
cm:
	fE = *(*int32)(unsafe.Add(a, uint32(l21)))
	if 1073741823 < fE {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l21))) = fE + 1
cn:
	fF = *(*int32)(unsafe.Add(a, uint32(l22)))
	if 1073741823 < fF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l22))) = fF + 1
co:
	b = m.Env.PyDict_New(m)
	a = m.M
	if b != 0 {
		goto cp
	}
	df = 0
	fX = 272
	fY = df
	fZ = df
	f0 = df
cq:
	q = l2
	r = l15
	s = fX
	n = c
	t = fY
	u = fZ
	v = f0
	w = l1
	x = l3
	y = l4
	z = l5
	A = l6
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
a:
	dd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dd == 0 {
		goto o
	}
	lO = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lO {
		goto o
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lP
	if lP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
o:
	de = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if de == 0 {
		goto p
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lQ {
		goto p
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lR
	if lR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
p:
	lS = m.G1
	Fn5078(m, lS+75327, s, lS+1639)
	a = m.M
	fh = 0
	ci = q
	cj = r
	fi = n
	bm = t
	bn = u
	bo = v
	ck = w
	cl = x
	cm = y
	cn = z
	co = A
	cp = B
	cq = C
	cr = D
	cs = E
	ct = F
	cu = G
	cv = H
	cw = I
	cx = J
	cy = K
	cz = L
	cA = N
	cB = O
	cC = P
	cD = Q
ai:
	if bm == 0 {
		goto q
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lT {
		goto q
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lU
	if lU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
q:
	if bo == 0 {
		goto r
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lV {
		goto r
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lW
	if lW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
r:
	if bn == 0 {
		goto s
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lX {
		goto s
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lY
	if lY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
s:
	lZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lZ {
		goto aj
	}
	ma = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ma
	if ma != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aj:
	mb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mb {
		goto ak
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mc
	if mc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ak:
	md = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < md {
		goto al
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = me
	if me != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
al:
	mf = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mf {
		goto am
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mg
	if mg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
am:
	mh = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mh {
		goto an
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = mi
	if mi != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
an:
	mj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < mj {
		goto ao
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = mk
	if mk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ao:
	ml = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ml {
		goto ap
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mm
	if mm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ap:
	mn = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mn {
		goto aq
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mo
	if mo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aq:
	mp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mp {
		goto ar
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mq
	if mq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ar:
	mr = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mr {
		goto as
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ms
	if ms != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
as:
	mt = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mt {
		goto at
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mu
	if mu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
at:
	mv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mv {
		goto au
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = mw
	if mw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
au:
	mx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mx {
		goto av
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = my
	if my != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
av:
	mz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mz {
		goto aw
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = mA
	if mA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aw:
	mB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mB {
		goto ax
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mC
	if mC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ax:
	mD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mD {
		goto ay
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mE
	if mE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ay:
	mF = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mF {
		goto az
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mG
	if mG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
az:
	mH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mH {
		goto aA
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mI
	if mI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aA:
	mJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mJ {
		goto aB
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mK
	if mK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aB:
	mL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mL {
		goto aC
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mM
	if mM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aC:
	mN = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mN {
		goto aD
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mO
	if mO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aD:
	mP = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mP {
		goto aE
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mQ
	if mQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aE:
	m.G0 = fi + 16
	return fh
b:
	q = aO
	r = l15
	s = aP
	n = c
	t = b
	u = aQ
	v = 0
	w = e
	x = l3
	y = l4
	z = l5
	A = l6
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
aF:
	aO = l2
	aP = 280
	aQ = cE
	goto b
aG:
	aO = l2
	aP = 281
	aQ = cE
	goto b
c:
	q = ao
	r = aA
	s = aI
	n = c
	t = aJ
	u = aK
	v = aL
	w = aM
	x = aN
	y = ap
	z = aq
	A = ar
	B = as
	C = at
	D = au
	E = av
	F = aw
	G = ax
	H = ay
	I = az
	J = aB
	K = aC
	L = aD
	N = aE
	O = aF
	P = aG
	Q = aH
	goto a
aH:
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = 292
	aJ = b
	aK = cG
	aL = 0
	aM = e
	aN = f
	goto c
aI:
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
	ao = lo
	ap = lp
	aq = lq
	ar = lr
	as = ls
	at = lt
	au = lu
	av = lv
	aw = lw
	ax = lx
	ay = ly
	az = lz
	aA = lA
	aB = lB
	aC = lC
	aD = lD
	aE = lE
	aF = lF
	aG = lG
	aH = lH
	aI = lI
	aJ = lK
	aK = lL
	aL = ln
	aM = lM
	aN = lN
	goto c
aJ:
	q = d
	r = l15
	s = lk
	n = c
	t = b
	u = ll
	v = lm
	w = e
	x = f
	y = h
	z = l5
	A = l6
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
aK:
	lk = lj
	ll = dB
	lm = 0
	goto aJ
aL:
	q = d
	r = l15
	s = lh
	n = c
	t = b
	u = li
	v = 0
	w = e
	x = f
	y = h
	z = g
	A = l6
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
t:
	q = d
	r = l15
	s = ff
	n = c
	t = b
	u = fg
	v = 0
	w = e
	x = f
	y = h
	z = g
	A = j
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
e:
	q = d
	r = l15
	s = cf
	n = c
	t = b
	u = cg
	v = ch
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
u:
	q = d
	r = l15
	s = fd
	n = c
	t = b
	u = fe
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
v:
	q = d
	r = l15
	s = fb
	n = c
	t = b
	u = fc
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
w:
	q = d
	r = l15
	s = e9
	n = c
	t = b
	u = fa
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
x:
	q = d
	r = l15
	s = e7
	n = c
	t = b
	u = e8
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
y:
	q = d
	r = l15
	s = e5
	n = c
	t = b
	u = e6
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
z:
	q = d
	r = l15
	s = e3
	n = c
	t = b
	u = e4
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
aM:
	q = d
	r = ld
	s = le
	n = c
	t = b
	u = lf
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = l16
	K = l17
	L = l18
	N = lg
	O = l20
	P = l21
	Q = l22
	goto a
d:
	ld = al
	le = am
	lf = an
	lg = l19
	goto aM
A:
	ld = V
	le = e1
	lf = e2
	lg = X
	goto aM
B:
	q = d
	r = V
	s = eZ
	n = c
	t = b
	u = e0
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = l17
	L = l18
	N = X
	O = l20
	P = l21
	Q = l22
	goto a
C:
	q = d
	r = V
	s = eX
	n = c
	t = b
	u = eY
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = l17
	L = Z
	N = X
	O = l20
	P = l21
	Q = l22
	goto a
D:
	q = d
	r = V
	s = eV
	n = c
	t = b
	u = eW
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = l20
	P = l21
	Q = l22
	goto a
E:
	q = d
	r = V
	s = eT
	n = c
	t = b
	u = eU
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = l21
	Q = l22
	goto a
g:
	lb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lb {
		q = aV
		r = aW
		s = aX
		n = c
		t = aZ
		u = a0
		v = a1
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		C = a8
		D = a9
		E = ba
		F = bb
		G = bc
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		goto a
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lc
	if lc == 0 {
		ln = a1
		lo = aV
		lp = a4
		lq = a5
		lr = a6
		ls = a7
		lt = a8
		lu = a9
		lv = ba
		lw = bb
		lx = bc
		ly = bd
		lz = be
		lA = aW
		lB = bf
		lC = bg
		lD = bh
		lE = bi
		lF = bj
		lG = bk
		lH = bl
		lI = aX
		lJ = aY
		lK = aZ
		lL = a0
		lM = a2
		lN = a3
		goto aI
	}
	q = aV
	r = aW
	s = aX
	n = c
	t = aZ
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = bf
	K = bg
	L = bh
	N = bi
	O = bj
	P = bk
	Q = bl
	goto a
aN:
	if ev == 0 {
		q = es
		r = et
		s = eu
		n = c
		t = ew
		u = ex
		v = ey
		w = ez
		x = eA
		y = eB
		z = eC
		A = eD
		B = eE
		C = eF
		D = eG
		E = eH
		F = eI
		G = eJ
		H = eK
		I = eL
		J = eM
		K = eN
		L = eO
		N = eP
		O = eQ
		P = eR
		Q = eS
		goto a
	}
	aV = es
	aW = et
	aX = eu
	aY = ev
	aZ = ew
	a0 = ex
	a1 = ey
	a2 = ez
	a3 = eA
	a4 = eB
	a5 = eC
	a6 = eD
	a7 = eE
	a8 = eF
	a9 = eG
	ba = eH
	bb = eI
	bc = eJ
	bd = eK
	be = eL
	bf = eM
	bg = eN
	bh = eO
	bi = eP
	bj = eQ
	bk = eR
	bl = eS
	goto g
h:
	k9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < k9 {
		goto aO
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = la
	if la != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aO:
	es = cM
	et = cN
	eu = cO
	ev = cP
	ew = cT
	ex = cQ
	ey = cR
	ez = cS
	eA = cU
	eB = cV
	eC = cW
	eD = cX
	eE = cY
	eF = cZ
	eG = c0
	eH = c1
	eI = c2
	eJ = c3
	eK = c4
	eL = c5
	eM = c6
	eN = c7
	eO = c8
	eP = c9
	eQ = da
	eR = db
	eS = dc
	goto aN
aP:
	cE = 0
	if cE <= f1 {
		goto cr
	}
	aO = l2
	aP = 278
	aQ = cE
	goto b
cs:
	nd = m.Env.PyObject_SetAttr(m, l0, fT, e)
	a = m.M
	f1 = nd
	goto aP
cp:
	mS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[660])))
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(mT)+76))
	if fH == 0 {
		goto ct
	}
	mU = m.T0[fH].(func(*base.Module, int32, int32, int32) int32)(m, l0, fG, b)
	a = m.M
	fI = mU
cu:
	fJ = 0
	if fJ <= fI {
		goto cv
	}
	dg = 0
	aU = b
	cM = l2
	cN = l15
	cO = 272
	cP = dg
	cQ = dg
	cR = dg
	cS = l1
	cT = fJ
	cU = l3
	cV = l4
	cW = l5
	cX = l6
	cY = l7
	cZ = l8
	c0 = l9
	c1 = l10
	c2 = l11
	c3 = l12
	c4 = l13
	c5 = l14
	c6 = l16
	c7 = l17
	c8 = l18
	c9 = l19
	da = l20
	db = l21
	dc = l22
	goto h
ct:
	mV = m.Env.PyObject_SetAttr(m, l0, fG, b)
	a = m.M
	fI = mV
	goto cu
cv:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bp {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bp + 1
	if bp == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
F:
	fK = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[661])))
	dh = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[662])))
	mX = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, mW, dh, mX)
	a = m.M
	if bq == 0 {
		goto cw
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fL < 1073741824 {
		goto cx
	}
	if l1 == bq {
		goto G
	}
aQ:
	fS = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[663])))
	m9 = m.Env.PyDict_SetItem(m, b, m8, l1)
	a = m.M
	if m9 < fS {
		goto cy
	}
	e = l1
H:
	na = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[663])))
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if fU == 0 {
		goto cs
	}
	nc = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, l0, fT, e)
	a = m.M
	f1 = nc
	goto aP
aR:
	fX = fV
	fY = b
	fZ = fW
	f0 = 0
	goto cq
cy:
	fV = 277
	fW = fS
	goto aR
aS:
	fV = 274
	fW = 0
	goto aR
G:
	m2 = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < fP {
		goto cz
	}
	m3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m3))) = fP + 1
cz:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m4 = m.G5
	if 1073741823 < fQ {
		e = m4
		goto H
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fR
	m5 = m.G5
	if fR != 0 {
		e = m5
		goto H
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	m6 = m.G5
	e = m6
	goto H
aT:
	if 1073741823 < dj {
		goto aU
	}
	fO = dj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fO
	if fO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	if l1 != br {
		goto aQ
	}
	goto G
cw:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto cA
	}
	mY = m.G17
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fN, mZ)
	a = m.M
	if m0 == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	di = Fn5081(m, dh)
	a = m.M
	if di == 0 {
		goto aS
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(di)))
	br = di
	dj = m1
	goto aT
cx:
	fM = fL + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fM
	br = bq
	dj = fM
	goto aT
aU:
	if l1 != br {
		goto aQ
	}
	goto G
cr:
	f2 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[661])))
	dk = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[662])))
	nf = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, ne, dk, nf)
	a = m.M
	if bs == 0 {
		goto cB
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f3 {
		cF = bs
		goto I
	}
	f4 = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f4
	aR = bs
	dm = f4
cC:
	if 1073741823 < dm {
		cF = aR
		goto I
	}
	f6 = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f6
	if f6 != 0 {
		cF = aR
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	cF = aR
I:
	nk = m.G1
	if l2 == cF {
		goto cD
	}
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[664])))
	if l2 != nl {
		goto cE
	}
cD:
	f7 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[661])))
	dn = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[665])))
	nn = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, nm, dn, nn)
	a = m.M
	if bt == 0 {
		goto cF
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f8 {
		do = bt
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = f8 + 1
	do = bt
aV:
	gb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aW:
	d = do
cG:
	nu = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[666])))
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(nv)+76))
	if gf == 0 {
		goto cH
	}
	nw = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, l0, ge, d)
	a = m.M
	gg = nw
cI:
	dp = 0
	if dp <= gg {
		goto cJ
	}
	aO = d
	aP = 284
	aQ = dp
	goto b
cB:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto cK
	}
	ng = m.G17
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, f5, nh)
	a = m.M
	if ni == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	dl = Fn5081(m, dk)
	a = m.M
	if dl == 0 {
		goto aF
	}
	nj = *(*int32)(unsafe.Add(a, uint32(dl)))
	aR = dl
	dm = nj
	goto cC
cE:
	gd = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[666])))
	nt = m.Env.PyDict_SetItem(m, b, ns, l2)
	a = m.M
	if gd <= nt {
		d = l2
		goto cG
	}
	aO = l2
	aP = 283
	aQ = gd
	goto b
cF:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cL
	}
	no = m.G17
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = m.Env.PyErr_GivenExceptionMatches(m, f9, np)
	a = m.M
	if nq == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	ga = Fn5081(m, dn)
	a = m.M
	if ga == 0 {
		goto aG
	}
	do = ga
	goto aV
cH:
	nx = m.Env.PyObject_SetAttr(m, l0, ge, d)
	a = m.M
	gg = nx
	goto cI
cJ:
	gh = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[661])))
	dq = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[662])))
	nz = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, ny, dq, nz)
	a = m.M
	if bu == 0 {
		goto cM
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bu)))
	if gi < 1073741824 {
		goto cN
	}
	if l3 == bu {
		goto J
	}
aX:
	gq = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[667])))
	nL = m.Env.PyDict_SetItem(m, b, nK, l3)
	a = m.M
	if nL < gq {
		goto cO
	}
	f = l3
K:
	nM = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[667])))
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(nN)+76))
	if gs == 0 {
		goto cP
	}
	nO = m.T0[gs].(func(*base.Module, int32, int32, int32) int32)(m, l0, gr, f)
	a = m.M
	gt = nO
cQ:
	cG = 0
	if cG <= gt {
		goto cR
	}
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = 290
	aJ = b
	aK = cG
	aL = 0
	aM = e
	aN = f
	goto c
i:
	pk = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[668])))
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(pl)+76))
	if hC == 0 {
		goto cS
	}
	pm = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, l0, hB, af)
	a = m.M
	hD = pm
cT:
	hE = 0
	if hE <= hD {
		goto cU
	}
	d9 = af
	ea = l15
	eb = 319
	ec = 0
	ed = hE
	ee = l8
	ef = l9
	eg = l10
	eh = l11
	ei = l12
	ej = l13
	ek = l14
	el = l16
	em = l17
	en = l18
	eo = l19
	ep = l20
	eq = l21
	er = l22
cV:
	if d9 == 0 {
		es = d
		et = ea
		eu = eb
		ev = ec
		ew = b
		ex = ed
		ey = k
		ez = e
		eA = f
		eB = h
		eC = g
		eD = j
		eE = i
		eF = ee
		eG = ef
		eH = eg
		eI = eh
		eJ = ei
		eK = ej
		eL = ek
		eM = el
		eN = em
		eO = en
		eP = eo
		eQ = ep
		eR = eq
		eS = er
		goto aN
	}
	aU = d9
	cM = d
	cN = ea
	cO = eb
	cP = ec
	cQ = ed
	cR = k
	cS = e
	cT = b
	cU = f
	cV = h
	cW = g
	cX = j
	cY = i
	cZ = ee
	c0 = ef
	c1 = eg
	c2 = eh
	c3 = ei
	c4 = ej
	c5 = ek
	c6 = el
	c7 = em
	c8 = en
	c9 = eo
	da = ep
	db = eq
	dc = er
	goto h
f:
	pg = m.G12
	if g == pg {
		goto aY
	}
	ph = m.G11
	if g == ph {
		goto aY
	}
	pi = m.G5
	if g != pi {
		goto cW
	}
aY:
	pj = m.G12
	hz = base.B2i32(g == pj)
cX:
	if hz == 0 {
		goto cY
	}
	hA = *(*int32)(unsafe.Add(a, uint32(g)))
	if hA <= 1073741823 {
		goto cZ
	}
	af = g
	k = ae
	goto i
aZ:
	hx = m.G12
	*(*int32)(unsafe.Add(a, uint32(hx))) = hw + 1
	ae = hx
	goto f
c0:
	ff = 315
	fg = hi
	goto t
j:
	o3 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[669])))
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(o4)+76))
	if hk == 0 {
		goto c1
	}
	o5 = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, l0, hj, i)
	a = m.M
	hl = o5
c2:
	dM = 0
	if dM <= hl {
		goto c3
	}
	cf = 316
	cg = dM
	ch = 0
	goto e
L:
	hi = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[669])))
	o2 = m.Env.PyDict_SetItem(m, b, o1, l7)
	a = m.M
	if o2 < hi {
		goto c0
	}
	i = l7
	goto j
a0:
	ff = 312
	fg = dI
	goto t
c4:
	lh = 309
	li = g6
	goto aL
k:
	oL = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[670])))
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(oM)+76))
	if g8 == 0 {
		goto c5
	}
	oN = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, l0, g7, j)
	a = m.M
	g9 = oN
c6:
	dI = 0
	if dI <= g9 {
		goto c7
	}
	ff = 310
	fg = dI
	goto t
M:
	g6 = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[670])))
	oK = m.Env.PyDict_SetItem(m, b, oJ, l6)
	a = m.M
	if oK < g6 {
		goto c4
	}
	j = l6
	goto k
a1:
	lh = 306
	li = dB
	goto aL
c8:
	lk = 304
	ll = 0
	lm = gX
	goto aJ
l:
	gY = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[661])))
	dF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[662])))
	oy = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dF, oy)
	a = m.M
	if bC == 0 {
		goto c9
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if gZ < 1073741824 {
		goto da
	}
	if l6 == bC {
		goto N
	}
	goto M
O:
	gX = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[668])))
	ow = m.Env.PyDict_SetItem(m, b, ov, l5)
	a = m.M
	if ow < gX {
		goto c8
	}
	g = l5
	goto l
a2:
	lj = 301
	goto aK
db:
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = 298
	aJ = b
	aK = gL
	aL = 0
	aM = e
	aN = f
	goto c
m:
	of = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[671])))
	og = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(og)+76))
	if gN == 0 {
		goto dc
	}
	oh = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, l0, gM, h)
	a = m.M
	gO = oh
dd:
	dB = 0
	if dB <= gO {
		goto de
	}
	lj = 299
	goto aK
P:
	gL = 0
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[671])))
	oe = m.Env.PyDict_SetItem(m, b, od, l4)
	a = m.M
	if oe < gL {
		goto db
	}
	h = l4
	goto m
a3:
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = 295
	aJ = b
	aK = cG
	aL = 0
	aM = e
	aN = f
	goto c
cO:
	aO = d
	aP = 289
	aQ = gq
	goto b
a4:
	aO = d
	aP = 286
	aQ = dp
	goto b
J:
	nE = m.G5
	gm = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < gm {
		goto df
	}
	nF = m.G5
	*(*int32)(unsafe.Add(a, uint32(nF))) = gm + 1
df:
	gn = *(*int32)(unsafe.Add(a, uint32(l3)))
	nG = m.G5
	if 1073741823 < gn {
		f = nG
		goto K
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = gp
	nH = m.G5
	if gp != 0 {
		f = nH
		goto K
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	nI = m.G5
	f = nI
	goto K
a5:
	if 1073741823 < ds {
		goto a6
	}
	gl = ds + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gl
	if gl != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	if l3 != bv {
		goto aX
	}
	goto J
cM:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto dg
	}
	nA = m.G17
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, gk, nB)
	a = m.M
	if nC == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	dr = Fn5081(m, dq)
	a = m.M
	if dr == 0 {
		goto a4
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dr)))
	bv = dr
	ds = nD
	goto a5
cN:
	gj = gi + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gj
	bv = bu
	ds = gj
	goto a5
a6:
	if l3 != bv {
		goto aX
	}
	goto J
cP:
	nP = m.Env.PyObject_SetAttr(m, l0, gr, f)
	a = m.M
	gt = nP
	goto cQ
cR:
	gu = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[661])))
	dt = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[665])))
	nR = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, nQ, dt, nR)
	a = m.M
	if bw == 0 {
		goto dh
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gv {
		cH = bw
		goto Q
	}
	gw = gv + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gw
	aS = bw
	dv = gw
di:
	if 1073741823 < dv {
		cH = aS
		goto Q
	}
	gy = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gy
	if gy != 0 {
		cH = aS
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	cH = aS
Q:
	nW = m.G5
	if f == nW {
		goto a7
	}
	if d == cH {
		goto a7
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nY
	gz = 293
	nZ = m.G13
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	bx = Fn5063(m, n0, c+4, -2147483647, dw)
	a = m.M
	if bx != 0 {
		goto dj
	}
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = gz
	aJ = b
	aK = dw
	aL = 0
	aM = e
	aN = f
	goto c
dh:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto dk
	}
	nS = m.G17
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_GivenExceptionMatches(m, gx, nT)
	a = m.M
	if nU == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	du = Fn5081(m, dt)
	a = m.M
	if du == 0 {
		goto aH
	}
	nV = *(*int32)(unsafe.Add(a, uint32(du)))
	aS = du
	dv = nV
	goto di
a7:
	gD = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[661])))
	dy = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[662])))
	n2 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, n1, dy, n2)
	a = m.M
	if by == 0 {
		goto dl
	}
	gE = *(*int32)(unsafe.Add(a, uint32(by)))
	if gE < 1073741824 {
		goto dm
	}
	if l4 == by {
		goto R
	}
	goto P
dj:
	dx = 0
	Fn5112(m, bx, dx, dx)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if !(gA <= 1073741823) {
		ao = d
		ap = l4
		aq = l5
		ar = l6
		as = l7
		at = l8
		au = l9
		av = l10
		aw = l11
		ax = l12
		ay = l13
		az = l14
		aA = l15
		aB = l16
		aC = l17
		aD = l18
		aE = l19
		aF = l20
		aG = l21
		aH = l22
		aI = gz
		aJ = b
		aK = 0
		aL = dx
		aM = e
		aN = f
		goto c
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gB
	cI = 0
	gC = 293
	if gB != 0 {
		q = d
		r = l15
		s = gC
		n = c
		t = b
		u = cI
		v = cI
		w = e
		x = f
		y = l4
		z = l5
		A = l6
		B = l7
		C = l8
		D = l9
		E = l10
		F = l11
		G = l12
		H = l13
		I = l14
		J = l16
		K = l17
		L = l18
		N = l19
		O = l20
		P = l21
		Q = l22
		goto a
	}
	ln = cI
	lo = d
	lp = l4
	lq = l5
	lr = l6
	ls = l7
	lt = l8
	lu = l9
	lv = l10
	lw = l11
	lx = l12
	ly = l13
	lz = l14
	lA = l15
	lB = l16
	lC = l17
	lD = l18
	lE = l19
	lF = l20
	lG = l21
	lH = l22
	lI = gC
	lJ = bx
	lK = b
	lL = cI
	lM = e
	lN = f
	goto aI
R:
	n7 = m.G5
	gI = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < gI {
		goto dn
	}
	n8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n8))) = gI + 1
dn:
	gJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	n9 = m.G5
	if 1073741823 < gJ {
		h = n9
		goto m
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = gK
	oa = m.G5
	if gK != 0 {
		h = oa
		goto m
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	ob = m.G5
	h = ob
	goto m
a8:
	if 1073741823 < dA {
		goto a9
	}
	gH = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gH
	if gH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	if l4 != bz {
		goto P
	}
	goto R
dl:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto do
	}
	n3 = m.G17
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_GivenExceptionMatches(m, gG, n4)
	a = m.M
	if n5 == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	dz = Fn5081(m, dy)
	a = m.M
	if dz == 0 {
		goto a3
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dz)))
	bz = dz
	dA = n6
	goto a8
dm:
	gF = gE + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = gF
	bz = by
	dA = gF
	goto a8
a9:
	if l4 != bz {
		goto P
	}
	goto R
dc:
	oi = m.Env.PyObject_SetAttr(m, l0, gM, h)
	a = m.M
	gO = oi
	goto dd
de:
	gP = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[661])))
	dC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[662])))
	ok = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oj, dC, ok)
	a = m.M
	if bA == 0 {
		goto dp
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if gQ < 1073741824 {
		goto dq
	}
	if l5 != bA {
		goto O
	}
ba:
	op = m.G5
	gU = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < gU {
		goto dr
	}
	oq = m.G5
	*(*int32)(unsafe.Add(a, uint32(oq))) = gU + 1
dr:
	gV = *(*int32)(unsafe.Add(a, uint32(l5)))
	or = m.G5
	if 1073741823 < gV {
		g = or
		goto l
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = gW
	os = m.G5
	if gW != 0 {
		g = os
		goto l
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ot = m.G5
	g = ot
	goto l
bb:
	if 1073741823 < dE {
		goto bc
	}
	gT = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gT
	if gT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	if l5 != bB {
		goto O
	}
	goto ba
dp:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto ds
	}
	ol = m.G17
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, gS, om)
	a = m.M
	if on == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	dD = Fn5081(m, dC)
	a = m.M
	if dD == 0 {
		goto a2
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dD)))
	bB = dD
	dE = oo
	goto bb
dq:
	gR = gQ + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gR
	bB = bA
	dE = gR
	goto bb
bc:
	if l5 != bB {
		goto O
	}
	goto ba
N:
	oD = m.G5
	g3 = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < g3 {
		goto dt
	}
	oE = m.G5
	*(*int32)(unsafe.Add(a, uint32(oE))) = g3 + 1
dt:
	g4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	oF = m.G5
	if 1073741823 < g4 {
		j = oF
		goto k
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = g5
	oG = m.G5
	if g5 != 0 {
		j = oG
		goto k
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	oH = m.G5
	j = oH
	goto k
bd:
	if 1073741823 < dH {
		goto be
	}
	g2 = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g2
	if g2 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	if l6 != bD {
		goto M
	}
	goto N
c9:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto du
	}
	oz = m.G17
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, g1, oA)
	a = m.M
	if oB == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	dG = Fn5081(m, dF)
	a = m.M
	if dG == 0 {
		goto a1
	}
	oC = *(*int32)(unsafe.Add(a, uint32(dG)))
	bD = dG
	dH = oC
	goto bd
da:
	g0 = gZ + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g0
	bD = bC
	dH = g0
	goto bd
be:
	if l6 != bD {
		goto M
	}
	goto N
c5:
	oO = m.Env.PyObject_SetAttr(m, l0, g7, j)
	a = m.M
	g9 = oO
	goto c6
c7:
	ha = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[661])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[662])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, oP, dJ, oQ)
	a = m.M
	if bE == 0 {
		goto dv
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if hb < 1073741824 {
		goto dw
	}
	if l7 != bE {
		goto L
	}
bf:
	oV = m.G5
	hf = *(*int32)(unsafe.Add(a, uint32(oV)))
	if 1073741823 < hf {
		goto dx
	}
	oW = m.G5
	*(*int32)(unsafe.Add(a, uint32(oW))) = hf + 1
dx:
	hg = *(*int32)(unsafe.Add(a, uint32(l7)))
	oX = m.G5
	if 1073741823 < hg {
		i = oX
		goto j
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hh
	oY = m.G5
	if hh != 0 {
		i = oY
		goto j
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
	oZ = m.G5
	i = oZ
	goto j
bg:
	if 1073741823 < dL {
		goto bh
	}
	he = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = he
	if he != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	if l7 != bF {
		goto L
	}
	goto bf
dv:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto dy
	}
	oR = m.G17
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_GivenExceptionMatches(m, hd, oS)
	a = m.M
	if oT == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	dK = Fn5081(m, dJ)
	a = m.M
	if dK == 0 {
		goto a0
	}
	oU = *(*int32)(unsafe.Add(a, uint32(dK)))
	bF = dK
	dL = oU
	goto bg
dw:
	hc = hb + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hc
	bF = bE
	dL = hc
	goto bg
bh:
	if l7 != bF {
		goto L
	}
	goto bf
c1:
	o6 = m.Env.PyObject_SetAttr(m, l0, hj, i)
	a = m.M
	hl = o6
	goto c2
c3:
	o7 = m.G5
	if h == o7 {
		goto dz
	}
	hm = m.G12
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741824 <= hn {
		ae = hm
		goto f
	}
	hw = hn
	goto aZ
dz:
	o8 = m.G5
	if j == o8 {
		goto dA
	}
	ho = m.G12
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	if hp < 1073741824 {
		hw = hp
		goto aZ
	}
	ae = ho
	goto f
dA:
	o9 = m.G5
	pa = m.G12
	pb = m.G11
	if i == o9 {
		goto dB
	}
	bG = pa
dC:
	hq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hq {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = hq + 1
	pc = m.G5
	pd = m.G12
	pe = m.G11
	if i == pc {
		hr = pe
		goto bi
	}
	ae = pd
	goto f
bi:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		hv = hs
		goto dE
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	hv = hu
dE:
	af = hv
	k = hr
	goto i
dD:
	pf = m.G5
	if i != pf {
		ae = bG
		goto f
	}
	hr = bG
	goto bi
dB:
	bG = pb
	goto dC
cW:
	hy = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= hy {
		hz = hy
		goto cX
	}
	cf = 319
	cg = 0
	ch = ae
	goto e
cY:
	dN = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dN
	if dN != 0 {
		goto dF
	}
	cf = 319
	cg = dM
	ch = ae
	goto e
cZ:
	*(*int32)(unsafe.Add(a, uint32(g))) = hA + 1
	af = g
	k = ae
	goto i
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	af = dN
	k = ae
	goto i
cS:
	pn = m.Env.PyObject_SetAttr(m, l0, hB, af)
	a = m.M
	hD = pn
	goto cT
cU:
	hF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bj:
	hH = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[661])))
	dO = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[662])))
	pp = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, po, dO, pp)
	a = m.M
	if bH == 0 {
		goto dG
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if hI < 1073741824 {
		goto dH
	}
	if l8 == bH {
		goto S
	}
bk:
	hP = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[673])))
	pB = m.Env.PyDict_SetItem(m, b, pA, l8)
	a = m.M
	if pB < hP {
		goto dI
	}
	l = l8
T:
	pC = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[673])))
	pD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(pD)+76))
	if hR == 0 {
		goto dJ
	}
	pE = m.T0[hR].(func(*base.Module, int32, int32, int32) int32)(m, l0, hQ, l)
	a = m.M
	hS = pE
dK:
	dR = 0
	if dR <= hS {
		goto dL
	}
	fd = 325
	fe = dR
	goto u
bl:
	q7 = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[674])))
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(q8)+76))
	if iU == 0 {
		goto dM
	}
	q9 = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, l0, iT, V)
	a = m.M
	iV = q9
dN:
	dX = 0
	if dX <= iV {
		goto dO
	}
	al = V
	am = 368
	an = dX
	goto d
dP:
	e3 = 360
	e4 = iI
	goto z
dQ:
	e5 = 354
	e6 = iz
	goto y
dR:
	e7 = 348
	e8 = iq
	goto x
dS:
	e9 = 342
	fa = ih
	goto w
dT:
	fb = 336
	fc = h7
	goto v
dU:
	fd = 330
	fe = hY
	goto u
dI:
	cf = 324
	cg = hP
	ch = k
	goto e
bm:
	cf = 321
	cg = 0
	ch = k
	goto e
S:
	pu = m.G5
	hM = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < hM {
		goto dV
	}
	pv = m.G5
	*(*int32)(unsafe.Add(a, uint32(pv))) = hM + 1
dV:
	hN = *(*int32)(unsafe.Add(a, uint32(l8)))
	pw = m.G5
	if 1073741823 < hN {
		l = pw
		goto T
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = hO
	px = m.G5
	if hO != 0 {
		l = px
		goto T
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
	py = m.G5
	l = py
	goto T
bn:
	if 1073741823 < dQ {
		goto bo
	}
	hL = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hL
	if hL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	if l8 != bI {
		goto bk
	}
	goto S
dG:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto dW
	}
	pq = m.G17
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, hK, pr)
	a = m.M
	if ps == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	dP = Fn5081(m, dO)
	a = m.M
	if dP == 0 {
		goto bm
	}
	pt = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = pt
	bI = dP
	goto bn
dH:
	hJ = hI + 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hJ
	dQ = hJ
	bI = bH
	goto bn
bo:
	if l8 != bI {
		goto bk
	}
	goto S
dJ:
	pF = m.Env.PyObject_SetAttr(m, l0, hQ, l)
	a = m.M
	hS = pF
	goto dK
dL:
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[662])))
	bJ = Fn5052(m, pH)
	a = m.M
	if bJ == 0 {
		fd = 327
		fe = dR
		goto u
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hT {
		goto bp
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hU
	if hU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bp:
	if l9 != bJ {
		goto dX
	}
	pI = m.G5
	hV = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < hV {
		goto dY
	}
	pJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(pJ))) = hV + 1
dY:
	hW = *(*int32)(unsafe.Add(a, uint32(l9)))
	pK = m.G5
	if 1073741823 < hW {
		o = pK
		goto U
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = hX
	pL = m.G5
	if hX != 0 {
		o = pL
		goto U
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
	pM = m.G5
	o = pM
U:
	pQ = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[675])))
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(pR)+76))
	if h0 == 0 {
		goto dZ
	}
	pS = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, l0, hZ, o)
	a = m.M
	h1 = pS
d0:
	dS = 0
	if dS <= h1 {
		goto d1
	}
	fb = 331
	fc = dS
	goto v
dX:
	hY = 0
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[675])))
	pP = m.Env.PyDict_SetItem(m, b, pO, l9)
	a = m.M
	if pP < hY {
		goto dU
	}
	o = l9
	goto U
dZ:
	pT = m.Env.PyObject_SetAttr(m, l0, hZ, o)
	a = m.M
	h1 = pT
	goto d0
d1:
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[662])))
	bK = Fn5052(m, pV)
	a = m.M
	if bK == 0 {
		fb = 333
		fc = dS
		goto v
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h2 {
		goto bq
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h3
	if h3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bq:
	if l10 != bK {
		goto d2
	}
	pW = m.G5
	h4 = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < h4 {
		goto d3
	}
	pX = m.G5
	*(*int32)(unsafe.Add(a, uint32(pX))) = h4 + 1
d3:
	h5 = *(*int32)(unsafe.Add(a, uint32(l10)))
	pY = m.G5
	if 1073741823 < h5 {
		p = pY
		goto V
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(l10))) = h6
	pZ = m.G5
	if h6 != 0 {
		p = pZ
		goto V
	}
	m.Env.X_Py_Dealloc(m, l10)
	a = m.M
	p0 = m.G5
	p = p0
V:
	p4 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[676])))
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(p5)+76))
	if h9 == 0 {
		goto d4
	}
	p6 = m.T0[h9].(func(*base.Module, int32, int32, int32) int32)(m, l0, h8, p)
	a = m.M
	ia = p6
d5:
	dT = 0
	if dT <= ia {
		goto d6
	}
	e9 = 337
	fa = dT
	goto w
d2:
	h7 = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[676])))
	p3 = m.Env.PyDict_SetItem(m, b, p2, l10)
	a = m.M
	if p3 < h7 {
		goto dT
	}
	p = l10
	goto V
d4:
	p7 = m.Env.PyObject_SetAttr(m, l0, h8, p)
	a = m.M
	ia = p7
	goto d5
d6:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[662])))
	bL = Fn5052(m, p9)
	a = m.M
	if bL == 0 {
		e9 = 339
		fa = dT
		goto w
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ib {
		goto br
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ic
	if ic != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
br:
	if l11 != bL {
		goto d7
	}
	qa = m.G5
	id = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < id {
		goto d8
	}
	qb = m.G5
	*(*int32)(unsafe.Add(a, uint32(qb))) = id + 1
d8:
	ie = *(*int32)(unsafe.Add(a, uint32(l11)))
	qc = m.G5
	if 1073741823 < ie {
		R = qc
		goto W
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(l11))) = ig
	qd = m.G5
	if ig != 0 {
		R = qd
		goto W
	}
	m.Env.X_Py_Dealloc(m, l11)
	a = m.M
	qe = m.G5
	R = qe
W:
	qi = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[677])))
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(qj)+76))
	if ij == 0 {
		goto d9
	}
	qk = m.T0[ij].(func(*base.Module, int32, int32, int32) int32)(m, l0, ii, R)
	a = m.M
	ik = qk
ea:
	dU = 0
	if dU <= ik {
		goto eb
	}
	e7 = 343
	e8 = dU
	goto x
d7:
	ih = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[677])))
	qh = m.Env.PyDict_SetItem(m, b, qg, l11)
	a = m.M
	if qh < ih {
		goto dS
	}
	R = l11
	goto W
d9:
	ql = m.Env.PyObject_SetAttr(m, l0, ii, R)
	a = m.M
	ik = ql
	goto ea
eb:
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[662])))
	bM = Fn5052(m, qn)
	a = m.M
	if bM == 0 {
		e7 = 345
		e8 = dU
		goto x
	}
	il = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < il {
		goto bs
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = im
	if im != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bs:
	if l12 != bM {
		goto ec
	}
	qo = m.G5
	in = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < in {
		goto ed
	}
	qp = m.G5
	*(*int32)(unsafe.Add(a, uint32(qp))) = in + 1
ed:
	io = *(*int32)(unsafe.Add(a, uint32(l12)))
	qq = m.G5
	if 1073741823 < io {
		T = qq
		goto X
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l12))) = ip
	qr = m.G5
	if ip != 0 {
		T = qr
		goto X
	}
	m.Env.X_Py_Dealloc(m, l12)
	a = m.M
	qs = m.G5
	T = qs
X:
	qw = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[678])))
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	is = *(*int32)(unsafe.Add(a, uint32(qx)+76))
	if is == 0 {
		goto ee
	}
	qy = m.T0[is].(func(*base.Module, int32, int32, int32) int32)(m, l0, ir, T)
	a = m.M
	it = qy
ef:
	dV = 0
	if dV <= it {
		goto eg
	}
	e5 = 349
	e6 = dV
	goto y
ec:
	iq = 0
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[678])))
	qv = m.Env.PyDict_SetItem(m, b, qu, l12)
	a = m.M
	if qv < iq {
		goto dR
	}
	T = l12
	goto X
ee:
	qz = m.Env.PyObject_SetAttr(m, l0, ir, T)
	a = m.M
	it = qz
	goto ef
eg:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[662])))
	bN = Fn5052(m, qB)
	a = m.M
	if bN == 0 {
		e5 = 351
		e6 = dV
		goto y
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iu {
		goto bt
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iv
	if iv != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bt:
	if l13 != bN {
		goto eh
	}
	qC = m.G5
	iw = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < iw {
		goto ei
	}
	qD = m.G5
	*(*int32)(unsafe.Add(a, uint32(qD))) = iw + 1
ei:
	ix = *(*int32)(unsafe.Add(a, uint32(l13)))
	qE = m.G5
	if 1073741823 < ix {
		U = qE
		goto Y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(l13))) = iy
	qF = m.G5
	if iy != 0 {
		U = qF
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l13)
	a = m.M
	qG = m.G5
	U = qG
Y:
	qK = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[679])))
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(qL)+76))
	if iB == 0 {
		goto ej
	}
	qM = m.T0[iB].(func(*base.Module, int32, int32, int32) int32)(m, l0, iA, U)
	a = m.M
	iC = qM
ek:
	dW = 0
	if dW <= iC {
		goto el
	}
	e3 = 355
	e4 = dW
	goto z
eh:
	iz = 0
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[679])))
	qJ = m.Env.PyDict_SetItem(m, b, qI, l13)
	a = m.M
	if qJ < iz {
		goto dQ
	}
	U = l13
	goto Y
ej:
	qN = m.Env.PyObject_SetAttr(m, l0, iA, U)
	a = m.M
	iC = qN
	goto ek
el:
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[662])))
	bO = Fn5052(m, qP)
	a = m.M
	if bO == 0 {
		e3 = 357
		e4 = dW
		goto z
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iD {
		goto bu
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iE
	if iE != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bu:
	if l14 != bO {
		goto em
	}
	qQ = m.G5
	iF = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < iF {
		goto en
	}
	qR = m.G5
	*(*int32)(unsafe.Add(a, uint32(qR))) = iF + 1
en:
	iG = *(*int32)(unsafe.Add(a, uint32(l14)))
	qS = m.G5
	if 1073741823 < iG {
		W = qS
		goto Z
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(l14))) = iH
	qT = m.G5
	if iH != 0 {
		W = qT
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l14)
	a = m.M
	qU = m.G5
	W = qU
Z:
	qY = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[680])))
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(qZ)+76))
	if iK == 0 {
		goto eo
	}
	q0 = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, l0, iJ, W)
	a = m.M
	iL = q0
ep:
	cJ = 0
	if cJ <= iL {
		goto eq
	}
	al = l15
	am = 361
	an = cJ
	goto d
em:
	iI = 0
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[680])))
	qX = m.Env.PyDict_SetItem(m, b, qW, l14)
	a = m.M
	if qX < iI {
		goto dP
	}
	W = l14
	goto Z
eo:
	q1 = m.Env.PyObject_SetAttr(m, l0, iJ, W)
	a = m.M
	iL = q1
	goto ep
eq:
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[662])))
	bP = Fn5052(m, q3)
	a = m.M
	if bP == 0 {
		al = l15
		am = 363
		an = cJ
		goto d
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iM {
		goto bv
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iN
	if iN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bv:
	q4 = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[674])))
	if l15 != bP {
		goto er
	}
	q5 = m.G5
	iP = Fn5208(m, l0, iO, q5)
	a = m.M
	if iP != 0 {
		goto es
	}
	al = l15
	am = 365
	an = cJ
	goto d
er:
	iS = 0
	q6 = m.Env.PyDict_SetItem(m, b, iO, l15)
	a = m.M
	if iS <= q6 {
		V = l15
		goto bl
	}
	al = l15
	am = 367
	an = iS
	goto d
es:
	iQ = *(*int32)(unsafe.Add(a, uint32(l15)))
	if 1073741823 < iQ {
		goto bw
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(l15))) = iR
	if iR != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, l15)
	a = m.M
bw:
	V = iP
	goto bl
dM:
	ra = m.Env.PyObject_SetAttr(m, l0, iT, V)
	a = m.M
	iV = ra
	goto dN
dO:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[662])))
	bQ = Fn5052(m, rc)
	a = m.M
	if bQ == 0 {
		al = V
		am = 370
		an = dX
		goto d
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iW {
		goto bx
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iX
	if iX != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bx:
	if l19 != bQ {
		goto et
	}
	rd = m.G12
	iY = *(*int32)(unsafe.Add(a, uint32(rd)))
	if 1073741823 < iY {
		goto eu
	}
	re = m.G12
	*(*int32)(unsafe.Add(a, uint32(re))) = iY + 1
eu:
	iZ = *(*int32)(unsafe.Add(a, uint32(l19)))
	rf = m.G12
	if 1073741823 < iZ {
		X = rf
		goto aa
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(l19))) = i0
	rg = m.G12
	if i0 != 0 {
		X = rg
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l19)
	a = m.M
	rh = m.G12
	X = rh
aa:
	rl = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[681])))
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(rm)+76))
	if i3 == 0 {
		goto ev
	}
	rn = m.T0[i3].(func(*base.Module, int32, int32, int32) int32)(m, l0, i2, X)
	a = m.M
	i4 = rn
ew:
	dY = 0
	if dY <= i4 {
		goto ex
	}
	e1 = 374
	e2 = dY
	goto A
ab:
	Fn5034(m, d7)
	a = m.M
	Fn5034(m, d6)
	a = m.M
	d9 = ag
	ea = V
	eb = 449
	ec = d8
	ed = S
	ee = l
	ef = o
	eg = p
	eh = R
	ei = T
	ej = U
	ek = W
	el = Y
	em = aa
	en = Z
	eo = X
	ep = ab
	eq = ac
	er = ad
	goto cV
by:
	d6 = ce
	d7 = cK
	d8 = l38
	goto ab
ey:
	q = d
	r = V
	s = 410
	n = c
	t = b
	u = jT
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = l22
	goto a
ez:
	eT = 404
	eU = jK
	goto E
eA:
	eV = 398
	eW = jB
	goto D
eB:
	eX = 391
	eY = js
	goto C
eC:
	eZ = 385
	e0 = jj
	goto B
eD:
	e1 = 379
	e2 = ja
	goto A
eE:
	al = V
	am = 373
	an = i1
	goto d
et:
	i1 = 0
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[681])))
	rk = m.Env.PyDict_SetItem(m, b, rj, l19)
	a = m.M
	if rk < i1 {
		goto eE
	}
	X = l19
	goto aa
ev:
	ro = m.Env.PyObject_SetAttr(m, l0, i2, X)
	a = m.M
	i4 = ro
	goto ew
ex:
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[662])))
	bR = Fn5052(m, rq)
	a = m.M
	if bR == 0 {
		e1 = 376
		e2 = dY
		goto A
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < i5 {
		goto bz
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = i6
	if i6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bz:
	if l16 != bR {
		goto eF
	}
	rr = m.G5
	i7 = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < i7 {
		goto eG
	}
	rs = m.G5
	*(*int32)(unsafe.Add(a, uint32(rs))) = i7 + 1
eG:
	i8 = *(*int32)(unsafe.Add(a, uint32(l16)))
	rt = m.G5
	if 1073741823 < i8 {
		Y = rt
		goto ac
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(l16))) = i9
	ru = m.G5
	if i9 != 0 {
		Y = ru
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l16)
	a = m.M
	rv = m.G5
	Y = rv
ac:
	rz = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[682])))
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(rA)+76))
	if jc == 0 {
		goto eH
	}
	rB = m.T0[jc].(func(*base.Module, int32, int32, int32) int32)(m, l0, jb, Y)
	a = m.M
	jd = rB
eI:
	dZ = 0
	if dZ <= jd {
		goto eJ
	}
	eZ = 380
	e0 = dZ
	goto B
eF:
	ja = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[682])))
	ry = m.Env.PyDict_SetItem(m, b, rx, l16)
	a = m.M
	if ry < ja {
		goto eD
	}
	Y = l16
	goto ac
eH:
	rC = m.Env.PyObject_SetAttr(m, l0, jb, Y)
	a = m.M
	jd = rC
	goto eI
eJ:
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[662])))
	bS = Fn5052(m, rE)
	a = m.M
	if bS == 0 {
		eZ = 382
		e0 = dZ
		goto B
	}
	je = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < je {
		goto bA
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jf
	if jf != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bA:
	if l18 != bS {
		goto eK
	}
	rF = m.G5
	jg = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < jg {
		goto eL
	}
	rG = m.G5
	*(*int32)(unsafe.Add(a, uint32(rG))) = jg + 1
eL:
	jh = *(*int32)(unsafe.Add(a, uint32(l18)))
	rH = m.G5
	if 1073741823 < jh {
		Z = rH
		goto ad
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(l18))) = ji
	rI = m.G5
	if ji != 0 {
		Z = rI
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l18)
	a = m.M
	rJ = m.G5
	Z = rJ
ad:
	rN = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[683])))
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(rO)+76))
	if jl == 0 {
		goto eM
	}
	rP = m.T0[jl].(func(*base.Module, int32, int32, int32) int32)(m, l0, jk, Z)
	a = m.M
	jm = rP
eN:
	d0 = 0
	if d0 <= jm {
		goto eO
	}
	eX = 386
	eY = d0
	goto C
eK:
	jj = 0
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[683])))
	rM = m.Env.PyDict_SetItem(m, b, rL, l18)
	a = m.M
	if rM < jj {
		goto eC
	}
	Z = l18
	goto ad
eM:
	rQ = m.Env.PyObject_SetAttr(m, l0, jk, Z)
	a = m.M
	jm = rQ
	goto eN
eO:
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[662])))
	bT = Fn5052(m, rS)
	a = m.M
	if bT == 0 {
		eX = 388
		eY = d0
		goto C
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jn {
		goto bB
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jo
	if jo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bB:
	if l17 != bT {
		goto eP
	}
	rT = m.G5
	jp = *(*int32)(unsafe.Add(a, uint32(rT)))
	if 1073741823 < jp {
		goto eQ
	}
	rU = m.G5
	*(*int32)(unsafe.Add(a, uint32(rU))) = jp + 1
eQ:
	jq = *(*int32)(unsafe.Add(a, uint32(l17)))
	rV = m.G5
	if 1073741823 < jq {
		aa = rV
		goto ae
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(l17))) = jr
	rW = m.G5
	if jr != 0 {
		aa = rW
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l17)
	a = m.M
	rX = m.G5
	aa = rX
ae:
	r1 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[684])))
	r2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(r2)+76))
	if ju == 0 {
		goto eR
	}
	r3 = m.T0[ju].(func(*base.Module, int32, int32, int32) int32)(m, l0, jt, aa)
	a = m.M
	jv = r3
eS:
	d1 = 0
	if d1 <= jv {
		goto eT
	}
	eV = 392
	eW = d1
	goto D
eP:
	js = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[684])))
	r0 = m.Env.PyDict_SetItem(m, b, rZ, l17)
	a = m.M
	if r0 < js {
		goto eB
	}
	aa = l17
	goto ae
eR:
	r4 = m.Env.PyObject_SetAttr(m, l0, jt, aa)
	a = m.M
	jv = r4
	goto eS
eT:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[662])))
	bU = Fn5052(m, r6)
	a = m.M
	if bU == 0 {
		eV = 395
		eW = d1
		goto D
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jw {
		goto bC
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jx
	if jx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bC:
	if l20 != bU {
		goto eU
	}
	r7 = m.G5
	jy = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < jy {
		goto eV
	}
	r8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(r8))) = jy + 1
eV:
	jz = *(*int32)(unsafe.Add(a, uint32(l20)))
	r9 = m.G5
	if 1073741823 < jz {
		ab = r9
		goto af
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(l20))) = jA
	sa = m.G5
	if jA != 0 {
		ab = sa
		goto af
	}
	m.Env.X_Py_Dealloc(m, l20)
	a = m.M
	sb = m.G5
	ab = sb
af:
	sf = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[685])))
	sg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(sg)+76))
	if jD == 0 {
		goto eW
	}
	sh = m.T0[jD].(func(*base.Module, int32, int32, int32) int32)(m, l0, jC, ab)
	a = m.M
	jE = sh
eX:
	d2 = 0
	if d2 <= jE {
		goto eY
	}
	eT = 399
	eU = d2
	goto E
eU:
	jB = 0
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[685])))
	se = m.Env.PyDict_SetItem(m, b, sd, l20)
	a = m.M
	if se < jB {
		goto eA
	}
	ab = l20
	goto af
eW:
	si = m.Env.PyObject_SetAttr(m, l0, jC, ab)
	a = m.M
	jE = si
	goto eX
eY:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[662])))
	bV = Fn5052(m, sk)
	a = m.M
	if bV == 0 {
		eT = 401
		eU = d2
		goto E
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jF {
		goto bD
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jG
	if jG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bD:
	if l21 != bV {
		goto eZ
	}
	sl = m.G5
	jH = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < jH {
		goto e0
	}
	sm = m.G5
	*(*int32)(unsafe.Add(a, uint32(sm))) = jH + 1
e0:
	jI = *(*int32)(unsafe.Add(a, uint32(l21)))
	sn = m.G5
	if 1073741823 < jI {
		ac = sn
		goto ag
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(l21))) = jJ
	so = m.G5
	if jJ != 0 {
		ac = so
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l21)
	a = m.M
	sp = m.G5
	ac = sp
ag:
	st = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[686])))
	su = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(su)+76))
	if jM == 0 {
		goto e1
	}
	sv = m.T0[jM].(func(*base.Module, int32, int32, int32) int32)(m, l0, jL, ac)
	a = m.M
	jN = sv
e2:
	d3 = 0
	if d3 <= jN {
		goto e3
	}
	q = d
	r = V
	s = 405
	n = c
	t = b
	u = d3
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = l22
	goto a
eZ:
	jK = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[686])))
	ss = m.Env.PyDict_SetItem(m, b, sr, l21)
	a = m.M
	if ss < jK {
		goto ez
	}
	ac = l21
	goto ag
e1:
	sw = m.Env.PyObject_SetAttr(m, l0, jL, ac)
	a = m.M
	jN = sw
	goto e2
e3:
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[662])))
	bW = Fn5052(m, sy)
	a = m.M
	if bW == 0 {
		q = d
		r = V
		s = 407
		n = c
		t = b
		u = d3
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = l22
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jO {
		goto bE
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jP
	if jP != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bE:
	if l22 != bW {
		goto e4
	}
	sz = m.G5
	jQ = *(*int32)(unsafe.Add(a, uint32(sz)))
	if 1073741823 < jQ {
		goto e5
	}
	sA = m.G5
	*(*int32)(unsafe.Add(a, uint32(sA))) = jQ + 1
e5:
	jR = *(*int32)(unsafe.Add(a, uint32(l22)))
	sB = m.G5
	if 1073741823 < jR {
		ad = sB
		goto ah
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(l22))) = jS
	sC = m.G5
	if jS != 0 {
		ad = sC
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l22)
	a = m.M
	sD = m.G5
	ad = sD
ah:
	sH = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[687])))
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(sI)+76))
	if jV == 0 {
		goto e6
	}
	sJ = m.T0[jV].(func(*base.Module, int32, int32, int32) int32)(m, l0, jU, ad)
	a = m.M
	jW = sJ
e7:
	if 0 <= jW {
		goto e8
	}
	q = d
	r = V
	s = 411
	n = c
	t = b
	u = 0
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
e4:
	jT = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[687])))
	sG = m.Env.PyDict_SetItem(m, b, sF, l22)
	a = m.M
	if sG < jT {
		goto ey
	}
	ad = l22
	goto ah
e6:
	sK = m.Env.PyObject_SetAttr(m, l0, jU, ad)
	a = m.M
	jW = sK
	goto e7
e8:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		q = d
		r = V
		s = 414
		n = c
		t = b
		u = 0
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[662])))
	bX = Fn5052(m, sM)
	a = m.M
	if bX == 0 {
		q = d
		r = V
		s = 415
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jX {
		goto bF
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jY
	if jY != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bF:
	if l23 == bX {
		goto e9
	}
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[688])))
	sP = m.Env.PyDict_SetItem(m, S, sO, l23)
	a = m.M
	if !(0 <= sP) {
		q = d
		r = V
		s = 416
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
e9:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[662])))
	bY = Fn5052(m, sR)
	a = m.M
	if bY == 0 {
		q = d
		r = V
		s = 417
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jZ {
		goto bG
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = j0
	if j0 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bG:
	if l24 == bY {
		goto fa
	}
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[689])))
	sU = m.Env.PyDict_SetItem(m, S, sT, l24)
	a = m.M
	if !(0 <= sU) {
		q = d
		r = V
		s = 418
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fa:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[662])))
	bZ = Fn5052(m, sW)
	a = m.M
	if bZ == 0 {
		q = d
		r = V
		s = 419
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j1 {
		goto bH
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j2
	if j2 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bH:
	if l25 == bZ {
		goto fb
	}
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[690])))
	sZ = m.Env.PyDict_SetItem(m, S, sY, l25)
	a = m.M
	if !(0 <= sZ) {
		q = d
		r = V
		s = 420
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fb:
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[662])))
	b0 = Fn5052(m, s1)
	a = m.M
	if b0 == 0 {
		q = d
		r = V
		s = 421
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < j3 {
		goto bI
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = j4
	if j4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bI:
	if l26 == b0 {
		goto fc
	}
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[691])))
	s4 = m.Env.PyDict_SetItem(m, S, s3, l26)
	a = m.M
	if !(0 <= s4) {
		q = d
		r = V
		s = 422
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fc:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[662])))
	b1 = Fn5052(m, s6)
	a = m.M
	if b1 == 0 {
		q = d
		r = V
		s = 423
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j5 {
		goto bJ
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = j6
	if j6 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bJ:
	if l27 == b1 {
		goto fd
	}
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[692])))
	s9 = m.Env.PyDict_SetItem(m, S, s8, l27)
	a = m.M
	if !(0 <= s9) {
		q = d
		r = V
		s = 424
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fd:
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[662])))
	b2 = Fn5052(m, tb)
	a = m.M
	if b2 == 0 {
		q = d
		r = V
		s = 425
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < j7 {
		goto bK
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = j8
	if j8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bK:
	if l28 == b2 {
		goto fe
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[693])))
	te = m.Env.PyDict_SetItem(m, S, td, l28)
	a = m.M
	if !(0 <= te) {
		q = d
		r = V
		s = 426
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fe:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[662])))
	b3 = Fn5052(m, tg)
	a = m.M
	if b3 == 0 {
		q = d
		r = V
		s = 427
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < j9 {
		goto bL
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ka
	if ka != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bL:
	if l29 == b3 {
		goto ff
	}
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[694])))
	tj = m.Env.PyDict_SetItem(m, S, ti, l29)
	a = m.M
	if !(0 <= tj) {
		q = d
		r = V
		s = 428
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
ff:
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[662])))
	b4 = Fn5052(m, tl)
	a = m.M
	if b4 == 0 {
		q = d
		r = V
		s = 429
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kb {
		goto bM
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = kc
	if kc != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bM:
	if l30 == b4 {
		goto fg
	}
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[695])))
	to = m.Env.PyDict_SetItem(m, S, tn, l30)
	a = m.M
	if !(0 <= to) {
		q = d
		r = V
		s = 430
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fg:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[662])))
	b5 = Fn5052(m, tq)
	a = m.M
	if b5 == 0 {
		q = d
		r = V
		s = 431
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kd {
		goto bN
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ke
	if ke != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bN:
	if l31 == b5 {
		goto fh
	}
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[696])))
	tt = m.Env.PyDict_SetItem(m, S, ts, l31)
	a = m.M
	if !(0 <= tt) {
		q = d
		r = V
		s = 432
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fh:
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[662])))
	b6 = Fn5052(m, tv)
	a = m.M
	if b6 == 0 {
		q = d
		r = V
		s = 433
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kf {
		goto bO
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kg
	if kg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bO:
	if l32 == b6 {
		goto fi
	}
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[697])))
	ty = m.Env.PyDict_SetItem(m, S, tx, l32)
	a = m.M
	if !(0 <= ty) {
		q = d
		r = V
		s = 434
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fi:
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[662])))
	b7 = Fn5052(m, tA)
	a = m.M
	if b7 == 0 {
		q = d
		r = V
		s = 435
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kh {
		goto bP
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ki
	if ki != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bP:
	if l33 == b7 {
		goto fj
	}
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[698])))
	tD = m.Env.PyDict_SetItem(m, S, tC, l33)
	a = m.M
	if !(0 <= tD) {
		q = d
		r = V
		s = 436
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fj:
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[662])))
	b8 = Fn5052(m, tF)
	a = m.M
	if b8 == 0 {
		q = d
		r = V
		s = 437
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kj {
		goto bQ
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kk
	if kk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bQ:
	if l34 == b8 {
		goto fk
	}
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[699])))
	tI = m.Env.PyDict_SetItem(m, S, tH, l34)
	a = m.M
	if !(0 <= tI) {
		q = d
		r = V
		s = 438
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fk:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[662])))
	b9 = Fn5052(m, tK)
	a = m.M
	if b9 == 0 {
		q = d
		r = V
		s = 439
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kl {
		goto bR
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = km
	if km != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bR:
	if l35 == b9 {
		goto fl
	}
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[700])))
	tN = m.Env.PyDict_SetItem(m, S, tM, l35)
	a = m.M
	if !(0 <= tN) {
		q = d
		r = V
		s = 440
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fl:
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[662])))
	ca = Fn5052(m, tP)
	a = m.M
	if ca == 0 {
		q = d
		r = V
		s = 441
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kn {
		goto bS
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ko
	if ko != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bS:
	if l36 == ca {
		goto fm
	}
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[701])))
	tS = m.Env.PyDict_SetItem(m, S, tR, l36)
	a = m.M
	if !(0 <= tS) {
		q = d
		r = V
		s = 442
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fm:
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[662])))
	cb = Fn5052(m, tU)
	a = m.M
	if cb == 0 {
		q = d
		r = V
		s = 443
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kp {
		goto bT
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kq
	if kq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bT:
	if l37 == cb {
		goto fn
	}
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[702])))
	tX = m.Env.PyDict_SetItem(m, S, tW, l37)
	a = m.M
	if !(0 <= tX) {
		q = d
		r = V
		s = 444
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fn:
	tY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if tY == 0 {
		goto fo
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kr {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kr + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[703])))
	ks = 0
	kt = m.Env.PyObject_VectorcallMethod(m, t0, c, int32(-2147483646), ks)
	a = m.M
	Fn5034(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ks
	if kt != 0 {
		ah = kt
		goto bU
	}
	q = d
	r = V
	s = 445
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
bU:
	t1 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[704])))
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(t2)+76))
	if kw == 0 {
		goto fq
	}
	t3 = m.T0[kw].(func(*base.Module, int32, int32, int32) int32)(m, l0, kv, ah)
	a = m.M
	kx = t3
fr:
	if 0 <= kx {
		goto fs
	}
	aU = ah
	cM = d
	cN = V
	cO = 445
	cP = 0
	cQ = S
	cR = k
	cS = e
	cT = b
	cU = f
	cV = h
	cW = g
	cX = j
	cY = i
	cZ = l
	c0 = o
	c1 = p
	c2 = R
	c3 = T
	c4 = U
	c5 = W
	c6 = Y
	c7 = aa
	c8 = Z
	c9 = X
	da = ab
	db = ac
	dc = ad
	goto h
fo:
	ku = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ku != 0 {
		ah = ku
		goto bU
	}
	q = d
	r = V
	s = 445
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
fq:
	t4 = m.Env.PyObject_SetAttr(m, l0, kv, ah)
	a = m.M
	kx = t4
	goto fr
fs:
	ky = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ky {
		goto bV
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kz
	if kz != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bV:
	t5 = *(*int32)(unsafe.Add(a, uint32(l38)+8))
	if t5 == 0 {
		goto n
	}
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag != 0 {
		goto ft
	}
	d4 = 0
	d6 = d4
	d7 = d4
	d8 = d4
	goto ab
n:
	ai = m.Env.PySet_New(m, int32(0))
	a = m.M
	if ai != 0 {
		goto fu
	}
	q = d
	r = V
	s = 452
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
ft:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	t6 = m.Env.PyDict_Size(m, l38)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(l38)))
	if 1073741823 < kA {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(l38))) = kA + 1
fv:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d5
	cc = d5
	cd = d5
bW:
	kB = 1
	t7 = Fn5209(m, l38, t6, c, c+12, c+8, kB)
	a = m.M
	switch t7 + kB {
	case 0:
		d6 = cc
		d7 = cd
		d8 = l38
		goto ab
	case 1:
		goto fw
	default:
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5034(m, cd)
	a = m.M
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kC
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn5034(m, cc)
	a = m.M
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[662])))
	aT = Fn5052(m, t9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	if aT == kC {
		goto by
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kD {
		goto bX
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kE
	if kE != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if ce == aT {
		cc = ce
		cd = cK
		goto bW
	}
	ua = m.Env.PyDict_SetItem(m, ag, cK, ce)
	a = m.M
	if ua == 0 {
		cc = ce
		cd = cK
		goto bW
	}
	goto by
fw:
	kF = *(*int32)(unsafe.Add(a, uint32(l38)))
	if 1073741823 < kF {
		goto bY
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(l38))) = kG
	if kG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, l38)
	a = m.M
bY:
	Fn5034(m, cd)
	a = m.M
	Fn5034(m, cc)
	a = m.M
	cL = Fn5210(m, b, ag)
	a = m.M
	if cL == 0 {
		aU = ag
		cM = d
		cN = V
		cO = 449
		cP = 0
		cQ = S
		cR = k
		cS = e
		cT = b
		cU = f
		cV = h
		cW = g
		cX = j
		cY = i
		cZ = l
		c0 = o
		c1 = p
		c2 = R
		c3 = T
		c4 = U
		c5 = W
		c6 = Y
		c7 = aa
		c8 = Z
		c9 = X
		da = ab
		db = ac
		dc = ad
		goto h
	}
	kH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kH {
		goto bZ
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kI
	if kI != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bZ:
	kJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kJ {
		goto n
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kK
	if kK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	goto n
fu:
	ub = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[705])))
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(uc)+76))
	if kM == 0 {
		goto fx
	}
	ud = m.T0[kM].(func(*base.Module, int32, int32, int32) int32)(m, l0, kL, ai)
	a = m.M
	kN = ud
fy:
	if 0 <= kN {
		goto fz
	}
	aV = d
	aW = V
	aX = 452
	aY = ai
	aZ = b
	a0 = S
	a1 = k
	a2 = e
	a3 = f
	a4 = h
	a5 = g
	a6 = j
	a7 = i
	a8 = l
	a9 = o
	ba = p
	bb = R
	bc = T
	bd = U
	be = W
	bf = Y
	bg = aa
	bh = Z
	bi = X
	bj = ab
	bk = ac
	bl = ad
	goto g
fx:
	ue = m.Env.PyObject_SetAttr(m, l0, kL, ai)
	a = m.M
	kN = ue
	goto fy
fz:
	kO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kO {
		goto b0
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kP
	if kP != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b0:
	uf = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[706])))
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(ug)+76))
	if kR == 0 {
		goto fA
	}
	uh = m.G12
	ui = m.T0[kR].(func(*base.Module, int32, int32, int32) int32)(m, l0, kQ, uh)
	a = m.M
	kS = ui
fB:
	if 0 <= kS {
		goto fC
	}
	q = d
	r = V
	s = 454
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
fA:
	uj = m.G12
	uk = m.Env.PyObject_SetAttr(m, l0, kQ, uj)
	a = m.M
	kS = uk
	goto fB
fC:
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[665])))
	aj = Fn5052(m, um)
	a = m.M
	if aj == 0 {
		q = d
		r = V
		s = 455
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	un = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[707])))
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(uo)+76))
	if kU == 0 {
		goto fD
	}
	up = m.T0[kU].(func(*base.Module, int32, int32, int32) int32)(m, l0, kT, aj)
	a = m.M
	kV = up
fE:
	if 0 <= kV {
		goto fF
	}
	aV = d
	aW = V
	aX = 455
	aY = aj
	aZ = b
	a0 = S
	a1 = k
	a2 = e
	a3 = f
	a4 = h
	a5 = g
	a6 = j
	a7 = i
	a8 = l
	a9 = o
	ba = p
	bb = R
	bc = T
	bd = U
	be = W
	bf = Y
	bg = aa
	bh = Z
	bi = X
	bj = ab
	bk = ac
	bl = ad
	goto g
fD:
	uq = m.Env.PyObject_SetAttr(m, l0, kT, aj)
	a = m.M
	kV = uq
	goto fE
fF:
	kW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kW {
		goto b1
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kX
	if kX != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b1:
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[665])))
	ak = Fn5052(m, us)
	a = m.M
	if ak == 0 {
		q = d
		r = V
		s = 456
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	ut = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[708])))
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(uu)+76))
	if kZ == 0 {
		goto fG
	}
	uv = m.T0[kZ].(func(*base.Module, int32, int32, int32) int32)(m, l0, kY, ak)
	a = m.M
	k0 = uv
fH:
	if 0 <= k0 {
		goto fI
	}
	aV = d
	aW = V
	aX = 456
	aY = ak
	aZ = b
	a0 = S
	a1 = k
	a2 = e
	a3 = f
	a4 = h
	a5 = g
	a6 = j
	a7 = i
	a8 = l
	a9 = o
	ba = p
	bb = R
	bc = T
	bd = U
	be = W
	bf = Y
	bg = aa
	bh = Z
	bi = X
	bj = ab
	bk = ac
	bl = ad
	goto g
fG:
	uw = m.Env.PyObject_SetAttr(m, l0, kY, ak)
	a = m.M
	k0 = uw
	goto fH
fI:
	k1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < k1 {
		goto b2
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = k2
	if k2 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b2:
	ux = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[709])))
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(uy)+76))
	if k4 == 0 {
		goto fJ
	}
	uz = m.G11
	uA = m.T0[k4].(func(*base.Module, int32, int32, int32) int32)(m, l0, k3, uz)
	a = m.M
	k5 = uA
fK:
	if 0 <= k5 {
		goto fL
	}
	q = d
	r = V
	s = 460
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
fJ:
	uB = m.G11
	uC = m.Env.PyObject_SetAttr(m, l0, k3, uB)
	a = m.M
	k5 = uC
	goto fK
fL:
	k6 = m.G5
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < k7 {
		fh = k6
		ci = d
		cj = V
		fi = c
		bm = b
		bn = S
		bo = k
		ck = e
		cl = f
		cm = h
		cn = g
		co = j
		cp = i
		cq = l
		cr = o
		cs = p
		ct = R
		cu = T
		cv = U
		cw = W
		cx = Y
		cy = aa
		cz = Z
		cA = X
		cB = ab
		cC = ac
		cD = ad
		goto ai
	}
	k8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k8))) = k7 + 1
	fh = k8
	ci = d
	cj = V
	fi = c
	bm = b
	bn = S
	bo = k
	ck = e
	cl = f
	cm = h
	cn = g
	co = j
	cp = i
	cq = l
	cr = o
	cs = p
	ct = R
	cu = T
	cv = U
	cw = W
	cx = Y
	cy = aa
	cz = Z
	cA = X
	cB = ab
	cC = ac
	cD = ad
	goto ai
}
