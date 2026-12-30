//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p22"
	"unsafe"
)

func Fn1703(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, qT, b, c, qU, qV, fG, hV, qW, qX, qY, hW, qZ, q0, fH, q1 int32
	var q2, q3, q4, db, hX, hY, hZ, h0, h1, h2, q5, fI, q6, dc, h3, h4 int32
	var q7, q8, q9, h5, Z, h6, ra, fJ, rb, dd, h7, h8, rc, rd, re, h9 int32
	var ai, ia, rf, fK, rg, de, ib, ic, rh, ri, rj, id, aH, ie, ig, ih int32
	var ii, rk, rl, rm, rn, at, d9, ij, ik, il, im, in, io, ip, iq, ro int32
	var rp, rq, rr, aa, ir, is, it, iu, fL, rs, iv, fM, rt, ru, ea, fN int32
	var iw, ix, iy, iz, iA, df, iB, iC, rv, eb, iD, iE, fO, iF, iG, iH int32
	var iI, x, iJ, rw, rx, iK, iL, fP, iM, ry, iN, ec, iO, iP, dg, rz int32
	var rA, rB, rC, fQ, iQ, iR, iS, rD, rE, rF, iT, ed, iU, dh, iV, di int32
	var dj, iW, iX, ab, ee, fR, iY, iZ, fS, rG, fT, cH, fU, i0, i1, i2 int32
	var fV, rH, i3, i4, rI, rJ, rK, i5, rL, rM, i6, i7, ef, eg, eh, fW int32
	var aj, i8, dk, i9, rN, rO, rP, ja, jb, rQ, rR, rS, jc, jd, rT, rU int32
	var rV, fX, je, rW, rX, rY, dl, rZ, r0, r1, r2, ei, dm, ej, r3, r4 int32
	var r5, cI, fY, r6, r7, r8, bt, r9, sa, fZ, f0, jf, jg, jh, ji, dn int32
	var f1, jj, jk, jl, cJ, jm, jn, jo, jp, jq, jr, sb, sc, f2, js, jt int32
	var ju, f3, f4, ek, jv, N, jw, sd, f5, ce, se, jx, f6, jy, f7, jz int32
	var sf, ac, ad, ae, jA, sg, f8, sh, do, jB, jC, si, sj, sk, f9, bu int32
	var sl, sm, cK, dp, jD, jE, ga, gb, jF, jG, bv, cf, el, em, jH, sn int32
	var jI, jJ, jK, jL, jM, dq, so, jN, jO, cg, sp, jP, jQ, jR, bw, sq int32
	var jS, jT, ch, jU, jV, jW, en, sr, ci, jX, ss, eo, gc, jY, jZ, j0 int32
	var j1, dr, cL, j2, j3, j4, cM, j5, j6, j7, j8, j9, ka, kb, kc, st int32
	var su, sv, ep, kd, ke, sw, gd, ge, gf, gg, gh, gi, kf, gj, ds, au int32
	var av, aw, ax, ay, kg, kh, sx, gk, cj, sy, ki, gl, kj, gm, kk, sz int32
	var aI, aJ, aK, kl, sA, km, kn, ko, ck, sB, kp, kq, gn, gp, gq, gr int32
	var kr, gs, gt, gu, gv, gw, sC, ks, kt, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, aL, gG, gH, gI, sD, sE, sF, sG, ku, gJ, gK, gL, kv, gM int32
	var gN, gO, gP, gQ, sH, sI, kw, kx, bx, by, bz, bA, bB, bC, bD, bE int32
	var cl, cm, sJ, ky, gR, sK, kz, sL, sM, az, kA, gS, sN, sO, dt, kB int32
	var kC, kD, kE, kF, cn, sP, sQ, sR, sS, sT, sU, sV, kG, gT, sW, kH int32
	var sX, sY, af, kI, kJ, kK, sZ, s0, du, kL, gU, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, kU, kV, kW, kX, kY, s1, s2, s3, s4, cN, s5, s6, s7 int32
	var s8, gV, s9, gW, gX, kZ, gY, gZ, dv, g0, g1, ta, k0, g2, g3, g4 int32
	var g5, k1, k2, tb, tc, co, cp, cq, cr, cs, k3, k4, td, te, tf, tg int32
	var k5, th, g6, g7, g8, k6, k7, k8, cO, g9, ha, k9, la, lb, ti, tj int32
	var lc, ld, tk, le, lf, lg, ct, lh, li, lj, eq, tl, cu, lk, tm, er int32
	var es, ll, lm, ln, lo, dw, cP, lp, lq, lr, cQ, ls, lt, lu, lv, lw int32
	var lx, ly, lz, hb, tn, et, lA, lB, to, hc, hd, eu, ev, ew, ex, ey int32
	var ez, eA, eB, lC, aM, aN, aO, aP, aQ, aR, aS, aT, lD, tp, he, cv int32
	var tq, lE, hf, lF, hg, lG, tr, lH, ts, hh, lI, tt, tu, lJ, cR, hi int32
	var lK, lL, tv, lM, hj, lN, hk, lO, eC, lP, lQ, O, lR, eD, lS, lT int32
	var lU, tw, tx, cS, hl, lV, lW, lX, ty, tz, tA, tB, tC, tD, tE, tF int32
	var lY, lZ, tG, cw, hm, l3, l4, l5, l6, tH, hn, tI, dx, l7, l8, tJ int32
	var tK, tL, l9, aU, tM, tN, ho, hp, ma, mb, mc, md, me, dy, cT, mf int32
	var tO, aA, mg, mh, mi, mj, dz, tP, tQ, tR, tS, mk, ml, mm, mn, mo int32
	var mp, tT, hq, tU, dA, mq, mr, tV, tW, tX, ms, aV, tY, tZ, hr, hs int32
	var mt, mu, mv, mw, dB, mx, cU, my, t0, mz, mA, mB, mC, mD, mE, mF int32
	var mG, ht, eE, mH, mI, bF, mJ, cV, mK, mL, t1, t2, cW, mM, mN, hu int32
	var t3, t4, t5, t6, t7, cx, mO, t8, t9, aW, mP, mQ, mR, mS, mT, mU int32
	var dC, mV, eF, mW, ua, ub, mX, mY, mZ, eG, uc, ud, hv, hw, m0, hx int32
	var m1, m2, eH, ue, uf, ug, uh, ui, uj, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, hy, m3, m4, dL, dM, dN, cX, cY, hz, eI, m5, m6, m7, eJ, m8 int32
	var m9, na, nb, nc, nd, ne, eK, nf, ng, nh, hA, hB, hC, cZ, c0, uk int32
	var ni, ul, um, un, nj, uo, up, uq, ur, bG, nk, nl, nm, nn, no, np int32
	var nq, us, nr, ns, ut, uu, uv, uw, aB, c1, cy, bH, bI, cz, bJ, bK int32
	var bL, bM, cA, bN, bO, ux, uy, uz, uA, uB, hD, nt, nu, nv, uC, hE int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, nw, eL, uD, eM, eN, nx, ny, nz int32
	var nA, eO, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, eP, uE, nM int32
	var eQ, eR, nN, nO, nP, nQ, nR, nS, ak, a5, a6, a7, a8, a9, ba, bb int32
	var bc, uF, nT, uG, nU, uH, uI, uJ, nV, uK, uL, uM, uN, bP, nW, nX int32
	var nY, nZ, n0, n1, n2, n3, uO, eS, n4, n5, uP, hF, hG, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, n6, dO, dP, dQ, dR, dS, dT, dU, dV, hH, n7 int32
	var uQ, dW, e1, n8, n9, uR, oa, ob, oc, od, uS, uT, oe, of, og, g int32
	var P, h, i, j, k, l, f, n, o, e2, oh, oi, e3, oj, ok, e4 int32
	var ol, om, on, uU, uV, uW, c2, uX, oo, uY, uZ, u0, op, u1, u2, u3 int32
	var u4, hI, oq, or, os, ot, dX, ou, ov, ow, u5, ox, u6, u7, oy, u8 int32
	var u9, bd, aC, bQ, dY, bR, bS, bT, c3, bU, bV, va, vb, vc, vd, ve int32
	var hJ, oz, oA, oB, vf, vg, vh, vi, hK, be, aD, bf, bg, bh, c4, bi int32
	var bj, bk, bl, bm, oC, e5, oD, oE, oF, oG, oH, oI, e6, oJ, oK, oL int32
	var e7, oM, oN, oO, e8, oP, oQ, oR, e9, oS, oT, oU, oV, oW, oX, oY int32
	var oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, Q, aE, y, z, al, am int32
	var an, ao, S, vj, o9, vk, pa, vl, vm, vn, pb, vo, vp, vq, vr, cB int32
	var pc, pd, pe, pf, pg, ph, vs, fa, pi, pj, vt, fb, fc, hL, dZ, fd int32
	var hM, fe, ff, fg, fh, pk, A, B, q, C, D, E, F, G, fi, pl int32
	var pm, ag, ap, d, H, aq, ah, ar, as, pn, fj, po, pp, pq, fk, pr int32
	var ps, pt, pu, vu, vv, vw, c5, vx, pv, vy, vz, vA, pw, vB, vC, vD int32
	var vE, cC, px, py, pz, pA, pB, pC, pD, vF, pE, vG, vH, pF, vI, vJ int32
	var bW, bn, aF, e, c6, d0, c7, bX, bY, vK, vL, vM, vN, vO, hN, pG int32
	var pH, vP, vQ, vR, vS, hO, bo, aG, bp, c8, bq, br, pI, fl, pJ, pK int32
	var pL, pM, d1, fm, pN, pO, pP, fn, pQ, pR, pS, fo, pT, pU, pV, fp int32
	var pW, pX, pY, fq, pZ, p0, p1, p2, p3, p4, p5, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, R int32
	var b7, I, cD, T, vT, qi, vU, qj, vV, vW, vX, qk, vY, vZ, v0, v1 int32
	var cE, ql, qm, hP, qn, qo, qp, qq, qr, qs, v2, fr, qt, qu, v3, fs int32
	var hQ, ft, hR, qv, c9, cF, qw, qx, v4, fu, qy, qz, fv, fw, qA, d2 int32
	var d3, d4, qB, qC, hS, U, V, W, X, Y, qD, r, s, t, p, u int32
	var v, w, fx, qE, qF, b8, b9, ca, bs, cb, cc, cd, fy, qG, qH, qI int32
	var qJ, qK, qL, qM, qN, da, d5, cG, d6, fz, qO, qP, v5, qQ, d7, d8 int32
	var v6, J, K int32
	var hT, fA, fB, fC, fD, fE, hU, fF, v7, v8, qR, qS int64
	var v9 float64
	_, _, _ = rC, rF, rK
	L = 0
	qT = m.G0
	b = qT - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	qU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch qU {
	case 0:
		goto cu
	case 1:
		goto cv
	case 2:
		goto cw
	case 3:
		goto cx
	case 4:
		goto cy
	case 5:
		goto cz
	case 6:
		goto cA
	case 7:
		goto cB
	case 8:
		goto cC
	case 9:
		goto cD
	case 10:
		goto cE
	default:
		J = b
		K = L
	}
a:
	m.G0 = J + 112
	return K
x:
	*(*int32)(unsafe.Add(a, uint32(d7)+56)) = -1
	Fn1644(m, d7)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(d8)+108))
	J = d8
	K = v6
	goto a
