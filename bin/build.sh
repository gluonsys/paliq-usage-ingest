# The script that builds all of the code and creates zip files for code to be uploaded to aws. Most of the
# files are lambdas. The name of the zip file, and the executor/handler for the lambda is the same. So,
# usage_file_ingester.zip has a single binary file called usage_file_ingester, which is the name of the handler for
# the UsageFileIngester lambda function. This pattern is followed throughout.

# For normal deployments (unless you are playing around on your local box, or for whatever reason are trying
# to deploy manually, this script will be run by the buildkite agent.
env=$1
rm -rf build
mkdir build
GOARCH=amd64 GOOS=linux go build -tags lambda.norpc -work -a -p 1 -o build ./...
pushd build
function createLambdaZip(){
  cp $1 bootstrap
  zip "$1.zip" bootstrap
  rm bootstrap
}
export -f createLambdaZip
find . -name '*' -print -exec bash -c  "createLambdaZip \"{}\""  \;
ls
popd
cd terraform/apply/${env}
terraform apply