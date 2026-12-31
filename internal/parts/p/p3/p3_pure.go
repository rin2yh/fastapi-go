//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p2"
	"unsafe"
)

func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var hN, b, hO, hP, hQ, bt, hR, bu, bv, hS, hT, aI, hU, hV, hW, bw int32
	var hX, hY, B, hZ, bx, by, h0, L, h1, bz, bA, h2, bB, bC, h3, h4 int32
	var bD, h5, h6, h7, bE, h8, bF, bG, h9, ia, ib, ic, Q, id, ie, bH int32
	var ig, bI, bJ, ih, ii, ij, bK, bL, ik, il, bM, im, in, bN, bO, bP int32
	var io, ip, bQ, iq, ir, is, bR, it, bS, bT, iu, iv, iw, R, ix, iy int32
	var bU, iz, bV, bW, iA, iB, iC, bX, bY, iD, iE, iF, iG, S, iH, iI int32
	var bZ, iJ, b0, b1, iK, iL, iM, b2, b3, iN, iO, iP, iQ, c, b4, iR int32
	var iS, iT, iU, b5, iV, b6, b7, b8, iW, iX, iY, iZ, b9, i0, ca, cb int32
	var cc, i1, i2, i3, i4, cd, i5, ce, cf, cg, i6, i7, T, i8, ch, ci int32
	var i9, ja, cj, ck, jb, jc, jd, N, je, jf, jg, cl, cm, jh, ji, jj int32
	var cn, co, jk, jl, jm, cp, cq, jn, jo, cr, jp, jq, cs, ct, jr, js int32
	var cu, jt, ju, cv, cw, jv, cx, jw, cy, cz, jx, jy, cA, cB, jz, jA int32
	var jB, cC, cD, jC, aJ, jD, jE, jF, cE, aK, jG, jH, n, jI, cF, cG int32
	var jJ, jK, jL, cH, cI, jM, cJ, U, cK, cL, aL, jN, jO, jP, cM, aM int32
	var jQ, jR, o, jS, cN, cO, jT, jU, jV, cP, cQ, jW, cR, V, cS, cT int32
	var jX, jY, jZ, cU, cV, j0, j1, j2, j3, cW, cX, j4, cY, j5, cZ, c0 int32
	var j6, j7, j8, j9, W, ka, kb, c1, kc, c2, c3, kd, ke, kf, c4, c5 int32
	var kg, c6, kh, ki, c7, kj, c8, c9, kk, kl, km, kn, X, ko, kp, da int32
	var kq, db, dc, kr, ks, kt, dd, de, ku, kv, kw, kx, ky, kz, df, dg int32
	var kA, kB, kC, kD, aN, kE, kF, kG, dh, kH, kI, g, di, Y, kJ, kK int32
	var kL, kM, kN, Z, dj, kO, dk, d, kP, aa, aO, kQ, kR, kS, dl, kT int32
	var i, ab, kU, kV, kW, kX, kY, aP, ac, dm, kZ, e, k0, dn, k1, k2 int32
	var O, k3, do, dp, dq, ad, aQ, k4, k5, k6, dr, k7, C, ae, k8, k9 int32
	var la, lb, lc, af, ds, ld, dt, f, le, ag, du, dv, lf, lg, lh, dw int32
	var dx, li, lj, dy, dz, dA, dB, lk, t, ll, dC, dD, lm, dE, dF, ln int32
	var lo, dG, lp, lq, dH, dI, lr, ls, lt, dJ, dK, lu, lv, dL, dM, lw int32
	var lx, dN, ly, lz, dO, dP, lA, dQ, lB, dR, dS, lC, lD, lE, lF, dT int32
	var dU, lG, aR, lH, lI, lJ, dV, lK, lL, lM, p, lN, aS, dW, dX, lO int32
	var ah, lP, lQ, dY, lR, dZ, d0, lS, lT, lU, d1, d2, lV, lW, lX, d3 int32
	var d4, lY, d5, lZ, d6, d7, l6, l7, l8, l9, d8, d9, ma, mb, mc, md int32
	var ai, me, mf, ea, mg, eb, ec, mh, mi, mj, ed, ee, mk, ml, ef, eg int32
	var mm, eh, aT, mn, mo, mp, ei, aU, mq, aV, D, mr, ms, mt, ej, mu int32
	var mv, ek, mw, mx, aW, my, mz, mA, el, mB, q, mC, em, en, aX, aY int32
	var aZ, eo, ep, u, aj, E, a0, mD, mE, mF, eq, mG, j, ak, al, er int32
	var mH, es, et, am, eu, ev, ew, a1, ex, mI, h, ey, mJ, mK, mL, ez int32
	var mM, mN, a2, mO, mP, mQ, eA, mR, mS, a3, mT, mU, mV, eB, mW, v int32
	var mX, eC, eD, mY, mZ, m0, a4, m1, an, m2, w, a5, eE, m3, eF, a6 int32
	var eG, m4, m5, m6, m7, m8, eH, eI, m9, na, eJ, eK, eL, eM, eN, nb int32
	var nc, nd, eO, eP, ne, nf, eQ, eR, ng, nh, ni, eS, eT, nj, eU, a7 int32
	var nk, nl, nm, eV, nn, no, ao, eW, eX, np, eY, nq, nr, F, a8, eZ int32
	var ns, nt, e0, e1, nu, nv, nw, nx, e2, e3, ny, nz, e4, nA, nB, nC int32
	var e5, e6, nD, nE, nF, nG, nH, e7, e8, nI, nJ, nK, e9, fa, nL, nM int32
	var fb, fc, nN, a9, nO, nP, nQ, fd, nR, nS, ap, fe, ff, nT, fg, nU int32
	var nV, G, ba, fh, nW, fi, nX, fj, fk, nY, nZ, n0, n1, fl, fm, n2 int32
	var n3, n4, fn, fo, n5, n6, n7, aq, n8, fp, n9, fq, oa, fr, fs, ob int32
	var oc, od, ft, fu, oe, of, fv, fw, fx, fy, fz, og, fA, fB, fC, fD int32
	var oh, fE, fF, oi, oj, ok, ol, om, on, fG, fH, fI, fJ, fK, fL, ar int32
	var fM, fN, fO, fP, oo, fQ, fR, op, fS, oq, or, H, bb, fT, os, ot int32
	var ou, fU, fV, fW, fX, ov, fY, ow, ox, I, bc, fZ, oy, oz, oA, f0 int32
	var f1, as, P, oB, f2, f3, bd, oC, f4, f5, oD, x, be, oE, oF, oG int32
	var f6, oH, oI, r, oJ, f7, f8, oK, oL, oM, f9, ga, oN, gb, at, gc int32
	var gd, y, bf, oO, oP, oQ, ge, oR, oS, k, gf, bg, oT, oU, oV, gg int32
	var oW, gh, bh, oX, au, av, oY, J, oZ, o0, gi, o1, o2, aw, gj, gk int32
	var o3, o4, o5, gl, gm, gn, gp, bi, bj, gq, gr, ax, ay, bk, o6, gs int32
	var o7, az, o8, gt, gu, o9, z, bl, pa, pb, pc, gv, pd, pe, s, pf int32
	var gw, gx, pg, ph, pi, gy, gz, pj, gA, aA, gB, gC, A, bm, pk, pl int32
	var pm, gD, pn, po, l, gE, bn, pp, pq, pr, gF, ps, gG, bo, pt, aB int32
	var aC, pu, K, pv, pw, gH, px, py, aD, gI, gJ, pz, pA, pB, gK, gL int32
	var gM, gN, bp, bq, gO, gP, aE, aF, aG, pC, gQ, pD, aH, pE, gR, gS int32
	var pF int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, gT, pU int64
	var pV, pW, pX, pY, pZ, p0, p1, gU, p2, p3, p4, p5, p6, p7, p8, p9 int64
	var qa, gV, qb, qc, qd, qe, qf, qg, qh, qi, gW, qj, qk, ql, qm, qn int64
	var qo, qp, qq, qr, qs, qt, qu, gX, qv, qw, qx, qy, qz, qA, qB, qC int64
	var qD, gY, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, gZ, qO, qP, qQ int64
	var qR, qS, qT, qU, qV, g0, qW, qX, qY, qZ, q0, q1, q2, q3, g1, q4 int64
	var q5, q6, q7, q8, q9, ra, rb, g2, rc, rd, re, rf, rg, rh, ri, rj int64
	var g3, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, g4, ru, rv, rw, rx int64
	var ry, rz, rA, rB, rC, rD, g5, rE, rF, rG, rH, rI, rJ, rK, rL, g6 int64
	var rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1 int64
	var r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, g7, sg int64
	var sh, si, sj, sk, sl, sm, sn, g8, so, sp, sq, sr, ss, st, su, sv int64
	var sw, sx, g9, sy, sz, sA, sB, sC, sD, sE, sF, ha, sG, sH, sI, sJ int64
	var sK, sL, sM, sN, sO, sP, hb, sQ, sR, sS, sT, sU, sV, sW, sX, sY int64
	var sZ, s0, s1, s2, hc, hd, he, hf, s3, s4, s5, s6, s7, s8, s9, ta int64
	var tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp, tq int64
	var tr, ts, tt, tu, tv, tw, tx, ty, hg, tz, tA, tB, tC, tD, tE, tF int64
	var tG, hh, tH, tI, tJ, tK, tL, tM, tN, tO, hi, tP, tQ, tR, tS, tT int64
	var tU, tV, tW, tX, tY, hj, tZ, t0, t1, t2, t3, t4, t5, t6, hk, t7 int64
	var t8, t9, ua, ub, uc, ud, ue, uf, ug, hl, uh, ui, uj, uk, ul, um int64
	var un, uo, hm, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB int64
	var uC, uD, uE, hn, uF, uG, uH, uI, uJ, uK, uL, uM, ho, uN, uO, uP int64
	var uQ, uR, uS, uT, uU, uV, uW, hp, uX, uY, uZ, u0, u1, u2, u3, u4 int64
	var hq, u5, u6, u7, u8, u9, va, vb, vc, hr, vd, ve, vf, vg, vh, vi int64
	var vj, vk, vl, vm, hs, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx int64
	var vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN int64
	var vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3 int64
	var v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, ht int64
	var wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, hu, wt, wu, wv, ww, wx int64
	var wy, wz, wA, hv, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM int64
	var wN, wO, wP, hw, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, hx, w0 int64
	var w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, hy, xf int64
	var xg, xh, xi, xj, xk, xl, xm, xn, xo, hz, xp, xq, xr, xs, xt, xu int64
	var xv, xw, xx, xy, xz, xA, xB, xC, xD, hA, xE, xF, xG, xH, xI, xJ int64
	var xK, xL, xM, xN, hB, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY int64
	var xZ, hC, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, hD, yb, yc int64
	var yd, ye, hE, yf, yg, yh, yi, yj, yk, hF, yl, ym, yn, yo, hG, yp int64
	var yq, yr, ys, yt, yu, hH, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE int64
	var yF, yG, yH, hI, yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT int64
	var hJ, yU, yV, yW, yX, yY, yZ, y0, y1, hK, y2, y3, y4, y5, y6, y7 int64
	var y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn int64
	var zo, zp, zq, zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD int64
	var br, zE, zF, zG, zH, hL, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR int64
	var zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7 int64
	var z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, bs, Ak, Al, Am int64
	var An, hM, Ao, Ap, Aq, Ar int64
	hN = m.G0
	b = hN - 384
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	switch l2 + -3 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	case 8:
		goto Z
	case 9:
		goto aa
	case 10:
		goto ab
	case 11:
		goto ac
	case 12:
		goto ad
	case 13:
		goto ae
	default:
	}
b:
	n6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_extend_i32_u(n6+8)<<32 | base.I64_extend_i32_u(b+32)
	n7 = m.G1
	Fn214(m, b+176, n7+29967, b+336)
	a = m.M
	aq = m.Env.Malloc(m, int32(12))
	a = m.M
	if aq == 0 {
		goto af
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = n8
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(aq))) = x6
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(fp)
	n9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n9 + 493424
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aq
	fq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fq
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(l0))) = fq
a:
	m.G0 = b + 384
	return
ag:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	pE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if pE == 0 {
		goto a
	}
	Ak = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Am
	An = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = An
	gR = m.G2
	hM = 32
	gS = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(gR+59)<<(uint(hM)%64) | base.I64_extend_i32_u(gS)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(gR+8)<<(uint(hM)%64) | base.I64_extend_i32_u(b+32)
	pF = m.G1
	Fn973(m, b+176, pF+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ar
	Fn656(m, gS)
	a = m.M
	goto a
m:
	aG = 8
	Fn1053(m, b+aG, z+aG)
	a = m.M
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ai
	Fn1053(m, b, A+aG)
	a = m.M
	Aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Aj
	pC = m.G2
	bs = base.I64_extend_i32_u(pC+aG) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs | base.I64_extend_i32_u(b+296)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs | base.I64_extend_i32_u(b+136)
	gQ = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs | base.I64_extend_i32_u(gQ+514860)
	Fn214(m, b+176|4, gQ+30711, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = z
	pD = 24
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(pD)
	aH = m.Env.Malloc(m, int32(112))
	a = m.M
	if aH == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(aH))) = 4294967297
	base.MemoryCopy(m, aH+8, b+176, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	goto f
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn319(m, aD)
	a = m.M
	Fn319(m, aB)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gO {
		aE = bq
		aF = bp
		goto m
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gP
	if gP != 0 {
		aE = bq
		aF = bp
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aE = bq
	aF = bp
	goto m
i:
	gN = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = gN + -1
	if gN != 1 {
		goto f
	}
	Fn486(m, b+120)
	a = m.M
	goto f
n:
	bm = m.G1
	zV = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = zV
	pk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if pk != 2 {
		goto ai
	}
	gD = bm + 506828
aj:
	pn = *(*int32)(unsafe.Add(a, uint32(gD)))
	Fn960(m, b+176, aK, pn)
	a = m.M
	po = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if po == 0 {
		goto ak
	}
	zW = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
u:
	gM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = gM + -1
	if gM != 1 {
		goto i
	}
	Fn486(m, b+284)
	a = m.M
	goto i
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bl = m.G1
	zM = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = zM
	pa = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if pa != 2 {
		goto al
	}
	gv = bl + 506876
am:
	pd = *(*int32)(unsafe.Add(a, uint32(gv)))
	Fn960(m, b+176, aK, pd)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if pe == 0 {
		goto an
	}
	zN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
ao:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o8 == 0 {
		goto a
	}
	zE = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = zH
	gt = m.G2
	hL = 32
	gu = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(gt+59)<<(uint(hL)%64) | base.I64_extend_i32_u(gu)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(gt+8)<<(uint(hL)%64) | base.I64_extend_i32_u(b+32)
	o9 = m.G1
	Fn973(m, b+176, o9+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	zI = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zL
	Fn656(m, gu)
	a = m.M
	goto a
p:
	be = m.G1
	y6 = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = y6
	oE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if oE != 2 {
		goto ap
	}
	f6 = be + 507260
aq:
	oH = *(*int32)(unsafe.Add(a, uint32(f6)))
	Fn960(m, b+176, aM, oH)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if oI == 0 {
		goto ar
	}
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = za
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
j:
	gp = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = gp + -1
	if gp != 1 {
		goto g
	}
	Fn486(m, b+120)
	a = m.M
	goto g
d:
	oC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oC == 0 {
		goto a
	}
	yY = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y1
	f4 = m.G2
	hK = 32
	f5 = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(f4+59)<<(uint(hK)%64) | base.I64_extend_i32_u(f5)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(f4+8)<<(uint(hK)%64) | base.I64_extend_i32_u(b+32)
	oD = m.G1
	Fn973(m, b+176, oD+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y5
	Fn656(m, f5)
	a = m.M
	goto a
v:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto d
k:
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		goto d
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f3
	if f3 != 0 {
		goto d
	}
	bd = g
	goto v
q:
	P = m.Env.Malloc(m, int32(112))
	a = m.M
	if P == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = as
	oB = 41
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(oB)
	*(*int64)(unsafe.Add(a, uint32(P))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
C:
	yQ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = yT
	fY = m.G2
	hJ = 32
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(fY+59)<<(uint(hJ)%64) | base.I64_extend_i32_u(b+336)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fY+8)<<(uint(hJ)%64) | base.I64_extend_i32_u(b+32)
	ow = m.G1
	Fn973(m, b+176, ow+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	yU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yX
	ox = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ox == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if bc == 0 {
		goto at
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if fZ == 0 {
		goto au
	}
	m.T0[fZ].(func(*base.Module, int32))(m, bc)
	a = m.M
au:
	oy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if oy == 0 {
		goto a
	}
	m.Env.Free(m, bc)
	a = m.M
	goto a
av:
	yM = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto D
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	ov = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ov == 0 {
		goto a
	}
	goto C
h:
	op = *(*int32)(unsafe.Add(a, uint32(l0)))
	if op == 0 {
		goto a
	}
	yE = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = yH
	fS = m.G2
	hI = 32
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(fS+59)<<(uint(hI)%64) | base.I64_extend_i32_u(b+336)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fS+8)<<(uint(hI)%64) | base.I64_extend_i32_u(b+32)
	oq = m.G1
	Fn973(m, b+176, oq+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	yI = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yL
	or = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if or == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if bb == 0 {
		goto aw
	}
	fT = *(*int32)(unsafe.Add(a, uint32(H)))
	if fT == 0 {
		goto ax
	}
	m.T0[fT].(func(*base.Module, int32))(m, bb)
	a = m.M
ax:
	os = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if os == 0 {
		goto a
	}
	m.Env.Free(m, bb)
	a = m.M
	goto a
e:
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fQ {
		goto h
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fR
	if fR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto h
E:
	m.Env.Free(m, E)
	a = m.M
	goto e
r:
	fG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fG {
		goto F
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fH
	if fH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	fI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fI {
		goto G
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fJ
	if fJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if fL == 0 {
		goto ay
	}
	ar = fK
	fM = fL
az:
	fN = *(*int32)(unsafe.Add(a, uint32(ar)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO + -1
	if fO != 1 {
		goto aA
	}
	Fn486(m, ar)
	a = m.M
aA:
	fP = fM + -1
	if fP != 0 {
		ar = ar + 4
		fM = fP
		goto az
	}
ay:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if oo == 0 {
		goto aB
	}
	m.Env.Free(m, fK)
	a = m.M
aB:
	if u == 0 {
		goto e
	}
	goto E
H:
	fE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fE {
		goto I
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fF
	if fF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	Fn1102(m, b+296, l3)
	a = m.M
	oi = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if oi == 0 {
		goto aC
	}
	yz = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = yB
	oj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ok
	Fn502(m, b+284)
	a = m.M
	Fn398(m, b+120)
	a = m.M
	if u == 0 {
		goto h
	}
	m.Env.Free(m, E)
	a = m.M
	goto h
aD:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hG
	yp = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yr
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hG
	ys = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = yu
	fC = m.G2
	hH = 32
	fD = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(fC+59)<<(uint(hH)%64) | base.I64_extend_i32_u(fD)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fC+8)<<(uint(hH)%64) | base.I64_extend_i32_u(b+32)
	oh = m.G1
	Fn973(m, b+176, oh+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB
	yv = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yy
	Fn656(m, fD)
	a = m.M
	goto a
af:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn194(m, 4, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	fA = m.G1
	Fn217(m, fA+201954, 35, fA+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn193(m, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn193(m, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn193(m, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hE
	yf = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yh
	fx = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hE
	yi = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = yk
	fy = m.G2
	hF = 32
	fz = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(fy+59)<<(uint(hF)%64) | base.I64_extend_i32_u(fz)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fy+8)<<(uint(hF)%64) | base.I64_extend_i32_u(b+32)
	og = m.G1
	Fn973(m, b+176, og+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = fx
	yl = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yo
	Fn656(m, fz)
	a = m.M
	goto a
aN:
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[6])))
	if 0 < of {
		goto aO
	}
	Fn224(m, F)
	a = m.M
	goto a
aP:
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[6])))
	if 0 < od {
		goto aQ
	}
	Fn224(m, G)
	a = m.M
	goto a
aR:
	Fn1101(m, l0, l3, l4, l5)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oa == 0 {
		goto a
	}
	x7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ya
	fr = m.G2
	hD = 32
	fs = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(fr+59)<<(uint(hD)%64) | base.I64_extend_i32_u(fs)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fr+8)<<(uint(hD)%64) | base.I64_extend_i32_u(b+32)
	ob = m.G1
	Fn973(m, b+176, ob+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	yb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ye
	Fn656(m, fs)
	a = m.M
	goto a
aS:
	x4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	x5 = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if x4^7594807765187719021|(x5^1935961189) == 0 {
		goto aR
	}
	goto b
aT:
	xU = *(*int64)(unsafe.Add(a, uint32(l1)))
	xV = *(*int64)(unsafe.Add(a, uint32(eU)))
	if xU^7957695015192261990|(xV^8097879461177749353) != 0 {
		goto b
	}
	Fn1100(m, l0, l3, l4, l5)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n4 == 0 {
		goto a
	}
	xW = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = xZ
	fn = m.G2
	hC = 32
	fo = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(fn+59)<<(uint(hC)%64) | base.I64_extend_i32_u(fo)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fn+8)<<(uint(hC)%64) | base.I64_extend_i32_u(b+32)
	n5 = m.G1
	Fn973(m, b+176, n5+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x3
	Fn656(m, fo)
	a = m.M
	goto a
aU:
	xI = *(*int64)(unsafe.Add(a, uint32(l1)))
	fi = l1 + 6
	xJ = *(*int64)(unsafe.Add(a, uint32(fi)))
	if xI^7957695015192261990|(xJ^8243122676037414511) != 0 {
		goto aV
	}
	Fn1099(m, l0, l3, l4, l5)
	a = m.M
	nX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nX == 0 {
		goto a
	}
	xK = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = xN
	fj = m.G2
	hB = 32
	fk = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(fj+59)<<(uint(hB)%64) | base.I64_extend_i32_u(fk)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fj+8)<<(uint(hB)%64) | base.I64_extend_i32_u(b+32)
	nY = m.G1
	Fn973(m, b+176, nY+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	xO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xR
	Fn656(m, fk)
	a = m.M
	goto a
ad:
	xt = *(*int64)(unsafe.Add(a, uint32(l1)))
	xu = *(*int64)(unsafe.Add(a, uint32(l1+7)))
	if xt^7957695015192261990|(xu^7310027630754016622) != 0 {
		goto b
	}
	a9 = m.G1
	xv = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = xv
	nO = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if nO != 2 {
		goto aW
	}
	fd = a9 + 507796
aX:
	nR = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn1047(m, b+176, nR, fd)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if nS != 1 {
		goto aY
	}
	xw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
aZ:
	xA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = xD
	fg = m.G2
	hA = 32
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(fg+59)<<(uint(hA)%64) | base.I64_extend_i32_u(b+336)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fg+8)<<(uint(hA)%64) | base.I64_extend_i32_u(b+32)
	nU = m.G1
	Fn973(m, b+176, nU+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	xE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xH
	nV = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if nV == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if ba == 0 {
		goto aP
	}
	fh = *(*int32)(unsafe.Add(a, uint32(G)))
	if fh == 0 {
		goto a0
	}
	m.T0[fh].(func(*base.Module, int32))(m, ba)
	a = m.M
a0:
	nW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if nW == 0 {
		goto a
	}
	m.Env.Free(m, ba)
	a = m.M
	goto a
a1:
	xj = *(*int64)(unsafe.Add(a, uint32(l1)))
	xk = *(*int64)(unsafe.Add(a, uint32(d5)))
	if xj^8314045561195225444|(xk^8315740998662845281) != 0 {
		goto aU
	}
	Fn1098(m, l0, l3, l4, l5)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nM == 0 {
		goto a
	}
	xl = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = xo
	fb = m.G2
	hz = 32
	fc = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(fb+59)<<(uint(hz)%64) | base.I64_extend_i32_u(fc)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fb+8)<<(uint(hz)%64) | base.I64_extend_i32_u(b+32)
	nN = m.G1
	Fn973(m, b+176, nN+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	xp = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xs
	Fn656(m, fc)
	a = m.M
	goto a
a2:
	w9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	xa = *(*int64)(unsafe.Add(a, uint32(e4)))
	if w9^7598814394216506724|(xa^8317708060515200617) != 0 {
		goto b
	}
	Fn1097(m, l0, l3, l4, l5)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nK == 0 {
		goto a
	}
	xb = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = xe
	e9 = m.G2
	hy = 32
	fa = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(e9+59)<<(uint(hy)%64) | base.I64_extend_i32_u(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(e9+8)<<(uint(hy)%64) | base.I64_extend_i32_u(b+32)
	nL = m.G1
	Fn973(m, b+176, nL+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	xf = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xi
	Fn656(m, fa)
	a = m.M
	goto a
a3:
	w8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if w8 != 7308324465885864291 {
		goto b
	}
	nF = m.G1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(nF)+uint32(_consts[9]))))
	if nG == 3 {
		goto a4
	}
	Fn402(m)
	a = m.M
a4:
	nH = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[10])))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8 + 1
	if e8 <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nJ
	goto a
a5:
	w4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	w5 = *(*int64)(unsafe.Add(a, uint32(eh)))
	if w4^7022364637025629033|(w5^7305804385369681513) != 0 {
		goto a6
	}
	nv = m.G1
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+uint32(_consts[9]))))
	if nw == 3 {
		goto a7
	}
	Fn402(m)
	a = m.M
a7:
	nx = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[10])))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3 + 1
	if e3 <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nz
	goto a
a8:
	wU = *(*int64)(unsafe.Add(a, uint32(l1)))
	wV = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if wU^8389754676633367137|(wV^115) != 0 {
		goto b
	}
	Fn1096(m, l0)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nt == 0 {
		goto a
	}
	wW = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wZ
	e0 = m.G2
	hx = 32
	e1 = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(e0+59)<<(uint(hx)%64) | base.I64_extend_i32_u(e1)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(e0+8)<<(uint(hx)%64) | base.I64_extend_i32_u(b+32)
	nu = m.G1
	Fn973(m, b+176, nu+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w3
	Fn656(m, e1)
	a = m.M
	goto a
ab:
	wF = *(*int64)(unsafe.Add(a, uint32(l1)))
	eU = l1 + 5
	wG = *(*int64)(unsafe.Add(a, uint32(eU)))
	if wF^8299415510143492460|(wG^8386662871394889074) != 0 {
		goto aT
	}
	a7 = m.G1
	wH = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = wH
	nk = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if nk != 2 {
		goto a9
	}
	eV = a7 + 508644
ba:
	nn = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn1047(m, b+176, nn, eV)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if no != 1 {
		goto bb
	}
	wI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
bc:
	wM = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wP
	eY = m.G2
	hw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(eY+59)<<(uint(hw)%64) | base.I64_extend_i32_u(b+336)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(eY+8)<<(uint(hw)%64) | base.I64_extend_i32_u(b+32)
	nq = m.G1
	Fn973(m, b+176, nq+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wT
	nr = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if nr == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+360))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if a8 == 0 {
		goto aN
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if eZ == 0 {
		goto bd
	}
	m.T0[eZ].(func(*base.Module, int32))(m, a8)
	a = m.M
bd:
	ns = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ns == 0 {
		goto a
	}
	m.Env.Free(m, a8)
	a = m.M
	goto a
be:
	nh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if nh != 1819042147 {
		goto b
	}
	Fn1095(m, l0, l3, l4, l5)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ni == 0 {
		goto a
	}
	wx = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wA
	eS = m.G2
	hv = 32
	eT = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(eS+59)<<(uint(hv)%64) | base.I64_extend_i32_u(eT)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(eS+8)<<(uint(hv)%64) | base.I64_extend_i32_u(b+32)
	nj = m.G1
	Fn973(m, b+176, nj+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	wB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wE
	Fn656(m, eT)
	a = m.M
	goto a
bf:
	wn = *(*int64)(unsafe.Add(a, uint32(l1)))
	wo = int64(*(*uint32)(unsafe.Add(a, uint32(dQ))))
	if wn^7290603697245222243|(wo^1919906418) != 0 {
		goto aS
	}
	Fn1094(m, l0, l3, l4, l5)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nf == 0 {
		goto a
	}
	wp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ws
	eQ = m.G2
	hu = 32
	eR = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(eQ+59)<<(uint(hu)%64) | base.I64_extend_i32_u(eR)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(eQ+8)<<(uint(hu)%64) | base.I64_extend_i32_u(b+32)
	ng = m.G1
	Fn973(m, b+176, ng+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	wt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ww
	Fn656(m, eR)
	a = m.M
	goto a
bg:
	nb = *(*int32)(unsafe.Add(a, uint32(l1)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if nb^1767991395|(nc^110) != 0 {
		goto b
	}
	Fn1093(m, l0, l3, l4, l5)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nd == 0 {
		goto a
	}
	wf = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wi
	eO = m.G2
	ht = 32
	eP = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(eO+59)<<(uint(ht)%64) | base.I64_extend_i32_u(eP)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(eO+8)<<(uint(ht)%64) | base.I64_extend_i32_u(b+32)
	ne = m.G1
	Fn973(m, b+176, ne+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	wj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wm
	Fn656(m, eP)
	a = m.M
	goto a
Z:
	vr = *(*int64)(unsafe.Add(a, uint32(l1)))
	eh = l1 + 3
	vs = *(*int64)(unsafe.Add(a, uint32(eh)))
	if vr^8463439508957651310|(vs^7308339945078088805) != 0 {
		goto a5
	}
	aT = m.G1
	vt = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = vt
	mn = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if mn != 2 {
		goto bh
	}
	ei = aT + 507100
bi:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn967(m, b+176, aU, ei)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if mq != 1 {
		goto bj
	}
	vu = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
bk:
	vh = *(*int64)(unsafe.Add(a, uint32(l1)))
	vi = int64(*(*uint16)(unsafe.Add(a, uint32(l1+8))))
	if vh^7594244780875348340|(vi^29795) != 0 {
		goto b
	}
	Fn1088(m, l0, l3, l4, l5)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ml == 0 {
		goto a
	}
	vj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = vm
	ef = m.G2
	hs = 32
	eg = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(ef+59)<<(uint(hs)%64) | base.I64_extend_i32_u(eg)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(ef+8)<<(uint(hs)%64) | base.I64_extend_i32_u(b+32)
	mm = m.G1
	Fn973(m, b+176, mm+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	vn = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vq
	Fn656(m, eg)
	a = m.M
	goto a
bl:
	mb = *(*int32)(unsafe.Add(a, uint32(l1)))
	mc = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if mb^1886220131|(mc^2019912816) != 0 {
		goto b
	}
	md = m.G0
	ai = md - 16
	m.G0 = ai
	me = m.G1
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+uint32(_consts[15]))))
	if mf == 3 {
		goto bm
	}
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ea + 500688
	Fn1056(m, ea+500692, ai+12)
	a = m.M
bm:
	mg = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[16])))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec + 1
	if ec < 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mi
	m.G0 = ai + 16
	mj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if mj == 0 {
		goto a
	}
	u9 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = vc
	ed = m.G2
	hr = 32
	ee = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(ed+59)<<(uint(hr)%64) | base.I64_extend_i32_u(ee)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(ed+8)<<(uint(hr)%64) | base.I64_extend_i32_u(b+32)
	mk = m.G1
	Fn973(m, b+176, mk+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	vd = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vg
	Fn656(m, ee)
	a = m.M
	goto a
bo:
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if l7^1819309428|(l8^101) != 0 {
		goto bg
	}
	Fn1086(m, l0, l3, l4, l5)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l9 == 0 {
		goto a
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u4
	d8 = m.G2
	hq = 32
	d9 = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(d8+59)<<(uint(hq)%64) | base.I64_extend_i32_u(d9)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(d8+8)<<(uint(hq)%64) | base.I64_extend_i32_u(b+32)
	ma = m.G1
	Fn973(m, b+176, ma+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u8
	Fn656(m, d9)
	a = m.M
	goto a
bp:
	uR = *(*int64)(unsafe.Add(a, uint32(l1)))
	d5 = l1 + 6
	uS = *(*int64)(unsafe.Add(a, uint32(d5)))
	if uR^7598814394216506724|(uS^7378429103968315764) != 0 {
		goto a1
	}
	Fn1085(m, l0, l3, l5)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lZ == 0 {
		goto a
	}
	uT = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = uW
	d6 = m.G2
	hp = 32
	d7 = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(d6+59)<<(uint(hp)%64) | base.I64_extend_i32_u(d7)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(d6+8)<<(uint(hp)%64) | base.I64_extend_i32_u(b+32)
	l6 = m.G1
	Fn973(m, b+176, l6+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	uX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u0
	Fn656(m, d7)
	a = m.M
	goto a
bq:
	lW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if lW != 1836412517 {
		goto be
	}
	Fn1084(m, l0, l3, l4)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lX == 0 {
		goto a
	}
	uJ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = uM
	d3 = m.G2
	ho = 32
	d4 = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(d3+59)<<(uint(ho)%64) | base.I64_extend_i32_u(d4)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(d3+8)<<(uint(ho)%64) | base.I64_extend_i32_u(b+32)
	lY = m.G1
	Fn973(m, b+176, lY+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	uN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = uQ
	Fn656(m, d4)
	a = m.M
	goto a
br:
	uA = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uA != 8316305113558576229 {
		goto a3
	}
	lO = m.G0
	ah = lO - 16
	m.G0 = ah
	lP = m.G1
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(lP)+uint32(_consts[17]))))
	if lQ == 3 {
		goto bs
	}
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dY + 500704
	Fn1056(m, dY+500708, ah+12)
	a = m.M
bs:
	lR = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[18])))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0 + 1
	if d0 < 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = lT
	m.G0 = ah + 16
	lU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lU == 0 {
		goto a
	}
	uB = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = uE
	d1 = m.G2
	hn = 32
	d2 = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(d1+59)<<(uint(hn)%64) | base.I64_extend_i32_u(d2)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(d1+8)<<(uint(hn)%64) | base.I64_extend_i32_u(b+32)
	lV = m.G1
	Fn973(m, b+176, lV+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	uF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = uI
	Fn656(m, d2)
	a = m.M
	goto a
ae:
	ut = *(*int64)(unsafe.Add(a, uint32(l1)))
	uu = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	if ut^3271705053495519597|(uu^7810770527948006771) != 0 {
		goto b
	}
	aR = m.G1
	uv = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = uv
	lH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if lH != 2 {
		goto bu
	}
	dV = aR + 507340
bv:
	lK = *(*int32)(unsafe.Add(a, uint32(l3)))
	lL = *(*int32)(unsafe.Add(a, uint32(dV)))
	Fn960(m, b+176, lK, lL)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if lM != 1 {
		goto bw
	}
	uw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = uz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto C
bx:
	lD = *(*int32)(unsafe.Add(a, uint32(l1)))
	lE = *(*int32)(unsafe.Add(a, uint32(dG)))
	if lD^1702127980|(lE^1818325605) != 0 {
		goto bl
	}
	Fn1082(m, l0, l3)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lF == 0 {
		goto a
	}
	ul = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = um
	un = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = uo
	dT = m.G2
	hm = 32
	dU = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(dT+59)<<(uint(hm)%64) | base.I64_extend_i32_u(dU)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(dT+8)<<(uint(hm)%64) | base.I64_extend_i32_u(b+32)
	lG = m.G1
	Fn973(m, b+176, lG+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	up = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = us
	Fn656(m, dU)
	a = m.M
	goto a
by:
	ub = *(*int64)(unsafe.Add(a, uint32(l1)))
	dQ = l1 + 8
	uc = int64(*(*uint32)(unsafe.Add(a, uint32(dQ))))
	if ub^8443515263078850932|(uc^1852795246) != 0 {
		goto bf
	}
	Fn1081(m, l0, l3, l4, l5)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lB == 0 {
		goto a
	}
	ud = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ug
	dR = m.G2
	hl = 32
	dS = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(dR+59)<<(uint(hl)%64) | base.I64_extend_i32_u(dS)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(dR+8)<<(uint(hl)%64) | base.I64_extend_i32_u(b+32)
	lC = m.G1
	Fn973(m, b+176, lC+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	uh = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = uk
	Fn656(m, dS)
	a = m.M
	goto a
bz:
	lx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dN = l1 + 4
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if lx^1869180533|(ly^110) != 0 {
		goto bo
	}
	Fn1080(m, l0, l3, l4, l5)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lz == 0 {
		goto a
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t6
	dO = m.G2
	hk = 32
	dP = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(dO+59)<<(uint(hk)%64) | base.I64_extend_i32_u(dP)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(dO+8)<<(uint(hk)%64) | base.I64_extend_i32_u(b+32)
	lA = m.G1
	Fn973(m, b+176, lA+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ua
	Fn656(m, dP)
	a = m.M
	goto a
bA:
	tT = *(*int64)(unsafe.Add(a, uint32(l1)))
	tU = *(*int64)(unsafe.Add(a, uint32(c6)))
	if tT^3274802119968781162|(tU^7957693916049845618) != 0 {
		goto bp
	}
	Fn1079(m, l0, l3, l4, l5)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lv == 0 {
		goto a
	}
	tV = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tY
	dL = m.G2
	hj = 32
	dM = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(dL+59)<<(uint(hj)%64) | base.I64_extend_i32_u(dM)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(dL+8)<<(uint(hj)%64) | base.I64_extend_i32_u(b+32)
	lw = m.G1
	Fn973(m, b+176, lw+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t2
	Fn656(m, dM)
	a = m.M
	goto a
bB:
	ls = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ls != 1852797802 {
		goto bq
	}
	Fn1078(m, l0, l3, l4, l5)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lt == 0 {
		goto a
	}
	tL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tO
	dJ = m.G2
	hi = 32
	dK = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(dJ+59)<<(uint(hi)%64) | base.I64_extend_i32_u(dK)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(dJ+8)<<(uint(hi)%64) | base.I64_extend_i32_u(b+32)
	lu = m.G1
	Fn973(m, b+176, lu+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	tP = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tS
	Fn656(m, dK)
	a = m.M
	goto a
bC:
	lo = *(*int32)(unsafe.Add(a, uint32(l1)))
	dG = l1 + 3
	lp = *(*int32)(unsafe.Add(a, uint32(dG)))
	if lo^1634100580|(lp^1953264993) != 0 {
		goto bx
	}
	Fn1077(m, l0, l3, l4, l5)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lq == 0 {
		goto a
	}
	tD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tG
	dH = m.G2
	hh = 32
	dI = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(dH+59)<<(uint(hh)%64) | base.I64_extend_i32_u(dI)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(dH+8)<<(uint(hh)%64) | base.I64_extend_i32_u(b+32)
	lr = m.G1
	Fn973(m, b+176, lr+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	tH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tK
	Fn656(m, dI)
	a = m.M
	goto a
bD:
	tt = *(*int64)(unsafe.Add(a, uint32(l1)))
	tu = int64(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if tt^7956016061200822132|(tu^103) != 0 {
		goto a8
	}
	Fn1076(m, l0, l3)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lm == 0 {
		goto a
	}
	tv = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ty
	dE = m.G2
	hg = 32
	dF = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(dE+59)<<(uint(hg)%64) | base.I64_extend_i32_u(dF)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(dE+8)<<(uint(hg)%64) | base.I64_extend_i32_u(b+32)
	ln = m.G1
	Fn973(m, b+176, ln+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	tz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tC
	Fn656(m, dF)
	a = m.M
	goto a
U:
	kC = *(*int32)(unsafe.Add(a, uint32(l1)))
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if kC^1836216166|(kD^29793) != 0 {
		goto b
	}
	aN = m.G1
	sU = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = sU
	kE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if kE != 2 {
		goto bE
	}
	dh = aN + 511132
bF:
	kH = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn966(m, b+176, kH, dh)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if kI != 1 {
		goto bG
	}
	sV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
bH:
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if (kv^28257|(kw^121))&65535 != 0 {
		goto b
	}
	kx = m.G1
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[9]))))
	if ky == 3 {
		goto bI
	}
	Fn402(m)
	a = m.M
bI:
	kz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[10])))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg + 1
	if dg <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kB
	goto a
bJ:
	km = *(*int32)(unsafe.Add(a, uint32(l1)))
	if km != 1684632949 {
		goto bB
	}
	kn = m.G0
	X = kn - 16
	m.G0 = X
	ko = m.G1
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko)+uint32(_consts[23]))))
	if kp == 3 {
		goto bK
	}
	da = m.G1
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = da + 500616
	Fn1056(m, da+500620, X+12)
	a = m.M
bK:
	kq = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[24])))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc + 1
	if dc < 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ks
	m.G0 = X + 16
	kt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kt == 0 {
		goto a
	}
	sM = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sP
	dd = m.G2
	hb = 32
	de = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(dd+59)<<(uint(hb)%64) | base.I64_extend_i32_u(de)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(dd+8)<<(uint(hb)%64) | base.I64_extend_i32_u(b+32)
	ku = m.G1
	Fn973(m, b+176, ku+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sT
	Fn656(m, de)
	a = m.M
	goto a
ac:
	sK = *(*int64)(unsafe.Add(a, uint32(l1)))
	c6 = l1 + 6
	sL = *(*int64)(unsafe.Add(a, uint32(c6)))
	if sK^8027716266735990125|(sL^7814437141528932200) != 0 {
		goto bA
	}
	kh = m.G1
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh)+uint32(_consts[25]))))
	if ki == 3 {
		goto bM
	}
	c7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c7 + 509020
	Fn1056(m, c7+509024, b+176)
	a = m.M
bM:
	kj = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[26])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9 + 1
	if c9 <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kl
	goto a
bN:
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if (j7^29301|(j8^108))&65535 != 0 {
		goto bH
	}
	j9 = m.G0
	W = j9 - 16
	m.G0 = W
	ka = m.G1
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+uint32(_consts[27]))))
	if kb == 3 {
		goto bO
	}
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = c1 + 507344
	Fn1056(m, c1+507348, W+12)
	a = m.M
bO:
	kc = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[28])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3 + 1
	if c3 < 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ke
	m.G0 = W + 16
	kf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kf == 0 {
		goto a
	}
	sC = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sF
	c4 = m.G2
	ha = 32
	c5 = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(c4+59)<<(uint(ha)%64) | base.I64_extend_i32_u(c5)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(c4+8)<<(uint(ha)%64) | base.I64_extend_i32_u(b+32)
	kg = m.G1
	Fn973(m, b+176, kg+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	sG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sJ
	Fn656(m, c5)
	a = m.M
	goto a
bQ:
	ss = *(*int64)(unsafe.Add(a, uint32(l1)))
	cY = l1 + 8
	st = int64(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if ss^8314045561195225444|(st^115) != 0 {
		goto bD
	}
	Fn1073(m, l0, l3, l5)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j5 == 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sx
	cZ = m.G2
	g9 = 32
	c0 = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cZ+59)<<(uint(g9)%64) | base.I64_extend_i32_u(c0)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cZ+8)<<(uint(g9)%64) | base.I64_extend_i32_u(b+32)
	j6 = m.G1
	Fn973(m, b+176, j6+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	sy = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sB
	Fn656(m, c0)
	a = m.M
	goto a
bR:
	j1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if j1^1701080941|(j2^108) != 0 {
		goto bz
	}
	Fn1072(m, l0, l3, l5)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j3 == 0 {
		goto a
	}
	sk = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sn
	cW = m.G2
	g8 = 32
	cX = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cW+59)<<(uint(g8)%64) | base.I64_extend_i32_u(cX)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cW+8)<<(uint(g8)%64) | base.I64_extend_i32_u(b+32)
	j4 = m.G1
	Fn973(m, b+176, j4+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	so = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sr
	Fn656(m, cX)
	a = m.M
	goto a
bS:
	jX = *(*int32)(unsafe.Add(a, uint32(l1)))
	jY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if jX^1853189987|(jY^1919251566) != 0 {
		goto bC
	}
	Fn1071(m, l0, l3, l4, l5)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jZ == 0 {
		goto a
	}
	sc = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sf
	cU = m.G2
	g7 = 32
	cV = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cU+59)<<(uint(g7)%64) | base.I64_extend_i32_u(cV)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cU+8)<<(uint(g7)%64) | base.I64_extend_i32_u(b+32)
	j0 = m.G1
	Fn973(m, b+176, j0+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	sg = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sj
	Fn656(m, cV)
	a = m.M
	goto a
aa:
	r1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	r2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if r1^3270850771379581551|(r2^1952672100) != 0 {
		goto by
	}
	aL = m.G1
	r3 = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = r3
	jN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if jN != 2 {
		goto bT
	}
	cM = aL + 507196
bU:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	jQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	Fn960(m, b+176, aM, jQ)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jR != 1 {
		goto bV
	}
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
Y:
	rQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	rR = int64(*(*uint16)(unsafe.Add(a, uint32(l1+8))))
	if rQ^7594316253778375270|(rR^29795) != 0 {
		goto bk
	}
	aJ = m.G1
	rS = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = rS
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if jD != 2 {
		goto bW
	}
	cE = aJ + 506812
bX:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	jG = *(*int32)(unsafe.Add(a, uint32(cE)))
	Fn960(m, b+176, aK, jG)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jH != 1 {
		goto bY
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
bZ:
	jA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jA != 1952672100 {
		goto bJ
	}
	Fn1070(m, l0, l3, l4, l5)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jB == 0 {
		goto a
	}
	rI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rL
	cC = m.G2
	g6 = 32
	cD = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cC+59)<<(uint(g6)%64) | base.I64_extend_i32_u(cD)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cC+8)<<(uint(g6)%64) | base.I64_extend_i32_u(b+32)
	jC = m.G1
	Fn973(m, b+176, jC+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	rM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rP
	Fn656(m, cD)
	a = m.M
	goto a
b0:
	ro = *(*int64)(unsafe.Add(a, uint32(l1)))
	cx = l1 + 8
	rp = int64(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if ro^7310308002277323366|(rp^116) != 0 {
		goto b1
	}
	Fn1068(m, l0, l3, l4, l5)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jw == 0 {
		goto a
	}
	rq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rt
	cy = m.G2
	g4 = 32
	cz = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cy+59)<<(uint(g4)%64) | base.I64_extend_i32_u(cz)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cy+8)<<(uint(g4)%64) | base.I64_extend_i32_u(b+32)
	jx = m.G1
	Fn973(m, b+176, jx+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ru = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rx
	Fn656(m, cz)
	a = m.M
	goto a
b2:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	cu = l1 + 2
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if (js^25971|(jt^116))&65535 != 0 {
		goto bN
	}
	Fn1067(m, l0, l3, l4, l5)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ju == 0 {
		goto a
	}
	rg = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rj
	cv = m.G2
	g3 = 32
	cw = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cv+59)<<(uint(g3)%64) | base.I64_extend_i32_u(cw)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cv+8)<<(uint(g3)%64) | base.I64_extend_i32_u(b+32)
	jv = m.G1
	Fn973(m, b+176, jv+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	rk = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rn
	Fn656(m, cw)
	a = m.M
	goto a
b3:
	jo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = l1 + 4
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if jo^1970365796|(jp^101) != 0 {
		goto bR
	}
	Fn1066(m, l0, l3, l4, l5)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jq == 0 {
		goto a
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rb
	cs = m.G2
	g2 = 32
	ct = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cs+59)<<(uint(g2)%64) | base.I64_extend_i32_u(ct)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cs+8)<<(uint(g2)%64) | base.I64_extend_i32_u(b+32)
	jr = m.G1
	Fn973(m, b+176, jr+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	rc = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rf
	Fn656(m, ct)
	a = m.M
	goto a
b4:
	jf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jf != 1702125924 {
		goto b5
	}
	Fn1063(m, l0, l4)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jg == 0 {
		goto a
	}
	qK = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qN
	cl = m.G2
	gZ = 32
	cm = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cl+59)<<(uint(gZ)%64) | base.I64_extend_i32_u(cm)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cl+8)<<(uint(gZ)%64) | base.I64_extend_i32_u(b+32)
	jh = m.G1
	Fn973(m, b+176, jh+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qR
	Fn656(m, cm)
	a = m.M
	goto a
X:
	qI = *(*int64)(unsafe.Add(a, uint32(l1)))
	qJ = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if qI^8389191687757195636|(qJ^97) != 0 {
		goto b0
	}
	Fn851(m, b+176, l4)
	a = m.M
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if jc != 0 {
		goto aD
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	N = m.Env.Malloc(m, int32(112))
	a = m.M
	if N == 0 {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(N)+9)) = uint8(jd)
	je = 15
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(je)
	*(*int64)(unsafe.Add(a, uint32(N))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b6:
	qz = *(*int64)(unsafe.Add(a, uint32(l1)))
	if qz != 7308613718931431780 {
		goto br
	}
	Fn1062(m, l0, l4)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ja == 0 {
		goto a
	}
	qA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qD
	cj = m.G2
	gY = 32
	ck = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cj+59)<<(uint(gY)%64) | base.I64_extend_i32_u(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cj+8)<<(uint(gY)%64) | base.I64_extend_i32_u(b+32)
	jb = m.G1
	Fn973(m, b+176, jb+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qH
	Fn656(m, ck)
	a = m.M
	goto a
b7:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if iO^1702132066|(iP^115) != 0 {
		goto b3
	}
	iQ = m.G0
	c = iQ - 48
	m.G0 = c
	Fn852(m, c, l4)
	a = m.M
	b4 = 1
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iR != b4 {
		goto b8
	}
	qn = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qq
	T = b4
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = c + 48
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i8 == 0 {
		goto a
	}
	qr = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qu
	ch = m.G2
	gX = 32
	ci = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(ch+59)<<(uint(gX)%64) | base.I64_extend_i32_u(ci)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(ch+8)<<(uint(gX)%64) | base.I64_extend_i32_u(b+32)
	i9 = m.G1
	Fn973(m, b+176, i9+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qv = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qy
	Fn656(m, ci)
	a = m.M
	goto a
b9:
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if (iE^29811|(iF^114))&65535 != 0 {
		goto b2
	}
	iG = m.G0
	S = iG - 16
	m.G0 = S
	iH = m.G1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[33]))))
	if iI == 3 {
		goto ca
	}
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bZ + 500680
	Fn1056(m, bZ+500684, S+12)
	a = m.M
ca:
	iJ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[34])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1 + 1
	if b1 < 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iL
	m.G0 = S + 16
	iM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if iM == 0 {
		goto a
	}
	qf = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qi
	b2 = m.G2
	gW = 32
	b3 = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(b2+59)<<(uint(gW)%64) | base.I64_extend_i32_u(b3)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(b2+8)<<(uint(gW)%64) | base.I64_extend_i32_u(b+32)
	iN = m.G1
	Fn973(m, b+176, iN+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qm
	Fn656(m, b3)
	a = m.M
	goto a
cc:
	p6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if p6 != 7957695015191409254 {
		goto b6
	}
	iw = m.G0
	R = iw - 16
	m.G0 = R
	ix = m.G1
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+uint32(_consts[35]))))
	if iy == 3 {
		goto cd
	}
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bU + 500712
	Fn1056(m, bU+500716, R+12)
	a = m.M
cd:
	iz = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[36])))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW + 1
	if bW < 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iB
	m.G0 = R + 16
	iC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if iC == 0 {
		goto a
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qa
	bX = m.G2
	gV = 32
	bY = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(bX+59)<<(uint(gV)%64) | base.I64_extend_i32_u(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(bX+8)<<(uint(gV)%64) | base.I64_extend_i32_u(b+32)
	iD = m.G1
	Fn973(m, b+176, iD+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qe
	Fn656(m, bY)
	a = m.M
	goto a
V:
	ip = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = l1 + 3
	iq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if ip^1768121700|(iq^1818324329) != 0 {
		goto bS
	}
	ir = m.G1
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+uint32(_consts[37]))))
	if is == 3 {
		goto cf
	}
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR + 500696
	Fn1056(m, bR+500700, b+176)
	a = m.M
cf:
	it = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[38])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT + 1
	if bT <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iv
	goto a
T:
	il = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = l1 + 4
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if il^1634692198|(im^116) != 0 {
		goto b7
	}
	Fn1058(m, b+176, l4)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if in != 0 {
		goto aM
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP + 1
	if bP <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	io = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = io
	goto a
cg:
	ib = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ib != 1819242338 {
		goto b4
	}
	ic = m.G0
	Q = ic - 16
	m.G0 = Q
	id = m.G1
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[39]))))
	if ie == 3 {
		goto ch
	}
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bH + 501976
	Fn1056(m, bH+501980, Q+12)
	a = m.M
ch:
	ig = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[40])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ + 1
	if bJ < 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ii
	m.G0 = Q + 16
	ij = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ij == 0 {
		goto a
	}
	pY = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p1
	bK = m.G2
	gU = 32
	bL = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(bK+59)<<(uint(gU)%64) | base.I64_extend_i32_u(bL)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(bK+8)<<(uint(gU)%64) | base.I64_extend_i32_u(b+32)
	ik = m.G1
	Fn973(m, b+176, ik+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p5
	Fn656(m, bL)
	a = m.M
	goto a
R:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	bD = l1 + 2
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if (h4^28265|(h5^116))&65535 != 0 {
		goto b9
	}
	h6 = m.G1
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6)+uint32(_consts[41]))))
	if h7 == 3 {
		goto cj
	}
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bE + 501856
	Fn1056(m, bE+501860, b+176)
	a = m.M
cj:
	h8 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[42])))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG + 1
	if bG <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ia
	goto a
W:
	pG = *(*int64)(unsafe.Add(a, uint32(l1)))
	if pG != 7308324465885869422 {
		goto cc
	}
	aI = m.G1
	pH = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = pH
	hU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if hU != 2 {
		goto ck
	}
	bw = aI + 507812
cl:
	hX = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn1047(m, b+176, hX, bw)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if hY != 1 {
		goto cm
	}
	pI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
l:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h2 == 0 {
		goto a
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = pT
	bB = m.G2
	gT = 32
	bC = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(bB+59)<<(uint(gT)%64) | base.I64_extend_i32_u(bC)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(bB+8)<<(uint(gT)%64) | base.I64_extend_i32_u(b+32)
	h3 = m.G1
	Fn973(m, b+176, h3+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pX
	Fn656(m, bC)
	a = m.M
	goto a
S:
	hO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hO != 1701736302 {
		goto cg
	}
	hP = m.G1
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+uint32(_consts[45]))))
	if hQ == 3 {
		goto cn
	}
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bt + 500672
	Fn1056(m, bt+500676, b+176)
	a = m.M
cn:
	hR = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[46])))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv + 1
	if bv <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hT
	goto a
ck:
	hV = m.G1
	hW = Fn272(m, hV+507808, b+336)
	a = m.M
	bw = hW
	goto cl
cm:
	B = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = B
	Fn848(m, b+176, b+336, l4, l5)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if hZ != 1 {
		goto co
	}
	pM = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto l
	}
cp:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto l
co:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	L = m.Env.Malloc(m, int32(112))
	a = m.M
	if L == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h0
	h1 = 6
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(h1)
	*(*int64)(unsafe.Add(a, uint32(L))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		goto l
	}
	goto cp
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch iS {
	default:
	case 1:
		goto cq
	case 2:
		goto cr
	}
	iT = m.G1
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+uint32(_consts[47]))))
	if iU == 3 {
		goto cs
	}
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b5 + 500632
	Fn1056(m, b5+500636, c+44)
	a = m.M
cs:
	iV = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[48])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7 + 1
	b8 = 0
	if b7 < b8 {
		goto x
	}
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iX
	T = b8
	goto w
cr:
	i3 = m.G1
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[49]))))
	if i4 == 3 {
		goto ct
	}
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cd + 500624
	Fn1056(m, cd+500628, c+44)
	a = m.M
ct:
	i5 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[50])))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf + 1
	cg = 0
	if cf < cg {
		goto x
	}
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i7
	T = cg
	goto w
cq:
	iY = m.G1
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+uint32(_consts[51]))))
	if iZ == 3 {
		goto cu
	}
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b9 + 500640
	Fn1056(m, b9+500644, c+44)
	a = m.M
cu:
	i0 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[52])))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb + 1
	cc = 0
	if cb < cc {
		goto x
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i2
	T = cc
	goto w
b5:
	ji = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ji != 1701669236 {
		goto cv
	}
	Fn1064(m, l0, l4)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jj == 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qV
	cn = m.G2
	g0 = 32
	co = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cn+59)<<(uint(g0)%64) | base.I64_extend_i32_u(co)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cn+8)<<(uint(g0)%64) | base.I64_extend_i32_u(b+32)
	jk = m.G1
	Fn973(m, b+176, jk+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qZ
	Fn656(m, co)
	a = m.M
	goto a
cv:
	jl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jl != 1953720684 {
		goto bZ
	}
	Fn1065(m, l0, l3, l4, l5)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jm == 0 {
		goto a
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q3
	cp = m.G2
	g1 = 32
	cq = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cp+59)<<(uint(g1)%64) | base.I64_extend_i32_u(cq)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cp+8)<<(uint(g1)%64) | base.I64_extend_i32_u(b+32)
	jn = m.G1
	Fn973(m, b+176, jn+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q7
	Fn656(m, cq)
	a = m.M
	goto a
b1:
	ry = *(*int64)(unsafe.Add(a, uint32(l1)))
	rz = int64(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if ry^8031151179464336743|(rz^114) != 0 {
		goto bQ
	}
	Fn1069(m, l0, l3, l4, l5)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jy == 0 {
		goto a
	}
	rA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rD
	cA = m.G2
	g5 = 32
	cB = b + 336
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(cA+59)<<(uint(g5)%64) | base.I64_extend_i32_u(cB)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(cA+8)<<(uint(g5)%64) | base.I64_extend_i32_u(b+32)
	jz = m.G1
	Fn973(m, b+176, jz+3697, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	rE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rH
	Fn656(m, cB)
	a = m.M
	goto a
bW:
	jE = m.G1
	jF = Fn272(m, jE+506808, b+336)
	a = m.M
	cE = jF
	goto bX
bY:
	n = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if n == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = n
	Fn848(m, b+176, b+336, l4, l5)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jI == 0 {
		goto cx
	}
	rX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
cx:
	U = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		z = U
		goto o
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		z = U
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = U
	goto o
cw:
	jJ = m.G1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+uint32(_consts[9]))))
	if jK == 3 {
		goto cy
	}
	Fn402(m)
	a = m.M
cy:
	jL = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[10])))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI + 1
	if cI <= -1 {
		goto c
	}
	jM = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	z = cJ
	goto o
bT:
	jO = m.G1
	jP = Fn272(m, jO+507192, b+336)
	a = m.M
	cM = jP
	goto bU
bV:
	o = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if o == 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = o
	Fn848(m, b+176, b+336, l4, l5)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jS == 0 {
		goto cA
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cN {
		goto g
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cO
	if cO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto g
cA:
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		x = V
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		x = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	x = V
	goto p
cz:
	jT = m.G1
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+uint32(_consts[9]))))
	if jU == 3 {
		goto cB
	}
	Fn402(m)
	a = m.M
cB:
	jV = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[10])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ + 1
	if cQ <= -1 {
		goto c
	}
	jW = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cR
	x = cR
	goto p
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	kF = m.G1
	kG = Fn272(m, kF+511128, b+336)
	a = m.M
	dh = kG
	goto bF
bG:
	g = *(*int32)(unsafe.Add(a, uint32(b)+180))
	di = m.Env.PyObject_Size(m, g)
	a = m.M
	if -1 < di {
		goto cC
	}
	Y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Y == 0 {
		goto cD
	}
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[53])))
	if kL == 2 {
		goto cE
	}
	Fn187(m, b+383)
	a = m.M
cE:
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[54])))
	if kK == kN {
		goto aJ
	}
	Z = b + 184
	dj = 0
	kO = m.G0
	dk = 48
	d = kO - dk
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(dj)
	kP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(kP)
	Fn3039(m, d+36, d+47)
	a = m.M
	sZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(Z))) = s2
	m.G0 = d + dk
cF:
	aa = b + 184
	hc = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+366)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+358)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+350)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(b)+342)) = hf
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hc
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hd
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = he
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto k
cC:
	if di == 0 {
		goto cG
	}
	aO = m.G1
	s3 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = s3
	kQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 383
	if kQ != 2 {
		goto cH
	}
	dl = aO + 511164
cI:
	kT = *(*int32)(unsafe.Add(a, uint32(dl)))
	i = m.Env.PyImport_Import(m, kT)
	a = m.M
	if i != 0 {
		goto cJ
	}
	ab = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ab == 0 {
		goto cK
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[53])))
	if kW == 2 {
		goto cL
	}
	Fn187(m, b+383)
	a = m.M
cL:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[54])))
	if kV == kY {
		goto aI
	}
	aP = 48
	ac = b + aP
	dm = 0
	kZ = m.G0
	e = kZ - aP
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(dm)
	k0 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(k0)
	Fn3039(m, e+36, e+47)
	a = m.M
	s4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(ac))) = s7
	m.G0 = e + aP
cM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ad = b + 48
	tc = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = td
	te = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tf
	goto k
cD:
	Fn189(m, b+184)
	a = m.M
	goto cF
cJ:
	aQ = m.G1
	tg = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = tg
	k4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 383
	if k4 != 2 {
		goto cN
	}
	dr = aQ + 511148
cO:
	k7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	C = m.Env.PyObject_GetAttr(m, i, k7)
	a = m.M
	if C != 0 {
		goto cP
	}
	ae = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ae == 0 {
		goto cQ
	}
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	la = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[53])))
	if la == 2 {
		goto cR
	}
	Fn187(m, b+383)
	a = m.M
cR:
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[54])))
	if k9 == lc {
		goto aG
	}
	af = b + 88
	ds = 0
	ld = m.G0
	dt = 48
	f = ld - dt
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ds)
	le = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(le)
	Fn3039(m, f+36, f+47)
	a = m.M
	th = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(af))) = tk
	m.G0 = f + dt
cS:
	ag = b + 88
	tl = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = to
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto k
cK:
	Fn189(m, b+48)
	a = m.M
	goto cM
cG:
	Fn1050(m, b+176, l3, 3)
	a = m.M
	dn = 1
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if k1 != dn {
		goto cT
	}
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tb
	do = dn
cU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto d
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq == 0 {
		bd = g
		goto v
	}
	goto d
cH:
	kR = m.G1
	kS = Fn272(m, kR+511160, b+176)
	a = m.M
	dl = kS
	goto cI
cT:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	O = m.Env.Malloc(m, int32(112))
	a = m.M
	if O == 0 {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(O)+9)) = uint8(k2)
	k3 = 34
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(k3)
	*(*int64)(unsafe.Add(a, uint32(O))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	do = 0
	goto cU
cN:
	k5 = m.G1
	k6 = Fn272(m, k5+511144, b+176)
	a = m.M
	dr = k6
	goto cO
cP:
	Fn1050(m, b+176, l3, 3)
	a = m.M
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if lf != 1 {
		goto cV
	}
	tp = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ts
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[6])))
	if 0 < lh {
		goto cW
	}
	Fn224(m, g)
	a = m.M
K:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[6])))
	if 0 < lj {
		goto L
	}
	Fn224(m, C)
	a = m.M
y:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
cQ:
	Fn189(m, b+88)
	a = m.M
	goto cS
cV:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	t = m.Env.Malloc(m, int32(112))
	a = m.M
	if t == 0 {
		goto aF
	}
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(lk)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	ll = 33
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(ll)
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dC {
		goto d
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		goto d
	}
	bd = i
	goto v
L:
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dy {
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto y
cW:
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dw {
		goto L
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dx
	if dx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto K
bu:
	lI = m.G1
	lJ = Fn272(m, lI+507336, b+336)
	a = m.M
	dV = lJ
	goto bv
bw:
	p = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if p == 0 {
		as = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = p
	Fn848(m, b+176, b+336, l4, l5)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if lN != 0 {
		goto av
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		as = aS
		goto q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		as = aS
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	as = aS
	goto q
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	mo = m.G1
	mp = Fn272(m, mo+507096, b+336)
	a = m.M
	ei = mp
	goto bi
bj:
	aV = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+180))
	vy = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = vy
	mr = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if mr != 2 {
		goto cX
	}
	ej = aV + 507180
cY:
	mu = *(*int32)(unsafe.Add(a, uint32(ej)))
	Fn1089(m, b+176, aU, mu)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if mv != 1 {
		goto cZ
	}
	vz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vC
	goto e
cX:
	ms = m.G1
	mt = Fn272(m, ms+507176, b+336)
	a = m.M
	ej = mt
	goto cY
cZ:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ek == -1 {
		goto c0
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+184))
	u = ek
	aj = mw
	E = mx
z:
	a0 = m.G1
	vR = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = vR
	mD = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if mD != 2 {
		goto c1
	}
	eq = a0 + 507132
c2:
	Fn1090(m, b+176, aU, eq)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if mG != 1 {
		goto c3
	}
	vS = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if u != 0 {
		goto E
	}
	goto e
c0:
	aW = m.G1
	vD = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = vD
	my = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 383
	if my != 2 {
		goto c4
	}
	el = aW + 507116
c5:
	mB = *(*int32)(unsafe.Add(a, uint32(el)))
	q = m.Env.PyObject_GetAttr(m, D, mB)
	a = m.M
	if q != 0 {
		goto c6
	}
	Fn286(m, b+176)
	a = m.M
	vE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if vE != 1 {
		goto c7
	}
	vF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = vI
c8:
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
c4:
	mz = m.G1
	mA = Fn272(m, mz+507112, b+176)
	a = m.M
	el = mA
	goto c5
c6:
	Fn431(m, b+336, q)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if mC != 1 {
		goto c9
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vQ
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = en
	if en != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
c7:
	Fn189(m, b+296)
	a = m.M
	goto c8
c9:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+348))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+344))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		u = aZ
		aj = aX
		E = aY
		goto z
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	if ep != 0 {
		u = aZ
		aj = aX
		E = aY
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	u = aZ
	aj = aX
	E = aY
	goto z
c1:
	mE = m.G1
	mF = Fn272(m, mE+507128, b+336)
	a = m.M
	eq = mF
	goto c2
c3:
	j = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1073741823 < uint32(ak) {
		goto J
	}
	al = ak << 2
	if 2147483645 <= uint32(al) {
		goto J
	}
	if al != 0 {
		goto da
	}
	es = 0
	et = 4
	am = ak
db:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = es
	if am == eu {
		goto H
	}
	ev = b + 336 | 4
	ew = 0
	a1 = ew
	ex = ew
dc:
	mI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	h = *(*int32)(unsafe.Add(a, uint32(mI+a1)))
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ey + 1
dd:
	mJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+87)))
	if mK&32 != 0 {
		goto de
	}
	mL = m.G14
	ez = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < ez {
		goto df
	}
	mM = m.G14
	*(*int32)(unsafe.Add(a, uint32(mM))) = ez + 1
df:
	mN = m.G14
	Fn274(m, l0+8, h, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto r
da:
	er = Fn252(m, al, 4)
	a = m.M
	if er == 0 {
		goto aE
	}
	mH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	es = ak
	et = er
	am = mH
	goto db
de:
	a2 = m.G1
	vW = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = vW
	mO = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 383
	if mO != 2 {
		goto dg
	}
	eA = a2 + 507148
dh:
	Fn1091(m, b+336, h, eA)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if mR != 1 {
		goto di
	}
	vX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto r
dg:
	mP = m.G1
	mQ = Fn272(m, mP+507144, b+176)
	a = m.M
	eA = mQ
	goto dh
di:
	mS = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mS
	v1 = *(*int64)(unsafe.Add(a, uint32(ev)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v1
	a3 = m.G1
	v2 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = v2
	mT = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b + 383
	if mT != 2 {
		goto dj
	}
	eB = a3 + 507164
dk:
	Fn1047(m, b+176, h, eB)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if mW != 1 {
		goto dl
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
A:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if mY == 0 {
		goto r
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.Env.Free(m, mZ)
	a = m.M
	goto r
dj:
	mU = m.G1
	mV = Fn272(m, mU+507160, b+296)
	a = m.M
	eB = mV
	goto dk
dm:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if a4 != m1 {
		goto M
	}
	an = b + 284
	m2 = m.G0
	w = m2 - 16
	m.G0 = w
	a5 = 4
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	m3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eF = eE << 1
	if uint32(a5) < uint32(eF) {
		goto dn
	}
	a6 = a5
do:
	eG = 4
	Fn259(m, w+a5, eE, m3, a6, eG, eG)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if m4 != 1 {
		goto dp
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, m5, m6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	v = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	Fn848(m, b+136, b+132, l4, l5)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mX != 1 {
		goto dm
	}
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = wa
	Fn1092(m, b+144, b+120, b+176)
	a = m.M
	wb = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = we
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eC {
		goto A
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	if eD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto A
M:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(m8+a4<<2))) = m0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a4 + 1
	eH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eH {
		goto N
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eI
	if eI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if m9 == 0 {
		goto dq
	}
	na = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.Env.Free(m, na)
	a = m.M
dq:
	eJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eJ {
		goto O
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eK
	if eK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	eL = ex + 1
	eM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(am) < uint32(eM) {
		goto dr
	}
	eN = eM
ds:
	if uint32(eL) < uint32(eN) {
		a1 = a1 + 4
		ex = eL
		goto dc
	}
	goto H
dn:
	a6 = eF
	goto do
dp:
	m7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = a6
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = m7
	m.G0 = w + 16
	goto M
dr:
	eN = am
	goto ds
a9:
	nl = m.G1
	nm = Fn272(m, nl+508640, b+336)
	a = m.M
	eV = nm
	goto ba
bb:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ao
	Fn848(m, l0, b+296, l4, l5)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eW {
		goto P
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eX
	if eX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	np = *(*int32)(unsafe.Add(a, uint32(l0)))
	if np == 0 {
		goto a
	}
	goto bc
a6:
	w6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	e4 = l1 + 3
	w7 = *(*int64)(unsafe.Add(a, uint32(e4)))
	if w6^7810194435373626217|(w7^8319100054835197299) != 0 {
		goto a2
	}
	nA = m.G1
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA)+uint32(_consts[9]))))
	if nB == 3 {
		goto dt
	}
	Fn402(m)
	a = m.M
dt:
	nC = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[10])))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6 + 1
	if e6 <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nE
	goto a
aW:
	nP = m.G1
	nQ = Fn272(m, nP+507792, b+336)
	a = m.M
	fd = nQ
	goto aX
aY:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn848(m, l0, b+296, l4, l5)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fe {
		goto Q
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ff
	if ff != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Q:
	nT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nT == 0 {
		goto a
	}
	goto aZ
aV:
	xS = *(*int64)(unsafe.Add(a, uint32(l1)))
	xT = *(*int64)(unsafe.Add(a, uint32(fi)))
	if xS^7957695015192261990|(xT^7955997335093079663) != 0 {
		goto b
	}
	nZ = m.G1
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(nZ)+uint32(_consts[9]))))
	if n0 == 3 {
		goto du
	}
	Fn402(m)
	a = m.M
du:
	n1 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[10])))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm + 1
	if fm <= -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n3
	goto a
aQ:
	ft = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ft {
		goto a
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fu
	if fu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto a
aO:
	fv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fv {
		goto a
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fw
	if fw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto a
aC:
	yC = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = yC
	ol = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ol
	yD = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = yD
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = u
	om = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(om)
	on = Fn1052(m, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = on
	goto h
aw:
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[6])))
	if !(0 < ou) {
		Fn224(m, H)
		a = m.M
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fU {
		goto a
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fV
	if fV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto a
at:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[6])))
	if !(0 < oA) {
		Fn224(m, I)
		a = m.M
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f0 {
		goto a
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f1
	if f1 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto a
as:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	oF = m.G1
	oG = Fn272(m, oF+507256, b+336)
	a = m.M
	f6 = oG
	goto aq
s:
	bk = 8
	Fn1053(m, b+24, x+bk)
	a = m.M
	zC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zC
	Fn1053(m, b+16, y+bk)
	a = m.M
	zD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zD
	o6 = m.G2
	br = base.I64_extend_i32_u(o6+bk) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br | base.I64_extend_i32_u(b+296)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br | base.I64_extend_i32_u(b+136)
	gs = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br | base.I64_extend_i32_u(gs+514884)
	Fn214(m, b+176|4, gs+30711, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x
	o7 = 25
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(o7)
	az = m.Env.Malloc(m, int32(112))
	a = m.M
	if az == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(az))) = 4294967297
	base.MemoryCopy(m, az+8, b+176, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	goto g
dv:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn319(m, aw)
	a = m.M
	Fn319(m, au)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gq {
		ax = bj
		ay = bi
		goto s
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gr
	if gr != 0 {
		ax = bj
		ay = bi
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ax = bj
	ay = bi
	goto s
ar:
	r = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if r == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = r
	Fn848(m, b+176, b+336, l4, l5)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if oJ == 0 {
		goto dx
	}
	zb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ze
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	f7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f7 {
		goto j
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f8
	if f8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto j
t:
	bf = m.G1
	zf = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = zf
	oO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 383
	if oO != 2 {
		goto dy
	}
	ge = bf + 507212
dz:
	oR = *(*int32)(unsafe.Add(a, uint32(ge)))
	Fn960(m, b+176, aM, oR)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if oS == 0 {
		goto dA
	}
	zg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
B:
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gn + -1
	if gn != 1 {
		goto j
	}
	Fn486(m, b+284)
	a = m.M
	goto j
dx:
	at = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = at
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gc {
		y = at
		goto t
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gd
	if gd != 0 {
		y = at
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = at
	goto t
dw:
	oK = m.G1
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(oK)+uint32(_consts[9]))))
	if oL == 3 {
		goto dB
	}
	Fn402(m)
	a = m.M
dB:
	oM = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[10])))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga + 1
	if ga <= -1 {
		goto c
	}
	oN = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gb
	y = gb
	goto t
dy:
	oP = m.G1
	oQ = Fn272(m, oP+507208, b+336)
	a = m.M
	ge = oQ
	goto dz
dA:
	k = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if k == 0 {
		gf = 0
		ax = gf
		ay = gf
		goto s
	}
	bg = m.G1
	zk = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = zk
	oT = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 383
	if oT != 2 {
		goto dC
	}
	gg = bg + 507228
dD:
	oW = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gh
	bh = m.Env.PyDict_GetItemRef(m, k, oW, b+296)
	a = m.M
	if bh < gh {
		goto dE
	}
	oX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bh != 0 {
		goto dF
	}
	au = 0
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	av = m.G1
	oY = m.G0
	J = oY - 16
	m.G0 = J
	zl = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = zl
	oZ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(J))) = J + 15
	if oZ != 2 {
		goto dH
	}
	gi = av + 507244
dI:
	m.G0 = J + 16
	o1 = *(*int32)(unsafe.Add(a, uint32(gi)))
	Fn1103(m, b+176, k, o1)
	a = m.M
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if o2 == 0 {
		goto dJ
	}
	zm = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
dK:
	Fn319(m, au)
	a = m.M
dL:
	gl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gl {
		goto B
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gm
	if gm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto B
dC:
	oU = m.G1
	oV = Fn272(m, oU+507224, b+176)
	a = m.M
	gg = oV
	goto dD
dJ:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aw
	if bh != 0 {
		goto dM
	}
	gj = 0
dN:
	if aw != 0 {
		goto dO
	}
	gk = 0
dP:
	Fn1104(m, b+176, gj, gk)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if o3 != 1 {
		goto dv
	}
	zz = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = zB
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o5
	Fn319(m, aw)
	a = m.M
	goto dK
dE:
	Fn286(m, b+176)
	a = m.M
	zq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if zq != 1 {
		goto dQ
	}
	zr = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = zu
dR:
	zv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto dL
dF:
	au = oX
	goto dG
dH:
	o0 = Fn272(m, av+507240, J)
	a = m.M
	gi = o0
	goto dI
dQ:
	Fn189(m, b+336)
	a = m.M
	goto dR
dM:
	gj = b + 136
	goto dN
dO:
	gk = b + 336
	goto dP
al:
	pb = m.G1
	pc = Fn272(m, pb+506872, b+336)
	a = m.M
	gv = pc
	goto am
an:
	s = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if s == 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = s
	Fn848(m, b+176, b+336, l4, l5)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if pf == 0 {
		goto dT
	}
	zR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gw {
		goto i
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gx
	if gx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto i
dT:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aA
	gB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gB {
		A = aA
		goto n
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gC
	if gC != 0 {
		A = aA
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = aA
	goto n
dS:
	pg = m.G1
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(pg)+uint32(_consts[9]))))
	if ph == 3 {
		goto dU
	}
	Fn402(m)
	a = m.M
dU:
	pi = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[10])))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gz + 1
	if gz <= -1 {
		goto c
	}
	pj = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gA
	A = gA
	goto n
ai:
	pl = m.G1
	pm = Fn272(m, pl+506824, b+336)
	a = m.M
	gD = pm
	goto aj
ak:
	l = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if l == 0 {
		gE = 0
		aE = gE
		aF = gE
		goto m
	}
	bn = m.G1
	z0 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = z0
	pp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 383
	if pp != 2 {
		goto dV
	}
	gF = bn + 506844
dW:
	ps = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gG
	bo = m.Env.PyDict_GetItemRef(m, l, ps, b+296)
	a = m.M
	if bo < gG {
		goto dX
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bo != 0 {
		goto dY
	}
	aB = 0
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = m.G1
	pu = m.G0
	K = pu - 16
	m.G0 = K
	z1 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = z1
	pv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(K))) = K + 15
	if pv != 2 {
		goto d0
	}
	gH = aC + 506860
d1:
	m.G0 = K + 16
	px = *(*int32)(unsafe.Add(a, uint32(gH)))
	Fn1103(m, b+176, l, px)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if py == 0 {
		goto d2
	}
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d3:
	Fn319(m, aB)
	a = m.M
d4:
	gK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gK {
		goto u
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gL
	if gL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto u
dV:
	pq = m.G1
	pr = Fn272(m, pq+506840, b+176)
	a = m.M
	gF = pr
	goto dW
d2:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aD
	if bo != 0 {
		goto d5
	}
	gI = 0
d6:
	if aD != 0 {
		goto d7
	}
	gJ = 0
d8:
	Fn1104(m, b+176, gI, gJ)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if pz != 1 {
		goto ah
	}
	Af = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Ah
	pA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pB
	Fn319(m, aD)
	a = m.M
	goto d3
dX:
	Fn286(m, b+176)
	a = m.M
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if z6 != 1 {
		goto d9
	}
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Aa
ea:
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d4
dY:
	aB = pt
	goto dZ
d0:
	pw = Fn272(m, aC+506856, K)
	a = m.M
	gH = pw
	goto d1
d9:
	Fn189(m, b+336)
	a = m.M
	goto ea
d5:
	gI = b + 136
	goto d6
d7:
	gJ = b + 336
	goto d8
}
func Fn1940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, By, c, Bz, oa, bJ, BA, BB, ob, dL, gc, BC, BD, BE, oc, od int32
	var oe, BF, of, BG, BH, og, dM, gd, BI, BJ, BK, oh, ge, eH, aL, oi int32
	var oj, eI, iX, ok, BL, y, gf, ol, BM, w, bi, eJ, BN, iY, gg, om int32
	var on, oo, op, dN, BO, oq, iZ, BP, or, i0, os, gh, ot, ou, ov, ow int32
	var ox, oy, gi, BQ, oz, gj, BR, BS, BT, oA, BU, i1, BV, BW, BX, oB int32
	var BY, cK, BZ, B0, oC, oD, oE, oF, oG, E, B1, i2, oH, B2, i3, B3 int32
	var B4, B5, oI, B6, cL, B7, B8, oJ, B9, oK, i4, Ca, oL, i5, oM, gk int32
	var i6, oN, oO, i7, oP, Cb, oQ, oR, oS, eK, oT, Cc, gl, eL, oU, oV int32
	var oW, oX, F, dO, gm, oY, eM, cM, cN, cO, eN, x, gn, i8, dP, Cd int32
	var gp, Ce, i9, oZ, o0, o1, o2, Cf, o3, o4, o5, ja, jb, jc, jd, je int32
	var cP, jf, jg, dQ, o6, gq, dR, Cg, Ch, o7, Ci, gr, o8, o9, Cj, Ck int32
	var gs, cQ, jh, dS, gt, gu, ji, Cl, Cm, Cn, eO, Co, Cp, Cq, Cr, gv int32
	var pa, Cs, Ct, Cu, cR, gw, Cv, Cw, Cx, Cy, au, cS, bK, pb, pc, pd int32
	var Cz, CA, CB, jj, pe, pf, gx, cT, cU, cV, cW, pg, ph, jk, jl, jm int32
	var pi, dT, dU, gy, dV, dW, CC, pj, pk, pl, gz, pm, pn, CD, CE, eP int32
	var cX, eQ, eR, Q, CF, CG, CH, CI, CJ, CK, CL, CM, CN, gA, po, pp int32
	var CO, CP, CQ, jn, CR, gB, CS, cY, jo, pq, CT, pr, jp, ps, CU, CV int32
	var CW, CX, CY, CZ, C0, C1, C2, pt, eS, C3, gC, gD, C4, cZ, jq, pu int32
	var jr, pv, C5, pw, js, jt, C6, C7, C8, C9, Da, Db, Dc, px, ju, py int32
	var jv, jw, pz, pA, pB, gE, pC, pD, Dd, De, pE, pF, pG, pH, pI, Df int32
	var Dg, jx, pJ, Dh, Di, pK, dX, eT, jy, Dj, gF, Dk, c0, jz, pL, Dl int32
	var pM, jA, Dm, Dn, Do, Dp, Dq, aM, pN, pO, pP, Dr, jB, Ds, gG, Dt int32
	var c1, jC, pQ, Du, pR, jD, pS, Dv, Dw, Dx, Dy, Dz, DA, pT, eU, DB int32
	var gH, gI, DC, c2, jE, pU, jF, pV, DD, pW, jG, jH, DE, DF, DG, DH int32
	var DI, DJ, DK, pX, jI, pY, jJ, jK, pZ, p0, p1, jL, DL, c3, jM, p2 int32
	var DM, p3, jN, DN, DO, DP, DQ, DR, p4, gJ, p5, gK, p6, p7, p8, p9 int32
	var DS, DT, qa, qb, eV, qc, gL, eW, jO, DU, gM, DV, c4, jP, qd, DW int32
	var qe, jQ, DX, DY, DZ, D0, D1, aN, qf, eX, eY, qg, D2, D3, qh, qi int32
	var qj, qk, jR, D4, gN, D5, c5, jS, ql, D6, qm, jT, D7, D8, D9, Ea int32
	var Eb, aX, Ec, Ed, Ee, qn, Ef, Eg, qo, Eh, Ei, qp, qq, Ej, c6, gO int32
	var jU, qr, qs, jV, jW, qt, gP, aY, eZ, gQ, Ek, gR, El, c7, jX, qu int32
	var Em, qv, jY, En, Eo, Ep, Eq, qw, qx, aO, qy, gS, jZ, j0, j1, qz int32
	var j2, qA, gT, e0, Er, gU, Es, c8, j3, qB, Et, qC, j4, Eu, Ev, Ew int32
	var Ex, Ey, j5, aP, qD, j6, qE, Ez, gV, qF, j7, e1, e2, qG, qH, qI int32
	var j8, j9, EA, EB, ka, EC, ED, kb, EE, gW, EF, c9, kc, qJ, EG, qK int32
	var kd, qL, EH, EI, EJ, EK, EL, EM, qM, e3, EN, gX, gY, EO, da, ke int32
	var qN, kf, qO, EP, qP, kg, kh, EQ, ER, ES, ET, EU, EV, EW, ki, qQ int32
	var qR, qS, kj, kk, qT, qU, kl, EX, db, km, qV, EY, qW, kn, EZ, E0 int32
	var E1, E2, E3, qX, gZ, qY, g0, qZ, q0, q1, q2, aj, aZ, a0, a1, ko int32
	var q3, E4, q4, q5, aQ, g1, E5, q6, E6, q7, dY, q8, q9, ra, E7, rb int32
	var E8, bL, E9, kp, Fa, Fb, P, rc, Z, rd, re, Fc, kq, rf, rg, g2 int32
	var K, ak, Fd, rh, ri, rj, Fe, rk, rl, Ff, kr, g3, rm, Fg, Fh, rn int32
	var ks, Fi, g4, Fj, dc, kt, ro, Fk, rp, ku, Fl, Fm, Fn, Fo, Fp, rq int32
	var rr, rs, rt, Fq, Fr, Fs, g5, ru, Ft, Fu, Fv, Fw, Fx, rv, g6, Fy int32
	var rw, rx, al, ry, rz, Fz, rA, kv, FA, g7, FB, dd, kw, rB, FC, rC int32
	var kx, FD, FE, FF, FG, ky, FH, rD, rE, rF, FI, g8, rG, g9, FJ, rH int32
	var rI, am, rJ, rK, FK, rL, rM, e4, kz, FL, ha, FM, de, kA, rN, FN int32
	var rO, kB, FO, FP, FQ, FR, kC, FS, rP, kD, rQ, rR, rS, rT, rU, rV int32
	var rW, rX, kE, rY, rZ, r0, r1, r2, r3, r4, r5, r6, FT, r7, FU, r8 int32
	var FV, bM, FW, FX, e, ac, ad, R, ae, hb, kF, FY, FZ, F0, hc, F1 int32
	var F2, F3, r9, F4, F5, kG, F6, a2, sa, sb, F7, F8, F9, kH, Ga, Gb int32
	var Gc, sc, sd, kI, se, Gd, sf, sg, sh, si, sj, kJ, Ge, hd, Gf, sk int32
	var sl, sm, Gg, Gh, Gi, Gj, sn, so, Gk, Gl, sp, sq, Gm, Gn, Go, sr int32
	var ss, Gp, Gq, Gr, st, su, Gs, Gt, sv, sw, sx, sy, a3, df, dg, dh int32
	var di, sz, sA, kK, sB, Gu, sC, sD, kL, kM, kN, kO, aR, bN, bO, sE int32
	var sF, sG, kP, Gv, he, Gw, sH, sI, sJ, Gx, bj, bk, bl, sK, sL, sM int32
	var sN, sO, sP, sQ, sR, sS, sT, kQ, Gy, f, dZ, af, b, v, L, N int32
	var sU, d0, bP, kR, Gz, G, GA, bQ, bR, an, hf, av, GB, GC, a4, GD int32
	var sV, kS, e5, B, GE, kT, a5, GF, hg, hh, GG, sW, sX, sY, GH, sZ int32
	var e6, s0, s1, GI, GJ, kU, s2, s3, GK, GL, s4, GM, GN, e7, kV, GO int32
	var GP, s5, s6, kW, GQ, GR, GS, GT, GU, GV, GW, hi, GX, GY, GZ, G3 int32
	var G4, G5, kX, kY, kZ, G7, G8, bS, G9, Ha, Hb, Hc, hj, s7, s8, Hd int32
	var He, s9, Hf, k0, Hg, hk, Hh, dj, k1, ta, Hi, tb, k2, tc, Hj, Hk int32
	var Hl, Hm, Hn, bT, Ho, Hp, Hq, td, Hr, Hs, k3, Ht, a6, te, tf, Hu int32
	var Hv, e8, hl, Hw, Hx, Hy, Hz, HA, hm, tg, HB, th, ag, HC, HD, HE int32
	var HF, ti, tj, HG, tk, e9, HH, hn, ho, HI, dk, k4, tl, k5, tm, HJ int32
	var tn, k6, k7, HK, HL, HM, HN, HO, HP, HQ, to, k8, tp, k9, la, tq int32
	var tr, HR, HS, hp, ts, lb, lc, tt, ld, HT, dl, le, tu, HU, tv, lf int32
	var HV, HW, HX, HY, HZ, hq, tw, d1, tx, ty, hr, tz, tA, tB, tC, lg int32
	var tD, dm, dn, do, tE, tF, H0, H1, H2, tG, tH, fa, fb, fc, tI, H3 int32
	var H4, tJ, tK, hs, tL, lh, H5, ht, H6, dp, li, tM, H7, tN, lj, H8 int32
	var H9, Ia, Ib, Ic, a7, Id, tO, tP, Ie, If, lk, aa, A, Ig, Ih, Ii int32
	var Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, fd, Is, It, Iu, fe, ff, tQ int32
	var tR, ll, Iv, Iw, Ix, Iy, lm, Iz, hu, IA, dq, ln, tS, IB, tT, lo int32
	var tU, IC, ID, IE, IF, IG, tV, tW, fg, IH, hv, hw, II, dr, lp, tX int32
	var lq, tY, IJ, tZ, lr, ls, IK, IL, IM, IN, IO, IP, IQ, t0, lt, t1 int32
	var lu, lv, t2, t3, t4, hx, t5, t6, IR, IS, t7, lw, t8, t9, IT, ua int32
	var fh, ub, IU, IV, lx, IW, uc, aS, IX, IY, ud, ly, ue, IZ, lz, I0 int32
	var d2, hy, I1, aw, lA, hz, lB, uf, ug, uh, lC, I2, lD, ui, lE, uj int32
	var I3, uk, ul, um, lF, un, uo, lG, up, I4, lH, I5, d3, hA, I6, ax int32
	var lI, uq, I7, ur, lJ, lK, us, lL, ut, I8, uu, lM, uv, uw, lN, ux int32
	var I9, d4, Ja, C, Jb, Jc, lO, Jd, uy, Je, uz, lP, uA, uB, Jf, Jg int32
	var d5, Jh, D, Ji, Jj, lQ, Jk, uC, Jl, uD, lR, uE, uF, d6, Jm, ay int32
	var Jn, Jo, uG, Jp, uH, uI, uJ, Jq, Jr, hB, d7, Js, az, Jt, Ju, uK int32
	var Jv, uL, uM, uN, Jw, Jx, hC, Jy, ds, lS, uO, Jz, uP, lT, JA, JB int32
	var JC, JD, JE, JF, JG, uQ, uR, fi, JH, hD, hE, JI, dt, lU, uS, lV int32
	var uT, JJ, uU, lW, lX, JK, JL, JM, JN, JO, JP, JQ, uV, lY, uW, lZ int32
	var l4, uX, uY, uZ, hF, u0, u1, JR, JS, u2, l5, u3, u4, fj, u5, JT int32
	var JU, l6, JV, hG, JW, du, l7, u6, JX, u7, l8, JY, JZ, J0, J1, J2 int32
	var u8, u9, bU, dv, bV, J3, l9, J4, J5, O, va, ab, vb, vc, J6, ma int32
	var vd, ve, hH, vf, vg, vh, J7, J8, J9, Ka, vi, vj, Kb, vk, fk, Kc int32
	var hI, hJ, Kd, dw, mb, vl, mc, vm, Ke, vn, md, me, Kf, Kg, Kh, Ki int32
	var Kj, Kk, Kl, vo, mf, vp, mg, mh, vq, vr, vs, vt, vu, mi, mj, Km int32
	var dx, mk, vv, Kn, vw, ml, Ko, Kp, Kq, Kr, Ks, mm, hK, mn, vx, hL int32
	var vy, mo, vz, Kt, Ku, vA, vB, vC, mp, vD, vE, fl, fm, fn, vF, vG int32
	var vH, vI, vJ, Kv, bW, Kw, vK, hM, Kx, vL, vM, ao, vN, vO, vP, vQ int32
	var vR, Ky, vS, Kz, KA, hN, vT, hO, hP, vU, mq, KB, dy, mr, vV, KC int32
	var vW, ms, KD, KE, KF, KG, KH, hQ, vX, d8, vY, hR, vZ, v0, v1, fo int32
	var mt, KI, hS, KJ, dz, mu, v2, KK, v3, mv, KL, KM, KN, KO, mw, KP int32
	var v4, KQ, KR, mx, fp, fq, fr, v5, v6, v7, v8, v9, wa, wb, d9, ea int32
	var eb, KS, wc, KT, wd, we, fs, KU, hT, hU, KV, dA, my, wf, mz, wg int32
	var KW, wh, mA, mB, KX, KY, KZ, K0, K1, K2, K3, wi, mC, wj, mD, mE int32
	var wk, wl, wm, hV, wn, wo, K4, K5, wp, mF, wq, wr, bX, K6, K7, K8 int32
	var ws, K9, La, mG, Lb, a8, wt, wu, Lc, Ld, ft, hW, Le, Lf, Lg, Lh int32
	var Li, hX, wv, Lj, ww, ah, Lk, Ll, Lm, Ln, wx, wy, wz, wA, wB, wC int32
	var mH, wD, wE, Lo, wF, Lp, wG, wH, wI, wJ, wK, wL, W, X, Y, wM int32
	var wN, aA, aB, aC, wO, z, d, mI, bY, fu, mJ, hY, wP, Lq, wQ, mK int32
	var wR, Lr, fv, mL, Ls, mM, fw, ec, wS, wT, dB, hZ, bZ, Lt, mN, Lu int32
	var Lv, H, wU, ai, wV, S, aD, ed, mO, Lw, b0, b1, h0, Lx, mP, mQ int32
	var wW, wX, mR, mS, h1, fx, mT, wY, wZ, Ly, Lz, w0, w1, LA, LB, LC int32
	var w2, mU, ap, w3, w4, h2, LD, w5, mV, h3, mW, h4, h5, LE, dC, mX int32
	var w6, LF, w7, mY, LG, LH, LI, LJ, LK, w8, h6, w9, mZ, xa, xb, xc int32
	var fy, m0, LL, h7, LM, dD, m1, xd, LN, xe, m2, LO, LP, LQ, LR, m3 int32
	var LS, xf, m4, m5, xg, LT, b2, LU, b3, b4, b5, xh, xi, xj, xk, xl int32
	var h8, xm, xn, xo, xp, fz, fA, h9, LV, ia, LW, dE, m6, xq, LX, xr int32
	var m7, LY, LZ, L0, Ma, Mb, aT, xs, ib, ic, xt, xu, xv, xw, xx, xy int32
	var xz, xA, xB, fB, fC, fD, Mc, xC, Md, xD, Me, b6, Mf, Mg, Mh, xE int32
	var Mi, m8, fE, ee, xF, aE, b7, aF, m9, aq, I, Mj, Mk, Ml, na, nb int32
	var id, fF, nc, xG, xH, T, aG, ef, nd, Mm, xI, xJ, ar, xK, xL, ie int32
	var Mn, xM, ne, ig, nf, ih, ii, Mo, dF, ng, xN, Mp, xO, nh, Mq, Mr int32
	var Ms, Mt, Mu, xP, ij, xQ, ni, xR, xS, xT, fG, nj, Mv, ik, Mw, dG int32
	var nk, xU, Mx, xV, nl, My, Mz, MA, MB, nm, MC, xW, nn, no, MD, ME int32
	var b8, b9, il, MF, np, nq, xX, xY, eg, eh, ei, ej, ek, xZ, x0, x1 int32
	var x2, MG, MH, x3, x4, ca, cb, cc, x5, x6, x7, x8, im, in, x9, ya int32
	var yb, yc, fH, fI, nr, MI, io, MJ, dH, ns, yd, MK, ye, nt, ML, MM int32
	var MN, MO, MP, aU, yf, ip, yg, yh, yi, yj, yk, yl, ym, yn, yo, el int32
	var em, en, eo, ep, nu, yp, yq, nv, yr, ys, yt, yu, yv, yw, yx, MQ int32
	var fJ, fK, fL, fM, fN, MR, MS, MT, MU, MV, nw, yy, MW, MX, iq, fO int32
	var fP, fQ, ir, MY, nx, yz, MZ, ny, fR, eq, yA, aH, cd, aI, nz, as int32
	var J, M0, M1, M2, nA, nB, is, fS, nC, yB, yC, U, aJ, er, nD, M3 int32
	var yD, yE, at, yF, yG, it, M4, yH, nE, iu, nF, iv, iw, M5, dI, nG int32
	var yI, M6, yJ, nH, M7, M8, M9, Na, Nb, yK, ix, yL, nI, yM, yN, yO int32
	var fT, nJ, Nc, iy, Nd, dJ, nK, yP, Ne, yQ, nL, Nf, Ng, Nh, Ni, nM int32
	var Nj, yR, nN, nO, Nk, Nl, ce, cf, iz, Nm, nP, nQ, yS, yT, es, et int32
	var eu, ev, ew, yU, yV, yW, yX, Nn, No, yY, yZ, cg, ch, ci, y0, y1 int32
	var y2, y3, iA, iB, y4, y5, y6, y7, fU, fV, nR, Np, iC, Nq, dK, nS int32
	var y8, Nr, y9, nT, Ns, Nt, Nu, Nv, Nw, aV, za, iD, zb, zc, zd, ze int32
	var zf, zg, zh, zi, zj, iE, iF, iG, iH, iI, Nx, ex, ey, ez, eA, eB int32
	var nU, zk, zl, nV, zm, zn, zo, zp, zq, zr, zs, Ny, fW, fX, fY, fZ int32
	var f0, Nz, eC, eD, eE, eF, eG, zt, zu, zv, zw, nW, zx, zy, nX, zz int32
	var zA, zB, zC, zD, zE, zF, NA, f1, f2, f3, f4, f5, NB, iJ, nY, nZ int32
	var n0, n1, NC, ND, NE, zG, zH, zI, zJ, zK, n2, NF, iK, NG, zL, zM int32
	var zN, NH, zO, NI, NJ, zP, NK, NL, NM, NN, NO, zQ, NP, NQ, n3, zR int32
	var zS, iL, zT, zU, zV, zW, zX, zY, zZ, NR, n4, a9, iM, f6, iN, z0 int32
	var n5, z1, iO, n6, f7, z2, z3, z4, NS, cj, NT, bm, z5, z6, z7, n7 int32
	var NU, iP, NV, z8, z9, Aa, NW, aW, NX, n8, Ab, Ac, iQ, Ad, Ae, Af int32
	var Ag, V, NY, n9, Ah int32
	var NZ, Ai, Aj, Ak, Al, Am, N0, f8, f9, g, h, i, j, k, l, n int64
	var bn, ck, bo, iR, An, bp, cl, Ao, bq, cm, ba, br, iS, cn, iT, Ap int64
	var bs, co, Aq, bt, cp, bb, cq, bu, cr, bv, cs, bc, ct, bw, cu, bx int64
	var cv, bd, cw, N1, N2, N3, N4, N5, N6, ga, gb, o, p, q, r, s int64
	var t, u, by, cx, bz, iU, Ar, bA, cy, As, bB, cz, be, bC, iV, cA int64
	var iW, At, bD, cB, Au, bE, cC, bf, cD, bF, cE, bG, cF, bg, cG, bH int64
	var cH, bI, cI, bh, cJ, N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh int64
	var Oi, Oj, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, Av, Aw, Ax, Ay, Ot int64
	var Ou, Ov, Ow, Ox, Az, AA, AB, AC, Oy, Oz, OA, OB, OC, OD, OE, OF int64
	var OG, OH, OI, OJ, OK, OL, OM, AD, ON, OO, OP, OQ, OR, OS, OT, OU int64
	var OV, OW, OX, OY, OZ, O0, O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa int64
	var Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq int64
	var Pr, Ps, Pt, Pu, Pv, Pw, Px, Py, Pz, PA, PB, PC, PD, PE, PF, PG int64
	var PH, PI, PJ, PK, PL, PM, PN, PO, PP, PQ, PR, PS, PT, PU, PV, PW int64
	var PX, PY, PZ, P0, AE, P1, P2, P3, P4, P5, P6, P7, P8, P9, AF, AG int64
	var AH, AI, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, Qn int64
	var Qo, Qp, Qq, AJ, AK, AL, AM, Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz int64
	var QA, QB, QC, QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM, AN, QN, AO int64
	var AP, AQ, AR, QO, QP, QQ, QR, QS, AS, AT, AU, AV, QT, QU, QV, QW int64
	var AW, AX, AY, AZ, QX, QY, QZ, Q0, Q1, Q2, Q3, Q4, Q5, Q6, Q7, Q8 int64
	var Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, Rn, Ro int64
	var Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, Rz, RA, RB, RC, RD, RE int64
	var A0, A1, A2, A3, RF, RG, RH, RI, A4, RJ, RK, RL, RM, A5, A6, A7 int64
	var A8, RN, RO, RP, RQ, RR, RS, RT, RU, RV, RW, RX, RY, RZ, R0, R1 int64
	var R2, R3, R4, R5, R6, R7, R8, R9, Sa, Sb, Sc, Sd, Se, Sf, Sg, Sh int64
	var Si, Sj, Sk, Sl, Sm, Sn, So, Sp, Sq, Sr, Ss, St, Su, Sv, Sw, Sx int64
	var Sy, Sz, SA, SB, SC, SD, SE, SF, SG, SH, SI, SJ, SK, SL, SM, SN int64
	var SO, SP, SQ, SR, SS, ST, SU, SV, SW, SX, SY, SZ, S0, S1, S2, S3 int64
	var S4, S5, S6, S7, S8, S9, Ta, A9, Ba, Bb, Bc, Tb, Tc, Td, Te, Tf int64
	var Tg, Th, Ti, Tj, Tk, Bd, Be, Bf, Bg, Tl, Tm, Tn, To, Tp, Tq, Tr int64
	var Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz, Bh, Bi, Bj, Bk, TA, TB, TC, TD int64
	var TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP, TQ, TR, TS, TT int64
	var TU, TV, TW, TX, TY, TZ, T1, T2, T3, T4, T5, T6, T7, T8, T9, Ua int64
	var Bl, Ub, Uc, Ud, Ue, Bm, Bn, Bo, Bp, Uf, Ug, Uh, Ui, Uj, Uk, Ul int64
	var Um, Un, Uo, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, UA, UB int64
	var UC, UD, UE, UF, UG, UH, UI, UJ, UK, UL, UM, UN, UO, UP, UQ, UR int64
	var US, UT, UU, UV, UW, UX, UY, UZ, U0, U1, U2, U3, U4, U5, U6, U7 int64
	var U8, U9, Va, Vb, Vc, Vd, Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, Vm, Vn int64
	var Vo, Vp, Vq, Vr, Vs, Vt, Vu, Vv, Vw, Vx, Vy, Vz, VA, VB, VC, VD int64
	var VE, VF, VG, VH, VI, VJ, VK, VL, VM, VN, VO, VP, VQ, VR, VS, VT int64
	var VU, VV, VW, VX, VY, VZ, V0, V1, V2, V3, V4, V5, V6, V7, V8, V9 int64
	var Wa, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp int64
	var Wq, Wr, Ws, Bq, Br, Bs, Bt, Wt, Wu, Wv, Ww, Bu, Bv, Bw, Bx, Wx int64
	var Wy, Wz, WA, WB, WC int64
	_, _, _ = Cg, Fd, GH
	aK = 0
	By = m.G0
	c = By - 768
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(aK)
	Fn1953(m, c, l2)
	a = m.M
	Bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if Bz == -1 {
		goto c7
	}
	oa = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(oa)+uint32(_consts[79]))))
	if BA != 3 {
		goto c8
	}
	oc = oa + 508900
c9:
	od = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(oc)))
	if od == oe {
		goto aw
	}
	BF = m.Env.PyType_IsSubtype(m, od, oe)
	a = m.M
	if BF != 0 {
		goto aw
	}
	of = m.G1
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(of)+uint32(_consts[79]))))
	if BG != 3 {
		goto da
	}
	oh = of + 508900
db:
	ge = *(*int32)(unsafe.Add(a, uint32(oh)))
	eH = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < eH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = eH + 1
	if eH == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = eH
	if eH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
R:
	aL = m.Env.Malloc(m, int32(72))
	a = m.M
	if aL == 0 {
		goto dc
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oi {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oi + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bJ
	oj = -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = oj
	NZ = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = NZ
	eI = m.G1
	Ai = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = Aj
	Ak = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(aL)+32)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(aL)+40)) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(aL)+48)) = Am
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = Am
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = Al
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = Ak
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = Aj
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = Ai
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = oj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	n9 = c
de:
	Fn1259(m, n9)
	a = m.M
	Ah = n9
df:
	m.G0 = Ah + 768
	return
b:
	NY = *(*int32)(unsafe.Add(a, uint32(V)))
	if NY == -1 {
		Ah = V
		goto df
	}
	n9 = V
	goto de
ax:
	m.Env.X_Py_Dealloc(m, Ag)
	a = m.M
	V = Af
	goto b
C:
	NX = *(*int32)(unsafe.Add(a, uint32(aW)+40))
	if uint32(NX) < 2 {
		V = aW
		goto b
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	Ab = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < Ab {
		goto ay
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = Ac
	if Ac != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
ay:
	iQ = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	if iQ == 0 {
		V = aW
		goto b
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < Ad {
		V = aW
		goto b
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = Ae
	if Ae != 0 {
		V = aW
		goto b
	}
	Af = aW
	Ag = iQ
	goto ax
s:
	z5 = *(*int32)(unsafe.Add(a, uint32(bm)+60))
	z6 = *(*int32)(unsafe.Add(a, uint32(bm)+64))
	if z6 == 0 {
		goto dg
	}
	z7 = z6
	n7 = z5
dh:
	NU = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(n7)))
	NV = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[6])))
	if 0 < NV {
		goto di
	}
	Fn224(m, iP)
	a = m.M
S:
	Aa = z7 + -1
	if Aa != 0 {
		z7 = Aa
		n7 = n7 + 4
		goto dh
	}
dg:
	NW = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	if NW == 0 {
		aW = bm
		goto C
	}
	m.Env.Free(m, z5)
	a = m.M
	aW = bm
	goto C
az:
	sQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if sQ == 0 {
		z = l0
		d = c
		mI = aK
		bY = dN
		fu = gj
		mJ = aK
		hY = aK
		goto aA
	}
	sR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sS = 1
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	kQ = 4
	Gy = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = l0
	dZ = l1
	af = l3
	b = c
	v = sR
	L = c + 632
	N = aK
	sU = c + 324
	d0 = sT
	bP = dN
	kR = gi
	Gz = gj
	G = aK
	GA = sR + sQ*76
	bQ = c + 700
	bR = c + 276
	an = c + 696
	hf = c + 624
	av = c + 744
	GB = c + 512
	GC = c + 504
	a4 = c + 264 | kQ
	GD = c + 40 | kQ
	sV = c + 420
	kS = Gy
	e5 = c + 616 | kQ
	B = aK
	GE = c + 492
	kT = base.B2i32(uint32(sS) < uint32(gi)) & sT
	a5 = c + 412
	GF = gi & sS
	hg = c + 692
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b + 40
	hh = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(hh) < 2 {
		sW = hh
		goto dk
	}
	GG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sW = GG
dk:
	sX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = sX
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = sX
	sY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = sY
	GH = base.B2i32(uint32(kR) < 2)
	if uint32(kR) < 2 {
		goto dl
	}
	sZ = v
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = sZ
	e6 = v + 32
	if sW != 0 {
		goto dn
	}
	s0 = e6
do:
	if GF != 0 {
		goto dp
	}
	s1 = s0
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = s1
	if uint32(kR) < 2 {
		goto T
	}
	if 1 < uint32(hh) {
		goto dr
	}
	kU = v + 4
	s2 = hh
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kU + s2*24
	Fn2072(m, b+688, b+472, GC)
	a = m.M
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if s3 == -2 {
		goto dt
	}
	Q6 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q7
	Q8 = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q8
	GK = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = GK
	tP = s3
du:
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+696))
	If = *(*int32)(unsafe.Add(a, uint32(b)+692))
	lk = tP
	aa = If
	A = Ie
dv:
	if lk == -1 {
		goto dw
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Ig
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = So
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = Sp
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(f))) = lk
j:
	wI = b
	wJ = 1
	wK = bP
dx:
	wL = 1
	n4 = wL
	a9 = wI
	iM = wL
	f6 = wJ
	iN = wK
aB:
	if n4 == 0 {
		goto dy
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(a9)+200))
	if z0 != 0 {
		goto dz
	}
dy:
	Fn1266(m, a9+68)
	a = m.M
	if iM != 0 {
		iO = a9
		n6 = f6
		f7 = iN
		goto U
	}
dA:
	if f6 != 0 {
		bm = a9
		goto s
	}
	aW = a9
	goto C
aC:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.Env.X_Py_Dealloc(m, sP)
	a = m.M
	V = sO
	goto b
m:
	if bk == 0 {
		goto V
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < sK {
		goto V
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = sL
	if sL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
V:
	if bl == 0 {
		V = bj
		goto b
	}
	sM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < sM {
		V = bj
		goto b
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = sN
	if sN != 0 {
		V = bj
		goto b
	}
	sO = bj
	sP = bl
	goto aD
k:
	sE = *(*int32)(unsafe.Add(a, uint32(aR)+344))
	sF = *(*int32)(unsafe.Add(a, uint32(aR)+348))
	if sF == 0 {
		goto dB
	}
	sG = sF
	kP = sE
dC:
	Gv = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(kP)))
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[6])))
	if 0 < Gw {
		goto dD
	}
	Fn224(m, he)
	a = m.M
W:
	sJ = sG + -1
	if sJ != 0 {
		sG = sJ
		kP = kP + 4
		goto dC
	}
dB:
	Gx = *(*int32)(unsafe.Add(a, uint32(aR)+340))
	if Gx == 0 {
		bj = aR
		bk = bN
		bl = bO
		goto m
	}
	m.Env.Free(m, sE)
	a = m.M
	bj = aR
	bk = bN
	bl = bO
	goto m
X:
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
	aR = kL
	bN = kM
	bO = kN
	goto k
l:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = aQ
	if w == 0 {
		e = c
		ac = y
		ad = w
		R = aQ
		ae = E
		goto t
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	E5 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(g1) <= uint32(E5) {
		e = c
		ac = y
		ad = w
		R = aQ
		ae = E
		goto t
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < q6 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = q6 + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = g1
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = g1
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = w
	E6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if g1 != E6 {
		goto aE
	}
	q7 = c + 676
	dY = c + 704
	q8 = c + 324
	if oT == 255 {
		goto dG
	}
	q9 = oT
dH:
	ra = w
dI:
	E7 = *(*int32)(unsafe.Add(a, uint32(c)+500))
	if E7 != -1 {
		goto dJ
	}
	rb = m.G1
	E8 = m.G0
	bL = E8 - 32
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = rb + 50028
	E9 = 1
	*(*uint16)(unsafe.Add(a, uint32(bL)+28)) = uint16(E9)
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = rb + 495412
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = bL + 12
	Fn2771(m, bL+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ko = *(*int32)(unsafe.Add(a, uint32(aj)+204))
	if ko == 0 {
		goto aF
	}
	q3 = ko << 3
	if q3+ko == -17 {
		goto aF
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(aj)+200))
	m.Env.Free(m, E4-q3+-8)
	a = m.M
aF:
	Fn1266(m, aj+520)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < q4 {
		aR = aj
		bN = aZ
		bO = a0
		goto k
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = q5
	if q5 == 0 {
		kL = aj
		kM = aZ
		kN = a0
		kO = a1
		goto X
	}
	aR = aj
	bN = aZ
	bO = a0
	goto k
Y:
	if y == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(c6) <= uint32(bi) {
		goto l
	}
	gO = eL + 72
	jU = gl
dK:
	if jU != 0 {
		goto dL
	}
	qr = y + 16
	if bi == 0 {
		qs = qr
		jV = 1
		goto dM
	}
	qs = qr + bi<<2
	jV = bi + 1
dM:
	jW = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < qt {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(jW))) = qt + 1
dN:
	gP = m.Env.Malloc(m, int32(48))
	a = m.M
	if gP == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = 2
	*(*int64)(unsafe.Add(a, uint32(gP)+8)) = base.I64_extend_i32_u(bi)
	aY = c + 696
	eZ = m.G1
	PF = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(aY))) = PF
	PG = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(aY)+24)) = PI
	PJ = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(aY)+32)) = PJ
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Ek = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if gQ != Ek {
		goto aG
	}
	gR = c + 520
	El = m.G0
	c7 = El - 16
	m.G0 = c7
	jX = 4
	qu = *(*int32)(unsafe.Add(a, uint32(gR)))
	Em = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	qv = qu << 1
	if uint32(jX) < uint32(qv) {
		goto dO
	}
	jY = jX
dP:
	Fn259(m, c7+jX, qu, Em, jY, 8, 72)
	a = m.M
	En = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if En != 1 {
		goto dQ
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	Ep = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	Fn257(m, Eo, Ep)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qp
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = qq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	PC = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = PC
	PD = *(*int64)(unsafe.Add(a, uint32(c)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = PD
	PE = *(*int64)(unsafe.Add(a, uint32(c)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = PE
	Ej = *(*int32)(unsafe.Add(a, uint32(c)+608))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Ej
	aj = c
	aZ = y
	a0 = w
	a1 = E
	goto g
dR:
	Pz = *(*int64)(unsafe.Add(a, uint32(c)+268))
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = Pz
	PA = *(*int64)(unsafe.Add(a, uint32(c)+276))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(c)+284))
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = PB
	Eh = *(*int32)(unsafe.Add(a, uint32(c)+292))
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = Eh
	Ei = *(*int32)(unsafe.Add(a, uint32(c)+264))
	qp = Ei
	qq = cP
	goto aH
dS:
	qo = m.G1
	Fn217(m, qo+211140, 81, qo+492928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	Eg = m.G1
	Fn225(m, c+696, Eg+40603, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	Ef = m.G1
	Fn225(m, c+696, Ef+40603, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qn = m.G1
	Fn217(m, qn+201954, 35, qn+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	Fn194(m, 4, gg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Ee = m.G1
	Fn167(m, Ee+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	goto az
dY:
	Fn194(m, 4, eJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = oG
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = oF
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = oE
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == oG {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = 34359738368
	B1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[90])))
	if oH != 0 {
		i3 = oH
		goto d0
	}
	B2 = Fn267(m)
	a = m.M
	i3 = B2
d0:
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(i3)))
	oI = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[91])))
	if oI != 0 {
		cL = oI
		goto d1
	}
	B6 = Fn268(m)
	a = m.M
	cL = B6
d1:
	B7 = *(*int32)(unsafe.Add(a, uint32(B4)+12))
	B8 = m.T0[B7].(func(*base.Module, int32) int32)(m, B5)
	a = m.M
	oJ = 8
	ga = *(*int64)(unsafe.Add(a, uint32(cL+oJ)))
	gb = ga ^ base.I64_extend_i32_u(B8)
	o = 56
	p = 65280
	q = 40
	r = 16711680
	s = 24
	t = 4278190080
	u = 8
	by = -6364136223846793006
	cx = (gb<<(uint(o)%64) | gb&p<<(uint(q)%64) | (gb&r<<(uint(s)%64) | gb&t<<(uint(u)%64)) | (int64(uint64(ga)>>(uint(u)%64))&t | int64(uint64(ga)>>(uint(s)%64))&r | (int64(uint64(ga)>>(uint(q)%64))&p | int64(uint64(ga)>>(uint(o)%64))))) * by
	bz = 3278503208170049880
	iU = cx<<(uint(o)%64) | cx&p<<(uint(q)%64) | (cx&r<<(uint(s)%64) | cx&t<<(uint(u)%64)) | (int64(uint64(cx)>>(uint(u)%64))&t | int64(uint64(cx)>>(uint(s)%64))&r | (int64(uint64(cx)>>(uint(q)%64))&p | int64(uint64(cx)>>(uint(o)%64)))) ^ gb*bz
	Ar = *(*int64)(unsafe.Add(a, uint32(cL)+56))
	bA = iU ^ Ar
	cy = (bA<<(uint(o)%64) | bA&p<<(uint(q)%64) | (bA&r<<(uint(s)%64) | bA&t<<(uint(u)%64)) | (int64(uint64(bA)>>(uint(u)%64))&t | int64(uint64(bA)>>(uint(s)%64))&r | (int64(uint64(bA)>>(uint(q)%64))&p | int64(uint64(bA)>>(uint(o)%64))))) * by
	As = *(*int64)(unsafe.Add(a, uint32(cL)+32))
	bB = bA*bz ^ (cy<<(uint(o)%64) | cy&p<<(uint(q)%64) | (cy&r<<(uint(s)%64) | cy&t<<(uint(u)%64)) | (int64(uint64(cy)>>(uint(u)%64))&t | int64(uint64(cy)>>(uint(s)%64))&r | (int64(uint64(cy)>>(uint(q)%64))&p | int64(uint64(cy)>>(uint(o)%64))))) ^ As
	cz = (bB<<(uint(o)%64) | bB&p<<(uint(q)%64) | (bB&r<<(uint(s)%64) | bB&t<<(uint(u)%64)) | (int64(uint64(bB)>>(uint(u)%64))&t | int64(uint64(bB)>>(uint(s)%64))&r | (int64(uint64(bB)>>(uint(q)%64))&p | int64(uint64(bB)>>(uint(o)%64))))) * by
	be = cz<<(uint(o)%64) | cz&p<<(uint(q)%64) | (cz&r<<(uint(s)%64) | cz&t<<(uint(u)%64)) | (int64(uint64(cz)>>(uint(u)%64))&t | int64(uint64(cz)>>(uint(s)%64))&r | (int64(uint64(cz)>>(uint(q)%64))&p | int64(uint64(cz)>>(uint(o)%64)))) ^ bB*bz
	bC = *(*int64)(unsafe.Add(a, uint32(cL)))
	iV = bC ^ -1
	cA = (be<<(uint(o)%64) | be&p<<(uint(q)%64) | (be&r<<(uint(s)%64) | be&t<<(uint(u)%64)) | (int64(uint64(be)>>(uint(u)%64))&t | int64(uint64(be)>>(uint(s)%64))&r | (int64(uint64(be)>>(uint(q)%64))&p | int64(uint64(be)>>(uint(o)%64))))) * iV
	iW = bC<<(uint(o)%64) | bC&p<<(uint(q)%64) | (bC&r<<(uint(s)%64) | bC&t<<(uint(u)%64)) | (int64(uint64(bC)>>(uint(u)%64))&t | int64(uint64(bC)>>(uint(s)%64))&r | (int64(uint64(bC)>>(uint(q)%64))&p | int64(uint64(bC)>>(uint(o)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = base.I64_rotl(cA<<(uint(o)%64)|cA&p<<(uint(q)%64)|(cA&r<<(uint(s)%64)|cA&t<<(uint(u)%64))|(int64(uint64(cA)>>(uint(u)%64))&t|int64(uint64(cA)>>(uint(s)%64))&r|(int64(uint64(cA)>>(uint(q)%64))&p|int64(uint64(cA)>>(uint(o)%64))))^be*iW, be)
	At = *(*int64)(unsafe.Add(a, uint32(cL)+48))
	bD = iU ^ At
	cB = (bD<<(uint(o)%64) | bD&p<<(uint(q)%64) | (bD&r<<(uint(s)%64) | bD&t<<(uint(u)%64)) | (int64(uint64(bD)>>(uint(u)%64))&t | int64(uint64(bD)>>(uint(s)%64))&r | (int64(uint64(bD)>>(uint(q)%64))&p | int64(uint64(bD)>>(uint(o)%64))))) * by
	Au = *(*int64)(unsafe.Add(a, uint32(cL)+40))
	bE = bD*bz ^ (cB<<(uint(o)%64) | cB&p<<(uint(q)%64) | (cB&r<<(uint(s)%64) | cB&t<<(uint(u)%64)) | (int64(uint64(cB)>>(uint(u)%64))&t | int64(uint64(cB)>>(uint(s)%64))&r | (int64(uint64(cB)>>(uint(q)%64))&p | int64(uint64(cB)>>(uint(o)%64))))) ^ Au
	cC = (bE<<(uint(o)%64) | bE&p<<(uint(q)%64) | (bE&r<<(uint(s)%64) | bE&t<<(uint(u)%64)) | (int64(uint64(bE)>>(uint(u)%64))&t | int64(uint64(bE)>>(uint(s)%64))&r | (int64(uint64(bE)>>(uint(q)%64))&p | int64(uint64(bE)>>(uint(o)%64))))) * by
	bf = cC<<(uint(o)%64) | cC&p<<(uint(q)%64) | (cC&r<<(uint(s)%64) | cC&t<<(uint(u)%64)) | (int64(uint64(cC)>>(uint(u)%64))&t | int64(uint64(cC)>>(uint(s)%64))&r | (int64(uint64(cC)>>(uint(q)%64))&p | int64(uint64(cC)>>(uint(o)%64)))) ^ bE*bz
	cD = (bf<<(uint(o)%64) | bf&p<<(uint(q)%64) | (bf&r<<(uint(s)%64) | bf&t<<(uint(u)%64)) | (int64(uint64(bf)>>(uint(u)%64))&t | int64(uint64(bf)>>(uint(s)%64))&r | (int64(uint64(bf)>>(uint(q)%64))&p | int64(uint64(bf)>>(uint(o)%64))))) * iV
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = base.I64_rotl(cD<<(uint(o)%64)|cD&p<<(uint(q)%64)|(cD&r<<(uint(s)%64)|cD&t<<(uint(u)%64))|(int64(uint64(cD)>>(uint(u)%64))&t|int64(uint64(cD)>>(uint(s)%64))&r|(int64(uint64(cD)>>(uint(q)%64))&p|int64(uint64(cD)>>(uint(o)%64))))^bf*iW, bf)
	bF = iU ^ Au
	cE = (bF<<(uint(o)%64) | bF&p<<(uint(q)%64) | (bF&r<<(uint(s)%64) | bF&t<<(uint(u)%64)) | (int64(uint64(bF)>>(uint(u)%64))&t | int64(uint64(bF)>>(uint(s)%64))&r | (int64(uint64(bF)>>(uint(q)%64))&p | int64(uint64(bF)>>(uint(o)%64))))) * by
	bG = Ar ^ (bF*bz ^ (cE<<(uint(o)%64) | cE&p<<(uint(q)%64) | (cE&r<<(uint(s)%64) | cE&t<<(uint(u)%64)) | (int64(uint64(cE)>>(uint(u)%64))&t | int64(uint64(cE)>>(uint(s)%64))&r | (int64(uint64(cE)>>(uint(q)%64))&p | int64(uint64(cE)>>(uint(o)%64))))))
	cF = (bG<<(uint(o)%64) | bG&p<<(uint(q)%64) | (bG&r<<(uint(s)%64) | bG&t<<(uint(u)%64)) | (int64(uint64(bG)>>(uint(u)%64))&t | int64(uint64(bG)>>(uint(s)%64))&r | (int64(uint64(bG)>>(uint(q)%64))&p | int64(uint64(bG)>>(uint(o)%64))))) * by
	bg = cF<<(uint(o)%64) | cF&p<<(uint(q)%64) | (cF&r<<(uint(s)%64) | cF&t<<(uint(u)%64)) | (int64(uint64(cF)>>(uint(u)%64))&t | int64(uint64(cF)>>(uint(s)%64))&r | (int64(uint64(cF)>>(uint(q)%64))&p | int64(uint64(cF)>>(uint(o)%64)))) ^ bG*bz
	cG = (bg<<(uint(o)%64) | bg&p<<(uint(q)%64) | (bg&r<<(uint(s)%64) | bg&t<<(uint(u)%64)) | (int64(uint64(bg)>>(uint(u)%64))&t | int64(uint64(bg)>>(uint(s)%64))&r | (int64(uint64(bg)>>(uint(q)%64))&p | int64(uint64(bg)>>(uint(o)%64))))) * iV
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = base.I64_rotl(cG<<(uint(o)%64)|cG&p<<(uint(q)%64)|(cG&r<<(uint(s)%64)|cG&t<<(uint(u)%64))|(int64(uint64(cG)>>(uint(u)%64))&t|int64(uint64(cG)>>(uint(s)%64))&r|(int64(uint64(cG)>>(uint(q)%64))&p|int64(uint64(cG)>>(uint(o)%64))))^bg*iW, bg)
	bH = iU ^ As
	cH = (bH<<(uint(o)%64) | bH&p<<(uint(q)%64) | (bH&r<<(uint(s)%64) | bH&t<<(uint(u)%64)) | (int64(uint64(bH)>>(uint(u)%64))&t | int64(uint64(bH)>>(uint(s)%64))&r | (int64(uint64(bH)>>(uint(q)%64))&p | int64(uint64(bH)>>(uint(o)%64))))) * by
	bI = At ^ (bH*bz ^ (cH<<(uint(o)%64) | cH&p<<(uint(q)%64) | (cH&r<<(uint(s)%64) | cH&t<<(uint(u)%64)) | (int64(uint64(cH)>>(uint(u)%64))&t | int64(uint64(cH)>>(uint(s)%64))&r | (int64(uint64(cH)>>(uint(q)%64))&p | int64(uint64(cH)>>(uint(o)%64))))))
	cI = (bI<<(uint(o)%64) | bI&p<<(uint(q)%64) | (bI&r<<(uint(s)%64) | bI&t<<(uint(u)%64)) | (int64(uint64(bI)>>(uint(u)%64))&t | int64(uint64(bI)>>(uint(s)%64))&r | (int64(uint64(bI)>>(uint(q)%64))&p | int64(uint64(bI)>>(uint(o)%64))))) * by
	bh = cI<<(uint(o)%64) | cI&p<<(uint(q)%64) | (cI&r<<(uint(s)%64) | cI&t<<(uint(u)%64)) | (int64(uint64(cI)>>(uint(u)%64))&t | int64(uint64(cI)>>(uint(s)%64))&r | (int64(uint64(cI)>>(uint(q)%64))&p | int64(uint64(cI)>>(uint(o)%64)))) ^ bI*bz
	cJ = (bh<<(uint(o)%64) | bh&p<<(uint(q)%64) | (bh&r<<(uint(s)%64) | bh&t<<(uint(u)%64)) | (int64(uint64(bh)>>(uint(u)%64))&t | int64(uint64(bh)>>(uint(s)%64))&r | (int64(uint64(bh)>>(uint(q)%64))&p | int64(uint64(bh)>>(uint(o)%64))))) * iV
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = base.I64_rotl(cJ<<(uint(o)%64)|cJ&p<<(uint(q)%64)|(cJ&r<<(uint(s)%64)|cJ&t<<(uint(u)%64))|(int64(uint64(cJ)>>(uint(u)%64))&t|int64(uint64(cJ)>>(uint(s)%64))&r|(int64(uint64(cJ)>>(uint(q)%64))&p|int64(uint64(cJ)>>(uint(o)%64))))^bh*iW, bh)
	Fn293(m, c+688, oJ, i2)
	a = m.M
	N7 = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = N7
	N8 = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = N9
	Oa = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = Oc
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if oK == 2 {
		goto d2
	}
	i4 = oK
d3:
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if oL == 2 {
		goto d4
	}
	i5 = oL
d5:
	if i5&3 == 2 {
		goto aK
	}
	oM = 1
	if i5&oM != 0 {
		goto aK
	}
	if i4&1 != 0 {
		eK = oM
		goto aL
	}
	gk = m.Env.Malloc(m, int32(8))
	a = m.M
	if gk == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = 73
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(i6)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = gk
	oN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = oN
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i6)
	*(*int32)(unsafe.Add(a, uint32(l0))) = oN
	oO = m.G1
	*(*int32)(unsafe.Add(a, uint32(gk))) = oO + 52914
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = oO + 493488
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if i7 == i6 {
		goto aM
	}
	oP = i7 << 3
	if oP+i7 == -17 {
		goto aM
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.Env.Free(m, Cb-oP+-8)
	a = m.M
aM:
	Fn1266(m, c+520)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oQ {
		aR = c
		bN = y
		bO = w
		goto k
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oR
	if oR == 0 {
		kL = c
		kM = y
		kN = w
		kO = E
		goto X
	}
	aR = c
	bN = y
	bO = w
	goto k
d7:
	oD = m.Env.Malloc(m, eJ)
	a = m.M
	if oD == 0 {
		goto dY
	}
	oE = bi
	oF = oD
	goto aJ
c7:
	BN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = BN
	N0 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = N0
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(iY) {
		goto D
	}
	gg = iY << 2
	if 2147483645 <= uint32(gg) {
		goto D
	}
	if gg != 0 {
		goto d8
	}
	on = 0
	oo = 4
d9:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = op
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = oo
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = on
	dN = m.Env.PyDict_New(m)
	a = m.M
	if dN == op {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 34359738368
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if oq == 2 {
		goto ea
	}
	iZ = oq
eb:
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if or == 2 {
		goto ec
	}
	i0 = or
ed:
	if i0&3 == 2 {
		goto aN
	}
	os = 1
	if i0&os != 0 {
		goto aN
	}
	if iZ&1 != 0 {
		gi = os
		goto aO
	}
	gh = m.Env.Malloc(m, int32(8))
	a = m.M
	if gh == 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = 73
	ot = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ot)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = gh
	ou = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ou
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ot)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ou
	ov = m.G1
	*(*int32)(unsafe.Add(a, uint32(gh))) = ov + 52914
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ov + 493488
	Fn1266(m, c+68)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ow {
		bm = c
		goto s
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ox
	if ox != 0 {
		bm = c
		goto s
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	bm = c
	goto s
c8:
	BB = m.G0
	ob = 16
	dL = BB - ob
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = 0
	gc = m.G1
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = gc + 511288
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = gc + 508844
	BC = m.G2
	Fn196(m, c+688, gc+508860, BC+1, gc+40603, 10, dL+4)
	a = m.M
	m.G0 = dL + ob
	BD = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if BD != 0 {
		goto dT
	}
	BE = *(*int32)(unsafe.Add(a, uint32(c)+692))
	oc = BE
	goto c9
aw:
	iX = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < ok {
		y = iX
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = ok + 1
	BL = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	y = BL
ee:
	gf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if gf != 0 {
		goto ef
	}
	w = 0
aP:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(bi) {
		goto D
	}
	eJ = bi << 2
	if 2147483645 <= uint32(eJ) {
		goto D
	}
	if eJ != 0 {
		goto d7
	}
	oE = 0
	oF = 4
	goto aJ
da:
	BH = m.G0
	og = 16
	dM = BH - og
	m.G0 = dM
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = 0
	gd = m.G1
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = gd + 511288
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = gd + 508844
	BI = m.G2
	Fn196(m, c+688, gd+508860, BI+1, gd+40603, 10, dM+4)
	a = m.M
	m.G0 = dM + og
	BJ = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if BJ != 0 {
		goto dU
	}
	BK = *(*int32)(unsafe.Add(a, uint32(c)+692))
	oh = BK
	goto db
ef:
	ol = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < ol {
		w = gf
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = ol + 1
	BM = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	w = BM
	goto aP
d8:
	om = m.Env.Malloc(m, gg)
	a = m.M
	if om == 0 {
		goto dV
	}
	on = iY
	oo = om
	goto d9
ea:
	iZ = BO
	goto eb
aO:
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if oz == 255 {
		goto eg
	}
	gj = oz
eh:
	if gj&255 == 2 {
		goto aI
	}
	BR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if BR == 2 {
		goto aI
	}
	BS = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	oA = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[90])))
	if oA != 0 {
		i1 = oA
		goto ei
	}
	BU = Fn267(m)
	a = m.M
	i1 = BU
ei:
	BV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	BX = *(*int32)(unsafe.Add(a, uint32(i1)))
	oB = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[91])))
	if oB != 0 {
		cK = oB
		goto ej
	}
	BY = Fn268(m)
	a = m.M
	cK = BY
ej:
	BZ = *(*int32)(unsafe.Add(a, uint32(BW)+12))
	B0 = m.T0[BZ].(func(*base.Module, int32) int32)(m, BX)
	a = m.M
	oC = 8
	f8 = *(*int64)(unsafe.Add(a, uint32(cK+oC)))
	f9 = f8 ^ base.I64_extend_i32_u(B0)
	g = 56
	h = 65280
	i = 40
	j = 16711680
	k = 24
	l = 4278190080
	n = 8
	bn = -6364136223846793006
	ck = (f9<<(uint(g)%64) | f9&h<<(uint(i)%64) | (f9&j<<(uint(k)%64) | f9&l<<(uint(n)%64)) | (int64(uint64(f8)>>(uint(n)%64))&l | int64(uint64(f8)>>(uint(k)%64))&j | (int64(uint64(f8)>>(uint(i)%64))&h | int64(uint64(f8)>>(uint(g)%64))))) * bn
	bo = 3278503208170049880
	iR = ck<<(uint(g)%64) | ck&h<<(uint(i)%64) | (ck&j<<(uint(k)%64) | ck&l<<(uint(n)%64)) | (int64(uint64(ck)>>(uint(n)%64))&l | int64(uint64(ck)>>(uint(k)%64))&j | (int64(uint64(ck)>>(uint(i)%64))&h | int64(uint64(ck)>>(uint(g)%64)))) ^ f9*bo
	An = *(*int64)(unsafe.Add(a, uint32(cK)+56))
	bp = iR ^ An
	cl = (bp<<(uint(g)%64) | bp&h<<(uint(i)%64) | (bp&j<<(uint(k)%64) | bp&l<<(uint(n)%64)) | (int64(uint64(bp)>>(uint(n)%64))&l | int64(uint64(bp)>>(uint(k)%64))&j | (int64(uint64(bp)>>(uint(i)%64))&h | int64(uint64(bp)>>(uint(g)%64))))) * bn
	Ao = *(*int64)(unsafe.Add(a, uint32(cK)+32))
	bq = bp*bo ^ (cl<<(uint(g)%64) | cl&h<<(uint(i)%64) | (cl&j<<(uint(k)%64) | cl&l<<(uint(n)%64)) | (int64(uint64(cl)>>(uint(n)%64))&l | int64(uint64(cl)>>(uint(k)%64))&j | (int64(uint64(cl)>>(uint(i)%64))&h | int64(uint64(cl)>>(uint(g)%64))))) ^ Ao
	cm = (bq<<(uint(g)%64) | bq&h<<(uint(i)%64) | (bq&j<<(uint(k)%64) | bq&l<<(uint(n)%64)) | (int64(uint64(bq)>>(uint(n)%64))&l | int64(uint64(bq)>>(uint(k)%64))&j | (int64(uint64(bq)>>(uint(i)%64))&h | int64(uint64(bq)>>(uint(g)%64))))) * bn
	ba = cm<<(uint(g)%64) | cm&h<<(uint(i)%64) | (cm&j<<(uint(k)%64) | cm&l<<(uint(n)%64)) | (int64(uint64(cm)>>(uint(n)%64))&l | int64(uint64(cm)>>(uint(k)%64))&j | (int64(uint64(cm)>>(uint(i)%64))&h | int64(uint64(cm)>>(uint(g)%64)))) ^ bq*bo
	br = *(*int64)(unsafe.Add(a, uint32(cK)))
	iS = br ^ -1
	cn = (ba<<(uint(g)%64) | ba&h<<(uint(i)%64) | (ba&j<<(uint(k)%64) | ba&l<<(uint(n)%64)) | (int64(uint64(ba)>>(uint(n)%64))&l | int64(uint64(ba)>>(uint(k)%64))&j | (int64(uint64(ba)>>(uint(i)%64))&h | int64(uint64(ba)>>(uint(g)%64))))) * iS
	iT = br<<(uint(g)%64) | br&h<<(uint(i)%64) | (br&j<<(uint(k)%64) | br&l<<(uint(n)%64)) | (int64(uint64(br)>>(uint(n)%64))&l | int64(uint64(br)>>(uint(k)%64))&j | (int64(uint64(br)>>(uint(i)%64))&h | int64(uint64(br)>>(uint(g)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = base.I64_rotl(cn<<(uint(g)%64)|cn&h<<(uint(i)%64)|(cn&j<<(uint(k)%64)|cn&l<<(uint(n)%64))|(int64(uint64(cn)>>(uint(n)%64))&l|int64(uint64(cn)>>(uint(k)%64))&j|(int64(uint64(cn)>>(uint(i)%64))&h|int64(uint64(cn)>>(uint(g)%64))))^ba*iT, ba)
	Ap = *(*int64)(unsafe.Add(a, uint32(cK)+48))
	bs = iR ^ Ap
	co = (bs<<(uint(g)%64) | bs&h<<(uint(i)%64) | (bs&j<<(uint(k)%64) | bs&l<<(uint(n)%64)) | (int64(uint64(bs)>>(uint(n)%64))&l | int64(uint64(bs)>>(uint(k)%64))&j | (int64(uint64(bs)>>(uint(i)%64))&h | int64(uint64(bs)>>(uint(g)%64))))) * bn
	Aq = *(*int64)(unsafe.Add(a, uint32(cK)+40))
	bt = bs*bo ^ (co<<(uint(g)%64) | co&h<<(uint(i)%64) | (co&j<<(uint(k)%64) | co&l<<(uint(n)%64)) | (int64(uint64(co)>>(uint(n)%64))&l | int64(uint64(co)>>(uint(k)%64))&j | (int64(uint64(co)>>(uint(i)%64))&h | int64(uint64(co)>>(uint(g)%64))))) ^ Aq
	cp = (bt<<(uint(g)%64) | bt&h<<(uint(i)%64) | (bt&j<<(uint(k)%64) | bt&l<<(uint(n)%64)) | (int64(uint64(bt)>>(uint(n)%64))&l | int64(uint64(bt)>>(uint(k)%64))&j | (int64(uint64(bt)>>(uint(i)%64))&h | int64(uint64(bt)>>(uint(g)%64))))) * bn
	bb = cp<<(uint(g)%64) | cp&h<<(uint(i)%64) | (cp&j<<(uint(k)%64) | cp&l<<(uint(n)%64)) | (int64(uint64(cp)>>(uint(n)%64))&l | int64(uint64(cp)>>(uint(k)%64))&j | (int64(uint64(cp)>>(uint(i)%64))&h | int64(uint64(cp)>>(uint(g)%64)))) ^ bt*bo
	cq = (bb<<(uint(g)%64) | bb&h<<(uint(i)%64) | (bb&j<<(uint(k)%64) | bb&l<<(uint(n)%64)) | (int64(uint64(bb)>>(uint(n)%64))&l | int64(uint64(bb)>>(uint(k)%64))&j | (int64(uint64(bb)>>(uint(i)%64))&h | int64(uint64(bb)>>(uint(g)%64))))) * iS
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = base.I64_rotl(cq<<(uint(g)%64)|cq&h<<(uint(i)%64)|(cq&j<<(uint(k)%64)|cq&l<<(uint(n)%64))|(int64(uint64(cq)>>(uint(n)%64))&l|int64(uint64(cq)>>(uint(k)%64))&j|(int64(uint64(cq)>>(uint(i)%64))&h|int64(uint64(cq)>>(uint(g)%64))))^bb*iT, bb)
	bu = iR ^ Aq
	cr = (bu<<(uint(g)%64) | bu&h<<(uint(i)%64) | (bu&j<<(uint(k)%64) | bu&l<<(uint(n)%64)) | (int64(uint64(bu)>>(uint(n)%64))&l | int64(uint64(bu)>>(uint(k)%64))&j | (int64(uint64(bu)>>(uint(i)%64))&h | int64(uint64(bu)>>(uint(g)%64))))) * bn
	bv = An ^ (bu*bo ^ (cr<<(uint(g)%64) | cr&h<<(uint(i)%64) | (cr&j<<(uint(k)%64) | cr&l<<(uint(n)%64)) | (int64(uint64(cr)>>(uint(n)%64))&l | int64(uint64(cr)>>(uint(k)%64))&j | (int64(uint64(cr)>>(uint(i)%64))&h | int64(uint64(cr)>>(uint(g)%64))))))
	cs = (bv<<(uint(g)%64) | bv&h<<(uint(i)%64) | (bv&j<<(uint(k)%64) | bv&l<<(uint(n)%64)) | (int64(uint64(bv)>>(uint(n)%64))&l | int64(uint64(bv)>>(uint(k)%64))&j | (int64(uint64(bv)>>(uint(i)%64))&h | int64(uint64(bv)>>(uint(g)%64))))) * bn
	bc = cs<<(uint(g)%64) | cs&h<<(uint(i)%64) | (cs&j<<(uint(k)%64) | cs&l<<(uint(n)%64)) | (int64(uint64(cs)>>(uint(n)%64))&l | int64(uint64(cs)>>(uint(k)%64))&j | (int64(uint64(cs)>>(uint(i)%64))&h | int64(uint64(cs)>>(uint(g)%64)))) ^ bv*bo
	ct = (bc<<(uint(g)%64) | bc&h<<(uint(i)%64) | (bc&j<<(uint(k)%64) | bc&l<<(uint(n)%64)) | (int64(uint64(bc)>>(uint(n)%64))&l | int64(uint64(bc)>>(uint(k)%64))&j | (int64(uint64(bc)>>(uint(i)%64))&h | int64(uint64(bc)>>(uint(g)%64))))) * iS
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = base.I64_rotl(ct<<(uint(g)%64)|ct&h<<(uint(i)%64)|(ct&j<<(uint(k)%64)|ct&l<<(uint(n)%64))|(int64(uint64(ct)>>(uint(n)%64))&l|int64(uint64(ct)>>(uint(k)%64))&j|(int64(uint64(ct)>>(uint(i)%64))&h|int64(uint64(ct)>>(uint(g)%64))))^bc*iT, bc)
	bw = iR ^ Ao
	cu = (bw<<(uint(g)%64) | bw&h<<(uint(i)%64) | (bw&j<<(uint(k)%64) | bw&l<<(uint(n)%64)) | (int64(uint64(bw)>>(uint(n)%64))&l | int64(uint64(bw)>>(uint(k)%64))&j | (int64(uint64(bw)>>(uint(i)%64))&h | int64(uint64(bw)>>(uint(g)%64))))) * bn
	bx = Ap ^ (bw*bo ^ (cu<<(uint(g)%64) | cu&h<<(uint(i)%64) | (cu&j<<(uint(k)%64) | cu&l<<(uint(n)%64)) | (int64(uint64(cu)>>(uint(n)%64))&l | int64(uint64(cu)>>(uint(k)%64))&j | (int64(uint64(cu)>>(uint(i)%64))&h | int64(uint64(cu)>>(uint(g)%64))))))
	cv = (bx<<(uint(g)%64) | bx&h<<(uint(i)%64) | (bx&j<<(uint(k)%64) | bx&l<<(uint(n)%64)) | (int64(uint64(bx)>>(uint(n)%64))&l | int64(uint64(bx)>>(uint(k)%64))&j | (int64(uint64(bx)>>(uint(i)%64))&h | int64(uint64(bx)>>(uint(g)%64))))) * bn
	bd = cv<<(uint(g)%64) | cv&h<<(uint(i)%64) | (cv&j<<(uint(k)%64) | cv&l<<(uint(n)%64)) | (int64(uint64(cv)>>(uint(n)%64))&l | int64(uint64(cv)>>(uint(k)%64))&j | (int64(uint64(cv)>>(uint(i)%64))&h | int64(uint64(cv)>>(uint(g)%64)))) ^ bx*bo
	cw = (bd<<(uint(g)%64) | bd&h<<(uint(i)%64) | (bd&j<<(uint(k)%64) | bd&l<<(uint(n)%64)) | (int64(uint64(bd)>>(uint(n)%64))&l | int64(uint64(bd)>>(uint(k)%64))&j | (int64(uint64(bd)>>(uint(i)%64))&h | int64(uint64(bd)>>(uint(g)%64))))) * iS
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = base.I64_rotl(cw<<(uint(g)%64)|cw&h<<(uint(i)%64)|(cw&j<<(uint(k)%64)|cw&l<<(uint(n)%64))|(int64(uint64(cw)>>(uint(n)%64))&l|int64(uint64(cw)>>(uint(k)%64))&j|(int64(uint64(cw)>>(uint(i)%64))&h|int64(uint64(cw)>>(uint(g)%64))))^bd*iT, bd)
	Fn293(m, c+688, oC, BT)
	a = m.M
	N1 = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = N2
	N3 = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = N4
	N5 = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = N6
	goto az
aN:
	if iZ&1 != 0 {
		goto ek
	}
	oy = 2
el:
	gi = oy
	goto aO
ec:
	i0 = BP
	goto ed
ek:
	oy = 3
	goto el
eg:
	gj = BQ
	goto eh
dZ:
	Ed = m.G1
	Fn167(m, Ed+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	i4 = B9
	goto d3
d6:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	Cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	gl = i2 * 76
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i2 == 0 {
		goto Y
	}
	oU = eL + gl
	oV = 1
	oW = eK & oV
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	F = c + 696
	dO = *(*int32)(unsafe.Add(a, uint32(l2)))
	gm = c + 744
	oY = eL
	eM = 0
	cM = aK
	cN = aK
	cO = aK
	eN = aK
em:
	x = oY
en:
	gn = x + 76
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if 5 < uint32(i8) {
		goto aQ
	}
	if int32(1)<<(uint(i8)%32)&52 == 0 {
		goto aQ
	}
	if gn != oU {
		x = gn
		goto en
	}
	goto Y
aK:
	if i4&1 != 0 {
		goto eo
	}
	oS = 2
ep:
	eK = oS
	goto aL
d4:
	i5 = Ca
	goto d5
eo:
	oS = 3
	goto ep
aQ:
	dP = 0
	if y == dP {
		gp = dP
		goto aR
	}
	if 2 <= uint32(i8) {
		gp = 0
		goto aR
	}
	Cd = Fn1986(m, y, eM)
	a = m.M
	gp = Cd
aR:
	if w == 0 {
		eP = cM
		cX = dP
		eQ = cN
		eR = cO
		Q = eN
		goto E
	}
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(x)+72)))
	switch Ce + -1 {
	case 0, 2:
		goto eq
	default:
		eP = cM
		cX = dP
		eQ = cN
		eR = cO
		Q = eN
	}
E:
	if gp == 0 {
		goto er
	}
	if cX != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = gp
	CF = *(*int32)(unsafe.Add(a, uint32(x)+68))
	Fn1889(m, c+264, CF+8, c+80, l3)
	a = m.M
	CG = *(*int32)(unsafe.Add(a, uint32(c)+264))
	switch CG + 1 {
	case 0:
		goto et
	case 1:
		goto eu
	default:
	}
	OS = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = OW
	aj = c
	aZ = y
	a0 = w
	a1 = E
	goto g
d:
	if gn != oU {
		oY = gn
		eM = eM + 1
		cM = eP
		cN = eQ
		cO = eR
		eN = Q
		goto em
	}
	goto Y
aS:
	if base.B2i32(uint32(oV) < uint32(eK))&oX == 0 {
		goto ev
	}
	qg = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if uint32(qg) < 2 {
		goto ew
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	D3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	qh = D3
	qi = D2
ex:
	if qi != 0 {
		qj = qh
		goto ey
	}
ev:
	qj = x + 32
ey:
	Fn1964(m, c+248, qj)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < qk {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = qk + 1
ez:
	Pn = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = Po
	Pp = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = Pp
	Pq = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = Pq
	Pr = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(F))) = Pr
	jR = *(*int32)(unsafe.Add(a, uint32(c)+528))
	D4 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if jR != D4 {
		goto aT
	}
	gN = c + 520
	D5 = m.G0
	c5 = D5 - 16
	m.G0 = c5
	jS = 4
	ql = *(*int32)(unsafe.Add(a, uint32(gN)))
	D6 = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	qm = ql << 1
	if uint32(jS) < uint32(qm) {
		goto eA
	}
	jT = jS
eB:
	Fn259(m, c5+jS, ql, D6, jT, 8, 72)
	a = m.M
	D7 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if D7 != 1 {
		goto eC
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	D9 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	Fn257(m, D8, D9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	eY = m.G1
	Pi = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = Pj
	Pk = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = Pk
	Pl = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = Pm
	goto aS
eE:
	eX = m.G1
	Pd = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = Pd
	Pe = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = Pe
	Pf = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = Ph
	goto aS
eF:
	eV = m.G1
	OX = *(*int64)(unsafe.Add(a, uint32(eV)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(eV)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(eV)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = OZ
	O0 = *(*int64)(unsafe.Add(a, uint32(eV)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(eV)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = O1
	qc = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < qc {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = qc + 1
eG:
	gL = m.Env.Malloc(m, int32(48))
	a = m.M
	if gL == 0 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = 2
	*(*int64)(unsafe.Add(a, uint32(gL)+8)) = base.I64_extend_i32_u(eM)
	eW = m.G1
	O2 = *(*int64)(unsafe.Add(a, uint32(eW)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(F))) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(eW)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(eW)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(eW)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = O5
	O6 = *(*int64)(unsafe.Add(a, uint32(eW)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = O6
	jO = *(*int32)(unsafe.Add(a, uint32(c)+528))
	DU = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if jO != DU {
		goto aU
	}
	gM = c + 520
	DV = m.G0
	c4 = DV - 16
	m.G0 = c4
	jP = 4
	qd = *(*int32)(unsafe.Add(a, uint32(gM)))
	DW = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	qe = qd << 1
	if uint32(jP) < uint32(qe) {
		goto eI
	}
	jQ = jP
eJ:
	Fn259(m, c4+jP, qd, DW, jQ, 8, 72)
	a = m.M
	DX = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if DX != 1 {
		goto eK
	}
	DY = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	DZ = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	Fn257(m, DY, DZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	qa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qa {
		aj = c
		aZ = y
		a0 = w
		a1 = E
		goto g
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qb
	if qb != 0 {
		aj = c
		aZ = y
		a0 = w
		a1 = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aj = c
	aZ = y
	a0 = w
	a1 = E
	goto g
eL:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	DS = m.G1
	DT = m.G1
	Fn217(m, DT+206009, 145, DS+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	ON = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ON
	OO = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = OP
	OQ = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = OR
	goto aV
eP:
	switch pp {
	case 0:
		goto eF
	case 1:
		goto eD
	default:
		goto dS
	case 3:
		goto eE
	}
eu:
	DA = *(*int32)(unsafe.Add(a, uint32(c)+268))
	pT = *(*int32)(unsafe.Add(a, uint32(c)+272))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+276))
	DB = *(*int32)(unsafe.Add(a, uint32(c)+520))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if uint32(eU) <= uint32(DB-gH) {
		goto eQ
	}
	gI = c + 520
	DC = m.G0
	c2 = DC - 16
	m.G0 = c2
	jE = eU + gH
	if uint32(eU) <= uint32(jE) {
		goto eR
	}
	pU = 0
	Fn257(m, pU, pU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	Dr = *(*int32)(unsafe.Add(a, uint32(c)+268))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+348))
	Ds = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if jB != Ds {
		goto aW
	}
	gG = c + 340
	Dt = m.G0
	c1 = Dt - 16
	m.G0 = c1
	jC = 4
	pQ = *(*int32)(unsafe.Add(a, uint32(gG)))
	Du = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	pR = pQ << 1
	if uint32(jC) < uint32(pR) {
		goto eS
	}
	jD = jC
eT:
	pS = 4
	Fn3040(m, c1+jC, pQ, Du, jD, pS, pS)
	a = m.M
	Dv = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if Dv != 1 {
		goto eU
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	Dx = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	Fn257(m, Dw, Dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	Df = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[6])))
	if Dg <= 0 {
		goto eN
	}
	jx = *(*int32)(unsafe.Add(a, uint32(x)+56))
	pJ = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < pJ {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = pJ + 1
eV:
	Dh = *(*int32)(unsafe.Add(a, uint32(x)+64))
	Di = *(*int32)(unsafe.Add(a, uint32(x)+60))
	pK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pK {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = pK + 1
eW:
	dX = m.Env.Malloc(m, int32(48))
	a = m.M
	if dX == 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = Dh
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = Di
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = jx
	*(*int32)(unsafe.Add(a, uint32(dX))) = 1
	eT = m.G1
	OC = *(*int64)(unsafe.Add(a, uint32(eT)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(F))) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(eT)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = OD
	OE = *(*int64)(unsafe.Add(a, uint32(eT)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(eT)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = OF
	OG = *(*int64)(unsafe.Add(a, uint32(eT)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = OG
	jy = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Dj = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if jy != Dj {
		goto aX
	}
	gF = c + 520
	Dk = m.G0
	c0 = Dk - 16
	m.G0 = c0
	jz = 4
	pL = *(*int32)(unsafe.Add(a, uint32(gF)))
	Dl = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	pM = pL << 1
	if uint32(jz) < uint32(pM) {
		goto eX
	}
	jA = jz
eY:
	Fn259(m, c0+jz, pL, Dl, jA, 8, 72)
	a = m.M
	Dm = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if Dm != 1 {
		goto eZ
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	Do = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	Fn257(m, Dn, Do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	if cX == 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Q
	CJ = *(*int32)(unsafe.Add(a, uint32(x)+68))
	Fn1889(m, c+264, CJ+8, c+80, l3)
	a = m.M
	CK = *(*int32)(unsafe.Add(a, uint32(c)+264))
	switch CK + 1 {
	case 0:
		goto e1
	case 1:
		goto e2
	default:
		goto eO
	}
e3:
	Om = *(*int64)(unsafe.Add(a, uint32(c)+700))
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = Om
	On = *(*int64)(unsafe.Add(a, uint32(c)+708))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = On
	Oo = *(*int64)(unsafe.Add(a, uint32(c)+716))
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = Oo
	CH = *(*int32)(unsafe.Add(a, uint32(c)+724))
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = CH
	CI = *(*int32)(unsafe.Add(a, uint32(c)+696))
	qp = CI
	qq = dU
	goto aH
eq:
	i9 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if uint32(i9) < 2 {
		goto e4
	}
	oZ = x + 32
	o0 = 0
	o1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	o2 = base.B2i32(oW == o0) & base.B2i32(o1 != o0)
	if uint32(eK) < 2 {
		dT = cM
		dU = oZ
		gy = o2
		dV = cN
		dW = cO
		goto Z
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ja = o1
	jb = oZ
	jc = o2
	jd = Cf
e5:
	if ja == 0 {
		dT = cM
		dU = jb
		gy = jc
		dV = cN
		dW = cO
		goto Z
	}
	je = cM
	cP = jd
	jf = cN
	jg = cO
e6:
	dQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	o6 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < o6 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = o6 + 1
e7:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = gq
	dR = m.Env.PyDict_GetItemRef(m, w, dQ, c+616)
	a = m.M
	Cg = base.B2i32(dR < gq)
	if dR < gq {
		goto e8
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(c)+616))
	if dR != 0 {
		goto e9
	}
	o7 = 0
fa:
	gr = o7
aY:
	o8 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < o8 {
		goto aZ
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = o9
	if o9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aZ:
	if dR < gq {
		goto dR
	}
	if gr == 0 {
		jk = je
		jl = jf
		jm = jg
		goto fb
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	Ck = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	gs = je
	cQ = gr
	jh = Cj << 4
	dS = Ck
	gt = jf
	gu = jg
fc:
	if jh == 0 {
		pk = cQ
		pl = gs
		gz = cP
		pm = gt
		pn = gu
		goto fd
	}
	ji = 0
	Cl = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(Cl)+87)))
	if Cm&16 != 0 {
		cT = gs
		cU = ji
		cV = gt
		cW = gu
		goto u
	}
	Cn = m.G6
	eO = *(*int32)(unsafe.Add(a, uint32(Cn)))
	if 1073741823 < eO {
		goto aa
	}
	Co = m.G6
	*(*int32)(unsafe.Add(a, uint32(Co))) = eO + 1
	if eO == 1073741823 {
		goto aa
	}
	Cp = m.G6
	*(*int32)(unsafe.Add(a, uint32(Cp))) = eO
	if eO != 0 {
		goto aa
	}
	Cq = m.G6
	m.Env.X_Py_Dealloc(m, Cq)
	a = m.M
aa:
	Cr = *(*int32)(unsafe.Add(a, uint32(dS)))
	switch Cr {
	default:
	case 1:
		goto fe
	case 2:
		goto ff
	}
	gv = *(*int32)(unsafe.Add(a, uint32(dS+4)))
	pa = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < pa {
		cR = gv
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = pa + 1
	cR = gv
ab:
	gw = m.Env.PyObject_GetItem(m, cQ, cR)
	a = m.M
	if gw != 0 {
		au = gs
		cS = gt
		bK = gu
		goto fg
	}
	Fn286(m, c+688)
	a = m.M
	Cv = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if Cv == 0 {
		goto fh
	}
	Oi = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = Ol
fi:
	Cw = *(*int32)(unsafe.Add(a, uint32(c)+632))
	Cx = *(*int32)(unsafe.Add(a, uint32(c)+636))
	Cy = *(*int32)(unsafe.Add(a, uint32(c)+640))
	au = Cy
	cS = Cw
	bK = Cx
fg:
	pb = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < pb {
		goto a0
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = pc
	if pc != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
a0:
	if gw == 0 {
		goto fj
	}
	cT = au
	cU = gw
	cV = cS
	cW = bK
u:
	pg = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pg {
		goto a1
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ph
	if ph != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
a1:
	if cU != 0 {
		gs = cT
		cQ = cU
		jh = jh + -16
		dS = dS + 16
		gt = cV
		gu = cW
		goto fc
	}
	jk = cT
	jl = cV
	jm = cW
fb:
	pi = cP + 24
	if pi != jd+ja*24 {
		je = jk
		cP = pi
		jf = jl
		jg = jm
		goto e6
	}
	dT = jk
	dU = jb
	gy = jc
	dV = jl
	dW = jm
Z:
	if gy != 0 {
		eP = dT
		cX = dP
		eQ = dV
		eR = dW
		Q = eN
		goto E
	}
	Fn610(m, c+688, dU, w)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if CC != 0 {
		goto e3
	}
	pj = *(*int32)(unsafe.Add(a, uint32(c)+692))
	if pj == 0 {
		eP = dT
		cX = dP
		eQ = dV
		eR = dW
		Q = eN
		goto E
	}
	pk = pj
	pl = dT
	gz = dU
	pm = dV
	pn = dW
fd:
	CD = *(*int32)(unsafe.Add(a, uint32(gz+16)))
	CE = *(*int32)(unsafe.Add(a, uint32(gz+20)))
	Fn1958(m, c+200, CD, CE)
	a = m.M
	eP = pl
	cX = gz
	eQ = pm
	eR = pn
	Q = pk
	goto E
e4:
	o3 = x + 32
	o4 = 0
	o5 = base.B2i32(oW == o4) & base.B2i32(i9 != o4)
	if uint32(eK) < 2 {
		dT = cM
		dU = o3
		gy = o5
		dV = cN
		dW = cO
		goto Z
	}
	ja = i9
	jb = o3
	jc = o5
	jd = x + 4
	goto e5
e8:
	Fn286(m, c+688)
	a = m.M
	Ci = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if Ci != 0 {
		goto fk
	}
	Fn189(m, c+264)
	a = m.M
	gr = dR
	goto aY
e9:
	o7 = Ch
	goto fa
fk:
	Od = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = Oe
	Of = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = Of
	Og = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = Og
	gr = dR
	goto aY
ff:
	Oh = int64(*(*uint32)(unsafe.Add(a, uint32(dS+4))))
	Cu = Fn533(m, 0-Oh)
	a = m.M
	cR = Cu
	goto ab
fe:
	Cs = *(*int32)(unsafe.Add(a, uint32(dS+4)))
	Ct = Fn2071(m, Cs)
	a = m.M
	cR = Ct
	goto ab
fh:
	Fn189(m, c+616)
	a = m.M
	goto fi
fj:
	if cS == 0 {
		cT = au
		cU = gw
		cV = cS
		cW = bK
		goto u
	}
	if bK == 0 {
		goto fl
	}
	pd = *(*int32)(unsafe.Add(a, uint32(au)))
	if pd == 0 {
		goto fm
	}
	m.T0[pd].(func(*base.Module, int32))(m, bK)
	a = m.M
fm:
	Cz = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if Cz == 0 {
		cT = au
		cU = ji
		cV = cS
		cW = bK
		goto u
	}
	m.Env.Free(m, bK)
	a = m.M
	cT = au
	cU = ji
	cV = cS
	cW = bK
	goto u
fl:
	CA = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[6])))
	if 0 < CB {
		goto fn
	}
	Fn224(m, au)
	a = m.M
	gx = 0
ac:
	cT = au
	cU = 0
	cV = cS
	cW = gx
	goto u
fn:
	jj = 0
	pe = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < pe {
		gx = jj
		goto ac
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = pf
	if pf != 0 {
		gx = jj
		goto ac
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	gx = jj
	goto ac
a2:
	pH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pH {
		goto d
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pI
	if pI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
e2:
	C2 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	pt = *(*int32)(unsafe.Add(a, uint32(c)+272))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+276))
	C3 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if uint32(eS) <= uint32(C3-gC) {
		goto fo
	}
	gD = c + 520
	C4 = m.G0
	cZ = C4 - 16
	m.G0 = cZ
	jq = eS + gC
	if uint32(eS) <= uint32(jq) {
		goto fp
	}
	pu = 0
	Fn257(m, pu, pu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	CZ = *(*int32)(unsafe.Add(a, uint32(x)+56))
	C0 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	Fn576(m, c+688, E, CZ, C0)
	a = m.M
	Ox = *(*int64)(unsafe.Add(a, uint32(c)+688))
	if Ox != 1 {
		goto a2
	}
	Az = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = AA
	AB = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = AC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = AC
	Oy = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Oy
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = AB
	Oz = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Oz
	*(*int64)(unsafe.Add(a, uint32(c)+708)) = AA
	OA = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = OA
	*(*int64)(unsafe.Add(a, uint32(c)+716)) = Az
	OB = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = OB
	C1 = *(*int32)(unsafe.Add(a, uint32(c)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C1
	goto aV
e0:
	CL = *(*int32)(unsafe.Add(a, uint32(x)+68))
	CM = *(*int32)(unsafe.Add(a, uint32(x)+60))
	CN = *(*int32)(unsafe.Add(a, uint32(x)+64))
	Fn1963(m, c+688, CL+8, CM, CN, l3)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(c)+692))
	po = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if po != -1 {
		Op = *(*int64)(unsafe.Add(a, uint32(c)+720))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Op
		Oq = *(*int64)(unsafe.Add(a, uint32(c)+712))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Oq
		Or = *(*int64)(unsafe.Add(a, uint32(c)+704))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Or
		Os = *(*int64)(unsafe.Add(a, uint32(c)+696))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Os
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gA
		*(*int32)(unsafe.Add(a, uint32(l0))) = po
		aj = c
		aZ = y
		a0 = w
		a1 = E
		goto g
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(x)+72)))
	if gA == 0 {
		goto eP
	}
	if pp == 0 {
		goto fq
	}
	CO = *(*int32)(unsafe.Add(a, uint32(x)+56))
	Fn576(m, c+688, E, CO, gA)
	a = m.M
	CP = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if CP == 0 {
		goto d
	}
	Av = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = Ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = Ay
	Ot = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Ot
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = Ax
	Ou = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Ou
	*(*int64)(unsafe.Add(a, uint32(c)+708)) = Aw
	Ov = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Ov
	*(*int64)(unsafe.Add(a, uint32(c)+716)) = Av
	Ow = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Ow
	CQ = *(*int32)(unsafe.Add(a, uint32(c)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = CQ
	aj = c
	aZ = y
	a0 = w
	a1 = E
	goto g
fq:
	jn = *(*int32)(unsafe.Add(a, uint32(c)+348))
	CR = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if jn != CR {
		goto a3
	}
	gB = c + 340
	CS = m.G0
	cY = CS - 16
	m.G0 = cY
	jo = 4
	pq = *(*int32)(unsafe.Add(a, uint32(gB)))
	CT = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	pr = pq << 1
	if uint32(jo) < uint32(pr) {
		goto fr
	}
	jp = jo
fs:
	ps = 4
	Fn3040(m, cY+jo, pq, CT, jp, ps, ps)
	a = m.M
	CU = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if CU != 1 {
		goto ft
	}
	CV = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	CW = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	Fn257(m, CV, CW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	CY = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(CY+jn<<2))) = gA
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = jn + 1
	goto d
fr:
	jp = pr
	goto fs
ft:
	CX = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	*(*int32)(unsafe.Add(a, uint32(gB))) = jp
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = CX
	m.G0 = cY + 16
	goto a3
a4:
	if C2 == 0 {
		goto fu
	}
	m.Env.Free(m, pt)
	a = m.M
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = pG
	goto a2
a5:
	py = 72
	jv = px + ju*py
	jw = pt
	pz = ju
	pA = eS * py
fv:
	pB = c + 688
	gE = 72
	base.MemoryCopy(m, pB, jw, gE)
	pC = c + 616
	pD = 1
	Dd = *(*int32)(unsafe.Add(a, uint32(x)+60))
	De = *(*int32)(unsafe.Add(a, uint32(x)+64))
	Fn1961(m, pC, cX, pB, oX&pD, Dd, De)
	a = m.M
	base.MemoryCopy(m, jv, pC, gE)
	pE = pz + pD
	pF = pA + -72
	if pF != 0 {
		jv = jv + gE
		jw = jw + gE
		pz = pE
		pA = pF
		goto fv
	}
	pG = pE
	goto a4
fo:
	if eS == 0 {
		pG = gC
		goto a4
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(c)+524))
	px = Dc
	ju = gC
	goto a5
fw:
	Da = *(*int32)(unsafe.Add(a, uint32(c)+524))
	Db = *(*int32)(unsafe.Add(a, uint32(c)+528))
	px = Da
	ju = Db
	goto a5
fp:
	jr = 4
	pv = *(*int32)(unsafe.Add(a, uint32(gD)))
	C5 = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	pw = pv << 1
	if uint32(jq) < uint32(pw) {
		goto fx
	}
	js = jq
fy:
	if uint32(js) < uint32(jr) {
		goto fz
	}
	jt = js
fA:
	Fn259(m, cZ+jr, pv, C5, jt, 8, 72)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if C6 != 1 {
		goto fB
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	C8 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	Fn257(m, C7, C8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	js = pw
	goto fy
fz:
	jt = jr
	goto fA
fB:
	C9 = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	*(*int32)(unsafe.Add(a, uint32(gD))) = jt
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = C9
	m.G0 = cZ + 16
	goto fw
aX:
	Dq = *(*int32)(unsafe.Add(a, uint32(c)+524))
	aM = Dq + jy*72
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aM))) = -1
	OH = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = OH
	pN = 1
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = pN
	*(*int32)(unsafe.Add(a, uint32(aM)+60)) = dX
	*(*int32)(unsafe.Add(a, uint32(aM)+56)) = 3
	OI = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(aM)+32)) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(aM)+40)) = OL
	OM = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(aM)+48)) = OM
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = jy + pN
	pO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pO {
		goto d
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pP
	if pP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
eX:
	jA = pM
	goto eY
eZ:
	Dp = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	*(*int32)(unsafe.Add(a, uint32(gF))) = jA
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = Dp
	m.G0 = c0 + 16
	goto aX
aW:
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(Dz+jB<<2))) = Dr
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = jB + 1
	goto d
eS:
	jD = pR
	goto eT
eU:
	Dy = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	*(*int32)(unsafe.Add(a, uint32(gG))) = jD
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = Dy
	m.G0 = c1 + 16
	goto aW
a6:
	if DA == 0 {
		goto fC
	}
	m.Env.Free(m, pT)
	a = m.M
fC:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = p9
	goto d
a7:
	pY = 72
	AD = base.I64_extend_i32_u(eM)
	jJ = pT
	jK = pX + jI*pY
	pZ = jI
	p0 = eU * pY
fD:
	base.MemoryCopy(m, c+688, jJ, int32(72))
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if p1 == -1 {
		goto fE
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+752))
	if jL != p1 {
		goto a8
	}
	DL = m.G0
	c3 = DL - 16
	m.G0 = c3
	jM = 4
	p2 = *(*int32)(unsafe.Add(a, uint32(gm)))
	DM = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	p3 = p2 << 1
	if uint32(jM) < uint32(p3) {
		goto fF
	}
	jN = jM
fG:
	Fn259(m, c3+jM, p2, DM, jN, 8, 16)
	a = m.M
	DN = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if DN != 1 {
		goto fH
	}
	DO = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	DP = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	Fn257(m, DO, DP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	if eU == 0 {
		p9 = gH
		goto a6
	}
	DK = *(*int32)(unsafe.Add(a, uint32(c)+524))
	pX = DK
	jI = gH
	goto a7
fI:
	DI = *(*int32)(unsafe.Add(a, uint32(c)+524))
	DJ = *(*int32)(unsafe.Add(a, uint32(c)+528))
	pX = DI
	jI = DJ
	goto a7
eR:
	jF = 4
	pV = *(*int32)(unsafe.Add(a, uint32(gI)))
	DD = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	pW = pV << 1
	if uint32(jE) < uint32(pW) {
		goto fJ
	}
	jG = jE
fK:
	if uint32(jG) < uint32(jF) {
		goto fL
	}
	jH = jG
fM:
	Fn259(m, c2+jF, pV, DD, jH, 8, 72)
	a = m.M
	DE = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if DE != 1 {
		goto fN
	}
	DF = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	DG = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	Fn257(m, DF, DG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	jG = pW
	goto fK
fL:
	jH = jF
	goto fM
fN:
	DH = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	*(*int32)(unsafe.Add(a, uint32(gI))) = jH
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = DH
	m.G0 = c2 + 16
	goto fI
fO:
	p9 = p7
	goto a6
a9:
	gK = 72
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = p5
	p6 = c + 616
	base.MemoryCopy(m, p6, c+688, gK)
	base.MemoryCopy(m, jK, p6, gK)
	p7 = pZ + 1
	p8 = p0 + -72
	if p8 != 0 {
		jJ = jJ + gK
		jK = jK + gK
		pZ = p7
		p0 = p8
		goto fD
	}
	goto fO
fE:
	gJ = m.Env.Malloc(m, int32(48))
	a = m.M
	if gJ == 0 {
		goto eL
	}
	*(*int64)(unsafe.Add(a, uint32(gJ)+8)) = AD
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+748)) = gJ
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = 3
	p5 = 1
	goto a9
a8:
	DR = *(*int32)(unsafe.Add(a, uint32(c)+748))
	p4 = DR + jL<<4
	*(*int64)(unsafe.Add(a, uint32(p4)+8)) = AD
	*(*int32)(unsafe.Add(a, uint32(p4))) = 2
	p5 = jL + 1
	goto a9
fF:
	jN = p3
	goto fG
fH:
	DQ = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	*(*int32)(unsafe.Add(a, uint32(gm))) = jN
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = DQ
	m.G0 = c3 + 16
	goto a8
eH:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	D1 = *(*int32)(unsafe.Add(a, uint32(c)+524))
	aN = D1 + jO*72
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(aN))) = -1
	O7 = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = O7
	qf = 1
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = qf
	*(*int32)(unsafe.Add(a, uint32(aN)+60)) = gL
	*(*int32)(unsafe.Add(a, uint32(aN)+56)) = 3
	O8 = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(aN)+32)) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(aN)+40)) = Pb
	Pc = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(aN)+48)) = Pc
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = jO + qf
	goto d
eI:
	jQ = qe
	goto eJ
eK:
	D0 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	*(*int32)(unsafe.Add(a, uint32(gM))) = jQ
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = D0
	m.G0 = c4 + 16
	goto aU
ew:
	qh = x + 4
	qi = qg
	goto ex
aT:
	Eb = *(*int32)(unsafe.Add(a, uint32(c)+524))
	aX = Eb + jR*72
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(aX))) = -1
	Ps = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = Ps
	Pt = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(aX)+56)) = Pt
	Ec = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = Ec
	Pu = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = Pu
	Pv = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = Pv
	Pw = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(aX)+32)) = Pw
	Px = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(aX)+40)) = Px
	Py = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(aX)+48)) = Py
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = jR + 1
	goto d
eA:
	jT = qm
	goto eB
eC:
	Ea = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	*(*int32)(unsafe.Add(a, uint32(gN))) = jT
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = Ea
	m.G0 = c5 + 16
	goto aT
fP:
	gV = c + 744
	qF = 0
	j7 = qF
	e1 = bi
	e2 = qF
fQ:
	if e1 != 0 {
		goto fR
	}
	if uint32(e2) < uint32(c6) {
		j8 = j7
		j9 = e2
		goto ba
	}
	goto l
dL:
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if Ez != 2 {
		gO = gO + 76
		jU = jU + -76
		goto dK
	}
	goto fP
aG:
	qw = *(*int32)(unsafe.Add(a, uint32(c)+524))
	qx = gQ * 72
	aO = qw + qx
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = jW
	*(*int32)(unsafe.Add(a, uint32(aO))) = -1
	PK = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = PK
	qy = 1
	*(*int32)(unsafe.Add(a, uint32(aO)+64)) = qy
	*(*int32)(unsafe.Add(a, uint32(aO)+60)) = gP
	*(*int32)(unsafe.Add(a, uint32(aO)+56)) = 3
	PL = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = PM
	PN = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(aO)+32)) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(aO)+40)) = PO
	PP = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(aO)+48)) = PP
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = gQ + qy
	if uint32(c6) <= uint32(jV) {
		goto l
	}
	gS = gQ + 2
	jZ = qx
	j0 = eJ + y + 20
	j1 = jV
	qz = qw
fS:
	j2 = *(*int32)(unsafe.Add(a, uint32(j0)))
	qA = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < qA {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = qA + 1
fT:
	gT = m.Env.Malloc(m, int32(48))
	a = m.M
	if gT == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = 2
	*(*int64)(unsafe.Add(a, uint32(gT)+8)) = base.I64_extend_i32_u(j1)
	e0 = m.G1
	PQ = *(*int64)(unsafe.Add(a, uint32(e0)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(aY))) = PQ
	PR = *(*int64)(unsafe.Add(a, uint32(e0)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(e0)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = PS
	PT = *(*int64)(unsafe.Add(a, uint32(e0)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(aY)+24)) = PT
	PU = *(*int64)(unsafe.Add(a, uint32(e0)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(aY)+32)) = PU
	Er = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if gS+-1 != Er {
		j5 = qz
		goto bb
	}
	gU = c + 520
	Es = m.G0
	c8 = Es - 16
	m.G0 = c8
	j3 = 4
	qB = *(*int32)(unsafe.Add(a, uint32(gU)))
	Et = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	qC = qB << 1
	if uint32(j3) < uint32(qC) {
		goto fU
	}
	j4 = j3
fV:
	Fn259(m, c8+j3, qB, Et, j4, 8, 72)
	a = m.M
	Eu = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if Eu != 1 {
		goto fW
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	Ew = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	Fn257(m, Ev, Ew)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	goto aG
dO:
	jY = qv
	goto dP
dQ:
	Eq = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	*(*int32)(unsafe.Add(a, uint32(gR))) = jY
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = Eq
	m.G0 = c7 + 16
	goto fX
bb:
	aP = j5 + jZ
	*(*int32)(unsafe.Add(a, uint32(aP+76))) = j2
	qD = 72
	*(*int32)(unsafe.Add(a, uint32(aP+qD))) = -1
	PV = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aP+80))) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(c)+728))
	PX = *(*int64)(unsafe.Add(a, uint32(c)+720))
	PY = *(*int64)(unsafe.Add(a, uint32(c)+712))
	PZ = *(*int64)(unsafe.Add(a, uint32(c)+704))
	P0 = *(*int64)(unsafe.Add(a, uint32(c)+696))
	j6 = 1
	*(*int32)(unsafe.Add(a, uint32(aP+136))) = j6
	*(*int32)(unsafe.Add(a, uint32(aP+132))) = gT
	*(*int32)(unsafe.Add(a, uint32(aP+128))) = 3
	*(*int64)(unsafe.Add(a, uint32(aP+88))) = P0
	*(*int64)(unsafe.Add(a, uint32(aP+96))) = PZ
	*(*int64)(unsafe.Add(a, uint32(aP+104))) = PY
	*(*int64)(unsafe.Add(a, uint32(aP+112))) = PX
	*(*int64)(unsafe.Add(a, uint32(aP+120))) = PW
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = gS
	qE = j1 + j6
	if c6 != qE {
		gS = gS + j6
		jZ = jZ + qD
		j0 = j0 + 4
		j1 = qE
		qz = j5
		goto fS
	}
	goto l
fY:
	Ey = *(*int32)(unsafe.Add(a, uint32(c)+524))
	j5 = Ey
	goto bb
fU:
	j4 = qC
	goto fV
fW:
	Ex = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	*(*int32)(unsafe.Add(a, uint32(gU))) = j4
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = Ex
	m.G0 = c8 + 16
	goto fY
ba:
	EA = *(*int32)(unsafe.Add(a, uint32(y+16+j9<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = EA
	EB = *(*int32)(unsafe.Add(a, uint32(gO+-72)+68))
	Fn1889(m, c+264, EB+8, c+80, l3)
	a = m.M
	ka = 1
	EC = *(*int32)(unsafe.Add(a, uint32(c)+264))
	switch EC + ka {
	case 0:
		goto fZ
	case 1:
		goto f0
	default:
	}
	P1 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P3
	P4 = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P5
	aj = c
	aZ = y
	a0 = w
	a1 = E
	goto g
fR:
	qG = c6 - e2
	if uint32(c6) < uint32(qG) {
		goto f1
	}
	qH = qG
f2:
	if uint32(qH) <= uint32(e1+-1) {
		goto l
	}
	qI = e1 + e2
	if uint32(c6) <= uint32(qI) {
		goto l
	}
	j8 = e1 + j7
	j9 = qI
	goto ba
f1:
	qH = 0
	goto f2
bc:
	j7 = j8 + ka
	e1 = 0
	e2 = j9 + ka
	goto fQ
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = q2
	goto bc
f3:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	EM = *(*int32)(unsafe.Add(a, uint32(c)+268))
	qM = *(*int32)(unsafe.Add(a, uint32(c)+272))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	EN = *(*int32)(unsafe.Add(a, uint32(c)+520))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if uint32(e3) <= uint32(EN-gX) {
		goto f4
	}
	gY = c + 520
	EO = m.G0
	da = EO - 16
	m.G0 = da
	ke = e3 + gX
	if uint32(e3) <= uint32(ke) {
		goto f5
	}
	qN = 0
	Fn257(m, qN, qN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	ED = *(*int32)(unsafe.Add(a, uint32(c)+268))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+348))
	EE = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if kb != EE {
		goto be
	}
	gW = c + 340
	EF = m.G0
	c9 = EF - 16
	m.G0 = c9
	kc = 4
	qJ = *(*int32)(unsafe.Add(a, uint32(gW)))
	EG = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	qK = qJ << 1
	if uint32(kc) < uint32(qK) {
		goto f6
	}
	kd = kc
f7:
	qL = 4
	Fn3040(m, c9+kc, qJ, EG, kd, qL, qL)
	a = m.M
	EH = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if EH != 1 {
		goto f8
	}
	EI = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	EJ = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	Fn257(m, EI, EJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	EL = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(EL+kb<<2))) = ED
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = kb + 1
	goto bc
f6:
	kd = qK
	goto f7
f8:
	EK = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	*(*int32)(unsafe.Add(a, uint32(gW))) = kd
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = EK
	m.G0 = c9 + 16
	goto be
bf:
	if EM == 0 {
		goto bd
	}
	m.Env.Free(m, qM)
	a = m.M
	goto bd
bg:
	qR = 72
	AE = base.I64_extend_i32_u(j8)
	qS = ki
	kj = qM
	kk = qQ + ki*qR
	qT = e3 * qR
f9:
	base.MemoryCopy(m, c+688, kj, int32(72))
	qU = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if qU == -1 {
		goto ga
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c)+752))
	if kl != qU {
		goto bh
	}
	EX = m.G0
	db = EX - 16
	m.G0 = db
	km = 4
	qV = *(*int32)(unsafe.Add(a, uint32(gV)))
	EY = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	qW = qV << 1
	if uint32(km) < uint32(qW) {
		goto gb
	}
	kn = km
gc:
	Fn259(m, db+km, qV, EY, kn, 8, 16)
	a = m.M
	EZ = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if EZ != 1 {
		goto gd
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(db)+8))
	E1 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	Fn257(m, E0, E1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	if e3 == 0 {
		q2 = gX
		goto bf
	}
	EW = *(*int32)(unsafe.Add(a, uint32(c)+524))
	ki = gX
	qQ = EW
	goto bg
ge:
	EU = *(*int32)(unsafe.Add(a, uint32(c)+524))
	EV = *(*int32)(unsafe.Add(a, uint32(c)+528))
	ki = EV
	qQ = EU
	goto bg
f5:
	kf = 4
	qO = *(*int32)(unsafe.Add(a, uint32(gY)))
	EP = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	qP = qO << 1
	if uint32(ke) < uint32(qP) {
		goto gf
	}
	kg = ke
gg:
	if uint32(kg) < uint32(kf) {
		goto gh
	}
	kh = kg
gi:
	Fn259(m, da+kf, qO, EP, kh, 8, 72)
	a = m.M
	EQ = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if EQ != 1 {
		goto gj
	}
	ER = *(*int32)(unsafe.Add(a, uint32(da)+8))
	ES = *(*int32)(unsafe.Add(a, uint32(da)+12))
	Fn257(m, ER, ES)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gf:
	kg = qP
	goto gg
gh:
	kh = kf
	goto gi
gj:
	ET = *(*int32)(unsafe.Add(a, uint32(da)+8))
	*(*int32)(unsafe.Add(a, uint32(gY))) = kh
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = ET
	m.G0 = da + 16
	goto ge
gk:
	q2 = q0
	goto bf
bi:
	g0 = 72
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = qY
	qZ = c + 616
	base.MemoryCopy(m, qZ, c+688, g0)
	base.MemoryCopy(m, kk, qZ, g0)
	q0 = qS + 1
	q1 = qT + -72
	if q1 != 0 {
		qS = q0
		kj = kj + g0
		kk = kk + g0
		qT = q1
		goto f9
	}
	goto gk
ga:
	gZ = m.Env.Malloc(m, int32(48))
	a = m.M
	if gZ == 0 {
		goto f3
	}
	*(*int64)(unsafe.Add(a, uint32(gZ)+8)) = AE
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+748)) = gZ
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = 3
	qY = 1
	goto bi
bh:
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+748))
	qX = E3 + kl<<4
	*(*int64)(unsafe.Add(a, uint32(qX)+8)) = AE
	*(*int32)(unsafe.Add(a, uint32(qX))) = 2
	qY = kl + 1
	goto bi
gb:
	kn = qW
	goto gc
gd:
	E2 = *(*int32)(unsafe.Add(a, uint32(db)+8))
	*(*int32)(unsafe.Add(a, uint32(gV))) = kn
	*(*int32)(unsafe.Add(a, uint32(gV)+4)) = E2
	m.G0 = db + 16
	goto bh
v:
	sz = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < sz {
		goto bj
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = sA
	if sA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bj:
	kK = *(*int32)(unsafe.Add(a, uint32(a3)+204))
	if kK == 0 {
		goto bk
	}
	sB = kK << 3
	if sB+kK == -17 {
		goto bk
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(a3)+200))
	m.Env.Free(m, Gu-sB+-8)
	a = m.M
bk:
	Fn1266(m, a3+520)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < sC {
		aR = a3
		bN = df
		bO = dg
		goto k
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = sD
	if sD != 0 {
		aR = a3
		bN = df
		bO = dg
		goto k
	}
	kL = a3
	kM = df
	kN = dg
	kO = di
	goto X
t:
	hb = eL + 72
	kF = gl
gl:
	if kF == 0 {
		goto ad
	}
	FY = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	if FY != 5 {
		hb = hb + 76
		kF = kF + -76
		goto gl
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(hb+-72)+68))
	Fn1889(m, e+616, FZ+8, e+392, l3)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, uint32(e)+616))
	switch F0 + 1 {
	case 0:
		goto gm
	case 1:
		goto gn
	default:
	}
	Q1 = *(*int64)(unsafe.Add(a, uint32(e)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(e)+640))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q2
	Q3 = *(*int64)(unsafe.Add(a, uint32(e)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q3
	Q4 = *(*int64)(unsafe.Add(a, uint32(e)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(e)+616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q5
	a3 = e
	df = ac
	dg = ad
	dh = R
	di = ae
	goto v
dE:
	FX = m.G1
	Fn167(m, FX+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	r8 = m.G1
	FV = m.G0
	bM = FV - 32
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = r8 + 50068
	FW = 1
	*(*uint16)(unsafe.Add(a, uint32(bM)+28)) = uint16(FW)
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = r8 + 495428
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = bM + 12
	Fn2771(m, bM+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	q9 = Cc
	goto dH
dJ:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = kp
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = kp
	Fa = m.Env.PyDict_Next(m, ra, c+492, c+616, c+688)
	a = m.M
	if Fa == kp {
		goto gp
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(c)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = Fb + -1
	P = *(*int32)(unsafe.Add(a, uint32(c)+616))
	rc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rc {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = rc + 1
gq:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+688))
	rd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rd {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = rd + 1
gr:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = Z
	re = 1
	Fn1965(m, c+352, c+456, re, 0)
	a = m.M
	Fc = *(*int32)(unsafe.Add(a, uint32(c)+352))
	switch Fc + re {
	case 0:
		goto gs
	case 1:
		goto gt
	default:
	}
	Qv = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Qy
	Qz = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qz
gu:
	rU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rU {
		goto bl
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = rV
	if rV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	rW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rW {
		goto bm
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rX
	if rX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bm:
	kE = *(*int32)(unsafe.Add(a, uint32(c)+488))
	rY = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < rY {
		a3 = c
		df = y
		dg = w
		dh = aQ
		di = E
		goto v
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = rZ
	if rZ != 0 {
		a3 = c
		df = y
		dg = w
		dh = aQ
		di = E
		goto v
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
	a3 = c
	df = y
	dg = w
	dh = aQ
	di = E
	goto v
w:
	FT = *(*int32)(unsafe.Add(a, uint32(c)+496))
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+488))
	FU = *(*int32)(unsafe.Add(a, uint32(r7)+8))
	if FT == FU {
		ra = r7
		goto dI
	}
	goto aE
bn:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto w
h:
	r5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < r5 {
		goto w
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = r6
	if r6 != 0 {
		goto w
	}
	goto bn
f:
	r3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r3 {
		goto h
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = r4
	if r4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto h
bo:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
ae:
	if ak == -2 {
		goto gv
	}
	if 4294967293 < uint32(ak+-1) {
		goto f
	}
	m.Env.Free(m, K)
	a = m.M
	goto f
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r0
	Fn1885(m, c+80)
	a = m.M
	goto ae
gw:
	r0 = al + 72
	goto bp
gt:
	rG = *(*int32)(unsafe.Add(a, uint32(c)+364))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	FJ = *(*int32)(unsafe.Add(a, uint32(c)+356))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = FJ
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g9
	rH = rG * 72
	rI = g9 + rH
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = rI
	if rG == 0 {
		kD = g9
		goto af
	}
	am = g9
	rJ = rH
gx:
	rK = *(*int32)(unsafe.Add(a, uint32(am+56)))
	if rK == -2 {
		goto gy
	}
	QA = *(*int64)(unsafe.Add(a, uint32(am+60)))
	*(*int64)(unsafe.Add(a, uint32(q8))) = QA
	FK = *(*int32)(unsafe.Add(a, uint32(am+68)))
	*(*int32)(unsafe.Add(a, uint32(q8)+8)) = FK
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = rK
	QB = *(*int64)(unsafe.Add(a, uint32(am)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = QB
	QC = *(*int64)(unsafe.Add(a, uint32(am)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = QC
	QD = *(*int64)(unsafe.Add(a, uint32(am)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = QD
	QE = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = QH
	rL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rL {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = rL + 1
gz:
	rM = c + 688
	Fn1969(m, rM, c+264, P)
	a = m.M
	Fn979(m, dY)
	a = m.M
	e4 = m.G1
	QI = *(*int64)(unsafe.Add(a, uint32(e4)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(dY)+32)) = QI
	QJ = *(*int64)(unsafe.Add(a, uint32(e4)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(dY)+24)) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(e4)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(dY)+16)) = QK
	QL = *(*int64)(unsafe.Add(a, uint32(e4)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(dY)+8)) = QL
	QM = *(*int64)(unsafe.Add(a, uint32(e4)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(dY))) = QM
	base.MemoryCopy(m, c+616, rM, int32(72))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+528))
	FL = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if kz != FL {
		goto bq
	}
	ha = c + 520
	FM = m.G0
	de = FM - 16
	m.G0 = de
	kA = 4
	rN = *(*int32)(unsafe.Add(a, uint32(ha)))
	FN = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	rO = rN << 1
	if uint32(kA) < uint32(rO) {
		goto gA
	}
	kB = kA
gB:
	Fn259(m, de+kA, rN, FN, kB, 8, 72)
	a = m.M
	FO = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if FO != 1 {
		goto gC
	}
	FP = *(*int32)(unsafe.Add(a, uint32(de)+8))
	FQ = *(*int32)(unsafe.Add(a, uint32(de)+12))
	Fn257(m, FP, FQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = g2
	K = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(c)+356))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = ak
	Fd = base.B2i32(ak != -2)
	if ak != -2 {
		rk = g2
		rl = K
		goto br
	}
	Fn1263(m, c+688, K)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(c)+696))
	ri = *(*int32)(unsafe.Add(a, uint32(c)+692))
	rj = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if rj == -1 {
		rk = rh
		rl = ri
		goto br
	}
	P6 = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P7
	P8 = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P8
	Fe = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Fe
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rh
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ri
	*(*int32)(unsafe.Add(a, uint32(l0))) = rj
	g8 = -2
ag:
	Fn1990(m, g8, K)
	a = m.M
	goto gu
gp:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+488))
	rf = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < rf {
		e = c
		ac = y
		ad = w
		R = aQ
		ae = E
		goto t
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = rg
	if rg != 0 {
		e = c
		ac = y
		ad = w
		R = aQ
		ae = E
		goto t
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
	e = c
	ac = y
	ad = w
	R = aQ
	ae = E
	goto t
br:
	Ff = Fn1966(m, c+200, rl, rk)
	a = m.M
	if Ff != 0 {
		goto ah
	}
	kr = gl
	g3 = eL + 72
gD:
	if kr == 0 {
		goto gE
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if rm&6 != 4 {
		kr = kr + -76
		g3 = g3 + 76
		goto gD
	}
	if rm != 4 {
		goto gF
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(g3+-72)+68))
	Fn1889(m, c+264, Fg+8, c+472, l3)
	a = m.M
	Fh = *(*int32)(unsafe.Add(a, uint32(c)+264))
	switch Fh + 1 {
	case 0:
		goto gG
	case 1:
		goto gH
	default:
	}
	Qe = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Qg
	Qh = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Qh
	Qi = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qi
	g8 = ak
	goto ag
gI:
	AJ = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = AM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = AM
	Qr = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Qr
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = AL
	Qs = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Qs
	*(*int64)(unsafe.Add(a, uint32(c)+708)) = AK
	Qt = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Qt
	*(*int64)(unsafe.Add(a, uint32(c)+716)) = AJ
	Qu = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Qu
	FI = *(*int32)(unsafe.Add(a, uint32(c)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = FI
	g8 = ak
	goto ag
gJ:
	rE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rE {
		goto f
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rF
	if rF == 0 {
		goto bo
	}
	goto f
gK:
	al = g6
	ry = rw
gL:
	rz = *(*int32)(unsafe.Add(a, uint32(al+56)))
	if rz == -2 {
		goto gw
	}
	Qj = *(*int64)(unsafe.Add(a, uint32(al+60)))
	*(*int64)(unsafe.Add(a, uint32(q7))) = Qj
	Fz = *(*int32)(unsafe.Add(a, uint32(al+68)))
	*(*int32)(unsafe.Add(a, uint32(q7)+8)) = Fz
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = rz
	Qk = *(*int64)(unsafe.Add(a, uint32(al)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(al)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+656)) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(al)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = Qm
	Qn = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = Qp
	Qq = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = Qq
	rA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rA {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = rA + 1
gM:
	Fn1969(m, c+688, c+616, P)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(c)+528))
	FA = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if kv != FA {
		goto bs
	}
	g7 = c + 520
	FB = m.G0
	dd = FB - 16
	m.G0 = dd
	kw = 4
	rB = *(*int32)(unsafe.Add(a, uint32(g7)))
	FC = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	rC = rB << 1
	if uint32(kw) < uint32(rC) {
		goto gN
	}
	kx = kw
gO:
	Fn259(m, dd+kw, rB, FC, kx, 8, 72)
	a = m.M
	FD = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if FD != 1 {
		goto gP
	}
	FE = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	FF = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	Fn257(m, FE, FF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	rv = *(*int32)(unsafe.Add(a, uint32(c)+276))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	Fy = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Fy
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g6
	rw = rv * 72
	rx = g6 + rw
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = rx
	if rv != 0 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = g6
	Fn1885(m, c+80)
	a = m.M
	goto ae
gG:
	Fu = *(*int32)(unsafe.Add(a, uint32(c)+268))
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	Fw = Fn1988(m, c+552, Fv)
	a = m.M
	Fn544(m, c+688, E, Fw, Fu)
	a = m.M
	P9 = *(*int64)(unsafe.Add(a, uint32(c)+688))
	if P9 != 1 {
		goto ae
	}
	AF = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = AI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = AI
	Qa = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Qa
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = AH
	Qb = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Qb
	*(*int64)(unsafe.Add(a, uint32(c)+708)) = AG
	Qc = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Qc
	*(*int64)(unsafe.Add(a, uint32(c)+716)) = AF
	Qd = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Qd
	Fx = *(*int32)(unsafe.Add(a, uint32(c)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Fx
	g8 = ak
	goto ag
ah:
	if ak == -2 {
		goto gJ
	}
	if ak < 1 {
		goto f
	}
	m.Env.Free(m, K)
	a = m.M
	goto f
gF:
	if ak != -2 {
		goto gQ
	}
	rt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741824 <= rt {
		g5 = K
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = rt + 1
	g5 = K
ai:
	ru = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ru {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ru + 1
gR:
	Fn544(m, c+688, aQ, g5, Z)
	a = m.M
	Ft = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if Ft != 0 {
		goto gI
	}
	goto ah
gE:
	if q9&255 != 1 {
		goto ah
	}
	rn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rn {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = rn + 1
gS:
	Fn1987(m, c+688, Z, P)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Fi = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if ks != Fi {
		goto bt
	}
	g4 = c + 520
	Fj = m.G0
	dc = Fj - 16
	m.G0 = dc
	kt = 4
	ro = *(*int32)(unsafe.Add(a, uint32(g4)))
	Fk = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	rp = ro << 1
	if uint32(kt) < uint32(rp) {
		goto gT
	}
	ku = kt
gU:
	Fn259(m, dc+kt, ro, Fk, ku, 8, 72)
	a = m.M
	Fl = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if Fl != 1 {
		goto gV
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	Fn = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	Fn257(m, Fm, Fn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fp = *(*int32)(unsafe.Add(a, uint32(c)+524))
	rq = 72
	base.MemoryCopy(m, Fp+ks*rq, c+688, rq)
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = ks + 1
	if ak == -2 {
		goto gW
	}
	if 4294967293 < uint32(ak+-1) {
		goto h
	}
	m.Env.Free(m, K)
	a = m.M
	goto h
gT:
	ku = rp
	goto gU
gV:
	Fo = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	*(*int32)(unsafe.Add(a, uint32(g4))) = ku
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = Fo
	m.G0 = dc + 16
	goto bt
gW:
	rr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rr {
		goto h
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rs
	if rs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto h
gQ:
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if Fq != 0 {
		Fr = Fn353(m, K, g2)
		a = m.M
		g5 = Fr
		goto ai
	}
	Fs = Fn1968(m, K, g2)
	a = m.M
	g5 = Fs
	goto ai
bs:
	ky = 72
	FH = *(*int32)(unsafe.Add(a, uint32(c)+524))
	base.MemoryCopy(m, FH+kv*ky, c+688, ky)
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = kv + 1
	rD = ry + -72
	if rD == 0 {
		r0 = rx
		goto bp
	}
	al = al + ky
	ry = rD
	goto gL
gN:
	kx = rC
	goto gO
gP:
	FG = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	*(*int32)(unsafe.Add(a, uint32(g7))) = kx
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = FG
	m.G0 = dd + 16
	goto bs
af:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kD
	Fn1885(m, c+80)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rQ {
		goto bu
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = rR
	if rR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bu:
	rS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rS {
		goto w
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rT
	if rT == 0 {
		goto bn
	}
	goto w
gy:
	kD = am + 72
	goto af
gX:
	kD = rI
	goto af
bq:
	kC = 72
	FS = *(*int32)(unsafe.Add(a, uint32(c)+524))
	base.MemoryCopy(m, FS+kz*kC, c+616, kC)
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = kz + 1
	rP = rJ + -72
	if rP != 0 {
		am = am + kC
		rJ = rP
		goto gx
	}
	goto gX
gA:
	kB = rO
	goto gB
gC:
	FR = *(*int32)(unsafe.Add(a, uint32(de)+8))
	*(*int32)(unsafe.Add(a, uint32(ha))) = kB
	*(*int32)(unsafe.Add(a, uint32(ha)+4)) = FR
	m.G0 = de + 16
	goto bq
gv:
	r1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < r1 {
		goto f
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = r2
	if r2 != 0 {
		goto f
	}
	goto bo
ad:
	Gb = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if Gb == 0 {
		goto gY
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(e)+528))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Gc
	QS = *(*int64)(unsafe.Add(a, uint32(e)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = QS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	sc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sc {
		goto bv
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = sd
	if sd != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bv:
	kI = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if kI == 0 {
		goto bw
	}
	se = kI << 3
	if se+kI == -17 {
		goto bw
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(e)+200))
	m.Env.Free(m, Gd-se+-8)
	a = m.M
bw:
	sf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < sf {
		goto bx
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = sg
	if sg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bx:
	sh = *(*int32)(unsafe.Add(a, uint32(e)+344))
	si = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if si == 0 {
		goto gZ
	}
	sj = si
	kJ = sh
g0:
	Ge = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(kJ)))
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[6])))
	if 0 < Gf {
		goto g1
	}
	Fn224(m, hd)
	a = m.M
aj:
	sm = sj + -1
	if sm != 0 {
		sj = sm
		kJ = kJ + 4
		goto g0
	}
gZ:
	Gg = *(*int32)(unsafe.Add(a, uint32(e)+340))
	if Gg == 0 {
		goto by
	}
	m.Env.Free(m, sh)
	a = m.M
by:
	if ac == 0 {
		goto ak
	}
	sv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < sv {
		goto ak
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = sw
	if sw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	if ad == 0 {
		V = e
		goto b
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < sx {
		V = e
		goto b
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = sy
	if sy != 0 {
		V = e
		goto b
	}
	sO = e
	sP = ad
	goto aD
gn:
	F9 = *(*int32)(unsafe.Add(a, uint32(e)+628))
	kH = *(*int32)(unsafe.Add(a, uint32(e)+624))
	Ga = *(*int32)(unsafe.Add(a, uint32(e)+620))
	*(*int32)(unsafe.Add(a, uint32(e)+696)) = Ga
	*(*int32)(unsafe.Add(a, uint32(e)+688)) = kH
	*(*int32)(unsafe.Add(a, uint32(e)+692)) = kH
	*(*int32)(unsafe.Add(a, uint32(e)+700)) = kH + F9*72
	Fn2069(m, e+520, e+688)
	a = m.M
	goto ad
gm:
	hc = *(*int32)(unsafe.Add(a, uint32(e)+620))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = hc
	F1 = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(F1)+87)))
	if F2&32 != 0 {
		goto g2
	}
	F3 = m.G14
	r9 = *(*int32)(unsafe.Add(a, uint32(F3)))
	if 1073741823 < r9 {
		goto g3
	}
	F4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(F4))) = r9 + 1
g3:
	F5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = F5
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = hc
	kG = m.G1
	F6 = m.G0
	a2 = F6 - 32
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(a2))) = kG + 475794
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = kG + 492816
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = e + 264
	sa = m.G2
	AN = 32
	sb = 8
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = base.I64_extend_i32_u(sa+28)<<(uint(AN)%64) | base.I64_extend_i32_u(a2+sb)
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = base.I64_extend_i32_u(sa+sb)<<(uint(AN)%64) | base.I64_extend_i32_u(a2)
	F7 = m.G1
	Fn217(m, F7+3518, a2+16, kG+492896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g2:
	Fn1035(m, e+688, ae, hc)
	a = m.M
	QN = *(*int64)(unsafe.Add(a, uint32(e)+688))
	if QN == 1 {
		AO = *(*int64)(unsafe.Add(a, uint32(e)+720))
		*(*int64)(unsafe.Add(a, uint32(e)+288)) = AO
		AP = *(*int64)(unsafe.Add(a, uint32(e)+712))
		*(*int64)(unsafe.Add(a, uint32(e)+280)) = AP
		AQ = *(*int64)(unsafe.Add(a, uint32(e)+704))
		*(*int64)(unsafe.Add(a, uint32(e)+272)) = AQ
		AR = *(*int64)(unsafe.Add(a, uint32(e)+696))
		*(*int64)(unsafe.Add(a, uint32(e)+264)) = AR
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+692)) = AR
		QO = *(*int64)(unsafe.Add(a, uint32(e)+688))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = QO
		*(*int64)(unsafe.Add(a, uint32(e)+700)) = AQ
		QP = *(*int64)(unsafe.Add(a, uint32(e)+696))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = QP
		*(*int64)(unsafe.Add(a, uint32(e)+708)) = AP
		QQ = *(*int64)(unsafe.Add(a, uint32(e)+704))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = QQ
		*(*int64)(unsafe.Add(a, uint32(e)+716)) = AO
		QR = *(*int64)(unsafe.Add(a, uint32(e)+712))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = QR
		F8 = *(*int32)(unsafe.Add(a, uint32(e)+720))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F8
		Fn398(m, e+80)
		a = m.M
		a3 = e
		df = ac
		dg = ad
		dh = R
		di = ae
		goto v
	}
	Fn398(m, e+80)
	a = m.M
	goto ad
gY:
	Gh = m.G1
	Fn412(m, e+688, e+340, Gh+492912)
	a = m.M
	Gi = *(*int32)(unsafe.Add(a, uint32(e)+688))
	if Gi != 1 {
		goto g4
	}
	AS = *(*int64)(unsafe.Add(a, uint32(e)+720))
	*(*int64)(unsafe.Add(a, uint32(e)+288)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(e)+712))
	*(*int64)(unsafe.Add(a, uint32(e)+280)) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(e)+704))
	*(*int64)(unsafe.Add(a, uint32(e)+272)) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(e)+696))
	*(*int64)(unsafe.Add(a, uint32(e)+264)) = AV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+692)) = AV
	QT = *(*int64)(unsafe.Add(a, uint32(e)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = QT
	*(*int64)(unsafe.Add(a, uint32(e)+700)) = AU
	QU = *(*int64)(unsafe.Add(a, uint32(e)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = QU
	*(*int64)(unsafe.Add(a, uint32(e)+708)) = AT
	QV = *(*int64)(unsafe.Add(a, uint32(e)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = QV
	*(*int64)(unsafe.Add(a, uint32(e)+716)) = AS
	QW = *(*int64)(unsafe.Add(a, uint32(e)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = QW
	Gj = *(*int32)(unsafe.Add(a, uint32(e)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Gj
	sn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sn {
		goto bz
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = so
	if so != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bz:
	Gk = *(*int32)(unsafe.Add(a, uint32(e)+200))
	Gl = *(*int32)(unsafe.Add(a, uint32(e)+204))
	Fn2070(m, Gk, Gl)
	a = m.M
	Fn1266(m, e+520)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < sp {
		bj = e
		bk = ac
		bl = ad
		goto m
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = sq
	if sq != 0 {
		bj = e
		bk = ac
		bl = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bj = e
	bk = ac
	bl = ad
	goto m
g1:
	sk = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < sk {
		goto aj
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = sl
	if sl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	goto aj
g4:
	Gm = *(*int32)(unsafe.Add(a, uint32(e)+692))
	Fn1989(m, e+616, Gm, ae)
	a = m.M
	Gn = *(*int32)(unsafe.Add(a, uint32(e)+616))
	if Gn != 1 {
		goto g5
	}
	AW = *(*int64)(unsafe.Add(a, uint32(e)+648))
	*(*int64)(unsafe.Add(a, uint32(e)+288)) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(e)+640))
	*(*int64)(unsafe.Add(a, uint32(e)+280)) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(e)+632))
	*(*int64)(unsafe.Add(a, uint32(e)+272)) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(e)+624))
	*(*int64)(unsafe.Add(a, uint32(e)+264)) = AZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+692)) = AZ
	QX = *(*int64)(unsafe.Add(a, uint32(e)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = QX
	*(*int64)(unsafe.Add(a, uint32(e)+700)) = AY
	QY = *(*int64)(unsafe.Add(a, uint32(e)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = QY
	*(*int64)(unsafe.Add(a, uint32(e)+708)) = AX
	QZ = *(*int64)(unsafe.Add(a, uint32(e)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = QZ
	*(*int64)(unsafe.Add(a, uint32(e)+716)) = AW
	Q0 = *(*int64)(unsafe.Add(a, uint32(e)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Q0
	Go = *(*int32)(unsafe.Add(a, uint32(e)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Go
	sr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sr {
		goto bA
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ss
	if ss != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bA:
	Gp = *(*int32)(unsafe.Add(a, uint32(e)+200))
	Gq = *(*int32)(unsafe.Add(a, uint32(e)+204))
	Fn2070(m, Gp, Gq)
	a = m.M
	Fn1266(m, e+520)
	a = m.M
	bj = e
	bk = ac
	bl = ad
	goto m
g5:
	Gr = *(*int32)(unsafe.Add(a, uint32(e)+620))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Gr
	st = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < st {
		goto bB
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = su
	if su != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bB:
	Gs = *(*int32)(unsafe.Add(a, uint32(e)+200))
	Gt = *(*int32)(unsafe.Add(a, uint32(e)+204))
	Fn2070(m, Gs, Gt)
	a = m.M
	Fn1266(m, e+520)
	a = m.M
	goto by
dD:
	sH = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < sH {
		goto W
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = sI
	if sI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
	goto W
bC:
	z4 = m.G1
	NS = m.G0
	cj = NS - 32
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = z4 + 50068
	NT = 1
	*(*uint16)(unsafe.Add(a, uint32(cj)+28)) = uint16(NT)
	*(*int32)(unsafe.Add(a, uint32(cj)+24)) = z4 + 495428
	*(*int32)(unsafe.Add(a, uint32(cj)+20)) = cj + 12
	Fn2771(m, cj+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	z2 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < z2 {
		goto bD
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = z3
	if z3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bD:
	if n6 != 0 {
		bm = iO
		goto s
	}
	aW = iO
	goto C
aA:
	wP = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if wP == 0 {
		goto g6
	}
	Uj = *(*int64)(unsafe.Add(a, uint32(d)+240))
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(d)+232))
	*(*int64)(unsafe.Add(a, uint32(d)+296)) = Uk
	Ul = *(*int64)(unsafe.Add(a, uint32(d)+224))
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(d)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = Um
	Un = *(*int64)(unsafe.Add(a, uint32(d)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(d)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = Uo
	*(*uint8)(unsafe.Add(a, uint32(d)+316)) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = d + 68
	Lq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	switch Lq {
	default:
	case 1:
		goto g7
	case 2:
		goto g8
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	mK = *(*int32)(unsafe.Add(a, uint32(wQ)))
	wR = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741824 <= wR {
		fv = mK
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(mK))) = wR + 1
	Lr = *(*int32)(unsafe.Add(a, uint32(wQ)))
	fv = Lr
g9:
	mL = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = mL
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = mL
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = fv
	Ls = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if mL != Ls {
		goto bE
	}
	mM = d + 708
	fw = d + 696
	ec = d + 632
	wS = d + 748
	wT = fv
	dB = mI
	hZ = mJ
	bZ = hY
ha:
	Lt = *(*int32)(unsafe.Add(a, uint32(d)+484))
	if Lt == -1 {
		goto hb
	}
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+616)) = mN
	*(*int32)(unsafe.Add(a, uint32(d)+688)) = mN
	Lu = m.Env.PyDict_Next(m, wT, d+476, d+616, d+688)
	a = m.M
	if Lu == mN {
		goto hc
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(d)+484))
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = Lv + -1
	H = *(*int32)(unsafe.Add(a, uint32(d)+616))
	wU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < wU {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = wU + 1
hd:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+688))
	wV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < wV {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = wV + 1
he:
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = H
	Fn1965(m, d+688, d+456, 1, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+700))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+692))
	mO = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if mO != -1 {
		goto hf
	}
	Lw = base.B2i32(ed == -2)
	if Lw == 0 {
		goto hg
	}
	Fn1263(m, d+688, S)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+696))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+692))
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if h0 == -1 {
		goto hh
	}
	Up = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+624)) = Uq
	Lx = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+632)) = Lx
	mP = *(*int32)(unsafe.Add(a, uint32(d)+704))
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+700))
	wW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < wW {
		eC = h0
		eD = mP
		eE = b0
		eF = mQ
		eG = b1
		goto al
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = wX
	if wX != 0 {
		eC = h0
		eD = mP
		eE = b0
		eF = mQ
		eG = b1
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	eC = h0
	eD = mP
	eE = b0
	eF = mQ
	eG = b1
al:
	zt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < zt {
		goto bF
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = zu
	if zu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bF:
	zv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < zv {
		goto bG
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = zw
	if zw != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bG:
	nW = *(*int32)(unsafe.Add(a, uint32(d)+472))
	zx = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < zx {
		goto bH
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = zy
	if zy != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
bH:
	nX = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if nX == 0 {
		f1 = eC
		f2 = eD
		f3 = eE
		f4 = eF
		f5 = eG
		goto F
	}
	zz = nX << 3
	if zz+nX == -17 {
		f1 = eC
		f2 = eD
		f3 = eE
		f4 = eF
		f5 = eG
		goto F
	}
	zA = eC
	zB = eD
	zC = zz
	zD = eE
	zE = eF
	zF = eG
hi:
	NA = *(*int32)(unsafe.Add(a, uint32(d)+264))
	m.Env.Free(m, NA-zC+-8)
	a = m.M
	f1 = zA
	f2 = zB
	f3 = zD
	f4 = zE
	f5 = zF
F:
	NB = *(*int32)(unsafe.Add(a, uint32(d)+632))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = NB
	Wn = *(*int64)(unsafe.Add(a, uint32(d)+624))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = Wo
	iJ = f1
	nY = f2
	nZ = f3
	n0 = f4
	n1 = f5
bI:
	Wp = *(*int64)(unsafe.Add(a, uint32(d)+520))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = Wp
	Wq = *(*int64)(unsafe.Add(a, uint32(d)+528))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = Wq
	NC = *(*int32)(unsafe.Add(a, uint32(d)+536))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = NC
	if iJ != -1 {
		zV = iJ
		zW = nY
		zX = nZ
		zY = n0
		zZ = n1
		goto bJ
	}
g6:
	ND = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if ND == 0 {
		goto hj
	}
	NE = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = NE
	Wr = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = Wr
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	zG = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < zG {
		goto bK
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = zH
	if zH != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bK:
	zI = *(*int32)(unsafe.Add(a, uint32(d)+60))
	zJ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if zJ == 0 {
		goto hk
	}
	zK = zJ
	n2 = zI
hl:
	NF = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(n2)))
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[6])))
	if 0 < NG {
		goto hm
	}
	Fn224(m, iK)
	a = m.M
am:
	zN = zK + -1
	if zN != 0 {
		zK = zN
		n2 = n2 + 4
		goto hl
	}
hk:
	NH = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if NH == 0 {
		goto bL
	}
	m.Env.Free(m, zI)
	a = m.M
bL:
	NQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(NQ) < 2 {
		V = d
		goto b
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	zR = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < zR {
		goto bM
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = zS
	if zS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
bM:
	iL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iL == 0 {
		V = d
		goto b
	}
	zT = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < zT {
		V = d
		goto b
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = zU
	if zU != 0 {
		V = d
		goto b
	}
	Af = d
	Ag = iL
	goto ax
hn:
	z = f
	d = b
	mI = aA
	bY = bP
	fu = Gz
	mJ = aB
	hY = aC
	goto aA
dl:
	sZ = sY
	goto dm
dn:
	s0 = 0
	goto do
dp:
	s1 = e6
	goto dq
e:
	wO = v + 76
	if wO != GA {
		v = wO
		N = aA
		G = aB
		B = aC
		goto dj
	}
	goto hn
c:
	wM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < wM {
		aA = W
		aB = X
		aC = Y
		goto e
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = wN
	if wN != 0 {
		aA = W
		aB = X
		aC = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aA = W
	aB = X
	aC = Y
	goto e
T:
	GN = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if GN != 1 {
		goto an
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if e7 == 0 {
		goto an
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	GO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch GO {
	default:
	case 1:
		goto ho
	case 2:
		goto hp
	}
	GU = *(*int32)(unsafe.Add(a, uint32(kV)))
	Fn610(m, b+616, e7, GU)
	a = m.M
	GV = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if GV != 0 {
		goto hq
	}
	GW = *(*int32)(unsafe.Add(a, uint32(b)+620))
	hi = GW
bN:
	if hi != 0 {
		kX = -1
		kY = e7
		kZ = hi
		goto ao
	}
an:
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+72)))
	switch GX {
	case 0, 1, 3:
		goto hr
	default:
		aA = N
		aB = G
		aC = B
		goto e
	case 5:
		goto hs
	}
dr:
	GI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	GJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	kU = GJ
	s2 = GI
	goto ds
dt:
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = 0
	GL = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if GL == 0 {
		goto T
	}
	Fn2072(m, b+688, b+472, GB)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if s4 == -2 {
		goto T
	}
	Q9 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q9
	Ra = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Rb
	GM = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = GM
	tP = s4
	goto du
ht:
	tO = m.G1
	Fn217(m, tO+211140, 81, tO+492848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1964(m, b+120, hs)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < tL {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(kS))) = tL + 1
hu:
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(an)+32)) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = Se
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(an))) = Sf
	lh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if lh != H5 {
		goto bO
	}
	ht = b + 68
	H6 = m.G0
	dp = H6 - 16
	m.G0 = dp
	li = 4
	tM = *(*int32)(unsafe.Add(a, uint32(ht)))
	H7 = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	tN = tM << 1
	if uint32(li) < uint32(tN) {
		goto hv
	}
	lj = li
hw:
	Fn259(m, dp+li, tM, H7, lj, 8, 72)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if H8 != 1 {
		goto hx
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	Ia = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	Fn257(m, H9, Ia)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	hs = e6
	goto G
ap:
	tI = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(tI) < 2 {
		goto hy
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	H4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	tJ = H3
	tK = H4
hz:
	if tJ != 0 {
		hs = tK
		goto G
	}
	goto bP
hA:
	fc = m.G1
	R6 = *(*int64)(unsafe.Add(a, uint32(fc)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(fc)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R7
	R8 = *(*int64)(unsafe.Add(a, uint32(fc)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(fc)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(fc)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Sa
	if kT != 0 {
		goto ap
	}
	hs = e6
	goto G
hB:
	fb = m.G1
	R1 = *(*int64)(unsafe.Add(a, uint32(fb)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(fb)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(fb)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(fb)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R4
	R5 = *(*int64)(unsafe.Add(a, uint32(fb)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R5
	if kT != 0 {
		goto ap
	}
	hs = e6
	goto G
hC:
	fa = m.G1
	RW = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R0
	if kT != 0 {
		goto ap
	}
	goto bP
bQ:
	tG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tG {
		goto j
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tH
	if tH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto j
hD:
	RR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = RU
	RV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = RV
	goto bQ
hE:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hF:
	H1 = m.G1
	H2 = m.G1
	Fn217(m, H2+206009, 145, H1+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hG:
	Fn193(m, hl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	switch s8 {
	case 0:
		goto hA
	case 1:
		goto hB
	default:
		goto ht
	case 3:
		goto hC
	}
hI:
	H0 = m.G1
	Fn167(m, H0+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	tE = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tE {
		aA = dm
		aB = dn
		aC = do
		goto e
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tF
	if tF != 0 {
		aA = dm
		aB = dn
		aC = do
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	aA = dm
	aB = dn
	aC = do
	goto e
hJ:
	HG = *(*int32)(unsafe.Add(a, uint32(b)+268))
	tk = *(*int32)(unsafe.Add(a, uint32(b)+272))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	HH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(e9) <= uint32(HH-hn) {
		goto hK
	}
	ho = b + 68
	HI = m.G0
	dk = HI - 16
	m.G0 = dk
	k4 = e9 + hn
	if uint32(e9) <= uint32(k4) {
		goto hL
	}
	tl = 0
	Fn257(m, tl, tl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hM:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bT
	Ho = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(Ho)+87)))
	if Hp&32 != 0 {
		goto hN
	}
	Hq = m.G14
	td = *(*int32)(unsafe.Add(a, uint32(Hq)))
	if 1073741823 < td {
		goto hO
	}
	Hr = m.G14
	*(*int32)(unsafe.Add(a, uint32(Hr))) = td + 1
hO:
	Hs = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = Hs
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bT
	k3 = m.G1
	Ht = m.G0
	a6 = Ht - 32
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(a6))) = k3 + 475794
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = k3 + 492816
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = b + 688
	te = m.G2
	A4 = 32
	tf = 8
	*(*int64)(unsafe.Add(a, uint32(a6)+24)) = base.I64_extend_i32_u(te+28)<<(uint(A4)%64) | base.I64_extend_i32_u(a6+tf)
	*(*int64)(unsafe.Add(a, uint32(a6)+16)) = base.I64_extend_i32_u(te+tf)<<(uint(A4)%64) | base.I64_extend_i32_u(a6)
	Hu = m.G1
	Fn217(m, Hu+3518, a6+16, k3+492864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hr:
	Ha = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Hb = *(*int32)(unsafe.Add(a, uint32(v)+60))
	Hc = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn1963(m, b+688, Ha+8, Hb, Hc, af)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(b)+692))
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if s7 == -1 {
		goto hP
	}
	RB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = RD
	RE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = RE
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(f))) = s7
	goto j
hs:
	G8 = *(*int32)(unsafe.Add(a, uint32(v)+68))
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bS
	Fn1889(m, b+264, G8+8, b+488, af)
	a = m.M
	G9 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch G9 + 1 {
	case 0:
		goto hM
	case 1:
		goto hJ
	default:
		goto hD
	}
ao:
	G7 = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = G7
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Ry
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = RA
	lk = kX
	aa = kY
	A = kZ
	goto dv
bR:
	Rv = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Rv
	Rw = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Rx
	G3 = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = G3
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	G5 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	kX = 1
	kY = G4
	kZ = G5
	goto ao
hQ:
	Rn = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = Rn
	Ro = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = Ro
	Rp = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = Rp
	Rq = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(a4))) = Rr
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = Rs
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(a4)+24)) = Ru
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(a4)+32)) = GZ
	goto bR
hq:
	Rf = *(*int64)(unsafe.Add(a, uint32(hf)+24))
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = Rf
	Rg = *(*int64)(unsafe.Add(a, uint32(hf)+16))
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(hf)+8))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = Rh
	Ri = *(*int64)(unsafe.Add(a, uint32(hf)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(a4))) = Rj
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = Rk
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(a4)+24)) = Rm
	GY = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(a4)+32)) = GY
	goto bR
ho:
	Fn1956(m, b+688, e7, kV)
	a = m.M
	GS = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if GS != 0 {
		goto hQ
	}
	GT = *(*int32)(unsafe.Add(a, uint32(b)+692))
	hi = GT
	goto bN
hp:
	GP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if kV != 0 {
		goto hR
	}
	s5 = 0
hS:
	Fn1957(m, b+264, e7, GP, s5)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if kW != -1 {
		goto hT
	}
	hi = s6
	goto bN
hR:
	s5 = GD
	goto hS
hT:
	Rc = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Rd
	Re = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Re
	GQ = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = GQ
	if kW == -2 {
		goto an
	}
	GR = *(*int32)(unsafe.Add(a, uint32(b)+272))
	kX = kW
	kY = s6
	kZ = GR
	goto ao
hP:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+72)))
	if hj == 0 {
		goto hH
	}
	if uint32(s8) < 2 {
		goto hU
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(v)+56))
	Fn576(m, b+688, bP, Hd, hj)
	a = m.M
	He = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if He == 0 {
		aA = N
		aB = G
		aC = B
		goto e
	}
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A3
	s9 = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s9
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = A3
	RF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = RF
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = A2
	RG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = RG
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = A1
	RH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = RH
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = A0
	RI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = RI
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Hf
	wI = b
	wJ = s9
	wK = bP
	goto dx
hU:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k0 != Hg {
		goto bS
	}
	hk = b + 56
	Hh = m.G0
	dj = Hh - 16
	m.G0 = dj
	k1 = 4
	ta = *(*int32)(unsafe.Add(a, uint32(hk)))
	Hi = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	tb = ta << 1
	if uint32(k1) < uint32(tb) {
		goto hV
	}
	k2 = k1
hW:
	tc = 4
	Fn3040(m, dj+k1, ta, Hi, k2, tc, tc)
	a = m.M
	Hj = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if Hj != 1 {
		goto hX
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	Hl = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	Fn257(m, Hk, Hl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(Hn+k0<<2))) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k0 + 1
	aA = N
	aB = G
	aC = B
	goto e
hV:
	k2 = tb
	goto hW
hX:
	Hm = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	*(*int32)(unsafe.Add(a, uint32(hk))) = k2
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = Hm
	m.G0 = dj + 16
	goto bS
hN:
	Hv = m.Env.PyDict_Update(m, bP, bT)
	a = m.M
	if -1 < Hv {
		goto hY
	}
	e8 = b + 696
	hl = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if hl == 0 {
		goto hZ
	}
	Hw = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	Hy = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[53])))
	if Hy == 2 {
		goto h0
	}
	Fn187(m, b+767)
	a = m.M
h0:
	Hz = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[54])))
	if Hx == HA {
		goto hG
	}
	hm = b + 696
	tg = 0
	HB = m.G0
	th = 48
	ag = HB - th
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = hl
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+8)) = uint8(tg)
	*(*uint8)(unsafe.Add(a, uint32(ag)+36)) = uint8(tg)
	HC = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+47)) = uint8(HC)
	Fn3039(m, ag+36, ag+47)
	a = m.M
	RJ = *(*int64)(unsafe.Add(a, uint32(ag)+32))
	*(*int64)(unsafe.Add(a, uint32(hm)+24)) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(hm)+16)) = RK
	RL = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(hm)+8)) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(hm))) = RM
	m.G0 = ag + th
h1:
	A5 = *(*int64)(unsafe.Add(a, uint32(e8)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(e8)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(e8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(e8)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A8
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = A8
	RN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = RN
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = A7
	RO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = RO
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = A6
	RP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = RP
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = A5
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = RQ
	HD = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = HD
	Fn398(m, b+408)
	a = m.M
	goto bQ
hY:
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[6])))
	if 0 < HF {
		goto h2
	}
	Fn224(m, bT)
	a = m.M
	dm = N
	dn = G
	do = B
	goto x
hZ:
	Fn189(m, e8)
	a = m.M
	goto h1
h2:
	ti = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ti {
		dm = N
		dn = G
		do = B
		goto x
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tj
	if tj != 0 {
		dm = N
		dn = G
		do = B
		goto x
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	dm = N
	dn = G
	do = B
	goto x
bT:
	if HG == 0 {
		goto h3
	}
	m.Env.Free(m, tk)
	a = m.M
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lg
	dm = tC
	dn = lg
	do = tD
	goto x
bU:
	tp = 72
	k9 = to + k8*tp
	la = tk
	tq = k8
	tr = e9 * tp
h4:
	base.MemoryCopy(m, b+688, la, int32(72))
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[6])))
	if HS <= 0 {
		goto hF
	}
	hp = *(*int32)(unsafe.Add(a, uint32(v)+56))
	ts = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < ts {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = ts + 1
h5:
	lb = *(*int32)(unsafe.Add(a, uint32(v)+64))
	lc = *(*int32)(unsafe.Add(a, uint32(v)+60))
	tt = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if tt == -1 {
		goto h6
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if ld != tt {
		goto bV
	}
	HT = m.G0
	dl = HT - 16
	m.G0 = dl
	le = 4
	tu = *(*int32)(unsafe.Add(a, uint32(av)))
	HU = *(*int32)(unsafe.Add(a, uint32(av)+4))
	tv = tu << 1
	if uint32(le) < uint32(tv) {
		goto h7
	}
	lf = le
h8:
	Fn259(m, dl+le, tu, HU, lf, 8, 16)
	a = m.M
	HV = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if HV != 1 {
		goto h9
	}
	HW = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	HX = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	Fn257(m, HW, HX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	if e9 == 0 {
		tC = N
		lg = hn
		tD = B
		goto bT
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	to = HQ
	k8 = hn
	goto bU
ia:
	HO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	to = HO
	k8 = HP
	goto bU
hL:
	k5 = 4
	tm = *(*int32)(unsafe.Add(a, uint32(ho)))
	HJ = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	tn = tm << 1
	if uint32(k4) < uint32(tn) {
		goto ib
	}
	k6 = k4
ic:
	if uint32(k6) < uint32(k5) {
		goto id
	}
	k7 = k6
ie:
	Fn259(m, dk+k5, tm, HJ, k7, 8, 72)
	a = m.M
	HK = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if HK != 1 {
		goto ig
	}
	HL = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	HM = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	Fn257(m, HL, HM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ib:
	k6 = tn
	goto ic
id:
	k7 = k5
	goto ie
ig:
	HN = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	*(*int32)(unsafe.Add(a, uint32(ho))) = k7
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = HN
	m.G0 = dk + 16
	goto ia
ih:
	tC = lb
	lg = tA
	tD = lc
	goto bT
bW:
	hr = 72
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ty
	tz = b + 616
	base.MemoryCopy(m, tz, b+688, hr)
	base.MemoryCopy(m, k9, tz, hr)
	tA = tq + 1
	tB = tr + -72
	if tB != 0 {
		k9 = k9 + hr
		la = la + hr
		tq = tA
		tr = tB
		goto h4
	}
	goto ih
h6:
	d1 = m.Env.Malloc(m, int32(48))
	a = m.M
	if d1 == 0 {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(d1)+12)) = lb
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = lc
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = hp
	tx = 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = tx
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 3
	ty = tx
	goto bW
bV:
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+748))
	hq = HZ + ld<<4
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = lb
	*(*int32)(unsafe.Add(a, uint32(hq)+8)) = lc
	*(*int32)(unsafe.Add(a, uint32(hq)+4)) = hp
	tw = 1
	*(*int32)(unsafe.Add(a, uint32(hq))) = tw
	ty = ld + tw
	goto bW
h7:
	lf = tv
	goto h8
h9:
	HY = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = lf
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = HY
	m.G0 = dl + 16
	goto bV
hy:
	tJ = tI
	tK = v + 4
	goto hz
bO:
	Ic = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7 = Ic + lh*72
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = kS
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = Sg
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(a7)+56)) = Sh
	Id = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = Id
	Si = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = Si
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(a7)+24)) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(a7)+32)) = Sk
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(a7)+40)) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(a7)+48)) = Sm
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lh + 1
	aA = N
	aB = G
	aC = B
	goto e
hv:
	lj = tN
	goto hw
hx:
	Ib = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	*(*int32)(unsafe.Add(a, uint32(ht))) = lj
	*(*int32)(unsafe.Add(a, uint32(ht)+4)) = Ib
	m.G0 = dp + 16
	goto bO
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = A
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Ih == 0 {
		goto ii
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	Ij = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	Fn1958(m, b+200, Ii, Ij)
	a = m.M
ii:
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(v)+72)))
	switch Ik {
	default:
	case 2:
		goto ij
	case 3:
		goto ik
	case 4:
		goto il
	case 5:
		goto im
	}
	Il = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Fn1889(m, b+264, Il+8, b+472, af)
	a = m.M
	Im = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch Im + 1 {
	case 0:
		goto in
	case 1:
		goto io
	default:
	}
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Sv
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Sy
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = Sz
i:
	wG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < wG {
		goto j
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = wH
	if wH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto j
bX:
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wF = 72
	base.MemoryCopy(m, Lo+lx*wF, b+688, wF)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lx + 1
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if Lp == -1 {
		W = N
		X = G
		Y = B
		goto c
	}
	Fn1259(m, b+264)
	a = m.M
	W = N
	X = G
	Y = B
	goto c
n:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+488))
	wD = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < wD {
		goto i
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = wE
	if wE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
	goto i
bY:
	wz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < wz {
		goto bZ
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = wA
	if wA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bZ:
	wB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < wB {
		goto n
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = wC
	if wC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto n
ip:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bX
	K6 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(K6)+87)))
	if K7&32 != 0 {
		goto iq
	}
	K8 = m.G14
	ws = *(*int32)(unsafe.Add(a, uint32(K8)))
	if 1073741823 < ws {
		goto ir
	}
	K9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(K9))) = ws + 1
ir:
	La = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = La
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bX
	mG = m.G1
	Lb = m.G0
	a8 = Lb - 32
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(a8))) = mG + 475794
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = mG + 492816
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b + 688
	wt = m.G2
	Bl = 32
	wu = 8
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = base.I64_extend_i32_u(wt+28)<<(uint(Bl)%64) | base.I64_extend_i32_u(a8+wu)
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = base.I64_extend_i32_u(wt+wu)<<(uint(Bl)%64) | base.I64_extend_i32_u(a8)
	Lc = m.G1
	Fn217(m, Lc+3518, a8+16, mG+492832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
is:
	wd = *(*int32)(unsafe.Add(a, uint32(b)+268))
	we = *(*int32)(unsafe.Add(a, uint32(b)+272))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+276))
	KU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(fs) <= uint32(KU-hT) {
		goto it
	}
	hU = b + 68
	KV = m.G0
	dA = KV - 16
	m.G0 = dA
	my = fs + hT
	if uint32(fs) <= uint32(my) {
		goto iu
	}
	wf = 0
	Fn257(m, wf, wf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iv:
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = T8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = Ua
	goto i
iw:
	u9 = A
	bU = N
	dv = G
	bV = B
ix:
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if J3 == -1 {
		goto iy
	}
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = l9
	J4 = m.Env.PyDict_Next(m, u9, GE, b+616, b+688)
	a = m.M
	if J4 == l9 {
		goto iz
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = J5 + -1
	O = *(*int32)(unsafe.Add(a, uint32(b)+616))
	va = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < va {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = va + 1
iA:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+688))
	vb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vb {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = vb + 1
iB:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ab
	vc = 1
	Fn1965(m, b+160, b+520, vc, 0)
	a = m.M
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	switch J6 + vc {
	case 0:
		goto iC
	case 1:
		goto iD
	default:
	}
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = T3
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(f))) = T5
	goto bY
H:
	JT = *(*int32)(unsafe.Add(a, uint32(v)+60))
	JU = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn1961(m, b+688, aa, b+616, d0&1, JT, JU)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	JV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l6 != JV {
		goto b0
	}
	hG = b + 68
	JW = m.G0
	du = JW - 16
	m.G0 = du
	l7 = 4
	u6 = *(*int32)(unsafe.Add(a, uint32(hG)))
	JX = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	u7 = u6 << 1
	if uint32(l7) < uint32(u7) {
		goto iE
	}
	l8 = l7
iF:
	Fn259(m, du+l7, u6, JX, l8, 8, 72)
	a = m.M
	JY = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if JY != 1 {
		goto iG
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(du)+8))
	J0 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	Fn257(m, JZ, J0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iH:
	*(*int32)(unsafe.Add(a, uint32(A))) = fe + 1
	fj = m.G1
	Tu = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(L))) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = Tv
	Tw = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = Tx
	Ty = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = Ty
	u5 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = u5
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = u5
	if fe == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fe
	if fe != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto H
iI:
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = Tt
	goto i
iJ:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+272))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+276))
	JH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(fi) <= uint32(JH-hD) {
		goto iK
	}
	hE = b + 68
	JI = m.G0
	dt = JI - 16
	m.G0 = dt
	lU = fi + hD
	if uint32(fi) <= uint32(lU) {
		goto iL
	}
	uS = 0
	Fn257(m, uS, uS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iM:
	JE = *(*int32)(unsafe.Add(a, uint32(v)+56))
	JF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn576(m, b+688, bP, JE, JF)
	a = m.M
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	if Tk != 1 {
		W = N
		X = G
		Y = B
		goto c
	}
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Bg
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = Bg
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = Tl
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = Bf
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = Tm
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = Be
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Tn
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = Bd
	To = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = To
	JG = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = JG
	goto i
ij:
	Fn1993(m, b+264, b+472, 0)
	a = m.M
	IT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if IT == -1 {
		goto iN
	}
	ua = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ua {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ua + 1
iO:
	fh = m.G1
	SA = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = SA
	SB = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(L))) = SE
	ub = -1
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ub
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ub
	IU = *(*int32)(unsafe.Add(a, uint32(v)+60))
	IV = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn1961(m, b+688, aa, b+616, d0&1, IU, IV)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	IW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if lx == IW {
		goto iP
	}
	goto bX
io:
	tV = *(*int32)(unsafe.Add(a, uint32(b)+268))
	tW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	IH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(fg) <= uint32(IH-hv) {
		goto iQ
	}
	hw = b + 68
	II = m.G0
	dr = II - 16
	m.G0 = dr
	lp = fg + hv
	if uint32(fg) <= uint32(lp) {
		goto iR
	}
	tX = 0
	Fn257(m, tX, tX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
in:
	Iy = *(*int32)(unsafe.Add(a, uint32(b)+268))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if lm != Iz {
		goto b1
	}
	hu = b + 56
	IA = m.G0
	dq = IA - 16
	m.G0 = dq
	ln = 4
	tS = *(*int32)(unsafe.Add(a, uint32(hu)))
	IB = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	tT = tS << 1
	if uint32(ln) < uint32(tT) {
		goto iS
	}
	lo = ln
iT:
	tU = 4
	Fn3040(m, dq+ln, tS, IB, lo, tU, tU)
	a = m.M
	IC = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if IC != 1 {
		goto iU
	}
	ID = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	IE = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	Fn257(m, ID, IE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
im:
	Iw = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Fn1889(m, b+264, Iw+8, b+472, af)
	a = m.M
	Ix = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch Ix + 1 {
	case 0:
		goto ip
	case 1:
		goto is
	default:
		goto iv
	}
il:
	Ip = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(Ip)+87)))
	if Iq&32 != 0 {
		goto iV
	}
	Ir = m.G14
	fd = *(*int32)(unsafe.Add(a, uint32(Ir)))
	if 1073741824 <= fd {
		goto aq
	}
	Is = m.G14
	*(*int32)(unsafe.Add(a, uint32(Is))) = fd + 1
	if fd == 1073741823 {
		goto aq
	}
	It = m.G14
	*(*int32)(unsafe.Add(a, uint32(It))) = fd
	if fd != 0 {
		goto aq
	}
	Iu = m.G14
	m.Env.X_Py_Dealloc(m, Iu)
	a = m.M
aq:
	fe = *(*int32)(unsafe.Add(a, uint32(A)))
	if fe < 1073741824 {
		goto iH
	}
	ff = m.G1
	Sq = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = St
	Su = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(L))) = Su
	tQ = -1
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = tQ
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = tQ
	goto H
ik:
	In = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Fn1889(m, b+264, In+8, b+472, af)
	a = m.M
	Io = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch Io + 1 {
	case 0:
		goto iM
	case 1:
		goto iJ
	default:
		goto iI
	}
iV:
	tR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < tR {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = tR + 1
iW:
	ll = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = A
	Iv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ll == Iv {
		goto iw
	}
	goto bC
b1:
	IG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(IG+lm<<2))) = Iy
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lm + 1
	W = N
	X = G
	Y = B
	goto c
iS:
	lo = tT
	goto iT
iU:
	IF = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	*(*int32)(unsafe.Add(a, uint32(hu))) = lo
	*(*int32)(unsafe.Add(a, uint32(hu)+4)) = IF
	m.G0 = dq + 16
	goto b1
b2:
	if tV == 0 {
		goto iX
	}
	m.Env.Free(m, tW)
	a = m.M
iX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t8
	W = tV
	X = t9
	Y = B
	goto c
b3:
	t1 = 72
	lu = tW
	lv = t0 + lt*t1
	t2 = lt
	t3 = fg * t1
iY:
	t4 = b + 688
	hx = 72
	base.MemoryCopy(m, t4, lu, hx)
	t5 = b + 616
	t6 = 1
	IR = *(*int32)(unsafe.Add(a, uint32(v)+60))
	IS = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn1961(m, t5, aa, t4, d0&t6, IR, IS)
	a = m.M
	base.MemoryCopy(m, lv, t5, hx)
	t7 = t2 + t6
	lw = t3 + -72
	if lw != 0 {
		lu = lu + hx
		lv = lv + hx
		t2 = t7
		t3 = lw
		goto iY
	}
	t8 = t7
	t9 = lw
	goto b2
iQ:
	if fg == 0 {
		t8 = hv
		t9 = G
		goto b2
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t0 = IQ
	lt = hv
	goto b3
iZ:
	IO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	IP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	t0 = IO
	lt = IP
	goto b3
iR:
	lq = 4
	tY = *(*int32)(unsafe.Add(a, uint32(hw)))
	IJ = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	tZ = tY << 1
	if uint32(lp) < uint32(tZ) {
		goto i0
	}
	lr = lp
i1:
	if uint32(lr) < uint32(lq) {
		goto i2
	}
	ls = lr
i3:
	Fn259(m, dr+lq, tY, IJ, ls, 8, 72)
	a = m.M
	IK = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if IK != 1 {
		goto i4
	}
	IL = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	IM = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	Fn257(m, IL, IM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i0:
	lr = tZ
	goto i1
i2:
	ls = lq
	goto i3
i4:
	IN = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	*(*int32)(unsafe.Add(a, uint32(hw))) = ls
	*(*int32)(unsafe.Add(a, uint32(hw)+4)) = IN
	m.G0 = dr + 16
	goto iZ
iP:
	hC = b + 68
	Jy = m.G0
	ds = Jy - 16
	m.G0 = ds
	lS = 4
	uO = *(*int32)(unsafe.Add(a, uint32(hC)))
	Jz = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	uP = uO << 1
	if uint32(lS) < uint32(uP) {
		goto i5
	}
	lT = lS
i6:
	Fn259(m, ds+lS, uO, Jz, lT, 8, 72)
	a = m.M
	JA = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if JA != 1 {
		goto i7
	}
	JB = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	JC = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	Fn257(m, JB, JC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iN:
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+276)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	IX = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 0
	IY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+38)))
	switch IY {
	default:
	case 1:
		goto i8
	case 2:
		ud = uc
		goto b4
	}
b5:
	switch IX {
	default:
	case 1:
		goto i9
	case 2:
		goto ja
	case 3:
		goto jb
	case 4:
		goto jc
	case 5:
		goto jd
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aS)))
	ue = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741824 <= ue {
		lz = ly
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(ly))) = ue + 1
	IZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	lz = IZ
je:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = lz
	I0 = *(*int32)(unsafe.Add(a, uint32(lz)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = I0
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = sV
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	d2 = b + 616
	hy = b + 408
	I1 = m.G0
	aw = I1 - 80
	m.G0 = aw
	lA = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(hy)))
	uf = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	if uint32(hz) < uint32(uf) {
		goto jf
	}
	ug = uf
jg:
	if uint32(ug) <= uint32(lA) {
		goto b6
	}
	uh = lA
	lC = lA << 2
jh:
	I2 = *(*int32)(unsafe.Add(a, uint32(lB)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(I2+lC)))
	ui = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < ui {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(lD))) = ui + 1
ji:
	lE = uh + 1
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = lE
	*(*int32)(unsafe.Add(a, uint32(aw)+44)) = lD
	*(*int32)(unsafe.Add(a, uint32(aw)+40)) = 0
	Fn2386(m, aw, b+688, aw+40)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uj == -1 {
		goto jj
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	*(*int32)(unsafe.Add(a, uint32(d2)+36)) = I3
	SF = *(*int64)(unsafe.Add(a, uint32(aw)+28))
	*(*int64)(unsafe.Add(a, uint32(d2)+28)) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(aw)+20))
	*(*int64)(unsafe.Add(a, uint32(d2)+20)) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(aw)+12))
	*(*int64)(unsafe.Add(a, uint32(d2)+12)) = SH
	SI = *(*int64)(unsafe.Add(a, uint32(aw)+4))
	*(*int64)(unsafe.Add(a, uint32(d2)+4)) = SI
	um = uj
jk:
	*(*int32)(unsafe.Add(a, uint32(d2))) = um
	m.G0 = aw + 80
	lF = *(*int32)(unsafe.Add(a, uint32(b)+408))
	un = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < un {
		goto a
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = uo
	if uo != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
a:
	Jw = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if Jw == -1 {
		W = N
		X = G
		Y = B
		goto c
	}
jl:
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Th
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(f))) = Tj
	goto i
b4:
	*(*uint8)(unsafe.Add(a, uint32(af)+38)) = uint8(ud)
	goto b5
i8:
	if uc&255 != 0 {
		goto b5
	}
	ud = 0
	goto b4
jm:
	A9 = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Bb
	Bc = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Bc
	*(*int64)(unsafe.Add(a, uint32(hg)+24)) = A9
	*(*int64)(unsafe.Add(a, uint32(hg)+16)) = Ba
	*(*int64)(unsafe.Add(a, uint32(hg)+8)) = Bb
	*(*int64)(unsafe.Add(a, uint32(hg))) = Bc
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(e5))) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(e5)+8)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(e5)+16)) = Td
	Te = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(e5)+24)) = Te
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(e5)+32)) = Jx
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 1
	goto jl
jc:
	Jq = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn406(m, b+688, Jq)
	a = m.M
	Jr = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if Jr != 0 {
		goto jm
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+692))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	d7 = b + 616
	Js = m.G0
	az = Js - 80
	m.G0 = az
	Jt = *(*int32)(unsafe.Add(a, uint32(b+552)))
jn:
	Fn297(m, az+40, Jt)
	a = m.M
	Ju = *(*int32)(unsafe.Add(a, uint32(az)+40))
	if Ju != 2 {
		goto jo
	}
	uL = -1
jp:
	*(*int32)(unsafe.Add(a, uint32(d7))) = uL
	m.G0 = az + 80
	uM = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < uM {
		goto a
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = uN
	if uN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
	goto a
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	d6 = b + 616
	Jm = m.G0
	ay = Jm - 80
	m.G0 = ay
	Jn = *(*int32)(unsafe.Add(a, uint32(b+408)))
jq:
	Fn297(m, ay+40, Jn)
	a = m.M
	Jo = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if Jo != 2 {
		goto jr
	}
	uH = -1
js:
	*(*int32)(unsafe.Add(a, uint32(d6))) = uH
	m.G0 = ay + 80
	uI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < uI {
		goto a
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = uJ
	if uJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto a
jb:
	Jf = *(*int32)(unsafe.Add(a, uint32(aS)))
	Jg = Fn366(m, Jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Jg
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	d5 = b + 616
	Jh = m.G0
	D = Jh - 80
	m.G0 = D
	Ji = *(*int32)(unsafe.Add(a, uint32(b+408)))
jt:
	Fn297(m, D+40, Ji)
	a = m.M
	Jj = *(*int32)(unsafe.Add(a, uint32(D)+40))
	switch Jj {
	case 0:
		goto ju
	default:
	case 2:
		goto jv
	}
	SV = *(*int64)(unsafe.Add(a, uint32(D)+72))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(D)+64))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = SW
	SX = *(*int64)(unsafe.Add(a, uint32(D)+56))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = SX
	SY = *(*int64)(unsafe.Add(a, uint32(D)+48))
	*(*int64)(unsafe.Add(a, uint32(D))) = SY
	lQ = m.G1
	Fn223(m, lQ+206177, 40, D, lQ+525444, lQ+526404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ja:
	lN = *(*int32)(unsafe.Add(a, uint32(aS)))
	ux = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < ux {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(lN))) = ux + 1
jw:
	I9 = Fn361(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = I9
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	d4 = b + 616
	Ja = m.G0
	C = Ja - 80
	m.G0 = C
	Jb = *(*int32)(unsafe.Add(a, uint32(b+408)))
jx:
	Fn297(m, C+40, Jb)
	a = m.M
	Jc = *(*int32)(unsafe.Add(a, uint32(C)+40))
	switch Jc {
	case 0:
		goto jy
	default:
	case 2:
		goto jz
	}
	SN = *(*int64)(unsafe.Add(a, uint32(C)+72))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(C)+64))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(C)+56))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = SP
	SQ = *(*int64)(unsafe.Add(a, uint32(C)+48))
	*(*int64)(unsafe.Add(a, uint32(C))) = SQ
	lO = m.G1
	Fn223(m, lO+206143, 34, C, lO+525444, lO+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i9:
	lG = *(*int32)(unsafe.Add(a, uint32(aS)))
	up = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741824 <= up {
		lH = lG
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(lG))) = up + 1
	I4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	lH = I4
jA:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = lH
	I5 = *(*int32)(unsafe.Add(a, uint32(lH)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = I5
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = sV
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	d3 = b + 616
	hA = b + 408
	I6 = m.G0
	ax = I6 - 80
	m.G0 = ax
	lI = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	uq = *(*int32)(unsafe.Add(a, uint32(hA)+8))
	if uint32(uq) <= uint32(lI) {
		goto b7
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(hA)))
	ur = lI
	lJ = lI<<2 + I7 + 16
jB:
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	us = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < us {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = us + 1
jC:
	lL = ur + 1
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = lL
	*(*int32)(unsafe.Add(a, uint32(ax)+44)) = lK
	*(*int32)(unsafe.Add(a, uint32(ax)+40)) = 0
	Fn2386(m, ax, b+688, ax+40)
	a = m.M
	ut = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ut == -1 {
		goto jD
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(ax)+36))
	*(*int32)(unsafe.Add(a, uint32(d3)+36)) = I8
	SJ = *(*int64)(unsafe.Add(a, uint32(ax)+28))
	*(*int64)(unsafe.Add(a, uint32(d3)+28)) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(ax)+20))
	*(*int64)(unsafe.Add(a, uint32(d3)+20)) = SK
	SL = *(*int64)(unsafe.Add(a, uint32(ax)+12))
	*(*int64)(unsafe.Add(a, uint32(d3)+12)) = SL
	SM = *(*int64)(unsafe.Add(a, uint32(ax)+4))
	*(*int64)(unsafe.Add(a, uint32(d3)+4)) = SM
	uu = ut
jE:
	*(*int32)(unsafe.Add(a, uint32(d3))) = uu
	m.G0 = ax + 80
	lM = *(*int32)(unsafe.Add(a, uint32(b)+408))
	uv = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < uv {
		goto a
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = uw
	if uw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
	goto a
b6:
	um = -1
	goto jk
jf:
	ug = hz
	goto jg
jj:
	uk = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	if uint32(hz) < uint32(uk) {
		goto jF
	}
	ul = uk
jG:
	if uint32(lE) < uint32(ul) {
		uh = lE
		lC = lC + 4
		goto jh
	}
	goto b6
jF:
	ul = hz
	goto jG
b7:
	uu = -1
	goto jE
jD:
	if uq != lL {
		ur = lL
		lJ = lJ + 4
		goto jB
	}
	goto b7
jH:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+408))
	uA = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < uA {
		goto a
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = uB
	if uB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
	goto a
b8:
	*(*int32)(unsafe.Add(a, uint32(d4))) = uz
	m.G0 = C + 80
	goto jH
jz:
	uz = -1
	goto b8
jI:
	Je = *(*int32)(unsafe.Add(a, uint32(C)+36))
	*(*int32)(unsafe.Add(a, uint32(d4)+36)) = Je
	SR = *(*int64)(unsafe.Add(a, uint32(C)+28))
	*(*int64)(unsafe.Add(a, uint32(d4)+28)) = SR
	SS = *(*int64)(unsafe.Add(a, uint32(C)+20))
	*(*int64)(unsafe.Add(a, uint32(d4)+20)) = SS
	ST = *(*int64)(unsafe.Add(a, uint32(C)+12))
	*(*int64)(unsafe.Add(a, uint32(d4)+12)) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(C)+4))
	*(*int64)(unsafe.Add(a, uint32(d4)+4)) = SU
	uz = uy
	goto b8
jy:
	Jd = *(*int32)(unsafe.Add(a, uint32(C)+44))
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = Jd
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = 0
	Fn2386(m, C, b+688, C+40)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(C)))
	if uy == -1 {
		goto jx
	}
	goto jI
jJ:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+408))
	uE = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < uE {
		goto a
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = uF
	if uF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
	goto a
b9:
	*(*int32)(unsafe.Add(a, uint32(d5))) = uD
	m.G0 = D + 80
	goto jJ
jv:
	uD = -1
	goto b9
jK:
	Jl = *(*int32)(unsafe.Add(a, uint32(D)+36))
	*(*int32)(unsafe.Add(a, uint32(d5)+36)) = Jl
	SZ = *(*int64)(unsafe.Add(a, uint32(D)+28))
	*(*int64)(unsafe.Add(a, uint32(d5)+28)) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(D)+20))
	*(*int64)(unsafe.Add(a, uint32(d5)+20)) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(D)+12))
	*(*int64)(unsafe.Add(a, uint32(d5)+12)) = S1
	S2 = *(*int64)(unsafe.Add(a, uint32(D)+4))
	*(*int64)(unsafe.Add(a, uint32(d5)+4)) = S2
	uD = uC
	goto b9
ju:
	Jk = *(*int32)(unsafe.Add(a, uint32(D)+44))
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = Jk
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = 0
	Fn2386(m, D, b+688, D+40)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(D)))
	if uC == -1 {
		goto jt
	}
	goto jK
jL:
	Jp = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	*(*int32)(unsafe.Add(a, uint32(d6)+36)) = Jp
	S3 = *(*int64)(unsafe.Add(a, uint32(ay)+28))
	*(*int64)(unsafe.Add(a, uint32(d6)+28)) = S3
	S4 = *(*int64)(unsafe.Add(a, uint32(ay)+20))
	*(*int64)(unsafe.Add(a, uint32(d6)+20)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(ay)+12))
	*(*int64)(unsafe.Add(a, uint32(d6)+12)) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(ay)+4))
	*(*int64)(unsafe.Add(a, uint32(d6)+4)) = S6
	uH = uG
	goto js
jr:
	Fn2386(m, ay, b+688, ay+40)
	a = m.M
	uG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uG == -1 {
		goto jq
	}
	goto jL
jM:
	Jv = *(*int32)(unsafe.Add(a, uint32(az)+36))
	*(*int32)(unsafe.Add(a, uint32(d7)+36)) = Jv
	S7 = *(*int64)(unsafe.Add(a, uint32(az)+28))
	*(*int64)(unsafe.Add(a, uint32(d7)+28)) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(az)+20))
	*(*int64)(unsafe.Add(a, uint32(d7)+20)) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(az)+12))
	*(*int64)(unsafe.Add(a, uint32(d7)+12)) = S9
	Ta = *(*int64)(unsafe.Add(a, uint32(az)+4))
	*(*int64)(unsafe.Add(a, uint32(d7)+4)) = Ta
	uL = uK
	goto jp
jo:
	Fn2386(m, az, b+688, az+40)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(az)))
	if uK == -1 {
		goto jn
	}
	goto jM
i5:
	lT = uP
	goto i6
i7:
	JD = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	*(*int32)(unsafe.Add(a, uint32(hC))) = lT
	*(*int32)(unsafe.Add(a, uint32(hC)+4)) = JD
	m.G0 = ds + 16
	goto bX
ca:
	if uQ == 0 {
		goto jN
	}
	m.Env.Free(m, uR)
	a = m.M
jN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u3
	W = uQ
	X = u4
	Y = B
	goto c
cb:
	uW = 72
	lZ = uR
	l4 = uV + lY*uW
	uX = lY
	uY = fi * uW
jO:
	uZ = b + 688
	hF = 72
	base.MemoryCopy(m, uZ, lZ, hF)
	u0 = b + 616
	u1 = 1
	JR = *(*int32)(unsafe.Add(a, uint32(v)+60))
	JS = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn1961(m, u0, aa, uZ, d0&u1, JR, JS)
	a = m.M
	base.MemoryCopy(m, l4, u0, hF)
	u2 = uX + u1
	l5 = uY + -72
	if l5 != 0 {
		lZ = lZ + hF
		l4 = l4 + hF
		uX = u2
		uY = l5
		goto jO
	}
	u3 = u2
	u4 = l5
	goto ca
iK:
	if fi == 0 {
		u3 = hD
		u4 = G
		goto ca
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uV = JQ
	lY = hD
	goto cb
jP:
	JO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	JP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	uV = JO
	lY = JP
	goto cb
iL:
	lV = 4
	uT = *(*int32)(unsafe.Add(a, uint32(hE)))
	JJ = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	uU = uT << 1
	if uint32(lU) < uint32(uU) {
		goto jQ
	}
	lW = lU
jR:
	if uint32(lW) < uint32(lV) {
		goto jS
	}
	lX = lW
jT:
	Fn259(m, dt+lV, uT, JJ, lX, 8, 72)
	a = m.M
	JK = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if JK != 1 {
		goto jU
	}
	JL = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	JM = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	Fn257(m, JL, JM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jQ:
	lW = uU
	goto jR
jS:
	lX = lV
	goto jT
jU:
	JN = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	*(*int32)(unsafe.Add(a, uint32(hE))) = lX
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = JN
	m.G0 = dt + 16
	goto jP
b0:
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u8 = 72
	base.MemoryCopy(m, J2+l6*u8, b+688, u8)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6 + 1
	aA = N
	aB = G
	aC = B
	goto e
iE:
	l8 = u7
	goto iF
iG:
	J1 = *(*int32)(unsafe.Add(a, uint32(du)+8))
	*(*int32)(unsafe.Add(a, uint32(hG))) = l8
	*(*int32)(unsafe.Add(a, uint32(hG)+4)) = J1
	m.G0 = du + 16
	goto b0
o:
	KS = *(*int32)(unsafe.Add(a, uint32(b)+496))
	wc = *(*int32)(unsafe.Add(a, uint32(b)+488))
	KT = *(*int32)(unsafe.Add(a, uint32(wc)+8))
	if KS != KT {
		goto bC
	}
	u9 = wc
	bU = d9
	dv = ea
	bV = eb
	goto ix
cc:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d9 = v9
	ea = wa
	eb = wb
	goto o
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = mx
	Fn1885(m, b+408)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < v5 {
		goto cd
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = v6
	if v6 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cd:
	v7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < v7 {
		d9 = fp
		ea = fq
		eb = fr
		goto o
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = v8
	if v8 != 0 {
		d9 = fp
		ea = fq
		eb = fr
		goto o
	}
	v9 = fp
	wa = fq
	wb = fr
	goto cc
jV:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jW:
	KQ = m.G1
	KR = m.G1
	Fn217(m, KR+206009, 145, KQ+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jX:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iD:
	vK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = Kx
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hM
	vL = vK * 72
	vM = hM + vL
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = vM
	if vK == 0 {
		mx = hM
		fp = bU
		fq = dv
		fr = bV
		goto ar
	}
	ao = hM
	vN = bU
	vO = dv
	vP = vL
	vQ = bV
jY:
	vR = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	if vR == -2 {
		goto jZ
	}
	TN = *(*int64)(unsafe.Add(a, uint32(ao+60)))
	*(*int64)(unsafe.Add(a, uint32(sU))) = TN
	Ky = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	*(*int32)(unsafe.Add(a, uint32(sU)+8)) = Ky
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = vR
	TO = *(*int64)(unsafe.Add(a, uint32(ao)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(ao)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = TR
	TS = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = TT
	TU = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = TU
	vS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= vS {
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = vS + 1
j0:
	Fn1969(m, b+688, b+264, O)
	a = m.M
	Kz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[6])))
	if KA <= 0 {
		goto jW
	}
	hN = *(*int32)(unsafe.Add(a, uint32(v)+56))
	vT = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < vT {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = vT + 1
j1:
	hO = *(*int32)(unsafe.Add(a, uint32(v)+64))
	hP = *(*int32)(unsafe.Add(a, uint32(v)+60))
	vU = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if vU == -1 {
		goto j2
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if mq != vU {
		goto ce
	}
	KB = m.G0
	dy = KB - 16
	m.G0 = dy
	mr = 4
	vV = *(*int32)(unsafe.Add(a, uint32(av)))
	KC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	vW = vV << 1
	if uint32(mr) < uint32(vW) {
		goto j3
	}
	ms = mr
j4:
	Fn259(m, dy+mr, vV, KC, ms, 8, 16)
	a = m.M
	KD = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if KD != 1 {
		goto j5
	}
	KE = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	KF = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	Fn257(m, KE, KF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j6:
	TI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = TM
	goto bY
iy:
	vJ = m.G1
	Kv = m.G0
	bW = Kv - 32
	m.G0 = bW
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = vJ + 50028
	Kw = 1
	*(*uint16)(unsafe.Add(a, uint32(bW)+28)) = uint16(Kw)
	*(*int32)(unsafe.Add(a, uint32(bW)+24)) = vJ + 495412
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = bW + 12
	Fn2771(m, bW+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iC:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if vf == -2 {
		goto j7
	}
	if vf < 1 {
		goto I
	}
	m.Env.Free(m, hH)
	a = m.M
I:
	J7 = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Fn1889(m, b+264, J7+8, b+552, af)
	a = m.M
	J8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch J8 + 1 {
	case 0:
		goto j8
	case 1:
		goto j9
	default:
		goto j6
	}
iz:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+488))
	vd = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < vd {
		W = bU
		X = dv
		Y = bV
		goto c
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = ve
	if ve != 0 {
		W = bU
		X = dv
		Y = bV
		goto c
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
	W = bU
	X = dv
	Y = bV
	goto c
j7:
	vg = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < vg {
		goto I
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = vh
	if vh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	goto I
cf:
	vF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vF {
		goto cg
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = vG
	if vG != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cg:
	if vE == 0 {
		d9 = fl
		ea = fm
		eb = fn
		goto o
	}
	vH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < vH {
		d9 = fl
		ea = fm
		eb = fn
		goto o
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = vI
	if vI != 0 {
		d9 = fl
		ea = fm
		eb = fn
		goto o
	}
	v9 = fl
	wa = fm
	wb = fn
	goto cc
ka:
	vE = 0
	fl = bU
	fm = dv
	fn = bV
	goto cf
j9:
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+268))
	vk = *(*int32)(unsafe.Add(a, uint32(b)+272))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(fk) <= uint32(Kc-hI) {
		goto kb
	}
	hJ = b + 68
	Kd = m.G0
	dw = Kd - 16
	m.G0 = dw
	mb = fk + hI
	if uint32(fk) <= uint32(mb) {
		goto kc
	}
	vl = 0
	Fn257(m, vl, vl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j8:
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn544(m, b+688, bP, O, J9)
	a = m.M
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	if Tz != 1 {
		goto ka
	}
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Bi
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Bk
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = Bk
	TA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = TA
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = Bj
	TB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = TB
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = Bi
	TC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = TC
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = Bh
	TD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = TD
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Ka
	vi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vi {
		goto n
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = vj
	if vj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto n
ch:
	if Kb == 0 {
		goto kd
	}
	m.Env.Free(m, vk)
	a = m.M
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mp
	vE = 1
	fl = vC
	fm = mp
	fn = vD
	goto cf
ci:
	vp = 72
	mg = vk
	mh = vo + mf*vp
	vq = mf
	vr = fk * vp
ke:
	base.MemoryCopy(m, b+688, mg, int32(72))
	vs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < vs {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = vs + 1
kf:
	Fn1312(m, b+616, O)
	a = m.M
	vt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < vt {
		goto cj
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = vu
	if vu != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cj:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if mi == -1 {
		goto kg
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if mj != mi {
		goto ck
	}
	Km = m.G0
	dx = Km - 16
	m.G0 = dx
	mk = 4
	vv = *(*int32)(unsafe.Add(a, uint32(av)))
	Kn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	vw = vv << 1
	if uint32(mk) < uint32(vw) {
		goto kh
	}
	ml = mk
ki:
	Fn259(m, dx+mk, vv, Kn, ml, 8, 16)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if Ko != 1 {
		goto kj
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	Kq = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	Fn257(m, Kp, Kq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kb:
	if fk == 0 {
		vC = bU
		mp = hI
		vD = bV
		goto ch
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vo = Kl
	mf = hI
	goto ci
kk:
	Kj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Kk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vo = Kj
	mf = Kk
	goto ci
kc:
	mc = 4
	vm = *(*int32)(unsafe.Add(a, uint32(hJ)))
	Ke = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	vn = vm << 1
	if uint32(mb) < uint32(vn) {
		goto kl
	}
	md = mb
km:
	if uint32(md) < uint32(mc) {
		goto kn
	}
	me = md
ko:
	Fn259(m, dw+mc, vm, Ke, me, 8, 72)
	a = m.M
	Kf = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if Kf != 1 {
		goto kp
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	Kh = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	Fn257(m, Kg, Kh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kl:
	md = vn
	goto km
kn:
	me = mc
	goto ko
kp:
	Ki = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = me
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = Ki
	m.G0 = dw + 16
	goto kk
kq:
	vC = mn
	mp = vA
	vD = vx
	goto ch
cl:
	hL = 72
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = mn
	vy = b + 616
	mo = b + 688
	base.MemoryCopy(m, vy, mo, hL)
	vz = 1
	Kt = *(*int32)(unsafe.Add(a, uint32(v)+60))
	Ku = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn1961(m, mo, aa, vy, d0&vz, Kt, Ku)
	a = m.M
	base.MemoryCopy(m, mh, mo, hL)
	vA = vq + vz
	vB = vr + -72
	if vB != 0 {
		mg = mg + hL
		mh = mh + hL
		vq = vA
		vr = vB
		goto ke
	}
	goto kq
kg:
	hK = m.Env.Malloc(m, int32(48))
	a = m.M
	if hK == 0 {
		goto jX
	}
	TG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(hK)+8)) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(hK))) = TH
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 3
	mn = 1
	vx = mi
	goto cl
ck:
	Ks = *(*int32)(unsafe.Add(a, uint32(b)+748))
	mm = Ks + mj<<4
	TE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(mm))) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(mm)+8)) = TF
	mn = mj + 1
	vx = mm
	goto cl
kh:
	ml = vw
	goto ki
kj:
	Kr = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = ml
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = Kr
	m.G0 = dx + 16
	goto ck
kr:
	mx = vM
	fp = hO
	fq = hR
	fr = hP
	goto ar
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = hR
	vZ = b + 616
	v0 = b + 688
	v1 = 72
	base.MemoryCopy(m, vZ, v0, v1)
	Fn979(m, L)
	a = m.M
	fo = m.G1
	TV = *(*int64)(unsafe.Add(a, uint32(fo)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = TV
	TW = *(*int64)(unsafe.Add(a, uint32(fo)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(fo)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(fo)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(fo)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(L))) = TZ
	base.MemoryCopy(m, v0, vZ, v1)
	mt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	KI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if mt != KI {
		goto cn
	}
	hS = b + 68
	KJ = m.G0
	dz = KJ - 16
	m.G0 = dz
	mu = 4
	v2 = *(*int32)(unsafe.Add(a, uint32(hS)))
	KK = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	v3 = v2 << 1
	if uint32(mu) < uint32(v3) {
		goto ks
	}
	mv = mu
kt:
	Fn259(m, dz+mu, v2, KK, mv, 8, 72)
	a = m.M
	KL = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if KL != 1 {
		goto ku
	}
	KM = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	KN = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	Fn257(m, KM, KN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j2:
	d8 = m.Env.Malloc(m, int32(48))
	a = m.M
	if d8 == 0 {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = hO
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = hP
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = hN
	vY = 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = vY
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 3
	hR = vY
	goto cm
jZ:
	mx = ao + 72
	fp = vN
	fq = vO
	fr = vQ
	goto ar
ce:
	KH = *(*int32)(unsafe.Add(a, uint32(b)+748))
	hQ = KH + mq<<4
	*(*int32)(unsafe.Add(a, uint32(hQ)+12)) = hO
	*(*int32)(unsafe.Add(a, uint32(hQ)+8)) = hP
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = hN
	vX = 1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = vX
	hR = mq + vX
	goto cm
j3:
	ms = vW
	goto j4
j5:
	KG = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = ms
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = KG
	m.G0 = dy + 16
	goto ce
cn:
	mw = 72
	KP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	base.MemoryCopy(m, KP+mt*mw, b+688, mw)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mt + 1
	v4 = vP + -72
	if v4 != 0 {
		ao = ao + mw
		vN = hO
		vO = hR
		vP = v4
		vQ = hP
		goto jY
	}
	goto kr
ks:
	mv = v3
	goto kt
ku:
	KO = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	*(*int32)(unsafe.Add(a, uint32(hS))) = mv
	*(*int32)(unsafe.Add(a, uint32(hS)+4)) = KO
	m.G0 = dz + 16
	goto cn
co:
	if wd == 0 {
		goto kv
	}
	m.Env.Free(m, we)
	a = m.M
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = wq
	W = wd
	X = wr
	Y = B
	goto c
cp:
	wj = 72
	mD = we
	mE = wi + mC*wj
	wk = mC
	wl = fs * wj
kw:
	wm = b + 688
	hV = 72
	base.MemoryCopy(m, wm, mD, hV)
	wn = b + 616
	wo = 1
	K4 = *(*int32)(unsafe.Add(a, uint32(v)+60))
	K5 = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn1961(m, wn, aa, wm, d0&wo, K4, K5)
	a = m.M
	base.MemoryCopy(m, mE, wn, hV)
	wp = wk + wo
	mF = wl + -72
	if mF != 0 {
		mD = mD + hV
		mE = mE + hV
		wk = wp
		wl = mF
		goto kw
	}
	wq = wp
	wr = mF
	goto co
it:
	if fs == 0 {
		wq = hT
		wr = G
		goto co
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wi = K3
	mC = hT
	goto cp
kx:
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	wi = K1
	mC = K2
	goto cp
iu:
	mz = 4
	wg = *(*int32)(unsafe.Add(a, uint32(hU)))
	KW = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	wh = wg << 1
	if uint32(my) < uint32(wh) {
		goto ky
	}
	mA = my
kz:
	if uint32(mA) < uint32(mz) {
		goto kA
	}
	mB = mA
kB:
	Fn259(m, dA+mz, wg, KW, mB, 8, 72)
	a = m.M
	KX = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if KX != 1 {
		goto kC
	}
	KY = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	KZ = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	Fn257(m, KY, KZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ky:
	mA = wh
	goto kz
kA:
	mB = mz
	goto kB
kC:
	K0 = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	*(*int32)(unsafe.Add(a, uint32(hU))) = mB
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = K0
	m.G0 = dA + 16
	goto kx
iq:
	Ld = m.Env.PyDict_Update(m, bP, bX)
	a = m.M
	if -1 < Ld {
		goto kD
	}
	ft = b + 696
	hW = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if hW == 0 {
		goto kE
	}
	Le = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	Lg = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[53])))
	if Lg == 2 {
		goto kF
	}
	Fn187(m, b+767)
	a = m.M
kF:
	Lh = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[54])))
	if Lf == Li {
		goto kG
	}
	hX = b + 696
	wv = 0
	Lj = m.G0
	ww = 48
	ah = Lj - ww
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = hW
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ah)+8)) = uint8(wv)
	*(*uint8)(unsafe.Add(a, uint32(ah)+36)) = uint8(wv)
	Lk = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+47)) = uint8(Lk)
	Fn3039(m, ah+36, ah+47)
	a = m.M
	Ub = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	*(*int64)(unsafe.Add(a, uint32(hX)+24)) = Ub
	Uc = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(hX)+16)) = Uc
	Ud = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(hX)+8)) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(hX))) = Ue
	m.G0 = ah + ww
kH:
	Bm = *(*int64)(unsafe.Add(a, uint32(ft)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(ft)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(ft)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Bo
	Bp = *(*int64)(unsafe.Add(a, uint32(ft)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Bp
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = Bp
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = Uf
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = Bo
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = Ug
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = Bn
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Uh
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = Bm
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Ui
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Ll
	Fn398(m, b+408)
	a = m.M
	goto i
kG:
	Fn193(m, hW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kD:
	Lm = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[6])))
	if 0 < Ln {
		goto kI
	}
	Fn224(m, bX)
	a = m.M
	W = N
	X = G
	Y = B
	goto c
kE:
	Fn189(m, ft)
	a = m.M
	goto kH
kI:
	wx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < wx {
		W = N
		X = G
		Y = B
		goto c
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = wy
	if wy != 0 {
		W = N
		X = G
		Y = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	W = N
	X = G
	Y = B
	goto c
bJ:
	NR = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = NR
	WB = *(*int64)(unsafe.Add(a, uint32(d)+144))
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = WB
	WC = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = WC
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = zW
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = zY
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = zX
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = zZ
	*(*int32)(unsafe.Add(a, uint32(z))) = zV
	Fn1266(m, d+68)
	a = m.M
	iO = d
	n6 = 1
	f7 = bY
	goto U
y:
	Wl = *(*int64)(unsafe.Add(a, uint32(d)+552))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = Wl
	Wm = *(*int64)(unsafe.Add(a, uint32(d)+560))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = Wm
	Nz = *(*int32)(unsafe.Add(a, uint32(d)+568))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = Nz
	iJ = fW
	nY = fX
	nZ = fY
	n0 = fZ
	n1 = f0
	goto bI
cq:
	Ny = *(*int32)(unsafe.Add(a, uint32(d)+264))
	m.Env.Free(m, Ny-zp+-8)
	a = m.M
	fW = zn
	fX = zo
	fY = zq
	fZ = zr
	f0 = zs
	goto y
J:
	nU = *(*int32)(unsafe.Add(a, uint32(d)+392))
	zk = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < zk {
		goto cr
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = zl
	if zl != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
cr:
	nV = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if nV == 0 {
		fW = ex
		fX = ey
		fY = ez
		fZ = eA
		f0 = eB
		goto y
	}
	zm = nV << 3
	if zm+nV == -17 {
		fW = ex
		fX = ey
		fY = ez
		fZ = eA
		f0 = eB
		goto y
	}
	zn = ex
	zo = ey
	zp = zm
	zq = ez
	zr = eA
	zs = eB
	goto cq
K:
	Wj = *(*int64)(unsafe.Add(a, uint32(d)+520))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(d)+528))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = Wk
	Nx = *(*int32)(unsafe.Add(a, uint32(d)+536))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = Nx
	zV = iE
	zW = iF
	zX = iG
	zY = iH
	zZ = iI
	goto bJ
g7:
	MX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn1970(m, d+688, MX)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(d)+704))
	fO = *(*int32)(unsafe.Add(a, uint32(d)+700))
	fP = *(*int32)(unsafe.Add(a, uint32(d)+696))
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+692))
	ir = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if ir == -1 {
		goto kJ
	}
	MY = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = MY
	VF = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = VG
	nx = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if nx == 0 {
		iE = ir
		iF = iq
		iG = fP
		iH = fO
		iI = fQ
		goto K
	}
	yz = nx << 3
	if yz+nx == -17 {
		iE = ir
		iF = iq
		iG = fP
		iH = fO
		iI = fQ
		goto K
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(d)+264))
	m.Env.Free(m, MZ-yz+-8)
	a = m.M
	iE = ir
	iF = iq
	iG = fP
	iH = fO
	iI = fQ
	goto K
g8:
	Mg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Fn1997(m, d+688, Mg)
	a = m.M
	Mh = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if Mh != 0 {
		goto kK
	}
	xE = *(*int32)(unsafe.Add(a, uint32(d)+692))
	Mi = *(*int32)(unsafe.Add(a, uint32(xE)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = Mi
	*(*int32)(unsafe.Add(a, uint32(d)+396)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = xE
	m8 = d + 708
	fE = d + 696
	ee = d + 632
	xF = d + 748
	aE = mI
	b7 = mJ
	aF = hY
z:
	Fn1973(m, d+408, d+392)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if m9 == -2 {
		goto kL
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+416))
	I = *(*int32)(unsafe.Add(a, uint32(d)+412))
	if m9 == -1 {
		goto kM
	}
	UZ = *(*int64)(unsafe.Add(a, uint32(d)+428))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(d)+436))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = U0
	Mj = *(*int32)(unsafe.Add(a, uint32(d)+444))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = Mj
	Mk = *(*int32)(unsafe.Add(a, uint32(d)+424))
	Ml = *(*int32)(unsafe.Add(a, uint32(d)+420))
	el = m9
	em = Mk
	en = aq
	eo = Ml
	ep = I
as:
	nu = *(*int32)(unsafe.Add(a, uint32(d)+392))
	yp = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < yp {
		goto cs
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = yq
	if yq != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
cs:
	nv = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if nv == 0 {
		fJ = el
		fK = em
		fL = en
		fM = eo
		fN = ep
		goto L
	}
	yr = nv << 3
	if yr+nv == -17 {
		fJ = el
		fK = em
		fL = en
		fM = eo
		fN = ep
		goto L
	}
	ys = el
	yt = em
	yu = yr
	yv = en
	yw = eo
	yx = ep
kN:
	MQ = *(*int32)(unsafe.Add(a, uint32(d)+264))
	m.Env.Free(m, MQ-yu+-8)
	a = m.M
	fJ = ys
	fK = yt
	fL = yv
	fM = yw
	fN = yx
L:
	VB = *(*int64)(unsafe.Add(a, uint32(d)+552))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = VB
	VC = *(*int64)(unsafe.Add(a, uint32(d)+560))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = VC
	MR = *(*int32)(unsafe.Add(a, uint32(d)+568))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = MR
	iJ = fJ
	nY = fK
	nZ = fL
	n0 = fM
	n1 = fN
	goto bI
kO:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	xD = m.G1
	Me = m.G0
	b6 = Me - 32
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = xD + 50068
	Mf = 1
	*(*uint16)(unsafe.Add(a, uint32(b6)+28)) = uint16(Mf)
	*(*int32)(unsafe.Add(a, uint32(b6)+24)) = xD + 495428
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = b6 + 12
	Fn2771(m, b6+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kP:
	goto bE
A:
	Mc = *(*int32)(unsafe.Add(a, uint32(d)+480))
	xC = *(*int32)(unsafe.Add(a, uint32(d)+472))
	Md = *(*int32)(unsafe.Add(a, uint32(xC)+8))
	if Mc == Md {
		wT = xC
		dB = fB
		hZ = fC
		bZ = fD
		goto ha
	}
	goto kP
ct:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	fB = xz
	fC = xA
	fD = xB
	goto A
cu:
	if base.B2i32(fu&255 == 1) == 0 {
		ib = xl
		ic = aD
		goto cv
	}
	xm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < xm {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = xm + 1
kQ:
	xn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < xn {
		goto kR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = xn + 1
kR:
	Fn1312(m, d+616, H)
	a = m.M
	xo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < xo {
		goto cw
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = xp
	if xp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cw:
	fz = m.Env.Malloc(m, int32(48))
	a = m.M
	if fz == 0 {
		goto kO
	}
	UM = *(*int64)(unsafe.Add(a, uint32(d)+624))
	*(*int64)(unsafe.Add(a, uint32(fz)+8)) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(fz))) = UN
	fA = m.G1
	UO = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(fw)+32)) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(fw)+24)) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(fw)+16)) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = UR
	US = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(fw))) = US
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	LV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if h9 != LV {
		goto cx
	}
	ia = d + 68
	LW = m.G0
	dE = LW - 16
	m.G0 = dE
	m6 = 4
	xq = *(*int32)(unsafe.Add(a, uint32(ia)))
	LX = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	xr = xq << 1
	if uint32(m6) < uint32(xr) {
		goto kS
	}
	m7 = m6
kT:
	Fn259(m, dE+m6, xq, LX, m7, 8, 72)
	a = m.M
	LY = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if LY != 1 {
		goto kU
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	L0 = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	Fn257(m, LZ, L0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	xh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < xh {
		goto cy
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = xi
	if xi != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cy:
	xj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < xj {
		fB = b3
		fC = b4
		fD = b5
		goto A
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = xk
	if xk == 0 {
		xz = b3
		xA = b4
		xB = b5
		goto ct
	}
	fB = b3
	fC = b4
	fD = b5
	goto A
kV:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hb:
	xg = m.G1
	LT = m.G0
	b2 = LT - 32
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = xg + 50028
	LU = 1
	*(*uint16)(unsafe.Add(a, uint32(b2)+28)) = uint16(LU)
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = xg + 495412
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = b2 + 12
	Fn2771(m, b2+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	Ur = *(*int64)(unsafe.Add(a, uint32(mM)))
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(mM)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = Us
	LA = *(*int32)(unsafe.Add(a, uint32(mM)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = LA
	if mO == 0 {
		goto kW
	}
	LB = *(*int32)(unsafe.Add(a, uint32(d)+704))
	LC = *(*int32)(unsafe.Add(a, uint32(d)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+632)) = LC
	Ut = *(*int64)(unsafe.Add(a, uint32(d)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+624)) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(d)+408))
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = Uu
	eC = mO
	eD = LB
	eE = S
	eF = aD
	eG = ed
	goto al
hh:
	Lz = Fn1966(m, d+264, b1, b0)
	a = m.M
	if Lz == 0 {
		xl = b0
		h8 = b1
		goto cu
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < w0 {
		b3 = b0
		b4 = aD
		b5 = b1
		goto p
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = w1
	if w1 != 0 {
		b3 = b0
		b4 = aD
		b5 = b1
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	b3 = b0
	b4 = aD
	b5 = b1
	goto p
hg:
	Ly = Fn1966(m, d+264, S, aD)
	a = m.M
	if Ly == 0 {
		xl = dB
		h8 = bZ
		goto cu
	}
	if ed < 1 {
		b3 = dB
		b4 = aD
		b5 = bZ
		goto p
	}
	m.Env.Free(m, S)
	a = m.M
	b3 = dB
	b4 = aD
	b5 = bZ
	goto p
hc:
	mR = *(*int32)(unsafe.Add(a, uint32(d)+472))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < mS {
		fx = mS
		goto cz
	}
	h1 = mS + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = h1
	if h1 != 0 {
		fx = h1
		goto cz
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
	fx = h1
cz:
	mT = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if mT == 0 {
		f1 = -1
		f2 = fx
		f3 = dB
		f4 = hZ
		f5 = bZ
		goto F
	}
	wY = -1
	wZ = mT << 3
	if wZ+mT == -17 {
		f1 = wY
		f2 = fx
		f3 = dB
		f4 = hZ
		f5 = bZ
		goto F
	}
	zA = wY
	zB = fx
	zC = wZ
	zD = dB
	zE = hZ
	zF = bZ
	goto hi
kW:
	*(*int32)(unsafe.Add(a, uint32(d)+560)) = ed
	*(*int32)(unsafe.Add(a, uint32(d)+552)) = S
	w2 = aD * 72
	mU = S + w2
	*(*int32)(unsafe.Add(a, uint32(d)+564)) = mU
	if aD == 0 {
		m4 = S
		m5 = aD
		goto at
	}
	ap = S
	w3 = w2
	w4 = aD
kX:
	h2 = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	if h2 == -2 {
		goto kY
	}
	Uv = *(*int64)(unsafe.Add(a, uint32(ap+60)))
	*(*int64)(unsafe.Add(a, uint32(wS))) = Uv
	LD = *(*int32)(unsafe.Add(a, uint32(ap+68)))
	*(*int32)(unsafe.Add(a, uint32(wS)+8)) = LD
	Uw = *(*int64)(unsafe.Add(a, uint32(ap)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+736)) = Uw
	Ux = *(*int64)(unsafe.Add(a, uint32(ap)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(ap)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+720)) = Uy
	Uz = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+712)) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+704)) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+696)) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(d)+688)) = UC
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = h2
	w5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < w5 {
		goto kZ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = w5 + 1
kZ:
	Fn1312(m, d+488, H)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mV {
		mW = mV
		goto cA
	}
	h3 = mV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = h3
	if h3 != 0 {
		mW = h3
		goto cA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	mW = h3
cA:
	if h2 == -1 {
		goto k0
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+752))
	if h4 != h2 {
		goto cB
	}
	h5 = d + 744
	LE = m.G0
	dC = LE - 16
	m.G0 = dC
	mX = 4
	w6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	LF = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	w7 = w6 << 1
	if uint32(mX) < uint32(w7) {
		goto k1
	}
	mY = mX
k2:
	Fn259(m, dC+mX, w6, LF, mY, 8, 16)
	a = m.M
	LG = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if LG != 1 {
		goto k3
	}
	LH = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	LI = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	Fn257(m, LH, LI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+556)) = m4
	Fn1885(m, d+552)
	a = m.M
	b3 = mU
	b4 = m5
	b5 = bZ
	goto p
kY:
	m4 = ap + 72
	m5 = w4
	goto at
k4:
	m4 = mU
	m5 = mZ
	goto at
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+752)) = w9
	xa = d + 616
	xb = d + 688
	xc = 72
	base.MemoryCopy(m, xa, xb, xc)
	Fn979(m, ec)
	a = m.M
	fy = m.G1
	UH = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(ec)+32)) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(ec)+24)) = UI
	UJ = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(ec)+16)) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(ec)+8)) = UK
	UL = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(ec))) = UL
	base.MemoryCopy(m, xb, xa, xc)
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	LL = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if m0 != LL {
		goto cD
	}
	h7 = d + 68
	LM = m.G0
	dD = LM - 16
	m.G0 = dD
	m1 = 4
	xd = *(*int32)(unsafe.Add(a, uint32(h7)))
	LN = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	xe = xd << 1
	if uint32(m1) < uint32(xe) {
		goto k5
	}
	m2 = m1
k6:
	Fn259(m, dD+m1, xd, LN, m2, 8, 72)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if LO != 1 {
		goto k7
	}
	LP = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	LQ = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	Fn257(m, LP, LQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k0:
	h6 = m.Env.Malloc(m, int32(48))
	a = m.M
	if h6 == 0 {
		goto kV
	}
	UF = *(*int64)(unsafe.Add(a, uint32(d)+496))
	*(*int64)(unsafe.Add(a, uint32(h6)+8)) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(d)+488))
	*(*int64)(unsafe.Add(a, uint32(h6))) = UG
	*(*int32)(unsafe.Add(a, uint32(d)+748)) = h6
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 3
	w9 = 1
	mZ = mW
	goto cC
cB:
	LK = *(*int32)(unsafe.Add(a, uint32(d)+748))
	w8 = LK + h4<<4
	UD = *(*int64)(unsafe.Add(a, uint32(d)+488))
	*(*int64)(unsafe.Add(a, uint32(w8))) = UD
	UE = *(*int64)(unsafe.Add(a, uint32(d)+496))
	*(*int64)(unsafe.Add(a, uint32(w8)+8)) = UE
	w9 = h4 + 1
	mZ = h4
	goto cC
k1:
	mY = w7
	goto k2
k3:
	LJ = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	*(*int32)(unsafe.Add(a, uint32(h5))) = mY
	*(*int32)(unsafe.Add(a, uint32(h5)+4)) = LJ
	m.G0 = dC + 16
	goto cB
cD:
	m3 = 72
	LS = *(*int32)(unsafe.Add(a, uint32(d)+72))
	base.MemoryCopy(m, LS+m0*m3, d+688, m3)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = m0 + 1
	xf = w3 + -72
	if xf != 0 {
		ap = ap + m3
		w3 = xf
		w4 = mZ
		goto kX
	}
	goto k4
k5:
	m2 = xe
	goto k6
k7:
	LR = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	*(*int32)(unsafe.Add(a, uint32(h7))) = m2
	*(*int32)(unsafe.Add(a, uint32(h7)+4)) = LR
	m.G0 = dD + 16
	goto cD
cv:
	if ed == -2 {
		goto k8
	}
	if ed < 1 {
		goto M
	}
	m.Env.Free(m, S)
	a = m.M
M:
	xv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < xv {
		goto cE
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = xw
	if xw != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cE:
	xx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < xx {
		fB = ib
		fC = ic
		fD = h8
		goto A
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = xy
	if xy != 0 {
		fB = ib
		fC = ic
		fD = h8
		goto A
	}
	xz = ib
	xA = ic
	xB = h8
	goto ct
cx:
	Mb = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aT = Mb + h9*72
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aT))) = -1
	UT = *(*int64)(unsafe.Add(a, uint32(d)+688))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = UT
	xs = 1
	*(*int32)(unsafe.Add(a, uint32(aT)+64)) = xs
	*(*int32)(unsafe.Add(a, uint32(aT)+60)) = fz
	*(*int32)(unsafe.Add(a, uint32(aT)+56)) = 3
	UU = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = UU
	UV = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(aT)+32)) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(d)+720))
	*(*int64)(unsafe.Add(a, uint32(aT)+40)) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(d)+728))
	*(*int64)(unsafe.Add(a, uint32(aT)+48)) = UY
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = h9 + xs
	ib = h9
	ic = fz
	goto cv
kS:
	m7 = xr
	goto kT
kU:
	Ma = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	*(*int32)(unsafe.Add(a, uint32(ia))) = m7
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = Ma
	m.G0 = dE + 16
	goto cx
k8:
	xt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < xt {
		goto M
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = xu
	if xu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto M
kK:
	VD = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = VD
	VE = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = VE
	MS = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = MS
	MT = *(*int32)(unsafe.Add(a, uint32(d)+704))
	MU = *(*int32)(unsafe.Add(a, uint32(d)+700))
	MV = *(*int32)(unsafe.Add(a, uint32(d)+696))
	nw = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if nw == 0 {
		goto cF
	}
	yy = nw << 3
	if yy+nw == -17 {
		goto cF
	}
	MW = *(*int32)(unsafe.Add(a, uint32(d)+264))
	m.Env.Free(m, MW-yy+-8)
	a = m.M
cF:
	iE = 1
	iF = MT
	iG = MV
	iH = MU
	iI = hY
	goto K
k9:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kM:
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = I
	Fn1965(m, d+688, d+452, 1, 0)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+700))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+692))
	nd = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if nd == -1 {
		goto la
	}
	U1 = *(*int64)(unsafe.Add(a, uint32(m8)))
	*(*int64)(unsafe.Add(a, uint32(d)+488)) = U1
	U2 = *(*int64)(unsafe.Add(a, uint32(m8)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = U2
	Mm = *(*int32)(unsafe.Add(a, uint32(m8)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = Mm
	if nd != 0 {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = ef
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = T
	xI = aG * 72
	xJ = T + xI
	*(*int32)(unsafe.Add(a, uint32(d)+468)) = xJ
	if aG == 0 {
		nn = T
		no = aG
		goto au
	}
	ar = T
	xK = xI
	xL = aG
lc:
	ie = *(*int32)(unsafe.Add(a, uint32(ar+56)))
	if ie == -2 {
		goto ld
	}
	U3 = *(*int64)(unsafe.Add(a, uint32(ar+60)))
	*(*int64)(unsafe.Add(a, uint32(xF))) = U3
	Mn = *(*int32)(unsafe.Add(a, uint32(ar+68)))
	*(*int32)(unsafe.Add(a, uint32(xF)+8)) = Mn
	U4 = *(*int64)(unsafe.Add(a, uint32(ar)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+736)) = U4
	U5 = *(*int64)(unsafe.Add(a, uint32(ar)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = U5
	U6 = *(*int64)(unsafe.Add(a, uint32(ar)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+720)) = U6
	U7 = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+712)) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+704)) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+696)) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d)+688)) = Va
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = ie
	xM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < xM {
		goto le
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = xM + 1
le:
	Fn1312(m, d+472, I)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ne {
		nf = ne
		goto cG
	}
	ig = ne + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ig
	if ig != 0 {
		nf = ig
		goto cG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	nf = ig
cG:
	if ie == -1 {
		goto lf
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)+752))
	if ih != ie {
		goto cH
	}
	ii = d + 744
	Mo = m.G0
	dF = Mo - 16
	m.G0 = dF
	ng = 4
	xN = *(*int32)(unsafe.Add(a, uint32(ii)))
	Mp = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	xO = xN << 1
	if uint32(ng) < uint32(xO) {
		goto lg
	}
	nh = ng
lh:
	Fn259(m, dF+ng, xN, Mp, nh, 8, 16)
	a = m.M
	Mq = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if Mq != 1 {
		goto li
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	Ms = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	Fn257(m, Mr, Ms)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kL:
	na = *(*int32)(unsafe.Add(a, uint32(d)+392))
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < nb {
		fF = nb
		goto cI
	}
	id = nb + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = id
	if id != 0 {
		fF = id
		goto cI
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
	fF = id
cI:
	nc = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if nc == 0 {
		fJ = -1
		fK = fF
		fL = aE
		fM = b7
		fN = aF
		goto L
	}
	xG = -1
	xH = nc << 3
	if xH+nc == -17 {
		fJ = xG
		fK = fF
		fL = aE
		fM = b7
		fN = aF
		goto L
	}
	ys = xG
	yt = fF
	yu = xH
	yv = aE
	yw = b7
	yx = aF
	goto kN
cJ:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aE = ym
	b7 = yn
	aF = yo
	goto z
cK:
	if base.B2i32(fu&255 == 1) == 0 {
		ip = aG
		goto cL
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < x9 {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = x9 + 1
lj:
	ya = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ya {
		goto lk
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ya + 1
lk:
	Fn1312(m, d+616, I)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < yb {
		goto cM
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = yc
	if yc != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cM:
	fH = m.Env.Malloc(m, int32(48))
	a = m.M
	if fH == 0 {
		goto k9
	}
	Vo = *(*int64)(unsafe.Add(a, uint32(d)+624))
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = Vo
	Vp = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(fH))) = Vp
	fI = m.G1
	Vq = *(*int64)(unsafe.Add(a, uint32(fI)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(fE)+32)) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(fI)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(fE)+24)) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(fI)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(fE)+16)) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(fI)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(fE)+8)) = Vt
	Vu = *(*int64)(unsafe.Add(a, uint32(fI)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(fE))) = Vu
	nr = *(*int32)(unsafe.Add(a, uint32(d)+76))
	MI = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if nr != MI {
		goto cN
	}
	io = d + 68
	MJ = m.G0
	dH = MJ - 16
	m.G0 = dH
	ns = 4
	yd = *(*int32)(unsafe.Add(a, uint32(io)))
	MK = *(*int32)(unsafe.Add(a, uint32(io)+4))
	ye = yd << 1
	if uint32(ns) < uint32(ye) {
		goto ll
	}
	nt = ns
lm:
	Fn259(m, dH+ns, yd, MK, nt, 8, 72)
	a = m.M
	ML = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if ML != 1 {
		goto ln
	}
	MM = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	MN = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	Fn257(m, MM, MN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	x5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < x5 {
		goto cO
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = x6
	if x6 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cO:
	x7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < x7 {
		aE = ca
		b7 = cb
		aF = cc
		goto z
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = x8
	if x8 != 0 {
		aE = ca
		b7 = cb
		aF = cc
		goto z
	}
	ym = ca
	yn = cb
	yo = cc
	goto cJ
lo:
	MH = Fn1966(m, d+264, b9, b8)
	a = m.M
	if MH == 0 {
		im = b8
		in = b9
		goto cK
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < x3 {
		ca = b8
		cb = aG
		cc = b9
		goto q
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = x4
	if x4 != 0 {
		ca = b8
		cb = aG
		cc = b9
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ca = b8
	cb = aG
	cc = b9
	goto q
lp:
	MG = Fn1966(m, d+264, T, aG)
	a = m.M
	if MG == 0 {
		im = aE
		in = aF
		goto cK
	}
	if 4294967293 < uint32(ef+-1) {
		ca = aE
		cb = aG
		cc = aF
		goto q
	}
	m.Env.Free(m, T)
	a = m.M
	ca = aE
	cb = aG
	cc = aF
	goto q
N:
	xZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < xZ {
		goto cP
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = x0
	if x0 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cP:
	x1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < x1 {
		el = eg
		em = eh
		en = ei
		eo = ej
		ep = ek
		goto as
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = x2
	if x2 != 0 {
		el = eg
		em = eh
		en = ei
		eo = ej
		ep = ek
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	el = eg
	em = eh
	en = ei
	eo = ej
	ep = ek
	goto as
la:
	if ef != -2 {
		goto lp
	}
	Fn1263(m, d+688, T)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+696))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+692))
	il = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if il == -1 {
		goto lo
	}
	Vm = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = Vm
	Vn = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = Vn
	MF = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = MF
	np = *(*int32)(unsafe.Add(a, uint32(d)+704))
	nq = *(*int32)(unsafe.Add(a, uint32(d)+700))
	xX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < xX {
		eg = il
		eh = np
		ei = b8
		ej = nq
		ek = b9
		goto N
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = xY
	if xY != 0 {
		eg = il
		eh = np
		ei = b8
		ej = nq
		ek = b9
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	eg = il
	eh = np
	ei = b8
	ej = nq
	ek = b9
	goto N
lb:
	MD = *(*int32)(unsafe.Add(a, uint32(d)+704))
	ME = *(*int32)(unsafe.Add(a, uint32(d)+504))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = ME
	Vk = *(*int64)(unsafe.Add(a, uint32(d)+496))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(d)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = Vl
	eg = nd
	eh = MD
	ei = T
	ej = aG
	ek = ef
	goto N
lq:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = nn
	Fn1885(m, d+456)
	a = m.M
	ca = aE
	cb = no
	cc = aF
	goto q
ld:
	nn = ar + 72
	no = xL
	goto au
lr:
	nn = xJ
	no = ni
	goto au
cQ:
	*(*int32)(unsafe.Add(a, uint32(d)+752)) = xQ
	xR = d + 616
	xS = d + 688
	xT = 72
	base.MemoryCopy(m, xR, xS, xT)
	Fn979(m, ee)
	a = m.M
	fG = m.G1
	Vf = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(ee)+32)) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(ee)+24)) = Vg
	Vh = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(ee)+16)) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(ee)+8)) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(ee))) = Vj
	base.MemoryCopy(m, xS, xR, xT)
	nj = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Mv = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if nj != Mv {
		goto cR
	}
	ik = d + 68
	Mw = m.G0
	dG = Mw - 16
	m.G0 = dG
	nk = 4
	xU = *(*int32)(unsafe.Add(a, uint32(ik)))
	Mx = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	xV = xU << 1
	if uint32(nk) < uint32(xV) {
		goto ls
	}
	nl = nk
lt:
	Fn259(m, dG+nk, xU, Mx, nl, 8, 72)
	a = m.M
	My = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if My != 1 {
		goto lu
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	MA = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	Fn257(m, Mz, MA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lf:
	ij = m.Env.Malloc(m, int32(48))
	a = m.M
	if ij == 0 {
		goto lq
	}
	Vd = *(*int64)(unsafe.Add(a, uint32(d)+480))
	*(*int64)(unsafe.Add(a, uint32(ij)+8)) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(d)+472))
	*(*int64)(unsafe.Add(a, uint32(ij))) = Ve
	*(*int32)(unsafe.Add(a, uint32(d)+748)) = ij
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 3
	xQ = 1
	ni = nf
	goto cQ
cH:
	Mu = *(*int32)(unsafe.Add(a, uint32(d)+748))
	xP = Mu + ih<<4
	Vb = *(*int64)(unsafe.Add(a, uint32(d)+472))
	*(*int64)(unsafe.Add(a, uint32(xP))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(d)+480))
	*(*int64)(unsafe.Add(a, uint32(xP)+8)) = Vc
	xQ = ih + 1
	ni = ih
	goto cQ
lg:
	nh = xO
	goto lh
li:
	Mt = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*int32)(unsafe.Add(a, uint32(ii))) = nh
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = Mt
	m.G0 = dF + 16
	goto cH
cR:
	nm = 72
	MC = *(*int32)(unsafe.Add(a, uint32(d)+72))
	base.MemoryCopy(m, MC+nj*nm, d+688, nm)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = nj + 1
	xW = xK + -72
	if xW != 0 {
		ar = ar + nm
		xK = xW
		xL = ni
		goto lc
	}
	goto lr
ls:
	nl = xV
	goto lt
lu:
	MB = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	*(*int32)(unsafe.Add(a, uint32(ik))) = nl
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = MB
	m.G0 = dG + 16
	goto cR
cL:
	if ef == -2 {
		goto lv
	}
	if 4294967293 < uint32(ef+-1) {
		goto O
	}
	m.Env.Free(m, T)
	a = m.M
O:
	yi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < yi {
		goto cS
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = yj
	if yj != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cS:
	yk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < yk {
		aE = im
		b7 = ip
		aF = in
		goto z
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = yl
	if yl != 0 {
		aE = im
		b7 = ip
		aF = in
		goto z
	}
	ym = im
	yn = ip
	yo = in
	goto cJ
cN:
	MP = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aU = MP + nr*72
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(aU))) = -1
	Vv = *(*int64)(unsafe.Add(a, uint32(d)+688))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = Vv
	yf = 1
	*(*int32)(unsafe.Add(a, uint32(aU)+64)) = yf
	*(*int32)(unsafe.Add(a, uint32(aU)+60)) = fH
	*(*int32)(unsafe.Add(a, uint32(aU)+56)) = 3
	Vw = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = Vx
	Vy = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(aU)+32)) = Vy
	Vz = *(*int64)(unsafe.Add(a, uint32(d)+720))
	*(*int64)(unsafe.Add(a, uint32(aU)+40)) = Vz
	VA = *(*int64)(unsafe.Add(a, uint32(d)+728))
	*(*int64)(unsafe.Add(a, uint32(aU)+48)) = VA
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = nr + yf
	ip = fH
	goto cL
ll:
	nt = ye
	goto lm
ln:
	MO = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	*(*int32)(unsafe.Add(a, uint32(io))) = nt
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = MO
	m.G0 = dH + 16
	goto cN
lv:
	yg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < yg {
		goto O
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = yh
	if yh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto O
kJ:
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = iq
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = fO
	*(*int32)(unsafe.Add(a, uint32(d)+396)) = fP
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = fQ
	ny = d + 708
	fR = d + 696
	eq = d + 632
	yA = d + 748
	aH = fP
	cd = fO
	aI = fQ
B:
	Fn1998(m, d+408, d+392)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if nz == -2 {
		goto lw
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+416))
	J = *(*int32)(unsafe.Add(a, uint32(d)+412))
	if nz == -1 {
		goto lx
	}
	VH = *(*int64)(unsafe.Add(a, uint32(d)+428))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(d)+436))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = VI
	M0 = *(*int32)(unsafe.Add(a, uint32(d)+444))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = M0
	M1 = *(*int32)(unsafe.Add(a, uint32(d)+424))
	M2 = *(*int32)(unsafe.Add(a, uint32(d)+420))
	ex = nz
	ey = M1
	ez = as
	eA = M2
	eB = J
	goto J
ly:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lx:
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = J
	Fn1965(m, d+688, d+452, 1, 0)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+700))
	er = *(*int32)(unsafe.Add(a, uint32(d)+692))
	nD = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if nD == -1 {
		goto lz
	}
	VJ = *(*int64)(unsafe.Add(a, uint32(ny)))
	*(*int64)(unsafe.Add(a, uint32(d)+488)) = VJ
	VK = *(*int64)(unsafe.Add(a, uint32(ny)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = VK
	M3 = *(*int32)(unsafe.Add(a, uint32(ny)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = M3
	if nD != 0 {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = er
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = U
	yD = aJ * 72
	yE = U + yD
	*(*int32)(unsafe.Add(a, uint32(d)+468)) = yE
	if aJ == 0 {
		nN = U
		nO = aJ
		goto av
	}
	at = U
	yF = yD
	yG = aJ
lB:
	it = *(*int32)(unsafe.Add(a, uint32(at+56)))
	if it == -2 {
		goto lC
	}
	VL = *(*int64)(unsafe.Add(a, uint32(at+60)))
	*(*int64)(unsafe.Add(a, uint32(yA))) = VL
	M4 = *(*int32)(unsafe.Add(a, uint32(at+68)))
	*(*int32)(unsafe.Add(a, uint32(yA)+8)) = M4
	VM = *(*int64)(unsafe.Add(a, uint32(at)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+736)) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(at)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(at)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+720)) = VO
	VP = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+712)) = VP
	VQ = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+704)) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+696)) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(d)+688)) = VS
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = it
	yH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < yH {
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = yH + 1
lD:
	Fn1312(m, d+472, J)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nE {
		nF = nE
		goto cT
	}
	iu = nE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iu
	if iu != 0 {
		nF = iu
		goto cT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	nF = iu
cT:
	if it == -1 {
		goto lE
	}
	iv = *(*int32)(unsafe.Add(a, uint32(d)+752))
	if iv != it {
		goto cU
	}
	iw = d + 744
	M5 = m.G0
	dI = M5 - 16
	m.G0 = dI
	nG = 4
	yI = *(*int32)(unsafe.Add(a, uint32(iw)))
	M6 = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	yJ = yI << 1
	if uint32(nG) < uint32(yJ) {
		goto lF
	}
	nH = nG
lG:
	Fn259(m, dI+nG, yI, M6, nH, 8, 16)
	a = m.M
	M7 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if M7 != 1 {
		goto lH
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	M9 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	Fn257(m, M8, M9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lw:
	nA = *(*int32)(unsafe.Add(a, uint32(d)+392))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < nB {
		fS = nB
		goto cV
	}
	is = nB + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = is
	if is != 0 {
		fS = is
		goto cV
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
	fS = is
cV:
	nC = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if nC == 0 {
		fW = -1
		fX = fS
		fY = aH
		fZ = cd
		f0 = aI
		goto y
	}
	yB = -1
	yC = nC << 3
	if yC+nC == -17 {
		fW = yB
		fX = fS
		fY = aH
		fZ = cd
		f0 = aI
		goto y
	}
	zn = yB
	zo = fS
	zp = yC
	zq = aH
	zr = cd
	zs = aI
	goto cq
cW:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aH = zh
	cd = zi
	aI = zj
	goto B
cX:
	if base.B2i32(fu&255 == 1) == 0 {
		iD = aJ
		goto cY
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < y4 {
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = y4 + 1
lI:
	y5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < y5 {
		goto lJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = y5 + 1
lJ:
	Fn1312(m, d+616, J)
	a = m.M
	y6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < y6 {
		goto cZ
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = y7
	if y7 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cZ:
	fU = m.Env.Malloc(m, int32(48))
	a = m.M
	if fU == 0 {
		goto ly
	}
	V6 = *(*int64)(unsafe.Add(a, uint32(d)+624))
	*(*int64)(unsafe.Add(a, uint32(fU)+8)) = V6
	V7 = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(fU))) = V7
	fV = m.G1
	V8 = *(*int64)(unsafe.Add(a, uint32(fV)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(fR)+32)) = V8
	V9 = *(*int64)(unsafe.Add(a, uint32(fV)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(fR)+24)) = V9
	Wa = *(*int64)(unsafe.Add(a, uint32(fV)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(fR)+16)) = Wa
	Wb = *(*int64)(unsafe.Add(a, uint32(fV)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(fR)+8)) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(fV)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(fR))) = Wc
	nR = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Np = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if nR != Np {
		goto c0
	}
	iC = d + 68
	Nq = m.G0
	dK = Nq - 16
	m.G0 = dK
	nS = 4
	y8 = *(*int32)(unsafe.Add(a, uint32(iC)))
	Nr = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	y9 = y8 << 1
	if uint32(nS) < uint32(y9) {
		goto lK
	}
	nT = nS
lL:
	Fn259(m, dK+nS, y8, Nr, nT, 8, 72)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if Ns != 1 {
		goto lM
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	Nu = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	Fn257(m, Nt, Nu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	y0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < y0 {
		goto c1
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = y1
	if y1 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
c1:
	y2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < y2 {
		aH = cg
		cd = ch
		aI = ci
		goto B
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = y3
	if y3 != 0 {
		aH = cg
		cd = ch
		aI = ci
		goto B
	}
	zh = cg
	zi = ch
	zj = ci
	goto cW
lN:
	No = Fn1966(m, d+264, cf, ce)
	a = m.M
	if No == 0 {
		iA = ce
		iB = cf
		goto cX
	}
	yY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yY {
		cg = ce
		ch = aJ
		ci = cf
		goto r
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = yZ
	if yZ != 0 {
		cg = ce
		ch = aJ
		ci = cf
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	cg = ce
	ch = aJ
	ci = cf
	goto r
lO:
	Nn = Fn1966(m, d+264, U, aJ)
	a = m.M
	if Nn == 0 {
		iA = aH
		iB = aI
		goto cX
	}
	if 4294967293 < uint32(er+-1) {
		cg = aH
		ch = aJ
		ci = aI
		goto r
	}
	m.Env.Free(m, U)
	a = m.M
	cg = aH
	ch = aJ
	ci = aI
	goto r
P:
	yU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < yU {
		goto c2
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = yV
	if yV != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
c2:
	yW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < yW {
		ex = es
		ey = et
		ez = eu
		eA = ev
		eB = ew
		goto J
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = yX
	if yX != 0 {
		ex = es
		ey = et
		ez = eu
		eA = ev
		eB = ew
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ex = es
	ey = et
	ez = eu
	eA = ev
	eB = ew
	goto J
lz:
	if er != -2 {
		goto lO
	}
	Fn1263(m, d+688, U)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(d)+696))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+692))
	iz = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if iz == -1 {
		goto lN
	}
	V4 = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = V5
	Nm = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = Nm
	nP = *(*int32)(unsafe.Add(a, uint32(d)+704))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+700))
	yS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yS {
		es = iz
		et = nP
		eu = ce
		ev = nQ
		ew = cf
		goto P
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = yT
	if yT != 0 {
		es = iz
		et = nP
		eu = ce
		ev = nQ
		ew = cf
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	es = iz
	et = nP
	eu = ce
	ev = nQ
	ew = cf
	goto P
lA:
	Nk = *(*int32)(unsafe.Add(a, uint32(d)+704))
	Nl = *(*int32)(unsafe.Add(a, uint32(d)+504))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = Nl
	V2 = *(*int64)(unsafe.Add(a, uint32(d)+496))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = V2
	V3 = *(*int64)(unsafe.Add(a, uint32(d)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = V3
	es = nD
	et = Nk
	eu = U
	ev = aJ
	ew = er
	goto P
lP:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = nN
	Fn1885(m, d+456)
	a = m.M
	cg = aH
	ch = nO
	ci = aI
	goto r
lC:
	nN = at + 72
	nO = yG
	goto av
lQ:
	nN = yE
	nO = nI
	goto av
c3:
	*(*int32)(unsafe.Add(a, uint32(d)+752)) = yL
	yM = d + 616
	yN = d + 688
	yO = 72
	base.MemoryCopy(m, yM, yN, yO)
	Fn979(m, eq)
	a = m.M
	fT = m.G1
	VX = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(eq)+32)) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(eq)+24)) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(eq)+16)) = VZ
	V0 = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(eq)+8)) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(eq))) = V1
	base.MemoryCopy(m, yN, yM, yO)
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Nc = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if nJ != Nc {
		goto c4
	}
	iy = d + 68
	Nd = m.G0
	dJ = Nd - 16
	m.G0 = dJ
	nK = 4
	yP = *(*int32)(unsafe.Add(a, uint32(iy)))
	Ne = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	yQ = yP << 1
	if uint32(nK) < uint32(yQ) {
		goto lR
	}
	nL = nK
lS:
	Fn259(m, dJ+nK, yP, Ne, nL, 8, 72)
	a = m.M
	Nf = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if Nf != 1 {
		goto lT
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	Nh = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	Fn257(m, Ng, Nh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lE:
	ix = m.Env.Malloc(m, int32(48))
	a = m.M
	if ix == 0 {
		goto lP
	}
	VV = *(*int64)(unsafe.Add(a, uint32(d)+480))
	*(*int64)(unsafe.Add(a, uint32(ix)+8)) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(d)+472))
	*(*int64)(unsafe.Add(a, uint32(ix))) = VW
	*(*int32)(unsafe.Add(a, uint32(d)+748)) = ix
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 3
	yL = 1
	nI = nF
	goto c3
cU:
	Nb = *(*int32)(unsafe.Add(a, uint32(d)+748))
	yK = Nb + iv<<4
	VT = *(*int64)(unsafe.Add(a, uint32(d)+472))
	*(*int64)(unsafe.Add(a, uint32(yK))) = VT
	VU = *(*int64)(unsafe.Add(a, uint32(d)+480))
	*(*int64)(unsafe.Add(a, uint32(yK)+8)) = VU
	yL = iv + 1
	nI = iv
	goto c3
lF:
	nH = yJ
	goto lG
lH:
	Na = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	*(*int32)(unsafe.Add(a, uint32(iw))) = nH
	*(*int32)(unsafe.Add(a, uint32(iw)+4)) = Na
	m.G0 = dI + 16
	goto cU
c4:
	nM = 72
	Nj = *(*int32)(unsafe.Add(a, uint32(d)+72))
	base.MemoryCopy(m, Nj+nJ*nM, d+688, nM)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = nJ + 1
	yR = yF + -72
	if yR != 0 {
		at = at + nM
		yF = yR
		yG = nI
		goto lB
	}
	goto lQ
lR:
	nL = yQ
	goto lS
lT:
	Ni = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	*(*int32)(unsafe.Add(a, uint32(iy))) = nL
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = Ni
	m.G0 = dJ + 16
	goto c4
cY:
	if er == -2 {
		goto lU
	}
	if 4294967293 < uint32(er+-1) {
		goto Q
	}
	m.Env.Free(m, U)
	a = m.M
Q:
	zd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < zd {
		goto c5
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ze
	if ze != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
c5:
	zf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < zf {
		aH = iA
		cd = iD
		aI = iB
		goto B
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = zg
	if zg != 0 {
		aH = iA
		cd = iD
		aI = iB
		goto B
	}
	zh = iA
	zi = iD
	zj = iB
	goto cW
c0:
	Nw = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aV = Nw + nR*72
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aV))) = -1
	Wd = *(*int64)(unsafe.Add(a, uint32(d)+688))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = Wd
	za = 1
	*(*int32)(unsafe.Add(a, uint32(aV)+64)) = za
	*(*int32)(unsafe.Add(a, uint32(aV)+60)) = fU
	*(*int32)(unsafe.Add(a, uint32(aV)+56)) = 3
	We = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = We
	Wf = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(aV)+32)) = Wg
	Wh = *(*int64)(unsafe.Add(a, uint32(d)+720))
	*(*int64)(unsafe.Add(a, uint32(aV)+40)) = Wh
	Wi = *(*int64)(unsafe.Add(a, uint32(d)+728))
	*(*int64)(unsafe.Add(a, uint32(aV)+48)) = Wi
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = nR + za
	iD = fU
	goto cY
lK:
	nT = y9
	goto lL
lM:
	Nv = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	*(*int32)(unsafe.Add(a, uint32(iC))) = nT
	*(*int32)(unsafe.Add(a, uint32(iC)+4)) = Nv
	m.G0 = dK + 16
	goto c0
lU:
	zb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < zb {
		goto Q
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = zc
	if zc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto Q
hj:
	zO = base.B2i32(wP == 0)
	NI = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = NI
	Ws = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = Ws
	NJ = m.G1
	Fn412(m, d+688, d+264, NJ+492880)
	a = m.M
	zP = 1
	NK = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if NK != zP {
		goto lV
	}
	Bq = *(*int64)(unsafe.Add(a, uint32(d)+720))
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = Bq
	Br = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = Bt
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+692)) = Bt
	Wt = *(*int64)(unsafe.Add(a, uint32(d)+688))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = Wt
	*(*int64)(unsafe.Add(a, uint32(d)+700)) = Bs
	Wu = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = Wu
	*(*int64)(unsafe.Add(a, uint32(d)+708)) = Br
	Wv = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = Wv
	*(*int64)(unsafe.Add(a, uint32(d)+716)) = Bq
	Ww = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = Ww
	NL = *(*int32)(unsafe.Add(a, uint32(d)+720))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = NL
	n4 = zO
	a9 = d
	iM = zP
	f6 = 0
	iN = bY
	goto aB
hm:
	zL = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < zL {
		goto am
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = zM
	if zM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
	goto am
lV:
	NM = *(*int32)(unsafe.Add(a, uint32(d)+692))
	Fn1989(m, d+616, NM, bY)
	a = m.M
	NN = *(*int32)(unsafe.Add(a, uint32(d)+616))
	if NN == 1 {
		Bu = *(*int64)(unsafe.Add(a, uint32(d)+648))
		*(*int64)(unsafe.Add(a, uint32(d)+288)) = Bu
		Bv = *(*int64)(unsafe.Add(a, uint32(d)+640))
		*(*int64)(unsafe.Add(a, uint32(d)+280)) = Bv
		Bw = *(*int64)(unsafe.Add(a, uint32(d)+632))
		*(*int64)(unsafe.Add(a, uint32(d)+272)) = Bw
		Bx = *(*int64)(unsafe.Add(a, uint32(d)+624))
		*(*int64)(unsafe.Add(a, uint32(d)+264)) = Bx
		*(*int32)(unsafe.Add(a, uint32(z))) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+692)) = Bx
		Wx = *(*int64)(unsafe.Add(a, uint32(d)+688))
		*(*int64)(unsafe.Add(a, uint32(z)+4)) = Wx
		*(*int64)(unsafe.Add(a, uint32(d)+700)) = Bw
		Wy = *(*int64)(unsafe.Add(a, uint32(d)+696))
		*(*int64)(unsafe.Add(a, uint32(z)+12)) = Wy
		*(*int64)(unsafe.Add(a, uint32(d)+708)) = Bv
		Wz = *(*int64)(unsafe.Add(a, uint32(d)+704))
		*(*int64)(unsafe.Add(a, uint32(z)+20)) = Wz
		*(*int64)(unsafe.Add(a, uint32(d)+716)) = Bu
		WA = *(*int64)(unsafe.Add(a, uint32(d)+712))
		*(*int64)(unsafe.Add(a, uint32(z)+28)) = WA
		NO = *(*int32)(unsafe.Add(a, uint32(d)+720))
		*(*int32)(unsafe.Add(a, uint32(z)+36)) = NO
		zQ = 0
		n4 = zO
		a9 = d
		iM = zQ
		f6 = zQ
		iN = bY
		goto aB
	}
	NP = *(*int32)(unsafe.Add(a, uint32(d)+620))
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = NP
	Fn1266(m, d+68)
	a = m.M
	goto bL
dz:
	n5 = *(*int32)(unsafe.Add(a, uint32(a9)+204))
	if n5 == 0 {
		goto c6
	}
	z1 = n5 << 3
	if z1+n5 == -17 {
		goto c6
	}
	m.Env.Free(m, z0-z1+-8)
	a = m.M
c6:
	Fn1266(m, a9+68)
	a = m.M
	if iM != 0 {
		iO = a9
		n6 = f6
		f7 = iN
		goto U
	}
	goto dA
di:
	z8 = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < z8 {
		goto S
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = z9
	if z9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
	goto S
}
func Fn2765(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, b, ab, ac, s, ad, ae, af, ag, ah, w, ai, x, aj, ak, al int32
	var y, am, z, e, an, A, ao, B, C, D, E, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, F, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, d, aT, aU, k, aV, G int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, H, a6, a7, a8, I, a9 int32
	var ba, bb, J, g, bc, bd, be, l, bf, bg, bh, bi, K, bj, bk, L int32
	var h, bl, bm, bn, bo, bp, bq, n, N, br, bs, bt, bu, bv, bw, t int32
	var bx, by, bz, bA, O, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var u, P, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, i, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, o, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, p, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, q, dg, dh, di, dj, dk, dl, v, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, Q, dA, R, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, r, dL, S, dM, dN, dO, T, U, dP, dQ, dR, dS int32
	var dT, f, dU, dV, V, dW, W, dX, dY, X, Y, Z, j, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, c int32
	var el, em, en, eo, ep, eq int64
	aa = m.G0
	b = aa - 32
	m.G0 = b
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch ab {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	s = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, s+85731, 2)
	a = m.M
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	w = 4
	ai = m.G2
	x = Fn302(m, b+12, s+479826, w, b+w, ai+340)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	y = m.T0[al].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if am != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if an&128 != 0 {
		goto l
	}
	A = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	B = z & 1
	if B != 0 {
		goto m
	}
	C = A + 75093
n:
	if B != 0 {
		goto o
	}
	D = 3
p:
	E = e + 4
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, C, D)
	a = m.M
	if ar != 0 {
		goto c
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, as+461950, 4)
	a = m.M
	if aw != 0 {
		goto c
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	F = e + 4
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, ax+209296, 2)
	a = m.M
	if aB != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	aE = Fn2808(m, y, aC, aD)
	a = m.M
	if aE == 0 {
		goto d
	}
c:
	c = 1
a:
	m.G0 = b + 32
	return c & 1
e:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ea&128 != 0 {
		goto q
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	ef = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, ec, eb+75274, 2)
	a = m.M
	c = ef
	goto a
k:
	df = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	dj = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, dg, df+85817, 6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if dj != 0 {
		f = 1
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if dk&128 != 0 {
		goto r
	}
	dl = m.G1
	v = 1
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, dm, dl+75093, 3)
	a = m.M
	if dp != 0 {
		f = v
		goto b
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	du = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, dr, dq+461950, 4)
	a = m.M
	if du != 0 {
		f = v
		goto b
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dz = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, dw, dv+209296, 2)
	a = m.M
	if dz != 0 {
		f = v
		goto b
	}
	Q = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	dB = *(*int32)(unsafe.Add(a, uint32(Q+602412+R<<2)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(Q+491364+R))))
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dF = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, dA, dB, dC)
	a = m.M
	f = dF
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(f)
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 12
	dW = *(*int32)(unsafe.Add(a, uint32(dV+V)))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(W)
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	dY = Fn302(m, b+V, dU+461482, 5, dX, dW)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	Z = X | Y
	if X != W {
		c = Z
		goto a
	}
	if Y&1 != 0 {
		c = Z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if dZ&128 != 0 {
		goto s
	}
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d4 = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, d1, d0+75274, 2)
	a = m.M
	c = d4
	goto a
j:
	bW = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, bX, bW+476576, 5)
	a = m.M
	if b0 == 0 {
		goto t
	}
	c = 1
	goto a
i:
	bq = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	N = 1
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, br, bq+85733, 4)
	a = m.M
	if bu != 0 {
		c = N
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bv&128 != 0 {
		goto u
	}
	bw = m.G1
	t = 1
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, bx, bw+75101, t)
	a = m.M
	if bA != 0 {
		c = t
		goto a
	}
	O = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(O+602060+n<<2)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(O+491276+n))))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, bB, bC, bD)
	a = m.M
	if bG == 0 {
		goto f
	}
	c = t
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aT&128 != 0 {
		goto v
	}
	aU = m.G1
	k = 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	G = d + 4
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, aU+208540, 2)
	a = m.M
	if aY != 0 {
		c = k
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, a0, aZ+479834, 7)
	a = m.M
	if a3 != 0 {
		c = k
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	H = d + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, a5, a4+209296, 2)
	a = m.M
	if a8 != 0 {
		c = k
		goto a
	}
	I = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	bb = m.G0
	J = 16
	g = bb - J
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + I
	bc = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bc+66)<<32 | base.I64_extend_i32_u(g+I)
	bd = m.G1
	be = Fn421(m, a9, ba, bd+33736, g+8)
	a = m.M
	m.G0 = g + J
	if be != 0 {
		c = k
		goto a
	}
	goto e
l:
	if z&1 != 0 {
		goto w
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, aF+75096, 3)
	a = m.M
	if aJ != 0 {
		goto c
	}
w:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aK)
	el = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = el
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 11
	aM = Fn838(m, b+20, aL+461950, 4)
	a = m.M
	if aM != 0 {
		goto c
	}
	aN = m.G1
	aO = Fn838(m, b+20, aN+209296, 2)
	a = m.M
	if aO != 0 {
		goto c
	}
	aP = m.G1
	aQ = Fn2808(m, y, b+20, aP+521756)
	a = m.M
	if aQ != 0 {
		goto c
	}
	aR = m.G1
	aS = Fn838(m, b+20, aR+75099, 2)
	a = m.M
	if aS == 0 {
		goto d
	}
	c = 1
	goto a
m:
	C = A + 208540
	goto n
o:
	D = 2
	goto p
v:
	em = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = em
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(l)
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 11
	bg = Fn838(m, b+20, bf+479834, 7)
	a = m.M
	if bg != 0 {
		c = l
		goto a
	}
	bh = m.G1
	bi = Fn838(m, b+20, bh+209296, 2)
	a = m.M
	if bi != 0 {
		c = l
		goto a
	}
	K = 4
	bj = m.G1
	bk = m.G0
	L = 16
	h = bk - L
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + K
	bl = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(bl+66)<<32 | base.I64_extend_i32_u(h+K)
	bm = m.G1
	bn = Fn421(m, b+20, bj+521756, bm+33736, h+8)
	a = m.M
	m.G0 = h + L
	if bn != 0 {
		c = l
		goto a
	}
	bo = m.G1
	bp = Fn838(m, b+20, bo+75099, 2)
	a = m.M
	if bp == 0 {
		goto e
	}
	c = 1
	goto a
f:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, bS, bR+209096, 1)
	a = m.M
	c = bV
	goto a
u:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, bI, bH+75102, 2)
	a = m.M
	if bL != 0 {
		c = N
		goto a
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(u)
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = en
	P = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(P+602236+n<<2)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(P+491320+n))))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	bO = Fn838(m, b+20, bM, bN)
	a = m.M
	if bO != 0 {
		c = u
		goto a
	}
	bP = m.G1
	bQ = Fn838(m, b+20, bP+75099, 2)
	a = m.M
	if bQ != 0 {
		c = u
		goto a
	}
	goto f
t:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if b1&128 != 0 {
		goto x
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, b3, b2+75093, 3)
	a = m.M
	if b6 == 0 {
		goto y
	}
	c = 1
	goto a
g:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if cz&128 != 0 {
		goto z
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, cB, cA+208540, 2)
	a = m.M
	if cE == 0 {
		goto A
	}
	c = 1
	goto a
x:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, cm, cl+75096, 3)
	a = m.M
	if cp == 0 {
		goto B
	}
	c = 1
	goto a
y:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b8, b7+461950, 4)
	a = m.M
	if cb != 0 {
		c = 1
		goto a
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, cd, cc+209296, 2)
	a = m.M
	if cg != 0 {
		c = 1
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = Fn2808(m, ch, ci, cj)
	a = m.M
	if ck == 0 {
		goto g
	}
	c = 1
	goto a
B:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eo
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	cr = Fn838(m, b+20, cq+461950, 4)
	a = m.M
	if cr != 0 {
		c = o
		goto a
	}
	cs = m.G1
	ct = Fn838(m, b+20, cs+209296, 2)
	a = m.M
	if ct != 0 {
		c = o
		goto a
	}
	cu = m.G1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	cw = Fn2808(m, cv, b+20, cu+521756)
	a = m.M
	if cw != 0 {
		c = o
		goto a
	}
	cx = m.G1
	cy = Fn838(m, b+20, cx+75099, 2)
	a = m.M
	if cy == 0 {
		goto g
	}
	c = 1
	goto a
h:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if c4&128 != 0 {
		goto C
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, c6, c5+75274, 2)
	a = m.M
	c = c9
	goto a
D:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = Fn783(m, cZ, c0, c1, c2)
	a = m.M
	if c3 != 0 {
		c = 1
		goto a
	}
	goto h
z:
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ep
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	cQ = Fn838(m, b+20, cP+479834, 7)
	a = m.M
	if cQ != 0 {
		c = p
		goto a
	}
	cR = m.G1
	cS = Fn838(m, b+20, cR+209296, 2)
	a = m.M
	if cS != 0 {
		c = p
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = Fn783(m, cU, cV, b+20, cT+521756)
	a = m.M
	if cW != 0 {
		c = p
		goto a
	}
	cX = m.G1
	cY = Fn838(m, b+20, cX+75099, 2)
	a = m.M
	if cY == 0 {
		goto h
	}
	c = 1
	goto a
A:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cJ = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, cG, cF+479834, 7)
	a = m.M
	if cJ != 0 {
		c = 1
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cO = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, cL, cK+209296, 2)
	a = m.M
	if cO == 0 {
		goto D
	}
	c = 1
	goto a
C:
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	de = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, db, da+208578, 1)
	a = m.M
	c = de
	goto a
r:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	dK = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, dH, dG+75096, 3)
	a = m.M
	if dK != 0 {
		f = 1
		goto b
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(r)
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eq
	dL = m.G1
	S = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + S
	dM = Fn838(m, b+20, dL+461950, S)
	a = m.M
	if dM != 0 {
		f = r
		goto b
	}
	dN = m.G1
	dO = Fn838(m, b+20, dN+209296, 2)
	a = m.M
	if dO != 0 {
		f = r
		goto b
	}
	T = m.G1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	dP = *(*int32)(unsafe.Add(a, uint32(T+602588+U<<2)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(T+491408+U))))
	dR = Fn838(m, b+20, dP, dQ)
	a = m.M
	if dR != 0 {
		f = r
		goto b
	}
	dS = m.G1
	dT = Fn838(m, b+20, dS+75099, 2)
	a = m.M
	f = dT
	goto b
s:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, d6, d5+208578, 1)
	a = m.M
	c = d9
	goto a
q:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	ek = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, eh, eg+208578, 1)
	a = m.M
	c = ek
	goto a
}
