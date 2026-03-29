<script>
export default {
	props: ['msg']
}
</script>

<template>
	<div class="error-msg" role="alert">
		{{ msg }}
	</div>
</template>

<style>
.error-msg {
	padding: 10px 14px;
	border-radius: 10px;
	border: 1px solid var(--color-error-border);
	background-color: var(--color-error-bg);
	color: var(--color-error);
	font-weight: 700;
	font-family: var(--font-family-base);
}
</style>
