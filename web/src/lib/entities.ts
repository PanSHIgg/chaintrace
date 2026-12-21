export type EntityCategory = "token" | "dex" | "lending" | "bridge" | "protocol";

export interface KnownEntity {
  chainId: number;
  address: string;
  name: string;
  shortName: string;
  symbol?: string;
  category: EntityCategory;
  decimals?: number;
  color: string;
  logoUrl?: string;
}

export interface ResolvedEntity {
  name: string;
  shortName: string;
  symbol?: string;
  category: string;
  decimals?: number;
  color: string;
  logoUrl?: string;
}

const USDT_LOGO = "https://raw.githubusercontent.com/trustwallet/assets/master/blockchains/ethereum/assets/0xdAC17F958D2ee523a2206206994597C13D831ec7/logo.png";
const USDC_LOGO = "https://raw.githubusercontent.com/trustwallet/assets/master/blockchains/ethereum/assets/0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48/logo.png";
const WETH_LOGO = "https://raw.githubusercontent.com/trustwallet/assets/master/blockchains/ethereum/assets/0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2/logo.png";
const DAI_LOGO = "https://raw.githubusercontent.com/trustwallet/assets/master/blockchains/ethereum/assets/0x6B175474E89094C44Da98b954EedeAC495271d0F/logo.png";
const UNI_LOGO = "https://ipfs.io/ipfs/QmXttGpZrECX5qCyXbBQiqgQNytVGeZW5Anewvh2jc4psg";
const AAVE_LOGO = "https://assets.coingecko.com/coins/images/12645/thumb/AAVE.png?1601374110";
const CAKE_LOGO = "https://coin-images.coingecko.com/coins/images/12632/large/pancakeswap-cake-logo_%281%29.png?1696512440";
const WBNB_LOGO = "https://raw.githubusercontent.com/Uniswap/assets/master/blockchains/smartchain/assets/0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c/logo.png";
const USDT0_LOGO = "https://coin-images.coingecko.com/coins/images/53705/large/usdt0.jpg?1737086183";
const WBTC_LOGO = "https://raw.githubusercontent.com/trustwallet/assets/master/blockchains/ethereum/assets/0x2260FAC5E5542a773Aa44fBCfeDf7C193bc2C599/logo.png";
const LINK_LOGO = "https://raw.githubusercontent.com/trustwallet/assets/master/blockchains/ethereum/assets/0x514910771AF9Ca656af840dff83E8264EcF986CA/logo.png";
const ARB_LOGO = "https://arbitrum.foundation/logo.png";
const CBBTC_LOGO = "https://assets.coingecko.com/coins/images/40143/standard/cbbtc.webp";
const USDS_LOGO = "https://assets.coingecko.com/coins/images/39926/large/usds.webp?1726666683";
const ENA_LOGO = "https://assets.coingecko.com/coins/images/36530/standard/ethena.png";

function token(
  chainId: number,
  address: string,
  name: string,
  symbol: string,
  decimals: number,
  color: string,
  logoUrl?: string
): KnownEntity {
  return { chainId, address, name, shortName: symbol, symbol, category: "token", decimals, color, logoUrl };
}

function protocol(
  chainId: number,
  address: string,
  name: string,
  shortName: string,
  category: EntityCategory,
  color: string,
  logoUrl?: string
): KnownEntity {
  return { chainId, address, name, shortName, category, color, logoUrl };
}

