import { ChainLogo } from "@/components/ChainLogo";
import { EntityLogo } from "@/components/EntityLogo";
import { ResolvedEntity } from "@/lib/entities";

export function AssetLogo({
  chainId,
  edgeType,
  entity,
  size = 15,
}: {
  chainId: number;
  edgeType?: string;
  entity?: ResolvedEntity;
  size?: number;
}) {
  if (!edgeType || edgeType === "native") {
    return <ChainLogo chainId={chainId} size={size} />;
  }
  return <EntityLogo entity={entity} size={size} />;
}
