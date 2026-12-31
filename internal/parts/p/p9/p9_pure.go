//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p8"
	"unsafe"
)

func Fn411(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 4
	Fn3040(m, b+c, e, j, d, g, g)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 1 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bS, kV, b, I, kW, kX, bm, kY, kZ, ca, k0, k1, k2, ft, k3, k4 int32
	var fu, bT, cs, k5, k6, k7, fv, fw, fx, k8, fy, k9, la, fz, bU, ct int32
	var lb, lc, ld, fA, cu, cb, fB, cv, dB, W, fC, fD, dC, fE, le, cw int32
	var cx, fF, lf, y, w, u, lg, dD, cy, fG, lh, li, lj, fH, fI, fJ int32
	var lk, bn, fK, ll, dE, lm, ln, lo, fL, lp, bo, lq, lr, fM, fN, F int32
	var G, ls, lt, fO, dF, fP, lu, lv, fQ, dG, fR, cz, fS, dH, fT, fU int32
	var cc, dI, fV, fW, fX, fY, v, dJ, fZ, f0, s, cd, t, bV, bW, bX int32
	var f1, cA, lw, lx, ly, lz, lA, bp, lB, lC, lD, f2, lE, f3, dK, cB int32
	var lF, bq, dL, f4, lG, f5, dM, f6, lH, lI, lJ, lK, lL, f7, lM, lN int32
	var f8, f9, lO, ga, bY, lP, cC, cD, lQ, br, dN, gb, dO, gc, lR, gd int32
	var dP, dQ, lS, lT, lU, lV, lW, cE, ge, lX, dR, cF, lY, lZ, cG, gf int32
	var dS, gg, gh, gi, gj, l4, gk, gl, gm, dT, dU, dV, dW, bs, dX, dY int32
	var dZ, bZ, gn, cH, b0, l5, l6, gp, l7, cI, gq, gr, l8, l9, bt, d0 int32
	var b1, cJ, cK, cL, d1, ma, mb, mc, ce, md, me, mf, mg, cM, gs, gt int32
	var mh, gu, bu, cN, cO, mi, mj, mk, ml, mm, gv, mn, gw, H, mo, mp int32
	var mq, mr, ms, aR, O, bv, gx, gy, gz, mt, mu, mv, d2, gA, gB, cP int32
	var bw, bx, by, bz, gC, gD, d3, d4, d5, gE, b2, cQ, b3, b4, b5, mw int32
	var gF, gG, cR, gH, gI, gJ, mx, my, mz, d6, gK, gL, mA, mB, mC, gM int32
	var gN, gO, cf, d7, d8, d9, ea, gP, mD, gQ, gR, mE, mF, mG, mH, mI int32
	var mJ, mK, mL, cS, mM, mN, mO, mP, mQ, gS, mR, mS, gT, gU, gV, eb int32
	var cT, mT, bA, ec, gW, mU, gX, ed, gY, mV, mW, mX, mY, mZ, m0, m1 int32
	var cU, gZ, g0, g1, J, g2, g3, m2, ee, m3, cV, m4, bB, ef, g4, m5 int32
	var g5, eg, m6, m7, m8, m9, g6, na, X, nb, g7, eh, b6, nc, nd, ne int32
	var nf, g8, ei, cW, ng, bC, ej, g9, nh, ha, ek, hb, ni, nj, nk, nl int32
	var nm, hc, nn, no, hd, he, np, nq, nr, hf, cg, ns, cX, cY, nt, bD int32
	var el, hg, em, hh, nu, hi, en, eo, nv, nw, nx, ny, nz, nA, nB, hj int32
	var ep, hk, eq, er, hl, hm, hn, cZ, ho, hp, nC, nD, hq, hr, hs, nE int32
	var nF, es, ht, nG, nH, et, hu, b7, ch, eu, nI, c0, nJ, bE, ev, hv int32
	var nK, hw, ew, nL, nM, nN, nO, nP, R, hx, b8, nQ, nR, nS, nT, hy int32
	var ex, c1, nU, bF, ey, hz, nV, hA, ez, hB, nW, nX, nY, nZ, n0, hC int32
	var n1, n2, hD, hE, n3, n4, hF, ci, n5, c2, c3, n6, bG, eA, hG, eB int32
	var hH, n7, hI, eC, eD, n8, n9, oa, ob, oc, od, oe, hJ, eE, hK, eF int32
	var eG, hL, hM, hN, eH, c4, of, bH, eI, hO, og, hP, eJ, oh, oi, oj int32
	var ok, ol, hQ, c5, hR, c6, hS, hT, hU, hV, om, on, c7, hW, hX, oo int32
	var eK, hY, hZ, h0, h1, cj, eL, op, c8, oq, bI, eM, h2, or, h3, eN int32
	var os, ot, ou, ov, ow, Y, ox, D, c9, h4, h5, oy, eO, h6, h7, oz int32
	var oA, h8, h9, oB, ck, oC, eP, ia, ib, aS, x, c, E, z, A, Z int32
	var aa, eQ, eR, b9, ic, eS, id, eT, ie, da, ab, cl, db, oD, dc, oE int32
	var bJ, eU, ig, oF, ih, eV, oG, oH, oI, oJ, ii, ij, S, ik, il, dd int32
	var eW, eX, eY, im, eZ, in, de, cm, oK, df, oL, bK, e0, io, oM, ip int32
	var e1, oN, oO, oP, oQ, oR, e2, T, iq, e3, ir, dg, oS, is, oT, it int32
	var iu, iv, iw, bL, ix, dh, iy, iz, oU, e4, oV, oW, B, iA, K, iB int32
	var oX, oY, e5, iC, iD, iE, e6, iF, iG, oZ, aT, o0, iH, di, o1, iI int32
	var iJ, iK, L, iL, o2, iM, iN, cn, e7, o3, dj, o4, bM, e8, iO, o5 int32
	var iP, e9, o6, o7, o8, o9, fa, pa, iQ, fb, bN, dk, iR, iS, iT, pb int32
	var pc, fc, fd, bO, pd, iU, fe, pe, dl, pf, bP, ff, iV, pg, iW, fg int32
	var ph, pi, pj, pk, pl, iX, pm, pn, iY, po, fh, pp, pq, pr, iZ, ps int32
	var bQ, i0, pt, pu, pv, i1, i2, pw, i3, dm, px, py, i4, pz, pA, pB int32
	var pC, i5, pD, pE, pF, pG, pH, pI, i6, dn, pJ, i7, i8, N, i9, ja int32
	var pK, jb, fi, pL, do, pM, bR, fj, jc, pN, jd, fk, pO, pP, pQ, pR int32
	var fl, pS, je, jf, aU, jg, jh, ji, jj, jk, jl, pT, jm, pU, jn, pV int32
	var aV, pW, pX, pY, jo, jp, pZ, jq, dp, jr, js, fm, jt, p0, ju, p1 int32
	var p2, p3, p4, jv, jw, p5, p6, p7, p8, p9, jx, qa, dq, qb, qc, jy int32
	var dr, jz, jA, fn, jB, qd, jC, jD, jE, jF, jG, fo, qe, ds, qf, jH int32
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, fp, jU, jV, jW int32
	var fq, jX, al, am, an, ao, ap, aq, ar, U, C, P, Q, ac, V, as int32
	var at, dt, jY, jZ, fr, j0, qg, j1, j2, j3, j4, fs, qh, du, qi, j5 int32
	var j6, j7, j8, j9, ka, kb, kc, kd, au int32
	var co, cp, d, e, f, g, h, i, j, av, aW, aw, dv, ke, ax, aX int64
	var kf, ay, aY, ad, az, dw, aZ, dx, kg, aA, a0, kh, aB, a1, ae, a2 int64
	var aC, a3, aD, a4, af, a5, aE, a6, aF, a7, ag, a8, qj, qk, ql, qm int64
	var qn, qo, ki, kj, kk, kl, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy int64
	var qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, km, kn, ko, kp, qK int64
	var qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0 int64
	var q1, q2, q3, q4, q5, q6, q7, q8, kq, kr, ks, kt, q9, ra, rb, rc int64
	var rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs int64
	var ku, kv, kw, kx, rt, ru, rv, rw, ky, rx, ry, rz, rA, rB, rC, rD int64
	var rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT int64
	var rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9 int64
	var sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp int64
	var kz, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE int64
	var sF, sG, sH, sI, sJ, sK, kA, sL, cq, cr, k, l, n, o, p, q int64
	var r, aG, a9, aH, dy, kB, aI, ba, kC, aJ, bb, ah, aK, dz, bc, dA int64
	var kD, aL, bd, kE, aM, be, ai, bf, aN, bg, aO, bh, aj, bi, aP, bj int64
	var aQ, bk, ak, bl, sM, sN, sO, sP, sQ, sR, kF, kG, kH, kI, sS, sT int64
	var sU, sV, sW, kJ, kK, kL, kM, sX, sY, sZ, s0, s1, s2, s3, s4, s5 int64
	var s6, s7, s8, s9, ta, tb, tc, td, te, kN, kO, kP, kQ, tf, tg, th int64
	var ti, kR, kS, kT, kU, tj, tk, tl, tm int64
	_, _ = l5, pw
	bS = 0
	kV = m.G0
	b = kV - 496
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bS)
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	kW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+87)))
	if kX&32 != 0 {
		goto aW
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	kZ = m.G14
	ca = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < ca {
		goto r
	}
	k0 = m.G14
	*(*int32)(unsafe.Add(a, uint32(k0))) = ca + 1
	if ca == 1073741823 {
		goto r
	}
	k1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(k1))) = ca
	if ca != 0 {
		goto r
	}
	k2 = m.G14
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
r:
	ft = m.G1
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+uint32(_consts[0]))))
	if k3 != 3 {
		goto aX
	}
	fv = ft + 508900
aY:
	fw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fv)))
	if fw == fx {
		goto P
	}
	k8 = m.Env.PyType_IsSubtype(m, fw, fx)
	a = m.M
	if k8 != 0 {
		goto P
	}
	fy = m.G1
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[0]))))
	if k9 != 3 {
		goto aZ
	}
	fA = fy + 508900
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(fA)))
	cb = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741824 <= cb {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = cb + 1
	if cb == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = cb
	if cb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
s:
	if bm != 0 {
		goto a1
	}
	dB = 1
Q:
	W = m.Env.Malloc(m, int32(72))
	a = m.M
	if W == 0 {
		goto a2
	}
	fC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fC + 1
a3:
	fD = -1
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = fD
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = dB
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = -2147483634
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(W))) = fD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	au = b
c:
	m.G0 = au + 496
	return
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	lk = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[1])))
	if fK != 0 {
		dE = fK
		goto a4
	}
	ll = Fn267(m)
	a = m.M
	dE = ll
a4:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(dE)))
	fL = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[2])))
	if fL != 0 {
		bo = fL
		goto a5
	}
	lp = Fn268(m)
	a = m.M
	bo = lp
a5:
	lq = *(*int32)(unsafe.Add(a, uint32(ln)+12))
	lr = m.T0[lq].(func(*base.Module, int32) int32)(m, lo)
	a = m.M
	fM = 8
	co = *(*int64)(unsafe.Add(a, uint32(bo+fM)))
	cp = co ^ base.I64_extend_i32_u(lr)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	av = -6364136223846793006
	aW = (cp<<(uint(d)%64) | cp&e<<(uint(f)%64) | (cp&g<<(uint(h)%64) | cp&i<<(uint(j)%64)) | (int64(uint64(co)>>(uint(j)%64))&i | int64(uint64(co)>>(uint(h)%64))&g | (int64(uint64(co)>>(uint(f)%64))&e | int64(uint64(co)>>(uint(d)%64))))) * av
	aw = 3278503208170049880
	dv = aW<<(uint(d)%64) | aW&e<<(uint(f)%64) | (aW&g<<(uint(h)%64) | aW&i<<(uint(j)%64)) | (int64(uint64(aW)>>(uint(j)%64))&i | int64(uint64(aW)>>(uint(h)%64))&g | (int64(uint64(aW)>>(uint(f)%64))&e | int64(uint64(aW)>>(uint(d)%64)))) ^ cp*aw
	ke = *(*int64)(unsafe.Add(a, uint32(bo)+56))
	ax = dv ^ ke
	aX = (ax<<(uint(d)%64) | ax&e<<(uint(f)%64) | (ax&g<<(uint(h)%64) | ax&i<<(uint(j)%64)) | (int64(uint64(ax)>>(uint(j)%64))&i | int64(uint64(ax)>>(uint(h)%64))&g | (int64(uint64(ax)>>(uint(f)%64))&e | int64(uint64(ax)>>(uint(d)%64))))) * av
	kf = *(*int64)(unsafe.Add(a, uint32(bo)+32))
	ay = ax*aw ^ (aX<<(uint(d)%64) | aX&e<<(uint(f)%64) | (aX&g<<(uint(h)%64) | aX&i<<(uint(j)%64)) | (int64(uint64(aX)>>(uint(j)%64))&i | int64(uint64(aX)>>(uint(h)%64))&g | (int64(uint64(aX)>>(uint(f)%64))&e | int64(uint64(aX)>>(uint(d)%64))))) ^ kf
	aY = (ay<<(uint(d)%64) | ay&e<<(uint(f)%64) | (ay&g<<(uint(h)%64) | ay&i<<(uint(j)%64)) | (int64(uint64(ay)>>(uint(j)%64))&i | int64(uint64(ay)>>(uint(h)%64))&g | (int64(uint64(ay)>>(uint(f)%64))&e | int64(uint64(ay)>>(uint(d)%64))))) * av
	ad = aY<<(uint(d)%64) | aY&e<<(uint(f)%64) | (aY&g<<(uint(h)%64) | aY&i<<(uint(j)%64)) | (int64(uint64(aY)>>(uint(j)%64))&i | int64(uint64(aY)>>(uint(h)%64))&g | (int64(uint64(aY)>>(uint(f)%64))&e | int64(uint64(aY)>>(uint(d)%64)))) ^ ay*aw
	az = *(*int64)(unsafe.Add(a, uint32(bo)))
	dw = az ^ -1
	aZ = (ad<<(uint(d)%64) | ad&e<<(uint(f)%64) | (ad&g<<(uint(h)%64) | ad&i<<(uint(j)%64)) | (int64(uint64(ad)>>(uint(j)%64))&i | int64(uint64(ad)>>(uint(h)%64))&g | (int64(uint64(ad)>>(uint(f)%64))&e | int64(uint64(ad)>>(uint(d)%64))))) * dw
	dx = az<<(uint(d)%64) | az&e<<(uint(f)%64) | (az&g<<(uint(h)%64) | az&i<<(uint(j)%64)) | (int64(uint64(az)>>(uint(j)%64))&i | int64(uint64(az)>>(uint(h)%64))&g | (int64(uint64(az)>>(uint(f)%64))&e | int64(uint64(az)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_rotl(aZ<<(uint(d)%64)|aZ&e<<(uint(f)%64)|(aZ&g<<(uint(h)%64)|aZ&i<<(uint(j)%64))|(int64(uint64(aZ)>>(uint(j)%64))&i|int64(uint64(aZ)>>(uint(h)%64))&g|(int64(uint64(aZ)>>(uint(f)%64))&e|int64(uint64(aZ)>>(uint(d)%64))))^ad*dx, ad)
	kg = *(*int64)(unsafe.Add(a, uint32(bo)+48))
	aA = dv ^ kg
	a0 = (aA<<(uint(d)%64) | aA&e<<(uint(f)%64) | (aA&g<<(uint(h)%64) | aA&i<<(uint(j)%64)) | (int64(uint64(aA)>>(uint(j)%64))&i | int64(uint64(aA)>>(uint(h)%64))&g | (int64(uint64(aA)>>(uint(f)%64))&e | int64(uint64(aA)>>(uint(d)%64))))) * av
	kh = *(*int64)(unsafe.Add(a, uint32(bo)+40))
	aB = aA*aw ^ (a0<<(uint(d)%64) | a0&e<<(uint(f)%64) | (a0&g<<(uint(h)%64) | a0&i<<(uint(j)%64)) | (int64(uint64(a0)>>(uint(j)%64))&i | int64(uint64(a0)>>(uint(h)%64))&g | (int64(uint64(a0)>>(uint(f)%64))&e | int64(uint64(a0)>>(uint(d)%64))))) ^ kh
	a1 = (aB<<(uint(d)%64) | aB&e<<(uint(f)%64) | (aB&g<<(uint(h)%64) | aB&i<<(uint(j)%64)) | (int64(uint64(aB)>>(uint(j)%64))&i | int64(uint64(aB)>>(uint(h)%64))&g | (int64(uint64(aB)>>(uint(f)%64))&e | int64(uint64(aB)>>(uint(d)%64))))) * av
	ae = a1<<(uint(d)%64) | a1&e<<(uint(f)%64) | (a1&g<<(uint(h)%64) | a1&i<<(uint(j)%64)) | (int64(uint64(a1)>>(uint(j)%64))&i | int64(uint64(a1)>>(uint(h)%64))&g | (int64(uint64(a1)>>(uint(f)%64))&e | int64(uint64(a1)>>(uint(d)%64)))) ^ aB*aw
	a2 = (ae<<(uint(d)%64) | ae&e<<(uint(f)%64) | (ae&g<<(uint(h)%64) | ae&i<<(uint(j)%64)) | (int64(uint64(ae)>>(uint(j)%64))&i | int64(uint64(ae)>>(uint(h)%64))&g | (int64(uint64(ae)>>(uint(f)%64))&e | int64(uint64(ae)>>(uint(d)%64))))) * dw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = base.I64_rotl(a2<<(uint(d)%64)|a2&e<<(uint(f)%64)|(a2&g<<(uint(h)%64)|a2&i<<(uint(j)%64))|(int64(uint64(a2)>>(uint(j)%64))&i|int64(uint64(a2)>>(uint(h)%64))&g|(int64(uint64(a2)>>(uint(f)%64))&e|int64(uint64(a2)>>(uint(d)%64))))^ae*dx, ae)
	aC = dv ^ kh
	a3 = (aC<<(uint(d)%64) | aC&e<<(uint(f)%64) | (aC&g<<(uint(h)%64) | aC&i<<(uint(j)%64)) | (int64(uint64(aC)>>(uint(j)%64))&i | int64(uint64(aC)>>(uint(h)%64))&g | (int64(uint64(aC)>>(uint(f)%64))&e | int64(uint64(aC)>>(uint(d)%64))))) * av
	aD = ke ^ (aC*aw ^ (a3<<(uint(d)%64) | a3&e<<(uint(f)%64) | (a3&g<<(uint(h)%64) | a3&i<<(uint(j)%64)) | (int64(uint64(a3)>>(uint(j)%64))&i | int64(uint64(a3)>>(uint(h)%64))&g | (int64(uint64(a3)>>(uint(f)%64))&e | int64(uint64(a3)>>(uint(d)%64))))))
	a4 = (aD<<(uint(d)%64) | aD&e<<(uint(f)%64) | (aD&g<<(uint(h)%64) | aD&i<<(uint(j)%64)) | (int64(uint64(aD)>>(uint(j)%64))&i | int64(uint64(aD)>>(uint(h)%64))&g | (int64(uint64(aD)>>(uint(f)%64))&e | int64(uint64(aD)>>(uint(d)%64))))) * av
	af = a4<<(uint(d)%64) | a4&e<<(uint(f)%64) | (a4&g<<(uint(h)%64) | a4&i<<(uint(j)%64)) | (int64(uint64(a4)>>(uint(j)%64))&i | int64(uint64(a4)>>(uint(h)%64))&g | (int64(uint64(a4)>>(uint(f)%64))&e | int64(uint64(a4)>>(uint(d)%64)))) ^ aD*aw
	a5 = (af<<(uint(d)%64) | af&e<<(uint(f)%64) | (af&g<<(uint(h)%64) | af&i<<(uint(j)%64)) | (int64(uint64(af)>>(uint(j)%64))&i | int64(uint64(af)>>(uint(h)%64))&g | (int64(uint64(af)>>(uint(f)%64))&e | int64(uint64(af)>>(uint(d)%64))))) * dw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_rotl(a5<<(uint(d)%64)|a5&e<<(uint(f)%64)|(a5&g<<(uint(h)%64)|a5&i<<(uint(j)%64))|(int64(uint64(a5)>>(uint(j)%64))&i|int64(uint64(a5)>>(uint(h)%64))&g|(int64(uint64(a5)>>(uint(f)%64))&e|int64(uint64(a5)>>(uint(d)%64))))^af*dx, af)
	aE = dv ^ kf
	a6 = (aE<<(uint(d)%64) | aE&e<<(uint(f)%64) | (aE&g<<(uint(h)%64) | aE&i<<(uint(j)%64)) | (int64(uint64(aE)>>(uint(j)%64))&i | int64(uint64(aE)>>(uint(h)%64))&g | (int64(uint64(aE)>>(uint(f)%64))&e | int64(uint64(aE)>>(uint(d)%64))))) * av
	aF = kg ^ (aE*aw ^ (a6<<(uint(d)%64) | a6&e<<(uint(f)%64) | (a6&g<<(uint(h)%64) | a6&i<<(uint(j)%64)) | (int64(uint64(a6)>>(uint(j)%64))&i | int64(uint64(a6)>>(uint(h)%64))&g | (int64(uint64(a6)>>(uint(f)%64))&e | int64(uint64(a6)>>(uint(d)%64))))))
	a7 = (aF<<(uint(d)%64) | aF&e<<(uint(f)%64) | (aF&g<<(uint(h)%64) | aF&i<<(uint(j)%64)) | (int64(uint64(aF)>>(uint(j)%64))&i | int64(uint64(aF)>>(uint(h)%64))&g | (int64(uint64(aF)>>(uint(f)%64))&e | int64(uint64(aF)>>(uint(d)%64))))) * av
	ag = a7<<(uint(d)%64) | a7&e<<(uint(f)%64) | (a7&g<<(uint(h)%64) | a7&i<<(uint(j)%64)) | (int64(uint64(a7)>>(uint(j)%64))&i | int64(uint64(a7)>>(uint(h)%64))&g | (int64(uint64(a7)>>(uint(f)%64))&e | int64(uint64(a7)>>(uint(d)%64)))) ^ aF*aw
	a8 = (ag<<(uint(d)%64) | ag&e<<(uint(f)%64) | (ag&g<<(uint(h)%64) | ag&i<<(uint(j)%64)) | (int64(uint64(ag)>>(uint(j)%64))&i | int64(uint64(ag)>>(uint(h)%64))&g | (int64(uint64(ag)>>(uint(f)%64))&e | int64(uint64(ag)>>(uint(d)%64))))) * dw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = base.I64_rotl(a8<<(uint(d)%64)|a8&e<<(uint(f)%64)|(a8&g<<(uint(h)%64)|a8&i<<(uint(j)%64))|(int64(uint64(a8)>>(uint(j)%64))&i|int64(uint64(a8)>>(uint(h)%64))&g|(int64(uint64(a8)>>(uint(f)%64))&e|int64(uint64(a8)>>(uint(d)%64))))^ag*dx, ag)
	Fn293(m, b+416, fM, bn)
	a = m.M
	qj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = qo
	fN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= fN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fN + 1
a6:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = u
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	ls = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(ls)
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if fO == 2 {
		goto a7
	}
	dF = fO
a8:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if fQ == 2 {
		goto a9
	}
	dG = fQ
ba:
	if dG&3 == 2 {
		goto S
	}
	fR = 1
	if dG&fR != 0 {
		goto S
	}
	if dF&1 != 0 {
		cc = fR
		goto T
	}
	cz = m.Env.Malloc(m, int32(8))
	a = m.M
	if cz == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = 73
	fS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(fS)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cz
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dH
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(fS)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dH
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fT + 52914
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fT + 493488
	U = l3
	C = b
	P = y
	Q = w
	ac = dH
	V = u
	as = F
	at = G
d:
	*(*uint8)(unsafe.Add(a, uint32(U)+36)) = uint8(at)
	dt = *(*int32)(unsafe.Add(a, uint32(U)+28))
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = as
	if dt == 0 {
		goto t
	}
	jY = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < jY {
		goto t
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = jZ
	if jZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
t:
	fr = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if fr == 0 {
		goto U
	}
	j0 = fr << 3
	if j0+fr == -17 {
		goto U
	}
	qg = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.Env.Free(m, qg-j0+-8)
	a = m.M
U:
	Fn1266(m, C+12)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(C)+292))
	if ac&base.B2i32(j1 != -1) == 0 {
		goto V
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(C)+296))
	j3 = *(*int32)(unsafe.Add(a, uint32(C)+300))
	if j3 == 0 {
		goto bc
	}
	j4 = j3
	fs = j2
bd:
	qh = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fs)))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[3])))
	if 0 < qi {
		goto be
	}
	Fn224(m, du)
	a = m.M
u:
	j7 = j4 + -1
	if j7 != 0 {
		j4 = j7
		fs = fs + 4
		goto bd
	}
bc:
	if j1 == 0 {
		goto V
	}
	m.Env.Free(m, j2)
	a = m.M
V:
	if ac == 0 {
		goto v
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < j8 {
		goto v
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = j9
	if j9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	if P == 0 {
		goto w
	}
	ka = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ka {
		goto w
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kb
	if kb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if Q == 0 {
		au = C
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kc {
		au = C
		goto c
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kd
	if kd != 0 {
		au = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	au = C
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fI
	goto R
X:
	fH = m.G1
	Fn217(m, fH+201954, 35, fH+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	lj = m.G1
	Fn167(m, lj+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn194(m, 1, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	li = m.G1
	Fn225(m, b+424, li+40603, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	lh = m.G1
	Fn225(m, b+424, lh+40603, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		goto bf
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if lg != 1 {
		goto bj
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1073741823 < uint32(dD) {
		goto X
	}
	cy = dD << 2
	if 2147483645 <= uint32(cy) {
		goto X
	}
	if cy != 0 {
		goto bk
	}
	fI = 0
	fJ = 4
	goto W
P:
	dC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fE {
		cw = dC
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fE + 1
	le = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cw = le
bl:
	cx = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if cx != 0 {
		goto bm
	}
	y = cw
	w = 0
	goto j
a1:
	cv = m.Env.Malloc(m, bm)
	a = m.M
	if cv == 0 {
		goto bg
	}
	if bm == 0 {
		dB = cv
		goto Q
	}
	base.MemoryCopy(m, cv, kY, bm)
	dB = cv
	goto Q
aW:
	fB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fB {
		y = bS
		w = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fB + 1
	y = bS
	w = I
	goto j
aX:
	k4 = m.G0
	fu = 16
	bT = k4 - fu
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = 0
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = cs + 511288
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = cs + 508844
	k5 = m.G2
	Fn196(m, b+416, cs+508860, k5+1, cs+40603, 10, bT+4)
	a = m.M
	m.G0 = bT + fu
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if k6 != 0 {
		goto bi
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	fv = k7
	goto aY
aZ:
	la = m.G0
	fz = 16
	bU = la - fz
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = 0
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = ct + 511288
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = ct + 508844
	lb = m.G2
	Fn196(m, b+416, ct+508860, lb+1, ct+40603, 10, bU+4)
	a = m.M
	m.G0 = bU + fz
	lc = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if lc != 0 {
		goto bh
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+420))
	fA = ld
	goto a0
bm:
	fF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if !(fF <= 1073741823) {
		y = cw
		w = cx
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fF + 1
	lf = *(*int32)(unsafe.Add(a, uint32(I)+12))
	y = cw
	w = lf
	goto j
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = -1
	goto R
bk:
	fG = m.Env.Malloc(m, cy)
	a = m.M
	if fG != 0 {
		fI = dD
		fJ = fG
		goto W
	}
	Fn194(m, 4, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	dF = lt
	goto a8
Y:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = al
	C = am
	P = an
	Q = ao
	ac = 1
	V = ap
	as = aq
	at = ar
	goto d
Z:
	jQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jQ {
		goto aa
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jR
	if jR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	jS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jS {
		goto ab
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jT
	if jT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+136))
	jU = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < jU {
		goto ac
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = jV
	if jV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
ac:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if jW == 0 {
		al = x
		am = c
		an = E
		ao = z
		ap = A
		aq = Z
		ar = aa
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if fq == 0 {
		al = x
		am = c
		an = E
		ao = z
		ap = A
		aq = Z
		ar = aa
		goto b
	}
	jX = fq << 3
	if jX+fq == -17 {
		al = x
		am = c
		an = E
		ao = z
		ap = A
		aq = Z
		ar = aa
		goto b
	}
	m.Env.Free(m, jW-jX+-8)
	a = m.M
	al = x
	am = c
	an = E
	ao = z
	ap = A
	aq = Z
	ar = aa
	goto b
k:
	Fn1990(m, dk, bN)
	a = m.M
	goto Z
g:
	pX = *(*int32)(unsafe.Add(a, uint32(x)))
	if pX != 1 {
		goto bn
	}
	pY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jo = pY
bo:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = jo + eQ
	jp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if jp == 0 {
		goto bp
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = pZ
	te = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = te
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = jq
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(aa)
	dp = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = Z
	if dp == jq {
		goto x
	}
	jr = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < jr {
		goto x
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = js
	if js != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
x:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fm == 0 {
		goto ad
	}
	jt = fm << 3
	if jt+fm == -17 {
		goto ad
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.Env.Free(m, p0-jt+-8)
	a = m.M
ad:
	jC = 1
bq:
	if jC == 0 {
		goto y
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if jD == -1 {
		goto y
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)+296))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if jF == 0 {
		goto br
	}
	jG = jF
	fo = jE
bs:
	qe = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fo)))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[3])))
	if 0 < qf {
		goto bt
	}
	Fn224(m, ds)
	a = m.M
z:
	jJ = jG + -1
	if jJ != 0 {
		jG = jJ
		fo = fo + 4
		goto bs
	}
br:
	if jD == 0 {
		goto y
	}
	m.Env.Free(m, jE)
	a = m.M
y:
	if jp == 0 {
		goto A
	}
	jK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jK {
		goto A
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jL
	if jL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if E == 0 {
		goto B
	}
	jM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jM {
		goto B
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jN
	if jN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if z == 0 {
		au = c
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jO {
		au = c
		goto c
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jP
	if jP != 0 {
		au = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	au = c
	goto c
bb:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bn != 0 {
		goto bu
	}
	x = l3
	c = b
	E = y
	z = w
	A = u
	Z = F
	aa = G
	eQ = 0
ae:
	if E == 0 {
		goto l
	}
	eR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if uint32(eR) <= uint32(b9) {
		goto l
	}
	ic = E + 16
	if b9 == 0 {
		eS = 1
		id = ic
		goto bv
	}
	eS = b9 + 1
	id = ic + b9<<2
bv:
	eT = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ie {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = ie + 1
bw:
	da = m.Env.Malloc(m, int32(48))
	a = m.M
	if da == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = 2
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = base.I64_extend_i32_u(b9)
	ab = c + 424
	cl = m.G1
	rZ = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(ab))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = r3
	db = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if db != oD {
		goto af
	}
	dc = c + 12
	oE = m.G0
	bJ = oE - 16
	m.G0 = bJ
	eU = 4
	ig = *(*int32)(unsafe.Add(a, uint32(dc)))
	oF = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	ih = ig << 1
	if uint32(eU) < uint32(ih) {
		goto bx
	}
	eV = eU
by:
	Fn259(m, bJ+eU, ig, oF, eV, 8, 72)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if oG != 1 {
		goto bz
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	Fn257(m, oH, oI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if dF&1 != 0 {
		goto bA
	}
	fU = 2
bB:
	cc = fU
	goto T
a9:
	dG = lv
	goto ba
bA:
	fU = 3
	goto bB
bu:
	fV = dI + bn*76
	fW = 1
	fX = cc & fW
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	v = b + 424
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	fZ = b + 164
	f0 = 0
	s = dI
	cd = f0
	t = f0
	bV = bS
	bW = bS
	bX = bS
ag:
	f1 = cd + 1
	cA = s + 76
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if lw != 0 {
		goto bC
	}
	lx = *(*int32)(unsafe.Add(a, uint32(s+68)))
	ly = *(*int32)(unsafe.Add(a, uint32(s+60)))
	lz = *(*int32)(unsafe.Add(a, uint32(s+64)))
	Fn1963(m, b+344, lx+8, ly, lz, l3)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+344))
	switch lA + 1 {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
	case 3:
		goto bF
	}
	rC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rG
	al = l3
	am = b
	an = y
	ao = w
	ap = u
	aq = F
	ar = G
	goto b
bG:
	x = l3
	c = b
	E = y
	z = w
	A = u
	Z = F
	aa = G
	eQ = aS
	goto ae
f:
	if cA != fV {
		s = cA
		cd = f1
		t = aS
		goto ag
	}
	goto bG
ah:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = oB
	rW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = rY
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h9
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck
	oC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if oC == 0 {
		U = l3
		C = b
		P = y
		Q = w
		ac = ck
		V = u
		as = F
		at = G
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ia = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < ia {
		U = l3
		C = b
		P = y
		Q = w
		ac = ck
		V = u
		as = F
		at = G
		goto d
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ib
	if ib != 0 {
		U = l3
		C = b
		P = y
		Q = w
		ac = ck
		V = u
		as = F
		at = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
	U = l3
	C = b
	P = y
	Q = w
	ac = ck
	V = u
	as = F
	at = G
	goto d
bH:
	rT = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rV
	oz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	h8 = oA
	h9 = bs
	goto ah
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = gR
	if c9 == 0 {
		goto C
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < h4 {
		goto C
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = h5
	if h5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
C:
	oy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if oy == 0 {
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	h6 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < h6 {
		goto D
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = h7
	if h7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
D:
	if cA != fV {
		s = cA
		cd = f1
		t = D
		bV = d7
		bW = d8
		bX = d9
		goto ag
	}
	x = l3
	c = b
	E = y
	z = w
	A = u
	Z = F
	aa = G
	eQ = D
	goto ae
ai:
	Fn1964(m, b+72, h0)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < h1 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = h1 + 1
bI:
	cj = m.G1
	rH = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(v))) = rL
	eL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	op = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eL != op {
		goto aj
	}
	c8 = b + 12
	oq = m.G0
	bI = oq - 16
	m.G0 = bI
	eM = 4
	h2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	or = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	h3 = h2 << 1
	if uint32(eM) < uint32(h3) {
		goto bJ
	}
	eN = eM
bK:
	Fn259(m, bI+eM, h2, or, eN, 8, 72)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if os != 1 {
		goto bL
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	Fn257(m, ot, ou)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	h0 = s + 32
	goto ai
h:
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = gR
	if c7 == 0 {
		goto E
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hW {
		goto E
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = hX
	if hX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
E:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if oo == 0 {
		al = l3
		am = b
		an = y
		ao = w
		ap = u
		aq = F
		ar = G
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hY = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < hY {
		al = l3
		am = b
		an = y
		ao = w
		ap = u
		aq = F
		ar = G
		goto b
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = hZ
	if hZ != 0 {
		al = l3
		am = b
		an = y
		ao = w
		ap = u
		aq = F
		ar = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
	al = l3
	am = b
	an = y
	ao = w
	ap = u
	aq = F
	ar = G
	goto b
bC:
	cF = 0
	if y == cF {
		cG = cF
		goto al
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+72)))
	if lY != 0 {
		cG = 0
		goto al
	}
	lZ = Fn1986(m, y, cd)
	a = m.M
	cG = lZ
al:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gf
	if w == gf {
		cf = cF
		d7 = bV
		d8 = bW
		d9 = bX
		goto F
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if uint32(dS) < 2 {
		goto bM
	}
	gg = s + 32
	gh = 0
	gi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gj = base.B2i32(fX == gh) & base.B2i32(gi != gh)
	if uint32(cc) < 2 {
		b2 = gg
		cQ = gj
		b3 = bV
		b4 = bW
		b5 = bX
		goto m
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dT = gi
	dU = gg
	dV = gj
	dW = l4
bN:
	if dT == 0 {
		b2 = dU
		cQ = dV
		b3 = bV
		b4 = bW
		b5 = bX
		goto m
	}
	bs = dW
	dX = bV
	dY = bW
	dZ = bX
bO:
	bZ = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gn {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gn + 1
bP:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cH
	b0 = m.Env.PyDict_GetItemRef(m, w, bZ, b+344)
	a = m.M
	l5 = base.B2i32(b0 < cH)
	if b0 < cH {
		goto bQ
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if b0 != 0 {
		goto bR
	}
	gp = 0
bS:
	cI = gp
am:
	gq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gq {
		goto an
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gr
	if gr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
an:
	if b0 < cH {
		goto bH
	}
	if cI == 0 {
		d3 = dX
		d4 = dY
		d5 = dZ
		goto ao
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = cI
	d0 = l8 << 4
	b1 = l9
	cJ = dX
	cK = dY
	cL = dZ
bT:
	if d0 == 0 {
		gG = bt
		cR = bs
		gH = cJ
		gI = cK
		gJ = cL
		goto ap
	}
	d1 = 0
	ma = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(ma)+87)))
	if mb&16 != 0 {
		bw = d1
		bx = cJ
		by = cK
		bz = cL
		goto i
	}
	mc = m.G6
	ce = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < ce {
		goto G
	}
	md = m.G6
	*(*int32)(unsafe.Add(a, uint32(md))) = ce + 1
	if ce == 1073741823 {
		goto G
	}
	me = m.G6
	*(*int32)(unsafe.Add(a, uint32(me))) = ce
	if ce != 0 {
		goto G
	}
	mf = m.G6
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
G:
	mg = *(*int32)(unsafe.Add(a, uint32(b1)))
	switch mg {
	default:
	case 1:
		goto bU
	case 2:
		goto bV
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	gs = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gs {
		bu = cM
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gs + 1
	bu = cM
H:
	cN = m.Env.PyObject_GetItem(m, bt, bu)
	a = m.M
	if cN != 0 {
		aR = cJ
		O = cK
		bv = cL
		goto aq
	}
	cO = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cO == 0 {
		goto bW
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[14])))
	if mk == 2 {
		goto bX
	}
	Fn187(m, b+495)
	a = m.M
bX:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[15])))
	if mj != mm {
		goto bY
	}
	Fn193(m, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn1259(m, b+344)
	a = m.M
	aS = t
	goto f
bE:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bY) <= uint32(lP-cC) {
		goto bZ
	}
	cD = b + 12
	lQ = m.G0
	br = lQ - 16
	m.G0 = br
	dN = bY + cC
	if uint32(bY) <= uint32(dN) {
		goto b0
	}
	gb = 0
	Fn257(m, gb, gb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if bp == 0 {
		aS = t
		goto f
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(s+74))))
	if lB != 0 {
		goto b1
	}
	lC = *(*int32)(unsafe.Add(a, uint32(s+56)))
	Fn576(m, b+416, u, lC, bp)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if lD != 0 {
		ki = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = ki
		kj = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = kj
		kk = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = kk
		kl = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = kl
		f2 = 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = f2
		*(*int64)(unsafe.Add(a, uint32(b)+420)) = kl
		qp = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = qp
		*(*int64)(unsafe.Add(a, uint32(b)+428)) = kk
		qq = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = qq
		*(*int64)(unsafe.Add(a, uint32(b)+436)) = kj
		qr = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = qr
		*(*int64)(unsafe.Add(a, uint32(b)+444)) = ki
		qs = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = qs
		lE = *(*int32)(unsafe.Add(a, uint32(b)+448))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lE
		U = l3
		C = b
		P = y
		Q = w
		ac = f2
		V = u
		as = F
		at = G
		goto d
	}
I:
	aS = t + 1
	goto f
b1:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if f3 == -1 {
		goto b2
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dK != f3 {
		goto ar
	}
	cB = b + 292
	lF = m.G0
	bq = lF - 16
	m.G0 = bq
	dL = 4
	f4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	lG = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	f5 = f4 << 1
	if uint32(dL) < uint32(f5) {
		goto b3
	}
	dM = dL
b4:
	f6 = 4
	Fn3040(m, bq+dL, f4, lG, dM, f6, f6)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if lH != 1 {
		goto b5
	}
	lI = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	lJ = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Fn257(m, lI, lJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[3])))
	if 0 < lN {
		goto b6
	}
	Fn224(m, bp)
	a = m.M
	aS = t + 1
	goto f
ar:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(lL+dK<<2))) = bp
	f7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dK + f7
	aS = t + f7
	goto f
b3:
	dM = f5
	goto b4
b5:
	lK = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = dM
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = lK
	m.G0 = bq + 16
	goto ar
b6:
	f8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dR + bY
	if lO == 0 {
		aS = t
		goto f
	}
	m.Env.Free(m, ga)
	a = m.M
	aS = t
	goto f
as:
	ge = bY * 72
	if ge == 0 {
		dR = cE
		goto J
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, lX+cE*72, ga, ge)
	dR = cE
	goto J
bZ:
	if bY == 0 {
		dR = cC
		goto J
	}
	cE = cC
	goto as
b7:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cE = lW
	goto as
b0:
	dO = 4
	gc = *(*int32)(unsafe.Add(a, uint32(cD)))
	lR = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	gd = gc << 1
	if uint32(dN) < uint32(gd) {
		goto b8
	}
	dP = dN
b9:
	if uint32(dP) < uint32(dO) {
		goto ca
	}
	dQ = dP
cb:
	Fn259(m, br+dO, gc, lR, dQ, 8, 72)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if lS != 1 {
		goto cc
	}
	lT = *(*int32)(unsafe.Add(a, uint32(br)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn257(m, lT, lU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	dP = gd
	goto b9
ca:
	dQ = dO
	goto cb
cc:
	lV = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(cD))) = dQ
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = lV
	m.G0 = br + 16
	goto b7
F:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+56))
	gP = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < gP {
		gQ = ea
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = gP + 1
	mD = *(*int32)(unsafe.Add(a, uint32(s)+56))
	gQ = mD
cd:
	gR = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = gQ
	if cG == 0 {
		goto ce
	}
	if cf != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	mE = *(*int32)(unsafe.Add(a, uint32(s)+68))
	Fn1889(m, b+216, mE+8, b+88, l3)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch mF + 1 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rB
	goto h
at:
	cf = b + 160
	d7 = gM
	d8 = gN
	d9 = gO
	goto F
au:
	mC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if mC == 0 {
		cf = cF
		d7 = b3
		d8 = b4
		d9 = b5
		goto F
	}
	gM = b3
	gN = b4
	gO = b5
	goto at
ci:
	qH = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qJ
	mA = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(b)+424))
	h8 = mB
	h9 = b2
	goto ah
ap:
	mx = *(*int32)(unsafe.Add(a, uint32(cR+16)))
	my = *(*int32)(unsafe.Add(a, uint32(cR+20)))
	Fn1958(m, b+24, mx, my)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if mz == 0 {
		goto K
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gK = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gK {
		goto K
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = gL
	if gL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cR
	gM = gH
	gN = gI
	gO = gJ
	goto at
m:
	if cQ != 0 {
		goto au
	}
	Fn610(m, b+416, b2, w)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if mw != 0 {
		goto ci
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if gF == 0 {
		goto au
	}
	gG = gF
	cR = b2
	gH = b3
	gI = b4
	gJ = b5
	goto ap
bM:
	gk = s + 32
	gl = 0
	gm = base.B2i32(fX == gl) & base.B2i32(dS != gl)
	if uint32(cc) < 2 {
		b2 = gk
		cQ = gm
		b3 = bV
		b4 = bW
		b5 = bX
		goto m
	}
	dT = dS
	dU = gk
	dV = gm
	dW = s + 4
	goto bN
cj:
	b2 = dU
	cQ = dV
	b3 = d3
	b4 = d4
	b5 = d5
	goto m
bQ:
	Fn286(m, b+416)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if l7 != 0 {
		goto ck
	}
	Fn189(m, b+216)
	a = m.M
	cI = b0
	goto am
bR:
	gp = l6
	goto bS
ck:
	qt = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qw
	cI = b0
	goto am
ao:
	gE = bs + 24
	if gE != dW+dT*24 {
		bs = gE
		dX = d3
		dY = d4
		dZ = d5
		goto bO
	}
	goto cj
cl:
	d3 = bx
	d4 = by
	d5 = bz
	goto ao
i:
	gC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gC {
		goto av
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gD
	if gD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
av:
	if bw != 0 {
		bt = bw
		d0 = d0 + -16
		b1 = b1 + 16
		cJ = bx
		cK = by
		cL = bz
		goto bT
	}
	goto cl
aq:
	gx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gx {
		goto aw
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gy
	if gy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aw:
	if cN == 0 {
		goto cm
	}
	bw = cN
	bx = aR
	by = O
	bz = bv
	goto i
cn:
	ms = m.G1
	Fn167(m, ms+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	qy = int64(*(*uint32)(unsafe.Add(a, uint32(b1+4))))
	gu = m.Env.PyLong_FromLongLong(m, 0-qy)
	a = m.M
	if gu == 0 {
		goto cn
	}
	bu = gu
	goto H
bU:
	qx = int64(*(*uint32)(unsafe.Add(a, uint32(b1+4))))
	gt = m.Env.PyLong_FromUnsignedLongLong(m, qx)
	a = m.M
	if gt != 0 {
		bu = gt
		goto H
	}
	mh = m.G1
	Fn167(m, mh+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+360))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+364))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aR = mq
	O = mr
	bv = mp
	goto aq
bW:
	Fn189(m, b+344)
	a = m.M
	goto ax
bY:
	gv = 0
	mn = m.G0
	gw = 48
	H = mn - gw
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = cO
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(gv)
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(gv)
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+47)) = uint8(mo)
	Fn3039(m, H+36, H+47)
	a = m.M
	qz = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = qC
	m.G0 = H + gw
	qD = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qG
	goto ax
cm:
	if bv == 0 {
		bw = cN
		bx = aR
		by = O
		bz = bv
		goto i
	}
	if aR == 0 {
		goto co
	}
	gz = *(*int32)(unsafe.Add(a, uint32(O)))
	if gz == 0 {
		goto cp
	}
	m.T0[gz].(func(*base.Module, int32))(m, aR)
	a = m.M
cp:
	mt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if mt == 0 {
		bw = d1
		bx = aR
		by = O
		bz = bv
		goto i
	}
	m.Env.Free(m, aR)
	a = m.M
	bw = d1
	bx = aR
	by = O
	bz = bv
	goto i
co:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[3])))
	if 0 < mv {
		goto cq
	}
	Fn224(m, O)
	a = m.M
	cP = 0
L:
	bw = 0
	bx = cP
	by = O
	bz = bv
	goto i
cq:
	d2 = 0
	gA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gA {
		cP = d2
		goto L
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gB
	if gB != 0 {
		cP = d2
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cP = d2
	goto L
cr:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	om = m.G1
	on = m.G1
	Fn217(m, on+206009, 145, om+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	Fn398(m, b+88)
	a = m.M
	D = t
	goto a
ch:
	n3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(n3)
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+228))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ci) <= uint32(n5-c2) {
		goto cv
	}
	c3 = b + 12
	n6 = m.G0
	bG = n6 - 16
	m.G0 = bG
	eA = ci + c2
	if uint32(ci) <= uint32(eA) {
		goto cw
	}
	hG = 0
	Fn257(m, hG, hG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+74)))
	if nQ != 0 {
		goto cx
	}
	nR = *(*int32)(unsafe.Add(a, uint32(s)+56))
	Fn576(m, b+416, u, nR, b8)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if nS == 0 {
		goto n
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = kx
	rt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = rt
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = kw
	ru = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ru
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = kv
	rv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rv
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = ku
	rw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = rw
	nT = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = nT
	goto h
cf:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[3])))
	if nF <= 0 {
		goto ct
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)+56))
	ht = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ht {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ht + 1
cy:
	nG = *(*int32)(unsafe.Add(a, uint32(s)+64))
	nH = *(*int32)(unsafe.Add(a, uint32(s)+60))
	et = *(*int32)(unsafe.Add(a, uint32(fZ)))
	hu = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < hu {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = hu + 1
cz:
	b7 = m.Env.Malloc(m, int32(48))
	a = m.M
	if b7 == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = nG
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = nH
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(b7))) = 1
	ch = m.G1
	ri = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(v))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = rm
	eu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eu != nI {
		goto ay
	}
	c0 = b + 12
	nJ = m.G0
	bE = nJ - 16
	m.G0 = bE
	ev = 4
	hv = *(*int32)(unsafe.Add(a, uint32(c0)))
	nK = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	hw = hv << 1
	if uint32(ev) < uint32(hw) {
		goto cA
	}
	ew = ev
cB:
	Fn259(m, bE+ev, hv, nK, ew, 8, 72)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if nL != 1 {
		goto cC
	}
	nM = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Fn257(m, nM, nN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	if cf == 0 {
		goto cD
	}
	mG = *(*int32)(unsafe.Add(a, uint32(s)+68))
	Fn1889(m, b+216, mG+8, fZ, l3)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch mH + 1 {
	case 0:
		goto cE
	case 1:
		goto cF
	default:
	}
	rd = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rh
	goto h
cF:
	np = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(np)
	nq = *(*int32)(unsafe.Add(a, uint32(cf)))
	nr = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cg) <= uint32(ns-cX) {
		goto cG
	}
	cY = b + 12
	nt = m.G0
	bD = nt - 16
	m.G0 = bD
	el = cg + cX
	if uint32(cg) <= uint32(el) {
		goto cH
	}
	hg = 0
	Fn257(m, hg, hg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(s)+74)))
	if nc != 0 {
		goto cI
	}
	nd = *(*int32)(unsafe.Add(a, uint32(s)+56))
	Fn576(m, b+416, u, nd, b6)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ne == 0 {
		goto o
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = kt
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = ks
	ra = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = kr
	rb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = kq
	rc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = rc
	nf = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = nf
	goto h
cD:
	mI = *(*int32)(unsafe.Add(a, uint32(s)+68))
	mJ = *(*int32)(unsafe.Add(a, uint32(s)+60))
	mK = *(*int32)(unsafe.Add(a, uint32(s)+64))
	Fn1963(m, b+344, mI+8, mJ, mK, l3)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+344))
	switch mL + 1 {
	case 0:
		goto cJ
	case 1:
		goto cK
	default:
	case 3:
		goto cL
	}
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q8
	goto h
cL:
	Fn1259(m, b+344)
	a = m.M
	D = t
	goto a
cK:
	m0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(m0)
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+352))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	g0 = gZ * 72
	g1 = cU + g0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = m1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cU
	if gZ == 0 {
		eh = cU
		goto M
	}
	J = cU
	g2 = g0
cM:
	g3 = *(*int32)(unsafe.Add(a, uint32(J+56)))
	if g3 == -2 {
		goto cN
	}
	qO = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(J)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(J)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(J+60)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qV
	m2 = *(*int32)(unsafe.Add(a, uint32(J+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = m2
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ee != m3 {
		goto az
	}
	cV = b + 12
	m4 = m.G0
	bB = m4 - 16
	m.G0 = bB
	ef = 4
	g4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	m5 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	g5 = g4 << 1
	if uint32(ef) < uint32(g5) {
		goto cO
	}
	eg = ef
cP:
	Fn259(m, bB+ef, g4, m5, eg, 8, 72)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if m6 != 1 {
		goto cQ
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	m8 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	Fn257(m, m7, m8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if cS == 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+74)))
	if mM != 0 {
		goto cS
	}
	mN = *(*int32)(unsafe.Add(a, uint32(s)+56))
	Fn576(m, b+416, u, mN, cS)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if mO == 0 {
		D = t
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = kp
	qK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = qK
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = ko
	qL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = kn
	qM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = km
	qN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = qN
	mP = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = mP
	goto h
cS:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if gV == -1 {
		goto cu
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eb != gV {
		goto aA
	}
	cT = b + 292
	mT = m.G0
	bA = mT - 16
	m.G0 = bA
	ec = 4
	gW = *(*int32)(unsafe.Add(a, uint32(cT)))
	mU = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	gX = gW << 1
	if uint32(ec) < uint32(gX) {
		goto cT
	}
	ed = ec
cU:
	gY = 4
	Fn3040(m, bA+ec, gW, mU, ed, gY, gY)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if mV != 1 {
		goto cV
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	mX = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Fn257(m, mW, mX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	mQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(mQ)
	if base.B2i32(uint32(fW) < uint32(cc))&fY == 0 {
		goto ak
	}
	gS = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if uint32(gS) < 2 {
		goto cW
	}
	mR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gT = mS
	gU = mR
cX:
	if gU == 0 {
		goto ak
	}
	h0 = gT
	goto ai
cW:
	gT = s + 4
	gU = gS
	goto cX
aA:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(mZ+eb<<2))) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eb + 1
	D = t
	goto a
cT:
	ed = gX
	goto cU
cV:
	mY = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ed
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = mY
	m.G0 = bA + 16
	goto aA
M:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eh
	Fn1885(m, b+216)
	a = m.M
	D = t
	goto a
cN:
	eh = J + 72
	goto M
cY:
	eh = g1
	goto M
az:
	g6 = 72
	na = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = na + ee*g6
	qW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(X)+48)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(X))) = q2
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = g3
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(X)+60)) = q3
	nb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = nb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ee + 1
	g7 = g2 + -72
	if g7 != 0 {
		J = J + g6
		g2 = g7
		goto cM
	}
	goto cY
cO:
	eg = g5
	goto cP
cQ:
	m9 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(cV))) = eg
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = m9
	m.G0 = bB + 16
	goto az
o:
	D = t + 1
	goto a
cI:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if g8 == -1 {
		goto cZ
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ei != g8 {
		goto aB
	}
	cW = b + 292
	ng = m.G0
	bC = ng - 16
	m.G0 = bC
	ej = 4
	g9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	nh = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ha = g9 << 1
	if uint32(ej) < uint32(ha) {
		goto c0
	}
	ek = ej
c1:
	hb = 4
	Fn3040(m, bC+ej, g9, nh, ek, hb, hb)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if ni != 1 {
		goto c2
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	nk = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Fn257(m, nj, nk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[3])))
	if 0 < no {
		goto c3
	}
	Fn224(m, b6)
	a = m.M
	D = t + 1
	goto a
aB:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(nm+ei<<2))) = b6
	hc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ei + hc
	D = t + hc
	goto a
c0:
	ek = ha
	goto c1
c2:
	nl = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ek
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = nl
	m.G0 = bC + 16
	goto aB
c3:
	hd = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hd {
		goto o
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = he
	if he != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto o
aC:
	if nr == 0 {
		goto c4
	}
	m.Env.Free(m, hf)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hs
	D = t
	goto a
aD:
	hk = 72
	eq = hj + ep*hk
	er = hf
	hl = ep
	hm = cg * hk
c5:
	hn = b + 416
	cZ = 72
	base.MemoryCopy(m, hn, er, cZ)
	ho = b + 344
	hp = 1
	nC = *(*int32)(unsafe.Add(a, uint32(s)+60))
	nD = *(*int32)(unsafe.Add(a, uint32(s)+64))
	Fn1961(m, ho, nq, hn, fY&hp, nC, nD)
	a = m.M
	base.MemoryCopy(m, eq, ho, cZ)
	hq = hl + hp
	hr = hm + -72
	if hr != 0 {
		eq = eq + cZ
		er = er + cZ
		hl = hq
		hm = hr
		goto c5
	}
	hs = hq
	goto aC
cG:
	if cg == 0 {
		hs = cX
		goto aC
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hj = nB
	ep = cX
	goto aD
c6:
	nz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hj = nz
	ep = nA
	goto aD
cH:
	em = 4
	hh = *(*int32)(unsafe.Add(a, uint32(cY)))
	nu = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	hi = hh << 1
	if uint32(el) < uint32(hi) {
		goto c7
	}
	en = el
c8:
	if uint32(en) < uint32(em) {
		goto c9
	}
	eo = en
da:
	Fn259(m, bD+em, hh, nu, eo, 8, 72)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if nv != 1 {
		goto db
	}
	nw = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Fn257(m, nw, nx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	en = hi
	goto c8
c9:
	eo = em
	goto da
db:
	ny = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(cY))) = eo
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = ny
	m.G0 = bD + 16
	goto c6
ay:
	nP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = nP + eu*72
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(R))) = -1
	rn = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = rn
	hx = 1
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = hx
	*(*int32)(unsafe.Add(a, uint32(R)+60)) = b7
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = 3
	ro = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(R)+48)) = rs
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eu + hx
	D = t
	goto a
cA:
	ew = hw
	goto cB
cC:
	nO = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ew
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = nO
	m.G0 = bE + 16
	goto ay
n:
	D = t + 1
	goto a
cx:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if hy == -1 {
		goto dc
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ex != hy {
		goto aE
	}
	c1 = b + 292
	nU = m.G0
	bF = nU - 16
	m.G0 = bF
	ey = 4
	hz = *(*int32)(unsafe.Add(a, uint32(c1)))
	nV = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	hA = hz << 1
	if uint32(ey) < uint32(hA) {
		goto dd
	}
	ez = ey
de:
	hB = 4
	Fn3040(m, bF+ey, hz, nV, ez, hB, hB)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if nW != 1 {
		goto df
	}
	nX = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	Fn257(m, nX, nY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[3])))
	if 0 < n2 {
		goto dg
	}
	Fn224(m, b8)
	a = m.M
	D = t + 1
	goto a
aE:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(n0+ex<<2))) = b8
	hC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ex + hC
	D = t + hC
	goto a
dd:
	ez = hA
	goto de
df:
	nZ = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ez
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = nZ
	m.G0 = bF + 16
	goto aE
dg:
	hD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hD {
		goto n
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hE
	if hE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	goto n
aF:
	if n4 == 0 {
		goto dh
	}
	m.Env.Free(m, hF)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hV
	D = t
	goto a
aG:
	hK = 72
	ky = base.I64_extend_i32_u(cd)
	eF = hF
	eG = hJ + eE*hK
	hL = eE
	hM = ci * hK
di:
	base.MemoryCopy(m, b+416, eF, int32(72))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if hN == -1 {
		goto dj
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if eH != hN {
		goto aH
	}
	c4 = b + 472
	of = m.G0
	bH = of - 16
	m.G0 = bH
	eI = 4
	hO = *(*int32)(unsafe.Add(a, uint32(c4)))
	og = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	hP = hO << 1
	if uint32(eI) < uint32(hP) {
		goto dk
	}
	eJ = eI
dl:
	Fn259(m, bH+eI, hO, og, eJ, 8, 16)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if oh != 1 {
		goto dm
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	oj = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	Fn257(m, oi, oj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	if ci == 0 {
		hV = c2
		goto aF
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hJ = oe
	eE = c2
	goto aG
dn:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	od = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hJ = oc
	eE = od
	goto aG
cw:
	eB = 4
	hH = *(*int32)(unsafe.Add(a, uint32(c3)))
	n7 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	hI = hH << 1
	if uint32(eA) < uint32(hI) {
		goto do
	}
	eC = eA
dp:
	if uint32(eC) < uint32(eB) {
		goto dq
	}
	eD = eC
dr:
	Fn259(m, bG+eB, hH, n7, eD, 8, 72)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if n8 != 1 {
		goto ds
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	oa = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Fn257(m, n9, oa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	eC = hI
	goto dp
dq:
	eD = eB
	goto dr
ds:
	ob = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(c3))) = eD
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = ob
	m.G0 = bG + 16
	goto dn
dt:
	hV = hT
	goto aF
aI:
	c6 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hR
	hS = b + 344
	base.MemoryCopy(m, hS, b+416, c6)
	base.MemoryCopy(m, eG, hS, c6)
	hT = hL + 1
	hU = hM + -72
	if hU != 0 {
		eF = eF + c6
		eG = eG + c6
		hL = hT
		hM = hU
		goto di
	}
	goto dt
dj:
	c5 = m.Env.Malloc(m, int32(48))
	a = m.M
	if c5 == 0 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = ky
	*(*int32)(unsafe.Add(a, uint32(c5))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	hR = 1
	goto aI
aH:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+476))
	hQ = ol + eH<<4
	*(*int64)(unsafe.Add(a, uint32(hQ)+8)) = ky
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 2
	hR = eH + 1
	goto aI
dk:
	eJ = hP
	goto dl
dm:
	ok = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(c4))) = eJ
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = ok
	m.G0 = bH + 16
	goto aH
aj:
	ow = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = ow + eL*72
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(Y))) = -1
	rM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(Y)+56)) = rN
	ox = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = ox
	rO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(Y)+40)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(Y)+48)) = rS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eL + 1
	D = t
	goto a
bJ:
	eN = h3
	goto bK
bL:
	ov = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	*(*int32)(unsafe.Add(a, uint32(c8))) = eN
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = ov
	m.G0 = bI + 16
	goto aj
l:
	if z == 0 {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	oS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dg == oS {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < is {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = is + 1
du:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = dg
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dg
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = z
	oT = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if dg != oT {
		goto aJ
	}
	it = 4
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	iv = c + 404
	iw = c + 304 | it
	bL = c + 432
	ix = c + 276
	dh = c + 160 | it
	if fP == 255 {
		goto dv
	}
	iy = fP
dw:
	iz = z
dx:
	oU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if oU == -1 {
		goto dy
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e4
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = e4
	oV = m.Env.PyDict_Next(m, iz, c+140, c+344, c+416)
	a = m.M
	if oV == e4 {
		goto dz
	}
	oW = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = oW + -1
	B = *(*int32)(unsafe.Add(a, uint32(c)+344))
	iA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iA {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iA + 1
dA:
	K = *(*int32)(unsafe.Add(a, uint32(c)+416))
	iB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iB {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = iB + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = K
	Fn1965(m, c+304, c+152, 1, 0)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if oX != -1 {
		goto dC
	}
	oY = *(*int32)(unsafe.Add(a, uint32(iw)+8))
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = oY
	sl = *(*int64)(unsafe.Add(a, uint32(iw)))
	*(*int64)(unsafe.Add(a, uint32(dh))) = sl
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = -1
dD:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+168))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if dk != -2 {
		goto dE
	}
	Fn1263(m, c+416, bN)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(c)+424))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+420))
	iT = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if iT == -1 {
		fc = iR
		fd = iS
		goto aK
	}
	sI = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sK
	pb = *(*int32)(unsafe.Add(a, uint32(c)+428))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = pb
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iS
	*(*int32)(unsafe.Add(a, uint32(l0))) = iT
	goto k
af:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ij = db * 72
	S = ii + ij
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(S))) = -1
	r4 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = r4
	ik = 1
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = ik
	*(*int32)(unsafe.Add(a, uint32(S)+60)) = da
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = 3
	r5 = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = r9
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = db + ik
	if uint32(eR) <= uint32(eS) {
		goto l
	}
	il = 2
	dd = db + il
	eW = eS
	eX = ij
	eY = b9<<(uint(il)%32) + E + 20
	im = ii
dF:
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	in = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < in {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = in + 1
dG:
	de = m.Env.Malloc(m, int32(48))
	a = m.M
	if de == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = 2
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = base.I64_extend_i32_u(eW)
	cm = m.G1
	sa = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(ab))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = se
	oK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dd+-1 != oK {
		e2 = im
		goto aL
	}
	df = c + 12
	oL = m.G0
	bK = oL - 16
	m.G0 = bK
	e0 = 4
	io = *(*int32)(unsafe.Add(a, uint32(df)))
	oM = *(*int32)(unsafe.Add(a, uint32(df)+4))
	ip = io << 1
	if uint32(e0) < uint32(ip) {
		goto dH
	}
	e1 = e0
dI:
	Fn259(m, bK+e0, io, oM, e1, 8, 72)
	a = m.M
	oN = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if oN != 1 {
		goto dJ
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	Fn257(m, oO, oP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	goto af
bx:
	eV = ih
	goto by
bz:
	oJ = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(dc))) = eV
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = oJ
	m.G0 = bJ + 16
	goto dK
aL:
	T = e2 + eX
	*(*int32)(unsafe.Add(a, uint32(T+76))) = eZ
	iq = 72
	*(*int32)(unsafe.Add(a, uint32(T+iq))) = -1
	sf = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(T+80))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(c)+456))
	sh = *(*int64)(unsafe.Add(a, uint32(c)+448))
	si = *(*int64)(unsafe.Add(a, uint32(c)+440))
	sj = *(*int64)(unsafe.Add(a, uint32(c)+432))
	sk = *(*int64)(unsafe.Add(a, uint32(c)+424))
	e3 = 1
	*(*int32)(unsafe.Add(a, uint32(T+136))) = e3
	*(*int32)(unsafe.Add(a, uint32(T+132))) = de
	*(*int32)(unsafe.Add(a, uint32(T+128))) = 3
	*(*int64)(unsafe.Add(a, uint32(T+88))) = sk
	*(*int64)(unsafe.Add(a, uint32(T+96))) = sj
	*(*int64)(unsafe.Add(a, uint32(T+104))) = si
	*(*int64)(unsafe.Add(a, uint32(T+112))) = sh
	*(*int64)(unsafe.Add(a, uint32(T+120))) = sg
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dd
	ir = eW + e3
	if eR != ir {
		dd = dd + e3
		eW = ir
		eX = eX + iq
		eY = eY + 4
		im = e2
		goto dF
	}
	goto l
dL:
	oR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e2 = oR
	goto aL
dH:
	e1 = ip
	goto dI
dJ:
	oQ = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(df))) = e1
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = oQ
	m.G0 = bK + 16
	goto dL
aJ:
	jn = m.G1
	pV = m.G0
	aV = pV - 32
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = jn + 50068
	pW = 1
	*(*uint16)(unsafe.Add(a, uint32(aV)+28)) = uint16(pW)
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = jn + 495428
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = aV + 12
	Fn2771(m, aV+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	iy = lu
	goto dw
p:
	jk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jk {
		goto aM
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jl
	if jl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aM:
	pT = *(*int32)(unsafe.Add(a, uint32(c)+144))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+136))
	pU = *(*int32)(unsafe.Add(a, uint32(jm)+8))
	if pT == pU {
		iz = jm
		goto dx
	}
	goto aJ
aN:
	ji = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ji {
		goto p
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jj
	if jj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto p
dC:
	sm = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = sp
	kz = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = kz
	switch base.I32_wrap_i64(kz) + 1 {
	case 0:
		goto dD
	case 1:
		goto dM
	default:
	}
	sD = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sH
	goto Z
dy:
	iG = m.G1
	oZ = m.G0
	aT = oZ - 32
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = iG + 50028
	o0 = 1
	*(*uint16)(unsafe.Add(a, uint32(aT)+28)) = uint16(o0)
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = iG + 495412
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = aT + 12
	Fn2771(m, aT+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	iC = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < iC {
		goto aO
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = iD
	if iD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
aO:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if iE == 0 {
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if e6 == 0 {
		goto g
	}
	iF = e6 << 3
	if iF+e6 == -17 {
		goto g
	}
	m.Env.Free(m, iE-iF+-8)
	a = m.M
	goto g
dM:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+172))
	di = *(*int32)(unsafe.Add(a, uint32(c)+168))
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = o1
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = di
	iI = iH * 72
	iJ = di + iI
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = iJ
	if iH == 0 {
		fb = di
		goto N
	}
	iK = iI
	L = di
dN:
	iL = *(*int32)(unsafe.Add(a, uint32(L+56)))
	if iL == -2 {
		goto dO
	}
	sq = *(*int64)(unsafe.Add(a, uint32(L+60)))
	*(*int64)(unsafe.Add(a, uint32(ix))) = sq
	o2 = *(*int32)(unsafe.Add(a, uint32(L+68)))
	*(*int32)(unsafe.Add(a, uint32(ix)+8)) = o2
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = iL
	sr = *(*int64)(unsafe.Add(a, uint32(L)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(L)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = st
	su = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = sx
	iM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iM {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iM + 1
dP:
	iN = c + 416
	Fn1969(m, iN, c+216, B)
	a = m.M
	Fn979(m, bL)
	a = m.M
	cn = m.G1
	sy = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(bL)+32)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(bL)+24)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(bL))) = sC
	base.MemoryCopy(m, c+344, iN, int32(72))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e7 != o3 {
		goto aP
	}
	dj = c + 12
	o4 = m.G0
	bM = o4 - 16
	m.G0 = bM
	e8 = 4
	iO = *(*int32)(unsafe.Add(a, uint32(dj)))
	o5 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	iP = iO << 1
	if uint32(e8) < uint32(iP) {
		goto dQ
	}
	e9 = e8
dR:
	Fn259(m, bM+e8, iO, o5, e9, 8, 72)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if o6 != 1 {
		goto dS
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	Fn257(m, o7, o8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = fb
	Fn1885(m, c+200)
	a = m.M
	goto aN
dO:
	fb = L + 72
	goto N
dT:
	fb = iJ
	goto N
aP:
	fa = 72
	pa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, pa+e7*fa, c+344, fa)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e7 + 1
	iQ = iK + -72
	if iQ != 0 {
		iK = iQ
		L = L + fa
		goto dN
	}
	goto dT
dQ:
	e9 = iP
	goto dR
dS:
	o9 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(dj))) = e9
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = o9
	m.G0 = bM + 16
	goto aP
aK:
	bO = 1
	pd = Fn1966(m, c+24, fd, fc)
	a = m.M
	if pd != 0 {
		aU = bO
		goto e
	}
	switch iy & 255 {
	default:
	case 1:
		goto dU
	case 2:
		aU = bO
		goto e
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if pm != 0 {
		goto dV
	}
	pn = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[1])))
	if iY != 0 {
		fh = iY
		goto dW
	}
	po = Fn267(m)
	a = m.M
	fh = po
dW:
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(fh)))
	iZ = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[2])))
	if iZ != 0 {
		bQ = iZ
		goto dX
	}
	ps = Fn268(m)
	a = m.M
	bQ = ps
dX:
	i0 = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(pq)+12))
	pu = m.T0[pt].(func(*base.Module, int32) int32)(m, pr)
	a = m.M
	kA = *(*int64)(unsafe.Add(a, uint32(i0)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = kA
	sL = *(*int64)(unsafe.Add(a, uint32(i0)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = sL
	cq = *(*int64)(unsafe.Add(a, uint32(bQ+8)))
	cr = cq ^ base.I64_extend_i32_u(pu)
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	aG = -6364136223846793006
	a9 = (cr<<(uint(k)%64) | cr&l<<(uint(n)%64) | (cr&o<<(uint(p)%64) | cr&q<<(uint(r)%64)) | (int64(uint64(cq)>>(uint(r)%64))&q | int64(uint64(cq)>>(uint(p)%64))&o | (int64(uint64(cq)>>(uint(n)%64))&l | int64(uint64(cq)>>(uint(k)%64))))) * aG
	aH = 3278503208170049880
	dy = a9<<(uint(k)%64) | a9&l<<(uint(n)%64) | (a9&o<<(uint(p)%64) | a9&q<<(uint(r)%64)) | (int64(uint64(a9)>>(uint(r)%64))&q | int64(uint64(a9)>>(uint(p)%64))&o | (int64(uint64(a9)>>(uint(n)%64))&l | int64(uint64(a9)>>(uint(k)%64)))) ^ cr*aH
	kB = *(*int64)(unsafe.Add(a, uint32(bQ)+56))
	aI = dy ^ kB
	ba = (aI<<(uint(k)%64) | aI&l<<(uint(n)%64) | (aI&o<<(uint(p)%64) | aI&q<<(uint(r)%64)) | (int64(uint64(aI)>>(uint(r)%64))&q | int64(uint64(aI)>>(uint(p)%64))&o | (int64(uint64(aI)>>(uint(n)%64))&l | int64(uint64(aI)>>(uint(k)%64))))) * aG
	kC = *(*int64)(unsafe.Add(a, uint32(bQ)+32))
	aJ = aI*aH ^ (ba<<(uint(k)%64) | ba&l<<(uint(n)%64) | (ba&o<<(uint(p)%64) | ba&q<<(uint(r)%64)) | (int64(uint64(ba)>>(uint(r)%64))&q | int64(uint64(ba)>>(uint(p)%64))&o | (int64(uint64(ba)>>(uint(n)%64))&l | int64(uint64(ba)>>(uint(k)%64))))) ^ kC
	bb = (aJ<<(uint(k)%64) | aJ&l<<(uint(n)%64) | (aJ&o<<(uint(p)%64) | aJ&q<<(uint(r)%64)) | (int64(uint64(aJ)>>(uint(r)%64))&q | int64(uint64(aJ)>>(uint(p)%64))&o | (int64(uint64(aJ)>>(uint(n)%64))&l | int64(uint64(aJ)>>(uint(k)%64))))) * aG
	ah = bb<<(uint(k)%64) | bb&l<<(uint(n)%64) | (bb&o<<(uint(p)%64) | bb&q<<(uint(r)%64)) | (int64(uint64(bb)>>(uint(r)%64))&q | int64(uint64(bb)>>(uint(p)%64))&o | (int64(uint64(bb)>>(uint(n)%64))&l | int64(uint64(bb)>>(uint(k)%64)))) ^ aJ*aH
	aK = *(*int64)(unsafe.Add(a, uint32(bQ)))
	dz = aK ^ -1
	bc = (ah<<(uint(k)%64) | ah&l<<(uint(n)%64) | (ah&o<<(uint(p)%64) | ah&q<<(uint(r)%64)) | (int64(uint64(ah)>>(uint(r)%64))&q | int64(uint64(ah)>>(uint(p)%64))&o | (int64(uint64(ah)>>(uint(n)%64))&l | int64(uint64(ah)>>(uint(k)%64))))) * dz
	dA = aK<<(uint(k)%64) | aK&l<<(uint(n)%64) | (aK&o<<(uint(p)%64) | aK&q<<(uint(r)%64)) | (int64(uint64(aK)>>(uint(r)%64))&q | int64(uint64(aK)>>(uint(p)%64))&o | (int64(uint64(aK)>>(uint(n)%64))&l | int64(uint64(aK)>>(uint(k)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = base.I64_rotl(bc<<(uint(k)%64)|bc&l<<(uint(n)%64)|(bc&o<<(uint(p)%64)|bc&q<<(uint(r)%64))|(int64(uint64(bc)>>(uint(r)%64))&q|int64(uint64(bc)>>(uint(p)%64))&o|(int64(uint64(bc)>>(uint(n)%64))&l|int64(uint64(bc)>>(uint(k)%64))))^ah*dA, ah)
	kD = *(*int64)(unsafe.Add(a, uint32(bQ)+48))
	aL = dy ^ kD
	bd = (aL<<(uint(k)%64) | aL&l<<(uint(n)%64) | (aL&o<<(uint(p)%64) | aL&q<<(uint(r)%64)) | (int64(uint64(aL)>>(uint(r)%64))&q | int64(uint64(aL)>>(uint(p)%64))&o | (int64(uint64(aL)>>(uint(n)%64))&l | int64(uint64(aL)>>(uint(k)%64))))) * aG
	kE = *(*int64)(unsafe.Add(a, uint32(bQ)+40))
	aM = aL*aH ^ (bd<<(uint(k)%64) | bd&l<<(uint(n)%64) | (bd&o<<(uint(p)%64) | bd&q<<(uint(r)%64)) | (int64(uint64(bd)>>(uint(r)%64))&q | int64(uint64(bd)>>(uint(p)%64))&o | (int64(uint64(bd)>>(uint(n)%64))&l | int64(uint64(bd)>>(uint(k)%64))))) ^ kE
	be = (aM<<(uint(k)%64) | aM&l<<(uint(n)%64) | (aM&o<<(uint(p)%64) | aM&q<<(uint(r)%64)) | (int64(uint64(aM)>>(uint(r)%64))&q | int64(uint64(aM)>>(uint(p)%64))&o | (int64(uint64(aM)>>(uint(n)%64))&l | int64(uint64(aM)>>(uint(k)%64))))) * aG
	ai = be<<(uint(k)%64) | be&l<<(uint(n)%64) | (be&o<<(uint(p)%64) | be&q<<(uint(r)%64)) | (int64(uint64(be)>>(uint(r)%64))&q | int64(uint64(be)>>(uint(p)%64))&o | (int64(uint64(be)>>(uint(n)%64))&l | int64(uint64(be)>>(uint(k)%64)))) ^ aM*aH
	bf = (ai<<(uint(k)%64) | ai&l<<(uint(n)%64) | (ai&o<<(uint(p)%64) | ai&q<<(uint(r)%64)) | (int64(uint64(ai)>>(uint(r)%64))&q | int64(uint64(ai)>>(uint(p)%64))&o | (int64(uint64(ai)>>(uint(n)%64))&l | int64(uint64(ai)>>(uint(k)%64))))) * dz
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = base.I64_rotl(bf<<(uint(k)%64)|bf&l<<(uint(n)%64)|(bf&o<<(uint(p)%64)|bf&q<<(uint(r)%64))|(int64(uint64(bf)>>(uint(r)%64))&q|int64(uint64(bf)>>(uint(p)%64))&o|(int64(uint64(bf)>>(uint(n)%64))&l|int64(uint64(bf)>>(uint(k)%64))))^ai*dA, ai)
	aN = dy ^ kE
	bg = (aN<<(uint(k)%64) | aN&l<<(uint(n)%64) | (aN&o<<(uint(p)%64) | aN&q<<(uint(r)%64)) | (int64(uint64(aN)>>(uint(r)%64))&q | int64(uint64(aN)>>(uint(p)%64))&o | (int64(uint64(aN)>>(uint(n)%64))&l | int64(uint64(aN)>>(uint(k)%64))))) * aG
	aO = kB ^ (aN*aH ^ (bg<<(uint(k)%64) | bg&l<<(uint(n)%64) | (bg&o<<(uint(p)%64) | bg&q<<(uint(r)%64)) | (int64(uint64(bg)>>(uint(r)%64))&q | int64(uint64(bg)>>(uint(p)%64))&o | (int64(uint64(bg)>>(uint(n)%64))&l | int64(uint64(bg)>>(uint(k)%64))))))
	bh = (aO<<(uint(k)%64) | aO&l<<(uint(n)%64) | (aO&o<<(uint(p)%64) | aO&q<<(uint(r)%64)) | (int64(uint64(aO)>>(uint(r)%64))&q | int64(uint64(aO)>>(uint(p)%64))&o | (int64(uint64(aO)>>(uint(n)%64))&l | int64(uint64(aO)>>(uint(k)%64))))) * aG
	aj = bh<<(uint(k)%64) | bh&l<<(uint(n)%64) | (bh&o<<(uint(p)%64) | bh&q<<(uint(r)%64)) | (int64(uint64(bh)>>(uint(r)%64))&q | int64(uint64(bh)>>(uint(p)%64))&o | (int64(uint64(bh)>>(uint(n)%64))&l | int64(uint64(bh)>>(uint(k)%64)))) ^ aO*aH
	bi = (aj<<(uint(k)%64) | aj&l<<(uint(n)%64) | (aj&o<<(uint(p)%64) | aj&q<<(uint(r)%64)) | (int64(uint64(aj)>>(uint(r)%64))&q | int64(uint64(aj)>>(uint(p)%64))&o | (int64(uint64(aj)>>(uint(n)%64))&l | int64(uint64(aj)>>(uint(k)%64))))) * dz
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = base.I64_rotl(bi<<(uint(k)%64)|bi&l<<(uint(n)%64)|(bi&o<<(uint(p)%64)|bi&q<<(uint(r)%64))|(int64(uint64(bi)>>(uint(r)%64))&q|int64(uint64(bi)>>(uint(p)%64))&o|(int64(uint64(bi)>>(uint(n)%64))&l|int64(uint64(bi)>>(uint(k)%64))))^aj*dA, aj)
	aP = dy ^ kC
	bj = (aP<<(uint(k)%64) | aP&l<<(uint(n)%64) | (aP&o<<(uint(p)%64) | aP&q<<(uint(r)%64)) | (int64(uint64(aP)>>(uint(r)%64))&q | int64(uint64(aP)>>(uint(p)%64))&o | (int64(uint64(aP)>>(uint(n)%64))&l | int64(uint64(aP)>>(uint(k)%64))))) * aG
	aQ = kD ^ (aP*aH ^ (bj<<(uint(k)%64) | bj&l<<(uint(n)%64) | (bj&o<<(uint(p)%64) | bj&q<<(uint(r)%64)) | (int64(uint64(bj)>>(uint(r)%64))&q | int64(uint64(bj)>>(uint(p)%64))&o | (int64(uint64(bj)>>(uint(n)%64))&l | int64(uint64(bj)>>(uint(k)%64))))))
	bk = (aQ<<(uint(k)%64) | aQ&l<<(uint(n)%64) | (aQ&o<<(uint(p)%64) | aQ&q<<(uint(r)%64)) | (int64(uint64(aQ)>>(uint(r)%64))&q | int64(uint64(aQ)>>(uint(p)%64))&o | (int64(uint64(aQ)>>(uint(n)%64))&l | int64(uint64(aQ)>>(uint(k)%64))))) * aG
	ak = bk<<(uint(k)%64) | bk&l<<(uint(n)%64) | (bk&o<<(uint(p)%64) | bk&q<<(uint(r)%64)) | (int64(uint64(bk)>>(uint(r)%64))&q | int64(uint64(bk)>>(uint(p)%64))&o | (int64(uint64(bk)>>(uint(n)%64))&l | int64(uint64(bk)>>(uint(k)%64)))) ^ aQ*aH
	bl = (ak<<(uint(k)%64) | ak&l<<(uint(n)%64) | (ak&o<<(uint(p)%64) | ak&q<<(uint(r)%64)) | (int64(uint64(ak)>>(uint(r)%64))&q | int64(uint64(ak)>>(uint(p)%64))&o | (int64(uint64(ak)>>(uint(n)%64))&l | int64(uint64(ak)>>(uint(k)%64))))) * dz
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = base.I64_rotl(bl<<(uint(k)%64)|bl&l<<(uint(n)%64)|(bl&o<<(uint(p)%64)|bl&q<<(uint(r)%64))|(int64(uint64(bl)>>(uint(r)%64))&q|int64(uint64(bl)>>(uint(p)%64))&o|(int64(uint64(bl)>>(uint(n)%64))&l|int64(uint64(bl)>>(uint(k)%64))))^ak*dA, ak)
	pv = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if pv != 0 {
		goto dY
	}
	i1 = 0
dZ:
	i2 = bn - i1
	if uint32(i2) <= uint32(base.I32_wrap_i64(kA)) {
		goto d0
	}
	pw = Fn1967(m, c+416, i2, bL)
	a = m.M
d0:
	if bn == 0 {
		goto d1
	}
	i3 = bn
	dm = dI + 64
d2:
	px = *(*int32)(unsafe.Add(a, uint32(dm+-4)))
	py = *(*int32)(unsafe.Add(a, uint32(dm)))
	Fn1958(m, c+416, px, py)
	a = m.M
	i4 = i3 + -1
	if i4 != 0 {
		i3 = i4
		dm = dm + 76
		goto d2
	}
d1:
	sM = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = sR
dV:
	pz = Fn1966(m, c+88, fd, fc)
	a = m.M
	if pz != 0 {
		aU = bO
		goto e
	}
	if iu == 0 {
		goto d3
	}
	Fn1889(m, c+216, iu+8, c+156, x)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch pA + 1 {
	case 0:
		goto d4
	case 1:
		goto d5
	default:
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s5
	goto k
dE:
	pc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	fc = pc
	fd = bN
	goto aK
e:
	if dk == -2 {
		goto d6
	}
	if dk < 1 {
		goto q
	}
	m.Env.Free(m, bN)
	a = m.M
q:
	if aU == 0 {
		goto p
	}
	goto aN
dU:
	iU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iU {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iU + 1
d7:
	Fn1987(m, c+416, K, B)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fe != pe {
		goto aQ
	}
	dl = c + 12
	pf = m.G0
	bP = pf - 16
	m.G0 = bP
	ff = 4
	iV = *(*int32)(unsafe.Add(a, uint32(dl)))
	pg = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	iW = iV << 1
	if uint32(ff) < uint32(iW) {
		goto d8
	}
	fg = ff
d9:
	Fn259(m, bP+ff, iV, pg, fg, 8, 72)
	a = m.M
	ph = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if ph != 1 {
		goto ea
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	pj = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	Fn257(m, pi, pj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	pl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iX = 72
	base.MemoryCopy(m, pl+fe*iX, c+416, iX)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fe + 1
	aU = 0
	goto e
d8:
	fg = iW
	goto d9
ea:
	pk = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	*(*int32)(unsafe.Add(a, uint32(dl))) = fg
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = pk
	m.G0 = bP + 16
	goto aQ
dY:
	i1 = int32(uint32(bn) >> 1)
	goto dZ
eb:
	N = dn
	i9 = i7
ec:
	ja = *(*int32)(unsafe.Add(a, uint32(N+56)))
	if ja == -2 {
		goto ed
	}
	s6 = *(*int64)(unsafe.Add(a, uint32(N+60)))
	*(*int64)(unsafe.Add(a, uint32(iv))) = s6
	pK = *(*int32)(unsafe.Add(a, uint32(N+68)))
	*(*int32)(unsafe.Add(a, uint32(iv)+8)) = pK
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ja
	s7 = *(*int64)(unsafe.Add(a, uint32(N)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(N)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = td
	jb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jb {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = jb + 1
ee:
	Fn1969(m, c+416, c+344, B)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fi != pL {
		goto aR
	}
	do = c + 12
	pM = m.G0
	bR = pM - 16
	m.G0 = bR
	fj = 4
	jc = *(*int32)(unsafe.Add(a, uint32(do)))
	pN = *(*int32)(unsafe.Add(a, uint32(do)+4))
	jd = jc << 1
	if uint32(fj) < uint32(jd) {
		goto ef
	}
	fk = fj
eg:
	Fn259(m, bR+fj, jc, pN, fk, 8, 72)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if pO != 1 {
		goto eh
	}
	pP = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	Fn257(m, pP, pQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+224))
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = pJ
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = dn
	i7 = i6 * 72
	i8 = dn + i7
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = i8
	if i6 != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = dn
	Fn1885(m, c+200)
	a = m.M
	aU = bO
	goto e
d4:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+220))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	pH = Fn1988(m, dh, pG)
	a = m.M
	Fn544(m, c+416, A, pH, pF)
	a = m.M
	sW = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if sW != 1 {
		aU = bO
		goto e
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = kM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = kM
	sX = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = sX
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = kL
	sY = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = sY
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = kK
	sZ = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = sZ
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = kJ
	s0 = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = s0
	pI = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = pI
	goto k
d3:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	pC = Fn1988(m, dh, pB)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i5 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = i5 + 1
ei:
	Fn544(m, c+416, A, pC, K)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if pD == 0 {
		aU = bO
		goto e
	}
	kF = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = kI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = kI
	sS = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = sS
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = kH
	sT = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = sT
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = kG
	sU = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = sU
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = kF
	sV = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = sV
	pE = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = pE
	goto k
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = jf
	Fn1885(m, c+200)
	a = m.M
	aU = bO
	goto e
ed:
	jf = N + 72
	goto aS
aR:
	fl = 72
	pS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, pS+fi*fl, c+416, fl)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fi + 1
	je = i9 + -72
	if je == 0 {
		jf = i8
		goto aS
	}
	N = N + fl
	i9 = je
	goto ec
ef:
	fk = jd
	goto eg
eh:
	pR = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	*(*int32)(unsafe.Add(a, uint32(do))) = fk
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = pR
	m.G0 = bR + 16
	goto aR
d6:
	jg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jg {
		goto q
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jh
	if jh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto q
bn:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	jo = 0
	goto bo
bp:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+292))
	p1 = base.B2i32(ju == -1)
	if ju == -1 {
		goto ej
	}
	p2 = m.G1
	Fn412(m, c+416, c+292, p2+494272)
	a = m.M
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if p3 == 0 {
		goto ek
	}
	kN = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = kQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = kQ
	tf = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tf
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = kP
	tg = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = tg
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = kO
	th = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = th
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = kN
	ti = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ti
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p4
	jv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jv {
		goto aT
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jw
	if jw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aT:
	U = x
	C = c
	P = E
	Q = z
	ac = 0
	V = A
	as = Z
	at = aa
	goto d
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jy
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(aa)
	dr = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = Z
	if dr == 0 {
		goto O
	}
	jz = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < jz {
		goto O
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = jA
	if jA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
O:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fn == 0 {
		goto aV
	}
	jB = fn << 3
	if jB+fn == -17 {
		goto aV
	}
	qd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.Env.Free(m, qd-jB+-8)
	a = m.M
aV:
	Fn1266(m, c+12)
	a = m.M
	jC = p1
	goto bq
ej:
	p9 = m.G15
	jx = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741824 <= jx {
		goto el
	}
	qa = m.G15
	*(*int32)(unsafe.Add(a, uint32(qa))) = jx + 1
el:
	dq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dq == 0 {
		goto em
	}
	qb = m.G15
	*(*int32)(unsafe.Add(a, uint32(dq)+20)) = qb
	*(*int32)(unsafe.Add(a, uint32(dq)+16)) = A
	jy = dq
	goto aU
ek:
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	Fn1989(m, c+344, A, p5)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if p6 == 1 {
		kR = *(*int64)(unsafe.Add(a, uint32(c)+376))
		*(*int64)(unsafe.Add(a, uint32(c)+240)) = kR
		kS = *(*int64)(unsafe.Add(a, uint32(c)+368))
		*(*int64)(unsafe.Add(a, uint32(c)+232)) = kS
		kT = *(*int64)(unsafe.Add(a, uint32(c)+360))
		*(*int64)(unsafe.Add(a, uint32(c)+224)) = kT
		kU = *(*int64)(unsafe.Add(a, uint32(c)+352))
		*(*int64)(unsafe.Add(a, uint32(c)+216)) = kU
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+420)) = kU
		tj = *(*int64)(unsafe.Add(a, uint32(c)+416))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tj
		*(*int64)(unsafe.Add(a, uint32(c)+428)) = kT
		tk = *(*int64)(unsafe.Add(a, uint32(c)+424))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = tk
		*(*int64)(unsafe.Add(a, uint32(c)+436)) = kS
		tl = *(*int64)(unsafe.Add(a, uint32(c)+432))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = tl
		*(*int64)(unsafe.Add(a, uint32(c)+444)) = kR
		tm = *(*int64)(unsafe.Add(a, uint32(c)+440))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = tm
		p7 = *(*int32)(unsafe.Add(a, uint32(c)+448))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p7
		U = x
		C = c
		P = E
		Q = z
		ac = 0
		V = A
		as = Z
		at = aa
		goto d
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	jy = p8
	goto aU
em:
	qc = m.G1
	Fn167(m, qc+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	jH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < jH {
		goto z
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = jI
	if jI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	goto z
be:
	j5 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < j5 {
		goto u
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = j6
	if j6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	goto u
}
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bn, j5, c, v, j6, fy, A, j7, dT, cK, U, fz, fA, cf, fB, j8 int32
	var fC, fD, fE, j9, bo, fF, ka, dU, kb, kc, kd, fG, ke, bp, kf, kg int32
	var fH, fI, H, I, kh, ki, fJ, dV, fK, kj, kk, fL, dW, fM, cL, fN int32
	var dX, fO, fP, cg, dY, fQ, fR, fS, fT, w, u, B, aO, bS, ch, ci int32
	var cj, cM, kl, km, kn, ko, kp, fU, dZ, fV, fW, fX, fY, kq, fZ, f0 int32
	var f1, d0, d1, d2, d3, bq, d4, d5, d6, d7, bT, f2, cN, cO, kr, ks int32
	var f3, bU, kt, f4, ku, kv, kw, f5, kx, f6, F, ky, ck, cP, f7, f8 int32
	var kz, kA, E, d8, bV, d9, cl, cm, cn, ea, kB, kC, kD, co, kE, kF int32
	var kG, kH, cQ, f9, ga, kI, gb, br, cR, cS, kJ, kK, kL, kM, kN, gc int32
	var kO, gd, G, kP, kQ, kR, kS, kT, cT, kU, cp, kV, kW, kX, kY, kZ int32
	var cU, k0, cq, k1, k2, k3, V, cr, cs, ct, ge, gf, k4, aP, N, bs int32
	var gg, gh, gi, k5, k6, k7, eb, gj, gk, cV, aQ, bt, bu, bv, ec, cW int32
	var cX, gl, ed, ee, ef, eg, gm, cu, cY, cZ, bW, bX, bY, bZ, k8, gn int32
	var eh, gp, k9, la, lb, lc, ld, le, lf, gq, c0, c1, c2, c3, gr, c4 int32
	var c5, gs, gt, ei, gu, b0, lg, c6, c7, lh, bw, ej, gv, ek, gw, li int32
	var gx, el, em, lj, lk, ll, lm, ln, c8, gy, lo, en, bx, lp, lq, lr int32
	var gz, ls, by, eo, c9, lt, bz, ep, gA, lu, gB, eq, gC, lv, lw, lx int32
	var ly, lz, gD, lA, lB, gE, gF, da, aR, bA, er, cv, es, et, eu, ev int32
	var ew, lC, lD, gG, an, db, gH, gI, b1, lE, gJ, gK, gL, gM, aS, ao int32
	var gN, gO, gP, ex, gQ, lF, gR, gS, lG, lH, lI, lJ, lK, lL, lM, dc int32
	var lN, lO, lP, lQ, lR, gT, lS, lT, gU, dd, de, ey, df, lU, bB, ez int32
	var gV, lV, gW, eA, gX, lW, lX, lY, lZ, l4, l5, l6, dg, dh, gY, eB int32
	var J, gZ, g0, g1, l7, cw, l8, di, l9, bC, eC, g2, ma, g3, eD, mb int32
	var mc, md, me, g4, mf, Z, mg, g5, eE, eF, b2, mh, mi, mj, mk, bD int32
	var eG, dj, ml, bE, eH, g6, mm, g7, eI, g8, mn, mo, mp, mq, mr, g9 int32
	var ms, mt, ha, hb, dk, mu, hc, mv, hd, cx, mw, dl, dm, mx, bF, eJ int32
	var he, eK, hf, my, hg, eL, eM, mz, mA, mB, mC, mD, mE, mF, hh, eN int32
	var hi, eO, eP, hj, hk, hl, dn, hm, hn, mG, mH, ho, hp, hq, hr, hs int32
	var mI, mJ, ht, hu, hv, hw, cy, eQ, mK, do, mL, bG, eR, hx, mM, hy int32
	var eS, mN, mO, mP, mQ, mR, aa, mS, W, ab, X, dp, hz, hA, hB, ap int32
	var dq, hC, hD, b3, s, x, b, D, C, ac, ad, eT, eU, eV, mT, hE int32
	var hF, hG, hH, ae, bH, hI, hJ, hK, mU, hL, mV, aT, mW, eW, mX, mY int32
	var eX, hM, b4, hN, t, b5, dr, mZ, eY, eZ, hO, hP, y, aq, b6, m0 int32
	var cz, cA, ds, hQ, e0, hR, hS, hT, e1, hU, hV, e2, e3, e4, e5, e6 int32
	var e7, b7, b8, b9, ca, cb, m1, z, hW, m2, e8, cB, hX, e9, hY, hZ int32
	var dt, cC, fa, m3, h0, aU, fb, h1, bI, m4, h2, h3, h4, du, cD, dv int32
	var h5, h6, dw, m5, dx, m6, bJ, fc, h7, m7, h8, fd, m8, m9, na, nb int32
	var nc, Y, h9, nd, ne, ia, nf, fe, ng, nh, ni, ib, nj, bK, ic, nk int32
	var nl, nm, id, ie, nn, dy, ig, no, np, ih, nq, nr, ns, nt, ii, nu int32
	var nv, nw, nx, ny, nz, ij, dz, nA, ff, ik, K, fg, dA, nB, il, fh int32
	var dB, nC, bL, fi, im, nD, in, fj, nE, nF, nG, nH, nI, io, dC, ip int32
	var fk, nJ, dD, nK, bM, fl, iq, nL, ir, fm, nM, nN, nO, nP, fn, nQ int32
	var fo, nR, is, it, dE, nS, bN, fp, iu, nT, iv, fq, nU, nV, nW, nX int32
	var iw, ix, aV, ar, iy, iz, nY, iA, cc, dF, iB, iC, cd, dG, iD, iE int32
	var nZ, iF, n0, iG, n1, aW, n2, fr, iH, iI, iJ, fs, iK, O, P, Q int32
	var R, S, T, n3, n4, iL, iM, n5, iN, dH, iO, iP, ft, iQ, n6, iR int32
	var n7, n8, n9, oa, iS, iT, ob, oc, od, oe, of, iU, og, dI, oh, bO int32
	var L, bP, bQ, ce, cE, cF, dJ, iV, iW, fu, iX, oi, iY, iZ, i0, fv int32
	var i1, oj, dK, ok, i2, i3, i4, ol, i5, i6, i7, i8, i9, dL, ja, jb int32
	var fw, jc, om, jd, je, jf, jg, fx, jh, on, dM, oo, ji, jj, jk, jl int32
	var jm, jn, jo, bR int32
	var op, jp, jq, jr, js, jt, cG, cH, d, e, f, g, h, i, j, as int64
	var aX, at, dN, ju, au, aY, jv, av, aZ, af, aw, dO, a0, dP, jw, ax int64
	var a1, jx, ay, a2, ag, a3, az, a4, aA, a5, ah, a6, aB, a7, aC, a8 int64
	var ai, a9, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD int64
	var oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT int64
	var oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9 int64
	var pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, jy, jz, jA, jB, pl int64
	var pm, pn, po, jC, jD, jE, jF, pp, pq, pr, ps, pt, pu, pv, pw, px int64
	var py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN int64
	var jG, jH, jI, jJ, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ int64
	var p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf int64
	var qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv int64
	var qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL int64
	var qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, jK, qY, cI, cJ int64
	var k, l, n, o, p, q, r, aD, ba, aE, dQ, jL, aF, bb, jM, aG int64
	var bc, aj, aH, dR, bd, dS, jN, aI, be, jO, aJ, bf, ak, bg, aK, bh int64
	var aL, bi, al, bj, aM, bk, aN, bl, am, bm, qZ, q0, q1, q2, q3, q4 int64
	var jP, jQ, jR, jS, q5, q6, q7, q8, q9, jT, jU, jV, jW, ra, rb, rc int64
	var rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs int64
	var rt, ru, rv, rw, rx, ry, jX, jY, jZ, j0, rz, rA, rB, rC, j1, j2 int64
	var j3, j4, rD, rE, rF, rG int64
	_, _ = kr, nn
	bn = 0
	j5 = m.G0
	c = j5 - 512
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bn)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j6 != 1 {
		goto aI
	}
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= fy {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fy + 1
aJ:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		goto aK
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j7 != 1 {
		goto aL
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1073741823 < uint32(dT) {
		goto Q
	}
	cK = dT << 2
	if 2147483645 <= uint32(cK) {
		goto Q
	}
	if cK != 0 {
		goto aM
	}
	fD = 0
	fE = 4
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fD
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 34359738368
	j9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[1])))
	if fF != 0 {
		dU = fF
		goto aP
	}
	ka = Fn267(m)
	a = m.M
	dU = ka
aP:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(dU)))
	fG = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[2])))
	if fG != 0 {
		bp = fG
		goto aQ
	}
	ke = Fn268(m)
	a = m.M
	bp = ke
aQ:
	kf = *(*int32)(unsafe.Add(a, uint32(kc)+12))
	kg = m.T0[kf].(func(*base.Module, int32) int32)(m, kd)
	a = m.M
	fH = 8
	cG = *(*int64)(unsafe.Add(a, uint32(bp+fH)))
	cH = cG ^ base.I64_extend_i32_u(kg)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	as = -6364136223846793006
	aX = (cH<<(uint(d)%64) | cH&e<<(uint(f)%64) | (cH&g<<(uint(h)%64) | cH&i<<(uint(j)%64)) | (int64(uint64(cG)>>(uint(j)%64))&i | int64(uint64(cG)>>(uint(h)%64))&g | (int64(uint64(cG)>>(uint(f)%64))&e | int64(uint64(cG)>>(uint(d)%64))))) * as
	at = 3278503208170049880
	dN = aX<<(uint(d)%64) | aX&e<<(uint(f)%64) | (aX&g<<(uint(h)%64) | aX&i<<(uint(j)%64)) | (int64(uint64(aX)>>(uint(j)%64))&i | int64(uint64(aX)>>(uint(h)%64))&g | (int64(uint64(aX)>>(uint(f)%64))&e | int64(uint64(aX)>>(uint(d)%64)))) ^ cH*at
	ju = *(*int64)(unsafe.Add(a, uint32(bp)+56))
	au = dN ^ ju
	aY = (au<<(uint(d)%64) | au&e<<(uint(f)%64) | (au&g<<(uint(h)%64) | au&i<<(uint(j)%64)) | (int64(uint64(au)>>(uint(j)%64))&i | int64(uint64(au)>>(uint(h)%64))&g | (int64(uint64(au)>>(uint(f)%64))&e | int64(uint64(au)>>(uint(d)%64))))) * as
	jv = *(*int64)(unsafe.Add(a, uint32(bp)+32))
	av = au*at ^ (aY<<(uint(d)%64) | aY&e<<(uint(f)%64) | (aY&g<<(uint(h)%64) | aY&i<<(uint(j)%64)) | (int64(uint64(aY)>>(uint(j)%64))&i | int64(uint64(aY)>>(uint(h)%64))&g | (int64(uint64(aY)>>(uint(f)%64))&e | int64(uint64(aY)>>(uint(d)%64))))) ^ jv
	aZ = (av<<(uint(d)%64) | av&e<<(uint(f)%64) | (av&g<<(uint(h)%64) | av&i<<(uint(j)%64)) | (int64(uint64(av)>>(uint(j)%64))&i | int64(uint64(av)>>(uint(h)%64))&g | (int64(uint64(av)>>(uint(f)%64))&e | int64(uint64(av)>>(uint(d)%64))))) * as
	af = aZ<<(uint(d)%64) | aZ&e<<(uint(f)%64) | (aZ&g<<(uint(h)%64) | aZ&i<<(uint(j)%64)) | (int64(uint64(aZ)>>(uint(j)%64))&i | int64(uint64(aZ)>>(uint(h)%64))&g | (int64(uint64(aZ)>>(uint(f)%64))&e | int64(uint64(aZ)>>(uint(d)%64)))) ^ av*at
	aw = *(*int64)(unsafe.Add(a, uint32(bp)))
	dO = aw ^ -1
	a0 = (af<<(uint(d)%64) | af&e<<(uint(f)%64) | (af&g<<(uint(h)%64) | af&i<<(uint(j)%64)) | (int64(uint64(af)>>(uint(j)%64))&i | int64(uint64(af)>>(uint(h)%64))&g | (int64(uint64(af)>>(uint(f)%64))&e | int64(uint64(af)>>(uint(d)%64))))) * dO
	dP = aw<<(uint(d)%64) | aw&e<<(uint(f)%64) | (aw&g<<(uint(h)%64) | aw&i<<(uint(j)%64)) | (int64(uint64(aw)>>(uint(j)%64))&i | int64(uint64(aw)>>(uint(h)%64))&g | (int64(uint64(aw)>>(uint(f)%64))&e | int64(uint64(aw)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = base.I64_rotl(a0<<(uint(d)%64)|a0&e<<(uint(f)%64)|(a0&g<<(uint(h)%64)|a0&i<<(uint(j)%64))|(int64(uint64(a0)>>(uint(j)%64))&i|int64(uint64(a0)>>(uint(h)%64))&g|(int64(uint64(a0)>>(uint(f)%64))&e|int64(uint64(a0)>>(uint(d)%64))))^af*dP, af)
	jw = *(*int64)(unsafe.Add(a, uint32(bp)+48))
	ax = dN ^ jw
	a1 = (ax<<(uint(d)%64) | ax&e<<(uint(f)%64) | (ax&g<<(uint(h)%64) | ax&i<<(uint(j)%64)) | (int64(uint64(ax)>>(uint(j)%64))&i | int64(uint64(ax)>>(uint(h)%64))&g | (int64(uint64(ax)>>(uint(f)%64))&e | int64(uint64(ax)>>(uint(d)%64))))) * as
	jx = *(*int64)(unsafe.Add(a, uint32(bp)+40))
	ay = ax*at ^ (a1<<(uint(d)%64) | a1&e<<(uint(f)%64) | (a1&g<<(uint(h)%64) | a1&i<<(uint(j)%64)) | (int64(uint64(a1)>>(uint(j)%64))&i | int64(uint64(a1)>>(uint(h)%64))&g | (int64(uint64(a1)>>(uint(f)%64))&e | int64(uint64(a1)>>(uint(d)%64))))) ^ jx
	a2 = (ay<<(uint(d)%64) | ay&e<<(uint(f)%64) | (ay&g<<(uint(h)%64) | ay&i<<(uint(j)%64)) | (int64(uint64(ay)>>(uint(j)%64))&i | int64(uint64(ay)>>(uint(h)%64))&g | (int64(uint64(ay)>>(uint(f)%64))&e | int64(uint64(ay)>>(uint(d)%64))))) * as
	ag = a2<<(uint(d)%64) | a2&e<<(uint(f)%64) | (a2&g<<(uint(h)%64) | a2&i<<(uint(j)%64)) | (int64(uint64(a2)>>(uint(j)%64))&i | int64(uint64(a2)>>(uint(h)%64))&g | (int64(uint64(a2)>>(uint(f)%64))&e | int64(uint64(a2)>>(uint(d)%64)))) ^ ay*at
	a3 = (ag<<(uint(d)%64) | ag&e<<(uint(f)%64) | (ag&g<<(uint(h)%64) | ag&i<<(uint(j)%64)) | (int64(uint64(ag)>>(uint(j)%64))&i | int64(uint64(ag)>>(uint(h)%64))&g | (int64(uint64(ag)>>(uint(f)%64))&e | int64(uint64(ag)>>(uint(d)%64))))) * dO
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = base.I64_rotl(a3<<(uint(d)%64)|a3&e<<(uint(f)%64)|(a3&g<<(uint(h)%64)|a3&i<<(uint(j)%64))|(int64(uint64(a3)>>(uint(j)%64))&i|int64(uint64(a3)>>(uint(h)%64))&g|(int64(uint64(a3)>>(uint(f)%64))&e|int64(uint64(a3)>>(uint(d)%64))))^ag*dP, ag)
	az = dN ^ jx
	a4 = (az<<(uint(d)%64) | az&e<<(uint(f)%64) | (az&g<<(uint(h)%64) | az&i<<(uint(j)%64)) | (int64(uint64(az)>>(uint(j)%64))&i | int64(uint64(az)>>(uint(h)%64))&g | (int64(uint64(az)>>(uint(f)%64))&e | int64(uint64(az)>>(uint(d)%64))))) * as
	aA = ju ^ (az*at ^ (a4<<(uint(d)%64) | a4&e<<(uint(f)%64) | (a4&g<<(uint(h)%64) | a4&i<<(uint(j)%64)) | (int64(uint64(a4)>>(uint(j)%64))&i | int64(uint64(a4)>>(uint(h)%64))&g | (int64(uint64(a4)>>(uint(f)%64))&e | int64(uint64(a4)>>(uint(d)%64))))))
	a5 = (aA<<(uint(d)%64) | aA&e<<(uint(f)%64) | (aA&g<<(uint(h)%64) | aA&i<<(uint(j)%64)) | (int64(uint64(aA)>>(uint(j)%64))&i | int64(uint64(aA)>>(uint(h)%64))&g | (int64(uint64(aA)>>(uint(f)%64))&e | int64(uint64(aA)>>(uint(d)%64))))) * as
	ah = a5<<(uint(d)%64) | a5&e<<(uint(f)%64) | (a5&g<<(uint(h)%64) | a5&i<<(uint(j)%64)) | (int64(uint64(a5)>>(uint(j)%64))&i | int64(uint64(a5)>>(uint(h)%64))&g | (int64(uint64(a5)>>(uint(f)%64))&e | int64(uint64(a5)>>(uint(d)%64)))) ^ aA*at
	a6 = (ah<<(uint(d)%64) | ah&e<<(uint(f)%64) | (ah&g<<(uint(h)%64) | ah&i<<(uint(j)%64)) | (int64(uint64(ah)>>(uint(j)%64))&i | int64(uint64(ah)>>(uint(h)%64))&g | (int64(uint64(ah)>>(uint(f)%64))&e | int64(uint64(ah)>>(uint(d)%64))))) * dO
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = base.I64_rotl(a6<<(uint(d)%64)|a6&e<<(uint(f)%64)|(a6&g<<(uint(h)%64)|a6&i<<(uint(j)%64))|(int64(uint64(a6)>>(uint(j)%64))&i|int64(uint64(a6)>>(uint(h)%64))&g|(int64(uint64(a6)>>(uint(f)%64))&e|int64(uint64(a6)>>(uint(d)%64))))^ah*dP, ah)
	aB = dN ^ jv
	a7 = (aB<<(uint(d)%64) | aB&e<<(uint(f)%64) | (aB&g<<(uint(h)%64) | aB&i<<(uint(j)%64)) | (int64(uint64(aB)>>(uint(j)%64))&i | int64(uint64(aB)>>(uint(h)%64))&g | (int64(uint64(aB)>>(uint(f)%64))&e | int64(uint64(aB)>>(uint(d)%64))))) * as
	aC = jw ^ (aB*at ^ (a7<<(uint(d)%64) | a7&e<<(uint(f)%64) | (a7&g<<(uint(h)%64) | a7&i<<(uint(j)%64)) | (int64(uint64(a7)>>(uint(j)%64))&i | int64(uint64(a7)>>(uint(h)%64))&g | (int64(uint64(a7)>>(uint(f)%64))&e | int64(uint64(a7)>>(uint(d)%64))))))
	a8 = (aC<<(uint(d)%64) | aC&e<<(uint(f)%64) | (aC&g<<(uint(h)%64) | aC&i<<(uint(j)%64)) | (int64(uint64(aC)>>(uint(j)%64))&i | int64(uint64(aC)>>(uint(h)%64))&g | (int64(uint64(aC)>>(uint(f)%64))&e | int64(uint64(aC)>>(uint(d)%64))))) * as
	ai = a8<<(uint(d)%64) | a8&e<<(uint(f)%64) | (a8&g<<(uint(h)%64) | a8&i<<(uint(j)%64)) | (int64(uint64(a8)>>(uint(j)%64))&i | int64(uint64(a8)>>(uint(h)%64))&g | (int64(uint64(a8)>>(uint(f)%64))&e | int64(uint64(a8)>>(uint(d)%64)))) ^ aC*at
	a9 = (ai<<(uint(d)%64) | ai&e<<(uint(f)%64) | (ai&g<<(uint(h)%64) | ai&i<<(uint(j)%64)) | (int64(uint64(ai)>>(uint(j)%64))&i | int64(uint64(ai)>>(uint(h)%64))&g | (int64(uint64(ai)>>(uint(f)%64))&e | int64(uint64(ai)>>(uint(d)%64))))) * dO
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = base.I64_rotl(a9<<(uint(d)%64)|a9&e<<(uint(f)%64)|(a9&g<<(uint(h)%64)|a9&i<<(uint(j)%64))|(int64(uint64(a9)>>(uint(j)%64))&i|int64(uint64(a9)>>(uint(h)%64))&g|(int64(uint64(a9)>>(uint(f)%64))&e|int64(uint64(a9)>>(uint(d)%64))))^ai*dP, ai)
	Fn293(m, c+432, fH, bo)
	a = m.M
	oq = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = or
	os = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ov
	fI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= fI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fI + 1
aR:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = A
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	kh = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(kh)
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if fJ == 2 {
		goto aS
	}
	dV = fJ
aT:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if fL == 2 {
		goto aU
	}
	dW = fL
aV:
	if dW&3 == 2 {
		goto R
	}
	fM = 1
	if dW&fM != 0 {
		goto R
	}
	if dV&1 != 0 {
		cg = fM
		goto S
	}
	cL = m.Env.Malloc(m, int32(8))
	a = m.M
	if cL == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = 73
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(fN)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cL
	dX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dX
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(fN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dX
	fO = m.G1
	*(*int32)(unsafe.Add(a, uint32(cL))) = fO + 52914
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fO + 493488
	bO = l3
	L = c
	bP = v
	bQ = A
	ce = dX
	cE = H
	cF = I
l:
	*(*uint8)(unsafe.Add(a, uint32(bO)+36)) = uint8(cF)
	dJ = *(*int32)(unsafe.Add(a, uint32(bO)+28))
	*(*int32)(unsafe.Add(a, uint32(bO)+28)) = cE
	if dJ == 0 {
		goto t
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iV {
		goto t
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iW
	if iW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
t:
	fu = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if fu == 0 {
		goto T
	}
	iX = fu << 3
	if iX+fu == -17 {
		goto T
	}
	oi = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m.Env.Free(m, oi-iX+-8)
	a = m.M
T:
	Fn1266(m, L+12)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(L)+348))
	if ce&base.B2i32(iY != -1) == 0 {
		goto U
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(L)+352))
	i0 = *(*int32)(unsafe.Add(a, uint32(L)+356))
	if i0 == 0 {
		goto aX
	}
	fv = iZ
	i1 = i0
aY:
	oj = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(fv)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[3])))
	if 0 < ok {
		goto aZ
	}
	Fn224(m, dK)
	a = m.M
u:
	i4 = i1 + -1
	if i4 != 0 {
		fv = fv + 4
		i1 = i4
		goto aY
	}
aX:
	if iY == 0 {
		goto U
	}
	m.Env.Free(m, iZ)
	a = m.M
U:
	if ce == 0 {
		goto v
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < i5 {
		goto v
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = i6
	if i6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	i7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i7 {
		bR = L
		goto e
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i8
	if i8 != 0 {
		bR = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bR = L
e:
	m.G0 = bR + 512
	return
Q:
	fC = m.G1
	Fn217(m, fC+201954, 35, fC+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	j8 = m.G1
	Fn167(m, j8+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = -1
	goto aO
aM:
	fB = m.Env.Malloc(m, cK)
	a = m.M
	if fB != 0 {
		fD = dT
		fE = fB
		goto aN
	}
	Fn194(m, 4, cK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	U = m.Env.Malloc(m, int32(72))
	a = m.M
	if U == 0 {
		goto a0
	}
	fz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fz + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = v
	fA = -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fA
	op = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = op
	cf = m.G1
	jp = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(U)+40)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(U)+48)) = jt
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = jt
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = js
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = jr
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = jq
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = jp
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = fA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	bR = c
	goto e
aS:
	dV = ki
	goto aT
V:
	if jd == 0 {
		goto w
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if je == -1 {
		goto w
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+352))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if jg == 0 {
		goto a2
	}
	fx = jf
	jh = jg
a3:
	on = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(fx)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[3])))
	if 0 < oo {
		goto a4
	}
	Fn224(m, dM)
	a = m.M
x:
	jk = jh + -1
	if jk != 0 {
		fx = fx + 4
		jh = jk
		goto a3
	}
a2:
	if je == 0 {
		goto w
	}
	m.Env.Free(m, jf)
	a = m.M
w:
	if iM == 0 {
		goto y
	}
	jl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jl {
		goto y
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jm
	if jm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	jn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jn {
		bR = b
		goto e
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jo
	if jo != 0 {
		bR = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bR = b
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i9
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(ad)
	dL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = ac
	if dL == 0 {
		goto z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ja {
		goto z
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = jb
	if jb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
z:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fw == 0 {
		goto X
	}
	jc = fw << 3
	if jc+fw == -17 {
		goto X
	}
	om = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, om-jc+-8)
	a = m.M
X:
	Fn1266(m, b+12)
	a = m.M
	jd = n7
	goto V
a5:
	ol = m.G1
	Fn167(m, ol+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if n3 != 1 {
		goto a6
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iL = n4
a7:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = iL + eT
	iM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if iM == 0 {
		goto a8
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n5
	ry = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ry
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = iN
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(ad)
	dH = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = ac
	if dH == iN {
		goto A
	}
	iO = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iO {
		goto A
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iP
	if iP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
A:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ft == 0 {
		goto Y
	}
	iQ = ft << 3
	if iQ+ft == -17 {
		goto Y
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, n6-iQ+-8)
	a = m.M
Y:
	jd = 1
	goto V
a:
	bO = O
	L = P
	bP = Q
	bQ = R
	ce = 1
	cE = S
	cF = T
	goto l
B:
	eV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if eV == mT {
		goto g
	}
	if fK == 255 {
		goto a9
	}
	hE = fK
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hF {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hF + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	hG = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	hH = b + 260
	ae = b + 440
	bH = b + 448
	hI = b + 160 | 4
	hJ = D
	hK = eU
bc:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if mU != -1 {
		goto bd
	}
	hL = m.G1
	mV = m.G0
	aT = mV - 32
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = hL + 50028
	mW = 1
	*(*uint16)(unsafe.Add(a, uint32(aT)+28)) = uint16(mW)
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = hL + 495412
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = aT + 12
	Fn2771(m, aT+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bo != 0 {
		goto be
	}
	s = l0
	x = l3
	b = c
	D = v
	C = A
	ac = H
	ad = I
	eT = 0
	eU = bn
	goto B
R:
	if dV&1 != 0 {
		goto bf
	}
	fP = 2
bg:
	cg = fP
	goto S
aU:
	dW = kk
	goto aV
bf:
	fP = 3
	goto bg
be:
	fQ = dY + bo*76
	fR = 1
	fS = cg & fR
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	w = c + 440
	u = dY
	B = 0
	aO = bn
	bS = bn
	ch = bn
	ci = bn
	cj = bn
Z:
	cM = u + 76
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	if kl != 0 {
		goto bh
	}
	km = *(*int32)(unsafe.Add(a, uint32(u+68)))
	kn = *(*int32)(unsafe.Add(a, uint32(u+60)))
	ko = *(*int32)(unsafe.Add(a, uint32(u+64)))
	Fn1963(m, c+360, km+8, kn, ko, l3)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, uint32(c)+360))
	switch kp + 1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	case 3:
		goto bk
	}
	pa = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pe
	O = l3
	P = c
	Q = v
	R = A
	S = H
	T = I
	goto a
aa:
	ex = *(*int32)(unsafe.Add(a, uint32(u)+56))
	gQ = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < gQ {
		gR = ex
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = gQ + 1
	lF = *(*int32)(unsafe.Add(a, uint32(u)+56))
	gR = lF
bl:
	gS = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = gR
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = gS
	lG = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = lG + 296
	if aS == 0 {
		goto bm
	}
	lH = *(*int32)(unsafe.Add(a, uint32(u)+68))
	Fn1874(m, c+288, lH+8, c+276, l3)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(c)+288))
	switch lI + 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	pS = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pW
C:
	Fn1962(m, c+160)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(c)+276))
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	Fn2525(m, mI, mJ)
	a = m.M
	O = l3
	P = c
	Q = v
	R = A
	S = H
	T = I
	goto a
ab:
	aS = c + 272
	ao = gJ
	gN = gK
	gO = gL
	gP = gM
	goto aa
D:
	lE = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if lE == 2 {
		aS = 0
		ao = bW
		gN = bX
		gO = bY
		gP = bZ
		goto aa
	}
	gJ = bW
	gK = bX
	gL = bY
	gM = bZ
	goto ab
E:
	lC = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	lD = *(*int32)(unsafe.Add(a, uint32(cv+20)))
	Fn1958(m, c+24, lC, lD)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if gG == 2 {
		b1 = et
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+280))
	db = *(*int32)(unsafe.Add(a, uint32(an)))
	if gG != 0 {
		goto bp
	}
	if 1073741823 < db {
		b1 = an
		goto h
	}
	gH = db + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gH
	if gH == 0 {
		goto ac
	}
	b1 = an
h:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = er
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = cv
	gJ = b1
	gK = eu
	gL = ev
	gM = ew
	goto ab
d:
	if cM != fQ {
		u = cM
		B = aR
		aO = bA
		goto Z
	}
	s = l0
	x = l3
	b = c
	D = v
	C = A
	ac = H
	ad = I
	eT = aR
	eU = bS
	goto B
bi:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if bx == 0 {
		aR = B
		bA = aO
		goto d
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(u+74))))
	if lp != 0 {
		goto bq
	}
	lq = *(*int32)(unsafe.Add(a, uint32(u+56)))
	Fn576(m, c+432, A, lq, bx)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if lr == 0 {
		da = aO
		goto m
	}
	jy = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = jB
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gz
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = jB
	pl = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = pl
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = jA
	pm = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = pm
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = jz
	pn = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = pn
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = jy
	po = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = po
	ls = *(*int32)(unsafe.Add(a, uint32(c)+464))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ls
	bO = l3
	L = c
	bP = v
	bQ = A
	ce = gz
	cE = H
	cF = I
	goto l
bj:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+364))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+368))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b0) <= uint32(lg-c6) {
		goto br
	}
	c7 = c + 12
	lh = m.G0
	bw = lh - 16
	m.G0 = bw
	ej = b0 + c6
	if uint32(b0) <= uint32(ej) {
		goto bs
	}
	gv = 0
	Fn257(m, gv, gv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn1259(m, c+360)
	a = m.M
	aR = B
	bA = aO
	goto d
n:
	pi = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pk
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0))) = c2
	gr = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if gr == 2 {
		O = l3
		P = c
		Q = v
		R = A
		S = H
		T = I
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if gr != 0 {
		goto bt
	}
	if 1073741823 < c5 {
		O = l3
		P = c
		Q = v
		R = A
		S = H
		T = I
		goto a
	}
	gs = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = gs
	if gs == 0 {
		goto ad
	}
	O = l3
	P = c
	Q = v
	R = A
	S = H
	T = I
	goto a
bu:
	pf = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ph
	le = *(*int32)(unsafe.Add(a, uint32(c)+292))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+288))
	gq = 1
	c0 = lf
	c1 = le
	c2 = gq
	c3 = gq
	goto n
bh:
	fU = 2
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = fU
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if uint32(dZ) < uint32(fU) {
		goto bv
	}
	fV = u + 32
	fW = 0
	fX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fY = base.B2i32(fS == fW) & base.B2i32(fX != fW)
	if uint32(cg) < 2 {
		cu = fV
		cY = fY
		cZ = aO
		bW = bS
		bX = ch
		bY = ci
		bZ = cj
		goto o
	}
	kq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d0 = fX
	d1 = fV
	d2 = fY
	d3 = kq
bw:
	if d0 == 0 {
		cu = d1
		cY = d2
		cZ = aO
		bW = bS
		bX = ch
		bY = ci
		bZ = cj
		goto o
	}
	bq = d3
	d4 = bS
	d5 = ch
	d6 = ci
	d7 = cj
bx:
	bT = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f2 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = f2 + 1
by:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = cN
	cO = m.Env.PyDict_GetItemRef(m, v, bT, c+360)
	a = m.M
	kr = base.B2i32(cO < cN)
	if cO < cN {
		goto bz
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if cO != 0 {
		goto bA
	}
	f3 = 0
bB:
	ck = f3
	cP = d4
ae:
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f7 {
		goto af
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = f8
	if f8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
af:
	if cO < cN {
		goto bu
	}
	if ck == 0 {
		gl = ck
		ed = cP
		ee = d5
		ef = d6
		eg = d7
		goto ag
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	E = ck
	d8 = kz << 4
	bV = kA
	d9 = cP
	cl = d5
	cm = d6
	cn = d7
bC:
	if d8 == 0 {
		goto bD
	}
	ea = 0
	kB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB)+87)))
	if kC&16 != 0 {
		aQ = ea
		bt = cl
		bu = cm
		bv = cn
		goto f
	}
	kD = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < co {
		goto F
	}
	kE = m.G6
	*(*int32)(unsafe.Add(a, uint32(kE))) = co + 1
	if co == 1073741823 {
		goto F
	}
	kF = m.G6
	*(*int32)(unsafe.Add(a, uint32(kF))) = co
	if co != 0 {
		goto F
	}
	kG = m.G6
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
F:
	kH = *(*int32)(unsafe.Add(a, uint32(bV)))
	switch kH {
	default:
	case 1:
		goto bE
	case 2:
		goto bF
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < f9 {
		br = cQ
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = f9 + 1
	br = cQ
G:
	cR = m.Env.PyObject_GetItem(m, E, br)
	a = m.M
	if cR != 0 {
		aP = cl
		N = cm
		bs = cn
		goto ah
	}
	cS = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cS == 0 {
		goto bG
	}
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[14])))
	if kL == 2 {
		goto bH
	}
	Fn187(m, c+511)
	a = m.M
bH:
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[15])))
	if kK != kN {
		goto bI
	}
	Fn193(m, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if cY != 0 {
		goto D
	}
	Fn610(m, c+432, cu, v)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if k8 != 0 {
		goto bJ
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+436))
	if gn == 0 {
		goto D
	}
	Fn1873(m, c+432, gn)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(c)+436))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if gp != -1 {
		goto bK
	}
	if eh == 2 {
		goto D
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	er = k9
	cv = cu
	es = eh
	et = bW
	eu = bX
	ev = bY
	ew = bZ
	goto E
bv:
	fZ = u + 32
	f0 = 0
	f1 = base.B2i32(fS == f0) & base.B2i32(dZ != f0)
	if uint32(cg) < 2 {
		cu = fZ
		cY = f1
		cZ = aO
		bW = bS
		bX = ch
		bY = ci
		bZ = cj
		goto o
	}
	d0 = dZ
	d1 = fZ
	d2 = f1
	d3 = u + 4
	goto bw
bL:
	cu = d1
	cY = d2
	cZ = gl
	bW = ed
	bX = ee
	bY = ef
	bZ = eg
	goto o
bz:
	bU = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bU == 0 {
		goto bM
	}
	kt = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[14])))
	if ku == 2 {
		goto bN
	}
	Fn187(m, c+511)
	a = m.M
bN:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[15])))
	if f4 == kw {
		goto bO
	}
	f5 = 0
	kx = m.G0
	f6 = 48
	F = kx - f6
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(f5)
	*(*uint8)(unsafe.Add(a, uint32(F)+36)) = uint8(f5)
	ky = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+47)) = uint8(ky)
	Fn3039(m, F+36, F+47)
	a = m.M
	ow = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = oz
	m.G0 = F + f6
	oA = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = oD
	ck = bU
	cP = f4
	goto ae
bA:
	f3 = ks
	goto bB
bO:
	Fn193(m, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn189(m, c+288)
	a = m.M
	ck = bU
	cP = d4
	goto ae
ag:
	gm = bq + 24
	if gm != d3+d0*24 {
		bq = gm
		d4 = ed
		d5 = ee
		d6 = ef
		d7 = eg
		goto bx
	}
	goto bL
bP:
	gl = aQ
	ed = cX
	ee = bt
	ef = bu
	eg = bv
	goto ag
f:
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		cX = ec
		goto ai
	}
	cW = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cW
	if cW != 0 {
		cX = cW
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	cX = cW
ai:
	if aQ != 0 {
		E = aQ
		d8 = d8 + -16
		bV = bV + 16
		d9 = cX
		cl = bt
		cm = bu
		cn = bv
		goto bC
	}
	goto bP
ah:
	gg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gg {
		goto aj
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gh
	if gh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aj:
	if cR == 0 {
		goto bQ
	}
	aQ = cR
	bt = aP
	bu = N
	bv = bs
	goto f
bR:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	k4 = m.G1
	Fn167(m, k4+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	kT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(kT)+84))
	if cT&268435456 == 0 {
		goto bT
	}
	er = E
	cv = bq
	es = 0
	et = d9
	eu = cl
	ev = cm
	ew = cn
	goto E
bF:
	oF = int64(*(*uint32)(unsafe.Add(a, uint32(bV+4))))
	gb = m.Env.PyLong_FromLongLong(m, 0-oF)
	a = m.M
	if gb == 0 {
		goto bS
	}
	br = gb
	goto G
bE:
	oE = int64(*(*uint32)(unsafe.Add(a, uint32(bV+4))))
	ga = m.Env.PyLong_FromUnsignedLongLong(m, oE)
	a = m.M
	if ga != 0 {
		br = ga
		goto G
	}
	kI = m.G1
	Fn167(m, kI+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+376))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+380))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+384))
	aP = kR
	N = kS
	bs = kQ
	goto ah
bG:
	Fn189(m, c+360)
	a = m.M
	goto ak
bI:
	gc = 0
	kO = m.G0
	gd = 48
	G = kO - gd
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = cS
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(gc)
	*(*uint8)(unsafe.Add(a, uint32(G)+36)) = uint8(gc)
	kP = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+47)) = uint8(kP)
	Fn3039(m, G+36, G+47)
	a = m.M
	oG = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = oJ
	m.G0 = G + gd
	oK = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = oN
	goto ak
bT:
	kU = m.G6
	cp = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < cp {
		cU = cT
		goto H
	}
	kV = m.G6
	*(*int32)(unsafe.Add(a, uint32(kV))) = cp + 1
	if cp == 1073741823 {
		cU = cT
		goto H
	}
	kW = m.G6
	*(*int32)(unsafe.Add(a, uint32(kW))) = cp
	if cp != 0 {
		cU = cT
		goto H
	}
	kX = m.G6
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+84))
	cU = kZ
H:
	if cU&536870912 != 0 {
		er = E
		cv = bq
		es = 1
		et = d9
		eu = cl
		ev = cm
		ew = cn
		goto E
	}
	k0 = m.G14
	cq = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < cq {
		goto I
	}
	k1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(k1))) = cq + 1
	if cq == 1073741823 {
		goto I
	}
	k2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(k2))) = cq
	if cq != 0 {
		goto I
	}
	k3 = m.G14
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
I:
	V = m.Env.Malloc(m, int32(72))
	a = m.M
	if V == 0 {
		goto bR
	}
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if cr < 1073741824 {
		goto bU
	}
	cs = m.G1
	oO = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = oS
J:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	ge = -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ge
	oY = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(V)+48)) = o3
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = ge
	gf = 1
	c0 = V
	c1 = gf
	c2 = 0
	c3 = gf
	goto n
bU:
	*(*int32)(unsafe.Add(a, uint32(E))) = cr + 1
	ct = m.G1
	oT = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = oX
	if cr == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto J
bQ:
	if bs == 0 {
		aQ = cR
		bt = aP
		bu = N
		bv = bs
		goto f
	}
	if aP == 0 {
		goto bV
	}
	gi = *(*int32)(unsafe.Add(a, uint32(N)))
	if gi == 0 {
		goto bW
	}
	m.T0[gi].(func(*base.Module, int32))(m, aP)
	a = m.M
bW:
	k5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if k5 == 0 {
		aQ = ea
		bt = aP
		bu = N
		bv = bs
		goto f
	}
	m.Env.Free(m, aP)
	a = m.M
	aQ = ea
	bt = aP
	bu = N
	bv = bs
	goto f
bV:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[3])))
	if 0 < k7 {
		goto bX
	}
	Fn224(m, N)
	a = m.M
	cV = 0
K:
	aQ = 0
	bt = cV
	bu = N
	bv = bs
	goto f
bX:
	eb = 0
	gj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gj {
		cV = eb
		goto K
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gk
	if gk != 0 {
		cV = eb
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	cV = eb
	goto K
bK:
	o7 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = o9
	lc = *(*int32)(unsafe.Add(a, uint32(c)+440))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+444))
	c0 = lc
	c1 = ld
	c2 = gp
	c3 = eh
	goto n
bJ:
	o4 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = o6
	la = *(*int32)(unsafe.Add(a, uint32(c)+440))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+444))
	c0 = la
	c1 = lb
	c2 = 1
	c3 = cZ
	goto n
ad:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	O = l3
	P = c
	Q = v
	R = A
	S = H
	T = I
	goto a
bt:
	if 1073741823 < c5 {
		O = l3
		P = c
		Q = v
		R = A
		S = H
		T = I
		goto a
	}
	gt = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = gt
	if gt != 0 {
		O = l3
		P = c
		Q = v
		R = A
		S = H
		T = I
		goto a
	}
	goto ad
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = en + b0
	if ei == 0 {
		aR = B
		bA = ei
		goto d
	}
	m.Env.Free(m, gu)
	a = m.M
	aR = B
	bA = ei
	goto d
al:
	gy = b0 * 72
	if gy == 0 {
		en = c8
		goto L
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, lo+c8*72, gu, gy)
	en = c8
	goto L
br:
	if b0 == 0 {
		en = c6
		goto L
	}
	c8 = c6
	goto al
bY:
	ln = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c8 = ln
	goto al
bs:
	ek = 4
	gw = *(*int32)(unsafe.Add(a, uint32(c7)))
	li = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	gx = gw << 1
	if uint32(ej) < uint32(gx) {
		goto bZ
	}
	el = ej
b0:
	if uint32(el) < uint32(ek) {
		goto b1
	}
	em = el
b2:
	Fn259(m, bw+ek, gw, li, em, 8, 72)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if lj != 1 {
		goto b3
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	Fn257(m, lk, ll)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	el = gx
	goto b0
b1:
	em = ek
	goto b2
b3:
	lm = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(c7))) = em
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = lm
	m.G0 = bw + 16
	goto bY
m:
	aR = B + 1
	bA = da
	goto d
bq:
	by = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if by == -1 {
		goto b4
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if eo != by {
		goto am
	}
	c9 = c + 348
	lt = m.G0
	bz = lt - 16
	m.G0 = bz
	ep = 4
	gA = *(*int32)(unsafe.Add(a, uint32(c9)))
	lu = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	gB = gA << 1
	if uint32(ep) < uint32(gB) {
		goto b5
	}
	eq = ep
b6:
	gC = 4
	Fn3040(m, bz+ep, gA, lu, eq, gC, gC)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if lv != 1 {
		goto b7
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	Fn257(m, lw, lx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[3])))
	if 0 < lB {
		goto b8
	}
	Fn224(m, bx)
	a = m.M
	aR = B + 1
	bA = by
	goto d
am:
	lz = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(lz+eo<<2))) = bx
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = eo + gD
	aR = B + gD
	bA = by
	goto d
b5:
	eq = gB
	goto b6
b7:
	ly = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(c9))) = eq
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = ly
	m.G0 = bz + 16
	goto am
b8:
	gE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gE {
		da = by
		goto m
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gF
	if gF != 0 {
		da = by
		goto m
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	da = by
	goto m
ac:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	b1 = an
	goto h
bp:
	if 1073741823 < db {
		b1 = an
		goto h
	}
	gI = db + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gI
	if gI != 0 {
		b1 = an
		goto h
	}
	goto ac
b:
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = gS
	if dp == 0 {
		goto M
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hz {
		goto M
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = hA
	if hA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
M:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if hB == 2 {
		b3 = ab
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+280))
	dq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hB != 0 {
		goto b9
	}
	if 1073741823 < dq {
		b3 = ap
		goto i
	}
	hC = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hC
	if hC == 0 {
		goto an
	}
	b3 = ap
i:
	if cM != fQ {
		u = cM
		B = W
		aO = b3
		bS = X
		ch = gN
		ci = gO
		cj = gP
		goto Z
	}
	s = l0
	x = l3
	b = c
	D = v
	C = A
	ac = H
	ad = I
	eT = W
	eU = X
	goto B
ao:
	Fn1964(m, c+72, hu)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hw {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hw + 1
ca:
	cy = m.G1
	pX = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(w))) = p1
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eQ != mK {
		goto ap
	}
	do = c + 12
	mL = m.G0
	bG = mL - 16
	m.G0 = bG
	eR = 4
	hx = *(*int32)(unsafe.Add(a, uint32(do)))
	mM = *(*int32)(unsafe.Add(a, uint32(do)+4))
	hy = hx << 1
	if uint32(eR) < uint32(hy) {
		goto cb
	}
	eS = eR
cc:
	Fn259(m, bG+eR, hx, mM, eS, 8, 72)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if mN != 1 {
		goto cd
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Fn257(m, mO, mP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hu = u + 32
	hv = ht
	goto ao
ce:
	Fn398(m, c+88)
	a = m.M
	W = B
	ab = de
	X = ao
	goto b
bo:
	mu = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(mu)
	hc = *(*int32)(unsafe.Add(a, uint32(aS)))
	mv = *(*int32)(unsafe.Add(a, uint32(c)+292))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+296))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+300))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(cx) <= uint32(mw-dl) {
		goto cf
	}
	dm = c + 12
	mx = m.G0
	bF = mx - 16
	m.G0 = bF
	eJ = cx + dl
	if uint32(cx) <= uint32(eJ) {
		goto cg
	}
	he = 0
	Fn257(m, he, he)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+74)))
	if mh != 0 {
		goto ch
	}
	mi = *(*int32)(unsafe.Add(a, uint32(u)+56))
	Fn576(m, c+432, A, mi, b2)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if mj == 0 {
		dk = aS
		goto p
	}
	jG = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = jJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = jJ
	pO = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = pO
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = jI
	pP = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = pP
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = jH
	pQ = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = pQ
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = jG
	pR = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = pR
	mk = *(*int32)(unsafe.Add(a, uint32(c)+464))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = mk
	goto C
bm:
	lJ = *(*int32)(unsafe.Add(a, uint32(u)+68))
	lK = *(*int32)(unsafe.Add(a, uint32(u)+60))
	lL = *(*int32)(unsafe.Add(a, uint32(u)+64))
	Fn1963(m, c+360, lJ+8, lK, lL, l3)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(c)+360))
	switch lM + 1 {
	case 0:
		goto ci
	case 1:
		goto cj
	default:
	case 3:
		goto ck
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pN
	goto C
ck:
	Fn1259(m, c+360)
	a = m.M
	W = B
	ab = aS
	X = ao
	goto b
cj:
	l5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(l5)
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+368))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+372))
	gY = dh * 72
	eB = dg + gY
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = eB
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = dg
	if dh == 0 {
		eE = dg
		eF = dh
		goto N
	}
	J = dg
	gZ = dh
	g0 = gY
cl:
	g1 = *(*int32)(unsafe.Add(a, uint32(J+56)))
	if g1 == -2 {
		goto cm
	}
	pt = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = px
	py = *(*int64)(unsafe.Add(a, uint32(J)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(J)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(J+60)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = pA
	l7 = *(*int32)(unsafe.Add(a, uint32(J+68)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l7
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cw != l8 {
		goto ar
	}
	di = c + 12
	l9 = m.G0
	bC = l9 - 16
	m.G0 = bC
	eC = 4
	g2 = *(*int32)(unsafe.Add(a, uint32(di)))
	ma = *(*int32)(unsafe.Add(a, uint32(di)+4))
	g3 = g2 << 1
	if uint32(eC) < uint32(g3) {
		goto cn
	}
	eD = eC
co:
	Fn259(m, bC+eC, g2, ma, eD, 8, 72)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if mb != 1 {
		goto cp
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	md = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Fn257(m, mc, md)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if dc == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dc
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+74)))
	if lN != 0 {
		goto cr
	}
	lO = *(*int32)(unsafe.Add(a, uint32(u)+56))
	Fn576(m, c+432, A, lO, dc)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if lP == 0 {
		W = B
		ab = aS
		X = ao
		goto b
	}
	jC = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = jF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = jF
	pp = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = pp
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = jE
	pq = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = pq
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = jD
	pr = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = pr
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = jC
	ps = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ps
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+464))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lQ
	goto C
cr:
	de = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if de == -1 {
		goto ce
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if ey != de {
		goto as
	}
	df = c + 348
	lU = m.G0
	bB = lU - 16
	m.G0 = bB
	ez = 4
	gV = *(*int32)(unsafe.Add(a, uint32(df)))
	lV = *(*int32)(unsafe.Add(a, uint32(df)+4))
	gW = gV << 1
	if uint32(ez) < uint32(gW) {
		goto cs
	}
	eA = ez
ct:
	gX = 4
	Fn3040(m, bB+ez, gV, lV, eA, gX, gX)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if lW != 1 {
		goto cu
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	Fn257(m, lX, lY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	lR = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(lR)
	if base.B2i32(uint32(fR) < uint32(cg))&fT == 0 {
		ht = aS
		goto aq
	}
	gT = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if uint32(gT) < 2 {
		goto cv
	}
	lS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gU = lT
	dd = lS
cw:
	if dd == 0 {
		ht = dd
		goto aq
	}
	hu = gU
	hv = dd
	goto ao
cv:
	gU = u + 4
	dd = gT
	goto cw
as:
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l4+ey<<2))) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = ey + 1
	W = B
	ab = de
	X = ao
	goto b
cs:
	eA = gW
	goto ct
cu:
	lZ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(df))) = eA
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = lZ
	m.G0 = bB + 16
	goto as
N:
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = eE
	Fn1885(m, c+288)
	a = m.M
	W = B
	ab = eF
	X = eB
	goto b
cm:
	eE = J + 72
	eF = gZ
	goto N
cx:
	eE = eB
	eF = cw
	goto N
ar:
	g4 = 72
	mf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = mf + cw*g4
	pB = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(Z))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(Z)+32)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(Z)+40)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(Z)+48)) = pH
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = g1
	pI = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(Z)+60)) = pI
	mg = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = mg
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cw + 1
	g5 = g0 + -72
	if g5 != 0 {
		J = J + g4
		gZ = cw
		g0 = g5
		goto cl
	}
	goto cx
cn:
	eD = g3
	goto co
cp:
	me = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(di))) = eD
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = me
	m.G0 = bC + 16
	goto ar
p:
	W = B + 1
	ab = dk
	X = ao
	goto b
ch:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if bD == -1 {
		goto cy
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if eG != bD {
		goto at
	}
	dj = c + 348
	ml = m.G0
	bE = ml - 16
	m.G0 = bE
	eH = 4
	g6 = *(*int32)(unsafe.Add(a, uint32(dj)))
	mm = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	g7 = g6 << 1
	if uint32(eH) < uint32(g7) {
		goto cz
	}
	eI = eH
cA:
	g8 = 4
	Fn3040(m, bE+eH, g6, mm, eI, g8, g8)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if mn != 1 {
		goto cB
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Fn257(m, mo, mp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[3])))
	if 0 < mt {
		goto cC
	}
	Fn224(m, b2)
	a = m.M
	W = B + 1
	ab = bD
	X = ao
	goto b
at:
	mr = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(mr+eG<<2))) = b2
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = eG + g9
	W = B + g9
	ab = bD
	X = ao
	goto b
cz:
	eI = g7
	goto cA
cB:
	mq = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(dj))) = eI
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = mq
	m.G0 = bE + 16
	goto at
cC:
	ha = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ha {
		dk = bD
		goto p
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hb
	if hb != 0 {
		dk = bD
		goto p
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	dk = bD
	goto p
au:
	if mv == 0 {
		goto cD
	}
	m.Env.Free(m, hd)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hs
	W = B
	ab = hr
	X = hc
	goto b
av:
	hi = 72
	eO = hh + eN*hi
	eP = hd
	hj = eN
	hk = cx * hi
cE:
	hl = c + 432
	dn = 72
	base.MemoryCopy(m, hl, eP, dn)
	hm = c + 360
	hn = 1
	mG = *(*int32)(unsafe.Add(a, uint32(u)+60))
	mH = *(*int32)(unsafe.Add(a, uint32(u)+64))
	Fn1961(m, hm, hc, hl, fT&hn, mG, mH)
	a = m.M
	base.MemoryCopy(m, eO, hm, dn)
	ho = hj + hn
	hp = eP + dn
	hq = hk + -72
	if hq != 0 {
		eO = eO + dn
		eP = hp
		hj = ho
		hk = hq
		goto cE
	}
	hr = hp
	hs = ho
	goto au
cf:
	if cx == 0 {
		hr = aS
		hs = dl
		goto au
	}
	mF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hh = mF
	eN = dl
	goto av
cF:
	mD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hh = mD
	eN = mE
	goto av
cg:
	eK = 4
	hf = *(*int32)(unsafe.Add(a, uint32(dm)))
	my = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	hg = hf << 1
	if uint32(eJ) < uint32(hg) {
		goto cG
	}
	eL = eJ
cH:
	if uint32(eL) < uint32(eK) {
		goto cI
	}
	eM = eL
cJ:
	Fn259(m, bF+eK, hf, my, eM, 8, 72)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if mz != 1 {
		goto cK
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	Fn257(m, mA, mB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	eL = hg
	goto cH
cI:
	eM = eK
	goto cJ
cK:
	mC = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(dm))) = eM
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = mC
	m.G0 = bF + 16
	goto cF
ap:
	mR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = mR + eQ*72
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(aa))) = -1
	p2 = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(aa)+40)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(aa)+48)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(aa)+56)) = p8
	mS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = mS
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eQ + 1
	W = B
	ab = hv
	X = ao
	goto b
cb:
	eS = hy
	goto cc
cd:
	mQ = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(do))) = eS
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = mQ
	m.G0 = bG + 16
	goto ap
an:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	b3 = ap
	goto i
b9:
	if 1073741823 < dq {
		b3 = ap
		goto i
	}
	hD = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hD
	if hD != 0 {
		b3 = ap
		goto i
	}
	goto an
a9:
	hE = kj
	goto ba
q:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	iH = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < iH {
		goto aw
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = iI
	if iI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
aw:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if iJ == 0 {
		O = x
		P = b
		Q = D
		R = C
		S = ac
		T = ad
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fs == 0 {
		O = x
		P = b
		Q = D
		R = C
		S = ac
		T = ad
		goto a
	}
	iK = fs << 3
	if iK+fs == -17 {
		O = x
		P = b
		Q = D
		R = C
		S = ac
		T = ad
		goto a
	}
	m.Env.Free(m, iJ-iK+-8)
	a = m.M
	O = x
	P = b
	Q = D
	R = C
	S = ac
	T = ad
	goto a
cL:
	iG = m.G1
	n1 = m.G0
	aW = n1 - 32
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = iG + 50068
	n2 = 1
	*(*uint16)(unsafe.Add(a, uint32(aW)+28)) = uint16(n2)
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = iG + 495428
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = aW + 12
	Fn2771(m, aW+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eW
	mX = m.Env.PyDict_Next(m, hJ, b+140, b+360, b+432)
	a = m.M
	if mX == eW {
		goto cM
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mY + -1
	eX = *(*int32)(unsafe.Add(a, uint32(b)+360))
	hM = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < hM {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = hM + 1
cN:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	hN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hN {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hN + 1
cO:
	Fn2519(m, b+432, eX)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+440))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if dr == -1 {
		goto cP
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qa
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = mZ
	eY = *(*int32)(unsafe.Add(a, uint32(b)+448))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+444))
	hO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hO {
		b7 = eZ
		b8 = t
		b9 = b5
		ca = eY
		cb = dr
		goto j
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hP
	if hP == 0 {
		e2 = eZ
		e3 = b4
		e4 = t
		e5 = b5
		e6 = eY
		e7 = dr
		goto O
	}
	b7 = eZ
	b8 = t
	b9 = b5
	ca = eY
	cb = dr
j:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = m1
	qd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = qe
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	goto q
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
	if b5 != 1 {
		goto cR
	}
	z = m.Env.Malloc(m, int32(72))
	a = m.M
	if z == 0 {
		goto cS
	}
	hW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hW {
		e8 = hK
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hW + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(z)+68))
	e8 = m2
cT:
	cB = m.G1
	qf = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(ae))) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(ae)+32)) = qj
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	hX = -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hX
	qk = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = qp
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(e9)
	hY = z + 72
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = z
	qq = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qw
	hZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hZ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hZ + 1
cU:
	Fn2520(m, b+360, 1, t)
	a = m.M
	dt = m.Env.Malloc(m, int32(48))
	a = m.M
	if dt == 0 {
		goto cV
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(dt))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = qF
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 3
	Fn979(m, bH)
	a = m.M
	cC = m.G1
	qG = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(bH)+32)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(bH)+24)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(bH)+16)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(bH))) = qK
	base.MemoryCopy(m, b+360, b+432, int32(72))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fa == m3 {
		goto cW
	}
cX:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iA = 72
	base.MemoryCopy(m, nY+fa*iA, b+360, iA)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hY
	Fn1885(m, b+272)
	a = m.M
	cc = e8
cY:
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if aq != 0 {
		goto cZ
	}
	if 1073741823 < dF {
		cd = cc
		goto k
	}
	iB = dF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	if iB != 0 {
		cd = cc
		goto k
	}
c0:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	cd = cc
k:
	dG = *(*int32)(unsafe.Add(a, uint32(t)))
	if b5 != 0 {
		goto c1
	}
	if 1073741823 < dG {
		goto r
	}
	iD = dG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iD
	if iD == 0 {
		goto ax
	}
r:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n0 = *(*int32)(unsafe.Add(a, uint32(iF)+8))
	if nZ == n0 {
		hJ = iF
		hK = cd
		goto bc
	}
	goto cL
O:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	b7 = e2
	b8 = e4
	b9 = e5
	ca = e6
	cb = e7
	goto j
c2:
	hV = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hV
	if hV != 0 {
		b7 = cA
		b8 = y
		b9 = aq
		ca = cz
		cb = b6
		goto j
	}
	e2 = cA
	e3 = t
	e4 = y
	e5 = aq
	e6 = cz
	e7 = b6
	goto O
cM:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	hR = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < hR {
		goto ay
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = hS
	if hS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
ay:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hT == 0 {
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if e1 == 0 {
		goto g
	}
	hU = e1 << 3
	if hU+e1 == -17 {
		goto g
	}
	m.Env.Free(m, hT-hU+-8)
	a = m.M
	goto g
cP:
	Fn1873(m, b+432, b4)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+440))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+436))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if b6 == -1 {
		goto cQ
	}
	qb = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qc
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = m0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+448))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+444))
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if b5 != 0 {
		goto c3
	}
	if 1073741823 < ds {
		goto az
	}
	hQ = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hQ
	if hQ == 0 {
		e2 = cA
		e3 = t
		e4 = y
		e5 = aq
		e6 = cz
		e7 = b6
		goto O
	}
	b7 = cA
	b8 = y
	b9 = aq
	ca = cz
	cb = b6
	goto j
az:
	b7 = cA
	b8 = y
	b9 = aq
	ca = cz
	cb = b6
	goto j
c3:
	if ds <= 1073741823 {
		goto c2
	}
	goto az
c:
	iy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iy {
		goto aA
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iz
	if iz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	if aV != 0 {
		cc = ar
		goto cY
	}
	cd = ar
	goto k
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ix
	Fn1885(m, b+288)
	a = m.M
	aV = bI
	ar = iw
	goto c
c4:
	iw = fg
	ix = K + 72
	goto aB
cV:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	dE = b + 12
	nS = m.G0
	bN = nS - 16
	m.G0 = bN
	fp = 4
	iu = *(*int32)(unsafe.Add(a, uint32(dE)))
	nT = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	iv = iu << 1
	if uint32(fp) < uint32(iv) {
		goto c7
	}
	fq = fp
c8:
	Fn259(m, bN+fp, iu, nT, fq, 8, 72)
	a = m.M
	nU = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if nU != 1 {
		goto c9
	}
	nV = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Fn257(m, nV, nW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	h0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = h0 + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = -4294967297
	Fn1263(m, b+432, t)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+440))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+436))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if h1 != -1 {
		goto db
	}
	bI = 1
	m4 = Fn1966(m, b+24, fb, aU)
	a = m.M
	if m4 != 0 {
		aV = bI
		ar = aU
		goto c
	}
	switch hE & 255 {
	default:
	case 1:
		goto dc
	case 2:
		aV = bI
		ar = aU
		goto c
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if nd != 0 {
		goto dd
	}
	ne = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	if ia != 0 {
		fe = ia
		goto de
	}
	nf = Fn267(m)
	a = m.M
	fe = nf
de:
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(fe)))
	ib = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[2])))
	if ib != 0 {
		bK = ib
		goto df
	}
	nj = Fn268(m)
	a = m.M
	bK = nj
df:
	ic = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nh)+12))
	nl = m.T0[nk].(func(*base.Module, int32) int32)(m, ni)
	a = m.M
	jK = *(*int64)(unsafe.Add(a, uint32(ic)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jK
	qY = *(*int64)(unsafe.Add(a, uint32(ic)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qY
	cI = *(*int64)(unsafe.Add(a, uint32(bK+8)))
	cJ = cI ^ base.I64_extend_i32_u(nl)
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	aD = -6364136223846793006
	ba = (cJ<<(uint(k)%64) | cJ&l<<(uint(n)%64) | (cJ&o<<(uint(p)%64) | cJ&q<<(uint(r)%64)) | (int64(uint64(cI)>>(uint(r)%64))&q | int64(uint64(cI)>>(uint(p)%64))&o | (int64(uint64(cI)>>(uint(n)%64))&l | int64(uint64(cI)>>(uint(k)%64))))) * aD
	aE = 3278503208170049880
	dQ = ba<<(uint(k)%64) | ba&l<<(uint(n)%64) | (ba&o<<(uint(p)%64) | ba&q<<(uint(r)%64)) | (int64(uint64(ba)>>(uint(r)%64))&q | int64(uint64(ba)>>(uint(p)%64))&o | (int64(uint64(ba)>>(uint(n)%64))&l | int64(uint64(ba)>>(uint(k)%64)))) ^ cJ*aE
	jL = *(*int64)(unsafe.Add(a, uint32(bK)+56))
	aF = dQ ^ jL
	bb = (aF<<(uint(k)%64) | aF&l<<(uint(n)%64) | (aF&o<<(uint(p)%64) | aF&q<<(uint(r)%64)) | (int64(uint64(aF)>>(uint(r)%64))&q | int64(uint64(aF)>>(uint(p)%64))&o | (int64(uint64(aF)>>(uint(n)%64))&l | int64(uint64(aF)>>(uint(k)%64))))) * aD
	jM = *(*int64)(unsafe.Add(a, uint32(bK)+32))
	aG = aF*aE ^ (bb<<(uint(k)%64) | bb&l<<(uint(n)%64) | (bb&o<<(uint(p)%64) | bb&q<<(uint(r)%64)) | (int64(uint64(bb)>>(uint(r)%64))&q | int64(uint64(bb)>>(uint(p)%64))&o | (int64(uint64(bb)>>(uint(n)%64))&l | int64(uint64(bb)>>(uint(k)%64))))) ^ jM
	bc = (aG<<(uint(k)%64) | aG&l<<(uint(n)%64) | (aG&o<<(uint(p)%64) | aG&q<<(uint(r)%64)) | (int64(uint64(aG)>>(uint(r)%64))&q | int64(uint64(aG)>>(uint(p)%64))&o | (int64(uint64(aG)>>(uint(n)%64))&l | int64(uint64(aG)>>(uint(k)%64))))) * aD
	aj = bc<<(uint(k)%64) | bc&l<<(uint(n)%64) | (bc&o<<(uint(p)%64) | bc&q<<(uint(r)%64)) | (int64(uint64(bc)>>(uint(r)%64))&q | int64(uint64(bc)>>(uint(p)%64))&o | (int64(uint64(bc)>>(uint(n)%64))&l | int64(uint64(bc)>>(uint(k)%64)))) ^ aG*aE
	aH = *(*int64)(unsafe.Add(a, uint32(bK)))
	dR = aH ^ -1
	bd = (aj<<(uint(k)%64) | aj&l<<(uint(n)%64) | (aj&o<<(uint(p)%64) | aj&q<<(uint(r)%64)) | (int64(uint64(aj)>>(uint(r)%64))&q | int64(uint64(aj)>>(uint(p)%64))&o | (int64(uint64(aj)>>(uint(n)%64))&l | int64(uint64(aj)>>(uint(k)%64))))) * dR
	dS = aH<<(uint(k)%64) | aH&l<<(uint(n)%64) | (aH&o<<(uint(p)%64) | aH&q<<(uint(r)%64)) | (int64(uint64(aH)>>(uint(r)%64))&q | int64(uint64(aH)>>(uint(p)%64))&o | (int64(uint64(aH)>>(uint(n)%64))&l | int64(uint64(aH)>>(uint(k)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_rotl(bd<<(uint(k)%64)|bd&l<<(uint(n)%64)|(bd&o<<(uint(p)%64)|bd&q<<(uint(r)%64))|(int64(uint64(bd)>>(uint(r)%64))&q|int64(uint64(bd)>>(uint(p)%64))&o|(int64(uint64(bd)>>(uint(n)%64))&l|int64(uint64(bd)>>(uint(k)%64))))^aj*dS, aj)
	jN = *(*int64)(unsafe.Add(a, uint32(bK)+48))
	aI = dQ ^ jN
	be = (aI<<(uint(k)%64) | aI&l<<(uint(n)%64) | (aI&o<<(uint(p)%64) | aI&q<<(uint(r)%64)) | (int64(uint64(aI)>>(uint(r)%64))&q | int64(uint64(aI)>>(uint(p)%64))&o | (int64(uint64(aI)>>(uint(n)%64))&l | int64(uint64(aI)>>(uint(k)%64))))) * aD
	jO = *(*int64)(unsafe.Add(a, uint32(bK)+40))
	aJ = aI*aE ^ (be<<(uint(k)%64) | be&l<<(uint(n)%64) | (be&o<<(uint(p)%64) | be&q<<(uint(r)%64)) | (int64(uint64(be)>>(uint(r)%64))&q | int64(uint64(be)>>(uint(p)%64))&o | (int64(uint64(be)>>(uint(n)%64))&l | int64(uint64(be)>>(uint(k)%64))))) ^ jO
	bf = (aJ<<(uint(k)%64) | aJ&l<<(uint(n)%64) | (aJ&o<<(uint(p)%64) | aJ&q<<(uint(r)%64)) | (int64(uint64(aJ)>>(uint(r)%64))&q | int64(uint64(aJ)>>(uint(p)%64))&o | (int64(uint64(aJ)>>(uint(n)%64))&l | int64(uint64(aJ)>>(uint(k)%64))))) * aD
	ak = bf<<(uint(k)%64) | bf&l<<(uint(n)%64) | (bf&o<<(uint(p)%64) | bf&q<<(uint(r)%64)) | (int64(uint64(bf)>>(uint(r)%64))&q | int64(uint64(bf)>>(uint(p)%64))&o | (int64(uint64(bf)>>(uint(n)%64))&l | int64(uint64(bf)>>(uint(k)%64)))) ^ aJ*aE
	bg = (ak<<(uint(k)%64) | ak&l<<(uint(n)%64) | (ak&o<<(uint(p)%64) | ak&q<<(uint(r)%64)) | (int64(uint64(ak)>>(uint(r)%64))&q | int64(uint64(ak)>>(uint(p)%64))&o | (int64(uint64(ak)>>(uint(n)%64))&l | int64(uint64(ak)>>(uint(k)%64))))) * dR
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = base.I64_rotl(bg<<(uint(k)%64)|bg&l<<(uint(n)%64)|(bg&o<<(uint(p)%64)|bg&q<<(uint(r)%64))|(int64(uint64(bg)>>(uint(r)%64))&q|int64(uint64(bg)>>(uint(p)%64))&o|(int64(uint64(bg)>>(uint(n)%64))&l|int64(uint64(bg)>>(uint(k)%64))))^ak*dS, ak)
	aK = dQ ^ jO
	bh = (aK<<(uint(k)%64) | aK&l<<(uint(n)%64) | (aK&o<<(uint(p)%64) | aK&q<<(uint(r)%64)) | (int64(uint64(aK)>>(uint(r)%64))&q | int64(uint64(aK)>>(uint(p)%64))&o | (int64(uint64(aK)>>(uint(n)%64))&l | int64(uint64(aK)>>(uint(k)%64))))) * aD
	aL = jL ^ (aK*aE ^ (bh<<(uint(k)%64) | bh&l<<(uint(n)%64) | (bh&o<<(uint(p)%64) | bh&q<<(uint(r)%64)) | (int64(uint64(bh)>>(uint(r)%64))&q | int64(uint64(bh)>>(uint(p)%64))&o | (int64(uint64(bh)>>(uint(n)%64))&l | int64(uint64(bh)>>(uint(k)%64))))))
	bi = (aL<<(uint(k)%64) | aL&l<<(uint(n)%64) | (aL&o<<(uint(p)%64) | aL&q<<(uint(r)%64)) | (int64(uint64(aL)>>(uint(r)%64))&q | int64(uint64(aL)>>(uint(p)%64))&o | (int64(uint64(aL)>>(uint(n)%64))&l | int64(uint64(aL)>>(uint(k)%64))))) * aD
	al = bi<<(uint(k)%64) | bi&l<<(uint(n)%64) | (bi&o<<(uint(p)%64) | bi&q<<(uint(r)%64)) | (int64(uint64(bi)>>(uint(r)%64))&q | int64(uint64(bi)>>(uint(p)%64))&o | (int64(uint64(bi)>>(uint(n)%64))&l | int64(uint64(bi)>>(uint(k)%64)))) ^ aL*aE
	bj = (al<<(uint(k)%64) | al&l<<(uint(n)%64) | (al&o<<(uint(p)%64) | al&q<<(uint(r)%64)) | (int64(uint64(al)>>(uint(r)%64))&q | int64(uint64(al)>>(uint(p)%64))&o | (int64(uint64(al)>>(uint(n)%64))&l | int64(uint64(al)>>(uint(k)%64))))) * dR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_rotl(bj<<(uint(k)%64)|bj&l<<(uint(n)%64)|(bj&o<<(uint(p)%64)|bj&q<<(uint(r)%64))|(int64(uint64(bj)>>(uint(r)%64))&q|int64(uint64(bj)>>(uint(p)%64))&o|(int64(uint64(bj)>>(uint(n)%64))&l|int64(uint64(bj)>>(uint(k)%64))))^al*dS, al)
	aM = dQ ^ jM
	bk = (aM<<(uint(k)%64) | aM&l<<(uint(n)%64) | (aM&o<<(uint(p)%64) | aM&q<<(uint(r)%64)) | (int64(uint64(aM)>>(uint(r)%64))&q | int64(uint64(aM)>>(uint(p)%64))&o | (int64(uint64(aM)>>(uint(n)%64))&l | int64(uint64(aM)>>(uint(k)%64))))) * aD
	aN = jN ^ (aM*aE ^ (bk<<(uint(k)%64) | bk&l<<(uint(n)%64) | (bk&o<<(uint(p)%64) | bk&q<<(uint(r)%64)) | (int64(uint64(bk)>>(uint(r)%64))&q | int64(uint64(bk)>>(uint(p)%64))&o | (int64(uint64(bk)>>(uint(n)%64))&l | int64(uint64(bk)>>(uint(k)%64))))))
	bl = (aN<<(uint(k)%64) | aN&l<<(uint(n)%64) | (aN&o<<(uint(p)%64) | aN&q<<(uint(r)%64)) | (int64(uint64(aN)>>(uint(r)%64))&q | int64(uint64(aN)>>(uint(p)%64))&o | (int64(uint64(aN)>>(uint(n)%64))&l | int64(uint64(aN)>>(uint(k)%64))))) * aD
	am = bl<<(uint(k)%64) | bl&l<<(uint(n)%64) | (bl&o<<(uint(p)%64) | bl&q<<(uint(r)%64)) | (int64(uint64(bl)>>(uint(r)%64))&q | int64(uint64(bl)>>(uint(p)%64))&o | (int64(uint64(bl)>>(uint(n)%64))&l | int64(uint64(bl)>>(uint(k)%64)))) ^ aN*aE
	bm = (am<<(uint(k)%64) | am&l<<(uint(n)%64) | (am&o<<(uint(p)%64) | am&q<<(uint(r)%64)) | (int64(uint64(am)>>(uint(r)%64))&q | int64(uint64(am)>>(uint(p)%64))&o | (int64(uint64(am)>>(uint(n)%64))&l | int64(uint64(am)>>(uint(k)%64))))) * dR
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = base.I64_rotl(bm<<(uint(k)%64)|bm&l<<(uint(n)%64)|(bm&o<<(uint(p)%64)|bm&q<<(uint(r)%64))|(int64(uint64(bm)>>(uint(r)%64))&q|int64(uint64(bm)>>(uint(p)%64))&o|(int64(uint64(bm)>>(uint(n)%64))&l|int64(uint64(bm)>>(uint(k)%64))))^am*dS, am)
	nm = *(*int32)(unsafe.Add(a, uint32(b)+444))
	if nm != 0 {
		goto dg
	}
	id = 0
dh:
	ie = bo - id
	if uint32(ie) <= uint32(base.I32_wrap_i64(jK)) {
		goto di
	}
	nn = Fn1967(m, b+432, ie, bH)
	a = m.M
di:
	if bo == 0 {
		goto dj
	}
	dy = dY + 64
	ig = bo
dk:
	no = *(*int32)(unsafe.Add(a, uint32(dy+-4)))
	np = *(*int32)(unsafe.Add(a, uint32(dy)))
	Fn1958(m, b+432, no, np)
	a = m.M
	ih = ig + -1
	if ih != 0 {
		dy = dy + 76
		ig = ih
		goto dk
	}
dj:
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q4
dd:
	nq = Fn1966(m, b+88, fb, aU)
	a = m.M
	if nq != 0 {
		aV = bI
		ar = aU
		goto c
	}
	if hG == 0 {
		goto dl
	}
	Fn1874(m, b+360, hG+8, b+152, x)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+360))
	switch nr + 1 {
	case 0:
		goto dm
	case 1:
		goto dn
	default:
	}
	re = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(s))) = ri
P:
	Fn1990(m, -2, t)
	a = m.M
	Fn2521(m, aq, y)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < is {
		goto q
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = it
	if it != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto q
db:
	rv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = rx
	nR = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = nR
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = fb
	*(*int32)(unsafe.Add(a, uint32(s))) = h1
	goto P
dc:
	h2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h2 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = h2 + 1
do:
	h3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h3 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h3 + 1
dp:
	h4 = 0
	Fn2520(m, b+360, h4, t)
	a = m.M
	du = m.Env.Malloc(m, int32(48))
	a = m.M
	if du == h4 {
		goto c6
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(du))) = qM
	cD = m.G1
	qN = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(ae)+32)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(ae))) = qR
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if aq != 0 {
		goto dq
	}
	if 1073741823 < dv {
		goto s
	}
	h5 = dv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h5
	if h5 == 0 {
		goto aC
	}
s:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dw != m5 {
		goto aD
	}
	dx = b + 12
	m6 = m.G0
	bJ = m6 - 16
	m.G0 = bJ
	fc = 4
	h7 = *(*int32)(unsafe.Add(a, uint32(dx)))
	m7 = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	h8 = h7 << 1
	if uint32(fc) < uint32(h8) {
		goto dr
	}
	fd = fc
ds:
	Fn259(m, bJ+fc, h7, m7, fd, 8, 72)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if m8 != 1 {
		goto dt
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	na = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	Fn257(m, m9, na)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto s
dq:
	if 1073741823 < dv {
		goto s
	}
	h6 = dv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h6
	if h6 != 0 {
		goto s
	}
	goto aC
aD:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = nc + dw*72
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Y))) = -1
	qS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(Y)+40)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(Y)+48)) = qX
	h9 = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = h9
	*(*int32)(unsafe.Add(a, uint32(Y)+60)) = du
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dw + h9
	aV = 0
	ar = dw
	goto c
dr:
	fd = h8
	goto ds
dt:
	nb = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(dx))) = fd
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = nb
	m.G0 = bJ + 16
	goto aD
dg:
	id = int32(uint32(bo) >> 1)
	goto dh
du:
	K = dz
	fg = ff
dv:
	dA = *(*int32)(unsafe.Add(a, uint32(K+56)))
	if dA == -2 {
		goto c4
	}
	rj = *(*int64)(unsafe.Add(a, uint32(K+60)))
	*(*int64)(unsafe.Add(a, uint32(hH))) = rj
	nB = *(*int32)(unsafe.Add(a, uint32(K+68)))
	*(*int32)(unsafe.Add(a, uint32(hH)+8)) = nB
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dA
	rk = *(*int64)(unsafe.Add(a, uint32(K)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = rq
	il = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < il {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = il + 1
dw:
	Fn2520(m, b+432, 0, t)
	a = m.M
	if dA == -1 {
		goto dx
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if fh != dA {
		goto aE
	}
	dB = b + 256
	nC = m.G0
	bL = nC - 16
	m.G0 = bL
	fi = 4
	im = *(*int32)(unsafe.Add(a, uint32(dB)))
	nD = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	in = im << 1
	if uint32(fi) < uint32(in) {
		goto dy
	}
	fj = fi
dz:
	Fn259(m, bL+fi, im, nD, fj, 8, 16)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if nE != 1 {
		goto dA
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	Fn257(m, nF, nG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+372))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+368))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dz
	ff = ij * 72
	ik = dz + ff
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ik
	if ij != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dz
	Fn1885(m, b+288)
	a = m.M
	aV = bI
	ar = ff
	goto c
dm:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+364))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	ny = Fn1988(m, hI, nx)
	a = m.M
	Fn544(m, b+432, C, ny, nw)
	a = m.M
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	if q9 != 1 {
		aV = bI
		ar = aU
		goto c
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jW
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = jW
	ra = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = jV
	rb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = jU
	rc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = jT
	rd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = rd
	nz = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = nz
	goto P
dl:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	nt = Fn1988(m, hI, ns)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ii {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ii + 1
dB:
	Fn544(m, b+432, C, nt, y)
	a = m.M
	nu = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if nu == 0 {
		aV = bI
		ar = aU
		goto c
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jS
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = jS
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = jR
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = jQ
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = jP
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = q8
	nv = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = nv
	goto P
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ip
	fk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fk != nJ {
		goto aG
	}
	dD = b + 12
	nK = m.G0
	bM = nK - 16
	m.G0 = bM
	fl = 4
	iq = *(*int32)(unsafe.Add(a, uint32(dD)))
	nL = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	ir = iq << 1
	if uint32(fl) < uint32(ir) {
		goto dC
	}
	fm = fl
dD:
	Fn259(m, bM+fl, iq, nL, fm, 8, 72)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if nM != 1 {
		goto dE
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	nO = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	Fn257(m, nN, nO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	dC = m.Env.Malloc(m, int32(48))
	a = m.M
	if dC == 0 {
		goto c5
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(dC))) = ru
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 3
	ip = 1
	goto aF
aE:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	io = nI + fh<<4
	rr = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(io))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(io)+8)) = rs
	ip = fh + 1
	goto aF
dy:
	fj = in
	goto dz
dA:
	nH = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(dB))) = fj
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = nH
	m.G0 = bL + 16
	goto aE
aG:
	fn = 72
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, nQ+fk*fn, b+200, fn)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk + 1
	fo = fg + -72
	if fo == 0 {
		iw = fo
		ix = ik
		goto aB
	}
	K = K + fn
	fg = fo
	goto dv
dC:
	fm = ir
	goto dD
dE:
	nP = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(dD))) = fm
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = nP
	m.G0 = bM + 16
	goto aG
c7:
	fq = iv
	goto c8
c9:
	nX = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(dE))) = fq
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = nX
	m.G0 = bN + 16
	goto cX
cZ:
	if 1073741823 < dF {
		cd = cc
		goto k
	}
	iC = dF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iC
	if iC != 0 {
		cd = cc
		goto k
	}
	goto c0
ax:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto r
c1:
	if 1073741823 < dG {
		goto r
	}
	iE = dG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iE
	if iE != 0 {
		goto r
	}
	goto ax
a6:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	iL = 0
	goto a7
a8:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+348))
	n7 = base.B2i32(iR == -1)
	if iR == -1 {
		goto dF
	}
	n8 = m.G1
	Fn412(m, b+432, b+348, n8+494272)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if n9 == 0 {
		goto dG
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j0
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = j0
	rz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = jZ
	rA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = jY
	rB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = jX
	rC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = rC
	oa = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = oa
	iS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iS {
		goto aH
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iT
	if iT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	bO = x
	L = b
	bP = D
	bQ = C
	ce = 0
	cE = ac
	cF = ad
	goto l
dF:
	of = m.G15
	iU = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741824 <= iU {
		goto dH
	}
	og = m.G15
	*(*int32)(unsafe.Add(a, uint32(og))) = iU + 1
dH:
	dI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dI == 0 {
		goto a5
	}
	oh = m.G15
	*(*int32)(unsafe.Add(a, uint32(dI)+20)) = oh
	*(*int32)(unsafe.Add(a, uint32(dI)+16)) = C
	i9 = dI
	goto W
dG:
	ob = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Fn1989(m, b+360, C, ob)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if oc == 1 {
		j1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = j1
		j2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = j2
		j3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = j3
		j4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = j4
		*(*int32)(unsafe.Add(a, uint32(s))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+436)) = j4
		rD = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(s)+4)) = rD
		*(*int64)(unsafe.Add(a, uint32(b)+444)) = j3
		rE = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(s)+12)) = rE
		*(*int64)(unsafe.Add(a, uint32(b)+452)) = j2
		rF = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(s)+20)) = rF
		*(*int64)(unsafe.Add(a, uint32(b)+460)) = j1
		rG = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(s)+28)) = rG
		od = *(*int32)(unsafe.Add(a, uint32(b)+464))
		*(*int32)(unsafe.Add(a, uint32(s)+36)) = od
		bO = x
		L = b
		bP = D
		bQ = C
		ce = 0
		cE = ac
		cF = ad
		goto l
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+364))
	i9 = oe
	goto W
aZ:
	i2 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < i2 {
		goto u
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = i3
	if i3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	goto u
a4:
	ji = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ji {
		goto x
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jj
	if jj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	goto x
}
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dp, b, bC, dq, dr, N, B, bD, ds, bE, C, dt, O, du, t, aE int32
	var bF, dv, bG, aF, dw, dx, dy, dz, bH, P, dA, bI, dB, Q, aG, dC int32
	var aH, dD, dE, R, dF, dG, D, dH, S, dI, u, aI, bJ, dJ, bK, aJ int32
	var dK, dL, dM, dN, bL, aK, dO, bM, dP, aL, bN, dQ, aM, bO, dR, bP int32
	var E, dS, T, dT, v, aN, bQ, dU, bR, aO, dV, dW, dX, dY, bS, U int32
	var dZ, bT, d0, V, aP, d1, aQ, d2, d3, W, d4, d5, F, d6, X, d7 int32
	var w, aR, bU, d8, bV, aS, d9, ea, eb, ec, bW, aT, ed, bX, ee, aU int32
	var bY, ef, aV, bZ, eg, Y, G, b0, eh, b1, H, ei, Z, ej, x, aW int32
	var b2, ek, b3, aX, el, em, en, eo, b4, aa, ep, b5, eq, ab, aY, er int32
	var aZ, es, et, ac, eu, ev, I, ew, ad, ex, y, a0, b6, ey, b7, a1 int32
	var ez, eA, eB, eC, b8, a2, eD, b9, eE, a3, ca, eF, a4, cb, eG, ae int32
	var cc, cd, eH, af, J, ce, eI, cf, K, eJ, ag, eK, z, a5, cg, eL int32
	var ch, a6, eM, eN, eO, eP, ci, ah, eQ, cj, eR, ai, a7, eS, a8, eT int32
	var eU, aj, eV, eW, L, eX, ak, eY, A, a9, ck, eZ, cl, ba, e0, e1 int32
	var e2, e3, cm, bb, e4, cn, e5, bc, co, e6, bd, cp, e7, e8, e9, al int32
	var fa, fb, fc, fd, am, fe, ff, fg, fh, an, fi, fj, fk, fl, ao, fm int32
	var fn, s, fo, cq, c, be, fp, cr, fq, d, fr, fs, cs, bf, ft, fu int32
	var bg, fv, fw, ct, fx, cu, cv, fy, cw, fz, bh, fA, cx, fB, e, fC int32
	var fD, cy, bi, fE, fF, bj, fG, fH, cz, fI, cA, cB, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, ap, fR, fS, fT, fU, aq, fV, fW, q, fX, cC, f int32
	var bk, fY, cD, fZ, g, f0, f1, cE, bl, f2, f3, bm, f4, f5, cF, f6 int32
	var cG, cH, f7, cI, f8, bn, f9, cJ, ga, h, gb, gc, cK, bo, gd, ge int32
	var bp, gf, gg, cL, gh, cM, cN, gi, gj, gk, gl, ar, gm, gn, gp, gq int32
	var as, gr, gs, p, gt, at, au, cO, gu, gv, i, bq, gw, cP, gx, j int32
	var gy, gz, cQ, br, gA, gB, bs, gC, gD, cR, gE, cS, cT, gF, cU, gG int32
	var bt, gH, cV, gI, k, gJ, gK, cW, bu, gL, gM, bv, gN, gO, cX, gP int32
	var cY, cZ, gQ, gR, gS, gT, av, gU, gV, gW, gX, aw, gY, gZ, r, g0 int32
	var c0, l, bw, g1, c1, g2, n, g3, g4, c2, bx, g5, g6, by, g7, g8 int32
	var c3, g9, c4, c5, ha, c6, hb, bz, hc, c7, hd, o, he, hf, c8, bA int32
	var hg, hh, bB, hi, hj, c9, hk, da, db, hl, hm, hn, ax, ho, dc, dd int32
	var hp, de, hq, hr, df, hs, ht, hu, ay, hv, dg, dh, hw, di, hx, hy int32
	var dj, hz, hA, az, dk, hB, aA, hC, dl, dm, hD, hE, hF, dn, hG, hH int32
	var aB, do, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV int32
	var aC, hW, hX, hY, hZ, aD, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int64
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO int64
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int64
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ int64
	var jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6 int64
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int64
	_, _, _, _ = dC, d1, er, eS
	dp = m.G0
	b = dp - 80
	m.G0 = b
	switch l4 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	Fn3527(m, b, l1, b+64)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	if cd == -2 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eH
	ie = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ik
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd
a:
	m.G0 = b + 80
	return
K:
	hY = m.G1
	hZ = m.G0
	aD = hZ - 16
	m.G0 = aD
	h0 = m.G2
	*(*int64)(unsafe.Add(a, uint32(aD))) = base.I64_extend_i32_u(h0+68)<<32 | base.I64_extend_i32_u(aD+15)
	h1 = m.G1
	Fn217(m, h1+3861, aD, hY+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	hU = m.G1
	hV = m.G0
	aC = hV - 16
	m.G0 = aC
	hW = m.G2
	*(*int64)(unsafe.Add(a, uint32(aC))) = base.I64_extend_i32_u(hW+68)<<32 | base.I64_extend_i32_u(aC+15)
	hX = m.G1
	Fn217(m, hX+3861, aC, hU+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c0 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c0
	if c0 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	l = l1 + 36
	bw = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bw) <= uint32(N) {
		goto M
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l)+52))
	c1 = 4
	g2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	n = g2 + N<<(uint(c1)%32)
	g3 = *(*int32)(unsafe.Add(a, uint32(n)))
	switch g3 {
	default:
		c5 = c1
	case 2:
		goto N
	case 4, 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8, 9:
		goto f
	}
R:
	*(*int32)(unsafe.Add(a, uint32(n+c5))) = r
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
S:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c6 = ha + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c6
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	if hb == -2 {
		goto T
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jy
	goto a
c:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gt + 1
	Fn3526(m, b, l1, l2)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	if cO == -2 {
		goto U
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = gu
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ja
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = cO
	goto a
d:
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cC = fX + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cC
	if cC != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	f = l1 + 36
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(bk) <= uint32(Y) {
		goto W
	}
	fY = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cD = 4
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = fZ + Y<<(uint(cD)%32)
	f0 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch f0 {
	default:
		cH = cD
	case 2:
		goto X
	case 4, 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8, 9:
		goto g
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(g+cH))) = q
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
ac:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cI = f7 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cI
	f8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if f8 == -2 {
		goto ad
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iW
	goto a
e:
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cq = fo + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cq
	if cq != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	c = l1 + 36
	be = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(be) <= uint32(ae) {
		goto af
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cr = 4
	fq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = fq + ae<<(uint(cr)%32)
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	switch fr {
	default:
		cv = cr
	case 2:
		goto ag
	case 4, 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8, 9:
		goto h
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d+cv))) = J
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
al:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cw = fy + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cw
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	if fz == -2 {
		goto am
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iy
	goto a
an:
	fk = m.G1
	fl = m.G0
	ao = fl - 16
	m.G0 = ao
	fm = m.G2
	*(*int64)(unsafe.Add(a, uint32(ao))) = base.I64_extend_i32_u(fm+68)<<32 | base.I64_extend_i32_u(ao+15)
	fn = m.G1
	Fn217(m, fn+3861, ao, fk+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	fg = m.G1
	fh = m.G0
	an = fh - 16
	m.G0 = an
	fi = m.G2
	*(*int64)(unsafe.Add(a, uint32(an))) = base.I64_extend_i32_u(fi+68)<<32 | base.I64_extend_i32_u(an+15)
	fj = m.G1
	Fn217(m, fj+3861, an, fg+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	fc = m.G1
	fd = m.G0
	am = fd - 16
	m.G0 = am
	fe = m.G2
	*(*int64)(unsafe.Add(a, uint32(am))) = base.I64_extend_i32_u(fe+68)<<32 | base.I64_extend_i32_u(am+15)
	ff = m.G1
	Fn217(m, ff+3861, am, fc+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	e8 = m.G1
	e9 = m.G0
	al = e9 - 16
	m.G0 = al
	fa = m.G2
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(fa+68)<<32 | base.I64_extend_i32_u(al+15)
	fb = m.G1
	Fn217(m, fb+3861, al, e8+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn3526(m, b, l1, l2)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 == -2 {
		goto ar
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eh
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = id
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = b0
	goto a
H:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dq != 1 {
		goto as
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dr != 0 {
		goto at
	}
as:
	Fn3526(m, b, l1, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	if bD == -2 {
		goto au
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ds
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h7
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD
	goto a
at:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l3 != 0 {
		goto av
	}
	if bP != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if E != dS {
		goto n
	}
	T = l1 + 52
	dT = m.G0
	v = dT - 16
	m.G0 = v
	aN = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	dU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bR = bQ << 1
	if uint32(aN) < uint32(bR) {
		goto ax
	}
	aO = aN
ay:
	Fn3157(m, v+aN, bQ, dU, aO, 4, 16)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dV != 1 {
		goto az
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, dW, dX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l3 != 0 {
		goto aA
	}
	if bE != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if C != dt {
		goto o
	}
	O = l1 + 52
	du = m.G0
	t = du - 16
	m.G0 = t
	aE = 4
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	dv = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bG = bF << 1
	if uint32(aE) < uint32(bG) {
		goto aC
	}
	aF = aE
aD:
	Fn3157(m, t+aE, bF, dv, aF, 4, 16)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dw != 1 {
		goto aE
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, dx, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = dR + 1
	goto a
aA:
	if bE != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if D != dH {
		goto q
	}
	S = l1 + 52
	dI = m.G0
	u = dI - 16
	m.G0 = u
	aI = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bK = bJ << 1
	if uint32(aI) < uint32(bK) {
		goto aF
	}
	aJ = aI
aG:
	Fn3157(m, u+aI, bJ, dJ, aJ, 4, 16)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dK != 1 {
		goto aH
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, dL, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dD = m.G1
	dE = m.G0
	R = dE - 16
	m.G0 = R
	dF = m.G2
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(dF+68)<<32 | base.I64_extend_i32_u(R+15)
	dG = m.G1
	Fn217(m, dG+3861, R, dD+529656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = 1
	P = C + bH
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = P
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bI = dA + C<<4
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(bI))) = 7
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dB != bH {
		r = C
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dC = base.B2i32(uint32(Q) < uint32(aG+P<<4))
	if uint32(Q) < uint32(aG+P<<4) {
		goto aI
	}
	aH = C
aJ:
	if uint32(Q) < uint32(aG+P<<4) {
		bO = aH
		goto p
	}
	r = aH
	goto b
aC:
	aF = bG
	goto aD
aE:
	dz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = aF
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dz
	m.G0 = t + 16
	goto o
aI:
	aH = Q
	goto aJ
q:
	bL = 1
	aK = D + bL
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aK
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bM = dO + D<<4
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(bM))) = 6
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dP != bL {
		r = D
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dQ = base.B2i32(uint32(aL) < uint32(bN+aK<<4))
	if uint32(aL) < uint32(bN+aK<<4) {
		goto aK
	}
	aM = D
aL:
	if dQ == 0 {
		r = aM
		goto b
	}
	bO = aM
	goto p
aF:
	aJ = bK
	goto aG
aH:
	dN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dN
	m.G0 = u + 16
	goto q
aK:
	aM = aL
	goto aL
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = eg + 1
	goto a
av:
	if bP != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if F != d6 {
		goto s
	}
	X = l1 + 52
	d7 = m.G0
	w = d7 - 16
	m.G0 = w
	aR = 4
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bV = bU << 1
	if uint32(aR) < uint32(bV) {
		goto aM
	}
	aS = aR
aN:
	Fn3157(m, w+aR, bU, d8, aS, 4, 16)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if d9 != 1 {
		goto aO
	}
	ea = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, ea, eb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d2 = m.G1
	d3 = m.G0
	W = d3 - 16
	m.G0 = W
	d4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(d4+68)<<32 | base.I64_extend_i32_u(W+15)
	d5 = m.G1
	Fn217(m, d5+3861, W, d2+529656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bS = 1
	U = E + bS
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = U
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bT = dZ + E<<4
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(bT))) = 7
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d0 != bS {
		p = E
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	d1 = base.B2i32(uint32(V) < uint32(aP+U<<4))
	if uint32(V) < uint32(aP+U<<4) {
		goto aP
	}
	aQ = E
aQ:
	if uint32(V) < uint32(aP+U<<4) {
		bZ = aQ
		goto r
	}
	p = aQ
	goto c
ax:
	aO = bR
	goto ay
az:
	dY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dY
	m.G0 = v + 16
	goto n
aP:
	aQ = V
	goto aQ
s:
	bW = 1
	aT = F + bW
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aT
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bX = ed + F<<4
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(bX))) = 6
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ee != bW {
		p = F
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ef = base.B2i32(uint32(aU) < uint32(bY+aT<<4))
	if uint32(aU) < uint32(bY+aT<<4) {
		goto aR
	}
	aV = F
aS:
	if ef == 0 {
		p = aV
		goto c
	}
	bZ = aV
	goto r
aM:
	aS = bV
	goto aN
aO:
	ec = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ec
	m.G0 = w + 16
	goto s
aR:
	aV = aU
	goto aS
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l3 != 0 {
		goto aT
	}
	if b1 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if H != ei {
		goto t
	}
	Z = l1 + 52
	ej = m.G0
	x = ej - 16
	m.G0 = x
	aW = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b3 = b2 << 1
	if uint32(aW) < uint32(b3) {
		goto aV
	}
	aX = aW
aW:
	Fn3157(m, x+aW, b2, ek, aX, 4, 16)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if el != 1 {
		goto aX
	}
	em = *(*int32)(unsafe.Add(a, uint32(x)+8))
	en = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, em, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = eG + 1
	goto a
aT:
	if b1 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if I != ew {
		goto v
	}
	ad = l1 + 52
	ex = m.G0
	y = ex - 16
	m.G0 = y
	a0 = 4
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ey = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	b7 = b6 << 1
	if uint32(a0) < uint32(b7) {
		goto aY
	}
	a1 = a0
aZ:
	Fn3157(m, y+a0, b6, ey, a1, 4, 16)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ez != 1 {
		goto a0
	}
	eA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, eA, eB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	es = m.G1
	et = m.G0
	ac = et - 16
	m.G0 = ac
	eu = m.G2
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(eu+68)<<32 | base.I64_extend_i32_u(ac+15)
	ev = m.G1
	Fn217(m, ev+3861, ac, es+529656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b4 = 1
	aa = H + b4
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aa
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b5 = ep + H<<4
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b5))) = 7
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eq != b4 {
		q = H
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	er = base.B2i32(uint32(ab) < uint32(aY+aa<<4))
	if uint32(ab) < uint32(aY+aa<<4) {
		goto a1
	}
	aZ = H
a2:
	if uint32(ab) < uint32(aY+aa<<4) {
		cb = aZ
		goto u
	}
	q = aZ
	goto d
aV:
	aX = b3
	goto aW
aX:
	eo = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = eo
	m.G0 = x + 16
	goto t
a1:
	aZ = ab
	goto a2
v:
	b8 = 1
	a2 = I + b8
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = a2
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b9 = eD + I<<4
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b9))) = 6
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eE != b8 {
		q = I
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	eF = base.B2i32(uint32(a3) < uint32(ca+a2<<4))
	if uint32(a3) < uint32(ca+a2<<4) {
		goto a3
	}
	a4 = I
a4:
	if eF == 0 {
		q = a4
		goto d
	}
	cb = a4
	goto u
aY:
	a1 = b7
	goto aZ
a0:
	eC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = eC
	m.G0 = y + 16
	goto v
a3:
	a4 = a3
	goto a4
J:
	Fn3526(m, b, l1, l2)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	if ce != -2 {
		eI = *(*int32)(unsafe.Add(a, uint32(b)+60))
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eI
		il = *(*int64)(unsafe.Add(a, uint32(b)+52))
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = il
		im = *(*int64)(unsafe.Add(a, uint32(b)+44))
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = im
		in = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = in
		io = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = io
		ip = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ip
		iq = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iq
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
		*(*int32)(unsafe.Add(a, uint32(l0))) = ce
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l3 != 0 {
		goto a5
	}
	if cf != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if K != eJ {
		goto w
	}
	ag = l1 + 52
	eK = m.G0
	z = eK - 16
	m.G0 = z
	a5 = 4
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	eL = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ch = cg << 1
	if uint32(a5) < uint32(ch) {
		goto a7
	}
	a6 = a5
a8:
	Fn3157(m, z+a5, cg, eL, a6, 4, 16)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eM != 1 {
		goto a9
	}
	eN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, eN, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e7 + 1
	goto a
a5:
	if cf != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if L != eX {
		goto y
	}
	ak = l1 + 52
	eY = m.G0
	A = eY - 16
	m.G0 = A
	a9 = 4
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cl = ck << 1
	if uint32(a9) < uint32(cl) {
		goto ba
	}
	ba = a9
bb:
	Fn3157(m, A+a9, ck, eZ, ba, 4, 16)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if e0 != 1 {
		goto bc
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn257(m, e1, e2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	eT = m.G1
	eU = m.G0
	aj = eU - 16
	m.G0 = aj
	eV = m.G2
	*(*int64)(unsafe.Add(a, uint32(aj))) = base.I64_extend_i32_u(eV+68)<<32 | base.I64_extend_i32_u(aj+15)
	eW = m.G1
	Fn217(m, eW+3861, aj, eT+529656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ci = 1
	ah = K + ci
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ah
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cj = eQ + K<<4
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(cj))) = 7
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eR != ci {
		s = K
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	eS = base.B2i32(uint32(ai) < uint32(a7+ah<<4))
	if uint32(ai) < uint32(a7+ah<<4) {
		goto bd
	}
	a8 = K
be:
	if uint32(ai) < uint32(a7+ah<<4) {
		cp = a8
		goto x
	}
	s = a8
	goto e
a7:
	a6 = ch
	goto a8
a9:
	eP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = eP
	m.G0 = z + 16
	goto w
bd:
	a8 = ai
	goto be
y:
	cm = 1
	bb = L + cm
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = bb
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cn = e4 + L<<4
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(cn))) = 6
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if e5 != cm {
		s = L
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	e6 = base.B2i32(uint32(bc) < uint32(co+bb<<4))
	if uint32(bc) < uint32(co+bb<<4) {
		goto bf
	}
	bd = L
bg:
	if e6 == 0 {
		s = bd
		goto e
	}
	cp = bd
	goto x
ba:
	ba = cl
	goto bb
bc:
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = e3
	m.G0 = A + 16
	goto y
bf:
	bd = bc
	goto bg
bh:
	fT = m.G1
	fU = m.G0
	aq = fU - 16
	m.G0 = aq
	fV = m.G2
	*(*int64)(unsafe.Add(a, uint32(aq))) = base.I64_extend_i32_u(fV+68)<<32 | base.I64_extend_i32_u(aq+15)
	fW = m.G1
	Fn217(m, fW+3861, aq, fT+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fP = m.G1
	fQ = m.G0
	ap = fQ - 16
	m.G0 = ap
	fR = m.G2
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(fR+68)<<32 | base.I64_extend_i32_u(ap+15)
	fS = m.G1
	Fn217(m, fS+3861, ap, fP+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cv = 12
	goto ak
z:
	ct = fp + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ct
	fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fx == 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ct+be<<4) <= uint32(cu) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto al
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bg != fv {
		goto bi
	}
	Fn3179(m, d+4)
	a = m.M
bi:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(fw+bg<<2))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg + 1
	goto z
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf != ft {
		goto bj
	}
	Fn3179(m, d+4)
	a = m.M
bj:
	fu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(fu+bf<<2))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf + 1
	goto z
ag:
	cs = m.G1
	Fn217(m, cs+208293, 73, cs+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	fs = m.G1
	Fn234(m, ae, be, fs+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if cw != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bh) <= uint32(af) {
		goto bk
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cx = 4
	fB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = fB + af<<(uint(cx)%32)
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	switch fC {
	default:
		cB = cx
	case 2:
		goto bl
	case 4, 5:
		goto bm
	case 6:
		goto bn
	case 7:
		goto bo
	case 8, 9:
		goto i
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(e+cB))) = s
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
bq:
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = fJ + 1
	fK = *(*int32)(unsafe.Add(a, uint32(b)))
	if fK == -2 {
		goto br
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
	goto a
bm:
	cB = 12
	goto bp
A:
	cz = fA + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cz
	fI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fI == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cz+bh<<4) <= uint32(cA) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto bq
bo:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bj != fG {
		goto bs
	}
	Fn3179(m, e+4)
	a = m.M
bs:
	fH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(fH+bj<<2))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj + 1
	goto A
bn:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bi != fE {
		goto bt
	}
	Fn3179(m, e+4)
	a = m.M
bt:
	fF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(fF+bi<<2))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bi + 1
	goto A
bl:
	cy = m.G1
	Fn217(m, cy+208293, 73, cy+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	fD = m.G1
	Fn234(m, af, bh, fD+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if fL != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b, l1+36, s, J)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = fM + 1
	fO = *(*int32)(unsafe.Add(a, uint32(b)))
	if fO == -2 {
		goto bv
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iO
	goto a
bu:
	fN = m.G1
	Fn765(m, fN+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
bw:
	gp = m.G1
	gq = m.G0
	as = gq - 16
	m.G0 = as
	gr = m.G2
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(gr+68)<<32 | base.I64_extend_i32_u(as+15)
	gs = m.G1
	Fn217(m, gs+3861, as, gp+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gk = m.G1
	gl = m.G0
	ar = gl - 16
	m.G0 = ar
	gm = m.G2
	*(*int64)(unsafe.Add(a, uint32(ar))) = base.I64_extend_i32_u(gm+68)<<32 | base.I64_extend_i32_u(ar+15)
	gn = m.G1
	Fn217(m, gn+3861, ar, gk+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cH = 12
	goto ab
B:
	cF = fY + 4
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = cF
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f6 == 0 {
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cF+bk<<4) <= uint32(cG) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto ac
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bm != f4 {
		goto bx
	}
	Fn3179(m, g+4)
	a = m.M
bx:
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f5+bm<<2))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bm + 1
	goto B
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bl != f2 {
		goto by
	}
	Fn3179(m, g+4)
	a = m.M
by:
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f3+bl<<2))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bl + 1
	goto B
X:
	cE = m.G1
	Fn217(m, cE+208293, 73, cE+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	f1 = m.G1
	Fn234(m, Y, bk, f1+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if cI != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(bn) <= uint32(q) {
		goto bz
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cJ = 4
	ga = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = ga + q<<(uint(cJ)%32)
	gb = *(*int32)(unsafe.Add(a, uint32(h)))
	switch gb {
	default:
		cN = cJ
	case 2:
		goto bA
	case 4, 5:
		goto bB
	case 6:
		goto bC
	case 7:
		goto bD
	case 8, 9:
		goto j
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(h+cN))) = G
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
bF:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gi + 1
	gj = *(*int32)(unsafe.Add(a, uint32(b)))
	if gj == -2 {
		goto bG
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i4
	goto a
bB:
	cN = 12
	goto bE
C:
	cL = f9 + 4
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = cL
	gh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gh == 0 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cL+bn<<4) <= uint32(cM) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto bF
bD:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bp != gf {
		goto bH
	}
	Fn3179(m, h+4)
	a = m.M
bH:
	gg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(gg+bp<<2))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bp + 1
	goto C
bC:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bo != gd {
		goto bI
	}
	Fn3179(m, h+4)
	a = m.M
bI:
	ge = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(ge+bo<<2))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bo + 1
	goto C
bA:
	cK = m.G1
	Fn217(m, cK+208293, 73, cK+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	gc = m.G1
	Fn234(m, q, bn, gc+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
U:
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if gv != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	i = l1 + 36
	bq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(bq) <= uint32(p) {
		goto bK
	}
	gw = *(*int32)(unsafe.Add(a, uint32(i)+52))
	cP = 4
	gx = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = gx + p<<(uint(cP)%32)
	gy = *(*int32)(unsafe.Add(a, uint32(j)))
	switch gy {
	default:
		cT = cP
	case 2:
		goto bL
	case 4, 5:
		goto bM
	case 6:
		goto bN
	case 7:
		goto bO
	case 8, 9:
		goto k
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(j+cT))) = au
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
bQ:
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cU = gF + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cU
	gG = *(*int32)(unsafe.Add(a, uint32(b)))
	if gG == -2 {
		goto bR
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ji
	goto a
bS:
	gW = m.G1
	gX = m.G0
	aw = gX - 16
	m.G0 = aw
	gY = m.G2
	*(*int64)(unsafe.Add(a, uint32(aw))) = base.I64_extend_i32_u(gY+68)<<32 | base.I64_extend_i32_u(aw+15)
	gZ = m.G1
	Fn217(m, gZ+3861, aw, gW+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	gS = m.G1
	gT = m.G0
	av = gT - 16
	m.G0 = av
	gU = m.G2
	*(*int64)(unsafe.Add(a, uint32(av))) = base.I64_extend_i32_u(gU+68)<<32 | base.I64_extend_i32_u(av+15)
	gV = m.G1
	Fn217(m, gV+3861, av, gS+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	cT = 12
	goto bP
D:
	cR = gw + 4
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cR
	gE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gE == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(cR+bq<<4) <= uint32(cS) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto bQ
bO:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bs != gC {
		goto bT
	}
	Fn3179(m, j+4)
	a = m.M
bT:
	gD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(gD+bs<<2))) = au
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bs + 1
	goto D
bN:
	br = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if br != gA {
		goto bU
	}
	Fn3179(m, j+4)
	a = m.M
bU:
	gB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(gB+br<<2))) = au
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = br + 1
	goto D
bL:
	cQ = m.G1
	Fn217(m, cQ+208293, 73, cQ+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	gz = m.G1
	Fn234(m, p, bq, gz+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	if cU != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bt = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(bt) <= uint32(at) {
		goto bV
	}
	gH = *(*int32)(unsafe.Add(a, uint32(i)+52))
	cV = 4
	gI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	k = gI + at<<(uint(cV)%32)
	gJ = *(*int32)(unsafe.Add(a, uint32(k)))
	switch gJ {
	default:
		cZ = cV
	case 2:
		goto bW
	case 4, 5:
		goto bX
	case 6:
		goto bY
	case 7:
		goto bZ
	case 8, 9:
		goto l
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(k+cZ))) = p
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
b1:
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gQ + 1
	gR = *(*int32)(unsafe.Add(a, uint32(b)))
	if gR == -2 {
		goto b2
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jq
	goto a
bX:
	cZ = 12
	goto b0
E:
	cX = gH + 4
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cX
	gP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gP == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(cX+bt<<4) <= uint32(cY) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto b1
bZ:
	bv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bv != gN {
		goto b3
	}
	Fn3179(m, k+4)
	a = m.M
b3:
	gO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(gO+bv<<2))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bv + 1
	goto E
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bu != gL {
		goto b4
	}
	Fn3179(m, k+4)
	a = m.M
b4:
	gM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(gM+bu<<2))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bu + 1
	goto E
bW:
	cW = m.G1
	Fn217(m, cW+208293, 73, cW+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	gK = m.G1
	Fn234(m, at, bt, gK+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
O:
	c5 = 12
	goto R
F:
	c3 = g1 + 4
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = c3
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if g9 == 0 {
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(c3+bw<<4) <= uint32(c4) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto S
Q:
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if by != g7 {
		goto b5
	}
	Fn3179(m, n+4)
	a = m.M
b5:
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(g8+by<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = by + 1
	goto F
P:
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bx != g5 {
		goto b6
	}
	Fn3179(m, n+4)
	a = m.M
b6:
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(g6+bx<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bx + 1
	goto F
N:
	c2 = m.G1
	Fn217(m, c2+208293, 73, c2+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	g4 = m.G1
	Fn234(m, N, bw, g4+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if c6 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bz) <= uint32(r) {
		goto b7
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l)+52))
	c7 = 4
	hd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	o = hd + r<<(uint(c7)%32)
	he = *(*int32)(unsafe.Add(a, uint32(o)))
	switch he {
	default:
		db = c7
	case 2:
		goto b8
	case 4, 5:
		goto b9
	case 6:
		goto ca
	case 7:
		goto cb
	case 8, 9:
		goto m
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(o+db))) = B
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
cd:
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = hl + 1
	hm = *(*int32)(unsafe.Add(a, uint32(b)))
	if hm == -2 {
		goto ce
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	goto a
b9:
	db = 12
	goto cc
G:
	c9 = hc + 4
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = c9
	hk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hk == 0 {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(c9+bz<<4) <= uint32(da) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto cd
cb:
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bB != hi {
		goto cf
	}
	Fn3179(m, o+4)
	a = m.M
cf:
	hj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(hj+bB<<2))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bB + 1
	goto G
ca:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bA != hg {
		goto cg
	}
	Fn3179(m, o+4)
	a = m.M
cg:
	hh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(hh+bA<<2))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bA + 1
	goto G
b8:
	c8 = m.G1
	Fn217(m, c8+208293, 73, c8+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	hf = m.G1
	Fn234(m, r, bz, hf+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	if l3 != 0 {
		goto ch
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if hn != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ax != ho {
		goto cj
	}
	Fn3297(m, l1+52)
	a = m.M
cj:
	dc = 1
	dd = ax + dc
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dd
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	de = hp + ax<<4
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(de))) = 7
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hq != dc {
		goto ck
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(df) < uint32(hr+dd<<4) {
		goto cl
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
cm:
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = hs + 1
cn:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(b)))
	if dk == -2 {
		goto co
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = dk
	goto a
ch:
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if hu != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ay != hv {
		goto cq
	}
	Fn3297(m, l1+52)
	a = m.M
cq:
	dg = 1
	dh = ay + dg
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dh
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	di = hw + ay<<4
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(di))) = 6
	hx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hx != dg {
		goto cr
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(dj) < uint32(hy+dh<<4) {
		goto cs
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
ct:
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = hz + 1
	goto cn
ci:
	ht = m.G1
	Fn765(m, ht+529656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto cm
cp:
	hA = m.G1
	Fn765(m, hA+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto ct
co:
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if hB != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aA != hC {
		goto cv
	}
	Fn3297(m, l1+52)
	a = m.M
cv:
	dl = 1
	dm = aA + dl
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dm
	hD = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(hD+aA<<4))) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hE != dl {
		goto cw
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(dn) < uint32(hF+dm<<4) {
		goto cx
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
cy:
	hG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = hG + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	if do == -2 {
		goto cz
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = do
	goto a
cu:
	hH = m.G1
	Fn765(m, hH+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto cy
cz:
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if hI != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b, l1+36, az, B)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = hJ + 1
	hL = *(*int32)(unsafe.Add(a, uint32(b)))
	if hL == -2 {
		goto cB
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j2
	goto a
cA:
	hK = m.G1
	Fn765(m, hK+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if hM != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b, l1+36, az, aB)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = hN + 1
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	if hP == -2 {
		goto cD
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ka
	goto a
cC:
	hO = m.G1
	Fn765(m, hO+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if hQ != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b, l1+36, r, aB)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = hR + 1
	hT = *(*int32)(unsafe.Add(a, uint32(b)))
	if hT == -2 {
		goto cF
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ki
	goto a
cE:
	hS = m.G1
	Fn765(m, hS+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
}
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var wX, b, wY, wZ, do, w0, ee, w1, by, gJ, mj, w2, mk, gK, w3, w4 int32
	var w5, w6, ml, mm, w7, w8, w9, mn, xa, ef, gL, mo, xb, xc, dp, xd int32
	var eg, xe, bz, gM, mp, xf, mq, gN, xg, xh, xi, xj, gO, mr, xk, ms int32
	var xl, xm, mt, mu, mv, mw, xn, xo, mx, my, dq, xp, eh, xq, bA, gP int32
	var mz, xr, mA, gQ, xs, xt, xu, xv, gR, mB, xw, mC, xx, xy, mD, mE int32
	var mF, xz, gS, mG, mH, gT, gU, gV, cQ, aD, xA, dr, xB, ei, xC, bB int32
	var gW, mI, xD, mJ, gX, xE, xF, xG, xH, mK, mL, xI, xJ, xK, mM, xL int32
	var xM, bC, cR, ds, gY, xN, cS, xO, xP, bD, gZ, mN, xQ, mO, g0, xR int32
	var xS, xT, xU, ej, mP, mQ, xV, mR, xW, xX, mS, xY, xZ, ek, x0, x1 int32
	var mT, g1, cT, x2, x3, bE, g2, mU, x4, mV, g3, x5, x6, x7, x8, g4 int32
	var mW, x9, mX, ya, yb, mY, bF, el, em, yc, mZ, g5, g6, yd, m0, ye int32
	var Q, yf, yg, m1, g7, yh, yi, g8, yj, yk, m2, yl, m3, m4, ym, m5 int32
	var yn, yo, yp, en, yq, yr, ys, yt, m6, yu, m7, g9, dt, m8, yv, m9 int32
	var yw, yx, du, yy, eo, yz, bG, ha, na, yA, nb, hb, yB, yC, yD, yE int32
	var nc, nd, yF, ne, yG, yH, nf, yI, yJ, ep, yK, yL, dv, yM, eq, yN int32
	var bH, hc, ng, yO, nh, hd, yP, yQ, yR, yS, ni, nj, yT, nk, yU, yV int32
	var nl, nm, yW, yX, yY, yZ, y0, y1, y2, G, er, he, nn, y3, y4, y5 int32
	var y6, no, y7, y8, y9, za, hf, np, hg, nq, hh, zb, dw, zc, es, zd int32
	var bI, hi, nr, ze, ns, hj, zf, zg, zh, zi, nt, nu, zj, zk, zl, nv int32
	var zm, zn, zo, cU, H, cV, dx, dy, zp, zq, nw, zr, nx, ny, nz, et int32
	var hk, zs, zt, hl, hm, zu, nA, zv, R, zw, zx, nB, hn, zy, zz, ho int32
	var zA, zB, nC, zC, nD, nE, zD, zE, aE, bJ, nF, nG, nH, cW, nI, nJ int32
	var zF, eu, zG, zH, zI, hp, hq, nK, nL, hr, nM, nN, zJ, nO, nP, hs int32
	var nQ, ht, hu, nR, zK, dz, zL, ev, zM, bK, hv, nS, zN, nT, hw, zO int32
	var zP, zQ, zR, nU, nV, zS, zT, zU, nW, zV, zW, zX, nX, nY, nZ, bL int32
	var zY, zZ, aF, z0, ew, z1, bM, hx, n0, z2, n1, hy, z3, z4, z5, z6 int32
	var n2, aG, z7, n3, n4, z8, n5, z9, Aa, n6, Ab, ex, Ac, bN, hz, n7 int32
	var Ad, n8, hA, Ae, Af, Ag, Ah, Ai, n9, oa, Aj, Ak, ob, Al, Am, oc int32
	var An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, bO int32
	var hB, od, hC, oe, of, AC, AD, AE, AF, AG, AH, AI, AJ, AK, og, oh int32
	var hD, bP, AL, oi, hE, dA, oj, ok, ol, AM, om, on, AN, aH, dB, cX int32
	var dC, bQ, dD, I, hF, S, hG, hH, hI, bR, ey, oo, AO, AP, AQ, AR int32
	var op, aI, AS, AT, oq, or, ez, os, AU, eA, AV, bS, hJ, ot, AW, ou int32
	var hK, AX, AY, AZ, A0, A1, ov, A2, cY, A3, eB, A4, bT, hL, ow, A5 int32
	var ox, hM, A6, A7, A8, A9, oy, oz, Ba, Bb, Bc, oA, cZ, oB, oC, oD int32
	var y, eC, bU, hN, oE, aJ, bV, dE, hO, hP, hQ, hR, oF, eD, T, aK int32
	var dF, oG, ae, aL, hS, eE, oH, c0, dG, Bd, Be, bW, hT, oI, Bf, oJ int32
	var hU, Bg, Bh, Bi, Bj, Bk, hV, Bl, eF, Bm, bX, hW, oK, Bn, oL, hX int32
	var Bo, Bp, Bq, Br, Bs, hY, bY, oM, c1, oN, oO, oP, z, eG, oQ, bZ int32
	var hZ, oR, aM, b0, h0, eH, h1, h2, h3, Bt, b1, h4, oS, Bu, oT, h5 int32
	var Bv, Bw, Bx, By, Bz, h6, h7, BA, BB, oU, aN, BC, BD, BE, eI, BF int32
	var j, BG, BH, BI, BJ, BK, BL, BM, BN, eJ, BO, k, BP, BQ, BR, BS int32
	var BT, BU, BV, BW, dH, BX, BY, b2, h8, oV, BZ, oW, h9, B0, B1, B2 int32
	var B3, ia, oX, B4, oY, B5, B6, oZ, B7, dI, B8, B9, b3, ib, o0, Ca int32
	var o1, ic, Cb, Cc, Cd, Ce, o2, o3, Cf, id, Cg, Ch, o4, o5, Ci, Cj int32
	var eK, ie, Ck, eL, Cl, b4, ig, o6, Cm, o7, ih, o8, Cn, Co, Cp, Cq int32
	var Cr, eM, Cs, c2, aO, b5, Ct, Cu, Cv, eN, Cw, l, Cx, Cy, Cz, CA int32
	var CB, CC, CD, o9, pa, ii, CE, CF, dJ, CG, CH, b6, ij, pb, CI, pc int32
	var ik, CJ, CK, CL, CM, pd, pe, CN, il, CO, CP, pf, im, aP, pg, in int32
	var CQ, CR, CS, CT, dK, CU, CV, c3, ph, CW, CX, CY, CZ, pi, C0, eO int32
	var io, pj, C1, eP, C2, b7, ip, pk, C3, pl, iq, pm, C4, C5, C6, C7 int32
	var C8, eQ, eR, C9, Da, Db, eS, Dc, n, Dd, De, Df, Dg, Dh, Di, Dj int32
	var Dk, eT, Dl, o, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, eU, Dv, Dw int32
	var c4, pn, Dx, Dy, Dz, DA, po, DB, DC, pp, ir, is, eV, pq, dL, pr int32
	var DD, DE, c5, U, it, ps, DF, eW, pt, pu, pv, iu, iv, pw, px, DG int32
	var eX, py, pz, pA, pB, pC, DH, DI, pD, aQ, DJ, DK, pE, DL, eY, DM int32
	var b8, iw, pF, DN, pG, ix, DO, DP, DQ, DR, DS, eZ, iy, pH, aj, pI int32
	var DT, DU, pJ, c6, dM, DV, DW, b9, iz, pK, DX, pL, iA, DY, DZ, D0 int32
	var D1, D2, e0, pM, D3, D4, e1, D5, p, D6, D7, D8, D9, Ea, Eb, Ec int32
	var pN, Ed, Ee, Ef, pO, aR, Eg, Eh, Ei, Ej, e2, Ek, El, Em, En, e3 int32
	var Eo, Ep, Eq, Er, e4, Es, Et, Eu, Ev, e5, Ew, Ex, Ey, Ez, e6, EA int32
	var EB, EC, ED, e7, EE, EF, EG, EH, EI, EJ, e8, EK, EL, EM, EN, e9 int32
	var EO, EP, EQ, ER, fa, ES, ET, EU, EV, fb, EW, EX, EY, EZ, fc, E0 int32
	var E1, af, aS, E2, iB, fd, E3, E4, dN, E5, fe, E6, ca, iC, pP, E7 int32
	var pQ, iD, E8, E9, Fa, Fb, pR, pS, Fc, Fd, Fe, pT, Ff, Fg, Fh, ff int32
	var Fi, Fj, Fk, Fl, Fm, pU, cb, pV, Fn, fg, Fo, Fp, pW, Fq, Fr, Fs int32
	var Ft, Fu, Fv, Fw, Fx, s, Fy, fh, pX, iE, Fz, FA, FB, pY, pZ, FC int32
	var p0, iF, p1, FD, p2, FE, FF, FG, FH, FI, iG, az, fi, aA, fj, p3 int32
	var c7, iH, p4, p5, p6, J, p7, aT, iI, p8, p9, dO, qa, qb, qc, qd int32
	var qe, c8, iJ, qf, qg, qh, K, qi, aU, iK, qj, qk, dP, ql, qm, qn int32
	var qo, FJ, FK, fk, FL, FM, FN, r, FO, dQ, FP, fl, FQ, fm, qp, FR int32
	var iL, iM, FS, qq, qr, FT, FU, qs, fn, qt, FV, FW, iN, qu, FX, FY int32
	var FZ, iO, qv, qw, qx, iP, qy, fo, qz, qA, qB, qC, qD, F0, F1, fp int32
	var cc, w, iQ, fq, fr, iR, iS, iT, fs, F2, F3, A, F4, F5, F6, F7 int32
	var F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, iU, iV, Gg, iW, qE, qF, qG, Gh int32
	var Gi, ft, Gj, cd, iX, qH, Gk, qI, iY, Gl, Gm, Gn, Go, Gp, fu, qJ int32
	var iZ, d, c, c9, h, i0, i1, da, i2, dR, i3, i4, Gq, ce, aV, u int32
	var N, qK, dS, fv, ag, qL, dT, Gr, i5, i6, dU, i7, Gs, fw, i8, i9 int32
	var V, aW, qM, ja, C, B, ak, jb, qN, qO, L, Gt, qP, jc, v, ah int32
	var qQ, O, W, db, qR, dc, qS, qT, fx, Gu, Gv, qU, aX, Gw, Gx, aB int32
	var qV, Gy, Gz, cf, jd, qW, GA, qX, je, GB, GC, GD, GE, qY, qZ, GF int32
	var GG, GH, cg, jf, q0, GI, q1, jg, GJ, GK, GL, GM, q2, q3, q4, jh int32
	var GN, fy, GO, ch, ji, q5, GP, q6, jj, GQ, GR, GS, GT, GU, jk, GV int32
	var dV, q7, aY, dd, GW, GX, ci, jl, q8, GY, q9, jm, GZ, G3, G4, G5 int32
	var G6, jn, ra, G7, G8, rb, aZ, G9, Ha, Hb, Hc, rc, a0, Hd, He, Hf int32
	var Hg, Hh, rd, re, dW, dX, jo, jp, rf, rg, rh, ri, rj, rk, rl, rm int32
	var fz, rn, ro, rp, rq, rr, rs, rt, ru, rv, al, am, an, ao, ap, aq int32
	var ar, as, at, au, X, fA, Hi, fB, Hj, cj, jq, rw, Hk, rx, jr, Hl int32
	var Hm, Hn, Ho, Hp, js, jt, de, E, a1, q, P, fC, ry, dY, rz, df int32
	var dg, Hq, rA, rB, Hr, Hs, ck, ju, rC, Ht, rD, jv, Hu, Hv, Hw, Hx int32
	var rE, rF, Hy, Hz, HA, cl, jw, rG, HB, rH, jx, HC, HD, HE, HF, rI int32
	var jy, rJ, rK, fD, HG, cm, jz, rL, HH, rM, jA, HI, HJ, HK, HL, HM int32
	var fE, dZ, fF, rN, fG, jB, rO, d0, rP, rQ, dh, F, d1, jC, fH, rR int32
	var rS, rT, HN, jD, rU, rV, rW, rX, HO, HP, cn, jE, rY, HQ, rZ, jF int32
	var HR, HS, HT, HU, r0, r1, HV, HW, HX, co, jG, r2, HY, r3, jH, HZ int32
	var H0, H1, H2, H3, jI, r4, jJ, r5, a2, jK, H4, H5, cp, jL, r6, H6 int32
	var r7, jM, H7, H8, H9, Ia, Ib, jN, jO, Ic, fI, Id, cq, jP, r8, Ie int32
	var r9, jQ, If, Ig, Ih, Ii, sa, sb, a3, jR, Ij, Ik, cr, jS, sc, Il int32
	var sd, jT, Im, In, Io, Ip, Iq, jU, jV, jW, jX, se, Ir, Is, sf, a4 int32
	var It, Iu, Iv, Iw, sg, a5, Ix, Iy, Iz, IA, sh, a6, IB, IC, ID, IE int32
	var si, a7, IF, IG, IH, II, sj, a8, IJ, IK, IL, jY, sk, jZ, sl, IM int32
	var IN, IO, a9, j0, sm, ba, di, IP, IQ, cs, j1, sn, IR, so, j2, IS int32
	var IT, IU, IV, IW, j3, sp, sq, sr, ss, IX, j4, st, IY, IZ, su, bb int32
	var I0, I1, I2, I3, sv, bc, I4, I5, I6, I7, sw, bd, I8, I9, Ja, Jb int32
	var sx, be, Jc, Jd, j5, Je, fJ, Jf, ct, j6, sy, Jg, sz, j7, Jh, Ji int32
	var Jj, Jk, Jl, j8, bf, dj, Jm, Jn, cu, j9, sA, Jo, sB, ka, Jp, Jq int32
	var Jr, Js, Jt, kb, sC, sD, sE, Ju, kc, Jv, Jw, sF, bg, Jx, Jy, Jz int32
	var JA, sG, bh, JB, JC, JD, JE, sH, bi, JF, JG, JH, JI, sI, bj, JJ int32
	var JK, sJ, JL, JM, sK, JN, JO, sL, JP, JQ, sM, bk, JR, JS, sN, JT int32
	var JU, cv, kd, sO, JV, sP, ke, JW, JX, JY, JZ, sQ, sR, J0, J1, J2 int32
	var cw, kf, sS, J3, sT, kg, J4, J5, J6, J7, J8, kh, sU, ki, sV, kj int32
	var J9, fK, Ka, cx, kk, sW, Kb, sX, kl, Kc, Kd, Ke, Kf, Kg, km, kn int32
	var ko, aC, sY, bl, dk, Kh, Ki, cy, kp, sZ, Kj, s0, kq, Kk, Kl, Km int32
	var Kn, Ko, kr, s1, s2, s3, s4, Kp, ks, Kq, Kr, s5, bm, Ks, Kt, Ku int32
	var Kv, s6, bn, Kw, Kx, Ky, Kz, s7, bo, KA, KB, KC, KD, s8, bp, KE int32
	var KF, d2, d3, d4, d5, s9, KG, kt, ta, tb, tc, td, te, fL, KH, KI int32
	var tf, bq, KJ, KK, tg, th, ku, KL, kv, KM, x, KN, KO, KP, KQ, KR int32
	var ti, KS, KT, cz, kw, tj, KU, tk, kx, KV, KW, KX, KY, KZ, ky, tl int32
	var K0, K1, K2, cA, kz, tm, K3, tn, kA, K4, K5, K6, K7, K8, kB, to int32
	var tp, tq, tr, K9, ts, kC, kD, La, br, kE, Lb, Lc, cB, kF, tt, Ld int32
	var tu, kG, Le, Lf, Lg, Lh, Li, kH, Lj, Lk, tv, bs, Ll, Lm, Ln, Lo int32
	var tw, bt, Lp, Lq, Lr, Ls, tx, bu, Lt, Lu, kI, fM, d6, kJ, kK, kL int32
	var kM, dl, kN, kO, Lv, Lw, Lx, Ly, Lz, fN, LA, LB, LC, LD, fO, LE int32
	var LF, LG, LH, fP, LI, LJ, LK, d7, ty, tz, kP, tA, tB, fQ, kQ, tC int32
	var kR, tD, tE, LL, fR, LM, cC, kS, tF, LN, tG, kT, LO, LP, LQ, LR int32
	var LS, kU, kV, kW, tH, kX, LT, LU, fS, LV, fT, LW, cD, kY, tI, LX int32
	var tJ, kZ, LY, LZ, L0, Ma, tK, tL, Mb, k0, Mc, Md, tM, Me, Mf, Mg int32
	var fU, Mh, Mi, Mj, k1, Mk, av, tN, tO, Ml, Mm, k2, Mn, aw, tP, tQ int32
	var Mo, Mp, i, e, g, Mq, Mr, Ms, tR, Mt, Mu, Mv, fV, Mw, Mx, My int32
	var Mz, fW, MA, MB, MC, MD, ME, MF, fX, MG, cE, k3, tS, MH, tT, k4 int32
	var MI, MJ, MK, ML, MM, MN, fY, fZ, tU, f0, tV, MO, tW, f1, tX, MP int32
	var tY, MQ, f2, tZ, k5, MR, f3, MS, MT, k6, MU, MV, cF, k7, t0, MW int32
	var t1, k8, t2, MX, MY, MZ, M0, M1, t3, t4, t5, M2, k9, M3, M4, cG int32
	var la, t6, M5, t7, lb, M6, M7, M8, M9, Na, t8, t9, Nb, Nc, ua, Nd int32
	var ub, lc, d8, ld, Ne, uc, Nf, ud, ue, Ng, Nh, uf, bv, Ni, Nj, ug int32
	var uh, ui, le, Nk, uj, Nl, Nm, f4, Nn, t, No, f5, uk, lf, Np, Nq int32
	var Nr, ul, um, Ns, un, lg, uo, Nt, lh, Nu, Nv, Nw, Nx, f6, Ny, Nz int32
	var NA, NB, f7, NC, ND, NE, li, NF, NG, d9, up, NH, ea, uq, NI, ur int32
	var us, ut, NJ, lj, lk, ll, NK, bw, NL, f8, NM, cH, lm, uu, NN, uv int32
	var ln, NO, NP, NQ, NR, uw, dm, NS, ux, uy, NT, uz, NU, NV, NW, f9 int32
	var NX, NY, NZ, uA, N0, ga, N1, cI, lo, uB, N2, uC, lp, N3, N4, N5 int32
	var N6, N7, uD, uE, N8, N9, uF, Oa, Ob, Y, uG, gb, uH, gc, Oc, Od int32
	var uI, lq, Oe, Of, uJ, uK, uL, lr, Og, Oh, cJ, dn, uM, uN, ls, uO int32
	var eb, Oi, Oj, Ok, Ol, uP, Om, On, Oo, ai, Op, Oq, cK, lt, uQ, Or int32
	var uR, lu, Os, Ot, Ou, Ov, lv, uS, Ow, uT, Ox, Oy, uU, Oz, OA, uV int32
	var lw, lx, OB, uW, OC, Z, OD, OE, uX, ly, OF, OG, lz, OH, OI, uY int32
	var OJ, uZ, u0, OK, OL, u1, OM, lA, ON, OO, OP, u2, bx, OQ, OR, OS int32
	var OT, gd, OU, OV, OW, OX, ge, OY, OZ, O0, O1, u3, gf, O2, lB, lC int32
	var O3, u4, O4, aa, O5, O6, u5, lD, O7, O8, lE, O9, Pa, u6, Pb, u7 int32
	var u8, Pc, Pd, Pe, Pf, Pg, Ph, gg, Pi, Pj, Pk, Pl, gh, Pm, Pn, Po int32
	var Pp, u9, Pq, Pr, ec, Ps, gi, Pt, cL, lF, va, Pu, vb, lG, Pv, Pw int32
	var Px, Py, vc, vd, Pz, PA, PB, ve, PC, PD, gj, vf, lH, lI, vg, lJ int32
	var lK, lL, vh, gk, PE, PF, gl, PG, cM, lM, vi, PH, vj, lN, PI, PJ int32
	var PK, PL, PM, PN, vk, lO, lP, lQ, vl, lR, PO, PP, gm, PQ, gn, PR int32
	var cN, lS, vm, PS, vn, lT, PT, PU, PV, PW, vo, vp, PX, lU, PY, PZ int32
	var vq, P0, P1, P2, gp, P3, P4, P5, P6, P7, gq, P8, P9, vr, Qa, vs int32
	var ax, Qb, gr, gs, vt, Qc, Qd, ay, Qe, gt, Qf, cO, lV, vu, Qg, vv int32
	var lW, Qh, Qi, Qj, Qk, vw, vx, Ql, Qm, Qn, vy, Qo, Qp, vz, lX, D int32
	var lY, Qq, vA, Qr, ab, Qs, Qt, vB, lZ, Qu, Qv, l3, Qw, Qx, vC, Qy int32
	var vD, vE, Qz, vF, QA, l4, l5, QB, vG, QC, ac, QD, QE, vH, l6, QF int32
	var QG, l7, QH, QI, vI, QJ, vJ, vK, QK, vL, QL, l8, l9, QM, vM, QN int32
	var ad, QO, QP, vN, ma, QQ, QR, mb, QS, QT, vO, QU, vP, vQ, QV, QW int32
	var QX, QY, gu, QZ, Q0, Q1, Q2, gv, Q3, Q4, Q5, Q6, gw, Q7, Q8, Q9 int32
	var Ra, gx, Rb, Rc, vR, Rd, ed, Re, gy, Rf, cP, mc, vS, Rg, vT, md int32
	var Rh, Ri, Rj, Rk, vU, vV, Rl, vW, Rm, Rn, vX, Ro, Rp, Rq, Rr, gz int32
	var Rs, Rt, vY, vZ, Ru, f int32
	var Rv, Rw, Rx, Ry, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK int64
	var RL, RM, RN, RO, RP, RQ, RR, RS, RT, RU, RV, RW, RX, RY, RZ, R0 int64
	var R1, R2, R3, R4, R5, R6, R7, R8, R9, Sa, Sb, Sc, Sd, Se, Sf, Sg int64
	var Sh, Si, Sj, Sk, Sl, Sm, Sn, So, Sp, Sq, Sr, Ss, St, Su, Sv, Sw int64
	var Sx, Sy, Sz, SA, SB, SC, SD, SE, SF, SG, SH, SI, SJ, SK, SL, SM int64
	var SN, SO, SP, SQ, SR, SS, ST, SU, SV, SW, SX, SY, SZ, S0, S1, S2 int64
	var S3, S4, S5, S6, S7, S8, S9, Ta, Tb, Tc, Td, Te, Tf, Tg, Th, Ti int64
	var Tj, Tk, Tl, Tm, v0, Tn, To, Tp, Tq, Tr, Ts, Tt, v1, gA, v2, v3 int64
	var gB, v4, v5, Tu, Tv, gC, v6, v7, Tw, v8, v9, Tx, Ty, Tz, TA, TB int64
	var TC, TD, TE, TF, TG, gD, wa, wb, gE, wc, wd, we, gF, wf, wg, wh int64
	var TH, TI, TJ, TK, TL, TM, TN, wi, TO, TP, TQ, TR, TS, TT, TU, TV int64
	var TW, TX, TY, TZ, T0, T1, T2, T3, T4, T5, T6, T7, T8, T9, Ua, Ub int64
	var gG, gH, Uc, Ud, Ue, me, Uf, Ug, Uh, wj, Ui, Uj, wk, wl, wm, wn int64
	var Uk, wo, mf, mg, mh, Ul, Um, wp, wq, wr, ws, wt, Un, wu, wv, ww int64
	var wx, Uo, wy, wz, wA, wB, wC, Up, Uq, wD, wE, wF, wG, wH, gI, wI int64
	var Ur, Us, wJ, wK, wL, Ut, Uu, wM, wN, Uv, Uw, Ux, Uy, Uz, UA, UB int64
	var UC, UD, UE, UF, UG, UH, UI, UJ, UK, wO, UL, UM, UN, UO, UP, UQ int64
	var UR, US, UT, UU, UV, UW, UX, UY, UZ, U0, U1, U2, U3, U4, U5, U6 int64
	var U7, wP, wQ, wR, mi, wS, wT, wU, U8, wV, U9, Va, Vb, Vc, Vd, Ve int64
	var Vf, Vg, wW, Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, Vq, Vr, Vs, Vt int64
	var Vu, Vv, Vw, Vx, Vy, Vz, VA, VB, VC, VD, VE, VF, VG, VH, VI, VJ int64
	var VK, VL, VM, VN, VO, VP, VQ, VR, VS, VT int64
	_, _, _, _ = Gs, Hf, Hg, Hh
	wX = m.G0
	b = wX - 480
	m.G0 = b
	wY = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch wY {
	default:
	case 1:
		goto b7
	case 2:
		goto b8
	case 3:
		goto b9
	case 4:
		goto ca
	case 5:
		goto cb
	case 6:
		goto cc
	case 7:
		goto cd
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if wZ != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	do = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	w0 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if do != w0 {
		goto D
	}
	ee = l1 + 52
	w1 = m.G0
	by = w1 - 16
	m.G0 = by
	gJ = 4
	mj = *(*int32)(unsafe.Add(a, uint32(ee)))
	w2 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	mk = mj << 1
	if uint32(gJ) < uint32(mk) {
		goto cf
	}
	gK = gJ
cg:
	Fn3157(m, by+gJ, mj, w2, gK, 4, 16)
	a = m.M
	w3 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if w3 != 1 {
		goto ch
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	w5 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Fn257(m, w4, w5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 480
	return
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = vZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Ru = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Ru + 1
	f = b
	goto a
F:
	Rd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Rd != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Re = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ed != Re {
		goto G
	}
	gy = l1 + 52
	Rf = m.G0
	cP = Rf - 16
	m.G0 = cP
	mc = 4
	vS = *(*int32)(unsafe.Add(a, uint32(gy)))
	Rg = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	vT = vS << 1
	if uint32(mc) < uint32(vT) {
		goto cj
	}
	md = mc
ck:
	Fn3157(m, cP+mc, vS, Rg, md, 4, 16)
	a = m.M
	Rh = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if Rh != 1 {
		goto cl
	}
	Ri = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	Rj = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	Fn257(m, Ri, Rj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Qb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Qb + 1
	Fn3526(m, b+416, l1, yw)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+424))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+420))
	vt = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if vt == -2 {
		goto cm
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = Qc
	Vq = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Vt
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Vu
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Vv
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gs
	*(*int32)(unsafe.Add(a, uint32(l0))) = vt
	f = b
	goto a
cn:
	vs = m.G1
	Fn217(m, vs+211140, 81, vs+529448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	Qa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Qa + 1
	f = b
	goto a
b8:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	E2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E2 != 0 {
		goto co
	}
	if af == 0 {
		goto cp
	}
	iB = af << 3
	fd = aS + iB
	E3 = *(*int32)(unsafe.Add(a, uint32(fd+-4)))
	if 127 < uint32(E3) {
		goto cq
	}
cp:
	E4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if E4 != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	E5 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dN != E5 {
		goto I
	}
	fe = l1 + 52
	E6 = m.G0
	ca = E6 - 16
	m.G0 = ca
	iC = 4
	pP = *(*int32)(unsafe.Add(a, uint32(fe)))
	E7 = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	pQ = pP << 1
	if uint32(iC) < uint32(pQ) {
		goto cs
	}
	iD = iC
ct:
	Fn3157(m, ca+iC, pP, E7, iD, 4, 16)
	a = m.M
	E8 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if E8 != 1 {
		goto cu
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	Fa = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	Fn257(m, E9, Fa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	EY = m.G1
	EZ = m.G0
	fc = EZ - 16
	m.G0 = fc
	E0 = m.G2
	*(*int64)(unsafe.Add(a, uint32(fc))) = base.I64_extend_i32_u(E0+68)<<32 | base.I64_extend_i32_u(fc+15)
	E1 = m.G1
	Fn217(m, E1+3861, fc, EY+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	EU = m.G1
	EV = m.G0
	fb = EV - 16
	m.G0 = fb
	EW = m.G2
	*(*int64)(unsafe.Add(a, uint32(fb))) = base.I64_extend_i32_u(EW+68)<<32 | base.I64_extend_i32_u(fb+15)
	EX = m.G1
	Fn217(m, EX+3861, fb, EU+529800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	EQ = m.G1
	ER = m.G0
	fa = ER - 16
	m.G0 = fa
	ES = m.G2
	*(*int64)(unsafe.Add(a, uint32(fa))) = base.I64_extend_i32_u(ES+68)<<32 | base.I64_extend_i32_u(fa+15)
	ET = m.G1
	Fn217(m, ET+3861, fa, EQ+529800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	EM = m.G1
	EN = m.G0
	e9 = EN - 16
	m.G0 = e9
	EO = m.G2
	*(*int64)(unsafe.Add(a, uint32(e9))) = base.I64_extend_i32_u(EO+68)<<32 | base.I64_extend_i32_u(e9+15)
	EP = m.G1
	Fn217(m, EP+3861, e9, EM+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	EI = m.G1
	EJ = m.G0
	e8 = EJ - 16
	m.G0 = e8
	EK = m.G2
	*(*int64)(unsafe.Add(a, uint32(e8))) = base.I64_extend_i32_u(EK+68)<<32 | base.I64_extend_i32_u(e8+15)
	EL = m.G1
	Fn217(m, EL+3861, e8, EI+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	EG = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(EG+491860+base.I32_ctz(m6)<<2)))
	vR = EH
	goto F
cA:
	EC = m.G1
	ED = m.G0
	e7 = ED - 16
	m.G0 = e7
	EE = m.G2
	*(*int64)(unsafe.Add(a, uint32(e7))) = base.I64_extend_i32_u(EE+68)<<32 | base.I64_extend_i32_u(e7+15)
	EF = m.G1
	Fn217(m, EF+3861, e7, EC+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Ey = m.G1
	Ez = m.G0
	e6 = Ez - 16
	m.G0 = e6
	EA = m.G2
	*(*int64)(unsafe.Add(a, uint32(e6))) = base.I64_extend_i32_u(EA+68)<<32 | base.I64_extend_i32_u(e6+15)
	EB = m.G1
	Fn217(m, EB+3861, e6, Ey+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Eu = m.G1
	Ev = m.G0
	e5 = Ev - 16
	m.G0 = e5
	Ew = m.G2
	*(*int64)(unsafe.Add(a, uint32(e5))) = base.I64_extend_i32_u(Ew+68)<<32 | base.I64_extend_i32_u(e5+15)
	Ex = m.G1
	Fn217(m, Ex+3861, e5, Eu+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aE == 0 {
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	nF = aE & 3
	nG = 0
	if uint32(aE) < 4 {
		nK = nG
		nL = nG
		goto cD
	}
	nH = 0
	cW = bJ
	nI = nH
	nJ = nH
cE:
	zF = *(*int32)(unsafe.Add(a, uint32(cW)))
	eu = 1
	zG = *(*int32)(unsafe.Add(a, uint32(cW+28)))
	zH = *(*int32)(unsafe.Add(a, uint32(cW+56)))
	zI = *(*int32)(unsafe.Add(a, uint32(cW+84)))
	hp = nI + base.B2i32(zF == eu) + base.B2i32(zG == eu) + base.B2i32(zH == eu) + base.B2i32(zI == eu)
	hq = nJ + 4
	if aE&-4 != hq {
		cW = cW + 112
		nI = hp
		nJ = hq
		goto cE
	}
	if nF == 0 {
		hs = hp
		goto cF
	}
	nK = hp
	nL = hq
cD:
	hr = bJ + nL*28
	nM = nK
	nN = nF
cG:
	zJ = *(*int32)(unsafe.Add(a, uint32(hr)))
	nO = nM + base.B2i32(zJ == 1)
	nP = nN + -1
	if nP != 0 {
		hr = hr + 28
		nM = nO
		nN = nP
		goto cG
	}
	hs = nO
cF:
	nQ = aE * 28
	if uint32(hs) < 2 {
		goto cH
	}
	if uint32(aE) <= uint32(hs) {
		goto cI
	}
cH:
	Fn3526(m, b+352, l1, bJ)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(b)+360))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+356))
	nR = *(*int32)(unsafe.Add(a, uint32(b)+352))
	switch nR + 3 {
	case 0:
		goto J
	case 1:
		goto cJ
	default:
	}
	zX = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = zX
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = Sk
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+372))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = So
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ht
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hu
	*(*int32)(unsafe.Add(a, uint32(l0))) = nR
	f = b
	goto a
cc:
	G = b + 156
	er = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	he = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	nn = er + he*28
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if y3 == 1 {
		goto cK
	}
	if he == 0 {
		goto l
	}
	Fn3526(m, b+144, l1, er)
	a = m.M
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	y6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hf = y6
	np = er + 28
	hg = y4
	nq = nn
	hh = y5
cL:
	switch hf + 3 {
	case 0:
		goto l
	case 1:
		goto cM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(l0))) = hf
	zo = *(*int32)(unsafe.Add(a, uint32(G)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = zo
	RN = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = RN
	RO = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = RP
	RQ = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = RS
	f = b
	goto a
cb:
	yZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	y1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	y2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn3531(m, l0, l1, yZ, y0, y1, y2)
	a = m.M
	f = b
	goto a
ca:
	m7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dt != 0 {
		goto K
	}
	if m7 == 0 {
		goto K
	}
	if g9 == 1 {
		goto cN
	}
K:
	if m7 == 0 {
		goto cO
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dt == g9 {
		goto cP
	}
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	Fn3535(m, l0, l1, m8, yv, dt, g9)
	a = m.M
	f = b
	goto a
b9:
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(ys+491788+base.I32_ctz(yt)<<2)))
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if yu == 1 {
		goto cz
	}
	vR = m6
	goto F
b7:
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	mo = ef + gL
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if xb == 1 {
		goto cQ
	}
	if gL == 0 {
		goto L
	}
	xc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if xc != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Rv = int64(*(*uint8)(unsafe.Add(a, uint32(ef))))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	xd = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dp != xd {
		goto M
	}
	eg = l1 + 52
	xe = m.G0
	bz = xe - 16
	m.G0 = bz
	gM = 4
	mp = *(*int32)(unsafe.Add(a, uint32(eg)))
	xf = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	mq = mp << 1
	if uint32(gM) < uint32(mq) {
		goto cR
	}
	gN = gM
cS:
	Fn3157(m, bz+gM, mp, xf, gN, 4, 16)
	a = m.M
	xg = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if xg != 1 {
		goto cT
	}
	xh = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	xi = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	Fn257(m, xh, xi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ml = 1
	mm = do + ml
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mm
	w7 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(w7+do<<4))) = 0
	w8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if w8 != ml {
		goto H
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mn = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(w9+mm<<4) <= uint32(mn) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	xa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = xa + 1
	f = b
	goto a
cf:
	gK = mk
	goto cg
ch:
	w6 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(ee))) = gK
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = w6
	m.G0 = by + 16
	goto D
cU:
	bC = mG
	cR = mH
	ds = gT
	gY = gU
cV:
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if xN == 1 {
		goto cW
	}
	if bC == cR {
		goto N
	}
	if gY != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Rx = int64(*(*uint8)(unsafe.Add(a, uint32(bC))))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	xO = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cS != xO {
		goto O
	}
	xP = m.G0
	bD = xP - 16
	m.G0 = bD
	gZ = 4
	mN = *(*int32)(unsafe.Add(a, uint32(aD)))
	xQ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	mO = mN << 1
	if uint32(gZ) < uint32(mO) {
		goto cY
	}
	g0 = gZ
cZ:
	Fn3157(m, bD+gZ, mN, xQ, g0, 4, 16)
	a = m.M
	xR = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if xR != 1 {
		goto c0
	}
	xS = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	xT = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Fn257(m, xS, xT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gT
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(l0))) = gS
	f = b
	goto a
L:
	xA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if xA != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	xB = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dr != xB {
		goto P
	}
	ei = l1 + 52
	xC = m.G0
	bB = xC - 16
	m.G0 = bB
	gW = 4
	mI = *(*int32)(unsafe.Add(a, uint32(ei)))
	xD = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	mJ = mI << 1
	if uint32(gW) < uint32(mJ) {
		goto c2
	}
	gX = gW
c3:
	Fn3157(m, bB+gW, mI, xD, gX, 4, 16)
	a = m.M
	xE = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if xE != 1 {
		goto c4
	}
	xF = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	xG = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	Fn257(m, xF, xG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gU
	if gS != -2 {
		goto c1
	}
	cQ = l1 + 36
	aD = l1 + 52
	goto cU
cQ:
	if gL == 0 {
		goto L
	}
	xo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if xo != 0 {
		goto cw
	}
	mx = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = mx
	my = mo + mx
	Rw = int64(*(*uint8)(unsafe.Add(a, uint32(my))))
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	xp = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dq != xp {
		goto R
	}
	eh = l1 + 52
	xq = m.G0
	bA = xq - 16
	m.G0 = bA
	gP = 4
	mz = *(*int32)(unsafe.Add(a, uint32(eh)))
	xr = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	mA = mz << 1
	if uint32(gP) < uint32(mA) {
		goto c5
	}
	gQ = gP
c6:
	Fn3157(m, bA+gP, mz, xr, gQ, 4, 16)
	a = m.M
	xs = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if xs != 1 {
		goto c7
	}
	xt = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	xu = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Fn257(m, xt, xu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	gO = 1
	mr = dp + gO
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mr
	xk = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ms = xk + dp<<4
	*(*int64)(unsafe.Add(a, uint32(ms)+4)) = Rv * 1103806595072
	*(*int32)(unsafe.Add(a, uint32(ms))) = gO
	xl = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if xl != gO {
		goto c8
	}
	xm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(mt) < uint32(xm+mr<<4) {
		mu = 38
		mv = mt
		goto c9
	}
c8:
	mu = -2
	mv = dp
c9:
	mw = 1
	xn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gS = mu
	mG = ef + mw
	mH = mo
	gT = dp
	gU = xn + mw
	gV = mv
	goto Q
cR:
	gN = mq
	goto cS
cT:
	xj = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(eg))) = gN
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = xj
	m.G0 = bz + 16
	goto M
R:
	gR = 1
	mB = dq + gR
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mB
	xw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	mC = xw + dq<<4
	*(*int64)(unsafe.Add(a, uint32(mC)+4)) = Rw * 1103806595072
	*(*int32)(unsafe.Add(a, uint32(mC))) = gR
	xx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if xx != gR {
		goto da
	}
	xy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(mD) < uint32(xy+mB<<4) {
		mE = 38
		mF = mD
		goto db
	}
da:
	mE = -2
	mF = dq
db:
	xz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gS = mE
	mG = ef
	mH = my
	gT = dq
	gU = xz + 1
	gV = mF
	goto Q
c5:
	gQ = mA
	goto c6
c7:
	xv = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*int32)(unsafe.Add(a, uint32(eh))) = gQ
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = xv
	m.G0 = bA + 16
	goto R
P:
	mK = 1
	mL = dr + mK
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mL
	xI = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(xI+dr<<4))) = 0
	xJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if xJ != mK {
		goto S
	}
	xK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(xK+mL<<4) <= uint32(mM) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	xL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = xL + 1
	f = b
	goto a
c2:
	gX = mJ
	goto c3
c4:
	xH = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(ei))) = gX
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = xH
	m.G0 = bB + 16
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	xM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = xM + 1
	f = b
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
dc:
	yo = m.G1
	yp = m.G0
	en = yp - 16
	m.G0 = en
	yq = m.G2
	*(*int64)(unsafe.Add(a, uint32(en))) = base.I64_extend_i32_u(yq+68)<<32 | base.I64_extend_i32_u(en+15)
	yr = m.G1
	Fn217(m, yr+3861, en, yo+529800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = RD
	RE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = RG
	f = b
	goto a
g:
	yc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	mZ = yc + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = mZ
	if mZ != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	g5 = b + 416
	g6 = *(*int32)(unsafe.Add(a, uint32(cQ)+24))
	if uint32(g6) <= uint32(ds) {
		goto de
	}
	yd = *(*int32)(unsafe.Add(a, uint32(cQ)+52))
	m0 = 4
	ye = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	Q = ye + ds<<(uint(m0)%32)
	yf = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch yf {
	default:
		m4 = m0
	case 2:
		goto df
	case 4, 5:
		goto dg
	case 6:
		goto dh
	case 7:
		goto di
	case 8, 9:
		goto m
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(Q+m4))) = bF
m:
	*(*int32)(unsafe.Add(a, uint32(g5))) = -2
dk:
	ym = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m5 = ym + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = m5
	yn = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if yn != -2 {
		goto dl
	}
	bC = el
	cR = em
	ds = bF
	gY = m5
	goto cV
cW:
	if bC == cR {
		goto N
	}
	if gY != 0 {
		goto dc
	}
	mT = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = mT
	g1 = cR + mT
	Ry = int64(*(*uint8)(unsafe.Add(a, uint32(g1))))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	x2 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cT != x2 {
		goto T
	}
	x3 = m.G0
	bE = x3 - 16
	m.G0 = bE
	g2 = 4
	mU = *(*int32)(unsafe.Add(a, uint32(aD)))
	x4 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	mV = mU << 1
	if uint32(g2) < uint32(mV) {
		goto dm
	}
	g3 = g2
dn:
	Fn3157(m, bE+g2, mU, x4, g3, 4, 16)
	a = m.M
	x5 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if x5 != 1 {
		goto do
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	x7 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Fn257(m, x6, x7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	xY = m.G1
	xZ = m.G0
	ek = xZ - 16
	m.G0 = ek
	x0 = m.G2
	*(*int64)(unsafe.Add(a, uint32(ek))) = base.I64_extend_i32_u(x0+68)<<32 | base.I64_extend_i32_u(ek+15)
	x1 = m.G1
	Fn217(m, x1+3861, ek, xY+529800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ej = 1
	mP = bC + ej
	mQ = cS + ej
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mQ
	xV = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	mR = xV + cS<<4
	*(*int64)(unsafe.Add(a, uint32(mR)+4)) = Rx * 1103806595072
	*(*int32)(unsafe.Add(a, uint32(mR))) = ej
	xW = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if xW != ej {
		bF = cS
		el = mP
		em = cR
		goto g
	}
	xX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(xX+mQ<<4) <= uint32(mS) {
		bF = cS
		el = mP
		em = cR
		goto g
	}
	vY = cS
	vZ = mS
	goto E
cY:
	g0 = mO
	goto cZ
c0:
	xU = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g0
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = xU
	m.G0 = bD + 16
	goto O
T:
	g4 = 1
	mW = cT + g4
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mW
	x9 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	mX = x9 + cT<<4
	*(*int64)(unsafe.Add(a, uint32(mX)+4)) = Ry * 1103806595072
	*(*int32)(unsafe.Add(a, uint32(mX))) = g4
	ya = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ya != g4 {
		bF = cT
		el = bC
		em = g1
		goto g
	}
	yb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mY = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(mY) < uint32(yb+mW<<4) {
		vY = cT
		vZ = mY
		goto E
	}
	bF = cT
	el = bC
	em = g1
	goto g
dm:
	g3 = mV
	goto dn
do:
	x8 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g3
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = x8
	m.G0 = bE + 16
	goto T
dg:
	m4 = 12
	goto dj
U:
	m2 = yd + 4
	*(*int32)(unsafe.Add(a, uint32(cQ)+52)) = m2
	yl = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if yl == 0 {
		goto m
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	if uint32(m2+g6<<4) <= uint32(m3) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = m3
	*(*int32)(unsafe.Add(a, uint32(g5))) = 38
	goto dk
di:
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	yj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if g8 != yj {
		goto dp
	}
	Fn3179(m, Q+4)
	a = m.M
dp:
	yk = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(yk+g8<<2))) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = g8 + 1
	goto U
dh:
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	yh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if g7 != yh {
		goto dq
	}
	Fn3179(m, Q+4)
	a = m.M
dq:
	yi = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(yi+g7<<2))) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = g7 + 1
	goto U
df:
	m1 = m.G1
	Fn217(m, m1+208293, 73, m1+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	yg = m.G1
	Fn234(m, ds, g6, yg+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	goto dd
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = m8
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l1
	Fn3527(m, l0, l1, b+416)
	a = m.M
	f = b
	goto a
cO:
	yX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	Fn3300(m, l0, l1, yX, yY, dt)
	a = m.M
	f = b
	goto a
cN:
	m9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	yw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if yx != 0 {
		goto dr
	}
	if m9 != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	du = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	yy = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if du != yy {
		goto V
	}
	eo = l1 + 52
	yz = m.G0
	bG = yz - 16
	m.G0 = bG
	ha = 4
	na = *(*int32)(unsafe.Add(a, uint32(eo)))
	yA = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	nb = na << 1
	if uint32(ha) < uint32(nb) {
		goto dt
	}
	hb = ha
du:
	Fn3157(m, bG+ha, na, yA, hb, 4, 16)
	a = m.M
	yB = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if yB != 1 {
		goto dv
	}
	yC = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	yD = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Fn257(m, yC, yD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	yW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = yW + 1
	f = b
	goto a
dr:
	if m9 != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	yM = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dv != yM {
		goto X
	}
	eq = l1 + 52
	yN = m.G0
	bH = yN - 16
	m.G0 = bH
	hc = 4
	ng = *(*int32)(unsafe.Add(a, uint32(eq)))
	yO = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	nh = ng << 1
	if uint32(hc) < uint32(nh) {
		goto dw
	}
	hd = hc
dx:
	Fn3157(m, bH+hc, ng, yO, hd, 4, 16)
	a = m.M
	yP = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if yP != 1 {
		goto dy
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	yR = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	Fn257(m, yQ, yR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	yI = m.G1
	yJ = m.G0
	ep = yJ - 16
	m.G0 = ep
	yK = m.G2
	*(*int64)(unsafe.Add(a, uint32(ep))) = base.I64_extend_i32_u(yK+68)<<32 | base.I64_extend_i32_u(ep+15)
	yL = m.G1
	Fn217(m, yL+3861, ep, yI+529656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	nc = 1
	nd = du + nc
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = nd
	yF = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ne = yF + du<<4
	*(*int64)(unsafe.Add(a, uint32(ne)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(ne))) = 7
	yG = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if yG != nc {
		ax = du
		goto f
	}
	yH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nf = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(nf) < uint32(yH+nd<<4) {
		nm = nf
		goto W
	}
	ax = du
	goto f
dt:
	hb = nb
	goto du
dv:
	yE = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(eo))) = hb
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = yE
	m.G0 = bG + 16
	goto V
X:
	ni = 1
	nj = dv + ni
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = nj
	yT = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	nk = yT + dv<<4
	*(*int64)(unsafe.Add(a, uint32(nk)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(nk))) = 6
	yU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if yU != ni {
		ax = dv
		goto f
	}
	yV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nl = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(yV+nj<<4) <= uint32(nl) {
		ax = dv
		goto f
	}
	nm = nl
	goto W
dw:
	hd = nh
	goto dx
dy:
	yS = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(eq))) = hd
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = yS
	m.G0 = bH + 16
	goto X
cM:
	cU = l1 + 36
	H = b + 428
	cV = np
	dx = hg
	dy = nq
dz:
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if zp == 1 {
		goto dA
	}
	if cV == dy {
		goto Y
	}
	Fn3526(m, b+416, l1, cV)
	a = m.M
	RT = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b))) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = RU
	RV = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = RY
	zq = *(*int32)(unsafe.Add(a, uint32(H)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zq
	nx = cV + 28
	ny = dy
dB:
	nz = *(*int32)(unsafe.Add(a, uint32(b)+424))
	et = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if hk == -2 {
		goto dC
	}
	if hk != -3 {
		goto dD
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
l:
	zb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zb != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	zc = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dw != zc {
		goto Z
	}
	es = l1 + 52
	zd = m.G0
	bI = zd - 16
	m.G0 = bI
	hi = 4
	nr = *(*int32)(unsafe.Add(a, uint32(es)))
	ze = *(*int32)(unsafe.Add(a, uint32(es)+4))
	ns = nr << 1
	if uint32(hi) < uint32(ns) {
		goto dE
	}
	hj = hi
dF:
	Fn3157(m, bI+hi, nr, ze, hj, 4, 16)
	a = m.M
	zf = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if zf != 1 {
		goto dG
	}
	zg = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	zh = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	Fn257(m, zg, zh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	if he == 0 {
		goto l
	}
	no = nn + -28
	Fn3526(m, b+416, l1, no)
	a = m.M
	RH = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(G))) = RH
	RI = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = RI
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = RK
	RL = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = RM
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = y7
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	za = *(*int32)(unsafe.Add(a, uint32(b)+416))
	hf = za
	np = er
	hg = y8
	nq = no
	hh = y9
	goto cL
Z:
	nt = 1
	nu = dw + nt
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = nu
	zj = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(zj+dw<<4))) = 0
	zk = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if zk != nt {
		goto aa
	}
	zl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nv = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(zl+nu<<4) <= uint32(nv) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	zm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zm + 1
	f = b
	goto a
dE:
	hj = ns
	goto dF
dG:
	zi = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	*(*int32)(unsafe.Add(a, uint32(es))) = hj
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = zi
	m.G0 = bI + 16
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	zn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zn + 1
	f = b
	goto a
dC:
	zt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zt != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	hl = b + 416
	hm = *(*int32)(unsafe.Add(a, uint32(cU)+24))
	if uint32(hm) <= uint32(dx) {
		goto dH
	}
	zu = *(*int32)(unsafe.Add(a, uint32(cU)+52))
	nA = 4
	zv = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	R = zv + dx<<(uint(nA)%32)
	zw = *(*int32)(unsafe.Add(a, uint32(R)))
	switch zw {
	default:
		nE = nA
	case 2:
		goto dI
	case 4, 5:
		goto dJ
	case 6:
		goto dK
	case 7:
		goto dL
	case 8, 9:
		goto n
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(R+nE))) = et
n:
	*(*int32)(unsafe.Add(a, uint32(hl))) = -2
dN:
	zD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zD + 1
	zE = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if zE == -2 {
		goto dO
	}
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Se
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Sg
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Si
	f = b
	goto a
dD:
	zs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = zs
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = R7
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Sa
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nz
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(l0))) = hk
	f = b
	goto a
dA:
	if cV == dy {
		goto Y
	}
	nw = dy + -28
	Fn3526(m, b+416, l1, nw)
	a = m.M
	RZ = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b))) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R0
	R1 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R4
	zr = *(*int32)(unsafe.Add(a, uint32(H)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zr
	nx = cV
	ny = nw
	goto dB
dJ:
	nE = 12
	goto dM
ab:
	nC = zu + 4
	*(*int32)(unsafe.Add(a, uint32(cU)+52)) = nC
	zC = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if zC == 0 {
		goto n
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if uint32(nC+hm<<4) <= uint32(nD) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(hl)+4)) = nD
	*(*int32)(unsafe.Add(a, uint32(hl))) = 38
	goto dN
dL:
	ho = *(*int32)(unsafe.Add(a, uint32(R)+12))
	zA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ho != zA {
		goto dP
	}
	Fn3179(m, R+4)
	a = m.M
dP:
	zB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(zB+ho<<2))) = et
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ho + 1
	goto ab
dK:
	hn = *(*int32)(unsafe.Add(a, uint32(R)+12))
	zy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if hn != zy {
		goto dQ
	}
	Fn3179(m, R+4)
	a = m.M
dQ:
	zz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(zz+hn<<2))) = et
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = hn + 1
	goto ab
dI:
	nB = m.G1
	Fn217(m, nB+208293, 73, nB+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	zx = m.G1
	Fn234(m, dx, hm, zx+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	cV = nx
	dx = nz
	dy = ny
	goto dz
dR:
	Eq = m.G1
	Er = m.G0
	e4 = Er - 16
	m.G0 = e4
	Es = m.G2
	*(*int64)(unsafe.Add(a, uint32(e4))) = base.I64_extend_i32_u(Es+68)<<32 | base.I64_extend_i32_u(e4+15)
	Et = m.G1
	Fn217(m, Et+3861, e4, Eq+529736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Em = m.G1
	En = m.G0
	e3 = En - 16
	m.G0 = e3
	Eo = m.G2
	*(*int64)(unsafe.Add(a, uint32(e3))) = base.I64_extend_i32_u(Eo+68)<<32 | base.I64_extend_i32_u(e3+15)
	Ep = m.G1
	Fn217(m, Ep+3861, e3, Em+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	Ei = m.G1
	Ej = m.G0
	e2 = Ej - 16
	m.G0 = e2
	Ek = m.G2
	*(*int64)(unsafe.Add(a, uint32(e2))) = base.I64_extend_i32_u(Ek+68)<<32 | base.I64_extend_i32_u(e2+15)
	El = m.G1
	Fn217(m, El+3861, e2, Ei+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	hD = 1
	bP = m.Env.Malloc(m, int32(24))
	a = m.M
	AL = base.B2i32(oh == hD)
	if oh == hD {
		goto dU
	}
	if bP != 0 {
		oi = 0
		goto ac
	}
	Fn2746(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	if aE == 1 {
		goto ad
	}
	Fn3526(m, b+416, l1, bJ+28)
	a = m.M
	nX = *(*int32)(unsafe.Add(a, uint32(b)+424))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+420))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	switch nZ + 3 {
	case 0:
		goto ad
	case 1:
		goto dV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nY
	*(*int32)(unsafe.Add(a, uint32(l0))) = nZ
	bL = b + 428
	zY = *(*int32)(unsafe.Add(a, uint32(bL)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = zY
	Sp = *(*int64)(unsafe.Add(a, uint32(bL)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(bL)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(bL)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = St
	Su = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Su
	f = b
	goto a
J:
	zK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zK != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	zL = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dz != zL {
		goto ae
	}
	ev = l1 + 52
	zM = m.G0
	bK = zM - 16
	m.G0 = bK
	hv = 4
	nS = *(*int32)(unsafe.Add(a, uint32(ev)))
	zN = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	nT = nS << 1
	if uint32(hv) < uint32(nT) {
		goto dW
	}
	hw = hv
dX:
	Fn3157(m, bK+hv, nS, zN, hw, 4, 16)
	a = m.M
	zO = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if zO != 1 {
		goto dY
	}
	zP = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	zQ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	Fn257(m, zP, zQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	nU = 1
	nV = dz + nU
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = nV
	zS = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(zS+dz<<4))) = 8
	zT = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if zT != nU {
		goto af
	}
	zU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(zU+nV<<4) <= uint32(nW) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	zV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zV + 1
	f = b
	goto a
dW:
	hw = nT
	goto dX
dY:
	zR = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(ev))) = hw
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = zR
	m.G0 = bK + 16
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	zW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zW + 1
	f = b
	goto a
dV:
	zZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zZ != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	z0 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aF != z0 {
		goto ag
	}
	ew = l1 + 52
	z1 = m.G0
	bM = z1 - 16
	m.G0 = bM
	hx = 4
	n0 = *(*int32)(unsafe.Add(a, uint32(ew)))
	z2 = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	n1 = n0 << 1
	if uint32(hx) < uint32(n1) {
		goto dZ
	}
	hy = hx
d0:
	Fn3157(m, bM+hx, n0, z2, hy, 4, 16)
	a = m.M
	z3 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if z3 != 1 {
		goto d1
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	z5 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	Fn257(m, z4, z5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ht
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hu
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
ag:
	n2 = 1
	aG = aF + n2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aG
	z7 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	n3 = z7 + aF<<4
	*(*int64)(unsafe.Add(a, uint32(n3)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(n3))) = 6
	n4 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if n4 != n2 {
		goto ah
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(z8+aG<<4) <= uint32(n5) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	z9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = z9 + 1
	f = b
	goto a
dZ:
	hy = n1
	goto d0
d1:
	z6 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hy
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = z6
	m.G0 = bM + 16
	goto ag
ah:
	Aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n6 = Aa + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = n6
	if n6 != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Ab = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aG != Ab {
		n9 = n4
		goto ai
	}
	ex = l1 + 52
	Ac = m.G0
	bN = Ac - 16
	m.G0 = bN
	hz = 4
	n7 = *(*int32)(unsafe.Add(a, uint32(ex)))
	Ad = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	n8 = n7 << 1
	if uint32(hz) < uint32(n8) {
		goto d2
	}
	hA = hz
d3:
	Fn3157(m, bN+hz, n7, Ad, hA, 4, 16)
	a = m.M
	Ae = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if Ae != 1 {
		goto d4
	}
	Af = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	Ag = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Fn257(m, Af, Ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	oa = aF + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = oa
	Aj = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(Aj+aG<<4))) = 0
	if n9 == 0 {
		goto aj
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ob = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Ak+oa<<4) <= uint32(ob) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ob
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Al + 1
	f = b
	goto a
d5:
	Ai = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	n9 = Ai
	goto ai
d2:
	hA = n8
	goto d3
d4:
	Ah = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(ex))) = hA
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = Ah
	m.G0 = bN + 16
	goto d5
aj:
	Am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	oc = Am + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = oc
	if oc != 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+288, l1+36, aF, hu)
	a = m.M
	An = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = An + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if Ap == -2 {
		goto d7
	}
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Sv
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Sy
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = SA
	SB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SC
	f = b
	goto a
d6:
	Ao = m.G1
	Fn765(m, Ao+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	Aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Aq != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+288, l1+36, ht, aG)
	a = m.M
	Ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Ar + 1
	At = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if At == -2 {
		goto d9
	}
	SD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = SE
	SF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = SH
	SI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = SI
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SK
	f = b
	goto a
d8:
	As = m.G1
	Fn765(m, As+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	Au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Au != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+288, l1+36, aF, nY)
	a = m.M
	Av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Av + 1
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if Ax == -2 {
		goto eb
	}
	SL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = SL
	SM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = SP
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = SQ
	SR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = SR
	SS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SS
	f = b
	goto a
ea:
	Aw = m.G1
	Fn765(m, Aw+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	Ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Ay != 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+288, l1+36, nX, aG)
	a = m.M
	Az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Az + 1
	AB = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if AB == -2 {
		goto ed
	}
	ST = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = SW
	SX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = SX
	SY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S0
	f = b
	goto a
ec:
	AA = m.G1
	Fn765(m, AA+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	if aE == 2 {
		goto o
	}
	bO = b + 236
	hB = bJ + 56
	od = nQ + -56
ee:
	Fn3526(m, b+224, l1, hB)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hC == -3 {
		goto o
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+232))
	of = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if hC == -2 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oe
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = of
	*(*int32)(unsafe.Add(a, uint32(l0))) = hC
	AC = *(*int32)(unsafe.Add(a, uint32(bO)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = AC
	S1 = *(*int64)(unsafe.Add(a, uint32(bO)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = S1
	S2 = *(*int64)(unsafe.Add(a, uint32(bO)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = S2
	S3 = *(*int64)(unsafe.Add(a, uint32(bO)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = S3
	S4 = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = S6
	f = b
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
ef:
	AD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if AD != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+288, l1+36, aF, of)
	a = m.M
	AE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = AE + 1
	AG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if AG == -2 {
		goto eh
	}
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = S9
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Td
	Te = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Te
	f = b
	goto a
eg:
	AF = m.G1
	Fn765(m, AF+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	AH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if AH != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+288, l1+36, oe, aG)
	a = m.M
	AI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = AI + 1
	AK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if AK == -2 {
		goto ej
	}
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Th
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Tj
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Tl
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Tm
	f = b
	goto a
ei:
	AJ = m.G1
	Fn765(m, AJ+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	og = od + -28
	if og != 0 {
		hB = hB + 28
		od = og
		goto ee
	}
	goto o
ek:
	Fn2746(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(bP)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bP))) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(oi)
	hE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hE
	dA = bJ
	oj = hE
	ok = bP
	ol = AL
el:
	AM = *(*int32)(unsafe.Add(a, uint32(dA)))
	if AM != 1 {
		goto cn
	}
	om = dA + 28
	on = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	dB = 0
	dC = on + AN
	dD = on
	hF = oj
	hG = ok
	hI = ol
	aH = dB
	cX = dC
	bQ = dD
	I = hF
	S = hG
	hH = hI
ak:
	if hH&1 != 0 {
		goto em
	}
	if bQ == cX {
		goto al
	}
	pp = bQ
	ir = cX
	is = bQ + 1
en:
	if uint32(I) <= uint32(aH) {
		goto eo
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(pp))))
	pq = aH * 24
	dL = S + pq
	pr = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if pr != 0 {
		goto ep
	}
	DD = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	it = 0
	ps = DD
eq:
	DF = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	eW = DF + it<<3
	pt = ps - it
	switch pt {
	case 0:
		goto er
	case 1:
		goto es
	default:
	}
	pv = eV & 255
	iu = pt
	iv = 0
et:
	pw = int32(uint32(iu) >> 1)
	px = pw + iv
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(eW+px<<3+4))))
	if uint32(pv) < uint32(DG) {
		goto eu
	}
	eX = px
ev:
	py = iu - pw
	if 1 < uint32(py) {
		iu = py
		iv = eX
		goto et
	}
	pz = eW + eX<<3
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(pz+4))))
	if pA == pv {
		pN = pz
		goto am
	}
	pB = pA
	pC = eX
ew:
	pE = pC + base.B2i32(uint32(pB) < uint32(eV&255))
ex:
	DL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I != DL {
		eZ = S
		goto an
	}
	eY = b + 52
	DM = m.G0
	b8 = DM - 16
	m.G0 = b8
	iw = 4
	pF = *(*int32)(unsafe.Add(a, uint32(eY)))
	DN = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	pG = pF << 1
	if uint32(iw) < uint32(pG) {
		goto ey
	}
	ix = iw
ez:
	Fn3157(m, b8+iw, pF, DN, ix, 4, 24)
	a = m.M
	DO = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if DO != 1 {
		goto eA
	}
	DP = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	DQ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	Fn257(m, DP, DQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	if bP == 0 {
		goto ek
	}
	oi = hD
	goto ac
eB:
	Ee = m.G1
	Ef = m.G0
	pO = 32
	aR = Ef - pO
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = c6
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = dM
	Eg = m.G2
	wh = base.I64_extend_i32_u(Eg+pO) << 32
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = wh | base.I64_extend_i32_u(aR+12)
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = wh | base.I64_extend_i32_u(aR+8)
	Eh = m.G1
	Fn217(m, Eh+33071, aR+16, Ee+528312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	goto eB
ao:
	if om != bJ+nQ {
		dA = om
		oj = I
		ok = S
		ol = hH
		goto el
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if A2 != 0 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A3 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cY != A3 {
		goto ap
	}
	eB = l1 + 52
	A4 = m.G0
	bT = A4 - 16
	m.G0 = bT
	hL = 4
	ow = *(*int32)(unsafe.Add(a, uint32(eB)))
	A5 = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	ox = ow << 1
	if uint32(hL) < uint32(ox) {
		goto eE
	}
	hM = hL
eF:
	Fn3157(m, bT+hL, ow, A5, hM, 4, 16)
	a = m.M
	A6 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if A6 != 1 {
		goto eG
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	A8 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	Fn257(m, A7, A8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	AU = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if ez != AU {
		goto ar
	}
	eA = bR + 12
	AV = m.G0
	bS = AV - 16
	m.G0 = bS
	hJ = 4
	ot = *(*int32)(unsafe.Add(a, uint32(eA)))
	AW = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	ou = ot << 1
	if uint32(hJ) < uint32(ou) {
		goto eH
	}
	hK = hJ
eI:
	Fn3157(m, bS+hJ, ot, AW, hK, 4, 8)
	a = m.M
	AX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if AX != 1 {
		goto eJ
	}
	AY = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	AZ = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	Fn257(m, AY, AZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	or = 0
	ez = or
	os = or
	goto aq
eK:
	oq = cX + -1
	pp = oq
	ir = oq
	is = bQ
	goto en
al:
	if uint32(I) <= uint32(aH) {
		goto eL
	}
	bR = S + aH*24
	ey = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	oo = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if oo == 0 {
		goto eM
	}
	if ey != 0 {
		goto eN
	}
	goto as
em:
	if bQ != cX {
		goto eK
	}
	goto al
eL:
	AQ = m.G1
	AR = m.G0
	op = 32
	aI = AR - op
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	AS = m.G2
	v0 = base.I64_extend_i32_u(AS+op) << 32
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = v0 | base.I64_extend_i32_u(aI+8)
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = v0 | base.I64_extend_i32_u(aI+12)
	AT = m.G1
	Fn217(m, AT+1375, aI+16, AQ+528328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	AO = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	AP = *(*int32)(unsafe.Add(a, uint32(AO+ey<<3+-4)))
	ez = ey
	os = AP
	goto aq
eM:
	if ey == 0 {
		goto as
	}
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = ez + 1
	A1 = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	ov = A1 + ez<<3
	*(*int32)(unsafe.Add(a, uint32(ov)+4)) = oo
	*(*int32)(unsafe.Add(a, uint32(ov))) = os
	goto ao
eH:
	hK = ou
	goto eI
eJ:
	A0 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(eA))) = hK
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = A0
	m.G0 = bS + 16
	goto ar
p:
	c4 = S
	pn = I
eO:
	Dx = *(*int32)(unsafe.Add(a, uint32(c4)))
	if Dx == 0 {
		goto eP
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	m.Env.Free(m, Dy)
	a = m.M
eP:
	Dz = *(*int32)(unsafe.Add(a, uint32(c4+12)))
	if Dz == 0 {
		goto eQ
	}
	DA = *(*int32)(unsafe.Add(a, uint32(c4+16)))
	m.Env.Free(m, DA)
	a = m.M
eQ:
	po = pn + -1
	if po != 0 {
		c4 = c4 + 24
		pn = po
		goto eO
	}
	DB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if DB == 0 {
		goto eR
	}
	m.Env.Free(m, S)
	a = m.M
eR:
	DC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = DC + 1
	f = b
	goto a
eD:
	Dt = m.G1
	Du = m.G0
	eU = Du - 16
	m.G0 = eU
	Dv = m.G2
	*(*int64)(unsafe.Add(a, uint32(eU))) = base.I64_extend_i32_u(Dv+68)<<32 | base.I64_extend_i32_u(eU+15)
	Dw = m.G1
	Fn217(m, Dw+3861, eU, Dt+529464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	oy = 1
	oz = cY + oy
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = oz
	Ba = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(Ba+cY<<4))) = 0
	Bb = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Bb != oy {
		goto at
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oA = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Bc+oz<<4) <= uint32(oA) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto p
eE:
	hM = ox
	goto eF
eG:
	A9 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(eB))) = hM
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = A9
	m.G0 = bT + 16
	goto ap
at:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 17179869184
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	oB = *(*int32)(unsafe.Add(a, uint32(S)+20))
	oC = oB << 3
	oD = cZ + oC
	y = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if oB != 0 {
		goto eS
	}
	dE = eC
	hO = cZ
	hP = 0
	hQ = y
	hR = y
au:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = oD
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hO
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dE
	oF = dE + hR<<3
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oF
	eD = b + 440
	T = l1 + 52
	aK = b + 428
	dF = dE
	oG = oF
	ae = 0
	aL = 4
eT:
	if dF == oG {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF + 8
	hS = *(*int32)(unsafe.Add(a, uint32(dF)))
	if uint32(I) <= uint32(hS) {
		goto eV
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+4)))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+428))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	dG = S + hS*24
	Bd = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if Bd == 0 {
		goto eW
	}
	if c0 != oH {
		goto av
	}
	Be = m.G0
	bW = Be - 16
	m.G0 = bW
	hT = 4
	oI = *(*int32)(unsafe.Add(a, uint32(aK)))
	Bf = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	oJ = oI << 1
	if uint32(hT) < uint32(oJ) {
		goto eX
	}
	hU = hT
eY:
	Fn3157(m, bW+hT, oI, Bf, hU, 4, 8)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if Bg != 1 {
		goto eZ
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	Bi = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	Fn257(m, Bh, Bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	Dk = m.G1
	eT = Dk + 528824
	Dl = m.G0
	o = Dl - 32
	m.G0 = o
	if uint32(y) < uint32(bU) {
		goto e1
	}
	if uint32(y) < uint32(y) {
		goto e2
	}
	Dm = m.G2
	gE = base.I64_extend_i32_u(Dm+32) << 32
	if uint32(bU) <= uint32(y) {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gE | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gE | base.I64_extend_i32_u(o+8)
	Dn = m.G1
	Fn217(m, Dn+1206, o+16, eT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Db = m.G1
	eS = Db + 533356
	Dc = m.G0
	n = Dc - 32
	m.G0 = n
	if uint32(y) < uint32(bV) {
		goto e4
	}
	if uint32(y) < uint32(aJ) {
		goto e5
	}
	Dd = m.G2
	gD = base.I64_extend_i32_u(Dd+32) << 32
	if uint32(bV) <= uint32(aJ) {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gD | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gD | base.I64_extend_i32_u(n+8)
	De = m.G1
	Fn217(m, De+1206, n+16, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	bU = *(*int32)(unsafe.Add(a, uint32(oD+-4)))
	if uint32(y) < uint32(bU) {
		goto e0
	}
	hN = y - bU
	oE = eC + bU<<3
	if oC == 0 {
		dE = oE
		hO = cZ
		hP = 0
		hQ = hN
		hR = hN
		goto au
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if uint32(aJ) < uint32(bV) {
		goto aw
	}
	if uint32(y) < uint32(aJ) {
		goto aw
	}
	dE = eC + bV<<3
	hO = cZ + 8
	hP = oE
	hQ = hN
	hR = aJ - bV
	goto au
h:
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Da = *(*int32)(unsafe.Add(a, uint32(b)+464))
	dF = Da
	oG = C9
	ae = eQ
	aL = eR
	goto eT
ax:
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if eO != C1 {
		goto ay
	}
	eP = b + 416
	C2 = m.G0
	b7 = C2 - 16
	m.G0 = b7
	ip = 4
	pk = *(*int32)(unsafe.Add(a, uint32(eP)))
	C3 = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	pl = pk << 1
	if uint32(ip) < uint32(pl) {
		goto e7
	}
	iq = ip
e8:
	pm = 4
	Fn3157(m, b7+ip, pk, C3, iq, pm, pm)
	a = m.M
	C4 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if C4 != 1 {
		goto e9
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	C6 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	Fn257(m, C5, C6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	CU = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if CU == 0 {
		goto fa
	}
	CV = *(*int32)(unsafe.Add(a, uint32(b)+432))
	m.Env.Free(m, CV)
	a = m.M
fa:
	if dK == 0 {
		goto fb
	}
	c3 = aL
	ph = dK
fc:
	CW = *(*int32)(unsafe.Add(a, uint32(c3)))
	if CW == 0 {
		goto fd
	}
	CX = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	m.Env.Free(m, CX)
	a = m.M
fd:
	CY = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	if CY == 0 {
		goto fe
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(c3+16)))
	m.Env.Free(m, CZ)
	a = m.M
fe:
	pi = ph + -1
	if pi != 0 {
		c3 = c3 + 56
		ph = pi
		goto fc
	}
fb:
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if C0 == 0 {
		goto p
	}
	m.Env.Free(m, aL)
	a = m.M
	goto p
az:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if eM == Cs {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eM + 8
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	aO = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if uint32(aO) < uint32(b5) {
		goto aA
	}
	if uint32(c2) < uint32(aO) {
		goto aA
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+440))
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eO = Cu
	io = Ct + b5<<3
	pj = aO - b5
	goto ax
j:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+424))
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ie != Ck {
		goto aB
	}
	eL = b + 416
	Cl = m.G0
	b4 = Cl - 16
	m.G0 = b4
	ig = 4
	o6 = *(*int32)(unsafe.Add(a, uint32(eL)))
	Cm = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	o7 = o6 << 1
	if uint32(ig) < uint32(o7) {
		goto fg
	}
	ih = ig
fh:
	o8 = 4
	Fn3157(m, b4+ig, o6, Cm, ih, o8, o8)
	a = m.M
	Cn = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if Cn != 1 {
		goto fi
	}
	Co = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	Cp = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	Fn257(m, Co, Cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Ci == 0 {
		dK = ae
		goto i
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+420))
	m.Env.Free(m, Cj)
	a = m.M
	dK = ae
	goto i
fj:
	B7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = B7 + h7<<3
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = 17179869184
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	B8 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dI != B8 {
		goto aD
	}
	B9 = m.G0
	b3 = B9 - 16
	m.G0 = b3
	ib = 4
	o0 = *(*int32)(unsafe.Add(a, uint32(T)))
	Ca = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o1 = o0 << 1
	if uint32(ib) < uint32(o1) {
		goto fk
	}
	ic = ib
fl:
	Fn3157(m, b3+ib, o0, Ca, ic, 4, 16)
	a = m.M
	Cb = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if Cb != 1 {
		goto fm
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	Cd = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	Fn257(m, Cc, Cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	BW = *(*int32)(unsafe.Add(a, uint32(b)+432))
	Tu = *(*int64)(unsafe.Add(a, uint32(BW)))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	BX = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dH != BX {
		goto aE
	}
	BY = m.G0
	b2 = BY - 16
	m.G0 = b2
	h8 = 4
	oV = *(*int32)(unsafe.Add(a, uint32(T)))
	BZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	oW = oV << 1
	if uint32(h8) < uint32(oW) {
		goto fo
	}
	h9 = h8
fp:
	Fn3157(m, b2+h8, oV, BZ, h9, 4, 16)
	a = m.M
	B0 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if B0 != 1 {
		goto fq
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	B2 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	Fn257(m, B1, B2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	BN = m.G1
	eJ = BN + 533356
	BO = m.G0
	k = BO - 32
	m.G0 = k
	if uint32(z) < uint32(b0) {
		goto fr
	}
	if uint32(z) < uint32(aM) {
		goto fs
	}
	BP = m.G2
	gB = base.I64_extend_i32_u(BP+32) << 32
	if uint32(b0) <= uint32(aM) {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gB | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gB | base.I64_extend_i32_u(k+8)
	BQ = m.G1
	Fn217(m, BQ+1206, k+16, eJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	BE = m.G1
	eI = BE + 528824
	BF = m.G0
	j = BF - 32
	m.G0 = j
	if uint32(z) < uint32(bZ) {
		goto fv
	}
	if uint32(z) < uint32(z) {
		goto fw
	}
	BG = m.G2
	gA = base.I64_extend_i32_u(BG+32) << 32
	if uint32(bZ) <= uint32(z) {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gA | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gA | base.I64_extend_i32_u(j+8)
	BH = m.G1
	Fn217(m, BH+1206, j+16, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	BA = m.G1
	BB = m.G0
	oU = 32
	aN = BB - oU
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = hS
	BC = m.G2
	v1 = base.I64_extend_i32_u(BC+oU) << 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = v1 | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = v1 | base.I64_extend_i32_u(aN+12)
	BD = m.G1
	Fn217(m, BD+1375, aN+16, BA+528344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	switch h7 {
	case 0:
		goto az
	case 1:
		goto fn
	default:
		goto fj
	}
eW:
	if c0 != oH {
		goto aG
	}
	Bt = m.G0
	b1 = Bt - 16
	m.G0 = b1
	h4 = 4
	oS = *(*int32)(unsafe.Add(a, uint32(aK)))
	Bu = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	oT = oS << 1
	if uint32(h4) < uint32(oT) {
		goto fy
	}
	h5 = h4
fz:
	Fn3157(m, b1+h4, oS, Bu, h5, 4, 8)
	a = m.M
	Bv = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if Bv != 1 {
		goto fA
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	Bx = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	Fn257(m, Bw, Bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+432))
	hV = Bk + c0<<3
	*(*uint8)(unsafe.Add(a, uint32(hV)+5)) = uint8(eE)
	*(*uint8)(unsafe.Add(a, uint32(hV)+4)) = uint8(eE)
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = c0 + 1
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ae != Bl {
		hY = aL
		goto aH
	}
	eF = b + 208
	Bm = m.G0
	bX = Bm - 16
	m.G0 = bX
	hW = 4
	oK = *(*int32)(unsafe.Add(a, uint32(eF)))
	Bn = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	oL = oK << 1
	if uint32(hW) < uint32(oL) {
		goto fB
	}
	hX = hW
fC:
	Fn3157(m, bX+hW, oK, Bn, hX, 4, 56)
	a = m.M
	Bo = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if Bo != 1 {
		goto fD
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	Bq = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	Fn257(m, Bp, Bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	goto av
eX:
	hU = oJ
	goto eY
eZ:
	Bj = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = hU
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = Bj
	m.G0 = bW + 16
	goto fE
aH:
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	To = *(*int64)(unsafe.Add(a, uint32(b)+432))
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+456))
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+464))
	bY = hY + ae*56
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(bY))) = Tt
	*(*int64)(unsafe.Add(a, uint32(bY)+48)) = Ts
	*(*int64)(unsafe.Add(a, uint32(bY)+40)) = Tr
	*(*int64)(unsafe.Add(a, uint32(bY)+32)) = Tq
	*(*int64)(unsafe.Add(a, uint32(bY)+24)) = Tp
	*(*int64)(unsafe.Add(a, uint32(bY)+16)) = To
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = Tn
	oM = ae + 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = oM
	c1 = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	oN = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	oO = oN << 3
	oP = c1 + oO
	z = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	oQ = 0
	if oN != 0 {
		goto fF
	}
	h0 = c1
	eH = eG
	h1 = z
	h2 = z
	h3 = oQ
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eH + h2<<3
	eQ = oM
	eR = hY
	goto h
fG:
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hY = Bs
	goto aH
fB:
	hX = oL
	goto fC
fD:
	Br = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	*(*int32)(unsafe.Add(a, uint32(eF))) = hX
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = Br
	m.G0 = bX + 16
	goto fG
fF:
	bZ = *(*int32)(unsafe.Add(a, uint32(oP+-4)))
	if uint32(z) < uint32(bZ) {
		goto fu
	}
	hZ = z - bZ
	oR = eG + bZ<<3
	if oO == 0 {
		h0 = c1
		eH = oR
		h1 = hZ
		h2 = hZ
		h3 = oQ
		goto aI
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(aM) < uint32(b0) {
		goto aF
	}
	if uint32(z) < uint32(aM) {
		goto aF
	}
	h0 = c1 + 8
	eH = eG + b0<<3
	h1 = hZ
	h2 = aM - b0
	h3 = oR
	goto aI
aG:
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+432))
	h6 = Bz + c0<<3
	*(*uint8)(unsafe.Add(a, uint32(h6)+5)) = uint8(eE)
	*(*uint8)(unsafe.Add(a, uint32(h6)+4)) = uint8(eE)
	*(*int32)(unsafe.Add(a, uint32(h6))) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = c0 + 1
	eQ = ae
	eR = aL
	goto h
fy:
	h5 = oT
	goto fz
fA:
	By = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = h5
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = By
	m.G0 = b1 + 16
	goto aG
fx:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gA | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gA | base.I64_extend_i32_u(j+8)
	BM = m.G1
	Fn217(m, BM+1881, j+16, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	BK = m.G2
	v3 = base.I64_extend_i32_u(BK+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v3 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = v3 | base.I64_extend_i32_u(j+8)
	BL = m.G1
	Fn217(m, BL+1881, j+16, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	BI = m.G2
	v2 = base.I64_extend_i32_u(BI+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v2 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = v2 | base.I64_extend_i32_u(j+8)
	BJ = m.G1
	Fn217(m, BJ+1824, j+16, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gB | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gB | base.I64_extend_i32_u(k+8)
	BV = m.G1
	Fn217(m, BV+1881, k+16, eJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	BT = m.G2
	v5 = base.I64_extend_i32_u(BT+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = v5 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = v5 | base.I64_extend_i32_u(k+8)
	BU = m.G1
	Fn217(m, BU+1881, k+16, eJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	BR = m.G2
	v4 = base.I64_extend_i32_u(BR+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = v4 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = v4 | base.I64_extend_i32_u(k+8)
	BS = m.G1
	Fn217(m, BS+1824, k+16, eJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ia = 1
	oX = dH + ia
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = oX
	B4 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	oY = B4 + dH<<4
	*(*int64)(unsafe.Add(a, uint32(oY)+4)) = Tu
	*(*int32)(unsafe.Add(a, uint32(oY))) = ia
	B5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if B5 != ia {
		eK = dH
		goto j
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oZ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(oZ) < uint32(B6+oX<<4) {
		o5 = oZ
		goto aC
	}
	eK = dH
	goto j
fo:
	h9 = oW
	goto fp
fq:
	B3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = h9
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = B3
	m.G0 = b2 + 16
	goto aE
aD:
	o2 = 1
	o3 = dI + o2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = o3
	Cf = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	id = Cf + dI<<4
	*(*int32)(unsafe.Add(a, uint32(id)+12)) = h7
	*(*int64)(unsafe.Add(a, uint32(id)+4)) = Tv
	*(*int32)(unsafe.Add(a, uint32(id))) = 2
	Cg = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Cg != o2 {
		eK = dI
		goto j
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	o4 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Ch+o3<<4) <= uint32(o4) {
		eK = dI
		goto j
	}
	o5 = o4
	goto aC
fk:
	ic = o1
	goto fl
fm:
	Ce = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ic
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Ce
	m.G0 = b3 + 16
	goto aD
aB:
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(Cr+ie<<2))) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ie + 1
	goto az
fg:
	ih = o7
	goto fh
fi:
	Cq = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(eL))) = ih
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = Cq
	m.G0 = b4 + 16
	goto aB
ff:
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = pa
	ii = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if o9 == pa {
		goto fH
	}
	CE = *(*int32)(unsafe.Add(a, uint32(b)+460))
	eO = ii
	io = o9
	pj = CE
	goto ax
aA:
	Cv = m.G1
	eN = Cv + 533356
	Cw = m.G0
	l = Cw - 32
	m.G0 = l
	if uint32(c2) < uint32(b5) {
		goto fI
	}
	if uint32(c2) < uint32(aO) {
		goto fJ
	}
	Cx = m.G2
	gC = base.I64_extend_i32_u(Cx+32) << 32
	if uint32(b5) <= uint32(aO) {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gC | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gC | base.I64_extend_i32_u(l+8)
	Cy = m.G1
	Fn217(m, Cy+1206, l+16, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c2
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gC | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gC | base.I64_extend_i32_u(l+8)
	CD = m.G1
	Fn217(m, CD+1881, l+16, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c2
	CB = m.G2
	v7 = base.I64_extend_i32_u(CB+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = v7 | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = v7 | base.I64_extend_i32_u(l+8)
	CC = m.G1
	Fn217(m, CC+1881, l+16, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c2
	Cz = m.G2
	v6 = base.I64_extend_i32_u(Cz+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = v6 | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = v6 | base.I64_extend_i32_u(l+8)
	CA = m.G1
	Fn217(m, CA+1824, l+16, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	CF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = CF + ii<<2
	Tw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	CG = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dJ != CG {
		goto aJ
	}
	CH = m.G0
	b6 = CH - 16
	m.G0 = b6
	ij = 4
	pb = *(*int32)(unsafe.Add(a, uint32(T)))
	CI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pc = pb << 1
	if uint32(ij) < uint32(pc) {
		goto fL
	}
	ik = ij
fM:
	Fn3157(m, b6+ij, pb, CI, ik, 4, 16)
	a = m.M
	CJ = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if CJ != 1 {
		goto fN
	}
	CK = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	CL = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	Fn257(m, CK, CL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	pd = 1
	pe = dJ + pd
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = pe
	CN = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	il = CN + dJ<<4
	*(*int32)(unsafe.Add(a, uint32(il)+12)) = ii
	*(*int64)(unsafe.Add(a, uint32(il)+4)) = Tw
	*(*int32)(unsafe.Add(a, uint32(il))) = 6
	CO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if CO != pd {
		goto aK
	}
	CP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pf = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(CP+pe<<4) <= uint32(pf) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	dK = ae
	goto i
fL:
	ik = pc
	goto fM
fN:
	CM = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ik
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = CM
	m.G0 = b6 + 16
	goto aJ
aK:
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dJ
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2
		dK = 0
		goto i
	}
	im = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = im
	aP = aL + im*56
	v8 = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v9
	pg = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	in = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v9
	Tx = *(*int64)(unsafe.Add(a, uint32(aP)+32))
	Ty = *(*int64)(unsafe.Add(a, uint32(aP)+40))
	Tz = *(*int64)(unsafe.Add(a, uint32(aP)+48))
	TA = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = TA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Tz
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Ty
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Tx
	if in == 0 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(pg+in<<3+-8))) = dJ
	CQ = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if CQ == 0 {
		goto fP
	}
	CR = *(*int32)(unsafe.Add(a, uint32(b)+432))
	m.Env.Free(m, CR)
	a = m.M
fP:
	TB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(eD))) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(eD)+8)) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(eD)+16)) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(eD)+24)) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = TG
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = in
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = pg
	eQ = im
	eR = aL
	goto h
fO:
	CS = m.G1
	CT = m.G1
	Fn296(m, CT+76155, 43, CS+528360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(C8+eO<<2))) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = io + pj<<3
	eQ = ae
	eR = aL
	goto h
e7:
	iq = pl
	goto e8
e9:
	C7 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	*(*int32)(unsafe.Add(a, uint32(eP))) = iq
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = C7
	m.G0 = b7 + 16
	goto ay
e6:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gD | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gD | base.I64_extend_i32_u(n+8)
	Dj = m.G1
	Fn217(m, Dj+1881, n+16, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	Dh = m.G2
	wb = base.I64_extend_i32_u(Dh+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = wb | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = wb | base.I64_extend_i32_u(n+8)
	Di = m.G1
	Fn217(m, Di+1881, n+16, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	Df = m.G2
	wa = base.I64_extend_i32_u(Df+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = wa | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = wa | base.I64_extend_i32_u(n+8)
	Dg = m.G1
	Fn217(m, Dg+1824, n+16, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gE | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gE | base.I64_extend_i32_u(o+8)
	Ds = m.G1
	Fn217(m, Ds+1881, o+16, eT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	Dq = m.G2
	wd = base.I64_extend_i32_u(Dq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = wd | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = wd | base.I64_extend_i32_u(o+8)
	Dr = m.G1
	Fn217(m, Dr+1881, o+16, eT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	Do = m.G2
	wc = base.I64_extend_i32_u(Do+32) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = wc | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = wc | base.I64_extend_i32_u(o+8)
	Dp = m.G1
	Fn217(m, Dp+1824, o+16, eT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fQ:
	goto eC
am:
	Ed = *(*int32)(unsafe.Add(a, uint32(pN)))
	dB = Ed
	dC = ir
	dD = is
	aH = dB
	cX = dC
	bQ = dD
	goto ak
fR:
	D4 = m.G1
	e1 = D4 + 528824
	D5 = m.G0
	p = D5 - 32
	m.G0 = p
	if uint32(U) < uint32(c5) {
		goto fS
	}
	if uint32(U) < uint32(U) {
		goto fT
	}
	D6 = m.G2
	gF = base.I64_extend_i32_u(D6+32) << 32
	if uint32(c5) <= uint32(U) {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gF | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gF | base.I64_extend_i32_u(p+8)
	D7 = m.G1
	Fn217(m, D7+1206, p+16, e1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	pE = 0
	goto ex
eo:
	DH = m.G1
	DI = m.G0
	pD = 32
	aQ = DI - pD
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aH
	DJ = m.G2
	we = base.I64_extend_i32_u(DJ+pD) << 32
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = we | base.I64_extend_i32_u(aQ+8)
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = we | base.I64_extend_i32_u(aQ+12)
	DK = m.G1
	Fn217(m, DK+1375, aQ+16, DH+528296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	DE = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(DE+pr<<3+-4)))
	U = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if uint32(U) < uint32(c5) {
		goto fR
	}
	it = c5
	ps = U
	goto eq
es:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(eW+4))))
	if pu == eV&255 {
		pN = eW
		goto am
	}
	pB = pu
	pC = 0
	goto ew
eu:
	eX = iv
	goto ev
an:
	iy = eZ + I*24
	*(*int64)(unsafe.Add(a, uint32(iy)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(iy)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(iy))) = 17179869184
	pH = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pH
	aj = eZ + pq
	pI = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if pI != 0 {
		goto fV
	}
	pJ = 0
fW:
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dM = pJ + pE
	if uint32(c6) < uint32(dM) {
		goto fQ
	}
	DV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c6 != DV {
		goto aL
	}
	DW = m.G0
	b9 = DW - 16
	m.G0 = b9
	iz = 4
	pK = *(*int32)(unsafe.Add(a, uint32(aj)))
	DX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	pL = pK << 1
	if uint32(iz) < uint32(pL) {
		goto fX
	}
	iA = iz
fY:
	Fn3157(m, b9+iz, pK, DX, iA, 4, 8)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if DY != 1 {
		goto fZ
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	D0 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	Fn257(m, DZ, D0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	DS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eZ = DS
	goto an
ey:
	ix = pG
	goto ez
eA:
	DR = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ix
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = DR
	m.G0 = b8 + 16
	goto f0
fV:
	DT = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	DU = *(*int32)(unsafe.Add(a, uint32(DT+pI<<3+-4)))
	pJ = DU
	goto fW
aL:
	D2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e0 = D2 + dM<<3
	if uint32(c6) <= uint32(dM) {
		goto aM
	}
	pM = (c6 - dM) << 3
	if pM == 0 {
		goto aM
	}
	base.MemoryCopy(m, e0+8, e0, pM)
aM:
	*(*uint8)(unsafe.Add(a, uint32(e0)+4)) = uint8(eV)
	*(*int32)(unsafe.Add(a, uint32(e0))) = I
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = c6 + 1
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	dB = I
	dC = ir
	dD = is
	hF = pH
	hG = eZ
	hI = D3
	aH = dB
	cX = dC
	bQ = dD
	I = hF
	S = hG
	hH = hI
	goto ak
fX:
	iA = pL
	goto fY
fZ:
	D1 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = iA
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = D1
	m.G0 = b9 + 16
	goto aL
fU:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gF | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gF | base.I64_extend_i32_u(p+8)
	Ec = m.G1
	Fn217(m, Ec+1881, p+16, e1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	Ea = m.G2
	wg = base.I64_extend_i32_u(Ea+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = wg | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = wg | base.I64_extend_i32_u(p+8)
	Eb = m.G1
	Fn217(m, Eb+1881, p+16, e1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	D8 = m.G2
	wf = base.I64_extend_i32_u(D8+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = wf | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = wf | base.I64_extend_i32_u(p+8)
	D9 = m.G1
	Fn217(m, D9+1824, p+16, e1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	Fn194(m, 4, gj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	vr = m.G1
	Fn217(m, vr+201954, 35, vr+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	Pr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Pr != 0 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Ps = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ec != Ps {
		goto aN
	}
	gi = l1 + 52
	Pt = m.G0
	cL = Pt - 16
	m.G0 = cL
	lF = 4
	va = *(*int32)(unsafe.Add(a, uint32(gi)))
	Pu = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	vb = va << 1
	if uint32(lF) < uint32(vb) {
		goto f3
	}
	lG = lF
f4:
	Fn3157(m, cL+lF, va, Pu, lG, 4, 16)
	a = m.M
	Pv = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if Pv != 1 {
		goto f5
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	Px = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	Fn257(m, Pw, Px)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Pp = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	u9 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = Pp + u9
	Pq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Pq + u9
	f = b
	goto a
aO:
	NK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if NK != 0 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	NL = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if bw != NL {
		goto aP
	}
	f8 = l1 + 52
	NM = m.G0
	cH = NM - 16
	m.G0 = cH
	lm = 4
	uu = *(*int32)(unsafe.Add(a, uint32(f8)))
	NN = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	uv = uu << 1
	if uint32(lm) < uint32(uv) {
		goto f7
	}
	ln = lm
f8:
	Fn3157(m, cH+lm, uu, NN, ln, 4, 16)
	a = m.M
	NO = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if NO != 1 {
		goto f9
	}
	NP = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	NQ = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	Fn257(m, NP, NQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+228)) = lj
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = lk
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = ll
	goto aO
aQ:
	NJ = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	m.Env.Free(m, NJ)
	a = m.M
	lj = ur
	lk = us
	ll = ut
	goto r
aR:
	NI = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	if NI == 0 {
		lj = aA
		lk = c7
		ll = iH
		goto r
	}
	ur = aA
	us = c7
	ut = iH
	goto aQ
s:
	uq = 0
	*(*uint16)(unsafe.Add(a, uint32(ea)+12)) = uint16(uq)
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = uq
	*(*int64)(unsafe.Add(a, uint32(ea))) = 0
	goto aR
aS:
	NH = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	if NH == 0 {
		lj = az
		lk = c8
		ll = iJ
		goto r
	}
	ur = az
	us = c8
	ut = iJ
	goto aQ
t:
	up = 0
	*(*uint16)(unsafe.Add(a, uint32(d9)+12)) = uint16(up)
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = up
	*(*int64)(unsafe.Add(a, uint32(d9))) = 0
	goto aS
aT:
	Mq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if Mq != 0 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	Mr = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if Mr != 0 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = -1
	Fn3538(m, g+416, e+36, e+100)
	a = m.M
	Uv = *(*int64)(unsafe.Add(a, uint32(g)+420))
	*(*int64)(unsafe.Add(a, uint32(g)+352)) = Uv
	Ms = *(*int32)(unsafe.Add(a, uint32(g)+428))
	*(*int32)(unsafe.Add(a, uint32(g)+360)) = Ms
	tR = *(*int32)(unsafe.Add(a, uint32(g)+416))
	if tR == -2 {
		goto gc
	}
	Uw = *(*int64)(unsafe.Add(a, uint32(g)+472))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = Uw
	Ux = *(*int64)(unsafe.Add(a, uint32(g)+464))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(g)+456))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = Uy
	Uz = *(*int64)(unsafe.Add(a, uint32(g)+448))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(g)+440))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(g)+432))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = UB
	Mt = *(*int32)(unsafe.Add(a, uint32(g)+360))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Mt
	UC = *(*int64)(unsafe.Add(a, uint32(g)+352))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = UC
	*(*int32)(unsafe.Add(a, uint32(i))) = tR
gd:
	NE = *(*int32)(unsafe.Add(a, uint32(e)+96))
	li = 1
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = NE + li
	NF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = NF + li
	NG = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = NG + li
	f = g
	goto a
aU:
	LK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = LK + 1
	if 536870911 < uint32(af) {
		goto c
	}
	d7 = af << 3
	if 2147483645 <= uint32(d7) {
		goto c
	}
	if d7 != 0 {
		goto ge
	}
	tz = 0
	kP = 4
gf:
	tA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = tA
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = tz
	if af == tA {
		kX = 0
		goto aV
	}
	tB = 0
	fQ = tB
	kQ = tB
	tC = kP
gg:
	kR = aS + fQ
	tD = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 255 < uint32(tD) {
		goto gh
	}
	tE = *(*int32)(unsafe.Add(a, uint32(kR+4)))
	if 255 < uint32(tE) {
		goto gi
	}
	LL = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if kQ != LL {
		kU = tC
		goto aW
	}
	fR = b + 416
	LM = m.G0
	cC = LM - 16
	m.G0 = cC
	kS = 4
	tF = *(*int32)(unsafe.Add(a, uint32(fR)))
	LN = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	tG = tF << 1
	if uint32(kS) < uint32(tG) {
		goto gj
	}
	kT = kS
gk:
	Fn3157(m, cC+kS, tF, LN, kT, 4, 8)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if LO != 1 {
		goto gl
	}
	LP = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	LQ = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	Fn257(m, LP, LQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if Fk == 1 {
		goto gm
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Fl != 0 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fm = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if Fm != 0 {
		goto gp
	}
	pU = b + 80
	cb = pU | 4
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = -1
	Fn3538(m, pU, l1+36, l1+100)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if pV == -2 {
		goto gq
	}
	TH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = TH
	TI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = TM
	*(*int32)(unsafe.Add(a, uint32(l0))) = pV
	TN = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = TN
	Fn = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Fn
	goto q
cr:
	Fg = m.G1
	Fh = m.G0
	ff = Fh - 16
	m.G0 = ff
	Fi = m.G2
	*(*int64)(unsafe.Add(a, uint32(ff))) = base.I64_extend_i32_u(Fi+68)<<32 | base.I64_extend_i32_u(ff+15)
	Fj = m.G1
	Fn217(m, Fj+3861, ff, Fg+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pR = 1
	pS = dN + pR
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = pS
	Fc = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(Fc+dN<<4))) = 0
	Fd = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Fd != pR {
		goto aU
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pT = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Fe+pS<<4) <= uint32(pT) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Ff = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Ff + 1
	f = b
	goto a
cs:
	iD = pQ
	goto ct
cu:
	Fb = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	*(*int32)(unsafe.Add(a, uint32(fe))) = iD
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = Fb
	m.G0 = ca + 16
	goto I
gn:
	LG = m.G1
	LH = m.G0
	fP = LH - 16
	m.G0 = fP
	LI = m.G2
	*(*int64)(unsafe.Add(a, uint32(fP))) = base.I64_extend_i32_u(LI+68)<<32 | base.I64_extend_i32_u(fP+15)
	LJ = m.G1
	Fn217(m, LJ+3861, fP, LG+529544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	LC = m.G1
	LD = m.G0
	fO = LD - 16
	m.G0 = fO
	LE = m.G2
	*(*int64)(unsafe.Add(a, uint32(fO))) = base.I64_extend_i32_u(LE+68)<<32 | base.I64_extend_i32_u(fO+15)
	LF = m.G1
	Fn217(m, LF+3861, fO, LC+529528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	FF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if FF == 1 {
		goto gr
	}
	FG = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if FG != 0 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = -1
	FH = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if FH == 0 {
		goto gt
	}
	FI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+236)))
	iG = FI + 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+236)) = uint16(iG)
	if iG&65535 == iG {
		goto aO
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if 268435455 < uint32(az) {
		goto c
	}
	fi = az << 4
	if 2147483645 <= uint32(fi) {
		goto c
	}
	if fi != 0 {
		goto gu
	}
	c8 = 4
	iJ = 0
gv:
	if uint32(az) < 2 {
		goto gw
	}
	qf = az + -1
	qg = 3
	qh = qf & qg
	if uint32(az+-2) < uint32(qg) {
		qk = c8
		goto gx
	}
	K = c8
	qi = qf & -4
gy:
	gH = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = gH
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(K+60))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(K+56))) = aU
	*(*int64)(unsafe.Add(a, uint32(K+48))) = gH
	*(*uint16)(unsafe.Add(a, uint32(K+44))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(K+40))) = aU
	*(*int64)(unsafe.Add(a, uint32(K+32))) = gH
	*(*uint16)(unsafe.Add(a, uint32(K+28))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(K+24))) = aU
	*(*int64)(unsafe.Add(a, uint32(K+16))) = gH
	*(*uint16)(unsafe.Add(a, uint32(K+12))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(K+8))) = aU
	iK = K + 64
	qj = qi + -4
	if qj != 0 {
		K = iK
		qi = qj
		goto gy
	}
	if qh == 0 {
		d9 = iK
		goto t
	}
	qk = iK
gx:
	dP = qk
	ql = qh
gz:
	*(*int64)(unsafe.Add(a, uint32(dP))) = 0
	qm = 0
	*(*uint16)(unsafe.Add(a, uint32(dP+12))) = uint16(qm)
	*(*int32)(unsafe.Add(a, uint32(dP+8))) = qm
	qn = dP + 16
	qo = ql + -1
	if qo != 0 {
		dP = qn
		ql = qo
		goto gz
	}
	d9 = qn
	goto t
gq:
	if iB == 0 {
		goto aX
	}
	fg = aS
gA:
	Fo = *(*int32)(unsafe.Add(a, uint32(fg)))
	Fp = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	Fn3539(m, b+352, Fo, Fp)
	a = m.M
	pW = fg + 8
gB:
	Fn3540(m, b+224, b+352)
	a = m.M
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if Fq == 255 {
		goto gC
	}
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(Fr)
	wi = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = wi
	Fn3541(m, b+416, cb, b+289, (base.I32_wrap_i64(wi)+1)&255)
	a = m.M
	Fs = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Fs == -2 {
		goto gB
	}
	TO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = TR
	TS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = TT
	TU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = TU
	TV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = TV
	Ft = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if Ft == 0 {
		goto q
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.Env.Free(m, Fu)
	a = m.M
	goto q
aX:
	Fx = m.G0
	s = Fx - 80
	m.G0 = s
	Fn3546(m, s+16, cb, 0)
	a = m.M
	Fy = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if Fy == -2 {
		goto gD
	}
	TW = *(*int64)(unsafe.Add(a, uint32(s)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(s)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(s)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(s)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = TZ
	T0 = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T3
aY:
	m.G0 = s + 80
	FD = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	p2 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = FD + p2
	FE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = FE + p2
	f = b
	goto a
gC:
	Fv = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if Fv == 0 {
		goto gE
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.Env.Free(m, Fw)
	a = m.M
gE:
	if pW != fd {
		fg = pW
		goto gA
	}
	goto aX
gF:
	p1 = m.G1
	Fn296(m, p1+207743, 57, p1+530552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gG:
	p0 = 0
	iF = m.G1
	Fn2365(m, p0, s+16, iF+461716, p0, iF, iF+530568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	fh = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(fh)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = pX
	if pX != 1 {
		goto gG
	}
	iE = *(*int32)(unsafe.Add(a, uint32(fh)+24))
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+12)))
	if Fz == 1 {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(fh)+28)) = 0
	T4 = *(*int64)(unsafe.Add(a, uint32(iE)))
	*(*int64)(unsafe.Add(a, uint32(s))) = T4
	FA = *(*int32)(unsafe.Add(a, uint32(iE)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = FA
	FB = *(*int32)(unsafe.Add(a, uint32(cb)))
	Fn3547(m, s+16, FB, fh, s)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(s)+20))
	pZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if pZ != -2 {
		T5 = *(*int64)(unsafe.Add(a, uint32(s)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = T5
		T6 = *(*int64)(unsafe.Add(a, uint32(s)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = T6
		T7 = *(*int64)(unsafe.Add(a, uint32(s)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = T7
		T8 = *(*int64)(unsafe.Add(a, uint32(s)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T8
		T9 = *(*int64)(unsafe.Add(a, uint32(s)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T9
		Ua = *(*int64)(unsafe.Add(a, uint32(s)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ua
		Ub = *(*int64)(unsafe.Add(a, uint32(s)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ub
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pY
		*(*int32)(unsafe.Add(a, uint32(l0))) = pZ
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pY
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	FC = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = FC
	goto aY
gH:
	Fn194(m, 4, fj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	Fn194(m, 4, fi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	FN = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if FN != 0 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = -1
	r = l1 + 136
	FO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	FP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(dQ) <= uint32(FP-fl) {
		goto gK
	}
	Fn3153(m, l1+148, fl, dQ, 4, 12)
	a = m.M
	FQ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	fm = FQ
gL:
	qp = dQ * 12
	if qp == 0 {
		iL = fm
		goto aZ
	}
	FR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	base.MemoryCopy(m, FR+fm*12, FO, qp)
	iL = fm
aZ:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	iM = iL + dQ
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = iM
	if iM != 0 {
		goto gM
	}
	FS = *(*int32)(unsafe.Add(a, uint32(r)))
	if FS != 0 {
		goto gN
	}
	Fn3146(m, r)
	a = m.M
gN:
	qq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(qq))) = 17179869184
	fn = qq
gO:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = 0
	qt = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if qt != 0 {
		goto gP
	}
	FV = *(*int32)(unsafe.Add(a, uint32(r)))
	if FV != 1 {
		iN = fn
		goto gQ
	}
	Fn3146(m, r)
	a = m.M
	FW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iN = FW
gQ:
	*(*int64)(unsafe.Add(a, uint32(iN)+12)) = 17179869184
	qv = iN
gR:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(qv)+20)) = 0
	if iB == 0 {
		i = l0
		e = l1
		g = b
		goto aT
	}
	qw = l0
	qx = l1
	iP = b
	qy = r
	fo = aS
	qz = fd
	qA = l1 + 160
	qB = l1 + 172
	qC = b + 420
	qD = b + 209
gS:
	F0 = *(*int32)(unsafe.Add(a, uint32(fo)))
	F1 = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	Fn3539(m, iP+52, F0, F1)
	a = m.M
	fp = qw
	cc = qx
	w = iP
	iQ = qy
	fq = fo + 8
	fr = qz
	iR = qA
	iS = qB
	iT = qC
	fs = qD
gT:
	Fn3540(m, w+71, w+52)
	a = m.M
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+71)))
	if F2 == 255 {
		goto gU
	}
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+79)))
	*(*uint8)(unsafe.Add(a, uint32(w)+216)) = uint8(F3)
	Ue = *(*int64)(unsafe.Add(a, uint32(w)+71))
	*(*int64)(unsafe.Add(a, uint32(w)+208)) = Ue
	A = w + 208
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch F4 {
	default:
	case 1:
		goto gV
	case 2:
		goto gW
	case 3:
		goto gX
	}
gY:
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+208)))
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(cc)+180)) = iW
	me = *(*int64)(unsafe.Add(a, uint32(cc)+172))
	*(*int64)(unsafe.Add(a, uint32(cc)+172)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(w)+232)) = iW
	*(*int64)(unsafe.Add(a, uint32(w)+224)) = me
	*(*int64)(unsafe.Add(a, uint32(w)+416)) = 0
	qE = 1
	qF = Gg + qE
	qG = qF << (uint(qE) % 32) & 254
	if qG == iW {
		goto gZ
	}
	base.MemoryCopy(m, w+416, fs, qG)
gZ:
	Uf = *(*int64)(unsafe.Add(a, uint32(w)+416))
	if base.I32_wrap_i64(me) == 0 {
		goto g0
	}
	fu = base.I32_wrap_i64(int64(uint64(me) >> 32))
g1:
	*(*uint8)(unsafe.Add(a, uint32(fu)+12)) = uint8(qF)
	qJ = 1
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = qJ
	*(*int64)(unsafe.Add(a, uint32(fu))) = Uf
	iZ = fp
	d = cc
	c = w
	c9 = qJ
	h = iQ
	i0 = fq
	i1 = fr
	da = iR
	i2 = iS
	dR = iT
	i3 = fs
u:
	i4 = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = i4
	Gq = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ce = Gq + i4<<4
	Ug = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+358)) = Ug
	Uh = *(*int64)(unsafe.Add(a, uint32(ce)+2))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = Uh
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+362)))
	if 5 <= uint32(aV) {
		goto g2
	}
	if aV == 0 {
		goto g3
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+358))
	N = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if uint32(N) <= uint32(u) {
		goto g4
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+140))
	ag = u * 12
	qL = fv + ag
	dT = *(*int32)(unsafe.Add(a, uint32(qL+8)))
	if dT != 0 {
		goto g5
	}
	i9 = 0
g6:
	V = aV + -1
	if i9 == dT {
		goto g7
	}
	aW = V << 1
	qM = N
	ja = fv
	C = qK
	B = dS
	ak = i9
	jb = N
g8:
	qN = ja + ag
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+8))
	if uint32(qO) <= uint32(ak) {
		goto g9
	}
	L = C & 255
	Gt = *(*int32)(unsafe.Add(a, uint32(qN)+4))
	qP = ak << 3
	jc = Gt + qP
	v = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+4)))
	if uint32(L) < uint32(v) {
		goto a0
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+5)))
	qQ = 255
	O = ah & qQ
	W = B & qQ
	if uint32(O) < uint32(W) {
		goto a0
	}
	db = *(*int32)(unsafe.Add(a, uint32(jc)))
	if v != W {
		goto a1
	}
	if O != L {
		goto ha
	}
	qR = 1
	dc = 0
	al = dc
	am = 2
	an = qR
	ao = dc
	ap = dc
	aq = dc
	ar = C
	as = B
	at = dc
	au = dc
	X = qR
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+428)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+427)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+426)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(c)+425)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+423)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(c)+422)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(c)+421)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(c)+420)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = X
	if an == 0 {
		goto hb
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if V == 0 {
		kt = fA
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	if aW == 0 {
		goto hc
	}
	base.MemoryCopy(m, c+288, c+352, aW)
hc:
	Uk = *(*int64)(unsafe.Add(a, uint32(c)+288))
	Hi = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if fA != Hi {
		goto a3
	}
	fB = c + 224
	Hj = m.G0
	cj = Hj - 16
	m.G0 = cj
	jq = 4
	rw = *(*int32)(unsafe.Add(a, uint32(fB)))
	Hk = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	rx = rw << 1
	if uint32(jq) < uint32(rx) {
		goto hd
	}
	jr = jq
he:
	Fn3157(m, cj+jq, rw, Hk, jr, 4, 16)
	a = m.M
	Hl = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if Hl != 1 {
		goto hf
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	Hn = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	Fn257(m, Hm, Hn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	FJ = m.G1
	FK = m.G0
	fk = FK - 16
	m.G0 = fk
	FL = m.G2
	*(*int64)(unsafe.Add(a, uint32(fk))) = base.I64_extend_i32_u(FL+68)<<32 | base.I64_extend_i32_u(fk+15)
	FM = m.G1
	Fn217(m, FM+3861, fk, FJ+529704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	qe = Fn252(m, fi, 4)
	a = m.M
	if qe == 0 {
		goto gI
	}
	c8 = qe
	iJ = az
	goto gv
gt:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if 268435455 < uint32(aA) {
		goto c
	}
	fj = aA << 4
	if 2147483645 <= uint32(fj) {
		goto c
	}
	if fj != 0 {
		goto hg
	}
	c7 = 4
	iH = 0
hh:
	if uint32(aA) < 2 {
		goto hi
	}
	p4 = aA + -1
	p5 = 3
	p6 = p4 & p5
	if uint32(aA+-2) < uint32(p5) {
		p9 = c7
		goto hj
	}
	J = c7
	p7 = p4 & -4
hk:
	gG = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = gG
	aT = 0
	*(*uint16)(unsafe.Add(a, uint32(J+60))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(J+56))) = aT
	*(*int64)(unsafe.Add(a, uint32(J+48))) = gG
	*(*uint16)(unsafe.Add(a, uint32(J+44))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(J+40))) = aT
	*(*int64)(unsafe.Add(a, uint32(J+32))) = gG
	*(*uint16)(unsafe.Add(a, uint32(J+28))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(J+24))) = aT
	*(*int64)(unsafe.Add(a, uint32(J+16))) = gG
	*(*uint16)(unsafe.Add(a, uint32(J+12))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(J+8))) = aT
	iI = J + 64
	p8 = p7 + -4
	if p8 != 0 {
		J = iI
		p7 = p8
		goto hk
	}
	if p6 == 0 {
		ea = iI
		goto s
	}
	p9 = iI
hj:
	dO = p9
	qa = p6
hl:
	*(*int64)(unsafe.Add(a, uint32(dO))) = 0
	qb = 0
	*(*uint16)(unsafe.Add(a, uint32(dO+12))) = uint16(qb)
	*(*int32)(unsafe.Add(a, uint32(dO+8))) = qb
	qc = dO + 16
	qd = qa + -1
	if qd != 0 {
		dO = qc
		qa = qd
		goto hl
	}
	ea = qc
	goto s
hg:
	p3 = Fn252(m, fj, 4)
	a = m.M
	if p3 == 0 {
		goto gH
	}
	c7 = p3
	iH = aA
	goto hh
hi:
	if aA != 0 {
		ea = c7
		goto s
	}
	goto aR
gw:
	if az != 0 {
		d9 = c8
		goto t
	}
	goto aS
gJ:
	Ly = m.G1
	Lz = m.G0
	fN = Lz - 16
	m.G0 = fN
	LA = m.G2
	*(*int64)(unsafe.Add(a, uint32(fN))) = base.I64_extend_i32_u(LA+68)<<32 | base.I64_extend_i32_u(fN+15)
	LB = m.G1
	Fn217(m, LB+3861, fN, Ly+529592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	if dQ == 0 {
		iL = fl
		goto aZ
	}
	fm = fl
	goto gL
gM:
	qr = iM + -1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = qr
	FT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Uc = *(*int64)(unsafe.Add(a, uint32(FT+qr*12)))
	FU = *(*int32)(unsafe.Add(a, uint32(r)))
	if FU != 0 {
		goto hm
	}
	Fn3146(m, r)
	a = m.M
hm:
	qs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(qs))) = Uc
	fn = qs
	goto gO
gP:
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = qu
	FX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Ud = *(*int64)(unsafe.Add(a, uint32(FX+qu*12)))
	FY = *(*int32)(unsafe.Add(a, uint32(r)))
	if FY != 1 {
		iO = fn
		goto hn
	}
	Fn3146(m, r)
	a = m.M
	FZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iO = FZ
hn:
	*(*int64)(unsafe.Add(a, uint32(iO)+12)) = Ud
	qv = iO
	goto gR
g0:
	ft = w + 224
	Gj = m.G0
	cd = Gj - 16
	m.G0 = cd
	iX = 4
	qH = *(*int32)(unsafe.Add(a, uint32(ft)))
	Gk = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	qI = qH << 1
	if uint32(iX) < uint32(qI) {
		goto ho
	}
	iY = iX
hp:
	Fn3157(m, cd+iX, qH, Gk, iY, 4, 16)
	a = m.M
	Gl = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if Gl != 1 {
		goto hq
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	Gn = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	Fn257(m, Gm, Gn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	Gh = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if Gh == 0 {
		goto hr
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(w)+56))
	m.Env.Free(m, Gi)
	a = m.M
hr:
	if fq != fr {
		qw = fp
		qx = cc
		iP = w
		qy = iQ
		fo = fq
		qz = fr
		qA = iR
		qB = iS
		qC = iT
		qD = fs
		goto gS
	}
	i = fp
	e = cc
	g = w
	goto aT
v:
	*(*uint8)(unsafe.Add(a, uint32(A+iU))) = uint8(iV)
	goto gY
gX:
	Gb = int32(*(*uint16)(unsafe.Add(a, uint32(A)+7)))
	Gc = int32(*(*uint16)(unsafe.Add(a, uint32(A)+1)))
	*(*uint16)(unsafe.Add(a, uint32(A)+7)) = uint16(Gc)
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(Gb)
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	Gf = int32(*(*uint16)(unsafe.Add(a, uint32(A)+5)))
	*(*uint16)(unsafe.Add(a, uint32(A)+3)) = uint16(Gf)
	*(*uint8)(unsafe.Add(a, uint32(A)+5)) = uint8(Ge)
	iU = 6
	iV = Gd
	goto v
gW:
	F8 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+5)))
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	*(*uint8)(unsafe.Add(a, uint32(A)+5)) = uint8(F9)
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(F8)
	iU = 6
	iV = Ga
	goto v
gV:
	F5 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+3)))
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	*(*uint8)(unsafe.Add(a, uint32(A)+3)) = uint8(F6)
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(F5)
	iU = 4
	iV = F7
	goto v
hs:
	Gp = *(*int32)(unsafe.Add(a, uint32(w)+228))
	fu = Gp
	goto g1
ho:
	iY = qI
	goto hp
hq:
	Go = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	*(*int32)(unsafe.Add(a, uint32(ft))) = iY
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = Go
	m.G0 = cd + 16
	goto hs
w:
	Lv = *(*int32)(unsafe.Add(a, uint32(dl)))
	if Lv == 0 {
		goto ht
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(fM)+176))
	m.Env.Free(m, Lw)
	a = m.M
ht:
	Lx = *(*int32)(unsafe.Add(a, uint32(d6)+232))
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = Lx
	Ut = *(*int64)(unsafe.Add(a, uint32(d6)+224))
	*(*int64)(unsafe.Add(a, uint32(dl))) = Ut
	fp = kI
	cc = fM
	w = d6
	iQ = kJ
	fq = kK
	fr = kL
	iR = kM
	iS = dl
	iT = kN
	fs = kO
	goto gT
hu:
	Lr = m.G1
	Ls = m.G0
	tx = 32
	bu = Ls - tx
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = dU
	Lt = m.G2
	wL = base.I64_extend_i32_u(Lt+tx) << 32
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = wL | base.I64_extend_i32_u(bu+8)
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = wL | base.I64_extend_i32_u(bu+12)
	Lu = m.G1
	Fn217(m, Lu+1375, bu+16, Lr+527448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	Ln = m.G1
	Lo = m.G0
	tw = 32
	bt = Lo - tw
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = u
	Lp = m.G2
	wK = base.I64_extend_i32_u(Lp+tw) << 32
	*(*int64)(unsafe.Add(a, uint32(bt)+24)) = wK | base.I64_extend_i32_u(bt+8)
	*(*int64)(unsafe.Add(a, uint32(bt)+16)) = wK | base.I64_extend_i32_u(bt+12)
	Lq = m.G1
	Fn217(m, Lq+1375, bt+16, Ln+526636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	Lj = m.G1
	Lk = m.G0
	tv = 32
	bs = Lk - tv
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = kC
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = u
	Ll = m.G2
	wJ = base.I64_extend_i32_u(Ll+tv) << 32
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = wJ | base.I64_extend_i32_u(bs+8)
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = wJ | base.I64_extend_i32_u(bs+12)
	Lm = m.G1
	Fn217(m, Lm+1375, bs+16, Lj+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	if V != 0 {
		goto hw
	}
	ts = 0
	kC = N
	kD = i4
hx:
	if uint32(kC) <= uint32(u) {
		goto hv
	}
	La = *(*int32)(unsafe.Add(a, uint32(d)+140))
	br = La + ag
	kE = *(*int32)(unsafe.Add(a, uint32(br)+8))
	Lb = *(*int32)(unsafe.Add(a, uint32(br)))
	if kE != Lb {
		goto a4
	}
	Lc = m.G0
	cB = Lc - 16
	m.G0 = cB
	kF = 4
	tt = *(*int32)(unsafe.Add(a, uint32(br)))
	Ld = *(*int32)(unsafe.Add(a, uint32(br)+4))
	tu = tt << 1
	if uint32(kF) < uint32(tu) {
		goto hy
	}
	kG = kF
hz:
	Fn3157(m, cB+kF, tt, Ld, kG, 4, 8)
	a = m.M
	Le = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if Le != 1 {
		goto hA
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	Lg = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	Fn257(m, Lf, Lg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g2:
	th = 0
	ku = 4
	KL = m.G1
	kv = KL + 528680
	KM = m.G0
	x = KM - 32
	m.G0 = x
	if uint32(ku) < uint32(aV) {
		goto hB
	}
	KN = m.G2
	gI = base.I64_extend_i32_u(KN+32) << 32
	if uint32(th) <= uint32(aV) {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = th
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = gI | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = gI | base.I64_extend_i32_u(x+8)
	KO = m.G1
	Fn217(m, KO+1206, x+16, kv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	tg = m.G1
	Fn217(m, tg+206542, 73, tg+528248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	Gr = *(*int32)(unsafe.Add(a, uint32(qL+4)))
	i5 = dT
	i6 = 0
hD:
	dU = int32(uint32(i5+i6) >> 1)
	if uint32(dT) <= uint32(dU) {
		goto hu
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(Gr+dU<<3+5))))
	Gs = base.B2i32(uint32(i7) < uint32(dS&255))
	if uint32(i7) < uint32(dS&255) {
		goto hE
	}
	fw = i6
hF:
	if uint32(i7) < uint32(dS&255) {
		goto hG
	}
	i8 = dU
hH:
	if uint32(fw) < uint32(i8) {
		i5 = i8
		i6 = fw
		goto hD
	}
	i9 = fw
	goto g6
hE:
	fw = dU + 1
	goto hF
hG:
	i8 = i5
	goto hH
hI:
	KH = m.G1
	KI = m.G0
	tf = 32
	bq = KI - tf
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = u
	KJ = m.G2
	wH = base.I64_extend_i32_u(KJ+tf) << 32
	*(*int64)(unsafe.Add(a, uint32(bq)+24)) = wH | base.I64_extend_i32_u(bq+8)
	*(*int64)(unsafe.Add(a, uint32(bq)+16)) = wH | base.I64_extend_i32_u(bq+12)
	KK = m.G1
	Fn217(m, KK+1375, bq+16, KH+526636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	if uint32(u) < uint32(fL) {
		qM = ta
		ja = tb
		C = tc
		B = td
		ak = te
		jb = fL
		goto g8
	}
	goto hI
a1:
	Hf = base.B2i32(uint32(v) <= uint32(W))
	if uint32(v) <= uint32(W) {
		goto hJ
	}
	if O == L {
		goto hK
	}
hJ:
	if v != W {
		goto hL
	}
	if uint32(L) < uint32(O) {
		goto hM
	}
hL:
	Hg = base.B2i32(uint32(W) <= uint32(v))
	if uint32(W) <= uint32(v) {
		goto hN
	}
	if O == L {
		goto hO
	}
hN:
	if uint32(v) <= uint32(W) {
		goto hP
	}
	if uint32(O) < uint32(L) {
		goto hQ
	}
hP:
	if uint32(W) <= uint32(v) {
		goto hR
	}
	if uint32(L) < uint32(O) {
		goto hS
	}
hR:
	Hh = base.B2i32(uint32(L) <= uint32(v))
	if uint32(L) <= uint32(v) {
		goto hT
	}
	if O == W {
		goto hU
	}
hT:
	if L != v {
		goto hV
	}
	if uint32(W) < uint32(O) {
		goto hW
	}
hV:
	if uint32(O) <= uint32(W) {
		goto hX
	}
	if uint32(O) < uint32(L) {
		goto hY
	}
hX:
	if uint32(L) <= uint32(v) {
		goto hZ
	}
	if uint32(L) < uint32(O) {
		goto h0
	}
hZ:
	rd = m.G1
	Fn217(m, rd+211140, 81, rd+528808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if V != 0 {
		goto h1
	}
	dV = aB
	wk = 0
h2:
	if uint32(dV) <= uint32(u) {
		goto h3
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	aY = q7 + ag
	dd = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(dd) < uint32(ak) {
		goto h4
	}
	GW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dd != GW {
		goto a6
	}
	GX = m.G0
	ci = GX - 16
	m.G0 = ci
	jl = 4
	q8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	GY = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	q9 = q8 << 1
	if uint32(jl) < uint32(q9) {
		goto h5
	}
	jm = jl
h6:
	Fn3157(m, ci+jl, q8, GY, jm, 4, 8)
	a = m.M
	GZ = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if GZ != 1 {
		goto h7
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	G4 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	Fn257(m, G3, G4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	Gu = m.G1
	Gv = m.G0
	qU = 32
	aX = Gv - qU
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = qO
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ak
	Gw = m.G2
	wj = base.I64_extend_i32_u(Gw+qU) << 32
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = wj | base.I64_extend_i32_u(aX+8)
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = wj | base.I64_extend_i32_u(aX+12)
	Gx = m.G1
	Fn217(m, Gx+1375, aX+16, Gu+528264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	if uint32(L) <= uint32(O) {
		goto a1
	}
	qS = 1
	qT = 2
	fx = 0
	al = ah + qS
	am = qT
	an = fx
	ao = fx
	ap = fx
	aq = fx
	ar = ah
	as = B
	at = qS
	au = C
	X = qT
	goto b
h1:
	qV = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if qV != 0 {
		goto h8
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB != Gy {
		goto a7
	}
	Gz = m.G0
	cf = Gz - 16
	m.G0 = cf
	jd = 4
	qW = *(*int32)(unsafe.Add(a, uint32(h)))
	GA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qX = qW << 1
	if uint32(jd) < uint32(qX) {
		goto h9
	}
	je = jd
ia:
	Fn3157(m, cf+jd, qW, GA, je, 4, 12)
	a = m.M
	GB = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if GB != 1 {
		goto ib
	}
	GC = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	GD = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	Fn257(m, GC, GD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aB + 1
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(q3+aB*12)+8)) = q4
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	if aW == q4 {
		goto ic
	}
	base.MemoryCopy(m, c+288, c+352, aW)
ic:
	Uj = *(*int64)(unsafe.Add(a, uint32(c)+288))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+232))
	GN = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if jh != GN {
		goto a9
	}
	fy = c + 224
	GO = m.G0
	ch = GO - 16
	m.G0 = ch
	ji = 4
	q5 = *(*int32)(unsafe.Add(a, uint32(fy)))
	GP = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	q6 = q5 << 1
	if uint32(ji) < uint32(q6) {
		goto id
	}
	jj = ji
ie:
	Fn3157(m, ch+ji, q5, GP, jj, 4, 16)
	a = m.M
	GQ = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if GQ != 1 {
		goto ig
	}
	GR = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	GS = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	Fn257(m, GR, GS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h8:
	qZ = qV + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = qZ
	GF = *(*int32)(unsafe.Add(a, uint32(d)+152))
	Ui = *(*int64)(unsafe.Add(a, uint32(GF+qZ*12)))
	GG = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if aB != GG {
		goto ba
	}
	GH = m.G0
	cg = GH - 16
	m.G0 = cg
	jf = 4
	q0 = *(*int32)(unsafe.Add(a, uint32(h)))
	GI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q1 = q0 << 1
	if uint32(jf) < uint32(q1) {
		goto ih
	}
	jg = jf
ii:
	Fn3157(m, cg+jf, q0, GI, jg, 4, 12)
	a = m.M
	GJ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if GJ != 1 {
		goto ij
	}
	GK = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	GL = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	Fn257(m, GK, GL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	qY = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(qY+aB*12))) = 17179869184
	q3 = qY
	goto a8
h9:
	je = qX
	goto ia
ib:
	GE = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = je
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = GE
	m.G0 = cf + 16
	goto a7
ba:
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(q2+aB*12))) = Ui
	q3 = q2
	goto a8
ih:
	jg = q1
	goto ii
ij:
	GM = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jg
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = GM
	m.G0 = cg + 16
	goto ba
a9:
	GU = *(*int32)(unsafe.Add(a, uint32(c)+228))
	jk = GU + jh<<4
	*(*uint8)(unsafe.Add(a, uint32(jk)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(jk)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(jk))) = Uj
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = jh + 1
	GV = *(*int32)(unsafe.Add(a, uint32(d)+144))
	dV = GV
	wk = base.I64_extend_i32_u(aB)
	goto h2
id:
	jj = q6
	goto ie
ig:
	GT = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(fy))) = jj
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = GT
	m.G0 = ch + 16
	goto a9
h3:
	Hb = m.G1
	Hc = m.G0
	rc = 32
	a0 = Hc - rc
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = u
	Hd = m.G2
	wn = base.I64_extend_i32_u(Hd+rc) << 32
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = wn | base.I64_extend_i32_u(a0+8)
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = wn | base.I64_extend_i32_u(a0+12)
	He = m.G1
	Fn217(m, He+1375, a0+16, Hb+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h4:
	G7 = m.G1
	G8 = m.G0
	rb = 32
	aZ = G8 - rb
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ak
	G9 = m.G2
	wm = base.I64_extend_i32_u(G9+rb) << 32
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = wm | base.I64_extend_i32_u(aZ+12)
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = wm | base.I64_extend_i32_u(aZ+8)
	Ha = m.G1
	Fn217(m, Ha+33071, aZ+16, G7+528216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	G6 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	jn = G6 + qP
	if uint32(dd) <= uint32(ak) {
		goto bb
	}
	ra = (dd - ak) << 3
	if ra == 0 {
		goto bb
	}
	base.MemoryCopy(m, jn+8, jn, ra)
bb:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = dd + 1
	wl = 255
	*(*int64)(unsafe.Add(a, uint32(jn))) = wk | (base.I64_extend_i32_u(C)&wl<<40 | base.I64_extend_i32_u(B)&wl<<32)
	ta = dV
	tb = q7
	tc = C
	td = B
	te = ak
	fL = dV
	goto a5
h5:
	jm = q9
	goto h6
h7:
	G5 = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = jm
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = G5
	m.G0 = ci + 16
	goto a6
bc:
	al = rn
	am = ro
	an = rp
	ao = rq
	ap = rr
	aq = rs
	ar = rt
	as = ru
	at = 2
	au = C
	X = rv
	goto b
hK:
	fz = 0
	rn = v
	ro = 1
	rp = fz
	rq = fz
	rr = fz
	rs = fz
	rt = v + -1
	ru = B
	rv = 2
	goto bc
h0:
	rl = 1
	rm = 0
	al = v
	am = rl
	an = rm
	ao = ah
	ap = rm
	aq = C + rl
	ar = v + -1
	as = B
	at = 2
	au = C
	X = 3
	goto b
hY:
	rj = 1
	rk = 0
	al = B
	am = rk
	an = rk
	ao = C
	ap = rj
	aq = ah + rj
	ar = B + -1
	as = v
	at = 2
	au = ah
	X = 3
	goto b
hW:
	rh = 1
	ri = 0
	al = C
	am = rh
	an = ri
	ao = ah
	ap = ri
	aq = C + rh
	ar = C + -1
	as = B
	at = 2
	au = C
	X = 3
	goto b
hU:
	rf = 1
	rg = 0
	al = B
	am = rg
	an = rg
	ao = C
	ap = rf
	aq = B + rf
	ar = B + -1
	as = v
	at = 2
	au = B
	X = 3
	goto b
hS:
	jp = 0
	al = B
	am = jp
	an = jp
	ao = ah
	ap = jp
	aq = C + 1
	ar = B + -1
	as = v
	at = 2
	au = C
	X = 3
	goto b
hQ:
	jo = 1
	al = v
	am = jo
	an = 0
	ao = C
	ap = jo
	aq = ah + jo
	ar = v + -1
	as = B
	at = 2
	au = ah
	X = 3
	goto b
hO:
	dX = 0
	rn = B
	ro = dX
	rp = dX
	rq = dX
	rr = dX
	rs = dX
	rt = B + -1
	ru = v
	rv = 2
	goto bc
hM:
	re = 2
	dW = 0
	al = C + 1
	am = re
	an = dW
	ao = dW
	ap = dW
	aq = dW
	ar = C
	as = B
	at = dW
	au = ah
	X = re
	goto b
a2:
	if kt != 0 {
		c9 = kt
		goto u
	}
	kI = iZ
	fM = d
	d6 = c
	kJ = h
	kK = i0
	kL = i1
	kM = da
	dl = i2
	kN = dR
	kO = i3
	goto w
hb:
	de = qM
	E = jb
	a1 = ja
	q = ak
	P = jb
	fC = 1
	ry = 0
	dY = dR
ik:
	rz = ry + 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+2)))
	wo = 255
	mf = base.I64_extend_i32_u(df) & wo
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+1)))
	mg = base.I64_extend_i32_u(dg) & wo
	Hq = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	switch Hq {
	default:
	case 1:
		goto il
	case 2:
		goto im
	}
	if db != 0 {
		goto in
	}
	a9 = de
	j0 = 0
io:
	if fC&1 != 0 {
		goto ip
	}
	if uint32(a9) <= uint32(u) {
		goto iq
	}
	sm = *(*int32)(unsafe.Add(a, uint32(d)+140))
	ba = sm + ag
	di = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if uint32(di) < uint32(q) {
		goto ir
	}
	IP = *(*int32)(unsafe.Add(a, uint32(ba)))
	if di != IP {
		goto bd
	}
	IQ = m.G0
	cs = IQ - 16
	m.G0 = cs
	j1 = 4
	sn = *(*int32)(unsafe.Add(a, uint32(ba)))
	IR = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	so = sn << 1
	if uint32(j1) < uint32(so) {
		goto is
	}
	j2 = j1
it:
	Fn3157(m, cs+j1, sn, IR, j2, 4, 8)
	a = m.M
	IS = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if IS != 1 {
		goto iu
	}
	IT = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	IU = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	Fn257(m, IT, IU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Hp = *(*int32)(unsafe.Add(a, uint32(c)+228))
	js = Hp + fA<<4
	*(*uint8)(unsafe.Add(a, uint32(js)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(js)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(js))) = Uk
	jt = fA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = jt
	if jt != 0 {
		c9 = jt
		goto u
	}
	kI = iZ
	fM = d
	d6 = c
	kJ = h
	kK = i0
	kL = i1
	kM = da
	dl = i2
	kN = dR
	kO = i3
	goto w
hd:
	jr = rx
	goto he
hf:
	Ho = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	*(*int32)(unsafe.Add(a, uint32(fB))) = jr
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = Ho
	m.G0 = cj + 16
	goto a3
iv:
	KG = *(*int32)(unsafe.Add(a, uint32(c)+232))
	kt = KG
	goto a2
d:
	s9 = dY + 3
	if s9 != dR+X*3 {
		de = d2
		E = d3
		a1 = d4
		q = q + 1
		P = d5
		fC = 0
		ry = rz
		dY = s9
		goto ik
	}
	goto iv
il:
	if uint32(E) <= uint32(u) {
		goto iw
	}
	if rz != X {
		goto x
	}
	sJ = a1 + ag
	JL = *(*int32)(unsafe.Add(a, uint32(sJ)+8))
	if uint32(JL) <= uint32(q) {
		goto x
	}
	JM = *(*int32)(unsafe.Add(a, uint32(sJ)+4))
	sK = JM + q<<3
	JN = int32(*(*uint8)(unsafe.Add(a, uint32(sK)+4)))
	if uint32(df&255) < uint32(JN) {
		goto x
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(sK)+5)))
	sL = 255
	if uint32(dg&sL) <= uint32(JO&sL) {
		ta = de
		tb = a1
		tc = df
		td = dg
		te = q
		fL = P
		goto a5
	}
x:
	if V != 0 {
		goto ix
	}
	kn = de
	ko = 0
	aC = P
iy:
	if fC&1 != 0 {
		goto iz
	}
	if uint32(aC) <= uint32(u) {
		goto iA
	}
	sY = *(*int32)(unsafe.Add(a, uint32(d)+140))
	bl = sY + ag
	dk = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(dk) < uint32(q) {
		goto iB
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if dk != Kh {
		goto be
	}
	Ki = m.G0
	cy = Ki - 16
	m.G0 = cy
	kp = 4
	sZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	Kj = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	s0 = sZ << 1
	if uint32(kp) < uint32(s0) {
		goto iC
	}
	kq = kp
iD:
	Fn3157(m, cy+kp, sZ, Kj, kq, 4, 8)
	a = m.M
	Kk = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if Kk != 1 {
		goto iE
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	Km = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	Fn257(m, Kl, Km)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
im:
	if V == 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	if aW == 0 {
		goto iF
	}
	base.MemoryCopy(m, c+288, c+352, aW)
iF:
	Uo = *(*int64)(unsafe.Add(a, uint32(c)+288))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	Je = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if j5 != Je {
		goto bg
	}
	fJ = c + 224
	Jf = m.G0
	ct = Jf - 16
	m.G0 = ct
	j6 = 4
	sy = *(*int32)(unsafe.Add(a, uint32(fJ)))
	Jg = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	sz = sy << 1
	if uint32(j6) < uint32(sz) {
		goto iG
	}
	j7 = j6
iH:
	Fn3157(m, ct+j6, sy, Jg, j7, 4, 16)
	a = m.M
	Jh = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if Jh != 1 {
		goto iI
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	Jj = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	Fn257(m, Ji, Jj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
in:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = rA
	mh = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = rA
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = mh
	rB = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if rB != 0 {
		goto iJ
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(h)))
	if P != Hr {
		goto bh
	}
	Hs = m.G0
	ck = Hs - 16
	m.G0 = ck
	ju = 4
	rC = *(*int32)(unsafe.Add(a, uint32(h)))
	Ht = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rD = rC << 1
	if uint32(ju) < uint32(rD) {
		goto iK
	}
	jv = ju
iL:
	Fn3157(m, ck+ju, rC, Ht, jv, 4, 12)
	a = m.M
	Hu = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if Hu != 1 {
		goto iM
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	Hw = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	Fn257(m, Hv, Hw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	rJ = P + 1
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = rJ
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(jy+P*12)+8)) = rK
	if base.I32_wrap_i64(mh) == rK {
		goto iN
	}
	fE = base.I32_wrap_i64(int64(uint64(mh) >> 32))
iO:
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(fE))) = db
	dZ = rJ
	fF = jy
	rN = 1
	fG = fE
iP:
	jB = rN + -1
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = jB
	rO = fG + jB<<3
	d0 = *(*int32)(unsafe.Add(a, uint32(rO)))
	if uint32(dZ) <= uint32(d0) {
		goto iQ
	}
	rP = d0 * 12
	rQ = *(*int32)(unsafe.Add(a, uint32(fF+rP)+8))
	if rQ == 0 {
		jY = dZ
		sk = fF
		jZ = jB
		sl = fG
		goto bj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(rO)+4))
	F = dZ
	d1 = fF
	jC = 5
	fH = 0
	rR = fG
iR:
	if uint32(F) <= uint32(d0) {
		goto iS
	}
	rS = d1 + rP
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+8))
	if uint32(rT) <= uint32(fH) {
		goto iT
	}
	HN = *(*int32)(unsafe.Add(a, uint32(rS)+4))
	jD = HN + jC
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(jD+-1))))
	rW = *(*int32)(unsafe.Add(a, uint32(jD+-5)))
	if rW == 0 {
		goto iU
	}
	rX = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if rX != 0 {
		goto iV
	}
	HO = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != HO {
		goto bk
	}
	HP = m.G0
	cn = HP - 16
	m.G0 = cn
	jE = 4
	rY = *(*int32)(unsafe.Add(a, uint32(h)))
	HQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rZ = rY << 1
	if uint32(jE) < uint32(rZ) {
		goto iW
	}
	jF = jE
iX:
	Fn3157(m, cn+jE, rY, HQ, jF, 4, 12)
	a = m.M
	HR = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if HR != 1 {
		goto iY
	}
	HS = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	HT = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	Fn257(m, HS, HT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iJ:
	rF = rB + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = rF
	Hy = *(*int32)(unsafe.Add(a, uint32(d)+152))
	Ul = *(*int64)(unsafe.Add(a, uint32(Hy+rF*12)))
	Hz = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if P != Hz {
		goto bl
	}
	HA = m.G0
	cl = HA - 16
	m.G0 = cl
	jw = 4
	rG = *(*int32)(unsafe.Add(a, uint32(h)))
	HB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rH = rG << 1
	if uint32(jw) < uint32(rH) {
		goto iZ
	}
	jx = jw
i0:
	Fn3157(m, cl+jw, rG, HB, jx, 4, 12)
	a = m.M
	HC = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if HC != 1 {
		goto i1
	}
	HD = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	HE = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	Fn257(m, HD, HE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	rE = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(rE+P*12))) = 17179869184
	jy = rE
	goto bi
iK:
	jv = rD
	goto iL
iM:
	Hx = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jv
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Hx
	m.G0 = ck + 16
	goto bh
bl:
	rI = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(rI+P*12))) = Ul
	jy = rI
	goto bi
iZ:
	jx = rH
	goto i0
i1:
	HF = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jx
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = HF
	m.G0 = cl + 16
	goto bl
iN:
	fD = c + 288
	HG = m.G0
	cm = HG - 16
	m.G0 = cm
	jz = 4
	rL = *(*int32)(unsafe.Add(a, uint32(fD)))
	HH = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	rM = rL << 1
	if uint32(jz) < uint32(rM) {
		goto i2
	}
	jA = jz
i3:
	Fn3157(m, cm+jz, rL, HH, jA, 4, 8)
	a = m.M
	HI = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if HI != 1 {
		goto i4
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	HK = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	Fn257(m, HJ, HK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i5:
	HM = *(*int32)(unsafe.Add(a, uint32(c)+292))
	fE = HM
	goto iO
i2:
	jA = rM
	goto i3
i4:
	HL = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(fD))) = jA
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = HL
	m.G0 = cm + 16
	goto i5
i6:
	IM = *(*int32)(unsafe.Add(a, uint32(da)))
	if IM == 0 {
		goto i7
	}
	IN = *(*int32)(unsafe.Add(a, uint32(d)+164))
	m.Env.Free(m, IN)
	a = m.M
i7:
	IO = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = IO
	Un = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(da))) = Un
	a9 = jY
	j0 = P
	goto io
bj:
	if jZ != 0 {
		dZ = jY
		fF = sk
		rN = jZ
		fG = sl
		goto iP
	}
	goto i6
i8:
	IL = *(*int32)(unsafe.Add(a, uint32(c)+296))
	jY = jV
	sk = jW
	jZ = IL
	sl = jX
	goto bj
i9:
	IH = m.G1
	II = m.G0
	sj = 32
	a8 = II - sj
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = dh
	IJ = m.G2
	wt = base.I64_extend_i32_u(IJ+sj) << 32
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = wt | base.I64_extend_i32_u(a8+8)
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = wt | base.I64_extend_i32_u(a8+12)
	IK = m.G1
	Fn217(m, IK+1375, a8+16, IH+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ja:
	ID = m.G1
	IE = m.G0
	si = 32
	a7 = IE - si
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = jJ
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = dh
	IF = m.G2
	ws = base.I64_extend_i32_u(IF+si) << 32
	*(*int64)(unsafe.Add(a, uint32(a7)+24)) = ws | base.I64_extend_i32_u(a7+8)
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = ws | base.I64_extend_i32_u(a7+12)
	IG = m.G1
	Fn217(m, IG+1375, a7+16, ID+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iT:
	Iz = m.G1
	IA = m.G0
	sh = 32
	a6 = IA - sh
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = rT
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = fH
	IB = m.G2
	wr = base.I64_extend_i32_u(IB+sh) << 32
	*(*int64)(unsafe.Add(a, uint32(a6)+24)) = wr | base.I64_extend_i32_u(a6+8)
	*(*int64)(unsafe.Add(a, uint32(a6)+16)) = wr | base.I64_extend_i32_u(a6+12)
	IC = m.G1
	Fn217(m, IC+1375, a6+16, Iz+528280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iS:
	Iv = m.G1
	Iw = m.G0
	sg = 32
	a5 = Iw - sg
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = d0
	Ix = m.G2
	wq = base.I64_extend_i32_u(Ix+sg) << 32
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = wq | base.I64_extend_i32_u(a5+8)
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = wq | base.I64_extend_i32_u(a5+12)
	Iy = m.G1
	Fn217(m, Iy+1375, a5+16, Iv+526636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iQ:
	Ir = m.G1
	Is = m.G0
	sf = 32
	a4 = Is - sf
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = d0
	It = m.G2
	wp = base.I64_extend_i32_u(It+sf) << 32
	*(*int64)(unsafe.Add(a, uint32(a4)+24)) = wp | base.I64_extend_i32_u(a4+8)
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = wp | base.I64_extend_i32_u(a4+12)
	Iu = m.G1
	Fn217(m, Iu+1375, a4+16, Ir+526636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	se = fH + 1
	if rQ == se {
		goto i8
	}
	F = jV
	d1 = jW
	jC = jC + 8
	fH = se
	rR = jX
	goto iR
iU:
	if uint32(F) <= uint32(dh) {
		goto i9
	}
	a3 = d1 + dh*12
	jR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	Ij = *(*int32)(unsafe.Add(a, uint32(a3)))
	if jR != Ij {
		goto bn
	}
	Ik = m.G0
	cr = Ik - 16
	m.G0 = cr
	jS = 4
	sc = *(*int32)(unsafe.Add(a, uint32(a3)))
	Il = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	sd = sc << 1
	if uint32(jS) < uint32(sd) {
		goto jb
	}
	jT = jS
jc:
	Fn3157(m, cr+jS, sc, Il, jT, 4, 8)
	a = m.M
	Im = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if Im != 1 {
		goto jd
	}
	In = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	Io = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	Fn257(m, In, Io)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	jJ = F + 1
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = jJ
	*(*int32)(unsafe.Add(a, uint32(r4+F*12)+8)) = 0
	if uint32(F) < uint32(dh) {
		goto ja
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	a2 = r5 + dh*12
	jK = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	H4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if jK != H4 {
		goto bp
	}
	H5 = m.G0
	cp = H5 - 16
	m.G0 = cp
	jL = 4
	r6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	H6 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	r7 = r6 << 1
	if uint32(jL) < uint32(r7) {
		goto je
	}
	jM = jL
jf:
	Fn3157(m, cp+jL, r6, H6, jM, 4, 8)
	a = m.M
	H7 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if H7 != 1 {
		goto jg
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	H9 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	Fn257(m, H8, H9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iV:
	r1 = rX + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = r1
	HV = *(*int32)(unsafe.Add(a, uint32(d)+152))
	Um = *(*int64)(unsafe.Add(a, uint32(HV+r1*12)))
	HW = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if F != HW {
		jI = d1
		goto bq
	}
	HX = m.G0
	co = HX - 16
	m.G0 = co
	jG = 4
	r2 = *(*int32)(unsafe.Add(a, uint32(h)))
	HY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r3 = r2 << 1
	if uint32(jG) < uint32(r3) {
		goto jh
	}
	jH = jG
ji:
	Fn3157(m, co+jG, r2, HY, jH, 4, 12)
	a = m.M
	HZ = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if HZ != 1 {
		goto jj
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(co)+8))
	H1 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	Fn257(m, H0, H1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	r0 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(r0+F*12))) = 17179869184
	r4 = r0
	goto bo
iW:
	jF = rZ
	goto iX
iY:
	HU = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jF
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = HU
	m.G0 = cn + 16
	goto bk
bq:
	*(*int64)(unsafe.Add(a, uint32(jI+F*12))) = Um
	r4 = jI
	goto bo
jk:
	H3 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	jI = H3
	goto bq
jh:
	jH = r3
	goto ji
jj:
	H2 = *(*int32)(unsafe.Add(a, uint32(co)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jH
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H2
	m.G0 = co + 16
	goto jk
bp:
	Ib = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	jN = Ib + jK<<3
	*(*uint8)(unsafe.Add(a, uint32(jN)+5)) = uint8(rU)
	*(*uint8)(unsafe.Add(a, uint32(jN)+4)) = uint8(rV)
	*(*int32)(unsafe.Add(a, uint32(jN))) = F
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = jK + 1
	jO = *(*int32)(unsafe.Add(a, uint32(c)+296))
	Ic = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if jO != Ic {
		goto br
	}
	fI = c + 288
	Id = m.G0
	cq = Id - 16
	m.G0 = cq
	jP = 4
	r8 = *(*int32)(unsafe.Add(a, uint32(fI)))
	Ie = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	r9 = r8 << 1
	if uint32(jP) < uint32(r9) {
		goto jl
	}
	jQ = jP
jm:
	Fn3157(m, cq+jP, r8, Ie, jQ, 4, 8)
	a = m.M
	If = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if If != 1 {
		goto jn
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	Ih = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	Fn257(m, Ig, Ih)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jo:
	goto bp
je:
	jM = r7
	goto jf
jg:
	Ia = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = jM
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = Ia
	m.G0 = cp + 16
	goto jo
br:
	sa = *(*int32)(unsafe.Add(a, uint32(c)+292))
	sb = sa + jO<<3
	*(*int32)(unsafe.Add(a, uint32(sb)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(sb))) = rW
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = jO + 1
	jV = jJ
	jW = r5
	jX = sa
	goto bm
jl:
	jQ = r9
	goto jm
jn:
	Ii = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(fI))) = jQ
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = Ii
	m.G0 = cq + 16
	goto br
bn:
	Iq = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	jU = Iq + jR<<3
	*(*uint8)(unsafe.Add(a, uint32(jU)+5)) = uint8(rU)
	*(*uint8)(unsafe.Add(a, uint32(jU)+4)) = uint8(rV)
	*(*int32)(unsafe.Add(a, uint32(jU))) = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = jR + 1
	jV = F
	jW = d1
	jX = rR
	goto bm
jb:
	jT = sd
	goto jc
jd:
	Ip = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = jT
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = Ip
	m.G0 = cr + 16
	goto bn
jp:
	Ja = m.G1
	Jb = m.G0
	sx = 32
	be = Jb - sx
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ss
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = q
	Jc = m.G2
	wx = base.I64_extend_i32_u(Jc+sx) << 32
	*(*int64)(unsafe.Add(a, uint32(be)+24)) = wx | base.I64_extend_i32_u(be+8)
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = wx | base.I64_extend_i32_u(be+12)
	Jd = m.G1
	Fn217(m, Jd+1375, be+16, Ja+528232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jq:
	I6 = m.G1
	I7 = m.G0
	sw = 32
	bd = I7 - sw
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = u
	I8 = m.G2
	ww = base.I64_extend_i32_u(I8+sw) << 32
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = ww | base.I64_extend_i32_u(bd+8)
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = ww | base.I64_extend_i32_u(bd+12)
	I9 = m.G1
	Fn217(m, I9+1375, bd+16, I6+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iq:
	I2 = m.G1
	I3 = m.G0
	sv = 32
	bc = I3 - sv
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = u
	I4 = m.G2
	wv = base.I64_extend_i32_u(I4+sv) << 32
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = wv | base.I64_extend_i32_u(bc+8)
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = wv | base.I64_extend_i32_u(bc+12)
	I5 = m.G1
	Fn217(m, I5+1375, bc+16, I2+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	IY = m.G1
	IZ = m.G0
	su = 32
	bb = IZ - su
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = q
	I0 = m.G2
	wu = base.I64_extend_i32_u(I0+su) << 32
	*(*int64)(unsafe.Add(a, uint32(bb)+24)) = wu | base.I64_extend_i32_u(bb+12)
	*(*int64)(unsafe.Add(a, uint32(bb)+16)) = wu | base.I64_extend_i32_u(bb+8)
	I1 = m.G1
	Fn217(m, I1+33071, bb+16, IY+528216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	d2 = a9
	d3 = a9
	d4 = st
	d5 = a9
	goto d
ip:
	if uint32(a9) <= uint32(u) {
		goto jq
	}
	sq = *(*int32)(unsafe.Add(a, uint32(d)+140))
	sr = sq + ag
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+8))
	if uint32(ss) <= uint32(q) {
		goto jp
	}
	IX = *(*int32)(unsafe.Add(a, uint32(sr)+4))
	j4 = IX + q<<3
	*(*uint8)(unsafe.Add(a, uint32(j4)+5)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(j4)+4)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(j4))) = j0
	st = sq
	goto bs
bd:
	IW = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	j3 = IW + q<<3
	if uint32(di) <= uint32(q) {
		goto bt
	}
	sp = (di - q) << 3
	if sp == 0 {
		goto bt
	}
	base.MemoryCopy(m, j3+8, j3, sp)
bt:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = di + 1
	*(*int64)(unsafe.Add(a, uint32(j3))) = mf<<40 | mg<<32 | base.I64_extend_i32_u(j0)
	st = sm
	goto bs
is:
	j2 = so
	goto it
iu:
	IV = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = j2
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = IV
	m.G0 = cs + 16
	goto bd
bf:
	if fC&1 != 0 {
		goto jr
	}
	if uint32(E) <= uint32(u) {
		goto js
	}
	bf = a1 + ag
	dj = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uint32(dj) < uint32(q) {
		goto jt
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dj != Jm {
		goto bu
	}
	Jn = m.G0
	cu = Jn - 16
	m.G0 = cu
	j9 = 4
	sA = *(*int32)(unsafe.Add(a, uint32(bf)))
	Jo = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	sB = sA << 1
	if uint32(j9) < uint32(sB) {
		goto ju
	}
	ka = j9
jv:
	Fn3157(m, cu+j9, sA, Jo, ka, 4, 8)
	a = m.M
	Jp = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if Jp != 1 {
		goto jw
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	Jr = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	Fn257(m, Jq, Jr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Jl = *(*int32)(unsafe.Add(a, uint32(c)+228))
	j8 = Jl + j5<<4
	*(*uint8)(unsafe.Add(a, uint32(j8)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(j8)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(j8))) = Uo
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = j5 + 1
	goto bf
iG:
	j7 = sz
	goto iH
iI:
	Jk = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = j7
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = Jk
	m.G0 = ct + 16
	goto bg
jx:
	JH = m.G1
	JI = m.G0
	sI = 32
	bj = JI - sI
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = sE
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = q
	JJ = m.G2
	wB = base.I64_extend_i32_u(JJ+sI) << 32
	*(*int64)(unsafe.Add(a, uint32(bj)+24)) = wB | base.I64_extend_i32_u(bj+8)
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = wB | base.I64_extend_i32_u(bj+12)
	JK = m.G1
	Fn217(m, JK+1375, bj+16, JH+528232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jy:
	JD = m.G1
	JE = m.G0
	sH = 32
	bi = JE - sH
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = u
	JF = m.G2
	wA = base.I64_extend_i32_u(JF+sH) << 32
	*(*int64)(unsafe.Add(a, uint32(bi)+24)) = wA | base.I64_extend_i32_u(bi+8)
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = wA | base.I64_extend_i32_u(bi+12)
	JG = m.G1
	Fn217(m, JG+1375, bi+16, JD+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
js:
	Jz = m.G1
	JA = m.G0
	sG = 32
	bh = JA - sG
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = u
	JB = m.G2
	wz = base.I64_extend_i32_u(JB+sG) << 32
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = wz | base.I64_extend_i32_u(bh+8)
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = wz | base.I64_extend_i32_u(bh+12)
	JC = m.G1
	Fn217(m, JC+1375, bh+16, Jz+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jt:
	Jv = m.G1
	Jw = m.G0
	sF = 32
	bg = Jw - sF
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = q
	Jx = m.G2
	wy = base.I64_extend_i32_u(Jx+sF) << 32
	*(*int64)(unsafe.Add(a, uint32(bg)+24)) = wy | base.I64_extend_i32_u(bg+12)
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = wy | base.I64_extend_i32_u(bg+8)
	Jy = m.G1
	Fn217(m, Jy+33071, bg+16, Jv+528216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jr:
	if uint32(E) <= uint32(u) {
		goto jy
	}
	sD = a1 + ag
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+8))
	if uint32(sE) <= uint32(q) {
		goto jx
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(sD)+4))
	kc = Ju + q<<3
	*(*uint8)(unsafe.Add(a, uint32(kc)+5)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(kc)+4)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(kc))) = db
	d2 = de
	d3 = E
	d4 = a1
	d5 = P
	goto d
bu:
	Jt = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	kb = Jt + q<<3
	if uint32(dj) <= uint32(q) {
		goto bv
	}
	sC = (dj - q) << 3
	if sC == 0 {
		goto bv
	}
	base.MemoryCopy(m, kb+8, kb, sC)
bv:
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dj + 1
	*(*int64)(unsafe.Add(a, uint32(kb))) = mg<<32 | base.I64_extend_i32_u(db) | mf<<40
	d2 = de
	d3 = E
	d4 = a1
	d5 = P
	goto d
ju:
	ka = sB
	goto jv
jw:
	Js = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ka
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = Js
	m.G0 = cu + 16
	goto bu
iw:
	JP = m.G1
	JQ = m.G0
	sM = 32
	bk = JQ - sM
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = u
	JR = m.G2
	wC = base.I64_extend_i32_u(JR+sM) << 32
	*(*int64)(unsafe.Add(a, uint32(bk)+24)) = wC | base.I64_extend_i32_u(bk+8)
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = wC | base.I64_extend_i32_u(bk+12)
	JS = m.G1
	Fn217(m, JS+1375, bk+16, JP+526636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ix:
	sN = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if sN != 0 {
		goto jz
	}
	JT = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != JT {
		goto bw
	}
	JU = m.G0
	cv = JU - 16
	m.G0 = cv
	kd = 4
	sO = *(*int32)(unsafe.Add(a, uint32(h)))
	JV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sP = sO << 1
	if uint32(kd) < uint32(sP) {
		goto jA
	}
	ke = kd
jB:
	Fn3157(m, cv+kd, sO, JV, ke, 4, 12)
	a = m.M
	JW = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if JW != 1 {
		goto jC
	}
	JX = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	JY = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	Fn257(m, JX, JY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	ki = E + 1
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = ki
	sV = 0
	*(*int32)(unsafe.Add(a, uint32(sU+E*12)+8)) = sV
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	if aW == sV {
		goto jD
	}
	base.MemoryCopy(m, c+288, c+352, aW)
jD:
	Uq = *(*int64)(unsafe.Add(a, uint32(c)+288))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+232))
	J9 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if kj != J9 {
		goto by
	}
	fK = c + 224
	Ka = m.G0
	cx = Ka - 16
	m.G0 = cx
	kk = 4
	sW = *(*int32)(unsafe.Add(a, uint32(fK)))
	Kb = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	sX = sW << 1
	if uint32(kk) < uint32(sX) {
		goto jE
	}
	kl = kk
jF:
	Fn3157(m, cx+kk, sW, Kb, kl, 4, 16)
	a = m.M
	Kc = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if Kc != 1 {
		goto jG
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	Ke = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	Fn257(m, Kd, Ke)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jz:
	sR = sN + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = sR
	J0 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	Up = *(*int64)(unsafe.Add(a, uint32(J0+sR*12)))
	J1 = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if E != J1 {
		kh = a1
		goto bz
	}
	J2 = m.G0
	cw = J2 - 16
	m.G0 = cw
	kf = 4
	sS = *(*int32)(unsafe.Add(a, uint32(h)))
	J3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sT = sS << 1
	if uint32(kf) < uint32(sT) {
		goto jH
	}
	kg = kf
jI:
	Fn3157(m, cw+kf, sS, J3, kg, 4, 12)
	a = m.M
	J4 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if J4 != 1 {
		goto jJ
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	J6 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	Fn257(m, J5, J6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	sQ = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(sQ+E*12))) = 17179869184
	sU = sQ
	goto bx
jA:
	ke = sP
	goto jB
jC:
	JZ = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = ke
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = JZ
	m.G0 = cv + 16
	goto bw
bz:
	*(*int64)(unsafe.Add(a, uint32(kh+E*12))) = Up
	sU = kh
	goto bx
jK:
	J8 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	kh = J8
	goto bz
jH:
	kg = sT
	goto jI
jJ:
	J7 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = kg
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J7
	m.G0 = cw + 16
	goto jK
by:
	Kg = *(*int32)(unsafe.Add(a, uint32(c)+228))
	km = Kg + kj<<4
	*(*uint8)(unsafe.Add(a, uint32(km)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(km)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(km))) = Uq
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = kj + 1
	kn = ki
	ko = E
	aC = ki
	goto iy
jE:
	kl = sX
	goto jF
jG:
	Kf = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	*(*int32)(unsafe.Add(a, uint32(fK))) = kl
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = Kf
	m.G0 = cx + 16
	goto by
jL:
	KC = m.G1
	KD = m.G0
	s8 = 32
	bp = KD - s8
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = s4
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = q
	KE = m.G2
	wG = base.I64_extend_i32_u(KE+s8) << 32
	*(*int64)(unsafe.Add(a, uint32(bp)+24)) = wG | base.I64_extend_i32_u(bp+8)
	*(*int64)(unsafe.Add(a, uint32(bp)+16)) = wG | base.I64_extend_i32_u(bp+12)
	KF = m.G1
	Fn217(m, KF+1375, bp+16, KC+528232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jM:
	Ky = m.G1
	Kz = m.G0
	s7 = 32
	bo = Kz - s7
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = u
	KA = m.G2
	wF = base.I64_extend_i32_u(KA+s7) << 32
	*(*int64)(unsafe.Add(a, uint32(bo)+24)) = wF | base.I64_extend_i32_u(bo+8)
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = wF | base.I64_extend_i32_u(bo+12)
	KB = m.G1
	Fn217(m, KB+1375, bo+16, Ky+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iA:
	Ku = m.G1
	Kv = m.G0
	s6 = 32
	bn = Kv - s6
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = u
	Kw = m.G2
	wE = base.I64_extend_i32_u(Kw+s6) << 32
	*(*int64)(unsafe.Add(a, uint32(bn)+24)) = wE | base.I64_extend_i32_u(bn+8)
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = wE | base.I64_extend_i32_u(bn+12)
	Kx = m.G1
	Fn217(m, Kx+1375, bn+16, Ku+528200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iB:
	Kq = m.G1
	Kr = m.G0
	s5 = 32
	bm = Kr - s5
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = q
	Ks = m.G2
	wD = base.I64_extend_i32_u(Ks+s5) << 32
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = wD | base.I64_extend_i32_u(bm+12)
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = wD | base.I64_extend_i32_u(bm+8)
	Kt = m.G1
	Fn217(m, Kt+33071, bm+16, Kq+528216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iz:
	if uint32(aC) <= uint32(u) {
		goto jM
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	s3 = s2 + ag
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+8))
	if uint32(s4) <= uint32(q) {
		goto jL
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(s3)+4))
	ks = Kp + q<<3
	*(*uint8)(unsafe.Add(a, uint32(ks)+5)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(ks)+4)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(ks))) = ko
	d2 = kn
	d3 = aC
	d4 = s2
	d5 = aC
	goto d
be:
	Ko = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	kr = Ko + q<<3
	if uint32(dk) <= uint32(q) {
		goto bA
	}
	s1 = (dk - q) << 3
	if s1 == 0 {
		goto bA
	}
	base.MemoryCopy(m, kr+8, kr, s1)
bA:
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = dk + 1
	*(*int64)(unsafe.Add(a, uint32(kr))) = mf<<40 | mg<<32 | base.I64_extend_i32_u(ko)
	d2 = kn
	d3 = aC
	d4 = sY
	d5 = aC
	goto d
iC:
	kq = s0
	goto iD
iE:
	Kn = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	*(*int32)(unsafe.Add(a, uint32(bl))) = kq
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = Kn
	m.G0 = cy + 16
	goto be
hC:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ku
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = gI | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = gI | base.I64_extend_i32_u(x+8)
	KR = m.G1
	Fn217(m, KR+1881, x+16, kv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ku
	KP = m.G2
	wI = base.I64_extend_i32_u(KP+32) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = wI | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = wI | base.I64_extend_i32_u(x+8)
	KQ = m.G1
	Fn217(m, KQ+1881, x+16, kv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hw:
	ti = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if ti != 0 {
		goto jN
	}
	KS = *(*int32)(unsafe.Add(a, uint32(h)))
	if N != KS {
		ky = fv
		goto bB
	}
	KT = m.G0
	cz = KT - 16
	m.G0 = cz
	kw = 4
	tj = *(*int32)(unsafe.Add(a, uint32(h)))
	KU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tk = tj << 1
	if uint32(kw) < uint32(tk) {
		goto jO
	}
	kx = kw
jP:
	Fn3157(m, cz+kw, tj, KU, kx, 4, 12)
	a = m.M
	KV = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if KV != 1 {
		goto jQ
	}
	KW = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	KX = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	Fn257(m, KW, KX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	tp = 1
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = N + tp
	tq = 0
	*(*int32)(unsafe.Add(a, uint32(to+N*12)+8)) = tq
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 0
	tr = V << (uint(tp) % 32)
	if tr == tq {
		goto jR
	}
	base.MemoryCopy(m, c+416, c+352, tr)
jR:
	Us = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*uint8)(unsafe.Add(a, uint32(ce)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(ce))) = Us
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = c9
	K9 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ts = N
	kC = K9
	kD = c9
	goto hx
jN:
	tl = ti + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = tl
	K0 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	Ur = *(*int64)(unsafe.Add(a, uint32(K0+tl*12)))
	K1 = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if N != K1 {
		kB = fv
		goto bD
	}
	K2 = m.G0
	cA = K2 - 16
	m.G0 = cA
	kz = 4
	tm = *(*int32)(unsafe.Add(a, uint32(h)))
	K3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tn = tm << 1
	if uint32(kz) < uint32(tn) {
		goto jS
	}
	kA = kz
jT:
	Fn3157(m, cA+kz, tm, K3, kA, 4, 12)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if K4 != 1 {
		goto jU
	}
	K5 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	K6 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	Fn257(m, K5, K6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int64)(unsafe.Add(a, uint32(ky+N*12))) = 17179869184
	to = ky
	goto bC
jV:
	KZ = *(*int32)(unsafe.Add(a, uint32(d)+140))
	ky = KZ
	goto bB
jO:
	kx = tk
	goto jP
jQ:
	KY = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = kx
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = KY
	m.G0 = cz + 16
	goto jV
bD:
	*(*int64)(unsafe.Add(a, uint32(kB+N*12))) = Ur
	to = kB
	goto bC
jW:
	K8 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	kB = K8
	goto bD
jS:
	kA = tn
	goto jT
jU:
	K7 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = kA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K7
	m.G0 = cA + 16
	goto jW
a4:
	Li = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kH = Li + kE<<3
	*(*uint8)(unsafe.Add(a, uint32(kH)+5)) = uint8(qK)
	*(*uint8)(unsafe.Add(a, uint32(kH)+4)) = uint8(dS)
	*(*int32)(unsafe.Add(a, uint32(kH))) = ts
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = kE + 1
	if kD != 0 {
		c9 = kD
		goto u
	}
	kI = iZ
	fM = d
	d6 = c
	kJ = h
	kK = i0
	kL = i1
	kM = da
	dl = i2
	kN = dR
	kO = i3
	goto w
hy:
	kG = tu
	goto hz
hA:
	Lh = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	*(*int32)(unsafe.Add(a, uint32(br))) = kG
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = Lh
	m.G0 = cB + 16
	goto a4
jX:
	Fn194(m, 4, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	ty = Fn252(m, d7, 4)
	a = m.M
	if ty == 0 {
		goto jX
	}
	tz = af
	kP = ty
	goto gf
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fS
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	Mp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Mp + 1
	f = b
	goto a
gi:
	Mm = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(Mm)
	k2 = m.G1
	Mn = m.G0
	aw = Mn - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(aw))) = k2 + 475794
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = k2 + 527292
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = b + 352
	tP = m.G2
	wN = 32
	tQ = 8
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = base.I64_extend_i32_u(tP+28)<<(uint(wN)%64) | base.I64_extend_i32_u(aw+tQ)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = base.I64_extend_i32_u(tP+tQ)<<(uint(wN)%64) | base.I64_extend_i32_u(aw)
	Mo = m.G1
	Fn217(m, Mo+3518, aw+16, k2+529608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	Mj = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(Mj)
	k1 = m.G1
	Mk = m.G0
	av = Mk - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(av))) = k1 + 475794
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = k1 + 527292
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = b + 352
	tN = m.G2
	wM = 32
	tO = 8
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = base.I64_extend_i32_u(tN+28)<<(uint(wM)%64) | base.I64_extend_i32_u(av+tO)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = base.I64_extend_i32_u(tN+tO)<<(uint(wM)%64) | base.I64_extend_i32_u(av)
	Ml = m.G1
	Fn217(m, Ml+3518, av+16, k1+529624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	LT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if LT != 0 {
		goto jY
	}
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	LU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = LU + kX<<3
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	LV = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if fS != LV {
		goto bF
	}
	fT = l1 + 52
	LW = m.G0
	cD = LW - 16
	m.G0 = cD
	kY = 4
	tI = *(*int32)(unsafe.Add(a, uint32(fT)))
	LX = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	tJ = tI << 1
	if uint32(kY) < uint32(tJ) {
		goto jZ
	}
	kZ = kY
j0:
	Fn3157(m, cD+kY, tI, LX, kZ, 4, 16)
	a = m.M
	LY = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if LY != 1 {
		goto j1
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	L0 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	Fn257(m, LZ, L0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j2:
	kX = kW
	goto aV
aW:
	kV = kU + fQ
	*(*int32)(unsafe.Add(a, uint32(kV))) = dN
	*(*uint8)(unsafe.Add(a, uint32(kV+5))) = uint8(tE)
	*(*uint8)(unsafe.Add(a, uint32(kV+4))) = uint8(tD)
	kW = kQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kW
	tH = 8
	if kR+tH != aS+d7 {
		fQ = fQ + tH
		kQ = kW
		tC = kU
		goto gg
	}
	goto j2
j3:
	LS = *(*int32)(unsafe.Add(a, uint32(b)+420))
	kU = LS
	goto aW
gj:
	kT = tG
	goto gk
gl:
	LR = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	*(*int32)(unsafe.Add(a, uint32(fR))) = kT
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = LR
	m.G0 = cC + 16
	goto j3
jY:
	Mf = m.G1
	Mg = m.G0
	fU = Mg - 16
	m.G0 = fU
	Mh = m.G2
	*(*int64)(unsafe.Add(a, uint32(fU))) = base.I64_extend_i32_u(Mh+68)<<32 | base.I64_extend_i32_u(fU+15)
	Mi = m.G1
	Fn217(m, Mi+3861, fU, Mf+529432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	tK = 1
	tL = fS + tK
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = tL
	Mb = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k0 = Mb + fS<<4
	*(*int32)(unsafe.Add(a, uint32(k0)+12)) = kX
	*(*int64)(unsafe.Add(a, uint32(k0)+4)) = Uu
	*(*int32)(unsafe.Add(a, uint32(k0))) = 2
	Mc = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Mc != tK {
		goto bE
	}
	Md = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	tM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Md+tL<<4) <= uint32(tM) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = tM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Me = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Me + 1
	f = b
	goto a
jZ:
	kZ = tJ
	goto j0
j1:
	Ma = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	*(*int32)(unsafe.Add(a, uint32(fT))) = kZ
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = Ma
	m.G0 = cD + 16
	goto bF
gc:
	UD = *(*int64)(unsafe.Add(a, uint32(g)+352))
	*(*int64)(unsafe.Add(a, uint32(g)+288)) = UD
	MC = *(*int32)(unsafe.Add(a, uint32(g)+360))
	*(*int32)(unsafe.Add(a, uint32(g)+296)) = MC
	MD = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if MD != 0 {
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = -1
	ME = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if ME != 0 {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = -1
	MF = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if MF != 0 {
		goto bG
	}
	fX = e + 188
	MG = m.G0
	cE = MG - 16
	m.G0 = cE
	k3 = 4
	tS = *(*int32)(unsafe.Add(a, uint32(fX)))
	MH = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	tT = tS << 1
	if uint32(k3) < uint32(tT) {
		goto j6
	}
	k4 = k3
j7:
	Fn3157(m, cE+k3, tS, MH, k4, 4, 8)
	a = m.M
	MI = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if MI != 1 {
		goto j8
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	MK = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	Fn257(m, MJ, MK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	My = m.G1
	Mz = m.G0
	fW = Mz - 16
	m.G0 = fW
	MA = m.G2
	*(*int64)(unsafe.Add(a, uint32(fW))) = base.I64_extend_i32_u(MA+68)<<32 | base.I64_extend_i32_u(fW+15)
	MB = m.G1
	Fn217(m, MB+3861, fW, My+529560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	Mu = m.G1
	Mv = m.G0
	fV = Mv - 16
	m.G0 = fV
	Mw = m.G2
	*(*int64)(unsafe.Add(a, uint32(fV))) = base.I64_extend_i32_u(Mw+68)<<32 | base.I64_extend_i32_u(fV+15)
	Mx = m.G1
	Fn217(m, Mx+3861, fV, Mu+529576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j4:
	NA = m.G1
	NB = m.G0
	f7 = NB - 16
	m.G0 = f7
	NC = m.G2
	*(*int64)(unsafe.Add(a, uint32(f7))) = base.I64_extend_i32_u(NC+68)<<32 | base.I64_extend_i32_u(f7+15)
	ND = m.G1
	Fn217(m, ND+3861, f7, NA+526668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j5:
	Nw = m.G1
	Nx = m.G0
	f6 = Nx - 16
	m.G0 = f6
	Ny = m.G2
	*(*int64)(unsafe.Add(a, uint32(f6))) = base.I64_extend_i32_u(Ny+68)<<32 | base.I64_extend_i32_u(f6+15)
	Nz = m.G1
	Fn217(m, Nz+3861, f6, Nw+526652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	MM = *(*int32)(unsafe.Add(a, uint32(e)+192))
	*(*int64)(unsafe.Add(a, uint32(MM))) = 1
	MN = *(*int32)(unsafe.Add(a, uint32(e)+144))
	fY = e + 204
	fZ = e + 188
	tU = 1
	f0 = MN
j9:
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = tV
	MO = *(*int32)(unsafe.Add(a, uint32(e)+192))
	tW = MO + tV<<3
	f1 = *(*int32)(unsafe.Add(a, uint32(tW)))
	if uint32(f0) <= uint32(f1) {
		ud = f0
		ue = f1
		goto bH
	}
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+4))
	MP = *(*int32)(unsafe.Add(a, uint32(e)+140))
	tY = MP + f1*12
	MQ = *(*int32)(unsafe.Add(a, uint32(tY)+8))
	if uint32(MQ) <= uint32(tX) {
		ug = f0
		goto bI
	}
	f2 = tX
	tZ = tY
	k5 = f1
ka:
	MR = *(*int32)(unsafe.Add(a, uint32(tZ)+4))
	f3 = MR + f2<<3
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+5)))
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+212))
	MU = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if k6 != MU {
		goto bJ
	}
	MV = m.G0
	cF = MV - 16
	m.G0 = cF
	k7 = 4
	t0 = *(*int32)(unsafe.Add(a, uint32(fY)))
	MW = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	t1 = t0 << 1
	if uint32(k7) < uint32(t1) {
		goto kb
	}
	k8 = k7
kc:
	t2 = 1
	Fn3157(m, cF+k7, t0, MW, k8, t2, 2)
	a = m.M
	MX = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if MX != t2 {
		goto kd
	}
	MY = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	MZ = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	Fn257(m, MY, MZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ke:
	goto bG
j6:
	k4 = tT
	goto j7
j8:
	ML = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	*(*int32)(unsafe.Add(a, uint32(fX))) = k4
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = ML
	m.G0 = cE + 16
	goto ke
bK:
	Nk = *(*int32)(unsafe.Add(a, uint32(e)+200))
	uj = 1
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = Nk + uj
	Nl = *(*int32)(unsafe.Add(a, uint32(e)+184))
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = Nl + uj
	if le == -2 {
		goto kf
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(g)+408))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = Nm
	UL = *(*int64)(unsafe.Add(a, uint32(g)+400))
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(g)+392))
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(g)+384))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = UN
	UO = *(*int64)(unsafe.Add(a, uint32(g)+376))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(g)+368))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(g)+360))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(g)+352))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = UR
	*(*int32)(unsafe.Add(a, uint32(i))) = le
	goto gd
kg:
	le = -2
	goto bK
bI:
	uh = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if uh == 0 {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = uh + -1
kh:
	ui = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if ui != 0 {
		tU = ui
		f0 = ug
		goto j9
	}
	goto kg
bH:
	Ng = m.G1
	Nh = m.G0
	uf = 32
	bv = Nh - uf
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = ud
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = ue
	Ni = m.G2
	wO = base.I64_extend_i32_u(Ni+uf) << 32
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = wO | base.I64_extend_i32_u(bv+8)
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = wO | base.I64_extend_i32_u(bv+12)
	Nj = m.G1
	Fn217(m, Nj+1375, bv+16, Ng+526636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	M1 = *(*int32)(unsafe.Add(a, uint32(e)+208))
	t3 = 1
	t4 = M1 + k6<<(uint(t3)%32)
	*(*uint8)(unsafe.Add(a, uint32(t4)+1)) = uint8(MS)
	*(*uint8)(unsafe.Add(a, uint32(t4))) = uint8(MT)
	t5 = k6 + t3
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = t5
	M2 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if M2 == 0 {
		goto ki
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	M3 = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if k9 != M3 {
		goto bL
	}
	M4 = m.G0
	cG = M4 - 16
	m.G0 = cG
	la = 4
	t6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	M5 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	t7 = t6 << 1
	if uint32(la) < uint32(t7) {
		goto kj
	}
	lb = la
kk:
	Fn3157(m, cG+la, t6, M5, lb, 4, 8)
	a = m.M
	M6 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if M6 != 1 {
		goto kl
	}
	M7 = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	M8 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	Fn257(m, M7, M8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
km:
	goto bJ
kb:
	k8 = t1
	goto kc
kd:
	M0 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	*(*int32)(unsafe.Add(a, uint32(fY))) = k8
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = M0
	m.G0 = cF + 16
	goto km
bM:
	ld = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if uint32(ld) <= uint32(d8) {
		ud = ld
		ue = d8
		goto bH
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(e)+140))
	uc = Ne + d8*12
	Nf = *(*int32)(unsafe.Add(a, uint32(uc)+8))
	if uint32(Nf) <= uint32(lc) {
		ug = ld
		goto bI
	}
	f2 = lc
	tZ = uc
	k5 = d8
	goto ka
ki:
	Nc = *(*int32)(unsafe.Add(a, uint32(e)+208))
	Fn3541(m, g+416, g+288, Nc, t5)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(g)+416))
	if ua == -2 {
		goto kn
	}
	Nd = *(*int32)(unsafe.Add(a, uint32(g)+476))
	*(*int32)(unsafe.Add(a, uint32(g)+408)) = Nd
	UE = *(*int64)(unsafe.Add(a, uint32(g)+468))
	*(*int64)(unsafe.Add(a, uint32(g)+400)) = UE
	UF = *(*int64)(unsafe.Add(a, uint32(g)+460))
	*(*int64)(unsafe.Add(a, uint32(g)+392)) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(g)+452))
	*(*int64)(unsafe.Add(a, uint32(g)+384)) = UG
	UH = *(*int64)(unsafe.Add(a, uint32(g)+444))
	*(*int64)(unsafe.Add(a, uint32(g)+376)) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(g)+436))
	*(*int64)(unsafe.Add(a, uint32(g)+368)) = UI
	UJ = *(*int64)(unsafe.Add(a, uint32(g)+428))
	*(*int64)(unsafe.Add(a, uint32(g)+360)) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(g)+420))
	*(*int64)(unsafe.Add(a, uint32(g)+352)) = UK
	le = ua
	goto bK
bL:
	Na = *(*int32)(unsafe.Add(a, uint32(e)+192))
	t8 = Na + k9<<3
	t9 = 1
	*(*int32)(unsafe.Add(a, uint32(t8)+4)) = f2 + t9
	*(*int32)(unsafe.Add(a, uint32(t8))) = k5
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = k9 + t9
	Nb = *(*int32)(unsafe.Add(a, uint32(f3)))
	lc = 0
	d8 = Nb
	goto bM
kj:
	lb = t7
	goto kk
kl:
	M9 = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = lb
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = M9
	m.G0 = cG + 16
	goto bL
kn:
	ub = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if ub == 0 {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = ub + -1
ko:
	lc = f2 + 1
	d8 = k5
	goto bM
kf:
	f4 = g + 288
	Nn = m.G0
	t = Nn - 80
	m.G0 = t
	Fn3546(m, t+16, f4, 0)
	a = m.M
	No = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if No == -2 {
		goto kp
	}
	US = *(*int64)(unsafe.Add(a, uint32(t)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = US
	UT = *(*int64)(unsafe.Add(a, uint32(t)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = UT
	UU = *(*int64)(unsafe.Add(a, uint32(t)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = UU
	UV = *(*int64)(unsafe.Add(a, uint32(t)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = UY
	UZ = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = UZ
bN:
	m.G0 = t + 80
	Nt = *(*int32)(unsafe.Add(a, uint32(e)+96))
	lh = 1
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = Nt + lh
	Nu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Nu + lh
	Nv = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = Nv + lh
	f = g
	goto a
kq:
	uo = m.G1
	Fn296(m, uo+207743, 57, uo+530552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kr:
	un = 0
	lg = m.G1
	Fn2365(m, un, t+16, lg+461716, un, lg, lg+530568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kp:
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(f5)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = uk
	if uk != 1 {
		goto kr
	}
	lf = *(*int32)(unsafe.Add(a, uint32(f5)+24))
	Np = int32(*(*uint8)(unsafe.Add(a, uint32(lf)+12)))
	if Np == 1 {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+28)) = 0
	U0 = *(*int64)(unsafe.Add(a, uint32(lf)))
	*(*int64)(unsafe.Add(a, uint32(t))) = U0
	Nq = *(*int32)(unsafe.Add(a, uint32(lf)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Nq
	Nr = *(*int32)(unsafe.Add(a, uint32(f4)))
	Fn3547(m, t+16, Nr, f5, t)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, uint32(t)+20))
	um = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if um != -2 {
		U1 = *(*int64)(unsafe.Add(a, uint32(t)+72))
		*(*int64)(unsafe.Add(a, uint32(i)+56)) = U1
		U2 = *(*int64)(unsafe.Add(a, uint32(t)+64))
		*(*int64)(unsafe.Add(a, uint32(i)+48)) = U2
		U3 = *(*int64)(unsafe.Add(a, uint32(t)+56))
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = U3
		U4 = *(*int64)(unsafe.Add(a, uint32(t)+48))
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = U4
		U5 = *(*int64)(unsafe.Add(a, uint32(t)+40))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = U5
		U6 = *(*int64)(unsafe.Add(a, uint32(t)+32))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = U6
		U7 = *(*int64)(unsafe.Add(a, uint32(t)+24))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = U7
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = ul
		*(*int32)(unsafe.Add(a, uint32(i))) = um
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ul
	*(*int32)(unsafe.Add(a, uint32(i))) = -2
	Ns = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Ns
	goto bN
e:
	Po = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = Po + 1
	f = b
	goto a
bO:
	NZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	uA = NZ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = uA
	if uA != 0 {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	N0 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dm != N0 {
		uD = uy
		goto bP
	}
	ga = l1 + 52
	N1 = m.G0
	cI = N1 - 16
	m.G0 = cI
	lo = 4
	uB = *(*int32)(unsafe.Add(a, uint32(ga)))
	N2 = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	uC = uB << 1
	if uint32(lo) < uint32(uC) {
		goto kt
	}
	lp = lo
ku:
	Fn3157(m, cI+lo, uB, N2, lp, 4, 16)
	a = m.M
	N3 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if N3 != 1 {
		goto kv
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	N5 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	Fn257(m, N4, N5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	NV = m.G1
	NW = m.G0
	f9 = NW - 16
	m.G0 = f9
	NX = m.G2
	*(*int64)(unsafe.Add(a, uint32(f9))) = base.I64_extend_i32_u(NX+68)<<32 | base.I64_extend_i32_u(f9+15)
	NY = m.G1
	Fn217(m, NY+3861, f9, NV+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	uw = 1
	dm = bw + uw
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dm
	NS = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ux = NS + bw<<4
	*(*int64)(unsafe.Add(a, uint32(ux)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(ux))) = 6
	uy = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if uy != uw {
		goto bO
	}
	NT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	uz = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(NT+dm<<4) <= uint32(uz) {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = uz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	NU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = NU + 1
	goto e
f7:
	ln = uv
	goto f8
f9:
	NR = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ln
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = NR
	m.G0 = cH + 16
	goto aP
ks:
	Pk = m.G1
	Pl = m.G0
	gh = Pl - 16
	m.G0 = gh
	Pm = m.G2
	*(*int64)(unsafe.Add(a, uint32(gh))) = base.I64_extend_i32_u(Pm+68)<<32 | base.I64_extend_i32_u(gh+15)
	Pn = m.G1
	Fn217(m, Pn+3861, gh, Pk+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	uE = bw + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = uE
	N8 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(N8+dm<<4))) = 0
	if uD == 0 {
		goto bQ
	}
	N9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	uF = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(N9+uE<<4) <= uint32(uF) {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = uF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Oa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Oa + 1
	goto e
kw:
	N7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	uD = N7
	goto bP
kt:
	lp = uC
	goto ku
kv:
	N6 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	*(*int32)(unsafe.Add(a, uint32(ga))) = lp
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = N6
	m.G0 = cI + 16
	goto kw
bQ:
	Ob = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Ob + 1
	Y = l1 + 36
	uG = b + 289
	gb = l1 + 52
	uH = 0
	gc = aS
kx:
	Oc = *(*int32)(unsafe.Add(a, uint32(gc)))
	Od = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	Fn3539(m, b+352, Oc, Od)
	a = m.M
	uI = gc + 8
	lq = uH
ky:
	Fn3540(m, b+224, b+352)
	a = m.M
	Oe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if Oe == 255 {
		goto kz
	}
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(Of)
	wP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = wP
	uJ = uG + base.I32_wrap_i64(wP)<<1&254
	uK = dm
	uL = uG
	lr = lq
kA:
	wQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+228)))
	if wQ == 0 {
		goto kB
	}
	Og = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	Oh = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+236)))
	cJ = uL
	dn = uK
kC:
	wR = base.I64_extend_i32_u(dn)
	mi = 1099511628211
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	wS = 255
	wT = base.I64_extend_i32_u(uM) & wS
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+1))))
	wU = base.I64_extend_i32_u(uN) & wS
	U8 = base.I64_rem_u_s((((wR^-3750763034362895579)*mi^wT)*mi^wU)*mi, wQ)
	ls = base.I32_wrap_i64(U8)
	uO = ls << 4
	eb = Og + uO
	Oi = int32(*(*uint16)(unsafe.Add(a, uint32(eb)+12)))
	if Oi != Oh&65535 {
		goto k
	}
	Oj = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+4)))
	if uM&255 != Oj {
		goto k
	}
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+5)))
	if uN&255 != Ok {
		goto k
	}
	Ol = *(*int32)(unsafe.Add(a, uint32(eb)))
	if dn != Ol {
		goto k
	}
	uP = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if cJ+0 != uJ {
		cJ = cJ + 2
		dn = uP
		goto kC
	}
	u3 = lr
	gf = uP
kD:
	O2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if O2 != 0 {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	lB = b + 416
	lC = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if uint32(lC) <= uint32(bw) {
		goto kF
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	u4 = 4
	O4 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = O4 + bw<<(uint(u4)%32)
	O5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch O5 {
	default:
		u8 = u4
	case 2:
		goto kG
	case 4, 5:
		goto kH
	case 6:
		goto kI
	case 7:
		goto kJ
	case 8, 9:
		goto y
	}
kK:
	*(*int32)(unsafe.Add(a, uint32(aa+u8))) = gf
y:
	*(*int32)(unsafe.Add(a, uint32(lB))) = -2
kL:
	Pc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Pc + 1
	Pd = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Pd == -2 {
		goto kM
	}
	Vh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Vl
	Vm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Vm
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Vn
	Vo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vo
bR:
	Pe = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if Pe == 0 {
		goto e
	}
	Pf = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.Env.Free(m, Pf)
	a = m.M
	goto e
kN:
	Pg = m.G1
	Ph = m.G0
	gg = Ph - 16
	m.G0 = gg
	Pi = m.G2
	*(*int64)(unsafe.Add(a, uint32(gg))) = base.I64_extend_i32_u(Pi+68)<<32 | base.I64_extend_i32_u(gg+15)
	Pj = m.G1
	Fn217(m, Pj+3861, gg, Pg+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kE:
	goto kN
kM:
	lq = u3
	goto ky
kz:
	O0 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if O0 == 0 {
		goto kO
	}
	O1 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.Env.Free(m, O1)
	a = m.M
kO:
	if uI != fd {
		uH = lq
		gc = uI
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto e
kP:
	OW = m.G1
	OX = m.G0
	ge = OX - 16
	m.G0 = ge
	OY = m.G2
	*(*int64)(unsafe.Add(a, uint32(ge))) = base.I64_extend_i32_u(OY+68)<<32 | base.I64_extend_i32_u(ge+15)
	OZ = m.G1
	Fn217(m, OZ+3861, ge, OW+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kQ:
	OS = m.G1
	OT = m.G0
	gd = OT - 16
	m.G0 = gd
	OU = m.G2
	*(*int64)(unsafe.Add(a, uint32(gd))) = base.I64_extend_i32_u(OU+68)<<32 | base.I64_extend_i32_u(gd+15)
	OV = m.G1
	Fn217(m, OV+3861, gd, OS+529800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kR:
	OO = m.G1
	OP = m.G0
	u2 = 32
	bx = OP - u2
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = u1
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = ls
	OQ = m.G2
	wW = base.I64_extend_i32_u(OQ+u2) << 32
	*(*int64)(unsafe.Add(a, uint32(bx)+24)) = wW | base.I64_extend_i32_u(bx+8)
	*(*int64)(unsafe.Add(a, uint32(bx)+16)) = wW | base.I64_extend_i32_u(bx+12)
	OR = m.G1
	Fn217(m, OR+1375, bx+16, OO+529688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Oo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Oo != 0 {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	wV = wU<<40 | wT<<32
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Op = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ai != Op {
		goto bS
	}
	Oq = m.G0
	cK = Oq - 16
	m.G0 = cK
	lt = 4
	uQ = *(*int32)(unsafe.Add(a, uint32(gb)))
	Or = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	uR = uQ << 1
	if uint32(lt) < uint32(uR) {
		goto kS
	}
	lu = lt
kT:
	Fn3157(m, cK+lt, uQ, Or, lu, 4, 16)
	a = m.M
	Os = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if Os != 1 {
		goto kU
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	Ou = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	Fn257(m, Ot, Ou)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kB:
	Om = m.G1
	On = m.G1
	Fn217(m, On+76458, 115, Om+529672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	lv = 1
	uS = ai + lv
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = uS
	Ow = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	uT = Ow + ai<<4
	*(*int64)(unsafe.Add(a, uint32(uT)+4)) = wV
	*(*int32)(unsafe.Add(a, uint32(uT))) = lv
	Ox = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Ox != lv {
		goto bT
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	uU = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Oy+uS<<4) <= uint32(uU) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lr
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = uU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Oz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Oz + 1
	goto bR
kS:
	lu = uR
	goto kT
kU:
	Ov = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	*(*int32)(unsafe.Add(a, uint32(gb))) = lu
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = Ov
	m.G0 = cK + 16
	goto bS
bT:
	OA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	uV = OA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = uV
	if uV != 0 {
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	lw = b + 416
	lx = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if uint32(lx) <= uint32(ai) {
		goto kV
	}
	OB = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	uW = 4
	OC = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	Z = OC + ai<<(uint(uW)%32)
	OD = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch OD {
	default:
		u0 = uW
	case 2:
		goto kW
	case 4, 5:
		goto kX
	case 6:
		goto kY
	case 7:
		goto kZ
	case 8, 9:
		goto z
	}
k0:
	*(*int32)(unsafe.Add(a, uint32(Z+u0))) = dn
z:
	*(*int32)(unsafe.Add(a, uint32(lw))) = -2
k1:
	OK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = OK + 1
	OL = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if OL == -2 {
		goto k2
	}
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Va
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Vc
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ve
	Vf = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vg
	goto bR
kX:
	u0 = 12
	goto k0
bU:
	uY = OB + 4
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = uY
	OJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if OJ == 0 {
		goto z
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if uint32(uY+lx<<4) <= uint32(uZ) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(lw)+4)) = uZ
	*(*int32)(unsafe.Add(a, uint32(lw))) = 38
	goto k1
kZ:
	lz = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	OH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if lz != OH {
		goto k3
	}
	Fn3179(m, Z+4)
	a = m.M
k3:
	OI = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(OI+lz<<2))) = dn
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = lz + 1
	goto bU
kY:
	ly = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	OF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ly != OF {
		goto k4
	}
	Fn3179(m, Z+4)
	a = m.M
k4:
	OG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(OG+ly<<2))) = dn
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ly + 1
	goto bU
kW:
	uX = m.G1
	Fn217(m, uX+208293, 73, uX+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kV:
	OE = m.G1
	Fn234(m, ai, lx, OE+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k2:
	u1 = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if uint32(u1) <= uint32(ls) {
		goto kR
	}
	OM = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	lA = OM + uO
	ON = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+236)))
	*(*uint16)(unsafe.Add(a, uint32(lA)+12)) = uint16(ON)
	*(*int32)(unsafe.Add(a, uint32(lA)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(lA))) = wV | wR
	if cJ != uJ {
		uK = ai
		uL = cJ + 2
		lr = ai
		goto kA
	}
	u3 = ai
	gf = ai
	goto kD
kH:
	u8 = 12
	goto kK
bV:
	u6 = O3 + 4
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = u6
	Pb = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Pb == 0 {
		goto y
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if uint32(u6+lC<<4) <= uint32(u7) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(lB)+4)) = u7
	*(*int32)(unsafe.Add(a, uint32(lB))) = 38
	goto kL
kJ:
	lE = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	O9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if lE != O9 {
		goto k5
	}
	Fn3179(m, aa+4)
	a = m.M
k5:
	Pa = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(Pa+lE<<2))) = gf
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = lE + 1
	goto bV
kI:
	lD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	O7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if lD != O7 {
		goto k6
	}
	Fn3179(m, aa+4)
	a = m.M
k6:
	O8 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(O8+lD<<2))) = gf
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = lD + 1
	goto bV
kG:
	u5 = m.G1
	Fn217(m, u5+208293, 73, u5+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kF:
	O6 = m.G1
	Fn234(m, bw, lC, O6+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	P6 = m.G1
	P7 = m.G0
	gq = P7 - 16
	m.G0 = gq
	P8 = m.G2
	*(*int64)(unsafe.Add(a, uint32(gq))) = base.I64_extend_i32_u(P8+68)<<32 | base.I64_extend_i32_u(gq+15)
	P9 = m.G1
	Fn217(m, P9+3861, gq, P6+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	vc = 1
	vd = ec + vc
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = vd
	Pz = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(Pz+ec<<4))) = 0
	PA = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if PA != vc {
		goto bW
	}
	PB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ve = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(PB+vd<<4) <= uint32(ve) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ve
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	PC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = PC + 1
	f = b
	goto a
f3:
	lG = vb
	goto f4
f5:
	Py = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	*(*int32)(unsafe.Add(a, uint32(gi))) = lG
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = Py
	m.G0 = cL + 16
	goto aN
bW:
	PD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = PD + 1
	if 536870911 < uint32(af) {
		goto c
	}
	gj = af << 3
	if 2147483645 <= uint32(gj) {
		goto c
	}
	if gj != 0 {
		goto k7
	}
	lH = 0
	lI = 4
k8:
	vg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = vg
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lH
	if af == vg {
		lR = 0
		goto bX
	}
	lJ = 0
	lK = 5
	lL = lH
	vh = lI
	gk = aS
k9:
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(gk+1))))
	PF = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	if lJ != lL {
		vk = lL
		lO = vh
		goto bY
	}
	gl = b + 416
	PG = m.G0
	cM = PG - 16
	m.G0 = cM
	lM = 4
	vi = *(*int32)(unsafe.Add(a, uint32(gl)))
	PH = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	vj = vi << 1
	if uint32(lM) < uint32(vj) {
		goto la
	}
	lN = lM
lb:
	Fn3157(m, cM+lM, vi, PH, lN, 4, 8)
	a = m.M
	PI = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if PI != 1 {
		goto lc
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	PK = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	Fn257(m, PJ, PK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k7:
	vf = Fn252(m, gj, 4)
	a = m.M
	if vf == 0 {
		goto f1
	}
	lH = af
	lI = vf
	goto k8
bX:
	PO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if PO != 0 {
		goto ld
	}
	Vp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	PP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = PP + lR<<3
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	PQ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if gm != PQ {
		goto bZ
	}
	gn = l1 + 52
	PR = m.G0
	cN = PR - 16
	m.G0 = cN
	lS = 4
	vm = *(*int32)(unsafe.Add(a, uint32(gn)))
	PS = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	vn = vm << 1
	if uint32(lS) < uint32(vn) {
		goto le
	}
	lT = lS
lf:
	Fn3157(m, cN+lS, vm, PS, lT, 4, 16)
	a = m.M
	PT = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if PT != 1 {
		goto lg
	}
	PU = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	PV = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	Fn257(m, PU, PV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lh:
	lR = lQ
	goto bX
bY:
	lP = lO + lK
	*(*uint8)(unsafe.Add(a, uint32(lP))) = uint8(PE)
	*(*uint8)(unsafe.Add(a, uint32(lP+-1))) = uint8(PF)
	*(*int32)(unsafe.Add(a, uint32(lP+-5))) = ec
	lQ = lJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lQ
	vl = gk + 2
	if vl != aS+af<<1 {
		lJ = lQ
		lK = lK + 8
		lL = vk
		vh = lO
		gk = vl
		goto k9
	}
	goto lh
li:
	PM = *(*int32)(unsafe.Add(a, uint32(b)+420))
	PN = *(*int32)(unsafe.Add(a, uint32(b)+416))
	vk = PN
	lO = PM
	goto bY
la:
	lN = vj
	goto lb
lc:
	PL = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	*(*int32)(unsafe.Add(a, uint32(gl))) = lN
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = PL
	m.G0 = cM + 16
	goto li
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gm
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	P5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = P5 + 1
	f = b
	goto a
ld:
	P1 = m.G1
	P2 = m.G0
	gp = P2 - 16
	m.G0 = gp
	P3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(gp))) = base.I64_extend_i32_u(P3+68)<<32 | base.I64_extend_i32_u(gp+15)
	P4 = m.G1
	Fn217(m, P4+3861, gp, P1+529432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	vo = 1
	vp = gm + vo
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = vp
	PX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	lU = PX + gm<<4
	*(*int32)(unsafe.Add(a, uint32(lU)+12)) = lR
	*(*int64)(unsafe.Add(a, uint32(lU)+4)) = Vp
	*(*int32)(unsafe.Add(a, uint32(lU))) = 2
	PY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if PY != vo {
		goto b0
	}
	PZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	vq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(PZ+vp<<4) <= uint32(vq) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = vq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	P0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = P0 + 1
	f = b
	goto a
le:
	lT = vn
	goto lf
lg:
	PW = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	*(*int32)(unsafe.Add(a, uint32(gn))) = lT
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = PW
	m.G0 = cN + 16
	goto bZ
cm:
	Qd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Qd != 0 {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Qe = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ay != Qe {
		goto b1
	}
	gt = l1 + 52
	Qf = m.G0
	cO = Qf - 16
	m.G0 = cO
	lV = 4
	vu = *(*int32)(unsafe.Add(a, uint32(gt)))
	Qg = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	vv = vu << 1
	if uint32(lV) < uint32(vv) {
		goto lk
	}
	lW = lV
ll:
	Fn3157(m, cO+lV, vu, Qg, lW, 4, 16)
	a = m.M
	Qh = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if Qh != 1 {
		goto lm
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	Qj = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	Fn257(m, Qi, Qj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ln:
	Q9 = m.G1
	Ra = m.G0
	gx = Ra - 16
	m.G0 = gx
	Rb = m.G2
	*(*int64)(unsafe.Add(a, uint32(gx))) = base.I64_extend_i32_u(Rb+68)<<32 | base.I64_extend_i32_u(gx+15)
	Rc = m.G1
	Fn217(m, Rc+3861, gx, Q9+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lo:
	Q5 = m.G1
	Q6 = m.G0
	gw = Q6 - 16
	m.G0 = gw
	Q7 = m.G2
	*(*int64)(unsafe.Add(a, uint32(gw))) = base.I64_extend_i32_u(Q7+68)<<32 | base.I64_extend_i32_u(gw+15)
	Q8 = m.G1
	Fn217(m, Q8+3861, gw, Q5+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lp:
	Q1 = m.G1
	Q2 = m.G0
	gv = Q2 - 16
	m.G0 = gv
	Q3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(gv))) = base.I64_extend_i32_u(Q3+68)<<32 | base.I64_extend_i32_u(gv+15)
	Q4 = m.G1
	Fn217(m, Q4+3861, gv, Q1+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lj:
	QX = m.G1
	QY = m.G0
	gu = QY - 16
	m.G0 = gu
	QZ = m.G2
	*(*int64)(unsafe.Add(a, uint32(gu))) = base.I64_extend_i32_u(QZ+68)<<32 | base.I64_extend_i32_u(gu+15)
	Q0 = m.G1
	Fn217(m, Q0+3861, gu, QX+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	vw = 1
	vx = ay + vw
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = vx
	Ql = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(Ql+ay<<4))) = 0
	Qm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Qm != vw {
		goto b2
	}
	Qn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	vy = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Qn+vx<<4) <= uint32(vy) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = vy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Qo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Qo + 1
	f = b
	goto a
lk:
	lW = vv
	goto ll
lm:
	Qk = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	*(*int32)(unsafe.Add(a, uint32(gt))) = lW
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = Qk
	m.G0 = cO + 16
	goto b1
b2:
	Qp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	vz = Qp + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = vz
	if vz != 0 {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	lX = b + 416
	D = l1 + 36
	lY = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(lY) <= uint32(ax) {
		goto lq
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(D)+52))
	vA = 4
	Qr = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ab = Qr + ax<<(uint(vA)%32)
	Qs = *(*int32)(unsafe.Add(a, uint32(ab)))
	switch Qs {
	default:
		vE = vA
	case 2:
		goto lr
	case 4, 5:
		goto ls
	case 6:
		goto lt
	case 7:
		goto lu
	case 8, 9:
		goto A
	}
lv:
	*(*int32)(unsafe.Add(a, uint32(ab+vE))) = gs
A:
	*(*int32)(unsafe.Add(a, uint32(lX))) = -2
lw:
	Qz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	vF = Qz + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = vF
	QA = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if QA == -2 {
		goto lx
	}
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Vx
	Vy = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Vy
	Vz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Vz
	VA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = VB
	VC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = VD
	f = b
	goto a
ls:
	vE = 12
	goto lv
b3:
	vC = Qq + 4
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = vC
	Qy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if Qy == 0 {
		goto A
	}
	vD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(vC+lY<<4) <= uint32(vD) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(lX)+4)) = vD
	*(*int32)(unsafe.Add(a, uint32(lX))) = 38
	goto lw
lu:
	l3 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Qw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if l3 != Qw {
		goto ly
	}
	Fn3179(m, ab+4)
	a = m.M
ly:
	Qx = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(Qx+l3<<2))) = gs
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = l3 + 1
	goto b3
lt:
	lZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Qu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if lZ != Qu {
		goto lz
	}
	Fn3179(m, ab+4)
	a = m.M
lz:
	Qv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(Qv+lZ<<2))) = gs
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = lZ + 1
	goto b3
lr:
	vB = m.G1
	Fn217(m, vB+208293, 73, vB+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lq:
	Qt = m.G1
	Fn234(m, ax, lY, Qt+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lx:
	if vF != 0 {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	l4 = b + 416
	l5 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(l5) <= uint32(ax) {
		goto lA
	}
	QB = *(*int32)(unsafe.Add(a, uint32(D)+52))
	vG = 4
	QC = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ac = QC + ax<<(uint(vG)%32)
	QD = *(*int32)(unsafe.Add(a, uint32(ac)))
	switch QD {
	default:
		vK = vG
	case 2:
		goto lB
	case 4, 5:
		goto lC
	case 6:
		goto lD
	case 7:
		goto lE
	case 8, 9:
		goto B
	}
lF:
	*(*int32)(unsafe.Add(a, uint32(ac+vK))) = ay
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -2
lG:
	QK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	vL = QK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = vL
	QL = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if QL == -2 {
		goto lH
	}
	VE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = VE
	VF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = VG
	VH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = VI
	VJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = VJ
	VK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = VL
	f = b
	goto a
lC:
	vK = 12
	goto lF
b4:
	vI = QB + 4
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = vI
	QJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if QJ == 0 {
		goto B
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(vI+l5<<4) <= uint32(vJ) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = vJ
	*(*int32)(unsafe.Add(a, uint32(l4))) = 38
	goto lG
lE:
	l7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	QH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if l7 != QH {
		goto lI
	}
	Fn3179(m, ac+4)
	a = m.M
lI:
	QI = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(QI+l7<<2))) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = l7 + 1
	goto b4
lD:
	l6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	QF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if l6 != QF {
		goto lJ
	}
	Fn3179(m, ac+4)
	a = m.M
lJ:
	QG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(QG+l6<<2))) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = l6 + 1
	goto b4
lB:
	vH = m.G1
	Fn217(m, vH+208293, 73, vH+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lA:
	QE = m.G1
	Fn234(m, ax, l5, QE+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lH:
	if vL != 0 {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	l8 = b + 416
	l9 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(l9) <= uint32(gr) {
		goto lK
	}
	QM = *(*int32)(unsafe.Add(a, uint32(D)+52))
	vM = 4
	QN = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ad = QN + gr<<(uint(vM)%32)
	QO = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch QO {
	default:
		vQ = vM
	case 2:
		goto lL
	case 4, 5:
		goto lM
	case 6:
		goto lN
	case 7:
		goto lO
	case 8, 9:
		goto C
	}
lP:
	*(*int32)(unsafe.Add(a, uint32(ad+vQ))) = ay
C:
	*(*int32)(unsafe.Add(a, uint32(l8))) = -2
lQ:
	QV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = QV + 1
	QW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if QW == -2 {
		goto lR
	}
	VM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = VO
	VP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = VP
	VQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = VS
	VT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = VT
	f = b
	goto a
lM:
	vQ = 12
	goto lP
b5:
	vO = QM + 4
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = vO
	QU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if QU == 0 {
		goto C
	}
	vP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(vO+l9<<4) <= uint32(vP) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l8)+4)) = vP
	*(*int32)(unsafe.Add(a, uint32(l8))) = 38
	goto lQ
lO:
	mb = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	QS = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if mb != QS {
		goto lS
	}
	Fn3179(m, ad+4)
	a = m.M
lS:
	QT = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(QT+mb<<2))) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = mb + 1
	goto b5
lN:
	ma = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	QQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ma != QQ {
		goto lT
	}
	Fn3179(m, ad+4)
	a = m.M
lT:
	QR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(QR+ma<<2))) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ma + 1
	goto b5
lL:
	vN = m.G1
	Fn217(m, vN+208293, 73, vN+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	QP = m.G1
	Fn234(m, gr, l9, QP+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lR:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
ci:
	Rq = m.G1
	Rr = m.G0
	gz = Rr - 16
	m.G0 = gz
	Rs = m.G2
	*(*int64)(unsafe.Add(a, uint32(gz))) = base.I64_extend_i32_u(Rs+68)<<32 | base.I64_extend_i32_u(gz+15)
	Rt = m.G1
	Fn217(m, Rt+3861, gz, Rq+529752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	vU = 1
	vV = ed + vU
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = vV
	Rl = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	vW = Rl + ed<<4
	*(*int32)(unsafe.Add(a, uint32(vW)+8)) = vR
	*(*int64)(unsafe.Add(a, uint32(vW))) = 3
	Rm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Rm != vU {
		goto b6
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	vX = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Rn+vV<<4) <= uint32(vX) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = vX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Ro = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Ro + 1
	f = b
	goto a
cj:
	md = vT
	goto ck
cl:
	Rk = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	*(*int32)(unsafe.Add(a, uint32(gy))) = md
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = Rk
	m.G0 = cP + 16
	goto G
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	Rp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Rp + 1
	f = b
	goto a
}
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, c, ab, C, D, E, F, ac, ad, ae, G, H, I, J, af int32
	var ag, ah, ai, q, K, L, r, s, t, u, aj, h, ak, l, al, f int32
	var v, N, am, O, w, an, ao, ap, aq, P, Q, ar, as, at, R, au int32
	var av, aw, g, d, i, j, k, ax, ay, az, S, T, U, n, x, aA int32
	var aB, y, z, aC, V, aD, e, aE, aF, W, A, aG, aH, B, aI, aJ int32
	var X, aK, Y, Z, aL, aM, aN, aO, o, aP, aQ, aR, aS, p, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw int64
	aa = m.G0
	b = aa - 192
	m.G0 = b
	c = b + 76
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if ab == 1 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(D) <= uint32(C) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn3526(m, b+64, E, F)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	q = ae
	K = C + 1
	L = D
	r = E
	s = F
	t = ac
	u = ad
i:
	switch q + 3 {
	case 0:
		goto b
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aw
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a6
a:
	m.G0 = b + 192
	return
k:
	aR = m.G1
	aS = m.G0
	p = aS - 16
	m.G0 = p
	aT = m.G2
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aT+68)<<32 | base.I64_extend_i32_u(p+15)
	aU = m.G1
	Fn217(m, aU+3861, p, aR+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = m.G1
	aO = m.G0
	o = aO - 16
	m.G0 = o
	aP = m.G2
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aP+68)<<32 | base.I64_extend_i32_u(o+15)
	aQ = m.G1
	Fn217(m, aQ+3861, o, aN+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = l1 + 36
	d = b + 140
	i = K
	j = L
	k = t
m:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if ax == 1 {
		goto n
	}
	if uint32(j) <= uint32(i) {
		goto d
	}
	Fn3526(m, b+128, r, s)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	ay = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	S = i + 1
	T = j
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == -2 {
		goto p
	}
	if x != -3 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aj != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h != ak {
		goto e
	}
	l = l1 + 52
	al = m.G0
	f = al - 16
	m.G0 = f
	v = 4
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = N << 1
	if uint32(v) < uint32(O) {
		goto r
	}
	w = v
s:
	Fn3157(m, f+v, N, am, w, 4, 16)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if an != 1 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, ao, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(H) <= uint32(G) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn3526(m, b+128, I, J)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a0
	af = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	q = ai
	K = G
	L = H + -1
	r = I
	s = J
	t = ag
	u = ah
	goto i
e:
	P = 1
	Q = h + P
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(ar+h<<4))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if as != P {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(at+Q<<4) <= uint32(R) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = au + 1
	goto a
r:
	w = O
	goto s
t:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aq
	m.G0 = f + 16
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = av + 1
	goto a
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aB != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	y = b + 128
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(z) <= uint32(k) {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+52))
	V = 4
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e = aD + k<<(uint(V)%32)
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aE {
	default:
		Z = V
	case 2:
		goto v
	case 4, 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8, 9:
		goto c
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e+Z))) = n
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = -2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM == -2 {
		goto B
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto a
q:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aA
	bj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto a
n:
	if uint32(j) <= uint32(i) {
		goto d
	}
	Fn3526(m, b+128, r, s)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	az = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	S = i
	T = j + -1
	goto o
w:
	Z = 12
	goto z
g:
	X = aC + 4
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = X
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(X+z<<4) <= uint32(Y) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(y))) = 38
	goto A
y:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B != aI {
		goto C
	}
	Fn3179(m, e+4)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ+B<<2))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B + 1
	goto g
x:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A != aG {
		goto D
	}
	Fn3179(m, e+4)
	a = m.M
D:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aH+A<<2))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A + 1
	goto g
v:
	W = m.G1
	Fn217(m, W+208293, 73, W+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aF = m.G1
	Fn234(m, k, z, aF+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	i = S
	j = T
	k = U
	goto m
}
func Fn3531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bn, b, bo, aw, u, g, bp, bq, j, x, y, X, Y, br, bs, k int32
	var Z, ax, bt, ay, aa, bu, bv, bw, bx, z, by, az, ab, bz, c, A int32
	var v, bA, B, bB, l, ac, aA, bC, aB, ad, bD, bE, bF, bG, aC, C int32
	var bH, aD, D, bI, ae, E, bJ, aE, aF, F, G, aG, aH, bK, bL, bM int32
	var aI, h, bN, bO, af, ag, bP, bQ, n, ah, aJ, bR, aK, ai, bS, bT int32
	var bU, bV, bW, aj, bX, bY, o, ak, aL, bZ, aM, al, b0, b1, b2, b3 int32
	var b4, aN, H, b5, I, b6, p, am, aO, b7, aP, an, b8, b9, ca, cb int32
	var aQ, aR, cc, aS, J, cd, ce, aT, cf, cg, aU, ch, i, ci, cj, ck int32
	var K, cl, cm, aV, cn, s, co, aW, cp, aX, aY, L, N, cq, O, P int32
	var w, Q, R, aZ, cr, cs, ct, cu, q, cv, S, cw, r, ao, a0, cx int32
	var a1, ap, cy, cz, cA, cB, a2, a3, cC, T, cD, cE, a4, cF, a5, a6 int32
	var a7, cG, a8, d, aq, cH, a9, cI, e, cJ, cK, ba, ar, cL, cM, as int32
	var cN, cO, bb, cP, bc, bd, cQ, be, cR, at, cS, bf, cT, f, cU, cV int32
	var bg, au, cW, cX, av, cY, cZ, bh, c0, bi, bj, c1, c2, bk, c3, t int32
	var c4, bl, c5, c6, c7, U, c8, c9, da, db, V, dc, dd, de, df, W int32
	var dg, dh int32
	var bm, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD int64
	_ = bJ
	bn = m.G0
	b = bn - 64
	m.G0 = b
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	switch bo {
	default:
	case 1:
		goto u
	case 2:
		goto f
	}
v:
	if l3 != 0 {
		goto w
	}
	g = 0
g:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bp != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bq == 0 {
		goto y
	}
	if 2147483646 < uint32(l2) {
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if uint32(j) < uint32(x) {
		ab = x
		goto h
	}
	y = l1 + 76
	X = x
	Y = x * 12
A:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if X != br {
		goto i
	}
	bs = m.G0
	k = bs - 16
	m.G0 = k
	Z = 4
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ay = ax << 1
	if uint32(Z) < uint32(ay) {
		goto B
	}
	aa = Z
C:
	Fn3157(m, k+Z, ax, bt, aa, 4, 12)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bu != 1 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bv, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
j:
	Fn3526(m, b, l1, l5)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aZ == -2 {
		goto E
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cr
	di = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	goto a
c:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cq + 1
	if N == -2 {
		w = L
		goto j
	}
	O = L
	P = N
	goto b
k:
	Fn1414(m, g, l4)
	a = m.M
	L = aX
	N = aY
	goto c
y:
	aV = m.G1
	cn = m.G0
	s = cn - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 208222
	co = m.G2
	aW = 8
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(co+aW)<<32 | base.I64_extend_i32_u(s)
	cp = m.G1
	Fn217(m, cp+3861, s+aW, aV+531464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cj = m.G1
	ck = m.G0
	K = ck - 16
	m.G0 = K
	cl = m.G2
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(cl+68)<<32 | base.I64_extend_i32_u(K+15)
	cm = m.G1
	Fn217(m, cm+3861, K, cj+529640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2746(m, aw, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aU = m.G1
	ch = m.G0
	i = ch - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aU + 201954
	ci = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aU + 521300
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3526(m, l0, l1, l5)
	a = m.M
	goto a
u:
	if l2 != 0 {
		goto f
	}
	goto v
w:
	if 2147483637 <= uint32(l4) {
		goto G
	}
	aw = (l4 + 11) & 2147483644
	u = m.Env.Malloc(m, aw)
	a = m.M
	if u == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	if l4 == 0 {
		g = u
		goto g
	}
	base.MemoryCopy(m, u+8, l3, l4)
	g = u
	goto g
H:
	if l2 == A {
		goto l
	}
	af = A
	ag = A << 3
I:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if af != bP {
		goto m
	}
	bQ = m.G0
	n = bQ - 16
	m.G0 = n
	ah = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = aJ << 1
	if uint32(ah) < uint32(aK) {
		goto J
	}
	ai = ah
K:
	Fn3157(m, n+ah, aJ, bR, ai, 4, 8)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bS != 1 {
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, bT, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bL = m.G1
	bM = m.G0
	aI = 32
	h = bM - aI
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	bN = m.G2
	bm = base.I64_extend_i32_u(bN+aI) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bm | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bm | base.I64_extend_i32_u(h+12)
	bO = m.G1
	Fn217(m, bO+1375, h+16, bL+531448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if g != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	O = l2
	P = 39
	goto b
h:
	if uint32(ab) <= uint32(j) {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	c = bz + j*12
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(A) <= uint32(l2) {
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if v != bA {
		goto n
	}
	B = l1 + 52
	bB = m.G0
	l = bB - 16
	m.G0 = l
	ac = 4
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aB = aA << 1
	if uint32(ac) < uint32(aB) {
		goto O
	}
	ad = ac
P:
	Fn3157(m, l+ac, aA, bC, ad, 4, 16)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bD != 1 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, bE, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ab = z
	goto h
i:
	z = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = z
	by = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	az = by + Y
	*(*int64)(unsafe.Add(a, uint32(az))) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(az+8))) = 0
	if j+1 != z {
		X = z
		Y = Y + 12
		goto A
	}
	goto R
B:
	aa = ay
	goto C
D:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bx
	m.G0 = k + 16
	goto i
n:
	aC = 1
	C = v + aC
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = C
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aD = 4
	D = bH + v<<(uint(aD)%32)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bI != aC {
		F = v
		G = -2
		goto S
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bJ = base.B2i32(uint32(E) < uint32(ae+C<<4))
	if uint32(E) < uint32(ae+C<<4) {
		goto T
	}
	aE = -2
U:
	if uint32(E) < uint32(ae+C<<4) {
		goto V
	}
	aF = v
W:
	F = aF
	G = aE
S:
	if g == 0 {
		L = F
		N = G
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + -1
	if aG != 1 {
		L = F
		N = G
		goto c
	}
	aX = F
	aY = G
	goto k
O:
	ad = aB
	goto P
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bG
	m.G0 = l + 16
	goto n
T:
	aE = 38
	goto U
V:
	aF = E
	goto W
N:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + -1
	if aH == 1 {
		aX = l2
		aY = 39
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bK + 1
	O = l2
	P = 39
	goto b
l:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 != bX {
		goto o
	}
	bY = m.G0
	o = bY - 16
	m.G0 = o
	ak = 4
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = aL << 1
	if uint32(ak) < uint32(aM) {
		goto X
	}
	al = ak
Y:
	Fn3157(m, o+ak, aL, bZ, al, 4, 8)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b0 != 1 {
		goto Z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, b1, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	goto l
m:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bW+ag))) = 0
	aj = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	if l2 != aj {
		af = aj
		ag = ag + 8
		goto I
	}
	goto aa
J:
	ai = aK
	goto K
L:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bV
	m.G0 = n + 16
	goto m
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = b4 + l2<<3
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(aN))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if H != b5 {
		goto p
	}
	I = l1 + 52
	b6 = m.G0
	p = b6 - 16
	m.G0 = p
	am = 4
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aP = aO << 1
	if uint32(am) < uint32(aP) {
		goto ab
	}
	an = am
ac:
	Fn3157(m, p+am, aO, b7, an, 4, 16)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b8 != 1 {
		goto ad
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, b9, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	goto o
X:
	al = aM
	goto Y
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	m.G0 = o + 16
	goto ae
p:
	aQ = 1
	aR = H + aQ
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aR
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aS = 4
	J = cc + H<<(uint(aS)%32)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J))) = aS
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cd != aQ {
		goto af
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(aT) < uint32(ce+aR<<4) {
		goto ag
	}
af:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cf + 1
	w = H
	goto j
ab:
	an = aP
	goto ac
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cb
	m.G0 = p + 16
	goto p
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cg + 1
	O = aT
	P = 38
	goto b
E:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if cs != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ct == 0 {
		goto ai
	}
	if uint32(l2) <= 2147483646 {
		goto aj
	}
	a5 = l2
	a6 = 39
	a7 = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a7
	goto a
al:
	de = m.G1
	df = m.G0
	W = df - 16
	m.G0 = W
	dg = m.G2
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(dg+68)<<32 | base.I64_extend_i32_u(W+15)
	dh = m.G1
	Fn217(m, dh+3861, W, de+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	da = m.G1
	db = m.G0
	V = db - 16
	m.G0 = V
	dc = m.G2
	*(*int64)(unsafe.Add(a, uint32(V))) = base.I64_extend_i32_u(dc+68)<<32 | base.I64_extend_i32_u(V+15)
	dd = m.G1
	Fn217(m, dd+3861, V, da+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	c6 = m.G1
	c7 = m.G0
	U = c7 - 16
	m.G0 = U
	c8 = m.G2
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(c8+68)<<32 | base.I64_extend_i32_u(U+15)
	c9 = m.G1
	Fn217(m, c9+3861, U, c6+529512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bk = m.G1
	c3 = m.G0
	t = c3 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(t))) = bk + 208222
	c4 = m.G2
	bl = 8
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(c4+bl)<<32 | base.I64_extend_i32_u(t)
	c5 = m.G1
	Fn217(m, c5+3861, t+bl, bk+531464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a8 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a8
	if a8 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	d = l1 + 36
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aq) <= uint32(w) {
		goto an
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a9 = 4
	cI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = cI + w<<(uint(a9)%32)
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	switch cJ {
	default:
		bd = a9
	case 2:
		goto ao
	case 4, 5:
		goto ap
	case 6:
		goto aq
	case 7:
		goto ar
	case 8, 9:
		goto d
	}
as:
	*(*int32)(unsafe.Add(a, uint32(e+bd))) = R
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
at:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	be = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = be
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	if cR == -2 {
		goto au
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	goto a
aj:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if q != cv {
		goto r
	}
	S = l1 + 52
	cw = m.G0
	r = cw - 16
	m.G0 = r
	ao = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	cx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a1 = a0 << 1
	if uint32(ao) < uint32(a1) {
		goto av
	}
	ap = ao
aw:
	Fn3157(m, r+ao, a0, cx, ap, 4, 16)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cy != 1 {
		goto ax
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, cz, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a2 = 1
	a3 = q + a2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = a3
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	T = cC + q<<4
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(T))) = 5
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cD != a2 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(cE+a3<<4) <= uint32(a4) {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a5 = a4
	a6 = 38
	a7 = cF + 1
	goto ak
av:
	ap = a1
	goto aw
ax:
	cB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cB
	m.G0 = r + 16
	goto r
ap:
	bd = 12
	goto as
s:
	bb = cH + 4
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bb
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cP == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bb+aq<<4) <= uint32(bc) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto at
ar:
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as != cN {
		goto ay
	}
	Fn3179(m, e+4)
	a = m.M
ay:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(cO+as<<2))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as + 1
	goto s
aq:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar != cL {
		goto az
	}
	Fn3179(m, e+4)
	a = m.M
az:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(cM+ar<<2))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar + 1
	goto s
ao:
	ba = m.G1
	Fn217(m, ba+208293, 73, ba+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cK = m.G1
	Fn234(m, w, aq, cK+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if be != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(at) <= uint32(Q) {
		goto aA
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bf = 4
	cT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = cT + Q<<(uint(bf)%32)
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cU {
	default:
		bj = bf
	case 2:
		goto aB
	case 4, 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	case 8, 9:
		goto e
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(f+bj))) = q
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
aG:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c1 + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c2 == -2 {
		goto aH
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
	goto a
aC:
	bj = 12
	goto aF
t:
	bh = cS + 4
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bh
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bh+at<<4) <= uint32(bi) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto aG
aE:
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if av != cY {
		goto aI
	}
	Fn3179(m, f+4)
	a = m.M
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(cZ+av<<2))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av + 1
	goto t
aD:
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if au != cW {
		goto aJ
	}
	Fn3179(m, f+4)
	a = m.M
aJ:
	cX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(cX+au<<2))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au + 1
	goto t
aB:
	bg = m.G1
	Fn217(m, bg+208293, 73, bg+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	cV = m.G1
	Fn234(m, Q, at, cV+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
}
func Fn3535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aU, b, r, D, ab, aV, aW, i, aX, s, aY, k, E, ac, aZ, ad int32
	var F, a0, a1, a2, a3, ae, af, a4, a5, a6, ag, a7, a8, a9, t, ba int32
	var bb, bc, G, c, j, u, H, ah, p, bd, be, l, I, ai, bf, aj int32
	var J, bg, bh, bi, bj, ak, al, bk, am, bl, bm, an, bn, bo, v, bp int32
	var bq, q, br, bs, n, K, ao, bt, ap, L, bu, bv, bw, bx, aq, ar int32
	var by, as, bz, bA, at, au, bB, bC, bD, w, bE, bF, d, bG, N, x int32
	var av, bH, bI, O, bJ, aw, bK, e, bL, bM, ax, P, bN, bO, Q, bP int32
	var bQ, ay, bR, az, aA, bS, aB, bT, R, bU, aC, bV, f, bW, bX, aD int32
	var S, bY, bZ, T, b0, b1, aE, b2, aF, aG, b3, aH, b4, U, b5, aI int32
	var b6, g, b7, b8, aJ, V, b9, ca, W, cb, cc, aK, cd, aL, aM, ce int32
	var X, cf, aN, cg, ch, y, ci, cj, ck, cl, z, cm, cn, co, cp, A int32
	var cq, cr, aO, B, o, Y, cs, aP, ct, h, cu, cv, aQ, Z, cw, cx int32
	var aa, cy, cz, aR, cA, aS, aT, cB, cC, cD, cE, C, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	Fn3527(m, b, l1, b+64)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab == -2 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aV
	cH = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
a:
	m.G0 = b + 80
	return
q:
	cD = m.G1
	cE = m.G0
	C = cE - 16
	m.G0 = C
	cF = m.G2
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(cF+68)<<32 | base.I64_extend_i32_u(C+15)
	cG = m.G1
	Fn217(m, cG+3861, C, cD+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if l5 == l4 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aW != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if i != aX {
		goto g
	}
	s = l1 + 52
	aY = m.G0
	k = aY - 16
	m.G0 = k
	E = 4
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = ac << 1
	if uint32(E) < uint32(ad) {
		goto t
	}
	F = E
u:
	Fn3157(m, k+E, ac, aZ, F, 4, 16)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a0 != 1 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, a1, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = bc + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = G
	if uint32(l4) < uint32(l5) {
		goto w
	}
	aO = G
	B = r
x:
	if aO != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	o = l1 + 36
	Y = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(Y) <= uint32(B) {
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)+52))
	aP = 4
	ct = *(*int32)(unsafe.Add(a, uint32(o)+20))
	h = ct + B<<(uint(aP)%32)
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	switch cu {
	default:
		aT = aP
	case 2:
		goto z
	case 4, 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8, 9:
		goto c
	}
D:
	*(*int32)(unsafe.Add(a, uint32(h+aT))) = i
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
E:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cB + 1
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if cC == -2 {
		goto F
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = do
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
s:
	a8 = m.G1
	a9 = m.G0
	t = a9 - 16
	m.G0 = t
	ba = m.G2
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ba+68)<<32 | base.I64_extend_i32_u(t+15)
	bb = m.G1
	Fn217(m, bb+3861, t, a8+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = 1
	af = i + ae
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = af
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(a4+i<<4))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if a5 != ae {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(a6+af<<4) <= uint32(ag) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a7 + 1
	goto a
t:
	F = ad
	goto u
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a3
	m.G0 = k + 16
	goto g
w:
	c = l1 + 36
	j = l1 + 52
	u = r
	H = G
	ah = l5 - l4
G:
	if l3 != 0 {
		goto H
	}
	if H != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if p != bd {
		goto i
	}
	be = m.G0
	l = be - 16
	m.G0 = l
	I = 4
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = ai << 1
	if uint32(I) < uint32(aj) {
		goto J
	}
	J = I
K:
	Fn3157(m, l+I, ai, bf, J, 4, 16)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bg != 1 {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	co = m.G1
	cp = m.G0
	A = cp - 16
	m.G0 = A
	cq = m.G2
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(cq+68)<<32 | base.I64_extend_i32_u(A+15)
	cr = m.G1
	Fn217(m, cr+3861, A, co+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ck = m.G1
	cl = m.G0
	z = cl - 16
	m.G0 = z
	cm = m.G2
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(cm+68)<<32 | base.I64_extend_i32_u(z+15)
	cn = m.G1
	Fn217(m, cn+3861, z, ck+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cg = m.G1
	ch = m.G0
	y = ch - 16
	m.G0 = y
	ci = m.G2
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(ci+68)<<32 | base.I64_extend_i32_u(y+15)
	cj = m.G1
	Fn217(m, cj+3861, y, cg+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bG + 1
	Fn3526(m, b, l1, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == -2 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bH
	cN = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	goto a
Q:
	bC = m.G1
	bD = m.G0
	w = bD - 16
	m.G0 = w
	bE = m.G2
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bE+68)<<32 | base.I64_extend_i32_u(w+15)
	bF = m.G1
	Fn217(m, bF+3861, w, bC+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bB + 1
	goto a
H:
	if H != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if q != br {
		goto k
	}
	bs = m.G0
	n = bs - 16
	m.G0 = n
	K = 4
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = ao << 1
	if uint32(K) < uint32(ap) {
		goto R
	}
	L = K
S:
	Fn3157(m, n+K, ao, bt, L, 4, 16)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bu != 1 {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, bv, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bn = m.G1
	bo = m.G0
	v = bo - 16
	m.G0 = v
	bp = m.G2
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bp+68)<<32 | base.I64_extend_i32_u(v+15)
	bq = m.G1
	Fn217(m, bq+3861, v, bn+529656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ak = 1
	al = p + ak
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = al
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	am = bk + p<<4
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(am))) = 7
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bl != ak {
		d = p
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(an) < uint32(bm+al<<4) {
		au = an
		goto j
	}
	d = p
	goto b
J:
	J = aj
	goto K
L:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bj
	m.G0 = l + 16
	goto i
k:
	aq = 1
	ar = q + aq
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ar
	by = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	as = by + q<<4
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(as))) = 6
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bz != aq {
		d = q
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(bA+ar<<4) <= uint32(at) {
		d = q
		goto b
	}
	au = at
	goto j
R:
	L = ap
	goto S
T:
	bx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bx
	m.G0 = n + 16
	goto k
P:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bI != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(O) <= uint32(u) {
		goto U
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aw = 4
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = bK + u<<(uint(aw)%32)
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bL {
	default:
		aA = aw
	case 2:
		goto V
	case 4, 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	case 8, 9:
		goto d
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(e+aA))) = d
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aB = bS + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aB
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	if bT == -2 {
		goto ab
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto a
W:
	aA = 12
	goto Z
l:
	ay = bJ + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bR == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ay+O<<4) <= uint32(az) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto aa
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != bP {
		goto ac
	}
	Fn3179(m, e+4)
	a = m.M
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ+Q<<2))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 1
	goto l
X:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P != bN {
		goto ad
	}
	Fn3179(m, e+4)
	a = m.M
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bO+P<<2))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P + 1
	goto l
V:
	ax = m.G1
	Fn217(m, ax+208293, 73, ax+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bM = m.G1
	Fn234(m, u, O, bM+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if aB != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(R) <= uint32(d) {
		goto ae
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aC = 4
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = bV + d<<(uint(aC)%32)
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bW {
	default:
		aG = aC
	case 2:
		goto af
	case 4, 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	case 8, 9:
		goto e
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(f+aG))) = x
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aH = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aH
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b4 == -2 {
		goto al
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
	goto a
ag:
	aG = 12
	goto aj
m:
	aE = bU + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aE
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aE+R<<4) <= uint32(aF) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto ak
ai:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if T != b0 {
		goto am
	}
	Fn3179(m, f+4)
	a = m.M
am:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b1+T<<2))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T + 1
	goto m
ah:
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S != bY {
		goto an
	}
	Fn3179(m, f+4)
	a = m.M
an:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ+S<<2))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S + 1
	goto m
af:
	aD = m.G1
	Fn217(m, aD+208293, 73, aD+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bX = m.G1
	Fn234(m, d, R, bX+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if aH != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(U) <= uint32(d) {
		goto ao
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aI = 4
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = b6 + d<<(uint(aI)%32)
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch b7 {
	default:
		aM = aI
	case 2:
		goto ap
	case 4, 5:
		goto aq
	case 6:
		goto ar
	case 7:
		goto as
	case 8, 9:
		goto f
	}
at:
	*(*int32)(unsafe.Add(a, uint32(g+aM))) = i
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
au:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	X = ce + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = X
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if cf == -2 {
		goto av
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dg
	goto a
aq:
	aM = 12
	goto at
n:
	aK = b5 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aK
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cd == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aK+U<<4) <= uint32(aL) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto au
as:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W != cb {
		goto aw
	}
	Fn3179(m, g+4)
	a = m.M
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cc+W<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W + 1
	goto n
ar:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V != b9 {
		goto ax
	}
	Fn3179(m, g+4)
	a = m.M
ax:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(ca+V<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V + 1
	goto n
ap:
	aJ = m.G1
	Fn217(m, aJ+208293, 73, aJ+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	b8 = m.G1
	Fn234(m, d, U, b8+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aN = ah + -1
	if aN == 0 {
		aO = X
		B = N
		goto x
	}
	u = N
	H = X
	ah = aN
	goto G
A:
	aT = 12
	goto D
o:
	aR = cs + 4
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = aR
	cA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cA == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(aR+Y<<4) <= uint32(aS) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto E
C:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa != cy {
		goto ay
	}
	Fn3179(m, h+4)
	a = m.M
ay:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cz+aa<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa + 1
	goto o
B:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Z != cw {
		goto az
	}
	Fn3179(m, h+4)
	a = m.M
az:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cx+Z<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z + 1
	goto o
z:
	aQ = m.G1
	Fn217(m, aQ+208293, 73, aQ+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cv = m.G1
	Fn234(m, B, Y, cv+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
}
