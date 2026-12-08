set -e

file=$1

sed -I '' 's/is at/=/' "$file"
sed -I '' 's/is between/~/' "$file"
sed -I '' 's/ and / /' "$file"
sed -I '' 's/is/*/' "$file"
sed -I '' 's/ from / /' "$file"
sed -I '' 's/,/ /' "$file"
