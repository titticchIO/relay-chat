<script>
export default {
	props: ["loading"]
}
</script>

<template>
	<div v-if="loading">
		<div class="spinner-wrap">
			<div class="spinner" role="status" aria-label="Loading">
				<span class="visually-hidden">Loading...</span>
			</div>
		</div>
	</div>
	<div v-if="!loading"><slot /></div>
</template>

<style scoped>
.spinner-wrap {
	text-align: center;
	padding: 12px;
}

.spinner {
	width: 28px;
	height: 28px;
	margin: 0 auto;
	border: 3px solid color-mix(in srgb, var(--color-border-soft) 50%, white 50%);
	border-top-color: var(--color-primary);
	border-radius: 50%;
	animation: spin 0.8s linear infinite;
}

.visually-hidden {
	position: absolute;
	width: 1px;
	height: 1px;
	padding: 0;
	margin: -1px;
	overflow: hidden;
	clip: rect(0, 0, 0, 0);
	white-space: nowrap;
	border: 0;
}

@keyframes spin {
	to {
		transform: rotate(360deg);
	}
}
</style>
