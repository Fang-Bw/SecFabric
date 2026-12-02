ROUTES = {
 "list": ("GET", "/reports", None),
}
async def run(ctx):
 return dispatch(ctx, ROUTES)
