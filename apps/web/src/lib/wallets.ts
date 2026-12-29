import { api } from "./api";

/** A problem to show as written, such as a missing browser extension. */
export class WalletError extends Error { name = "WalletError"; }

type EvmProvider = { request(call: { method: string; params?: unknown[] }): Promise<unknown>; isMetaMask?: boolean };
type SolanaProvider = {
  connect(): Promise<unknown>;
  publicKey: { toString(): string } | null;
  signMessage(message: Uint8Array, encoding: "utf8"): Promise<{ signature: Uint8Array } | Uint8Array>;
};
type WalletWindow = Window & {
  ethereum?: EvmProvider;
  okxwallet?: EvmProvider;
  coinbaseWalletExtension?: EvmProvider;
  phantom?: { solana?: SolanaProvider };
  solflare?: SolanaProvider;
  backpack?: SolanaProvider;
  solana?: SolanaProvider;
};

const EXTENSION_IDS: Record<string, string> = { metamask: "io.metamask", coinbase_wallet: "com.coinbase.wallet", okx_wallet: "com.okex.wallet" };

/** Asks installed extensions to announce themselves (EIP-6963), so several can be told apart. */
async function announced(id: string) {
  let found: EvmProvider | undefined;
  const listen = (event: Event) => {
    const { info, provider } = (event as CustomEvent<{ info: { rdns: string }; provider: EvmProvider }>).detail;
    if (info.rdns === id) found = provider;
  };
  window.addEventListener("eip6963:announceProvider", listen);
  window.dispatchEvent(new Event("eip6963:requestProvider"));
  await new Promise(resolve => setTimeout(resolve, 100));
  window.removeEventListener("eip6963:announceProvider", listen);
  return found;
}

async function hostedCoinbaseWallet(): Promise<EvmProvider> {
  // The former Base Account SDK now covers both Base and Coinbase Wallet. It is large, so load it on demand.
  const { createBaseAccountSDK } = await import("@base-org/account");
  return createBaseAccountSDK({ appName: "Arbeiter" }).getProvider() as EvmProvider;
}

async function evmProvider(wallet: string, name: string): Promise<EvmProvider> {
  if (wallet === "base") return hostedCoinbaseWallet();
  const page = window as WalletWindow;
  const extension = await announced(EXTENSION_IDS[wallet])
    ?? { metamask: page.ethereum?.isMetaMask ? page.ethereum : undefined, coinbase_wallet: page.coinbaseWalletExtension, okx_wallet: page.okxwallet }[wallet];
  if (extension) return extension;
  if (wallet === "coinbase_wallet") return hostedCoinbaseWallet();
  throw new WalletError(`${name} isn't installed in this browser. Install it, then reload this page.`);
}

const hex = (text: string) => "0x" + Array.from(new TextEncoder().encode(text), byte => byte.toString(16).padStart(2, "0")).join("");

async function signWithEvm(wallet: string, name: string) {
  const provider = await evmProvider(wallet, name);
  const [address] = await provider.request({ method: "eth_requestAccounts" }) as string[];
  const { challenge_id, message } = await api.walletChallenge(wallet, address);
  return { challenge_id, signature: await provider.request({ method: "personal_sign", params: [hex(message), address] }) as string };
}

async function signWithSolana() {
  const page = window as WalletWindow;
  const provider = page.phantom?.solana ?? page.solflare ?? page.backpack ?? page.solana;
  if (!provider) throw new WalletError("No Solana wallet found in this browser. Install one such as Phantom, then reload this page.");
  await provider.connect();
  if (!provider.publicKey) throw new WalletError("The wallet didn't share an address. Unlock it, then try again.");
  const { challenge_id, message } = await api.walletChallenge("solana", provider.publicKey.toString());
  const signed = await provider.signMessage(new TextEncoder().encode(message), "utf8");
  return { challenge_id, signature: btoa(String.fromCharCode(...("signature" in signed ? signed.signature : signed))) };
}

export async function signInWithWallet(wallet: string, name: string) {
  try {
    const { challenge_id, signature } = await (wallet === "solana" ? signWithSolana() : signWithEvm(wallet, name));
    return await api.verifyWallet(challenge_id, signature);
  } catch (reason) {
    // 4001 is the standard code for "the user said no"; -32002 means a request is already open.
    const code = (reason as { code?: number } | null)?.code;
    if (code === 4001) throw new WalletError("You cancelled the request in your wallet.");
    if (code === -32002) throw new WalletError("Your wallet already has a request open. Finish it there, then try again.");
    if (code !== undefined) throw new WalletError(`${name} couldn't sign the message. Try again.`);
    throw reason;
  }
}
