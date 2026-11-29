#!/usr/bin/env bash
# seed.sh fills a local Moto server with the demo resources of the README GIF: three fake accounts
# (dev, prod, network) in two regions, with VPCs, subnets, instances, a transit gateway, S3 buckets
# and an RDS instance. It resets Moto first, so every run starts from the same state.
#
# Run it from the repository root, with Moto listening on 127.0.0.1:5000 (see README.md).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
endpoint=http://127.0.0.1:5000
export AWS_CONFIG_FILE="$here/seed-aws-config" AWS_SHARED_CREDENTIALS_FILE=/dev/null AWS_PAGER=""
unset AWS_PROFILE AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN

curl -fsS -X POST "$endpoint/moto-api/reset" >/dev/null

ami=ami-12c6146b # one of the images Moto ships

# aws_ runs the AWS CLI as profile $1 in region $2, printing only the text output.
aws_() {
	local profile=$1 region=$2
	shift 2
	aws --profile "$profile" --region "$region" --output text "$@"
}

# tags turns Key=Value pairs into the --tag-specifications of resource type $1.
tags() {
	local type=$1 list=""
	shift
	for kv in "$@"; do
		list+="{Key=${kv%%=*},Value=${kv#*=}},"
	done
	echo "ResourceType=$type,Tags=[${list%,}]"
}

# vpc creates a VPC named $3 with the CIDR $4 and prints its ID.
vpc() {
	aws_ "$1" "$2" ec2 create-vpc --cidr-block "$4" \
		--tag-specifications "$(tags vpc "Name=$3")" --query Vpc.VpcId
}

# subnet creates a subnet named $4 with the CIDR $5 in zone $6 of the VPC $3 and prints its ID.
subnet() {
	aws_ "$1" "$2" ec2 create-subnet --vpc-id "$3" --cidr-block "$5" --availability-zone "$6" \
		--tag-specifications "$(tags subnet "Name=$4")" --query Subnet.SubnetId
}

# instance launches an instance named $4 of type $5 in the subnet $3, with the private IP $6 when
# given, tagged with the environment of the profile.
instance() {
	local ip=()
	[[ -n ${6:-} ]] && ip=(--private-ip-address "$6")
	aws_ "$1" "$2" ec2 run-instances --image-id "$ami" --instance-type "$5" --subnet-id "$3" \
		"${ip[@]}" --tag-specifications "$(tags instance "Name=$4" "Environment=$1")" \
		--query 'Instances[0].InstanceId' >/dev/null
}

# workload creates a VPC with two subnets and three instances, in profile $1 and region $2; $3 is
# the second octet of its 10.x.0.0/16 CIDR, and $4, when given, the private IP of web-1.
workload() {
	local p=$1 r=$2 n=$3 v a b
	v=$(vpc "$p" "$r" "$p-vpc" "10.$n.0.0/16")
	a=$(subnet "$p" "$r" "$v" "$p-app-a" "10.$n.1.0/24" "${r}a")
	b=$(subnet "$p" "$r" "$v" "$p-app-b" "10.$n.2.0/24" "${r}b")
	instance "$p" "$r" "$a" web-1 t3.small "${4:-}"
	instance "$p" "$r" "$b" web-2 t3.small
	instance "$p" "$r" "$a" api-1 t3.medium
	echo "$v $a"
}

# The AWS config of awss and of the rest of this script: each profile with the temporary keys of
# its role, valid until Moto stops or is reset. Moto files a resource under the account of the keys
# that create it.
{
	echo "# Written by seed.sh: the demo accounts in Moto, for awss (see README.md). Not committed."
	for p in dev prod network; do
		read -r key secret token < <(aws_ demo-base eu-west-1 sts assume-role \
			--role-arn "$(aws configure get role_arn --profile "$p")" --role-session-name demo \
			--query 'Credentials.[AccessKeyId,SecretAccessKey,SessionToken]')
		printf '\n[profile %s]\naws_access_key_id = %s\naws_secret_access_key = %s\n' "$p" "$key" "$secret"
		printf 'aws_session_token = %s\nregion = eu-west-1\nendpoint_url = %s\n' "$token" "$endpoint"
	done
} >"$here/aws-config"

export AWS_CONFIG_FILE="$here/aws-config"

read -r _ _ < <(workload dev eu-west-1 10)
read -r _ _ < <(workload dev us-east-1 11)
read -r prod_vpc prod_subnet < <(workload prod eu-west-1 20 10.20.1.5)
read -r _ _ < <(workload prod us-east-1 21)
instance prod eu-west-1 "$prod_subnet" payments-1 m5.large

# The network account: a shared-services VPC and a transit gateway that routes to it.
net_vpc=$(vpc network eu-west-1 shared-services "10.0.0.0/16")
net_subnet=$(subnet network eu-west-1 "$net_vpc" shared-a "10.0.1.0/24" eu-west-1a)
tgw=$(aws_ network eu-west-1 ec2 create-transit-gateway --description core \
	--tag-specifications "$(tags transit-gateway Name=core)" --query TransitGateway.TransitGatewayId)
rtb=$(aws_ network eu-west-1 ec2 create-transit-gateway-route-table --transit-gateway-id "$tgw" \
	--tag-specifications "$(tags transit-gateway-route-table Name=core-rt)" \
	--query TransitGatewayRouteTable.TransitGatewayRouteTableId)
att=$(aws_ network eu-west-1 ec2 create-transit-gateway-vpc-attachment --transit-gateway-id "$tgw" \
	--vpc-id "$net_vpc" --subnet-ids "$net_subnet" \
	--tag-specifications "$(tags transit-gateway-attachment Name=shared-services)" \
	--query TransitGatewayVpcAttachment.TransitGatewayAttachmentId)
aws_ network eu-west-1 ec2 associate-transit-gateway-route-table \
	--transit-gateway-route-table-id "$rtb" --transit-gateway-attachment-id "$att" >/dev/null
for cidr in 10.0.0.0/16 10.20.0.0/16 10.10.0.0/16; do
	aws_ network eu-west-1 ec2 create-transit-gateway-route --transit-gateway-route-table-id "$rtb" \
		--destination-cidr-block "$cidr" --transit-gateway-attachment-id "$att" >/dev/null
done
aws_ network eu-west-1 ec2 create-transit-gateway-route --transit-gateway-route-table-id "$rtb" \
	--destination-cidr-block 10.99.0.0/16 --blackhole >/dev/null

# S3 buckets and an RDS instance.
for b in prod-app-logs prod-backups dev-scratch; do
	profile=${b%%-*}
	aws_ "$profile" eu-west-1 s3api create-bucket --bucket "$b" \
		--create-bucket-configuration LocationConstraint=eu-west-1 >/dev/null
done
aws_ prod eu-west-1 rds create-db-instance --db-instance-identifier payments-db --engine postgres \
	--engine-version 13.15 --db-instance-class db.t3.medium --allocated-storage 20 \
	--master-username demo --master-user-password demo-password >/dev/null

echo "seeded: prod VPC $prod_vpc, transit gateway $tgw; wrote $here/aws-config"