export const KNOWN_ENTITIES: KnownEntity[] = [
  // Ethereum tokens
  token(1, "0xdac17f958d2ee523a2206206994597c13d831ec7", "Tether USD", "USDT", 6, "#26a17b", USDT_LOGO),
  token(1, "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48", "USD Coin", "USDC", 6, "#2775ca", USDC_LOGO),
  token(1, "0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2", "Wrapped Ether", "WETH", 18, "#627eea", WETH_LOGO),
  token(1, "0x6b175474e89094c44da98b954eedeac495271d0f", "Dai Stablecoin", "DAI", 18, "#f5ac37", DAI_LOGO),
  token(1, "0x1f9840a85d5af5bf1d1762f925bdaddc4201f984", "Uniswap", "UNI", 18, "#ff007a", UNI_LOGO),
  token(1, "0x7fc66500c84a76ad7e9c93437bfc5ac33e2ddae9", "Aave", "AAVE", 18, "#b6509e", AAVE_LOGO),
  token(1, "0x2260fac5e5542a773aa44fbcfedf7c193bc2c599", "Wrapped Bitcoin", "WBTC", 8, "#f09242", WBTC_LOGO),
  token(1, "0x514910771af9ca656af840dff83e8264ecf986ca", "Chainlink", "LINK", 18, "#2a5ada", LINK_LOGO),
  token(1, "0xae7ab96520de3a18e5e111b5eaab095312d7fe84", "Lido Staked Ether", "stETH", 18, "#00a3ff"),
  token(1, "0x7f39c581f595b53c5cb19bd0b3f8da6c935e2ca0", "Wrapped stETH", "wstETH", 18, "#00a3ff"),
  token(1, "0xcbb7c0000ab88b473b1f5afd9ef808440eed33bf", "Coinbase Wrapped BTC", "cbBTC", 8, "#0052ff", CBBTC_LOGO),
  token(1, "0xdc035d45d973e3ec169d2276ddab16f1e407384f", "USDS Stablecoin", "USDS", 18, "#4f8cff", USDS_LOGO),
  token(1, "0x57e114b691db790c35207b2e685d4a43181e6061", "Ethena", "ENA", 18, "#2f2af8", ENA_LOGO),

  // BNB Chain tokens
  token(56, "0x55d398326f99059ff775485246999027b3197955", "Tether USD", "USDT", 18, "#26a17b", USDT_LOGO),
  token(56, "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d", "USD Coin", "USDC", 18, "#2775ca", USDC_LOGO),
  token(56, "0xbb4cdb9cbd36b01bd1cbaebf2de08d9173bc095c", "Wrapped BNB", "WBNB", 18, "#f0b90b", WBNB_LOGO),
  token(56, "0x2170ed0880ac9a755fd29b2688956bd959f933f8", "Wrapped Ether", "WETH", 18, "#627eea", WETH_LOGO),
  token(56, "0x0e09fabb73bd3ade0a17ecc321fd13a19e81ce82", "PancakeSwap", "CAKE", 18, "#d1884f", CAKE_LOGO),
  token(56, "0x1af3f329e8be154074d8769d1ffa4ee058b1dbc3", "Dai Stablecoin", "DAI", 18, "#f5ac37", DAI_LOGO),
  token(56, "0xf8a0bf9cf54bb92f17374d9e9a321e6a111a51bd", "Chainlink", "LINK", 18, "#2a5ada", LINK_LOGO),

  // Arbitrum One tokens
  token(42161, "0xfd086bc7cd5c481dcc9c85ebe478a1c0b69fcbb9", "USDT0", "USDT0", 6, "#26a17b", USDT0_LOGO),
  token(42161, "0xaf88d065e77c8cc2239327c5edb3a432268e5831", "USD Coin", "USDC", 6, "#2775ca", USDC_LOGO),
  token(42161, "0xff970a61a04b1ca14834a43f5de4533ebddb5cc8", "Bridged USDC", "USDC.e", 6, "#2775ca", USDC_LOGO),
  token(42161, "0x82af49447d8a07e3bd95bd0d56f35241523fbab1", "Wrapped Ether", "WETH", 18, "#627eea", WETH_LOGO),
  token(42161, "0xda10009cbd5d07dd0cecc66161fc93d7c9000da1", "Dai Stablecoin", "DAI", 18, "#f5ac37", DAI_LOGO),
  token(42161, "0xfa7f8980b0f1e64a2062791cc3b0871572f1f7f0", "Uniswap", "UNI", 18, "#ff007a", UNI_LOGO),
  token(42161, "0xba5ddd1f9d7f570dc94a51479a000e3bce967196", "Aave", "AAVE", 18, "#b6509e", AAVE_LOGO),
  token(42161, "0x2f2a2543b76a4166549f7aab2e75bef0aefc5b0f", "Wrapped Bitcoin", "WBTC", 8, "#f09242", WBTC_LOGO),
  token(42161, "0xf97f4df75117a78c1a5a0dbb814af92458539fb4", "Chainlink", "LINK", 18, "#2a5ada", LINK_LOGO),
  token(42161, "0x912ce59144191c1204e64559fe8253a0e49e6548", "Arbitrum", "ARB", 18, "#28a0f0", ARB_LOGO),
  token(42161, "0xcbb7c0000ab88b473b1f5afd9ef808440eed33bf", "Coinbase Wrapped BTC", "cbBTC", 8, "#0052ff", CBBTC_LOGO),
  token(42161, "0x6491c05a82219b8d1479057361ff1654749b876b", "USDS Stablecoin", "USDS", 18, "#4f8cff", USDS_LOGO),

  // Base tokens
  token(8453, "0xfde4c96c8593536e31f229ea8f37b2ada2699bb2", "Tether USD", "USDT", 6, "#26a17b", USDT_LOGO),
  token(8453, "0x833589fcd6edb6e08f4c7c32d4f71b54bda02913", "USD Coin", "USDC", 6, "#2775ca", USDC_LOGO),
  token(8453, "0xd9aaec86b65d86f6a7b5b1b0c42ffa531710b6ca", "USD Base Coin", "USDbC", 6, "#2775ca", USDC_LOGO),
  token(8453, "0x4200000000000000000000000000000000000006", "Wrapped Ether", "WETH", 18, "#627eea", WETH_LOGO),
  token(8453, "0x50c5725949a6f0c72e6c4a641f24049a917db0cb", "Dai Stablecoin", "DAI", 18, "#f5ac37", DAI_LOGO),
  token(8453, "0xc3de830ea07524a0761646a6a4e4be0e114a3c83", "Uniswap", "UNI", 18, "#ff007a", UNI_LOGO),
  token(8453, "0x63706e401c06ac8513145b7687a14804d17f814b", "Aave", "AAVE", 18, "#b6509e", AAVE_LOGO),
  token(8453, "0xcbb7c0000ab88b473b1f5afd9ef808440eed33bf", "Coinbase Wrapped BTC", "cbBTC", 8, "#0052ff", CBBTC_LOGO),

  // Ethereum DeFi protocols
  protocol(1, "0x7a250d5630b4cf539739df2c5dacb4c659f2488d", "Uniswap V2 Router", "Uniswap V2", "dex", "#ff007a", UNI_LOGO),
  protocol(1, "0x68b3465833fb72a70ecdf485e0e4c7bd8665fc45", "Uniswap SwapRouter02", "Uniswap V3", "dex", "#ff007a", UNI_LOGO),
  protocol(1, "0x3fc91a3afd70395cd496c647d5a6cc9d4b2b7fad", "Uniswap Universal Router", "Uniswap UR", "dex", "#ff007a", UNI_LOGO),
  protocol(1, "0x87870bca3f3fd6335c3f4ce8392d69350b4fa4e2", "Aave V3 Pool", "Aave V3", "lending", "#b6509e", AAVE_LOGO),
  protocol(1, "0x7d2768de32b0b80b7a3454c06bdac94a69ddc7a9", "Aave V2 Pool", "Aave V2", "lending", "#b6509e", AAVE_LOGO),
  protocol(1, "0x1b81d678ffb9c0263b24a97847620c99d213eb14", "PancakeSwap V3 Router", "Pancake V3", "dex", "#d1884f", CAKE_LOGO),
  protocol(1, "0x13f4ea83d0bd40e75c8222255bc855a974568dd4", "PancakeSwap Smart Router", "Pancake SR", "dex", "#d1884f", CAKE_LOGO),

  // BNB Chain DeFi protocols
  protocol(56, "0x10ed43c718714eb63d5aa57b78b54704e256024e", "PancakeSwap V2 Router", "Pancake V2", "dex", "#d1884f", CAKE_LOGO),
  protocol(56, "0x1b81d678ffb9c0263b24a97847620c99d213eb14", "PancakeSwap V3 Router", "Pancake V3", "dex", "#d1884f", CAKE_LOGO),
  protocol(56, "0x13f4ea83d0bd40e75c8222255bc855a974568dd4", "PancakeSwap Smart Router", "Pancake SR", "dex", "#d1884f", CAKE_LOGO),
  protocol(56, "0xb971ef87ede563556b2ed4b1c0b0019111dd85d2", "Uniswap SwapRouter02", "Uniswap V3", "dex", "#ff007a", UNI_LOGO),
  protocol(56, "0x6807dc923806fe8fd134338eabca509979a7e0cb", "Aave V3 Pool", "Aave V3", "lending", "#b6509e", AAVE_LOGO),

  // Arbitrum One DeFi protocols
  protocol(42161, "0x68b3465833fb72a70ecdf485e0e4c7bd8665fc45", "Uniswap SwapRouter02", "Uniswap V3", "dex", "#ff007a", UNI_LOGO),
  protocol(42161, "0x1b81d678ffb9c0263b24a97847620c99d213eb14", "PancakeSwap V3 Router", "Pancake V3", "dex", "#d1884f", CAKE_LOGO),
  protocol(42161, "0x32226588378236fd0c7c4053999f88ac0e5cac77", "PancakeSwap Smart Router", "Pancake SR", "dex", "#d1884f", CAKE_LOGO),
  protocol(42161, "0x794a61358d6845594f94dc1db02a252b5b4814ad", "Aave V3 Pool", "Aave V3", "lending", "#b6509e", AAVE_LOGO),

  // Base DeFi protocols
  protocol(8453, "0x2626664c2603336e57b271c5c0b26f421741e481", "Uniswap SwapRouter02", "Uniswap V3", "dex", "#ff007a", UNI_LOGO),
  protocol(8453, "0x1b81d678ffb9c0263b24a97847620c99d213eb14", "PancakeSwap V3 Router", "Pancake V3", "dex", "#d1884f", CAKE_LOGO),
  protocol(8453, "0x678aa4bf4e210cf2166753e054d5b7c31cc7fa86", "PancakeSwap Smart Router", "Pancake SR", "dex", "#d1884f", CAKE_LOGO),
  protocol(8453, "0xa238dd80c259a72e81d7e4664a9801593f98d1c5", "Aave V3 Pool", "Aave V3", "lending", "#b6509e", AAVE_LOGO),

  // Permit2 is shared across these EVM chains.
  protocol(1, "0x000000000022d473030f116ddee9f6b43ac78ba3", "Uniswap Permit2", "Permit2", "protocol", "#ff007a", UNI_LOGO),
  protocol(56, "0x000000000022d473030f116ddee9f6b43ac78ba3", "Uniswap Permit2", "Permit2", "protocol", "#ff007a", UNI_LOGO),
  protocol(42161, "0x000000000022d473030f116ddee9f6b43ac78ba3", "Uniswap Permit2", "Permit2", "protocol", "#ff007a", UNI_LOGO),
  protocol(8453, "0x000000000022d473030f116ddee9f6b43ac78ba3", "Uniswap Permit2", "Permit2", "protocol", "#ff007a", UNI_LOGO),
];

const ENTITY_INDEX = new Map(
  KNOWN_ENTITIES.map((entity) => [`${entity.chainId}:${entity.address}`, entity])
);

export function normalizeAddress(address?: string | null): string {
  return (address || "").trim().toLowerCase();
}

export function lookupKnownEntity(chainId: number, address?: string | null): KnownEntity | undefined {
  const normalized = normalizeAddress(address);
  if (!normalized) return undefined;
  return ENTITY_INDEX.get(`${chainId}:${normalized}`);
}

export function resolveEntity(
  chainId: number,
  address?: string | null,
  backendLabel?: { entity_name: string; category: string }
): ResolvedEntity | undefined {
  const known = lookupKnownEntity(chainId, address);
  if (known) return known;
  if (!backendLabel) return undefined;
  return {
    name: backendLabel.entity_name,
    shortName: backendLabel.entity_name,
    category: backendLabel.category,
    color: categoryColor(backendLabel.category),
  };
}

export function categoryColor(category?: string): string {
  switch (category) {
    case "token":
      return "#2775ca";
    case "dex":
      return "#ff007a";
    case "lending":
      return "#b6509e";
    case "bridge":
      return "#38bdf8";
    case "cex":
      return "#f0b90b";
    case "mixer":
      return "#f43f5e";
    default:
      return "#71717a";
  }
}