l:
	fz = *(*int32)(unsafe.Add(a, uint32(cG)+96))
	if fz == 0 {
		goto C
	}
	qO = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < qO {
		goto C
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = qP
	if qP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
C:
	v5 = *(*int32)(unsafe.Add(a, uint32(d5)+88))
	if v5 == 0 {
		d7 = da
		d8 = cG
		goto x
	}
	Fn1816(m, 1)
	a = m.M
	qQ = m.G1
	Fn1633(m, qQ+88244, d6, qQ+1586)
	a = m.M
	d7 = da
	d8 = cG
	goto x
m:
	fy = *(*int32)(unsafe.Add(a, uint32(bs)+100))
	if fy == 0 {
		goto D
	}
	qG = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < qG {
		goto D
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = qH
	if qH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
D:
	if cd == 0 {
		goto E
	}
	qI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < qI {
		goto E
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = qJ
	if qJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
E:
	if ca == 0 {
		goto F
	}
	qK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qK {
		goto F
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = qL
	if qL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	if cb == 0 {
		da = b8
		d5 = b9
		cG = bs
		d6 = cc
		goto l
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < qM {
		da = b8
		d5 = b9
		cG = bs
		d6 = cc
		goto l
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = qN
	if qN != 0 {
		da = b8
		d5 = b9
		cG = bs
		d6 = cc
		goto l
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	da = b8
	d5 = b9
	cG = bs
	d6 = cc
	goto l
c:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if fx == 0 {
		b8 = r
		b9 = s
		ca = t
		bs = p
		cb = u
		cc = v
		cd = w
		goto m
	}
	qE = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < qE {
		b8 = r
		b9 = s
		ca = t
		bs = p
		cb = u
		cc = v
		cd = w
		goto m
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = qF
	if qF != 0 {
		b8 = r
		b9 = s
		ca = t
		bs = p
		cb = u
		cc = v
		cd = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
	b8 = r
	b9 = s
	ca = t
	bs = p
	cb = u
	cc = v
	cd = w
	goto m
d:
	qD = 0
	r = U
	s = V
	t = qD
	p = W
	u = X
	v = Y
	w = qD
	goto c
G:
	hS = 0
	r = l0
	s = l1
	t = hS
	p = b
	u = hS
	v = 111
	w = hS
	goto c
aP:
	r = l0
	s = l1
	t = 0
	p = b
	u = qB
	v = qC
	w = Z
	goto c
aQ:
	qB = 0
	qC = 111
	goto aP
aR:
	r = l0
	s = l1
	t = ai
	p = b
	u = 0
	v = 111
	w = Z
	goto c
n:
	r = l0
	s = l1
	t = d2
	p = b
	u = d3
	v = d4
	w = 0
	goto c
y:
	qA = 0
	b8 = l0
	b9 = l1
	ca = qA
	bs = b
	cb = qA
	cc = fv
	cd = fw
	goto m
aS:
	qz = 0
	r = l0
	s = l1
	t = qz
	p = b
	u = qy
	v = 128
	w = qz
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = dW
	m.Env.PyObject_GC_Track(m, fu)
	a = m.M
	J = b
	K = fu
	goto a
o:
	qw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF)+108)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741823 < qx {
		d7 = c9
		d8 = cF
		goto x
	}
	v4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(v4))) = qx + 1
	d7 = c9
	d8 = cF
	goto x
aU:
	if 1073741823 < hR {
		c9 = fs
		cF = ft
		goto o
	}
	qv = hR + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = qv
	if qv != 0 {
		c9 = fs
		cF = ft
		goto o
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	c9 = fs
	cF = ft
	goto o
f:
	if T == 0 {
		c9 = R
		cF = I
		goto o
	}
	vT = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[0])))
	vU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(vU)+64))
	if qj != 0 {
		goto cF
	}
	vV = m.Env.PyObject_Call(m, T, qi, int32(0))
	a = m.M
	cE = vV
aV:
	ql = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ql {
		goto aW
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qm
	if qm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	hP = 0
	qn = 128
	if cE == hP {
		U = R
		V = b7
		W = I
		X = hP
		Y = qn
		goto d
	}
	qo = Fn1830(m, R, cE, I+108)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < qp {
		goto aX
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = qq
	if qq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aX:
	if qo == 1 {
		goto cG
	}
	qr = 0
	if qo != 0 {
		r = R
		s = b7
		t = qr
		p = I
		u = hP
		v = qn
		w = qr
		goto c
	}
	qs = *(*int32)(unsafe.Add(a, uint32(I)+108))
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = 0
	v2 = *(*int32)(unsafe.Add(a, uint32(qs)))
	fs = R
	hQ = qs
	ft = I
	hR = v2
	goto aU
aY:
	m.Env.X_Py_Dealloc(m, qh)
	a = m.M
	R = qc
	b7 = qd
	I = qe
	cD = qf
	T = qg
	goto f
p:
	if b5 == 0 {
		goto H
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < p6 {
		goto H
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = p7
	if p7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
H:
	if b3 == 0 {
		goto I
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < p8 {
		goto I
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = p9
	if p9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
I:
	if b6 == 0 {
		R = bZ
		b7 = b0
		I = b1
		cD = b2
		T = b4
		goto f
	}
	qa = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < qa {
		R = bZ
		b7 = b0
		I = b1
		cD = b2
		T = b4
		goto f
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = qb
	if qb != 0 {
		R = bZ
		b7 = b0
		I = b1
		cD = b2
		T = b4
		goto f
	}
	qc = bZ
	qd = b0
	qe = b1
	qf = b2
	qg = b4
	qh = b6
	goto aY
cH:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if fn == 0 {
		goto J
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < pQ {
		goto J
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = pR
	if pR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
J:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = pS
	fo = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if fo == pS {
		goto K
	}
	pT = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < pT {
		goto K
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = pU
	if pU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
K:
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = pV
	fp = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if fp == pV {
		goto L
	}
	pW = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < pW {
		goto L
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = pX
	if pX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
L:
	pY = *(*int32)(unsafe.Add(a, uint32(bn)+92))
	fq = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = d0
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = pZ
	if fq == pZ {
		goto M
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < p0 {
		goto M
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = p1
	if p1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
M:
	if bX == 0 {
		goto N
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < p2 {
		goto N
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = p3
	if p3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
N:
	if bY == 0 {
		R = bW
		b7 = bn
		I = e
		cD = c6
		T = c7
		goto f
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < p4 {
		R = bW
		b7 = bn
		I = e
		cD = c6
		T = c7
		goto f
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = p5
	if p5 != 0 {
		R = bW
		b7 = bn
		I = e
		cD = c6
		T = c7
		goto f
	}
	qc = bW
	qd = bn
	qe = e
	qf = c6
	qg = c7
	qh = bY
	goto aY
i:
	pI = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = c8
	if fl == 0 {
		goto O
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pJ {
		goto O
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pK
	if pK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
O:
	if bq == 0 {
		goto P
	}
	pL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pL {
		goto P
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pM
	if pM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
P:
	d1 = 0
	fm = 128
	if br == d1 {
		U = bo
		V = aG
		W = bp
		X = d1
		Y = fm
		goto d
	}
	pN = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pN {
		U = bo
		V = aG
		W = bp
		X = d1
		Y = fm
		goto d
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = pO
	if pO != 0 {
		U = bo
		V = aG
		W = bp
		X = d1
		Y = fm
		goto d
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	pP = 0
	r = bo
	s = aG
	t = pP
	p = bp
	u = d1
	v = fm
	w = pP
	goto c
Q:
	vK = m.G31
	if aF == vK {
		goto aZ
	}
	vL = m.G30
	if aF == vL {
		goto aZ
	}
	vM = m.G5
	if aF != vM {
		goto cI
	}
aZ:
	vN = m.G31
	hN = base.B2i32(aF == vN)
cJ:
	pG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pG {
		goto a0
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = pH
	if pH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a0:
	if hN < 0 {
		bo = bW
		aG = bn
		bp = e
		c8 = d0
		bq = bX
		br = bY
		goto i
	}
	if hN != 0 {
		goto cH
	}
	vP = m.Env.PyThreadState_Get(m)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, uint32(e)+100))
	vR = *(*int32)(unsafe.Add(a, uint32(e)+104))
	vS = *(*int32)(unsafe.Add(a, uint32(e)+96))
	Fn1662(m, vP, vQ, vR, vS)
	a = m.M
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = hO
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = hO
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = hO
	bo = bW
	aG = bn
	bp = e
	c8 = d0
	bq = bX
	br = bY
	goto i
g:
	pn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = pn
	fj = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if fj == pn {
		goto R
	}
	po = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < po {
		goto R
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = pp
	if pp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
R:
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = pq
	fk = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if fk == pq {
		goto S
	}
	pr = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < pr {
		goto S
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = ps
	if ps != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
S:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = pt
	pu = m.G1
	Fn1633(m, pu+88148, 128, pu+1586)
	a = m.M
	Fn1817(m, ap, d+100, d+104, d+96)
	a = m.M
	vu = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = vv
	vw = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = vw
	c5 = m.Env.PyTuple_FromArray(m, d+48, int32(3))
	a = m.M
	if c5 == pt {
		bo = ag
		aG = ap
		bp = d
		c8 = aq
		bq = ar
		br = as
		goto i
	}
	vx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(vx)+64))
	if pv != 0 {
		goto cK
	}
	vy = m.Env.PyObject_Call(m, ah, c5, int32(0))
	a = m.M
	cC = vy
a1:
	px = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < px {
		goto a2
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = py
	if py != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	pz = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < pz {
		goto a3
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = pA
	if pA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
a3:
	if cC == 0 {
		bo = ag
		aG = ap
		bp = d
		c8 = aq
		bq = ar
		br = as
		goto i
	}
	pB = Fn1830(m, ag, cC, d+108)
	a = m.M
	pC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < pC {
		goto a4
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = pD
	if pD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
a4:
	if pB == 1 {
		goto cL
	}
	if pB != 0 {
		bo = ag
		aG = ap
		bp = d
		c8 = aq
		bq = ar
		br = as
		goto i
	}
	vF = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = pE
	bW = ag
	bn = ap
	aF = vF
	e = d
	c6 = H
	d0 = aq
	c7 = pE
	bX = ar
	bY = as
	goto Q
e:
	fi = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if fi == 0 {
		ag = A
		ap = B
		d = q
		H = C
		aq = D
		ah = E
		ar = F
		as = G
		goto g
	}
	pl = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < pl {
		ag = A
		ap = B
		d = q
		H = C
		aq = D
		ah = E
		ar = F
		as = G
		goto g
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = pm
	if pm != 0 {
		ag = A
		ap = B
		d = q
		H = C
		aq = D
		ah = E
		ar = F
		as = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	ag = A
	ap = B
	d = q
	H = C
	aq = D
	ah = E
	ar = F
	as = G
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(dZ)+100)) = 0
	if 1073741823 < hM {
		bZ = fb
		b0 = fc
		b1 = dZ
		b2 = fd
		b3 = fe
		b4 = ff
		b5 = fg
		b6 = fh
		goto p
	}
	pk = hM + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = pk
	if pk != 0 {
		bZ = fb
		b0 = fc
		b1 = dZ
		b2 = fd
		b3 = fe
		b4 = ff
		b5 = fg
		b6 = fh
		goto p
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
	bZ = fb
	b0 = fc
	b1 = dZ
	b2 = fd
	b3 = fe
	b4 = ff
	b5 = fg
	b6 = fh
	goto p
h:
	if S == 0 {
		bZ = Q
		b0 = aE
		b1 = y
		b2 = z
		b3 = al
		b4 = am
		b5 = an
		b6 = ao
		goto p
	}
	vj = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[0])))
	vk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(vk)+64))
	if pa != 0 {
		goto cM
	}
	vl = m.Env.PyObject_Call(m, S, o9, int32(0))
	a = m.M
	cB = vl
a6:
	pc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pc {
		goto a7
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = pd
	if pd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a7:
	if cB == 0 {
		A = Q
		B = aE
		q = y
		C = z
		D = al
		E = am
		F = an
		G = ao
		goto e
	}
	pe = Fn1830(m, Q, cB, y+108)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < pf {
		goto a8
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = pg
	if pg != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a8:
	if pe == 1 {
		goto cN
	}
	if pe != 0 {
		A = Q
		B = aE
		q = y
		C = z
		D = al
		E = am
		F = an
		G = ao
		goto e
	}
	ph = *(*int32)(unsafe.Add(a, uint32(y)+108))
	*(*int32)(unsafe.Add(a, uint32(y)+108)) = 0
	vs = *(*int32)(unsafe.Add(a, uint32(ph)))
	fb = Q
	fc = aE
	hL = ph
	dZ = y
	fd = z
	hM = vs
	fe = al
	ff = am
	fg = an
	fh = ao
	goto a5
a9:
	m.Env.X_Py_Dealloc(m, o8)
	a = m.M
	Q = oZ
	aE = o0
	y = o1
	z = o2
	al = o3
	am = o4
	an = o5
	ao = o6
	S = o7
	goto h
cO:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e6 == 0 {
		goto T
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < oJ {
		goto T
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = oK
	if oK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
T:
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oL
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e7 == oL {
		goto U
	}
	oM = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < oM {
		goto U
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = oN
	if oN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
U:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oO
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e8 == oO {
		goto V
	}
	oP = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < oP {
		goto V
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = oQ
	if oQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
V:
	oR = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	e9 = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = dY
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oS
	if e9 == oS {
		goto W
	}
	oT = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < oT {
		goto W
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = oU
	if oU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
W:
	if bU == 0 {
		goto X
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < oV {
		goto X
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = oW
	if oW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
X:
	if bV == 0 {
		Q = l0
		aE = bd
		y = b
		z = c
		al = bQ
		am = bR
		an = bS
		ao = bT
		S = c3
		goto h
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oX {
		Q = l0
		aE = bd
		y = b
		z = c
		al = bQ
		am = bR
		an = bS
		ao = bT
		S = c3
		goto h
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = oY
	if oY != 0 {
		Q = l0
		aE = bd
		y = b
		z = c
		al = bQ
		am = bR
		an = bS
		ao = bT
		S = c3
		goto h
	}
	oZ = l0
	o0 = bd
	o1 = b
	o2 = c
	o3 = bQ
	o4 = bR
	o5 = bS
	o6 = bT
	o7 = c3
	o8 = bV
	goto a9
j:
	oC = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	e5 = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = c4
	if e5 == 0 {
		goto Y
	}
	oD = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < oD {
		goto Y
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = oE
	if oE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
Y:
	if bl == 0 {
		goto Z
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oF {
		goto Z
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oG
	if oG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Z:
	if bm == 0 {
		A = be
		B = aD
		q = bf
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		goto e
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oH {
		A = be
		B = aD
		q = bf
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		goto e
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oI
	if oI != 0 {
		A = be
		B = aD
		q = bf
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	A = be
	B = aD
	q = bf
	C = bg
	D = bh
	E = bi
	F = bj
	G = bk
	goto e
aa:
	va = m.G31
	if aC == va {
		goto ba
	}
	vb = m.G30
	if aC == vb {
		goto ba
	}
	vc = m.G5
	if aC != vc {
		goto cP
	}
ba:
	vd = m.G31
	hJ = base.B2i32(aC == vd)
cQ:
	oz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < oz {
		goto bb
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oA
	if oA != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bb:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oB
	if hJ < oB {
		be = l0
		aD = bd
		bf = b
		bg = c
		bh = bQ
		c4 = dY
		bi = bR
		bj = bS
		bk = bT
		bl = bU
		bm = bV
		goto j
	}
	if hJ != 0 {
		goto cO
	}
	vf = m.Env.PyThreadState_Get(m)
	a = m.M
	vg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	vh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	vi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1662(m, vf, vg, vh, vi)
	a = m.M
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hK
	be = l0
	aD = bd
	bf = b
	bg = c
	bh = bQ
	c4 = dY
	bi = bR
	bj = bS
	bk = bT
	bl = bU
	bm = bV
	goto j
b:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e2 == 0 {
		goto ab
	}
	oh = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < oh {
		goto ab
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = oi
	if oi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
ab:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e3 == 0 {
		goto ac
	}
	oj = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < oj {
		goto ac
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ok
	if ok != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ac:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e4 == 0 {
		goto ad
	}
	ol = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ol {
		goto ad
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = om
	if om != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
ad:
	on = m.G1
	Fn1633(m, on+88148, P, on+1586)
	a = m.M
	Fn1817(m, g, b+96, b+104, b+100)
	a = m.M
	uU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uU
	uV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uW
	c2 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if c2 == 0 {
		be = l0
		aD = g
		bf = b
		bg = c
		bh = h
		c4 = i
		bi = j
		bj = k
		bk = l
		bl = n
		bm = o
		goto j
	}
	uX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(uX)+64))
	if oo != 0 {
		goto cR
	}
	uY = m.Env.PyObject_Call(m, f, c2, int32(0))
	a = m.M
	hI = uY
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	oq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oq {
		goto bd
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = or
	if or != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	os = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < os {
		goto be
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ot
	if ot != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
be:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dX == 0 {
		be = l0
		aD = g
		bf = b
		bg = c
		bh = h
		c4 = i
		bi = j
		bj = k
		bk = l
		bl = n
		bm = o
		goto j
	}
	ou = Fn1830(m, l0, dX, b+108)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ov {
		goto bf
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ow
	if ow != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if ou == 1 {
		goto cS
	}
	if ou != 0 {
		be = l0
		aD = g
		bf = b
		bg = c
		bh = h
		c4 = i
		bi = j
		bj = k
		bk = l
		bl = n
		bm = o
		goto j
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ox
	bd = g
	aC = u5
	bQ = h
	dY = i
	bR = j
	bS = k
	bT = l
	c3 = ox
	bU = n
	bV = o
	goto aa
q:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n7 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < n7 {
		dW = hH
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = n7 + 1
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dW = uQ
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dV
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dP
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e1 == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < n8 {
		goto ae
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = n9
	if n9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	uR = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[1])))
	if oa == 0 {
		goto cU
	}
	ob = m.G1
	oc = oa + -1
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1]))) = oc
	od = *(*int32)(unsafe.Add(a, uint32(ob+913364+oc<<2+1352)))
	m.Env.X_Py_NewReference(m, od)
	a = m.M
	fu = od
	goto aT
bg:
	if 1073741823 < hG {
		dO = eT
		dP = eU
		dQ = eV
		dR = eW
		dS = eX
		dT = eY
		dU = eZ
		dV = e0
		goto q
	}
	n6 = hG + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = n6
	if n6 != 0 {
		dO = eT
		dP = eU
		dQ = eV
		dR = eW
		dS = eX
		dT = eY
		dU = eZ
		dV = e0
		goto q
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	dO = eT
	dP = eU
	dQ = eV
	dR = eW
	dS = eX
	dT = eY
	dU = eZ
	dV = e0
	goto q
r:
	if ak == 0 {
		dO = a5
		dP = a6
		dQ = a7
		dR = a8
		dS = a9
		dT = ba
		dU = bb
		dV = bc
		goto q
	}
	uF = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[0])))
	uG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(uG)+64))
	if nU != 0 {
		goto cV
	}
	uH = m.Env.PyObject_Call(m, ak, nT, int32(0))
	a = m.M
	bP = uH
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	nW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nW {
		goto bi
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nX
	if nX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bi:
	nY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nY
	nZ = 129
	if bP == nY {
		g = l1
		P = nZ
		h = a5
		i = a6
		j = a7
		k = a8
		l = a9
		f = ba
		n = bb
		o = bc
		goto b
	}
	n0 = Fn1830(m, l0, bP, b+108)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < n1 {
		goto bj
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = n2
	if n2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if n0 == 1 {
		goto cW
	}
	if n0 != 0 {
		g = l1
		P = nZ
		h = a5
		i = a6
		j = a7
		k = a8
		l = a9
		f = ba
		n = bb
		o = bc
		goto b
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uO = *(*int32)(unsafe.Add(a, uint32(n3)))
	hF = n3
	hG = uO
	eT = a5
	eU = a6
	eV = a7
	eW = a8
	eX = a9
	eY = ba
	eZ = bb
	e0 = bc
	goto bg
cX:
	if cy == 0 {
		goto af
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < nD {
		goto af
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = nE
	if nE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
af:
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nF
	if cz == nF {
		goto ag
	}
	nG = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nG {
		goto ag
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nH
	if nH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ag:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nI
	if cA == nI {
		goto ah
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nJ {
		goto ah
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = nK
	if nK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ah:
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eP = *(*int32)(unsafe.Add(a, uint32(nL)))
	uE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(nL))) = uE
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nM
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eP == nM {
		goto ai
	}
	nN = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < nN {
		goto ai
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = nO
	if nO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
ai:
	if eR == 0 {
		goto aj
	}
	nP = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < nP {
		goto aj
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = nQ
	if nQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aj:
	if eQ == 0 {
		ak = c1
		a5 = bH
		a6 = bI
		a7 = bJ
		a8 = bK
		a9 = bL
		ba = bM
		bb = bN
		bc = bO
		goto r
	}
	nR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < nR {
		ak = c1
		a5 = bH
		a6 = bI
		a7 = bJ
		a8 = bK
		a9 = bL
		ba = bM
		bb = bN
		bc = bO
		goto r
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = nS
	if nS != 0 {
		ak = c1
		a5 = bH
		a6 = bI
		a7 = bJ
		a8 = bK
		a9 = bL
		ba = bM
		bb = bN
		bc = bO
		goto r
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	ak = c1
	a5 = bH
	a6 = bI
	a7 = bJ
	a8 = bK
	a9 = bL
	ba = bM
	bb = bN
	bc = bO
	goto r
k:
	nw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eL = *(*int32)(unsafe.Add(a, uint32(nw)))
	uD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(nw))) = uD
	eM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eL == 0 {
		goto ak
	}
	nx = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < nx {
		goto ak
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = ny
	if ny != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ak:
	if eN == 0 {
		goto al
	}
	nz = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < nz {
		goto al
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = nA
	if nA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
al:
	eO = 129
	if eM == 0 {
		g = l1
		P = eO
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		f = a2
		n = a3
		o = a4
		goto b
	}
	nB = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < nB {
		g = l1
		P = eO
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		f = a2
		n = a3
		o = a4
		goto b
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = nC
	if nC != 0 {
		g = l1
		P = eO
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		f = a2
		n = a3
		o = a4
		goto b
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	g = l1
	P = eO
	h = aX
	i = aY
	j = aZ
	k = a0
	l = a1
	f = a2
	n = a3
	o = a4
	goto b
am:
	ux = m.G31
	if aB == ux {
		goto bk
	}
	uy = m.G30
	if aB == uy {
		goto bk
	}
	uz = m.G5
	if aB != uz {
		goto cY
	}
bk:
	uA = m.G31
	hD = base.B2i32(aB == uA)
cZ:
	nt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nt {
		goto bl
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nu
	if nu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bl:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nv
	if hD < nv {
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		a1 = bL
		a2 = bM
		a3 = bN
		a4 = bO
		goto k
	}
	if hD != 0 {
		goto cX
	}
	uC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1662(m, uC, cy, cz, cA)
	a = m.M
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hE
	aX = bH
	aY = bI
	aZ = bJ
	a0 = bK
	a1 = bL
	a2 = bM
	a3 = bN
	a4 = bO
	goto k
an:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eI == 0 {
		goto ao
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < m5 {
		goto ao
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = m6
	if m6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ao:
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m7
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eJ == m7 {
		goto ap
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < m8 {
		goto ap
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = m9
	if m9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
ap:
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = na
	if cY == na {
		goto aq
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < nb {
		goto aq
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nc
	if nc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aq:
	if cX == 0 {
		goto ar
	}
	nd = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nd {
		goto ar
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ne
	if ne != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ar:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eK == 0 {
		goto as
	}
	nf = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nf {
		goto as
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ng
	if ng != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
as:
	nh = m.G1
	Fn1633(m, nh+88148, hz, nh+1586)
	a = m.M
	Fn1817(m, l1, b+100, b+104, b+96)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	cZ = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if cZ == 0 {
		aX = aM
		aY = aN
		aZ = aO
		a0 = aP
		a1 = aQ
		a2 = aR
		a3 = aS
		a4 = aT
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	uk = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(uk)+64))
	if ni != 0 {
		goto c0
	}
	ul = m.Env.PyObject_Call(m, c0, cZ, int32(0))
	a = m.M
	bG = ul
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	nk = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nk {
		goto bn
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = nl
	if nl != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nm {
		goto bo
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nn
	if nn != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bo:
	if bG == 0 {
		aX = aM
		aY = aN
		aZ = aO
		a0 = aP
		a1 = aQ
		a2 = aR
		a3 = aS
		a4 = aT
		goto k
	}
	no = Fn1830(m, l0, bG, b+108)
	a = m.M
	np = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < np {
		goto bp
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nq
	if nq != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if no == 1 {
		goto c1
	}
	if no != 0 {
		aX = aM
		aY = aN
		aZ = aO
		a0 = aP
		a1 = aQ
		a2 = aR
		a3 = aS
		a4 = aT
		goto k
	}
	us = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nr
	aB = us
	c1 = nr
	cy = hA
	bH = aM
	bI = aN
	cz = hB
	bJ = aO
	bK = aP
	bL = aQ
	bM = aR
	cA = hC
	bN = aS
	bO = aT
	goto am
s:
	cX = dM
	cY = 0
	hz = dN
	goto an
bq:
	dM = 0
	dN = 131
	goto s
t:
	dM = 0
	dN = dL
	goto s
u:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m3 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < m3 {
		goto br
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = m4
	if m4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = l1
	P = 129
	h = dD
	i = dE
	j = dF
	k = dG
	l = dH
	f = dI
	n = dJ
	o = dK
	goto b
c2:
	ui = m.G4
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	m.Env.PyErr_SetObject(m, uj, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dD = au
	dE = aI
	dF = av
	dG = aw
	dH = ax
	dI = ay
	dJ = aJ
	dK = aK
	goto u
z:
	lD = b + 52
	tp = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	he = tp
c3:
	cv = *(*int32)(unsafe.Add(a, uint32(he)))
	if cv == 0 {
		goto c4
	}
	tq = m.G5
	if cv != tq {
		goto c5
	}
c4:
	lE = *(*int32)(unsafe.Add(a, uint32(he)+4))
	if lE != 0 {
		he = lE
		goto c3
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	lH = hf
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lH
	ts = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[2])))
	lI = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < lI {
		lJ = hh
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = lI + 1
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[2])))
	lJ = tu
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lJ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	hi = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hi {
		lL = hi
		goto c8
	}
	lK = hi + 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lK
	lL = lK
c8:
	tv = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if tv < 1 {
		hv = cR
		hw = lL
		goto bs
	}
	lM = cR
	hj = 16
	lN = 0
c9:
	hk = *(*int32)(unsafe.Add(a, uint32(lM+hj)))
	lO = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < lO {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(hk))) = lO + 1
da:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hk
	if eC == 0 {
		goto at
	}
	lP = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < lP {
		goto at
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = lQ
	if lQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lR {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = lR + 1
db:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	if eD == 0 {
		goto au
	}
	lS = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < lS {
		goto au
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = lT
	if lT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
au:
	lU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	tw = m.G36
	tx = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[3])))
	if lU != tw {
		goto dc
	}
	hl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if hl&1 == 0 {
		goto dd
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lV {
		hm = cS
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = lV + 1
	hm = cS
bt:
	l3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < l3 {
		goto bu
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = l4
	if l4 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bu:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hm
	l6 = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[4])))
	hn = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[5])))
	tI = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	dx = m.Env.X_PyDict_GetItem_KnownHash(m, tH, hn, tI)
	a = m.M
	if dx == l5 {
		goto de
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < l7 {
		aU = dx
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = l7 + 1
	aU = dx
bv:
	tM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	tN = m.G43
	if tM == tN {
		goto df
	}
	me = -2147483647
	dy = aU
	cT = 0
	mf = lD
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT
	tO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tO
	aA = Fn1631(m, dy, mf, me)
	a = m.M
	if cT == 0 {
		goto av
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mg {
		goto av
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mh
	if mh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
av:
	mi = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mi {
		goto bw
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mj
	if mj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bw:
	dz = 131
	if aA == 0 {
		dL = dz
		goto t
	}
	tP = m.G31
	if aA == tP {
		goto bx
	}
	tQ = m.G30
	if aA == tQ {
		goto bx
	}
	tR = m.G5
	if aA != tR {
		goto dh
	}
bx:
	tS = m.G31
	mm = base.B2i32(aA == tS)
di:
	mn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mn {
		goto by
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mo
	if mo != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
by:
	if mm == 0 {
		goto dj
	}
	mp = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[4])))
	hq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[6])))
	tU = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, tT, hq, tU)
	a = m.M
	if dA == 0 {
		goto dk
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < mq {
		aV = dA
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = mq + 1
	aV = dA
bz:
	tY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	tZ = m.G43
	if tY == tZ {
		goto dl
	}
	dB = aV
	mx = -2147483647
	cU = 0
	my = lD
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t0
	mz = Fn1631(m, dB, my, mx)
	a = m.M
	if cU == 0 {
		goto aw
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mA {
		goto aw
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mB
	if mB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aw:
	mC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mC {
		goto bA
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = mD
	if mD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bA:
	if mz != 0 {
		ht = mz
		goto ax
	}
	dL = dz
	goto t
bB:
	if 1073741823 < hd {
		aM = eu
		aN = ev
		aO = ew
		aP = ex
		aQ = ey
		aR = ez
		aS = eA
		aT = eB
		goto z
	}
	lC = hd + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = lC
	if lC != 0 {
		aM = eu
		aN = ev
		aO = ew
		aP = ex
		aQ = ey
		aR = ez
		aS = eA
		aT = eB
		goto z
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
	aM = eu
	aN = ev
	aO = ew
	aP = ex
	aQ = ey
	aR = ez
	aS = eA
	aT = eB
	goto z
bC:
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ld
	tk = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[7])))
	ct = m.Env.X_PyType_Lookup(m, lf, lg)
	a = m.M
	if ct == ld {
		goto c2
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+136))
	if li != 0 {
		goto dn
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lj {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = lj + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = ct
	lk = lh
dp:
	tm = m.G43
	if lk == tm {
		goto dq
	}
	dw = cu
	cP = 0
	lp = b + 52
	lq = -2147483648
dr:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	cQ = Fn1631(m, dw, lp, lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	if cP == lr {
		goto ay
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ls {
		goto ay
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lt
	if lt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	lu = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lu {
		goto bD
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lv
	if lv != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bD:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lw
	if cQ == lw {
		dD = au
		dE = aI
		dF = av
		dG = aw
		dH = ax
		dI = ay
		dJ = aJ
		dK = aK
		goto u
	}
	lx = Fn1830(m, l0, cQ, b+108)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ly {
		goto bE
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lz
	if lz != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if lx == 1 {
		goto ds
	}
	if lx != 0 {
		dD = au
		dE = aI
		dF = av
		dG = aw
		dH = ax
		dI = ay
		dJ = aJ
		dK = aK
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	tn = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = hb
	hd = tn
	eu = au
	ev = aI
	ew = av
	ex = aw
	ey = ax
	ez = ay
	eA = aJ
	eB = aK
	goto bB
dt:
	ti = m.G4
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	m.Env.PyErr_SetObject(m, tj, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = l1
	P = 129
	h = au
	i = aI
	j = av
	k = aw
	l = ax
	f = ay
	n = aJ
	o = aK
	goto b
A:
	g9 = 0
	ha = 128
	k9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < k9 {
		U = l0
		V = l1
		W = b
		X = g9
		Y = ha
		goto d
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = la
	if la != 0 {
		U = l0
		V = l1
		W = b
		X = g9
		Y = ha
		goto d
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	lb = 0
	r = l0
	s = l1
	t = lb
	p = b
	u = g9
	v = ha
	w = lb
	goto c
cE:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	if l2 != 0 {
		goto du
	}
	qy = 0
	goto aS
cD:
	tf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	tg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fF
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	th = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fF
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fF
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = tg
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = tf
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = th
	if l2 == 0 {
		bo = l0
		aG = l1
		bp = b
		c8 = g6
		bq = g7
		br = g8
		goto i
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k6 {
		bW = l0
		bn = l1
		aF = l2
		e = b
		c6 = c
		d0 = g6
		c7 = k5
		bX = g7
		bY = g8
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k6 + 1
	bW = l0
	bn = l1
	aF = l2
	e = b
	c6 = c
	d0 = g6
	c7 = k5
	bX = g7
	bY = g8
	goto Q
dv:
	td = m.G4
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	m.Env.PyErr_SetObject(m, te, jO)
	a = m.M
	A = l0
	B = l1
	q = b
	C = c
	D = ac
	E = N
	F = ad
	G = ae
	goto e
v:
	k3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k3 {
		A = l0
		B = l1
		q = b
		C = c
		D = co
		E = cp
		F = cq
		G = cr
		goto e
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = k4
	if k4 != 0 {
		A = l0
		B = l1
		q = b
		C = c
		D = co
		E = cp
		F = cq
		G = cr
		goto e
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	A = l0
	B = l1
	q = b
	C = c
	D = co
	E = cp
	F = cq
	G = cr
	goto e
dw:
	tb = m.G4
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	m.Env.PyErr_SetObject(m, tc, jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	co = ac
	cp = N
	cq = ad
	cr = ae
	cs = bw
	goto v
cC:
	hU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = hU
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = hU
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = hU
	if l2 == 0 {
		A = l0
		B = l1
		q = b
		C = c
		D = g5
		E = g3
		F = g2
		G = g4
		goto e
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k1 < 1073741824 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bZ = l0
	b0 = l1
	b1 = b
	b2 = c
	b3 = g5
	b4 = g3
	b5 = g2
	b6 = g4
	goto p
cB:
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fE
	gV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fE
	gW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fE
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s7
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s9
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dv
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dv
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dv
	ta = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ta
	if l2 == dv {
		be = l0
		aD = l1
		bf = b
		bg = c
		bh = gW
		c4 = g0
		bi = gV
		bj = gX
		bk = gY
		bl = gZ
		bm = g1
		goto j
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k0 {
		bd = l1
		aC = l2
		bQ = gW
		dY = g0
		bR = gV
		bS = gX
		bT = gY
		c3 = kZ
		bU = gZ
		bV = g1
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k0 + 1
	bd = l1
	aC = l2
	bQ = gW
	dY = g0
	bR = gV
	bS = gX
	bT = gY
	c3 = kZ
	bU = gZ
	bV = g1
	goto aa
cA:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fD
	bz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fD
	bB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fD
	bD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fD
	if l2 != 0 {
		goto dy
	}
	cl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm
	Fn1608(m, cm)
	a = m.M
	Fn1608(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	Fn1608(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cm
	Fn1843(m, cl, b+88, b+76, b+72)
	a = m.M
	Fn1817(m, cl, b+92, b+80, b+84)
	a = m.M
	sJ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[8])))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sK = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(sK)+72))
	if kz == cm {
		goto dz
	}
	sL = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, gR, ky)
	a = m.M
	az = sL
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	if az == 0 {
		goto bF
	}
	kA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kA {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = kA + 1
dB:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[9])))
	dt = m.Env.PyObject_VectorcallMethod(m, sO, b+48, int32(-2147483647), gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dt
	Fn1608(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gS
	kB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kB {
		goto bG
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kC
	if kC != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bG:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kD
	if dt == kD {
		goto bF
	}
	kE = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < kE {
		goto bH
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kF
	if kF != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bH:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	sP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1836(m, cl, sP, sQ, sR)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	sT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	sU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1662(m, cl, sS, sT, sU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	g = cl
	P = 136
	h = bA
	i = bE
	j = by
	k = bx
	l = bz
	f = bC
	n = bB
	o = bD
	goto b
cz:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fC
	gL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kv
	gM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fC
	gO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fC
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	sH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sI
	if l2 != 0 {
		goto dC
	}
	g = l1
	P = 129
	h = gL
	i = gO
	j = gK
	k = gJ
	l = gN
	f = gM
	n = gP
	o = gQ
	goto b
cy:
	gx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fB
	gz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fB
	gB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fB
	gD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gA
	gF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aL
	gG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aL
	gH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aL
	gI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gI
	sD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sF
	sG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sG
	if l2 == aL {
		aX = gB
		aY = gG
		aZ = gz
		a0 = gC
		a1 = gE
		a2 = gD
		a3 = gF
		a4 = gH
		goto k
	}
	ku = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ku {
		aB = l2
		c1 = gI
		cy = gx
		bH = gB
		bI = gG
		cz = gy
		bJ = gz
		bK = gC
		bL = gE
		bM = gD
		cA = gA
		bN = gF
		bO = gH
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ku + 1
	aB = l2
	c1 = gI
	cy = gx
	bH = gB
	bI = gG
	cz = gy
	bJ = gz
	bK = gC
	bL = gE
	bM = gD
	cA = gA
	bN = gF
	bO = gH
	goto am
cx:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fA
	gr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kr
	gs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fA
	gu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fA
	gw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	sC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sC
	if l2 == kr {
		dD = gr
		dE = gu
		dF = gq
		dG = gp
		dH = gt
		dI = gs
		dJ = gv
		dK = gw
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	ks = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ks {
		aM = gr
		aN = gu
		aO = gq
		aP = gp
		aQ = gt
		aR = gs
		aS = gv
		aT = gw
		goto z
	}
	kt = ks + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = kt
	hc = l2
	hd = kt
	eu = gr
	ev = gu
	ew = gq
	ex = gp
	ey = gt
	ez = gs
	eA = gv
	eB = gw
	goto bB
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kg = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kg {
		goto bI
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kh
	if kh != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	sx = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gk = sx
dD:
	cj = *(*int32)(unsafe.Add(a, uint32(gk)))
	if cj == 0 {
		goto dE
	}
	sy = m.G5
	if cj != sy {
		goto dF
	}
dE:
	ki = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	if ki != 0 {
		gk = ki
		goto dD
	}
	gl = 0
	aI = gl
	aJ = gl
	aK = gl
dG:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gj
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kl
	sA = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[10])))
	ck = m.Env.X_PyType_Lookup(m, kn, ko)
	a = m.M
	if ck == kl {
		goto dt
	}
	sB = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(sB)+136))
	if kp != 0 {
		goto dH
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kq {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kq + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	lc = ck
	goto bC
cw:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = hT
	gf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = hT
	gh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ge
	if l2 == 0 {
		co = gf
		cp = gd
		cq = gg
		cr = gi
		cs = gh
		goto v
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kf {
		gj = l2
		ds = ge
		au = gf
		av = gd
		aw = gg
		ax = gi
		ay = gh
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kf + 1
	gj = l2
	ds = ge
	au = gf
	av = gd
	aw = gg
	ax = gi
	ay = gh
	goto az
B:
	jw = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	sd = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	f5 = sd
dJ:
	ce = *(*int32)(unsafe.Add(a, uint32(f5)))
	if ce == 0 {
		goto dK
	}
	se = m.G5
	if ce != se {
		goto dL
	}
dK:
	jx = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	if jx != 0 {
		f5 = jx
		goto dJ
	}
	f6 = 0
	ac = f6
	ad = f6
	ae = f6
dM:
	jA = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[4])))
	f8 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[11])))
	sh = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, sg, f8, sh)
	a = m.M
	if do == 0 {
		goto dN
	}
	jB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < jB {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = jB + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = do
	bu = do
dP:
	sl = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	sm = m.G43
	if sl == sm {
		goto dQ
	}
	bv = 0
	cf = bu
	el = jw
	em = -2147483648
aA:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	sn = Fn1631(m, cf, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sn
	if bv == jH {
		goto aB
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jI {
		goto aB
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jJ
	if jJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aB:
	jK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jK {
		goto bJ
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jL
	if jL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bJ:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jM
	dq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dq == jM {
		ag = l0
		ap = l1
		d = b
		H = c
		aq = ac
		ah = N
		ar = ad
		as = ae
		goto g
	}
	so = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[10])))
	cg = m.Env.X_PyType_Lookup(m, jN, jO)
	a = m.M
	if cg == 0 {
		goto dv
	}
	sp = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(sp)+136))
	if jP != 0 {
		goto dR
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jQ {
		bw = cg
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jQ + 1
	bw = cg
bK:
	sq = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[7])))
	ch = m.Env.X_PyType_Lookup(m, jS, jT)
	a = m.M
	if ch == 0 {
		goto dw
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+136))
	if jV != 0 {
		goto dS
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jW {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = jW + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = ch
	jX = jU
dU:
	ss = m.G43
	if jX == ss {
		goto dV
	}
	dr = ci
	cL = 0
	j2 = jw
	j3 = -2147483648
dW:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	cM = Fn1631(m, dr, j2, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	if cL == j4 {
		goto aC
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < j5 {
		goto aC
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = j6
	if j6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aC:
	j7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < j7 {
		goto bL
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = j8
	if j8 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bL:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j9
	if cM == j9 {
		co = ac
		cp = N
		cq = ad
		cr = ae
		cs = bw
		goto v
	}
	ka = Fn1830(m, l0, cM, b+108)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kb {
		goto bM
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kc
	if kc != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ka == 1 {
		goto dX
	}
	if ka != 0 {
		co = ac
		cp = N
		cq = ad
		cr = ae
		cs = bw
		goto v
	}
	st = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	su = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gj = st
	ds = su
	au = ac
	av = N
	aw = ad
	ax = ae
	ay = bw
	goto az
bN:
	if 1073741823 < f4 {
		N = ek
		goto B
	}
	jv = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = jv
	if jv != 0 {
		N = ek
		goto B
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	N = ek
	goto B
cv:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	js = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = js
	if l2 == js {
		cO = f2
		goto A
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jt {
		N = f2
		goto B
	}
	ju = jt + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ju
	f3 = l2
	f4 = ju
	ek = f2
	goto bN
cu:
	qV = m.G5
	if l2 == qV {
		goto dY
	}
	fG = 0
	hV = 96
	if l2 == fG {
		U = l0
		V = l1
		W = b
		X = fG
		Y = hV
		goto d
	}
	qW = m.G1
	qX = m.G10
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	m.Env.PyErr_SetString(m, qY, qW+34428)
	a = m.M
	hW = 0
	r = l0
	s = l1
	t = hW
	p = b
	u = fG
	v = hV
	w = hW
	goto c
dY:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+8))
	if q0 != 0 {
		goto dZ
	}
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fH
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q2
	q3 = m.G25
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	db = Fn1631(m, q4, b+52, -2147483647)
	a = m.M
	Fn1608(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fH
	if db != 0 {
		goto d0
	}
	da = l0
	d5 = l1
	cG = b
	d6 = 109
	goto l
dZ:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h1
	h2 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[4])))
	fI = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[13])))
	q6 = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	dc = m.Env.X_PyDict_GetItem_KnownHash(m, q5, fI, q6)
	a = m.M
	if dc == h1 {
		goto d1
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < h3 {
		Z = dc
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = h3 + 1
	Z = dc
bO:
	h6 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[4])))
	fJ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[14])))
	rb = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	dd = m.Env.X_PyDict_GetItem_KnownHash(m, ra, fJ, rb)
	a = m.M
	if dd == 0 {
		goto d2
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < h7 {
		ai = dd
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = h7 + 1
	ai = dd
bP:
	ia = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[4])))
	fK = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[15])))
	rg = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	de = m.Env.X_PyDict_GetItem_KnownHash(m, rf, fK, rg)
	a = m.M
	if de == 0 {
		goto d3
	}
	ib = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ib {
		aH = de
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ib + 1
	aH = de
bQ:
	ie = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+56))
	if ih == 0 {
		goto bR
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	if ii == 0 {
		goto bR
	}
	rk = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, ai, aH)
	a = m.M
	at = rk
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	d9 = 111
	if at == 0 {
		r = l0
		s = l1
		t = ai
		p = b
		u = aH
		v = d9
		w = Z
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ij {
		goto bT
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ik
	if ik != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bT:
	il = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < il {
		goto bU
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = im
	if im != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bU:
	in = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	io = *(*int32)(unsafe.Add(a, uint32(in)+52))
	ip = *(*int32)(unsafe.Add(a, uint32(in)+56))
	if ip == 0 {
		goto bV
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if iq == 0 {
		goto bV
	}
	ro = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, Z, at)
	a = m.M
	aa = ro
bW:
	if aa != 0 {
		goto d4
	}
	qB = 0
	qC = d9
	goto aP
d0:
	hX = 0
	Fn1667(m, db, hX, hX)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hY {
		goto bX
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = hZ
	if hZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bX:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h0
	fv = 109
	fw = h0
	goto y
d1:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto d5
	}
	q7 = m.G11
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = m.Env.PyErr_GivenExceptionMatches(m, h4, q8)
	a = m.M
	if q9 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	h5 = Fn1636(m, fI)
	a = m.M
	if h5 == 0 {
		goto G
	}
	Z = h5
	goto bO
d2:
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 == 0 {
		goto d6
	}
	rc = m.G11
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_GivenExceptionMatches(m, h8, rd)
	a = m.M
	if re == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	h9 = Fn1636(m, fJ)
	a = m.M
	if h9 == 0 {
		goto aQ
	}
	ai = h9
	goto bP
d3:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto d7
	}
	rh = m.G11
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = m.Env.PyErr_GivenExceptionMatches(m, ic, ri)
	a = m.M
	if rj == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	id = Fn1636(m, fK)
	a = m.M
	if id == 0 {
		goto aR
	}
	aH = id
	goto bQ
bR:
	if ig == 0 {
		goto d8
	}
	rl = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	if rl != 0 {
		rm = Fn1839(m, ai, aH)
		a = m.M
		at = rm
		goto bS
	}
d8:
	rn = Fn1840(m, ai, aH)
	a = m.M
	at = rn
	goto bS
bV:
	if io == 0 {
		goto d9
	}
	rp = *(*int32)(unsafe.Add(a, uint32(io)+12))
	if rp != 0 {
		rq = Fn1839(m, Z, at)
		a = m.M
		aa = rq
		goto bW
	}
d9:
	rr = Fn1840(m, Z, at)
	a = m.M
	aa = rr
	goto bW
d4:
	ir = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ir {
		goto bY
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = is
	if is != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bY:
	it = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < it {
		goto bZ
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iu
	if iu != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bZ:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fL
	rs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(rs)+8))
	if iv == -1 {
		d2 = fL
		d3 = aa
		d4 = d9
		goto n
	}
	fM = m.Env.PyLong_FromSsize_t(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fM
	if fM == 0 {
		d2 = fL
		d3 = aa
		d4 = d9
		goto n
	}
	rt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ru = m.G43
	if rt == ru {
		goto ea
	}
	iA = 0
	df = aa
	iB = -2147483647
	iC = b + 52
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iA
	rv = Fn1631(m, df, iC, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rv
	eb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eb == 0 {
		goto aD
	}
	iD = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iD {
		goto aD
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = iE
	if iE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	iF = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < iF {
		goto b0
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = iG
	if iG != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iH {
		goto b1
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = iI
	if iI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
b1:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x != 0 {
		goto ec
	}
	fv = 111
	fw = 0
	goto y
ea:
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ea
	fN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iw {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = iw + 1
ed:
	ix = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < ix {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = ix + 1
ee:
	iy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iy {
		goto b2
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iz
	if iz != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b2:
	iA = ea
	df = fN
	iB = 2
	iC = b + 48
	goto eb
ec:
	iJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rw = m.G21
	if iJ == rw {
		goto ef
	}
	rx = m.G20
	if iJ != rx {
		goto eg
	}
	iK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if iK != 2 {
		dg = iK
		goto b3
	}
	iL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < iM {
		iN = iL
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = iM + 1
	ry = *(*int32)(unsafe.Add(a, uint32(x)+12))
	iN = ry
eh:
	ec = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < iO {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = iO + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ec
	di = fP
	dj = ec
b4:
	iW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iW {
		ef = di
		eg = dj
		goto aE
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iX
	if iX != 0 {
		ef = di
		eg = dj
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ef = di
	eg = dj
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ef
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eh
	fW = m.Env.PyList_New(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fW
	if fW != 0 {
		goto ej
	}
	fv = 112
	fw = eh
	goto y
eg:
	ab = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	ee = 111
	if ab != 0 {
		goto ek
	}
	fR = 0
	r = l0
	s = l1
	t = fR
	p = b
	u = fR
	v = ee
	w = fR
	goto c
el:
	ed = *(*int32)(unsafe.Add(a, uint32(x)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iU {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iU + 1
em:
	dh = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	iV = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < iV {
		di = ed
		dj = dh
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = iV + 1
	di = ed
	dj = dh
	goto b4
b3:
	if dg < 3 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	rz = m.G1
	rA = m.G25
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	rC = m.Env.PyErr_Format(m, rB, rz+123429, b)
	a = m.M
	goto G
ef:
	iP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if iP == 2 {
		goto el
	}
	dg = iP
	goto b3
en:
	fQ = 0
	iQ = 111
	if dg < fQ {
		U = l0
		V = l1
		W = b
		X = fQ
		Y = iQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	iR = m.G1
	if dg != 0 {
		goto eo
	}
	iS = 30434
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iR + iS
	rD = m.G25
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = m.Env.PyErr_Format(m, rE, iR+59554, b+16)
	a = m.M
	iT = 0
	r = l0
	s = l1
	t = iT
	p = b
	u = fQ
	v = iQ
	w = iT
	goto c
eo:
	iS = 123923
	goto ep
ek:
	iY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iY {
		goto b5
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iZ
	if iZ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b5:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fS
	rG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(rG)+112))
	cH = m.T0[fT].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	if cH == fS {
		i0 = fS
		goto eq
	}
	fU = m.T0[fT].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fU
	if fU != 0 {
		goto er
	}
	i0 = 1
eq:
	i1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i1 {
		goto b6
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i2
	if i2 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b6:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fV
	rH = Fn1841(m)
	a = m.M
	if rH != 0 {
		d2 = fV
		d3 = cH
		d4 = ee
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i0
	i3 = m.G1
	if cH != 0 {
		goto es
	}
	i4 = 30434
et:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i3 + i4
	rI = m.G25
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, i3+59554, b+32)
	a = m.M
	d2 = fV
	d3 = cH
	d4 = ee
	goto n
er:
	i5 = 0
	rL = m.T0[fT].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	rM = Fn1842(m, rL)
	a = m.M
	if rM < i5 {
		d2 = i5
		d3 = cH
		d4 = ee
		goto n
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i6 {
		goto b7
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i7
	if i7 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ef = cH
	eg = fU
	goto aE
es:
	i4 = 123923
	goto et
ej:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fW
	aj = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	if aj == 0 {
		fv = 114
		fw = eh
		goto y
	}
	i8 = 0
	dk = 114
	i9 = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[16])))
	rO = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[17])))
	rP = m.Env.PyDict_SetItem(m, aj, rN, rO)
	a = m.M
	if rP < i8 {
		U = l0
		V = l1
		W = b
		X = i8
		Y = dk
		goto d
	}
	ja = 0
	jb = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[18])))
	rR = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[19])))
	rS = m.Env.PyDict_SetItem(m, aj, rQ, rR)
	a = m.M
	if rS < ja {
		U = l0
		V = l1
		W = b
		X = ja
		Y = dk
		goto d
	}
	jc = 0
	jd = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[20])))
	rU = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[21])))
	rV = m.Env.PyDict_SetItem(m, aj, rT, rU)
	a = m.M
	if rV < jc {
		U = l0
		V = l1
		W = b
		X = jc
		Y = dk
		goto d
	}
	fX = 0
	je = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[22])))
	rX = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[15])))
	rY = m.Env.PyDict_SetItem(m, aj, rW, rX)
	a = m.M
	if rY < fX {
		U = l0
		V = l1
		W = b
		X = fX
		Y = dk
		goto d
	}
	dl = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[23])))
	r0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[24])))
	r1 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[4])))
	r2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[25])))
	ei = Fn1632(m, dl+669756, rZ, c, r0, r1, r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	if ei == 0 {
		U = l0
		V = l1
		W = b
		X = fX
		Y = dk
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ei)+76)) = aj
	dm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm + 1
	if dm == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	if dm != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ei
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ej
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r5 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[10])))
	cI = Fn1833(m, r4, r5)
	a = m.M
	if cI == ej {
		qy = ej
		goto aS
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fY
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r8 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[7])))
	bt = Fn1833(m, r7, r8)
	a = m.M
	if bt == fY {
		cO = cI
		goto A
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	sa = m.G43
	if r9 == sa {
		goto eu
	}
	dn = bt
	f1 = fY
	jj = -2147483648
	jk = b + 52
ev:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	cJ = Fn1631(m, dn, jk, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	Fn1608(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < jm {
		goto b8
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = jn
	if jn != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
b8:
	if cJ == 0 {
		cO = cI
		goto A
	}
	jo = Fn1830(m, l0, cJ, b+108)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jp {
		goto b9
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jq
	if jq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if jo == 1 {
		goto ew
	}
	if jo != 0 {
		cO = cI
		goto A
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	sb = *(*int32)(unsafe.Add(a, uint32(jr)))
	f3 = jr
	f4 = sb
	ek = cI
	goto bN
eu:
	fZ = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < jf {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = jf + 1
ex:
	jg = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < jg {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jg + 1
ey:
	jh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jh {
		goto ca
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ji
	if ji != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ca:
	dn = fZ
	f1 = f0
	jj = 1
	jk = b + 48
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cI
	Fn1655(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	sc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = sc
	goto a
dL:
	jy = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jy {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jy + 1
ez:
	f7 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < jz {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = jz + 1
eA:
	sf = m.Env.PyException_GetTraceback(m, ce)
	a = m.M
	ac = ce
	ad = f7
	ae = sf
	goto dM
dN:
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		goto eB
	}
	si = m.G11
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = m.Env.PyErr_GivenExceptionMatches(m, jC, sj)
	a = m.M
	if sk == 0 {
		ag = l0
		ap = l1
		d = b
		H = c
		aq = ac
		ah = N
		ar = ad
		as = ae
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	f9 = Fn1636(m, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f9
	if f9 == 0 {
		ag = l0
		ap = l1
		d = b
		H = c
		aq = ac
		ah = N
		ar = ad
		as = ae
		goto g
	}
	bu = f9
	goto dP
dQ:
	cK = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < jD {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = jD + 1
eC:
	jE = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jE {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jE + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	ga = 1
	gb = b + 48
	jF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jF {
		bv = dp
		cf = cK
		el = gb
		em = ga
		goto aA
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jG
	if jG != 0 {
		bv = dp
		cf = cK
		el = gb
		em = ga
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	bv = dp
	cf = cK
	el = gb
	em = ga
	goto aA
dR:
	jR = m.T0[jP].(func(*base.Module, int32, int32, int32) int32)(m, cg, dq, jN)
	a = m.M
	if jR == 0 {
		A = l0
		B = l1
		q = b
		C = c
		D = ac
		E = N
		F = ad
		G = ae
		goto e
	}
	bw = jR
	goto bK
dS:
	en = m.T0[jV].(func(*base.Module, int32, int32, int32) int32)(m, ch, dq, jS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = en
	if en == 0 {
		co = ac
		cp = N
		cq = ad
		cr = ae
		cs = bw
		goto v
	}
	sr = *(*int32)(unsafe.Add(a, uint32(en)+4))
	ci = en
	jX = sr
	goto dU
dV:
	eo = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < jY {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = jY + 1
eE:
	jZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jZ {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = jZ + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eo
	j0 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j0 {
		goto cb
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j1
	if j1 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cb:
	dr = eo
	cL = gc
	j2 = b + 48
	j3 = 1
	goto dW
dX:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = N
	sv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sv
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ep == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kd = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < kd {
		goto aG
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = ke
	if ke != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	sw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = sw
	goto a
dF:
	kj = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kj {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = kj + 1
eG:
	gm = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < kk {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = kk + 1
eH:
	sz = m.Env.PyException_GetTraceback(m, cj)
	a = m.M
	aI = cj
	aJ = gm
	aK = sz
	goto dG
dH:
	gn = m.T0[kp].(func(*base.Module, int32, int32, int32) int32)(m, ck, km, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gn
	if gn != 0 {
		lc = gn
		goto bC
	}
	g = l1
	P = 129
	h = au
	i = aI
	j = av
	k = aw
	l = ax
	f = ay
	n = aJ
	o = aK
	goto b
dC:
	kw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kw {
		dO = gL
		dP = gO
		dQ = gK
		dR = gJ
		dS = gN
		dT = gM
		dU = gP
		dV = gQ
		goto q
	}
	kx = kw + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = kx
	hF = l2
	hG = kx
	eT = gL
	eU = gO
	eV = gK
	eW = gJ
	eX = gN
	eY = gM
	eZ = gP
	e0 = gQ
	goto bg
bF:
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1836(m, cl, s1, s2, s3)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1608(m, s4)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn1608(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1608(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	g = cl
	P = 138
	h = bA
	i = bE
	j = by
	k = bx
	l = bz
	f = bC
	n = bB
	o = bD
	goto b
dy:
	sV = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[8])))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sW = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(sW)+72))
	if kH == 0 {
		goto eI
	}
	sX = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, gT, kG)
	a = m.M
	af = sX
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	kI = 138
	if af == 0 {
		g = l1
		P = kI
		h = bA
		i = bE
		j = by
		k = bx
		l = bz
		f = bC
		n = bB
		o = bD
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = kJ + 1
eK:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kK
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	du = m.Env.PyObject_VectorcallMethod(m, s0, b+48, int32(-2147483647), kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = du
	kL = *(*int32)(unsafe.Add(a, uint32(af)))
	if kL < 1073741824 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
aH:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kP
	if du == kP {
		g = l1
		P = kI
		h = bA
		i = bE
		j = by
		k = bx
		l = bz
		f = bC
		n = bB
		o = bD
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < kQ {
		goto cc
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = kR
	if kR != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cc:
	kS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kS
	if bB == kS {
		goto aI
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kT {
		goto aI
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kU
	if kU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	if bE == 0 {
		goto aJ
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < kV {
		goto aJ
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = kW
	if kW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aJ:
	if bD == 0 {
		Q = l0
		aE = l1
		y = b
		z = c
		al = bA
		am = by
		an = bx
		ao = bz
		S = bC
		goto h
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kX {
		Q = l0
		aE = l1
		y = b
		z = c
		al = bA
		am = by
		an = bx
		ao = bz
		S = bC
		goto h
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kY
	if kY == 0 {
		oZ = l0
		o0 = l1
		o1 = b
		o2 = c
		o3 = bA
		o4 = by
		o5 = bx
		o6 = bz
		o7 = bC
		o8 = bD
		goto a9
	}
	Q = l0
	aE = l1
	y = b
	z = c
	al = bA
	am = by
	an = bx
	ao = bz
	S = bC
	goto h
dz:
	sM = m.Env.PyObject_GetAttr(m, gR, ky)
	a = m.M
	az = sM
	goto dA
eI:
	sY = m.Env.PyObject_GetAttr(m, gT, kG)
	a = m.M
	af = sY
	goto eJ
eL:
	gU = kL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gU
	if gU == 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kN = gU
eN:
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kO
	if kO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto aH
eM:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kM {
		goto aH
	}
	kN = kM
	goto eN
dx:
	k2 = k1 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = k2
	fb = l0
	fc = l1
	hL = l2
	dZ = b
	fd = c
	hM = k2
	fe = g5
	ff = g3
	fg = g2
	fh = g4
	goto a5
du:
	k7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k7 {
		c9 = l0
		cF = b
		goto o
	}
	k8 = k7 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = k8
	fs = l0
	hQ = l2
	ft = b
	hR = k8
	goto aU
dn:
	eq = m.T0[li].(func(*base.Module, int32, int32, int32) int32)(m, ct, le, lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	if eq == 0 {
		dD = au
		dE = aI
		dF = av
		dG = aw
		dH = ax
		dI = ay
		dJ = aJ
		dK = aK
		goto u
	}
	tl = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	cu = eq
	lk = tl
	goto dp
dq:
	er = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	es = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ll {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ll + 1
eO:
	lm = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lm {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = lm + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = es
	ln = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ln {
		goto cd
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lo
	if lo != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cd:
	dw = es
	cP = er
	lp = b + 48
	lq = 1
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = lc
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av
	et = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if et == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	lA = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < lA {
		goto aK
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = lB
	if lB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	to = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = to
	goto a
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	lF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lF {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = lF + 1
eQ:
	hg = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hg
	lG = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < lG {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = lG + 1
eR:
	tr = m.Env.PyException_GetTraceback(m, cv)
	a = m.M
	lH = tr
	goto c6
bs:
	if 1073741823 < hw {
		goto ce
	}
	m0 = hw + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = m0
	if m0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m1 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < m1 {
		goto cf
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = m2
	if m2 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
cf:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	ue = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1608(m, ue)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eH
	uf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1608(m, uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eH
	ug = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn1608(m, ug)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eH
	uh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ak = uh
	a5 = aM
	a6 = aN
	a7 = aO
	a8 = aP
	a9 = aQ
	ba = aR
	bb = aS
	bc = aT
	goto r
eS:
	ud = *(*int32)(unsafe.Add(a, uint32(eG)))
	hv = eG
	hw = ud
	goto bs
w:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	if cw != 0 {
		hm = cw
		goto bt
	}
	dM = 0
	dN = 130
	goto s
eT:
	lY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if lW != 0 {
		goto eU
	}
	lZ = lY
eV:
	tG = m.Env.PyLong_FromLong(m, lZ+1)
	a = m.M
	cw = tG
	goto w
dc:
	tD = m.G35
	if lU != tD {
		goto eW
	}
	v9 = *(*float64)(unsafe.Add(a, uint32(O)+8))
	tE = m.Env.PyFloat_FromDouble(m, base.F64_add(v9, float64(1)))
	a = m.M
	cw = tE
	goto w
dd:
	lW = hl & 2
	lX = int32(uint32(hl) >> 3)
	if lX == 1 {
		goto eT
	}
	if lX != 2 {
		goto eX
	}
	v7 = int64(*(*uint32)(unsafe.Add(a, uint32(O)+16)))
	v8 = int64(*(*uint32)(unsafe.Add(a, uint32(O)+12)))
	qR = v7<<30 | v8
	if lW != 0 {
		goto eY
	}
	qS = qR
eZ:
	ty = m.Env.PyLong_FromLongLong(m, qS+1)
	a = m.M
	cw = ty
	goto w
eX:
	tz = m.G36
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+48))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.T0[tB].(func(*base.Module, int32, int32) int32)(m, O, cS)
	a = m.M
	cw = tC
	goto w
eY:
	qS = 0 - qR
	goto eZ
eW:
	tF = m.Env.PyNumber_Add(m, O, cS)
	a = m.M
	cw = tF
	goto w
eU:
	lZ = 0 - lY
	goto eV
de:
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 == 0 {
		goto e0
	}
	tJ = m.G11
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tL = m.Env.PyErr_GivenExceptionMatches(m, l8, tK)
	a = m.M
	if tL == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e0:
	l9 = Fn1636(m, hn)
	a = m.M
	if l9 == 0 {
		goto bq
	}
	aU = l9
	goto bv
df:
	ho = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < ma {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = ma + 1
e1:
	mb = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < mb {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = mb + 1
e2:
	mc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mc {
		goto cg
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = md
	if md != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cg:
	me = 2
	dy = ho
	cT = hp
	mf = b + 48
	goto dg
dh:
	mk = 0
	ml = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if ml < mk {
		cX = aA
		cY = mk
		hz = dz
		goto an
	}
	mm = ml
	goto di
ax:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ht
	if eE == 0 {
		goto aL
	}
	mH = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mH {
		goto aL
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mI
	if mI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mJ {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = mJ + 1
e3:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mK = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mK {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = mK + 1
e4:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mL
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cV
	cW = m.Env.PyObject_VectorcallMethod(m, t2, b+48, int32(-2147483647), mL)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mM {
		goto ch
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mN
	if mN != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ch:
	hu = 133
	if cW == 0 {
		dM = bF
		dN = hu
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t4
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t5
	t7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[27])))
	if cx == 0 {
		cX = bF
		cY = cW
		hz = hu
		goto an
	}
	mO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mO {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = mO + 1
e5:
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[28])))
	aW = m.Env.PyObject_VectorcallMethod(m, t9, b+48, int32(-2147483643), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	mP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mP {
		goto ci
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mQ
	if mQ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ci:
	mR = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < mR {
		goto cj
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = mS
	if mS != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
cj:
	mT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mT {
		goto ck
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mU
	if mU != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ck:
	if aW == 0 {
		dL = hu
		goto t
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mV = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if mV <= eF {
		goto cl
	}
	if eF <= mV>>1 {
		goto cl
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mW {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = mW + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = eF + 1
	ua = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(ua+eF<<2))) = aW
e7:
	mX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mX {
		goto cm
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = mY
	if mY != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	mZ = lN + 1
	eG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	uc = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if mZ < uc {
		lM = eG
		hj = hj + 4
		lN = mZ
		goto c9
	}
	goto eS
dj:
	mE = m.G5
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < mF {
		ht = mE
		goto ax
	}
	mG = m.G5
	*(*int32)(unsafe.Add(a, uint32(mG))) = mF + 1
	ht = mG
	goto ax
dk:
	mr = m.Env.PyErr_Occurred(m)
	a = m.M
	if mr == 0 {
		goto e8
	}
	tV = m.G11
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.Env.PyErr_GivenExceptionMatches(m, mr, tW)
	a = m.M
	if tX == 0 {
		dL = dz
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	ms = Fn1636(m, hq)
	a = m.M
	if ms == 0 {
		dL = dz
		goto t
	}
	aV = ms
	goto bz
dl:
	hr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < mt {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = mt + 1
e9:
	mu = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < mu {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = mu + 1
fa:
	mv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mv {
		goto cn
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mw
	if mw != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cn:
	dB = hr
	mx = 2
	cU = hs
	my = b + 48
	goto dm
cl:
	ub = m.Env.PyList_Append(m, dC, aW)
	a = m.M
	if ub != -1 {
		goto e7
	}
	dM = 0
	dN = 132
	goto s
c0:
	um = m.G1
	un = m.Env.Py_EnterRecursiveCall(m, um+19374)
	a = m.M
	if un != 0 {
		goto co
	}
	nj = m.T0[ni].(func(*base.Module, int32, int32, int32) int32)(m, c0, cZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if nj != 0 {
		bG = nj
		goto bm
	}
	uo = m.Env.PyErr_Occurred(m)
	a = m.M
	if uo != 0 {
		goto co
	}
	up = m.G1
	uq = m.G12
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	m.Env.PyErr_SetString(m, ur, up+55649)
	a = m.M
co:
	bG = 0
	goto bm
c1:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ns
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hC
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hA
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hB
	ut = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = uu
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ns
	uv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = uv
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	uw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = uw
	goto a
cY:
	uB = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	hD = uB
	goto cZ
cV:
	uI = m.G1
	uJ = m.Env.Py_EnterRecursiveCall(m, uI+19374)
	a = m.M
	if uJ != 0 {
		goto cp
	}
	nV = m.T0[nU].(func(*base.Module, int32, int32, int32) int32)(m, ak, nT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if nV != 0 {
		bP = nV
		goto bh
	}
	uK = m.Env.PyErr_Occurred(m)
	a = m.M
	if uK != 0 {
		goto cp
	}
	uL = m.G1
	uM = m.G12
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	m.Env.PyErr_SetString(m, uN, uL+55649)
	a = m.M
cp:
	bP = 0
	goto bh
cW:
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a7
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eS == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < n4 {
		goto aM
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = n5
	if n5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	uP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = uP
	goto a
cU:
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[29])))
	oe = m.Env.X_PyObject_GC_New(m, uT)
	a = m.M
	if oe != 0 {
		fu = oe
		goto aT
	}
	of = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < of {
		J = b
		K = L
		goto a
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = og
	if og != 0 {
		J = b
		K = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	J = b
	K = L
	goto a
cR:
	uZ = m.G1
	u0 = m.Env.Py_EnterRecursiveCall(m, uZ+19374)
	a = m.M
	if u0 != 0 {
		goto cq
	}
	op = m.T0[oo].(func(*base.Module, int32, int32, int32) int32)(m, f, c2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if op != 0 {
		hI = op
		goto bc
	}
	u1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if u1 != 0 {
		goto cq
	}
	u2 = m.G1
	u3 = m.G12
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	m.Env.PyErr_SetString(m, u4, u2+55649)
	a = m.M
cq:
	hI = 0
	goto bc
cS:
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u6
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u7
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = oy
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = oy
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = u9
	goto a
cP:
	ve = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	hJ = ve
	goto cQ
cM:
	vm = m.G1
	vn = m.Env.Py_EnterRecursiveCall(m, vm+19374)
	a = m.M
	if vn != 0 {
		goto cr
	}
	pb = m.T0[pa].(func(*base.Module, int32, int32, int32) int32)(m, S, o9, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if pb != 0 {
		cB = pb
		goto a6
	}
	vo = m.Env.PyErr_Occurred(m)
	a = m.M
	if vo != 0 {
		goto cr
	}
	vp = m.G1
	vq = m.G12
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	m.Env.PyErr_SetString(m, vr, vp+55649)
	a = m.M
cr:
	cB = 0
	goto a6
cN:
	*(*int64)(unsafe.Add(a, uint32(z)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = am
	fa = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fa == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	pi = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < pi {
		goto aN
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = pj
	if pj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = 8
	vt = *(*int32)(unsafe.Add(a, uint32(y)+108))
	J = y
	K = vt
	goto a
cK:
	vz = m.G1
	vA = m.Env.Py_EnterRecursiveCall(m, vz+19374)
	a = m.M
	if vA != 0 {
		goto cs
	}
	pw = m.T0[pv].(func(*base.Module, int32, int32, int32) int32)(m, ah, c5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if pw != 0 {
		cC = pw
		goto a1
	}
	vB = m.Env.PyErr_Occurred(m)
	a = m.M
	if vB != 0 {
		goto cs
	}
	vC = m.G1
	vD = m.G12
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	m.Env.PyErr_SetString(m, vE, vC+55649)
	a = m.M
cs:
	cC = 0
	goto a1
cL:
	vG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = vH
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(H)+72)) = pF
	*(*int32)(unsafe.Add(a, uint32(H)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = pF
	vI = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = vI
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = 9
	vJ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	J = d
	K = vJ
	goto a
cI:
	vO = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	hN = vO
	goto cJ
cF:
	vW = m.G1
	vX = m.Env.Py_EnterRecursiveCall(m, vW+19374)
	a = m.M
	if vX != 0 {
		goto ct
	}
	qk = m.T0[qj].(func(*base.Module, int32, int32, int32) int32)(m, T, qi, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if qk != 0 {
		cE = qk
		goto aV
	}
	vY = m.Env.PyErr_Occurred(m)
	a = m.M
	if vY != 0 {
		goto ct
	}
	vZ = m.G1
	v0 = m.G12
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	m.Env.PyErr_SetString(m, v1, vZ+55649)
	a = m.M
ct:
	cE = 0
	goto aV
cG:
	*(*int64)(unsafe.Add(a, uint32(cD)+44)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if fr == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	qt = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < qt {
		goto aO
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = qu
	if qu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = 10
	v3 = *(*int32)(unsafe.Add(a, uint32(I)+108))
	J = I
	K = v3
	goto a
}
func Fn6053(m *base.Module, l0 int32) int32 {
	a := m.M
	var nI, b, nJ, e2, nK, nL, nM, e3, e4, c4, dI, e5, e6, e7, e8, e9 int32
	var fa, dJ, nN, nO, nP, nQ, dK, fb, dL, fc, nR, fd, dM, nS, fe, nT int32
	var ff, fg, fh, fi, fj, fk, fl, dN, H, cs, fm, fn, dO, nU, nV, bG int32
	var c5, a1, nW, nX, fo, fp, nY, fq, fr, dP, ct, nZ, n0, dQ, c6, dR int32
	var dS, c7, c8, dT, dU, c9, dV, n1, n2, fs, ft, da, n3, db, fu, fv int32
	var n4, fw, fx, dW, dc, fy, n5, fz, fA, dX, dY, fB, fC, fD, fE, fF int32
	var dZ, dd, de, n6, n7, n8, fG, n9, fH, oa, fI, ob, fJ, oc, od, fK int32
	var cu, fL, fM, fN, fO, oe, of, fP, og, oh, d0, oi, fQ, fR, fS, fT int32
	var fU, oj, ok, ol, d1, om, on, oo, op, d2, oq, or, fV, os, ot, ay int32
	var d3, ou, ov, ow, ox, oy, oz, oA, oB, a2, cv, oC, oD, bH, fW, oE int32
	var oF, oG, fX, fY, d4, oH, oI, d5, oJ, am, fZ, f0, df, f1, bI, f2 int32
	var oK, oL, oM, f3, f4, bJ, f5, oN, oO, oP, f6, f7, f8, f9, d6, oQ int32
	var oR, d7, oS, an, ga, gb, dg, gc, bK, gd, oT, oU, oV, ge, gf, bL int32
	var gg, oW, oX, oY, gh, gi, gj, gk, gl, oZ, d8, o0, a3, gm, o1, gn int32
	var bM, gp, o2, o3, o4, gq, gr, gs, gt, gu, o5, d9, o6, a4, gv, o7 int32
	var gw, bN, gx, o8, o9, pa, gy, gz, gA, gB, a5, pb, pc, pd, pe, pf int32
	var pg, ph, gC, bO, bP, pi, pj, pk, pl, pm, pn, ea, gD, bQ, po, pp int32
	var pq, gE, gF, gG, gH, gI, pr, ps, aS, pt, gJ, pu, gK, pv, pw, a6 int32
	var gL, gM, eb, px, py, pz, gN, gO, gP, gQ, pA, ec, pB, a7, pC, gR int32
	var bR, gS, pD, pE, pF, gT, gU, gV, gW, gX, pG, ed, pH, a8, pI, gY int32
	var bS, gZ, pJ, pK, pL, g0, g1, g2, g3, g4, pM, pN, aT, pO, g5, pP int32
	var g6, pQ, pR, a9, g7, g8, ee, pS, pT, pU, g9, ha, hb, hc, ef, pV int32
	var ao, hd, he, dh, hf, bT, hg, pW, pX, pY, hh, hi, bU, hj, pZ, p0 int32
	var p1, hk, hl, hm, hn, ho, eg, p2, ap, hp, hq, di, hr, bV, hs, p3 int32
	var p4, p5, ht, hu, bW, hv, p6, p7, p8, hw, hx, hy, hz, hA, p9, qa int32
	var aq, qb, qc, qd, qe, hB, hC, hD, hE, hF, dj, qf, qg, qh, hG, qi int32
	var ar, hH, hI, dk, hJ, bX, hK, qj, qk, ql, hL, hM, bY, hN, qm, qn int32
	var qo, hO, hP, hQ, hR, qp, qq, bZ, eh, qr, hS, qs, ba, hT, b0, hU int32
	var hV, hW, hX, hY, cw, hZ, h0, qt, qu, qv, h1, h2, qw, qx, b1, ei int32
	var qy, qz, h3, qA, bb, h4, b2, h5, h6, h7, h8, h9, dl, ia, ib, qB int32
	var qC, qD, ic, id, ie, qE, qF, cx, ig, qG, qH, b3, ih, ii, ij, ik int32
	var qI, qJ, qK, il, im, J, in, dm, io, qL, qM, qN, ip, iq, qO, qP int32
	var qQ, ir, is, qR, qS, qT, ej, cy, qU, qV, qW, qX, az, qY, qZ, ek int32
	var it, cz, iu, iv, q0, q1, q2, iw, ix, as, iy, iz, q3, q4, q5, iA int32
	var iB, q6, q7, q8, iC, iD, q9, ra, rb, el, cA, rc, rd, re, rf, aA int32
	var rg, rh, em, iE, cB, iF, iG, ri, rj, rk, iH, iI, G, iJ, cC, iK int32
	var rl, rm, rn, iL, iM, ro, rp, rq, iN, iO, rr, rs, rt, iP, iQ, ru int32
	var rv, rw, en, cD, rx, ry, rz, rA, aU, rB, cE, eo, iR, rC, rD, rE int32
	var iS, iT, rF, rG, bc, rH, rI, b4, b5, iU, iV, iW, iX, F, cF, iY int32
	var iZ, i0, dn, j, i1, i2, i3, i4, k, i5, i6, ep, rJ, i, rK, rL int32
	var i7, i8, b6, eq, rM, rN, aB, af, i9, ja, rO, rP, rQ, jb, jc, rR int32
	var rS, rT, er, cG, rU, rV, rW, rX, bd, rY, cH, jd, be, je, jf, jg int32
	var jh, rZ, r0, r1, ji, r2, r3, jj, jk, jl, do, es, r4, r5, bf, aC int32
	var jm, jn, r6, r7, r8, jo, jp, r9, sa, sb, et, cI, sc, sd, se, sf int32
	var bg, sg, cJ, jq, bh, jr, js, jt, ju, sh, si, sj, jv, sk, sl, jw int32
	var jx, jy, ag, eu, jz, sm, sn, so, jA, sp, sq, sr, cK, jB, ss, st int32
	var su, sv, at, sw, sx, ev, jC, cL, sy, sz, sA, jD, sB, sC, jE, jF int32
	var jG, jH, jI, dp, sD, sE, bi, sF, jJ, jK, sG, sH, sI, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, d, cM, ew, sJ, sK, e, dq, dr, sL, jT, sM int32
	var sN, c, ex, aD, jU, jV, sO, sP, sQ, sR, sS, sT, jW, sU, sV, jX int32
	var jY, jZ, j0, ds, ah, j1, j2, sW, sX, sY, j3, j4, sZ, s0, s1, ey int32
	var cN, s2, s3, s4, s5, au, s6, s7, ez, j5, cO, s8, s9, ta, j6, tb int32
	var tc, j7, j8, j9, bj, eA, td, te, av, K, ka, tf, tg, th, ti, eB int32
	var tj, tk, tl, tm, V, kb, kc, tn, to, tp, kd, ke, tq, tr, ts, kf int32
	var kg, tt, tu, tv, kh, ki, tw, tx, ty, eC, cP, tz, tA, tB, tC, aV int32
	var tD, kj, kk, kl, km, kn, ko, kp, bk, kq, kr, ks, kt, tE, tF, tG int32
	var ku, tH, tI, kv, kw, kx, b7, eD, tJ, tK, aE, ai, eE, tL, tM, tN int32
	var tO, W, ky, kz, tP, tQ, tR, kA, kB, tS, tT, tU, kC, kD, tV, tW int32
	var tX, kE, kF, tY, tZ, t0, eF, cQ, t1, t2, t3, t4, aW, t5, kG, kH int32
	var kI, kJ, kK, kL, kM, bl, kN, kO, kP, kQ, t6, t7, t8, kR, t9, ua int32
	var kS, kT, kU, bm, eG, ub, uc, aw, L, kV, ud, ue, uf, ug, eH, uh int32
	var ui, uj, uk, N, kW, kX, ul, um, un, kY, kZ, uo, up, uq, k0, k1 int32
	var ur, us, ut, k2, k3, uu, uv, uw, eI, k4, ux, uy, uz, cR, uA, uB int32
	var uC, uD, aX, uE, k5, k6, k7, k8, k9, la, lb, bn, lc, ld, le, lf int32
	var uF, uG, uH, lg, uI, uJ, lh, li, lj, b8, eJ, uK, uL, aF, aj, eK int32
	var uM, uN, uO, uP, O, lk, ll, uQ, uR, uS, lm, ln, uT, uU, uV, lo int32
	var lp, uW, uX, uY, lq, lr, uZ, u0, u1, eL, ls, u2, u3, u4, cS, u5 int32
	var u6, u7, u8, aY, u9, lt, lu, lv, lw, lx, ly, lz, bo, lA, lB, lC int32
	var lD, va, vb, vc, lE, vd, ve, lF, lG, lH, bp, eM, vf, vg, ax, P int32
	var lI, vh, vi, vj, vk, eN, vl, vm, vn, vo, Q, lJ, lK, vp, vq, vr int32
	var lL, lM, vs, vt, vu, lN, lO, vv, vw, vx, lP, lQ, vy, vz, vA, eO int32
	var lR, vB, vC, vD, cT, vE, vF, vG, vH, aZ, vI, lS, lT, lU, lV, lW int32
	var lX, lY, bq, lZ, l1, l2, l3, vJ, vK, vL, l4, vM, vN, l5, l6, l7 int32
	var dt, eP, vO, vP, br, a0, l8, l9, vQ, vR, vS, cU, vT, vU, vV, vW int32
	var bs, vX, cV, ma, bt, mb, mc, md, me, vY, vZ, v0, mf, v1, v2, mg int32
	var mh, mi, du, eQ, v3, v4, bu, ak, mj, mk, v5, v6, v7, ml, mm, v8 int32
	var v9, wa, mn, mo, wb, wc, wd, eR, mp, we, wf, wg, cW, wh, wi, wj int32
	var wk, bv, wl, cX, mq, bw, mr, ms, mt, mu, wm, wn, wo, mv, wp, wq int32
	var mw, mx, my, mz, wr, ws, bx, cY, wt, mA, wu, wv, ww, mB, mC, mD int32
	var mE, mF, mG, mH, mI, b9, mJ, mK, wx, wy, wz, mL, mM, R, S, T int32
	var U, cZ, mN, mO, mP, mQ, ca, cb, cc, c0, dv, dw, dx, dy, mR, mS int32
	var mT, mU, mV, mW, c1, mX, mY, mZ, eS, aG, aH, aI, aJ, aK, aL, m0 int32
	var m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, aM, aN, aO int32
	var aP, aQ, ne, dz, B, C, D, E, eT, u, v, w, x, y, z, A int32
	var nf, eU, eV, eW, ng, c2, c3, r, s, t, nh, l, n, o, p, q int32
	var ni, nj, al, X, Y, I, Z, aa, ab, ac, ad, ae, nk, nl, cd, ce int32
	var cf, cg, ch, ci, cj, ck, nm, nn, cl, cm, cn, co, cp, cq, cr, dA int32
	var dB, dC, dD, dE, dF, dG, no, np, by, bz, bA, bB, bC, bD, bE, bF int32
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, wA, wB, wC, eX, eY int32
	var nB, nC, f, g, h, wD, nD, wE, wF, eZ, nE, dH, wG, nF, nG, wH int32
	var wI, wJ, wK, aR, wL, wM, nH, e0, e1 int32
	var wN, wO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nR, qY, rg, rB, rY, sg, sw, sF, s6, tD, t5, uE, u9, vI, vX, wl
	_ = wt
	nI = m.G0
	b = nI - 256
	m.G0 = b
	nJ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[30])))
	if e2 == 0 {
		goto bK
	}
	if e2 != l0 {
		goto bL
	}
	e0 = 0
	e1 = b
O:
	m.G0 = e1 + 256
	return e0
bK:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e3 + 1
bM:
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[30]))) = l0
	c4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[31]))) = c4
	dI = 0
	if c4 != 0 {
		goto bN
	}
	f = b
	g = dI
	h = 1
a:
	wD = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[30])))
	if nD == 0 {
		goto bO
	}
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[31])))
	if g^1|base.B2i32(wF == 0) != 0 {
		dH = nD
		goto bP
	}
	eZ = m.G1
	Fn6074(m, eZ+26196, h, eZ+1687)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[30])))
	if nE == 0 {
		aR = f
		goto k
	}
	dH = nE
bP:
	wG = m.G1
	*(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[30]))) = 0
	nF = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nF {
		aR = f
		goto k
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nG
	if nG != 0 {
		aR = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	aR = f
k:
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[30])))
	if wM != 0 {
		goto bQ
	}
	nH = -1
bR:
	e0 = nH
	e1 = aR
	goto O
bL:
	nK = m.G1
	nL = m.G6
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	m.Env.PyErr_SetString(m, nM, nK+119855)
	a = m.M
	e0 = -1
	e1 = b
	goto O
bN:
	e5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < e5 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = e5 + 1
bS:
	e6 = m.G1
	e7 = m.Env.PyImport_AddModuleRef(m, e6+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[32]))) = e7
	if e7 == 0 {
		f = b
		g = dI
		h = 1
		goto a
	}
	e8 = m.G1
	e9 = m.Env.PyImport_AddModuleRef(m, e8+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[33]))) = e9
	if e9 == 0 {
		f = b
		g = dI
		h = 1
		goto a
	}
	fa = 0
	dJ = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[30])))
	nO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[32])))
	nP = m.Env.PyObject_SetAttrString(m, nN, dJ+104650, nO)
	a = m.M
	if !(fa <= nP) {
		f = b
		g = fa
		h = 1
		goto a
	}
	nQ = m.G7
	dK = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if dK&-65536 == 51314688 {
		goto bT
	}
	fb = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dK) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dK)>>(uint(fb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dL + 26201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dL + 61061
	fc = b + 48
	nR = m.Env.PyOS_snprintf(m, fc, int32(200), dL+91543, b+fb)
	a = m.M
	fd = 1
	dM = 0
	nS = m.Env.PyErr_WarnEx(m, dM, fc, fd)
	a = m.M
	if nS < dM {
		f = b
		g = dM
		h = fd
		goto a
	}
bT:
	fe = 0
	nT = m.G1
	ff = m.Env.PyTuple_New(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[34]))) = ff
	if ff == 0 {
		f = b
		g = fe
		h = 1
		goto a
	}
	fg = 0
	fh = m.G1
	fi = m.Env.PyBytes_FromStringAndSize(m, fh+123923, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[35]))) = fi
	if fi == 0 {
		f = b
		g = fg
		h = 1
		goto a
	}
	fj = 0
	fk = m.G1
	fl = m.Env.PyUnicode_FromStringAndSize(m, fk+123923, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[36]))) = fl
	if fl == 0 {
		f = b
		g = fj
		h = 1
		goto a
	}
	dN = 0
	H = m.Env.PyBytes_FromStringAndSize(m, dN, int32(2495))
	a = m.M
	if H == dN {
		f = b
		g = dN
		h = 1
		goto a
	}
	cs = H + 16
	fm = 0
	fn = fm
	dO = fm
bU:
	nU = m.G1
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(nU+372560+dO))))
	bG = fn
	c5 = nV | 65280
	a1 = dO + 1
bV:
	if c5&1 == 0 {
		goto bW
	}
	nW = m.G1
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(nW+372560+a1))))
	*(*uint8)(unsafe.Add(a, uint32(cs+bG))) = uint8(nX)
	fo = 1
	c7 = bG + fo
	c8 = a1 + fo
bX:
	if 2495 <= uint32(c7) {
		goto bY
	}
	if c5&512 == 0 {
		fn = c7
		dO = c8
		goto bU
	}
	bG = c7
	c5 = int32(uint32(c5) >> 1)
	a1 = c8
	goto bV
bY:
	if c8 != 1745 {
		goto bZ
	}
	dT = 0
	dU = dT
	c9 = dT
	dV = dT
b0:
	n1 = m.G1
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(n1+371952+c9))))
	fs = n2 & 1023
	ft = 0
	da = m.Env.PyUnicode_DecodeUTF8(m, cs+dU, fs, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	if da == ft {
		db = da
		goto P
	}
	if uint32(dV) < 32 {
		db = da
		goto P
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	db = n3
P:
	if db != 0 {
		goto b1
	}
	fu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fu {
		goto Q
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fv
	if fv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	f = b
	g = 0
	h = 1
	goto a
bW:
	fp = a1 + 2
	nY = m.G1
	fq = nY + 372560 + a1
	fr = int32(*(*int8)(unsafe.Add(a, uint32(fq))))
	dP = fr & 255
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(fq+1))))
	if fr <= -1 {
		goto b2
	}
	dQ = fp
	c6 = ct
	dR = dP
R:
	dS = c6 + 3
	if dS == 0 {
		goto b3
	}
	base.MemoryCopy(m, cs+bG, cs+(bG-(dR+c6))+-3, dS)
b3:
	c7 = dS + bG
	c8 = dQ
	goto bX
b2:
	if !(base.I32_extend8_s(ct) < 0) {
		dQ = fp
		c6 = ct & 31
		dR = ct<<2&384 + dP
		goto R
	}
	nZ = m.G1
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(nZ+372560+a1+2))))
	dQ = a1 + 3
	c6 = n0
	dR = ct<<7&16256 + dP
	goto R
bZ:
	wA = m.G1
	wB = m.G6
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	m.Env.PyErr_SetString(m, wC, wA+89834)
	a = m.M
	eX = 1
	eY = 0
	nB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nB {
		f = b
		g = eY
		h = eX
		goto a
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nC
	if nC != 0 {
		f = b
		g = eY
		h = eX
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = b
	g = eY
	h = eX
	goto a
b4:
	dW = fw
	dc = -52
b5:
	fy = m.G1
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(fy+372496+dc+52))))
	fz = n5 & 127
	fA = m.Env.PyBytes_FromStringAndSize(m, cs+dW, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy+943716+dc+800))) = fA
	if fA != 0 {
		goto b6
	}
	dX = 1
	dY = 0
	fB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fB {
		f = b
		g = dY
		h = dX
		goto a
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fC
	if fC != 0 {
		f = b
		g = dY
		h = dX
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = b
	g = dY
	h = dX
	goto a
b1:
	n4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n4+943716+c9+204))) = db
	fw = dU + fs
	fx = dV + 1
	if fx != 136 {
		dU = fw
		c9 = c9 + 4
		dV = fx
		goto b0
	}
	goto b4
b7:
	fE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fE {
		goto S
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fF
	if fF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	dZ = 204
b8:
	dd = 1
	de = 0
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6+943716+dZ)))
	n8 = m.Env.PyObject_Hash(m, n7)
	a = m.M
	if n8 == -1 {
		f = b
		g = de
		h = dd
		goto a
	}
	fG = dZ + 4
	if fG != 800 {
		dZ = fG
		goto b8
	}
	n9 = m.G1
	fH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[37]))) = fH
	if fH == 0 {
		f = b
		g = de
		h = dd
		goto a
	}
	oa = m.G1
	fI = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[38]))) = fI
	if fI == 0 {
		f = b
		g = de
		h = dd
		goto a
	}
	ob = m.G1
	fJ = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[39]))) = fJ
	if fJ == 0 {
		f = b
		g = de
		h = dd
		goto a
	}
	oc = m.Env.PyErr_Occurred(m)
	a = m.M
	if oc != 0 {
		goto f
	}
	od = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = od
	fK = 1
	cu = m.Env.PyTuple_Pack(m, fK, b)
	a = m.M
	if cu == 0 {
		goto b9
	}
	fL = m.G1
	fM = Fn6054(m, 0, fL+755264, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[40]))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fN {
		fP = fM
		goto ca
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fO
	if fO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cb:
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[40])))
	fP = of
ca:
	if fP != 0 {
		goto T
	}
b9:
	og = m.Env.PyErr_Occurred(m)
	a = m.M
	if og == 0 {
		goto T
	}
	f = b
	g = fK
	h = 1
	goto a
b6:
	fD = dc + 4
	if fD != 0 {
		dW = dW + fz
		dc = fD
		goto b5
	}
	goto b7
f:
	nA = 1
	f = b
	g = nA
	h = nA
	goto a
T:
	oh = m.Env.PyErr_Occurred(m)
	a = m.M
	if oh != 0 {
		goto f
	}
	d0 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[40])))
	fQ = 0
	fR = Fn6054(m, oi, d0+755352, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[41]))) = fR
	if fR == fQ {
		goto cc
	}
	fS = m.G1
	fT = 0
	fU = Fn6054(m, fT, fS+755372, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[42]))) = fU
	if fU != 0 {
		goto cd
	}
cc:
	oj = m.Env.PyErr_Occurred(m)
	a = m.M
	if oj != 0 {
		goto f
	}
cd:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[43])))
	if ol == 0 {
		goto ce
	}
	d1 = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[30])))
	on = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[44])))
	oo = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[45])))
	op = m.Env.PyObject_SetAttr(m, om, on, oo)
	a = m.M
	if op < 0 {
		goto f
	}
ce:
	d2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if d2 == 0 {
		goto f
	}
	oq = m.G1
	or = m.Env.PyDict_GetItemString(m, d2, oq+26201)
	a = m.M
	if or != 0 {
		goto cf
	}
	fV = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[30])))
	ot = m.Env.PyDict_SetItemString(m, d2, fV+26201, os)
	a = m.M
	if ot < 0 {
		goto f
	}
cf:
	ay = m.G1
	d3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[46]))) = d3
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[47]))) = d3
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[48]))) = d3
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[49]))) = ay + 944452
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[50]))) = ay + 944376
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[51]))) = ay + 944344
	ou = Fn6055(m)
	a = m.M
	if ou < 0 {
		goto f
	}
	ov = Fn6056(m)
	a = m.M
	if ov < 0 {
		goto f
	}
	ow = Fn6057(m)
	a = m.M
	if ow < 0 {
		goto f
	}
	ox = Fn6058(m)
	a = m.M
	if ox < 0 {
		goto f
	}
	oy = Fn6059(m)
	a = m.M
	if oy < 0 {
		goto f
	}
	oz = Fn6060(m)
	a = m.M
	if oz < 0 {
		goto f
	}
	oA = Fn6061(m)
	a = m.M
	if oA < 0 {
		goto f
	}
	oB = Fn6062(m)
	a = m.M
	if oB < 0 {
		goto f
	}
	a2 = 1
	cv = 0
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[52])))
	bH = Fn6063(m, oD, cv, cv, cv, cv)
	a = m.M
	if bH == 0 {
		f = b
		g = a2
		h = 3
		goto a
	}
	fW = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[31])))
	oF = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[52])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, bH)
	a = m.M
	if 0 <= oG {
		goto cg
	}
	r = bH
	s = 3
	t = cv
c:
	nh = 0
	l = r
	n = s
	o = nh
	p = nh
	q = t
b:
	ni = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ni {
		goto U
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nj
	if nj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	al = 0
	if p == al {
		cd = al
		ce = n
		cf = o
		cg = al
		ch = q
		ci = al
		cj = al
		ck = al
		goto V
	}
	X = n
	Y = o
	I = p
	Z = q
	aa = al
	ab = al
	ac = al
	ad = al
	ae = al
h:
	nk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nk {
		goto W
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nl
	if nl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	cd = ab
	ce = X
	cf = Y
	cg = ad
	ch = Z
	ci = ae
	cj = ac
	ck = aa
V:
	if cf == 0 {
		cl = cd
		cm = ce
		cn = cg
		co = ch
		cp = ci
		cq = cj
		cr = ck
		goto u
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < nm {
		cl = cd
		cm = ce
		cn = cg
		co = ch
		cp = ci
		cq = cj
		cr = ck
		goto u
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = nn
	if nn != 0 {
		cl = cd
		cm = ce
		cn = cg
		co = ch
		cp = ci
		cq = cj
		cr = ck
		goto u
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	cl = cd
	cm = ce
	cn = cg
	co = ch
	cp = ci
	cq = cj
	cr = ck
u:
	if co == 0 {
		by = cl
		bz = b
		bA = a2
		bB = cm
		bC = cn
		bD = cp
		bE = cq
		bF = cr
		goto y
	}
	dA = cl
	dB = cm
	dC = cn
	dD = co
	dE = cp
	dF = cq
	dG = cr
ch:
	no = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < no {
		by = dA
		bz = b
		bA = a2
		bB = dB
		bC = dC
		bD = dE
		bE = dF
		bF = dG
		goto y
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = np
	if np != 0 {
		by = dA
		bz = b
		bA = a2
		bB = dB
		bC = dC
		bD = dE
		bE = dF
		bF = dG
		goto y
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	by = dA
	bz = b
	bA = a2
	bB = dB
	bC = dC
	bD = dE
	bE = dF
	bF = dG
y:
	if bF == 0 {
		goto z
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nq {
		goto z
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nr
	if nr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
z:
	if by == 0 {
		goto A
	}
	ns = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ns {
		goto A
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = nt
	if nt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
A:
	if bE == 0 {
		goto B
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nu {
		goto B
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nv
	if nv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
B:
	if bC == 0 {
		goto C
	}
	nw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nw {
		goto C
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = nx
	if nx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
C:
	if bD == 0 {
		f = bz
		g = bA
		h = bB
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ny {
		f = bz
		g = bA
		h = bB
		goto a
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = nz
	if nz != 0 {
		f = bz
		g = bA
		h = bB
		goto a
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	f = bz
	g = bA
	h = bB
	goto a
cg:
	fX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fX {
		goto X
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fY
	if fY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	d4 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oI
	d5 = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[55])))
	am = Fn6063(m, oJ, b+48, 2, d5, d5)
	a = m.M
	if am == 0 {
		f = b
		g = a2
		h = 4
		goto a
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[54])))
	df = 4
	f1 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[53])))
	bI = Fn6064(m, am, f1)
	a = m.M
	if bI == 0 {
		r = am
		s = df
		t = d5
		goto c
	}
	f2 = 0
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[31])))
	oM = m.Env.PyDict_SetItem(m, oL, f1, bI)
	a = m.M
	if oM < f2 {
		R = am
		S = df
		T = bI
		U = f2
		goto g
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f3 {
		goto Y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f4
	if f4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
Y:
	bJ = Fn6064(m, am, f0)
	a = m.M
	if bJ == 0 {
		c2 = am
		c3 = df
		goto o
	}
	f5 = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[31])))
	oP = m.Env.PyDict_SetItem(m, oO, f0, bJ)
	a = m.M
	if oP < f5 {
		R = am
		S = df
		T = bJ
		U = f5
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < f6 {
		goto Z
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f7
	if f7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Z:
	f8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f8 {
		goto aa
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f9
	if f9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	d6 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oR
	d7 = 0
	oS = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[58])))
	an = Fn6063(m, oS, b+48, 2, d7, d7)
	a = m.M
	if an != 0 {
		goto ci
	}
	f = b
	g = a2
	h = 5
	goto a
o:
	r = c2
	s = c3
	t = 0
	goto c
D:
	ng = 0
	l = eU
	n = eV
	o = eW
	p = ng
	q = ng
	goto b
d:
	nf = 0
	X = u
	Y = v
	I = w
	Z = x
	aa = y
	ab = z
	ac = A
	ad = nf
	ae = nf
	goto h
e:
	eT = 0
	u = B
	v = C
	w = D
	x = E
	y = eT
	z = eT
	A = eT
	goto d
v:
	B = 42
	C = dz
	D = as
	E = 0
	goto e
i:
	ne = 0
	u = aM
	v = aN
	w = aO
	x = aP
	y = aQ
	z = ne
	A = ne
	goto d
ab:
	u = m8
	v = m9
	w = na
	x = nb
	y = nc
	z = nd
	A = 0
	goto d
ac:
	m7 = 0
	X = m0
	Y = m1
	I = m2
	Z = m3
	aa = m4
	ab = m5
	ac = m7
	ad = m6
	ae = m7
	goto h
j:
	m0 = aG
	m1 = aH
	m2 = aI
	m3 = aJ
	m4 = aK
	m5 = 0
	m6 = aL
	goto ac
E:
	m0 = do
	m1 = i
	m2 = j
	m3 = k
	m4 = aC
	m5 = eS
	m6 = bf
	goto ac
ad:
	u = mX
	v = c
	w = d
	x = e
	y = mY
	z = 0
	A = mZ
	goto d
p:
	X = bj
	Y = c
	I = d
	Z = e
	aa = V
	ab = K
	ac = av
	ad = c1
	ae = 0
	goto h
ae:
	mW = 0
	X = mS
	Y = c
	I = d
	Z = e
	aa = mT
	ab = mU
	ac = mW
	ad = mW
	ae = mV
	goto h
w:
	mR = 0
	X = dv
	Y = c
	I = d
	Z = e
	aa = dw
	ab = mR
	ac = mR
	ad = dx
	ae = dy
	goto h
q:
	X = b7
	Y = c
	I = d
	Z = e
	aa = W
	ab = c0
	ac = 0
	ad = ai
	ae = aE
	goto h
l:
	X = bm
	Y = c
	I = d
	Z = e
	aa = N
	ab = aw
	ac = L
	ad = cc
	ae = 0
	goto h
m:
	X = b8
	Y = c
	I = d
	Z = e
	aa = O
	ab = cb
	ac = 0
	ad = aF
	ae = aj
	goto h
n:
	X = bp
	Y = c
	I = d
	Z = e
	aa = Q
	ab = P
	ac = ax
	ad = ca
	ae = 0
	goto h
af:
	mQ = 0
	u = mO
	v = c
	w = d
	x = e
	y = mQ
	z = mP
	A = mQ
	goto d
ag:
	mN = 0
	X = dt
	Y = c
	I = d
	Z = e
	aa = mN
	ab = l8
	ac = mN
	ad = a0
	ae = br
	goto h
r:
	u = du
	v = c
	w = d
	x = e
	y = bu
	z = cZ
	A = ak
	goto d
g:
	l = R
	n = S
	o = 0
	p = T
	q = U
	goto b
ci:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[57])))
	dg = 5
	gc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[56])))
	bK = Fn6064(m, an, gc)
	a = m.M
	if bK == 0 {
		r = an
		s = dg
		t = d7
		goto c
	}
	gd = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[31])))
	oV = m.Env.PyDict_SetItem(m, oU, gc, bK)
	a = m.M
	if oV < gd {
		R = an
		S = dg
		T = bK
		U = gd
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ge {
		goto ah
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gf
	if gf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ah:
	bL = Fn6064(m, an, gb)
	a = m.M
	if bL == 0 {
		c2 = an
		c3 = dg
		goto o
	}
	gg = 0
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[31])))
	oY = m.Env.PyDict_SetItem(m, oX, gb, bL)
	a = m.M
	if oY < gg {
		R = an
		S = dg
		T = bL
		U = gg
		goto g
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gh {
		goto ai
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gi
	if gi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ai:
	gj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gj {
		goto aj
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gk
	if gk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	gl = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oZ
	d8 = 0
	o0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[60])))
	a3 = Fn6063(m, o0, b+48, 1, d8, d8)
	a = m.M
	if a3 == 0 {
		f = b
		g = 1
		h = 6
		goto a
	}
	gm = 6
	o1 = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[59])))
	bM = Fn6064(m, a3, gn)
	a = m.M
	if bM == 0 {
		r = a3
		s = gm
		t = d8
		goto c
	}
	gp = 0
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[31])))
	o4 = m.Env.PyDict_SetItem(m, o3, gn, bM)
	a = m.M
	if o4 < gp {
		R = a3
		S = gm
		T = bM
		U = gp
		goto g
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gq {
		goto ak
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gr
	if gr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ak:
	gs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gs {
		goto al
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gt
	if gt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
al:
	gu = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o5
	d9 = 0
	o6 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[62])))
	a4 = Fn6063(m, o6, b+48, 1, d9, d9)
	a = m.M
	if a4 == 0 {
		f = b
		g = 1
		h = 7
		goto a
	}
	gv = 7
	o7 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[61])))
	bN = Fn6064(m, a4, gw)
	a = m.M
	if bN == 0 {
		r = a4
		s = gv
		t = d9
		goto c
	}
	gx = 0
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[31])))
	pa = m.Env.PyDict_SetItem(m, o9, gw, bN)
	a = m.M
	if pa < gx {
		R = a4
		S = gv
		T = bN
		U = gx
		goto g
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gy {
		goto am
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gz
	if gz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
am:
	gA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gA {
		goto an
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gB
	if gB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
an:
	a5 = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pg
	ph = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[69])))
	gC = 0
	bO = Fn6063(m, ph, b+48, 6, gC, gC)
	a = m.M
	if bO == 0 {
		f = b
		g = 1
		h = 8
		goto a
	}
	bP = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pn
	ea = 0
cj:
	gD = *(*int32)(unsafe.Add(a, uint32(b+48+ea)))
	bQ = Fn6064(m, bO, gD)
	a = m.M
	if bQ == 0 {
		goto ao
	}
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[31])))
	pq = m.Env.PyDict_SetItem(m, pp, gD, bQ)
	a = m.M
	if pq < 0 {
		goto ao
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gE {
		goto ap
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gF
	if gF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ap:
	gG = ea + 4
	if gG != 24 {
		ea = gG
		goto cj
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gH {
		goto aq
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gI
	if gI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aq:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[52])))
	aS = Fn6065(m, ps)
	a = m.M
	if aS != 0 {
		goto ck
	}
	f = b
	g = 1
	h = 10
	goto a
ar:
	hE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hE {
		goto as
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hF
	if hF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	if hD == 0 {
		goto x
	}
	dj = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[72])))
	hG = 2
	qi = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[73])))
	ar = Fn6063(m, qh, b+48, hG, qi, hG)
	a = m.M
	if ar != 0 {
		goto cl
	}
	f = b
	g = 1
	h = 21
	goto a
ao:
	R = bO
	S = 8
	T = bQ
	U = 0
	goto g
ck:
	pt = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[74])))
	pu = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if gK == 0 {
		goto cm
	}
	pv = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, aS, gJ)
	a = m.M
	a6 = pv
cn:
	if a6 != 0 {
		goto co
	}
	r = aS
	s = 10
	t = 0
	goto c
cm:
	pw = m.Env.PyObject_GetAttr(m, aS, gJ)
	a = m.M
	a6 = pw
	goto cn
co:
	gL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gL {
		goto at
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gM
	if gM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
at:
	eb = 0
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[75])))
	pz = m.Env.PyObject_RichCompare(m, a6, py, int32(5))
	a = m.M
	gN = Fn6066(m, pz)
	a = m.M
	if !(eb <= gN) {
		B = 10
		C = eb
		D = a6
		E = 0
		goto e
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gO {
		goto au
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gP
	if gP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
au:
	if gN == 0 {
		goto cp
	}
	gQ = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pA
	ec = 0
	pB = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[69])))
	a7 = Fn6063(m, pB, b+48, 1, ec, ec)
	a = m.M
	if a7 != 0 {
		goto cq
	}
	f = b
	g = 1
	h = 11
	goto a
s:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[52])))
	aT = Fn6065(m, pN)
	a = m.M
	if aT != 0 {
		goto cr
	}
	f = b
	g = 1
	h = 15
	goto a
av:
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
	goto s
cp:
	gX = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pG
	ed = 0
	pH = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[77])))
	a8 = Fn6063(m, pH, b+48, 1, ed, ed)
	a = m.M
	if a8 != 0 {
		goto cs
	}
	f = b
	g = 1
	h = 13
	goto a
cq:
	pC = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[76])))
	bR = Fn6064(m, a7, gR)
	a = m.M
	if bR == 0 {
		B = 11
		C = 0
		D = a7
		E = ec
		goto e
	}
	gS = 0
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[31])))
	pF = m.Env.PyDict_SetItem(m, pE, gR, bR)
	a = m.M
	if !(gS <= pF) {
		R = bR
		S = 11
		T = a7
		U = gS
		goto g
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gT {
		goto aw
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gU
	if gU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aw:
	gV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gV {
		goto s
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gW
	if gW == 0 {
		g4 = a7
		goto av
	}
	goto s
cs:
	pI = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[76])))
	bS = Fn6064(m, a8, gY)
	a = m.M
	if bS == 0 {
		B = 13
		C = 0
		D = a8
		E = ed
		goto e
	}
	gZ = 0
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[31])))
	pL = m.Env.PyDict_SetItem(m, pK, gY, bS)
	a = m.M
	if !(gZ <= pL) {
		R = bS
		S = 13
		T = a8
		U = gZ
		goto g
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < g0 {
		goto ax
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g1
	if g1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ax:
	g2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g2 {
		goto s
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = g3
	if g3 != 0 {
		goto s
	}
	g4 = a8
	goto av
cr:
	pO = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[74])))
	pP = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(pP)+72))
	if g6 == 0 {
		goto ct
	}
	pQ = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, aT, g5)
	a = m.M
	a9 = pQ
cu:
	if a9 != 0 {
		goto cv
	}
	B = 15
	C = eb
	D = aT
	E = 0
	goto e
ct:
	pR = m.Env.PyObject_GetAttr(m, aT, g5)
	a = m.M
	a9 = pR
	goto cu
cv:
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g7 {
		goto ay
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g8
	if g8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	ee = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[78])))
	pU = m.Env.PyObject_RichCompare(m, a9, pT, int32(5))
	a = m.M
	g9 = Fn6066(m, pU)
	a = m.M
	if !(ee <= g9) {
		r = a9
		s = 15
		t = ee
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ha {
		goto az
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hb
	if hb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
az:
	if g9 == 0 {
		goto cw
	}
	hc = m.G1
	wN = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wN
	ef = 0
	pV = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[69])))
	ao = Fn6063(m, pV, b+48, 2, ef, ef)
	a = m.M
	if ao != 0 {
		goto cx
	}
	f = b
	g = 1
	h = 16
	goto a
t:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[63])))
	aq = Fn6065(m, qa)
	a = m.M
	if aq != 0 {
		goto cy
	}
	f = b
	g = 1
	h = 20
	goto a
aA:
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
	goto t
cw:
	ho = m.G1
	wO = *(*int64)(unsafe.Add(a, uint32(ho)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wO
	eg = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[77])))
	ap = Fn6063(m, p2, b+48, 2, eg, eg)
	a = m.M
	if ap != 0 {
		goto cz
	}
	f = b
	g = 1
	h = 18
	goto a
cx:
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[80])))
	dh = 16
	hf = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[79])))
	bT = Fn6064(m, ao, hf)
	a = m.M
	if bT == 0 {
		eU = ao
		eV = dh
		eW = ef
		goto D
	}
	hg = 0
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[31])))
	pY = m.Env.PyDict_SetItem(m, pX, hf, bT)
	a = m.M
	if !(hg <= pY) {
		l = ao
		n = dh
		o = hg
		p = bT
		q = 0
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hh {
		goto aB
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hi
	if hi != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aB:
	bU = Fn6064(m, ao, he)
	a = m.M
	if bU == 0 {
		c2 = ao
		c3 = dh
		goto o
	}
	hj = 0
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[31])))
	p1 = m.Env.PyDict_SetItem(m, p0, he, bU)
	a = m.M
	if !(hj <= p1) {
		l = ao
		n = dh
		o = hj
		p = bU
		q = 0
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hk {
		goto aC
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hl
	if hl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aC:
	hm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hm {
		goto t
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hn
	if hn == 0 {
		hA = ao
		goto aA
	}
	goto t
cz:
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[80])))
	di = 18
	hr = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[79])))
	bV = Fn6064(m, ap, hr)
	a = m.M
	if bV == 0 {
		eU = ap
		eV = di
		eW = eg
		goto D
	}
	hs = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[31])))
	p5 = m.Env.PyDict_SetItem(m, p4, hr, bV)
	a = m.M
	if !(hs <= p5) {
		l = ap
		n = di
		o = hs
		p = bV
		q = 0
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ht {
		goto aD
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hu
	if hu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aD:
	bW = Fn6064(m, ap, hq)
	a = m.M
	if bW == 0 {
		c2 = ap
		c3 = di
		goto o
	}
	hv = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[31])))
	p8 = m.Env.PyDict_SetItem(m, p7, hq, bW)
	a = m.M
	if !(hv <= p8) {
		l = ap
		n = di
		o = hv
		p = bW
		q = 0
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hw {
		goto aE
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hx
	if hx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aE:
	hy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hy {
		goto t
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hz
	if hz != 0 {
		goto t
	}
	hA = ap
	goto aA
cy:
	qb = m.G31
	if aq == qb {
		goto aF
	}
	qc = m.G30
	if aq == qc {
		goto aF
	}
	qd = m.G5
	if aq != qd {
		goto cA
	}
aF:
	qe = m.G31
	hD = base.B2i32(aq == qe)
	goto ar
cA:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if hB <= hC {
		hD = hC
		goto ar
	}
	eU = aq
	eV = 20
	eW = hB
	goto D
x:
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[76])))
	bZ = Fn6065(m, qq)
	a = m.M
	if bZ != 0 {
		goto cB
	}
	f = b
	g = 1
	h = 23
	goto a
cl:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[71])))
	dk = 21
	hJ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[70])))
	bX = Fn6064(m, ar, hJ)
	a = m.M
	if bX == 0 {
		r = ar
		s = dk
		t = ee
		goto c
	}
	hK = 0
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[31])))
	ql = m.Env.PyDict_SetItem(m, qk, hJ, bX)
	a = m.M
	if ql < hK {
		R = ar
		S = dk
		T = bX
		U = hK
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hL {
		goto aG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hM
	if hM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aG:
	bY = Fn6064(m, ar, hI)
	a = m.M
	if bY == 0 {
		c2 = ar
		c3 = dk
		goto o
	}
	hN = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[31])))
	qo = m.Env.PyDict_SetItem(m, qn, hI, bY)
	a = m.M
	if qo < hN {
		R = ar
		S = dk
		T = bY
		U = hN
		goto g
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hO {
		goto aH
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hP
	if hP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aH:
	hQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hQ {
		goto x
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hR
	if hR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto x
cB:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eh
	qr = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qr
	hS = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qs
	ba = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[82])))
	if ba == eh {
		hY = bZ
		goto cC
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hT {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hT + 1
cD:
	b0 = m.Env.PyObject_Vectorcall(m, bZ, b+52, int32(-2147483647), ba)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hU {
		goto aI
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hV
	if hV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aI:
	hW = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hW {
		goto aJ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hX
	if hX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aJ:
	if b0 != 0 {
		goto cE
	}
	hY = 0
cC:
	cw = 0
	cd = cw
	ce = 23
	cf = hY
	cg = cw
	ch = eh
	ci = cw
	cj = cw
	ck = cw
	goto V
cE:
	hZ = 0
	h0 = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[31])))
	qu = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[81])))
	qv = m.Env.PyDict_SetItem(m, qt, qu, b0)
	a = m.M
	if !(hZ <= qv) {
		r = b0
		s = 23
		t = hZ
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h1 {
		goto aK
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2
	if h2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aK:
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[76])))
	b1 = Fn6065(m, qx)
	a = m.M
	if b1 == 0 {
		f = b
		g = 1
		h = 24
		goto a
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ei
	qy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qy
	qz = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qz
	h3 = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qA
	bb = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[84])))
	if bb == ei {
		h9 = b1
		goto cF
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = h4 + 1
cG:
	b2 = m.Env.PyObject_Vectorcall(m, b1, b+48|4, int32(-2147483647), bb)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h5 {
		goto aL
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = h6
	if h6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aL:
	h7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h7 {
		goto aM
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = h8
	if h8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aM:
	if b2 != 0 {
		goto cH
	}
	h9 = 0
cF:
	dl = 0
	cl = dl
	cm = 24
	cn = dl
	co = h9
	cp = ei
	cq = dl
	cr = dl
	goto u
cH:
	ia = 0
	ib = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[31])))
	qC = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[83])))
	qD = m.Env.PyDict_SetItem(m, qB, qC, b2)
	a = m.M
	if !(ia <= qD) {
		r = b2
		s = 24
		t = ia
		goto c
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ic {
		goto aN
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = id
	if id != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aN:
	ie = 25
	qE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[79])))
	cx = Fn6065(m, qF)
	a = m.M
	if cx == 0 {
		f = b
		g = 1
		h = ie
		goto a
	}
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qH
	b3 = Fn6067(m, cx, b+52, -2147483647, ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ih {
		goto aO
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ii
	if ii != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aO:
	if b3 == 0 {
		f = b
		g = 1
		h = ie
		goto a
	}
	ij = 0
	ik = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[31])))
	qJ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[85])))
	qK = m.Env.PyDict_SetItem(m, qI, qJ, b3)
	a = m.M
	if !(ij <= qK) {
		r = b3
		s = 25
		t = ij
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < il {
		goto aP
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = im
	if im != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aP:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		f = b
		g = 1
		h = 28
		goto a
	}
	in = 0
	dm = 28
	io = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[86])))
	qM = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[87])))
	qN = m.Env.PyDict_SetItem(m, J, qL, qM)
	a = m.M
	if qN < in {
		r = J
		s = dm
		t = in
		goto c
	}
	ip = 0
	iq = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[88])))
	qP = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[89])))
	qQ = m.Env.PyDict_SetItem(m, J, qO, qP)
	a = m.M
	if qQ < ip {
		r = J
		s = dm
		t = ip
		goto c
	}
	ir = 0
	is = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[90])))
	qS = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[91])))
	qT = m.Env.PyDict_SetItem(m, J, qR, qS)
	a = m.M
	if qT < ir {
		r = J
		s = dm
		t = ir
		goto c
	}
	ej = 0
	cy = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92])))
	qV = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[93])))
	qW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[31])))
	qX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[94])))
	az = Fn6068(m, cy+755040, ej, qU, qV, qW, qX)
	a = m.M
	if az == ej {
		r = J
		s = dm
		t = ej
		goto c
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	qZ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = ek
	it = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < it {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = it + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = J
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cz {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cz + 1
	if cz == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	iu = 0
	iv = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[31])))
	q1 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[92])))
	q2 = m.Env.PyDict_SetItem(m, q0, q1, az)
	a = m.M
	if !(iu <= q2) {
		B = 28
		C = iu
		D = az
		E = 0
		goto e
	}
	iw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aQ:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		f = b
		g = 1
		h = 42
		goto a
	}
	iy = 0
	iz = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[96])))
	q4 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[56])))
	q5 = m.Env.PyDict_SetItem(m, as, q3, q4)
	a = m.M
	if q5 < iy {
		dz = iy
		goto v
	}
	iA = 0
	iB = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[88])))
	q7 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[89])))
	q8 = m.Env.PyDict_SetItem(m, as, q6, q7)
	a = m.M
	if q8 < iA {
		dz = iA
		goto v
	}
	iC = 0
	iD = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[90])))
	ra = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[91])))
	rb = m.Env.PyDict_SetItem(m, as, q9, ra)
	a = m.M
	if rb < iC {
		dz = iC
		goto v
	}
	el = 0
	cA = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[97])))
	rd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[93])))
	re = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[31])))
	rf = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[98])))
	aA = Fn6068(m, cA+755056, el, rc, rd, re, rf)
	a = m.M
	if aA == el {
		dz = el
		goto v
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	rh = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = em
	iE = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < iE {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = iE + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = as
	cB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cB {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cB + 1
	if cB == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cB
	if cB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	iF = 0
	iG = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[31])))
	rj = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[97])))
	rk = m.Env.PyDict_SetItem(m, ri, rj, aA)
	a = m.M
	if !(iF <= rk) {
		r = aA
		s = 42
		t = iF
		goto c
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iH {
		goto aR
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iI
	if iI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aR:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = b
		g = 1
		h = 51
		goto a
	}
	iJ = 0
	cC = 51
	iK = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[96])))
	rm = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[99])))
	rn = m.Env.PyDict_SetItem(m, G, rl, rm)
	a = m.M
	if rn < iJ {
		r = G
		s = cC
		t = iJ
		goto c
	}
	iL = 0
	iM = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[100])))
	rp = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[101])))
	rq = m.Env.PyDict_SetItem(m, G, ro, rp)
	a = m.M
	if rq < iL {
		r = G
		s = cC
		t = iL
		goto c
	}
	iN = 0
	iO = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[102])))
	rs = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[64])))
	rt = m.Env.PyDict_SetItem(m, G, rr, rs)
	a = m.M
	if rt < iN {
		r = G
		s = cC
		t = iN
		goto c
	}
	iP = 0
	iQ = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[90])))
	rv = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[103])))
	rw = m.Env.PyDict_SetItem(m, G, ru, rv)
	a = m.M
	if rw < iP {
		r = G
		s = cC
		t = iP
		goto c
	}
	en = 0
	cD = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[104])))
	ry = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[93])))
	rz = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[31])))
	rA = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[105])))
	aU = Fn6068(m, cD+755072, en, rx, ry, rz, rA)
	a = m.M
	if aU == en {
		r = G
		s = cC
		t = en
		goto c
	}
	rB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = G
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cE + 1
	if cE == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	eo = 0
	iR = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[31])))
	rD = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[104])))
	rE = m.Env.PyDict_SetItem(m, rC, rD, aU)
	a = m.M
	if !(eo <= rE) {
		B = 51
		C = eo
		D = aU
		E = 0
		goto e
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iS {
		goto aS
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iT
	if iT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aS:
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[66])))
	bc = Fn6065(m, rG)
	a = m.M
	if bc == 0 {
		f = b
		g = 1
		h = 74
		goto a
	}
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[83])))
	b4 = Fn6065(m, rI)
	a = m.M
	if b4 == 0 {
		B = 74
		C = eo
		D = bc
		E = 0
		goto e
	}
	b5 = Fn6069(m, bc, b4)
	a = m.M
	if b5 == 0 {
		R = b4
		S = 74
		T = bc
		U = 0
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iU {
		goto aT
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iV
	if iV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aT:
	iW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iW {
		goto aU
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iX
	if iX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		cF = 0
		dA = cF
		dB = 74
		dC = cF
		dD = b5
		dE = cF
		dF = cF
		dG = cF
		goto ch
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iY {
		goto aV
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iZ
	if iZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aV:
	i0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = i0 + 1
cK:
	dn = 74
	j = Fn6070(m, F)
	a = m.M
	if j == 0 {
		i1 = 0
		l = F
		n = dn
		o = i1
		p = i1
		q = F
		goto b
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i2 {
		goto aW
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i3
	if i3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	i4 = 0
	k = Fn6071(m, i4, j)
	a = m.M
	if k == 0 {
		l = F
		n = dn
		o = i4
		p = j
		q = 0
		goto b
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[106])))
	ep = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[93])))
	i = Fn6072(m, k, j, i6, i6, ep, rJ, ep)
	a = m.M
	if i == ep {
		R = F
		S = dn
		T = j
		U = k
		goto g
	}
	if j == F {
		goto cL
	}
	rK = m.G1
	rL = m.Env.PyDict_SetItemString(m, i, rK+104743, F)
	a = m.M
	if rL < 0 {
		l = F
		n = dn
		o = i
		p = j
		q = k
		goto b
	}
cL:
	i7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i7 {
		goto aX
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i8
	if i8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	b6 = 75
	eq = 0
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[68])))
	aB = Fn6065(m, rN)
	a = m.M
	if aB == eq {
		aM = b6
		aN = i
		aO = j
		aP = k
		aQ = eq
		goto i
	}
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		m8 = b6
		m9 = i
		na = j
		nb = k
		nc = eq
		nd = aB
		goto ab
	}
	i9 = 0
	ja = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[107])))
	rP = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[108])))
	rQ = m.Env.PyDict_SetItem(m, af, rO, rP)
	a = m.M
	if rQ < i9 {
		u = b6
		v = i
		w = j
		x = k
		y = i9
		z = aB
		A = af
		goto d
	}
	jb = 0
	jc = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[90])))
	rS = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[109])))
	rT = m.Env.PyDict_SetItem(m, af, rR, rS)
	a = m.M
	if rT < jb {
		u = b6
		v = i
		w = j
		x = k
		y = jb
		z = aB
		A = af
		goto d
	}
	er = 0
	cG = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[110])))
	rV = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[93])))
	rW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[31])))
	rX = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[111])))
	bd = Fn6068(m, cG+755088, er, rU, rV, rW, rX)
	a = m.M
	if bd == er {
		u = b6
		v = i
		w = j
		x = k
		y = er
		z = aB
		A = af
		goto d
	}
	rY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = af
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cH + 1
	if cH == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cH
	if cH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	be = Fn6067(m, aB, b+52, -2147483647, jd)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < je {
		goto aY
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jf
	if jf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aY:
	jg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jg {
		goto aZ
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jh
	if jh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if be == 0 {
		B = b6
		C = i
		D = j
		E = k
		goto e
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r0 = m.G9
	r1 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[112])))
	if rZ != r0 {
		goto cM
	}
	r2 = m.Env.PyDict_SetItem(m, i, ji, be)
	a = m.M
	jj = r2
cN:
	if 0 <= jj {
		goto cO
	}
	l = be
	n = 75
	o = i
	p = j
	q = k
	goto b
cM:
	r3 = m.Env.PyObject_SetItem(m, i, ji, be)
	a = m.M
	jj = r3
	goto cN
cO:
	jk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jk {
		goto a0
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jl
	if jl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a0:
	do = 78
	es = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[68])))
	bf = Fn6065(m, r5)
	a = m.M
	if bf == es {
		aM = do
		aN = i
		aO = j
		aP = k
		aQ = es
		goto i
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		aG = do
		aH = i
		aI = j
		aJ = k
		aK = es
		aL = bf
		goto j
	}
	jm = 0
	jn = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[113])))
	r7 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[83])))
	r8 = m.Env.PyDict_SetItem(m, aC, r6, r7)
	a = m.M
	if r8 < jm {
		eS = jm
		goto E
	}
	jo = 0
	jp = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[90])))
	sa = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[109])))
	sb = m.Env.PyDict_SetItem(m, aC, r9, sa)
	a = m.M
	if sb < jo {
		eS = jo
		goto E
	}
	et = 0
	cI = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[110])))
	sd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[93])))
	se = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[31])))
	sf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[114])))
	bg = Fn6068(m, cI+755104, et, sc, sd, se, sf)
	a = m.M
	if bg == et {
		eS = et
		goto E
	}
	sg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = aC
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cJ + 1
	if cJ == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cJ
	if cJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	bh = Fn6067(m, bf, b+52, -2147483647, jq)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jr {
		goto a1
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = js
	if js != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a1:
	jt = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jt {
		goto a2
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ju
	if ju != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a2:
	if bh == 0 {
		B = do
		C = i
		D = j
		E = k
		goto e
	}
	sh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	si = m.G9
	sj = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[112])))
	if sh != si {
		goto cP
	}
	sk = m.Env.PyDict_SetItem(m, i, jv, bh)
	a = m.M
	jw = sk
cQ:
	if 0 <= jw {
		goto cR
	}
	l = bh
	n = 78
	o = i
	p = j
	q = k
	goto b
cP:
	sl = m.Env.PyObject_SetItem(m, i, jv, bh)
	a = m.M
	jw = sl
	goto cQ
cR:
	jx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jx {
		goto a3
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jy
	if jy != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a3:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		B = 81
		C = i
		D = j
		E = k
		goto e
	}
	eu = 81
	jz = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[113])))
	sn = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[115])))
	so = m.Env.PyDict_SetItem(m, ag, sm, sn)
	a = m.M
	if so < 0 {
		l = ag
		n = eu
		o = i
		p = j
		q = k
		goto b
	}
	jA = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[90])))
	sq = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[109])))
	sr = m.Env.PyDict_SetItem(m, ag, sp, sq)
	a = m.M
	if sr < 0 {
		l = ag
		n = eu
		o = i
		p = j
		q = k
		goto b
	}
	cK = m.G1
	jB = 0
	ss = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[110])))
	st = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[93])))
	su = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[31])))
	sv = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[116])))
	at = Fn6068(m, cK+755120, jB, ss, st, su, sv)
	a = m.M
	if at == jB {
		l = ag
		n = eu
		o = i
		p = j
		q = k
		goto b
	}
	sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	sx = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = ev
	jC = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < jC {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = jC + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = ag
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL + 1
	if cL == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	sy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sz = m.G9
	sA = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[112])))
	if sy != sz {
		goto cT
	}
	sB = m.Env.PyDict_SetItem(m, i, jD, at)
	a = m.M
	jE = sB
cU:
	jF = 0
	if jF <= jE {
		goto cV
	}
	aG = 81
	aH = i
	aI = j
	aJ = k
	aK = jF
	aL = at
	goto j
cT:
	sC = m.Env.PyObject_SetItem(m, i, jD, at)
	a = m.M
	jE = sC
	goto cU
cV:
	jG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jG {
		goto a4
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jH
	if jH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a4:
	jI = 74
	dp = 0
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[106])))
	bi = Fn6073(m, k, sE, j, i, dp, dp)
	a = m.M
	if bi == dp {
		aM = jI
		aN = i
		aO = j
		aP = k
		aQ = dp
		goto i
	}
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	jJ = 0
	jK = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[31])))
	sH = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[106])))
	sI = m.Env.PyDict_SetItem(m, sG, sH, bi)
	a = m.M
	if sI < jJ {
		aG = jI
		aH = i
		aI = j
		aJ = k
		aK = jJ
		aL = bi
		goto j
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jL {
		goto a5
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jM
	if jM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a5:
	jN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jN {
		goto a6
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jO
	if jO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a6:
	jP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jP {
		goto a7
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jQ
	if jQ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a7:
	jR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jR {
		goto a8
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jS
	if jS != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a8:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		f = b
		g = 1
		h = 89
		goto a
	}
	cM = 89
	ew = 0
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[53])))
	e = Fn6065(m, sK)
	a = m.M
	if e == 0 {
		dq = 0
		u = cM
		v = dq
		w = d
		x = dq
		y = ew
		z = dq
		A = dq
		goto d
	}
	dr = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[34])))
	jT = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[117])))
	sM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[93])))
	sN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[118])))
	c = Fn6072(m, e, sL, jT, jT, d, sM, sN)
	a = m.M
	if c == 0 {
		ex = 0
		u = cM
		v = ex
		w = d
		x = e
		y = ew
		z = ex
		A = ex
		goto d
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		aM = cM
		aN = c
		aO = d
		aP = e
		aQ = ew
		goto i
	}
	jU = 0
	jV = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[119])))
	sP = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[70])))
	sQ = m.Env.PyDict_SetItem(m, aD, sO, sP)
	a = m.M
	if sQ < jU {
		aG = cM
		aH = c
		aI = d
		aJ = e
		aK = jU
		aL = aD
		goto j
	}
	sR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sS = m.G9
	sT = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[120])))
	if sR != sS {
		goto cW
	}
	sU = m.Env.PyDict_SetItem(m, c, jW, aD)
	a = m.M
	jX = sU
cX:
	jY = 0
	if jX < jY {
		aG = cM
		aH = c
		aI = d
		aJ = e
		aK = jY
		aL = aD
		goto j
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jZ {
		goto a9
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j0
	if j0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a9:
	ds = 105
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		B = ds
		C = c
		D = d
		E = e
		goto e
	}
	j1 = 0
	j2 = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[121])))
	sX = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[122])))
	sY = m.Env.PyDict_SetItem(m, ah, sW, sX)
	a = m.M
	if sY < j1 {
		aG = ds
		aH = c
		aI = d
		aJ = e
		aK = j1
		aL = ah
		goto j
	}
	j3 = 0
	j4 = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[90])))
	s0 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[109])))
	s1 = m.Env.PyDict_SetItem(m, ah, sZ, s0)
	a = m.M
	if s1 < j3 {
		aG = ds
		aH = c
		aI = d
		aJ = e
		aK = j3
		aL = ah
		goto j
	}
	ey = 0
	cN = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[123])))
	s3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[93])))
	s4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[31])))
	s5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[124])))
	au = Fn6068(m, cN+755136, ey, s2, s3, s4, s5)
	a = m.M
	if au == ey {
		aG = ds
		aH = c
		aI = d
		aJ = e
		aK = ey
		aL = ah
		goto j
	}
	s6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	s7 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(au)+64)) = ez
	j5 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < j5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = j5 + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = ah
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO + 1
	if cO == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s9 = m.G9
	ta = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[125])))
	if s8 != s9 {
		goto cZ
	}
	tb = m.Env.PyDict_SetItem(m, c, j6, au)
	a = m.M
	j7 = tb
c0:
	if 0 <= j7 {
		goto c1
	}
	l = au
	n = 105
	o = c
	p = d
	q = e
	goto b
cW:
	sV = m.Env.PyObject_SetItem(m, c, jW, aD)
	a = m.M
	jX = sV
	goto cX
cZ:
	tc = m.Env.PyObject_SetItem(m, c, j6, au)
	a = m.M
	j7 = tc
	goto c0
c1:
	j8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < j8 {
		goto ba
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = j9
	if j9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ba:
	bj = 118
	eA = 0
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[54])))
	av = Fn6065(m, te)
	a = m.M
	if av == eA {
		aM = bj
		aN = c
		aO = d
		aP = e
		aQ = eA
		goto i
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		mX = bj
		mY = eA
		mZ = av
		goto ad
	}
	ka = 0
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[126])))
	th = m.G5
	ti = m.Env.PyDict_SetItem(m, K, tg, th)
	a = m.M
	if ti < ka {
		u = bj
		v = c
		w = d
		x = e
		y = ka
		z = K
		A = av
		goto d
	}
	eB = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[127])))
	tl = m.G5
	tm = m.Env.PyDict_SetItem(m, K, tk, tl)
	a = m.M
	if tm < eB {
		u = bj
		v = c
		w = d
		x = e
		y = eB
		z = K
		A = av
		goto d
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		u = bj
		v = c
		w = d
		x = e
		y = eB
		z = K
		A = av
		goto d
	}
	kb = 0
	kc = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[86])))
	to = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[103])))
	tp = m.Env.PyDict_SetItem(m, V, tn, to)
	a = m.M
	if tp < kb {
		c1 = kb
		goto p
	}
	kd = 0
	ke = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[126])))
	tr = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[89])))
	ts = m.Env.PyDict_SetItem(m, V, tq, tr)
	a = m.M
	if ts < kd {
		c1 = kd
		goto p
	}
	kf = 0
	kg = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[127])))
	tu = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[128])))
	tv = m.Env.PyDict_SetItem(m, V, tt, tu)
	a = m.M
	if tv < kf {
		c1 = kf
		goto p
	}
	kh = 0
	ki = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[90])))
	tx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[129])))
	ty = m.Env.PyDict_SetItem(m, V, tw, tx)
	a = m.M
	if ty < kh {
		c1 = kh
		goto p
	}
	eC = 0
	cP = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[130])))
	tA = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[93])))
	tB = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[31])))
	tC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[131])))
	aV = Fn6068(m, cP+755152, eC, tz, tA, tB, tC)
	a = m.M
	if aV == eC {
		c1 = eC
		goto p
	}
	tD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = K
	kj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kj {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = kj + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = V
	kk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kk {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = kk + 1
c3:
	kl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kl {
		goto bb
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = km
	if km != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	kn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kn {
		goto bc
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ko
	if ko != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bc:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	bk = Fn6067(m, av, b+52, -2147483647, kp)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kq {
		goto bd
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kr
	if kr != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bd:
	ks = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ks {
		goto be
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kt
	if kt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
be:
	if bk == 0 {
		B = bj
		C = c
		D = d
		E = e
		goto e
	}
	tE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tF = m.G9
	tG = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[132])))
	if tE != tF {
		goto c4
	}
	tH = m.Env.PyDict_SetItem(m, c, ku, bk)
	a = m.M
	kv = tH
c5:
	if 0 <= kv {
		goto c6
	}
	l = bk
	n = 118
	o = c
	p = d
	q = e
	goto b
c4:
	tI = m.Env.PyObject_SetItem(m, c, ku, bk)
	a = m.M
	kv = tI
	goto c5
c6:
	kw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kw {
		goto bf
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kx
	if kx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bf:
	b7 = 137
	eD = 0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[67])))
	aE = Fn6065(m, tK)
	a = m.M
	if aE == eD {
		aM = b7
		aN = c
		aO = d
		aP = e
		aQ = eD
		goto i
	}
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		mS = b7
		mT = eD
		mU = 0
		mV = aE
		goto ae
	}
	eE = 0
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[126])))
	tN = m.G5
	tO = m.Env.PyDict_SetItem(m, ai, tM, tN)
	a = m.M
	if tO < eE {
		dv = b7
		dw = eE
		dx = ai
		dy = aE
		goto w
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		dv = b7
		dw = eE
		dx = ai
		dy = aE
		goto w
	}
	ky = 0
	kz = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[96])))
	tQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[99])))
	tR = m.Env.PyDict_SetItem(m, W, tP, tQ)
	a = m.M
	if tR < ky {
		c0 = ky
		goto q
	}
	kA = 0
	kB = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[126])))
	tT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[89])))
	tU = m.Env.PyDict_SetItem(m, W, tS, tT)
	a = m.M
	if tU < kA {
		c0 = kA
		goto q
	}
	kC = 0
	kD = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[100])))
	tW = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[133])))
	tX = m.Env.PyDict_SetItem(m, W, tV, tW)
	a = m.M
	if tX < kC {
		c0 = kC
		goto q
	}
	kE = 0
	kF = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[90])))
	tZ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[129])))
	t0 = m.Env.PyDict_SetItem(m, W, tY, tZ)
	a = m.M
	if t0 < kE {
		c0 = kE
		goto q
	}
	eF = 0
	cQ = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
	t2 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[93])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[31])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[135])))
	aW = Fn6068(m, cQ+755168, eF, t1, t2, t3, t4)
	a = m.M
	if aW == eF {
		c0 = eF
		goto q
	}
	t5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+68)) = ai
	kG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kG {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = kG + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = W
	kH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kH {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kH + 1
c8:
	kI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kI {
		goto bg
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kJ
	if kJ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bg:
	kK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kK {
		goto bh
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kL
	if kL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bh:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	bl = Fn6067(m, aE, b+52, -2147483647, kM)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kN {
		goto bi
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kO
	if kO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bi:
	kP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kP {
		goto bj
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kQ
	if kQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bj:
	if bl == 0 {
		B = b7
		C = c
		D = d
		E = e
		goto e
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t7 = m.G9
	t8 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[136])))
	if t6 != t7 {
		goto c9
	}
	t9 = m.Env.PyDict_SetItem(m, c, kR, bl)
	a = m.M
	kS = t9
da:
	if 0 <= kS {
		goto db
	}
	l = bl
	n = 137
	o = c
	p = d
	q = e
	goto b
c9:
	ua = m.Env.PyObject_SetItem(m, c, kR, bl)
	a = m.M
	kS = ua
	goto da
db:
	kT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kT {
		goto bk
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kU
	if kU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bk:
	bm = 160
	eG = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[68])))
	aw = Fn6065(m, uc)
	a = m.M
	if aw == eG {
		aM = bm
		aN = c
		aO = d
		aP = e
		aQ = eG
		goto i
	}
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		m8 = bm
		m9 = c
		na = d
		nb = e
		nc = eG
		nd = aw
		goto ab
	}
	kV = 0
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[126])))
	uf = m.G5
	ug = m.Env.PyDict_SetItem(m, L, ue, uf)
	a = m.M
	if ug < kV {
		u = bm
		v = c
		w = d
		x = e
		y = kV
		z = aw
		A = L
		goto d
	}
	eH = 0
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[137])))
	uj = m.G61
	uk = m.Env.PyDict_SetItem(m, L, ui, uj)
	a = m.M
	if uk < eH {
		u = bm
		v = c
		w = d
		x = e
		y = eH
		z = aw
		A = L
		goto d
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		u = bm
		v = c
		w = d
		x = e
		y = eH
		z = aw
		A = L
		goto d
	}
	kW = 0
	kX = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[96])))
	um = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[138])))
	un = m.Env.PyDict_SetItem(m, N, ul, um)
	a = m.M
	if un < kW {
		cc = kW
		goto l
	}
	kY = 0
	kZ = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[126])))
	up = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[89])))
	uq = m.Env.PyDict_SetItem(m, N, uo, up)
	a = m.M
	if uq < kY {
		cc = kY
		goto l
	}
	k0 = 0
	k1 = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[137])))
	us = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[139])))
	ut = m.Env.PyDict_SetItem(m, N, ur, us)
	a = m.M
	if ut < k0 {
		cc = k0
		goto l
	}
	k2 = 0
	k3 = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[100])))
	uv = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[89])))
	uw = m.Env.PyDict_SetItem(m, N, uu, uv)
	a = m.M
	if uw < k2 {
		cc = k2
		goto l
	}
	eI = 0
	k4 = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[90])))
	uy = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[64])))
	uz = m.Env.PyDict_SetItem(m, N, ux, uy)
	a = m.M
	if uz < eI {
		cc = eI
		goto l
	}
	cR = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[140])))
	uB = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[93])))
	uC = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[31])))
	uD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[141])))
	aX = Fn6068(m, cR+755184, 8, uA, uB, uC, uD)
	a = m.M
	if aX == 0 {
		cc = eI
		goto l
	}
	uE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+68)) = L
	k5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < k5 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = k5 + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = N
	k6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k6 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = k6 + 1
dd:
	k7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < k7 {
		goto bl
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = k8
	if k8 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bl:
	k9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k9 {
		goto bm
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = la
	if la != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bm:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	bn = Fn6067(m, aw, b+52, -2147483647, lb)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lc {
		goto bn
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ld
	if ld != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bn:
	le = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < le {
		goto bo
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lf
	if lf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bo:
	if bn == 0 {
		B = bm
		C = c
		D = d
		E = e
		goto e
	}
	uF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uG = m.G9
	uH = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[142])))
	if uF != uG {
		goto de
	}
	uI = m.Env.PyDict_SetItem(m, c, lg, bn)
	a = m.M
	lh = uI
df:
	if 0 <= lh {
		goto dg
	}
	l = bn
	n = 160
	o = c
	p = d
	q = e
	goto b
de:
	uJ = m.Env.PyObject_SetItem(m, c, lg, bn)
	a = m.M
	lh = uJ
	goto df
dg:
	li = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < li {
		goto bp
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lj
	if lj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bp:
	b8 = 169
	eJ = 0
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[68])))
	aF = Fn6065(m, uL)
	a = m.M
	if aF == eJ {
		aM = b8
		aN = c
		aO = d
		aP = e
		aQ = eJ
		goto i
	}
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		aG = b8
		aH = c
		aI = d
		aJ = e
		aK = eJ
		aL = aF
		goto j
	}
	eK = 0
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[126])))
	uO = m.G5
	uP = m.Env.PyDict_SetItem(m, aj, uN, uO)
	a = m.M
	if uP < eK {
		dv = b8
		dw = eK
		dx = aF
		dy = aj
		goto w
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		dv = b8
		dw = eK
		dx = aF
		dy = aj
		goto w
	}
	lk = 0
	ll = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[96])))
	uR = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[138])))
	uS = m.Env.PyDict_SetItem(m, O, uQ, uR)
	a = m.M
	if uS < lk {
		cb = lk
		goto m
	}
	lm = 0
	ln = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[126])))
	uU = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[89])))
	uV = m.Env.PyDict_SetItem(m, O, uT, uU)
	a = m.M
	if uV < lm {
		cb = lm
		goto m
	}
	lo = 0
	lp = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[137])))
	uX = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[143])))
	uY = m.Env.PyDict_SetItem(m, O, uW, uX)
	a = m.M
	if uY < lo {
		cb = lo
		goto m
	}
	lq = 0
	lr = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[100])))
	u0 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[89])))
	u1 = m.Env.PyDict_SetItem(m, O, uZ, u0)
	a = m.M
	if u1 < lq {
		cb = lq
		goto m
	}
	eL = 0
	ls = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[90])))
	u3 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[144])))
	u4 = m.Env.PyDict_SetItem(m, O, u2, u3)
	a = m.M
	if u4 < eL {
		cb = eL
		goto m
	}
	cS = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[140])))
	u6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[93])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[31])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[145])))
	aY = Fn6068(m, cS+755200, 8, u5, u6, u7, u8)
	a = m.M
	if aY == 0 {
		cb = eL
		goto m
	}
	u9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+68)) = aj
	lt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lt {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = lt + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = O
	lu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lu {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = lu + 1
di:
	lv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lv {
		goto bq
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lw
	if lw != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bq:
	lx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lx {
		goto br
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ly
	if ly != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	bo = Fn6067(m, aF, b+52, -2147483647, lz)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lA {
		goto bs
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lB
	if lB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bs:
	lC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lC {
		goto bt
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lD
	if lD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bt:
	if bo == 0 {
		B = b8
		C = c
		D = d
		E = e
		goto e
	}
	va = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vb = m.G9
	vc = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[142])))
	if va != vb {
		goto dj
	}
	vd = m.Env.PyDict_SetItem(m, c, lE, bo)
	a = m.M
	lF = vd
dk:
	if 0 <= lF {
		goto dl
	}
	l = bo
	n = 169
	o = c
	p = d
	q = e
	goto b
dj:
	ve = m.Env.PyObject_SetItem(m, c, lE, bo)
	a = m.M
	lF = ve
	goto dk
dl:
	lG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lG {
		goto bu
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lH
	if lH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bu:
	bp = 178
	eM = 0
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[54])))
	ax = Fn6065(m, vg)
	a = m.M
	if ax == eM {
		aM = bp
		aN = c
		aO = d
		aP = e
		aQ = eM
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		mX = bp
		mY = eM
		mZ = ax
		goto ad
	}
	lI = 0
	vh = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[126])))
	vj = m.G5
	vk = m.Env.PyDict_SetItem(m, P, vi, vj)
	a = m.M
	if vk < lI {
		u = bp
		v = c
		w = d
		x = e
		y = lI
		z = P
		A = ax
		goto d
	}
	eN = 0
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[137])))
	vn = m.G30
	vo = m.Env.PyDict_SetItem(m, P, vm, vn)
	a = m.M
	if vo < eN {
		u = bp
		v = c
		w = d
		x = e
		y = eN
		z = P
		A = ax
		goto d
	}
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		u = bp
		v = c
		w = d
		x = e
		y = eN
		z = P
		A = ax
		goto d
	}
	lJ = 0
	lK = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[96])))
	vq = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[138])))
	vr = m.Env.PyDict_SetItem(m, Q, vp, vq)
	a = m.M
	if vr < lJ {
		ca = lJ
		goto n
	}
	lL = 0
	lM = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[126])))
	vt = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[89])))
	vu = m.Env.PyDict_SetItem(m, Q, vs, vt)
	a = m.M
	if vu < lL {
		ca = lL
		goto n
	}
	lN = 0
	lO = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[137])))
	vw = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[146])))
	vx = m.Env.PyDict_SetItem(m, Q, vv, vw)
	a = m.M
	if vx < lN {
		ca = lN
		goto n
	}
	lP = 0
	lQ = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[100])))
	vz = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[89])))
	vA = m.Env.PyDict_SetItem(m, Q, vy, vz)
	a = m.M
	if vA < lP {
		ca = lP
		goto n
	}
	eO = 0
	lR = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[90])))
	vC = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[64])))
	vD = m.Env.PyDict_SetItem(m, Q, vB, vC)
	a = m.M
	if vD < eO {
		ca = eO
		goto n
	}
	cT = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[140])))
	vF = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[93])))
	vG = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[31])))
	vH = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[147])))
	aZ = Fn6068(m, cT+755216, 8, vE, vF, vG, vH)
	a = m.M
	if aZ == 0 {
		ca = eO
		goto n
	}
	vI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+68)) = P
	lS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lS {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = lS + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = Q
	lT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lT {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = lT + 1
dn:
	lU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lU {
		goto bv
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lV
	if lV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bv:
	lW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lW {
		goto bw
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lX
	if lX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bw:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	bq = Fn6067(m, ax, b+52, -2147483647, lY)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lZ {
		goto bx
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l1
	if l1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bx:
	l2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < l2 {
		goto by
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = l3
	if l3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
by:
	if bq == 0 {
		B = bp
		C = c
		D = d
		E = e
		goto e
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vK = m.G9
	vL = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[142])))
	if vJ != vK {
		goto do
	}
	vM = m.Env.PyDict_SetItem(m, c, l4, bq)
	a = m.M
	l5 = vM
dp:
	if 0 <= l5 {
		goto dq
	}
	l = bq
	n = 178
	o = c
	p = d
	q = e
	goto b
do:
	vN = m.Env.PyObject_SetItem(m, c, l4, bq)
	a = m.M
	l5 = vN
	goto dp
dq:
	l6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l6 {
		goto bz
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = l7
	if l7 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bz:
	dt = 212
	eP = 0
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[54])))
	br = Fn6065(m, vP)
	a = m.M
	if br == eP {
		mO = dt
		mP = eP
		goto af
	}
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		mS = dt
		mT = 0
		mU = eP
		mV = br
		goto ae
	}
	l8 = 0
	l9 = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[90])))
	vR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[117])))
	vS = m.Env.PyDict_SetItem(m, a0, vQ, vR)
	a = m.M
	if vS < l8 {
		goto ag
	}
	cU = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[148])))
	vU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[93])))
	vV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[31])))
	vW = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[149])))
	bs = Fn6068(m, cU+755232, 8, vT, vU, vV, vW)
	a = m.M
	if bs == 0 {
		goto ag
	}
	vX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = a0
	cV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cV {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cV + 1
	if cV == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cV
	if cV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	bt = Fn6067(m, br, b+52, -2147483647, ma)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mb {
		goto bA
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mc
	if mc != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bA:
	md = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < md {
		goto bB
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = me
	if me != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bB:
	if bt == 0 {
		B = dt
		C = c
		D = d
		E = e
		goto e
	}
	vY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vZ = m.G9
	v0 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[150])))
	if vY != vZ {
		goto dr
	}
	v1 = m.Env.PyDict_SetItem(m, c, mf, bt)
	a = m.M
	mg = v1
ds:
	if 0 <= mg {
		goto dt
	}
	l = bt
	n = 212
	o = c
	p = d
	q = e
	goto b
dr:
	v2 = m.Env.PyObject_SetItem(m, c, mf, bt)
	a = m.M
	mg = v2
	goto ds
dt:
	mh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mh {
		goto bC
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mi
	if mi != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bC:
	du = 216
	eQ = 0
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[54])))
	bu = Fn6065(m, v4)
	a = m.M
	if bu == eQ {
		mO = du
		mP = eQ
		goto af
	}
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		u = du
		v = c
		w = d
		x = e
		y = bu
		z = eQ
		A = 0
		goto d
	}
	mj = 0
	mk = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[151])))
	v6 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[152])))
	v7 = m.Env.PyDict_SetItem(m, ak, v5, v6)
	a = m.M
	if v7 < mj {
		cZ = mj
		goto r
	}
	ml = 0
	mm = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[153])))
	v9 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[154])))
	wa = m.Env.PyDict_SetItem(m, ak, v8, v9)
	a = m.M
	if wa < ml {
		cZ = ml
		goto r
	}
	mn = 0
	mo = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[155])))
	wc = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[156])))
	wd = m.Env.PyDict_SetItem(m, ak, wb, wc)
	a = m.M
	if wd < mn {
		cZ = mn
		goto r
	}
	eR = 0
	mp = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[90])))
	wf = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[157])))
	wg = m.Env.PyDict_SetItem(m, ak, we, wf)
	a = m.M
	if wg < eR {
		cZ = eR
		goto r
	}
	cW = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[158])))
	wi = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[93])))
	wj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[31])))
	wk = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[159])))
	bv = Fn6068(m, cW+755248, 8, wh, wi, wj, wk)
	a = m.M
	if bv == 0 {
		cZ = eR
		goto r
	}
	wl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = ak
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cX + 1
	if cX == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cX
	if cX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	bw = Fn6067(m, bu, b+52, -2147483647, mq)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mr {
		goto bD
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ms
	if ms != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bD:
	mt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mt {
		goto bE
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mu
	if mu != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bE:
	if bw == 0 {
		B = du
		C = c
		D = d
		E = e
		goto e
	}
	wm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wn = m.G9
	wo = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[160])))
	if wm != wn {
		goto du
	}
	wp = m.Env.PyDict_SetItem(m, c, mv, bw)
	a = m.M
	mw = wp
dv:
	if 0 <= mw {
		goto dw
	}
	l = bw
	n = 216
	o = c
	p = d
	q = e
	goto b
du:
	wq = m.Env.PyObject_SetItem(m, c, mv, bw)
	a = m.M
	mw = wq
	goto dv
dw:
	mx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mx {
		goto bF
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = my
	if my != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bF:
	mz = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[117])))
	ws = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[34])))
	bx = Fn6073(m, e, wr, ws, c, d, 1)
	a = m.M
	if bx == 0 {
		cY = 0
		X = 89
		Y = c
		I = d
		Z = e
		aa = cY
		ab = cY
		ac = cY
		ad = cY
		ae = cY
		goto h
	}
	wt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	mA = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[31])))
	wv = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[117])))
	ww = m.Env.PyDict_SetItem(m, wu, wv, bx)
	a = m.M
	if !(0 <= ww) {
		l = bx
		n = 89
		o = c
		p = d
		q = e
		goto b
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mB {
		goto bG
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mC
	if mC != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	mD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mD {
		goto bH
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mE
	if mE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bH:
	mF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mF {
		goto bI
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mG
	if mG != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bI:
	mH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mH {
		goto bJ
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mI
	if mI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bJ:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		goto f
	}
	mJ = 0
	mK = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[31])))
	wy = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[161])))
	wz = m.Env.PyDict_SetItem(m, wx, wy, b9)
	a = m.M
	if !(mJ <= wz) {
		B = 1
		C = mJ
		D = b9
		E = 0
		goto e
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mL {
		aR = b
		goto k
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mM
	if mM != 0 {
		aR = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	aR = b
	goto k
bO:
	wH = m.Env.PyErr_Occurred(m)
	a = m.M
	if wH != 0 {
		aR = f
		goto k
	}
	wI = m.G1
	wJ = m.G3
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	m.Env.PyErr_SetString(m, wK, wI+26196)
	a = m.M
	aR = f
	goto k
bQ:
	nH = 0
	goto bR
}
func Fn8180(m *base.Module, l0 int32) int32 {
	a := m.M
	var mJ, d, mK, es, mL, mM, mN, et, eu, cG, c9, ev, ew, ex, ey, ez int32
	var eA, da, mO, mP, mQ, mR, db, eB, dc, eC, mS, eD, dd, mT, eE, mU int32
	var eF, eG, eH, eI, eJ, eK, eL, de, p, bP, eM, eN, df, mV, mW, a1 int32
	var cH, aB, mX, mY, eO, eP, mZ, eQ, eR, dg, bQ, m0, m1, dh, cI, di int32
	var dj, cJ, cK, dk, dl, cL, dm, m2, m3, eS, eT, cM, m4, cN, eU, eV int32
	var m5, eW, eX, dn, cO, eY, eZ, e0, do, dp, e1, e2, e3, e4, e5, dq int32
	var e6, m6, m7, m8, e7, E, m9, e8, K, na, e9, nb, fa, nc, fb, nd int32
	var fc, ne, fd, nf, fe, ng, ff, nh, fg, ni, fh, bR, fi, fj, fk, fl int32
	var nj, nk, dr, nl, nm, nn, fm, fn, fo, fp, fq, fr, fs, no, np, nq int32
	var nr, ns, nt, ds, nu, nv, nw, nx, dt, ny, nz, ft, nA, nB, nC, nD int32
	var nE, nF, L, nG, du, nH, nI, nJ, nK, bS, nL, nM, a2, fu, nN, nO int32
	var nP, fv, fw, bT, nQ, nR, a3, fx, nS, nT, nU, fy, fz, bU, nV, nW int32
	var a4, fA, nX, nY, nZ, fB, fC, fD, n0, dv, n1, aC, fE, n2, fF, a5 int32
	var fG, n3, n4, n5, fH, fI, fJ, fK, fL, n6, dw, n7, aD, fM, n8, fN int32
	var a6, fO, n9, oa, ob, fP, fQ, fR, fS, cP, oc, od, oe, dx, of, r int32
	var dy, fT, fU, a7, fV, a8, fW, og, oh, oi, fX, fY, a9, fZ, oj, ok int32
	var ol, f0, f1, ba, f2, om, on, oo, f3, f4, f5, f6, cQ, op, oq, or int32
	var os, I, f7, f8, cR, f9, bb, ga, ot, ou, ov, gb, gc, bc, gd, ow int32
	var ox, oy, ge, gf, gg, gh, dz, oz, oA, gi, oB, aE, gj, oC, gk, bd int32
	var gl, oD, oE, oF, gm, gn, gp, gq, dA, oG, oH, gr, oI, aF, gs, oJ int32
	var gt, be, gu, oK, oL, oM, gv, gw, gx, gy, dB, oN, oO, gz, oP, aG int32
	var gA, oQ, gB, bf, gC, oR, oS, oT, gD, gE, gF, gG, oU, oV, ak, oW int32
	var gH, oX, gI, oY, oZ, aH, gJ, gK, dC, o0, o1, o2, gL, gM, gN, dD int32
	var o3, o4, dE, o5, N, gO, gP, gQ, bg, gR, o6, o7, o8, gS, gT, bh int32
	var gU, gV, o9, pa, pb, gW, gX, gY, gZ, dF, pc, pd, dG, pe, O, g0 int32
	var g1, g2, bi, g3, pf, pg, ph, g4, g5, bj, g6, g7, pi, pj, pk, g8 int32
	var g9, ha, hb, hc, pl, pm, al, pn, hd, po, he, pp, pq, aI, hf, hg int32
	var hh, pr, ps, pt, hi, hj, hk, dH, pu, pv, dI, pw, J, hl, hm, cS int32
	var hn, bk, ho, px, py, pz, hp, hq, bl, hr, pA, pB, pC, hs, ht, hu int32
	var hv, s, hw, cT, hx, pD, pE, pF, hy, hz, pG, pH, pI, hA, hB, pJ int32
	var pK, pL, dJ, bV, pM, pN, pO, pP, am, pQ, bW, dK, hC, pR, pS, pT int32
	var hD, hE, hF, pU, pV, g, P, hG, hH, hI, pW, pX, pY, pZ, p0, p1 int32
	var hJ, p2, p3, hK, hL, hM, hN, p4, p5, hO, hP, hQ, p6, p7, hR, dL int32
	var Q, hS, hT, hU, p8, p9, qa, dM, bX, qb, qc, qd, qe, R, qf, bY int32
	var qg, qh, qi, hV, qj, qk, hW, hX, hY, hZ, dN, S, h0, h1, ql, qm int32
	var qn, dO, bZ, qo, qp, qq, qr, T, qs, b0, qt, qu, qv, h2, qw, qx int32
	var h3, h4, h5, h6, t, h7, cU, h8, qy, qz, qA, h9, ia, qB, qC, qD int32
	var ib, ic, qE, qF, qG, dP, b1, qH, qI, qJ, qK, U, qL, b2, qM, qN int32
	var qO, id, qP, qQ, ie, ig, ih, ii, ij, ik, qR, qS, aJ, qT, il, im int32
	var qU, qV, qW, in, io, ip, iq, qX, qY, an, qZ, ir, q0, is, q1, q2 int32
	var aK, it, iu, iv, dQ, q3, q4, q5, iw, ix, iy, b3, q6, q7, bm, iz int32
	var q8, q9, ra, iA, iB, b4, rb, rc, bn, iC, rd, re, rf, iD, iE, dR int32
	var rg, rh, ri, rj, dS, rk, rl, rm, rn, dT, ro, rp, rq, rr, rs, rt int32
	var aL, ru, rv, bo, bp, iF, iG, iH, iI, cV, iJ, rw, rx, ry, iK, iL int32
	var rz, rA, aM, iM, rB, rC, bq, br, iN, iO, iP, iQ, iR, iS, rD, rE int32
	var rF, iT, iU, iV, rG, rH, bs, dU, iW, rI, rJ, rK, iX, iY, iZ, rL int32
	var rM, f, V, i0, i1, i2, rN, rO, rP, rQ, rR, rS, i3, rT, rU, i4 int32
	var i5, i6, i7, rV, rW, i8, i9, ja, rX, rY, jb, dV, W, jc, jd, je int32
	var rZ, r0, r1, dW, b5, r2, r3, r4, r5, X, r6, b6, r7, r8, r9, jf int32
	var sa, sb, jg, jh, ji, jj, Y, jk, jl, jm, sc, sd, se, dX, b7, sf int32
	var sg, sh, si, Z, sj, b8, sk, sl, sm, jn, sn, so, jo, jp, jq, jr int32
	var u, js, cW, jt, sp, sq, sr, ju, jv, ss, st, su, jw, jx, sv, sw int32
	var sx, dY, b9, sy, sz, sA, sB, aa, sC, ca, sD, sE, sF, jy, sG, sH int32
	var jz, jA, jB, jC, jD, sI, sJ, aN, sK, jE, jF, sL, sM, sN, jG, jH int32
	var jI, jJ, jK, sO, sP, e, ab, jL, jM, jN, sQ, sR, sS, sT, sU, sV int32
	var jO, sW, sX, jP, jQ, jR, jS, sY, sZ, jT, jU, jV, s0, s1, jW, dZ int32
	var ac, jX, jY, jZ, s2, s3, s4, d0, cb, s5, s6, s7, s8, ad, s9, cc int32
	var ta, tb, tc, j0, td, te, j1, j2, j3, j4, v, j5, cX, j6, tf, tg int32
	var th, j7, j8, ti, tj, tk, j9, ka, tl, tm, tn, d1, cd, to, tp, tq int32
	var tr, ae, ts, ce, tt, tu, tv, kb, tw, tx, kc, kd, ke, kf, af, kg int32
	var kh, ki, ty, tz, tA, d2, cf, tB, tC, tD, tE, ag, tF, cg, tG, tH int32
	var tI, kj, tJ, tK, kk, kl, km, kn, ko, tL, tM, aO, tN, kp, kq, tO int32
	var tP, tQ, kr, ks, kt, ku, d3, d4, tR, tS, tT, tU, d5, tV, tW, tX int32
	var tY, kv, tZ, t0, ch, t1, t2, bt, kw, kx, ky, kz, t3, t4, t5, kA int32
	var kB, kC, t6, t7, ci, t8, t9, bu, kD, kE, kF, kG, ua, ub, uc, kH int32
	var kI, ud, ue, ao, d6, d7, uf, ug, aP, uh, ui, bv, bw, kJ, kK, kL int32
	var kM, cj, kN, kO, kP, kQ, uj, uk, bx, kR, kS, kT, kU, ul, um, un int32
	var kV, kW, uo, up, aQ, kX, kY, uq, ur, by, ck, kZ, k0, k1, k2, k3 int32
	var us, ut, bz, k4, k5, k6, k7, uu, uv, uw, k8, k9, ah, la, lb, ux int32
	var uy, uz, lc, ld, uA, uB, uC, d8, cl, uD, uE, uF, uG, ap, uH, cm int32
	var le, lf, uI, uJ, uK, lg, lh, w, d9, cn, uL, uM, uN, uO, q, li int32
	var lj, uP, uQ, uR, lk, ll, uS, uT, uU, lm, ln, uV, uW, uX, ea, lo int32
	var uY, uZ, u0, co, u1, u2, u3, u4, ai, u5, lp, lq, lr, ls, lt, lu int32
	var lv, lw, u6, u7, u8, lx, ly, aj, lz, lA, u9, va, vb, cp, vc, vd int32
	var ve, vf, aq, vg, cq, lB, lC, vh, vi, vj, lD, lE, bA, lF, lG, vk int32
	var vl, vm, lH, lI, eb, lJ, ec, ed, ee, ef, lK, eg, eh, ei, ej, lL int32
	var lM, lN, ar, as, at, au, cY, cZ, c0, c1, lO, lP, lQ, lR, lS, x int32
	var y, z, A, lT, F, G, H, lU, B, C, D, lV, ek, el, em, en int32
	var lW, aR, aS, aT, lX, lY, lZ, l1, l2, l3, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, h, i, j, k, md, av, aw, aU, aV, aW, aX, ax, ay int32
	var az, aA, me, mf, mg, mh, mi, mj, l, n, o, mk, ml, mm, mn, mo int32
	var bB, bC, bD, bE, bF, bG, c2, cr, c3, c4, c5, c6, c7, mp, mq, cs int32
	var ct, cu, cv, cw, cx, mr, ms, cy, cz, cA, cB, cC, bH, bI, bJ, bK int32
	var bL, mt, mu, cD, cE, aY, cF, mv, mw, bM, bN, bO, mx, my, aZ, a0 int32
	var mz, mA, mB, vn, vo, vp, eo, ep, mC, mD, b, c, vq, mE, vr, vs int32
	var eq, mF, c8, vt, mG, mH, vu, vv, vw, vx, vy, vz, mI, er int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mS, pQ, qf, qs, qL, qT, r6, sj, sC, sK, s9, ts, tF, tN, uH, u5
	_ = vg
	mJ = m.G0
	d = mJ - 256
	m.G0 = d
	mK = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[162])))
	if es == 0 {
		goto bB
	}
	if es != l0 {
		goto bC
	}
	er = 0
S:
	m.G0 = d + 256
	return er
bB:
	et = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < et {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = et + 1
bD:
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[162]))) = l0
	cG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[163]))) = cG
	c9 = 0
	if cG != 0 {
		goto bE
	}
	b = c9
	c = 1
a:
	vq = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[162])))
	if mE == 0 {
		goto bF
	}
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[163])))
	if b^1|base.B2i32(vs == 0) != 0 {
		c8 = mE
		goto bG
	}
	eq = m.G1
	Fn8197(m, eq+37540, c, eq+2113)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[162])))
	if mF == 0 {
		goto h
	}
	c8 = mF
bG:
	vt = m.G1
	*(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[162]))) = 0
	mG = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mG {
		goto h
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = mH
	if mH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
h:
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[162])))
	if vz != 0 {
		goto bH
	}
	mI = -1
bI:
	er = mI
	goto S
bC:
	mL = m.G1
	mM = m.G6
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	m.Env.PyErr_SetString(m, mN, mL+120918)
	a = m.M
	er = -1
	goto S
bE:
	ev = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ev {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ev + 1
bJ:
	ew = m.G1
	ex = m.Env.PyImport_AddModuleRef(m, ew+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[164]))) = ex
	if ex == 0 {
		b = c9
		c = 1
		goto a
	}
	ey = m.G1
	ez = m.Env.PyImport_AddModuleRef(m, ey+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[165]))) = ez
	if ez == 0 {
		b = c9
		c = 1
		goto a
	}
	eA = 0
	da = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[162])))
	mP = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[164])))
	mQ = m.Env.PyObject_SetAttrString(m, mO, da+104650, mP)
	a = m.M
	if !(eA <= mQ) {
		b = eA
		c = 1
		goto a
	}
	mR = m.G7
	db = *(*int32)(unsafe.Add(a, uint32(mR)))
	if db&-65536 == 51314688 {
		goto bK
	}
	eB = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(db) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(db)>>(uint(eB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	dc = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dc + 37545
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dc + 61061
	eC = d + 48
	mS = m.Env.PyOS_snprintf(m, eC, int32(200), dc+91543, d+eB)
	a = m.M
	eD = 1
	dd = 0
	mT = m.Env.PyErr_WarnEx(m, dd, eC, eD)
	a = m.M
	if mT < dd {
		b = dd
		c = eD
		goto a
	}
bK:
	eE = 0
	mU = m.G1
	eF = m.Env.PyTuple_New(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[166]))) = eF
	if eF == 0 {
		b = eE
		c = 1
		goto a
	}
	eG = 0
	eH = m.G1
	eI = m.Env.PyBytes_FromStringAndSize(m, eH+123923, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[167]))) = eI
	if eI == 0 {
		b = eG
		c = 1
		goto a
	}
	eJ = 0
	eK = m.G1
	eL = m.Env.PyUnicode_FromStringAndSize(m, eK+123923, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[168]))) = eL
	if eL == 0 {
		b = eJ
		c = 1
		goto a
	}
	de = 0
	p = m.Env.PyBytes_FromStringAndSize(m, de, int32(2632))
	a = m.M
	if p == de {
		b = de
		c = 1
		goto a
	}
	bP = p + 16
	eM = 0
	eN = eM
	df = eM
