"""Numerical checks for the research draft; no model weights or GPU required."""

import json
from pathlib import Path

import numpy as np

rng = np.random.default_rng(20261112)
L, D, U, OUTPUT_DIM = 500, 8, 3, 5
A = np.exp((-rng.uniform(.2, 2, D) + 1j * rng.uniform(0, 7, D)) / 25)
B = (rng.normal(size=(D, U)) + 1j * rng.normal(size=(D, U))) * .02
C = rng.normal(size=(OUTPUT_DIM, D)) + 1j * rng.normal(size=(OUTPUT_DIM, D))
u = rng.normal(size=(L, U))
x0 = rng.normal(size=D) + 1j * rng.normal(size=D)


def rollout(inputs, state):
    outputs = []
    for row in inputs:
        state = A * state + B @ row
        outputs.append(C @ state)
    return np.asarray(outputs), state


y, final = rollout(u, x0.copy())
powers = A[None, :] ** np.arange(L)[:, None]
K = np.einsum('od,ld,du->lou', C, powers, B)
nfft = 1 << (2 * L - 2).bit_length()
Y = np.einsum('lou,lu->lo', np.fft.fft(K, nfft, axis=0), np.fft.fft(u, nfft, axis=0))
yfft = np.fft.ifft(Y, axis=0)[:L]
yfft += np.einsum('od,ld,d->lo', C, A[None, :] ** np.arange(1, L + 1)[:, None], x0)
fft_error = float(np.max(np.abs(y - yfft)))
assert fft_error < 1e-10

state = x0.copy()
parts = []
for start in range(0, L, 10):
    block, state = rollout(u[start:start + 10], state)
    parts.append(block)
chunk_error = float(np.max(np.abs(np.concatenate(parts) - y)))
assert chunk_error < 1e-12

u_future = u.copy()
u_future[250:] += 100
future_y, _ = rollout(u_future, x0.copy())
causal_error = float(np.max(np.abs(future_y[:250] - y[:250])))
assert causal_error == 0

rho = float(np.max(np.abs(A)))
state = x0.copy()
max_bound_ratio = 0.
Umax = np.linalg.norm(u, axis=1).max()
for n, row in enumerate(u, 1):
    state = A * state + B @ row
    bound = rho ** n * np.linalg.norm(x0) + np.linalg.norm(B, 2) * Umax * (1 - rho ** n) / (1 - rho)
    max_bound_ratio = max(max_bound_ratio, float(np.linalg.norm(state) / bound))
assert max_bound_ratio <= 1 + 1e-12

# Exact Euler trajectory equivalence for fixed prior and same time mesh.
mu = rng.normal(size=(10, 12))
m = rng.normal(size=mu.shape)
r = m.copy()
for tau in np.arange(10) / 10:
    field = np.tanh(m) + .1 * tau
    residual_field = np.tanh(r + tau * mu) + .1 * tau - mu
    m += .1 * field
    r += .1 * residual_field
wrapper_error = float(np.max(np.abs(m - (r + mu))))
assert wrapper_error < 1e-12

# Affine scan composition and bounded affect EMA.
a1, a2 = rng.uniform(.1, .99, (2, 6))
b1, b2, xx = rng.normal(size=(3, 6))
scan_error = float(np.max(np.abs(a2 * (a1 * xx + b1) + b2 - ((a2 * a1) * xx + a2 * b1 + b2))))
assert scan_error < 1e-12
e = np.zeros(6)
for _ in range(10000):
    aa = rng.uniform(0, 1, 6)
    q = rng.uniform(-1, 1, 6)
    e = aa * e + (1 - aa) * q
    assert np.max(np.abs(e)) <= 1

# White-noise covariance identity for a damped real rotation (not pathwise boundedness).
rho_idle, theta, sigma = .97, .15, .02
R = np.array([[np.cos(theta), -np.sin(theta)], [np.sin(theta), np.cos(theta)]])
Ar = rho_idle * R
P = sigma ** 2 / (1 - rho_idle ** 2) * np.eye(2)
lyapunov_error = float(np.max(np.abs(P - Ar @ P @ Ar.T - sigma ** 2 * np.eye(2))))
assert lyapunov_error < 1e-12

# Euclidean ball guard (special case, not a general ellipsoid projector).
a, b = rng.normal(size=(2, 1000, 16)) * 10
def project(z):
    return z / np.maximum(1, np.linalg.norm(z, axis=-1, keepdims=True) / 2)


pa, pb = project(a), project(b)
assert np.max(np.linalg.norm(pa, axis=-1)) <= 2 + 1e-12
assert np.all(np.linalg.norm(pa - pb, axis=-1) <= np.linalg.norm(a - b, axis=-1) + 1e-12)

result = {
    'scope': 'NumPy identities only; no learned model or runtime performance validated',
    'passed': 9, 'failed': 0,
    'fft_recurrence_max_abs_error': fft_error,
    'chunk_recurrence_max_abs_error': chunk_error,
    'future_perturbation_prefix_error': causal_error,
    'bibo_max_bound_ratio': max_bound_ratio,
    'residual_wrapper_euler_max_abs_error': wrapper_error,
    'affine_composition_max_abs_error': scan_error,
    'idle_lyapunov_max_abs_error': lyapunov_error,
    'ball_projection_radius': 2,
}
path = Path(__file__).with_name('math-check-results.json')
path.write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps(result, indent=2))