export interface MethodInfo {
  name: string;
  group: "token" | "dex" | "lending" | "utility";
}

export const METHOD_SELECTORS: Record<string, MethodInfo> = {
  "0xa9059cbb": { name: "Transfer", group: "token" },
  "0x23b872dd": { name: "Transfer From", group: "token" },
  "0x095ea7b3": { name: "Approve", group: "token" },
  "0xd0e30db0": { name: "Wrap / Deposit", group: "token" },
  "0x2e1a7d4d": { name: "Unwrap / Withdraw", group: "token" },
  "0x38ed1739": { name: "Swap Exact Tokens", group: "dex" },
  "0x7ff36ab5": { name: "Swap Exact Native", group: "dex" },
  "0x18cbafe5": { name: "Swap Tokens For Native", group: "dex" },
  "0x414bf389": { name: "Exact Input Single", group: "dex" },
  "0xb858183f": { name: "Exact Input", group: "dex" },
  "0xdb3e2198": { name: "Exact Output Single", group: "dex" },
  "0x09b81346": { name: "Exact Output", group: "dex" },
  "0x3593564c": { name: "Universal Router Execute", group: "dex" },
  "0xe8e33700": { name: "Add Liquidity", group: "dex" },
  "0xbaa2abde": { name: "Remove Liquidity", group: "dex" },
  "0x617ba037": { name: "Aave Supply", group: "lending" },
  "0x69328dec": { name: "Aave Withdraw", group: "lending" },
  "0xa415bcad": { name: "Aave Borrow", group: "lending" },
  "0x573ade81": { name: "Aave Repay", group: "lending" },
  "0xab9c4b5d": { name: "Aave Flash Loan", group: "lending" },
  "0x5a3b74b9": { name: "Set Collateral", group: "lending" },
  "0xac9650d8": { name: "Multicall", group: "utility" },
};