bL:
	mV = m.G1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(mV+420016+df))))
	a1 = eN
	cH = mW | 65280
	aB = df + 1
bM:
	if cH&1 == 0 {
		goto bN
	}
	mX = m.G1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX+420016+aB))))
	*(*uint8)(unsafe.Add(a, uint32(bP+a1))) = uint8(mY)
	eO = 1
	cJ = a1 + eO
	cK = aB + eO
bO:
	if 2632 <= uint32(cJ) {
		goto bP
	}
	if cH&512 == 0 {
		eN = cJ
		df = cK
		goto bL
	}
	a1 = cJ
	cH = int32(uint32(cH) >> 1)
	aB = cK
	goto bM
bP:
	if cK != 1775 {
		goto bQ
	}
	dk = 0
	dl = dk
	cL = dk
	dm = dk
bR:
	m2 = m.G1
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(m2+419376+cL))))
	eS = m3 & 1023
	eT = 0
	cM = m.Env.PyUnicode_DecodeUTF8(m, bP+dl, eS, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cM
	if cM == eT {
		cN = cM
		goto T
	}
	if uint32(dm) < 22 {
		cN = cM
		goto T
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cN = m4
T:
	if cN != 0 {
		goto bS
	}
	eU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	b = 0
	c = 1
	goto a
bN:
	eP = aB + 2
	mZ = m.G1
	eQ = mZ + 420016 + aB
	eR = int32(*(*int8)(unsafe.Add(a, uint32(eQ))))
	dg = eR & 255
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+1))))
	if eR <= -1 {
		goto bT
	}
	dh = eP
	cI = bQ
	di = dg
V:
	dj = cI + 3
	if dj == 0 {
		goto bU
	}
	base.MemoryCopy(m, bP+a1, bP+(a1-(di+cI))+-3, dj)
bU:
	cJ = dj + a1
	cK = dh
	goto bO
bT:
	if !(base.I32_extend8_s(bQ) < 0) {
		dh = eP
		cI = bQ & 31
		di = bQ<<2&384 + dg
		goto V
	}
	m0 = m.G1
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(m0+420016+aB+2))))
	dh = aB + 3
	cI = m1
	di = bQ<<7&16256 + dg
	goto V
bQ:
	vn = m.G1
	vo = m.G6
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	m.Env.PyErr_SetString(m, vp, vn+89834)
	a = m.M
	eo = 0
	ep = 1
	mC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mC {
		b = eo
		c = ep
		goto a
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mD
	if mD != 0 {
		b = eo
		c = ep
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = eo
	c = ep
	goto a
bV:
	dn = eW
	cO = -52
bW:
	eY = m.G1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+419952+cO+52))))
	e0 = m.Env.PyBytes_FromStringAndSize(m, bP+dn, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY+958708+cO+828))) = e0
	if e0 != 0 {
		goto bX
	}
	do = 0
	dp = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e1 {
		b = do
		c = dp
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e2
	if e2 != 0 {
		b = do
		c = dp
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = do
	c = dp
	goto a
bS:
	m5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m5+958708+cL+200))) = cN
	eW = dl + eS
	eX = dm + 1
	if eX != 144 {
		dl = eW
		cL = cL + 4
		dm = eX
		goto bR
	}
	goto bV
bY:
	e4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e4 {
		goto W
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e5
	if e5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	dq = 200
bZ:
	e6 = 1
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6+958708+dq)))
	m8 = m.Env.PyObject_Hash(m, m7)
	a = m.M
	if m8 == -1 {
		goto b0
	}
	e7 = dq + 4
	if e7 != 828 {
		dq = e7
		goto bZ
	}
	E = 0
	m9 = m.G1
	e8 = m.Env.PyLong_FromLong(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[169]))) = e8
	if e8 == E {
		b = E
		c = e6
		goto a
	}
	K = 1
	na = m.G1
	e9 = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[170]))) = e9
	if e9 == 0 {
		b = E
		c = K
		goto a
	}
	nb = m.G1
	fa = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[171]))) = fa
	if fa == 0 {
		b = E
		c = K
		goto a
	}
	nc = m.G1
	fb = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[172]))) = fb
	if fb == 0 {
		b = E
		c = K
		goto a
	}
	nd = m.G1
	fc = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[173]))) = fc
	if fc == 0 {
		b = E
		c = K
		goto a
	}
	ne = m.G1
	fd = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[174]))) = fd
	if fd == 0 {
		b = E
		c = K
		goto a
	}
	nf = m.G1
	fe = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[175]))) = fe
	if fe == 0 {
		b = E
		c = K
		goto a
	}
	ng = m.G1
	ff = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[176]))) = ff
	if ff == 0 {
		b = E
		c = K
		goto a
	}
	nh = m.G1
	fg = m.Env.PyLong_FromLong(m, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[177]))) = fg
	if fg == 0 {
		b = E
		c = K
		goto a
	}
	ni = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ni
	fh = 1
	bR = m.Env.PyTuple_Pack(m, fh, d)
	a = m.M
	if bR == 0 {
		goto b1
	}
	fi = m.G1
	fj = Fn8181(m, 0, fi+794736, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[178]))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fk {
		dr = fj
		goto b2
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fl
	if fl != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b3:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[178])))
	dr = nk
b2:
	if dr != 0 {
		fm = dr
		goto X
	}
b1:
	nl = m.Env.PyErr_Occurred(m)
	a = m.M
	if nl == 0 {
		goto b4
	}
	b = 1
	c = fh
	goto a
bX:
	e3 = cO + 4
	if e3 != 0 {
		dn = dn + eZ
		cO = e3
		goto bW
	}
	goto bY
d:
	mB = 1
	b = mB
	c = mB
	goto a
q:
	if a0 == 0 {
		b = L
		c = aZ
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mz {
		b = L
		c = aZ
		goto a
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mA
	if mA != 0 {
		b = L
		c = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	b = L
	c = aZ
	goto a
r:
	mx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mx {
		aZ = bM
		a0 = bN
		goto q
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = my
	if my != 0 {
		aZ = bM
		a0 = bN
		goto q
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aZ = bM
	a0 = bN
	goto q
s:
	if aY == 0 {
		goto w
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mv {
		goto w
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mw
	if mw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	if cF == 0 {
		aZ = cD
		a0 = cE
		goto q
	}
	bM = cD
	bN = cE
	bO = cF
	goto r
t:
	mt = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mt {
		cD = bH
		cE = bI
		aY = bJ
		cF = bK
		goto s
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mu
	if mu != 0 {
		cD = bH
		cE = bI
		aY = bJ
		cF = bK
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	cD = bH
	cE = bI
	aY = bJ
	cF = bK
	goto s
u:
	if cC == 0 {
		cD = cy
		cE = cz
		aY = cA
		cF = cB
		goto s
	}
	bH = cy
	bI = cz
	bJ = cA
	bK = cB
	bL = cC
	goto t
x:
	mr = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mr {
		cy = cs
		cz = ct
		cA = cu
		cB = cw
		cC = cx
		goto u
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ms
	if ms != 0 {
		cy = cs
		cz = ct
		cA = cu
		cB = cw
		cC = cx
		goto u
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	cy = cs
	cz = ct
	cA = cu
	cB = cw
	cC = cx
	goto u
y:
	mp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mp {
		goto Y
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mq
	if mq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
Y:
	if c5 == 0 {
		cy = c2
		cz = c3
		cA = c4
		cB = c6
		cC = c7
		goto u
	}
	cs = c2
	ct = c3
	cu = c4
	cv = c5
	cw = c6
	cx = c7
	goto x
o:
	c2 = bB
	cr = bC
	c3 = bD
	c4 = bE
	c5 = 0
	c6 = bF
	c7 = bG
	goto y
Z:
	mo = 0
	bB = mk
	bC = ml
	bD = mm
	bE = mo
	bF = mn
	bG = mo
	goto o
c:
	mk = l
	ml = n
	mm = o
	mn = 0
	goto Z
aa:
	mj = 0
	c2 = me
	cr = mf
	c3 = mg
	c4 = mj
	c5 = mh
	c6 = mi
	c7 = mj
	goto y
i:
	me = ax
	mf = ay
	mg = 0
	mh = az
	mi = aA
	goto aa
l:
	me = aU
	mf = aV
	mg = aW
	mh = aX
	mi = 0
	goto aa
j:
	l = av
	n = aw
	o = 0
	goto c
b:
	md = 0
	cs = h
	ct = md
	cu = i
	cv = j
	cw = md
	cx = k
	goto x
ab:
	h = ma
	i = mb
	j = mc
	k = 0
	goto b
ac:
	aU = 21
	aV = l8
	aW = l9
	aX = N
	goto l
ad:
	aU = 23
	aV = l6
	aW = l7
	aX = O
	goto l
ae:
	l5 = 0
	c2 = l1
	cr = l2
	c3 = l3
	c4 = l5
	c5 = g
	c6 = l4
	c7 = l5
	goto y
af:
	l1 = lX
	l2 = lY
	l3 = lZ
	l4 = 0
	goto ae
m:
	l1 = aR
	l2 = aS
	l3 = 0
	l4 = aT
	goto ae
z:
	lW = 0
	h = en
	i = lW
	j = g
	k = lW
	goto b
A:
	h = ek
	i = el
	j = g
	k = em
	goto b
e:
	lV = 0
	bH = B
	bI = C
	bJ = lV
	bK = lV
	bL = D
	goto t
g:
	lU = 0
	bH = F
	bI = H
	bJ = lU
	bK = lU
	bL = G
	goto t
ag:
	F = 100
	G = f
	H = lT
	goto g
f:
	h = x
	i = z
	j = A
	k = y
	goto b
ah:
	bB = lO
	bC = lP
	bD = lR
	bE = 0
	bF = lS
	bG = lQ
	goto o
v:
	lO = cY
	lP = cZ
	lQ = c0
	lR = c1
	lS = 0
	goto ah
k:
	lO = ar
	lP = as
	lQ = at
	lR = 0
	lS = au
	goto ah
ai:
	b = 1
	c = 163
	goto a
aj:
	lN = 0
	bB = d7
	bC = ao
	bD = lM
	bE = lN
	bF = lN
	bG = d6
	goto o
B:
	lL = 0
	bB = eg
	bC = eh
	bD = lL
	bE = ei
	bF = lL
	bG = ej
	goto o
ak:
	b = 1
	c = 164
	goto a
C:
	lK = 0
	bH = 167
	bI = lK
	bJ = lK
	bK = ef
	bL = ah
	goto t
D:
	mk = ec
	ml = ed
	mm = 0
	mn = ee
	goto Z
E:
	lJ = 0
	bB = cn
	bC = w
	bD = lJ
	bE = lJ
	bF = eb
	bG = q
	goto o
b0:
	b = 0
	c = e6
	goto a
X:
	fn = m.G1
	fo = 0
	fp = Fn8181(m, fm, fn+794824, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[179]))) = fp
	if fp == fo {
		goto b5
	}
	fq = m.G1
	fr = 0
	fs = Fn8181(m, fr, fq+794844, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[180]))) = fs
	if fs != 0 {
		goto b6
	}
b5:
	no = m.Env.PyErr_Occurred(m)
	a = m.M
	if no != 0 {
		goto d
	}
b6:
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np != 0 {
		goto d
	}
	nq = m.Env.PyErr_Occurred(m)
	a = m.M
	if nq != 0 {
		goto d
	}
	nr = m.Env.PyErr_Occurred(m)
	a = m.M
	if nr != 0 {
		goto d
	}
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[181])))
	if nt == 0 {
		goto b7
	}
	ds = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[162])))
	nv = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[182])))
	nw = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[183])))
	nx = m.Env.PyObject_SetAttr(m, nu, nv, nw)
	a = m.M
	if nx < 0 {
		goto d
	}
b7:
	dt = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dt == 0 {
		goto d
	}
	ny = m.G1
	nz = m.Env.PyDict_GetItemString(m, dt, ny+37545)
	a = m.M
	if nz != 0 {
		goto b8
	}
	ft = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[162])))
	nB = m.Env.PyDict_SetItemString(m, dt, ft+37545, nA)
	a = m.M
	if nB < 0 {
		goto d
	}
b8:
	nC = Fn8182(m)
	a = m.M
	if nC < 0 {
		goto d
	}
	nD = Fn8183(m)
	a = m.M
	if nD < 0 {
		goto d
	}
	nE = Fn8184(m)
	a = m.M
	if nE < 0 {
		goto d
	}
	nF = Fn8185(m)
	a = m.M
	if nF < 0 {
		goto d
	}
	L = 1
	nG = Fn8186(m)
	a = m.M
	if 0 <= nG {
		goto b9
	}
	b = L
	c = 1
	goto a
b4:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[178])))
	fm = nn
	goto X
b9:
	du = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[163])))
	nI = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[184])))
	nJ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[185])))
	nK = m.Env.PyDict_SetItem(m, nH, nI, nJ)
	a = m.M
	if !(0 <= nK) {
		b = L
		c = 3
		goto a
	}
	bS = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[186])))
	a2 = Fn8187(m, nM, bS, bS, bS, bS)
	a = m.M
	if a2 == 0 {
		b = L
		c = 8
		goto a
	}
	fu = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[163])))
	nO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[186])))
	nP = m.Env.PyDict_SetItem(m, nN, nO, a2)
	a = m.M
	if !(0 <= nP) {
		l = 8
		n = a2
		o = bS
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fv {
		goto al
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fw
	if fw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
al:
	bT = 0
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[187])))
	a3 = Fn8187(m, nR, bT, bT, bT, bT)
	a = m.M
	if a3 == 0 {
		b = L
		c = 9
		goto a
	}
	fx = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[163])))
	nT = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[187])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, a3)
	a = m.M
	if !(0 <= nU) {
		l = 9
		n = a3
		o = bT
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fy {
		goto am
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fz
	if fz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
am:
	bU = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[188])))
	a4 = Fn8187(m, nW, bU, bU, bU, bU)
	a = m.M
	if a4 == 0 {
		b = L
		c = 10
		goto a
	}
	fA = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[163])))
	nY = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[188])))
	nZ = m.Env.PyDict_SetItem(m, nX, nY, a4)
	a = m.M
	if !(0 <= nZ) {
		l = 10
		n = a4
		o = bU
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fB {
		goto an
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fC
	if fC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
an:
	fD = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n0
	dv = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[190])))
	aC = Fn8187(m, n1, d+48, 1, dv, dv)
	a = m.M
	if aC == 0 {
		b = 1
		c = 11
		goto a
	}
	fE = 11
	n2 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[189])))
	a5 = Fn8188(m, aC, fF)
	a = m.M
	if a5 == 0 {
		l = fE
		n = aC
		o = dv
		goto c
	}
	fG = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[163])))
	n5 = m.Env.PyDict_SetItem(m, n4, fF, a5)
	a = m.M
	if n5 < fG {
		ax = fE
		ay = aC
		az = a5
		aA = fG
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fH {
		goto ao
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fI
	if fI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ao:
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto ap
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	fL = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n6
	dw = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[192])))
	aD = Fn8187(m, n7, d+48, 1, dw, dw)
	a = m.M
	if aD == 0 {
		b = 1
		c = 12
		goto a
	}
	fM = 12
	n8 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[191])))
	a6 = Fn8188(m, aD, fN)
	a = m.M
	if a6 == 0 {
		l = fM
		n = aD
		o = dw
		goto c
	}
	fO = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[163])))
	ob = m.Env.PyDict_SetItem(m, oa, fN, a6)
	a = m.M
	if ob < fO {
		ax = fM
		ay = aD
		az = a6
		aA = fO
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fP {
		goto aq
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fQ
	if fQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aq:
	fR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fR {
		goto ar
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fS
	if fS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ar:
	cP = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = oe
	dx = 0
	of = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[196])))
	r = Fn8187(m, of, d+48, 3, dx, dx)
	a = m.M
	if r == 0 {
		b = 1
		c = 13
		goto a
	}
	dy = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[195])))
	fU = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[194])))
	a7 = 13
	fV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[193])))
	a8 = Fn8188(m, r, fV)
	a = m.M
	if a8 == 0 {
		l = a7
		n = r
		o = dx
		goto c
	}
	fW = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[163])))
	oi = m.Env.PyDict_SetItem(m, oh, fV, a8)
	a = m.M
	if oi < fW {
		aU = a7
		aV = r
		aW = fW
		aX = a8
		goto l
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
as:
	a9 = Fn8188(m, r, fU)
	a = m.M
	if a9 == 0 {
		av = a7
		aw = r
		goto j
	}
	fZ = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[163])))
	ol = m.Env.PyDict_SetItem(m, ok, fU, a9)
	a = m.M
	if ol < fZ {
		aU = a7
		aV = r
		aW = fZ
		aX = a9
		goto l
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f0 {
		goto at
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f1
	if f1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
at:
	ba = Fn8188(m, r, fT)
	a = m.M
	if ba == 0 {
		av = a7
		aw = r
		goto j
	}
	f2 = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[163])))
	oo = m.Env.PyDict_SetItem(m, on, fT, ba)
	a = m.M
	if oo < f2 {
		ax = a7
		ay = r
		az = ba
		aA = f2
		goto i
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f3 {
		goto au
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f4
	if f4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
au:
	f5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f5 {
		goto av
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f6
	if f6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	cQ = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[199])))
	os = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[200])))
	I = Fn8187(m, or, d+48, 2, os, 1)
	a = m.M
	if I == 0 {
		b = 1
		c = 15
		goto a
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[198])))
	cR = 15
	f9 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[197])))
	bb = Fn8188(m, I, f9)
	a = m.M
	if bb == 0 {
		av = cR
		aw = I
		goto j
	}
	ga = 0
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[163])))
	ov = m.Env.PyDict_SetItem(m, ou, f9, bb)
	a = m.M
	if ov < ga {
		aU = cR
		aV = I
		aW = ga
		aX = bb
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gb {
		goto aw
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gc
	if gc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aw:
	bc = Fn8188(m, I, f8)
	a = m.M
	if bc == 0 {
		av = cR
		aw = I
		goto j
	}
	gd = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[163])))
	oy = m.Env.PyDict_SetItem(m, ox, f8, bc)
	a = m.M
	if oy < gd {
		ax = cR
		ay = I
		az = bc
		aA = gd
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ge {
		goto ax
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gf
	if gf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ax:
	gg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gg {
		goto ay
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gh
	if gh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	dz = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[202])))
	gi = 1
	oB = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[203])))
	aE = Fn8187(m, oA, d+48, gi, oB, gi)
	a = m.M
	if aE == 0 {
		b = 1
		c = 16
		goto a
	}
	gj = 16
	oC = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[201])))
	bd = Fn8188(m, aE, gk)
	a = m.M
	if bd == 0 {
		av = gj
		aw = aE
		goto j
	}
	gl = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[163])))
	oF = m.Env.PyDict_SetItem(m, oE, gk, bd)
	a = m.M
	if oF < gl {
		ax = gj
		ay = aE
		az = bd
		aA = gl
		goto i
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
az:
	gp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gp {
		goto aA
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gq
	if gq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aA:
	dA = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[205])))
	gr = 1
	oI = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[206])))
	aF = Fn8187(m, oH, d+48, gr, oI, gr)
	a = m.M
	if aF == 0 {
		b = 1
		c = 17
		goto a
	}
	gs = 17
	oJ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[204])))
	be = Fn8188(m, aF, gt)
	a = m.M
	if be == 0 {
		av = gs
		aw = aF
		goto j
	}
	gu = 0
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[163])))
	oM = m.Env.PyDict_SetItem(m, oL, gt, be)
	a = m.M
	if oM < gu {
		ax = gs
		ay = aF
		az = be
		aA = gu
		goto i
	}
	gv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gv {
		goto aB
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gw
	if gw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aB:
	gx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aC:
	dB = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[208])))
	gz = 1
	oP = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[209])))
	aG = Fn8187(m, oO, d+48, gz, oP, gz)
	a = m.M
	if aG == 0 {
		b = 1
		c = 18
		goto a
	}
	gA = 18
	oQ = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[207])))
	bf = Fn8188(m, aG, gB)
	a = m.M
	if bf == 0 {
		av = gA
		aw = aG
		goto j
	}
	gC = 0
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[163])))
	oT = m.Env.PyDict_SetItem(m, oS, gB, bf)
	a = m.M
	if oT < gC {
		ax = gA
		ay = aG
		az = bf
		aA = gC
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gD {
		goto aD
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gE
	if gE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aD:
	gF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gF {
		goto aE
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gG
	if gG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aE:
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[188])))
	ak = Fn8189(m, oV)
	a = m.M
	if ak == 0 {
		b = 1
		c = 20
		goto a
	}
	oW = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[210])))
	oX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if gI == 0 {
		goto ca
	}
	oY = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, ak, gH)
	a = m.M
	aH = oY
cb:
	if aH != 0 {
		goto cc
	}
	l = 20
	n = ak
	o = 0
	goto c
ca:
	oZ = m.Env.PyObject_GetAttr(m, ak, gH)
	a = m.M
	aH = oZ
	goto cb
cc:
	gJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gJ {
		goto aF
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gK
	if gK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aF:
	dC = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[211])))
	o2 = m.Env.PyObject_RichCompare(m, aH, o1, int32(5))
	a = m.M
	gL = Fn8190(m, o2)
	a = m.M
	if !(dC <= gL) {
		h = 20
		i = 0
		j = aH
		k = dC
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gM {
		goto aG
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gN
	if gN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	if gL == 0 {
		goto cd
	}
	dD = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = o4
	dE = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[196])))
	N = Fn8187(m, o5, d+48, 2, dE, dE)
	a = m.M
	if N != 0 {
		goto ce
	}
	b = 1
	c = 21
	goto a
p:
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[188])))
	al = Fn8189(m, pm)
	a = m.M
	if al != 0 {
		goto cf
	}
	b = 1
	c = 25
	goto a
aH:
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
	goto p
cd:
	dF = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pd
	dG = 0
	pe = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[214])))
	O = Fn8187(m, pe, d+48, 2, dG, dG)
	a = m.M
	if O != 0 {
		goto cg
	}
	b = 1
	c = 23
	goto a
ce:
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[213])))
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[212])))
	bg = Fn8188(m, N, gQ)
	a = m.M
	if bg == 0 {
		ma = 21
		mb = dE
		mc = N
		goto ab
	}
	gR = 0
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[163])))
	o8 = m.Env.PyDict_SetItem(m, o7, gQ, bg)
	a = m.M
	if o8 < gR {
		l8 = bg
		l9 = gR
		goto ac
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gS {
		goto aI
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gT
	if gT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aI:
	bh = Fn8188(m, N, gP)
	a = m.M
	if bh == 0 {
		gU = 0
		h = 21
		i = gU
		j = N
		k = gU
		goto b
	}
	gV = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[163])))
	pb = m.Env.PyDict_SetItem(m, pa, gP, bh)
	a = m.M
	if pb < gV {
		l8 = bh
		l9 = gV
		goto ac
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gW {
		goto aJ
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gX
	if gX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aJ:
	gY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gY {
		goto p
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gZ
	if gZ == 0 {
		hc = N
		goto aH
	}
	goto p
cg:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[213])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[212])))
	bi = Fn8188(m, O, g2)
	a = m.M
	if bi == 0 {
		ma = 23
		mb = dG
		mc = O
		goto ab
	}
	g3 = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[163])))
	ph = m.Env.PyDict_SetItem(m, pg, g2, bi)
	a = m.M
	if ph < g3 {
		l6 = bi
		l7 = g3
		goto ad
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g4 {
		goto aK
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = g5
	if g5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aK:
	bj = Fn8188(m, O, g1)
	a = m.M
	if bj == 0 {
		g6 = 0
		h = 23
		i = g6
		j = O
		k = g6
		goto b
	}
	g7 = 0
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[163])))
	pk = m.Env.PyDict_SetItem(m, pj, g1, bj)
	a = m.M
	if pk < g7 {
		l6 = bj
		l7 = g7
		goto ad
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g8 {
		goto aL
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g9
	if g9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aL:
	ha = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ha {
		goto p
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hb
	if hb != 0 {
		goto p
	}
	hc = O
	goto aH
cf:
	pn = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[210])))
	po = *(*int32)(unsafe.Add(a, uint32(al)+4))
	he = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if he == 0 {
		goto ch
	}
	pp = m.T0[he].(func(*base.Module, int32, int32) int32)(m, al, hd)
	a = m.M
	aI = pp
ci:
	if aI != 0 {
		goto cj
	}
	h = 25
	i = 0
	j = al
	k = dC
	goto b
ch:
	pq = m.Env.PyObject_GetAttr(m, al, hd)
	a = m.M
	aI = pq
	goto ci
cj:
	hf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hf {
		goto aM
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hg
	if hg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aM:
	hh = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[215])))
	pt = m.Env.PyObject_RichCompare(m, aI, ps, int32(5))
	a = m.M
	hi = Fn8190(m, pt)
	a = m.M
	if !(hh <= hi) {
		l = 25
		n = aI
		o = hh
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hj {
		goto aN
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hk
	if hk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aN:
	if hi == 0 {
		goto ck
	}
	dH = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pv
	dI = 0
	pw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[218])))
	J = Fn8187(m, pw, d+48, 2, dI, dI)
	a = m.M
	if J != 0 {
		goto cl
	}
	b = 1
	c = 26
	goto a
n:
	d4 = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[163])))
	tS = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[219])))
	tT = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[173])))
	tU = m.Env.PyDict_SetItem(m, tR, tS, tT)
	a = m.M
	if 0 <= tU {
		goto cm
	}
	b = 1
	c = 155
	goto a
F:
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	goto n
ck:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[188])))
	an = Fn8189(m, qY)
	a = m.M
	if an != 0 {
		goto cn
	}
	b = 1
	c = 61
	goto a
cl:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[217])))
	cS = 26
	hn = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[216])))
	bk = Fn8188(m, J, hn)
	a = m.M
	if bk == 0 {
		l = cS
		n = J
		o = dI
		goto c
	}
	ho = 0
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[163])))
	pz = m.Env.PyDict_SetItem(m, py, hn, bk)
	a = m.M
	if pz < ho {
		aU = cS
		aV = J
		aW = ho
		aX = bk
		goto l
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hp {
		goto aO
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hq
	if hq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aO:
	bl = Fn8188(m, J, hm)
	a = m.M
	if bl == 0 {
		av = cS
		aw = J
		goto j
	}
	hr = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[163])))
	pC = m.Env.PyDict_SetItem(m, pB, hm, bl)
	a = m.M
	if pC < hr {
		ax = cS
		ay = J
		az = bl
		aA = hr
		goto i
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hs {
		goto aP
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ht
	if ht != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aP:
	hu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hu {
		goto aQ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hv
	if hv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		b = 1
		c = 28
		goto a
	}
	hw = 0
	cT = 28
	hx = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[220])))
	pE = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[221])))
	pF = m.Env.PyDict_SetItem(m, s, pD, pE)
	a = m.M
	if pF < hw {
		l = cT
		n = s
		o = hw
		goto c
	}
	hy = 0
	hz = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[222])))
	pH = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[223])))
	pI = m.Env.PyDict_SetItem(m, s, pG, pH)
	a = m.M
	if pI < hy {
		l = cT
		n = s
		o = hy
		goto c
	}
	hA = 0
	hB = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[224])))
	pK = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[225])))
	pL = m.Env.PyDict_SetItem(m, s, pJ, pK)
	a = m.M
	if pL < hA {
		l = cT
		n = s
		o = hA
		goto c
	}
	dJ = 0
	bV = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[226])))
	pN = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[227])))
	pO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[163])))
	pP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[228])))
	am = Fn8191(m, bV+794528, dJ, pM, pN, pO, pP)
	a = m.M
	if am == dJ {
		ec = cT
		ed = s
		ee = dJ
		goto D
	}
	pQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = s
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bW + 1
	if bW == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	dK = 0
	hC = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[163])))
	pS = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[226])))
	pT = m.Env.PyDict_SetItem(m, pR, pS, am)
	a = m.M
	if !(dK <= pT) {
		h = 28
		i = 0
		j = am
		k = dK
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hD {
		goto aR
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hE
	if hE != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aR:
	hF = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[229])))
	pV = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[227])))
	g = Fn8192(m, pU, pV)
	a = m.M
	if g == 0 {
		b = 1
		c = 38
		goto a
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		h = 38
		i = 0
		j = g
		k = dK
		goto b
	}
	hG = 0
	hH = 38
	hI = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[230])))
	pX = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[231])))
	pY = m.Env.PyDict_SetItem(m, P, pW, pX)
	a = m.M
	if pY < hG {
		lX = hH
		lY = P
		lZ = hG
		goto af
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p0 = m.G9
	p1 = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[232])))
	if pZ != p0 {
		goto co
	}
	p2 = m.Env.PyDict_SetItem(m, g, hJ, P)
	a = m.M
	hK = p2
cp:
	hL = 0
	if hK < hL {
		aR = hH
		aS = P
		aT = hL
		goto m
	}
	hM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hM {
		goto aS
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hN
	if hN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aS:
	p4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p5 = m.G9
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[169])))
	hQ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[230])))
	if p4 != p5 {
		goto cq
	}
	p6 = m.Env.PyDict_SetItem(m, g, hQ, hP)
	a = m.M
	hR = p6
cr:
	dL = 0
	if dL <= hR {
		goto cs
	}
	h = 39
	i = 0
	j = g
	k = dL
	goto b
co:
	p3 = m.Env.PyObject_SetItem(m, g, hJ, P)
	a = m.M
	hK = p3
	goto cp
cq:
	p7 = m.Env.PyObject_SetItem(m, g, hQ, hP)
	a = m.M
	hR = p7
	goto cr
cs:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		h = 41
		i = 0
		j = g
		k = dL
		goto b
	}
	hS = 0
	hT = 41
	hU = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[224])))
	p9 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[233])))
	qa = m.Env.PyDict_SetItem(m, Q, p8, p9)
	a = m.M
	if qa < hS {
		aR = hT
		aS = Q
		aT = hS
		goto m
	}
	dM = 0
	bX = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[234])))
	qc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[227])))
	qd = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[163])))
	qe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[235])))
	R = Fn8191(m, bX+794544, dM, qb, qc, qd, qe)
	a = m.M
	if R == dM {
		aR = hT
		aS = Q
		aT = dM
		goto m
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = Q
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	if bY == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	qg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qh = m.G9
	qi = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[236])))
	if qg != qh {
		goto ct
	}
	qj = m.Env.PyDict_SetItem(m, g, hV, R)
	a = m.M
	hW = qj
cu:
	hX = 0
	if hX <= hW {
		goto cv
	}
	h = 41
	i = hX
	j = g
	k = R
	goto b
ct:
	qk = m.Env.PyObject_SetItem(m, g, hV, R)
	a = m.M
	hW = qk
	goto cu
cv:
	hY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hY {
		goto aT
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hZ
	if hZ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	dN = 44
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		en = dN
		goto z
	}
	h0 = 0
	h1 = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[224])))
	qm = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[233])))
	qn = m.Env.PyDict_SetItem(m, S, ql, qm)
	a = m.M
	if qn < h0 {
		ek = dN
		el = h0
		em = S
		goto A
	}
	dO = 0
	bZ = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[237])))
	qp = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[227])))
	qq = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[163])))
	qr = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[238])))
	T = Fn8191(m, bZ+794560, dO, qo, qp, qq, qr)
	a = m.M
	if T == dO {
		ek = dN
		el = dO
		em = S
		goto A
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = S
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
	if b0 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	qt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qu = m.G9
	qv = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[239])))
	if qt != qu {
		goto cw
	}
	qw = m.Env.PyDict_SetItem(m, g, h2, T)
	a = m.M
	h3 = qw
cx:
	h4 = 0
	if h4 <= h3 {
		goto cy
	}
	lX = 44
	lY = T
	lZ = h4
	goto af
cw:
	qx = m.Env.PyObject_SetItem(m, g, h2, T)
	a = m.M
	h3 = qx
	goto cx
cy:
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto aU
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h6
	if h6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		en = 47
		goto z
	}
	h7 = 0
	cU = 47
	h8 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[220])))
	qz = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[240])))
	qA = m.Env.PyDict_SetItem(m, t, qy, qz)
	a = m.M
	if qA < h7 {
		aR = cU
		aS = t
		aT = h7
		goto m
	}
	h9 = 0
	ia = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[222])))
	qC = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[223])))
	qD = m.Env.PyDict_SetItem(m, t, qB, qC)
	a = m.M
	if qD < h9 {
		aR = cU
		aS = t
		aT = h9
		goto m
	}
	ib = 0
	ic = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[224])))
	qF = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[241])))
	qG = m.Env.PyDict_SetItem(m, t, qE, qF)
	a = m.M
	if qG < ib {
		aR = cU
		aS = t
		aT = ib
		goto m
	}
	dP = 0
	b1 = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[242])))
	qI = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[227])))
	qJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[163])))
	qK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[243])))
	U = Fn8191(m, b1+794576, dP, qH, qI, qJ, qK)
	a = m.M
	if U == dP {
		aR = cU
		aS = t
		aT = dP
		goto m
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = t
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b2 + 1
	if b2 == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	qM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qN = m.G9
	qO = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[244])))
	if qM != qN {
		goto cz
	}
	qP = m.Env.PyDict_SetItem(m, g, id, U)
	a = m.M
	ie = qP
cA:
	ig = 0
	if ig <= ie {
		goto cB
	}
	h = 47
	i = ig
	j = g
	k = U
	goto b
cz:
	qQ = m.Env.PyObject_SetItem(m, g, id, U)
	a = m.M
	ie = qQ
	goto cA
cB:
	ih = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ih {
		goto aV
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ii
	if ii != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aV:
	ij = 38
	ik = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[229])))
	qS = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[166])))
	aJ = Fn8193(m, qR, qS, g)
	a = m.M
	if aJ == 0 {
		en = ij
		goto z
	}
	qT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	il = 0
	im = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[163])))
	qV = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[229])))
	qW = m.Env.PyDict_SetItem(m, qU, qV, aJ)
	a = m.M
	if qW < il {
		ek = ij
		el = il
		em = aJ
		goto A
	}
	in = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < in {
		goto aW
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = io
	if io != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aW:
	ip = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ip {
		goto n
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iq
	if iq == 0 {
		d3 = g
		goto F
	}
	goto n
cn:
	qZ = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[210])))
	q0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	is = *(*int32)(unsafe.Add(a, uint32(q0)+72))
	if is == 0 {
		goto cC
	}
	q1 = m.T0[is].(func(*base.Module, int32, int32) int32)(m, an, ir)
	a = m.M
	aK = q1
