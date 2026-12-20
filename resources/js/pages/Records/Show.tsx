import { customView } from '@/records/custom';
import Stock, { type Props } from '@/records/stock/Show';

/** The screen of a table's records: its own in pages/Custom/<slug>/Show.tsx when there is one, else the stock one. */
export default function Show(props: Props) {
    const Custom = customView<Props>('Show', props.bread.slug);

    return Custom ? <Custom {...props} /> : <Stock {...props} />;
}
