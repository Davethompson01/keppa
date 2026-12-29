// Needs in index.html: <script src="https://sdk.minepi.com/pi-sdk.js"></script>
declare const Pi: any;
const API = import.meta.env.VITE_API_URL ?? "http://localhost:8080/v1";
let token = ""; // kept in memory: log in again after a reload

export async function api<T = unknown>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(API + path, {
    method: body === undefined ? "GET" : "POST",
    headers: {
      "Content-Type": "application/json",
      ...(token && { Authorization: `Bearer ${token}` }),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const json = await res.json().catch(() => null);
  if (!res.ok) throw new Error(json?.message ?? res.statusText);
  return json.data;
}

export async function login() {
  Pi.init({ version: "2.0", sandbox: import.meta.env.DEV });

  // The SDK may report an unfinished payment before we have a session, so hold it.
  let unfinished: string | undefined;
  const auth = await Pi.authenticate(["username", "payments"], (p: any) => {
    unfinished = p.identifier;
  });

  const session = await api<{ token: string; user: unknown }>("/auth/pi", {
    access_token: auth.accessToken,
  });
  token = session.token;
  if (unfinished) await api("/payments/incomplete", { paymentId: unfinished }).catch(console.error);
  return session.user;
}

// amount must equal the job amount; the server rejects anything else.
export function fundEscrow(escrowId: number, amount: number) {
  return new Promise<void>((resolve, reject) => {
    Pi.createPayment(
      { amount, memo: `Escrow #${escrowId}`, metadata: { escrow_id: escrowId } },
      {
        onReadyForServerApproval: (paymentId: string) =>
          api("/payments/approve", { paymentId }).catch(reject),
        onReadyForServerCompletion: (paymentId: string, txid: string) =>
          api("/payments/complete", { paymentId, txid }).then(() => resolve(), reject),
        onCancel: () => reject(new Error("Payment cancelled")),
        onError: (e: Error) => reject(e),
      },
    );
  });
}