cD:
	if aK != 0 {
		goto cE
	}
	it = 0
	h = 61
	i = it
	j = an
	k = it
	goto b
cC:
	q2 = m.Env.PyObject_GetAttr(m, an, ir)
	a = m.M
	aK = q2
	goto cD
cE:
	iu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iu {
		goto aX
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iv
	if iv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aX:
	dQ = 0
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[245])))
	q5 = m.Env.PyObject_RichCompare(m, aK, q4, int32(5))
	a = m.M
	iw = Fn8190(m, q5)
	a = m.M
	if !(dQ <= iw) {
		B = 61
		C = dQ
		D = aK
		goto e
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ix {
		goto aY
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iy
	if iy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aY:
	if iw == 0 {
		goto cF
	}
	b3 = 0
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[246])))
	bm = Fn8187(m, q7, b3, b3, b3, b3)
	a = m.M
	if bm != 0 {
		goto cG
	}
	b = 1
	c = 62
	goto a
cF:
	jK = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[229])))
	sP = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[227])))
	e = Fn8192(m, sO, sP)
	a = m.M
	if e != 0 {
		goto cH
	}
	b = 1
	c = 138
	goto a
cG:
	iz = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[163])))
	q9 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[246])))
	ra = m.Env.PyDict_SetItem(m, q8, q9, bm)
	a = m.M
	if !(0 <= ra) {
		B = 62
		C = b3
		D = bm
		goto e
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iA {
		goto aZ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iB
	if iB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aZ:
	b4 = 0
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[247])))
	bn = Fn8187(m, rc, b4, b4, b4, b4)
	a = m.M
	if bn == 0 {
		b = 1
		c = 63
		goto a
	}
	iC = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[163])))
	re = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[247])))
	rf = m.Env.PyDict_SetItem(m, rd, re, bn)
	a = m.M
	if !(0 <= rf) {
		B = 63
		C = b4
		D = bn
		goto e
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iD {
		goto a0
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iE
	if iE != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a0:
	dR = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[163])))
	rh = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[248])))
	ri = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[171])))
	rj = m.Env.PyDict_SetItem(m, rg, rh, ri)
	a = m.M
	if !(0 <= rj) {
		b = 1
		c = 65
		goto a
	}
	dS = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[163])))
	rl = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[249])))
	rm = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[169])))
	rn = m.Env.PyDict_SetItem(m, rk, rl, rm)
	a = m.M
	if !(0 <= rn) {
		b = 1
		c = 66
		goto a
	}
	dT = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[163])))
	rp = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[250])))
	rq = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[170])))
	rr = m.Env.PyDict_SetItem(m, ro, rp, rq)
	a = m.M
	if !(0 <= rr) {
		b = 1
		c = 67
		goto a
	}
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[250])))
	aL = Fn8189(m, rt)
	a = m.M
	if aL == 0 {
		b = 1
		c = 68
		goto a
	}
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[248])))
	bo = Fn8189(m, rv)
	a = m.M
	if bo == 0 {
		B = 68
		C = 0
		D = aL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aL
	bp = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if bp == 0 {
		h = 68
		i = 0
		j = bo
		k = aL
		goto b
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iF {
		goto a1
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iG
	if iG != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a1:
	iH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iH {
		goto a2
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iI
	if iI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
a2:
	cV = 0
	iJ = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[163])))
	rx = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[251])))
	ry = m.Env.PyDict_SetItem(m, rw, rx, bp)
	a = m.M
	if !(cV <= ry) {
		l = 68
		n = bp
		o = cV
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iK {
		goto a3
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iL
	if iL != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a3:
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[249])))
	aM = Fn8189(m, rA)
	a = m.M
	if aM == 0 {
		b = 1
		c = 69
		goto a
	}
	iM = 69
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[248])))
	bq = Fn8189(m, rC)
	a = m.M
	if bq == 0 {
		l = iM
		n = aM
		o = cV
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aM
	br = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if br == 0 {
		aU = iM
		aV = aM
		aW = cV
		aX = bq
		goto l
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iN {
		goto a4
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iO
	if iO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a4:
	iP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iP {
		goto a5
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iQ
	if iQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a5:
	iR = 0
	iS = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[163])))
	rE = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[252])))
	rF = m.Env.PyDict_SetItem(m, rD, rE, br)
	a = m.M
	if !(iR <= rF) {
		B = 69
		C = iR
		D = br
		goto e
	}
	iT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iT {
		goto a6
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iU
	if iU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a6:
	iV = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[253])))
	rH = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[254])))
	bs = Fn8194(m, rG, rH)
	a = m.M
	if bs == 0 {
		b = 1
		c = 71
		goto a
	}
	dU = 0
	iW = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[163])))
	rJ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[255])))
	rK = m.Env.PyDict_SetItem(m, rI, rJ, bs)
	a = m.M
	if !(dU <= rK) {
		B = 71
		C = dU
		D = bs
		goto e
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iX {
		goto a7
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iY
	if iY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a7:
	iZ = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[229])))
	rM = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[227])))
	f = Fn8192(m, rL, rM)
	a = m.M
	if f == 0 {
		b = 1
		c = 100
		goto a
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		lT = dU
		goto ag
	}
	i0 = 0
	i1 = 100
	i2 = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[230])))
	rO = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[231])))
	rP = m.Env.PyDict_SetItem(m, V, rN, rO)
	a = m.M
	if rP < i0 {
		x = i1
		y = f
		z = i0
		A = V
		goto f
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rR = m.G9
	rS = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[232])))
	if rQ != rR {
		goto cI
	}
	rT = m.Env.PyDict_SetItem(m, f, i3, V)
	a = m.M
	i4 = rT
cJ:
	i5 = 0
	if i4 < i5 {
		x = i1
		y = f
		z = i5
		A = V
		goto f
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i6 {
		goto a8
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i7
	if i7 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	rV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rW = m.G9
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[169])))
	ja = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[230])))
	if rV != rW {
		goto cK
	}
	rX = m.Env.PyDict_SetItem(m, f, ja, i9)
	a = m.M
	jb = rX
cL:
	dV = 0
	if dV <= jb {
		goto cM
	}
	F = 101
	G = f
	H = dV
	goto g
cI:
	rU = m.Env.PyObject_SetItem(m, f, i3, V)
	a = m.M
	i4 = rU
	goto cJ
cK:
	rY = m.Env.PyObject_SetItem(m, f, ja, i9)
	a = m.M
	jb = rY
	goto cL
cM:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		F = 103
		G = f
		H = dV
		goto g
	}
	jc = 0
	jd = 103
	je = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[224])))
	r0 = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[233])))
	r1 = m.Env.PyDict_SetItem(m, W, rZ, r0)
	a = m.M
	if r1 < jc {
		x = jd
		y = f
		z = jc
		A = W
		goto f
	}
	dW = 0
	b5 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[234])))
	r3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[227])))
	r4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[163])))
	r5 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[256])))
	X = Fn8191(m, b5+794592, dW, r2, r3, r4, r5)
	a = m.M
	if X == dW {
		x = jd
		y = f
		z = dW
		A = W
		goto f
	}
	r6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	if b6 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	r7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r8 = m.G9
	r9 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[236])))
	if r7 != r8 {
		goto cN
	}
	sa = m.Env.PyDict_SetItem(m, f, jf, X)
	a = m.M
	jg = sa
cO:
	jh = 0
	if jh <= jg {
		goto cP
	}
	cY = 103
	cZ = X
	c0 = f
	c1 = jh
	goto v
cN:
	sb = m.Env.PyObject_SetItem(m, f, jf, X)
	a = m.M
	jg = sb
	goto cO
cP:
	ji = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ji {
		goto a9
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jj
	if jj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a9:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		F = 110
		G = f
		H = 0
		goto g
	}
	jk = 0
	jl = 110
	jm = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[224])))
	sd = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[233])))
	se = m.Env.PyDict_SetItem(m, Y, sc, sd)
	a = m.M
	if se < jk {
		ar = jl
		as = Y
		at = f
		au = jk
		goto k
	}
	dX = 0
	b7 = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[237])))
	sg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[227])))
	sh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[163])))
	si = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[257])))
	Z = Fn8191(m, b7+794608, dX, sf, sg, sh, si)
	a = m.M
	if Z == dX {
		ar = jl
		as = Y
		at = f
		au = dX
		goto k
	}
	sj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Y
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8 + 1
	if b8 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	sk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sl = m.G9
	sm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[239])))
	if sk != sl {
		goto cQ
	}
	sn = m.Env.PyDict_SetItem(m, f, jn, Z)
	a = m.M
	jo = sn
cR:
	jp = 0
	if jp <= jo {
		goto cS
	}
	h = 110
	i = jp
	j = Z
	k = f
	goto b
cQ:
	so = m.Env.PyObject_SetItem(m, f, jn, Z)
	a = m.M
	jo = so
	goto cR
cS:
	jq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jq {
		goto ba
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jr
	if jr != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		F = 114
		G = f
		H = 0
		goto g
	}
	js = 0
	cW = 114
	jt = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[220])))
	sq = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[240])))
	sr = m.Env.PyDict_SetItem(m, u, sp, sq)
	a = m.M
	if sr < js {
		x = cW
		y = f
		z = js
		A = u
		goto f
	}
	ju = 0
	jv = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[222])))
	st = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[223])))
	su = m.Env.PyDict_SetItem(m, u, ss, st)
	a = m.M
	if su < ju {
		x = cW
		y = f
		z = ju
		A = u
		goto f
	}
	jw = 0
	jx = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[224])))
	sw = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[241])))
	sx = m.Env.PyDict_SetItem(m, u, sv, sw)
	a = m.M
	if sx < jw {
		x = cW
		y = f
		z = jw
		A = u
		goto f
	}
	dY = 0
	b9 = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[242])))
	sz = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[227])))
	sA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[163])))
	sB = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[258])))
	aa = Fn8191(m, b9+794624, dY, sy, sz, sA, sB)
	a = m.M
	if aa == dY {
		x = cW
		y = f
		z = dY
		A = u
		goto f
	}
	sC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = u
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ca + 1
	if ca == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	sD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sE = m.G9
	sF = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[244])))
	if sD != sE {
		goto cT
	}
	sG = m.Env.PyDict_SetItem(m, f, jy, aa)
	a = m.M
	jz = sG
cU:
	jA = 0
	if jA <= jz {
		goto cV
	}
	cY = 114
	cZ = aa
	c0 = f
	c1 = jA
	goto v
cT:
	sH = m.Env.PyObject_SetItem(m, f, jy, aa)
	a = m.M
	jz = sH
	goto cU
cV:
	jB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jB {
		goto bb
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jC
	if jC != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bb:
	jD = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[229])))
	sJ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[166])))
	aN = Fn8193(m, sI, sJ, f)
	a = m.M
	if aN == 0 {
		lT = 0
		goto ag
	}
	sK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	jE = 0
	jF = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[163])))
	sM = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[229])))
	sN = m.Env.PyDict_SetItem(m, sL, sM, aN)
	a = m.M
	if !(jE <= sN) {
		cY = 100
		cZ = aN
		c0 = f
		c1 = jE
		goto v
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jG {
		goto bc
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jH
	if jH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bc:
	jI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jI {
		goto n
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jJ
	if jJ == 0 {
		d3 = f
		goto F
	}
	goto n
cH:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		F = 138
		G = e
		H = dQ
		goto g
	}
	jL = 0
	jM = 138
	jN = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[230])))
	sR = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[231])))
	sS = m.Env.PyDict_SetItem(m, ab, sQ, sR)
	a = m.M
	if sS < jL {
		ar = jM
		as = ab
		at = e
		au = jL
		goto k
	}
	sT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sU = m.G9
	sV = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[232])))
	if sT != sU {
		goto cW
	}
	sW = m.Env.PyDict_SetItem(m, e, jO, ab)
	a = m.M
	jP = sW
cX:
	jQ = 0
	if jP < jQ {
		ar = jM
		as = ab
		at = e
		au = jQ
		goto k
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jR {
		goto bd
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jS
	if jS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bd:
	sY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sZ = m.G9
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[169])))
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[230])))
	if sY != sZ {
		goto cY
	}
	s0 = m.Env.PyDict_SetItem(m, e, jV, jU)
	a = m.M
	jW = s0
cZ:
	dZ = 0
	if dZ <= jW {
		goto c0
	}
	F = 139
	G = e
	H = dZ
	goto g
cW:
	sX = m.Env.PyObject_SetItem(m, e, jO, ab)
	a = m.M
	jP = sX
	goto cX
cY:
	s1 = m.Env.PyObject_SetItem(m, e, jV, jU)
	a = m.M
	jW = s1
	goto cZ
c0:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		F = 141
		G = e
		H = dZ
		goto g
	}
	jX = 0
	jY = 141
	jZ = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[224])))
	s3 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[233])))
	s4 = m.Env.PyDict_SetItem(m, ac, s2, s3)
	a = m.M
	if s4 < jX {
		ar = jY
		as = ac
		at = e
		au = jX
		goto k
	}
	d0 = 0
	cb = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[234])))
	s6 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[227])))
	s7 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[163])))
	s8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[259])))
	ad = Fn8191(m, cb+794640, d0, s5, s6, s7, s8)
	a = m.M
	if ad == d0 {
		ar = jY
		as = ac
		at = e
		au = d0
		goto k
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = ac
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cc {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cc + 1
	if cc == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	ta = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tb = m.G9
	tc = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[236])))
	if ta != tb {
		goto c1
	}
	td = m.Env.PyDict_SetItem(m, e, j0, ad)
	a = m.M
	j1 = td
c2:
	j2 = 0
	if j2 <= j1 {
		goto c3
	}
	h = 141
	i = j2
	j = ad
	k = e
	goto b
c1:
	te = m.Env.PyObject_SetItem(m, e, j0, ad)
	a = m.M
	j1 = te
	goto c2
c3:
	j3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < j3 {
		goto be
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = j4
	if j4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
be:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		F = 144
		G = e
		H = 0
		goto g
	}
	j5 = 0
	cX = 144
	j6 = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[220])))
	tg = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[240])))
	th = m.Env.PyDict_SetItem(m, v, tf, tg)
	a = m.M
	if th < j5 {
		x = cX
		y = e
		z = j5
		A = v
		goto f
	}
	j7 = 0
	j8 = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[222])))
	tj = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[223])))
	tk = m.Env.PyDict_SetItem(m, v, ti, tj)
	a = m.M
	if tk < j7 {
		x = cX
		y = e
		z = j7
		A = v
		goto f
	}
	j9 = 0
	ka = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[224])))
	tm = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[241])))
	tn = m.Env.PyDict_SetItem(m, v, tl, tm)
	a = m.M
	if tn < j9 {
		x = cX
		y = e
		z = j9
		A = v
		goto f
	}
	d1 = 0
	cd = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[242])))
	tp = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[227])))
	tq = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[163])))
	tr = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[260])))
	ae = Fn8191(m, cd+794656, d1, to, tp, tq, tr)
	a = m.M
	if ae == d1 {
		x = cX
		y = e
		z = d1
		A = v
		goto f
	}
	ts = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = v
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ce + 1
	if ce == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	tt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tu = m.G9
	tv = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[244])))
	if tt != tu {
		goto c4
	}
	tw = m.Env.PyDict_SetItem(m, e, kb, ae)
	a = m.M
	kc = tw
c5:
	kd = 0
	if kd <= kc {
		goto c6
	}
	cY = 144
	cZ = ae
	c0 = e
	c1 = kd
	goto v
c4:
	tx = m.Env.PyObject_SetItem(m, e, kb, ae)
	a = m.M
	kc = tx
	goto c5
c6:
	ke = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ke {
		goto bf
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kf
	if kf != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bf:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		F = 151
		G = e
		H = 0
		goto g
	}
	kg = 0
	kh = 151
	ki = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[224])))
	tz = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[233])))
	tA = m.Env.PyDict_SetItem(m, af, ty, tz)
	a = m.M
	if tA < kg {
		ar = kh
		as = af
		at = e
		au = kg
		goto k
	}
	d2 = 0
	cf = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[237])))
	tC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[227])))
	tD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[163])))
	tE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[261])))
	ag = Fn8191(m, cf+794672, d2, tB, tC, tD, tE)
	a = m.M
	if ag == d2 {
		ar = kh
		as = af
		at = e
		au = d2
		goto k
	}
	tF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = af
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cg + 1
	if cg == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cg
	if cg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	tG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tH = m.G9
	tI = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[239])))
	if tG != tH {
		goto c7
	}
	tJ = m.Env.PyDict_SetItem(m, e, kj, ag)
	a = m.M
	kk = tJ
c8:
	kl = 0
	if kl <= kk {
		goto c9
	}
	h = 151
	i = kl
	j = ag
	k = e
	goto b
c7:
	tK = m.Env.PyObject_SetItem(m, e, kj, ag)
	a = m.M
	kk = tK
	goto c8
c9:
	km = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < km {
		goto bg
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kn
	if kn != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bg:
	ko = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[229])))
	tM = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[166])))
	aO = Fn8193(m, tL, tM, e)
	a = m.M
	if aO == 0 {
		F = 138
		G = e
		H = 0
		goto g
	}
	tN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	kp = 0
	kq = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[163])))
	tP = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[229])))
	tQ = m.Env.PyDict_SetItem(m, tO, tP, aO)
	a = m.M
	if !(kp <= tQ) {
		h = 138
		i = kp
		j = aO
		k = e
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kr {
		goto bh
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ks
	if ks != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bh:
	kt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kt {
		goto n
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ku
	if ku != 0 {
		goto n
	}
	d3 = e
	goto F
cm:
	d5 = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[163])))
	tW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[262])))
	tX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[177])))
	tY = m.Env.PyDict_SetItem(m, tV, tW, tX)
	a = m.M
	if !(0 <= tY) {
		b = 1
		c = 156
		goto a
	}
	kv = 160
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[195])))
	ch = Fn8189(m, t0)
	a = m.M
	if ch == 0 {
		b = 1
		c = kv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t2
	bt = Fn8195(m, ch, d+52, -2147483647)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kw {
		goto bi
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kx
	if kx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bi:
	if bt == 0 {
		b = 1
		c = kv
		goto a
	}
	ky = 0
	kz = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[163])))
	t4 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[241])))
	t5 = m.Env.PyDict_SetItem(m, t3, t4, bt)
	a = m.M
	if !(ky <= t5) {
		B = 160
		C = ky
		D = bt
		goto e
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kA {
		goto bj
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kB
	if kB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bj:
	kC = 161
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[212])))
	ci = Fn8189(m, t7)
	a = m.M
	if ci == 0 {
		b = 1
		c = kC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t9
	bu = Fn8195(m, ci, d+52, -2147483647)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kD {
		goto bk
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kE
	if kE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bk:
	if bu == 0 {
		b = 1
		c = kC
		goto a
	}
	kF = 0
	kG = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[163])))
	ub = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[263])))
	uc = m.Env.PyDict_SetItem(m, ua, ub, bu)
	a = m.M
	if !(kF <= uc) {
		B = 161
		C = kF
		D = bu
		goto e
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kH {
		goto bl
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kI
	if kI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bl:
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[207])))
	ao = Fn8189(m, ue)
	a = m.M
	if ao == 0 {
		goto ai
	}
	d6 = 0
	d7 = 163
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[189])))
	aP = Fn8189(m, ug)
	a = m.M
	if aP == 0 {
		lM = 0
		goto aj
	}
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[229])))
	bv = Fn8189(m, ui)
	a = m.M
	if bv == 0 {
		eg = d7
		eh = ao
		ei = aP
		ej = d6
		goto B
	}
	bw = Fn8196(m, aP, bv)
	a = m.M
	if bw == 0 {
		bB = d7
		bC = ao
		bD = 0
		bE = aP
		bF = bv
		bG = d6
		goto o
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kJ {
		goto bm
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kK
	if kK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bm:
	kL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kL {
		goto bn
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kM
	if kM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bn:
	cj = Fn8196(m, ao, bw)
	a = m.M
	if cj == 0 {
		lM = bw
		goto aj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kN {
		goto bo
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kO
	if kO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bo:
	kP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kP {
		goto bp
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kQ
	if kQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = uk
	bx = Fn8195(m, cj, d+52, -2147483647)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kR {
		goto bq
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kS
	if kS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bq:
	if bx == 0 {
		goto ai
	}
	kT = 0
	kU = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[163])))
	um = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[265])))
	un = m.Env.PyDict_SetItem(m, ul, um, bx)
	a = m.M
	if !(kT <= un) {
		B = 163
		C = kT
		D = bx
		goto e
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kV {
		goto br
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kW
	if kW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
br:
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[207])))
	aQ = Fn8189(m, up)
	a = m.M
	if aQ == 0 {
		goto ak
	}
	kX = 164
	kY = 0
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[204])))
	by = Fn8189(m, ur)
	a = m.M
	if by == 0 {
		h = kX
		i = 0
		j = aQ
		k = kY
		goto b
	}
	ck = Fn8196(m, aQ, by)
	a = m.M
	if ck == 0 {
		kZ = 0
		cs = kX
		ct = by
		cu = kZ
		cv = aQ
		cw = kZ
		cx = kY
		goto x
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < k0 {
		goto bs
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k1
	if k1 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bs:
	k2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < k2 {
		goto bt
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = k3
	if k3 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ut
	bz = Fn8195(m, ck, d+52, -2147483647)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < k4 {
		goto bu
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = k5
	if k5 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bu:
	if bz == 0 {
		goto ak
	}
	k6 = 0
	k7 = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[163])))
	uv = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[266])))
	uw = m.Env.PyDict_SetItem(m, uu, uv, bz)
	a = m.M
	if !(k6 <= uw) {
		B = 164
		C = k6
		D = bz
		goto e
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k8 {
		goto bv
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = k9
	if k9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bv:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		b = 1
		c = 167
		goto a
	}
	la = 0
	lb = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[267])))
	uy = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[268])))
	uz = m.Env.PyDict_SetItem(m, ah, ux, uy)
	a = m.M
	if uz < la {
		ef = la
		goto C
	}
	lc = 0
	ld = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[224])))
	uB = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[233])))
	uC = m.Env.PyDict_SetItem(m, ah, uA, uB)
	a = m.M
	if uC < lc {
		ef = lc
		goto C
	}
	d8 = 0
	cl = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[269])))
	uE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[227])))
	uF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[163])))
	uG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[270])))
	ap = Fn8191(m, cl+794688, d8, uD, uE, uF, uG)
	a = m.M
	if ap == d8 {
		ef = d8
		goto C
	}
	uH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = ah
	cm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cm {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm + 1
	if cm == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	le = 0
	lf = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[163])))
	uJ = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[269])))
	uK = m.Env.PyDict_SetItem(m, uI, uJ, ap)
	a = m.M
	if !(le <= uK) {
		l = 167
		n = ap
		o = le
		goto c
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lg {
		goto bw
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lh
	if lh != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bw:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = 1
		c = 174
		goto a
	}
	d9 = 0
	cn = 174
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[271])))
	uN = m.G5
	uO = m.Env.PyDict_SetItem(m, w, uM, uN)
	a = m.M
	if uO < d9 {
		ec = cn
		ed = w
		ee = d9
		goto D
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		ec = cn
		ed = w
		ee = d9
		goto D
	}
	li = 0
	lj = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[220])))
	uQ = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[272])))
	uR = m.Env.PyDict_SetItem(m, q, uP, uQ)
	a = m.M
	if uR < li {
		eb = li
		goto E
	}
	lk = 0
	ll = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[271])))
	uT = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[273])))
	uU = m.Env.PyDict_SetItem(m, q, uS, uT)
	a = m.M
	if uU < lk {
		eb = lk
		goto E
	}
	lm = 0
	ln = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[222])))
	uW = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[274])))
	uX = m.Env.PyDict_SetItem(m, q, uV, uW)
	a = m.M
	if uX < lm {
		eb = lm
		goto E
	}
	ea = 0
	lo = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[224])))
	uZ = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[241])))
	u0 = m.Env.PyDict_SetItem(m, q, uY, uZ)
	a = m.M
	if u0 < ea {
		eg = cn
		eh = w
		ei = ea
		ej = q
		goto B
	}
	co = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[275])))
	u2 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[227])))
	u3 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[163])))
	u4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[276])))
	ai = Fn8191(m, co+794704, 8, u1, u2, u3, u4)
	a = m.M
	if ai == 0 {
		eg = cn
		eh = w
		ei = ea
		ej = q
		goto B
	}
	u5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+68)) = w
	lp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lp {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = lp + 1
da:
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = q
	lq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lq {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = lq + 1
db:
	lr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lr {
		goto bx
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ls
	if ls != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bx:
	lt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lt {
		goto by
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lu
	if lu != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
by:
	lv = 0
	lw = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[163])))
	u7 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[275])))
	u8 = m.Env.PyDict_SetItem(m, u6, u7, ai)
	a = m.M
	if !(lv <= u8) {
		bM = 174
		bN = lv
		bO = ai
		goto r
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lx {
		goto bz
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ly
	if ly != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bz:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		b = 1
		c = 231
		goto a
	}
	lz = 231
	lA = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[224])))
	va = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[204])))
	vb = m.Env.PyDict_SetItem(m, aj, u9, va)
	a = m.M
	if !(0 <= vb) {
		bM = lz
		bN = 0
		bO = aj
		goto r
	}
	cp = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[277])))
	vd = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[227])))
	ve = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[163])))
	vf = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[278])))
	aq = Fn8191(m, cp+794720, 0, vc, vd, ve, vf)
	a = m.M
	if aq == 0 {
		bM = lz
		bN = 0
		bO = aj
		goto r
	}
	vg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = aj
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq + 1
	if cq == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
R:
	lB = 0
	lC = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[163])))
	vi = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[277])))
	vj = m.Env.PyDict_SetItem(m, vh, vi, aq)
	a = m.M
	if !(lB <= vj) {
		B = 231
		C = lB
		D = aq
		goto e
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lD {
		goto bA
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lE
	if lE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bA:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		goto d
	}
	lF = 0
	lG = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[163])))
	vl = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[279])))
	vm = m.Env.PyDict_SetItem(m, vk, vl, bA)
	a = m.M
	if !(lF <= vm) {
		B = 1
		C = lF
		D = bA
		goto e
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lH {
		goto h
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lI
	if lI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto h
bF:
	vu = m.Env.PyErr_Occurred(m)
	a = m.M
	if vu != 0 {
		goto h
	}
	vv = m.G1
	vw = m.G3
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	m.Env.PyErr_SetString(m, vx, vv+37540)
	a = m.M
	goto h
bH:
	mI = 0
	goto bI
}
func Fn10969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aQ, j9, b, dC, ka, kb, aR, cm, dD, dE, dF, kc, kd, ke, kf, kg int32
	var kh, ki, kj, dG, dH, kk, aS, dI, aT, cn, kl, aU, dJ, dK, j, km int32
	var co, dL, dM, cp, aV, aW, u, cq, c, cr, d, cs, e, ct, v, cu int32
	var w, cv, bc, cw, dN, dO, r, kn, cx, aB, ko, dP, cy, dQ, cz, dR int32
	var kp, W, f, i, dS, dT, kq, kr, k, dU, dV, bE, aX, dW, ks, kt int32
	var dX, dY, cA, dZ, ku, d0, cB, d1, d2, bd, kv, kw, kx, ky, cC, d3 int32
	var d4, kz, kA, kB, bF, d5, cD, d6, be, d7, s, d8, d9, cE, kC, cF int32
	var aY, ea, eb, ec, ed, kD, ee, ef, kE, kF, kG, kH, kI, eg, eh, ei int32
	var ej, ek, el, em, en, bf, l, eo, ep, eq, at, er, es, et, kJ, eu int32
	var kK, ev, kL, kM, x, kN, kO, kP, kQ, ew, ex, ey, ez, eA, eB, eC int32
	var eD, kR, cG, kS, bg, eE, eF, kT, kU, kV, eG, X, kW, eH, kX, eI int32
	var kY, kZ, z, eJ, eK, eL, k0, k1, bG, bH, eM, eN, eO, eP, bh, aZ int32
	var eQ, eR, k2, k3, bi, eS, eT, eU, eV, cH, eW, eX, eY, k4, a0, k5 int32
	var k6, k7, eZ, bj, e0, e1, e2, e3, e4, Y, e5, k8, k9, la, e6, e7 int32
	var lb, e8, e9, lc, ld, cI, fa, fb, le, fc, lf, lg, au, fd, fe, ff int32
	var lh, av, fg, li, lj, aC, fh, fi, fj, fk, fl, fm, fn, lk, aw, fo int32
	var ll, lm, bk, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, bI, bJ, bK, bL, bl, bm, A, B, C, D, bM, fE, fF, ax int32
	var E, g, h, fG, bN, fH, fI, fJ, fK, fL, bO, fM, fN, cJ, fO, ln int32
	var aD, ay, lo, fP, lp, lq, lr, ls, lt, cK, fQ, fR, cL, lu, fS, cM int32
	var fT, lv, lw, cN, fU, cO, fV, fW, cP, fX, fY, fZ, bP, f0, f1, f2 int32
	var bQ, f3, f4, f5, f6, f7, f8, f9, ga, cQ, lx, n, bn, ly, aE, lz int32
	var y, lA, lB, lC, bo, cR, cS, gb, gc, cT, cU, gd, cV, lD, cW, ge int32
	var lE, gf, cX, gg, cY, cZ, gh, gi, c0, gj, lF, t, bR, lG, lH, lI int32
	var lJ, gk, bS, aF, gl, gm, gn, lK, gp, lL, gq, gr, gs, bT, gt, gu int32
	var gv, gw, lM, gx, lN, gy, lO, lP, lQ, aG, az, lR, gz, lS, lT, lU int32
	var lV, lW, c1, gA, gB, c2, lX, gC, c3, gD, lY, lZ, c4, gE, p, gF int32
	var l9, gG, ma, gH, mb, mc, o, aA, gI, md, c5, me, bp, gJ, gK, mf int32
	var mg, mh, gL, Z, mi, gM, mj, gN, mk, ml, aH, gO, gP, c6, gQ, gR int32
	var gS, gT, mm, c7, mn, bq, gU, gV, mo, mp, mq, gW, aa, mr, gX, ms int32
	var gY, mt, mu, aI, gZ, g0, c8, g1, g2, g3, g4, g5, g6, g7, mv, c9 int32
	var mw, br, g8, g9, mx, my, mz, ha, ab, mA, hb, mB, hc, mC, mD, aJ int32
	var hd, he, hf, da, hg, hh, hi, hj, mE, db, mF, bs, hk, hl, mG, mH int32
	var mI, hm, ac, mJ, hn, mK, ho, mL, mM, aK, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, mN, mO, mP, bU, hy, hz, hA, hB, hC, dc, q, dd, hD int32
	var hE, mQ, mR, mS, bV, mT, mU, mV, hF, hG, mW, de, mX, bt, hH, hI int32
	var mY, mZ, m0, hJ, ad, m1, hK, m2, hL, m3, m4, ae, hM, hN, m5, m6 int32
	var df, dg, hO, hP, hQ, hR, hS, bu, a1, hT, a2, hU, hV, hW, hX, hY int32
	var hZ, m7, m8, m9, h0, h1, na, nb, bW, h2, h3, h4, h5, aL, h6, h7 int32
	var h8, h9, ia, nc, nd, bv, ib, ic, id, ne, nf, bX, ie, ig, ih, ii int32
	var ij, ik, il, im, ng, dh, nh, bw, in, io, ni, nj, nk, ip, af, nl int32
	var iq, nm, ir, nn, no, aM, is, it, iu, np, iv, nq, iw, nr, ns, a3 int32
	var nt, nu, bY, ix, iy, iz, iA, iB, iC, bx, iD, iE, iF, iG, bZ, iH int32
	var iI, iJ, b0, iK, iL, iM, b1, iN, iO, iP, b2, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, ag, ah, ai, aj, di, dj, dk, iY, iZ, i0, i1, i2, dl int32
	var by, dm, dn, do, b3, b4, b5, b6, F, G, aN, H, I, J, bz, b7 int32
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, ak, dp, nv, je, jf int32
	var dq, jg, bA, jh, dr, ji, jj, bB, bC, jk, jl, jm, b8, jn, jo, jp int32
	var jq, jr, js, a4, b9, ca, nw, nx, cb, jt, ju, jv, jw, jx, jy, ds int32
	var al, am, an, ao, ap, aq, jz, cc, jA, jB, jC, jD, jE, jF, dt, du int32
	var dv, dw, dx, K, L, N, O, P, dy, cd, ce, cf, cg, ch, ci, jG int32
	var ny, nz, nA, jH, jI, jJ, jK, jL, dz, dA, dB, bD, ar, as, a5, a6 int32
	var a7, a8, a9, ba, bb, cj, jM, jN, jO, jP, ck, jQ, jR, cl, jS, jT int32
	var jU, aO, aP, Q, R, S, T, U, V, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6 int32
	var nB, nC, j7, j8 int64
	var nD float64
	_, _, _, _ = ky, kB, kG, nx
	aQ = 0
	j9 = m.G0
	b = j9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	dC = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ka = m.G36
	kb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[280])))
	if dC != ka {
		goto bN
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cm&1 == 0 {
		goto bO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dD {
		aT = aR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dD + 1
	aT = aR
ay:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	kl = m.G53
	aU = Fn10786(m, kl, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	dJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
az:
	if aU == 0 {
		goto aA
	}
	j = m.Env.PyObject_GetIter(m, aU)
	a = m.M
	if j == 0 {
		goto aA
	}
	km = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(km)+112))
	if co != 0 {
		goto bP
	}
	dz = j
	dA = 177
	dB = cn
aB:
	bD = 0
	ar = b
	as = dz
	a5 = dA
	a6 = dB
	a7 = bD
	a8 = bD
	a9 = bD
	ba = bD
	bb = bD
h:
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+124))
	if cj == 0 {
		goto r
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jM {
		goto r
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jN
	if jN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
r:
	if as == 0 {
		goto s
	}
	jO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jO {
		goto s
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jP
	if jP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+120))
	if ck == 0 {
		goto t
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
t:
	cl = *(*int32)(unsafe.Add(a, uint32(ar)+116))
	if cl == 0 {
		goto u
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jS {
		goto u
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jT
	if jT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
u:
	jU = m.G1
	Fn10781(m, jU+50423, a5, jU+933)
	a = m.M
	aO = ar
	aP = 0
	Q = a6
	R = a7
	S = a8
	T = a9
	U = ba
	V = bb
e:
	if V == 0 {
		goto v
	}
	jV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jV {
		goto v
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jW
	if jW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	if U == 0 {
		goto w
	}
	jX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jX {
		goto w
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jY
	if jY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	if T == 0 {
		goto x
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jZ {
		goto x
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j0
	if j0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j1 {
		goto y
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j2
	if j2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j3 {
		goto z
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = j4
	if j4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if Q == 0 {
		goto A
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j5 {
		goto A
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j6
	if j6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	m.G0 = aO + 128
	return aP
i:
	if aS != 0 {
		aT = aS
		goto ay
	}
	dI = 0
	dz = dI
	dA = 177
	dB = dI
	goto aB
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if dE != 0 {
		goto bR
	}
	dH = dG
bS:
	kk = m.Env.PyLong_FromLong(m, dH+1)
	a = m.M
	aS = kk
	goto i
bN:
	kh = m.G35
	if dC != kh {
		goto bT
	}
	nD = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	ki = m.Env.PyFloat_FromDouble(m, base.F64_add(nD, float64(1)))
	a = m.M
	aS = ki
	goto i
bO:
	dE = cm & 2
	dF = int32(uint32(cm) >> 3)
	if dF == 1 {
		goto bQ
	}
	if dF != 2 {
		goto bU
	}
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+16)))
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+12)))
	j7 = nB<<30 | nC
	if dE != 0 {
		goto bV
	}
	j8 = j7
bW:
	kc = m.Env.PyLong_FromLongLong(m, j8+1)
	a = m.M
	aS = kc
	goto i
bU:
	kd = m.G36
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+48))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l5, aR)
	a = m.M
	aS = kg
	goto i
bV:
	j8 = 0 - j7
	goto bW
bT:
	kj = m.Env.PyNumber_Add(m, l5, aR)
	a = m.M
	aS = kj
	goto i
bR:
	dH = 0 - dG
	goto bS
aA:
	dz = 0
	dA = 177
	dB = cn
	goto aB
bP:
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto aC
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dM
	if dM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aC:
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	if cp != 0 {
		goto bX
	}
	aV = 0
	cd = aV
	ce = aV
	cf = aV
	cg = aV
	ch = aV
	ci = aV
bY:
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG == 0 {
		goto aD
	}
	ny = m.G22
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = Fn10832(m, jG, nz)
	a = m.M
	if nA != 0 {
		goto bZ
	}
	ar = b
	as = j
	a5 = 177
	a6 = cd
	a7 = ce
	a8 = cf
	a9 = cg
	ba = ch
	bb = ci
	goto h
bX:
	aW = 0
	cq = cp
	cr = aW
	cs = aW
	ct = aW
	cu = aW
	cv = aW
	cw = aW
	u = cq
	c = cr
	d = cs
	e = ct
	v = cu
	w = cv
	bc = cw
b0:
	if bc == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
B:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(r)+92))
	cx = kn
b1:
	aB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if aB == 0 {
		goto b2
	}
	ko = m.G5
	if aB != ko {
		goto b3
	}
b2:
	dP = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if dP != 0 {
		cx = dP
		goto b1
	}
	cy = 0
	W = cy
	f = cy
	i = cy
b4:
	dS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dS {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dS + 1
b5:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	k = m.Env.PyObject_VectorcallMethod(m, kr, b+48, int32(-2147483647), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dU {
		goto aE
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dV
	if dV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aE:
	bE = 0
	aX = 179
	if k == bE {
		A = bE
		B = aX
		C = v
		D = w
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ks = m.G21
	if dW == ks {
		goto b6
	}
	kt = m.G20
	if dW != kt {
		goto b7
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dX != 2 {
		bd = dX
		goto aF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dZ {
		d0 = dY
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dZ + 1
	ku = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d0 = ku
b8:
	cB = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d1 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d1 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	be = cA
aG:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if d7 <= 1073741823 {
		goto ca
	}
	bf = b + 124
	l = be
k:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = eo
	if w == eo {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto C
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if v == 0 {
		goto D
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto D
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = et
	kJ = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[282])))
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if ev == et {
		goto cb
	}
	kL = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, l0, eu)
	a = m.M
	x = kL
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	if x != 0 {
		goto cd
	}
	ax = 0
	E = 180
	g = at
	h = l
l:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == fG {
		goto E
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fH {
		goto E
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fI
	if fI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
E:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fJ
	if ax == fJ {
		goto F
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fK {
		goto F
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fL
	if fL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO == 0 {
		goto G
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fM {
		goto G
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fN
	if fN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
G:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	fO = *(*int32)(unsafe.Add(a, uint32(r)+88))
	ln = m.G81
	if fO != 0 {
		goto ce
	}
	n = 0
	bn = cJ
aH:
	ly = m.G80
	aE = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = m.G79
	if n == aE {
		aF = bn
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(lz)))
	if n == y {
		aF = bn
		goto H
	}
	lA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+84))
	if -1 < lB {
		goto aI
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if lC&64 == 0 {
		goto aI
	}
	if aE == 0 {
		goto cf
	}
	bo = 1
	if n == aE {
		t = bo
		goto a
	}
	if n == y {
		t = bo
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cR != 0 {
		goto cg
	}
	cS = n
ch:
	if cS == 0 {
		goto ci
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cS)+128))
	if gb != aE {
		cS = gb
		goto ch
	}
	t = bo
a:
	bR = t
I:
	gk = bR
	bS = bn
cj:
	if gk == 0 {
		goto ck
	}
	aF = bS
H:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = gl
	if aF == gl {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
J:
	lK = m.G5
	gp = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < gp {
		goto cl
	}
	lL = m.G5
	*(*int32)(unsafe.Add(a, uint32(lL))) = gp + 1
cl:
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gq {
		goto aJ
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gr
	if gr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aJ:
	gs = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = W
	if bT == 0 {
		goto K
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gt {
		goto K
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gu
	if gu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
K:
	if f == 0 {
		goto L
	}
	gv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gv {
		goto L
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gw
	if gw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	lM = m.G5
	if i == 0 {
		aO = b
		aP = lM
		Q = c
		R = d
		S = e
		T = g
		U = h
		V = u
		goto e
	}
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	lN = m.G5
	if 1073741823 < gx {
		aO = b
		aP = lN
		Q = c
		R = d
		S = e
		T = g
		U = h
		V = u
		goto e
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gy
	lO = m.G5
	if gy != 0 {
		aO = b
		aP = lO
		Q = c
		R = d
		S = e
		T = g
		U = h
		V = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	lP = m.G5
	aO = b
	aP = lP
	Q = c
	R = d
	S = e
	T = g
	U = h
	V = u
	goto e
cm:
	cd = K
	ce = L
	cf = N
	cg = O
	ch = P
	ci = u
	goto bY
b3:
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dQ + 1
cn:
	cz = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dR {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dR + 1
co:
	kp = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	W = aB
	f = cz
	i = kp
	goto b4
b:
	dy = m.T0[co].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dy
	if dy != 0 {
		cq = dy
		cr = K
		cs = L
		ct = N
		cu = O
		cv = P
		cw = u
		u = cq
		c = cr
		d = cs
		e = ct
		v = cu
		w = cv
		bc = cw
		goto b0
	}
	goto cm
M:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	K = dt
	L = du
	N = dv
	O = dw
	P = dx
	goto b
f:
	jz = *(*int32)(unsafe.Add(a, uint32(r)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = W
	if cc == 0 {
		goto N
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jA {
		goto N
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jB
	if jB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
N:
	if f == 0 {
		goto O
	}
	jC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jC {
		goto O
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jD
	if jD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if i == 0 {
		ar = b
		as = j
		a5 = al
		a6 = am
		a7 = an
		a8 = ao
		a9 = ap
		ba = aq
		bb = u
		goto h
	}
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jE {
		ar = b
		as = j
		a5 = al
		a6 = am
		a7 = an
		a8 = ao
		a9 = ap
		ba = aq
		bb = u
		goto h
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jF
	if jF != 0 {
		ar = b
		as = j
		a5 = al
		a6 = am
		a7 = an
		a8 = ao
		a9 = ap
		ba = aq
		bb = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ar = b
	as = j
	a5 = al
	a6 = am
	a7 = an
	a8 = ao
	a9 = ap
	ba = aq
	bb = u
	goto h
d:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bM == 0 {
		ax = A
		E = B
		g = C
		h = D
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fE {
		ax = A
		E = B
		g = C
		h = D
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fF
	if fF != 0 {
		ax = A
		E = B
		g = C
		h = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	ax = A
	E = B
	g = C
	h = D
	goto l
P:
	A = aY
	B = aX
	C = v
	D = w
	goto d
aK:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	bf = em
	l = en
	goto k
ca:
	ej = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	ek = b + 124
	if ej != 0 {
		bf = ek
		l = be
		goto k
	}
	el = k
	em = ek
	en = be
	goto aK
b7:
	s = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	if s == 0 {
		A = bE
		B = aX
		C = v
		D = w
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto aL
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	kC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kC)+112))
	aY = m.T0[cF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aY == cE {
		eb = cE
		goto cp
	}
	ea = m.T0[cF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	if ea != 0 {
		goto cq
	}
	eb = 1
cp:
	ec = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	kD = Fn10962(m)
	a = m.M
	if kD != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	ee = m.G1
	if aY != 0 {
		goto cr
	}
	ef = 30434
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ee + ef
	kE = m.G25
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, ee+59554, b+32)
	a = m.M
	goto P
ct:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d5 + 1
cu:
	cD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cD
	d6 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < d6 {
		be = bF
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = d6 + 1
	be = bF
	goto aG
aF:
	if bd < 3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kv = m.G1
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, kv+123429, b)
	a = m.M
	A = bE
	B = aX
	C = v
	D = w
	goto d
b6:
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d2 == 2 {
		goto ct
	}
	bd = d2
	goto aF
cv:
	cC = 0
	if bd < cC {
		A = cC
		B = aX
		C = v
		D = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	d3 = m.G1
	if bd == 1 {
		goto cw
	}
	d4 = 30434
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d3 + d4
	kz = m.G25
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, d3+59554, b+16)
	a = m.M
	A = cC
	B = aX
	C = v
	D = w
	goto d
cw:
	d4 = 123923
	goto cx
cq:
	kH = m.T0[cF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	kI = Fn10961(m, kH, 2)
	a = m.M
	if kI < 0 {
		goto P
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if eg <= 1073741823 {
		goto cy
	}
	bf = b + 116
	l = aY
	goto k
cr:
	ef = 123923
	goto cs
cy:
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	ei = b + 116
	if eh == 0 {
		el = s
		em = ei
		en = aY
		goto aK
	}
	bf = ei
	l = aY
	goto k
cb:
	kM = m.Env.PyObject_GetAttr(m, l0, eu)
	a = m.M
	x = kM
	goto cc
cd:
	kN = m.G31
	if x == kN {
		goto aN
	}
	kO = m.G30
	if x == kO {
		goto aN
	}
	kP = m.G5
	if x != kP {
		goto cz
	}
aN:
	kQ = m.G31
	ey = base.B2i32(x == kQ)
cA:
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ez {
		goto aO
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eA
	if eA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eB
	if ey == eB {
		goto cB
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eC
	eD = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[283])))
	cG = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[284])))
	kS = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kR, cG, kS)
	a = m.M
	if bg == eC {
		goto cC
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eE {
		X = bg
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eE + 1
	X = bg
aP:
	kW = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[285])))
	kX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if eI == 0 {
		goto cD
	}
	kY = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, X, eH)
	a = m.M
	z = kY
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	eJ = 181
	if z == 0 {
		bl = X
		bm = eJ
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aQ
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aQ:
	k0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k1 = m.G43
	if k0 == k1 {
		goto cF
	}
	bh = z
	aZ = 0
	eQ = -2147483644
	eR = b + 48 | 4
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k3
	bi = Fn10786(m, bh, eR, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	if aZ == 0 {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eS {
		goto Q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eT
	if eT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eU {
		goto aR
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eV
	if eV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aR:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	if bi == cH {
		bl = cH
		bm = eJ
		goto m
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eW {
		goto aS
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eX
	if eX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		a0 = l
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eY + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a0 = k4
cH:
	k5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[287])))
	eZ = 0
	bj = m.Env.PyObject_VectorcallMethod(m, k7, b+48, int32(-2147483646), eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	if a0 == eZ {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
R:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e2
	if bj != 0 {
		goto cI
	}
	bl = e2
	bm = 183
m:
	A = bl
	B = bm
	C = at
	D = l
	goto d
cz:
	ew = 0
	ex = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if ew <= ex {
		ey = ex
		goto cA
	}
	bl = ew
	bm = 180
	goto m
aT:
	bl = 0
	bm = 181
	goto m
cC:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto cJ
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, eF, kU)
	a = m.M
	if kV == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	eG = Fn10802(m, cG)
	a = m.M
	if eG == 0 {
		goto aT
	}
	X = eG
	goto aP
cD:
	kZ = m.Env.PyObject_GetAttr(m, X, eH)
	a = m.M
	z = kZ
	goto cE
cF:
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eM {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eM + 1
cK:
	eN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eN {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eN + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		goto aU
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	bh = bH
	aZ = bG
	eQ = 5
	eR = b + 48
	goto cG
cI:
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e3 {
		goto aV
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e4
	if e4 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aV:
	Y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	e5 = 212
	if Y == 0 {
		bI = e5
		bJ = c
		bK = d
		bL = e
		goto S
	}
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[288])))
	la = m.Env.PyDict_SetItem(m, Y, k9, at)
	a = m.M
	if la < 0 {
		bI = e5
		bJ = c
		bK = d
		bL = e
		goto S
	}
	if e == 0 {
		goto T
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	lb = m.G5
	if l8 == lb {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l8
	e8 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < e8 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = e8 + 1
cN:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l8
	cI = m.Env.PyObject_VectorcallMethod(m, ld, b+48, int32(-2147483647), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	fa = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < fa {
		goto aW
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = fb
	if fb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if cI != 0 {
		goto cO
	}
	bI = 213
	bJ = c
	bK = d
	bL = Y
S:
	al = bI
	am = bJ
	an = bK
	ao = bL
	ap = at
	aq = l
	goto f
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	if d == 0 {
		goto U
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fd {
		goto U
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fe
	if fe != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ff {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	lh = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	if av == 0 {
		goto cQ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fg {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fg + 1
cR:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[291])))
	aC = m.Env.PyObject_VectorcallMethod(m, lj, b+48, int32(-2147483640), av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	fh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fh {
		goto aY
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fi
	if fi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fj {
		goto aZ
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fk
	if fk != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if aC != 0 {
		goto cS
	}
cQ:
	fC = 214
	fD = c
cT:
	bI = fC
	bJ = fD
	bK = au
	bL = Y
	goto S
cM:
	le = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < fc {
		goto cU
	}
	lf = m.G5
	*(*int32)(unsafe.Add(a, uint32(lf))) = fc + 1
cU:
	lg = m.G5
	au = lg
	goto aX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	au = cI
	goto aX
cS:
	if c == 0 {
		goto V
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fn {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fn + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	lk = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	if aw == 0 {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fo {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fo + 1
cX:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[292])))
	bk = m.Env.PyObject_VectorcallMethod(m, lm, b+48, int32(-2147483646), aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fp {
		goto a0
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fq
	if fq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fr {
		goto a1
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fs
	if fs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bk != 0 {
		goto cY
	}
cW:
	fC = 217
	fD = aC
	goto cT
cY:
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		goto a2
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a2:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fv
	if f == fv {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if W == 0 {
		goto X
	}
	fy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fy {
		goto X
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fz
	if fz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	if i == 0 {
		goto a3
	}
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto a3
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	if fB != 0 {
		K = aC
		L = au
		N = Y
		O = at
		P = l
		goto b
	}
	dt = aC
	du = au
	dv = Y
	dw = at
	dx = l
	goto M
a3:
	K = aC
	L = au
	N = Y
	O = at
	P = l
	goto b
ce:
	aD = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ln)))
	if aD == ay {
		goto Y
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lo)+84))
	if fP&67108864 == 0 {
		goto cZ
	}
	lp = Fn10800(m, aD, ay)
	a = m.M
	cN = lp
a4:
	if cN == 0 {
		goto Z
	}
Y:
	fU = m.G1
	Fn10781(m, fU+50423, E, fU+933)
	a = m.M
	Fn10782(m, r, b+124, b+116, b+120)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a6:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fZ
	bP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bP == fZ {
		goto aa
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f0 {
		goto aa
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f1
	if f1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aa:
	f2 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = W
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f3
	if bQ == f3 {
		goto ab
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f4 {
		goto ab
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f5
	if f5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ab:
	if f == 0 {
		goto ac
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if i == 0 {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f8 {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f9
	if f9 == 0 {
		dt = c
		du = d
		dv = e
		dw = g
		dx = h
		goto M
	}
	K = c
	L = d
	N = e
	O = g
	P = h
	goto b
Z:
	ga = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if cQ == ga {
		n = ga
		bn = cJ
		goto aH
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	n = lx
	bn = cQ
	goto aH
cZ:
	lq = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+84))
	if -1 < lr {
		goto n
	}
	if -1 < fP {
		goto n
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if ls&1073741824 == 0 {
		goto n
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if lt&64 == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aD)+172))
	if cK == 0 {
		goto c0
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if fQ < 1 {
		goto Z
	}
	fR = fQ
	cL = cK + 16
c1:
	lu = *(*int32)(unsafe.Add(a, uint32(cL)))
	if lu == ay {
		goto Y
	}
	fS = fR + -1
	if fS == 0 {
		goto Z
	}
	fR = fS
	cL = cL + 4
	goto c1
n:
	lw = m.Env.PyErr_GivenExceptionMatches(m, aD, ay)
	a = m.M
	cN = lw
	goto a4
c0:
	cM = aD
c2:
	if cM == 0 {
		goto c3
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	if fT != ay {
		cM = fT
		goto c2
	}
	goto Y
c3:
	lv = m.G14
	cN = base.B2i32(ay == lv)
	goto a4
ck:
	lQ = m.G67
	if bS == 0 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	az = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if aG == az {
		goto ad
	}
	lR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(lR)+84))
	if gz&67108864 == 0 {
		goto c4
	}
	lS = Fn10800(m, aG, az)
	a = m.M
	c4 = lS
a7:
	if c4 == 0 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
ad:
	gE = m.G1
	Fn10781(m, gE+50423, E, gE+933)
	a = m.M
	Fn10782(m, r, b+120, b+116, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gF {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gF + 1
c5:
	l9 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[293])))
	ma = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if gH == 0 {
		goto c6
	}
	mb = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, p, gG)
	a = m.M
	o = mb
c7:
	aA = 193
	if o != 0 {
		goto c8
	}
	hy = 0
	hz = aA
c9:
	di = hy
	dj = hz
	dk = 0
a8:
	iY = di
	iZ = 0
	i0 = dj
	i1 = dk
da:
	i2 = 0
	F = iY
	G = iZ
	aN = i0
	H = i2
	I = i1
	J = i2
g:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	if H == b7 {
		goto ae
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i3 {
		goto ae
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i4
	if i4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	if G == 0 {
		goto af
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i5 {
		goto af
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i6
	if i6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if F == 0 {
		goto ag
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i7 {
		goto ag
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i8
	if i8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	if I == 0 {
		goto ah
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i9 {
		goto ah
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ja
	if ja != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	if J == 0 {
		goto ai
	}
	jb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jb {
		goto ai
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jc
	if jc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	jd = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(jd)))
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(jd))) = dp
	if ak == dp {
		goto db
	}
	nv = m.G5
	if ak != nv {
		goto dc
	}
db:
	if ak == 0 {
		goto aj
	}
	je = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < je {
		goto aj
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jf
	if jf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	ji = 0
	jj = dp
	bB = ji
	bC = ji
dd:
	Fn10782(m, bz, b+112, b+108, b+104)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jk {
		goto a9
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jl
	if jl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a9:
	jm = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jj
	if b8 == 0 {
		goto ak
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jn {
		goto ak
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jo
	if jo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ak:
	if bC == 0 {
		goto al
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jp {
		goto al
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jq
	if jq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
al:
	if bB == 0 {
		goto am
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jr {
		goto am
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = js
	if js != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
am:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca == 0 {
		goto ba
	}
	nw = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if nw == a4 {
		goto ba
	}
	nx = m.Env.PyException_SetTraceback(m, ca, a4)
	a = m.M
ba:
	cb = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	*(*int32)(unsafe.Add(a, uint32(bz)+88)) = ca
	if cb == 0 {
		goto an
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jt {
		goto an
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ju
	if ju != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
an:
	if b9 == 0 {
		goto ao
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jv {
		goto ao
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jw
	if jw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ao:
	if a4 == 0 {
		goto ap
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jx {
		goto ap
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jy
	if jy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ap:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ds
	al = aN
	am = c
	an = d
	ao = e
	ap = g
	aq = h
	goto f
aI:
	lG = m.Env.PyErr_GivenExceptionMatches(m, n, aE)
	a = m.M
	if lG == 0 {
		goto de
	}
	lH = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aF = lH
	goto H
cf:
	gf = 1
	if n == y {
		t = gf
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cX == 0 {
		goto df
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if 1 <= gg {
		goto dg
	}
	bR = 0
	goto I
ci:
	lD = m.G14
	if aE == lD {
		t = bo
		goto a
	}
	cW = n
dh:
	if cW == 0 {
		goto di
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if ge != y {
		cW = ge
		goto dh
	}
	t = bo
	goto a
cg:
	gc = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if !(1 <= gc) {
		bR = 0
		goto I
	}
	cT = cR + 16
	cU = gc + -1
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = base.B2i32(gd == aE) | base.B2i32(gd == y)
	if cV != 0 {
		t = cV
		goto a
	}
	if cU != 0 {
		cT = cT + 4
		cU = cU + -1
		goto dj
	}
	t = cV
	goto a
di:
	lE = m.G14
	bR = base.B2i32(y == lE)
	goto I
df:
	c0 = n
dk:
	if c0 == 0 {
		goto dl
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	if gj != y {
		c0 = gj
		goto dk
	}
	t = gf
	goto a
dg:
	cY = cX + 16
	cZ = gg + -1
dm:
	gh = *(*int32)(unsafe.Add(a, uint32(cY)))
	gi = base.B2i32(gh == y)
	if gh == y {
		t = gi
		goto a
	}
	if cZ != 0 {
		cY = cY + 4
		cZ = cZ + -1
		goto dm
	}
	t = gi
	goto a
dl:
	lF = m.G14
	t = base.B2i32(y == lF)
	goto a
de:
	lI = m.Env.PyErr_GivenExceptionMatches(m, n, y)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	gk = lI
	bS = lJ
	goto cj
c4:
	lT = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+84))
	if -1 < lU {
		goto o
	}
	if -1 < gz {
		goto o
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if lV&1073741824 == 0 {
		goto o
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if lW&64 == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if c1 == 0 {
		goto dn
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if gA < 1 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
	gB = gA
	c2 = c1 + 16
do:
	lX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if lX == az {
		goto ad
	}
	gC = gB + -1
	if gC == 0 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
	gB = gC
	c2 = c2 + 4
	goto do
o:
	lZ = m.Env.PyErr_GivenExceptionMatches(m, aG, az)
	a = m.M
	c4 = lZ
	goto a7
dn:
	c3 = aG
dp:
	if c3 == 0 {
		goto dq
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if gD != az {
		c3 = gD
		goto dp
	}
	goto ad
dq:
	lY = m.G14
	c4 = base.B2i32(az == lY)
	goto a7
c6:
	mc = m.Env.PyObject_GetAttr(m, p, gG)
	a = m.M
	o = mc
	goto c7
p:
	F = b3
	G = b4
	aN = b5
	H = 0
	I = b6
	J = o
	goto g
aq:
	b3 = dn
	b4 = do
	b5 = aA
	b6 = 0
	goto p
j:
	dm = 0
	b3 = dm
	b4 = dm
	b5 = by
	b6 = dm
	goto p
bb:
	by = 194
	goto j
bc:
	dl = 0
	b3 = dl
	b4 = dl
	b5 = 194
	b6 = dl
	goto p
q:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hC {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hC + 1
dr:
	dc = 199
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto ds
	}
	dd = 0
	ag = dd
	ah = dd
	ai = dc
	aj = dd
c:
	F = ag
	G = ah
	aN = ai
	H = l0
	I = aj
	J = 0
	goto g
ar:
	hA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hA {
		goto q
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hB
	if hB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto q
c8:
	gI = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[283])))
	c5 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[293])))
	me = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, md, c5, me)
	a = m.M
	if bp == 0 {
		goto dt
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gJ {
		Z = bp
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gJ + 1
	Z = bp
bd:
	mi = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[294])))
	mj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if gN == 0 {
		goto du
	}
	mk = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, Z, gM)
	a = m.M
	aH = mk
dv:
	if aH != 0 {
		goto dw
	}
	g2 = 0
	g3 = Z
dx:
	g4 = 0
	F = g2
	G = g4
	aN = aA
	H = g3
	I = g4
	J = o
	goto g
dt:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK == 0 {
		goto dy
	}
	mf = m.G11
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_GivenExceptionMatches(m, gK, mg)
	a = m.M
	if mh == 0 {
		by = aA
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	gL = Fn10802(m, c5)
	a = m.M
	if gL == 0 {
		by = aA
		goto j
	}
	Z = gL
	goto bd
du:
	ml = m.Env.PyObject_GetAttr(m, Z, gM)
	a = m.M
	aH = ml
	goto dv
dz:
	g5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g5 {
		goto be
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g6
	if g6 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	if g1 != 0 {
		goto ar
	}
	g7 = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[283])))
	c9 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[293])))
	mw = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, mv, c9, mw)
	a = m.M
	if br == 0 {
		goto dA
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g8 {
		ab = br
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = g8 + 1
	ab = br
bf:
	mA = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[295])))
	mB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if hc == 0 {
		goto dB
	}
	mC = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, ab, hb)
	a = m.M
	aJ = mC
dC:
	if aJ != 0 {
		goto dD
	}
	hd = 0
	F = c8
	G = hd
	aN = 194
	H = ab
	I = hd
	J = o
	goto g
dw:
	gO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gO {
		goto bg
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gP
	if gP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bg:
	c6 = 0
	gQ = Fn10970(m, o, aH)
	a = m.M
	if gQ < c6 {
		dn = c6
		do = aH
		goto aq
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gR {
		goto bh
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gS
	if gS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bh:
	if gQ != 0 {
		goto ar
	}
	gT = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[283])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[293])))
	mn = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, mm, c7, mn)
	a = m.M
	if bq == 0 {
		goto dE
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gU {
		aa = bq
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gU + 1
	aa = bq
bi:
	mr = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[296])))
	ms = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gY == 0 {
		goto dF
	}
	mt = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, aa, gX)
	a = m.M
	aI = mt
dG:
	if aI == 0 {
		dn = c6
		do = aa
		goto aq
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gZ {
		goto bj
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g0
	if g0 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bj:
	c8 = 0
	g1 = Fn10970(m, o, aI)
	a = m.M
	if c8 <= g1 {
		goto dz
	}
	g2 = c8
	g3 = aI
	goto dx
dE:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto dH
	}
	mo = m.G11
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, gV, mp)
	a = m.M
	if mq == 0 {
		by = aA
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	gW = Fn10802(m, c7)
	a = m.M
	if gW == 0 {
		by = aA
		goto j
	}
	aa = gW
	goto bi
dF:
	mu = m.Env.PyObject_GetAttr(m, aa, gX)
	a = m.M
	aI = mu
	goto dG
dA:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dI
	}
	mx = m.G11
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_GivenExceptionMatches(m, g9, my)
	a = m.M
	if mz == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	ha = Fn10802(m, c9)
	a = m.M
	if ha == 0 {
		goto bb
	}
	ab = ha
	goto bf
dB:
	mD = m.Env.PyObject_GetAttr(m, ab, hb)
	a = m.M
	aJ = mD
	goto dC
dD:
	he = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < he {
		goto bk
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hf
	if hf != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	da = 0
	hg = Fn10970(m, o, aJ)
	a = m.M
	if hg < da {
		dn = da
		do = aJ
		goto aq
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hh {
		goto bl
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hi
	if hi != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bl:
	if hg != 0 {
		goto ar
	}
	hj = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[283])))
	db = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[293])))
	mF = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, mE, db, mF)
	a = m.M
	if bs == 0 {
		goto dJ
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hk {
		ac = bs
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk + 1
	ac = bs
bm:
	mJ = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[297])))
	mK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if ho == 0 {
		goto dK
	}
	mL = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, ac, hn)
	a = m.M
	aK = mL
dL:
	if aK != 0 {
		goto dM
	}
	b3 = da
	b4 = ac
	b5 = 194
	b6 = 0
	goto p
dJ:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto dN
	}
	mG = m.G11
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hl, mH)
	a = m.M
	if mI == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	hm = Fn10802(m, db)
	a = m.M
	if hm == 0 {
		goto bc
	}
	ac = hm
	goto bm
dK:
	mM = m.Env.PyObject_GetAttr(m, ac, hn)
	a = m.M
	aK = mM
	goto dL
dM:
	hp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hp {
		goto bn
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hq
	if hq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bn:
	hr = 0
	hs = Fn10970(m, o, aK)
	a = m.M
	if !(hr <= hs) {
		ht = 0
		F = ht
		G = hr
		aN = aA
		H = aK
		I = ht
		J = o
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bo:
	hw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bp:
	if hs != 0 {
		goto q
	}
	mN = m.Env.PyThreadState_Get(m)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10827(m, mN, mO, p, mP)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	hy = bU
	hz = 210
	goto c9
ds:
	hD = 0
	hE = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[298])))
	mR = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[299])))
	mS = m.Env.PyDict_SetItem(m, q, mQ, mR)
	a = m.M
	if mS < hD {
		hF = hD
		goto dO
	}
	bV = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[300])))
	mV = m.Env.PyDict_SetItem(m, q, mU, p)
	a = m.M
	if bV <= mV {
		goto dP
	}
	hF = bV
dO:
	ag = hF
	ah = q
	ai = dc
	aj = 0
	goto c
dP:
	hG = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[283])))
	de = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[301])))
	mX = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mW, de, mX)
	a = m.M
	if bt == 0 {
		goto dQ
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hH {
		ad = bt
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hH + 1
	ad = bt
bq:
	m1 = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[302])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if hL == 0 {
		goto dR
	}
	m3 = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, ad, hK)
	a = m.M
	ae = m3
dS:
	if ae != 0 {
		goto dT
	}
	ag = bV
	ah = q
	ai = 201
	aj = ad
	goto c
br:
	ag = bV
	ah = q
	ai = 201
	aj = 0
	goto c
dQ:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto dU
	}
	mY = m.G11
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, hI, mZ)
	a = m.M
	if m0 == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	hJ = Fn10802(m, de)
	a = m.M
	if hJ == 0 {
		goto br
	}
	ad = hJ
	goto bq
dR:
	m4 = m.Env.PyObject_GetAttr(m, ad, hK)
	a = m.M
	ae = m4
	goto dS
dT:
	hM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bs:
	m5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m6 = m.G43
	if m5 == m6 {
		goto dV
	}
	hS = -2147483647
	bu = ae
	a1 = 0
	hT = b + 52
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = Fn10786(m, bu, hT, hS)
	a = m.M
	if a1 == 0 {
		goto as
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hU {
		goto as
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hV
	if hV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
as:
	hW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hW {
		goto bt
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hX
	if hX != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	if a2 != 0 {
		goto dX
	}
	hY = 0
	ag = hY
	ah = q
	ai = 201
	aj = hY
	goto c
dV:
	df = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hO {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hO + 1
dY:
	hP = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hP {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hP + 1
dZ:
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hQ {
		goto bu
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hR
	if hR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bu:
	hS = 2
	bu = df
	a1 = dg
	hT = b + 48
	goto dW
dX:
	hZ = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[303])))
	m9 = m.Env.PyDict_SetItem(m, q, m8, a2)
	a = m.M
	if m9 < hZ {
		ag = a2
		ah = q
		ai = dc
		aj = hZ
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h0 {
		goto bv
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h1
	if h1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	bW = m.Env.PyObject_VectorcallMethod(m, nb, b+48, int32(-2147483646), int32(0))
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h2 {
		goto bw
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3
	if h3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bw:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h4 {
		goto bx
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h5
	if h5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bx:
	aL = 0
	if bW == 0 {
		di = 0
		dj = 198
		dk = aL
		goto a8
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h6 {
		goto by
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h7
	if h7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
by:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h8 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h8 + 1
d0:
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h9 + 1
d1:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ia
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bv = m.Env.PyObject_VectorcallMethod(m, nd, b+48, int32(-2147483647), ia)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ib {
		goto bz
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ic
	if ic != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bz:
	id = 203
	if bv == 0 {
		iY = 0
		iZ = l0
		i0 = id
		i1 = aL
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	bX = m.Env.PyObject_VectorcallMethod(m, nf, b+48, int32(-2147483646), int32(0))
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ie {
		goto bA
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ig
	if ig != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bA:
	ih = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ih {
		goto bB
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ii
	if ii != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bB:
	if bX == 0 {
		di = 0
		dj = id
		dk = aL
		goto a8
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ij {
		goto bC
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ik
	if ik != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bC:
	il = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < il {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = il + 1
d2:
	im = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[283])))
	dh = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[307])))
	nh = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ng, dh, nh)
	a = m.M
	if bw == 0 {
		goto d3
	}
	in = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < in {
		af = bw
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = in + 1
	af = bw
bD:
	nl = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[308])))
	nm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if ir == 0 {
		goto d4
	}
	nn = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, af, iq)
	a = m.M
	aM = nn
d5:
	is = 204
	if aM != 0 {
		goto d6
	}
	ag = 0
	ah = af
	ai = is
	aj = aL
	goto c
bE:
	iX = 0
	ag = iX
	ah = iX
	ai = 204
	aj = aL
	goto c
d3:
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto d7
	}
	ni = m.G11
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, io, nj)
	a = m.M
	if nk == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	ip = Fn10802(m, dh)
	a = m.M
	if ip == 0 {
		goto bE
	}
	af = ip
	goto bD
d4:
	no = m.Env.PyObject_GetAttr(m, af, iq)
	a = m.M
	aM = no
	goto d5
d6:
	it = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < it {
		goto bF
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iu
	if iu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bF:
	np = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[309])))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if iw == 0 {
		goto d8
	}
	nr = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, l0, iv)
	a = m.M
	a3 = nr
d9:
	if a3 != 0 {
		goto ea
	}
	ag = aM
	ah = 0
	ai = 205
	aj = aL
	goto c
d8:
	ns = m.Env.PyObject_GetAttr(m, l0, iv)
	a = m.M
	a3 = ns
	goto d9
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	bY = m.Env.PyObject_VectorcallMethod(m, nu, b+48, int32(-2147483637), int32(0))
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ix {
		goto bG
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iy
	if iy != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bG:
	iz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iz {
		goto bH
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iA
	if iA != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bH:
	iB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iB {
		goto bI
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iC
	if iC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bI:
	bx = 0
	if bY == bx {
		F = bx
		G = bx
		aN = is
		H = bx
		I = aL
		J = bx
		goto g
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iD {
		goto bJ
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iE
	if iE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bJ:
	iF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iF {
		goto bK
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iG
	if iG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bK:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bZ == 0 {
		goto at
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iH {
		goto at
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iI
	if iI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
at:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iJ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b0 == iJ {
		goto au
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iK {
		goto au
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iL
	if iL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
au:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iM
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b1 == iM {
		goto av
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iN {
		goto av
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iO
	if iO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
av:
	iP = *(*int32)(unsafe.Add(a, uint32(r)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = W
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iQ
	if b2 == iQ {
		goto aw
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iR {
		goto aw
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iS
	if iS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aw:
	if f == 0 {
		goto ax
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iT {
		goto ax
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iU
	if iU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if i == 0 {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iV {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iW
	if iW == 0 {
		dt = c
		du = d
		dv = e
		dw = g
		dx = h
		goto M
	}
	K = c
	L = d
	N = e
	O = g
	P = h
	goto b
dc:
	dq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jg {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = jg + 1
eb:
	bA = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bA != 0 {
		goto ec
	}
	dr = 0
bL:
	jj = ak
	bB = dr
	bC = dq
	goto dd
ec:
	jh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jh {
		dr = bA
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = jh + 1
	dr = bA
	goto bL
aD:
	jH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jH {
		goto bM
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jI
	if jI != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bM:
	jJ = m.G5
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < jK {
		aO = b
		aP = jJ
		Q = cd
		R = ce
		S = cf
		T = cg
		U = ch
		V = ci
		goto e
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = jK + 1
	aO = b
	aP = jL
	Q = cd
	R = ce
	S = cf
	T = cg
	U = ch
	V = ci
	goto e
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
}
