# Source this file to point awss and the AWS CLI at the demo accounts in Moto (see README.md).
demo_dir=$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)
export AWS_CONFIG_FILE="$demo_dir/aws-config" AWS_SHARED_CREDENTIALS_FILE=/dev/null
export AWSS_CONFIG="$demo_dir/awss.yaml"
unset AWS_PROFILE AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN
