ROUTES = {
 "list": ("GET", "/widgets", None),
 "dynamic": ("GET", compute_route(), None),
 "stream": ("GET", "/events", "text/event-stream"),
}
async def run(ctx):
 return dispatch(ctx, ROUTES)