export function lookupMethod(selector?: string): MethodInfo | undefined {
  if (!selector) return undefined;
  return METHOD_SELECTORS[selector.toLowerCase()];
}

export interface AssetPresentation {
  label: string;
  action: string;
  formattedAmount: string;
  entity?: KnownEntity;
}

export function describeAsset(
  chainId: number,
  tokenAddress: string | undefined,
  edgeType: string | undefined,
  amountRaw: string | undefined,
  nativeSymbol: string
): AssetPresentation {
  const type = edgeType || "native";
  if (type === "native") {
    return {
      label: nativeSymbol,
      action: "Native Transfer",
      formattedAmount: formatUnits(amountRaw, 18, 5),
    };
  }

  const entity = lookupKnownEntity(chainId, tokenAddress);
  const action =
    type === "erc20" ? "Transfer" : type === "erc721" ? "NFT Transfer" : type === "erc1155" ? "Multi-Token Transfer" : type;
  return {
    label: entity?.symbol || entity?.shortName || shortAddress(tokenAddress),
    action,
    formattedAmount: entity?.decimals !== undefined ? formatUnits(amountRaw, entity.decimals, 4) : formatCompactInteger(amountRaw),
    entity,
  };
}

function formatCompactInteger(raw?: string): string {
  if (!raw) return "0";
  const digits = raw.replace(/^0+/, "");
  if (!digits || digits.length <= 12) return raw;
  const mantissa = digits.slice(0, 4).replace(/0+$/, "");
  const head = mantissa.length > 1 ? `${mantissa[0]}.${mantissa.slice(1)}` : mantissa;
  return `${head}e${digits.length - 1} raw`;
}

function shortAddress(address?: string): string {
  if (!address) return "Unknown Asset";
  return `${address.slice(0, 8)}…${address.slice(-4)}`;
}

export function formatUnits(raw?: string, decimals?: number, maxFractionDigits = 4): string {
  if (!raw || decimals === undefined) return raw || "0";
  try {
    const value = BigInt(raw);
    if (value === 0n) return "0";
    const negative = value < 0n;
    const abs = negative ? -value : value;
    const base = 10n ** BigInt(decimals);
    const whole = abs / base;
    const fraction = abs % base;
    if (fraction === 0n) return `${negative ? "-" : ""}${whole.toString()}`;
    const fracText = fraction
      .toString()
      .padStart(decimals, "0")
      .slice(0, maxFractionDigits)
      .replace(/0+$/, "");
    if (!fracText) {
      return whole > 0n
        ? `${negative ? "-" : ""}${whole.toString()}`
        : `<${negative ? "-" : ""}0.${"0".repeat(Math.max(0, maxFractionDigits - 1))}1`;
    }
    return `${negative ? "-" : ""}${whole.toString()}.${fracText}`;
  } catch {
    return raw;
  }
}
